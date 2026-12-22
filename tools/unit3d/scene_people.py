"""Scene people and poses beyond standing (2026-10-22), for the story scenes' sheets (civ3d.py converts them).

People: court officials in wide-sleeved robes holding a tablet (홀) in the faction colour or in black, a eunuch, a
wounded soldier, and two stretcher bearers with a man on the stretcher. Poses
added to scene sheets: sit (on a stool), throne (on the imperial chair), bow (읍),
prostrate (부복), lie (on the back), sitground (slumped on the ground), and two threats (2026-10-29): fist (a fist
thrown up as after an uppercut) and point (an arm thrust out, jabbing a finger); draw (2026-11-02, held upright
2026-11-08): a sword drawn and held upright before him like the infantry's idle, for an officer whose sheet carries
no weapon. The swaddled baby (2026-12-03): baby() lying on the ground, carrying() someone holding it in both arms in
every row, with kneel (on one knee) and stoop (bent down, lifting it) rows.

The model is the civilian soldier of units.py. Bending and lying rotate the finished meshes about the hip (or the
ground) instead of adding joints; a figure lying down stamps its 2D head turned on its side (turned()), and a
sprite with two or three people carries every head in fr['heads'] for frame() to stamp.
"""
import copy
import math

import numpy as np

import blocks as Bl  # noqa: F401  (build imports it; keeps import order like civilian users)
import build as B
import civilian as C
import heads as Hd
import looks as L
import render as R
import units as U

m, V = U.m, U.V
IVORY, WOOD, DARK_WOOD, CLOTH = '#ede1bd', '#976039', '#5e3a22', '#e8e2d0'
STOOL, THRONE_RED, THRONE_GOLD = '#6e4126', '#a8402e', U.GOLD  # the throne: red lacquered wood, gold trim
R.add_ramps({THRONE_RED: 'KLLM'})
R.add_ramps({CLOTH: '5566', DARK_WOOD: '0ffg', STOOL: 'fggh'})
# the quilt of the sickbed (bed) in keys of its own, dark to light; civ3d puts them in the saddle tags (BED_COLORS)
BLANKET = '#4e5a7e'
BLANKET_KEYS = '«»¬'
R.COLOR.update({'«': (40, 48, 74), '»': (78, 90, 126), '¬': (112, 126, 164)})
R.add_ramps({BLANKET: '«»¬¬'})
SLEEP_HAIR, SLEEP_CAP, SLEEP_EYE = '#d4d8d8', '#1e2832', '#15191b'
R.add_ramps({SLEEP_HAIR: '3456', SLEEP_CAP: '0112'})
# a young sleeper's own hair and pale skin, in keys of their own like the quilt (civ3d: hair tags, horse coat tags)
SLEEP_DARK, SLEEP_PALE = '#2c221f', '#d9b07c'
SLEEP_DARK_KEYS, SLEEP_PALE_KEYS = '‹›¦', '¡¢£'
R.COLOR.update({'‹': (28, 22, 20), '›': (53, 41, 32), '¦': (90, 70, 56), '¡': (154, 112, 72), '¢': (212, 166, 112), '£': (240, 208, 160)})
R.add_ramps({SLEEP_DARK: '‹›¦¦', SLEEP_PALE: '¡¢££'})
# the sleeper's own look by kit (default: dark hair, bare head, no beard)
SLEEPERS = {'taoqian_civ1': dict(hair=SLEEP_HAIR, cap=True, beard=True),
            'liuyan_civ1': dict(hair=SLEEP_HAIR, cap=True, beard=True),  # 유표 on his sickbed (25장) wears 유언's look
            # 유기, young and ill (his sick portrait): a loose topknot bound with white cloth, no beard, a pale face
            # no cap or beard covers his face, so the whole head is smaller: the face shows as large as on his feet
            'liuqi_civ1': dict(hair=SLEEP_DARK, skin=SLEEP_PALE, knot=CLOTH, size=.72),
            'liubei_civ2_pose': dict(size=.72)}  # 유비 at 백제성 (40장): his topknot, gold crown and beard are retouched on

POSES = ['sit', 'throne', 'bow', 'prostrate', 'lie', 'sitground', 'fist', 'point', 'draw', 'bed', 'bed_shut']
ROWS = C.ANIMATIONS + [p for p in POSES if p not in C.ANIMATIONS]  # scene sheet rows: civilian's, then these
TURNED_HEAD = {'lie'}  # the 2D head turned on its side (crown toward the head end)
MODELLED_HEAD = {'bed', 'bed_shut'}  # no 2D head: the head is modelled with the pose (sleeper)


def turned(head_set):
    """The head set lying on its side: every view's grid turned a quarter clockwise, the anchor with it."""
    grids = {d: [''.join(r[x] for r in reversed(g)) for x in range(len(g[0]))] for d, g in head_set['grids'].items()}
    ax, ay = head_set.get('anchor', Hd.ANCHOR)
    h = len(next(iter(head_set['grids'].values())))
    return dict(head_set, grids=grids, anchor=(h - 1 - ay, ax))


def rotate(meshes, angle, pivot_z, shift=(0, 0, 0), above=None):
    """Rotate vertices about the x axis through (y=0, z=pivot_z): +angle tips the top forward (-y). With above,
    only what lies above that height turns, eased over 0.2 so a robe bends instead of tearing."""
    c, s = math.cos(angle), math.sin(angle)
    out = []
    for verts, color in meshes:
        vs = []
        for x, y, z in verts:
            a = angle
            if above is not None:
                a = angle * min(1, max(0, (z - above + .1) / .2))
            ca, sa = (c, s) if above is None else (math.cos(a), math.sin(a))
            dz = z - pivot_z
            vs.append([x + shift[0], y * ca - dz * sa + shift[1], pivot_z + y * sa + dz * ca + shift[2]])
        out.append((np.array(vs), color))
    return out


