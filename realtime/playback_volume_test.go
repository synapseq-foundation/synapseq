// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package realtime

import "testing"

func TestClampPlaybackVolume(t *testing.T) {
	for in, want := range map[int]int{-10: 0, 0: 0, 55: 55, 100: 100, 130: 100} {
		if got := clampPlaybackVolume(in); got != want {
			t.Errorf("clampPlaybackVolume(%d) = %d, want %d", in, got, want)
		}
	}
}
