// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package ai

import (
	"testing"
	"time"
)

func TestRequestedDuration(t *testing.T) {
	for prompt, want := range map[string]time.Duration{
		"relaxation with 5 minutes": 5 * time.Minute,
		"a 3-minute session":        3 * time.Minute,
		"30 seconds":                30 * time.Second,
		"5 to 10 minutes":           0,
		"5-10 minutes":              0,
		"5.5 minutes":               0,
		"5 minutes then 30 seconds": 0,
		"relaxation":                0,
	} {
		if got := RequestedDuration(prompt); got != want {
			t.Errorf("RequestedDuration(%q) = %v, want %v", prompt, got, want)
		}
	}
}
