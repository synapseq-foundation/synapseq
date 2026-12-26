// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package lsp

import (
	"slices"
	"testing"

	types "github.com/synapseq-foundation/synapseq/v4/internal/types"
	"go.lsp.dev/protocol"
)

func TestSpaceSyntaxDiagnostics(t *testing.T) {
	valid := []string{
		"@space drift -100 0 0 0 100 0 100 0 0 0 -100 0",
		"  tone 300 binaural 10 effect modulation 10 intensity 40 space orbit speed 3.5 amplitude 25",
		"  noise pink space eight speed 40 amplitude 4.5",
		"  ambiance rain space spiral speed 10 amplitude 30",
		"  music calm space zen speed 0 amplitude 20",
	}
	for _, line := range valid {
		if diagnostics := syntaxDiagnostics(line); len(diagnostics) != 0 {
			t.Fatalf("valid line %q rejected: %v", line, diagnostics)
		}
	}

	invalid := []string{
		"@space drift 0 0 100",
		"@space orbit 0 0 0 100 0 0",
		"  noise pink space orbit amplitude 5",
		"  noise pink space orbit speed 120 amplitude 5",
		"  noise pink amplitude 5 space orbit speed 1",
	}
	for _, line := range invalid {
		if diagnostics := syntaxDiagnostics(line); len(diagnostics) != 1 {
			t.Fatalf("invalid line %q diagnostics = %v, want one", line, diagnostics)
		}
	}
}

func TestSpaceCompletion(t *testing.T) {
	index := collectSymbols("@space drift 0 0 0 100 0 0\n")
	tests := []struct {
		fields []string
		want   []string
	}{
		{[]string{"noise", "pink", "space"}, append(types.BuiltinSpaceNames(), "drift")},
		{[]string{"noise", "pink", "space", "orbit"}, []string{types.KeywordSpeed}},
		{[]string{"noise", "pink", "space", "orbit", "speed"}, []string{}},
		{[]string{"noise", "pink", "space", "orbit", "speed", "10"}, []string{types.KeywordAmplitude}},
	}
	for _, test := range tests {
		if got := trackCompletions(test.fields, index); !slices.Equal(got, test.want) {
			t.Fatalf("completion for %v = %v, want %v", test.fields, got, test.want)
		}
	}

	for _, fields := range [][]string{
		{"noise", "pink", "smooth", "20"},
		{"tone", "220"},
		{"tone", "220", "binaural", "8"},
		{"tone", "220", "isochronic", "wide", "8"},
		{"noise", "pink", "effect", "pan", "1", "intensity", "50"},
	} {
		if got := trackCompletions(fields, index); !slices.Contains(got, types.KeywordSpace) {
			t.Fatalf("completion for %v = %v, want space", fields, got)
		}
	}

	items := complete("@", protocol.Position{Line: 0, Character: 1})
	found := false
	for _, item := range items {
		found = found || item.Label == types.KeywordOption+types.KeywordOptionSpace
	}
	if !found {
		t.Fatal("expected @space option completion")
	}
}

func TestSpaceSemanticTokens(t *testing.T) {
	tokens := semanticTokens("@space drift 0 0 0 100 0 0\n  noise pink space orbit speed 3.5 amplitude 5")
	want := map[int]uint32{
		0:  semanticTokenKeyword,
		1:  semanticTokenVariable,
		2:  semanticTokenNumber,
		7:  semanticTokenNumber,
		10: semanticTokenParameter,
		11: semanticTokenKeyword,
		12: semanticTokenParameter,
		13: semanticTokenNumber,
	}
	for index, tokenType := range want {
		if tokens[index].tokenType != tokenType {
			t.Fatalf("token %d type = %d, want %d (%#v)", index, tokens[index].tokenType, tokenType, tokens)
		}
	}
}
