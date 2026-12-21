#!/usr/bin/env python3
"""TitanCodec (TCOD) knowledge and learning kit checker.

Standard library only. Runs on Windows (PowerShell or cmd), Linux and macOS
with Python 3.9 or newer.

Commands:
  verify              check the package files, the knowledge base and the golden vectors
  vectors [--lesson N] print the golden wire vectors, optionally for one lesson
  check               verify, then run the Go parity suite and the AnTT puzzles if available
  status              show the learning ledger
  info                show where TCOD runs: Stemmies, Skyboard 2.0 Engine, TitanEngine
  progress ITEM STATE [--note TEXT]   record an item as todo, doing or done
  manifest            print the package file list with SHA-256 hashes

Run from anywhere: paths are found relative to this file.
"""

from __future__ import annotations

import argparse
import datetime
import hashlib
import json
import os
import re
import shutil
import struct
import subprocess
import sys
import zlib
from pathlib import Path

HERE = Path(__file__).resolve().parent
ROOT = HERE.parent.parent
KB_PATH = HERE / "knowledge_base.json"
MANIFEST_PATH = HERE / "MANIFEST.sha256"
PROGRESS_PATH = HERE / ".tcod_progress.json"
STATES = ("todo", "doing", "done")


def read_text(path: Path) -> str:
    return path.read_text(encoding="utf-8")


def load_kb() -> dict:
    return json.loads(read_text(KB_PATH))


# ---------------------------------------------------------------------------
# Independent Python implementations of the wire formats.
# ---------------------------------------------------------------------------

def tcod_header(version: int, fps: int, seg_idx: int, total_segs: int, flags: int, adpcm_len: int) -> bytes:
    return b"TCOD" + struct.pack("<BBHHHI", version, fps, seg_idx, total_segs, flags, adpcm_len)


def tm32_golden_header() -> bytes:
    h = bytearray(64)
    h[0:4] = b"TM32"
    struct.pack_into("<II", h, 4, 2, 48)
    struct.pack_into("<HH", h, 12, 64, 0x000D)
    struct.pack_into("<HH", h, 16, 640, 352)
    h[20] = 24
    h[21] = 0x31
    struct.pack_into("<HH", h, 22, 0x0CFF, 16000)
    h[26] = 1
    h[27] = 4
    struct.pack_into("<IIIIIIII", h, 28, 2000, 3000, 64, 128, 192, 0, 192, 208)
    struct.pack_into("<I", h, 60, zlib.crc32(bytes(h[0:60])))
    return bytes(h)


IMA_INDEX = [-1, -1, -1, -1, 2, 4, 6, 8, -1, -1, -1, -1, 2, 4, 6, 8]
IMA_STEP = [
    7, 8, 9, 10, 11, 12, 13, 14, 16, 17, 19, 21, 23, 25, 28, 31, 34, 37, 41, 45,
    50, 55, 60, 66, 73, 80, 88, 97, 107, 118, 130, 143, 157, 173, 190, 209, 230,
    253, 279, 307, 337, 371, 408, 449, 494, 544, 598, 658, 724, 796, 876, 963,
    1060, 1166, 1282, 1411, 1552, 1707, 1878, 2066, 2272, 2499, 2749, 3024, 3327,
    3660, 4026, 4428, 4871, 5358, 5894, 6484, 7132, 7845, 8630, 9493, 10442,
    11487, 12635, 13899, 15289, 16818, 18500, 20350, 22385, 24623, 27086, 29794,
    32767,
]


def clamp(v: int, lo: int, hi: int) -> int:
    return lo if v < lo else hi if v > hi else v


def adpcm_advance(nibble: int, pred: int, idx: int) -> tuple[int, int]:
    step = IMA_STEP[idx]
    vp = step >> 3
    if nibble & 4:
        vp += step
    if nibble & 2:
        vp += step >> 1
    if nibble & 1:
        vp += step >> 2
    pred = clamp(pred - vp if nibble & 8 else pred + vp, -32768, 32767)
    idx = clamp(idx + IMA_INDEX[nibble & 0x0F], 0, 88)
    return pred, idx


