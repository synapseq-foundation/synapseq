// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package spsq_test

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	synapseq "github.com/synapseq-foundation/synapseq/v4/core"
	"github.com/synapseq-foundation/synapseq/v4/spsq"
)

func ExampleNew() {
	ctx := synapseq.NewAppContext()
	builder, err := spsq.New(ctx)
	if err != nil {
		panic(err)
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
		panic(err)
	}
	_ = loaded

	fmt.Println("SPSQ content built and loaded successfully")
	// Output:
	// SPSQ content built and loaded successfully
}

func ExampleBuilder_Load_verbose() {
	ctx := synapseq.NewAppContext().WithVerbose(io.Discard, false)
	builder, err := spsq.New(ctx)
	if err != nil {
		panic(err)
	}
	alpha := builder.NewPreset("alpha")
	alpha.Pink(0).Amplitude(30)

	loaded, err := builder.
		SilenceAt(0).
		PresetAt(15*time.Second, alpha).
		SilenceAt(time.Minute).
		Load()
	if err != nil {
		panic(err)
	}
	_ = loaded

	fmt.Println("SPSQ content built with verbose context")
	// Output:
	// SPSQ content built with verbose context
}

func ExamplePreset_RightLeft() {
	builder, err := spsq.New(synapseq.NewAppContext())
	if err != nil {
		panic(err)
	}
	focus := builder.NewPreset("focus")
	focus.Tone(220).Binaural(10).RightLeft().Amplitude(10)
	loaded, err := builder.PresetAt(0, focus).PresetAt(time.Minute, focus).Load()
	if err != nil {
		panic(err)
	}
	for _, line := range strings.Split(string(loaded.RawContent()), "\n") {
		if strings.Contains(line, "binaural") {
			fmt.Println(strings.TrimSpace(line))
		}
	}
	// Output:
	// waveform sine tone 220.00 binaural right-left 10.00 amplitude left 10.00 right 10.00
}

func ExamplePreset_Short() {
	builder, err := spsq.New(synapseq.NewAppContext())
	if err != nil {
		panic(err)
	}
	focus := builder.NewPreset("focus")
	focus.Tone(220).Isochronic(10).Short().Amplitude(15)
	loaded, err := builder.PresetAt(0, focus).PresetAt(time.Minute, focus).Load()
	if err != nil {
		panic(err)
	}
	for _, line := range strings.Split(string(loaded.RawContent()), "\n") {
		if strings.Contains(line, "isochronic") {
			fmt.Println(strings.TrimSpace(line))
		}
	}
	// Output:
	// waveform sine tone 220.00 isochronic short 10.00 amplitude left 15.00 right 15.00
}

func ExamplePreset_Wide() {
	builder, err := spsq.New(synapseq.NewAppContext())
	if err != nil {
		panic(err)
	}
	focus := builder.NewPreset("focus")
	focus.Tone(220).Isochronic(10).Wide().Amplitude(15)
	loaded, err := builder.PresetAt(0, focus).PresetAt(time.Minute, focus).Load()
	if err != nil {
		panic(err)
	}
	for _, line := range strings.Split(string(loaded.RawContent()), "\n") {
		if strings.Contains(line, "isochronic") {
			fmt.Println(strings.TrimSpace(line))
		}
	}
	// Output:
	// waveform sine tone 220.00 isochronic wide 10.00 amplitude left 15.00 right 15.00
}

func ExamplePreset_Speak() {
	builder, err := spsq.New(synapseq.NewAppContext())
	if err != nil {
		panic(err)
	}
	relax := builder.NewPreset("relax")
	relax.Tone(200).Binaural(8).Amplitude(15)
	// One speak track per phrase; Delay, Repeat and Every schedule it within
	// the period, and every timeline entry restarts the schedule.
	relax.Speak("Close your eyes.").Voice("Samantha").Amplitude(60)
	relax.Speak("Breathe in slowly.").Delay(8).Repeat(2).Every(6).SpeechSpeed(0.9).Amplitude(60)

	loaded, err := builder.PresetAt(0, relax).PresetAt(time.Minute, relax).Load()
	if err != nil {
		panic(err)
	}
	for _, line := range strings.Split(string(loaded.RawContent()), "\n") {
		if strings.Contains(line, "speak") {
			fmt.Println(strings.TrimSpace(line))
		}
	}
	// Output:
	// waveform sine speak "Close your eyes." speed 1.00 voice "Samantha" amplitude left 60.00 right 60.00
	// waveform sine speak "Breathe in slowly." delay 8 repeat 2 every 6 speed 0.90 amplitude left 60.00 right 60.00
}

func ExampleBuilder_Clip() {
	dir, err := os.MkdirTemp("", "spsq-clip")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	// Clip paths are relative, without extension: .mp3 first, then .wav,
	// read up to 10 MB.
	if err := os.MkdirAll(filepath.Join(dir, "sounds"), 0o755); err != nil {
		panic(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "sounds", "bell.wav"), nil, 0o644); err != nil {
		panic(err)
	}
	wd, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	if err := os.Chdir(dir); err != nil {
		panic(err)
	}
	defer os.Chdir(wd)

	builder, err := spsq.New(synapseq.NewAppContext())
	if err != nil {
		panic(err)
	}
	builder.Clip("bell", "sounds/bell")

	focus := builder.NewPreset("focus")
	focus.Tone(220).Binaural(10).Amplitude(10)
	// Wait 1 s after the period starts, play, then play twice more with 10 s
	// of silence after each play. A clip never plays through a transition.
	focus.Clip("bell").Delay(1).Repeat(2).Every(10).Amplitude(30)

	loaded, err := builder.PresetAt(0, focus).PresetAt(time.Minute, focus).Load()
	if err != nil {
		panic(err)
	}
	for _, line := range strings.Split(string(loaded.RawContent()), "\n") {
		if strings.Contains(line, "clip bell delay") {
			fmt.Println(strings.TrimSpace(line))
		}
	}
	// Output:
	// waveform sine clip bell delay 1 repeat 2 every 10 amplitude left 30.00 right 30.00
}
