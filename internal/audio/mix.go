// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package audio

import t "github.com/synapseq-foundation/synapseq/v4/internal/types"

const phaseMask = (t.SineTableSize << 16) - 1

func (r *AudioRenderer) mix(samples []int) []int {
	muteMask := r.muteMask.Load()
	soloMask := r.soloMask.Load()

	for i := range t.BufferSize {
		var left, right int

		if r.hasChannelPlan {
			for _, ch := range r.activeChannels[:r.activeCount] {
				mixed := r.mixChannelSample(ch, i)
				if channelAudible(ch, muteMask, soloMask) {
					left += mixed.left
					right += mixed.right
				}
			}
		} else {
			for ch := range t.NumberOfChannels {
				mixed := r.mixChannelSample(ch, i)
				if channelAudible(ch, muteMask, soloMask) {
					left += mixed.left
					right += mixed.right
				}
			}
		}

		final := r.finalizeMixedSample(left, right)
		samples[i*2] = final.left
		samples[i*2+1] = final.right
	}

	return samples

}

// channelAudible applies standard DAW mute/solo rules: when any channel is
// soloed, only soloed channels are audible; otherwise unmuted channels are.
func channelAudible(ch int, muteMask, soloMask uint32) bool {
	bit := uint32(1) << ch
	if soloMask != 0 {
		return soloMask&bit != 0
	}
	return muteMask&bit == 0
}

func advancePhase(offset, increment int) int {
	return (offset + increment) & phaseMask
}

func (r *AudioRenderer) finalizeMixedSample(left, right int) stereoSample {
	if r.Volume != 100 {
		left = left * r.Volume / 100
		right = right * r.Volume / 100
	}

	left >>= audioBitShift
	right >>= audioBitShift

	return stereoSample{
		left:  clampPCM16(left),
		right: clampPCM16(right),
	}

}

func clampPCM16(sample int) int {
	if sample > audioMaxValue {
		return audioMaxValue
	}
	if sample < audioMinValue {
		return audioMinValue
	}

	return sample
}