def adpcm_encode_nibble(sample: int, pred: int, idx: int) -> tuple[int, int, int]:
    step = IMA_STEP[idx]
    diff = sample - pred
    nib = 0
    if diff < 0:
        nib = 8
        diff = -diff
    if diff >= step:
        nib |= 4
        diff -= step
    if diff >= step >> 1:
        nib |= 2
        diff -= step >> 1
    if diff >= step >> 2:
        nib |= 1
    pred, idx = adpcm_advance(nib, pred, idx)
    return nib, pred, idx


def adpcm_golden() -> dict:
    pred, idx = 1000, 10
    nibbles = []
    for s in (1000, 1250, 900, 1400):
        n, pred, idx = adpcm_encode_nibble(s, pred, idx)
        nibbles.append(n)
    packed = bytes([nibbles[0] | nibbles[1] << 4, nibbles[2] | nibbles[3] << 4])
    dp, di = 1000, 10
    decoded = []
    for n in nibbles:
        dp, di = adpcm_advance(n, dp, di)
        decoded.append(dp)
    header = b"TADP" + struct.pack("<HHBB", 16000, 16000, 1, 0x80 | 10) + struct.pack("<h", 1000)
    legacy = bytearray(b"TADP" + struct.pack("<H", 16000))
    legacy += struct.pack("<I", 16000)
    legacy[8] = 1
    legacy_read = struct.unpack_from("<I", bytes(legacy), 6)[0] & 0x00FFFFFF
    return {
        "packed": packed.hex(),
        "decoded": decoded,
        "carry": [pred, idx],
        "decoder_carry": [dp, di],
        "header": header.hex(),
        "legacy_read": legacy_read,
    }


def reel_hash8(stem: bytes) -> int:
    h = 0
    for b in stem:
        h = (h * 31 + b) & 0xFF
    return h or 1


def reel_id16(stem: bytes) -> int:
    h = 2166136261
    for b in stem:
        h ^= b
        h = (h * 16777619) & 0xFFFFFFFF
    i = (h ^ (h >> 16)) & 0xFFFF
    return 1 if i in (0, 0xFFFF) else i


def residual_exhaustive() -> bool:
    for curr in range(256):
        for ref in range(256):
            patch = clamp(curr - ref + 128, 0, 255)
            recon = clamp(ref + patch - 128, 0, 255)
            delta = curr - ref
            if -128 <= delta <= 127:
                if recon != curr:
                    return False
            elif recon != (ref + 127 if delta > 127 else ref - 128):
                return False
    return True


def halfpel_exhaustive() -> bool:
    for a in range(256):
        for b in range(256):
            if (a + b + 1) >> 1 > 255:
                return False
    return (255 + 255 + 255 + 255 + 2) >> 2 == 255


def compute_vectors() -> dict:
    l1 = tcod_header(0x31, 24, 7, 120, 0x1CFF, 8012)
    flags = struct.unpack_from("<H", l1, 10)[0]
    tm32 = tm32_golden_header()
    stem = b"reel_01_intro"
    h8, id16 = reel_hash8(stem), reel_id16(stem)
    payload = b"TCOD_TEST_PAYLOAD"
    tmb1 = b"TMB1" + struct.pack("<H", 1) + struct.pack("<HBBHI", id16, h8, 1, 3, len(payload)) + payload
    ad = struct.pack("<BBHB BH".replace(" ", ""), 0xAD, 2, 0x1234, h8, 0x05, id16)
    ac = struct.pack("<BBBBIIQ", 0xAC, 0x42 | (1 << 2), 24, h8, 7, 120, 0x0102030405060708)
    return {
        "lesson1": {
            "tcod_header_hex": l1.hex(),
            "lod_tier": (flags >> 12) & 3,
            "tile_size": 32 >> ((flags >> 12) & 3),
        },
        "lesson2": {
            "tm32_header_hex": tm32.hex(),
            "tm32_crc32": "0x%08X" % struct.unpack_from("<I", tm32, 60)[0],
            "crc32_check_123456789": "0x%08X" % zlib.crc32(b"123456789"),
        },
        "lesson3": adpcm_golden(),
        "lesson4": {
            "halfpel_bytes_stay_bytes": halfpel_exhaustive(),
            "residual_roundtrip_exhaustive": residual_exhaustive(),
            "tile_record_hex": bytes([219, 0xE0, 31, 0xF3]).hex(),
        },
        "lesson5": {
            "reel_hash8": h8,
            "reel_id16": id16,
            "tmb1_frame_hex": tmb1.hex(),
            "op_ad_hex": ad.hex(),
            "op_ac_hex": ac.hex(),
        },
    }


