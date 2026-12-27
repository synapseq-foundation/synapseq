// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package audio

import (
	"math"
	"testing"

	efx "github.com/synapseq-foundation/synapseq/v4/internal/audio/effects"
	wt "github.com/synapseq-foundation/synapseq/v4/internal/audio/wavetable"
	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

const (
	dopplerTestRate     = 44100
	dopplerTestMaxDepth = 0.20
)

type dopplerTone struct {
	kind      t.TrackType
	carrier   float64
	resonance float64
	rate      float64
	intensity float64
}

func newDopplerRenderer(sampleRate int, tone dopplerTone) *AudioRenderer {
	renderer := newMixTestRenderer()
	renderer.SampleRate = sampleRate
	renderer.effectProcessor = efx.NewProcessor(sampleRate, renderer.waveTables)

	var increment [4]int
	switch tone.kind {
	case t.TrackBinauralBeat, t.TrackMonauralBeat:
		increment[0] = frequencyToIncrement(sampleRate, tone.carrier+tone.resonance/2)
		increment[1] = frequencyToIncrement(sampleRate, tone.carrier-tone.resonance/2)
	case t.TrackHarmonicBox:
		a, b, c, d := t.HarmonicBoxFrequencies(tone.carrier, tone.resonance)
		increment = [4]int{
			frequencyToIncrement(sampleRate, a),
			frequencyToIncrement(sampleRate, b),
			frequencyToIncrement(sampleRate, c),
			frequencyToIncrement(sampleRate, d),
		}
	default:
		increment[0] = frequencyToIncrement(sampleRate, tone.carrier)
	}
	effect := t.Effect{Type: t.EffectDoppler, Value: tone.rate, Intensity: t.IntensityType(tone.intensity)}
	track := t.Track{Type: tone.kind, Carrier: tone.carrier, Resonance: tone.resonance, Waveform: t.WaveformSine, Effect: effect}

	renderer.channels[0] = t.Channel{
		Track:         track,
		WaveformStart: int(wt.SineID),
		WaveformEnd:   int(wt.SineID),
		Type:          tone.kind,
		Amplitude:     [2]int{1024, 1024},
		Increment:     increment,
		Effect:        t.EffectState{Increment: frequencyToIncrement(sampleRate, tone.rate)},
	}
	renderer.activeChannels[0] = 0
	renderer.activeCount = 1
	renderer.hasChannelPlan = true
	renderer.signals[0] = channelSignalState{
		resolved:  true,
		kind:      tone.kind,
		waveform:  efx.WaveformMorph{Start: wt.SineID, End: wt.SineID},
		amplitude: [2]int{1024, 1024},
		increment: increment,
		effect:    effect,
	}
	return renderer
}

func setDopplerRate(renderer *AudioRenderer, rate float64) {
	renderer.signals[0].effect.Value = rate
	renderer.channels[0].Effect.Increment = frequencyToIncrement(renderer.SampleRate, rate)
}

// renderDoppler skips one second of warm-up and returns the next seconds.
func renderDoppler(renderer *AudioRenderer, seconds float64) (left, right []float64) {
	frames := int(seconds * float64(renderer.SampleRate))
	skip := renderer.SampleRate
	buffer := make([]int, t.BufferSize*audioChannels)
	for produced := 0; produced < skip+frames; produced += t.BufferSize {
		renderer.mix(buffer)
		for frame := range t.BufferSize {
			position := produced + frame
			if position >= skip && position < skip+frames {
				left = append(left, float64(buffer[frame*2]))
				right = append(right, float64(buffer[frame*2+1]))
			}
		}
	}
	return left, right
}

type frequencyPoint struct{ time, frequency float64 }

// instantaneousFrequency measures the period between upward zero crossings.
func instantaneousFrequency(samples []float64, sampleRate int) []frequencyPoint {
	var crossings []float64
	for index := 1; index < len(samples); index++ {
		if samples[index-1] < 0 && samples[index] >= 0 {
			fraction := -samples[index-1] / (samples[index] - samples[index-1])
			crossings = append(crossings, float64(index-1)+fraction)
		}
	}
	points := make([]frequencyPoint, 0, len(crossings))
	for index := 1; index < len(crossings); index++ {
		period := (crossings[index] - crossings[index-1]) / float64(sampleRate)
		points = append(points, frequencyPoint{
			time:      (crossings[index] + crossings[index-1]) / 2 / float64(sampleRate),
			frequency: 1 / period,
		})
	}
	return points
}

func frequencyAt(points []frequencyPoint, time float64) float64 {
	for index := 1; index < len(points); index++ {
		if points[index].time >= time {
			previous := points[index-1]
			fraction := (time - previous.time) / (points[index].time - previous.time)
			return previous.frequency + (points[index].frequency-previous.frequency)*fraction
		}
	}
	return points[len(points)-1].frequency
}

func frequencyRange(points []frequencyPoint) (low, high float64) {
	low, high = math.Inf(1), math.Inf(-1)
	for _, point := range points {
		low = min(low, point.frequency)
		high = max(high, point.frequency)
	}
	return low, high
}

func modulationCycles(points []frequencyPoint, center float64) int {
	cycles := 0
	for index := 1; index < len(points); index++ {
		if points[index-1].frequency < center && points[index].frequency >= center {
			cycles++
		}
	}
	return cycles
}

func hannAmplitude(samples []float64, frequency float64, sampleRate int) float64 {
	var real, imaginary, weights float64
	last := float64(len(samples) - 1)
	for index, value := range samples {
		weight := 0.5 - 0.5*math.Cos(2*math.Pi*float64(index)/last)
		phase := 2 * math.Pi * frequency * float64(index) / float64(sampleRate)
		real += weight * value * math.Cos(phase)
		imaginary -= weight * value * math.Sin(phase)
		weights += weight
	}
	return 2 * math.Hypot(real, imaginary) / weights
}

func peakAmplitude(samples []float64) float64 {
	peak := 0.0
	for _, value := range samples {
		peak = max(peak, math.Abs(value))
	}
	return peak
}

func TestDopplerModulatesFrequencyProportionally(ts *testing.T) {
	cases := []struct {
		carrier, rate, depth float64
	}{
		{240, 8, 0.02},
		{440, 10, 0.01},
		{1000, 12, 0.05},
		{200, 4, 0.025},
	}
	for _, tc := range cases {
		renderer := newDopplerRenderer(dopplerTestRate, dopplerTone{
			kind: t.TrackPureTone, carrier: tc.carrier, rate: tc.rate, intensity: tc.depth / dopplerTestMaxDepth,
		})
		left, _ := renderDoppler(renderer, 2)
		points := instantaneousFrequency(left, dopplerTestRate)

		low, high := frequencyRange(points)
		wantLow, wantHigh := tc.carrier*(1-tc.depth), tc.carrier*(1+tc.depth)
		tolerance := max(0.1, 0.02*tc.carrier*tc.depth)
		if math.Abs(low-wantLow) > tolerance || math.Abs(high-wantHigh) > tolerance {
			ts.Errorf("%.0f Hz / %.0f Hz / %.1f%%: range %.2f-%.2f Hz, want %.2f-%.2f Hz",
				tc.carrier, tc.rate, tc.depth*100, low, high, wantLow, wantHigh)
		}
		if cycles := modulationCycles(points, tc.carrier); math.Abs(float64(cycles)-2*tc.rate) > 1 {
			ts.Errorf("%.0f Hz: %d modulation cycles in 2 s, want %.0f", tc.carrier, cycles, 2*tc.rate)
		}
	}
}

func TestDopplerSidebandsFollowBessel(ts *testing.T) {
	const carrier, rate, depth = 240.0, 8.0, 0.02
	renderer := newDopplerRenderer(dopplerTestRate, dopplerTone{
		kind: t.TrackPureTone, carrier: carrier, rate: rate, intensity: depth / dopplerTestMaxDepth,
	})
	left, _ := renderDoppler(renderer, 1)
	amplitude := peakAmplitude(left)
	beta := depth * carrier / rate

	for n := range 4 {
		want := math.Abs(math.Jn(n, beta)) * amplitude
		for _, sign := range []float64{-1, 1} {
			got := hannAmplitude(left, carrier+sign*float64(n)*rate, dopplerTestRate)
			if math.Abs(got-want) > 0.01*amplitude {
				ts.Errorf("sideband n=%+.0f: amplitude %.1f, want %.1f", sign*float64(n), got, want)
			}
		}
	}
	for _, offGrid := range []float64{carrier - 1.5*rate, carrier + rate/2, carrier + 2.5*rate} {
		if got := hannAmplitude(left, offGrid, dopplerTestRate); got > 0.005*amplitude {
			ts.Errorf("energy outside fc ± n·fm at %.1f Hz: %.2f", offGrid, got)
		}
	}
}

func TestDopplerDoesNotModulateAmplitude(ts *testing.T) {
	renderer := newDopplerRenderer(dopplerTestRate, dopplerTone{
		kind: t.TrackPureTone, carrier: 240, rate: 8, intensity: 1,
	})
	left, _ := renderDoppler(renderer, 1)

	samplesPerCycle := dopplerTestRate / 240
	low, high := math.Inf(1), 0.0
	for start := 0; start+samplesPerCycle <= len(left); start += samplesPerCycle {
		peak := peakAmplitude(left[start : start+samplesPerCycle])
		low, high = min(low, peak), max(high, peak)
	}
	if high/low > 1.01 {
		ts.Fatalf("cycle peaks vary between %.1f and %.1f", low, high)
	}
}

func TestDopplerPreservesBinauralBeat(ts *testing.T) {
	renderer := newDopplerRenderer(dopplerTestRate, dopplerTone{
		kind: t.TrackBinauralBeat, carrier: 240, resonance: 8, rate: 8, intensity: 0.5,
	})
	left, right := renderDoppler(renderer, 1)
	leftPoints := instantaneousFrequency(left, dopplerTestRate)
	rightPoints := instantaneousFrequency(right, dopplerTestRate)

	low, high := frequencyRange(leftPoints)
	if math.Abs(low-220) > 0.3 || math.Abs(high-268) > 0.3 {
		ts.Fatalf("left carrier range %.2f-%.2f Hz, want about 220-268 Hz", low, high)
	}
	for _, point := range leftPoints[1 : len(leftPoints)-1] {
		beat := point.frequency - frequencyAt(rightPoints, point.time)
		if math.Abs(beat-8) > 0.25 {
			ts.Fatalf("binaural beat %.3f Hz at %.3f s, want 8 Hz", beat, point.time)
		}
	}
}

func TestDopplerKeepsVoicePhaseDifferences(ts *testing.T) {
	for _, kind := range []t.TrackType{t.TrackBinauralBeat, t.TrackMonauralBeat, t.TrackHarmonicBox} {
		tone := dopplerTone{kind: kind, carrier: 300, resonance: 10, rate: 8, intensity: 1}
		modulated := newDopplerRenderer(dopplerTestRate, tone)
		tone.intensity = 0
		plain := newDopplerRenderer(dopplerTestRate, tone)

		buffer := make([]int, t.BufferSize*audioChannels)
		for range 50 {
			modulated.mix(buffer)
			plain.mix(buffer)
		}
		voices := 2
		if kind == t.TrackHarmonicBox {
			voices = 4
		}
		for voice := 1; voice < voices; voice++ {
			got := (modulated.channels[0].Offset[voice] - modulated.channels[0].Offset[0]) & phaseMask
			want := (plain.channels[0].Offset[voice] - plain.channels[0].Offset[0]) & phaseMask
			if got != want {
				ts.Errorf("%v voice %d: phase difference %d, want %d", kind, voice, got, want)
			}
		}
	}
}

func TestDopplerRateChangeIsContinuous(ts *testing.T) {
	renderer := newDopplerRenderer(dopplerTestRate, dopplerTone{
		kind: t.TrackPureTone, carrier: 240, rate: 8, intensity: 1,
	})
	buffer := make([]int, t.BufferSize*audioChannels)
	var left []float64
	for block := range 120 {
		if block == 60 {
			setDopplerRate(renderer, 12)
		}
		renderer.mix(buffer)
		for frame := range t.BufferSize {
			left = append(left, float64(buffer[frame*2]))
		}
	}

	amplitude := peakAmplitude(left)
	limit := 2 * math.Pi * 240 * (1 + dopplerTestMaxDepth) * amplitude / dopplerTestRate * 1.02
	for index := 1; index < len(left); index++ {
		if jump := math.Abs(left[index] - left[index-1]); jump > limit {
			ts.Fatalf("sample %d: jump %.1f exceeds %.1f", index, jump, limit)
		}
	}
	points := instantaneousFrequency(left, dopplerTestRate)
	maxStep := 2 * math.Pi * 12 * (240 * dopplerTestMaxDepth) / 240 * 1.2
	for index := 1; index < len(points); index++ {
		if step := math.Abs(points[index].frequency - points[index-1].frequency); step > maxStep {
			ts.Fatalf("frequency jumps %.2f Hz at %.3f s", step, points[index].time)
		}
	}
}

func TestDopplerZeroIntensityAndZeroRateLeaveToneUnchanged(ts *testing.T) {
	plain := newDopplerRenderer(dopplerTestRate, dopplerTone{kind: t.TrackPureTone, carrier: 240})
	plain.signals[0].effect = t.Effect{}
	plain.channels[0].Track.Effect = t.Effect{}
	want, _ := renderDoppler(plain, 0.5)

	for _, tone := range []dopplerTone{
		{kind: t.TrackPureTone, carrier: 240, rate: 8, intensity: 0},
		{kind: t.TrackPureTone, carrier: 240, rate: 0, intensity: 1},
	} {
		got, _ := renderDoppler(newDopplerRenderer(dopplerTestRate, tone), 0.5)
		for index := range want {
			if got[index] != want[index] {
				ts.Fatalf("rate %.0f intensity %.0f: sample %d = %.0f, want %.0f", tone.rate, tone.intensity, index, got[index], want[index])
			}
		}
	}
}

func TestDopplerAcrossSampleRates(ts *testing.T) {
	for _, sampleRate := range []int{48000, 96000} {
		renderer := newDopplerRenderer(sampleRate, dopplerTone{
			kind: t.TrackPureTone, carrier: 240, rate: 8, intensity: 0.1,
		})
		left, _ := renderDoppler(renderer, 1)
		low, high := frequencyRange(instantaneousFrequency(left, sampleRate))
		if math.Abs(low-235.2) > 0.1 || math.Abs(high-244.8) > 0.1 {
			ts.Errorf("%d Hz: range %.2f-%.2f Hz, want 235.20-244.80 Hz", sampleRate, low, high)
		}
	}
}

func TestDopplerRenderIsDeterministic(ts *testing.T) {
	tone := dopplerTone{kind: t.TrackBinauralBeat, carrier: 240, resonance: 8, rate: 8, intensity: 0.5}
	firstLeft, firstRight := renderDoppler(newDopplerRenderer(dopplerTestRate, tone), 0.5)
	secondLeft, secondRight := renderDoppler(newDopplerRenderer(dopplerTestRate, tone), 0.5)
	for index := range firstLeft {
		if firstLeft[index] != secondLeft[index] || firstRight[index] != secondRight[index] {
			ts.Fatalf("frame %d differs between identical renders", index)
		}
	}
}
