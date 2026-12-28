// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package timeline

import (
	"fmt"

	"github.com/synapseq-foundation/synapseq/v4/internal/diag"
	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

// AdjustPeriods adjusts the tracks in the overlapping periods.
func AdjustPeriods(last, next *t.Period) error {
	if err := validatePeriodSteps(last, next); err != nil {
		return err
	}

	for ch := range t.NumberOfChannels {
		tr0 := &last.TrackStart[ch]
		tr1 := &last.TrackEnd[ch]
		tr2 := &next.TrackStart[ch]

		if periodBoundBoundary(*tr1, *tr2) {
			adjustPeriodBoundBoundary(last, next, ch)
			continue
		}

		if tr0.Type == t.TrackSilence {
			tr0.Type = tr2.Type
			tr0.Carrier = tr2.Carrier
			tr0.Resonance = tr2.Resonance
			tr0.ToneModifier = tr2.ToneModifier
			tr0.Amplitude = [2]t.AmplitudeType{}
			tr0.NoiseSmooth = tr2.NoiseSmooth
			tr0.Waveform = tr2.Waveform
			tr0.Space = tr2.Space
			tr0.Effect.Type = tr2.Effect.Type
			tr0.Effect.Value = tr2.Effect.Value
			tr0.Effect.Intensity = tr2.Effect.Intensity
			tr0.SourceName = tr2.SourceName
			tr0.Speech = tr2.Speech
			tr0.Clip = tr2.Clip
		}

		if tr2.Type == t.TrackSilence {
			tr2.Carrier = tr1.Carrier
			tr2.Resonance = tr1.Resonance
			tr2.ToneModifier = tr1.ToneModifier
			tr2.NoiseSmooth = tr1.NoiseSmooth
			tr2.Effect.Intensity = tr1.Effect.Intensity
			tr2.Effect.Value = tr1.Effect.Value
			tr2.Effect.Type = tr1.Effect.Type
			tr2.SourceName = tr1.SourceName
			tr2.Speech = tr1.Speech
			tr2.Clip = tr1.Clip
			tr2.Waveform = tr1.Waveform
			tr2.Space = tr1.Space
		}

		last.CrossfadeOut[ch] = t.TrackCrossfade{}
		next.CrossfadeIn[ch] = t.TrackCrossfade{}
		prepareEffectOnOffTransition(tr0, tr1, tr2)
		if requiresBoundaryCrossfade(*tr1, *tr2) {
			if isActiveTrack(*tr1) {
				last.CrossfadeOut[ch] = t.TrackCrossfade{Active: true, Track: *tr1}
				*tr1 = *lastCrossfadeSteadyTrack(tr0, tr1)
			}
			if isActiveTrack(*tr2) {
				next.CrossfadeIn[ch] = t.TrackCrossfade{Active: true, Track: *tr2}
			}
			continue
		}

		tr1.Type = tr2.Type
		tr1.Effect.Type = tr2.Effect.Type
		tr1.Effect.Value = tr2.Effect.Value
		tr1.Carrier = tr2.Carrier
		tr1.Resonance = tr2.Resonance
		tr1.ToneModifier = tr2.ToneModifier
		tr1.Amplitude = tr2.Amplitude
		tr1.NoiseSmooth = tr2.NoiseSmooth
		tr1.Effect.Intensity = tr2.Effect.Intensity
		tr1.Waveform = tr2.Waveform
		tr1.Space = tr2.Space
		tr1.SourceName = tr2.SourceName
		tr1.Speech = tr2.Speech
		tr1.Clip = tr2.Clip
	}
	return nil
}

// isPeriodBoundTrack reports whether a track plays only inside its own period,
// never through a transition (speak and clip).
func isPeriodBoundTrack(track t.Track) bool {
	return track.Type == t.TrackSpeak || track.Type == t.TrackClip
}

// periodBoundBoundary reports whether a period-bound track starts or stops at
// the boundary. Speech with the same text continues across entries; a clip
// restarts its schedule on every entry, so any clip side is a boundary.
func periodBoundBoundary(last, next t.Track) bool {
	if last.Type == t.TrackClip || next.Type == t.TrackClip {
		return true
	}
	if last.Type != t.TrackSpeak && next.Type != t.TrackSpeak {
		return false
	}
	return last.Type != next.Type || last.SourceName != next.SourceName
}

// adjustPeriodBoundBoundary keeps speech and clips out of transitions: they
// start at full level on their period start and stop at the period end, while
// neighbouring tracks crossfade on their own side of the boundary.
func adjustPeriodBoundBoundary(last, next *t.Period, ch int) {
	tr0 := &last.TrackStart[ch]
	tr1 := &last.TrackEnd[ch]
	tr2 := &next.TrackStart[ch]

	last.CrossfadeOut[ch] = t.TrackCrossfade{}
	next.CrossfadeIn[ch] = t.TrackCrossfade{}

	if !isPeriodBoundTrack(*tr1) && isActiveTrack(*tr1) {
		last.CrossfadeOut[ch] = t.TrackCrossfade{Active: true, Track: *tr1}
		*tr1 = *lastCrossfadeSteadyTrack(tr0, tr1)
	}
	if !isPeriodBoundTrack(*tr2) && isActiveTrack(*tr2) {
		next.CrossfadeIn[ch] = t.TrackCrossfade{Active: true, Track: *tr2}
	}
}

func requiresBoundaryCrossfade(last, next t.Track) bool {
	if isSilenceTrack(last) || isSilenceTrack(next) {
		return false
	}
	if isActiveTrack(last) != isActiveTrack(next) {
		return true
	}
	if !isActiveTrack(last) || !isActiveTrack(next) {
		return false
	}
	if last.BinauralMode() != next.BinauralMode() || last.IsochronicMode() != next.IsochronicMode() {
		return true
	}
	if isEffectOnOffTransition(last, next) {
		return false
	}
	return last.Type != next.Type ||
		last.Effect.Type != next.Effect.Type ||
		last.SourceName != next.SourceName
}

func prepareEffectOnOffTransition(start, end, next *t.Track) {
	if !isEffectOnOffTransition(*end, *next) {
		return
	}
	if end.Effect.Type == t.EffectOff {
		start.Effect.Type = next.Effect.Type
		start.Effect.Value = next.Effect.Value
		start.Effect.Intensity = 0
		return
	}
	next.Effect.Type = end.Effect.Type
	next.Effect.Value = end.Effect.Value
	next.Effect.Intensity = 0
}

func isEffectOnOffTransition(last, next t.Track) bool {
	if !isActiveTrack(last) || !isActiveTrack(next) {
		return false
	}
	if last.Type != next.Type || last.SourceName != next.SourceName || last.BinauralMode() != next.BinauralMode() || last.IsochronicMode() != next.IsochronicMode() {
		return false
	}
	return (last.Effect.Type == t.EffectOff && next.Effect.Type != t.EffectOff) ||
		(last.Effect.Type != t.EffectOff && next.Effect.Type == t.EffectOff)
}

func isActiveTrack(track t.Track) bool {
	return track.Type != t.TrackOff && track.Type != t.TrackSilence
}

func isSilenceTrack(track t.Track) bool {
	return track.Type == t.TrackSilence
}

func lastCrossfadeSteadyTrack(start, end *t.Track) *t.Track {
	if isActiveTrack(*start) {
		return start
	}
	return end
}

func validatePeriodSteps(last, next *t.Period) error {
	if last == nil || next == nil {
		return nil
	}
	if last.Steps < 0 {
		return diag.Validation(fmt.Sprintf("timeline %s cannot use negative steps: %d", last.TimeString(), last.Steps))
	}

	durationMs := next.Time - last.Time
	maxSteps := MaxPeriodSteps(durationMs)
	if last.Steps > maxSteps {
		return diag.Validation(
			fmt.Sprintf("timeline %s uses %d steps but the maximum for this %d-second interval is %d", last.TimeString(), last.Steps, durationMs/1000, maxSteps),
		).WithHint("reduce steps or increase the time before the next timeline entry")
	}

	return nil
}
