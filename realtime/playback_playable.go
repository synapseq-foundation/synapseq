// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

//go:build playable

package realtime

import (
	"context"
	"fmt"
	"github.com/synapseq-foundation/synapseq/v4/core"
	"github.com/synapseq-foundation/synapseq/v4/internal/loaded"
	"io"
	"sync"
	"time"

	"github.com/ebitengine/oto/v3"
	"github.com/synapseq-foundation/synapseq/v4/internal/audio"
)

// playPollInterval controls how often playback checks for completion or cancellation.
const playPollInterval = 10 * time.Millisecond

// Oto allows only one context per process, so it is created once and reused.
var (
	otoMu         sync.Mutex
	otoCtx        *oto.Context
	otoSampleRate int
)

// audioContext returns the process-wide Oto context for sampleRate.
func audioContext(sampleRate int) (*oto.Context, error) {
	otoMu.Lock()
	defer otoMu.Unlock()

	if otoCtx != nil {
		if otoSampleRate != sampleRate {
			return nil, fmt.Errorf("native playback is already initialized at %d Hz; cannot play at %d Hz in the same process", otoSampleRate, sampleRate)
		}
		return otoCtx, nil
	}

	ctx, ready, err := oto.NewContext(&oto.NewContextOptions{
		SampleRate:   sampleRate,
		ChannelCount: 2,
		Format:       oto.FormatSignedInt16LE,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to initialize audio device: %w", err)
	}
	<-ready
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("failed to initialize audio device: %w", err)
	}

	otoCtx = ctx
	otoSampleRate = sampleRate
	return otoCtx, nil
}

// Playback is a native playback started by StartPlayback.
type Playback struct {
	renderer  *audio.AudioRenderer
	edits     *audio.TrackEdits
	player    *oto.Player
	pipe      *io.PipeReader
	renderErr chan error
	done      chan struct{}
	err       error

	mu     sync.Mutex
	paused bool
	closed bool
	volume int
}

// StartPlayback starts playing the sequence in real time on the default audio
// output device and returns without waiting for it to finish. Cancel ctx to stop
// playback; call Wait for the result.
//
// Native playback is available only in builds with the "playable" tag.
func StartPlayback(ctx context.Context, lc *core.LoadedContext) (*Playback, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if lc == nil {
		return nil, fmt.Errorf("loaded sequence is nil")
	}
	sampleRate := lc.SampleRate()
	if sampleRate <= 0 {
		return nil, fmt.Errorf("invalid sample rate: %d", sampleRate)
	}

	audioCtx, err := audioContext(sampleRate)
	if err != nil {
		return nil, err
	}

	renderer, err := loaded.NewRenderer(lc)
	if err != nil {
		return nil, err
	}

	// The pipe gives backpressure: rendering only advances as the device consumes audio.
	pr, pw := io.Pipe()
	p := &Playback{renderer: renderer, edits: renderer.EnableTrackEdits(), pipe: pr, renderErr: make(chan error, 1), done: make(chan struct{}), volume: MaxPlaybackVolume}
	go func() {
		err := renderer.RenderRaw(pw)
		p.edits.Close()
		pw.CloseWithError(err)
		p.renderErr <- err
	}()

	p.player = audioCtx.NewPlayer(pr)
	p.player.Play()
	go p.run(ctx, audioCtx)
	return p, nil
}

// Pause pauses playback. Rendering and status output stop until Resume.
func (p *Playback) Pause() {
	p.mu.Lock()
	defer p.mu.Unlock()
	// A player that is no longer playing has finished; pausing it would block Wait.
	if p.closed || p.paused || !p.player.IsPlaying() {
		return
	}
	p.player.Pause()
	p.paused = true
	p.renderer.SetPaused(true)
}

// Resume continues a paused playback without a gap.
func (p *Playback) Resume() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed || !p.paused {
		return
	}
	p.player.Play()
	p.paused = false
	p.renderer.SetPaused(false)
}

// SetVolume sets the playback volume as a percentage of the sequence volume,
// from 0 (mute) to MaxPlaybackVolume; values outside that range are clamped. It
// takes effect immediately, also while paused, and never changes the sequence's
// own @volume.
func (p *Playback) SetVolume(percent int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	percent = clampPlaybackVolume(percent)
	if p.closed || p.volume == percent {
		return
	}
	p.volume = percent
	p.player.SetVolume(float64(percent) / MaxPlaybackVolume)
	p.renderer.SetPlaybackVolume(percent)
}

// Volume reports the playback volume percentage.
func (p *Playback) Volume() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.volume
}

// Mute toggles mute for 1-based channel ch (1..16). Out-of-range values are ignored.
func (p *Playback) Mute(ch int) {
	p.mu.Lock()
	closed := p.closed
	p.mu.Unlock()
	if closed {
		return
	}
	p.renderer.ToggleMute(ch)
}

// Solo toggles solo for 1-based channel ch (1..16). Out-of-range values are ignored.
// Solo follows standard DAW behavior: while any channel is soloed, only soloed
// channels are audible.
func (p *Playback) Solo(ch int) {
	p.mu.Lock()
	closed := p.closed
	p.mu.Unlock()
	if closed {
		return
	}
	p.renderer.ToggleSolo(ch)
}

