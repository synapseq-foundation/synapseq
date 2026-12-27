// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package sequence

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// speakPresets returns n presets named prefix0.., each speaking a distinct
// 1000-character phrase built from fill.
func speakPresets(n int) string { return namedSpeakPresets("p", "x", n) }

func namedSpeakPresets(prefix, fill string, n int) string {
	var b strings.Builder
	for i := range n {
		fmt.Fprintf(&b, "%s%d\n  speak \"%s%03d\" amplitude 50\n\n", prefix, i, strings.Repeat(fill, 997), i)
	}
	return b.String()
}

func TestSpeakSequenceLimit(ts *testing.T) {
	ok := speakPresets(10) + "00:00:00 p0\n00:01:00 p1\n"
	if _, err := loadTextSequenceFile(ts, writeSeqFile(ts, ok)); err != nil {
		ts.Fatalf("10000 characters must pass: %v", err)
	}

	repeated := speakPresets(10) + "p10\n  speak \"" + strings.Repeat("x", 997) + "000\" voice Other amplitude 50\n\n00:00:00 p0\n00:01:00 p1\n"
	_, err := loadTextSequenceFile(ts, writeSeqFile(ts, repeated))
	if err == nil || !strings.Contains(err.Error(), "adds up to 11000 characters; the limit is 10000") || !strings.Contains(err.Error(), ":32:") {
		ts.Fatalf("error = %v", err)
	}

	same := speakPresets(10) + "p10\n  speak \"" + strings.Repeat("x", 997) + "000\" amplitude 70\n\n00:00:00 p0\n00:01:00 p1\n"
	if _, err := loadTextSequenceFile(ts, writeSeqFile(ts, same)); err != nil {
		ts.Fatalf("repeated phrase must not count twice: %v", err)
	}
}

func TestSpeakSequenceLimitIncludesExtends(ts *testing.T) {
	path := writeExtendsFile(ts, "configs/base.spsc", speakPresets(6))
	main := fmt.Sprintf("@extends %s\n\n", strings.TrimSuffix(filepath.Base(path), ".spsc")) +
		namedSpeakPresets("q", "y", 5) + "00:00:00 q0\n00:01:00 q1\n"
	mainPath := writeRelFile(ts, filepath.Dir(path), "main.spsq", main)
	_, err := loadTextSequenceFile(ts, mainPath)
	if err == nil || !strings.Contains(err.Error(), "the limit is 10000") {
		ts.Fatalf("error = %v", err)
	}
}
