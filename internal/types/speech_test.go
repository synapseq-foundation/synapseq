// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package types

import (
	"strings"
	"testing"
)

func TestSpeechQuoteRoundTrip(ts *testing.T) {
	for _, text := range []string{"", "Relax.", `say "om"`, `back\slash`, `brace {x}`, "Você está aqui"} {
		got, err := UnquoteSpeechText(QuoteSpeechText(text))
		if err != nil || got != text {
			ts.Fatalf("round trip of %q = %q, %v", text, got, err)
		}
	}
	for _, bad := range []string{`"open`, `"a\nb"`, `"a\{b"`, `"a"b"`, `x`, `"end\"`} {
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

func TestSpeechRejectsRemovedPauses(ts *testing.T) {
	for _, text := range []string{"Inhale. {2s} Exhale.", "A {500ms} B", "{ 1.5s }Start"} {
		if err := (Speech{Text: text}).Validate(); err == nil || !strings.Contains(err.Error(), "speak pauses such as {2s} were removed") {
			ts.Fatalf("Validate(%q) error = %v, want migration error", text, err)
		}
	}
	for _, text := range []string{"Use {braces} freely", "Count {2} breaths", "{"} {
		if err := (Speech{Text: text}).Validate(); err != nil {
			ts.Fatalf("Validate(%q) = %v, want plain text", text, err)
		}
	}
}

func TestSpeechShortText(ts *testing.T) {
	if got := (Speech{Text: "  Inhale.  "}).ShortText(); got != "Inhale." {
		ts.Fatalf("ShortText() = %q", got)
	}
}

func TestSpeakTrackStringWithSchedule(ts *testing.T) {
	tr := Track{Type: TrackSpeak, Waveform: WaveformSine, Speech: Speech{Text: "Exhale."}, Schedule: Schedule{Delay: 8, Repeat: 2, Every: 4}, Amplitude: AmplitudePercentToRaw(60)}
	want := `waveform sine speak "Exhale." delay 8 repeat 2 every 4 speed 1.00 amplitude left 60.00 right 60.00`
	if got := tr.String(); got != want {
		ts.Fatalf("String() = %q\nwant       %q", got, want)
	}
	if err := tr.Validate(); err != nil {
		ts.Fatal(err)
	}
}

func TestSpeechLimits(ts *testing.T) {
	at := strings.Repeat("á", MaxSpeechChars)
	if err := (Speech{Text: at}).Validate(); err != nil {
		ts.Fatalf("limit must be inclusive and count runes: %v", err)
	}
	if err := (Speech{Text: at + "x"}).Validate(); err == nil || !strings.Contains(err.Error(), "1001 characters; the limit is 1000") {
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
	_ = v.Add(Speech{Text: "same words"})
	before := v.chars
	_ = v.Add(Speech{Text: "same", Voice: "other"})
	if v.chars != before+4 {
		ts.Fatal("another voice is a distinct phrase")
	}
}
