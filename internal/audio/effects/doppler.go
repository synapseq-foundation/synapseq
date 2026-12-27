// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package effects

import (
	"math"

	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

const (
	// dopplerMaxDepth is the frequency deviation at intensity 100 (±20%).
	dopplerMaxDepth = 0.20
	// Below dopplerMinRateHz the depth fades to zero, so a stopped LFO never
	// leaves a constant detune or an unbounded PCM drift.
	dopplerMinRateHz = 0.1
)

func (p *Processor) ApplyDoppler(channel *t.Channel, effect t.Effect, increment int) int {
	return int(math.Round(float64(increment) * p.DopplerFactor(channel, effect)))
}

// ApplyDopplerIncrements adds one shared deviation, derived from the carrier,
// to every oscillator of a multi-voice source so the differences between
// voices (the beats) stay constant. The first two increments are the voices
// centred on the carrier.
func (p *Processor) ApplyDopplerIncrements(channel *t.Channel, effect t.Effect, increments [4]int) [4]int {
	carrier := float64(increments[0]+increments[1]) / 2
	deviation := int(math.Round(carrier * (p.DopplerFactor(channel, effect) - 1)))
	for index, increment := range increments {
		increments[index] = max(0, increment+deviation)
	}
	return increments
}

// DopplerFactor advances the Doppler LFO and returns the instantaneous
// playback-rate multiplier shared by generated oscillators and PCM sources.
func (p *Processor) DopplerFactor(channel *t.Channel, effect t.Effect) float64 {
	if effect.Type != t.EffectDoppler {
		return 1
	}

	p.advanceEffectPhase(channel)
	return p.calcDopplerFactor(WaveformMorphFromChannel(channel), channel.Effect.Offset, effect.Intensity, effect.Value)
}

func (p *Processor) calcDopplerFactor(waveform WaveformMorph, offset int, intensity t.IntensityType, rate float64) float64 {
	depth := dopplerMaxDepth * min(max(float64(intensity), 0), 1) * min(max(rate/dopplerMinRateHz, 0), 1)
	if depth == 0 {
		return 1
	}
	lfo := p.WaveformValueForMorph(waveform, offset) / float64(t.WaveTableAmplitude)
	return 1 + depth*lfo
}
