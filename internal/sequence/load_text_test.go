// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package sequence

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/synapseq-foundation/synapseq/v4/internal/diag"
	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

func writeSeqFile(tst *testing.T, content string) string {
	tst.Helper()
	dir := tst.TempDir()
	p := filepath.Join(dir, "seq.spsq")
	if err := os.WriteFile(p, []byte(strings.TrimSpace(content)+"\n"), 0o600); err != nil {
		tst.Fatalf("write temp sequence: %v", err)
	}
	return p
}

func writeRelFile(tst *testing.T, dir, relPath, content string) string {
	tst.Helper()

	path := filepath.Join(dir, relPath)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		tst.Fatalf("mkdir temp rel file dir: %v", err)
	}

	if err := os.WriteFile(path, []byte(strings.TrimSpace(content)+"\n"), 0o600); err != nil {
		tst.Fatalf("write temp rel file: %v", err)
	}

	return path
}

func writeRelBytes(tst *testing.T, dir, relPath string, content []byte) string {
	tst.Helper()

	path := filepath.Join(dir, relPath)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		tst.Fatalf("mkdir temp rel bytes dir: %v", err)
	}

	if err := os.WriteFile(path, content, 0o600); err != nil {
		tst.Fatalf("write temp rel bytes file: %v", err)
	}

	return path
}

func loadTextSequenceFile(tst *testing.T, path string) (*t.Sequence, error) {
	tst.Helper()

	rawContent, err := os.ReadFile(path)
	if err != nil {
		tst.Fatalf("read temp sequence: %v", err)
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		tst.Fatalf("resolve temp sequence path: %v", err)
	}

	return LoadTextSequence(rawContent, absPath, filepath.Dir(absPath))
}

func eqTrackGotWant(got, want t.Track) bool {
	if got.Type != want.Type {
		return false
	}
	if got.Carrier != want.Carrier {
		return false
	}
	if got.Resonance != want.Resonance {
		return false
	}
	if got.Amplitude != want.Amplitude {
		return false
	}
	if got.Waveform != want.Waveform {
		return false
	}
	if got.Effect.Type != want.Effect.Type {
		return false
	}
	if got.Effect.Intensity != want.Effect.Intensity {
		return false
	}
	return true
}

func hasTrack(tracks [t.NumberOfChannels]t.Track, want t.Track) bool {
	for ch := range t.NumberOfChannels {
		if eqTrackGotWant(tracks[ch], want) {
			return true
		}
	}
	return false
}

func TestLoadTextSequence_Success(ts *testing.T) {
	seq := `
# Options
@samplerate 48000
@volume 80
@ambiance testnoise testdata/noise

# Presets
alpha
  noise brown amplitude 40
  tone 300 binaural 10 amplitude 20

beta
  noise brown amplitude 40
  tone 300 binaural 14 amplitude 15

# Timeline
00:00:00 alpha
00:01:00 beta
`
	path := writeSeqFile(ts, seq)
	writeRelBytes(ts, filepath.Dir(path), "testdata/noise.wav", nil)
	abPath := filepath.Join(filepath.Dir(path), "testdata", "noise.wav")

	result, err := loadTextSequenceFile(ts, path)
	if err != nil {
		ts.Fatalf("LoadTextSequence error: %v", err)
	}

	opts := result.Options
	if opts.SampleRate != 48000 || opts.Volume != 80 {
		ts.Fatalf("unexpected options: %+v", *opts)
	}
	if opts.Ambiance["testnoise"] != abPath {
		ts.Fatalf("unexpected ambiance path: got %q want %q", opts.Ambiance["testnoise"], abPath)
	}

	periods := result.Periods
	if len(periods) != 2 {
		ts.Fatalf("expected 2 periods, got %d", len(periods))
	}
	if periods[0].Time != 0 || periods[1].Time != 60_000 {
		ts.Fatalf("unexpected period times: %+v", []int{periods[0].Time, periods[1].Time})
	}

	wantNoise := t.Track{
		Type:      t.TrackBrownNoise,
		Amplitude: t.AmplitudePercentToRaw(40),
		Waveform:  t.WaveformSine,
	}
	wantToneAlpha := t.Track{
		Type:      t.TrackBinauralBeat,
		Carrier:   300,
		Resonance: 10,
		Amplitude: t.AmplitudePercentToRaw(20),
		Waveform:  t.WaveformSine,
	}
	wantToneBeta := t.Track{
		Type:      t.TrackBinauralBeat,
		Carrier:   300,
		Resonance: 14,
		Amplitude: t.AmplitudePercentToRaw(15),
		Waveform:  t.WaveformSine,
	}

	if !hasTrack(periods[0].TrackStart, wantNoise) || !hasTrack(periods[0].TrackStart, wantToneAlpha) {
		ts.Fatalf("missing alpha tracks in period[0]: %+v", periods[0].TrackStart)
	}
	if !hasTrack(periods[1].TrackStart, wantToneBeta) {
		ts.Fatalf("missing beta tracks in period[1]: %+v", periods[1].TrackStart)
	}
}

func TestLoadTextSequence_AmbianceResolvesLocalMP3WhenWAVMissing(ts *testing.T) {
	seq := `
@ambiance rain audio/rain

alpha
  ambiance rain amplitude 20

00:00:00 alpha
00:00:01 alpha
`
	path := writeSeqFile(ts, seq)
	writeRelBytes(ts, filepath.Dir(path), "audio/rain.mp3", nil)

	result, err := loadTextSequenceFile(ts, path)
	if err != nil {
		ts.Fatalf("LoadTextSequence error: %v", err)
	}

	want := filepath.Join(filepath.Dir(path), "audio", "rain.mp3")
	if result.Options.Ambiance["rain"] != want {
		ts.Fatalf("expected ambiance path %q, got %q", want, result.Options.Ambiance["rain"])
	}
}

