// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package spsq

import t "github.com/synapseq-foundation/synapseq/v4/internal/types"

// Preset builds the tracks for one named .spsq preset.
type Preset struct {
	builder *Builder
	name    string
	index   int
}

// NewPreset creates a new preset with the given name.
func (b *Builder) NewPreset(name string) *Preset {
	if index := b.presetIndex(name); index >= 0 {
		b.presets[index].tracks = []t.Track{}
		return &Preset{builder: b, name: name, index: index}
	}

	index := len(b.presets)
	b.presets = append(b.presets, presetEntry{name: name, tracks: []t.Track{}})
	b.presetNames[name] = index
	return &Preset{builder: b, name: name, index: index}
}

// Tone adds a pure tone track.
func (p *Preset) Tone(carrier float64) *Preset {
	return p.addTrack(t.Track{
		Type:     t.TrackPureTone,
		Carrier:  carrier,
		Waveform: t.WaveformSine,
	})
}

// Ambiance adds an ambiance track.
func (p *Preset) Ambiance(name string) *Preset {
	return p.addTrack(t.Track{
		Type:       t.TrackAmbiance,
		SourceName: name,
		Waveform:   t.WaveformSine,
	})
}

// Music adds a music track.
func (p *Preset) Music(name string) *Preset {
	return p.addTrack(t.Track{
		Type:       t.TrackMusic,
		SourceName: name,
		Waveform:   t.WaveformSine,
	})
}

// Clip adds a clip track that plays once at its period start. Use Delay,
// Repeat and Every to schedule it.
func (p *Preset) Clip(name string) *Preset {
	return p.addTrack(t.Track{
		Type:       t.TrackClip,
		SourceName: name,
		Waveform:   t.WaveformSine,
	})
}

// Delay sets the seconds the last clip or speak track waits after its period starts.
func (p *Preset) Delay(seconds float64) *Preset {
	if track := p.scheduledTrack(); track != nil {
		track.Schedule.Delay = seconds
	}
	return p
}

// Repeat sets how many extra times the last clip or speak track plays.
func (p *Preset) Repeat(count int) *Preset {
	if track := p.scheduledTrack(); track != nil {
		track.Schedule.Repeat = count
	}
	return p
}

// Every sets the seconds of silence after each play of the last clip or speak
// track before it repeats.
func (p *Preset) Every(seconds float64) *Preset {
	if track := p.scheduledTrack(); track != nil {
		track.Schedule.Every = seconds
	}
	return p
}

func (p *Preset) scheduledTrack() *t.Track {
	if track := p.lastTrack(); track != nil && (track.Type == t.TrackClip || track.Type == t.TrackSpeak) {
		return track
	}
	return nil
}

// Speak adds a text-to-speech track that plays once at its period start. Use
// Delay, Repeat and Every to schedule it.
func (p *Preset) Speak(text string) *Preset {
	return p.addTrack(t.Track{
		Type:     t.TrackSpeak,
		Speech:   t.Speech{Text: text},
		Waveform: t.WaveformSine,
	})
}

// Voice sets the voice of the last speak track.
func (p *Preset) Voice(name string) *Preset {
	if track := p.speakTrack(); track != nil {
		track.Speech.Voice = name
	}
	return p
}

// SpeechSpeed sets the speed multiplier (0.5 to 2) of the last speak track.
func (p *Preset) SpeechSpeed(value float64) *Preset {
	if track := p.speakTrack(); track != nil {
		track.Speech.Speed = value
	}
	return p
}

// SpeakConfig sets the post-processing config of the last speak track: a
// built-in name (none, soft, warm, calm, deep) or one registered with
// Builder.SpeakConfig. Load reports an unknown name.
func (p *Preset) SpeakConfig(name string) *Preset {
	if track := p.speakTrack(); track != nil {
		track.Speech.Config = t.SpeechConfig{Name: name}
	}
	return p
}

func (p *Preset) speakTrack() *t.Track {
	if track := p.lastTrack(); track != nil && track.Type == t.TrackSpeak {
		return track
	}
	return nil
}

// White adds a white noise track.
func (p *Preset) White(smooth float64) *Preset {
	return p.addTrack(t.Track{
		Type:        t.TrackWhiteNoise,
		NoiseSmooth: smooth,
	})
}

// Pink adds a pink noise track.
func (p *Preset) Pink(smooth float64) *Preset {
	return p.addTrack(t.Track{
		Type:        t.TrackPinkNoise,
		NoiseSmooth: smooth,
	})
}

