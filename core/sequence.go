// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package core

import (
	"fmt"

	"path/filepath"

	"github.com/synapseq-foundation/synapseq/v4/internal/loaded"
	r "github.com/synapseq-foundation/synapseq/v4/internal/resource"
	seq "github.com/synapseq-foundation/synapseq/v4/internal/sequence"
	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

// LoadFile loads the sequence from the input file.
func (ac *AppContext) LoadFile(path string) (*LoadedContext, error) {
	rawContent, err := r.GetFile(path, t.FormatText)
	if err != nil {
		return nil, fmt.Errorf("error loading sequence file: %v", err)
	}

	absInputFile, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("cannot resolve absolute path: %w", err)
	}

	sequence, err := seq.LoadTextSequence(rawContent, absInputFile, filepath.Dir(absInputFile))
	if err != nil {
		return nil, err
	}

	return loaded.New(sequence, ac.renderStatus()), nil
}

// LoadContent loads the sequence from raw text content.
func (ac *AppContext) LoadContent(content string) (*LoadedContext, error) {
	sequence, err := seq.LoadTextSequence([]byte(content), "", "")
	if err != nil {
		return nil, err
	}

	return loaded.New(sequence, ac.renderStatus()), nil
}
