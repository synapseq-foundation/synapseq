// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package resource

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

func writeTempFile(ts *testing.T, name string, content []byte) string {
	ts.Helper()

	tmpDir := ts.TempDir()
	path := filepath.Join(tmpDir, name)

	if err := os.WriteFile(path, content, 0644); err != nil {
		ts.Fatalf("failed to write temp file: %v", err)
	}

	return path
}

func makeBigContent(lineLen, minBytes int) []byte {
	var buf bytes.Buffer
	line := strings.Repeat("x", lineLen) + "\n"

	for buf.Len() < minBytes {
		buf.WriteString(line)
	}

	return buf.Bytes()
}

func TestGetFile_LocalFile_Text(ts *testing.T) {
	content := []byte("line 1\nline 2\nline 3\n")
	path := writeTempFile(ts, "test.spsq", content)

	got, err := GetFile(path, t.FormatText)
	if err != nil {
		ts.Fatalf("GetFile() error: %v", err)
	}

	if !bytes.Equal(got, content) {
		ts.Errorf("expected %q, got %q", content, got)
	}
}

func TestGetFile_LocalFile_NotFound(ts *testing.T) {
	path := filepath.Join(ts.TempDir(), "missing.spsq")

	_, err := GetFile(path, t.FormatText)
	if err == nil {
		ts.Fatal("expected error for missing file, got nil")
	}

	if !strings.Contains(err.Error(), "error opening file") {
		ts.Errorf("unexpected error message: %v", err)
	}
}

func TestGetFile_LocalFile_RejectOversizedText(ts *testing.T) {
	const maxSize = t.MaxTextFileSize
	bigContent := makeBigContent(100, int(maxSize+8192))
	path := writeTempFile(ts, "big.spsq", bigContent)

	if _, err := GetFile(path, t.FormatText); err == nil || !strings.Contains(err.Error(), "maximum size") {
		ts.Fatalf("GetFile() error = %v, want oversized text error", err)
	}
}

func TestGetFile_LocalFile_Truncate_WAV(ts *testing.T) {
	const maxSize = t.MaxAmbianceFileSize
	bigContent := makeBigContent(100, int(maxSize+4096))
	path := writeTempFile(ts, "big.wav", bigContent)

	got, err := GetFile(path, t.FormatAmbiance)
	if err != nil {
		ts.Fatalf("GetFile() error: %v", err)
	}

	if len(got) != int(maxSize) {
		ts.Errorf("expected %d bytes (truncated), got %d", maxSize, len(got))
	}
}

func TestGetFile_Stdin(ts *testing.T) {
	oldStdin := os.Stdin
	defer func() { os.Stdin = oldStdin }()

	reader, writer, err := os.Pipe()
	if err != nil {
		ts.Fatalf("failed to create pipe: %v", err)
	}
	defer reader.Close()

	os.Stdin = reader

	content := []byte("stdin content\n")
	go func() {
		defer writer.Close()
		_, _ = writer.Write(content)
	}()

	got, err := GetFile("-", t.FormatText)
	if err != nil {
		ts.Fatalf("GetFile() error: %v", err)
	}

	if !bytes.Equal(got, content) {
		ts.Errorf("expected %q, got %q", content, got)
	}
}

func TestGetFile_Stdin_RejectOversizedText(ts *testing.T) {
	oldStdin := os.Stdin
	defer func() { os.Stdin = oldStdin }()

	reader, writer, err := os.Pipe()
	if err != nil {
		ts.Fatalf("failed to create pipe: %v", err)
	}
	defer reader.Close()

	os.Stdin = reader

	const maxSize = t.MaxTextFileSize
	bigContent := makeBigContent(100, int(maxSize+8192))

	go func() {
		defer writer.Close()
		_, _ = writer.Write(bigContent)
	}()

	if _, err := GetFile("-", t.FormatText); err == nil || !strings.Contains(err.Error(), "maximum size") {
		ts.Fatalf("GetFile() error = %v, want oversized text error", err)
	}
}

func TestGetFile_HTTP_Text(ts *testing.T) {
	content := []byte("remote content\n")

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "text/plain")
		_, _ = writer.Write(content)
	}))
	defer server.Close()

	got, err := GetFile(server.URL+"/test.spsq", t.FormatText)
	if err != nil {
		ts.Fatalf("GetFile() error: %v", err)
	}

	if !bytes.Equal(got, content) {
		ts.Errorf("expected %q, got %q", content, got)
	}
}

func TestGetFile_HTTP_WAV(ts *testing.T) {
	content := []byte("RIFF" + string([]byte{0, 0, 0, 0}) + "WAVEfmt " + string(make([]byte, 32)))

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "audio/wav")
		_, _ = writer.Write(content)
	}))
	defer server.Close()

	got, err := GetFile(server.URL+"/test.wav", t.FormatAmbiance)
	if err != nil {
		ts.Fatalf("GetFile() error: %v", err)
	}

	if !bytes.Equal(got, content) {
		ts.Errorf("content mismatch")
	}
}

