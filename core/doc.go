// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

/*
Package core provides the application context and core functionality
for the SynapSeq text-driven audio sequencer for brainwave entrainment.

# Overview

This package is the public Go API for loading .spsq sequences,
inspecting their metadata, rendering WAV output, streaming raw PCM,
and producing JSON dumps.

# Supported Format

SynapSeq currently supports text input in .spsq format.

# Example Usage

	package main

	import (
	    "context"
	    "log"
	    "os"
	    "time"

	    synapseq "github.com/synapseq-foundation/synapseq/v4/core"
	)

	func main() {
	    // Create application context
	    ctx := synapseq.NewAppContext()

	    // Enable verbose output (optional)
	    ctx = ctx.WithVerbose(os.Stderr, true)

		// Load sequence (required before generating WAV or streaming)
		loaded, err := ctx.LoadFile("input.spsq")
		if err != nil {
			log.Fatal(err)
		}

	    // Generate WAV file
	    if err := loaded.WAV("output.wav"); err != nil {
	        log.Fatal(err)
	    }

	    // Or generate a JSON dump
	    jsonDump, err := loaded.JSON()
	    if err != nil {
	        log.Fatal(err)
	    }
	    _ = jsonDump
	}

# File Paths

Input paths support:
  - Local file paths: "path/to/file.spsq"
  - Standard input: "-" (input only)
  - HTTP/HTTPS URLs: "https://example.com/sequence.spsq"

# Raw Content

Use LoadContent when the .spsq source is already available as a string,
such as content received from a web form, embedded resource, or another
in-memory source:

	content := `
	alpha
	  tone 100 binaural 1 amplitude 1
	00:00:00 alpha
	00:01:00 alpha
	`

	loaded, err := ctx.LoadContent(content)
	if err != nil {
		log.Fatal(err)
	}
	_ = loaded

Output methods:
  - loaded.WAV("output.wav") writes a WAV file
  - loaded.Stream(writer) writes raw PCM to an io.Writer
  - loaded.Play(ctx) plays in real time on the default audio output device
  - loaded.JSON() returns JSON dump bytes

# Native Playback

Use package github.com/synapseq-foundation/synapseq/v4/realtime to play a
LoadedContext through Oto and control playback while it runs.

# AI Generation

Use AppContext.AI to generate and validate an SPSQ sequence. The default
provider uses an OpenAI-compatible chat completion API and requires
SYNAPSEQ_AI_API_KEY. Model and API host default to gpt-4.1-mini and the OpenAI
API; configure a local or alternate provider through AIOptions or the
SYNAPSEQ_AI_MODEL and SYNAPSEQ_AI_BASE_URL environment variables. Provider
defaults to AIProviderDefault. Set it to AIProviderAppleFoundation to use
Apple's local Foundation Models through fmgo in darwin/arm64 builds; it requires
macOS 27 or later, uses the system model by default, and does not require an API
key or host. Other builds return an unsupported-provider error.
Temperature applies only to the default provider. Set AIOptions.Timeout to a
positive time.Duration appropriate for the calling application.

	ctx := synapseq.NewAppContext()
	loaded, err := ctx.AI(context.Background(), "Generate a 10 minute relaxation sequence", &synapseq.AIOptions{
	    Model:   "local-model",
	    BaseURL: "http://localhost:1234",
	    Temperature: 1,
	    Timeout: time.Minute,
	})
	if err != nil {
	    log.Fatal(err)
	}
	content := loaded.RawContent()

AI returns an error when the API request fails, the request cannot be
understood, or the model response is not valid SPSQ. No output file is created
by this API; callers can inspect RawContent or render the returned
LoadedContext as usual. AI accepts a context.Context for cancellation and
automatically asks the model to repair invalid SPSQ responses up to two times.
English prompts that use supported mental-state or profile terms also
receive semantic validation of beat ranges, carriers, and timeline progression.

# Sequence Inspection

Use Duration to retrieve the total duration of the loaded sequence as a
time.Duration:

	duration := loaded.Duration()

# Render Status

The Go API is silent by default. WithProgress(writer, colors) enables a
responsive terminal progress bar, or plain start and completion summaries
for non-terminal writers. WithVerbose(writer, colors) enables detailed
period and track reports instead. The last call selects the mode; a nil
writer disables output. Progress measures generated audio, not subsequent
external encoder finalization.

# Speak tracks

Sequences with speak tracks synthesize speech with the operating system before
rendering: AVSpeechSynthesizer on macOS, SAPI 5 on Windows, and espeak-ng on
Linux (package espeak-ng). On macOS the engine needs the process main
thread, so wrap the program's main function:

	func main() { nativespeech.Main(run) }

nativespeech is github.com/synapseq-foundation/native-speech. Without it,
rendering a speak track on macOS fails with an error.

# Thread Safety

AppContext methods are safe for concurrent use because configuration methods
return new instances rather than mutating the original context.

# More Information

For complete documentation and examples, see:
https://github.com/synapseq-foundation/synapseq
*/
package core
