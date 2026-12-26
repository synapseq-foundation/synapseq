// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package space

import "math"

const (
	// roomLevel scales the early reflections at the path edge. They grow
	// from nothing at the centre of the head while the direct sound falls, so
	// their balance is a distance cue, and their different arrival times at
	// each ear push the source outside the head. At the edge their energy is
	// about 7 dB below the direct sound.
	roomLevel = 0.5
	// roomCutoffHz darkens the reflections like absorbing walls.
	roomCutoffHz = 6000.0
)

// roomReflection is one early reflection: its arrival time and signed gain.
type roomReflection struct {
	ms   float64
	gain float64
}

// roomReflections are a small room's first reflections at each ear. Different
// times and signs per ear keep them decorrelated between the ears.
var roomReflections = [hrirEars][]roomReflection{
	{{7.1, 0.30}, {11.3, -0.22}, {17.9, 0.17}, {23.7, -0.12}, {31.1, 0.09}, {41.3, 0.06}},
	{{8.3, 0.28}, {12.9, -0.21}, {16.1, 0.18}, {26.3, -0.11}, {33.7, 0.09}, {38.9, 0.07}},
}

// room renders early reflections for one channel. Each ear reflects its own
// input channel, so binaural carriers and stereo width stay on their ears;
// for a mono source both ears reflect the same signal.
type room struct {
	lines   [hrirEars][]float64
	cursor  int
	delays  [hrirEars][]int
	gains   [hrirEars][]float64
	lowpass [hrirEars]float64
	smooth  float64
}

func newRoom(sampleRate int) room {
	current := room{smooth: 1 - math.Exp(-2*math.Pi*roomCutoffHz/float64(sampleRate))}
	longest := 0
	for ear, reflections := range roomReflections {
		for _, reflection := range reflections {
			delay := int(math.Round(reflection.ms * float64(sampleRate) / 1000))
			current.delays[ear] = append(current.delays[ear], delay)
			current.gains[ear] = append(current.gains[ear], reflection.gain*roomLevel)
			longest = max(longest, delay)
		}
	}
	current.lines = [hrirEars][]float64{make([]float64, longest+1), make([]float64, longest+1)}
	return current
}

// process stores each ear's input and returns its reflections of earlier samples.
func (current *room) process(left, right float64) (float64, float64) {
	size := len(current.lines[0])
	current.lines[0][current.cursor] = left
	current.lines[1][current.cursor] = right
	var out [hrirEars]float64
	for ear := range hrirEars {
		var sum float64
		line := current.lines[ear]
		for index, delay := range current.delays[ear] {
			sum += current.gains[ear][index] * line[(current.cursor-delay+size)%size]
		}
		current.lowpass[ear] += current.smooth * (sum - current.lowpass[ear])
		out[ear] = current.lowpass[ear]
	}
	current.cursor = (current.cursor + 1) % size
	return out[0], out[1]
}

func (current *room) reset() {
	clear(current.lines[0])
	clear(current.lines[1])
	current.cursor = 0
	current.lowpass = [hrirEars]float64{}
}
