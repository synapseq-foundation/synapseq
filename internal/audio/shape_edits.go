// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package audio

import (
	"fmt"
	"slices"

	wt "github.com/synapseq-foundation/synapseq/v4/internal/audio/wavetable"
	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

// Shape describes the numeric coordinates of a custom waveform or spatial path.
type Shape struct {
	Waveform []float64
	Space    []t.SpacePoint
}

type shapeEdit struct {
	Shape
	table      []int
	spaceDirty bool
}

func (edits *TrackEdits) Shape(period, channel int) (Shape, error) {
	edits.mu.Lock()
	defer edits.mu.Unlock()
	shape, err := edits.shape(period, channel)
	return Shape{slices.Clone(shape.Waveform), slices.Clone(shape.Space)}, err
}

func (edits *TrackEdits) shape(period, channel int) (Shape, error) {
	if !edits.ready || edits.closed || period != edits.period || !validChannelNumber(channel) {
		return Shape{}, ErrTrackUnavailable
	}
	index := channel - 1
	current := edits.tracks[index]
	if current.Channel == 0 || current.Crossfade {
		return Shape{}, ErrTrackUnavailable
	}
	state := edits.states[index]
	shape := edits.shapes[index].Shape
	if state.waveformStart != state.waveformEnd {
		shape.Waveform = nil
	} else if shape.Waveform == nil {
		shape.Waveform = edits.wavePoints[current.Track.Waveform]
	}
	if state.spaceStart.Name != state.spaceEnd.Name {
		shape.Space = nil
	} else if shape.Space == nil {
		shape.Space = edits.spacePoints[current.Track.Space.Name]
	}
	return shape, nil
}

// StepShape adjusts one point by 1%. axis -1 selects the waveform; 0..2 select X/Y/Z.
func (edits *TrackEdits) StepShape(period, channel, point, axis, step int) error {
	edits.mu.Lock()
	defer edits.mu.Unlock()
	shape, err := edits.shape(period, channel)
	if err != nil {
		return err
	}
	if step != -1 && step != 1 {
		return fmt.Errorf("invalid point adjustment")
	}
	update := func(value float64) float64 { return min(1, max(-1, value+float64(step)/100)) }
	edit := &edits.shapes[channel-1]
	switch {
	case axis == -1 && point >= 0 && point < len(shape.Waveform):
		edit.Waveform = slices.Clone(shape.Waveform)
		edit.Waveform[point] = update(edit.Waveform[point])
		edit.table = wt.CompilePoints(edit.Waveform)
	case axis >= 0 && axis < 3 && point >= 0 && point < len(shape.Space):
		edit.Space = slices.Clone(shape.Space)
		coords := [...]*float64{&edit.Space[point].X, &edit.Space[point].Y, &edit.Space[point].Z}
		*coords[axis] = update(*coords[axis])
		edit.spaceDirty = true
	default:
		return fmt.Errorf("point is unavailable")
	}
	return nil
}

func (edits *TrackEdits) applyShape(index int, state *planChannelState) {
	edit := &edits.shapes[index]
	renderer := edits.renderer
	if renderer == nil {
		return
	}
	if edit.table != nil && state.waveformStart == state.waveformEnd {
		id := edits.waveSlot + index
		renderer.waveTables[id] = edit.table
		state.waveformStart, state.waveformEnd = wt.ID(id), wt.ID(id)
	}
	if edit.Space != nil && state.spaceStart.Name == state.spaceEnd.Name {
		name := t.SpaceName(fmt.Sprintf(" live:%d", index))
		if edit.spaceDirty {
			renderer.spaceProcessor.SetLivePath(name, edit.Space)
			edit.spaceDirty = false
		}
		state.spaceStart.Name, state.spaceEnd.Name = name, name
	}
}
