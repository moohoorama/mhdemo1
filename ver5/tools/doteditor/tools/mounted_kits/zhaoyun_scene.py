"""조운 장면 줄 (sheet zhaoyun, 2026-11-29): rows for 26장 당양 돌파, where 조운 rides south-west with 아두 at his chest,
picks the 청강검 out of the ground at a gallop and spears the riders who catch up with him on either side.

The horse gallops through every row (keyframe `gait`), like 관우's 연진 rows (guanyu.py), and the impact frame starts at
the row's halfway mark, where the scene's Strike lands its blow (gui.impactTime sums the first half of the frame times).

  ride      the gallop leaning forward over the neck, the spear carried upright (looping: the scene's Gait)
  look_l    still leaning, the head turns to his left to see who comes up there and back (look_r: to his right)
  thrust_r  the head snaps round to his right (-x) first, the spear is drawn back across the body, then driven out
            in two 17 ms frames (one screen frame each: the body is quicker than the horse, whose legs keep the gallop)
            with the shoulders turned into it and the body bent out over the horse's side, so
            the point goes far; held a moment at full reach and pulled back to the carry
  thrust_l  the same to his left (+x): the spear crosses in front of him
  parry     the spear pulled in and held flat across the front in both hands, wide apart, pushed up and out: it takes
            two spears at once, one from each side, and shoves them aside
  pickup    the rider bends far down to his left (the spear held high in the right hand), the left hand reaches the
            ground beside the horse's shoulder, closes on the sword's grip (impact frame) and brings it up and back
            to his side, the blade low behind him

The head is the 2D head stamp; `look` (+ to his left) stamps the head of the view that many 45-degree steps round
from the body's, so he can look aside while the body rides on (`looking`).

The bend is a rotation of the body above the saddle about the forward axis (`bend`, radians, + to his left); `left`
places the left hand where it is after the bend (pose space) instead of on the reins; `grip` puts it on the shaft
`grip` behind the right hand (guanyu.two_handed). The sword in the pickup is 청강검 drawn like the 검 sheet's blade.

  grid.py rows zhaoyun thrust_r 10 <THRUST_MS> (and thrust_l, ride 4 <RIDE_MS> with loop: true, look_l/look_r 8
      <LOOK_MS>, parry 8 <PARRY_MS>, pickup 12 <PICKUP_MS>; once), grid.py export zhaoyun --anim <row>
  grid3d_mounted.py zhaoyun --unit zhaoyun_scene --base none --anims ride,look_l,look_r,thrust_r,thrust_l,parry,pickup --denoise
  grid.py import zhaoyun

The 검 sheet's last cut (unit zhaoyun_sword_scene, sheet zhaoyun_sword) is at the end of this file:
  grid.py rows zhaoyun_sword sweep 8 <SWEEP_MS>
  grid3d_mounted.py zhaoyun_sword --unit zhaoyun_sword_scene --base none --anims sweep --denoise
"""
import math

import numpy as np

import grid3d_mounted as M
from mounted_kits import guanyu as GY, heroes as HE

U, A = M.U, M.A
Q = math.pi/2
CARRY_DIR = [-.08, -.35, .94]


def key(hand, d, lean=0., twist=0., gait=0., rear=0., shift=0., bob=0., grip=None, left=None, bend=0., look=0):
    k = dict(hand=hand, dir=list(A.unit(d)), lean=lean, twist=math.radians(twist), gait=gait, rear=rear, shift=shift,
             bob=bob, bend=bend, look=look)
    if grip is not None:
        k['grip'] = grip
    if left is not None:
        k['left'] = left
    return k


GALLOP_MS = 480  # one stride of the sheet's walk (4 x 120 ms): the gait keys below run at the walk's pace
RIDE_LEAN = -.3  # leaning forward over the horse's neck at the gallop (the walk row leans -.18)


def paced(frames, ms, g0=Q*.6):
    """Set each key's gait from the frame times, so the legs keep the gallop's pace through any row."""
    t = 0
    for k, dt in zip(frames, ms):
        k['gait'] = g0 + Q*4*t/GALLOP_MS
        t += dt
    return frames


