#!/usr/bin/env python3
"""Outdoor Han imperial ceremonial props for the Hanzhong King altar summit (S_hanzhong_altar).

Models 4 outdoor ceremonial props in 3D using the exact 32x16 30-degree prop camera of
scene_props3d.py (1 model unit = 1 small tile = 32x16 diamond; standing officer ~= 1.9 units / 38px),
with cel-shading, cast ground shadows (cast_shadow), and hand pixel RETOUCH for sharp small details:

  1. han_king_canopy      : Grand outdoor imperial altar canopy backdrop with carved marble plinth,
                            vermilion lacquered pavilion frame, swept crimson & gold silk canopy roof,
                            golden sun/moon/dragon imperial backdrop tapestry, and flanking ceremonial
                            sun-umbrellas (일산/화개).
  2. altar_offering_table : Han Heaven-offering lacquered altar table (고천 제상) with gold trim,
                            upturned scroll ends, draped crimson-gold altar cloth, Hanzhong King
                            jade/gold seal casket & crimson ribbon, unrolled imperial memorial scroll,
                            and twin bronze ritual goblets.
  3. ceremonial_ding      : Monumental three-legged bronze ceremonial cauldron (대형 청동 정) with
                            aged patina bronze body, gilded taotie relief belt, gold rim, twin upright
                            ears (쌍이), and ash bowl ready for incense smoke attachment.
  4. shu_great_banner     : Tall outdoor Shu-Han imperial great banner (촉한 '漢' 대형 의장기) with
                            stone socket, lacquered flagpole, gilded spearhead finial & crimson plume,
                            fluttering gold-bordered crimson silk banner with crisp hand-retouched
                            gold '漢' character and trailing swallowtail streamers.

Usage:
  python3 tools/unit3d/altar_props3d.py
"""
import json
import math
import sys
from pathlib import Path

import numpy as np
from PIL import Image, ImageDraw, ImageFont

HERE = Path(__file__).resolve().parent
if str(HERE) not in sys.path:
    sys.path.insert(0, str(HERE))

import base_model as m
import props as P
import render as R
import scene_props3d as SP
import structures as S

ROOT = Path(__file__).resolve().parents[2]
CAND = ROOT / 'assets_candidate'
OUT_DIR = CAND / 'tiles' / 'altar_props'
MANIFEST_PATH = CAND / 'tiles' / 'altar_props_manifest.json'
PREVIEW_PATH = ROOT / 'result/20261213/hanzhong-king-longtake-plan/workstream_b_props_preview.png'
LIUBEI_REF = ROOT / 'result/20261213/hanzhong-king-longtake-plan/liubei_king/frame_SW_idle_0.png'
V = S.V

# Palette additions: aged Han ritual bronze patina (dark olive-charcoal bronze) + royal purple ribbon + warm ash
R.COLOR.update({
    'α': (0x1c, 0x22, 0x1a),  # deep aged bronze shadow
    'β': (0x35, 0x40, 0x31),  # aged bronze body
    'γ': (0x5a, 0x67, 0x4b),  # lit patinated bronze
    'δ': (0x8c, 0x95, 0x62),  # burnished bronze edge
    'ε': (0x3b, 0x14, 0x2e),  # imperial dark plum-crimson
    'ζ': (0x5c, 0x1b, 0x42),  # imperial plum shadow
    'ω': (0x8b, 0x86, 0x7a),  # warm ritual incense ash
    'ψ': (0x59, 0x55, 0x4e),  # shaded incense ash
})

LACQUER_DEEP = '#7a1226'
LACQUER_VERM = '#c81c36'
SILK_CRIMSON = '#a8142e'
SILK_BRIGHT = '#e02440'
SILK_DARK = '#4d1022'
GOLD_IMP = '#e69d23'
GOLD_BRIGHT = '#ffd052'
GOLD_DARK = '#9b5816'
MARBLE = '#d8e0e4'
MARBLE_SHADE = '#8a98a4'
BRONZE_AGED = '#424c38'
BRONZE_DARK = '#262d22'
JADE = '#4d9660'
SCROLL_IVORY = '#efe6cc'
ASH_GREY = '#747a82'
EMBER_GLOW = '#ff8c2a'
DARK_WOOD = '#3a2018'

R.add_ramps({
    LACQUER_DEEP: 'bbcc',
    LACQUER_VERM: 'bccd',
    SILK_CRIMSON: 'bbcd',
    SILK_BRIGHT: 'ccde',
    SILK_DARK: 'εζbc',
    GOLD_IMP: 'klmn',
    GOLD_BRIGHT: 'lmnn',
    GOLD_DARK: 'fkll',
    MARBLE: '3456',
    MARBLE_SHADE: '2345',
    BRONZE_AGED: 'αβγδ',
    BRONZE_DARK: '0αβγ',
    JADE: 'GHIJ',
    SCROLL_IVORY: 'TS56',
    ASH_GREY: 'ψω5S',
    EMBER_GLOW: 'dlmm',
    DARK_WOOD: '0ffg',
})


def _project_px(p, pivot):
    """Project a 3D model-space point into trimmed sprite pixel coordinates (float x, y)."""
    old, R.ELEVATION = R.ELEVATION, math.radians(30)
    try:
        return R.project(p, S.VIEW, S.SCALE, (pivot[0] - 1, pivot[1] - 1))
    finally:
        R.ELEVATION = old


def _cone(center_xy, z0, z1, r0, r1, color, n=16, cap_top=True):
    """Frustum / cone around vertical axis from z0 (radius r0) to z1 (radius r1)."""
    cx, cy = center_xy
    for i in range(n):
        a0, a1 = i * math.tau / n, (i + 1) * math.tau / n
        c0, s0, c1, s1 = math.cos(a0), math.sin(a0), math.cos(a1), math.sin(a1)
        p00 = V(cx + r0 * c0, cy + r0 * s0, z0)
        p01 = V(cx + r0 * c1, cy + r0 * s1, z0)
        if r1 <= 1e-4:
            m.poly([p00, p01, V(cx, cy, z1)], color)
        else:
            p11 = V(cx + r1 * c1, cy + r1 * s1, z1)
            p10 = V(cx + r1 * c0, cy + r1 * s0, z1)
            m.poly([p00, p01, p11, p10], color)
    if cap_top and r1 > 1e-4:
        m.poly([V(cx + r1 * math.cos(i * math.tau / n), cy + r1 * math.sin(i * math.tau / n), z1) for i in range(n)], color)


