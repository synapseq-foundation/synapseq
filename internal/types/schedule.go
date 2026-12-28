// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package types

import (
	"fmt"
	"strconv"
)

const (
	// MaxScheduleDelay is the longest delay, in seconds, before a scheduled track first plays.
	MaxScheduleDelay = 3600.0
	// MaxScheduleEvery is the longest silence, in seconds, between scheduled plays.
	MaxScheduleEvery = 3600.0
	// MaxScheduleRepeat is the largest number of extra scheduled plays.
	MaxScheduleRepeat = 1000
)

// Schedule describes when a clip or speak track plays within its period.
//
// The track waits Delay seconds after the period starts, plays to its end, and
// then plays Repeat more times with Every seconds of silence before each
// repetition. Playback stops at the period end.
type Schedule struct {
	Delay  float64
	Repeat int
	Every  float64
}

// IsZero reports whether the schedule is the default single immediate play.
func (cs Schedule) IsZero() bool {
	return cs == Schedule{}
}

// Plays returns the total number of plays.
func (cs Schedule) Plays() int {
	return cs.Repeat + 1
}

// Validate checks the schedule ranges.
func (cs Schedule) Validate() error {
	if cs.Delay < 0 || cs.Delay > MaxScheduleDelay {
		return fmt.Errorf("delay must be between 0 and %.0f seconds. Received: %.2f", MaxScheduleDelay, cs.Delay)
	}
	if cs.Repeat < 0 || cs.Repeat > MaxScheduleRepeat {
		return fmt.Errorf("repeat must be between 0 and %d. Received: %d", MaxScheduleRepeat, cs.Repeat)
	}
	if cs.Every < 0 || cs.Every > MaxScheduleEvery {
		return fmt.Errorf("every must be between 0 and %.0f seconds. Received: %.2f", MaxScheduleEvery, cs.Every)
	}
	if cs.Every > 0 && cs.Repeat == 0 {
		return fmt.Errorf("every requires repeat of at least 1")
	}
	return nil
}

// String returns the source-language schedule suffix, omitting default values.
func (cs Schedule) String() string {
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
