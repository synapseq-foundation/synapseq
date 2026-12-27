// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package effects

import t "github.com/synapseq-foundation/synapseq/v4/internal/types"

// Prism splits each ear into an upward and a downward copy of the whole
// spectrum, centred Harmonic Box X style: left at ±3·Value/2 and right at
// ±Value/2. An equal pair of opposite single-sideband shifts reduces to the
// in-phase signal times a cosine, so only the in-phase all-pass branch is used.

// ApplyPrism applies the prism effect to each stereo channel independently.
func (p *Processor) ApplyPrism(ch int, effect t.Effect, left, right int) (int, int) {
	if ch < 0 || ch >= len(p.shiftStates) {
		return left, right
	}

	state := &p.shiftStates[ch]
	cos, _, wet := state.advance(p, effect)
	inLeft := state.left.inPhase.process(&shiftInPhaseGains, float64(left))
	inRight := state.right.inPhase.process(&shiftInPhaseGains, float64(right))

	outLeft := mixShift(inLeft, inLeft*tripleAngleCos(cos), wet)
	outRight := mixShift(inRight, inRight*cos, wet)
	return state.finish(outLeft, outRight, left, right)
}

// ApplyPrismMono is ApplyPrism with the same sample on both channels.
func (p *Processor) ApplyPrismMono(ch int, effect t.Effect, sample int) (int, int) {
	if ch < 0 || ch >= len(p.shiftStates) {
		return sample, sample
	}

	state := &p.shiftStates[ch]
	cos, _, wet := state.advance(p, effect)
	inPhase := state.left.inPhase.process(&shiftInPhaseGains, float64(sample))

	outLeft := mixShift(inPhase, inPhase*tripleAngleCos(cos), wet)
	outRight := mixShift(inPhase, inPhase*cos, wet)
	return state.finish(outLeft, outRight, sample, sample)
}

func tripleAngleCos(cos float64) float64 {
	return cos * (4*cos*cos - 3)
}
