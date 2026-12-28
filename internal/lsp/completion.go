// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package lsp

import (
	"slices"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/synapseq-foundation/synapseq/v4/internal/parser"
	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
	"go.lsp.dev/protocol"
)

type symbols struct {
	presets     []string
	ambiance    []string
	music       []string
	clips       []string
	waveforms   []string
	transitions []string
	spaces      []string
	speak       []string
}

func complete(text string, position protocol.Position) protocol.CompletionItemSlice {
	line := lineAt(text, position.Line)
	prefix := linePrefix(line, position.Character)
	values := completionValues(prefix, collectSymbols(text))
	items := make(protocol.CompletionItemSlice, 0, len(values))
	for _, value := range values {
		items = append(items, protocol.CompletionItem{
			Label: value,
			Kind:  protocol.CompletionItemKindKeyword,
		})
	}
	return items
}

func completionValues(prefix string, index symbols) []string {
	fields := completionFields(prefix)
	trimmed := strings.TrimSpace(prefix)
	if strings.HasPrefix(trimmed, t.KeywordOption) && len(fields) <= 1 {
		return []string{
			t.KeywordOption + t.KeywordOptionSampleRate,
			t.KeywordOption + t.KeywordOptionVolume,
			t.KeywordOption + t.KeywordOptionAmbiance,
			t.KeywordOption + t.KeywordOptionMusic,
			t.KeywordOption + t.KeywordOptionClip,
			t.KeywordOption + t.KeywordOptionWaveform,
			t.KeywordOption + t.KeywordOptionTransition,
			t.KeywordOption + t.KeywordOptionSpace,
			t.KeywordOption + t.KeywordOptionSpeak,
			t.KeywordOption + t.KeywordOptionExtends,
		}
	}
	if strings.HasPrefix(prefix, "  ") {
		return trackCompletions(fields, index)
	}
	if len(fields) >= 1 && strings.Contains(fields[0], ":") {
		if len(fields) == 1 || len(fields) == 2 {
			return append([]string{t.KeywordSilence}, index.presets...)
		}
		return append(t.BuiltinTransitionNames(), index.transitions...)
	}
	return []string{}
}

func trackCompletions(fields []string, index symbols) []string {
	if values, ok := amplitudeCompletions(fields); ok {
		return values
	}
	if values, ok := spaceCompletions(fields, index); ok {
		return values
	}
	if values, ok := speakCompletions(fields, index); ok {
		return values
	}
	if values, ok := clipCompletions(fields, index); ok {
		return values
	}
	if len(fields) <= 1 {
		return []string{t.KeywordTone, t.KeywordNoise, t.KeywordAmbiance, t.KeywordMusic, t.KeywordClip, t.KeywordSpeak, t.KeywordWaveform, t.KeywordTrack}
	}
	if fields[len(fields)-1] == t.KeywordEffect {
		return effectCompletions(fields)
	}
	if fields[0] == t.KeywordWaveform && len(fields) == 1 {
		return append([]string{t.KeywordSine, t.KeywordSquare, t.KeywordTriangle, t.KeywordSawtooth}, index.waveforms...)
	}
	if fields[0] == t.KeywordAmbiance && len(fields) <= 2 {
		return index.ambiance
	}
	if fields[0] == t.KeywordMusic && len(fields) <= 2 {
		return index.music
	}
	if fields[0] == t.KeywordNoise && len(fields) <= 2 {
		return []string{t.KeywordWhite, t.KeywordPink, t.KeywordBrown}
	}
	toneFields := fields
	if fields[0] == t.KeywordWaveform && len(fields) > 2 {
		toneFields = fields[2:]
	}
	if len(toneFields) >= 3 && toneFields[0] == t.KeywordTone && toneFields[2] == t.KeywordBinaural {
		if len(toneFields) == 3 {
			return []string{t.KeywordBinauralLeftRight, t.KeywordBinauralRightLeft}
		}
		if len(toneFields) > 3 {
			return []string{t.KeywordEffect, t.KeywordSpace, t.KeywordAmplitude}
		}
	}
	if len(toneFields) >= 3 && toneFields[0] == t.KeywordTone && toneFields[2] == t.KeywordIsochronic {
		if len(toneFields) == 3 {
			return []string{t.KeywordIsochronicStandard, t.KeywordIsochronicShort, t.KeywordIsochronicWide}
		}
		return []string{t.KeywordEffect, t.KeywordSpace, t.KeywordAmplitude}
	}
	if fields[0] == t.KeywordTone && len(fields) >= 2 {
		return []string{t.KeywordBinaural, t.KeywordMonaural, t.KeywordIsochronic, t.KeywordBox, t.KeywordEffect, t.KeywordSpace, t.KeywordAmplitude}
	}
	return []string{t.KeywordEffect, t.KeywordSpace, t.KeywordAmplitude, t.KeywordSmooth, t.KeywordIntensity}
}

