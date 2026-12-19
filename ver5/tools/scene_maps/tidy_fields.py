#!/usr/bin/env python3
"""tidy_fields.py — 이벤트·탐험 장면맵의 밭(농지)을 바둑판 격자 + 반듯한 밭길로 정비 및 확장.

규칙:
1. 각 밭 스프라이트(약 3.5~3.7 × 3.5~3.7 소타일)를 4×4 소타일 점유 칸으로 보고,
   5소타일 간격의 정격자(바둑판)로 배치해 겹침을 원천 차단한다.
2. 인접한 밭과 밭 사이의 1소타일 틈을 반듯한 흙길('d')로 이어 논두렁/밭길을 형성한다.
3. 건물·성벽·담장·나무·기존 도로/물/절벽·탐험 NPC/출구/사인·스토리 장면 배우/이동 경로와
   절대 겹치지 않는 열린 농지 구역에만 넉넉하게 배치한다.
4. 기존 밭이 성벽 밖에 있던 맵은 성벽 밖, 성벽 안에 있던 맵은 성벽 안의 농지 구역 특성을 유지한다.

사용법:
  python3 ver5/tools/scene_maps/tidy_fields.py [--dry-run] [--report out.json] [MAP_ID ...]
"""

import argparse
import glob
import json
import math
import os
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
import widen_town as wt

MAPS_DIR = wt.MAPS_DIR
EXPLORE_DIR = wt.EXPLORE_DIR
SCENES_DIR = wt.SCENES_DIR

DEFAULT_MAPS = [
    "S_beihai",
    "S_dangyang_village",
    "S_dangyang_village_buried",
    "S_danyang_village",
    "S_moling_manor_raid",
    "S_road_town",
    "S_runan",
    "S_vil_peace",
    "S_xiaopei",
    "S_xiapi_inner",
    "S_xindu",
    "S_xinye_town",
    "S_xuzhou_gate",
    "S_xuzhou_ruin",
    "S_xuzhou_town",
]

# Maps where fields belong strictly outside city walls (north/west walls at u=-1, v=-1)
EXTERIOR_ONLY_MAPS = {"S_xiaopei", "S_xinye_town", "S_xuzhou_gate"}
# Maps with localized agricultural quadrant (keep fields within 22 tiles of anchor)
LOCALIZED_MAPS = {
    "S_beihai": [(51, -7), (51, -2)],
    "S_xindu": [(47, -7), (47, -2)],
    "S_runan": [(9, 38), (16, 38)],
    "S_xiapi_inner": [(34, -5), (34, 0)],
    "S_xuzhou_town": [(60, 11), (65, 11), (68, 8), (70, 16), (68, 48)],
}

# Clean regional/thematic field palettes per map (alternated in checkerboard if >1)
MAP_PALETTE = {
    "S_beihai": (["huabei_field_dry"], True),
    "S_xindu": (["huabei_field_dry"], True),
    "S_runan": (["zhongyuan_field_dry"], True),
    "S_road_town": (["zhongyuan_field_dry"], True),
    "S_xiapi_inner": (["huainan_field_paddy"], True),
    "S_xuzhou_gate": (["huainan_field_paddy"], True),
    "S_xuzhou_town": (["huainan_field_paddy", "huainan_field_dry"], True),
    "S_moling_manor_raid": (["jiangnan_field_paddy"], False),
    "S_dangyang_village": (["field_sprout", "field_ripe"], False),
    "S_dangyang_village_buried": (["field_sprout", "field_ripe"], False),
    "S_danyang_village": (["field_trampled", "field_bare"], False),
    "S_vil_peace": (["field_sprout", "field_bare"], False),
    "S_xiaopei": (["field_ripe", "field_sprout"], False),
    "S_xinye_town": (["field_ripe", "field_sprout"], False),
    "S_xuzhou_ruin": (["field_bare", "field_trampled"], False),
}


def gather_actor_tiles(map_id):
    """Collect small tiles occupied by explore NPCs/exits/signs and scene cast/moves."""
    pts = set()
    for p in glob.glob(os.path.join(EXPLORE_DIR, "explore*.json")):
        d = json.load(open(p))
        for ak, a in (d.get("Areas") or {}).items():
            if a.get("Map") != map_id:
                continue
            if (d.get("Start") or {}).get("Area") == ak and "At" in d["Start"]:
                pts.add(tuple(d["Start"]["At"]))
            if "At" in a:
                pts.add(tuple(a["At"]))
            for e in a.get("Exits") or []:
                if "At" in e:
                    pts.add(tuple(e["At"]))
            for s in a.get("Signs") or []:
                if "At" in s:
                    pts.add(tuple(s["At"]))
            for per in (a.get("People") or {}).values():
                if "At" in per:
                    pts.add(tuple(per["At"]))
                for pt in ((per.get("Move") or {}).get("Patrol") or []):
                    pts.add(tuple(pt))
    for p in glob.glob(os.path.join(SCENES_DIR, "ch*.json")):
        d = json.load(open(p))
        for sid, s in (d.get("Scenes") or {}).items():
            if s.get("Map") != map_id:
                continue
            def add_cell(c):
                su, sv = round(2 * c[0] + 1), round(2 * c[1] + 1)
                pts.add((su, sv))
            for a in (s.get("Cast") or {}).values():
                if "At" in a:
                    add_cell(a["At"])
            for amb in s.get("Ambient") or []:
                if "At" in amb:
                    add_cell(amb["At"])
            for groups_list in (s.get("Beats") or {}).values():
                for groups in groups_list:
                    for grp in groups:
                        for step in grp:
                            for k in ("Move", "Enter"):
                                if k in step:
                                    add_cell(step[k])
                            for vp in step.get("Via") or []:
                                add_cell(vp)
    return pts


