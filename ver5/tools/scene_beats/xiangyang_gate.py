#!/usr/bin/env python3
"""26장 양양 성문 앞 (scene c26-start on S_xiangyang_wall), turned from the plan sketch the user approved.

The plan (result/20261203/ch26-rework/s2-plan, kept here as xiangyang_plan/sim.js) is a simulation: every soldier,
rider and commoner steers, fights, falls back and runs on one clock. xiangyang_plan/export.js runs it without a
browser and prints the record — where everyone is ten times a second, every blow and who it felled, every arrow,
every bubble. This script turns that record into scene steps:

- places: plan px -> game cells (S px a cell; east is +u, north is -v; the wall, its hidden foot, the moat and the
  bridge are laid by hand since the game's wall hides four cells of ground behind it). Every TICK seconds each
  person gets a whole cell of his own, the nearest free one to where the plan has him, kept until he is clearly
  out of it; a man about to trade a blow is put next to his foe;
- walks: one straight stroke from cell to cell (Move + Ease line, Free), a step back when the plan has him facing the
  other way (Back);
- blows: Strike at the plan's time (React hit or the block; Kill for a man on foot or a commoner, Drop for a rider
  thrown from his horse, whose horse bolts and is taken off out of sight), dropped when the two are not in reach;
- arrows: Play attack + Arrow; bubbles: Say, the cry "조조군이다!": Shout; camera: CamAt and Follow.

The dialogue nodes cut the clock in four: the volley after "쏴라!" (c26-a04), 장비's step toward the gate (c26-a05),
the fall back and the riders' charge after "모두 물러나라!" (c26-a06), and everything after "성문을 열어라!"
(c26-a06, with 채모's order to open the gate a bubble in the middle of it).

  python3 tools/scene_beats/xiangyang_gate.py     # writes the scene into assets/scenes/ch26.json
"""
import json
import math
import random
import subprocess
import sys
from collections import defaultdict
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / 'tools/scene_maps'))
from scene_format import write  # noqa: E402

SCENE = 'c26-start'
MAP = 'S_xiangyang_wall'
NODES = ['c26-start'] + [f'c26-a{i:02d}' for i in range(1, 7)]
S = 20.0                    # plan px to a game cell
GU = 7.5                    # the gate's u (cells 7 and 8), the plan's x 600
TICK = .4                   # plan seconds between the goals a person is given
LEAD = 1.1                  # plan seconds a goal looks ahead: where the plan has him that much later
K = 1.6                     # plan seconds played in one second of the game: the goals run ahead of the walkers, who so keep
                            # walking instead of arriving, standing and setting off again
STEP = .28                  # seconds a cell at walking speed 1 (internal/gui/player.go stepTime)
IMPACT = .29                # seconds from a swing's start to the blow landing (460ms / Tempo 1.6)
RELEASE = .2                # seconds from an archer's draw to the arrow leaving
BOARD = (-50, 82, -45)      # the field's cells: u from, u to, v from (the moat's bank, v -7, closes it to the south)
COMMONERS = ['commoner_man', 'commoner_woman', 'commoner_elder', 'commoner_oldwoman']
DIRS = {'SE': (1, 0), 'SW': (0, 1), 'NW': (-1, 0), 'NE': (0, -1)}
rnd = random.Random(26)
HIDDEN = -4                 # where a man coming out of the passage is first seen: the last cell the battlements hide (nearer the wall
                            # the game shows a hidden walker as a ghost over the wall's walk)
GATE_SHOT = [8, -6]         # the camera as 채모 gives the order: he stands in the lower left quarter, the bridge in the middle
r2 = lambda x: round(x + 1e-9, 2)

rec = json.loads(subprocess.run(['node', str(Path(__file__).parent / 'xiangyang_plan/export.js')], check=True,
                                capture_output=True, text=True).stdout)
ENTS, D, SEND, DT = rec['ents'], rec['D'], rec['SEND'], rec['dt']
N = len(ENTS)


def sample(t):
    return max(0, min(len(rec['x']) - 1, round((t + D) / DT)))


def plan(i, t):
    k = sample(t)
    return rec['x'][k][i], rec['y'][k][i]


def facing(i, t):
    a = rec['f'][sample(t)][i]
    return min(DIRS, key=lambda d: -(math.cos(a) * DIRS[d][0] + math.sin(a) * DIRS[d][1]))


# --- who is who ------------------------------------------------------------------------------------------------------
NAMES = {'liubei': '유비', 'zhangfei': '장비', 'zhaoyun': '조운', 'jianyong': '간옹', 'caimao': '채모', 'caizhong': '채중', 'kuai': '괴월'}
SPRITE = {'liubei': 'liubei_mounted_sword', 'zhangfei': 'zhangfei_heavy_cavalry', 'zhaoyun': 'zhaoyun', 'jianyong': 'repeating_crossbow'}
WALL_AT = {'caimao': (11, 2), 'caizhong': (4, 2), 'kuai': (13, 3), 'balk2': (15, 3)}
ARCHER_U = [-1, 0, 1, 2, 3, 12, 13, 14, 15, 16]
key, cast, group_of = {}, {}, {}
counts = defaultdict(int)
for e in ENTS:
    g, i = e['group'], e['id']
    group_of[i] = g
    if g in NAMES:
        key[i] = NAMES[g]
    else:
        base = {'front': '유비군', 'second': '유비군', 'rear': '유비군', 'bow': '유비군', 'archer': '형주궁병', 'balk2': '형주병', 'sally': '형주병',
                'folk': '백성'}.get(g, '조조기병')
        counts[base] += 1
        key[i] = f'{base}#{counts[base]}'
