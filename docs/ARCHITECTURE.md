# SynapSeq Architecture

This document explains how SynapSeq is structured today, how data flows through the system, and which architectural boundaries contributors should preserve.

It is written for contributors who need to understand the codebase beyond individual packages. The goal is not to document every function, but to make the major runtime flows and package responsibilities easy to follow.

## Architecture Goals

SynapSeq is organized around a few practical goals:

- keep the public API small and stable;
- keep the text format pipeline explicit and understandable;
- keep the audio renderer modular without turning it into an interface-heavy framework;
- keep package boundaries readable enough that contributors can change one area without guessing how the rest of the system works.

## Guiding Invariants

These invariants are important when changing the codebase:

1. `core` is the public runtime Go API. External consumers should be able to load sequences, inspect metadata, render WAV, stream PCM, and generate JSON dumps through `core` without importing internal packages. Public construction and conversion helpers such as `spsq` and `sbg` return `core.LoadedContext` values.
2. `cmd/synapseq` is the CLI shell. It parses flags, dispatches commands, and orchestrates output, but it should not absorb parser or renderer logic.
3. `internal/types` must remain a dependency leaf. It defines the domain model and must not import other internal packages.
4. `internal/sequence` owns sequence loading and construction. `internal/parser` parses the DSL, but `internal/sequence` is responsible for turning parsed content into a valid `types.Sequence`.
5. `internal/audio` owns synthesis and rendering. `core` calls it, but does not reimplement audio concerns.
6. `internal/remote` is an optional source of `.spsq` files. Once a Remote sequence is downloaded, it goes through the same main pipeline as any local sequence.
7. `spsq` is the public programmatic builder API for generating `.spsq` text. It should remain a construction helper that hands generated content to `core.LoadContent` rather than owning parsing, validation, dumping, or rendering.

## High-Level Runtime Flow

The main end-to-end runtime looks like this:

```mermaid
flowchart TD
	CLI[cmd/synapseq\nCLI entry and dispatch] --> Core[core\nAppContext and LoadedContext]
	CLI --> SBG[sbg\nSBaGen converter API]
	SBG --> SPSQ
	SPSQ[spsq\nprogrammatic .spsq builder] --> Core
	Core --> Seq[internal/sequence\nload and build Sequence]
	Seq --> Parser[internal/parser\nparse DSL tokens and structures]
	Seq --> Types[internal/types\ndomain model]
	Core --> Audio[internal/audio\nPCM and WAV rendering]
	Audio --> External[external\nffplay and ffmpeg integration]
	CLI --> Remote[internal/remote\nindex, cache, download]
	Remote --> Core
```

There are two main paths:

- a local sequence path, where the CLI loads a user-provided `.spsq` file;
- a Remote path, where the CLI resolves a remote entry first, downloads it, and then reuses the same loading and rendering pipeline.

Programmatic Go callers can also construct `.spsq` content with `spsq.New(ctx)` and load it through `Builder.Load()`. From that point on, the content uses the same sequence loading, validation, dumping, and audio rendering pipeline as hand-written text.

## Package Map

### `cmd/synapseq`

This is the executable entry layer.

- `main.go` handles process startup, flag parsing, and top-level command routing.
- `dispatch.go` executes special commands such as `-version`, `-sbg`, and `-sync`, `-list`, `-search`, `-info`, `-download`, `-get`, `-clean`.
- `sequence_handlers.go` handles the standard local sequence flow.
- `output.go` routes loaded sequences to JSON dump, stream, WAV, playback, or MP3 conversion.
- `remote.go` implements CLI-facing Remote commands.

This package should remain a shell around the rest of the system rather than a new home for parser, sequence, or renderer logic.

The `-manual` command is intentionally kept as a discovery shortcut, but it now points users to the canonical repository documents instead of maintaining a second syntax manual inside the binary.

### `core`

This is the public API of SynapSeq.

- `AppContext` carries execution settings such as verbose output.
- `LoadedContext` wraps a loaded sequence and exposes the main operations: `WAV`, `Stream`, `JSON`, and metadata accessors.

