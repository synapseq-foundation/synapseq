// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"context"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/synapseq-foundation/synapseq/v4/internal/textstyle"
	"github.com/synapseq-foundation/synapseq/v4/realtime"
	"golang.org/x/term"
)

const (
	enterEditorScreen = "\x1b[?1049h\x1b[?25l"
	leaveEditorScreen = "\x1b[?25h\x1b[?1049l"
)

// playbackScreen serializes status writes with the editor's alternate screen.
// Fd allows the existing progress renderer to continue measuring the terminal.
type playbackScreen struct {
	file     *os.File
	mu       sync.Mutex
	open     bool
	deferred []byte
	progress bool
}

func (screen *playbackScreen) Fd() uintptr { return screen.file.Fd() }

func (screen *playbackScreen) Write(data []byte) (int, error) {
	screen.mu.Lock()
	defer screen.mu.Unlock()
	if screen.open {
		if screen.progress {
			screen.deferred = screen.deferred[:0]
		}
		screen.deferred = append(screen.deferred, data...)
		return len(data), nil
	}
	return screen.file.Write(data)
}

func (screen *playbackScreen) draw(frame string) {
	screen.mu.Lock()
	defer screen.mu.Unlock()
	if !screen.open {
		_, _ = io.WriteString(screen.file, enterEditorScreen)
		screen.open = true
	}
	_, _ = io.WriteString(screen.file, frame)
}

func (screen *playbackScreen) close() {
	screen.mu.Lock()
	defer screen.mu.Unlock()
	if screen.open {
		_, _ = io.WriteString(screen.file, leaveEditorScreen)
		screen.open = false
		if len(screen.deferred) > 0 {
			_, _ = screen.file.Write(screen.deferred)
			screen.deferred = nil
		}
	}
}

type trackEditorPlayback interface {
	Tracks() []realtime.Track
	SetTrackParameter(realtime.TrackRef, realtime.TrackParameter, float64) error
	ResetTrackParameter(realtime.TrackRef, realtime.TrackParameter) error
	CurrentPeriod() (realtime.Period, bool)
	StepPeriodDuration(int, int) error
	StepPeriodCurve(int, int, int) error
	TrackShape(realtime.TrackRef) (realtime.TrackShape, error)
	StepTrackShape(realtime.TrackRef, int, int, int) error
}

type editorMode uint8

const (
	editorClosed editorMode = iota
	editorTracks
	editorParameters
	editorValue
	editorPeriod
	editorWaveform
	editorPath
)

type editorKey uint8

const (
	editorUp editorKey = iota + 128
	editorDown
	editorLeft
	editorRight
)

type playbackEditor struct {
	playback    trackEditorPlayback
	mode        editorMode
	track       int
	parameter   int
	selected    realtime.TrackRef
	periodIndex int
	fieldIndex  int
	value       string
	message     string
}

func (editor *playbackEditor) refresh() []realtime.Track {
	tracks := editor.playback.Tracks()
	editor.track = min(editor.track, max(0, len(tracks)-1))
	if editor.mode == editorParameters || editor.mode == editorValue || editor.mode == editorWaveform || editor.mode == editorPath {
		for index, track := range tracks {
			if track.Ref == editor.selected && !track.Crossfade {
				editor.track = index
				editor.parameter = min(editor.parameter, max(0, len(track.Parameters)-1))
				return tracks
			}
		}
		editor.mode = editorTracks
		editor.message = "Track changed. Select a track."
	}
	return tracks
}

