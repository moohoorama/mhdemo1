#!/usr/bin/env python3
"""Generate S_fancheng_camp.json — flooded Wei lowland camp north of Fancheng for 35v."""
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


def build_fancheng_camp():
    W, H = 22, 18
    cols, rows = W * 2, H * 2
    rnd = random.Random(3501)
    # Muddy rain-soaked camp ground with water pools around edges
    ground = [["."] * cols for _ in range(rows)]
    for V in range(rows):
        v = V / 2.0
        for U in range(cols):
            u = U / 2.0
            # Central muddy parade ground / dike path
            if 5.5 <= u <= 16.5 and 5.5 <= v <= 13.5:
                ground[V][U] = "d" if rnd.random() < 0.78 else "."
            # Flooded ditches / waterlogged lowland along SW and NW/SE edges
            elif v >= 14.5 or u <= 3.0 or u >= 19.0:
                ground[V][U] = "w" if (v >= 15.5 or u <= 2.0 or u >= 20.0) else "d"
            elif rnd.random() < 0.25:
                ground[V][U] = "d"

    objs = [
        # Command tent (Yu Jin's flooded camp HQ) at top-center (u=10..12, v=4..5)
        ["command_tent", 22, 9],
        ["tent_round", 12, 11],
        ["tent_round", 32, 11],
        # Military props
        ["brazier", 18, 12],
        ["brazier", 26, 12],
        ["weapon_rack", 14, 16],
        ["armor_stand", 30, 16],
        ["grain_sack", 13, 21],
        ["grain_cart", 31, 21],
        # Palisade barriers along perimeter (non-obstructing center u=7..15, v=7..13)
        ["antler_barrier_v", 14, 26],
        ["antler_barrier_v", 20, 26],
        ["antler_barrier_v", 26, 26],
        ["antler_barrier_v", 30, 26],
        # Wet willow / pine trees along flooded bank
        ["stree_pine_0", 7, 6],
        ["stree_pine_1", 35, 6],
        ["stree_pine_0", 8, 22],
        ["stree_pine_1", 36, 22],
    ]

    art = {
        "id": "S_fancheng_camp",
        "name": "번성 북쪽 진영",
        "format": 2,
        "size": [W, H],
        "origin": [0, 0],
        "grass": {"hue": -6, "sat": 0.72, "val": 0.68},
        "ground": ["".join(r) for r in ground],
        "walls": [],
        "objects": objs,
    }
    json.dump(art, open(GFX / "maps/S_fancheng_camp.json", "w"), ensure_ascii=False, separators=(",", ":"))
    register_map("S_fancheng_camp")
    print("Built S_fancheng_camp.json")


if __name__ == "__main__":
    build_fancheng_camp()
