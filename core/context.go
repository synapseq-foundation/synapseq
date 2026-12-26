// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import (
	"io"
)

// NewAppContext creates a new AppContext instance.
func NewAppContext() *AppContext {
	return &AppContext{
		statusOutput: nil,
		statusColors: false,
	}
}

// Verbose returns whether verbose mode is enabled.
// When true, status output will be written to the configured writer.
func (ac *AppContext) Verbose() bool {
	return ac.statusOutput != nil && !ac.statusProgress
}

// WithVerbose returns a new AppContext with verbose mode enabled.
// Status output will be written to the provided writer (typically os.Stderr),
// and colors controls whether ANSI color sequences are emitted.
//
// Example:
//
//	ctx = ctx.WithVerbose(os.Stderr, true)
func (ac *AppContext) WithVerbose(data io.Writer, colors bool) *AppContext {
	newCtx := *ac
	newCtx.statusOutput = data
	newCtx.statusColors = colors
	newCtx.statusProgress = false
	return &newCtx
}

// WithProgress returns a new AppContext with render progress written to data.
// Terminal writers display an adaptive bar; other writers receive a plain summary.
// The last WithProgress or WithVerbose call selects the status mode. A nil writer
// disables status output. NewAppContext remains silent by default.
func (ac *AppContext) WithProgress(data io.Writer, colors bool) *AppContext {
	newCtx := *ac
	newCtx.statusOutput = data
	newCtx.statusColors = colors
	newCtx.statusProgress = true
	return &newCtx
}

// WithPlaybackControls returns a new AppContext whose progress bar shows the
// playback key hints: Ctrl+C to stop and, when keys is true, space to pause and
// resume, +/- to change the volume, and m to mute, with the current playback
// volume. It only changes the hints; the caller handles the keys, canceling the
// playback context to stop and calling Playback.Pause, Playback.Resume, and
// Playback.SetVolume (mute is up to the caller).
func (ac *AppContext) WithPlaybackControls(keys bool) *AppContext {
	newCtx := *ac
	newCtx.playbackKeys = playbackKeys{enabled: true, keys: keys}
	return &newCtx
}
