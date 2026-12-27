// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package types

// EffectType represents the type of effect applied to a background track
type EffectType int

const (
	// Effect is off
	EffectOff EffectType = iota
	// Effect is pan
	EffectPan
	// Effect is modulation
	EffectModulation
	// Effect is doppler
	EffectDoppler
	// Effect is a symmetric stereo frequency shift
	EffectShift
	// Effect is a centred Harmonic Box X style frequency split
	EffectPrism
)

// String returns the string representation of the EffectType
func (et EffectType) String() string {
	switch et {
	case EffectOff:
		return KeywordOff
	case EffectPan:
		return KeywordPan
	case EffectModulation:
		return KeywordModulation
	case EffectDoppler:
		return KeywordDoppler
	case EffectShift:
		return KeywordShift
	case EffectPrism:
		return KeywordPrism
	default:
		return "unknown"
	}
}

// Effect represents a effect configuration
type Effect struct {
	// Effect type
	Type EffectType
	// Effect value
	Value float64
	// Intensity (0-1.0 for 0-100%)
	Intensity IntensityType
}

// EffectState stores runtime (per-channel) effect state without per-effect structs/maps.
type EffectState struct {
	// LFO state for the currently active effect (phase + step)
	Increment int
	Offset    int
	// Smoothed modulation gain to avoid clicks on abrupt waveform edges.
	ModulationGain        float64
	ModulationInitialized bool
	// Smoothed pan position to avoid hard channel switching on square waves.
	PanPosition    float64
	PanInitialized bool
}

// EffectString returns the EffectType from a string representation
func EffectString(s string) EffectType {
	switch s {
	case KeywordOff:
		return EffectOff
	case KeywordPan:
		return EffectPan
	case KeywordModulation:
		return EffectModulation
	case KeywordDoppler:
		return EffectDoppler
	case KeywordShift:
		return EffectShift
	case KeywordPrism:
		return EffectPrism
	default:
		return EffectOff
	}
}
