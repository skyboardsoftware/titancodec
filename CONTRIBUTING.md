# Contributing

Thanks for helping build the TCOD TitanCodec Learning Kit, the foundation of Lenn's 2027 learning platform.

## Fork and set up

1. Fork this repository on GitHub and clone your fork.
2. Install Python 3.9+ and Go 1.22+.
3. Check your setup:

```text
python tools/tcod/tcod_kit.py verify
python tools/tcod/tcod_kit.py check
```

On Linux use `python3`. Both commands work the same in PowerShell on Windows and in bash on Linux or macOS.

## Solve the puzzles

The 12 puzzles are in `rattle/examples/tcod_puzzles/src/Lib.antt`. Read the [workbook](docs/tcod-lessons/PUZZLE_WORKBOOK.md), replace each hole `?p1` to `?p12` with a proof, and check:

```sh
cd rattle/examples/tcod_puzzles
antt check --no-cache src
```

Record progress in your local ledger:

```text
python tools/tcod/tcod_kit.py progress puzzle-01 done
```

## Add TCOD content examples for Stemmies™

TCOD is the codec used inside Stemmies™, where it powers the Skyboard™ 2.0 Engine inside TitanEngine™. Good contributions include:

- new worked examples that encode or decode TCOD, TM32, TADP, tile or TMB1 data,
- tools that help creators prepare assets, audio, tiles or media for Stemmies™ and the Skyboard™ 2.0 Engine,
- clearer explanations, diagrams or translations of the lessons,
- extra tests or benchmarks in the Go parity suite.

Keep new examples consistent with the golden vectors in `tools/tcod/knowledge_base.json`. Add community projects to the showcase section below by pull request.

## Community showcase

No entries yet. Open a pull request to add yours here, with a short description and a link.

## Pull requests

1. Create a branch: `git checkout -b my-change`.
2. Make focused changes.
3. If you changed any tracked file, regenerate the manifest:
   `python tools/tcod/tcod_kit.py manifest > tools/tcod/MANIFEST.sha256`
4. Run `python tools/tcod/tcod_kit.py verify` and the Go tests, and fix anything that fails.
5. Keep files UTF-8 with LF line endings and prose free of em dashes.
6. Open the pull request and describe what changed and which checks you ran.

CI runs `verify` and the Go parity suite on Ubuntu and Windows for every pull request.

By contributing, you agree that your contributions are licensed under the Apache License 2.0 in [LICENSE](LICENSE).
