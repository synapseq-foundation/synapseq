// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package audiosource

import (
	"math"
	"testing"

	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

const dopplerPCMRate = 44100

func newDopplerTestRuntime(ts *testing.T, interleaved []int) *Runtime {
	ts.Helper()
	var period t.Period
	period.TrackStart[0] = t.Track{Type: t.TrackMusic, SourceName: "tone"}
	runtime, err := NewRuntime(
		[]t.Period{period},
		map[string]string{"tone": "tone.wav"},
		dopplerPCMRate,
		RuntimeOptions{
			TrackType:  t.TrackMusic,
			SourceKind: "music",
			Scope:      BufferScopeChannel,
			NewAudio: func(paths []string, sampleRate int) (SampleAudio, error) {
				return newFiniteSampleAudio([][]int{interleaved}), nil
			},
		},
	)
	if err != nil {
		ts.Fatalf("NewRuntime: %v", err)
	}
	ts.Cleanup(func() { _ = runtime.Close() })
	runtime.UpdateChannelIndex(0, 0, t.TrackMusic)
	return runtime
}

func stereoSine(frequency, leftAmplitude, rightAmplitude float64, frames int) []int {
	data := make([]int, frames*stereoChannels)
	for frame := range frames {
		value := math.Sin(2 * math.Pi * frequency * float64(frame) / dopplerPCMRate)
		data[frame*2] = int(math.Round(leftAmplitude * value))
		data[frame*2+1] = int(math.Round(rightAmplitude * value))
	}
	return data
}

func sampleDopplerRun(ts *testing.T, runtime *Runtime, frames int, rate func(frame int) float64) (left, right []float64) {
	ts.Helper()
	for frame := range frames {
		l, r, ok := runtime.SampleDoppler(0, rate(frame))
		if !ok {
			ts.Fatalf("SampleDoppler stopped at frame %d", frame)
		}
		left = append(left, float64(l))
		right = append(right, float64(r))
	}
	return left, right
}

func TestSampleDopplerUnitRateIsIdentity(ts *testing.T) {
	input := stereoSine(997, 12000, -7000, 4000)
	runtime := newDopplerTestRuntime(ts, input)
	left, right := sampleDopplerRun(ts, runtime, 3000, func(int) float64 { return 1 })
	for frame := range left {
		if int(left[frame]) != input[frame*2] || int(right[frame]) != input[frame*2+1] {
			ts.Fatalf("frame %d: got [%.0f %.0f], want [%d %d]", frame, left[frame], right[frame], input[frame*2], input[frame*2+1])
		}
	}
}

func TestSampleDopplerCubicInterpolationTracksResampledSine(ts *testing.T) {
	const frequency, rate, amplitude = 8000.0, 1.03, 12000.0
	runtime := newDopplerTestRuntime(ts, stereoSine(frequency, amplitude, amplitude, 12000))
	left, _ := sampleDopplerRun(ts, runtime, 10000, func(int) float64 { return rate })

	var hermiteError, linearError float64
	for frame := range left {
		position := float64(frame) * rate
		ideal := amplitude * math.Sin(2*math.Pi*frequency*position/dopplerPCMRate)
		hermiteError += (left[frame] - ideal) * (left[frame] - ideal)

		index := math.Floor(position)
		fraction := position - index
		start := amplitude * math.Sin(2*math.Pi*frequency*index/dopplerPCMRate)
		end := amplitude * math.Sin(2*math.Pi*frequency*(index+1)/dopplerPCMRate)
		linear := start + (end-start)*fraction
		linearError += (linear - ideal) * (linear - ideal)
	}
	hermiteDB := 10 * math.Log10(hermiteError/float64(len(left))/(amplitude*amplitude/2))
	linearDB := 10 * math.Log10(linearError/float64(len(left))/(amplitude*amplitude/2))
	if hermiteDB > -28 || hermiteDB > linearDB-8 {
		ts.Fatalf("interpolation error at 8 kHz: cubic %.1f dB, linear %.1f dB", hermiteDB, linearDB)
	}
}

func TestSampleDopplerModulationAddsLittleAmplitudeRipple(ts *testing.T) {
	const frequency, amplitude = 6000.0, 12000.0
	runtime := newDopplerTestRuntime(ts, stereoSine(frequency, amplitude, amplitude, 50000))
	left, _ := sampleDopplerRun(ts, runtime, dopplerPCMRate, func(frame int) float64 {
		return 1 + 0.20*math.Sin(2*math.Pi*8*float64(frame)/dopplerPCMRate)
	})

	window := dopplerPCMRate / 500
	low, high := math.Inf(1), 0.0
	for start := 0; start+window <= len(left); start += window {
		var energy float64
		for _, value := range left[start : start+window] {
			energy += value * value
		}
		rms := math.Sqrt(energy / float64(window))
		low, high = min(low, rms), max(high, rms)
	}
	if ripple := 20 * math.Log10(high/low); ripple > 0.5 {
		ts.Fatalf("amplitude ripple %.2f dB at 6 kHz", ripple)
	}
}

func TestSampleDopplerKeepsStereoCoherent(ts *testing.T) {
	runtime := newDopplerTestRuntime(ts, stereoSine(440, 12000, -6000, 50000))
	left, right := sampleDopplerRun(ts, runtime, 40000, func(frame int) float64 {
		return 1 + 0.20*math.Sin(2*math.Pi*8*float64(frame)/dopplerPCMRate)
	})
	for frame := range left {
		if math.Abs(right[frame]+left[frame]/2) > 1.5 {
			ts.Fatalf("frame %d: right %.0f is not -left/2 (%.0f)", frame, right[frame], -left[frame]/2)
		}
	}
}

func TestSampleDopplerPreservesSilence(ts *testing.T) {
	runtime := newDopplerTestRuntime(ts, make([]int, 20000*stereoChannels))
	left, right := sampleDopplerRun(ts, runtime, 15000, func(frame int) float64 {
		return 1 + 0.20*math.Sin(2*math.Pi*8*float64(frame)/dopplerPCMRate)
	})
	for frame := range left {
		if left[frame] != 0 || right[frame] != 0 {
			ts.Fatalf("frame %d: silence became [%.0f %.0f]", frame, left[frame], right[frame])
		}
	}
}

func TestSampleDopplerResetStartsWithoutStaleHistory(ts *testing.T) {
	input := stereoSine(300, 10000, 10000, 4000)
	runtime := newDopplerTestRuntime(ts, input)
	sampleDopplerRun(ts, runtime, 100, func(int) float64 { return 1 })
	runtime.ResetDoppler(0)
	left, _ := sampleDopplerRun(ts, runtime, 50, func(int) float64 { return 1 })
	// The mock cannot rewind, so playback resumes after the frames already read.
	for frame := range left {
		if want := input[(dopplerReadFrames+frame)*2]; int(left[frame]) != want {
			ts.Fatalf("frame %d after reset: got %.0f, want %d", frame, left[frame], want)
		}
	}
}
