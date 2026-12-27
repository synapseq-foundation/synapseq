// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package audio

import (
	"testing"

	audiostatus "github.com/synapseq-foundation/synapseq/v4/internal/audio/status"
	types "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

// SetPaused may run before or after the render loop attaches the progress bar.
func TestSetPausedBeforeAndAfterAttachProgress(t *testing.T) {
	r := &AudioRenderer{}
	r.SetPaused(true) // no progress bar yet: must not panic
	r.SetPlaybackVolume(70)

	progress := audiostatus.NewProgress(audiostatus.ProgressOptions{TotalMs: 1000, TotalFrames: 100})
	r.attachProgress(progress)
	r.SetPaused(false)

	r.progressMu.Lock()
	defer r.progressMu.Unlock()
	if r.paused || r.volume != 70 || r.progress != progress {
		t.Fatalf("paused=%v volume=%d attached=%v", r.paused, r.volume, r.progress == progress)
	}
}

func TestNewAudioRendererStartsAtFullPlaybackVolume(t *testing.T) {
	r, err := NewAudioRenderer([]types.Period{{Time: 0}}, &AudioRendererOptions{SampleRate: 8000, Volume: 40})
	if err != nil {
		t.Fatal(err)
	}
	if r.volume != 100 {
		t.Fatalf("playback volume starts at %d, want 100 regardless of the sequence volume", r.volume)
	}
}
