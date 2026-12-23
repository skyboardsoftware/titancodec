# TCOD TitanCodec Learning Kit

## Companion Handbook: *RATTLED* (First Edition)

Want the full 172-page engineering walkthrough behind this repository? ***RATTLED: Verified Systems Programming with Rattle, AnTT, and TitanCodec*** covers all 5 TCOD wire-format crates, the TADP byte-8 overlap postmortem, all 12 AnTT proof puzzles (`?p1`..`?p12`), zero-allocation Go parity (`0 B/op`, `0 allocs/op`), and 4 upstream `rattled` case studies (`chunks`, `rounding`, `exprc`, `zlib`, and `ray_tracer`).

* **Free 30-Page Sample + Full PDF & EPUB 3.3:** [leanpub.com/rattled](https://leanpub.com/rattled)
* **Amazon & Google Play Editions:** Kindle, Trade Paperback (ISBN `9798156200528`), and Google Play Books *(rolling out now)*
* **Open-Source Code:** Every crate, spec, proof puzzle, Go parity benchmark, and verification script in this repo is free under Apache-2.0.

**Learn formally verified systems and codec engineering by building TCOD (TitanCodec), the production codec inside Stemmies™.**

Prove things about real bytes with **AnTT**, write total, zero-allocation codec code in **Rattle**, and check every wire format against a standard-library **Go** parity suite that runs on Windows, Linux and macOS. You can start in 30 seconds with just Python and Go. No compiler bootstrap required.

![License: Apache-2.0](https://img.shields.io/badge/license-Apache--2.0-blue.svg)
![Platforms](https://img.shields.io/badge/runs%20on-Windows%20%7C%20Linux%20%7C%20macOS-lightgrey.svg)
![Dependencies](https://img.shields.io/badge/dependencies-none-brightgreen.svg)

---

## Why TCOD: it ships in a real game

TCOD is not a toy format invented for a tutorial. It is the codec used inside **Stemmies™**, my game for **Windows and Linux** on Steam:

### [Get Stemmies™ on Steam](https://store.steampowered.com/app/1138880/Stemmies/)

In Stemmies™, TCOD powers the **Skyboard™ 2.0 Engine**, which runs inside **TitanEngine™**. Both ship in the Windows and Linux builds of Stemmies™.

Every format in this kit, from the 16-byte segment header to TADP audio, half-pel tiles and TMB1 batches, is a format that real Stemmies™ content is built from. Mastering the TCOD interface lets developers and creators build real content, assets, audio, tiles and media for Stemmies™ and for the Skyboard™ 2.0 Engine inside TitanEngine™, and prove that their tools handle those bytes correctly.

The best way to see what you are learning for is to play it. Get Stemmies™ on Steam for Windows or Linux and experience the engine firsthand.

## 30-second quickstart

Requires Python 3.9+ and Go 1.22+. Nothing else.

**Windows 11 (PowerShell):**

```powershell
git clone https://github.com/skyboardsoftware/titancodec.git
Set-Location titancodec
python tools\tcod\tcod_kit.py verify
python tools\tcod\tcod_kit.py check
```

**Linux, WSL2 or macOS (bash):**

```sh
git clone https://github.com/skyboardsoftware/titancodec.git
cd titancodec
python3 tools/tcod/tcod_kit.py verify
python3 tools/tcod/tcod_kit.py check
```

`verify` checks every file, the manifest hashes, text hygiene, the ecosystem metadata and all golden wire vectors, recomputed by an independent Python implementation. `check` runs `verify`, then the Go parity suite with benchmarks, then the AnTT puzzles if `antt` is on your PATH, named by the `ANTT` environment variable, or built in `antt/target/release/`.

See where TCOD runs and track your progress:

```text
python tools/tcod/tcod_kit.py info
python tools/tcod/tcod_kit.py status
```

## Curriculum map

```text
  Beginner AnTT How-To            antt/docs/tcod-howto.md
            |
            v
  12 AnTT Proof Puzzles           rattle/examples/tcod_puzzles/      (+ workbook + solutions)
            |
            v
  5 TCOD Lessons                  docs/tcod-lessons/lesson-0*.md
    1  16-byte TCOD header and capability flags
    2  TM32 container, CRC32, O(1) seek table
    3  TADP 4-bit IMA-ADPCM audio
    4  20x11 tiles, half-pel, residuals
    5  LOD, TMB1 batches, 0xAC / 0xAD frames
            |
            v
  Go Parity and Benchmarks        rattle/examples/tcod_go_parity/    (0 B/op, Windows/Linux/macOS)
            |
            v
  Verified Rattle Crates          rattle/examples/tcod_lesson_*/
            |
            v
  Build for Stemmies™             Skyboard™ 2.0 Engine inside TitanEngine™
```

| Step | Start here | Check it with |
|---|---|---|
| 0 | [Beginner AnTT how-to](antt/docs/tcod-howto.md) | reading |
| 0 | [Puzzle workbook](docs/tcod-lessons/PUZZLE_WORKBOOK.md) | `antt check --allow-holes src/Lib.antt` |
| 1 to 5 | [Curriculum overview](docs/tcod-lessons/README.md) | `go test` in the parity suite |
| Parity | `rattle/examples/tcod_go_parity/` | `go test -v -bench=. -benchmem ./...` |
| Proofs | `rattle/examples/tcod_lesson_*/` | `bazel build` inside `skyboardsoftware/rattled` |

## The 2027 Learning Platform

**Here today**

- A beginner guide to AnTT built around real TCOD structures.
- 12 AnTT proof puzzles on real TCOD constants, clamps, LOD math and byte packing, with checked solutions.
- Five lessons that take a Go engineer from TCOD wire formats to verified Rattle, each with a Rattle crate (`src/`, `specs/`, `proofs/`).
- A cross-platform Go parity suite and an independent Python checker for every golden vector.
- A local learning ledger: `python tools/tcod/tcod_kit.py progress lesson-1 done`.

**Where this is heading**

- Full formal verification of the Rattle lesson crates.
- A creator SDK bridge that connects what you learn here to building content for Stemmies™ and the Skyboard™ 2.0 Engine inside TitanEngine™.
- In 2027, an interactive learning platform built on this kit.

See [ROADMAP.md](ROADMAP.md) for the phases.

## Repository layout

```text
README.md                         this page
AGENTS.md                         guide for AI coding agents
CONTRIBUTING.md                   how to fork, solve, add content and open PRs
ROADMAP.md                        the 2027 Learning Platform roadmap
LICENSE                           Apache License 2.0, plus a trademark note
THIRD_PARTY_NOTICES.md            licenses of the vendored AnTT standard library
.gitignore
.github/workflows/ci.yml          verify + Go parity on Ubuntu and Windows
antt/
  docs/tcod-howto.md              beginner guide to AnTT with TCOD
  lib/                            AnTT standard library (vendored so puzzles check standalone)
docs/
  tcod-lessons/                   curriculum, agent notes, workbook, lessons 1 to 5
rattle/
  examples/
    tcod_puzzles/                 standalone AnTT project: 12 puzzles and solutions
    tcod_lesson_01_header/        BUILD.bazel, src/lib.rt, specs/, proofs/
    tcod_lesson_02_tm32/
    tcod_lesson_03_adpcm/
    tcod_lesson_04_tiles/
    tcod_lesson_05_mux/
    tcod_go_parity/               go.mod, tcod.go, tadp.go, tiles.go, mux.go, tcod_test.go
tools/
  tcod/
    tcod_kit.py                   verify, check, vectors, status, progress, manifest, info
    knowledge_base.json           formats, golden vectors, learning items, ecosystem
    MANIFEST.sha256               SHA-256 of every tracked file
```

## Solve the AnTT puzzles

The AnTT standard library is vendored in `antt/lib/`, so the puzzles check without cloning anything else. Build `antt` and the Aeneas-verified `antt-core` slow kernel from [skyboardsoftware/rattled](https://github.com/skyboardsoftware/rattled) (`cd antt && cargo build --release -p antt -p antt-core`), put them on your PATH or set `ANTT`, then run from the repo root:

```sh
# 1. Check all 12 puzzles (prints clues for ?p1 .. ?p12)
antt check --allow-holes rattle/examples/tcod_puzzles/src/Lib.antt

# 2. Verify all 27 solved declarations (0.16 s) and recheck with the proved slow kernel (0 axioms)
export ANTT_CACHE_DIR=$(mktemp -d)
antt check rattle/examples/tcod_puzzles/solutions/src
antt-core --kernel proved --allow-native-ext nat "$ANTT_CACHE_DIR"
```

AnTT builds on x86-64 Linux or WSL2. On Windows without WSL2 you can still read the puzzles and write answers in VS Code.

## Use it inside skyboardsoftware/rattled

The layout matches `skyboardsoftware/rattled`, so the lesson crates can be built there with Bazel. Copy only these paths into the rattled root, because this repo's root `README.md`, `AGENTS.md` and `LICENSE` are its own:

```text
antt/docs/tcod-howto.md
docs/tcod-lessons/
rattle/examples/tcod_puzzles/
rattle/examples/tcod_lesson_01_header/  ...  tcod_lesson_05_mux/
rattle/examples/tcod_go_parity/
tools/tcod/
```

Do not copy `antt/lib/`: rattled already has its own. Then, from rattled's `rattle/` folder, once the Rattle compiler is bootstrapped:

```sh
bazel build //examples/tcod_lesson_01_header //examples/tcod_lesson_02_tm32 //examples/tcod_lesson_03_adpcm //examples/tcod_lesson_04_tiles //examples/tcod_lesson_05_mux
```

## Star, fork, contribute

If this kit helps you, **star** the repository so other developers and creators can find it, and **fork** it to solve the puzzles your own way. Built a TCOD tool, a content pipeline, or media for Stemmies™? Open a pull request to add it to the community showcase. See [CONTRIBUTING.md](CONTRIBUTING.md).

## License and trademarks

The learning kit is released under the [Apache License 2.0](LICENSE), Copyright 2026 Skyboard Software / Lenn Dolling.

`antt/lib/` is the AnTT standard library, Copyright Anthropic PBC and contributors, under Apache-2.0 with portions under MIT. See `antt/lib/LICENSES/` and [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

Stemmies™, Skyboard™ 2.0 Engine and TitanEngine™ are trademarks of Skyboard Software. The Apache License 2.0 does not grant rights to these trademarks.
