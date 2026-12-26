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

func TestParseOption_SpaceDefinition(ts *testing.T) {
	ctx := NewTextParser("@space drift -100 0 0 100 50 -50")
	parsed, err := ctx.ParseOption("")
	if err != nil {
		ts.Fatalf("unexpected error: %v", err)
	}

	expected := []t.SpaceDefinition{{
		Name:   "drift",
		Points: []t.SpacePoint{{X: -1, Y: 0}, {X: 0, Y: 1}, {X: 0.5, Y: -0.5}},
	}}
	if !reflect.DeepEqual(parsed.Spaces, expected) {
		ts.Fatalf("expected %+v, got %+v", expected, parsed.Spaces)
	}
}

func TestParseOption_SpaceDefinitionErrors(ts *testing.T) {
	tooMany := "@space many" + strings.Repeat(" 0 0", t.MaxSpacePoints+1)
	tests := []struct {
		line    string
		errText string
	}{
		{"@space drift 0 0 100", "x y pairs"},
		{"@space drift 0 0 101 0", "between -100 and 100"},
		{"@space drift 0 -100.5 100 0", "between -100 and 100"},
		{"@space HALO 0 0 100 0", "reserved for a built-in space"},
		{"@space drift 0 0", "at least 2 points"},
		{tooMany, "more than 256 points"},
		{"@space", "space name"},
		{"@space bad:name 0 0 100 0", ""},
		{"@space drift 0 0 abc 0", ""},
	}

	for _, test := range tests {
		ctx := NewTextParser(test.line)
		_, err := ctx.ParseOption("")
		if err == nil {
			ts.Errorf("expected error for %q", test.line)
			continue
		}
		if !strings.Contains(err.Error(), test.errText) {
			ts.Errorf("for %q expected error containing %q, got %v", test.line, test.errText, err)
		}
	}
}

func TestParseTrack_Space(ts *testing.T) {
	tests := []struct {
		line     string
		trackTyp t.TrackType
	}{
		{"tone 300 space halo speed 3.5 amplitude 25", t.TrackPureTone},
		{"tone 300 binaural 10 space halo speed 3.5 amplitude 25", t.TrackBinauralBeat},
		{"tone 300 binaural 10 effect modulation 10 intensity 40 space halo speed 3.5 amplitude 25", t.TrackBinauralBeat},
		{"waveform triangle tone 200 isochronic wide 8 space halo speed 3.5 amplitude 10", t.TrackIsochronicBeat},
		{"noise pink space halo speed 3.5 amplitude 4.5", t.TrackPinkNoise},
		{"noise pink smooth 20 space halo speed 3.5 amplitude 4.5", t.TrackPinkNoise},
		{"noise brown effect pan 1 intensity 50 space halo speed 3.5 amplitude 4.5", t.TrackBrownNoise},
		{"ambiance rain space halo speed 3.5 amplitude 30", t.TrackAmbiance},
		{"music calm effect doppler 0.2 intensity 10 space halo speed 3.5 amplitude left 30 right 20", t.TrackMusic},
	}

	for _, test := range tests {
		ctx := NewTextParser(test.line)
		decl, err := ctx.ParseTrackDeclaration()
		if err != nil {
			ts.Errorf("for %q unexpected error: %v", test.line, err)
			continue
		}
		if decl.Type != test.trackTyp {
			ts.Errorf("for %q expected type %v, got %v", test.line, test.trackTyp, decl.Type)
		}
		if decl.Space != (t.Space{Name: t.SpaceHalo, Speed: 3.5}) {
			ts.Errorf("for %q expected halo at speed 3.5, got %+v", test.line, decl.Space)
		}
		if !decl.SpaceSpan.HasLocation() {
			ts.Errorf("for %q expected a space name span", test.line)
		}
	}
}

func TestParseTrack_SpaceErrors(ts *testing.T) {
	tests := []struct {
		line    string
		errText string
	}{
		{"noise pink space halo amplitude 5", "speed"},
		{"noise pink space halo speed 101 amplitude 5", "between 0 and 100"},
		{"noise pink space halo speed -1 amplitude 5", "between 0 and 100"},
		{"noise pink space halo speed 5", "amplitude"},
		{"noise pink space halo speed 5 space halo speed 5 amplitude 5", "amplitude"},
		{"noise pink amplitude 5 space halo speed 5", "unexpected token"},
		{"tone 200 space halo speed 1 effect pan 1 intensity 5 amplitude 5", "amplitude"},
		{"noise pink space", "space name"},
	}

	for _, test := range tests {
		ctx := NewTextParser(test.line)
		_, err := ctx.ParseTrackDeclaration()
		if err == nil {
			ts.Errorf("expected error for %q", test.line)
			continue
		}
		if !strings.Contains(err.Error(), test.errText) {
			ts.Errorf("for %q expected error containing %q, got %v", test.line, test.errText, err)
		}
	}
}
