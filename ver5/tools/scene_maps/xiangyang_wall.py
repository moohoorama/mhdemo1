#!/usr/bin/env python3
"""Make S_xiangyang_wall, 양양's north wall at its gate seen from the wall's walk, with the field outside where 유비's
host and the folk of 번성 stand, are ridden down and fall back east (chapter 26, scene c26-start).

  python3 ver5/tools/scene_maps/xiangyang_wall.py

Format 2 (internal/scenemap). The view of S_wall_top (wall_top.py: a walk of height 4, faces rdwall, battlements rrim,
paved Q, running along u with the outside in the upper right, -v), with what that map lacks:

- a gate: the tower of 백문루 (baimen_tower) on the walk over cells u 7-8, and under it the passage's mouth in the inner
  face (baimen_gate_0..3). Men going out walk up the paved road inside (u 6-9, v 5 and on, out to the board's front
  edge), go in at the mouth (u 7-8, v 5) and come out behind the wall, where the battlements hide the ground for some
  four cells (v -1 .. -4);
- a moat (v -6 .. -5) kept those four cells clear of the wall so it shows over the battlements, and a plank bridge
  across it at u 7-8 (ground b, sbridge_v), the only way over;
- a far wider field: the board runs u -52 .. 84 and back to v -50, bare of trees wherever the fight goes (the riders
  come in from the far upper left, the host is pushed east along the moat), with trodden earth before the bridge and
  a road running north from it.
"""
import json
import math
import random
import subprocess
from pathlib import Path

GFX = Path(__file__).resolve().parents[2] / 'assets/graphics'
ID = 'S_xiangyang_wall'
W, H = 14, 5                 # game cells of the walk the picture is centred on (the walk runs the whole board)
U0, U1 = -52, 84             # game cells of board along the wall
BACK, FRONT = 50, 26         # game cells of board outside (-v) and inside (+v, past the walk)
GATE = (7, 8)                # the cells of the passage and the bridge
MOAT = (-6, -5)              # the moat's cells of v
rnd = random.Random(26)
obj = []


def put(name, u, v):
    """A prop at game-cell point (u, v) (a whole number is a cell's centre) as a small-tile anchor and offset."""
    U, V = math.floor(2 * u + 1), math.floor(2 * v + 1)
    x, y = math.floor((u - v) * 32 + .5), math.floor((u + v + 1) * 16 + .5)
    dx, dy = x - 16 * (U - V), y - 8 * (U + V + 1)
    obj.append([name, U, V] + ([dx, dy] if dx or dy else []))


cols, rows = 2 * (U1 - U0), 2 * (BACK + H + FRONT)
ground = [['.'] * cols for _ in range(rows)]
height = [['0'] * cols for _ in range(rows)]


def tile(U, V, g):
    """small tile (U, V): game cell u is small tiles 2u and 2u+1"""
    c, r = U - 2 * U0, V + 2 * BACK
    if 0 <= c < cols and 0 <= r < rows:
        ground[r][c] = g


def cell(u, v, g):
    """the four small tiles of game cell (u, v), where a person at whole (u, v) stands (tiles 2u and 2u+1)"""
    for dU in (0, 1):
        for dV in (0, 1):
            tile(2 * u + dU, 2 * v + dV, g)


# the walk: cells v 0 .. 4
for V in range(2 * H):
    for U in range(2 * U0, 2 * U1):
        tile(U, V, 'Q')
        height[V + 2 * BACK][U - 2 * U0] = '4'

# outside: grass worn to earth where armies and carts have stood before the gate, a road north from the bridge
for V in range(-2 * BACK, 0):
    for U in range(2 * U0, 2 * U1):
        u, v = U / 2, V / 2
        cu = 8 + 1.5 * math.sin(v * .16)
        road = abs(u - cu) < 1.4 and v < MOAT[0]
        n = math.sin(U * .31 + V * .23) + math.sin(U * .13 - V * .29) + math.sin(U * .05 + V * .07) + rnd.random() * .8
        worn = n > 1.25 - max(0, 1.6 - math.hypot((u - 8) / 22, (v + 14) / 12)) * 1.1
        tile(U, V, 'd' if road or worn else '.')
