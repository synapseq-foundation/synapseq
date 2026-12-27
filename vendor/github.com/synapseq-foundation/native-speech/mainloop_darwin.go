// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: Apache-2.0

//go:build darwin

package nativespeech

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

// AVSpeechSynthesizer delivers audio buffers and delegate events through the
// main dispatch queue, so every synthesizer is created and driven on the
// process main thread. Main turns that thread into a small run loop that
// accepts jobs from other goroutines and pumps CFRunLoop while jobs are active.

func init() {
	// Keep the main goroutine on the main thread so Main can claim it.
	runtime.LockOSThread()
}

type mainLoop struct {
	jobs    chan func()
	stopped chan struct{}
	// active is owned by the main thread.
	active map[objc.ID]*activeJob
}

type activeJob struct {
	synth objc.ID
	block objc.Block
	c     *collector
}

var (
	currentLoop atomic.Pointer[mainLoop]

	pthreadMainNP func() int32

	delegateOnce sync.Once
	delegateErr  error
	delegate     objc.ID

	selSetDelegate = objc.RegisterName("setDelegate:")
	selDidFinish   = objc.RegisterName("speechSynthesizer:didFinishSpeechUtterance:")
	selDidCancel   = objc.RegisterName("speechSynthesizer:didCancelSpeechUtterance:")
)

func runMain(fn func()) {
	if err := load(); err != nil || pthreadMainNP() != 1 {
		fn()
		return
	}
	loop := &mainLoop{
		jobs:    make(chan func()),
		stopped: make(chan struct{}),
		active:  make(map[objc.ID]*activeJob),
	}
	if !currentLoop.CompareAndSwap(nil, loop) {
		fn()
		return
	}
	defer func() {
		currentLoop.Store(nil)
		close(loop.stopped)
		withPool(func() {
			for _, job := range loop.active {
				loop.release(job, ErrMainNotRunning)
			}
		})
	}()

	done := make(chan struct{})
	go func() {
		defer close(done)
		fn()
	}()

	for {
		if len(loop.active) == 0 {
			select {
			case <-done:
				return
			case job := <-loop.jobs:
				withPool(job)
			}
			continue
		}
		select {
		case <-done:
			return
		case job := <-loop.jobs:
			withPool(job)
		default:
			withPool(func() { cfRunLoopRunInMode(cfRunLoopDefaultMode, 0.01, true) })
		}
	}
}

// release stops tracking job and frees its Objective-C objects. Main thread only.
func (l *mainLoop) release(job *activeJob, err error) {
	if _, ok := l.active[job.synth]; !ok {
		return
	}
	delete(l.active, job.synth)
	job.c.finish(err)
	job.synth.Send(selSetDelegate, objc.ID(0))
	job.synth.Send(selRelease)
	job.block.Release()
}

// submit runs job on the main thread and waits until it has been executed.
func (l *mainLoop) submit(ctx context.Context, job func()) error {
	ran := make(chan struct{})
	wrapped := func() {
		defer close(ran)
		job()
	}
	select {
	case l.jobs <- wrapped:
	case <-l.stopped:
		return ErrMainNotRunning
	case <-ctx.Done():
		return ctx.Err()
	}
	<-ran
	return nil
}

func loadDelegate() error {
	delegateOnce.Do(func() {
		onEnd := func(_ objc.ID, _ objc.SEL, synth objc.ID, _ objc.ID) {
			loop := currentLoop.Load()
			if loop == nil {
				return
			}
			if job, ok := loop.active[synth]; ok {
				loop.release(job, nil)
			}
		}
		class, err := objc.RegisterClass("NativeSpeechSynthesizerDelegate", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{
			{Cmd: selDidFinish, Fn: onEnd},
			{Cmd: selDidCancel, Fn: onEnd},
		})
		if err != nil {
			delegateErr = fmt.Errorf("nativespeech: register delegate: %w", err)
			return
		}
		// The delegate lives for the whole process; it is never released.
		delegate = objc.ID(class).Send(selNew)
	})
	return delegateErr
}

func loadLibSystem() error {
	lib, err := purego.Dlopen("/usr/lib/libSystem.B.dylib", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return fmt.Errorf("nativespeech: load libSystem: %w", err)
	}
	purego.RegisterLibFunc(&pthreadMainNP, lib, "pthread_main_np")
	return nil
}

func synthesize(ctx context.Context, req Request, p params) (*PCM, error) {
	if err := load(); err != nil {
		return nil, err
	}
	loop := currentLoop.Load()
	if loop == nil {
		return nil, ErrMainNotRunning
	}
	if err := loadDelegate(); err != nil {
		return nil, err
	}

	voiceID := ""
	if req.Voice != "" {
		all, err := voices()
		if err != nil {
			return nil, err
		}
		v, err := findVoice(all, req.Voice)
		if err != nil {
			return nil, err
		}
		voiceID = v.ID
	}

	c := &collector{done: make(chan struct{})}
	var synth objc.ID
	err := loop.submit(ctx, func() {
		block := objc.NewBlock(func(_ objc.Block, buffer objc.ID) {
			c.append(buffer)
		})
		synth = objc.ID(clsAVSpeechSynthesizer).Send(selNew)
		synth.Send(selSetDelegate, delegate)
		loop.active[synth] = &activeJob{synth: synth, block: block, c: c}

		text := nsString(req.Text)
		utterance := objc.ID(clsAVSpeechUtterance).Send(selUtteranceWithString, text)
		text.Send(selRelease)
		if voiceID != "" {
			id := nsString(voiceID)
			voice := objc.ID(clsAVSpeechVoice).Send(selVoiceWithIdentifier, id)
			id.Send(selRelease)
			utterance.Send(selSetVoice, voice)
		}
		utterance.Send(selSetRate, avRate(p.speed))
		utterance.Send(selSetPitchMultiplier, float32(p.pitch))
		utterance.Send(selSetVolume, float32(p.volume))
		synth.Send(selWriteUtterance, utterance, block)
	})
	if err != nil {
		return nil, err
	}

	select {
	case <-c.done:
	case <-ctx.Done():
		c.finish(ctx.Err())
		// Best effort: stop and free the synthesizer on the main thread.
		_ = loop.submit(context.Background(), func() {
			if job, ok := loop.active[synth]; ok {
				objc.Send[bool](synth, selStopSpeaking, avSpeechBoundaryImmediate)
				loop.release(job, ctx.Err())
			}
		})
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	if c.err != nil {
		return nil, c.err
	}
	return &PCM{SampleRate: c.sampleRate, Channels: c.channels, Samples: c.samples}, nil
}
