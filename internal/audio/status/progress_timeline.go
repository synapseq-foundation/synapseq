// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/synapseq-foundation/synapseq/v4/internal/palette"
	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

// segmentColors rotates over distinct non-silence preset names.
// minSegmentColumns is the narrowest segment: one bar cell plus the gap.
const minSegmentColumns = 2

var segmentColors = []palette.RGBColor{palette.Green, palette.Terracotta, palette.Ochre, palette.TerracottaDark}

// timelineSegment is a run of consecutive periods sharing a preset name.
type timelineSegment struct {
	name       string
	start, end int
	color      palette.RGBColor
}

// buildSegments merges consecutive periods with the same preset name into
// timeline segments covering [0, totalMs]. A repeated entry marks where a
// held preset starts moving toward the next one, so the period after it
// belongs to the next preset. Zero-length segments are dropped; without
// periods the timeline is a single unnamed segment.
func buildSegments(periods []t.Period, totalMs int) []timelineSegment {
	colors := map[string]palette.RGBColor{}
	var segments []timelineSegment
	for i, period := range periods {
		end := totalMs
		if i+1 < len(periods) {
			end = periods[i+1].Time
		}
		name := period.PresetName
		if i > 0 && i+1 < len(periods) && periods[i-1].PresetName == name && periods[i+1].PresetName != name {
			name = periods[i+1].PresetName
		}
		if n := len(segments); n > 0 && segments[n-1].name == name {
			segments[n-1].end = end
			continue
		}
		color, ok := colors[name]
		if !ok {
			color = palette.MutedWarm
			if name != t.KeywordSilence {
				color = segmentColors[len(colors)%len(segmentColors)]
				colors[name] = color
			}
		}
		segments = append(segments, timelineSegment{name: name, start: period.Time, end: end, color: color})
	}
	kept := segments[:0]
	for _, segment := range segments {
		if segment.end > segment.start {
			kept = append(kept, segment)
		}
	}
	if len(kept) == 0 {
		return []timelineSegment{{start: 0, end: max(0, totalMs), color: palette.Green}}
	}
	return kept
}

// cell is one terminal column of a timeline row.
type cell struct {
	r     rune
	color palette.RGBColor
	paint bool
}

func newCanvas(width int) []cell {
	c := make([]cell, width)
	for i := range c {
		c[i].r = ' '
	}
	return c
}

// put writes text from col, clipped to the canvas.
func put(c []cell, col int, text string, color palette.RGBColor, paint bool) {
	for _, r := range text {
		if col >= 0 && col < len(c) {
			c[col] = cell{r, color, paint}
		}
		col++
	}
}

// render paints runs of same-colored cells; every canvas is exactly len(c) columns.
func (p *Progress) render(c []cell) string {
	var out strings.Builder
	for i := 0; i < len(c); {
		j := i
		var run strings.Builder
		for j < len(c) && c[j].color == c[i].color && c[j].paint == c[i].paint {
			run.WriteRune(c[j].r)
			j++
		}
		if c[i].paint {
			out.WriteString(p.paint(run.String(), c[i].color))
		} else {
			out.WriteString(run.String())
		}
		i = j
	}
	return out.String()
}

// column maps a time to a timeline column in [0, width].
func (p *Progress) column(ms, width int) int {
	if p.totalMs <= 0 {
		return 0
	}
	return min(width, max(0, int(int64(ms)*int64(width)/int64(p.totalMs))))
}

// clock formats a time as MM:SS, or HH:MM:SS for sequences of an hour or more.
func (p *Progress) clock(ms int) string {
	if p.totalMs >= 3600000 {
		return progressTime(ms)
	}
	seconds := max(0, ms) / 1000
	return fmt.Sprintf("%02d:%02d", seconds/60, seconds%60)
}

// timelineRows returns the label, bar, tick, and time rows of the preset
// timeline, each exactly width columns.
func (p *Progress) timelineRows(elapsed int, complete bool, width int) []string {
	type span struct{ start, end int } // [start, end) columns, gap excluded
	spans := make([]span, len(p.segments))
	for i, segment := range p.segments {
		spans[i].start = p.column(segment.start, width)
		if i == 0 {
			spans[i].start = 0
		}
	}
	// Give every segment at least minSegmentColumns (one visible cell plus the
	// gap), so a short preset never collapses into its boundary tick. Without
	// room for that, columns stay proportional.
	if n := len(spans); n*minSegmentColumns <= width {
		for i := 1; i < n; i++ {
			spans[i].start = max(spans[i].start, spans[i-1].start+minSegmentColumns)
		}
		for i := n - 1; i > 0; i-- {
			limit := width - (n-i)*minSegmentColumns
			if i+1 < n {
				limit = spans[i+1].start - minSegmentColumns
			}
			spans[i].start = min(spans[i].start, limit)
		}
	}
	for i := range spans {
		spans[i].end = width
		if i > 0 {
			spans[i-1].end = spans[i].start
		}
	}
	bounds := make([]int, len(spans)) // boundary column of each segment
	for i := range spans {
		bounds[i] = spans[i].start
		if i > 0 && spans[i].end-spans[i].start >= 2 && spans[i-1].end-spans[i-1].start >= 2 {
			spans[i].start++
		}
	}

	labels, bar, ticks, times := newCanvas(width), newCanvas(width), newCanvas(width), newCanvas(width)
	// The cursor moves proportionally inside its segment's columns, which may be
	// wider than its share of the duration.
	cursor := p.column(elapsed, width)
	for i, segment := range p.segments {
		if elapsed >= segment.start && elapsed < segment.end {
			end := width
			if i+1 < len(bounds) {
				end = bounds[i+1]
			}
			cursor = bounds[i] + (elapsed-segment.start)*(end-bounds[i])/(segment.end-segment.start)
			break
		}
	}
	for i, segment := range p.segments {
		s := spans[i]
		for col := s.start; col < s.end; col++ {
			glyph := '░'
			if complete || col < cursor {
				glyph = '█'
			}
			bar[col] = cell{glyph, segment.color, true}
		}
		if size := s.end - s.start; size >= 3 && segment.name != "" {
			name := truncateProgress(segment.name, size)
			put(labels, s.start+(size-utf8.RuneCountInString(name))/2, name, segment.color, true)
		}
	}
	if !complete && width > 0 {
		bar[min(cursor, width-1)] = cell{r: '┃'}
	}

	// Ticks at the start, each boundary, and the end; times skip collisions.
	type mark struct{ col, ms int }
	marks := []mark{{0, 0}}
	for i := 1; i < len(p.segments); i++ {
		if bounds[i] > marks[len(marks)-1].col && bounds[i] < width-1 {
			marks = append(marks, mark{bounds[i], p.segments[i].start})
		}
	}
	if width > 1 {
		marks = append(marks, mark{width - 1, p.totalMs})
	}
	last := p.clock(p.totalMs)
	lastStart := width - utf8.RuneCountInString(last)
	next := 0 // first free time column
	for i, m := range marks {
		put(ticks, m.col, "╵", palette.MutedWarm, true)
		text := p.clock(m.ms)
		col := m.col
		if i == len(marks)-1 && i > 0 {
			col = lastStart
		} else if i > 0 && (col < next || col+utf8.RuneCountInString(text) >= lastStart) {
			continue
		}
		put(times, col, text, palette.MutedWarm, true)
		next = col + utf8.RuneCountInString(text) + 1
	}
	return []string{p.render(labels), p.render(bar), p.render(ticks), p.render(times)}
}
