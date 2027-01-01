// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
	"golang.org/x/term"
)

// Progress displays consumed audio frames, independently of render speed.
// Render calls come from the render loop; SetPaused may come from another
// goroutine; mu serializes them.
type Progress struct {
	mu          sync.Mutex
	out         io.Writer
	colors      bool
	totalMs     int
	totalFrames int64
	terminal    bool
	size        func() (int, int)
	periods     []t.Period
	lastLines   []int
	now         func() time.Time
	lastUpdate  time.Time
	controls    PlaybackControls
	paused      bool
	finished    bool
	volume      int
	muteMask    uint32
	soloMask    uint32
	frames      int64
	segments    []timelineSegment
}

// ProgressOptions configures a progress display.
type ProgressOptions struct {
	// Out receives the display; nil disables it.
	Out    io.Writer
	Colors bool
	// TotalMs and TotalFrames are the sequence duration and audio length.
	TotalMs     int
	TotalFrames int64
	// Periods drive the preset title and timeline.
	Periods []t.Period
	// Controls selects the playback key hints in the bottom border.
	Controls PlaybackControls
}

// NewProgress creates a progress display.
func NewProgress(opts ProgressOptions) *Progress {
	p := &Progress{
		out:         opts.Out,
		colors:      opts.Colors,
		totalMs:     opts.TotalMs,
		totalFrames: opts.TotalFrames,
		now:         time.Now,
		periods:     opts.Periods,
		controls:    opts.Controls,
		volume:      100,
		segments:    buildSegments(opts.Periods, opts.TotalMs),
	}
	if file, ok := opts.Out.(interface{ Fd() uintptr }); ok && os.Getenv("TERM") != "dumb" && term.IsTerminal(int(file.Fd())) {
		p.terminal = true
		p.size = func() (int, int) {
			width, height, err := term.GetSize(int(file.Fd()))
			if err != nil || width <= 0 || height <= 0 {
				return 80, 24
			}
			return width, height
		}
	}
	return p
}

func (p *Progress) Start() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.out == nil {
		return
	}
	p.lastUpdate = p.now()
	if p.terminal {
		fmt.Fprintln(p.out)
		p.draw(0, false)
	} else {
		fmt.Fprintf(p.out, "Rendering audio: 0%%  %s / %s\n", progressTime(0), progressTime(p.totalMs))
	}
}

func (p *Progress) Update(frames int64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.out == nil || !p.terminal {
		return
	}
	now := p.now()
	if now.Sub(p.lastUpdate) < 100*time.Millisecond {
		return
	}
	p.lastUpdate = now
	p.draw(frames, false)
}

func (p *Progress) Finish(frames int64, success bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.out == nil {
		return
	}
	// The final state is never paused, including a playback stopped while paused.
	p.paused = false
	p.finished = true
	complete := success && frames >= p.totalFrames
	if p.terminal {
		p.draw(frames, complete)
		return
	}
	percent, elapsed := p.values(frames, complete)
	label := "Audio rendering failed"
	if complete {
		label = "Audio rendered"
	}
	fmt.Fprintf(p.out, "%s: %d%%  %s / %s\n", label, percent, progressTime(elapsed), progressTime(p.totalMs))
}

// SetPaused redraws the bar with or without the paused marker.
func (p *Progress) SetPaused(paused bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.paused == paused {
		return
	}
	p.paused = paused
	if p.out != nil && p.terminal {
		p.draw(p.frames, false)
	}
}

// SetVolume redraws the footer with the playback volume percentage.
func (p *Progress) SetVolume(volume int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.volume == volume {
		return
	}
	p.volume = volume
	if p.out != nil && p.terminal {
		p.draw(p.frames, false)
	}
}

// SetChannelMix redraws the status display with the active channel mute and solo masks.
func (p *Progress) SetChannelMix(muteMask, soloMask uint32) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.muteMask == muteMask && p.soloMask == soloMask {
		return
	}
	p.muteMask = muteMask
	p.soloMask = soloMask
	if p.out != nil && p.terminal {
		p.draw(p.frames, false)
	}
}

func (p *Progress) values(frames int64, complete bool) (int, int) {
	if complete {
		return 100, p.totalMs
	}
	if p.totalFrames <= 0 {
		return 0, 0
	}
	ratio := min(1.0, max(0.0, float64(frames)/float64(p.totalFrames)))
	// Only Finish may announce completion.
	return min(99, int(ratio*100)), int(ratio * float64(p.totalMs))
}

// draw leaves the cursor on a blank row below the component. This also lets
// terminals reflow every component row on resize (the cursor row is often
// excluded from reflow). Only previously drawn rows are erased.
func (p *Progress) draw(frames int64, complete bool) {
	p.frames = frames
	width, height := p.size()
	width = max(1, width)
	percent, elapsed := p.values(frames, complete)
	lines := p.layout(percent, elapsed, width, height)
	rows := 0
	for _, columns := range p.lastLines {
		rows += max(1, (columns+width-1)/width)
	}
	// Rows scrolled out by a height reduction are no longer addressable.
	rows = min(rows, max(0, height-1))
	var output strings.Builder
	if rows > 0 {
		for row := 0; row < rows; row++ {
			output.WriteString("\x1b[1A\r\x1b[2K")
		}
	}
	p.lastLines = p.lastLines[:0]
	for _, line := range lines {
		output.WriteString(line.text)
		output.WriteString("\r\n")
		p.lastLines = append(p.lastLines, line.columns)
	}
	fmt.Fprint(p.out, output.String())
}

// SetTimeline updates the displayed durations after a live period edit.
func (p *Progress) SetTimeline(periods []t.Period, totalMs int, totalFrames int64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.periods = periods
	p.totalMs = totalMs
	p.totalFrames = totalFrames
	p.segments = buildSegments(periods, totalMs)
}
