// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package audio

import (
	"fmt"
	"slices"

	audiostatus "github.com/synapseq-foundation/synapseq/v4/internal/audio/status"
	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

type renderRuntime struct {
	renderer      *AudioRenderer
	consume       func(samples []int) error
	status        *audiostatus.Reporter
	progress      *audiostatus.Progress
	samples       []int
	totalFrames   int64
	chunkFrames   int64
	framesWritten int64
	periodIdx     int
}

func newRenderRuntime(renderer *AudioRenderer, consume func(samples []int) error) *renderRuntime {
	runtime := &renderRuntime{
		renderer:    renderer,
		consume:     consume,
		samples:     make([]int, t.BufferSize*audioChannels),
		totalFrames: renderer.plan.totalFrames,
		chunkFrames: int64(t.BufferSize),
	}

	if renderer.StatusOutput != nil {
		if renderer.Progress {
			runtime.progress = audiostatus.NewProgress(audiostatus.ProgressOptions{
				Out:         renderer.StatusOutput,
				Colors:      renderer.Colors,
				TotalMs:     durationMs(renderer.periods),
				TotalFrames: runtime.totalFrames,
				Periods:     slices.Clone(renderer.periods),
				Controls:    renderer.PlaybackControls,
			})
			renderer.attachProgress(runtime.progress)
		} else {
			runtime.status = audiostatus.NewReporter(renderer.StatusOutput, renderer.Colors)
		}
	}

	return runtime
}

func (rr *renderRuntime) run() (err error) {
	if rr.progress != nil {
		rr.progress.Start()
		defer func() { rr.progress.Finish(rr.framesWritten, err == nil) }()
	}
	if rr.status != nil {
		defer rr.status.FinalStatus()
	}

	for {
		currentTimeMs := rr.currentTimeMs()
		rr.advancePeriod(currentTimeMs)
		if rr.framesWritten >= rr.totalFrames {
			break
		}
		if err := rr.syncAndPrepare(currentTimeMs); err != nil {
			return err
		}
		rr.reportPeriodChange()

		data, framesToWrite := rr.mixCurrentChunk()
		if err := rr.externalAudioError(); err != nil {
			return err
		}
		if err := rr.consumeChunk(data); err != nil {
			return err
		}

		rr.framesWritten += framesToWrite
		rr.reportProgress(currentTimeMs)
		if rr.progress != nil {
			rr.progress.Update(rr.framesWritten)
		}
	}

	return nil
}

func (rr *renderRuntime) currentTimeMs() int {
	return int((float64(rr.framesWritten) * 1000.0) / float64(rr.renderer.SampleRate))
}

func (rr *renderRuntime) advancePeriod(currentTimeMs int) {
	if edits := rr.renderer.trackEdits; edits != nil {
		var changed bool
		rr.periodIdx, changed = edits.advancePeriod(rr.periodIdx, currentTimeMs)
		if changed {
			rr.totalFrames = rr.renderer.plan.totalFrames
			if rr.progress != nil {
				rr.progress.SetTimeline(slices.Clone(rr.renderer.periods), durationMs(rr.renderer.periods), rr.totalFrames)
			}
		}
		return
	}
	rr.periodIdx = rr.renderer.plan.periodIndexAt(currentTimeMs, rr.periodIdx)
}

func (rr *renderRuntime) syncAndPrepare(currentTimeMs int) error {
	cue := rr.renderer.plan.cueWithEdits(rr.periodIdx, currentTimeMs, rr.renderer.trackEdits)
	rr.renderer.applyCueSignalState(cue)
	rr.renderer.syncEngine.Sync(rr.renderer.channels[:], cue)
	if rr.renderer.ambianceState != nil {
		rr.renderer.ambianceState.CollectActiveIndices(rr.renderer.channels[:])
		rr.renderer.ambianceState.PrepareBuffers(t.BufferSize)
	}
	if rr.renderer.musicState != nil {
		rr.renderer.musicState.CollectActiveIndices(rr.renderer.channels[:])
		rr.renderer.musicState.PrepareBuffers(t.BufferSize)
	}
	if rr.renderer.trackEdits != nil {
		period := rr.renderer.plan.periods[rr.periodIdx]
		rr.renderer.speakState.UpdateLiveSchedules(rr.renderer.channels[:], period)
		rr.renderer.clipState.UpdateLiveSchedules(rr.renderer.channels[:], period)
	}
	if rr.renderer.speakState != nil {
		rr.renderer.speakState.CollectActiveIndices(rr.renderer.channels[:])
		rr.renderer.speakState.PrepareBuffers(t.BufferSize)
	}
	if rr.renderer.clipState != nil {
		rr.renderer.clipState.CollectActiveIndices(rr.renderer.channels[:])
		rr.renderer.clipState.PrepareBuffers(t.BufferSize)
	}

	return rr.externalAudioError()
}

func (rr *renderRuntime) externalAudioError() error {
	if err := rr.renderer.ambianceState.Err(); err != nil {
		return fmt.Errorf("ambiance audio: %w", err)
	}
	if err := rr.renderer.musicState.Err(); err != nil {
		return fmt.Errorf("music audio: %w", err)
	}
	if err := rr.renderer.speakState.Err(); err != nil {
		return fmt.Errorf("speak audio: %w", err)
	}
	if err := rr.renderer.clipState.Err(); err != nil {
		return fmt.Errorf("clip audio: %w", err)
	}
	return nil
}

func (rr *renderRuntime) reportPeriodChange() {
	if rr.status != nil {
		rr.status.CheckPeriodChange(rr.statusView(), rr.periodIdx)
	}
}

func (rr *renderRuntime) mixCurrentChunk() ([]int, int64) {
	data := rr.renderer.mix(rr.samples)
	framesToWrite := rr.chunkFrames

	if remain := rr.totalFrames - rr.framesWritten; remain < rr.chunkFrames {
		framesToWrite = remain
		data = data[:remain*audioChannels]
	}

	return data, framesToWrite
}

func (rr *renderRuntime) consumeChunk(data []int) error {
	if rr.consume == nil {
		return nil
	}

	if err := rr.consume(data); err != nil {
		return fmt.Errorf("failed to consume audio buffer: %w", err)
	}

	return nil
}

func (rr *renderRuntime) reportProgress(currentTimeMs int) {
	if rr.status != nil && rr.status.ShouldUpdateStatus() {
		rr.status.DisplayStatus(rr.statusView(), currentTimeMs)
	}
}

func (rr *renderRuntime) statusView() audiostatus.View {
	return audiostatus.View{
		Periods:  rr.renderer.periods,
		Channels: rr.renderer.channels[:],
	}
}
