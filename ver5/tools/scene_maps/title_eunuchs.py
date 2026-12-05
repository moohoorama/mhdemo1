#!/usr/bin/env python3
"""Build the four dedicated Title Reel maps for 십상시의 난 (A/B/C/D):
  1. S_title_eunuchs_gate   : S_title_luoyang's avenue & grand NE palace_gate, with B's imperial palace garden
                              (crimson carpet, red pillars, lanterns, garden trees) visible behind the palace wall
  2. S_title_eunuchs_palace : long SW (+v) -> NE (-v) imperial palace outdoor garden road lit by lanterns,
                              ending at a continuous edge-to-edge vermilion palace wall + grand palace_gate + inner halls
  3. S_title_eunuchs_hall   : Y-shaped imperial palace interior using solid 3D imperial indoor wall height blocks
                              (height '8' / ground 'I', iwall) with extra-long NE corridors so nobody reaches the end
  4. S_title_eunuchs_escape : towering height-4 Luoyang city wall with native S_baimen gate tower & SW arched gate
                              -> night road NE -> wide plain for Dong Zhuo's army

  python3 ver5/tools/scene_maps/title_eunuchs.py
"""
import json
import math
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


def build_palace_gate():
    # Cut A: Clone S_title_luoyang and replace the area behind the NE palace wall (V < 4) with B's imperial palace garden
    # (grass, stone path, crimson carpet continuing straight NE from palace_gate at su=28, red pillars, lanterns, garden trees)
    art = json.load(open(MAPS / 'S_title_luoyang.json'))
    art['id'] = 'S_title_eunuchs_gate'
    art['name'] = '낙양 황궁 앞(십상시의 난)'
    ou, ov = art['origin']
    grid = [list(r) for r in art['ground']]
    rows, cols = len(grid), len(grid[0])

    def set_sub(su, sv, ch):
        r, c = sv - ov, su - ou
        if 0 <= r < rows and 0 <= c < cols:
            grid[r][c] = ch

    # Behind the palace wall (sv <= 3): garden grass on sides, paved imperial avenue (su=23..33), crimson carpet (su=26..30)
    for sv in range(ov, 4):
        for su in range(ou, ou + cols):
            if 26 <= su <= 30:
                set_sub(su, sv, 'C')
            elif 23 <= su <= 33:
                set_sub(su, sv, 'P')
            else:
                set_sub(su, sv, '.')
    art['ground'] = [''.join(r) for r in grid]

    # Remove the old courtyard halls right behind the wall (sv < 4) and add B-style palace garden props
    objs = [o for o in art['objects'] if not (o[2] < 4 and o[0] in ('hall_u', 'pavilion'))]
    for sv in (-2, -8, -14):
        objs.append(['pillar_red', 22, sv, 0, -4])
        objs.append(['pillar_red', 34, sv, 0, -4])
        objs.append(['lantern', 22, sv + 2, 0, 0])
        objs.append(['lantern', 34, sv + 2, 0, 0])
    for name, su, sv in (
        ('stree_willow', 16, -2), ('stree_pine_1', 40, -2),
        ('stree_broad_1', 14, -10), ('stree_willow', 42, -10),
        ('stree_pine_0', 18, -16), ('stree_pine_1', 38, -16),
    ):
        objs.append([name, su, sv])
    art['objects'] = objs
    write_map(art)


