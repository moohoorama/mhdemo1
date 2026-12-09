#!/usr/bin/env python3
"""Generate widescreen duel cut-in JPEGs (560x214) for missing duelists using codex-image.

Usage:
  python3 tools/illustrations/build_duel_cutin.py --missing [--workers 8]
  python3 tools/illustrations/build_duel_cutin.py xusheng guanyu [--force]
"""

import argparse
import concurrent.futures
import glob
import json
import os
import subprocess
import sys
from pathlib import Path
from PIL import Image

REPO = Path(__file__).resolve().parents[2]
SRC_DIR = REPO / "tools" / "illustrations" / "portraits"
CUTIN_RAW_DIR = SRC_DIR / "cutin_raw"
OUT_DIR = REPO / "ver5" / "assets" / "graphics" / "portraits" / "cutin"
CODEX_SH = Path.home() / ".agents" / "skills" / "codex-image" / "codex-image.sh"

PW, PH = 560, 214
JPEG_QUALITY = 86


def find_duel_portraits() -> list[str]:
    chars = {}
    for p in [
        REPO / "ver5" / "assets" / "data" / "characters.json",
        REPO / "ver5" / "assets" / "data" / "characters_story.json",
    ]:
        with open(p) as f:
            chars.update(json.load(f).get("Characters", {}))

    with open(REPO / "ver5" / "assets" / "data" / "classes.json") as f:
        classes = json.load(f).get("Classes", {})

    needed = set()
    for p in sorted(glob.glob(str(REPO / "ver5" / "assets" / "scenario" / "**" / "stage*.json"), recursive=True)):
        with open(p) as f:
            st = json.load(f)
        for d in st.get("Duels") or []:
            for k in ("Ally", "Enemy"):
                cid = d.get(k)
                if not cid:
                    continue
                c = chars.get(cid)
                if not c:
                    continue
                look = c.get("Look") or {}
                if look.get("NoPortrait"):
                    continue
                if look.get("Portrait"):
                    needed.add(look["Portrait"])
                else:
                    cls = classes.get(c.get("Class", ""), {})
                    if cls.get("Portrait"):
                        needed.add(cls["Portrait"])
                for later in look.get("Later") or []:
                    if later.get("Portrait"):
                        needed.add(later["Portrait"])
    return sorted(needed)


def make_ref_crop(key: str) -> Path:
    """Create a tight upper-body face reference crop from the high-res portrait so Codex focuses on the face."""
    src_path = SRC_DIR / f"{key}.png"
    if not src_path.exists():
        # fallback to game 256px portrait
        src_path = REPO / "ver5" / "assets" / "graphics" / "portraits" / f"{key}.png"
    return src_path


def crop_to_cutin_jpg(raw_png: Path, out_jpg: Path) -> None:
    im = Image.open(raw_png).convert("RGB")
    sw, sh = im.size
    target_h = sw * (PH / PW)
    if target_h <= sh:
        top = (sh - target_h) / 2.0
        cropped = im.crop((0, top, sw, top + target_h))
    else:
        target_w = sh * (PW / PH)
        left = (sw - target_w) / 2.0
        cropped = im.crop((left, 0, left + target_w, sh))
    cropped = cropped.resize((PW, PH), Image.Resampling.LANCZOS)
    out_jpg.parent.mkdir(parents=True, exist_ok=True)
    cropped.save(out_jpg, "JPEG", quality=JPEG_QUALITY, optimize=True)


def generate_one(key: str, force: bool = False) -> tuple[str, bool, str]:
    out_jpg = OUT_DIR / f"{key}.jpg"
    if out_jpg.exists() and not force:
        return (key, True, "skipped (already exists)")

    ref = make_ref_crop(key)
    if not ref.exists():
        return (key, False, f"source portrait not found: {ref}")

    work_dir = CUTIN_RAW_DIR / key
    work_dir.mkdir(parents=True, exist_ok=True)
    raw_png = work_dir / f"{key}.png"
    if raw_png.exists():
        raw_png.unlink()

    prompt = (
        "Wide 16:9 horizontal close-up duel cut-in framing ONLY the character's head, face, eyes, headgear, "
        "and top of shoulders from the reference portrait, zoomed in dramatically so the eyes sit centered "
        "vertically in the wide horizontal frame. Faithfully upscale and preserve the EXACT face, facial features, "
        "expression, gaze direction, beard, scars, helmet or headgear, collar, ink-wash brushwork, watercolor palette, "
        "and warm rice-paper background from the reference image. Do NOT change the character's identity, age, "
        "gaze direction, or costume. Horizontal widescreen 16:9 image, no text, no watermark, no border."
    )

    cmd = [str(CODEX_SH), str(raw_png), prompt, str(ref)]
    last_err = ""
    for attempt in range(2):
        res = subprocess.run(cmd, capture_output=True, text=True, errors="replace")
        if res.returncode == 0 and raw_png.exists():
            break
        err = (res.stderr or res.stdout or "").strip().splitlines()[-3:]
        last_err = " | ".join(err)
    else:
        return (key, False, f"codex failed: {last_err}")

    crop_to_cutin_jpg(raw_png, out_jpg)
    return (key, True, f"created ({out_jpg.stat().st_size // 1024} KB)")


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("keys", nargs="*", help="Portrait keys to generate")
    ap.add_argument("--missing", action="store_true", help="Generate all missing duel cut-in portraits")
    ap.add_argument("--force", action="store_true", help="Regenerate even if JPG already exists")
    ap.add_argument("--workers", type=int, default=6, help="Parallel codex workers")
    args = ap.parse_args()

    keys = list(args.keys)
    if args.missing:
        all_duel = find_duel_portraits()
        keys = [k for k in all_duel if args.force or not (OUT_DIR / f"{k}.jpg").exists()]
        print(f"Found {len(keys)} missing duel cut-in portraits (out of {len(all_duel)} total).")

    if not keys:
        print("Nothing to generate.")
        return 0

    ok_cnt = 0
    fail = []
    with concurrent.futures.ThreadPoolExecutor(max_workers=max(1, args.workers)) as ex:
        futs = {ex.submit(generate_one, k, args.force): k for k in keys}
        for fut in concurrent.futures.as_completed(futs):
            k, ok, msg = fut.result()
            status = "OK" if ok else "FAIL"
            print(f"[{status}] {k}: {msg}", flush=True)
            if ok:
                ok_cnt += 1
            else:
                fail.append((k, msg))

    print(f"\nDone: {ok_cnt}/{len(keys)} succeeded, {len(fail)} failed.")
    if fail:
        for k, msg in fail:
            print(f"  FAILED {k}: {msg}")
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
