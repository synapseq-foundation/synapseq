// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

// Package realtime plays loaded SynapSeq sequences on the default sound device
// through Oto. Native playback requires the playable build tag.
//
// Call StartPlayback to obtain a session, or Play to wait until the sequence
// completes. Cancel the context to stop playback. The process opens the audio
// device once, at the sample rate of its first playback.
//
// Tracks and SetTrackParameter edit numeric controls for the active occurrence
// of a track. The difference from the sequence value follows compatible tracks
// across periods. ResetTrackParameter restores the sequence value for that
// field. Track replacement and crossfades discard the offsets.
//
// Speech speed adjusts the tempo of the synthesized audio without resampling
// its pitch. Delay affects the initial wait. Every and repeat affect upcoming
// plays, including an occurrence whose previous repeat count was exhausted.
//
// To migrate from core, replace loaded.Play(ctx) with Play(ctx, loaded) and
// loaded.StartPlayback(ctx) with StartPlayback(ctx, loaded).
package realtime
