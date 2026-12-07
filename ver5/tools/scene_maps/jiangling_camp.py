#!/usr/bin/env python3
"""Generate S_jiangling_camp.json — Wu riverside siege camp outside Jiangling for 36v."""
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


def build_jiangling_camp():
    W, H = 22, 18
    cols, rows = W * 2, H * 2
    rnd = random.Random(3601)
    ground = [["."] * cols for _ in range(rows)]
    for V in range(rows):
        v = V / 2.0
        for U in range(cols):
            u = U / 2.0
            # Yangtze riverside water along south edge (v >= 14.5)
            if v >= 14.5:
                ground[V][U] = "w"
            elif 5.5 <= u <= 16.5 and 5.0 <= v <= 13.0:
                ground[V][U] = "d" if rnd.random() < 0.72 else "."
            elif rnd.random() < 0.2:
                ground[V][U] = "d"

    objs = [
        # Wu commander tent (Lu Meng's siege HQ) at top-center
        ["command_tent", 22, 9],
        ["tent_round", 12, 11],
        ["tent_round", 32, 11],
        ["brazier", 18, 12],
        ["brazier", 26, 12],
        ["weapon_rack", 14, 16],
        ["armor_stand", 30, 16],
        ["grain_sack", 13, 22],
        ["grain_cart", 31, 22],
        ["antler_barrier_v", 13, 26],
        ["antler_barrier_v", 31, 26],
        ["stree_pine_0", 6, 6],
        ["stree_pine_1", 36, 6],
        ["stree_bamboo_0", 7, 22],
        ["stree_bamboo_1", 37, 22],
    ]

    art = {
        "id": "S_jiangling_camp",
        "name": "강릉 외곽 오군 진영",
        "format": 2,
        "size": [W, H],
        "origin": [0, 0],
        "grass": {"hue": 4, "sat": 1.05, "val": 0.85},
        "ground": ["".join(r) for r in ground],
        "walls": [],
        "objects": objs,
    }
    json.dump(art, open(GFX / "maps/S_jiangling_camp.json", "w"), ensure_ascii=False, separators=(",", ":"))
    register_map("S_jiangling_camp")
    print("Built S_jiangling_camp.json")


if __name__ == "__main__":
    build_jiangling_camp()
