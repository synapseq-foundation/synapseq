// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package loaded

import (
	"fmt"
	"io"

	"github.com/synapseq-foundation/synapseq/v4/internal/audio"

	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

// NewRenderer builds an independent renderer from the loaded sequence.
func NewRenderer(lc *Context) (*audio.AudioRenderer, error) {
	sequence, err := lc.renderableSequence()
	if err != nil {
		return nil, err
	}

	renderer, err := audio.NewAudioRenderer(sequence.Periods, lc.buildAudioRendererOptions(sequence))
	if err != nil {
		return nil, err
	}

	return renderer, nil
}

func (lc *Context) renderableSequence() (*t.Sequence, error) {
	if lc == nil || lc.sequence == nil {
		return nil, fmt.Errorf("sequence is nil")
	}
	if lc.sequence.Options == nil {
		return nil, fmt.Errorf("sequence options are nil")
	}

	return lc.sequence, nil
}

func (lc *Context) buildAudioRendererOptions(sequence *t.Sequence) *audio.AudioRendererOptions {
	return &audio.AudioRendererOptions{
		SampleRate:       sequence.Options.SampleRate,
		Volume:           sequence.Options.Volume,
		Ambiance:         sequence.Options.Ambiance,
		Music:            sequence.Options.Music,
		Clip:             sequence.Options.Clip,
		StatusOutput:     lc.options.Output,
		Colors:           lc.options.Colors,
		Progress:         lc.options.Progress,
		PlaybackControls: lc.options.Controls,
		Waveforms:        sequence.Waveforms,
		Transitions:      sequence.Transitions,
		Spaces:           sequence.Spaces,
	}
}

// WAV generates the WAV file from the loaded sequence.
func (lc *Context) WAV(outputFile string) error {
	if outputFile == "" {
		return fmt.Errorf("output file cannot be empty")
	}

	renderer, err := NewRenderer(lc)
	if err != nil {
		return err
	}

	if err = renderer.RenderWav(outputFile); err != nil {
		return err
	}

	return nil
}

// Stream generates the raw audio stream from the loaded sequence.
func (lc *Context) Stream(data io.Writer) error {
	renderer, err := NewRenderer(lc)
	if err != nil {
		return err
	}

	err = renderer.RenderRaw(data)
	if err != nil {
		return err
	}

	return nil
}
