// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package sequence

import (
	"bufio"
	"bytes"

	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

// SequenceFile represents a sequence file
type SequenceFile struct {
	currentLine       string         // Current line in the file
	currentLineNumber int            // Current line number
	scanner           *bufio.Scanner // Scanner for reading the file
}

// NewSequenceFile creates a new sequence file
func NewSequenceFile(data []byte) *SequenceFile {
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Buffer(make([]byte, 4*1024), t.MaxTextFileSize+2)
	return &SequenceFile{
		scanner: scanner,
	}
}

// Err returns any error that stopped scanning the sequence.
func (sf *SequenceFile) Err() error {
	if sf.scanner == nil {
		return nil
	}
	return sf.scanner.Err()
}

// NextLine advances to the next line in the sequence file
func (sf *SequenceFile) NextLine() bool {
	if sf.scanner == nil {
		return false
	}

	if sf.scanner.Scan() {
		sf.currentLine = sf.scanner.Text()
		sf.currentLineNumber++
		return true
	}
	return false
}

// CurrentLine returns the current line in the sequence file
func (sf *SequenceFile) CurrentLine() string {
	return sf.currentLine
}

// CurrentLineNumber returns the current line number in the sequence file
func (sf *SequenceFile) CurrentLineNumber() int {
	return sf.currentLineNumber
}
