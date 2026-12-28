# native-speech Agent Guidelines

This file provides guidance for AI agents and contributors working on native-speech.

## Project Overview

native-speech is a small Go library that turns text into PCM audio in memory using the operating system's own text-to-speech engine. It was built for SynapSeq's `speak` track and is usable by any Go program.

- **Module**: `github.com/synapseq-foundation/native-speech`
- **Package**: `nativespeech`
- **Go Version**: 1.27.0
- **License**: Apache License 2.0

| Platform | Backend | Binding |
|----------|---------|---------|
| macOS | AVFoundation `AVSpeechSynthesizer` | `purego` + `purego/objc` |
| Windows | SAPI 5 (`ISpVoice`) | COM vtables via `syscall.SyscallN` + `golang.org/x/sys/windows` |
| Linux | espeak-ng (`libespeak-ng.so.1`) | `purego.Dlopen` at run time + `purego.NewCallback` |
| others | none | returns `ErrUnsupported` |

## Key Commands

```bash
make test     # unit tests everywhere; integration tests on macOS, Windows and Linux with espeak-ng
make test-linux   # run the tests in a Linux container with espeak-ng (needs Docker)
make race     # race detector (macOS / Windows)
make vet      # go vet on the native platform
make cross    # vet every target with CGO_ENABLED=0 (darwin/windows/linux, amd64/arm64)
make all      # vet + test + cross
make demo     # build bin/speechdemo
make demo-voices   # list installed voices
make demo-run VOICE=Samantha SPEED=0.9 PITCH=0.8 VOLUME=0.7 LEAD=500ms TEXT="Breathe deeply."   # write bin/speechdemo.wav
make clean    # remove bin/
```

## File Map

| File | Responsibility |
|------|----------------|
| `doc.go` | Package documentation published on pkg.go.dev |
| `example_test.go` | Compiled examples shown on pkg.go.dev (no `// Output:`, they need a real engine) |
| `speech.go` | Public API, request validation, silence padding, voice matching |
| `speech_test.go` | Validation, padding, voice matching, stringers (every OS) |
| `errors.go` | Exported sentinel errors and `VoiceNotFoundError` |
| `rate.go` | Pure control mappings (`avRate`, `sapiRate`, `sapiPitch`, `sapiVolume`, `espeakRate`, `espeakPitch`, `espeakVolume`) |
| `speech_darwin.go` | AVFoundation loading, voices, PCM buffer collection |
| `mainloop_darwin.go` | Main-thread run loop (`Main`), synthesizer delegate, macOS `synthesize` |
| `speech_windows.go` | SAPI 5 COM binding, voices, in-memory synthesis |
| `speech_linux.go` | espeak-ng binding, voices, locale default, serialized synthesis |
| `speech_other.go` | Unsupported-platform stubs |
| `cmd/speechdemo` | Manual testing CLI; not part of the API |

## Public API

```go
func Main(fn func())
func Supported() bool
func Voices() ([]Voice, error)
func Synthesize(ctx context.Context, req Request) (*PCM, error)
```

Types: `Voice{ID, Name, Language, Gender, Quality}`, `Gender` and `Quality` (with `String`), `Request{Text, Voice, Speed, Pitch, Volume, LeadingSilence, TrailingSilence}`, `PCM{SampleRate, Channels, Samples []int16}` with `Duration()`, the `Min/MaxSpeed` and `Min/MaxPitch` constants, and the errors `ErrUnsupported`, `ErrInvalidRequest`, `ErrVoiceNotFound` (`*VoiceNotFoundError`), `ErrMainNotRunning` and `ErrNoAudio`.

## Invariants

These rules must be preserved when making changes:

1. **No cgo and no external processes.** Every target cross-compiles with `CGO_ENABLED=0`. Never shell out to `say`, PowerShell, or any other tool.
2. **Minimal, stable public API.** Adding or changing exported identifiers needs a concrete consumer need and follows semver. No options structs, no plugin hooks, no configuration for fixed values.
3. **One backend per OS, chosen by build tag.** Do not introduce a backend interface; each platform implements the unexported `supported`, `voices`, `synthesize`, and `runMain`.
4. **Errors always propagate.** Never return empty or silent audio as success. `Synthesize` rejects empty results with `ErrNoAudio`.
5. **Missing engines return `ErrUnsupported`** from `Voices` and `Synthesize`: platforms without a backend, and Linux without libespeak-ng. `Main` just calls `fn` outside macOS.
6. **Everything happens in memory.** No temporary files.
7. **`Synthesize` is safe for concurrent use** and honors context cancellation.
8. **Voice controls mean the same on every OS.** Zero values are defaults; `Speed` and `Pitch` are multipliers, `Volume` is `(0, 1]`. Each backend maps them in `rate.go`, which stays pure and unit-tested on every OS. A control is added only when every backend can implement it; portable post-processing (like silence padding) is done in `speech.go`, not per backend.
9. **Text is spoken literally.** On Windows a pitch change wraps XML-escaped text in a single `<pitch>` element; otherwise text goes with `SPF_IS_NOT_XML`. Never pass user markup through.

