#!/usr/bin/env python3
"""widen_town.py — 직교 도로형 성·도시 장면맵(S_*.json) 자동 확장 및 NPC·장면 좌표 리매핑.

원리 (Rigid-Cluster Seam Insertion):
1. 건물 + 둘레 담장 + 대문을 하나의 강체 클러스터(rigid cluster)로 묶는다.
2. ground 격자에서 가로/세로 도로 축과 건물 클러스터 간격을 스캔해,
   어떤 강체 클러스터 내부도 자르지 않는 안전한 절개선(safe seam)을 찾는다.
3. 좁은 도로(1칸→2칸, 2칸→3칸)에는 도로 타일을 복제 삽입하고,
   밀착된 건물 클러스터 사이에는 빈 마당/초원 타일을 삽입해 단조 좌표 사상(map_u, map_v)을 만든다.
4. 성벽(swall)·성문(sgate)·물체·담장·출구를 사상에 맞게 이동/연장하고,
   해당 맵을 쓰는 explore*.json과 scenes/ch*.json의 NPC·출구·사인·배우 좌표를 자동 리매핑한다.
5. 후처리 LLM 이상탐지용 리포트(대사 속 방향/위치어 포함 NPC, 가림 의심 NPC, 장면 좌표 변화)를 출력한다.

사용법:
  python3 ver5/tools/scene_maps/widen_town.py S_xindu S_beihai S_xiaopei [--dry-run] [--report out.json]
"""

import argparse
import glob
import json
import math
import os
import re
import sys

VER5 = os.path.abspath(os.path.join(os.path.dirname(__file__), "..", ".."))
MAPS_DIR = os.path.join(VER5, "assets", "graphics", "maps")
SCENE_JSON = os.path.join(VER5, "assets", "graphics", "scene.json")
EXPLORE_DIR = os.path.join(VER5, "assets", "scenario", "hero")
SCENES_DIR = os.path.join(VER5, "assets", "scenes")

SPATIAL_WORDS = (
    "위쪽", "아래쪽", "왼쪽", "오른쪽", "성문", "북문", "남문", "동문", "서문",
    "관청", "관아", "현청", "주점", "대장간", "도구점", "저택", "우물", "방문",
    "시장", "저자", "노점", "성벽", "광장", "앞", "옆", "뒤", "건너",
)

TALL_PREFIXES = (
    "huabei_", "huainan_", "zhongyuan_", "jiangnan_", "bashu_",
    "stree_willow", "stree_pine", "stree_broad", "stree_plum", "stree_old",
    "market_stall",
)

ROAD_CHARS = {"d", "i"}


def load_footprints():
    sc = json.load(open(SCENE_JSON))
    return sc.get("footprints", {})


def obj_box(obj, fp):
    """Return (u0, v0, u1, v1) in small-tile coordinates."""
    name, u, v = obj[0], obj[1], obj[2]
    b = fp.get(name)
    if b:
        return (u + b[0], v + b[1], u + b[0] + b[2], v + b[1] + b[3])
    return (float(u), float(v), float(u + 1), float(v + 1))


def wall_box(w):
    (u0, v0), (u1, v1) = w[1], w[2]
    return (float(min(u0, u1)), float(min(v0, v1)), float(max(u0, u1) + 1), float(max(v0, v1) + 1))


def is_compound_wall(w):
    return w[0] != "swall"


def is_gate_obj(name):
    return "gate" in name and not name.startswith("sgate")


def is_building_or_stall(name):
    if name.startswith("sgate") or name.startswith("stree_") or name in (
        "well", "notice_post", "notice_board", "lantern", "grain_sack",
        "banner_han", "banner_wei", "banner_shu", "banner_wu", "flag_pole",
        "crate", "barrel", "cart", "straw_mat", "puddle", "wet_patch",
    ):
        return False
    if "field" in name or "crop" in name or "farm" in name or "rice" in name:
        return True
    return True


def is_major_cluster_obj(name):
    """Objects we actively want breathing room between."""
    if name.startswith(("sgate", "pwall_", "stree_bush", "puddle", "wet_patch", "straw_mat", "grain_sack", "lantern")):
        return False
    if name.startswith("stree_"):
        return False
    return True


def detect_city_bounds(m):
    """Detect interior [u_min, u_max) and [v_min, v_max) bounded by swall / pwall / board."""
    ou, ov = m["origin"]
    H, W = len(m["ground"]), len(m["ground"][0])
    u_min, u_max = 0, ou + W - 1
    v_min, v_max = 0, ov + H - 1
    for w in m.get("walls") or []:
        if w[0] != "swall":
            continue
        (a0, b0), (a1, b1) = w[1], w[2]
        if a0 == a1:  # vertical city wall
            if a0 <= 0:
                u_min = max(u_min, a0 + 1)
            else:
                u_max = min(u_max, a0)
        elif b0 == b1:  # horizontal city wall
            if b0 <= 0:
                v_min = max(v_min, b0 + 1)
            else:
                v_max = min(v_max, b0)
    # Also respect horizontal object-laid palace walls (pwall_u)
    pwall_vs = [o[2] for o in (m.get("objects") or []) if o[0] == "pwall_u"]
    if pwall_vs:
        pv = min(pwall_vs)
        if pv < H // 2:
            v_min = max(v_min, pv + 1)
    return u_min, u_max, v_min, v_max


