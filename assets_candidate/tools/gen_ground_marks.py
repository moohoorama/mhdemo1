#!/usr/bin/env python3
"""Marks a critical spell leaves on the battle map's ground for a few rounds (docs/logic-combat.md):

  charred_<v>  under 불씨 (fire): charred spots blurred into a soft dark patch, a dull red middle, a few live coals
  wet_<v>      물웅덩이 (water): two to four uneven damp patches, as after rain, with a streak or two of sky
  rubble_<v>   돌무더기 (earth): seven to ten small stones on darker soil that fades into whatever lies under them

Five of each, one per cell, picked by the cell. They are drawn at map pixels (a cell is a 32 x 16 diamond) with the
tileset's colours and doubled, so their dots are the tileset's size on the canvas. Every blur is twice as wide as it
is tall, like the map's ground. The pivot is the cell's centre.

  python3 assets_candidate/tools/gen_ground_marks.py   -> assets_candidate/tiles/{charred,wet,rubble}_*.png and tiles.json entries
then python3 ver5/tools/build_extra.py packs them into the game's extra sheet.
"""
import json
import math
import random
from pathlib import Path

from PIL import Image, ImageFilter

ROOT = Path(__file__).resolve().parents[2]
CAND = ROOT / 'assets_candidate'
VARIANTS = 5
W, H = 32, 16
OUTLINE = (20, 16, 18, 255)
ROCK = [(62, 56, 52), (102, 93, 84), (141, 130, 120), (176, 166, 152)]  # the map rocks' shades
SOIL = [(150, 124, 84), (138, 112, 76)]  # a little darker than the wasteland
WET = (40, 62, 74)
SKY = (170, 205, 210)
SOOT = (40, 30, 26)
COALS = [(255, 150, 40, 255), (255, 200, 80, 255), (230, 90, 30, 255)]


def inside(x, y, w=W, h=H, k=1.0):
    return abs(x + .5 - w / 2) / (w / 2 * k) + abs(y + .5 - h / 2) / (h / 2 * k) <= 1


def blur21(mask, radius):
    """A Gaussian blur twice as wide as it is tall: stretch the mask tall, blur, squash it back."""
    w, h = mask.size
    return mask.resize((w, h * 2), Image.NEAREST).filter(ImageFilter.GaussianBlur(radius)).resize((w, h), Image.BILINEAR)


def charred(seed):
    rnd = random.Random(seed)
    spots = Image.new('L', (W, H))
    sp = spots.load()
    hot = []
    for _ in range(rnd.randint(4, 6)):
        x, y = rnd.randrange(6, 26), rnd.randrange(4, 12)
        if inside(x, y, k=.8):
            hot.append((x, y))
            for dx in range(-rnd.randint(1, 2), rnd.randint(1, 3)):
                if 0 <= x + dx < W:
                    sp[x + dx, y] = 255
    char, glow = blur21(spots, 2.8).load(), blur21(spots, 1.2).load()
    im = Image.new('RGBA', (W, H))
    px = im.load()
    for y in range(H):
        for x in range(W):
            if not inside(x, y):
                continue
            a = min(210, int(char[x, y] * 3.4))
            if a > 10:
                px[x, y] = SOOT + (a,)
            g = glow[x, y] / 255
            if g > .25:  # the hot middle: soot warming to a dull red
                px[x, y] = (int(90 + 90 * g), int(40 + 30 * g), 24, max(px[x, y][3], int(120 + 100 * g)))
    for x, y in rnd.sample(hot, min(len(hot), 3)):
        px[x, y] = rnd.choice(COALS)
    return im


