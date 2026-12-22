"""The 장판교 of S_changban (and its broken twin of S_changban_broken): a timber bridge along v, three small tiles wide,
whose deck lies level with the ground so people cross it at their own height, while its side beam, piles and bank
masonry go down below it over the (flat) scene water.

  changban_bridge            the deck, its stone sills and the gloom under it: one flat picture (layer ground), pivot at
                             the centre of small tile (17, 0)
  changban_bridge_far_00..   the far rail, one picture per small tile (15, V0 + k), pivot at that tile's centre
  changban_bridge_near_00..  the near rail with the side beam, piles and bank masonry under it, on small tiles (18, V0 + k)
  changban_bridge_broken, changban_bridge_broken_{far,near}_00..   the same with v GAP torn out of it

The rails are objects, so they sort before and behind whoever crosses, and all the timber that stands takes the same
light (a night darkens the flat ground more than what stands on it).

  python3 gen_pixel_changban_bridge.py --preview OUT.png
  python3 gen_pixel_changban_bridge.py --write      # into ../tiles and tiles.json, then ver5/tools/build_extra.py
"""
import json
import sys
from pathlib import Path

import numpy as np
from PIL import Image

import gen_pixel_castle as pc
from gen_pixel_castle import Body, box, brick, piece, render

pc.PAL.update({
    "kP": (182, 138, 88), "kQ": (166, 124, 78), "kR": (150, 110, 67), "kS": (194, 151, 99), "kT": (88, 60, 38),
    "jL": (176, 140, 97), "jl": (150, 112, 72), "jM": (122, 86, 54), "jm": (88, 60, 40), "jk": (62, 43, 31),
    "gT": (158, 158, 150), "gt": (128, 129, 124), "gS": (112, 114, 112), "gs": (78, 81, 83), "gm": (84, 98, 78),
})
U0, U1, V0, V1 = 15.5, 18.5, -6, 7      # the deck
W0, W1 = -5, 6                          # the water under it
GAP = (-2, 3)                           # the broken one's gap
BEAM, PILE = 5, 14                      # side beam's depth, how far down the piles go to the water (pixels; gen_pixel_shore.py H)
POST, RAIL = 14, ((5, 7), (11, 13))     # rail posts and the two rails (pixels above the deck)
PILES = (-3.9, -1.7, .5, 2.7, 4.9)
POSTS = (-5.8, -3.9, -1.7, .5, 2.7, 4.9, 6.8)


def deck(f, u, v, z, s, h):
    if f != "+z":
        return np.where(np.mod(s, 4) == 3, "jk", "jM" if pc.lit(f) else "jm")
    i, j = np.floor(16 * u + 1e-6).astype(int), np.floor(16 * v + 1e-6).astype(int)
    n = np.floor_divide(j, 5)
    tone = np.array(["kP", "kQ", "kP", "kR", "kS", "kQ"])[np.mod(n * 7 + n * n * 3, 6)]
    grain = np.mod(i * 3 + n * 11, 29) < 4
    tone = np.where(grain & (np.mod(j, 5) == 2), "kR", tone)
    nail = (np.mod(j, 5) == 1) & ((i == 16 * U0 + 5) | (i == 16 * U1 - 6))
    return np.where(np.mod(j, 5) == 4, "kT", np.where(nail, "kT", tone))


def curb(f, u, v, z, s, h):
    if f == "+z":
        return np.full(u.shape, "jL")
    return np.full(u.shape, "jl" if pc.lit(f) else "jM")


def beam(f, u, v, z, s, h):
    if f == "+z":
        return np.full(u.shape, "jl")
    a, b = ("jl", "jM") if pc.lit(f) else ("jM", "jm")
    return np.where((h == -BEAM) | (np.mod(s * 5 + h * 3, 23) == 0), b, a)


def pile(f, u, v, z, s, h):
    wet = h < -PILE + 4
    return np.where(wet, "jk", "jM" if pc.lit(f) else "jm")


