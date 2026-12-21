"""uv run --with pillow python tools/title_reel/guandu.py"""

import json
import math
from pathlib import Path
from random import Random
from shutil import copyfile

from PIL import Image, ImageDraw

ROOT = Path(__file__).resolve().parents[2]
OUT = ROOT / "assets/graphics/title/guandu"
SOURCE = ROOT.parent / "tools/spritetool/assets/guandu"
rng = Random(200)
objects = []
cast = {}


def save(im, name):
    x, y, right, bottom = im.getbbox()
    assert x and y and right < im.width and bottom < im.height
    im.save(SOURCE / name)
    copyfile(SOURCE / name, OUT / name)


def earthwork():
    im = Image.new("RGBA", (128, 76))
    d = ImageDraw.Draw(im)
    d.polygon(
        [
            (2, 55),
            (35, 14),
            (94, 14),
            (125, 55),
            (107, 65),
            (72, 73),
            (40, 69),
            (12, 61),
        ],
        "#684331",
        "#382630",
    )
    for x in range(4, 124):
        t = (x - 64) / 60
        bottom = 71 - int(abs(t) ** 1.45 * 16) + rng.randrange(-1, 2)
        top = 18 + int(max(0, abs(t) - 0.46) * 69)
        c = ["#ac7045", "#955637", "#714333", "#513235"][min(3, int((t + 1) * 2))]
        d.line((x, top, x, bottom), c)
        for y in range(top, bottom):
            if rng.random() < 0.09:
                d.line(
                    (x, y, x + rng.randrange(3), y),
                    rng.choice(["#563834", "#855038", "#bd8354"]),
                )
    for i in range(18):
        x, y = 48 - i, 28 + 2 * i
        d.line((x, y, x + 10, y + 3), "#4e3230", 2)
        d.line((x, y - 1, x + 10, y + 2), "#dea366")
    d.polygon([(31, 17), (62, 3), (97, 17), (66, 32)], "#c18b5b", "#754837")
    for _ in range(70):
        d.point((rng.randrange(46, 84), rng.randrange(12, 24)), "#916044")
    save(im, "earth.png")