func TestLoadTextSequence_AmbiancePrefersLocalWAVOverMP3(ts *testing.T) {
	seq := `
@ambiance rain audio/rain

alpha
  ambiance rain amplitude 20

00:00:00 alpha
00:00:01 alpha
`
	path := writeSeqFile(ts, seq)
	writeRelBytes(ts, filepath.Dir(path), "audio/rain.wav", nil)
	writeRelBytes(ts, filepath.Dir(path), "audio/rain.mp3", nil)

	result, err := loadTextSequenceFile(ts, path)
	if err != nil {
		ts.Fatalf("LoadTextSequence error: %v", err)
	}

	want := filepath.Join(filepath.Dir(path), "audio", "rain.wav")
	if result.Options.Ambiance["rain"] != want {
		ts.Fatalf("expected ambiance path %q, got %q", want, result.Options.Ambiance["rain"])
	}
}

func TestLoadTextSequence_AmbianceReportsWAVAndMP3WhenMissing(ts *testing.T) {
	seq := `
@ambiance rain audio/rain

alpha
  ambiance rain amplitude 20

00:00:00 alpha
00:00:01 alpha
`
	path := writeSeqFile(ts, seq)

	_, err := loadTextSequenceFile(ts, path)
	if err == nil {
		ts.Fatalf("expected missing ambiance error")
	}

	if !strings.Contains(err.Error(), "audio/rain.wav") || !strings.Contains(err.Error(), "audio/rain.mp3") {
		ts.Fatalf("expected error to mention both attempted files, got: %v", err)
	}
}

func TestLoadTextSequence_AmbiancePreservesRemoteURL(ts *testing.T) {
	seq := `
@ambiance rain https://example.com/audio/rain.mp3

alpha
  ambiance rain amplitude 20

00:00:00 alpha
00:00:01 alpha
`
	path := writeSeqFile(ts, seq)

	result, err := loadTextSequenceFile(ts, path)
	if err != nil {
		ts.Fatalf("LoadTextSequence error: %v", err)
	}

	want := "https://example.com/audio/rain.mp3"
	if result.Options.Ambiance["rain"] != want {
		ts.Fatalf("expected ambiance URL %q, got %q", want, result.Options.Ambiance["rain"])
	}
}

func TestLoadTextSequence_MusicPrefersLocalMP3OverWAV(ts *testing.T) {
	seq := `
@music meditation audio/meditation

alpha
  music meditation amplitude 20

00:00:00 alpha
00:00:01 alpha
`
	path := writeSeqFile(ts, seq)
	writeRelBytes(ts, filepath.Dir(path), "audio/meditation.mp3", nil)
	writeRelBytes(ts, filepath.Dir(path), "audio/meditation.wav", nil)

	result, err := loadTextSequenceFile(ts, path)
	if err != nil {
		ts.Fatalf("LoadTextSequence error: %v", err)
	}

	want := filepath.Join(filepath.Dir(path), "audio", "meditation.mp3")
	if result.Options.Music["meditation"] != want {
		ts.Fatalf("expected music path %q, got %q", want, result.Options.Music["meditation"])
	}
}

func TestLoadTextSequence_MusicResolvesLocalWAVWhenMP3Missing(ts *testing.T) {
	seq := `
@music meditation audio/meditation

alpha
  music meditation amplitude 20

00:00:00 alpha
00:00:01 alpha
`
	path := writeSeqFile(ts, seq)
	writeRelBytes(ts, filepath.Dir(path), "audio/meditation.wav", nil)

	result, err := loadTextSequenceFile(ts, path)
	if err != nil {
		ts.Fatalf("LoadTextSequence error: %v", err)
	}

	want := filepath.Join(filepath.Dir(path), "audio", "meditation.wav")
	if result.Options.Music["meditation"] != want {
		ts.Fatalf("expected music path %q, got %q", want, result.Options.Music["meditation"])
	}
}

func TestLoadTextSequence_MusicReportsMP3AndWAVWhenMissing(ts *testing.T) {
	seq := `
@music meditation audio/meditation

alpha
  music meditation amplitude 20

00:00:00 alpha
00:00:01 alpha
`
	path := writeSeqFile(ts, seq)

	_, err := loadTextSequenceFile(ts, path)
	if err == nil {
		ts.Fatalf("expected missing music error")
	}

	if !strings.Contains(err.Error(), "audio/meditation.mp3") || !strings.Contains(err.Error(), "audio/meditation.wav") {
		ts.Fatalf("expected error to mention both attempted files, got: %v", err)
	}
}

func TestLoadTextSequence_MusicPreservesRemoteURL(ts *testing.T) {
	seq := `
@music meditation https://example.com/audio/meditation.mp3

alpha
  music meditation amplitude 20

00:00:00 alpha
00:00:01 alpha
`
	path := writeSeqFile(ts, seq)

	result, err := loadTextSequenceFile(ts, path)
	if err != nil {
		ts.Fatalf("LoadTextSequence error: %v", err)
	}

	want := "https://example.com/audio/meditation.mp3"
	if result.Options.Music["meditation"] != want {
		ts.Fatalf("expected music URL %q, got %q", want, result.Options.Music["meditation"])
	}
}

