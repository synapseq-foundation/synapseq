// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package effects

import (
	"math"

	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

// Full-spectrum SSB frequency shifter using a polyphase IIR all-pass Hilbert pair
// (Olli Niemitalo, public domain). Left moves up and right down by Value/2.
const (
	shiftAllpassSections = 4
	// Intensity 100 is an equal dry/shifted mix, where the beating between the
	// original and shifted components is deepest.
	shiftMaxWet          = 0.5
	shiftSmoothingTimeMs = 8.0
	twoPi                = 2 * math.Pi
)

var (
	shiftInPhaseGains    = squaredGains([shiftAllpassSections]float64{0.4021921162426, 0.8561710882420, 0.9722909545651, 0.9952884791278})
	shiftQuadratureGains = squaredGains([shiftAllpassSections]float64{0.6923878, 0.9360654322959, 0.9882295226860, 0.9987488452737})
)

type allpassSection struct {
	x1, x2 float64
	y1, y2 float64
}

type allpassChain [shiftAllpassSections]allpassSection

type quadratureFilter struct {
	inPhase         allpassChain
	quadrature      allpassChain
	quadratureDelay float64
}

type shiftState struct {
	left        quadratureFilter
	right       quadratureFilter
	phase       float64
	separation  float64
	intensity   float64
	initialized bool
}

// ApplyShift frequency-shifts each stereo channel independently.
func (p *Processor) ApplyShift(ch int, effect t.Effect, left, right int) (int, int) {
	if ch < 0 || ch >= len(p.shiftStates) {
		return left, right
	}

	state := &p.shiftStates[ch]
	cos, sin, intensity := state.advance(p, effect)
	wet := intensity * shiftMaxWet
	inLeft, quadLeft := state.left.process(float64(left))
	inRight, quadRight := state.right.process(float64(right))

	outLeft := mixShift(inLeft, inLeft*cos-quadLeft*sin, wet)
	outRight := mixShift(inRight, inRight*cos+quadRight*sin, wet)
	return state.finish(outLeft, outRight, left, right)
}

// ApplyShiftMono is ApplyShift with the same sample on both channels.
func (p *Processor) ApplyShiftMono(ch int, effect t.Effect, sample int) (int, int) {
	if ch < 0 || ch >= len(p.shiftStates) {
		return sample, sample
	}

	state := &p.shiftStates[ch]
	cos, sin, intensity := state.advance(p, effect)
	wet := intensity * shiftMaxWet
	inPhase, quadrature := state.left.process(float64(sample))

	outLeft := mixShift(inPhase, inPhase*cos-quadrature*sin, wet)
	outRight := mixShift(inPhase, inPhase*cos+quadrature*sin, wet)
	return state.finish(outLeft, outRight, sample, sample)
}

// ResetShift clears the shift and prism state for one sequencer channel.
func (p *Processor) ResetShift(ch int) {
	if ch < 0 || ch >= len(p.shiftStates) {
		return
	}
	p.shiftStates[ch] = shiftState{}
}

func (state *shiftState) advance(p *Processor, effect t.Effect) (cos, sin, intensity float64) {
	targetIntensity := min(max(float64(effect.Intensity), 0), 1)
	if !state.initialized {
		state.separation = effect.Value
		state.intensity = targetIntensity
		state.initialized = true
	} else {
		state.separation += (effect.Value - state.separation) * p.shiftSmoothing
		state.intensity += (targetIntensity - state.intensity) * p.shiftSmoothing
	}

	sin, cos = math.Sincos(state.phase)

	state.phase += math.Pi * state.separation / float64(p.sampleRate)
	if state.phase >= twoPi || state.phase < 0 {
		state.phase = math.Mod(state.phase, twoPi)
		if state.phase < 0 {
			state.phase += twoPi
		}
	}
	return cos, sin, state.intensity
}

func (state *shiftState) finish(left, right float64, originalLeft, originalRight int) (int, int) {
	if math.IsNaN(left+right) || math.IsInf(left+right, 0) {
		*state = shiftState{}
		return originalLeft, originalRight
	}
	return int(math.Round(left)), int(math.Round(right))
}

func mixShift(dry, shifted, wet float64) float64 {
	return dry + (shifted-dry)*wet
}

func (filter *quadratureFilter) process(sample float64) (inPhase, quadrature float64) {
	inPhase = filter.inPhase.process(&shiftInPhaseGains, sample)
	quadrature = filter.quadratureDelay
	filter.quadratureDelay = filter.quadrature.process(&shiftQuadratureGains, sample)
	return inPhase, quadrature
}

func (chain *allpassChain) process(gains *[shiftAllpassSections]float64, sample float64) float64 {
	for index := range chain {
		section := &chain[index]
		output := gains[index]*(sample+section.y2) - section.x2
		section.x2, section.x1 = section.x1, sample
		section.y2, section.y1 = section.y1, output
		sample = output
	}
	return sample
}

func squaredGains(coefficients [shiftAllpassSections]float64) [shiftAllpassSections]float64 {
	for index, coefficient := range coefficients {
		coefficients[index] = coefficient * coefficient
	}
	return coefficients
}

func shiftSmoothingCoefficient(sampleRate int) float64 {
	if sampleRate <= 0 {
		return 1
	}
	return 1 - math.Exp(-1000/(shiftSmoothingTimeMs*float64(sampleRate)))
}