The purpose of `core` is to hide internal package wiring behind a small and stable surface.

### `spsq`

This is a public Go API for constructing `.spsq` sequence text programmatically.

- `Builder` records options and timeline entries through fluent method calls.
- `Preset` records tracks and effects for a named preset.
- `Load(ctx)` renders the accumulated builder state as `.spsq` text, validates it through the provided `core.AppContext`, and returns the resulting `LoadedContext`.
- Generated content remains available through `LoadedContext.RawContent()` when callers need the source text.

This package is intentionally a builder, not a parser or renderer. Final sequence loading and validation remain owned by `internal/sequence`, and synthesis remains owned by `internal/audio`.

### `internal/types`

This package defines the domain model used throughout the system.

It includes:

- `Sequence`, `SequenceOptions`, `Period`, `Track`, `Channel`, `Preset`;
- domain values such as symbolic waveform names and definitions, track type, transition type, and effect type;
- Remote metadata types such as `RemoteEntry` and `RemoteIndex`;
- parser-side option accumulation types such as `ParseOptions`.

This package is intentionally pure and should remain free of dependencies on other internal packages.

### `internal/parser`

This package parses the `.spsq` DSL into structured intermediate data.

It owns lexical and syntactic interpretation of lines such as:

- options;
- presets;
- track declarations;
- track overrides;
- timeline statements;
- comments.

It should parse the language, not own final sequence assembly.

### `internal/sequence`

This package loads text sequences, resolves extends and presets, and builds validated `types.Sequence` values.

It is the bridge between parsing and execution.

### `internal/audio`

This package renders audio from sequence periods and tracks.

The root package owns `AudioRenderer` and the main rendering loop. Supporting responsibilities are split into focused subpackages such as:

- `audio/audiosource` for shared WAV/MP3 external audio mechanics: loading callbacks, decoding, caching, resampling, sample reading, playback mode handling, named-source indexing, and prepared runtime buffers;
- `audio/ambiance` for ambiance-specific policy around external audio: looped playback, ambiance file loading, and source-scoped runtime behavior. WAV is preferred for loopable ambiance; MP3 is supported but may contain codec delay or padding that creates loop gaps;
- `audio/music` for music-specific policy around external audio: finite playback, music file loading, and channel-scoped runtime behavior. Music does not loop automatically and prefers MP3 before WAV during local path resolution;
- `audio/effects` for panning, modulation, proportional doppler frequency modulation, full-spectrum SSB frequency shifting and the prism split, waveform morph, and effect runtime helpers;
- `audio/speak` for speak tracks: it synthesizes every reachable utterance in parallel through `github.com/synapseq-foundation/native-speech` before rendering, then plays the in-memory PCM through `audio/audiosource` with finite playback. Synthesis is too slow for the render loop, so speech is the one external source loaded eagerly;
- `audio/sources` for compiled source evaluators such as pure tone, binaural, monaural, harmonic box, isochronic, noise, ambiance, and music;
- `audio/sync` for temporal synchronization and per-period updates;
- `audio/wavetable` for built-in table generation, custom point interpolation, and dense rendering IDs;
- `audio/output` and `audio/pcm` for output encoding;
- `audio/status` for rendering progress and status output.

Inside the root package, the engine is currently being decomposed into three explicit layers:

- a compiled temporal layer (`renderPlan`) that turns `[]types.Period` into time windows and resolved per-period cues;
- a compiled signal layer (`channelSignalState`) that carries already-resolved waveform, effect, amplitude, and increment data for the active channel state;
- a mutable runtime layer (`types.Channel`) that now trends toward phase, offsets, and smoothing state rather than full semantic ownership of the signal.

Waveform names remain symbolic through parsing, preset inheritance, extends merging, inspection, and timeline construction. Renderer creation compiles custom definitions once, assigns stable built-in IDs followed by dense custom IDs, and pre-resolves period cues. No name lookup or custom-point interpolation occurs per sample.

### `internal/remote`