def tower():
    im = Image.new("RGBA", (54, 70))
    d = ImageDraw.Draw(im)

    def beam(x, y, u, v):
        d.line((x, y, u, v), "#251923", 4)
        d.line((x, y, u, v), "#864d2e", 2)
        d.line((x, y - 1, u, v - 1), "#c0834b")

    for x in (7, 47):
        beam(x, 16, 27, 65)
        beam(27, 26, x, 55)
        beam(x, 11, x, 56)
        beam(x, 37, 27, 47)
    beam(27, 23, 27, 66)
    d.polygon([(2, 15), (27, 3), (51, 15), (27, 27)], "#be8349", "#301f20")
    for x in (4, 50):
        for y in (11, 15, 19):
            beam(x, y, 27, y + 12)
        for i in range(0, 24, 8):
            a = x + (i if x == 4 else -i)
            beam(a, 9 + i // 2, a, 20 + i // 2)
    save(im, "tower.png")


def cell(x, y):
    return (24 + (y - 425) / 32 + (x - 640) / 64, 24 + (y - 425) / 32 - (x - 640) / 64)


def prop(name, x, y):
    u, v = cell(x, y)
    a, b = round(2 * u + 0.5), round(2 * v + 0.5)
    objects.append([name, a, b, x - 640 - 16 * (a - b), y - 425 - 8 * (a + b - 97)])


occupied = []


def soldier(x, y, faction="yuan", sprite="heavy_infantry", group="guard"):
    occupied.append((x, y))
    cast[f"{group}#{len(cast)}"] = {
        "At": cell(x, y),
        "Faction": faction,
        "Sprite": sprite,
        "Face": "SW" if faction == "yuan" else "NE",
        "Hold": True,
    }


def fortifications():
    im = Image.new("RGBA", (36, 64))
    d = ImageDraw.Draw(im)
    for i in range(4):
        x, y = 2 + 8 * i, 45 + 4 * i
        top = y - 37 - [2, 0, 3, 1][i]
        d.polygon(
            [(x, y), (x, top + 6), (x + 3, top), (x + 7, top + 7), (x + 7, y + 3)],
            "#623721",
            "#261a1c",
        )
        d.line((x + 2, top + 5, x + 2, y - 1), "#b47340", 2)
        d.line((x + 5, top + 9, x + 5, y - 6), "#442827")
        d.line((x + 2, top + 4, x + 3, top + 2), "#eec47e", 2)
    for y in (19, 38):
        d.line((2, y, 33, y + 16), "#2d2021", 5)
        d.line((2, y - 1, 33, y + 15), "#9b6036", 2)
    save(im, "stakes.png")
    for j in range(4):
        im = Image.new("RGBA", (66, 64))
        d = ImageDraw.Draw(im)
        d.line((59, 4, 59, 62), "#4d2f1e", 3)
        d.line((58, 4, 58, 61), "#d09850")
        d.polygon([(56, 8), (59, 1), (62, 8)], "#e7bd6d")
        for i in range(56):
            x = 58 - i
            z = math.sin(i / 10 + j * math.pi / 2)
            y = 9 + int(i * (0.23 + 0.09 * z))
            h = 21 - max(0, i - 31) // 2
            d.line((x, y, x, y + h), "#b93725" if z > 0 else "#892a23")
            d.point((x, y), "#eb9754")
            d.point((x, y + h), "#46202c")
            if abs(i - 13) < 7:
                w = 7 - abs(i - 13)
                d.line((x, y + 10 - w, x, y + 10 + w), "#efbb6b")
        save(im, f"flag{j}.png")


fortifications()
earthwork()
tower()
ground = []
for v in range(-4, 100):
    row = ""
    for u in range(-4, 100):
        delta = v - 54 - round(1.3 * math.sin(u * 0.29) + 0.7 * math.cos(u * 0.5))
        row += "~" if -3 <= delta <= 3 else "d" if v >= 61 else "."
    ground.append(row)
for x in range(8, 1030, 32):
    soldier(x, 375 + x // 2, "wei")
tents = [(14, 625), (185, 681), (399, 810), (108, 845), (211, 880)]
for x, y in [(72, 133), (143, 150), (455, 287), (750, 365), (1200, 540)]:
    for j in range(3):
        prop("stree_broad_0", x + j * 33 - 30, y + rng.randrange(-14, 12))
reeds = []
for u in range(6, 94):
    bank = 54 + round(1.3 * math.sin(u * 0.29) + 0.7 * math.cos(u * 0.5))
    if u % 3:
        reeds.append([u, bank - 4])
for x, y, n in [
    (10, 42, 6),
    (172, 85, 4),
    (393, 96, 5),
    (671, 110, 6),
    (836, 143, 5),
    (1020, 293, 7),
    (1141, 370, 5),
]:
    for i in range(n):
        for j in range(3):
            soldier(x + 23 * (i + j), y + 11 * (i - j))
    prop("banner", x + 50, y - 24)
hills = [(340, 163), (608, 201), (921, 313)]
for x, y in hills:
    for i in [-94, -72, -50, -28, 25, 47, 69, 91]:
        soldier(x + i, y + 120 - abs(i) // 5)
guns = [
    (101, 539, 413, 0),
    (305, 637, 0, 1),
    (507, 748, 209, 2),
    (81, 709, 63, 0),
    (274, 803, 668, 1),
    (680, 824, 450, 2),
]
for x, y, _, _ in guns:
    for dx, dy in [(-35, -12), (39, -16), (50, 6), (-31, 33), (0, 41), (31, 43)]:
        soldier(
            x + dx, y + dy, "wei", "light_infantry" if dy < 10 else "heavy_infantry"
        )
    prop("rock_pile_0", x - 62, y + 3)

# Columns advance SW. Leave lanes between the mounted and foot formations.
for sprite, x, y, width, depth, step in [
    ("archer", 77, 10, 5, 3, 22),
    ("heavy_infantry", 262, 30, 4, 3, 24),
    ("archer", 443, 47, 6, 4, 22),
    ("cavalry", 598, 33, 4, 3, 36),
    ("archer", 780, 42, 7, 3, 22),
    ("heavy_cavalry", 981, 148, 8, 4, 38),
    ("archer", 1050, 247, 9, 2, 22),
    ("light_infantry", 1198, 301, 5, 2, 22),
    ("heavy_infantry", 877, 26, 8, 3, 22),
    ("cavalry", 1018, 22, 8, 4, 36),
    ("archer", 1185, 14, 5, 3, 22),
]:
    for i in range(width):
        for j in range(depth):
            px = x + step * (i + j)
            py = y + step * (i - j) // 2
            # Keep a clear gap where adjacent formations meet.
            if (
                px < 1296
                and py >= 4
                and all(abs(px - a) >= 19 or abs(py - b) >= 16 for a, b in occupied)
            ):
                soldier(px, py, sprite=sprite, group="reserve")

terrain = {
    "id": "S_guandu_night",
    "name": "관도의 밤",
    "format": 2,
    "size": [48, 48],
    "origin": [-4, -4],
    "grass": {"hue": -18, "sat": 0.45, "val": 0.78},
    "ground": ground,
    "height": ["0" * 104] * 104,
    "objects": objects,
}
shot = {
    "Engine": {"Sprite": "catapult", "Faction": "wei"},
    "Bowman": {"Sprite": "archer", "Faction": "yuan"},
    "Scene": {"Map": terrain["id"], "Time": "night", "Cast": cast},
    "Hills": hills,
    "Guns": guns,
    "Tents": tents,
    "Reeds": reeds,
    "Standards": [
        (189, 49),
        (504, 61),
        (721, 66),
        (956, 82),
        (1095, 185),
        (1228, 107),
        (1246, 281),
    ],
}
for name, data in [("map", terrain), ("shot", shot)]:
    (OUT / f"{name}.json").write_text(
        json.dumps(data, ensure_ascii=False, indent=1) + "\n"
    )
