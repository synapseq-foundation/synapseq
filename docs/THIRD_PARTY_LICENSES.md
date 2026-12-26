# Third-Party Licenses

All original code in SynapSeq is licensed under the GNU GPL v3 or later. The
following components are included and redistributed under their respective
terms:

- **[fatih/color](https://github.com/fatih/color)** - MIT; colorized terminal output.
- **[beep](https://github.com/gopxl/beep)** - MIT; audio encoding and decoding.
- **[oto](https://github.com/ebitengine/oto)** - Apache 2.0; native real-time audio playback.
- **[purego](https://github.com/ebitengine/purego)** - Apache 2.0; native library calls without cgo, used by oto.
- **[pulse](https://github.com/jfreymuth/pulse)** - MIT; PulseAudio client, used by oto on Linux and BSD.
- **[golang.org/x/sys](https://pkg.go.dev/golang.org/x/sys)** - BSD 3-Clause; platform-specific system integration.
- **[go-colorable](https://github.com/mattn/go-colorable)** - MIT; cross-platform ANSI color support.
- **[go-isatty](https://github.com/mattn/go-isatty)** - MIT; terminal capability detection.
- **[pkg/errors](https://github.com/pkg/errors)** - BSD 2-Clause; error wrapping and stack trace utilities.

Bundled data:

- **[MIT KEMAR HRTF measurements](https://sound.media.mit.edu/resources/KEMAR.html)** - Copyright 1994 MIT Media Laboratory, "provided free with no restrictions on use, provided the authors are cited"; head-related impulse responses (elevations -40 to 90 degrees) used by `space`, processed as described in `docs/HRIR.md`. Gardner, W. G., and Martin, K. D., "HRTF measurements of a KEMAR dummy head microphone", MIT Media Lab Perceptual Computing Technical Report #280, 1994.

All third-party copyright notices and licenses are preserved in this
repository in compliance with their original terms.
