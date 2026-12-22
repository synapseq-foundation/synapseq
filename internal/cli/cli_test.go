// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package cli

import (
	"io"
	"os"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"github.com/fatih/color"
	"github.com/synapseq-foundation/synapseq/v4/internal/diag"
)

var ansiPattern = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func stripANSI(text string) string {
	return ansiPattern.ReplaceAllString(text, "")
}

func TestParseFlags(ts *testing.T) {
	originalArgs := os.Args
	defer func() { os.Args = originalArgs }()

	tests := []struct {
		args         []string
		expected     *CLIOptions
		expectedArgs []string
		expectError  bool
	}{
		// Version flag
		{
			args:         []string{"cmd", "-version"},
			expected:     &CLIOptions{ShowVersion: true},
			expectedArgs: []string{},
			expectError:  false,
		},
		// Help flag
		{
			args:         []string{"cmd", "-help"},
			expected:     &CLIOptions{ShowHelp: true},
			expectedArgs: []string{},
			expectError:  false,
		},
		// Quiet flag
		{
			args:         []string{"cmd", "-quiet", "input.spsq", "output.wav"},
			expected:     &CLIOptions{Quiet: true},
			expectedArgs: []string{"input.spsq", "output.wav"},
			expectError:  false,
		},
		{
			args:         []string{"cmd", "-no-color", "input.spsq"},
			expected:     &CLIOptions{NoColor: true},
			expectedArgs: []string{"input.spsq"},
			expectError:  false,
		},
		{
			args:         []string{"cmd", "-quiet", "-list"},
			expected:     &CLIOptions{Quiet: true, RemoteList: true},
			expectedArgs: []string{},
			expectError:  false,
		},
		{
			args:         []string{"cmd", "-no-color", "-get", "calm-state", "output.wav"},
			expected:     &CLIOptions{NoColor: true, RemoteGet: "calm-state"},
			expectedArgs: []string{"output.wav"},
			expectError:  false,
		},
		// Test flag
		{
			args:         []string{"cmd", "-test", "input.spsq"},
			expected:     &CLIOptions{Test: true},
			expectedArgs: []string{"input.spsq"},
			expectError:  false,
		},
		{
			args:         []string{"cmd", "-sbg", "input.sbg", "output.spsq"},
			expected:     &CLIOptions{ConvertSBG: true},
			expectedArgs: []string{"input.sbg", "output.spsq"},
			expectError:  false,
		},
		{
			args:         []string{"cmd", "-sbg", "input.sbg", "-mp3"},
			expected:     &CLIOptions{ConvertSBG: true, Mp3: true},
			expectedArgs: []string{"input.sbg"},
			expectError:  false,
		},
		{
			args:         []string{"cmd", "-sbg", "-mp3", "input.sbg"},
			expected:     &CLIOptions{ConvertSBG: true, Mp3: true},
			expectedArgs: []string{"input.sbg"},
			expectError:  false,
		},
		{
			args:         []string{"cmd", "-play", "-sbg", "input.sbg"},
			expected:     &CLIOptions{Play: true, ConvertSBG: true},
			expectedArgs: []string{"input.sbg"},
			expectError:  false,
		},
		{
			args:         []string{"cmd", "-sbg", "input.sbg", "-play"},
			expected:     &CLIOptions{Play: true, ConvertSBG: true},
			expectedArgs: []string{"input.sbg"},
			expectError:  false,
		},
		{
			args:         []string{"cmd", "input.spsq", "-ffplay-path", "ffplay-custom", "-quiet", "output.wav"},
			expected:     &CLIOptions{FFplayPath: "ffplay-custom", Quiet: true},
			expectedArgs: []string{"input.spsq", "output.wav"},
			expectError:  false,
		},
		{
			args:         []string{"cmd", "input.spsq", "-play", "--", "-output.wav"},
			expected:     &CLIOptions{Play: true},
			expectedArgs: []string{"input.spsq", "-output.wav"},
			expectError:  false,
		},
		{
			args:         []string{"cmd", "input.spsq", "-unknown"},
			expected:     nil,
			expectedArgs: nil,
			expectError:  true,
		},
		{
			args:         []string{"cmd", "-lsp"},
			expected:     &CLIOptions{LSP: true},
			expectedArgs: []string{},
			expectError:  false,
		},
		// Test and quiet combined
		{
			args:         []string{"cmd", "-test", "-quiet", "input.spsq"},
			expected:     &CLIOptions{Test: true, Quiet: true},
			expectedArgs: []string{"input.spsq"},
			expectError:  false,
		},
		// No flags, just arguments
		{
			args:         []string{"cmd", "input.spsq", "output.wav"},
			expected:     &CLIOptions{},
			expectedArgs: []string{"input.spsq", "output.wav"},
			expectError:  false,
		},
		// No arguments at all
		{
			args:         []string{"cmd"},
			expected:     &CLIOptions{},
			expectedArgs: []string{},
			expectError:  false,
		},
		// All boolean flags enabled
		{
			args:         []string{"cmd", "-quiet", "-test"},
			expected:     &CLIOptions{Quiet: true, Test: true},
			expectedArgs: []string{},
			expectError:  false,
		},
		// Remote boolean flags
		{
			args:         []string{"cmd", "-sync"},
			expected:     &CLIOptions{RemoteSync: true},
			expectedArgs: []string{},
			expectError:  false,
		},
		{
			args:         []string{"cmd", "-sync-url", "https://my-sequences.com"},
			expected:     &CLIOptions{RemoteSyncURL: "https://my-sequences.com"},
			expectedArgs: []string{},
			expectError:  false,
		},
		{
			args:         []string{"cmd", "-clean"},
			expected:     &CLIOptions{RemoteClean: true},
			expectedArgs: []string{},
			expectError:  false,
		},
		{
			args:         []string{"cmd", "-list"},
			expected:     &CLIOptions{RemoteList: true},
			expectedArgs: []string{},
			expectError:  false,
		},
		// Remote string flags
		{
			args:         []string{"cmd", "-search", "focus"},
			expected:     &CLIOptions{RemoteSearch: "focus"},
			expectedArgs: []string{},
			expectError:  false,
		},
		{
			args:         []string{"cmd", "-download", "baseline"},
			expected:     &CLIOptions{RemoteDownload: "baseline"},
			expectedArgs: []string{},
			expectError:  false,
		},
		{
			args:         []string{"cmd", "-info", "deep-sleep"},
			expected:     &CLIOptions{RemoteInfo: "deep-sleep"},
			expectedArgs: []string{},
			expectError:  false,
		},
		{
			args:         []string{"cmd", "-get", "alpha-pack"},
			expected:     &CLIOptions{RemoteGet: "alpha-pack"},
			expectedArgs: []string{},
			expectError:  false,
		},
		// Combined remote options and positional args
		{
			args: []string{"cmd", "-search", "relax", "-download", "rain-pack", "input.spsq"},
			expected: &CLIOptions{
				RemoteSearch:   "relax",
				RemoteDownload: "rain-pack",
			},
			expectedArgs: []string{"input.spsq"},
			expectError:  false,
		},
		// External tool path flags
		{
			args: []string{"cmd", "-ffmpeg-path", "/usr/local/bin/ffmpeg", "-ffplay-path", "/usr/local/bin/ffplay", "input.spsq"},
			expected: &CLIOptions{
				FFmpegPath: "/usr/local/bin/ffmpeg",
				FFplayPath: "/usr/local/bin/ffplay",
			},
			expectedArgs: []string{"input.spsq"},
			expectError:  false,
		},
		// Windows association flags (parse-only validation)
		{
			args:         []string{"cmd", "-install-file-association"},
			expected:     &CLIOptions{InstallFileAssociation: true},
			expectedArgs: []string{},
			expectError:  false,
		},
		{
			args:         []string{"cmd", "-uninstall-file-association"},
			expected:     &CLIOptions{UninstallFileAssociation: true},
			expectedArgs: []string{},
			expectError:  false,
		},
		// Invalid flag should return error
		{
			args:         []string{"cmd", "-invalid"},
			expected:     nil,
			expectedArgs: nil,
			expectError:  true,
		},
		// Removed template flag
		{
			args:         []string{"cmd", "-new", "meditation"},
			expected:     nil,
			expectedArgs: nil,
			expectError:  true,
		},
		// Unknown flag with valid flags
		{
			args:         []string{"cmd", "-quiet", "-unknown", "input.spsq"},
			expected:     nil,
			expectedArgs: nil,
			expectError:  true,
		},
	}

	for _, test := range tests {
		os.Args = test.args
		opts, args, err := ParseFlags()

		if test.expectError {
			if err == nil {
				ts.Errorf("For args %v, expected error but got none", test.args)
			}
			continue
		}

		if err != nil {
			ts.Errorf("For args %v, unexpected error: %v", test.args, err)
			continue
		}

		if opts.ShowVersion != test.expected.ShowVersion {
			ts.Errorf("For args %v, ShowVersion: expected %v but got %v", test.args, test.expected.ShowVersion, opts.ShowVersion)
		}
		if opts.ShowHelp != test.expected.ShowHelp {
			ts.Errorf("For args %v, ShowHelp: expected %v but got %v", test.args, test.expected.ShowHelp, opts.ShowHelp)
		}
		if opts.Quiet != test.expected.Quiet {
			ts.Errorf("For args %v, Quiet: expected %v but got %v", test.args, test.expected.Quiet, opts.Quiet)
		}
		if opts.NoColor != test.expected.NoColor {
			ts.Errorf("For args %v, NoColor: expected %v but got %v", test.args, test.expected.NoColor, opts.NoColor)
		}
		if opts.Test != test.expected.Test {
			ts.Errorf("For args %v, Test: expected %v but got %v", test.args, test.expected.Test, opts.Test)
		}
		if opts.Play != test.expected.Play {
			ts.Errorf("For args %v, Play: expected %v but got %v", test.args, test.expected.Play, opts.Play)
		}
		if opts.ConvertSBG != test.expected.ConvertSBG {
			ts.Errorf("For args %v, ConvertSBG: expected %v but got %v", test.args, test.expected.ConvertSBG, opts.ConvertSBG)
		}
		if opts.Mp3 != test.expected.Mp3 {
			ts.Errorf("For args %v, Mp3: expected %v but got %v", test.args, test.expected.Mp3, opts.Mp3)
		}
		if opts.RemoteSync != test.expected.RemoteSync {
			ts.Errorf("For args %v, RemoteSync: expected %v but got %v", test.args, test.expected.RemoteSync, opts.RemoteSync)
		}
		if opts.RemoteSyncURL != test.expected.RemoteSyncURL {
			ts.Errorf("For args %v, RemoteSyncURL: expected %q but got %q", test.args, test.expected.RemoteSyncURL, opts.RemoteSyncURL)
		}
		if opts.RemoteClean != test.expected.RemoteClean {
			ts.Errorf("For args %v, RemoteClean: expected %v but got %v", test.args, test.expected.RemoteClean, opts.RemoteClean)
		}
		if opts.RemoteList != test.expected.RemoteList {
			ts.Errorf("For args %v, RemoteList: expected %v but got %v", test.args, test.expected.RemoteList, opts.RemoteList)
		}
		if opts.RemoteSearch != test.expected.RemoteSearch {
			ts.Errorf("For args %v, RemoteSearch: expected %q but got %q", test.args, test.expected.RemoteSearch, opts.RemoteSearch)
		}
		if opts.RemoteDownload != test.expected.RemoteDownload {
			ts.Errorf("For args %v, RemoteDownload: expected %q but got %q", test.args, test.expected.RemoteDownload, opts.RemoteDownload)
		}
		if opts.RemoteInfo != test.expected.RemoteInfo {
			ts.Errorf("For args %v, RemoteInfo: expected %q but got %q", test.args, test.expected.RemoteInfo, opts.RemoteInfo)
		}
		if opts.RemoteGet != test.expected.RemoteGet {
			ts.Errorf("For args %v, RemoteGet: expected %q but got %q", test.args, test.expected.RemoteGet, opts.RemoteGet)
		}
		if opts.FFmpegPath != test.expected.FFmpegPath {
			ts.Errorf("For args %v, FFmpegPath: expected %q but got %q", test.args, test.expected.FFmpegPath, opts.FFmpegPath)
		}
		if opts.FFplayPath != test.expected.FFplayPath {
			ts.Errorf("For args %v, FFplayPath: expected %q but got %q", test.args, test.expected.FFplayPath, opts.FFplayPath)
		}
		if opts.InstallFileAssociation != test.expected.InstallFileAssociation {
			ts.Errorf("For args %v, InstallFileAssociation: expected %v but got %v", test.args, test.expected.InstallFileAssociation, opts.InstallFileAssociation)
		}
		if opts.UninstallFileAssociation != test.expected.UninstallFileAssociation {
			ts.Errorf("For args %v, UninstallFileAssociation: expected %v but got %v", test.args, test.expected.UninstallFileAssociation, opts.UninstallFileAssociation)
		}

		if len(args) != len(test.expectedArgs) {
			ts.Errorf("For args %v, expected args %v but got %v", test.args, test.expectedArgs, args)
		} else {
			for i := range args {
				if args[i] != test.expectedArgs[i] {
					ts.Errorf("For args %v, expected args[%d] = %q but got %q", test.args, i, test.expectedArgs[i], args[i])
					break
				}
			}
		}
	}
}

