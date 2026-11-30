#!/usr/bin/env python3
"""Draft ink-wash maps of the Han lands for the back of the chronicle's detail panel (지난 이야기), five styles, laid
under a game capture of the window so they can be judged where they would sit.

  python3 -I tools/ui/chronicle_map_drafts.py <dem dir> <natural earth dir> <capture.png> <out dir>
  python3 -I tools/ui/chronicle_map_drafts.py --bake <dem dir> <natural earth dir> assets/graphics/ui/chronicle

The game uses style 2 (갈필 계단), baked by --bake into map.png and map.json.

<dem dir> holds terrarium elevation tiles t_<x>_<y>.png at zoom 6 for x 49–54, y 23–27
(https://s3.amazonaws.com/elevation-tiles-prod/terrarium/6/x/y.png); <natural earth dir> holds rivers.json and
lakes.json (ne_10m_rivers_lake_centerlines, ne_10m_lakes geojson). The map is one colour: the sea, rivers and lakes
are left unpainted, the land is a little lighter than the panel, high ground a little darker than the land.
"""
import json
import math
import os
import sys

import numpy as np
from PIL import Image, ImageDraw, ImageFilter

LON0, LON1, LAT0, LAT1 = 104.0, 123.5, 26.5, 41.8  # the stretch of the story, 탁현 to 강릉
Z, TX0, TY0, NX, NY = 6, 49, 23, 6, 5
PANEL = (445, 108, 1185, 742)  # the detail panel in the 1280×850 capture
EVENT = (115.3, 36.9)  # 계교 (界橋), the point the capture shows


def merc(lon, lat):
    n = 2 ** Z * 256
    x = (lon + 180) / 360 * n - TX0 * 256
    y = (1 - math.asinh(math.tan(math.radians(lat))) / math.pi) / 2 * n - TY0 * 256
    return x, y


def dem(path):
    big = np.zeros((NY * 256, NX * 256), np.float32)
    for i in range(NX):
        for j in range(NY):
            a = np.asarray(Image.open(os.path.join(path, f"t_{TX0 + i}_{TY0 + j}.png")).convert("RGB"), np.float32)
            big[j * 256:(j + 1) * 256, i * 256:(i + 1) * 256] = a[..., 0] * 256 + a[..., 1] + a[..., 2] / 256 - 32768
    return big


def crop(a, w, h):
    """The stretch LON0..LAT1 of a mercator mosaic resampled to w×h, and a function placing lon/lat in it."""
    x0, y0 = merc(LON0, LAT1)
    x1, y1 = merc(LON1, LAT0)
    im = Image.fromarray(a).crop((int(x0), int(y0), int(x1), int(y1))).resize((w, h), Image.BICUBIC)

    def place(lon, lat):
        x, y = merc(lon, lat)
        return (x - x0) / (x1 - x0) * w, (y - y0) / (y1 - y0) * h
    return np.asarray(im, np.float32), place


ERA = os.path.join(os.path.dirname(os.path.abspath(__file__)), "era_han.json")


