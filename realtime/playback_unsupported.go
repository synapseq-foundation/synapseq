// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

//go:build !playable

package realtime

import (
	"context"
	"errors"
	"github.com/synapseq-foundation/synapseq/v4/core"
)

// errPlaybackUnsupported is returned in builds without native playback.
var errPlaybackUnsupported = errors.New("native playback is not available in this build; rebuild with -tags=playable")

// Playback is a native playback started by StartPlayback. Builds without the
// "playable" tag never create one.
type Playback struct{}

// StartPlayback starts native real-time playback. This build was compiled
// without the "playable" tag, so it always returns an error.
func StartPlayback(ctx context.Context, lc *core.LoadedContext) (*Playback, error) {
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

// Tracks returns no tracks in builds without native playback.
func (p *Playback) Tracks() []Track { return nil }

// SetTrackParameter returns an error in builds without native playback.
func (p *Playback) SetTrackParameter(ref TrackRef, param TrackParameter, value float64) error {
	return errPlaybackUnsupported
}

// ResetTrackParameter clears the live offset for this parameter.
func (p *Playback) ResetTrackParameter(ref TrackRef, param TrackParameter) error {
	return errPlaybackUnsupported
}

// CurrentPeriod is unavailable in builds without native playback.
func (p *Playback) CurrentPeriod() (Period, bool) { return Period{}, false }

// StepPeriodDuration is unavailable in builds without native playback.
func (p *Playback) StepPeriodDuration(index, step int) error { return errPlaybackUnsupported }

// StepPeriodCurve is unavailable without native playback.
func (p *Playback) StepPeriodCurve(index, point, step int) error { return errPlaybackUnsupported }

// TrackShape is unavailable without native playback.
func (p *Playback) TrackShape(ref TrackRef) (TrackShape, error) {
	return TrackShape{}, errPlaybackUnsupported
}

// StepTrackShape is unavailable without native playback.
func (p *Playback) StepTrackShape(ref TrackRef, point, axis, step int) error {
	return errPlaybackUnsupported
}