def wet(seed, variant=0):
    """Native 64x32 pixel-art water puddle with 5 distinct layout archetypes (variant 0..4)
    so adjacent wet tiles look organic rather than repetitive."""
    W2, H2 = W * 2, H * 2
    rnd = random.Random(seed)
    blobs = []
    # 5 distinct puddle archetypes
    v = variant % 5
    if v == 0:
        # Diagonal elongated pool (NW -> SE) + 1 tiny droplet NE
        blobs = [
            (23, 13, 9.2, 4.4), (32, 16, 10.5, 4.8), (41, 19, 8.2, 3.9),
            (43, 9, 4.5, 2.2),
        ]
    elif v == 1:
        # Twin puddles (left & right) separated by damp soil
        blobs = [
            (19, 16, 8.8, 4.2), (24, 18, 6.5, 3.2),
            (43, 14, 9.0, 4.3), (38, 13, 6.0, 2.9),
        ]
    elif v == 2:
        # Curved crescent / trickle (NE -> center -> SW) + 2 droplets
        blobs = [
            (41, 11, 7.6, 3.6), (34, 15, 8.6, 4.1), (25, 18, 8.4, 4.0), (18, 20, 6.0, 2.9),
            (20, 11, 3.8, 1.9), (44, 20, 4.2, 2.0),
        ]
    elif v == 3:
        # Scattered small rain puddles (4 separate spots)
        blobs = [
            (22, 11, 6.6, 3.2), (40, 12, 6.2, 3.0),
            (26, 21, 7.2, 3.4), (44, 19, 6.4, 3.1),
        ]
    else:
        # Asymmetric pool shifted lower-left + 2 small pools upper-right
        blobs = [
            (24, 18, 10.2, 4.8), (31, 20, 7.8, 3.7), (17, 16, 6.0, 2.9),
            (37, 10, 5.8, 2.8), (45, 14, 5.2, 2.5),
        ]

    # Subtle per-blob jitter so shapes stay organic
    blobs = [
        (ox + rnd.uniform(-1.0, 1.0), oy + rnd.uniform(-0.6, 0.6),
         rx * rnd.uniform(0.94, 1.06), ry * rnd.uniform(0.94, 1.06))
        for (ox, oy, rx, ry) in blobs
    ]

    phase1 = rnd.uniform(0, 6.28)
    phase2 = rnd.uniform(0, 6.28)
    field = [[-9.0] * W2 for _ in range(H2)]
    for y in range(H2):
        for x in range(W2):
            if not inside(x, y, W2, H2, k=.94):
                continue
            val = max(1.0 - math.hypot((x + .5 - ox) / rx, (y + .5 - oy) / ry) for ox, oy, rx, ry in blobs)
            wob = 0.055 * math.sin((x * 0.35) + phase1) + 0.045 * math.cos((y * 0.55) + phase2)
            field[y][x] = val + wob

    im = Image.new('RGBA', (W2, H2))
    px = im.load()

    DAMP = (26, 38, 36)
    RIM = (34, 66, 84)
    SHALLOW = (56, 108, 134)
    DEEP = (46, 94, 120)
    SKY_TINT = (76, 136, 160)
    GLINT_MID = (146, 204, 222)
    GLINT_HI = (212, 240, 246)
    RIPPLE = (96, 156, 178)

    for y in range(H2):
        for x in range(W2):
            v_val = field[y][x]
            if v_val > 0.0:
                if v_val < 0.14:
                    px[x, y] = RIM + (215,)
                elif v_val < 0.30:
                    px[x, y] = SHALLOW + (212,)
                elif v_val < 0.46:
                    px[x, y] = SKY_TINT + (218,)
                else:
                    px[x, y] = DEEP + (226,)
            elif v_val > -0.22:
                t = (v_val + 0.22) / 0.22
                px[x, y] = DAMP + (int(28 + 68 * t),)

    # Crisp pixel-art sky-reflection streaks inside deeper water
    deep_pts = [(x, y) for y in range(2, H2 - 2) for x in range(4, W2 - 6) if field[y][x] > 0.24]
    rnd.shuffle(deep_pts)
    placed = []
    want_glints = 3 if v in (1, 3) else 2
    for x, y in deep_pts:
        if len(placed) >= want_glints:
            break
        if any(abs(y - py) < 2 and abs(x - px0) < 8 for px0, py in placed):
            continue
        length = rnd.randint(3, 5)
        if all(x + i < W2 and field[y][x + i] > 0.18 for i in range(length)):
            for i in range(length):
                if i == 0 or i == length - 1:
                    px[x + i, y] = GLINT_MID + (215,)
                else:
                    px[x + i, y] = GLINT_HI + (240,)
            if y + 1 < H2 and field[y + 1][x + 1] > 0.18:
                px[x + 1, y + 1] = RIPPLE + (195,)
            placed.append((x, y))

    for x, y in deep_pts:
        if any(abs(y - py) < 2 and abs(x - px0) < 6 for px0, py in placed):
            continue
        if x + 3 < W2 and all(field[y][x + i] > 0.14 for i in range(3)):
            for i in range(3):
                px[x + i, y] = RIPPLE + (175 if i == 1 else 135,)
            break

    return im


LIFT = 4  # rows above the diamond at 1x (8px at native 2x)


