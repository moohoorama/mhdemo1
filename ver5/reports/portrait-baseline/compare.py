#!/usr/bin/env python3
"""compare.py [--tol N] [--max-frac F] <baseline_dir> <new_dir> <diff_out_dir>

Compares every PNG under baseline_dir with the same relative path under new_dir pixel for pixel.
Prints identical/different per file with the differing pixel count, writes a diff image (changed
pixels in red over a dimmed copy of the new frame) for differing files, and exits 1 on any
difference, size mismatch or missing/extra file.

--tol N (default 0, strictly identical): a pixel only counts as different when some channel
differs by more than N. The renderer itself is not bit-stable between two runs of the same
code (sparse +-1/+-2 channel differences from GPU blending), so the usual check is --tol 2;
the strict count of such noise-only files is still printed as "noise".

--max-frac F (default 0): a file still passes when at most this fraction of its pixels exceed
the tolerance. Two runs of the same code also differ by a few thin 1-2 px lines or small
glyph-sized patches (at most 0.08% of a frame seen), so the usual gate is
--tol 2 --max-frac 0.001; every file over the strict limit is still listed as "noise".
"""
import sys
from pathlib import Path

import numpy as np
from PIL import Image


def main():
    args = sys.argv[1:]
    tol, frac = 0, 0.0
    while len(args) > 1 and args[0] in ("--tol", "--max-frac"):
        if args[0] == "--tol":
            tol = int(args[1])
        else:
            frac = float(args[1])
        args = args[2:]
    if len(args) != 3:
        print(__doc__)
        return 2
    base, new, out = (Path(a) for a in args)
    rel = lambda r: sorted(p.relative_to(r) for p in r.rglob("*.png"))
    bfiles, nfiles = rel(base), rel(new)
    same = diff = missing = noise = 0
    for f in bfiles:
        if f not in nfiles:
            print(f"MISSING  {f}")
            missing += 1
            continue
        a = np.asarray(Image.open(base / f).convert("RGBA"))
        b = np.asarray(Image.open(new / f).convert("RGBA"))
        if a.shape != b.shape:
            print(f"SIZE     {f}: {a.shape[1]}x{a.shape[0]} vs {b.shape[1]}x{b.shape[0]}")
            diff += 1
            continue
        delta = np.abs(a.astype(int) - b.astype(int)).max(axis=2)
        mask = delta > tol
        n = int(mask.sum())
        if n <= frac * mask.size:
            same += 1
            exact = int((delta > 0).sum())
            if exact:
                noise += 1
            print(f"same     {f}" + (f" (noise: {exact} pixels differ, {n} over tol {tol}, max delta {int(delta.max())})" if exact else ""))
            continue
        diff += 1
        print(f"DIFF     {f}: {n} pixels ({100 * n / mask.size:.3f}%)")
        img = (b[..., :3] * 0.4).astype(np.uint8)
        img[mask] = (255, 0, 0)
        (out / f).parent.mkdir(parents=True, exist_ok=True)
        Image.fromarray(img).save(out / f)
    for f in nfiles:
        if f not in bfiles:
            print(f"EXTRA    {f}")
            missing += 1
    print(f"identical {same} (of which {noise} with noise inside tol {tol}/max-frac {frac}), different {diff}, missing/extra {missing}")
    return 1 if diff or missing else 0


sys.exit(main())
