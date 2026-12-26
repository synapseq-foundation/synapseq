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

// playNative plays in real time. When stdin is a terminal, space pauses and resumes.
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
			go keys.Run(func() {
				if playback.Paused() {
					playback.Resume()
				} else {
					playback.Pause()
				}
			})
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
