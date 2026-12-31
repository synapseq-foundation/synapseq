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
)

// hint returns the footer text for the controls in the current playback state,
// or "" for none. Space shows the action it performs: Pause while playing, Play
// while paused.
func (c PlaybackControls) hint(paused bool) string {
	switch c {
	case StopControl:
		return "Ctrl+C Stop"
	case KeyboardControls:
		action := "Pause"
		if paused {
			action = "Play"
		}
		return "Ctrl+C Stop · Space " + action + " · −/+ Volume · M Mute"
	default:
		return ""
	}
}

// hintForWidth picks the richest footer hint that fits inside maxColumns.
func (c PlaybackControls) hintForWidth(paused bool, maxColumns int) string {
	if c == KeyboardControls {
		action := "Pause"
		if paused {
			action = "Play"
		}
		full := "Ctrl+C Stop · Space " + action + " · −/+ Vol · M Mute · ^M/^S <N> · ^R Reset"
		if utf8.RuneCountInString(full) <= maxColumns {
			return full
		}
	}
	return c.hint(paused)
}
