// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package audio

import (
	"testing"

	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

func TestLivePeriodDurationShiftsLaterPeriods(tst *testing.T) {
	sequence := []t.Period{{Time: 0}, {Time: 90000}, {Time: 130000}}
	renderer, err := NewAudioRenderer(sequence, &AudioRendererOptions{SampleRate: 1000})
	if err != nil {
		tst.Fatal(err)
	}
	edits := renderer.EnableTrackEdits()
	runtime := newRenderRuntime(renderer, nil)
	runtime.advancePeriod(0)

	if err := edits.StepPeriodDuration(0, 1); err != nil {
		tst.Fatal(err)
	}
	runtime.advancePeriod(90000)
	if runtime.periodIdx != 0 || renderer.periods[1].Time != 150000 || runtime.totalFrames != 190000 {
		tst.Fatal("extension did not move the later periods and render end")
	}
	if err := edits.StepPeriodDuration(0, -1); err != nil {
		tst.Fatal(err)
	}
	if err := edits.StepPeriodDuration(0, -1); err != nil {
		tst.Fatal(err)
	}
	if _, got, _ := edits.PeriodDuration(); got != minuteMs {
		tst.Fatalf("minimum duration = %d", got)
	}
	if err := edits.StepPeriodDuration(0, -1); err == nil {
		tst.Fatal("accepted a duration under one minute")
	}
	runtime.advancePeriod(90000)
	if runtime.periodIdx != 1 || renderer.periods[1].Time != 60000 || renderer.periods[2].Time != 100000 {
		tst.Fatal("shortening did not advance to the newly active period")
	}
	if err := edits.StepPeriodDuration(0, 1); err == nil {
		tst.Fatal("accepted an edit for a stale period")
	}
	if sequence[1].Time != 90000 || sequence[2].Time != 130000 {
		tst.Fatal("live editing modified the loaded sequence")
	}
}

func TestLiveCurveStaysLocalToPeriod(tst *testing.T) {
	periods := []t.Period{{Time: 0, TransitionName: "custom"}, {Time: 60000, TransitionName: "custom"}, {Time: 120000}}
	points := []float64{0, .5, 1}
	options := &AudioRendererOptions{
		SampleRate: 1000, Transitions: []t.TransitionDefinition{{Name: "custom", Points: points}},
	}
	renderer, err := NewAudioRenderer(periods, options)
	if err != nil {
		tst.Fatal(err)
	}
	edits := renderer.EnableTrackEdits()
	edits.advancePeriod(0, 0)
	if err := edits.StepPeriodCurve(0, 1, 1); err != nil {
		tst.Fatal(err)
	}
	if err := edits.StepPeriodCurve(0, -1, 1); err != nil {
		tst.Fatal(err)
	}
	steps, _, current := edits.PeriodCurve(0)
	if steps != 1 || current[1] != .51 || points[1] != .5 {
		tst.Fatal("unexpected live curve")
	}
	edits.advancePeriod(0, 60000)
	steps, _, current = edits.PeriodCurve(1)
	if steps != 0 || current[1] != .5 {
		tst.Fatal("curve edit leaked into the next period")
	}
}
