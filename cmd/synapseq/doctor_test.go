// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/synapseq-foundation/synapseq/v4/internal/info"
)

func TestDoctorPlaybackMatchesBuild(t *testing.T) {
	var playback []ToolCheck
	for _, check := range Doctor() {
		if check.Category == "Playback" {
			playback = append(playback, check)
		}
	}
	if len(playback) != 1 {
		t.Fatalf("expected one playback check, got %#v", playback)
	}

	if info.NativePlayback {
		if playback[0].Name != nativePlaybackCheckName || !playback[0].Installed {
			t.Fatalf("expected built-in playback check, got %#v", playback[0])
		}
		if _, ok := DoctorCategories()["Playback"]; ok {
			t.Fatal("ffplay must not be required in native playback builds")
		}
	} else if playback[0].Name != "ffplay" {
		t.Fatalf("expected ffplay playback check, got %#v", playback[0])
	}

	var out bytes.Buffer
	FormatDoctorOutputTo(playback, &out)
	if !strings.Contains(out.String(), playback[0].Name) {
		t.Fatalf("doctor output does not list %q: %q", playback[0].Name, out.String())
	}
}