def rail(f, u, v, z, s, h):
    return np.full(u.shape, "jL" if f == "+z" else "jl" if pc.lit(f) else "jM")


def stone(f, u, v, z, s, h):
    if f == "+z":
        i = np.floor(16 * u + 1e-6).astype(int)
        return np.where(np.mod(i, 12) == 11, "gt", "gT")
    k = brick(s, h, "gS", "gs", w=8, rows=4)
    return np.where(h < -PILE + 4, "gm", k)


def spans(broken):
    return ((V0, GAP[0]), (GAP[1], V1)) if broken else ((V0, V1),)


def standing(v, broken):
    return any(a <= v <= b for a, b in spans(broken))


def flat_bodies(broken):
    """the deck"""
    out = []
    for a, b in spans(broken):
        lo, hi = max(a, V0 + .35), min(b, V1 - .35)
        if broken:                       # planks run out raggedly toward the gap, a strip across the width at a time
            for k in range(6):
                rag = (.1, .55, .25, .75, .35, .0)[k]
                x0, x1 = U0 + k * .5, U0 + (k + 1) * .5
                out.append(Body(box(x0, x1, lo + (rag if a != V0 else 0), hi - (rag if b != V1 else 0), -3, 0), deck))
        else:
            out.append(Body(box(U0, U1, lo, hi, -3, 0), deck))
        for x in (U0, U1 - .16):
            out.append(Body(box(x, x + .16, lo + (.4 if a != V0 else 0), hi - (.4 if b != V1 else 0), 0, 2), curb))
    for v0, v1 in ((V0, V0 + .35), (V1 - .35, V1)):         # a stone sill at each end, level with the road
        out.append(Body(box(U0 - .1, U1 + .1, v0, v1, -1, 0), stone))
    return out


def under_bodies(broken):
    """what carries the deck on its near side"""
    out = []
    for a, b in spans(broken):
        out.append(Body(box(U1 - .2, U1, max(a, W0), min(b, W1), -BEAM, 0), beam))
    out.append(Body(box(U1 - .3, U1 + .05, W0, W0 + .7, -PILE, -BEAM), stone))      # the far bank's masonry
    for v in PILES:
        top = 0 if standing(v, broken) else -7 + int(4 * v) % 4                    # snapped off short in the gap
        out.append(Body(box(U1 - .22, U1 + .02, v - .12, v + .12, -PILE, min(top, -BEAM) if top == 0 else top), pile))
        if top == 0:                                                               # the cap beam's end
            out.append(Body(box(U1 - .1, U1 + .16, v - .16, v + .16, -BEAM - 3, -BEAM + 1), curb))
    return out


def rails(u, broken):
    out = []
    for v in POSTS:
        if standing(v, broken):
            end = v in (POSTS[0], POSTS[-1])
            r, top = (.13, POST + 4) if end else (.08, POST)
            out.append(Body(box(u - r, u + r, v - r, v + r, 0, top), rail))
    for a, b in spans(broken):
        lo, hi = max(a, POSTS[0]), min(b, POSTS[-1])
        for k, (z0, z1) in enumerate(RAIL):
            cut = .3 + .5 * k
            out.append(Body(box(u - .04, u + .04, lo + (cut if a != V0 else 0), hi - (cut if b != V1 else 0), z0, z1), rail))
    return out


def canvas():
    """the canvas both the deck and what carries it are drawn on: bounds, the ground point under each pixel, and the
    height and v of the bridge's near side plane there"""
    x0, x1 = int(16 * (U0 - V1)) - 8, int(16 * (U1 - V0)) + 10
    y0, y1 = int(8 * (U0 + V0)) - 28, int(8 * (U1 + V1)) + 8
    X, Y = np.meshgrid(np.arange(x0, x1) + .5, np.arange(y0, y1) + .5)
    gu, gv = X / 32 + Y / 16, Y / 16 - X / 32
    z = (U1 - gu) * 16
    return (x0, y0, x1, y1), gu, gv, z, gv + z / 16


