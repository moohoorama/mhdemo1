"""Bamboo leaf sprite (bamboo_leaf) of the fx sheet: one lance-shaped, slightly curled leaf modelled as a surface,
turned through a tumble in FRAMES steps, rendered at SS times the size with cel shading (light from the upper left,
the underside paler) and brought down to dot art by a vote over each SS×SS block. Three colour variants (fresh,
yellowing, dry) of FRAMES tumble frames and one lying flat: frame variant*(FRAMES+1)+j.

Writes the grids into pixels.json and the sprite into settings.json (overwriting any hand edits of bamboo_leaf);
then bake with tools/build_effects.py. Run from anywhere:

    uv run --with numpy --with pillow python tools/spritetool/assets/ver5-fx/bamboo_leaf.py
"""
import json
import math
from pathlib import Path

import numpy as np
from PIL import Image

CELL = 14      # sprite cell, dot px
SS = 8         # supersampling
FRAMES = 12    # tumble frames; one more column is the leaf lying flat
LENGTH = 11.0  # leaf length, dot px

# palettes: (dark, mid, light, underside) per variant
VARIANTS = [
    [(62, 98, 34), (128, 170, 60), (186, 214, 104), (200, 216, 146)],   # fresh green
    [(102, 120, 44), (152, 170, 70), (196, 204, 112), (206, 208, 150)],  # yellow green
    [(128, 104, 52), (180, 154, 84), (218, 196, 124), (222, 206, 160)],  # dry, straw
]


def leaf_points(n_len=160, n_wid=40):
    """Points and normals on the leaf surface, local frame: x along the leaf (-1 stem … 1 tip), y across, z up."""
    xs = np.linspace(-1, 1, n_len)
    pts, nrm = [], []
    for x in xs:
        t = (x + 1) / 2                                  # 0 at the stem, 1 at the tip
        half = 0.20 * math.sin(math.pi * min(1.0, t * 1.15) ** 0.85) * (1 - 0.15 * t)  # lance: widest a third in
        for s in np.linspace(-1, 1, n_wid):
            y = s * half
            z = 0.10 * (1 - x * x) - 0.06 * s * s        # bowed along, cupped across
            # surface normal from the partial derivatives
            dzdx = -0.20 * x
            dzdy = -0.12 * s / max(half, 1e-3)
            n = np.array([-dzdx, -dzdy, 1.0])
            pts.append((x, y, z))
            nrm.append(n / np.linalg.norm(n))
    return np.array(pts), np.array(nrm)


def rot(ax, ay, az):
    cx, sx, cy, sy, cz, sz = math.cos(ax), math.sin(ax), math.cos(ay), math.sin(ay), math.cos(az), math.sin(az)
    rx = np.array([[1, 0, 0], [0, cx, -sx], [0, sx, cx]])
    ry = np.array([[cy, 0, sy], [0, 1, 0], [-sy, 0, cy]])
    rz = np.array([[cz, -sz, 0], [sz, cz, 0], [0, 0, 1]])
    return rz @ ry @ rx


LIGHT = np.array([-0.55, -0.45, 0.70])
LIGHT /= np.linalg.norm(LIGHT)


def render(r, pal):
    """One leaf turned by r, as a CELL×CELL RGBA sprite."""
    pts, nrm = leaf_points()
    p = pts @ r.T * (LENGTH / 2)
    n = nrm @ r.T
    big = CELL * SS
    depth = np.full((big, big), -1e9)
    tone = np.full((big, big), -1, dtype=int)
    # screen: x right, y down; a 2:1 tilt like the map (height lifts it up the screen)
    sx = (p[:, 0] - p[:, 1]) * 0.80 * SS + big / 2
    sy = ((p[:, 0] + p[:, 1]) * 0.40 - p[:, 2]) * SS + big / 2
    dz = p[:, 2] + (p[:, 0] + p[:, 1]) * 0.3
    for i in range(len(p)):
        for ox in (-1, 0, 1):          # splat a little so the surface has no holes
            for oy in (-1, 0, 1):
                x, y = int(sx[i]) + ox, int(sy[i]) + oy
                if 0 <= x < big and 0 <= y < big and dz[i] > depth[y, x]:
                    depth[y, x] = dz[i]
                    up = n[i, 2] >= 0
                    lit = abs(float(n[i] @ LIGHT))
                    if not up:
                        tone[y, x] = 3 if lit > 0.45 else 1
                    else:
                        tone[y, x] = 2 if lit > 0.62 else (1 if lit > 0.40 else 0)
    out = Image.new("RGBA", (CELL, CELL), (0, 0, 0, 0))
    px = out.load()
    for cy in range(CELL):
        for cx in range(CELL):
            block = tone[cy * SS:(cy + 1) * SS, cx * SS:(cx + 1) * SS]
            filled = block[block >= 0]
            if filled.size < SS * SS * 0.30:
                continue
            votes = np.bincount(filled, minlength=4)
            px[cx, cy] = pal[int(votes.argmax())] + (255,)
    # the dark tone on the shadow-side rim, so the thin leaf still reads against grass
    alpha = np.array(out)[:, :, 3] > 0
    for cy in range(CELL):
        for cx in range(CELL):
            if alpha[cy, cx] and (cy + 1 >= CELL or not alpha[cy + 1, cx]) and (cx + 1 >= CELL or not alpha[cy, cx + 1]):
                px[cx, cy] = pal[0] + (255,)
    return out


LETTERS = ["dmlu", "enov", "fpqx"]  # per variant: dark, mid, light, underside


def main():
    here = Path(__file__).resolve().parent
    grids, palette = [], {}
    for v, pal in enumerate(VARIANTS):
        for k, c in zip(LETTERS[v], pal):
            palette[k] = "#%02x%02x%02x" % c
        turns = [rot(2 * math.pi * f / FRAMES, 0.35 * math.sin(2 * math.pi * f / FRAMES), 0.9 * 2 * math.pi * f / FRAMES + 0.6)
                 for f in range(FRAMES)] + [rot(0.0, 0.0, -0.35)]  # the last lies flat
        for r in turns:
            img = render(r, pal)
            px = img.load()
            rows = []
            for y in range(CELL):
                row = ""
                for x in range(CELL):
                    c = px[x, y]
                    row += "." if c[3] == 0 else LETTERS[v][pal.index(tuple(c[:3]))]
                rows.append(row)
            grids.append({"leaf": rows})
    pixels_path, settings_path = here / "pixels.json", here / "settings.json"
    pixels = json.loads(pixels_path.read_text())
    pixels["bamboo_leaf"] = grids
    pixels_path.write_text(json.dumps(pixels, indent=1, ensure_ascii=False) + "\n")
    settings = json.loads(settings_path.read_text())
    if "bamboo_leaf" not in settings["frame_order"]:
        settings["frame_order"].append("bamboo_leaf")
    settings["sprites"]["bamboo_leaf"] = {
        "cell": [CELL, CELL], "anchor": [CELL // 2, CELL // 2], "frames": len(grids),
        "timing": f"a tumbling bamboo leaf, not played: three colours (fresh, yellowing, dry) of {FRAMES} turns and one lying flat; "
                  "the game picks the turn by the leaf's angle (bamboo_leaf.py renders it)",
        "layers": {"leaf": {"palette": palette}},
    }
    settings_path.write_text(json.dumps(settings, indent=2, ensure_ascii=False) + "\n")


if __name__ == "__main__":
    main()
