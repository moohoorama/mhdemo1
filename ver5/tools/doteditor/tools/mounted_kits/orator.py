"""세객 (orator) and 종횡가 (diplomat): the envoys' line, who sway the enemy with words.

Visual identity apart from the strategist (dark charcoal vest/cape + fan), clerk/minister (jade vest/surcoat + tablet),
and sorcerer/mystic (Taoist robe + whisk/staff):

  vest   — bright ivory outer vest (세객) / long ivory ceremonial surcoat (종횡가) over the faction robe, cinched with
           a crimson sash (and gold clasp for 종횡가), leaving faction sleeves and lower hem visible.
  head   — 세객: white cloth 복건 (幅巾) wrapped over the topknot; 종횡가: black official cap (looks.CAP) with a gold pin.
  props  — a Han envoy's tasseled staff (부절, 符節) in the right hand (short 2-tassel for 세객, tall 3-tassel with gold
           finial for 종횡가) and a sealed silk letter (서신) in the left hand.
  attack — sweeping the envoy staff forward sends out rings of voice (two then one for 세객, three then one for 종횡가).

Tags: ivory vest/surcoat & letter (horse coat key) -> horseSkin (#f5ecd8/#d8cbb0/#9b8d72), crimson sash/tassels/cord
(saddle red key) -> saddle, gold finial/clasp/pin -> themeC, staff shaft (leather) -> themeA, white tassels & 복건 ->
iron1-3, hair 7 8 9 -> hair1-3, sleeves & under-robe -> faction.
"""
import numpy as np

import grid3d_mounted as M
from mounted_kits import grand_strategist as GS, staff_officer as SO

G, U, A, B, Bl, Hd, R = M.G, M.U, M.A, M.B, M.Bl, M.Hd, M.R
m, V = U.m, U.V
looks = B.looks

STAFF = U.BROWN            # themeA (wooden staff shaft)
CORD = '#a91e2c'           # saddle key (crimson sash, tassels, red wax)
TRIM = '#ede1bd'           # iron1 (white tassels)
SILK = M.COAT[0]           # horseSkin (bright ivory vest/surcoat & silk letter)
GOLD = U.GOLD              # themeC


# ---- heads ---------------------------------------------------------------------------------
def bokgeon(rows):
    """The topknot head with the bun and its band wrapped in white cloth (light 5, shade 4, fold 3), the band's loose
    tails kept as the cloth's ends hanging behind; the hair below the band stays hair (7/8/9)."""
    band = [y for y, r in enumerate(rows) if any(c in 'mlk' for c in r)]
    last = max(band)
    cloth = {'f': '4', 'g': '5', 'm': '5', 'l': '4', 'k': '3'}
    hair = {'f': '8', 'g': '7'}
    return [''.join((cloth if y <= last else hair).get(c, c) for c in r) for y, r in enumerate(rows)]


