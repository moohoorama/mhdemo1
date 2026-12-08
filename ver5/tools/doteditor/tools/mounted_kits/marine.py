"""수군 (marine): Wu enemy-only elite naval infantry (Candidate 4 — 청린 정예수군).

Lacquered teal scale cuirass and helm with bronze/gold trim, Wu faction pauldrons,
short cloak, helm plume, and round shield center, dark navy sleeves, and a broad
curved naval cutlass (만도/환수도) with bronze ring pommel.

Tag mapping (all non-faction colors set via `grid.py colors marine ...`):
  iron    -> curved cutlass blade (edge iron1, body iron2, spine iron3)
  faction -> helm plume, pauldrons, short back cloak, lower tunic, shield center
  themeA  -> lacquered teal scale armor (helm dome, cuirass, tassets, greaves, gauntlets, shield ring)
  themeB  -> warm bronze/gold trim (helm browband, pauldron caps, belt, shield rim/boss, boots, sword hilt/guard)
  themeC  -> deep navy undercloth (upper sleeves)
  hair    -> mouth interior on hurt/tired expressions
"""
import numpy as np

import grid3d_mounted as M

G, U, A, B, Bl, Hd, R = M.G, M.U, M.A, M.B, M.Bl, M.Hd, M.R
m, V = U.m, U.V

# Custom material hexes & private render keys (avoid colliding with render.py / grid3d_mounted.py keys)
TEAL = '#1f546b'       # keys ! @ # $ -> themeA (o, n, m)
NAVY = '#203252'       # keys % ~ & * -> themeC (u, t, s)
BRONZE = '#b07e22'     # keys { } : ; -> themeB (r, q, p)
BLADE_MID = '#9fb0bd'  # 3 4 4 5 -> iron
BLADE_SPINE = '#5a6470'  # 2 2 2 3 -> iron3
BLADE_EDGE = '#e5f4ff'   # 5 6 6 6 -> iron1

EXTRA_COLORS = {
    '!': (0x18, 0x43, 0x57), '@': (0x24, 0x60, 0x78), '#': (0x34, 0x7f, 0x99), '$': (0x62, 0xb0, 0xc7),
    '%': (0x18, 0x26, 0x3d), '~': (0x22, 0x36, 0x56), '&': (0x2e, 0x47, 0x6e), '*': (0x4f, 0x72, 0x9e),
    '{': (0x8a, 0x5e, 0x18), '}': (0xb8, 0x85, 0x24), ':': (0xd9, 0xa5, 0x2c), ';': (0xf5, 0xd0, 0x62),
}
RAMPS = {
    TEAL: '!@#$',
    NAVY: '%~&*',
    BRONZE: '{}:;',
    BLADE_MID: '3445',
    BLADE_SPINE: '2223',
    BLADE_EDGE: '5666',
}
# Render key -> dot editor tag char (themeA m/n/o, themeB p/q/r, themeC s/t/u, hair h)
TAG_OVERRIDES = {
    '!': 'o', '@': 'n', '#': 'n', '$': 'm',
    '%': 'u', '~': 't', '&': 't', '*': 's',
    '{': 'r', '}': 'q', ':': 'q', ';': 'p',
    M.MOUTH: 'h',  # themeB is bronze/gold, so hurt/tired mouth uses dark hair2
}

KIT = dict(cloth=U.BLUE, tabard=BRONZE, guard=TEAL, shoulder=U.BLUE, arms=NAVY, shield=False, weapon='marine_cutlass')

