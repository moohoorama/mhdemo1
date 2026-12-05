"""종사 (clerk) and 상서 (minister): the civil administration / support line (구휼·독려).

Both wear a fixed jade-green outer garment (비취색 배자/조복) over the faction robe and carry a court tablet (笏, 홀)
so they read instantly apart from strategist/grand_strategist (charcoal + fan), orator/diplomat (ivory + envoy staff),
and sorcerer/mystic (Taoist robe + whisk/staff) even in dense multi-unit squads:

  종사 (clerk)    — winged low black official cap (사모), jade-green outer vest (배자) with white trim over the faction
                    robe, and a wooden tablet (목홀) held respectfully in both hands before the chest. Attack raises the
                    tablet and sends two horizontal blessing rings rising overhead.
  상서 (minister) — tall broad-topped court crown (조관) with jade/gold ridge and ribbons, long gold-trimmed jade-green
                    ceremonial surcoat with white cuffs over the faction robe, an ivory/jade tablet (옥홀) with gold trim
                    in the right hand, and a gold official seal (금인) in the left hand. Attack raises the tablet for a
                    three-ring rising blessing aura.

Tags: jade vest/surcoat & crown ridge (saddle key u v w) -> saddle (#4eb88a/#2b8a64/#17543c), tablet (grid3d.BUCKLER
keys A B C) -> themeB (wood for clerk, pale jade/ivory for minister), sash/shoes (leather) -> themeA, gold trim/seal
(k l m) -> themeC, cap/collar/cuffs -> iron1-3, hair 7 8 9 -> hair1-3, sleeves & under-robe -> faction.
"""
import numpy as np

import grid3d_mounted as M
from mounted_kits import grand_strategist as GS

G, U, A, B, Bl, Hd, R = M.G, M.U, M.A, M.B, M.Bl, M.Hd, M.R
m, V = U.m, U.V
looks = B.looks

ROBE, LIGHT_ROBE = U.BLUE, U.LIGHT_BLUE
GOLD, BROWN = U.GOLD, U.BROWN
TRIM = '#ede1bd'            # ramp 5566 -> iron1 (white lapel, cuffs)
TABLET = G.BUCKLER          # ramp ABCC -> themeB (drawn over head where in front)
TABLET_BACK = '#d7bc7d'     # ramp ABCC -> themeB (stays behind stamped head when raised/guarding)
JADE = '#a91e2c'            # saddle key (ramp uuvw -> saddle, colored jade green in unit YAML)
UP = V([0, 0, 1])
OUT = V([-.32, 0, 0])       # tips the held tablet slightly outward from the body
SHOULDER = V([-.4, 0, 1.42])


# ---- heads ---------------------------------------------------------------------------------
def clerk_cap(rows):
    """Low official cap (looks.CAP) with small side wings (사모) and hair keys recolored to 7/8 -> hair1-3."""
    rows = [list(r.translate(str.maketrans({'f': '8', 'g': '7'}))) for r in rows]
    if len(rows) > 3:
        r = rows[2]
        xs = [i for i, c in enumerate(r) if c != '.']
        if xs:
            if xs[0] >= 1:
                r[xs[0] - 1] = '1'
            if xs[-1] + 1 < len(r):
                r[xs[-1] + 1] = '1'
    return [''.join(r) for r in rows]


# Broad-topped Han court crown (조관/양관): wider flat top, jade ridge (v/w), gold bars (m/l), faction band (X/Y)
MINISTER_HAT = {
    'S': ['.00000000000.', '00mvwmmmwvm00', '0322mlllm2210', '.0322mml2210.',
          '.03222222110.', '..032222110..', '..032222110..', '.00YXXXXXX00.'],
    'SW': ['....000000000', '...0mvwmmwvm0', '...032mllm210', '...0322ml210.',
           '...032222110.', '...03222110..', '...03222110..', '..00YXXXXX00.'],
    'W': ['......0000000', '.....0mvwmvm0', '.....032ml210', '....03222210.',
          '....03222110.', '....0322110..', '....0322110..', '...00YXXXXX00'],
    'NW': ['....000000000', '...0mvwmmwvm0', '...032222210.', '...032222110.',
           '...032222110.', '...03222110..', '...03222110..', '..00YXXXXX00.'],
    'N': ['.00000000000.', '00mvwmmmwvm00', '0322222222210', '.03222222110.',
          '.03222222110.', '..032222110..', '..032222110..', '.00YXXXXXX00.'],
}
MINISTER_RIBBONS = {'S': ((), 0, 0), 'SW': ((12,), 9, 15), 'W': ((12,), 9, 15), 'NW': ((8, 10), 9, 16), 'N': ((4, 8), 9, 16)}


