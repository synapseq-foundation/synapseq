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
		{nativespeech.ErrUnsupported, "only available on macOS and Windows"},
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

func TestNewRuntime_SharesSegmentsAcrossUtterances(ts *testing.T) {
	var calls atomic.Int32
	synth := func(ctx context.Context, req nativespeech.Request) (*nativespeech.PCM, error) {
		calls.Add(1)
		return fakePCM(ctx, req)
	}
	rt, err := NewRuntime(context.Background(), speakPeriods("a {1s} b", "b {2s} a", "c"), 44100, synth)
	if err != nil {
		ts.Fatal(err)
	}
	defer rt.Close()
	if calls.Load() != 3 {
		ts.Fatalf("synthesized %d segments, want 3 (a, b, c)", calls.Load())
	}
}

func TestAssemble_InsertsExactPauses(ts *testing.T) {
	speech := t.Speech{Text: "{250ms}one {1.5s} two"}
	one := &nativespeech.PCM{SampleRate: 1000, Channels: 1, Samples: []int16{1, 1}}
	two := &nativespeech.PCM{SampleRate: 1000, Channels: 2, Samples: []int16{2, 3}}
	segments := map[nativespeech.Request]*nativespeech.PCM{
		segmentRequest(speech, "one"): one,
		segmentRequest(speech, "two"): two,
	}
	wav, err := assemble(speech, segments)
	if err != nil {
		ts.Fatal(err)
	}
	frames := (len(wav) - 44) / 4
	if want := 250 + 2 + 1500 + 1; frames != want {
		ts.Fatalf("frames = %d, want %d", frames, want)
	}
	sample := func(frame, ch int) int16 {
		off := 44 + frame*4 + ch*2
		return int16(uint16(wav[off]) | uint16(wav[off+1])<<8)
	}
	if sample(249, 0) != 0 || sample(250, 0) != 1 || sample(251, 1) != 1 || sample(252, 0) != 0 || sample(1751, 1) != 0 || sample(1752, 0) != 2 || sample(1752, 1) != 3 {
		ts.Fatal("segments or pauses are misplaced")
	}
}

func TestAssemble_RejectsMixedSampleRates(ts *testing.T) {
	speech := t.Speech{Text: "one {1s} two"}
	segments := map[nativespeech.Request]*nativespeech.PCM{
		segmentRequest(speech, "one"): {SampleRate: 1000, Channels: 1, Samples: []int16{1}},
		segmentRequest(speech, "two"): {SampleRate: 2000, Channels: 1, Samples: []int16{1}},
	}
	if _, err := assemble(speech, segments); err == nil {
		ts.Fatal("mixed sample rates must fail")
	}
}
