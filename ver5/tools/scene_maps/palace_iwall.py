#!/usr/bin/env python3
"""Generate imperial palace indoor wall height tiles (iwall_04/08/12_0..2) and wall-top cap (floor_iwall):
  python3 ver5/tools/scene_maps/palace_iwall.py
  python3 ver5/tools/build_extra.py

Uses the exact isometric diamond silhouette of the engine's height-block masks (04 = +u/SE face, 08 = +v/SW face,
12 = both faces), with lift = 96 px (32 x 113, pivot [15, 104]):
  - Bottom 14 px : carved dark-grey stone plinth/baseboard
  - Next 34 px   : imperial crimson-lacquer wainscoting with dark timber panels & subtle gold trim line
  - Next 36 px   : warm palace plaster upper wall with dark timber framing
  - Top 12 px    : dark wood & lacquer cornice band
  - Top diamond  : dark charcoal-ebony cut-away wall cap (matching floor_iwall)
"""
import json
import random
from pathlib import Path
from PIL import Image

ROOT = Path(__file__).resolve().parents[3]
CAND = ROOT / 'assets_candidate'
TILES = CAND / 'tiles'
LIFT = 96
W, H = 32, LIFT + 17  # 32 x 113, pivot [15, 104]
PIVOT = [15, LIFT + 8]


def shade(rgb, mul):
    return tuple(max(0, min(255, int(round(c * mul)))) for c in rgb)


def make_iwall(mask, var):
    rnd = random.Random(18900 + int(mask) * 10 + var)
    im = Image.new('RGBA', (W, H), (0, 0, 0, 0))
    px = im.load()

    # Isometric tile top diamond: centered at (15.5, 8.0), half-width 16, half-height 8.
    # For any x in 0..31:
    #   top edge of diamond:    y_top_back(x)  = 8 - (15.5 - abs(x - 15.5)) * 0.5  (0..8)
    #   bottom edge of diamond: y_top_front(x) = 8 + (15.5 - abs(x - 15.5)) * 0.5  (8..16)
    # Left face (+v, SW):  x in 0..15,  spans y from y_top_front(x) down to y_top_front(x) + LIFT
    # Right face (+u, SE): x in 16..31, spans y from y_top_front(x) down to y_top_front(x) + LIFT
    has_left = mask in ('08', '12')
    has_right = mask in ('04', '12')

    for x in range(W):
        dist = abs(x - 15.5)
        dy_edge = int(round((15.5 - dist) * 0.5))
        y_back = 8 - dy_edge
        y_front = 8 + dy_edge

        # Face lighting: left (SW) slightly brighter warm key light, right (SE) deeper architectural shadow
        is_left = x < 16
        if (is_left and not has_left) or (not is_left and not has_right):
            continue

        # Paint the vertical wall face from y_front down to y_front + LIFT
        face_mul = 1.00 if is_left else 0.78
        for h in range(LIFT + 1):
            y = y_front + h
            if not (0 <= y < H):
                continue
            # Architectural horizontal bands (h=0 is top under cornice, h=LIFT is floor plinth)
            if h < 10:
                # Dark timber cornice band + thin gold lip
                base = (48, 34, 28) if h < 8 else (168, 134, 62)
            elif h < 46:
                # Warm palace plaster upper wall with subtle plaster grain & dark timber frame
                if h in (10, 44, 45) or (x % 16 in (0, 1, 15) and var == 0):
                    base = (68, 44, 34)
                else:
                    n = rnd.randint(-6, 6)
                    base = (182 + n, 166 + n, 140 + n)
            elif h < 82:
                # Imperial crimson-lacquer wainscoting with gold trim & subtle vertical wood panel seams
                if h in (46, 47):
                    base = (176, 138, 64)  # gold moulding rail
                elif h in (80, 81):
                    base = (52, 26, 22)
                elif (x % 8 == 0 and 50 <= h <= 77):
                    base = (98, 28, 28)  # subtle panel seam
                else:
                    n = rnd.randint(-5, 5)
                    base = (132 + n, 40 + n // 2, 38 + n // 2)
            else:
                # Carved grey-slate stone plinth / baseboard
                if h == 82:
                    base = (96, 92, 86)
                elif h >= LIFT - 2:
                    base = (46, 44, 42)
                else:
                    n = rnd.randint(-4, 4)
                    base = (74 + n, 72 + n, 68 + n)

            # Edge bevel & corner highlight/shadow on mask 12
            edge_mul = face_mul
            if mask == '12' and x in (15, 16):
                edge_mul *= 1.12 if x == 15 else 0.85
            elif x in (0, 31):
                edge_mul *= 0.82
            px[x, y] = (*shade(base, edge_mul), 255)

        # Subtle dark top lip along y_front - 1 for crisp architectural top edge
        if y_front - 1 >= y_back and y_front - 1 >= 0:
            px[x, y_front - 1] = (28, 24, 24, 255)

    return im


def make_floor_iwall():
    # 32 x 16 dark charcoal-ebony architectural wall-top cap diamond
    im = Image.new('RGBA', (32, 16), (0, 0, 0, 0))
    px = im.load()
    for x in range(32):
        dy = int(round((15.5 - abs(x - 15.5)) * 0.5))
        for y in range(8 - dy, 8 + dy):
            if 0 <= y < 16:
                border = (y == 8 - dy or y == 8 + dy - 1)
                px[x, y] = (40, 34, 34, 255) if border else (24, 20, 22, 255)
    return im


def main():
    TILES.mkdir(parents=True, exist_ok=True)
    path = TILES / 'tiles.json'
    made = {}
    for mask in ('04', '08', '12'):
        for var in range(3):
            n = f'iwall_{mask}_{var}'
            im = make_iwall(mask, var)
            im.save(TILES / f'{n}.png')
            made[n] = dict(
                file=f'tiles/{n}.png', size=list(im.size), pivot=list(PIVOT),
                layer='object', scale='scene',
                made='imperial palace indoor wall height block (palace_iwall.py)', shadow=False,
            )
    cap = make_floor_iwall()
    cap.save(TILES / 'floor_iwall.png')
    made['floor_iwall'] = dict(
        file='tiles/floor_iwall.png', size=[32, 16], pivot=[15, 8],
        layer='ground', scale='scene',
        made='imperial palace indoor wall-top cap (palace_iwall.py)', shadow=False,
    )
    man = json.load(open(path))
    man['sprites'].update(made)
    json.dump(man, open(path, 'w'), ensure_ascii=False, indent=1)
    open(path, 'a').write('\n')
    print('wrote', len(made), 'imperial indoor wall tiles')


if __name__ == '__main__':
    main()
