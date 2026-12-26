// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package timeline

import (
	"math"
	"strings"
	"testing"

	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

func TestMaxPeriodSteps(ts *testing.T) {
	tests := []struct {
		durationMs int
		want       int
	}{
		{0, 0},
		{4_999, 0},
		{10_000, 0},
		{15_000, 1},
		{30_000, 2},
		{60_000, 5},
		{180_000, 12},
		{600_000, 12},
	}

	for _, test := range tests {
		if got := MaxPeriodSteps(test.durationMs); got != test.want {
			ts.Fatalf("MaxPeriodSteps(%d) = %d, want %d", test.durationMs, got, test.want)
		}
	}
}

func TestCrossfadeDuration(ts *testing.T) {
	tests := []struct {
		availableMs int
		want        int
	}{
		{-1, 0},
		{0, 0},
		{750, 750},
		{7_500, 7_500},
		{29_999, 29_999},
		{30_000, 30_000},
		{60_000, 30_000},
	}

	for _, test := range tests {
		if got := CrossfadeDuration(test.availableMs); got != test.want {
			ts.Fatalf("CrossfadeDuration(%d) = %d, want %d", test.availableMs, got, test.want)
		}
	}
}

func TestAdjustPeriods_NormalCopy(ts *testing.T) {
	var last, next t.Period

	last.TrackStart[0] = t.Track{Type: t.TrackBinauralBeat, Carrier: 300, Resonance: 10, Amplitude: t.AmplitudePercentToRaw(10), Waveform: t.WaveformSine}
	last.TrackEnd[0] = t.Track{Type: t.TrackBinauralBeat, Carrier: 310, Resonance: 11, Amplitude: t.AmplitudePercentToRaw(12), Waveform: t.WaveformSine}
	next.TrackStart[0] = t.Track{Type: t.TrackBinauralBeat, Carrier: 350, Resonance: 12, Amplitude: t.AmplitudePercentToRaw(15), Waveform: t.WaveformSine}

	if err := AdjustPeriods(&last, &next); err != nil {
		ts.Fatalf("unexpected error: %v", err)
	}
	if last.TrackEnd[0] != next.TrackStart[0] {
		ts.Fatalf("carry-forward mismatch: last.TrackEnd != next.TrackStart\nlast=%+v\nnext=%+v", last.TrackEnd[0], next.TrackStart[0])
	}
}

func TestAdjustPeriods_FadeInFromSilence(ts *testing.T) {
	var last, next t.Period

	last.TrackStart[0] = t.Track{Type: t.TrackSilence, Waveform: t.WaveformSquare}
	last.TrackEnd[0] = t.Track{Type: t.TrackSilence}
	next.TrackStart[0] = t.Track{Type: t.TrackMonauralBeat, Carrier: 200, Resonance: 6, Amplitude: t.AmplitudePercentToRaw(25), Waveform: t.WaveformTriangle}

	if err := AdjustPeriods(&last, &next); err != nil {
		ts.Fatalf("unexpected error: %v", err)
	}

	got := last.TrackStart[0]
	if got.Type != t.TrackMonauralBeat || got.Amplitude != [2]t.AmplitudeType{} || got.Carrier != 200 || got.Resonance != 6 || got.Waveform != t.WaveformTriangle {
		ts.Fatalf("fade-in not applied as expected: %+v", got)
	}
	if last.TrackEnd[0] != next.TrackStart[0] {
		ts.Fatalf("carry-forward mismatch after fade-in: last.TrackEnd != next.TrackStart\nlast=%+v\nnext=%+v", last.TrackEnd[0], next.TrackStart[0])
	}
}

func TestAdjustPeriods_FadeOutToSilence(ts *testing.T) {
	var last, next t.Period

	last.TrackStart[0] = t.Track{Type: t.TrackAmbiance, Carrier: 200, Resonance: 5, Amplitude: t.AmplitudePercentToRaw(50), Waveform: t.WaveformSquare, Effect: t.Effect{Type: t.EffectPan, Intensity: t.IntensityPercentToRaw(70)}}
	last.TrackEnd[0] = last.TrackStart[0]
	next.TrackStart[0] = t.Track{Type: t.TrackSilence}

	if err := AdjustPeriods(&last, &next); err != nil {
		ts.Fatalf("unexpected error: %v", err)
	}

	if next.TrackStart[0].Type != t.TrackSilence || next.TrackStart[0].Carrier != 200 || next.TrackStart[0].Resonance != 5 || next.TrackStart[0].Effect.Intensity != t.IntensityPercentToRaw(70) {
		ts.Fatalf("fade-out not applied as expected: %+v", next.TrackStart[0])
	}
	if last.TrackEnd[0] != next.TrackStart[0] {
		ts.Fatalf("carry-forward mismatch after fade-out: last.TrackEnd != next.TrackStart\nlast=%+v\nnext=%+v", last.TrackEnd[0], next.TrackStart[0])
	}
}

func TestAdjustPeriods_AllowsWaveformChangeWhileOn(ts *testing.T) {
	var last, next t.Period

	last.TrackStart[0] = t.Track{Type: t.TrackBinauralBeat, Amplitude: t.AmplitudePercentToRaw(10), Waveform: t.WaveformSine}
	last.TrackEnd[0] = t.Track{Type: t.TrackBinauralBeat, Amplitude: t.AmplitudePercentToRaw(10), Waveform: t.WaveformSine}
	next.TrackStart[0] = t.Track{Type: t.TrackBinauralBeat, Amplitude: t.AmplitudePercentToRaw(12), Waveform: t.WaveformTriangle}

	if err := AdjustPeriods(&last, &next); err != nil {
		ts.Fatalf("unexpected error when changing waveform: %v", err)
	}
	if last.TrackEnd[0].Waveform != t.WaveformTriangle {
		ts.Fatalf("waveform was not carried forward: got %v", last.TrackEnd[0].Waveform)
	}
	if last.TrackEnd[0] != next.TrackStart[0] {
		ts.Fatalf("carry-forward mismatch after waveform change: last.TrackEnd != next.TrackStart\nlast=%+v\nnext=%+v", last.TrackEnd[0], next.TrackStart[0])
	}
}

func TestAdjustPeriods_FadesInNewEffectByIntensity(ts *testing.T) {
	var last, next t.Period

	last.TrackStart[0] = t.Track{Type: t.TrackBinauralBeat, Carrier: 200, Resonance: 8, Amplitude: t.AmplitudePercentToRaw(20), Waveform: t.WaveformSine, Effect: t.Effect{Type: t.EffectOff}}
	last.TrackEnd[0] = last.TrackStart[0]
	next.TrackStart[0] = t.Track{Type: t.TrackBinauralBeat, Carrier: 220, Resonance: 10, Amplitude: t.AmplitudePercentToRaw(25), Waveform: t.WaveformSine, Effect: t.Effect{Type: t.EffectPan, Value: 3, Intensity: t.IntensityPercentToRaw(70)}}

	if err := AdjustPeriods(&last, &next); err != nil {
		ts.Fatalf("unexpected error: %v", err)
	}

	if last.CrossfadeOut[0].Active || next.CrossfadeIn[0].Active {
		ts.Fatalf("unexpected crossfade metadata: out=%+v in=%+v", last.CrossfadeOut[0], next.CrossfadeIn[0])
	}
	startEffect := last.TrackStart[0].Effect
	if startEffect.Type != t.EffectPan || startEffect.Value != 3 || startEffect.Intensity != 0 {
		ts.Fatalf("fade-in start effect mismatch: %+v", startEffect)
	}
	if last.TrackEnd[0] != next.TrackStart[0] {
		ts.Fatalf("carry-forward mismatch after effect fade-in: last.TrackEnd != next.TrackStart\nlast=%+v\nnext=%+v", last.TrackEnd[0], next.TrackStart[0])
	}
	if last.TrackEnd[0].Effect.Type != t.EffectPan || last.TrackEnd[0].Effect.Value != 3 || last.TrackEnd[0].Effect.Intensity != t.IntensityPercentToRaw(70) {
		ts.Fatalf("fade-in end effect mismatch: %+v", last.TrackEnd[0].Effect)
	}
}

func TestAdjustPeriods_FadesOutRemovedEffectByIntensity(ts *testing.T) {
	var last, next t.Period

	last.TrackStart[0] = t.Track{Type: t.TrackBinauralBeat, Carrier: 200, Resonance: 8, Amplitude: t.AmplitudePercentToRaw(20), Waveform: t.WaveformSine, Effect: t.Effect{Type: t.EffectModulation, Value: 4, Intensity: t.IntensityPercentToRaw(60)}}
	last.TrackEnd[0] = last.TrackStart[0]
	next.TrackStart[0] = t.Track{Type: t.TrackBinauralBeat, Carrier: 220, Resonance: 10, Amplitude: t.AmplitudePercentToRaw(25), Waveform: t.WaveformSine, Effect: t.Effect{Type: t.EffectOff}}

	if err := AdjustPeriods(&last, &next); err != nil {
		ts.Fatalf("unexpected error: %v", err)
	}

	if last.CrossfadeOut[0].Active || next.CrossfadeIn[0].Active {
		ts.Fatalf("unexpected crossfade metadata: out=%+v in=%+v", last.CrossfadeOut[0], next.CrossfadeIn[0])
	}
	if last.TrackStart[0].Effect.Type != t.EffectModulation || last.TrackStart[0].Effect.Value != 4 || last.TrackStart[0].Effect.Intensity != t.IntensityPercentToRaw(60) {
		ts.Fatalf("fade-out start effect mismatch: %+v", last.TrackStart[0].Effect)
	}
	if last.TrackEnd[0] != next.TrackStart[0] {
		ts.Fatalf("carry-forward mismatch after effect fade-out: last.TrackEnd != next.TrackStart\nlast=%+v\nnext=%+v", last.TrackEnd[0], next.TrackStart[0])
	}
	if last.TrackEnd[0].Effect.Type != t.EffectModulation || last.TrackEnd[0].Effect.Value != 4 || last.TrackEnd[0].Effect.Intensity != 0 {
		ts.Fatalf("fade-out end effect mismatch: %+v", last.TrackEnd[0].Effect)
	}
}

func TestAdjustPeriods_CreatesBoundaryCrossfades(ts *testing.T) {
	makePer := func(trackStart, trackEnd, nextStart t.Track) (t.Period, t.Period) {
		var last, next t.Period
		last.TrackStart[0] = trackStart
		last.TrackEnd[0] = trackEnd
		next.TrackStart[0] = nextStart
		return last, next
	}

	tests := []struct {
		name string
		tr0  t.Track
		tr1  t.Track
		tr2  t.Track
		out  bool
		in   bool
	}{
		{"turn off directly", t.Track{Type: t.TrackBinauralBeat, Amplitude: t.AmplitudePercentToRaw(10), Waveform: t.WaveformSine}, t.Track{Type: t.TrackBinauralBeat, Amplitude: t.AmplitudePercentToRaw(10), Waveform: t.WaveformSine}, t.Track{Type: t.TrackOff}, true, false},
		{"turn on directly", t.Track{Type: t.TrackOff}, t.Track{Type: t.TrackOff}, t.Track{Type: t.TrackBinauralBeat, Amplitude: t.AmplitudePercentToRaw(10), Waveform: t.WaveformSine}, false, true},
		{"change type while on", t.Track{Type: t.TrackBinauralBeat, Amplitude: t.AmplitudePercentToRaw(10), Waveform: t.WaveformSine}, t.Track{Type: t.TrackBinauralBeat, Amplitude: t.AmplitudePercentToRaw(10), Waveform: t.WaveformSine}, t.Track{Type: t.TrackMonauralBeat, Amplitude: t.AmplitudePercentToRaw(12), Waveform: t.WaveformSine}, true, true},
		{"change effect type while on", t.Track{Type: t.TrackAmbiance, SourceName: "rain", Amplitude: t.AmplitudePercentToRaw(20), Waveform: t.WaveformSine, Effect: t.Effect{Type: t.EffectPan}}, t.Track{Type: t.TrackAmbiance, SourceName: "rain", Amplitude: t.AmplitudePercentToRaw(20), Waveform: t.WaveformSine, Effect: t.Effect{Type: t.EffectPan}}, t.Track{Type: t.TrackAmbiance, SourceName: "rain", Amplitude: t.AmplitudePercentToRaw(25), Waveform: t.WaveformSine, Effect: t.Effect{Type: t.EffectModulation}}, true, true},
		{"change ambiance while on", t.Track{Type: t.TrackAmbiance, SourceName: "rain", Amplitude: t.AmplitudePercentToRaw(20), Waveform: t.WaveformSine}, t.Track{Type: t.TrackAmbiance, SourceName: "rain", Amplitude: t.AmplitudePercentToRaw(20), Waveform: t.WaveformSine}, t.Track{Type: t.TrackAmbiance, SourceName: "river", Amplitude: t.AmplitudePercentToRaw(25), Waveform: t.WaveformSine}, true, true},
		{"change music while on", t.Track{Type: t.TrackMusic, SourceName: "meditation", Amplitude: t.AmplitudePercentToRaw(20), Waveform: t.WaveformSine}, t.Track{Type: t.TrackMusic, SourceName: "meditation", Amplitude: t.AmplitudePercentToRaw(20), Waveform: t.WaveformSine}, t.Track{Type: t.TrackMusic, SourceName: "bells", Amplitude: t.AmplitudePercentToRaw(25), Waveform: t.WaveformSine}, true, true},
		{"change music to tone while on", t.Track{Type: t.TrackMusic, SourceName: "meditation", Amplitude: t.AmplitudePercentToRaw(20), Waveform: t.WaveformSine}, t.Track{Type: t.TrackMusic, SourceName: "meditation", Amplitude: t.AmplitudePercentToRaw(20), Waveform: t.WaveformSine}, t.Track{Type: t.TrackPureTone, Carrier: 200, Amplitude: t.AmplitudePercentToRaw(25), Waveform: t.WaveformSine}, true, true},
		{"change tone to music while on", t.Track{Type: t.TrackPureTone, Carrier: 200, Amplitude: t.AmplitudePercentToRaw(20), Waveform: t.WaveformSine}, t.Track{Type: t.TrackPureTone, Carrier: 200, Amplitude: t.AmplitudePercentToRaw(20), Waveform: t.WaveformSine}, t.Track{Type: t.TrackMusic, SourceName: "bells", Amplitude: t.AmplitudePercentToRaw(25), Waveform: t.WaveformSine}, true, true},
	}

	for _, test := range tests {
		last, next := makePer(test.tr0, test.tr1, test.tr2)
		if err := AdjustPeriods(&last, &next); err != nil {
			ts.Fatalf("%s: unexpected error: %v", test.name, err)
		}
		if last.CrossfadeOut[0].Active != test.out {
			ts.Fatalf("%s: unexpected fade-out metadata: %+v", test.name, last.CrossfadeOut[0])
		}
		if next.CrossfadeIn[0].Active != test.in {
			ts.Fatalf("%s: unexpected fade-in metadata: %+v", test.name, next.CrossfadeIn[0])
		}
		if test.out && last.CrossfadeOut[0].Track != test.tr1 {
			ts.Fatalf("%s: fade-out track mismatch: got %+v want %+v", test.name, last.CrossfadeOut[0].Track, test.tr1)
		}
		if test.in && next.CrossfadeIn[0].Track != test.tr2 {
			ts.Fatalf("%s: fade-in track mismatch: got %+v want %+v", test.name, next.CrossfadeIn[0].Track, test.tr2)
		}
	}
}

func TestAdjustPeriods_ValidatesStepsAgainstDuration(ts *testing.T) {
	var last, next t.Period
	last.Time = 120_000
	next.Time = 150_000
	last.Steps = 3
	last.TrackStart[0] = t.Track{Type: t.TrackBinauralBeat, Amplitude: t.AmplitudePercentToRaw(10), Waveform: t.WaveformSine}
	last.TrackEnd[0] = last.TrackStart[0]
	next.TrackStart[0] = last.TrackStart[0]

	err := AdjustPeriods(&last, &next)
	if err == nil {
		ts.Fatal("expected steps validation error, got nil")
	}
	if !strings.Contains(err.Error(), "uses 3 steps") {
		ts.Fatalf("expected steps error message, got: %v", err)
	}
}

func TestAdjustPeriods_AllowsStepsWithinDurationLimit(ts *testing.T) {
	var last, next t.Period
	last.Time = 120_000
	next.Time = 180_000
	last.Steps = 5
	last.TrackStart[0] = t.Track{Type: t.TrackBinauralBeat, Amplitude: t.AmplitudePercentToRaw(10), Waveform: t.WaveformSine}
	last.TrackEnd[0] = last.TrackStart[0]
	next.TrackStart[0] = last.TrackStart[0]

	if err := AdjustPeriods(&last, &next); err != nil {
		ts.Fatalf("unexpected error for valid steps: %v", err)
	}
}

func TestStepAlpha(ts *testing.T) {
	assertAlmostEqual(ts, StepAlpha(0.5, t.TransitionSteady, 0), 0.5, 0.000001)
	assertAlmostEqual(ts, StepAlpha(1.0/3.0, t.TransitionSteady, 1), 1.0, 0.000001)
	assertAlmostEqual(ts, StepAlpha(2.0/3.0, t.TransitionSteady, 1), 0.0, 0.000001)
	assertAlmostEqual(ts, StepAlpha(1.0, t.TransitionSteady, 1), 1.0, 0.000001)
}

func assertAlmostEqual(ts *testing.T, got, want, tolerance float64) {
	ts.Helper()

	if math.Abs(got-want) > tolerance {
		ts.Fatalf("unexpected value: got %.6f want %.6f", got, want)
	}
}

func TestIsochronicModeCrossfade(ts *testing.T) {
	standard := t.Track{Type: t.TrackIsochronicBeat, Carrier: 220, Resonance: 10, Amplitude: t.AmplitudePercentToRaw(10)}
	explicit := standard
	explicit.ToneModifier = t.IsochronicModifier{}
	short := standard
	short.ToneModifier = t.IsochronicModifier{Mode: t.IsochronicShort}
	if requiresBoundaryCrossfade(standard, explicit) {
		ts.Fatal("implicit standard differs")
	}
	if !requiresBoundaryCrossfade(standard, short) {
		ts.Fatal("missing mode crossfade")
	}
}

func TestWideIsochronicTransitions(ts *testing.T) {
	wide := t.Track{Type: t.TrackIsochronicBeat, Carrier: 220, Resonance: 10, Amplitude: t.AmplitudePercentToRaw(10), ToneModifier: t.IsochronicModifier{Mode: t.IsochronicWide}}
	if requiresBoundaryCrossfade(wide, wide) {
		ts.Fatal("same mode crossfades")
	}
	for _, mode := range []t.IsochronicMode{t.IsochronicStandard, t.IsochronicShort} {
		other := wide
		other.ToneModifier = t.IsochronicModifier{Mode: mode}
		if !requiresBoundaryCrossfade(wide, other) || !requiresBoundaryCrossfade(other, wide) {
			ts.Fatal("missing mode crossfade")
		}
	}
}

func TestAdjustPeriods_SpaceChangeRampsWithoutCrossfade(ts *testing.T) {
	var last, next t.Period

	last.TrackStart[0] = t.Track{Type: t.TrackPinkNoise, Amplitude: t.AmplitudePercentToRaw(10), Space: t.Space{Name: t.SpaceHalo, Speed: 10}}
	last.TrackEnd[0] = last.TrackStart[0]
	next.TrackStart[0] = t.Track{Type: t.TrackPinkNoise, Amplitude: t.AmplitudePercentToRaw(10), Space: t.Space{Name: t.SpaceSweep, Speed: 40}}

	if err := AdjustPeriods(&last, &next); err != nil {
		ts.Fatalf("unexpected error: %v", err)
	}
	if last.CrossfadeOut[0].Active || next.CrossfadeIn[0].Active {
		ts.Fatalf("space change must ramp, not crossfade: out=%+v in=%+v", last.CrossfadeOut[0], next.CrossfadeIn[0])
	}
	if last.TrackStart[0].Space.Name != t.SpaceHalo || last.TrackEnd[0].Space != next.TrackStart[0].Space {
		ts.Fatalf("expected halo -> sweep ramp, got %+v -> %+v", last.TrackStart[0].Space, last.TrackEnd[0].Space)
	}
}

func TestAdjustPeriods_TrackChangeWithSpaceStillCrossfades(ts *testing.T) {
	var last, next t.Period

	last.TrackStart[0] = t.Track{Type: t.TrackPinkNoise, Amplitude: t.AmplitudePercentToRaw(10), Space: t.Space{Name: t.SpaceHalo, Speed: 10}}
	last.TrackEnd[0] = last.TrackStart[0]
	next.TrackStart[0] = t.Track{Type: t.TrackPureTone, Carrier: 200, Amplitude: t.AmplitudePercentToRaw(10), Waveform: t.WaveformSine, Space: t.Space{Name: t.SpaceSweep, Speed: 40}}

	if err := AdjustPeriods(&last, &next); err != nil {
		ts.Fatalf("unexpected error: %v", err)
	}
	if !last.CrossfadeOut[0].Active || !next.CrossfadeIn[0].Active {
		ts.Fatal("expected boundary crossfade for a track type change")
	}
	if last.CrossfadeOut[0].Track.Space.Name != t.SpaceHalo || next.CrossfadeIn[0].Track.Space.Name != t.SpaceSweep {
		ts.Fatalf("expected each crossfade side to keep its space: out=%+v in=%+v", last.CrossfadeOut[0].Track.Space, next.CrossfadeIn[0].Track.Space)
	}
}

func TestAdjustPeriods_SilenceInheritsSpace(ts *testing.T) {
	var last, next t.Period

	last.TrackStart[0] = t.Track{Type: t.TrackSilence}
	last.TrackEnd[0] = t.Track{Type: t.TrackSilence}
	next.TrackStart[0] = t.Track{Type: t.TrackPinkNoise, Amplitude: t.AmplitudePercentToRaw(10), Space: t.Space{Name: t.SpaceWings, Speed: 25}}

	if err := AdjustPeriods(&last, &next); err != nil {
		ts.Fatalf("unexpected error: %v", err)
	}
	if last.TrackStart[0].Space != next.TrackStart[0].Space {
		ts.Fatalf("expected fade-in to inherit space, got %+v", last.TrackStart[0].Space)
	}
}
