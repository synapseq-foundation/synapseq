// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package audio

import (
	"errors"
	"github.com/synapseq-foundation/synapseq/v4/internal/timeline"
	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
	"math"
	"slices"
)

const minuteMs = 60_000

// PeriodDuration returns the current period index and its requested duration.
func (edits *TrackEdits) PeriodDuration() (index, durationMs int, ok bool) {
	edits.mu.Lock()
	defer edits.mu.Unlock()
	return edits.durationPeriod, edits.duration, edits.duration > 0 && !edits.closed
}

// StepPeriodDuration queues a one-minute edit for the next render block.
func (edits *TrackEdits) StepPeriodDuration(period, step int) error {
	edits.mu.Lock()
	defer edits.mu.Unlock()
	if edits.closed || edits.duration == 0 || period != edits.durationPeriod {
		return errors.New("the active period has changed")
	}
	if step != -1 && step != 1 {
		return errors.New("duration step must be one minute")
	}
	if step < 0 && edits.duration <= minuteMs {
		return errors.New("minimum period duration is one minute")
	}
	current := edits.plan.windows[period]
	original := current.EndMs - current.StartMs
	total := durationMs(edits.plan.periods)
	if step > 0 && math.MaxInt-total-(edits.duration-original) < minuteMs {
		return errors.New("sequence duration is too large")
	}
	edits.duration = max(minuteMs, edits.duration+step*minuteMs)
	return nil
}

func (edits *TrackEdits) advancePeriod(period, now int) (int, bool) {
	edits.mu.Lock()
	defer edits.mu.Unlock()
	plan := edits.plan
	changed := false
	if edits.duration > 0 && edits.durationPeriod == period {
		window := plan.windows[period]
		delta := edits.duration - (window.EndMs - window.StartMs)
		if delta != 0 {
			plan.windows[period].EndMs += delta
			for i := period + 1; i < len(plan.windows); i++ {
				plan.windows[i].StartMs += delta
				plan.windows[i].EndMs += delta
				plan.periods[i].Time += delta
			}
			plan.totalFrames = totalFramesFromDuration(durationMs(plan.periods), plan.sampleRate)
			changed = true
		}
	}
	period = plan.periodIndexAt(now, period)
	window := plan.windows[period]
	if edits.duration == 0 || edits.durationPeriod != period {
		original := plan.periods[period]
		edits.curveSteps = original.Steps
		edits.curvePoints = plan.transitions[original.TransitionName]
	}
	edits.durationPeriod = period
	edits.duration = window.EndMs - window.StartMs
	return period, changed
}

// PeriodCurve returns a detached copy of the active interpolation controls.
func (edits *TrackEdits) PeriodCurve(index int) (steps, maximum int, points []float64) {
	edits.mu.Lock()
	defer edits.mu.Unlock()
	if edits.closed || edits.duration == 0 || index != edits.durationPeriod {
		return 0, 0, nil
	}
	period := edits.plan.periods[index]
	if period.Transition != t.TransitionSteady || period.TransitionName != "" {
		maximum = timeline.MaxPeriodSteps(edits.duration)
	}
	return edits.curveSteps, maximum, slices.Clone(edits.curvePoints)
}

// StepPeriodCurve changes steps (point == -1) or a custom point by one percentage point.
func (edits *TrackEdits) StepPeriodCurve(index, point, step int) error {
	edits.mu.Lock()
	defer edits.mu.Unlock()
	if edits.closed || edits.duration == 0 || index != edits.durationPeriod {
		return errors.New("the active period has changed")
	}
	if step != -1 && step != 1 {
		return errors.New("invalid curve adjustment")
	}
	if point == -1 {
		period := edits.plan.periods[index]
		if period.Transition == t.TransitionSteady && period.TransitionName == "" {
			return errors.New("this period has no transition")
		}
		edits.curveSteps = min(timeline.MaxPeriodSteps(edits.duration), max(0, edits.curveSteps+step))
		return nil
	}
	if point <= 0 || point >= len(edits.curvePoints)-1 {
		return errors.New("curve endpoints are fixed")
	}
	points := slices.Clone(edits.curvePoints)
	points[point] = min(points[point+1], max(points[point-1], points[point]+float64(step)/100))
	edits.curvePoints = points
	return nil
}

func (edits *TrackEdits) periodCurve(index int) (int, []float64) {
	edits.mu.Lock()
	defer edits.mu.Unlock()
	if edits.duration > 0 && index == edits.durationPeriod {
		return edits.curveSteps, edits.curvePoints
	}
	period := edits.plan.periods[index]
	return period.Steps, edits.plan.transitions[period.TransitionName]
}