## Backend Notes

### macOS

- `AVSpeechSynthesizer` delivers buffers and delegate callbacks on the **main dispatch queue**. Off the main thread, it produces nothing, even from Swift.
- `Main` therefore claims the process main thread (the package `init` locks the main goroutine to it), runs the program in a goroutine, executes synthesizer jobs on the main thread, and pumps `CFRunLoopRunInMode` only while jobs are active.
- Outside `Main`, `Synthesize` returns `ErrMainNotRunning`. Tests use `TestMain` → `Main(func() { code = m.Run() })`.
- The end of an utterance comes from the delegate (`didFinishSpeechUtterance` / `didCancelSpeechUtterance`), not from a zero-length buffer.
- `loop.active` is only touched on the main thread.
- Pitch and volume map to `AVSpeechUtterance.pitchMultiplier` and `.volume`. Measured F0: raising pitch follows the multiplier (2.0 → ~1.97×), lowering is compressed by the engine (0.5 → ~0.88×). `gender` and `quality` come from `AVSpeechSynthesisVoice`.
- The `AVSpeechUtterance.rate` scale is non-linear. `avRatePoints` holds measured points; the slowest available speed is about 0.56×, so lower requests clamp. Re-measure the table if Apple changes the scale.

### Windows

- Each call runs on a locked OS thread with `CoInitializeEx(COINIT_MULTITHREADED)`.
- Audio goes `ISpVoice` → `SpStream` (16-bit mono, 22.05 kHz) → `CreateStreamOnHGlobal`, then is copied out of the `HGLOBAL`.
- Volume uses `ISpVoice::SetVolume` (1..100). Pitch uses `<pitch absmiddle>` around XML-escaped text (see invariant 9). Gender comes from the token's `Attributes\Gender`.
- Only SAPI desktop voices (`HKLM\SOFTWARE\Microsoft\Speech\Voices`) are listed.
- Vtable slot constants live at the top of `speech_windows.go`; verify them against `sapi.h` when adding calls.
- Integration tests must be run on a real Windows machine or VM before releasing.

### Linux

- libespeak-ng is opened with `purego.Dlopen` on first use (`libespeak-ng.so.1`, then `libespeak-ng.so`), so the binary has no link-time dependency on it.
- `espeak_Initialize` uses `AUDIO_OUTPUT_SYNCHRONOUS` with `espeakINITIALIZE_DONT_EXIT`; audio arrives through one `purego.NewCallback` registered once (callback slots are limited).
- espeak-ng keeps global state: `engineMu` serializes every call, and voice, rate, pitch, and volume are set on each synthesis.
- Cancellation sets a flag that makes the callback return 1, aborting `espeak_Synth`.
- Text goes with `espeakCHARS_UTF8` only, without `espeakSSML` or `espeakPHONEMES`, so it is spoken literally.
- An empty voice follows the locale (`LC_ALL`, `LC_MESSAGES`, `LANG`), falling back to `en`.

## Testing

- Unit tests (`rate_test.go`, request validation, voice matching) run on every OS.
- `speech_integration_test.go` (`//go:build darwin || windows || linux`) skips when no engine is installed and checks real voices, synthesis, speed, unknown voices, cancellation, and concurrency.

## Git Workflow

- **Default branch**: `main`
- **Feature branches**: `feature/*`; **Bugfix**: `bugfix/*`; **Hotfix**: `hotfix/*`; **Release**: `release/*`; **Maintenance**: `chore/*` (all from `main`)
- Releases are semver tags (`vX.Y.Z`).

## Commit Convention

Use Conventional Commits:

```
feat: add voice gender to Voice
fix: release SAPI tokens on enumeration failure
docs: document macOS main-thread requirement
```

## Code Conventions

- Follow Go best practices and idioms.
- Prefer clarity over cleverness; one way to do each task.
- Every exported identifier has a doc comment. Package-level documentation lives only in `doc.go`; update it and `example_test.go` whenever the public API or platform behavior changes.
- Every source file starts with the copyright line and `SPDX-License-Identifier: Apache-2.0`.
- Test files: `*_test.go`; use table-driven tests when appropriate.
- `make all` must pass before submitting a PR.
