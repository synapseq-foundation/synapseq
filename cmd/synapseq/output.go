// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	synapseq "github.com/synapseq-foundation/synapseq/v4/core"
	"github.com/synapseq-foundation/synapseq/v4/internal/cli"
	"github.com/synapseq-foundation/synapseq/v4/internal/diag"
	"github.com/synapseq-foundation/synapseq/v4/internal/info"
)

// OutputOptions defines options for processing sequence output
type outputOptions struct {
	OutputFile       string
	Quiet            bool
	Dump             bool
	Play             bool
	Mp3              bool
	UnsafeNoMetadata bool
	FFplayPath       string
	FFmpegPath       string
}

// processSequenceOutput processes the output of a loaded sequence
func processSequenceOutput(loadedCtx *synapseq.LoadedContext, opts *outputOptions) error {
	if opts.Dump {
		content, err := loadedCtx.JSON()
		if err != nil {
			return err
		}

		if opts.OutputFile == "-" {
			fmt.Println(string(content))
			return nil
		}

		if err := os.WriteFile(opts.OutputFile, content, 0644); err != nil {
			return fmt.Errorf("failed to write JSON dump: %v", err)
		}

		if !opts.Quiet {
			fmt.Printf("%s %s\n", cli.SuccessText("Dump generated:"), cli.Accent(fmt.Sprintf("%q", opts.OutputFile)))
		}

		return nil
	}

	// --- Handle Stream mode (output = "-")
	if opts.OutputFile == "-" {
		return loadedCtx.Stream(os.Stdout)
	}

	// --- Print comments
	if !opts.Quiet {
		for _, c := range loadedCtx.Comments() {
			fmt.Fprintf(os.Stderr, "%s %s\n", cli.Label(">"), cli.Muted(c))
		}
	}

	// --- Handle Play: native real-time playback, or ffplay in builds without the playable tag
	if opts.Play {
		if !info.NativePlayback {
			return externalPlay(opts.FFplayPath, loadedCtx)
		}

		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
		defer stop()

		if err := loadedCtx.Play(ctx); err != nil {
			if ctx.Err() != nil {
				return diag.Wrap(diag.KindIO, "playback was canceled", ctx.Err())
			}
			return diag.Wrap(diag.KindIO, "native playback failed", err)
		}

		return nil
	}

	// --- Handle MP3 output using external ffmpeg
	if opts.Mp3 {
		return externalMp3(opts.FFmpegPath, loadedCtx, opts.OutputFile)
	}

	// Default: Render to WAV
	return loadedCtx.WAV(opts.OutputFile)
}