def flat(broken):
    bounds, gu, gv, z, v = canvas()
    a, _, o = render(flat_bodies(broken), bounds=bounds)
    side = gu > U1 + 1 / 32
    under = side & (gv < W1) & (v > W0) & (z < 0)
    if broken:
        under &= (v < GAP[0] - .2) | (v > GAP[1] + .2)
    for depth, alpha in ((PILE + 7, 70), (PILE, 150)):     # the gloom under the deck, its shadow on the water beyond
        a[under & (z > -depth)] = (8, 18, 30, alpha)
    for p in PILES:                                        # light ripples where the piles enter the water
        a[side & (gv < W1) & (np.abs(v - p) < .36) & (np.abs(z + PILE) < 1.3)] = (150, 184, 196, 170)
    return piece(a, np.zeros(a.shape[:2], int), o, 0, (16 * (17.5 - .5), 8 * (17.5 + .5)))


def rows(bodies, u, clip=False):
    """tile row -> (picture, pivot at the centre of small tile (u, V0 + row))"""
    bounds, gu, gv, _, v = canvas()
    a, own, o = render(bodies, along=lambda u, v: np.clip(np.floor(v + 1e-6), V0, V1 - 1) - V0, bounds=bounds)
    if clip:                                               # the near bank stands in front of what is below the deck
        own[(gu > U1 + 3 / 16) & (gv >= W1) & (v < V1 - .5)] = -1
    out = {}
    for k in range(V1 - V0):
        p = piece(a, own, o, k, (16 * (u - V0 - k), 8 * (u + V0 + k + 1)))
        if p:
            out[k] = p
    return out


def sides(broken):
    return (("far", 15, rows(rails(U0 + .08, broken), 15)),
            ("near", 18, rows(under_bodies(broken) + rails(U1, broken), 18, clip=True)))


def kit():
    out = {}
    for broken in (False, True):
        name = "changban_bridge" + ("_broken" if broken else "")
        out[name] = (*flat(broken), "ground")
        for side, _, pieces in sides(broken):
            for k, (im, pv) in pieces.items():
                out["%s_%s_%02d" % (name, side, k)] = (im, pv, "object")
    return out


def objects(broken):
    """the map's objects for the bridge"""
    name = "changban_bridge" + ("_broken" if broken else "")
    return [[name, 17, 0]] + [["%s_%s_%02d" % (name, side, k), u, V0 + k]
                               for side, u, pieces in sides(broken) for k in pieces]


def write():
    tiles = Path(__file__).resolve().parents[1] / "tiles"
    man = json.loads((tiles / "tiles.json").read_text())
    for old in [n for n in man["sprites"] if n.startswith("changban_bridge")]:
        (tiles / f"{old}.png").unlink(missing_ok=True)
        del man["sprites"][old]
    for name, (im, pv, layer) in kit().items():
        im.save(tiles / f"{name}.png")
        man["sprites"][name] = dict(file=f"tiles/{name}.png", size=list(im.size), pivot=list(pv), layer=layer, scale="scene",
                                    shadow=False, made="pixel art drawn on the small-tile grid (gen_pixel_changban_bridge.py)")
    (tiles / "tiles.json").write_text(json.dumps(man, ensure_ascii=False, indent=1) + "\n")


def preview(path):
    k = kit()
    sheet = Image.new("RGBA", (330, 420), (60, 92, 128, 255))
    for row, broken in enumerate((False, True)):
        for name, u, v in objects(broken):
            im, pv, _ = k[name]
            sheet.alpha_composite(im, (int(16 * (u - v)) - pv[0] - 130, int(8 * (u + v + 1)) - pv[1] - 40 + 205 * row))
    sheet.resize((sheet.width * 4, sheet.height * 4), Image.NEAREST).save(path)


if __name__ == "__main__":
    if sys.argv[1:] == ["--write"]:
        write()
    elif sys.argv[1:2] == ["--preview"]:
        preview(sys.argv[2])
    else:
        print(__doc__)
