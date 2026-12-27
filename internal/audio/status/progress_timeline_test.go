// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/synapseq-foundation/synapseq/v4/internal/palette"
	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

func TestBuildSegments(tst *testing.T) {
	periods := []t.Period{
		{Time: 0, PresetName: "silence"}, {Time: 1000, PresetName: "alpha"}, {Time: 2000, PresetName: "alpha"},
		{Time: 3000, PresetName: "theta"}, {Time: 4000, PresetName: "alpha"}, {Time: 5000, PresetName: "silence"}, {Time: 6000, PresetName: "silence"},
	}
	got := buildSegments(periods, 6000)
	want := []timelineSegment{
		{"silence", 0, 1000, palette.MutedWarm}, {"alpha", 1000, 2000, palette.Green}, {"theta", 2000, 4000, palette.Terracotta},
		{"alpha", 4000, 5000, palette.Green}, {"silence", 5000, 6000, palette.MutedWarm},
	}
	if len(got) != len(want) {
		tst.Fatalf("%+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			tst.Fatalf("segment %d: %+v, want %+v", i, got[i], want[i])
		}
	}
	// A repeated preset holds until its last entry, then fades toward the next.
	fade := buildSegments([]t.Period{{Time: 0, PresetName: "silence"}, {Time: 30000, PresetName: "alpha"}, {Time: 60000, PresetName: "alpha"}, {Time: 120000, PresetName: "silence"}}, 120000)
	if len(fade) != 3 || fade[1] != (timelineSegment{"alpha", 30000, 60000, palette.Green}) || fade[2] != (timelineSegment{"silence", 60000, 120000, palette.MutedWarm}) {
		tst.Fatalf("%+v", fade)
	}
	if got := buildSegments(nil, 500); len(got) != 1 || got[0].name != "" || got[0].end != 500 {
		tst.Fatalf("%+v", got)
	}
}

func TestTimelineRows(tst *testing.T) {
	periods := []t.Period{{Time: 0, PresetName: "silence"}, {Time: 180000, PresetName: "alpha"}, {Time: 660000, PresetName: "theta"}, {Time: 1080000, PresetName: "silence"}}
	p := NewProgress(ProgressOptions{TotalMs: 1200000, TotalFrames: 100, Periods: periods})
	for _, width := range []int{32, 40, 60, 80, 200} {
		rows := p.timelineRows(168000, false, width)
		for _, row := range rows {
			if utf8.RuneCountInString(row) != width {
				tst.Fatalf("width %d: %q", width, row)
			}
		}
		bar := []rune(rows[1])
		cursor := slices.Index(bar, '┃')
		if expected := 168000 * width / 1200000; cursor < expected-1 || cursor > expected+1 || strings.ContainsRune(string(bar[:cursor]), '░') || strings.ContainsRune(string(bar[cursor+1:]), '█') {
			tst.Fatalf("width %d: %q", width, rows[1])
		}
		if !strings.HasPrefix(rows[3], "00:00") || !strings.HasSuffix(rows[3], "20:00") {
			tst.Fatalf("width %d: %q", width, rows[3])
		}
	}
	if rows := p.timelineRows(1200000, true, 60); strings.ContainsAny(rows[1], "░┃") {
		tst.Fatalf("complete: %q", rows[1])
	}
}

func TestTimelineLabels(tst *testing.T) {
	periods := []t.Period{{Time: 0, PresetName: "a-very-long-preset-name"}, {Time: 9900, PresetName: "tiny"}}
	p := NewProgress(ProgressOptions{TotalMs: 10000, TotalFrames: 100, Periods: periods})
	labels := p.timelineRows(0, false, 20)[0]
	if !strings.Contains(labels, "…") || strings.Contains(labels, "tiny") {
		tst.Fatalf("%q", labels)
	}
}

