# SynapSeq Informal Grammar

This is a lightweight, line-oriented grammar intended to summarize the parser shape. It is not a full formal specification of every semantic validation rule.

```text
file                 = { line } ;

line                 = blank-line
                     | comment-line
                     | option-line
                     | preset-line
                     | track-line
                     | track-override-line
                     | timeline-line ;

blank-line           = whitespace-only ;

comment-line         = [indent] "#" text
                     | [indent] "##" text ;

option-line          = "@samplerate" integer
                     | "@volume" integer
                     | "@ambiance" name [path-or-url]
                     | "@music" name [path-or-url]
                     | "@clip" name [path-or-url]
                     | "@waveform" name waveform-point waveform-point { waveform-point }
                     | "@transition" name transition-point transition-point { transition-point }
                     | "@space" name space-point space-point { space-point }
                     | "@speak" name float float float float float float ("0" | "1")  (* warmth softness deesser pitch compression fade normalize *)
                     | "@extends" path-or-url ;

preset-line          = name
                     | name "from" name
                     | name "as" "template" ;

track-line           = indent2 tone-track
                     | indent2 noise-track
                     | indent2 ambiance-track
                     | indent2 music-track
                     | indent2 clip-track
                     | indent2 speak-track ;

tone-track           = [waveform-prefix] "tone" float tone-tail ;
tone-tail            = track-end
                     | beat-spec float track-end
                     | "effect" tone-effect float "intensity" float track-end
                     | beat-spec float "effect" tone-effect float "intensity" float track-end ;

noise-track          = "noise" noise-kind noise-tail ;
noise-tail           = track-end
                     | "smooth" float track-end
                     | "effect" noise-effect float "intensity" float track-end
                     | "smooth" float "effect" noise-effect float "intensity" float track-end ;

ambiance-track       = [waveform-prefix] "ambiance" name ambiance-tail ;
ambiance-tail        = track-end
                     | "effect" ambiance-effect float "intensity" float track-end ;

music-track          = [waveform-prefix] "music" name music-tail ;
music-tail           = track-end
                     | "effect" music-effect float "intensity" float track-end ;

clip-track           = [waveform-prefix] "clip" name schedule music-tail ;
speak-track          = [waveform-prefix] "speak" ["config" name] quoted-string schedule ["speed" float] ["voice" (quoted-string | word)] music-tail ;
schedule             = ["delay" float] ["repeat" integer] ["every" float] ;  (* delay/every 0 through 3600 s; repeat 0 through 1000 *)

track-end            = [space-spec] "amplitude" amplitude-value ;
space-spec           = "space" name "speed" float ;  (* built-in or @space name; speed 0 through 100 *)
space-point          = signed-float signed-float signed-float ;  (* x y z, each -100 through 100; 2 through 256 points *)

waveform-prefix      = "waveform" waveform ;
waveform             = name ;
waveform-point       = float ;  (* 0 through 100; 2 through 16384 points *)
transition-point     = float ;  (* non-decreasing 0 through 100; 2 through 256 points; first 0, last 100 *)
amplitude-value      = float | "left" float "right" float ;  (* each 0 through 100 *)
beat-spec            = "binaural" [ "left-right" | "right-left" ] | "monaural" | "box" | "isochronic" [ "standard" | "short" | "wide" ] ;
beat-kind            = "binaural" | "monaural" | "box" | "isochronic" ;
noise-kind           = "white" | "pink" | "brown" ;
tone-effect          = "pan" | "modulation" | "doppler" | "shift" | "prism" ;
noise-effect         = "pan" | "modulation" | "shift" | "prism" ;
ambiance-effect      = "pan" | "modulation" | "doppler" | "shift" | "prism" ;
music-effect         = "pan" | "modulation" | "doppler" | "shift" | "prism" ;

track-override-line  = indent2 "track" track-index override-kind override-value ;
track-index          = integer ;
override-kind        = "tone"
                     | "binaural"
                     | "monaural"
                     | "box"
                     | "isochronic"
                     | "waveform"
                     | "pan"
                     | "modulation"
                     | "doppler"
                     | "shift"
                     | "prism"
                     | "smooth"
                     | "amplitude"
                     | "left"
                     | "right"
                      | "intensity" ;
override-value       = signed-float | waveform ;

timeline-line        = time name [transition [steps]] ;
time                 = HH ":" MM ":" SS ;
transition           = builtin-transition | name ;
builtin-transition   = "steady" | "ease-in" | "ease-out" | "smooth" ;
steps                = integer ;

indent2              = exactly two leading spaces ;
name                 = validated identifier ;
integer              = strict base-10 integer ;
quoted-string        = '"' { char | '\"' | '\\' } '"' ;
speak-pause          = "{" float ("s" | "ms") "}" ;   (inside speak text)
float                = strict decimal number ;
signed-float         = float with optional leading "+" or "-" ;
path-or-url          = local path without extension | remote URL ;
```

