// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

// Package speak pre-synthesizes speak tracks so rendering only reads memory
// and stays real-time.
package speak

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"runtime"
	"sort"
	"sync"

	nativespeech "github.com/synapseq-foundation/native-speech"

	"github.com/synapseq-foundation/synapseq/v4/internal/audio/audiosource"
	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

type Runtime = audiosource.Runtime

// SynthesizeFunc turns one text segment into PCM.
type SynthesizeFunc func(ctx context.Context, req nativespeech.Request) (*nativespeech.PCM, error)

// Native synthesizes with the platform text-to-speech engine.
var Native SynthesizeFunc = nativespeech.Synthesize

// NewRuntime synthesizes every reachable utterance and returns its playback
// runtime, or nil without speak tracks.
func NewRuntime(ctx context.Context, periods []t.Period, sampleRate int, synthesize SynthesizeFunc) (*Runtime, error) {
	utterances := Reachable(periods)
	if len(utterances) == 0 {
		return nil, nil
	}

	segments, err := synthesizeSegments(ctx, utterances, synthesize)
	if err != nil {
		return nil, err
	}

	clips := make(map[string][]byte, len(utterances))
	sources := make(map[string]string, len(utterances))
	for key, speech := range utterances {
		wav, err := assemble(speech, segments)
		if err != nil {
			return nil, speechError(speech, err)
		}
		clips[key] = wav
		sources[key] = key
	}
	load := func(key string) ([]byte, t.AmbianceAudioFormat, error) {
		clip, ok := clips[key]
		if !ok {
			return nil, t.AmbianceAudioUnknown, fmt.Errorf("speak utterance %s was not synthesized", key)
		}
		return clip, t.AmbianceAudioWAV, nil
	}

	return audiosource.NewRuntime(periods, sources, sampleRate, audiosource.RuntimeOptions{
		TrackType:  t.TrackSpeak,
		SourceKind: "speak",
		Scope:      audiosource.BufferScopeChannel,
		NewAudio: func(paths []string, sampleRate int) (audiosource.SampleAudio, error) {
			return audiosource.New(paths, sampleRate, audiosource.Options{
				PlaybackMode: audiosource.PlaybackFinite,
				LoadFile:     load,
				SourceKind:   "speak",
			})
		},
	})
}

// Reachable returns the distinct utterances keyed by Speech.Key.
func Reachable(periods []t.Period) map[string]t.Speech {
	utterances := make(map[string]t.Speech)
	for _, period := range periods {
		for ch := range t.NumberOfChannels {
			for _, track := range []t.Track{
				period.TrackStart[ch],
				period.TrackEnd[ch],
				period.CrossfadeOut[ch].Track,
				period.CrossfadeIn[ch].Track,
			} {
				if track.Type == t.TrackSpeak {
					utterances[track.SourceName] = track.Speech
				}
			}
		}
	}
	return utterances
}

func segmentRequest(speech t.Speech, text string) nativespeech.Request {
	return nativespeech.Request{Text: text, Voice: speech.Voice, Speed: speech.EffectiveSpeed()}
}

// synthesizeSegments synthesizes each distinct text segment once, in bounded
// parallel; the first error cancels the rest.
func synthesizeSegments(ctx context.Context, utterances map[string]t.Speech, synthesize SynthesizeFunc) (map[nativespeech.Request]*nativespeech.PCM, error) {
	owners := make(map[nativespeech.Request]t.Speech)
	for _, speech := range utterances {
		parts, err := speech.Parts()
		if err != nil {
			return nil, speechError(speech, err)
		}
		for _, part := range parts {
			if part.Text != "" {
				owners[segmentRequest(speech, part.Text)] = speech
			}
		}
	}
	requests := make([]nativespeech.Request, 0, len(owners))
	for req := range owners {
		requests = append(requests, req)
	}
	sort.Slice(requests, func(i, j int) bool {
		a, b := requests[i], requests[j]
		if a.Text != b.Text {
			return a.Text < b.Text
		}
		if a.Voice != b.Voice {
			return a.Voice < b.Voice
		}
		return a.Speed < b.Speed
	})

	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)

	var (
		mu       sync.Mutex
		segments = make(map[nativespeech.Request]*nativespeech.PCM, len(requests))
		wg       sync.WaitGroup
		slots    = make(chan struct{}, max(1, runtime.NumCPU()))
	)
	for _, req := range requests {
		wg.Add(1)
		go func() {
			defer wg.Done()
			select {
			case slots <- struct{}{}:
				defer func() { <-slots }()
			case <-ctx.Done():
				return
			}
			pcm, err := synthesize(ctx, req)
			if err == nil && (pcm == nil || len(pcm.Samples) == 0 || pcm.Channels <= 0 || pcm.SampleRate <= 0) {
				err = errors.New("engine returned no audio")
			}
			if err != nil {
				cancel(speechError(owners[req], err))
				return
			}
			mu.Lock()
			segments[req] = pcm
			mu.Unlock()
		}()
	}
	wg.Wait()

	if err := context.Cause(ctx); err != nil {
		return nil, err
	}
	return segments, nil
}

