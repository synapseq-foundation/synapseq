// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package parser

import (
	"reflect"
	"strings"
	"testing"

	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

func TestScanTokens_QuotedStrings(ts *testing.T) {
	tests := []struct {
		line string
		want []string
	}{
		{`speak "Relax now" amplitude 50`, []string{`speak`, `"Relax now"`, `amplitude`, `50`}},
		{`speak "say \"hi\" \\ ok" voice x`, []string{`speak`, `"say \"hi\" \\ ok"`, `voice`, `x`}},
		{`speak "unterminated text`, []string{`speak`, `"unterminated text`}},
		{`speak ""`, []string{`speak`, `""`}},
		{`tone 200 amplitude 10`, []string{`tone`, `200`, `amplitude`, `10`}},
	}
	for _, tt := range tests {
		got, spans := scanTokens(tt.line)
		if !reflect.DeepEqual(got, tt.want) {
			ts.Fatalf("scanTokens(%q) = %q, want %q", tt.line, got, tt.want)
		}
		for i, span := range spans {
			if tt.line[span.Column-1:span.EndColumn-1] != got[i] {
				ts.Fatalf("span %d of %q does not cover %q", i, tt.line, got[i])
			}
		}
	}
}

func TestParseTrack_Speak(ts *testing.T) {
	tests := []struct {
		line   string
		speech t.Speech
		effect t.EffectType
		amp    float64
	}{
		{`speak "Relax now." amplitude 60`, t.Speech{Text: "Relax now."}, t.EffectOff, 60},
		{`speak "Relax now." speed 0.8 amplitude 60`, t.Speech{Text: "Relax now.", Speed: 0.8}, t.EffectOff, 60},
		{`speak "Relax." voice Luciana amplitude 60`, t.Speech{Text: "Relax.", Voice: "Luciana"}, t.EffectOff, 60},
		{`speak "Relax." speed 1.5 voice "Aaron (Enhanced)" effect pan 0.1 intensity 30 amplitude 70`, t.Speech{Text: "Relax.", Speed: 1.5, Voice: "Aaron (Enhanced)"}, t.EffectPan, 70},
		{`speak "Say \"om\"." amplitude 50`, t.Speech{Text: `Say "om".`}, t.EffectOff, 50},
		{`speak "Use {braces} and \\ slash." amplitude 50`, t.Speech{Text: `Use {braces} and \ slash.`}, t.EffectOff, 50},
		{`waveform triangle speak "Relax." effect modulation 2 intensity 20 amplitude 50`, t.Speech{Text: "Relax."}, t.EffectModulation, 50},
	}
	for _, tt := range tests {
		decl, err := NewTextParser(tt.line).ParseTrackDeclaration()
		if err != nil {
			ts.Fatalf("ParseTrackDeclaration(%q) error: %v", tt.line, err)
		}
		if !decl.Schedule.IsZero() {
			ts.Fatalf("ParseTrackDeclaration(%q) schedule = %+v, want none", tt.line, decl.Schedule)
		}
		if decl.Type != t.TrackSpeak || decl.Speech != tt.speech || decl.EffectType != tt.effect || decl.AmplitudePercent != tt.amp {
			ts.Fatalf("ParseTrackDeclaration(%q) = %+v", tt.line, decl)
		}
		if decl.SourceName != tt.speech.Key() {
			ts.Fatalf("SourceName = %q, want %q", decl.SourceName, tt.speech.Key())
		}
	}
}

func TestParseTrack_SpeakErrors(ts *testing.T) {
	tests := []struct {
		line string
		want string
	}{
		{`speak Relax amplitude 50`, "expected a double-quoted string"},
		{`speak "Relax amplitude 50`, "unterminated quoted string"},
		{`speak "bad \n escape" amplitude 50`, "invalid escape"},
		{`speak "" amplitude 50`, "speak text cannot be empty"},
		{`speak "Relax." speed 3 amplitude 50`, "speak speed must be between"},
		{`speak "Relax." speed 0.4 amplitude 50`, "speak speed must be between"},
		{`speak "Relax." voice "" amplitude 50`, "voice name cannot be empty"},
		{`speak "Relax." voice x speed 1 amplitude 50`, "expected"},
		{`speak "Relax."`, "expected"},
		{`speak "Relax." amplitude 50 extra`, "unexpected token"},
		{`speak "In. {2s} Out." amplitude 50`, "speak pauses such as {2s} were removed"},
		{`speak "In. \{x}." amplitude 50`, "invalid escape"},
		{`speak "In." every 2 amplitude 50`, "every requires repeat"},
		{`speak "In." delay -1 amplitude 50`, "delay must be between"},
		{`speak "In." speed 1 delay 2 amplitude 50`, "expected"},
		{`speak "In." repeat 1 delay 2 amplitude 50`, "expected"},
		{`speak "In." voice "a\\b" amplitude 50`, "cannot contain backslashes"},
	}
	for _, tt := range tests {
		_, err := NewTextParser(tt.line).ParseTrackDeclaration()
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			ts.Fatalf("ParseTrackDeclaration(%q) error = %v, want %q", tt.line, err, tt.want)
		}
	}
}

