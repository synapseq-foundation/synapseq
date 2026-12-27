// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package effects

import (
	"math"
	"testing"

	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

func prismRun(sampleRate int, effect t.Effect, leftTones, rightTones []shiftTone) ([]int, []int) {
	processor := NewProcessor(sampleRate, nil)
	left := make([]int, sampleRate)
	right := make([]int, sampleRate)
	for sample := range 2 * sampleRate {
		outLeft, outRight := processor.ApplyPrism(0, effect, synthTones(leftTones, sample, sampleRate), synthTones(rightTones, sample, sampleRate))
		if sample >= sampleRate {
			left[sample-sampleRate] = outLeft
			right[sample-sampleRate] = outRight
		}
	}
	return left, right
}

func assertPrismEar(ts *testing.T, label string, samples []int, sampleRate int, input, offset float64) {
	ts.Helper()
	half := shiftTestAmplitude / 2
	for _, frequency := range []float64{input + offset, input - offset} {
		if got := toneAmplitude(samples, frequency, sampleRate); math.Abs(got-half) > half*0.03 {
			ts.Errorf("%s: amplitude at %.1f Hz = %.1f, want %.1f", label, frequency, got, half)
		}
	}
	if residue := toneAmplitude(samples, input, sampleRate); decibels(half/residue) < shiftMinSuppressionDB {
		ts.Errorf("%s: original %.1f Hz remains at %.1f", label, input, residue)
	}
}

func TestApplyPrismSplitsEachEarLikeACentredHarmonicBox(ts *testing.T) {
	for _, tc := range []struct{ input, beat float64 }{{240, 8}, {440, 10}, {1000, 4}} {
		effect := t.Effect{Type: t.EffectPrism, Value: tc.beat, Intensity: 1}
		tones := []shiftTone{{tc.input, shiftTestAmplitude}}
		left, right := prismRun(shiftTestSampleRate, effect, tones, tones)

		assertPrismEar(ts, "left", left, shiftTestSampleRate, tc.input, 3*tc.beat/2)
		assertPrismEar(ts, "right", right, shiftTestSampleRate, tc.input, tc.beat/2)
	}
}

func TestApplyPrismBeatsFollowTheHarmonicBox(ts *testing.T) {
	effect := t.Effect{Type: t.EffectPrism, Value: 8, Intensity: 1}
	tones := []shiftTone{{240, shiftTestAmplitude}}
	left, right := prismRun(shiftTestSampleRate, effect, tones, tones)

	// Each ear is cos-modulated, so its envelope beats at the spacing of its pair.
	for _, tc := range []struct {
		label   string
		samples []int
		beat    float64
	}{{"left", left, 24}, {"right", right, 8}} {
		envelope := make([]int, len(tc.samples))
		for index, value := range tc.samples {
			envelope[index] = value * value / int(shiftTestAmplitude)
		}
		if got := toneAmplitude(envelope, tc.beat, shiftTestSampleRate); got < shiftTestAmplitude/8 {
			ts.Errorf("%s: envelope at %.0f Hz = %.1f, want a strong beat", tc.label, tc.beat, got)
		}
	}
}

func TestApplyPrismPartialIntensityAddsOriginalToCopyBeats(ts *testing.T) {
	effect := t.Effect{Type: t.EffectPrism, Value: 8, Intensity: 0.5}
	tones := []shiftTone{{240, shiftTestAmplitude}}
	left, right := prismRun(shiftTestSampleRate, effect, tones, tones)

	// Below 100 the original sits between its copies, so each ear also beats
	// at half its copy spacing: 3f/2 left and f/2 right, stronger than the box rate.
	for _, tc := range []struct {
		label         string
		samples       []int
		extra, intent float64
	}{{"left", left, 12, 24}, {"right", right, 4, 8}} {
		envelope := make([]int, len(tc.samples))
		for index, value := range tc.samples {
			envelope[index] = value * value / int(shiftTestAmplitude)
		}
		extra := toneAmplitude(envelope, tc.extra, shiftTestSampleRate)
		intent := toneAmplitude(envelope, tc.intent, shiftTestSampleRate)
		if extra < 2*intent {
			ts.Errorf("%s: beat at %.0f Hz = %.1f, box beat at %.0f Hz = %.1f", tc.label, tc.extra, extra, tc.intent, intent)
		}
	}
}

func TestApplyPrismIntensityMixesOriginalAndCopies(ts *testing.T) {
	for _, intensity := range []float64{0, 0.25, 0.5, 1} {
		effect := t.Effect{Type: t.EffectPrism, Value: 8, Intensity: t.IntensityType(intensity)}
		tones := []shiftTone{{240, shiftTestAmplitude}}
		_, right := prismRun(shiftTestSampleRate, effect, tones, tones)

		dry := toneAmplitude(right, 240, shiftTestSampleRate) / shiftTestAmplitude
		copy := toneAmplitude(right, 244, shiftTestSampleRate) / shiftTestAmplitude
		if math.Abs(dry-(1-intensity)) > 0.02 || math.Abs(copy-intensity/2) > 0.02 {
			ts.Errorf("intensity %.2f: original %.3f copy %.3f, want %.3f and %.3f", intensity, dry, copy, 1-intensity, intensity/2)
		}
	}
}

func TestApplyPrismKeepsStereoChannelsIndependent(ts *testing.T) {
	effect := t.Effect{Type: t.EffectPrism, Value: 10, Intensity: 1}
	left, right := prismRun(shiftTestSampleRate, effect, []shiftTone{{300, shiftTestAmplitude}}, []shiftTone{{700, shiftTestAmplitude}})

	assertPrismEar(ts, "left", left, shiftTestSampleRate, 300, 15)
	assertPrismEar(ts, "right", right, shiftTestSampleRate, 700, 5)
	for _, leak := range []float64{685, 715, 695, 705} {
		if got := toneAmplitude(left, leak, shiftTestSampleRate); got > 1 {
			ts.Errorf("right content leaked into left at %.0f Hz: %.2f", leak, got)
		}
	}
}

func TestApplyPrismMonoMatchesIdenticalStereoInput(ts *testing.T) {
	stereo := NewProcessor(shiftTestSampleRate, nil)
	mono := NewProcessor(shiftTestSampleRate, nil)
	effect := t.Effect{Type: t.EffectPrism, Value: 8, Intensity: 0.7}
	for sample := range shiftTestSampleRate / 4 {
		input := synthTones([]shiftTone{{240, shiftTestAmplitude}, {1500, 3000}}, sample, shiftTestSampleRate)
		wantLeft, wantRight := stereo.ApplyPrism(0, effect, input, input)
		gotLeft, gotRight := mono.ApplyPrismMono(0, effect, input)
		if gotLeft != wantLeft || gotRight != wantRight {
			ts.Fatalf("sample %d: mono [%d %d], stereo [%d %d]", sample, gotLeft, gotRight, wantLeft, wantRight)
		}
	}
}

func TestApplyPrismPreservesSilence(ts *testing.T) {
	processor := NewProcessor(shiftTestSampleRate, nil)
	effect := t.Effect{Type: t.EffectPrism, Value: 8, Intensity: 1}
	for sample := range shiftTestSampleRate {
		if left, right := processor.ApplyPrism(0, effect, 0, 0); left != 0 || right != 0 {
			ts.Fatalf("sample %d: silence became [%d %d]", sample, left, right)
		}
	}
}

func TestApplyPrismParameterStepsStayContinuous(ts *testing.T) {
	const carrier = 240.0
	maxSlope := shiftTestAmplitude * 2 * math.Sin(math.Pi*(carrier+1.5*12)/shiftTestSampleRate) * 1.05
	processor := NewProcessor(shiftTestSampleRate, nil)
	previous := 0
	for sample := range 4 * t.BufferSize {
		effect := t.Effect{Type: t.EffectPrism, Value: 8, Intensity: 0.2}
		if sample >= 2*t.BufferSize {
			effect = t.Effect{Type: t.EffectPrism, Value: 12, Intensity: 1}
		}
		input := synthTones([]shiftTone{{carrier, shiftTestAmplitude}}, sample, shiftTestSampleRate)
		left, _ := processor.ApplyPrism(0, effect, input, input)
		if sample > t.BufferSize {
			if slope := math.Abs(float64(left - previous)); slope > maxSlope {
				ts.Fatalf("sample %d: jump %.0f exceeds %.0f", sample, slope, maxSlope)
			}
		}
		previous = left
	}
}

func TestApplyPrismHasNoSteadyStateAllocations(ts *testing.T) {
	processor := NewProcessor(shiftTestSampleRate, nil)
	effect := t.Effect{Type: t.EffectPrism, Value: 8, Intensity: 0.5}
	if allocations := testing.AllocsPerRun(1000, func() { processor.ApplyPrism(0, effect, 1000, -500) }); allocations != 0 {
		ts.Fatalf("allocations = %.0f, want 0", allocations)
	}
}

func BenchmarkApplyPrism(b *testing.B) {
	processor := NewProcessor(shiftTestSampleRate, nil)
	effect := t.Effect{Type: t.EffectPrism, Value: 8, Intensity: 0.5}
	b.ReportAllocs()
	for index := 0; b.Loop(); index++ {
		processor.ApplyPrism(0, effect, index&0x3fff, -index&0x3fff)
	}
}
