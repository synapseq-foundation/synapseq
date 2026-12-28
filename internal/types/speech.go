// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package types

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	MinSpeechSpeed = 0.5
	MaxSpeechSpeed = 2.0

	// MaxSpeechChars limits the spoken characters of one speak track.
	MaxSpeechChars = 1000
	// MaxSequenceSpeechChars limits the distinct spoken characters of a sequence.
	MaxSequenceSpeechChars = 10000
	DefaultSpeechSpeed     = 1.0

	speechShortTextRunes = 24
)

// legacySpeechPause matches the removed inline pause markers such as {2s} or {500ms}.
var legacySpeechPause = regexp.MustCompile(`\{\s*[0-9]*\.?[0-9]+\s*m?s\s*\}`)

// Speech describes the utterance of a speak track. Text is the plain text to
// speak; timing comes from the track's Schedule.
type Speech struct {
	Text  string
	Voice string  // ID or name; empty = system default
	Speed float64 // multiplier; 0 = default
	// Config is the resolved post-processing; Config.Name is the referenced
	// @speak or built-in name, empty for none.
	Config SpeechConfig
}

// EffectiveSpeed returns Speed, or DefaultSpeechSpeed when it is unset.
func (s Speech) EffectiveSpeed() float64 {
	if s.Speed == 0 {
		return DefaultSpeechSpeed
	}
	return s.Speed
}

// Validate checks the speech configuration.
func (s Speech) Validate() error {
	if legacySpeechPause.MatchString(s.Text) {
		return fmt.Errorf("speak pauses such as {2s} were removed; split the text into speak tracks with delay")
	}
	if strings.TrimSpace(s.Text) == "" {
		return fmt.Errorf("speak text cannot be empty")
	}
	if chars := utf8.RuneCountInString(s.Text); chars > MaxSpeechChars {
		return fmt.Errorf("speak text has %d characters; the limit is %d", chars, MaxSpeechChars)
	}
	if speed := s.EffectiveSpeed(); speed < MinSpeechSpeed || speed > MaxSpeechSpeed {
		return fmt.Errorf("speak speed must be between %.1f and %.1f. Received: %.2f", MinSpeechSpeed, MaxSpeechSpeed, speed)
	}
	return s.Config.Validate()
}

// SpeechBudget enforces MaxSequenceSpeechChars over the distinct utterances of
// a sequence, counted once per text, voice, speed and config like synthesis.
type SpeechBudget struct {
	seen  map[string]struct{}
	chars int
}

// Add counts s when the same utterance was not seen before.
func (b *SpeechBudget) Add(s Speech) error {
	if b.seen == nil {
		b.seen = make(map[string]struct{})
	}
	key := s.Key()
	if _, ok := b.seen[key]; ok {
		return nil
	}
	b.seen[key] = struct{}{}
	b.chars += utf8.RuneCountInString(s.Text)
	if b.chars > MaxSequenceSpeechChars {
		return fmt.Errorf("speak text in the sequence adds up to %d characters; the limit is %d", b.chars, MaxSequenceSpeechChars)
	}
	return nil
}

// Key identifies the synthesized utterance.
func (s Speech) Key() string {
	return fmt.Sprintf("%s %s %s %s %s", KeywordSpeak, strconv.FormatFloat(s.EffectiveSpeed(), 'f', 2, 64), strconv.Quote(s.Voice), s.Config.Values(), strconv.Quote(s.Text))
}

// ShortText returns the spoken text truncated for status output.
func (s Speech) ShortText() string {
	spoken := strings.TrimSpace(s.Text)
	if utf8.RuneCountInString(spoken) <= speechShortTextRunes {
		return spoken
	}
	runes := []rune(spoken)
	return string(runes[:speechShortTextRunes-1]) + "…"
}

// QuoteSpeechText quotes speak text or a voice name for SPSQ output.
func QuoteSpeechText(s string) string {
	var b strings.Builder
	b.Grow(len(s) + 2)
	b.WriteByte('"')
	for i := 0; i < len(s); i++ {
		switch c := s[i]; c {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		default:
			b.WriteByte(c)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// UnquoteSpeechText reverses QuoteSpeechText: \" becomes a quote and \\ a backslash.
func UnquoteSpeechText(quoted string) (string, error) {
	if len(quoted) < 2 || quoted[0] != '"' || quoted[len(quoted)-1] != '"' {
		return "", fmt.Errorf("unterminated quoted string")
	}
	body := quoted[1 : len(quoted)-1]
	var b strings.Builder
	b.Grow(len(body))
	for i := 0; i < len(body); i++ {
		switch c := body[i]; c {
		case '\\':
			if i+1 >= len(body) {
				return "", fmt.Errorf("unterminated quoted string")
			}
			i++
			switch body[i] {
			case '"', '\\':
				b.WriteByte(body[i])
			default:
				return "", fmt.Errorf(`invalid escape in quoted string (only \" and \\ are allowed)`)
			}
		case '"':
			return "", fmt.Errorf("unescaped quote inside quoted string")
		default:
			b.WriteByte(c)
		}
	}
	return b.String(), nil
}
