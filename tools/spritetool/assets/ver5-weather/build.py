#!/usr/bin/env python3
"""Build pixel-art weather sprite atlas for ver5.

Outputs:
  - ver5/assets/graphics/effects/weather.png
  - ver5/assets/graphics/effects/weather.json
  - tools/spritetool/assets/ver5-weather/preview.png (4x nearest-neighbor inspection sheet)
"""

from __future__ import annotations

import json
import math
from pathlib import Path
from PIL import Image, ImageDraw

ROOT = Path(__file__).resolve().parents[4]
OUT_DIR = ROOT / "ver5" / "assets" / "graphics" / "effects"
PREVIEW_PATH = Path(__file__).resolve().parent / "preview.png"

BAYER4 = [
    [0, 8, 2, 10],
    [12, 4, 14, 6],
    [3, 11, 1, 9],
    [15, 7, 13, 5],
]


def new_cell(w: int, h: int) -> Image.Image:
    return Image.new("RGBA", (w, h), (0, 0, 0, 0))


def draw_ascii(grid: list[str], palette: dict[str, tuple[int, int, int, int]]) -> Image.Image:
    h = len(grid)
    w = len(grid[0])
    img = new_cell(w, h)
    px = img.load()
    for y, row in enumerate(grid):
        for x, ch in enumerate(row):
            if ch != "." and ch in palette:
                px[x, y] = palette[ch]
    return img


# --- 1. RAIN ---

def make_rain_drop(w: int, h: int, thick: int, variant: int) -> Image.Image:
    """Crisp slanted pixel rain streak (upper-right -> lower-left, ~3:1 slope)."""
    img = new_cell(w, h)
    px = img.load()
    # Color ramp from faint tail to crisp bright tip
    c_tail = (164, 200, 236, 90)
    c_mid = (188, 220, 248, 175)
    c_body = (214, 236, 255, 225)
    c_tip = (242, 250, 255, 255)
    if variant == 1:
        c_tail = (150, 188, 228, 75)
        c_mid = (176, 212, 244, 155)
        c_body = (202, 228, 252, 205)
        c_tip = (232, 246, 255, 240)

    x_top = w - 2 - (1 if thick >= 2 else 0)
    x_bot = 1
    for y in range(h):
        frac = y / max(1, h - 1)
        cx = int(round(x_top + (x_bot - x_top) * frac))
        if frac < 0.22:
            col = c_tail
        elif frac < 0.55:
            col = c_mid
        elif frac < 0.86:
            col = c_body
        else:
            col = c_tip
        if 0 <= cx < w:
            px[cx, y] = col
        if thick >= 2 and frac >= 0.42:
            cx2 = cx + 1
            if 0 <= cx2 < w:
                sub = c_mid if frac < 0.78 else c_body
                px[cx2, y] = sub
        if thick >= 3 and frac >= 0.72 and y < h - 1:
            cx3 = cx - 1
            if 0 <= cx3 < w:
                px[cx3, y] = c_mid
    return img


def make_rain_splash(big: bool = False) -> list[Image.Image]:
    """4-frame isometric 2:1 pixel raindrop splash animation."""
    pal = {
        "w": (240, 250, 255, 235),
        "b": (196, 228, 248, 190),
        "d": (160, 202, 232, 125),
    }
    if not big:
        frames_ascii = [
            # f0: impact dot + tiny side droplets
            [
                "................",
                ".......w........",
                ".....b.w.b......",
                "......bwb.......",
                ".....b.w.b......",
                ".......b........",
                "................",
                "................",
            ],
            # f1: tight 2:1 ring + splash sparks
            [
                ".....b...b......",
                "................",
                ".....bbwbb......",
                "....b.....b.....",
                "....b.....b.....",
                ".....bbbbb......",
                "................",
                "................",
            ],
            # f2: expanding 2:1 pixel ring
            [
                "................",
                ".....ddbbb......",
                "...db.....bd....",
                "..b.........b...",
                "..b.........b...",
                "...db.....bd....",
                ".....bbbbb......",
                "................",
            ],
            # f3: wide broken dotted ring fading out
            [
                ".....d...d......",
                "..d.........d...",
                ".d...........d..",
                "................",
                ".d...........d..",
                "..d.........d...",
                ".....d.d.d......",
                "................",
            ],
        ]
    else:
        frames_ascii = [
            [
                ".........w..........",
                ".......b.w.b........",
                "........bwb.........",
                "......bbwwwbb.......",
                "........bwb.........",
                ".........b..........",
                "....................",
                "....................",
                "....................",
                "....................",
            ],
            [
                "......b.....b.......",
                "....................",
                "......bbwwwbb.......",
                "....bb.......bb.....",
                "...b...........b....",
                "....bb.......bb.....",
                "......bbbbbbb.......",
                "....................",
                "....................",
                "....................",
            ],
            [
                "....................",
                "......ddbbbdd.......",
                "...ddb.......bdd....",
                "..b.............b...",
                ".b...............b..",
                "..b.............b...",
                "...ddb.......bdd....",
                "......bbbbbbb.......",
                "....................",
                "....................",
            ],
            [
                "......d..d..d.......",
                "...d...........d....",
                ".d...............d..",
                "....................",
                "d..................d",
                "....................",
                ".d...............d..",
                "...d...........d....",
                "......d..d..d.......",
                "....................",
            ],
        ]
    return [draw_ascii(g, pal) for g in frames_ascii]