func TestLoadTextSequence_Success_TrackOverrideFromTemplate(ts *testing.T) {
	seq := `
base as template
  waveform sine tone 300 binaural 10 amplitude 20

alpha from base
  track 1 tone +50
  track 1 binaural +2
  track 1 waveform square
  track 1 amplitude +5

00:00:00 alpha
00:01:00 alpha
`
	path := writeSeqFile(ts, seq)

	result, err := loadTextSequenceFile(ts, path)
	if err != nil {
		ts.Fatalf("LoadTextSequence error: %v", err)
	}

	track := result.Periods[0].TrackStart[0]
	if track.Type != t.TrackBinauralBeat {
		ts.Fatalf("expected binaural track, got %v", track.Type)
	}
	if track.Carrier != 350 {
		ts.Fatalf("expected carrier 350, got %v", track.Carrier)
	}
	if track.Resonance != 12 {
		ts.Fatalf("expected resonance 12, got %v", track.Resonance)
	}
	if track.Waveform != t.WaveformSquare {
		ts.Fatalf("expected waveform square, got %v", track.Waveform)
	}
	if track.Amplitude != t.AmplitudePercentToRaw(25) {
		ts.Fatalf("expected amplitude 25%%, got %v", track.Amplitude)
	}
	if result.Periods[0].TrackEnd[0] != track {
		ts.Fatalf("expected track end to match track start after override")
	}
}

func TestLoadTextSequence_CustomWaveformAcrossSupportedTracks(ts *testing.T) {
	seq := `
@waveform softpulse 0 0 20 60 100 60 20 0
@ambiance rain https://example.com/rain.wav
@music meditation https://example.com/meditation.mp3

alpha
  waveform softpulse tone 200 amplitude 10
  waveform softpulse tone 210 binaural 8 amplitude 10
  waveform softpulse tone 220 monaural 8 amplitude 10
  waveform softpulse tone 230 isochronic 8 effect modulation 2 intensity 50 amplitude 10
  waveform softpulse ambiance rain effect pan 1 intensity 50 amplitude 10
  waveform softpulse music meditation effect modulation 2 intensity 50 amplitude 10

beta
  waveform softpulse tone 240 amplitude 10

00:00:00 alpha
00:00:01 beta
`
	path := writeSeqFile(ts, seq)

	result, err := loadTextSequenceFile(ts, path)
	if err != nil {
		ts.Fatalf("LoadTextSequence error: %v", err)
	}
	if len(result.Waveforms) != 1 || result.Waveforms[0].Name != "softpulse" {
		ts.Fatalf("unexpected waveform definitions: %+v", result.Waveforms)
	}
	if result.Waveforms[0].Points[0] != -1 || result.Waveforms[0].Points[4] != 1 {
		ts.Fatalf("unexpected normalized points: %v", result.Waveforms[0].Points)
	}

	wantTypes := []t.TrackType{
		t.TrackPureTone,
		t.TrackBinauralBeat,
		t.TrackMonauralBeat,
		t.TrackIsochronicBeat,
		t.TrackAmbiance,
		t.TrackMusic,
	}
	for index, wantType := range wantTypes {
		track := result.Presets[1].Track[index]
		if track.Type != wantType || track.Waveform != "softpulse" {
			ts.Fatalf("track %d did not preserve custom waveform: %+v", index+1, track)
		}
	}
	if result.Presets[2].Track[0].Waveform != "softpulse" {
		ts.Fatal("expected custom waveform reuse in second preset")
	}
}

func TestLoadTextSequence_CustomTransition(ts *testing.T) {
	seq := `
@transition soft-land 0 20 50 100

alpha
  tone 200 amplitude 10

beta
  tone 210 amplitude 10

00:00:00 alpha
00:00:01 beta soft-land 3
`
	result, err := loadTextSequenceFile(ts, writeSeqFile(ts, seq))
	if err != nil {
		ts.Fatalf("LoadTextSequence error: %v", err)
	}
	if len(result.Transitions) != 1 || result.Transitions[0].Name != "soft-land" {
		ts.Fatalf("unexpected transition definitions: %+v", result.Transitions)
	}
	period := result.Periods[1]
	if period.TransitionName != "soft-land" || period.Steps != 3 {
		ts.Fatalf("unexpected custom transition period: %+v", period)
	}
}

func TestLoadTextSequence_RejectsUnknownTransition(ts *testing.T) {
	seq := `
alpha
  tone 200 amplitude 10

beta
  tone 210 amplitude 10

00:00:00 alpha
00:00:01 beta missing
`
	_, err := loadTextSequenceFile(ts, writeSeqFile(ts, seq))
	if err == nil || !strings.Contains(err.Error(), `unknown transition "missing"`) {
		ts.Fatalf("expected unknown transition error, got %v", err)
	}
}

func TestLoadTextSequence_CustomWaveformOverride(ts *testing.T) {
	seq := `
@waveform pulse 0 100

base as template
  tone 200 binaural 8 amplitude 10

alpha from base
  track 1 waveform pulse

00:00:00 alpha
00:00:01 alpha
`
	path := writeSeqFile(ts, seq)

	result, err := loadTextSequenceFile(ts, path)
	if err != nil {
		ts.Fatalf("LoadTextSequence error: %v", err)
	}
	if result.Presets[2].Track[0].Waveform != "pulse" {
		ts.Fatalf("expected custom waveform override, got %q", result.Presets[2].Track[0].Waveform)
	}
}

