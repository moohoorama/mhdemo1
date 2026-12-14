#!/usr/bin/env python3
"""3D cel-shaded render -> tag grid working copy (heroes/<id>/grid), for class sprites derived from an existing sheet.

  python3 grid3d.py <id> [--kit heavy|guards|light|pike|bandit] [--base heavy_infantry] [--anims idle,walk,...] [--dirs S,SW,...]
  python3 grid3d.py liubei_guards --kit guards --hero liubei --base liubei   # a hero in a class: HERO_CLOTHES, head from --base

Pipeline (tools/unit3d does the rendering, this file only converts):
  1. render every frame of the unit with the 3D body kit in KITS (no head),
  2. map the renderer's palette keys to the dot tags (KEY2TAG; the keys are unique per material),
  3. paste the head box (12 rows, found by the plume pattern) and the attack/hit effect pixels
     verbatim from the base sheet's grid (`grid.py export <base>` first),
  4. apply the hand-checked FIXES (frames where the 3D pose has no readable blade).
Needs `grid.py new <base> <id> <name>` and `grid.py export <id>` first; writes grid files only, never the yaml
(run `grid.py import <id>` afterwards). Grid files for other frames are left alone.
"""
import argparse
import numpy as np
import re
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
REPO = HERE.parents[3]
sys.path.insert(0, str(REPO / 'tools/unit3d'))
import base_model as m  # noqa: E402
import units as U  # noqa: E402
import attacks as A  # noqa: E402
import blocks as Bl  # noqa: E402
import heads as Hd  # noqa: E402
import build as B  # noqa: E402

V = m.V
LEATHER = U.BROWN
BUCKLER = '#d7bc7c'  # light wood; its ramp keys A B C map to themeB
U.RAMPS[BUCKLER] = 'ABCC'
IVORY = '#d3c8a9'  # 유비's robe: its ramp keys } | map to themeB2/3 (the robe tags of his sheet)
U.RAMPS[IVORY] = '}}||'
B.R.COLOR.update({'}': (211, 200, 168), '|': (148, 136, 102)})
B.R.add_ramps(U.RAMPS)
W, H = 56, 46  # the base sheets' cell
PAD = {'pike': 12}  # kit -> columns added on each side of the cell (the couched spear reaches past the 56 columns)
EXTRA_ROWS = {'pike': 8}  # kit -> rows added below the cell (the spear lying toward the camera when exhausted, thrusting toward it)
UP_ROWS = {'pike': 2}  # kit -> rows added above the cell (the spear thrust away from the camera); the pivot row moves down by this
EFFECT = set('EFG123456')
# renderer palette key -> grid tag (iron a b c, skin d e, faction j k l, themeA m n o, themeC s t u, outline #).
# Each material uses its own keys, so the mapping is exact; unknown keys abort the run.
KEY2TAG = {'0': '#', '1': 'c', '2': 'c', '3': 'b', '4': 'b', '5': 'a', '6': 'a', 'i': 'd', 'j': 'e',
           'f': 'o', 'g': 'n', 'h': 'm', 'k': 'u', 'l': 't', 'm': 's', 'W': 'l', 'X': 'l', 'Y': 'k', 'Z': 'j',
           'A': 'r', 'B': 'q', 'C': 'p',
           'b': 'r', 'c': 'q', 'd': 'p', 'S': 's', 'T': 't', 'U': 'u',  # S T U: hemp (적병 tunic), themeC  # themeB: the 경보병 buckler, the 장창병 red spear tassel
           '}': 'q', '|': 'r'}  # the hero robe (IVORY)


def round_shield(p, T):
    c = T(p['hands'][1]) + V([0, -.09, 0])
    m.ell(c + V([0, .02, 0]), [.31, .07, .4], LEATHER)
    m.ell(c, [.27, .08, .36], U.LIGHT_BLUE)
    m.ell(c + V([0, -.07, 0]), [.09, .055, .1], U.STEEL)


def tower_shield(p, T):
    """Tall rectangular shield: leather frame, faction face, steel rim bands and boss."""
    c = T(p['hands'][1]) + V([0, -.09, .12])
    m.box(c + V([0, .02, 0]), [.46, .07, 1.0], LEATHER)
    m.box(c, [.38, .08, .92], U.LIGHT_BLUE)
    for z in (-.46, .46):
        m.box(c + V([0, -.02, z]), [.46, .09, .07], U.STEEL)
    m.box(c + V([0, -.05, 0]), [.08, .06, .8], U.STEEL)
    m.ell(c + V([0, -.07, .06]), [.09, .055, .1], U.STEEL)


