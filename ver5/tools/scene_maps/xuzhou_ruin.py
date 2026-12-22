#!/usr/bin/env python3
"""Make S_xuzhou_ruin, the burning village of chapter 12 (c12-village), in the look of the Xuzhou title
(internal/gui/title_xuzhou.go): a stream across the picture, a watermill still turning, the bridge broken, houses
burning on grey earth.

  python3 ver5/tools/scene_maps/xuzhou_ruin.py          # the map
  python3 ver5/tools/scene_maps/xuzhou_ruin.py props    # the props first (runs the title's own painter), then build_extra

Places are cells as people stand on them (a person at (4, 5) is at put(name, 4, 5)). The stream is v 0-2, the road v 4-5
from the west; the lane u 9-10 comes up to it from the south, and the broken bridge is at u 8.
"""
import json
import math
import os
import subprocess
import sys
import tempfile
from pathlib import Path

VER5 = Path(__file__).resolve().parents[2]
GFX = VER5 / 'assets/graphics'
CAND = VER5.parent / 'assets_candidate'
ID = 'S_xuzhou_ruin'
W, H, MU, MV = 14, 10, 24, 24

# A burning house: the *_burnt picture with flames of its own, (x, y) from its anchor; a 1 is a tall one.
ABLAZE = {
    'zhongyuan_tavern': [(-27, -29, 0), (-15, -28, 1), (-6, -20, 0), (5, -21, 1), (34, -26, 0)],
    'zhongyuan_shop': [(-15, -32, 1), (-4, -24, 0), (7, -23, 1), (37, -8, 0)],
    'zhongyuan_cottage_1': [(-21, -27, 0), (-10, -27, 1), (0, -18, 0)],
    'zhongyuan_cottage_2': [(-5, -30, 1), (6, -21, 0), (17, -22, 0)],
    'zhongyuan_cottage_4': [(-3, -24, 1), (8, -18, 0)],
}


def dump(path, d):
    path.write_text(json.dumps(d, ensure_ascii=False, indent=1) + '\n')


def props():
    from PIL import Image
    tiles = json.load(open(CAND / 'tiles/tiles.json'))
    effects = json.load(open(CAND / 'effects/effects.json'))
    rules = json.load(open(GFX / 'scene.json'))
    sp = tiles['sprites']
    made = 'the Xuzhou title (tools/scene_maps/xuzhou_ruin.py props)'
    with tempfile.TemporaryDirectory() as tmp:
        subprocess.run(['go', 'test', '-count=1', '-run', 'TestWriteXuzhouProps', './internal/gui'], cwd=VER5, check=True,
                       env={**os.environ, 'SRPG_PROPS': tmp})
        strip = Image.open(f'{tmp}/watermill.png').convert('RGBA')
        cart = Image.open(f'{tmp}/cart.png').convert('RGBA')

    w = 224
    n = strip.width // w
    frames = [strip.crop((i * w, 0, (i + 1) * w, strip.height)) for i in range(n)]
    boxes = [f.getbbox() for f in frames]
    box = (min(b[0] for b in boxes), min(b[1] for b in boxes), max(b[2] for b in boxes), max(b[3] for b in boxes))
    looping('watermill', [f.crop(box) for f in frames], 83, (141 - box[0], 102 - box[1]), 'object', sp, effects, made)
    looping('straw_sandal', sandal(), 167, (22, 12), 'ground', sp, effects, made)

    box = cart.getbbox()
    cart.crop(box).save(CAND / 'tiles/cart_overturned.png')
    sp['cart_overturned'] = dict(file='tiles/cart_overturned.png', size=[box[2] - box[0], box[3] - box[1]],
                                 pivot=[228 - box[0], 362 - box[1]], layer='object', scale='scene', made=made, shadow=False)
    foot, carry = rules['footprints'], rules['attachments']
    foot['watermill'] = [-2.5, -1.5, 5, 6]
    foot['cart_overturned'] = [-1.5, -1, 3, 2]
    for name, flames in ABLAZE.items():
        sp[f'{name}_ablaze'] = {**sp[f'{name}_burnt'], 'made': f'{name}_burnt, with the flames of scene.json attachments'}
        foot[f'{name}_ablaze'] = foot[f'{name}_burnt']
        carry[f'{name}_ablaze'] = [a for x, y, tall in flames for a in (
            {'anim': 'flame', 'at': [x - 2, y - 9]}, {'anim': 'flame', 'at': [x, y]}, {'anim': 'flame_small', 'at': [x + 5, y + 3]})[1 - tall:]]
    dump(CAND / 'tiles/tiles.json', tiles)
    dump(CAND / 'effects/effects.json', effects)
    dump(GFX / 'scene.json', rules)
    subprocess.run([sys.executable, str(VER5 / 'tools/build_extra.py')], check=True)


