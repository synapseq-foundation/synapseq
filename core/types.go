// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import (
	"io"
	"time"

	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

// AIProvider selects the compatibility behavior for an AI service.
type AIProvider string

const (
	// AIProviderDefault uses the standard OpenAI-compatible request behavior.
	AIProviderDefault AIProvider = "default"
	// AIProviderAppleFoundation uses Apple's local Foundation Models through fmgo.
	AIProviderAppleFoundation AIProvider = "apple-foundation"
)

// AppContext holds the configuration for the application.
// It provides a safe, immutable context for sequence processing.
// Methods that modify the context return a new instance.
type AppContext struct {
	statusOutput   io.Writer
	statusColors   bool
	statusProgress bool
	playbackKeys   playbackKeys
}

// playbackKeys records which playback key hints the progress bar shows.
type playbackKeys struct {
	enabled bool
	keys    bool
}

// AIOptions configures a model used to generate SPSQ text. Empty Model and
// BaseURL values use SYNAPSEQ_AI_MODEL and SYNAPSEQ_AI_BASE_URL, then SynapSeq
// defaults. Provider accepts AIProviderDefault, AIProviderAppleFoundation, or
// an empty value. Apple Foundation is available only in darwin/arm64 builds,
// uses the local fm command, and ignores BaseURL and Temperature. Temperature
// must be between 0 and 2. Timeout must be greater than zero.
type AIOptions struct {
	Model       string
	BaseURL     string
	Provider    AIProvider
	Temperature float64
	Timeout     time.Duration
}

// LoadedContext holds a loaded sequence and execution settings.
type LoadedContext struct {
	appCtx   *AppContext
	sequence *t.Sequence
}

// Preset holds a preset, including its name and tracks.
type Preset struct {
	Name   string
	Tracks []Track
}

// Track holds a track, including its
// index, type, line, amplitude, carrier, resonance, waveform,
// source name, noise smooth, effect, and spatial movement.
type Track struct {
	Index       int
	Waveform    string
	Type        string
	Carrier     float64
	Resonance   float64
	Amplitude   [2]float64
	SourceName  string
	NoiseSmooth float64
	Effect      Effect
	Space       Space
	Line        string
}

// Effect holds an effect, including its type, value, and intensity.
type Effect struct {
	Type      string
	Value     float64
	Intensity float64
}

// Space holds the optional spatial movement of a track: its path name and speed.
type Space struct {
	Name  string
	Speed float64
}

// TimelineEntry holds a timeline entry for a preset, including its time, preset name, transition, steps, and line.
type TimelineEntry struct {
	Timestamp  string
	PresetName string
	Transition string
	Steps      int
	Line       string
}