def decorate_body(p, shield):
    """중보병 body: silver cuirass and pauldron caps, leather belt/skirt, faction pauldrons, shield and long cloak."""
    T = U.transform(p)
    m.ell(T([0, -.05, 1.05]), [.31, .24, .5], U.STEEL)
    m.box(T([0, -.06, .78]), [.62, .5, .09], LEATHER)
    for x in (-.18, 0, .18):
        m.box(T([x, -.29, .6]), [.14, .05, .34], LEATHER)
    for s in (-1, 1):
        sh = T([s*.4, 0, 1.42])
        m.ell(sh + V([s*.01, 0, -.02]), [.22, .24, .2], U.BLUE)
        m.ell(sh + V([s*.01, 0, .09]), [.2, .21, .09], U.STEEL)
    shield(p, T)
    for z, w, y, h in [(1.52, .82, .29, .2), (1.30, .84, .31, .26), (1.02, .88, .33, .32),
                       (.72, .92, .35, .32), (.42, .96, .37, .32), (.14, 1.0, .39, .3)]:
        m.box(T([0, y, z]), [w, .08, h], U.BLUE)
    m.ell(T([0, -.02, 1.5]), [.3, .22, .1], U.BLUE)


def short_armour(p):
    """The 중보병 body armour without a shield, cloak ending at the waist (the 중기병 rider's, also 유비's 쌍검 중보병)."""
    T = U.transform(p)
    m.ell(T([0, -.04, 1.12]), [.42, .3, .42], U.STEEL)  # cuirass, wide enough to show from the side
    m.box(T([0, -.06, .78]), [.62, .5, .09], LEATHER)  # belt
    for x in (-.18, 0, .18):  # tassets
        m.box(T([x, -.29, .6]), [.14, .05, .34], LEATHER)
    for s in (-1, 1):
        sh = T([s*.4, 0, 1.42])
        m.ell(sh + V([s*.01, 0, -.02]), [.22, .24, .2], U.BLUE)  # faction pauldron
        m.ell(sh + V([s*.01, 0, .09]), [.2, .21, .09], U.STEEL)  # with a steel cap
        el, ha = T(p['elbows'][0 if s < 0 else 1]), T(p['hands'][0 if s < 0 else 1])
        m.rod(el*.45 + ha*.55, ha*.9 + el*.1, .15, U.STEEL)  # vambrace on the forearm
    for z, w, y, h in [(1.52, .82, .29, .2), (1.30, .84, .31, .26), (1.02, .88, .33, .32)]:
        m.box(T([0, y, z]), [w, .08, h], U.BLUE)  # short cloak, ends at the waist
    m.ell(T([0, -.02, 1.5]), [.3, .22, .1], U.BLUE)  # cloak collar


def guards_twin_armour(p):
    """The 근위대 body armour without a shield (유비's 쌍검 근위대): silver cuirass with gold trim, pauldrons, vambraces, and long faction cloak."""
    T = U.transform(p)
    m.ell(T([0, -.04, 1.12]), [.42, .3, .42], U.STEEL)  # cuirass
    m.box(T([0, -.06, .78]), [.62, .5, .09], LEATHER)  # belt
    m.ell(T([0, -.29, .78]), [.12, .06, .08], U.GOLD)  # gold belt buckle
    for x in (-.18, 0, .18):  # tassets
        m.box(T([x, -.29, .6]), [.14, .05, .34], LEATHER)
    for s in (-1, 1):
        sh = T([s*.4, 0, 1.42])
        m.ell(sh + V([s*.01, 0, -.02]), [.22, .24, .2], U.BLUE)  # faction pauldron
        m.ell(sh + V([s*.01, 0, .09]), [.2, .21, .09], U.GOLD)  # gold cap for guards tier
        el, ha = T(p['elbows'][0 if s < 0 else 1]), T(p['hands'][0 if s < 0 else 1])
        m.rod(el*.45 + ha*.55, ha*.9 + el*.1, .15, U.STEEL)  # vambrace
    for z, w, y, h in [(1.52, .82, .29, .2), (1.30, .84, .31, .26), (1.02, .88, .33, .32),
                       (.72, .92, .35, .32), (.42, .96, .37, .32), (.14, 1.0, .39, .3)]:
        m.box(T([0, y, z]), [w, .08, h], U.BLUE)  # long cloak, down to feet
    m.ell(T([0, -.02, 1.5]), [.3, .22, .1], U.GOLD)  # gold collar clasp


def decorate_heavy(p):
    decorate_body(p, round_shield)


def decorate_guards(p):
    decorate_body(p, tower_shield)


