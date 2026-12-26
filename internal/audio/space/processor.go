// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package space

import (
	"math"

	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

// kernelUpdateFrames is how often the moving HRIR is recomputed.
const kernelUpdateFrames = 32

// Morph describes the spatial movement of one channel across a period ramp.
type Morph struct {
	Start t.Space
	End   t.Space
	Alpha float64
}

// MorphFromChannel returns the spatial ramp currently synchronized into a channel.
func MorphFromChannel(channel *t.Channel) Morph {
	return Morph{Start: channel.SpaceStart, End: channel.SpaceEnd, Alpha: channel.SpaceAlpha}
}

// Active reports whether either side of the ramp moves the sound.
func (morph Morph) Active() bool {
	return morph.Start.Active() || morph.End.Active()
}

type channelState struct {
	phase   float64
	history []float64
	cursor  int
	kernel  [hrirEars][]float64
	frames  int

	// kernelStep slides kernel toward the next target one sample at a time,
	// so updates every kernelUpdateFrames never step the filter abruptly.
	kernelStep   [hrirEars][]float64
	kernelTarget [hrirEars][]float64
	ready        bool

	// Per-ear fractional delay lines applied after the core convolution.
	delayLines  [hrirEars][]float64
	delayCursor int
	delayFrom   [hrirEars]float64
	delayTo     [hrirEars]float64
}

// Processor renders HRTF spatial movement for every sequencer channel.
type Processor struct {
	sampleRate int
	registry   *Registry
	delaySize  int
	states     [t.NumberOfChannels]channelState
}

// NewProcessor creates a spatial processor for one render.
func NewProcessor(sampleRate int, registry *Registry) *Processor {
	taps := registry.hrir.taps
	processor := &Processor{
		sampleRate: sampleRate,
		registry:   registry,
		delaySize:  int(math.Ceil(registry.hrir.maxDelay)) + sincTaps,
	}
	for ch := range processor.states {
		state := &processor.states[ch]
		state.history = make([]float64, 2*taps)
		state.kernel = [hrirEars][]float64{make([]float64, taps), make([]float64, taps)}
		state.kernelStep = [hrirEars][]float64{make([]float64, taps), make([]float64, taps)}
		state.kernelTarget = [hrirEars][]float64{make([]float64, taps), make([]float64, taps)}
		state.delayLines = [hrirEars][]float64{make([]float64, processor.delaySize), make([]float64, processor.delaySize)}
	}
	return processor
}

// Apply moves one stereo sample along the channel path. The signal is summed to
// mono, because HRTF models a single point source, convolved with the
// minimum-phase response for the current position, and delayed per ear by the
// interaural arrival time. Channels without space are returned unchanged.
//
// When a path starts or stops, the source glides from the centre of the head,
// where the output equals the mono input exactly, so the spatial and original
// signals are never mixed out of time.
func (p *Processor) Apply(ch int, morph Morph, left, right int) (int, int) {
	if !morph.Active() {
		return left, right
	}

	state := &p.states[ch]
	taps := p.registry.hrir.taps
	mono := (float64(left) + float64(right)) / 2
	state.history[state.cursor] = mono
	state.history[state.cursor+taps] = mono

	wet, speed := morph.wetAndSpeed()
	if !state.ready || state.frames == 0 {
		p.updateKernel(state, morph, wet)
	}

	var coreLeft, coreRight float64
	newest := state.cursor + taps
	kernelLeft, kernelRight := state.kernel[0], state.kernel[1]
	stepLeft, stepRight := state.kernelStep[0], state.kernelStep[1]
	for tap := range taps {
		sample := state.history[newest-tap]
		coreLeft += sample * kernelLeft[tap]
		coreRight += sample * kernelRight[tap]
		kernelLeft[tap] += stepLeft[tap]
		kernelRight[tap] += stepRight[tap]
	}

	// Delays glide linearly between kernel updates so arrival times never jump.
	progress := float64(state.frames) / kernelUpdateFrames
	outLeft := p.delayed(state, 0, coreLeft, state.delayFrom[0]+(state.delayTo[0]-state.delayFrom[0])*progress)
	outRight := p.delayed(state, 1, coreRight, state.delayFrom[1]+(state.delayTo[1]-state.delayFrom[1])*progress)
	state.delayCursor = (state.delayCursor + 1) % p.delaySize

	state.cursor = (state.cursor + 1) % taps
	state.frames = (state.frames + 1) % kernelUpdateFrames
	state.phase += SpeedToHz(speed) / float64(p.sampleRate)
	state.phase -= math.Floor(state.phase)

	// Restore the original stereo image as the path fades out at the centre.
	dry := 1 - wet
	return int(math.Round(outLeft + (float64(left)-mono)*dry)),
		int(math.Round(outRight + (float64(right)-mono)*dry))
}

// updateKernel recomputes the core and delay targets for the current position.
// The distance from the centre is scaled by the wet amount of the ramp.
func (p *Processor) updateKernel(state *channelState, morph Morph, wet float64) {
	x, y := p.position(morph, state.phase)
	radius := math.Min(1, math.Hypot(x, y)) * wet
	azimuth := math.Atan2(x, y) * 180 / math.Pi

	var delays [hrirEars]float64
	p.registry.hrir.interpolate(azimuth, radius, &state.kernelTarget, &delays)
	for ear := range hrirEars {
		if !state.ready {
			copy(state.kernel[ear], state.kernelTarget[ear])
			clear(state.kernelStep[ear])
			continue
		}
		for tap, target := range state.kernelTarget[ear] {
			state.kernelStep[ear][tap] = (target - state.kernel[ear][tap]) / kernelUpdateFrames
		}
	}
	if state.ready {
		state.delayFrom = state.delayTo
	} else {
		state.delayFrom = delays
	}
	state.delayTo = delays
	state.ready = true
}

// delayed writes sample into an ear's delay line and reads it back delayed by
// a fractional number of samples. Delays of at least sincReach samples use the
// windowed-sinc interpolator, whose high-frequency response barely depends on
// the fraction, so moving sources do not flutter in the treble. Shorter delays,
// only reached near the centre of the head, use 4-point Lagrange; both are
// exact on whole samples, so switching between them at sincReach is seamless.
func (p *Processor) delayed(state *channelState, ear int, sample, delay float64) float64 {
	line := state.delayLines[ear]
	line[state.delayCursor] = sample
	at := func(offset int) float64 {
		return line[((state.delayCursor-offset)%p.delaySize+p.delaySize)%p.delaySize]
	}

	delay = math.Max(0, math.Min(delay, float64(p.delaySize-sincTaps)))
	if delay >= sincReach {
		whole := int(delay)
		weights := sincWeights(delay - float64(whole))
		var out float64
		for tap, weight := range weights {
			out += weight * at(whole+tap-sincReach)
		}
		return out
	}

	base := max(int(delay)-1, 0)
	position := delay - float64(base)
	w0 := -(position - 1) * (position - 2) * (position - 3) / 6
	w1 := position * (position - 2) * (position - 3) / 2
	w2 := -position * (position - 1) * (position - 3) / 2
	w3 := position * (position - 1) * (position - 2) / 6
	return w0*at(base) + w1*at(base+1) + w2*at(base+2) + w3*at(base+3)
}

// Reset clears the path phase and convolution history for one channel.
func (p *Processor) Reset(ch int) {
	state := &p.states[ch]
	state.phase = 0
	state.cursor = 0
	state.frames = 0
	state.ready = false
	state.delayCursor = 0
	clear(state.history)
	clear(state.delayLines[0])
	clear(state.delayLines[1])
}

// position returns the ramped position: between two paths it interpolates the
// positions; when only one side moves, that side's path is used.
func (p *Processor) position(morph Morph, phase float64) (float64, float64) {
	switch {
	case morph.Start.Active() && morph.End.Active():
		startX, startY := p.registry.Position(morph.Start.Name, phase)
		endX, endY := p.registry.Position(morph.End.Name, phase)
		return startX + (endX-startX)*morph.Alpha, startY + (endY-startY)*morph.Alpha
	case morph.Start.Active():
		return p.registry.Position(morph.Start.Name, phase)
	default:
		return p.registry.Position(morph.End.Name, phase)
	}
}

// wetAndSpeed returns the spatial mix amount and movement speed for the ramp.
// A path that starts or stops crossfades between the original and spatial signal.
func (morph Morph) wetAndSpeed() (float64, float64) {
	switch {
	case morph.Start.Active() && morph.End.Active():
		return 1, morph.Start.Speed + (morph.End.Speed-morph.Start.Speed)*morph.Alpha
	case morph.Start.Active():
		return 1 - morph.Alpha, morph.Start.Speed
	default:
		return morph.Alpha, morph.End.Speed
	}
}