by_group = defaultdict(list)
for e in ENTS:
    by_group[e['group']].append(e['id'])
RIDER = {i for i in range(N) if ENTS[i]['side'] == 'wei'}
FOLK = set(by_group['folk'])
SALLY = set(by_group['sally'])
ONWALL = set(by_group['archer']) | {by_group[g][0] for g in WALL_AT}
HERO = {by_group['zhangfei'][0], by_group['zhaoyun'][0]}
LIUBEI = by_group['liubei'][0]


def field_cell(x, y):
    return GU + (x - 600) / S, min(-7.0, -7.5 + (y - 650) / S)


def spot(i, t):
    """Where the plan has person i at time t, in game cells (not whole), and the kind of ground it is: 'field',
    'inner' (the road inside the wall), 'mouth' (the passage's mouth in the inner face), 'pass' (behind the wall and
    over the bridge), 'wall'."""
    x, y = plan(i, t)
    if i in ONWALL:
        east = WALL_HOME[i][0] > 10      # the tower stands in the way of those west of it
        return WALL_HOME[i][0] + ((x - plan(i, -D)[0]) / S if east else 0), WALL_HOME[i][1], 'wall'
    if i in SALLY and y > rec['moat']:
        side = 7 if x < 600 else 8
        if y > rec['wall'] + 29:
            return 6 + ENTS[i]['n'] % 4, 6 + (y - rec['wall'] - 36) / 14, 'inner'
        if y > rec['wall']:
            return side, 5, 'mouth'
        return side, HIDDEN - (-7 - HIDDEN) * -(rec['wall'] - y) / (rec['wall'] - rec['moat']), 'pass'
    u, v = field_cell(x, y)
    return u, v, 'field'


WALL_HOME = {}
for n, i in enumerate(by_group['archer']):
    WALL_HOME[i] = (ARCHER_U[n], 1)
for g, at in WALL_AT.items():
    WALL_HOME[by_group[g][0]] = at


def open_cell(c, kind):
    u, v = c
    if kind == 'field':
        return BOARD[0] <= u <= BOARD[1] and BOARD[2] <= v <= -7
    if kind == 'inner':
        return 6 <= u <= 9 and 6 <= v <= 30
    if kind == 'mouth':
        return u in (7, 8) and v == 5
    if kind == 'pass':
        return u in (7, 8) and -7 <= v <= HIDDEN
    return 1 <= v <= 4 and not (4 <= u <= 11 and v <= 3)      # the wall's walk, clear of the gate tower


# --- the stage as the scene opens -------------------------------------------------------------------------------------
T0 = -D
cell, alive, on, facing_now, kind_now = {}, set(), set(), {}, {}
taken = {}
for i in sorted(range(N), key=lambda i: (i not in ONWALL, i)):
    u, v, kind = spot(i, T0)
    c = (round(u), round(v))
    while c in taken:
        c = (c[0] + 1, c[1])
    taken[c] = i
    cell[i], kind_now[i] = c, kind
    face = 'NE' if ENTS[i]['side'] == 'jing' else 'SW'
    off = i in RIDER or i in SALLY
    a = {'At': list(c), 'Face': face}
    g = group_of[i]
    if g in SPRITE:
        a.update(Sprite=SPRITE[g], Faction='gongsun' if g == 'zhaoyun' else 'shu')
    elif g in ('front', 'second', 'rear'):
        a.update(Sprite='guards', Faction='shu')
    elif g == 'bow':
        a.update(Sprite='crossbow', Faction='shu')
    elif g == 'archer':
        a.update(Sprite='archer', Faction='jing', Hold=True)
    elif g == 'balk2':
        a.update(Sprite='guards', Faction='jing', Hold=True)
    elif g == 'sally':
        a.update(Sprite='light_infantry', Faction='jing')
    elif g == 'folk':
        a.update(Sprite=COMMONERS[ENTS[i]['n'] % 4], Faction='merchant')
        a['Face'] = rnd.choice(['SW', 'SW', 'SE', 'NW'])
    elif i in RIDER:
        a.update(Sprite='royal_guard', Faction='wei')
        a['Face'] = 'SE'
    else:
        a['Hold'] = True
    if off:
        a['Off'] = True
    else:
        on.add(i)
    alive.add(i)
    facing_now[i] = a['Face']
    cast[key[i]] = a
thrown = {}                 # rider -> the man who falls out of the saddle
for n, i in enumerate(sorted(i for i in RIDER if ENTS[i]['die'] is not None)):
    thrown[i] = f'낙마#{n + 1}'
    cast[thrown[i]] = {'At': [BOARD[0] + 1, BOARD[2] + 1], 'Face': 'SW', 'Sprite': 'guards', 'Faction': 'wei', 'Off': True}

