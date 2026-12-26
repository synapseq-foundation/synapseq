// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package audio

import (
	efx "github.com/synapseq-foundation/synapseq/v4/internal/audio/effects"
	src "github.com/synapseq-foundation/synapseq/v4/internal/audio/sources"
	"github.com/synapseq-foundation/synapseq/v4/internal/audio/space"
	audiosync "github.com/synapseq-foundation/synapseq/v4/internal/audio/sync"
	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

type channelSignalState struct {
	resolved    bool
	kind        t.TrackType
	noiseSmooth float64
	effect      t.Effect
	waveform    efx.WaveformMorph
	space       space.Morph
	amplitude   [2]int
	increment   [2]int
}

func (r *AudioRenderer) applyCueSignalState(cue audiosync.Cue) {
	r.activeCount = 0
	r.hasChannelPlan = true
	for index := range cue.Channels {
		channelCue := cue.Channels[index]
		if channelCue.Track.Type != t.TrackOff && channelCue.Track.Type != t.TrackSilence {
			r.activeChannels[r.activeCount] = index
			r.activeCount++
		}
		r.signals[index] = channelSignalState{
			resolved:    true,
			kind:        channelCue.Track.Type,
			noiseSmooth: channelCue.Track.NoiseSmooth,
			effect:      channelCue.Track.Effect,
			waveform: efx.WaveformMorph{
				Start: channelCue.WaveformStart,
				End:   channelCue.WaveformEnd,
				Alpha: channelCue.WaveformAlpha,
			},
			space: space.Morph{
				Start: channelCue.SpaceStart,
				End:   channelCue.SpaceEnd,
				Alpha: channelCue.SpaceAlpha,
			},
			amplitude: channelCue.Amplitude,
			increment: channelCue.Increment,
		}
	}
}

func (r *AudioRenderer) signalStateFor(ch int, channel *t.Channel) channelSignalState {
	if r.signals[ch].resolved {
		return r.signals[ch]
	}

	return channelSignalState{
		resolved:    false,
		kind:        channel.Track.Type,
		noiseSmooth: channel.Track.NoiseSmooth,
		effect:      channel.Track.Effect,
		waveform:    efx.WaveformMorphFromChannel(channel),
		space:       space.MorphFromChannel(channel),
		amplitude:   channel.Amplitude,
		increment:   channel.Increment,
	}
}

func (state *channelSignalState) sourceSignal() src.Signal {
	return src.Signal{
		Kind:        state.kind,
		NoiseSmooth: state.noiseSmooth,
		Waveform:    state.waveform,
		Amplitude:   state.amplitude,
	}
}
