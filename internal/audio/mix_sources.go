// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package audio

import (
	"github.com/synapseq-foundation/synapseq/v4/internal/audio/audiosource"
	src "github.com/synapseq-foundation/synapseq/v4/internal/audio/sources"
	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

func (r *AudioRenderer) mixPureTone(ch int, channel *t.Channel, signal *channelSignalState) stereoSample {
	source := src.NewPureTone(signal.sourceSignal())
	inc0 := r.effectProcessor.ApplyDoppler(channel, signal.effect, signal.increment[0])
	channel.Offset[0] = advancePhase(channel.Offset[0], inc0)

	sample := source.Sample(r.effectProcessor, channel.Offset[0])
	return r.applyEffectToMono(ch, channel, signal, sample)
}

func (r *AudioRenderer) mixBinauralBeat(ch int, channel *t.Channel, signal *channelSignalState) stereoSample {
	source := src.NewBinaural(signal.sourceSignal())
	r.advanceVoices(channel, signal, 2)

	left, right := source.Sample(r.effectProcessor, channel.Offset[0], channel.Offset[1])
	return r.applyEffectToStereo(ch, channel, signal, left, right)
}

func (r *AudioRenderer) mixMonauralBeat(ch int, channel *t.Channel, signal *channelSignalState) stereoSample {
	source := src.NewMonaural(signal.sourceSignal())
	r.advanceVoices(channel, signal, 2)

	mixed := source.Sample(r.effectProcessor, channel.Offset[0], channel.Offset[1])

	return r.applyEffectToMono(ch, channel, signal, mixed)
}

func (r *AudioRenderer) mixHarmonicBox(ch int, channel *t.Channel, signal *channelSignalState) stereoSample {
	source := src.NewHarmonicBox(signal.sourceSignal())
	r.advanceVoices(channel, signal, 4)

	left, right := source.Sample(r.effectProcessor, channel.Offset)
	return r.applyEffectToStereo(ch, channel, signal, left, right)
}

// advanceVoices advances the first voices oscillator phases with one shared
// Doppler factor. Without Doppler it skips the scaling on this hot path.
func (r *AudioRenderer) advanceVoices(channel *t.Channel, signal *channelSignalState, voices int) {
	increments := &signal.increment
	if signal.effect.Type == t.EffectDoppler {
		scaled := r.effectProcessor.ApplyDopplerIncrements(channel, signal.effect, signal.increment)
		increments = &scaled
	}
	for voice := range voices {
		channel.Offset[voice] = advancePhase(channel.Offset[voice], increments[voice])
	}
}

func (r *AudioRenderer) mixIsochronicBeat(ch int, channel *t.Channel, signal *channelSignalState) stereoSample {
	source := src.NewIsochronic(signal.sourceSignal())
	incCarrier := r.effectProcessor.ApplyDoppler(channel, signal.effect, signal.increment[0])
	channel.Offset[0] = advancePhase(channel.Offset[0], incCarrier)
	channel.Offset[1] = advancePhase(channel.Offset[1], signal.increment[1])

	modFactor := r.effectProcessor.CalcIsochronicFactor(signal.waveform, channel.Offset[1], channel.Track.IsochronicMode())
	out := source.Sample(r.effectProcessor, channel.Offset[0], modFactor)

	return r.applyEffectToMono(ch, channel, signal, out)
}

func (r *AudioRenderer) mixNoise(ch int, channel *t.Channel, signal *channelSignalState) stereoSample {
	source := src.NewNoise(signal.sourceSignal())
	sample := source.Sample(r.noiseGenerator)
	return r.applyEffectToMono(ch, channel, signal, sample)
}

func (r *AudioRenderer) mixAmbiance(channel *t.Channel, signal *channelSignalState, ch, frame int) stereoSample {
	source := src.NewAmbiance(signal.sourceSignal())
	if signal.effect.Type == t.EffectDoppler {
		left, right, ok := source.SampleDoppler(r.ambianceState, ch, r.effectProcessor.DopplerFactor(channel, signal.effect))
		if !ok {
			return stereoSample{}
		}
		return r.applyEffectToStereo(ch, channel, signal, left, right)
	}
	left, right, ok := source.Sample(r.ambianceState, ch, frame)
	if !ok {
		return stereoSample{}
	}

	return r.applyEffectToStereo(ch, channel, signal, left, right)
}

// mixFinite mixes a finite external source (music, speak, clip).
func (r *AudioRenderer) mixFinite(state *audiosource.Runtime, channel *t.Channel, signal *channelSignalState, ch, frame int) stereoSample {
	source := src.NewAmbiance(signal.sourceSignal())
	if signal.effect.Type == t.EffectDoppler {
		left, right, ok := source.SampleDoppler(state, ch, r.effectProcessor.DopplerFactor(channel, signal.effect))
		if !ok {
			return stereoSample{}
		}
		return r.applyEffectToStereo(ch, channel, signal, left, right)
	}
	left, right, ok := source.Sample(state, ch, frame)
	if !ok {
		return stereoSample{}
	}

	return r.applyEffectToStereo(ch, channel, signal, left, right)
}
