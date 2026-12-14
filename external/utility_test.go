// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package external

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	synapseq "github.com/synapseq-foundation/synapseq/v4/core"
	"github.com/synapseq-foundation/synapseq/v4/internal/diag"
)

func TestPipeCommandHelper(ts *testing.T) {
	marker := os.Getenv("SYNAPSEQ_PIPE_HELPER_MARKER")
	if marker == "" {
		return
	}
	if err := os.WriteFile(marker, []byte("started"), 0600); err != nil {
		os.Exit(2)
	}
	time.Sleep(time.Hour)
	os.Exit(0)
}

func TestStartPipeCmdReturnsCancellation(ts *testing.T) {
	loaded := testLoadedContext(ts)

	marker := filepath.Join(ts.TempDir(), "helper-started")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestPipeCommandHelper$")
	cmd.Env = append(os.Environ(), "SYNAPSEQ_PIPE_HELPER_MARKER="+marker)

	done := make(chan error, 1)
	go func() {
		done <- startPipeCmd(ctx, cmd, loaded)
	}()

	deadline := time.After(5 * time.Second)
	for {
		if _, err := os.Stat(marker); err == nil {
			break
		}
		select {
		case err := <-done:
			ts.Fatalf("command exited before helper started: %v", err)
		case <-deadline:
			ts.Fatal("timed out waiting for helper process to start")
		case <-time.After(5 * time.Millisecond):
		}
	}

	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			ts.Fatalf("expected context cancellation error, got %v", err)
		}
	case <-time.After(5 * time.Second):
		ts.Fatal("timed out waiting for canceled command to stop")
	}
}

func TestStartPipeCmdReturnsDeadlineExceeded(ts *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	marker := filepath.Join(ts.TempDir(), "helper-started")
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestPipeCommandHelper$")
	cmd.Env = append(os.Environ(), "SYNAPSEQ_PIPE_HELPER_MARKER="+marker)

	err := startPipeCmd(ctx, cmd, testLoadedContext(ts))
	if !errors.Is(err, context.DeadlineExceeded) {
		ts.Fatalf("expected deadline exceeded error, got %v", err)
	}
}

func testLoadedContext(ts *testing.T) *synapseq.LoadedContext {
	ts.Helper()
	loaded, err := synapseq.NewAppContext().LoadContent("alpha\n  tone 100 binaural 1 amplitude 1\n00:00:00 alpha\n01:00:00 alpha\n")
	if err != nil {
		ts.Fatalf("LoadContent failed: %v", err)
	}
	return loaded
}

func TestStartPipeCmdRejectsNilContext(ts *testing.T) {
	err := startPipeCmd(nil, nil, nil)
	if err == nil || !strings.Contains(err.Error(), "context cannot be nil") {
		ts.Fatalf("unexpected error for nil context: %v", err)
	}
}

func TestUtilityPath_MissingCustomPathReturnsDiagnostic(ts *testing.T) {
	missing := filepath.Join(ts.TempDir(), "missing-utility")

	_, err := utilityPath(missing)
	if err == nil {
		ts.Fatalf("expected error for missing utility path")
	}

	diagnostic, ok := diag.As(err)
	if !ok {
		ts.Fatalf("expected diagnostic error, got %T: %v", err, err)
	}

	if !strings.Contains(diagnostic.Message, "external utility not found") {
		ts.Fatalf("unexpected diagnostic message: %q", diagnostic.Message)
	}
	if !strings.Contains(diagnostic.Hint, "install the utility") {
		ts.Fatalf("unexpected diagnostic hint: %q", diagnostic.Hint)
	}
}

func TestUtilityPath_NotExecutableReturnsDiagnostic(ts *testing.T) {
	path := filepath.Join(ts.TempDir(), "fake-tool")
	if err := os.WriteFile(path, []byte("#!/bin/sh\necho hi\n"), 0644); err != nil {
		ts.Fatalf("failed to create fake utility: %v", err)
	}

	_, err := utilityPath(path)
	if err == nil {
		ts.Fatalf("expected error for non-executable utility")
	}

	diagnostic, ok := diag.As(err)
	if !ok {
		ts.Fatalf("expected diagnostic error, got %T: %v", err, err)
	}

	if !strings.Contains(diagnostic.Message, "not executable") {
		ts.Fatalf("unexpected diagnostic message: %q", diagnostic.Message)
	}
	if !strings.Contains(diagnostic.Hint, "mark the file as executable") {
		ts.Fatalf("unexpected diagnostic hint: %q", diagnostic.Hint)
	}
}
