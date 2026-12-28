// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: Apache-2.0

//go:build windows

package nativespeech

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

func supported() bool { return true }

// SAPI 5 output format: 16-bit mono PCM at 22.05 kHz, the native rate of
// the stock desktop voices. SAPI converts other voices to it.
const (
	sapiSampleRate = 22050
	sapiChannels   = 1
)

const (
	clsctxAll = 0x17

	spfAsync             = 1
	spfPurgeBeforeSpeak  = 2
	spfIsXML             = 8
	spfIsNotXML          = 16
	waitPollMilliseconds = 50

	statflagNoName = 1

	sOK    = 0
	sFalse = 1

	rpcEChangedMode = 0x80010106

	spcatVoices = `HKEY_LOCAL_MACHINE\SOFTWARE\Microsoft\Speech\Voices`
)

var (
	clsidSpVoice               = windows.GUID{Data1: 0x96749377, Data2: 0x3391, Data3: 0x11D2, Data4: [8]byte{0x9E, 0xE3, 0x00, 0xC0, 0x4F, 0x79, 0x73, 0x96}}
	iidISpVoice                = windows.GUID{Data1: 0x6C44DF74, Data2: 0x72B9, Data3: 0x4992, Data4: [8]byte{0xA1, 0xEC, 0xEF, 0x99, 0x6E, 0x04, 0x22, 0xD4}}
	clsidSpStream              = windows.GUID{Data1: 0x715D9C59, Data2: 0x4442, Data3: 0x11D2, Data4: [8]byte{0x96, 0x05, 0x00, 0xC0, 0x4F, 0x8E, 0xE6, 0x28}}
	iidISpStream               = windows.GUID{Data1: 0xBED530BE, Data2: 0x2606, Data3: 0x4F4D, Data4: [8]byte{0xA1, 0xC0, 0x54, 0xC5, 0xCD, 0xA5, 0x56, 0x6F}}
	clsidSpObjectTokenCategory = windows.GUID{Data1: 0xA910187F, Data2: 0x0C7A, Data3: 0x45AC, Data4: [8]byte{0x92, 0xCC, 0x59, 0xED, 0xAF, 0xB7, 0x7B, 0x53}}
	iidISpObjectTokenCategory  = windows.GUID{Data1: 0x2D3D3845, Data2: 0x39AF, Data3: 0x4850, Data4: [8]byte{0xBB, 0xF9, 0x40, 0xB4, 0x97, 0x80, 0x01, 0x1D}}
	spdfidWaveFormatEx         = windows.GUID{Data1: 0xC31ADBAE, Data2: 0x527F, Data3: 0x4FF5, Data4: [8]byte{0xA2, 0x30, 0xF6, 0x2B, 0xB6, 0x1F, 0xF7, 0x0C}}

	modole32    = windows.NewLazySystemDLL("ole32.dll")
	modkernel32 = windows.NewLazySystemDLL("kernel32.dll")

	procCoCreateInstance      = modole32.NewProc("CoCreateInstance")
	procCreateStreamOnHGlobal = modole32.NewProc("CreateStreamOnHGlobal")
	procGetHGlobalFromStream  = modole32.NewProc("GetHGlobalFromStream")
	procGlobalLock            = modkernel32.NewProc("GlobalLock")
	procGlobalUnlock          = modkernel32.NewProc("GlobalUnlock")
	procLCIDToLocaleName      = modkernel32.NewProc("LCIDToLocaleName")
)

// Vtable slots. Each interface extends the previous one in its chain.
const (
	// IUnknown
	slotRelease = 2

	// ISpDataKey (ISpObjectToken, ISpObjectTokenCategory)
	slotGetStringValue = 6
	slotOpenKey        = 9

	// ISpObjectTokenCategory / ISpObjectToken
	slotSetID      = 15
	slotGetID      = 16
	slotEnumTokens = 18

	// IEnumSpObjectTokens
	slotEnumItem     = 7
	slotEnumGetCount = 8

	// ISpVoice (IUnknown → ISpNotifySource → ISpEventSource → ISpVoice)
	slotSetOutput     = 13
	slotSetVoice      = 18
	slotSpeak         = 20
	slotSetRate       = 28
	slotSetVolume     = 30
	slotWaitUntilDone = 32

	// IStream / ISpStream
	slotStat          = 12
	slotSetBaseStream = 15
	slotClose         = 18
)

