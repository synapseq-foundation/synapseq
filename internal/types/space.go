// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package types

import (
	"math"
	"strings"
)

// SpaceName identifies a built-in or document-defined spatial path.
type SpaceName string

// Built-in spatial path names.
const (
	SpaceOrbit  SpaceName = KeywordSpaceOrbit
	SpaceSpiral SpaceName = KeywordSpaceSpiral
	SpaceEight  SpaceName = KeywordSpaceEight
	SpaceZen    SpaceName = KeywordSpaceZen
)

const (
	MinSpacePoints = 2
	MaxSpacePoints = 256
	MinSpaceSpeed  = 0.0
	MaxSpaceSpeed  = 100.0
)

// SpacePoint is one normalized position: X left(-1)..right(1),
// Y back(-1)..front(1), Z below(-1)..above(1).
type SpacePoint struct {
	X float64
	Y float64
	Z float64
}

// SpaceDefinition contains one normalized closed spatial path.
type SpaceDefinition struct {
	Name   SpaceName
	Points []SpacePoint
}

// Space is the optional spatial movement of a track.
type Space struct {
	Name  SpaceName
	Speed float64
}

// Active reports whether the track moves in space.
func (s Space) Active() bool {
	return s.Name != ""
}

// String returns the space name.
func (n SpaceName) String() string {
	return string(n)
}

// IsBuiltinSpaceName reports whether name conflicts with a built-in spatial path.
func IsBuiltinSpaceName(name string) bool {
	switch strings.ToLower(name) {
	case KeywordSpaceOrbit, KeywordSpaceSpiral, KeywordSpaceEight, KeywordSpaceZen:
		return true
	default:
		return false
	}
}

// BuiltinSpaceNames returns the spatial path names accepted without a definition.
func BuiltinSpaceNames() []string {
	return []string{KeywordSpaceOrbit, KeywordSpaceSpiral, KeywordSpaceEight, KeywordSpaceZen}
}

// BuiltinSpaceDefinitions returns the normalized built-in spatial paths.
func BuiltinSpaceDefinitions() []SpaceDefinition {
	return []SpaceDefinition{
		{Name: SpaceOrbit, Points: builtinSpacePath(8, func(angle float64, _ int) SpacePoint {
			return SpacePoint{X: math.Sin(angle), Y: math.Cos(angle)}
		})},
		{Name: SpaceSpiral, Points: builtinSpacePath(16, func(angle float64, index int) SpacePoint {
			rise := 1 - 2*math.Abs(2*float64(index)/16-1)
			return SpacePoint{X: 0.85 * math.Sin(2*angle), Y: 0.85 * math.Cos(2*angle), Z: 0.7 * rise}
		})},
		{Name: SpaceEight, Points: builtinSpacePath(12, func(angle float64, _ int) SpacePoint {
			return SpacePoint{X: 0.9 * math.Sin(angle), Y: 0.6 * math.Sin(2*angle)}
		})},
		{Name: SpaceZen, Points: builtinSpacePath(8, func(angle float64, _ int) SpacePoint {
			return SpacePoint{X: 0.6 * math.Sin(angle), Y: 0.6 * math.Cos(angle)}
		})},
	}
}

// builtinSpacePath places count points at even angles around the head,
// clockwise from the front, rounded to the source-language resolution.
func builtinSpacePath(count int, place func(angle float64, index int) SpacePoint) []SpacePoint {
	round := func(value float64) float64 { return math.Round(value*1000) / 1000 }
	points := make([]SpacePoint, count)
	for index := range points {
		point := place(2*math.Pi*float64(index)/float64(count), index)
		points[index] = SpacePoint{X: round(point.X), Y: round(point.Y), Z: round(point.Z)}
	}
	return points
}

// NormalizeSpacePoint maps the source-language range -100..100 to -1..1.
func NormalizeSpacePoint(value float64) float64 {
	return value / 100.0
}

// DenormalizeSpacePoint maps the internal range -1..1 back to -100..100.
func DenormalizeSpacePoint(value float64) float64 {
	return value * 100.0
}
