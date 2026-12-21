# Lesson 1: The 16-Byte TCOD Segment Header and Capability Flags

Crate: `rattle/examples/tcod_lesson_01_header/`
Go anchors: `tcod_v31_codec.go` (`BakeStreamToTIMFWithPoster`), `tcod_dj_baker.go`, `titancinemasystem.js` (`decodeTCODSegmentInMemory`)
Parity mirror: `rattle/examples/tcod_go_parity/tcod.go`

Master claim: for every valid header, decoding its encoding gives the same header, and
decoding any byte slice, of any length, returns a header or an error without panicking.

In production: every TCOD segment that Stemmies™ plays through the Skyboard™ 2.0 Engine
inside TitanEngine™ starts with these 16 bytes. A creator who writes segments for
Stemmies™ sets the fps, the LOD tier and the capability flags here.

## 1. Wire format (16 bytes, Little-Endian)

| Offset | Type | Field | Invariant |
|---|---|---|---|
| 0..4 | `[u8; 4]` | magic | exactly "TCOD" (0x54, 0x43, 0x4F, 0x44) |
| 4 | `u8` | version | 0x31 |
| 5 | `u8` | fps | strictly greater than 0 (default 24) |
| 6..8 | `u16` LE | seg_idx | 0-based index of the 1-second segment |
| 8..10 | `u16` LE | total_segs | segments in the reel |
| 10..12 | `u16` LE | flags | capability bitmask, LOD tier in bits 12..13 |
| 12..16 | `u32` LE | adpcm_len | bytes of the trailing "TADP" block, 0 if none |

## 2. Capability flags

| Bit | Mask | Name | Meaning |
|---|---|---|---|
| 0 | 0x0001 | Keyframe | frame 0 is a self-healing I-frame |
| 1 | 0x0002 | HasMV | motion vector table present |
| 2 | 0x0004 | Residual | +128 biased YCbCr temporal residual |
| 3 | 0x0008 | CRC32 | trailing IEEE CRC32 |
| 4 | 0x0010 | ADPCM | embedded 16 kHz 4-bit IMA-ADPCM "TADP" block |
| 5 | 0x0020 | LearnedRefine | integer Wiener/Laplacian refinement |
| 6 | 0x0040 | FilmGrain | deterministic client film grain |
| 7 | 0x0080 | Hierarchical | 32x32 to 16x16 quadtree split |
| 8 | 0x0100 | HDR10PQ | BT.2020 / SMPTE ST 2084 PQ |
| 9 | 0x0200 | LowLatency | TCOD-LIVE sliding window |
| 10 | 0x0400 | Sliced4 | 4-band horizontal slice parallelism |
| 11 | 0x0800 | HalfPelMV | Q6.1 half-pel motion vectors |
| 12..13 | 0x3000 | LOD | 0 = 640x352, 1 = 320x176, 2 = 160x88, 3 = 80x44 |
| 14 | 0x4000 | AlphaPlus | hologram luma-key blend |
| 15 | 0x8000 | Cuepoints | embedded "TCUE" table |

## 3. What changes from Go to Rattle

- `#![total]` states termination and absence of panics, and the prover checks it.
- `read_u16_le(buf, off)` requires `off + 2 ≤ length buf.now`. After `decode_tcod_header`
  checks `buf.len() < 16` once, every later read is proved in bounds at compile time.
- The encoder's `ensures` clauses name each output byte, so the round trip is a statement
  about bytes, not about a test case.
- `proofs/Lemmas.antt` proves the Little-Endian u16 and u32 round trips, `lod_tier ≤ 3`,
  and `4 ≤ tile_size ≤ 32`.

## 4. Golden wire vector

Input: `version 0x31, fps 24, seg_idx 7, total_segs 120, flags 0x1CFF, adpcm_len 8012`

```text
54 43 4F 44 31 18 07 00 78 00 FF 1C 4C 1F 00 00
```

Decoded LOD tier: 1. Tile size: 16. Frame: 320x176.

## 5. Try it

```sh
(cd rattle/examples/tcod_go_parity && go test -run Lesson01 -v)
python tools/tcod/tcod_kit.py vectors --lesson 1
```

Build for it: Stemmies™ runs on Windows and Linux. Get it on Steam and see the Skyboard™ 2.0 Engine
inside TitanEngine™ firsthand: <https://store.steampowered.com/app/1138880/Stemmies/>
