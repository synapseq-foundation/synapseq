// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: Apache-2.0

package nativespeech

import (
	"errors"
	"fmt"
)

var (
	// ErrUnsupported is returned when no speech engine is available: on
	// platforms without a backend, or on Linux without libespeak-ng.
	ErrUnsupported = errors.New("nativespeech: text-to-speech is not supported on this platform")
	// ErrVoiceNotFound is matched by errors.Is when the requested voice is not installed.
	ErrVoiceNotFound = errors.New("nativespeech: voice not found")
	// ErrInvalidRequest is matched by errors.Is when a Request field is
	// invalid: blank text, or speed, pitch, volume or silence out of range.
	// The error message names the field.
	ErrInvalidRequest = errors.New("nativespeech: invalid request")
	// ErrMainNotRunning is returned on macOS when Synthesize is called outside Main.
	ErrMainNotRunning = errors.New("nativespeech: Main is not running; wrap the program's main function with nativespeech.Main")
	// ErrNoAudio is returned when the backend finished without producing audio.
	ErrNoAudio = errors.New("nativespeech: backend produced no audio")
)

// VoiceNotFoundError reports the voice name that could not be resolved.
type VoiceNotFoundError struct {
	Name string
}

func (e *VoiceNotFoundError) Error() string {
	return fmt.Sprintf("nativespeech: voice %q not found", e.Name)
}

// Is makes errors.Is(err, ErrVoiceNotFound) succeed.
func (e *VoiceNotFoundError) Is(target error) bool {
	return target == ErrVoiceNotFound
}
