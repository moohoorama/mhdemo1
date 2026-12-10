#!/usr/bin/env python3
"""Generate S_waguan_camp.json — Zhang Fei's mountain pass camp at Waguan Pass (Baxi) for 34r."""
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


def build_waguan_camp():
    W, H = 22, 18
    cols, rows = W * 2, H * 2
    rnd = random.Random(3401)
    ground = [["."] * cols for _ in range(rows)]
    for V in range(rows):
        v = V / 2.0
        for U in range(cols):
            u = U / 2.0
            # Central dirt camp yard (u=5..17, v=5..14) + NW/NE pass approach
            if (5.0 <= u <= 17.0 and 5.0 <= v <= 14.0) or (9.5 <= u <= 12.5 and v <= 5.5):
                ground[V][U] = "d"
            elif 4.5 <= u <= 17.5 and 4.5 <= v <= 14.5 and rnd.random() < 0.28:
                ground[V][U] = "d"

    # Shu bamboo/timber palisade walls with north pass exit (u=9.5..12.5) and south exit
    walls = [
        ["bashu_fence", [10, 10], [19, 10]],
        ["bashu_fence", [25, 10], [34, 10]],
        ["bashu_fence", [10, 10], [10, 28]],
        ["bashu_fence", [34, 10], [34, 28]],
        ["bashu_fence", [10, 28], [19, 28]],
        ["bashu_fence", [25, 28], [34, 28]],
    ]

    objs = [
        # Shu highland bamboo & mountain pines around perimeter
        ["stree_bamboo_0", 6, 6], ["stree_bamboo_1", 12, 4], ["stree_pine_1", 30, 4],
        ["stree_bamboo_0", 36, 6], ["stree_bamboo_1", 38, 12], ["stree_bamboo_0", 38, 22],
        ["stree_pine_0", 4, 14], ["stree_pine_1", 6, 30], ["stree_bamboo_1", 34, 32],
        ["rock_pile_0", 6, 22], ["rock_pile_1", 37, 26],
        # Command tent & camp props (keep center u=8..14, v=8..13 open for actors)
        ["command_tent", 22, 13],
        ["command_flag", 18, 14],
        ["command_flag", 26, 14],
        # Drinking table / liquor jars for Zhang Fei's bait scene
        ["brazier", 17, 17],
        ["brazier", 27, 17],
        ["tent_round", 13, 15],
        ["tent_round", 31, 15],
        ["weapon_rack", 13, 21],
        ["armor_stand", 31, 21],
        ["grain_sack", 13, 25],
        ["grain_cart", 29, 25],
        ["watchtower", 12, 27],
        ["watchtower", 32, 27],
    ]

    art = {
        "id": "S_waguan_camp",
        "name": "파서 · 와구관 앞 진영",
        "format": 2,
        "size": [W, H],
        "origin": [0, 0],
        "grass": {"hue": 6, "sat": 1.08, "val": 0.80},
        "ground": ["".join(r) for r in ground],
        "walls": walls,
        "objects": objs,
    }
    json.dump(art, open(GFX / "maps/S_waguan_camp.json", "w"), ensure_ascii=False, separators=(",", ":"))
    register_map("S_waguan_camp")
    print("Built S_waguan_camp.json")


if __name__ == "__main__":
    build_waguan_camp()
