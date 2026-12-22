"""Soft UI layers the builder draws by code (straight alpha), one function per layer name."""
from pathlib import Path

from PIL import Image


def window_glow(i, n, w, h):
    """The window's top-lit wash: eight bands fading downward (the game stretches it over the
    upper half of the window's body)."""
    im = Image.new("RGBA", (w, h))
    for y in range(h):
        for x in range(w):
            im.putpixel((x, y), (255, 210, 160, round(14 - y * 1.7)))
    return im


def scroll_curl(i, n, w, h):
    """The paper darkening as it curls toward the left roller, one column per art pixel (the game
    mirrors it for the right)."""
    im = Image.new("RGBA", (w, h))
    for y in range(h):
        for x in range(w):
            im.putpixel((x, y), (110, 80, 35, round(255 * (.28 - x * .045))))
    return im


def select_rim(i, n, w, h):
    """The breathing rim of a selection or a guide, white for the game to tint: a faint halo, a 2 px line and a
    glow fading inward over 12 px, round at the corners. The game slices it 9 ways (corners 16 UI px) and draws it
    3 px outside what it marks, so the line sits just outside and the glow falls inside."""
    import math
    im = Image.new("RGBA", (w, h))
    rad = 4.0
    for y in range(h):
        for x in range(w):
            px, py = x + .5, y + .5
            qx = max(rad - px, px - (w - rad), 0)
            qy = max(rad - py, py - (h - rad), 0)
            if qx or qy:
                d = rad - math.hypot(qx, qy)
            else:
                d = min(px, py, w - px, h - py)
            if d < 0:
                a = 0
            elif d < 1:
                a = 70
            elif d < 3:
                a = 255
            elif d < 15:
                a = round(150 * (1 - (d - 3) / 12) ** 1.6)
            else:
                a = 0
            im.putpixel((x, y), (255, 255, 255, a))
    return im


def pair_hook(i: int, n: int, w: int, h: int) -> Image.Image:
    """Deputy row connectors for the 48 and 56 pixel layouts."""
    with Image.open(Path(__file__).parent / "sources" / f"pair_hook_{i}.png") as frame:
        return frame.convert("RGBA")
