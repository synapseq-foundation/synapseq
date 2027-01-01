// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

//go:build playable

package realtime

import (
	"bytes"
	"os"
	"path/filepath"

	"context"
	"errors"
	"github.com/synapseq-foundation/synapseq/v4/core"
	loadedseq "github.com/synapseq-foundation/synapseq/v4/internal/loaded"
	"testing"
)

// Playback itself needs an audio device, so only the paths that return before
// opening one are tested here.
func TestStartPlaybackReturnsCanceledContextWithoutOpeningDevice(t *testing.T) {
	loaded, err := core.NewAppContext().LoadContent("alpha\n  tone 100 binaural 1 amplitude 1\n00:00:00 alpha\n00:00:01 alpha\n")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := StartPlayback(ctx, loaded); !errors.Is(err, context.Canceled) {
		t.Fatalf("StartPlayback: expected context.Canceled, got %v", err)
	}
	if err := Play(ctx, loaded); !errors.Is(err, context.Canceled) {
		t.Fatalf("Play: expected context.Canceled, got %v", err)
	}
	if otoCtx != nil {
		t.Fatal("audio device was opened for a canceled context")
	}
}

func TestPlaybackTrackEditsDoNotModifyLoadedExports(t *testing.T) {
	loaded, err := core.NewAppContext().LoadContent("alpha\n  tone 100 amplitude 10\n00:00:00 alpha\n00:00:01 alpha\n")
	if err != nil {
		t.Fatal(err)
	}

	var before, after bytes.Buffer
	if err := loaded.Stream(&before); err != nil {
		t.Fatal(err)
	}
	renderer, err := loadedseq.NewRenderer(loaded)
	if err != nil {
		t.Fatal(err)
	}
	playback := &Playback{edits: renderer.EnableTrackEdits()}
	session := &Playback{edits: playback.edits}
	edited := false
	if err := renderer.Render(func(samples []int) error {
		if edited {
			return nil
		}
		tracks := playback.Tracks()
		if len(tracks) != 1 || tracks[0].Channel != 1 || tracks[0].Crossfade {
			t.Fatalf("unexpected tracks: %+v", tracks)
		}
		ref := tracks[0].Ref
		if err := session.SetTrackParameter(ref, AmplitudeLeft, 0); !errors.Is(err, ErrTrackUnavailable) {
			t.Fatalf("edit accepted a reference from another session: %v", err)
		}
		if err := playback.SetTrackParameter(ref, AmplitudeLeft, 0); err != nil {
			return err
		}
		edited = true
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if !edited {
		t.Fatal("playback never published a track snapshot")
	}
	if err := loaded.Stream(&after); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before.Bytes(), after.Bytes()) {
		t.Fatal("live edit changed Stream output")
	}

	path := filepath.Join(t.TempDir(), "export.wav")
	if err := loaded.WAV(path); err != nil {
		t.Fatal(err)
	}
	wav, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(wav[44:], before.Bytes()) {
		t.Fatal("live edit changed WAV output")
	}
}