def decorate_light(p, buckler=True):
    """경보병: cloth body, leather cross straps / chest plate / belt / shin wraps, small buckler with iron studs."""
    T = U.transform(p)
    for i in range(2):
        foot, knee = V(p['feet'][i]), V(p['knees'][i])
        m.rod(foot + V([0, 0, .05]), foot + (knee - foot)*.42, .16, LEATHER)
    for s in (-1, 1):
        for y in (-.235, .235):
            m.rod(T([s*.3, y*.78, 1.5]), T([-s*.22, y, .98]), .04, LEATHER)
    m.ell(T([0, -.265, 1.24]), [.2, .06, .17], LEATHER)
    m.box(T([0, 0, .78]), [.62, .5, .09], LEATHER)
    if not buckler:
        return
    c = T(p['hands'][1]) + V([0, -.09, 0])
    m.ell(c, [.23, .07, .29], BUCKLER)
    m.ell(c + V([0, -.065, 0]), [.1, .055, .1], U.STEEL)
    for sx, sz in [(-.15, .17), (.15, .17), (-.15, -.17), (.15, -.17), (0, .21), (0, -.21)]:
        m.ell(c + V([sx, -.065, sz]), [.05, .045, .05], U.STEEL)


# kit name -> (kit dict for units.KITS, decoration drawn after the base soldier)
HEAVY_KIT = dict(cloth=U.BLUE, tabard=LEATHER, guard=U.STEEL, shield=False, weapon='sword')
LIGHT_KIT = dict(cloth=U.BLUE, tabard=U.LIGHT_BLUE, guard=U.BLUE, shoulder=U.BLUE, shield=False, weapon='sword')
PIKE_KIT = dict(LIGHT_KIT, weapon='spear')
BANDIT_KIT = dict(cloth=U.HEMP, tabard=U.HEMP_DARK, guard=U.HEMP_DARK, shoulder=U.SKIN, arms=U.SKIN, shield=False, weapon='sword')


def decorate_bandit(p):
    """적병: sleeveless hemp tunic, rope belt, shin wraps, bare arms (kit), nothing else."""
    T = U.transform(p)
    for i in range(2):
        foot, knee = V(p['feet'][i]), V(p['knees'][i])
        m.rod(foot + V([0, 0, .05]), foot + (knee - foot)*.42, .16, LEATHER)
    m.box(T([0, 0, .78]), [.62, .5, .09], LEATHER)


def relaxed_pose(pose):
    """A class with no shield to carry: both arms hang at the sides (elbow tucked, forearm slightly forward), the sword
    hand rests at the hip with the blade up and out, and walking swings the free arm against the legs. The infantry
    stance (elbow out 90°, forearm level) is a shield stance: from N and SE it reads as an L with the hand at the elbow."""
    def relaxed(row, f):
        p = pose(row, f)
        p['elbows'][0], p['hands'][0] = [-.5, .04, 1.16], [-.54, -.26, 1.02]
        p['elbows'][1], p['hands'][1] = [.5, .04, 1.16], [.5, -.12, .98]
        if row in (0, 1):
            p['blade'] = [-.34, -.2, .9]
        if row == 1:
            p['hands'][1][1] = -.12 - p['feet'][1][1]
            p['elbows'][1][1] = .04 - p['feet'][1][1]*.5
            p['hands'][0][1] += p['feet'][0][1]*.4
        return p
    return relaxed


KITS = {'bandit': (BANDIT_KIT, decorate_bandit), 'heavy': (HEAVY_KIT, decorate_heavy), 'guards': (HEAVY_KIT, decorate_guards), 'light': (LIGHT_KIT, decorate_light),
        'pike': (PIKE_KIT, lambda p: decorate_light(p, buckler=False))}
# A hero serving in a class: the class kit in the hero's clothes (HERO_CLOTHES), or a kit of its own (HERO_KITS). Its head
# box comes from the hero sheet (--base) at the place the heavy_infantry sheet it was drawn over has its plume, without
# the hero's old blades, and the attack trail is stamped from the 3D render.
HERO_CLOTHES = {'liubei': dict(cloth=IVORY, robe=IVORY)}
HERO_KITS = {
    ('liubei', 'heavy'): (dict(HEAVY_KIT, twin=True), short_armour),   # 쌍검 중보병: no shield
    ('liubei', 'guards'): (dict(HEAVY_KIT, twin=True), guards_twin_armour),  # 쌍검 근위대: no shield, long cloak
    ('liubei', 'light'): (dict(LIGHT_KIT, twin=True), lambda p: decorate_light(p, buckler=False)),  # 쌍검 경보병: no buckler
}

