// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package status

import (
	"fmt"

	"github.com/fatih/color"
	"github.com/synapseq-foundation/synapseq/v4/internal/palette"
)

func truncateProgress(text string, width int) string {
	runes := []rune(text)
	if width <= 0 {
		return ""
	}
	if len(runes) <= width {
		return text
	}
	return string(runes[:width-1]) + "…"
}

func (p *Progress) paint(text string, token palette.RGBColor) string {
	if !p.colors {
		return text
	}
	style := color.RGB(token.R(), token.G(), token.B())
	style.EnableColor()
	return style.Sprint(text)
}

func progressTime(ms int) string {
	seconds := max(0, ms) / 1000
	return fmt.Sprintf("%02d:%02d:%02d", seconds/3600, seconds/60%60, seconds%60)
}
