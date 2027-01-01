// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package effects

import t "github.com/synapseq-foundation/synapseq/v4/internal/types"

const (
	modulationSlewTimeMs = 8.0
	panSlewTimeMs        = 2.0
)

type Processor struct {
	sampleRate         int
	waveTables         [][]int
	modulationMaxDelta float64
	panMaxDelta        float64
	shiftSmoothing     float64
	shiftStates        [t.NumberOfChannels]shiftState
}

func NewProcessor(sampleRate int, waveTables [][]int) *Processor {
	processor := &Processor{sampleRate: sampleRate, waveTables: waveTables}
	processor.modulationMaxDelta = processor.effectSlewMaxDelta(modulationSlewTimeMs)
	processor.panMaxDelta = 2 * processor.effectSlewMaxDelta(panSlewTimeMs)
	processor.shiftSmoothing = shiftSmoothingCoefficient(sampleRate)
	return processor
}

// SetWaveTables supplies the native renderer's per-channel table slots before rendering.
func (p *Processor) SetWaveTables(tables [][]int) { p.waveTables = tables }
