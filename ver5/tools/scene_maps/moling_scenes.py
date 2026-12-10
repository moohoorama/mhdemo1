#!/usr/bin/env python3
"""Generate the three chapter 39v Moling scene maps with generous 12-cell aprons
(origin [-24, -24]) so map edges never appear on screen, and with the lush
Danyang/Jingzhou/Jiangnan southern grass tint (hue 14, sat 1.3, val 0.86):

  - S_moling_river_raid.json : Yangtze south bank right after Lu Xun's supply-fleet raid
  - S_moling_manor_raid.json : Jiangnan noble manor compound & surrounding village after Gan Ning's raid
  - S_moling_camp.json       : Liu Bei's Moling riverside expedition camp
"""
import json
import math
import random
import subprocess
from pathlib import Path

GFX = Path(__file__).resolve().parents[2] / "assets/graphics"
GRASS_JIANGNAN = {"hue": 14, "sat": 1.3, "val": 0.86}
MARGIN = 24  # 24 small tiles = 12 full game cells past every play edge


class SceneBuilder:
    def __init__(self, map_id, name, w_cells, h_cells, margin=MARGIN):
        self.id = map_id
        self.name = name
        self.w = w_cells
        self.h = h_cells
        self.m = margin
        self.cols = w_cells * 2 + 2 * margin
        self.rows = h_cells * 2 + 2 * margin
        self.u_min = -margin
        self.u_max = w_cells * 2 + margin - 1
        self.v_min = -margin
        self.v_max = h_cells * 2 + margin - 1
        self.ground = [["."] * self.cols for _ in range(self.rows)]
        self.objects = []
        self.walls = []

    def set_tile(self, u, v, ch):
        iu, iv = u + self.m, v + self.m
        if 0 <= iu < self.cols and 0 <= iv < self.rows:
            self.ground[iv][iu] = ch

    def get_tile(self, u, v):
        iu, iv = u + self.m, v + self.m
        if 0 <= iu < self.cols and 0 <= iv < self.rows:
            return self.ground[iv][iu]
        return "."

    def paint(self, u0, v0, u1, v1, ch):
        for v in range(v0, v1 + 1):
            for u in range(u0, u1 + 1):
                self.set_tile(u, v, ch)

    def obj(self, name, u, v, dx=0, dy=0):
        item = [name, u, v]
        if dx or dy:
            item.extend([dx, dy])
        self.objects.append(item)

    def wall(self, family, u0, v0, u1, v1):
        self.walls.append([family, [u0, v0], [u1, v1]])

    def write(self):
        art = {
            "id": self.id,
            "name": self.name,
            "format": 2,
            "size": [self.w, self.h],
            "origin": [-self.m, -self.m],
            "grass": GRASS_JIANGNAN,
            "ground": ["".join(row) for row in self.ground],
            "objects": self.objects,
        }
        if self.walls:
            art["walls"] = self.walls
        out = GFX / "maps" / f"{self.id}.json"
        out.write_text(json.dumps(art, ensure_ascii=False, indent=1) + "\n", encoding="utf-8")
        subprocess.run(["go", "run", "./cmd/_walkmap", "-fmt", self.id], cwd=GFX.parents[1], check=True)
        print(f"Wrote {out.name}: size={[self.w, self.h]} origin={[-self.m, -self.m]} ground={self.cols}x{self.rows} objs={len(self.objects)} walls={len(self.walls)}")