func TestParseTrack_SpeakStringRoundTrip(ts *testing.T) {
	line := `speak "Say \"om\" \\ now {x}" delay 2.5 repeat 3 every 4 speed 0.9 voice "Aaron (Enhanced)" effect pan 0.1 intensity 30 amplitude 60`
	decl, err := NewTextParser(line).ParseTrackDeclaration()
	if err != nil {
		ts.Fatal(err)
	}
	tr := t.Track{Type: decl.Type, Waveform: decl.Waveform, Speech: decl.Speech, SourceName: decl.SourceName, Schedule: decl.Schedule,
		Amplitude: t.AmplitudePercentToRaw(decl.AmplitudePercent),
		Effect:    t.Effect{Type: decl.EffectType, Value: decl.EffectValue, Intensity: t.IntensityPercentToRaw(decl.EffectIntensityPercent)}}
	again, err := NewTextParser(tr.String()).ParseTrackDeclaration()
	if err != nil {
		ts.Fatalf("re-parse %q: %v", tr.String(), err)
	}
	if again.Speech.Text != decl.Speech.Text || again.Speech.Voice != decl.Speech.Voice || again.SourceName != decl.SourceName || again.Schedule != decl.Schedule {
		ts.Fatalf("round trip mismatch: %+v vs %+v", again.Speech, decl.Speech)
	}
}

func TestParseTrack_SpeakSchedule(ts *testing.T) {
	tests := []struct {
		line     string
		schedule t.Schedule
		speech   t.Speech
	}{
		{`speak "Inhale." delay 8 amplitude 60`, t.Schedule{Delay: 8}, t.Speech{Text: "Inhale."}},
		{`speak "Exhale." delay 12 repeat 3 every 6 speed 0.9 voice "Samantha" amplitude 60`, t.Schedule{Delay: 12, Repeat: 3, Every: 6}, t.Speech{Text: "Exhale.", Speed: 0.9, Voice: "Samantha"}},
		{`speak "Again." repeat 2 effect pan 0.1 intensity 30 amplitude 60`, t.Schedule{Repeat: 2}, t.Speech{Text: "Again."}},
	}
	for _, tt := range tests {
		decl, err := NewTextParser(tt.line).ParseTrackDeclaration()
		if err != nil {
			ts.Fatalf("ParseTrackDeclaration(%q) error: %v", tt.line, err)
		}
		if decl.Schedule != tt.schedule || decl.Speech != tt.speech {
			ts.Fatalf("ParseTrackDeclaration(%q) = schedule %+v speech %+v", tt.line, decl.Schedule, decl.Speech)
		}
	}
}