func TestParseFlagsAI(ts *testing.T) {
	originalArgs := os.Args
	defer func() { os.Args = originalArgs }()

	os.Args = []string{
		"cmd",
		"-ai", "generate relaxation",
		"-ai-model", "local-model",
		"-ai-base-url", "http://localhost:1234",
		"-ai-provider", "apple-foundation",
		"-ai-temperature", "0.2",
		"-ai-timeout", "90s",
		"output.spsq",
	}
	opts, args, err := ParseFlags()
	if err != nil {
		ts.Fatalf("ParseFlags error: %v", err)
	}
	if opts.AI != "generate relaxation" || opts.AIModel != "local-model" || opts.AIBaseURL != "http://localhost:1234" || opts.AIProvider != "apple-foundation" || opts.AITemperature != "0.2" || opts.AITimeout != "90s" {
		ts.Fatalf("unexpected AI options: %#v", opts)
	}
	if len(args) != 1 || args[0] != "output.spsq" {
		ts.Fatalf("unexpected positional arguments: %#v", args)
	}
	if command := ResolveSpecialCommand(opts, args); command.Kind != SpecialCommandAI {
		ts.Fatalf("expected AI special command, got %q", command.Kind)
	}
}

func TestParseFlagsEmptyAIPromptIsSpecialCommand(ts *testing.T) {
	originalArgs := os.Args
	defer func() { os.Args = originalArgs }()

	os.Args = []string{"cmd", "-ai", "", "-"}
	opts, args, err := ParseFlags()
	if err != nil {
		ts.Fatalf("ParseFlags error: %v", err)
	}
	if !opts.AIRequested {
		ts.Fatal("expected -ai to be recorded")
	}
	if command := ResolveSpecialCommand(opts, args); command.Kind != SpecialCommandAI {
		ts.Fatalf("expected AI special command, got %q", command.Kind)
	}
}

