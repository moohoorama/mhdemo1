"""장수 전용 키트: 조조(친위대 + 관모), 여포(중기병 + 방천화극), 원소(친위대 + 금투구), 조운(은빛 갑옷 기병),
손견(두건 쓴 경기병), 헌제(바닥에 끌리는 도포의 서생), 원술(가는 몸에 금 문양의 도보 장수),
조운·원소의 다른 기병 계열(경기병·중기병·친위대) 시트.

Each unit reuses an existing kit and changes the head (2D grids below), the armour or the body:
- heads: the S view is slimmed by one interior column per side so the face is as narrow as the 경기병's; the iron
  helmet's 'n' highlight is merged into 'm' (the horse coat owns the key 'n' here); hair and beards use the hair keys
  7 8 9 (hair1-3; the beard is the lightest, hair1); the red plume, crown and gold trim use k l m (themeC).
- 조조·조운 (검): the same 조조 / 조운 with a straight sword instead of the spear. It reuses the 관우 mount code: units.glaive_at is
  replaced by a sword drawn from the same hand/direction/side (so the 언월도 횡베기 swing and its arc follow it) and the
  weapon reach is cut to about 2/3 of the glaive's, still longer than the rider's arm so it reads as reaching the enemy.
- 여포 (활): horse_archer's bow, quiver and shot poses on 여포's heavy armour and barding, with 여포's head.
- 조조/원소: royal_guard with its faction crest above the helmet removed (cap) or halved (원소; a third of it from the front).
- 조운: rider with the 중기병's cuirass, pauldrons, vambraces and short cloak but no barding on the horse.
- 헌제: the 서생 body with a robe that trails on the floor.
- 원술: infantry body squeezed to 78% width with gold embroidery (hem ring, medallion, collar band, dots, cuffs) and
  the tall faction crest moved over from 원소.
- 조운 경기병·친위대, 원소 경기병·중기병: the same head on the light rider, or on the 친위대 (crest dropped, his plume
  stands) / 중기병 kit, so the sheet changes with the class (Look.Sprites).
Colours (horse coat, silver steel, hair, plume) are set per tag with grid.py colors after the conversion.
"""
import numpy as np

import grid3d_mounted as M
from mounted_kits import heavy_cavalry as HC, horse_archer as HA, royal_guard as RG, scholar as SC
from story_heads import bearded as story_bearded

G, U, Hd, B, Bl = M.G, M.U, M.Hd, M.B, M.Bl
m = G.m
BLUE, LIGHT_BLUE, GOLD = U.BLUE, U.LIGHT_BLUE, U.GOLD
HAIR_KEYS = {'f': '8', 'g': '9'}


# ---- head grids ----------------------------------------------------------------------------
def slim_rows(rows, n=1):
    """Take n interior pixels off each side of every wide row (outline and shading stay), keep the width."""
    out = []
    for r in rows:
        xs = [i for i, c in enumerate(r) if c != '.']
        if not xs or xs[-1] - xs[0] < 8 + 2 * (n - 1):
            out.append(r)
            continue
        a, b = xs[0], xs[-1]
        drop = set(range(a + 2, a + 2 + n)) | set(range(b - 1 - n, b - 1))
        out.append('.' * n + ''.join(c for i, c in enumerate(r) if i not in drop) + '.' * n)
    return out


def slim(grids, n=1):
    return {d: (slim_rows(r, n) if d == 'S' else r) for d, r in grids.items()}


def bearded(grids, kind, keep=None):
    out = {}
    for d, r in grids.items():
        r = Hd.beard(r, 'ij', kind)
        out[d] = r[:keep] if keep else r
    return out


def recolor(grids, mapping):
    return {d: Hd.recolor(r, mapping) for d, r in grids.items()}


def put(grid, points, ch):
    g = [list(r) for r in grid]
    for y, x in points:
        g[y][x] = ch
    return [''.join(r) for r in g]


IRON_GOLD = {**Hd.GOLD_IRON, '5': 'm'}
GOLD_IRON = recolor(Hd.IRON, IRON_GOLD)
GOLD_CAP = {d: Hd.recolor(Hd.flat_cap(r), {'b': 'Y'}) for d, r in GOLD_IRON.items()}
CAP = {d: [(r.replace('m', 'Y') if y != 3 else r.replace('2', 'X')) for y, r in enumerate(Hd.gwanmo(rows, 4))]
       for d, rows in Hd.HAIR.items()}

CAOCAO = recolor(bearded(slim(CAP), 'bristle'), {**HAIR_KEYS, '1': '7'})
DONGZHUO = recolor(bearded(slim(CAP), 'bushy'), {**HAIR_KEYS, '1': '7'})
LUBU = Hd.crested(slim(GOLD_IRON), Hd.FEATHERS)
YUANSHAO = bearded(slim(GOLD_IRON), 'goatee')
SUNJIAN = recolor(bearded(slim(Hd.TOPKNOT), 'bristle'), {**HAIR_KEYS, '1': '7'})

