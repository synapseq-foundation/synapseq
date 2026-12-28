// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package parser

import (
	"strings"

	"github.com/synapseq-foundation/synapseq/v4/internal/diag"
	nr "github.com/synapseq-foundation/synapseq/v4/internal/nameref"
	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

type ParsedTrackDeclaration struct {
	ToneModifier           t.ToneModifier
	Type                   t.TrackType
	Carrier                float64
	Resonance              float64
	AmplitudePercent       float64
	RightAmplitudePercent  float64
	HasRightAmplitude      bool
	NoiseSmooth            float64
	Waveform               t.WaveformName
	WaveformSpan           diag.Span
	SourceName             string
	Speech                 t.Speech
	SpeechConfigSpan       diag.Span
	Schedule               t.Schedule
	EffectType             t.EffectType
	EffectValue            float64
	EffectIntensityPercent float64
	Space                  t.Space
	SpaceSpan              diag.Span
}

// HasTrack checks if the current line is a track definition
func (ctx *TextParser) HasTrack() bool {
	ln := ctx.Line.Raw

	if len(ln) < 3 {
		return false
	}

	if ln[0] == ' ' && ln[1] == ' ' && ln[2] != ' ' {
		tok, ok := ctx.Line.Peek()
		if !ok || tok == t.KeywordTrack {
			return false
		}
		return true
	}

	return false
}

func (ctx *TextParser) ParseTrackDeclaration() (*ParsedTrackDeclaration, error) {
	waveform := t.WaveformSine
	var waveformSpan diag.Span

	if tok, ok := ctx.Line.Peek(); ok && tok == t.KeywordWaveform {
		ctx.Line.NextToken() // skip "waveform"

		wfTok, ok := ctx.Line.NextToken()
		if !ok {
			return nil, diag.UnexpectedEOF(ctx.Line.EOFSpan(), "waveform name")
		}
		wfSpan, _ := ctx.Line.LastTokenSpan()
		if err := nr.IsValid(wfTok); err != nil {
			return nil, diag.Validation(err.Error()).WithSpan(wfSpan).WithFound(wfTok).WithCause(err)
		}
		waveform = t.WaveformName(wfTok)
		waveformSpan = wfSpan

		if _, err := ctx.Line.NextExpectOneOf(t.KeywordTone, t.KeywordAmbiance, t.KeywordMusic, t.KeywordClip, t.KeywordSpeak); err != nil {
			return nil, err
		}

		ctx.Line.RewindToken(1) // rewind to re-process the tone line
	}

	first, ok := ctx.Line.NextToken()
	if !ok {
		return nil, diag.UnexpectedEOF(ctx.Line.EOFSpan(), t.KeywordTone, t.KeywordNoise, t.KeywordAmbiance, t.KeywordMusic, t.KeywordClip, t.KeywordSpeak)
	}

	decl := &ParsedTrackDeclaration{
		Waveform:   waveform,
		EffectType: t.EffectOff,
	}
	if waveformSpan.HasLocation() {
		decl.WaveformSpan = waveformSpan
	}
	switch first {
	case t.KeywordTone:
		var err error
		if decl.Carrier, err = ctx.Line.NextFloat64Strict(); err != nil {
			return nil, err
		}

		kind, err := ctx.Line.NextExpectOneOf(t.KeywordBinaural, t.KeywordMonaural, t.KeywordIsochronic, t.KeywordBox, t.KeywordEffect, t.KeywordSpace, t.KeywordAmplitude)
		if err != nil {
			return nil, err
		}

		switch kind {
		case t.KeywordBinaural:
			decl.Type = t.TrackBinauralBeat
		case t.KeywordMonaural:
			decl.Type = t.TrackMonauralBeat
		case t.KeywordIsochronic:
			decl.Type = t.TrackIsochronicBeat
		case t.KeywordBox:
			decl.Type = t.TrackHarmonicBox
		default:
			decl.Type = t.TrackPureTone
		}

		if decl.Type == t.TrackBinauralBeat ||
			decl.Type == t.TrackMonauralBeat ||
			decl.Type == t.TrackIsochronicBeat ||
			decl.Type == t.TrackHarmonicBox {
			if decl.Type == t.TrackBinauralBeat {
				if token, ok := ctx.Line.Peek(); ok && (token == t.KeywordBinauralLeftRight || token == t.KeywordBinauralRightLeft) {
					ctx.Line.NextToken()
					mode := t.BinauralLeftRight
					if token == t.KeywordBinauralRightLeft {
						mode = t.BinauralRightLeft
					}
					decl.ToneModifier = t.BinauralModifier{Mode: mode}
				}
			}
			if decl.Type == t.TrackIsochronicBeat {
				if token, ok := ctx.Line.Peek(); ok && (token == t.KeywordIsochronicStandard || token == t.KeywordIsochronicShort || token == t.KeywordIsochronicWide) {
					ctx.Line.NextToken()
					mode := t.IsochronicStandard
					if token == t.KeywordIsochronicShort {
						mode = t.IsochronicShort
					}
					if token == t.KeywordIsochronicWide {
						mode = t.IsochronicWide
					}
					decl.ToneModifier = t.IsochronicModifier{Mode: mode}
				}
			}
			if decl.Resonance, err = ctx.Line.NextFloat64Strict(); err != nil {
				return nil, err
			}

			kind, err = ctx.Line.NextExpectOneOf(t.KeywordEffect, t.KeywordSpace, t.KeywordAmplitude)
			if err != nil {
				return nil, err
			}
		}

		if kind == t.KeywordEffect {
			effectKind, err := ctx.Line.NextExpectOneOf(t.KeywordPan, t.KeywordModulation, t.KeywordDoppler, t.KeywordShift, t.KeywordPrism)
			if err != nil {
				return nil, err
			}

			effectValue, err := ctx.Line.NextFloat64Strict()
			if err != nil {
				return nil, err
			}
			decl.EffectValue = effectValue

			switch effectKind {
			case t.KeywordPan:
				decl.EffectType = t.EffectPan
			case t.KeywordModulation:
				decl.EffectType = t.EffectModulation
			case t.KeywordDoppler:
				decl.EffectType = t.EffectDoppler
			case t.KeywordShift:
				decl.EffectType = t.EffectShift
			case t.KeywordPrism:
				decl.EffectType = t.EffectPrism
			}

			if _, err := ctx.Line.NextExpectOneOf(t.KeywordIntensity); err != nil {
				return nil, err
			}

			intensity, err := ctx.Line.NextFloat64Strict()
			if err != nil {
				return nil, err
			}
			decl.EffectIntensityPercent = intensity

			kind, err = ctx.Line.NextExpectOneOf(t.KeywordSpace, t.KeywordAmplitude)
			if err != nil {
				return nil, err
			}
		}

		if kind == t.KeywordSpace {
			if err := ctx.parseTrackSpace(decl); err != nil {
				return nil, err
			}
		}
	case t.KeywordNoise:
		kind, err := ctx.Line.NextExpectOneOf(t.KeywordWhite, t.KeywordPink, t.KeywordBrown)
		if err != nil {
			return nil, err
		}

		switch kind {
		case t.KeywordWhite:
			decl.Type = t.TrackWhiteNoise
		case t.KeywordPink:
			decl.Type = t.TrackPinkNoise
		case t.KeywordBrown:
			decl.Type = t.TrackBrownNoise
		}

		kind, err = ctx.Line.NextExpectOneOf(t.KeywordEffect, t.KeywordSmooth, t.KeywordSpace, t.KeywordAmplitude)
		if err != nil {
			return nil, err
		}

		if kind == t.KeywordSmooth {
			decl.NoiseSmooth, err = ctx.Line.NextFloat64Strict()
			if err != nil {
				return nil, err
			}
			kind, err = ctx.Line.NextExpectOneOf(t.KeywordEffect, t.KeywordSpace, t.KeywordAmplitude)
			if err != nil {
				return nil, err
			}
		}

		if kind == t.KeywordEffect {
			effectKind, err := ctx.Line.NextExpectOneOf(t.KeywordPan, t.KeywordModulation, t.KeywordShift, t.KeywordPrism)
			if err != nil {
				return nil, err
			}

			effectValue, err := ctx.Line.NextFloat64Strict()
			if err != nil {
				return nil, err
			}
			decl.EffectValue = effectValue

			switch effectKind {
			case t.KeywordPan:
				decl.EffectType = t.EffectPan
			case t.KeywordModulation:
				decl.EffectType = t.EffectModulation
			case t.KeywordShift:
				decl.EffectType = t.EffectShift
			case t.KeywordPrism:
				decl.EffectType = t.EffectPrism
			}

			if _, err := ctx.Line.NextExpectOneOf(t.KeywordIntensity); err != nil {
				return nil, err
			}

			intensity, err := ctx.Line.NextFloat64Strict()
			if err != nil {
				return nil, err
			}
			decl.EffectIntensityPercent = intensity

			kind, err = ctx.Line.NextExpectOneOf(t.KeywordSpace, t.KeywordAmplitude)
			if err != nil {
				return nil, err
			}
		}

		if kind == t.KeywordSpace {
			if err := ctx.parseTrackSpace(decl); err != nil {
				return nil, err
			}
		}
	case t.KeywordAmbiance, t.KeywordMusic, t.KeywordClip:
		trackKeyword := first
		switch first {
		case t.KeywordAmbiance:
			decl.Type = t.TrackAmbiance
		case t.KeywordMusic:
			decl.Type = t.TrackMusic
		default:
			decl.Type = t.TrackClip
		}

		name, ok := ctx.Line.NextToken()
		if !ok {
			return nil, diag.UnexpectedEOF(ctx.Line.EOFSpan(), trackKeyword+" name")
		}

		if err := nr.IsValid(name); err != nil {
			span, _ := ctx.Line.LastTokenSpan()
			return nil, diag.Validation(err.Error()).WithSpan(span).WithFound(name).WithCause(err)
		}

		if name == "" {
			span, _ := ctx.Line.LastTokenSpan()
			return nil, diag.Validation(trackKeyword + " name cannot be empty").WithSpan(span)
		}

		var scheduleSpan diag.Span
		if decl.Type == t.TrackClip {
			span, err := ctx.parseSchedule(decl)
			if err != nil {
				return nil, err
			}
			scheduleSpan = span
		}

		if err := ctx.parseSourceTrackTail(decl); err != nil {
			return nil, err
		}

		// Validate after the tail so out-of-order keywords report the order first.
		if err := decl.Schedule.Validate(); err != nil {
			return nil, diag.Validation(err.Error()).WithSpan(scheduleSpan).WithCause(err)
		}

		decl.SourceName = name
	case t.KeywordSpeak:
		decl.Type = t.TrackSpeak
		scheduleSpan, err := ctx.parseSpeech(decl)
		if err != nil {
			return nil, err
		}
		if err := ctx.parseSourceTrackTail(decl); err != nil {
			return nil, err
		}
		if err := decl.Schedule.Validate(); err != nil {
			return nil, diag.Validation(err.Error()).WithSpan(scheduleSpan).WithCause(err)
		}
	default:
		span, _ := ctx.Line.LastTokenSpan()
		return nil, diag.UnexpectedToken(span, first, t.KeywordTone, t.KeywordNoise, t.KeywordAmbiance, t.KeywordMusic, t.KeywordClip, t.KeywordSpeak, t.KeywordTrack)
	}

	if token, ok := ctx.Line.Peek(); ok && token == t.KeywordLeft {
		ctx.Line.NextToken()

		left, err := ctx.Line.NextFloat64Strict()
		if err != nil {
			return nil, err
		}
		decl.AmplitudePercent = left

		if _, err := ctx.Line.NextExpectOneOf(t.KeywordRight); err != nil {
			return nil, err
		}

		right, err := ctx.Line.NextFloat64Strict()
		if err != nil {
			return nil, err
		}
		if left != right {
			decl.RightAmplitudePercent = right
			decl.HasRightAmplitude = true
		}
	} else {
		left, err := ctx.Line.NextFloat64Strict()
		if err != nil {
			return nil, err
		}
		decl.AmplitudePercent = left
	}

	unknown, ok := ctx.Line.Peek()
	if ok {
		span, _ := ctx.Line.PeekSpan()
		return nil, diag.Parse("unexpected token after track definition").WithSpan(span).WithFound(unknown)
	}

	return decl, nil
}

// parseSourceTrackTail parses optional effect and space up to "amplitude".
func (ctx *TextParser) parseSourceTrackTail(decl *ParsedTrackDeclaration) error {
	kind, err := ctx.Line.NextExpectOneOf(t.KeywordEffect, t.KeywordSpace, t.KeywordAmplitude)
	if err != nil {
		return err
	}

	if kind == t.KeywordEffect {
		effectKind, err := ctx.Line.NextExpectOneOf(t.KeywordPan, t.KeywordModulation, t.KeywordDoppler, t.KeywordShift, t.KeywordPrism)
		if err != nil {
			return err
		}

		effectValue, err := ctx.Line.NextFloat64Strict()
		if err != nil {
			return err
		}
		decl.EffectValue = effectValue

		switch effectKind {
		case t.KeywordPan:
			decl.EffectType = t.EffectPan
		case t.KeywordModulation:
			decl.EffectType = t.EffectModulation
		case t.KeywordDoppler:
			decl.EffectType = t.EffectDoppler
		case t.KeywordShift:
			decl.EffectType = t.EffectShift
		case t.KeywordPrism:
			decl.EffectType = t.EffectPrism
		}

		if _, err := ctx.Line.NextExpectOneOf(t.KeywordIntensity); err != nil {
			return err
		}

		intensity, err := ctx.Line.NextFloat64Strict()
		if err != nil {
			return err
		}
		decl.EffectIntensityPercent = intensity

		kind, err = ctx.Line.NextExpectOneOf(t.KeywordSpace, t.KeywordAmplitude)
		if err != nil {
			return err
		}
	}

	if kind == t.KeywordSpace {
		if err := ctx.parseTrackSpace(decl); err != nil {
			return err
		}
	}

	return nil
}

// parseSpeech parses: [config NAME] "TEXT" [delay S] [repeat N] [every S] [speed N] [voice "NAME"|NAME].
// It returns the schedule span for validation errors. The config name is
// resolved by the sequence builder.
func (ctx *TextParser) parseSpeech(decl *ParsedTrackDeclaration) (diag.Span, error) {
	if token, ok := ctx.Line.Peek(); ok && token == t.KeywordConfig {
		ctx.Line.NextToken()
		name, ok := ctx.Line.NextToken()
		if !ok {
			return diag.Span{}, diag.UnexpectedEOF(ctx.Line.EOFSpan(), "speak config name")
		}
		decl.SpeechConfigSpan, _ = ctx.Line.LastTokenSpan()
		if err := nr.IsValid(name); err != nil {
			return diag.Span{}, diag.Validation(err.Error()).WithSpan(decl.SpeechConfigSpan).WithFound(name).WithCause(err)
		}
		decl.Speech.Config.Name = name
	}
	text, err := ctx.Line.NextQuotedString("speak text")
	if err != nil {
		return diag.Span{}, err
	}
	textSpan, _ := ctx.Line.LastTokenSpan()
	decl.Speech.Text = text
	// Report text errors, such as a removed {2s} pause, on the text itself.
	if err := (t.Speech{Text: text}).Validate(); err != nil {
		return textSpan, diag.Validation(err.Error()).WithSpan(textSpan).WithCause(err)
	}

	scheduleSpan, err := ctx.parseSchedule(decl)
	if err != nil {
		return scheduleSpan, err
	}

	if tok, ok := ctx.Line.Peek(); ok && tok == t.KeywordSpeed {
		ctx.Line.NextToken()
		if decl.Speech.Speed, err = ctx.Line.NextFloat64Strict(); err != nil {
			return scheduleSpan, err
		}
	}
	if tok, ok := ctx.Line.Peek(); ok && tok == t.KeywordVoice {
		ctx.Line.NextToken()
		if decl.Speech.Voice, err = ctx.Line.NextStringValue("voice name"); err != nil {
			return scheduleSpan, err
		}
		if decl.Speech.Voice == "" {
			span, _ := ctx.Line.LastTokenSpan()
			return scheduleSpan, diag.Validation("voice name cannot be empty").WithSpan(span).WithHint("omit voice to use the system default voice")
		}
		if strings.Contains(decl.Speech.Voice, `\`) {
			span, _ := ctx.Line.LastTokenSpan()
			return scheduleSpan, diag.Validation("voice name cannot contain backslashes").WithSpan(span)
		}
	}

	if err := decl.Speech.Validate(); err != nil {
		span, _ := ctx.Line.LastTokenSpan()
		return scheduleSpan, diag.Validation(err.Error()).WithSpan(span).WithCause(err)
	}
	return scheduleSpan, nil
}

// parseSchedule parses: [delay S] [repeat N] [every S]. It returns the
// span of the schedule's last token for validation errors.
func (ctx *TextParser) parseSchedule(decl *ParsedTrackDeclaration) (diag.Span, error) {
	var err error
	span, _ := ctx.Line.LastTokenSpan()
	if tok, ok := ctx.Line.Peek(); ok && tok == t.KeywordDelay {
		ctx.Line.NextToken()
		if decl.Schedule.Delay, err = ctx.Line.NextFloat64Strict(); err != nil {
			return span, err
		}
		span, _ = ctx.Line.LastTokenSpan()
	}
	if tok, ok := ctx.Line.Peek(); ok && tok == t.KeywordRepeat {
		ctx.Line.NextToken()
		if decl.Schedule.Repeat, err = ctx.Line.NextIntStrict(); err != nil {
			return span, err
		}
		span, _ = ctx.Line.LastTokenSpan()
	}
	if tok, ok := ctx.Line.Peek(); ok && tok == t.KeywordEvery {
		ctx.Line.NextToken()
		if decl.Schedule.Every, err = ctx.Line.NextFloat64Strict(); err != nil {
			return span, err
		}
		span, _ = ctx.Line.LastTokenSpan()
	}
	return span, nil
}
