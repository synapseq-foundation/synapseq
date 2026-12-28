// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package lsp

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/synapseq-foundation/synapseq/v4/internal/diag"
	types "github.com/synapseq-foundation/synapseq/v4/internal/types"
	"go.lsp.dev/protocol"
	"go.lsp.dev/uri"
)

func TestSyntaxDiagnosticsContinueAfterInvalidLines(t *testing.T) {
	diagnostics := syntaxDiagnostics("@volum 80\n  tone\n00:00 invalid")
	if len(diagnostics) != 3 {
		t.Fatalf("diagnostics = %d, want 3", len(diagnostics))
	}
	for index, diagnostic := range diagnostics {
		if diagnostic.Range.Start.Line != uint32(index) {
			t.Fatalf("diagnostic %d line = %d, want %d", index, diagnostic.Range.Start.Line, index)
		}
	}
}

func TestValidateDocumentUsesSyntaxOnlyForUntitledBuffer(t *testing.T) {
	diagnostics := validateDocument(document{
		uri:  uri.MustParse("untitled:scratch.spsq"),
		text: "@ambiance rain audio/rain\n",
	})
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %v, want no filesystem diagnostics", diagnostics)
	}
}

func TestValidateDocumentRejectsOversizedText(t *testing.T) {
	diagnostics := validateDocument(document{
		uri:  uri.MustParse("untitled:oversized.spsq"),
		text: strings.Repeat(" ", types.MaxTextFileSize+1),
	})
	if len(diagnostics) != 1 || !strings.Contains(fmt.Sprint(diagnostics[0].Message), "1 MiB size limit") {
		t.Fatalf("diagnostics = %v, want one 1 MiB size diagnostic", diagnostics)
	}
}

func TestDiagnosticUsesUTF16Columns(t *testing.T) {
	diagnostic := toProtocolDiagnostic(
		parseDiagnostic(6, 7),
		"😀 bad",
	)
	if diagnostic.Range.Start.Character != 3 {
		t.Fatalf("start character = %d, want 3", diagnostic.Range.Start.Character)
	}
}

func TestInitializeAdvertisesSemanticTokens(t *testing.T) {
	result, err := (&server{}).Initialize(t.Context(), &protocol.InitializeParams{})
	if err != nil {
		t.Fatalf("Initialize() error = %v", err)
	}
	provider, ok := result.Capabilities.SemanticTokensProvider.(*protocol.SemanticTokensOptions)
	if !ok {
		t.Fatalf("semantic token provider = %T, want *protocol.SemanticTokensOptions", result.Capabilities.SemanticTokensProvider)
	}
	if !slices.Equal(provider.Legend.TokenTypes, semanticTokenLegend) {
		t.Fatalf("semantic token legend = %v, want %v", provider.Legend.TokenTypes, semanticTokenLegend)
	}
}

func TestSemanticTokensClassifySPSQSyntax(t *testing.T) {
	data := semanticTokenData("# sessão 😀\n@ambiance rain audio/rain\nfocus\n  tone 220 binaural 8 amplitude left 20 right 30\n00:00:00 focus smooth 4")
	got := decodeSemanticTokenData(data)
	want := []semanticToken{
		{line: 0, start: 0, length: 11, tokenType: semanticTokenComment},
		{line: 1, start: 0, length: 9, tokenType: semanticTokenKeyword},
		{line: 1, start: 10, length: 4, tokenType: semanticTokenVariable},
		{line: 1, start: 15, length: 10, tokenType: semanticTokenString},
		{line: 2, start: 0, length: 5, tokenType: semanticTokenVariable},
		{line: 3, start: 2, length: 4, tokenType: semanticTokenKeyword},
		{line: 3, start: 7, length: 3, tokenType: semanticTokenNumber},
		{line: 3, start: 11, length: 8, tokenType: semanticTokenKeyword},
		{line: 3, start: 20, length: 1, tokenType: semanticTokenNumber},
		{line: 3, start: 22, length: 9, tokenType: semanticTokenParameter},
		{line: 3, start: 32, length: 4, tokenType: semanticTokenParameter},
		{line: 3, start: 37, length: 2, tokenType: semanticTokenNumber},
		{line: 3, start: 40, length: 5, tokenType: semanticTokenParameter},
		{line: 3, start: 46, length: 2, tokenType: semanticTokenNumber},
		{line: 4, start: 0, length: 8, tokenType: semanticTokenNumber},
		{line: 4, start: 9, length: 5, tokenType: semanticTokenVariable},
		{line: 4, start: 15, length: 6, tokenType: semanticTokenKeyword},
		{line: 4, start: 22, length: 1, tokenType: semanticTokenNumber},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("semantic tokens = %#v, want %#v", got, want)
	}
}

