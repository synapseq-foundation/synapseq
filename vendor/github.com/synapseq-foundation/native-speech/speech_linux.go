// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: Apache-2.0

//go:build linux

package nativespeech

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/ebitengine/purego"
)

// espeak-ng speak_lib.h constants.
const (
	espeakAudioOutputSynchronous = 2
	espeakInitializeDontExit     = 0x8000
	espeakCharsUTF8              = 1
	espeakPosCharacter           = 1
	espeakRateParam              = 1
	espeakVolumeParam            = 2
	espeakPitchParam             = 3
	espeakOK                     = 0
)

// espeakVoice mirrors espeak_VOICE.
type espeakVoice struct {
	name, languages, identifier uintptr
	gender, age, variant, xx1   uint8
	score                       int32
	spare                       uintptr
}

var (
	// espeak-ng keeps global state, so every call is serialized.
	engineMu   sync.Mutex
	loadOnce   sync.Once
	loadErr    error
	sampleRate int

	// collecting is the buffer of the synthesis in progress, guarded by engineMu.
	collecting []int16
	canceled   atomic.Bool

	espeakInitialize        func(output int32, buflength int32, path uintptr, options int32) int32
	espeakSetSynthCallback  func(callback uintptr)
	espeakSynth             func(text *byte, size uintptr, position uint32, positionType int32, endPosition uint32, flags uint32, uniqueIdentifier uintptr, userData uintptr) int32
	espeakSetParameter      func(parameter int32, value int32, relative int32) int32
	espeakSetVoiceByName    func(name *byte) int32
	espeakListVoices        func(spec uintptr) uintptr
	errEspeakNotInstalled   = fmt.Errorf("%w: libespeak-ng is not installed (install the espeak-ng package)", ErrUnsupported)
	espeakLibraryCandidates = []string{"libespeak-ng.so.1", "libespeak-ng.so"}
)

func load() error {
	loadOnce.Do(func() {
		var lib uintptr
		for _, name := range espeakLibraryCandidates {
			if handle, err := purego.Dlopen(name, purego.RTLD_NOW|purego.RTLD_GLOBAL); err == nil {
				lib = handle
				break
			}
		}
		if lib == 0 {
			loadErr = errEspeakNotInstalled
			return
		}
		purego.RegisterLibFunc(&espeakInitialize, lib, "espeak_Initialize")
		purego.RegisterLibFunc(&espeakSetSynthCallback, lib, "espeak_SetSynthCallback")
		purego.RegisterLibFunc(&espeakSynth, lib, "espeak_Synth")
		purego.RegisterLibFunc(&espeakSetParameter, lib, "espeak_SetParameter")
		purego.RegisterLibFunc(&espeakSetVoiceByName, lib, "espeak_SetVoiceByName")
		purego.RegisterLibFunc(&espeakListVoices, lib, "espeak_ListVoices")

		rate := espeakInitialize(espeakAudioOutputSynchronous, 0, 0, espeakInitializeDontExit)
		if rate <= 0 {
			loadErr = errors.New("nativespeech: espeak-ng failed to initialize (is espeak-ng-data installed?)")
			return
		}
		sampleRate = int(rate)
		espeakSetSynthCallback(purego.NewCallback(synthCallback))
	})
	return loadErr
}

func supported() bool { return load() == nil }

func runMain(fn func()) { fn() }

// synthCallback receives PCM from espeak_Synth; returning 1 aborts synthesis.
func synthCallback(wav uintptr, numSamples uintptr, _ uintptr) int {
	if canceled.Load() {
		return 1
	}
	if n := int(int32(numSamples)); wav != 0 && n > 0 {
		collecting = append(collecting, unsafe.Slice(*(**int16)(unsafe.Pointer(&wav)), n)...)
	}
	return 0
}

func voices() ([]Voice, error) {
	if err := load(); err != nil {
		return nil, err
	}
	engineMu.Lock()
	defer engineMu.Unlock()
	return listVoices(), nil
}

// listVoices reads espeak_ListVoices; engineMu must be held.
func listVoices() []Voice {
	list := espeakListVoices(0)
	if list == 0 {
		return nil
	}
	var all []Voice
	for i := uintptr(0); ; i++ {
		entry := *(*uintptr)(unsafe.Add(*(*unsafe.Pointer)(unsafe.Pointer(&list)), i*unsafe.Sizeof(uintptr(0))))
		if entry == 0 {
			break
		}
		v := *(*espeakVoice)(*(*unsafe.Pointer)(unsafe.Pointer(&entry)))
		voice := Voice{
			ID:       cString(v.identifier),
			Name:     cString(v.name),
			Language: espeakLanguage(v.languages),
			Gender:   espeakGender(v.gender),
		}
		if voice.ID == "" {
			voice.ID = voice.Name
		}
		all = append(all, voice)
	}
	return all
}

