// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package timeline

import (
	"testing"

	t "github.com/synapseq-foundation/synapseq/v4/internal/types"
)

func speakTrack(text string) t.Track {
	speech := t.Speech{Text: text}
	return t.Track{Type: t.TrackSpeak, Speech: speech, SourceName: speech.Key(), Amplitude: t.AmplitudePercentToRaw(60)}
}

func toneTrack(carrier float64) t.Track {
	return t.Track{Type: t.TrackPureTone, Carrier: carrier, Amplitude: t.AmplitudePercentToRaw(20)}
}

func TestAdjustPeriods_SpeechNeverTransitions(ts *testing.T) {
	tests := []struct {
		name        string
		from, to    t.Track
		wantEnd     t.Track
		wantFadeOut bool
		wantFadeIn  bool
	}{
		{"off to speech", t.Track{Type: t.TrackOff}, speakTrack("a"), t.Track{Type: t.TrackOff}, false, false},
		{"silence to speech", t.Track{Type: t.TrackSilence}, speakTrack("a"), t.Track{Type: t.TrackSilence}, false, false},
		{"tone to speech", toneTrack(200), speakTrack("a"), toneTrack(200), true, false},
		{"speech to tone", speakTrack("a"), toneTrack(200), speakTrack("a"), false, true},
		{"speech to off", speakTrack("a"), t.Track{Type: t.TrackOff}, speakTrack("a"), false, false},
		{"speech to other speech", speakTrack("a"), speakTrack("b"), speakTrack("a"), false, false},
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
			if last.TrackEnd[0].Type != tt.wantEnd.Type || last.TrackEnd[0].SourceName != tt.wantEnd.SourceName || last.TrackEnd[0].Amplitude != tt.wantEnd.Amplitude {
				ts.Fatalf("last.TrackEnd = %+v, want %+v", last.TrackEnd[0], tt.wantEnd)
			}
			if last.CrossfadeOut[0].Active != tt.wantFadeOut || next.CrossfadeIn[0].Active != tt.wantFadeIn {
				ts.Fatalf("crossfade out=%v in=%v, want out=%v in=%v", last.CrossfadeOut[0].Active, next.CrossfadeIn[0].Active, tt.wantFadeOut, tt.wantFadeIn)
			}
			if next.CrossfadeIn[0].Active && next.CrossfadeIn[0].Track.Type == t.TrackSpeak {
				ts.Fatal("speech must not fade in")
			}
			if last.CrossfadeOut[0].Active && last.CrossfadeOut[0].Track.Type == t.TrackSpeak {
				ts.Fatal("speech must not fade out")
			}
			if next.TrackStart[0].Type == t.TrackSpeak && next.TrackStart[0].Amplitude != tt.to.Amplitude {
				ts.Fatal("speech must start at full amplitude")
			}
		})
	}
}

func TestAdjustPeriods_SameSpeechRestartsWithoutRamp(ts *testing.T) {
	var last, next t.Period
	last.Time, next.Time = 0, 10_000
	quiet := speakTrack("a")
	loud := speakTrack("a")
	loud.Amplitude = t.AmplitudePercentToRaw(90)
	loud.Schedule = t.Schedule{Delay: 2}
	last.TrackStart[0], last.TrackEnd[0] = quiet, quiet
	next.TrackStart[0], next.TrackEnd[0] = loud, loud
	if err := AdjustPeriods(&last, &next); err != nil {
		ts.Fatal(err)
	}
	if last.CrossfadeOut[0].Active || next.CrossfadeIn[0].Active {
		ts.Fatal("speech must not crossfade")
	}
	// Each entry restarts the speech, so the previous period keeps its own level and schedule.
	if last.TrackEnd[0] != quiet || next.TrackStart[0] != loud {
		ts.Fatalf("speech must not interpolate across entries: end %+v start %+v", last.TrackEnd[0], next.TrackStart[0])
	}
}
