// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package resource

import (
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

// IsRemoteFile checks if the given file path is a remote URL.
func IsRemoteFile(filePath string) bool {
	return strings.HasPrefix(filePath, "http://") || strings.HasPrefix(filePath, "https://")
}

// GetFile retrieves a file from a local path or URL based on the specified type.
func GetFile(filePath string, typ t.FileFormat) ([]byte, error) {
	maxSize := int64(0)
	switch typ {
	case t.FormatText:
		maxSize = t.MaxTextFileSize
	case t.FormatAmbiance:
		maxSize = t.MaxAmbianceFileSize
	}

	if maxSize == 0 {
		return nil, fmt.Errorf("unsupported file type: %s", typ.String())
	}
	if typ == t.FormatText {
		return GetTextFileWithLimit(filePath, maxSize)
	}

	switch {
	case filePath == "-":
		data, err := readFile(os.Stdin, maxSize)
		if err != nil {
			return nil, fmt.Errorf("error reading from stdin: %v", err)
		}
		return data, nil
	case IsRemoteFile(filePath):
		return getRemoteFile(filePath, maxSize)
	default:
		file, err := os.Open(filePath)
		if err != nil {
			return nil, fmt.Errorf("error opening file: %v", err)
		}
		defer file.Close()

		data, err := readFile(file, maxSize)
		if err != nil {
			return nil, fmt.Errorf("error reading file: %v", err)
		}
		return data, nil
	}
}

// GetTextFileWithLimit retrieves text from a local path, stdin, or URL and rejects oversized input.
func GetTextFileWithLimit(filePath string, maxSize int64) ([]byte, error) {
	if maxSize < 0 {
		return nil, fmt.Errorf("text file size limit must not be negative")
	}

	switch {
	case filePath == "-":
		data, err := readTextFile(os.Stdin, maxSize)
		if err != nil {
			return nil, fmt.Errorf("error reading from stdin: %v", err)
		}
		return data, nil
	case IsRemoteFile(filePath):
		return getRemoteFile(filePath, maxSize)
	default:
		file, err := os.Open(filePath)
		if err != nil {
			return nil, fmt.Errorf("error opening file: %v", err)
		}
		defer file.Close()

		data, err := readTextFile(file, maxSize)
		if err != nil {
			return nil, fmt.Errorf("error reading file: %v", err)
		}
		return data, nil
	}
}

// GetAmbianceFile retrieves a WAV or MP3 ambiance file from a local path or URL.
func GetAmbianceFile(filePath string) ([]byte, t.AmbianceAudioFormat, error) {
	return getAudioFile(filePath, t.MaxAmbianceFileSize, "ambiance")
}

// GetMusicFile retrieves a WAV or MP3 music file from a local path or URL.
func GetMusicFile(filePath string) ([]byte, t.AmbianceAudioFormat, error) {
	return getAudioFile(filePath, t.MaxMusicFileSize, "music")
}

// GetClipFile retrieves a WAV or MP3 clip file from a local path or URL.
func GetClipFile(filePath string) ([]byte, t.AmbianceAudioFormat, error) {
	return getAudioFile(filePath, t.MaxClipFileSize, "clip")
}

func getAudioFile(filePath string, maxSize int64, sourceKind string) ([]byte, t.AmbianceAudioFormat, error) {
	if filePath == "-" {
		return nil, t.AmbianceAudioUnknown, fmt.Errorf("stdin (-) is not supported for %s audio", sourceKind)
	}

	if IsRemoteFile(filePath) {
		return getRemoteAudioFile(filePath, maxSize, sourceKind)
	}

	format, err := audioFormatFromPath(filePath, sourceKind)
	if err != nil {
		return nil, t.AmbianceAudioUnknown, err
	}

	file, err := os.Open(filePath)
	if err != nil {
		return nil, t.AmbianceAudioUnknown, fmt.Errorf("error opening file: %v", err)
	}
	defer file.Close()

	data, err := readFile(file, maxSize)
	if err != nil {
		return nil, t.AmbianceAudioUnknown, fmt.Errorf("error reading file: %v", err)
	}
	return data, format, nil
}

func audioFormatFromPath(filePath string, sourceKind string) (t.AmbianceAudioFormat, error) {
	ext := strings.ToLower(filepath.Ext(filePath))
	switch ext {
	case ".wav":
		return t.AmbianceAudioWAV, nil
	case ".mp3":
		return t.AmbianceAudioMP3, nil
	case "":
		return t.AmbianceAudioUnknown, nil
	default:
		return t.AmbianceAudioUnknown, fmt.Errorf("unsupported %s audio format %q", sourceKind, ext)
	}
}

func audioFormatFromMIME(contentType string, sourceKind string) (t.AmbianceAudioFormat, error) {
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		mediaType = strings.TrimSpace(strings.Split(contentType, ";")[0])
	}
	switch strings.ToLower(mediaType) {
	case "audio/wav", "audio/wave", "audio/x-wav", "audio/vnd.wave":
		return t.AmbianceAudioWAV, nil
	case "audio/mpeg", "audio/mp3", "audio/x-mpeg":
		return t.AmbianceAudioMP3, nil
	default:
		return t.AmbianceAudioUnknown, fmt.Errorf("unsupported %s audio MIME type %q", sourceKind, contentType)
	}
}

