// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

//go:build !playable

package core

import (
	"context"
	"errors"
	"testing"
)

func TestPlayUnsupportedWithoutPlayableTag(t *testing.T) {
	loaded, err := NewAppContext().LoadContent("alpha\n  tone 100 binaural 1 amplitude 1\n00:00:00 alpha\n00:00:01 alpha\n")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := loaded.StartPlayback(context.Background()); !errors.Is(err, errPlaybackUnsupported) {
		t.Fatalf("StartPlayback: expected unsupported playback error, got %v", err)
	}
	if err := loaded.Play(context.Background()); !errors.Is(err, errPlaybackUnsupported) {
		t.Fatalf("expected unsupported playback error, got %v", err)
	}
}

func TestUnsupportedPlaybackVolume(t *testing.T) {
	var p Playback
	p.SetVolume(10)
	if p.Volume() != MaxPlaybackVolume {
		t.Fatalf("got %d, want %d", p.Volume(), MaxPlaybackVolume)
	}
}

func TestUnsupportedPlaybackChannelMix(t *testing.T) {
	var p Playback
	p.Mute(1)
	p.Solo(2)
	p.Reset()
	if p.Muted(1) || p.Soloed(2) {
		t.Fatal("unsupported playback reported active mute or solo")
	}
}
