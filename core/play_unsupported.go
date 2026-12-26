// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

//go:build !playable

package core

import (
	"context"
	"errors"
)

// errPlaybackUnsupported is returned by Play in builds without native playback.
var errPlaybackUnsupported = errors.New("native playback is not available in this build; rebuild with -tags=playable")

// Play plays the sequence in real time on the default audio output device.
//
// This build was compiled without the "playable" tag, so Play always returns
// an error. Rebuild with -tags=playable to enable native playback.
func (lc *LoadedContext) Play(ctx context.Context) error {
	return errPlaybackUnsupported
}
