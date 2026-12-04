#!/usr/bin/env python3
"""Make S_dangyang_village and S_dangyang_village_buried: the hamlet near 당양 where 조운 finds 미 부인 by the well
(chapter 26, scenes c26-village and c26-well).

  python3 ver5/tools/scene_maps/dangyang_village.py

Format 2, 12 x 10 game cells with 6 cells of picture past every edge, 형주's grass (the 단양 value). An ordinary
강남 hamlet laid out by the towngen rules: one dirt road runs straight through along v = 7 (조운 rides in from the
west edge, upper left on the screen) and a lane branches off south-west at u = 4 (he rides out on it). North of the
road stand three cottages facing it (their doors to the lower left, the plain picture), two cells or more apart, with
the village well in a small trodden square between them; behind the well (on its north side) runs a short stretch
of packed-earth wall. South of the road lie fields; trees stand round the edges, three cells apart and two from the
houses, not crowded.

S_dangyang_village_buried is the same hamlet after 조운 has pushed the wall over the well: the well and that stretch
of wall are gone under one heap (well_rubble, or the generic rubble until that prop exists).
"""
import json
import subprocess
from pathlib import Path

GFX = Path(__file__).resolve().parents[2] / 'assets/graphics'
W, H = 12, 10
M = 6
WELL = (8, 5)


def has_prop(name):
    return f'"{name}"' in (GFX / 'index.json').read_text()


def build(buried):
    cols, rows = 2 * (W + 2 * M), 2 * (H + 2 * M)
    ground = [['.'] * cols for _ in range(rows)]

    def dirt(u0, v0, u1, v1):
        for v in range(v0, v1 + 1):
            for u in range(u0, u1 + 1):
                for j in (0, 1):
                    for i in (0, 1):
                        V, U = 2 * (v + M) + j, 2 * (u + M) + i
                        if 0 <= V < rows and 0 <= U < cols:
                            ground[V][U] = 'd'

    dirt(-M, 7, W + M - 1, 7)    # the road through the hamlet
    dirt(4, 8, 4, H + M - 1)     # the lane off south-west
    dirt(7, 4, 10, 6)            # the trodden square round the well
    dirt(1, 5, 1, 6)             # the path from the west cottage's door to the road
    dirt(5, 4, 5, 6)             # and from the middle one's
    dirt(12, 5, 12, 6)           # and from the east one's
    obj = []

    def put(name, u, v, dx=0, dy=0):
        o = [name, int(2 * u + 1), int(2 * v + 1)]
        if dx or dy:
            o += [dx, dy]
        obj.append(o)

    # cottages facing the road (doors to the lower left)
    put('jiangnan_cottage_1', 1, 3, -8, -4)
    put('jiangnan_cottage_2', 5, 2, -8, -4)
    put('jiangnan_cottage_4', 12, 3, -8, -4)
    # the well in its square; the heap that buries it later
    if buried:
        if has_prop('well_rubble'):
            put('well_rubble', *WELL)
        else:
            for name, u, v in (('rubble_3', 8, 5), ('rubble_2', 7, 5)):
                put(name, u, v)
    else:
        put('well', *WELL)
    # village things by the doors and the square
    for name, u, v in (('water_jar', 3, 5), ('straw_mat', 6, 5), ('grain_sack', 13, 5), ('water_bucket', 10, 4),
                       ('bench', 2, 5)):
        put(name, u, v)
    # fields south of the road
    for name, u, v in (('field_sprout', 7, 10), ('field_sprout', 9, 10), ('field_ripe', 7, 12), ('field_ripe', 9, 12),
                       ('field_bare', 11, 11), ('field_sprout', 1, 11), ('field_ripe', 1, 13)):
        put(name, u, v)
    # trees round the edges, apart from the houses and each other
    for name, u, v in (('stree_broad_1', -3, 1), ('stree_pine_1', 9, -1), ('stree_willow', 16, 2), ('stree_broad_0', -2, 10),
                       ('stree_pine_0', 14, 10), ('stree_bush_0', 5, 13), ('stree_willow', 11, 15), ('stree_broad_0', -4, 5),
                       ('stree_bush_1', 15, 7), ('stree_pine_1', 2, -2), ('stree_bamboo_0', 16, -1), ('stree_bush_0', -1, 15)):
        put(name, u, v)
    # the packed-earth wall behind the well (small tiles); it lies over the well afterwards
    walls = [] if buried else [['jiangnan_ewall', [14, 8], [20, 8]]]
    art = {'id': 'S_dangyang_village_buried' if buried else 'S_dangyang_village',
           'name': '당양 마을(우물 덮임)' if buried else '당양 마을', 'format': 2, 'size': [W, H],
           'origin': [-2 * M, -2 * M], 'grass': {'hue': 14, 'sat': 1.3, 'val': .86},
           'height': ['0' * cols for _ in range(rows)], 'ground': [''.join(r) for r in ground], 'objects': obj}
    if walls:
        art['walls'] = walls
    return art


if __name__ == '__main__':
    index = (GFX / 'index.json').read_text()
    for buried in (False, True):
        art = build(buried)
        ID = art['id']
        json.dump(art, open(GFX / f'maps/{ID}.json', 'w'), ensure_ascii=False, indent=1)
        entry = f'"maps/{ID}.json"'
        if entry not in index:
            anchor = '  "maps/S_fan_road.json",\n'
            assert anchor in index
            index = index.replace(anchor, anchor + f'  {entry},\n', 1)
        subprocess.run(['go', 'run', './cmd/_walkmap', '-fmt', ID], cwd=GFX.parents[1], check=True)
        print(ID, art['size'], len(art['objects']), 'objects')
    (GFX / 'index.json').write_text(index)
