// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package external

import (
	"context"
	"fmt"
	"strconv"

	synapseq "github.com/synapseq-foundation/synapseq/v4/core"
)

// FFplay represents the ffplay external tool
type FFplay struct{ baseUtility }

// NewFFPlay creates a new FFplay instance with given ffplay path
func NewFFPlay(ffplayPath string) (*FFplay, error) {
	if ffplayPath == "" {
		ffplayPath = "ffplay"
	}

	util, err := newUtility(ffplayPath)
	if err != nil {
		return nil, err
	}

	return &FFplay{baseUtility: *util}, nil
}

// NewFFPlayUnsafe creates an FFplay instance without validating the path.
// Useful for documentation examples and testing environments.
func NewFFPlayUnsafe(path string) *FFplay {
	if path == "" {
		path = "ffplay"
	}
	return &FFplay{baseUtility: baseUtility{path: path}}
}

// Play invokes ffplay to play from streaming audio input. The context controls
// the external process and cancels playback when done.
func (fp *FFplay) Play(ctx context.Context, loadedCtx *synapseq.LoadedContext) error {
	if ctx == nil {
		return fmt.Errorf("play context cannot be nil")
	}
	if loadedCtx == nil {
		return fmt.Errorf("loaded context cannot be nil")
	}

	ffplay := fp.commandContext(ctx, buildPlayArgs(loadedCtx.SampleRate())...)

	if err := startPipeCmd(ctx, ffplay, loadedCtx); err != nil {
		return err
	}

	return nil
}

func buildPlayArgs(sampleRate int) []string {
	return []string{
		"-nodisp",
		"-hide_banner",
		"-loglevel", "error",
		"-autoexit",
		"-f", "s16le",
		"-ch_layout", "stereo",
		"-ar", strconv.Itoa(sampleRate),
		"-i", "pipe:0",
	}
}