# Zhao Yun: silver helmet with a red brow band; the plume rises from the crown and runs down the back of the head
# (a rough 2-3px feather, dark red and red alternating). Side views: T = the helmet's top outline row, band = the brow row.
SIDE = {'SW': (3, 6), 'W': (2, 5), 'NW': (2, 5)}
TUFT = [(-2, 7), (-2, 8), (-1, 6), (-1, 7), (-1, 8), (0, 6), (0, 7), (0, 8)]
RIDGE = [(1, 7), (1, 8), (1, 9), (2, 8), (2, 9), (2, 10), (3, 9), (3, 10), (3, 11), (4, 10), (4, 11), (5, 11), (6, 11)]
FRONT_BACK = {'S': ([(0, 6), (1, 6), (1, 7)] + [(y, x) for y in range(2, 6) for x in (5, 6, 7)], 5),
              'N': ([(0, 6), (1, 6), (2, 6), (1, 7)] + [(y, x) for y in range(3, 11) for x in (5, 6, 7)], 5)}


def feather(y, x):
    return 'l' if (x + y) % 2 == 0 else 'k'


def side_plume(rows, d):
    """Round the helmet's back-top corner (a square block otherwise), then paint the plume with its outline."""
    T, band = SIDE[d]
    g = [list(r) for r in rows]
    for y in range(T - 2, T):
        g[y] = ['.'] * 13
    g[T] = ['0' if c == 'b' else c for c in g[T]]
    g[T][10] = g[T][11] = '.'
    g[T + 1][11] = g[T + 1][12] = '.'
    g[T + 1][10] = '0'
    g[T + 2][12] = '.'
    g[T + 2][11] = '0'
    g[band] = ['l' if c == '3' else c for c in g[band]]
    cells = [(T + dy, x) for dy, x in TUFT + RIDGE]
    for y, x in cells:
        g[y][x] = feather(y, x)
    g[T - 2][7] = 'm'
    for y, x in cells:
        for dy, dx in ((1, 0), (-1, 0), (0, 1), (0, -1)):
            ny, nx = y + dy, x + dx
            if 0 <= ny < len(g) and 0 <= nx < 13 and g[ny][nx] == '.':
                g[ny][nx] = '0'
    return [''.join(r) for r in g]


def zhaoyun_head(grids):
    out = {}
    for d, rows in grids.items():
        if d in SIDE:
            out[d] = side_plume(rows, d)
            continue
        pts, band = FRONT_BACK[d]
        g = [list(r.replace('3', 'l') if y == band and d != 'N' else r) for y, r in enumerate(rows)]
        for y, x in pts:
            g[y][x] = feather(y, x)
        g[pts[0][0]][pts[0][1]] = 'm'
        out[d] = [''.join(r) for r in g]
    return out


ZHAOYUN = zhaoyun_head(slim(Hd.IRON))


def mianguan(grids):
    """Emperor's crown: a flat gold-trimmed board on top, bead strands (iron1) hanging at the sides (front) or the back."""
    tops = {
        'S': ['..000000000..', '.0lllllllll0.', '.0kkkkkkkkk0.', '..0ggggggg0..'],
        'SW': ['...000000000.', '..0lllllllll0', '..0kkkkkkkkk0', '...00ggggg00.'],
        'W': ['..000000000..', '.0lllllllll0.', '.0kkkkkkkkk0.', '...00gggggg00'],
        'NW': ['...000000000.', '..0lllllllll0', '..0kkkkkkkkk0', '...00ggggg00.'],
        'N': ['..000000000..', '.0lllllllll0.', '.0kkkkkkkkk0.', '..0ggggggg0..'],
    }
    beads = {'S': [(y, x) for y in range(3, 9) for x in (1, 11)],
             'SW': [(y, x) for y in range(3, 9) for x in (2, 11)],
             'W': [(y, x) for y in range(3, 9) for x in (1, 11)],
             'NW': [(y, x) for y in range(3, 8) for x in (4, 6, 8)],
             'N': [(y, x) for y in range(3, 8) for x in (4, 6, 8)]}
    return {d: put(tops[d] + rows[4:], beads[d], '5') for d, rows in grids.items()}


XIANDI = recolor(mianguan(Hd.CROWN), HAIR_KEYS)

# Yuan Shu: gold cap, a one-row chin beard, a narrow face; the non-frontal views lose two interior columns and a dome row
SHRINK = {'SW': ((5, 8), 5), 'W': ((5, 9), 4), 'NW': ((6, 9), 4), 'N': ((4, 8), 5)}


def shrink(grids):
    out = {}
    for d, rows in grids.items():
        if d not in SHRINK:
            out[d] = rows
            continue
        cols, row = SHRINK[d]
        rows = [r for i, r in enumerate(rows) if i != row]
        rows = ['.' + ''.join(c for i, c in enumerate(r) if i not in cols) + '.' for r in rows]
        out[d] = ['.' * 13] + rows
    return out