func TestGetFile_HTTPStatusError(ts *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	_, err := GetFile(server.URL+"/missing.spsq", t.FormatText)
	if err == nil {
		ts.Fatal("expected HTTP status error")
	}
	if !strings.Contains(err.Error(), "404 Not Found") {
		ts.Fatalf("unexpected error: %v", err)
	}
}

func TestGetAmbianceFile_HTTPFormatFromExtension(ts *testing.T) {
	content := []byte("mp3 data")

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "application/octet-stream")
		_, _ = writer.Write(content)
	}))
	defer server.Close()

	got, format, err := GetAmbianceFile(server.URL + "/test.mp3")
	if err != nil {
		ts.Fatalf("GetAmbianceFile() error: %v", err)
	}

	if format != t.AmbianceAudioMP3 {
		ts.Fatalf("expected MP3 format, got %v", format)
	}
	if !bytes.Equal(got, content) {
		ts.Errorf("content mismatch")
	}
}

func TestGetAmbianceFile_HTTPStatusError(ts *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	_, _, err := GetAmbianceFile(server.URL + "/missing.wav")
	if err == nil {
		ts.Fatal("expected HTTP status error")
	}
	if !strings.Contains(err.Error(), "500 Internal Server Error") {
		ts.Fatalf("unexpected error: %v", err)
	}
}

func TestGetAmbianceFile_HTTPRedirectToStatusError(ts *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path == "/redirect.wav" {
			http.Redirect(writer, request, "/missing.wav", http.StatusFound)
			return
		}

		writer.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	_, _, err := GetAmbianceFile(server.URL + "/redirect.wav")
	if err == nil {
		ts.Fatal("expected HTTP status error")
	}
	if !strings.Contains(err.Error(), "404 Not Found") {
		ts.Fatalf("unexpected error: %v", err)
	}
}

func TestGetAmbianceFile_HTTPFormatFromMIMEWhenExtensionless(ts *testing.T) {
	content := []byte("wav data")

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "audio/wav")
		_, _ = writer.Write(content)
	}))
	defer server.Close()

	got, format, err := GetAmbianceFile(server.URL + "/ambiance")
	if err != nil {
		ts.Fatalf("GetAmbianceFile() error: %v", err)
	}

	if format != t.AmbianceAudioWAV {
		ts.Fatalf("expected WAV format, got %v", format)
	}
	if !bytes.Equal(got, content) {
		ts.Errorf("content mismatch")
	}
}

func TestGetAmbianceFile_HTTPUnsupportedExtension(ts *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "audio/wav")
		_, _ = writer.Write([]byte("wav data"))
	}))
	defer server.Close()

	_, _, err := GetAmbianceFile(server.URL + "/test.flac")
	if err == nil {
		ts.Fatal("expected unsupported extension error")
	}
	if !strings.Contains(err.Error(), "unsupported ambiance audio format") {
		ts.Fatalf("unexpected error: %v", err)
	}
}

func TestGetAmbianceFile_HTTPUnsupportedMIME(ts *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "application/octet-stream")
		_, _ = writer.Write([]byte("audio data"))
	}))
	defer server.Close()

	_, _, err := GetAmbianceFile(server.URL + "/ambiance")
	if err == nil {
		ts.Fatal("expected unsupported MIME error")
	}
	if !strings.Contains(err.Error(), "unsupported ambiance audio MIME type") {
		ts.Fatalf("unexpected error: %v", err)
	}
}

func TestGetMusicFile_HTTPFormatFromExtension(ts *testing.T) {
	content := []byte("mp3 data")

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "application/octet-stream")
		_, _ = writer.Write(content)
	}))
	defer server.Close()

	got, format, err := GetMusicFile(server.URL + "/test.mp3")
	if err != nil {
		ts.Fatalf("GetMusicFile() error: %v", err)
	}

	if format != t.AmbianceAudioMP3 {
		ts.Fatalf("expected MP3 format, got %v", format)
	}
	if !bytes.Equal(got, content) {
		ts.Errorf("content mismatch")
	}
}

func TestGetMusicFile_HTTPStatusError(ts *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	_, _, err := GetMusicFile(server.URL + "/missing.mp3")
	if err == nil {
		ts.Fatal("expected HTTP status error")
	}
	if !strings.Contains(err.Error(), "404 Not Found") {
		ts.Fatalf("unexpected error: %v", err)
	}
}

func TestGetMusicFile_HTTPFormatFromMIMEWhenExtensionless(ts *testing.T) {
	content := []byte("wav data")

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "audio/wav")
		_, _ = writer.Write(content)
	}))
	defer server.Close()

	got, format, err := GetMusicFile(server.URL + "/music")
	if err != nil {
		ts.Fatalf("GetMusicFile() error: %v", err)
	}

	if format != t.AmbianceAudioWAV {
		ts.Fatalf("expected WAV format, got %v", format)
	}
	if !bytes.Equal(got, content) {
		ts.Errorf("content mismatch")
	}
}

func TestGetMusicFile_HTTPUnsupportedExtension(ts *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "audio/wav")
		_, _ = writer.Write([]byte("wav data"))
	}))
	defer server.Close()

	_, _, err := GetMusicFile(server.URL + "/test.flac")
	if err == nil {
		ts.Fatal("expected unsupported extension error")
	}
	if !strings.Contains(err.Error(), "unsupported music audio format") {
		ts.Fatalf("unexpected error: %v", err)
	}
}

