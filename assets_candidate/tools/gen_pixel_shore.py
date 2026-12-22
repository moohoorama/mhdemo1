"""The shore of a scene map whose water lies below the land (a map's "bank"): the land's earth faces seen over the flat
scene water. scenemap's view.banks lays them, one picture on each water small tile next to land.

  bank_earth_{mask}_{k}   what a water tile sees of the land behind it, H pixels deep: mask 1 the tile at -u is land,
                          2 the one at -v, 4 the one behind both; k = (u - v) mod 4 runs the pattern along the shore
  bank_earth_lip_{pu,pv}  the edge of the land in front (+u, +v), which hides the water's foot

Every pixel follows its line of sight down from the ground's level: it goes back (-u, -v) as it sinks, and shows the
face it runs into, or the water when it gets H deep first. So corners and steps of the shore come out by themselves and
land in front needs no cutting.

  python3 gen_pixel_shore.py --write     # into ../tiles and tiles.json, then ver5/tools/build_extra.py
"""
import json
import sys
from pathlib import Path

import numpy as np
from PIL import Image

H = 14                 # how far the water lies below the land (gen_pixel_changban_bridge.py PILE)
VARIANTS = 4
LIT = [(186, 148, 100), (162, 124, 82), (138, 103, 68), (110, 80, 54)]    # the +v face, from its top down
DIM = [(138, 106, 72), (116, 87, 58), (96, 71, 48), (76, 56, 39)]       # the +u face
TURF = ((112, 122, 64), (84, 93, 50))                                   # grass hanging over the edge: lit, dim
STONE = ((156, 148, 130), (112, 106, 96))
WET, INK = .62, (30, 24, 24)
FOAM = (176, 204, 208, 190)


def noise(s, k):
    """0..7, fixed to dot column s of the pattern"""
    x = (np.asarray(s, int) % (16 * VARIANTS)) * 7919 + k * 104729
    return ((x ^ (x >> 5)) * 31 >> 3) % 8


def face(s, h, lit):
    """the colour h pixels below the edge at dot column s"""
    tone = LIT if lit else DIM
    wave = np.array([0, 0, 1, 1, 1, 0, 0, -1])[(s // 3) % 8]
    c = tone[int(np.clip((h - 2 + wave) // 4, 0, 3))]
    for k, at in enumerate((5, 19, 34, 43, 58)):                        # stones bedded in the earth
        ds, dh = s % (16 * VARIANTS) - at, h - (6, 9, 5, 10, 7)[k]
        if 0 <= ds < 4 and 0 <= dh < 3 and not (ds in (0, 3) and dh == 2):
            c = STONE[0 if lit else 1] if dh < 2 else tone[3]
    if h < 2 + (noise(s // 2, 3) == 0) + 2 * (noise(s // 2, 5) == 1):
        c = TURF[0 if lit else 1]
    if h >= H - 2:
        c = tuple(int(x * WET) for x in c)
    return c


def bank(mask, k):
    a = np.zeros((16, 32, 4), np.uint8)
    for y in range(16):
        for x in range(32):
            X, Y = x - 16 + .5, y + .5                                  # from the tile's back corner
            u, v = X / 32 + Y / 16, Y / 16 - X / 32
            if not (0 <= u < 1 and 0 <= v < 1):
                continue
            hits = []                                                   # (depth, dot column, lit)
            first, second = ((1, u), (2, v)) if u < v else ((2, v), (1, u))
            for bit, t in (first, second):
                land = mask & bit if (bit, t) == first else mask & 4
                if land:
                    s = 16 * (k + u - t) if bit == 2 else 16 * (k - (v - t)) - 1
                    hits.append((16 * t, int(np.floor(s)), bit == 2))
            if not hits:
                continue
            h, s, lit = min(hits)
            if h < H:
                a[y, x] = (*face(s, int(h), lit), 255)
            elif h < H + 1 and noise(s // 3, 9) < 5:
                a[y, x] = FOAM
            elif h < H + 2:
                a[y, x] = (8, 20, 32, 90)
    return Image.fromarray(a)


def lip(side):
    """the land's edge in front of the water: a dark line with a pale one of earth inside it"""
    a = np.zeros((16, 32, 4), np.uint8)
    for y in range(16):
        for x in range(32):
            X, Y = x - 16 + .5, y + .5
            u, v = X / 32 + Y / 16, Y / 16 - X / 32
            if not (0 <= u < 1 and 0 <= v < 1):
                continue
            d = 16 * (1 - (u if side == "pu" else v))
            if d < 1:
                a[y, x] = (*DIM[1], 255)
            elif d < 2:
                a[y, x] = (*INK, 255)
            elif d < 5:
                a[y, x] = (8, 20, 32, 70)
    return Image.fromarray(a)


def kit():
    out = {f"bank_earth_{m}_{k}": bank(m, k) for m in range(1, 8) for k in range(VARIANTS)}
    out.update({f"bank_earth_lip_{side}": lip(side) for side in ("pu", "pv")})
    return out


def write():
    tiles = Path(__file__).resolve().parents[1] / "tiles"
    man = json.loads((tiles / "tiles.json").read_text())
    for name, im in kit().items():
        im.save(tiles / f"{name}.png")
        man["sprites"][name] = dict(file=f"tiles/{name}.png", size=list(im.size), pivot=[16, 8], layer="ground", scale="scene",
                                    shadow=False, made="pixel art drawn on the small-tile grid (gen_pixel_shore.py)")
    (tiles / "tiles.json").write_text(json.dumps(man, ensure_ascii=False, indent=1) + "\n")


if __name__ == "__main__":
    if sys.argv[1:] == ["--write"]:
        write()
    else:
        print(__doc__)
