// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

//go:build darwin || dragonfly || freebsd || netbsd || openbsd || linux

package main

import "golang.org/x/sys/unix"

// enableKeyInput delivers key presses immediately without echo, keeping signals
// (Ctrl+C) and output processing, and returns a function that restores the mode.
func enableKeyInput(fd int) (func() error, error) {
	saved, err := unix.IoctlGetTermios(fd, ioctlReadTermios)
	if err != nil {
		return nil, err
	}
	keys := *saved
	// Clear IXON so Ctrl+S reaches playback instead of pausing terminal output,
	// and clear ICRNL so Ctrl+M / Enter stays 0x0D without newline translation.
	keys.Iflag &^= unix.IXON | unix.ICRNL
	keys.Lflag &^= unix.ICANON | unix.ECHO
	keys.Cc[unix.VMIN] = 1
	keys.Cc[unix.VTIME] = 0
	if err := unix.IoctlSetTermios(fd, ioctlWriteTermios, &keys); err != nil {
		return nil, err
	}
	return func() error { return unix.IoctlSetTermios(fd, ioctlWriteTermios, saved) }, nil
}