def turn_point(p, angle, pivot_z, shift=(0, 0, 0)):
    return rotate([(np.array([p]), None)], angle, pivot_z, shift)[0][0][0]


def moved(meshes, dx=0, dy=0, dz=0):
    return [(verts + V([dx, dy, dz]), color) for verts, color in meshes]


# ---- poses ---------------------------------------------------------------------------------------------------

def standing(kit_pose=None):
    p = U.pose(0, 0)
    p.update(copy.deepcopy(C.REST))
    return p


def sit_pose():
    """On a stool: hips at knee height, thighs forward, hands on the knees. Hands and elbows are given before the
    bob (the model adds it), knees and feet are where they are."""
    p = standing()
    p['bob'] = -.33
    p['knees'] = [[-.24, -.42, .46], [.24, -.42, .46]]
    p['feet'] = [[-.25, -.46, .13], [.25, -.46, .13]]
    p['hands'] = [[-.3, -.38, .97], [.3, -.38, .97]]
    p['elbows'] = [[-.5, -.12, 1.2], [.5, -.12, 1.2]]
    return p


def hold_pose(p):
    """Both hands together in front of the chest (holding the tablet, or fist in palm)."""
    p['hands'] = [[-.05, -.42, 1.22], [.07, -.4, 1.24]]
    p['elbows'] = [[-.46, -.22, 1.12], [.46, -.22, 1.12]]
    return p


def kneel_pose():
    """Kneeling upright: knees on the ground ahead of the hips, shins flat behind."""
    p = standing()
    p['bob'] = -.3
    p['knees'] = [[-.24, -.22, .12], [.24, -.22, .12]]
    p['feet'] = [[-.24, .3, .08], [.24, .3, .08]]
    return p


def stool():
    m.meshes = []
    m.box(V([0, .02, .2]), [.52, .46, .4], STOOL)
    return m.meshes


def throne():
    """The imperial chair: a step under it, a broad seat, arms ending in gold knobs and a tall back rising well above
    the sitter's head with a gold crest, so it shows round him from both views."""
    m.meshes = []
    m.box(V([0, .05, .06]), [1.3, 1.1, .12], THRONE_RED)  # the step
    m.box(V([0, .08, .26]), [1.02, .86, .3], THRONE_RED)  # seat
    m.box(V([0, .08, .43]), [1.06, .9, .05], THRONE_GOLD)
    m.box(V([0, .5, 1.25]), [1.22, .14, 1.7], THRONE_RED)  # tall back
    m.box(V([0, .5, 2.14]), [1.4, .2, .14], THRONE_GOLD)  # crest
    for s in (-1, 1):
        m.box(V([s*.56, .1, .66]), [.12, .82, .46], THRONE_RED)  # arms
        m.box(V([s*.56, .1, .9]), [.16, .86, .06], THRONE_GOLD)
        m.ell(V([s*.56, -.33, .95]), [.09, .09, .09], THRONE_GOLD)
        m.ell(V([s*.7, .5, 2.14]), [.1, .1, .1], THRONE_GOLD)
    return m.meshes


BED_SIZE = 1.5  # the sickbed against a life-size one, every way: the 2D heads are big, so the bed is too


def sickbed(lift):
    """침상 for the sick: a low wooden platform on short legs with a low board at the head end (+y), a pillow under
    the head and a quilt drawn up to the shoulders; the sleeper lies along y, head at +y, on its top at lift (all
    measures times BED_SIZE)."""
    m.meshes = []
    k = BED_SIZE
    L0, L1, W = -1.35*k, 1.45*k, .6*k
    yc, ln = (L0 + L1)/2, L1 - L0
    m.box(V([0, yc, lift - .08*k]), [W*2, ln, .16*k], STOOL)  # the platform
    for sx in (-1, 1):
        for y in (L0 + .1*k, L1 - .1*k):
            m.box(V([sx*(W - .08*k), y, (lift - .16*k)/2]), [.14*k, .14*k, lift - .16*k], DARK_WOOD)
    m.box(V([0, L1 - .04*k, lift + .2*k]), [W*2, .08*k, .4*k], DARK_WOOD)  # head board
    m.ell(V([0, 1.2*k, lift + .1*k]), [.34*k, .2*k, .1*k], CLOTH)  # pillow
    m.box(V([0, -.45*k, lift + .25*k]), [W*2 - .08*k, 1.75*k, .36*k], BLANKET)  # the quilt over the bed
    m.ell(V([0, -.4*k, lift + .44*k]), [.46*k, 1.0*k, .26*k], BLANKET)  # and over the body
    return m.meshes


