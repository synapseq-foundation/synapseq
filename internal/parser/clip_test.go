// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package parser

import (
	"strings"
	"testing"

	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

func TestParseTrack_Clip(ts *testing.T) {
	tests := []struct {
		line     string
		schedule t.ClipSchedule
		effect   t.EffectType
		amp      float64
	}{
		{`clip bell amplitude 10`, t.ClipSchedule{}, t.EffectOff, 10},
		{`clip bell delay 0 repeat 0 every 0 amplitude 10`, t.ClipSchedule{}, t.EffectOff, 10},
		{`clip bell delay 1.5 amplitude 10`, t.ClipSchedule{Delay: 1.5}, t.EffectOff, 10},
		{`clip bell repeat 2 amplitude 10`, t.ClipSchedule{Repeat: 2}, t.EffectOff, 10},
		{`clip bell delay 1 repeat 2 every 10 effect pan 0.2 intensity 50 amplitude 10`, t.ClipSchedule{Delay: 1, Repeat: 2, Every: 10}, t.EffectPan, 10},
		{`clip bell repeat 1 every 2 effect doppler 4 intensity 30 space orbit speed 10 amplitude 20`, t.ClipSchedule{Repeat: 1, Every: 2}, t.EffectDoppler, 20},
		{`waveform triangle clip bell delay 3 effect modulation 2 intensity 20 amplitude 50`, t.ClipSchedule{Delay: 3}, t.EffectModulation, 50},
	}
	for _, tt := range tests {
		decl, err := NewTextParser(tt.line).ParseTrackDeclaration()
		if err != nil {
			ts.Fatalf("ParseTrackDeclaration(%q) error: %v", tt.line, err)
		}
		if decl.Type != t.TrackClip || decl.SourceName != "bell" || decl.Clip != tt.schedule || decl.EffectType != tt.effect || decl.AmplitudePercent != tt.amp {
			ts.Fatalf("ParseTrackDeclaration(%q) = %+v", tt.line, decl)
		}
	}
}

func TestParseTrack_ClipErrors(ts *testing.T) {
	tests := []struct {
		line string
		want string
	}{
		{`clip`, "expected"},
		{`clip bell`, "expected"},
		{`clip bell every 2 amplitude 10`, "clip every requires repeat"},
		{`clip bell delay -1 amplitude 10`, "clip delay must be between"},
		{`clip bell delay 3601 amplitude 10`, "clip delay must be between"},
		{`clip bell repeat -1 amplitude 10`, "clip repeat must be between"},
		{`clip bell repeat 1001 amplitude 10`, "clip repeat must be between"},
		{`clip bell repeat 1.5 amplitude 10`, "invalid"},
		{`clip bell repeat 1 every -2 amplitude 10`, "clip every must be between"},
		{`clip bell repeat 1 delay 2 amplitude 10`, "expected"},
		{`clip bell every 2 repeat 1 amplitude 10`, "expected"},
		{`music bell delay 2 amplitude 10`, "expected"},
	}
	for _, tt := range tests {
		_, err := NewTextParser(tt.line).ParseTrackDeclaration()
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			ts.Fatalf("ParseTrackDeclaration(%q) error = %v, want %q", tt.line, err, tt.want)
		}
	}
}

func TestParseTrack_ClipStringRoundTrip(ts *testing.T) {
	line := `clip bell delay 1.25 repeat 3 every 7 effect pan 0.1 intensity 30 amplitude 60`
	decl, err := NewTextParser(line).ParseTrackDeclaration()
	if err != nil {
		ts.Fatal(err)
	}
	tr := t.Track{Type: decl.Type, Waveform: decl.Waveform, SourceName: decl.SourceName, Clip: decl.Clip,
		Amplitude: t.AmplitudePercentToRaw(decl.AmplitudePercent),
		Effect:    t.Effect{Type: decl.EffectType, Value: decl.EffectValue, Intensity: t.IntensityPercentToRaw(decl.EffectIntensityPercent)}}
	again, err := NewTextParser(tr.String()).ParseTrackDeclaration()
	if err != nil {
		ts.Fatalf("re-parse %q: %v", tr.String(), err)
	}
	if again.Clip != decl.Clip || again.SourceName != decl.SourceName || again.EffectType != decl.EffectType {
		ts.Fatalf("round trip mismatch: %+v vs %+v", again, decl)
	}
}

func TestParseOption_Clip(ts *testing.T) {
	for line, want := range map[string]string{
		"@clip bell sounds/bell": "sounds/bell",
		"@clip bell":             "bell",
	} {
		parsed, err := NewTextParser(line).ParseOption("")
		if err != nil {
			ts.Fatalf("ParseOption(%q) error: %v", line, err)
		}
		if parsed.Clip["bell"] != want {
			ts.Fatalf("ParseOption(%q) clip = %q, want %q", line, parsed.Clip["bell"], want)
		}
	}
}