def _put(im, x, y, key):
    if 0 <= x < im.width and 0 <= y < im.height:
        im.putpixel((x, y), (*R.COLOR[key], 255) if key != '.' else (0, 0, 0, 0))


def _paint_grid(im, x0, y0, rows, cmap):
    """Stamp an ASCII pixel art grid onto im with top-left at (x0, y0)."""
    for dy, row in enumerate(rows):
        for dx, ch in enumerate(row):
            if ch in cmap and cmap[ch] is not None:
                _put(im, x0 + dx, y0 + dy, cmap[ch])


# ----------------------------------------------------------------------------
# 1. han_king_canopy — Grand outdoor imperial altar canopy & sun-umbrellas
# ----------------------------------------------------------------------------

def han_king_canopy():
    """Grand outdoor ceremonial backdrop behind Liu Bei on the Hanzhong King altar summit.
    Width ~2.8 small tiles for the plinth + flanking ceremonial sun-umbrellas (~80-86px wide,
    vertical height ~2.85 units / ~58px tall). Faces -y (SW, toward Liu Bei and the viewer) along +x.
    """
    m.meshes = []

    # --- Two-tiered carved marble stone plinth (grounds as outdoor monumental altar architecture) ---
    W, D = 3.0, 0.88
    m.box(V(0, 0, 0.08), V(W + 0.16, D + 0.14, 0.16), MARBLE_SHADE)
    m.box(V(0, 0, 0.20), V(W, D, 0.11), MARBLE)
    # Carved front molding ledge + central ceremonial step apron
    m.box(V(0, -D / 2 - 0.02, 0.24), V(W + 0.04, 0.06, 0.05), MARBLE)
    m.box(V(0, -D / 2 - 0.08, 0.07), V(1.24, 0.14, 0.14), MARBLE)
    # Gold plinth corner accents
    for sx in (-1, 1):
        m.box(V(sx * (W / 2 - 0.06), -D / 2, 0.21), V(0.10, 0.10, 0.13), GOLD_DARK)

    base_z = 0.26
    col_h = 1.88
    top_z = base_z + col_h  # 2.14

    # --- Four vermilion lacquered pillars (2 main outer + 2 inner framing pillars) ---
    for x in (-1.34, -0.68, 0.68, 1.34):
        r = 0.072 if abs(x) > 1.0 else 0.062
        SP.disc((x, 0.05, base_z), (x, 0.05, base_z + 0.12), r * 1.45, GOLD_DARK, n=10)
        SP.disc((x, 0.05, base_z + 0.12), (x, 0.05, top_z), r, LACQUER_VERM, n=10)
        m.box(V(x, 0.05, top_z - 0.05), V(r * 2.6, r * 2.6, 0.09), GOLD_IMP)

    # Rear brace struts so the structure reads solidly 3D from SW
    for sx in (-1, 1):
        m.box(V(sx * 1.34, 0.30, base_z + 0.70), V(0.08, 0.08, 1.40), LACQUER_DEEP)
        m.rod(V(sx * 1.34, 0.30, base_z + 1.38), V(sx * 1.34, 0.05, top_z - 0.05), 0.042, LACQUER_DEEP)

    # --- Carved crimson & gold imperial tapestry / backdrop hanging between the pillars ---
    m.box(V(0, 0.10, base_z + 0.96), V(2.64, 0.08, 1.76), LACQUER_DEEP)
    # Central imperial gold-framed grand tapestry (wider so sun, moon, and dragon all read cleanly!)
    m.box(V(0, 0.04, base_z + 0.96), V(1.28, 0.05, 1.58), GOLD_IMP)
    m.box(V(0, 0.01, base_z + 0.96), V(1.14, 0.04, 1.44), SILK_CRIMSON)
    # Flanking side crimson silk brocade bays (left & right)
    for sx in (-1, 1):
        bx = sx * 1.01
        m.box(V(bx, 0.05, base_z + 0.96), V(0.54, 0.04, 1.50), GOLD_DARK)
        m.box(V(bx, 0.02, base_z + 0.96), V(0.44, 0.03, 1.36), SILK_DARK)
        m.box(V(bx, 0.00, base_z + 0.96), V(0.10, 0.02, 1.14), GOLD_IMP)

    # Upper lacquered lintel beam & gilded imperial trim
    m.box(V(0, 0.03, top_z - 0.03), V(2.94, 0.16, 0.12), LACQUER_DEEP)
    m.box(V(0, -0.05, top_z - 0.03), V(2.88, 0.04, 0.05), GOLD_IMP)

    # --- Sweeping Outdoor Imperial Silk Canopy Roof (shallow front overhang so Sun/Moon show clearly!) ---
    eave_z = top_z + 0.06
    peak_z = top_z + 0.62  # 2.76
    x0, x1 = -1.64, 1.64
    y0, y1 = -0.44, 0.54
    r0, r1 = -1.06, 1.06
    # Front slope (lit crimson silk canopy)
    m.poly([V(x0, y0, eave_z), V(x1, y0, eave_z), V(r1, 0.04, peak_z), V(r0, 0.04, peak_z)], SILK_BRIGHT)
    # Back slope (shaded crimson silk)
    m.poly([V(x0, y1, eave_z), V(r0, 0.04, peak_z), V(r1, 0.04, peak_z), V(x1, y1, eave_z)], LACQUER_DEEP)
    # Side hip slopes
    m.poly([V(x0, y0, eave_z), V(r0, 0.04, peak_z), V(x0, y1, eave_z)], SILK_CRIMSON)
    m.poly([V(x1, y0, eave_z), V(x1, y1, eave_z), V(r1, 0.04, peak_z)], LACQUER_DEEP)

    # Golden silk ribs running down the front canopy slope
    for t in np.linspace(0.08, 0.92, 8):
        px = x0 + (x1 - x0) * t
        rx = r0 + (r1 - r0) * t
        m.rod(V(px, y0 - 0.01, eave_z + 0.01), V(rx, 0.02, peak_z + 0.01), 0.022, GOLD_IMP)

    # Imperial gilded ridge beam + upturned dragon/chiwen ridge finials + central golden lotus orb
    m.box(V(0, 0.04, peak_z + 0.03), V(r1 - r0 + 0.16, 0.12, 0.10), GOLD_IMP)
    for sx in (-1, 1):
        m.box(V(sx * (r1 + 0.07), 0.04, peak_z + 0.13), V(0.11, 0.10, 0.21), GOLD_BRIGHT)
    SP.disc((0, 0.04, peak_z + 0.07), (0, 0.04, peak_z + 0.13), 0.11, GOLD_DARK, n=10)
    m.ell(V(0, 0.04, peak_z + 0.23), [0.11, 0.11, 0.13], GOLD_BRIGHT)

    # Scalloped crimson & gold silk valance curtain (유소 휘장) under the front eave
    n_val = 8
    for i in range(n_val):
        xa = x0 + (x1 - x0) * i / n_val
        xb = x0 + (x1 - x0) * (i + 1) / n_val
        m.poly([V(xa, y0 - 0.01, eave_z), V(xb, y0 - 0.01, eave_z),
                V(xb, y0 - 0.01, eave_z - 0.08), V(xa, y0 - 0.01, eave_z - 0.08)], GOLD_BRIGHT)
        m.poly([V(xa, y0 - 0.01, eave_z - 0.08), V(xb, y0 - 0.01, eave_z - 0.08),
                V((xa + xb) / 2, y0 - 0.01, eave_z - 0.19)], SILK_CRIMSON if i % 2 == 0 else LACQUER_DEEP)

    # Hanging golden silk corner tassels under the canopy eaves
    for sx in (-1, 1):
        tx = sx * 1.54
        m.rod(V(tx, y0 + 0.04, eave_z - 0.05), V(tx, y0 + 0.04, eave_z - 0.50), 0.022, GOLD_IMP)
        m.ell(V(tx, y0 + 0.04, eave_z - 0.56), [0.05, 0.05, 0.08], SILK_BRIGHT)

    # --- Flanking Outdoor Ceremonial Sun-Umbrellas (일산 / 화개 華蓋) ---
    for sx in (-1, 1):
        ux, uy = sx * 1.92, -0.14
        SP.disc((ux, uy, 0.0), (ux, uy, 0.15), 0.16, MARBLE_SHADE, n=10)
        SP.disc((ux, uy, 0.15), (ux, uy, 0.21), 0.10, GOLD_DARK, n=10)
        m.rod(V(ux, uy, 0.19), V(ux, uy, 2.40), 0.036, LACQUER_VERM)
        _cone((ux, uy), 2.04, 2.26, 0.41, 0.41, SILK_CRIMSON, n=14, cap_top=False)
        SP.disc((ux, uy, 2.01), (ux, uy, 2.06), 0.42, GOLD_BRIGHT, n=14, ends=False)
        SP.disc((ux, uy, 2.24), (ux, uy, 2.29), 0.43, GOLD_IMP, n=14, ends=False)
        _cone((ux, uy), 2.26, 2.48, 0.42, 0.17, SILK_BRIGHT, n=14, cap_top=False)
        _cone((ux, uy), 2.46, 2.61, 0.21, 0.04, GOLD_IMP, n=12, cap_top=False)
        m.ell(V(ux, uy, 2.66), [0.06, 0.06, 0.085], GOLD_BRIGHT)

    im, pivot = SP.draw(cell=(196, 170), pivot=(98, 132))

    # --- Hand pixel RETOUCH: clearly visible Sun (left), Moon (right), and Coiled Gold Dragon (center) ---
    # Positioned cleanly below the canopy eave shadow on the central crimson silk tapestry!
    sx_p, sy_p = _project_px((-0.36, -0.02, base_z + 1.06), pivot)
    sx_p, sy_p = int(round(sx_p)), int(round(sy_p))
    _paint_grid(im, sx_p - 1, sy_p - 1, [
        '.m.',
        'mem',
        '.m.',
    ], {'m': 'm', 'e': 'e'})

    mx_p, my_p = _project_px((0.36, -0.02, base_z + 1.06), pivot)
    mx_p, my_p = int(round(mx_p)), int(round(my_p))
    _paint_grid(im, mx_p - 1, my_p - 1, [
        '.5.',
        '565',
        '.5.',
    ], {'5': '5', '6': '6'})

    # Central coiled imperial gold dragon medallion (crisp gold 'n'/'m' with dark crimson shadow 'b')
    dx_p, dy_p = _project_px((0.0, -0.02, base_z + 0.68), pivot)
    dx_p, dy_p = int(round(dx_p)), int(round(dy_p))
    _paint_grid(im, dx_p - 4, dy_p - 4, [
        '..nmn....',
        '.m.b.m...',
        '..mm.nm..',
        '...bmm...',
        '..mnm.m..',
        '.m..mm...',
        '..mm..m..',
        '...nmm...',
    ], {'m': 'm', 'n': 'n', 'b': 'b'})

    # Bright gold specular glints on central roof jewel & umbrella finials
    for pt in [(0, 0.04, peak_z + 0.26), (-1.92, -0.14, 2.69), (1.92, -0.14, 2.69)]:
        gx, gy = _project_px(pt, pivot)
        _put(im, int(round(gx)), int(round(gy)), 'n')

    return SP.cast_shadow(im), pivot


