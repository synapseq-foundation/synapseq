// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package types

import (
	"strings"
	"testing"
)

func TestShiftEffectValidation(t *testing.T) {
	tests := []Track{
		{Type: TrackPureTone, Carrier: 300},
		{Type: TrackBinauralBeat, Carrier: 300, Resonance: 8},
		{Type: TrackMonauralBeat, Carrier: 300, Resonance: 8},
		{Type: TrackIsochronicBeat, Carrier: 300, Resonance: 8},
		{Type: TrackWhiteNoise},
		{Type: TrackPinkNoise},
		{Type: TrackBrownNoise},
		{Type: TrackAmbiance},
		{Type: TrackMusic},
	}
	for _, track := range tests {
		track.Effect = Effect{Type: EffectShift, Value: 10, Intensity: 0.25}
		if err := track.Validate(); err != nil {
			t.Fatalf("valid shift on %s: %v", track.Type.String(), err)
		}
	}
}

func TestPrismEffectValidation(t *testing.T) {
	for _, trackType := range []TrackType{TrackPureTone, TrackHarmonicBox, TrackPinkNoise, TrackAmbiance, TrackMusic} {
		track := Track{Type: trackType, Carrier: 300}
		if trackType == TrackHarmonicBox {
			track.Resonance = 8
		}
		track.Effect = Effect{Type: EffectPrism, Value: 8, Intensity: 0.5}
		if err := track.Validate(); err != nil {
			t.Fatalf("valid prism on %s: %v", trackType.String(), err)
		}
	}
	if EffectPrism.String() != KeywordPrism || EffectString(KeywordPrism) != EffectPrism {
		t.Fatal("prism effect string conversion is inconsistent")
	}
}

func TestShiftEffectString(t *testing.T) {
	if EffectShift.String() != KeywordShift || EffectString(KeywordShift) != EffectShift {
		t.Fatal("shift effect string conversion is inconsistent")
	}
}

func TestDopplerEffectTrackCompatibility(t *testing.T) {
	for _, trackType := range []TrackType{TrackPureTone, TrackBinauralBeat, TrackMonauralBeat, TrackIsochronicBeat, TrackAmbiance, TrackMusic} {
		track := Track{Type: trackType, Carrier: 300, Effect: Effect{Type: EffectDoppler, Value: 1, Intensity: 0.5}}
		if trackType == TrackBinauralBeat || trackType == TrackMonauralBeat || trackType == TrackIsochronicBeat {
			track.Resonance = 8
		}
		if err := track.Validate(); err != nil {
			t.Fatalf("valid doppler on %s: %v", trackType.String(), err)
		}
	}

	for _, trackType := range []TrackType{TrackWhiteNoise, TrackPinkNoise, TrackBrownNoise} {
		track := Track{Type: trackType, Effect: Effect{Type: EffectDoppler, Value: 1, Intensity: 0.5}}
		if err := track.Validate(); err == nil {
			t.Fatalf("expected doppler to be rejected on %s", trackType.String())
		}
	}
}

func TestTrackAmplitudeStringsAlwaysIncludeChannels(t *testing.T) {
	track := Track{
		Type:      TrackBinauralBeat,
		Carrier:   300,
		Resonance: 10,
		Amplitude: [2]AmplitudeType{
			AmplitudePercentToRawChannel(50),
			AmplitudePercentToRawChannel(25),
		},
		Waveform: WaveformSine,
	}

	if got, want := track.String(), "waveform sine tone 300.00 binaural left-right 10.00 amplitude left 50.00 right 25.00"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
	if got, want := track.ShortString(), " (tone:300.00 binaural:10.00 mode:left-right left:50.00 right:25.00)"; got != want {
		t.Fatalf("ShortString() = %q, want %q", got, want)
	}

	track.Amplitude = AmplitudePercentToRaw(50)
	if got, want := track.String(), "waveform sine tone 300.00 binaural left-right 10.00 amplitude left 50.00 right 50.00"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
	if got, want := track.ShortString(), " (tone:300.00 binaural:10.00 mode:left-right left:50.00 right:50.00)"; got != want {
		t.Fatalf("ShortString() = %q, want %q", got, want)
	}
}

