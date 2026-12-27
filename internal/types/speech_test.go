// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package types

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestSpeechQuoteRoundTrip(ts *testing.T) {
	for _, text := range []string{"", "Relax.", `say "om"`, `back\\slash`, `brace \{x}`, "Inhale. {2s} Exhale.", "Você está aqui"} {
		got, err := UnquoteSpeechText(QuoteSpeechText(text))
		if err != nil || got != text {
			ts.Fatalf("round trip of %q = %q, %v", text, got, err)
		}
	}
	for _, bad := range []string{`"open`, `"a\nb"`, `"a"b"`, `x`, `"end\"`} {
		if _, err := UnquoteSpeechText(bad); err == nil {
			ts.Fatalf("UnquoteSpeechText(%q) accepted", bad)
		}
	}
}

func TestSpeechValidateAndKey(ts *testing.T) {
	if err := (Speech{Text: "hi"}).Validate(); err != nil {
		ts.Fatal(err)
	}
	for _, bad := range []Speech{{Text: "  "}, {Text: "hi", Speed: 0.4}, {Text: "hi", Speed: 2.5}} {
		if err := bad.Validate(); err == nil {
			ts.Fatalf("Validate(%+v) accepted", bad)
		}
	}
	if (Speech{Text: "hi"}).Key() != (Speech{Text: "hi", Speed: 1}).Key() {
		ts.Fatal("default speed must share the key of speed 1")
	}
	if (Speech{Text: "hi"}).Key() == (Speech{Text: "hi", Voice: "x"}).Key() {
		ts.Fatal("voice must change the key")
	}
}

func TestSpeakTrackString(ts *testing.T) {
	tr := Track{
		Type:      TrackSpeak,
		Waveform:  WaveformSine,
		Speech:    Speech{Text: `Say "om"`, Voice: "Aaron (Enhanced)", Speed: 0.9},
		Amplitude: AmplitudePercentToRaw(60),
		Effect:    Effect{Type: EffectPan, Value: 0.1, Intensity: IntensityPercentToRaw(30)},
	}
	want := `waveform sine speak "Say \"om\"" speed 0.90 voice "Aaron (Enhanced)" effect pan 0.10 intensity 30.00 amplitude left 60.00 right 60.00`
	if got := tr.String(); got != want {
		ts.Fatalf("String() = %q\nwant       %q", got, want)
	}
	if !strings.Contains(tr.ShortString(), `speak:"Say \"om\""`) {
		ts.Fatalf("ShortString() = %q", tr.ShortString())
	}
}

func TestSpeechParts(ts *testing.T) {
	tests := []struct {
		text string
		want []SpeechPart
	}{
		{"Relax.", []SpeechPart{{Text: "Relax."}}},
		{"Inhale. {2s} Exhale.", []SpeechPart{{Text: "Inhale."}, {Pause: 2 * time.Second}, {Text: "Exhale."}}},
		{"{1.5s}Start{500ms}{250ms}end{ 1s }", []SpeechPart{{Pause: 1500 * time.Millisecond}, {Text: "Start"}, {Pause: 750 * time.Millisecond}, {Text: "end"}, {Pause: time.Second}}},
		{`Use \{braces} and \\ slash`, []SpeechPart{{Text: `Use {braces} and \ slash`}}},
		{"A {50ms} B {60s} C", []SpeechPart{{Text: "A"}, {Pause: 50 * time.Millisecond}, {Text: "B"}, {Pause: time.Minute}, {Text: "C"}}},
	}
	for _, tt := range tests {
		got, err := Speech{Text: tt.text}.Parts()
		if err != nil || !reflect.DeepEqual(got, tt.want) {
			ts.Fatalf("Parts(%q) = %+v, %v; want %+v", tt.text, got, err, tt.want)
		}
	}

	bad := map[string]string{
		"A {2} B":    "invalid pause",
		"A {abc} B":  "invalid pause",
		"A {2m} B":   "invalid pause",
		"A {-1s} B":  "must be between",
		"A {10ms} B": "must be between",
		"A {61s} B":  "must be between",
		"A {2s B":    "unclosed pause",
		"{2s} {1s}":  "cannot be empty",
		"   ":        "cannot be empty",
		`A \n B`:     "invalid escape",
		"A {NaNs} B": "invalid pause",
	}
	for text, want := range bad {
		if _, err := (Speech{Text: text}).Parts(); err == nil || !strings.Contains(err.Error(), want) {
			ts.Fatalf("Parts(%q) error = %v, want %q", text, err, want)
		}
	}
}

func TestSpeechShortTextSkipsPauses(ts *testing.T) {
	if got := (Speech{Text: "Inhale. {2s} Exhale."}).ShortText(); got != "Inhale. Exhale." {
		ts.Fatalf("ShortText() = %q", got)
	}
}

func TestSpeechLimits(ts *testing.T) {
	at := strings.Repeat("á", MaxSpeechChars)
	if err := (Speech{Text: at + " {10s}"}).Validate(); err != nil {
		ts.Fatalf("limit must be inclusive and count runes: %v", err)
	}
	if err := (Speech{Text: at + "x"}).Validate(); err == nil || !strings.Contains(err.Error(), "1001 characters; the limit is 1000") {
		ts.Fatalf("error = %v", err)
	}
	pauses := "a" + strings.Repeat(" {60s}", 5)
	if err := (Speech{Text: pauses}).Validate(); err != nil {
		ts.Fatalf("5 minutes of pauses must pass: %v", err)
	}
	if err := (Speech{Text: pauses + " {1s}"}).Validate(); err == nil || !strings.Contains(err.Error(), "pauses add up to 5m1s") {
		ts.Fatalf("error = %v", err)
	}
}

func TestSpeechBudget(ts *testing.T) {
	var b SpeechBudget
	phrase := strings.Repeat("x", 999)
	for i := range 10 {
		s := Speech{Text: phrase + string(rune('a'+i))}
		if err := b.Add(s); err != nil {
			ts.Fatalf("add %d: %v", i, err)
		}
		if err := b.Add(s); err != nil {
			ts.Fatalf("repeated phrase must not count again: %v", err)
		}
	}
	if err := b.Add(Speech{Text: phrase + "a", Speed: 1}); err != nil {
		ts.Fatalf("default speed equals speed 1: %v", err)
	}
	if err := b.Add(Speech{Text: "y"}); err == nil || !strings.Contains(err.Error(), "10001 characters; the limit is 10000") {
		ts.Fatalf("error = %v", err)
	}
	var v SpeechBudget
	_ = v.Add(Speech{Text: "same {1s} words"})
	before := v.chars
	_ = v.Add(Speech{Text: "same", Voice: "other"})
	if v.chars != before+4 {
		ts.Fatal("another voice is a distinct phrase")
	}
}