# ----------------------------------------------------------------------------
# 2. altar_offering_table — Han Heaven-offering altar table (고천 제상)
# ----------------------------------------------------------------------------

def altar_offering_table():
    """Han ceremonial Heaven-offering altar table (~1.6 x 1.0 small tiles) along u, facing -y (SW).
    Dark crimson lacquered frame with gold trim & upturned scroll ends, draped crimson-gold front
    altar cloth, holding the Hanzhong King jade/gold seal box + ribbon, unrolled imperial memorial
    scroll (상표문), and twin burnished bronze ritual goblets.
    """
    m.meshes = []
    L, W, H = 1.62, 0.92, 0.76
    top_t = 0.09

    # --- Four corner legs with gilded bronze feet & lower stretcher rail ---
    for sx in (-1, 1):
        for sy in (-1, 1):
            lx, ly = sx * (L / 2 - 0.11), sy * (W / 2 - 0.11)
            m.box(V(lx, ly, (H - top_t) / 2), V(0.11, 0.11, H - top_t), LACQUER_DEEP)
            m.box(V(lx, ly, 0.05), V(0.13, 0.13, 0.10), GOLD_DARK)
    for sy in (-1, 1):
        m.box(V(0, sy * (W / 2 - 0.11), 0.18), V(L - 0.22, 0.06, 0.06), LACQUER_DEEP)
    for sx in (-1, 1):
        m.box(V(sx * (L / 2 - 0.11), 0, 0.18), V(0.06, W - 0.22, 0.06), LACQUER_DEEP)

    # --- Under-table carved apron & draped crimson-gold imperial altar cloth (탁의) ---
    m.box(V(0, 0, H - top_t - 0.07), V(L - 0.14, W - 0.14, 0.14), LACQUER_DEEP)
    m.box(V(0, -W / 2 + 0.03, H - top_t - 0.26), V(L - 0.34, 0.05, 0.50), SILK_CRIMSON)
    m.box(V(0, -W / 2 + 0.005, H - top_t - 0.48), V(L - 0.32, 0.03, 0.07), GOLD_IMP)
    m.box(V(0, -W / 2 + 0.005, H - top_t - 0.24), V(0.32, 0.03, 0.24), GOLD_IMP)
    m.box(V(L / 2 - 0.03, 0, H - top_t - 0.26), V(0.05, W - 0.28, 0.48), LACQUER_DEEP)
    m.box(V(L / 2 - 0.005, 0, H - top_t - 0.47), V(0.03, W - 0.26, 0.07), GOLD_DARK)

    # --- Thick lacquered tabletop with gold trim & Han upturned scroll-ends (교두/권수) ---
    m.box(V(0, 0, H - top_t / 2), V(L, W, top_t), LACQUER_DEEP)
    m.box(V(0, -W / 2 - 0.005, H - top_t / 2), V(L + 0.02, 0.03, 0.045), GOLD_IMP)
    m.box(V(L / 2 + 0.005, 0, H - top_t / 2), V(0.03, W + 0.02, 0.045), GOLD_IMP)
    for sx in (-1, 1):
        m.box(V(sx * (L / 2 + 0.03), 0, H + 0.03), V(0.09, W + 0.02, 0.08), LACQUER_VERM)
        m.box(V(sx * (L / 2 + 0.05), 0, H + 0.06), V(0.07, W + 0.03, 0.04), GOLD_IMP)

    # Subtle crimson silk runner across center
    m.box(V(0, 0, H + 0.008), V(0.56, W - 0.06, 0.016), SILK_BRIGHT)

    # --- Ritual Offerings on Top (high-contrast separation so every artifact reads crisply) ---
    # 1. Center: Hanzhong King Jade/Gold Seal Box (금인·인수함) + Gleaming Gold Seal + Cascading Ribbon
    m.box(V(-0.02, 0.05, H + 0.09), V(0.38, 0.34, 0.16), GOLD_IMP)          # bright gold-clad casket
    m.box(V(-0.02, 0.05, H + 0.19), V(0.32, 0.28, 0.07), JADE)              # royal jade top tray
    m.box(V(-0.02, 0.05, H + 0.26), V(0.16, 0.16, 0.08), GOLD_BRIGHT)       # Hanzhong King gold seal
    m.ell(V(-0.02, 0.05, H + 0.32), [0.06, 0.06, 0.055], GOLD_BRIGHT)       # seal finial knob (인뉴)
    # Crimson-gold seal ribbon (인수) draping forward cleanly over front table rim
    m.box(V(-0.02, -0.22, H + 0.04), V(0.11, 0.32, 0.025), SILK_BRIGHT)
    m.box(V(-0.02, -W / 2 - 0.02, H - 0.15), V(0.11, 0.03, 0.28), SILK_BRIGHT)
    m.box(V(-0.02, -W / 2 - 0.025, H - 0.29), V(0.12, 0.03, 0.05), GOLD_BRIGHT)

    # 2. Left: Unrolled Imperial Memorial Scroll (상표문) with gold rollers & red tie
    m.box(V(-0.54, -0.02, H + 0.024), V(0.42, 0.48, 0.032), SCROLL_IVORY)
    for sy in (-1, 1):
        m.rod(V(-0.72, sy * 0.23, H + 0.052), V(-0.36, sy * 0.23, H + 0.052), 0.045, SCROLL_IVORY)
        for sx in (-1, 1):
            m.ell(V(-0.54 + sx * 0.20, sy * 0.23, H + 0.052), [0.035, 0.05, 0.05], GOLD_BRIGHT)
    m.box(V(-0.54, 0.23, H + 0.065), V(0.06, 0.09, 0.08), SILK_BRIGHT)

    # 3. Right: Twin Burnished Bronze/Gold Ritual Goblets (청동 작/존) — separated & gleaming!
    for gx, gy, gh, gr in ((0.44, -0.18, 0.28, 0.095), (0.60, 0.18, 0.35, 0.105)):
        SP.disc((gx, gy, H), (gx, gy, H + 0.04), gr * 0.90, GOLD_DARK, n=10)
        m.rod(V(gx, gy, H + 0.04), V(gx, gy, H + gh * 0.52), gr * 0.38, GOLD_DARK)
        _cone((gx, gy), H + gh * 0.48, H + gh, gr * 0.58, gr * 1.18, GOLD_IMP, n=10)
        SP.disc((gx, gy, H + gh - 0.03), (gx, gy, H + gh + 0.02), gr * 1.25, GOLD_BRIGHT, n=10, ends=False)

    im, pivot = SP.draw(cell=(120, 120), pivot=(60, 88))

    # --- Hand pixel RETOUCH: neat ink writing lines on memorial scroll + gold & jade glints ---
    sx, sy = _project_px((-0.54, -0.02, H + 0.04), pivot)
    sx, sy = int(round(sx)), int(round(sy))
    # Three crisp tiny calligraphy columns on the parchment
    for dx, dy in ((-2, -1), (-2, 0), (0, -1), (0, 0), (0, 1), (2, 0), (2, 1)):
        _put(im, sx + dx, sy + dy, '1')
    # Gleaming gold specular glints on seal knob & both ritual goblet rims
    for pt in [(-0.02, 0.05, H + 0.34), (0.44, -0.18, H + 0.29), (0.60, 0.18, H + 0.36)]:
        gx, gy = _project_px(pt, pivot)
        _put(im, int(round(gx)), int(round(gy)), 'n')

    return SP.cast_shadow(im), pivot


