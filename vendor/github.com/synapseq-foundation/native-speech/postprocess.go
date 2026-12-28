// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: Apache-2.0

package nativespeech

import (
	"context"
	"fmt"
	"math"
	"math/cmplx"
	"time"
)

const (
	maxEffectPercent       = 100.0
	minPitchShiftSemitones = -6.0
	maxPitchShiftSemitones = 6.0
	maxFadeDuration        = 5 * time.Second
	normalizedPeak         = 0.8912509381337456 // -1 dBFS

	pitchFFTSize = 2048
	pitchHop     = pitchFFTSize / 4
)

// PostProcessing applies optional effects to synthesized PCM. Its zero value
// leaves the audio unchanged.
type PostProcessing struct {
	// Warmth boosts low frequencies from 0 to 100 percent.
	Warmth float64
	// Softness reduces high frequencies from 0 to 100 percent.
	Softness float64
	// DeEsser reduces sibilance from 0 to 100 percent.
	DeEsser float64
	// PitchShiftSemitones changes pitch while preserving duration. The range is
	// [-6, 6] semitones. This is applied after the speech engine's Pitch control.
	PitchShiftSemitones float64
	// Compression applies dynamic range compression from 0 to 100 percent.
	Compression float64
	// Fade applies equal fade-in and fade-out to the speech, from 0 to 5 seconds.
	Fade time.Duration
	// Normalize scales the final peak to about -1 dBFS. This can change the
	// overall level set by Request.Volume.
	Normalize bool
}

func (settings PostProcessing) validate() error {
	for _, value := range [...]struct {
		name  string
		value float64
	}{
		{"warmth", settings.Warmth},
		{"softness", settings.Softness},
		{"de-esser", settings.DeEsser},
		{"compression", settings.Compression},
	} {
		if math.IsNaN(value.value) || math.IsInf(value.value, 0) || value.value < 0 || value.value > maxEffectPercent {
			return fmt.Errorf("%w: %s %g outside [0, %g]", ErrInvalidRequest, value.name, value.value, maxEffectPercent)
		}
	}
	if math.IsNaN(settings.PitchShiftSemitones) || math.IsInf(settings.PitchShiftSemitones, 0) || settings.PitchShiftSemitones < minPitchShiftSemitones || settings.PitchShiftSemitones > maxPitchShiftSemitones {
		return fmt.Errorf("%w: pitch shift %g outside [%g, %g] semitones", ErrInvalidRequest, settings.PitchShiftSemitones, minPitchShiftSemitones, maxPitchShiftSemitones)
	}
	if settings.Fade < 0 || settings.Fade > maxFadeDuration {
		return fmt.Errorf("%w: fade %s outside [0, %s]", ErrInvalidRequest, settings.Fade, maxFadeDuration)
	}
	return nil
}

func (settings PostProcessing) isZero() bool {
	return settings.Warmth == 0 && settings.Softness == 0 && settings.DeEsser == 0 &&
		settings.PitchShiftSemitones == 0 && settings.Compression == 0 && settings.Fade == 0 && !settings.Normalize
}

// processPostProcessing edits pcm in place. Fade is applied to the synthesized
// speech; package-added leading and trailing silence is added afterward.
func processPostProcessing(ctx context.Context, pcm *PCM, settings PostProcessing) error {
	if settings.isZero() {
		return nil
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if pcm.Channels <= 0 || pcm.SampleRate <= 0 || len(pcm.Samples)%pcm.Channels != 0 {
		return fmt.Errorf("nativespeech: invalid PCM format for post-processing")
	}

	channels := pcm.Channels
	frames := len(pcm.Samples) / channels
	samples := make([]float64, len(pcm.Samples))
	for index, sample := range pcm.Samples {
		samples[index] = float64(sample) / 32768
	}

	if settings.PitchShiftSemitones != 0 {
		shifted, err := pitchShiftChannels(ctx, samples, frames, channels, settings.PitchShiftSemitones)
		if err != nil {
			return err
		}
		samples = shifted
	}
	if err := applyToneEffects(ctx, samples, frames, channels, pcm.SampleRate, settings); err != nil {
		return err
	}
	if settings.Fade > 0 {
		if err := applyFade(ctx, samples, frames, channels, pcm.SampleRate, settings.Fade); err != nil {
			return err
		}
	}
	if settings.Normalize {
		if err := normalizePeak(ctx, samples); err != nil {
			return err
		}
	}

	for index, sample := range samples {
		if index&4095 == 0 {
			if err := ctx.Err(); err != nil {
				return err
			}
		}
		pcm.Samples[index] = quantizePCM(sample)
	}
	return ctx.Err()
}

func pitchShiftChannels(ctx context.Context, interleaved []float64, frames, channels int, semitones float64) ([]float64, error) {
	shifted := make([]float64, len(interleaved))
	channelSamples := make([]float64, frames)
	for channel := 0; channel < channels; channel++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		for frame := 0; frame < frames; frame++ {
			if frame&4095 == 0 {
				if err := ctx.Err(); err != nil {
					return nil, err
				}
			}
			channelSamples[frame] = interleaved[frame*channels+channel]
		}
		processed, err := pitchShift(ctx, channelSamples, semitones)
		if err != nil {
			return nil, err
		}
		for frame, sample := range processed {
			shifted[frame*channels+channel] = sample
		}
	}
	return shifted, nil
}