def water(ne, w, h, place, scale=1.0, era=None):
    """Rivers and lakes as a mask: the big rivers wider. era (era_han.json) drops what came after the Han (later
    lakes, reservoirs, the Huai's later way to the Yangtze) and adds what was there then (the Huai's own mouth,
    lakes since gone, marshes drawn as broken water)."""
    era = era or {}
    im = Image.new("L", (w, h), 0)
    d = ImageDraw.Draw(im)
    rivers = json.load(open(os.path.join(ne, "rivers.json")))
    for f in rivers["features"]:
        rank = f["properties"].get("scalerank") or 10
        if rank > 8:
            continue
        g = f["geometry"]
        lines = g["coordinates"] if g["type"] == "MultiLineString" else [g["coordinates"]]
        width = max(1, int(round((4.2 - rank * 0.38) * scale)))
        east = era.get("DropRivers", {}).get(f["properties"].get("name"))
        for line in lines:
            if east is not None and any(x > east for x, _ in line):
                continue
            pts = [place(x, y) for x, y in line]
            if any(-20 < x < w + 20 and -20 < y < h + 20 for x, y in pts):
                d.line(pts, fill=255, width=width, joint="curve")
    for r in era.get("Rivers", {}).values():  # Widen: an estuary opening from Width to that toward its end
        pts = [place(x, y) for x, y in r["Points"]]
        for i in range(len(pts) - 1):
            t = i / max(1, len(pts) - 2)
            wd = r["Width"] + (r.get("Widen", r["Width"]) - r["Width"]) * t
            d.line([pts[i], pts[i + 1]], fill=255, width=max(1, int(round(wd * scale))))
            d.ellipse([pts[i + 1][0] - wd * scale / 2, pts[i + 1][1] - wd * scale / 2, pts[i + 1][0] + wd * scale / 2, pts[i + 1][1] + wd * scale / 2], fill=255)
    lakes = json.load(open(os.path.join(ne, "lakes.json")))
    for f in lakes["features"]:
        name = f["properties"].get("name") or ""
        if name in era.get("DropLakes", []) or any(word in name for word in era.get("DropLakeWords", [])):
            continue
        g = f["geometry"]
        polys = g["coordinates"] if g["type"] == "MultiPolygon" else [g["coordinates"]]
        for poly in polys:
            cx, cy = np.mean([c[0] for c in poly[0]]), np.mean([c[1] for c in poly[0]])
            if any(abs(cx - x) < .08 and abs(cy - y) < .08 for x, y in era.get("DropLakesAt", [])):
                continue
            pts = [place(x, y) for x, y in poly[0]]
            if any(0 < x < w and 0 < y < h for x, y in pts) and len(pts) > 2:
                d.polygon(pts, fill=255)
    mask = np.asarray(im, np.float32) / 255
    for i, poly in enumerate(era.get("Lakes", {}).values()):  # a lake since gone: its shore drawn soft and uneven
        m = Image.new("L", (w, h), 0)
        ImageDraw.Draw(m).polygon([place(x, y) for x, y in poly], fill=255)
        inside = np.asarray(m.filter(ImageFilter.GaussianBlur(5)), np.float32) / 255
        mask = np.maximum(mask, (inside + (noise(w, h, 7, 330 + i) - .5) * .5 > .5).astype(np.float32))
    for i, poly in enumerate(era.get("Marshes", {}).values()):  # standing water in patches among reeds
        m = Image.new("L", (w, h), 0)
        ImageDraw.Draw(m).polygon([place(x, y) for x, y in poly], fill=255)
        inside = np.asarray(m.filter(ImageFilter.GaussianBlur(6)), np.float32) / 255
        patches = (noise(w, h, 9, 300 + i) * .7 + noise(w, h, 3, 310 + i) * .3) > .52
        mask = np.maximum(mask, inside * patches)
    return mask


def era(e, ne, w, h, place, scale=1.0):
    """The land as it lay about 200 AD: the coasts the Yellow River has since built out (Jiangsu, its delta, the
    Bohai's west shore) are sea again, and the rivers and lakes are water() with the era's corrections."""
    with open(ERA) as f:
        han = json.load(f)
    e = e.copy()
    for poly in han.get("Sea", {}).values():
        m = Image.new("L", (w, h), 0)
        ImageDraw.Draw(m).polygon([place(x, y) for x, y in poly], fill=255)
        sea = np.asarray(m.filter(ImageFilter.GaussianBlur(3)), np.float32) / 255
        rag = noise(w, h, 6, 320) * .3
        e = np.where(sea + rag > .65, np.minimum(e, -5), e)
    return e, water(ne, w, h, place, scale, han)