# --- 2. WIND ---

def make_wind_streak(w: int, h: int, double_line: bool) -> list[Image.Image]:
    """3-frame pixel-perfect 2:1 isometric diagonal wind ribbon (lower-left -> upper-right).
    Game mirrors horizontally/vertically for all 4 isometric wind directions without rotation.
    """
    frames = []
    c_hi = (248, 250, 242, 220)
    c_mid = (230, 238, 226, 160)
    c_low = (212, 222, 210, 100)
    for f in range(3):
        img = new_cell(w, h)
        px = img.load()
        phase = f * (math.pi * 2 / 3)
        amp = 1.1 if not double_line else 1.5
        for x in range(w):
            u = x / max(1, w - 1)
            # Broken pixel tail at ends for crisp pixel-art feel
            if (u < 0.14 or u > 0.86) and (x + f) % 2 == 1:
                continue
            # 2:1 diagonal from bottom-left (x=0, y=h-3) to top-right (x=w-1, y=2)
            base_y = (h - 3.5) - (h - 7.0) * u
            y_main = int(round(base_y + math.sin(u * math.pi * 2.0 + phase) * amp))
            if 0.25 < u < 0.75:
                col = c_hi
            elif 0.12 < u < 0.88:
                col = c_mid
            else:
                col = c_low
            if 0 <= y_main < h:
                px[x, y_main] = col
            if double_line:
                if 0.18 < u < 0.82 and (x % 3 != 0):
                    y2 = y_main + 2
                    if 0 <= y2 < h:
                        px[x, y2] = c_low if (u < 0.3 or u > 0.7) else c_mid
                if 0.32 < u < 0.68 and (x % 4 != 0):
                    y0 = y_main - 2
                    if 0 <= y0 < h:
                        px[x, y0] = c_low
        frames.append(img)
    return frames


def make_wind_leaves(kind: str) -> list[Image.Image]:
    """6-frame tumbling 8x8 pixel leaf / straw with 2-tone shading."""
    if kind == "green":
        pal = {
            "h": (176, 206, 108, 255),
            "m": (124, 158, 72, 255),
            "d": (76, 104, 46, 255),
        }
    elif kind == "autumn":
        pal = {
            "h": (232, 184, 96, 255),
            "m": (196, 132, 58, 255),
            "d": (132, 78, 36, 255),
        }
    else:  # straw
        pal = {
            "h": (236, 222, 168, 255),
            "m": (198, 178, 120, 255),
            "d": (140, 122, 76, 255),
        }

    if kind == "straw":
        grids = [
            [
                "........",
                "........",
                "..hhmm..",
                "....mdd.",
                "........",
                "........",
                "........",
                "........",
            ],
            [
                "........",
                ".....h..",
                "....hm..",
                "...md...",
                "..d.....",
                "........",
                "........",
                "........",
            ],
            [
                "........",
                "...h....",
                "...m....",
                "...m....",
                "...d....",
                "........",
                "........",
                "........",
            ],
            [
                "........",
                "..h.....",
                "...hm...",
                "....md..",
                ".....d..",
                "........",
                "........",
                "........",
            ],
            [
                "........",
                "........",
                ".dmmhh..",
                "........",
                "........",
                "........",
                "........",
                "........",
            ],
            [
                "........",
                "........",
                "...hm...",
                "..md....",
                "........",
                "........",
                "........",
                "........",
            ],
        ]
    else:
        grids = [
            # f0: flat horizontal leaf
            [
                "........",
                "........",
                "..hhm...",
                ".dhmmd..",
                "..mdd...",
                "........",
                "........",
                "........",
            ],
            # f1: tilted 30deg
            [
                "........",
                "....hh..",
                "...hmm..",
                "..dmd...",
                "..d.....",
                "........",
                "........",
                "........",
            ],
            # f2: edge-on thin flip
            [
                "........",
                "...h....",
                "...hm...",
                "...md...",
                "...d....",
                "........",
                "........",
                "........",
            ],
            # f3: tilted other way (bright underside)
            [
                "........",
                "..hh....",
                "..mhh...",
                "...dmd..",
                ".....d..",
                "........",
                "........",
                "........",
            ],
            # f4: horizontal flipped
            [
                "........",
                "........",
                "...mhh..",
                "..dmmhd.",
                "...ddm..",
                "........",
                "........",
                "........",
            ],
            # f5: compact mid-tumble
            [
                "........",
                "........",
                "..hm....",
                "..mmd...",
                "...d....",
                "........",
                "........",
                "........",
            ],
        ]
    return [draw_ascii(g, pal) for g in grids]


