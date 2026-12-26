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

// parseSpaceDefinition parses "@space name x y z x y z ..." after the option keyword.
func (ctx *TextParser) parseSpaceDefinition() (t.SpaceDefinition, error) {
	name, ok := ctx.Line.NextToken()
	if !ok {
		return t.SpaceDefinition{}, diag.UnexpectedEOF(ctx.Line.EOFSpan(), "space name")
	}
	nameSpan, _ := ctx.Line.LastTokenSpan()
	if err := nr.IsValid(name); err != nil {
		return t.SpaceDefinition{}, diag.Validation(err.Error()).WithSpan(nameSpan).WithFound(name).WithCause(err)
	}
	if t.IsBuiltinSpaceName(name) {
		return t.SpaceDefinition{}, diag.Validation(fmt.Sprintf("space name %q is reserved for a built-in space", name)).WithSpan(nameSpan).WithFound(name)
	}

	values := make([]float64, 0)
	var lastSpan diag.Span
	for {
		_, ok := ctx.Line.Peek()
		if !ok {
			break
		}
		value, err := ctx.Line.NextFloat64Strict()
		if err != nil {
			return t.SpaceDefinition{}, err
		}
		valueSpan, _ := ctx.Line.LastTokenSpan()
		if value < -100 || value > 100 {
			return t.SpaceDefinition{}, diag.Validation("space points must be between -100 and 100").WithSpan(valueSpan).WithFound(fmt.Sprintf("%g", value))
		}
		if len(values) == 3*t.MaxSpacePoints {
			return t.SpaceDefinition{}, diag.Validation(fmt.Sprintf("space cannot contain more than %d points", t.MaxSpacePoints)).WithSpan(valueSpan)
		}
		values = append(values, t.NormalizeSpacePoint(value))
		lastSpan = valueSpan
	}
	if len(values)%3 != 0 {
		return t.SpaceDefinition{}, diag.Validation("space points must be x y z triples").WithSpan(lastSpan).WithFound(fmt.Sprintf("%d values", len(values)))
	}
	if len(values)/3 < t.MinSpacePoints {
		return t.SpaceDefinition{}, diag.Validation(fmt.Sprintf("space must contain at least %d points", t.MinSpacePoints)).WithSpan(nameSpan).WithFound(name)
	}

	points := make([]t.SpacePoint, 0, len(values)/3)
	for i := 0; i < len(values); i += 3 {
		points = append(points, t.SpacePoint{X: values[i], Y: values[i+1], Z: values[i+2]})
	}

	return t.SpaceDefinition{Name: t.SpaceName(name), Points: points}, nil
}

// parseTrackSpace parses "name speed N amplitude" after the track space keyword.
func (ctx *TextParser) parseTrackSpace(decl *ParsedTrackDeclaration) error {
	name, ok := ctx.Line.NextToken()
	if !ok {
		return diag.UnexpectedEOF(ctx.Line.EOFSpan(), "space name")
	}
	nameSpan, _ := ctx.Line.LastTokenSpan()
	if err := nr.IsValid(name); err != nil {
		return diag.Validation(err.Error()).WithSpan(nameSpan).WithFound(name).WithCause(err)
	}

	if _, err := ctx.Line.NextExpectOneOf(t.KeywordSpeed); err != nil {
		return err
	}

	speed, err := ctx.Line.NextFloat64Strict()
	if err != nil {
		return err
	}
	if speed < t.MinSpaceSpeed || speed > t.MaxSpaceSpeed {
		speedSpan, _ := ctx.Line.LastTokenSpan()
		return diag.Validation("space speed must be between 0 and 100").WithSpan(speedSpan).WithFound(fmt.Sprintf("%g", speed))
	}

	decl.Space = t.Space{Name: t.SpaceName(name), Speed: speed}
	decl.SpaceSpan = nameSpan

	_, err = ctx.Line.NextExpectOneOf(t.KeywordAmplitude)
	return err
}