def riding(look=0, twist=0., bob=0.):
    return key([-.45, -.05, 1.38], CARRY_DIR, RIDE_LEAN, twist, bob=bob, look=look)


# ride: the gallop leaning forward, the spear carried upright (the scene's gait between blows)
RIDE_MS = [120, 120, 120, 120]
RIDE = paced([riding(bob=b) for b in (0, .03, .05, .03)], RIDE_MS, 0)
# look_l / look_r: still leaning over the neck, the head turns to his left (right) to see who comes up there, and back
LOOK_MS = [100, 100, 140, 140, 140, 140, 100, 100]
LOOK_TURN = [0, 1, 2, 2, 2, 2, 1, 0]
LOOK_L = paced([riding(look=n, twist=4*n) for n in LOOK_TURN], LOOK_MS, 0)
LOOK_R = paced([riding(look=-n, twist=-4*n) for n in LOOK_TURN], LOOK_MS, 0)

# thrust_r / thrust_l: the head snaps round to the side first, the spear is drawn back across the body, then driven
# out in two 17 ms frames (3-4, one screen frame each at 60 fps: the body is quicker than the horse) with the
# shoulders turned into it and the body bent out over the horse's side, so
# the point goes far; it is held a moment at full reach (the impact frame 5) and pulled back to the carry.
THRUST_MS = [80, 70, 60, 17, 17, 150, 80, 17, 17, 80]
THRUST_R = paced([
    key([-.45, -.05, 1.38], CARRY_DIR, RIDE_LEAN, -10, look=-2),
    key([-.05, .35, 1.32], [-.86, -.32, .2], -.22, 30, grip=.55, bend=.05, look=-2),
    key([.1, .45, 1.3], [-.93, -.26, .05], -.2, 40, rear=.06, grip=.6, bend=.12, look=-2),
    key([-.45, .15, 1.3], [-.96, -.2, -.03], -.3, 4, grip=.5, bend=-.12, look=-2),
    key([-.9, -.05, 1.28], [-.97, -.17, -.06], -.36, -28, grip=.55, bend=-.26, look=-2),
    key([-1.22, -.12, 1.25], [-.97, -.15, -.08], -.42, -46, shift=-.05, grip=.6, bend=-.4, look=-2),
    key([-1.16, -.1, 1.26], [-.97, -.15, -.08], -.4, -44, shift=-.04, grip=.6, bend=-.38, look=-2),
    key([-.7, .0, 1.32], [-.85, -.3, .3], -.34, -22, grip=.5, bend=-.18, look=-2),
    key([-.5, -.03, 1.36], [-.45, -.4, .75], -.3, -6, bend=-.05, look=-1),
    riding(),
], THRUST_MS)
THRUST_L = paced([
    key([-.45, -.05, 1.38], CARRY_DIR, RIDE_LEAN, 10, look=2),
    key([-.55, .15, 1.5], [.6, -.5, .62], -.22, -18, grip=.45, bend=-.05, look=2),
    key([-.6, .3, 1.58], [.82, -.38, .42], -.2, -28, rear=.06, grip=.45, bend=-.1, look=2),
    key([-.15, .05, 1.4], [.93, -.27, .18], -.3, 10, grip=.45, bend=.1, look=2),
    key([.28, -.12, 1.3], [.96, -.2, -.04], -.36, 36, grip=.42, bend=.25, look=2),
    key([.62, -.22, 1.26], [.97, -.15, -.08], -.42, 56, shift=-.05, grip=.4, bend=.38, look=2),
    key([.58, -.2, 1.27], [.97, -.15, -.08], -.4, 54, shift=-.04, grip=.4, bend=.36, look=2),
    key([.1, -.1, 1.32], [.8, -.35, .35], -.34, 26, grip=.45, bend=.18, look=2),
    key([-.35, -.05, 1.36], [.3, -.4, .85], -.3, 8, bend=.05, look=1),
    riding(),
], THRUST_MS)
# parry: contact at frame 4 (the halfway mark of eight frames)
PARRY_MS = [60, 60, 60, 60, 160, 90, 80, 80]
PARRY = [
    key([-.45, -.05, 1.4], CARRY_DIR, gait=Q*.6),
    key([-.5, -.25, 1.45], [.8, -.3, .5], .0, 0, gait=Q*1.3, grip=.75),
    key([-.55, -.35, 1.55], [.97, -.05, .15], -.04, 0, gait=Q*2, grip=.9),
    key([-.58, -.4, 1.62], [.98, 0, .12], -.08, 0, gait=Q*2.6, grip=.95),
    key([-.62, -.48, 1.7], [.98, 0, .14], -.12, 0, gait=Q*3.2, rear=.06, grip=.95),
    key([-.6, -.5, 1.72], [.98, 0, .16], -.12, 6, gait=Q*3.8, rear=.04, grip=.95),
    key([-.55, -.3, 1.55], [.6, -.3, .6], -.06, 4, gait=Q*4.5, grip=.7),
    key([-.48, -.08, 1.42], [.1, -.36, .9], 0, 0, gait=Q*5.2),
]
# pickup: the grip closes at frame 6
PICKUP_MS = [70, 70, 80, 80, 70, 60, 120, 80, 70, 70, 70, 80]
UP = [-.15, -.15, .97]  # the spear held high, out of the way
GRAB = 6
PICKUP = [
    key([-.45, -.05, 1.4], CARRY_DIR, gait=Q*.6),
    key([-.5, -.1, 1.55], UP, .0, 0, gait=Q*1.2, bend=.15, left=[.45, -.4, .95]),
    key([-.55, -.1, 1.65], UP, .05, 6, gait=Q*1.8, bend=.4, left=[.7, -.45, .65]),
    key([-.6, -.1, 1.7], UP, .1, 10, gait=Q*2.4, bend=.65, left=[.92, -.5, .3]),
    key([-.62, -.1, 1.72], UP, .14, 12, gait=Q*3, bend=.85, left=[1.05, -.55, .02]),
    key([-.62, -.1, 1.72], UP, .16, 12, gait=Q*3.6, bend=.95, left=[1.1, -.6, -.12]),
    key([-.62, -.1, 1.72], UP, .16, 12, gait=Q*4.2, bend=.98, left=[1.1, -.55, -.15]),
    key([-.6, -.1, 1.7], UP, .12, 10, gait=Q*4.8, bend=.75, left=[1.0, -.3, .25]),
    key([-.55, -.08, 1.62], UP, .06, 6, gait=Q*5.4, bend=.45, left=[.8, -.05, .7]),
    key([-.5, -.06, 1.5], CARRY_DIR, .02, 2, gait=Q*6, bend=.2, left=[.6, .1, 1.0]),
    key([-.48, -.05, 1.42], CARRY_DIR, 0, 0, gait=Q*6.6, bend=.05, left=[.48, .15, 1.0]),
    key([-.48, -.05, 1.4], CARRY_DIR, gait=Q*7.4, left=[.42, .12, 1.0]),
]
# the sword in the left hand, from the grab on (blade direction in world space; the grip points along it)
SWORD_DIR = {6: [.05, .25, -.97], 7: [.2, .55, -.8], 8: [.35, .75, -.55], 9: [.4, .8, -.45], 10: [.45, .8, -.4],
             11: [.45, .8, -.4]}

