# Lesson 4: The 20x11 Tile Grid, TileRecord, Q6.1 Half-Pel and +128 Residuals

Crate: `rattle/examples/tcod_lesson_04_tiles/`
Go and JS anchors: `tcod_v31_codec.go` (`sampleYCbCrHalfPelBilinear`, `extractTileForAtlas`, `applyTileToReference`), `titancinemasystem.js` (`applyTCODv31Frame`)
Parity mirror: `rattle/examples/tcod_go_parity/tiles.go`

Master claim: every pixel of every tile `idx < 220` lies inside 640x352, half-pel averages
of bytes are bytes, and residual decoding is exact when the change is within -128..127.

In production: the 20x11 tile grid is how the Skyboard™ 2.0 Engine inside TitanEngine™
paints each Stemmies™ frame. Tile art, motion and residual content made for Stemmies™
lives in these TileRecords, which is why their ranges are proved rather than assumed.

## 1. Grid constants

| Constant | Value | Why |
|---|---|---|
| TCOD_FRAME_W | 640 | 20 * 32, a multiple of the 16x16 4:2:0 JPEG MCU |
| TCOD_FRAME_H | 352 | 11 * 32 |
| TCOD_TILE_SIZE | 32 | 2x2 JPEG MCUs at LOD 0, `32 >> lod` at LOD 1..3 |
| TCOD_TOTAL_TILES | 220 | fits in a `u8` (0..219) |
| slice bands | 4 | rows [0..3), [3..6), [6..9), [9..11), disjoint write ranges |

## 2. TileRecord (4 bytes)

Each frame stores a `rec_count` byte followed by that many 4-byte records.

| Byte | Type | Field | Range |
|---|---|---|---|
| 0 | `u8` | tile_idx | 0..219, row = idx / 20, column = idx % 20 |
| 1 | `i8` | mv_x_half | signed Q6.1 half-pel units, -32..31 (-16.0..15.5 px) |
| 2 | `i8` | mv_y_half | signed Q6.1 half-pel units, -32..31 |
| 3 | `u8` | mode | low 2 bits: 0 Skip, 1 Residual, 2 Absolute, 3 Split4x16; bits 4..7: quadrant mask (TL, TR, BL, BR) |

`decode_tile_record` returns `None` for a short slice or `tile_idx >= 220`.

## 3. Kernels

Half-pel averages, integer only:

```text
interp2(a, b)             = (a + b + 1) >> 1
interp4(y00, y10, y01, y11) = (y00 + y10 + y01 + y11 + 2) >> 2
```

Both are at most 255 when every input is a byte (`proofs/Lemmas.antt`).

+128 biased residual:

```text
encode: patch = clamp_u8(curr - ref + 128)     (curr == ref gives 128, flat mid-gray)
decode: recon = clamp_u8(ref + patch - 128)
```

When `-128 ≤ curr - ref ≤ 127`, decoding the encoded residual gives `curr` exactly.
Outside that range the patch saturates, and decoding gives `ref + 127` or `ref - 128`.
The Go parity test checks all 65536 pairs of `(curr, ref)`.

## 4. Try it

```sh
(cd rattle/examples/tcod_go_parity && go test -run Lesson04 -v)
python tools/tcod/tcod_kit.py vectors --lesson 4
```

Build for it: Stemmies™ runs on Windows and Linux. Get it on Steam and see the Skyboard™ 2.0 Engine
inside TitanEngine™ firsthand: <https://store.steampowered.com/app/1138880/Stemmies/>