func TestGetMusicFile_HTTPUnsupportedMIME(ts *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "application/octet-stream")
		_, _ = writer.Write([]byte("audio data"))
	}))
	defer server.Close()

	_, _, err := GetMusicFile(server.URL + "/music")
	if err == nil {
		ts.Fatal("expected unsupported MIME error")
	}
	if !strings.Contains(err.Error(), "unsupported music audio MIME type") {
		ts.Fatalf("unexpected error: %v", err)
	}
}

func TestGetMusicFile_Local80MBLimit(ts *testing.T) {
	bigContent := makeBigContent(100, int(t.MaxMusicFileSize+4096))
	path := writeTempFile(ts, "big.mp3", bigContent)

	got, format, err := GetMusicFile(path)
	if err != nil {
		ts.Fatalf("GetMusicFile() error: %v", err)
	}

	if format != t.AmbianceAudioMP3 {
		ts.Fatalf("expected MP3 format, got %v", format)
	}
	if len(got) != int(t.MaxMusicFileSize) {
		ts.Fatalf("expected %d bytes (truncated), got %d", t.MaxMusicFileSize, len(got))
	}
}

func TestGetFile_HTTP_RejectOversizedText(ts *testing.T) {
	const maxSize = t.MaxTextFileSize
	bigContent := makeBigContent(100, int(maxSize+8192))

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "text/plain")
		_, _ = writer.Write(bigContent)
	}))
	defer server.Close()

	if _, err := GetFile(server.URL+"/big.spsq", t.FormatText); err == nil || !strings.Contains(err.Error(), "maximum size") {
		ts.Fatalf("GetFile() error = %v, want oversized text error", err)
	}
}

func TestGetTextFileWithLimitAcceptsBoundaryAndRejectsOverflow(ts *testing.T) {
	path := writeTempFile(ts, "boundary.spsq", []byte("1234"))
	got, err := GetTextFileWithLimit(path, 4)
	if err != nil || string(got) != "1234" {
		ts.Fatalf("GetTextFileWithLimit boundary = %q, %v; want 1234, nil", got, err)
	}

	path = writeTempFile(ts, "oversized.spsq", []byte("12345"))
	if _, err := GetTextFileWithLimit(path, 4); err == nil || !strings.Contains(err.Error(), "maximum size") {
		ts.Fatalf("GetTextFileWithLimit error = %v, want oversized text error", err)
	}
}

func TestGetFile_HTTP_NetworkError(ts *testing.T) {
	_, err := GetFile("http://localhost:1/nonexistent", t.FormatText)
	if err == nil {
		ts.Fatal("expected network error, got nil")
	}

	if !strings.Contains(err.Error(), "error fetching remote file") {
		ts.Errorf("unexpected error: %v", err)
	}
}

func TestGetFile_UnsupportedFormat(ts *testing.T) {
	path := writeTempFile(ts, "test.txt", []byte("content"))

	_, err := GetFile(path, t.FileFormat(999))
	if err == nil {
		ts.Fatal("expected error for unsupported format, got nil")
	}

	if !strings.Contains(err.Error(), "unsupported file type") {
		ts.Errorf("unexpected error: %v", err)
	}
}

func TestGetFile_EmptyFile(ts *testing.T) {
	path := writeTempFile(ts, "empty.spsq", []byte{})

	got, err := GetFile(path, t.FormatText)
	if err != nil {
		ts.Fatalf("GetFile() error: %v", err)
	}

	if len(got) != 0 {
		ts.Errorf("expected empty content, got %d bytes", len(got))
	}
}

func TestIsRemoteFile(ts *testing.T) {
	tests := []struct {
		name     string
		filePath string
		want     bool
	}{
		{"http URL", "http://example.com/file.spsq", true},
		{"https URL", "https://example.com/file.spsq", true},
		{"local path", "/path/to/file.spsq", false},
		{"relative path", "file.spsq", false},
		{"stdin", "-", false},
		{"ftp URL", "ftp://example.com/file.spsq", false},
	}

	for _, test := range tests {
		ts.Run(test.name, func(ts *testing.T) {
			got := IsRemoteFile(test.filePath)
			if got != test.want {
				ts.Errorf("IsRemoteFile(%q) = %v, want %v", test.filePath, got, test.want)
			}
		})
	}
}

func TestGetClipFile_LimitsReadTo10MB(ts *testing.T) {
	path := filepath.Join(ts.TempDir(), "large.wav")
	f, err := os.Create(path)
	if err != nil {
		ts.Fatal(err)
	}
	if err := f.Truncate(t.MaxClipFileSize + 1024); err != nil {
		ts.Fatal(err)
	}
	f.Close()

	data, _, err := GetClipFile(path)
	if err != nil {
		ts.Fatal(err)
	}
	if len(data) != t.MaxClipFileSize {
		ts.Fatalf("GetClipFile() read %d bytes, want the %d byte clip limit", len(data), t.MaxClipFileSize)
	}
}
