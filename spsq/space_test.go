// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package spsq

import (
	"strings"
	"testing"
	"time"

	synapseq "github.com/synapseq-foundation/synapseq/v4/core"
)

func TestBuilderBuiltinSpaces(t *testing.T) {
	builder, err := New(synapseq.NewAppContext())
	if err != nil {
		t.Fatalf("New error: %v", err)
	}

	focus := builder.NewPreset("focus")
	focus.Tone(300).Binaural(10).Modulation(10).Intensity(40).Orbit().Speed(3.5).Amplitude(25)
	focus.Pink(20).Eight().Speed(40).Amplitude(4.5)
	focus.Tone(200).Isochronic(8).Spiral().Speed(10).Amplitude(10)
	focus.Brown(0).Zen().Speed(60).Amplitude(5)

	loaded, err := builder.PresetAt(0, focus).PresetAt(time.Second, focus).Load()
	if err != nil {
		t.Fatalf("Load error: %v", err)
	}

	content := string(loaded.RawContent())
	for _, want := range []string{
		"effect modulation 10.00 intensity 40.00 space orbit speed 3.50 amplitude left 25.00 right 25.00",
		"noise pink smooth 20.00 space eight speed 40.00 amplitude",
		"isochronic standard 8.00 space spiral speed 10.00 amplitude",
		"noise brown smooth 0.00 space zen speed 60.00 amplitude",
	} {
		if !strings.Contains(content, want) {
			t.Fatalf("missing %q in generated content:\n%s", want, content)
		}
	}

	tracks := loaded.Presets()[0].Tracks
	if got := tracks[0].Space; got.Name != "orbit" || got.Speed != 3.5 {
		t.Fatalf("expected public orbit space at speed 3.5, got %+v", got)
	}
}

func TestBuilderCustomSpace(t *testing.T) {
	builder, err := New(synapseq.NewAppContext())
	if err != nil {
		t.Fatalf("New error: %v", err)
	}
	builder.Space("drift", -100, 0, 0, 0, 100, 40, 100, 0, 0, 0, -100, -40)

	focus := builder.NewPreset("focus")
	focus.Pink(20).Space("drift").Speed(25.5).Amplitude(10)

	loaded, err := builder.PresetAt(0, focus).PresetAt(time.Second, focus).Load()
	if err != nil {
		t.Fatalf("Load error: %v", err)
	}

	content := string(loaded.RawContent())
	if !strings.Contains(content, "@space drift -100 0 0 0 100 40 100 0 0 0 -100 -40") {
		t.Fatalf("missing custom space declaration:\n%s", content)
	}
	if !strings.Contains(content, "space drift speed 25.50 amplitude") {
		t.Fatalf("missing custom space reference:\n%s", content)
	}
}

func TestBuilderSpaceValidationErrors(t *testing.T) {
	tests := []struct {
		name        string
		define      func(*Builder)
		space       string
		speed       float64
		wantErrText string
	}{
		{name: "unknown", space: "missing", speed: 10, wantErrText: `unknown space "missing"`},
		{name: "built-in name", define: func(b *Builder) { b.Space("Orbit", 0, 0, 0, 100, 0, 0) }, space: "orbit", speed: 10, wantErrText: "reserved for a built-in space"},
		{name: "odd points", define: func(b *Builder) { b.Space("drift", 0, 0, 0, 100) }, space: "drift", speed: 10, wantErrText: "x y z triples"},
		{name: "speed out of range", space: "orbit", speed: 101, wantErrText: "between 0 and 100"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			builder, err := New(synapseq.NewAppContext())
			if err != nil {
				t.Fatalf("New error: %v", err)
			}
			if test.define != nil {
				test.define(builder)
			}
			focus := builder.NewPreset("focus")
			focus.Pink(0).Space(test.space).Speed(test.speed).Amplitude(10)

			_, err = builder.PresetAt(0, focus).PresetAt(time.Second, focus).Load()
			if err == nil || !strings.Contains(err.Error(), test.wantErrText) {
				t.Fatalf("expected error containing %q, got %v", test.wantErrText, err)
			}
		})
	}
}

func TestBuilderSpaceWithoutTrackIsNoop(t *testing.T) {
	builder, err := New(synapseq.NewAppContext())
	if err != nil {
		t.Fatalf("New error: %v", err)
	}
	focus := builder.NewPreset("focus")
	if got := focus.Orbit().Speed(10); got != focus {
		t.Fatal("expected Halo and Speed to return the same preset")
	}
}
