// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

//go:build !windows

package main

func enableEditorTerminal(_, _ int) (func(), error) {
	return func() {}, nil
}