blows_by = defaultdict(list)
for b in rec['blows']:
    blows_by[b['a']].append(b)
    blows_by[b['b']].append(b)
fall_at = {}                # person -> (time, wounded) the first time he goes down
for f in rec['falls']:
    fall_at.setdefault(f['id'], (f['t'], f['wound']))
killed_by_blow = {b['b']: b for b in rec['blows'] if b['kill']}
stats = defaultdict(int)
gone = set()                # hidden for good (ran off the board, a bolted horse)
down = {}                   # the fallen: person -> cell
wounded = set()
lines = {n: [] for n in NODES}


def near_free(want, kind, used, home=None, reach=3):
    """The free open cell nearest to the point want."""
    best, bd = None, 1e9
    cu, cv = round(want[0]), round(want[1])
    for du in range(-reach, reach + 1):
        for dv in range(-reach, reach + 1):
            c = (cu + du, cv + dv)
            if c in used or not open_cell(c, kind):
                continue
            d = math.hypot(c[0] - want[0], c[1] - want[1]) + (.01 * math.hypot(c[0] - home[0], c[1] - home[1]) if home else 0)
            if d < bd:
                best, bd = c, d
    return best


# --- the walkers --------------------------------------------------------------------------------------------------------
# The plan only says where each person is headed: every TICK he is given a goal cell (above). He gets there on his own
# feet: a cell at a time in one of eight directions, at the game's own walking pace, round whoever stands in the way.
STEP8 = [(1, 0), (0, 1), (-1, 0), (0, -1), (1, 1), (1, -1), (-1, 1), (-1, -1)]
WDT = .02 * K               # the walkers' clock runs in plan time: a game second is K of it
SWING = .62                 # seconds a man stands for his blow (900ms attack / Tempo 1.6 = 0.56s -> full 1-2-3-4)
STRIKE_TEMPO = 1.6
pos = dict(cell)            # where each walker stands (the cell he is stepping into, while he steps)
free_at = defaultdict(float)  # when he can act again
face8 = {}                  # the way he faces, as the game's eight directions
running = set()
trotting = set()
stuck = defaultdict(float)
last_face = defaultdict(lambda: -9.0)
done_blow = set()
zone = {i: ('wall' if i in ONWALL else 'inner' if i in SALLY else 'field') for i in range(N)}


def dir8(du, dv):
    """The game's facing for a step or a look along (du, dv) (internal/gui/player.go facing)."""
    a = math.degrees(math.atan2((du + dv) * 8, (du - dv) * 16)) % 360
    return ['E', 'SE', 'S', 'SW', 'W', 'NW', 'N', 'NE'][int((a + 22.5) / 45) % 8]


for i in range(N):
    face8[i] = cast[key[i]]['Face']


def octile(a, b):
    dx, dy = abs(a[0] - b[0]), abs(a[1] - b[1])
    return max(dx, dy) + .41 * min(dx, dy)


def cheb(a, b):
    return max(abs(a[0] - b[0]), abs(a[1] - b[1]))


def walk_open(c, z):
    if z == 'field':
        return open_cell(c, 'field') or open_cell(c, 'pass')
    if z == 'inner':
        return open_cell(c, 'inner') or open_cell(c, 'mouth')
    return open_cell(c, 'wall')


def pace(i, far):
    """Walking speed as a multiple of the game's (a cell in 0.28 s): foot walk and run steadily, riders a little faster."""
    if i in wounded:
        return .6
    rider = i in RIDER or i in HERO
    if rider:   # a horse at the walk keeps the foot's pace, trots when it falls behind, gallops from far
        if far >= 6:
            running.add(i), trotting.add(i)
        elif far >= 3:
            trotting.add(i)
        if far <= 3:
            running.discard(i)
        if far <= 1:
            trotting.discard(i)
        return 2.0 if i in running else 1.5 if i in trotting else 1.0
    walk, run_, near, away = (.9, 1.35, 1.0, 2.5) if i == LIUBEI else (.8, 1.25, 1.5, 3.0) if i in FOLK else (.85, 1.4, 1.5, 3.5)
    if far >= away:
        running.add(i)
    elif far <= near:
        running.discard(i)
    return run_ if i in running else walk


def foe_of(i, t):
    """Whom he is fighting about now: the other of the blow nearest in time."""
    best, bd = None, 1e9
    for bl in blows_by[i]:
        d = bl['t'] - t
        if -1.2 <= d <= 1.6 and abs(d) < bd:
            o = bl['b'] if bl['a'] == i else bl['a']
            if o in alive and o in on and o not in gone:
                best, bd = o, abs(d)
    return best


