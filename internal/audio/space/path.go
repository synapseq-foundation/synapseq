// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package space

import (
	"math"

	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

const (
	minSpeedHz = 1.0 / 120.0 // speed 0: one cycle every two minutes
	maxSpeedHz = 2.0         // speed 100: two cycles per second
)

// SpeedToHz maps the source-language speed percentage to path cycles per second.
// The curve is exponential so equal speed steps feel like equal tempo changes.
func SpeedToHz(speed float64) float64 {
	speed = math.Max(t.MinSpaceSpeed, math.Min(t.MaxSpaceSpeed, speed))
	return minSpeedHz * math.Pow(maxSpeedHz/minSpeedHz, speed/t.MaxSpaceSpeed)
}

// Position returns the closed-path position for phase in cycles.
func (registry *Registry) Position(name t.SpaceName, phase float64) (float64, float64) {
	points, ok := registry.paths[name]
	if !ok || len(points) == 0 {
		return 0, 0
	}

	phase -= math.Floor(phase)
	segment := phase * float64(len(points))
	index := int(segment)
	if index >= len(points) {
		index = len(points) - 1
	}
	frac := segment - float64(index)
	start := points[index]
	end := points[(index+1)%len(points)]

	return start.X + (end.X-start.X)*frac, start.Y + (end.Y-start.Y)*frac
}