YUANSHU = bearded(shrink(slim(GOLD_CAP, 2)), 'goatee', keep=13)


# ---- bodies --------------------------------------------------------------------------------
_ROYAL_ARMOUR = RG.rider_armour


def royal_armour(crest):
    """royal_guard's armour with the faction crest above the 2D helmet dropped (crest False) or halved ('half')."""
    def armour(p):
        _ROYAL_ARMOUR(p, crest=False)
        if crest == 'half':
            T = U.transform(p)
            t = U.VIEW['t']
            k = .4 if t is not None and abs(t[1]) > .9*np.hypot(t[0], t[1]) else 1  # from the front the 2D tuft adds to it
            m.rod(T([0, .02, 2.52]), T([0, .02 + .03*k, 2.52 + .16*k]), .09, BLUE)
            m.ell(T([0, .08, 2.52 + .24*k]), [.11, .15, .07*k], LIGHT_BLUE)
            m.ell(T([0, .02, 2.5]), [.11, .12, .06], GOLD)
    return armour


def hair_tags():
    M.KEY2TAG.update({'7': 'g', '8': 'h', '9': 'i'})


def make_caocao():
    M.UNITS['royal_guard']()
    RG.rider_armour = royal_armour(False)
    hair_tags()
    return M.rider_build(RG.KIT), M.Hd.heads(CAOCAO)


BLADE, EDGE = '#8a96a6', '#c3ccd8'  # a dull grey blade (iron3/iron2 tags) with a paler edge (iron2/iron1)


def sword_at(hand, d, side):
    """Straight sword for the glaive's slot (units.glaive_at): grip, gold guard, tapering blade 1.35 long."""
    m.rod(hand - d*.15, hand + d*.12, .05, U.SHAFT)
    base = hand + d*.17
    m.rod(base - side*.2, base + side*.2, .05, GOLD)
    tip, mid = base + d*1.35, base + d*.85
    m.poly([base - side*.09, mid - side*.1, tip, mid + side*.14, base + side*.09], BLADE)
    m.poly([base, mid, tip, mid + side*.14, base + side*.09], EDGE)


def swordsman(inner):
    """Swap the glaive for the sword (shorter reach, same swing) and make the sweep the default attack."""
    U.MOUNT_REACH['glaive'] = (.45, 1.5)
    U.glaive_at = sword_at
    M.R.add_ramps({BLADE: '2334', EDGE: '3445'})
    U.WEAPON_COLORS.update({BLADE, EDGE})

    def build(row, f, style=None):
        return inner(row, f, style or 'glaive_sweep')
    return build


def make_caocao_sword():
    M.UNITS['royal_guard']()
    RG.rider_armour = royal_armour(False)
    hair_tags()
    return swordsman(M.rider_build(RG.KIT, weapon='glaive')), M.Hd.heads(CAOCAO)

def lubu_steel():
    """The halberd's blades, spear point and crescent in the hair tags (set to bright steel on the sheet): 여포's iron
    tags are his near-black armour, so steel drawn in them came out as an outline only. The plume root that used
    hair2 moves to horseMane2, the same dark red."""
    hair_tags()
    M.KEY2TAG['b'] = 'z'
    M.R.add_ramps({'#d6e7ec': '9877'})


def make_lubu():
    M.UNITS['heavy_cavalry']()
    lubu_steel()
    return M.rider_build(HC.KIT, weapon='halberd'), M.Hd.heads(LUBU, crest=Hd.FEATHER_ROWS)


def make_lubu_unarmed():
    """여포 on 적토마 with empty hands: the story scene where he has flung his halberd into the ground."""
    M.UNITS['heavy_cavalry']()
    lubu_steel()
    return M.rider_build(HC.KIT, weapon='none'), M.Hd.heads(LUBU, crest=Hd.FEATHER_ROWS)


LUBU_FOOT_KIT = 'hero_lubu_foot'