# ----------------------------------------------------------------------------
# 3. ceremonial_ding — Monumental 3-legged bronze ceremonial cauldron (대형 청동 정)
# ----------------------------------------------------------------------------

def ceremonial_ding():
    """Monumental three-legged bronze ceremonial cauldron/incense burner (~1.2 x 1.2 small tiles,
    ~36x42px = ~1.5x larger & grander than incense 24x28px). Aged dark bronze with gold rim &
    taotie relief belt, three flared tripod legs, twin open-loop upright handles (쌍이), and a
    warm recessed ash bowl with glowing incense sticks ready for smoke attachment.
    Returns (im, pivot, bowl_offset) where bowl_offset = [dx, dy] from pivot to ash bowl center.
    """
    m.meshes = []

    # --- Three sturdy splayed tripod legs (all 3 clearly separated from SW camera) ---
    leg_angles = [-math.pi * 0.72, -math.pi * 0.25, math.pi * 0.22]
    for a in leg_angles:
        ca, sa = math.cos(a), math.sin(a)
        SP.disc((0.46 * ca, 0.46 * sa, 0.0), (0.46 * ca, 0.46 * sa, 0.08), 0.115, BRONZE_DARK, n=10)
        m.rod(V(0.45 * ca, 0.45 * sa, 0.07), V(0.39 * ca, 0.39 * sa, 0.34), 0.084, BRONZE_AGED)
        m.rod(V(0.39 * ca, 0.39 * sa, 0.34), V(0.35 * ca, 0.35 * sa, 0.62), 0.098, BRONZE_AGED)
        SP.disc((0.38 * ca, 0.38 * sa, 0.40), (0.38 * ca, 0.38 * sa, 0.47), 0.106, GOLD_IMP, n=10)

    # --- Monumental Cauldron Body (정신 鼎身) ---
    bowl_z = 1.14
    SP.bowl((0, 0, bowl_z), 0.56, 0.68, BRONZE_AGED, n=18)
    # Dark recessed belly shadow band + Imperial Gold taotie relief belt around upper belly
    SP.disc((0, 0, 0.80), (0, 0, 0.96), 0.575, BRONZE_DARK, n=18, ends=False)
    SP.disc((0, 0, 0.85), (0, 0, 0.93), 0.585, GOLD_IMP, n=18, ends=False)
    for i in range(8):
        a = i * math.tau / 8 + 0.2
        m.ell(V(0.58 * math.cos(a), 0.58 * math.sin(a), 0.89), [0.048, 0.048, 0.048], GOLD_BRIGHT)

    # Flared monumental Imperial Gold Rim (구연)
    SP.disc((0, 0, bowl_z - 0.05), (0, 0, bowl_z + 0.04), 0.60, GOLD_IMP, n=18, ends=False)
    SP.disc((0, 0, bowl_z + 0.02), (0, 0, bowl_z + 0.07), 0.61, GOLD_BRIGHT, n=18, ends=False)

    # --- Recessed Warm Ash Bowl Bed & Glowing Ceremonial Incense Core ---
    SP.disc((0, 0, bowl_z - 0.03), (0, 0, bowl_z + 0.01), 0.52, ASH_GREY, n=18)
    m.ell(V(0, 0, bowl_z + 0.03), [0.26, 0.26, 0.05], ASH_GREY)
    m.ell(V(0, 0, bowl_z + 0.06), [0.12, 0.12, 0.04], EMBER_GLOW)

    # --- Twin Upright Ceremonial Handles / Ears (쌍이 雙耳) with wider span for true open loops ---
    ear_dir = V(math.sqrt(0.5), math.sqrt(0.5), 0.0)
    for s in (-1, 1):
        base_in = ear_dir * (s * 0.45)
        base_out = ear_dir * (s * 0.68)
        m.rod(base_in + V(0, 0, bowl_z + 0.02), base_in + V(0, 0, bowl_z + 0.44), 0.040, BRONZE_AGED)
        m.rod(base_out + V(0, 0, bowl_z - 0.02), base_out + V(0, 0, bowl_z + 0.44), 0.044, BRONZE_AGED)
        m.rod(base_in + V(0, 0, bowl_z + 0.45), base_out + V(0, 0, bowl_z + 0.45), 0.048, GOLD_IMP)
        m.rod(base_out + V(0, 0, bowl_z - 0.02), ear_dir * (s * 0.54) + V(0, 0, bowl_z - 0.06), 0.042, GOLD_DARK)

    im, pivot = SP.draw(cell=(120, 120), pivot=(60, 92))

    # --- Hand pixel RETOUCH: open ear-loop cutouts, crisp 3 ceremonial incense sticks, gold glints ---
    # Punch a crisp 1x2 transparent window inside each upright ear loop so they read as true ring-ears!
    for s in (-1, 1):
        ex, ey = _project_px(ear_dir * (s * 0.57) + V(0, 0, bowl_z + 0.25), pivot)
        ex, ey = int(round(ex)), int(round(ey))
        _put(im, ex, ey, '.')
        _put(im, ex, ey - 1, '.')
        # Gold top specular pixel on each ear arch
        tx, ty = _project_px(ear_dir * (s * 0.56) + V(0, 0, bowl_z + 0.46), pivot)
        _put(im, int(round(tx)), int(round(ty)), 'n')

    # Crisp hand-drawn 3 tall red-and-gold ceremonial incense sticks rising cleanly from the ember core
    bx_f, by_f = _project_px((0.0, 0.0, bowl_z + 0.06), pivot)
    bx, by = int(round(bx_f)), int(round(by_f))
    for dx, stick_h in ((-3, 5), (0, 7), (3, 5)):
        for h_i in range(1, stick_h):
            _put(im, bx + dx, by - h_i, 'c' if h_i < stick_h - 1 else 'd')
        _put(im, bx + dx, by - stick_h, 'n')  # glowing tip!
    # Warm ember pixels at base of sticks
    for dx in (-2, -1, 0, 1, 2):
        _put(im, bx + dx, by, 'd' if abs(dx) == 2 else 'l')
    _put(im, bx, by - 1, 'm')

    # Gold specular glints along front rim
    for a in (-math.pi * 0.72, -math.pi * 0.40, -math.pi * 0.08):
        rx, ry = _project_px((0.58 * math.cos(a), 0.58 * math.sin(a), bowl_z + 0.05), pivot)
        _put(im, int(round(rx)), int(round(ry)), 'n')

    # Compute exact pixel offset from pivot to ash bowl center (where incense smoke rises)
    bowl_dx = int(round(bx_f - (pivot[0] - 1)))
    bowl_dy = int(round(by_f - (pivot[1] - 1)))

    return SP.cast_shadow(im), pivot, [bowl_dx, bowl_dy]


