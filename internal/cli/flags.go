// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package cli

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/synapseq-foundation/synapseq/v4/internal/diag"
)

type flagValueKind int

const (
	flagValueBool flagValueKind = iota
	flagValueString
)

type flagBinding struct {
	Name           string
	Usage          string
	ValueKind      flagValueKind
	BindBool       func(*CLIOptions) *bool
	BindString     func(*CLIOptions) *string
	SpecialCommand SpecialCommandKind
}

// ParseFlags parses command-line flags and returns CLIOptions
func ParseFlags() (*CLIOptions, []string, error) {
	opts := &CLIOptions{}
	fs := flag.NewFlagSet(os.Args[0], flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	if hasNoColorArg(os.Args[1:]) {
		SetColorEnabled(false)
	}

	fs.Usage = func() {}
	bindFlags(fs, opts)

	err := fs.Parse(interspersedFlagArgs(os.Args[1:]))
	if err != nil {
		return nil, nil, formatFlagParseError(fs, err)
	}
	fs.Visit(func(current *flag.Flag) {
		if current.Name == "ai" {
			opts.AIRequested = true
		}
	})

	SetColorEnabled(!opts.NoColor)

	return opts, fs.Args(), err
}

func bindFlags(fs *flag.FlagSet, opts *CLIOptions) {
	for _, binding := range flagBindings() {
		switch binding.ValueKind {
		case flagValueBool:
			fs.BoolVar(binding.BindBool(opts), binding.Name, false, binding.Usage)
		case flagValueString:
			fs.StringVar(binding.BindString(opts), binding.Name, "", binding.Usage)
		}
	}
}

func ResolveSpecialCommand(opts *CLIOptions, args []string) SpecialCommand {
	optionalArg := firstOptionalArg(args)

	for _, binding := range flagBindings() {
		if binding.SpecialCommand == SpecialCommandNone {
			continue
		}

		switch binding.ValueKind {
		case flagValueBool:
			if *binding.BindBool(opts) {
				return SpecialCommand{Kind: binding.SpecialCommand, OptionalArg: optionalArg}
			}
		case flagValueString:
			isEmptyAIPrompt := binding.Name == "ai" && opts.AIRequested
			if *binding.BindString(opts) != "" || isEmptyAIPrompt {
				return SpecialCommand{Kind: binding.SpecialCommand, OptionalArg: optionalArg}
			}
		}
	}

	return SpecialCommand{Kind: SpecialCommandNone}
}

func hasNoColorArg(args []string) bool {
	for _, arg := range args {
		if arg == "-no-color" || arg == "--no-color" || arg == "-no-color=true" || arg == "--no-color=true" {
			return true
		}
	}
	return false
}

func interspersedFlagArgs(args []string) []string {
	bindings := make(map[string]flagBinding, len(flagBindings()))
	for _, binding := range flagBindings() {
		bindings[binding.Name] = binding
	}

	parsedArgs := make([]string, 0, len(args))
	positionalArgs := make([]string, 0, len(args))
	for index := 0; index < len(args); index++ {
		argument := args[index]
		if argument == "--" {
			parsedArgs = append(parsedArgs, "--")
			positionalArgs = append(positionalArgs, args[index+1:]...)
			break
		}

		binding, knownFlag := flagBindingForArgument(argument, bindings)
		if strings.HasPrefix(argument, "-") && argument != "-" {
			parsedArgs = append(parsedArgs, argument)
			if knownFlag && binding.ValueKind == flagValueString && !strings.Contains(argument, "=") && index+1 < len(args) {
				index++
				parsedArgs = append(parsedArgs, args[index])
			}
			continue
		}

		positionalArgs = append(positionalArgs, argument)
	}

	return append(parsedArgs, positionalArgs...)
}

func flagBindingForArgument(argument string, bindings map[string]flagBinding) (flagBinding, bool) {
	if !strings.HasPrefix(argument, "-") || argument == "-" {
		return flagBinding{}, false
	}

	name := argument[1:]
	if strings.HasPrefix(argument, "--") {
		name = argument[2:]
	}
	if equalsIndex := strings.IndexByte(name, '='); equalsIndex >= 0 {
		name = name[:equalsIndex]
	}
	binding, ok := bindings[name]
	return binding, ok
}

func formatFlagParseError(fs *flag.FlagSet, err error) error {
	if err == nil {
		return nil
	}

	message := err.Error()
	knownFlags := flagNames(fs)

	switch {
	case strings.HasPrefix(message, "flag provided but not defined: "):
		found := strings.TrimSpace(strings.TrimPrefix(message, "flag provided but not defined: "))
		diagnostic := diag.Validation("unknown command-line flag").WithFound(found).WithHint("use -help to see valid command-line options")
		if suggestion, ok := diag.ClosestMatch(found, knownFlags, diag.DefaultSuggestionDistance(found)); ok {
			diagnostic.WithSuggestion(fmt.Sprintf("did you mean %q?", suggestion))
		}
		return diagnostic
	case strings.HasPrefix(message, "flag needs an argument: "):
		found := strings.TrimSpace(strings.TrimPrefix(message, "flag needs an argument: "))
		return diag.Validation("missing value for command-line flag").WithFound(found).WithHint("pass a value for this flag or use -help to review its syntax")
	case strings.HasPrefix(message, "invalid boolean value "):
		return diag.Validation("invalid value for command-line flag").WithHint(message + "; use -help to review accepted flag values")
	default:
		return diag.Validation("invalid command-line arguments").WithHint(message + "; use -help for usage information")
	}
}

func flagNames(fs *flag.FlagSet) []string {
	flags := make([]string, 0, 16)
	fs.VisitAll(func(f *flag.Flag) {
		flags = append(flags, "-"+f.Name)
	})
	return flags
}

func flagBindings() []flagBinding {
	return []flagBinding{
		{Name: "version", Usage: "Show version information", ValueKind: flagValueBool, BindBool: func(opts *CLIOptions) *bool { return &opts.ShowVersion }, SpecialCommand: SpecialCommandShowVersion},
		{Name: "sbg", Usage: "Convert an SBaGen file to SPSQ or MP3", ValueKind: flagValueBool, BindBool: func(opts *CLIOptions) *bool { return &opts.ConvertSBG }, SpecialCommand: SpecialCommandSBG},
		{Name: "ai", Usage: "Generate an SPSQ sequence from a prompt", ValueKind: flagValueString, BindString: func(opts *CLIOptions) *string { return &opts.AI }, SpecialCommand: SpecialCommandAI},
		{Name: "lsp", Usage: "Start the SPSQ language server over stdio", ValueKind: flagValueBool, BindBool: func(opts *CLIOptions) *bool { return &opts.LSP }, SpecialCommand: SpecialCommandLSP},
		{Name: "ai-model", Usage: "OpenAI-compatible model for -ai", ValueKind: flagValueString, BindString: func(opts *CLIOptions) *string { return &opts.AIModel }},
		{Name: "ai-base-url", Usage: "OpenAI-compatible API host for -ai", ValueKind: flagValueString, BindString: func(opts *CLIOptions) *string { return &opts.AIBaseURL }},
		{Name: "ai-provider", Usage: "Provider compatibility mode for -ai", ValueKind: flagValueString, BindString: func(opts *CLIOptions) *string { return &opts.AIProvider }},
		{Name: "ai-temperature", Usage: "Sampling temperature for -ai", ValueKind: flagValueString, BindString: func(opts *CLIOptions) *string { return &opts.AITemperature }},
		{Name: "ai-timeout", Usage: "Maximum duration for -ai", ValueKind: flagValueString, BindString: func(opts *CLIOptions) *string { return &opts.AITimeout }},
		{Name: "dump", Usage: "Render JSON sequence data", ValueKind: flagValueBool, BindBool: func(opts *CLIOptions) *bool { return &opts.Dump }},
		{Name: "verbose", Usage: "Show detailed render status instead of the progress bar", ValueKind: flagValueBool, BindBool: func(opts *CLIOptions) *bool { return &opts.Verbose }},
		{Name: "quiet", Usage: "Enable quiet mode", ValueKind: flagValueBool, BindBool: func(opts *CLIOptions) *bool { return &opts.Quiet }},
		{Name: "no-color", Usage: "Disable ANSI colors in CLI output", ValueKind: flagValueBool, BindBool: func(opts *CLIOptions) *bool { return &opts.NoColor }},
		{Name: "test", Usage: "Validate syntax without generating output", ValueKind: flagValueBool, BindBool: func(opts *CLIOptions) *bool { return &opts.Test }},
		{Name: "help", Usage: "Show help", ValueKind: flagValueBool, BindBool: func(opts *CLIOptions) *bool { return &opts.ShowHelp }},
		{Name: "sync", Usage: "Sync index of available sequences", ValueKind: flagValueBool, BindBool: func(opts *CLIOptions) *bool { return &opts.RemoteSync }, SpecialCommand: SpecialCommandSync},
		{Name: "sync-url", Usage: "Sync index from a custom Remote base URL", ValueKind: flagValueString, BindString: func(opts *CLIOptions) *string { return &opts.RemoteSyncURL }, SpecialCommand: SpecialCommandSync},
		{Name: "clean", Usage: "Clean up local cache", ValueKind: flagValueBool, BindBool: func(opts *CLIOptions) *bool { return &opts.RemoteClean }, SpecialCommand: SpecialCommandClean},
		{Name: "get", Usage: "Get remote sequence", ValueKind: flagValueString, BindString: func(opts *CLIOptions) *string { return &opts.RemoteGet }, SpecialCommand: SpecialCommandGet},
		{Name: "list", Usage: "List remote sequences", ValueKind: flagValueBool, BindBool: func(opts *CLIOptions) *bool { return &opts.RemoteList }, SpecialCommand: SpecialCommandList},
		{Name: "search", Usage: "Search remote sequences", ValueKind: flagValueString, BindString: func(opts *CLIOptions) *string { return &opts.RemoteSearch }, SpecialCommand: SpecialCommandSearch},
		{Name: "download", Usage: "Download remote sequence", ValueKind: flagValueString, BindString: func(opts *CLIOptions) *string { return &opts.RemoteDownload }, SpecialCommand: SpecialCommandDownload},
		{Name: "info", Usage: "Show information about a remote sequence", ValueKind: flagValueString, BindString: func(opts *CLIOptions) *string { return &opts.RemoteInfo }, SpecialCommand: SpecialCommandInfo},
		{Name: "play", Usage: playUsage(), ValueKind: flagValueBool, BindBool: func(opts *CLIOptions) *bool { return &opts.Play }},
		{Name: "mp3", Usage: "Export to MP3 with ffmpeg", ValueKind: flagValueBool, BindBool: func(opts *CLIOptions) *bool { return &opts.Mp3 }},
		{Name: "install-file-association", Usage: "Associate .spsq files and add .sbg conversion (Windows only)", ValueKind: flagValueBool, BindBool: func(opts *CLIOptions) *bool { return &opts.InstallFileAssociation }, SpecialCommand: SpecialCommandInstallFileAssociation},
		{Name: "uninstall-file-association", Usage: "Remove .spsq association and .sbg conversion (Windows only)", ValueKind: flagValueBool, BindBool: func(opts *CLIOptions) *bool { return &opts.UninstallFileAssociation }, SpecialCommand: SpecialCommandUninstallFileAssociation},
		{Name: "ffmpeg-path", Usage: "Path to ffmpeg executable", ValueKind: flagValueString, BindString: func(opts *CLIOptions) *string { return &opts.FFmpegPath }},
		{Name: "ffplay-path", Usage: ffplayPathUsage, ValueKind: flagValueString, BindString: func(opts *CLIOptions) *string { return &opts.FFplayPath }},
		{Name: "doctor", Usage: "Check environment for required tools", ValueKind: flagValueBool, BindBool: func(opts *CLIOptions) *bool { return &opts.ShowDoctor }, SpecialCommand: SpecialCommandDoctor},
		{Name: "voices-list", Usage: "List installed text-to-speech voices (macOS and Windows)", ValueKind: flagValueBool, BindBool: func(opts *CLIOptions) *bool { return &opts.VoicesList }, SpecialCommand: SpecialCommandVoicesList},
		{Name: "completion-bash", Usage: "Print bash completion script", ValueKind: flagValueBool, BindBool: func(opts *CLIOptions) *bool { return &opts.CompletionBash }},
		{Name: "completion-zsh", Usage: "Print zsh completion script", ValueKind: flagValueBool, BindBool: func(opts *CLIOptions) *bool { return &opts.CompletionZsh }},
		{Name: "completion-args", Usage: "Print flags with descriptions", ValueKind: flagValueBool, BindBool: func(opts *CLIOptions) *bool { return &opts.CompletionArgs }},
	}
}

func firstOptionalArg(args []string) string {
	if len(args) == 0 {
		return ""
	}

	return args[0]
}