# ---------------------------------------------------------------------------
# Checks
# ---------------------------------------------------------------------------

class Report:
    def __init__(self) -> None:
        self.passed = 0
        self.failed: list[str] = []

    def check(self, ok: bool, label: str, detail: str = "") -> None:
        if ok:
            self.passed += 1
            print("  PASS  " + label)
        else:
            self.failed.append(label)
            print("  FAIL  " + label + ("  (" + detail + ")" if detail else ""))


ROOT_FILES = ("README.md", "AGENTS.md", "LICENSE", "CONTRIBUTING.md", "ROADMAP.md",
              "THIRD_PARTY_NOTICES.md", ".gitignore")
WORKFLOW = ROOT / ".github" / "workflows" / "ci.yml"
VENDORED_LIB = ROOT / "antt" / "lib"
IGNORED_DIRS = {"__pycache__", ".git"}


def in_rattled() -> bool:
    """True when the kit was copied into a skyboardsoftware/rattled checkout."""
    return (ROOT / "rattle" / "MODULE.bazel").is_file() or (ROOT / "CLAUDE.md").is_file()


def package_files() -> list[Path]:
    """Every file of the kit (and, standalone, of this repository), except local state and caches.

    Inside a rattled checkout, rattled's own files (its root README.md, AGENTS.md, LICENSE and
    its antt/ folder) are not part of the kit and are not scanned.
    """
    overlay = in_rattled()
    files = []
    bases = [
        ROOT / "docs" / "tcod-lessons",
        ROOT / "tools" / "tcod",
        ROOT / "rattle" / "examples" / "tcod_puzzles",
        ROOT / "rattle" / "examples" / "tcod_go_parity",
        *(ROOT / "rattle" / "examples" / n for n in LESSON_CRATES),
    ]
    if not overlay:
        bases += [ROOT / ".github", ROOT / "antt" / "docs", VENDORED_LIB]
    for base in bases:
        if base.is_dir():
            files.extend(p for p in base.rglob("*") if p.is_file())
    howto = ROOT / "antt" / "docs" / "tcod-howto.md"
    if howto.is_file():
        files.append(howto)
    if not overlay:
        files.extend(ROOT / name for name in ROOT_FILES if (ROOT / name).is_file())
    skip = {PROGRESS_PATH.name}
    return sorted(p for p in set(files) if p.name not in skip and not (IGNORED_DIRS & set(p.parts))
                  and p.suffix != ".pyc" and p.name != ".DS_Store")


def standalone_only(name: str) -> bool:
    return (name in ROOT_FILES or name.startswith(".github/") or name.startswith("antt/lib/"))


def vendored(p: Path) -> bool:
    return VENDORED_LIB in p.parents


LESSON_CRATES = (
    "tcod_lesson_01_header",
    "tcod_lesson_02_tm32",
    "tcod_lesson_03_adpcm",
    "tcod_lesson_04_tiles",
    "tcod_lesson_05_mux",
)


def rel(p: Path) -> str:
    return p.relative_to(ROOT).as_posix()


def sha256(p: Path) -> str:
    return hashlib.sha256(p.read_bytes()).hexdigest()