func TestSemanticTokensUseUTF16Columns(t *testing.T) {
	tokens := semanticTokens("  😀 tone 220")
	if tokens[0].start != 2 || tokens[0].length != 2 {
		t.Fatalf("emoji token = %#v, want UTF-16 width 2", tokens[0])
	}
	if tokens[1].start != 5 {
		t.Fatalf("tone start = %d, want 5", tokens[1].start)
	}
}

func TestSemanticTokensClassifyOptionPathsWithoutSeparators(t *testing.T) {
	tokens := semanticTokens("@extends common\n@music ocean library")
	if tokens[1].tokenType != semanticTokenString {
		t.Fatalf("extends path token type = %d, want string", tokens[1].tokenType)
	}
	if tokens[4].tokenType != semanticTokenString {
		t.Fatalf("music path token type = %d, want string", tokens[4].tokenType)
	}
}

func TestSemanticTokensFullUsesOpenDocument(t *testing.T) {
	documentURI := uri.MustParse("untitled:semantic.spsq")
	server := &server{
		documents: map[uri.URI]document{
			documentURI: {
				uri:  documentURI,
				text: "focus",
			},
		},
	}
	result, err := server.SemanticTokensFull(t.Context(), &protocol.SemanticTokensParams{
		TextDocument: protocol.TextDocumentIdentifier{URI: documentURI},
	})
	if err != nil {
		t.Fatalf("SemanticTokensFull() error = %v", err)
	}
	if !slices.Equal(result.Data, []uint32{0, 0, 5, semanticTokenVariable, 0}) {
		t.Fatalf("semantic token data = %v", result.Data)
	}
}

func TestCompletionIncludesDeclaredSymbols(t *testing.T) {
	items := complete("@ambiance rain audio/rain\nfocus\n00:00:00 ", protocol.Position{
		Line:      2,
		Character: 9,
	})
	labels := make([]string, 0, len(items))
	for _, item := range items {
		labels = append(labels, item.Label)
	}
	if !strings.Contains(strings.Join(labels, ","), "focus") {
		t.Fatalf("completion labels = %v, want focus", labels)
	}
}

func TestAmplitudeCompletionSupportsStereoForm(t *testing.T) {
	if got := trackCompletions([]string{types.KeywordTone, "220", types.KeywordAmplitude}, symbols{}); !slices.Equal(got, []string{types.KeywordLeft}) {
		t.Fatalf("amplitude completion = %v, want left", got)
	}
	if got := trackCompletions([]string{types.KeywordTone, "220", types.KeywordAmplitude, types.KeywordLeft, "20"}, symbols{}); !slices.Equal(got, []string{types.KeywordRight}) {
		t.Fatalf("left amplitude completion = %v, want right", got)
	}
}

func parseDiagnostic(column, endColumn int) *diag.Diagnostic {
	return diag.Parse("unexpected token").WithSpan(diag.Span{
		Column:    column,
		EndColumn: endColumn,
	})
}

