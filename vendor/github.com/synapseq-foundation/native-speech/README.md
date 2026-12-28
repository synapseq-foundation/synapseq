# native-speech

[![Go Reference](https://pkg.go.dev/badge/github.com/synapseq-foundation/native-speech.svg)](https://pkg.go.dev/github.com/synapseq-foundation/native-speech)
[![Version](https://img.shields.io/github/v/tag/synapseq-foundation/native-speech?sort=semver)](https://github.com/synapseq-foundation/native-speech/tags)
![macOS](https://img.shields.io/badge/macOS-supported-000000?logo=apple&logoColor=white)
![Windows](https://img.shields.io/badge/Windows-supported-0078D4?logo=windows&logoColor=white)
![Linux](https://img.shields.io/badge/Linux-espeak--ng-FCC624?logo=linux&logoColor=black)

Text-to-speech to in-memory PCM for Go, using the operating system's own voices. No cgo, no external processes, no temporary files.

## Install

```bash
go get github.com/synapseq-foundation/native-speech
```

## Usage

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	nativespeech "github.com/synapseq-foundation/native-speech"
)

func main() {
	// Required on macOS: the speech engine runs on the main thread.
	nativespeech.Main(run)
}

func run() {
	voices, err := nativespeech.Voices()
	if err != nil {
		log.Fatal(err)
	}
	for _, v := range voices {
		fmt.Println(v.Name, v.Language, v.Gender, v.Quality)
	}

	pcm, err := nativespeech.Synthesize(context.Background(), nativespeech.Request{
		Text:            "You are entering a deep state of relaxation.",
		Voice:           "Samantha",             // ID or name; empty = system default
		Speed:           0.9,                    // 0.5 .. 2.0 (default 1.0)
		Pitch:           0.9,                    // 0.5 .. 2.0 (default 1.0)
		Volume:          0.8,                    // (0, 1]     (default 1.0)
		LeadingSilence:  500 * time.Millisecond, // added before the speech
		TrailingSilence: time.Second,            // added after the speech
		PostProcessing: nativespeech.PostProcessing{
			Warmth:              25,                    // 0 .. 100
			Softness:            30,                    // 0 .. 100
			DeEsser:             20,                    // 0 .. 100
			PitchShiftSemitones: 0.5,                   // preserves duration
			Compression:         20,                    // 0 .. 100
			Fade:                500 * time.Millisecond, // fades speech in and out
			Normalize:           true,                  // peak near -1 dBFS; may change Volume
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%v of audio at %d Hz, %d channel(s)\n", pcm.Duration(), pcm.SampleRate, pcm.Channels)
}
```

`PCM.Samples` holds signed 16-bit interleaved samples.
The zero value of `PostProcessing` leaves the synthesized audio unchanged.
Enabling post-processing adds CPU and memory use and increases synthesis time;
pitch shifting has the highest cost.

## Notes

- **macOS main thread:** `AVSpeechSynthesizer` only delivers audio on the main thread, so wrap your program in `nativespeech.Main`. Outside it, `Synthesize` returns `ErrMainNotRunning`. On other platforms `Main` just calls your function. In tests, use `TestMain`:

  ```go
  func TestMain(m *testing.M) {
  	code := 0
  	nativespeech.Main(func() { code = m.Run() })
  	os.Exit(code)
  }
  ```

- **Voice controls:** all `Request` fields except `Text` are optional; zero values keep the voice unchanged. Invalid values return an error matching `ErrInvalidRequest`.

  | Field | Range | Default |
  |-------|-------|---------|
  | `Speed` | 0.5 .. 2.0 (multiplier) | 1.0 |
  | `Pitch` | 0.5 .. 2.0 (multiplier) | 1.0 |
  | `Volume` | (0, 1] | 1.0 |
  | `LeadingSilence` / `TrailingSilence` | ≥ 0 | 0 |

- **Platform differences:** macOS cannot speak slower than about 0.56× and lowers pitch only slightly (0.5 ≈ −2 semitones); raising pitch follows the multiplier. Windows maps speed and pitch to SAPI's −10..10 scales; Linux maps them to espeak-ng's words per minute and 0..100 pitch. Silence is exact everywhere.
- **Voices** report `Language`, `Gender` and `Quality` (default / enhanced / premium on macOS). Windows lists SAPI desktop voices (e.g. "Microsoft Zira Desktop").
- **Linux** uses espeak-ng, loaded at run time from `libespeak-ng.so.1`; install it with `apt install espeak-ng` (or your distribution's package). Without it, `Supported()` is false and calls return `ErrUnsupported`. Voices are named by language (e.g. "Portuguese (Brazil)", ID `roa/pt-BR`); an empty voice follows the locale (`LC_ALL`, `LC_MESSAGES`, `LANG`). espeak-ng sounds synthetic and runs one synthesis at a time.
- **Text is spoken literally;** SSML or other markup is not interpreted.

## License

Apache License 2.0. See [LICENSE](LICENSE).
