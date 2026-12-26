// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

//go:build !playable

package info

// NativePlayback reports whether this build plays audio natively (Oto) instead of through ffplay.
const NativePlayback = false