def sleeper(look, c):
    """A big (2D-head sized) head lying face up (+z) with its crown toward +y, centred on c: face, hair round the
    back and crown, shut eyes, brows, and the look's court cap and beard. size (1) scales it, sunk into the pillow."""
    hair, first = look.get('hair', '#2a2220'), len(m.meshes)
    m.ell(c + V([0, .2, -.12]), [.6, .56, .42], hair)  # back of the head and crown on the pillow
    m.ell(c, [.54, .5, .44], look.get('skin', U.SKIN))  # face
    for sx in (-1, 1):
        m.box(c + V([sx*.22, .1, .43]), [.2, .07, .06], SLEEP_EYE)  # shut eyes
        m.box(c + V([sx*.22, .25, .4]), [.22, .08, .06], hair)  # brows
    if look.get('cap'):  # 진현관 lying flat toward the head board
        m.box(c + V([0, .72, 0]), [.62, .36, .62], SLEEP_CAP)
    if look.get('knot'):  # a topknot bound with cloth, lying toward the head board
        m.ell(c + V([0, .68, .02]), [.24, .1, .24], look['knot'])
        m.ell(c + V([0, .86, .06]), [.26, .2, .26], hair)
    if look.get('beard'):  # a long beard laid on the chest
        m.ell(c + V([0, -.55, .22]), [.42, .5, .2], hair)
    if (size := look.get('size', 1)) != 1:
        m.meshes[first:] = [((verts - c)*size + c - V([0, 0, .1]), color) for verts, color in m.meshes[first:]]


# ---- sheet builders ---------------------------------------------------------------------------------------------

def posed(walk_build, kit, held=False, extra=None):
    """A scene sheet builder: the civilian rows (idle, walk, scene motions), then the POSES rows. held: both hands
    stay together in front (an official with his tablet), also while walking. extra(p, meshes) adds parts that
    follow the body (sleeves, the tablet) before any bending."""
    base = C.scene_unit(walk_build, kit)

    def body(p):
        faces, head = U.soldier(p, kit, weapon=False)
        faces = list(faces)
        if extra:
            faces += extra(p)
        return faces, head

    def build(row, f, style=None):
        name = ROWS[row]
        if held and name in ('idle', 'walk'):
            p = U.pose(1 if name == 'walk' else 0, f)
            p.update({k: v for k, v in copy.deepcopy(C.REST).items()})
            if name == 'idle':
                p['bob'] = [0, .02, 0, -.01][f]
            hold_pose(p)
            faces, head = body(p)
            return U.result(faces, head, 0, f)
        if name not in POSES:
            return base(row, f, style) if style else base(row, f)
        if name == 'sit':
            p = sit_pose()
            if held:
                hold_pose(p)
                p['hands'] = [[x, y, z - .05] for x, y, z in p['hands']]
            faces, head = body(p)
            return U.result(faces + stool(), head, 0, f)
        if name == 'throne':
            p = sit_pose()
            p['hands'] = [[-.42, -.2, .98], [.42, -.2, .98]]  # on the chair's arms
            faces, head = body(p)
            return U.result(throne() + faces, head, 0, f)
        if name == 'bow':
            p = hold_pose(standing())
            faces, head = body(p)
            a = .85
            return U.result(rotate(faces, a, .8, above=.8), turn_point(head, a, .8), 0, f)
        if name == 'prostrate':
            p = kneel_pose()
            p['hands'] = [[-.3, -.5, 1.5], [.3, -.5, 1.5]]
            p['elbows'] = [[-.5, -.4, 1.45], [.5, -.4, 1.45]]
            faces, head = body(p)
            a, hip = 1.15, .47
            return U.result(rotate(faces, a, hip, above=hip), turn_point(head, a, hip), 0, f)
        if name == 'sitground':
            p = U.pose(C.EXHAUSTED, 0)
            p['lean'] = -.12
            p['hands'][0] = [-.12, -.3, .5]  # a hand pressed to the chest (seated pose: before its bob)
            faces, head = body(p)
            return U.result(faces, head, C.EXHAUSTED, f)
        if name == 'lie':
            p = standing()
            p['hands'] = [[-.52, -.05, .95], [.5, -.1, .95]]
            p['elbows'] = [[-.55, 0, 1.18], [.55, 0, 1.18]]
            p['bob'] = [0, .015][f % 2]  # breathing
            faces, head = body(p)
            shift = (0, -.95, 0)
            lying = rotate(faces, -math.pi/2, .3, shift)
            h = turn_point(head, -math.pi/2, .3, shift)
            return U.result(lying, h, 0, f)
        # the body is all under the quilt: a modelled head lies face up on the pillow (bed_shut: retouched eyes, shut)
        if name in ('bed', 'bed_shut'):
            k, lift = BED_SIZE, .45*BED_SIZE
            kit_ = U.KITS[kit]
            m.meshes = []
            if not SLEEPERS.get(kit, {}).get('beard'):
                m.ell(V([0, .62*k, lift + .3*k]), [.36*k, .14*k, .16*k], kit_.get('robe') or kit_['cloth'])
            sleeper(SLEEPERS.get(kit, {}), V([0, 1.25, lift + .55]))
            return U.result(m.meshes + sickbed(lift + .02*k), V([0, 1.3, lift + .5]), 0, f)
        if name == 'fist':
            p = standing()
            p['hands'][0], p['elbows'][0] = [-.32, -.55, 2.25], [-.46, -.42, 1.7]
            p['hands'][1], p['elbows'][1] = [.4, -.25, 1.05], [.52, -.05, 1.18]
            p['lean'] = -.08
            faces, head = body(p)
            return U.result(faces, head, 0, f)
        if name == 'point':
            p = standing()
            p['hands'][0], p['elbows'][0] = [-.18, -.88, 1.42], [-.38, -.45, 1.38]
            p['hands'][1], p['elbows'][1] = [.4, .08, 1.02], [.62, .1, 1.2]  # the other fist on the hip
            p['lean'] = -.1
            faces, head = body(p)
            return U.result(faces, head, 0, f)
        if name == 'draw':  # the sword hand, elbow and blade of the infantry's idle: drawn and held upright
            p = standing()
            idle = U.pose(0, 0)
            p['hands'][0], p['elbows'][0], p['blade'] = idle['hands'][0], idle['elbows'][0], idle['blade']
            p['hands'][1], p['elbows'][1] = [.4, .02, 1.0], [.56, .06, 1.2]
            faces, head = body(p)
            m.meshes = []
            U.sword(p, U.transform(p))
            return U.result(faces + m.meshes, head, 0, f)
        raise KeyError(name)
    build.rows = ROWS
    return build