// comObject is a COM interface pointer: its first word is the vtable.
type comObject struct {
	vtbl *[64]uintptr
}

func (o *comObject) call(slot int, args ...uintptr) uintptr {
	all := append([]uintptr{uintptr(unsafe.Pointer(o))}, args...)
	r, _, _ := syscall.SyscallN(o.vtbl[slot], all...)
	return r
}

func (o *comObject) release() {
	if o != nil {
		o.call(slotRelease)
	}
}

type hresultError struct {
	op string
	hr uint32
}

func (e *hresultError) Error() string {
	return fmt.Sprintf("nativespeech: %s failed: HRESULT 0x%08X", e.op, e.hr)
}

func check(op string, hr uintptr) error {
	if int32(hr) < 0 {
		return &hresultError{op: op, hr: uint32(hr)}
	}
	return nil
}

type waveFormatEx struct {
	formatTag      uint16
	channels       uint16
	samplesPerSec  uint32
	avgBytesPerSec uint32
	blockAlign     uint16
	bitsPerSample  uint16
	size           uint16
}

type statstg struct {
	name           *uint16
	typ            uint32
	size           uint64
	mtime          windows.Filetime
	ctime          windows.Filetime
	atime          windows.Filetime
	mode           uint32
	locksSupported uint32
	clsid          windows.GUID
	stateBits      uint32
	reserved       uint32
}

// withCOM runs fn on a locked OS thread with COM initialized.
func withCOM(fn func() error) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	err := windows.CoInitializeEx(0, windows.COINIT_MULTITHREADED)
	var errno syscall.Errno
	switch {
	case err == nil || errors.Is(err, syscall.Errno(sFalse)):
		defer windows.CoUninitialize()
	case errors.As(err, &errno) && uint32(errno) == rpcEChangedMode:
		// COM is already initialized on this thread with another model.
	default:
		return fmt.Errorf("nativespeech: CoInitializeEx: %w", err)
	}
	return fn()
}

func createInstance(clsid, iid *windows.GUID, op string) (*comObject, error) {
	var obj *comObject
	hr, _, _ := procCoCreateInstance.Call(
		uintptr(unsafe.Pointer(clsid)), 0, clsctxAll,
		uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&obj)))
	if err := check(op, hr); err != nil {
		return nil, err
	}
	return obj, nil
}

// takeString converts and frees a CoTaskMemAlloc'ed UTF-16 string.
func takeString(p *uint16) string {
	if p == nil {
		return ""
	}
	defer windows.CoTaskMemFree(unsafe.Pointer(p))
	return windows.UTF16PtrToString(p)
}

func stringValue(key *comObject, name string) string {
	var namePtr *uint16
	if name != "" {
		namePtr, _ = windows.UTF16PtrFromString(name)
	}
	var out *uint16
	if int32(key.call(slotGetStringValue, uintptr(unsafe.Pointer(namePtr)), uintptr(unsafe.Pointer(&out)))) < 0 {
		return ""
	}
	return takeString(out)
}

// languageTag converts SAPI's "Language" attribute (hex LCIDs separated by
// ';') to a BCP-47 tag.
func languageTag(attr string) string {
	first, _, _ := strings.Cut(attr, ";")
	lcid, err := strconv.ParseUint(strings.TrimSpace(first), 16, 32)
	if err != nil {
		return ""
	}
	var buf [85]uint16
	n, _, _ := procLCIDToLocaleName.Call(uintptr(lcid), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), 0)
	if n == 0 {
		return ""
	}
	return windows.UTF16ToString(buf[:])
}

