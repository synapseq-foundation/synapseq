// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package space

import (
	"math"
	"math/cmplx"
	"testing"

	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

func mustCompile(tb testing.TB, sampleRate int, definitions ...t.SpaceDefinition) *Registry {
	tb.Helper()
	registry, err := Compile(definitions, sampleRate)
	if err != nil {
		tb.Fatalf("Compile error: %v", err)
	}
	return registry
}

func TestCompile(ts *testing.T) {
	registry := mustCompile(ts, 44100, t.SpaceDefinition{Name: "drift", Points: []t.SpacePoint{{X: -1}, {X: 1}}})
	for _, name := range []t.SpaceName{t.SpaceOrbit, t.SpaceEight, t.SpaceSpiral, t.SpaceZen, "drift"} {
		if !registry.Has(name) {
			ts.Errorf("expected registry to contain %q", name)
		}
	}
	if registry.Has("missing") {
		ts.Error("expected registry to reject unknown space")
	}
}

func TestCompileErrors(ts *testing.T) {
	tests := []struct {
		name        string
		definitions []t.SpaceDefinition
		sampleRate  int
	}{
		{"sample rate", nil, 0},
		{"builtin collision", []t.SpaceDefinition{{Name: t.SpaceOrbit, Points: []t.SpacePoint{{}, {}}}}, 44100},
		{"duplicate", []t.SpaceDefinition{{Name: "a", Points: []t.SpacePoint{{}, {}}}, {Name: "a", Points: []t.SpacePoint{{}, {}}}}, 44100},
		{"too few", []t.SpaceDefinition{{Name: "a", Points: []t.SpacePoint{{}}}}, 44100},
		{"out of range", []t.SpaceDefinition{{Name: "a", Points: []t.SpacePoint{{X: 2}, {}}}}, 44100},
		{"nan", []t.SpaceDefinition{{Name: "a", Points: []t.SpacePoint{{Y: math.NaN()}, {}}}}, 44100},
	}
	for _, test := range tests {
		if _, err := Compile(test.definitions, test.sampleRate); err == nil {
			ts.Errorf("%s: expected error", test.name)
		}
	}
}

func TestPositionClosedPath(ts *testing.T) {
	registry := mustCompile(ts, 44100)
	tests := []struct {
		phase float64
		x, y  float64
	}{
		{0, 0, 0.6},
		{0.25, 0.6, 0},
		{0.5, 0, -0.6},
		{0.75, -0.6, 0},
		{1, 0, 0.6},
	}
	for _, test := range tests {
		point := registry.Position(t.SpaceZen, test.phase)
		if math.Abs(point.X-test.x) > 1e-3 || math.Abs(point.Y-test.y) > 1e-3 || point.Z != 0 {
			ts.Errorf("zen at %.2f: expected (%.2f, %.2f, 0), got %+v", test.phase, test.x, test.y, point)
		}
	}
	// The spline stays round between the points and moves at an even speed.
	for step := range 64 {
		point := registry.Position(t.SpaceZen, float64(step)/64)
		if radius := math.Hypot(point.X, point.Y); math.Abs(radius-0.6) > 0.01 {
			ts.Fatalf("zen at %d/64: radius %.4f, want 0.6", step, radius)
		}
		if angle := math.Atan2(point.X, point.Y); math.Abs(math.Remainder(angle-2*math.Pi*float64(step)/64, 2*math.Pi)) > 0.01 {
			ts.Fatalf("zen at %d/64: angle %.4f is not evenly spaced", step, angle)
		}
	}
	// spiral rises from below to above and back while circling twice.
	if bottom, top := registry.Position(t.SpaceSpiral, 0), registry.Position(t.SpaceSpiral, 0.5); bottom.Z > -0.69 || top.Z < 0.69 {
		ts.Fatalf("spiral should run from z -0.7 to 0.7, got %g and %g", bottom.Z, top.Z)
	}
}

func TestBuiltinPathsStayInRange(ts *testing.T) {
	for _, definition := range t.BuiltinSpaceDefinitions() {
		if len(definition.Points) < t.MinSpacePoints {
			ts.Errorf("%s: too few points", definition.Name)
		}
		for _, point := range definition.Points {
			if !validCoordinate(point.X) || !validCoordinate(point.Y) || !validCoordinate(point.Z) {
				ts.Errorf("%s: invalid point %+v", definition.Name, point)
			}
		}
	}
}

func TestSpeedToHz(ts *testing.T) {
	if got := SpeedToHz(0); math.Abs(got-1.0/3600) > 1e-12 {
		ts.Errorf("speed 0: expected 1/3600 Hz, got %g", got)
	}
	if got := 1 / SpeedToHz(50); math.Abs(got-42.43) > 0.01 {
		ts.Errorf("speed 50: expected a cycle every 42.43 s, got %g s", got)
	}
	if got := SpeedToHz(100); math.Abs(got-2) > 1e-12 {
		ts.Errorf("speed 100: expected 2 Hz, got %g", got)
	}
	if SpeedToHz(50) <= SpeedToHz(10) {
		ts.Error("expected speed to increase monotonically")
	}
}

func TestHRIRResampleKeepsDuration(ts *testing.T) {
	for _, rate := range []int{22050, 44100, 48000, 96000} {
		set, err := loadHRIR(rate)
		if err != nil {
			ts.Fatalf("loadHRIR(%d): %v", rate, err)
		}
		want := int(math.Ceil(hrirCoreTaps * float64(rate) / hrirSourceRate))
		if set.taps != want {
			ts.Errorf("rate %d: expected %d taps, got %d", rate, want, set.taps)
		}
	}
}

func TestHRIRInterpolationBetweenNeighbours(ts *testing.T) {
	set, err := loadHRIR(44100)
	if err != nil {
		ts.Fatalf("loadHRIR: %v", err)
	}
	dst := [hrirEars][]float64{make([]float64, set.taps), make([]float64, set.taps)}
	var delays, levels [hrirEars]float64
	horizontal, above := set.first[4], set.first[5]
	tests := []struct {
		name               string
		azimuth, elevation float64
		first, second      int
	}{
		{"between azimuths", 2.5, 0, horizontal, horizontal + 1},
		{"between rings", 0, 5, horizontal, above},
	}
	for _, test := range tests {
		set.interpolate(test.azimuth, test.elevation, 1, &dst, &delays, &levels)
		for tap := range set.taps {
			want := distanceGain(1) * (set.cores[test.first][0][tap] + set.cores[test.second][0][tap]) / 2
			if math.Abs(dst[0][tap]-want) > 1e-12 {
				ts.Fatalf("%s tap %d: expected midpoint %g, got %g", test.name, tap, want, dst[0][tap])
			}
		}
		if want := (set.delays[test.first][0] + set.delays[test.second][0]) / 2; math.Abs(delays[0]-want) > 1e-12 {
			ts.Fatalf("%s: expected midpoint delay %g, got %g", test.name, want, delays[0])
		}
	}

	// Overhead there is one measurement, whatever the azimuth.
	set.interpolate(123, 90, 1, &dst, &delays, &levels)
	top := len(set.cores) - 1
	if math.Abs(dst[0][1]-distanceGain(1)*set.cores[top][0][1]) > 1e-12 {
		ts.Fatal("expected the overhead measurement at elevation 90")
	}

	set.interpolate(90, 0, 0, &dst, &delays, &levels)
	if delays[0] != 0 || delays[1] != 0 || dst[0][0] != 1 {
		ts.Fatalf("expected an undelayed unit impulse at the centre, got delays %v and first tap %g", delays, dst[0][0])
	}
}

func TestHRIRCoresHaveNoLeadingDelay(ts *testing.T) {
	set, err := loadHRIR(44100)
	if err != nil {
		ts.Fatalf("loadHRIR: %v", err)
	}
	for position := range set.cores {
		for ear := range hrirEars {
			if set.cores[position][ear][0] == 0 {
				ts.Fatalf("position %d ear %d: core still starts with a delay", position, ear)
			}
		}
	}
	// At 90 degrees the right ear hears the source about 0.7 ms earlier.
	right := set.first[4] + 18
	if itd := set.delays[right][0] - set.delays[right][1]; itd < 25 || itd > 35 {
		ts.Fatalf("unexpected interaural delay at 90 degrees: %g samples", itd)
	}
}

// renderImpulse feeds an impulse at a fixed position and returns both ears.
func renderImpulse(ts *testing.T, x float64) ([]float64, []float64) {
	ts.Helper()
	registry := mustCompile(ts, 44100, t.SpaceDefinition{Name: "fixed", Points: []t.SpacePoint{{X: x}, {X: x}}})
	processor := NewProcessor(44100, registry)
	morph := Morph{Start: t.Space{Name: "fixed"}, End: t.Space{Name: "fixed"}}

	left := make([]float64, 256)
	right := make([]float64, 256)
	for n := range left {
		input := 0
		if n == 0 {
			input = 10000
		}
		l, r := processor.Apply(0, morph, input, input)
		left[n], right[n] = float64(l), float64(r)
	}
	return left, right
}

func energyAndOnset(samples []float64) (float64, int) {
	energy := 0.0
	peak := 0.0
	for _, sample := range samples {
		energy += sample * sample
		peak = math.Max(peak, math.Abs(sample))
	}
	for index, sample := range samples {
		if math.Abs(sample) >= peak*0.2 {
			return energy, index
		}
	}
	return energy, -1
}

func TestProcessorRightSideArrivesEarlierAndLouder(ts *testing.T) {
	left, right := renderImpulse(ts, 1)
	leftEnergy, leftOnset := energyAndOnset(left)
	rightEnergy, rightOnset := energyAndOnset(right)
	if rightEnergy <= 4*leftEnergy {
		ts.Errorf("expected right ear to be much louder, got left=%g right=%g", leftEnergy, rightEnergy)
	}
	if rightOnset >= leftOnset {
		ts.Errorf("expected right ear to arrive first, got left=%d right=%d", leftOnset, rightOnset)
	}
}

func TestProcessorCenterIsIdenticalInBothEars(ts *testing.T) {
	left, right := renderImpulse(ts, 0)
	for n := range left {
		if left[n] != right[n] {
			ts.Fatalf("sample %d: expected identical ears at centre, got %g and %g", n, left[n], right[n])
		}
	}
	if _, onset := energyAndOnset(left); onset < 0 {
		ts.Fatal("expected centred impulse to be audible")
	}
}

func TestProcessorInactiveIsPassthrough(ts *testing.T) {
	processor := NewProcessor(44100, mustCompile(ts, 44100))
	if l, r := processor.Apply(0, Morph{}, 123, -456); l != 123 || r != -456 {
		ts.Fatalf("expected passthrough, got %d %d", l, r)
	}
}

func TestProcessorRampToDryEndsUnchanged(ts *testing.T) {
	processor := NewProcessor(44100, mustCompile(ts, 44100))
	morph := Morph{Start: t.Space{Name: t.SpaceOrbit, Speed: 50}, Alpha: 1}
	for range 300 {
		processor.Apply(0, morph, 1000, -1000)
	}
	if l, r := processor.Apply(0, morph, 321, -654); l != 321 || r != -654 {
		ts.Fatalf("expected fully dry output at alpha 1, got %d %d", l, r)
	}
}

func TestProcessorResetClearsHistory(ts *testing.T) {
	processor := NewProcessor(44100, mustCompile(ts, 44100))
	morph := Morph{Start: t.Space{Name: t.SpaceOrbit, Speed: 50}, End: t.Space{Name: t.SpaceOrbit, Speed: 50}}
	for range 64 {
		processor.Apply(3, morph, 10000, 10000)
	}
	processor.Reset(3)
	if l, r := processor.Apply(3, morph, 0, 0); l != 0 || r != 0 {
		ts.Fatalf("expected silent output after reset, got %d %d", l, r)
	}
	if processor.states[3].phase == 0 {
		ts.Fatal("expected phase to advance after one sample")
	}
}

func TestProcessorMovesAlongPath(ts *testing.T) {
	sampleRate := 8000
	processor := NewProcessor(sampleRate, mustCompile(ts, sampleRate))
	morph := Morph{Start: t.Space{Name: t.SpaceZen, Speed: 100}, End: t.Space{Name: t.SpaceZen, Speed: 100}}

	// Speed 100 is 2 cycles per second: zen starts in front, passes the right
	// at 1/8 s and the left at 3/8 s.
	frame := 0
	balance := func(frames int) float64 {
		var left, right float64
		for range frames {
			input := int(10000 * math.Sin(2*math.Pi*1000*float64(frame)/float64(sampleRate)))
			frame++
			l, r := processor.Apply(0, morph, input, input)
			left += float64(l * l)
			right += float64(r * r)
		}
		return 10 * math.Log10(right/left)
	}
	balance(sampleRate / 16)
	right := balance(sampleRate / 8)
	balance(sampleRate / 16)
	left := balance(sampleRate / 8)
	if right <= 0 || left >= 0 {
		ts.Fatalf("expected right then left balance, got %.2f dB then %.2f dB", right, left)
	}
}

func TestDistanceGain(ts *testing.T) {
	if distanceGain(0) != 1 {
		ts.Fatalf("expected full level at the centre, got %g", distanceGain(0))
	}
	if got := 20 * math.Log10(distanceGain(1)); math.Abs(got+6.02) > 0.01 {
		ts.Fatalf("expected -6 dB at the path edge, got %.2f dB", got)
	}
}

func TestProcessorTunnelIsLouderAtCentreAndDarkerBehind(ts *testing.T) {
	front, _ := renderImpulse(ts, 0)
	frontEnergy, _ := energyAndOnset(front)

	registry := mustCompile(ts, 44100,
		t.SpaceDefinition{Name: "ahead", Points: []t.SpacePoint{{Y: 1}, {Y: 1}}},
		t.SpaceDefinition{Name: "behind", Points: []t.SpacePoint{{Y: -1}, {Y: -1}}},
	)
	impulse := func(name t.SpaceName) []float64 {
		processor := NewProcessor(44100, registry)
		morph := Morph{Start: t.Space{Name: name}, End: t.Space{Name: name}}
		out := make([]float64, 512)
		for n := range out {
			input := 0
			if n == 0 {
				input = 10000
			}
			l, _ := processor.Apply(0, morph, input, input)
			out[n] = float64(l)
		}
		return out
	}
	ahead := impulse("ahead")
	aheadEnergy, _ := energyAndOnset(ahead)
	if frontEnergy <= 2*aheadEnergy {
		ts.Errorf("expected the centre to be louder than the path edge, got centre=%g edge=%g", frontEnergy, aheadEnergy)
	}

	highBand := func(samples []float64) float64 {
		// First difference emphasizes high frequencies.
		total := 0.0
		for n := 1; n < len(samples); n++ {
			diff := samples[n] - samples[n-1]
			total += diff * diff
		}
		return total
	}
	if highBand(ahead) <= 2*highBand(impulse("behind")) {
		ts.Error("expected a source behind to sound clearly darker than in front")
	}
}

func TestHRIRKeepsResponseAtEveryRate(ts *testing.T) {
	reference, err := loadHRIR(44100)
	if err != nil {
		ts.Fatalf("loadHRIR: %v", err)
	}
	for _, rate := range []int{22050, 48000, 96000} {
		set, err := loadHRIR(rate)
		if err != nil {
			ts.Fatalf("loadHRIR(%d): %v", rate, err)
		}
		for _, azimuth := range []int{0, 18, 36, 54} {
			for ear := range hrirEars {
				for _, frequency := range []float64{100, 500, 2000, 6000, 10000} {
					want := responseDB(reference.cores[azimuth][ear], frequency, 44100)
					got := responseDB(set.cores[azimuth][ear], frequency, rate)
					if math.Abs(got-want) > 1 {
						ts.Fatalf("rate %d azimuth %d ear %d at %.0f Hz: %.2f dB, want %.2f dB", rate, azimuth*5, ear, frequency, got, want)
					}
				}
			}
		}
	}
}

func responseDB(kernel []float64, frequency float64, rate int) float64 {
	var re, im float64
	for n, value := range kernel {
		angle := -2 * math.Pi * frequency * float64(n) / float64(rate)
		re += value * math.Cos(angle)
		im += value * math.Sin(angle)
	}
	return 10 * math.Log10(re*re+im*im)
}

func TestProcessorRampMovesThroughCentreWithoutMixing(ts *testing.T) {
	registry := mustCompile(ts, 44100,
		t.SpaceDefinition{Name: "edge", Points: []t.SpacePoint{{X: 1}, {X: 1}}},
		t.SpaceDefinition{Name: "half", Points: []t.SpacePoint{{X: 0.5}, {X: 0.5}}},
	)
	impulse := func(morph Morph) [2][]int {
		processor := NewProcessor(44100, registry)
		var out [2][]int
		for n := range 400 {
			input := 0
			if n == 0 {
				input = 10000
			}
			l, r := processor.Apply(0, morph, input, input)
			out[0] = append(out[0], l)
			out[1] = append(out[1], r)
		}
		return out
	}

	// Half way through a "none -> edge" ramp the source sits half way from the
	// centre, exactly like a fully spatial source at x = 0.5.
	ramp := impulse(Morph{End: t.Space{Name: "edge"}, Alpha: 0.5})
	half := impulse(Morph{Start: t.Space{Name: "half"}, End: t.Space{Name: "half"}})
	for ear := range hrirEars {
		for n := range ramp[ear] {
			if ramp[ear][n] != half[ear][n] {
				ts.Fatalf("ear %d sample %d: ramp %d, expected %d", ear, n, ramp[ear][n], half[ear][n])
			}
		}
	}
}

func TestProcessorRampRestoresStereoInput(ts *testing.T) {
	processor := NewProcessor(44100, mustCompile(ts, 44100))
	morph := Morph{End: t.Space{Name: t.SpaceOrbit, Speed: 20}}
	for range 300 {
		processor.Apply(0, morph, 1000, -3000)
	}
	if l, r := processor.Apply(0, morph, 1234, -567); l != 1234 || r != -567 {
		ts.Fatalf("expected the untouched stereo input before the ramp starts, got %d %d", l, r)
	}
}

func TestSincDelayIsExactOnWholeSamplesAndFlatInTreble(t *testing.T) {
	weights := sincWeights(0)
	for tap, weight := range weights {
		want := 0.0
		if tap == sincReach {
			want = 1
		}
		if math.Abs(weight-want) > 1e-12 {
			t.Fatalf("fraction 0 tap %d = %v, want %v", tap, weight, want)
		}
	}

	for _, frequency := range []float64{8000, 12000, 16000} {
		omega := 2 * math.Pi * frequency / 44100
		low, high := math.Inf(1), math.Inf(-1)
		for step := range 64 {
			weights := sincWeights(float64(step) / 64)
			var sum float64
			var response complex128
			for tap, weight := range weights {
				sum += weight
				response += complex(weight, 0) * cmplx.Exp(complex(0, -omega*float64(tap-sincReach)))
			}
			if math.Abs(sum-1) > 1e-9 {
				t.Fatalf("weights at %d/64 sum to %v, want 1", step, sum)
			}
			gain := 20 * math.Log10(cmplx.Abs(response))
			low, high = math.Min(low, gain), math.Max(high, gain)
		}
		if swing := high - low; swing > 0.5 {
			t.Fatalf("%v Hz response swings %.2f dB across fractions, want <= 0.5 dB", frequency, swing)
		}
	}
}

func TestProcessorKeepsBinauralCarriersOnTheirEars(ts *testing.T) {
	sampleRate := 44100
	positions := map[string]t.SpacePoint{"front": {Y: 1}, "right": {X: 1}, "left": {X: -1}, "back": {Y: -1}}
	var definitions []t.SpaceDefinition
	for name, point := range positions {
		definitions = append(definitions, t.SpaceDefinition{Name: t.SpaceName(name), Points: []t.SpacePoint{point, point}})
	}
	registry := mustCompile(ts, sampleRate, definitions...)

	level := func(samples []float64, frequency float64) float64 {
		var c, s float64
		for i, v := range samples {
			phase := 2 * math.Pi * frequency * float64(i) / float64(sampleRate)
			c += v * math.Cos(phase)
			s += v * math.Sin(phase)
		}
		return 20 * math.Log10(math.Hypot(c, s))
	}

	for _, carrier := range []float64{200, 400, 800} {
		for name := range positions {
			processor := NewProcessor(sampleRate, registry)
			morph := Morph{Start: t.Space{Name: t.SpaceName(name)}, End: t.Space{Name: t.SpaceName(name)}}
			leftCarrier, rightCarrier := carrier, carrier+10
			var left, right []float64
			for i := range 2 * sampleRate {
				l := 200000 * math.Sin(2*math.Pi*leftCarrier*float64(i)/float64(sampleRate))
				r := 200000 * math.Sin(2*math.Pi*rightCarrier*float64(i)/float64(sampleRate))
				outLeft, outRight := processor.Apply(0, morph, int(math.Round(l)), int(math.Round(r)))
				if i >= sampleRate {
					left = append(left, float64(outLeft))
					right = append(right, float64(outRight))
				}
			}
			leftSeparation := level(left, leftCarrier) - level(left, rightCarrier)
			rightSeparation := level(right, rightCarrier) - level(right, leftCarrier)
			if leftSeparation < 8 || rightSeparation < 8 {
				ts.Errorf("%v Hz at %s: own carrier only %.1f dB (left) and %.1f dB (right) above the other, want >= 8 dB",
					carrier, name, leftSeparation, rightSeparation)
			}
		}
	}
}

// fixedImpulse renders an impulse at a fixed point and returns both ears.
func fixedImpulse(tb testing.TB, point t.SpacePoint, frames int) ([]float64, []float64) {
	tb.Helper()
	registry := mustCompile(tb, 44100, t.SpaceDefinition{Name: "fixed", Points: []t.SpacePoint{point, point}})
	processor := NewProcessor(44100, registry)
	morph := Morph{Start: t.Space{Name: "fixed"}, End: t.Space{Name: "fixed"}}
	left, right := make([]float64, frames), make([]float64, frames)
	for n := range frames {
		input := 0
		if n == 0 {
			input = 100000
		}
		l, r := processor.Apply(0, morph, input, input)
		left[n], right[n] = float64(l), float64(r)
	}
	return left, right
}

func TestProcessorPlacesSourceOverhead(ts *testing.T) {
	left, right := fixedImpulse(ts, t.SpacePoint{Z: 1}, 256)
	leftEnergy, leftOnset := energyAndOnset(left)
	rightEnergy, rightOnset := energyAndOnset(right)
	if diff := 10 * math.Log10(leftEnergy/rightEnergy); math.Abs(diff) > 1 || leftOnset != rightOnset {
		ts.Fatalf("overhead should reach both ears alike, got %.2f dB and onsets %d/%d", diff, leftOnset, rightOnset)
	}
	front, _ := fixedImpulse(ts, t.SpacePoint{Y: 1}, 256)
	var difference float64
	for n := range left {
		difference += (left[n] - front[n]) * (left[n] - front[n])
	}
	if difference < 0.01*leftEnergy {
		ts.Fatal("overhead should sound different from in front")
	}
}

func TestRoomReflectionsGrowWithDistance(ts *testing.T) {
	reflected := func(radius float64) float64 {
		left, _ := fixedImpulse(ts, t.SpacePoint{Y: radius}, 2048)
		direct, late := 0.0, 0.0
		for n, value := range left {
			if n < 280 { // before the first reflection at about 7 ms
				direct += value * value
			} else {
				late += value * value
			}
		}
		return late / direct
	}
	if centre := reflected(0); centre != 0 {
		ts.Fatalf("expected no reflections at the centre, got ratio %g", centre)
	}
	half, edge := reflected(0.5), reflected(1)
	if half <= 0 || edge <= 2*half {
		ts.Fatalf("expected reflections to grow with distance, got %g at half and %g at the edge", half, edge)
	}
}

func TestResponsesNeverBoostAboveInput(ts *testing.T) {
	set, err := loadHRIR(44100)
	if err != nil {
		ts.Fatalf("loadHRIR: %v", err)
	}
	dst := [hrirEars][]float64{make([]float64, set.taps), make([]float64, set.taps)}
	var delays, levels [hrirEars]float64
	for _, radius := range []float64{0.25, 0.5, 1} {
		for elevation := -40.0; elevation <= 90; elevation += 15 {
			for azimuth := 0.0; azimuth < 360; azimuth += 20 {
				set.interpolate(azimuth, elevation, radius, &dst, &delays, &levels)
				for ear := range hrirEars {
					spectrum := make([]complex128, 1024)
					for tap, value := range dst[ear] {
						spectrum[tap] = complex(value, 0)
					}
					fft(spectrum, false)
					for _, value := range spectrum[:512] {
						if cmplx.Abs(value) > 1.0001 {
							ts.Fatalf("azimuth %g elevation %g radius %g ear %d boosts to %.3f", azimuth, elevation, radius, ear, cmplx.Abs(value))
						}
					}
				}
			}
		}
	}
}