# Twin-sword attack (쌍검 교차 베기): both hands wind up and slash across in an X with twin trails.
TWIN_SWORD_ATTACK = dict(
    name='쌍검 교차 베기', effect='arc',
    frames=[
        dict(hand=[-.72, .12, 1.42], elbow=[-.66, .02, 1.28], blade=[-.55, .45, .7],
             off=[.72, .12, 1.32], off_elbow=[.66, .02, 1.22], off_blade=[.55, .45, .7], lean=.06),
        dict(hand=[-.82, .35, 1.72], elbow=[-.76, .18, 1.48], blade=[-.5, .5, .7],
             off=[.82, .35, 1.62], off_elbow=[.76, .18, 1.42], off_blade=[.5, .5, .7],
             lean=.24, bob=-.09, crouch=.8),
        dict(hand=[.22, -.85, 1.15], elbow=[-.22, -.5, 1.25], blade=[.75, -.55, -.28],
             off=[-.22, -.85, 1.38], off_elbow=[.22, -.5, 1.38], off_blade=[-.75, -.55, -.12],
             lean=-.36, bob=-.06, lunge=.8),
        dict(hand=[.42, -.55, 1.12], elbow=[.02, -.38, 1.2], blade=[.85, .2, -.22],
             off=[-.42, -.55, 1.28], off_elbow=[-.02, -.38, 1.3], off_blade=[-.85, .2, -.1],
             lean=-.2, bob=-.04, lunge=.8),
    ],
    via=[
        dict(hand=[-.8, -.2, 1.48], blade=[-.9, -.15, .35],
             off=[.8, -.2, 1.52], off_blade=[.9, -.15, .35]),
        dict(hand=[-.35, -.82, 1.28], blade=[-.35, -.9, .05],
             off=[.35, -.82, 1.42], off_blade=[.35, -.9, .1]),
        dict(hand=[.0, -.92, 1.2], blade=[.35, -.92, -.12],
             off=[.0, -.92, 1.4], off_blade=[-.35, -.92, -.02]),
    ],
)

TWIN_SWORD_BLOCK = [
    dict(hand=[-.32, -.52, 1.35], blade=[.75, -.1, .65], off=[.32, -.52, 1.35], off_blade=[-.75, -.1, .65], lean=.02),
    dict(hand=[-.28, -.58, 1.42], blade=[.78, -.08, .62], off=[.28, -.58, 1.42], off_blade=[-.78, -.08, .62], crouch=.6, lean=.06, bob=-.06),
    dict(hand=[-.26, -.48, 1.44], blade=[.8, -.05, .6], off=[.26, -.48, 1.44], off_blade=[-.8, -.05, .6], crouch=.8, lean=.22, bob=-.08, back=.12),
    dict(hand=[-.34, -.5, 1.32], blade=[.72, -.12, .68], off=[.34, -.5, 1.32], off_blade=[-.72, -.12, .68], crouch=.3, lean=.1),
]


def twin_sword_patch():
    """Upgrade twin=True kits so both swords are clearly posed in idle/walk/hit/exhausted,
    swing together with twin trails in attack, and cross in an X in block."""
    A.SWORD['twin_cross'] = TWIN_SWORD_ATTACK
    orig_pose = U.pose
    orig_soldier = U.soldier
    orig_sword_pose = U.sword_pose
    orig_sword_effects = U.sword_effects

    def pose(row, f):
        p = orig_pose(row, f)
        if row in (0, 1):
            # Both hands held cleanly at the sides, both blades angled upward & outward so both show in all 8 dirs
            p['elbows'][0], p['hands'][0] = [-.52, .02, 1.22], [-.55, -.28, 1.05]
            p['elbows'][1], p['hands'][1] = [.55, .06, 1.2], [.58, -.08, 1.02]
            p['blade'] = [-.25, -.25, .93]
            p['off_blade'] = [.72, .12, .68]
            if row == 1:
                p['hands'][0][1] += p['feet'][0][1] * .3
                p['hands'][1][1] += p['feet'][1][1] * .3
        elif row == 4:  # exhausted: both blades droop outward without leaving the cell
            p['off_blade'] = [.65, -.35, -.15]
        return p

    def sword_pose(k):
        p = orig_sword_pose(k)
        if 'off' in k:
            p['hands'][1] = list(k['off'])
            p['elbows'][1] = list(k.get('off_elbow', (V([.4, 0, 1.42]) + V(k['off']))/2 + [.15, 0, -.05]))
        if 'off_blade' in k:
            p['off_blade'] = list(k['off_blade'])
        return p

    def soldier(p, k, weapon=True):
        if not (weapon and U.KITS[k].get('twin')):
            return orig_soldier(p, k, weapon)
        # Draw body + main sword via orig_soldier without its built-in twin mirror, then draw our explicit off-hand sword
        saved = U.KITS[k]['twin']
        U.KITS[k]['twin'] = False
        try:
            fs, head = orig_soldier(p, k, weapon)
        finally:
            U.KITS[k]['twin'] = saved
        T = U.transform(p)
        q = dict(p)
        q['hands'] = [p['hands'][1], p['hands'][1]]
        q['blade'] = p.get('off_blade', [.48, -.25, .84])
        U.WEAPON_DRAW[U.KITS[k]['weapon']](q, T)
        return U.m.meshes, head

    def off_weapon_edge(k, reach):
        p = sword_pose(k)
        inner, tip = U.WEAPONS['sword']
        hand = U.transform(p)(p['hands'][1])
        d = A.unit(p.get('off_blade', [.48, -.25, .84]))
        return hand + d*inner, hand + d*tip*reach

    def sword_effects(style, f, weapon):
        out = orig_sword_effects(style, f, weapon)
        if style == 'twin_cross' and f >= 2:
            spec = A.SWORD[style]
            keys = A.sample(A.swing_path(spec), 4, U.lerp_key)
            if f == 3:
                keys = keys[-6:] + A.sample([spec['frames'][2], spec['frames'][3]], 3, U.lerp_key)[1:]
            pairs = [off_weapon_edge(k, A.TRAIL_REACH) for k in keys]
            out.append(A.arc(pairs, alpha=1 if f == 2 else .45))
        return out

    U.pose = pose
    U.soldier = soldier
    U.sword_pose = sword_pose
    U.sword_effects = sword_effects


