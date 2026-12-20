# /// script
# dependencies = ["pillow", "pyyaml"]
# ///
import math
import json
import random
from pathlib import Path

import yaml
from PIL import Image, ImageDraw

import struct
import zlib

game = Path(__file__).resolve().parents[2]
gfx = game / "assets/graphics"
extra = json.loads((gfx / "index.json").read_text())["extra"]
atlas = Image.open(gfx / extra["image"]).convert("RGBA")
doc = yaml.load(
    (game / "tools/doteditor/units/lubu_foot_halberd.yaml").read_bytes(),
    Loader=yaml.CSafeLoader,
)
palette = [bytes.fromhex(c[1:]) for c in doc["palette"]]


def prop(name, x, y, sink=None):
    meta = extra["sprites"][name]
    a, b, w, h = meta["rect"]
    u, v = meta["pivot"]
    if sink is not None:
        h = v - sink
    tile = atlas.crop((a, b, a + w, b + h))
    im.paste(tile, (x - u, y - v), tile)


def veil(color, alpha):
    im.paste(color, (0, 0, w, h), Image.new("L", im.size, alpha))


def wall(y0, height, step):
    for x in range(-step, w, step):
        y = y0 + x // 2
        a = step // 2
        z = height if x // step % 2 else height // 2
        d.polygon(
            [(x, y), (x + step, y + a), (x + step, y + a - z), (x, y - z)], "#303c4c"
        )
        d.polygon(
            [
                (x, y - z),
                (x + step, y + a - z),
                (x + step + 6, y + a - z - 3),
                (x + 6, y - z - 3),
            ],
            "#97abba",
        )
        d.polygon([(x, y), (x + 6, y - 3), (x + 6, y - 3 - z), (x, y - z)], "#566b7b")


