// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"fmt"
	"io"
	"sort"
	"text/tabwriter"

	nativespeech "github.com/synapseq-foundation/native-speech"

	"github.com/synapseq-foundation/synapseq/v4/internal/diag"
)

// runVoicesList prints the voices usable with speak tracks.
func runVoicesList(out io.Writer) error {
	if !nativespeech.Supported() {
		return diag.Validation("no speech engine is available: speak tracks need macOS, Windows, or Linux with espeak-ng installed")
	}
	voices, err := nativespeech.Voices()
	if err != nil {
		return diag.Wrap(diag.KindIO, "failed to list voices", err)
	}
	sort.SliceStable(voices, func(i, j int) bool {
		if voices[i].Language != voices[j].Language {
			return voices[i].Language < voices[j].Language
		}
		return voices[i].Name < voices[j].Name
	})

	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "NAME\tLANGUAGE\tGENDER\tQUALITY")
	for _, v := range voices {
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", v.Name, v.Language, v.Gender, v.Quality)
	}
	return w.Flush()
}