def make_lubu_foot():
    """도보 여포 (방천화극): 말에서 내린 여포 — 금투구·꿩깃, 철갑·금어깨·붉은 망토, 방천화극 6동작 8방향."""
    lubu_steel()
    U.KITS[LUBU_FOOT_KIT] = dict(cloth=U.STEEL, robe=U.RED, guard=U.BLUE, shoulder=U.GOLD,
                                 tabard=U.GOLD, shield=False, weapon='spear')
    orig_soldier = U.soldier

    def halberd_soldier(p, kit, weapon=True):
        faces, head = orig_soldier(p, kit, False)
        if kit != LUBU_FOOT_KIT:
            return faces, head
        T = U.transform(p)
        # Crimson cape down his back (matching lubu_noncombat)
        m.box(T([0, .29, 1.03]), [.7, .05, .84], U.BROWN)
        m.box(T([0, .22, 1.42]), [.7, .12, .1], U.BROWN)
        if weapon:
            hand = T(p['hands'][1])
            d = M.A.unit(T(p.get('weapon_dir', [0, -.35, .94])) - T([0, 0, 0]))
            side = U.facing(d) * .1
            # Sky Piercer (방천화극) shaft, spear tip, twin crescent blades, gold collar & red tassel
            m.rod(hand - d*.65, hand + d*1.65, .045, '#966131')
            tip, base = hand + d*2.15, hand + d*1.70
            m.poly([base - side*1.2, tip, base + side*1.2, base - d*.06], '#d6e7ec')
            ts = np.linspace(0, 1, 7)
            bulge = [np.sin(np.pi * t) for t in ts]
            for s_ in (1, -1):
                inner = [base - d*.3 + d*.5*t + side*s_*(1.0 + .9*b) for t, b in zip(ts, bulge)]
                outer = [base - d*.3 + d*.5*t + side*s_*(1.0 + 3.4*b) for t, b in zip(ts, bulge)]
                U.strip(inner, outer, '#d6e7ec')
            m.rod(base - d*.38, base - d*.26, .065, GOLD)
            m.ell(base - d*.48, [.09, .09, .12], U.RED)
        return m.meshes, head

    U.soldier = halberd_soldier
    inner, block = U.foot_unit(LUBU_FOOT_KIT), Bl.foot(LUBU_FOOT_KIT)

    def build(row, f, style=None):
        return block(f, Bl.SELECTED) if row == B.BLOCK else inner(row, f, style)
    return build, M.Hd.heads(LUBU, crest=Hd.FEATHER_ROWS)


def make_liubei_mounted():
    """유비 riding (story scenes): his scene robe (the white coat, gold shoulders, leather belt, white inner collar of
    civilian.py's chosen look, as civ3d.py dresses it) on the light rider, his black topknot under the small gold
    crown and goatee; no weapon."""
    import civilian as C
    hair_tags()
    _, walk, _ = C.LOOKS['liubei'][C.SELECTED['liubei']]
    kit = walk.kit + '_rider'
    # on horseback the long robe covers most of him: coat and robe are white (his chosen look), not the team colour
    U.KITS[kit] = dict(U.KITS[walk.kit], shoulder=U.GOLD, tabard=U.BROWN, scarf=C.WHITE, scarf_tail=.12)
    import scene_people as SP
    for part in ('cloth', 'robe', 'guard'):  # IVORY is the hero robe colour that converts to themeB (white on his sheet)
        U.KITS[kit][part] = SP.IVORY
    crown = {d: [''.join(r) for r in rows] for d, rows in C.SMALL_CROWN.items()}  # its crown row comes as a list
    head = recolor(bearded(slim(crown), 'goatee'), {**HAIR_KEYS, '1': '7'})
    return M.rider_build(kit, weapon='none'), M.Hd.heads(head)


def twin_sword_at(hand, d, side):
    """Mounted twin sword (쌍고검): grip, gold guard, tapering bright steel blade 1.15 long."""
    m.rod(hand - d*.14, hand + d*.1, .048, U.SHAFT)
    base = hand + d*.14
    m.rod(base - side*.18, base + side*.18, .048, GOLD)
    tip, mid = base + d*1.15, base + d*.72
    m.poly([base - side*.08, mid - side*.09, tip, mid + side*.13, base + side*.08], '#bad9f1')
    m.poly([base, mid, tip, mid + side*.13, base + side*.08], '#e5f4ff')


MOUNTED_TWIN_ATTACK = dict(
    name='기마 쌍검 교차 베기', effect='arc',
    frames=[
        dict(hand=[-.72, .12, 1.4], dir=[-.55, .45, .7],
             off=[.72, .12, 1.35], off_dir=[.55, .45, .7], lean=.08),
        dict(hand=[-.82, .35, 1.72], dir=[-.5, .5, .7],
             off=[.82, .35, 1.65], off_dir=[.5, .5, .7], lean=.26, bob=.05, rear=.12),
        dict(hand=[.22, -.8, 1.22], dir=[.82, -.5, -.15],
             off=[-.22, -.8, 1.42], off_dir=[-.82, -.5, -.05], lean=-.38, shift=-.15),
        dict(hand=[.4, -.45, 1.2], dir=[.9, .2, -.12],
             off=[-.4, -.45, 1.35], off_dir=[-.9, .2, -.05], lean=-.2, shift=-.1),
    ],
    via=[
        dict(hand=[-.8, -.2, 1.5], dir=[-.9, -.15, .3],
             off=[.8, -.2, 1.52], off_dir=[.9, -.15, .3]),
        dict(hand=[-.35, -.75, 1.32], dir=[-.35, -.9, .05],
             off=[.35, -.75, 1.45], off_dir=[.35, -.9, .1]),
        dict(hand=[.0, -.85, 1.25], dir=[.35, -.92, -.08],
             off=[.0, -.85, 1.42], off_dir=[-.35, -.92, -.02]),
    ],
)