func (editor *playbackEditor) handle(key editorKey) {
	mode := editor.mode
	if mode == editorPeriod {
		editor.handlePeriod(key)
		return
	}
	if mode == editorTracks && (key == 't' || key == 'T') {
		if period, ok := editor.playback.CurrentPeriod(); ok {
			editor.mode, editor.periodIndex, editor.fieldIndex = editorPeriod, period.Index, 0
			editor.message = ""
		} else {
			editor.message = "Waiting for an active period."
		}
		return
	}
	tracks := editor.refresh()
	if editor.mode != mode && key != keyEsc {
		return
	}
	if mode == editorWaveform || mode == editorPath {
		editor.handleShape(key)
		return
	}
	switch key {
	case keyEsc:
		editor.mode--
		editor.message = ""
		return
	}
	if len(tracks) == 0 {
		return
	}
	track := tracks[editor.track]
	switch editor.mode {
	case editorTracks:
		switch key {
		case editorUp:
			editor.track = max(0, editor.track-1)
		case editorDown:
			editor.track = min(len(tracks)-1, editor.track+1)
		case '\r', '\n':
			if track.Crossfade {
				editor.message = "Track is in a crossfade."
				return
			}
			editor.selected, editor.parameter, editor.mode = track.Ref, 0, editorParameters
			editor.message = ""
		}
	case editorParameters:
		parameter := track.Parameters[editor.parameter]
		switch key {
		case editorUp:
			editor.parameter = max(0, editor.parameter-1)
		case editorDown:
			editor.parameter = min(len(track.Parameters)-1, editor.parameter+1)
		case 'w', 'W', 's', 'S':
			editor.openShape(track.Ref, key == 'w' || key == 'W')
		case 'r', 'R':
			if err := editor.playback.ResetTrackParameter(track.Ref, parameter.ID); err != nil {
				editor.message = err.Error()
			} else {
				editor.message = ""
			}
		case editorLeft, editorRight:
			_, _, step := parameterDisplay(parameter.ID, track.Effect)
			if key == editorLeft {
				step = -step
			}
			value := max(0, math.Round((parameter.Value+step)*1000)/1000)
			switch parameter.ID {
			case realtime.AmplitudeLeft, realtime.AmplitudeRight, realtime.NoiseSmooth, realtime.EffectIntensity, realtime.SpaceSpeed:
				value = min(100, value)
			case realtime.SpeechSpeed:
				value = min(2, max(.5, value))
			}
			editor.apply(track, parameter.ID, value)
		case '\r', '\n':
			editor.mode = editorValue
			editor.value = ""
			editor.message = ""
		}
	case editorValue:
		switch key {
		case '\r', '\n':
			value, err := strconv.ParseFloat(editor.value, 64)
			if err != nil {
				editor.message = "Enter a numeric value."
				return
			}
			if editor.apply(track, track.Parameters[editor.parameter].ID, value) {
				editor.mode = editorParameters
			}
		case 8, 127:
			if len(editor.value) > 0 {
				editor.value = editor.value[:len(editor.value)-1]
			}
		default:
			if len(editor.value) < 32 && strings.ContainsRune("0123456789.+-eE", rune(key)) {
				editor.value += string(rune(key))
			}
		}
	}
}

func (editor *playbackEditor) handlePeriod(key editorKey) {
	period, ok := editor.playback.CurrentPeriod()
	if !ok || period.Index != editor.periodIndex {
		editor.mode, editor.message = editorTracks, "Period changed."
		return
	}
	count := 1
	if period.MaxSteps > 0 {
		count++
	}
	count += max(0, len(period.CurvePoints)-2)
	editor.handleNumericFields(key, count, editorTracks, func(index, step int) error {
		if index == 0 {
			return editor.playback.StepPeriodDuration(period.Index, step)
		}
		point := index
		if period.MaxSteps > 0 {
			point--
			if point == 0 {
				point = -1
			}
		}
		return editor.playback.StepPeriodCurve(period.Index, point, step)
	})
}

func (editor *playbackEditor) openShape(ref realtime.TrackRef, waveform bool) {
	shape, err := editor.playback.TrackShape(ref)
	switch {
	case err != nil:
		editor.message = err.Error()
	case waveform && len(shape.Waveform) == 0:
		editor.message = "W requires a stable custom waveform."
	case !waveform && len(shape.Path) == 0:
		editor.message = "S requires a stable spatial path."
	case waveform:
		editor.mode, editor.fieldIndex, editor.message = editorWaveform, 0, ""
	default:
		editor.mode, editor.fieldIndex, editor.message = editorPath, 0, ""
	}
}

