// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package audio

import (
	"testing"

	wt "github.com/synapseq-foundation/synapseq/v4/internal/audio/wavetable"
	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

func newTwoChannelMixTestRenderer() *AudioRenderer {
	renderer := newMixTestRenderer()
	for ch := range 2 {
		renderer.channels[ch] = t.Channel{
			Track: t.Track{
				Type:     t.TrackPureTone,
				Waveform: t.WaveformSquare,
			},
			WaveformStart: int(wt.SquareID),
			WaveformEnd:   int(wt.SquareID),
			Type:          t.TrackPureTone,
			Amplitude:     [2]int{1024, 1024},
			Increment:     [4]int{t.PhasePrecision, 0},
		}
	}
	return renderer
}

func TestAudioRendererChannelMuteSoloReset(ts *testing.T) {
	renderer := newTwoChannelMixTestRenderer()
	expectedOneRaw := renderer.channels[0].Amplitude[0] * renderer.waveTables[int(wt.SquareID)][1]
	expectedOne := clampPCM16(expectedOneRaw >> audioBitShift)
	expectedTwo := clampPCM16((expectedOneRaw * 2) >> audioBitShift)

	// Baseline: both channels audible.
	samples := renderer.mix(make([]int, t.BufferSize*audioChannels))
	if samples[0] != expectedTwo || samples[1] != expectedTwo {
		ts.Fatalf("baseline: got [%d %d], want [%d %d]", samples[0], samples[1], expectedTwo, expectedTwo)
	}

	// Mute channel 1: only channel 2 plays, and channel 1 phase still advances.
	offsetBefore := renderer.channels[0].Offset[0]
	renderer.ToggleMute(1)
	if !renderer.Muted(1) || renderer.Muted(2) {
		ts.Fatalf("unexpected mute flags: ch1=%v ch2=%v", renderer.Muted(1), renderer.Muted(2))
	}
	samples = renderer.mix(make([]int, t.BufferSize*audioChannels))
	if samples[0] != expectedOne || samples[1] != expectedOne {
		ts.Fatalf("ch1 muted: got [%d %d], want [%d %d]", samples[0], samples[1], expectedOne, expectedOne)
	}
	if renderer.channels[0].Offset[0] == offsetBefore {
		ts.Fatal("muted channel phase did not advance")
	}

	// DAW precedence: soloing a muted channel still makes it audible.
	renderer.ToggleSolo(1)
	if !renderer.Soloed(1) || renderer.Soloed(2) {
		ts.Fatalf("unexpected solo flags: ch1=%v ch2=%v", renderer.Soloed(1), renderer.Soloed(2))
	}
	samples = renderer.mix(make([]int, t.BufferSize*audioChannels))
	if samples[0] != expectedOne || samples[1] != expectedOne {
		ts.Fatalf("ch1 muted+soloed: got [%d %d], want [%d %d]", samples[0], samples[1], expectedOne, expectedOne)
	}

	// Solo both channels: both play.
	renderer.ToggleSolo(2)
	samples = renderer.mix(make([]int, t.BufferSize*audioChannels))
	if samples[0] != expectedTwo || samples[1] != expectedTwo {
		ts.Fatalf("ch1+ch2 soloed: got [%d %d], want [%d %d]", samples[0], samples[1], expectedTwo, expectedTwo)
	}

	// Mute both channels while soloed: still audible due to DAW solo precedence.
	renderer.ToggleMute(2)
	samples = renderer.mix(make([]int, t.BufferSize*audioChannels))
	if samples[0] != expectedTwo || samples[1] != expectedTwo {
		ts.Fatalf("both muted+soloed: got [%d %d], want [%d %d]", samples[0], samples[1], expectedTwo, expectedTwo)
	}

	// Reset clears both mute and solo.
	renderer.ResetChannelMix()
	if mute, solo := renderer.ChannelMixState(); mute != 0 || solo != 0 {
		ts.Fatalf("after reset: got mute=%b solo=%b, want 0 0", mute, solo)
	}
	samples = renderer.mix(make([]int, t.BufferSize*audioChannels))
	if samples[0] != expectedTwo || samples[1] != expectedTwo {
		ts.Fatalf("after reset: got [%d %d], want [%d %d]", samples[0], samples[1], expectedTwo, expectedTwo)
	}

	// Out-of-range channels are ignored.
	renderer.ToggleMute(0)
	renderer.ToggleMute(17)
	renderer.ToggleSolo(-1)
	renderer.ToggleSolo(99)
	if mute, solo := renderer.ChannelMixState(); mute != 0 || solo != 0 {
		ts.Fatalf("out-of-range modified masks: mute=%b solo=%b", mute, solo)
	}
	if renderer.Muted(0) || renderer.Muted(17) || renderer.Soloed(0) || renderer.Soloed(17) {
		ts.Fatal("out-of-range getter returned true")
	}

	// Channel 16 toggle works.
	renderer.ToggleMute(16)
	if !renderer.Muted(16) {
		ts.Fatal("expected channel 16 muted")
	}
	renderer.ToggleMute(16)
	if renderer.Muted(16) {
		ts.Fatal("expected channel 16 unmuted")
	}
}