# ----------------------------------------------------------------------------
# 4. shu_great_banner — Tall outdoor Shu-Han '漢' ceremonial great banner
# ----------------------------------------------------------------------------

# Hand-crafted 11x12 pixel '漢' calligraphy grid (sharp at 1x and 2x zoom!)
HAN_CHAR_11X12 = [
    '.#...#.#...',
    '..#.#####..',
    '....#.#.#..',
    '.#..#####..',
    '#...#.#.#..',
    '....#####..',
    '..#...#....',
    '.#..#####..',
    '#..#######.',
    '......#....',
    '....#...#..',
    '...#.....#.',
]


def shu_great_banner():
    """Tall outdoor imperial Shu-Han ceremonial great banner (~3.05 units / ~68px tall).
    Stone pedestal socket, vermilion-lacquered flagpole, gilded spearhead finial with fuller
    crimson silk plume, gold-bordered crimson vertical silk banner facing camera cleanly with
    dynamic wind-swept streamers and a razor-sharp gold pixel-retouched '漢' character.
    """
    m.meshes = []
    sr = V(math.sqrt(0.5), math.sqrt(0.5), 0.0)
    sn = V(math.sqrt(0.5), -math.sqrt(0.5), 0.0)

    pole_h = 2.94

    # --- Weighted carved stone socket + gilded collar at base ---
    SP.disc((0, 0, 0.0), (0, 0, 0.16), 0.21, MARBLE_SHADE, n=10)
    SP.disc((0, 0, 0.16), (0, 0, 0.23), 0.16, MARBLE, n=10)
    SP.disc((0, 0, 0.23), (0, 0, 0.30), 0.095, GOLD_DARK, n=10)

    # --- Tall vermilion-lacquered flagpole ---
    m.rod(V(0, 0, 0.26), V(0, 0, pole_h), 0.042, LACQUER_VERM)
    for z in (1.05, 1.95):
        SP.disc((0, 0, z), (0, 0, z + 0.06), 0.056, GOLD_IMP, n=8)

    # --- Gilded Spearhead Finial + Fuller Crimson Silk Plume (창끝 모첨 + 홍영) ---
    m.ell(V(0, 0, pole_h + 0.01), [0.105, 0.105, 0.075], SILK_BRIGHT)
    m.ell(V(0, 0, pole_h - 0.06), [0.09, 0.09, 0.075], SILK_CRIMSON)
    _cone((0, 0), pole_h + 0.06, pole_h + 0.42, 0.072, 0.0, GOLD_BRIGHT, n=8)

    # --- Gilded Top Cross-Arm (횡목) carrying the vertical ceremonial banner ---
    bar_z = 2.74
    cloth_w = 0.88
    m.rod(V(0, 0, bar_z), sr * (cloth_w + 0.09) + V(0, 0, bar_z), 0.032, GOLD_IMP)
    m.ell(sr * (cloth_w + 0.11) + V(0, 0, bar_z), [0.058, 0.058, 0.058], GOLD_BRIGHT)
    m.rod(sr * (cloth_w + 0.08) + V(0, 0, bar_z), sr * (cloth_w + 0.13) + V(0, 0, bar_z - 0.24), 0.018, GOLD_IMP)
    m.ell(sr * (cloth_w + 0.13) + V(0, 0, bar_z - 0.28), [0.045, 0.045, 0.065], SILK_BRIGHT)

    # --- Main Vertical Crimson Silk Banner Cloth ---
    z_top, z_bot = 2.71, 1.24
    x_in, x_out = 0.05, cloth_w

    def cloth_quad(u0, u1, za, zb, wave_a, wave_b, color):
        p00 = sr * u0 + sn * wave_a + V(0, 0, za)
        p10 = sr * u1 + sn * wave_b + V(0, 0, za)
        p11 = sr * u1 + sn * wave_b + V(0, 0, zb)
        p01 = sr * u0 + sn * wave_a + V(0, 0, zb)
        m.poly([p00, p10, p11, p01], color)

    cloth_quad(x_in, x_out, z_bot, z_top, 0.0, 0.03, GOLD_IMP)
    pad_u, pad_z = 0.08, 0.10
    cloth_quad(x_in + pad_u, x_out - pad_u, z_bot + pad_z, z_top - pad_z, 0.03, 0.06, SILK_CRIMSON)

    # Flame-tooth gilded edge trim (화염문 기연) along the far outer edge
    for k in range(5):
        zt = z_top - 0.12 - k * 0.28
        p_a = sr * x_out + sn * 0.03 + V(0, 0, zt)
        p_b = sr * x_out + sn * 0.03 + V(0, 0, zt - 0.20)
        p_tip = sr * (x_out + 0.15) + sn * (0.06 + 0.03 * (k % 2)) + V(0, 0, zt - 0.10)
        m.poly([p_a, p_tip, p_b], GOLD_BRIGHT if k % 2 == 0 else SILK_BRIGHT)

    # Three billowing wind-swept bottom streamers (기미 유소) curving gracefully to the right
    for i, (u_mid, drop, sway) in enumerate(((0.19, 0.42, 0.12), (0.46, 0.54, 0.18), (0.73, 0.46, 0.22))):
        ua, ub = u_mid - 0.12, u_mid + 0.12
        um = u_mid + sway * 0.45
        p0 = sr * ua + sn * 0.02 + V(0, 0, z_bot + 0.03)
        p1 = sr * ub + sn * 0.02 + V(0, 0, z_bot + 0.03)
        pm0 = sr * (um - 0.07) + sn * 0.04 + V(0, 0, z_bot - drop * 0.48)
        pm1 = sr * (um + 0.07) + sn * 0.04 + V(0, 0, z_bot - drop * 0.48)
        ptip = sr * (u_mid + sway) + sn * 0.07 + V(0, 0, z_bot - drop)
        col = SILK_BRIGHT if i == 1 else SILK_CRIMSON
        m.poly([p0, p1, pm1, pm0], col)
        m.poly([pm0, pm1, ptip], col)
        # Gold tassel tip at each streamer end
        m.ell(ptip, [0.035, 0.035, 0.04], GOLD_BRIGHT)

    im, pivot = SP.draw(cell=(100, 140), pivot=(30, 122))

    # --- Hand pixel RETOUCH: crisp crimson panel + golden border + razor-sharp '漢' character ---
    tl_x, tl_y = _project_px(sr * (x_in + pad_u) + sn * 0.05 + V(0, 0, z_top - pad_z), pivot)
    br_x, br_y = _project_px(sr * (x_out - pad_u) + sn * 0.05 + V(0, 0, z_bot + pad_z), pivot)
    ix0, iy0 = int(round(tl_x)), int(round(tl_y))
    ix1, iy1 = int(round(br_x)), int(round(br_y))

    cx = (ix0 + ix1) // 2
    cy = (iy0 + iy1) // 2
    gx0 = cx - 5
    gy0 = cy - 6

    for y in range(gy0 - 2, gy0 + 14):
        for x in range(gx0 - 2, gx0 + 13):
            if y in (gy0 - 2, gy0 + 13) or x in (gx0 - 2, gx0 + 12):
                _put(im, x, y, 'l')
            else:
                # Subtle silk fabric highlight fold near left (lit) edge
                _put(im, x, y, 'd' if x == gx0 - 1 and (y - gy0) % 4 != 0 else 'c')
    for x in range(gx0 - 1, gx0 + 12):
        _put(im, x, gy0 - 1, 'b')
    for x, y in ((gx0 - 2, gy0 - 2), (gx0 + 12, gy0 - 2), (gx0 - 2, gy0 + 13), (gx0 + 12, gy0 + 13)):
        _put(im, x, y, 'm')

    # Drop-shadow ('b') then crisp imperial gold ('m'/'n') '漢'
    for dy, row in enumerate(HAN_CHAR_11X12):
        for dx, ch in enumerate(row):
            if ch == '#':
                _put(im, gx0 + dx + 1, gy0 + dy + 1, 'b')
    for dy, row in enumerate(HAN_CHAR_11X12):
        for dx, ch in enumerate(row):
            if ch == '#':
                key = 'n' if dy <= 2 or (dx <= 2 and dy <= 4) else 'm'
                _put(im, gx0 + dx, gy0 + dy, key)

    # Crisp bright glint on gilded spearhead tip + crimson plume highlight
    fx, fy = _project_px((0, 0, pole_h + 0.40), pivot)
    _put(im, int(round(fx)), int(round(fy)), '6')
    _put(im, int(round(fx)), int(round(fy)) + 1, 'n')

    return SP.cast_shadow(im), pivot