def run(node, line, t0, t1, extra=(), last=False):
    """Plays the plan from t0 to t1 as one group of steps on the group's own clock, after `extra` (steps given with
    their plan time as 'T')."""
    steps = []      # (plan time, order, step)
    seq = [0]

    def emit(t, **st):
        seq[0] += 1
        steps.append([t, seq[0], st])
        return steps[-1]

    for st in extra:
        st = dict(st)
        emit(st.pop('T'), **st)
    goal = {}
    last_move = {}      # walker -> his latest Move (to run consecutive steps together)

    def turn(i, o, t):
        """He turns to face person o, if he is not facing that way already."""
        d = dir8(pos[o][0] - pos[i][0], pos[o][1] - pos[i][1])
        if pos[o] != pos[i] and d != face8[i]:
            emit(t, Actor=key[i], Face=key[o])
            face8[i] = d
            stats['turns to a foe'] += 1
            last_move.pop(i, None)

    def strike(i, t, occ):
        """His blows that are due: struck once he stands in reach, dropped when the foe is out of reach too long."""
        for bl in blows_by[i]:
            if bl['a'] != i or id(bl) in done_blow or t < bl['t'] - IMPACT * K:
                continue
            o = bl['b']
            late = t > bl['t'] + 1.0 * K
            if o not in alive or o not in on or o in gone or (o in FOLK and not bl['kill']):
                done_blow.add(id(bl))
                continue
            if cheb(pos[i], pos[o]) > 1:
                if late:
                    done_blow.add(id(bl))
                    stats['blows out of reach, dropped'] += 1
                    if bl['kill']:
                        if o not in RIDER:
                            emit(t, Actor=key[o], Fall=True)
                        fell(o, t, emit)
                    elif bl['wound']:
                        hurt(o, t, emit)
                continue
            done_blow.add(id(bl))
            last_move.pop(i, None)
            stats['blows'] += 1
            if abs(t - (bl['t'] - IMPACT * K)) > .1 * K:
                stats['blows struck late'] += 1
            if (i in HERO or i == LIUBEI) and not bl['kill'] and not (i == LIUBEI and bl['hit']):    # a named unit's Strike flashes and shakes the screen: keep normal clashes crisp without constant strobing
                turn(i, o, t)
                emit(t, Actor=key[i], Play='attack', Tempo=STRIKE_TEMPO)
                emit(t + IMPACT * K, Actor=key[o], Play='hit' if bl['hit'] else 'block', Tempo=STRIKE_TEMPO)
            else:
                st = dict(Actor=key[i], Strike=key[o], Tempo=STRIKE_TEMPO, FaceTarget=True)
                if bl['kill'] and o not in RIDER:
                    st['Kill'] = True
                elif bl['hit'] or bl['wound'] or bl['kill']:
                    st['React'] = 'hit'
                    if not bl['kill'] and o not in FOLK and o != LIUBEI and o not in HERO and t >= free_at[o] - 1e-9:
                        du, dv = pos[o][0] - pos[i][0], pos[o][1] - pos[i][1]
                        if (du == 0) != (dv == 0):
                            pc = (pos[o][0] + (1 if du > 0 else -1 if du < 0 else 0), pos[o][1] + (1 if dv > 0 else -1 if dv < 0 else 0))
                            if pc not in occ and pc not in down.values() and walk_open(pc, zone[o]):
                                st['Push'] = 1      # duel-style knockback slide with dust puffs
                                occ.discard(pos[o])
                                occ.add(pc)
                                pos[o] = pc
                                last_move.pop(o, None)
                                free_at[o] = max(free_at[o], t + (IMPACT + .38) * K)
                                stats['knockbacks with dust'] += 1
                emit(t, **st)
                face8[i] = dir8(pos[o][0] - pos[i][0], pos[o][1] - pos[i][1])
            if bl['kill']:
                fell(o, t + IMPACT * K, emit)
            elif bl['wound']:
                hurt(o, t + IMPACT * K, emit)
            free_at[i] = t + SWING * K
            return True
        return False

    def holds(i, t):
        """He stands his ground: a blow of his, or one at him, is coming and the two are in reach."""
        for bl in blows_by[i]:
            if id(bl) in done_blow or not bl['t'] - (IMPACT + .9) * K < t < bl['t'] + .7 * K:
                continue
            o = bl['b'] if bl['a'] == i else bl['a']
            if o in alive and o in on and o not in gone and cheb(pos[i], pos[o]) <= 1:
                return o
        return None

    def chase(i, t, occ):
        """The cell next to the foe his next blow is for, when that blow is near and he is out of reach."""
        for bl in blows_by[i]:
            if bl['a'] != i or id(bl) in done_blow or not bl['t'] - 1.2 * K < t:
                continue
            o = bl['b']
            if o not in alive or o not in on or o in gone or (o in FOLK and not bl['kill']) or cheb(pos[i], pos[o]) <= 1 or cheb(pos[i], pos[o]) > 5:
                return None
            best, bd = None, 1e9
            for du, dv in STEP8:
                c = (pos[o][0] + du, pos[o][1] + dv)
                if c not in occ and walk_open(c, zone[i]) and octile(c, pos[i]) < bd:
                    best, bd = c, octile(c, pos[i])
            return best
        return None

    def step(i, t, occ):
        g = (chase(i, t, occ) if i not in HERO and zone[i] == 'field' and kind_now[i] == 'field' else None) or goal.get(i)
        if g is None or g == pos[i]:
            return False
        here = octile(pos[i], g)
        best, bs = None, here - .01 + (.6 if stuck[i] > .5 else 0)
        for du, dv in STEP8:
            c = (pos[i][0] + du, pos[i][1] + dv)
            if c in occ or not walk_open(c, zone[i]):
                continue
            if du and dv and ((pos[i][0] + du, pos[i][1]) in WATER or (pos[i][0], pos[i][1] + dv) in WATER):
                continue        # no cutting the bridge's corner over the water
            sc = octile(c, g) + (0 if face8[i] == dir8(du, dv) else .02)
            if sc < bs:
                best, bs = (du, dv), sc
        if best is None:
            stuck[i] += WDT
            return False
        stuck[i] = 0
        du, dv = best
        c = (pos[i][0] + du, pos[i][1] + dv)
        sp = pace(i, here)
        dur = math.hypot(du, dv) * STEP / sp * K
        d = dir8(du, dv)
        back = False
        if i not in FOLK:
            f = foe_of(i, t)
            if f is not None and cheb(pos[i], pos[f]) <= 2 and du * (pos[f][0] - pos[i][0]) + dv * (pos[f][1] - pos[i][1]) < 0:
                back = True     # giving ground to the foe he fights: he backs off facing him
                turn(i, f, t)
        lm = last_move.get(i)
        if lm and lm['dir'] == (du, dv) and lm['sp'] == sp and lm['back'] == back and abs(lm['end'] - t) < .03 * K:
            lm['st']['Move'] = list(c)      # the same stride goes on: one Move
            lm['end'] = t + dur
        else:
            st = dict(Actor=key[i], Move=list(c), Ease='line', Free=True, Speed=sp)
            if back:
                st['Back'] = True
            e = emit(t - (.017 * K if lm and abs(lm['end'] - t) < .03 * K else 0), **st)  # a frame early, so he never stands a frame between two strides
            last_move[i] = dict(st=e[2], dir=(du, dv), sp=sp, back=back, end=t + dur)
        if not back:
            face8[i] = d
        occ.discard(pos[i])
        occ.add(c)
        pos[i] = c
        free_at[i] = t + dur
        stats['strides'] += 1
        return True

    ticks = [t0 + k * TICK for k in range(int(round((t1 - t0) / TICK)) + 1)]
    for a, b in zip(ticks, ticks[1:]):
        # who comes on: riders as they start, the 형주 foot as they march up the road inside
        for i in sorted(alive - on - gone):
            x0, y0 = plan(i, T0)
            x1, y1 = plan(i, b)
            if math.hypot(x1 - x0, y1 - y0) > 4:
                u, v, kind = spot(i, a)
                c = near_free((u, v), kind, set(pos[j] for j in on), reach=4) or (round(u), round(v))
                cell[i], kind_now[i], pos[i] = c, kind, c
                on.add(i)
                emit(a, Actor=key[i], Enter=list(c))
        # the goals at b: those who stay keep theirs, then the movers take the nearest free ones
        want, kinds = {}, {}
        used = set(down.values())       # nobody stands on the fallen (nor falls on them)
        movers = []
        for i in sorted(on & alive - gone, key=lambda i: (i != LIUBEI, i not in HERO, i)):
            if i in ONWALL and group_of[i] != 'archer':
                used.add(cell[i])
                continue
            u, v, kind = spot(i, min(b + LEAD, SEND))
            want[i], kinds[i] = (u, v), kind
            stay = .95 if i == LIUBEI else .72
            if kind == kind_now[i] and math.hypot(u - cell[i][0], v - cell[i][1]) <= stay and cell[i] not in used:
                used.add(cell[i])
            else:
                movers.append(i)
        new = {}
        for i in sorted(movers, key=lambda i: (i not in HERO and i != LIUBEI, i not in RIDER, i)):
            kind = kinds[i]
            if kind == 'field' and not (BOARD[0] <= want[i][0] <= BOARD[1] and BOARD[2] <= want[i][1]):
                new[i] = None       # running off the board, out of sight
                continue
            c = near_free(want[i], kind, used, cell[i])
            if c is None:
                c = cell[i] if cell[i] not in used else near_free(want[i], kind, used, reach=8) or cell[i]
            new[i] = c
            used.add(c)
        # a pair that trades a blow before the next tick is headed for cells in reach of each other
        for bl in rec['blows']:
            if not a - .1 < bl['t'] <= b + TICK:
                continue
            pair = [bl['a'], bl['b']]
            if any(j not in on or j not in alive or j in gone or j in ONWALL for j in pair):
                continue
            at = {j: new.get(j, cell[j]) for j in pair}
            if None in at.values() or cheb(at[pair[0]], at[pair[1]]) <= 1:
                continue
            best, bd, who = None, 2.7, None
            for j, o in (pair, pair[::-1]):
                if j in HERO or j == LIUBEI or j not in want:
                    continue
                for du in (-1, 0, 1):
                    for dv in (-1, 0, 1):
                        c = (at[o][0] + du, at[o][1] + dv)
                        d = math.hypot(c[0] - want[j][0], c[1] - want[j][1])
                        if c not in used and open_cell(c, kinds[j]) and d < bd:
                            best, bd, who = c, d, j
            if best:
                used.discard(at[who])
                new[who] = best
                used.add(best)
        for i, c in new.items():
            if c is None:
                leaving.add(i)
                u, v = want[i]
                c = (max(BOARD[0], min(BOARD[1], round(u))), max(BOARD[2], min(-7, round(v))))
            cell[i], kind_now[i] = c, kinds[i]
        for i in on & alive - gone:
            goal[i] = cell[i]
        # the walkers, a fiftieth of a second at a time
        t = a
        while t < b - 1e-9:
            occ = set(pos[j] for j in on & alive - gone) | set(down.values())
            for i in sorted(on & alive - gone, key=lambda i: (i not in HERO, i)):
                if i not in alive or t < free_at[i] - 1e-9 or (i in ONWALL and group_of[i] != 'archer'):
                    continue
                now = max(free_at[i], t - WDT) if t - free_at[i] < WDT else t
                if strike(i, now, occ):
                    continue
                if kind_now[i] in ('pass', 'field') and zone[i] == 'inner':
                    if pos[i][1] == 5:      # at the passage's mouth: through, and out behind the wall
                        c = (pos[i][0], HIDDEN)
                        if c not in occ:
                            occ.discard(pos[i])
                            occ.add(c)
                            pos[i], zone[i] = c, 'field'
                            emit(now, Actor=key[i], Enter=list(c))
                            if not followed and now < 39:     # the camera goes with the first man out over the bridge into the wedge
                                followed.append(i)
                                emit(now + 1.7 * K, Follow=key[i])    # once he is over it
                            last_move.pop(i, None)
                            free_at[i] = now + .25 * K
                        continue
                    goal[i] = (7 if pos[i][0] <= 7 else 8, 5)
                o = holds(i, now)
                if o is not None:
                    if now - last_face[i] > .4 * K:
                        turn(i, o, now)
                        last_face[i] = now
                    continue
                if step(i, now, occ):
                    continue
                if i in leaving and goal.get(i) == pos[i]:
                    emit(now, Actor=key[i], Hide=True)
                    gone.add(i)
                    stats['ran off the board'] += 1
                    continue
                if goal.get(i) == pos[i] and i not in FOLK and now - last_face[i] > .6 * K and now >= free_at[i] + .1 * K:
                    f = foe_of(i, now)      # arrived: he looks at the man he is fighting
                    if f is not None and cheb(pos[i], pos[f]) <= 3:
                        turn(i, f, now)
                    last_face[i] = now
            t += WDT
        # arrows in (a, b]
        for ar in rec['arrows']:
            if not a < ar['t0'] <= b or ar['t0'] < 9 or ar['from'] not in alive:
                continue
            i, o = ar['from'], ar['to']
            land = scatter(field_cell(ar['x'], ar['y']))
            land[1] = min(land[1], -5.0)
            if o in alive and o in on and o not in gone:
                turn(i, o, ar['t0'] - (RELEASE + .05) * K)
            st = dict(Actor=key[i], Play='attack', Arrow=land)
            struck = not ar['stick'] and o in alive and o in on and o not in gone
            near = o if struck else min((j for j in on & alive - gone if j != i), key=lambda j: math.hypot(pos[j][0] - land[0], pos[j][1] - land[1]), default=None)
            if near is not None and (struck or math.hypot(pos[near][0] - land[0], pos[near][1] - land[1]) < .9):
                st['ArrowAt'] = key[near]      # it comes down on someone: he takes it on the shield, or is hit
                st['Arrow'] = scatter(pos[near], .15)
                if struck:
                    st['React'] = 'hit'
            emit(ar['t0'] - RELEASE * K, **st)
            free_at[i] = max(free_at[i], ar['t0'] + .3 * K)
            last_move.pop(i, None)
            stats['arrows'] += 1
            hit_t = ar['t0'] + max(.55, math.hypot(land[0] - pos[i][0], land[1] - pos[i][1]) * .07) * K
            if not ar['stick'] and o in alive and o in fall_at and abs(fall_at[o][0] - ar['t1']) < .06 and o not in killed_by_blow:
                if o not in RIDER:
                    emit(hit_t, Actor=key[o], Fall=True)
                fell(o, hit_t, emit)
    T1 = ticks[-1]
    if last:    # the scene closes on people still running: those headed east run on
        occ = set(pos[i] for i in on & alive - gone) | set(down.values())
        for i in sorted(on & alive - gone - ONWALL, key=lambda i: -pos[i][0]):
            x0, _ = plan(i, T1 - 1)
            x1, _ = plan(i, T1)
            c = (pos[i][0] + 10, pos[i][1])
            if x1 - x0 > 25 and c not in occ and walk_open(c, 'field') and all((pos[i][0] + k, pos[i][1]) not in down.values() for k in range(1, 7)):
                occ.discard(pos[i])
                occ.add(c)
                emit(max(T1, free_at[i]) - .017 * K, Actor=key[i], Move=list(c), Ease='line', Free=True, Speed=pace(i, 10))
                pos[i] = c
    steps.sort(key=lambda s: (s[0], s[1]))
    out = []
    for t, _, st in steps:
        after = r2(max(0, t - t0) / K)
        if after:
            st['After'] = after
        out.append(st)
    out.append(dict(Wait=r2((T1 - t0) / K + (0.25 if last else 0))))
    while len(lines[node]) <= line:
        lines[node].append([])
    lines[node][line].append(out)


