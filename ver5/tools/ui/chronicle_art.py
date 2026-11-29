#!/usr/bin/env python3
"""Draws the dot pictures of the chronicle graph (지난 이야기) into assets/graphics/ui/chronicle/, one px per dot
(the game draws a dot 2 UI px across, nearest):

  node_story.png  a reached chapter start: a 오수전 coin green with patina          (20×20)
  node.png        a reached battle: the coin in red copper                         (20×20)
  node_empty.png  a point not reached yet: the coin in grey iron                   (20×20)
  glow.png        the stepped light behind the chosen coin, its rings a dot wide   (36×36)
  rope.png        the cord's colours, 5×3: column 0 the light edge (left and top), 1–3 the twisted cord (rows are
  rope_dim.png    the twist's steps), 4 the dark edge (right and bottom); _dim where no point on it was reached

The cord is laid by the game along the graph's lines (chronicleRope in internal/gui/chronicle.go). The coins are drawn
with banded light from the top left and a 1 px dark outline; their square hole is left open so the cord shows through.
"""
import math
import os

from PIL import Image

OUT = os.path.join(os.path.dirname(__file__), "..", "..", "assets", "graphics", "ui", "chronicle")
N = 20
OUTLINE = (24, 14, 10, 255)

RED = [(92, 18, 14), (150, 34, 24), (198, 60, 36), (236, 112, 70), (255, 186, 140)]
GREEN = [(16, 58, 36), (34, 98, 58), (58, 140, 82), (110, 186, 120), (190, 232, 180)]
GREY = [(30, 26, 22), (48, 42, 36), (66, 58, 50), (86, 76, 66), (110, 100, 88)]


def shade(pal, nx, ny, nz=0.7, bias=0.0):
    """The palette band lit by a normal (nx, ny, nz), light from the top left."""
    l = (-nx * 0.55 - ny * 0.65 + nz * 0.55) + bias
    i = int(round((l + 0.35) / 1.3 * (len(pal) - 1)))
    return pal[max(0, min(len(pal) - 1, i))] + (255,)


def coin(pal):
    px = [[None] * N for _ in range(N)]
    r, c = 8.3, 9.5
    for y in range(N):
        for x in range(N):
            dx, dy = x - c, y - c
            d = math.hypot(dx, dy)
            sq = max(abs(dx), abs(dy))
            if d > r or sq < 2.6:
                continue
            px[y][x] = shade(pal, dx / r, dy / r, math.sqrt(max(0, 1 - (d / r) ** 2)))
            if d > 7.1:  # the raised rim
                px[y][x] = shade(pal, dx / 9, dy / 9, .5, .25)
            if sq < 3.6:  # the raised square round the hole
                px[y][x] = shade(pal, -dx / 9, -dy / 9, .5, .2)
    out = [row[:] for row in px]
    for y in range(N):
        for x in range(N):
            if px[y][x] is None and any(0 <= x + a < N and 0 <= y + b < N and px[y + b][x + a] is not None
                                        for a, b in ((1, 0), (-1, 0), (0, 1), (0, -1))):
                out[y][x] = OUTLINE
    im = Image.new("RGBA", (N, N), (0, 0, 0, 0))
    for y in range(N):
        for x in range(N):
            if out[y][x]:
                im.putpixel((x, y), out[y][x])
    return im


def glow():
    size = 36
    im = Image.new("RGBA", (size, size), (0, 0, 0, 0))
    for y in range(size):
        for x in range(size):
            d = math.hypot(x - 17.5, y - 17.5)
            a = round(max(0, 1 - max(0, d - 8) / 9.5) * 4) / 4
            if a > 0:
                im.putpixel((x, y), (255, 210, 110, int(170 * a)))
    return im


def rope(lit):
    light, c1, c2, dark = ((246, 214, 150), (204, 158, 76), (128, 86, 36), (52, 30, 12)) if lit else \
        ((120, 110, 96), (88, 78, 66), (56, 50, 42), (22, 18, 14))
    im = Image.new("RGBA", (5, 3))
    for y in range(3):
        im.putpixel((0, y), light + (255,))
        im.putpixel((4, y), dark + (255,))
        for x in range(1, 4):  # a twist: the dark strand steps one dot each row
            im.putpixel((x, y), (c2 if (x - 1 + y) % 3 == 2 else c1) + (255,))
    return im


def main():
    os.makedirs(OUT, exist_ok=True)
    coin(GREEN).save(os.path.join(OUT, "node_story.png"))
    coin(RED).save(os.path.join(OUT, "node.png"))
    coin(GREY).save(os.path.join(OUT, "node_empty.png"))
    glow().save(os.path.join(OUT, "glow.png"))
    rope(True).save(os.path.join(OUT, "rope.png"))
    rope(False).save(os.path.join(OUT, "rope_dim.png"))


if __name__ == "__main__":
    main()