def build_river_raid():
    sb = SceneBuilder("S_moling_river_raid", "장강 남안 · 보급 수로", 22, 16)
    rnd = random.Random(3901)

    # Organic curving Yangtze shoreline running all the way from v=-24 to v=55
    for v in range(sb.v_min, sb.v_max + 1):
        # Bank gently curves around U=17..19, with a wider sandy supply landing near v=10..19
        curve = int(round(1.6 * math.sin(v * 0.14) + 0.8 * math.cos(v * 0.07)))
        water_start = 18 + curve
        beach_w = 10 if 10 <= v <= 18 else 4
        if 8 <= v <= 20:
            beach_w = max(beach_w, 6)
        beach_start = water_start - beach_w
        sb.paint(water_start, v, sb.u_max, v, "~")
        sb.paint(beach_start, v, water_start - 1, v, "d")

    # Inland dirt supply road approaching the landing from NW/west
    sb.paint(sb.u_min, 13, 12, 16, "d")
    sb.paint(-4, 6, 8, 12, "d")

    # Riverside supply depot & burnt landing cottage further inland (NW of Huang Zhong)
    sb.obj("jiangnan_cottage_1_burnt", 5, 6, -8, -4)
    sb.obj("jiangnan_cottage_4", -5, 9, 8, -4)
    sb.obj("tent_round", 2, 19)
    sb.obj("grain_cart", 6, 12)
    sb.obj("grain_sack", 9, 10)
    sb.obj("grain_sack", 13, 12)
    sb.obj("water_jar", 8, 9)
    sb.obj("broken_spear", 14, 15)
    sb.obj("fallen_flag", 12, 19)
    sb.obj("broken_spear", 16, 21)
    sb.obj("rubble_1", 10, 14)

    # Intact rescue/patrol boats moored along the shore
    sb.obj("boat_u", 21, 8)
    sb.obj("boat_v", 19, 21)
    sb.obj("boat_u", 22, -4)
    sb.obj("boat_v", 20, 32)

    # Focal burning wrecks, drifting planks & Shu survivors right in front of Huang Zhong
    sb.obj("wreck_boat_half", 26, 12)
    sb.obj("wreck_boat_half", 32, 18)
    sb.obj("wreck_boat_half", 24, 24)
    sb.obj("wreck_boat_half", 35, 6)
    sb.obj("wreck_boat_half", 30, 30)

    sb.obj("drift_planks", 22, 14)
    sb.obj("drift_planks", 29, 15)
    sb.obj("drift_planks", 27, 21)
    sb.obj("drift_planks", 35, 13)
    sb.obj("drift_planks", 25, 4)
    sb.obj("drift_planks", 38, 22)
    sb.obj("drift_planks", 28, 27)
    sb.obj("drift_planks", 23, -1)
    sb.obj("drift_planks", 33, 34)

    sb.obj("shu_clinging_log", 23, 17)
    sb.obj("shu_clinging_log", 31, 23)
    sb.obj("shu_clinging_log", 28, 9)
    sb.obj("shu_wreck_exhausted", 28, 18)
    sb.obj("shu_wreck_exhausted", 34, 15)

    # Lush Jiangnan riverbank woods (bamboo, willow, broadleaf, pine) covering the entire inland side & margins
    tree_types = [
        "stree_bamboo_0", "stree_bamboo_1", "stree_willow",
        "stree_broad_0", "stree_broad_1", "stree_pine_0", "stree_pine_1", "stree_bush_0", "stree_bush_1"
    ]
    placed = [(5, 6), (-5, 9), (2, 19), (6, 12), (9, 10), (13, 12), (15, 15), (17, 17), (15, 20)]
    # Hand-placed framing trees near camera
    for name, u, v in [
        ("stree_bamboo_0", 11, 4), ("stree_willow", 14, 6), ("stree_bamboo_1", 10, 25),
        ("stree_willow", 14, 28), ("stree_pine_0", 4, 2), ("stree_broad_1", 0, 12),
        ("stree_pine_1", 6, 25), ("stree_bamboo_0", -2, 20), ("stree_willow", 15, -3),
        ("stree_bamboo_1", 9, -6), ("stree_broad_0", 3, -4), ("stree_willow", 14, 34),
    ]:
        sb.obj(name, u, v)
        placed.append((u, v))

    # Fill outer inland apron naturally so no bare lawn exists near edges
    for v in range(sb.v_min + 2, sb.v_max - 2, 4):
        for u in range(sb.u_min + 2, 15, 4):
            ju = u + rnd.randint(-1, 1)
            jv = v + rnd.randint(-1, 1)
            if sb.get_tile(ju, jv) != ".":
                continue
            if any(abs(ju - pu) < 4 and abs(jv - pv) < 4 for pu, pv in placed):
                continue
            # Keep immediate landing sightline open
            if 6 <= ju <= 17 and 9 <= jv <= 22:
                continue
            sb.obj(rnd.choice(tree_types), ju, jv)
            placed.append((ju, jv))

    sb.write()


