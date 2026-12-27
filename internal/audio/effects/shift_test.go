// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package effects

import (
	"math"
	"testing"

	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

const (
	shiftTestSampleRate   = 44100
	shiftTestAmplitude    = 12000.0
	shiftMinSuppressionDB = 35.0
)

type shiftTone struct {
	frequency float64
	amplitude float64
}

func shiftRun(sampleRate int, effect t.Effect, leftTones, rightTones []shiftTone) ([]int, []int) {
	processor := NewProcessor(sampleRate, nil)
	left := make([]int, sampleRate)
	right := make([]int, sampleRate)
	for sample := range 2 * sampleRate {
		inLeft := synthTones(leftTones, sample, sampleRate)
		inRight := synthTones(rightTones, sample, sampleRate)
		outLeft, outRight := processor.ApplyShift(0, effect, inLeft, inRight)
		if sample >= sampleRate {
			left[sample-sampleRate], right[sample-sampleRate] = outLeft, outRight
		}
	}
	return left, right
}

func synthTones(tones []shiftTone, sample, sampleRate int) int {
	var value float64
	for _, tone := range tones {
		value += tone.amplitude * math.Cos(2*math.Pi*tone.frequency*float64(sample)/float64(sampleRate))
	}
	return int(math.Round(value))
}

func toneAmplitude(samples []int, frequency float64, sampleRate int) float64 {
	var realPart, imaginaryPart, windowSum float64
	last := float64(len(samples) - 1)
	for sample, value := range samples {
		window := 0.5 - 0.5*math.Cos(2*math.Pi*float64(sample)/last)
		phase := 2 * math.Pi * frequency * float64(sample) / float64(sampleRate)
		realPart += window * float64(value) * math.Cos(phase)
		imaginaryPart -= window * float64(value) * math.Sin(phase)
		windowSum += window
	}
	return 2 * math.Hypot(realPart, imaginaryPart) / windowSum
}

func decibels(ratio float64) float64 {
	return 20 * math.Log10(ratio)
}

func assertShifted(ts *testing.T, label string, samples []int, sampleRate int, want, unwanted, amplitude float64) {
	ts.Helper()
	wanted := toneAmplitude(samples, want, sampleRate)
	leaked := toneAmplitude(samples, unwanted, sampleRate)
	if math.Abs(wanted-amplitude) > amplitude*0.03 {
		ts.Errorf("%s: amplitude at %.1f Hz = %.1f, want %.1f", label, want, wanted, amplitude)
	}
	if suppression := decibels(wanted / leaked); suppression < shiftMinSuppressionDB {
		ts.Errorf("%s: sideband at %.1f Hz only %.1f dB below %.1f Hz", label, unwanted, suppression, want)
	}
}

func TestApplyShiftTranslatesAbsoluteFrequency(ts *testing.T) {
	cases := []struct{ input, separation float64 }{
		{100, 8},
		{240, 8},
		{440, 12},
		{1000, 20},
	}
	for _, tc := range cases {
		effect := t.Effect{Type: t.EffectShift, Value: tc.separation, Intensity: 1}
		tones := []shiftTone{{tc.input, shiftTestAmplitude}}
		left, right := shiftRun(shiftTestSampleRate, effect, tones, tones)

		up, down := tc.input+tc.separation/2, tc.input-tc.separation/2
		assertShifted(ts, "left", left, shiftTestSampleRate, up, down, shiftTestAmplitude*shiftMaxWet)
		assertShifted(ts, "right", right, shiftTestSampleRate, down, up, shiftTestAmplitude*shiftMaxWet)
	}
}

func TestApplyShiftTranslatesEveryComponentByTheSameOffset(ts *testing.T) {
	effect := t.Effect{Type: t.EffectShift, Value: 10, Intensity: 1}
	tones := []shiftTone{{150, 6000}, {700, 4000}, {3000, 2000}}
	left, right := shiftRun(shiftTestSampleRate, effect, tones, tones)

	for _, tone := range tones {
		assertShifted(ts, "left", left, shiftTestSampleRate, tone.frequency+5, tone.frequency-5, tone.amplitude*shiftMaxWet)
		assertShifted(ts, "right", right, shiftTestSampleRate, tone.frequency-5, tone.frequency+5, tone.amplitude*shiftMaxWet)
	}
}

func TestApplyShiftAcrossSampleRates(ts *testing.T) {
	for _, sampleRate := range []int{44100, 48000, 96000} {
		for _, tc := range []struct{ input, separation float64 }{{240, 8}, {1000, 20}} {
			effect := t.Effect{Type: t.EffectShift, Value: tc.separation, Intensity: 1}
			tones := []shiftTone{{tc.input, shiftTestAmplitude}}
			left, right := shiftRun(sampleRate, effect, tones, tones)

			up, down := tc.input+tc.separation/2, tc.input-tc.separation/2
			assertShifted(ts, "left", left, sampleRate, up, down, shiftTestAmplitude*shiftMaxWet)
			assertShifted(ts, "right", right, sampleRate, down, up, shiftTestAmplitude*shiftMaxWet)
		}
	}
}

func TestApplyShiftMixesDryAndWetByIntensity(ts *testing.T) {
	for _, intensity := range []float64{0, 0.25, 0.5, 1} {
		effect := t.Effect{Type: t.EffectShift, Value: 8, Intensity: t.IntensityType(intensity)}
		tones := []shiftTone{{240, shiftTestAmplitude}}
		left, right := shiftRun(shiftTestSampleRate, effect, tones, tones)

		wet := intensity * shiftMaxWet
		checks := []struct {
			label     string
			samples   []int
			frequency float64
			want      float64
		}{
			{"left dry", left, 240, 1 - wet},
			{"left wet", left, 244, wet},
			{"right dry", right, 240, 1 - wet},
			{"right wet", right, 236, wet},
		}
		for _, check := range checks {
			got := toneAmplitude(check.samples, check.frequency, shiftTestSampleRate) / shiftTestAmplitude
			if math.Abs(got-check.want) > 0.02 {
				ts.Errorf("intensity %.2f %s: relative amplitude %.3f, want %.3f", intensity, check.label, got, check.want)
			}
		}
	}
}

func TestApplyShiftBeatDepthGrowsWithIntensity(ts *testing.T) {
	previous := -1.0
	for _, intensity := range []float64{0, 0.25, 0.5, 0.75, 1} {
		effect := t.Effect{Type: t.EffectShift, Value: 8, Intensity: t.IntensityType(intensity)}
		tones := []shiftTone{{240, shiftTestAmplitude}}
		left, _ := shiftRun(shiftTestSampleRate, effect, tones, tones)

		dry := toneAmplitude(left, 240, shiftTestSampleRate)
		wet := toneAmplitude(left, 244, shiftTestSampleRate)
		depth := 2 * min(dry, wet) / (dry + wet)
		if math.Abs(depth-intensity) > 0.03 || depth <= previous {
			ts.Errorf("intensity %.2f: beat depth %.3f, want %.3f and above %.3f", intensity, depth, intensity, previous)
		}
		previous = depth
	}
}

func TestApplyShiftDryIsAlignedWithWet(ts *testing.T) {
	for _, frequency := range []float64{30, 100, 440, 2000, 8000, 16000} {
		effect := t.Effect{Type: t.EffectShift, Value: 0, Intensity: 0.5}
		tones := []shiftTone{{frequency, shiftTestAmplitude}}
		left, right := shiftRun(shiftTestSampleRate, effect, tones, tones)
		for label, samples := range map[string][]int{"left": left, "right": right} {
			got := toneAmplitude(samples, frequency, shiftTestSampleRate)
			if math.Abs(got-shiftTestAmplitude) > shiftTestAmplitude*0.01 {
				ts.Errorf("%.0f Hz %s: amplitude %.1f, want %.1f", frequency, label, got, shiftTestAmplitude)
			}
		}
	}
}

func TestApplyShiftOutputMatchesInPhasePathWithoutOffsetOrIntensity(ts *testing.T) {
	for _, effect := range []t.Effect{
		{Type: t.EffectShift, Value: 0, Intensity: 0.7},
		{Type: t.EffectShift, Value: 10, Intensity: 0},
	} {
		processor := NewProcessor(shiftTestSampleRate, nil)
		var reference [2]quadratureFilter
		for sample := range 4096 {
			inLeft := synthTones([]shiftTone{{330, 9000}, {5000, 3000}}, sample, shiftTestSampleRate)
			inRight := synthTones([]shiftTone{{120, 7000}}, sample, shiftTestSampleRate)
			wantLeft, _ := reference[0].process(float64(inLeft))
			wantRight, _ := reference[1].process(float64(inRight))

			left, right := processor.ApplyShift(0, effect, inLeft, inRight)
			if left != int(math.Round(wantLeft)) || right != int(math.Round(wantRight)) {
				ts.Fatalf("value %.0f intensity %.1f sample %d: got [%d %d], want [%.0f %.0f]",
					effect.Value, effect.Intensity, sample, left, right, wantLeft, wantRight)
			}
		}
	}
}

func TestApplyShiftKeepsStereoChannelsIndependent(ts *testing.T) {
	effect := t.Effect{Type: t.EffectShift, Value: 10, Intensity: 1}
	left, right := shiftRun(shiftTestSampleRate, effect,
		[]shiftTone{{300, shiftTestAmplitude}},
		[]shiftTone{{700, shiftTestAmplitude}})

	assertShifted(ts, "left", left, shiftTestSampleRate, 305, 295, shiftTestAmplitude*shiftMaxWet)
	assertShifted(ts, "right", right, shiftTestSampleRate, 695, 705, shiftTestAmplitude*shiftMaxWet)
	for _, leak := range []float64{695, 700, 705} {
		if got := toneAmplitude(left, leak, shiftTestSampleRate); got > 1 {
			ts.Errorf("right-channel content leaked into left at %.0f Hz: %.2f", leak, got)
		}
	}
	for _, leak := range []float64{295, 300, 305} {
		if got := toneAmplitude(right, leak, shiftTestSampleRate); got > 1 {
			ts.Errorf("left-channel content leaked into right at %.0f Hz: %.2f", leak, got)
		}
	}
}

func TestApplyShiftMonoMatchesIdenticalStereoInput(ts *testing.T) {
	mono := NewProcessor(shiftTestSampleRate, nil)
	stereo := NewProcessor(shiftTestSampleRate, nil)
	effect := t.Effect{Type: t.EffectShift, Value: 8, Intensity: 0.4}
	for sample := range 8192 {
		input := synthTones([]shiftTone{{240, 9000}, {1800, 2000}}, sample, shiftTestSampleRate)
		monoLeft, monoRight := mono.ApplyShiftMono(0, effect, input)
		stereoLeft, stereoRight := stereo.ApplyShift(0, effect, input, input)
		if monoLeft != stereoLeft || monoRight != stereoRight {
			ts.Fatalf("sample %d: mono [%d %d], stereo [%d %d]", sample, monoLeft, monoRight, stereoLeft, stereoRight)
		}
	}
}

func TestApplyShiftPreservesSilence(ts *testing.T) {
	processor := NewProcessor(shiftTestSampleRate, nil)
	effect := t.Effect{Type: t.EffectShift, Value: 12, Intensity: 1}
	for sample := range 4096 {
		if left, right := processor.ApplyShift(0, effect, 0, 0); left != 0 || right != 0 {
			ts.Fatalf("sample %d: silence produced [%d %d]", sample, left, right)
		}
	}
}

func TestApplyShiftParameterStepsStayContinuous(ts *testing.T) {
	const carrier = 240.0
	steps := []struct {
		name          string
		before, after t.Effect
	}{
		{"frequency", t.Effect{Type: t.EffectShift, Value: 8, Intensity: 1}, t.Effect{Type: t.EffectShift, Value: 12, Intensity: 1}},
		{"intensity", t.Effect{Type: t.EffectShift, Value: 8, Intensity: 0}, t.Effect{Type: t.EffectShift, Value: 8, Intensity: 1}},
		{"both", t.Effect{Type: t.EffectShift, Value: 0, Intensity: 0.2}, t.Effect{Type: t.EffectShift, Value: 20, Intensity: 0.9}},
	}
	maxSlope := shiftTestAmplitude * 2 * math.Sin(math.Pi*(carrier+10)/shiftTestSampleRate) * 1.05

	for _, step := range steps {
		processor := NewProcessor(shiftTestSampleRate, nil)
		previousLeft, previousRight := 0, 0
		for sample := range 4 * t.BufferSize {
			effect := step.before
			if sample >= 2*t.BufferSize {
				effect = step.after
			}
			input := synthTones([]shiftTone{{carrier, shiftTestAmplitude}}, sample, shiftTestSampleRate)
			left, right := processor.ApplyShift(0, effect, input, input)
			if sample > t.BufferSize {
				if slope := math.Abs(float64(left - previousLeft)); slope > maxSlope {
					ts.Fatalf("%s step: left jump %.0f at sample %d exceeds %.0f", step.name, slope, sample, maxSlope)
				}
				if slope := math.Abs(float64(right - previousRight)); slope > maxSlope {
					ts.Fatalf("%s step: right jump %.0f at sample %d exceeds %.0f", step.name, slope, sample, maxSlope)
				}
			}
			previousLeft, previousRight = left, right
		}
	}
}

func TestApplyShiftParameterChangesPreserveRuntimeState(ts *testing.T) {
	processor := NewProcessor(shiftTestSampleRate, nil)
	processor.ApplyShift(0, t.Effect{Type: t.EffectShift, Value: 10, Intensity: 0.25}, 1000, 500)
	before := processor.shiftStates[0]

	processor.ApplyShift(0, t.Effect{Type: t.EffectShift, Value: 12, Intensity: 0.75}, 800, 400)
	after := processor.shiftStates[0]

	if after.left == (quadratureFilter{}) || after.left.inPhase == before.left.inPhase {
		ts.Fatal("filter state was not carried across the parameter change")
	}
	if after.phase <= before.phase {
		ts.Fatalf("oscillator phase did not advance: before=%f after=%f", before.phase, after.phase)
	}
	if after.separation <= 10 || after.separation >= 12 {
		ts.Fatalf("separation = %f, want a smoothed value between 10 and 12", after.separation)
	}
}

func TestApplyShiftWrapsOscillatorPhase(ts *testing.T) {
	processor := NewProcessor(shiftTestSampleRate, nil)
	for _, value := range []float64{20, -20} {
		effect := t.Effect{Type: t.EffectShift, Value: value, Intensity: 1}
		processor.ResetShift(0)
		for range 10 * shiftTestSampleRate {
			processor.ApplyShift(0, effect, 0, 0)
			if phase := processor.shiftStates[0].phase; phase < 0 || phase >= twoPi {
				ts.Fatalf("value %.0f: phase %f escaped [0, 2pi)", value, phase)
			}
		}
	}
}

func TestResetShiftClearsState(ts *testing.T) {
	processor := NewProcessor(shiftTestSampleRate, nil)
	effect := t.Effect{Type: t.EffectShift, Value: 10, Intensity: 1}
	for range 128 {
		processor.ApplyShift(3, effect, 1000, -500)
	}
	processor.ResetShift(3)
	if processor.shiftStates[3] != (shiftState{}) {
		ts.Fatal("shift state was not cleared")
	}
}

func TestApplyShiftRecoversFromNonFiniteState(ts *testing.T) {
	processor := NewProcessor(shiftTestSampleRate, nil)
	effect := t.Effect{Type: t.EffectShift, Value: 10, Intensity: 1}
	processor.ApplyShift(0, effect, 1000, 1000)
	processor.shiftStates[0].left.inPhase[0].y2 = math.NaN()

	if left, right := processor.ApplyShift(0, effect, 700, -300); left != 700 || right != -300 {
		ts.Fatalf("non-finite state produced [%d %d], want the original samples", left, right)
	}
	if processor.shiftStates[0] != (shiftState{}) {
		ts.Fatal("non-finite state was not reset")
	}
}

func TestApplyShiftHasNoSteadyStateAllocations(ts *testing.T) {
	processor := NewProcessor(shiftTestSampleRate, nil)
	effect := t.Effect{Type: t.EffectShift, Value: 10, Intensity: 0.5}
	allocations := testing.AllocsPerRun(100, func() {
		for range 1024 {
			processor.ApplyShift(0, effect, 1000, -500)
			processor.ApplyShiftMono(1, effect, 1000)
		}
	})
	if allocations != 0 {
		ts.Fatalf("shift allocated %f times per run", allocations)
	}
}

func BenchmarkApplyShift(b *testing.B) {
	processor := NewProcessor(shiftTestSampleRate, nil)
	effect := t.Effect{Type: t.EffectShift, Value: 10, Intensity: 0.5}
	b.ReportAllocs()
	b.SetBytes(1024 * 2 * 2)
	b.ResetTimer()
	for range b.N {
		for range 1024 {
			processor.ApplyShift(0, effect, 1000, -500)
		}
	}
}

func BenchmarkApplyShiftMono(b *testing.B) {
	processor := NewProcessor(shiftTestSampleRate, nil)
	effect := t.Effect{Type: t.EffectShift, Value: 10, Intensity: 0.5}
	b.ReportAllocs()
	b.SetBytes(1024 * 2 * 2)
	b.ResetTimer()
	for range b.N {
		for range 1024 {
			processor.ApplyShiftMono(0, effect, 1000)
		}
	}
}
