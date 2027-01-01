// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/synapseq-foundation/synapseq/v4/ai"
	"github.com/synapseq-foundation/synapseq/v4/internal/cli"
)

var promptDurationPattern = regexp.MustCompile(`(?i)\b(\d+)\s*(hours?|hrs?|h|minutes?|mins?|m)\b`)

const (
	defaultAITimeout     = 5 * time.Minute
	defaultAITemperature = 1
)

func runAI(ctx context.Context, prompt string, args []string, opts *cli.CLIOptions, statusWriter, outputWriter io.Writer) error {
	if opts == nil {
		return fmt.Errorf("CLI options are nil")
	}
	if strings.TrimSpace(prompt) == "" {
		return fmt.Errorf("AI prompt cannot be empty")
	}
	if len(args) > 1 {
		return fmt.Errorf("invalid AI generation arguments\nUsage: synapseq -ai <prompt> [output.spsq|-]")
	}
	outputPath := aiOutputPath(prompt)
	if len(args) == 1 {
		outputPath = args[0]
	}
	if outputPath != "-" && !strings.EqualFold(filepath.Ext(outputPath), ".spsq") {
		return fmt.Errorf("SPSQ output must use the .spsq extension: %q", outputPath)
	}
	if outputPath != "-" {
		if err := ensureAIOutputAvailable(outputPath); err != nil {
			return err
		}
	}

	temperature, err := cliAITemperature(opts.AITemperature, os.Getenv("SYNAPSEQ_AI_TEMPERATURE"))
	if err != nil {
		return err
	}
	timeout, err := cliAITimeout(opts.AITimeout, os.Getenv("SYNAPSEQ_AI_TIMEOUT"))
	if err != nil {
		return err
	}

	appCtx := newAppContext(outputPath, statusWriter, opts)
	progress := startAIProgress(statusWriter, opts.Quiet)

	loaded, err := ai.Generate(ctx, appCtx, prompt, &ai.Options{
		Model:       opts.AIModel,
		BaseURL:     opts.AIBaseURL,
		Provider:    ai.Provider(opts.AIProvider),
		Temperature: temperature,
		Timeout:     timeout,
	})
	progress.Stop()
	if err != nil {
		return err
	}

	content := loaded.RawContent()
	if outputPath == "-" {
		if outputWriter == nil {
			return fmt.Errorf("SPSQ output writer is nil")
		}
		_, err := outputWriter.Write(content)
		return err
	}
	if err := writeNewAISequence(outputPath, content); err != nil {
		return err
	}
	if !opts.Quiet && statusWriter != nil {
		_, err := fmt.Fprintln(statusWriter, cli.SuccessText("Generated:"), cli.Command(outputPath))
		return err
	}

	return nil
}

func cliAITemperature(value, environment string) (float64, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		value = strings.TrimSpace(environment)
	}
	if value == "" {
		return defaultAITemperature, nil
	}

	temperature, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid AI temperature %q: %w", value, err)
	}

	if err := validateCLIAITemperature(temperature); err != nil {
		return 0, err
	}

	return temperature, nil
}

func validateCLIAITemperature(temperature float64) error {
	if temperature < 0 || temperature > 2 {
		return fmt.Errorf("AI temperature must be between 0 and 2")
	}

	return nil
}

func cliAITimeout(value, environment string) (time.Duration, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		value = strings.TrimSpace(environment)
	}
	if value == "" {
		return defaultAITimeout, nil
	}

	timeout, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("invalid AI timeout %q: %w", value, err)
	}
	if timeout <= 0 {
		return 0, fmt.Errorf("AI timeout must be greater than zero")
	}

	return timeout, nil
}

func aiOutputPath(prompt string) string {
	duration := promptDuration(prompt)
	words := strings.FieldsFunc(strings.ToLower(prompt), func(r rune) bool {
		return r < 'a' || r > 'z'
	})

	ignored := map[string]bool{
		"a": true, "an": true, "and": true, "create": true, "generate": true,
		"for": true, "hour": true, "hours": true, "minute": true, "minutes": true,
		"of": true, "sequence": true, "the": true,
	}
	nameParts := []string{}
	for _, word := range words {
		if !ignored[word] {
			nameParts = append(nameParts, word)
		}
	}
	if len(nameParts) == 0 {
		nameParts = append(nameParts, "generated")
	}
	if duration != "" {
		nameParts = append(nameParts, duration)
	}

	name := strings.Join(nameParts, "-")
	if len(name) > 48 {
		name = name[:48]
		name = strings.TrimRight(name, "-")
	}

	return name + ".spsq"
}

func promptDuration(prompt string) string {
	matches := promptDurationPattern.FindStringSubmatch(prompt)
	if len(matches) != 3 {
		return ""
	}

	unit := strings.ToLower(matches[2])
	if strings.HasPrefix(unit, "h") {
		return matches[1] + "h"
	}

	return matches[1] + "m"
}

func writeNewAISequence(outputPath string, content []byte) error {
	file, err := os.OpenFile(outputPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		if os.IsExist(err) {
			return fmt.Errorf("AI output already exists: %q", outputPath)
		}
		return fmt.Errorf("write generated sequence %q: %w", outputPath, err)
	}
	defer file.Close()

	if _, err := file.Write(content); err != nil {
		return fmt.Errorf("write generated sequence %q: %w", outputPath, err)
	}

	return nil
}

func ensureAIOutputAvailable(outputPath string) error {
	_, err := os.Lstat(outputPath)
	if err == nil {
		return fmt.Errorf("AI output already exists: %q", outputPath)
	}
	if !os.IsNotExist(err) {
		return fmt.Errorf("check AI output %q: %w", outputPath, err)
	}

	return nil
}
