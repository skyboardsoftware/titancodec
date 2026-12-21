# Lesson 5: Multi-LOD Phaser, TMB1 Batch Muxer and 0xAC / 0xAD Wire Frames

Crate: `rattle/examples/tcod_lesson_05_mux/`
Go and JS anchors: `tcod_v31_codec.go` (`ComputeTCODReelHash`, `ComputeTCODReelID16`, `transcodeSegmentToLOD`, `BuildMultiplexedBatchSegments`), `websocket.go` (`OpCinemaStream = 0xAC`, `OpCinemaLODPhaser = 0xAD`)
Parity mirror: `rattle/examples/tcod_go_parity/mux.go`

Master claim: reel hashes are deterministic and never take their reserved values, motion
vectors scale exactly by `mv >> lod`, and every batch or packet write stays inside its buffer.

In production: LOD tiers, TMB1 batches and the 0xAC and 0xAD frames are how Stemmies™
media reaches screens at the right detail level through the Skyboard™ 2.0 Engine inside
TitanEngine™. Creators delivering multi-LOD content for Stemmies™ work with these frames.

## 1. Reel identity hashes

Both are computed from the normalized stem, for example `reel_01_intro`.

- `compute_reel_hash8`: `h = (h * 31 + byte) mod 256`, and 0 becomes 1.
  Golden: `reel_hash8("reel_01_intro") = 51 = 0x33`.
- `compute_reel_id16`: FNV-1a 32-bit (offset 2166136261, prime 16777619), folded as
  `(h ^ (h >> 16)) & 0xFFFF`, and 0 or 0xFFFF becomes 1. Result in 1..65534.
  Golden: `reel_id16("reel_01_intro") = 10319 = 0x284F`.

These wrap on purpose, so the Rattle code uses `wrapping_mul` and `wrapping_add`.

## 2. TMB1 batch format

Used by `/api/cinema/imf?mode=batch` to feed up to 48 screens in one response.

| Offset | Type | Field |
|---|---|---|
| 0..4 | `[u8; 4]` | "TMB1" |
| 4..6 | `u16` LE | count (0..48) |

Each entry:

| Offset | Type | Field |
|---|---|---|
| +0..2 | `u16` LE | reel_id (1..65534) |
| +2 | `u8` | reel_hash (1..255) |
| +3 | `u8` | lod_tier (0..3) |
| +4..6 | `u16` LE | seg_idx |
| +6..10 | `u32` LE | payload_len |
| +10.. | bytes | TCOD segment payload |

`append_tmb1_entry` requires `off + 10 + payload.len() ≤ length out.old` and returns
`off + 10 + payload.len()`.

## 3. WebSocket opcodes

0xAC stream frame, server to client, 20-byte header plus payload:

```text
[0] 0xAC  [1] 0x42 | (lod << 2)  [2] fps  [3] reel_hash
[4..8] seg_idx u32 LE  [8..12] total_segs u32 LE  [12..20] server_ms u64 LE  [20..] payload
```

Golden for lod 1, fps 24, reel_hash 0x33, seg_idx 7, total_segs 120, server_ms 0x0102030405060708:

```text
AC 46 18 33 07 00 00 00 78 00 00 00 08 07 06 05 04 03 02 01
```

0xAD LOD phaser request, client to server, 8 bytes:

```text
[0] 0xAD  [1] lod_tier  [2..4] seg_idx u16 LE  [4] reel_hash  [5] flags  [6..8] reel_id u16 LE
```

Golden for lod 2, seg_idx 0x1234, reel_hash 0x33, flags 0x05, reel_id 0x284F:

```text
AD 02 34 12 33 05 4F 28
```

## 4. Putting the five lessons together

1. On x86-64 Linux or WSL2, build the five crates with Rattle and AnTT (see the curriculum README).
2. On Windows 11, Linux or macOS, run `go test -v -bench=. -benchmem` in `rattle/examples/tcod_go_parity/`.
3. Run `python tools/tcod/tcod_kit.py verify` to compare against the knowledge base.

Build for it: Stemmies™ runs on Windows and Linux. Get it on Steam and see the Skyboard™ 2.0 Engine
inside TitanEngine™ firsthand: <https://store.steampowered.com/app/1138880/Stemmies/>
