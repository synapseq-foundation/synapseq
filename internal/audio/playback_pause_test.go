// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package audio

import (
	"testing"

	audiostatus "github.com/synapseq-foundation/synapseq/v4/internal/audio/status"
)

// SetPaused may run before or after the render loop attaches the progress bar.
func TestSetPausedBeforeAndAfterAttachProgress(t *testing.T) {
	r := &AudioRenderer{}
	r.SetPaused(true) // no progress bar yet: must not panic

	progress := audiostatus.NewProgress(nil, false, 1000, 100, nil, audiostatus.NoPlaybackControls)
	r.attachProgress(progress)
	r.SetPaused(false)

	r.progressMu.Lock()
	defer r.progressMu.Unlock()
	if r.paused || r.progress != progress {
		t.Fatalf("paused=%v attached=%v", r.paused, r.progress == progress)
	}
}
