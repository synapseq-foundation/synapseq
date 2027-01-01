// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"context"
	"os"
	"os/signal"
	"sync"
	"time"

	synapseq "github.com/synapseq-foundation/synapseq/v4/core"
	"github.com/synapseq-foundation/synapseq/v4/internal/audio/status"
	"github.com/synapseq-foundation/synapseq/v4/internal/diag"
	"github.com/synapseq-foundation/synapseq/v4/internal/loaded"
	"github.com/synapseq-foundation/synapseq/v4/realtime"
)

// playbackVolumeStep is the playback volume change for each + or - key press.
const playbackVolumeStep = 10

const (
	keyCtrlM = 0x0d
	keyCtrlR = 0x12
	keyCtrlS = 0x13
	keyEsc   = 0x1b

	defaultChannelDigitTimeout = 400 * time.Millisecond
)

type channelKeyMode uint8

const (
	channelKeyIdle channelKeyMode = iota
	channelKeyPendingMute
	channelKeyPendingSolo
	channelKeyPendingMuteOne
	channelKeyPendingSoloOne
)

type playbackController interface {
	Paused() bool
	Pause()
	Resume()
	Volume() int
	SetVolume(int)
	Mute(int)
	Solo(int)
	Reset()
}

// playNative plays in real time. When stdin is a terminal, space pauses and
// resumes, +/- change the volume, m mutes and unmutes, Ctrl+M+<N> toggles
// channel mute, Ctrl+S+<N> toggles channel solo (N=1..16), and Ctrl+R resets
// all channel mutes and solos.
func playNative(loadedCtx *synapseq.LoadedContext) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	keys := newPlaybackKeys(os.Stdin)
	if keys != nil {
		defer keys.Close()
	}

	var screen *playbackScreen
	options := loaded.Status(loadedCtx)
	if options.Controls != status.NoPlaybackControls {
		options.Controls = status.StopControl
		if keys != nil {
			options.Controls = status.KeyboardControls
		}
	}
	// Local playback reports on stderr and -get on stdout. Use the same
	// terminal and writer for both the progress display and the editor.
	output := os.Stderr
	if statusFile, ok := options.Output.(*os.File); ok && isTerminalInput(statusFile) {
		output = statusFile
	}
	if keys != nil && os.Getenv("TERM") != "dumb" && isTerminalInput(output) {
		if restore, err := enableEditorTerminal(int(os.Stdin.Fd()), int(output.Fd())); err == nil {
			defer restore()
			screen = &playbackScreen{file: output, progress: options.Progress}
			defer screen.close()
			if options.Output == output {
				options.Output = screen
			}
			if options.Controls == status.KeyboardControls {
				options.Controls = status.EditorControls
			}
		}
	}

	playback, err := realtime.StartPlayback(ctx, loaded.WithStatus(loadedCtx, options))
	if err == nil {
		if keys != nil {
			err = runPlaybackControls(ctx, keys, playback, screen)
		} else {
			err = playback.Wait()
		}
	}

	if err != nil {
		if ctx.Err() != nil {
			return diag.Wrap(diag.KindIO, "playback was canceled", ctx.Err())
		}
		return diag.Wrap(diag.KindIO, "native playback failed", err)
	}
	return nil
}

// playbackKeyHandler applies playback keys: space pauses and resumes, + or =
// raises the volume, - lowers it, m mutes and unmutes global playback volume,
// Ctrl+M+<N> toggles mute on channel N (1..16), Ctrl+S+<N> toggles solo on
// channel N (1..16), and Ctrl+R clears all channel mutes and solos.
type playbackKeyHandler struct {
	mu           sync.Mutex
	playback     playbackController
	muted        bool
	mutedVolume  int
	mode         channelKeyMode
	digitTimeout time.Duration
	timer        *time.Timer
	timerSeq     uint64
}

func newPlaybackKeyHandler(playback playbackController) *playbackKeyHandler {
	return &playbackKeyHandler{
		playback:     playback,
		digitTimeout: defaultChannelDigitTimeout,
	}
}

