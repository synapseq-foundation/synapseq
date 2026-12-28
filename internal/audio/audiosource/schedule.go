// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package audiosource

import (
	"math"

	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

type schedulePhase int

const (
	phaseWaiting schedulePhase = iota
	phasePlaying
	phaseDone
)

// scheduledAudio plays a finite source on a clip schedule: it waits for the
// delay, plays the source to its end, then waits every seconds before each
// repetition, and stays silent once all plays are done.
type scheduledAudio struct {
	audio       *Audio
	plays       int
	everyFrames int64
	played      int
	phase       schedulePhase
	silence     int64 // remaining silent frames while waiting
}

func newScheduledAudio(audio *Audio, schedule t.ClipSchedule, sampleRate int) *scheduledAudio {
	return &scheduledAudio{
		audio:       audio,
		plays:       schedule.Plays(),
		everyFrames: secondsToFrames(schedule.Every, sampleRate),
		phase:       phaseWaiting,
		silence:     secondsToFrames(schedule.Delay, sampleRate),
	}
}

func secondsToFrames(seconds float64, sampleRate int) int64 {
	return int64(math.Round(seconds * float64(sampleRate)))
}

func (sa *scheduledAudio) ReadSamplesAt(index int, samples []int, numSamples int) (int, error) {
	numSamples = min(numSamples, len(samples))
	pos := 0
	for pos < numSamples {
		switch sa.phase {
		case phaseWaiting:
			n := int(min(sa.silence*stereoChannels, int64(numSamples-pos)))
			zeroSamples(samples[pos : pos+n])
			pos += n
			sa.silence -= int64(n / stereoChannels)
			if sa.silence > 0 {
				continue
			}
			if err := sa.audio.SelectAudio(index); err != nil {
				return pos, err
			}
			sa.phase = phasePlaying
		case phasePlaying:
			n, eof, err := sa.audio.ReadFiniteAt(index, samples[pos:numSamples], numSamples-pos)
			pos += n
			if err != nil {
				return pos, err
			}
			if !eof {
				continue
			}
			sa.played++
			if sa.played >= sa.plays {
				sa.phase = phaseDone
				continue
			}
			sa.silence = sa.everyFrames
			sa.phase = phaseWaiting
		case phaseDone:
			zeroSamples(samples[pos:numSamples])
			pos = numSamples
		}
	}
	return numSamples, nil
}

func (sa *scheduledAudio) Close() error {
	return sa.audio.Close()
}
