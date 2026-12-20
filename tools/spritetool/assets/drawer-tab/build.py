#!/usr/bin/env python3
"""Generate crisp, clean 1:1 native pixel-art pieces for the C-style sortie drawer rail & bookmark ear.

Every piece is authored directly at 1:1 logical UI pixels (no 2x upscaling, no linear downscale blur):
  - Rail thickness: 6px (clean continuous double-gold line: K H G S D K)
  - Ear corners:    8x8px (symmetric 1px-stepped rounded gold rim, zero stray bright dots)
  - Ear joins:      6x8px (vertical) / 8x6px (horizontal) flush seamless joins into the rail
  - Pixel arrows:   6x9px (left/right) / 9x6px (up/down) razor-sharp at 1:1 FilterNearest
"""

from pathlib import Path
from PIL import Image

ROOT = Path(__file__).resolve().parents[4]
SRC_DIR = Path(__file__).resolve().parent
OUT_DIR = ROOT / "ver5" / "assets" / "graphics" / "ui" / "drawer-tab"

PAL = {
    ".": (0, 0, 0, 0),          # transparent
    "K": (20, 14, 10, 255),     # crisp 1px ink outline
    "H": (236, 200, 118, 255),  # bright gold highlight (top/left rim)
    "G": (184, 141, 68, 255),   # mid gold rim
    "D": (122, 91, 44, 255),    # subtle inner gold / shadow rim
    "S": (38, 28, 20, 255),     # 1px dark groove between double gold lines
    "1": (62, 46, 32, 255),     # subtle wood bevel highlight
    "2": (44, 33, 24, 255),     # ear wood fill
    "3": (35, 26, 19, 255),     # ear wood shadow / panel transition
    "4": (29, 22, 16, 255),     # drawer body edge match
}


def grid_to_img(rows: list[str]) -> Image.Image:
    h = len(rows)
    w = len(rows[0])
    img = Image.new("RGBA", (w, h), (0, 0, 0, 0))
    px = img.load()
    for y, row in enumerate(rows):
        assert len(row) == w, f"row {y} width {len(row)} != {w}"
        for x, ch in enumerate(row):
            px[x, y] = PAL[ch]
    return img


# =============================================================================
# VERTICAL RAIL (6px wide: K H G S D K — clean, smooth double-gold line)
# =============================================================================

V_RAIL_TOP = [
    "..KK..",
    ".KHGK.",
    "KHHGDK",
    "KHGSDK",
    "KHGSDK",
    "KHGSDK",
]

V_RAIL = [
    "KHGSDK",
]

V_RAIL_BOT = [
    "KHGSDK",
    "KHGSDK",
    "KHGSDK",
    "KHGDDK",
    ".KGDK.",
    "..KK..",
]

# Left-protruding bookmark ear (8x8 corners, 6x8 flush joins)
# Top edge rows: y=0: K, y=1: H, y=2: G, y=3: 1, y=4..7: 2
V_EAR_TL = [
    "....KKKK",
    "..KKHHHH",
    ".KHHGGGG",
    ".KHG1111",
    "KHG12222",
    "KHG12222",
    "KHG12222",
    "KHG12222",
]

V_EAR_TOP = [
    "K",
    "H",
    "G",
    "1",
    "2",
    "2",
    "2",
    "2",
]

# Top join (6x8): connects V_RAIL (KHGSDK) above into V_EAR_TOP on left and V_EAR_RIGHT (223344) below
V_EAR_TOP_JOIN = [
    "KHGSDK",  # y=0: K meets ear-top y=0 (K)
    "HHGSDK",  # y=1: H meets ear-top y=1 (H)
    "GGGSDK",  # y=2: G meets ear-top y=2 (G)
    "11D344",  # y=3: 1 meets ear-top y=3 (1), rail gently opens into panel
    "223344",  # y=4
    "223344",  # y=5
    "223344",  # y=6
    "223344",  # y=7
]

