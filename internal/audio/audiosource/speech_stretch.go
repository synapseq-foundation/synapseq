// Copyright (C) 2026 SynapSeq Contributors
//
// SPDX-License-Identifier: GPL-3.0-or-later

package audiosource

import "math"

// speechStretch uses waveform-similarity overlap-add. Each grain advances
// at the original sample rate. The tempo determines where the next grain
// is taken from, and correlation aligns the overlap to preserve pitch.
type speechStretch struct {
	active   bool
	position float64
	pending  []int
	consumed int
	tail     []int
	window   []int
}

func (s *speechStretch) reset() {
	s.active = false
	s.position = 0
	s.pending = s.pending[:0]
	s.consumed = 0
	s.tail = s.tail[:0]
}

func (s *speechStretch) read(audio *Audio, index int, out []int, rate int, speed float64) (int, bool, error) {
	s.active = true
	written := 0
	for written < len(out) {
		if s.consumed == len(s.pending) {
			s.consumed = 0
			s.pending = s.pending[:0]
			if err := s.grain(audio, index, rate, speed); err != nil {
				return written, false, err
			}
			if len(s.pending) == 0 {
				return written, true, nil
			}
		}
		n := copy(out[written:], s.pending[s.consumed:])
		written += n
		s.consumed += n
	}
	return written, false, nil
}

func (s *speechStretch) grain(audio *Audio, index, rate int, speed float64) error {
	decoder := audio.decoders[index]
	position := int(s.position)
	if position >= decoder.Len() {
		return nil
	}
	hop := max(1, rate/100)
	search := rate / 200
	start := position
	if len(s.tail) != 0 {
		start = max(0, position-search)
	}
	end := min(decoder.Len(), position+search+2*hop)
	if err := decoder.Seek(start); err != nil {
		return err
	}
	size := (end - start) * stereoChannels
	if cap(s.window) < size {
		s.window = make([]int, size)
	}
	window := s.window[:size]
	n, _, err := audio.ReadFiniteAt(index, window, len(window))
	if err != nil {
		return err
	}
	window = window[:n]
	offset := min((position-start)*stereoChannels, len(window))
	if len(s.tail) != 0 && len(window) >= len(s.tail) {
		offset = s.align(window, offset, search)
	}
	grain := window[offset:]
	frames := min(hop, len(grain)/stereoChannels, int(math.Ceil(float64(decoder.Len()-position)/speed)))
	s.pending = append(s.pending[:0], grain[:frames*stereoChannels]...)
	overlap := min(len(s.tail), len(s.pending))
	for i := 0; i < overlap; i++ {
		alpha := float64(i/stereoChannels) / float64(hop)
		s.pending[i] = int(math.Round(float64(s.tail[i])*(1-alpha) + float64(s.pending[i])*alpha))
	}
	s.tail = append(s.tail[:0], grain[frames*stereoChannels:min(len(grain), (frames+hop)*stereoChannels)]...)
	s.position += float64(frames) * speed
	// A decoder can return fewer frames than advertised.
	if frames == 0 {
		s.position = float64(decoder.Len())
	}
	return nil
}

func (s *speechStretch) align(window []int, nominal, search int) int {
	best := nominal
	bestScore := math.Inf(-1)
	stride := 4 * stereoChannels
	start := max(0, nominal-search*stereoChannels)
	end := min(len(window)-len(s.tail), nominal+search*stereoChannels)
	for offset := start; offset <= end; offset += stride {
		var dot, energy float64
		for i := 0; i < len(s.tail); i += stride {
			sample := float64(window[offset+i])
			dot += float64(s.tail[i]) * sample
			energy += sample * sample
		}
		score := dot / math.Sqrt(max(1, energy))
		if score > bestScore || score == bestScore && math.Abs(float64(offset-nominal)) < math.Abs(float64(best-nominal)) {
			best, bestScore = offset, score
		}
	}
	return best
}