ROWS = {
    'ride': dict(frames=RIDE, impact=None),
    'look_l': dict(frames=LOOK_L, impact=None),
    'look_r': dict(frames=LOOK_R, impact=None),
    'thrust_r': dict(frames=THRUST_R, impact=5),
    'thrust_l': dict(frames=THRUST_L, impact=5),
    'parry': dict(frames=PARRY, impact=4),
    'pickup': dict(frames=PICKUP, impact=GRAB),
}
for _row, _spec in ROWS.items():
    A.SPEAR['zy_' + _row] = dict(name=f'조운 {_row}', effect='pierce', frames=_spec['frames'])
STYLE_ROW = {'zy_' + row: row for row in ROWS}
CUR = {'row': None, 'look': 0}
DIRS = ['N', 'NE', 'E', 'SE', 'S', 'SW', 'W', 'NW']
LOOK_SIGN = -1  # one step of `look` (+ to his left) turns the head a view toward his left


def looking(stamp):
    """Hd.stamp with the 2D head of the view `look` steps round from the body's (45 degrees a step)."""
    def at(g, head_set, d, face, cx, cy):
        n = CUR['look']
        if n:
            d = DIRS[(DIRS.index(d) + LOOK_SIGN*n) % 8]
        stamp(g, head_set, d, face, cx, cy)
    return at

