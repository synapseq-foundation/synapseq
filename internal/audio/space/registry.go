// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package space

import (
	"fmt"
	"math"

	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

// Registry holds the built-in and document-defined spatial paths for one render.
type Registry struct {
	paths map[t.SpaceName][]t.SpacePoint
	hrir  *hrirSet
}

// Compile builds a rendering registry containing built-in and custom spatial paths.
func Compile(definitions []t.SpaceDefinition, sampleRate int) (*Registry, error) {
	if sampleRate <= 0 {
		return nil, fmt.Errorf("invalid sample rate: %d", sampleRate)
	}

	hrir, err := loadHRIR(sampleRate)
	if err != nil {
		return nil, err
	}

	registry := &Registry{paths: map[t.SpaceName][]t.SpacePoint{}, hrir: hrir}
	for _, definition := range t.BuiltinSpaceDefinitions() {
		registry.paths[definition.Name] = definition.Points
	}

	for _, definition := range definitions {
		if _, exists := registry.paths[definition.Name]; exists {
			return nil, fmt.Errorf("duplicate space definition: %s", definition.Name)
		}
		if len(definition.Points) < t.MinSpacePoints || len(definition.Points) > t.MaxSpacePoints {
			return nil, fmt.Errorf("space %q must contain between %d and %d points", definition.Name, t.MinSpacePoints, t.MaxSpacePoints)
		}
		for _, point := range definition.Points {
			if !validCoordinate(point.X) || !validCoordinate(point.Y) {
				return nil, fmt.Errorf("space %q contains an invalid normalized point", definition.Name)
			}
		}
		registry.paths[definition.Name] = append([]t.SpacePoint{}, definition.Points...)
	}

	return registry, nil
}

// Has reports whether name resolves to a spatial path.
func (registry *Registry) Has(name t.SpaceName) bool {
	if registry == nil {
		return false
	}
	_, ok := registry.paths[name]
	return ok
}

func validCoordinate(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0) && value >= -1 && value <= 1
}