def pinned(rows):
    """The official cap with a gold pin (gold keys m over l -> themeC) in the middle of its crown."""
    rows = [list(r) for r in rows]
    xs = [x for x, c in enumerate(rows[1]) if c not in '.0']
    if xs:
        mid = xs[len(xs)//2]
        rows[1][mid], rows[2][mid] = 'm', 'l'
    return [''.join(r) for r in rows]


ORATOR_HEADS = Hd.heads({d: bokgeon(r) for d, r in Hd.TOPKNOT.items()})
DIPLOMAT_HEADS = Hd.heads({d: pinned(r) for d, r in looks.CAP.items()})


# ---- props ---------------------------------------------------------------------------------
def envoy_staff(length, grip, tassels, gold_top=False):
    """Han envoy tasseled staff (부절) held along d from the hand; returns its top tip."""
    def prop(hand, d, grip_override=None):
        g = grip if grip_override is None else grip_override
        d = A.unit(d)
        foot, top = hand - d*g, hand + d*(length - g)
        m.rod(foot, top, .055, STAFF)
        m.ell(top + d*(.04 if gold_top else .03), [.09 if gold_top else .075]*3, GOLD)
        for t, col in tassels:
            p = top - d*t
            m.ell(p, [.13, .13, .08], col)
            m.rod(p, p + V([0, 0, -.16]), .075, col)
        return top
    return prop


def letter(T, hand, wax):
    """The letter in the left hand: a short thick roll of silk standing upright, crimson cord & wax/gold seal."""
    c = V(hand) + V([.03, -.06, .1])
    m.rod(T(c - V([0, 0, .2])), T(c + V([0, 0, .26])), .095, SILK)
    m.rod(T(c + V([0, 0, .01])), T(c + V([0, 0, .06])), .103, CORD)
    m.ell(T(c + V([.09, -.05, .035])), [.06]*3, wax)


def dress_orator(p):
    _, head = U.soldier(p, 'orator', weapon=False)
    T = U.transform(p)
    GS.draw_vest(T, SILK, CORD, long_vest=False)
    m.box(T([0, 0, .98]), [.88, .66, .11], CORD)
    return T, head


def dress_diplomat(p):
    _, head = U.soldier(p, 'diplomat', weapon=False)
    T = U.transform(p)
    GS.draw_vest(T, SILK, GOLD, long_vest=True)
    m.box(T([0, 0, .99]), [.90, .68, .12], CORD)
    m.box(T([0, -.36, .99]), [.22, .07, .14], GOLD)
    return T, head


# Staff-tuned attack poses: keeps the tall envoy staff & voice rings inside the 56x46 cell in all 8 directions
STAFF_ATTACK = [
    dict(hand=[-.45, -.38, 1.24], dir=[-.10, -.15, 1.0], lean=.02),
    dict(hand=[-.44, -.26, 1.40], dir=[-.06, .04, 1.0], lean=-.03, crouch=.18, bob=-.02),
    dict(hand=[-.36, -.54, 1.26], dir=[0, -.58, .80], lean=.14, lunge=.4, bob=-.03),
    dict(hand=[-.38, -.48, 1.22], dir=[0, -.46, .88], lean=.09, lunge=.28, bob=-.01),
]


# ---- unit ----------------------------------------------------------------------------------
def build(dress, prop, wax, rings, idle_hand, idle_elbow, idle_dir):
    def holding(p, block=False):
        if not block and not p.get('seated') and p.get('row', 0) in (0, 1):
            p['hands'][0] = list(idle_hand)
            p['elbows'][0] = list(idle_elbow)
        T, head = dress(p)
        letter(T, p['hands'][1], wax)
        hand = T(p['hands'][0])
        if block:
            prop(hand, A.unit(V(p['blade'])), grip_override=.65)
        elif p.get('seated'):
            prop(hand, A.unit(V([-.25, -.4, .85])), grip_override=.45)
        else:
            prop(hand, A.unit(V(idle_dir)))
        return head

    def casting(f):
        k = STAFF_ATTACK[f]
        p = U.pose(0, 0)
        p['row'] = U.ATTACK
        p['lean'], p['bob'] = k['lean'], k.get('bob', 0)
        A.stance(p, k)
        p['hands'][0] = list(k['hand'])
        p['elbows'][0] = ((GS.SHOULDER + V(k['hand']))/2 + [-.16, .06, -.08]).tolist()
        T, head = dress(p)
        letter(T, p['hands'][1], wax)
        d = A.unit(V(k['dir']))
        tip = prop(T(k['hand']), d, grip_override=1.05 if len(rings) == 3 else .60)
        effects = []
        if f >= 2:
            t = U.VIEW['t']
            axis = A.unit(V(t)) if t is not None else A.unit(V([0, -1, 0]))
            for r in (rings if f == 2 else rings[-1:]):
                effects.append(dict(kind='ring', center=tip - d*.12, axis=axis, radius=r if f == 2 else r*1.18,
                                    alpha=1 if f == 2 else .5, layer='over'))
        return U.result(m.meshes, head, U.ATTACK, f, effects)

    def unit(row, f, style=None):
        if row == B.BLOCK:
            k = Bl.SWORD[Bl.SELECTED]['frames'][f]
            head = holding(Bl.foot_pose(dict(k, hand=list(V(k['hand']) + [0, -.08, -.24]))), block=True)
            return Bl.displace(U.result(m.meshes, head, 0, f), k.get('sway', 0), k.get('back', 0))
        if row == U.ATTACK:
            return casting(f)
        p = U.hit_pose(f, U.pose(0, 0)) if row == U.HIT else U.pose(row, f)
        p['row'] = row
        head = holding(p)
        return U.result(m.meshes, head, row, f)
    return unit


def setup():
    R.add_ramps({TRIM: '5566'})
    M.KEY2TAG.update({'7': 'g', '8': 'h', '9': 'i'})
    U.WEAPON_COLORS.update({STAFF, CORD, TRIM, GOLD})


def make_orator():
    U.KITS['orator'] = dict(GS.KIT, tabard=SILK)
    setup()
    staff = envoy_staff(length=1.65, grip=.55, tassels=[(.16, CORD), (.42, TRIM)], gold_top=False)
    return build(dress_orator, staff, CORD, (.24, .42),
                 [-.52, -.34, 1.16], [-.58, -.06, 1.04], [-.18, -.15, 1.0]), ORATOR_HEADS


def make_diplomat():
    U.KITS['diplomat'] = dict(GS.KIT, tabard=SILK)
    setup()
    staff = envoy_staff(length=2.35, grip=1.00, tassels=[(.16, CORD), (.42, TRIM), (.68, CORD)], gold_top=True)
    return build(dress_diplomat, staff, GOLD, (.20, .34, .48),
                 [-.58, -.32, 1.20], [-.62, -.05, 1.04], [-.12, -.1, 1.0]), DIPLOMAT_HEADS


M.register('orator', make_orator)
M.register('diplomat', make_diplomat)
