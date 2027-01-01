// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package ai

import "time"

// Provider selects the compatibility behavior for an AI service.
type Provider string

const (
	// ProviderDefault uses the standard OpenAI-compatible request behavior.
	ProviderDefault Provider = "default"
	// ProviderAppleFoundation uses Apple's local Foundation Models through fmgo.
	ProviderAppleFoundation Provider = "apple-foundation"
)

// Options configures a model used to generate SPSQ text. Empty Model and
// BaseURL values use SYNAPSEQ_AI_MODEL and SYNAPSEQ_AI_BASE_URL, then SynapSeq
// defaults. Provider accepts ProviderDefault, ProviderAppleFoundation, or
// an empty value. Apple Foundation is available only in darwin/arm64 builds,
// uses the local fm command through fmgo, and ignores BaseURL and Temperature. Temperature
// must be between 0 and 2. Timeout must be greater than zero.
type Options struct {
	Model       string
	BaseURL     string
	Provider    Provider
	Temperature float64
	Timeout     time.Duration
}
