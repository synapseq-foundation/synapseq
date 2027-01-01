// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

//go:build darwin && arm64

package ai

import (
	_ "embed"
	"fmt"
	"strings"
	"time"
)

//go:embed prompts/apple-foundation.txt
var appleFoundationSystemPromptText string

var appleFoundationSystemPrompt = strings.TrimSuffix(appleFoundationSystemPromptText, "\n")

//go:embed prompts/apple-meditation.txt
var appleMeditationProfilePromptText string

//go:embed prompts/apple-relaxation.txt
var appleRelaxationProfilePromptText string

//go:embed prompts/apple-sleep.txt
var appleSleepProfilePromptText string

//go:embed prompts/apple-focus.txt
var appleFocusProfilePromptText string

//go:embed prompts/apple-alert.txt
var appleAlertProfilePromptText string

var appleFoundationProfilePrompts = map[string]string{
	"meditation": strings.TrimSuffix(appleMeditationProfilePromptText, "\n"),
	"relaxation": strings.TrimSuffix(appleRelaxationProfilePromptText, "\n"),
	"sleep":      strings.TrimSuffix(appleSleepProfilePromptText, "\n"),
	"focus":      strings.TrimSuffix(appleFocusProfilePromptText, "\n"),
	"alert":      strings.TrimSuffix(appleAlertProfilePromptText, "\n"),
}

func appleFoundationSystemPromptForRequest(request string) string {
	duration := RequestedDuration(request)
	instructions := appleFoundationSystemPrompt
	if duration > 0 {
		instructions += "\nRequired final timestamp: " + formatTimelineTime(duration) + " silence."
	}
	profile := appleFoundationProfile(request)
	if profile == "" {
		return instructions
	}
	if duration == 0 {
		duration = 10 * time.Minute
		if profile == "sleep" {
			duration = 25 * time.Minute
		}
	}
	if duration < 4*time.Second {
		// Keep the sound-design guidance without inserting unusable timestamps.
		rules, _, _ := strings.Cut(appleFoundationProfilePrompts[profile], "Follow this SPSQ layout:")
		return instructions + "\n\n" + rules
	}
	fade := min(20*time.Second, duration/4/time.Second*time.Second)
	middle := duration / 2 / time.Second * time.Second
	example := strings.NewReplacer(
		"{{fade-in}}", formatTimelineTime(fade),
		"{{middle}}", formatTimelineTime(middle),
		"{{fade-out}}", formatTimelineTime(duration-fade),
		"{{end}}", formatTimelineTime(duration),
	).Replace(appleFoundationProfilePrompts[profile])
	return instructions + "\n\n" + example
}

func formatTimelineTime(duration time.Duration) string {
	seconds := int(duration / time.Second)
	return fmt.Sprintf("%02d:%02d:%02d", seconds/3600, seconds/60%60, seconds%60)
}

func appleFoundationProfile(request string) string {
	words := map[string]bool{}
	for _, word := range strings.FieldsFunc(strings.ToLower(request), func(r rune) bool {
		return r < 'a' || r > 'z'
	}) {
		words[word] = true
	}

	for _, profile := range []string{"sleep", "meditation", "focus", "relaxation", "alert"} {
		if words[profile] {
			return profile
		}
	}
	if words["alertness"] {
		return "alert"
	}

	return ""
}