This package manages SynapSeq Remote sequences:

- index loading and sync;
- local cache management;
- entry lookup;
- downloading sequences.

Remote is optional input infrastructure, not part of the renderer itself.

### `sbg`

This public package parses supported SBaGen input and maps its structured values into the public `spsq` builder. `New` receives a caller-owned `core.AppContext`, and its `LoadFile` and `LoadContent` methods return validated `core.LoadedContext` values. The CLI writes `RawContent()` to the requested destination.

`sbg.go` coordinates reading, parsing, conversion, and validation. `parser.go` owns line classification, source diagnostics, duplicate detection, and the absolute base used by relative timeline entries. Parsing of definitions, options, and voices lives in `definition.go`, `option.go`, and `voice.go`.

`conversion.go` builds SPSQ presets, while `timeline.go` parses times and emits timeline entries. `name.go` handles name validation and collision resolution; `music.go` resolves local music paths. Shared parsed values remain in `types.go`. Conversion continues through `spsq.Builder.Load`, so this package does not implement a separate sequence loader or renderer.

### `internal/cli`

This package contains CLI-oriented infrastructure used by the executable:

- flag definitions and parsing;
- special command resolution;
- help and version output;
- text styling for terminal output.

It is internal because it serves the executable, but it is kept separate from `cmd/synapseq` so the command package remains focused on orchestration.

### Other supporting packages

- `internal/diag` centralizes structured diagnostics and source-aware parse errors.
- `internal/timeline` provides transition math used by rendering.
- `internal/preset` supports preset-related resolution and helpers.
- `internal/resource` abstracts file access and local or remote loading.
- `internal/nameref` centralizes name validation and reference handling.
- `internal/textstyle` supports terminal styling used by CLI-facing output.

## Package Boundaries

The current dependency shape can be summarized like this. It is intentionally simplified rather than exhaustive:

```mermaid
flowchart LR
	CMD[cmd/synapseq] --> CLI[internal/cli]
	CMD --> REMOTE[internal/remote]
	CMD --> CORE[core]
	CMD --> EXT[external]
	SPSQ[spsq] --> CORE
	SPSQ --> TYPES

	CORE --> SEQ[internal/sequence]
	CORE --> AUDIO[internal/audio]

	SEQ --> PARSER[internal/parser]
	SEQ --> PRESET[internal/preset]
	SEQ --> RESOURCE[internal/resource]
	SEQ --> TYPES[internal/types]

	PARSER --> TYPES
	PRESET --> TYPES
	AUDIO --> TYPES
	REMOTE --> TYPES

	AUDIO --> SYNC[internal/audio/sync]
	AUDIO --> SOURCES[internal/audio/sources]
	AUDIO --> EFFECTS[internal/audio/effects]
	AUDIO --> AMB[internal/audio/ambiance]
	AUDIO --> MUSIC[internal/audio/music]
	AUDIO --> SPEAK[internal/audio/speak]
	AUDIO --> ASRC[internal/audio/audiosource]
	AUDIO --> WAVETABLE[internal/audio/wavetable]
	AUDIO --> STATUS[internal/audio/status]
	AUDIO --> OUTPUT[internal/audio/output]
	AUDIO --> PCM[internal/audio/pcm]

	OUTPUT --> PCM
	SOURCES --> EFFECTS
	SOURCES --> ASRC
	SOURCES --> TYPES
	EFFECTS --> TYPES
	SYNC --> TYPES
	AMB --> ASRC
	MUSIC --> ASRC
	SPEAK --> ASRC
	ASRC --> PCM
	ASRC --> TYPES

	TYPES:::leaf

	classDef leaf fill:#e8f5e9,stroke:#2e7d32,stroke-width:2px;
```

The most important part of this graph is that `internal/types` stays at the bottom as a shared model package.

At the user-flow level, `spsq.New(ctx)` associates generated text with a `core.AppContext`; `spsq.Builder.Load()` validates it and returns the resulting loaded context to the caller.

## CLI and Command Dispatch Flow

The CLI pipeline begins in `cmd/synapseq`.

