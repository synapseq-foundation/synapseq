// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package audio

import (
	"math"

	audiosync "github.com/synapseq-foundation/synapseq/v4/internal/audio/sync"
	wt "github.com/synapseq-foundation/synapseq/v4/internal/audio/wavetable"
	tl "github.com/synapseq-foundation/synapseq/v4/internal/timeline"
	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

const (
	defaultPlanWindowMs = 1000
)

type renderPlan struct {
	periods     []t.Period
	windows     []renderWindow
	sampleRate  int
	totalFrames int64
	waveforms   []periodWaveforms
	active      [][t.NumberOfChannels]bool
	transitions map[string][]float64
}

type periodWaveforms struct {
	Start        [t.NumberOfChannels]wt.ID
	End          [t.NumberOfChannels]wt.ID
	CrossfadeOut [t.NumberOfChannels]wt.ID
	CrossfadeIn  [t.NumberOfChannels]wt.ID
}

type renderWindow struct {
	PeriodIndex int
	StartMs     int
	EndMs       int
}

func compileRenderPlan(periods []t.Period, sampleRate int) renderPlan {
	waveforms, _ := wt.Compile(nil)
	return compileRenderPlanWithWaveformsAndTransitions(periods, sampleRate, waveforms, nil)
}

func compileRenderPlanWithWaveforms(periods []t.Period, sampleRate int, registry *wt.Registry) renderPlan {
	return compileRenderPlanWithWaveformsAndTransitions(periods, sampleRate, registry, nil)
}

func compileRenderPlanWithWaveformsAndTransitions(periods []t.Period, sampleRate int, registry *wt.Registry, definitions []t.TransitionDefinition) renderPlan {
	transitions := make(map[string][]float64, len(definitions))
	for _, definition := range definitions {
		transitions[definition.Name] = definition.Points
	}
	plan := renderPlan{
		periods:     periods,
		windows:     make([]renderWindow, len(periods)),
		sampleRate:  sampleRate,
		totalFrames: totalFramesFromDuration(durationMs(periods), sampleRate),
		waveforms:   make([]periodWaveforms, len(periods)),
		active:      make([][t.NumberOfChannels]bool, len(periods)),
		transitions: transitions,
	}

	for index := range periods {
		endMs := periods[index].Time
		if index+1 < len(periods) {
			endMs = periods[index+1].Time
		}

		plan.windows[index] = renderWindow{
			PeriodIndex: index,
			StartMs:     periods[index].Time,
			EndMs:       endMs,
		}
		for channel := range t.NumberOfChannels {
			plan.active[index][channel] = periodCanProduceAudio(periods[index], channel)
			plan.waveforms[index].Start[channel], _ = registry.Lookup(periods[index].TrackStart[channel].Waveform)
			plan.waveforms[index].End[channel], _ = registry.Lookup(periods[index].TrackEnd[channel].Waveform)
			plan.waveforms[index].CrossfadeOut[channel], _ = registry.Lookup(periods[index].CrossfadeOut[channel].Track.Waveform)
			plan.waveforms[index].CrossfadeIn[channel], _ = registry.Lookup(periods[index].CrossfadeIn[channel].Track.Waveform)
		}
	}

	return plan
}

func (rp renderPlan) periodIndexAt(currentTimeMs int, currentPeriodIdx int) int {
	for currentPeriodIdx+1 < len(rp.windows) && currentTimeMs >= rp.windows[currentPeriodIdx+1].StartMs {
		currentPeriodIdx++
	}

	return currentPeriodIdx
}

func (rp renderPlan) cue(periodIdx int, currentTimeMs int) audiosync.Cue {
	return rp.cueWithEdits(periodIdx, currentTimeMs, nil)
}

func (rp renderPlan) cueWithEdits(periodIdx int, currentTimeMs int, edits *TrackEdits) audiosync.Cue {
	window := rp.windows[periodIdx]
	period := rp.periods[periodIdx]
	steps, points := period.Steps, rp.transitions[period.TransitionName]
	if edits != nil {
		steps, points = edits.periodCurve(periodIdx)
	}
	alpha := tl.StepAlphaWithPoints(rp.interpolationProgress(window, currentTimeMs), period.Transition, points, steps)
	cue := audiosync.Cue{
		PeriodIndex: window.PeriodIndex,
		Channels:    [t.NumberOfChannels]audiosync.ChannelCue{},
	}

	var states [t.NumberOfChannels]planChannelState
	if edits != nil {
		for index, active := range rp.active[periodIdx] {
			if active {
				states[index] = rp.trackStateAt(window, period, index, alpha, currentTimeMs)
			}
		}
		edits.apply(periodIdx, &states)
	}
	for index, active := range rp.active[periodIdx] {
		if !active {
			continue
		}
		state := states[index]
		if edits == nil {
			state = rp.trackStateAt(window, period, index, alpha, currentTimeMs)
		}
		signal := compileSignalState(planTrackState{
			track:      state.track,
			sampleRate: rp.sampleRate,
		})
		cue.Channels[index] = audiosync.ChannelCue{
			Track:         signal.Track,
			WaveformStart: state.waveformStart,
			WaveformEnd:   state.waveformEnd,
			WaveformAlpha: state.waveformAlpha,
			SpaceStart:    state.spaceStart,
			SpaceEnd:      state.spaceEnd,
			SpaceAlpha:    state.spaceAlpha,
			Amplitude:     signal.Amplitude,
			Increment:     signal.Increment,
			EffectStep:    signal.EffectStep,
			Crossfade:     state.crossfade,
		}
	}

	return cue
}

func periodCanProduceAudio(period t.Period, channel int) bool {
	tracks := [...]t.Track{
		period.TrackStart[channel],
		period.TrackEnd[channel],
		period.CrossfadeOut[channel].Track,
		period.CrossfadeIn[channel].Track,
	}
	for _, track := range tracks {
		if track.Type != t.TrackOff && track.Type != t.TrackSilence {
			return true
		}
	}
	return false
}

// planChannelState is the track and morph state of one channel at a point in time.
type planChannelState struct {
	track         t.Track
	waveformStart wt.ID
	waveformEnd   wt.ID
	waveformAlpha float64
	spaceStart    t.Space
	spaceEnd      t.Space
	spaceAlpha    float64
	crossfade     audiosync.CrossfadeCue
}

func (rp renderPlan) trackStateAt(window renderWindow, period t.Period, ch int, alpha float64, currentTimeMs int) planChannelState {
	waveforms := rp.waveforms[window.PeriodIndex]
	if crossfade := period.CrossfadeOut[ch]; crossfade.Active {
		state := fixedChannelState(crossfade.Track, waveforms.CrossfadeOut[ch])
		duration := tl.CrossfadeDuration(window.EndMs - window.StartMs)
		if duration > 0 && currentTimeMs >= window.EndMs-duration {
			progress := clampUnit(float64(currentTimeMs-(window.EndMs-duration)) / float64(duration))
			state.track = scaleTrackAmplitude(crossfade.Track, 1-progress)
			state.crossfade = audiosync.CrossfadeCue{Active: true, Direction: audiosync.CrossfadeOut, Alpha: progress}
		}
		return state
	}

	if crossfade := period.CrossfadeIn[ch]; crossfade.Active {
		state := fixedChannelState(crossfade.Track, waveforms.CrossfadeIn[ch])
		duration := tl.CrossfadeDuration(window.EndMs - window.StartMs)
		if duration > 0 && currentTimeMs <= window.StartMs+duration {
			progress := clampUnit(float64(currentTimeMs-window.StartMs) / float64(duration))
			state.track = scaleTrackAmplitude(crossfade.Track, progress)
			state.crossfade = audiosync.CrossfadeCue{Active: true, Direction: audiosync.CrossfadeIn, Alpha: progress}
		}
		return state
	}

	return planChannelState{
		track:         interpolateTrack(period.TrackStart[ch], period.TrackEnd[ch], alpha),
		waveformStart: waveforms.Start[ch],
		waveformEnd:   waveforms.End[ch],
		waveformAlpha: alpha,
		spaceStart:    period.TrackStart[ch].Space,
		spaceEnd:      period.TrackEnd[ch].Space,
		spaceAlpha:    alpha,
	}
}

// fixedChannelState keeps one crossfade side on its own waveform and space.
func fixedChannelState(track t.Track, waveform wt.ID) planChannelState {
	return planChannelState{
		track:         track,
		waveformStart: waveform,
		waveformEnd:   waveform,
		spaceStart:    track.Space,
		spaceEnd:      track.Space,
	}
}

func scaleTrackAmplitude(track t.Track, scale float64) t.Track {
	scale = clampUnit(scale)
	for channel, amplitude := range track.Amplitude {
		track.Amplitude[channel] = t.AmplitudeType(float64(amplitude) * scale)
	}
	return track
}

func (rp renderPlan) interpolationProgress(window renderWindow, currentTimeMs int) float64 {
	endMs := window.EndMs
	if endMs <= window.StartMs {
		endMs = currentTimeMs + defaultPlanWindowMs
	}

	return clampUnit(float64(currentTimeMs-window.StartMs) / float64(endMs-window.StartMs))
}

func interpolateTrack(start, end t.Track, alpha float64) t.Track {
	return t.Track{
		Type:         start.Type,
		ToneModifier: start.ToneModifier,
		Amplitude: [2]t.AmplitudeType{
			t.AmplitudeType(lerpFloat64(float64(start.Amplitude[0]), float64(end.Amplitude[0]), alpha)),
			t.AmplitudeType(lerpFloat64(float64(start.Amplitude[1]), float64(end.Amplitude[1]), alpha)),
		},
		Carrier:     lerpFloat64(start.Carrier, end.Carrier, alpha),
		Resonance:   lerpFloat64(start.Resonance, end.Resonance, alpha),
		NoiseSmooth: lerpFloat64(start.NoiseSmooth, end.NoiseSmooth, alpha),
		Waveform:    start.Waveform,
		SourceName:  start.SourceName,
		Speech:      start.Speech,
		Schedule:    start.Schedule,
		Effect: t.Effect{
			Type:      start.Effect.Type,
			Value:     lerpFloat64(start.Effect.Value, end.Effect.Value, alpha),
			Intensity: t.IntensityType(lerpFloat64(float64(start.Effect.Intensity), float64(end.Effect.Intensity), alpha)),
		},
		Space: interpolateSpace(start.Space, end.Space, alpha),
	}
}

// interpolateSpace keeps the starting path and ramps speed only when the path
// is unchanged; path changes are rendered through the cue's space morph.
func interpolateSpace(start, end t.Space, alpha float64) t.Space {
	if start.Name != end.Name {
		return start
	}
	return t.Space{Name: start.Name, Speed: lerpFloat64(start.Speed, end.Speed, alpha)}
}

func clampUnit(value float64) float64 {
	if value < 0 {
		return 0
	}
	if value > 1 {
		return 1
	}

	return value
}

func lerpFloat64(start, end, alpha float64) float64 {
	return start + (end-start)*alpha
}

type planTrackState struct {
	track      t.Track
	sampleRate int
}

type compiledSignalState struct {
	Track      t.Track
	Amplitude  [2]int
	Increment  [4]int
	EffectStep int
}

func compileSignalState(state planTrackState) compiledSignalState {
	compiled := compiledSignalState{Track: state.track}
	if state.track.Effect.Type != t.EffectOff {
		compiled.EffectStep = frequencyToIncrement(state.sampleRate, state.track.Effect.Value)
	}

	amplitude := [2]int{int(state.track.Amplitude[0]), int(state.track.Amplitude[1])}
	switch state.track.Type {
	case t.TrackPureTone:
		compiled.Amplitude = amplitude
		compiled.Increment[0] = frequencyToIncrement(state.sampleRate, state.track.Carrier)
	case t.TrackBinauralBeat:
		freq1 := state.track.Carrier + state.track.Resonance/2
		freq2 := state.track.Carrier - state.track.Resonance/2
		if state.track.BinauralMode() == t.BinauralRightLeft {
			freq1, freq2 = freq2, freq1
		}
		compiled.Amplitude = amplitude
		compiled.Increment[0] = frequencyToIncrement(state.sampleRate, freq1)
		compiled.Increment[1] = frequencyToIncrement(state.sampleRate, freq2)
	case t.TrackMonauralBeat:
		freqHigh := state.track.Carrier + state.track.Resonance/2
		freqLow := state.track.Carrier - state.track.Resonance/2
		compiled.Amplitude = amplitude
		compiled.Increment[0] = frequencyToIncrement(state.sampleRate, freqHigh)
		compiled.Increment[1] = frequencyToIncrement(state.sampleRate, freqLow)
	case t.TrackHarmonicBox:
		a, b, c, d := t.HarmonicBoxFrequencies(state.track.Carrier, state.track.Resonance)
		compiled.Amplitude = amplitude
		compiled.Increment = [4]int{
			frequencyToIncrement(state.sampleRate, a),
			frequencyToIncrement(state.sampleRate, b),
			frequencyToIncrement(state.sampleRate, c),
			frequencyToIncrement(state.sampleRate, d),
		}
	case t.TrackIsochronicBeat:
		compiled.Amplitude = amplitude
		compiled.Increment[0] = frequencyToIncrement(state.sampleRate, state.track.Carrier)
		compiled.Increment[1] = frequencyToIncrement(state.sampleRate, state.track.Resonance)
	case t.TrackWhiteNoise, t.TrackPinkNoise, t.TrackBrownNoise, t.TrackAmbiance, t.TrackMusic, t.TrackSpeak, t.TrackClip:
		compiled.Amplitude = amplitude
	}

	return compiled
}

func frequencyToIncrement(sampleRate int, frequency float64) int {
	return int(frequency / float64(sampleRate) * t.SineTableSize * t.PhasePrecision)
}

func durationMs(periods []t.Period) int {
	if len(periods) == 0 {
		return 0
	}

	return periods[len(periods)-1].Time
}

func totalFramesFromDuration(durationMs int, sampleRate int) int64 {
	return int64(math.Round(float64(durationMs) * float64(sampleRate) / 1000.0))
}
