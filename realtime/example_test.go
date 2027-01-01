// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package realtime_test

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/synapseq-foundation/synapseq/v4/core"
	"github.com/synapseq-foundation/synapseq/v4/realtime"
)

func ExampleStartPlayback() {
	loaded, err := core.NewAppContext().LoadFile("input.spsq")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	playback, err := realtime.StartPlayback(ctx, loaded)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}

	playback.Mute(1)
	playback.Solo(2)
	playback.Reset()
	if err := playback.Wait(); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
}
