// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package sync

import t "github.com/synapseq-foundation/synapseq/v4/internal/types"

import wt "github.com/synapseq-foundation/synapseq/v4/internal/audio/wavetable"

type Engine struct {
	SampleRate          int
	UpdateAmbianceIndex func(ch int, periodIdx int, trackType t.TrackType)
	ResetEffect         func(ch int)
	ResetSpace          func(ch int)
}

type Cue struct {
	PeriodIndex int
	Channels    [t.NumberOfChannels]ChannelCue
}

type ChannelCue struct {
	Track         t.Track
	WaveformStart wt.ID
	WaveformEnd   wt.ID
	WaveformAlpha float64
	SpaceStart    t.Space
	SpaceEnd      t.Space
	SpaceAlpha    float64
	Amplitude     [2]int
	Increment     [4]int
	EffectStep    int
	Crossfade     CrossfadeCue
}

type CrossfadeDirection int

const (
	CrossfadeNone CrossfadeDirection = iota
	CrossfadeOut
	CrossfadeIn
)

type CrossfadeCue struct {
	Active    bool
	Direction CrossfadeDirection
	Alpha     float64
}

func NewEngine(sampleRate int, updateAmbianceIndex func(ch int, periodIdx int, trackType t.TrackType)) *Engine {
	return &Engine{
		SampleRate:          sampleRate,
		UpdateAmbianceIndex: updateAmbianceIndex,
	}
}

func (e *Engine) Sync(channels []t.Channel, cue Cue) {
	for ch := range channels {
		e.syncChannel(ch, channels, cue.PeriodIndex, cue.Channels[ch])
	}
}

func FrequencyToIncrement(sampleRate int, frequency float64) int {
	return int(frequency / float64(sampleRate) * t.SineTableSize * t.PhasePrecision)
}

func (e *Engine) syncChannel(ch int, channels []t.Channel, periodIdx int, cue ChannelCue) {
	channel := &channels[ch]
	previousTrackType := channel.Type
	previousEffectType := channel.Track.Effect.Type
	previousSourceName := channel.Track.SourceName

	channel.Track = cue.Track
	channel.WaveformStart = int(cue.WaveformStart)
	channel.WaveformEnd = int(cue.WaveformEnd)
	channel.WaveformAlpha = cue.WaveformAlpha
	channel.SpaceStart = cue.SpaceStart
	channel.SpaceEnd = cue.SpaceEnd
	channel.SpaceAlpha = cue.SpaceAlpha
	channel.Amplitude = cue.Amplitude
	channel.Increment = cue.Increment
	e.updateAmbianceIndex(ch, periodIdx, cue.Track.Type)
	e.resetRuntimeState(ch, channel, previousTrackType, previousEffectType, previousSourceName)
	e.applyEffectState(channel, cue)
}

func (e *Engine) updateAmbianceIndex(ch int, periodIdx int, trackType t.TrackType) {
	if e.UpdateAmbianceIndex == nil {
		return
	}

	e.UpdateAmbianceIndex(ch, periodIdx, trackType)
}

func (e *Engine) resetRuntimeState(ch int, channel *t.Channel, previousTrackType t.TrackType, previousEffectType t.EffectType, previousSourceName string) {
	if previousTrackType != channel.Track.Type {
		channel.Offset = [4]int{}
	}
	channel.Type = channel.Track.Type

	if previousEffectType != channel.Track.Effect.Type {
		channel.Effect.Offset = 0
		channel.Effect.ModulationGain = 0
		channel.Effect.ModulationInitialized = false
		channel.Effect.PanPosition = 0
		channel.Effect.PanInitialized = false
	}
	if e.ResetEffect != nil && (previousTrackType != channel.Track.Type ||
		previousEffectType != channel.Track.Effect.Type || previousSourceName != channel.Track.SourceName) {
		e.ResetEffect(ch)
	}
	if e.ResetSpace != nil && (previousTrackType != channel.Track.Type || previousSourceName != channel.Track.SourceName) {
		e.ResetSpace(ch)
	}
}

func (e *Engine) applyEffectState(channel *t.Channel, cue ChannelCue) {
	channel.Effect.Increment = cue.EffectStep
}