MOUNTED_TWIN_BLOCK = [
    dict(hand=[-.3, -.42, 1.48], dir=[.78, -.08, .62], off=[.3, -.42, 1.48], off_dir=[-.78, -.08, .62], lean=.04),
    dict(hand=[-.28, -.46, 1.54], dir=[.8, -.06, .6], off=[.28, -.46, 1.54], off_dir=[-.8, -.06, .6], lean=.1, rear=.05),
    dict(hand=[-.26, -.4, 1.58], dir=[.82, -.04, .58], off=[.26, -.4, 1.58], off_dir=[-.82, -.04, .58], lean=.24, rear=.14, shift=.14),
    dict(hand=[-.32, -.42, 1.45], dir=[.75, -.1, .65], off=[.32, -.42, 1.45], off_dir=[-.75, -.1, .65], lean=.1),
]


def make_liubei_mounted_sword():
    """유비 riding in combat with twin swords (쌍고검): based on liubei_mounted (ivory robe, gold shoulders, leather belt,
    white collar, small gold crown & goatee), wielding twin steel swords in all 8 directions and all 6 animations."""
    import civilian as C
    hair_tags()
    # Robe uses dedicated 3-shade ivory ramp (~ } | -> themeB1/2/3 = p q r) so iron1/2/3 stay bright steel for the twin swords
    ROBE_IVORY = '#e9dcb8'
    U.RAMPS[ROBE_IVORY] = '~~}|'
    M.R.COLOR.update({'~': (233, 220, 184), '}': (198, 180, 138), '|': (135, 118, 79)})
    M.R.add_ramps(U.RAMPS)
    M.KEY2TAG.update({'~': 'p', '}': 'q', '|': 'r', M.MOUTH: 'h'})

    _, walk, _ = C.LOOKS['liubei'][C.SELECTED['liubei']]
    kit = walk.kit + '_rider_twin'
    U.KITS[kit] = dict(U.KITS[walk.kit], cloth=ROBE_IVORY, robe=ROBE_IVORY, guard=ROBE_IVORY,
                       shoulder=U.GOLD, tabard=U.BROWN, scarf=ROBE_IVORY, scarf_tail=.12)
    U.MOUNT_REACH['twin_sword'] = (.3, 1.32)
    M.A.SPEAR['mounted_twin'] = MOUNTED_TWIN_ATTACK
    M.A.SPEAR['block_mounted_twin'] = dict(name='기마 쌍검 막기', effect='none', frames=MOUNTED_TWIN_BLOCK)

    orig_rider_pose = U.rider_pose
    orig_cavalry = U.cavalry

    def rider_pose(row, f, k=None):
        p = orig_rider_pose(row, f, k)
        if k is not None:
            if 'off' in k:
                p['hands'][1] = list(k['off'])
                p['elbows'][1] = ((U.V([.4, 0, 1.42]) + U.V(k['off']))/2 + [.18, 0, -.06]).tolist()
        elif row in (0, 1):
            # Both hands hold swords cleanly above the horse's neck/shoulders so both show in all 8 directions
            p['hands'][0] = [-.52, -.24, 1.08]
            p['elbows'][0] = [-.52, .04, 1.22]
            p['hands'][1] = [.54, -.1, 1.08]
            p['elbows'][1] = [.52, .06, 1.22]
        elif row == 3:  # hit: both hands out slightly on recoil
            p['hands'][0] = [-.56, -.15, 1.15]
            p['hands'][1] = [.56, -.1, 1.15]
        elif row == 4:  # exhausted: hunched over horse, both hands holding swords at the sides
            p['hands'][0] = [-.52, -.32, .88]
            p['hands'][1] = [.52, -.32, .88]
        return p

    def off_spear_points(k, reach=1.0):
        p = rider_pose(U.ATTACK, 0, k)
        hand = U.transform(p)(p['hands'][1])*.8 + U.RIDER_OFFSET
        d = M.A.unit(k['off_dir'])
        inner, tip = U.MOUNT_REACH['twin_sword']
        move = U.horse_move(k.get('rear', 0), k.get('shift', 0))
        return move(hand), move(hand + d*inner), move(hand + d*tip*reach)

    def twin_cavalry(row, f, style=None, kit=kit, coat='dot', weapon='none'):
        style = style or 'mounted_twin'
        is_block = style == 'block_mounted_twin'
        k = M.A.SPEAR[style]['frames'][f] if row == U.ATTACK else None
        # Render rider + horse unarmed first, then draw both steel swords in world space before horse_move
        res = orig_cavalry(row, f, style=style, kit=kit, coat=coat, weapon='none')
        p = rider_pose(row, f, k)
        bounce = [.08, 0, .14, .03][f] if row == 1 else 0
        off = U.V([0, .12, 1.2 + bounce])
        T = U.transform(p)
        h0 = T(p['hands'][0])*.8 + off
        h1 = T(p['hands'][1])*.8 + off
        if k is not None:
            d0 = M.A.unit(k['dir'])
            d1 = M.A.unit(k['off_dir'])
            if is_block:
                s0, s1 = U.facing(d0), U.facing(d1)
            else:
                s0 = M.A.unit(np.cross(d0, [0, 0, 1])) if abs(d0[2]) < .9 else U.V([1., 0, 0])
                s1 = M.A.unit(np.cross(d1, [0, 0, 1])) if abs(d1[2]) < .9 else U.V([1., 0, 0])
        elif row == 4:  # exhausted
            d0 = M.A.unit([-.45, -.4, -.35])
            d1 = M.A.unit([.55, -.35, -.3])
            s0, s1 = U.facing(d0), U.facing(d1)
        else:  # idle, walk, hit
            d0 = M.A.unit([-.25, -.28, .92])
            d1 = M.A.unit([.68, .08, .72])
            s0, s1 = U.facing(d0), U.facing(d1)

        m.meshes = []
        twin_sword_at(h0, d0, s0)
        twin_sword_at(h1, d1, s1)
        swords = m.meshes
        if k is not None:
            move = U.horse_move(k.get('rear', 0), k.get('shift', 0))
            swords = [(move(v), c) for v, c in swords]
        res['faces'] = res['faces'] + swords

        if k is not None and not is_block and f >= 2:
            spec = M.A.SPEAR[style]
            frames = spec['frames']
            keys = M.A.sample(M.A.swing_path(spec), 4, U.lerp_key)
            if f == 3:
                keys = keys[-6:] + M.A.sample([frames[2], frames[3]], 3, U.lerp_key)[1:]
            pts0 = [U.spear_points(kk, 1.1, 'twin_sword') for kk in keys]
            pts1 = [off_spear_points(kk, 1.1) for kk in keys]
            al = 1 if f == 2 else .45
            res['effects'] = [M.A.arc([(i, t) for _, i, t in pts0], alpha=al),
                              M.A.arc([(i, t) for _, i, t in pts1], alpha=al)]
        return res

    U.rider_pose = rider_pose

    def build(row, f, style=None):
        if row == B.BLOCK:
            res = twin_cavalry(U.ATTACK, f, style='block_mounted_twin')
            res['effects'] = []
            res['face'] = 'normal'
            return res
        return twin_cavalry(row, f, style=style or 'mounted_twin')

    crown = {d: [''.join(r) for r in rows] for d, rows in C.SMALL_CROWN.items()}
    head = recolor(bearded(slim(crown), 'goatee'), {**HAIR_KEYS, '1': '7'})
    return build, M.Hd.heads(head)