V_EAR_LEFT = [
    "KHG12222",
]

V_EAR_CENTER = [
    "2",
]

V_EAR_RIGHT = [
    "223344",
]

# Bottom-left corner (exact vertical mirror of V_EAR_TL with lower shadow tone)
# Bottom edge rows: y=0..3: 2, y=4: 3, y=5: G, y=6: D, y=7: K
V_EAR_BL = [
    "KHG12222",
    "KHG12222",
    "KHG12222",
    "KHG12222",
    ".KHG3333",
    ".KGDGGGG",
    "..KKDDDD",
    "....KKKK",
]

V_EAR_BOT = [
    "2",
    "2",
    "2",
    "2",
    "3",
    "G",
    "D",
    "K",
]

# Bottom join (6x8): aligns with V_EAR_BOT on left and exits into V_RAIL (KHGSDK) below
V_EAR_BOT_JOIN = [
    "223344",  # y=0
    "223344",  # y=1
    "223344",  # y=2
    "223344",  # y=3
    "33D344",  # y=4: 3 meets ear-bot y=4 (3)
    "GGGSDK",  # y=5: G meets ear-bot y=5 (G)
    "DHGSDK",  # y=6: D meets ear-bot y=6 (D)
    "KHGSDK",  # y=7: K meets ear-bot y=7 (K)
]

# =============================================================================
# HORIZONTAL RAIL (6px tall: K / H / G / S / D / K)
# =============================================================================

H_RAIL_LEFT = [
    "..KKKK",
    ".KHHHH",
    "KHHGGG",
    "KHGSSS",
    ".KDDDD",
    "..KKKK",
]

H_RAIL = [
    "K",
    "H",
    "G",
    "S",
    "D",
    "K",
]

H_RAIL_RIGHT = [
    "KKKK..",
    "HHHHK.",
    "GGGHHK",
    "SSSGHK",
    "DDDDK.",
    "KKKK..",
]

# Top-protruding bookmark ear (8x8 corners, 8x6 flush joins)
H_EAR_TL = [
    "....KKKK",
    "..KKHHHH",
    ".KHHGGGG",
    ".KHG1111",
    "KHG12222",
    "KHG12222",
    "KHG12222",
    "KHG12222",
]

H_EAR_TR = [
    "KKKK....",
    "HHHHKK..",
    "GGGGDDK.",
    "11113DK.",
    "22223GDK",
    "22223GDK",
    "22223GDK",
    "22223GDK",
]

H_EAR_TOP = [
    "K",
    "H",
    "G",
    "1",
    "2",
    "2",
    "2",
    "2",
]

H_EAR_LEFT = [
    "KHG12222",
]

H_EAR_RIGHT = [
    "22223GDK",
]

H_EAR_CENTER = [
    "2",
]

H_EAR_BOT = [
    "2",
    "2",
    "3",
    "3",
    "4",
    "4",
]

# Left join (8x6): left meets H_RAIL (K,H,G,S,D,K), top meets H_EAR_LEFT (K,H,G,1,2,2,2,2), right meets H_EAR_BOT
H_EAR_LEFT_JOIN = [
    "KHG12222",  # y=0: K
    "HHG12222",  # y=1: H
    "GGG33333",  # y=2: G
    "SSD33333",  # y=3: S
    "DDD44444",  # y=4: D
    "KKK44444",  # y=5: K
]

# Right join (8x6): right meets H_RAIL (K,H,G,S,D,K), top meets H_EAR_RIGHT (2,2,2,2,3,G,D,K), left meets H_EAR_BOT
H_EAR_RIGHT_JOIN = [
    "22223GDK",  # y=0: K
    "22223GHH",  # y=1: H
    "33333GGG",  # y=2: G
    "33333DSS",  # y=3: S
    "44444DDD",  # y=4: D
    "44444KKK",  # y=5: K
]

# =============================================================================
# CRISP 1:1 PIXEL ARROWS (6x9 left/right, 9x6 up/down)
# =============================================================================