def build_forbidden(m, fp, actor_pts):
    """Build set of small tiles where a field plot (4x4) cannot overlap."""
    ou, ov = m["origin"]
    g = m["ground"]
    H, W = len(g), len(g[0])
    heights = m.get("height") or []

    forb = set()

    # Non-grass ground tiles & raised height tiles
    for r in range(H):
        for c in range(W):
            u, v = ou + c, ov + r
            if g[r][c] != ".":
                forb.add((u, v))
            if heights and r < len(heights) and c < len(heights[r]) and heights[r][c] != "0":
                forb.add((u, v))

    # Existing non-field objects (1-tile margin around footprints)
    for o in m.get("objects") or []:
        if "field" in o[0]:
            continue
        u0, v0, u1, v1 = wt.obj_box(o, fp)
        margin = 1
        for u in range(math.floor(u0) - margin, math.ceil(u1) + margin):
            for v in range(math.floor(v0) - margin, math.ceil(v1) + margin):
                forb.add((u, v))

    # Walls (2-tile margin around swall, 1-tile around compound walls)
    for w in m.get("walls") or []:
        (a0, b0), (a1, b1) = w[1], w[2]
        margin = 2 if w[0] == "swall" else 1
        for u in range(min(a0, a1) - margin, max(a0, a1) + margin + 1):
            for v in range(min(b0, b1) - margin, max(b0, b1) + margin + 1):
                forb.add((u, v))

    # Actors / exits / signs / scene cast (2-tile margin)
    for au, av in actor_pts:
        for du in range(-2, 3):
            for dv in range(-2, 3):
                forb.add((au + du, av + dv))

    # Map exits (2-tile margin)
    for e in m.get("exits") or []:
        eu, ev = e["at"]
        for du in range(-2, 3):
            for dv in range(-2, 3):
                forb.add((eu + du, ev + dv))

    return forb


def is_plot_valid(cu, cv, ou, ov, W, H, forb, map_id, city_bounds):
    """Check if a 4x4 field plot centered at (cu, cv) -> [cu-2..cu+1] x [cv-2..cv+1] is valid."""
    # Stay at least 1 tile inside canvas edge
    if cu - 2 < ou + 1 or cu + 2 > ou + W - 1 or cv - 2 < ov + 1 or cv + 2 > ov + H - 1:
        return False

    u_min, u_max, v_min, v_max = city_bounds
    in_city = (u_min <= cu < u_max and v_min <= cv < v_max)
    if map_id in EXTERIOR_ONLY_MAPS and in_city:
        return False

    for u in range(cu - 2, cu + 2):
        for v in range(cv - 2, cv + 2):
            if (u, v) in forb:
                return False
    return True


