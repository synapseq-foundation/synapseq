// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

/*
Package spsq provides a programmatic builder for SynapSeq .spsq sequence text.

# Overview

This package is a Go API for constructing SynapSeq sequences dynamically. It
uses a fluent Builder that records options and timeline entries, plus Preset
builders that record tracks and effects, then renders them as .spsq text.

Load validates the generated text through the core package and returns the
loaded sequence context. The spsq package does not dump, stream, or render audio
itself; those responsibilities remain in core and the internal sequence and
audio packages.

# Example Usage

	package main

	import (
	    "log"
	    "time"

	    synapseq "github.com/synapseq-foundation/synapseq/v4/core"
	    "github.com/synapseq-foundation/synapseq/v4/spsq"
	)

	func main() {
	    ctx := synapseq.NewAppContext()
	    builder, err := spsq.New(ctx)
	    if err != nil {
	        log.Fatal(err)
	    }
	    builder.SampleRate(44100).Volume(100)
	    alpha := builder.NewPreset("alpha")
	    alpha.Pink(0).Amplitude(30)
	    alpha.Tone(300).Binaural(10).Amplitude(15)

	    loaded, err := builder.
	        SilenceAt(0).
	        PresetAt(15*time.Second, alpha).
	        SilenceAt(time.Minute).
	        Load()
	    if err != nil {
	        log.Fatal(err)
	    }

	    if err := loaded.WAV("output.wav"); err != nil {
	        log.Fatal(err)
	    }
	}

# Verbose Output

New receives a core AppContext. Configure that context with WithVerbose when
you want progress output from later operations such as WAV, MP3, or Stream:

	ctx := synapseq.NewAppContext().WithVerbose(os.Stderr, true)
	builder, err := spsq.New(ctx)
	if err != nil {
	    log.Fatal(err)
	}
	alpha := builder.NewPreset("alpha")
	alpha.Pink(0).Amplitude(30)
	loaded, err := builder.
		SilenceAt(0).
		PresetAt(15*time.Second, alpha).
		SilenceAt(time.Minute).
		Load()
	if err != nil {
	    log.Fatal(err)
	}
	if err := loaded.WAV("output.wav"); err != nil {
	    log.Fatal(err)
	}

# Builder Flow

Typical builder usage follows the .spsq document shape:
  - add sequence options such as sample rate, volume, ambiance, music, or clips;
  - create presets and add tracks with track modifiers;
  - add timeline entries that select presets or silence at specific times;
  - call Load to validate and load the generated .spsq content.

Noise tracks are added with White, Pink, or Brown. Each method receives the
noise smoothness percentage and returns the preset so modifiers such as
Amplitude can be chained:

	preset.White(0).Amplitude(20)
	preset.Pink(10).Amplitude(20)
	preset.Brown(15).Amplitude(20)
	preset.Pink(10).Amplitude(20, 12)

Amplitude accepts one percentage for matching channels or explicit left/right
percentages with `.Amplitude(left, right)`.

# Speech and Clips

Speak adds a text-to-speech track, and Clip adds a short audio file declared
with Builder.Clip. Both play inside their period and never through a
transition. Delay, Repeat, and Every schedule the last speak or clip track:
wait Delay seconds after the period starts, play, then play Repeat more times
with Every seconds of silence after each play. Every timeline entry restarts
the schedule. Use one Speak call per phrase:

	builder.Clip("bell", "sounds/bell") // .mp3 first, then .wav; up to 10 MB

	relax := builder.NewPreset("relax")
	relax.Clip("bell").Delay(1).Repeat(2).Every(10).Amplitude(30)
	relax.Speak("Close your eyes.").Voice("Samantha").Amplitude(60)
	relax.Speak("Breathe in slowly.").Delay(8).Repeat(2).Every(6).SpeechSpeed(0.9).Amplitude(60)

SpeakConfig on a preset applies voice post-processing to the last speak track.
Use a built-in config (soft, warm, calm, deep; none is the default) or register
one with Builder.SpeakConfig, whose values follow the @speak option: warmth,
softness, deesser, pitch, compression, fade, and normalize:

	builder.SpeakConfig("gentle", 30, 45, 20, -1, 25, 0.8, true)

	relax.Speak("Let go.").SpeakConfig("calm").Amplitude(60)
	relax.Speak("Rest.").SpeakConfig("gentle").Amplitude(60)

The call order of the schedule and speech modifiers does not matter; the
generated .spsq always uses the accepted order. An Every above zero needs a
Repeat of at least one, which Load reports. All speech is synthesized before
rendering, and a program that renders speech on macOS must run inside
nativespeech.Main, as documented in the core package.

Builder methods return the same Builder so calls can be chained. Methods that
modify the last track or timeline entry are no-ops when there is no matching
target. New requires a non-nil core AppContext. Load returns a core
LoadedContext or parser and validation errors produced by core.

# More Information

For the loading, rendering, streaming, and dump API, see the core package:
https://pkg.go.dev/github.com/synapseq-foundation/synapseq/v4/core

For complete project documentation and examples, see:
https://github.com/synapseq-foundation/synapseq
*/
package spsq