for v in range(-4, 0):                      # the wall's foot, out of sight under the battlements
    for u in range(U0, U1):
        cell(u, v, 'd')
for v in range(MOAT[0], MOAT[1] + 1):
    for u in range(U0, U1):
        cell(u, v, 'b' if u in GATE else '~')
for V in range(2 * MOAT[0], 2 * MOAT[1] + 2):
    for u in GATE:
        obj.append(['sbridge_v', 2 * u, V]), obj.append(['sbridge_v', 2 * u + 1, V])

# inside: the town's earth under the wall and the paved road up to the gate
for V in range(2 * H, 2 * (H + FRONT)):
    for U in range(2 * U0, 2 * U1):
        tile(U, V, 'i' if 12 <= U <= 19 else 'd')

# the gate tower over the passage, the passage's mouth in the inner face, banners along the battlements
put('baimen_tower', 7.5, .9)
for i in range(4):
    put(f'baimen_gate_{i}', 7.5 + (i - 1.5) / 2, H - .5)
for u in (-22.5, -14.5, -6.5, -1.5, 3.5, 11.5, 16.5, 21.5, 29.5, 37.5, 45.5):
    put('banner', u, -.3)
put('command_flag', 4.5, -.45), put('command_flag', 10.5, -.45)
for u, v in ((-9.5, 4.4), (-8.5, 4.45), (-3.5, 4.4), (19.5, 4.4), (20.5, 4.45), (27.5, 4.4)):
    put('grain_sack', u, v)
put('weapon_rack', -5, 4.3), put('weapon_rack', 17.5, 4.3), put('water_jar', 14.5, 4.4), put('water_jar', 23.7, 4.4)

# roofs of the town under the wall, clear of the gate road
for u in range(U0 + 3, U1 - 2, 5):
    if not 2 <= u <= 13:
        put(rnd.choice(['house_tile', 'house_tile_x']), u + rnd.choice([0, .5]), 8.5 + rnd.choice([0, .5]))
for u in range(U0 + 5, U1 - 2, 6):
    if not 1 <= u <= 14:
        put(rnd.choice(['house_tile', 'house_tile_x', 'house_thatch']), u, 13 + rnd.choice([0, .5, 1]))

# trees only where nobody rides or runs: far back beyond the field, and their crowns over the battlements far along the wall
for u in range(U0 + 2, U1 - 1, 4):
    if rnd.random() < .8:
        put(rnd.choice(['stree_broad_0', 'stree_broad_1', 'stree_pine_0', 'stree_pine_1']), u + rnd.random() * 2, -BACK + 1 + rnd.random() * 2)
for u in (-44, -37.5, -30, 33, 41, 48.5, 56):
    put(rnd.choice(['stree_broad_0', 'stree_broad_1', 'stree_willow']), u, -3.5)

art = {'id': ID, 'name': '양양 성벽 위', 'format': 2, 'size': [W, H], 'origin': [2 * U0, -2 * BACK],
       'ground': [''.join(r) for r in ground], 'height': [''.join(r) for r in height], 'objects': obj}

if __name__ == '__main__':
    json.dump(art, open(GFX / f'maps/{ID}.json', 'w'), ensure_ascii=False, indent=1)
    index = (GFX / 'index.json').read_text()
    entry = f'"maps/{ID}.json"'
    if entry not in index:  # one line after S_wall_top's, so another session's edits to the file stay as they are
        anchor = '  "maps/S_wall_top.json",\n'
        assert anchor in index
        (GFX / 'index.json').write_text(index.replace(anchor, anchor + f'  {entry},\n', 1))
    subprocess.run(['go', 'run', './cmd/_walkmap', '-fmt', ID], cwd=GFX.parents[1], check=True)
    print(ID, art['size'], len(obj), 'objects')