def build_palace_path():
    # Cut B: Long SW (+v) -> NE (-v) imperial palace outdoor garden road lit by palace lanterns (NO ground fires)
    W, H, M = 14, 38, 14
    cols, rows, ground, height, fill = make_grid(W, H, M, '.')

    fill(4, -M, 9, H + M - 1, 'P')
    fill(6, 2, 7, H + M - 1, 'C')
    fill(1, 13, 3, 27, 'P')
    fill(10, 13, 12, 27, 'P')
    fill(2, -4, 11, 5, 'P')

    obj = []
    def put(name, u, v, dx=0, dy=0):
        o = [name, int(2 * u + 1), int(2 * v + 1)]
        if dx or dy:
            o += [dx, dy]
        obj.append(o)

    for v in range(6, 36, 4):
        if not (15 <= v <= 26):
            put('pillar_red', 3, v, 0, -4)
            put('pillar_red', 10, v, 0, -4)
            put('lantern', 3, v + 1, 0, 0)
            put('lantern', 10, v + 1, 0, 0)
    for u, v in ((1, 14), (12, 14), (1, 19), (12, 19), (1, 25), (12, 25)):
        put('lantern', u, v, 0, 0)

    # Continuous edge-to-edge vermilion imperial palace wall (su=-28..56, never cut off in the vignette!) + grand palace_gate
    gate_su, wall_sv = 13, 4
    for su in range(-28, 56):
        d = su - gate_su
        if abs(d) > 5:
            obj.append(['pwall_u', su, wall_sv])
        elif abs(d) == 5:
            obj.append(['pwall_u_gate_m' if d < 0 else 'pwall_u_gate_p', su, wall_sv])
    obj.append(['palace_gate', gate_su, wall_sv])
    obj.append(['hall_u', 4, 0])
    obj.append(['hall_u', 22, 0])
    put('lantern', 4, 5, 0, 0)
    put('lantern', 9, 5, 0, 0)
    put('banner', 4, 4, 0, 0)
    put('banner', 9, 4, 0, 0)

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
    # Cut C: Y-shaped imperial hall interior with SOLID 96px imperial indoor walls (iwall, height '8')
    #        and EXTRA-LONG NE corridors (down to v=-24) so nobody reaches the end before fade-out!
    W, H, M = 16, 26, 26
    cols, rows, ground, height, fill = make_grid(W, H, M, fill_ch='I', fill_h='8')

    # SW stem
    fill(5, 12, 10, 27, 'P', h='0')
    fill(7, 12, 8, 27, 'C', h='0')
    # Central throne junction
    fill(3, 9, 12, 12, 'P', h='0')
    fill(6, 9, 9, 11, 'C', h='0')
    # Extra-long NW & SE corridors (v=-24..10) so walking characters never reach the corridor end before fade-out
    fill(3, -24, 5, 10, 'P', h='0')
    fill(10, -24, 12, 10, 'P', h='0')

    obj = []
    def put(name, u, v, dx=0, dy=0):
        o = [name, int(2 * u + 1), int(2 * v + 1)]
        if dx or dy:
            o += [dx, dy]
        obj.append(o)

    put('throne_u', 7, 9, 10, -6)
    put('incense', 6, 9, 0, -4)
    put('incense', 9, 9, 0, -4)
    for u, v in ((5, 13), (10, 13), (5, 18), (10, 18), (10, 6), (10, 2), (10, -2), (10, -6), (10, -10)):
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
    # Cut D: Towering height-4 Luoyang city wall with native S_baimen gate tower & SW arched gate
    W, H, M = 20, 36, 14
    cols, rows, ground, height, fill = make_grid(W, H, M, '.')

    fill(8, -M, 11, 24, 'd')
    fill(1, -M, 18, 14, 'd')
    fill(-M, 30, W + M - 1, H + M - 1, 'd')
    fill(8, 30, 11, H + M - 1, 'i')
    fill(-M, 25, W + M - 1, 29, 'Q', h='4')

    obj = []
    def put(name, u, v, dx=0, dy=0):
        o = [name, int(2 * u + 1), int(2 * v + 1)]
        if dx or dy:
            o += [dx, dy]
        obj.append(o)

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

    for u in range(0, 20, 3):
        put('lantern', u, 25, -4, 0)
    for u in (3, 9, 15):
        put('banner', u, 25, 2, 2)
    for u in (6, 13):
        put('brazier', u, 26, 0, -6)

    for u in (1, 4, 15, 18):
        put('zhongyuan_mansion_4' if u % 2 else 'zhongyuan_mansion_4_r', u, 33, 0, -8)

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
    build_palace_gate()
    build_palace_path()
    build_palace_hall()
    build_escape_road()