def official_parts(p):
    """Wide sleeves over the hands and the ivory tablet held upright between them."""
    T = U.transform(p)
    m.meshes = []
    kit = U.KITS[OFFICIAL_KIT['now']]
    for h in p['hands']:
        m.ell(T(h) + [0, .1, .02], [.15, .17, .19], kit['cloth'])
    c = (T(p['hands'][0]) + T(p['hands'][1])) / 2
    m.box(c + [0, -.16, .24], [.13, .03, .55], IVORY)
    return m.meshes


OFFICIAL_KIT = {'now': None}


def official(key, n, robe, sash, head):
    walk = C.walker(key, n, cloth=robe, robe=robe, guard=sash, tabard=sash)

    def parts(p):
        OFFICIAL_KIT['now'] = walk.kit
        return official_parts(p)
    return posed(walk, walk.kit, held=True, extra=parts), head


JINXIAN = {d: Hd.recolor(Hd.gwanmo(rows, 2), {'2': '1', '3': '1'}) for d, rows in Hd.HAIR.items()}  # tall black court cap (crest=2)
EUNUCH_CAP = {d: Hd.recolor(Hd.gwanmo(rows, 1), {'2': '1', '3': '2'}) for d, rows in Hd.HAIR.items()}

LOOKS = {
    # robe in the faction colour (a Han court reads red, a lord's hall his own colour), black sash
    'official': official('official', 1, U.BLUE, U.BLACK, Hd.heads(L.bearded(JINXIAN, 'goatee'), crest=2)),
    # senior minister in black with a red sash
    'official_black': official('official', 2, U.BLACK, U.RED, Hd.heads(L.bearded(JINXIAN, 'long'), crest=2)),
    'eunuch': official('eunuch', 1, U.BROWN, U.BLACK, Hd.heads(EUNUCH_CAP)),
}


# ---- people in twos and threes ---------------------------------------------------------------------------------

def frame(build, head_set, spec, d, row, col, lift=1, style=None):
    """build.frame for sprites with several 2D heads (fr['heads']: (point, head set, face))."""
    U.VIEW['t'] = R.view(R.AZIMUTH[d])[0]
    fr = build(row, col)
    pivot = (spec['pivot'][0], spec['pivot'][1] - lift)
    gr = R.render(fr['faces'], d, spec['scale'], cell=spec['cell'], pivot=pivot, depths=[])
    for point, heads, face in sorted(fr.get('heads', [(fr['head'], head_set, fr['face'])]),
                                     key=lambda h: -float(np.dot(h[0], U.VIEW['t']))):  # far head first
        x, y = R.project(point, d, spec['scale'], pivot)
        Hd.stamp(gr, heads or head_set, d, face, x - .5, y - .5)
    return Hd.to_img(gr)


def stretcher(kit_bearer, head_bearer, kit_hurt):
    """Two bearers carrying a wounded man on a stretcher, one ahead (-y) and one behind."""
    def build(row, f, style=None):
        name = ROWS[row]
        walking = name == 'walk'
        faces, heads = [], []
        for dy, k in ((-1.05, f), (1.05, (f + 2) % 4)):
            p = U.pose(1 if walking else 0, k if walking else f)
            p.update(copy.deepcopy(C.REST))
            p['hands'] = [[-.34, -.05 if dy > 0 else .05, .92], [.34, -.05 if dy > 0 else .05, .92]]
            p['elbows'] = [[-.5, 0, 1.15], [.5, 0, 1.15]]
            fb, hb = U.soldier(p, kit_bearer, weapon=False)
            faces += moved(list(fb), dy=dy)
            heads.append((hb + V([0, dy, 0]), head_bearer, 'normal'))
        m.meshes = []
        for s in (-1, 1):
            m.rod(V([s*.34, -1.25, .9]), V([s*.34, 1.25, .9]), .04, WOOD)
        m.box(V([0, 0, .88]), [.62, 1.7, .04], CLOTH)
        faces += m.meshes
        pl = standing()
        fl, hl = U.soldier(pl, kit_hurt, weapon=False)
        lying = rotate(list(fl), -math.pi/2, .3, (0, -.95, .62))
        h = turn_point(hl, -math.pi/2, .3, (0, -.95, .62))
        faces += lying
        heads.append((h, turned(BANDAGED), 'normal'))
        out = U.result(faces, heads[0][0], 0, f)
        out['heads'] = heads
        return out
    build.rows = ROWS
    build.frame = frame
    return build


U.KITS['wounded_civ'] = L.kit(cloth=U.BLUE, guard=U.BROWN, tabard=U.HEMP_DARK)
_wounded_walk = U.foot_unit('wounded_civ')
_wounded_walk.kit = 'wounded_civ'
U.KITS['bearer_civ'] = L.kit(cloth=U.BLUE, guard=U.BROWN, tabard=U.BROWN)
# bare topknot with a white cloth bound round the brow (the hairline row)
BANDAGED = Hd.heads({d: [r.replace('g', '6') if y == 4 else r for y, r in enumerate(rows)] for d, rows in Hd.HAIR.items()})
CAP_HEAD = Hd.heads(L.CAP)

