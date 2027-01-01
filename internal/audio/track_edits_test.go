// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package audio

import (
	"errors"
	"math"
	"slices"
	"sync"
	"testing"

	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

func TestTrackEditsPreserveOriginalCrossfade(tst *testing.T) {
	const rate = 48000
	tone := t.Track{Type: t.TrackPureTone, Carrier: 200, Amplitude: [2]t.AmplitudeType{1024, 1024}}
	var start, next t.Period
	start.TrackStart[0], start.TrackEnd[0] = tone, tone
	start.TrackStart[1], start.TrackEnd[1] = tone, tone
	start.CrossfadeOut[0] = t.TrackCrossfade{Active: true, Track: tone}
	next.Time = 60000
	next.TrackStart[0], next.TrackEnd[0] = tone, tone
	next.TrackStart[1], next.TrackEnd[1] = tone, tone

	plan := compileRenderPlan([]t.Period{start, next, {Time: 61000}}, rate)
	edits := &TrackEdits{plan: &plan}
	plan.cueWithEdits(0, 0, edits)
	for channel := 1; channel <= 2; channel++ {
		if err := edits.Set(0, channel, AmplitudeLeft, 75); err != nil {
			tst.Fatal(err)
		}
	}

	cue := plan.cueWithEdits(0, 1000, edits)
	if cue.Channels[0].Amplitude != [2]int{3072, 1024} {
		tst.Fatalf("edited amplitude: %v", cue.Channels[0].Amplitude)
	}

	fade := plan.cueWithEdits(0, 45000, edits)
	original := plan.cue(0, 45000)
	if fade.Channels[0].Amplitude != original.Channels[0].Amplitude || fade.Channels[1].Amplitude[0] != 3072 {
		tst.Fatalf("fade changed or other channel lost its edit: %+v", fade.Channels[:2])
	}
	if err := edits.Set(0, 1, AmplitudeRight, 50); !errors.Is(err, ErrTrackUnavailable) {
		tst.Fatalf("crossfade edit error: %v", err)
	}
	if err := edits.Set(0, 2, AmplitudeRight, 50); err != nil {
		tst.Fatal(err)
	}

	nextCue := plan.cueWithEdits(1, 60000, edits)
	if nextCue.Channels[0].Amplitude != [2]int{1024, 1024} || nextCue.Channels[1].Amplitude != [2]int{3072, 2048} {
		tst.Fatal("crossfade offset survived or compatible channel lost its offset")
	}
	if err := edits.Set(0, 2, AmplitudeLeft, 80); !errors.Is(err, ErrTrackUnavailable) {
		tst.Fatalf("stale edit error: %v", err)
	}
}

func TestEditableTrackParameterFamilies(tst *testing.T) {
	for _, test := range []struct {
		kind t.TrackType
		want []TrackParameter
	}{
		{t.TrackPureTone, []TrackParameter{CarrierFrequency}},
		{t.TrackBinauralBeat, []TrackParameter{CarrierFrequency, BeatFrequency}},
		{t.TrackMonauralBeat, []TrackParameter{CarrierFrequency, BeatFrequency}},
		{t.TrackIsochronicBeat, []TrackParameter{CarrierFrequency, BeatFrequency}},
		{t.TrackHarmonicBox, []TrackParameter{CarrierFrequency, BeatFrequency}},
		{t.TrackWhiteNoise, []TrackParameter{NoiseSmooth}},
		{t.TrackPinkNoise, []TrackParameter{NoiseSmooth}},
		{t.TrackBrownNoise, []TrackParameter{NoiseSmooth}},
		{t.TrackAmbiance, nil},
		{t.TrackMusic, nil},
		{t.TrackSpeak, nil},
		{t.TrackClip, nil},
	} {
		tst.Run(test.kind.String(), func(tst *testing.T) {
			track := EditableTrack{Track: t.Track{
				Type: test.kind, Space: t.Space{Name: "orbit"}, Effect: t.Effect{Type: t.EffectPan},
			}}
			var got []TrackParameter
			for param := AmplitudeLeft; param < parameterCount; param++ {
				if _, ok := track.Value(param); ok {
					got = append(got, param)
				}
			}
			want := append([]TrackParameter{AmplitudeLeft, AmplitudeRight}, test.want...)
			want = append(want, EffectValue, EffectIntensity, SpaceSpeed)
			if test.kind == t.TrackSpeak || test.kind == t.TrackClip {
				want = append(want, ScheduleDelay, ScheduleEvery, ScheduleRepeat)
			}
			if test.kind == t.TrackSpeak {
				want = append(want, SpeechSpeed)
			}
			if !slices.Equal(got, want) {
				tst.Fatalf("parameters = %v, want %v", got, want)
			}
		})
	}
}

func TestTrackEditsFollowTransitionAndReset(tst *testing.T) {
	start := t.Track{Type: t.TrackBinauralBeat, Carrier: 100, Resonance: 10}
	end := t.Track{Type: t.TrackBinauralBeat, Carrier: 120, Resonance: 180}
	var period t.Period
	period.TrackStart[0], period.TrackEnd[0] = start, end
	plan := compileRenderPlan([]t.Period{period, {Time: 30000}}, 48000)
	edits := &TrackEdits{plan: &plan}
	plan.cueWithEdits(0, 0, edits)
	for _, test := range []struct {
		param TrackParameter
		value float64
	}{
		{CarrierFrequency, 3}, {CarrierFrequency, math.Inf(1)},
		{CarrierFrequency, math.MaxFloat64}, {AmplitudeLeft, 101},
		{NoiseSmooth, 1}, {AmplitudeLeft, math.NaN()},
	} {
		if err := edits.Set(0, 1, test.param, test.value); err == nil {
			tst.Errorf("parameter %v accepted value %v", test.param, test.value)
		}
	}
	if err := edits.Set(0, 1, CarrierFrequency, 95); err != nil {
		tst.Fatal(err)
	}
	cue := plan.cueWithEdits(0, 15000, edits)
	if cue.Channels[0].Track.Carrier != 105 {
		tst.Fatal("offset did not follow the transition")
	}
	if err := edits.Reset(0, 1, CarrierFrequency); err != nil {
		tst.Fatal(err)
	}
	cue = plan.cueWithEdits(0, 15000, edits)
	if cue.Channels[0].Track.Carrier != 110 {
		tst.Fatal("reset did not restore the sequence")
	}
}

func TestTrackEditsApplyToNextPCMBlock(tst *testing.T) {
	track := t.Track{Type: t.TrackPureTone, Carrier: 200, Amplitude: [2]t.AmplitudeType{512, 0}}
	var period t.Period
	period.TrackStart[0], period.TrackEnd[0] = track, track
	periods := []t.Period{period, {Time: 100}}
	create := func() *AudioRenderer {
		renderer, err := NewAudioRenderer(periods, &AudioRendererOptions{
			SampleRate: 48000, Volume: 100,
		})
		if err != nil {
			tst.Fatal(err)
		}
		return renderer
	}
	first := create()
	other := create()
	edits := first.EnableTrackEdits()
	var live [][]int
	if err := first.Render(func(samples []int) error {
		live = append(live, slices.Clone(samples))
		if len(live) == 1 {
			return edits.Set(0, 1, AmplitudeLeft, 0)
		}
		return nil
	}); err != nil {
		tst.Fatal(err)
	}
	block := 0
	if err := other.Render(func(samples []int) error {
		if block == 0 && !slices.Equal(samples, live[0]) {
			tst.Error("first block changed before the edit")
		}
		if block > 0 && (!slices.ContainsFunc(samples, func(s int) bool { return s != 0 }) ||
			slices.ContainsFunc(live[block], func(s int) bool { return s != 0 })) {
			tst.Error("expected only the edited renderer to be muted")
		}
		block++
		return nil
	}); err != nil {
		tst.Fatal(err)
	}
	if block < 2 || periods[0].TrackStart[0] != track {
		tst.Fatal("render was too short or modified the sequence")
	}
}

func TestTrackEditsConcurrent(tst *testing.T) {
	var period t.Period
	track := t.Track{Type: t.TrackWhiteNoise}
	period.TrackStart[0], period.TrackEnd[0] = track, track
	plan := compileRenderPlan([]t.Period{period, {Time: 1000}}, 48000)
	edits := &TrackEdits{plan: &plan}
	plan.cueWithEdits(0, 0, edits)
	var wg sync.WaitGroup
	wg.Go(func() {
		for range 100 {
			if err := edits.Set(0, 1, NoiseSmooth, 42); err != nil {
				tst.Error(err)
			}
			_ = edits.Tracks()
		}
	})
	for index := range 100 {
		plan.cueWithEdits(0, index, edits)
	}
	wg.Wait()
}
