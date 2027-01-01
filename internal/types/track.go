// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package types

import (
	"fmt"
	"strconv"
	"strings"
)

// TrackType represents the type of track/sound
type TrackType int

const (
	// Track is off
	TrackOff TrackType = iota
	// Track is silence
	TrackSilence
	// Track is a pure tone (no beat)
	TrackPureTone
	// Track is a binaural beat
	TrackBinauralBeat
	// Track is a monaural beat
	TrackMonauralBeat
	// Track is an isochronic beat
	TrackIsochronicBeat
	// Track is white noise
	TrackWhiteNoise
	// Track is pink noise
	TrackPinkNoise
	// Track is brown noise
	TrackBrownNoise
	// Track is a ambiance
	TrackAmbiance
	// Track is music
	TrackMusic
	// Track is a Harmonic Box X tone (two binaural pairs in harmonic formation)
	TrackHarmonicBox
	// Track is text-to-speech synthesized before rendering
	TrackSpeak
	// Track is a short audio clip scheduled from its period start
	TrackClip
)

// String returns the string representation of the TrackType
func (tr TrackType) String() string {
	switch tr {
	case TrackOff:
		return KeywordOff
	case TrackSilence:
		return KeywordSilence
	case TrackPureTone:
		return KeywordTone
	case TrackBinauralBeat:
		return KeywordBinaural
	case TrackMonauralBeat:
		return KeywordMonaural
	case TrackIsochronicBeat:
		return KeywordIsochronic
	case TrackWhiteNoise:
		return KeywordWhite
	case TrackPinkNoise:
		return KeywordPink
	case TrackBrownNoise:
		return KeywordBrown
	case TrackAmbiance:
		return KeywordAmbiance
	case TrackMusic:
		return KeywordMusic
	case TrackHarmonicBox:
		return KeywordBox
	case TrackSpeak:
		return KeywordSpeak
	case TrackClip:
		return KeywordClip
	default:
		return "unknown"
	}
}

// Track represents a track configuration
type Track struct {
	// Track type
	Type TrackType
	// Amplitude levels for the left and right channels (0-4096 for 0-100%).
	Amplitude [2]AmplitudeType
	// Carrier frequency
	Carrier float64
	// Resonance frequency
	Resonance float64
	// Tone-specific configuration; nil uses the default behavior.
	ToneModifier ToneModifier
	// Waveform shape
	Waveform WaveformName
	// Named audio source (Speech.Key for speak tracks)
	SourceName string
	// Text-to-speech settings (speak tracks only)
	Speech Speech
	// Playback schedule (clip tracks only)
	Schedule Schedule
	// Noise smooth (0-100, for 0-100%)
	NoiseSmooth float64
	// Effect configuration
	Effect Effect
	// Optional spatial movement
	Space Space
}