// assemble joins an utterance's segments and pauses into one stereo WAV.
func assemble(speech t.Speech, segments map[nativespeech.Request]*nativespeech.PCM) ([]byte, error) {
	parts, err := speech.Parts()
	if err != nil {
		return nil, err
	}
	sampleRate := 0
	for _, part := range parts {
		if part.Text == "" {
			continue
		}
		pcm := segments[segmentRequest(speech, part.Text)]
		if sampleRate == 0 {
			sampleRate = pcm.SampleRate
		} else if pcm.SampleRate != sampleRate {
			return nil, fmt.Errorf("engine returned mixed sample rates (%d and %d Hz)", sampleRate, pcm.SampleRate)
		}
	}

	var samples []int16
	for _, part := range parts {
		if part.Pause > 0 {
			frames := int(math.Round(part.Pause.Seconds() * float64(sampleRate)))
			samples = append(samples, make([]int16, frames*stereoChannels)...)
			continue
		}
		stereo, err := toStereo(segments[segmentRequest(speech, part.Text)])
		if err != nil {
			return nil, err
		}
		samples = append(samples, stereo...)
	}
	return encodeWAV(sampleRate, samples)
}

func speechError(speech t.Speech, err error) error {
	label := t.QuoteSpeechText(speech.ShortText())
	switch {
	case errors.Is(err, nativespeech.ErrUnsupported):
		return fmt.Errorf("speak %s: no speech engine is available (macOS and Windows have one; on Linux install espeak-ng): %w", label, err)
	case errors.Is(err, nativespeech.ErrVoiceNotFound):
		return fmt.Errorf("speak %s: voice %q is not installed (run synapseq -voices-list): %w", label, speech.Voice, err)
	case errors.Is(err, nativespeech.ErrMainNotRunning):
		return fmt.Errorf("speak %s: %w", label, err)
	default:
		return fmt.Errorf("speak %s: synthesis failed: %w", label, err)
	}
}

const stereoChannels = 2

// encodeWAV wraps interleaved stereo 16-bit samples in a WAV container.
func encodeWAV(sampleRate int, samples []int16) ([]byte, error) {
	dataLen := len(samples) * 2
	var buf bytes.Buffer
	buf.Grow(44 + dataLen)
	fields := []any{
		[4]byte{'R', 'I', 'F', 'F'}, uint32(36 + dataLen), [4]byte{'W', 'A', 'V', 'E'},
		[4]byte{'f', 'm', 't', ' '}, uint32(16), uint16(1), uint16(stereoChannels), uint32(sampleRate),
		uint32(sampleRate * stereoChannels * 2), uint16(stereoChannels * 2), uint16(16),
		[4]byte{'d', 'a', 't', 'a'}, uint32(dataLen), samples,
	}
	for _, field := range fields {
		if err := binary.Write(&buf, binary.LittleEndian, field); err != nil {
			return nil, err
		}
	}
	return buf.Bytes(), nil
}

func toStereo(pcm *nativespeech.PCM) ([]int16, error) {
	switch pcm.Channels {
	case 2:
		return pcm.Samples, nil
	case 1:
		stereo := make([]int16, len(pcm.Samples)*2)
		for i, v := range pcm.Samples {
			stereo[2*i] = v
			stereo[2*i+1] = v
		}
		return stereo, nil
	default:
		return nil, fmt.Errorf("unsupported channel count %d", pcm.Channels)
	}
}