func decodeSemanticTokenData(data []uint32) []semanticToken {
	result := make([]semanticToken, 0, len(data)/5)
	var line uint32
	var start uint32
	for index := 0; index < len(data); index += 5 {
		line += data[index]
		if data[index] == 0 {
			start += data[index+1]
		} else {
			start = data[index+1]
		}
		result = append(result, semanticToken{
			line:      line,
			start:     start,
			length:    data[index+2],
			tokenType: data[index+3],
		})
	}
	return result
}

func TestIsochronicModeEditor(t *testing.T) {
	for _, mode := range []string{"standard", "short", "wide"} {
		if len(syntaxDiagnostics("  tone 220 isochronic "+mode+" 10 amplitude 10")) != 0 {
			t.Fatal("valid mode rejected")
		}
		if semanticTokenType(mode) != semanticTokenKeyword {
			t.Fatal("mode not keyword")
		}
	}
	if len(syntaxDiagnostics("  tone 220 isochronic short amplitude 10")) == 0 {
		t.Fatal("missing beat accepted")
	}
	for _, prefix := range []string{"  tone 220 isochronic ", "  waveform sine tone 220 isochronic "} {
		got := completionValues(prefix, symbols{})
		if !slices.Contains(got, "standard") || !slices.Contains(got, "short") || !slices.Contains(got, "wide") {
			t.Fatal(got)
		}
	}
}

func TestHarmonicBoxEditor(t *testing.T) {
	if len(syntaxDiagnostics("  tone 300 box 10 amplitude 15")) != 0 {
		t.Fatal("valid box rejected")
	}
	for _, line := range []string{
		"  tone 300 box amplitude 15",
		"  tone 300 box left-right 10 amplitude 15",
	} {
		if len(syntaxDiagnostics(line)) == 0 {
			t.Fatalf("invalid box accepted: %q", line)
		}
	}
	path := filepath.Join(t.TempDir(), "box.spsq")
	text := "alpha\n  tone 100 box 50 amplitude 15\n00:00:00 alpha\n00:01:00 alpha\n"
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	diagnostics := validateDocument(document{uri: uri.File(path), text: text})
	if len(diagnostics) == 0 || !strings.Contains(fmt.Sprint(diagnostics[0].Message), "box beat must be < 0.4*carrier") {
		t.Fatalf("diagnostics = %v, want box range diagnostic", diagnostics)
	}
	if semanticTokenType("box") != semanticTokenKeyword {
		t.Fatal("box not keyword")
	}
	if got := completionValues("  tone 300 ", symbols{}); !slices.Contains(got, "box") {
		t.Fatal(got)
	}
	if got := trackCompletions([]string{"tone", "300", "box", "10"}, symbols{}); !slices.Contains(got, "effect") || !slices.Contains(got, "space") {
		t.Fatal(got)
	}
}

func TestPrismEditor(t *testing.T) {
	for _, line := range []string{
		"  tone 240 effect prism 8 intensity 50 amplitude 15",
		"  noise pink effect prism 4 intensity 30 amplitude 20",
		"  tone 240 binaural 8 effect prism 8 intensity 50 amplitude 15",
	} {
		if diagnostics := syntaxDiagnostics(line); len(diagnostics) != 0 {
			t.Fatalf("valid prism rejected: %q: %v", line, diagnostics)
		}
	}
	if len(syntaxDiagnostics("  tone 240 effect prism intensity 50 amplitude 15")) == 0 {
		t.Fatal("prism without value accepted")
	}
	if semanticTokenType("prism") != semanticTokenParameter {
		t.Fatal("prism not highlighted as an effect parameter")
	}
	if got := trackCompletions([]string{"tone", "240", "effect"}, symbols{}); !slices.Contains(got, "prism") || !slices.Contains(got, "doppler") {
		t.Fatal(got)
	}
	if got := trackCompletions([]string{"noise", "pink", "effect"}, symbols{}); !slices.Contains(got, "prism") || slices.Contains(got, "doppler") {
		t.Fatal(got)
	}
}