def make_lubu_bow():
    M.UNITS['heavy_cavalry']()
    M.KEY2TAG[M.MOUTH] = 'h'
    cavalry = HA.archer_cavalry(U.cavalry)
    U.cavalry = cavalry
    block = Bl.rider(kit=HC.KIT, coat='dot', weapon='none')

    def build(row, f, style=None):
        if row == B.BLOCK:
            return block(f, Bl.SELECTED)
        return cavalry(row, f, style, kit=HC.KIT)
    return build, M.Hd.heads(LUBU, crest=Hd.FEATHER_ROWS)


def make_yuanshao():
    M.UNITS['royal_guard']()
    RG.rider_armour = royal_armour('half')
    return M.rider_build(RG.KIT), M.Hd.heads(YUANSHAO, Hd.PLUME)


SILVER_KIT = 'rider_silver'


def silver_rider():
    """The 중기병's cuirass, pauldrons, vambraces and short cloak on the light rider, without barding on the horse."""
    U.KITS[SILVER_KIT] = dict(U.KITS['rider'], shoulder=BLUE)
    soldier = U.soldier

    def silver_soldier(p, k, weapon=True):
        out = soldier(p, k, weapon)
        if k == SILVER_KIT:
            HC.rider_armour(p)
        return out

    U.soldier = silver_soldier


def make_zhaoyun():
    silver_rider()
    return M.rider_build(SILVER_KIT), M.Hd.heads(ZHAOYUN)


def make_zhaoyun_sword():
    silver_rider()
    return swordsman(M.rider_build(SILVER_KIT, weapon='glaive')), M.Hd.heads(ZHAOYUN)

def make_sunjian():
    hair_tags()
    return M.rider_build('rider'), M.Hd.heads(SUNJIAN, Hd.BAND)


def make_xiandi():
    body = SC.body

    def long_body(p):
        T = body(p)
        m.ell(T([0, -.01, .4]), [.47, .35, .46], SC.ROBE)
        m.ell(T([0, .0, .14]), [.56, .43, .2], SC.ROBE)
        m.ell(T([0, -.02, .05]), [.62, .5, .08], LIGHT_BLUE)
        return T

    SC.body = long_body
    build, _ = M.UNITS['scholar']()
    return build, M.Hd.heads(XIANDI)