func TestLoadTextSequence_RejectsUnknownWaveform(ts *testing.T) {
	seq := `
alpha
  waveform missing tone 200 amplitude 10

00:00:00 alpha
00:00:01 alpha
`
	path := writeSeqFile(ts, seq)
	_, err := loadTextSequenceFile(ts, path)
	if err == nil || !strings.Contains(err.Error(), `unknown waveform "missing"`) {
		ts.Fatalf("expected unknown waveform error, got %v", err)
	}
	diagnostic, ok := diag.As(err)
	if !ok || diagnostic.Span.Column != 12 || diagnostic.Span.EndColumn != 19 {
		ts.Fatalf("expected missing waveform span 12..19, got %#v", diagnostic)
	}
}

func TestLoadTextSequence_RejectsDuplicateWaveform(ts *testing.T) {
	seq := `
@waveform pulse 0 100
@waveform pulse 0 50 100

alpha
  tone 200 amplitude 10

00:00:00 alpha
00:00:01 alpha
`
	path := writeSeqFile(ts, seq)
	_, err := loadTextSequenceFile(ts, path)
	if err == nil || !strings.Contains(err.Error(), "duplicate waveform definition: pulse") {
		ts.Fatalf("expected duplicate waveform error, got %v", err)
	}
}

func TestLoadTextSequence_RejectsBuiltInWaveformDefinition(ts *testing.T) {
	seq := `
@waveform Triangle 0 100

alpha
  tone 200 amplitude 10

00:00:00 alpha
00:00:01 alpha
`
	path := writeSeqFile(ts, seq)
	_, err := loadTextSequenceFile(ts, path)
	if err == nil || !strings.Contains(err.Error(), "reserved for a built-in waveform") {
		ts.Fatalf("expected built-in waveform error, got %v", err)
	}
}

func TestLoadTextSequence_Error_TimelineBeforePreset(ts *testing.T) {
	seq := `
# Timeline first
00:00:00 alpha
`
	path := writeSeqFile(ts, seq)
	_, err := loadTextSequenceFile(ts, path)
	if err == nil {
		ts.Fatalf("expected error for timeline before preset")
	}
}

func TestLoadTextSequence_Error_PresetFromUnknownTemplate(ts *testing.T) {
	seq := `
alpha from base-template
  tone 100 binaural 1 amplitude 1
00:00:00 alpha
`
	path := writeSeqFile(ts, seq)
	_, err := loadTextSequenceFile(ts, path)
	if err == nil {
		ts.Fatalf("expected error for unknown inherited preset")
	}
	if !strings.Contains(err.Error(), "unknown preset to inherit from") {
		ts.Fatalf("unexpected error: %v", err)
	}
}

func TestLoadTextSequence_Error_PresetFromNonTemplate(ts *testing.T) {
	seq := `
base
  tone 100 binaural 1 amplitude 1

alpha from base
  track 1 amplitude 10
00:00:00 base
`
	path := writeSeqFile(ts, seq)
	_, err := loadTextSequenceFile(ts, path)
	if err == nil {
		ts.Fatalf("expected error for non-template inheritance")
	}
	if !strings.Contains(err.Error(), "can only inherit from a template preset") {
		ts.Fatalf("unexpected error: %v", err)
	}
}

func TestLoadTextSequence_Error_OptionsAfterPreset(ts *testing.T) {
	seq := `
alpha
  tone 100 binaural 1 amplitude 1
@volume 80
`
	path := writeSeqFile(ts, seq)
	_, err := loadTextSequenceFile(ts, path)
	if err == nil {
		ts.Fatalf("expected error for options after preset")
	}
}

func TestLoadTextSequence_Error_FirstTimelineNotZero(ts *testing.T) {
	seq := `
alpha
  tone 100 binaural 1 amplitude 1
00:00:15 alpha
00:01:00 alpha
`
	path := writeSeqFile(ts, seq)
	_, err := loadTextSequenceFile(ts, path)
	if err == nil {
		ts.Fatalf("expected error for first timeline not 00:00:00")
	}
}

func TestLoadTextSequence_Error_TimelinePresetNotFound(ts *testing.T) {
	seq := `
alpha
  tone 100 binaural 1 amplitude 1
00:00:00 beta
`
	path := writeSeqFile(ts, seq)
	_, err := loadTextSequenceFile(ts, path)
	if err == nil {
		ts.Fatalf("expected error for missing timeline preset")
	}
	if !strings.Contains(err.Error(), "preset \"beta\" not found") {
		ts.Fatalf("unexpected error: %v", err)
	}
}

func TestLoadTextSequence_Error_TimelineTemplatePreset(ts *testing.T) {
	seq := `
base as template
  tone 100 binaural 1 amplitude 1
00:00:00 base
`
	path := writeSeqFile(ts, seq)
	_, err := loadTextSequenceFile(ts, path)
	if err == nil {
		ts.Fatalf("expected error for template preset in timeline")
	}
	if !strings.Contains(err.Error(), "cannot use template preset") {
		ts.Fatalf("unexpected error: %v", err)
	}
}

func TestLoadTextSequence_Error_AmbiancePathWithExtension(ts *testing.T) {
	seq := `
@ambiance rain audio/river.wav
alpha
  ambiance rain amplitude 10
00:00:00 alpha
00:01:00 alpha
`
	path := writeSeqFile(ts, seq)
	_, err := loadTextSequenceFile(ts, path)
	if err == nil {
		ts.Fatalf("expected error for ambiance path with extension")
	}
	if !strings.Contains(err.Error(), "ambiance local path must not include file extension") {
		ts.Fatalf("unexpected error: %v", err)
	}
}

