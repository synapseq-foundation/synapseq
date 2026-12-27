// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package cli

import (
	style "github.com/synapseq-foundation/synapseq/v4/internal/textstyle"
)

type SpecialCommandKind string

const (
	SpecialCommandNone                     SpecialCommandKind = ""
	SpecialCommandShowVersion              SpecialCommandKind = "show-version"
	SpecialCommandSync                     SpecialCommandKind = "sync"
	SpecialCommandClean                    SpecialCommandKind = "clean"
	SpecialCommandGet                      SpecialCommandKind = "get"
	SpecialCommandList                     SpecialCommandKind = "list"
	SpecialCommandSearch                   SpecialCommandKind = "search"
	SpecialCommandDownload                 SpecialCommandKind = "download"
	SpecialCommandInfo                     SpecialCommandKind = "info"
	SpecialCommandInstallFileAssociation   SpecialCommandKind = "install-file-association"
	SpecialCommandUninstallFileAssociation SpecialCommandKind = "uninstall-file-association"
	SpecialCommandDoctor                   SpecialCommandKind = "doctor"
	SpecialCommandSBG                      SpecialCommandKind = "sbg"
	SpecialCommandAI                       SpecialCommandKind = "ai"
	SpecialCommandLSP                      SpecialCommandKind = "lsp"
	SpecialCommandVoicesList               SpecialCommandKind = "voices-list"
)

type SpecialCommand struct {
	Kind        SpecialCommandKind
	OptionalArg string
}

// CLIOptions holds command-line options
type CLIOptions struct {
	// Show version information and exit
	ShowVersion bool
	// Dump mode, renders JSON sequence data instead of audio
	Dump bool
	// Quiet mode, suppress non-error output
	Quiet bool
	// Show detailed render status instead of the progress bar.
	Verbose bool
	// Test mode, validate syntax without generating output
	Test bool
	// Show help message and exit
	ShowHelp bool
	// Disable ANSI colors in CLI output
	NoColor bool
	// Windows file association installation
	InstallFileAssociation bool
	// Clean Windows file association removal
	UninstallFileAssociation bool
	// Play (with ffplay)
	Play bool
	// Remote sync index of available sequences
	RemoteSync bool
	// Remote sync index from a custom base URL
	RemoteSyncURL string
	// Remote clean up local cache
	RemoteClean bool
	// Remote list available sequences
	RemoteList bool
	// Remote search sequences
	RemoteSearch string
	// Remote download sequence
	RemoteDownload string
	// Remote info of sequence
	RemoteInfo string
	// Remote get sequence
	RemoteGet string
	// Mp3 export with ffmpeg
	Mp3 bool
	// Path to ffplay executable
	FFplayPath string
	// Path to ffmpeg executable
	FFmpegPath string
	// Path to ffprobe executable
	FFprobePath string
	// Show doctor diagnostic information
	ShowDoctor bool
	// List installed text-to-speech voices
	VoicesList bool
	// Convert an SBaGen sequence to SPSQ or MP3
	ConvertSBG bool
	// Print bash completion script
	CompletionBash bool
	// Print zsh completion script
	CompletionZsh bool
	// Print completion args (param:desc format)
	CompletionArgs bool
	// Generate an SPSQ sequence with an AI prompt
	AI string
	// Start the SPSQ language server over standard input and output.
	LSP bool
	// Whether the -ai flag was provided, including with an empty prompt
	AIRequested bool
	// OpenAI-compatible model name for AI generation
	AIModel string
	// OpenAI-compatible API host for AI generation
	AIBaseURL string
	// Provider compatibility mode for AI generation
	AIProvider string
	// Sampling temperature for AI generation
	AITemperature string
	// Maximum duration for AI generation
	AITimeout string
}

func init() {
	SetColorEnabled(true)
}

// SetColorEnabled enables or disables ANSI colors for CLI output.
func SetColorEnabled(enabled bool) {
	style.SetColorEnabled(enabled)
}

// Title formats top-level headings.
func Title(text string) string {
	return style.Title(text)
}

// Section formats section headings.
func Section(text string) string {
	return style.Section(text)
}

// Command formats shell commands and paths.
func Command(text string) string {
	return style.Command(text)
}

// Flag formats command-line flags.
func Flag(text string) string {
	return style.Flag(text)
}

func FlagColumn(text string, width int) string {
	return style.FlagColumn(text, width)
}

// Muted formats secondary explanatory text.
func Muted(text string) string {
	return style.Muted(text)
}

// ErrorText formats error text.
func ErrorText(text string) string {
	return style.ErrorText(text)
}

// SuccessText formats success text.
func SuccessText(text string) string {
	return style.SuccessText(text)
}

// Label formats field labels.
func Label(text string) string {
	return style.Label(text)
}

// Accent formats highlighted values.
func Accent(text string) string {
	return style.Accent(text)
}
