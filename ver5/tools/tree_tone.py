#!/usr/bin/env python3
"""Calm the story-scene trees' leaf colours so they sit with the scene's ground and roofs (done once, 2026-12-01).

  python3 ver5/tools/tree_tone.py   # then: build_tree_sway.py, snow_props.py

The leafy trees' five greens were far brighter than the muted ground, and bamboo's blue-green leaves and
yellow-green stalks belonged to no other plant on the map, and the peach blossom's pink was as loud (2026-12-02). This remaps exact colours in the source pictures
(assets_candidate/tiles) and in the same rects of ver5/assets/graphics/map/extra.png, which is what build_extra.py
would pack from the changed sources. The plum trees (stree_plum_*) keep their colours. It only knows
the old colours, so running it again changes nothing. build_tree_sway.py holds the new ramps.
"""
import json
from pathlib import Path

import numpy as np
from PIL import Image

ROOT = Path(__file__).resolve().parents[2]
TILES = ROOT / 'assets_candidate/tiles'
GFX = ROOT / 'ver5/assets/graphics'

LEAF = {(34, 48, 26): (38, 50, 32), (64, 88, 38): (62, 82, 44), (104, 134, 48): (92, 116, 56),
        (152, 178, 66): (124, 146, 72), (204, 214, 104): (158, 172, 96)}
BAMBOO = {(42, 94, 53): (46, 78, 48), (63, 138, 74): (74, 112, 60), (121, 184, 102): (118, 150, 84),  # leaves
          (64, 88, 38): (70, 84, 44), (104, 134, 48): (104, 120, 58), (152, 178, 66): (140, 152, 78),  # stalks
          (204, 214, 104): (178, 184, 112)}
PEACH = {(150, 62, 92): (140, 70, 92), (215, 119, 144): (196, 122, 140), (242, 167, 184): (222, 164, 176),
         (255, 214, 222): (238, 204, 210)}
TREES = {**{n: LEAF for n in ('stree_broad_0', 'stree_broad_1', 'stree_old', 'stree_bush_0', 'stree_bush_1',
                              'stree_willow', 'stree_pine_0', 'stree_pine_1')},
         **{n: BAMBOO for n in ('stree_bamboo_0', 'stree_bamboo_1', 'stree_bamboo_thin', 'stree_sasa')},
         **{n: PEACH for n in ('peach_bloom_0', 'peach_bloom_1', 'peach_bloom_2')}}


def remap(a, colours):
    out, n = a.copy(), 0
    for old, new in colours.items():
        m = np.all(a[..., :3] == old, -1) & (a[..., 3] > 0)
        out[m, :3] = new
        n += int(m.sum())
    return out, n


def main():
    sprites = json.load(open(GFX / 'index.json'))['extra']['sprites']
    sheet = np.array(Image.open(GFX / 'map/extra.png').convert('RGBA'))
    for name, colours in TREES.items():
        src = np.array(Image.open(TILES / f'{name}.png').convert('RGBA'))
        new, n = remap(src, colours)
        Image.fromarray(new).save(TILES / f'{name}.png')
        x, y, w, h = sprites[name]['rect']
        assert (w, h) == (src.shape[1], src.shape[0]), name
        sheet[y:y + h, x:x + w], m = remap(sheet[y:y + h, x:x + w], colours)
        print(f'{name}: {n} source pixels, {m} on the sheet')
    Image.fromarray(sheet).save(GFX / 'map/extra.png', optimize=True)


if __name__ == '__main__':
    main()
