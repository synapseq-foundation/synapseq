// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package cli

import (
	"testing"

	"github.com/synapseq-foundation/synapseq/v4/internal/info"
)

func TestAdvancedHelpShowsFFplayPathOnlyWithoutNativePlayback(t *testing.T) {
	shown := false
	for _, option := range advancedHelpOptions() {
		if option.FlagText == "-ffplay-path PATH" {
			shown = true
		}
	}
	if shown == info.NativePlayback {
		t.Fatalf("-ffplay-path shown=%v with NativePlayback=%v", shown, info.NativePlayback)
	}
}
