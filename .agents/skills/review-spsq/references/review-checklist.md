# SPSQ Technical Review Checklist

## Contents

- [Evidence order](#evidence-order)
- [Syntax and placement](#syntax-and-placement)
- [Options and dependencies](#options-and-dependencies)
- [Presets and inheritance](#presets-and-inheritance)
- [Tracks and values](#tracks-and-values)
- [Timeline semantics](#timeline-semantics)
- [Structural quality](#structural-quality)
- [Common valid-but-surprising behavior](#common-valid-but-surprising-behavior)

## Evidence order

Use evidence in this order:

1. current parser and sequence-builder diagnostics;
2. `docs/GRAMMAR.md` for line shapes and tokens;
3. [the SPSQ documentation](https://synapseq.org/docs/spsq) for semantic behavior;
4. bundled review references;
5. comments, names, and apparent author intent.

Never downgrade a validator failure to an artistic preference. Never promote an inference into an objective error.

## Syntax and placement

Check:

- the file is line-oriented and contains no assumed quoted-string syntax;
- options start with `@`, appear at top level, and precede presets or timeline content;
- lines resembling `# @option` are comments, not active options;
- presets and timeline entries are top-level;
- tracks and overrides use exactly two ASCII spaces;
- no track or override appears before a preset or after the timeline begins;
- names begin with an ASCII letter, use only letters, digits, `_`, or `-`, and remain within 20 characters;
- `silence` is not redefined;
- numeric tokens are ordinary decimals, not scientific notation, `NaN`, or `Inf`;
- only documented keywords, effects, waveforms, transitions, and track forms are used;
- token order matches the accepted track form.

Comments beginning with `##` are retained as sequence metadata. Ordinary `#` comments are ignored structurally.

## Options and dependencies

Accepted options are:

- `@samplerate INTEGER`;
- `@volume INTEGER`;
- `@ambiance NAME [PATH-OR-URL]`;
- `@music NAME [PATH-OR-URL]`;
- `@clip NAME [PATH-OR-URL]`;
- `@waveform NAME POINT POINT [POINT ...]`;
- `@transition NAME POINT POINT [POINT ...]`;
- `@space NAME X Y Z X Y Z [X Y Z ...]`;
- `@speak NAME WARMTH SOFTNESS DEESSER PITCH COMPRESSION FADE NORMALIZE`;
- `@extends PATH-OR-URL`.

Check:

- sample rate is a positive integer;
- volume is `0` through `100`;
- resource names are valid and unique where required;
- every ambiance/music/clip track references a declaration;
- every declaration that appears intended for playback is actually referenced;
- each custom transition has 2 through 256 non-decreasing `0..100` points, starts at `0`, ends at `100`, and does not use a built-in transition name;
- local paths are relative, use `/`, contain no `..`, spaces, backslashes, roots, drive prefixes, or extensions;
- local ambiance resolves `.wav` before `.mp3`;
- local music resolves `.mp3` before `.wav`;
- local clips resolve `.mp3` before `.wav` and are read only up to 10 MB;
- local extends resolves to `.spsc`;
- remote resources identify or serve WAV/MP3 where validation can verify them;
- dependencies exist and are readable.
- custom waveform names are valid, unique across the merged sequence, and do not conflict case-insensitively with `sine`, `square`, `triangle`, or `sawtooth`;
- each custom waveform has 2 through 16384 ordinary decimal points, all in `0..100`;
- every custom waveform reference resolves with exact case.

An `.spsc` may contain options and presets but no timeline or nested `@extends`. Do not report a declared-but-unused ambiance or music resource as invalid; classify it as an efficiency warning.

## Presets and inheritance

Check:

- preset names are unique;
- normal presets contain at least one direct or inherited track;
- template presets are used only as inheritance sources;
- a timeline never references a template;
- `from` references an earlier template;
- inherited presets declare overrides, never new tracks;
- templates contain tracks, not overrides;
- override indexes exist in the inherited layout;
- override kinds match the inherited track and effect;
- relative numeric overrides use a leading `+` or `-`;
- waveform overrides use an absolute built-in or declared custom waveform name;
- preset names are unique without regard to letter case across the sequence and imported `.spsc` files;
- the sequence and its unique imports fit within the 1 MiB aggregate text-size limit; there is no fixed preset-count limit;
- direct presets remain within 16 channels;
- current override indexes remain within `1` through `15`.

Resolve inherited values before reviewing effective amplitude, beat rates, effects, or channel compatibility.

Look for valid but questionable structure:

- templates with no derived presets;
- templates used by only one trivial variant;
- multiple direct presets with substantial identical multi-track layouts;
- presets never used by the timeline or inheritance;
- derived presets whose many overrides obscure rather than reduce duplication;
- redundant presets with identical effective channel states.

These are warnings or optional refactoring suggestions, not syntax errors.

## Tracks and values

Supported source families:

- `tone`;
- `noise`;
- `ambiance`;
- `music`;
- `clip`;
- `speak`.

### Tones

```spsq
  tone 220 amplitude 15
  tone 220 binaural 10 amplitude 15
  tone 220 binaural left-right 10 amplitude 15
  tone 220 binaural right-left 10 amplitude 15
  tone 220 monaural 10 amplitude 15
  tone 220 box 10 amplitude 15
  tone 220 isochronic 10 amplitude 15
  tone 220 isochronic standard 10 amplitude 15
  tone 220 isochronic short 10 amplitude 15
  tone 220 isochronic wide 10 amplitude 15
```

Tone may be pure, binaural, monaural, box (Harmonic Box X), or isochronic. Built-in waveforms are `sine`, `square`, `triangle`, and `sawtooth`; declared custom names are accepted in the same waveform position.

**Binaural modifiers**

Syntax: `tone 220 binaural [left-right|right-left] 10 amplitude 15`. The optional modifier precedes the non-negative beat value. Omitted/left-right gives 225 Hz left and 215 Hz right; right-left swaps them. These orientation modifiers are accepted only in binaural declarations. Numeric inherited overrides preserve the mode. Different modes use boundary crossfades; silence fades preserve the active mode. Effects process the resulting pair normally.

**Isochronic modes**

Syntax: `tone 220 isochronic [standard|short|wide] 10 amplitude 15`. The optional modifier precedes the non-negative beat rate. Omitted and `standard` preserve the existing audio exactly. `short` compresses one entire standard envelope cycle into the first half of each beat cycle, multiplies its gain by 0.75, and is silent during the second half. A smoothstep window fades each boundary over 8% of the compressed interval. Carrier waveform/frequency, beat rate and session duration are unchanged. No loudness compensation is applied; perceived subtlety depends on waveform and composition. Effects continue to process the generated signal; `effect modulation` is unchanged.

Modifiers are exclusive to isochronic declarations, including `.spsc`; unknown, repeated or misplaced tokens and missing beat values are errors. Numeric inherited overrides preserve the mode and do not accept modifier tokens. Matching modes interpolate normally, mode changes use existing boundary crossfades (up to 30 seconds on each available side), and silence fades preserve the active mode. Monaural declarations do not accept tone modifiers.

**Isochronic wide**

`tone 220 isochronic wide 10 amplitude 15` uses a fixed envelope independent of the waveform: sound occupies 75% of each cycle and the remaining 25% is silent. Each edge uses a smoothstep fade over 8% of the sound window, with a full-gain plateau between them. Waveform still defines the carrier, including custom waveforms; carrier pitch, pulse rate, and duration stay unchanged. There is no loudness compensation. Standard remains the default; standard, short and effect modulation are unchanged.

### Effects and values

Effects:

- tone: `pan`, `modulation`, `doppler`, `shift`, `prism`;
- noise: `pan`, `modulation`, `shift`, `prism`;
- ambiance/music/clip/speak: `pan`, `modulation`, `doppler`, `shift`, `prism`.

Check:

- carrier and beat/resonance values are non-negative;
- binaural and monaural beats remain below twice the carrier;
- `box` beats are non-negative and below `0.4 * carrier`, and `box` has no `left-right`/`right-left` modifier;
- left and optional right amplitude values, and effect intensity, are `0` through `100`;
- a one-value amplitude is interpreted as matching left/right levels; explicit stereo amplitude must use `left VALUE right VALUE`; review asymmetric levels as intentional channel balance after `pan`;
- noise smoothness is `0` through `100`;
- effect values are non-negative;
- `smooth` appears only on noise and before any effect;
- effect is followed by its value, `intensity`, then an optional `space`, then amplitude;
- `space NAME speed VALUE` appears at most once, immediately before `amplitude`, on any track type; `speed` is `0` through `100`; `NAME` is `orbit`, `spiral`, `eight`, `zen`, or a declared `@space`;
- `@space` has 2 through 256 complete `x y` pairs, each value `-100` through `100`, and a unique name that is not built-in in any letter case;
- external resource names match declarations.
- custom points are interpreted as evenly spaced bipolar values (`0 -> -1`, `50 -> 0`, `100 -> +1`) with circular linear interpolation;
- an isochronic custom waveform shapes both carrier and gate in `standard`/`short`, while `wide` uses it only for the carrier;
- a non-sine waveform with `doppler` intentionally shapes tone pitch or external playback-speed movement; `doppler` intensity is modulation depth (±20% at `100`), its value is the sweep rate in Hz, binaural/monaural/box beats stay exact under it, and `doppler 0` is inert;
- waveform prefixes on ambiance/music affect pan, modulation, or Doppler playback-speed motion, not the external PCM itself; Doppler preserves source stereo, uses a cursor independent from other tracks, and resumes position when returning to fixed speed, while `shift` uses a fixed quadrature oscillator;
- `shift` values are total Hz separation, intensity scales the shifted share linearly from none at `0` to an equal dry/shifted mix at `100` (the strongest effect), adding copies translated by `+value/2` Hz left and `-value/2` Hz right, each ear shifted separately;
- `prism` values are the box beat `f` in Hz; intensity is dry/wet from the original at `0` to the copies alone at `100` (the strongest), with copies at `±3f/2` Hz left and `±f/2` Hz right; check that `f` suits the material, that low content above about `1.5f` Hz dominates, that `prism` is not stacked with `box` or `binaural` tones at conflicting beats, and flag intermediate intensity (roughly 20-90) when the box rates are the goal, because the original then beats against its copies at `3f/2` left and `f/2` right, dominant around `50`;
- `pan` intensity is dry/wet: zero preserves the original stereo signal and full intensity applies the waveform-driven pan;
- pure sine shift keeps the dry carrier at every intensity and beats against its shifted copy inside each ear, while non-sine harmonics, beat tracks, and noise produce more complex or subtle results;
- binaural plus shift keeps the original binaural pair in the dry portion at every intensity and may create multiple wet spectral components;
- `shift` is not classified as a generated binaural beat, and claims of guaranteed entrainment or perceptual response are unsupported.

Spatial movement:

- `space` moves the track's mid `(L+R)/2` with HRTF and keeps its side `(L-R)/2` on its own ears, so `binaural`, `pan`, `shift`, and `prism` keep their stereo character. Do not warn that `space` removes a binaural beat. Note only that at the sides the far ear's carrier separation drops to about 8 dB, so a binaural `space` track that dwells at one side for long reads slightly more acoustic there;
- high `speed` (roughly above `75`, faster than a cycle every ~4.6 seconds) over long periods can feel busy or fatiguing; slow values (up to about `40`, roughly 100 seconds per cycle or slower) suit sustained sessions;
- several tracks on the same path and speed move together and can read as one object; review whether that is intended or whether paths, speeds, or start states should differ;
- warn when full-scale bright material (for example `noise white` above about amplitude `70`) uses `space`, because filtering can raise peaks into clipping;
- `space` changes between periods of the same track ramp with the period transition; only track type or source changes crossfade;
- Lossy Bluetooth codecs (AAC, SBC) can add a grainy, bubbling texture to spatialized sound, most audibly on noise, because the two ears' signals differ; the rendered file itself is clean. Recommend wired headphones for judging or enjoying `space`, and do not treat that texture as a sequence defect.

Do not invent unsupported codecs, effects, source types, or implied parameters.

## Timeline semantics

Timeline form:

```text
HH:MM:SS PRESET [TRANSITION [STEPS]]
```

Check:

- the first entry is exactly `00:00:00`;
- each field uses two digits and valid hour/minute/second ranges;
- timestamps strictly increase;
- at least two entries exist;
- every referenced preset exists and is playable;
- transitions are `steady`, `ease-in`, `ease-out`, `smooth`, or a declared custom transition;
- steps are non-negative, at most 12, and fit the interval;
- total duration equals the final timestamp.

The transition and steps on an entry control the interval toward the next entry. Steps create `2 × steps + 1` alternating legs, each requiring at least five seconds. A custom curve repeats on each leg; automatic incompatible-channel crossfades remain linear.

Review:

- duration of every interval;
- whether a first `silence` produces an intentional entrance;
- whether an active preset repeated before final `silence` intentionally starts a late fade;
- whether final `silence` provides an intentional landing;
- consecutive or intermediate silence that adds no useful behavior;
- transitions too short to make large parameter changes feel controlled;
- steps that add unnecessary oscillation;
- long holds with no changing parameters;
- abrupt growth without later release;
- comments or phase names contradicted by the actual timeline.

### Speak tracks

Check:

- text is double-quoted, contains spoken text, and uses only `\"` and `\\` escapes; no removed `{2s}`-style pause markers remain;
- schedule keywords follow the text in the order `delay`, `repeat`, `every` (before `speed`/`voice`), with the same ranges as `clip`; phrases meant to follow each other use separate `speak` tracks whose delays leave room for each phrase;
- `config NAME`, when present, comes right after `speak` and before the text, and names a built-in (`soft`, `warm`, `calm`, `deep`; `none` is the default) or a declared `@speak`; each `@speak` has exactly seven values in range (warmth, softness, deesser, compression `0` to `100`; pitch `-6` to `6`; fade `0` to `5` s; normalize `0` or `1`), a unique name across `@extends`, and no built-in or `none` name;
- speak post-processing suits the intent: meditation guidance usually benefits from `calm` or similar softening; pitch beyond about `-3`/`+3` semitones, compression or warmth near `100`, or fades longer than the phrase gap can sound artificial or swallow words; mixing many configs for the same narrator sounds like different speakers;
- `speed` is `0.5` through `2.0` and precedes `voice`; values below about `0.56` sound the same on macOS;
- a named `voice` exists on the target platform (`synapseq -voices-list`); voice names differ between macOS, Windows, and Linux (espeak-ng names voices by language, such as "Portuguese (Brazil)"), and Linux needs the `espeak-ng` package;
- each speech schedule fits inside its period: `delay + (repeat + 1) * phrase length + repeat * every`; speech never fades and is cut at the period end;
- every timeline entry restarts the speech schedule, including repeated presets used as hold or fade markers; confirm repeated phrases are intended;
- speech level sits clearly above beats and noise (typically 20 to 40 points higher) without clipping the mix;
- each track stays within 1,000 characters, and the sequence (with `@extends`) within 10,000 distinct spoken characters; split long scripts across presets and periods;
- long scripts add start-up delay because all speech is synthesized before rendering.

### Clip tracks

Check:

- the form is `clip NAME [delay S] [repeat N] [every S] ...` with the schedule keywords in that order; `delay` and `every` are `0` through `3600` seconds, `repeat` is `0` through `1000`, and `every` above `0` has `repeat` of at least `1`;
- the schedule fits its period: `delay + (repeat + 1) * clip length + repeat * every` should not exceed the period, because the clip is cut at the period end and remaining plays are skipped;
- a repeated preset restarts the clip schedule at every timeline entry; confirm repeated chimes at hold or fade markers are intended;
- clips never fade through transitions, so a loud clip right at a period start can sound abrupt; prefer a short `delay` or a clip with its own soft attack;
- the clip file is short (a cue, chime, or bell) rather than a bed that belongs on `music`.

## Structural quality

Compare effective tracks by channel order between every consecutive pair of presets.

Compatible source and effect layouts interpolate. Incompatible source types, effect types, ambiance names, or music names trigger automatic per-channel boundary crossfades of up to 30 seconds on each available side. Active/off boundaries receive equivalent fades.

Check:

- whether track ordering aligns intended counterparts;
- whether an automatic crossfade is expected or accidental;
- whether source changes are masked by short neighboring periods;
- whether the same effective preset repeats with no parameter evolution;
- whether a repeated preset instead serves a valid hold or fade marker;
- whether unused channel slots alternate active/off;
- whether unnecessary preset duplication obscures the narrative.

## Common valid-but-surprising behavior

- Commented options do not apply; defaults may make the file valid anyway.
- Two identical timeline states do not evolve merely because a transition keyword is present.
- A transition belongs to the interval after the line where it is written.
- Music becomes silent when its finite file ends; the SPSQ timeline may continue.
- A clip restarts its schedule on every timeline entry, including repeated presets used as fade markers.
- Ambiance loops and may expose MP3 padding at loop points.
- A source/effect mismatch crossfades instead of interpolating parameters.
- Amplitude is a control percentage, not dB SPL.
- `space` changes level with distance: `amplitude` is reached only at `0 0 0`, edge positions play about 6 dB lower with more room reflections, and paths through the centre swell as they pass. Check that the perceived balance still fits the mix;
- Front/back and height movement (custom paths along `y` or `z`, or `spiral`) are weaker cues than left/right on headphones, especially on pure low tones; broadband material reads more clearly. Report a front/back-only or height-only path on a low tone as a likely weak effect, not an error;
- A spatialized `binaural` track is valid but no longer delivers separate carriers to each ear.
- Compatible waveform changes, including custom-to-built-in changes, morph by phase-aligned table interpolation rather than boundary crossfade.
- A syntactically valid combination can still be dense, masked, abrupt, or artistically incoherent.
