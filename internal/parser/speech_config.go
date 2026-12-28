// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package parser

import (
	"fmt"

	"github.com/synapseq-foundation/synapseq/v4/internal/diag"
	nr "github.com/synapseq-foundation/synapseq/v4/internal/nameref"
	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

// parseSpeechConfigDefinition parses "@speak name warmth softness deesser
// pitch compression fade normalize" after the option keyword.
func (ctx *TextParser) parseSpeechConfigDefinition() (t.SpeechConfig, error) {
	name, ok := ctx.Line.NextToken()
	if !ok {
		return t.SpeechConfig{}, diag.UnexpectedEOF(ctx.Line.EOFSpan(), "speak config name")
	}
	nameSpan, _ := ctx.Line.LastTokenSpan()
	if err := nr.IsValid(name); err != nil {
		return t.SpeechConfig{}, diag.Validation(err.Error()).WithSpan(nameSpan).WithFound(name).WithCause(err)
	}
	if t.IsBuiltinSpeechConfigName(name) {
		return t.SpeechConfig{}, diag.Validation(fmt.Sprintf("speak config name %q is reserved for a built-in config", name)).WithSpan(nameSpan).WithFound(name)
	}

	fields := [...]string{"warmth", "softness", "deesser", "pitch", "compression", "fade", "normalize"}
	var values [t.SpeechConfigValues]float64
	for i, field := range fields {
		if _, ok := ctx.Line.Peek(); !ok {
			return t.SpeechConfig{}, diag.UnexpectedEOF(ctx.Line.EOFSpan(), field+" value")
		}
		value, err := ctx.Line.NextFloat64Strict()
		if err != nil {
			return t.SpeechConfig{}, err
		}
		values[i] = value
		config := t.SpeechConfig{Warmth: values[0], Softness: values[1], DeEsser: values[2], Pitch: values[3], Compression: values[4], Fade: values[5]}
		valueSpan, _ := ctx.Line.LastTokenSpan()
		if field == "normalize" {
			if value != 0 && value != 1 {
				return t.SpeechConfig{}, diag.Validation("speak config normalize must be 0 or 1").WithSpan(valueSpan).WithFound(fmt.Sprintf("%g", value))
			}
			continue
		}
		if err := config.Validate(); err != nil {
			return t.SpeechConfig{}, diag.Validation(err.Error()).WithSpan(valueSpan).WithFound(fmt.Sprintf("%g", value)).WithCause(err)
		}
	}

	return t.SpeechConfig{
		Name:        name,
		Warmth:      values[0],
		Softness:    values[1],
		DeEsser:     values[2],
		Pitch:       values[3],
		Compression: values[4],
		Fade:        values[5],
		Normalize:   values[6] == 1,
	}, nil
}
