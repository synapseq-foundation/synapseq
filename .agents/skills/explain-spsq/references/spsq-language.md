# SPSQ Explanation Reference

## Contents

- [Mental model](#mental-model)
- [Lines, tokens, and comments](#lines-tokens-and-comments)
- [Options and resources](#options-and-resources)
- [Presets, templates, and inheritance](#presets-templates-and-inheritance)
- [Tracks and perceptual meaning](#tracks-and-perceptual-meaning)
- [Timeline and transitions](#timeline-and-transitions)
- [Validation boundaries](#validation-boundaries)
- [Explanation vocabulary](#explanation-vocabulary)

## Mental model

An `.spsq` file is a text score for an evolving audio session:

1. **Options** configure rendering and declare external resources.
2. **Presets** describe sound states.
3. **Tracks and overrides** define or adjust the channels inside those states.
4. **Timeline entries** place the states in time and describe how one changes toward the next.

Normal content appears in that order. Comments and blank lines may appear anywhere. An `.spsc` file is a reusable preset collection: it accepts options and presets but cannot contain a timeline or another `@extends`.

Preset names are unique without regard to letter case across the loaded sequence and its `.spsc` imports. There is no fixed preset-count limit. The sequence and all unique imports share a 1 MiB text-size limit.

## Lines, tokens, and comments

SPSQ is line-oriented and tokenized by whitespace. It has no quoted-string syntax, so names and local paths cannot contain spaces.

- Options, presets, and timeline entries are top-level.
- Tracks and overrides require exactly two ASCII spaces.
- `# text` is an ordinary structural comment.
- `## text` is also retained as sequence metadata.

Names begin with an ASCII letter, contain only letters, digits, `_`, or `-`, and have at most 20 characters. `silence` is reserved.

The parser first recognizes individual line shapes. The sequence builder then enforces relationships such as ordering, existence of presets, resource resolution, inheritance, and timeline validity. A line can therefore be syntactically recognizable but structurally invalid.

## Options and resources

Supported top-level forms include:

```spsq
@samplerate 44100
@volume 80
@ambiance rain audio/rain
@music bed audio/meditation
@clip bell sounds/bell
@waveform softpulse 0 0 20 60 100 60 20 0
@transition soft-land 0 2 12 42 78 96 100
@space drift -100 0 0 100 100 0 0 -100
@speak gentle 30 45 20 -1 25 0.8 1
@extends presets/base
```

- Sample rate defaults to `44100` and must be a positive integer.
- Volume defaults to `100` and accepts `0` through `100`.
- One-argument `@ambiance`, `@music`, and `@clip` forms use the resource name as the path.
- Local resource paths are relative, use `/`, omit extensions, and cannot contain `..`.
- Local ambiance tries `.wav` before `.mp3` and loops.
- Local music tries `.mp3` before `.wav` and does not loop automatically.
- Local clips resolve like music (`.mp3` before `.wav`) and are read up to 10 MB.
- Local `@extends` resolves to an `.spsc` file.
- Remote resources must resolve as WAV or MP3 by extension or MIME type.
- `@waveform` defines one reusable cycle with 2 through 16384 decimal points from `0` through `100`. Names are case-sensitive, unique across extensions, and cannot conflict case-insensitively with a built-in waveform.
- `@transition` defines a reusable interpolation curve with 2 through 256 non-decreasing decimal points from `0` through `100`; its first and last points must be `0` and `100`. Names are case-sensitive, unique across extensions, and cannot conflict case-insensitively with a built-in transition.

Options lock when preset, track, override, or timeline content begins. Resource declarations must precede tracks that reference them.

When explaining a sequence, distinguish the declaration from the media itself. An SPSQ file reveals the resource name, location, amplitude, and effects, but not what an uninspected recording contains.

## Presets, templates, and inheritance

A normal preset is a named playable state:

```spsq
focus
  tone 220 binaural 10 amplitude 15
```

A template holds a reusable track layout but cannot be used directly in the timeline:

```spsq
focus-base as template
  tone 220 binaural 8 amplitude 12
  noise pink smooth 25 amplitude 8
```

A derived preset copies an earlier template and adjusts inherited tracks:

```spsq
focus-high from focus-base
  track 1 binaural 12
  track 2 amplitude +2
```

Inherited presets cannot add new tracks. An unsigned numeric override replaces the template value; a value beginning with `+` or `-` changes it relatively. Waveform overrides use an absolute built-in or declared custom name.

Explain both the written override and the effective result. Track order matters because corresponding channels interpolate when consecutive presets have compatible sources and effects. Incompatible channels crossfade at their boundary.

Normal presets must contain tracks, directly or through inheritance. Preset names are unique without regard to letter case across the sequence and its `.spsc` imports. There is no fixed preset-count limit, and each direct preset has at most 16 track slots. Current override indexes accept `1` through `15`.

## Tracks and perceptual meaning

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
  tone 220 effect shift 10 intensity 25 amplitude 15
  tone 220 binaural 10 effect shift 4 intensity 20 amplitude 15
```

- A pure tone is a generated carrier at the stated frequency.
- `binaural` sends nearby frequencies to opposite stereo channels; the stated beat is their difference and stereo headphones are the meaningful listening setup.
- `monaural` mixes nearby frequencies into both channels, producing a physical amplitude beat.
- `box` is Harmonic Box X: four oscillators, two per ear. For `tone 300 box 10` the left ear hears 305 and 275 Hz, the right ear 295 and 285 Hz. That yields binaural beats at 10 Hz, monaural beats at 30 Hz (left) and 10 Hz (right), and a 20 Hz crossover between ears. The beat must stay below `0.4 * carrier`, and `box` has no channel modifier. It needs stereo headphones.
- `isochronic` gates a tone on and off at the stated rate, creating a pronounced pulse.
- Built-in waveforms are `sine` (default), `square`, `triangle`, and `sawtooth`. A custom name may be used after a valid `@waveform` definition.
- Custom values map `0 -> -1`, `50 -> 0`, and `100 -> +1`. Points are equally spaced and linearly joined around the cycle, including final-to-first interpolation.
- The waveform shapes pure, binaural, monaural, and box oscillators. Isochronic tracks use it for both carrier and gate in `standard`/`short`; `wide` uses it only for the carrier. Pan, modulation, and doppler also use it for their motion. Shift still processes the resulting waveform, but its quadrature oscillator is always sine/cosine.
- Compatible transitions morph normally between any custom or built-in pair while preserving phase. Sharp segments may add harmonics or aliasing; avoid claiming an exact subjective effect.

Carrier and beat values must be non-negative. Binaural and monaural values must remain below twice the carrier so their lower component stays positive. `box` values must remain below `0.4 * carrier`.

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
  noise pink effect shift 8 intensity 20 amplitude 12
```

- White noise is brightest and evenly distributed by frequency.
- Pink noise is more balanced perceptually, with less high-frequency emphasis.
- Brown noise emphasizes lower frequencies.
- `smooth` reduces moment-to-moment roughness without changing the noise color; it ranges from `0` through `100`.

### Ambiance and music

```spsq
  ambiance rain amplitude 20
	ambiance rain effect doppler 0.8 intensity 40 amplitude 20
  music bed effect modulation 0.1 intensity 25 amplitude 15
	music bed effect doppler 0.8 intensity 40 amplitude 15
  music bed effect shift 10 intensity 25 amplitude 15
```

These tracks play declared external resources. Ambiance loops; music is finite. Explain their configured role without inferring the recording's contents beyond supplied names or comments.

### Clip (short scheduled audio)

```spsq
  clip bell amplitude 30
  clip bell delay 1 repeat 2 every 10 amplitude 30
```

`clip NAME [delay S] [repeat N] [every S]` plays a short `@clip` file within its period: it waits `delay` seconds after the period starts, plays the file to its end, then plays `repeat` more times, each after `every` seconds of silence following the previous play. `clip bell delay 1 repeat 2 every 10` therefore sounds three times: at 1 s, and twice more, each 10 s after the previous play ends. The keywords are optional and ordered; `delay` and `every` range `0` to `3600` seconds, `repeat` `0` to `1000` (default `0`, one play), and `every` needs `repeat` of at least `1`. Without them the clip plays once right at the period start. Effects, `space`, amplitude, and overrides follow `music`.

A clip is period-bound like `speak`: it never fades in or out through a transition, starts at full level on its period start, and is cut at the period end, so later plays that do not fit are skipped. Every timeline entry restarts the schedule, even for a repeated preset; this is the key reading difference from `music`, which continues and crossfades.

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

### Effects and levels

- `pan` moves stereo position; intensity is the dry/wet percentage, so `0` preserves the original stereo signal and `100` applies the full waveform-driven pan.
- `modulation` varies amplitude.
- `doppler` is periodic proportional frequency modulation: the value is the sweep rate in cycles per second and intensity is the depth, ±0% to ±20% (`100` is strongest). On tones it bends the oscillator frequency; binaural, monaural, and box oscillators share one deviation derived from the carrier, so their beats stay exact. On ambiance and music it varies playback speed with the same proportion on every component and both channels. It differs from amplitude modulation, panning, and `shift`, and is not a spatial simulation. It is not supported for noise.
- `shift` supports tone, noise, ambiance, and music. It is a full-spectrum single-sideband frequency shifter: each channel is shifted separately, left by `+value/2` Hz and right by `-value/2` Hz, and intensity scales the phase-aligned shifted share from none at `0` to an equal dry/shifted mix at `100`, where the effect is strongest. Every component moves by the same absolute offset, so it is not pitch shifting, and stereo sources keep their image. A pure sine keeps its dry carrier and gains copies offset by the declared separation; non-sine harmonics move by fixed Hz offsets. Monaural and isochronic tracks shift their complete signal. On a binaural track each carrier is shifted separately, so the wet beat becomes the original beat plus `value`. Shifted white noise may be heard mainly as stereo decorrelation. It is spectral stereo motion, not a guaranteed binaural beat.
- `prism` supports tone, noise, ambiance, and music. It applies the Harmonic Box X pattern to the whole signal with the same single-sideband machinery as `shift`, centred so the average pitch is unchanged: each ear gets an upward and a downward copy at half level, left at `±3·value/2` Hz and right at `±value/2` Hz. Pairs across ears beat binaurally at `value`, the left ear monaurally at `3·value`, the right at `value`, and crossed pairs at `2·value`. Intensity is a dry/wet mix from the original at `0` to the copies alone at `100`, the strongest setting; only `100` is the pure pattern, and lower values add original-to-copy beats at `3·value/2` left and `value/2` right, dominant around `50`. It is spectral beat structure, not a guaranteed entrainment.
- `intensity` controls effect strength.
- `amplitude VALUE` controls matching left/right levels. `amplitude left LEFT right RIGHT` controls final channel levels independently; `left` always requires `right`. The per-channel gains apply after effects.

Tone supports `pan`, `modulation`, `doppler`, `shift`, and `prism`. Noise supports `pan`, `modulation`, `shift`, and `prism`; ambiance and music additionally support `doppler`. On external PCM, Doppler preserves left/right source audio and varies playback speed by up to plus or minus 20 percent at full intensity; each Doppler track has an independent cursor and resumes its current position when returning to fixed speed. Ambiance loops and music can end slightly earlier or later. `shift` uses fixed quadrature regardless of track waveform selection, adds no latency, and may color complex audio, shift content below about 20 Hz imperfectly, or alias near Nyquist. Numeric amplitude values for each channel, intensity, smoothness, and volume values are percentages from `0` through `100`. Multiple tracks combine, so a value is not a guarantee of final perceived loudness.

### Spatial movement

`space NAME speed VALUE` moves a track along a closed 3D path around the listener. It is optional on tone, noise, ambiance, and music, and always sits immediately before `amplitude`:

```spsq
@space drift -100 0 0 0 100 40 100 0 0 0 -100 -30

focus
  tone 300 binaural 10 effect modulation 10 intensity 40 space orbit speed 38 amplitude 25
  noise pink smooth 20 space drift speed 62 amplitude 4.5
```

- The renderer uses HRTF (MIT KEMAR measurements from 40 degrees below to overhead), so placement carries real interaural time, level, and spectral cues.
- Built-in paths: `orbit` (wide circle around the head), `spiral` (circles the head twice while rising from below to above and returning), `eight` (figure eight crossing in front of the face), and `zen` (close circle around the head).
- `@space NAME x y z x y z ...` declares a custom path: `x` is `-100` (left) to `100` (right), `y` is `-100` (behind) to `100` (in front), `z` is `-100` (below) to `100` (above), and `0 0 0` is the centre of the head. Values come in `x y z` triples, 2 through 256 points. The path is a smooth closed curve through the points (Catmull-Rom spline), travelled at an even speed, and the last point joins the first.
- `speed` is a `0`-`100` percentage on an exponential tempo scale: `0` is one cycle per hour, `25` about every 6.5 minutes, `50` about every 42 seconds, `75` about every 4.6 seconds, `100` two cycles per second; for a cycle every `T` seconds use `speed = 100 * ln(3600 / T) / ln(7200)` (about `38` for two minutes, `34` for three minutes, `28` for five minutes).
- Distance changes the sound: `amplitude` is the level at the centre of the head (`0 0 0`), the path edge (distance 100) is 6 dB quieter, and early room reflections grow from nothing at the centre to about 12 dB below the direct sound at the edge, which pushes the source outside the head. Sources behind are slightly darker and sources in front slightly brighter. Elevation uses measured HRTFs from 40 degrees below to directly overhead; directions lower than 40 degrees below use the lowest measurement, and height is the weakest of the three cues with a generic HRTF.
- Lossy Bluetooth codecs (AAC, SBC) can add a grainy, bubbling texture to spatialized sound, most audibly on noise, because the two ears' signals differ; the rendered file itself is clean. Recommend wired headphones for judging or enjoying `space`, and do not treat that texture as a sequence defect.
- HRTF models one point source, so the track's mid `(L+R)/2` is the moving point source and its side `(L-R)/2` stays on its own ears, following each ear's level. A spatialized `binaural` track keeps its beat: each ear still hears mainly its own carrier (at least about 8 dB above the other at the sides, about 15-20 dB in front, behind, and overhead) while the shared part moves. `pan`, `shift`, and `prism` keep their stereo movement on top of the moving source; `modulation` and `doppler` are unaffected.
- Between periods of the same track, `space` ramps like `waveform` (following the transition and steps): path to path blends positions, path to none glides the source into the centre of the head and back to the original signal, none to path glides out from the centre, and `speed` interpolates. A track type or source change still uses the boundary crossfade, each side keeping its own `space`. `silence` inherits the neighbouring `space`.

## Timeline and transitions

Timeline form:

```text
HH:MM:SS PRESET [TRANSITION [STEPS]]
```

The first entry is `00:00:00`; later timestamps strictly increase; at least two entries are required. Hours use `00`–`23`, and minutes and seconds use `00`–`59`.

The most important reading rule is directional:

> The transition and steps written on an entry govern the interval from that entry toward the next entry.

For example:

```spsq
00:00:00 silence smooth
00:00:20 focus
```

This means “move smoothly from silence toward `focus` during the first 20 seconds.” It does not mean that `smooth` begins after `00:00:20`.

Transitions:

- `steady` is linear and is the default.
- `ease-in` starts gently and accelerates.
- `ease-out` starts more quickly and settles gently.
- `smooth` eases at both ends.
- A declared custom transition name follows its evenly spaced points; it applies to compatible changes and silence fades, while automatic incompatible-channel crossfades stay linear.

Steps create an alternating forward/backward trajectory before finally arriving at the next state. There are `2 × steps + 1` legs, each needing at least five seconds, with a hard cap of 12 steps. A custom transition curve is reapplied on every leg. Explain steps as repeated oscillation between endpoint tendencies, not as additional timeline entries.

### Silence and fades

Built-in `silence` needs no declaration. Adjacent `silence -> active` and `active -> silence` boundaries become fade-compatible by retaining the active track shape while taking amplitude from or to zero.

To hold a preset and fade only near the end, the active preset is repeated where the fade starts:

```spsq
00:14:00 relax smooth
00:15:00 silence
```

The `smooth` on the `00:14:00` entry controls the final minute toward silence.

When corresponding channels have incompatible source types, effects, ambiance names, or music names, SynapSeq uses an automatic per-channel crossfade around the boundary. It uses up to 30 seconds on each available side and does not insert new timeline periods. Active-to-off and off-to-active channels receive equivalent boundary fades.

The final timestamp is the sequence duration. Each entry begins a period that lasts until the following timestamp; the final entry marks the terminal state rather than adding an unspecified extra duration.

## Validation boundaries

Common invalid conditions include:

- options after preset or timeline content;
- a track without exactly two-space indentation;
- a missing, duplicate, empty, or unknown preset;
- a template referenced directly by the timeline;
- a new track declared inside an inherited preset;
- timeline content inside `.spsc`;
- a first timestamp other than `00:00:00`;
- timestamps that do not strictly increase;
- fewer than two timeline entries;
- a resource path with an extension, absolute root, backslash, or `..`;
- out-of-range values or too many steps for the interval;
- `space` placed after `amplitude` or before `effect`, missing `speed`, or naming an undeclared path;
- `config` written after the speak text, an undeclared speak config, or an `@speak` without exactly seven in-range values or named after a built-in or `none`;
- an `@space` with an odd number of values, a value outside `-100..100`, or a built-in name.

When explaining invalid input, preserve the difference between intended meaning and accepted behavior. State what the line appears intended to mean, why SynapSeq rejects it, and what consequence that has. Leave creation of a corrected copy to `$create-spsq`; the original remains read-only.

## Explanation vocabulary

Use these distinctions consistently:

- **Explicit:** directly declared by syntax, such as duration, carrier frequency, or transition.
- **Resolved:** inherited or loaded through an accessible `.spsc`.
- **Inferred:** likely intent suggested by names, comments, or parameter choices.
- **Unknown:** properties of inaccessible dependencies or uninspected media.

Describe audible and structural behavior without promising focus, relaxation, sleep, treatment, cognitive improvement, or brain-state changes. Such labels express creative intent, not guaranteed outcomes.