func TestLoadTextSequence_Error_MusicPathWithExtension(ts *testing.T) {
	seq := `
@music meditation audio/meditation.mp3
alpha
  music meditation amplitude 10
00:00:00 alpha
00:01:00 alpha
`
	path := writeSeqFile(ts, seq)
	_, err := loadTextSequenceFile(ts, path)
	if err == nil {
		ts.Fatalf("expected error for music path with extension")
	}
	if !strings.Contains(err.Error(), "music local path must not include file extension") {
		ts.Fatalf("unexpected error: %v", err)
	}
}

func TestLoadTextSequence_Error_ExtendsPathWithExtension(ts *testing.T) {
	seq := `
@extends shared/base.spsc
`
	path := writeSeqFile(ts, seq)
	_, err := loadTextSequenceFile(ts, path)
	if err == nil {
		ts.Fatalf("expected error for extends path with extension")
	}
	if !strings.Contains(err.Error(), "extends local path must not include file extension") {
		ts.Fatalf("unexpected error: %v", err)
	}
}

func TestLoadTextSequence_Error_AbsoluteAmbiancePathRejected(ts *testing.T) {
	seq := `
@ambiance rain /tmp/river
alpha
  ambiance rain amplitude 10
00:00:00 alpha
00:01:00 alpha
`
	path := writeSeqFile(ts, seq)
	_, err := loadTextSequenceFile(ts, path)
	if err == nil {
		ts.Fatalf("expected error for absolute ambiance path")
	}
	if !strings.Contains(err.Error(), "absolute paths are not allowed") {
		ts.Fatalf("unexpected error: %v", err)
	}
}

func TestLoadTextSequence_Error_OverlappingTimeline(ts *testing.T) {
	seq := `
alpha
  tone 100 binaural 1 amplitude 1
00:00:00 alpha
00:01:00 alpha
00:00:30 alpha
`
	path := writeSeqFile(ts, seq)
	_, err := loadTextSequenceFile(ts, path)
	if err == nil {
		ts.Fatalf("expected error for overlapping timeline")
	}
}

func TestLoadTextSequence_AutomaticCrossfadeDoesNotInsertPeriods(ts *testing.T) {
	seq := `
alpha
  tone 200 binaural 8 amplitude 20

beta
  noise pink amplitude 15
  tone 220 isochronic 6 amplitude 25

00:00:00 alpha
00:01:00 beta
`
	path := writeSeqFile(ts, seq)

	result, err := loadTextSequenceFile(ts, path)
	if err != nil {
		ts.Fatalf("LoadTextSequence error: %v", err)
	}
	if len(result.Periods) != 2 {
		ts.Fatalf("expected declared period count to remain 2, got %d", len(result.Periods))
	}
	if !result.Periods[0].CrossfadeOut[0].Active {
		ts.Fatalf("expected alpha track to fade out on channel 1")
	}
	if !result.Periods[1].CrossfadeIn[0].Active {
		ts.Fatalf("expected beta noise track to fade in on channel 1")
	}
	if !result.Periods[1].CrossfadeIn[1].Active {
		ts.Fatalf("expected beta tone track to fade in on channel 2")
	}
}

func TestLoadTextSequence_Error_StepsExceedDurationLimit(ts *testing.T) {
	seq := `
alpha
  tone 100 binaural 1 amplitude 1
beta
  tone 120 binaural 4 amplitude 2
00:00:00 alpha steady 3
00:00:30 beta
`
	path := writeSeqFile(ts, seq)
	_, err := loadTextSequenceFile(ts, path)
	if err == nil {
		ts.Fatalf("expected error for steps above duration limit")
	}
	if !strings.Contains(err.Error(), "uses 3 steps") {
		ts.Fatalf("expected steps validation error, got %v", err)
	}
}

func TestLoadTextSequence_Error_BackgroundWithoutFile(ts *testing.T) {
	seq := `
alpha
  background amplitude 10
`
	path := writeSeqFile(ts, seq)
	_, err := loadTextSequenceFile(ts, path)
	if err == nil {
		ts.Fatalf("expected error for background track without background option")
	}
}

func TestLoadTextSequence_TrackDiagnosticIncludesSource(ts *testing.T) {
	seq := `
alpha
  tone 300 binaual 10 amplitude 20
00:00:00 alpha
00:01:00 alpha
`
	path := writeSeqFile(ts, seq)

	_, err := loadTextSequenceFile(ts, path)
	if err == nil {
		ts.Fatal("expected parse error")
	}

	diagnostic, ok := diag.As(err)
	if !ok {
		ts.Fatalf("expected diag.Diagnostic, got %T", err)
	}
	if diagnostic.Span.File != path {
		ts.Fatalf("expected source file %q, got %q", path, diagnostic.Span.File)
	}
	if diagnostic.Span.Line != 2 {
		ts.Fatalf("expected source line 2, got %d", diagnostic.Span.Line)
	}
	if diagnostic.Span.Column != 12 || diagnostic.Span.EndColumn != 19 {
		ts.Fatalf("expected typo at 12..19, got %d..%d", diagnostic.Span.Column, diagnostic.Span.EndColumn)
	}
	if diagnostic.Suggestion != "did you mean \"binaural\"?" {
		ts.Fatalf("expected typo suggestion, got %q", diagnostic.Suggestion)
	}
}

