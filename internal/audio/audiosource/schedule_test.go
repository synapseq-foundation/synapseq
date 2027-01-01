// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package audiosource

import (
	"math"
	"os"
	"path/filepath"
	"slices"

	"github.com/gopxl/beep/v2"
	bwav "github.com/gopxl/beep/v2/wav"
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
		schedule t.Schedule
		want     [][2]int
	}{
		{"immediate single play", t.Schedule{}, [][2]int{{0, l}}},
		{"delay", t.Schedule{Delay: 0.5}, [][2]int{{500, 500 + l}}},
		{"repeat back to back", t.Schedule{Repeat: 1}, [][2]int{{0, 2 * l}}},
		{"delay repeat every", t.Schedule{Delay: 0.5, Repeat: 2, Every: 0.25}, [][2]int{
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

func clipPeriod(timeMs int, schedule t.Schedule) t.Period {
	var period t.Period
	period.Time = timeMs
	track := t.Track{Type: t.TrackClip, SourceName: "bell", Schedule: schedule, Amplitude: t.AmplitudePercentToRaw(50)}
	period.TrackStart[0], period.TrackEnd[0] = track, track
	return period
}

func TestRuntimeRestartsScheduleOnEveryPeriodStart(ts *testing.T) {
	_, path, l := newClipTestAudio(ts)
	periods := []t.Period{
		clipPeriod(0, t.Schedule{Delay: 0.2}),
		clipPeriod(2000, t.Schedule{Delay: 0.4}),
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

func TestLiveScheduleResumesCompletedTrack(ts *testing.T) {
	audio, _, length := newClipTestAudio(ts)
	scheduled := newScheduledAudio(audio, t.Schedule{Delay: 1}, clipTestRate)
	defer scheduled.Close()

	if got := soundRanges(readScheduled(ts, scheduled, 200, 77)); len(got) != 0 {
		ts.Fatal("source played during delay")
	}
	scheduled.configure(t.Schedule{Delay: .3}, 1)
	if got := soundRanges(readScheduled(ts, scheduled, length+200, 77)); !slices.Equal(got, [][2]int{{100, 100 + length}}) {
		ts.Fatalf("editing delay did not preserve elapsed time: %v", got)
	}

	scheduled.configure(t.Schedule{Repeat: 1, Every: .25}, 1)
	if got := soundRanges(readScheduled(ts, scheduled, length+200, 77)); !slices.Equal(got, [][2]int{{150, 150 + length}}) {
		ts.Fatalf("increasing repeat did not resume playback at the new interval: %v", got)
	}
}

func TestLiveSpeechSpeedPreservesPitch(ts *testing.T) {
	const rate, frequency = 8000, 200
	path := filepath.Join(ts.TempDir(), "speech.wav")
	file, err := os.Create(path)
	if err != nil {
		ts.Fatal(err)
	}
	format := beep.Format{SampleRate: rate, NumChannels: 2, Precision: 2}
	buffer := beep.NewBuffer(format)
	frame := 0
	buffer.Append(beep.StreamerFunc(func(out [][2]float64) (int, bool) {
		n := min(len(out), rate-frame)
		for i := range n {
			sample := .25 * math.Sin(2*math.Pi*frequency*float64(frame)/rate)
			out[i] = [2]float64{sample, sample}
			frame++
		}
		return n, frame < rate
	}))
	if err := bwav.Encode(file, buffer.Streamer(0, buffer.Len()), format); err != nil {
		ts.Fatal(err)
	}
	if err := file.Close(); err != nil {
		ts.Fatal(err)
	}
	audio, err := New([]string{path}, rate, Options{PlaybackMode: PlaybackFinite, LoadFile: r.GetClipFile})
	if err != nil {
		ts.Fatal(err)
	}
	scheduled := newScheduledAudio(audio, t.Schedule{}, rate)
	defer scheduled.Close()
	readScheduled(ts, scheduled, rate/4, 80)
	scheduled.configure(t.Schedule{}, 2)
	out := readScheduled(ts, scheduled, rate/2, 80)

	// Starting a quarter second in leaves 3000 output frames at 2x.
	// Measure pitch well away from the speed change and the source end.
	var crossings int
	for i := 400; i < 2400; i++ {
		if out[2*(i-1)] <= 0 && out[2*i] > 0 {
			crossings++
		}
	}
	if crossings < 48 || crossings > 52 {
		ts.Fatalf("expected 50 rising zero crossings at unchanged pitch, got %d", crossings)
	}
	if out[2*2705] == 0 || len(soundRanges(out[2*3050:])) != 0 {
		ts.Fatal("speed edit restarted playback or did not shorten the remaining duration")
	}
}