def build_manor_raid():
    sb = SceneBuilder("S_moling_manor_raid", "말릉 근교 · 호족 마을과 대저택", 22, 16)
    rnd = random.Random(3902)

    # 1. Village street grid (modeled on S_road_town & S_luoyang & S_jiangling)
    # Main east-west road right in front of the manor compound
    sb.paint(sb.u_min, 21, sb.u_max, 24, "d")
    # Main north-south avenue from the manor front gate southwards (Wei Yan's approach road)
    sb.paint(20, 21, 23, sb.v_max, "d")
    # Side lanes forming proper village quarters
    sb.paint(8, -10, 9, sb.v_max, "d")
    sb.paint(35, -10, 36, sb.v_max, "d")
    sb.paint(sb.u_min, 0, sb.u_max, 1, "d")      # north back lane behind the manor
    sb.paint(sb.u_min, 35, sb.u_max, 36, "d")    # south village lane

    # 2. Grand Jiangnan Noble Manor Compound (U=12..32, V=3..17)
    # Stone-paved courtyard & forecourt right outside the front gate
    sb.paint(13, 4, 31, 16, "i")
    sb.paint(19, 18, 24, 20, "i")
    # Compound tiled walls (jiangnan_twall) with grand front gate (jiangnan_tgate_u)
    sb.wall("jiangnan_twall", 12, 3, 32, 3)      # north back wall
    sb.wall("jiangnan_twall", 12, 4, 12, 17)     # west wall
    sb.wall("jiangnan_twall", 32, 4, 32, 17)     # east wall
    sb.wall("jiangnan_twall", 13, 17, 20, 17)    # south wall (left of gate)
    sb.wall("jiangnan_twall", 23, 17, 31, 17)    # south wall (right of gate)
    sb.obj("jiangnan_tgate_u", 22, 17, -8, -4)   # grand front gate

    # Main manor buildings inside the courtyard (3D cel-shaded burnt Jiangnan hall & wing!)
    sb.obj("jiangnan_manor_burnt_u", 21, 7, -8, -4)     # 3D burned grand manor hall
    sb.obj("jiangnan_wing_burnt_v", 15, 12, 0, -8)      # 3D burned west granary/wing
    sb.obj("jiangnan_mansion_1_r", 29, 13, 0, -8)       # intact east wing
    sb.obj("pavilion", 30, 5)                           # garden pavilion
    sb.obj("taihu_rock", 14, 6)
    sb.obj("stree_plum_1", 14, 15, 0, -8)
    sb.obj("stree_willow", 26, 15, 0, -8)
    sb.obj("rubble_1", 19, 11)
    sb.obj("rubble_2", 25, 11)
    sb.obj("grain_sack", 18, 15)
    sb.obj("grain_sack", 26, 15)
    sb.obj("broken_spear", 20, 14)
    sb.obj("fallen_flag", 24, 14)

    # Raid aftermath right outside the manor gate (leaving U=20..23, V=18..55 clear for Wei Yan & official!)
    sb.obj("grain_cart", 27, 19)
    sb.obj("grain_sack", 17, 19)
    sb.obj("water_jar", 16, 18)
    sb.obj("broken_spear", 25, 20)
    sb.obj("fallen_flag", 15, 20)
    sb.obj("rubble_1", 29, 20)
    sb.obj("notice_post", 33, 20)

    # 3. West Quarter — Retainer's walled house & Jiangnan cottages (north of main road)
    sb.paint(-1, 8, 5, 16, "d")
    sb.wall("jiangnan_ewall", -2, 7, 6, 7)
    sb.wall("jiangnan_ewall", -2, 8, -2, 17)
    sb.wall("jiangnan_ewall", 6, 8, 6, 17)
    sb.wall("jiangnan_ewall", -1, 17, 1, 17)
    sb.wall("jiangnan_ewall", 4, 17, 5, 17)
    sb.obj("jiangnan_egate_u", 3, 17, -8, -4)
    sb.obj("jiangnan_wing_burnt_v", 2, 12, 0, -8)
    sb.obj("well", 10, 19)
    sb.obj("water_jar", 7, 19)
    sb.obj("jiangnan_cottage_2", -8, 15, 0, -8)
    sb.obj("jiangnan_cottage_4", -12, 18, 8, -4)
    sb.obj("house_burnt", -6, 6)
    sb.obj("jiangnan_cottage_4_r", -13, 9, -8, -4)

    # 4. East Quarter — Village tavern, shops, market stalls & homes (north of main road)
    sb.paint(37, 15, 47, 20, "d")
    sb.obj("jiangnan_tavern", 41, 17, -8, -4)
    sb.obj("jiangnan_shop_r", 48, 16)
    sb.obj("house_burnt", 41, 9)
    sb.obj("jiangnan_cottage_4_r", 48, 8, -8, -4)
    sb.obj("jiangnan_cottage_2", 54, 15, 0, -8)
    sb.obj("market_stall", 37, 19, 0, -8)
    sb.obj("market_stall_jar", 45, 19, 0, -8)
    sb.obj("grain_sack", 38, 16)
    sb.obj("straw_mat", 44, 16)

    # 5. South-West Village Quarter (south of main road V=24, west of avenue U=20)
    sb.paint(11, 25, 19, 34, "d")
    sb.obj("jiangnan_cottage_1", 14, 28, -8, -4)
    sb.obj("house_burnt", 14, 33)
    sb.obj("well", 18, 28)
    sb.obj("water_jar", 17, 26)
    sb.obj("straw_mat", 12, 26)
    sb.obj("market_stall_cloth", 18, 25, 0, -8)

    sb.obj("jiangnan_cottage_2", 2, 28, 0, -8)
    sb.obj("jiangnan_cottage_4", 4, 33, 8, -4)
    sb.obj("jiangnan_cottage_3", -5, 29, -8, -4)
    sb.obj("jiangnan_cottage_1_r", -11, 29, 8, -4)
    sb.wall("jiangnan_fence", -1, 26, 6, 26)
    sb.wall("jiangnan_fence", -1, 27, -1, 33)
    sb.wall("jiangnan_fence", 6, 27, 6, 33)

    # 6. South-East Village Quarter (south of main road V=24, east of avenue U=23)
    sb.paint(24, 25, 34, 34, "d")
    sb.obj("jiangnan_cottage_4", 29, 28, 8, -4)
    sb.obj("house_burnt", 29, 33)
    sb.obj("grain_cart", 26, 26)
    sb.obj("grain_sack", 25, 29)
    sb.obj("broken_spear", 25, 32)
    sb.obj("jiangnan_smithy", 41, 28, -8, -4)
    sb.obj("jiangnan_cottage_1_r", 48, 29, 8, -4)
    sb.obj("jiangnan_cottage_4", 42, 33, 8, -4)
    sb.obj("jiangnan_cottage_3", 54, 29, -8, -4)

    # 7. North Back-Lane Cottages & Outer Paddy Fields (so margins look like a living Jiangnan town)
    for name, u, v, dx, dy in [
        ("jiangnan_cottage_4", 15, -5, 8, -4),
        ("jiangnan_cottage_2_r", 24, -6, 0, -8),
        ("jiangnan_cottage_4_r", 31, -5, -8, -4),
        ("jiangnan_cottage_1", 2, -6, -8, -4),
        ("jiangnan_cottage_3", 42, -5, -8, -4),
        ("jiangnan_cottage_4", 14, 41, 8, -4),
        ("jiangnan_cottage_2", 29, 41, 0, -8),
        ("jiangnan_cottage_1", 4, 41, -8, -4),
        ("jiangnan_cottage_4_r", 40, 41, -8, -4),
    ]:
        sb.obj(name, u, v, dx, dy)

    # Southern & outer Jiangnan rice paddies
    for u, v in [
        (-8, 39), (-2, 39), (-8, 44), (-2, 44),
        (10, 46), (16, 46), (28, 46), (34, 46), (44, 46),
        (48, 40), (54, 40), (-14, 20), (-14, 34),
        (12, -12), (18, -12), (26, -12), (32, -12),
    ]:
        sb.obj("jiangnan_field_paddy", u, v)

    # 8. Trees framing the manor, roads, and outer margins
    framed_trees = [
        ("stree_willow", 11, 2), ("stree_bamboo_0", 34, 2), ("stree_plum_0", 10, 12),
        ("stree_bamboo_1", 34, 9), ("stree_willow", 7, 25), ("stree_broad_1", 37, 25),
        ("stree_plum_1", 11, 31), ("stree_bamboo_0", 34, 32), ("stree_broad_0", 17, 34),
        ("stree_willow", 25, 34), ("stree_pine_0", 10, -2), ("stree_bamboo_1", 37, -2),
        ("stree_willow", 20, -2), ("stree_broad_1", 4, 2), ("stree_pine_1", 47, 2),
    ]
    used = [(o[1], o[2]) for o in sb.objects]
    for name, u, v in framed_trees:
        sb.obj(name, u, v, 0, -8)
        used.append((u, v))

    outer_trees = [
        "stree_bamboo_0", "stree_bamboo_1", "stree_willow",
        "stree_broad_0", "stree_broad_1", "stree_plum_0", "stree_plum_1",
        "stree_pine_0", "stree_pine_1", "stree_bush_0", "stree_bush_1"
    ]
    for v in range(sb.v_min + 2, sb.v_max - 2, 5):
        for u in range(sb.u_min + 2, sb.u_max - 2, 5):
            # Don't drop random trees inside the core village/manor rectangle
            if -6 <= u <= 50 and -4 <= v <= 38:
                continue
            ju = u + rnd.randint(-1, 1)
            jv = v + rnd.randint(-1, 1)
            if sb.get_tile(ju, jv) != ".":
                continue
            if any(abs(ju - pu) < 4 and abs(jv - pv) < 4 for pu, pv in used):
                continue
            sb.obj(rnd.choice(outer_trees), ju, jv, 0, -8)
            used.append((ju, jv))

    sb.write()


