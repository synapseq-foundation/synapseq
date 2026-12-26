// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"os"
	"sync"

	"golang.org/x/term"
)

// playbackKeys reads single key presses from an interactive terminal during playback.
type playbackKeys struct {
	input   *os.File
	restore func() error
	once    sync.Once
}

// newPlaybackKeys enables key input on input, or returns nil when input is not
// an interactive terminal (pipes, redirected files, "synapseq -", unsupported OS).
func newPlaybackKeys(input *os.File) *playbackKeys {
	if !isTerminalInput(input) {
		return nil
	}
	restore, err := enableKeyInput(int(input.Fd()))
	if err != nil {
		return nil
	}
	return &playbackKeys{input: input, restore: restore}
}

// isTerminalInput reports whether input is an interactive terminal that can
// deliver playback keys.
func isTerminalInput(input *os.File) bool {
	return term.IsTerminal(int(input.Fd()))
}

// Run calls togglePause for each space key until reading input fails. The CLI
// exits right after playback, so a Run blocked in Read is not waited for.
func (k *playbackKeys) Run(togglePause func()) {
	buf := make([]byte, 1)
	for {
		n, err := k.input.Read(buf)
		if err != nil {
			return
		}
		if n == 1 && buf[0] == ' ' {
			togglePause()
		}
	}
}

// Close restores the terminal mode.
func (k *playbackKeys) Close() {
	k.once.Do(func() { _ = k.restore() })
}
