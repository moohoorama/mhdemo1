"""Build the Jiameng night duel scene. Run from ver5 with Python 3."""

import json
from pathlib import Path
from random import Random

OUT = Path(__file__).resolve().parents[2] / "assets/graphics/title/jiameng"
OUT.mkdir(exist_ok=True)
rng = Random(33)
cast = {}
objects = []
flags = []
torches = []


def cell(x: int, y: int) -> tuple[float, float]:
    a, b = (x - 640) / 64, (y - 425) / 32
    return 24 + b + a, 24 + b - a


def prop(name: str, x: int, y: int) -> None:
    u, v = cell(x, y)
    a, b = round(2 * u + 0.5), round(2 * v + 0.5)
    objects.append([name, a, b, x - 640 - 16 * (a - b), y - 425 - 8 * (a + b - 97)])


def soldier(key: str, sprite: str, x: int, y: int, ally: bool) -> None:
    cast[key] = {
        "At": cell(x, y),
        "Faction": "shu" if ally else "wei",
        "Sprite": sprite,
        "Face": "NE" if ally else "SW",
        "Hold": True,
    }


for j in range(12):
    for i in range(-17, 17):
        x = 664 + 36 * i + 26 * j + rng.randint(-2, 2)
        y = 360 + 18 * i - 13 * j + rng.randint(-2, 2)
        if x > 1010 or y < 125:
            continue
        kind = "heavy_cavalry" if j % 3 == 0 else "cavalry"
        soldier(f"rider#{len(cast)}", kind, x, y, False)
        if i % 4 == 1 and j % 3 == 1:
            flags.append([x + 12, y, 0])

for j in range(3):
    for i in range(-9, 19):
        x = 400 + 24 * i - 17 * j + rng.randint(-2, 2)
        y = 494 + 12 * i + 9 * j + rng.randint(-2, 2)
        if x < 215 or y > 716 or (x < 385 and j > 0):
            continue
        if x < 385:
            y -= 32
        soldier(f"guard#{len(cast)}", "heavy_infantry", x, y, True)
        if i % 5 == 3 and j == 1:
            flags.append([x - 8, y, 1])

# A second line on both flanks closes the open ends of the torch lane.
for side in (-1, 1):
    for rank in range(5):
        for i in range(4):
            along = side * i
            offset = side * (214 + rank * 24)
            x = 532 + offset + 26 * along
            y = 434 + offset // 2 - 13 * along
            key = f"wing#{len(cast)}"
            soldier(key, "heavy_infantry", x, y, side < 0)
            cast[key]["Face"] = "SE" if side < 0 else "NW"

for i in range(-6, 7):
    for x, y in [(669 + i * 74, 402 + i * 37), (469 + i * 74, 502 + i * 37)]:
        if 230 < x < 900 and 218 < y < 675:
            torches.append([x, y - 32 if x < 385 and y > 380 else y])
for side in (-1, 1):
    for i in (-1, 1):
        torches.append([532 + side * 146 + i * 34, 434 + side * 73 - i * 17])

# Eight half-cells of rampart with a 120 px lift.
prop("baimen_tower", 313, 700)
for x in range(440, 780, 25):
    soldier(f"rampart#{x}", "heavy_infantry", x, 532 + x // 2, True)
for x in (188, 442, 574):
    prop("brazier", x, 566 + x // 2)
for x, y in [(852, 604), (728, 625)]:
    prop("rock_pile_0", x, y)
    prop("stree_bush_0", x - 25, y + 4)

riders = ["zhangfei", "machao"]
soldier(riders[0], riders[0], 514, 443, True)
soldier(riders[1], riders[1], 552, 423, False)
road = "".join("d" if 12 < u < 80 else "." for u in range(-4, 100))
rampart = range(72, 80)
ground = ["Q" * 104 if v in rampart else road for v in range(-4, 100)]
terrain = {
    "id": "S_jiameng_night", "name": "가맹관 북문", "format": 2,
    "size": [48, 48], "origin": [-4, -4],
    "grass": {"hue": -18, "sat": 0.4, "val": 0.62},
    "ground": ground, "height": [("3" if v in rampart else "0") * 104 for v in range(-4, 100)], "objects": objects,
}
shot = {
    "Scene": {"Map": terrain["id"], "Time": "night", "Cast": cast},
    "Duel": "b33r-zhangfei-machao", "Riders": riders, "Torches": torches, "Flags": flags,
}
for name, data in [("map", terrain), ("shot", shot)]:
    (OUT / f"{name}.json").write_text(json.dumps(data, ensure_ascii=False, indent=1) + "\n")
