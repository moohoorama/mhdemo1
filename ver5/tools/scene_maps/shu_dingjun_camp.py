#!/usr/bin/env python3
"""Generate S_dingjun_camp.json — Liu Bei's forward mountain camp south of Mt. Dingjun for 35r."""
import json
import random
from pathlib import Path

GFX = Path(__file__).resolve().parents[2] / "assets/graphics"


def register_map(map_id):
    idx_path = GFX / "index.json"
    idx = json.load(open(idx_path, encoding="utf-8"))
    rel = f"maps/{map_id}.json"
    if rel not in idx["maps"]:
        idx["maps"].append(rel)
        json.dump(idx, open(idx_path, "w", encoding="utf-8"), ensure_ascii=False, indent=1)


def build_dingjun_camp():
    W, H = 24, 20
    cols, rows = W * 2, H * 2
    rnd = random.Random(3501)
    ground = [["."] * cols for _ in range(rows)]
    for V in range(rows):
        v = V / 2.0
        for U in range(cols):
            u = U / 2.0
            # Central dirt camp yard (u=5..19, v=5..15) + north mountain trail & south entry
            if (5.0 <= u <= 19.0 and 5.0 <= v <= 15.0) or (10.5 <= u <= 13.5 and (v <= 5.5 or v >= 15.0)):
                ground[V][U] = "d"
            elif 4.5 <= u <= 19.5 and 4.5 <= v <= 15.5 and rnd.random() < 0.25:
                ground[V][U] = "d"

    # Timber palisade around the forward camp with north (Dingjun trail) and south openings
    walls = [
        ["bashu_fence", [10, 10], [21, 10]],
        ["bashu_fence", [27, 10], [38, 10]],
        ["bashu_fence", [10, 10], [10, 30]],
        ["bashu_fence", [38, 10], [38, 30]],
        ["bashu_fence", [10, 30], [21, 30]],
        ["bashu_fence", [27, 30], [38, 30]],
    ]

    objs = [
        # Mountain pines, highland bamboo & boulders framing Mt. Dingjun foothills
        ["stree_pine_0", 4, 4], ["stree_pine_1", 8, 3], ["stree_pine_0", 16, 4],
        ["stree_pine_1", 32, 4], ["stree_pine_0", 40, 6], ["stree_pine_1", 43, 12],
        ["stree_bamboo_0", 42, 22], ["stree_pine_0", 41, 32], ["stree_pine_1", 34, 35],
        ["stree_pine_0", 5, 14], ["stree_bamboo_1", 4, 24], ["stree_pine_1", 7, 34],
        ["rock_pile_0", 6, 8], ["rock_pile_1", 42, 16], ["rock_pile_0", 6, 28], ["rock_pile_1", 38, 34],
        # Liu Bei's command tent & banners (center u=9..15, v=8..13 kept open for scenes/explore)
        ["command_tent", 24, 13],
        ["command_flag", 20, 14],
        ["command_flag", 28, 14],
        ["banner", 20, 11],
        ["banner", 28, 11],
        ["brazier", 19, 17],
        ["brazier", 29, 17],
        ["tent_round", 14, 15],
        ["tent_round", 34, 15],
        ["weapon_rack", 13, 21],
        ["armor_stand", 35, 21],
        ["grain_sack", 14, 26],
        ["grain_cart", 33, 26],
        ["watchtower", 12, 29],
        ["watchtower", 36, 29],
    ]

    art = {
        "id": "S_dingjun_camp",
        "name": "정군산 · 남쪽 진영",
        "format": 2,
        "size": [W, H],
        "origin": [0, 0],
        "grass": {"hue": 10, "sat": 1.04, "val": 0.84},
        "ground": ["".join(r) for r in ground],
        "walls": walls,
        "objects": objs,
    }
    json.dump(art, open(GFX / "maps/S_dingjun_camp.json", "w", encoding="utf-8"), ensure_ascii=False, separators=(",", ":"))
    register_map("S_dingjun_camp")
    print("Built S_dingjun_camp.json")


if __name__ == "__main__":
    build_dingjun_camp()
