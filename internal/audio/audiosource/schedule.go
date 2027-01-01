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
	silence     int64 // elapsed frames since entry or the last completed play
	delayFrames int64
	rate        int
	speed       float64
	stretch     speechStretch
}

func newScheduledAudio(audio *Audio, schedule t.Schedule, sampleRate int) *scheduledAudio {
	return &scheduledAudio{
		audio:       audio,
		plays:       schedule.Plays(),
		everyFrames: secondsToFrames(schedule.Every, sampleRate),
		phase:       phaseWaiting,
		delayFrames: secondsToFrames(schedule.Delay, sampleRate),
		rate:        sampleRate,
		speed:       1,
	}
}

func secondsToFrames(seconds float64, sampleRate int) int64 {
	return int64(math.Round(seconds * float64(sampleRate)))
}

func (sa *scheduledAudio) configure(schedule t.Schedule, speed float64) {
	sa.plays = schedule.Plays()
	sa.delayFrames = secondsToFrames(schedule.Delay, sa.rate)
	sa.everyFrames = secondsToFrames(schedule.Every, sa.rate)
	sa.speed = speed
}

func (sa *scheduledAudio) ReadSamplesAt(index int, samples []int, numSamples int) (int, error) {
	numSamples = min(numSamples, len(samples))
	pos := 0
	for pos < numSamples {
		switch sa.phase {
		case phaseWaiting:
			if sa.played >= sa.plays {
				sa.phase = phaseDone
				continue
			}
			wait := sa.everyFrames
			if sa.played == 0 {
				wait = sa.delayFrames
			}
			n := int(min(max(0, wait-sa.silence)*stereoChannels, int64(numSamples-pos)))
			zeroSamples(samples[pos : pos+n])
			pos += n
			sa.silence += int64(n / stereoChannels)
			if sa.silence < wait || pos == numSamples {
				continue
			}
			if err := sa.audio.SelectAudio(index); err != nil {
				return pos, err
			}
			sa.stretch.reset()
			sa.phase = phasePlaying
		case phasePlaying:
			n, eof, err := sa.read(index, samples[pos:numSamples])
			pos += n
			if err != nil {
				return pos, err
			}
			if !eof {
				continue
			}
			sa.played++
			sa.silence = 0
			if sa.played >= sa.plays {
				sa.phase = phaseDone
				continue
			}
			sa.phase = phaseWaiting
		case phaseDone:
			if sa.played < sa.plays {
				sa.phase = phaseWaiting
				continue
			}
			sa.silence += int64((numSamples - pos) / stereoChannels)
			zeroSamples(samples[pos:numSamples])
			pos = numSamples
		}
	}
	return numSamples, nil
}

func (sa *scheduledAudio) read(index int, samples []int) (int, bool, error) {
	if sa.speed == 1 && !sa.stretch.active {
		n, eof, err := sa.audio.ReadFiniteAt(index, samples, len(samples))
		sa.stretch.position += float64(n / stereoChannels)
		return n, eof, err
	}
	return sa.stretch.read(sa.audio, index, samples, sa.rate, sa.speed)
}

func (sa *scheduledAudio) Close() error {
	return sa.audio.Close()
}
