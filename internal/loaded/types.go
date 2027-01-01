// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package loaded

import (
	"io"

	"github.com/synapseq-foundation/synapseq/v4/internal/audio/status"
	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

// Context owns the validated sequence and its render settings.
type Context struct {
	sequence *t.Sequence
	options  StatusOptions
}

// StatusOptions configures progress or verbose output for a loaded sequence.
type StatusOptions struct {
	Output   io.Writer
	Colors   bool
	Progress bool
	Controls status.PlaybackControls
}

func New(sequence *t.Sequence, options StatusOptions) *Context {
	return &Context{sequence: sequence, options: options}
}

// Status returns the render status options without modifying the loaded sequence.
func Status(lc *Context) StatusOptions { return lc.options }

// WithStatus returns a context with the same sequence and different render output.
func WithStatus(lc *Context, options StatusOptions) *Context {
	return New(lc.sequence, options)
}

// Preset holds a preset, including its name and tracks.
type Preset struct {
	Name   string
	Tracks []Track
}

// Track holds a track, including its
// index, type, line, amplitude, carrier, resonance, waveform,
// source name, noise smooth, effect, and spatial movement.
type Track struct {
	Index       int
	Waveform    string
	Type        string
	Carrier     float64
	Resonance   float64
	Amplitude   [2]float64
	SourceName  string
	NoiseSmooth float64
	Effect      Effect
	Space       Space
	Line        string
}

// Effect holds an effect, including its type, value, and intensity.
type Effect struct {
	Type      string
	Value     float64
	Intensity float64
}

// Space holds the optional spatial movement of a track: its path name and speed.
type Space struct {
	Name  string
	Speed float64
}

// TimelineEntry holds a timeline entry for a preset, including its time, preset name, transition, steps, and line.
type TimelineEntry struct {
	Timestamp  string
	PresetName string
	Transition string
	Steps      int
	Line       string
}
