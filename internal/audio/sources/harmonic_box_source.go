// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package sources

import efx "github.com/synapseq-foundation/synapseq/v4/internal/audio/effects"

// HarmonicBox renders Harmonic Box X: voices A and C on the left channel,
// B and D on the right, each pair averaged to keep the binaural headroom.
type HarmonicBox struct {
	waveform efx.WaveformMorph
}

func NewHarmonicBox(signal Signal) HarmonicBox {
	return HarmonicBox{waveform: signal.Waveform}
}

// Sample takes the A, B, C and D phases in that order.
func (source HarmonicBox) Sample(processor *efx.Processor, phases [4]int) (int, int) {
	a := processor.WaveformSampleForMorph(source.waveform, phases[0])
	b := processor.WaveformSampleForMorph(source.waveform, phases[1])
	c := processor.WaveformSampleForMorph(source.waveform, phases[2])
	d := processor.WaveformSampleForMorph(source.waveform, phases[3])
	return (a + c) >> 1, (b + d) >> 1
}
