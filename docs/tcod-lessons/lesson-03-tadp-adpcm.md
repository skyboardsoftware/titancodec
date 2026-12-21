# Lesson 3: Verified 4-Bit IMA-ADPCM Audio (TADP) and the Byte-8 Overlap

Crate: `rattle/examples/tcod_lesson_03_adpcm/`
Go and JS anchors: `tcod_v31_codec.go` (`EncodePCM16ToIMAADPCMWithState`, `imaIndexTable`, `imaStepTable`), `titancinemasystem.js` (`decodeIMAADPCMToAudioBuffer`)
Parity mirror: `rattle/examples/tcod_go_parity/tadp.go`

Master claim: `0 ≤ step_index ≤ 88` holds after every sample, so `IMA_STEP_TABLE[89]` is
never indexed out of bounds, and the encoder and decoder carry the same state across
1-second segment boundaries.

In production: TADP carries the audio that plays with Stemmies™ media through the
Skyboard™ 2.0 Engine inside TitanEngine™. Creators who prepare audio for Stemmies™ rely
on the carry state to keep sound continuous from one 1-second segment to the next.

## 1. The byte-8 overlap in the older layout

The older Go writer stored the sample count as a 32-bit value at bytes [6..10]:

```go
binary.LittleEndian.PutUint32(out[6:10], uint32(numSamples)&0x00FFFFFF)
// ...
out[8] = 1 // StemCount (1..4 stems), overwrites byte 8, bits 16..23 of numSamples
out[9] = uint8(0x80 | (stepIndex & 0x7F))
```

For a 1-second 16 kHz mono segment, `numSamples = 16000 = 0x003E80`. The `PutUint32`
writes `[0x80, 0x3E, 0x00, 0x00]` to bytes 6..9. Then `out[8] = 1` changes bytes 6..8 to
`[0x80, 0x3E, 0x01]`. A reader that computes `getUint32(6) & 0x00FFFFFF` gets
`0x013E80 = 81536` instead of 16000. A decoder that stops at the end of the input still
plays, but it believes the block holds 65536 more samples than it does.

## 2. Clean TADP v1.1 layout

| Offset | Type | Field | Invariant |
|---|---|---|---|
| 0..4 | `[u8; 4]` | magic | "TADP" |
| 4..6 | `u16` LE | sample_rate | 16000 |
| 6..8 | `u16` LE | num_samples | 0..65535, its own two bytes |
| 8 | `u8` | stem_count | 1..4 |
| 9 | `u8` | flags and step | 0x80 \| (step_index & 0x7F), step_index 0..88 |
| 10..12 | `i16` LE | predictor | -32768..32767 |
| 12.. | bytes | nibbles | (num_samples + 1) / 2 bytes, even sample in the low nibble, odd sample in the high nibble |

Golden header for 16000 samples, 1 stem, predictor 1000, step index 10:

```text
54 41 44 50 80 3E 80 3E 01 8A E8 03
```

One second at 16 kHz is 12 + 8000 = 8012 bytes, which is the `adpcm_len` of the Lesson 1
golden header.

## 3. The IMA-ADPCM step

A nibble `n` (0..15) has a sign bit (`n & 8`) and a 3-bit magnitude (`n & 7`).

```text
step   = IMA_STEP_TABLE[step_index]          (safe because step_index <= 88)
vpdiff = (step >> 3)
       + (step      if n & 4)
       + (step >> 1 if n & 2)
       + (step >> 2 if n & 1)
predictor  = clamp(predictor - vpdiff if n & 8 else predictor + vpdiff, -32768, 32767)
step_index = clamp(step_index + IMA_INDEX_TABLE[n], 0, 88)
```

The encoder reconstructs the sample exactly as the decoder does, so both sides update the
state identically. `encode_adpcm_nibble` and `decode_adpcm_nibble` both promise
`result.step_index ≤ 88`.

## 4. Golden vector

- Initial state: predictor 1000, step index 10.
- Input samples: `[1000, 1250, 900, 1400]`.
- Packed bytes: `70 7F`.
- Decoded samples: `[1002, 1033, 965, 1115]`.
- Carry state for the next segment: predictor 1115, step index 33.

## 5. Try it

```sh
(cd rattle/examples/tcod_go_parity && go test -run Lesson03 -v)
python tools/tcod/tcod_kit.py vectors --lesson 3
```

Build for it: Stemmies™ runs on Windows and Linux. Get it on Steam and see the Skyboard™ 2.0 Engine
inside TitanEngine™ firsthand: <https://store.steampowered.com/app/1138880/Stemmies/>
