// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package types

import (
	"fmt"
	"maps"
	"strconv"
)

const (
	// Represents an off state
	KeywordOff = "off"
	// Represents silence
	KeywordSilence = "silence"
	// Represents a comment
	KeywordComment = "#"
	// Represents an option
	KeywordOption = "@"
	// Represents a sample rate option
	KeywordOptionSampleRate = "samplerate"
	// Represents a volume option
	KeywordOptionVolume = "volume"
	// Represents an ambiance option
	KeywordOptionAmbiance = "ambiance"
	// Represents a music option
	KeywordOptionMusic = "music"
	// Represents a clip option
	KeywordOptionClip = "clip"
	// Represents an extends option
	KeywordOptionExtends = "extends"
	// Represents a custom waveform option
	KeywordOptionWaveform = "waveform"
	// Represents a custom transition option
	KeywordOptionTransition = "transition"
	// Represents a custom spatial path option
	KeywordOptionSpace = "space"
	// KeywordOptionSpeak defines a named speak post-processing config
	KeywordOptionSpeak = "speak"
	// Represents a waveform option
	KeywordWaveform = "waveform"
	// Represents a sine wave
	KeywordSine = "sine"
	// Represents a square wave
	KeywordSquare = "square"
	// Represents a triangle wave
	KeywordTriangle = "triangle"
	// Represents a sawtooth wave
	KeywordSawtooth = "sawtooth"
	// Represents a tone
	KeywordTone = "tone"
	// Represents a binaural tone
	KeywordBinaural = "binaural"
	// Represents the default binaural frequency ordering
	KeywordBinauralLeftRight = "left-right"
	// Represents reversed binaural frequency ordering
	KeywordBinauralRightLeft = "right-left"
	// Represents a monaural tone
	KeywordMonaural = "monaural"
	// Represents an isochronic tone
	KeywordIsochronic = "isochronic"
	// Represents a Harmonic Box X tone
	KeywordBox = "box"
	// Represents a standard isochronic tone
	KeywordIsochronicStandard = "standard"
	// Represents a short isochronic tone
	KeywordIsochronicShort = "short"
	KeywordIsochronicWide  = "wide"
	// Represents an amplitude
	KeywordAmplitude = "amplitude"
	// Represents the left channel
	KeywordLeft = "left"
	// Represents the right channel
	KeywordRight = "right"
	// Represents a noise
	KeywordNoise = "noise"
	// Represents a white noise
	KeywordWhite = "white"
	// Represents a pink noise
	KeywordPink = "pink"
	// Represents a brown noise
	KeywordBrown = "brown"
	// Represents a pan effect
	KeywordPan = "pan"
	// Represents an effect
	KeywordEffect = "effect"
	// Represents an ambiance sound
	KeywordAmbiance = "ambiance"
	// Represents a music sound
	KeywordMusic = "music"
	// KeywordSpeak is the keyword for text-to-speech tracks
	KeywordSpeak = "speak"
	// KeywordVoice selects the voice of a speak track
	KeywordVoice = "voice"
	// KeywordConfig selects the post-processing config of a speak track
	KeywordConfig = "config"
	// KeywordClip is the keyword for short scheduled audio clips
	KeywordClip = "clip"
	// KeywordDelay sets the seconds before a clip first plays
	KeywordDelay = "delay"
	// KeywordRepeat sets how many extra times a clip plays
	KeywordRepeat = "repeat"
	// KeywordEvery sets the seconds of silence between clip plays
	KeywordEvery = "every"
	// Represents a modulation effect
	KeywordModulation = "modulation"
	// Represents an intensity parameter
	KeywordIntensity = "intensity"
	// Represents an pure tone
	KeywordPure = "pure"
	// Represents a steady transition
	KeywordTransitionSteady = "steady"
	// Represents a ease-out transition
	KeywordTransitionEaseOut = "ease-out"
	// Represents an ease-in transition
	KeywordTransitionEaseIn = "ease-in"
	// Represents a smooth transition
	KeywordTransitionSmooth = "smooth"
	// Represents a from to copy preset
	KeywordFrom = "from"
	// Represents a track parameter
	KeywordTrack = "track"
	// Represents an "as" keyword
	KeywordAs = "as"
	// Represents a template preset
	KeywordTemplate = "template"
	// Represents a doppler effect
	KeywordDoppler = "doppler"
	// Represents a frequency shift effect
	KeywordShift = "shift"
	// Represents a centred Harmonic Box X style frequency split effect
	KeywordPrism = "prism"
	// Represents a smooth
	KeywordSmooth = "smooth"
	// Represents a spatial movement
	KeywordSpace = "space"
	// Represents a spatial movement speed
	KeywordSpeed = "speed"
	// Represents a wide circular path around the head
	KeywordSpaceOrbit = "orbit"
	// Represents a path that circles the head twice while rising and falling
	KeywordSpaceSpiral = "spiral"
	// Represents a figure-eight path crossing in front of the face
	KeywordSpaceEight = "eight"
	// Represents a close circular path around the head
	KeywordSpaceZen = "zen"
)

