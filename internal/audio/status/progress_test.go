// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"bytes"
	"regexp"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

func TestProgressLayout(t *testing.T) {
	p := NewProgress(ProgressOptions{TotalMs: 600000, TotalFrames: 100})
	for _, width := range []int{80, 48, 25, 12, 3, 1, 0} {
		line := p.line(40, 240000, width)
		if utf8.RuneCountInString(line) > width {
			t.Fatalf("width %d: %q", width, line)
		}
		if width == 80 && (!strings.Contains(line, "00:04:00 / 00:10:00") || !strings.Contains(line, "█")) {
			t.Fatal(line)
		}
		if width == 25 && strings.Contains(line, "00:") {
			t.Fatal(line)
		}
	}
	p.colors = true
	if !strings.Contains(p.line(40, 240000, 80), "\x1b[") {
		t.Fatal("missing colors")
	}
}

func TestProgressLifecycle(t *testing.T) {
	for _, success := range []bool{true, false} {
		var out bytes.Buffer
		p := NewProgress(ProgressOptions{Out: &out, Colors: true, TotalMs: 1000, TotalFrames: 100})
		p.Start()
		p.Update(50)
		p.Finish(100, success)
		got := out.String()
		if strings.Count(got, "\n") != 2 || strings.ContainsAny(got, "\r\x1b") {
			t.Fatal(got)
		}
		if success != strings.Contains(got, "100%") {
			t.Fatal(got)
		}
	}
	var out bytes.Buffer
	p := NewProgress(ProgressOptions{Out: &out})
	p.Start()
	p.Finish(0, true)
	if !strings.Contains(out.String(), "100%") {
		t.Fatal(out.String())
	}
}

func TestProgressThrottleAndResize(t *testing.T) {
	var out bytes.Buffer
	p := NewProgress(ProgressOptions{Out: &out, TotalMs: 1000, TotalFrames: 100})
	now := time.Unix(1, 0)
	width := 80
	p.now = func() time.Time { return now }
	p.terminal = true
	p.size = func() (int, int) { return width, 24 }
	p.Start()
	initial := out.Len()
	now = now.Add(99 * time.Millisecond)
	p.Update(20)
	if out.Len() != initial {
		t.Fatal("updated too early")
	}
	width = 10
	now = now.Add(time.Millisecond)
	p.Update(50)
	if !strings.HasSuffix(out.String(), "\r\x1b[2K50%\r\n") {
		t.Fatal(out.String())
	}
	p.Finish(100, true)
	if !strings.HasSuffix(out.String(), "100%\r\n") {
		t.Fatal(out.String())
	}
}

func TestProgressDumbTerminal(t *testing.T) {
	t.Setenv("TERM", "dumb")
	var out bytes.Buffer
	p := NewProgress(ProgressOptions{Out: &out, Colors: true, TotalMs: 1000, TotalFrames: 100})
	if p.terminal {
		t.Fatal("dumb terminal animated")
	}
}

func TestProgressContainerGeometry(tst *testing.T) {
	p := NewProgress(ProgressOptions{TotalMs: 600000, TotalFrames: 100, Periods: []t.Period{{PresetName: "focus-start"}, {Time: 300000, PresetName: "focus-deep"}, {Time: 600000, PresetName: "silence"}}})
	for _, tc := range []struct{ width, height, rows int }{
		{80, 24, 9}, {40, 9, 9}, {200, 50, 9}, {40, 8, 3}, {40, 5, 3}, {80, 4, 1}, {39, 24, 2}, {20, 7, 2}, {19, 24, 1}, {80, 6, 3}, {1, 1, 1},
	} {
		lines := p.layout(40, 240000, tc.width, tc.height)
		if len(lines) != tc.rows {
			tst.Fatalf("%+v: %v", tc, lines)
		}
		for _, line := range lines {
			columns := utf8.RuneCountInString(line.text)
			if columns != line.columns || columns > tc.width-1 {
				tst.Fatalf("%+v: %+v", tc, line)
			}
			if tc.rows >= 3 && (!strings.HasPrefix(line.text, "  ") || columns != tc.width-3) {
				tst.Fatalf("margins: %+v", line)
			}
		}
		if tc.rows == 3 {
			if !strings.HasPrefix(lines[1].text, "  │ ") || !strings.HasSuffix(lines[1].text, " │") {
				tst.Fatal(lines[1])
			}
			title := lines[0].text
			name, _ := p.presetLine(240000, false, tc.width-11)
			if !strings.Contains(title, " "+name+" ") || strings.Contains(lines[1].text, "00:") {
				tst.Fatal(lines)
			}
			parts := strings.Split(title, " "+name+" ")
			left := utf8.RuneCountInString(strings.TrimPrefix(parts[0], "  ╭"))
			right := utf8.RuneCountInString(strings.TrimSuffix(parts[1], "╮"))
			if right-left < 0 || right-left > 1 {
				tst.Fatal("uncentered title", title)
			}

		}
	}
}

