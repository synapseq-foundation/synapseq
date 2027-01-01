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

	// Per-ear gain of the side signal, gliding between kernel updates.
	sideFrom [hrirEars]float64
	sideTo   [hrirEars]float64
	// Level of the early reflections, gliding between kernel updates.
	roomFrom float64
	roomTo   float64

	room room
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
		state.room = newRoom(sampleRate)
	}
	return processor
}

// Apply moves one stereo sample along the channel path. The mid signal
// (L+R)/2 is the moving point source: it is convolved with the minimum-phase
// response for the current position and delayed per ear by the interaural
// arrival time. The side signal (L-R)/2 stays on its ears, scaled by the
// distance gain, so binaural beats and stereo width survive. Channels without
// space are returned unchanged.
//
// When a path starts or stops, the source glides from the centre of the head,
// where the output equals the stereo input exactly, so the spatial and original
// signals are never mixed out of time.
func (p *Processor) Apply(ch int, morph Morph, left, right int) (int, int) {
	if !morph.Active() {
		return left, right
	}

	state := &p.states[ch]
	taps := p.registry.hrir.taps
	mono := (float64(left) + float64(right)) / 2
	side := (float64(left) - float64(right)) / 2
	state.history[state.cursor] = mono
	state.history[state.cursor+taps] = mono

	wet, speed := morph.wetAndSpeed()
	if !state.ready || state.frames == 0 {
		p.updateKernel(state, morph, wet)
	}

	coreLeft, coreRight := state.convolve(taps)

	// The side signal, which carries binaural beats and stereo width, stays
	// on its own ears and follows each ear's level. It shares each ear's
	// delay, so it stays aligned with the spatialized mid.
	progress := float64(state.frames) / kernelUpdateFrames
	coreLeft += side * (state.sideFrom[0] + (state.sideTo[0]-state.sideFrom[0])*progress)
	coreRight -= side * (state.sideFrom[1] + (state.sideTo[1]-state.sideFrom[1])*progress)

	// Delays glide linearly between kernel updates so arrival times never jump.
	outLeft := p.delayed(state, 0, coreLeft, state.delayFrom[0]+(state.delayTo[0]-state.delayFrom[0])*progress)
	outRight := p.delayed(state, 1, coreRight, state.delayFrom[1]+(state.delayTo[1]-state.delayFrom[1])*progress)
	state.delayCursor = (state.delayCursor + 1) % p.delaySize

	// Early reflections grow with the distance from the centre, where the
	// output still equals the input.
	roomLeft, roomRight := state.room.process(float64(left), float64(right))
	roomGain := state.roomFrom + (state.roomTo-state.roomFrom)*progress
	outLeft += roomLeft * roomGain
	outRight += roomRight * roomGain

	state.cursor = (state.cursor + 1) % taps
	state.frames = (state.frames + 1) % kernelUpdateFrames
	state.phase += SpeedToHz(speed) / float64(p.sampleRate)
	state.phase -= math.Floor(state.phase)

	return int(math.Round(outLeft)), int(math.Round(outRight))
}

// convolve filters the mono history with each ear's core and slides the core
// one step toward its next target.
func (state *channelState) convolve(taps int) (float64, float64) {
	var left, right float64
	history := state.history[state.cursor+1 : state.cursor+taps+1]
	kernelLeft, kernelRight := state.kernel[0][:taps], state.kernel[1][:taps]
	stepLeft, stepRight := state.kernelStep[0][:taps], state.kernelStep[1][:taps]
	for tap := range taps {
		sample := history[taps-1-tap]
		left += sample * kernelLeft[tap]
		right += sample * kernelRight[tap]
		kernelLeft[tap] += stepLeft[tap]
		kernelRight[tap] += stepRight[tap]
	}
	return left, right
}

// updateKernel recomputes the core and delay targets for the current position.
// The distance from the centre is scaled by the wet amount of the ramp.
func (p *Processor) updateKernel(state *channelState, morph Morph, wet float64) {
	point := p.position(morph, state.phase)
	horizontal := math.Hypot(point.X, point.Y)
	radius := math.Min(1, math.Hypot(horizontal, point.Z)) * wet
	azimuth := math.Atan2(point.X, point.Y) * 180 / math.Pi
	elevation := math.Atan2(point.Z, horizontal) * 180 / math.Pi

	var delays, sides [hrirEars]float64
	p.registry.hrir.interpolate(azimuth, elevation, radius, &state.kernelTarget, &delays, &sides)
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
		state.delayFrom, state.sideFrom, state.roomFrom = state.delayTo, state.sideTo, state.roomTo
	} else {
		state.delayFrom, state.sideFrom, state.roomFrom = delays, sides, radius
	}
	state.delayTo, state.sideTo, state.roomTo = delays, sides, radius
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
	state.room.reset()
}

// position returns the ramped position: between two paths it interpolates the
// positions; when only one side moves, that side's path is used.
func (p *Processor) position(morph Morph, phase float64) t.SpacePoint {
	switch {
	case morph.Start.Active() && morph.End.Active():
		start := p.registry.Position(morph.Start.Name, phase)
		end := p.registry.Position(morph.End.Name, phase)
		return t.SpacePoint{
			X: start.X + (end.X-start.X)*morph.Alpha,
			Y: start.Y + (end.Y-start.Y)*morph.Alpha,
			Z: start.Z + (end.Z-start.Z)*morph.Alpha,
		}
	case morph.Start.Active():
		return p.registry.Position(morph.Start.Name, phase)
	default:
		return p.registry.Position(morph.End.Name, phase)
	}
}

// wetAndSpeed returns how far from the centre the ramp places the source (0 to 1)
// and its movement speed. A path that starts or stops glides through the centre.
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

// SetLivePath installs a validated, session-local path on the render thread.
func (p *Processor) SetLivePath(name t.SpaceName, points []t.SpacePoint) {
	p.registry.paths[name] = newPath(points)
}