def verify(quiet: bool = False) -> int:
    rep = Report()
    print("Package layout")
    expected = [ROOT / n for n in ROOT_FILES] + [WORKFLOW, ROOT / "antt" / "docs" / "tcod-howto.md", KB_PATH, MANIFEST_PATH]
    expected += [VENDORED_LIB / n for n in ("antt-project.json", "src/Path.antt")]
    expected += [ROOT / "docs" / "tcod-lessons" / n for n in (
        "README.md", "PUZZLE_WORKBOOK.md", "AGENTS_TCOD.md",
        "lesson-01-tcod-header.md", "lesson-02-tm32-container.md", "lesson-03-tadp-adpcm.md",
        "lesson-04-tiles-halfpel.md", "lesson-05-lod-tmb1-net.md")]
    for crate in LESSON_CRATES:
        expected += [ROOT / "rattle" / "examples" / crate / n for n in (
            "BUILD.bazel", "src/lib.rt", "specs/Lib.antt", "proofs/Lib.antt", "proofs/Lemmas.antt")]
    expected += [ROOT / "rattle" / "examples" / "tcod_puzzles" / n for n in (
        "antt-project.json", "src/Lib.antt", "solutions/antt-project.json", "solutions/src/Lib.antt")]
    missing = [rel(p) for p in expected if not p.is_file()]
    rep.check(not missing, "%d required files present" % len(expected), "missing: " + ", ".join(missing))

    print("Text hygiene")
    bad_utf8, crlf, emdash, cite, bom = [], [], [], [], []
    files = package_files()
    symlinks = [rel(p) for p in files if p.is_symlink()]
    for p in files:
        raw = p.read_bytes()
        try:
            text = raw.decode("utf-8")
        except UnicodeDecodeError:
            bad_utf8.append(rel(p))
            continue
        if raw.startswith(b"\xef\xbb\xbf"):
            bom.append(rel(p))
        if b"\r" in raw:
            crlf.append(rel(p))
        if "\u2014" in text and not vendored(p):
            emdash.append(rel(p))
        if ("[" + "cite:") in text:
            cite.append(rel(p))
    rep.check(not bad_utf8, "all %d files are valid UTF-8" % len(files), ", ".join(bad_utf8))
    rep.check(not bom, "no UTF-8 BOM", ", ".join(bom))
    rep.check(not crlf, "LF line endings everywhere", ", ".join(crlf))
    rep.check(not emdash, "no em dashes in kit files (AGENTS.md prose rule; vendored antt/lib excluded)", ", ".join(emdash))
    rep.check(not symlinks, "no symbolic links (they break on Windows checkouts)", ", ".join(symlinks))
    rep.check(not cite, "no citation tags", ", ".join(cite))
    junk = [rel(p) for p in files if p.suffix == ".pyc" or p.name == ".DS_Store"]
    rep.check(not junk, "no junk files", ", ".join(junk))

    print("Manifest")
    if MANIFEST_PATH.is_file():
        recorded = {}
        for line in read_text(MANIFEST_PATH).splitlines():
            if line.strip():
                digest, name = line.split("  ", 1)
                recorded[name] = digest
        current = {rel(p): sha256(p) for p in files if p != MANIFEST_PATH}
        if in_rattled():
            # Standalone-only files are not copied into rattled, so their entries are not expected there.
            recorded = {n: d for n, d in recorded.items() if not standalone_only(n)}
        changed = sorted(n for n in recorded if current.get(n) != recorded[n])
        extra = sorted(n for n in current if n not in recorded)
        rep.check(not changed and not extra, "manifest matches %d files" % len(recorded),
                  "changed or missing: %s; unlisted: %s" % (changed, extra))
    else:
        rep.check(False, "manifest present")

    print("Standalone repository")
    overlay = in_rattled()
    standalone = not overlay and (ROOT / "README.md").is_file() and (ROOT / ".github").is_dir()
    mode = "standalone repository" if standalone else (
        "kit copied into skyboardsoftware/rattled" if overlay else "partial checkout")
    rep.check(standalone or overlay, "layout recognised: " + mode)
    if WORKFLOW.is_file():
        wf = read_text(WORKFLOW)
        need = ["ubuntu-latest", "windows-latest", "tools/tcod/tcod_kit.py verify",
                "go test -v -bench=. -benchmem ./...", "rattle/examples/tcod_go_parity"]
        missing_wf = [n for n in need if n not in wf]
        rep.check(not missing_wf, "CI workflow runs verify and the Go parity suite on Ubuntu and Windows",
                  "missing: " + ", ".join(missing_wf))
    else:
        rep.check(overlay, "CI workflow present (.github/workflows/ci.yml)")
    if (ROOT / "LICENSE").is_file() and not overlay:
        lic = read_text(ROOT / "LICENSE")
        rep.check("Apache License" in lic and "Version 2.0" in lic and "Skyboard Software" in lic and "Trademark note" in lic,
                  "LICENSE is Apache-2.0 with the Skyboard Software trademark note")
    if VENDORED_LIB.is_dir() and not overlay:
        lib_links = [rel(p) for p in VENDORED_LIB.rglob("*") if p.is_symlink()]
        rep.check((VENDORED_LIB / "src" / "Path.antt").is_file() and not lib_links
                  and (VENDORED_LIB / "LICENSES" / "Apache-2.0.txt").is_file(),
                  "vendored AnTT library present with licenses and no symbolic links", ", ".join(lib_links))

    print("Knowledge base and golden vectors")
    kb = load_kb()
    got = compute_vectors()
    for lesson, values in kb["golden_vectors"].items():
        for key, want in values.items():
            actual = got.get(lesson, {}).get(key)
            if isinstance(want, str):
                actual_cmp = actual.lower() if isinstance(actual, str) else actual
                ok = actual_cmp == want.lower()
            else:
                ok = actual == want
            rep.check(ok, "%s.%s = %s" % (lesson, key, json.dumps(want)), "computed %s" % json.dumps(actual))

    print("Ecosystem")
    eco = kb.get("ecosystem", {})
    steam = "https://store.steampowered.com/app/1138880/Stemmies/"
    rep.check(eco.get("steam_url") == steam and eco.get("stemmies", {}).get("steam_url") == steam,
              "ecosystem names the Stemmies steam page")
    rep.check(eco.get("platforms") == ["Windows", "Linux"], "ecosystem platforms are Windows and Linux")
    rep.check(eco.get("learning_platform_year") == 2027, "ecosystem learning platform year is 2027")
    names = (eco.get("stemmies", {}).get("name"), eco.get("skyboard_2_engine", {}).get("name"),
             eco.get("titan_engine", {}).get("name"))
    rep.check(names == ("Stemmies™", "Skyboard™ 2.0 Engine", "TitanEngine™"),
              "ecosystem names Stemmies, Skyboard 2.0 Engine and TitanEngine", repr(names))
    rep.check(bool(eco.get("creator_use_cases")), "ecosystem lists creator use cases")
    docs = [ROOT / "README.md", ROOT / "antt" / "docs" / "tcod-howto.md"]
    if overlay:
        docs[0] = ROOT / "docs" / "tcod-lessons" / "README.md"
    docs += [ROOT / "docs" / "tcod-lessons" / n for n in (
        "README.md", "PUZZLE_WORKBOOK.md", "AGENTS_TCOD.md",
        "lesson-01-tcod-header.md", "lesson-02-tm32-container.md", "lesson-03-tadp-adpcm.md",
        "lesson-04-tiles-halfpel.md", "lesson-05-lod-tmb1-net.md")]
    untied = [rel(p) for p in docs if not p.is_file() or not all(
        k in read_text(p) for k in (steam, "Stemmies™", "Skyboard™ 2.0 Engine", "TitanEngine™"))]
    rep.check(not untied, "all %d kit documents name the ecosystem and link the Steam page" % len(docs),
              "missing: " + ", ".join(untied))

    print("Rattle lesson crates")
    for crate in LESSON_CRATES:
        base = ROOT / "rattle" / "examples" / crate
        build = read_text(base / "BUILD.bazel") if (base / "BUILD.bazel").is_file() else ""
        rep.check('load("//bazel:rules.bzl", "rattle_library")' in build and ("name = \"%s\"" % crate) in build,
                  "%s BUILD.bazel uses //bazel:rules.bzl rattle_library" % crate)
        rep.check(not re.search(r"proved\s*=\s*False|\bunproved\b", build), "%s is not marked unproved" % crate)
        src = read_text(base / "src/lib.rt") if (base / "src/lib.rt").is_file() else ""
        rep.check("#![total]" in src, "%s src/lib.rt is total" % crate)
        proofs = read_text(base / "proofs/Lib.antt") if (base / "proofs/Lib.antt").is_file() else ""
        rep.check("default_tactic" in proofs and "pub mod Lemmas" in proofs, "%s proofs declare default_tactic and Lemmas" % crate)

    print("AnTT puzzles")
    holes_path = ROOT / "rattle" / "examples" / "tcod_puzzles" / "src" / "Lib.antt"
    solved_path = ROOT / "rattle" / "examples" / "tcod_puzzles" / "solutions" / "src" / "Lib.antt"
    holes = read_text(holes_path) if holes_path.is_file() else ""
    solved = read_text(solved_path) if solved_path.is_file() else ""
    want_holes = ["?p%d" % i for i in range(1, 13)]
    rep.check(all(h in holes for h in want_holes), "puzzle file has holes ?p1 .. ?p12")
    rep.check("?p" not in solved and "{!" not in solved, "solution file has no holes or probes")
    names_h = [l.split()[1] for l in holes.splitlines() if l.startswith("pub puzzle_")]
    names_s = [l.split()[1] for l in solved.splitlines() if l.startswith("pub puzzle_")]
    rep.check(len(names_h) == 12 and names_h == names_s, "12 puzzles, same names in puzzles and solutions")
    for proj in ("antt-project.json", "solutions/antt-project.json"):
        p = ROOT / "rattle" / "examples" / "tcod_puzzles" / proj
        try:
            cfg = json.loads(read_text(p))
            mount = (p.parent / cfg["mounts"]["std"]).resolve()
            ok = "nat" in cfg.get("native-extensions", [])
            ok = ok and mount.is_dir()
            where = "std mount %s exists" % cfg["mounts"]["std"] if mount.is_dir() else "std mount %s not found" % cfg["mounts"]["std"]
            rep.check(ok, "%s is valid JSON with the nat extension; %s" % (proj, where))
        except Exception as exc:  # noqa: BLE001
            rep.check(False, "%s readable" % proj, str(exc))
    axioms = [rel(p) for p in files if p.suffix == ".antt" and not vendored(p) and any(
        line.strip().startswith("axiom ") or " postulate " in line for line in read_text(p).splitlines())]
    rep.check(not axioms, "no axiom or postulate in AnTT files", ", ".join(axioms))

    print()
    total = rep.passed + len(rep.failed)
    print("verify: %d/%d checks passed" % (rep.passed, total))
    return 0 if not rep.failed else 1