func TestParseFlagsAcceptsDefaultAIProvider(ts *testing.T) {
	originalArgs := os.Args
	defer func() { os.Args = originalArgs }()

	os.Args = []string{"cmd", "-ai", "generate relaxation", "-ai-provider", "default"}
	opts, _, err := ParseFlags()
	if err != nil {
		ts.Fatalf("ParseFlags error: %v", err)
	}
	if opts.AIProvider != "default" {
		ts.Fatalf("unexpected AI provider: %q", opts.AIProvider)
	}
}

func TestParseFlagsEdgeCases(ts *testing.T) {
	originalArgs := os.Args
	defer func() { os.Args = originalArgs }()

	// Test with stdin input
	os.Args = []string{"cmd", "-quiet", "-", "output.wav"}
	opts, args, err := ParseFlags()
	if err != nil {
		ts.Errorf("unexpected error for stdin input: %v", err)
	}
	if !opts.Quiet {
		ts.Errorf("expected Quiet=true for stdin test")
	}
	if len(args) != 2 || args[0] != "-" || args[1] != "output.wav" {
		ts.Errorf("expected args [\"-\", \"output.wav\"], got %v", args)
	}

	// Test with stdout output
	os.Args = []string{"cmd", "-"}
	opts, args, err = ParseFlags()
	if err != nil {
		ts.Errorf("unexpected error for stdout output: %v", err)
	}
	if len(args) != 1 || args[0] != "-" {
		ts.Errorf("expected args [\"-\"], got %v", args)
	}

	// Test with URL input
	os.Args = []string{"cmd", "https://example.com/sequence.spsq", "output.wav"}
	opts, args, err = ParseFlags()
	if err != nil {
		ts.Errorf("unexpected error for URL input: %v", err)
	}
	if len(args) != 2 || args[0] != "https://example.com/sequence.spsq" || args[1] != "output.wav" {
		ts.Errorf("expected URL args, got %v", args)
	}

	// Test with ffmpeg and ffplay path options
	os.Args = []string{"cmd", "-ffmpeg-path", "ffmpeg-custom", "-ffplay-path", "ffplay-custom", "input.spsq"}
	opts, args, err = ParseFlags()
	if err != nil {
		ts.Errorf("unexpected error for ffmpeg/ffplay path options: %v", err)
	}
	if opts.FFmpegPath != "ffmpeg-custom" || opts.FFplayPath != "ffplay-custom" {
		ts.Errorf("expected custom ffmpeg/ffplay paths, got ffmpeg=%q ffplay=%q", opts.FFmpegPath, opts.FFplayPath)
	}
	if len(args) != 1 || args[0] != "input.spsq" {
		ts.Errorf("expected args [\"input.spsq\"], got %v", args)
	}
}