def make_wind_dust() -> list[Image.Image]:
    pal = {
        "h": (236, 224, 188, 210),
        "m": (204, 188, 150, 155),
    }
    grids = [
        [
            "....",
            ".hm.",
            "....",
            "....",
        ],
        [
            "....",
            ".hh.",
            ".mm.",
            "....",
        ],
        [
            "....",
            "mhm.",
            "....",
            "....",
        ],
    ]
    return [draw_ascii(g, pal) for g in grids]


# --- 3. FOG (dithered pixel-art mist puffs) ---

def make_dithered_fog(w: int, h: int, lobes: list[tuple[float, float, float, float]], variant: int) -> Image.Image:
    """Pixel-art mist puff using ordered Bayer dithering and stepped 3-tone alpha."""
    img = new_cell(w, h)
    px = img.load()
    # Stepped pixel-art fog palette (no muddy continuous alpha gradient)
    c_core = (224, 234, 230, 195)
    c_mid = (208, 220, 216, 140)
    c_edge = (192, 206, 202, 85)
    for y in range(h):
        for x in range(w):
            v = 0.0
            for lx, ly, rx, ry in lobes:
                d = math.hypot((x + 0.5 - lx) / rx, (y + 0.5 - ly) / ry)
                if d < 1.0:
                    k = 1.0 - d
                    if k > v:
                        v = k
            if v <= 0.04:
                continue
            bayer = (BAYER4[(y + variant) & 3][(x + variant * 2) & 3] + 0.5) / 16.0
            if v > 0.62:
                px[x, y] = c_core
            elif v > 0.36:
                px[x, y] = c_core if bayer < (v - 0.36) / 0.26 else c_mid
            elif v > 0.16:
                px[x, y] = c_mid if bayer < (v - 0.16) / 0.20 else c_edge
            else:
                if bayer < v / 0.16:
                    px[x, y] = c_edge
    return img


def make_fog_sprites() -> dict[str, tuple[list[Image.Image], tuple[float, float]]]:
    wisps = [
        make_dithered_fog(32, 16, [(16, 8, 14, 5.5), (10, 9, 8, 4), (23, 7, 7, 3.5)], 0),
        make_dithered_fog(32, 16, [(16, 8, 13, 5), (9, 7, 7, 3.5), (22, 9, 8, 4)], 1),
    ]
    clouds = [
        make_dithered_fog(48, 24, [(24, 13, 18, 8.5), (14, 14, 11, 6.5), (34, 14, 11, 6.5), (22, 8, 10, 5.5)], 0),
        make_dithered_fog(48, 24, [(24, 13, 17, 8), (13, 12, 10, 6), (35, 13, 10, 6.5), (27, 8, 11, 5.5)], 1),
        make_dithered_fog(48, 24, [(23, 13, 19, 8), (12, 14, 10, 5.5), (36, 12, 9, 5.5), (20, 9, 9, 5)], 2),
    ]
    bands = [
        make_dithered_fog(64, 20, [(32, 11, 28, 7), (18, 12, 16, 5.5), (46, 10, 16, 5.5)], 0),
        make_dithered_fog(64, 20, [(32, 10, 29, 6.5), (16, 10, 15, 5), (48, 12, 14, 5.5)], 1),
    ]
    return {
        "fog_wisp": (wisps, (16, 8)),
        "fog_cloud": (clouds, (24, 12)),
        "fog_band": (bands, (32, 10)),
    }


# --- 4. SNOW ---