def find_antt() -> Path | None:
    env = os.environ.get("ANTT")
    if env and Path(env).is_file():
        return Path(env)
    for name in ("antt", "antt.exe"):
        found = shutil.which(name)
        if found:
            return Path(found)
    for cand in (ROOT / "antt" / "target" / "release" / "antt", ROOT / "antt" / "target" / "release" / "antt.exe"):
        if cand.is_file():
            return cand
    return None


def run(cmd: list[str], cwd: Path) -> int:
    print("$ (cd %s) %s" % (cwd.relative_to(ROOT).as_posix() or ".", " ".join(cmd)))
    return subprocess.run(cmd, cwd=str(cwd)).returncode


def check() -> int:
    rc = verify()
    failures = 1 if rc else 0
    print()
    go = shutil.which("go")
    if go:
        code = run([go, "test", "-count=1", "-bench=.", "-benchmem", "./..."] , ROOT / "rattle" / "examples" / "tcod_go_parity")
        print("go parity: " + ("PASS" if code == 0 else "FAIL"))
        failures += 1 if code else 0
    else:
        print("go parity: SKIPPED (go not found on PATH)")
    antt = find_antt()
    puzzles = ROOT / "rattle" / "examples" / "tcod_puzzles"
    if antt:
        code = run([str(antt), "check", "--allow-holes", "src/Lib.antt"], puzzles)
        print("antt puzzles (holes allowed): " + ("PASS" if code == 0 else "FAIL"))
        failures += 1 if code else 0
        code = run([str(antt), "check", "--no-cache", "src"], puzzles / "solutions")
        print("antt solutions (--no-cache): " + ("PASS" if code == 0 else "FAIL"))
        failures += 1 if code else 0
    else:
        print("antt puzzles: SKIPPED (antt not found; put it on PATH, set ANTT to its path, or build it in antt/target/release)")
    print()
    print("check: " + ("all available checks passed" if not failures else "%d stage(s) failed" % failures))
    return 0 if not failures else 1