// ParseOptions stores raw option values parsed from text input
type ParseOptions struct {
	Values       map[string]string
	Ambiance     map[string]string
	Music        map[string]string
	Clip         map[string]string
	Extends      []string
	Waveforms    []WaveformDefinition
	Transitions  []TransitionDefinition
	Spaces       []SpaceDefinition
	SpeakConfigs []SpeechConfig
}

// NewParseOptions creates an empty ParseOptions instance
func NewParseOptions() *ParseOptions {
	return &ParseOptions{
		Values:    make(map[string]string),
		Ambiance:  make(map[string]string),
		Music:     make(map[string]string),
		Clip:      make(map[string]string),
		Extends:   []string{},
		Waveforms: []WaveformDefinition{},
	}
}

// Merge merges parsed option values into the current instance
func (po *ParseOptions) Merge(other *ParseOptions) {
	if po == nil || other == nil {
		return
	}

	if po.Values == nil {
		po.Values = make(map[string]string)
	}
	if po.Ambiance == nil {
		po.Ambiance = make(map[string]string)
	}
	if po.Music == nil {
		po.Music = make(map[string]string)
	}
	if po.Clip == nil {
		po.Clip = make(map[string]string)
	}
	if po.Extends == nil {
		po.Extends = []string{}
	}
	if po.Waveforms == nil {
		po.Waveforms = []WaveformDefinition{}
	}
	if po.Transitions == nil {
		po.Transitions = []TransitionDefinition{}
	}
	if po.Spaces == nil {
		po.Spaces = []SpaceDefinition{}
	}
	if po.SpeakConfigs == nil {
		po.SpeakConfigs = []SpeechConfig{}
	}

	maps.Copy(po.Values, other.Values)
	maps.Copy(po.Ambiance, other.Ambiance)
	maps.Copy(po.Music, other.Music)
	maps.Copy(po.Clip, other.Clip)
	po.Extends = append(po.Extends, other.Extends...)
	po.Waveforms = append(po.Waveforms, other.Waveforms...)
	po.Transitions = append(po.Transitions, other.Transitions...)
	po.Spaces = append(po.Spaces, other.Spaces...)
	po.SpeakConfigs = append(po.SpeakConfigs, other.SpeakConfigs...)
}

// Build converts parsed raw options into validated SequenceOptions
func (po *ParseOptions) Build() (*SequenceOptions, error) {
	options := &SequenceOptions{
		SampleRate: 44100,
		Volume:     100,
		Ambiance:   make(map[string]string),
		Music:      make(map[string]string),
		Clip:       make(map[string]string),
		Extends:    []string{},
	}

	if po == nil {
		return options, nil
	}

	if value, ok := po.Values[KeywordOptionSampleRate]; ok {
		sampleRate, err := strconv.Atoi(value)
		if err != nil {
			return nil, fmt.Errorf("invalid samplerate value %q", value)
		}
		options.SampleRate = sampleRate
	}

	if value, ok := po.Values[KeywordOptionVolume]; ok {
		volume, err := strconv.Atoi(value)
		if err != nil {
			return nil, fmt.Errorf("invalid volume value %q", value)
		}
		options.Volume = volume
	}

	maps.Copy(options.Ambiance, po.Ambiance)
	maps.Copy(options.Music, po.Music)
	maps.Copy(options.Clip, po.Clip)
	options.Extends = append(options.Extends, po.Extends...)

	if err := options.Validate(); err != nil {
		return nil, err
	}

	return options, nil
}
