// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package audio

import (
	"errors"
	"fmt"
	"math"
	"sync"

	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

type TrackParameter uint8

const (
	AmplitudeLeft TrackParameter = iota + 1
	AmplitudeRight
	CarrierFrequency
	BeatFrequency
	NoiseSmooth
	EffectValue
	EffectIntensity
	SpaceSpeed
	ScheduleDelay
	ScheduleEvery
	ScheduleRepeat
	SpeechSpeed
	parameterCount
)

var ErrTrackUnavailable = errors.New("track is no longer editable")

type EditableTrack struct {
	Period    int
	Channel   int
	Track     t.Track
	Crossfade bool
	Offsets   [parameterCount]float64
}

func (tr EditableTrack) Value(parameter TrackParameter) (float64, bool) {
	switch parameter {
	case AmplitudeLeft:
		return tr.Track.Amplitude[0].ToPercent(), true
	case AmplitudeRight:
		return tr.Track.Amplitude[1].ToPercent(), true
	case CarrierFrequency, BeatFrequency:
		switch tr.Track.Type {
		case t.TrackPureTone:
			return tr.Track.Carrier, parameter == CarrierFrequency
		case t.TrackMonauralBeat, t.TrackBinauralBeat, t.TrackIsochronicBeat, t.TrackHarmonicBox:
			if parameter == BeatFrequency {
				return tr.Track.Resonance, true
			}
			return tr.Track.Carrier, true
		}
	case NoiseSmooth:
		switch tr.Track.Type {
		case t.TrackWhiteNoise, t.TrackPinkNoise, t.TrackBrownNoise:
			return tr.Track.NoiseSmooth, true
		}
	case EffectValue:
		return tr.Track.Effect.Value, tr.Track.Effect.Type != t.EffectOff
	case EffectIntensity:
		return tr.Track.Effect.Intensity.ToPercent(), tr.Track.Effect.Type != t.EffectOff
	case SpaceSpeed:
		return tr.Track.Space.Speed, tr.Track.Space.Active()
	case ScheduleDelay, ScheduleEvery, ScheduleRepeat:
		if tr.Track.Type == t.TrackSpeak || tr.Track.Type == t.TrackClip {
			switch parameter {
			case ScheduleDelay:
				return tr.Track.Schedule.Delay, true
			case ScheduleEvery:
				return tr.Track.Schedule.Every, true
			case ScheduleRepeat:
				return float64(tr.Track.Schedule.Repeat), true
			}
		}
	case SpeechSpeed:
		return tr.Track.Speech.EffectiveSpeed(), tr.Track.Type == t.TrackSpeak
	}
	return 0, false
}

type trackOverrides struct {
	mask   uint16
	values [parameterCount]float64
}

func (overrides trackOverrides) has(parameter TrackParameter) bool {
	return overrides.mask&(1<<parameter) != 0
}

func (overrides trackOverrides) apply(track t.Track, frequencyLimit float64) t.Track {
	original := track
	for parameter := AmplitudeLeft; parameter < parameterCount; parameter++ {
		if !overrides.has(parameter) {
			continue
		}
		base, ok := (EditableTrack{Track: original}).Value(parameter)
		if !ok {
			continue
		}
		low, high := parameterBounds(parameter, frequencyLimit)
		value := min(high, max(low, base+overrides.values[parameter]))
		switch parameter {
		case AmplitudeLeft, AmplitudeRight:
			track.Amplitude[parameter-AmplitudeLeft] = t.AmplitudePercentToRawChannel(value)
		case CarrierFrequency:
			track.Carrier = value
		case BeatFrequency:
			track.Resonance = value
		case NoiseSmooth:
			track.NoiseSmooth = value
		case EffectValue:
			track.Effect.Value = value
		case EffectIntensity:
			track.Effect.Intensity = t.IntensityPercentToRaw(value)
		case SpaceSpeed:
			track.Space.Speed = value
		case ScheduleDelay:
			track.Schedule.Delay = value
		case ScheduleEvery:
			track.Schedule.Every = value
		case ScheduleRepeat:
			track.Schedule.Repeat = int(value)
		case SpeechSpeed:
			track.Speech.Speed = value
		}
	}
	if overrides.has(CarrierFrequency) || overrides.has(BeatFrequency) {
		// A transition can move the other frequency after the edit was made.
		// Keep both oscillators valid without discarding the requested offset.
		factor := 0.0
		switch track.Type {
		case t.TrackBinauralBeat, t.TrackMonauralBeat:
			factor = 0.5
		case t.TrackHarmonicBox:
			factor = 2.5
		}
		if factor != 0 {
			if !overrides.has(BeatFrequency) {
				track.Carrier = max(track.Carrier, math.Nextafter(factor*track.Resonance, math.Inf(1)))
			} else if track.Carrier > 0 {
				track.Resonance = min(track.Resonance, math.Nextafter(track.Carrier/factor, 0))
			} else {
				track.Carrier, track.Resonance = original.Carrier, original.Resonance
			}
		}
	}
	return track
}

func parameterBounds(parameter TrackParameter, frequencyLimit float64) (float64, float64) {
	switch parameter {
	case AmplitudeLeft, AmplitudeRight, NoiseSmooth, EffectIntensity, SpaceSpeed:
		return 0, 100
	case ScheduleDelay:
		return 0, t.MaxScheduleDelay
	case ScheduleEvery:
		return 0, t.MaxScheduleEvery
	case ScheduleRepeat:
		return 0, t.MaxScheduleRepeat
	case SpeechSpeed:
		return t.MinSpeechSpeed, t.MaxSpeechSpeed
	default:
		return 0, frequencyLimit
	}
}

// TrackEdits holds the live state of one renderer. The render loop takes a
// snapshot once per block, before running any DSP or writing PCM.
type TrackEdits struct {
	mu             sync.Mutex
	period         int
	ready          bool
	closed         bool
	tracks         [t.NumberOfChannels]EditableTrack
	edits          [t.NumberOfChannels]trackOverrides
	plan           *renderPlan
	durationPeriod int
	curveSteps     int
	renderer       *AudioRenderer
	waveSlot       int
	wavePoints     map[t.WaveformName][]float64
	spacePoints    map[t.SpaceName][]t.SpacePoint
	shapes         [t.NumberOfChannels]shapeEdit
	states         [t.NumberOfChannels]planChannelState
	curvePoints    []float64
	duration       int
}

func (edits *TrackEdits) Tracks() []EditableTrack {
	edits.mu.Lock()
	defer edits.mu.Unlock()
	if !edits.ready || edits.closed {
		return nil
	}
	tracks := make([]EditableTrack, 0, t.NumberOfChannels)
	for index, track := range edits.tracks {
		if track.Channel != 0 {
			track.Track = edits.edits[index].apply(track.Track, edits.frequencyLimit())
			track.Offsets = edits.edits[index].values
			tracks = append(tracks, track)
		}
	}
	return tracks
}

func (edits *TrackEdits) Set(period, channel int, parameter TrackParameter, value float64) error {
	return edits.update(period, channel, parameter, value, false)
}

func (edits *TrackEdits) Reset(period, channel int, parameter TrackParameter) error {
	return edits.update(period, channel, parameter, 0, true)
}

func (edits *TrackEdits) update(period, channel int, parameter TrackParameter, value float64, reset bool) error {
	edits.mu.Lock()
	defer edits.mu.Unlock()
	if !edits.ready || edits.closed || period != edits.period || !validChannelNumber(channel) {
		return ErrTrackUnavailable
	}
	index := channel - 1
	track := edits.tracks[index]
	if track.Channel == 0 || track.Crossfade {
		return ErrTrackUnavailable
	}
	base, available := track.Value(parameter)
	if !available {
		return fmt.Errorf("parameter %d is unavailable for channel %d", parameter, channel)
	}
	candidate := edits.edits[index]
	if reset {
		candidate.mask &^= 1 << parameter
		candidate.values[parameter] = 0
	} else {
		low, high := parameterBounds(parameter, edits.frequencyLimit())
		if math.IsNaN(value) || value < low || value > high {
			return fmt.Errorf("enter a value between %g and %g", low, high)
		}
		if parameter == ScheduleRepeat && math.Trunc(value) != value {
			return errors.New("repeat requires a whole number")
		}
		candidate.mask |= 1 << parameter
		candidate.values[parameter] = value - base
		if parameter == CarrierFrequency || parameter == BeatFrequency {
			effective := EditableTrack{Track: candidate.apply(track.Track, edits.frequencyLimit())}
			if actual, _ := effective.Value(parameter); math.Abs(actual-value) > 1e-8 {
				return errors.New("carrier and beat are incompatible at this point in the transition")
			}
		}
	}
	edits.edits[index] = candidate
	return nil
}

func (edits *TrackEdits) frequencyLimit() float64 {
	return float64(math.MaxInt/16) / (t.SineTableSize * t.PhasePrecision) * float64(edits.plan.sampleRate)
}

func (edits *TrackEdits) apply(period int, states *[t.NumberOfChannels]planChannelState) {
	edits.mu.Lock()
	defer edits.mu.Unlock()
	edits.period = period
	edits.ready = true
	for index, state := range states {
		edits.states[index] = state
		track := state.track
		if track.Type == t.TrackOff || track.Type == t.TrackSilence {
			edits.tracks[index] = EditableTrack{}
			edits.edits[index] = trackOverrides{}
			edits.shapes[index] = shapeEdit{}
			continue
		}
		// The position processor consumes these two endpoints, including while
		// a path enters/leaves or changes. Report the speed it actually uses.
		switch {
		case state.spaceStart.Active() && state.spaceEnd.Active():
			track.Space.Speed = lerpFloat64(state.spaceStart.Speed, state.spaceEnd.Speed, state.spaceAlpha)
		case state.spaceStart.Active():
			track.Space = state.spaceStart
		case state.spaceEnd.Active():
			track.Space = state.spaceEnd
		}
		previous := edits.tracks[index].Track
		if previous.Type != track.Type || previous.SourceName != track.SourceName ||
			previous.BinauralMode() != track.BinauralMode() || previous.IsochronicMode() != track.IsochronicMode() ||
			previous.Waveform != track.Waveform || previous.Effect.Type != track.Effect.Type ||
			previous.Space.Name != track.Space.Name {
			edits.edits[index] = trackOverrides{}
			edits.shapes[index] = shapeEdit{}
		}
		edits.tracks[index] = EditableTrack{Period: period, Channel: index + 1, Track: track, Crossfade: state.crossfade.Active}
		if state.crossfade.Active {
			edits.edits[index] = trackOverrides{}
			edits.shapes[index] = shapeEdit{}
			continue
		}
		edits.applyShape(index, &states[index])
		overrides := edits.edits[index]
		if overrides.mask == 0 {
			continue
		}
		states[index].track = overrides.apply(track, edits.frequencyLimit())
		if overrides.has(SpaceSpeed) {
			speed := states[index].track.Space.Speed
			if state.spaceStart.Active() {
				states[index].spaceStart.Speed = speed
			}
			if state.spaceEnd.Active() {
				states[index].spaceEnd.Speed = speed
			}
		}
	}
}

// Close rejects commands once rendering is done, even while the device drains.
func (edits *TrackEdits) Close() {
	edits.mu.Lock()
	defer edits.mu.Unlock()
	edits.closed = true
}
