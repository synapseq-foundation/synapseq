// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package types

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	MinSpeechSpeed = 0.5
	MaxSpeechSpeed = 2.0

	// MaxSpeechChars limits the spoken characters of one speak track.
	MaxSpeechChars = 1000
	// MaxSequenceSpeechChars limits the distinct spoken characters of a sequence.
	MaxSequenceSpeechChars = 10000
	// MaxSpeechPauseTotal limits the pauses of one speak track.
	MaxSpeechPauseTotal = 5 * time.Minute
	DefaultSpeechSpeed  = 1.0

	MinSpeechPause = 50 * time.Millisecond
	MaxSpeechPause = 60 * time.Second

	speechShortTextRunes = 24
)

// Speech describes the utterance of a speak track.
//
// Text is markup: "{2s}" or "{500ms}" inserts a pause, "\{" is a literal
// brace and "\\" a literal backslash.
type Speech struct {
	Text  string
	Voice string  // ID or name; empty = system default
	Speed float64 // multiplier; 0 = default
}

// SpeechPart is either spoken text or a pause.
type SpeechPart struct {
	Text  string
	Pause time.Duration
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
	parts, err := s.Parts()
	if err != nil {
		return err
	}
	chars, pauses := 0, time.Duration(0)
	for _, part := range parts {
		chars += utf8.RuneCountInString(part.Text)
		pauses += part.Pause
	}
	if chars > MaxSpeechChars {
		return fmt.Errorf("speak text has %d characters; the limit is %d", chars, MaxSpeechChars)
	}
	if pauses > MaxSpeechPauseTotal {
		return fmt.Errorf("speak pauses add up to %s; the limit is %s", pauses, MaxSpeechPauseTotal)
	}
	if speed := s.EffectiveSpeed(); speed < MinSpeechSpeed || speed > MaxSpeechSpeed {
		return fmt.Errorf("speak speed must be between %.1f and %.1f. Received: %.2f", MinSpeechSpeed, MaxSpeechSpeed, speed)
	}
	return nil
}

// SpeechBudget enforces MaxSequenceSpeechChars over the distinct phrases of a
// sequence, counted once per text, voice and speed like synthesis.
type SpeechBudget struct {
	seen  map[string]struct{}
	chars int
}

// Add counts the phrases of s that were not seen before.
func (b *SpeechBudget) Add(s Speech) error {
	parts, err := s.Parts()
	if err != nil {
		return err
	}
	if b.seen == nil {
		b.seen = make(map[string]struct{})
	}
	for _, part := range parts {
		if part.Text == "" {
			continue
		}
		key := Speech{Text: part.Text, Voice: s.Voice, Speed: s.Speed}.Key()
		if _, ok := b.seen[key]; ok {
			continue
		}
		b.seen[key] = struct{}{}
		b.chars += utf8.RuneCountInString(part.Text)
	}
	if b.chars > MaxSequenceSpeechChars {
		return fmt.Errorf("speak text in the sequence adds up to %d characters; the limit is %d", b.chars, MaxSequenceSpeechChars)
	}
	return nil
}

