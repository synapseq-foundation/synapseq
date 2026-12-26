// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package audio

import (
	"math"
	"testing"

	audiosync "github.com/synapseq-foundation/synapseq/v4/internal/audio/sync"
	wt "github.com/synapseq-foundation/synapseq/v4/internal/audio/wavetable"
	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

func TestCompileRenderPlanBuildsTemporalWindows(ts *testing.T) {
	periods := []t.Period{{Time: 0}, {Time: 500}, {Time: 1250}, {Time: 2000}}

	plan := compileRenderPlan(periods, 44100)

	if plan.totalFrames != 88200 {
		ts.Fatalf("unexpected total frame count: got %d, want %d", plan.totalFrames, 88200)
	}

	if len(plan.windows) != len(periods) {
		ts.Fatalf("unexpected window count: got %d, want %d", len(plan.windows), len(periods))
	}

	expected := []renderWindow{
		{PeriodIndex: 0, StartMs: 0, EndMs: 500},
		{PeriodIndex: 1, StartMs: 500, EndMs: 1250},
		{PeriodIndex: 2, StartMs: 1250, EndMs: 2000},
		{PeriodIndex: 3, StartMs: 2000, EndMs: 2000},
	}

	for index, want := range expected {
		if got := plan.windows[index]; got != want {
			ts.Fatalf("unexpected window %d: got %+v, want %+v", index, got, want)
		}
	}
}

func TestRenderPlanPeriodIndexAtAdvancesAcrossWindows(ts *testing.T) {
	plan := compileRenderPlan([]t.Period{{Time: 0}, {Time: 500}, {Time: 1250}, {Time: 2000}}, 44100)

	tests := []struct {
		name      string
		timeMs    int
		startFrom int
		want      int
	}{
		{name: "initial window", timeMs: 0, startFrom: 0, want: 0},
		{name: "before second window", timeMs: 499, startFrom: 0, want: 0},
		{name: "second window", timeMs: 500, startFrom: 0, want: 1},
		{name: "third window", timeMs: 1250, startFrom: 1, want: 2},
		{name: "near end", timeMs: 1999, startFrom: 2, want: 2},
	}

	for _, tc := range tests {
		if got := plan.periodIndexAt(tc.timeMs, tc.startFrom); got != tc.want {
			ts.Fatalf("%s: unexpected period index: got %d, want %d", tc.name, got, tc.want)
		}
	}
}

func TestRenderPlanCueResolvesInterpolatedTrackState(ts *testing.T) {
	var p0, p1 t.Period
	p0.Time = 0
	p1.Time = 1000
	p0.TrackStart[0] = t.Track{
		Type:      t.TrackBinauralBeat,
		Amplitude: t.AmplitudePercentToRaw(10),
		Carrier:   200,
		Resonance: 8,
		Waveform:  t.WaveformSine,
		Effect: t.Effect{
			Type:      t.EffectModulation,
			Value:     2,
			Intensity: t.IntensityPercentToRaw(20),
		},
	}
	p0.TrackEnd[0] = t.Track{
		Type:      t.TrackBinauralBeat,
		Amplitude: t.AmplitudePercentToRaw(30),
		Carrier:   300,
		Resonance: 12,
		Waveform:  t.WaveformTriangle,
		Effect: t.Effect{
			Type:      t.EffectModulation,
			Value:     4,
			Intensity: t.IntensityPercentToRaw(60),
		},
	}

	plan := compileRenderPlan([]t.Period{p0, p1}, 44100)
	cue := plan.cue(0, 500)
	channel := cue.Channels[0]

	assertAlmostEqual(ts, channel.Track.Carrier, 250, 0.0001)
	assertAlmostEqual(ts, channel.Track.Resonance, 10, 0.0001)
	assertAlmostEqual(ts, channel.Track.Effect.Value, 3, 0.0001)
	assertAlmostEqual(ts, float64(channel.Track.Effect.Intensity), float64(t.IntensityPercentToRaw(40)), 0.0001)
	assertAlmostEqual(ts, channel.WaveformAlpha, 0.5, 0.0001)
	if channel.Amplitude[0] != int(channel.Track.Amplitude[0]) || channel.Amplitude[1] != int(channel.Track.Amplitude[1]) {
		ts.Fatalf("unexpected amplitude state: got %v", channel.Amplitude)
	}
	if channel.Increment[0] != frequencyToIncrement(44100, 255) || channel.Increment[1] != frequencyToIncrement(44100, 245) {
		ts.Fatalf("unexpected increment state: got %v", channel.Increment)
	}
	if channel.EffectStep != frequencyToIncrement(44100, 3) {
		ts.Fatalf("unexpected effect step: got %d", channel.EffectStep)
	}
	if channel.WaveformStart != wt.SineID || channel.WaveformEnd != wt.TriangleID {
		ts.Fatalf("unexpected waveform state: got %v -> %v", channel.WaveformStart, channel.WaveformEnd)
	}
}

func TestRenderPlanCueResolvesHarmonicBoxIncrements(ts *testing.T) {
	var p0, p1 t.Period
	p1.Time = 1000
	p0.TrackStart[0] = t.Track{Type: t.TrackHarmonicBox, Amplitude: t.AmplitudePercentToRaw(15), Carrier: 300, Resonance: 12, Waveform: t.WaveformSine}
	p0.TrackEnd[0] = t.Track{Type: t.TrackHarmonicBox, Amplitude: t.AmplitudePercentToRaw(15), Carrier: 300, Resonance: 8, Waveform: t.WaveformSine}

	channel := compileRenderPlan([]t.Period{p0, p1}, 44100).cue(0, 500).Channels[0]

	want := [4]int{
		frequencyToIncrement(44100, 305),
		frequencyToIncrement(44100, 295),
		frequencyToIncrement(44100, 275),
		frequencyToIncrement(44100, 285),
	}
	if channel.Increment != want {
		ts.Fatalf("unexpected harmonic box increments: got %v, want %v", channel.Increment, want)
	}
}

func TestRenderPlanPreResolvesCustomWaveforms(ts *testing.T) {
	registry, err := wt.Compile([]t.WaveformDefinition{{Name: "pulse", Points: []float64{-1, 1}}})
	if err != nil {
		ts.Fatalf("Compile error: %v", err)
	}
	customID, _ := registry.Lookup("pulse")

	var period, end t.Period
	period.Time = 0
	end.Time = 1000
	period.TrackStart[0] = t.Track{Type: t.TrackPureTone, Waveform: "pulse", Carrier: 200, Amplitude: t.AmplitudePercentToRaw(10)}
	period.TrackEnd[0] = period.TrackStart[0]

	plan := compileRenderPlanWithWaveforms([]t.Period{period, end}, 44100, registry)
	cue := plan.cue(0, 500)
	if cue.Channels[0].WaveformStart != customID || cue.Channels[0].WaveformEnd != customID {
		ts.Fatalf("custom waveform was not pre-resolved: %+v", cue.Channels[0])
	}
}

func TestRenderPlanMorphsBetweenCustomAndBuiltInWaveforms(ts *testing.T) {
	registry, err := wt.Compile([]t.WaveformDefinition{
		{Name: "pulse", Points: []float64{-1, 1}},
		{Name: "soft", Points: []float64{-0.5, 0.5}},
	})
	if err != nil {
		ts.Fatalf("Compile error: %v", err)
	}
	pulseID, _ := registry.Lookup("pulse")
	softID, _ := registry.Lookup("soft")
	tests := []struct {
		name      string
		start     t.WaveformName
		end       t.WaveformName
		wantStart wt.ID
		wantEnd   wt.ID
	}{
		{name: "custom to built-in", start: "pulse", end: t.WaveformSine, wantStart: pulseID, wantEnd: wt.SineID},
		{name: "built-in to custom", start: t.WaveformTriangle, end: "pulse", wantStart: wt.TriangleID, wantEnd: pulseID},
		{name: "custom to custom", start: "pulse", end: "soft", wantStart: pulseID, wantEnd: softID},
	}

	for _, test := range tests {
		ts.Run(test.name, func(ts *testing.T) {
			var period, end t.Period
			period.Time = 0
			end.Time = 1000
			period.TrackStart[0] = t.Track{Type: t.TrackPureTone, Waveform: test.start, Carrier: 200, Amplitude: t.AmplitudePercentToRaw(10)}
			period.TrackEnd[0] = period.TrackStart[0]
			period.TrackEnd[0].Waveform = test.end

			plan := compileRenderPlanWithWaveforms([]t.Period{period, end}, 44100, registry)
			channel := plan.cue(0, 500).Channels[0]
			if channel.WaveformStart != test.wantStart || channel.WaveformEnd != test.wantEnd {
				ts.Fatalf("unexpected waveform morph: %d -> %d", channel.WaveformStart, channel.WaveformEnd)
			}
			if channel.WaveformAlpha != 0.5 {
				ts.Fatalf("unexpected waveform morph alpha: got %f, want 0.5", channel.WaveformAlpha)
			}
		})
	}
}

func TestRenderPlanCueInterpolatesEffectIntensityFadeIn(ts *testing.T) {
	var p0, p1 t.Period
	p0.Time = 0
	p1.Time = 1000
	p0.TrackStart[0] = t.Track{
		Type:      t.TrackBinauralBeat,
		Amplitude: t.AmplitudePercentToRaw(20),
		Carrier:   200,
		Resonance: 8,
		Waveform:  t.WaveformSine,
		Effect:    t.Effect{Type: t.EffectPan, Value: 2, Intensity: 0},
	}
	p0.TrackEnd[0] = p0.TrackStart[0]
	p0.TrackEnd[0].Effect.Intensity = t.IntensityPercentToRaw(60)

	plan := compileRenderPlan([]t.Period{p0, p1}, 44100)
	effect := plan.cue(0, 500).Channels[0].Track.Effect

	if effect.Type != t.EffectPan || effect.Value != 2 {
		ts.Fatalf("unexpected effect identity: %+v", effect)
	}
	assertAlmostEqual(ts, float64(effect.Intensity), float64(t.IntensityPercentToRaw(30)), 0.0001)
}

func TestRenderPlanCueInterpolatesEffectIntensityFadeOut(ts *testing.T) {
	var p0, p1 t.Period
	p0.Time = 0
	p1.Time = 1000
	p0.TrackStart[0] = t.Track{
		Type:      t.TrackBinauralBeat,
		Amplitude: t.AmplitudePercentToRaw(20),
		Carrier:   200,
		Resonance: 8,
		Waveform:  t.WaveformSine,
		Effect:    t.Effect{Type: t.EffectModulation, Value: 4, Intensity: t.IntensityPercentToRaw(60)},
	}
	p0.TrackEnd[0] = p0.TrackStart[0]
	p0.TrackEnd[0].Effect.Intensity = 0

	plan := compileRenderPlan([]t.Period{p0, p1}, 44100)
	effect := plan.cue(0, 500).Channels[0].Track.Effect

	if effect.Type != t.EffectModulation || effect.Value != 4 {
		ts.Fatalf("unexpected effect identity: %+v", effect)
	}
	assertAlmostEqual(ts, float64(effect.Intensity), float64(t.IntensityPercentToRaw(30)), 0.0001)
}

func TestRenderPlanCueInterpolatesShiftSeparationAndIntensity(ts *testing.T) {
	var p0, p1 t.Period
	p0.Time = 0
	p1.Time = 1000
	p0.TrackStart[0] = t.Track{
		Type:      t.TrackPureTone,
		Amplitude: t.AmplitudePercentToRaw(20),
		Carrier:   300,
		Waveform:  t.WaveformSine,
		Effect:    t.Effect{Type: t.EffectShift, Value: 4, Intensity: t.IntensityPercentToRaw(20)},
	}
	p0.TrackEnd[0] = p0.TrackStart[0]
	p0.TrackEnd[0].Effect.Value = 12
	p0.TrackEnd[0].Effect.Intensity = t.IntensityPercentToRaw(60)

	plan := compileRenderPlan([]t.Period{p0, p1}, 44100)
	cue := plan.cue(0, 500).Channels[0]

	if cue.Track.Effect.Type != t.EffectShift || cue.Track.Effect.Value != 8 {
		ts.Fatalf("unexpected interpolated shift effect: %+v", cue.Track.Effect)
	}
	assertAlmostEqual(ts, float64(cue.Track.Effect.Intensity), float64(t.IntensityPercentToRaw(40)), 0.0001)
}

func TestRenderPlanCueAppliesFullBoundaryCrossfadeDuration(ts *testing.T) {
	var p0, p1, p2 t.Period
	p0.Time = 0
	p1.Time = 60_000
	p2.Time = 120_000

	outTrack := t.Track{Type: t.TrackBinauralBeat, Amplitude: t.AmplitudePercentToRaw(40), Carrier: 200, Resonance: 8, Waveform: t.WaveformSine}
	inTrack := t.Track{Type: t.TrackMonauralBeat, Amplitude: t.AmplitudePercentToRaw(30), Carrier: 220, Resonance: 6, Waveform: t.WaveformTriangle}
	p0.TrackStart[0] = outTrack
	p0.TrackEnd[0] = outTrack
	p0.CrossfadeOut[0] = t.TrackCrossfade{Active: true, Track: outTrack}
	p1.TrackStart[0] = inTrack
	p1.TrackEnd[0] = inTrack
	p1.CrossfadeIn[0] = t.TrackCrossfade{Active: true, Track: inTrack}

	plan := compileRenderPlan([]t.Period{p0, p1, p2}, 44100)

	outCue := plan.cue(0, 45_000).Channels[0]
	assertAlmostEqual(ts, float64(outCue.Track.Amplitude[0]), float64(outTrack.Amplitude[0])*0.5, 0.0001)
	assertAlmostEqual(ts, float64(outCue.Track.Amplitude[1]), float64(outTrack.Amplitude[1])*0.5, 0.0001)
	if !outCue.Crossfade.Active || outCue.Crossfade.Direction != audiosync.CrossfadeOut {
		ts.Fatalf("expected active fade-out cue, got %+v", outCue.Crossfade)
	}
	if outCue.Track.Type != t.TrackBinauralBeat {
		ts.Fatalf("unexpected fade-out track type: got %v", outCue.Track.Type)
	}

	inCue := plan.cue(1, 75_000).Channels[0]
	assertAlmostEqual(ts, float64(inCue.Track.Amplitude[0]), float64(inTrack.Amplitude[0])*0.5, 0.0001)
	assertAlmostEqual(ts, float64(inCue.Track.Amplitude[1]), float64(inTrack.Amplitude[1])*0.5, 0.0001)
	if !inCue.Crossfade.Active || inCue.Crossfade.Direction != audiosync.CrossfadeIn {
		ts.Fatalf("expected active fade-in cue, got %+v", inCue.Crossfade)
	}
	if inCue.Track.Type != t.TrackMonauralBeat {
		ts.Fatalf("unexpected fade-in track type: got %v", inCue.Track.Type)
	}

	fullCue := plan.cue(1, 90_000).Channels[0]
	assertAlmostEqual(ts, float64(fullCue.Track.Amplitude[0]), float64(inTrack.Amplitude[0]), 0.0001)
	assertAlmostEqual(ts, float64(fullCue.Track.Amplitude[1]), float64(inTrack.Amplitude[1]), 0.0001)
}

func TestRenderPlanCueClampsBoundaryCrossfadeToShortPeriod(ts *testing.T) {
	var p0, p1, p2 t.Period
	p0.Time = 0
	p1.Time = 10_000
	p2.Time = 20_000

	outTrack := t.Track{Type: t.TrackBinauralBeat, Amplitude: t.AmplitudePercentToRaw(40), Carrier: 200, Resonance: 8, Waveform: t.WaveformSine}
	inTrack := t.Track{Type: t.TrackMonauralBeat, Amplitude: t.AmplitudePercentToRaw(30), Carrier: 220, Resonance: 6, Waveform: t.WaveformTriangle}
	p0.TrackStart[0] = outTrack
	p0.TrackEnd[0] = outTrack
	p0.CrossfadeOut[0] = t.TrackCrossfade{Active: true, Track: outTrack}
	p1.TrackStart[0] = inTrack
	p1.TrackEnd[0] = inTrack
	p1.CrossfadeIn[0] = t.TrackCrossfade{Active: true, Track: inTrack}

	plan := compileRenderPlan([]t.Period{p0, p1, p2}, 44100)

	outCue := plan.cue(0, 5_000).Channels[0]
	assertAlmostEqual(ts, float64(outCue.Track.Amplitude[0]), float64(outTrack.Amplitude[0])*0.5, 0.0001)

	inCue := plan.cue(1, 15_000).Channels[0]
	assertAlmostEqual(ts, float64(inCue.Track.Amplitude[0]), float64(inTrack.Amplitude[0])*0.5, 0.0001)
}

func TestRenderPlanCueCrossfadesDifferentSourceNames(ts *testing.T) {
	var p0, p1, p2 t.Period
	p0.Time = 0
	p1.Time = 60_000
	p2.Time = 120_000

	rain := t.Track{Type: t.TrackAmbiance, SourceName: "rain", Amplitude: t.AmplitudePercentToRaw(40), Waveform: t.WaveformSine}
	river := t.Track{Type: t.TrackAmbiance, SourceName: "river", Amplitude: t.AmplitudePercentToRaw(30), Waveform: t.WaveformSine}
	p0.TrackStart[0] = rain
	p0.TrackEnd[0] = rain
	p0.CrossfadeOut[0] = t.TrackCrossfade{Active: true, Track: rain}
	p1.TrackStart[0] = river
	p1.TrackEnd[0] = river
	p1.CrossfadeIn[0] = t.TrackCrossfade{Active: true, Track: river}

	plan := compileRenderPlan([]t.Period{p0, p1, p2}, 44100)

	outCue := plan.cue(0, 45_000).Channels[0]
	if outCue.Track.SourceName != "rain" {
		ts.Fatalf("expected outgoing ambiance rain, got %q", outCue.Track.SourceName)
	}
	assertAlmostEqual(ts, float64(outCue.Track.Amplitude[0]), float64(rain.Amplitude[0])*0.5, 0.0001)

	inCue := plan.cue(1, 75_000).Channels[0]
	if inCue.Track.SourceName != "river" {
		ts.Fatalf("expected incoming ambiance river, got %q", inCue.Track.SourceName)
	}
	assertAlmostEqual(ts, float64(inCue.Track.Amplitude[0]), float64(river.Amplitude[0])*0.5, 0.0001)
}

func assertAlmostEqual(ts *testing.T, got, want, tolerance float64) {
	ts.Helper()

	if math.Abs(got-want) > tolerance {
		ts.Fatalf("unexpected value: got %.6f want %.6f", got, want)
	}
}

func TestRenderPlanCueRampsSpace(ts *testing.T) {
	orbit := t.Space{Name: t.SpaceOrbit, Speed: 10}
	zen := t.Space{Name: t.SpaceZen, Speed: 50}
	tests := []struct {
		name      string
		start     t.Space
		end       t.Space
		wantSpeed float64
	}{
		{name: "path to path", start: orbit, end: zen, wantSpeed: 10},
		{name: "path to none", start: orbit, end: t.Space{}, wantSpeed: 10},
		{name: "none to path", start: t.Space{}, end: zen, wantSpeed: 0},
		{name: "same path speed ramp", start: orbit, end: t.Space{Name: t.SpaceOrbit, Speed: 30}, wantSpeed: 20},
	}

	for _, test := range tests {
		ts.Run(test.name, func(ts *testing.T) {
			var period, end t.Period
			end.Time = 1000
			period.TrackStart[0] = t.Track{Type: t.TrackPinkNoise, Amplitude: t.AmplitudePercentToRaw(10), Space: test.start}
			period.TrackEnd[0] = period.TrackStart[0]
			period.TrackEnd[0].Space = test.end

			channel := compileRenderPlan([]t.Period{period, end}, 44100).cue(0, 500).Channels[0]
			if channel.SpaceStart != test.start || channel.SpaceEnd != test.end || channel.SpaceAlpha != 0.5 {
				ts.Fatalf("unexpected space morph: %+v -> %+v at %f", channel.SpaceStart, channel.SpaceEnd, channel.SpaceAlpha)
			}
			if channel.Track.Space.Speed != test.wantSpeed {
				ts.Fatalf("unexpected interpolated speed: got %f, want %f", channel.Track.Space.Speed, test.wantSpeed)
			}
		})
	}
}

func TestRenderPlanCrossfadeSidesKeepTheirSpace(ts *testing.T) {
	var period, end t.Period
	end.Time = 10000
	period.TrackStart[0] = t.Track{Type: t.TrackPinkNoise, Amplitude: t.AmplitudePercentToRaw(10)}
	period.TrackEnd[0] = period.TrackStart[0]
	period.CrossfadeOut[0] = t.TrackCrossfade{Active: true, Track: t.Track{Type: t.TrackPinkNoise, Amplitude: t.AmplitudePercentToRaw(10), Space: t.Space{Name: t.SpaceSpiral, Speed: 30}}}

	channel := compileRenderPlan([]t.Period{period, end}, 44100).cue(0, 9900).Channels[0]
	want := t.Space{Name: t.SpaceSpiral, Speed: 30}
	if channel.SpaceStart != want || channel.SpaceEnd != want || channel.SpaceAlpha != 0 {
		ts.Fatalf("expected fixed spiral space on crossfade side, got %+v -> %+v at %f", channel.SpaceStart, channel.SpaceEnd, channel.SpaceAlpha)
	}
}
