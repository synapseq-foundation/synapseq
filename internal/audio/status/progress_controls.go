// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import "unicode/utf8"

// PlaybackControls selects the key hints shown in the progress bar footer.
type PlaybackControls int

const (
	// NoPlaybackControls shows no footer hints (file export).
	NoPlaybackControls PlaybackControls = iota
	// StopControl shows the Ctrl+C stop hint.
	StopControl
	// KeyboardControls shows the Ctrl+C stop, space pause, +/- volume, m mute,
	// and channel mute/solo/reset hints.
	KeyboardControls
	// EditorControls adds the native track editor shortcut.
	EditorControls
)

// hint returns the footer text for the controls in the current playback state,
// or "" for none. Space shows the action it performs: Pause while playing, Play
// while paused.
func (c PlaybackControls) hint(paused bool) string {
	switch c {
	case StopControl:
		return "Ctrl+C Stop"
	case KeyboardControls, EditorControls:
		action := "Pause"
		if paused {
			action = "Play"
		}
		hint := "Ctrl+C Stop · Space " + action + " · −/+ Volume · M Mute"
		if c == EditorControls {
			hint += " · E Edit"
		}
		return hint
	default:
		return ""
	}
}

// hintForWidth picks the richest footer hint that fits inside maxColumns.
func (c PlaybackControls) hintForWidth(paused bool, maxColumns int) string {
	if c == KeyboardControls || c == EditorControls {
		action := "Pause"
		if paused {
			action = "Play"
		}
		full := "Ctrl+C Stop · Space " + action + " · −/+ Vol · M Mute · ^M/^S <N> · ^R Reset"
		if c == EditorControls {
			full += " · E Edit"
		}
		if utf8.RuneCountInString(full) <= maxColumns {
			return full
		}
	}
	if c == EditorControls && utf8.RuneCountInString(c.hint(paused)) > maxColumns {
		return "Ctrl+C Stop · E Edit"
	}
	return c.hint(paused)
}
