// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package speak

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	nativespeech "github.com/synapseq-foundation/native-speech"

	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

func speakPeriods(texts ...string) []t.Period {
	periods := make([]t.Period, len(texts)+1)
	for i, text := range texts {
		speech := t.Speech{Text: text}
		tr := t.Track{Type: t.TrackSpeak, Speech: speech, SourceName: speech.Key(), Amplitude: t.AmplitudePercentToRaw(50)}
		periods[i].Time = i * 1000
		periods[i].TrackStart[0], periods[i].TrackEnd[0] = tr, tr
	}
	periods[len(texts)].Time = len(texts) * 1000
	return periods
}

func fakePCM(context.Context, nativespeech.Request) (*nativespeech.PCM, error) {
	return &nativespeech.PCM{SampleRate: 22050, Channels: 1, Samples: make([]int16, 2205)}, nil
}

func TestNewRuntime_NoSpeech(ts *testing.T) {
	rt, err := NewRuntime(context.Background(), make([]t.Period, 2), 44100, fakePCM)
	if err != nil || rt != nil {
		ts.Fatalf("got %v, %v; want nil runtime", rt, err)
	}
}

func TestNewRuntime_SynthesizesEachUtteranceOnce(ts *testing.T) {
	var calls atomic.Int32
	synth := func(ctx context.Context, req nativespeech.Request) (*nativespeech.PCM, error) {
		calls.Add(1)
		return fakePCM(ctx, req)
	}
	rt, err := NewRuntime(context.Background(), speakPeriods("a", "b", "a"), 44100, synth)
	if err != nil {
		ts.Fatal(err)
	}
	defer rt.Close()
	if calls.Load() != 2 {
		ts.Fatalf("synthesized %d times, want 2", calls.Load())
	}
}

func TestNewRuntime_PropagatesErrors(ts *testing.T) {
	tests := []struct {
		err  error
		want string
	}{
		{nativespeech.ErrUnsupported, "on Linux install espeak-ng"},
		{&nativespeech.VoiceNotFoundError{Name: "x"}, "is not installed"},
		{errors.New("boom"), "synthesis failed: boom"},
	}
	for _, tt := range tests {
		synth := func(context.Context, nativespeech.Request) (*nativespeech.PCM, error) { return nil, tt.err }
		_, err := NewRuntime(context.Background(), speakPeriods("a"), 44100, synth)
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			ts.Fatalf("error = %v, want %q", err, tt.want)
		}
	}
}

func TestNewRuntime_RejectsEmptyAudio(ts *testing.T) {
	synth := func(context.Context, nativespeech.Request) (*nativespeech.PCM, error) {
		return &nativespeech.PCM{SampleRate: 22050, Channels: 1}, nil
	}
	if _, err := NewRuntime(context.Background(), speakPeriods("a"), 44100, synth); err == nil {
		ts.Fatal("empty audio must fail")
	}
}

func TestAssemble_ConvertsToStereoWAV(ts *testing.T) {
	speech := t.Speech{Text: " one "}
	segments := map[nativespeech.Request]*nativespeech.PCM{
		speechRequest(speech): {SampleRate: 1000, Channels: 1, Samples: []int16{1, 2}},
	}
	wav, err := assemble(speech, segments)
	if err != nil {
		ts.Fatal(err)
	}
	if frames := (len(wav) - 44) / 4; frames != 2 {
		ts.Fatalf("frames = %d, want 2", frames)
	}
	sample := func(frame, ch int) int16 {
		off := 44 + frame*4 + ch*2
		return int16(uint16(wav[off]) | uint16(wav[off+1])<<8)
	}
	if sample(0, 0) != 1 || sample(0, 1) != 1 || sample(1, 0) != 2 || sample(1, 1) != 2 {
		ts.Fatal("mono samples must be copied to both channels")
	}
}

func TestNewRuntime_PassesSpeakConfig(ts *testing.T) {
	config := t.SpeechConfig{Name: "gentle", Warmth: 30, Softness: 45, DeEsser: 20, Pitch: -1.5, Compression: 25, Fade: 0.8, Normalize: true}
	periods := speakPeriods("Relax.")
	tr := periods[0].TrackStart[0]
	tr.Speech.Config = config
	tr.SourceName = tr.Speech.Key()
	periods[0].TrackStart[0], periods[0].TrackEnd[0] = tr, tr

	var got nativespeech.Request
	synthesize := func(ctx context.Context, req nativespeech.Request) (*nativespeech.PCM, error) {
		got = req
		return fakePCM(ctx, req)
	}
	if _, err := NewRuntime(context.Background(), periods, 44100, synthesize); err != nil {
		ts.Fatal(err)
	}
	want := nativespeech.PostProcessing{Warmth: 30, Softness: 45, DeEsser: 20, PitchShiftSemitones: -1.5, Compression: 25, Fade: 800 * time.Millisecond, Normalize: true}
	if got.PostProcessing != want {
		ts.Fatalf("PostProcessing = %+v, want %+v", got.PostProcessing, want)
	}
}
