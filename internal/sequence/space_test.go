// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package sequence

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/synapseq-foundation/synapseq/v4/internal/diag"
	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

func TestLoadTextSequence_SpaceAcrossTrackTypes(ts *testing.T) {
	seq := `
@space drift -100 0 0 0 100 50 100 0 0 0 -100 -30
@ambiance rain https://example.com/rain.wav
@music calm https://example.com/calm.mp3

alpha
  tone 300 binaural 10 effect modulation 10 intensity 40 space orbit speed 3.5 amplitude 25
  noise pink smooth 20 space drift speed 40 amplitude 4.5
  ambiance rain space zen speed 10 amplitude 30
  music calm effect doppler 0.2 intensity 10 space eight speed 0 amplitude 20

00:00:00 alpha
00:00:01 alpha
`
	path := writeSeqFile(ts, seq)
	sequence, err := loadTextSequenceFile(ts, path)
	if err != nil {
		ts.Fatalf("load sequence: %v", err)
	}

	if len(sequence.Spaces) != 1 || sequence.Spaces[0].Name != "drift" || len(sequence.Spaces[0].Points) != 4 {
		ts.Fatalf("unexpected spaces: %+v", sequence.Spaces)
	}
	expected := []t.Space{
		{Name: t.SpaceOrbit, Speed: 3.5},
		{Name: "drift", Speed: 40},
		{Name: t.SpaceZen, Speed: 10},
		{Name: t.SpaceEight, Speed: 0},
	}
	for index, want := range expected {
		if got := sequence.Periods[0].TrackStart[index].Space; got != want {
			ts.Fatalf("track %d: expected %+v, got %+v", index, want, got)
		}
	}
}

func TestLoadTextSequence_RejectsUnknownSpace(ts *testing.T) {
	seq := `
alpha
  noise pink space orbt speed 10 amplitude 10

00:00:00 alpha
00:00:01 alpha
`
	path := writeSeqFile(ts, seq)
	_, err := loadTextSequenceFile(ts, path)
	if err == nil || !strings.Contains(err.Error(), `unknown space "orbt"`) {
		ts.Fatalf("expected unknown space error, got %v", err)
	}
	diagnostic, ok := diag.As(err)
	if !ok || diagnostic.Span.Column != 20 || diagnostic.Span.EndColumn != 24 {
		ts.Fatalf("expected orbt span 20..24, got %#v", diagnostic)
	}
	if diagnostic.Suggestion != `did you mean "orbit"?` {
		ts.Fatalf("expected orbit suggestion, got %q", diagnostic.Suggestion)
	}
}

func TestLoadTextSequence_RejectsDuplicateSpace(ts *testing.T) {
	seq := `
@space drift 0 0 0 100 0 0
@space drift 0 0 0 -100 0 0

alpha
  noise pink amplitude 10

00:00:00 alpha
00:00:01 alpha
`
	path := writeSeqFile(ts, seq)
	_, err := loadTextSequenceFile(ts, path)
	if err == nil || !strings.Contains(err.Error(), "duplicate space definition: drift") {
		ts.Fatalf("expected duplicate space error, got %v", err)
	}
}

func TestLoadTextSequenceUsesExtendedCustomSpace(ts *testing.T) {
	extendsPath := writeExtendsFile(ts, "custom.spsc", `
@space drift 0 -100 0 0 100 0

base
  noise pink space drift speed 20 amplitude 10
`)
	sequencePath := filepath.Join(filepath.Dir(extendsPath), "sequence.spsq")
	content := "@extends custom\n\n00:00:00 base\n00:00:01 base\n"
	if err := os.WriteFile(sequencePath, []byte(content), 0o600); err != nil {
		ts.Fatalf("write sequence: %v", err)
	}

	sequence, err := loadTextSequenceFile(ts, sequencePath)
	if err != nil {
		ts.Fatalf("load sequence: %v", err)
	}
	if len(sequence.Spaces) != 1 || sequence.Spaces[0].Name != "drift" {
		ts.Fatalf("unexpected merged spaces: %+v", sequence.Spaces)
	}
	if got := sequence.Periods[0].TrackStart[0].Space; got != (t.Space{Name: "drift", Speed: 20}) {
		ts.Fatalf("expected extended custom space reference, got %+v", got)
	}
}

func TestLoadTextSequenceRejectsSpaceCollisionWithExtends(ts *testing.T) {
	extendsPath := writeExtendsFile(ts, "custom.spsc", `
@space drift 0 -100 0 0 100 0

base
  noise pink amplitude 10
`)
	sequencePath := filepath.Join(filepath.Dir(extendsPath), "sequence.spsq")
	content := "@extends custom\n@space drift -100 0 0 100 0 0\n\n00:00:00 base\n00:00:01 base\n"
	if err := os.WriteFile(sequencePath, []byte(content), 0o600); err != nil {
		ts.Fatalf("write sequence: %v", err)
	}

	_, err := loadTextSequenceFile(ts, sequencePath)
	if err == nil || !strings.Contains(err.Error(), "duplicate space definition: drift") {
		ts.Fatalf("expected extended space collision, got %v", err)
	}
}

func TestLoadTextSequence_SilenceInheritsSpace(ts *testing.T) {
	seq := `
alpha
  noise pink space orbit speed 10 amplitude 10

00:00:00 silence
00:00:05 alpha
00:00:10 silence
`
	path := writeSeqFile(ts, seq)
	sequence, err := loadTextSequenceFile(ts, path)
	if err != nil {
		ts.Fatalf("load sequence: %v", err)
	}
	want := t.Space{Name: t.SpaceOrbit, Speed: 10}
	if got := sequence.Periods[0].TrackStart[0].Space; got != want {
		ts.Fatalf("expected leading silence to inherit %+v, got %+v", want, got)
	}
	if got := sequence.Periods[1].TrackEnd[0].Space; got != want {
		ts.Fatalf("expected fade-out to keep %+v, got %+v", want, got)
	}
}