func TestExternalTrackStringsAlwaysIncludeWaveform(t *testing.T) {
	tests := []struct {
		name  string
		track Track
		want  string
	}{
		{
			name: "ambiance default waveform",
			track: Track{
				Type:       TrackAmbiance,
				SourceName: "rain",
				Amplitude:  AmplitudePercentToRaw(25),
			},
			want: "waveform sine ambiance rain amplitude left 25.00 right 25.00",
		},
		{
			name: "music custom waveform with effect",
			track: Track{
				Type:       TrackMusic,
				SourceName: "drones",
				Waveform:   WaveformSquare,
				Amplitude:  AmplitudePercentToRaw(25),
				Effect: Effect{
					Type:      EffectModulation,
					Value:     2.5,
					Intensity: IntensityPercentToRaw(50),
				},
			},
			want: "waveform square music drones effect modulation 2.50 intensity 50.00 amplitude left 25.00 right 25.00",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.track.String(); got != test.want {
				t.Fatalf("String() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestIsochronicModifierValidation(t *testing.T) {
	for _, mode := range []IsochronicMode{IsochronicStandard, IsochronicShort, IsochronicWide} {
		tr := Track{Type: TrackIsochronicBeat, Carrier: 220, Resonance: 10, ToneModifier: IsochronicModifier{Mode: mode}}
		if err := tr.Validate(); err != nil {
			t.Fatal(err)
		}
		if tr.ToneModifierString() == "" {
			t.Fatal("missing mode")
		}
	}
	for _, tr := range []Track{
		{Type: TrackIsochronicBeat, ToneModifier: IsochronicModifier{Mode: 3}},
		{Type: TrackIsochronicBeat, ToneModifier: &IsochronicModifier{}},
		{Type: TrackMonauralBeat, Carrier: 220, ToneModifier: IsochronicModifier{}},
	} {
		if tr.Validate() == nil {
			t.Fatal("invalid modifier accepted")
		}
	}
}

func TestIsochronicModeStrings(t *testing.T) {
	for _, mode := range []IsochronicMode{IsochronicStandard, IsochronicShort, IsochronicWide} {
		tr := Track{Type: TrackIsochronicBeat, Carrier: 220, Resonance: 10, ToneModifier: IsochronicModifier{Mode: mode}}
		keyword := tr.ToneModifierString()
		if got, want := tr.String(), "waveform sine tone 220.00 isochronic "+keyword+" 10.00 amplitude left 0.00 right 0.00"; got != want {
			t.Fatalf("got %q want %q", got, want)
		}
		if got, want := tr.ShortString(), " (tone:220.00 isochronic:10.00 mode:"+keyword+" left:0.00 right:0.00)"; got != want {
			t.Fatalf("got %q want %q", got, want)
		}
	}
}

func TestHarmonicBoxFrequencies(t *testing.T) {
	a, b, c, d := HarmonicBoxFrequencies(180, 10)
	if a != 185 || b != 175 || c != 155 || d != 165 {
		t.Fatalf("unexpected harmonic box frequencies: got %v %v %v %v, want 185 175 155 165", a, b, c, d)
	}
	beats := map[string]float64{"A-B": a - b, "D-C": d - c, "A-C": a - c, "B-D": b - d, "A-D": a - d, "B-C": b - c}
	want := map[string]float64{"A-B": 10, "D-C": 10, "A-C": 30, "B-D": 10, "A-D": 20, "B-C": 20}
	for name, beat := range beats {
		if beat != want[name] {
			t.Fatalf("unexpected %s beat: got %v, want %v", name, beat, want[name])
		}
	}
}

func TestHarmonicBoxValidation(t *testing.T) {
	valid := Track{Type: TrackHarmonicBox, Carrier: 300, Resonance: 10, Effect: Effect{Type: EffectDoppler, Value: 1, Intensity: 0.5}}
	if err := valid.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, tr := range []Track{
		{Type: TrackHarmonicBox, Carrier: 100, Resonance: 40},
		{Type: TrackHarmonicBox, Carrier: 100, Resonance: 50},
		{Type: TrackHarmonicBox, Carrier: 300, Resonance: 10, ToneModifier: BinauralModifier{}},
	} {
		if tr.Validate() == nil {
			t.Fatalf("invalid harmonic box accepted: %+v", tr)
		}
	}
	if got := valid.String(); !strings.Contains(got, "tone 300.00 box 10.00") {
		t.Fatalf("unexpected harmonic box string: %q", got)
	}
}
