# From Go to Verified Rattle: the TitanCodec (TCOD) Learning Curriculum

Author: Skyboard Software / Lenn Dolling

Goal: take a Go engineer from TitanCodec (TCOD v3.1/v3.2, TM32, TADP, TMB1) to a
verified Rattle implementation with AnTT specs and proofs, one wire format at a time.

## Why TCOD matters in production

TCOD is the codec used inside **Stemmies™**, Lenn's game for Windows and Linux on Steam
(<https://store.steampowered.com/app/1138880/Stemmies/>). It powers the **Skyboard™ 2.0
Engine**, which runs inside **TitanEngine™**, and both are part of the Windows and Linux
builds of Stemmies™. The bytes in these lessons are the bytes that Stemmies™ content is
made of, so a bug in a header, a seek table or an audio block is a bug a player could hit.

### The creator pathway

| You learn | You can then build for Stemmies™ and Skyboard™ 2.0 Engine |
|---|---|
| Lesson 1: TCOD segment header and flags | segments that declare the right fps, LOD tier and capabilities |
| Lesson 2: TM32 container, CRC32, seek table | reels and media files that load and seek reliably |
| Lesson 3: TADP 4-bit IMA-ADPCM audio | audio assets that decode cleanly across segment boundaries |
| Lesson 4: 20x11 tiles, half-pel, residuals | tile art and motion content that stays inside valid pixel ranges |
| Lesson 5: LOD, TMB1 batches, 0xAC and 0xAD frames | multi-LOD media delivered to many screens |

This curriculum is the foundation of Lenn's **2027 learning platform**: verified systems
skills, taught on a codec that ships in a real game. To test, create and experience the
engine firsthand, get Stemmies™ on Steam for Windows or Linux:
[store.steampowered.com/app/1138880/Stemmies](https://store.steampowered.com/app/1138880/Stemmies/).

## Where everything lives

| Part | Path | Checked with |
|---|---|---|
| Beginner how-to | `antt/docs/tcod-howto.md` | reading |
| 12 proof puzzles | `rattle/examples/tcod_puzzles/` | `antt check` (x86-64 Linux or WSL2) |
| Lessons 1 to 5 | `docs/tcod-lessons/lesson-0*.md` | reading |
| Lesson crates | `rattle/examples/tcod_lesson_01_header/` ... `tcod_lesson_05_mux/` | `bazel build` from `rattle/` |
| Cross-OS parity mirror | `rattle/examples/tcod_go_parity/` | `go test` (Windows, Linux, macOS) |
| Kit checker and knowledge base | `tools/tcod/` | `python tools/tcod/tcod_kit.py verify` |
| Agent notes | `docs/tcod-lessons/AGENTS_TCOD.md` | reading |

All paths are relative to the repository root. The Rattle crates sit under
`rattle/examples/` because `rattle/` is the Bazel module root, so their labels are
`//examples/tcod_lesson_01_header` and so on.

## Cross-OS strategy (Windows 11, Linux, Steam Deck, macOS)

Rattle's verified backend emits x86-64 Linux binaries. TitanCodec still ships everywhere,
because the wire format has one canonical specification and two implementations:

| Layer | Implementation | Runs on | What is checked |
|---|---|---|---|
| Pure codec core | Rattle `.rt` (`#![total]`, no I/O, no allocation) with `specs/` and `proofs/` in AnTT | x86-64 Linux, WSL2, SteamOS | termination, no panics, no out-of-bounds access, no overflow, exact Little-Endian round trips, table bounds, non-overlapping layouts |
| Parity mirror | Go, standard library only | Windows 11, Linux, macOS | golden byte vectors, exhaustive small domains, hostile inputs, 0 B/op |
| Kit checker | Python 3, standard library only | Windows 11, Linux, macOS | the same golden vectors, a third independent implementation |
| OS host shell | Go server, C++ CEF, WebGL/Canvas2D (`tcod_v31_codec.go`, `titancinemasystem.js`) | all | atomic `.tmp` rename, HTTP and WebSocket framing |

The three codec implementations must agree byte for byte. If one disagrees, the golden
vectors in `tools/tcod/knowledge_base.json` say which one moved.

## Go to Rattle Rosetta stone

| Task in TitanCodec | In Go (`tcod_v31_codec.go`) | In Rattle (`rattle/examples/tcod_lesson_*/src/lib.rt`) |
|---|---|---|
| Read a Little-Endian u16 | `binary.LittleEndian.Uint16(buf[6:8])` panics if short | `read_u16_le(buf, 6)` with `requires { off + 2 ≤ length buf.now }` |
| Clamp a pixel to 0..255 | `clampU8(int(rY) + resY)` | `clamp_u8` with `ensures { result ≤ 255 }` |
| Index `imaStepTable[89]` | run-time bounds check on each sample | `requires { state.now.step_index ≤ 88 }` |
| Wrap FNV-1a or the rolling hash | implicit `uint32` and `uint8` wrap | explicit `wrapping_mul` and `wrapping_add` |
| Check correctness | `go test -benchmem` on sample vectors | AnTT proves `ensures` for all inputs |
| Avoid GC pauses at 60 Hz | writer-private scratch structs | caller-owned `&[u8]` and `&mut [u8]` |

## The track

| Step | Document | Code | What you build and prove |
|---|---|---|---|
| 0 | [Beginner how-to](../../antt/docs/tcod-howto.md), [puzzle workbook](PUZZLE_WORKBOOK.md) | `rattle/examples/tcod_puzzles/` | 12 AnTT puzzles on real TCOD constants, clamps, LOD math and byte packing |
| 1 | [Lesson 1](lesson-01-tcod-header.md) | `rattle/examples/tcod_lesson_01_header/` | 16-byte "TCOD" header, 16 capability flags, LOD 0..3 geometry, round trip |
| 2 | [Lesson 2](lesson-02-tm32-container.md) | `rattle/examples/tcod_lesson_02_tm32/` | 64-byte "TM32" header, IEEE CRC32 over [0..60], O(1) seek table, overflow-free bounds |
| 3 | [Lesson 3](lesson-03-tadp-adpcm.md) | `rattle/examples/tcod_lesson_03_adpcm/` | "TADP" 4-bit IMA-ADPCM with carry state, step index 0..88, the byte-8 overlap |
| 4 | [Lesson 4](lesson-04-tiles-halfpel.md) | `rattle/examples/tcod_lesson_04_tiles/` | 20x11 grid, 4-byte TileRecord, Q6.1 half-pel averages, +128 residuals |
| 5 | [Lesson 5](lesson-05-lod-tmb1-net.md) | `rattle/examples/tcod_lesson_05_mux/` | LOD motion scaling, reel hashes, "TMB1" batches, 0xAC and 0xAD frames |
| Parity | this page | `rattle/examples/tcod_go_parity/` | every golden vector of lessons 1 to 5, at 0 B/op |

## Learning loop

The kit keeps a local learning ledger, so a learner or an agent can see what is done.

```text
python tools/tcod/tcod_kit.py status
python tools/tcod/tcod_kit.py check              (Go parity + knowledge base + puzzles if antt is built)
python tools/tcod/tcod_kit.py progress lesson-3 done --note "carry state understood"
python tools/tcod/tcod_kit.py progress puzzle-07 done
```

The ledger is written to `tools/tcod/.tcod_progress.json`, which is local state and
should not be committed.

## Commands

Windows 11 (PowerShell), from the repository root:

```powershell
python tools\tcod\tcod_kit.py check
Set-Location rattle\examples\tcod_go_parity
go test -v -bench=. -benchmem
```

Linux, WSL2 or SteamOS, from the repository root:

```sh
python3 tools/tcod/tcod_kit.py check
(cd rattle/examples/tcod_go_parity && go test -v -bench=. -benchmem)
(cd rattle/examples/tcod_puzzles && ../../../antt/target/release/antt check --allow-holes src/Lib.antt)
(cd rattle && bazel build //examples/tcod_lesson_01_header //examples/tcod_lesson_02_tm32 //examples/tcod_lesson_03_adpcm //examples/tcod_lesson_04_tiles //examples/tcod_lesson_05_mux)
```