def tidy_map_fields(map_id, fp, dry_run=False):
    path = os.path.join(MAPS_DIR, f"{map_id}.json")
    m = json.load(open(path))
    ou, ov = m["origin"]
    g = m["ground"]
    H, W = len(g), len(g[0])

    old_fields = [o for o in (m.get("objects") or []) if "field" in o[0]]
    old_centers = LOCALIZED_MAPS.get(map_id) or [(o[1], o[2]) for o in old_fields]

    actor_pts = gather_actor_tiles(map_id)
    forb = build_forbidden(m, fp, actor_pts)
    city_bounds = wt.detect_city_bounds(m)

    # Pitch = 5 small tiles (4x4 plot + 1-tile straight path between plots)
    PITCH = 5
    best_phase = None
    best_score = (-1, -1)
    best_plots = []

    for pu in range(PITCH):
        for pv in range(PITCH):
            plots = []
            for cu in range(ou + 3 + pu, ou + W - 2, PITCH):
                for cv in range(ov + 3 + pv, ov + H - 2, PITCH):
                    if is_plot_valid(cu, cv, ou, ov, W, H, forb, map_id, city_bounds):
                        plots.append((cu, cv))

            # For localized city maps, keep plots within agricultural zone of anchor
            if map_id in LOCALIZED_MAPS and old_centers:
                plots = [
                    (cu, cv) for (cu, cv) in plots
                    if min(math.hypot(cu - ox, cv - oy) for ox, oy in old_centers) <= 20.0
                ]

            plot_set = set(plots)
            # Prefer plots that have at least one orthogonal grid neighbor (forming neat blocks)
            clustered = [
                (cu, cv) for (cu, cv) in plots
                if any((cu + dx, cv + dy) in plot_set for dx, dy in ((PITCH, 0), (-PITCH, 0), (0, PITCH), (0, -PITCH)))
            ]
            # Fallback if map only has room for isolated plots
            chosen = clustered if len(clustered) >= 2 else plots

            # Score: number of plots + adjacency bonus (favors dense rectangular checkerboards!)
            cset = set(chosen)
            adj = sum(
                1 for (cu, cv) in chosen
                for dx, dy in ((PITCH, 0), (0, PITCH))
                if (cu + dx, cv + dy) in cset
            )
            score = (len(chosen) * 2 + adj, len(chosen))
            if score > best_score:
                best_score = score
                best_phase = (pu, pv)
                best_plots = sorted(chosen, key=lambda x: (x[1], x[0]))

    # Cap overly huge counts only if > 32 plots, preferring plots closest to old field centers
    if len(best_plots) > 32 and old_centers:
        best_plots.sort(key=lambda pt: min(math.hypot(pt[0] - ox, pt[1] - oy) for ox, oy in old_centers))
        best_plots = sorted(best_plots[:32], key=lambda x: (x[1], x[0]))

    palette, use_offset = MAP_PALETTE.get(map_id, (["field_sprout", "field_ripe"], False))

    # Replace field objects in m["objects"]
    non_fields = [o for o in (m.get("objects") or []) if "field" not in o[0]]
    new_field_objs = []
    for cu, cv in best_plots:
        gi = (cu - ou) // PITCH
        gj = (cv - ov) // PITCH
        sprite = palette[(gi + gj) % len(palette)]
        if use_offset:
            new_field_objs.append([sprite, cu, cv, 0, -8])
        else:
            new_field_objs.append([sprite, cu, cv])

    m["objects"] = non_fields + new_field_objs

    # Paint crisp 1-tile straight dirt footpaths ('d') between adjacent plots!
    grid = [list(row) for row in m["ground"]]
    pset = set(best_plots)
    path_tiles = 0

    def paint_d(u, v):
        nonlocal path_tiles
        r, c = v - ov, u - ou
        if 0 <= r < H and 0 <= c < W and grid[r][c] == ".":
            grid[r][c] = "d"
            path_tiles += 1

    for cu, cv in best_plots:
        # Horizontal neighbor to the right: (cu + 5, cv) -> vertical path at u = cu + 2, v in [cv-2..cv+1]
        if (cu + PITCH, cv) in pset:
            for v in range(cv - 2, cv + 2):
                paint_d(cu + 2, v)
        # Vertical neighbor below: (cu, cv + 5) -> horizontal path at v = cv + 2, u in [cu-2..cu+1]
        if (cu, cv + PITCH) in pset:
            for u in range(cu - 2, cu + 2):
                paint_d(u, cv + 2)
        # 4-way corner intersection (cu + 2, cv + 2)
        if ((cu + PITCH, cv) in pset or (cu, cv + PITCH) in pset) and (
            (cu + PITCH, cv + PITCH) in pset or ((cu + PITCH, cv) in pset and (cu, cv + PITCH) in pset)
        ):
            paint_d(cu + 2, cv + 2)

    m["ground"] = ["".join(row) for row in grid]

    if not dry_run:
        with open(path, "w") as f:
            f.write(wt.format_map_json(m))

    return {
        "map_id": map_id,
        "old_fields": len(old_fields),
        "new_fields": len(new_field_objs),
        "path_tiles": path_tiles,
        "palette": palette,
    }


def main():
    ap = argparse.ArgumentParser(description="Arrange farm fields into neat checkerboard grids with straight paths.")
    ap.add_argument("maps", nargs="*", help="Map IDs (default: all 15 field maps)")
    ap.add_argument("--dry-run", action="store_true")
    ap.add_argument("--report", help="Write JSON report")
    args = ap.parse_args()

    fp = wt.load_footprints()
    targets = args.maps if args.maps else DEFAULT_MAPS
    reports = []
    for mid in targets:
        rep = tidy_map_fields(mid, fp, dry_run=args.dry_run)
        reports.append(rep)
        print(f"  {mid:26s} fields: {rep['old_fields']:2d} -> {rep['new_fields']:2d}  path_tiles={rep['path_tiles']:3d}  palette={rep['palette']}")

    if args.report:
        with open(args.report, "w") as f:
            json.dump(reports, f, ensure_ascii=False, indent=2)
        print(f"Wrote report to {args.report}")


if __name__ == "__main__":
    main()
