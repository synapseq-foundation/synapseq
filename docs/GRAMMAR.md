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
                     | "@waveform" name waveform-point waveform-point { waveform-point }
                     | "@transition" name transition-point transition-point { transition-point }
                     | "@space" name space-point space-point { space-point }
                     | "@extends" path-or-url ;

preset-line          = name
                     | name "from" name
                     | name "as" "template" ;

track-line           = indent2 tone-track
                     | indent2 noise-track
                     | indent2 ambiance-track
                     | indent2 music-track ;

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

track-end            = [space-spec] "amplitude" amplitude-value ;
space-spec           = "space" name "speed" float ;  (* built-in or @space name; speed 0 through 100 *)
space-point          = signed-float signed-float ;  (* x y, each -100 through 100; 2 through 256 points *)

waveform-prefix      = "waveform" waveform ;
waveform             = name ;
waveform-point       = float ;  (* 0 through 100; 2 through 16384 points *)
transition-point     = float ;  (* non-decreasing 0 through 100; 2 through 256 points; first 0, last 100 *)
amplitude-value      = float | "left" float "right" float ;  (* each 0 through 100 *)
beat-spec            = "binaural" [ "left-right" | "right-left" ] | "monaural" | "isochronic" [ "standard" | "short" | "wide" ] ;
beat-kind            = "binaural" | "monaural" | "isochronic" ;
noise-kind           = "white" | "pink" | "brown" ;
tone-effect          = "pan" | "modulation" | "doppler" | "shift" ;
noise-effect         = "pan" | "modulation" | "shift" ;
ambiance-effect      = "pan" | "modulation" | "doppler" | "shift" ;
music-effect         = "pan" | "modulation" | "doppler" | "shift" ;

track-override-line  = indent2 "track" track-index override-kind override-value ;
track-index          = integer ;
override-kind        = "tone"
                     | "binaural"
                     | "monaural"
                     | "isochronic"
                     | "waveform"
                     | "pan"
                     | "modulation"
                     | "doppler"
                     | "shift"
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
float                = strict decimal number ;
signed-float         = float with optional leading "+" or "-" ;
path-or-url          = local path without extension | remote URL ;
```

Use this grammar as a compact map of accepted line shapes. For semantic rules, timeline behavior, inheritance restrictions, path normalization, and complete validation guidance, see the [SPSQ documentation](https://synapseq.org/docs/spsq).

Preset names must be unique without regard to letter case across the sequence and its imported `.spsc` files. There is no fixed preset-count limit. The sequence and all unique `.spsc` imports share a 1 MiB text-size limit; each preset still has 16 channel slots.

## Isochronic wide

`tone 220 isochronic wide 10 amplitude 15` uses a fixed envelope independent of the waveform: sound occupies 75% of each cycle and the remaining 25% is silent. Each edge uses a smoothstep fade over 8% of the sound window, with a full-gain plateau between them. Waveform still defines the carrier, including custom waveforms; carrier pitch, pulse rate, and duration stay unchanged. There is no loudness compensation. Standard remains the default; standard, short and effect modulation are unchanged.

The Go builder supports `preset.Tone(220).Isochronic(10).Wide().Amplitude(15)`. It returns the same preset and affects only its last isochronic track. Last mode wins, updating the beat preserves it, conversions between tone types clear it, and new tracks do not inherit it. Missing or incompatible tracks are unchanged. String includes `isochronic wide` and ShortString includes `mode:wide`. Inherited numeric overrides and silence fades retain the mode; changing modes uses the existing boundary crossfade. The modifier is optional, belongs before the beat, and is rejected if misplaced, repeated, unknown, or missing its beat value.

`space` moves a track along a closed path around the listener using HRTF rendering (MIT KEMAR, horizontal plane). It is optional, works on every track type, and always comes right before `amplitude`: `noise pink smooth 20 space halo speed 40 amplitude 5`. The built-in paths are `halo` (circle), `wings` (figure eight), `tunnel` (back to front and back) and `sweep` (left to right and back). `@space name x y x y ...` defines a custom path: `x` runs from -100 (left) to 100 (right), `y` from -100 (behind) to 100 (in front), and `0 0` is the centre of the head. Points must come in pairs, from 2 to 256 of them, and the last point joins the first. Names follow the usual name rules, cannot reuse a built-in name in any letter case, and must be unique across the sequence and its `.spsc` imports.

`speed` is a percentage from 0 to 100 on an exponential scale: 0 is one cycle per hour, 25 about every 6.5 minutes, 50 about every 42 seconds, 75 about every 4.6 seconds, and 100 two cycles per second. To get a cycle every `T` seconds, use `speed = 100 * ln(3600 / T) / ln(7200)` (about 38 for two minutes, 28 for five minutes). Distance changes level: `amplitude` is the level at the centre of the head (`0 0`), and the path edge (distance 100) is 6 dB quieter, so `halo` and `wings` points at the edge play about 6 dB below `amplitude` and paths through the centre swell as they pass. Sources behind the listener are also slightly darker and sources in front slightly brighter, which strengthens the front/back cue.

The track's mid signal `(L+R)/2` is the moving point source; its side signal `(L-R)/2` stays on its own ears, scaled by distance like the source, and shares each ear's delay. A `binaural` track therefore keeps its beat: each ear still hears mainly its own carrier (at least about 11 dB above the other at the sides, 20 to 30 dB in front and behind), while the shared part of both carriers moves. `pan` and `shift` keep their stereo movement on top of the moving source, and `modulation` and `doppler` are unaffected.

Between periods of the same track, `space` ramps like `waveform`, following the period transition and steps: path to path blends positions, path to none glides the source into the centre of the head, where it becomes the original signal, none to path glides out from the centre, and speed interpolates. A change of track type or source still uses the boundary crossfade, each side keeping its own `space`. `silence` inherits the neighbouring `space`. Track overrides (`track N ...`) cannot change `space`.
