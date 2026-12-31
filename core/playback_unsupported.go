// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

//go:build !playable

package core

import (
	"context"
	"errors"
)

// errPlaybackUnsupported is returned in builds without native playback.
var errPlaybackUnsupported = errors.New("native playback is not available in this build; rebuild with -tags=playable")

// Playback is a native playback started by StartPlayback. Builds without the
// "playable" tag never create one.
type Playback struct{}

// StartPlayback starts native real-time playback. This build was compiled
// without the "playable" tag, so it always returns an error.
func (lc *LoadedContext) StartPlayback(ctx context.Context) (*Playback, error) {
	return nil, errPlaybackUnsupported
}

// Pause does nothing in builds without native playback.
func (p *Playback) Pause() {}

// Resume does nothing in builds without native playback.
func (p *Playback) Resume() {}

// Paused always reports false in builds without native playback.
func (p *Playback) Paused() bool { return false }

// Wait returns an error in builds without native playback.
func (p *Playback) Wait() error { return errPlaybackUnsupported }

// SetVolume does nothing in builds without native playback.
func (p *Playback) SetVolume(percent int) {}

// Volume always reports MaxPlaybackVolume in builds without native playback.
func (p *Playback) Volume() int { return MaxPlaybackVolume }

// Mute does nothing in builds without native playback.
func (p *Playback) Mute(ch int) {}

// Solo does nothing in builds without native playback.
func (p *Playback) Solo(ch int) {}

// Reset does nothing in builds without native playback.
func (p *Playback) Reset() {}

// Muted always reports false in builds without native playback.
func (p *Playback) Muted(ch int) bool { return false }

// Soloed always reports false in builds without native playback.
func (p *Playback) Soloed(ch int) bool { return false }
