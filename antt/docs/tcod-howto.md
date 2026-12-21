# How to Build and Prove TitanCodec (TCOD) Puzzles with AnTT

A beginner guide to AnTT built around TitanCodec (TCOD, TM32, TADP and 20x11 video tiles).
The explanations of AnTT follow the ideas of Anthropic's AnTT primer (Copyright 2026
Anthropic PBC, Apache-2.0). The TitanCodec curriculum and puzzles are Copyright 2026
Skyboard Software.

AnTT is a strict referee that checks mathematical statements about your code.

A TCOD movie file is built like a set of labeled boxes:

- a 64-byte TM32 label at the front of the file,
- a 16-byte TCOD header on every 1-second segment,
- a 20 by 11 grid of tiles (220 tiles) that paints each picture,
- a TADP audio block that stores each sound step in 4 bits, using a table of 89 steps.

If one number is wrong, for example tile 225 in a grid of 220 tiles, or step 90 in a table
of 89 steps, an ordinary program can read the wrong memory or crash. With AnTT you can
prove that this never happens.

These boxes are not made up for teaching. TCOD is the codec used inside Stemmies™, Lenn's
game for Windows and Linux on Steam, where it powers the Skyboard™ 2.0 Engine inside
TitanEngine™. Learning to prove things about them is a first step toward building content
for that engine: <https://store.steampowered.com/app/1138880/Stemmies/>

## Step 1: Open the puzzle folder

Build AnTT once, inside the `antt/` folder:

```sh
cargo build --release -p antt
```

The puzzle folder is `rattle/examples/tcod_puzzles/`:

- `antt-project.json` mounts the standard library and turns on the `nat` extension, which `omega` and `grind` need.
- `src/Lib.antt` has the 12 puzzles, each with a named hole such as `?p1`.

## Step 2: Leave a hole

```antt
puzzle_01_total_tiles : 20 * 11 ≡ 220
puzzle_01_total_tiles = ?p1
```

Always name a hole (`?p1`) or write its binders on the left of `=`.

## Step 3: Ask for the goal

From `rattle/examples/tcod_puzzles/`:

```sh
../../../antt/target/release/antt check --allow-holes src/Lib.antt
```

For each hole, AnTT prints the facts you have above the `⊢` sign and the statement to
prove below it.

## Step 4: Try a proof with a probe

```antt
puzzle_01_total_tiles = {! refl !}
```

Check again. If AnTT accepts it, remove the `{!` and `!}`.

## Step 5: Use the helpers

- `refl`: both sides compute to the same value.
- `omega`: linear arithmetic, for byte packing, clamps, offsets and bounds.
- `grind` and `grind_qf`: case splits over a few values, such as LOD 0..3.
- `abbrev`: keeps a small definition open so tactics can see inside it.
- `unfolding f`: opens the definition `f` inside one proof.

## Step 6: Finish

When no hole is left, run the full check without the cache:

```sh
../../../antt/target/release/antt check --no-cache src
```

Exit status 0 means every proof was accepted.

## Handy commands

| Command | Use |
|---|---|
| `antt check --allow-holes FILE` | show the goal of every hole |
| `antt check --no-cache src` | recheck the whole project from scratch |
| `antt info FILE:LINE:COL` | show the goal or type at a position |
| `antt type FILE NAME` | show the type of a name |
| `antt nf FILE NAME` | compute the normal form of a name |

## Symbols

| Symbol | Meaning |
|---|---|
| `?p1` | a hole you still have to fill |
| `{! omega !}` | try `omega` at this goal |
| `x ≡ y` | `x` and `y` are equal |
| `refl` | both sides are already equal |
| `→` | function or implication arrow (typed, not `->`) |
| `×` | pair of statements, both must hold |

## Three rules that trip people up

1. Use the real arrow `→` in types.
2. Do not add `axiom` declarations to finish a proof.
3. Finish with `antt check --no-cache src` on the folder, not only on one file.

Next: [the puzzle workbook](../../docs/tcod-lessons/PUZZLE_WORKBOOK.md).