def twin_block(kit):
    """Crossed twin-sword block (X-guard in front of chest)."""
    def build(f, _style):
        k = TWIN_SWORD_BLOCK[f]
        p = U.sword_pose(k)
        p['row'] = 0  # keep flat side facing camera
        faces, head = U.soldier(p, kit)
        return Bl.displace(U.result(faces, head, 0, f), k.get('sway', 0), k.get('back', 0))
    return build
# 장창병: the cavalry's couched thrust (hand and spear direction of attacks.SPEAR['charge']) on the infantry thrust stance
A.SWORD['pike'] = dict(name='창 찌르기', effect='pierce', frames=[
    dict(hand=[-.48, .3, 1.2], blade=[0, -1, .12], lean=.1),
    dict(hand=[-.45, .6, 1.3], blade=[0, -1, .2], lean=.3, bob=-.12, crouch=1),
    dict(hand=[-.48, -1.1, 1.15], blade=[0, -1, 0], lean=-.42, bob=-.08, lunge=1.2),
    dict(hand=[-.48, -.8, 1.15], blade=[0, -1, -.05], lean=-.24, bob=-.06, lunge=1)])
# facing the camera or away from it the spear points along the view axis and shrinks to a stub: pitch it down (S) or up (N)
# so it stays vertical on screen and shows its length
A.SWORD['pike_s'] = dict(name='창 찌르기 (정면)', effect='pierce', frames=[
    dict(hand=[-.48, .3, 1.2], blade=[0, -1, .12], lean=.1),
    dict(hand=[-.45, .6, 1.3], blade=[0, -1, .2], lean=.3, bob=-.12, crouch=1),
    dict(hand=[-.48, -1.1, 1.15], blade=[0, -.9, -.45], lean=-.42, bob=-.08, lunge=1.2),
    dict(hand=[-.48, -.8, 1.15], blade=[0, -.9, -.45], lean=-.24, bob=-.06, lunge=1)])
A.SWORD['pike_n'] = dict(name='창 찌르기 (후면)', effect='pierce', frames=[
    dict(hand=[-.48, .3, 1.2], blade=[0, -1, .12], lean=.1),
    dict(hand=[-.45, .6, 1.3], blade=[0, -1, .2], lean=.3, bob=-.12, crouch=1),
    dict(hand=[-.48, -1.1, 1.15], blade=[0, -.9, .45], lean=-.42, bob=-.08, lunge=1.2),
    dict(hand=[-.48, -.8, 1.15], blade=[0, -.9, .45], lean=-.24, bob=-.06, lunge=1)])