def build_clusters(m, fp):
    """Group compound walls + their gates + enclosed buildings into rigid clusters.
    Returns:
      clusters: list of dicts {id, objs: [idx], walls: [idx], box: (u0,v0,u1,v1), major: bool, rigid: bool}
      obj_cluster: dict obj_idx -> cluster_id
      wall_cluster: dict wall_idx -> cluster_id
    """
    objs = m.get("objects") or []
    walls = m.get("walls") or []

    # Step 1: Union-Find over compound walls (non-swall) that touch/overlap
    cwall_idxs = [i for i, w in enumerate(walls) if is_compound_wall(w)]
    parent = {i: i for i in cwall_idxs}

    def find(x):
        while parent[x] != x:
            parent[x] = parent[parent[x]]
            x = parent[x]
        return x

    def union(a, b):
        ra, rb = find(a), find(b)
        if ra != rb:
            parent[ra] = rb

    wboxes = {i: wall_box(walls[i]) for i in cwall_idxs}
    for i_idx, i in enumerate(cwall_idxs):
        a0, b0, a1, b1 = wboxes[i]
        for j in cwall_idxs[i_idx + 1:]:
            c0, d0, c1, d1 = wboxes[j]
            # Touching or gap of <= 2 along a gate opening (same wall type)
            if walls[i][0] == walls[j][0]:
                # Merge if within 2.5 tiles (bridges 2-tile gate openings in same compound!)
                if not (a1 + 2.1 < c0 or c1 + 2.1 < a0 or b1 + 2.1 < d0 or d1 + 2.1 < b0):
                    # Only bridge if aligned on same row/col or directly adjacent
                    same_row = (b0 == d0 and b1 == d1 and abs(min(a1, c1) - max(a0, c0)) <= 2.1)
                    same_col = (a0 == c0 and a1 == c1 and abs(min(b1, d1) - max(b0, d0)) <= 2.1)
                    adjacent = not (a1 + 0.1 < c0 or c1 + 0.1 < a0 or b1 + 0.1 < d0 or d1 + 0.1 < b0)
                    if adjacent or same_row or same_col:
                        union(i, j)

    wall_groups = {}
    for i in cwall_idxs:
        wall_groups.setdefault(find(i), []).append(i)

    clusters = []
    obj_cluster = {}
    wall_cluster = {}

    # Create compound clusters first
    for _, wlist in wall_groups.items():
        u0 = min(wboxes[i][0] for i in wlist)
        v0 = min(wboxes[i][1] for i in wlist)
        u1 = max(wboxes[i][2] for i in wlist)
        v1 = max(wboxes[i][3] for i in wlist)
        cid = len(clusters)
        cl = {"id": cid, "objs": [], "walls": list(wlist), "box": [u0, v0, u1, v1], "major": True, "rigid": True}
        for i in wlist:
            wall_cluster[i] = cid
        clusters.append(cl)

    # Assign objects inside or touching compound wall boxes (gates & enclosed buildings/props)
    # First: group palace_gate + pwall_u_gate_m + pwall_u_gate_p into one rigid cluster
    pgate_idxs = [oi for oi, o in enumerate(objs) if o[0] in ("palace_gate", "pwall_u_gate_m", "pwall_u_gate_p")]
    if pgate_idxs:
        boxes = [obj_box(objs[oi], fp) for oi in pgate_idxs]
        cid = len(clusters)
        cl = {
            "id": cid,
            "objs": list(pgate_idxs),
            "walls": [],
            "box": [min(b[0] for b in boxes), min(b[1] for b in boxes), max(b[2] for b in boxes), max(b[3] for b in boxes)],
            "major": False,
            "rigid": True,
        }
        for oi in pgate_idxs:
            obj_cluster[oi] = cid
        clusters.append(cl)

    for oi, o in enumerate(objs):
        if oi in obj_cluster:
            continue
        name = o[0]
        if name.startswith("sgate"):
            continue
        ou0, ov0, ou1, ov1 = obj_box(o, fp)
        cu, cv = (ou0 + ou1) / 2, (ov0 + ov1) / 2
        assigned = None
        for cl in clusters:
            u0, v0, u1, v1 = cl["box"]
            if is_gate_obj(name):
                if u0 - 0.6 <= cu <= u1 + 0.6 and v0 - 0.6 <= cv <= v1 + 0.6:
                    assigned = cl
                    break
            else:
                if u0 - 0.1 <= cu <= u1 + 0.1 and v0 - 0.1 <= cv <= v1 + 0.1:
                    assigned = cl
                    break
        if assigned is not None:
            assigned["objs"].append(oi)
            assigned["box"][0] = min(assigned["box"][0], ou0)
            assigned["box"][1] = min(assigned["box"][1], ov0)
            assigned["box"][2] = max(assigned["box"][2], ou1)
            assigned["box"][3] = max(assigned["box"][3], ov1)
            obj_cluster[oi] = assigned["id"]
        else:
            cid = len(clusters)
            cl = {
                "id": cid,
                "objs": [oi],
                "walls": [],
                "box": [ou0, ov0, ou1, ov1],
                "major": is_major_cluster_obj(name),
                "rigid": True,
            }
            clusters.append(cl)
            obj_cluster[oi] = cid

    return clusters, obj_cluster, wall_cluster