HIP = .8  # pose-space height the bend turns about


def bend_weight(z):
    return min(1., max(0., (z - HIP)/.35))


def bent(transform):
    """transform(p) with the body above the saddle turned p['bend'] radians to his left about the forward axis."""
    def T(p):
        inner, b = transform(p), float(p.get('bend', 0))
        if not b:
            return inner

        def at(q):
            x, y, z = q
            a = b*bend_weight(z)
            c, s = math.cos(a), math.sin(a)
            x, z = x*c + (z - HIP)*s, HIP - x*s + (z - HIP)*c
            return inner([x, y, z])
        return at
    return T


def unbend(q, b):
    """The pose-space point that the bend carries to q (q is above the saddle, where the weight is 1)."""
    x, y, z = q
    c, s = math.cos(-b), math.sin(-b)
    return [x*c + (z - HIP)*s, y, HIP - x*s + (z - HIP)*c]


def scene_pose(rider_pose):
    two = GY.two_handed(rider_pose)

    def pose(row, f, k=None):
        if k is not None and 'grip' not in k and float(k.get('twist', 0)):
            k = dict(k, grip=None)
        p = two(row, f, k) if k is not None and k.get('grip') is not None else rider_pose(row, f, k)
        if k is None:
            return p
        p['twist'] = float(k.get('twist', 0))
        p['bend'] = b = float(k.get('bend', 0))
        if 'left' in k:
            q = unbend(list(k['left']), b) if b else list(k['left'])
            p['hands'][1] = [float(v) for v in q]
            sh = unbend([.4, 0, 1.42], b) if b else [.4, 0, 1.42]
            p['elbows'][1] = ((np.array(sh) + np.array(q))/2 + [.12, .04, -.04]).tolist()
        return p
    return pose


def thrust_effects(row, f):
    spec = ROWS[row]
    if spec['impact'] is None or row == 'pickup' or f not in (spec['impact'], spec['impact'] + 1):
        return []
    k = spec['frames'][f]
    hand, _, tip = U.spear_points(k)
    move = U.horse_move(k.get('rear', 0), 0)
    d = move(A.unit(k['dir'])) - move(np.zeros(3))
    first = f == spec['impact']
    if row == 'parry':  # a short pale burst at each end of the shaft where the two spears are met
        out = []
        for end in (tip, hand - d*.55):
            out += A.pierce(end, d*(1 if end is tip else -1), end - d*.2, alpha=1 if first else .5, burst=first, reach=.4)
        return out
    return A.pierce(tip, d, hand, alpha=1 if first else .6, burst=first, reach=1.2)


def left_hand(k, f):
    """The left hand in world space for a pickup key."""
    p = U.rider_pose(U.ATTACK, f, k)
    hand = U.transform(p)(p['hands'][1])*.8 + U.RIDER_OFFSET
    return U.horse_move(k.get('rear', 0), k.get('shift', 0))(hand)


def draw_sword(hand, d):
    """The 청강검 drawn as the 검 sheet's blade (heroes.sword_at), the grip in the left hand."""
    d = A.unit(d)
    side = A.unit(np.cross(d, [0, 0, 1])) if abs(d[2]) < .95 else np.array([1., 0, 0])
    M.G.m.meshes = []
    HE.sword_at(hand, d*.8, side*.8)
    return M.G.m.meshes