// completionFields tokenizes the prefix like the parser; an unterminated
// quoted token is still being typed and offers no completion.
func completionFields(prefix string) []string {
	tokens := parser.Tokenize(prefix)
	fields := make([]string, len(tokens))
	for i, token := range tokens {
		fields[i] = token.Value
	}
	return fields
}

// speakCompletions follows: speak [config NAME] "TEXT" [delay S] [repeat N] [every S] [speed N] [voice NAME] ...
func speakCompletions(fields []string, index symbols) ([]string, bool) {
	start := 0
	if len(fields) > 2 && fields[0] == t.KeywordWaveform {
		start = 2
	}
	if len(fields) <= start || fields[start] != t.KeywordSpeak {
		return nil, false
	}
	rest := fields[start+1:]
	if len(rest) == 0 {
		return []string{t.KeywordConfig, `""`}, true
	}
	if rest[0] == t.KeywordConfig {
		switch len(rest) {
		case 1:
			return append(t.BuiltinSpeechConfigNames(), index.speak...), true
		case 2:
			return []string{`""`}, true
		}
		rest = rest[2:]
	}
	if _, err := t.UnquoteSpeechText(rest[0]); err != nil {
		return nil, true
	}
	return orderedKeywordCompletions(rest[1:], []string{t.KeywordDelay, t.KeywordRepeat, t.KeywordEvery, t.KeywordSpeed, t.KeywordVoice})
}

// orderedKeywordCompletions offers the optional keywords that may still follow
// the last one used, in order, then the source track tail. It offers nothing
// right after a keyword that takes a value.
func orderedKeywordCompletions(fields, optional []string) ([]string, bool) {
	if len(fields) > 0 && slices.Contains(optional, fields[len(fields)-1]) {
		return nil, true
	}
	next := optional
	for _, field := range fields {
		if i := slices.Index(optional, field); i >= 0 {
			next = optional[i+1:]
			continue
		}
		switch field {
		case t.KeywordEffect, t.KeywordSpace, t.KeywordAmplitude:
			return nil, false
		}
	}
	values := append([]string{}, next...)
	return append(values, t.KeywordEffect, t.KeywordSpace, t.KeywordAmplitude), true
}

// clipCompletions follows: clip NAME [delay S] [repeat N] [every S] ...
func clipCompletions(fields []string, index symbols) ([]string, bool) {
	start := 0
	if len(fields) > 2 && fields[0] == t.KeywordWaveform {
		start = 2
	}
	if len(fields) <= start || fields[start] != t.KeywordClip {
		return nil, false
	}
	rest := fields[start+1:]
	if len(rest) == 0 {
		return index.clips, true
	}
	return orderedKeywordCompletions(rest[1:], []string{t.KeywordDelay, t.KeywordRepeat, t.KeywordEvery})
}

