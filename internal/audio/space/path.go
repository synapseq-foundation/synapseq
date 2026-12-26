// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package space

import (
	"math"
	"sort"

	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

const (
	minSpeedHz = 1.0 / 3600.0 // speed 0: one cycle every hour
	maxSpeedHz = 2.0          // speed 100: two cycles per second

	// pathSteps is how finely each span is measured for an even speed.
	pathSteps = 24
)

// SpeedToHz maps the source-language speed percentage to path cycles per second.
// The curve is exponential so equal speed steps feel like equal tempo changes.
func SpeedToHz(speed float64) float64 {
	speed = math.Max(t.MinSpaceSpeed, math.Min(t.MaxSpaceSpeed, speed))
	return minSpeedHz * math.Pow(maxSpeedHz/minSpeedHz, speed/t.MaxSpaceSpeed)
}

// path is a closed Catmull-Rom spline through a definition's points, measured
// so that a phase maps to an even distance along it.
type path struct {
	points []t.SpacePoint
	// lengths holds the distance travelled at each measured step.
	lengths []float64
}

func newPath(points []t.SpacePoint) *path {
	current := &path{points: append([]t.SpacePoint{}, points...)}
	steps := len(current.points) * pathSteps
	current.lengths = make([]float64, steps+1)
	previous := current.span(0)
	for step := 1; step <= steps; step++ {
		next := current.span(float64(step) / pathSteps)
		current.lengths[step] = current.lengths[step-1] + math.Sqrt(
			(next.X-previous.X)*(next.X-previous.X)+(next.Y-previous.Y)*(next.Y-previous.Y)+(next.Z-previous.Z)*(next.Z-previous.Z))
		previous = next
	}
	return current
}

// at returns the point a phase in cycles along the path, at an even speed.
func (current *path) at(phase float64) t.SpacePoint {
	phase -= math.Floor(phase)
	total := current.lengths[len(current.lengths)-1]
	if total <= 0 {
		return current.span(phase * float64(len(current.points)))
	}
	distance := phase * total
	step := min(max(1, sort.SearchFloat64s(current.lengths, distance)), len(current.lengths)-1)
	before, after := current.lengths[step-1], current.lengths[step]
	fraction := 0.0
	if after > before {
		fraction = (distance - before) / (after - before)
	}
	return current.span((float64(step-1) + fraction) / pathSteps)
}

// span returns the point at position along the spans, where each whole number
// is a definition point. Coordinates are clamped to -1..1.
func (current *path) span(position float64) t.SpacePoint {
	count := len(current.points)
	index := int(math.Floor(position))
	f := position - float64(index)
	point := func(offset int) t.SpacePoint { return current.points[((index+offset)%count+count)%count] }
	p0, p1, p2, p3 := point(-1), point(0), point(1), point(2)
	f2, f3 := f*f, f*f*f
	axis := func(a, b, c, d float64) float64 {
		value := 0.5 * (2*b + (c-a)*f + (2*a-5*b+4*c-d)*f2 + (3*b-a-3*c+d)*f3)
		return math.Max(-1, math.Min(1, value))
	}
	return t.SpacePoint{X: axis(p0.X, p1.X, p2.X, p3.X), Y: axis(p0.Y, p1.Y, p2.Y, p3.Y), Z: axis(p0.Z, p1.Z, p2.Z, p3.Z)}
}

// Position returns the closed-path position for phase in cycles.
func (registry *Registry) Position(name t.SpaceName, phase float64) t.SpacePoint {
	current, ok := registry.paths[name]
	if !ok {
		return t.SpacePoint{}
	}
	return current.at(phase)
}