def vectors(lesson: int | None) -> int:
    got = compute_vectors()
    for name, values in got.items():
        if lesson is not None and name != "lesson%d" % lesson:
            continue
        print(name)
        for k, v in values.items():
            print("  %-32s %s" % (k, json.dumps(v)))
    return 0


def ledger_items() -> list[str]:
    kb = load_kb()
    return [item["id"] for item in kb["learning_items"]]


def load_progress() -> dict:
    if PROGRESS_PATH.is_file():
        return json.loads(read_text(PROGRESS_PATH))
    return {"items": {}}


def use_utf8_stdout() -> None:
    """Keep the trademark sign printable on Windows consoles whose code page is not UTF-8."""
    for stream in (sys.stdout, sys.stderr):
        try:
            stream.reconfigure(encoding="utf-8", errors="replace")
        except (AttributeError, ValueError):
            pass


def info() -> int:
    eco = load_kb().get("ecosystem")
    if not eco:
        print("knowledge_base.json has no ecosystem section")
        return 1
    game = eco["stemmies"]
    print("TCOD is used inside %s, available for %s on Steam:" % (game["name"], " and ".join(game["platforms"])))
    print("  " + eco["steam_url"])
    print("It powers the %s, which runs inside %s." % (eco["skyboard_2_engine"]["name"], eco["titan_engine"]["name"]))
    print(eco["learning_platform_vision"])
    print("Creator use cases:")
    for use in eco["creator_use_cases"]:
        print("  - " + use)
    return 0