# 적병 내려베기 seen from the front (S): the chop runs along the view axis and the blade becomes a dot, so it cuts down
# across the body (upper right of the screen to lower left) where the camera can see it
A.SWORD['overhead_s'] = dict(name='내려베기 (정면)', effect='arc', frames=[
    dict(hand=[-.5, 0, 1.75], elbow=[-.62, .05, 1.5], blade=[-.25, .1, .95], lean=.08, face_camera=1),
    dict(hand=[-.6, .15, 2.05], elbow=[-.7, .1, 1.7], blade=[-.45, .15, .85], lean=.2, bob=-.1, crouch=1, face_camera=1),
    dict(hand=[-.1, -.7, 1.15], elbow=[-.35, -.4, 1.3], blade=[.75, -.4, -.5], lean=-.36, bob=-.1, lunge=1, face_camera=1),
    dict(hand=[.15, -.55, 1.0], elbow=[-.2, -.35, 1.15], blade=[.8, -.2, -.55], lean=-.2, bob=-.07, lunge=1, face_camera=1)],
    via=[dict(hand=[-.55, -.05, 2.0], blade=[-.3, .1, .95]), dict(hand=[-.35, -.5, 1.7], blade=[.2, -.3, .9]),
         dict(hand=[-.2, -.65, 1.35], blade=[.6, -.4, .2])])


def flat_to_camera(grip, sword_pose):
    """Attack poses flagged face_camera keep the sword's flat side toward the viewer (x axis): the default side
    (cross(x, blade)) lies along the view axis in S, so a sideways chop is seen edge-on and the blade vanishes."""
    def new_grip(p, T):
        if not p.get('face_camera'):
            return grip(p, T)
        d, side = A.unit(p['blade']), V([1, 0, 0])
        side = side - d*np.dot(side, d)
        return T(p['hands'][0]), d, side/np.linalg.norm(side)

    def new_sword_pose(k):
        p = sword_pose(k)
        p['face_camera'] = k.get('face_camera', 0)
        return p
    return new_grip, new_sword_pose


# effects.py band colours -> (opaque grid char, tag id, legend name); translucent pixels take one of ALPHA_LEVELS
EFFECT_RGB = {(212, 243, 255): ('E', 'effect1', '공격 효과1'), (140, 213, 255): ('F', 'effect2', '공격 효과2'),
              (73, 173, 240): ('G', 'effect3', '공격 효과3')}
ALPHA_LEVELS = (0x60, 0xa0, 0xd7)
TRANSLUCENT_CHARS = '123456789*+=%&'
TRAILS = ('pike', 'bandit')  # kits whose attack effects are stamped from the 3D render instead of the base grid
ATTACK_STYLE = {'pike': 'pike'}  # kit -> style in A.SWORD (default: the infantry sheet's)
# kit -> tag substitution inside the pasted head box (leather cap: iron a b c -> themeA m n o)
HEAD_MAP = {'light': {'a': 'm', 'b': 'n', 'c': 'o', 'r': 'h'}}
HEAD_MAP['pike'] = HEAD_MAP['light']  # r: the base face's dark-red mark (themeB3) -> hair2; themeB stays the buckler's
# (anim, dir, frame) -> [(row0, row1, col0, col1, replace_all)]: paste these base-sheet pixels (blade the 3D pose hides)
BLADE_FIXES = {('attack', 'S', 1): [(9, 17, 13, 21, True), (17, 18, 13, 21, False)], ('attack', 'SW', 1): [(5, 14, 23, 30, True)]}
FIXES = {(kit, *k): v for kit in KITS if kit not in ('pike', 'bandit') for k, v in BLADE_FIXES.items()}


def read(path):
    return [l[3:] for l in path.read_text().split('\n') if re.match(r'^\d\d\|', l)]


def stamp(img, out, dx, dy):
    """Lay a 3D effect layer (RGBA, canvas coordinates) onto empty grid cells as effect tags."""
    px = img.load()
    for y in range(img.height):
        for x in range(img.width):
            r, g, b, al = px[x, y]
            if al < 32 or (r, g, b) not in EFFECT_RGB:
                continue
            xx, yy = x + dx, y + dy
            if not (0 <= xx < len(out[0]) and 0 <= yy < len(out)):
                print('clipped effect', xx, yy)
            elif out[yy][xx] == '.':
                ch, tag, name = EFFECT_RGB[(r, g, b)]
                level = min(ALPHA_LEVELS, key=lambda a: abs(a - al))
                out[yy][xx] = ch if al > 0xe8 else ('t', tag, f'{level:02x}', name)


