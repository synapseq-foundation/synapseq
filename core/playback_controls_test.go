// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import (
	"testing"

	audiostatus "github.com/synapseq-foundation/synapseq/v4/internal/audio/status"
)

func TestWithPlaybackControls(t *testing.T) {
	base := NewAppContext().WithProgress(nil, false)
	for _, tc := range []struct {
		name string
		ctx  *AppContext
		want audiostatus.PlaybackControls
	}{
		{"none", base, audiostatus.NoPlaybackControls},
		{"stop", base.WithPlaybackControls(false), audiostatus.StopControl},
		{"stop and pause", base.WithPlaybackControls(true), audiostatus.StopAndPauseControls},
	} {
		if got := tc.ctx.playbackControls(); got != tc.want {
			t.Errorf("%s: got %d, want %d", tc.name, got, tc.want)
		}
	}
	if base.playbackControls() != audiostatus.NoPlaybackControls {
		t.Fatal("WithPlaybackControls modified the original context")
	}
}