func (editor *playbackEditor) handleShape(key editorKey) {
	shape, err := editor.playback.TrackShape(editor.selected)
	if err != nil {
		editor.mode, editor.message = editorParameters, err.Error()
		return
	}
	count := len(shape.Waveform)
	if editor.mode == editorPath {
		count = 3 * len(shape.Path)
	}
	editor.handleNumericFields(key, count, editorParameters, func(index, step int) error {
		point, axis := index, -1
		if editor.mode == editorPath {
			point, axis = index/3, index%3
		}
		return editor.playback.StepTrackShape(editor.selected, point, axis, step)
	})
}

func (editor *playbackEditor) handleNumericFields(key editorKey, count int, back editorMode, apply func(int, int) error) {
	editor.fieldIndex = min(editor.fieldIndex, max(0, count-1))
	switch key {
	case keyEsc:
		editor.mode, editor.message = back, ""
	case editorUp:
		editor.fieldIndex = max(0, editor.fieldIndex-1)
	case editorDown:
		editor.fieldIndex = min(max(0, count-1), editor.fieldIndex+1)
	case editorLeft, editorRight:
		if count == 0 {
			return
		}
		step := 1
		if key == editorLeft {
			step = -1
		}
		editor.message = ""
		if err := apply(editor.fieldIndex, step); err != nil {
			editor.message = err.Error()
		}
	}
}

func (editor *playbackEditor) apply(track realtime.Track, parameter realtime.TrackParameter, value float64) bool {
	if err := editor.playback.SetTrackParameter(track.Ref, parameter, value); err != nil {
		editor.message = err.Error()
		return false
	}
	editor.message = ""
	return true
}

func parameterDisplay(param realtime.TrackParameter, effect string) (label, unit string, step float64) {
	switch param {
	case realtime.AmplitudeLeft:
		return "Amplitude left", "%", 1
	case realtime.AmplitudeRight:
		return "Amplitude right", "%", 1
	case realtime.CarrierFrequency:
		return "Carrier", " Hz", 1
	case realtime.BeatFrequency:
		return "Beat", " Hz", 0.1
	case realtime.NoiseSmooth:
		return "Noise smoothing", "%", 1
	case realtime.EffectValue:
		return effect + " rate", " Hz", 0.1
	case realtime.EffectIntensity:
		return effect + " intensity", "%", 1
	case realtime.SpaceSpeed:
		return "Space speed", "", 1
	case realtime.ScheduleDelay:
		return "Delay", " s", .1
	case realtime.ScheduleEvery:
		return "Every", " s", .1
	case realtime.ScheduleRepeat:
		return "Repeat", "", 1
	case realtime.SpeechSpeed:
		return "Speech speed", "×", .05
	}
	return "", "", 0
}

