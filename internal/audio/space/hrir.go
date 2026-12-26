// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package space

import (
	_ "embed"
	"encoding/binary"
	"fmt"
	"math"
	"math/cmplx"
)

// MIT KEMAR HRIRs at 44.1 kHz, every measured elevation from -40 to 90
// degrees: [positions][2 ears][256 taps] float32 little endian, ring by ring
// as listed in hrirRings, azimuth i of a ring at i*360/azimuths degrees
// clockwise from the front. Each response is a minimum-phase core delayed by
// the ear's onset (exact zeros before it). docs/HRIR.md documents how the file
// is built.
//
//go:embed hrir/kemar.f32
var kemarHRIR []byte

// hrirRings lists the measured elevations, 10 degrees apart, and how many
// azimuths each holds around the full circle.
var hrirRings = []struct {
	elevation float64
	azimuths  int
}{
	{-40, 56}, {-30, 60}, {-20, 72}, {-10, 72}, {0, 72}, {10, 72}, {20, 72},
	{30, 60}, {40, 56}, {50, 45}, {60, 36}, {70, 24}, {80, 12}, {90, 1},
}

const (
	hrirSourceRate    = 44100
	hrirSourceTaps    = 256 // storage per response: onset delay plus core
	hrirCoreTaps      = 192 // minimum-phase core length after the onset
	hrirEars          = 2
	hrirRingStep      = 10.0
	hrirLowestRing    = -40.0
	hrirHighestRing   = 90.0
	hrirPositionCount = 710

	// coreFadeMs is the half-Hann fade at the end of a redesigned core.
	coreFadeMs = 48.0 * 1000 / hrirSourceRate

	// distanceRolloff sets how much quieter the path edge is than the centre:
	// gain = 1 / (1 + distanceRolloff*radius), so 1 gives -6 dB at the edge.
	distanceRolloff = 1.0

	// The side signal follows each ear's level over the band where binaural
	// carriers live, so every carrier keeps to its own ear at every position.
	sideLowHz  = 100.0
	sideHighHz = 1500.0
)

// hrirSet holds the responses prepared for one render.
//
// Each embedded HRIR is a minimum-phase response delayed by the ear's onset.
// The two parts are kept apart: blending minimum-phase cores and delays
// separately moves a source smoothly, while blending delayed responses
// directly would comb-filter between the two arrival times.
type hrirSet struct {
	taps int
	// first is the index of each ring's first position.
	first  []int
	cores  [][hrirEars][]float64
	delays [][hrirEars]float64
	// levels is each core's mean magnitude from sideLowHz to sideHighHz,
	// the interaural level difference applied to the side signal.
	levels   [][hrirEars]float64
	maxDelay float64
}

func loadHRIR(sampleRate int) (*hrirSet, error) {
	expected := hrirPositionCount * hrirEars * hrirSourceTaps * 4
	if len(kemarHRIR) != expected {
		return nil, fmt.Errorf("invalid embedded HRIR data: expected %d bytes, got %d", expected, len(kemarHRIR))
	}

	ratio := float64(hrirSourceRate) / float64(sampleRate)
	set := &hrirSet{
		taps:   int(math.Ceil(hrirCoreTaps / ratio)),
		cores:  make([][hrirEars][]float64, hrirPositionCount),
		delays: make([][hrirEars]float64, hrirPositionCount),
		levels: make([][hrirEars]float64, hrirPositionCount),
	}
	set.first = make([]int, len(hrirRings))
	position := 0
	for index, ring := range hrirRings {
		set.first[index] = position
		position += ring.azimuths
	}

	source := make([]float64, hrirSourceTaps)
	offset := 0
	for position := range hrirPositionCount {
		for ear := range hrirEars {
			for tap := range hrirSourceTaps {
				bits := binary.LittleEndian.Uint32(kemarHRIR[offset:])
				source[tap] = float64(math.Float32frombits(bits))
				offset += 4
			}
			onset := firstNonZero(source)
			set.cores[position][ear] = coreAtRate(source[onset:], sampleRate, set.taps)
			set.delays[position][ear] = float64(onset) / ratio
			set.levels[position][ear] = bandLevel(set.cores[position][ear], sampleRate)
			set.maxDelay = math.Max(set.maxDelay, set.delays[position][ear])
		}
	}

	return set, nil
}

// firstNonZero returns the onset of a minimum-phase response stored with
// exact zeros before it.
func firstNonZero(kernel []float64) int {
	for index, value := range kernel {
		if value != 0 {
			return index
		}
	}
	return 0
}

// coreAtRate returns a minimum-phase core for sampleRate with the same
// magnitude response as the embedded core. Resampling a minimum-phase
// response directly distorts it, because it starts abruptly at its first tap,
// so other rates rebuild the core from its magnitude instead. Above the
// embedded Nyquist frequency the magnitude holds its last value.
func coreAtRate(core []float64, sampleRate, taps int) []float64 {
	if sampleRate == hrirSourceRate {
		out := make([]float64, taps)
		copy(out, core)
		return out
	}

	const sourceSize = 4096
	source := make([]complex128, sourceSize)
	for index, value := range core {
		source[index] = complex(value, 0)
	}
	fft(source, false)

	size := nextPowerOfTwo(4 * taps)
	logMagnitude := make([]complex128, size)
	for bin := 0; bin <= size/2; bin++ {
		frequency := float64(bin) * float64(sampleRate) / float64(size)
		position := math.Min(frequency/hrirSourceRate*sourceSize, sourceSize/2)
		lower := int(position)
		upper := min(lower+1, sourceSize/2)
		frac := position - float64(lower)
		magnitude := cmplx.Abs(source[lower]) + (cmplx.Abs(source[upper])-cmplx.Abs(source[lower]))*frac
		logMagnitude[bin] = complex(math.Log(math.Max(magnitude, 1e-5)), 0)
		if bin > 0 && bin < size/2 {
			logMagnitude[size-bin] = logMagnitude[bin]
		}
	}

	// Minimum phase by folding the real cepstrum.
	fft(logMagnitude, true)
	for n := 1; n < size/2; n++ {
		logMagnitude[n] *= 2
	}
	for n := size/2 + 1; n < size; n++ {
		logMagnitude[n] = 0
	}
	fft(logMagnitude, false)
	for bin := range logMagnitude {
		logMagnitude[bin] = cmplx.Exp(logMagnitude[bin])
	}
	fft(logMagnitude, true)

	out := make([]float64, taps)
	fade := max(1, int(math.Round(coreFadeMs*float64(sampleRate)/1000)))
	for n := range taps {
		out[n] = real(logMagnitude[n])
		if n >= taps-fade {
			position := float64(n-(taps-fade)) / float64(fade)
			out[n] *= 0.5 * (1 + math.Cos(math.Pi*position))
		}
	}
	return out
}

