# Third-party notices

## antt/lib: AnTT standard library

`antt/lib/` contains the `std` library (`antt-project.json`, `src/`) and the `native` library (`native/`) from the AnTT folder of [skyboardsoftware/rattled](https://github.com/skyboardsoftware/rattled). It is vendored unchanged, apart from replacing symbolic links with the files they point to, so the puzzles can be checked without cloning rattled.

- Copyright 2026 Anthropic PBC, licensed under the Apache License, Version 2.0.
- Some files carry upstream copyright notices from Lean core, Batteries and mathlib (Apache-2.0) and from the cubical Agda library (MIT).

License texts and copyright files are kept in `antt/lib/LICENSES/`:

| File | Covers |
|---|---|
| `Apache-2.0.txt` | AnTT, Apache License 2.0 |
| `lean4-Apache-2.0.txt`, `lean4-COPYRIGHT.txt` | Lean core portions |
| `batteries-Apache-2.0.txt`, `batteries-COPYRIGHT.txt` | Batteries portions |
| `mathlib-Apache-2.0.txt`, `mathlib-COPYRIGHT.txt` | mathlib portions |
| `redtt-Apache-2.0.txt` | redtt portions |
| `cubical-MIT.txt` | cubical Agda library portions |

The root `LICENSE` copyright notice covers the learning kit, not `antt/lib/`, which retains its own upstream notices and licenses.