// Brown adds a brown noise track.
func (p *Preset) Brown(smooth float64) *Preset {
	return p.addTrack(t.Track{
		Type:        t.TrackBrownNoise,
		NoiseSmooth: smooth,
	})
}

// Sine sets the waveform of the last track to sine.
func (p *Preset) Sine() *Preset {
	return p.setWaveform(t.WaveformSine)
}

// Square sets the waveform of the last track to square.
func (p *Preset) Square() *Preset {
	return p.setWaveform(t.WaveformSquare)
}

// Triangle sets the waveform of the last track to triangle.
func (p *Preset) Triangle() *Preset {
	return p.setWaveform(t.WaveformTriangle)
}

// Sawtooth sets the waveform of the last track to sawtooth.
func (p *Preset) Sawtooth() *Preset {
	return p.setWaveform(t.WaveformSawtooth)
}

// Waveform sets the waveform of the last track by name.
func (p *Preset) Waveform(name string) *Preset {
	return p.setWaveform(t.WaveformName(name))
}

// Binaural converts the last tone track to a binaural beat.
func (p *Preset) Binaural(beat float64) *Preset {
	track := p.lastTrack()
	if track == nil {
		return p
	}

	if track.Type != t.TrackBinauralBeat {
		track.ToneModifier = nil
	}
	track.Type = t.TrackBinauralBeat
	track.Resonance = beat
	return p
}

// LeftRight places the higher binaural frequency on the left (the default).
// It leaves the preset unchanged unless its last track is binaural.
func (p *Preset) LeftRight() *Preset {
	return p.setBinauralMode(t.BinauralLeftRight)
}

// RightLeft places the higher binaural frequency on the right.
// It leaves the preset unchanged unless its last track is binaural.
func (p *Preset) RightLeft() *Preset {
	return p.setBinauralMode(t.BinauralRightLeft)
}

func (p *Preset) setBinauralMode(mode t.BinauralMode) *Preset {
	track := p.lastTrack()
	if track == nil || track.Type != t.TrackBinauralBeat {
		return p
	}
	track.ToneModifier = t.BinauralModifier{Mode: mode}
	return p
}

// Monaural converts the last tone track to a monaural beat.
func (p *Preset) Monaural(beat float64) *Preset {
	track := p.lastTrack()
	if track == nil {
		return p
	}

	track.Type = t.TrackMonauralBeat
	track.ToneModifier = nil
	track.Resonance = beat
	return p
}

// Box converts the last tone track to a Harmonic Box X beat.
func (p *Preset) Box(beat float64) *Preset {
	track := p.lastTrack()
	if track == nil {
		return p
	}

	track.Type = t.TrackHarmonicBox
	track.ToneModifier = nil
	track.Resonance = beat
	return p
}

// Isochronic converts the last tone track to an isochronic beat.
func (p *Preset) Isochronic(beat float64) *Preset {
	track := p.lastTrack()
	if track == nil {
		return p
	}

	if track.Type != t.TrackIsochronicBeat {
		track.ToneModifier = nil
	}
	track.Type = t.TrackIsochronicBeat
	track.Resonance = beat
	return p
}

// Pan adds a pan effect to the last track.
func (p *Preset) Pan(value float64) *Preset {
	return p.setEffect(t.EffectPan, value)
}

// Modulation adds a modulation effect to the last track.
func (p *Preset) Modulation(value float64) *Preset {
	return p.setEffect(t.EffectModulation, value)
}

// Doppler adds a doppler effect to the last track.
func (p *Preset) Doppler(value float64) *Preset {
	return p.setEffect(t.EffectDoppler, value)
}

// Shift adds a symmetric stereo frequency shift effect to the last track.
func (p *Preset) Shift(value float64) *Preset {
	return p.setEffect(t.EffectShift, value)
}

// Prism adds a centred Harmonic Box X style frequency split effect to the last track.
func (p *Preset) Prism(value float64) *Preset {
	return p.setEffect(t.EffectPrism, value)
}

// Intensity sets the effect intensity on the last track.
func (p *Preset) Intensity(value float64) *Preset {
	track := p.lastTrack()
	if track == nil {
		return p
	}

	track.Effect.Intensity = t.IntensityPercentToRaw(value)
	return p
}

