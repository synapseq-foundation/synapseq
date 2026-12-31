// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"os"
	"reflect"
	"testing"
	"time"
)

type fakePlayback struct {
	paused bool
	volume int
	events []string
}

func (f *fakePlayback) Paused() bool  { return f.paused }
func (f *fakePlayback) Pause()        { f.paused = true; f.events = append(f.events, "pause") }
func (f *fakePlayback) Resume()       { f.paused = false; f.events = append(f.events, "resume") }
func (f *fakePlayback) Volume() int   { return f.volume }
func (f *fakePlayback) SetVolume(v int) {
	f.volume = v
	f.events = append(f.events, "vol")
}
func (f *fakePlayback) Mute(ch int) { f.events = append(f.events, "M"+itoa(ch)) }
func (f *fakePlayback) Solo(ch int) { f.events = append(f.events, "S"+itoa(ch)) }
func (f *fakePlayback) Reset()      { f.events = append(f.events, "R") }

func itoa(n int) string {
	if n < 10 {
		return string(rune('0' + n))
	}
	return string([]rune{'1', rune('0' + n - 10)})
}

func TestPlaybackKeyHandlerChannelShortcuts(t *testing.T) {
	fake := &fakePlayback{volume: 100}
	h := newPlaybackKeyHandler(fake)
	h.digitTimeout = 30 * time.Millisecond
	defer h.Close()

	// Ctrl+M + 2 -> immediate Mute(2)
	h.handle(keyCtrlM)
	h.handle('2')

	// Ctrl+S + 1 + 6 -> immediate Solo(16)
	h.handle(keyCtrlS)
	h.handle('1')
	h.handle('6')

	// Ctrl+M + 1 -> timeout -> Mute(1)
	h.handle(keyCtrlM)
	h.handle('1')
	time.Sleep(80 * time.Millisecond)

	// Ctrl+S + 1 followed by space -> finalizes Solo(1) then pauses
	h.handle(keyCtrlS)
	h.handle('1')
	h.handle(' ')

	// Esc cancels pending Ctrl+M
	h.handle(keyCtrlM)
	h.handle(keyEsc)
	h.handle('5')

	// Ctrl+R resets
	h.handle(keyCtrlR)

	want := []string{"M2", "S16", "M1", "S1", "pause", "R"}
	if !reflect.DeepEqual(fake.events, want) {
		t.Fatalf("events = %v, want %v", fake.events, want)
	}
}

func TestNewPlaybackKeysIgnoresNonTerminalInput(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	if keys := newPlaybackKeys(r); keys != nil {
		t.Fatal("enabled playback keys on a pipe")
	}
}

func TestPlaybackKeysDeliversEveryKey(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	var keys []byte
	done := make(chan struct{})
	go func() {
		(&playbackKeys{input: r}).Run(func(key byte) { keys = append(keys, key) })
		close(done)
	}()
	if _, err := w.WriteString(" +=-x"); err != nil {
		t.Fatal(err)
	}
	w.Close()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not return after input closed")
	}
	if string(keys) != " +=-x" {
		t.Fatalf("expected every key, got %q", keys)
	}
}