def render(n, w, h, x, y, depth, back, facing):
    rng = random.Random(16 + n)
    r = rng.randrange
    base = y - x // 2 - depth
    for j in range(h):
        d.line((0, j, w, j), (150 - j * 60 // h, 179 - j * 65 // h, 189 - j * 62 // h))
    for _ in range(w * 2):
        i, j = r(w), r(h)
        d.line((i, j, i + r(2, 25), j), (225, 245, 250, r(20, 110)))
        if r(6) == 0:
            d.ellipse((i - 5, j - 1, i + 5, j + 1), outline=(225, 245, 250, 100))
    flood = json.loads((gfx / "scene.json").read_text())["flood"]
    veil(flood["color"], 135)
    for name, a, b in [
        ("house_tile", 209, 23),
        ("house_tile_x", 383, 25),
        ("house_thatch", 472, 49),
        ("house_tile", 284, 52),
        ("stree_willow", 538, 89),
        ("market_stall_cloth", 346, 94),
        ("market_stall", 409, 125),
        ("stree_willow", 471, 157),
        ("market_stall_jar", 542, 202),
        ("grain_cart", 394, 173),
    ]:
        d.ellipse((a - 22, b - 3, a + 22, b + 3), outline=(220, 220, 204, 135))
        prop(name, a, b + flood["sink"][name], flood["sink"][name])
        for k in range(5):
            i = a + r(-23, 12)
            j = b + r(1, 9)
            d.line((i, j, i + r(5, 15), j), (230, 240, 233, 95))
    veil("#91a9b3", 65)
    mist = Image.new("L", im.size)
    pixels = mist.load()
    for i in range(w):
        bank = base + i / 2 - 33 + 6 * math.sin(i / 26)
        for j in range(max(0, int(bank + 40))):
            drift = j + 4 * math.sin(i / 31) + 2 * math.cos(i / 13)
            near = math.exp(-(((j - bank) / 31) ** 2))
            wisps = (1 + math.cos(drift / 4 + math.cos(i / 40))) / 2
            pixels[i, j] = int(16 + 24 * wisps + near * (85 + 46 * wisps))
    im.paste("#d2e4e5", (0, 0, w, h), mist)
    wall(base, 20, 14)
    for i in range(-12, 24):
        for j in range(back):
            prop("floor_rampart", i * 32 - j * 32, base + i * 16 + j * 16 + 16)
    edge = base + back * 32
    d.polygon([(0, edge), (w, edge + w // 2), (w, h), (0, h)], "#283141")
    for j in range(0, h, 6):
        d.line((0, edge + j, w, edge + j + w // 2), "#374254")
        for i in range(j % 12 * 2, w, 24):
            d.line((i, edge + j + i // 2, i, edge + j + i // 2 + 5), "#3b4655")
    veil("#264760", 95)
    for _ in range(w):
        a, b = r(w), r(h)
        if base < b - a // 2 < edge:
            d.line((a, b, a + r(2, 12), b), (200, 229, 244, r(10, 60)))
    tx = x - 155
    ty = base + tx // 2 + 69
    d.ellipse((tx - 105, ty - 35, tx + 90, ty + 43), fill=(8, 17, 32, 110))
    prop("baimen_tower", tx, ty)
    veil("#203c56", 65)
    wall(edge, 10, 16)
    prop("brazier", 81, 212)
    d.ellipse((x - 14, y - 4, x + 13, y + 4), (8, 12, 25, 135))
    frame = next(
        f
        for f in doc["frames"]
        if f["direction"] == facing and f["animation"] == "idle"
    )
    actor = Image.frombytes(
        "RGBA",
        tuple(doc["unit"]["cell"]),
        b"".join(palette[p] for row in frame["pixels"] for p in row),
    )
    mounted = Image.open(game / "internal/sprite/testdata/units/lubu.png").convert(
        "RGBA"
    )
    blade = mounted.crop((51, 2, 63, 10))
    # Remove the old blade behind the plumes, restoring their black contour.
    for row, end in enumerate(
        [34, 34, 34, 34, 34, 38, 39, 40, 41, 42, 43, 43, 43, 43, 42]
    ):
        actor.paste((0, 0, 0, 0), (end + 1, row, 52, row + 1))
        if 6 <= row <= 12:
            actor.putpixel((end, row), (0, 0, 0, 255))
    pose = Image.new("RGBA", (80, 72))
    pose.paste(actor, (0, 16))
    pen = ImageDraw.Draw(pose)
    pen.line((49, 30, 49, 55), "black", 3)
    pen.line((49, 31, 49, 54), "#663820")
    for j in range(10, 16):
        for i in range(56, 59):
            pose.putpixel((i - 8, j + 19), mounted.getpixel((i, j)))
    for i in (46, 47, 51):
        pose.putpixel((i, 29), (0, 0, 0, 255))
    pose.paste(blade, (43, 21), blade)
    assert all(
        not blade.getpixel((u, v))[3]
        or pose.getpixel((43 + u, 21 + v)) == blade.getpixel((u, v))
        for u in range(12)
        for v in range(8)
    )
    pose.paste(actor.crop((46, 27, 51, 31)), (46, 43), actor.crop((46, 27, 51, 31)))
    return pose


def frame(t):
    canvas = im.copy()
    pen = ImageDraw.Draw(canvas, "RGBA")
    rng = random.Random(1621)
    for i in range(6):
        a = 117 + i * 18
        b = 144 - i * 9
        drop = (t + i * 5) % 9
        pen.line((a, b, a - 1, b + 6), (202, 230, 247, 110))
        pen.line(
            (a - drop // 3, b + 7 + drop * 2, a - drop // 3, b + 10 + drop * 2),
            (202, 230, 247, 165),
        )
    for _ in range(50):
        a = rng.randrange(170, 505)
        b = rng.randrange(28, a // 2 + 12)
        radius = (rng.randrange(12) + t) % 12
        pen.ellipse(
            (a - radius, b - radius // 3, a + radius, b + radius // 3),
            outline=(216, 232, 244, 110 - 9 * radius),
        )
    actor = pose.copy()
    if t % 18 in (2, 3, 4, 5, 11, 12):
        tips = actor.crop((33, 21, 40, 24))
        actor.paste((0, 0, 0, 0), (33, 21, 40, 24))
        actor.paste(tips, (32, 21))
    canvas.paste(actor, (208, 129), actor)
    for _ in range(1050):
        a, b = rng.randrange(450), rng.randrange(300)
        length = rng.randrange(3, 14)
        age = (t + rng.randrange(18)) % 18
        a = 55 + (a - 5 * age) % 450
        b = 27 + (b + 17 * age) % 300
        alpha = rng.randrange(24, 105) * min(3, age, 18 - age) // 3
        pen.line((a, b, a - length // 3, b + length), (207, 234, 255, alpha))
    for j in range(w // 2, w):
        pen.line((j, 0, j, h), (8, 16, 31, int(128 * (j * 2 / w - 1) ** 1.5)))
    return canvas.crop((55, 27, 505, 327)).resize((816, 544), Image.Resampling.NEAREST)


def bake():
    tiles = {}
    indices = bytearray()
    for t in range(36):
        view = frame(t)
        for y in range(0, 544, 16):
            for x in range(0, 816, 16):
                key = view.crop((x, y, x + 16, y + 16)).tobytes()
                indices.extend(struct.pack("<H", tiles.setdefault(key, len(tiles))))
    assert frame(36).tobytes() == frame(0).tobytes()
    sheet = Image.new("RGB", (4096, 16 * ((len(tiles) + 255) // 256)))
    for data, i in tiles.items():
        sheet.paste(
            Image.frombytes("RGB", (16, 16), data), (16 * (i % 256), 16 * (i // 256))
        )
    sheet.save(gfx / "effects/baimen.png")
    (gfx / "effects/baimen.idx").write_bytes(zlib.compress(indices, 9))
    print(len(tiles), sheet.size)


w, h = 576, 384
im = Image.new("RGB", (w, h))
d = ImageDraw.Draw(im, "RGBA")
pose = render(1, w, h, 248, 185, 22, 5, "NE")
if __name__ == "__main__":
    bake()