func TestLoadTextSequence_Error_DuplicatePreset(ts *testing.T) {
	seq := `
alpha
alpha
`
	path := writeSeqFile(ts, seq)
	_, err := loadTextSequenceFile(ts, path)
	if err == nil {
		ts.Fatalf("expected error for duplicate preset")
	}
}

func TestLoadTextSequence_SupportsMoreThan32Presets(ts *testing.T) {
	const presetCount = 64
	path := writeSeqFile(ts, sequenceWithPresetCount(presetCount))
	loaded, err := loadTextSequenceFile(ts, path)
	if err != nil {
		ts.Fatalf("LoadTextSequence with %d presets: %v", presetCount, err)
	}
	if got := len(loaded.Presets); got != presetCount+1 {
		ts.Fatalf("preset count = %d, want %d including built-in silence", got, presetCount+1)
	}
	if loaded.Presets[1].String() != "preset-0" || loaded.Presets[presetCount].String() != fmt.Sprintf("preset-%d", presetCount-1) {
		ts.Fatalf("preset order was not preserved: first=%q last=%q", loaded.Presets[1].String(), loaded.Presets[presetCount].String())
	}
}

func TestLoadTextSequence_TextSizeLimit(ts *testing.T) {
	content := sequenceContentAtSize(t.MaxTextFileSize)
	if _, err := LoadTextSequence(content, "boundary.spsq", ts.TempDir()); err != nil {
		ts.Fatalf("LoadTextSequence at the 1 MiB limit: %v", err)
	}

	content = append(content, 'x')
	if _, err := LoadTextSequence(content, "oversized.spsq", ts.TempDir()); err == nil || !strings.Contains(err.Error(), "1 MiB size limit") {
		ts.Fatalf("LoadTextSequence error = %v, want 1 MiB size limit", err)
	}
}

func TestLoadTextSequence_ExtendsSupportsMoreThan32Presets(ts *testing.T) {
	dir := ts.TempDir()
	writeRelFile(ts, dir, "many.spsc", sequencePresetDefinitions(64))
	path := writeRelFile(ts, dir, "sequence.spsq", `
@extends many

# Timeline
00:00:00 preset-0
00:00:01 preset-63
`)

	loaded, err := loadTextSequenceFile(ts, path)
	if err != nil {
		ts.Fatalf("LoadTextSequence with imported presets: %v", err)
	}
	if got := len(loaded.Presets); got != 65 {
		ts.Fatalf("preset count = %d, want 65 including built-in silence", got)
	}
}

func TestLoadTextSequence_ExtendsRejectsCaseInsensitivePresetCollisions(ts *testing.T) {
	tests := []struct {
		name    string
		imports string
		local   string
		files   map[string]string
	}{
		{
			name:    "sequence and import",
			imports: "@extends first\n",
			local:   "alpha\n  tone 220 amplitude 10\n",
			files: map[string]string{
				"first.spsc": "Alpha\n  tone 220 amplitude 10\n",
			},
		},
		{
			name:    "two imports",
			imports: "@extends first\n@extends second\n",
			files: map[string]string{
				"first.spsc":  "Alpha\n  tone 220 amplitude 10\n",
				"second.spsc": "alpha\n  tone 220 amplitude 10\n",
			},
		},
	}

	for _, test := range tests {
		ts.Run(test.name, func(ts *testing.T) {
			dir := ts.TempDir()
			for name, content := range test.files {
				writeRelFile(ts, dir, name, content)
			}
			content := test.imports + test.local + "\n# Timeline\n00:00:00 alpha\n00:00:01 alpha\n"
			path := writeRelFile(ts, dir, "sequence.spsq", content)
			if _, err := loadTextSequenceFile(ts, path); err == nil || !strings.Contains(err.Error(), "duplicate preset definition") {
				ts.Fatalf("LoadTextSequence error = %v, want duplicate preset definition", err)
			}
		})
	}
}

func TestLoadTextSequence_ExtendsAggregateSizeLimit(ts *testing.T) {
	dir := ts.TempDir()
	importContent := []byte("base\n  tone 220 amplitude 10\n#" + strings.Repeat("x", 550*1024))
	writeRelBytes(ts, dir, "first.spsc", importContent)
	writeRelBytes(ts, dir, "second.spsc", importContent)
	path := writeRelFile(ts, dir, "sequence.spsq", `
@extends first
@extends second

# Timeline
00:00:00 base
00:00:01 base
`)

	if _, err := loadTextSequenceFile(ts, path); err == nil || !strings.Contains(err.Error(), "maximum size") {
		ts.Fatalf("LoadTextSequence error = %v, want aggregate import size error", err)
	}
}

func TestLoadTextSequence_ExtendsCountsSequenceInAggregateSize(ts *testing.T) {
	dir := ts.TempDir()
	writeRelFile(ts, dir, "small.spsc", "external\n  tone 220 amplitude 10\n"+strings.Repeat("#", 300))
	base := []byte("@extends small\n" + sequenceWithPresetCount(2))
	path := writeRelBytes(ts, dir, "sequence.spsq", textContentAtSize(base, t.MaxTextFileSize-100))

	if _, err := loadTextSequenceFile(ts, path); err == nil || !strings.Contains(err.Error(), "maximum size") {
		ts.Fatalf("LoadTextSequence error = %v, want sequence and import aggregate size error", err)
	}
}

