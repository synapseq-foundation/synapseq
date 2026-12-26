// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package effects

import (
	"math"

	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

func (p *Processor) ApplyDoppler(channel *t.Channel, effect t.Effect, increment int) int {
	return int(math.Round(float64(increment) * p.DopplerFactor(channel, effect)))
}

// ApplyDopplerIncrements scales every oscillator increment of a multi-voice
// source by one Doppler factor, advancing the Doppler LFO only once.
func (p *Processor) ApplyDopplerIncrements(channel *t.Channel, effect t.Effect, increments [4]int) [4]int {
	factor := p.DopplerFactor(channel, effect)
	for index, increment := range increments {
		increments[index] = int(math.Round(float64(increment) * factor))
	}
	return increments
}

// DopplerFactor advances the Doppler LFO and returns the instantaneous
// playback-rate multiplier. It is shared by generated oscillators and PCM
// sources so their depth and waveform semantics stay identical.
func (p *Processor) DopplerFactor(channel *t.Channel, effect t.Effect) float64 {
	if effect.Type != t.EffectDoppler {
		return 1
	}

	p.advanceEffectPhase(channel)
	return p.calcDopplerFactor(WaveformMorphFromChannel(channel), channel.Effect.Offset, effect.Intensity)
}

func (p *Processor) calcDopplerFactor(waveform WaveformMorph, offset int, intensity t.IntensityType) float64 {
	inten := float64(intensity)
	if inten < 0 {
		inten = 0
	}
	if inten > 1 {
		inten = 1
	}

	lfoNorm := p.WaveformValueForMorph(waveform, offset) / float64(t.WaveTableAmplitude)

	depth := 0.05 * inten
	return 1.0 + (depth * lfoNorm)
}
