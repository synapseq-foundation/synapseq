// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package effects

import (
	"math"
	"testing"

	wt "github.com/synapseq-foundation/synapseq/v4/internal/audio/wavetable"
	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

func TestApplyDopplerIgnoresOtherEffects(ts *testing.T) {
	processor := newTestProcessor()
	channel := &t.Channel{Effect: t.EffectState{Offset: 123, Increment: t.PhasePrecision}}

	got := processor.ApplyDoppler(channel, t.Effect{Type: t.EffectPan, Intensity: 1}, 456)
	if got != 456 {
		ts.Fatalf("unexpected increment for non-doppler effect: got %d, want 456", got)
	}
	if channel.Effect.Offset != 123 {
		ts.Fatalf("unexpected phase advance for non-doppler effect: got %d, want 123", channel.Effect.Offset)
	}
}

func TestApplyDopplerIncrementsAdvancesPhaseOnceAndSharesDeviation(ts *testing.T) {
	processor := newTestProcessor()
	step := int(t.SineTableSize/4) * t.PhasePrecision
	channel := &t.Channel{Effect: t.EffectState{Increment: step}}

	got := processor.ApplyDopplerIncrements(channel, t.Effect{Type: t.EffectDoppler, Value: 8, Intensity: 1}, [4]int{1100, 900, 500, 700})
	if channel.Effect.Offset != step {
		ts.Fatalf("unexpected doppler phase advance: got %d, want %d", channel.Effect.Offset, step)
	}
	factor := processor.calcDopplerFactor(WaveformMorph{}, step, 1, 8)
	deviation := int(math.Round(1000 * (factor - 1)))
	want := [4]int{1100 + deviation, 900 + deviation, 500 + deviation, 700 + deviation}
	if got != want {
		ts.Fatalf("unexpected doppler increments: got %v, want %v", got, want)
	}
}

func TestApplyDopplerIncrementsNeverGoNegative(ts *testing.T) {
	processor := newTestProcessor()
	channel := &t.Channel{Effect: t.EffectState{Increment: int(3*t.SineTableSize/4) * t.PhasePrecision}}

	got := processor.ApplyDopplerIncrements(channel, t.Effect{Type: t.EffectDoppler, Value: 8, Intensity: 1}, [4]int{100000, 100000, 1, 0})
	if got[2] != 0 || got[3] != 0 {
		ts.Fatalf("increments below zero were not clamped: %v", got)
	}
}

func TestDopplerFactorFadesOutAtZeroRate(ts *testing.T) {
	processor := newTestProcessor()
	offset := int(t.SineTableSize/4) * t.PhasePrecision
	for _, tc := range []struct{ rate, want float64 }{
		{0, 1},
		{dopplerMinRateHz / 2, 1 + dopplerMaxDepth/2},
		{dopplerMinRateHz, 1 + dopplerMaxDepth},
		{8, 1 + dopplerMaxDepth},
	} {
		got := processor.calcDopplerFactor(WaveformMorph{}, offset, 1, tc.rate)
		if math.Abs(got-tc.want) > 1e-3 {
			ts.Errorf("rate %.3f: factor %.5f, want %.5f", tc.rate, got, tc.want)
		}
	}
}

func TestApplyDopplerUsesTrackWaveform(ts *testing.T) {
	processor := newTestProcessor()
	channel := &t.Channel{
		Track:  t.Track{Waveform: t.WaveformSquare},
		Effect: t.EffectState{Increment: t.PhasePrecision},
	}

	got := processor.ApplyDoppler(channel, t.Effect{Type: t.EffectDoppler, Value: 8, Intensity: 1}, 100)
	if got != 120 {
		ts.Fatalf("unexpected square-wave doppler increment: got %d, want 120", got)
	}

	sineFactor := processor.calcDopplerFactor(
		WaveformMorph{Start: wt.SineID, End: wt.SineID},
		t.PhasePrecision,
		1,
		8,
	)
	if got == int(math.Round(100*sineFactor)) {
		ts.Fatalf("doppler ignored the track waveform: got %d", got)
	}
}

func TestApplyDopplerMorphsTrackWaveforms(ts *testing.T) {
	processor := newTestProcessor()
	channel := &t.Channel{
		WaveformStart: int(wt.SineID),
		WaveformEnd:   int(wt.SquareID),
		WaveformAlpha: 0.5,
		Effect:        t.EffectState{Increment: t.PhasePrecision},
	}

	got := processor.ApplyDoppler(channel, t.Effect{Type: t.EffectDoppler, Value: 8, Intensity: 1}, 100)
	sine := float64(processor.waveTables[int(wt.SineID)][1])
	square := float64(processor.waveTables[int(wt.SquareID)][1])
	waveformValue := sine + (square-sine)*0.5
	want := int(math.Round(100 * (1 + dopplerMaxDepth*waveformValue/float64(t.WaveTableAmplitude))))
	if got != want {
		ts.Fatalf("unexpected morphed doppler increment: got %d, want %d", got, want)
	}
}
