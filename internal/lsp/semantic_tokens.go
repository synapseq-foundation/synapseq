// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package lsp

import (
	"strconv"
	"strings"

	"github.com/synapseq-foundation/synapseq/v4/internal/parser"
	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
	"go.lsp.dev/protocol"
)

const (
	semanticTokenComment uint32 = iota
	semanticTokenKeyword
	semanticTokenNumber
	semanticTokenString
	semanticTokenParameter
	semanticTokenVariable
)

var semanticTokenLegend = []string{
	string(protocol.SemanticTokenTypesComment),
	string(protocol.SemanticTokenTypesKeyword),
	string(protocol.SemanticTokenTypesNumber),
	string(protocol.SemanticTokenTypesString),
	string(protocol.SemanticTokenTypesParameter),
	string(protocol.SemanticTokenTypesVariable),
}

var syntaxKeywords = map[string]struct{}{
	t.KeywordIsochronicWide:                     {},
	t.KeywordIsochronicStandard:                 {},
	t.KeywordIsochronicShort:                    {},
	t.KeywordOff:                                {},
	t.KeywordSilence:                            {},
	t.KeywordOption + t.KeywordOptionSampleRate: {},
	t.KeywordOption + t.KeywordOptionVolume:     {},
	t.KeywordOption + t.KeywordOptionAmbiance:   {},
	t.KeywordOption + t.KeywordOptionMusic:      {},
	t.KeywordOption + t.KeywordOptionClip:       {},
	t.KeywordOption + t.KeywordOptionExtends:    {},
	t.KeywordOption + t.KeywordOptionWaveform:   {},
	t.KeywordOption + t.KeywordOptionTransition: {},
	t.KeywordOption + t.KeywordOptionSpace:      {},
	t.KeywordWaveform:                           {},
	t.KeywordSine:                               {},
	t.KeywordSquare:                             {},
	t.KeywordTriangle:                           {},
	t.KeywordSawtooth:                           {},
	t.KeywordTone:                               {},
	t.KeywordBinauralLeftRight:                  {},
	t.KeywordBinauralRightLeft:                  {},
	t.KeywordBinaural:                           {},
	t.KeywordMonaural:                           {},
	t.KeywordIsochronic:                         {},
	t.KeywordBox:                                {},
	t.KeywordNoise:                              {},
	t.KeywordWhite:                              {},
	t.KeywordPink:                               {},
	t.KeywordBrown:                              {},
	t.KeywordAmbiance:                           {},
	t.KeywordMusic:                              {},
	t.KeywordSpeak:                              {},
	t.KeywordClip:                               {},
	t.KeywordPure:                               {},
	t.KeywordTransitionSteady:                   {},
	t.KeywordTransitionEaseOut:                  {},
	t.KeywordTransitionEaseIn:                   {},
	t.KeywordTransitionSmooth:                   {},
	t.KeywordFrom:                               {},
	t.KeywordAs:                                 {},
	t.KeywordTemplate:                           {},
	t.KeywordSpaceOrbit:                         {},
	t.KeywordSpaceSpiral:                        {},
	t.KeywordSpaceEight:                         {},
	t.KeywordSpaceZen:                           {},
}

var syntaxParameters = map[string]struct{}{
	t.KeywordAmplitude:  {},
	t.KeywordLeft:       {},
	t.KeywordRight:      {},
	t.KeywordEffect:     {},
	t.KeywordPan:        {},
	t.KeywordModulation: {},
	t.KeywordDoppler:    {},
	t.KeywordShift:      {},
	t.KeywordPrism:      {},
	t.KeywordIntensity:  {},
	t.KeywordSmooth:     {},
	t.KeywordTrack:      {},
	t.KeywordSpace:      {},
	t.KeywordSpeed:      {},
	t.KeywordVoice:      {},
	t.KeywordDelay:      {},
	t.KeywordRepeat:     {},
	t.KeywordEvery:      {},
}

type semanticToken struct {
	line      uint32
	start     uint32
	length    uint32
	tokenType uint32
}

type lexicalToken struct {
	value string
	start int
	end   int
}

func semanticTokenData(text string) []uint32 {
	tokens := semanticTokens(text)
	data := make([]uint32, 0, len(tokens)*5)
	var previousLine uint32
	var previousStart uint32
	for index, token := range tokens {
		deltaLine := token.line - previousLine
		deltaStart := token.start
		if index > 0 && deltaLine == 0 {
			deltaStart -= previousStart
		}
		data = append(data, deltaLine, deltaStart, token.length, token.tokenType, 0)
		previousLine = token.line
		previousStart = token.start
	}
	return data
}

