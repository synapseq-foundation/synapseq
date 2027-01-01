// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package realtime

import "github.com/synapseq-foundation/synapseq/v4/internal/audio"

// TrackParameter identifies a numeric control. Frequencies use Hz,
// amplitude and intensity use percentages, and space speed uses 0..100.
type TrackParameter uint8

const (
	AmplitudeLeft    = TrackParameter(audio.AmplitudeLeft)
	AmplitudeRight   = TrackParameter(audio.AmplitudeRight)
	CarrierFrequency = TrackParameter(audio.CarrierFrequency)
	BeatFrequency    = TrackParameter(audio.BeatFrequency)
	NoiseSmooth      = TrackParameter(audio.NoiseSmooth)
	EffectValue      = TrackParameter(audio.EffectValue)
	EffectIntensity  = TrackParameter(audio.EffectIntensity)
	SpaceSpeed       = TrackParameter(audio.SpaceSpeed)
	ScheduleDelay    = TrackParameter(audio.ScheduleDelay)
	ScheduleEvery    = TrackParameter(audio.ScheduleEvery)
	ScheduleRepeat   = TrackParameter(audio.ScheduleRepeat)
	SpeechSpeed      = TrackParameter(audio.SpeechSpeed)
)

// ErrTrackUnavailable indicates that a track reference cannot currently be edited.
var ErrTrackUnavailable = audio.ErrTrackUnavailable

// TrackRef identifies a channel's occurrence within a single playback session.
type TrackRef struct {
	session *Playback
	period  int
	channel int
}

// Track describes an active channel, including the controls it supports.
type Track struct {
	Ref        TrackRef
	Channel    int
	Kind       string
	Effect     string
	Crossfade  bool
	Parameters []Parameter
}

// Parameter reports the current value of an available track control.
type Parameter struct {
	ID    TrackParameter
	Value float64
	// Offset is the requested deviation from the sequence value, before limits are applied.
	Offset float64
}

func (p *Playback) trackSnapshots(edits *audio.TrackEdits) []Track {
	snapshots := edits.Tracks()
	if len(snapshots) == 0 {
		return nil
	}
	tracks := make([]Track, 0, len(snapshots))
	for _, snapshot := range snapshots {
		track := Track{
			Ref:       TrackRef{session: p, period: snapshot.Period, channel: snapshot.Channel},
			Channel:   snapshot.Channel,
			Kind:      snapshot.Track.Type.String(),
			Effect:    snapshot.Track.Effect.Type.String(),
			Crossfade: snapshot.Crossfade,
		}
		for param := AmplitudeLeft; param <= SpeechSpeed; param++ {
			if value, ok := snapshot.Value(audio.TrackParameter(param)); ok {
				track.Parameters = append(track.Parameters, Parameter{ID: param, Value: value, Offset: snapshot.Offsets[param]})
			}
		}
		tracks = append(tracks, track)
	}
	return tracks
}
