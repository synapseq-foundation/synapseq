// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package external

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	synapseq "github.com/synapseq-foundation/synapseq/v4/core"
)

// FFmpeg represents the ffmpeg external tool
type FFmpeg struct{ baseUtility }

// NewFFmpeg creates a new FFmpeg instance with given ffmpeg path
func NewFFmpeg(ffmpegPath string) (*FFmpeg, error) {
	if ffmpegPath == "" {
		ffmpegPath = "ffmpeg"
	}

	util, err := newUtility(ffmpegPath)
	if err != nil {
		return nil, err
	}

	return &FFmpeg{baseUtility: *util}, nil
}

// NewFFmpegUnsafe creates an FFmpeg instance without validating the path.
// Useful for documentation examples and testing environments.
func NewFFmpegUnsafe(path string) *FFmpeg {
	if path == "" {
		path = "ffmpeg"
	}
	return &FFmpeg{baseUtility: baseUtility{path: path}}
}

// Convert encodes streaming PCM into the output format inferred from the file
// extension. The context controls the external process and cancels conversion
// when done. The destination is replaced only after a successful conversion.
func (fm *FFmpeg) Convert(ctx context.Context, loadedCtx *synapseq.LoadedContext, outputFile string) error {
	if ctx == nil {
		return fmt.Errorf("conversion context cannot be nil")
	}
	if loadedCtx == nil {
		return fmt.Errorf("loaded context cannot be nil")
	}

	if outputFile == "" {
		return fmt.Errorf("output file cannot be empty")
	}

	format, err := outputFormatFromFileName(outputFile)
	if err != nil {
		return err
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	temporaryFile, err := createTemporaryOutput(outputFile)
	if err != nil {
		return err
	}
	defer os.Remove(temporaryFile)

	args := buildConvertArgs(loadedCtx.SampleRate(), temporaryFile, format)
	ffmpeg := fm.commandContext(ctx, args...)
	if err := startPipeCmd(ctx, ffmpeg, loadedCtx); err != nil {
		return err
	}

	if err := replaceOutputFile(temporaryFile, outputFile); err != nil {
		return fmt.Errorf("failed to publish converted MP3: %w", err)
	}
	return nil
}

func createTemporaryOutput(outputFile string) (string, error) {
	directory := filepath.Dir(outputFile)
	baseName := strings.TrimSuffix(filepath.Base(outputFile), filepath.Ext(outputFile))
	temporary, err := os.CreateTemp(directory, "."+baseName+"-*.mp3")
	if err != nil {
		return "", fmt.Errorf("failed to create temporary MP3 output: %w", err)
	}
	path := temporary.Name()
	if err := temporary.Close(); err != nil {
		os.Remove(path)
		return "", fmt.Errorf("failed to close temporary MP3 output: %w", err)
	}
	if err := os.Remove(path); err != nil {
		return "", fmt.Errorf("failed to prepare temporary MP3 output: %w", err)
	}
	return path, nil
}

var outputCommitMu sync.Mutex

func replaceOutputFile(temporaryFile, outputFile string) error {
	outputCommitMu.Lock()
	defer outputCommitMu.Unlock()

	if err := os.Rename(temporaryFile, outputFile); err == nil {
		return nil
	} else {
		info, statErr := os.Lstat(outputFile)
		if statErr != nil {
			return err
		}
		if info.IsDir() {
			return fmt.Errorf("destination %q is a directory: %w", outputFile, err)
		}
	}

	backup, err := os.CreateTemp(filepath.Dir(outputFile), ".synapseq-output-backup-*")
	if err != nil {
		return fmt.Errorf("could not prepare destination backup: %w", err)
	}
	backupPath := backup.Name()
	if err := backup.Close(); err != nil {
		os.Remove(backupPath)
		return fmt.Errorf("could not close destination backup: %w", err)
	}
	if err := os.Remove(backupPath); err != nil {
		return fmt.Errorf("could not prepare destination backup: %w", err)
	}

	if err := os.Rename(outputFile, backupPath); err != nil {
		return fmt.Errorf("could not move existing destination to backup: %w", err)
	}
	if err := os.Rename(temporaryFile, outputFile); err != nil {
		restoreErr := os.Rename(backupPath, outputFile)
		if restoreErr != nil {
			return errors.Join(
				fmt.Errorf("could not publish converted MP3: %w", err),
				fmt.Errorf("could not restore previous destination from %q: %w", backupPath, restoreErr),
			)
		}
		return fmt.Errorf("could not publish converted MP3: %w", err)
	}

	if err := os.Remove(backupPath); err != nil {
		return fmt.Errorf("MP3 was published but previous destination backup %q could not be removed: %w", backupPath, err)
	}
	return nil
}

func outputFormatFromFileName(outputFile string) (string, error) {
	extension := strings.ToLower(filepath.Ext(outputFile))
	if extension == "" {
		return "", fmt.Errorf("output file must include an extension to determine format")
	}

	switch extension {
	case ".mp3":
		return "mp3", nil
	default:
		return "", fmt.Errorf("unsupported output format: %s", extension)
	}
}

func buildConvertArgs(sampleRate int, outputFile, format string) []string {
	args := []string{
		"-n",
		"-hide_banner",
		"-loglevel", "error",
		"-f", "s16le",
		"-ch_layout", "stereo",
		"-ar", strconv.Itoa(sampleRate),
		"-i", "pipe:0",
	}

	switch format {
	case "mp3":
		args = append(args, []string{
			"-c:a", "libmp3lame",
			"-b:a", "320k",
			"-f", "mp3",
		}...)
	}

	args = append(args, []string{
		"-vn",
		outputFile,
	}...)

	return args
}
