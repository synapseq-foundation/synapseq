// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package audio

import (
	"context"
	"errors"
	"strings"
	"testing"

	nativespeech "github.com/synapseq-foundation/native-speech"

	tl "github.com/synapseq-foundation/synapseq/v4/internal/timeline"
	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

func renderSpeak(ts *testing.T, synth func(context.Context, nativespeech.Request) (*nativespeech.PCM, error), periods []t.Period) ([]int, error) {
	ts.Helper()
	for i := 0; i+1 < len(periods); i++ {
		if err := tl.AdjustPeriods(&periods[i], &periods[i+1]); err != nil {
			ts.Fatal(err)
		}
	}
	renderer, err := NewAudioRenderer(periods, &AudioRendererOptions{SampleRate: 8000, Volume: 100, Synthesize: synth})
	if err != nil {
		return nil, err
	}
	var out []int
	err = renderer.Render(func(samples []int) error {
		out = append(out, samples...)
		return nil
	})
	return out, err
}

// constantSpeech returns 0.5 s of a constant level.
func constantSpeech(context.Context, nativespeech.Request) (*nativespeech.PCM, error) {
	samples := make([]int16, 4000)
	for i := range samples {
		samples[i] = 10000
	}
	return &nativespeech.PCM{SampleRate: 8000, Channels: 1, Samples: samples}, nil
}

func speakAt(ms int, text string) t.Period {
	speech := t.Speech{Text: text}
	tr := t.Track{Type: t.TrackSpeak, Speech: speech, SourceName: speech.Key(), Amplitude: t.AmplitudePercentToRaw(100), Waveform: t.WaveformSine}
	var p t.Period
	p.Time = ms
	p.TrackStart[0], p.TrackEnd[0] = tr, tr
	return p
}

func TestRender_SpeakStartsAtFullLevelAndPlaysOnce(ts *testing.T) {
	var silent t.Period
	silent.TrackStart[0] = t.Track{Type: t.TrackSilence}
	silent.TrackEnd[0] = silent.TrackStart[0]
	end := t.Period{Time: 3000}

	periods := []t.Period{silent, speakAt(1000, "a"), end}
	out, err := renderSpeak(ts, constantSpeech, periods)
	if err != nil {
		ts.Fatal(err)
	}
	frame := func(ms int) int { return out[(ms*8)*2] }

	if frame(900) != 0 {
		ts.Fatalf("speech leaked before its period: %d", frame(900))
	}
	// Period changes apply at render-chunk boundaries, like every track.
	onset := -1
	for i := 8000; i < 8000+t.BufferSize+1; i++ {
		if out[i*2] != 0 {
			onset = i
			break
		}
	}
	if onset < 0 {
		ts.Fatal("speech did not start within one render chunk of its period")
	}
	if out[onset*2] != frame(1300) {
		ts.Fatalf("speech must start at full level: onset %d, steady %d", out[onset*2], frame(1300))
	}
	if frame(1700) != 0 {
		ts.Fatalf("speech must play once and stop: %d", frame(1700))
	}
}

func TestRender_SpeakSchedulesAndRestartsPerEntry(ts *testing.T) {
	// Two speak tracks in one preset: one at the start, one after 1 s that
	// repeats once after 0.5 s of silence. The preset is entered twice.
	entry := func(ms int) t.Period {
		p := speakAt(ms, "a")
		second := t.Speech{Text: "b"}
		tr := t.Track{Type: t.TrackSpeak, Speech: second, SourceName: second.Key(), Schedule: t.Schedule{Delay: 1, Repeat: 1, Every: 0.5},
			Amplitude: t.AmplitudePercentToRaw(100), Waveform: t.WaveformSine}
		p.TrackStart[1], p.TrackEnd[1] = tr, tr
		return p
	}
	out, err := renderSpeak(ts, constantSpeech, []t.Period{entry(0), entry(3000), {Time: 6000}})
	if err != nil {
		ts.Fatal(err)
	}
	// Channel levels add up; each utterance is 0.5 s long.
	frame := func(ms int) int { return out[(ms*8)*2] }
	for _, base := range []int{0, 3000} {
		on := []int{250, 1250, 2250}
		off := []int{750, 1750, 2750}
		for _, ms := range on {
			if frame(base+ms) == 0 {
				ts.Fatalf("entry at %d ms: silent at %d ms, want speech", base, base+ms)
			}
		}
		for _, ms := range off {
			if frame(base+ms) != 0 {
				ts.Fatalf("entry at %d ms: speech at %d ms, want silence", base, base+ms)
			}
		}
	}
}

func TestRender_SpeakFailureIsRenderError(ts *testing.T) {
	failing := func(context.Context, nativespeech.Request) (*nativespeech.PCM, error) {
		return nil, errors.New("engine down")
	}
	_, err := renderSpeak(ts, failing, []t.Period{speakAt(0, "a"), {Time: 1000}})
	if err == nil || !strings.Contains(err.Error(), "engine down") {
		ts.Fatalf("error = %v", err)
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
