// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package audio

import (
	"testing"

	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

func TestLiveShapeStaysLocalToTrack(tst *testing.T) {
	track := t.Track{Type: t.TrackPureTone, Carrier: 100, Waveform: "custom", Space: t.Space{Name: "path", Speed: 10}}
	period := t.Period{}
	for i := 0; i < 2; i++ {
		period.TrackStart[i], period.TrackEnd[i] = track, track
	}
	points := []float64{-.5, .5}
	path := []t.SpacePoint{{X: -.5}, {X: .5}}
	renderer, err := NewAudioRenderer([]t.Period{period, {Time: 1000}}, &AudioRendererOptions{
		SampleRate: 44100, Waveforms: []t.WaveformDefinition{{Name: "custom", Points: points}},
		Spaces: []t.SpaceDefinition{{Name: "path", Points: path}},
	})
	if err != nil {
		tst.Fatal(err)
	}
	edits := renderer.EnableTrackEdits()
	original := renderer.plan.cueWithEdits(0, 0, edits)
	if err := edits.StepShape(0, 1, 0, -1, 1); err != nil {
		tst.Fatal(err)
	}
	if err := edits.StepShape(0, 1, 0, 0, 1); err != nil {
		tst.Fatal(err)
	}
	cue := renderer.plan.cueWithEdits(0, 20, edits)
	if cue.Channels[0].WaveformStart == original.Channels[0].WaveformStart ||
		cue.Channels[0].SpaceStart.Name == "path" ||
		cue.Channels[1].WaveformStart != original.Channels[1].WaveformStart ||
		cue.Channels[1].SpaceStart.Name != "path" {
		tst.Fatal("shape override was not isolated")
	}
	if points[0] != -.5 || path[0].X != -.5 {
		tst.Fatal("shared definitions were altered")
	}
}
