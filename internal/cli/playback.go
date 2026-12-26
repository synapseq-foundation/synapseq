// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package cli

import "github.com/synapseq-foundation/synapseq/v4/internal/info"

// ffplayPathUsage describes -ffplay-path, which only affects builds without native playback.
const ffplayPathUsage = "Path to ffplay executable"

// playUsage describes -play for the playback engine compiled into this build.
func playUsage() string {
	if info.NativePlayback {
		return "Play audio in real time"
	}
	return "Play audio using ffplay"
}

// playExampleDescription describes the quick-start playback example for this build.
func playExampleDescription() string {
	if info.NativePlayback {
		return "Play the sequence in real time"
	}
	return "Play the sequence directly with ffplay"
}
