#!/usr/bin/env python3
"""Build the dedicated Title Reel maps for 십상시의 난:
  (Cut 1 eunuchs1 uses the existing S_title_luoyang map's NE walled palace gate directly.)
  2. S_title_eunuchs_palace : long SW (+v) -> NE (-v) imperial palace outdoor garden road lit by lanterns (no ground fire)
  3. S_title_eunuchs_hall   : Y-shaped imperial palace interior using solid 3D imperial indoor wall height blocks
                              (height '8' / ground 'I', iwall) that physically occlude the upper corridor behind the wall
  4. S_title_eunuchs_escape : towering height-4 Luoyang city wall (like S_changshe_wall) in SW with an open city gate
                              (sgate_open) visible on its SW face -> night road NE -> wide plain for Dong Zhuo's army

  python3 ver5/tools/scene_maps/title_eunuchs.py
"""
import json
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
MAPS = ROOT / 'assets/graphics/maps'


def write_map(art):
    p = MAPS / f"{art['id']}.json"
    p.write_text(json.dumps(art, ensure_ascii=False, indent=1) + '\n')
    print('wrote', p.name, art['size'], len(art['objects']), 'objects')


def make_grid(W, H, M, fill_ch='.', fill_h='0'):
    cols, rows = 2 * (W + 2 * M), 2 * (H + 2 * M)
    ground = [[fill_ch] * cols for _ in range(rows)]
    height = [[fill_h] * cols for _ in range(rows)]

    def fill(u0, v0, u1, v1, ch, h=None):
        for v in range(v0, v1 + 1):
            for u in range(u0, u1 + 1):
                for j in (0, 1):
                    for i in (0, 1):
                        V, U = 2 * (v + M) + j, 2 * (u + M) + i
                        if 0 <= V < rows and 0 <= U < cols:
                            if ch is not None:
                                ground[V][U] = ch
                            if h is not None:
                                height[V][U] = h

    return cols, rows, ground, height, fill


def build_palace_path():
    # Cut 2: Long SW (+v) -> NE (-v) imperial palace outdoor garden road lit by palace lanterns (NO ground fires)
    W, H, M = 14, 38, 14
    cols, rows, ground, height, fill = make_grid(W, H, M, '.')

    # Imperial palace paved road running straight SW (+v) -> NE (-v) along u=4..9
    fill(4, -M, 9, H + M - 1, 'P')
    # Crimson carpet strip down the center (u=6..7)
    fill(6, 2, 7, H + M - 1, 'C')
    # Wide garden courtyard pockets where ambush & surrounding eunuchs wait (u=1..3 and u=10..12)
    fill(1, 13, 3, 27, 'P')
    fill(10, 13, 12, 27, 'P')
    # Upper-right inner palace terrace (v=-4..5)
    fill(2, -4, 11, 5, 'P')

    obj = []
    def put(name, u, v, dx=0, dy=0):
        o = [name, int(2 * u + 1), int(2 * v + 1)]
        if dx or dy:
            o += [dx, dy]
        obj.append(o)

    # Palace garden red pillars & warm lanterns lining the avenue (replacing all ground fires)
    for v in range(6, 36, 4):
        if not (15 <= v <= 26):
            put('pillar_red', 3, v, 0, -4)
            put('pillar_red', 10, v, 0, -4)
            put('lantern', 3, v + 1, 0, 0)
            put('lantern', 10, v + 1, 0, 0)
    # Courtyard perimeter lanterns lighting the ambush courtyard cleanly
    for u, v in ((1, 14), (12, 14), (1, 19), (12, 19), (1, 25), (12, 25)):
        put('lantern', u, v, 0, 0)

    # Upper-right real imperial palace building facade (v=2, matching S_luoyang's vermilion palace wall + grand palace_gate + inner palace halls)
    gate_su, wall_sv = 13, 4  # sub-tile u=13 (cell 6.5), v=4 (cell 2.0)
    for su in range(-4, 34):
        d = su - gate_su
        if abs(d) > 5:
            obj.append(['pwall_u', su, wall_sv])
        elif abs(d) == 5:
            obj.append(['pwall_u_gate_m' if d < 0 else 'pwall_u_gate_p', su, wall_sv])
    obj.append(['palace_gate', gate_su, wall_sv])
    # Imperial hall roofs rising behind the palace wall
    obj.append(['hall_u', 4, 0])
    obj.append(['hall_u', 22, 0])
    put('lantern', 4, 5, 0, 0)
    put('lantern', 9, 5, 0, 0)
    put('banner', 4, 4, 0, 0)
    put('banner', 9, 4, 0, 0)

    # Palace garden trees outside the courtyard
    for name, u, v in (
        ('stree_willow', -1, 10), ('stree_pine_1', -2, 20), ('stree_broad_1', -1, 29),
        ('stree_willow', 14, 10), ('stree_pine_0', 14, 20), ('stree_broad_0', 14, 29),
        ('stree_pine_1', 0, 4), ('stree_pine_0', 13, 4), ('stree_willow', 0, 35), ('stree_willow', 13, 35),
    ):
        put(name, u, v)

    write_map({
        'id': 'S_title_eunuchs_palace',
        'name': '황궁 야외 정원 길(십상시의 난)',
        'format': 2,
        'size': [W, H],
        'origin': [-2 * M, -2 * M],
        'grass': {'hue': -4, 'sat': 0.85, 'val': 0.72},
        'height': [''.join(r) for r in height],
        'ground': [''.join(r) for r in ground],
        'objects': obj,
    })


