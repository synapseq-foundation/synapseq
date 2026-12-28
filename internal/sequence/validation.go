// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package sequence

import (
	"fmt"
	"slices"

	"github.com/synapseq-foundation/synapseq/v4/internal/diag"
	p "github.com/synapseq-foundation/synapseq/v4/internal/preset"
	tl "github.com/synapseq-foundation/synapseq/v4/internal/timeline"
	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

func validateSequenceOptionPlacement(sourceFile string, lineNumber int, lineText string, optionsLocked bool) error {
	if !optionsLocked {
		return nil
	}

	return lineDiagnostic(sourceFile, lineNumber, lineText, "options must be defined on the top of the file, before any presets or timelines")
}

func (b *sequenceBuilder) mergeExtends(lineNumber int, lineText string, parsedOptions *t.ParseOptions) error {
	if err := validateWaveformDefinitions(b.sourceFile, lineNumber, lineText, b.rawOptions.Waveforms, parsedOptions.Waveforms); err != nil {
		return err
	}
	if err := validateTransitionDefinitions(b.sourceFile, lineNumber, lineText, b.rawOptions.Transitions, parsedOptions.Transitions); err != nil {
		return err
	}
	if err := validateSpaceDefinitions(b.sourceFile, lineNumber, lineText, b.rawOptions.Spaces, parsedOptions.Spaces); err != nil {
		return err
	}
	if err := validateSpeechConfigDefinitions(b.sourceFile, lineNumber, lineText, b.rawOptions.SpeakConfigs, parsedOptions.SpeakConfigs); err != nil {
		return err
	}
	b.rawOptions.Merge(parsedOptions)

	for _, extFile := range parsedOptions.Extends {
		if _, ok := b.loadedExtends[extFile]; ok {
			continue
		}

		remainingSize := int64(t.MaxTextFileSize) - b.contentSize
		if remainingSize < 0 {
			return lineDiagnostic(b.sourceFile, lineNumber, lineText, "sequence and imports exceed the 1 MiB text size limit")
		}
		extendsConfig, importedSize, err := extendsWithLimit(extFile, remainingSize)
		if err != nil {
			return withSource(err, b.sourceFile, lineNumber, lineText)
		}

		b.loadedExtends[extFile] = struct{}{}
		if err := validateWaveformDefinitions(b.sourceFile, lineNumber, lineText, b.rawOptions.Waveforms, extendsConfig.Options.Waveforms); err != nil {
			return err
		}
		if err := validateTransitionDefinitions(b.sourceFile, lineNumber, lineText, b.rawOptions.Transitions, extendsConfig.Options.Transitions); err != nil {
			return err
		}
		if err := validateSpaceDefinitions(b.sourceFile, lineNumber, lineText, b.rawOptions.Spaces, extendsConfig.Options.Spaces); err != nil {
			return err
		}
		if err := validateSpeechConfigDefinitions(b.sourceFile, lineNumber, lineText, b.rawOptions.SpeakConfigs, extendsConfig.Options.SpeakConfigs); err != nil {
			return err
		}
		for _, importedPreset := range extendsConfig.Presets {
			if err := validatePresetNotDuplicate(b.sourceFile, lineNumber, lineText, importedPreset.String(), b.presetNames); err != nil {
				return err
			}
		}
		for _, importedPreset := range extendsConfig.Presets {
			for _, track := range importedPreset.Track {
				if track.Type != t.TrackSpeak {
					continue
				}
				if err := b.speechBudget.Add(track.Speech); err != nil {
					return lineDiagnostic(b.sourceFile, lineNumber, lineText, err.Error())
				}
			}
		}
		firstPosition := len(b.presets)
		b.presets = append(b.presets, extendsConfig.Presets...)
		for index, importedPreset := range extendsConfig.Presets {
			b.presetNames.add(importedPreset.String(), firstPosition+index)
		}
		b.contentSize += importedSize
		b.rawOptions.Merge(extendsConfig.Options)
	}

	if _, err := b.rawOptions.Build(); err != nil {
		return withSource(err, b.sourceFile, lineNumber, lineText)
	}

	return nil
}

func validateSequencePresetPlacement(sourceFile string, lineNumber int, lineText string, periods []t.Period) error {
	if len(periods) > 0 {
		return lineDiagnostic(sourceFile, lineNumber, lineText, "preset definitions must be before any timeline definitions")
	}

	return nil
}

func validatePresetNotDuplicate(sourceFile string, lineNumber int, lineText string, presetName string, presetNames presetIndex) error {
	if _, exists := presetNames[presetNameKey(presetName)]; !exists {
		return nil
	}

	return lineDiagnostic(sourceFile, lineNumber, lineText, fmt.Sprintf("duplicate preset definition: %s", presetName))
}

func validateSequenceTrackPlacement(sourceFile string, lineNumber int, lineText string, presetCount int, periods []t.Period, lastPreset *t.Preset) error {
	if presetCount == 1 {
		return lineDiagnostic(sourceFile, lineNumber, lineText, fmt.Sprintf("track defined before any preset: %s", lineText))
	}
	if len(periods) > 0 {
		return lineDiagnostic(sourceFile, lineNumber, lineText, "track definitions must be before any timeline definitions")
	}
	if lastPreset.From != nil {
		return lineDiagnostic(sourceFile, lineNumber, lineText, fmt.Sprintf("preset %q inherits from another and cannot define new tracks", lastPreset.String()))
	}

	return nil
}

func validateExtendsTrackPlacement(sourceFile string, lineNumber int, lineText string, presetCount int, lastPreset *t.Preset) error {
	if presetCount == 0 {
		return lineDiagnostic(sourceFile, lineNumber, lineText, fmt.Sprintf("track defined before any preset: %s", lineText))
	}
	if lastPreset.From != nil {
		return lineDiagnostic(sourceFile, lineNumber, lineText, fmt.Sprintf("preset %q inherits from another and cannot define new tracks", lastPreset.String()))
	}

	return nil
}

func validateSequenceTrackOverridePlacement(sourceFile string, lineNumber int, lineText string, presetCount int, periods []t.Period, lastPreset *t.Preset) error {
	if presetCount == 1 {
		return lineDiagnostic(sourceFile, lineNumber, lineText, fmt.Sprintf("track override defined before any preset: %s", lineText))
	}
	if len(periods) > 0 {
		return lineDiagnostic(sourceFile, lineNumber, lineText, "track override definitions must be before any timeline definitions")
	}

	return validateTrackOverrideTarget(sourceFile, lineNumber, lineText, lastPreset)
}

func validateExtendsTrackOverridePlacement(sourceFile string, lineNumber int, lineText string, presetCount int, lastPreset *t.Preset) error {
	if presetCount == 0 {
		return lineDiagnostic(sourceFile, lineNumber, lineText, fmt.Sprintf("track override defined before any preset: %s", lineText))
	}

	return validateTrackOverrideTarget(sourceFile, lineNumber, lineText, lastPreset)
}

func validateTrackOverrideTarget(sourceFile string, lineNumber int, lineText string, lastPreset *t.Preset) error {
	if lastPreset.IsTemplate {
		return lineDiagnostic(sourceFile, lineNumber, lineText, fmt.Sprintf("cannot override tracks on template preset %q", lastPreset.String()))
	}
	if lastPreset.From == nil {
		return lineDiagnostic(sourceFile, lineNumber, lineText, fmt.Sprintf("cannot override tracks on preset %q which does not have a 'from' source", lastPreset.String()))
	}

	return nil
}

func validateSequenceTimelinePlacement(sourceFile string, lineNumber int, lineText string, presetCount int) error {
	if presetCount != 1 {
		return nil
	}

	return lineDiagnostic(sourceFile, lineNumber, lineText, fmt.Sprintf("timeline defined before any preset: %s", lineText))
}

func validateFirstTimelineStartsAtZero(sourceFile string, lineNumber int, lineText string, periods []t.Period, period *t.Period) error {
	if len(periods) != 0 || period.Time == 0 {
		return nil
	}

	return lineDiagnostic(sourceFile, lineNumber, lineText, "first timeline must start at 00:00:00")
}

func applyTimelineTransition(sourceFile string, lineNumber int, lineText string, periods []t.Period, period *t.Period) error {
	if len(periods) == 0 {
		return nil
	}

	lastPeriod := &periods[len(periods)-1]
	if lastPeriod.Time >= period.Time {
		return lineDiagnostic(sourceFile, lineNumber, lineText, fmt.Sprintf("timeline %s overlaps with previous timeline %s", period.TimeString(), lastPeriod.TimeString()))
	}

	if err := tl.AdjustPeriods(lastPeriod, period); err != nil {
		return withSource(err, sourceFile, lineNumber, lineText)
	}

	return nil
}

func unexpectedSequenceLine(sourceFile string, lineNumber int, lineText string, firstToken string) error {
	if firstToken == t.KeywordWaveform ||
		firstToken == t.KeywordTone ||
		firstToken == t.KeywordNoise ||
		firstToken == t.KeywordAmbiance ||
		firstToken == t.KeywordMusic ||
		firstToken == t.KeywordClip ||
		firstToken == t.KeywordSpeak ||
		firstToken == t.KeywordTrack {
		return lineDiagnostic(sourceFile, lineNumber, lineText, "expected two-space indentation for elements under preset definition")
	}

	return lineDiagnostic(sourceFile, lineNumber, lineText, "invalid syntax")
}

func finalizeSequence(rawContent []byte, presets []t.Preset, periods []t.Period, comments []string, rawOptions *t.ParseOptions) (*t.Sequence, error) {
	if len(presets) == 1 {
		return nil, fmt.Errorf("no presets defined")
	}

	for i := range presets {
		if p.IsPresetEmpty(&presets[i]) {
			return nil, fmt.Errorf("preset %q is empty", presets[i].String())
		}
	}

	if len(periods) < 2 {
		return nil, fmt.Errorf("at least two periods must be defined")
	}

	options, err := rawOptions.Build()
	if err != nil {
		return nil, err
	}

	return &t.Sequence{
		Periods:     periods,
		Presets:     presets,
		Options:     options,
		Waveforms:   append([]t.WaveformDefinition{}, rawOptions.Waveforms...),
		Transitions: append([]t.TransitionDefinition{}, rawOptions.Transitions...),
		Spaces:      append([]t.SpaceDefinition{}, rawOptions.Spaces...),
		Comments:    comments,
		RawContent:  rawContent,
	}, nil
}

func validateExtendsOptionPlacement(sourceFile string, lineNumber int, lineText string, optionsLocked bool) error {
	if !optionsLocked {
		return nil
	}

	return lineDiagnostic(sourceFile, lineNumber, lineText, "options must be defined before any presets")
}

func validateExtendsOptionContent(sourceFile string, lineNumber int, lineText string, parsedOptions *t.ParseOptions, rawOptions *t.ParseOptions) error {
	if len(parsedOptions.Extends) > 0 {
		return lineDiagnostic(sourceFile, lineNumber, lineText, "extends option is not supported in extended files")
	}

	if err := validateWaveformDefinitions(sourceFile, lineNumber, lineText, rawOptions.Waveforms, parsedOptions.Waveforms); err != nil {
		return err
	}
	if err := validateTransitionDefinitions(sourceFile, lineNumber, lineText, rawOptions.Transitions, parsedOptions.Transitions); err != nil {
		return err
	}
	if err := validateSpaceDefinitions(sourceFile, lineNumber, lineText, rawOptions.Spaces, parsedOptions.Spaces); err != nil {
		return err
	}
	if err := validateSpeechConfigDefinitions(sourceFile, lineNumber, lineText, rawOptions.SpeakConfigs, parsedOptions.SpeakConfigs); err != nil {
		return err
	}
	rawOptions.Merge(parsedOptions)
	if _, err := rawOptions.Build(); err != nil {
		return withSource(err, sourceFile, lineNumber, lineText)
	}

	return nil
}

func validateTransitionDefinitions(sourceFile string, lineNumber int, lineText string, existing []t.TransitionDefinition, incoming []t.TransitionDefinition) error {
	names := make([]string, 0, len(existing)+len(incoming))
	for _, definition := range existing {
		names = append(names, definition.Name)
	}
	for _, definition := range incoming {
		if slices.Contains(names, definition.Name) {
			return lineDiagnostic(sourceFile, lineNumber, lineText, fmt.Sprintf("duplicate transition definition: %s", definition.Name))
		}
		names = append(names, definition.Name)
	}
	return nil
}

func validateTransitionReference(name string, definitions []t.TransitionDefinition) error {
	if name == "" {
		return nil
	}
	for _, definition := range definitions {
		if definition.Name == name {
			return nil
		}
	}
	return fmt.Errorf("unknown transition %q", name)
}

func validateWaveformDefinitions(
	sourceFile string,
	lineNumber int,
	lineText string,
	existing []t.WaveformDefinition,
	incoming []t.WaveformDefinition,
) error {
	names := make([]t.WaveformName, 0, len(existing)+len(incoming))
	for _, definition := range existing {
		names = append(names, definition.Name)
	}
	for _, definition := range incoming {
		if slices.Contains(names, definition.Name) {
			return lineDiagnostic(
				sourceFile,
				lineNumber,
				lineText,
				fmt.Sprintf("duplicate waveform definition: %s", definition.Name),
			)
		}
		names = append(names, definition.Name)
	}
	return nil
}

func validateWaveformReference(name t.WaveformName, span diag.Span, definitions []t.WaveformDefinition) error {
	name = name.Effective()
	if slices.Contains([]t.WaveformName{t.WaveformSine, t.WaveformSquare, t.WaveformTriangle, t.WaveformSawtooth}, name) {
		return nil
	}

	candidates := t.BuiltinWaveformNames()
	for _, definition := range definitions {
		if definition.Name == name {
			return nil
		}
		candidates = append(candidates, definition.Name.String())
	}

	diagnostic := diag.Validation(fmt.Sprintf("unknown waveform %q", name)).WithSpan(span).WithFound(name.String()).WithExpected(candidates...)
	if suggestion, ok := diag.ClosestMatch(name.String(), candidates, diag.DefaultSuggestionDistance(name.String())); ok {
		diagnostic.WithSuggestion(fmt.Sprintf("did you mean %q?", suggestion))
	}
	return diagnostic
}

func validateSpaceDefinitions(sourceFile string, lineNumber int, lineText string, existing []t.SpaceDefinition, incoming []t.SpaceDefinition) error {
	names := make([]t.SpaceName, 0, len(existing)+len(incoming))
	for _, definition := range existing {
		names = append(names, definition.Name)
	}
	for _, definition := range incoming {
		if slices.Contains(names, definition.Name) {
			return lineDiagnostic(sourceFile, lineNumber, lineText, fmt.Sprintf("duplicate space definition: %s", definition.Name))
		}
		names = append(names, definition.Name)
	}
	return nil
}

func validateSpeechConfigDefinitions(sourceFile string, lineNumber int, lineText string, existing []t.SpeechConfig, incoming []t.SpeechConfig) error {
	names := make([]string, 0, len(existing)+len(incoming))
	for _, definition := range existing {
		names = append(names, definition.Name)
	}
	for _, definition := range incoming {
		if slices.Contains(names, definition.Name) {
			return lineDiagnostic(sourceFile, lineNumber, lineText, fmt.Sprintf("duplicate speak config definition: %s", definition.Name))
		}
		names = append(names, definition.Name)
	}
	return nil
}

// resolveSpeechConfig returns the speak config named by a track: none when
// name is empty or none, then built-ins, then @speak definitions.
func resolveSpeechConfig(name string, span diag.Span, definitions []t.SpeechConfig) (t.SpeechConfig, error) {
	if name == "" || name == t.SpeechConfigNone {
		return t.SpeechConfig{}, nil
	}
	for _, builtin := range t.BuiltinSpeechConfigs() {
		if builtin.Name == name {
			return builtin, nil
		}
	}
	candidates := t.BuiltinSpeechConfigNames()
	for _, definition := range definitions {
		if definition.Name == name {
			return definition, nil
		}
		candidates = append(candidates, definition.Name)
	}

	diagnostic := diag.Validation(fmt.Sprintf("unknown speak config %q", name)).WithSpan(span).WithFound(name).WithExpected(candidates...)
	if suggestion, ok := diag.ClosestMatch(name, candidates, diag.DefaultSuggestionDistance(name)); ok {
		diagnostic.WithSuggestion(fmt.Sprintf("did you mean %q?", suggestion))
	}
	return t.SpeechConfig{}, diagnostic
}

func validateSpaceReference(space t.Space, span diag.Span, definitions []t.SpaceDefinition) error {
	if !space.Active() {
		return nil
	}
	name := space.Name
	if slices.Contains([]t.SpaceName{t.SpaceOrbit, t.SpaceSpiral, t.SpaceEight, t.SpaceZen}, name) {
		return nil
	}

	candidates := t.BuiltinSpaceNames()
	for _, definition := range definitions {
		if definition.Name == name {
			return nil
		}
		candidates = append(candidates, definition.Name.String())
	}

	diagnostic := diag.Validation(fmt.Sprintf("unknown space %q", name)).WithSpan(span).WithFound(name.String()).WithExpected(candidates...)
	if suggestion, ok := diag.ClosestMatch(name.String(), candidates, diag.DefaultSuggestionDistance(name.String())); ok {
		diagnostic.WithSuggestion(fmt.Sprintf("did you mean %q?", suggestion))
	}
	return diagnostic
}

func finalizeExtends(rawOptions *t.ParseOptions, presets []t.Preset) (*t.Extends, error) {
	for i := range presets {
		if p.IsPresetEmpty(&presets[i]) {
			return nil, fmt.Errorf("spsc file: preset %q is empty", presets[i].String())
		}
	}

	return &t.Extends{
		Options: rawOptions,
		Presets: presets,
	}, nil
}