// Parts splits Text into spoken text and pauses. Blank text is dropped and
// adjacent pauses are merged; at least one text part is required.
func (s Speech) Parts() ([]SpeechPart, error) {
	var (
		parts   []SpeechPart
		text    strings.Builder
		hasText bool
	)
	flushText := func() {
		if value := strings.TrimSpace(text.String()); value != "" {
			parts = append(parts, SpeechPart{Text: value})
			hasText = true
		}
		text.Reset()
	}
	addPause := func(d time.Duration) {
		if n := len(parts); n > 0 && parts[n-1].Pause > 0 {
			parts[n-1].Pause += d
			return
		}
		parts = append(parts, SpeechPart{Pause: d})
	}

	for i := 0; i < len(s.Text); i++ {
		switch c := s.Text[i]; c {
		case '\\':
			if i+1 >= len(s.Text) || (s.Text[i+1] != '\\' && s.Text[i+1] != '{') {
				return nil, fmt.Errorf(`invalid escape in speak text (only \", \\ and \{ are allowed)`)
			}
			i++
			text.WriteByte(s.Text[i])
		case '{':
			end := strings.IndexByte(s.Text[i:], '}')
			if end < 0 {
				return nil, fmt.Errorf(`unclosed pause in speak text: use {2s} or {500ms}, or \{ for a literal brace`)
			}
			pause, err := parseSpeechPause(s.Text[i+1 : i+end])
			if err != nil {
				return nil, err
			}
			flushText()
			addPause(pause)
			i += end
		default:
			text.WriteByte(c)
		}
	}
	flushText()

	if !hasText {
		return nil, fmt.Errorf("speak text cannot be empty")
	}
	return parts, nil
}

func parseSpeechPause(spec string) (time.Duration, error) {
	spec = strings.TrimSpace(spec)
	unit, number := time.Second, strings.TrimSuffix(spec, "s")
	if strings.HasSuffix(spec, "ms") {
		unit, number = time.Millisecond, strings.TrimSuffix(spec, "ms")
	}
	value, err := strconv.ParseFloat(number, 64)
	if err != nil || number == spec || math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, fmt.Errorf(`invalid pause {%s} in speak text: use {2s}, {1.5s} or {500ms}, or \{ for a literal brace`, spec)
	}
	pause := time.Duration(math.Round(value * float64(unit)))
	if pause < MinSpeechPause || pause > MaxSpeechPause {
		return 0, fmt.Errorf("pause {%s} in speak text must be between %v and %v", spec, MinSpeechPause, MaxSpeechPause)
	}
	return pause, nil
}

// Key identifies the synthesized utterance.
func (s Speech) Key() string {
	return fmt.Sprintf("%s %s %s %s", KeywordSpeak, strconv.FormatFloat(s.EffectiveSpeed(), 'f', 2, 64), strconv.Quote(s.Voice), strconv.Quote(s.Text))
}

// ShortText returns the spoken text, without pauses, truncated for status output.
func (s Speech) ShortText() string {
	spoken := s.Text
	if parts, err := s.Parts(); err == nil {
		texts := make([]string, 0, len(parts))
		for _, part := range parts {
			if part.Text != "" {
				texts = append(texts, part.Text)
			}
		}
		spoken = strings.Join(texts, " ")
	}
	if utf8.RuneCountInString(spoken) <= speechShortTextRunes {
		return spoken
	}
	runes := []rune(spoken)
	return string(runes[:speechShortTextRunes-1]) + "…"
}

// QuoteSpeechText quotes speak markup or a voice name for SPSQ output.
func QuoteSpeechText(s string) string {
	var b strings.Builder
	b.Grow(len(s) + 2)
	b.WriteByte('"')
	for i := 0; i < len(s); i++ {
		switch c := s[i]; c {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			// Markup escapes are kept; a lone backslash is written escaped.
			if i+1 < len(s) && (s[i+1] == '\\' || s[i+1] == '{') {
				b.WriteByte(c)
				i++
				b.WriteByte(s[i])
				continue
			}
			b.WriteString(`\\`)
		default:
			b.WriteByte(c)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// UnquoteSpeechText reverses QuoteSpeechText: \" becomes a quote, while the
// markup escapes \\ and \{ are kept for Speech.Parts.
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
			case '"':
				b.WriteByte('"')
			case '\\', '{':
				b.WriteByte('\\')
				b.WriteByte(body[i])
			default:
				return "", fmt.Errorf(`invalid escape in quoted string (only \", \\ and \{ are allowed)`)
			}
		case '"':
			return "", fmt.Errorf("unescaped quote inside quoted string")
		default:
			b.WriteByte(c)
		}
	}
	return b.String(), nil
}
