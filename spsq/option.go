// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package spsq

import (
	"strconv"

	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

// SampleRate sets the sample rate for the sequence.
func (b *Builder) SampleRate(sampleRate int) *Builder {
	b.options[t.KeywordOptionSampleRate] = strconv.Itoa(sampleRate)
	return b
}

// Volume sets the volume for the sequence.
func (b *Builder) Volume(volume int) *Builder {
	b.options[t.KeywordOptionVolume] = strconv.Itoa(volume)
	return b
}

// Ambiance registers an ambiance source for the sequence.
func (b *Builder) Ambiance(name, path string) *Builder {
	b.ambiance = append(b.ambiance, ambianceOption{name: name, path: path})
	return b
}

// Music registers a music source for the sequence.
func (b *Builder) Music(name, path string) *Builder {
	b.music = append(b.music, sourceOption{name: name, path: path})
	return b
}

// Clip registers a clip source for the sequence. Clip files are limited to
// 10 MB; a path without extension resolves to .mp3 first, then .wav.
func (b *Builder) Clip(name, path string) *Builder {
	b.clips = append(b.clips, sourceOption{name: name, path: path})
	return b
}

// Waveform registers a custom waveform for the sequence.
func (b *Builder) Waveform(name string, points ...float64) *Builder {
	b.waveforms = append(b.waveforms, waveformOption{
		name:   name,
		points: append([]float64{}, points...),
	})
	return b
}

// Transition registers a custom timeline transition for the sequence.
func (b *Builder) Transition(name string, points ...float64) *Builder {
	b.transitions = append(b.transitions, transitionOption{
		name:   name,
		points: append([]float64{}, points...),
	})
	return b
}

// Space registers a custom spatial path for the sequence. Points are
// consecutive x y z values from -100 to 100: x runs left to right, y back to
// front, and z below to above.
func (b *Builder) Space(name string, points ...float64) *Builder {
	b.spaces = append(b.spaces, spaceOption{
		name:   name,
		points: append([]float64{}, points...),
	})
	return b
}

// SpeakConfig registers a named speak post-processing config, used with
// Preset.SpeakConfig. warmth, softness, deesser and compression range from 0
// to 100, pitch from -6 to 6 semitones, and fade from 0 to 5 seconds;
// normalize scales the peak to about -1 dBFS. The names none, soft, warm,
// calm and deep are built in.
func (b *Builder) SpeakConfig(name string, warmth, softness, deesser, pitch, compression, fade float64, normalize bool) *Builder {
	b.speak = append(b.speak, t.SpeechConfig{
		Name:        name,
		Warmth:      warmth,
		Softness:    softness,
		DeEsser:     deesser,
		Pitch:       pitch,
		Compression: compression,
		Fade:        fade,
		Normalize:   normalize,
	})
	return b
}

func formatWaveformPoint(point float64) string {
	return strconv.FormatFloat(point, 'f', -1, 64)
}
