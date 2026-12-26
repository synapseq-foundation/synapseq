// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

/*
Package external provides integrations with external audio utilities
such as ffplay and ffmpeg to extend SynapSeq output and playback workflows.

# Overview

The package uses SynapSeq's real-time PCM streaming (AppContext.Stream)
and sends it directly to the stdin of ffplay/ffmpeg. This avoids temporary
files, reduces memory usage, and keeps startup fast.

# External Utilities

The following utilities are supported:

  - ffplay – real-time playback of SynapSeq-generated audio; the CLI uses it
    only in builds without the "playable" tag, which otherwise play natively
    through core's LoadedContext.Play
  - ffmpeg – MP3 encoding (CBR 320kbps) from streamed PCM input

Custom paths may be provided when constructing FFplay or FFmpeg.
If no path is given, the package attempts to locate the utility
using the system PATH.

# Example: Real-Time Playback

This example shows how to play a SynapSeq sequence directly through
ffplay using streaming PCM audio.

	package main

	import (
	    "context"
	    "log"

	    synapseq "github.com/synapseq-foundation/synapseq/v4/core"
	    "github.com/synapseq-foundation/synapseq/v4/external"
	)

	func main() {
	    appCtx := synapseq.NewAppContext()

	    loaded, err := appCtx.LoadFile("input.spsq")
	    if err != nil {
	        log.Fatal(err)
	    }

	    player, err := external.NewFFPlay("")
	    if err != nil {
	        log.Fatal(err)
	    }

	    if err := player.Play(context.Background(), loaded); err != nil {
	        log.Fatal(err)
	    }
	}

# Example: MP3 Encoding

This example streams PCM audio to ffmpeg and saves it as an MP3 file
using constant bit rate (CBR) at 320 kbps.

	package main

	import (
	    "context"
	    "log"

	    synapseq "github.com/synapseq-foundation/synapseq/v4/core"
	    "github.com/synapseq-foundation/synapseq/v4/external"
	)

	func main() {
	    appCtx := synapseq.NewAppContext()

	    loaded, err := appCtx.LoadFile("input.spsq")
	    if err != nil {
	        log.Fatal(err)
	    }

	    encoder, err := external.NewFFmpeg("")
	    if err != nil {
	        log.Fatal(err)
	    }

	    if err := encoder.Convert(context.Background(), loaded, "output.mp3"); err != nil {
	        log.Fatal(err)
	    }
	}

# Audio Format Support

The Convert method currently supports:

  - MP3: uses libmp3lame encoder with CBR at 320 kbps, inferred from the output file extension

# Error Handling

If an external tool does not exist or is not executable, constructors
(NewFFPlay, NewFFmpeg) return an error. If the tool exits with a non-zero
status code, the returned error includes stream/process failure details.
Play and Convert require a context. Canceling it stops the external process;
Convert publishes the destination only after successful encoding, preserving
an existing file on cancellation or failure.

Pass a caller-owned context to Play or Convert. When its deadline expires or it
is canceled, the method stops the external process and returns an error that
matches context.DeadlineExceeded or context.Canceled through errors.Is.

# Platform Notes

  - On Linux/macOS, executable permission bits are checked.
  - On Windows, lookups rely on PATH and associated .exe resolution.
  - PCM is streamed through stdin pipes. MP3 conversion uses a temporary output
    file and publishes it only after successful completion.

# More Information

Full documentation and examples are available at:
https://github.com/synapseq-foundation/synapseq
*/
package external
