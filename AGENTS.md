# AGENTS.md

Guide for AI coding agents working in this repository: the TCOD TitanCodec Learning Kit, a standalone repo by Skyboard Software / Lenn.

## What this repo is

A learning kit for formally verified systems and codec engineering, built on TCOD (TitanCodec). TCOD is the codec used inside Stemmies™, Lenn's game for Windows and Linux on Steam (https://store.steampowered.com/app/1138880/Stemmies/). It powers the Skyboard™ 2.0 Engine, which runs inside TitanEngine™. The kit is the foundation of Lenn's 2027 learning platform.

Read [docs/tcod-lessons/AGENTS_TCOD.md](docs/tcod-lessons/AGENTS_TCOD.md) for the TCOD-specific rules, wire formats and ecosystem context.

## Map

| Path | What it holds |
|---|---|
| `README.md` | landing page, quickstart, curriculum map |
| `antt/docs/tcod-howto.md` | beginner AnTT how-to |
| `antt/lib/` | vendored AnTT standard library, third-party, do not edit |
| `docs/tcod-lessons/` | curriculum, workbook, lessons 1 to 5, `AGENTS_TCOD.md` |
| `rattle/examples/tcod_puzzles/` | 12 AnTT puzzles and their solutions |
| `rattle/examples/tcod_lesson_*/` | five Rattle lesson crates |
| `rattle/examples/tcod_go_parity/` | Go parity suite and benchmarks |
| `tools/tcod/` | checker, knowledge base, manifest, learning ledger |

## Rules

1. The wire bytes are the contract. If a golden vector in `tools/tcod/knowledge_base.json` changes, update the Go mirror, the Python checker, the Rattle crate and the lesson text together, and say why.
2. Never report a green result you did not run. Say which checks ran and which were skipped.
3. Never get a green build with `proved = False`, `--unproved`, weaker `ensures`, stronger `requires`, axioms, or holes left in committed files. The puzzle file is the one exception: its holes `?p1` to `?p12` are the exercises.
4. Keep lesson crates total, allocation free and on caller-owned slices. Keep `src/`, `specs/` and `proofs/` separate.
5. Make surgical edits. Do not rewrite files you were not asked to change.
6. Keep text UTF-8 with LF line endings, and keep prose free of em dashes.
7. Do not edit `antt/lib/`. It is vendored upstream code.
8. After any content change, regenerate the manifest and run verify:
   `python tools/tcod/tcod_kit.py manifest > tools/tcod/MANIFEST.sha256`
   then `python tools/tcod/tcod_kit.py verify`. On Linux use `python3`.
9. Keep ecosystem statements factual: Stemmies™, the Skyboard™ 2.0 Engine and TitanEngine™, the Steam link, and Windows and Linux availability.

## Checks, cheapest first

```text
python tools/tcod/tcod_kit.py verify
python tools/tcod/tcod_kit.py check
cd rattle/examples/tcod_go_parity && go test -count=1 -bench=. -benchmem ./...
cd rattle/examples/tcod_puzzles && antt check --allow-holes src/Lib.antt
cd rattle/examples/tcod_puzzles/solutions && antt check --no-cache src
```

The Rattle lesson crates build with Bazel only inside `skyboardsoftware/rattled`, after its compiler is bootstrapped. See the README section "Use it inside skyboardsoftware/rattled".

## Dual use

This repo works on its own. Its `rattle/examples/tcod_*`, `docs/tcod-lessons/`, `antt/docs/tcod-howto.md` and `tools/tcod/` can also be copied into the root of `skyboardsoftware/rattled`. Do not copy this repo's root `README.md`, `AGENTS.md`, `LICENSE` or `antt/lib/` over rattled's files.