# ----------------------------------------------------------------------------
# Build, save, manifest, and 4x visual review sheet
# ----------------------------------------------------------------------------

def build_all():
    OUT_DIR.mkdir(parents=True, exist_ok=True)
    results = {}

    # 1. han_king_canopy
    im, pv = han_king_canopy()
    results['han_king_canopy'] = {'im': im, 'pivot': pv}

    # 2. altar_offering_table
    im, pv = altar_offering_table()
    results['altar_offering_table'] = {'im': im, 'pivot': pv}

    # 3. ceremonial_ding
    im, pv, bowl_at = ceremonial_ding()
    results['ceremonial_ding'] = {'im': im, 'pivot': pv, 'bowl_at': bowl_at}

    # 4. shu_great_banner
    im, pv = shu_great_banner()
    results['shu_great_banner'] = {'im': im, 'pivot': pv}

    sprites_manifest = {}
    for name, info in results.items():
        im = info['im']
        pv = info['pivot']
        png_path = OUT_DIR / f'{name}.png'
        im.save(png_path)
        entry = {
            'file': f'tiles/altar_props/{name}.png',
            'size': [im.width, im.height],
            'pivot': pv,
            'layer': 'standing',
        }
        if hasattr(im, 'shadow'):
            mask, mpv = im.shadow
            sh_path = OUT_DIR / f'{name}_shadow.png'
            mask.save(sh_path)
            entry['shadow_mask'] = {
                'file': f'tiles/altar_props/{name}_shadow.png',
                'pivot': mpv,
            }
        sprites_manifest[name] = entry
        print(f'{name}: size={im.size}, pivot={pv}, shadow={im.shadow[0].size if hasattr(im, "shadow") else None}')

    ding_at = results['ceremonial_ding']['bowl_at']
    manifest = {
        'note': 'Hanzhong King outdoor altar ceremonial props (Workstream B). Ready to merge into assets_candidate/tiles/tiles.json and ver5/assets/graphics/scene.json.',
        'sprites': sprites_manifest,
        'footprints': {
            'han_king_canopy': [-2.05, -0.55, 4.1, 1.1],
            'altar_offering_table': [-0.85, -0.5, 1.7, 1.0],
            'ceremonial_ding': [-0.6, -0.6, 1.2, 1.2],
        },
        'attachments': {
            'ceremonial_ding': [
                {
                    'anim': 'incense',
                    'at': ding_at,
                }
            ]
        },
        'ceremonial_ding_bowl_center_from_pivot': ding_at,
    }
    MANIFEST_PATH.write_text(json.dumps(manifest, ensure_ascii=False, indent=2) + '\n')
    print('Wrote manifest:', MANIFEST_PATH)
    return results, manifest


