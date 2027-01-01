// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package realtime

import (
	"context"
	"github.com/synapseq-foundation/synapseq/v4/core"
)

// MaxPlaybackVolume is the playback volume that plays the sequence at its own
// @volume level. Every playback starts at MaxPlaybackVolume, and
// Playback.SetVolume accepts 0 (mute) to MaxPlaybackVolume.
const MaxPlaybackVolume = 100

// clampPlaybackVolume limits a playback volume percentage to 0..MaxPlaybackVolume.
func clampPlaybackVolume(percent int) int {
	return min(MaxPlaybackVolume, max(0, percent))
}

// Play plays the sequence in real time on the default audio output device and
// blocks until playback finishes, rendering fails, or ctx is canceled, in which
// case it returns ctx.Err().
//
// Native playback is available only in builds with the "playable" tag; other
// builds return an error.
func Play(ctx context.Context, lc *core.LoadedContext) error {
	playback, err := StartPlayback(ctx, lc)
	if err != nil {
		return err
	}
	return playback.Wait()
}