func tokenVoice(token *comObject) Voice {
	var id *uint16
	v := Voice{}
	if int32(token.call(slotGetID, uintptr(unsafe.Pointer(&id)))) >= 0 {
		v.ID = takeString(id)
	}
	v.Name = stringValue(token, "")
	attrName, _ := windows.UTF16PtrFromString("Attributes")
	var attrs *comObject
	if int32(token.call(slotOpenKey, uintptr(unsafe.Pointer(attrName)), uintptr(unsafe.Pointer(&attrs)))) >= 0 {
		if name := stringValue(attrs, "Name"); name != "" {
			v.Name = name
		}
		v.Language = languageTag(stringValue(attrs, "Language"))
		v.Gender = sapiGender(stringValue(attrs, "Gender"))
		attrs.release()
	}
	return v
}

// sapiGender maps the Gender attribute of a SAPI voice token.
func sapiGender(attr string) Gender {
	switch strings.ToLower(attr) {
	case "female":
		return GenderFemale
	case "male":
		return GenderMale
	default:
		return GenderUnknown
	}
}

// speechText returns the text to pass to ISpVoice::Speak and its flags.
// Text is spoken literally: without a pitch change it is passed as plain
// text, otherwise it is XML-escaped and wrapped in a single <pitch> element.
func speechText(text string, pitch float64) (string, uintptr) {
	level := sapiPitch(pitch)
	if level == 0 {
		return text, spfIsNotXML
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<pitch absmiddle="%d">`, level)
	xml.EscapeText(&b, []byte(text))
	b.WriteString("</pitch>")
	return b.String(), spfIsXML
}

// enumVoices lists the installed voice tokens. The caller releases tokens.
// It must run inside withCOM.
func enumVoices() ([]Voice, []*comObject, error) {
	category, err := createInstance(&clsidSpObjectTokenCategory, &iidISpObjectTokenCategory, "create voice category")
	if err != nil {
		return nil, nil, err
	}
	defer category.release()

	id, _ := windows.UTF16PtrFromString(spcatVoices)
	if err := check("open voice category", category.call(slotSetID, uintptr(unsafe.Pointer(id)), 0)); err != nil {
		return nil, nil, err
	}
	var enum *comObject
	if err := check("enumerate voices", category.call(slotEnumTokens, 0, 0, uintptr(unsafe.Pointer(&enum)))); err != nil {
		return nil, nil, err
	}
	defer enum.release()

	var count uint32
	if err := check("count voices", enum.call(slotEnumGetCount, uintptr(unsafe.Pointer(&count)))); err != nil {
		return nil, nil, err
	}
	voices := make([]Voice, 0, count)
	tokens := make([]*comObject, 0, count)
	for i := uint32(0); i < count; i++ {
		var token *comObject
		if err := check("read voice", enum.call(slotEnumItem, uintptr(i), uintptr(unsafe.Pointer(&token)))); err != nil {
			releaseAll(tokens)
			return nil, nil, err
		}
		voices = append(voices, tokenVoice(token))
		tokens = append(tokens, token)
	}
	return voices, tokens, nil
}

func releaseAll(objs []*comObject) {
	for _, o := range objs {
		o.release()
	}
}

func voices() ([]Voice, error) {
	var out []Voice
	err := withCOM(func() error {
		voices, tokens, err := enumVoices()
		releaseAll(tokens)
		out = voices
		return err
	})
	return out, err
}

func synthesize(ctx context.Context, req Request, p params) (*PCM, error) {
	body, flags := speechText(req.Text, p.pitch)
	text, err := windows.UTF16PtrFromString(body)
	if err != nil {
		return nil, fmt.Errorf("nativespeech: invalid text: %w", err)
	}
	var pcm *PCM
	err = withCOM(func() error {
		var err error
		pcm, err = speakToMemory(ctx, req.Voice, text, flags, p)
		return err
	})
	return pcm, err
}

// speakToMemory must run inside withCOM.
func speakToMemory(ctx context.Context, voiceName string, text *uint16, flags uintptr, p params) (*PCM, error) {
	voice, err := createInstance(&clsidSpVoice, &iidISpVoice, "create voice")
	if err != nil {
		return nil, err
	}
	defer voice.release()

	if voiceName != "" {
		all, tokens, err := enumVoices()
		if err != nil {
			return nil, err
		}
		defer releaseAll(tokens)
		match, err := findVoice(all, voiceName)
		if err != nil {
			return nil, err
		}
		for i, v := range all {
			if v.ID == match.ID {
				if err := check("select voice", voice.call(slotSetVoice, uintptr(unsafe.Pointer(tokens[i])))); err != nil {
					return nil, err
				}
				break
			}
		}
	}
	if err := check("set rate", voice.call(slotSetRate, uintptr(sapiRate(p.speed)))); err != nil {
		return nil, err
	}
	if err := check("set volume", voice.call(slotSetVolume, uintptr(sapiVolume(p.volume)))); err != nil {
		return nil, err
	}

	var base *comObject
	hr, _, _ := procCreateStreamOnHGlobal.Call(0, 1, uintptr(unsafe.Pointer(&base)))
	if err := check("create memory stream", hr); err != nil {
		return nil, err
	}
	defer base.release()

	stream, err := createInstance(&clsidSpStream, &iidISpStream, "create speech stream")
	if err != nil {
		return nil, err
	}
	defer stream.release()

	format := waveFormatEx{
		formatTag:      1, // WAVE_FORMAT_PCM
		channels:       sapiChannels,
		samplesPerSec:  sapiSampleRate,
		avgBytesPerSec: sapiSampleRate * sapiChannels * 2,
		blockAlign:     sapiChannels * 2,
		bitsPerSample:  16,
	}
	if err := check("bind memory stream", stream.call(slotSetBaseStream,
		uintptr(unsafe.Pointer(base)), uintptr(unsafe.Pointer(&spdfidWaveFormatEx)), uintptr(unsafe.Pointer(&format)))); err != nil {
		return nil, err
	}
	if err := check("set output", voice.call(slotSetOutput, uintptr(unsafe.Pointer(stream)), 1)); err != nil {
		return nil, err
	}

	if err := check("speak", voice.call(slotSpeak, uintptr(unsafe.Pointer(text)), spfAsync|flags, 0)); err != nil {
		return nil, err
	}
	for {
		hr := voice.call(slotWaitUntilDone, waitPollMilliseconds)
		if err := check("wait for speech", hr); err != nil {
			return nil, err
		}
		if hr == sOK {
			break
		}
		if err := ctx.Err(); err != nil {
			voice.call(slotSpeak, 0, spfPurgeBeforeSpeak, 0)
			return nil, err
		}
	}
	if err := check("close speech stream", stream.call(slotClose)); err != nil {
		return nil, err
	}

	return readStream(base)
}

func readStream(base *comObject) (*PCM, error) {
	var st statstg
	if err := check("stat memory stream", base.call(slotStat, uintptr(unsafe.Pointer(&st)), statflagNoName)); err != nil {
		return nil, err
	}
	samples := make([]int16, st.size/2)
	if len(samples) == 0 {
		return nil, ErrNoAudio
	}

	var hglobal uintptr
	hr, _, _ := procGetHGlobalFromStream.Call(uintptr(unsafe.Pointer(base)), uintptr(unsafe.Pointer(&hglobal)))
	if err := check("read memory stream", hr); err != nil {
		return nil, err
	}
	data, _, callErr := procGlobalLock.Call(hglobal)
	if data == 0 {
		return nil, fmt.Errorf("nativespeech: GlobalLock: %w", callErr)
	}
	defer procGlobalUnlock.Call(hglobal)
	// data is a locked HGLOBAL address owned by the stream, not Go memory.
	src := unsafe.Slice(*(**int16)(unsafe.Pointer(&data)), len(samples))
	copy(samples, src)

	return &PCM{SampleRate: sapiSampleRate, Channels: sapiChannels, Samples: samples}, nil
}

func runMain(fn func()) {
	fn()
}
