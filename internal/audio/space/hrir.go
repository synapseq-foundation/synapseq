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

// MIT KEMAR horizontal-plane HRIRs at 44.1 kHz: [72 azimuths][2 ears][256 taps]
// float32 little endian, azimuth i at i*5 degrees clockwise from the front.
// Each response is a minimum-phase core delayed by the ear's onset (exact zeros
// before it). docs/HRIR.md documents how the file is built.
//
//go:embed hrir/kemar_elev0.f32
var kemarElev0 []byte

const (
	hrirSourceRate   = 44100
	hrirSourceTaps   = 256
	hrirAzimuthCount = 72
	hrirAzimuthStep  = 360.0 / hrirAzimuthCount
	hrirEars         = 2

	// coreFadeMs is the half-Hann fade at the end of a redesigned core.
	coreFadeMs = 48.0 * 1000 / hrirSourceRate

	// distanceRolloff sets how much quieter the path edge is than the centre:
	// gain = 1 / (1 + distanceRolloff*radius), so 1 gives -6 dB at the edge.
	distanceRolloff = 1.0
)

// hrirSet holds the horizontal-plane responses prepared for one render.
//
// Each embedded HRIR is a minimum-phase response delayed by the ear's onset.
// The two parts are kept apart: blending minimum-phase cores and delays
// separately moves a source smoothly, while blending delayed responses
// directly would comb-filter between the two arrival times.
type hrirSet struct {
	taps     int
	cores    [hrirAzimuthCount][hrirEars][]float64
	delays   [hrirAzimuthCount][hrirEars]float64
	maxDelay float64
}

func loadHRIR(sampleRate int) (*hrirSet, error) {
	expected := hrirAzimuthCount * hrirEars * hrirSourceTaps * 4
	if len(kemarElev0) != expected {
		return nil, fmt.Errorf("invalid embedded HRIR data: expected %d bytes, got %d", expected, len(kemarElev0))
	}

	ratio := float64(hrirSourceRate) / float64(sampleRate)
	set := &hrirSet{taps: int(math.Ceil(hrirSourceTaps / ratio))}
	source := make([]float64, hrirSourceTaps)
	offset := 0
	for azimuth := range hrirAzimuthCount {
		for ear := range hrirEars {
			for tap := range hrirSourceTaps {
				bits := binary.LittleEndian.Uint32(kemarElev0[offset:])
				source[tap] = float64(math.Float32frombits(bits))
				offset += 4
			}
			onset := firstNonZero(source)
			set.cores[azimuth][ear] = coreAtRate(source[onset:], sampleRate, set.taps)
			set.delays[azimuth][ear] = float64(onset) / ratio
			set.maxDelay = math.Max(set.maxDelay, set.delays[azimuth][ear])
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

// interpolate writes the core and the ear delays for a position. Azimuth is
// in degrees clockwise from the front; radius 0 is the centre of the head and
// 1 the path edge. Near the centre the core blends toward a unit impulse and
// the delays toward zero, so the centre is the unprocessed mono signal and a
// path crossing it never jumps in azimuth. The core is scaled by distanceGain, so the
// track reaches its declared amplitude at the centre and is quieter toward
// the path edge.
func (set *hrirSet) interpolate(azimuth, radius float64, dst *[hrirEars][]float64, delays *[hrirEars]float64) {
	gain := distanceGain(radius)
	azimuth = math.Mod(azimuth, 360)
	if azimuth < 0 {
		azimuth += 360
	}
	position := azimuth / hrirAzimuthStep
	lower := int(position) % hrirAzimuthCount
	upper := (lower + 1) % hrirAzimuthCount
	frac := position - math.Floor(position)

	for ear := range hrirEars {
		a := set.cores[lower][ear]
		b := set.cores[upper][ear]
		out := dst[ear]
		for tap := range set.taps {
			out[tap] = gain * radius * (a[tap] + (b[tap]-a[tap])*frac)
		}
		out[0] += gain * (1 - radius)

		delay := set.delays[lower][ear] + (set.delays[upper][ear]-set.delays[lower][ear])*frac
		delays[ear] = delay * radius
	}
}

// distanceGain is the level at a normalized distance from the head centre.
func distanceGain(radius float64) float64 {
	return 1 / (1 + distanceRolloff*radius)
}
