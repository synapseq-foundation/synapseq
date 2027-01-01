// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import (
	"io"

	"github.com/synapseq-foundation/synapseq/v4/internal/loaded"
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
