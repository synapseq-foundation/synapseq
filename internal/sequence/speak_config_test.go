// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package sequence

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/synapseq-foundation/synapseq/v4/internal/diag"
	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

func TestLoadTextSequence_SpeakConfig(ts *testing.T) {
	seq := `
@speak gentle 30 45 20 -1.5 25 0.8 0

alpha
  speak "One." amplitude 50
  speak config none "Two." amplitude 50
  speak config calm "Three." amplitude 50
  speak config gentle "Four." amplitude 50

00:00:00 alpha
00:00:01 alpha
`
	sequence, err := loadTextSequenceFile(ts, writeSeqFile(ts, seq))
	if err != nil {
		ts.Fatalf("load sequence: %v", err)
	}
	var calm t.SpeechConfig
	for _, builtin := range t.BuiltinSpeechConfigs() {
		if builtin.Name == t.SpeechConfigCalm {
			calm = builtin
		}
	}
	want := []t.SpeechConfig{
		{},
		{},
		calm,
		{Name: "gentle", Warmth: 30, Softness: 45, DeEsser: 20, Pitch: -1.5, Compression: 25, Fade: 0.8},
	}
	tracks := sequence.Periods[0].TrackStart
	for i, config := range want {
		if tracks[i].Speech.Config != config {
			ts.Fatalf("track %d config = %+v, want %+v", i, tracks[i].Speech.Config, config)
		}
		if tracks[i].SourceName != tracks[i].Speech.Key() {
			ts.Fatalf("track %d SourceName = %q, want %q", i, tracks[i].SourceName, tracks[i].Speech.Key())
		}
	}
}

func TestLoadTextSequence_SpeakConfigChangesSynthesisKey(ts *testing.T) {
	plain := t.Speech{Text: "Relax."}
	calm := t.Speech{Text: "Relax.", Config: t.BuiltinSpeechConfigs()[2]}
	if plain.Key() == calm.Key() {
		ts.Fatalf("speech key must include the config: %q", plain.Key())
	}
}

func TestLoadTextSequence_RejectsUnknownSpeakConfig(ts *testing.T) {
	seq := `
alpha
  speak config calmm "Relax." amplitude 50

00:00:00 alpha
00:00:01 alpha
`
	_, err := loadTextSequenceFile(ts, writeSeqFile(ts, seq))
	if err == nil || !strings.Contains(err.Error(), `unknown speak config "calmm"`) {
		ts.Fatalf("expected unknown speak config error, got %v", err)
	}
	diagnostic, ok := diag.As(err)
	if !ok || diagnostic.Span.Column != 16 || diagnostic.Span.EndColumn != 21 {
		ts.Fatalf("expected calmm span 16..21, got %#v", diagnostic)
	}
	if diagnostic.Suggestion != `did you mean "calm"?` {
		ts.Fatalf("expected calm suggestion, got %q", diagnostic.Suggestion)
	}
}

func TestLoadTextSequence_RejectsDuplicateSpeakConfig(ts *testing.T) {
	seq := `
@speak gentle 0 0 0 0 0 0 0
@speak gentle 10 0 0 0 0 0 0

alpha
  speak config gentle "Relax." amplitude 50

00:00:00 alpha
00:00:01 alpha
`
	_, err := loadTextSequenceFile(ts, writeSeqFile(ts, seq))
	if err == nil || !strings.Contains(err.Error(), "duplicate speak config definition: gentle") {
		ts.Fatalf("expected duplicate speak config error, got %v", err)
	}
}

func TestLoadTextSequence_SpeakConfigFromExtends(ts *testing.T) {
	path := writeExtendsFile(ts, "configs/base.spsc", "@speak gentle 30 45 20 0 25 0.8 1\n\nbase\n  speak config gentle \"Base.\" amplitude 50\n")
	main := "@extends " + strings.TrimSuffix(filepath.Base(path), ".spsc") + "\n\n" +
		"alpha\n  speak config gentle \"Main.\" amplitude 50\n\n00:00:00 alpha\n00:00:01 base\n"
	sequence, err := loadTextSequenceFile(ts, writeRelFile(ts, filepath.Dir(path), "main.spsq", main))
	if err != nil {
		ts.Fatalf("load sequence: %v", err)
	}
	for _, period := range sequence.Periods {
		if got := period.TrackStart[0].Speech.Config; got.Name != "gentle" || got.Warmth != 30 || !got.Normalize {
			ts.Fatalf("config = %+v, want gentle", got)
		}
	}

	duplicate := "@extends " + strings.TrimSuffix(filepath.Base(path), ".spsc") + "\n@speak gentle 0 0 0 0 0 0 0\n\n" +
		"alpha\n  speak \"Main.\" amplitude 50\n\n00:00:00 alpha\n00:00:01 alpha\n"
	_, err = loadTextSequenceFile(ts, writeRelFile(ts, filepath.Dir(path), "dup.spsq", duplicate))
	if err == nil || !strings.Contains(err.Error(), "duplicate speak config definition: gentle") {
		ts.Fatalf("expected duplicate speak config error, got %v", err)
	}
}
