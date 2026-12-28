// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: Apache-2.0

/*
Package nativespeech converts text to PCM audio in memory using the
operating system's own text-to-speech engine.

# Overview

The package exposes the voices installed on the system and renders text
with them into signed 16-bit PCM samples. It is built without cgo and does
not spawn external processes or write temporary files: every platform
backend is reached directly through its native API.

# Platforms

	Platform           Engine                                  Binding
	macOS              AVFoundation (AVSpeechSynthesizer)       purego + Objective-C runtime
	Windows            SAPI 5 (ISpVoice)                        COM via golang.org/x/sys/windows
	Linux              espeak-ng (libespeak-ng.so.1)            purego dlopen, loaded at run time
	others             none                                     functions return ErrUnsupported

Use [Supported] to check at run time whether a speech engine is available;
on Linux it reports whether libespeak-ng can be loaded (package espeak-ng),
and without it [Voices] and [Synthesize] return [ErrUnsupported]. All
targets cross-compile with CGO_ENABLED=0.

# The main thread on macOS

AVSpeechSynthesizer only delivers audio on the process main thread. Programs
that synthesize speech must therefore hand the main thread to the package by
wrapping their main function with [Main]:

	func main() {
		nativespeech.Main(run)
	}

	func run() {
		// The whole program runs here, in any goroutine.
	}

[Main] runs fn in a goroutine and services synthesis jobs on the main thread
until fn returns. On macOS, [Synthesize] called outside [Main] returns
[ErrMainNotRunning]. On every other platform [Main] simply calls fn, so
portable programs can always use it.

Tests that synthesize speech need the same arrangement through TestMain:

	func TestMain(m *testing.M) {
		code := 0
		nativespeech.Main(func() { code = m.Run() })
		os.Exit(code)
	}

# Voices

[Voices] lists the installed voices with their [Voice.Language],
[Voice.Gender] and [Voice.Quality]. [Request.Voice] is matched against
[Voice.ID] first and then, case-insensitively, against [Voice.Name]; an empty
value selects the system default voice. An unknown voice yields an error
matching [ErrVoiceNotFound], whose concrete type is [*VoiceNotFoundError].

On macOS voice IDs look like "com.apple.voice.compact.en-US.Samantha" and
voices report enhanced or premium quality when installed. On Windows only
SAPI desktop voices are listed, such as "Microsoft Zira Desktop"; they report
their gender and always [QualityDefault].

On Linux espeak-ng voices are named by language, such as "Portuguese
(Brazil)" with ID "roa/pt-BR". An empty [Request.Voice] selects the voice of
the locale in LC_ALL, LC_MESSAGES or LANG, falling back to English. The
voices sound synthetic compared with macOS and Windows.

# Voice controls

A [Request] has these optional controls. Zero values select the defaults, so
Request{Text: "Hello"} speaks with the system voice unchanged.

	Field             Range               Default   Effect
	Speed             0.5 .. 2.0          1.0       multiplier of the voice's speaking rate
	Pitch             0.5 .. 2.0          1.0       multiplier of the voice's pitch
	Volume            (0, 1]              1.0       speaking volume
	LeadingSilence    >= 0                0         silence added before the speech
	TrailingSilence   >= 0                0         silence added after the speech

Out-of-range values return an error matching [ErrInvalidRequest]. Each
backend maps Speed, Pitch and Volume to its own scale, so results are close
but not identical across platforms:

  - macOS cannot speak slower than about 0.56×; slower speeds are clamped.
  - macOS raises pitch as requested but lowers it only slightly: Pitch 0.5
    drops the voice by about two semitones.
  - Windows maps Speed and Pitch to SAPI's -10..10 scales, where the pitch
    range spans about one octave each way.
  - Linux maps Speed to espeak-ng words per minute (175 × Speed) and Pitch to
    its 0..100 base pitch, spanning about one octave each way.

Silence is added by the package itself and is exact on every platform.
[Request.Text] is always spoken literally; markup such as SSML is not
interpreted.

# Post-processing

[Request.PostProcessing] applies optional effects to the generated PCM before
leading and trailing silence is added. Its zero value leaves the audio
unchanged.

	Field               Range       Default   Effect
	Warmth              0 .. 100    0         low-frequency shelf boost
	Softness            0 .. 100    0         high-frequency shelf reduction
	DeEsser             0 .. 100    0         adaptive sibilance reduction
	PitchShiftSemitones -6 .. 6     0         pitch shift while preserving duration
	Compression         0 .. 100    0         dynamic range compression
	Fade                0 .. 5 s    0         equal fade-in and fade-out on speech
	Normalize           false/true false     normalize peak to about -1 dBFS

The percentage controls are independent and zero disables each effect. Fade
applies to the spoken audio; [Request.LeadingSilence] and
[Request.TrailingSilence] are added afterward. Normalization runs last and can
change the overall level set by [Request.Volume]. The PCM sample rate and
channel count are preserved.

Post-processing uses additional CPU and memory and adds time before
[Synthesize] returns. Pitch shifting is the most expensive effect. Leaving
[Request.PostProcessing] at its zero value skips the processing stage.

# Output

[Synthesize] returns a [PCM] value with the engine's native sample rate and
channel count (today 22050 Hz mono on every backend); [PCM.Duration] reports
its length. Callers that need another format resample or remix the samples
themselves. A backend that finishes without audio is reported as
[ErrNoAudio]; silence is never returned as success.

# Concurrency and cancellation

[Synthesize] is safe for concurrent use and stops early when its context is
canceled, returning the context's error. macOS and Windows use one engine
instance per call; espeak-ng has a single global engine, so calls on Linux
run one at a time.
*/
package nativespeech
