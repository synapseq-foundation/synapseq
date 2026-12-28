// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package types

import (
	"fmt"
	"strconv"
)

const (
	// MaxClipDelay is the longest delay, in seconds, before a clip first plays.
	MaxClipDelay = 3600.0
	// MaxClipEvery is the longest silence, in seconds, between clip plays.
	MaxClipEvery = 3600.0
	// MaxClipRepeat is the largest number of extra clip plays.
	MaxClipRepeat = 1000
)

// ClipSchedule describes when a clip plays within its period.
//
// The clip waits Delay seconds after the period starts, plays to its end, and
// then plays Repeat more times with Every seconds of silence before each
// repetition. Playback stops at the period end.
type ClipSchedule struct {
	Delay  float64
	Repeat int
	Every  float64
}

// IsZero reports whether the schedule is the default single immediate play.
func (cs ClipSchedule) IsZero() bool {
	return cs == ClipSchedule{}
}

// Plays returns the total number of plays.
func (cs ClipSchedule) Plays() int {
	return cs.Repeat + 1
}

// Validate checks the schedule ranges.
func (cs ClipSchedule) Validate() error {
	if cs.Delay < 0 || cs.Delay > MaxClipDelay {
		return fmt.Errorf("clip delay must be between 0 and %.0f seconds. Received: %.2f", MaxClipDelay, cs.Delay)
	}
	if cs.Repeat < 0 || cs.Repeat > MaxClipRepeat {
		return fmt.Errorf("clip repeat must be between 0 and %d. Received: %d", MaxClipRepeat, cs.Repeat)
	}
	if cs.Every < 0 || cs.Every > MaxClipEvery {
		return fmt.Errorf("clip every must be between 0 and %.0f seconds. Received: %.2f", MaxClipEvery, cs.Every)
	}
	if cs.Every > 0 && cs.Repeat == 0 {
		return fmt.Errorf("clip every requires repeat of at least 1")
	}
	return nil
}

// String returns the source-language schedule suffix, omitting default values.
func (cs ClipSchedule) String() string {
	out := ""
	if cs.Delay != 0 {
		out += fmt.Sprintf(" %s %s", KeywordDelay, strconv.FormatFloat(cs.Delay, 'f', -1, 64))
	}
	if cs.Repeat != 0 {
		out += fmt.Sprintf(" %s %d", KeywordRepeat, cs.Repeat)
	}
	if cs.Every != 0 {
		out += fmt.Sprintf(" %s %s", KeywordEvery, strconv.FormatFloat(cs.Every, 'f', -1, 64))
	}
	return out
}