func TestProgressPresetTimeline(tst *testing.T) {
	p := NewProgress(ProgressOptions{TotalMs: 3000, TotalFrames: 300, Periods: []t.Period{
		{Time: 0, PresetName: "start"}, {Time: 1000, PresetName: "start"}, {Time: 2000, PresetName: "deep"}, {Time: 3000, PresetName: "silence"},
	}})
	for _, tc := range []struct {
		ms       int
		complete bool
		want     string
	}{
		{0, false, "start"}, {999, false, "start"}, {1000, false, "start → deep"}, {2000, false, "deep → silence"}, {3000, true, "silence"},
	} {
		got, _ := p.presetLine(tc.ms, tc.complete, 50)
		if got != tc.want {
			tst.Fatalf("%+v: %s", tc, got)
		}
	}
	p.periods[0].PresetName = "abcdefghijklmnopqrst"
	p.periods[1].PresetName = "zyxwvutsrqponmlkjihg"
	for width := 0; width < 45; width++ {
		text, columns := p.presetLine(0, false, width)
		if columns > width || columns != utf8.RuneCountInString(text) {
			tst.Fatalf("width %d: %s", width, text)
		}
		if width < 5 && strings.Contains(text, "→") {
			tst.Fatal(text)
		}
	}
	text, _ := p.presetLine(0, false, 15)
	if text != "abcde… → zyxwv…" {
		tst.Fatal(text)
	}
}

func TestProgressContainerColors(tst *testing.T) {
	p := NewProgress(ProgressOptions{Colors: true, TotalMs: 1000, TotalFrames: 100, Periods: []t.Period{{PresetName: "a"}, {Time: 1000, PresetName: "b"}}})
	colored := p.layout(40, 400, 80, 24)
	p.colors = false
	plain := p.layout(40, 400, 80, 24)
	ansi := regexp.MustCompile("\x1b\\[[0-9;]*m")
	for i, line := range colored {
		if ansi.ReplaceAllString(line.text, "") != plain[i].text || !strings.Contains(line.text, "\x1b[") {
			tst.Fatal(line)
		}
	}
}

func TestProgressClearsPreviousRegion(tst *testing.T) {
	var out bytes.Buffer
	p := NewProgress(ProgressOptions{Out: &out, TotalMs: 3000, TotalFrames: 300, Periods: []t.Period{{PresetName: "a"}, {Time: 3000, PresetName: "final"}}})
	width, height := 80, 24
	p.terminal = true
	p.size = func() (int, int) { return width, height }
	p.Start()
	if !strings.HasPrefix(out.String(), "\n  ╭") {
		tst.Fatal(out.String())
	}
	// Each old 77-column box row reflows into two rows at width 39.
	out.Reset()
	width = 39
	p.draw(100, false)
	if strings.Count(out.String(), "\x1b[2K") != 18 || strings.Count(out.String(), "\x1b[1A") != 18 {
		tst.Fatal(out.String())
	}
	out.Reset()
	width = 19
	p.draw(150, false)
	if strings.Count(out.String(), "\x1b[2K") != 3 {
		tst.Fatal(out.String())
	}
	out.Reset()
	width = 80
	p.Finish(300, true)
	if strings.Count(out.String(), "\x1b[2K") != 1 || !strings.Contains(out.String(), "final") || !strings.HasSuffix(out.String(), "╯\r\n") {
		tst.Fatal(out.String())
	}
	if strings.HasPrefix(out.String(), "\n") {
		tst.Fatal("repeated top margin")
	}
}

