#!/usr/bin/env python3
"""The battle map's mountains, from paintings to game dots.

  python3 tools/mountains/build_mountains.py            # write assets/graphics/map/mountains.png and .json
  python3 tools/mountains/build_mountains.py --sheet F  # also a 2x contact sheet on grass, for looking at

The paintings (tools/spritetool/assets/ver5-mountains/sheet*.png, on flat magenta) are cut into pieces, every
pixel is snapped to the battle map's rock, grass and pine colours (tools/worldmap/gen_terrain.py PAL), each game dot
takes the colour most of its block has, and the piece gets the map's 1px outline, except along its foot, where it
sinks into the field. Three kinds, named for the game (internal/gui/field_native.go nativeMountains):

  mtn_s<k>  one cell wide; pivot = the cell's centre
  mtn_b<k>  a massif on 2 x 2 cells; pivot = the middle of the four
  mtn_l<k>  a low ridge or wooded hill on 2 x 2 cells, for the rim of a range
  mtn_h<k>  a knot of the range on 3 x 3 cells, for its inside; pivot = the middle cell's centre
  mtd_s/b/l/h<k>  the four above for wasteland (ground N): earth where they have grass
  mts_s/b<k>, mtw_s/b<k>  grey stone, and stone under snow, for the world map's north-west
  mtn_cs<k> a sheer crag on one cliff cell (h), twice a mountain's height: the shoulders of a pass
  mtn_cb<k> a cliff-faced massif on 2 x 2 cliff cells
"""
import argparse
import json
import sys
from pathlib import Path

import numpy as np
from PIL import Image

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
sys.path.insert(0, str(HERE))
sys.path.insert(0, str(ROOT / 'tools/worldmap'))
from gen_terrain import PAL  # noqa: E402
from pixelize import INK, dots, pieces  # noqa: E402

SRC = ROOT.parent / 'tools/spritetool/assets/ver5-mountains'
OUT = ROOT / 'assets/graphics/map'
# each sheet's scale from painting pixels to game dots (a one-cell piece comes out 64 dots wide) and its pieces,
# left to right and top to bottom: s small, b big, l low, h huge (3 x 3 cells), c crag, C cliff massif
SHEETS = {'sheet1.png': (.2, 'sssbbll'), 'sheet2.png': (.2, 'ssssbblb'), 'sheet3.png': (.27, 'cccCCC'),
          'sheet5.png': (.27, 'bbbb'), 'sheet6.png': (.19, 'hh')}
NAMES = {'c': 'cs', 'C': 'cb'}
RISE = {'s': 16, 'b': 32, 'l': 32, 'h': 48, 'c': 14, 'C': 30}  # the pivot above the piece's lowest dot


def sink_foot(o):
    """Drop the ink along the lower rim, so the piece's grass runs into the field's."""
    o = o.copy()
    solid = o[..., 3] > 0
    for x in range(o.shape[1]):
        ys = np.nonzero(solid[:, x])[0]
        if not len(ys):
            continue
        y, n = ys.max(), 0
        while y >= 0 and tuple(o[y, x, :3]) == INK and n < 3:
            o[y, x] = 0
            y, n = y - 1, n + 1
    return o


def recolour(o, old, new):
    o = o.copy()
    for a, b in zip(old, new):
        o[np.all(o[..., :3] == a, -1) & (o[..., 3] > 0), :3] = b
    return o


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--sheet', help='write a 2x contact sheet here')
    a = ap.parse_args()
    pal = PAL['rock'] + PAL['grass'] + PAL['pine']
    arts, count = [], {}
    for name, (scale, kinds) in SHEETS.items():
        ps = pieces(SRC / name)
        assert len(ps) == len(kinds), (name, len(ps), kinds)
        for p, k in zip(ps, kinds):
            o = sink_foot(dots(p, scale, pal))
            h, w = o.shape[:2]
            i = count.get(k, 0)
            count[k] = i + 1
            arts.append((f'mtn_{NAMES.get(k, k)}{i}', o, (w // 2, h - 1 - RISE[k])))
            if k in 'sblh':  # the same piece standing on wasteland (ground N): earth for grass
                arts.append((f'mtd_{k}{i}', recolour(o, PAL['grass'], PAL['earth']), (w // 2, h - 1 - RISE[k])))
            if k in 'sb':  # the world map's high north-west: grey stone, and the same under snow
                stone = recolour(o, PAL['rock'], PAL['stone'])
                arts.append((f'mts_{k}{i}', stone, (w // 2, h - 1 - RISE[k])))
                snow = recolour(stone, PAL['grass'], PAL['snow'] + PAL['snow'][-1:])
                arts.append((f'mtw_{k}{i}', snow, (w // 2, h - 1 - RISE[k])))
    rows, x, y, tall = [], 0, 0, 0  # shelves up to 1024 wide
    for n, o, pv in arts:
        if x + o.shape[1] > 1024:
            x, y, tall = 0, y + tall + 1, 0
        rows.append((n, o, pv, x, y))
        x, tall = x + o.shape[1] + 1, max(tall, o.shape[0])
    sheet = Image.new('RGBA', (max(x + o.shape[1] for _, o, _, x, _ in rows), y + tall))
    sprites = {}
    for n, o, pv, x, y in rows:
        sheet.paste(Image.fromarray(o), (x, y))
        sprites[n] = {'rect': [x, y, o.shape[1], o.shape[0]], 'pivot': list(pv), 'layer': 'object', 'shadow': False}
    sheet.save(OUT / 'mountains.png', optimize=True)
    json.dump({'image': 'map/mountains.png', 'sprites': sprites}, open(OUT / 'mountains.json', 'w'), indent=1)
    open(OUT / 'mountains.json', 'a').write('\n')
    if a.sheet:
        bg = Image.new('RGBA', sheet.size, (112, 143, 77, 255))
        bg.alpha_composite(sheet)
        bg.resize((bg.width * 2, bg.height * 2), Image.NEAREST).save(a.sheet)
    print(count, '->', OUT / 'mountains.png', sheet.size)


if __name__ == '__main__':
    main()