LOOKS.update({
    'wounded': (posed(_wounded_walk, 'wounded_civ'), BANDAGED),
    'stretcher': (stretcher('bearer_civ', CAP_HEAD, 'wounded_civ'), CAP_HEAD),
})
_xiandi = C.walker('xiandi', 1, cloth=U.BLUE, robe=U.BLUE, guard=U.BLUE, tabard=U.GOLD)  # robe in the sheet's team key
LOOKS['xiandi'] = (posed(_xiandi, _xiandi.kit), Hd.heads(L.GOLD_CAP))  # only its throne row is used
NAMES = {'xiandi': '헌제', 'official': '문관', 'official_black': '중신', 'eunuch': '환관', 'wounded': '부상병',
         'stretcher': '들것'}
# which rows each sheet carries beyond idle, walk and action (civ3d: (row, frames))
SHEET_POSES = {'official': ['bow', 'prostrate', 'sit'], 'official_black': ['bow', 'prostrate', 'sit'],
               'eunuch': ['bow', 'prostrate', 'lie'], 'wounded': ['lie', 'sitground'], 'stretcher': []}
# officers whose sheets colour the robe differently from their civilian kit: the kit their poses render with
# (Liu Bei: the green coat, his sheet's themeB reached through the red cloth ramp, over the team-coloured robe)
POSE_KITS = {'guanyu': dict(cloth=U.BLUE, guard=U.BLUE, robe=U.BLUE), 'liubei': dict(cloth=U.RED, guard=U.RED, robe=U.BLUE)}
# pose parts in a colour the sheet has no tag for: render key -> tag, and that tag's colours set in the sheet. The
# throne's red lacquer goes to the horse coat tags, which a non-combat sheet never uses and the game never recolours
# (헌제's own palette turns his themeA black and themeB gold).
POSE_KEY_TAGS = {'xiandi': {'K': 'x', 'L': 'w', 'M': 'v'}}
POSE_COLORS = {'xiandi': ['horseSkin1=#c44a3a', 'horseSkin2=#902c28', 'horseSkin3=#5c1a1e']}
POSE_SHEET_HEAD = {'guanyu', 'xiandi'}  # their sheets' heads differ from the civilian pick: pose frames take the sheet's
# poses added to existing officers' sheets (their other rows are not redrawn)
OFFICER_POSES = {'liubei': ['sit', 'bed', 'bed_shut'], 'guanyu': ['sit'], 'zhangfei': ['sit', 'point'], 'caocao': ['sit', 'bow'], 'sunjian': ['sit'],
                 'yuanshao': ['sit'], 'zhaoyun': ['sit', 'bow', 'prostrate'], 'dongzhuo': ['sit', 'lie'], 'yuanshu': ['sit'], 'gongsunzan': ['sit', 'draw'],
                 'infantry': ['sit', 'sitground', 'prostrate'], 'xiandi': ['throne']}


# ---- children (2026-11-04) -------------------------------------------------------------------------------------
# 제갈현's late brother's children (13장): the civilian body shrunk about the ground, narrower less than shorter so
# they stay sturdy, under the adults' full-size 2D head, so they stand about 70% as tall with a big head. The boy
# wears his hair in two small knots (總角) and a short coat over trousers, the girl two looped buns tied with
# ribbons (the gold keys: themeC) and a long robe to the ankles.
CHILD_SCALE = {'child_boy': (.78, .58), 'child_girl': (.78, .6), 'liuxie': (.76, .56)}  # (width and depth, height)


def scaled(build, sxy, sz):
    """A builder whose frames are build's shrunk about the ground point under the figure."""
    s = V([sxy, sxy, sz])

    def b(row, f, style=None):
        fr = build(row, f, style) if style else build(row, f)
        fr['faces'] = [(np.asarray(verts) * s, color) for verts, color in fr['faces']]
        fr['head'] = np.asarray(fr['head']) * s
        if 'heads' in fr:
            fr['heads'] = [(np.asarray(pt) * s, h, face) for pt, h, face in fr['heads']]
        return fr
    b.rows = getattr(build, 'rows', C.ANIMATIONS)
    return b


def skirt(kit):
    """The lower half of a long robe, from the knees to the ankles, following the hips."""
    def parts(p):
        T = U.transform(p)
        m.meshes = []
        m.ell(T([0, -.01, .36]), [.38, .3, .36], U.KITS[kit]['robe'])
        return m.meshes
    return parts


def child(key, head, long_robe=False, **kit):
    walk = C.walker(key, 1, **kit)
    build = posed(walk, walk.kit, extra=skirt(walk.kit) if long_robe else None)
    out = scaled(build, *CHILD_SCALE[key])
    out.kit = walk.kit
    return out, head


def hair_top(rows, top):
    """A bare head with its topknot rows (0-3) replaced by top (4 rows)."""
    return list(top) + list(rows[4:])


# two small knots on the crown, one over each temple (總角)
BOY_KNOTS = {'SW': ['.............', '..00....00...', '.0gf0..0gf0..', '.0ff0000ff00.'],
             'NW': ['.............', '...00...00...', '..0gf0.0gf0..', '..0ff000ff00.']}
