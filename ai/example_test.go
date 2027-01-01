// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package ai_test

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/synapseq-foundation/synapseq/v4/ai"
	"github.com/synapseq-foundation/synapseq/v4/core"
)

func ExampleGenerate() {
	// SYNAPSEQ_AI_API_KEY is required by ai.Generate.
	if os.Getenv("SYNAPSEQ_AI_API_KEY") == "" {
		return
	}

	app := core.NewAppContext()
	loaded, err := ai.Generate(context.Background(), app, "Generate a 10 minute relaxation sequence", &ai.Options{
		Model:       "local-model",
		BaseURL:     "http://localhost:1234",
		Temperature: 1,
		Timeout:     time.Minute,
	})
	if err != nil {
		log.Fatal(err)
	}

	// AI validates the response before returning it.
	fmt.Print(string(loaded.RawContent()))
}
