// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package space

import "math"

const (
	// sincTaps is the length of the windowed-sinc fractional delay.
	sincTaps = 8
	// sincReach is how many taps lie ahead of the delay point, so the
	// interpolator needs a delay of at least this many samples.
	sincReach = sincTaps/2 - 1
	// sincPhases is the resolution of the precomputed fraction table.
	sincPhases = 1024
	// sincBeta shapes the Kaiser window; 3 keeps the response within about
	// 0.3 dB across fractions up to 16 kHz at 44.1 kHz.
	sincBeta = 3
)

// sincTable holds normalized Kaiser-windowed sinc weights for fractions
// 0..1 in sincPhases steps; weight tap applies to the sample delayed by
// whole+tap-sincReach.
var sincTable = buildSincTable()

func buildSincTable() [][sincTaps]float64 {
	table := make([][sincTaps]float64, sincPhases+1)
	half := float64(sincTaps / 2)
	for phase := range table {
		fraction := float64(phase) / sincPhases
		var sum float64
		for tap := range sincTaps {
			x := fraction - float64(tap-sincReach)
			weight := 1.0
			if x != 0 {
				weight = math.Sin(math.Pi*x) / (math.Pi * x)
			}
			if r := x / half; r*r < 1 {
				weight *= besselI0(sincBeta*math.Sqrt(1-r*r)) / besselI0(sincBeta)
			} else {
				weight = 0
			}
			table[phase][tap] = weight
			sum += weight
		}
		for tap := range sincTaps {
			table[phase][tap] /= sum
		}
	}
	return table
}

// sincWeights interpolates the weights for a fraction in [0, 1).
func sincWeights(fraction float64) [sincTaps]float64 {
	position := fraction * sincPhases
	index := int(position)
	if index >= sincPhases {
		return sincTable[sincPhases]
	}
	blend := position - float64(index)
	lower, upper := sincTable[index], sincTable[index+1]
	var weights [sincTaps]float64
	for tap := range sincTaps {
		weights[tap] = lower[tap] + (upper[tap]-lower[tap])*blend
	}
	return weights
}

// besselI0 is the zeroth-order modified Bessel function of the first kind.
func besselI0(x float64) float64 {
	sum, term := 1.0, 1.0
	for k := 1; k < 32; k++ {
		term *= (x / (2 * float64(k))) * (x / (2 * float64(k)))
		sum += term
		if term < 1e-17*sum {
			break
		}
	}
	return sum
}
