#!/usr/bin/env python3
"""Build the two new Title Reel maps for 동탁의 죽음 (Cut B reuses S_title_eunuchs_palace):
  1. S_title_dongzhuo_garden  : Fengyi Pavilion (봉의정) imperial garden — pavilion, plum blossoms, willows,
                                stone court, SW approach path for Dong Zhuo, and NW escape path away from him
  2. S_title_dongzhuo_changan : Outside Chang'an's towering height-4 city wall (native baimen_tower + baimen_gate_0..3)
                                with city roofs behind the wall and a wide battle plain in front for Lu Bu vs Li Jue

  python3 ver5/tools/scene_maps/title_dongzhuo.py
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


def build_fengyi_garden():
    # Cut A: Fengyi Pavilion garden (봉의정)
    W, H, M = 16, 16, 14
    cols, rows, ground, height, fill = make_grid(W, H, M, '.')

    # Central stone pavilion court (u=5..10, v=5..10)
    fill(5, 5, 10, 10, 'P')
    # SW entrance lane (Dong Zhuo approaches from SW, u=7..8, v=11..22)
    fill(7, 11, 8, 22, 'P')
    # NW escape lane (Lu Bu flees AWAY from Dong Zhuo toward NW, u=-6..4, v=5..7)
    fill(-6, 5, 4, 7, 'P')

    obj = []
    def put(name, u, v, dx=0, dy=0):
        o = [name, int(2 * u + 1), int(2 * v + 1)]
        if dx or dy:
            o += [dx, dy]
        obj.append(o)

    # Fengyi Pavilion at NE edge of court (u=8, v=3)
    put('pavilion', 8, 3, 0, -4)
    # Garden plum blossoms, willows, rocks & lanterns framing the court (kept clear of NW escape lane v=5..7!)
    for name, u, v in (
        ('stree_plum_1', 4, 3), ('stree_plum_1', 12, 5), ('stree_willow', 12, 9),
        ('stree_willow', 3, 10), ('stree_pine_1', 11, 13), ('stree_broad_1', 4, 13),
        ('taihu_rock', 5, 4), ('taihu_rock', 11, 7),
        ('stree_plum_1', 0, 3), ('stree_willow', 0, 9), ('stree_pine_0', 14, 3),
    ):
        put(name, u, v)
    for u, v in ((5, 10), (10, 10), (6, 13), (9, 13), (3, 4), (10, 4)):
        put('lantern', u, v)

    write_map({
        'id': 'S_title_dongzhuo_garden',
        'name': '봉의정 정원(동탁의 죽음)',
        'format': 2,
        'size': [W, H],
        'origin': [-2 * M, -2 * M],
        'grass': {'hue': 2, 'sat': 0.90, 'val': 0.85},
        'height': [''.join(r) for r in height],
        'ground': [''.join(r) for r in ground],
        'objects': obj,
    })


def build_changan_field():
    # Cut C: Outside Chang'an's towering height-4 city wall (native baimen_tower + baimen_gate_0..3)
    W, H, M = 24, 28, 14
    cols, rows, ground, height, fill = make_grid(W, H, M, '.')

    # Inside Chang'an behind the wall (NE, v <= 2)
    fill(-M, -M, W + M - 1, 2, 'd')
    # Towering Chang'an city wall (v=3..7, height='4', ground='Q')
    fill(-M, 3, W + M - 1, 7, 'Q', h='4')
    # Road emerging from Chang'an gate (u=10..13, v=8..H+M-1)
    fill(10, 8, 13, H + M - 1, 'd')
    # Broad battlefield plain in front of the wall (u=4..22, v=10..22) + SE escape road (u=14..W+M-1, v=11..15)
    fill(4, 10, 22, 22, 'd')
    fill(14, 11, W + M - 1, 15, 'd')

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

    # Native baimen-style gate tower & SW arched gate flush in the height-4 Chang'an wall
    aisle = 11.5
    put_f('baimen_tower', aisle, 3.9)
    for i in range(4):
        put_f(f'baimen_gate_{i}', aisle + (i - 1.5) / 2, 7.5)

    # Battlement banners & lanterns along the wall top
    for u in range(2, 22, 4):
        put('lantern', u, 3, -4, 0)
    for u in (5, 8, 15, 18):
        put('banner', u, 3, 2, 2)

    # City rooftops inside Chang'an behind the wall (where fire rises!)
    for u in (4, 9, 14, 19):
        put('zhongyuan_mansion_4' if u % 2 else 'zhongyuan_mansion_4_r', u, 0, 0, -8)

    # Roadside trees outside the battlefield plain
    for name, u, v in (
        ('stree_pine_1', 2, 12), ('stree_pine_0', 2, 19),
        ('stree_broad_0', 23, 9), ('stree_pine_1', 23, 19),
    ):
        put(name, u, v)

    write_map({
        'id': 'S_title_dongzhuo_changan',
        'name': '장안성 앞(동탁의 죽음)',
        'format': 2,
        'size': [W, H],
        'origin': [-2 * M, -2 * M],
        'grass': {'hue': -6, 'sat': 0.80, 'val': 0.72},
        'height': [''.join(r) for r in height],
        'ground': [''.join(r) for r in ground],
        'objects': obj,
    })


if __name__ == '__main__':
    build_fengyi_garden()
    build_changan_field()