# 5-direction 2D lacquered teal-and-bronze naval helm with faction plume (SE/E/NE mirror SW/W/NW).
# Follows Hd.IRON geometry exactly so expressions (hurt/tired) and head proportions match heavy_infantry.
g = Hd.grid
HELM = {
    'SW': g('.......0Z0...', '......0ZY0...', '....000YW000.',
            '...0@#$$#@!0.', '..0@#$$##@!0.', '.0{}:;;:{@!0.',
            '.0iiiiiii0!0.', '.0j0jj0ji0!0.', '.0j0jj0ji0!0.',
            '..0jjjjii0!0.', '...0iii00!0..', '....000000...'),
    'S':  g('.....0Z0.....', '.....0Y0.....', '...000W000...',
            '..0@#$$#@!0..', '.0@#$$##@!0..', '.0{}:;;:{@!0.',
            '.0iiiiiiiii0.', '0!jj0jjj0jj!0', '0!jj0jjj0jj!0',
            '0!jjjjjjjii!0', '.0!0iiiii0!0.', '....00000....'),
    'W':  g('.......0Z0...', '......0ZY0...', '....000YW000.',
            '...0@#$$#@!0.', '..0@#$$##@!0.', '0{}:;;:{@@!0.',
            '.0iiiiii0@!0.', '.0j0jjji0@!0.', '0jj0jjji0@!0.',
            '.0jjjjii0@!0.', '..0iiii0!0...', '...00000.....'),
    'NW': g('......0Z0....', '.....0YZ0....', '....000YW000.',
            '...0@#$$#@!0.', '..0@#$$##@!0.', '.0{}:;;:{@!0.',
            '.0i0@####@!0.', '.0j0@####@!0.', '.0i0@@###@!0.',
            '..00@@@@@@!0.', '...0!!!!!!!0.', '....0000000..'),
    'N':  g('.....0Z0.....', '.....0Y0.....', '...000W000...',
            '..0@#$$#@!0..', '.0@#$$##@!0..', '.0{}:;;:{@!0.',
            '.0@#####@@!0.', '.0@@####@@!0.', '.0@@@@@@@@!0.',
            '.0!@@@@@@!!0.', '..0!!!!!!!0..', '...0000000...'),
}


def curved_cutlass(p, T):
    """Curved naval sabre (만도/환수도): broad curved steel blade with bronze ring pommel & guard."""
    hand, d, _ = U.grip(p, T)
    side = U.facing(d)
    side = side - d * np.dot(side, d)
    ln = np.linalg.norm(side)
    side = side / ln if ln > 1e-6 else V([1, 0, 0])
    m.rod(hand - d * .22, hand + d * .08, .05, BRONZE)
    m.ell(hand - d * .26, [.08, .08, .08], BRONZE)
    m.ell(hand + d * .11, [.13, .13, .055], BRONZE)
    b = hand + d * .14
    L = 0.90
    pt = lambda t, s: b + d * L * t + side * s  # noqa: E731
    edge = [(0.0, .09), (.35, .15), (.68, .22), (.88, .19), (1.0, .05)]
    spine = [(0.0, -.06), (.45, -.05), (.78, -.01), (1.0, .05)]
    inner = [(t, w - .07) for t, w in edge[:-1]] + [(.96, .02)]
    m.poly([pt(0, -.02), pt(.94, .01)] + [pt(t, w) for t, w in reversed(inner)], BLADE_MID)
    for (t0, w0), (t1, w1), (u0, v0), (u1, v1) in zip(edge, edge[1:], inner, inner[1:]):
        m.poly([pt(u0, v0), pt(t0, w0), pt(t1, w1), pt(u1, v1)], BLADE_EDGE)
    m.poly([pt(t, w) for t, w in spine] + [pt(.94, .01), pt(0, -.02)], BLADE_SPINE)


def naval_round_shield(p, T):
    """청린 수군 둥근 방패: bronze rim, lacquered teal ring, faction center, bronze boss."""
    c = T(p['hands'][1]) + V([0.04, -.11, .03])
    m.ell(c + V([0, .03, 0]), [.35, .07, .41], BRONZE)
    m.ell(c, [.29, .08, .34], TEAL)
    m.ell(c + V([0, -.05, 0]), [.18, .07, .21], U.BLUE)
    m.ell(c + V([0, -.08, 0]), [.09, .055, .10], BRONZE)