func TestLoadTextSequence_CountsRepeatedImportOnlyOnce(ts *testing.T) {
	dir := ts.TempDir()
	writeRelFile(ts, dir, "shared.spsc", "shared\n  tone 220 amplitude 10\n"+strings.Repeat("#", 650*1024))
	path := writeRelFile(ts, dir, "sequence.spsq", `
@extends shared
@extends shared

# Timeline
00:00:00 shared
00:00:01 shared
`)

	loaded, err := loadTextSequenceFile(ts, path)
	if err != nil {
		ts.Fatalf("LoadTextSequence with repeated import: %v", err)
	}
	if got := len(loaded.Presets); got != 2 {
		ts.Fatalf("preset count = %d, want built-in silence and one unique import", got)
	}
}

func sequenceWithPresetCount(count int) string {
	return sequencePresetDefinitions(count) + fmt.Sprintf("\n# Timeline\n00:00:00 preset-0\n00:00:01 preset-%d\n", count-1)
}

func sequencePresetDefinitions(count int) string {
	var content strings.Builder
	for index := 0; index < count; index++ {
		fmt.Fprintf(&content, "preset-%d\n  tone 220 amplitude 10\n", index)
	}
	return content.String()
}

func sequenceContentAtSize(size int) []byte {
	return textContentAtSize([]byte(sequenceWithPresetCount(2)), size)
}

func textContentAtSize(content []byte, size int) []byte {
	remaining := size - len(content)
	if remaining < 0 {
		panic("base text exceeds requested size")
	}
	for remaining > 32*1024 {
		content = append(content, '#')
		content = append(content, strings.Repeat("x", 32*1024-2)...)
		content = append(content, '\n')
		remaining -= 32 * 1024
	}
	if remaining > 0 {
		if remaining == 1 {
			content = append(content, '\n')
		} else {
			content = append(content, '#')
			content = append(content, strings.Repeat("x", remaining-1)...)
		}
	}
	return content
}