def detect_road_runs(m, axis, u_min, u_max, v_min, v_max):
    """Detect narrow orthogonal road runs (width 1..3) along axis ('u' or 'v').
    Returns list of (start, end_exclusive) in small-tile coordinates.
    """
    ou, ov = m["origin"]
    g = m["ground"]
    H, W = len(g), len(g[0])

    flags = []
    if axis == "u":
        span = max(1, v_max - v_min)
        for u in range(u_min, u_max):
            c = u - ou
            if not (0 <= c < W):
                flags.append(False)
                continue
            cnt = sum(1 for v in range(v_min, v_max) if 0 <= v - ov < H and g[v - ov][c] in ROAD_CHARS)
            flags.append(cnt / span >= 0.35)
        base = u_min
    else:
        span = max(1, u_max - u_min)
        for v in range(v_min, v_max):
            r = v - ov
            if not (0 <= r < H):
                flags.append(False)
                continue
            cnt = sum(1 for u in range(u_min, u_max) if 0 <= u - ou < W and g[r][u - ou] in ROAD_CHARS)
            flags.append(cnt / span >= 0.35)
        base = v_min

    runs = []
    i = 0
    while i < len(flags):
        if flags[i]:
            j = i
            while j < len(flags) and flags[j]:
                j += 1
            width = j - i
            if 1 <= width <= 2:  # widen 1-tile -> 2, 2-tile -> 3; leave >=3 or plazas alone
                runs.append((base + i, base + j))
            i = j
        else:
            i += 1
    return runs


def is_safe_seam(s, axis, clusters, u_min=None, u_max=None, v_min=None, v_max=None):
    """True if no interior rigid cluster strictly spans across integer coordinate s."""
    idx0, idx1 = (0, 2) if axis == "u" else (1, 3)
    for cl in clusters:
        # Exterior props (e.g. background mountains outside city walls) do not block interior seams
        if u_min is not None and (cl["box"][2] <= u_min or cl["box"][0] >= u_max or cl["box"][3] <= v_min or cl["box"][1] >= v_max):
            continue
        a, b = cl["box"][idx0], cl["box"][idx1]
        if a + 0.05 < s < b - 0.05:
            return False
    return True


