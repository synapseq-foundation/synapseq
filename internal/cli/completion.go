// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package cli

import (
	"fmt"
)

// completionFlags maps CLI flag names (without leading "-") to descriptions
// of 50 characters or fewer with no ":" character.
var completionFlags = map[string]string{
	"version":                    "Show version information",
	"sbg":                        "Convert SBaGen to SPSQ or MP3",
	"dump":                       "Dump sequence as JSON",
	"verbose":                    "Show detailed render status instead of progress",
	"quiet":                      "Enable quiet mode",
	"no-color":                   "Disable ANSI colors in CLI output",
	"test":                       "Validate syntax without generating output",
	"help":                       "Show help",
	"manual":                     "Show links to the canonical documentation",
	"sync":                       "Sync index of available sequences",
	"clean":                      "Clean up local cache",
	"get":                        "Get remote sequence",
	"list":                       "List remote sequences",
	"search":                     "Search remote sequences",
	"download":                   "Download remote sequence",
	"info":                       "Show remote sequence information",
	"play":                       playUsage(),
	"mp3":                        "Export to MP3; default output uses .mp3",
	"install-file-association":   "Add .spsq association and .sbg action (Windows)",
	"uninstall-file-association": "Remove .spsq association and .sbg action (Windows)",
	"ffmpeg-path":                "Path to ffmpeg executable",
	"ffplay-path":                ffplayPathUsage,
	"doctor":                     "Check environment for required tools",
	"ai":                         "Generate an SPSQ sequence from a prompt",
	"ai-model":                   "OpenAI-compatible model for AI generation",
	"ai-base-url":                "OpenAI-compatible API host for AI generation",
	"ai-provider":                "Provider compatibility mode for AI generation",
	"ai-temperature":             "Sampling temperature for AI generation",
	"ai-timeout":                 "Maximum duration for AI generation",
	"voices-list":                "List installed text-to-speech voices",
	"completion-bash":            "Print bash completion script",
	"completion-zsh":             "Print zsh completion script",
	"completion-args":            "Print flags with descriptions",
}

// PrintCompletionArgs prints all CLI flags with descriptions in {param}:{desc} format.
func PrintCompletionArgs() {
	for flag, desc := range completionFlags {
		fmt.Printf("%s:%s\n", flag, desc)
	}
}

// PrintBashCompletion prints a bash completion script to stdout.
func PrintBashCompletion() {
	script := `# SynapSeq bash completion
_synapseq_completion() {
    local cur opts

    COMPREPLY=()
    cur="${COMP_WORDS[COMP_CWORD]}"

    if [[ "$cur" == -* ]]; then
        opts=$(
            "$(basename "${COMP_WORDS[0]}")" -completion-args 2>/dev/null \
            | sed 's/:.*//' \
            | sed 's/^/-/' \
            | tr '\n' ' '
        )

        COMPREPLY=( $(compgen -W "$opts" -- "$cur") )
        return 0
    fi

    COMPREPLY=( $(compgen -f -- "$cur") )
    return 0
}

complete -F _synapseq_completion synapseq
`
	fmt.Print(script)
}

// PrintZshCompletion prints a zsh completion script to stdout.
func PrintZshCompletion() {
	script := `# SynapSeq zsh completion
_synapseq_completion() {
    local -a opts

    if [[ "$words[CURRENT]" == -* ]]; then
        opts=(
            $(
                "$(basename "$words[1]")" -completion-args 2>/dev/null \
                | sed 's/:.*//' \
                | sed 's/^/-/'
            )
        )

        _describe 'synapseq flags' opts
        return 0
    fi

    _files
}

compdef _synapseq_completion synapseq
`
	fmt.Print(script)
}
