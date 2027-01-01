// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"regexp"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/synapseq-foundation/synapseq/v4/realtime"
)

type fakeTrackEditorPlayback struct {
	tracks []realtime.Track
	values []float64
	resets int
	shape  realtime.TrackShape
}

func (fake *fakeTrackEditorPlayback) Tracks() []realtime.Track { return fake.tracks }
func (fake *fakeTrackEditorPlayback) SetTrackParameter(_ realtime.TrackRef, _ realtime.TrackParameter, value float64) error {
	fake.values = append(fake.values, value)
	return nil
}

func (fake *fakeTrackEditorPlayback) ResetTrackParameter(_ realtime.TrackRef, _ realtime.TrackParameter) error {
	fake.resets++
	return nil
}

func TestPlaybackEditorNumericControls(t *testing.T) {
	playback := &fakeTrackEditorPlayback{tracks: []realtime.Track{{
		Channel: 1, Kind: "tone",
		Parameters: []realtime.Parameter{{ID: realtime.CarrierFrequency, Value: 220}},
	}}}
	editor := playbackEditor{playback: playback, mode: editorTracks}
	editor.handle('\r')
	editor.handle(editorRight)
	if len(playback.values) != 1 || playback.values[0] != 221 {
		t.Fatalf("right arrow did not apply immediately: %v", playback.values)
	}
	for _, key := range "\r123.45" {
		editor.handle(editorKey(key))
	}
	if len(playback.values) != 1 {
		t.Fatal("exact value applied before Enter")
	}
	editor.handle('\r')
	if len(playback.values) != 2 || playback.values[1] != 123.45 {
		t.Fatalf("exact value not applied: %v", playback.values)
	}

	for _, key := range "\r35" {
		editor.handle(editorKey(key))
	}
	editor.handle(keyEsc)
	if editor.mode != editorParameters || len(playback.values) != 2 {
		t.Fatal("Escape did not cancel just the input")
	}

	editor.handle('r')
	if playback.resets != 1 {
		t.Fatal("reset was not applied")
	}

	playback.tracks[0].Crossfade = true
	frame := editor.frame(80, 24)
	if editor.mode != editorTracks || !strings.Contains(frame, "crossfade") {
		t.Fatal("editor did not return to track list during the fade")
	}
	editor.handle('\r')
	if editor.mode != editorTracks {
		t.Fatal("entered a track during a fade")
	}
	editor.handle(keyEsc)
	if editor.mode != editorClosed {
		t.Fatal("Escape did not close the track list")
	}
}

func TestPlaybackEditorArrowKeys(t *testing.T) {
	var decoder editorKeyDecoder
	for _, test := range []struct {
		sequence string
		want     editorKey
	}{
		{"\x1b[A", editorUp},
		{"\x1b[B", editorDown},
		{"\x1bOC", editorRight},
		{"\x1b[D", editorLeft},
	} {
		for index, raw := range []byte(test.sequence) {
			got, ok := decoder.read(raw)
			if ok != (index == len(test.sequence)-1) || ok && got != test.want {
				t.Fatalf("%q byte %d decoded to %d, %v", test.sequence, index, got, ok)
			}
		}
	}
}

func TestPlaybackEditorFormFitsTerminal(t *testing.T) {
	playback := &fakeTrackEditorPlayback{tracks: []realtime.Track{{
		Channel: 1, Kind: "tone",
		Parameters: []realtime.Parameter{{ID: realtime.CarrierFrequency, Value: 220}},
	}}}
	editor := playbackEditor{playback: playback, mode: editorTracks}
	editor.handle('\r')
	sequences := regexp.MustCompile("\\x1b\\[[0-9;]*[A-Za-z]")
	for _, size := range [][2]int{{21, 5}, {40, 10}, {100, 24}} {
		width, height := size[0], size[1]
		frame := sequences.ReplaceAllString(editor.frame(width, height), "")
		lines := strings.Split(strings.TrimSuffix(frame, "\r\n"), "\r\n")
		top := (height - 3) / 2
		boxWidth := min(width-3, 94)
		left := (width - boxWidth) / 2
		indent := strings.Repeat(" ", left)
		if len(lines) != top+3 || !strings.HasPrefix(lines[top], indent+"╭") || !strings.HasPrefix(lines[top+2], indent+"╰") {
			t.Fatalf("expected a centered form at %v: %q", size, frame)
		}
		for _, line := range lines[top:] {
			if got, want := utf8.RuneCountInString(line), left+boxWidth; got != want {
				t.Fatalf("form line ends at column %d, want %d: %q", got, want, line)
			}
		}
	}
}

func (fake *fakeTrackEditorPlayback) CurrentPeriod() (realtime.Period, bool) {
	return realtime.Period{Index: 1, Duration: 2 * time.Minute}, true
}

func (fake *fakeTrackEditorPlayback) StepPeriodDuration(index, step int) error {
	fake.values = append(fake.values, float64(index), float64(step))
	return nil
}

func TestPlaybackEditorAdjustsPeriodDuration(t *testing.T) {
	playback := &fakeTrackEditorPlayback{}
	editor := playbackEditor{playback: playback, mode: editorTracks}
	editor.handle('t')
	if editor.mode != editorPeriod || !strings.Contains(editor.frame(80, 24), "2m0s") {
		t.Fatal("duration field did not open")
	}
	editor.handle(editorLeft)
	if len(playback.values) != 2 || playback.values[0] != 1 || playback.values[1] != -1 {
		t.Fatalf("unexpected duration command: %v", playback.values)
	}
	editor.handle(keyEsc)
	if editor.mode != editorTracks {
		t.Fatal("Escape did not return to the track list")
	}
}

func (fake *fakeTrackEditorPlayback) StepPeriodCurve(index, point, step int) error { return nil }
func (fake *fakeTrackEditorPlayback) TrackShape(ref realtime.TrackRef) (realtime.TrackShape, error) {
	return fake.shape, nil
}
func (fake *fakeTrackEditorPlayback) StepTrackShape(ref realtime.TrackRef, point, axis, step int) error {
	return nil
}

func TestPlaybackEditorShowsShapeShortcutsAndAvailability(t *testing.T) {
	playback := &fakeTrackEditorPlayback{tracks: []realtime.Track{{
		Channel: 1, Kind: "tone", Parameters: []realtime.Parameter{{ID: realtime.CarrierFrequency, Value: 220}},
	}}}
	editor := playbackEditor{playback: playback, mode: editorTracks}
	editor.handle('\r')
	frame := editor.frame(40, 24)
	if !strings.Contains(frame, "W Wave") || !strings.Contains(frame, "S Path") {
		t.Fatal("shape shortcuts are missing from the compact footer")
	}
	editor.handle('w')
	if !strings.Contains(editor.message, "custom waveform") {
		t.Fatal("missing feedback for the built-in waveform")
	}
	editor.handle('s')
	if !strings.Contains(editor.message, "spatial path") {
		t.Fatal("missing feedback for the absent path")
	}
	playback.shape = realtime.TrackShape{Waveform: []float64{-.5, .5}, Path: [][3]float64{{0, 0, 0}, {1, 0, 0}}}
	editor.handle('W')
	if editor.mode != editorWaveform || !strings.Contains(editor.frame(80, 24), "Waveform points") {
		t.Fatal("waveform editor did not open")
	}
	editor.handle(keyEsc)
	editor.handle('S')
	if editor.mode != editorPath || !strings.Contains(editor.frame(80, 24), "Spatial path points") {
		t.Fatal("path editor did not open")
	}
}