Use this grammar as a compact map of accepted line shapes. For semantic rules, timeline behavior, inheritance restrictions, path normalization, and complete validation guidance, see the [SPSQ documentation](https://synapseq.org/docs/spsq).

Preset names must be unique without regard to letter case across the sequence and its imported `.spsc` files. There is no fixed preset-count limit. The sequence and all unique `.spsc` imports share a 1 MiB text-size limit; each preset still has 16 channel slots.

## Harmonic Box X

`tone 300 box 10 amplitude 15` renders Harmonic Box X: four oscillators, two per ear. With carrier `c` and beat `f`, the left channel plays `A = c + f/2` and `C = c - 5f/2`, and the right channel plays `B = c - f/2` and `D = c - 3f/2` (here 305 and 275 Hz left, 295 and 285 Hz right). A-B and D-C beat binaurally at `f`, A-C beats monaurally at `3f` in the left ear, B-D at `f` in the right ear, and A-D and C-B cross over at `2f`. Each ear averages its two oscillators. The beat must be non-negative and below `0.4 * carrier`, so the lowest oscillator stays above 0 Hz. `box` takes no channel modifier, accepts `pan`, `modulation`, `doppler`, `shift`, and `space` like the other tones, and is meaningful only on stereo headphones. Overrides use `track N box VALUE`; the Go builder uses `preset.Tone(300).Box(10)`.

## Doppler

`effect doppler VALUE intensity PERCENT` is periodic proportional frequency modulation inspired by the Doppler effect, not a spatial simulation, amplitude modulation, panning, or `shift`'s absolute translation. `VALUE` is the modulation rate in cycles per second (`doppler 8` sweeps up and down eight times a second), and `intensity` is the depth, linear from ±0% at `0` to ±20% at `100` (about ±3.2 semitones), the strongest setting; there is no dry/wet mix. The sweep follows the track waveform as an LFO (sine by default, so `f(t) = fc * (1 + depth * sin(phase))`), and the LFO phase accumulates continuously through transitions, so a ramp from `doppler 8` to `doppler 12` changes rate without jumps. Below 0.1 Hz the depth fades out, and `doppler 0` leaves the sound unchanged.

On tones, the oscillator phase accumulator is modulated directly: a 240 Hz tone at `intensity 25` sweeps between 228 and 252 Hz. Tones with several oscillators (`binaural`, `monaural`, `box`) add the same deviation, `carrier * depth * lfo`, to every oscillator, so their beats stay exact: `tone 240 binaural 8 effect doppler 8 intensity 25` moves 244 Hz left and 236 Hz right together by ±12 Hz while the difference stays 8 Hz. On isochronic tones only the carrier moves; the pulse rate is unchanged.

On ambiance and music, the source is read at a varying speed (`output(t) = input(position(t))` with `position' = 1 + depth * lfo`), equivalent to a modulated delay line, with 4-point cubic Hermite interpolation. Every component moves by the same proportion and both stereo channels share one position, so the stereo image is preserved. Each track has its own cursor; when the speed returns to normal the position is kept, ambiance keeps looping, and music can end slightly earlier or later. `doppler` is not available on noise.

Limits: faster-than-normal PCM reading can alias content close to Nyquist (at 44.1 kHz and `intensity 100`, content above about 18 kHz); on `box` with a beat above about `0.32 * carrier` at high intensity the lowest oscillator is clamped at 0 Hz; on complex material the sweep is not perceived uniformly, and `doppler` does not guarantee entrainment.

## Shift

`effect shift VALUE intensity PERCENT` is a full-spectrum frequency shifter, not a pitch shifter or amplitude modulation. Each channel becomes an analytic pair through an IIR all-pass Hilbert network and is rotated by a quadrature oscillator (single-sideband modulation), so every component moves by the same absolute offset: the left channel by `+VALUE/2` Hz and the right by `-VALUE/2` Hz, matching `binaural`. `VALUE` is the total interaural difference; a 240 Hz input with `shift 8` becomes 244 Hz left and 236 Hz right, and a 1000 Hz component becomes 1004 and 996 Hz. Harmonic ratios therefore change.

Left and right are processed independently, so stereo sources keep their image; mono sources feed both ears from one signal. `intensity` sets the shifted share linearly from none to half: `0` is dry only, `50` is 75% dry and 25% shifted, `100` is an equal dry/shifted mix. Within each ear the dry and shifted copies beat at `VALUE/2` Hz, and the depth of that beating equals the intensity, so `100` is the strongest effect; a fully shifted signal without the dry copy would beat only between the ears and sound weaker. The dry path is the same phase-aligned all-pass signal as the shifted path, with no added latency, so mixing does not comb-filter. Value and intensity changes glide over about 8 ms and the oscillator phase is continuous across transitions. `shift` ignores the track waveform.

Limits: unwanted-sideband suppression is about 45 dB or more above roughly `0.0005 * sample rate` (about 20 Hz at 44.1 kHz, 50 Hz at 96 kHz) and falls below it; components shifted below 0 Hz fold back around DC; content near Nyquist can alias. On complex material the interaural difference is not perceived uniformly, and `shift` does not guarantee entrainment.

## Prism

`effect prism VALUE intensity PERCENT` applies the Harmonic Box X pattern to the whole audio signal with the same single-sideband machinery as `shift`. Each ear is split into an upward and a downward copy of its complete spectrum, centred so the average pitch is unchanged: the left ear gets copies at `+3*VALUE/2` and `-3*VALUE/2` Hz, the right ear at `+VALUE/2` and `-VALUE/2` Hz, each at half level. A 240 Hz input with `prism 8` becomes 228 and 252 Hz left and 236 and 244 Hz right. As in `tone N box VALUE`, the pairs across the ears beat binaurally at `VALUE` (252-244 and 236-228), the left ear beats monaurally at `3*VALUE` and the right at `VALUE`, and the crossed pairs differ by `2*VALUE`.

Left and right are processed independently, so stereo sources keep their image. `intensity` is a linear dry/wet mix from the original alone at `0` to the copies alone at `100`, the strongest setting, since the two copies in each ear already beat against each other at full depth. Only at `100` is the pattern pure: below it the original sits between its copies and adds beats at half their spacing, `3*VALUE/2` left and `VALUE/2` right, which dominate around `50` (`prism 8 intensity 50` pulses mainly at 12 Hz left and 4 Hz right). The copies never raise the peak level above the input, and average loudness drops by up to about 4 dB. The dry path is phase-aligned with the copies and adds no latency; value and intensity glide over about 8 ms and the oscillator phase is continuous across transitions. `prism` ignores the track waveform, supports tone, noise, ambiance and music, and overrides use `track N prism VALUE`; the Go builder uses `preset.Tone(240).Prism(8)`.

Limits: content below about `1.5 * VALUE` Hz folds around DC; the analytic-signal limits of `shift` apply; on complex material the beats are not perceived uniformly, and `prism` does not guarantee entrainment.

## Isochronic wide

`tone 220 isochronic wide 10 amplitude 15` uses a fixed envelope independent of the waveform: sound occupies 75% of each cycle and the remaining 25% is silent. Each edge uses a smoothstep fade over 8% of the sound window, with a full-gain plateau between them. Waveform still defines the carrier, including custom waveforms; carrier pitch, pulse rate, and duration stay unchanged. There is no loudness compensation. Standard remains the default; standard, short and effect modulation are unchanged.

The Go builder supports `preset.Tone(220).Isochronic(10).Wide().Amplitude(15)`. It returns the same preset and affects only its last isochronic track. Last mode wins, updating the beat preserves it, conversions between tone types clear it, and new tracks do not inherit it. Missing or incompatible tracks are unchanged. String includes `isochronic wide` and ShortString includes `mode:wide`. Inherited numeric overrides and silence fades retain the mode; changing modes uses the existing boundary crossfade. The modifier is optional, belongs before the beat, and is rejected if misplaced, repeated, unknown, or missing its beat value.

`space` moves a track along a closed 3D path around the listener using HRTF rendering (MIT KEMAR, elevations from 40 degrees below to overhead). It is optional, works on every track type, and always comes right before `amplitude`: `noise pink smooth 20 space orbit speed 38 amplitude 5`. The built-in paths are `orbit` (wide circle around the head), `spiral` (circles the head twice while rising from below to above and returning), `eight` (figure eight crossing in front of the face), and `zen` (close circle around the head). `@space name x y z x y z ...` defines a custom path: `x` runs from -100 (left) to 100 (right), `y` from -100 (behind) to 100 (in front), `z` from -100 (below) to 100 (above), and `0 0 0` is the centre of the head. Points come in triples, from 2 to 256 of them; the path is a smooth closed curve through them (Catmull-Rom spline), travelled at an even speed. Names follow the usual name rules, cannot reuse a built-in name in any letter case, and must be unique across the sequence and its `.spsc` imports.

`speed` is a percentage from 0 to 100 on an exponential scale: 0 is one cycle per hour, 25 about every 6.5 minutes, 50 about every 42 seconds, 75 about every 4.6 seconds, and 100 two cycles per second. To get a cycle every `T` seconds, use `speed = 100 * ln(3600 / T) / ln(7200)` (about 38 for two minutes, 34 for three minutes, 28 for five minutes). Distance changes the sound: `amplitude` is the level at the centre of the head (`0 0 0`), the path edge (distance 100) is 6 dB quieter, and early room reflections grow from nothing at the centre to about 12 dB below the direct sound at the edge, which pushes the source outside the head. Sources behind are slightly darker and sources in front slightly brighter. Elevation uses measured HRTFs from 40 degrees below to directly overhead; directions lower than 40 degrees below use the lowest measurement, and height is the weakest of the three cues with a generic HRTF. Responses never boost any frequency above the input level, but filtering still raises peaks: full-scale bright material such as `noise white` above about amplitude `70` with `space` can clip.

The track's mid signal `(L+R)/2` is the moving point source; its side signal `(L-R)/2` stays on its own ears, following each ear's level, and shares each ear's delay; room reflections also reflect each ear's own input. A `binaural` track therefore keeps its beat: each ear still hears mainly its own carrier (at least about 8 dB above the other at the sides, about 15 to 20 dB in front, behind, and overhead), while the shared part of both carriers moves. `pan` and `shift` keep their stereo movement on top of the moving source, and `modulation` and `doppler` are unaffected.

Between periods of the same track, `space` ramps like `waveform`, following the period transition and steps: path to path blends positions, path to none glides the source into the centre of the head, where it becomes the original signal, none to path glides out from the centre, and speed interpolates. A change of track type or source still uses the boundary crossfade, each side keeping its own `space`. `silence` inherits the neighbouring `space`. Track overrides (`track N ...`) cannot change `space`.

## Speak

`speak [config NAME] "TEXT" [delay S] [repeat N] [every S] [speed N] [voice NAME] [effect ...] [space ...] amplitude ...` speaks text with the operating system's voice: AVSpeechSynthesizer on macOS, SAPI 5 on Windows, and espeak-ng on Linux (install the `espeak-ng` package; its voices sound synthetic and are named by language, such as `"Portuguese (Brazil)"`, and without `voice` it follows the system locale). Text goes in double quotes, accepts only the `\"` and `\\` escapes, and must contain spoken text. `speed` is a multiplier from `0.5` to `2.0` (default `1.0`); macOS cannot speak slower than about `0.56`. `voice` takes a voice ID or name, quoted when it has spaces (`voice "Ava (Premium)"`); without it the system default voice is used. `synapseq -voices-list` lists the installed voices. Effects, space, amplitude and overrides work as on `music`, and `speak` takes no `tone` override.

`delay`, `repeat` and `every` schedule the speech exactly as on `clip`: it waits `delay` seconds after its period starts, speaks the text, then speaks it `repeat` more times, waiting `every` seconds of silence after each one. They come right after the text, in that order, with the same ranges. For several phrases at different times, write one `speak` track per phrase:

```
relax
  speak "You are entering a deep state of calm." amplitude 60
  speak "Inhale slowly." delay 8 amplitude 60
  speak "Now exhale." delay 12 repeat 3 every 6 amplitude 60
```

`config NAME`, written right after `speak`, post-processes the synthesized voice, for example to soften it for meditation. It is optional and defaults to `none` (no processing). The built-in configs are `soft`, `warm`, `calm`, and `deep`; `@speak NAME WARMTH SOFTNESS DEESSER PITCH COMPRESSION FADE NORMALIZE` defines a custom one with exactly seven positional values:

| Value | Range | Effect |
|---|---|---|
| warmth | 0 to 100 | low-mid boost |
| softness | 0 to 100 | high-frequency roll-off |
| deesser | 0 to 100 | reduces harsh sibilance |
| pitch | -6 to 6 | pitch shift in semitones, duration preserved |
| compression | 0 to 100 | evens out loud and quiet syllables |
| fade | 0 to 5 | fade-in and fade-out in seconds |
| normalize | 0 or 1 | 1 scales the peak to about -1 dBFS |

Built-in values, in that order: `soft` 20 40 30 0 20 0.3 1, `warm` 50 30 30 0 30 0.3 1, `calm` 40 50 40 -1 40 0.5 1, `deep` 60 50 40 -2 40 0.5 1. Custom names follow the usual name rules, cannot reuse a built-in name or `none` in any letter case, and must be unique across the sequence and its `.spsc` imports. An unknown config name is a validation error.

```
@speak gentle 30 45 20 -1 25 0.8 1

relax
  speak config calm "Let go of the day." amplitude 60
  speak config gentle "Breathe in." delay 8 amplitude 60
```

The old inline pause markers such as `{2s}` and `{500ms}` were removed: a text that contains one is a validation error asking you to split it into `speak` tracks with `delay`. Any other `{` is ordinary text.

Speech never plays through a transition: it starts at full level on its period start and stops at the end of its period without fading, cutting the current phrase and skipping the plays left; other tracks on the same channel crossfade on their own side of the boundary. Every timeline entry restarts the schedule, even when consecutive periods hold the same speech.

Limits: at most 1,000 characters per `speak` track (accented letters count as one) and at most 10,000 distinct characters per sequence, including `@extends` (the same text with the same voice, speed and config counts once). Exceeding a limit is a validation error. Each distinct text, voice, speed and config is synthesized once.

All speech is synthesized before rendering starts, so playback stays real-time; the start delay grows with the amount of text. Parsing and `-test` accept `speak` on every platform. Rendering fails with an error if no speech engine is available (Linux without espeak-ng), a voice is not installed or synthesis fails; speech is never replaced by silence. The Go builder uses `preset.Speak("Relax.").Delay(8).Voice("Ava").SpeechSpeed(0.9)`.

## Clip

`@clip NAME [PATH]` declares a short audio file, and `clip NAME [delay S] [repeat N] [every S] [effect ...] [space ...] amplitude ...` plays it. A local path without extension resolves to `.mp3` first, then `.wav`, as on `@music`; files are read up to 10 MB. The clip waits `delay` seconds after its period starts, plays the file to its end, then plays `repeat` more times, waiting `every` seconds of silence after each play before the next: `clip bell delay 1 repeat 2 every 10 amplitude 30` plays three times, at 1 s, then 10 s after each play ends. All three keywords are optional but must come in that order; `delay` and `every` take seconds from `0` to `3600`, `repeat` an integer from `0` to `1000` (default `0`, a single play), and `every` above `0` requires `repeat` of at least `1`. Without them the clip plays once as soon as the period starts.

Like `speak`, a clip never plays through a transition: it starts at full level on its period start and stops at the period end, cutting a play or skipping the plays left if the period ends first; neighbouring tracks crossfade on their own side of the boundary. Every timeline entry restarts the schedule, even when the same preset or clip continues. Effects, space, amplitude and overrides work as on `music`, and `clip` takes no `tone` override. Clip files load when the clip first plays and stay cached for the render; a missing, oversized or undecodable file is a render error. The Go builder uses `builder.Clip("bell", "sounds/bell")` and `preset.Clip("bell").Delay(1).Repeat(2).Every(10)`.