// Validate checks if the track configuration is valid
func (tr *Track) Validate() error {
	effect := &tr.Effect

	for channel, amplitude := range tr.Amplitude {
		if amplitude < 0 || amplitude > 4096 {
			return fmt.Errorf("%s amplitude must be between 0 and 100. Received: %.2f", channelName(channel), amplitude.ToPercent())
		}
	}
	if tr.Carrier < 0 {
		return fmt.Errorf("carrier frequency must be a positive number. Received: %.2f", tr.Carrier)
	}
	if tr.Resonance < 0 {
		return fmt.Errorf("resonance frequency must be a positive number. Received: %.2f", tr.Resonance)
	}
	if effect.Value < 0 {
		return fmt.Errorf("effect value must be greater than or equal to 0. Received: %.2f", effect.Value)
	}
	if effect.Intensity < 0 || effect.Intensity > 1.0 {
		return fmt.Errorf("intensity must be between 0 and 100. Received: %.2f", effect.Intensity.ToPercent())
	}
	if tr.Space.Speed < MinSpaceSpeed || tr.Space.Speed > MaxSpaceSpeed {
		return fmt.Errorf("space speed must be between 0 and 100. Received: %.2f", tr.Space.Speed)
	}
	if !tr.Space.Active() && tr.Space.Speed != 0 {
		return fmt.Errorf("space speed requires a space name")
	}
	if !effectSupportedByTrack(tr.Type, effect.Type) {
		return fmt.Errorf("effect %q is not supported by %s tracks", effect.Type.String(), tr.Type.String())
	}
	switch modifier := tr.ToneModifier.(type) {
	case nil:
	case BinauralModifier:
		if tr.Type != TrackBinauralBeat {
			return fmt.Errorf("binaural modifier is not supported by %s tracks", tr.Type.String())
		}
		if modifier.Mode != BinauralLeftRight && modifier.Mode != BinauralRightLeft {
			return fmt.Errorf("invalid binaural mode: %d", modifier.Mode)
		}
	case IsochronicModifier:
		if tr.Type != TrackIsochronicBeat {
			return fmt.Errorf("isochronic modifier is not supported by %s tracks", tr.Type.String())
		}
		if modifier.Mode != IsochronicStandard && modifier.Mode != IsochronicShort && modifier.Mode != IsochronicWide {
			return fmt.Errorf("invalid isochronic mode: %d", modifier.Mode)
		}
	default:
		return fmt.Errorf("unsupported tone modifier type: %T (use a modifier value)", modifier)
	}
	if err := tr.ValidateToneFrequencies(); err != nil {
		return err
	}
	switch tr.Type {
	case TrackWhiteNoise, TrackPinkNoise, TrackBrownNoise:
		if tr.NoiseSmooth < 0 || tr.NoiseSmooth > 100 {
			return fmt.Errorf("noise smooth must be between 0 and 100. Received: %.2f", tr.NoiseSmooth)
		}
	case TrackSpeak:
		if err := tr.Speech.Validate(); err != nil {
			return err
		}
		if err := tr.Schedule.Validate(); err != nil {
			return err
		}
	case TrackClip:
		if err := tr.Schedule.Validate(); err != nil {
			return err
		}
	}
	if tr.Type != TrackClip && tr.Type != TrackSpeak && !tr.Schedule.IsZero() {
		return fmt.Errorf("delay, repeat and every are only supported by %s and %s tracks", KeywordClip, KeywordSpeak)
	}

	return nil
}

// ValidateToneFrequencies checks the constraints shared by a tone’s oscillators.
func (tr Track) ValidateToneFrequencies() error {
	switch tr.Type {
	case TrackPureTone:
		if tr.Resonance != 0 {
			return fmt.Errorf("tone does not use beat/resonance (use binaural/monaural/isochronic). Received: %.2f", tr.Resonance)
		}
	case TrackBinauralBeat, TrackMonauralBeat:
		if tr.Resonance >= 2*tr.Carrier {
			return fmt.Errorf("binaural beat and monaural beat must be < 2*carrier (carrier - beat/2 must be > 0). Received beat: %.2f, carrier: %.2f", tr.Resonance, tr.Carrier)
		}
	case TrackHarmonicBox:
		if _, _, lowest, _ := HarmonicBoxFrequencies(tr.Carrier, tr.Resonance); lowest <= 0 {
			return fmt.Errorf("box beat must be < 0.4*carrier (carrier - 2.5*beat must be > 0). Received beat: %.2f, carrier: %.2f", tr.Resonance, tr.Carrier)
		}
	}
	return nil
}

func effectSupportedByTrack(trackType TrackType, effectType EffectType) bool {
	if effectType == EffectOff {
		return true
	}

	switch trackType {
	case TrackPureTone, TrackBinauralBeat, TrackMonauralBeat, TrackIsochronicBeat, TrackHarmonicBox:
		return effectType == EffectPan || effectType == EffectModulation || effectType == EffectDoppler || effectType == EffectShift || effectType == EffectPrism
	case TrackWhiteNoise, TrackPinkNoise, TrackBrownNoise:
		return effectType == EffectPan || effectType == EffectModulation || effectType == EffectShift || effectType == EffectPrism
	case TrackAmbiance, TrackMusic, TrackSpeak, TrackClip:
		return effectType == EffectPan || effectType == EffectModulation || effectType == EffectDoppler || effectType == EffectShift || effectType == EffectPrism
	default:
		return false
	}
}

func channelName(channel int) string {
	if channel == 0 {
		return "left"
	}
	return "right"
}