BOY_HAIR = {d: hair_top(Hd.HAIR[d], BOY_KNOTS.get(d, BOY_KNOTS['SW'])) for d in Hd.HAIR}
# two looped buns high on the sides, each tied with a ribbon (l/k gold keys), the grid widened two columns a side
GIRL_PAD = 2


def girl_hair(rows, d):
    w = len(rows[0]) + 2*GIRL_PAD
    g = [list('.'*GIRL_PAD + r + '.'*GIRL_PAD) for r in rows]
    for y in range(4):  # no topknot
        g[y] = list('.'*w)
    g[3][2 + GIRL_PAD:11 + GIRL_PAD] = list('000000000')
    buns = {'SW': ['.0gg0.', '0gfff0', '0ffff0', '.0lk0.'], 'NW': ['.0gg0.', '0gfff0', '0ffff0', '.0lk0.']}[
        'NW' if d == 'NW' else 'SW']
    for i, x0 in enumerate((0, w - 6)):
        for dy, r in enumerate(buns):
            for dx, c in enumerate(r if i == 0 else r[::-1]):
                if c != '.':
                    g[1 + dy][x0 + dx] = c
    return [''.join(r) for r in g]


GIRL_HAIR = {d: girl_hair(rows, d) for d, rows in Hd.HAIR.items()}
BOY_HEAD = Hd.heads(BOY_HAIR)
GIRL_HEAD = dict(Hd.heads(GIRL_HAIR), anchor=(Hd.ANCHOR[0] + GIRL_PAD, Hd.ANCHOR[1]))


# ---- the swaddled baby (2026-12-03) ----------------------------------------------------------------------------
# 아두 in his 강보 (26장 당양, the burnt village): a bundle of plain unbleached cloth with a small face at the head end.
# baby() lies on the ground on a sheet of its own; carrying() is a person holding it across the chest in both arms
# (조운 finds him in the shade of the fallen wall, picks him up and kneels before 미 부인 with him). The cloth renders
# in keys of its own (SWADDLE_KEYS, dark to light) that civ3d puts in the horseSkin tags, unused on a non-combat sheet.
# Like the grown-ups, the baby's face is a 2D stamp (BABY_FACE: light brow, two dot eyes) on the modelled head, seen
# only from the front views; a 3D face at this size renders as a blot.
SWADDLE, SWADDLE_BAND = '#d6c49a', '#a8926a'
SWADDLE_KEYS = '¤°±'
R.COLOR.update({'¤': (140, 118, 80), '°': (205, 185, 138), '±': (238, 226, 194)})
R.add_ramps({SWADDLE: '¤°±±', SWADDLE_BAND: '¤¤°°'})
BABY_SIZE = 1.35  # against a life-size newborn: the 2D heads are big, so the baby is too
FACE_POINT = V([0, .07, .3])  # where BABY_FACE is stamped, in the bundle's frame (times the size)
# from the front views the face looks up toward the feet; from NW·NE the camera is at the head end and sees it upside
# down over the hood. Held in the arms (HELD_FACE) it shows from the front only: from behind the carrier hides it.
BABY_FACE = dict(grids={'SW': ['.iii.', 'j0j0j', '.jjj.'], 'NW': ['.jjj.', 'j0j0j', '.iii.']}, skin='ij', lid='i',
                 anchor=(2, 1))
HELD_FACE = dict(BABY_FACE, grids=dict(BABY_FACE['grids'], NW=['.']))


def turning(roll=0.0, pitch=0.0, yaw=0.0):
    """The matrix turning about y (roll, + tips the top toward +x), then x (pitch, + lifts the +y end), then z (yaw)."""
    def rot(axis, a):
        c, s = math.cos(a), math.sin(a)
        return {'x': np.array([[1, 0, 0], [0, c, -s], [0, s, c]]), 'y': np.array([[c, 0, s], [0, 1, 0], [-s, 0, c]]),
                'z': np.array([[c, -s, 0], [s, c, 0], [0, 0, 1]])}[axis]
    return rot('z', yaw) @ rot('x', pitch) @ rot('y', roll)


def bundle(k=BABY_SIZE):
    """The baby in its own frame: lying on its back along y with the head end at +y and the bottom on z=0. The big
    round head lies in the hood, which frames it at the sides, top and back; a band ties the middle of the short
    swaddled body."""
    m.meshes = []
    m.ell(V([0, -.1, .11])*k, V([.14, .2, .11])*k, SWADDLE)  # the swaddled body
    m.ell(V([0, .18, .17])*k, V([.19, .13, .19])*k, SWADDLE)  # the hood
    m.ell(V([0, .1, .2])*k, V([.15, .14, .15])*k, U.SKIN)  # the head, its face out of the hood
    m.box(V([0, -.12, .11])*k, V([.29, .06, .23])*k, SWADDLE_BAND)
    return m.meshes


def placed_baby(at, **turn):
    """The bundle turned (turning) and moved to at: (meshes, the point its face is stamped on)."""
    M = turning(**turn)
    return [(np.asarray(verts) @ M.T + V(at), color) for verts, color in bundle()], M @ (FACE_POINT*BABY_SIZE) + V(at)


def baby():
    """The baby's sheet builder: lying on its back along the facing, the feet toward it, its walk the same; a small
    wriggle (rolled to one side, the head lifted) for its action. The head set is BABY_FACE."""
    rows = ['idle', 'walk', 'wriggle']

    def build(row, f, style=None):
        turn = dict(roll=.3, pitch=.18) if rows[row] == 'wriggle' else {}
        faces, face = placed_baby((0, 0, .04), **turn)
        return U.result(faces, face, 0, f)
    build.rows = rows
    build.kit = None
    return build


