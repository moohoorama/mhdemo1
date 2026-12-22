#!/usr/bin/env python3
"""Make S_dangyang_village and S_dangyang_village_buried: the hamlet near 당양 where 조운 finds 미 부인 by the well
(chapter 26, scenes c26-village and c26-well).

  python3 tools/scene_maps/dangyang_village.py        (from ver5/)

The hamlet itself (CORE, CORE_OBJECTS) is 12 x 10 game cells with 6 cells round it: a dirt road along v = 7, a lane
off south-west at u = 4, three cottages, the well in its trodden square with a stretch of packed-earth wall behind,
fields on a grid of 5 small tiles. Round it lie PAD more cells of country on every side, so that no screen ever
shows the edge of the map: the road and the lane run on to the edge, with more fields, a few far cottages, trees and
bushes, none of them within the hamlet.

S_dangyang_village_buried is the same ground after 조운 has pushed the wall over the well: the well and the wall are
gone under one heap (well_rubble). Both come from the same picture, so the fields do not jump between the scenes.
"""
import json
import random
import subprocess
from pathlib import Path

GFX = Path(__file__).resolve().parents[2] / 'assets/graphics'
W, H = 12, 10
PAD = 20                 # game cells of country past the hamlet's picture
ORIGIN = -12             # the hamlet picture's corner in small tiles
ROAD_V, LANE_U = (14, 15), (8, 9)
CORE = """
................................................
................................................
......d....d....d....d....d....d....d....d......
......d....d....d....d....d....d....d....d......
......d....d....d....d....d....d....d....d......
......d....d....d....d....d....d....d....d......
..ddddddddddddddd....dddddd.........dddddd......
......d....d....................................
......d....d....................................
......d....d....................................
......d....d....................................
..ddddd....ddddd.....................dddd.......
................................................
................................................
................................................
................................................
..ddddd.........................................
......d.........................................
......d.........................................
......d.........................................
......d...............dd..dddddddd..............
......ddddd...........dd..dddddddd..............
..............dd......dd..dddddddd..dd..........
..............dd......dd..dddddddd..dd..........
..............dd......dd..dddddddd..dd..........
..............dd......dd..dddddddd..dd..........
dddddddddddddddddddddddddddddddddddddddddddddddd
dddddddddddddddddddddddddddddddddddddddddddddddd
....................dd..........................
....................dd..........................
....................dd..........................
....................dd..........................
....................dd....d....d................
....................dd....d....d................
....................dd....d....d................
....................dd....d....d................
..ddddd.....dddd....dd....ddddddddddd...........
......d....d........dd.........d....d....d......
......d....d........dd.........d....d....d......
......d....d........dd.........d....d....d......
......d....d........dd.........d....d....d......
....................dd..........................
....................dd..........................
....................dd..........................
""".split()
CORE_OBJECTS = [
    ["jiangnan_cottage_1", 3, 7, -8, -4],
    ["jiangnan_cottage_2", 11, 5, -8, -4],
    ["jiangnan_cottage_4", 25, 7, -8, -4],
    ["well", 17, 11],
    ["water_jar", 7, 11],
    ["straw_mat", 13, 11],
    ["grain_sack", 27, 11],
    ["water_bucket", 21, 9],
    ["bench", 5, 11],
    ["stree_broad_1", -5, 3],
    ["stree_pine_1", 19, -1],
    ["stree_willow", 33, 5],
    ["stree_broad_0", -3, 21],
    ["stree_pine_0", 29, 21],
    ["stree_bush_0", 11, 27],
    ["stree_willow", 23, 31],
    ["stree_broad_0", -7, 11],
    ["stree_bush_1", 31, 15],
    ["stree_pine_1", 5, -3],
    ["stree_bamboo_0", 33, -1],
    ["stree_bush_0", -1, 31],
    ["field_sprout", -8, -8],
    ["field_ripe", -3, -8],
    ["field_sprout", 2, -8],
    ["field_ripe", 7, -8],
    ["field_sprout", 12, -8],
    ["field_ripe", 17, -8],
    ["field_sprout", 22, -8],
    ["field_ripe", 27, -8],
    ["field_sprout", 32, -8],
    ["field_ripe", -8, -3],
    ["field_sprout", -3, -3],
    ["field_ripe", 2, -3],
    ["field_ripe", 12, -3],
    ["field_sprout", 27, -3],
    ["field_sprout", -8, 2],
    ["field_sprout", 2, 2],
    ["field_ripe", 27, 2],
    ["field_ripe", -8, 7],
    ["field_sprout", -3, 7],
    ["field_ripe", -3, 12],
    ["field_sprout", -8, 22],
    ["field_sprout", 2, 22],
    ["field_sprout", 12, 22],
    ["field_ripe", 17, 22],
    ["field_sprout", 22, 22],
    ["field_ripe", -8, 27],
    ["field_sprout", -3, 27],
    ["field_ripe", 2, 27],
    ["field_sprout", 17, 27],
    ["field_ripe", 22, 27],
    ["field_sprout", 27, 27],
    ["field_ripe", 32, 27],
]
WALL = ['jiangnan_ewall', [14, 8], [20, 8]]
# blocks of fields out in the country: the u and v of the plots' centres, on the hamlet's own grid (2 mod 5)
FIELDS = [((-43, -38, -33, -28), (-8, -3, 2)), ((-23, -18), (22, 27, 32)), ((-13, -8, -3, 2), (-33, -28, -23)),
          ((17, 22, 27, 32), (-28, -23)), ((47, 52, 57, 62), (-8, -3, 2)), ((42, 47, 52), (22, 27, 32)),
          ((-18, -13, -8, -3), (42, 47, 52)), ((17, 22, 27, 32), (42, 47)), ((-48, -43, -38), (22, 27, 32)),
          ((42, 47, 52), (-33, -28)), ((-43, -38, -33), (-33, -28, -23))]