YUANSHU_KIT = 'hero_yuanshu'


def make_yuanshu():
    U.KITS[YUANSHU_KIT] = dict(cloth=BLUE, tabard=LIGHT_BLUE, guard=GOLD, robe=BLUE, shield=False, weapon='sword')
    soldier = U.soldier

    def ornate_soldier(p, kit, weapon=True):
        faces, head = soldier(p, kit, weapon)
        if kit != YUANSHU_KIT:
            return faces, head
        m.meshes = [(v*[.78, 1, 1], c) for v, c in faces]
        T = U.transform(p)
        m.ell(T([0, -.01, .3]), [.32, .24, .05], GOLD)
        m.ell(T([0, -.27, 1.2]), [.1, .04, .1], GOLD)
        m.rod(T([-.1, -.27, 1.5]), T([.04, -.3, 1.08]), .045, GOLD)
        for z in (.45, .62, .8):
            for x in (-.13, .0, .13):
                m.ell(T([x, -.29, z]), [.035, .03, .035], GOLD)
        m.rod(T([0, .02, 2.2]), T([0, .08, 2.63]), .09, BLUE)
        m.ell(T([0, .12, 2.7]), [.11, .15, .14], LIGHT_BLUE)
        m.ell(T([0, .02, 2.18]), [.11, .12, .06], GOLD)
        for i in range(2):
            el, ha = T(p['elbows'][i]), T(p['hands'][i])
            m.ell(el*.35 + ha*.65, [.12, .12, .12], GOLD)
            m.ell(T([(-.32 if i == 0 else .32), 0, 1.42]), [.12, .12, .1], GOLD)
        return m.meshes, head

    U.soldier = ornate_soldier
    inner, block = U.foot_unit(YUANSHU_KIT), Bl.foot(YUANSHU_KIT)

    def build(row, f, style=None):
        return block(f, Bl.SELECTED) if row == B.BLOCK else inner(row, f, style)
    return build, M.Hd.heads(YUANSHU)


ZHANGLIAO_KIT = 'rider_zhangliao'
# 장료 (his scene sheet, civ3d.py): the dark iron helmet with the team plume and a goatee in hair2
ZHANGLIAO = recolor(story_bearded(slim({d: Hd.recolor(r, Hd.DARK_IRON) for d, r in Hd.IRON.items()}), 'goatee', 'g'),
                    {'g': '8'})


def make_zhangliao():
    """장료: his scene look on the light rider — team tunic, a navy coat over the thighs (RED -> themeB), steel
    guards, a leather belt — with a crescent glaive (언월도, as in his portrait) swung like 관우's."""
    hair_tags()
    U.KITS[ZHANGLIAO_KIT] = dict(U.KITS['rider'], robe=U.RED, tabard=U.BROWN)
    inner = M.rider_build(ZHANGLIAO_KIT, weapon='glaive')

    def build(row, f, style=None):
        return inner(row, f, style or 'glaive_sweep')
    return build, M.Hd.heads(ZHANGLIAO, Hd.PLUME)


# ---- the same heroes in the other classes of their line (경기병 -> 중기병 -> 친위대) ---------------------
def make_zhaoyun_light():
    return M.rider_build('rider'), M.Hd.heads(ZHAOYUN)


def make_zhaoyun_royal():
    M.UNITS['royal_guard']()
    RG.rider_armour = royal_armour(False)  # his own plume, no faction crest
    return M.rider_build(RG.KIT), M.Hd.heads(ZHAOYUN)


def make_yuanshao_light():
    return M.rider_build('rider'), M.Hd.heads(YUANSHAO, Hd.PLUME)


def make_yuanshao_heavy():
    M.UNITS['heavy_cavalry']()
    return M.rider_build(HC.KIT), M.Hd.heads(YUANSHAO, Hd.PLUME)


DONGZHUO_KIT = 'rider_dongzhuo'


def make_dongzhuo_mounted():
    """동탁 기마: 친위대 갑옷(왕관 문양 없음, 두툼한 체형) + 덥수룩한 수염 관모 + 직검."""
    M.UNITS['royal_guard']()
    RG.rider_armour = royal_armour(False)
    hair_tags()
    U.KITS[DONGZHUO_KIT] = dict(U.KITS[RG.KIT], belly=True)
    return swordsman(M.rider_build(DONGZHUO_KIT, weapon='glaive')), M.Hd.heads(DONGZHUO)


WHITE_PLUME = '#f2f5fa'  # pure white cloak & flowing lion-helmet plume -> themeB (A B C -> r q p)
DARK_HAIR = '#3d2c22'    # flowing dark hair behind the lion helmet -> hair (9 8 7 -> i h g)
MACHAO = {d: [r.replace('3', '5') if y == 4 and d != 'N' else r for y, r in enumerate(rows)]
          for d, rows in slim(Hd.IRON).items()}