// String returns the string representation of the Track configuration
func (tr *Track) String() string {
	switch tr.Type {
	case TrackOff, TrackSilence:
		return "--"
	case TrackPureTone:
		if tr.Effect.Type == EffectOff {
			return fmt.Sprintf("%s %s %s %.2f%s %s %s %.2f %s %.2f", KeywordWaveform, tr.Waveform.String(), KeywordTone, tr.Carrier, tr.spaceString(), KeywordAmplitude, KeywordLeft, tr.Amplitude[0].ToPercent(), KeywordRight, tr.Amplitude[1].ToPercent())
		} else {
			return fmt.Sprintf("%s %s %s %.2f %s %s %.2f %s %.2f%s %s %s %.2f %s %.2f", KeywordWaveform, tr.Waveform.String(), KeywordTone, tr.Carrier, KeywordEffect, tr.Effect.Type.String(), tr.Effect.Value, KeywordIntensity, tr.Effect.Intensity.ToPercent(), tr.spaceString(), KeywordAmplitude, KeywordLeft, tr.Amplitude[0].ToPercent(), KeywordRight, tr.Amplitude[1].ToPercent())
		}
	case TrackBinauralBeat, TrackMonauralBeat, TrackIsochronicBeat, TrackHarmonicBox:
		if tr.Effect.Type == EffectOff {
			return fmt.Sprintf("%s %s %s %.2f %s %.2f%s %s %s %.2f %s %.2f", KeywordWaveform, tr.Waveform.String(), KeywordTone, tr.Carrier, tr.toneKindString(), tr.Resonance, tr.spaceString(), KeywordAmplitude, KeywordLeft, tr.Amplitude[0].ToPercent(), KeywordRight, tr.Amplitude[1].ToPercent())
		} else {
			return fmt.Sprintf("%s %s %s %.2f %s %.2f %s %s %.2f %s %.2f%s %s %s %.2f %s %.2f", KeywordWaveform, tr.Waveform.String(), KeywordTone, tr.Carrier, tr.toneKindString(), tr.Resonance, KeywordEffect, tr.Effect.Type.String(), tr.Effect.Value, KeywordIntensity, tr.Effect.Intensity.ToPercent(), tr.spaceString(), KeywordAmplitude, KeywordLeft, tr.Amplitude[0].ToPercent(), KeywordRight, tr.Amplitude[1].ToPercent())
		}
	case TrackWhiteNoise, TrackPinkNoise, TrackBrownNoise:
		if tr.Effect.Type == EffectOff {
			return fmt.Sprintf("%s %s %s %.2f%s %s %s %.2f %s %.2f", KeywordNoise, tr.Type.String(), KeywordSmooth, tr.NoiseSmooth, tr.spaceString(), KeywordAmplitude, KeywordLeft, tr.Amplitude[0].ToPercent(), KeywordRight, tr.Amplitude[1].ToPercent())
		} else {
			return fmt.Sprintf("%s %s %s %.2f %s %s %.2f %s %.2f%s %s %s %.2f %s %.2f", KeywordNoise, tr.Type.String(), KeywordSmooth, tr.NoiseSmooth, KeywordEffect, tr.Effect.Type.String(), tr.Effect.Value, KeywordIntensity, tr.Effect.Intensity.ToPercent(), tr.spaceString(), KeywordAmplitude, KeywordLeft, tr.Amplitude[0].ToPercent(), KeywordRight, tr.Amplitude[1].ToPercent())
		}
	case TrackAmbiance, TrackMusic:
		keyword := tr.Type.String()
		if tr.Effect.Type == EffectOff {
			return fmt.Sprintf("%s %s %s %s%s %s %s %.2f %s %.2f", KeywordWaveform, tr.Waveform.String(), keyword, tr.SourceName, tr.spaceString(), KeywordAmplitude, KeywordLeft, tr.Amplitude[0].ToPercent(), KeywordRight, tr.Amplitude[1].ToPercent())
		}
		return fmt.Sprintf("%s %s %s %s %s %s %.2f %s %.2f%s %s %s %.2f %s %.2f", KeywordWaveform, tr.Waveform.String(), keyword, tr.SourceName, KeywordEffect, tr.Effect.Type.String(), tr.Effect.Value, KeywordIntensity, tr.Effect.Intensity.ToPercent(), tr.spaceString(), KeywordAmplitude, KeywordLeft, tr.Amplitude[0].ToPercent(), KeywordRight, tr.Amplitude[1].ToPercent())
	case TrackClip:
		source := fmt.Sprintf("%s %s%s", KeywordClip, tr.SourceName, tr.Schedule.String())
		if tr.Effect.Type == EffectOff {
			return fmt.Sprintf("%s %s %s%s %s %s %.2f %s %.2f", KeywordWaveform, tr.Waveform.String(), source, tr.spaceString(), KeywordAmplitude, KeywordLeft, tr.Amplitude[0].ToPercent(), KeywordRight, tr.Amplitude[1].ToPercent())
		}
		return fmt.Sprintf("%s %s %s %s %s %.2f %s %.2f%s %s %s %.2f %s %.2f", KeywordWaveform, tr.Waveform.String(), source, KeywordEffect, tr.Effect.Type.String(), tr.Effect.Value, KeywordIntensity, tr.Effect.Intensity.ToPercent(), tr.spaceString(), KeywordAmplitude, KeywordLeft, tr.Amplitude[0].ToPercent(), KeywordRight, tr.Amplitude[1].ToPercent())
	case TrackSpeak:
		config := ""
		if tr.Speech.Config.Name != "" {
			config = fmt.Sprintf(" %s %s", KeywordConfig, tr.Speech.Config.Name)
		}
		source := fmt.Sprintf("%s%s %s%s %s %s", KeywordSpeak, config, QuoteSpeechText(tr.Speech.Text), tr.Schedule.String(), KeywordSpeed, strconv.FormatFloat(tr.Speech.EffectiveSpeed(), 'f', 2, 64))
		if tr.Speech.Voice != "" {
			source += fmt.Sprintf(" %s %s", KeywordVoice, QuoteSpeechText(tr.Speech.Voice))
		}
		if tr.Effect.Type == EffectOff {
			return fmt.Sprintf("%s %s %s%s %s %s %.2f %s %.2f", KeywordWaveform, tr.Waveform.String(), source, tr.spaceString(), KeywordAmplitude, KeywordLeft, tr.Amplitude[0].ToPercent(), KeywordRight, tr.Amplitude[1].ToPercent())
		}
		return fmt.Sprintf("%s %s %s %s %s %.2f %s %.2f%s %s %s %.2f %s %.2f", KeywordWaveform, tr.Waveform.String(), source, KeywordEffect, tr.Effect.Type.String(), tr.Effect.Value, KeywordIntensity, tr.Effect.Intensity.ToPercent(), tr.spaceString(), KeywordAmplitude, KeywordLeft, tr.Amplitude[0].ToPercent(), KeywordRight, tr.Amplitude[1].ToPercent())
	default:
		return " ???"
	}
}