func TestProgressPausedTitle(tst *testing.T) {
	var out bytes.Buffer
	p := NewProgress(ProgressOptions{Out: &out, TotalMs: 3000, TotalFrames: 300, Periods: []t.Period{{PresetName: "alpha"}, {Time: 3000, PresetName: "beta"}}})
	p.terminal = true
	p.size = func() (int, int) { return 80, 8 } // compact box
	p.Start()
	lines := len(p.lastLines)

	out.Reset()
	p.SetPaused(true)
	if !strings.Contains(out.String(), "╭") || !strings.Contains(out.String(), "paused · alpha → beta") || len(p.lastLines) != lines {
		tst.Fatal(out.String())
	}
	out.Reset()
	p.SetPaused(true)
	if out.Len() != 0 {
		tst.Fatal("redrew an unchanged pause state")
	}
	p.SetPaused(false)
	if strings.Contains(out.String(), "paused") || !strings.Contains(out.String(), "alpha → beta") {
		tst.Fatal(out.String())
	}

	p.SetPaused(true)
	out.Reset()
	p.Finish(300, true)
	if strings.Contains(out.String(), "paused") {
		tst.Fatal("final state kept the paused marker")
	}
}

func TestProgressPausedLayoutsFitWidth(tst *testing.T) {
	p := NewProgress(ProgressOptions{TotalMs: 600000, TotalFrames: 100, Periods: []t.Period{{PresetName: "focus-start"}, {Time: 600000, PresetName: "focus-deep"}}, Controls: KeyboardControls})
	p.paused = true
	for _, width := range []int{1, 5, 12, 19, 20, 25, 39, 40, 45, 80, 120} {
		for _, line := range p.layout(40, 240000, width, 24) {
			if line.columns > width-1 && width > 1 || utf8.RuneCountInString(line.text) != line.columns {
				tst.Fatalf("width %d: %q (%d columns)", width, line.text, line.columns)
			}
		}
	}
	if line := p.layout(40, 240000, 19, 24)[0].text; line != "paused 40%" {
		tst.Fatal(line)
	}
	if line := p.layout(40, 240000, 60, 4)[0].text; !strings.HasPrefix(line, "[") || !strings.Contains(line, "] paused 40%  00:04:00") {
		tst.Fatal(line)
	}
	if line := p.layout(40, 240000, 30, 24)[0].text; !strings.Contains(line, "paused") {
		tst.Fatal(line)
	}
}

func TestProgressControlsFooter(tst *testing.T) {
	periods := []t.Period{{PresetName: "alpha"}, {Time: 1000, PresetName: "beta"}}
	for _, tc := range []struct {
		controls PlaybackControls
		width    int
		hint     string
	}{
		{KeyboardControls, 80, "Ctrl+C Stop · Space Pause · −/+ Vol · M Mute · ^M/^S <N> · ^R Reset"},
		{KeyboardControls, 56, "Ctrl+C Stop · Space Pause · −/+ Volume · M Mute"},
		{StopControl, 80, "Ctrl+C Stop"},
		{StopControl, 45, "Ctrl+C Stop"},
		{KeyboardControls, 55, ""}, // too narrow for the hint: plain border
		{NoPlaybackControls, 80, ""},
	} {
		p := NewProgress(ProgressOptions{TotalMs: 1000, TotalFrames: 100, Periods: periods, Controls: tc.controls})
		for _, height := range []int{24, 8} {
			lines := p.layout(40, 400, tc.width, height)
			footer := lines[len(lines)-1].text
			if utf8.RuneCountInString(footer) != 2+tc.width-1-4 || !strings.HasPrefix(footer, "  ╰") || !strings.HasSuffix(footer, "╯") {
				tst.Fatalf("%d/%d: %q", tc.controls, tc.width, footer)
			}
			if tc.hint == "" && strings.Contains(footer, "Ctrl") || tc.hint != "" && !strings.Contains(footer, " "+tc.hint+" ") {
				tst.Fatalf("%d/%d: %q", tc.controls, tc.width, footer)
			}
			if tc.controls == StopControl && strings.Contains(footer, "Space") {
				tst.Fatalf("stop-only footer mentions space: %q", footer)
			}
		}
	}
}

