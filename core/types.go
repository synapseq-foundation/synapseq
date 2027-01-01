// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import (
	"io"
	"time"

	"github.com/synapseq-foundation/synapseq/v4/internal/loaded"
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
type LoadedContext = loaded.Context

// Preset holds a preset, including its name and tracks.
type Preset = loaded.Preset

// Track holds a track in a loaded preset.
type Track = loaded.Track

// Effect holds a track effect.
type Effect = loaded.Effect

// Space holds a track's spatial movement.
type Space = loaded.Space

// TimelineEntry holds an entry in the loaded sequence timeline.
type TimelineEntry = loaded.TimelineEntry