def noise(w, h, scale, seed):
    """Smooth value noise in 0..1."""
    rng = np.random.default_rng(seed)
    small = rng.random((h // scale + 2, w // scale + 2)).astype(np.float32)
    return np.asarray(Image.fromarray(small).resize((w, h), Image.BICUBIC), np.float32).clip(0, 1)


def blur(a, r):
    lo, hi = float(a.min()), float(a.max())
    im = Image.fromarray(((a - lo) / max(1e-6, hi - lo) * 255).astype(np.uint8)).filter(ImageFilter.GaussianBlur(r))
    return np.asarray(im, np.float32) / 255 * (hi - lo) + lo


def hillshade(e, az=315, alt=45):
    gy, gx = np.gradient(e)
    slope = np.arctan(np.hypot(gx, gy) / 60)
    aspect = np.arctan2(-gx, gy)
    a, z = math.radians(az), math.radians(90 - alt)
    return (np.cos(z) * np.cos(slope) + np.sin(z) * np.sin(slope) * np.cos(a - aspect)).clip(0, 1)


def style(n, e, riv, place, w, h):
    """The map as (light, dark) amounts 0..1: light lifts the panel toward the ink-paper colour (the land), dark
    pulls it toward black (only the brush accents). The sea and the rivers get neither; high ground gets less light
    than the plains but always more than the sea, so the coast stays readable."""
    land = blur((e > 0).astype(np.float32), 2.0)
    land = np.clip((land - .25) / .5, 0, 1) * (1 - riv)
    hi = (np.clip(e, 0, 3000) / 3000) ** 0.6
    grain = noise(w, h, 3, n) * 0.5 + noise(w, h, 22, n + 9) * 0.5
    dark = np.zeros_like(e)
    if n == 1:  # 담묵 번짐: a soft wash, the high ground a blurred dimmer wash
        light = land * (0.17 + 0.05 * grain) * (1 - 0.6 * blur(hi, 4))
    elif n == 2:  # 갈필 계단: the heights in four ragged bands, the coast a dry brush line
        band = np.floor((hi + (grain - .5) * .15) * 4).clip(0, 3) / 3
        light = land * 0.17 * (1 - 0.55 * band)
        coast = np.abs(blur((e > 0).astype(np.float32), 2.5) - .5) < .12
        dark = coast * (noise(w, h, 2, 5) > .4) * 0.35
    elif n == 3:  # 준법 산세: the land lit from the north-west, the shaded slopes brushed in short strokes
        sh = hillshade(blur(e, 1.0))
        light = land * (0.07 + 0.13 * sh) * (1 - 0.35 * hi)
        strokes = (noise(w, h, 2, 3) > .6) * (1 - sh) * hi
        light = light * (1 - np.clip(strokes * 1.4, 0, .6))
    elif n == 4:  # 여백 윤곽: the land barely there, its coast and banks drawn light, the heights in stipple
        light = land * 0.06
        edge = np.abs(blur((e > 0).astype(np.float32) * (1 - riv), 1.2) - .5) < .28
        light = np.maximum(light, edge * 0.3 * (land > .2))
        rng = np.random.default_rng(4)
        light = np.where((rng.random((h, w)) < hi * .3) & (land > .5), light * 0.2 + .02, light)
    else:  # 비단 고지도: a warm silk ground, the heights dimmed and lit from above, the edges fading out
        sh = hillshade(blur(e, 1.5), alt=55)
        light = land * (0.12 + 0.07 * sh + 0.03 * grain) * (1 - 0.5 * blur(hi, 2))
        yy, xx = np.mgrid[0:h, 0:w]
        fade = np.clip(1.3 - np.hypot((xx - w / 2) / (w / 2), (yy - h / 2) / (h / 2)), 0, 1)
        light = light * fade
    return light, dark


INK = {1: (236, 226, 200), 2: (236, 226, 200), 3: (232, 222, 196), 4: (240, 230, 206), 5: (240, 214, 170)}


def marker(n, img, at):
    """The point of the event, softly: a different mark for each style."""
    x, y = at
    over = Image.new("RGBA", img.size, (0, 0, 0, 0))
    d = ImageDraw.Draw(over)
    if n in (1, 5):  # a soft light
        for r in range(34, 0, -2):
            a = int(70 * (1 - r / 34) ** 1.5)
            d.ellipse([x - r, y - r, x + r, y + r], fill=(255, 214, 130, a))
        d.ellipse([x - 3, y - 3, x + 3, y + 3], fill=(255, 226, 160, 220))
    elif n == 2:  # rings like a stone dropped in water
        for r, a in ((8, 200), (16, 120), (26, 60)):
            d.ellipse([x - r, y - r, x + r, y + r], outline=(240, 200, 120, a), width=2)
    elif n == 3:  # a small red seal mark
        d.rectangle([x - 5, y - 5, x + 5, y + 5], fill=(190, 46, 32, 220))
        for r in range(26, 6, -2):
            d.ellipse([x - r, y - r, x + r, y + r], fill=(200, 60, 40, int(30 * (1 - r / 26))))
    else:  # a brush circle drawn round it
        for k in range(3):
            r = 15 + k
            d.arc([x - r, y - r - k, x + r, y + r - k], 200 + k * 20, 520 - k * 10, fill=(240, 204, 130, 150 - k * 40), width=2)
        d.ellipse([x - 2, y - 2, x + 2, y + 2], fill=(240, 214, 150, 230))
    return Image.alpha_composite(img, over)


def main():
    if sys.argv[1] == "--bake":  # --bake <dem dir> <natural earth dir> <out dir>
        bake(*sys.argv[2:5])
        return
    demdir, ne, capture, out = sys.argv[1:5]
    os.makedirs(out, exist_ok=True)
    cap = Image.open(capture).convert("RGBA")
    w, h = PANEL[2] - PANEL[0], PANEL[3] - PANEL[1]
    e, place = crop(dem(demdir), w, h)
    e, riv = era(e, ne, w, h, place)
    base = np.asarray(cap.crop(PANEL), np.float32)[..., :3]
    keep = np.zeros((h, w), bool)  # the panel's words and portraits stay as they are drawn
    lum = base.mean(-1)
    keep |= lum > 120
    keep[int(380 - PANEL[1]):int(450 - PANEL[1]), int(460 - PANEL[0]):int(870 - PANEL[0])] = True
    for n in range(1, 6):
        light, dark = style(n, e, riv, place, w, h)
        ink = np.array(INK[n], np.float32)
        col = base * (1 - light[..., None]) + ink * light[..., None]
        col = col * (1 - dark[..., None])
        col[keep] = base[keep]
        panel = Image.fromarray(col.clip(0, 255).astype(np.uint8)).convert("RGBA")
        panel = marker(n, panel, place(*EVENT))
        shot = cap.copy()
        shot.paste(panel, PANEL[:2])
        # the words go back on top of the mark
        top = np.asarray(shot, np.uint8).copy()
        top[PANEL[1]:PANEL[3], PANEL[0]:PANEL[2]][keep] = np.asarray(cap.crop(PANEL))[keep]
        Image.fromarray(top).save(os.path.join(out, f"map_{n}.png"))
        alone = Image.new("RGBA", (w, h), (44, 30, 24, 255))
        a = np.asarray(alone, np.float32)[..., :3]
        a = a * (1 - light[..., None]) + ink * light[..., None]
        a = a * (1 - dark[..., None])
        marker(n, Image.fromarray(a.clip(0, 255).astype(np.uint8)).convert("RGBA"), place(*EVENT)).save(os.path.join(out, f"map_{n}_alone.png"))



def bake(demdir, ne, out_dir, n=2, w=1110, h=951):
    """Writes the chosen style as the game's map: map.png, the ink colour with the light as its alpha (black where a
    brush accent darkens), and map.json, the stretch it shows (mercator between those longitudes and latitudes)."""
    e, place = crop(dem(demdir), w, h)
    e, riv = era(e, ne, w, h, place)
    light, dark = style(n, e, riv, place, w, h)
    ink = np.array(INK[n], np.float32)
    rgba = np.zeros((h, w, 4), np.float32)
    rgba[..., :3] = ink
    rgba[..., 3] = light * 255
    accent = dark > light
    rgba[accent, :3] = 0
    rgba[accent, 3] = dark[accent] * 255
    yy, xx = np.mgrid[0:h, 0:w]
    edge = np.minimum.reduce([xx, yy, w - 1 - xx, h - 1 - yy]).astype(np.float32)
    rgba[..., 3] *= np.clip(edge / 60, 0, 1) ** 1.5  # the map fades out toward the panel's edges
    Image.fromarray(rgba.clip(0, 255).astype(np.uint8), "RGBA").save(os.path.join(out_dir, "map.png"))
    json.dump({"Lon0": LON0, "Lon1": LON1, "Lat0": LAT0, "Lat1": LAT1}, open(os.path.join(out_dir, "map.json"), "w"))


if __name__ == "__main__":
    main()
