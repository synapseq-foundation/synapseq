// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package sequence

import (
	"path/filepath"
	"strings"
	"testing"

	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

const clipSequence = `
@clip bell audio/bell

alpha
  clip bell delay 1 repeat 2 every 3 amplitude 20

00:00:00 alpha
00:00:10 alpha
`

func TestLoadTextSequence_ClipPrefersMP3ThenWAV(ts *testing.T) {
	tests := []struct {
		files []string
		want  string
	}{
		{[]string{"audio/bell.mp3", "audio/bell.wav"}, "bell.mp3"},
		{[]string{"audio/bell.wav"}, "bell.wav"},
	}
	for _, tt := range tests {
		path := writeSeqFile(ts, clipSequence)
		for _, file := range tt.files {
			writeRelBytes(ts, filepath.Dir(path), file, nil)
		}
		result, err := loadTextSequenceFile(ts, path)
		if err != nil {
			ts.Fatalf("LoadTextSequence error: %v", err)
		}
		want := filepath.Join(filepath.Dir(path), "audio", tt.want)
		if result.Options.Clip["bell"] != want {
			ts.Fatalf("clip path = %q, want %q", result.Options.Clip["bell"], want)
		}
		if got := result.Periods[0].TrackStart[0].Schedule; got != (t.Schedule{Delay: 1, Repeat: 2, Every: 3}) {
			ts.Fatalf("clip schedule = %+v", got)
		}
	}
}

func TestLoadTextSequence_ClipReportsMP3AndWAVWhenMissing(ts *testing.T) {
	path := writeSeqFile(ts, clipSequence)
	_, err := loadTextSequenceFile(ts, path)
	if err == nil || !strings.Contains(err.Error(), "clip file not found") || !strings.Contains(err.Error(), "bell.mp3") || !strings.Contains(err.Error(), "bell.wav") {
		ts.Fatalf("LoadTextSequence error = %v, want clip file not found with both paths", err)
	}
}

func TestLoadTextSequence_ClipFromExtends(ts *testing.T) {
	dir := ts.TempDir()
	writeRelBytes(ts, dir, "audio/bell.wav", nil)
	writeRelFile(ts, dir, "shared.spsc", "@clip bell audio/bell\n\nchime\n  clip bell repeat 1 amplitude 20\n")
	path := writeRelFile(ts, dir, "sequence.spsq", "@extends shared\n\n00:00:00 chime\n00:00:05 chime\n")

	result, err := loadTextSequenceFile(ts, path)
	if err != nil {
		ts.Fatalf("LoadTextSequence with extended clip: %v", err)
	}
	if result.Options.Clip["bell"] != filepath.Join(dir, "audio", "bell.wav") {
		ts.Fatalf("clip path = %q", result.Options.Clip["bell"])
	}
	if got := result.Periods[0].TrackStart[0]; got.Type != t.TrackClip || got.Schedule.Repeat != 1 {
		ts.Fatalf("track = %+v", got)
	}
}
