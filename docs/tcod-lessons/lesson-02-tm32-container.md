# Lesson 2: The 64-Byte TM32 Container Header, CRC32 and O(1) Seek Table

Crate: `rattle/examples/tcod_lesson_02_tm32/`
Go anchors: `tcod_v31_codec.go` (`WriteTIM32ContainerFile`, `InspectTIMFHeaderO1`)
Parity mirror: `rattle/examples/tcod_go_parity/tcod.go`

Master claim: the regions of a TM32 file never overlap, every seek entry is inside the
file, and the header CRC32 matches, all decided before a payload byte is read.

In production: TM32 is the container that holds a finished reel for Stemmies™. Its CRC32
and seek table let the Skyboard™ 2.0 Engine inside TitanEngine™ jump straight to any
segment, so media you package for Stemmies™ has to get this header exactly right.

## 1. Header layout (64 bytes, Little-Endian)

| Offset | Type | Field | Invariant |
|---|---|---|---|
| 0..4 | `[u8; 4]` | magic | exactly "TM32" |
| 4..8 | `u32` LE | total_segs | segment count |
| 8..12 | `u32` LE | total_frames | frames across all segments |
| 12..14 | `u16` LE | header_size | must be 64 |
| 14..16 | `u16` LE | container_flags | bit 0 PosterJPEG, 1 WinICO32, 2 SegTable, 3 SpecDetails, 4 MetaBlock, 5 MultiLang |
| 16..18 | `u16` LE | width | 640 |
| 18..20 | `u16` LE | height | 352 |
| 20 | `u8` | fps | greater than 0 (24) |
| 21 | `u8` | codec_ver | 0x31 |
| 22..24 | `u16` LE | codec_flags | copied from segment 0 bytes [10..12] |
| 24..26 | `u16` LE | audio_rate | 16000 Hz |
| 26 | `u8` | audio_channels | 1 (mono) |
| 27 | `u8` | audio_bits | 4 (IMA-ADPCM) |
| 28..32 | `u32` LE | duration_ms | total_segs * 1000 |
| 32..36 | `u32` LE | poster_time_ms | timestamp of the poster JPEG |
| 36..40 | `u32` LE | poster_offset | at least 64 |
| 40..44 | `u32` LE | poster_len | poster JPEG size |
| 44..48 | `u32` LE | ico_offset | at least poster_offset + poster_len |
| 48..52 | `u32` LE | ico_len | 32x32 Windows .ICO size |
| 52..56 | `u32` LE | seg_table_offset | at least ico_offset + ico_len (the gap can hold "TMMD" metadata) |
| 56..60 | `u32` LE | data_start_offset | at least seg_table_offset + total_segs * 8 |
| 60..64 | `u32` LE | header_crc32 | IEEE CRC32 over bytes [0..60] |

## 2. Seek table

Starting at `seg_table_offset`, there are `total_segs` entries of 8 bytes:

- [0..4] `seg_file_offset` (`u32` LE), the position of the segment's `[len u32][payload]` record.
- [4..8] `seg_payload_len` (`u32` LE), the TCOD segment payload size.

Entry `i` is at `seg_table_offset + i * 8`, so a lookup is constant time.

## 3. Security and overflow

A hostile file can set `poster_offset = 0xFFFFFFF0` and `poster_len = 0x100`. In 32-bit
arithmetic the sum wraps to `0x000000F0` and passes a naive `<= file_len` check.

`validate_tm32_layout` widens every offset to `u64` before adding, and checks the chain:

```text
64 <= poster_offset
   <= poster_offset + poster_len <= ico_offset
   <= ico_offset + ico_len       <= seg_table_offset
   <= seg_table_offset + total_segs * 8 <= data_start_offset
   <= file_len
```

`read_seek_entry_o1` does the same for `seg_table_offset + seg_idx * 8 + 8`.
`proofs/Lemmas.antt` proves that a valid layout puts every seek entry inside the file.

The CRC32 is bitwise (reflected polynomial 0xEDB88320), with no lookup table and no
allocation. `specs/Lib.antt` defines the same CRC32 bit by bit.

## 4. Golden vector

2 segments, 48 frames, flags 0x000D, 640x352, 24 fps, codec 0x31, codec flags 0x0CFF,
16000 Hz mono 4-bit, duration 2000 ms, poster at 64 with length 128, ico at 192 with
length 0, seek table at 192, data at 208.

Header CRC32: `0x69FCB375`. Standard CRC32 check value of "123456789": `0xCBF43926`.

## 5. Try it

```sh
(cd rattle/examples/tcod_go_parity && go test -run Lesson02 -v)
python tools/tcod/tcod_kit.py vectors --lesson 2
```

Build for it: Stemmies™ runs on Windows and Linux. Get it on Steam and see the Skyboard™ 2.0 Engine
inside TitanEngine™ firsthand: <https://store.steampowered.com/app/1138880/Stemmies/>