func BenchmarkLoadTextSequencePresetCounts(b *testing.B) {
	for _, presetCount := range []int{8, 16, 30, 32, 256, 2048} {
		content := []byte(sequenceWithPresetCount(presetCount))
		b.Run(fmt.Sprintf("presets_%d", presetCount), func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(content)))
			for range b.N {
				if _, err := LoadTextSequence(content, "benchmark.spsq", "."); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func TestLoadTextSequence_Comments(ts *testing.T) {
	seq := `
## This is a comment on at the top

# Presets
alpha
  tone 100 binaural 1 amplitude 1

## Another comment line

# Timeline
00:00:00 alpha
##Another comment line in between
00:01:00 alpha
`
	path := writeSeqFile(ts, seq)
	result, err := loadTextSequenceFile(ts, path)
	if err != nil {
		ts.Fatalf("LoadTextSequence with comments error: %v", err)
	}

	cmms := result.Comments
	if cmms == nil || len(cmms) != 3 {
		ts.Fatalf("expected 2 comment blocks, got %d", len(cmms))
	}
	if cmms[0] != "This is a comment on at the top" {
		ts.Fatalf("unexpected first comment block: %q", cmms[0])
	}
	if cmms[1] != "Another comment line" {
		ts.Fatalf("unexpected second comment block: %q", cmms[1])
	}
	if cmms[2] != "Another comment line in between" {
		ts.Fatalf("unexpected third comment block: %q", cmms[2])
	}
}

func TestLoadTextSequence_Error_PresetEmpty(ts *testing.T) {
	seq := `
alpha
00:00:00 alpha
00:01:00 alpha
`
	path := writeSeqFile(ts, seq)
	_, err := loadTextSequenceFile(ts, path)
	if err == nil {
		ts.Fatalf("expected error for empty preset")
	}
}

func TestLoadTextSequence_Error_MultipleBackgrounds(ts *testing.T) {
	wd, _ := os.Getwd()
	bg := filepath.Join(wd, "testdata", "noise.wav")
	if _, err := os.Stat(bg); err != nil {
		ts.Fatalf("missing test bg file: %v", err)
	}
	seq := `
@background testdata/noise.wav
alpha
  background amplitude 20
  background amplitude 30
00:00:00 alpha
00:01:00 alpha
`
	path := writeSeqFile(ts, seq)
	_, err := loadTextSequenceFile(ts, path)
	if err == nil {
		ts.Fatalf("expected error for multiple background tracks in a preset")
	}
}

func TestLoadTextSequence_Error_AtLeastTwoPeriods(ts *testing.T) {
	seq := `
alpha
  tone 100 binaural 1 amplitude 1
00:00:00 alpha
`
	path := writeSeqFile(ts, seq)
	_, err := loadTextSequenceFile(ts, path)
	if err == nil {
		ts.Fatalf("expected error for less than two periods")
	}
}

func TestLoadTextSequence_LoadsExternalPresetViaExtends(ts *testing.T) {
	dir := ts.TempDir()

	presetRel := "external-presets.spsc"
	presetPath := filepath.Join(dir, presetRel)
	presetContent := `
# Presets
preparation
  noise pink amplitude 50
  tone 300 binaural 10 amplitude 10
`
	if err := os.WriteFile(presetPath, []byte(presetContent+"\n"), 0o600); err != nil {
		ts.Fatalf("write external presets: %v", err)
	}

	seqContent := "# Options\n@extends external-presets\n\n# Timeline\n00:00:00 preparation\n00:01:00 preparation\n"
	seqPath := filepath.Join(dir, "seq.spsq")
	if err := os.WriteFile(seqPath, []byte(strings.TrimSpace(seqContent)+"\n"), 0o600); err != nil {
		ts.Fatalf("write temp sequence: %v", err)
	}

	result, err := loadTextSequenceFile(ts, seqPath)
	if err != nil {
		ts.Fatalf("LoadTextSequence with external extends error: %v", err)
	}

	if len(result.Periods) != 2 {
		ts.Fatalf("expected 2 periods, got %d", len(result.Periods))
	}

	wantNoise := t.Track{
		Type:      t.TrackPinkNoise,
		Amplitude: t.AmplitudePercentToRaw(50),
		Waveform:  t.WaveformSine,
	}
	wantTone := t.Track{
		Type:      t.TrackBinauralBeat,
		Carrier:   300,
		Resonance: 10,
		Amplitude: t.AmplitudePercentToRaw(10),
		Waveform:  t.WaveformSine,
	}

	if !hasTrack(result.Periods[0].TrackStart, wantNoise) || !hasTrack(result.Periods[0].TrackStart, wantTone) {
		ts.Fatalf("missing preparation tracks in period[0]: %+v", result.Periods[0].TrackStart)
	}
	if !hasTrack(result.Periods[1].TrackStart, wantNoise) || !hasTrack(result.Periods[1].TrackStart, wantTone) {
		ts.Fatalf("missing preparation tracks in period[1]: %+v", result.Periods[1].TrackStart)
	}
}

func TestLoadTextSequence_ExtendsOverrideOptionsByOrder(ts *testing.T) {
	dir := ts.TempDir()

	writeRelFile(ts, dir, "config/base.spsc", `
@samplerate 44100

alpha
  tone 100 binaural 1 amplitude 1
`)

	writeRelFile(ts, dir, "config/override.spsc", `
@samplerate 48000
`)

	seqPath := writeRelFile(ts, dir, "seq.spsq", `
@extends config/base
@extends config/override

00:00:00 alpha
00:01:00 alpha
`)

	result, err := loadTextSequenceFile(ts, seqPath)
	if err != nil {
		ts.Fatalf("LoadTextSequence with ordered extends error: %v", err)
	}

	if result.Options.SampleRate != 48000 {
		ts.Fatalf("expected SampleRate=48000 after ordered extends override, got %d", result.Options.SampleRate)
	}
}

func TestLoadTextSequence_MergesAmbianceFromExtendsAndMainFile(ts *testing.T) {
	dir := ts.TempDir()

	writeRelFile(ts, dir, "packs/forest.spsc", `
@ambiance forest audio/forest

alpha
  ambiance forest amplitude 20
`)

	writeRelFile(ts, dir, "packs/river.spsc", `
@ambiance river audio/river
`)
	writeRelBytes(ts, dir, "packs/audio/forest.wav", nil)
	writeRelBytes(ts, dir, "packs/audio/river.wav", nil)
	writeRelBytes(ts, dir, "audio/wind.wav", nil)

	seqPath := writeRelFile(ts, dir, "seq.spsq", `
@extends packs/forest
@extends packs/river
@ambiance wind audio/wind

00:00:00 alpha
00:01:00 alpha
`)

	result, err := loadTextSequenceFile(ts, seqPath)
	if err != nil {
		ts.Fatalf("LoadTextSequence with merged ambiance error: %v", err)
	}

	want := map[string]string{
		"forest": filepath.Join(dir, "packs", "audio", "forest.wav"),
		"river":  filepath.Join(dir, "packs", "audio", "river.wav"),
		"wind":   filepath.Join(dir, "audio", "wind.wav"),
	}

	if len(result.Options.Ambiance) != len(want) {
		ts.Fatalf("expected %d ambiance entries, got %d: %+v", len(want), len(result.Options.Ambiance), result.Options.Ambiance)
	}

	for name, path := range want {
		if result.Options.Ambiance[name] != path {
			ts.Fatalf("expected ambiance %q to resolve to %q, got %q", name, path, result.Options.Ambiance[name])
		}
	}
}

func TestIsochronicModeInheritanceAndFades(ts *testing.T) {
	result, err := loadTextSequenceFile(ts, writeSeqFile(ts, "base as template\n  tone 220 isochronic short 10 amplitude 10\nfocus from base\n  track 1 isochronic +2\n00:00:00 silence\n00:00:05 focus\n00:00:10 silence\n"))
	if err != nil {
		ts.Fatal(err)
	}
	for _, track := range []t.Track{result.Periods[0].TrackStart[0], result.Periods[1].TrackStart[0], result.Periods[1].TrackEnd[0]} {
		if track.IsochronicMode() != t.IsochronicShort {
			ts.Fatal("fade or inheritance lost mode")
		}
	}
	if result.Periods[1].TrackStart[0].Resonance != 12 {
		ts.Fatal("override lost")
	}
}

func TestWideIsochronicInheritanceAndFades(ts *testing.T) {
	result, err := loadTextSequenceFile(ts, writeSeqFile(ts, "base as template\n  tone 220 isochronic wide 10 amplitude 10\nfocus from base\n  track 1 isochronic +2\n00:00:00 silence\n00:00:05 focus\n00:00:10 silence\n"))
	if err != nil {
		ts.Fatal(err)
	}
	for _, track := range []t.Track{result.Periods[0].TrackStart[0], result.Periods[1].TrackStart[0], result.Periods[1].TrackEnd[0]} {
		if track.IsochronicMode() != t.IsochronicWide {
			ts.Fatal("mode lost")
		}
	}
}
