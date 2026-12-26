// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package types

import (
	"strings"
	"testing"
)

func TestTrackStringIncludesSpaceBeforeAmplitude(ts *testing.T) {
	space := Space{Name: SpaceOrbit, Speed: 3.5}
	tracks := []Track{
		{Type: TrackPureTone, Carrier: 300, Waveform: WaveformSine, Amplitude: AmplitudePercentToRaw(10), Space: space},
		{Type: TrackBinauralBeat, Carrier: 300, Resonance: 10, Waveform: WaveformSine, Amplitude: AmplitudePercentToRaw(10), Effect: Effect{Type: EffectModulation, Value: 2, Intensity: IntensityPercentToRaw(40)}, Space: space},
		{Type: TrackPinkNoise, NoiseSmooth: 20, Amplitude: AmplitudePercentToRaw(10), Space: space},
		{Type: TrackAmbiance, SourceName: "rain", Waveform: WaveformSine, Amplitude: AmplitudePercentToRaw(10), Space: space},
		{Type: TrackMusic, SourceName: "calm", Waveform: WaveformSine, Amplitude: AmplitudePercentToRaw(10), Effect: Effect{Type: EffectPan, Value: 1, Intensity: IntensityPercentToRaw(10)}, Space: space},
	}
	for _, track := range tracks {
		line := track.String()
		if !strings.Contains(line, " space orbit speed 3.50 amplitude left") {
			ts.Fatalf("expected space before amplitude in %q", line)
		}
		if short := track.ShortString(); !strings.HasSuffix(short, " space:orbit speed:3.50)") {
			ts.Fatalf("expected space in short string %q", short)
		}
	}

	plain := Track{Type: TrackPinkNoise, Amplitude: AmplitudePercentToRaw(10)}
	if strings.Contains(plain.String(), KeywordSpace) || strings.Contains(plain.ShortString(), KeywordSpace) {
		ts.Fatalf("expected no space in %q / %q", plain.String(), plain.ShortString())
	}
}

func TestTrackValidateSpace(ts *testing.T) {
	tests := []struct {
		space Space
		valid bool
	}{
		{Space{}, true},
		{Space{Name: SpaceOrbit, Speed: 0}, true},
		{Space{Name: SpaceOrbit, Speed: 100}, true},
		{Space{Name: SpaceOrbit, Speed: -0.1}, false},
		{Space{Name: SpaceOrbit, Speed: 100.1}, false},
		{Space{Speed: 10}, false},
	}
	for _, test := range tests {
		track := Track{Type: TrackPinkNoise, Amplitude: AmplitudePercentToRaw(10), Space: test.space}
		if err := track.Validate(); (err == nil) != test.valid {
			ts.Errorf("space %+v: valid=%v, err=%v", test.space, test.valid, err)
		}
	}
}

func TestBuiltinSpaces(ts *testing.T) {
	names := BuiltinSpaceNames()
	definitions := BuiltinSpaceDefinitions()
	if len(names) != 4 || len(definitions) != 4 {
		ts.Fatalf("expected four built-in spaces, got %v", names)
	}
	for index, definition := range definitions {
		if definition.Name.String() != names[index] || !IsBuiltinSpaceName(strings.ToUpper(names[index])) {
			ts.Fatalf("unexpected built-in %q", definition.Name)
		}
	}
	if IsBuiltinSpaceName("drift") {
		ts.Fatal("drift must not be a built-in space")
	}
	if NormalizeSpacePoint(-100) != -1 || DenormalizeSpacePoint(0.5) != 50 {
		ts.Fatal("unexpected space point normalization")
	}
}
