#!/usr/bin/env python3
"""Bakes the shared base map and per-show overlays of ink-map shows (e.g. act1, act2, longzhong) in the chronicle
map's style (갈필 계단, see chronicle_map_drafts.py):

  python3 -I tools/ui/inkmap_bake.py --base <dem dir> <natural earth dir> assets/graphics/inkmap
  python3 -I tools/ui/inkmap_bake.py <dem dir> <natural earth dir> assets/graphics/inkmap/longzhong

--base writes the single shared base map used by every ink-map show and the chronicle panel:
  map.png             the land, ink colour with the light as alpha, the sea and rivers left empty (no edge fade)
  map.json            the mercator bounds (Lon0, Lon1, Lat0, Lat1) of map.png

Per-show invocation writes into the show's folder:
  region_<id>.png     a region's wash: the ink's density as alpha, ragged like a dry brush, and as its grey when the
                      wash reaches each dot (dark where it starts, the region's From, to light at its far edge); a region
                      with Soft is a veil instead: everything outside its Poly, the edge blurred Soft px wide
  dab.png             the soft round brush the strokes are laid with
  swords.png          crossed swords for the clashes, when the show has any (from tools/ui/art/clash_swords.png)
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
BASE_W = 2400
BASE_BOUNDS = {"Lon0": 98.5, "Lon1": 127.5, "Lat0": 23.0, "Lat1": 42.5}


def bake_base(demdir, ne, out):
    """Bake the single shared base map (map.png + map.json) covering all shows and the chronicle panel."""
    m.LON0, m.LON1, m.LAT0, m.LAT1 = BASE_BOUNDS["Lon0"], BASE_BOUNDS["Lon1"], BASE_BOUNDS["Lat0"], BASE_BOUNDS["Lat1"]
    x0, y0 = m.merc(m.LON0, m.LAT1)
    x1, y1 = m.merc(m.LON1, m.LAT0)
    h = int(round(BASE_W * (y1 - y0) / (x1 - x0)))
    e, place = m.crop(m.dem(demdir), BASE_W, h)
    e, riv = m.era(e, ne, BASE_W, h, place, scale=2.2)
    light, dark = m.style(2, e, riv, place, BASE_W, h)
    rgba = np.zeros((h, BASE_W, 4), np.float32)
    rgba[..., :3] = m.INK[2]
    rgba[..., 3] = light * 255
    accent = dark > light
    rgba[accent, :3] = 0
    rgba[accent, 3] = dark[accent] * 255
    os.makedirs(out, exist_ok=True)
    save(os.path.join(out, "map.png"), rgba)
    with open(os.path.join(out, "map.json"), "w") as f:
        json.dump(BASE_BOUNDS, f)
    print(f"baked base map {BASE_W}x{h} -> {out}/map.png")


def save(path, rgba):
    Image.fromarray(np.clip(rgba, 0, 255).astype(np.uint8), "RGBA").save(path)


def swords(path, n=192):
    """The crossed swords of a clash, from the painting tools/ui/art/clash_swords.png (codex image, flat magenta):
    the magenta keyed out and its fringe cleaned, a thin dark rim added so it stands on ink, shrunk to n px."""
    src = np.asarray(Image.open(os.path.join(os.path.dirname(os.path.abspath(__file__)), "art", "clash_swords.png")).convert("RGB"), np.float32)
    r, g, b = src[..., 0], src[..., 1], src[..., 2]
    key = np.clip(((np.minimum(r, b) - g) - 60) / 90, 0, 1)  # how magenta a dot is
    alpha = 1 - key
    rgb = src.copy()
    spill = np.minimum(r, b) - g  # pull the magenta out of the soft edge
    rgb[..., 0] -= np.clip(spill, 0, None) * key * .9
    rgb[..., 2] -= np.clip(spill, 0, None) * key * .9
    a8 = Image.fromarray((alpha * 255).astype(np.uint8))
    rim = np.asarray(a8.filter(ImageFilter.MaxFilter(9)).filter(ImageFilter.GaussianBlur(2)), np.float32) / 255
    out = np.zeros(src.shape[:2] + (4,), np.float32)
    out[..., :3] = np.array([22, 12, 8], np.float32) * (1 - alpha[..., None]) + rgb * alpha[..., None]
    out[..., 3] = np.maximum(alpha, rim * .85) * 255
    Image.fromarray(out.clip(0, 255).astype(np.uint8), "RGBA").resize((n, n), Image.LANCZOS).save(path)


def main():
    if sys.argv[1] == "--base":
        bake_base(*sys.argv[2:5])
        return
    demdir, ne, out = sys.argv[1:4]
    show = json.load(open(os.path.join(out, "show.json")))
    m.LON0, m.LON1, m.LAT0, m.LAT1 = show["Lon0"], show["Lon1"], show["Lat0"], show["Lat1"]
    x0, y0 = m.merc(m.LON0, m.LAT1)
    x1, y1 = m.merc(m.LON1, m.LAT0)
    h = int(round(W * (y1 - y0) / (x1 - x0)))
    e, place = m.crop(m.dem(demdir), W, h)
    e, riv = m.era(e, ne, W, h, place, scale=1.8)
    yy, xx = np.mgrid[0:h, 0:W]

    land = np.clip((m.blur((e > 0).astype(np.float32), 2.0) - .25) / .5, 0, 1) * (1 - riv)
    # every region's border wanders through the same slow warp, and each dot belongs to one region only (the one
    # whose shape covers it most), so neighbours meet along one line instead of overlapping
    wx = (m.noise(W, h, 70, 70) - .5) * 70 + (m.noise(W, h, 20, 80) - .5) * 18
    wy = (m.noise(W, h, 70, 90) - .5) * 70 + (m.noise(W, h, 20, 100) - .5) * 18
    sx = np.clip(xx + wx, 0, W - 1).astype(int)
    sy = np.clip(yy + wy, 0, h - 1).astype(int)
    rag = m.noise(W, h, 5, 30) * .5 + m.noise(W, h, 18, 40) * .5
    regions = show["Regions"]
    for rid, r in regions.items():  # a veil: the land beyond Poly fogged over, its edge blurred Soft px wide
        if r.get("Soft"):
            im = Image.new("L", (W, h), 0)
            ImageDraw.Draw(im).polygon([place(*p) for p in r["Poly"]], fill=255)
            inside = np.asarray(im.filter(ImageFilter.GaussianBlur(r["Soft"])), np.float32) / 255
            out_rgba = np.zeros((h, W, 4), np.float32)  # arrive 0: the whole veil comes at once, under the map's opening
            out_rgba[..., 3] = np.clip((1 - inside) * 1.4, 0, 1) * 255
            save(os.path.join(out, f"region_{rid}.png"), out_rgba)
    for layer in sorted({r.get("Layer", 0) for r in regions.values() if not r.get("Soft")}):
        ids = [rid for rid in regions if regions[rid].get("Layer", 0) == layer and not regions[rid].get("Soft")]
        polys = []
        for rid in ids:
            im = Image.new("L", (W, h), 0)
            ImageDraw.Draw(im).polygon([place(*p) for p in regions[rid]["Poly"]], fill=255)
            polys.append((np.asarray(im.filter(ImageFilter.GaussianBlur(4)), np.float32) / 255)[sy, sx])
        polys = np.stack(polys)
        owner = polys.argmax(0)
        edge_body = np.clip((polys.max(0) - .5 + (rag - .5) * .55) * 6, 0, 1)  # a ragged brush edge where no region is beyond
        for i, rid in enumerate(ids):
            r = regions[rid]
            poly = polys[i]
            body = edge_body * (owner == i)
            seed = sum(map(ord, rid))
            dry = m.noise(W, h, 2, 50 + seed)  # the dry brush leaves streaks of paper
            dens = body * land * (0.75 + 0.25 * dry)
            fx, fy = place(*r["From"])
            d = np.hypot(xx - fx, yy - fy)
            d = d / max(1, d[poly > .3].max() if (poly > .3).any() else d.max())
            arrive = np.clip(d * .85 + (m.noise(W, h, 45, 60 + seed) - .5) * .22 + (m.noise(W, h, 12, 65 + seed) - .5) * .05 + .05, 0, 1)
            out_rgba = np.zeros((h, W, 4), np.float32)
            out_rgba[..., :3] = arrive[..., None] * 255
            out_rgba[..., 3] = dens * 255
            save(os.path.join(out, f"region_{rid}.png"), out_rgba)

    if show.get("Clashes"):
        swords(os.path.join(out, "swords.png"))

    s = 64  # the brush: a soft round blob with a ragged rim
    by, bx = np.mgrid[0:s, 0:s].astype(np.float32)
    ang = np.arctan2(by - s / 2, bx - s / 2)
    rim = 0.86 + 0.08 * np.sin(ang * 5) + 0.05 * np.sin(ang * 11 + 1)
    rr = np.hypot(bx - s / 2 + .5, by - s / 2 + .5) / (s / 2) / rim
    a = np.clip((1 - rr) * 3, 0, 1) ** .8
    save(os.path.join(out, "dab.png"), np.dstack([np.full((s, s), 255.0)] * 3 + [a * 255]))


if __name__ == "__main__":
    main()
