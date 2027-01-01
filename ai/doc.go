// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

/*
Package ai generates and validates SPSQ sequences from natural-language prompts.

# AI Generation

Use Generate to generate and validate an SPSQ sequence. The default
provider uses an OpenAI-compatible chat completion API and requires
SYNAPSEQ_AI_API_KEY. Model and API host default to gpt-4.1-mini and the OpenAI
API; configure a local or alternate provider through Options or the
SYNAPSEQ_AI_MODEL and SYNAPSEQ_AI_BASE_URL environment variables. Provider
defaults to ProviderDefault. Set it to ProviderAppleFoundation to use
Apple's local Foundation Models through fmgo in darwin/arm64 builds; it requires
macOS 27 or later, uses the system model by default, and does not require an API
key or host. Other builds return an unsupported-provider error.
Temperature applies only to the default provider. Set Options.Timeout to a
positive time.Duration appropriate for the calling application.

	app := core.NewAppContext()
	loaded, err := ai.Generate(context.Background(), app, "Generate a 10 minute relaxation sequence", &ai.Options{
	    Model:   "local-model",
	    BaseURL: "http://localhost:1234",
	    Temperature: 1,
	    Timeout: time.Minute,
	})
	if err != nil {
	    log.Fatal(err)
	}
	content := loaded.RawContent()

Generate returns an error when the API request fails, the request cannot be
understood, or the model response is not valid SPSQ. No output file is created
by this API; callers can inspect RawContent or render the returned
LoadedContext as usual. Generate accepts a context.Context for cancellation and
automatically asks the model to repair invalid SPSQ responses up to two times.
English prompts that use supported mental-state or profile terms also
receive semantic validation of beat ranges, carriers, and timeline progression.

# Migration

Replace app.AI(ctx, prompt, options) with ai.Generate(ctx, app, prompt, options).
Use ai.Options and ai.Provider in place of core.AIOptions and core.AIProvider.
*/
package ai