def status() -> int:
    eco = load_kb().get("ecosystem")
    if eco:
        print("TCOD powers the %s inside %s, in %s on Steam (%s): %s" % (
            eco["skyboard_2_engine"]["name"], eco["titan_engine"]["name"], eco["stemmies"]["name"],
            "/".join(eco["platforms"]), eco["steam_url"]))
    kb = load_kb()
    prog = load_progress()["items"]
    done = 0
    for item in kb["learning_items"]:
        entry = prog.get(item["id"], {})
        state = entry.get("state", "todo")
        done += state == "done"
        note = ("  " + entry["note"]) if entry.get("note") else ""
        print("  [%-5s] %-10s %s%s" % (state, item["id"], item["title"], note))
    print("progress: %d/%d done" % (done, len(kb["learning_items"])))
    return 0


def progress(item: str, state: str, note: str | None) -> int:
    items = ledger_items()
    if item not in items:
        print("unknown item %r; known items: %s" % (item, ", ".join(items)))
        return 2
    if state not in STATES:
        print("state must be one of: " + ", ".join(STATES))
        return 2
    data = load_progress()
    entry = {"state": state, "updated": datetime.datetime.now().astimezone().isoformat(timespec="seconds")}
    if note:
        entry["note"] = note
    data["items"][item] = entry
    PROGRESS_PATH.write_text(json.dumps(data, indent=2, ensure_ascii=False) + "\n", encoding="utf-8", newline="\n")
    print("%s -> %s" % (item, state))
    return 0


def manifest() -> int:
    for p in package_files():
        if p != MANIFEST_PATH:
            print("%s  %s" % (sha256(p), rel(p)))
    return 0


def main(argv: list[str]) -> int:
    use_utf8_stdout()
    parser = argparse.ArgumentParser(description="TitanCodec knowledge and learning kit checker")
    sub = parser.add_subparsers(dest="cmd")
    sub.add_parser("verify")
    sub.add_parser("check")
    sub.add_parser("status")
    sub.add_parser("info")
    sub.add_parser("manifest")
    v = sub.add_parser("vectors")
    v.add_argument("--lesson", type=int, choices=[1, 2, 3, 4, 5])
    pr = sub.add_parser("progress")
    pr.add_argument("item")
    pr.add_argument("state")
    pr.add_argument("--note")
    args = parser.parse_args(argv)
    cmd = args.cmd or "verify"
    if cmd == "verify":
        return verify()
    if cmd == "check":
        return check()
    if cmd == "status":
        return status()
    if cmd == "info":
        return info()
    if cmd == "manifest":
        return manifest()
    if cmd == "vectors":
        return vectors(args.lesson)
    if cmd == "progress":
        return progress(args.item, args.state, args.note)
    return 2


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
