// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/synapseq-foundation/synapseq/v4/internal/palette"
)

const pausedLabel = "paused"

type progressLine struct {
	text    string
	columns int
}

func (p *Progress) layout(percent, elapsed, width, height int) []progressLine {
	available := max(0, width-1)
	if width < 20 || height < 5 {
		text := p.line(percent, elapsed, available)
		colors := p.colors
		p.colors = false
		columns := utf8.RuneCountInString(p.line(percent, elapsed, available))
		p.colors = colors
		return []progressLine{{text, columns}}
	}
	if width < 40 {
		inner := max(0, available-2)
		name, columns := p.titleLine(elapsed, percent == 100, inner)
		bar := p.bar(percent, inner)
		return []progressLine{{" " + name, 1 + columns}, {" " + bar, 1 + inner}}
	}
	// Two outer margin columns per side, borders, and one padding column per side.
	boxWidth := available - 4
	inner := boxWidth - 4
	row := func(text string, columns int) progressLine {
		return progressLine{"  " + p.paint("│", palette.MutedWarm) + " " + text + strings.Repeat(" ", max(0, inner-columns)) + " " + p.paint("│", palette.MutedWarm), 2 + boxWidth}
	}
	hint := p.controls.hintForWidth(p.paused, boxWidth-4)
	footer := p.labeledBorder("╰", "╯", p.paint(hint, palette.MutedWarm), utf8.RuneCountInString(hint), boxWidth)
	if height < 9 {
		name, columns := p.titleLine(elapsed, percent == 100, inner-2)
		title := p.labeledBorder("╭", "╮", name, columns, boxWidth)
		return []progressLine{title, row(p.bar(percent, inner), inner), footer}
	}
	lines := []progressLine{p.labeledBorder("╭", "╮", "", 0, boxWidth), row(p.statusLine(elapsed, percent == 100, inner), inner)}
	for _, text := range p.timelineRows(elapsed, percent == 100, inner) {
		lines = append(lines, row(text, inner))
	}
	return append(lines,
		row(p.paint(strings.Repeat("─", inner), palette.MutedWarm), inner),
		row(p.infoLine(percent, elapsed, inner), inner),
		footer)
}

// stateLabel names the playback state: rendering, playing, paused, or the
// final done, stopped, or failed.
func (p *Progress) stateLabel(complete bool) (string, palette.RGBColor) {
	switch {
	case complete:
		return "✓ DONE", palette.Green
	case p.finished && p.controls == NoPlaybackControls:
		return "✗ FAILED", palette.DangerRed
	case p.finished:
		return "■ STOPPED", palette.Ochre
	case p.controls == NoPlaybackControls:
		return "● RENDERING", palette.Terracotta
	case p.paused:
		return "‖ PAUSED", palette.Ochre
	default:
		return "▶ PLAYING", palette.Green
	}
}

// statusLine is the state on the left and the preset transition on the right.
func (p *Progress) statusLine(elapsed int, complete bool, width int) string {
	state, color := p.stateLabel(complete)
	stateColumns := utf8.RuneCountInString(state)
	if stateColumns > width {
		return strings.Repeat(" ", width)
	}
	name, columns := p.presetLine(elapsed, complete, width-stateColumns-1)
	return p.paint(state, color) + strings.Repeat(" ", width-stateColumns-columns) + name
}

// infoLine is the elapsed time on the left and the percentage, plus the volume
// and any active channel mute/solo state with keyboard controls, on the right.
func (p *Progress) infoLine(percent, elapsed, width int) string {
	times := p.clock(elapsed) + " / " + p.clock(p.totalMs)
	label := fmt.Sprintf("%d%%", percent)
	volume := fmt.Sprintf("Volume %d%%", p.volume)
	right := p.paint(label, palette.Terracotta)
	rightColumns := len(label)
	if p.controls == KeyboardControls {
		if mix := channelMixLabel(p.muteMask, p.soloMask); mix != "" && len(times)+1+rightColumns+5+len(mix)+5+len(volume) <= width {
			right += p.paint("  │  ", palette.MutedWarm) + p.paint(mix, palette.Ochre)
			rightColumns += 5 + len(mix)
		}
		if len(times)+1+rightColumns+5+len(volume) <= width {
			right += p.paint("  │  ", palette.MutedWarm) + p.paint(volume, palette.Terracotta)
			rightColumns += 5 + len(volume)
		}
	}
	if len(times)+1+rightColumns > width {
		times = ""
	}
	return p.paint(times, palette.MutedWarm) + strings.Repeat(" ", max(0, width-len(times)-rightColumns)) + right
}

