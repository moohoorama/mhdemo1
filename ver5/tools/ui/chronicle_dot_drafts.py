#!/usr/bin/env python3
"""Draft pixel-art node ideas for the chronicle graph (지난 이야기), drawn on a 20×20 dot grid (×2 in game = 40 UI px)
with a 1 px dark outline and banded light from the top left, and a mock graph per idea. Drafts only: writes PNGs
into the folder given (default: the current one).

  A 옥벽   a jade bi disc with a hole: green jade (story) / red agate (battle)
  B 오수전  a round coin with a square hole: green patina (story) / red copper with a cord (battle)
  C 죽간·군기 a bamboo-slip roll tied green (story) / a red war banner on its pole (battle)
  D 등롱·전고 a green paper lantern (story) / a red war drum seen from above with its studs (battle)
"""
import math
import os
import sys

from PIL import Image, ImageDraw, ImageFont

N = 20
OUTLINE = (24, 14, 10, 255)
FONT = os.path.join(os.path.dirname(__file__), "..", "..", "assets", "fonts", "NotoSansKR.ttf")

RED = [(92, 18, 14), (150, 34, 24), (198, 60, 36), (236, 112, 70), (255, 186, 140)]
GREEN = [(16, 58, 36), (34, 98, 58), (58, 140, 82), (110, 186, 120), (190, 232, 180)]
GREY = [(30, 26, 22), (48, 42, 36), (66, 58, 50), (86, 76, 66), (110, 100, 88)]
GOLD = [(88, 58, 22), (140, 98, 40), (196, 150, 70), (232, 196, 110), (255, 236, 180)]
BAMBOO = [(84, 70, 34), (130, 112, 58), (176, 156, 88), (214, 196, 128), (244, 232, 180)]
PAPER = [(120, 40, 26), (170, 66, 40), (214, 104, 60), (240, 150, 96), (255, 210, 160)]


def canvas():
    return [[None] * N for _ in range(N)]


def shade(pal, nx, ny, nz=0.7, bias=0.0):
    """The palette band lit by a normal (nx, ny, nz), light from the top left."""
    l = (-nx * 0.55 - ny * 0.65 + nz * 0.55) + bias
    i = int(round((l + 0.35) / 1.3 * (len(pal) - 1)))
    return pal[max(0, min(len(pal) - 1, i))] + (255,)


def disc(px, pal, r=9.0, cx=9.5, cy=9.5, hole=0.0, square=0.0):
    for y in range(N):
        for x in range(N):
            dx, dy = x - cx, y - cy
            d = math.hypot(dx, dy)
            if d > r or d < hole or (square and abs(dx) < square and abs(dy) < square):
                continue
            t = d / r
            nz = math.sqrt(max(0, 1 - t * t))
            px[y][x] = shade(pal, dx / r, dy / r, nz)


def outline(px):
    out = [row[:] for row in px]
    for y in range(N):
        for x in range(N):
            if px[y][x] is None and any(0 <= x + a < N and 0 <= y + b < N and px[y + b][x + a] is not None
                                        and px[y + b][x + a] != OUTLINE for a, b in ((1, 0), (-1, 0), (0, 1), (0, -1))):
                out[y][x] = OUTLINE
    return out


def bi(pal):
    px = canvas()
    disc(px, pal, r=8.3, hole=3.2)
    for y in range(N):  # a ring of raised dots, the grain pattern on a bi
        for x in range(N):
            d = math.hypot(x - 9.5, y - 9.5)
            if px[y][x] and 5.2 < d < 6.6 and (x + y) % 3 == 0:
                px[y][x] = pal[-2] + (255,)
    return outline(px)


def coin(pal, cord=None):
    px = canvas()
    disc(px, pal, r=8.3, square=2.6)
    for y in range(N):
        for x in range(N):
            dx, dy = x - 9.5, y - 9.5
            d = math.hypot(dx, dy)
            if px[y][x] and (7.4 < d < 8.6):  # the raised rim
                px[y][x] = shade(pal, dx / 9, dy / 9, .5, .25)
            if px[y][x] and max(abs(dx), abs(dy)) < 3.6 and max(abs(dx), abs(dy)) >= 2.6:  # the square rim
                px[y][x] = shade(pal, -dx / 9, -dy / 9, .5, .2)
    px = outline(px)
    if cord:
        for y in range(15, 20):
            px[y][9] = cord[1] + (255,)
            px[y][10] = cord[3] + (255,)
    return px