CRADLE = dict(hands=[[.02, -.5, .9], [.3, -.46, .96]], elbows=[[-.46, -.3, .98], [.52, -.16, 1.04]])


def cradle(p, lift=0.0):
    """The baby held across the chest, its head in the crook of the right (-x) arm, the face tilted up toward the
    front; seen from the front (SW·SE) the head end is the outer one, clear of the arms."""
    return placed_baby(U.transform(p)([-.05, -.44, .93 + lift]), roll=-.75, pitch=.15, yaw=math.pi/2)


def one_knee_pose():
    """On one knee: the right knee down with its shin flat behind, the left foot planted ahead, knee up."""
    p = standing()
    p['bob'] = -.3
    p['knees'] = [[-.24, -.08, .12], [.24, -.4, .5]]
    p['feet'] = [[-.24, .3, .08], [.25, -.43, .1]]
    return p


def carrying(kit):
    """A scene sheet builder for someone carrying the baby in both arms in every row: idle, walk (the legs stride, the
    arms keep holding), hush (bending over the baby and lifting it a little: the action), kneel (on one knee, still
    holding it) and stoop (on one knee, bent forward at the waist, the baby low in both hands: lifting it off the
    ground). Its frames carry two heads (fr['heads'], drawn by frame()): the sheet's own and the baby's face."""
    rows = ['idle', 'walk', 'hush', 'kneel', 'stoop']

    def build(row, f, style=None):
        name = rows[row]
        lift = 0
        if name in ('idle', 'walk', 'hush'):
            p = U.pose(1 if name == 'walk' else 0, f)
            p.update(copy.deepcopy(C.REST))
            p['bob'] = U.pose(1, f)['bob'] if name == 'walk' else [0, .02, 0, -.01][f]
        else:
            p = one_knee_pose()
        p.update(copy.deepcopy(CRADLE))
        if name == 'hush':
            p['lean'], lift = -.1, .08
            p['hands'] = [[x, y, z + lift] for x, y, z in p['hands']]
            p['elbows'] = [[x, y, z + lift/2] for x, y, z in p['elbows']]
        if name == 'stoop':  # the arms held out before the chest, then the whole top bent forward about the waist
            p['hands'] = [[-.24, -.5, 1.05], [.24, -.5, 1.05]]
            p['elbows'] = [[-.5, -.25, 1.15], [.5, -.25, 1.15]]
            faces, head = U.soldier(p, kit, weapon=False)
            a, waist = .85, .68
            T = U.transform(p)
            hands = [turn_point(T(h), a, waist) for h in p['hands']]
            held, face = placed_baby((hands[0] + hands[1])/2 + V([0, -.04, -.14]), roll=-.3, yaw=math.pi/2)
            faces, head = rotate(list(faces), a, waist, above=waist) + held, turn_point(head, a, waist)
        else:
            faces, head = U.soldier(p, kit, weapon=False)
            held, face = cradle(p, lift)
            faces = list(faces) + held
        out = U.result(faces, head, 0, f)
        out['heads'] = [(out['head'], None, out['face']), (face, HELD_FACE, 'normal')]
        return out
    build.rows = rows
    build.kit = kit
    build.frame = frame
    return build


# ---- 미 부인 (2026-12-03) ----------------------------------------------------------------------------------------
# 26장 당양, the burnt village: 유비's wife, 미축's sister, a lady of a rich 서주 house in flight. A Han 深衣 to the
# floor: the robe (kit cloth) with a dark border (緣, kit 'trim') at the hem and along the collar crossing the chest
# over an ivory inner collar (kit scarf), silk shoes (kit 'shoes') peeping under the hem, wide sleeves hanging from the forearms, a sash with its ends hanging in front,
# hands folded in the sleeves while she stands and walks; the whole body a tenth slimmer than the men's (LADY_SLIM).
# Her 2D head: black hair combed smooth over the ears into a high bun on the back of the crown, a gold pin through the
# bun (one extra row on top: crest 1). Poses: greet (hands raised in the sleeves, a small bow: her action), lean
# (sitting on the ground, leaning back against a wall behind her, the near knee drawn up, the far, hurt leg stretched
# out, hands in her lap), lean_baby (the same, 아두 held to her chest as cradle() holds him) and rise (half risen on
# one knee, a hand out on the wall).
LADY_HAIR = {
    'SW': ['.......000...',
           '......0ghg0..',
           '.....0ghggf0.',
           '.ml000gggff0.',
           '...0ll0fff0l.',
           '..0ghgg000f0.',
           '.0ghhggggff0.',
           '.0gggggggff0.',
           '.0iiiiiiff0f0',
           '.0j0jj0iff0f0',
           '.0j0jj0iff0f0',
           '..0jjjjiif0..',
           '...0iiii00...'],
    'NW': ['.......000...',
           '......0ghg0..',
           '.....0ghggf0.',
           '...m0lgggff0l',
           '...00ggfff00.',
           '..0ghgg0000f0',
           '.0ghhggggfff0',
           '.0i0ggggffff0',
           '.0j0fgggfff0.',
           '.0i0fffffff0.',
           '..00ffffff00.',
           '...0fffff0...',
           '....00000....'],
}
LADY_HAIR.update(S=LADY_HAIR['SW'], W=LADY_HAIR['SW'], N=LADY_HAIR['NW'])
LADY_HEAD = Hd.heads(LADY_HAIR, crest=1)
LADY_SLIM = .9  # width and depth against the men's body
FOLDED = dict(hands=[[-.06, -.42, 1.02], [.08, -.4, 1.04]], elbows=[[-.46, -.2, 1.12], [.46, -.2, 1.12]])


