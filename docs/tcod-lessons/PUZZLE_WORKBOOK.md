# The TitanCodec (TCOD) AnTT Proof Puzzle Workbook: 12 Puzzles

The 12 puzzles are named holes `?p1` to `?p12` in
`rattle/examples/tcod_puzzles/src/Lib.antt`. The solutions are in
`rattle/examples/tcod_puzzles/solutions/src/Lib.antt`. Try each puzzle before looking.

Each puzzle is a fact about the TCOD formats used inside Stemmies™, Lenn's game for
Windows and Linux on Steam, where TCOD powers the Skyboard™ 2.0 Engine inside
TitanEngine™. Proving them is practice for building content that engine can trust:
<https://store.steampowered.com/app/1138880/Stemmies/>

From the repository root, on x86-64 Linux or WSL2 (build AnTT first with
`cd antt && cargo build --release -p antt`):

```sh
cd rattle/examples/tcod_puzzles
../../../antt/target/release/antt check --allow-holes src/Lib.antt
```

When no hole is left:

```sh
../../../antt/target/release/antt check --no-cache src
cd solutions && ../../../../antt/target/release/antt check --no-cache src
```

On Windows without WSL2, you can still read the puzzles and write answers in VS Code.
Run the checker inside WSL2 or on a Linux machine.

## Tier 1: Beginner

### Puzzle 1: Count the tiles on a TCOD screen (?p1)

A LOD 0 frame is 640x352, made of 32x32 tiles: 20 columns by 11 rows.
Goal: `TCOD_GRID_COLS * TCOD_GRID_ROWS ≡ 220`.
Hint: both sides compute to the same number. Try `{! refl !}`.

### Puzzle 2: Every tile index fits in one byte (?p2)

Each TileRecord stores `tile_idx` in one `u8`.
Goal: `TCOD_TOTAL_TILES < 256`.
Hint: linear arithmetic. Try `{! omega !}`.

### Puzzle 3: LOD 0 frame dimensions (?p3)

20 tiles of 32 pixels are 640 wide, 11 tiles of 32 pixels are 352 tall.
Goal: `(frame_width 0 ≡ 640) × (frame_height 0 ≡ 352)`.
Hint: a pair of proofs is written `(a, b)`.

### Puzzle 4: The LOD tier is always 0..3 (?p4)

Bits 12..13 of the flags word give `(flags / 4096) % 4`.
Goal: for any `flags`, `lod_tier flags ≤ 3`.
Hint: a remainder modulo 4 is at most 3.

## Tier 2: Intermediate

### Puzzle 5: Little-Endian u16 round trip (?p5)

`seg_idx`, `total_segs` and `flags` are stored as `x % 256` then `x / 256`.
Goal: for `x < 65536`, `u16_le (x % 256) (x / 256) ≡ x`.
Hint: `u16_le` is an `abbrev`, so `omega` sees through it.

### Puzzle 6: Little-Endian u32 round trip (?p6)

`adpcm_len`, CRC32 values and TM32 offsets are stored as four Little-Endian bytes.
Goal: for `x < 4294967296`, decoding the four bytes of `x` gives `x`.
Hint: `omega` handles division and remainder by powers of 256.

### Puzzle 7: The ADPCM step index stays in the table (?p7)

The step table has 89 entries, indices 0..88. `clamp_step_index` is `min raw 88`.
Goal: for every `raw`, `clamp_step_index raw ≤ 88`.
Hint: `omega` knows `min`.

### Puzzle 8: Every LOD tile size is between 4 and 32 (?p8)

Tile sizes are 32, 16, 8 and 4. A tile size of 0 would divide by zero.
Goal: for `lod ≤ 3`, `(4 ≤ tile_size lod) × (tile_size lod ≤ 32)`.
Hint: split the four cases with `grind`.

## Tier 3: Boss level

### Puzzle 9: 2-tap half-pel average stays a byte (?p9)

Goal: if `a ≤ 255` and `b ≤ 255`, then `(a + b + 1) / 2 ≤ 255`.
Hint: `omega` covers all 65536 pairs.

### Puzzle 10: 4-tap diagonal half-pel average stays a byte (?p10)

Goal: if all four inputs are at most 255, then `(y00 + y10 + y01 + y11 + 2) / 4 ≤ 255`.
Hint: `omega`.

### Puzzle 11: Four slice bands cover all 11 rows (?p11)

The bands are [0..3), [3..6), [6..9) and [9..11).
Goal: `(3 - 0) + (6 - 3) + (9 - 6) + (11 - 9) ≡ TCOD_GRID_ROWS`.
Hint: `refl`.

### Puzzle 12: Seek table entry bounds (?p12)

Each seek entry is 8 bytes.
Goal: if `i < total_segs`, then `seg_table_off + i * 8 + 8 ≤ seg_table_off + total_segs * 8`.
Hint: `omega`.

## Answer key

| Puzzle | Solution | Why it works |
|---|---|---|
| ?p1 | `refl` | `20 * 11` computes to 220 |
| ?p2 | `omega` | 220 < 256 |
| ?p3 | `(refl, refl)` | both sides compute to 640 and 352 |
| ?p4 | `omega` | remainder modulo 4 is at most 3 |
| ?p5 | `omega` | division and remainder identity for base 256 |
| ?p6 | `omega` | four-byte base-256 decomposition |
| ?p7 | `omega` | `min raw 88 ≤ 88` |
| ?p8 | `grind` | checks lod in {0, 1, 2, 3} |
| ?p9 | `omega` | (255 + 255 + 1) / 2 = 255 |
| ?p10 | `omega` | (4 * 255 + 2) / 4 = 255 |
| ?p11 | `refl` | 3 + 3 + 3 + 2 = 11 |
| ?p12 | `omega` | `i + 1 ≤ total_segs` gives `i * 8 + 8 ≤ total_segs * 8` |
