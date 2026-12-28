// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package audio

import t "github.com/synapseq-foundation/synapseq/v4/internal/types"

type stereoSample struct {
	left  int
	right int
}

func (r *AudioRenderer) mixChannelSample(ch, frame int) stereoSample {
	channel := &r.channels[ch]
	signal := &r.signals[ch]
	if !signal.resolved {
		fallback := r.signalStateFor(ch, channel)
		signal = &fallback
	}

	switch signal.kind {
	case t.TrackPureTone:
		return r.mixPureTone(ch, channel, signal)
	case t.TrackBinauralBeat:
		return r.mixBinauralBeat(ch, channel, signal)
	case t.TrackMonauralBeat:
		return r.mixMonauralBeat(ch, channel, signal)
	case t.TrackIsochronicBeat:
		return r.mixIsochronicBeat(ch, channel, signal)
	case t.TrackHarmonicBox:
		return r.mixHarmonicBox(ch, channel, signal)
	case t.TrackWhiteNoise, t.TrackPinkNoise, t.TrackBrownNoise:
		return r.mixNoise(ch, channel, signal)
	case t.TrackAmbiance:
		return r.mixAmbiance(channel, signal, ch, frame)
	case t.TrackMusic:
		return r.mixFinite(r.musicState, channel, signal, ch, frame)
	case t.TrackSpeak:
		return r.mixFinite(r.speakState, channel, signal, ch, frame)
	case t.TrackClip:
		return r.mixFinite(r.clipState, channel, signal, ch, frame)
	default:
		return stereoSample{}
	}
}

func (r *AudioRenderer) applyEffectToMono(ch int, channel *t.Channel, signal *channelSignalState, sample int) stereoSample {
	if signal.effect.Type == t.EffectShift {
		left, right := r.effectProcessor.ApplyShiftMono(ch, signal.effect, sample)
		return r.finishSample(ch, signal, left, right)
	}
	if signal.effect.Type == t.EffectPrism {
		left, right := r.effectProcessor.ApplyPrismMono(ch, signal.effect, sample)
		return r.finishSample(ch, signal, left, right)
	}
	left, right := r.effectProcessor.ApplyEffectToMono(channel, signal.effect, signal.waveform, sample)
	return r.finishSample(ch, signal, left, right)
}

func (r *AudioRenderer) applyEffectToStereo(ch int, channel *t.Channel, signal *channelSignalState, left, right int) stereoSample {
	if signal.effect.Type == t.EffectShift {
		left, right = r.effectProcessor.ApplyShift(ch, signal.effect, left, right)
		return r.finishSample(ch, signal, left, right)
	}
	if signal.effect.Type == t.EffectPrism {
		left, right = r.effectProcessor.ApplyPrism(ch, signal.effect, left, right)
		return r.finishSample(ch, signal, left, right)
	}
	left, right = r.effectProcessor.ApplyEffectToStereo(channel, signal.effect, signal.waveform, left, right)
	return r.finishSample(ch, signal, left, right)
}

// finishSample applies spatial movement and then the channel amplitude.
func (r *AudioRenderer) finishSample(ch int, signal *channelSignalState, left, right int) stereoSample {
	left, right = r.spaceProcessor.Apply(ch, signal.space, left, right)
	return applyAmplitude(signal.amplitude, left, right)
}

func applyAmplitude(amplitude [2]int, left, right int) stereoSample {
	return stereoSample{
		left:  int(int64(left) * int64(amplitude[0])),
		right: int(int64(right) * int64(amplitude[1])),
	}
}
