// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package realtime

// TrackShape holds detached copies of the points the editor can change.
type TrackShape struct {
	Waveform []float64
	Path     [][3]float64
}