def looping(name, frames, ms, pivot, layer, sp, effects, made):
    """A prop with a looping strip of its own name: its first frame is the still, the strip plays in its place."""
    from PIL import Image
    w, h = frames[0].size
    frames[0].save(CAND / f'tiles/{name}.png')
    strip = Image.new('RGBA', (w * len(frames), h))
    for i, f in enumerate(frames):
        strip.paste(f, (i * w, 0))
    strip.save(CAND / f'effects/{name}.png', optimize=True)
    sp[name] = dict(file=f'tiles/{name}.png', size=[w, h], pivot=list(pivot), layer=layer, scale='scene', made=made, shadow=False)
    effects[name] = dict(file=f'effects/{name}.png', frame=[w, h], frames=len(frames), ms=ms, pivot=list(pivot), note=made)


def sandal():
    """The straw sandal adrift on the stream, bobbing in its rings."""
    from PIL import Image
    rows = ['..22211......', '.24333311....', '12334333211..', '.12223344331.', '...1112223321', '......111221.', '.........11..']
    cols = {'1': (0x37, 0x25, 0x1a), '2': (0x94, 0x55, 0x31), '3': (0xe3, 0xb6, 0x5f), '4': (0xff, 0xde, 0x96)}
    out = []
    for k in range(30):
        a = 2 * math.pi * k / 30
        im = Image.new('RGBA', (44, 24))
        for i in range(3):
            f = (k / 15 + i / 3) % 1
            c = (221, 215, 172, int(132 * (1 - f)))
            for s in range(200):
                q = s * math.pi / 100
                im.putpixel((round(22 + (8 + 8 * f) * math.cos(q)), round(12 + (3 + 4 * f) * math.sin(q))), c)
        x0, y0 = round(2 * math.cos(a)), round(math.sin(a))
        for j, row in enumerate(rows):
            for i, ch in enumerate(row):
                if ch != '.':
                    im.putpixel((22 + x0 + i - 6, 12 + y0 + j - 3 + round((i - 6) * .21 * math.sin(a))), cols[ch] + (255,))
        out.append(im)
    return out


def noise(u, v, seed):
    """Smooth value noise, 0 to 1."""
    def at(i, j):
        h = (i * 73856093 ^ j * 19349663 ^ seed * 83492791) & 0xffffffff
        h = ((h ^ h >> 13) * 1274126177) & 0xffffffff
        return ((h ^ h >> 16) & 0xffff) / 65535
    i, j = math.floor(u), math.floor(v)
    a, b = (x * x * (3 - 2 * x) for x in (u - i, v - j))
    return (at(i, j) * (1 - a) + at(i + 1, j) * a) * (1 - b) + (at(i, j + 1) * (1 - a) + at(i + 1, j + 1) * a) * b


def glyph(u, v):
    if -.5 <= v < 2.5:
        return '~'
    if 3.5 <= v < 5.5 or (7.5 <= u < 8.5 if v < 4 else 8.5 <= u < 10.5):  # the road, the way to the bridge and the lane
        return 'd'
    bank = -.5 - v if v < 0 else v - 2.5
    if bank < .9 + 2.2 * noise(u / 3.2, v / 9, 5):  # grass along the water
        return '.'
    return '.' if noise(u / 4.5, v / 4.5, 11) > .66 else 'd'


objects = []


def put(name, u, v, dx=0, dy=0):
    """Object at cell point (u, v): on the nearest small tile, the rest in pixels."""
    U, V = round(2 * u + .5), round(2 * v + .5)
    a, b = u - (U - .5) / 2, v - (V - .5) / 2
    dx, dy = round(dx + 32 * (a - b)), round(dy + 16 * (a + b))
    objects.append([name, U, V, dx, dy] if dx or dy else [name, U, V])