def machao_cloak(p, T):
    """White flowing cloak with bold crimson (GOLD->themeC) borders and hem (matches fullbody/machao.png)."""
    path = [([0, .3, 1.55], .46), ([0, .38, 1.35], .5), ([0, .5, .9], .56), ([0, .72, .5], .62), ([0, 1.0, .15], .68),
            ([0, 1.12, -.2], .7)]

    def hang(q):
        t = min(1., max(0., (q[2] - .5)/1.0))
        return T(q)*t + m.V(q)*(1 - t)

    left = [hang([-w, *q[1:]]) for q, w in path]
    right = [hang([w, *q[1:]]) for q, w in path]
    U.strip(left, right, WHITE_PLUME)
    for side in (left, right):
        for i in range(len(side) - 1):
            m.rod(side[i], side[i + 1], .045, GOLD)
    m.rod(left[-1], right[-1], .06, GOLD)
    hem_l = [hang([-w*.97, y, z + .14]) for (_, y, z), w in path[-1:]]
    hem_r = [hang([w*.97, y, z + .14]) for (_, y, z), w in path[-1:]]
    U.strip([left[-2], hem_l[0]], [right[-2], hem_r[0]], GOLD)


def machao_armour(p):
    """친위대 기반 마초: 은갑옷 + 진홍 테두리 흰 망토 + 사자투구 백모 깃털 장식 + 흩날리는 흑발."""
    _ROYAL_ARMOUR(p, crest=False)
    T = U.transform(p)
    # Crimson waist sash hanging down the front/side over the tassets
    m.rod(T([-.18, -.32, .76]), T([-.26, -.35, .36]), .055, GOLD)
    m.rod(T([.18, -.32, .76]), T([.24, -.35, .38]), .055, GOLD)
    # Silver lion-crest ornament on brow + socket on top of helmet
    m.ell(T([0, -.26, 2.28]), [.14, .11, .1], U.STEEL)
    m.ell(T([0, .02, 2.50]), [.11, .12, .07], GOLD)
    # Dramatic sweeping pure-white plume rising and streaming back
    m.rod(T([0, .04, 2.54]), T([0, .16, 2.94]), .10, WHITE_PLUME)
    m.ell(T([0, .24, 2.98]), [.13, .22, .13], WHITE_PLUME)
    m.rod(T([0, .22, 2.94]), T([0, .58, 2.74]), .11, WHITE_PLUME)
    m.ell(T([0, .66, 2.64]), [.09, .18, .09], WHITE_PLUME)
    # Long dark hair flowing behind the helmet nape
    m.rod(T([-.10, .22, 1.98]), T([-.14, .46, 1.72]), .07, DARK_HAIR)
    m.rod(T([.10, .22, 1.98]), T([.14, .46, 1.72]), .07, DARK_HAIR)
    m.rod(T([0, .24, 2.02]), T([0, .52, 1.76]), .08, DARK_HAIR)


def make_machao():
    """마초 (친위대 기반): 은빛 사자갑·백마·백모 깃털 투구·진홍 테두리 흰 망토·은창."""
    M.UNITS['royal_guard']()
    RG.cloak = machao_cloak
    RG.rider_armour = machao_armour
    hair_tags()
    M.R.add_ramps({WHITE_PLUME: 'ABCC', DARK_HAIR: '9877'})
    M.KEY2TAG[M.MOUTH] = 'u'  # themeB is white cloak/plume; keep mouth dark crimson (themeC3)
    return M.rider_build(RG.KIT), M.Hd.heads(MACHAO)


M.register('caocao', make_caocao, vertical_spear=True)
M.register('caocao_sword', make_caocao_sword)
M.register('dongzhuo_mounted', make_dongzhuo_mounted)
M.register('lubu', make_lubu, vertical_spear=True)
M.register('lubu_bow', make_lubu_bow)
M.register('lubu_unarmed', make_lubu_unarmed)
M.register('lubu_foot_halberd', make_lubu_foot)
M.register('liubei_mounted', make_liubei_mounted)
M.register('liubei_mounted_sword', make_liubei_mounted_sword)
M.register('yuanshao', make_yuanshao, vertical_spear=True)
M.register('machao', make_machao, vertical_spear=True)
M.register('zhaoyun', make_zhaoyun, vertical_spear=True)
M.register('zhaoyun_sword', make_zhaoyun_sword)
M.register('sunjian', make_sunjian, vertical_spear=True)
M.register('zhangliao', make_zhangliao)
M.register('xiandi', make_xiandi)
M.register('yuanshu', make_yuanshu)
for _name, _make in (('zhaoyun_light', make_zhaoyun_light), ('zhaoyun_royal', make_zhaoyun_royal),
                     ('yuanshao_light', make_yuanshao_light), ('yuanshao_heavy', make_yuanshao_heavy)):
    M.register(_name, _make, vertical_spear=True)
