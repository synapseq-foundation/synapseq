// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package ai

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Recognize a single explicit whole-number duration. Multiple quantities
// may describe stages, ranges or alternatives and are left to the model.
var durationPhrase = regexp.MustCompile(`(?i)\b(\d+)[ -]+(minutes?|seconds?)\b`)

var durationRangePrefix = regexp.MustCompile(`(?i)\b\d+\s*(?:to|or|[–—])\s*$`)

// RequestedDuration recognizes an unambiguous duration in common English prompts.
func RequestedDuration(prompt string) time.Duration {
	matches := durationPhrase.FindAllStringSubmatchIndex(prompt, -1)
	if len(matches) != 1 {
		return 0
	}
	match := matches[0]
	if durationRangePrefix.MatchString(prompt[:match[0]]) {
		return 0
	}
	if match[0] > 0 && strings.ContainsRune(".,/-", rune(prompt[match[0]-1])) {
		return 0
	}
	amount, err := strconv.Atoi(prompt[match[2]:match[3]])
	if err != nil || amount <= 0 || amount > 359999 {
		return 0
	}
	unit := time.Second
	if strings.HasPrefix(strings.ToLower(prompt[match[4]:match[5]]), "minute") {
		unit = time.Minute
	}
	if time.Duration(amount)*unit >= 100*time.Hour {
		return 0
	}
	return time.Duration(amount) * unit
}