func semanticTokens(text string) []semanticToken {
	result := []semanticToken{}
	for lineIndex, line := range strings.Split(text, "\n") {
		line = strings.TrimSuffix(line, "\r")
		lexical := scanSemanticTokens(line)
		if len(lexical) == 0 {
			continue
		}

		if strings.HasPrefix(lexical[0].value, t.KeywordComment) {
			result = append(result, makeSemanticToken(line, uint32(lineIndex), lexical[0].start, len(line), semanticTokenComment))
			continue
		}

		for tokenIndex, token := range lexical {
			tokenType := semanticTokenTypeForLine(lexical, tokenIndex)
			if tokenType == semanticTokenString && strings.HasPrefix(token.value, `"`) {
				for _, piece := range quotedStringPieces(token) {
					result = append(result, makeSemanticToken(line, uint32(lineIndex), piece.start, piece.end, piece.tokenType))
				}
				continue
			}
			result = append(result, makeSemanticToken(line, uint32(lineIndex), token.start, token.end, tokenType))
		}
	}
	return result
}

func semanticTokenTypeForLine(tokens []lexicalToken, index int) uint32 {
	value := tokens[index].value
	if index > 0 && isOptionPath(tokens[0].value, index) {
		return semanticTokenString
	}
	return semanticTokenType(value)
}

type stringPiece struct {
	start, end int
	tokenType  uint32
}

// quotedStringPieces marks speak pauses such as {2s} as numbers inside a string.
func quotedStringPieces(token lexicalToken) []stringPiece {
	pieces := []stringPiece{}
	value := token.value
	textStart := 0
	for i := 1; i < len(value); i++ {
		switch value[i] {
		case '\\':
			i++
		case '{':
			end := strings.IndexByte(value[i:], '}')
			if end < 0 {
				continue
			}
			if i > textStart {
				pieces = append(pieces, stringPiece{token.start + textStart, token.start + i, semanticTokenString})
			}
			pieces = append(pieces, stringPiece{token.start + i, token.start + i + end + 1, semanticTokenNumber})
			i += end
			textStart = i + 1
		}
	}
	if textStart < len(value) {
		pieces = append(pieces, stringPiece{token.start + textStart, token.end, semanticTokenString})
	}
	return pieces
}

func isOptionPath(option string, index int) bool {
	switch option {
	case t.KeywordOption + t.KeywordOptionExtends:
		return index == 1
	case t.KeywordOption + t.KeywordOptionAmbiance, t.KeywordOption + t.KeywordOptionMusic, t.KeywordOption + t.KeywordOptionClip:
		return index == 2
	default:
		return false
	}
}

func scanSemanticTokens(line string) []lexicalToken {
	tokens := []lexicalToken{}
	for _, token := range parser.Tokenize(line) {
		tokens = append(tokens, lexicalToken{value: token.Value, start: token.Start, end: token.End})
	}
	return tokens
}

func makeSemanticToken(line string, lineIndex uint32, start, end int, tokenType uint32) semanticToken {
	utf16Start := utf16Offset(line, start)
	utf16End := utf16Offset(line, end)
	return semanticToken{
		line:      lineIndex,
		start:     uint32(utf16Start),
		length:    uint32(utf16End - utf16Start),
		tokenType: tokenType,
	}
}

func semanticTokenType(value string) uint32 {
	if _, ok := syntaxKeywords[value]; ok {
		return semanticTokenKeyword
	}
	if _, ok := syntaxParameters[value]; ok {
		return semanticTokenParameter
	}
	if isSemanticNumber(value) {
		return semanticTokenNumber
	}
	if isSemanticString(value) {
		return semanticTokenString
	}
	return semanticTokenVariable
}

func isSemanticNumber(value string) bool {
	if strings.Count(value, ":") == 2 {
		parts := strings.Split(value, ":")
		for _, part := range parts {
			if _, err := strconv.Atoi(part); err != nil {
				return false
			}
		}
		return true
	}
	_, err := strconv.ParseFloat(value, 64)
	return err == nil
}

func isSemanticString(value string) bool {
	return strings.HasPrefix(value, `"`) || strings.Contains(value, "/") || strings.Contains(value, "://") || strings.HasPrefix(value, ".")
}