def minister_crown(d):
    hair = [r.translate(str.maketrans({'f': '8', 'g': '7'})) for r in looks.CAP[d][4:]]
    rows = MINISTER_HAT[d] + hair
    cols, y0, y1 = MINISTER_RIBBONS[d]
    rows += ['.' * 13] * max(0, y1 + 1 - len(rows))
    g = [list(r) for r in rows]
    for x in cols:
        for y in range(y0, y1 + 1):
            g[y][x] = 'l' if y == y1 else 'u'  # jade ribbons with gold tips
    return [''.join(r) for r in g]


CLERK_HEADS = Hd.heads({d: clerk_cap(r) for d, r in looks.CAP.items()})
MINISTER_HEADS = Hd.heads({d: minister_crown(d) for d in MINISTER_HAT}, crest=4)


# ---- body ornaments & props ----------------------------------------------------------------
def obox(c, x, y, z, color):
    pts = [c + (sx*x + sy*y + sz*z)/2 for sx in (-1, 1) for sy in (-1, 1) for sz in (-1, 1)]
    for ids in [[0, 1, 3, 2], [4, 6, 7, 5], [0, 4, 5, 1], [2, 3, 7, 6], [0, 2, 6, 4], [1, 5, 7, 3]]:
        m.poly([pts[i] for i in ids], color)


def dress_clerk(p):
    """Faction robe layered under a jade-green outer vest (배자) with white lapel trim."""
    _, head = U.soldier(p, 'clerk', weapon=False)
    T = U.transform(p)
    GS.draw_vest(T, JADE, TRIM, long_vest=False)
    m.box(T([0, 0, .99]), [.88, .66, .10], BROWN)
    return T, head


def dress_minister(p):
    """Faction court robe under a long gold-trimmed jade-green ceremonial surcoat with white cuffs."""
    _, head = U.soldier(p, 'minister', weapon=False)
    T = U.transform(p)
    GS.draw_vest(T, JADE, GOLD, long_vest=True)
    m.box(T([0, 0, .99]), [.90, .68, .12], GOLD)
    for i in range(2):
        el, ha = V(T(p['elbows'][i])), V(T(p['hands'][i]))
        d = A.unit(ha - el)
        m.rod(ha - d*.12, ha - d*.02, .185, TRIM)
    return T, head


def tablet_at(length, width, gold_trim):
    """Draw a flat court tablet (홀) along d from the hand, facing the camera so it never renders edge-on."""
    def prop(hand, d, color):
        side = U.facing(d)
        thick = np.cross(d, side)
        thick = thick / (np.linalg.norm(thick) + 1e-9)
        base = hand - d*.08
        top = hand + d*length
        c = (base + top) / 2
        obox(c, side*width, thick*.065, d*(length + .08), color)
        if gold_trim:
            obox(base + d*.04, side*(width + .02), thick*.08, d*.09, GOLD)
            obox(top - d*.03, side*(width + .02), thick*.08, d*.09, GOLD)
        else:
            obox(base + d*.03, side*(width + .01), thick*.075, d*.07, GOLD)
        return top
    return prop


def seal_box(T, hand):
    """Gold official seal (금인) with a jade tassel held in the minister's left hand."""
    c = V(hand) + V([.04, -.06, .06])
    m.box(T(c), [.16, .16, .14], GOLD)
    m.ell(T(c + V([0, 0, .09])), [.06, .06, .06], GOLD)
    m.rod(T(c + V([0, -.04, -.07])), T(c + V([0, -.04, -.24])), .04, JADE)