leaving = set()
followed = []
HOST = set(by_group['front'] + by_group['second'] + by_group['rear'] + by_group['bow'] + by_group['liubei'] + by_group['zhangfei'] +
           by_group['zhaoyun'] + by_group['jianyong'])
WATER = {(u, v) for u in range(BOARD[0] - 2, BOARD[1] + 3) for v in (-6, -5) if u not in (7, 8)}
landed = []


def scatter(at, spread=.3):
    """A spot for an arrow near `at`, clear of the arrows already standing in the ground."""
    for _ in range(40):
        c = [round(at[0] + rnd.uniform(-spread, spread), 2), round(at[1] + rnd.uniform(-spread, spread), 2)]
        if all(math.hypot(c[0] - x, c[1] - y) > .22 for x, y in landed):
            break
    landed.append(c)
    return c


def hurt(o, t, emit):
    wounded.add(o)
    emit(t + .1 * K, Actor=key[o], Pose='exhausted')


def fell(o, t, emit):
    alive.discard(o)
    if o in RIDER:      # thrown: the man falls where he rode, the horse bolts out of sight and is taken off
        emit(t, Actor=key[o], Drop=thrown[o], Sprite='royal_guard_horse')
        du = -1 if pos[o][0] < pos[LIUBEI][0] + 6 else 1
        far = (max(BOARD[0] + 2, min(BOARD[1] - 2, pos[o][0] + du * 30)), max(BOARD[2] + 2, pos[o][1] - rnd.randint(8, 14)))
        d = math.hypot(far[0] - pos[o][0], far[1] - pos[o][1])
        emit(t + .05 * K, Actor=key[o], Move=list(far), Ease='in', Free=True, Speed=2)
        emit(t + (.05 + d * STEP / 2 + .1) * K, Actor=key[o], Hide=True)
        gone.add(o)
        stats['riders thrown'] += 1
    else:
        down[o] = pos[o]
        stats['men down'] += 1


