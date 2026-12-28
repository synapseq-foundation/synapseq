// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: Apache-2.0

package nativespeech

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// Gender is the gender a voice reports.
type Gender int

// Voice genders.
const (
	GenderUnknown Gender = iota
	GenderFemale
	GenderMale
)

// String returns "unknown", "female" or "male".
func (g Gender) String() string {
	switch g {
	case GenderFemale:
		return "female"
	case GenderMale:
		return "male"
	default:
		return "unknown"
	}
}

// Quality is the quality tier of a voice.
type Quality int

// Voice quality tiers. Windows SAPI voices always report QualityDefault.
const (
	QualityDefault Quality = iota
	QualityEnhanced
	QualityPremium
)

// String returns "default", "enhanced" or "premium".
func (q Quality) String() string {
	switch q {
	case QualityEnhanced:
		return "enhanced"
	case QualityPremium:
		return "premium"
	default:
		return "default"
	}
}

// Voice describes an installed system voice.
type Voice struct {
	// ID is the stable backend identifier of the voice.
	ID string
	// Name is the human readable voice name, e.g. "Samantha".
	Name string
	// Language is the BCP-47 language tag, e.g. "en-US".
	Language string
	// Gender is the gender the voice reports, if any.
	Gender Gender
	// Quality is the voice's quality tier.
	Quality Quality
}

// Request describes one synthesis job. Zero values select the defaults, so
// Request{Text: "Hello"} speaks with the system voice at its normal speed,
// pitch and volume.
type Request struct {
	// Text to speak. It must contain at least one non-space character.
	// It is always spoken literally; markup is not interpreted.
	Text string
	// Voice is matched against Voice.ID first and then Voice.Name
	// (case-insensitive). Empty selects the system default voice.
	Voice string
	// Speed is a multiplier of the voice's default speaking rate within
	// [MinSpeed, MaxSpeed]. Zero means 1.0.
	Speed float64
	// Pitch is a multiplier of the voice's default pitch within
	// [MinPitch, MaxPitch]. Zero means 1.0.
	Pitch float64
	// Volume is the speaking volume within (0, 1], where 1 is the voice's
	// full volume. Zero means 1.0.
	Volume float64
	// LeadingSilence is silence added before the speech. It must not be
	// negative.
	LeadingSilence time.Duration
	// TrailingSilence is silence added after the speech. It must not be
	// negative.
	TrailingSilence time.Duration
	// PostProcessing applies optional audio effects after synthesis. Its zero
	// value leaves the generated audio unchanged.
	PostProcessing PostProcessing
}

// PCM is signed 16-bit interleaved audio.
type PCM struct {
	// SampleRate is the number of frames per second.
	SampleRate int
	// Channels is the number of interleaved channels per frame.
	Channels int
	// Samples holds len(Samples)/Channels frames.
	Samples []int16
}

// Duration returns the length of the audio.
func (p *PCM) Duration() time.Duration {
	if p == nil || p.SampleRate <= 0 || p.Channels <= 0 {
		return 0
	}
	frames := len(p.Samples) / p.Channels
	return time.Duration(frames) * time.Second / time.Duration(p.SampleRate)
}

// Limits accepted by Request.Speed and Request.Pitch.
const (
	MinSpeed = 0.5
	MaxSpeed = 2.0
	MinPitch = 0.5
	MaxPitch = 2.0
)

// Supported reports whether a speech engine is available. On Linux it
// reports whether libespeak-ng can be loaded.
func Supported() bool {
	return supported()
}

// Main runs fn and, on platforms whose speech engine needs the process main
// thread (macOS), services synthesis on that thread until fn returns.
//
// Call it once from the program's main function and run the rest of the
// program inside fn:
//
//	func main() { nativespeech.Main(run) }
//
// On macOS, [Synthesize] returns [ErrMainNotRunning] outside Main. On other
// platforms Main simply calls fn.
func Main(fn func()) {
	runMain(fn)
}

// Voices returns the voices installed on the system.
func Voices() ([]Voice, error) {
	return voices()
}

// Synthesize renders req to PCM. It is safe for concurrent use.
//
// An invalid request returns an error matching [ErrInvalidRequest]. An
// unknown voice returns an error matching [ErrVoiceNotFound].
func Synthesize(ctx context.Context, req Request) (*PCM, error) {
	p, err := normalizeRequest(&req)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	pcm, err := synthesize(ctx, req, p)
	if err != nil {
		return nil, err
	}
	if pcm == nil || len(pcm.Samples) == 0 || pcm.SampleRate <= 0 || pcm.Channels <= 0 {
		return nil, ErrNoAudio
	}
	if err := processPostProcessing(ctx, pcm, req.PostProcessing); err != nil {
		return nil, err
	}
	pcm.Samples = padSilence(pcm, req.LeadingSilence, req.TrailingSilence)
	return pcm, nil
}

// params are the validated, defaulted voice controls passed to a backend.
type params struct {
	speed  float64
	pitch  float64
	volume float64
}

func normalizeRequest(req *Request) (params, error) {
	if strings.TrimSpace(req.Text) == "" {
		return params{}, fmt.Errorf("%w: text is empty", ErrInvalidRequest)
	}
	p := params{
		speed:  defaultOne(req.Speed),
		pitch:  defaultOne(req.Pitch),
		volume: defaultOne(req.Volume),
	}
	if p.speed < MinSpeed || p.speed > MaxSpeed {
		return params{}, fmt.Errorf("%w: speed %g outside [%g, %g]", ErrInvalidRequest, req.Speed, MinSpeed, MaxSpeed)
	}
	if p.pitch < MinPitch || p.pitch > MaxPitch {
		return params{}, fmt.Errorf("%w: pitch %g outside [%g, %g]", ErrInvalidRequest, req.Pitch, MinPitch, MaxPitch)
	}
	if p.volume <= 0 || p.volume > 1 {
		return params{}, fmt.Errorf("%w: volume %g outside (0, 1]", ErrInvalidRequest, req.Volume)
	}
	if req.LeadingSilence < 0 || req.TrailingSilence < 0 {
		return params{}, fmt.Errorf("%w: silence must not be negative", ErrInvalidRequest)
	}
	if err := req.PostProcessing.validate(); err != nil {
		return params{}, err
	}
	req.Voice = strings.TrimSpace(req.Voice)
	return p, nil
}

func defaultOne(v float64) float64 {
	if v == 0 {
		return 1
	}
	return v
}

// padSilence returns pcm.Samples with leading and trailing silence added.
func padSilence(pcm *PCM, leading, trailing time.Duration) []int16 {
	lead := silenceSamples(pcm, leading)
	trail := silenceSamples(pcm, trailing)
	if lead == 0 && trail == 0 {
		return pcm.Samples
	}
	out := make([]int16, lead+len(pcm.Samples)+trail)
	copy(out[lead:], pcm.Samples)
	return out
}

func silenceSamples(pcm *PCM, d time.Duration) int {
	frames := int(d * time.Duration(pcm.SampleRate) / time.Second)
	return frames * pcm.Channels
}

// findVoice matches name against the installed voices by ID, then by Name.
func findVoice(all []Voice, name string) (Voice, error) {
	for _, v := range all {
		if v.ID == name {
			return v, nil
		}
	}
	for _, v := range all {
		if strings.EqualFold(v.Name, name) {
			return v, nil
		}
	}
	return Voice{}, &VoiceNotFoundError{Name: name}
}