func channelMixLabel(muteMask, soloMask uint32) string {
	var parts []string
	if muteMask != 0 {
		parts = append(parts, "M:"+formatChannelMask(muteMask))
	}
	if soloMask != 0 {
		parts = append(parts, "S:"+formatChannelMask(soloMask))
	}
	return strings.Join(parts, " ")
}

func formatChannelMask(mask uint32) string {
	var channels []string
	for ch := range 16 {
		if mask&(uint32(1)<<ch) != 0 {
			channels = append(channels, fmt.Sprintf("%d", ch+1))
		}
	}
	return strings.Join(channels, ",")
}

// titleLine is the preset title, prefixed with "paused · " while paused.
func (p *Progress) titleLine(elapsed int, complete bool, width int) (string, int) {
	if !p.paused {
		return p.presetLine(elapsed, complete, width)
	}
	if width < len(pausedLabel) {
		return "", 0
	}
	label := p.paint(pausedLabel, palette.Ochre)
	name, columns := p.presetLine(elapsed, complete, width-len(pausedLabel)-3)
	if columns == 0 || width < len(pausedLabel)+3+5 {
		return label, len(pausedLabel)
	}
	return label + p.paint(" · ", palette.MutedWarm) + name, len(pausedLabel) + 3 + columns
}

// labeledBorder centers text in a horizontal box border, or draws a plain
// border when there is no text or it does not fit.
func (p *Progress) labeledBorder(left, right, text string, columns, boxWidth int) progressLine {
	remaining := boxWidth - 4 - columns
	if columns == 0 || remaining < 0 {
		return progressLine{"  " + p.paint(left+strings.Repeat("─", boxWidth-2)+right, palette.MutedWarm), 2 + boxWidth}
	}
	l := remaining / 2
	return progressLine{"  " + p.paint(left+strings.Repeat("─", l)+" ", palette.MutedWarm) + text +
		p.paint(" "+strings.Repeat("─", remaining-l)+right, palette.MutedWarm), 2 + boxWidth}
}

func (p *Progress) presetLine(elapsed int, complete bool, width int) (string, int) {
	current, next := p.presetNames(elapsed, complete)
	if current == next || next == "" || width < 5 {
		current = truncateProgress(current, width)
		return p.paint(current, palette.Terracotta), utf8.RuneCountInString(current)
	}
	left := (width - 3 + 1) / 2
	right := width - 3 - left
	// Give unused space from a short name to the other name.
	if len(current) < left {
		right += left - len(current)
		left = len(current)
	}
	if len(next) < right {
		left += right - len(next)
		right = len(next)
	}
	current = truncateProgress(current, left)
	next = truncateProgress(next, right)
	return p.paint(current, palette.Terracotta) + p.paint(" → ", palette.Ochre) + p.paint(next, palette.Green), utf8.RuneCountInString(current) + 3 + utf8.RuneCountInString(next)
}

func (p *Progress) presetNames(elapsed int, complete bool) (string, string) {
	if len(p.periods) == 0 {
		return "", ""
	}
	index := 0
	if complete {
		index = len(p.periods) - 1
	} else {
		for index+1 < len(p.periods) && elapsed >= p.periods[index+1].Time {
			index++
		}
	}
	current := p.periods[index].PresetName
	if index+1 < len(p.periods) {
		return current, p.periods[index+1].PresetName
	}
	return current, ""
}

func (p *Progress) bar(percent, width int) string {
	label := fmt.Sprintf("%d%%", percent)
	if p.controls == KeyboardControls && width-len(label)-2 >= 30 {
		label += fmt.Sprintf("  Volume %d%%", p.volume)
	}
	cells := max(0, width-len(label)-2)
	filled := cells * percent / 100
	return p.paint(strings.Repeat("█", filled), palette.Green) + p.paint(strings.Repeat("░", cells-filled), palette.MutedWarm) + "  " + p.paint(label, palette.Terracotta)
}

func (p *Progress) line(percent, elapsed, width int) string {
	label := fmt.Sprintf("%d%%", percent)
	if p.paused {
		label = pausedLabel + " " + label
	}
	times := "  " + progressTime(elapsed) + " / " + progressTime(p.totalMs)
	barWidth := width - 3 - len(label) - len(times)
	if barWidth < 8 {
		times = ""
		barWidth = width - 3 - len(label)
	}
	if barWidth < 8 {
		if len(label) > width {
			label = label[:width]
		}
		return p.paint(label, palette.Terracotta)
	}
	filled := barWidth * percent / 100
	return "[" + p.paint(strings.Repeat("█", filled), palette.Green) +
		p.paint(strings.Repeat("░", barWidth-filled), palette.MutedWarm) + "] " +
		p.paint(label, palette.Terracotta) + p.paint(times, palette.MutedWarm)
}