def write_grid(path, out):
    """Replace the pixel rows of a grid file; translucent effect cells get legend lines appended as needed."""
    lines = path.read_text().split('\n')
    table, used, last = {}, set(), -1
    for i, l in enumerate(lines):
        if re.match(r'; \S = ', l):
            last, _ = i, used.add(l[2])
            m = re.match(r'; \S = (effect\d) .*alpha ([0-9a-f]{2})$', l)
            if m:
                table[m.groups()] = l[2]
    new = []

    def char(cell):
        if isinstance(cell, str):
            return cell
        if cell[1:3] not in table:
            ch = next(c for c in TRANSLUCENT_CHARS if c not in used)
            used.add(ch)
            table[cell[1:3]] = ch
            new.append(f'; {ch} = {cell[1]} {cell[3]} 반투명 alpha {cell[2]}')
        return table[cell[1:3]]

    for i, l in enumerate(lines):
        if re.match(r'^\d\d\|', l):
            lines[i] = l[:3] + ''.join(char(c) for c in out[int(l[:2])])
    lines[last + 1:last + 1] = new
    path.write_text('\n'.join(lines))


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument('id')
    ap.add_argument('--kit', default='heavy', choices=KITS)
    ap.add_argument('--base', default='heavy_infantry', help='base sheet whose exported grid (heroes/<base>/grid) supplies heads and effects')
    ap.add_argument('--anims', default=','.join(B.ANIMATIONS))
    ap.add_argument('--dirs', default=','.join(B.DIRECTIONS))
    ap.add_argument('--hero', choices=HERO_CLOTHES)
    a = ap.parse_args()
    kit = a.kit
    pad, up = PAD.get(kit, 0), UP_ROWS.get(kit, 0)
    w, h = W + 2*pad, H + up + EXTRA_ROWS.get(kit, 0)
    U.KITS[kit], decorate = KITS[kit]
    if a.hero:
        k, decorate = HERO_KITS.get((a.hero, kit), (U.KITS[kit], decorate))
        U.KITS[kit] = dict(k, **HERO_CLOTHES[a.hero])
    trails = kit in TRAILS or a.hero
    strip_blades = kit == 'bandit' or a.hero
    is_twin = bool(U.KITS[kit].get('twin'))
    if is_twin:
        twin_sword_patch()
        A.SELECTED[kit] = 'twin_cross'
        A.TRAIL_REACH = 1.15  # keep both crossing arcs inside the 56x46 cell
    else:
        A.SELECTED[kit] = ATTACK_STYLE.get(kit) or A.SELECTED['bandit' if kit == 'bandit' else 'infantry']  # the 3D attack style of the base sheet (tools/unit3d's own 'infantry' unit)
    orig_soldier = U.soldier

    def soldier(p, k, weapon=True):
        out = orig_soldier(p, k, weapon)
        if k == kit:
            decorate(p)
        return out

    U.soldier = soldier
    if kit == 'bandit':
        U.pose = relaxed_pose(U.pose)
        A.TRAIL_REACH = 1.1  # the default 1.3 sweeps past the 56x46 cell in N and S
        U.grip, U.sword_pose = flat_to_camera(U.grip, U.sword_pose)
    foot = U.foot_unit(kit)
    block = twin_block(kit) if is_twin else Bl.foot(kit)

    view = {}
    effects = []
    if kit == 'pike':
        pierce = A.pierce

        def short_pierce(*args, **kw):  # the burst must fit the cell: a short cone and a small ring at the spear tip
            out = pierce(*args, **kw)
            for e in out:
                if e['kind'] == 'cone':
                    e.update(length=.55, width=.45)
                elif e['kind'] == 'ring':
                    e.update(center=e['center'] - e['axis']*.1, radius=.28)
            return out

        A.pierce = short_pierce
    if trails:  # the attack trail is drawn from the 3D blade path (a pasted base trail does not follow a new blade)
        draw = B.E.draw
        B.E.draw = lambda *args: effects.append(draw(*args)) or effects[-1]

    def build(row, f, style=None):
        if row == B.BLOCK:
            return block(f, Bl.SELECTED)
        if kit == 'pike' and row == U.ATTACK and view['d'] in ('N', 'S'):
            style = 'pike_' + view['d'].lower()
        if kit == 'bandit' and row == U.ATTACK and view['d'] in ('N', 'S'):
            style = 'overhead_s'
        return foot(row, f, style=style) if style else foot(row, f)

    last = {}
    plain_build = build

    def build(row, f, style=None):
        last['fr'] = plain_build(row, f, style=style)
        return last['fr']

    def front_weapon(fr, d):
        """Blade pixels in front of the head (build.weapon_over_head): the pasted 2D head must not cover them."""
        weapon = [(v, c) for v, c in fr['faces'] if c in U.WEAPON_COLORS]
        if not weapon:
            return {}
        pivot, depth, wd = tuple(B.SPEC['pivot']), [], []
        B.R.render(fr['faces'], d, B.SPEC['scale'], cell=B.SPEC['cell'], pivot=pivot, depths=depth)
        mask = B.R.render(weapon, d, B.SPEC['scale'], cell=B.SPEC['cell'], pivot=pivot, depths=wd)
        t, _, _ = B.R.view(B.R.AZIMUTH[d])
        front = float(np.dot(fr['head'], t)) + B.HEAD_FRONT
        return {(x, y): c for y, row in enumerate(mask) for x, c in enumerate(row)
                if c not in '.0' and abs(depth[0][y, x] - wd[0][y, x]) < .1 and wd[0][y, x] > front}

    captured = []
    to_img = Hd.to_img
    Hd.to_img = lambda g: (captured.append([r[:] for r in g]), to_img(g))[1]
    head = Hd.heads({d: ['.' * 13] * 12 for d in Hd.IRON})  # body only; heads come from the base grid
    out_root, ref_root = HERE.parent / 'heroes' / a.id / 'grid', HERE.parent / 'heroes' / a.base / 'grid'
    # 적병: its own head is hand-drawn without a plume, so the head box is located on the heavy_infantry sheet it was drawn from
    loc_root = HERE.parent / 'heroes' / ('heavy_infantry' if strip_blades else a.base) / 'grid'
    plume = re.compile(r'#(?:j|jk|kj|jj)#')
    solid = lambda c: c != '.' and c not in EFFECT
    for d in a.dirs.split(','):
        view['d'] = d
        captured.clear()
        B.frame(build, head, B.SPEC, d, 0, 0, lift=0)
        bottom = max(y for y, row in enumerate(captured[-1]) for c in row if c != '.')
        dx, dy = 28 + pad - B.SPEC['pivot'][0], 38 + up - bottom  # idle frame 0 puts the feet on row 38
        for anim in a.anims.split(','):
            for n in range(4):
                captured.clear()
                effects.clear()
                B.frame(build, head, B.SPEC, d, B.ANIMATIONS.index(anim), n, lift=0)
                out = [['.'] * w for _ in range(h)]
                for y, row in enumerate(captured[-1]):
                    for x, c in enumerate(row):
                        if c == '.':
                            continue
                        if c not in KEY2TAG:
                            sys.exit(f'unknown palette key {c!r} in {anim} {d} {n}')
                        if 0 <= x + dx < w and 0 <= y + dy < h:
                            out[y + dy][x + dx] = KEY2TAG[c]
                        else:
                            print('clipped', anim, d, n, x + dx, y + dy)
                ref = read(ref_root / anim / f'{d}-{n}.txt')
                loc = read(loc_root / anim / f'{d}-{n}.txt')
                top = next(y for y, r in enumerate(loc) if plume.search(r[20:40]))
                px = 20 + plume.search(loc[top][20:40]).start() + 1
                cells = {(x, y): ref[y][x] for y in range(top, min(top + 12, H)) for x in range(px - 7, px + 8) if solid(ref[y][x])}
                if strip_blades:  # the base sheet's old blade (iron) and its outline sit in the head box: the 3D blade replaces them
                    near = lambda p: [(p[0] + i, p[1] + j) for i in (-1, 0, 1) for j in (-1, 0, 1) if (i, j) != (0, 0)]
                    iron = {p for p, c in cells.items() if c in 'abc'}
                    drop = iron | {p for p, c in cells.items() if c == '#' and any(q in iron for q in near(p))
                                   and not any(cells.get(q, '#') not in '#abc' for q in near(p))}
                    cells = {p: c for p, c in cells.items() if p not in drop}
                for (x, y), c in cells.items():
                    out[y + up][x + pad] = c if a.hero else HEAD_MAP.get(kit, {}).get(c, c)
                if strip_blades:
                    for (x, y), c in front_weapon(last['fr'], d).items():
                        if 0 <= x + dx < w and 0 <= y + dy < h and c in KEY2TAG:
                            out[y + dy][x + dx] = KEY2TAG[c]
                if not is_twin:
                    for r0, r1, c0, c1, replace in FIXES.get((kit, anim, d, n), []):
                        for y in range(r0, r1):
                            for x in range(c0, c1):
                                if solid(ref[y][x]) and (replace or out[y + up][x + pad] == '.'):
                                    out[y + up][x + pad] = ref[y][x]
                for y in range(H):
                    for x in range(W):
                        if ref[y][x] in EFFECT and out[y + up][x + pad] == '.' and not (trails and anim == 'attack'):
                            out[y + up][x + pad] = ref[y][x]
                if trails and anim == 'attack':
                    for under, over in effects:
                        for layer in (over, under):
                            stamp(layer, out, dx, dy)
                write_grid(out_root / anim / f'{d}-{n}.txt', out)
        print(d, 'done', flush=True)


if __name__ == '__main__':
    main()
