// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

//go:build playable

package core

import (
	"context"
	"errors"
	"testing"
)

// Playback itself needs an audio device, so only the paths that return before
// opening one are tested here.
func TestStartPlaybackReturnsCanceledContextWithoutOpeningDevice(t *testing.T) {
	loaded, err := NewAppContext().LoadContent("alpha\n  tone 100 binaural 1 amplitude 1\n00:00:00 alpha\n00:00:01 alpha\n")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := loaded.StartPlayback(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("StartPlayback: expected context.Canceled, got %v", err)
	}
	if err := loaded.Play(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("Play: expected context.Canceled, got %v", err)
	}
	if otoCtx != nil {
		t.Fatal("audio device was opened for a canceled context")
	}
}