func TestSemanticTokensClassifySpeak(t *testing.T) {
	got := decodeSemanticTokenData(semanticTokenData(`  speak "Relax now" speed 0.9 voice "Ava (Premium)" amplitude 60`))
	want := []uint32{semanticTokenKeyword, semanticTokenString, semanticTokenParameter, semanticTokenNumber, semanticTokenParameter, semanticTokenString, semanticTokenParameter, semanticTokenNumber}
	if len(got) != len(want) {
		t.Fatalf("semantic tokens = %#v", got)
	}
	for i := range want {
		if got[i].tokenType != want[i] {
			t.Fatalf("token %d type = %d, want %d (%#v)", i, got[i].tokenType, want[i], got)
		}
	}
	if got[1].start != 8 || got[1].length != 11 {
		t.Fatalf("quoted text span = %+v, want start 8 length 11", got[1])
	}
}

func TestSpeakCompletion(t *testing.T) {
	tests := []struct {
		prefix string
		want   []string
	}{
		{`  `, nil},
		{`  speak `, []string{types.KeywordConfig, `""`}},
		{`  speak config `, []string{"none", "soft", "warm", "calm", "deep"}},
		{`  speak config calm `, []string{`""`}},
		{`  speak config calm "Relax." `, []string{types.KeywordDelay, types.KeywordRepeat, types.KeywordEvery, types.KeywordSpeed, types.KeywordVoice, types.KeywordEffect, types.KeywordSpace, types.KeywordAmplitude}},
		{`  speak config calm "Relax." speed 1 `, []string{types.KeywordVoice, types.KeywordEffect, types.KeywordSpace, types.KeywordAmplitude}},
		{`  speak "Relax `, []string{}},
		{`  speak "Relax." `, []string{types.KeywordDelay, types.KeywordRepeat, types.KeywordEvery, types.KeywordSpeed, types.KeywordVoice, types.KeywordEffect, types.KeywordSpace, types.KeywordAmplitude}},
		{`  speak "Relax." delay `, []string{}},
		{`  speak "Relax." delay 2 `, []string{types.KeywordRepeat, types.KeywordEvery, types.KeywordSpeed, types.KeywordVoice, types.KeywordEffect, types.KeywordSpace, types.KeywordAmplitude}},
		{`  speak "Relax." repeat 1 every 3 `, []string{types.KeywordSpeed, types.KeywordVoice, types.KeywordEffect, types.KeywordSpace, types.KeywordAmplitude}},
		{`  speak "Relax." speed 1 `, []string{types.KeywordVoice, types.KeywordEffect, types.KeywordSpace, types.KeywordAmplitude}},
		{`  speak "Relax." voice x `, []string{types.KeywordEffect, types.KeywordSpace, types.KeywordAmplitude}},
		{`  speak "Relax." amplitude `, []string{types.KeywordLeft}},
	}
	for _, tt := range tests {
		got := completionValues(tt.prefix, symbols{})
		if tt.want == nil {
			if !slices.Contains(got, types.KeywordSpeak) {
				t.Fatalf("completion %q = %v, want speak", tt.prefix, got)
			}
			continue
		}
		if !slices.Equal(got, tt.want) && !(len(got) == 0 && len(tt.want) == 0) {
			t.Fatalf("completion %q = %v, want %v", tt.prefix, got, tt.want)
		}
	}
}

func TestSyntaxDiagnosticsAcceptSpeak(t *testing.T) {
	text := "relax\n  speak \"Relax, now.\" speed 0.9 voice \"Ava (Premium)\" amplitude 60\n00:00:00 relax\n00:01:00 relax\n"
	if diagnostics := syntaxDiagnostics(text); len(diagnostics) != 0 {
		t.Fatalf("diagnostics = %+v", diagnostics)
	}
	bad := "relax\n  speak \"Relax amplitude 60\n00:00:00 relax\n00:01:00 relax\n"
	if diagnostics := syntaxDiagnostics(bad); len(diagnostics) == 0 {
		t.Fatal("unterminated speak text must be reported")
	}
}