def _composite_shadow(canvas, im, ground_x, ground_y):
    """Draw a soft dark ground shadow matching the game's shadow_mask presentation."""
    if not hasattr(im, 'shadow'):
        return
    mask, (mpx, mpy) = im.shadow
    # Tint white mask to semi-transparent dark navy-black (alpha 95)
    alpha = mask.split()[3].point(lambda a: int(a * 95 / 255))
    sh = Image.new('RGBA', mask.size, (12, 16, 26, 255))
    sh.putalpha(alpha)
    canvas.alpha_composite(sh, (ground_x - mpx, ground_y - mpy))


def render_preview(results, manifest):
    """Create a 4x visual review sheet placing all 4 props beside a reference officer sprite
    (Hanzhong King Liu Bei + old screen_gold & incense for comparison), showing shadows,
    pivot markers, and a 1x strip for zoom readability inspection.
    """
    # Load reference sprites
    liubei_raw = Image.open(LIUBEI_REF).convert('RGBA')
    lb_box = liubei_raw.getbbox()
    liubei = liubei_raw.crop(lb_box)
    # Liu Bei feet pivot is near bottom-center of his body (excluding trailing robe right)
    lb_pv = [12, liubei.height - 2]

    old_screen = Image.open(CAND / 'tiles/screen_gold.png').convert('RGBA')
    old_incense = Image.open(CAND / 'tiles/incense.png').convert('RGBA')

    order = [
        ('Ref: Liu Bei\n(King, 38px)', liubei, lb_pv, None),
        ('han_king_canopy', results['han_king_canopy']['im'], results['han_king_canopy']['pivot'], None),
        ('altar_offering_table', results['altar_offering_table']['im'], results['altar_offering_table']['pivot'], None),
        ('ceremonial_ding', results['ceremonial_ding']['im'], results['ceremonial_ding']['pivot'],
         results['ceremonial_ding']['bowl_at']),
        ('shu_great_banner', results['shu_great_banner']['im'], results['shu_great_banner']['pivot'], None),
        ('Old: screen_gold', old_screen, [25, 44], None),
        ('Old: incense', old_incense, [12, 26], None),
    ]

    # Build 1x sprite strip on altar slate-stone ground with subtle tile grid
    pad_x = 18
    col_ws = [max(im.width + 24, 58) for _, im, _, _ in order]
    strip_w = sum(col_ws) + pad_x * 2
    ground_y = 84
    strip_h = 108

    # Top strip: Altar slate/carpet ground (actual scene background!)
    bg_altar = Image.new('RGBA', (strip_w, strip_h), (58, 66, 76, 255))
    d1 = ImageDraw.Draw(bg_altar)
    # Subtle isometric 32x16 grid lines on altar stone
    for gx in range(-strip_h * 2, strip_w + strip_h * 2, 32):
        d1.line([(gx, 0), (gx + strip_h * 2, strip_h)], fill=(48, 55, 64, 255))
        d1.line([(gx, 0), (gx - strip_h * 2, strip_h)], fill=(48, 55, 64, 255))
    # Subtle crimson runner carpet strip along the ground baseline
    d1.rectangle([0, ground_y - 10, strip_w, ground_y + 12], fill=(96, 22, 38, 255))
    d1.line([(0, ground_y - 10), (strip_w, ground_y - 10)], fill=(195, 140, 42, 255))
    d1.line([(0, ground_y + 12), (strip_w, ground_y + 12)], fill=(195, 140, 42, 255))

    # Draw shadows first, then sprites, then subtle pivot/attachment markers on a copy
    x_cursor = pad_x
    col_centers = []
    for (label, im, pv, attach), cw in zip(order, col_ws):
        cx = x_cursor + cw // 2
        col_centers.append((cx, label, im, pv, attach))
        _composite_shadow(bg_altar, im, cx, ground_y)
        x_cursor += cw

    for cx, label, im, pv, attach in col_centers:
        bg_altar.alpha_composite(im, (cx - pv[0], ground_y - pv[1]))

    # Second row: Neutral outdoor grass background + pivot/attachment debug crosshair
    bg_grass = Image.new('RGBA', (strip_w, strip_h), (88, 114, 72, 255))
    d2 = ImageDraw.Draw(bg_grass)
    for gx in range(-strip_h * 2, strip_w + strip_h * 2, 32):
        d2.line([(gx, 0), (gx + strip_h * 2, strip_h)], fill=(78, 102, 64, 255))
        d2.line([(gx, 0), (gx - strip_h * 2, strip_h)], fill=(78, 102, 64, 255))
    for cx, label, im, pv, attach in col_centers:
        _composite_shadow(bg_grass, im, cx, ground_y)
    for cx, label, im, pv, attach in col_centers:
        bg_grass.alpha_composite(im, (cx - pv[0], ground_y - pv[1]))
        # Cyan 1px dot at ground pivot
        d2.point((cx, ground_y), fill=(0, 255, 255, 255))
        if attach is not None:
            # Bright green crosshair at smoke attachment offset
            ax, ay = cx + attach[0], ground_y + attach[1]
            d2.line([(ax - 2, ay), (ax + 2, ay)], fill=(80, 255, 120, 255))
            d2.line([(ax, ay - 2), (ax, ay + 2)], fill=(80, 255, 120, 255))

    # Assemble final 4x visual review sheet with crisp header, labels, 4x altar view, 4x grass+pivot view, and 1x/2x strip
    sc = 4
    header_h = 56
    label_h = 44
    strip1x_h = strip_h + 36
    total_w = strip_w * sc
    total_h = header_h + strip_h * sc + label_h + strip_h * sc + strip1x_h + 24

    sheet = Image.new('RGBA', (total_w, total_h), (24, 26, 32, 255))
    draw = ImageDraw.Draw(sheet)
    try:
        font_title = ImageFont.truetype(S.FONT, 24)
        font_lbl = ImageFont.truetype(S.FONT, 16)
        font_small = ImageFont.truetype(S.FONT, 14)
    except Exception:
        font_title = font_lbl = font_small = ImageFont.load_default()

    draw.text((20, 14), 'Workstream B — Hanzhong King Outdoor Altar Ceremonial Props (4x Nearest Review + Scale Check)',
              fill=(245, 224, 155, 255), font=font_title)

    # Row 1: 4x on Altar Slate & Carpet
    y1 = header_h
    sheet.paste(bg_altar.resize((strip_w * sc, strip_h * sc), Image.NEAREST), (0, y1))

    # Labels bar between Row 1 and Row 2
    y_lbl = y1 + strip_h * sc
    for cx, label, im, pv, attach in col_centers:
        tx = cx * sc - 52
        name_line = label.replace('\n', ' ')
        meta = f'{im.width}x{im.height} pv={pv}'
        if attach is not None:
            meta += f' smoke={attach}'
        draw.text((max(8, tx), y_lbl + 4), name_line, fill=(255, 232, 160, 255), font=font_lbl)
        draw.text((max(8, tx), y_lbl + 23), meta, fill=(175, 195, 210, 255), font=font_small)

    # Row 2: 4x on Outdoor Grass (cyan dot = ground pivot, green + = smoke attachment)
    y2 = y_lbl + label_h
    sheet.paste(bg_grass.resize((strip_w * sc, strip_h * sc), Image.NEAREST), (0, y2))

    # Row 3: 1x native & 2x zoom side-by-side readability check (uncropped!)
    y3 = y2 + strip_h * sc + 12
    draw.text((20, y3), '1x Native Resolution (left) & 2x Game Zoom (right):', fill=(210, 220, 230, 255), font=font_small)
    bg_2x = bg_altar.resize((strip_w * 2, strip_h * 2), Image.NEAREST)
    x2_off = 20 + strip_w + 32
    need_h = y3 + 22 + bg_2x.height + 16
    if need_h > sheet.height:
        grown = Image.new('RGBA', (total_w, need_h), (24, 26, 32, 255))
        grown.paste(sheet, (0, 0))
        sheet = grown
    sheet.paste(bg_altar, (20, y3 + 22))
    sheet.paste(bg_2x, (x2_off, y3 + 22))

    PREVIEW_PATH.parent.mkdir(parents=True, exist_ok=True)
    sheet.save(PREVIEW_PATH)
    print('Wrote preview:', PREVIEW_PATH, sheet.size)


def main():
    results, manifest = build_all()
    render_preview(results, manifest)


if __name__ == '__main__':
    main()