def audit(scene):
    """What the written steps say, read back on their own: every walk a straight run in one of eight directions from
    where the last one ended, never faster than the paces above, and how often a standing man turns."""
    at, busy, worst, turns, n, cut, odd = {k: tuple(a['At']) for k, a in scene['Cast'].items()}, {}, 0, 0, 0, 0, 0
    halts, walked, acted = 0, 0.0, {}
    horse = set()
    for node in scene['Nodes']:
        for groups in scene['Beats'].get(node, []):
            for g in groups:
                for st in g:
                    k = st.get('Actor')
                    if st.get('Drop'):
                        horse.add(k)
                    if st.get('Strike') or st.get('Play'):
                        acted[k] = st.get('After', 0)
                    if st.get('Enter'):
                        at[k] = tuple(st['Enter'])
                    if st.get('Face') and st['Face'] in scene['Cast']:
                        turns += 1
                    if st.get('Strike') and st.get('Push'):
                        tk = st['Strike']
                        du, dv = at[tk][0] - at[k][0], at[tk][1] - at[k][1]
                        d = math.hypot(du, dv)
                        if d > 0:
                            at[tk] = (round(at[tk][0] + du / d * st['Push']), round(at[tk][1] + dv / d * st['Push']))
                    if st.get('Move') and k not in horse:
                        du, dv = st['Move'][0] - at[k][0], st['Move'][1] - at[k][1]
                        n += 1
                        if not (du == 0 or dv == 0 or abs(du) == abs(dv)):
                            odd += 1
                        sp = st.get('Speed', 1)
                        worst = max(worst, sp)
                        t = st.get('After', 0)
                        if busy.get(k, (None, 0))[0] is g and t < busy[k][1] - .03:
                            cut += 1
                        if busy.get(k, (None, 0))[0] is g and .05 < t - busy[k][1] < 1 and acted.get(k, -9) < busy[k][1] - .5:
                            halts += 1      # stopped and set off again within a second: a walk in fits and starts
                        walked += math.hypot(du, dv)
                        busy[k] = (g, t + math.hypot(du, dv) * STEP / sp)
                        at[k] = tuple(st['Move'])
    print(f'audit: {n} walks, {odd} not along one of eight directions, {cut} begun before the last one ended, fastest pace {worst} '
          f'({worst / STEP / 60:.3f} cells = {worst / STEP / 60 * 64:.1f} screen px a frame), {turns} turns of a standing man (each to a foe by name), '
          f'{halts} halts of under a second between two walks with no blow struck in between ({halts / max(1, walked) * 100:.1f} a hundred cells walked, {walked:.0f} cells in all)')


