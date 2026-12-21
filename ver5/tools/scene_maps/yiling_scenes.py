#!/usr/bin/env python3
"""Generate dedicated scene/explore maps for chapter 40r (Yiling & Baidicheng):
- S_yiling_forest_camp.json : Dry summer forest linked camp (explore40r_yiling & c40r-fire night)
- S_baidi_room.json         : Baidicheng Yong'an Palace bedroom (ending, mirroring S_xuzhou_room [2,1] bed)
"""
import json
import random
from pathlib import Path

GFX = Path(__file__).resolve().parents[2] / "assets/graphics"


def dump_scenemap(path: Path, art: dict) -> None:
    """Format exactly as internal/scenemap.Encode expects."""
    lines = ["{"]
    lines.append(f' "id": {json.dumps(art["id"], ensure_ascii=False)},')
    lines.append(f' "name": {json.dumps(art["name"], ensure_ascii=False)},')
    lines.append(f' "format": {art["format"]},')
    lines.append(f' "size": [{art["size"][0]},{art["size"][1]}],')
    lines.append(f' "origin": [{art["origin"][0]},{art["origin"][1]}],')
    if "grass" in art:
        g = art["grass"]
        lines.append(f' "grass": {{"hue":{g["hue"]},"sat":{g["sat"]},"val":{g["val"]}}},')
    lines.append(' "ground": [')
    for i, row in enumerate(art["ground"]):
        comma = "," if i + 1 < len(art["ground"]) else ""
        lines.append(f'  {json.dumps(row, ensure_ascii=False)}{comma}')
    lines.append(" ],")
    lines.append(' "objects": [')
    for i, obj in enumerate(art["objects"]):
        comma = "," if i + 1 < len(art["objects"]) else ""
        lines.append(f'  {json.dumps(obj, ensure_ascii=False, separators=(",", ":"))}{comma}')
    lines.append(" ]")
    lines.append("}")
    path.write_text("\n".join(lines) + "\n", encoding="utf-8")


def register_maps(keep_ids: list[str], remove_ids: list[str]) -> None:
    idx_path = GFX / "index.json"
    idx = json.load(open(idx_path, encoding="utf-8"))
    for rid in remove_ids:
        rel = f"maps/{rid}.json"
        if rel in idx["maps"]:
            idx["maps"].remove(rel)
        p = GFX / rel
        if p.exists():
            p.unlink()
    for mid in keep_ids:
        rel = f"maps/{mid}.json"
        if rel not in idx["maps"]:
            idx["maps"].append(rel)
    json.dump(idx, open(idx_path, "w", encoding="utf-8"), ensure_ascii=False, indent=1)


def build_yiling_forest_camp() -> dict:
    W, H = 26, 22
    cols, rows = W * 2, H * 2
    rnd = random.Random(4001)
    ground = [["."] * cols for _ in range(rows)]
    for V in range(rows):
        v = V / 2.0
        for U in range(cols):
            u = U / 2.0
            if 7.0 <= u <= 19.0 and 7.0 <= v <= 15.0:
                ground[V][U] = "d" if rnd.random() < 0.85 else "."
            elif (11.5 <= u <= 14.5 and 3.0 <= v <= 19.0) or (4.0 <= u <= 22.0 and 10.5 <= v <= 12.5):
                ground[V][U] = "d"
            elif rnd.random() < 0.22:
                ground[V][U] = "d"

    objs = [
        ["command_tent", 26, 12],
        ["tent_round", 16, 13],
        ["tent_round", 36, 13],
        ["tent_round", 15, 25],
        ["tent_round", 37, 25],
        ["brazier", 22, 16],
        ["brazier", 30, 16],
        ["weapon_rack", 18, 20],
        ["armor_stand", 34, 20],
        ["grain_sack", 18, 28],
        ["grain_cart", 34, 28],
        ["antler_barrier_v", 14, 10],
        ["antler_barrier_v", 20, 10],
        ["antler_barrier_v", 32, 10],
        ["antler_barrier_v", 38, 10],
        ["antler_barrier_v", 14, 32],
        ["antler_barrier_v", 20, 32],
        ["antler_barrier_v", 32, 32],
        ["antler_barrier_v", 38, 32],
        ["antler_barrier", 12, 16],
        ["antler_barrier", 12, 22],
        ["antler_barrier", 12, 28],
        ["antler_barrier", 40, 16],
        ["antler_barrier", 40, 22],
        ["antler_barrier", 40, 28],
    ]
    tree_spots = [
        (4, 4), (9, 5), (15, 5), (21, 5), (31, 5), (37, 5), (43, 5), (47, 6),
        (5, 11), (8, 14), (44, 11), (47, 15),
        (4, 19), (7, 23), (44, 19), (47, 24),
        (5, 28), (9, 31), (43, 28), (47, 32),
        (6, 36), (12, 37), (18, 38), (25, 38), (33, 38), (39, 37), (45, 36),
        (10, 9), (42, 9), (10, 34), (42, 34),
    ]
    tree_types = ["stree_pine_0", "stree_pine_1", "stree_broad_0", "stree_broad_1"]
    for idx, (tu, tv) in enumerate(tree_spots):
        objs.append([tree_types[idx % len(tree_types)], tu, tv])

    return {
        "id": "S_yiling_forest_camp",
        "name": "효정 · 숲속 연영",
        "format": 2,
        "size": [W, H],
        "origin": [0, 0],
        "grass": {"hue": -16, "sat": 0.65, "val": 0.8},
        "ground": ["".join(r) for r in ground],
        "objects": objs,
    }