def make():
    HE.silver_rider()
    M.R.add_ramps({HE.BLADE: '2334', HE.EDGE: '3445'})
    U.WEAPON_COLORS.update({HE.BLADE, HE.EDGE})
    U.transform = bent(GY.twisted(U.transform))
    pose = U.pose
    U.pose = lambda row, f: pose(row, min(f, 3))
    U.rider_pose = scene_pose(U.rider_pose)
    effects = U.spear_effects
    U.spear_effects = lambda style, f, weapon: (thrust_effects(STYLE_ROW[style], f) if style in STYLE_ROW
                                                else effects(style, f, weapon))
    M.Hd.stamp = looking(M.Hd.stamp)
    inner = M.rider_build(HE.SILVER_KIT)

    def build(row, f, style=None):
        if row not in ROWS:
            CUR['look'] = 0
            return inner(row, f, style)
        CUR['row'], CUR['look'] = row, ROWS[row]['frames'][f].get('look', 0)
        fr = inner(U.ATTACK, f, 'zy_' + row)
        if row == 'pickup' and f in SWORD_DIR:
            fr['faces'] = list(fr['faces']) + draw_sword(left_hand(PICKUP[f], f), SWORD_DIR[f])
        return fr
    return build, M.Hd.heads(HE.ZHAOYUN)


M.register('zhaoyun_scene', make)


# ---- the 검 sheet (zhaoyun_sword): the last cut at Changban --------------------------------------------------------
# sweep: still galloping, the 청강검 is drawn up over the right shoulder, then swung flat round the front from his
# right to his left in two quick frames and on past the left side, the body turning with it; the band it sweeps
# hangs behind the blade (full at the impact frame 4, the row's halfway mark), fades over the follow-through, and
# the sword comes back down to the carry. One cut that takes the riders on both sides and in front.
SWEEP_MS = [50, 50, 17, 17, 120, 80, 80, 100]
SWEEP = paced([
    key([-.5, .15, 1.6], [-.3, .45, .84], -.12, -18),
    key([-.75, .45, 1.78], [-.45, .7, .55], -.02, -38, rear=.05),
    key([-.95, -.15, 1.5], [-.97, -.2, .12], -.24, -18),
    key([-.5, -.75, 1.38], [-.3, -.95, .02], -.34, 10, shift=-.04),
    key([.3, -.65, 1.3], [.88, -.47, -.06], -.42, 38, shift=-.06),
    key([.5, -.2, 1.3], [.88, .45, -.12], -.36, 48, shift=-.04),
    key([.4, .05, 1.32], [.6, .75, -.2], -.3, 36),
    key([-.35, -.25, 1.34], [-.2, -.75, .62], -.26, 6),
], SWEEP_MS)
SWEEP_IMPACT = 4
SWEEP_REACH = 1.1
SWORD_ROWS = {'sweep': SWEEP}
for _row, _frames in SWORD_ROWS.items():
    A.SPEAR['zys_' + _row] = dict(name=f'조운 검 {_row}', effect='arc', frames=_frames)


def sweep_effects(f):
    """The swept band: from the cocked sword (frame 1) up to this frame; after the impact only its tail, fading."""
    if f < 2 or f > 6:
        return []
    last = min(f, SWEEP_IMPACT + 1)
    keys = A.sample(SWEEP[1:last + 1], 5, U.lerp_key)
    alpha = {2: .7, 3: .9, 4: 1, 5: .6, 6: .3}[f]
    if f > SWEEP_IMPACT:
        keys = keys[-(14 if f == 5 else 8):]
    pts = [U.spear_points(k, SWEEP_REACH, 'glaive') for k in keys]
    return [A.arc([(i, t) for _, i, t in pts], alpha=alpha)]


def make_sword():
    HE.silver_rider()
    U.transform = GY.twisted(U.transform)
    pose = U.pose
    U.pose = lambda row, f: pose(row, min(f, 3))
    rider_pose = U.rider_pose

    def twisting(row, f, k=None):
        p = rider_pose(row, f, k)
        if k is not None:
            p['twist'] = float(k.get('twist', 0))
        return p
    U.rider_pose = twisting
    effects = U.spear_effects
    U.spear_effects = lambda style, f, weapon: (sweep_effects(f) if style == 'zys_sweep' else effects(style, f, weapon))
    inner = HE.swordsman(M.rider_build(HE.SILVER_KIT, weapon='glaive'))

    def build(row, f, style=None):
        if row in SWORD_ROWS:
            return inner(U.ATTACK, f, 'zys_' + row)
        return inner(row, f, style)
    return build, M.Hd.heads(HE.ZHAOYUN)


M.register('zhaoyun_sword_scene', make_sword)
