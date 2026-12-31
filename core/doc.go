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

LoadedContext.Play renders the sequence and plays it in real time through Oto
(github.com/ebitengine/oto/v3). It blocks until playback ends, rendering fails,
or ctx is canceled.

LoadedContext.StartPlayback(ctx) starts the same playback and
returns a *Playback without waiting. Playback.Pause and Playback.Resume pause
and continue without a gap; while paused, rendering and status output stop.
Playback.Paused reports the state, Playback.Wait returns the result, and
canceling ctx stops playback.

Playback.SetVolume(percent) sets the playback volume from 0 (mute) to
MaxPlaybackVolume (100), clamping other values, and Playback.Volume reports it.
Every playback starts at MaxPlaybackVolume. The playback volume multiplies the
sequence's own @volume, which it never changes, so it can only lower what the
listener hears; it takes effect immediately, also while paused.

Playback.Mute(ch) and Playback.Solo(ch) toggle mute and solo for a 1-based
channel number (1..16), ignoring out-of-range values, and Playback.Reset clears
all mutes and solos. Playback.Muted(ch) and Playback.Soloed(ch) report the
current state of a channel. Solo follows standard DAW behavior: while any
channel is soloed, only soloed channels are audible. Silenced channels keep
advancing their phase, effects, and external audio cursors so unmuting or
unsoloing resumes in sync. Changes take effect immediately on the next mixed
buffer.

AppContext.WithPlaybackControls(keys) shows the playback key hints in the
progress bar: Ctrl+C to stop and, when keys is true, space to pause and resume,
+/- to change the volume, m to mute global playback volume, Ctrl+M+<N> to
toggle channel mute, Ctrl+S+<N> to toggle channel solo (N=1..16), and Ctrl+R
to reset all channel mutes and solos, along with the current playback volume
and active M:/S: channel indicators. The caller reads the keys and calls Pause,
Resume, SetVolume, Mute, Solo, and Reset; global mute is up to the caller, for
example setting the volume to 0 and restoring it later.

Native playback is compiled only with the "playable" build
tag (go build -tags=playable); other builds return an error from Play and
StartPlayback, and leave Playback control methods as no-ops (Muted and Soloed
return false). The audio device is opened once per process, so a process can
play at only one sample rate. On Linux and BSD, a PulseAudio-compatible server
(PulseAudio or PipeWire) or libasound.so.2 must be available at runtime; no cgo
is required.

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