func TestTimelineTimes(tst *testing.T) {
	// The 20:00 boundary is too close to the end for its time to fit.
	periods := []t.Period{{Time: 0, PresetName: "a"}, {Time: 600000, PresetName: "b"}, {Time: 1190000, PresetName: "c"}}
	p := NewProgress(ProgressOptions{TotalMs: 1200000, TotalFrames: 100, Periods: periods})
	times := p.timelineRows(0, false, 60)[3]
	if !strings.Contains(times, "10:00") || strings.Contains(times, "19:50") || !strings.HasSuffix(times, "20:00") {
		tst.Fatalf("%q", times)
	}
	long := NewProgress(ProgressOptions{TotalMs: 3600000, TotalFrames: 100})
	if times := long.timelineRows(0, false, 40)[3]; !strings.HasPrefix(times, "00:00:00") || !strings.HasSuffix(times, "01:00:00") {
		tst.Fatalf("%q", times)
	}
}

func TestProgressStateLabel(tst *testing.T) {
	periods := []t.Period{{PresetName: "alpha"}}
	status := func(p *Progress, percent int) string { return p.layout(percent, 0, 80, 24)[1].text }

	render := NewProgress(ProgressOptions{TotalMs: 1000, TotalFrames: 100, Periods: periods})
	play := NewProgress(ProgressOptions{TotalMs: 1000, TotalFrames: 100, Periods: periods, Controls: KeyboardControls})
	if !strings.Contains(status(render, 10), "● RENDERING") || !strings.Contains(status(play, 10), "▶ PLAYING") {
		tst.Fatal(status(render, 10), status(play, 10))
	}
	play.paused = true
	if !strings.Contains(status(play, 10), "‖ PAUSED") {
		tst.Fatal(status(play, 10))
	}
	play.paused, play.finished = false, true
	if !strings.Contains(status(play, 10), "■ STOPPED") || !strings.Contains(status(play, 100), "✓ DONE") {
		tst.Fatal(status(play, 10), status(play, 100))
	}
	render.finished = true
	if !strings.Contains(status(render, 10), "✗ FAILED") {
		tst.Fatal(status(render, 10))
	}
}

func TestProgressInfoLine(tst *testing.T) {
	p := NewProgress(ProgressOptions{TotalMs: 1200000, TotalFrames: 100, Controls: KeyboardControls})
	p.volume = 0
	info := p.layout(14, 168000, 80, 24)[7].text
	if !strings.Contains(info, "│ 02:48 / 20:00 ") || !strings.Contains(info, "14%  │  Volume 0% │") {
		tst.Fatal(info)
	}
	p.controls = StopControl
	if info := p.layout(14, 168000, 80, 24)[7].text; strings.Contains(info, "Volume") {
		tst.Fatal(info)
	}
}

func TestTimelineShortSegmentStaysVisible(tst *testing.T) {
	// A 15 s intro in 15 min rounds to one column; it must keep a visible cell
	// and its own boundary instead of collapsing into the 00:00 tick.
	periods := []t.Period{
		{Time: 0, PresetName: "silence"}, {Time: 15000, PresetName: "alpha-one"}, {Time: 120000, PresetName: "alpha-one"},
		{Time: 360000, PresetName: "alpha-two"}, {Time: 660000, PresetName: "alpha-two"}, {Time: 780000, PresetName: "alpha-one"},
		{Time: 900000, PresetName: "silence"},
	}
	p := NewProgress(ProgressOptions{TotalMs: 900000, TotalFrames: 100, Periods: periods})
	rows := p.timelineRows(20000, false, 73)
	if bar := []rune(rows[1]); bar[0] != '█' || bar[1] != '█' || strings.IndexRune(rows[1], '┃') < 2 {
		tst.Fatalf("%q", rows[1])
	}
	if ticks := []rune(rows[2]); ticks[0] != '╵' || ticks[1] != ' ' || ticks[2] != '╵' {
		tst.Fatalf("%q", rows[2])
	}
	for _, width := range []int{8, 9, 40, 73} {
		for _, row := range p.timelineRows(5000, false, width) {
			if utf8.RuneCountInString(row) != width {
				tst.Fatalf("width %d: %q", width, row)
			}
		}
	}
}
