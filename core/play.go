// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

//go:build playable

package core

import (
	"context"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/ebitengine/oto/v3"
)

// playPollInterval controls how often Play checks for completion or cancellation.
const playPollInterval = 10 * time.Millisecond

// Oto allows only one context per process, so it is created once and reused.
var (
	otoMu         sync.Mutex
	otoCtx        *oto.Context
	otoSampleRate int
)

// audioContext returns the process-wide Oto context for sampleRate.
func audioContext(sampleRate int) (*oto.Context, error) {
	otoMu.Lock()
	defer otoMu.Unlock()

	if otoCtx != nil {
		if otoSampleRate != sampleRate {
			return nil, fmt.Errorf("native playback is already initialized at %d Hz; cannot play at %d Hz in the same process", otoSampleRate, sampleRate)
		}
		return otoCtx, nil
	}

	ctx, ready, err := oto.NewContext(&oto.NewContextOptions{
		SampleRate:   sampleRate,
		ChannelCount: 2,
		Format:       oto.FormatSignedInt16LE,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to initialize audio device: %w", err)
	}
	<-ready
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("failed to initialize audio device: %w", err)
	}

	otoCtx = ctx
	otoSampleRate = sampleRate
	return otoCtx, nil
}

// Play renders the sequence and plays it in real time on the default audio
// output device. It blocks until playback finishes, rendering fails, or ctx is
// canceled, in which case it returns ctx.Err().
//
// Native playback is available only in builds with the "playable" tag.
func (lc *LoadedContext) Play(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	sampleRate := lc.SampleRate()
	if sampleRate <= 0 {
		return fmt.Errorf("invalid sample rate: %d", sampleRate)
	}

	audioCtx, err := audioContext(sampleRate)
	if err != nil {
		return err
	}

	// The pipe gives backpressure: rendering only advances as the device consumes audio.
	pr, pw := io.Pipe()
	renderErr := make(chan error, 1)
	go func() {
		err := lc.Stream(pw)
		pw.CloseWithError(err)
		renderErr <- err
	}()

	player := audioCtx.NewPlayer(pr)
	defer player.Close()
	player.Play()

	ticker := time.NewTicker(playPollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			player.PauseAndStopReading()
			pr.CloseWithError(ctx.Err())
			<-renderErr
			return ctx.Err()
		case <-ticker.C:
			if player.IsPlaying() {
				continue
			}
			pr.Close()
			if err := <-renderErr; err != nil {
				return err
			}
			if err := player.Err(); err != nil {
				return fmt.Errorf("audio playback failed: %w", err)
			}
			if err := audioCtx.Err(); err != nil {
				return fmt.Errorf("audio device failed: %w", err)
			}
			return nil
		}
	}
}
