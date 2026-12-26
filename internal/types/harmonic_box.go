// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package types

// HarmonicBoxFrequencies returns the four Harmonic Box X oscillator
// frequencies for a carrier and beat. A and C play on the left channel, B and
// D on the right. A-B and D-C beat binaurally at the target frequency, A-C and
// B-D beat monaurally at 3x and 1x, and A-D and C-B cross over at 2x.
func HarmonicBoxFrequencies(carrier, beat float64) (a, b, c, d float64) {
	return carrier + beat/2, carrier - beat/2, carrier - 5*beat/2, carrier - 3*beat/2
}
