// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package audio

import (
	"strings"
	"testing"

	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

func renderSpaceTrack(ts *testing.T, track t.Track, spaces []t.SpaceDefinition) []int {
	ts.Helper()
	var start, end t.Period
	start.TrackStart[0] = track
	start.TrackEnd[0] = track
	end.Time = 1000

	renderer, err := NewAudioRenderer([]t.Period{start, end}, &AudioRendererOptions{
		SampleRate: 44100,
		Volume:     100,
		Ambiance:   map[string]string{},
		Music:      map[string]string{},
		Spaces:     spaces,
	})
	if err != nil {
		ts.Fatalf("NewAudioRenderer error: %v", err)
	}

	var samples []int
	if err := renderer.Render(func(chunk []int) error {
		samples = append(samples, chunk...)
		return nil
	}); err != nil {
		ts.Fatalf("Render error: %v", err)
	}
	return samples
}

func TestAudioRendererSpaceSeparatesEars(ts *testing.T) {
	tone := t.Track{Type: t.TrackPureTone, Carrier: 1000, Waveform: t.WaveformSine, Amplitude: t.AmplitudePercentToRaw(20)}
	moving := tone
	moving.Space = t.Space{Name: "right", Speed: 0}
	spaces := []t.SpaceDefinition{{Name: "right", Points: []t.SpacePoint{{X: 1}, {X: 1}}}}

	dry := renderSpaceTrack(ts, tone, nil)
	wet := renderSpaceTrack(ts, moving, spaces)

	energy := func(samples []int, ear int) float64 {
		total := 0.0
		for index := ear; index < len(samples); index += 2 {
			total += float64(samples[index]) * float64(samples[index])
		}
		return total
	}
	for index := 0; index < len(dry); index += 2 {
		if dry[index] != dry[index+1] {
			ts.Fatalf("expected a centred dry tone, got %d and %d at %d", dry[index], dry[index+1], index)
		}
	}
	if left, right := energy(wet, 0), energy(wet, 1); right <= 2*left {
		ts.Fatalf("expected a tone placed on the right to favour the right ear, got left=%g right=%g", left, right)
	}
}

func TestNewAudioRendererRejectsUnknownSpace(ts *testing.T) {
	var start, end t.Period
	start.TrackStart[0] = t.Track{Type: t.TrackPinkNoise, Space: t.Space{Name: "missing"}}
	start.TrackEnd[0] = start.TrackStart[0]
	end.Time = 1000

	_, err := NewAudioRenderer([]t.Period{start, end}, &AudioRendererOptions{
		SampleRate: 44100,
		Volume:     100,
		Ambiance:   map[string]string{},
		Music:      map[string]string{},
	})
	if err == nil || !strings.Contains(err.Error(), `unknown space "missing"`) {
		ts.Fatalf("expected unknown space error, got %v", err)
	}
}