def build_palace_hall():
    # Cut 3: Y-shaped imperial hall interior built with SOLID 96px-tall imperial indoor wall height blocks
    #        (height='8', ground='I', faces='iwall'). The wall behind the Emperor (u=6..9, v<=8) and outer
    #        corridor walls rise as solid 3D blocks, physically occluding the upper corridor behind them.
    W, H, M = 16, 26, 12
    cols, rows, ground, height, fill = make_grid(W, H, M, fill_ch='I', fill_h='8')

    # Carve out walkable Y-shaped floor at height '0':
    #   - SW stem: u=5..10, v=12..25 (crimson carpet u=7..8)
    fill(5, 12, 10, 27, 'P', h='0')
    fill(7, 12, 8, 27, 'C', h='0')
    #   - Central throne junction: u=3..12, v=9..12 (crimson carpet u=6..9, v=9..11)
    fill(3, 9, 12, 12, 'P', h='0')
    fill(6, 9, 9, 11, 'C', h='0')
    #   - NW corridor (left branch of Y): u=3..5, v=-8..10
    fill(3, -8, 5, 10, 'P', h='0')
    #   - SE corridor (right branch of Y — escape path): u=10..12, v=-8..10
    fill(10, -8, 12, 10, 'P', h='0')
    # Note: u=6..9, v=-8..8 remains height='8', ground='I' (solid imperial palace wall directly behind the throne!)

    obj = []
    def put(name, u, v, dx=0, dy=0):
        o = [name, int(2 * u + 1), int(2 * v + 1)]
        if dx or dy:
            o += [dx, dy]
        obj.append(o)

    # Throne, incense braziers & warm palace lanterns along the corridors (kept clear of u=11..12 walk path)
    put('throne_u', 7, 9, 10, -6)
    put('incense', 6, 9, 0, -4)
    put('incense', 9, 9, 0, -4)
    for u, v in ((5, 13), (10, 13), (5, 18), (10, 18), (10, 6), (10, 2)):
        put('lantern', u, v, 0, 0)

    write_map({
        'id': 'S_title_eunuchs_hall',
        'name': '황궁 내전 Y자 복도(십상시의 난)',
        'format': 2,
        'size': [W, H],
        'origin': [-2 * M, -2 * M],
        'height': [''.join(r) for r in height],
        'ground': [''.join(r) for r in ground],
        'objects': obj,
    })