func (editor *playbackEditor) frame(width, height int) string {
	tracks := editor.refresh()
	var frame strings.Builder
	frame.WriteString("\x1b[H\x1b[J")
	boxWidth := min(width-3, 94)
	if height < 5 || boxWidth < 18 {
		frame.WriteString(editorFit("Esc Close", max(0, width-1)))
		return frame.String()
	}

	title := "Edit tracks"
	hint := "↑↓ Select · Enter Track · T Period · Esc Close"
	shortHint := "T Period · Esc"
	type field struct{ label, value string }
	var fields []field
	selected := editor.track
	switch {
	case editor.mode == editorPeriod:
		period, ok := editor.playback.CurrentPeriod()
		if !ok || period.Index != editor.periodIndex {
			editor.mode = editorTracks
			editor.message = "Period changed."
			return editor.frame(width, height)
		}
		title = fmt.Sprintf("Period %02d", period.Index+1)
		hint, shortHint = "↑↓ Select · ←→ Adjust · Esc Back", "←→ Adjust · Esc"
		fields = []field{{label: "Duration (±1m)", value: period.Duration.String()}}
		if period.MaxSteps > 0 {
			fields = append(fields, field{"Steps", fmt.Sprintf("%d / %d", period.Steps, period.MaxSteps)})
		}
		for i := 1; i < len(period.CurvePoints)-1; i++ {
			fields = append(fields, field{fmt.Sprintf("Curve point %d", i+1), fmt.Sprintf("%.0f%%", 100*period.CurvePoints[i])})
		}
		selected = min(editor.fieldIndex, len(fields)-1)
	case editor.mode == editorWaveform || editor.mode == editorPath:
		shape, err := editor.playback.TrackShape(editor.selected)
		if err != nil {
			editor.mode, editor.message = editorParameters, err.Error()
			return editor.frame(width, height)
		}
		hint, shortHint = "↑↓ Select · ←→ Adjust · Esc Back", "←→ Adjust · Esc"
		title = "Waveform points"
		if editor.mode == editorWaveform {
			for i, value := range shape.Waveform {
				fields = append(fields, field{fmt.Sprintf("Point %d", i+1), fmt.Sprintf("%+.2f", value)})
			}
		} else {
			title = "Spatial path points"
			for i, point := range shape.Path {
				for axis, value := range point {
					fields = append(fields, field{fmt.Sprintf("Point %d · %c", i+1, "XYZ"[axis]), fmt.Sprintf("%+.2f", value)})
				}
			}
		}
		selected = min(editor.fieldIndex, max(0, len(fields)-1))
	case len(tracks) == 0:
		fields = []field{{label: "Waiting for an active track"}}
		selected = -1
	case editor.mode == editorTracks:
		for _, track := range tracks {
			value := track.Kind
			if track.Crossfade {
				value += " (crossfade)"
			}
			fields = append(fields, field{fmt.Sprintf("Channel %02d", track.Channel), value})
		}
	default:
		track := tracks[editor.track]
		title = fmt.Sprintf("Channel %02d · %s", track.Channel, track.Kind)
		hint = "↑↓ Select · ←→ Adjust · Enter Type · R Reset · Esc Back"
		shortHint = "W/S · Esc"
		if editor.mode != editorValue {
			hint += " · W Waveform · S Path"
			shortHint = "W Wave · S Path · Esc"
		}
		selected = editor.parameter
		for index, param := range track.Parameters {
			label, unit, _ := parameterDisplay(param.ID, track.Effect)
			format := "%.2f%s"
			if param.ID == realtime.ScheduleRepeat {
				format = "%.0f%s"
			}
			value := fmt.Sprintf(format, param.Value, unit)
			if param.Offset != 0 {
				value += fmt.Sprintf(" (%s)", fmt.Sprintf("%+g", math.Round(param.Offset*10000)/10000)+unit)
			}
			if index == selected && editor.mode == editorValue {
				value = editor.value + "▏"
				hint = "Enter Apply · Esc Cancel"
				shortHint = "Enter · Esc"
			}
			fields = append(fields, field{label, value})
		}
	}

	indent := strings.Repeat(" ", (width-boxWidth)/2)
	border := func(left, right, label string, style func(string) string) {
		label = strings.TrimRight(editorFit(label, boxWidth-6), " ")
		fill := boxWidth - 2 - len([]rune(label)) - 2
		frame.WriteString(indent + textstyle.Muted(left+"─") + " " + style(label) + " " + textstyle.Muted(strings.Repeat("─", fill-1)+right) + "\r\n")
	}
	line := func(content string) {
		frame.WriteString(indent + textstyle.Muted("│") + content + textstyle.Muted("│") + "\r\n")
	}
	inner := boxWidth - 2
	rowCount := height - 3
	if editor.message != "" {
		rowCount--
	}
	first := max(0, selected-rowCount+1)
	end := min(len(fields), first+rowCount)
	boxHeight := end - first + 2
	if editor.message != "" {
		boxHeight++
	}
	frame.WriteString(strings.Repeat("\r\n", (height-boxHeight)/2))
	border("╭", "╮", title, textstyle.Title)
	for index := first; index < end; index++ {
		field := fields[index]
		if field.value == "" {
			line(textstyle.Muted(editorFit("  "+field.label, inner)))
			continue
		}
		marker := "  "
		style := textstyle.Command
		if index == selected {
			marker = "› "
			style = textstyle.Section
		}
		labelWidth := min(24, inner/2)
		valueWidth := inner - labelWidth - 7
		value := editorFit(field.value, valueWidth)
		if editor.mode == editorValue && index == selected {
			runes := []rune(field.value)
			if len(runes) > valueWidth {
				value = string(runes[len(runes)-valueWidth:])
			}
		}
		line(style(marker) + editorFit(field.label, labelWidth) + style("[ "+value+" ]") + " ")
	}
	if editor.message != "" {
		line(textstyle.ErrorText(editorFit("  "+editor.message, inner)))
	}
	if len([]rune(hint)) > boxWidth-6 {
		hint = shortHint
	}
	border("╰", "╯", hint, textstyle.Muted)
	return frame.String()
}