def angular_stone(px, size, cx, by, rx, ry, rnd):
    """A faceted, angular pixel-art rock at native 64x40 resolution, lit from upper-left with 1px crisp outline
    and subtle ground contact shadow."""
    W2, H2 = size
    # Facet angular distortion (4..5 lobes so rocks look chipped/angular, not round pills)
    n_facets = 5
    f_phase = rnd.uniform(0, 6.28)
    f_amp = rnd.uniform(0.06, 0.12)
    skew = rnd.uniform(-0.18, 0.18)
    ridge_x = rnd.uniform(-0.22, 0.22)

    # Palette matching the map's rocks & castle stone
    ROCK_HI = (196, 188, 174)
    ROCK_LT = (156, 146, 134)
    ROCK_MD = (114, 105, 95)
    ROCK_DK = (74, 67, 61)
    OUT_DK = (36, 31, 28, 240)
    OUT_LT = (58, 52, 46, 220)
    SHAD = (22, 18, 16, 115)

    pts = {}
    y0 = max(1, int(by - ry * 1.45) - 1)
    y1 = min(H2 - 2, int(by) + 1)
    x0 = max(1, int(cx - rx * 1.35) - 1)
    x1 = min(W2 - 2, int(cx + rx * 1.35) + 1)

    for y in range(y0, y1 + 1):
        for x in range(x0, x1 + 1):
            dy = (by + 0.4 - (y + 0.5)) / max(ry, 0.8)
            if dy < 0.0:
                continue
            dx = (x + 0.5 - cx - skew * dy * rx * 0.4) / max(rx, 0.8)
            ang = math.atan2(dy, dx)
            r_lim = 1.0 + f_amp * math.cos(n_facets * ang + f_phase)
            dist = math.hypot(dx, dy) / r_lim
            if dist > 1.0:
                continue
            # Faceted upper-left lighting: top plane + left plane lit, right/bottom plane in shadow
            facet_step = 0.16 if (dx < ridge_x) else -0.18
            light = -dx * 0.55 + dy * 0.80 + facet_step + rnd.uniform(-0.08, 0.08)
            if light > 0.72:
                col = ROCK_HI
            elif light > 0.30:
                col = ROCK_LT
            elif light > -0.15:
                col = ROCK_MD
            else:
                col = ROCK_DK
            pts[x, y] = col

    if not pts:
        return

    # 1. Subtle ground contact shadow underneath & slightly lower-right
    for (x, y) in pts:
        if y >= int(by) - 1:
            for ox, oy in ((1, 1), (2, 1), (0, 1)):
                qx, qy = x + ox, y + oy
                if (qx, qy) not in pts and 0 <= qx < W2 and 0 <= qy < H2 and px[qx, qy][3] < 120:
                    px[qx, qy] = SHAD

    # 2. Fill rock pixels
    for (x, y), c in pts.items():
        px[x, y] = c + (255,)

    # 3. Crisp 1px outline (softer on upper-left lit edge, deeper on lower-right)
    for (x, y) in pts:
        for ox, oy in ((1, 0), (-1, 0), (0, 1), (0, -1)):
            q = (x + ox, y + oy)
            if q not in pts and 0 <= q[0] < W2 and 0 <= q[1] < H2 and px[q][3] < 230:
                px[q] = OUT_LT if (ox < 0 or oy < 0) else OUT_DK