SAY_SHIFT = {}
SAY_BY = {'네? 장군?': key[by_group['archer'][9]]}      # an archer further along the wall, so the bubbles on it stand clear of each other


def bubbles(t0, t1):
    out = []
    for bb in rec['bubbles']:
        if t0 <= bb['t'] < t1:
            out.append(dict(T=bb['t'] + SAY_SHIFT.get(bb['text'], 0), Actor=SAY_BY.get(bb['text'], key[bb['id']]), Say=bb['text'], _who=bb['id']))
    return out


def say_alive(steps):
    """Drops the bubbles of people who are down by then."""
    return [{k: v for k, v in st.items() if k != '_who'} for st in steps
            if '_who' not in st or st['_who'] not in fall_at or fall_at[st['_who']][0] > st['T']]


# --- c26-a01: 유비 calls up to the wall ---------------------------------------------------------------------------------
lines['c26-a01'].append([[dict(Actor='유비', Look='채모')]])

# --- c26-a04 "쏴라!": archers fan across the front line without crossing, so the whole line shields up and sparks -----
V0, V1 = 5.0, 9.0
front = sorted(by_group['front'], key=lambda f: pos[f][0])
WEST_SLOTS = [(0, 1, 2, 3, 4), (1, 2, 3, 4, 5), (0, 2, 4, 5, 6)]
EAST_SLOTS = [(9, 10, 11, 12, 13), (8, 9, 10, 11, 12), (7, 8, 9, 11, 13)]
CHATTER = {by_group['folk'][0]: '문을 열어 주시오…', by_group['folk'][9]: '아이가 굶고 있소', by_group['folk'][14]: '제발…', by_group['folk'][18]: '살려 주시오'}
extra = [dict(T=V0, Actor='채모', Play='action')] + [dict(T=V0, Actor=key[i], Chatter='-') for i in CHATTER]
for n, i in enumerate(by_group['archer']):
    for k in range(3):
        if k == 2 and n % 3:
            continue
        slot = WEST_SLOTS[k][n] if n < 5 else EAST_SLOTS[k][n - 5]
        tg = front[slot]
        tu, tv = pos[tg]
        t = V0 + .3 + k * .95 + rnd.uniform(0, .14)
        short = rnd.random() < .18
        # on the man's shield, round his body; or short, on the bank before the line — never two in one spot
        land = scatter((tu, min(-6.8, tv + rnd.uniform(1.1, 1.7)) if short else tv + .1), .28 if short else .18)
        st = dict(T=t, Actor=key[i], Play='attack', Arrow=land)
        if not short:
            st['ArrowAt'] = key[tg]     # the engine has him block as it lands, with the block's sparks
        extra.append(st)