def layout():
    put('watermill', 1.8, -1.58)
    for v, state in enumerate(('damaged', 'broken', 'damaged')):
        put(f'bridge_v_{state}', 8, v)
    put('straw_sandal', 3.4, 1.2)
    for name, u, v in BURNING:
        put(name, u, v)
    for name, u, v in (
            ('zhongyuan_cottage_3_burnt', 9.5, -6), ('zhongyuan_shop_burnt', 1, -8), ('zhongyuan_cottage_3_burnt', 9, 13),
            ('zhongyuan_cottage_1_burnt', -9, 9), ('zhongyuan_tavern_burnt', 17, 9), ('zhongyuan_cottage_4_burnt', 13, 7.5),
            ('zhongyuan_cottage_1_burnt', -9, -5)):
        put(name, u, v)
    put('stree_dead', 7, 3.45, -10, 4)  # the old man sits against it at (7, 4)
    for u, v in ((7.5, -2.5), (3.5, -6), (-1, -4.2), (-3.5, 3), (-4.6, 6.4), (12.5, 5.5), (15, -3), (-7, 6.5), (12, -5), (19, 4), (5, 12), (-8, -2.5)):
        put('stree_dead', u, v)
    for u in (-6, -5, -4, -3, -2, 5, 6, 10, 11, 12, 13):  # along the far bank
        put('fence_05', u, -1.2)
    for u in (-7, -6, -5, 0, 1, 12, 13, 14, 15):  # along the road
        put('fence_05', u, 6.2 if u > 5 else 3)
    for u, v in ((8, 9), (8, 10), (8, 11), (8, -4), (8, -5), (-3, 9), (-3, 10)):
        put('fence_10', u, v)
    for name, u, v in (
            ('cart_overturned', 5.9, 6.1), ('grain_sack', 4.7, 6.4), ('grain_sack', 7.2, 6.7), ('water_jar', 1.2, 6.9), ('water_bucket', 6.2, 3),
            ('well_rubble', 12.4, 1.8 + 2.3), ('broken_spear', 9.2, 6.4), ('fallen_flag', 4.8, 2.9), ('wine_jar', 6.6, -2.4),
            ('charred_0', 1, 6.8), ('charred_2', 5.6, -4.8), ('ash_2_0', 2.6, 7.2), ('ash_3_0', 7, 7.3), ('ash_1_1', 11.5, 3.2), ('rubble_1', -.2, 5.9),
            ('rubble_2', 7.6, 7.6), ('charred_1', 4.7, 7.2), ('ash_3_1', 4, -3.6)):
        put(name, u, v)


BURNING = (
    ('zhongyuan_tavern_ablaze', 5.2, -4), ('zhongyuan_cottage_1_ablaze', -3.6, -3), ('zhongyuan_shop_ablaze', -1.6, 7.2),
    ('zhongyuan_cottage_2_ablaze', 3.2, 9.4), ('zhongyuan_cottage_4_ablaze', 11.5, -2.8), ('zhongyuan_cottage_2_ablaze', -7, 1.6 + 6),
    ('zhongyuan_shop_ablaze', 14.5, 5 + 2.5), ('zhongyuan_tavern_ablaze', 6, 12), ('zhongyuan_cottage_1_ablaze', 16, -4),
)


def main():
    if 'props' in sys.argv[1:]:
        props()
    layout()
    ground = [''.join(glyph((U - .5) / 2, (V - .5) / 2) for U in range(-2 * MU, 2 * (W + MU))) for V in range(-2 * MV, 2 * (H + MV))]
    dump(GFX / f'maps/{ID}.json', {'id': ID, 'name': '불타는 마을(서주)', 'format': 2, 'size': [W, H], 'origin': [-2 * MU, -2 * MV],
                                   'grass': {'hue': 14, 'sat': 1.3, 'val': .86}, 'ground': ground, 'objects': objects})
    subprocess.run(['go', 'run', './cmd/_mapfmt', f'assets/graphics/maps/{ID}.json'], cwd=VER5, check=True)
    print('Ambient blazes:', json.dumps([{'Effect': 'blaze', 'At': [u, v]} for _, u, v in BURNING]))


if __name__ == '__main__':
    main()