def make_snow_sprites() -> dict[str, tuple[list[Image.Image], tuple[float, float]]]:
    pal = {
        "w": (250, 253, 255, 255),
        "b": (208, 228, 252, 225),
        "d": (176, 206, 242, 155),
    }
    dots = [
        draw_ascii([
            "....",
            ".w..",
            "....",
            "....",
        ], pal),
        draw_ascii([
            "....",
            ".wb.",
            ".bd.",
            "....",
        ], pal),
    ]
    crosses = [
        draw_ascii([
            "......",
            "..b...",
            ".bwb..",
            "..b...",
            "......",
            "......",
        ], pal),
        draw_ascii([
            "......",
            "..w...",
            ".www..",
            "..w...",
            "......",
            "......",
        ], pal),
        draw_ascii([
            "......",
            ".d.d..",
            "..w...",
            ".d.d..",
            "......",
            "......",
        ], pal),
    ]
    crystals = [
        draw_ascii([
            "....b....",
            ".d..w..d.",
            "..b.w.b..",
            "...www...",
            "bwwwwwwwb",
            "...www...",
            "..b.w.b..",
            ".d..w..d.",
            "....b....",
        ], pal),
        draw_ascii([
            "....d....",
            "..b.b.b..",
            ".b..w..b.",
            "..bwwwb..",
            "d.wwwww.d",
            "..bwwwb..",
            ".b..w..b.",
            "..b.b.b..",
            "....d....",
        ], pal),
        draw_ascii([
            ".........",
            "..d.b.d..",
            "...bwb...",
            ".d.www.d.",
            ".bwwwwwb.",
            ".d.www.d.",
            "...bwb...",
            "..d.b.d..",
            ".........",
        ], pal),
    ]
    return {
        "snow_dot": (dots, (2, 2)),
        "snow_cross": (crosses, (3, 3)),
        "snow_crystal": (crystals, (4, 4)),
    }


def build_atlas() -> None:
    sprites: dict[str, tuple[list[Image.Image], tuple[float, float]]] = {
        "rain_drop_s": ([make_rain_drop(6, 14, 1, 0), make_rain_drop(6, 14, 1, 1)], (2, 13)),
        "rain_drop_m": ([make_rain_drop(8, 20, 2, 0), make_rain_drop(8, 20, 2, 1)], (2, 19)),
        "rain_drop_l": ([make_rain_drop(10, 26, 3, 0), make_rain_drop(10, 26, 3, 1)], (2, 25)),
        "rain_splash": (make_rain_splash(False), (8, 4)),
        "rain_splash_big": (make_rain_splash(True), (10, 5)),
        "wind_streak_s": (make_wind_streak(28, 18, False), (14, 9)),
        "wind_streak_l": (make_wind_streak(44, 26, True), (22, 13)),
        "wind_leaf_green": (make_wind_leaves("green"), (4, 4)),
        "wind_leaf_autumn": (make_wind_leaves("autumn"), (4, 4)),
        "wind_straw": (make_wind_leaves("straw"), (4, 4)),
        "wind_dust": (make_wind_dust(), (2, 2)),
    }
    sprites.update(make_fog_sprites())
    sprites.update(make_snow_sprites())

    # Pack each sprite on its own row with 1px transparent padding
    pad = 2
    max_w = 0
    total_h = pad
    for frames, _ in sprites.values():
        row_w = pad + sum(im.width + pad for im in frames)
        row_h = max(im.height for im in frames)
        max_w = max(max_w, row_w)
        total_h += row_h + pad

    sheet = Image.new("RGBA", (max_w, total_h), (0, 0, 0, 0))
    index: dict[str, dict] = {}
    y = pad
    for name, (frames, anchor) in sprites.items():
        x = pad
        row_h = max(im.height for im in frames)
        rects = []
        for im in frames:
            sheet.paste(im, (x, y))
            rects.append([x, y, im.width, im.height])
            x += im.width + pad
        index[name] = {
            "Anchor": [anchor[0], anchor[1]],
            "Frames": rects,
        }
        y += row_h + pad

    OUT_DIR.mkdir(parents=True, exist_ok=True)
    sheet_path = OUT_DIR / "weather.png"
    json_path = OUT_DIR / "weather.json"
    sheet.save(sheet_path)
    json_path.write_text(json.dumps(index, indent=2) + "\n", encoding="utf-8")

    # Build 4x nearest-neighbor inspection preview on dark slate background with cell outlines
    scale = 4
    bg = Image.new("RGBA", (sheet.width * scale, sheet.height * scale), (28, 36, 46, 255))
    draw = ImageDraw.Draw(bg)
    for name, entry in index.items():
        ax, ay = entry["Anchor"]
        for rx, ry, rw, rh in entry["Frames"]:
            draw.rectangle(
                [rx * scale - 1, ry * scale - 1, (rx + rw) * scale, (ry + rh) * scale],
                outline=(64, 80, 98, 255),
            )
            # Mark anchor crosshair
            px = int((rx + ax) * scale)
            py = int((ry + ay) * scale)
            draw.point((px, py), fill=(255, 110, 110, 255))
    up = sheet.resize((sheet.width * scale, sheet.height * scale), Image.Resampling.NEAREST)
    bg.alpha_composite(up)
    bg.save(PREVIEW_PATH)
    print(f"Wrote {sheet_path} ({sheet.width}x{sheet.height}), {json_path}, and {PREVIEW_PATH}")


if __name__ == "__main__":
    build_atlas()