def build_baidi_room() -> dict:
    ground = ["PPPPPPPPPPPPPP"] * 12
    objs = [
        ["wall_lacquer_nw", 0, 0, 0, -8],
        ["curtain_nw", 0, 0, 0, -8],
        ["wall_lacquer_nw", 0, 2, 0, -8],
        ["curtain_nw", 0, 2, 0, -8],
        ["wall_lacquer_nw", 0, 4, 0, -8],
        ["curtain_nw", 0, 4, 0, -8],
        ["wall_lacquer_nw", 0, 6, 0, -8],
        ["curtain_nw", 0, 6, 0, -8],
        ["wall_lacquer_nw", 0, 8, 0, -8],
        ["curtain_nw", 0, 8, 0, -8],
        ["wall_lacquer_nw", 0, 10, 0, -8],
        ["curtain_nw", 0, 10, 0, -8],
        ["wall_lacquer_ne", 0, 0, 0, -8],
        ["curtain_ne", 0, 0, 0, -8],
        ["wall_lacquer_ne", 2, 0, 0, -8],
        ["curtain_ne", 2, 0, 0, -8],
        ["wall_lacquer_ne", 4, 0, 0, -8],
        ["curtain_ne", 4, 0, 0, -8],
        ["wall_lacquer_ne", 6, 0, 0, -8],
        ["curtain_ne", 6, 0, 0, -8],
        ["wall_lacquer_ne", 8, 0, 0, -8],
        ["curtain_ne", 8, 0, 0, -8],
        ["wall_lacquer_ne", 10, 0, 0, -8],
        ["curtain_ne", 10, 0, 0, -8],
        ["wall_lacquer_ne", 12, 0, 0, -8],
        ["curtain_ne", 12, 0, 0, -8],
        ["pillar_red", 0, 0, 0, -8],
        ["pillar_red", 14, 0, 0, -8],
        ["pillar_red", 0, 12, 0, -8],
        ["screen_gold", 5, 1, -8, -4],
        ["bed", 4, 2, 0, -4],
        ["candle_stand", 2, 1, -10, 0],
        ["incense", 8, 2, 0, -5],
        ["candle_stand", 8, 1, 3, 3],
        ["desk", 13, 4, 0, -8],
        ["medicine_pot", 13, 6, 3, -6],
        ["lantern", 13, 0, 0, 5],
        ["pillar_red", 5, 12, -8, -4],
        ["pillar_red", 9, 12, -8, -4],
    ]
    return {
        "id": "S_baidi_room",
        "name": "백제성 · 영안궁 침소",
        "format": 2,
        "size": [7, 6],
        "origin": [0, 0],
        "ground": ground,
        "objects": objs,
    }


def main() -> None:
    for art in (build_yiling_forest_camp(), build_baidi_room()):
        mid = art["id"]
        dump_scenemap(GFX / f"maps/{mid}.json", art)
        print(f"Built {mid}.json")
    register_maps(["S_yiling_forest_camp", "S_baidi_room"], ["S_yiling_fire_camp"])


if __name__ == "__main__":
    main()
