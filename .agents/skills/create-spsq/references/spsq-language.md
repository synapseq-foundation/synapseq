# SynapSeq SPSQ Language Reference

## Contents

- [File model](#file-model)
- [Options and resources](#options-and-resources)
- [Presets and inheritance](#presets-and-inheritance)
- [Track forms](#track-forms)
- [Values and limits](#values-and-limits)
- [Timeline behavior](#timeline-behavior)
- [Perceptual guidance](#perceptual-guidance)
- [Complete examples](#complete-examples)
- [Common failures](#common-failures)

## File model

An `.spsq` file is line-oriented and whitespace-tokenized. It has no quoted-string syntax. Blank lines are ignored.

Write content in this order:

1. top-level options;
2. top-level preset declarations;
3. tracks or overrides indented under their preset;
4. top-level timeline entries.

Options lock after the first preset, track, override, or timeline line. Presets, tracks, and overrides cannot appear after the timeline begins.

Comments may appear anywhere:

- `# text` is ignored structurally;
- `## text` is also retained as sequence metadata.

Names must start with an ASCII letter, contain only letters, digits, `_`, or `-`, and be at most 20 characters. Preset names are normalized to lowercase after loading; keep resource-name spelling consistent because ambiance and music lookups use their declared names. `silence` is reserved.

## Options and resources

Supported top-level forms:

```spsq
@samplerate 44100
@volume 80
@ambiance rain audio/rain
@ambiance ocean
@music bed audio/meditation
@music theme
@clip bell sounds/bell
@waveform softpulse 0 0 20 60 100 60 20 0
@transition soft-land 0 2 12 42 78 96 100
@space drift -100 0 0 100 100 0 0 -100
@speak gentle 30 45 20 -1 25 0.8 1
@extends presets/base
```

- Sample rate must be an integer greater than zero; default `44100`.
- Volume must be an integer from `0` through `100`; default `100`.
- The one-argument ambiance/music/clip form uses the resource name as its path.
- A local `@extends` path resolves to `.spsc`, not `.spsq`.
- `.spsc` files use the same options and preset syntax but cannot contain timeline entries or another `@extends`.
- Custom waveform definitions require 2 through 16384 decimal points in the range `0..100`. Their names are case-sensitive, unique across the merged sequence, and cannot be `sine`, `square`, `triangle`, or `sawtooth` in any letter case.
- Custom transition definitions require 2 through 256 non-decreasing decimal points in `0..100`, beginning at `0` and ending at `100`. Names are case-sensitive, unique across the merged sequence, and cannot be `steady`, `ease-in`, `ease-out`, or `smooth` in any letter case.
- Custom space definitions require 2 through 256 `x y z` triples, each value in `-100..100`. Names are case-sensitive, unique across the merged sequence, and cannot be `orbit`, `spiral`, `eight`, or `zen` in any letter case.

Local paths:

- use `/`, never `\`;
- must be relative and contain no `..` segment;
- omit the file extension;
- cannot contain spaces because the DSL has no quoting.

Local ambiance resolves `.wav` first, then `.mp3`; WAV is preferable for seamless loops. Local music resolves `.mp3` first, then `.wav`; music is finite and does not loop automatically. Local clips resolve like music (`.mp3` first, then `.wav`) and are read up to 10 MB, so keep them short. Remote URLs must resolve to WAV or MP3 by extension or MIME type.

Declare every ambiance, music, clip, or custom waveform name before referencing it in a track.

Custom waveform points are equally spaced around one cycle and linearly interpolated, including the segment from the final point back to the first. Values map as `0 -> -1`, `50 -> 0`, and `100 -> +1`. Use a custom waveform only when the requested shape cannot be expressed clearly with a built-in; do not add one merely for novelty.

## Presets and inheritance

Supported declarations:

```spsq
focus

focus-base as template

focus-strong from focus-base
  track 1 amplitude +10
```

- A normal preset must contain at least one track.
- Template presets cannot appear in the timeline.
- `from` may reference only an earlier template preset.
- An inherited preset cannot declare new tracks; modify inherited tracks with overrides.
- A template itself cannot contain overrides.
- Preset names must be unique without regard to letter case across the sequence and all imported `.spsc` files. There is no fixed preset-count limit. The sequence and unique imports share a 1 MiB text-size limit.
- A preset has 16 channel slots. Direct track declarations fill them in order.

Use a template only when all of these are true:

- at least two playable presets reuse the same base;
- the base contains multiple tracks whose declaration order and types stay aligned;
- each derived preset changes only a few supported parameters.

Prefer direct preset declarations when there is only one variant, the preset has one simple track, most values would be overridden, or tracks/effect types need to be added, removed, or replaced. Templates reduce meaningful duplication; they are not the default way to declare every related preset.

Override syntax is:

```text
  track INDEX KIND VALUE
```

The current parser accepts `INDEX` values `1` through `15`. Override kinds are `tone`, `binaural`, `monaural`, `box`, `isochronic`, `waveform`, `pan`, `modulation`, `doppler`, `shift`, `prism`, `smooth`, `amplitude`, and `intensity`.

Numeric overrides beginning with `+` or `-` are relative to the template value; unsigned values replace it. `track N amplitude VALUE` updates both channels, while `track N left VALUE` and `track N right VALUE` update one channel. The override must match the inherited track: for example, `smooth` requires noise, `binaural` requires a binaural track, and `pan` requires an existing pan effect. Waveform values are absolute built-in or declared custom names, not numeric.

## Track forms

Indent every track with exactly two ASCII spaces.

### Tones

```spsq
  tone 220 amplitude 15
  tone 220 amplitude left 15 right 10
  tone 220 binaural 10 amplitude 15
  tone 220 binaural left-right 10 amplitude 15
  tone 220 binaural right-left 10 amplitude 15
  tone 220 monaural 10 amplitude 15
  tone 220 box 10 amplitude 15
  tone 220 isochronic 10 amplitude 15
  tone 220 isochronic standard 10 amplitude 15
  tone 220 isochronic short 10 amplitude 15
  tone 220 isochronic wide 10 amplitude 15
  waveform triangle tone 220 binaural 10 amplitude 15
  tone 220 effect pan 0.2 intensity 50 amplitude 15
  tone 220 effect shift 10 intensity 25 amplitude 15
  tone 220 binaural 10 effect doppler 0.8 intensity 40 amplitude 15
  tone 220 binaural 10 effect shift 4 intensity 20 amplitude 15
```

Built-in waveforms are `sine` (default), `square`, `triangle`, and `sawtooth`; a declared custom waveform name is accepted in the same position. Tone effects are `pan`, `modulation`, `doppler`, `shift`, and `prism`. When present, tokens must occur in the shown order: optional beat, optional effect, `intensity`, then `amplitude`.

The waveform shapes pure, binaural, monaural, and box oscillators. On isochronic tracks, the same waveform shapes both the carrier and gate in `standard`/`short`; `wide` uses it only for the carrier. It also shapes pan, modulation, and doppler motion. Compatible timeline changes morph between custom and built-in tables while retaining phase. Sharp custom segments can add harmonics and aliasing because tables are not band-limited.

`amplitude VALUE` sets both channels. `amplitude left LEFT right RIGHT` sets final channel percentages independently; `left` always requires `right`. Both values range from `0` through `100` and are applied after effects.

**Binaural modifiers**

Syntax: `tone 220 binaural [left-right|right-left] 10 amplitude 15`. The optional modifier precedes the non-negative beat value. Omitted/left-right gives 225 Hz left and 215 Hz right; right-left swaps them. These orientation modifiers are accepted only in binaural declarations. Numeric inherited overrides preserve the mode. Different modes use boundary crossfades; silence fades preserve the active mode. Effects process the resulting pair normally.

**Isochronic modes**

Syntax: `tone 220 isochronic [standard|short|wide] 10 amplitude 15`. The optional modifier precedes the non-negative beat rate. Omitted and `standard` preserve the existing audio exactly. `short` compresses one entire standard envelope cycle into the first half of each beat cycle, multiplies its gain by 0.75, and is silent during the second half. A smoothstep window fades each boundary over 8% of the compressed interval. Carrier waveform/frequency, beat rate and session duration are unchanged. No loudness compensation is applied; perceived subtlety depends on waveform and composition. Effects continue to process the generated signal; `effect modulation` is unchanged.

Modifiers are exclusive to isochronic declarations, including `.spsc`; unknown, repeated or misplaced tokens and missing beat values are errors. Numeric inherited overrides preserve the mode and do not accept modifier tokens. Matching modes interpolate normally, mode changes use existing boundary crossfades (up to 30 seconds on each available side), and silence fades preserve the active mode. Monaural declarations do not accept tone modifiers.

**Isochronic wide**

`tone 220 isochronic wide 10 amplitude 15` uses a fixed envelope independent of the waveform: sound occupies 75% of each cycle and the remaining 25% is silent. Each edge uses a smoothstep fade over 8% of the sound window, with a full-gain plateau between them. Waveform still defines the carrier, including custom waveforms; carrier pitch, pulse rate, and duration stay unchanged. There is no loudness compensation. Standard remains the default; standard, short and effect modulation are unchanged.

### Noise

```spsq
  noise white amplitude 10
  noise pink smooth 20 amplitude 15
  noise brown effect pan 0.1 intensity 30 amplitude 12
  noise pink smooth 30 effect modulation 0.2 intensity 35 amplitude 12
  noise pink smooth 30 effect shift 8 intensity 20 amplitude 12
```

Noise colors are `white`, `pink`, and `brown`. Noise effects are `pan`, `modulation`, `shift`, and `prism`; `doppler` is not accepted. If both are used, `smooth` precedes `effect`.

### Ambiance and music

```spsq
  ambiance rain amplitude 20
  ambiance rain effect pan 0.1 intensity 40 amplitude 20
	ambiance rain effect doppler 0.8 intensity 40 amplitude 20
  ambiance rain effect shift 10 intensity 25 amplitude 20
  music bed amplitude 15
  music bed effect modulation 0.1 intensity 25 amplitude 15
	music bed effect doppler 0.8 intensity 40 amplitude 15
  music bed effect shift 8 intensity 20 amplitude 15
```

Ambiance and music support `pan`, `modulation`, `doppler`, `shift`, and `prism`. Their source name must match an `@ambiance` or `@music` declaration. A waveform prefix does not reshape external PCM, but it shapes waveform-driven pan, modulation, and Doppler playback-speed movement. `doppler` is periodic proportional frequency modulation: its value is the sweep rate in cycles per second and intensity is the depth, from ±0% to ±20% at `100` (the strongest), with no dry/wet. On ambiance and music it reads the source at a varying speed with cubic interpolation, preserves source stereo, and gives each track an independent cursor; returning to fixed speed retains position, ambiance continues looping, and music can end slightly earlier or later. On binaural, monaural, and box tones every oscillator receives the same deviation derived from the carrier, so the beats stay exact. `doppler 0` has no effect. `shift` and `prism` ignore the waveform because they use fixed sine/cosine quadrature.

For `pan`, intensity is the dry/wet percentage: `0` preserves the original stereo signal and `100` applies the full waveform-driven pan. For `shift`, the effect value is the total separation in Hz. It is a full-spectrum single-sideband frequency shifter: each channel is shifted on its own, left by `+value/2` Hz and right by `-value/2` Hz, so stereo sources keep their image and every component moves by the same absolute offset (not pitch shifting). Intensity scales the phase-aligned shifted share linearly from none at `0` to an equal dry/shifted mix at `100`, the strongest setting: the dry carrier always remains and beats against its shifted copy inside each ear at `value/2` Hz, with depth equal to the intensity. Non-sine harmonics each move by a fixed Hz offset. On binaural tracks, each carrier is shifted separately, so the wet beat becomes the original beat plus `value`. On white noise, the result may be heard mainly as stereo decorrelation. Prefer modest values and intensity because complex material can become colored, content below about 20 Hz is shifted imperfectly and can fold around DC, and content near Nyquist can alias. For `prism`, the effect value is the box beat `f` in Hz. It applies the Harmonic Box X pattern to the whole signal with the same single-sideband machinery as `shift`, centred so the average pitch is unchanged: each ear gets an upward and a downward copy at half level, left at `±3f/2` Hz and right at `±f/2` Hz (a 240 Hz input with `prism 8` becomes 228/252 Hz left and 236/244 Hz right). Pairs across ears beat binaurally at `f`, the left ear monaurally at `3f`, the right at `f`, and crossed pairs at `2f`. Intensity is a linear dry/wet mix from the original alone at `0` to the copies alone at `100`, the strongest setting. Only `100` gives the pure box pattern: lower values add beats between the original and its copies at `3f/2` left and `f/2` right, dominant around `50`, so use intensity near `100` when the box rates matter. Stereo sources keep their image; content below about `1.5f` Hz folds around DC.

### Clip (short scheduled audio)

```spsq
  clip bell amplitude 30
  clip bell delay 1 repeat 2 every 10 amplitude 30
  clip bell repeat 3 effect pan 0.2 intensity 50 space zen speed 30 amplitude 30
```

`clip NAME [delay S] [repeat N] [every S]` plays a short `@clip` file inside its period. It waits `delay` seconds after the period starts, plays the file to its end, then plays `repeat` more times with `every` seconds of silence after each play. The three keywords are optional but must appear in this order; `delay` and `every` range `0` to `3600` seconds, `repeat` is an integer `0` to `1000` (default `0`, one play), and `every` above `0` requires `repeat` of at least `1`. With none of them the clip plays once as soon as the period starts. Effects, `space`, amplitude, and overrides follow `music`; there is no `tone` override.

A clip never plays through a transition: it starts at full level on its period start and stops at the period end, cutting the current play and skipping any remaining plays; neighbouring tracks crossfade on their own side. Every timeline entry restarts the schedule, even when the same preset repeats, so a preset repeated at `00:00:00` and `00:05:00` plays its clip schedule twice. Size the period to `delay + plays * clip length + repeat * every`.

### Speak (text-to-speech)

```spsq
  speak "You are entering a deep calm." amplitude 60
  speak "Breathe in slowly." speed 0.9 voice "Ava (Premium)" effect pan 0.1 intensity 30 amplitude 60
  speak "Say \"om\"." voice Samantha amplitude 55
  speak "Inhale slowly." delay 8 speed 0.9 amplitude 60
  speak "Now exhale." delay 12 repeat 3 every 6 amplitude 60
  speak config calm "Let go of the day." amplitude 60
  speak config gentle "Rest here." delay 20 voice Samantha amplitude 55
```

`speak` speaks quoted text with the operating system's voice (AVSpeechSynthesizer on macOS, SAPI 5 on Windows, espeak-ng on Linux; a machine without an engine renders an error). Text uses double quotes with only the `\"` and `\\` escapes and must contain spoken text. Optional `speed` (`0.5` to `2.0`, default `1.0`; macOS bottoms out near `0.56`) comes before optional `voice`, which takes a voice ID or name, quoted when it contains spaces; omit it for the system default. `synapseq -voices-list` lists installed voices. Effects, `space`, amplitude, and overrides follow `music`; there is no `tone` override.

Schedule each phrase with `delay S`, `repeat N`, and `every S`, written right after the text and before `speed`/`voice`, with the same meaning and ranges as on `clip`: wait `delay` seconds after the period starts, speak, then speak `repeat` more times with `every` seconds of silence after each. Put each phrase in its own `speak` track with its own `delay`. Inline pause markers such as `{2s}` were removed and are a validation error; any other `{` is plain text. Limits: at most 1,000 characters per `speak` track (accented letters count as one) and at most 10,000 distinct characters per sequence, including `@extends` (the same text with the same voice and speed counts once). Exceeding a limit is a validation error.

Post-process the voice with `config NAME`, written right after `speak` and before the text: `speak config calm "Let go." amplitude 60`. It is optional and defaults to `none` (unprocessed). Built-ins, with values in `@speak` order: `soft` (20 40 30 0 20 0.3 1, light polish), `warm` (50 30 30 0 30 0.3 1, fuller low mids), `calm` (40 50 40 -1 40 0.5 1, softer and slightly lower, the usual meditation choice), and `deep` (60 50 40 -2 40 0.5 1, darkest and lowest). `@speak NAME WARMTH SOFTNESS DEESSER PITCH COMPRESSION FADE NORMALIZE` declares a custom config with exactly seven positional values: warmth, softness, deesser, and compression `0` to `100`; pitch `-6` to `6` semitones with duration preserved; fade `0` to `5` seconds of fade-in and fade-out on each phrase; normalize `0` or `1` (peak to about -1 dBFS). Custom names cannot reuse a built-in name or `none` in any letter case and must be unique across the sequence and its `.spsc` imports; an unknown name is a validation error. The same text with a different config is synthesized and counted separately.

Speech never fades: it starts at full level on its period start (after its `delay`), stops at its period end, and neighbouring tracks crossfade on their own side of the boundary. A phrase cut by the period end is cut mid-word and remaining plays are skipped. Every timeline entry restarts the schedule, even when the same preset continues, so a preset repeated as a hold or fade marker speaks again.

### Spatial movement (`space`)

```spsq
@space drift -100 0 0 0 100 40 100 0 0 0 -100 -30

focus
  tone 300 binaural 10 effect modulation 10 intensity 40 space orbit speed 38 amplitude 25
  noise pink smooth 20 space drift speed 62 amplitude 4.5
  ambiance rain space spiral speed 34 amplitude 20
  music bed space zen speed 28 amplitude 15
```

`space NAME speed VALUE` is optional on every track type (tone, noise, ambiance, music) and always comes immediately before `amplitude`, after any `smooth` or `effect ... intensity ...`. It moves the track along a closed 3D path around the listener with HRTF rendering (MIT KEMAR, elevations from 40 degrees below to overhead).

- Built-in paths: `orbit` (wide circle around the head), `spiral` (circles the head twice while rising from below to above and returning), `eight` (figure eight crossing in front of the face), and `zen` (close circle around the head).
- `@space NAME x y z x y z ...` declares a custom path: `x` is `-100` (left) to `100` (right), `y` is `-100` (behind) to `100` (in front), `z` is `-100` (below) to `100` (above), and `0 0 0` is the centre of the head. Values come in `x y z` triples, 2 through 256 points. The path is a smooth closed curve through the points (Catmull-Rom spline), travelled at an even speed, and the last point joins the first.
- `speed` is `0` through `100` on an exponential scale: `0` is one cycle per hour, `25` about every 6.5 minutes, `50` about every 42 seconds, `75` about every 4.6 seconds, `100` two cycles per second; for a cycle every `T` seconds use `speed = 100 * ln(3600 / T) / ln(7200)` (about `38` for two minutes, `34` for three minutes, `28` for five minutes). Values up to about `40` (roughly 100 seconds per cycle or slower) suit long sessions.
- Distance changes the sound: `amplitude` is the level at the centre of the head (`0 0 0`), the path edge (distance 100) is 6 dB quieter, and early room reflections grow from nothing at the centre to about 12 dB below the direct sound at the edge, which pushes the source outside the head. Sources behind are slightly darker and sources in front slightly brighter. Elevation uses measured HRTFs from 40 degrees below to directly overhead; directions lower than 40 degrees below use the lowest measurement, and height is the weakest of the three cues with a generic HRTF.
- Lossy Bluetooth codecs (AAC, SBC) can add a grainy, bubbling texture to spatialized sound, most audibly on noise, because the two ears' signals differ; the rendered file itself is clean. Recommend wired headphones for judging or enjoying `space`, and do not treat that texture as a sequence defect.
- HRTF models a single point source, so the track's mid `(L+R)/2` is the moving point source and its side `(L-R)/2` stays on its own ears, following each ear's level. A spatialized `binaural` track keeps its beat: each ear still hears mainly its own carrier (at least about 8 dB above the other at the sides, about 15-20 dB in front, behind, and overhead) while the shared part moves. `pan`, `shift`, and `prism` keep their stereo movement on top of the moving source; `modulation` and `doppler` are unaffected.
- Responses never boost any frequency above the input level, but filtering still raises peaks: full-scale bright material such as `noise white` above about amplitude `70` with `space` can clip.
- Between periods of the same track, `space` ramps like `waveform` (following the transition and steps): path to path blends positions, path to none glides the source into the centre of the head and back to the original signal, none to path glides out from the centre, and `speed` interpolates. A track type or source change still uses the boundary crossfade, each side keeping its own `space`. `silence` inherits the neighbouring `space`.

## Values and limits

- Floats must be ordinary decimal tokens. Scientific notation, `NaN`, and `Inf` are rejected.
- Amplitude and effect intensity: `0` through `100` percent.
- Carrier and beat/resonance: greater than or equal to `0`.
- Binaural and monaural beat values must be less than twice the carrier so the lower component remains positive.
- `box` beat values must be non-negative and less than `0.4 * carrier` (its lowest oscillator is `carrier - 2.5 * beat`). `box` accepts no `left-right`/`right-left` modifier.
- Noise smoothness: `0` through `100`.
- Effect values: greater than or equal to `0`.
- Space speed: `0` through `100`; space points: `-100` through `100`.
- A direct preset can allocate at most 16 tracks. Keep a template at 15 or fewer if all tracks may need overrides because override index 16 is not accepted by the current parser.

The parser validates ranges, not psychoacoustic suitability. Choose modest amplitudes and parameter motion unless the user specifies exact settings.

## Timeline behavior

Timeline form:

```text
HH:MM:SS PRESET [TRANSITION [STEPS]]
```

Example:

```spsq
00:00:00 silence smooth
00:00:20 focus smooth 1
00:10:00 silence
```

- Use exactly two digits for each field.
- Hours range from `00` to `23`; minutes and seconds range from `00` to `59`.
- The first entry must be `00:00:00`; every later timestamp must strictly increase.
- A valid sequence needs at least two timeline entries.
- Timeline entries must reference existing, non-template presets. Built-in `silence` is always available.
- Transitions are `steady` (default), `ease-in`, `ease-out`, `smooth`, or a declared custom transition name.

The transition and steps on one timeline entry control the interval from that entry toward the next entry. Values interpolate across compatible tracks aligned by channel/declaration order.

Steps create an alternating forward/backward trajectory with `2 * steps + 1` legs before arriving at the next state. Every leg requires at least five seconds, and steps have a hard cap of 12. For an interval of `D` seconds:

```text
max steps = min(12, max(0, floor((floor(D / 5) - 1) / 2)))
```

Examples: 10 seconds permits `0`, 15 seconds permits `1`, 25 seconds permits `2`, and 55 seconds permits `5`.

`silence -> active` and `active -> silence` become fade-compatible boundaries. Incompatible source types, effects, ambiance names, or music names on the same channel use automatic per-channel crossfades of up to 30 seconds on each available side. `active -> off` and `off -> active` use equivalent boundary fades. No timeline entries are inserted.

A custom transition linearly interpolates between its equally spaced points for compatible changes and silence fades. It is reapplied to every `steps` leg. Automatic incompatible-channel crossfades remain linear.

For generated sessions, use built-in `silence` only at the timeline boundaries:

- put it first when the session should fade in;
- put it last when the session should fade out;
- never write consecutive `silence` entries;
- do not use `silence` as a duration marker or an intermediate bridge between active presets.

Because a transition belongs to the entry where it is written and targets the next entry, start an ending fade by repeating the active preset, then target one final `silence`:

```spsq
00:00:00 silence smooth
00:01:00 relax-deep
00:14:00 relax-deep smooth
00:15:00 silence
```

Here the sequence holds `relax-deep` until `00:14:00`, then fades to silence over the final minute. Writing `00:14:00 silence` followed by `00:15:00 silence` would instead create a redundant silent-to-silent interval; the preceding transition would already have reached silence at `00:14:00`.

## Perceptual guidance

- Binaural uses different left/right frequencies and is most meaningful with headphones.
- Monaural mixes nearby tones into a physically present amplitude beat.
- `box` (Harmonic Box X) plays four tones, two per ear: left `carrier + beat/2` and `carrier - 2.5*beat`, right `carrier - beat/2` and `carrier - 1.5*beat`. It combines binaural beats at the target, monaural beats at 3x (left) and 1x (right), and a 2x crossover. It is denser than a single binaural pair and needs stereo headphones.
- Isochronic gates one tone on and off for a pronounced pulse.
- White noise is brightest; pink is more balanced; brown emphasizes lower frequencies.
- Higher noise `smooth` values reduce moment-to-moment roughness without changing noise color.
- `pan` moves the stereo position, `modulation` varies amplitude, `doppler` adds subtle pitch motion, `shift` translates the whole spectrum by opposing frequency offsets per ear, and `prism` splits each ear into Harmonic Box X style copies of the whole spectrum.
- `steady` changes uniformly, `ease-in` starts gently, `ease-out` settles gently, and `smooth` eases at both ends.

Use these as descriptive design tools, not medical claims.

## Complete examples

### Minimal sequence

```spsq
@volume 70

focus
  tone 220 binaural 10 amplitude 15
  noise pink smooth 20 amplitude 10

00:00:00 silence smooth
00:00:20 focus
00:04:40 focus smooth
00:05:00 silence
```

The repeated `focus` marks the beginning of the fade-out. The one final `silence` is both the fade target and the sequence end.

### Template and overrides

```spsq
base-focus as template
  tone 220 binaural 8 amplitude 12
  noise pink smooth 25 amplitude 8

focus-low from base-focus
  track 1 binaural 6

focus-high from base-focus
  track 1 binaural 12
  track 2 amplitude +2

00:00:00 silence smooth
00:00:20 focus-low smooth
00:05:00 focus-high smooth
00:09:40 focus-low smooth
00:10:00 silence
```

### Custom waveform

```spsq
@waveform softpulse 0 0 20 60 100 60 20 0

focus
  waveform softpulse tone 200 isochronic 10 amplitude 20

00:00:00 focus
00:05:00 focus
```

## Common failures

- A top-level `tone`, `noise`, `ambiance`, `music`, `clip`, or `track` line: indent it with exactly two spaces under a preset.
- An option below a preset: move every option to the top.
- A path such as `audio/rain.wav`: remove the local extension (`audio/rain`).
- An empty preset: add a track or inherit from a populated template.
- Tracks under a `from` preset: replace them with valid overrides or use a direct preset.
- A template in the timeline: create a non-template preset with `from`.
- A single timeline timestamp: add an end state; the last timestamp defines sequence duration.
- Consecutive final `silence` entries: repeat the active preset at the intended fade start and keep only one final `silence`.
- An intermediate `silence`: transition directly between active presets; SynapSeq handles incompatible channels with automatic boundary crossfades.
- Excessive steps: reduce them or lengthen the following interval.
- Unexpected extra tokens: restore the exact token order; arbitrary inline comments are not supported.
- An unknown, duplicate, or built-in custom waveform name: declare one unique non-built-in name at the top and reference its exact spelling.
- `space` after `amplitude`, before `effect`, without `speed`, or repeated: write `... [effect ... intensity N] space NAME speed N amplitude N`.
- An unknown, duplicate, or built-in custom space name, or an odd number of `@space` values: declare unique non-built-in names with complete `x y` pairs.
- `config` after the speak text, an unknown or duplicate speak config, a custom `@speak` named after a built-in or `none`, a count other than seven `@speak` values, or a value out of range: write `speak config NAME "TEXT" ...` and declare `@speak NAME` with seven in-range values.
- `clip` schedule keywords out of order or `every` without `repeat`: write `clip NAME [delay S] [repeat N] [every S] ... amplitude N`, with `repeat` of at least `1` when `every` is set.
- Spaces in paths: use a path without spaces because quoting does not exist.