ARROW_LEFT = [
    "....KK",
    "...KHK",
    "..KHHK",
    ".KHHGK",
    "KHHGGK",
    ".KGGDK",
    "..KDDK",
    "...KDK",
    "....KK",
]

ARROW_RIGHT = [
    "KK....",
    "KHK...",
    "KHHK..",
    "KHHGK.",
    "KHHGGK",
    "KGGDK.",
    "KDDK..",
    "KDK...",
    "KK....",
]

ARROW_UP = [
    "....K....",
    "...KHK...",
    "..KHHHK..",
    ".KHHGGHK.",
    "KHHGGDDGK",
    "KKKKKKKKK",
]

ARROW_DOWN = [
    "KKKKKKKKK",
    "KHHHHHHHK",
    ".KHHGGDK.",
    "..KGDDK..",
    "...KDK...",
    "....K....",
]

PIECES = {
    "v-rail-top": V_RAIL_TOP,
    "v-rail": V_RAIL,
    "v-rail-bot": V_RAIL_BOT,
    "v-ear-tl": V_EAR_TL,
    "v-ear-bl": V_EAR_BL,
    "v-ear-top-join": V_EAR_TOP_JOIN,
    "v-ear-bot-join": V_EAR_BOT_JOIN,
    "v-ear-top": V_EAR_TOP,
    "v-ear-bot": V_EAR_BOT,
    "v-ear-left": V_EAR_LEFT,
    "v-ear-right": V_EAR_RIGHT,
    "v-ear-center": V_EAR_CENTER,
    "h-rail-left": H_RAIL_LEFT,
    "h-rail": H_RAIL,
    "h-rail-right": H_RAIL_RIGHT,
    "h-ear-tl": H_EAR_TL,
    "h-ear-tr": H_EAR_TR,
    "h-ear-left-join": H_EAR_LEFT_JOIN,
    "h-ear-right-join": H_EAR_RIGHT_JOIN,
    "h-ear-top": H_EAR_TOP,
    "h-ear-bot": H_EAR_BOT,
    "h-ear-left": H_EAR_LEFT,
    "h-ear-right": H_EAR_RIGHT,
    "h-ear-center": H_EAR_CENTER,
    "arrow-left": ARROW_LEFT,
    "arrow-right": ARROW_RIGHT,
    "arrow-up": ARROW_UP,
    "arrow-down": ARROW_DOWN,
}


