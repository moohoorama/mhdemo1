#!/usr/bin/env python3
"""Generate two Shu-atmosphere scene maps for 31r Luocheng/Luofengpo:
  1) S_shu_fork: Shu mountain pass fork (c31r-horse / c31r-h02) — towering slate cliffs, bamboo groves,
     mountain pines, mossy boulders, and a dirt mountain road splitting into the main road and narrow gorge trail.
  2) S_fushui_camp: Fortified Shu mountain camp at Fushui Pass (c31r-after / c31r-z04) — slate cliff backdrop,
     bamboo & pine perimeter, command tent, map table, braziers, watchtower, weapon racks, and open mourning yard.
"""
import json
import random
from pathlib import Path

GFX = Path(__file__).resolve().parents[2] / "assets/graphics"


def register_map(map_id):
    idx_path = GFX / "index.json"
    idx = json.load(open(idx_path))
    rel = f"maps/{map_id}.json"
    if rel not in idx["maps"]:
        idx["maps"].append(rel)
        json.dump(idx, open(idx_path, "w"), ensure_ascii=False, indent=1)


def build_shu_fork():
    W, H = 20, 18
    cols, rows = W * 2, H * 2
    rnd = random.Random(3101)
    ground = [["."] * cols for _ in range(rows)]
    for V in range(rows):
        v = V / 2.0
        for U in range(cols):
            u = U / 2.0
            # Main Shu dirt road running NW->SE around v = 8.5..10.5
            if 8.2 <= v <= 10.6:
                ground[V][U] = "d"
            # Narrow rocky side trail branching SW (+v) from u = 10..11.5
            elif v > 10.2 and 9.4 <= u <= 11.4:
                ground[V][U] = "d"
            # Trodden gravel verges
            elif (7.5 <= v <= 11.3 or (v > 10.0 and 8.8 <= u <= 12.0)) and rnd.random() < 0.28:
                ground[V][U] = "d"

    objs = []
    # Lush Shu bamboo groves & mountain pines (keep center fork u=7..14, v=7..16 completely unobstructed!)
    trees = [
        ("stree_bamboo_0", 3, 3), ("stree_bamboo_1", 5, 4), ("stree_pine_0", 7, 3),
        ("stree_bamboo_0", 4, 5), ("stree_bamboo_1", 6, 6), ("stree_bamboo_0", 14, 5),
        ("stree_bamboo_1", 15, 6), ("stree_pine_0", 9, 4), ("stree_pine_1", 12, 5),
        ("stree_pine_1", 11, 2), ("stree_bamboo_0", 16, 3), ("stree_pine_0", 17, 4),
        ("stree_bamboo_0", 3, 12), ("stree_bamboo_1", 5, 13), ("stree_pine_0", 4, 15),
        ("stree_bamboo_0", 16, 12), ("stree_pine_1", 17, 10),
        ("stree_bamboo_0", 2, 7), ("stree_pine_1", 17, 7),
    ]
    for name, u, v in trees:
        objs.append([name, u * 2, v * 2])

    # Mossy boulders & road markers near the fork
    for name, u, v in [("rock_pile_0", 8, 7), ("rock_pile_1", 13, 11), ("rock_pile_0", 6, 11), ("rock_pile_1", 14, 7)]:
        objs.append([name, u * 2, v * 2])

    art = {
        "id": "S_shu_fork",
        "name": "촉도 갈림길",
        "format": 2,
        "size": [W, H],
        "origin": [0, 0],
        "grass": {"hue": 8, "sat": 1.15, "val": 0.84},  # deep lush Shu highland green
        "ground": ["".join(r) for r in ground],
        "objects": objs,
    }
    json.dump(art, open(GFX / "maps/S_shu_fork.json", "w"), ensure_ascii=False, separators=(",", ":"))
    register_map("S_shu_fork")
    print("Built S_shu_fork.json")


def build_fushui_camp():
    W, H = 22, 18
    cols, rows = W * 2, H * 2
    rnd = random.Random(3102)
    ground = [["."] * cols for _ in range(rows)]
    for V in range(rows):
        v = V / 2.0
        for U in range(cols):
            u = U / 2.0
            # Fortified dirt camp courtyard (u=5..17, v=5..14) + south approach road
            if (5.0 <= u <= 17.0 and 5.0 <= v <= 14.0) or (9.5 <= u <= 12.5 and v >= 13.5):
                ground[V][U] = "d"
            elif 4.5 <= u <= 17.5 and 4.5 <= v <= 14.5 and rnd.random() < 0.25:
                ground[V][U] = "d"

    # Authentic Shu timber/bamboo palisade walls (bashu_fence)
    walls = [
        ["bashu_fence", [10, 10], [34, 10]],
        ["bashu_fence", [10, 10], [10, 28]],
        ["bashu_fence", [34, 10], [34, 28]],
        ["bashu_fence", [10, 28], [19, 28]],
        ["bashu_fence", [25, 28], [34, 28]],
    ]

    objs = [
        # Shu bamboo/pine perimeter (no sc_mtn_* tiles)
        ["stree_bamboo_0", 6, 6], ["stree_bamboo_1", 12, 4], ["stree_pine_1", 30, 4],
        ["stree_bamboo_0", 36, 6], ["stree_bamboo_1", 38, 12], ["stree_bamboo_0", 38, 20],
        ["stree_pine_0", 4, 14], ["stree_pine_1", 6, 30], ["stree_bamboo_1", 34, 32],
        ["stree_pine_0", 16, 4], ["stree_bamboo_0", 24, 4],
        # Command tent & Shu camp structures (leaving u=9..13, v=8..13 completely open for actors!)
        ["command_tent", 22, 12],
        ["command_flag", 18, 13],
        ["command_flag", 26, 13],
        ["map_table", 22, 16],
        ["brazier", 17, 17],
        ["brazier", 27, 17],
        ["tent_round", 14, 15],
        ["tent_round", 30, 15],
        ["weapon_rack", 14, 21],
        ["armor_stand", 30, 21],
        ["grain_sack", 13, 25],
        ["grain_cart", 29, 25],
        ["watchtower", 12, 27],
        ["watchtower", 32, 27],
        ["antler_barrier_v", 17, 30],
        ["antler_barrier_v", 27, 30],
    ]

    art = {
        "id": "S_fushui_camp",
        "name": "부수관 촉 진영",
        "format": 2,
        "size": [W, H],
        "origin": [0, 0],
        "grass": {"hue": 8, "sat": 1.15, "val": 0.84},
        "ground": ["".join(r) for r in ground],
        "walls": walls,
        "objects": objs,
    }
    json.dump(art, open(GFX / "maps/S_fushui_camp.json", "w"), ensure_ascii=False, separators=(",", ":"))
    register_map("S_fushui_camp")
    print("Built S_fushui_camp.json")


if __name__ == "__main__":
    build_shu_fork()
    build_fushui_camp()
