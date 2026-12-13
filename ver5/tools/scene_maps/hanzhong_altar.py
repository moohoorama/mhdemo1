#!/usr/bin/env python3
"""Make S_hanzhong_altar: the grand outdoor altar at 면양 (한중왕 즉위 대단장, chapter 34v & 37r).

  python3 ver5/tools/scene_maps/hanzhong_altar.py

Format 2 (internal/scenemap): 33 x 56 game cells (u = 0..32, central spine u = 16; v = 0..55), with generous
padding (MU = 8, MV = 12 north / 6 south -> origin [-16, -24]) so mountains, pines and flag forests clear the
4-tier concentric altar cleanly from all four viewer turns (TestLevelsCoverOnlyWhatStandsBehind).
"""
import json
import math
import subprocess
from pathlib import Path

GFX = Path(__file__).resolve().parents[2] / 'assets/graphics'
ID = 'S_hanzhong_altar'

W, H = 33, 56
MU_W, MU_E = 8, 8
MV_N, MV_S = 11, 5
ou, ov = -2 * MU_W, -2 * MV_N
cols = 2 * (W + MU_W + MU_E)
rows = 2 * (H + MV_N + MV_S)

ground = [['.'] * cols for _ in range(rows)]
height = [['0'] * cols for _ in range(rows)]


def set_g(u0, u1, v0, v1, ch):
    for V in range(v0, v1 + 1):
        for U in range(u0, u1 + 1):
            if 0 <= U - ou < cols and 0 <= V - ov < rows:
                ground[V - ov][U - ou] = ch


def set_h(u0, u1, v0, v1, ch):
    for V in range(v0, v1 + 1):
        for U in range(u0, u1 + 1):
            if 0 <= U - ou < cols and 0 <= V - ov < rows:
                height[V - ov][U - ou] = ch


# 1. South military assembly ground (v = 27..55)
set_g(-4, 69, 54, 115, 'd')
# 7-cell stone-paved avenue (u = 13..19 -> U = 26..39) running to the south board edge
set_g(26, 39, 54, rows + ov - 1, 'i')

# 2. Mid officials stone plaza (u = 2..30, v = 14..26)
set_g(0, 65, 26, 54, 'd')
set_g(4, 61, 28, 53, 'i')

# 3. Concentric 4-Tier Imperial Stone Altar (0 -> 8 -> 16 -> 24 -> 32px, every step = 8px!)
# Tier 1 outer plinth ('1', lift 8): u = 6..26, v = 0..13 -> U = 12..53, V = 0..27
set_g(12, 53, 0, 27, 'i')
set_h(12, 53, 0, 27, '1')
# Tier 1 central imperial stairs ('c', lift 8) at V = 27 (odd row, matching Tiers 2/3/4 so floor_carpet aligns!)
set_h(30, 35, 27, 27, 'c')

# Tier 2 lower terrace ('9', lift 16 + altar_rail): u = 8..24, v = 1..11 -> U = 16..49, V = 2..23
set_g(16, 49, 2, 23, 'i')
set_h(16, 49, 2, 23, '9')
# Tier 2 central stairs ('d', lift 16, opens Tier 2 rail cleanly)
set_h(30, 35, 23, 23, 'd')

# Tier 3 upper terrace ('a', lift 24 + altar_rail): u = 10..22, v = 2..9 -> U = 20..45, V = 4..19
set_g(20, 45, 4, 19, 'i')
set_h(20, 45, 4, 19, 'a')
# Tier 3 central stairs ('e', lift 24, opens Tier 3 rail cleanly)
set_h(30, 35, 19, 19, 'e')

# Tier 4 grand summit ('b', lift 32 + altar_rail): u = 12..20, v = 3..7 -> U = 24..41, V = 6..15
set_g(24, 41, 6, 15, 'i')
set_h(24, 41, 6, 15, 'b')
# Tier 4 central stairs ('f', lift 32, opens Tier 4 rail cleanly)
set_h(30, 35, 15, 15, 'f')

# 4. Grand 3-cell Imperial Red Carpet (C) along u = 15..17 (U = 30..35) from v = 47 up to summit!
set_g(30, 35, 8, 95, 'C')
# Summit focal carpet (u = 14..18, v = 4..6 -> U = 28..37, V = 8..13)
set_g(28, 37, 8, 13, 'C')

objects = []


def put(name, u, v, dx=0, dy=0):
    U = math.floor(2 * u + 1)
    V = math.floor(2 * v + 1)
    x = math.floor((u - v) * 32 + 0.5)
    y = math.floor((u + v + 1) * 16 + 0.5)
    ox = x - 16 * (U - V) + dx
    oy = y - 8 * (U + V + 1) + dy
    if ox or oy:
        objects.append([name, U, V, ox, oy])
    else:
        objects.append([name, U, V])