COTTAGES = [('jiangnan_cottage_2', -19, 5), ('jiangnan_cottage_1', -17, -9), ('jiangnan_cottage_4', 41, 6),
            ('jiangnan_cottage_1', 43, -14), ('jiangnan_cottage_2', 3, 43)]
TREES = ['stree_broad_0', 'stree_broad_1', 'stree_pine_0', 'stree_pine_1', 'stree_willow', 'stree_bush_0',
         'stree_bush_1', 'stree_bamboo_0']


def build(buried):
    lo, cols, rows = ORIGIN - 2 * PAD, len(CORE[0]) + 4 * PAD, len(CORE) + 4 * PAD
    ground = [['.'] * cols for _ in range(rows)]
    in_core = lambda u, v, m=0: (ORIGIN - m <= u < ORIGIN + len(CORE[0]) + m and ORIGIN - m <= v < ORIGIN + len(CORE) + m)
    for j, row in enumerate(CORE):
        for i, ch in enumerate(row):
            ground[j + 2 * PAD][i + 2 * PAD] = ch

    def dirt(u, v):
        if not in_core(u, v):
            ground[v - lo][u - lo] = 'd'

    for v in ROAD_V:
        for u in range(lo, lo + cols):
            dirt(u, v)
    for u in LANE_U:
        for v in range(ROAD_V[0], lo + rows):
            dirt(u, v)

    objects, taken = [list(o) for o in CORE_OBJECTS], set()

    def free(u0, v0, u1, v1):
        return all(lo < u < lo + cols - 1 and lo < v < lo + rows - 1 and not in_core(u, v) and (u, v) not in taken
                   and ground[v - lo][u - lo] == '.' for u in range(u0, u1) for v in range(v0, v1))

    def take(u0, v0, u1, v1):
        taken.update((u, v) for u in range(u0, u1) for v in range(v0, v1))

    for name, u, v in COTTAGES:
        assert free(u - 3, v - 3, u + 4, v + 4), (name, u, v)
        objects.append([name, u, v, -8, -4])
        take(u - 3, v - 3, u + 4, v + 4)
    plots = [(u, v) for us, vs in FIELDS for v in vs for u in us if free(u - 2, v - 2, u + 2, v + 2)]
    for u, v in plots:
        objects.append(['field_ripe' if (u + v) // 5 % 2 else 'field_sprout', u, v])
        take(u - 2, v - 2, u + 2, v + 2)
    for u, v in plots:  # the trodden baulks between neighbours
        if (u + 5, v) in plots:
            for k in range(v - 2, v + 2):
                dirt(u + 2, k)
        if (u, v + 5) in plots:
            for k in range(u - 2, u + (3 if (u + 5, v) in plots else 2)):
                dirt(k, v + 2)
    rng, trees = random.Random(26), []
    for _ in range(4000):
        u, v = rng.randrange(lo + 3, lo + cols - 3), rng.randrange(lo + 3, lo + rows - 3)
        if in_core(u, v, 3) or not free(u - 1, v - 1, u + 2, v + 2):
            continue
        if any(abs(u - a) + abs(v - b) < 9 for a, b in trees):
            continue
        trees.append((u, v))
        objects.append([rng.choice(TREES), u, v])
        if len(trees) == 90:
            break
    if buried:
        objects = [['well_rubble', *o[1:]] if o[0] == 'well' else o for o in objects]
    art = {'id': 'S_dangyang_village_buried' if buried else 'S_dangyang_village',
           'name': '당양 마을(우물 덮임)' if buried else '당양 마을', 'format': 2, 'size': [W, H], 'origin': [lo, lo],
           'grass': {'hue': 14, 'sat': 1.3, 'val': .86}, 'height': ['0' * cols] * rows,
           'ground': [''.join(r) for r in ground], 'objects': objects}
    if not buried:
        art['walls'] = [WALL]
    return art


if __name__ == '__main__':
    for buried in (False, True):
        art = build(buried)
        (GFX / f'maps/{art["id"]}.json').write_text(json.dumps(art, ensure_ascii=False, indent=1))
        subprocess.run(['go', 'run', './cmd/_mapfmt', f'assets/graphics/maps/{art["id"]}.json'], cwd=GFX.parents[1], check=True)
        print(art['id'], len(art['ground'][0]), 'x', len(art['ground']), len(art['objects']), 'objects')