// effectCompletions lists the effects accepted by the track source; noise has no doppler.
func effectCompletions(fields []string) []string {
	for _, field := range fields {
		if field == t.KeywordNoise {
			return []string{t.KeywordPan, t.KeywordModulation, t.KeywordShift, t.KeywordPrism}
		}
	}
	return []string{t.KeywordPan, t.KeywordModulation, t.KeywordDoppler, t.KeywordShift, t.KeywordPrism}
}

// spaceCompletions follows "space <name> speed <value>" before amplitude.
func spaceCompletions(fields []string, index symbols) ([]string, bool) {
	position := -1
	for field := len(fields) - 1; field > 0; field-- {
		if fields[field] == t.KeywordSpace {
			position = field
			break
		}
	}
	if position < 0 {
		return nil, false
	}

	switch len(fields) - position {
	case 1:
		return append(t.BuiltinSpaceNames(), index.spaces...), true
	case 2:
		return []string{t.KeywordSpeed}, true
	case 3:
		return []string{}, true
	case 4:
		return []string{t.KeywordAmplitude}, true
	}
	return nil, false
}

func amplitudeCompletions(fields []string) ([]string, bool) {
	for index, field := range fields {
		if field != t.KeywordAmplitude {
			continue
		}

		values := fields[index+1:]
		if len(values) == 0 {
			return []string{t.KeywordLeft}, true
		}
		if len(values) == 2 && values[0] == t.KeywordLeft {
			return []string{t.KeywordRight}, true
		}
		return []string{}, true
	}
	return nil, false
}

func collectSymbols(text string) symbols {
	index := symbols{
		presets:     []string{},
		ambiance:    []string{},
		music:       []string{},
		clips:       []string{},
		waveforms:   []string{},
		transitions: []string{},
		spaces:      []string{},
		speak:       []string{},
	}
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "  ") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) == 0 || strings.HasPrefix(fields[0], t.KeywordComment) {
			continue
		}
		if strings.HasPrefix(fields[0], t.KeywordOption) {
			if len(fields) < 3 {
				continue
			}
			switch fields[0] {
			case t.KeywordOption + t.KeywordOptionAmbiance:
				index.ambiance = append(index.ambiance, fields[1])
			case t.KeywordOption + t.KeywordOptionMusic:
				index.music = append(index.music, fields[1])
			case t.KeywordOption + t.KeywordOptionClip:
				index.clips = append(index.clips, fields[1])
			case t.KeywordOption + t.KeywordOptionWaveform:
				index.waveforms = append(index.waveforms, fields[1])
			case t.KeywordOption + t.KeywordOptionTransition:
				index.transitions = append(index.transitions, fields[1])
			case t.KeywordOption + t.KeywordOptionSpace:
				index.spaces = append(index.spaces, fields[1])
			case t.KeywordOption + t.KeywordOptionSpeak:
				index.speak = append(index.speak, fields[1])
			}
			continue
		}
		if !strings.Contains(fields[0], ":") {
			index.presets = append(index.presets, fields[0])
		}
	}
	sort.Strings(index.presets)
	sort.Strings(index.ambiance)
	sort.Strings(index.music)
	sort.Strings(index.clips)
	sort.Strings(index.waveforms)
	sort.Strings(index.transitions)
	sort.Strings(index.spaces)
	sort.Strings(index.speak)
	return index
}

func lineAt(text string, target uint32) string {
	lines := strings.Split(text, "\n")
	if int(target) >= len(lines) {
		return ""
	}
	return strings.TrimSuffix(lines[target], "\r")
}

func linePrefix(line string, character uint32) string {
	byteOffset := 0
	units := uint32(0)
	for byteOffset < len(line) && units < character {
		runeValue, size := utf8.DecodeRuneInString(line[byteOffset:])
		if runeValue > 0xFFFF {
			units += 2
		} else {
			units++
		}
		byteOffset += size
	}
	return line[:byteOffset]
}