func TestProgressVolumeFooter(tst *testing.T) {
	var out bytes.Buffer
	p := NewProgress(ProgressOptions{Out: &out, TotalMs: 3000, TotalFrames: 300, Periods: []t.Period{{PresetName: "alpha"}, {Time: 3000, PresetName: "beta"}}, Controls: KeyboardControls})
	p.terminal = true
	p.size = func() (int, int) { return 80, 24 }
	p.Start()
	if !strings.Contains(out.String(), "│  Volume 100% │") {
		tst.Fatal(out.String())
	}
	lines := len(p.lastLines)

	out.Reset()
	p.SetVolume(80)
	if !strings.Contains(out.String(), "│  Volume 80% │") || len(p.lastLines) != lines {
		tst.Fatal(out.String())
	}
	out.Reset()
	p.SetVolume(80)
	if out.Len() != 0 {
		tst.Fatal("redrew an unchanged volume")
	}
	p.SetVolume(0)
	if !strings.Contains(out.String(), "│  Volume 0% │") {
		tst.Fatal(out.String())
	}
}

func TestProgressFooterShowsSpaceAction(tst *testing.T) {
	var out bytes.Buffer
	p := NewProgress(ProgressOptions{Out: &out, TotalMs: 3000, TotalFrames: 300, Periods: []t.Period{{PresetName: "alpha"}}, Controls: KeyboardControls})
	p.terminal = true
	p.size = func() (int, int) { return 80, 24 }
	p.Start()
	if !strings.Contains(out.String(), "· Space Pause ·") {
		tst.Fatal(out.String())
	}
	if !strings.Contains(out.String(), "^M/^S <N> · ^R Reset") {
		tst.Fatalf("expected channel hints at width 80: %s", out.String())
	}
	out.Reset()
	p.SetPaused(true)
	if !strings.Contains(out.String(), "· Space Play ·") || strings.Contains(out.String(), "Space Pause") {
		tst.Fatal(out.String())
	}
}

func TestProgressChannelMixIndicator(tst *testing.T) {
	var out bytes.Buffer
	p := NewProgress(ProgressOptions{Out: &out, TotalMs: 3000, TotalFrames: 300, Periods: []t.Period{{PresetName: "alpha"}}, Controls: KeyboardControls})
	p.terminal = true
	p.size = func() (int, int) { return 80, 24 }
	p.Start()
	if strings.Contains(out.String(), "M:") || strings.Contains(out.String(), "S:") {
		tst.Fatalf("unexpected channel mix indicator when empty: %s", out.String())
	}

	out.Reset()
	// Mute channels 1 and 3, solo channel 2.
	p.SetChannelMix((1<<0)|(1<<2), 1<<1)
	if !strings.Contains(out.String(), "│  M:1,3 S:2  │  Volume 100% │") {
		tst.Fatalf("unexpected channel mix info line: %s", out.String())
	}
	out.Reset()
	p.SetChannelMix((1<<0)|(1<<2), 1<<1)
	if out.Len() != 0 {
		tst.Fatal("redrew an unchanged channel mix state")
	}

	p.SetChannelMix(0, 0)
	if strings.Contains(out.String(), "M:") || strings.Contains(out.String(), "S:") {
		tst.Fatalf("channel mix indicator was not cleared: %s", out.String())
	}

	// Ensure narrow width still fits without overflowing.
	p.SetChannelMix(0xffff, 0xffff)
	for _, width := range []int{40, 56, 70, 80} {
		for _, line := range p.layout(40, 1200, width, 24) {
			if line.columns > width-1 || utf8.RuneCountInString(line.text) != line.columns {
				tst.Fatalf("width %d overflow: %q (%d columns)", width, line.text, line.columns)
			}
		}
	}
}
