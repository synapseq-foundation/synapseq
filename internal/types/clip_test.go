// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package types

import (
	"strings"
	"testing"
)

func TestClipScheduleValidate(ts *testing.T) {
	tests := []struct {
		schedule ClipSchedule
		want     string
	}{
		{ClipSchedule{}, ""},
		{ClipSchedule{Delay: MaxClipDelay, Repeat: MaxClipRepeat, Every: MaxClipEvery}, ""},
		{ClipSchedule{Repeat: 3}, ""},
		{ClipSchedule{Delay: -0.1}, "clip delay"},
		{ClipSchedule{Delay: MaxClipDelay + 1}, "clip delay"},
		{ClipSchedule{Repeat: -1}, "clip repeat"},
		{ClipSchedule{Repeat: MaxClipRepeat + 1}, "clip repeat"},
		{ClipSchedule{Repeat: 1, Every: -1}, "clip every"},
		{ClipSchedule{Every: 2}, "requires repeat"},
	}
	for _, tt := range tests {
		err := tt.schedule.Validate()
		if tt.want == "" && err != nil {
			ts.Fatalf("Validate(%+v) = %v, want nil", tt.schedule, err)
		}
		if tt.want != "" && (err == nil || !strings.Contains(err.Error(), tt.want)) {
			ts.Fatalf("Validate(%+v) = %v, want %q", tt.schedule, err, tt.want)
		}
	}
}

func TestClipTrackString(ts *testing.T) {
	tr := Track{Type: TrackClip, SourceName: "bell", Clip: ClipSchedule{Delay: 1.5, Repeat: 2, Every: 10}, Amplitude: AmplitudePercentToRaw(10)}
	want := "waveform sine clip bell delay 1.5 repeat 2 every 10 amplitude left 10.00 right 10.00"
	if got := tr.String(); got != want {
		ts.Fatalf("String() = %q, want %q", got, want)
	}
	if err := tr.Validate(); err != nil {
		ts.Fatal(err)
	}
}

func TestScheduleOnlyOnClipTracks(ts *testing.T) {
	tr := Track{Type: TrackMusic, SourceName: "song", Clip: ClipSchedule{Delay: 1}, Amplitude: AmplitudePercentToRaw(10)}
	if err := tr.Validate(); err == nil || !strings.Contains(err.Error(), "only supported by clip") {
		ts.Fatalf("Validate() = %v, want clip-only error", err)
	}
}
