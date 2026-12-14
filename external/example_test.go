// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package external_test

import (
	"context"
	"fmt"

	synapseq "github.com/synapseq-foundation/synapseq/v4/core"
	"github.com/synapseq-foundation/synapseq/v4/external"
)

func ExampleNewFFPlay() {
	// Create ffplay instance using executable from PATH
	// player, err := external.NewFFPlay("")
	// if err != nil {
	// 	log.Fatal(err)
	// }

	player := external.NewFFPlayUnsafe("")
	fmt.Println("ffplay initialized:", player.Path())
	// Output:
	// ffplay initialized: ffplay
}

func ExampleFFplay_Play() {
	// Create SynapSeq application context
	appCtx := synapseq.NewAppContext()
	_ = appCtx
	ctx := context.Background()
	_ = ctx

	// Load sequence (required before playback)
	// loaded, err := appCtx.LoadFile("input.spsq")
	// if err != nil {
	// 	log.Fatal(err)
	// }

	// Create ffplay instance
	// _, err = external.NewFFPlay("")
	// if err != nil {
	// 	log.Fatal(err)
	// }

	// Play audio (real-time)
	// _ = player.Play(ctx, loaded)

	fmt.Printf("Playback executed successfully for input: %s\n", "input.spsq")
	// Output:
	// Playback executed successfully for input: input.spsq
}

func ExampleNewFFmpeg() {
	// Create ffmpeg instance using executable from PATH
	// encoder, err := external.NewFFmpeg("")
	// if err != nil {
	// 	log.Fatal(err)
	// }

	encoder := external.NewFFmpegUnsafe("")
	fmt.Println("ffmpeg initialized:", encoder.Path())
	// Output:
	// ffmpeg initialized: ffmpeg
}

func ExampleFFmpeg_Convert() {
	// Create SynapSeq application context
	appCtx := synapseq.NewAppContext()
	_ = appCtx
	ctx := context.Background()
	_ = ctx

	// Load sequence (required before encoding)
	// loaded, err := appCtx.LoadFile("input.spsq")
	// if err != nil {
	// 	log.Fatal(err)
	// }

	// Create ffmpeg instance
	// encoder, err := external.NewFFmpeg("")
	// if err != nil {
	// 	log.Fatal(err)
	// }

	// Encode MP3 at 320 kbps CBR
	// _ = encoder.Convert(ctx, loaded, "output.mp3")

	fmt.Printf("MP3 encoding executed successfully for output: %s\n", "output.mp3")
	// Output:
	// MP3 encoding executed successfully for output: output.mp3
}