def scroll(pal_slip, tie):
    px = canvas()
    for y in range(3, 17):
        for x in range(3, 17):
            col = (x - 3) % 3
            px[y][x] = pal_slip[[1, 3, 2][col]] + (255,)
            if y in (3, 16):
                px[y][x] = pal_slip[0] + (255,)
    for x in range(3, 17):
        px[9][x] = tie[2] + (255,)
        px[10][x] = tie[1] + (255,)
    px[8][14], px[11][15], px[12][16] = tie[3] + (255,), tie[2] + (255,), tie[1] + (255,)
    return outline(px)


def banner(pal):
    px = canvas()
    for y in range(1, 19):
        px[y][4] = GOLD[1 if y > 2 else 3] + (255,)
        px[y][5] = GOLD[3 if y > 2 else 4] + (255,)
    for y in range(3, 14):
        w = 11 - abs(y - 8) // 2
        for x in range(6, 6 + w):
            wave = int(math.sin((x - 6) * .7 + y * .2) * 1.2)
            px[y][x] = pal[max(0, min(4, 2 + wave - (1 if y > 10 else 0)))] + (255,)
    for x in range(6, 16, 2):  # the fringe
        px[14][x] = GOLD[3] + (255,)
    return outline(px)


def lantern(pal):
    px = canvas()
    for y in range(4, 17):
        t = (y - 10.5) / 6.5
        half = 7.2 * math.sqrt(max(0, 1 - t * t))
        for x in range(N):
            dx = x - 9.5
            if abs(dx) <= half:
                band = 1 if x % 4 == 1 else 0  # the ribs
                c = shade(pal, dx / 8, t, .7, .15)
                px[y][x] = (pal[1] + (255,)) if band and abs(dx) < half - .5 else c
    for x in range(7, 13):
        px[3][x] = px[17][x] = GOLD[2] + (255,)
    px[2][9] = px[2][10] = px[18][9] = px[18][10] = GOLD[1] + (255,)
    return outline(px)


def drum(pal):
    px = canvas()
    disc(px, GOLD, r=9.2)
    disc(px, pal, r=7.0)
    for k in range(12):  # the studs round the head
        a = k / 12 * 2 * math.pi
        x, y = int(round(9.5 + 8.1 * math.cos(a))), int(round(9.5 + 8.1 * math.sin(a)))
        px[y][x] = GOLD[4] + (255,)
    for y in range(N):  # the painted swirl in the middle
        for x in range(N):
            d = math.hypot(x - 9.5, y - 9.5)
            if 2.2 < d < 3.4:
                px[y][x] = GOLD[3] + (255,)
    return outline(px)


IDEAS = {
    "A": ("옥벽", lambda: bi(GREEN), lambda: bi(RED), lambda: bi(GREY)),
    "B": ("오수전", lambda: coin(GREEN), lambda: coin(RED, RED), lambda: coin(GREY)),
    "C": ("죽간·군기", lambda: scroll(BAMBOO, GREEN), lambda: banner(RED), lambda: scroll(GREY, GREY)),
    "D": ("등롱·전고", lambda: lantern(GREEN), lambda: drum(RED), lambda: lantern(GREY)),
}


def to_img(px, k):
    im = Image.new("RGBA", (N, N), (0, 0, 0, 0))
    for y in range(N):
        for x in range(N):
            if px[y][x]:
                im.putpixel((x, y), px[y][x])
    return im.resize((N * k, N * k), Image.NEAREST)


def glow(k):
    """A stepped halo: rings a dot wide with falling alpha, so the light keeps the dots' grid."""
    size = 36
    im = Image.new("RGBA", (size, size), (0, 0, 0, 0))
    for y in range(size):
        for x in range(size):
            d = math.hypot(x - 17.5, y - 17.5)
            a = max(0, 1 - max(0, d - 8) / 9.5)
            a = round(a * 4) / 4
            if a > 0:
                im.putpixel((x, y), (255, 210, 110, int(170 * a)))
    return im.resize((size * k, size * k), Image.NEAREST)


