// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

//go:build ignore

// generate builds kemar_elev0.f32 from the MIT KEMAR diffuse-field equalized
// HRIRs. See docs/HRIR.md for the source data, the processing steps, and how
// to regenerate the file.
package main

import (
	"encoding/binary"
	"flag"
	"fmt"
	"math"
	"math/cmplx"
	"os"
	"path/filepath"
)

const (
	sampleRate   = 44100
	sourceTaps   = 128
	outputTaps   = 256
	fadeTaps     = 48
	fftSize      = 1024
	azimuthCount = 72
	azimuthStep  = 5
	lowCrossHz   = 150.0
	highCrossHz  = 400.0
	levelLowHz   = 400.0
	levelHighHz  = 8000.0

	// Front/back emphasis strengthens the weak spectral cue that separates
	// sources in front of the listener from sources behind.
	frontPresenceDB = 3.0    // bell boost at frontPresenceHz, straight ahead
	frontPresenceHz = 3500.0 // centre of the presence boost
	frontOctaves    = 1.0    // presence bell width (Gaussian sigma, octaves)
	backShelfDB     = -6.0   // high-shelf cut, straight behind
	backShelfLowHz  = 2000.0 // shelf starts
	backShelfHighHz = 5000.0 // shelf reaches full depth
)

func main() {
	src := flag.String("src", "", "directory containing diffuse elev0 H0eNNNa.dat files")
	out := flag.String("out", "internal/audio/space/hrir/kemar_elev0.f32", "output file")
	flag.Parse()
	if *src == "" {
		fmt.Fprintln(os.Stderr, "missing -src")
		os.Exit(2)
	}

	kernels, err := loadAzimuths(*src)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	spectra := make([][2][]complex128, azimuthCount)
	for azimuth := range kernels {
		for ear := range 2 {
			spectra[azimuth][ear] = dft(pad(kernels[azimuth][ear], fftSize), false)
		}
	}
	gain := 1 / math.Sqrt(meanBandPower(spectra))

	output := make([]byte, 0, azimuthCount*2*outputTaps*4)
	for azimuth := range kernels {
		for ear := range 2 {
			kernel := processKernel(kernels[azimuth][ear], spectra[azimuth][ear], gain, float64(azimuth*azimuthStep))
			for _, value := range kernel {
				output = binary.LittleEndian.AppendUint32(output, math.Float32bits(float32(value)))
			}
		}
	}

	if err := os.WriteFile(*out, output, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("wrote %s (%d bytes, global gain %.4f)\n", *out, len(output), gain)
}

// loadAzimuths reads the 0..180 degree files and mirrors them for 185..355.
func loadAzimuths(dir string) ([][2][]float64, error) {
	kernels := make([][2][]float64, azimuthCount)
	for index := range azimuthCount {
		azimuth := index * azimuthStep
		mirrored := azimuth > 180
		if mirrored {
			azimuth = 360 - azimuth
		}
		data, err := os.ReadFile(filepath.Join(dir, fmt.Sprintf("H0e%03da.dat", azimuth)))
		if err != nil {
			return nil, err
		}
		if len(data) != sourceTaps*2*2 {
			return nil, fmt.Errorf("unexpected size for azimuth %d: %d bytes", azimuth, len(data))
		}
		left := make([]float64, sourceTaps)
		right := make([]float64, sourceTaps)
		for tap := range sourceTaps {
			left[tap] = float64(int16(binary.BigEndian.Uint16(data[tap*4:]))) / 32768
			right[tap] = float64(int16(binary.BigEndian.Uint16(data[tap*4+2:]))) / 32768
		}
		if mirrored {
			left, right = right, left
		}
		kernels[index] = [2][]float64{left, right}
	}
	return kernels, nil
}

// meanBandPower is the average ear power across azimuths in the level band.
func meanBandPower(spectra [][2][]complex128) float64 {
	total, count := 0.0, 0
	for _, pair := range spectra {
		for _, spectrum := range pair {
			for bin := 1; bin < fftSize/2; bin++ {
				frequency := binFrequency(bin)
				if frequency >= levelLowHz && frequency <= levelHighHz {
					magnitude := cmplx.Abs(spectrum[bin])
					total += magnitude * magnitude
					count++
				}
			}
		}
	}
	return total / float64(count)
}

// processKernel extends the low band to 0 dB, applies the front/back emphasis,
// rebuilds the response as minimum phase, and restores the ear's original
// onset delay (ITD).
func processKernel(kernel []float64, spectrum []complex128, gain, azimuth float64) []float64 {
	logMagnitude := make([]complex128, fftSize)
	for bin := range fftSize {
		frequency := binFrequency(min(bin, fftSize-bin))
		weight := crossoverWeight(frequency)
		magnitude := (1-weight)*1 + weight*gain*cmplx.Abs(spectrum[bin])
		magnitude *= math.Pow(10, frontBackEmphasisDB(azimuth, frequency)/20)
		logMagnitude[bin] = complex(math.Log(math.Max(magnitude, 1e-5)), 0)
	}

	cepstrum := dft(logMagnitude, true)
	folded := make([]complex128, fftSize)
	folded[0] = cepstrum[0]
	for n := 1; n < fftSize/2; n++ {
		folded[n] = 2 * cepstrum[n]
	}
	folded[fftSize/2] = cepstrum[fftSize/2]

	minimumSpectrum := dft(folded, false)
	for bin := range minimumSpectrum {
		minimumSpectrum[bin] = cmplx.Exp(minimumSpectrum[bin])
	}
	minimumPhase := dft(minimumSpectrum, true)

	delay := onset(kernel)
	output := make([]float64, outputTaps)
	for n := delay; n < outputTaps; n++ {
		output[n] = real(minimumPhase[n-delay])
	}
	for n := outputTaps - fadeTaps; n < outputTaps; n++ {
		position := float64(n-(outputTaps-fadeTaps)) / float64(fadeTaps)
		output[n] *= 0.5 * (1 + math.Cos(math.Pi*position))
	}
	return output
}

// frontBackEmphasisDB adds a presence boost in front and a high-shelf cut
// behind, scaled by cos(azimuth) so lateral positions are unchanged.
func frontBackEmphasisDB(azimuth, frequency float64) float64 {
	facing := math.Cos(azimuth * math.Pi / 180)
	if frequency <= 0 {
		return 0
	}
	if facing > 0 {
		octaves := math.Log2(frequency / frontPresenceHz)
		return facing * frontPresenceDB * math.Exp(-0.5*octaves*octaves/(frontOctaves*frontOctaves))
	}
	return -facing * -backShelfDB * -logRamp(frequency, backShelfLowHz, backShelfHighHz)
}

// logRamp is 0 below low, 1 above high, and a raised cosine on a logarithmic
// frequency axis in between.
func logRamp(frequency, low, high float64) float64 {
	switch {
	case frequency <= low:
		return 0
	case frequency >= high:
		return 1
	}
	position := math.Log(frequency/low) / math.Log(high/low)
	return 0.5 * (1 - math.Cos(math.Pi*position))
}

// crossoverWeight is 0 below lowCrossHz, 1 above highCrossHz, and a raised
// cosine on a logarithmic frequency axis in between.
func crossoverWeight(frequency float64) float64 {
	switch {
	case frequency <= lowCrossHz:
		return 0
	case frequency >= highCrossHz:
		return 1
	}
	position := math.Log(frequency/lowCrossHz) / math.Log(highCrossHz/lowCrossHz)
	return 0.5 * (1 - math.Cos(math.Pi*position))
}

// onset returns the first tap reaching 20% of the kernel peak.
func onset(kernel []float64) int {
	peak := 0.0
	for _, value := range kernel {
		peak = math.Max(peak, math.Abs(value))
	}
	for index, value := range kernel {
		if math.Abs(value) >= 0.2*peak {
			return index
		}
	}
	return 0
}

func binFrequency(bin int) float64 {
	return float64(bin) * sampleRate / fftSize
}

func pad(values []float64, size int) []complex128 {
	out := make([]complex128, size)
	for index, value := range values {
		out[index] = complex(value, 0)
	}
	return out
}

// dft is a direct transform; the generator runs once, so clarity wins over speed.
func dft(input []complex128, inverse bool) []complex128 {
	size := len(input)
	sign := -1.0
	if inverse {
		sign = 1
	}
	output := make([]complex128, size)
	for k := range size {
		var sum complex128
		for n, value := range input {
			angle := sign * 2 * math.Pi * float64(k*n%size) / float64(size)
			sum += value * complex(math.Cos(angle), math.Sin(angle))
		}
		if inverse {
			sum /= complex(float64(size), 0)
		}
		output[k] = sum
	}
	return output
}
