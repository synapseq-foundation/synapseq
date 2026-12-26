# HRIR Data

The `space` track element renders spatial movement with head-related impulse
responses (HRIRs) embedded in the binary from
`internal/audio/space/hrir/kemar_elev0.f32`. The file is generated once,
offline, by `internal/audio/space/hrir/generate.go`.

## Source

The data comes from the MIT Media Lab KEMAR HRTF measurements, diffuse-field
equalized set. Attribution and terms are listed in
[THIRD_PARTY_LICENSES.md](THIRD_PARTY_LICENSES.md).

- Archive: <https://sound.media.mit.edu/resources/KEMAR/diffuse.tar.Z>
- SHA-256: `70a4daef0ff9b8dadadfa20e9d236b1cf21abef3a5b8498cf6392ff7e9e398c3`
- Input: directory `diffuse/elev0`, files `H0eNNNa.dat` (128 taps, 16-bit big
  endian, interleaved left and right ears, 44.1 kHz).

## Regenerating

Run from the repository root:

```bash
curl -LO https://sound.media.mit.edu/resources/KEMAR/diffuse.tar.Z
shasum -a 256 diffuse.tar.Z
uncompress -c diffuse.tar.Z | tar -x
go run ./internal/audio/space/hrir/generate.go -src diffuse/elev0
```

The generator is deterministic: with the archive above it reproduces the
committed `kemar_elev0.f32` byte for byte. Use `-out` to write elsewhere.

## Processing

For every azimuth and ear, the generator:

1. reads azimuths 0..180 and mirrors them, swapping ears, for 185..355;
2. scales the whole set so the mean ear power from 400 Hz to 8 kHz is 0 dB;
3. extends the low band, which 128 taps cannot represent: 0 dB below 150 Hz,
   the measured magnitude above 400 Hz, and a raised-cosine blend on a
   log-frequency axis in between;
4. adds a front/back emphasis scaled by `cos(azimuth)`: up to +3 dB presence
   (one-octave bell at 3.5 kHz) in front and up to a -6 dB high shelf (2 to
   5 kHz) behind, leaving lateral positions unchanged;
5. rebuilds that magnitude as minimum phase and delays it by the ear's
   original onset, preserving the interaural time difference;
6. keeps 256 taps with a 48-tap half-Hann fade-out.

## Layout

- float32, little endian, 147,456 bytes;
- `[72 azimuths][2 ears (left, right)][256 taps]`;
- azimuth `i` is `i * 5` degrees, clockwise from the front (90° = right);
- 44.1 kHz; each response is a minimum-phase core delayed by the ear's onset,
  with exact zeros before it.

## Rendering

At render time the renderer splits each response into its core and its onset
delay. The delay becomes a fractional delay at the output sample rate. At
rates other than 44.1 kHz the core is rebuilt as minimum phase from its
magnitude response, because resampling an abruptly starting core directly
distorts it.