def rope(draw, a, b, k, lit):
    """The joining line as a twisted cord, dots two tones along it."""
    (ax, ay), (bx, by) = a, b
    steps = int(max(abs(bx - ax), abs(by - ay)) / k)
    c1, c2 = ((196, 150, 70), (120, 82, 34)) if lit else ((86, 76, 66), (52, 46, 40))
    for i in range(steps + 1):
        x = ax + (bx - ax) * i / max(1, steps)
        y = ay + (by - ay) * i / max(1, steps)
        x, y = int(x // k * k), int(y // k * k)
        for j in (-1, 0, 1):
            c = c1 if (i + j) % 3 else c2
            ox, oy = (j * k, 0) if abs(by - ay) >= abs(bx - ax) else (0, j * k)
            draw.rectangle([x + ox, y + oy, x + ox + k - 1, y + oy + k - 1], fill=c)


def mock(idea, k=4):
    """A piece of the graph drawn with the idea's dots at k screen px per dot (2 per UI px)."""
    name, story, battle, empty = IDEAS[idea]
    W, H = 150 * k // 2, 330 * k // 2
    im = Image.new("RGBA", (W, H), (26, 17, 13, 255))
    d = ImageDraw.Draw(im)
    f = ImageFont.truetype(FONT, 7 * k // 2 + 1)
    mid = W // 2
    s = N * k
    pts = {"s1": (mid, 28 * k), "b1": (mid, 70 * k), "l": (mid - 26 * k, 128 * k), "r": (mid + 26 * k, 128 * k),
           "l2": (mid - 26 * k, 170 * k), "r2": (mid + 26 * k, 170 * k)}
    split = (mid, 92 * k)
    rope(d, pts["s1"], pts["b1"], k, True)
    rope(d, pts["b1"], split, k, True)
    rope(d, split, (pts["l"][0], 104 * k), k, True)
    rope(d, (pts["l"][0], 104 * k), pts["l2"], k, True)
    rope(d, split, (pts["r"][0], 104 * k), k, False)
    rope(d, (pts["r"][0], 104 * k), pts["r2"], k, False)
    g = glow(k)
    im.alpha_composite(g, (pts["b1"][0] - g.width // 2, pts["b1"][1] - g.height // 2))
    for key, art, title in (("s1", story, "도원결의"), ("b1", battle, "탁군 전투"), ("l", story, "상산 조자룡"),
                            ("l2", battle, "계교 전투"), ("r", empty, "상산 조자룡"), ("r2", empty, "계교 전투")):
        x, y = pts[key]
        im.alpha_composite(to_img(art(), k), (x - s // 2, y - s // 2))
        tw = d.textlength(title, font=f)
        d.rectangle([x - tw / 2 - 3, y + s // 2 + 2, x + tw / 2 + 3, y + s // 2 + 2 + f.size + 4], fill=(26, 17, 13))
        d.text((x - tw / 2, y + s // 2 + 3), title, font=f,
               fill=(226, 182, 93) if key == "b1" else ((236, 228, 206) if key in ("s1", "l", "l2") else (150, 140, 120)))
    for x, t, lit in ((pts["l"][0], "일기토", True), (pts["r"][0], "안량 퇴각", False)):
        tw = d.textlength(t, font=f)
        d.rectangle([x - tw / 2 - 3, 106 * k, x + tw / 2 + 3, 106 * k + f.size + 4], fill=(30, 20, 15), outline=(132, 104, 52))
        d.text((x - tw / 2, 106 * k + 1), t, font=f, fill=(226, 182, 93) if lit else (150, 140, 120))
    return im


def main():
    out = sys.argv[1] if len(sys.argv) > 1 else "."
    os.makedirs(out, exist_ok=True)
    for idea, (name, story, battle, empty) in IDEAS.items():
        mock(idea).save(os.path.join(out, f"mock_{idea}.png"))
        sheet = Image.new("RGBA", (3 * N * 8 + 40, N * 8 + 20), (26, 17, 13, 255))
        for i, f in enumerate((story, battle, empty)):
            sheet.alpha_composite(to_img(f(), 8), (10 + i * (N * 8 + 10), 10))
        sheet.save(os.path.join(out, f"dots_{idea}.png"))


if __name__ == "__main__":
    main()
