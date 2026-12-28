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
		{`speak config`, "speak config name"},
		{`speak config "calm" "In." amplitude 50`, ""},
		{`speak "In." config calm amplitude 50`, "expected"},
	}
	for _, tt := range tests {
		_, err := NewTextParser(tt.line).ParseTrackDeclaration()
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			ts.Fatalf("ParseTrackDeclaration(%q) error = %v, want %q", tt.line, err, tt.want)
		}
	}
}

func TestParseTrack_SpeakStringRoundTrip(ts *testing.T) {
	line := `speak config calm "Say \"om\" \\ now {x}" delay 2.5 repeat 3 every 4 speed 0.9 voice "Aaron (Enhanced)" effect pan 0.1 intensity 30 amplitude 60`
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
	if again.Speech.Text != decl.Speech.Text || again.Speech.Voice != decl.Speech.Voice || again.Speech.Config.Name != "calm" || again.Schedule != decl.Schedule {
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

func TestParseTrack_SpeakConfig(ts *testing.T) {
	tests := []struct {
		line string
		want string
	}{
		{`speak "Relax." amplitude 60`, ""},
		{`speak config calm "Relax." amplitude 60`, "calm"},
		{`speak config none "Relax." delay 2 speed 0.9 amplitude 60`, "none"},
		{`waveform sine speak config my-voice "Relax." amplitude 60`, "my-voice"},
	}
	for _, tt := range tests {
		decl, err := NewTextParser(tt.line).ParseTrackDeclaration()
		if err != nil {
			ts.Fatalf("ParseTrackDeclaration(%q) error: %v", tt.line, err)
		}
		if decl.Speech.Text != "Relax." || decl.Speech.Config.Name != tt.want {
			ts.Fatalf("ParseTrackDeclaration(%q) speech = %+v, want config %q", tt.line, decl.Speech, tt.want)
		}
	}
}

func TestParseOption_SpeakConfigDefinition(ts *testing.T) {
	parsed, err := NewTextParser("@speak gentle 30 45.5 20 -1.5 25 0.8 1").ParseOption("")
	if err != nil {
		ts.Fatalf("unexpected error: %v", err)
	}
	want := []t.SpeechConfig{{Name: "gentle", Warmth: 30, Softness: 45.5, DeEsser: 20, Pitch: -1.5, Compression: 25, Fade: 0.8, Normalize: true}}
	if !reflect.DeepEqual(parsed.SpeakConfigs, want) {
		ts.Fatalf("SpeakConfigs = %+v, want %+v", parsed.SpeakConfigs, want)
	}
}

func TestParseOption_SpeakConfigDefinitionErrors(ts *testing.T) {
	tests := []struct {
		line string
		want string
	}{
		{"@speak", "speak config name"},
		{"@speak calm 0 0 0 0 0 0 0", "reserved for a built-in config"},
		{"@speak NONE 0 0 0 0 0 0 0", "reserved for a built-in config"},
		{"@speak bad:name 0 0 0 0 0 0 0", ""},
		{"@speak x 0 0 0 0 0 0", "normalize value"},
		{"@speak x 0 0", "deesser value"},
		{"@speak x 0 0 0 0 0 0 0 0", "unexpected token after option definition"},
		{"@speak x 101 0 0 0 0 0 0", "warmth must be between 0 and 100"},
		{"@speak x 0 -1 0 0 0 0 0", "softness must be between 0 and 100"},
		{"@speak x 0 0 100.5 0 0 0 0", "deesser must be between 0 and 100"},
		{"@speak x 0 0 0 -7 0 0 0", "pitch must be between -6 and 6"},
		{"@speak x 0 0 0 6.5 0 0 0", "pitch must be between -6 and 6"},
		{"@speak x 0 0 0 0 200 0 0", "compression must be between 0 and 100"},
		{"@speak x 0 0 0 0 0 5.5 0", "fade must be between 0 and 5"},
		{"@speak x 0 0 0 0 0 0 2", "normalize must be 0 or 1"},
		{"@speak x 0 0 0 0 0 0 yes", ""},
	}
	for _, tt := range tests {
		_, err := NewTextParser(tt.line).ParseOption("")
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			ts.Errorf("ParseOption(%q) error = %v, want %q", tt.line, err, tt.want)
		}
	}
}
