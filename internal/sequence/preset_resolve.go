// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package sequence

import (
	"fmt"

	"github.com/synapseq-foundation/synapseq/v4/internal/parser"
	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

func (b *sequenceBuilder) buildPreset(lineNumber int, lineText string, decl *parser.ParsedPresetDeclaration) (*t.Preset, error) {
	if err := validatePresetNotDuplicate(b.sourceFile, lineNumber, lineText, decl.Name, b.presetNames); err != nil {
		return nil, err
	}

	var fromPreset *t.Preset
	if decl.FromName != "" {
		var ok bool
		fromPreset, ok = b.presetNames.find(b.presets, decl.FromName)
		if !ok {
			return nil, lineDiagnostic(b.sourceFile, lineNumber, lineText, fmt.Sprintf("unknown preset to inherit from: %q", decl.FromName))
		}
		if !fromPreset.IsTemplate {
			return nil, lineDiagnostic(b.sourceFile, lineNumber, lineText, fmt.Sprintf("can only inherit from a template preset, but %q is not a template", decl.FromName))
		}
	}

	preset, err := t.NewPreset(decl.Name, decl.IsTemplate, fromPreset)
	if err != nil {
		return nil, lineDiagnostic(b.sourceFile, lineNumber, lineText, err.Error())
	}

	return preset, nil
}

func (b *sequenceBuilder) buildPeriod(lineNumber int, lineText string, decl *parser.ParsedTimelineDeclaration) (*t.Period, error) {
	selectedPreset, ok := b.presetNames.find(b.presets, decl.PresetName)
	if !ok {
		return nil, lineDiagnostic(b.sourceFile, lineNumber, lineText, fmt.Sprintf("preset %q not found", decl.PresetName))
	}
	if selectedPreset.IsTemplate {
		return nil, lineDiagnostic(b.sourceFile, lineNumber, lineText, fmt.Sprintf("cannot use template preset %q in timeline", selectedPreset.String()))
	}
	if err := validateTransitionReference(decl.TransitionName, b.rawOptions.Transitions); err != nil {
		return nil, lineDiagnostic(b.sourceFile, lineNumber, lineText, err.Error())
	}

	return &t.Period{
		Time:           decl.Time,
		PresetName:     selectedPreset.String(),
		TrackStart:     selectedPreset.Track,
		TrackEnd:       selectedPreset.Track,
		Transition:     decl.Transition,
		TransitionName: decl.TransitionName,
		Steps:          decl.Steps,
	}, nil
}