// Close cancels any pending channel disambiguation timer.
func (h *playbackKeyHandler) Close() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.stopTimerLocked()
	h.mode = channelKeyIdle
}

// handle applies one key byte from the terminal.
func (h *playbackKeyHandler) handle(key byte) {
	h.mu.Lock()
	defer h.mu.Unlock()

	switch h.mode {
	case channelKeyPendingMute, channelKeyPendingSolo:
		isMute := h.mode == channelKeyPendingMute
		switch {
		case key == keyEsc:
			h.mode = channelKeyIdle
			return
		case key == keyCtrlM:
			h.mode = channelKeyPendingMute
			return
		case key == keyCtrlS:
			h.mode = channelKeyPendingSolo
			return
		case key == keyCtrlR:
			h.mode = channelKeyIdle
			h.playback.Reset()
			return
		case key >= '2' && key <= '9':
			h.mode = channelKeyIdle
			h.applyChannelActionLocked(isMute, int(key-'0'))
			return
		case key == '1':
			if isMute {
				h.mode = channelKeyPendingMuteOne
			} else {
				h.mode = channelKeyPendingSoloOne
			}
			h.startDigitTimerLocked(isMute)
			return
		default:
			h.mode = channelKeyIdle
			h.handleIdleLocked(key)
			return
		}

	case channelKeyPendingMuteOne, channelKeyPendingSoloOne:
		isMute := h.mode == channelKeyPendingMuteOne
		h.stopTimerLocked()
		h.mode = channelKeyIdle
		if key >= '0' && key <= '6' {
			h.applyChannelActionLocked(isMute, 10+int(key-'0'))
			return
		}
		// Any other key finalizes channel 1 and is then processed normally.
		h.applyChannelActionLocked(isMute, 1)
		h.handleIdleLocked(key)
		return

	default:
		h.handleIdleLocked(key)
	}
}

func (h *playbackKeyHandler) handleIdleLocked(key byte) {
	switch key {
	case keyCtrlM:
		h.mode = channelKeyPendingMute
	case keyCtrlS:
		h.mode = channelKeyPendingSolo
	case keyCtrlR:
		h.playback.Reset()
	case ' ':
		if h.playback.Paused() {
			h.playback.Resume()
		} else {
			h.playback.Pause()
		}
	case '+', '=':
		h.changeVolumeLocked(playbackVolumeStep)
	case '-':
		h.changeVolumeLocked(-playbackVolumeStep)
	case 'm', 'M':
		if h.muted {
			h.muted = false
			h.playback.SetVolume(h.mutedVolume)
		} else {
			h.muted = true
			h.mutedVolume = h.playback.Volume()
			h.playback.SetVolume(0)
		}
	}
}

func (h *playbackKeyHandler) applyChannelActionLocked(isMute bool, ch int) {
	if isMute {
		h.playback.Mute(ch)
		return
	}
	h.playback.Solo(ch)
}

func (h *playbackKeyHandler) startDigitTimerLocked(isMute bool) {
	h.stopTimerLocked()
	seq := h.timerSeq
	timeout := h.digitTimeout
	if timeout <= 0 {
		timeout = defaultChannelDigitTimeout
	}
	h.timer = time.AfterFunc(timeout, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		if h.timerSeq != seq {
			return
		}
		if h.mode != channelKeyPendingMuteOne && h.mode != channelKeyPendingSoloOne {
			return
		}
		h.timer = nil
		h.mode = channelKeyIdle
		h.applyChannelActionLocked(isMute, 1)
	})
}

func (h *playbackKeyHandler) stopTimerLocked() {
	h.timerSeq++
	if h.timer != nil {
		h.timer.Stop()
		h.timer = nil
	}
}

// changeVolumeLocked steps the volume; while muted it steps from the saved volume and unmutes.
func (h *playbackKeyHandler) changeVolumeLocked(step int) {
	volume := h.playback.Volume()
	if h.muted {
		h.muted = false
		volume = h.mutedVolume
	}
	h.playback.SetVolume(volume + step)
}