func editorFit(value string, width int) string {
	runes := []rune(value)
	if len(runes) > width {
		return string(runes[:width])
	}
	return value + strings.Repeat(" ", width-len(runes))
}

// editorKeyDecoder recognizes both CSI and SS3 arrow keys. A bare Escape is
// disambiguated by the event loop, which can keep reading while audio plays.
type editorKeyDecoder struct {
	prefix byte
}

func (decoder *editorKeyDecoder) read(key byte) (editorKey, bool) {
	switch decoder.prefix {
	case 0:
		if key == keyEsc {
			decoder.prefix = keyEsc
			return 0, false
		}
		return editorKey(key), true
	case keyEsc:
		if key == '[' || key == 'O' {
			decoder.prefix = key
			return 0, false
		}
		decoder.prefix = 0
		return keyEsc, true
	default:
		decoder.prefix = 0
		switch key {
		case 'A':
			return editorUp, true
		case 'B':
			return editorDown, true
		case 'C':
			return editorRight, true
		case 'D':
			return editorLeft, true
		}
		return 0, false
	}
}

func runPlaybackControls(ctx context.Context, keys *playbackKeys, playback *realtime.Playback, screen *playbackScreen) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	handler := newPlaybackKeyHandler(playback)
	defer handler.Close()

	input := make(chan byte, 16)
	go keys.Run(func(key byte) {
		select {
		case input <- key:
		case <-ctx.Done():
		}
	})
	done := make(chan error, 1)
	go func() { done <- playback.Wait() }()

	editor := playbackEditor{playback: playback}
	var decoder editorKeyDecoder
	var deadline time.Time
	var lastFrame string
	ticker := time.NewTicker(40 * time.Millisecond)
	defer ticker.Stop()
	render := func() {
		if screen == nil {
			return
		}
		if editor.mode == editorClosed {
			screen.close()
			lastFrame = ""
			return
		}
		width, height, err := term.GetSize(int(screen.file.Fd()))
		if err != nil {
			width, height = 80, 24
		}
		frame := editor.frame(width, height)
		if frame != lastFrame {
			screen.draw(frame)
			lastFrame = frame
		}
	}

	for {
		select {
		case err := <-done:
			return err
		case key := <-input:
			if ctx.Err() != nil {
				continue
			}
			if editor.mode == editorClosed {
				if screen != nil && (key == 'E' || key == 'e') {
					handler.Close()
					editor = playbackEditor{playback: playback, mode: editorTracks}
					render()
				} else {
					handler.handle(key)
				}
				continue
			}
			if decoded, ok := decoder.read(key); ok {
				editor.handle(decoded)
			}
			if decoder.prefix != 0 {
				deadline = time.Now().Add(40 * time.Millisecond)
			}
			render()
		case now := <-ticker.C:
			if decoder.prefix != 0 && !now.Before(deadline) {
				bareEscape := decoder.prefix == keyEsc
				decoder.prefix = 0
				if bareEscape && editor.mode != editorClosed {
					editor.handle(keyEsc)
				}
			}
			if editor.mode != editorClosed || lastFrame != "" {
				render()
			}
		}
	}
}
