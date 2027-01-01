// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package realtime

import "time"

// Period identifies the active period and its total duration in this session.
type Period struct {
	Index       int
	Duration    time.Duration
	Steps       int
	MaxSteps    int
	CurvePoints []float64
}