func TestParseFlagsUnknownFlagReturnsDiagnostic(ts *testing.T) {
	originalArgs := os.Args
	defer func() { os.Args = originalArgs }()

	os.Args = []string{"cmd", "-g"}
	_, _, err := ParseFlags()
	if err == nil {
		ts.Fatalf("expected error for unknown flag")
	}

	diagnostic, ok := diag.As(err)
	if !ok {
		ts.Fatalf("expected diagnostic error, got %T: %v", err, err)
	}
	if diagnostic.Message != "unknown command-line flag" {
		ts.Fatalf("unexpected message: %q", diagnostic.Message)
	}
	if diagnostic.Found != "-g" {
		ts.Fatalf("unexpected found value: %q", diagnostic.Found)
	}
	if !strings.Contains(diagnostic.Hint, "-help") {
		ts.Fatalf("unexpected hint: %q", diagnostic.Hint)
	}
}

func TestHelpIncludesQuickStart(ts *testing.T) {
	originalStdout := os.Stdout
	originalColorOutput := color.Output
	originalNoColor := color.NoColor
	defer func() {
		color.Output = originalColorOutput
		color.NoColor = originalNoColor
		os.Stdout = originalStdout
	}()

	readPipe, writePipe, err := os.Pipe()
	if err != nil {
		ts.Fatalf("failed to create pipe: %v", err)
	}

	os.Stdout = writePipe
	color.Output = writePipe
	SetColorEnabled(true)
	Help(true)
	writePipe.Close()
	os.Stdout = originalStdout

	output, err := io.ReadAll(readPipe)
	if err != nil {
		ts.Fatalf("failed to read help output: %v", err)
	}

	helpText := stripANSI(string(output))
	checks := []string{
		"Usage:\n  synapseq [options] <input> [output]",
		"Quick start:",
		"1. Render audio",
		"synapseq session.spsq",
		"Generate session.wav in the current folder",
		"Most common options:",
		"-dump              Render JSON sequence data",
		"-sbg FILE [OUTPUT] Convert an SBaGen file to SPSQ or MP3",
		"Remote:",
		"Run -sync first to initialize the local Remote index.",
		"-sync",
		"-list",
		"-get NAME [OUTPUT]",
		"Tone Flow — design brainwave sessions visually\n  https://tone-flow.app",
		"♥ If SynapSeq is useful to you, consider supporting its development:\n  https://github.com/sponsors/ruanklein",
	}

	for _, expected := range checks {
		if !strings.Contains(helpText, expected) {
			ts.Errorf("help output missing %q\nfull output:\n%s", expected, helpText)
		}
	}
	if runtime.GOOS == "darwin" && runtime.GOARCH == "arm64" {
		if !strings.Contains(helpText, "default or apple-foundation") {
			ts.Errorf("Apple Silicon help does not mention apple-foundation\nfull output:\n%s", helpText)
		}
	} else if strings.Contains(helpText, "apple-foundation") {
		ts.Errorf("unsupported build help mentions apple-foundation\nfull output:\n%s", helpText)
	}

	if strings.Contains(helpText, "-new") {
		ts.Errorf("help output still contains removed -new flag\nfull output:\n%s", helpText)
	}
	if !strings.HasSuffix(helpText, "♥ If SynapSeq is useful to you, consider supporting its development:\n  https://github.com/sponsors/ruanklein\n") {
		ts.Errorf("support message should be the last content in help output\nfull output:\n%s", helpText)
	}
	styledSupportMessage := Accent("♥") + " " + Muted("If SynapSeq is useful to you, consider supporting its development:") + "\n  " + Command("https://github.com/sponsors/ruanklein") + "\n"
	if !strings.Contains(string(output), styledSupportMessage) {
		ts.Errorf("support message should use the SynapSeq text styles\nfull output:\n%s", string(output))
	}
}

