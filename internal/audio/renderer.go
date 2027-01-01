// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package audio

import (
	"context"
	"fmt"
	"io"
	"slices"
	"sync"
	"sync/atomic"

	amb "github.com/synapseq-foundation/synapseq/v4/internal/audio/ambiance"
	"github.com/synapseq-foundation/synapseq/v4/internal/audio/clip"
	efx "github.com/synapseq-foundation/synapseq/v4/internal/audio/effects"
	mus "github.com/synapseq-foundation/synapseq/v4/internal/audio/music"
	"github.com/synapseq-foundation/synapseq/v4/internal/audio/space"
	"github.com/synapseq-foundation/synapseq/v4/internal/audio/speak"
	audiostatus "github.com/synapseq-foundation/synapseq/v4/internal/audio/status"
	audiosync "github.com/synapseq-foundation/synapseq/v4/internal/audio/sync"
	wt "github.com/synapseq-foundation/synapseq/v4/internal/audio/wavetable"
	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

const (
	audioChannels = 2      // Stereo
	audioBitDepth = 16     // 16-bit audio
	audioBitShift = 16     // 16 Bit shift
	audioMaxValue = 32767  // 2^15 - 1
	audioMinValue = -32768 // -2^15
)

// AudioRenderer handle audio generation
type AudioRenderer struct {
	channels         [t.NumberOfChannels]t.Channel
	signals          [t.NumberOfChannels]channelSignalState
	activeChannels   [t.NumberOfChannels]int
	activeCount      int
	hasChannelPlan   bool
	plan             renderPlan
	trackEdits       *TrackEdits
	periods          []t.Period
	waveTables       [][]int
	noiseGenerator   *NoiseGenerator
	syncEngine       *audiosync.Engine
	effectProcessor  *efx.Processor
	spaceProcessor   *space.Processor
	waveDefinitions  []t.WaveformDefinition
	spaceDefinitions []t.SpaceDefinition
	ambianceState    *amb.Runtime
	musicState       *mus.Runtime
	speakState       *speak.Runtime
	clipState        *clip.Runtime

	// Real-time playback state shown by the progress bar; set from other goroutines.
	progressMu sync.Mutex
	progress   *audiostatus.Progress
	paused     bool
	volume     int
	muteMask   atomic.Uint32
	soloMask   atomic.Uint32

	// Embedding options
	*AudioRendererOptions
}

// AudioRendererOptions holds options for the audio renderer
type AudioRendererOptions struct {
	SampleRate   int
	Volume       int
	Ambiance     map[string]string
	Music        map[string]string
	Clip         map[string]string
	StatusOutput io.Writer
	Colors       bool
	Progress     bool
	// PlaybackControls selects the playback key hints in the progress bar.
	PlaybackControls audiostatus.PlaybackControls
	Waveforms        []t.WaveformDefinition
	Transitions      []t.TransitionDefinition
	Spaces           []t.SpaceDefinition
	// Synthesize overrides the native speech engine (tests).
	Synthesize speak.SynthesizeFunc
}

// NewAudioRenderer creates a new AudioRenderer instance
func NewAudioRenderer(p []t.Period, ar *AudioRendererOptions) (*AudioRenderer, error) {
	if ar == nil {
		return nil, fmt.Errorf("audio renderer options cannot be nil")
	}

	if ar.SampleRate <= 0 {
		return nil, fmt.Errorf("invalid sample rate: %d", ar.SampleRate)
	}

	if ar.Volume < 0 || ar.Volume > 100 {
		return nil, fmt.Errorf("volume must be between 0 and 100, got %d", ar.Volume)
	}

	if len(p) == 0 {
		return nil, fmt.Errorf("no periods defined in the sequence")
	}

	waveforms, err := wt.Compile(ar.Waveforms)
	if err != nil {
		return nil, err
	}
	if err := validateRendererWaveforms(p, waveforms); err != nil {
		return nil, err
	}
	spaces, err := space.Compile(ar.Spaces, ar.SampleRate)
	if err != nil {
		return nil, err
	}
	if err := validateRendererSpaces(p, spaces); err != nil {
		return nil, err
	}

	ambianceState, err := amb.NewRuntime(p, ar.Ambiance, ar.SampleRate, func(paths []string, sampleRate int) (amb.SampleAudio, error) {
		return amb.NewLazyAudio(paths, sampleRate)
	})
	if err != nil {
		return nil, err
	}
	musicState, err := mus.NewRuntime(p, ar.Music, ar.SampleRate, func(paths []string, sampleRate int) (mus.SampleAudio, error) {
		return mus.NewLazyAudio(paths, sampleRate)
	})
	if err != nil {
		ambianceState.Close()
		return nil, err
	}
	clipState, err := clip.NewRuntime(p, ar.Clip, ar.SampleRate)
	if err != nil {
		ambianceState.Close()
		musicState.Close()
		return nil, err
	}
	synthesize := ar.Synthesize
	if synthesize == nil {
		synthesize = speak.Native
	}
	speakState, err := speak.NewRuntime(context.Background(), p, ar.SampleRate, synthesize)
	if err != nil {
		ambianceState.Close()
		musicState.Close()
		clipState.Close()
		return nil, err
	}

	renderer := &AudioRenderer{
		volume:               100,
		plan:                 compileRenderPlanWithWaveformsAndTransitions(p, ar.SampleRate, waveforms, ar.Transitions),
		periods:              p,
		waveTables:           waveforms.Tables,
		waveDefinitions:      ar.Waveforms,
		spaceDefinitions:     ar.Spaces,
		noiseGenerator:       NewNoiseGenerator(),
		ambianceState:        ambianceState,
		musicState:           musicState,
		speakState:           speakState,
		clipState:            clipState,
		AudioRendererOptions: ar,
	}
	renderer.effectProcessor = efx.NewProcessor(renderer.SampleRate, renderer.waveTables)
	renderer.spaceProcessor = space.NewProcessor(renderer.SampleRate, spaces)
	renderer.syncEngine = audiosync.NewEngine(renderer.SampleRate, func(ch int, periodIdx int, trackType t.TrackType) {
		if renderer.ambianceState != nil {
			renderer.ambianceState.UpdateChannelIndex(ch, periodIdx, trackType)
		}
		if renderer.musicState != nil {
			renderer.musicState.UpdateChannelIndex(ch, periodIdx, trackType)
		}
		if renderer.speakState != nil {
			renderer.speakState.UpdateChannelIndex(ch, periodIdx, trackType)
		}
		if renderer.clipState != nil {
			renderer.clipState.UpdateChannelIndex(ch, periodIdx, trackType)
		}
	})
	renderer.syncEngine.ResetEffect = func(ch int) {
		renderer.effectProcessor.ResetShift(ch)
		renderer.ambianceState.ResetDoppler(ch)
		renderer.musicState.ResetDoppler(ch)
		renderer.speakState.ResetDoppler(ch)
		renderer.clipState.ResetDoppler(ch)
	}
	renderer.syncEngine.ResetSpace = renderer.spaceProcessor.Reset

	return renderer, nil
}

// EnableTrackEdits attaches a live editor before rendering starts.
func (r *AudioRenderer) EnableTrackEdits() *TrackEdits {
	r.periods = slices.Clone(r.periods)
	r.plan.periods = r.periods
	r.waveTables = append(r.waveTables, make([][]int, t.NumberOfChannels)...)
	r.effectProcessor.SetWaveTables(r.waveTables)
	r.trackEdits = &TrackEdits{
		plan: &r.plan, renderer: r, waveSlot: len(r.waveTables) - t.NumberOfChannels,
		wavePoints: make(map[t.WaveformName][]float64), spacePoints: make(map[t.SpaceName][]t.SpacePoint),
	}
	for _, definition := range r.waveDefinitions {
		r.trackEdits.wavePoints[definition.Name] = definition.Points
	}
	for _, definition := range append(t.BuiltinSpaceDefinitions(), r.spaceDefinitions...) {
		r.trackEdits.spacePoints[definition.Name] = definition.Points
	}
	return r.trackEdits
}

func validateRendererWaveforms(periods []t.Period, registry *wt.Registry) error {
	for periodIndex := range periods {
		for channel := range t.NumberOfChannels {
			tracks := []t.Track{
				periods[periodIndex].TrackStart[channel],
				periods[periodIndex].TrackEnd[channel],
				periods[periodIndex].CrossfadeOut[channel].Track,
				periods[periodIndex].CrossfadeIn[channel].Track,
			}
			for _, track := range tracks {
				if _, ok := registry.Lookup(track.Waveform); !ok {
					return fmt.Errorf("unknown waveform %q in rendering period %d channel %d", track.Waveform, periodIndex, channel+1)
				}
			}
		}
	}
	return nil
}

func validateRendererSpaces(periods []t.Period, registry *space.Registry) error {
	for periodIndex := range periods {
		for channel := range t.NumberOfChannels {
			tracks := []t.Track{
				periods[periodIndex].TrackStart[channel],
				periods[periodIndex].TrackEnd[channel],
				periods[periodIndex].CrossfadeOut[channel].Track,
				periods[periodIndex].CrossfadeIn[channel].Track,
			}
			for _, track := range tracks {
				if track.Space.Active() && !registry.Has(track.Space.Name) {
					return fmt.Errorf("unknown space %q in rendering period %d channel %d", track.Space.Name, periodIndex, channel+1)
				}
			}
		}
	}
	return nil
}

// Render generates the audio and passes buffers to the consume function
func (r *AudioRenderer) Render(consume func(samples []int) error) error {
	defer func() {
		if r.ambianceState != nil {
			r.ambianceState.Close()
		}
		r.musicState.Close()
		r.speakState.Close()
		r.clipState.Close()
	}()

	runtime := newRenderRuntime(r, consume)
	return runtime.run()
}

// SetPaused marks real-time playback as paused or resumed in the progress bar.
// It may be called from any goroutine.
func (r *AudioRenderer) SetPaused(paused bool) {
	r.progressMu.Lock()
	r.paused = paused
	progress := r.progress
	r.progressMu.Unlock()
	if progress != nil {
		progress.SetPaused(paused)
	}
}

// SetPlaybackVolume shows the real-time playback volume percentage in the
// progress bar. It is unrelated to the sequence volume applied while mixing.
// It may be called from any goroutine.
func (r *AudioRenderer) SetPlaybackVolume(percent int) {
	r.progressMu.Lock()
	r.volume = percent
	progress := r.progress
	r.progressMu.Unlock()
	if progress != nil {
		progress.SetVolume(percent)
	}
}

// ToggleMute toggles mute for 1-based channel ch (1..t.NumberOfChannels).
// Out-of-range channel numbers are ignored. It may be called from any goroutine.
func (r *AudioRenderer) ToggleMute(ch int) {
	if !validChannelNumber(ch) {
		return
	}
	muteMask := toggleChannelBit(&r.muteMask, ch)
	r.notifyChannelMix(muteMask, r.soloMask.Load())
}

// ToggleSolo toggles solo for 1-based channel ch (1..t.NumberOfChannels).
// Out-of-range channel numbers are ignored. It may be called from any goroutine.
func (r *AudioRenderer) ToggleSolo(ch int) {
	if !validChannelNumber(ch) {
		return
	}
	soloMask := toggleChannelBit(&r.soloMask, ch)
	r.notifyChannelMix(r.muteMask.Load(), soloMask)
}

// ResetChannelMix clears all channel mutes and solos.
// It may be called from any goroutine.
func (r *AudioRenderer) ResetChannelMix() {
	r.muteMask.Store(0)
	r.soloMask.Store(0)
	r.notifyChannelMix(0, 0)
}

// Muted reports whether 1-based channel ch is muted.
// Out-of-range channel numbers return false.
func (r *AudioRenderer) Muted(ch int) bool {
	if !validChannelNumber(ch) {
		return false
	}
	return r.muteMask.Load()&(uint32(1)<<(ch-1)) != 0
}

// Soloed reports whether 1-based channel ch is soloed.
// Out-of-range channel numbers return false.
func (r *AudioRenderer) Soloed(ch int) bool {
	if !validChannelNumber(ch) {
		return false
	}
	return r.soloMask.Load()&(uint32(1)<<(ch-1)) != 0
}

// ChannelMixState returns the current mute and solo bitmasks (bits 0..15 for channels 1..16).
func (r *AudioRenderer) ChannelMixState() (muteMask, soloMask uint32) {
	return r.muteMask.Load(), r.soloMask.Load()
}

func validChannelNumber(ch int) bool {
	return ch >= 1 && ch <= t.NumberOfChannels
}

func toggleChannelBit(mask *atomic.Uint32, ch int) uint32 {
	bit := uint32(1) << (ch - 1)
	for {
		cur := mask.Load()
		next := cur ^ bit
		if mask.CompareAndSwap(cur, next) {
			return next
		}
	}
}

func (r *AudioRenderer) notifyChannelMix(muteMask, soloMask uint32) {
	r.progressMu.Lock()
	progress := r.progress
	r.progressMu.Unlock()
	if progress != nil {
		progress.SetChannelMix(muteMask, soloMask)
	}
}

// attachProgress registers the progress bar that SetPaused, SetPlaybackVolume,
// and channel mix controls update, and applies their current state.
func (r *AudioRenderer) attachProgress(progress *audiostatus.Progress) {
	r.progressMu.Lock()
	defer r.progressMu.Unlock()
	r.progress = progress
	progress.SetPaused(r.paused)
	progress.SetVolume(r.volume)
	progress.SetChannelMix(r.muteMask.Load(), r.soloMask.Load())
}
