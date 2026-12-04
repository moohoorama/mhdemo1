#!/usr/bin/env python3
"""Make S_fan_road: the road to 번성 after the 백하 battle (chapter 25, scene c25-hill). 유비's host, just over the
river, marches down it from the upper right of the screen toward the lower left; the folk of 번성 come up it the
other way and meet them; 관우 and 제갈량 turn off on a side path to the lower right, toward 강하.

  python3 ver5/tools/scene_maps/fan_road.py

Format 2, an outdoor field: 14 cells across (u) and 60 long (v), the picture running 12 cells past the sides and 6
past the ends. The 백하 runs across the head of the map (v < 0) with the road coming up out of its ford; the road
winds gently down the middle; at v 40 a path turns off it to the south-east (+u, lower right on the screen).
The grass is 형주's (the 단양 value: hue +14, sat 1.3, val 0.86). Trees, bushes and rocks stand along both sides,
never on the road or the path, and leave the meeting ground (v 28-54 near the road) open.
"""
import json
import math
import random
import subprocess
from pathlib import Path

GFX = Path(__file__).resolve().parents[2] / 'assets/graphics'
ID = 'S_fan_road'
W, H = 14, 60       # game cells
MU, MV = 12, 6      # cells of picture past the edges across (u) and along (v)
BRANCH = 40         # where the path to 강하 turns off
MEET = (28, 54)     # the stretch kept open where the host and the folk meet

rnd = random.Random(25)
cols, rows = 2 * (W + 2 * MU), 2 * (H + 2 * MV)


def road_u(v):
    """The road's middle (u) at v: a gentle winding."""
    return 6.5 + 1.3 * math.sin(v / 9.0)


ground = [['.'] * cols for _ in range(rows)]
for V in range(rows):
    v = (V + .5) / 2 - MV
    for U in range(cols):
        u = (U + .5) / 2 - MU
        if v < -1.5:  # the 백하
            ground[V][U] = '~'
            continue
        if abs(u - road_u(v)) < 1.0:
            ground[V][U] = 'd'
        elif BRANCH - .5 < v < BRANCH + .5 and u > road_u(v):  # the path to 강하
            ground[V][U] = 'd'
        elif abs(u - road_u(v)) < 2.2 and rnd.random() < .22:  # trodden verges
            ground[V][U] = 'd'
# the ford: the road runs on into the shallows
for V in range(rows):
    v = (V + .5) / 2 - MV
    for U in range(cols):
        u = (U + .5) / 2 - MU
        if -4 < v < -1.5 and abs(u - road_u(0)) < 1.5:
            ground[V][U] = 'd'

obj = []
TREES = ['stree_willow', 'stree_broad_0', 'stree_broad_1', 'stree_pine_0', 'stree_pine_1', 'stree_bamboo_0']
BUSHES = ['stree_bush_0', 'stree_bush_1', 'stree_sasa']
ROCKS = ['rock_pile_0', 'rock_pile_1']


def free(u, v):
    if abs(u - road_u(v)) < 4 or v < 1:
        return False
    if BRANCH - 2.5 < v < BRANCH + 2.5 and u > road_u(v) - 1:
        return False
    if MEET[0] <= v <= MEET[1] and -4 <= u <= W + 2:
        return False
    return True


def put(name, u, v):
    obj.append([name, int(2 * u + 1), int(2 * v + 1)])


v = 1.0
while v < H + MV - 1:
    for side in (-1, 1, -1, 1, -1):
        if rnd.random() < .7:
            u = rnd.randint(-MU + 1, int(road_u(v)) - 3) if side < 0 else rnd.randint(int(road_u(v)) + 3, W + MU - 2)
            if free(u, v):
                r = rnd.random()
                put(rnd.choice(TREES if r < .45 else BUSHES if r < .9 else ROCKS), u, v + rnd.random() * .8)
    v += rnd.randint(2, 3)
# willows along the bank of the 백하 on both sides of the ford
for u in (-6, -3, 1, 12, 15, 19):
    put('stree_willow', u, .5 + rnd.random())
put('milestone', road_u(BRANCH) + 4.5, BRANCH - 1)  # where the path to 강하 turns off, clear of the host's files

art = {'id': ID, 'name': '번성 가는 길', 'format': 2, 'size': [W, H], 'origin': [-2 * MU, -2 * MV],
       'grass': {'hue': 14, 'sat': 1.3, 'val': .86},
       'height': ['0' * cols for _ in range(rows)],
       'ground': [''.join(r) for r in ground], 'objects': obj}

if __name__ == '__main__':
    json.dump(art, open(GFX / f'maps/{ID}.json', 'w'), ensure_ascii=False, indent=1)
    index = (GFX / 'index.json').read_text()
    entry = f'"maps/{ID}.json"'
    if entry not in index:  # one line after S_field_road's, so another session's edits to the file stay as they are
        anchor = '  "maps/S_field_road.json",\n'
        assert anchor in index
        (GFX / 'index.json').write_text(index.replace(anchor, anchor + f'  {entry},\n', 1))
    subprocess.run(['go', 'run', './cmd/_walkmap', '-fmt', ID], cwd=GFX.parents[1], check=True)
    print(ID, art['size'], len(obj), 'objects')