// pitchShift uses a phase vocoder followed by duration-preserving resampling.
func pitchShift(ctx context.Context, input []float64, semitones float64) ([]float64, error) {
	if len(input) < 2 {
		return append([]float64(nil), input...), nil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	ratio := math.Pow(2, semitones/12)
	pad := pitchFFTSize / 2
	padded := make([]float64, len(input)+2*pad)
	copy(padded[pad:], input)
	frames := 1 + len(input)/pitchHop
	outputLength := int(math.Ceil(float64(len(input))*ratio)) + 2*pad + pitchFFTSize
	output := make([]float64, outputLength)
	weights := make([]float64, outputLength)
	window := make([]float64, pitchFFTSize)
	for index := range window {
		window[index] = 0.5 - 0.5*math.Cos(2*math.Pi*float64(index)/float64(pitchFFTSize-1))
	}

	spectrum := make([]complex128, pitchFFTSize)
	previousPhase := make([]float64, pitchFFTSize/2+1)
	synthesisPhase := make([]float64, pitchFFTSize/2+1)
	for frame := 0; frame < frames; frame++ {
		if frame&3 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		analysisStart := frame * pitchHop
		synthesisStart := int(math.Round(float64(frame*pitchHop) * ratio))
		for index := range spectrum {
			position := analysisStart + index
			value := 0.0
			if position < len(padded) {
				value = padded[position]
			}
			spectrum[index] = complex(value*window[index], 0)
		}
		fft(spectrum, false)

		for bin := 0; bin <= pitchFFTSize/2; bin++ {
			value := spectrum[bin]
			magnitude := cmplx.Abs(value)
			phase := cmplx.Phase(value)
			if frame == 0 {
				previousPhase[bin] = phase
				synthesisPhase[bin] = phase
				spectrum[bin] = value
				if bin > 0 && bin < pitchFFTSize/2 {
					spectrum[pitchFFTSize-bin] = cmplx.Conj(value)
				}
				continue
			}
			delta := phase - previousPhase[bin]
			previousPhase[bin] = phase
			expected := 2 * math.Pi * float64(bin*pitchHop) / float64(pitchFFTSize)
			delta = math.Remainder(delta-expected, 2*math.Pi) + expected
			synthesisPhase[bin] += delta * ratio
			spectrum[bin] = cmplx.Rect(magnitude, synthesisPhase[bin])
			if bin > 0 && bin < pitchFFTSize/2 {
				spectrum[pitchFFTSize-bin] = cmplx.Conj(spectrum[bin])
			}
		}
		fft(spectrum, true)

		for index, value := range spectrum {
			position := synthesisStart + index
			if position >= len(output) {
				break
			}
			weight := window[index]
			output[position] += real(value) * weight
			weights[position] += weight * weight
		}
	}

	for index, weight := range weights {
		if weight > 1e-12 {
			output[index] /= weight
		}
		if index&4095 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
	}
	start := int(math.Round(float64(pad) * ratio))
	length := int(math.Round(float64(len(input)) * ratio))
	if start+length > len(output) {
		length = len(output) - start
	}
	if length <= 0 {
		return nil, fmt.Errorf("nativespeech: pitch shift produced no audio")
	}
	return resampleLength(ctx, output[start:start+length], len(input))
}

func resampleLength(ctx context.Context, input []float64, length int) ([]float64, error) {
	output := make([]float64, length)
	if length == 0 || len(input) == 0 {
		return output, nil
	}
	if len(input) == 1 || length == 1 {
		for index := range output {
			if index&4095 == 0 {
				if err := ctx.Err(); err != nil {
					return nil, err
				}
			}
			output[index] = input[0]
		}
		return output, ctx.Err()
	}
	step := float64(len(input)-1) / float64(length-1)
	for index := range output {
		if index&4095 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		position := float64(index) * step
		left := int(position)
		right := min(left+1, len(input)-1)
		fraction := position - float64(left)
		output[index] = input[left]*(1-fraction) + input[right]*fraction
	}
	return output, ctx.Err()
}

func fft(values []complex128, inverse bool) {
	n := len(values)
	for index, reversed := 1, 0; index < n; index++ {
		bit := n >> 1
		for reversed&bit != 0 {
			reversed ^= bit
			bit >>= 1
		}
		reversed ^= bit
		if index < reversed {
			values[index], values[reversed] = values[reversed], values[index]
		}
	}
	for size := 2; size <= n; size <<= 1 {
		sign := -1.0
		if inverse {
			sign = 1
		}
		angle := sign * 2 * math.Pi / float64(size)
		step := complex(math.Cos(angle), math.Sin(angle))
		half := size / 2
		for start := 0; start < n; start += size {
			factor := complex(1, 0)
			for offset := 0; offset < half; offset++ {
				even := values[start+offset]
				odd := values[start+offset+half] * factor
				values[start+offset] = even + odd
				values[start+offset+half] = even - odd
				factor *= step
			}
		}
	}
	if inverse {
		factor := complex(1/float64(n), 0)
		for index := range values {
			values[index] *= factor
		}
	}
}

type biquad struct {
	b0, b1, b2 float64
	a1, a2     float64
	x1, x2     float64
	y1, y2     float64
}

func (filter *biquad) process(input float64) float64 {
	output := filter.b0*input + filter.b1*filter.x1 + filter.b2*filter.x2 - filter.a1*filter.y1 - filter.a2*filter.y2
	filter.x2, filter.x1 = filter.x1, input
	filter.y2, filter.y1 = filter.y1, output
	return output
}

func applyToneEffects(ctx context.Context, samples []float64, frames, channels, sampleRate int, settings PostProcessing) error {
	if settings.Warmth == 0 && settings.Softness == 0 && settings.DeEsser == 0 && settings.Compression == 0 {
		return ctx.Err()
	}
	warmth := make([]biquad, channels)
	softness := make([]biquad, channels)
	sibilance := make([]biquad, channels)
	if settings.Warmth > 0 {
		for channel := range warmth {
			warmth[channel] = shelfFilter(180, 6*settings.Warmth/100, sampleRate, false)
		}
	}
	if settings.Softness > 0 {
		for channel := range softness {
			softness[channel] = shelfFilter(6000, -6*settings.Softness/100, sampleRate, true)
		}
	}
	if settings.DeEsser > 0 {
		for channel := range sibilance {
			sibilance[channel] = bandPassFilter(6500, 1.2, sampleRate)
		}
	}

	deEsserEnvelope := make([]float64, channels)
	compressorEnvelope := make([]float64, channels)
	attack := 1 - math.Exp(-1/(0.005*float64(sampleRate)))
	release := 1 - math.Exp(-1/(0.08*float64(sampleRate)))
	const threshold = 0.28
	compressionRatio := 1 + 3*settings.Compression/100
	deEsserReduction := 0.75 * settings.DeEsser / 100

	for frame := 0; frame < frames; frame++ {
		if frame&4095 == 0 {
			if err := ctx.Err(); err != nil {
				return err
			}
		}
		for channel := 0; channel < channels; channel++ {
			index := frame*channels + channel
			value := samples[index]
			if settings.Warmth > 0 {
				value = warmth[channel].process(value)
			}
			if settings.Softness > 0 {
				value = softness[channel].process(value)
			}
			if settings.DeEsser > 0 {
				high := sibilance[channel].process(value)
				magnitude := math.Abs(high)
				coefficient := release
				if magnitude > deEsserEnvelope[channel] {
					coefficient = attack
				}
				deEsserEnvelope[channel] += coefficient * (magnitude - deEsserEnvelope[channel])
				if deEsserEnvelope[channel] > 0.025 {
					strength := min(1, (deEsserEnvelope[channel]-0.025)/0.12)
					value -= high * deEsserReduction * strength
				}
			}
			if settings.Compression > 0 {
				magnitude := math.Abs(value)
				coefficient := release
				if magnitude > compressorEnvelope[channel] {
					coefficient = attack
				}
				compressorEnvelope[channel] += coefficient * (magnitude - compressorEnvelope[channel])
				if compressorEnvelope[channel] > threshold {
					compressed := threshold + (compressorEnvelope[channel]-threshold)/compressionRatio
					value *= compressed / compressorEnvelope[channel]
				}
			}
			samples[index] = value
		}
	}
	return ctx.Err()
}

func shelfFilter(frequency, gainDB float64, sampleRate int, high bool) biquad {
	frequency = min(frequency, float64(sampleRate)*0.49)
	w0 := 2 * math.Pi * frequency / float64(sampleRate)
	cosine, sine := math.Cos(w0), math.Sin(w0)
	a := math.Pow(10, gainDB/40)
	alpha := sine / 2 * math.Sqrt(2)
	beta := 2 * math.Sqrt(a) * alpha
	var b0, b1, b2, a0, a1, a2 float64
	if high {
		b0 = a * ((a + 1) + (a-1)*cosine + beta)
		b1 = -2 * a * ((a - 1) + (a+1)*cosine)
		b2 = a * ((a + 1) + (a-1)*cosine - beta)
		a0 = (a + 1) - (a-1)*cosine + beta
		a1 = 2 * ((a - 1) - (a+1)*cosine)
		a2 = (a + 1) - (a-1)*cosine - beta
	} else {
		b0 = a * ((a + 1) - (a-1)*cosine + beta)
		b1 = 2 * a * ((a - 1) - (a+1)*cosine)
		b2 = a * ((a + 1) - (a-1)*cosine - beta)
		a0 = (a + 1) + (a-1)*cosine + beta
		a1 = -2 * ((a - 1) + (a+1)*cosine)
		a2 = (a + 1) + (a-1)*cosine - beta
	}
	return biquad{b0: b0 / a0, b1: b1 / a0, b2: b2 / a0, a1: a1 / a0, a2: a2 / a0}
}

func bandPassFilter(frequency, quality float64, sampleRate int) biquad {
	frequency = min(frequency, float64(sampleRate)*0.49)
	w0 := 2 * math.Pi * frequency / float64(sampleRate)
	alpha := math.Sin(w0) / (2 * quality)
	a0 := 1 + alpha
	return biquad{
		b0: alpha / a0,
		b2: -alpha / a0,
		a1: -2 * math.Cos(w0) / a0,
		a2: (1 - alpha) / a0,
	}
}

func applyFade(ctx context.Context, samples []float64, frames, channels, sampleRate int, fade time.Duration) error {
	fadeFrames := int(fade * time.Duration(sampleRate) / time.Second)
	fadeFrames = min(fadeFrames, frames/2)
	if fadeFrames <= 0 {
		return nil
	}
	for frame := 0; frame < frames; frame++ {
		if frame&4095 == 0 {
			if err := ctx.Err(); err != nil {
				return err
			}
		}
		gain := 1.0
		if frame < fadeFrames {
			gain = float64(frame) / float64(fadeFrames)
		}
		remaining := frames - 1 - frame
		if remaining < fadeFrames {
			gain = min(gain, float64(remaining)/float64(fadeFrames))
		}
		for channel := 0; channel < channels; channel++ {
			samples[frame*channels+channel] *= gain
		}
	}
	return ctx.Err()
}

func normalizePeak(ctx context.Context, samples []float64) error {
	peak := 0.0
	for index, sample := range samples {
		if index&4095 == 0 {
			if err := ctx.Err(); err != nil {
				return err
			}
		}
		peak = max(peak, math.Abs(sample))
	}
	if peak == 0 {
		return nil
	}
	gain := normalizedPeak / peak
	for index := range samples {
		if index&4095 == 0 {
			if err := ctx.Err(); err != nil {
				return err
			}
		}
		samples[index] *= gain
	}
	return ctx.Err()
}

func quantizePCM(sample float64) int16 {
	scaled := math.Round(sample * 32768)
	if scaled > 32767 {
		return 32767
	}
	if scaled < -32768 {
		return -32768
	}
	return int16(scaled)
}