func synthesize(ctx context.Context, req Request, p params) (*PCM, error) {
	if err := load(); err != nil {
		return nil, err
	}
	engineMu.Lock()
	defer engineMu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	voice, err := selectVoice(req.Voice)
	if err != nil {
		return nil, err
	}
	name := append([]byte(voice), 0)
	if code := espeakSetVoiceByName(&name[0]); code != espeakOK {
		return nil, fmt.Errorf("nativespeech: espeak-ng could not select voice %q (error %d)", voice, code)
	}
	for _, param := range [...]struct{ id, value int32 }{
		{espeakRateParam, espeakRate(p.speed)},
		{espeakPitchParam, espeakPitch(p.pitch)},
		{espeakVolumeParam, espeakVolume(p.volume)},
	} {
		if code := espeakSetParameter(param.id, param.value, 0); code != espeakOK {
			return nil, fmt.Errorf("nativespeech: espeak-ng rejected parameter %d (error %d)", param.id, code)
		}
	}

	collecting = nil
	canceled.Store(false)
	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-ctx.Done():
			canceled.Store(true)
		case <-done:
		}
	}()

	text := append([]byte(req.Text), 0)
	code := espeakSynth(&text[0], uintptr(len(text)), 0, espeakPosCharacter, 0, espeakCharsUTF8, 0, 0)
	samples := collecting
	collecting = nil
	if canceled.Load() {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}
	if code != espeakOK {
		return nil, fmt.Errorf("nativespeech: espeak-ng synthesis failed (error %d)", code)
	}
	return &PCM{SampleRate: sampleRate, Channels: 1, Samples: samples}, nil
}

// selectVoice resolves the espeak-ng voice name; an empty request follows the
// locale (LC_ALL, LC_MESSAGES, LANG) and falls back to English.
func selectVoice(requested string) (string, error) {
	all := listVoices()
	if requested != "" {
		v, err := findVoice(all, requested)
		if err != nil {
			return "", err
		}
		return v.Name, nil
	}
	if lang := localeLanguage(); lang != "" {
		primary, _, _ := strings.Cut(lang, "-")
		for _, exact := range []bool{true, false} {
			for _, v := range all {
				if exact && strings.EqualFold(v.Language, lang) || !exact && strings.EqualFold(v.Language, primary) {
					return v.Name, nil
				}
			}
		}
	}
	return "en", nil
}

// localeLanguage turns a POSIX locale such as pt_BR.UTF-8 into pt-BR.
func localeLanguage() string {
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		value := os.Getenv(key)
		if value == "" {
			continue
		}
		value, _, _ = strings.Cut(value, ".")
		value, _, _ = strings.Cut(value, "@")
		if value == "C" || value == "POSIX" {
			return ""
		}
		return normalizeLanguage(strings.ReplaceAll(value, "_", "-"))
	}
	return ""
}

// espeakLanguage reads the first entry of espeak_VOICE.languages: a priority
// byte followed by a NUL-terminated language name.
func espeakLanguage(languages uintptr) string {
	if languages == 0 {
		return ""
	}
	return normalizeLanguage(cString(languages + 1))
}

// normalizeLanguage formats a language tag as BCP-47 casing (pt-br -> pt-BR).
func normalizeLanguage(tag string) string {
	parts := strings.Split(tag, "-")
	for i, part := range parts {
		if i > 0 && len(part) == 2 {
			parts[i] = strings.ToUpper(part)
		} else {
			parts[i] = strings.ToLower(part)
		}
	}
	return strings.Join(parts, "-")
}

func espeakGender(g uint8) Gender {
	switch g {
	case 1:
		return GenderMale
	case 2:
		return GenderFemale
	default:
		return GenderUnknown
	}
}

func cString(p uintptr) string {
	if p == 0 {
		return ""
	}
	ptr := *(*unsafe.Pointer)(unsafe.Pointer(&p))
	n := 0
	for *(*byte)(unsafe.Add(ptr, n)) != 0 {
		n++
	}
	return string(unsafe.Slice((*byte)(ptr), n))
}
