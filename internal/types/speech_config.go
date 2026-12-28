// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package types

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

const (
	// SpeechConfigNone names the default speak config: no post-processing.
	SpeechConfigNone = "none"
	// SpeechConfigSoft is a light, gentle built-in speak config.
	SpeechConfigSoft = "soft"
	// SpeechConfigWarm adds body to the voice.
	SpeechConfigWarm = "warm"
	// SpeechConfigCalm is a relaxed meditation voice.
	SpeechConfigCalm = "calm"
	// SpeechConfigDeep is a lower, darker meditation voice.
	SpeechConfigDeep = "deep"

	// SpeechConfigValues is the number of values of a @speak definition.
	SpeechConfigValues = 7

	MaxSpeechEffectPercent = 100.0
	MinSpeechPitch         = -6.0
	MaxSpeechPitch         = 6.0
	MaxSpeechFade          = 5.0
)

// SpeechConfig holds the post-processing applied to synthesized speech. Its
// zero value applies none.
type SpeechConfig struct {
	Name        string
	Warmth      float64 // 0..100, boosts low frequencies
	Softness    float64 // 0..100, reduces high frequencies
	DeEsser     float64 // 0..100, reduces sibilance
	Pitch       float64 // -6..6 semitones, keeps duration
	Compression float64 // 0..100, dynamic range compression
	Fade        float64 // 0..5 seconds of fade-in and fade-out
	Normalize   bool    // scale the peak to about -1 dBFS
}

// BuiltinSpeechConfigs returns the built-in speak configs, except none.
func BuiltinSpeechConfigs() []SpeechConfig {
	return []SpeechConfig{
		{Name: SpeechConfigSoft, Warmth: 20, Softness: 40, DeEsser: 30, Pitch: 0, Compression: 20, Fade: 0.3, Normalize: true},
		{Name: SpeechConfigWarm, Warmth: 50, Softness: 30, DeEsser: 30, Pitch: 0, Compression: 30, Fade: 0.3, Normalize: true},
		{Name: SpeechConfigCalm, Warmth: 40, Softness: 50, DeEsser: 40, Pitch: -1, Compression: 40, Fade: 0.5, Normalize: true},
		{Name: SpeechConfigDeep, Warmth: 60, Softness: 50, DeEsser: 40, Pitch: -2, Compression: 40, Fade: 0.5, Normalize: true},
	}
}

// BuiltinSpeechConfigNames returns the reserved speak config names, none first.
func BuiltinSpeechConfigNames() []string {
	names := []string{SpeechConfigNone}
	for _, config := range BuiltinSpeechConfigs() {
		names = append(names, config.Name)
	}
	return names
}

// IsBuiltinSpeechConfigName reports whether name is reserved, including none,
// ignoring case.
func IsBuiltinSpeechConfigName(name string) bool {
	return slices.Contains(BuiltinSpeechConfigNames(), strings.ToLower(name))
}

// Validate checks the config ranges.
func (c SpeechConfig) Validate() error {
	for _, field := range [...]struct {
		name  string
		value float64
	}{
		{"warmth", c.Warmth},
		{"softness", c.Softness},
		{"deesser", c.DeEsser},
		{"compression", c.Compression},
	} {
		if err := checkSpeechConfigRange(field.name, field.value, 0, MaxSpeechEffectPercent); err != nil {
			return err
		}
	}
	if err := checkSpeechConfigRange("pitch", c.Pitch, MinSpeechPitch, MaxSpeechPitch); err != nil {
		return err
	}
	return checkSpeechConfigRange("fade", c.Fade, 0, MaxSpeechFade)
}

func checkSpeechConfigRange(name string, value, lo, hi float64) error {
	if math.IsNaN(value) || math.IsInf(value, 0) || value < lo || value > hi {
		return fmt.Errorf("speak config %s must be between %g and %g. Received: %g", name, lo, hi, value)
	}
	return nil
}

// Values returns the seven values in @speak order: warmth softness deesser
// pitch compression fade normalize.
func (c SpeechConfig) Values() string {
	normalize := "0"
	if c.Normalize {
		normalize = "1"
	}
	values := []string{
		formatSpeechConfigValue(c.Warmth),
		formatSpeechConfigValue(c.Softness),
		formatSpeechConfigValue(c.DeEsser),
		formatSpeechConfigValue(c.Pitch),
		formatSpeechConfigValue(c.Compression),
		formatSpeechConfigValue(c.Fade),
		normalize,
	}
	return strings.Join(values, " ")
}

func formatSpeechConfigValue(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}