def build_escape_road():
    # Cut 4: Towering height-4 Luoyang city wall (matching S_changshe_wall) in SW (v=25..29)
    #        with an open city gate (sgate_open) visible on its SW face aligned with the road!
    W, H, M = 20, 36, 14
    cols, rows, ground, height, fill = make_grid(W, H, M, '.')

    # Dirt road heading NE from behind the towering wall (u=8..11)
    fill(8, -M, 11, 24, 'd')
    # Wide night plain at NE where Dong Zhuo's vanguard stretches off-screen
    fill(1, -M, 18, 14, 'd')
    # Inside Luoyang city behind the wall (SW, v >= 30): paved road leading into the SW gate
    fill(-M, 30, W + M - 1, H + M - 1, 'd')
    fill(8, 30, 11, H + M - 1, 'i')

    # Towering Luoyang city wall (v=25..29, height='4', ground='Q' — matching S_changshe_wall!)
    fill(-M, 25, W + M - 1, 29, 'Q', h='4')

    obj = []
    def put(name, u, v, dx=0, dy=0):
        o = [name, int(2 * u + 1), int(2 * v + 1)]
        if dx or dy:
            o += [dx, dy]
        obj.append(o)

    # Native baimen-style gate tower on top of the height-4 Luoyang wall + 4 native arched stone gate slices
    # flush in the SW (+v) face of the wall (exact same construction as S_baimen / xiapi_baimen.py!)
    import math
    def put_f(name, u, v):
        U, V = math.floor(2 * u + 1), math.floor(2 * v + 1)
        x, y = math.floor((u - v) * 32 + .5), math.floor((u + v + 1) * 16 + .5)
        dx, dy = x - 16 * (U - V), y - 8 * (U + V + 1)
        obj.append([name, U, V] + ([dx, dy] if dx or dy else []))

    aisle = 9.5
    put_f('baimen_tower', aisle, 25.9)
    for i in range(4):
        put_f(f'baimen_gate_{i}', aisle + (i - 1.5) / 2, 29.5)
    put('lantern', 7, 30, 0, 0)
    put('lantern', 12, 30, 0, 0)

    # Battlement lanterns, banners & braziers along the top edge of the high Luoyang wall (v=25)
    for u in range(0, 20, 3):
        put('lantern', u, 25, -4, 0)
    for u in (3, 9, 15):
        put('banner', u, 25, 2, 2)
    for u in (6, 13):
        put('brazier', u, 26, 0, -6)

    # Luoyang city rooftops inside the wall (SW, v=33..34, kept clear of the SW gate avenue u=7..12)
    for u in (1, 4, 15, 18):
        put('zhongyuan_mansion_4' if u % 2 else 'zhongyuan_mansion_4_r', u, 33, 0, -8)

    # Night roadside pines & bushes outside the road (between wall and plain)
    for name, u, v in (
        ('stree_pine_1', 3, 20), ('stree_pine_0', 15, 20), ('stree_bush_0', 5, 17),
        ('stree_bush_1', 14, 17), ('stree_pine_1', 1, 15), ('stree_pine_0', 17, 15),
        ('stree_bush_0', 4, 22), ('stree_bush_1', 15, 22),
    ):
        put(name, u, v)

    write_map({
        'id': 'S_title_eunuchs_escape',
        'name': '낙양성 밖 밤길(십상시의 난)',
        'format': 2,
        'size': [W, H],
        'origin': [-2 * M, -2 * M],
        'grass': {'hue': -8, 'sat': 0.78, 'val': 0.65},
        'height': [''.join(r) for r in height],
        'ground': [''.join(r) for r in ground],
        'objects': obj,
    })


if __name__ == '__main__':
    build_palace_path()
    build_palace_hall()
    build_escape_road()
