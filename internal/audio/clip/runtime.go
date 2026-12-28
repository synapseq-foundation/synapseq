// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

// Package clip renders short external audio clips that play on a schedule
// from the start of their period and never through transitions.
package clip

import (
	"github.com/synapseq-foundation/synapseq/v4/internal/audio/audiosource"
	r "github.com/synapseq-foundation/synapseq/v4/internal/resource"
	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

type Runtime = audiosource.Runtime

// NewRuntime builds the clip runtime. Clip files load lazily on first play
// and stay cached for the render.
func NewRuntime(periods []t.Period, clips map[string]string, sampleRate int) (*Runtime, error) {
	return audiosource.NewRuntime(periods, clips, sampleRate, audiosource.RuntimeOptions{
		TrackType:  t.TrackClip,
		SourceKind: "clip",
		Scope:      audiosource.BufferScopeChannel,
		Scheduled:  true,
		NewAudio: func(paths []string, sampleRate int) (audiosource.SampleAudio, error) {
			return audiosource.NewLazy(paths, sampleRate, audiosource.Options{
				PlaybackMode: audiosource.PlaybackFinite,
				LoadFile:     r.GetClipFile,
				SourceKind:   "clip",
			})
		},
	})
}
