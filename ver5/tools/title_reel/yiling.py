"""Export the Yiling title in native 1280×850 scene coordinates."""

import json
import subprocess
from pathlib import Path
from random import Random

OUT = Path(__file__).resolve().parents[2] / "assets/graphics/title/yiling"
OUT.mkdir(exist_ok=True)
rng = Random(222)
objects, ground, fires, tents = [], [], [], []
cast = {}
fences = []


def cell(x, y):
    return 24 + (y - 425) / 32 + (x - 640) / 64, 24 + (y - 425) / 32 - (x - 640) / 64


def prop(name, x, y):
    u, v = cell(x, y)
    a, b = round(2 * u + 0.5), round(2 * v + 0.5)
    objects.append([name, a, b, x - 640 - 16 * (a - b), y - 425 - 8 * (a + b - 97)])


layout = json.loads(
    subprocess.check_output(["node", Path(__file__).with_name("yiling_routes.js")])
)
battle = json.loads((OUT.parents[2] / "scenario/hero/maps/map40r.json").read_text())
stage = json.loads((OUT.parents[2] / "scenario/hero/stage40r.json").read_text())
# One battle cell covers four small scene tiles. Keep the east-west road
# and its cross streets, with forest in place of the river and mountains.
for v in range(-4, 100):
    row = ""
    for u in range(-4, 100):
        x = max(0, min(43, u // 2 - 2))
        y = max(3, min(17, v // 2 - 14))
        tile = battle["Cells"][f"{x},{y}"][0]
        if tile == "l" and not any(
            battle["Cells"][f"{x + dx},{y + dy}"][0] == "l"
            for dx, dy in [(1, 0), (-1, 0), (0, 1), (0, -1)]
        ):
            tile = "g"
        row += "d" if tile in "ld" else "."
    ground.append(row)

for (x, y), (xx, yy) in layout["walls"]:
    step = 32 if xx > x else -32
    for a in range(x, xx, step):
        b = min(a + step, xx) if step > 0 else max(a + step, xx)
        cx = (a + b) // 2
        slope = (yy - y) / (xx - x)
        fences.append([cx, round(y + (cx - x) * slope), 5 if slope > 0 else 10])

woods = Random(40)
for y in range(-5, 990, 49):
    for x in range(-50, 1350, 62):
        a, b = x + rng.randint(-19, 19), y + rng.randint(-14, 14)
        if 419 < a < 630 and b < 164:
            continue
        if b - a / 2 < -185 or b - a / 2 > (637 if a < 176 else 475):
            pine = rng.choice(["stree_pine_0", "stree_pine_1"])
            tree = woods.choice(
                [
                    pine,
                    pine,
                    "stree_broad_0",
                    "stree_broad_1",
                    "stree_old",
                    "stree_dead",
                    "stree_bush_1",
                ]
            )
            prop(tree, a, b)
            if woods.random() < 0.35:
                prop(woods.choice(["stree_sasa", "stree_bush_0"]), a + 25, b + 8)

for x, y in [
    (32, 165),
    (167, 42),
    (264, 45),
    (330, 69),
    (88, 322),
    (178, 329),
    (723, 271),
    (872, 389),
    (1138, 515),
    (1242, 593),
    (530, 551),
    (667, 621),
    (844, 679),
    (974, 762),
    (1168, 824),
]:
    if x not in (264, 872, 974):
        tents.append([x, y])
    else:
        prop("burnt_camp", x, y)
    if x not in (359, 844):
        fires.append([x - 24 + x % 46, y + 3 - x % 22])
    if x % 2 == 0:
        prop("burnt_camp", x + 43, y + 15)

for x, y in [(580, 230), (782, 352), (1050, 506), (421, 494)]:
    prop("weapon_rack", x, y)
for x, y in [(642, 444), (658, 437), (684, 449), (621, 455), (379, 196), (769, 523)]:
    prop("grain_sack", x, y)
for i in range(81):
    x = rng.randrange(1280)
    y = x // 2 + rng.randint(-95, 271)
    prop(
        rng.choice(
            [
                "broken_spear",
                "broken_spear",
                "charred_0",
                "charred_3",
                "drift_planks",
                "fallen_flag",
            ]
        ),
        x,
        y,
    )

# Wreckage in the gaps between the two retreat paths and on the camp
# approaches. Keep the left and upper gates clear for the reinforcements.
for name, x, y in [
    ("antler_barrier_v", 115, 234),
    ("drift_planks", 153, 255),
    ("burnt_camp", 69, 227),
    ("grain_cart_v", 164, 538),
    ("grain_sack", 203, 532),
    ("grain_sack", 188, 560),
    ("grain_sack", 142, 580),
    ("antler_barrier", 296, 473),
    ("antler_barrier", 348, 501),
    ("burnt_camp", 414, 540),
    ("weapon_rack", 46, 597),
    ("drift_planks", 75, 563),
    ("charred_3", 333, 285),
    ("fallen_flag", 208, 222),
    ("broken_spear", 265, 249),
    ("drift_planks", 293, 201),
    ("charred_3", 469, 403),
    ("broken_spear", 518, 421),
    ("charred_2", 753, 547),
    ("fallen_flag", 902, 586),
    ("broken_spear", 984, 619),
    ("drift_planks", 1166, 713),
    ("drift_planks", 388, 321),
    ("fallen_flag", 405, 329),
    ("antler_barrier_v", 426, 100),
    ("charred_1", 403, 116),
    ("charred_2", 560, 391),
    ("drift_planks", 693, 465),
    ("antler_barrier_v", 911, 537),
    ("charred_0", 956, 564),
    ("burnt_camp", 1042, 458),
    ("grain_cart", 1012, 733),
    ("grain_sack", 1040, 751),
    ("grain_sack", 980, 723),
    ("drift_planks", 1210, 613),
    ("charred_4", 622, 137),
]:
    prop(name, x, y)

fires += [
    (96, 249),
    (160, 537),
    (192, 521),
    (32, 601),
    (320, 489),
    (416, 537),
    (416, 89),
    (352, 281),
    (672, 473),
    (928, 537),
    (1024, 457),
    (992, 729),
    (1216, 617),
    (640, 137),
    (36, 277),
    (133, 87),
    (354, 435),
    (414, 457),
    (568, 416),
    (604, 397),
    (760, 623),
    (831, 687),
    (1074, 790),
    (1204, 816),
    (1229, 552),
    (976, 458),
    (655, 259),
    (304, 26),
]
# Battle states on the windward fence, with embers spreading into camp.
states = {tuple(round(n) for n in cell(x, y)): "F" for x, y in fires}
for lo, hi, v in [
    (14, 18, 14),
    (17, 21, 15),
    (22, 26, 13),
    (25, 29, 16),
    (30, 35, 14),
    (34, 37, 15),
    (16, 19, 19),
    (29, 32, 18),
]:
    for u in range(lo, hi):
        states[u, v] = "F"
        if u % 3:
            states.setdefault((u, v + 1), "e")
for lo, hi in [(10, 13), (21, 27), (31, 37), (40, 48)]:
    for u in range(lo, hi):
        states[u, 29 if u in (22, 23, 34, 35, 41) else 30] = "F"
        if u % 2:
            states.setdefault((u, 29), "e")
for u, v in [(21, 22), (25, 23), (28, 25), (32, 21), (38, 26), (41, 24), (36, 23)]:
    states.setdefault((u, v), "e")

for x, y in [(128, 233), (224, 537), (384, 329), (896, 521), (960, 553),
             (704, 489), (1088, 745), (416, 505), (576, 393)]:
    states.setdefault(tuple(round(n) for n in cell(x, y)), "e")

canopy = set()
# Fire fronts among the trees, with isolated pockets beyond the fence.
for x, y in [
    (641, 74), (706, 105), (743, 91), (765, 145), (825, 57),
    (855, 199), (898, 177), (951, 215), (968, 130), (999, 149),
    (1040, 278), (1087, 302), (1108, 257), (1156, 207),
    (1187, 220), (1236, 361), (1272, 316), (1195, 88),
    (39, 729), (97, 697), (157, 667), (195, 678), (226, 718),
    (252, 762), (291, 646), (354, 709), (390, 748), (458, 712),
    (487, 745), (532, 784), (611, 839), (679, 822), (91, 843),
    (822, 834), (778, 817), (311, 832),
]:
    u, v = (round(n) for n in cell(x, y))
    states[u, v] = "F"
    canopy.add((u, v))
    states.setdefault((u + 1, v), "e")

for i, troop in enumerate(layout["troops"]):
    name = f"guard#{i}"
    troop["name"] = name
    leg = troop["legs"][0]
    x, y = layout["paths"][leg["path"]][0]
    dx, dy = leg["from"]
    cast[name] = {
        "At": cell(x + dx, y + dy),
        "Sprite": "light_infantry",
        "Face": "NW" if troop["red"] else "SE",
        "Faction": "wu" if troop["red"] else "shu",
        "Hold": True,
    }

terrain = {
    "id": "S_yiling_fire",
    "name": "불타는 연영",
    "format": 2,
    "size": [48, 48],
    "origin": [-4, -4],
    "grass": battle["Grass"],
    "ground": ground,
    "height": ["0" * 104] * 104,
    "objects": objects,
}
shot = {
    "Scene": {"Map": terrain["id"], "Time": stage["Time"], "Cast": cast},
    "Pike": "pikeman",
    "Heavy": "heavy_infantry",
    "Troops": layout["troops"],
    "Paths": layout["paths"],
    "Zones": layout["zones"],
    "Walls": layout["walls"],
    "Wind": stage["WindDir"],
    "Fires": [{"U": u, "V": v, "State": state} for (u, v), state in states.items()],
    "Canopy": sorted(canopy),
    "Tents": tents,
    "Fences": fences,
}
for name, data in [("map", terrain), ("shot", shot)]:
    (OUT / f"{name}.json").write_text(
        json.dumps(data, ensure_ascii=False, indent=1 if name == "map" else None) + "\n"
    )