// ShortString returns a compact string representation of the track configuration
func (tr *Track) ShortString() string {
	short := tr.shortStringWithoutSpace()
	if !tr.Space.Active() || !strings.HasSuffix(short, ")") {
		return short
	}
	return fmt.Sprintf("%s %s:%s %s:%.2f)", strings.TrimSuffix(short, ")"), KeywordSpace, tr.Space.Name.String(), KeywordSpeed, tr.Space.Speed)
}

// spaceString returns the source-language spatial movement suffix placed before amplitude.
func (tr *Track) spaceString() string {
	if !tr.Space.Active() {
		return ""
	}
	return fmt.Sprintf(" %s %s %s %.2f", KeywordSpace, tr.Space.Name.String(), KeywordSpeed, tr.Space.Speed)
}

func (tr *Track) shortStringWithoutSpace() string {
	switch tr.Type {
	case TrackOff, TrackSilence:
		return " -"
	case TrackPureTone:
		if tr.Effect.Type == EffectOff {
			return fmt.Sprintf(" (%s:%.2f %s:%.2f %s:%.2f)", KeywordTone, tr.Carrier, KeywordLeft, tr.Amplitude[0].ToPercent(), KeywordRight, tr.Amplitude[1].ToPercent())
		} else {
			return fmt.Sprintf(" (%s:%.2f %s:%.2f %s:%.2f %s:%.2f %s:%.2f)", KeywordTone, tr.Carrier, tr.Effect.Type.String(), tr.Effect.Value, KeywordIntensity, tr.Effect.Intensity.ToPercent(), KeywordLeft, tr.Amplitude[0].ToPercent(), KeywordRight, tr.Amplitude[1].ToPercent())
		}
	case TrackBinauralBeat, TrackMonauralBeat, TrackIsochronicBeat, TrackHarmonicBox:
		mode := tr.ToneModifierString()
		if mode == "" {
			mode = "none"
		}
		if tr.Effect.Type == EffectOff {
			return fmt.Sprintf(" (%s:%.2f %s:%.2f mode:%s %s:%.2f %s:%.2f)", KeywordTone, tr.Carrier, tr.Type.String(), tr.Resonance, mode, KeywordLeft, tr.Amplitude[0].ToPercent(), KeywordRight, tr.Amplitude[1].ToPercent())
		} else {
			return fmt.Sprintf(" (%s:%.2f %s:%.2f mode:%s %s:%.2f %s:%.2f %s:%.2f %s:%.2f)", KeywordTone, tr.Carrier, tr.Type.String(), tr.Resonance, mode, tr.Effect.Type.String(), tr.Effect.Value, KeywordIntensity, tr.Effect.Intensity.ToPercent(), KeywordLeft, tr.Amplitude[0].ToPercent(), KeywordRight, tr.Amplitude[1].ToPercent())
		}
	case TrackWhiteNoise, TrackPinkNoise, TrackBrownNoise:
		if tr.Effect.Type == EffectOff {
			return fmt.Sprintf(" (%s %s:%.2f %s:%.2f %s:%.2f)", tr.Type.String(), KeywordLeft, tr.Amplitude[0].ToPercent(), KeywordRight, tr.Amplitude[1].ToPercent(), KeywordSmooth, tr.NoiseSmooth)
		} else {
			return fmt.Sprintf(" (%s %s:%.2f %s:%.2f %s:%.2f %s:%.2f %s:%.2f)", tr.Type.String(), KeywordLeft, tr.Amplitude[0].ToPercent(), KeywordRight, tr.Amplitude[1].ToPercent(), KeywordSmooth, tr.NoiseSmooth, tr.Effect.Type.String(), tr.Effect.Value, KeywordIntensity, tr.Effect.Intensity.ToPercent())
		}
	case TrackAmbiance, TrackMusic, TrackClip:
		if tr.Effect.Type == EffectOff {
			return fmt.Sprintf(" (%s %s:%.2f %s:%.2f)", tr.SourceName, KeywordLeft, tr.Amplitude[0].ToPercent(), KeywordRight, tr.Amplitude[1].ToPercent())
		} else {
			return fmt.Sprintf(" (%s %s:%.2f %s:%.2f %s:%.2f %s:%.2f)", tr.SourceName, KeywordLeft, tr.Amplitude[0].ToPercent(), KeywordRight, tr.Amplitude[1].ToPercent(), tr.Effect.Type.String(), tr.Effect.Value, KeywordIntensity, tr.Effect.Intensity.ToPercent())
		}
	case TrackSpeak:
		label := fmt.Sprintf("%s:%s", KeywordSpeak, QuoteSpeechText(tr.Speech.ShortText()))
		if tr.Effect.Type == EffectOff {
			return fmt.Sprintf(" (%s %s:%.2f %s:%.2f)", label, KeywordLeft, tr.Amplitude[0].ToPercent(), KeywordRight, tr.Amplitude[1].ToPercent())
		}
		return fmt.Sprintf(" (%s %s:%.2f %s:%.2f %s:%.2f %s:%.2f)", label, KeywordLeft, tr.Amplitude[0].ToPercent(), KeywordRight, tr.Amplitude[1].ToPercent(), tr.Effect.Type.String(), tr.Effect.Value, KeywordIntensity, tr.Effect.Intensity.ToPercent())
	default:
		return " ???"
	}
}

func (tr Track) toneKindString() string {
	kind := tr.Type.String()
	if modifier := tr.ToneModifierString(); modifier != "" {
		kind += " " + modifier
	}
	return kind
}