// Orbit moves the last track in a wide circle around the head.
func (p *Preset) Orbit() *Preset {
	return p.setSpace(t.SpaceOrbit)
}

// Spiral moves the last track twice around the head while rising from below
// to above and returning.
func (p *Preset) Spiral() *Preset {
	return p.setSpace(t.SpaceSpiral)
}

// Eight moves the last track in a figure eight crossing in front of the face.
func (p *Preset) Eight() *Preset {
	return p.setSpace(t.SpaceEight)
}

// Zen moves the last track in a close circle around the head.
func (p *Preset) Zen() *Preset {
	return p.setSpace(t.SpaceZen)
}

// Space moves the last track along a spatial path by name.
func (p *Preset) Space(name string) *Preset {
	return p.setSpace(t.SpaceName(name))
}

// Speed sets the spatial movement speed (0 to 100) of the last track.
func (p *Preset) Speed(value float64) *Preset {
	track := p.lastTrack()
	if track == nil {
		return p
	}

	track.Space.Speed = value
	return p
}

// Amplitude sets the left and optional right amplitude of the last track.
func (p *Preset) Amplitude(left float64, right ...float64) *Preset {
	track := p.lastTrack()
	if track == nil {
		return p
	}

	track.Amplitude = t.AmplitudePercentToRaw(left)
	if len(right) > 0 {
		track.Amplitude[1] = t.AmplitudePercentToRawChannel(right[0])
	}
	return p
}

// addTrack adds a track to the current preset.
func (p *Preset) addTrack(track t.Track) *Preset {
	if p == nil || p.builder == nil || !p.valid() {
		return p
	}

	p.builder.presets[p.index].tracks = append(p.builder.presets[p.index].tracks, track)
	return p
}

// setWaveform sets the waveform of the last track.
func (p *Preset) setWaveform(waveform t.WaveformName) *Preset {
	track := p.lastTrack()
	if track == nil {
		return p
	}

	track.Waveform = waveform
	return p
}

// setSpace sets the spatial path of the last track.
func (p *Preset) setSpace(name t.SpaceName) *Preset {
	track := p.lastTrack()
	if track == nil {
		return p
	}

	track.Space.Name = name
	return p
}

// setEffect sets the effect type and value on the last track.
func (p *Preset) setEffect(effect t.EffectType, value float64) *Preset {
	track := p.lastTrack()
	if track == nil {
		return p
	}

	track.Effect.Type = effect
	track.Effect.Value = value
	return p
}

// lastTrack returns the last track in the current preset.
func (p *Preset) lastTrack() *t.Track {
	if p == nil || p.builder == nil || !p.valid() {
		return nil
	}

	tracks := p.builder.presets[p.index].tracks
	if len(tracks) == 0 {
		return nil
	}

	return &p.builder.presets[p.index].tracks[len(tracks)-1]
}

// valid returns whether the preset is valid (i.e. the index is within bounds and the name matches).
func (p *Preset) valid() bool {
	return p.index >= 0 && p.index < len(p.builder.presets) && p.builder.presets[p.index].name == p.name
}

// presetIndex returns the index of the given preset name, or -1 if not found.
func (b *Builder) presetIndex(name string) int {
	if b.presetNames == nil {
		b.presetNames = make(map[string]int, len(b.presets))
		for index, preset := range b.presets {
			b.presetNames[preset.name] = index
		}
	}
	index, ok := b.presetNames[name]
	if !ok || index < 0 || index >= len(b.presets) || b.presets[index].name != name {
		return -1
	}
	return index
}

// Standard selects the original envelope on the last isochronic track.
// Missing or incompatible tracks are left unchanged.
func (p *Preset) Standard() *Preset { return p.setIsochronicMode(t.IsochronicStandard) }

// Short selects half-width pulses at 75 percent envelope gain.
// Missing or incompatible tracks are left unchanged.
func (p *Preset) Short() *Preset { return p.setIsochronicMode(t.IsochronicShort) }
func (p *Preset) setIsochronicMode(mode t.IsochronicMode) *Preset {
	track := p.lastTrack()
	if track == nil || track.Type != t.TrackIsochronicBeat {
		return p
	}
	track.ToneModifier = t.IsochronicModifier{Mode: mode}
	return p
}

// Wide selects a fixed envelope over 75 percent of each cycle at full gain.
// Missing or incompatible tracks are left unchanged.
func (p *Preset) Wide() *Preset { return p.setIsochronicMode(t.IsochronicWide) }