# Attack: bring tablet to chest (0), raise aloft (1), project rising blessing rings (2), hold/fade (3)
ATTACK = [dict(hand=[-.24, -.46, 1.28], dir=[0, -.15, 1], lean=.04),
          dict(hand=[-.28, -.32, 1.72], dir=[-.05, .05, 1], lean=-.04, crouch=.18, bob=-.02),
          dict(hand=[-.24, -.72, 1.56], dir=[0, -.32, 1], lean=.14, lunge=.4, bob=-.03),
          dict(hand=[-.26, -.64, 1.48], dir=[0, -.25, 1], lean=.08, lunge=.28, bob=-.01)]


def build(dress, prop, rings, with_seal=False, two_handed_idle=False):
    def holding(p, block=False):
        if two_handed_idle and not block and not p.get('seated') and p.get('row', 0) == 0:
            p['hands'] = [[-.14, -.44, 1.12], [.14, -.44, 1.12]]
            p['elbows'] = [[-.44, -.16, 1.06], [.44, -.16, 1.06]]
        T, head = dress(p)
        if with_seal:
            seal_box(T, p['hands'][1])
        hand = T(p['hands'][0])
        if block:
            prop(hand, A.unit(V(p['blade'])), TABLET_BACK)
        elif p.get('seated'):
            prop(hand, A.unit(V([-.25, -.5, .75])), TABLET)
        elif two_handed_idle and p.get('row', 0) == 0:
            mid = (V(p['hands'][0]) + V(p['hands'][1])) / 2 + V([0, -.04, -.04])
            prop(T(mid), A.unit(V([0, -.12, 1.0])), TABLET)
        else:
            prop(hand, A.unit(V([-.15, -.25, 1.0]) + OUT), TABLET)
        return head

    def casting(f):
        k = ATTACK[f]
        p = U.pose(0, 0)
        p['row'] = U.ATTACK
        p['lean'], p['bob'] = k['lean'], k.get('bob', 0)
        A.stance(p, k)
        p['hands'][0] = list(k['hand'])
        p['elbows'][0] = ((SHOULDER + V(k['hand']))/2 + [-.16, .06, -.08]).tolist()
        T, head = dress(p)
        if with_seal:
            seal_box(T, p['hands'][1])
        d = A.unit(V(k['dir']))
        tip = prop(T(k['hand']), d, TABLET_BACK if f < 2 else TABLET)
        effects = []
        if f >= 2:
            for idx, (dz, r) in enumerate(rings):
                lift = dz + (.16 if f == 3 else 0.)
                scale = 1.18 if f == 3 else 1.0
                effects.append(dict(kind='ring', center=tip + UP*lift, axis=UP, radius=r*scale,
                                    alpha=.95 if f == 2 else .48, layer='over'))
        return U.result(m.meshes, head, U.ATTACK, f, effects)

    def unit(row, f, style=None):
        if row == B.BLOCK:
            k = Bl.SWORD[Bl.SELECTED]['frames'][f]
            head = holding(Bl.foot_pose(dict(k, hand=list(V(k['hand']) + [0, -.08, -.22]))), block=True)
            return Bl.displace(U.result(m.meshes, head, 0, f), k.get('sway', 0), k.get('back', 0))
        if row == U.ATTACK:
            return casting(f)
        p = U.hit_pose(f, U.pose(0, 0)) if row == U.HIT else U.pose(row, f)
        p['row'] = row
        head = holding(p)
        return U.result(m.meshes, head, row, f)
    return unit


def setup():
    R.add_ramps({TABLET: 'ABCC', TABLET_BACK: 'ABCC', TRIM: '5566'})
    M.KEY2TAG.update({'7': 'g', '8': 'h', '9': 'i'})
    U.WEAPON_COLORS.add(TABLET)


def make_clerk():
    U.KITS['clerk'] = dict(GS.KIT, tabard=JADE)
    setup()
    return build(dress_clerk, tablet_at(.58, .22, gold_trim=False), [(.04, .34), (.26, .52)],
                 with_seal=False, two_handed_idle=True), CLERK_HEADS


def make_minister():
    U.KITS['minister'] = dict(GS.KIT, tabard=JADE)
    setup()
    return build(dress_minister, tablet_at(.68, .23, gold_trim=True), [(.02, .32), (.24, .54), (.46, .70)],
                 with_seal=True, two_handed_idle=False), MINISTER_HEADS


M.register('clerk', make_clerk)
M.register('minister', make_minister)
