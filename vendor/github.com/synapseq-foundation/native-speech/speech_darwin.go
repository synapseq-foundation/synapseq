// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: Apache-2.0

//go:build darwin

package nativespeech

import (
	"fmt"
	"runtime"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

func supported() bool { return true }

const (
	avAudioPCMFormatFloat32   = 1
	avAudioPCMFormatInt16     = 3
	avSpeechBoundaryImmediate = 0
)

var (
	loadOnce sync.Once
	loadErr  error

	clsNSString            objc.Class
	clsNSAutoreleasePool   objc.Class
	clsAVSpeechSynthesizer objc.Class
	clsAVSpeechUtterance   objc.Class
	clsAVSpeechVoice       objc.Class

	selAlloc               = objc.RegisterName("alloc")
	selInit                = objc.RegisterName("init")
	selNew                 = objc.RegisterName("new")
	selRelease             = objc.RegisterName("release")
	selDrain               = objc.RegisterName("drain")
	selCount               = objc.RegisterName("count")
	selObjectAtIndex       = objc.RegisterName("objectAtIndex:")
	selUTF8String          = objc.RegisterName("UTF8String")
	selInitWithBytes       = objc.RegisterName("initWithBytes:length:encoding:")
	selSpeechVoices        = objc.RegisterName("speechVoices")
	selIdentifier          = objc.RegisterName("identifier")
	selName                = objc.RegisterName("name")
	selLanguage            = objc.RegisterName("language")
	selVoiceWithIdentifier = objc.RegisterName("voiceWithIdentifier:")
	selUtteranceWithString = objc.RegisterName("speechUtteranceWithString:")
	selSetVoice            = objc.RegisterName("setVoice:")
	selSetRate             = objc.RegisterName("setRate:")
	selSetPitchMultiplier  = objc.RegisterName("setPitchMultiplier:")
	selSetVolume           = objc.RegisterName("setVolume:")
	selGender              = objc.RegisterName("gender")
	selQuality             = objc.RegisterName("quality")
	selWriteUtterance      = objc.RegisterName("writeUtterance:toBufferCallback:")
	selStopSpeaking        = objc.RegisterName("stopSpeakingAtBoundary:")
	selFrameLength         = objc.RegisterName("frameLength")
	selFormat              = objc.RegisterName("format")
	selSampleRate          = objc.RegisterName("sampleRate")
	selChannelCount        = objc.RegisterName("channelCount")
	selCommonFormat        = objc.RegisterName("commonFormat")
	selIsInterleaved       = objc.RegisterName("isInterleaved")
	selFloatChannelData    = objc.RegisterName("floatChannelData")
	selInt16ChannelData    = objc.RegisterName("int16ChannelData")
)

const nsUTF8StringEncoding = 4

var (
	cfRunLoopRunInMode   func(mode uintptr, seconds float64, returnAfterSourceHandled bool) int32
	cfRunLoopDefaultMode uintptr
)

func load() error {
	loadOnce.Do(func() {
		for _, path := range []string{
			"/System/Library/Frameworks/Foundation.framework/Foundation",
			"/System/Library/Frameworks/AVFoundation.framework/AVFoundation",
		} {
			if _, err := purego.Dlopen(path, purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
				loadErr = fmt.Errorf("nativespeech: load %s: %w", path, err)
				return
			}
		}
		if err := loadLibSystem(); err != nil {
			loadErr = err
			return
		}
		cf, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			loadErr = fmt.Errorf("nativespeech: load CoreFoundation: %w", err)
			return
		}
		purego.RegisterLibFunc(&cfRunLoopRunInMode, cf, "CFRunLoopRunInMode")
		mode, err := purego.Dlsym(cf, "kCFRunLoopDefaultMode")
		if err != nil {
			loadErr = fmt.Errorf("nativespeech: kCFRunLoopDefaultMode: %w", err)
			return
		}
		// mode is the address of a CFStringRef global exported by CoreFoundation.
		cfRunLoopDefaultMode = **(**uintptr)(unsafe.Pointer(&mode))

		clsNSString = objc.GetClass("NSString")
		clsNSAutoreleasePool = objc.GetClass("NSAutoreleasePool")
		clsAVSpeechSynthesizer = objc.GetClass("AVSpeechSynthesizer")
		clsAVSpeechUtterance = objc.GetClass("AVSpeechUtterance")
		clsAVSpeechVoice = objc.GetClass("AVSpeechSynthesisVoice")
		if clsAVSpeechSynthesizer == 0 || clsAVSpeechUtterance == 0 || clsAVSpeechVoice == 0 {
			loadErr = fmt.Errorf("nativespeech: AVSpeechSynthesizer is not available")
		}
	})
	return loadErr
}