# Tier 4 Summit Ceremonial Props (lift 32 — highest level, tall flags/canopy never collide with anything higher!)
put('han_king_canopy', 16.0, 3.3)
put('altar_offering_table', 16.0, 4.1)
put('shu_great_banner', 12.6, 3.5)
put('shu_great_banner', 19.4, 3.5)
put('shu_great_banner', 12.6, 6.8)
put('shu_great_banner', 19.4, 6.8)
put('candle_stand', 13.7, 3.6)
put('candle_stand', 18.3, 3.6)
put('ceremonial_ding', 14.0, 6.8)
put('ceremonial_ding', 18.0, 6.8)
put('brazier', 13.0, 6.0)
put('brazier', 19.0, 6.0)

# Tier 3, 2, 1 Terraces: low ceremonial braziers only (clear of upper tier tops from every viewer turn!)
put('brazier', 10.6, 9.0)
put('brazier', 21.4, 9.0)
put('brazier', 8.6, 11.0)
put('brazier', 23.4, 11.0)
put('brazier', 6.8, 13.0)
put('brazier', 25.2, 13.0)
put('brazier', 13.2, 13.0)
put('brazier', 18.8, 13.0)

# Outdoor Ceremonial Flag Forest flanking the altar (far outside the 4-tier footprint: u <= 1 or u >= 31)
for v in (4.0, 8.5, 13.0):
    put('shu_great_banner', 0.5, v)
    put('shu_great_banner', 31.5, v)
    put('banner', -1.8, v + 1.5)
    put('banner', 33.8, v + 1.5)

# Mid-plaza ceremonial lamps, braziers & banners flanking the 128 officials (v >= 17 clears Tier 1!)
for v in (18.0, 21.5, 25.0):
    put('brazier', 1.6, v)
    put('brazier', 30.4, v)
    put('shu_great_banner', 0.2, v)
    put('shu_great_banner', 31.8, v)
    put('lantern', 13.8, v)
    put('lantern', 18.2, v)

# South Army Field — Flags & Braziers positioned cleanly in legion block aisles!
for v in (28.0, 31.5, 34.0, 38.0, 41.0, 45.0, 48.0, 52.0, 55.0):
    put('brazier', 13.6, v)
    put('brazier', 18.4, v)

for v in (27.2, 34.0, 41.0, 48.0, 55.0):
    put('shu_great_banner', 12.2, v)
    put('shu_great_banner', 19.8, v)
    put('command_flag', 7.5, v)
    put('command_flag', 24.5, v)
    put('banner', 2.5, v)
    put('banner', 29.5, v)

# Outer Encampment Tents (far flanks)
for v in (22, 27, 32, 37, 42, 47, 52):
    put('tent', -4.2, v)
    put('tent', 36.2, v)
for v in (15, 19):
    put('command_tent', -4.5, v)
    put('command_tent', 36.5, v)

# North Hanzhong Great Mountain Range backdrop (set well north at v <= -7 to clear altar from all 4 turns!)
for name, u, v in (
    ('sc_mtn_cliff_0', -5.0, -7.0),
    ('sc_mtn_peak_0', 0.5, -8.5),
    ('sc_mtn_ridge_0', 6.5, -9.0),
    ('sc_mtn_peak_1', 11.5, -8.5),
    ('sc_mtn_huge_0', 16.0, -9.5),
    ('sc_mtn_peak_2', 21.0, -8.5),
    ('sc_mtn_ridge_0', 26.5, -9.0),
    ('sc_mtn_peak_0', 31.5, -8.5),
    ('sc_mtn_cliff_1', 37.0, -7.0),
):
    put(name, u, v)

# Pines & broad trees framing north mountain foot & outer flanks (all clear of altar)
pines = [
    (-5.5, 4), (-5.5, 10), (-3.5, -2.0), (0.0, -5.0), (5.0, -6.2), (10.5, -6.5),
    (21.5, -6.5), (27.0, -6.2), (32.0, -5.0), (35.5, -2.0), (37.5, 4), (37.5, 10),
    (-3.0, 57.5), (2.0, 58), (7.0, 58.5), (25.0, 58.5), (30.0, 58), (35.0, 57.5),
]
for i, (u, v) in enumerate(pines):
    name = 'stree_pine_0' if i % 3 == 0 else ('stree_pine_1' if i % 3 == 1 else 'stree_broad_0')
    put(name, u, v)

art = {
    'id': ID,
    'name': '면양 · 한중왕 즉위 대단장',
    'format': 2,
    'size': [W, H],
    'origin': [ou, ov],
    'ground': [''.join(r) for r in ground],
    'height': [''.join(r) for r in height],
    'objects': objects,
}

if __name__ == '__main__':
    out_path = GFX / f'maps/{ID}.json'
    out_path.write_text(json.dumps(art, ensure_ascii=False, indent=1) + '\n')
    index_path = GFX / 'index.json'
    index = json.loads(index_path.read_text())
    rel = f'maps/{ID}.json'
    if rel not in index['maps']:
        index['maps'].append(rel)
        index_path.write_text(json.dumps(index, ensure_ascii=False, indent=1) + '\n')
    subprocess.run(['go', 'run', './cmd/_mapfmt', str(out_path)], cwd=GFX.parents[1], check=True)
    print(f'Built {ID}: {W}x{H}, {len(objects)} objects')