// Reset clears all channel mutes and solos, returning all channels to normal.
func (p *Playback) Reset() {
	p.mu.Lock()
	closed := p.closed
	p.mu.Unlock()
	if closed {
		return
	}
	p.renderer.ResetChannelMix()
}

// Muted reports whether 1-based channel ch (1..16) is muted.
func (p *Playback) Muted(ch int) bool {
	return p.renderer.Muted(ch)
}

// Soloed reports whether 1-based channel ch (1..16) is soloed.
func (p *Playback) Soloed(ch int) bool {
	return p.renderer.Soloed(ch)
}

// Paused reports whether playback is paused.
func (p *Playback) Paused() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.paused
}

// Wait blocks until playback finishes, rendering fails, or ctx is canceled, in
// which case it returns ctx.Err().
func (p *Playback) Wait() error {
	<-p.done
	return p.err
}

func (p *Playback) run(ctx context.Context, audioCtx *oto.Context) {
	defer close(p.done)
	defer p.player.Close()
	defer p.markClosed()

	ticker := time.NewTicker(playPollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			p.player.Pause()
			// Closing the pipe also unblocks a render waiting on a paused player.
			p.pipe.CloseWithError(ctx.Err())
			<-p.renderErr
			p.err = ctx.Err()
			return
		case <-ticker.C:
			if !p.finished() {
				continue
			}
			p.pipe.Close()
			p.err = playbackResult(<-p.renderErr, p.player, audioCtx)
			return
		}
	}
}

// finished reports whether the player drained all audio; a paused player is not finished.
func (p *Playback) finished() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return !p.paused && !p.player.IsPlaying()
}

func (p *Playback) markClosed() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.closed = true
}

func playbackResult(renderErr error, player *oto.Player, audioCtx *oto.Context) error {
	if renderErr != nil {
		return renderErr
	}
	if err := player.Err(); err != nil {
		return fmt.Errorf("audio playback failed: %w", err)
	}
	if err := audioCtx.Err(); err != nil {
		return fmt.Errorf("audio device failed: %w", err)
	}
	return nil
}

// Tracks returns an independent snapshot of the active channels. It returns
// no tracks before the first rendered block or after rendering completes.
func (p *Playback) Tracks() []Track {
	if p == nil || p.edits == nil {
		return nil
	}
	return p.trackSnapshots(p.edits)
}

// SetTrackParameter sets the effective value now. The resulting offset follows
// the track through compatible periods until reset or a crossfade.
func (p *Playback) SetTrackParameter(ref TrackRef, param TrackParameter, value float64) error {
	if p == nil || ref.session != p || p.edits == nil {
		return ErrTrackUnavailable
	}
	return p.edits.Set(ref.period, ref.channel, audio.TrackParameter(param), value)
}

// ResetTrackParameter clears the live offset for this parameter.
func (p *Playback) ResetTrackParameter(ref TrackRef, param TrackParameter) error {
	if p == nil || ref.session != p || p.edits == nil {
		return ErrTrackUnavailable
	}
	return p.edits.Reset(ref.period, ref.channel, audio.TrackParameter(param))
}

// CurrentPeriod reports the active period, including pending duration changes.
func (p *Playback) CurrentPeriod() (Period, bool) {
	if p == nil || p.edits == nil {
		return Period{}, false
	}
	index, duration, ok := p.edits.PeriodDuration()
	steps, maximum, points := p.edits.PeriodCurve(index)
	return Period{Index: index, Duration: time.Duration(duration) * time.Millisecond, Steps: steps, MaxSteps: maximum, CurvePoints: points}, ok
}

// StepPeriodDuration changes the period duration by one minute. Step is -1 or 1.
func (p *Playback) StepPeriodDuration(index, step int) error {
	if p == nil || p.edits == nil {
		return ErrTrackUnavailable
	}
	return p.edits.StepPeriodDuration(index, step)
}

// StepPeriodCurve adjusts the step count (-1) or a custom curve point.
func (p *Playback) StepPeriodCurve(index, point, step int) error {
	if p == nil || p.edits == nil {
		return ErrTrackUnavailable
	}
	return p.edits.StepPeriodCurve(index, point, step)
}

// TrackShape reports editable points for the selected track.
func (p *Playback) TrackShape(ref TrackRef) (TrackShape, error) {
	if p == nil || ref.session != p || p.edits == nil {
		return TrackShape{}, ErrTrackUnavailable
	}
	shape, err := p.edits.Shape(ref.period, ref.channel)
	result := TrackShape{Waveform: shape.Waveform}
	for _, point := range shape.Space {
		result.Path = append(result.Path, [3]float64{point.X, point.Y, point.Z})
	}
	return result, err
}

// StepTrackShape adjusts one point. Axis -1 selects waveform and 0..2 select X/Y/Z.
func (p *Playback) StepTrackShape(ref TrackRef, point, axis, step int) error {
	if p == nil || ref.session != p || p.edits == nil {
		return ErrTrackUnavailable
	}
	return p.edits.StepShape(ref.period, ref.channel, point, axis, step)
}