// fft transforms values in place; the inverse transform is normalized.
// len(values) must be a power of two.
func fft(values []complex128, inverse bool) {
	size := len(values)
	for i, j := 1, 0; i < size; i++ {
		bit := size >> 1
		for ; j&bit != 0; bit >>= 1 {
			j ^= bit
		}
		j ^= bit
		if i < j {
			values[i], values[j] = values[j], values[i]
		}
	}

	sign := -1.0
	if inverse {
		sign = 1
	}
	for length := 2; length <= size; length <<= 1 {
		step := cmplx.Rect(1, sign*2*math.Pi/float64(length))
		for start := 0; start < size; start += length {
			twiddle := complex(1, 0)
			for k := range length / 2 {
				even := values[start+k]
				odd := values[start+k+length/2] * twiddle
				values[start+k] = even + odd
				values[start+k+length/2] = even - odd
				twiddle *= step
			}
		}
	}

	if inverse {
		scale := complex(1/float64(size), 0)
		for index := range values {
			values[index] *= scale
		}
	}
}

func nextPowerOfTwo(value int) int {
	size := 1
	for size < value {
		size <<= 1
	}
	return size
}

// interpolate writes the response for a direction and normalized distance:
// the measured cores around the direction (two azimuths on each of the two
// nearest rings) are blended, and so are their onset delays. Elevations below
// the lowest ring use that ring. Toward the centre of the head the response
// blends into a unit impulse with zero delay, so a path crossing it never jumps
// in direction. The core is scaled by distanceGain, so the level falls toward
// the path edge.
func (set *hrirSet) interpolate(azimuth, elevation, radius float64, dst *[hrirEars][]float64, delays, levels *[hrirEars]float64) {
	gain := distanceGain(radius)
	elevation = math.Max(hrirLowestRing, math.Min(hrirHighestRing, elevation))
	ringPosition := (elevation - hrirLowestRing) / hrirRingStep
	lowerRing := min(int(ringPosition), len(hrirRings)-1)
	upperRing := min(lowerRing+1, len(hrirRings)-1)
	ringFrac := ringPosition - float64(lowerRing)

	var positions [4]int
	var weights [4]float64
	for side, ring := range [2]int{lowerRing, upperRing} {
		ringWeight := 1 - ringFrac
		if side == 1 {
			ringWeight = ringFrac
		}
		lower, upper, frac := set.ringNeighbours(ring, azimuth)
		positions[2*side], weights[2*side] = lower, ringWeight*(1-frac)
		positions[2*side+1], weights[2*side+1] = upper, ringWeight*frac
	}

	for ear := range hrirEars {
		out := dst[ear][:set.taps]
		clear(out)
		delay, level := 0.0, 0.0
		for index, position := range positions {
			weight := weights[index]
			if weight == 0 {
				continue
			}
			scaled := gain * radius * weight
			for tap, value := range set.cores[position][ear][:set.taps] {
				out[tap] += scaled * value
			}
			delay += weight * set.delays[position][ear]
			level += weight * set.levels[position][ear]
		}
		out[0] += gain * (1 - radius)
		delays[ear] = delay * radius
		levels[ear] = gain * (radius*level + 1 - radius)
	}
}

// bandLevel returns a core's RMS magnitude from sideLowHz to sideHighHz.
func bandLevel(core []float64, sampleRate int) float64 {
	size := nextPowerOfTwo(4 * len(core))
	spectrum := make([]complex128, size)
	for tap, value := range core {
		spectrum[tap] = complex(value, 0)
	}
	fft(spectrum, false)
	var power float64
	var count int
	for bin := 1; bin < size/2; bin++ {
		frequency := float64(bin) * float64(sampleRate) / float64(size)
		if frequency < sideLowHz || frequency > sideHighHz {
			continue
		}
		magnitude := cmplx.Abs(spectrum[bin])
		power += magnitude * magnitude
		count++
	}
	return math.Sqrt(power / float64(count))
}

// ringNeighbours returns the two measured positions of a ring around azimuth
// and the blend toward the second.
func (set *hrirSet) ringNeighbours(ring int, azimuth float64) (int, int, float64) {
	count := hrirRings[ring].azimuths
	first := set.first[ring]
	if count == 1 {
		return first, first, 0
	}
	azimuth = math.Mod(azimuth, 360)
	if azimuth < 0 {
		azimuth += 360
	}
	position := azimuth / (360 / float64(count))
	lower := int(position) % count
	upper := (lower + 1) % count
	return first + lower, first + upper, position - math.Floor(position)
}

// distanceGain is the level at a normalized distance from the head centre.
func distanceGain(radius float64) float64 {
	return 1 / (1 + distanceRolloff*radius)
}
