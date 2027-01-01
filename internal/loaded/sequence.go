// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package loaded

import (
	"fmt"
	"maps"
	"time"

	"github.com/synapseq-foundation/synapseq/v4/internal/dump"
	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

// Comments returns a defensive copy of sequence comments.
func (lc *Context) Comments() []string {
	if lc.sequence == nil || len(lc.sequence.Comments) == 0 {
		return []string{}
	}

	comments := make([]string, len(lc.sequence.Comments))
	copy(comments, lc.sequence.Comments)

	return comments
}

// SampleRate returns the sample rate from the loaded sequence options.
func (lc *Context) SampleRate() int {
	if lc.sequence == nil || lc.sequence.Options == nil {
		return 0
	}

	return lc.sequence.Options.SampleRate
}

// Extends returns a defensive copy of extends list.
func (lc *Context) Extends() []string {
	if lc.sequence == nil || lc.sequence.Options == nil || len(lc.sequence.Options.Extends) == 0 {
		return []string{}
	}

	extends := make([]string, len(lc.sequence.Options.Extends))
	copy(extends, lc.sequence.Options.Extends)

	return extends
}

// Volume returns the volume from the loaded sequence options.
func (lc *Context) Volume() int {
	if lc.sequence == nil || lc.sequence.Options == nil {
		return 0
	}

	return lc.sequence.Options.Volume
}

// Ambiance returns a defensive copy of ambiance map.
func (lc *Context) Ambiance() map[string]string {
	if lc.sequence == nil || lc.sequence.Options == nil || len(lc.sequence.Options.Ambiance) == 0 {
		return map[string]string{}
	}

	ambiance := make(map[string]string, len(lc.sequence.Options.Ambiance))
	maps.Copy(ambiance, lc.sequence.Options.Ambiance)

	return ambiance
}

// Music returns a defensive copy of music map.
func (lc *Context) Music() map[string]string {
	if lc.sequence == nil || lc.sequence.Options == nil || len(lc.sequence.Options.Music) == 0 {
		return map[string]string{}
	}

	music := make(map[string]string, len(lc.sequence.Options.Music))
	maps.Copy(music, lc.sequence.Options.Music)

	return music
}

// Presets returns a defensive copy of sequence presets.
func (lc *Context) Presets() []Preset {
	if lc.sequence == nil || len(lc.sequence.Presets) == 0 {
		return []Preset{}
	}

	presets := make([]Preset, 0, len(lc.sequence.Presets))

	for _, p := range lc.sequence.Presets {
		tracks := make([]Track, 0, len(p.Track))

		for i, tr := range p.Track {
			if tr.Type == t.TrackOff || tr.Type == t.TrackSilence {
				continue
			}

			tracks = append(tracks, Track{
				Index:     i + 1,
				Waveform:  tr.Waveform.String(),
				Type:      tr.Type.String(),
				Carrier:   tr.Carrier,
				Resonance: tr.Resonance,
				Amplitude: [2]float64{
					tr.Amplitude[0].ToPercent(),
					tr.Amplitude[1].ToPercent(),
				},
				SourceName:  tr.SourceName,
				NoiseSmooth: tr.NoiseSmooth,
				Effect: Effect{
					Type:      tr.Effect.Type.String(),
					Value:     tr.Effect.Value,
					Intensity: tr.Effect.Intensity.ToPercent(),
				},
				Space: Space{
					Name:  tr.Space.Name.String(),
					Speed: tr.Space.Speed,
				},
				Line: tr.String(),
			})
		}

		if len(tracks) == 0 {
			continue
		}

		presets = append(presets, Preset{
			Name:   p.String(),
			Tracks: tracks,
		})
	}

	return presets
}

// Timeline returns a defensive summary copy of sequence timeline entries.
func (lc *Context) Timeline() []TimelineEntry {
	if lc.sequence == nil || len(lc.sequence.Periods) == 0 {
		return []TimelineEntry{}
	}

	timeline := make([]TimelineEntry, 0, len(lc.sequence.Periods))

	for _, p := range lc.sequence.Periods {
		line := fmt.Sprintf(
			"%s %s %s %d",
			p.TimeString(),
			p.PresetName,
			p.TransitionString(),
			p.Steps,
		)

		timeline = append(timeline, TimelineEntry{
			Timestamp:  p.TimeString(),
			PresetName: p.PresetName,
			Transition: p.TransitionString(),
			Steps:      p.Steps,
			Line:       line,
		})
	}

	return timeline
}

// Duration returns the duration of the sequence in seconds.
func (lc *Context) Duration() time.Duration {
	if lc.sequence == nil || len(lc.sequence.Periods) == 0 {
		return 0
	}

	tim := lc.sequence.Periods[len(lc.sequence.Periods)-1].Time
	return time.Duration(tim) * time.Millisecond
}

// RawContent returns a defensive copy of raw content.
func (lc *Context) RawContent() []byte {
	if lc.sequence == nil || len(lc.sequence.RawContent) == 0 {
		return []byte{}
	}

	raw := make([]byte, len(lc.sequence.RawContent))
	copy(raw, lc.sequence.RawContent)

	return raw
}

// JSON returns an indented JSON representation of the loaded sequence.
func (lc *Context) JSON() ([]byte, error) {
	if lc.sequence == nil {
		return nil, fmt.Errorf("sequence is nil")
	}

	return dump.JSON(lc.sequence)
}
