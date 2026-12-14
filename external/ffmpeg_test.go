// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package external

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestOutputFormatFromFileName(ts *testing.T) {
	format, err := outputFormatFromFileName("output.mp3")
	if err != nil {
		ts.Fatalf("unexpected error resolving format: %v", err)
	}
	if format != "mp3" {
		ts.Fatalf("expected mp3 format, got %q", format)
	}
}

func TestOutputFormatFromFileNameRejectsMissingExtension(ts *testing.T) {
	format, err := outputFormatFromFileName("output")
	if err == nil {
		ts.Fatalf("expected missing extension to fail, got format %q", format)
	}
}

func TestOutputFormatFromFileNameRejectsUnsupportedExtension(ts *testing.T) {
	format, err := outputFormatFromFileName("output.wav")
	if err == nil {
		ts.Fatalf("expected unsupported extension to fail, got format %q", format)
	}
}

func TestBuildConvertArgs(ts *testing.T) {
	args := buildConvertArgs(44100, "output.mp3", "mp3")
	expected := []string{
		"-n",
		"-hide_banner",
		"-loglevel", "error",
		"-f", "s16le",
		"-ch_layout", "stereo",
		"-ar", "44100",
		"-i", "pipe:0",
		"-c:a", "libmp3lame",
		"-b:a", "320k",
		"-f", "mp3",
		"-vn",
		"output.mp3",
	}
	if !reflect.DeepEqual(args, expected) {
		ts.Fatalf("unexpected ffmpeg args:\nwant: %#v\n got: %#v", expected, args)
	}
}

func TestCreateTemporaryOutputUsesDestinationDirectoryAndMP3Extension(ts *testing.T) {
	destination := filepath.Join(ts.TempDir(), "output.mp3")
	temporary, err := createTemporaryOutput(destination)
	if err != nil {
		ts.Fatalf("createTemporaryOutput failed: %v", err)
	}
	if filepath.Dir(temporary) != filepath.Dir(destination) {
		ts.Fatalf("temporary output is outside destination directory: %q", temporary)
	}
	if filepath.Ext(temporary) != ".mp3" {
		ts.Fatalf("expected temporary output to keep .mp3 extension, got %q", temporary)
	}
	if _, err := os.Stat(temporary); !os.IsNotExist(err) {
		ts.Fatalf("expected temporary output path to be reserved but absent, stat error: %v", err)
	}
}

func TestReplaceOutputFileReplacesExistingDestination(ts *testing.T) {
	directory := ts.TempDir()
	destination := filepath.Join(directory, "output.mp3")
	temporary := filepath.Join(directory, "temporary.mp3")
	if err := os.WriteFile(destination, []byte("old"), 0644); err != nil {
		ts.Fatalf("write previous destination: %v", err)
	}
	if err := os.WriteFile(temporary, []byte("new"), 0644); err != nil {
		ts.Fatalf("write temporary output: %v", err)
	}

	if err := replaceOutputFile(temporary, destination); err != nil {
		ts.Fatalf("replaceOutputFile failed: %v", err)
	}

	got, err := os.ReadFile(destination)
	if err != nil {
		ts.Fatalf("read destination: %v", err)
	}
	if string(got) != "new" {
		ts.Fatalf("destination content = %q, want %q", got, "new")
	}
}

func TestReplaceOutputFileRestoresPreviousDestinationOnFailure(ts *testing.T) {
	directory := ts.TempDir()
	destination := filepath.Join(directory, "output.mp3")
	missingTemporary := filepath.Join(directory, "missing.mp3")
	if err := os.WriteFile(destination, []byte("old"), 0644); err != nil {
		ts.Fatalf("write previous destination: %v", err)
	}

	if err := replaceOutputFile(missingTemporary, destination); err == nil {
		ts.Fatal("expected publishing a missing temporary file to fail")
	}

	got, err := os.ReadFile(destination)
	if err != nil {
		ts.Fatalf("read restored destination: %v", err)
	}
	if string(got) != "old" {
		ts.Fatalf("destination content = %q after failed publish, want %q", got, "old")
	}
	entries, err := os.ReadDir(directory)
	if err != nil {
		ts.Fatalf("read destination directory: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != filepath.Base(destination) {
		ts.Fatalf("unexpected leftover files after failed publish: %#v", entries)
	}
}

func TestConvertFailurePreservesExistingDestination(ts *testing.T) {
	loaded := testLoadedContext(ts)
	directory := ts.TempDir()
	destination := filepath.Join(directory, "output.mp3")
	if err := os.WriteFile(destination, []byte("previous"), 0644); err != nil {
		ts.Fatalf("write previous destination: %v", err)
	}

	encoder := NewFFmpegUnsafe(filepath.Join(directory, "missing-ffmpeg"))
	err := encoder.Convert(context.Background(), loaded, destination)
	if err == nil {
		ts.Fatal("expected conversion with missing executable to fail")
	}
	got, readErr := os.ReadFile(destination)
	if readErr != nil {
		ts.Fatalf("read previous destination: %v", readErr)
	}
	if string(got) != "previous" {
		ts.Fatalf("destination content = %q after failed conversion, want %q", got, "previous")
	}
	entries, readErr := os.ReadDir(directory)
	if readErr != nil {
		ts.Fatalf("read destination directory: %v", readErr)
	}
	if len(entries) != 1 || entries[0].Name() != filepath.Base(destination) {
		ts.Fatalf("unexpected leftover files after failed conversion: %#v", entries)
	}
}

func TestConvertAlreadyCanceledPreservesExistingDestination(ts *testing.T) {
	loaded := testLoadedContext(ts)
	destination := filepath.Join(ts.TempDir(), "output.mp3")
	if err := os.WriteFile(destination, []byte("previous"), 0644); err != nil {
		ts.Fatalf("write previous destination: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := NewFFmpegUnsafe("missing-ffmpeg").Convert(ctx, loaded, destination)
	if !errors.Is(err, context.Canceled) {
		ts.Fatalf("expected cancellation error, got %v", err)
	}
	got, err := os.ReadFile(destination)
	if err != nil {
		ts.Fatalf("read previous destination: %v", err)
	}
	if string(got) != "previous" {
		ts.Fatalf("destination content = %q after cancellation, want %q", got, "previous")
	}
}