def plan_axis_seams(m, axis, u_min, u_max, v_min, v_max, clusters, max_add=12):
    """Plan safe seam insertions along axis ('u' or 'v').
    Returns sorted list of (seam_coord, add_count, kind) where kind is 'road' or 'gap'.
    """
    lo, hi = (u_min, u_max) if axis == "u" else (v_min, v_max)
    idx0, idx1 = (0, 2) if axis == "u" else (1, 3)

    # 1. Road seams: widen 1->2 and 2->3
    road_runs = detect_road_runs(m, axis, u_min, u_max, v_min, v_max)
    seams = {}  # s -> [add, kind]
    for r0, r1 in road_runs:
        # Try middle/end of road run for a safe seam
        cand = None
        for s in range(r1, r0 - 1, -1):
            if lo < s < hi and is_safe_seam(s, axis, clusters, u_min, u_max, v_min, v_max):
                cand = s
                break
        if cand is not None:
            seams[cand] = [1, "road"]

    # 2. Building cluster gap seams: find safe seams between major clusters
    major_intervals = []
    for cl in clusters:
        if not cl["major"]:
            continue
        if cl["box"][2] <= u_min or cl["box"][0] >= u_max or cl["box"][3] <= v_min or cl["box"][1] >= v_max:
            continue
        a, b = cl["box"][idx0], cl["box"][idx1]
        if b <= lo or a >= hi:
            continue
        major_intervals.append((a, b))
    major_intervals.sort()

    # Merge overlapping major intervals on this axis to find distinct "bands" of buildings
    bands = []
    for a, b in major_intervals:
        if bands and a <= bands[-1][1] - 0.05:
            bands[-1] = (bands[-1][0], max(bands[-1][1], b))
        else:
            bands.append((a, b))

    # Between consecutive bands, if gap <= 4 tiles, insert +2 (or +1) at a safe seam
    for k in range(len(bands) - 1):
        g0 = math.ceil(bands[k][1] - 0.05)
        g1 = math.floor(bands[k + 1][0] + 0.05)
        gap = g1 - g0
        # Check if a road seam already sits in this gap
        has_road = any(g0 <= s <= g1 and seams[s][1] == "road" for s in seams)
        want = 1 if has_road else (2 if gap <= 2 else (1 if gap <= 4 else 0))
        if want <= 0:
            continue
        # Pick a safe seam in [g0, g1] preferring non-road grass seam
        picked = None
        for s in range(g0, g1 + 1):
            if lo < s < hi and is_safe_seam(s, axis, clusters, u_min, u_max, v_min, v_max) and s not in seams:
                picked = s
                break
        if picked is not None:
            seams[picked] = [want, "gap"]
        elif has_road:
            # Add +1 to the road seam if no separate grass seam exists
            for s in range(g0, g1 + 1):
                if s in seams:
                    seams[s][0] = min(2, seams[s][0] + 1)
                    break

    # Also check if we have clusters tightly packed against the inner wall edge (lo)
    if bands and bands[0][0] - lo <= 1.5:
        s = math.floor(bands[0][0] + 0.05)
        if lo < s < hi and is_safe_seam(s, axis, clusters, u_min, u_max, v_min, v_max) and s not in seams:
            seams[s] = [1, "gap"]

    # Trim if total exceeds max_add (prioritize road seams, then gap seams)
    def total_add():
        return sum(v[0] for v in seams.values())

    while total_add() > max_add:
        # Reduce largest gap seam first
        gap_keys = [s for s, v in seams.items() if v[1] == "gap"]
        if not gap_keys:
            break
        k = max(gap_keys, key=lambda s: (seams[s][0], s))
        seams[k][0] -= 1
        if seams[k][0] <= 0:
            del seams[k]

    # Ensure total_add is EVEN so game size [W, H] grows cleanly by exact whole game cells!
    if total_add() % 2 == 1:
        # Try adding +1 to an existing gap seam or road seam
        gap_keys = [s for s, v in seams.items() if v[1] == "gap"]
        if gap_keys:
            seams[gap_keys[0]][0] += 1
        elif seams:
            first_k = sorted(seams.keys())[0]
            seams[first_k][0] += 1

    return [(s, v[0], v[1]) for s, v in sorted(seams.items())]


def make_mapper(seams):
    """Return function shift(coord) -> delta for any coordinate >= s."""
    def delta(x):
        d = 0
        for s, k, _ in seams:
            if x >= s - 0.05:
                d += k
        return d
    return delta


def expand_ground(m, u_seams, v_seams):
    ou, ov = m["origin"]
    g = m["ground"]
    H, W = len(g), len(g[0])

    # Expand columns (u)
    u_insert = {s: (k, kind) for s, k, kind in u_seams}
    new_rows = []
    for r in range(H):
        row = g[r]
        out = []
        for c in range(W):
            u = ou + c
            if u in u_insert:
                k, kind = u_insert[u]
                if kind == "road":
                    # Duplicate left tile if road, else right tile if road, else '.'
                    left = row[c - 1] if c > 0 else "."
                    cur = row[c]
                    fill = left if left in ROAD_CHARS else (cur if cur in ROAD_CHARS else left)
                else:
                    left = row[c - 1] if c > 0 else "."
                    cur = row[c]
                    # Preserve continuous horizontal roads/water across a vertical gap seam!
                    fill = left if (left == cur or (left in ROAD_CHARS and cur in ROAD_CHARS)) else "."
                out.append(fill * k)
            out.append(row[c])
        new_rows.append("".join(out))

    # Expand rows (v)
    v_insert = {s: (k, kind) for s, k, kind in v_seams}
    final_rows = []
    new_W = len(new_rows[0])
    for r in range(H):
        v = ov + r
        if v in v_insert:
            k, kind = v_insert[v]
            prev = new_rows[r - 1] if r > 0 else "." * new_W
            cur = new_rows[r]
            if kind == "road":
                fill_row = "".join(
                    prev[c] if prev[c] in ROAD_CHARS else (cur[c] if cur[c] in ROAD_CHARS else prev[c])
                    for c in range(new_W)
                )
            else:
                # Preserve continuous vertical roads/water across a horizontal gap seam!
                fill_row = "".join(
                    prev[c] if (prev[c] == cur[c] or (prev[c] in ROAD_CHARS and cur[c] in ROAD_CHARS)) else "."
                    for c in range(new_W)
                )
            for _ in range(k):
                final_rows.append(fill_row)
        final_rows.append(new_rows[r])

    return final_rows