1. `main()` calls `cli.ParseFlags()`.
2. `run()` asks `dispatchSpecialCommand()` to handle special commands first.
3. If no special command matches, `handleSequenceCommand()` handles the standard local sequence flow.
4. `output.go` decides whether the loaded sequence becomes JSON, raw PCM, WAV, live playback, or MP3.

This flow intentionally keeps command precedence explicit while centralizing the definition of special commands inside `internal/cli`.

## Sequence Loading, Parsing, and Building

Sequence construction is a multi-step flow.

```mermaid
flowchart TD
	LoadFile[core.AppContext.LoadFile] --> LoadText[internal/sequence.LoadTextSequence]
	LoadText --> Resource[internal/resource.GetFile]
	LoadText --> ParseContent[parseSequenceContent]
	ParseContent --> File[SequenceFile line iteration]
	File --> Parser[internal/parser.TextParser]
	Parser --> Builder[sequence builder]
	Builder --> ResolveOptions[resolveParsedOptions and extends]
	Builder --> ResolvePresets[preset and track resolution]
	ResolveOptions --> Sequence[types.Sequence]
	ResolvePresets --> Sequence
	Sequence --> Loaded[core.LoadedContext]
```

Important responsibilities:

- `internal/parser` interprets the language.
- `internal/sequence` coordinates line iteration, builders, extends resolution, preset resolution, and final assembly.
- `core` only exposes the final result as `LoadedContext`.

This split is important because it keeps parser logic isolated from construction and validation logic.