func TestHelpNoColorOmitsANSI(ts *testing.T) {
	originalStdout := os.Stdout
	originalColorOutput := color.Output
	originalNoColor := color.NoColor
	defer func() {
		color.Output = originalColorOutput
		color.NoColor = originalNoColor
		os.Stdout = originalStdout
	}()

	readPipe, writePipe, err := os.Pipe()
	if err != nil {
		ts.Fatalf("failed to create pipe: %v", err)
	}

	os.Stdout = writePipe
	color.Output = writePipe
	SetColorEnabled(false)
	Help(true)
	writePipe.Close()

	output, err := io.ReadAll(readPipe)
	if err != nil {
		ts.Fatalf("failed to read help output: %v", err)
	}

	if ansiPattern.Match(output) {
		ts.Fatalf("expected help without ANSI escapes, got %q", string(output))
	}
	if !strings.Contains(string(output), "-no-color") {
		ts.Fatalf("expected help to mention -no-color, got:\n%s", string(output))
	}
	if !strings.Contains(string(output), "Tone Flow — design brainwave sessions visually\n  https://tone-flow.app") {
		ts.Fatalf("expected Tone Flow banner without ANSI escapes, got:\n%s", string(output))
	}
	if !strings.Contains(string(output), "♥ If SynapSeq is useful to you, consider supporting its development:\n  https://github.com/sponsors/ruanklein") {
		ts.Fatalf("expected support message without ANSI escapes, got:\n%s", string(output))
	}
}

func TestVerboseFlagAndCompletion(ts *testing.T) {
	original := os.Args
	defer func() { os.Args = original }()
	os.Args = []string{"synapseq", "input.spsq", "-verbose"}
	opts, args, err := ParseFlags()
	if err != nil || !opts.Verbose || len(args) != 1 {
		ts.Fatalf("opts=%+v args=%v err=%v", opts, args, err)
	}
	if _, ok := completionFlags["verbose"]; !ok {
		ts.Fatal("missing verbose completion")
	}
}