// withPool runs fn on a locked OS thread inside an autorelease pool.
func withPool(fn func()) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pool := objc.ID(clsNSAutoreleasePool).Send(selAlloc).Send(selInit)
	defer pool.Send(selDrain)
	fn()
}

func nsString(s string) objc.ID {
	b := []byte(s)
	var p unsafe.Pointer
	if len(b) > 0 {
		p = unsafe.Pointer(&b[0])
	}
	str := objc.ID(clsNSString).Send(selAlloc).Send(selInitWithBytes, p, uint(len(b)), uint(nsUTF8StringEncoding))
	runtime.KeepAlive(b)
	return str
}

func goString(str objc.ID) string {
	if str == 0 {
		return ""
	}
	p := objc.Send[*byte](str, selUTF8String)
	if p == nil {
		return ""
	}
	n := 0
	for *(*byte)(unsafe.Add(unsafe.Pointer(p), n)) != 0 {
		n++
	}
	return string(unsafe.Slice(p, n))
}

func voices() ([]Voice, error) {
	if err := load(); err != nil {
		return nil, err
	}
	var out []Voice
	withPool(func() {
		list := objc.ID(clsAVSpeechVoice).Send(selSpeechVoices)
		n := objc.Send[uint](list, selCount)
		out = make([]Voice, 0, n)
		for i := uint(0); i < n; i++ {
			v := list.Send(selObjectAtIndex, i)
			out = append(out, Voice{
				ID:       goString(v.Send(selIdentifier)),
				Name:     goString(v.Send(selName)),
				Language: goString(v.Send(selLanguage)),
				Gender:   avGender(objc.Send[int](v, selGender)),
				Quality:  avQuality(objc.Send[int](v, selQuality)),
			})
		}
	})
	return out, nil
}

// avGender maps AVSpeechSynthesisVoiceGender.
func avGender(g int) Gender {
	switch g {
	case 1:
		return GenderMale
	case 2:
		return GenderFemale
	default:
		return GenderUnknown
	}
}

// avQuality maps AVSpeechSynthesisVoiceQuality.
func avQuality(q int) Quality {
	switch q {
	case 2:
		return QualityEnhanced
	case 3:
		return QualityPremium
	default:
		return QualityDefault
	}
}

type collector struct {
	mu         sync.Mutex
	sampleRate int
	channels   int
	samples    []int16
	err        error
	done       chan struct{}
	closed     bool
}

func (c *collector) finish(err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return
	}
	if c.err == nil {
		c.err = err
	}
	c.closed = true
	close(c.done)
}

func (c *collector) append(buffer objc.ID) {
	frames := int(objc.Send[uint32](buffer, selFrameLength))
	if frames == 0 {
		return
	}
	format := buffer.Send(selFormat)
	rate := int(objc.Send[float64](format, selSampleRate))
	channels := int(objc.Send[uint32](format, selChannelCount))
	common := objc.Send[uint](format, selCommonFormat)
	interleaved := objc.Send[bool](format, selIsInterleaved)

	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return
	}
	if c.sampleRate == 0 {
		c.sampleRate, c.channels = rate, channels
	}
	if rate != c.sampleRate || channels != c.channels || channels <= 0 {
		c.err = fmt.Errorf("nativespeech: inconsistent buffer format %d Hz/%d ch", rate, channels)
		return
	}

	// Planar buffers expose one pointer per channel; interleaved buffers
	// expose a single pointer holding frames*channels samples.
	planes, perPlane := channels, frames
	if interleaved {
		planes, perPlane = 1, frames*channels
	}
	start := len(c.samples)
	c.samples = append(c.samples, make([]int16, frames*channels)...)
	dst := c.samples[start:]

	switch common {
	case avAudioPCMFormatFloat32:
		data := objc.Send[unsafe.Pointer](buffer, selFloatChannelData)
		ptrs := unsafe.Slice((**float32)(data), planes)
		for p := range planes {
			src := unsafe.Slice(ptrs[p], perPlane)
			for i, v := range src {
				idx := i
				if !interleaved {
					idx = i*channels + p
				}
				dst[idx] = floatToInt16(v)
			}
		}
	case avAudioPCMFormatInt16:
		data := objc.Send[unsafe.Pointer](buffer, selInt16ChannelData)
		ptrs := unsafe.Slice((**int16)(data), planes)
		for p := range planes {
			src := unsafe.Slice(ptrs[p], perPlane)
			for i, v := range src {
				idx := i
				if !interleaved {
					idx = i*channels + p
				}
				dst[idx] = v
			}
		}
	default:
		c.samples = c.samples[:start]
		c.err = fmt.Errorf("nativespeech: unsupported PCM format %d", common)
	}
}

func floatToInt16(v float32) int16 {
	switch {
	case v >= 1:
		return 32767
	case v <= -1:
		return -32768
	default:
		return int16(v * 32767)
	}
}
