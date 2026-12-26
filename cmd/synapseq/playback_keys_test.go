// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"os"
	"testing"
	"time"
)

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
