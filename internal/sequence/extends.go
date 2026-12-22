// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package sequence

import (
	"fmt"
	"path/filepath"

	r "github.com/synapseq-foundation/synapseq/v4/internal/resource"
	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

// extends loads preset and option definitions from a .spsc file.
func extends(fileName string) (*t.Extends, error) {
	extendsConfig, _, err := extendsWithLimit(fileName, int64(t.MaxTextFileSize))
	return extendsConfig, err
}

func extendsWithLimit(fileName string, maxSize int64) (*t.Extends, int64, error) {
	rawContent, err := r.GetTextFileWithLimit(fileName, maxSize)
	if err != nil {
		return nil, 0, err
	}

	absInputFile, err := filepath.Abs(fileName)
	if err != nil {
		return nil, 0, fmt.Errorf("cannot resolve absolute path: %w", err)
	}

	baseDir := filepath.Dir(absInputFile)
	extendsConfig, err := parseExtendsContent(rawContent, absInputFile, baseDir)
	if err != nil {
		return nil, 0, err
	}
	return extendsConfig, int64(len(rawContent)), nil
}
