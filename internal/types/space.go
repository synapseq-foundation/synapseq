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
	SpaceHalo   SpaceName = KeywordSpaceHalo
	SpaceWings  SpaceName = KeywordSpaceWings
	SpaceTunnel SpaceName = KeywordSpaceTunnel
	SpaceSweep  SpaceName = KeywordSpaceSweep
)

const (
	MinSpacePoints = 2
	MaxSpacePoints = 256
	MinSpaceSpeed  = 0.0
	MaxSpaceSpeed  = 100.0
)

// builtinSpaceResolution is the number of points used for curved built-in paths.
const builtinSpaceResolution = 16

// SpacePoint is one normalized position: X left(-1)..right(1), Y back(-1)..front(1).
type SpacePoint struct {
	X float64
	Y float64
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

// Active reports whether the track has a spatial movement.
func (s Space) Active() bool {
	return s.Name != ""
}

// String returns the spatial path name.
func (name SpaceName) String() string {
	return string(name)
}

// IsBuiltinSpaceName reports whether name conflicts with a built-in spatial path.
func IsBuiltinSpaceName(name string) bool {
	switch strings.ToLower(name) {
	case KeywordSpaceHalo, KeywordSpaceWings, KeywordSpaceTunnel, KeywordSpaceSweep:
		return true
	default:
		return false
	}
}

// BuiltinSpaceNames returns the spatial path names accepted without a definition.
func BuiltinSpaceNames() []string {
	return []string{KeywordSpaceHalo, KeywordSpaceWings, KeywordSpaceTunnel, KeywordSpaceSweep}
}

// BuiltinSpaceDefinitions returns the normalized built-in spatial paths.
func BuiltinSpaceDefinitions() []SpaceDefinition {
	halo := make([]SpacePoint, builtinSpaceResolution)
	wings := make([]SpacePoint, builtinSpaceResolution)
	for i := range builtinSpaceResolution {
		theta := 2 * math.Pi * float64(i) / builtinSpaceResolution
		halo[i] = SpacePoint{X: math.Sin(theta), Y: math.Cos(theta)}
		wings[i] = SpacePoint{X: math.Sin(theta), Y: math.Sin(theta) * math.Cos(theta)}
	}

	return []SpaceDefinition{
		{Name: SpaceHalo, Points: halo},
		{Name: SpaceWings, Points: wings},
		{Name: SpaceTunnel, Points: []SpacePoint{{X: 0, Y: -1}, {X: 0, Y: 1}}},
		{Name: SpaceSweep, Points: []SpacePoint{{X: -1, Y: 0}, {X: 1, Y: 0}}},
	}
}

// NormalizeSpacePoint maps the source-language range -100..100 to -1..1.
func NormalizeSpacePoint(value float64) float64 {
	return value / 100.0
}

// DenormalizeSpacePoint maps the internal range -1..1 back to -100..100.
func DenormalizeSpacePoint(value float64) float64 {
	return value * 100.0
}
