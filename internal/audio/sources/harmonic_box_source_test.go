// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package sources

import (
	"testing"

	efx "github.com/synapseq-foundation/synapseq/v4/internal/audio/effects"
	wt "github.com/synapseq-foundation/synapseq/v4/internal/audio/wavetable"
	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

func TestHarmonicBoxSampleMixesACLeftAndBDRight(ts *testing.T) {
	processor := efx.NewProcessor(44100, wt.Init())
	source := NewHarmonicBox(Signal{Waveform: efx.WaveformMorph{Start: wt.SineID, End: wt.SineID}})

	quarter := int(t.SineTableSize/4) * t.PhasePrecision
	phases := [4]int{quarter, 0, 3 * quarter, 2 * quarter}
	left, right := source.Sample(processor, phases)

	sample := func(phase int) int { return processor.WaveformSampleForMorph(source.waveform, phase) }
	if want := (sample(phases[0]) + sample(phases[2])) >> 1; left != want {
		ts.Fatalf("unexpected left sample: got %d, want %d", left, want)
	}
	if want := (sample(phases[1]) + sample(phases[3])) >> 1; right != want {
		ts.Fatalf("unexpected right sample: got %d, want %d", right, want)
	}
}