def assemble_vertical(imgs: dict[str, Image.Image], rail_h: int, ear_w: int, ear_h: int) -> Image.Image:
    rail_w, cap_h, corner = 6, 6, 8
    canvas = Image.new("RGBA", (ear_w + rail_w, rail_h), (0, 0, 0, 0))
    rx = ear_w
    ear_y0 = (rail_h - ear_h) // 2
    ear_y1 = ear_y0 + ear_h

    canvas.alpha_composite(imgs["v-rail-top"], (rx, 0))
    for y in range(cap_h, ear_y0):
        canvas.alpha_composite(imgs["v-rail"], (rx, y))
    for y in range(ear_y1, rail_h - cap_h):
        canvas.alpha_composite(imgs["v-rail"], (rx, y))
    canvas.alpha_composite(imgs["v-rail-bot"], (rx, rail_h - cap_h))

    canvas.alpha_composite(imgs["v-ear-tl"], (0, ear_y0))
    canvas.alpha_composite(imgs["v-ear-bl"], (0, ear_y1 - corner))
    canvas.alpha_composite(imgs["v-ear-top-join"], (rx, ear_y0))
    canvas.alpha_composite(imgs["v-ear-bot-join"], (rx, ear_y1 - corner))
    for x in range(corner, rx):
        canvas.alpha_composite(imgs["v-ear-top"], (x, ear_y0))
        canvas.alpha_composite(imgs["v-ear-bot"], (x, ear_y1 - corner))
    for y in range(ear_y0 + corner, ear_y1 - corner):
        canvas.alpha_composite(imgs["v-ear-left"], (0, y))
        canvas.alpha_composite(imgs["v-ear-right"], (rx, y))
        for x in range(corner, rx):
            canvas.alpha_composite(imgs["v-ear-center"], (x, y))
    arr = imgs["arrow-left"]
    canvas.alpha_composite(arr, ((ear_w + 2 - arr.width) // 2, ear_y0 + 14))
    return canvas


def assemble_horizontal(imgs: dict[str, Image.Image], rail_w: int, ear_w: int, ear_h: int) -> Image.Image:
    rail_h, cap_w, corner = 6, 6, 8
    canvas = Image.new("RGBA", (rail_w, ear_h + rail_h), (0, 0, 0, 0))
    ry = ear_h
    ear_x0 = (rail_w - ear_w) // 2
    ear_x1 = ear_x0 + ear_w

    canvas.alpha_composite(imgs["h-rail-left"], (0, ry))
    for x in range(cap_w, ear_x0):
        canvas.alpha_composite(imgs["h-rail"], (x, ry))
    for x in range(ear_x1, rail_w - cap_w):
        canvas.alpha_composite(imgs["h-rail"], (x, ry))
    canvas.alpha_composite(imgs["h-rail-right"], (rail_w - cap_w, ry))

    canvas.alpha_composite(imgs["h-ear-tl"], (ear_x0, 0))
    canvas.alpha_composite(imgs["h-ear-tr"], (ear_x1 - corner, 0))
    canvas.alpha_composite(imgs["h-ear-left-join"], (ear_x0, ry))
    canvas.alpha_composite(imgs["h-ear-right-join"], (ear_x1 - corner, ry))
    for x in range(ear_x0 + corner, ear_x1 - corner):
        canvas.alpha_composite(imgs["h-ear-top"], (x, 0))
        canvas.alpha_composite(imgs["h-ear-bot"], (x, ry))
    for y in range(corner, ry):
        canvas.alpha_composite(imgs["h-ear-left"], (ear_x0, y))
        canvas.alpha_composite(imgs["h-ear-right"], (ear_x1 - corner, y))
        for x in range(ear_x0 + corner, ear_x1 - corner):
            canvas.alpha_composite(imgs["h-ear-center"], (x, y))
    arr = imgs["arrow-up"]
    canvas.alpha_composite(arr, (ear_x0 + 18, (ear_h + 2 - arr.height) // 2))
    return canvas


def main() -> None:
    OUT_DIR.mkdir(parents=True, exist_ok=True)
    imgs = {name: grid_to_img(rows) for name, rows in PIECES.items()}
    for name, im in imgs.items():
        im.save(OUT_DIR / f"{name}.png")

    v_demo = assemble_vertical(imgs, rail_h=150, ear_w=26, ear_h=88)
    h_demo = assemble_horizontal(imgs, rail_w=200, ear_w=124, ear_h=28)

    sheet = Image.new("RGBA", (276, 174), (26, 20, 16, 255))
    for y in range(12, 12 + v_demo.height):
        for x in range(16 + 26 + 3, 74):
            sheet.putpixel((x, y), (29, 22, 16, 255))
    sheet.alpha_composite(v_demo, (16, 12))

    for y in range(114 + 28 + 3, 166):
        for x in range(68, 68 + h_demo.width):
            sheet.putpixel((x, y), (29, 22, 16, 255))
    sheet.alpha_composite(h_demo, (68, 114))

    for i, aname in enumerate(["arrow-left", "arrow-right", "arrow-up", "arrow-down"]):
        sheet.alpha_composite(imgs[aname], (100 + i * 22, 34))

    sheet.resize((sheet.width * 3, sheet.height * 3), Image.NEAREST).save(SRC_DIR / "preview_6x.png")
    print(f"Wrote {len(imgs)} crisp 1:1 pixel-art pieces to {OUT_DIR}")


if __name__ == "__main__":
    main()
