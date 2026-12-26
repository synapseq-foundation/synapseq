// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

//go:build !darwin && !dragonfly && !freebsd && !netbsd && !openbsd && !linux && !windows

package main

import "errors"

// enableKeyInput is not supported on this platform, so playback keys stay disabled.
func enableKeyInput(fd int) (func() error, error) {
	return nil, errors.New("key input is not supported on this platform")
}
