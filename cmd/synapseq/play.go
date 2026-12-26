// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"context"
	"os"
	"os/signal"

	synapseq "github.com/synapseq-foundation/synapseq/v4/core"
	"github.com/synapseq-foundation/synapseq/v4/internal/diag"
)

// playbackVolumeStep is the playback volume change for each + or - key press.
const playbackVolumeStep = 10

// playNative plays in real time. When stdin is a terminal, space pauses and
// resumes, +/- change the volume, and m mutes and unmutes.
func playNative(loadedCtx *synapseq.LoadedContext) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	keys := newPlaybackKeys(os.Stdin)
	if keys != nil {
		defer keys.Close()
	}

	playback, err := loadedCtx.StartPlayback(ctx)
	if err == nil {
		if keys != nil {
			handler := &playbackKeyHandler{playback: playback}
			go keys.Run(handler.handle)
		}
		err = playback.Wait()
	}

	if err != nil {
		if ctx.Err() != nil {
			return diag.Wrap(diag.KindIO, "playback was canceled", ctx.Err())
		}
		return diag.Wrap(diag.KindIO, "native playback failed", err)
	}
	return nil
}

// playbackKeyHandler applies playback keys: space pauses and resumes, + or =
// raises the volume, - lowers it, and m mutes and unmutes. Mute is a CLI
// convenience: it sets the playback volume to 0 and restores the saved volume.
type playbackKeyHandler struct {
	playback    *synapseq.Playback
	muted       bool
	mutedVolume int
}

// handle applies one key. Keys arrive from a single goroutine, so the handler
// state needs no locking.
func (h *playbackKeyHandler) handle(key byte) {
	switch key {
	case ' ':
		if h.playback.Paused() {
			h.playback.Resume()
		} else {
			h.playback.Pause()
		}
	case '+', '=':
		h.changeVolume(playbackVolumeStep)
	case '-':
		h.changeVolume(-playbackVolumeStep)
	case 'm', 'M':
		if h.muted {
			h.muted = false
			h.playback.SetVolume(h.mutedVolume)
		} else {
			h.muted = true
			h.mutedVolume = h.playback.Volume()
			h.playback.SetVolume(0)
		}
	}
}

// changeVolume steps the volume; while muted it steps from the saved volume and unmutes.
func (h *playbackKeyHandler) changeVolume(step int) {
	volume := h.playback.Volume()
	if h.muted {
		h.muted = false
		volume = h.mutedVolume
	}
	h.playback.SetVolume(volume + step)
}