func TestSemanticTokensClassifySpeakSchedule(t *testing.T) {
	got := decodeSemanticTokenData(semanticTokenData(`  speak "In {x}." delay 2 amplitude 60`))
	want := []semanticToken{
		{line: 0, start: 2, length: 5, tokenType: semanticTokenKeyword},
		{line: 0, start: 8, length: 9, tokenType: semanticTokenString},
		{line: 0, start: 18, length: 5, tokenType: semanticTokenParameter},
		{line: 0, start: 24, length: 1, tokenType: semanticTokenNumber},
		{line: 0, start: 26, length: 9, tokenType: semanticTokenParameter},
		{line: 0, start: 36, length: 2, tokenType: semanticTokenNumber},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("semantic tokens = %#v, want %#v", got, want)
	}
}

func TestValidateDocumentReportsScheduleErrors(t *testing.T) {
	text := "@clip bell bell\nalpha\n  clip bell every 2 amplitude 10\n\n00:00:00 alpha\n00:00:05 alpha\n"
	diagnostics := validateDocument(document{uri: uri.URI("untitled:clip"), text: text})
	if len(diagnostics) != 1 || !strings.Contains(fmt.Sprint(diagnostics[0].Message), "every requires repeat") || diagnostics[0].Range.Start.Line != 2 {
		t.Fatalf("diagnostics = %#v, want clip every error on line 2", diagnostics)
	}
}

func TestSemanticTokensClassifyClip(t *testing.T) {
	got := decodeSemanticTokenData(semanticTokenData("@clip bell sounds/bell\n  clip bell delay 1 repeat 2 every 10 amplitude 60"))
	want := []uint32{
		semanticTokenKeyword, semanticTokenVariable, semanticTokenString,
		semanticTokenKeyword, semanticTokenVariable,
		semanticTokenParameter, semanticTokenNumber,
		semanticTokenParameter, semanticTokenNumber,
		semanticTokenParameter, semanticTokenNumber,
		semanticTokenParameter, semanticTokenNumber,
	}
	if len(got) != len(want) {
		t.Fatalf("semantic tokens = %#v", got)
	}
	for i := range want {
		if got[i].tokenType != want[i] {
			t.Fatalf("token %d type = %d, want %d (%#v)", i, got[i].tokenType, want[i], got)
		}
	}
}

func TestClipCompletion(t *testing.T) {
	index := symbols{clips: []string{"bell"}}
	tests := []struct {
		prefix string
		want   []string
	}{
		{`  clip `, []string{"bell"}},
		{`  clip bell `, []string{types.KeywordDelay, types.KeywordRepeat, types.KeywordEvery, types.KeywordEffect, types.KeywordSpace, types.KeywordAmplitude}},
		{`  clip bell delay `, []string{}},
		{`  clip bell delay 1 `, []string{types.KeywordRepeat, types.KeywordEvery, types.KeywordEffect, types.KeywordSpace, types.KeywordAmplitude}},
		{`  clip bell repeat 2 `, []string{types.KeywordEvery, types.KeywordEffect, types.KeywordSpace, types.KeywordAmplitude}},
		{`  clip bell repeat 2 every 3 `, []string{types.KeywordEffect, types.KeywordSpace, types.KeywordAmplitude}},
		{`  waveform sine clip bell `, []string{types.KeywordDelay, types.KeywordRepeat, types.KeywordEvery, types.KeywordEffect, types.KeywordSpace, types.KeywordAmplitude}},
		{`  clip bell amplitude `, []string{types.KeywordLeft}},
	}
	for _, tt := range tests {
		got := completionValues(tt.prefix, index)
		if !slices.Equal(got, tt.want) && !(len(got) == 0 && len(tt.want) == 0) {
			t.Fatalf("completion %q = %v, want %v", tt.prefix, got, tt.want)
		}
	}
	if got := completionValues("  ", index); !slices.Contains(got, types.KeywordClip) {
		t.Fatalf("track completion = %v, want clip", got)
	}
	if got := completionValues("@", index); !slices.Contains(got, types.KeywordOption+types.KeywordOptionClip) {
		t.Fatalf("option completion = %v, want @clip", got)
	}
	if got := collectSymbols("@clip bell sounds/bell\n").clips; !slices.Equal(got, []string{"bell"}) {
		t.Fatalf("collected clips = %v, want [bell]", got)
	}
}