def marine_body(p, weapon=True):
    """Build the lacquered-scale elite marine body (Candidate 4) for any pose p."""
    m.meshes = []
    T = U.transform(p)
    for i in range(2):
        hip = T([(-.24 if i == 0 else .24), 0, .77])
        knee, foot = V(p['knees'][i]), V(p['feet'][i])
        m.rod(hip, knee, .16, U.BLUE)
        m.rod(knee, foot, .13, TEAL)
        m.ell(foot + [0, -.035, 0], [.135, .20, .105], BRONZE)
    # Torso: faction lower tunic + lacquered teal cuirass + bronze belt & teal tassets
    m.ell(T([0, 0, .92]), [.43, .27, .31], U.BLUE)
    m.ell(T([0, 0, 1.26]), [.41, .28, .38], TEAL)
    m.ell(T([0, -.04, 1.26]), [.36, .27, .28], TEAL)
    m.box(T([0, -.04, .97]), [.78, .55, .11], BRONZE)
    for x in (-.17, 0, .17):
        m.box(T([x, -.29, .76]), [.14, .05, .34], TEAL)
    # Short faction naval cloak on back
    for z, w, y, h in [(1.46, .78, .28, .22), (1.20, .82, .31, .28), (.92, .86, .34, .28)]:
        m.box(T([0, y, z]), [w, .07, h], U.BLUE)
    # Neck & arms: faction pauldrons with bronze caps, navy upper sleeves, teal vambraces
    m.rod(T([0, 0, 1.48]), T([0, 0, 1.68]), .14, U.SKIN)
    for i in range(2):
        sh = T([(-.4 if i == 0 else .4), 0, 1.42])
        el, ha = T(p['elbows'][i]), T(p['hands'][i])
        m.ell(sh, [.21, .23, .19], U.BLUE)
        m.ell(sh + V([0, 0, .08]), [.19, .20, .09], BRONZE)
        m.rod(sh, el, .14, NAVY)
        m.rod(el, ha, .12, TEAL)
        m.ell(ha, [.125] * 3, U.SKIN)
    if weapon:
        curved_cutlass(p, T)
    naval_round_shield(p, T)
    return list(m.meshes), T(U.HEAD)


def make():
    R.COLOR.update(EXTRA_COLORS)
    U.RAMPS.update(RAMPS)
    R.add_ramps(RAMPS)
    U.WEAPON_COLORS.update({BLADE_MID, BLADE_SPINE, BLADE_EDGE, BRONZE})
    U.KITS['marine'] = KIT
    U.WEAPON_DRAW['marine_cutlass'] = curved_cutlass
    U.WEAPONS['marine_cutlass'] = U.WEAPONS['sword']
    A.SELECTED['marine'] = A.SELECTED['infantry']

    orig_soldier = U.soldier

    def dressed(p, k, weapon=True):
        if k == 'marine':
            return marine_body(p, weapon=weapon)
        return orig_soldier(p, k, weapon)

    U.soldier = dressed
    foot = U.foot_unit('marine')
    block = Bl.foot('marine')

    def build(row, f, style=None):
        if row == B.BLOCK:
            return block(f, Bl.SELECTED)
        if row == 0:  # idle: clean outward sword angle so blade never covers the face
            p = U.pose(0, f)
            p['hands'] = [[-.64, -.12, 1.04], [.48, -.28, 1.02]]
            p['elbows'] = [[-.58, .06, 1.25], [.50, -.04, 1.24]]
            p['blade'] = [-.24, -.12, .96]
            faces, head = marine_body(p, weapon=True)
            return U.result(faces, head, row, f)
        return foot(row, f, style=style) if style else foot(row, f)

    head_set = Hd.heads(HELM)
    head_set['tags'] = TAG_OVERRIDES
    return build, head_set


M.register('marine', make)
