// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: Apache-2.0

package nativespeech

import "math"

// avRatePoints maps a measured speed multiplier to AVSpeechUtterance.rate.
// The rate scale is not linear: values above the 0.5 default speed up much
// faster than values below it slow down, and rate 0 is only about 0.56x.
// Points were measured from the duration of one phrase spoken by a stock
// compact system voice at each rate.
var avRatePoints = [...]struct{ speed, rate float64 }{
	{0.556, 0.0},
	{0.667, 0.1},
	{0.715, 0.2},
	{0.834, 0.3},
	{0.909, 0.4},
	{1.000, 0.5},
	{1.290, 0.55},
	{1.590, 0.6},
	{1.830, 0.65},
	{2.100, 0.7},
}

// avRate converts a speed multiplier to AVSpeechUtterance.rate by linear
// interpolation, clamping to the measured range.
func avRate(speed float64) float32 {
	pts := avRatePoints[:]
	if speed <= pts[0].speed {
		return float32(pts[0].rate)
	}
	for i := 1; i < len(pts); i++ {
		if speed <= pts[i].speed {
			a, b := pts[i-1], pts[i]
			t := (speed - a.speed) / (b.speed - a.speed)
			return float32(a.rate + t*(b.rate-a.rate))
		}
	}
	return float32(pts[len(pts)-1].rate)
}

// sapiRate converts a speed multiplier to the SAPI 5 rate (-10..10), where
// +10 is about three times and -10 about one third of the default speed.
func sapiRate(speed float64) int32 {
	r := math.Round(10 * math.Log(speed) / math.Log(3))
	return int32(max(-10, min(10, r)))
}

// sapiPitch converts a pitch multiplier to the SAPI 5 absolute pitch
// (-10..10), spreading one octave down and up over the full range.
func sapiPitch(pitch float64) int32 {
	r := math.Round(10 * math.Log2(pitch))
	return int32(max(-10, min(10, r)))
}

// sapiVolume converts a volume in (0, 1] to the SAPI 5 volume (1..100).
func sapiVolume(volume float64) uint16 {
	return uint16(max(1, min(100, math.Round(volume*100))))
}

// espeakRate converts a speed multiplier to espeak-ng words per minute
// (default 175, accepted 80..450).
func espeakRate(speed float64) int32 {
	return int32(max(80, min(450, math.Round(175*speed))))
}

// espeakPitch converts a pitch multiplier to the espeak-ng base pitch
// (0..100, default 50), spanning one octave each way.
func espeakPitch(pitch float64) int32 {
	return int32(max(0, min(100, math.Round(50+50*math.Log2(pitch)))))
}

// espeakVolume converts a volume in (0, 1] to espeak-ng amplitude (1..100).
func espeakVolume(volume float64) int32 {
	return int32(max(1, min(100, math.Round(volume*100))))
}
