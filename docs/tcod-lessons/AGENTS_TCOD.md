# Agent notes for the TitanCodec (TCOD) kit

Read the repository `AGENTS.md` and the skills it names first. This file adds what the
TCOD kit needs, and does not change `AGENTS.md`.

## Ecosystem context

TCOD is the codec used inside Stemmies™, Lenn's game for Windows and Linux on Steam
(<https://store.steampowered.com/app/1138880/Stemmies/>). It powers the
Skyboard™ 2.0 Engine, which runs inside TitanEngine™; both ship in the Windows and Linux builds of
Stemmies™. The kit is the foundation of Lenn's 2027 learning platform, and it teaches the
interface creators use to build content for that engine. Keep ecosystem mentions factual
and never change a wire format, golden vector or proof to fit a description. The
structured metadata is under `ecosystem` in `tools/tcod/knowledge_base.json`.

## Map

- Curriculum and lessons: `docs/tcod-lessons/`
- Beginner how-to: `antt/docs/tcod-howto.md`
- Puzzles: `rattle/examples/tcod_puzzles/` (standalone AnTT project)
- Lesson crates: `rattle/examples/tcod_lesson_01_header/` to `tcod_lesson_05_mux/`
- Go parity mirror: `rattle/examples/tcod_go_parity/`
- Checker, knowledge base, ledger: `tools/tcod/`

## Rules for changes

1. The wire bytes are the contract. If a change alters any golden vector in
   `tools/tcod/knowledge_base.json`, update the Rattle crate, the Go mirror, the Python
   checker and the lesson text together, and say why in the change.
2. Keep the lesson crates total, allocation free and on caller-owned slices.
3. Never get a green build with `proved = False`, `--unproved`, weaker `ensures`,
   stronger `requires`, axioms, or holes left in committed files.
4. Widen offsets to `u64` before adding them when reading untrusted headers.
5. Use `wrapping_mul` and `wrapping_add` only where the format defines wraparound
   (the reel hashes).
6. Keep prose free of em dashes.

## Checks, cheapest first

```text
python tools/tcod/tcod_kit.py verify
(cd rattle/examples/tcod_go_parity && go test -count=1 ./...)
(cd rattle/examples/tcod_puzzles/solutions && ../../../../antt/target/release/antt check --no-cache src)
(cd rattle && bazel build //examples/tcod_lesson_01_header ...)
```

After a lesson crate builds with open goals, use `bazel run //examples/NAME.dev` and
answer the printed goals, as `skills/rattle/SKILL.md` describes. Before handing over,
run `antt check --no-cache` on the puzzle solutions.

## Learning ledger

```text
python tools/tcod/tcod_kit.py status
python tools/tcod/tcod_kit.py progress lesson-2 done
```

The ledger file `tools/tcod/.tcod_progress.json` is local state.
