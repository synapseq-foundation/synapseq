// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package types

import (
	"strings"
	"testing"
)

func TestScheduleValidate(ts *testing.T) {
	tests := []struct {
		schedule Schedule
		want     string
	}{
		{Schedule{}, ""},
		{Schedule{Delay: MaxScheduleDelay, Repeat: MaxScheduleRepeat, Every: MaxScheduleEvery}, ""},
		{Schedule{Repeat: 3}, ""},
		{Schedule{Delay: -0.1}, "delay must"},
		{Schedule{Delay: MaxScheduleDelay + 1}, "delay must"},
		{Schedule{Repeat: -1}, "repeat must"},
		{Schedule{Repeat: MaxScheduleRepeat + 1}, "repeat must"},
		{Schedule{Repeat: 1, Every: -1}, "every must"},
		{Schedule{Every: 2}, "requires repeat"},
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
	tr := Track{Type: TrackClip, SourceName: "bell", Schedule: Schedule{Delay: 1.5, Repeat: 2, Every: 10}, Amplitude: AmplitudePercentToRaw(10)}
	want := "waveform sine clip bell delay 1.5 repeat 2 every 10 amplitude left 10.00 right 10.00"
	if got := tr.String(); got != want {
		ts.Fatalf("String() = %q, want %q", got, want)
	}
	if err := tr.Validate(); err != nil {
		ts.Fatal(err)
	}
}

func TestScheduleOnlyOnClipTracks(ts *testing.T) {
	tr := Track{Type: TrackMusic, SourceName: "song", Schedule: Schedule{Delay: 1}, Amplitude: AmplitudePercentToRaw(10)}
	if err := tr.Validate(); err == nil || !strings.Contains(err.Error(), "only supported by clip and speak") {
		ts.Fatalf("Validate() = %v, want clip-only error", err)
	}
}
