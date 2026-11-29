#!/usr/bin/env python3
"""Bakes the pictures of an ink-map show (a story scene's map unrolled over the screen, e.g. 융중대) from its
show.json, in the chronicle map's style (갈필 계단, see chronicle_map_drafts.py):

  python3 -I tools/ui/inkmap_bake.py <dem dir> <natural earth dir> assets/graphics/inkmap/longzhong

writes into the show's folder
  map.png             the land, ink colour with the light as alpha, the sea and rivers left empty
  region_<id>.png     a region's wash: the ink's density as alpha, ragged like a dry brush, and as its grey when the
                      wash reaches each dot (dark where it starts, the region's From, to light at its far edge)
  dab.png             the soft round brush the strokes are laid with
The dem and natural earth folders are as chronicle_map_drafts.py says.
"""
import json
import math
import os
import sys

import numpy as np
from PIL import Image, ImageDraw, ImageFilter

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import chronicle_map_drafts as m  # noqa: E402

W = 1600


def save(path, rgba):
    Image.fromarray(np.clip(rgba, 0, 255).astype(np.uint8), "RGBA").save(path)


def main():
    demdir, ne, out = sys.argv[1:4]
    show = json.load(open(os.path.join(out, "show.json")))
    m.LON0, m.LON1, m.LAT0, m.LAT1 = show["Lon0"], show["Lon1"], show["Lat0"], show["Lat1"]
    x0, y0 = m.merc(m.LON0, m.LAT1)
    x1, y1 = m.merc(m.LON1, m.LAT0)
    h = int(round(W * (y1 - y0) / (x1 - x0)))
    e, place = m.crop(m.dem(demdir), W, h)
    riv = m.water(ne, W, h, place, scale=1.8)
    light, dark = m.style(2, e, riv, place, W, h)
    rgba = np.zeros((h, W, 4), np.float32)
    rgba[..., :3] = m.INK[2]
    rgba[..., 3] = light * 255
    accent = dark > light
    rgba[accent, :3] = 0
    rgba[accent, 3] = dark[accent] * 255
    yy, xx = np.mgrid[0:h, 0:W]
    edge = np.minimum.reduce([xx, yy, W - 1 - xx, h - 1 - yy]).astype(np.float32)
    rgba[..., 3] *= np.clip(edge / 50, 0, 1)
    save(os.path.join(out, "map.png"), rgba)

    land = np.clip((m.blur((e > 0).astype(np.float32), 2.0) - .25) / .5, 0, 1) * (1 - riv)
    # every region's border wanders through the same slow warp, and each dot belongs to one region only (the one
    # whose shape covers it most), so neighbours meet along one line instead of overlapping
    wx = (m.noise(W, h, 70, 70) - .5) * 70 + (m.noise(W, h, 20, 80) - .5) * 18
    wy = (m.noise(W, h, 70, 90) - .5) * 70 + (m.noise(W, h, 20, 100) - .5) * 18
    sx = np.clip(xx + wx, 0, W - 1).astype(int)
    sy = np.clip(yy + wy, 0, h - 1).astype(int)
    ids = list(show["Regions"])
    polys = []
    for rid in ids:
        im = Image.new("L", (W, h), 0)
        ImageDraw.Draw(im).polygon([place(*p) for p in show["Regions"][rid]["Poly"]], fill=255)
        polys.append((np.asarray(im.filter(ImageFilter.GaussianBlur(4)), np.float32) / 255)[sy, sx])
    polys = np.stack(polys)
    owner = polys.argmax(0)
    union = polys.max(0)
    rag = m.noise(W, h, 5, 30) * .5 + m.noise(W, h, 18, 40) * .5
    edge_body = np.clip((union - .5 + (rag - .5) * .55) * 6, 0, 1)  # a ragged brush edge where no region is beyond
    for i, rid in enumerate(ids):
        r = show["Regions"][rid]
        poly = polys[i]
        body = edge_body * (owner == i)
        dry = m.noise(W, h, 2, 50 + i)  # the dry brush leaves streaks of paper
        dens = body * land * (0.75 + 0.25 * dry)
        fx, fy = place(*r["From"])
        d = np.hypot(xx - fx, yy - fy)
        d = d / max(1, d[poly > .3].max() if (poly > .3).any() else d.max())
        arrive = np.clip(d * .85 + (m.noise(W, h, 45, 60 + i) - .5) * .22 + (m.noise(W, h, 12, 65 + i) - .5) * .05 + .05, 0, 1)
        out_rgba = np.zeros((h, W, 4), np.float32)
        out_rgba[..., :3] = arrive[..., None] * 255
        out_rgba[..., 3] = dens * 255
        save(os.path.join(out, f"region_{rid}.png"), out_rgba)

    s = 64  # the brush: a soft round blob with a ragged rim
    by, bx = np.mgrid[0:s, 0:s].astype(np.float32)
    ang = np.arctan2(by - s / 2, bx - s / 2)
    rim = 0.86 + 0.08 * np.sin(ang * 5) + 0.05 * np.sin(ang * 11 + 1)
    rr = np.hypot(bx - s / 2 + .5, by - s / 2 + .5) / (s / 2) / rim
    a = np.clip((1 - rr) * 3, 0, 1) ** .8
    save(os.path.join(out, "dab.png"), np.dstack([np.full((s, s), 255.0)] * 3 + [a * 255]))


if __name__ == "__main__":
    main()