// CopyDir recursively copies a directory from src to dst.
// It preserves file permissions and structure.
func CopyDir(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		relPath, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}

		targetPath := filepath.Join(dst, relPath)
		if info.IsDir() {
			return os.MkdirAll(targetPath, info.Mode())
		}

		if err := copyFile(path, targetPath, info.Mode()); err != nil {
			return err
		}

		return nil
	})
}

func readFile(reader io.Reader, maxSize int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(reader, maxSize))
	if err != nil {
		return nil, err
	}
	return data, nil
}

func readTextFile(reader io.Reader, maxSize int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(reader, maxSize+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxSize {
		return nil, fmt.Errorf("text file exceeds maximum size of %d bytes", maxSize)
	}
	return data, nil
}

func copyFile(src, dst string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err = io.Copy(out, in); err != nil {
		return err
	}

	return out.Close()
}

func getRemoteFile(url string, maxSize int64) ([]byte, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("error fetching remote file: %w", err)
	}
	defer resp.Body.Close()
	if err := validateRemoteResponse(resp); err != nil {
		return nil, err
	}

	data, err := readTextFile(resp.Body, maxSize)
	if err != nil {
		return nil, fmt.Errorf("error reading remote file: %w", err)
	}

	return data, nil
}

func getRemoteAudioFile(rawURL string, maxSize int64, sourceKind string) ([]byte, t.AmbianceAudioFormat, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return nil, t.AmbianceAudioUnknown, fmt.Errorf("invalid remote %s URL: %v", sourceKind, err)
	}

	format, err := audioFormatFromPath(parsed.Path, sourceKind)
	if err != nil {
		return nil, t.AmbianceAudioUnknown, err
	}

	resp, err := http.Get(rawURL)
	if err != nil {
		return nil, t.AmbianceAudioUnknown, fmt.Errorf("error fetching remote file: %w", err)
	}
	defer resp.Body.Close()
	if err := validateRemoteResponse(resp); err != nil {
		return nil, t.AmbianceAudioUnknown, err
	}

	if format == t.AmbianceAudioUnknown {
		format, err = audioFormatFromMIME(resp.Header.Get("Content-Type"), sourceKind)
		if err != nil {
			return nil, t.AmbianceAudioUnknown, err
		}
	}

	data, err := readFile(resp.Body, maxSize)
	if err != nil {
		return nil, t.AmbianceAudioUnknown, fmt.Errorf("error reading remote file: %w", err)
	}

	return data, format, nil
}

func validateRemoteResponse(resp *http.Response) error {
	if resp.StatusCode >= http.StatusOK && resp.StatusCode < http.StatusMultipleChoices {
		return nil
	}

	return fmt.Errorf("remote server returned %s", resp.Status)
}
