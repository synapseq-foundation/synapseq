// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package sequence

import (
	"strings"

	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

type presetIndex map[string]int

func newPresetIndex() presetIndex {
	return make(presetIndex)
}

func presetNameKey(name string) string {
	return strings.ToLower(name)
}

func (index presetIndex) add(name string, position int) bool {
	key := presetNameKey(name)
	if _, exists := index[key]; exists {
		return false
	}
	index[key] = position
	return true
}

func (index presetIndex) find(presets []t.Preset, name string) (*t.Preset, bool) {
	position, ok := index[presetNameKey(name)]
	if !ok || position < 0 || position >= len(presets) {
		return nil, false
	}
	return &presets[position], true
}