extra += bubbles(V0, V1)
extra.append(dict(T=V0 + 1.1, Actor='유비', Emote='!'))
run('c26-a04', 1, V0, V1, say_alive(extra))

# --- c26-a05: 장비 starts for the gate and comes back -----------------------------------------------------------------------
run('c26-a05', 0, 8.5, 9.5)
run('c26-a05', 1, 9.5, 10.5, [dict(T=9.6, Actor='장비', Look='유비')])

# --- c26-a06 "모두 물러나라!": everything after it on one clock — the fall back, "조조군이다!", the riders on the west flank,
# 채모's order from the wall (a bubble), the 형주 foot over the bridge, the press, the rout into the folk, the retreat east
A0, A1 = 12.0, SEND
ORDER = 28.2            # 채모: "성문을 열어라!" (after ~5.6s of watching 장비·조운 fight)
crier = min(by_group['rear'], key=lambda f: plan(f, 16)[0])    # the man at the host's north-west corner
extra = [dict(T=12.3, Follow='유비'), dict(T=16.0, Actor=key[crier], Shout='조조군이다!', ShoutSize=40),
         dict(T=18.2, Follow='장비'),
         # the camera goes to 채모 only as he gives the order: he comes to the lower left quarter, the bridge to the middle
         dict(T=ORDER - .6 * K, Follow='-'), dict(T=ORDER - .6 * K, CamAt=GATE_SHOT),
         dict(T=ORDER, Actor='채모', Play='action'), dict(T=ORDER, Actor='채모', Say='성문을 열어라! 승상의 군사에 호응한다!'),
         dict(T=40.5, Follow='유비'),
         dict(T=58.8, Fade='out')]
extra += bubbles(A0, A1 + 1)
run('c26-a06', 1, A0, A1, say_alive(extra), last=True)


def tidy(x):
    if isinstance(x, dict):
        return {k: tidy(v) for k, v in x.items() if not k.startswith('_') and v not in ('', None, [], {})}
    if isinstance(x, list):
        return [tidy(v) for v in x]
    if isinstance(x, float):
        return int(x) if x == int(x) else round(x, 2)
    return x


def main():
    for k, v in sorted(stats.items()):
        print(f'{v:5d} {k}')
    path = ROOT / 'assets/scenes/ch26.json'
    doc = json.loads(path.read_text())
    old = doc['Scenes'].get(SCENE, {})
    scene = {'Map': MAP}
    if old.get('Music'):
        scene['Music'] = old['Music']
    ambient = [{'CamAt': [8, -7]}] + [dict(Actor=key[i], Chatter=text) for i, text in CHATTER.items()]
    scene.update({'Steps': .3, 'Nodes': NODES, 'Ambient': ambient, 'Cast': tidy(cast),
                  'Beats': {n: [[tidy(g) for g in line] for line in groups] for n, groups in lines.items() if groups}})
    doc['Scenes'][SCENE] = scene
    if '--dry' not in sys.argv:
        write(path, doc['Scenes'])
    audit(scene)
    n = sum(len(g) for groups in lines.values() for line in groups for g in line)
    print('wrote', SCENE, len(cast), 'cast', n, 'steps')


if __name__ == '__main__':
    main()