The `.spsq` and `.spsc` language rules are documented in [the SPSQ documentation](https://synapseq.org/docs/spsq). Keep this architecture document focused on package structure and runtime flow; use the SPSQ documentation when changing parser behavior, sequence-building rules, or the text format itself.

## Audio Rendering Flow

Audio output is driven from `LoadedContext` methods in `core` and implemented by `internal/audio`.

```mermaid
flowchart TD
	WAV[LoadedContext.WAV] --> Generate[LoadedContext.generate]
	Stream[LoadedContext.Stream] --> Generate
	Generate --> RendererOptions[buildAudioRendererOptions]
	Generate --> Renderer[internal/audio.NewAudioRenderer]
	Renderer --> RenderPlan[renderPlan compile]
	RenderPlan --> RenderLoop[renderRuntime.run]
	RenderLoop --> Cue[resolved Cue]
	Cue --> SignalState[channelSignalState]
	Cue --> Sync[audio/sync runtime apply]
	RenderLoop --> Mix[mix and mixChannelSample]
	SignalState --> Mix
	Mix --> Sources[audio/sources]
	Mix --> Effects[audio/effects]
	Mix --> Ambiance[audio/ambiance]
	Mix --> Music[audio/music]
	Mix --> Speak[audio/speak]
	Ambiance --> AudioSource[audio/audiosource]
	Music --> AudioSource
	Speak --> AudioSource
	Mix --> Wavetable[audio/wavetable]
	Mix --> Output[audio/output and audio/pcm]
```

At a high level:

1. `core` validates that a loaded sequence is renderable.
2. `core` builds renderer options from sequence options and `AppContext` verbosity settings.
3. `internal/audio` constructs an `AudioRenderer` with waveform tables, ambiance/music runtimes, pre-synthesized speak runtime, sync engine, and effect processor.
4. The renderer compiles a temporal plan and resolves per-period cues before entering the hot render loop.
5. The render loop applies each cue into mutable channel runtime state and then synthesizes PCM samples through the mix loop.
6. The mixer and effects path consume compiled signal state instead of recomputing semantics directly from `Period` on every chunk.
7. Ambiance and music tracks read prepared external-audio buffers through their policy wrappers, which share the neutral `audio/audiosource` implementation underneath.
8. The output path writes either WAV or raw PCM.

### Current Engine Refactor Direction

The audio engine is in the middle of a controlled rearchitecture. The current direction should be preserved:

1. parser and `.spsq` syntax changes remain deliberate and synchronized with tests, documentation, and bundled skills;
2. semantic sequence loading still ends in `types.Sequence` and `types.Period`;
3. `renderPlan` is the first compilation boundary after semantic sequence data;
4. `audio/sync` is being narrowed so it applies resolved cues instead of deciding temporal interpolation;
5. the mixer hot path is being shifted from `types.Channel`-driven semantics to explicit compiled signal artifacts;
6. new source evaluators should be introduced incrementally per signal family, starting with concrete tone sources rather than a big-bang rewrite.

Today, that migration lives in the `internal/audio/sources` subpackage:

- pure tone rendering uses a dedicated `pureToneSource`;
- binaural rendering uses a dedicated `binauralBeatSource`;
- monaural rendering uses a dedicated `monauralBeatSource`;
- Harmonic Box X rendering uses a dedicated `HarmonicBox` source over four oscillator phases;
- isochronic rendering uses a dedicated `isochronicBeatSource`;
- noise rendering uses a dedicated `noiseSource`;
- ambiance and music rendering use the prepared external-audio source path;
- the remaining legacy aspect is not missing source evaluators, but the runtime model itself: these evaluators are still driven by mutable `Channel` state, `Offset`, and `Increment` inside the current renderer loop.

Within `internal/audio/effects`, the supporting effect processor code is also now split by concern rather than concentrated in one file:

- `morph.go` owns waveform morph resolution from channel state;
- `waveform.go` owns waveform lookup and interpolation helpers;
- `doppler.go`, `modulation.go`, `pan.go`, `shift.go`, and `prism.go` own their respective effect families (`prism` reuses the shift all-pass state);
- `shift.go` owns per-channel, per-ear IIR all-pass Hilbert state, parameter smoothing, and quadrature oscillator phase outside the domain model;
- `apply.go`, `runtime.go`, and `smoothing.go` hold effect dispatch, phase advancement, and smoothing state.

Contributors working in `internal/audio` should prefer continuing this direction over reintroducing semantic or temporal decision-making into `sync`, `mix`, or `effects` hot paths.

The renderer is intentionally concrete. It is not an interface-heavy pipeline; contributors should prefer focused collaborators over generalization.

## Remote Flow

Remote is an optional sequence source, not a separate execution engine.

```mermaid
flowchart TD
	RemoteCommand[cmd/synapseq remote command] --> RemoteAPI[internal/remote]
	RemoteAPI --> Index[index cache and lookup]
	RemoteAPI --> Download[download sequence]
	Download --> CachedSPSQ[cached .spsq file]
	CachedSPSQ --> CoreLoadFile[core.AppContext.LoadFile]
	CoreLoad --> MainPipeline[standard dump or audio pipeline]
```

That means Remote integration should stay shallow:

- find the sequence;
- update or query cache;
- download the `.spsq` file;
- hand the downloaded `.spsq` file back to the normal load pipeline.

Remote should not fork the rendering architecture.

## External Tool Integration

The `external` package is a small adapter layer for ffplay and ffmpeg.

- `FFplay.Play(ctx, loaded)` pipes raw PCM from a loaded sequence into ffplay and stops the process when `ctx` is canceled.
- `FFmpeg.Convert(ctx, loaded, path)` pipes raw PCM into ffmpeg, infers the format from the output extension, and publishes the destination only after successful encoding.

This package should remain thin. It wraps process invocation and streaming, not core rendering policy.

## Native Playback

`LoadedContext.Play(ctx)` in `core` plays a sequence in real time through Oto (`github.com/ebitengine/oto/v3`). It pipes `Stream()` into an Oto player, so rendering advances only as the audio device consumes samples. It is compiled only with the `playable` build tag (`core/play.go`); other builds use a stub that returns an error (`core/play_unsupported.go`).

`LoadedContext.StartPlayback(ctx)` returns a `*Playback` with `Pause`, `Resume`, `Paused`, and `Wait`; `Play` is `StartPlayback` followed by `Wait`. Pausing pauses the Oto player, so the pipe blocks rendering and the progress bar and verbose output freeze. `AudioRenderer.SetPaused` marks the progress bar `paused`. `Playback.SetVolume(percent)` sets the Oto player volume from 0 to `MaxPlaybackVolume` (100) on top of the sequence `@volume`, which it never changes; every playback starts at 100, the change is heard immediately, and `AudioRenderer.SetPlaybackVolume` shows it in the progress bar. `AppContext.WithPlaybackControls(keys)` adds the key hints to its bottom border; the CLI sets it for every `-play`, with the Ctrl+C stop hint for ffplay and native playback, and the space and +/- volume hints only for native playback with a terminal on stdin. The CLI changes the volume in steps of 10 with `+` or `=` and `-`. `m` mutes: the CLI (`playbackKeyHandler` in `cmd/synapseq/play.go`) saves the volume and sets it to 0, then restores it on the next `m`; `+`/`-` while muted step from the saved volume and unmute. Mute has no `core` API. The footer reads `Ctrl+C Stop · Space Pause · −/+ Volume · M Mute`, with `Space Play` while paused; the volume percentage is shown in the info row above it. With room for it (at least 40 columns and 9 rows), the box shows a status row (`RENDERING`, `PLAYING`, `PAUSED`, then `DONE`, `STOPPED`, or `FAILED`) with the current preset transition, a preset timeline (one colored segment per run of the same preset, with labels, boundary ticks, times, and a cursor), and an info row with elapsed/total time, percentage, and volume; smaller terminals fall back to the compact three-row box or a single line. When stdin is a terminal, the CLI reads the space key in cbreak mode (`cmd/synapseq/playback_keys.go`, `terminal_*.go`): no line buffering or echo, while Ctrl+C still raises an interrupt that cancels playback.

The Makefile sets `PLAYABLE=true` by default. `make build PLAYABLE=false` produces a binary whose `-play` uses ffplay through `external`. The CLI checks `info.NativePlayback` to choose the playback path, the `-doctor` playback check, and help text. Oto needs no cgo on macOS, Windows, or Linux; on Linux it needs PulseAudio/PipeWire or `libasound.so.2` at runtime.

## Public API Surface

The public Go API should continue to revolve around the following mental model:

1. Create an `AppContext`.
2. Optionally configure it with `WithProgress()` for render progress or `WithVerbose()` for detailed period and track status. The last call selects the mode; the Go API is silent by default.
3. Load an `.spsq` file with `LoadFile()` or `LoadContent()` for string sequence content. If the sequence is constructed programmatically, use `spsq.New(ctx)` and `Builder.Load()` to get a `LoadedContext`.
4. Use the resulting `LoadedContext` to:
   - inspect comments, sample rate, volume, ambiance, extends, and raw content;
   - render WAV;
   - stream raw PCM;
   - generate JSON dumps.

Contributors should be cautious about expanding the public API. Internal refinements are much cheaper than public API changes.

## Contribution Guidance

When contributing changes, use these heuristics:

1. Preserve the purity of `internal/types`.
2. Keep `core` small and stable.
3. Prefer concrete helpers over abstract interfaces unless there is a real second implementation.
4. Keep `cmd/synapseq` as orchestration, not business logic.
5. If a change affects sequence loading, inspect both `internal/parser` and `internal/sequence` before deciding where the logic belongs.
6. If a change affects output, check whether it belongs to dumping, audio, external tools, or only the CLI shell.
7. If a change touches Remote behavior, keep Remote as an input source and cache layer rather than a second execution pipeline.

## Suggested Reading Order

For new contributors, the fastest way to build context is:

1. `cmd/synapseq/main.go`
2. `cmd/synapseq/dispatch.go`
3. `core/context.go`, `core/sequence.go`, `core/generate.go`
4. `internal/sequence/load_text.go` and `internal/sequence/parse_content.go`
5. `internal/parser/*`
6. `internal/audio/renderer.go` and `internal/audio/render_cycle.go`
7. `internal/remote/*` if working on remote sequence workflows

That path mirrors how the application itself flows at runtime.
