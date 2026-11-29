#!/usr/bin/env python3
"""Make S_changban_road: the long road of 당양 장판 (chapter 26) down which 조운 rides south-west with 아두 at his
chest, cuts down 하후은 at its head, pulls the 청강검 out of the ground and spears the riders who chase him.

  python3 ver5/tools/scene_maps/changban_road.py

Format 2, an outdoor strip like S_long_field: 12 cells across (u) and 150 long (v, the ride goes toward +v, south-west
on the screen), the picture running 16 cells past the sides and 6 past the ends. A trodden dirt road runs down the
middle (u = 5-7); the 장판 plain is the yellowed grass of S_changban (its grass tint) with soft rounded patches of
bare waste (mottle_ground). Along
both sides of the road lie what the fleeing people dropped (grain sacks, a cart left on its side, broken spears,
fallen flags, the ashes of night fires) and dead trees, bushes and rocks, so the ground shows how fast the riders go.
Nothing stands in the riders' lanes (u 2-10) or the ground beside them that the riderless horses veer off over (u -3..14). The head of the road (v < 8) is where 조운 comes in from the village.
"""
import json
import random
import subprocess
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / 'title_reel'))
from extend_map import mottle_ground  # noqa: E402

GFX = Path(__file__).resolve().parents[2] / 'assets/graphics'
ID = 'S_changban_road'
W, H = 12, 150
MU, MV = 16, 6
ROAD = (5, 6, 7)
LANES = (2, 10)  # the riders' lanes
OPEN = (-3, 14)  # kept clear of every object: the lanes and the ground riderless horses veer off over

rnd = random.Random(26)
cols, rows = 2 * (W + 2 * MU), 2 * (H + 2 * MV)
ground = [['.'] * cols for _ in range(rows)]


# the road itself, with ragged edges
for V in range(rows):
    for u in ROAD:
        for k in (0, 1):
            ground[V][2 * (u + MU) + k] = 'd'
    for edge in (2 * (ROAD[0] + MU) - 1, 2 * (ROAD[-1] + MU) + 2):
        if rnd.random() < .5:
            ground[V][edge] = 'd'

# soft rounded patches of bare waste over a share of the plain, the road kept (tools/title_reel/extend_map.py)
ground = [list(r) for r in mottle_ground([''.join(r) for r in ground], .2, seed=26)]

obj = []
TREES = ['stree_dead', 'stree_dead', 'stree_broad_0', 'stree_old', 'stree_pine_1', 'stree_willow']
BUSHES = ['stree_bush_0', 'stree_bush_1', 'rock_pile_0', 'rock_pile_2']
LITTER = ['grain_sack', 'broken_spear', 'fallen_flag', 'ash_1_1', 'ash_2_0', 'water_jar']


def put(name, u, v):
    obj.append([name, int(2 * u + 1), int(2 * v + 1)])


v = 2
while v < H + MV - 1:
    for side in (-1, 1):
        if rnd.random() < .8:
            u = rnd.randint(-MU + 2, OPEN[0] - 1) if side < 0 else rnd.randint(OPEN[1] + 1, W + MU - 3)
            put(rnd.choice(TREES if rnd.random() < .4 else BUSHES), u, v + rnd.random() * .8)
        if rnd.random() < .45:  # what the fleeing people dropped, near the road but outside the lanes
            u = rnd.choice((OPEN[0] - 1, OPEN[0] - 2, OPEN[1] + 1, OPEN[1] + 2))
            put(rnd.choice(LITTER), u, v + rnd.random())
    v += rnd.randint(2, 4)
for v in (30, 74, 118):  # a cart left on its side of the road, now and then
    put('grain_cart_v', OPEN[1] + 2 if v % 4 else OPEN[0] - 2, v)

art = {'id': ID, 'name': '장판 들길', 'format': 2, 'size': [W, H], 'origin': [-2 * MU, -2 * MV],
       'grass': {'hue': 22, 'sat': .75, 'val': .87},
       'height': ['0' * cols for _ in range(rows)],
       'ground': [''.join(r) for r in ground], 'objects': obj}

if __name__ == '__main__':
    json.dump(art, open(GFX / f'maps/{ID}.json', 'w'), ensure_ascii=False, indent=1)
    index = json.load(open(GFX / 'index.json'))
    if f'maps/{ID}.json' not in index['maps']:
        index['maps'].append(f'maps/{ID}.json')
        json.dump(index, open(GFX / 'index.json', 'w'), ensure_ascii=False, indent=1)
        open(GFX / 'index.json', 'a').write('\n')
    subprocess.run(['go', 'run', './cmd/_walkmap', '-fmt', ID], cwd=GFX.parents[1], check=True)
    print(ID, art['size'], len(obj), 'objects')