def lady_parts(p, kit, how):
    """Robe parts beyond units.soldier: the skirt (how: 'stand' to the floor, 'sit' pooled round the hips and over
    the legs on the ground, 'kneel' over the thighs and trailing behind) with its border, the wide sleeves and the
    crossing collar."""
    T, k = U.transform(p), U.KITS[kit]
    robe, trim = k['cloth'], k['trim']
    m.meshes = []
    for foot in p['feet']:  # silk shoes over the soldier's boots, so the toes show under the dark border
        m.ell(V(foot) + [0, -.05, 0], [.15, .22, .115], k['shoes'])
    if how == 'stand':
        m.ell(T([0, -.01, .5]), [.41, .32, .44], robe)
        m.ell(T([0, -.01, .13]), [.46, .37, .13], trim)
    else:
        for i, sx in enumerate((-.22, .22)):
            hip, knee, foot = T([sx, 0, .77]), V(p['knees'][i]), V(p['feet'][i])
            ankle = foot + [0, .17, .08]  # the shoe stays out of the skirt
            m.rod(hip, knee, .21, robe)
            m.rod(knee, ankle, .18, robe)
            m.ell(ankle, [.2, .12, .19], trim)
        if how == 'sit':
            m.ell(T([0, .03, .82]), [.48, .4, .2], robe)
        else:
            m.ell(T([0, .04, .78]), [.46, .36, .28], robe)
            m.ell(V([0, .34, .11]), [.42, .4, .11], trim)
    for i in range(2):
        el, ha = T(p['elbows'][i]), T(p['hands'][i])
        m.ell((el + ha)/2 + V([0, .02, -.1]), [.17, .18, .21], robe)  # the sleeve hanging under the forearm
    m.rod(T([.16, -.25, 1.46]), T([-.16, -.3, 1.06]), .055, trim)  # the collar crossing the chest (右衽)
    return m.meshes


def lady(kit):
    """미 부인's scene sheet builder: idle and walk (hands folded in the sleeves), greet (the action) and the rest
    poses lean, lean_baby and rise. lean_baby carries two heads (fr['heads']): hers and the baby's face."""
    rows = ['idle', 'walk', 'greet', 'lean', 'lean_baby', 'rise', 'sit']

    def build(row, f, style=None):
        name = rows[row]
        how = 'stand'
        if name in ('idle', 'walk', 'greet'):
            p = U.pose(1 if name == 'walk' else 0, f)
            p.update(copy.deepcopy(C.REST))
            p.update(copy.deepcopy(FOLDED))
            p['bob'] = U.pose(1, f)['bob'] if name == 'walk' else [0, .02, 0, -.01][f]
            if name == 'greet':
                p['hands'] = [[x, y - .04, z + .14] for x, y, z in p['hands']]
                p['lean'], p['bob'] = -.14, -.02
        elif name == 'sit':
            how = 'sit'
            p = standing()
            p.update(copy.deepcopy(FOLDED))
            p['bob'], p['lean'] = -.48, .04
            p['knees'] = [[-.22, -.52, .34], [.22, -.52, .34]]
            p['feet'] = [[-.22, -.62, .08], [.22, -.62, .08]]
        elif name in ('lean', 'lean_baby'):
            how = 'sit'
            p = standing()
            p['bob'], p['lean'] = -.62, .3  # on the ground, the back laid against the wall behind
            p['knees'] = [[-.24, -.55, .17], [.24, -.42, .56]]  # the far (hurt) leg out straight, the near knee up
            p['feet'] = [[-.26, -1.0, .1], [.24, -.66, .1]]
            p['hands'] = [[-.1, -.42, 1.0], [.12, -.4, 1.0]]
            p['elbows'] = [[-.44, -.15, 1.1], [.44, -.15, 1.1]]
            if name == 'lean_baby':
                p['hands'] = [[0, -.46, 1.15], [.28, -.42, 1.2]]
                p['elbows'] = [[-.46, -.22, 1.12], [.5, -.12, 1.18]]
        else:  # rise
            how = 'kneel'
            p = one_knee_pose()
            p['lean'] = -.1
            p['hands'] = [[-.2, -.34, .92], [.66, .26, 1.62]]  # one on the knee, one out on the wall
            p['elbows'] = [[-.48, -.14, 1.1], [.6, .08, 1.36]]
        faces, head = U.soldier(p, kit, weapon=False)
        faces = list(faces) + lady_parts(p, kit, how)
        out = U.result(faces, head, 0, f)
        if name == 'lean_baby':
            held, face = placed_baby(U.transform(p)([-.05, -.44, 1.2]), roll=-.75, pitch=.15, yaw=math.pi/2)
            out['faces'] += held
            out['heads'] = [(out['head'], None, out['face']), (face, HELD_FACE, 'normal')]
        return out
    out = scaled(build, LADY_SLIM, 1)
    out.rows, out.kit, out.frame = rows, kit, frame
    return out


U.KITS['lady_mi_civ'] = L.kit(cloth=U.RED, guard=U.RED, tabard=U.GOLD, scarf=C.WHITE, scarf_tail=.06, trim=U.BROWN,
                              shoes=U.GOLD)