def widen_map(m, fp):
    u_min, u_max, v_min, v_max = detect_city_bounds(m)
    clusters, obj_cluster, wall_cluster = build_clusters(m, fp)

    u_seams = plan_axis_seams(m, "u", u_min, u_max, v_min, v_max, clusters, max_add=12)
    v_seams = plan_axis_seams(m, "v", u_min, u_max, v_min, v_max, clusters, max_add=12)

    du_fn = make_mapper(u_seams)
    dv_fn = make_mapper(v_seams)

    add_u = sum(k for _, k, _ in u_seams)
    add_v = sum(k for _, k, _ in v_seams)

    # Compute exact rigid shift per cluster (using cluster's box start u0, v0)
    cluster_shift = {}
    for cl in clusters:
        u0, v0, _, _ = cl["box"]
        # Use center-safe anchor: since no seam cuts strictly inside (u0, u1),
        # delta(u0 + 0.1) is identical for all points in the cluster!
        cluster_shift[cl["id"]] = (du_fn(u0 + 0.1), dv_fn(v0 + 0.1))

    new_m = json.loads(json.dumps(m))
    new_m["size"] = [m["size"][0] + add_u // 2, m["size"][1] + add_v // 2]
    new_m["ground"] = expand_ground(m, u_seams, v_seams)

    # Transform objects
    obj_shifts = {}
    new_objs = []
    for oi, o in enumerate(m.get("objects") or []):
        o2 = list(o)
        if oi in obj_cluster:
            du, dv = cluster_shift[obj_cluster[oi]]
        else:
            # sgate_open / sgate_closed: shift along its wall axis
            du, dv = du_fn(o[1] + 0.1), dv_fn(o[2] + 0.1)
        o2[1] = o[1] + du
        o2[2] = o[2] + dv
        obj_shifts[(o[1], o[2])] = (du, dv)
        new_objs.append(o2)

    # Re-fill any horizontal pwall_u gaps created by u_seams
    pwall_rows = {}
    for o in new_objs:
        if o[0] in ("pwall_u", "pwall_u_end_m", "pwall_u_end_p", "pwall_u_gate_m", "pwall_u_gate_p"):
            pwall_rows.setdefault(o[2], {})[o[1]] = o[0]
    for pv, by_u in pwall_rows.items():
        end_m = [u for u, n in by_u.items() if n == "pwall_u_end_m"]
        end_p = [u for u, n in by_u.items() if n == "pwall_u_end_p"]
        gate_m = [u for u, n in by_u.items() if n == "pwall_u_gate_m"]
        gate_p = [u for u, n in by_u.items() if n == "pwall_u_gate_p"]
        spans = []
        if end_m and gate_m:
            spans.append((end_m[0] + 1, gate_m[0]))
        if gate_p and end_p:
            spans.append((gate_p[0] + 1, end_p[0]))
        for u0, u1 in spans:
            for u in range(u0, u1):
                if u not in by_u:
                    new_objs.append(["pwall_u", u, pv])

    new_m["objects"] = new_objs

    # Transform walls
    new_walls = []
    for wi, w in enumerate(m.get("walls") or []):
        w2 = json.loads(json.dumps(w))
        if wi in wall_cluster:
            du, dv = cluster_shift[wall_cluster[wi]]
            w2[1] = [w[1][0] + du, w[1][1] + dv]
            w2[2] = [w[2][0] + du, w[2][1] + dv]
        else:
            # City wall (swall): endpoints map via du_fn/dv_fn
            w2[1] = [w[1][0] + du_fn(w[1][0] + 0.1), w[1][1] + dv_fn(w[1][1] + 0.1)]
            w2[2] = [w[2][0] + du_fn(w[2][0] + 0.1), w[2][1] + dv_fn(w[2][1] + 0.1)]
        new_walls.append(w2)
    new_m["walls"] = new_walls

    # Helper: nearest cluster shift for a point (for attached doors/NPCs)
    def nearest_cluster_shift(u, v, max_dist=2.6):
        best = None
        for cl in clusters:
            if not cl["major"]:
                continue
            u0, v0, u1, v1 = cl["box"]
            dx = max(u0 - u, 0.0, u - u1)
            dy = max(v0 - v, 0.0, v - v1)
            dist = math.hypot(dx, dy)
            if dist <= max_dist and (best is None or dist < best[0]):
                best = (dist, cluster_shift[cl["id"]], cl)
        return best

    # Transform exits
    new_exits = []
    for e in m.get("exits") or []:
        e2 = dict(e)
        eu, ev = e["at"]
        if e.get("door"):
            hit = nearest_cluster_shift(eu, ev, max_dist=3.0)
            if hit:
                du, dv = hit[1]
            else:
                du, dv = du_fn(eu + 0.1), dv_fn(ev + 0.1)
            nu, nv = eu + du, ev + dv
            # Keep odd parity if original was odd (for exitCell whole-cell alignment!)
            if eu % 2 == 1 and nu % 2 == 0:
                nu += 1 if du > 0 else -1
            if ev % 2 == 1 and nv % 2 == 0:
                nv += 1 if dv > 0 else -1
            e2["at"] = [nu, nv]
        else:
            du, dv = du_fn(eu + 0.1), dv_fn(ev + 0.1)
            e2["at"] = [eu + du, ev + dv]
        new_exits.append(e2)
    new_m["exits"] = new_exits

    return {
        "map": new_m,
        "u_seams": u_seams,
        "v_seams": v_seams,
        "add_u": add_u,
        "add_v": add_v,
        "du_fn": du_fn,
        "dv_fn": dv_fn,
        "clusters": clusters,
        "cluster_shift": cluster_shift,
        "obj_shifts": obj_shifts,
        "nearest_cluster_shift": nearest_cluster_shift,
    }


def build_blocked_set(m, fp):
    blocked = set()
    for o in m.get("objects") or []:
        name, u, v = o[0], o[1], o[2]
        if name.startswith(("sgate", "stree_bush", "puddle", "wet_patch", "straw_mat")):
            continue
        u0, v0, u1, v1 = obj_box(o, fp)
        for iu in range(math.floor(u0), math.ceil(u1)):
            for iv in range(math.floor(v0), math.ceil(v1)):
                blocked.add((iu, iv))
    for w in m.get("walls") or []:
        (a0, b0), (a1, b1) = w[1], w[2]
        for iu in range(min(a0, a1), max(a0, a1) + 1):
            for iv in range(min(b0, b1), max(b0, b1) + 1):
                blocked.add((iu, iv))
    # Gate passage is open
    for o in m.get("objects") or []:
        if o[0] == "sgate_open":
            blocked.discard((o[1], o[2]))
    return blocked


def check_front_occlusion(u, v, m, fp):
    """Check if any tall object sits in front (+u, +v) of (u, v) within 2.5 tiles."""
    occluders = []
    for o in m.get("objects") or []:
        name = o[0]
        if not name.startswith(TALL_PREFIXES):
            continue
        u0, v0, u1, v1 = obj_box(o, fp)
        # In isometric view, objects with greater u+v and close |u-v| occlude (u, v)
        cu, cv = (u0 + u1) / 2, (v0 + v1) / 2
        if cu >= u - 0.5 and cv >= v - 0.5 and (cu + cv) > (u + v) + 0.5 and (cu + cv) <= (u + v) + 3.5:
            if abs((cu - cv) - (u - v)) <= 2.2:
                occluders.append(f"{name}@({o[1]},{o[2]})")
    return occluders


def snap_open(u, v, blocked, ou, ov, W, H):
    if (u, v) not in blocked:
        return [u, v]
    for rad in range(1, 5):
        for du in range(-rad, rad + 1):
            for dv in range(-rad, rad + 1):
                if abs(du) + abs(dv) != rad:
                    continue
                nu, nv = u + du, v + dv
                if ou <= nu < ou + W and ov <= nv < ov + H and (nu, nv) not in blocked:
                    return [nu, nv]
    return [u, v]


def format_map_json(out):
    lines = ["{"]
    lines.append(f' "id": {json.dumps(out["id"], ensure_ascii=False)},')
    lines.append(f' "name": {json.dumps(out["name"], ensure_ascii=False)},')
    lines.append(f' "format": {out["format"]},')
    lines.append(f' "size": [{out["size"][0]},{out["size"][1]}],')
    lines.append(f' "origin": [{out["origin"][0]},{out["origin"][1]}],')
    if "grass" in out:
        lines.append(f' "grass": {json.dumps(out["grass"], separators=(",", ":"))},')
    lines.append(' "ground": [')
    for i, row in enumerate(out["ground"]):
        comma = "," if i < len(out["ground"]) - 1 else ""
        lines.append(f'  "{row}"{comma}')
    lines.append(" ],")
    if "height" in out:
        lines.append(' "height": [')
        for i, row in enumerate(out["height"]):
            comma = "," if i < len(out["height"]) - 1 else ""
            lines.append(f'  "{row}"{comma}')
        lines.append(" ],")
    lines.append(' "objects": [')
    for i, obj in enumerate(out["objects"]):
        comma = "," if i < len(out["objects"]) - 1 else ""
        lines.append(f'  {json.dumps(obj, separators=(",", ":"))}{comma}')
    lines.append(" ],")
    if out.get("walls"):
        lines.append(' "walls": [')
        for i, w in enumerate(out["walls"]):
            comma = "," if i < len(out["walls"]) - 1 else ""
            lines.append(f'  {json.dumps(w, separators=(",", ":"))}{comma}')
        lines.append(" ]," if out.get("exits") else " ]")
    else:
        if not out.get("exits"):
            lines[-1] = " ]"
    if out.get("exits"):
        lines.append(' "exits": [')
        for i, e in enumerate(out["exits"]):
            comma = "," if i < len(out["exits"]) - 1 else ""
            lines.append(f'  {json.dumps(e, ensure_ascii=False, separators=(",", ":"))}{comma}')
        lines.append(" ]")
    lines.append("}")
    return "\n".join(lines) + "\n"


def remap_explores(map_id, res, fp, dry_run=False):
    new_m = res["map"]
    du_fn, dv_fn = res["du_fn"], res["dv_fn"]
    obj_shifts = res["obj_shifts"]
    nearest = res["nearest_cluster_shift"]
    blocked = build_blocked_set(new_m, fp)
    ou, ov = new_m["origin"]
    H, W = len(new_m["ground"]), len(new_m["ground"][0])

    anomalies = []
    touched_files = []

    for path in sorted(glob.glob(os.path.join(EXPLORE_DIR, "explore*.json"))):
        d = json.load(open(path))
        areas = d.get("Areas") or {}
        changed = False
        for ak, a in areas.items():
            if a.get("Map") != map_id:
                continue
            changed = True
            fn = os.path.basename(path)

            # Start.At if Start.Area == ak
            if (d.get("Start") or {}).get("Area") == ak and "At" in d["Start"]:
                su, sv = d["Start"]["At"]
                hit = nearest(su, sv, max_dist=2.2)
                du, dv = hit[1] if hit else (du_fn(su + 0.1), dv_fn(sv + 0.1))
                d["Start"]["At"] = snap_open(su + du, sv + dv, blocked, ou, ov, W, H)

            # Area.At
            if "At" in a:
                au, av = a["At"]
                du, dv = du_fn(au + 0.1), dv_fn(av + 0.1)
                a["At"] = snap_open(au + du, av + dv, blocked, ou, ov, W, H)

            # Exits
            for e in a.get("Exits") or []:
                if "Object" in e and tuple(e["Object"]) in obj_shifts:
                    du, dv = obj_shifts[tuple(e["Object"])]
                    e["Object"] = [e["Object"][0] + du, e["Object"][1] + dv]
                    eu, ev = e["At"]
                    e["At"] = snap_open(eu + du, ev + dv, blocked, ou, ov, W, H)
                else:
                    eu, ev = e["At"]
                    hit = nearest(eu, ev, max_dist=2.5)
                    du, dv = hit[1] if hit else (du_fn(eu + 0.1), dv_fn(ev + 0.1))
                    # Gate exit stays on gate tile even if wall-adjacent
                    if (eu, ev) in obj_shifts:
                        du, dv = obj_shifts[(eu, ev)]
                        e["At"] = [eu + du, ev + dv]
                    else:
                        e["At"] = snap_open(eu + du, ev + dv, blocked, ou, ov, W, H)

            # Signs
            for s in a.get("Signs") or []:
                su, sv = s["At"]
                if (su, sv) in obj_shifts:
                    du, dv = obj_shifts[(su, sv)]
                    s["At"] = [su + du, sv + dv]
                else:
                    hit = nearest(su, sv, max_dist=2.5)
                    du, dv = hit[1] if hit else (du_fn(su + 0.1), dv_fn(sv + 0.1))
                    s["At"] = [su + du, sv + dv]

            # People
            for pk, p in (a.get("People") or {}).items():
                if "At" not in p:
                    continue
                pu, pv = p["At"]
                hit = nearest(pu, pv, max_dist=2.5)
                du, dv = hit[1] if hit else (du_fn(pu + 0.1), dv_fn(pv + 0.1))
                nu, nv = snap_open(pu + du, pv + dv, blocked, ou, ov, W, H)
                p["At"] = [nu, nv]

                # Patrol
                if "Move" in p and "Patrol" in p["Move"]:
                    new_patrol = []
                    for pt in p["Move"]["Patrol"]:
                        tu, tv = pt
                        tdu, tdv = du_fn(tu + 0.1), dv_fn(tv + 0.1)
                        new_patrol.append(snap_open(tu + tdu, tv + tdv, blocked, ou, ov, W, H))
                    p["Move"]["Patrol"] = new_patrol

                # Anomaly check 1: spatial words in Talk / Chatter
                texts = []
                if p.get("Chatter"):
                    texts.append(p["Chatter"])
                for line in p.get("Talk") or []:
                    if len(line) >= 2:
                        texts.append(line[1])
                joined = " / ".join(texts)
                matched_words = [w for w in SPATIAL_WORDS if w in joined]
                occs = check_front_occlusion(nu, nv, new_m, fp)
                if matched_words or occs:
                    anomalies.append({
                        "where": f"{fn}/{ak}",
                        "person": pk,
                        "old_at": [pu, pv],
                        "new_at": [nu, nv],
                        "face": p.get("Face", ""),
                        "spatial_words": matched_words,
                        "occluders": occs,
                        "text": joined[:120],
                    })

            # PopulationNote check: if walkable interior area is large and no PopulationNote exists
            if not a.get("PopulationNote") and a.get("Scale") != "sparse":
                # Estimate interior walkable tiles
                u_min, u_max, v_min, v_max = detect_city_bounds(new_m)
                est_walk = sum(
                    1 for u in range(u_min, u_max) for v in range(v_min, v_max)
                    if (u, v) not in blocked
                )
                seen = set()
                for pk in (a.get("People") or {}):
                    k = pk[:pk.index("@")] if "@" in pk and "#" not in pk else pk
                    seen.add(k)
                if est_walk > 0 and len(seen) / (est_walk / 100.0) < 0.55:
                    a["PopulationNote"] = "도로와 건물 간격을 넓혀 확장한 성안 거리로 기존 인물 배치를 유지함"

        if changed:
            touched_files.append(os.path.basename(path))
            if not dry_run:
                with open(path, "w") as f:
                    json.dump(d, f, ensure_ascii=False, indent=1)
                    f.write("\n")

    return touched_files, anomalies


def map_cell(pt, du_fn, dv_fn):
    """Map scene game-cell [cu, cv] via small-tile (2*cu+1, 2*cv+1)."""
    cu, cv = pt[0], pt[1]
    su, sv = 2.0 * cu + 1.0, 2.0 * cv + 1.0
    du, dv = du_fn(su + 0.1), dv_fn(sv + 0.1)
    nu = round((su + du - 1.0) / 2.0, 2)
    nv = round((sv + dv - 1.0) / 2.0, 2)
    if nu == int(nu):
        nu = int(nu)
    if nv == int(nv):
        nv = int(nv)
    return [nu, nv]


def remap_scenes(map_id, res, dry_run=False):
    du_fn, dv_fn = res["du_fn"], res["dv_fn"]
    touched = []
    scene_notes = []

    for path in sorted(glob.glob(os.path.join(SCENES_DIR, "ch*.json"))):
        d = json.load(open(path))
        changed = False
        for sid, s in (d.get("Scenes") or {}).items():
            if s.get("Map") != map_id:
                continue
            changed = True
            fn = os.path.basename(path)
            changes = []
            for ak, actor in (s.get("Cast") or {}).items():
                if "At" in actor:
                    old = list(actor["At"])
                    actor["At"] = map_cell(old, du_fn, dv_fn)
                    changes.append(f"{ak}: {old}->{actor['At']}")
            for amb in s.get("Ambient") or []:
                if "At" in amb:
                    amb["At"] = map_cell(amb["At"], du_fn, dv_fn)
            for nid, groups_list in (s.get("Beats") or {}).items():
                for groups in groups_list:
                    for grp in groups:
                        for step in grp:
                            for key in ("Move", "Enter"):
                                if key in step:
                                    step[key] = map_cell(step[key], du_fn, dv_fn)
                            if "Via" in step:
                                step["Via"] = [map_cell(p, du_fn, dv_fn) for p in step["Via"]]
            scene_notes.append({"scene": f"{fn}/{sid}", "cast_changes": changes})

        if changed:
            touched.append(os.path.basename(path))
            if not dry_run:
                with open(path, "w") as f:
                    json.dump(d, f, ensure_ascii=False, indent=1)
                    f.write("\n")

    return touched, scene_notes


def process_map(map_id, fp, dry_run=False):
    path = os.path.join(MAPS_DIR, f"{map_id}.json")
    m = json.load(open(path))
    res = widen_map(m, fp)
    if not dry_run:
        with open(path, "w") as f:
            f.write(format_map_json(res["map"]))
    exp_files, anomalies = remap_explores(map_id, res, fp, dry_run=dry_run)
    scn_files, scene_notes = remap_scenes(map_id, res, dry_run=dry_run)

    return {
        "map_id": map_id,
        "old_size": m["size"],
        "new_size": res["map"]["size"],
        "old_grid": [len(m["ground"][0]), len(m["ground"])],
        "new_grid": [len(res["map"]["ground"][0]), len(res["map"]["ground"])],
        "u_seams": res["u_seams"],
        "v_seams": res["v_seams"],
        "explore_files": exp_files,
        "scene_files": scn_files,
        "anomalies": anomalies,
        "scenes": scene_notes,
    }


def main():
    ap = argparse.ArgumentParser(description="Widen orthogonal walled city scene maps.")
    ap.add_argument("maps", nargs="+", help="Map IDs, e.g. S_xindu S_beihai S_xiaopei")
    ap.add_argument("--dry-run", action="store_true")
    ap.add_argument("--report", help="Write JSON anomaly report to path")
    args = ap.parse_args()

    fp = load_footprints()
    reports = []
    for mid in args.maps:
        rep = process_map(mid, fp, dry_run=args.dry_run)
        reports.append(rep)
        print(f"=== {mid}: size {rep['old_size']} -> {rep['new_size']}, grid {rep['old_grid']} -> {rep['new_grid']} ===")
        print(f"  u_seams: {rep['u_seams']}")
        print(f"  v_seams: {rep['v_seams']}")
        print(f"  explores: {rep['explore_files']}, scenes: {rep['scene_files']}")
        occ_cnt = sum(1 for a in rep["anomalies"] if a["occluders"])
        sp_cnt = sum(1 for a in rep["anomalies"] if a["spatial_words"])
        print(f"  anomaly flags: {occ_cnt} occlusion candidates, {sp_cnt} spatial-dialogue NPCs")

    if args.report:
        with open(args.report, "w") as f:
            json.dump(reports, f, ensure_ascii=False, indent=2)
        print(f"Wrote report to {args.report}")


if __name__ == "__main__":
    main()
