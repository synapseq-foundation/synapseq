// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package timeline

import (
	"testing"

	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

func clipTrack(name string, amplitude float64, schedule t.ClipSchedule) t.Track {
	return t.Track{Type: t.TrackClip, SourceName: name, Clip: schedule, Amplitude: t.AmplitudePercentToRaw(amplitude)}
}

func TestAdjustPeriods_ClipNeverTransitions(ts *testing.T) {
	bell := clipTrack("bell", 60, t.ClipSchedule{Delay: 1})
	tests := []struct {
		name        string
		from, to    t.Track
		wantEnd     t.Track
		wantFadeOut bool
		wantFadeIn  bool
	}{
		{"off to clip", t.Track{Type: t.TrackOff}, bell, t.Track{Type: t.TrackOff}, false, false},
		{"tone to clip", toneTrack(200), bell, toneTrack(200), true, false},
		{"clip to tone", bell, toneTrack(200), bell, false, true},
		{"clip to silence", bell, t.Track{Type: t.TrackSilence}, bell, false, false},
		{"clip to other clip", bell, clipTrack("gong", 40, t.ClipSchedule{}), bell, false, false},
		// The same clip restarts on every entry, so it keeps its level and never ramps.
		{"clip to same clip", bell, clipTrack("bell", 20, t.ClipSchedule{Repeat: 2}), bell, false, false},
		{"music to clip", t.Track{Type: t.TrackMusic, SourceName: "song", Amplitude: t.AmplitudePercentToRaw(30)}, bell,
			t.Track{Type: t.TrackMusic, SourceName: "song", Amplitude: t.AmplitudePercentToRaw(30)}, true, false},
	}
	for _, tt := range tests {
		ts.Run(tt.name, func(ts *testing.T) {
			var last, next t.Period
			last.Time, next.Time = 0, 10_000
			last.TrackStart[0], last.TrackEnd[0] = tt.from, tt.from
			next.TrackStart[0], next.TrackEnd[0] = tt.to, tt.to

			if err := AdjustPeriods(&last, &next); err != nil {
				ts.Fatal(err)
			}
			end := last.TrackEnd[0]
			if end.Type != tt.wantEnd.Type || end.SourceName != tt.wantEnd.SourceName || end.Amplitude != tt.wantEnd.Amplitude || end.Clip != tt.wantEnd.Clip {
				ts.Fatalf("last.TrackEnd = %+v, want %+v", end, tt.wantEnd)
			}
			if last.CrossfadeOut[0].Active != tt.wantFadeOut || next.CrossfadeIn[0].Active != tt.wantFadeIn {
				ts.Fatalf("crossfade out=%v in=%v, want out=%v in=%v", last.CrossfadeOut[0].Active, next.CrossfadeIn[0].Active, tt.wantFadeOut, tt.wantFadeIn)
			}
			if next.TrackStart[0] != tt.to {
				ts.Fatalf("next.TrackStart = %+v, want %+v", next.TrackStart[0], tt.to)
			}
		})
	}
}
