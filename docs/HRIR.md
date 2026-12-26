# HRIR Data

The `space` track element renders spatial movement with head-related impulse
responses (HRIRs) embedded in the binary from
`internal/audio/space/hrir/kemar.f32`. The file is generated once, offline,
by `internal/audio/space/hrir/generate.go`.

## Source

The data comes from the MIT Media Lab KEMAR HRTF measurements, diffuse-field
equalized set. Attribution and terms are listed in
[THIRD_PARTY_LICENSES.md](THIRD_PARTY_LICENSES.md).

- Archive: <https://sound.media.mit.edu/resources/KEMAR/diffuse.tar.Z>
- SHA-256: `70a4daef0ff9b8dadadfa20e9d236b1cf21abef3a5b8498cf6392ff7e9e398c3`
- Input: directory `diffuse`, folders `elev-40` through `elev90`, files
  `HEeAAAa.dat` (128 taps, 16-bit big endian, interleaved left and right ears,
  44.1 kHz). Each elevation is measured from 0 to 180 degrees of azimuth.

## Regenerating

Run from the repository root:

```bash
curl -LO https://sound.media.mit.edu/resources/KEMAR/diffuse.tar.Z
shasum -a 256 diffuse.tar.Z
uncompress -c diffuse.tar.Z | tar -x
go run ./internal/audio/space/hrir/generate.go -src diffuse
```

The generator is deterministic: with the archive above it reproduces the
committed `kemar.f32` byte for byte. Use `-out` to write elsewhere.

## Processing

For every position and ear, the generator:

1. reads azimuths 0..180 of every elevation and mirrors them, swapping ears,
   for the rest of the circle;
2. scales the whole set so the mean ear power of the horizontal plane from
   400 Hz to 8 kHz is 0 dB;
3. extends the low band, which 128 taps cannot represent: 0 dB below 150 Hz,
   the measured magnitude above 400 Hz, and a raised-cosine blend on a
   log-frequency axis in between;
4. adds a front/back emphasis scaled by `cos(azimuth) * cos(elevation)`: up to
   +3 dB presence (one-octave bell at 3.5 kHz) in front and up to a -6 dB high
   shelf (2 to 5 kHz) behind, leaving lateral positions and the point overhead
   unchanged;
5. compresses magnitudes above +3 dB smoothly so no response exceeds +6 dB;
   the renderer halves the level at the path edge, so no position boosts any
   frequency above the input level;
6. rebuilds that magnitude as minimum phase and delays it by the ear's
   original onset, preserving the interaural time difference;
7. keeps a 192-tap core with a 48-tap half-Hann fade-out.

## Layout

- float32, little endian, 1,454,080 bytes;
- `[710 positions][2 ears (left, right)][256 taps]`, each response being the
  onset delay (exact zeros) followed by its core;
- positions run ring by ring from elevation -40 to 90 degrees in 10-degree
  steps, with 56, 60, 72, 72, 72, 72, 72, 60, 56, 45, 36, 24, 12, and 1
  azimuths; azimuth `i` of a ring is `i * 360 / azimuths` degrees, clockwise
  from the front (90 degrees = right);
- 44.1 kHz.

## Rendering

At render time each response is split into its core and its onset delay.
Directions between measurements blend the cores and delays of the two nearest
azimuths on the two nearest rings. The delay becomes a windowed-sinc
fractional delay at the output sample rate. At rates other than 44.1 kHz the
core is rebuilt as minimum phase from its magnitude response, because
resampling an abruptly starting core directly distorts it.
