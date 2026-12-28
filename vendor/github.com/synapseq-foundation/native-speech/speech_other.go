// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: Apache-2.0

//go:build !darwin && !windows && !linux

package nativespeech

import "context"

func supported() bool { return false }

func voices() ([]Voice, error) {
	return nil, ErrUnsupported
}

func synthesize(context.Context, Request, params) (*PCM, error) {
	return nil, ErrUnsupported
}

func runMain(fn func()) {
	fn()
}
