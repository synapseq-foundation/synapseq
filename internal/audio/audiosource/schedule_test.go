// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package audiosource

import (
	"path/filepath"
	"testing"

	r "github.com/synapseq-foundation/synapseq/v4/internal/resource"
	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

const clipTestRate = 1000

// newClipTestAudio writes a constant clip and returns it with its length in frames.
func newClipTestAudio(ts *testing.T) (*Audio, string, int) {
	ts.Helper()
	path := filepath.Join(ts.TempDir(), "clip.wav")
	writeConstWav(ts, path, clipTestRate)
	data, _, _, _ := mustReadWavAll(ts, path)
	audio, err := New([]string{path}, clipTestRate, Options{
		PlaybackMode: PlaybackFinite,
		LoadFile:     r.GetClipFile,
		SourceKind:   "clip",
	})
	if err != nil {
		ts.Fatal(err)
	}
	return audio, path, len(data) / stereoChannels
}

// soundRanges returns the [start, end) frame ranges where the left channel is not silent.
func soundRanges(samples []int) [][2]int {
	var ranges [][2]int
	start := -1
	frames := len(samples) / stereoChannels
	for frame := 0; frame <= frames; frame++ {
		on := frame < frames && samples[frame*stereoChannels] != 0
		if on && start < 0 {
			start = frame
		}
		if !on && start >= 0 {
			ranges = append(ranges, [2]int{start, frame})
			start = -1
		}
	}
	return ranges
}

func readScheduled(ts *testing.T, audio SampleAudio, frames, chunkFrames int) []int {
	ts.Helper()
	out := make([]int, 0, frames*stereoChannels)
	buf := make([]int, chunkFrames*stereoChannels)
	for len(out) < frames*stereoChannels {
		n := min(len(buf), frames*stereoChannels-len(out))
		if _, err := audio.ReadSamplesAt(0, buf, n); err != nil {
			ts.Fatal(err)
		}
		out = append(out, buf[:n]...)
	}
	return out
}

func TestScheduledAudioPlaysDelayRepeatEvery(ts *testing.T) {
	_, _, l := newClipTestAudio(ts)
	tests := []struct {
		name     string
		schedule t.ClipSchedule
		want     [][2]int
	}{
		{"immediate single play", t.ClipSchedule{}, [][2]int{{0, l}}},
		{"delay", t.ClipSchedule{Delay: 0.5}, [][2]int{{500, 500 + l}}},
		{"repeat back to back", t.ClipSchedule{Repeat: 1}, [][2]int{{0, 2 * l}}},
		{"delay repeat every", t.ClipSchedule{Delay: 0.5, Repeat: 2, Every: 0.25}, [][2]int{
			{500, 500 + l},
			{750 + l, 750 + 2*l},
			{1000 + 2*l, 1000 + 3*l},
		}},
	}
	for _, tt := range tests {
		ts.Run(tt.name, func(ts *testing.T) {
			audio, _, _ := newClipTestAudio(ts)
			scheduled := newScheduledAudio(audio, tt.schedule, clipTestRate)
			defer scheduled.Close()

			// An odd chunk size crosses every phase boundary mid-chunk.
			got := soundRanges(readScheduled(ts, scheduled, 5000, 77))
			if len(got) != len(tt.want) {
				ts.Fatalf("sound ranges = %v, want %v", got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					ts.Fatalf("sound ranges = %v, want %v", got, tt.want)
				}
			}
		})
	}
}

func clipPeriod(timeMs int, schedule t.ClipSchedule) t.Period {
	var period t.Period
	period.Time = timeMs
	track := t.Track{Type: t.TrackClip, SourceName: "bell", Clip: schedule, Amplitude: t.AmplitudePercentToRaw(50)}
	period.TrackStart[0], period.TrackEnd[0] = track, track
	return period
}

func TestRuntimeRestartsClipScheduleOnEveryPeriodStart(ts *testing.T) {
	_, path, l := newClipTestAudio(ts)
	periods := []t.Period{
		clipPeriod(0, t.ClipSchedule{Delay: 0.2}),
		clipPeriod(2000, t.ClipSchedule{Delay: 0.4}),
	}
	runtime, err := NewRuntime(periods, map[string]string{"bell": path}, clipTestRate, RuntimeOptions{
		TrackType:  t.TrackClip,
		SourceKind: "clip",
		Scope:      BufferScopeChannel,
		Scheduled:  true,
		NewAudio: func(paths []string, sampleRate int) (SampleAudio, error) {
			return NewLazy(paths, sampleRate, Options{PlaybackMode: PlaybackFinite, LoadFile: r.GetClipFile, SourceKind: "clip"})
		},
	})
	if err != nil {
		ts.Fatal(err)
	}
	defer runtime.Close()

	// The same clip in consecutive entries restarts with the new period's schedule.
	for periodIdx, want := range [][2]int{{200, 200 + l}, {400, 400 + l}} {
		runtime.UpdateChannelIndex(0, periodIdx, t.TrackClip)
		runtime.UpdateChannelIndex(0, periodIdx, t.TrackClip) // repeated cue within the period
		audio, err := runtime.audioForChannel(0)
		if err != nil {
			ts.Fatal(err)
		}
		got := soundRanges(readScheduled(ts, audio, 2000, 128))
		if len(got) != 1 || got[0] != want {
			ts.Fatalf("period %d sound ranges = %v, want [%v]", periodIdx, got, want)
		}
	}
	if err := runtime.Err(); err != nil {
		ts.Fatal(err)
	}
}