def rubble(seed, variant=0):
    """Native 64x40 pixel-art rock rubble with 5 distinct layout archetypes (variant 0..4)
    so adjacent rubble tiles look varied and natural."""
    W2, H2 = W * 2, H * 2
    LIFT2 = LIFT * 2
    size = (W2, H2 + LIFT2)
    rnd = random.Random(seed)

    rocks_im = Image.new('RGBA', size)
    px = rocks_im.load()

    v = variant % 5
    if v == 0:
        # Tight central boulder pile (2 large + 4 flanking small stones)
        raw_spots = [
            (29, 15, 5.2, 4.1), (37, 17, 4.6, 3.6),
            (21, 17, 2.8, 2.2), (33, 21, 3.0, 2.2), (43, 14, 2.4, 1.9), (26, 11, 2.3, 1.8),
        ]
        n_pebbles = 8
    elif v == 1:
        # Twin split clusters (left & right with open gap in middle)
        raw_spots = [
            (18, 15, 4.3, 3.4), (24, 18, 3.0, 2.3), (14, 18, 2.3, 1.8),
            (44, 14, 4.5, 3.5), (39, 17, 2.8, 2.1), (48, 17, 2.5, 1.9),
        ]
        n_pebbles = 8
    elif v == 2:
        # Diagonal rolling debris trail (NW -> SE)
        raw_spots = [
            (20, 11, 3.4, 2.7), (27, 14, 4.4, 3.4), (35, 17, 3.8, 3.0),
            (44, 20, 3.2, 2.4), (23, 16, 2.3, 1.8), (39, 13, 2.2, 1.7),
        ]
        n_pebbles = 9
    elif v == 3:
        # Many small scattered stones & crushed gravel (no single big boulder)
        raw_spots = [
            (22, 11, 2.8, 2.1), (36, 10, 3.1, 2.4), (16, 16, 2.6, 2.0),
            (29, 15, 3.2, 2.5), (43, 15, 2.9, 2.2), (24, 21, 2.7, 2.0),
            (37, 21, 3.0, 2.3), (48, 18, 2.2, 1.7),
        ]
        n_pebbles = 13
    else:
        # Asymmetric: 1 prominent boulder upper-right + scattered fragments lower-left
        raw_spots = [
            (40, 13, 5.4, 4.3), (46, 16, 2.7, 2.1), (33, 11, 2.4, 1.8),
            (20, 17, 3.3, 2.5), (27, 20, 2.8, 2.1), (15, 15, 2.1, 1.6), (34, 21, 2.3, 1.8),
        ]
        n_pebbles = 9

    spots = [
        (x + rnd.uniform(-1.2, 1.2), y + rnd.uniform(-0.8, 0.8),
         rx * rnd.uniform(0.92, 1.08), ry * rnd.uniform(0.92, 1.08))
        for (x, y, rx, ry) in raw_spots
        if inside(x, y, W2, H2, k=.88)
    ]

    for x, y, rx, ry in sorted(spots, key=lambda s: s[1]):
        angular_stone(px, size, x, y + LIFT2, rx, ry, rnd)

    PEBBLE_COLS = [(164, 154, 140, 240), (124, 114, 102, 235), (86, 78, 70, 225)]
    for _ in range(n_pebbles):
        gx, gy = rnd.uniform(10, 54), rnd.uniform(6, 26)
        if inside(gx, gy, W2, H2, k=.86):
            ix, iy = int(gx), int(gy) + LIFT2
            if 1 <= ix < W2 - 2 and 1 <= iy < size[1] - 2 and px[ix, iy][3] == 0:
                col = rnd.choice(PEBBLE_COLS)
                px[ix, iy] = col
                if rnd.random() < 0.6 and px[ix + 1, iy][3] == 0:
                    px[ix + 1, iy] = (92, 84, 76, 210)
                if px[ix, iy + 1][3] == 0:
                    px[ix, iy + 1] = (28, 24, 20, 95)

    mask = blur21(rocks_im.getchannel('A').point(lambda a: 255 if a > 120 else 0), 3.4).load()
    soil = Image.new('RGBA', size)
    sp = soil.load()
    SOIL_SUB = [(128, 108, 78), (116, 98, 70)]
    for y in range(size[1]):
        for x in range(size[0]):
            if not inside(x, y - LIFT2, W2, H2, k=.96):
                continue
            a = min(130, int(mask[x, y] * 1.12))
            if a > 14:
                sp[x, y] = rnd.choice(SOIL_SUB) + (a,)
    soil.alpha_composite(rocks_im)
    return soil


def sprites():
    """name -> (image at 64x32 or 64x40, pivot)"""
    out = {}
    for v in range(VARIANTS):
        ch = charred(30 + v)
        out[f'charred_{v}'] = (ch.resize((ch.width * 2, ch.height * 2), Image.NEAREST), (W, H))
        out[f'wet_{v}'] = (wet(10 + v, variant=v), (W, H))
        out[f'rubble_{v}'] = (rubble(20 + v, variant=v), (W, H + 2 * LIFT))
    return out


def main():
    path = CAND / 'tiles/tiles.json'
    doc = json.loads(path.read_text())
    for name, (im, pivot) in sprites().items():
        im.save(CAND / f'tiles/{name}.png')
        doc['sprites'][name] = {'file': f'tiles/{name}.png', 'size': list(im.size), 'pivot': list(pivot),
                                'layer': 'ground', 'note': 'battle-map ground mark of a critical spell (gen_ground_marks.py)'}
    path.write_text(json.dumps(doc, indent=1, ensure_ascii=False) + '\n')


if __name__ == '__main__':
    main()