def build_moling_camp():
    """Double-square palisade expedition camp matching B39V's iconic battlefield layout:
      - Outer palisade square (U=4..40, V=2..34) with 4 fortified gates (N/W/E/S)
      - Inner palisade square (U=14..30, V=10..24) housing Liu Bei's command tent & map table
      - Symmetrically spaced camp tents in the outer corridor echoing B39V's 21 camps
      - Camp supply/tool merchant stall in the SW outer yard for pre-battle explore
      - Yangtze River flowing along the NW/west bank (U <= -4) with Shu patrol boats
      - 12-cell apron (origin [-24, -24]) so map edges never appear
    """
    sb = SceneBuilder("S_moling_camp", "말릉 근교 유비군 진영", 24, 20)
    rnd = random.Random(3903)

    # 1. Yangtze River flowing continuously along the west/NW bank (U <= -4) from V=-24 to V=63
    for v in range(sb.v_min, sb.v_max + 1):
        w_end = -4 + int(round(1.0 * math.sin(v * 0.14)))
        sb.paint(sb.u_min, v, w_end, v, "~")
        sb.paint(w_end + 1, v, w_end + 3, v, "d")

    # 2. Packed-earth floor inside the entire double-square camp (U=4..40, V=2..34)
    sb.paint(4, 2, 40, 34, "d")
    # Four approach avenues leading straight out of the 4 outer camp gates off-screen!
    sb.paint(20, sb.v_min, 24, 2, "d")         # north avenue
    sb.paint(20, 34, 24, sb.v_max, "d")        # south main avenue
    sb.paint(-3, 15, 4, 19, "d")               # west river-landing road
    sb.paint(40, 15, sb.u_max, 19, "d")        # east road toward Moling

    # 3. Outer Palisade Square (U=4..40, V=2..34) with 4 guarded gates
    # North outer wall (gate U=20..24)
    sb.wall("bashu_fence", 4, 2, 19, 2)
    sb.wall("bashu_fence", 25, 2, 40, 2)
    # West outer wall (gate V=15..19)
    sb.wall("bashu_fence", 4, 3, 4, 14)
    sb.wall("bashu_fence", 4, 20, 4, 34)
    # East outer wall (gate V=15..19)
    sb.wall("bashu_fence", 40, 3, 40, 14)
    sb.wall("bashu_fence", 40, 20, 40, 34)
    # South outer wall (gate U=20..24)
    sb.wall("bashu_fence", 5, 34, 19, 34)
    sb.wall("bashu_fence", 25, 34, 39, 34)

    # 4. Inner Palisade Square (U=14..30, V=10..24) with 4 inner gates
    # North inner wall (gate U=21..23)
    sb.wall("bashu_fence", 14, 10, 20, 10)
    sb.wall("bashu_fence", 24, 10, 30, 10)
    # West inner wall (gate V=16..18)
    sb.wall("bashu_fence", 14, 11, 14, 15)
    sb.wall("bashu_fence", 14, 19, 14, 24)
    # East inner wall (gate V=16..18)
    sb.wall("bashu_fence", 30, 11, 30, 15)
    sb.wall("bashu_fence", 30, 19, 30, 24)
    # South inner wall (wide gate U=20..24)
    sb.wall("bashu_fence", 15, 24, 19, 24)
    sb.wall("bashu_fence", 25, 24, 29, 24)

    # 5. Inner Command HQ furnishings (exact original coordinates for ch39v scenes!)
    for name, u, v in [
        ("command_tent", 22, 12),
        ("command_flag", 18, 13),
        ("command_flag", 26, 13),
        ("map_table", 22, 16),
        ("brazier", 18, 18),
        ("brazier", 26, 18),
        ("weapon_rack", 16, 22),
        ("armor_stand", 28, 22),
    ]:
        sb.obj(name, u, v)

    # 6. Symmetrically arrayed outer-ring tents & camp gear (mirroring B39V's 21 camps!)
    for name, u, v in [
        # North corridor tents
        ("tent_round", 9, 6), ("tent_round", 15, 6),
        ("tent_round", 29, 6), ("tent_round", 35, 6),
        ("command_flag", 19, 5), ("command_flag", 25, 5),
        # West corridor tents
        ("tent_round", 9, 12), ("tent_round", 9, 23), ("tent_round", 9, 30),
        ("weapon_rack", 12, 12), ("grain_sack", 12, 22),
        # East corridor tents
        ("tent_round", 35, 12), ("tent_round", 35, 23), ("tent_round", 35, 30),
        ("armor_stand", 32, 12), ("grain_cart", 34, 27),
        # South corridor: tool merchant stall in sunlit SW yard (U=12..15, V=27..30) + SE tent
        ("market_stall", 14, 27), ("grain_cart", 12, 30), ("grain_sack", 14, 30),
        ("tent_round", 29, 28),
        ("brazier", 19, 26), ("brazier", 25, 26),
        ("brazier", 19, 31), ("brazier", 25, 31),
        # 4 Outer Gate fortifications (watchtowers + antler barriers)
        ("watchtower", 18, 3), ("watchtower", 26, 3),
        ("antler_barrier_v", 17, 0), ("antler_barrier_v", 27, 0),
        ("watchtower", 18, 33), ("watchtower", 26, 33),
        ("antler_barrier_v", 17, 36), ("antler_barrier_v", 27, 36),
        ("watchtower", 5, 13), ("watchtower", 5, 21),
        ("watchtower", 39, 13), ("watchtower", 39, 21),
        ("antler_barrier", 42, 13), ("antler_barrier", 42, 21),
        # Moored Shu patrol & supply boats along the west Yangtze bank
        ("boat_v", -6, 10), ("boat_v", -6, 18), ("boat_v", -5, 28), ("boat_v", -6, -2),
        ("grain_sack", 1, 14), ("grain_cart", 1, 21),
    ]:
        sb.obj(name, u, v)

    # 7. Lush Jiangnan groves outside the double-square camp & deep into the margins
    used = [(o[1], o[2]) for o in sb.objects]
    for name, u, v in [
        ("stree_willow", 1, 6), ("stree_bamboo_0", 1, 27), ("stree_willow", 1, 36),
        ("stree_bamboo_1", 10, -2), ("stree_pine_1", 34, -2), ("stree_bamboo_0", 44, 6),
        ("stree_pine_0", 45, 26), ("stree_willow", 44, 34), ("stree_bamboo_1", 12, 38),
        ("stree_broad_1", 32, 38), ("stree_willow", 1, -4), ("stree_bamboo_0", 44, -2),
    ]:
        sb.obj(name, u, v)
        used.append((u, v))

    tree_types = [
        "stree_bamboo_0", "stree_bamboo_1", "stree_willow",
        "stree_broad_0", "stree_broad_1", "stree_pine_0", "stree_pine_1", "stree_bush_0"
    ]
    for v in range(sb.v_min + 2, sb.v_max - 2, 5):
        for u in range(0, sb.u_max - 2, 5):
            if 2 <= u <= 43 and -1 <= v <= 37:
                continue
            ju = u + rnd.randint(-1, 1)
            jv = v + rnd.randint(-1, 1)
            if sb.get_tile(ju, jv) != ".":
                continue
            if any(abs(ju - pu) < 4 and abs(jv - pv) < 4 for pu, pv in used):
                continue
            sb.obj(rnd.choice(tree_types), ju, jv)
            used.append((ju, jv))

    sb.write()


if __name__ == "__main__":
    build_river_raid()
    build_manor_raid()
    build_moling_camp()
