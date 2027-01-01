// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import "golang.org/x/sys/windows"

// enableKeyInput delivers key presses immediately without echo and returns a
// function that restores the console mode.
func enableKeyInput(fd int) (func() error, error) {
	handle := windows.Handle(fd)
	var saved uint32
	if err := windows.GetConsoleMode(handle, &saved); err != nil {
		return nil, err
	}
	// ENABLE_PROCESSED_INPUT stays on, so Ctrl+C still raises os.Interrupt.
	if err := windows.SetConsoleMode(handle, saved&^(windows.ENABLE_LINE_INPUT|windows.ENABLE_ECHO_INPUT)); err != nil {
		return nil, err
	}
	return func() error { return windows.SetConsoleMode(handle, saved) }, nil
}

func enableEditorTerminal(inputFD, outputFD int) (func(), error) {
	input, output := windows.Handle(inputFD), windows.Handle(outputFD)
	var inputMode, outputMode uint32
	if err := windows.GetConsoleMode(input, &inputMode); err != nil {
		return nil, err
	}
	if err := windows.GetConsoleMode(output, &outputMode); err != nil {
		return nil, err
	}
	if err := windows.SetConsoleMode(output, outputMode|windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING); err != nil {
		return nil, err
	}
	if err := windows.SetConsoleMode(input, inputMode|windows.ENABLE_VIRTUAL_TERMINAL_INPUT); err != nil {
		_ = windows.SetConsoleMode(output, outputMode)
		return nil, err
	}
	return func() {
		_ = windows.SetConsoleMode(input, inputMode)
		_ = windows.SetConsoleMode(output, outputMode)
	}, nil
}
