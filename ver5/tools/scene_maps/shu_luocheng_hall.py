#!/usr/bin/env python3
"""Generate S_luocheng_hall.json: Bashu/Shu stone-and-timber government hall for Luocheng (32r after-battle scene)."""
import json
from pathlib import Path

GFX = Path(__file__).resolve().parents[2] / "assets/graphics"


def register_map(map_id):
    idx_path = GFX / "index.json"
    idx = json.load(open(idx_path))
    rel = f"maps/{map_id}.json"
    if rel not in idx["maps"]:
        idx["maps"].append(rel)
        json.dump(idx, open(idx_path, "w"), ensure_ascii=False, indent=1)


def build_luocheng_hall():
    # 10x9 interior hall (20x18 subgrid): dark stone floor with central runner, umber walls with green-slate curtains
    W, H = 10, 9
    cols, rows = W * 2, H * 2
    ground = []
    for r in range(rows):
        row = []
        for c in range(cols):
            if r >= 6 and c in (9, 10):
                row.append("M")
            else:
                row.append("P")
        ground.append("".join(row))

    objs = []
    # NW wall (u=0, v=0..16)
    for v in range(0, rows, 2):
        objs.append(["wall_umber_nw", 0, v, 0, -8])
        if v in (2, 6, 10, 14):
            objs.append(["curtain_slate_nw", 0, v, 0, -8])
    # NE wall (u=0..18, v=0)
    for u in range(0, cols, 2):
        objs.append(["wall_umber_ne", u, 0, 0, -8])
        if u in (2, 6, 12, 16):
            objs.append(["curtain_slate_ne", u, 0, 0, -8])

    # Corner & interior pillars
    objs.extend([
        ["pillar_umber", 0, 0, 0, -8],
        ["pillar_umber", cols, 0, 0, -8],
        ["pillar_umber", 0, rows, 0, -8],
        ["pillar_umber", 3, 7, 6, -2],
        ["pillar_umber", 16, 7, 3, -6],
        ["pillar_umber", 3, 13, 6, -2],
        ["pillar_umber", 16, 13, 3, -6],
        ["pillar_umber", 8, rows, -8, -4],
        ["pillar_umber", 12, rows, -8, -4],
        # Lord's dais & Shu command fixtures
        ["screen_paper", 10, 1, -11, -2],
        ["dais_plain", 10, 2, -14, -1],
        ["desk", 10, 5, 0, -8],
        ["brazier", 6, 3, 0, 0],
        ["brazier", 14, 3, 0, 0],
        ["candle_stand", 7, 1, -8, 0],
        ["candle_stand", 13, 1, 0, 4],
        ["banner", 4, 0, -6, -2],
        ["banner", 15, 0, 3, 3],
        ["weapon_rack", 0, 4, 8, 2],
        ["armor_stand", 0, 11, 12, -1],
        ["lantern", 18, 0, -3, 3],
        ["lantern", 0, 16, 3, 3],
    ])

    art = {
        "id": "S_luocheng_hall",
        "name": "낙성 관아",
        "format": 2,
        "size": [W, H],
        "origin": [0, 0],
        "ground": ground,
        "objects": objs,
    }
    json.dump(art, open(GFX / "maps/S_luocheng_hall.json", "w"), ensure_ascii=False, separators=(",", ":"))
    register_map("S_luocheng_hall")
    print("Built S_luocheng_hall.json")


if __name__ == "__main__":
    build_luocheng_hall()