func TestSpeakConfigCompletionAndTokens(t *testing.T) {
	text := "@speak gentle 30 45 20 -1 25 0.8 1\n\nrelax\n  speak config "
	items := complete(text, protocol.Position{Line: 3, Character: uint32(len("  speak config "))})
	labels := make([]string, 0, len(items))
	for _, item := range items {
		labels = append(labels, item.Label)
	}
	if !slices.Equal(labels, []string{"none", "soft", "warm", "calm", "deep", "gentle"}) {
		t.Fatalf("config completion = %v", labels)
	}
	if !slices.Contains(completionValues("@", symbols{}), types.KeywordOption+types.KeywordOptionSpeak) {
		t.Fatal("expected @speak option completion")
	}

	tokens := semanticTokens("@speak gentle 30 45 20 -1 25 0.8 1\ncalm\n  speak config calm \"A\" amplitude 5\n  speak config gentle \"B\" amplitude 5")
	want := []uint32{
		semanticTokenKeyword, semanticTokenVariable, semanticTokenNumber, semanticTokenNumber, semanticTokenNumber, semanticTokenNumber, semanticTokenNumber, semanticTokenNumber, semanticTokenNumber,
		semanticTokenVariable,
		semanticTokenKeyword, semanticTokenParameter, semanticTokenKeyword, semanticTokenString, semanticTokenParameter, semanticTokenNumber,
		semanticTokenKeyword, semanticTokenParameter, semanticTokenVariable, semanticTokenString, semanticTokenParameter, semanticTokenNumber,
	}
	if len(tokens) != len(want) {
		t.Fatalf("got %d tokens, want %d: %#v", len(tokens), len(want), tokens)
	}
	for i, tokenType := range want {
		if tokens[i].tokenType != tokenType {
			t.Fatalf("token %d type = %d, want %d (%#v)", i, tokens[i].tokenType, tokenType, tokens)
		}
	}
}

func TestSpeakConfigSyntaxDiagnostics(t *testing.T) {
	valid := []string{
		"@speak gentle 30 45 20 -1.5 25 0.8 1",
		"  speak config calm \"Relax.\" amplitude 60",
		"  speak config gentle \"Relax.\" delay 2 speed 0.9 amplitude 60",
	}
	for _, line := range valid {
		if diagnostics := syntaxDiagnostics(line); len(diagnostics) != 0 {
			t.Fatalf("valid line %q rejected: %v", line, diagnostics)
		}
	}
	invalid := []string{
		"@speak calm 0 0 0 0 0 0 0",
		"@speak gentle 0 0 0 0 0 0",
		"@speak gentle 0 0 0 9 0 0 0",
		"@speak gentle 0 0 0 0 0 0 2",
		"  speak config",
		"  speak \"Relax.\" config calm amplitude 60",
	}
	for _, line := range invalid {
		if diagnostics := syntaxDiagnostics(line); len(diagnostics) != 1 {
			t.Fatalf("invalid line %q diagnostics = %v, want one", line, diagnostics)
		}
	}
	path := filepath.Join(t.TempDir(), "speak.spsq")
	unknown := "relax\n  speak config calmm \"Relax.\" amplitude 60\n00:00:00 relax\n00:01:00 relax\n"
	diagnostics := validateDocument(document{uri: uri.File(path), text: unknown})
	if len(diagnostics) != 1 || !strings.Contains(fmt.Sprint(diagnostics[0].Message), `unknown speak config "calmm"`) || diagnostics[0].Range.Start.Character != 15 {
		t.Fatalf("diagnostics = %+v, want unknown speak config at column 15", diagnostics)
	}
}
