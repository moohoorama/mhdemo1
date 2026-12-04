"""Convert chibi_shore_plan/sim.js (2D vector crowd simulation) into Title Reel shot 19 `shore`."""
import json
import math
import random
import subprocess
from collections import defaultdict
from pathlib import Path

HERE = Path(__file__).resolve().parent
STEP8 = [(1, 0), (0, 1), (-1, 0), (0, -1), (1, 1), (1, -1), (-1, 1), (-1, -1)]
TICK = 0.4
LEAD = 1.4
WDT = 0.02
STEP = 0.28
STRIKE_TEMPO = 1.6
IMPACT = 0.29
SWING = 0.62
RELEASE = 0.2


def r2(x):
    return round(x + 1e-9, 2)


def cheb(a, b):
    return max(abs(a[0] - b[0]), abs(a[1] - b[1]))


def octile(a, b):
    dx, dy = abs(a[0] - b[0]), abs(a[1] - b[1])
    return max(dx, dy) + 0.41 * min(dx, dy)


def dir8(du, dv):
    a = math.degrees(math.atan2((du + dv) * 8, (du - dv) * 16)) % 360
    return ['E', 'SE', 'S', 'SW', 'W', 'NW', 'N', 'NE'][int((a + 22.5) / 45) % 8]


def build_shore(Shot, ROOT, FOOT):
    rec = json.loads(subprocess.run(
        ['node', str(HERE / 'chibi_shore_plan/export.js')],
        check=True, capture_output=True, text=True,
    ).stdout)
    ENTS, SEND, DT = rec['ents'], rec['SEND'], rec['dt']
    U0, U1, V, SHORE, T0, CS = rec['U0'], rec['U1'], rec['V'], rec['SHORE'], rec['T0'], rec['CS']
    N = len(ENTS)
    rnd = random.Random(1909)

    s = Shot('shore', 'S_title_chibi_shore', (U0, V + 10), radius=.48, time='night', hold=.4)
    per = STEP / CS
    run_dist = math.hypot(U0 - U1, 10)
    along = lambda t: min(1, max(0, t - T0) * CS / STEP / run_dist)
    cam_at = lambda t: (U0 + (U1 - U0) * along(t), (V + 10) + (V - (V + 10)) * along(t))
    s.cams += [(u, V) for u in range(U0 - 6, U1 - 1, -6)] + [(U1, V)]
    s.actor('cam#1', (U0, V + 10), 'NW', 'light_infantry', 'wu', Off=True)
    s.ambient.append(dict(Follow='cam#1'))

    # Fires & burning huts
    fires = [tuple(f) for f in rec['fires']]
    huts = [tuple(h) for h in rec['huts']]
    s.ambient += [dict(Effect='fire', At=[r2(u), r2(v)]) for u, v in fires] + [
        dict(Effect='bigfire', At=[r2(u), r2(v)]) for u, v in huts
    ]
    s.block(*(fires + huts))

    # Avoid moored boats / landing stages for Wu landing boats
    objs = json.loads((ROOT / 'assets/graphics/maps/S_title_chibi_shore.json').read_text())['objects']
    moored = {o[1] // 2 + d for o in objs if o[0].startswith(('boat', 'sbridge')) and o[2] // 2 > SHORE for d in (-1, 0, 1)}
    valid_shore_u = [u for u in range(U0 - 6, U0 + 18) if s.cell(u, SHORE + 1) == '~' and s.open(u, SHORE) and u not in moored]

    def sample(t):
        return max(0, min(len(rec['u']) - 1, round(t / DT)))

    def plan_uv(i, t):
        k = sample(t)
        return rec['u'][k][i], rec['v'][k][i]

    def open_land(c):
        u, v = c
        return -84 <= u <= 34 and -36 <= v <= SHORE and s.open(u, v) and s.cell(u, v) == '.'

    def near_free(want, used, reach=5):
        best, bd = None, 1e9
        cu, cv = round(want[0]), round(want[1])
        for du in range(-reach, reach + 1):
            for dv in range(-reach, reach + 1):
                c = (cu + du, cv + dv)
                if c in used or not open_land(c):
                    continue
                d = math.hypot(c[0] - want[0], c[1] - want[1])
                if d < bd:
                    best, bd = c, d
        return best

    # Create cast
    key, pos, cell, alive, on, gone, down = {}, {}, {}, set(), set(), set(), {}
    face8, thrown = {}, {}
    counts = defaultdict(int)
    boat_slot = {}
    used_init = set()
    used_boat_u = set()

    for e in ENTS:
        i = e['id']
        base = '조조군' if e['side'] == 'wei' else '오군'
        counts[base] += 1
        k = f'{base}#{counts[base]}'
        key[i] = k
        if e['ride']:
            spr = 'light_cavalry'
        elif e['bow']:
            spr = 'archer'
        elif e['side'] == 'wu':
            spr = rnd.choice(['guards', 'light_infantry', 'guards'])
        else:
            spr = rnd.choice(['light_infantry', 'guards', 'light_infantry'])
        fac = 'wei' if e['side'] == 'wei' else 'wu'

        if e['boat']:
            want_u = round(plan_uv(i, 0)[0])
            bu = min((u for u in valid_shore_u if u not in used_boat_u), key=lambda u: abs(u - want_u), default=None)
            if bu is None:
                gone.add(i)
                continue
            used_boat_u.add(bu)
            boat_slot[i] = bu
            s.actor(k, (bu, 10), 'NE', spr, fac, Off=True)
            pos[i] = cell[i] = (bu, 10)
            face8[i] = 'NE'
            alive.add(i)
        elif e['off']:
            u0, v0 = plan_uv(i, e['start'])
            c = near_free((u0, v0), used_init, reach=8)
            # Push outside camera circle at spawn time if needed
            if c is None or not s.outside(*c, cam=cam_at(e['start']), margin=10):
                du_push = 1 if e['group'] == 'wu_rear' else 0
                dv_push = -1 if e['group'] == 'wu_ne' else (1 if e['group'] == 'wu_sw' else 0)
                base_c = c or (round(u0), round(v0))
                found = None
                for step_k in range(1, 22):
                    cand = (base_c[0] + du_push * step_k, base_c[1] + dv_push * step_k)
                    if open_land(cand) and cand not in used_init and s.outside(*cand, cam=cam_at(e['start']), margin=10):
                        found = cand
                        break
                c = found
            if c is None:
                gone.add(i)
                continue
            f_init = 'NW' if e['group'] == 'wu_rear' else ('SW' if e['group'] == 'wu_ne' else 'NE')
            s.actor(k, c, f_init, spr, fac, Off=True)
            pos[i] = cell[i] = c
            face8[i] = f_init
            alive.add(i)
        else:
            u0, v0 = plan_uv(i, 0)
            c = near_free((u0, v0), used_init, reach=6)
            if c is None:
                gone.add(i)
                continue
            used_init.add(c)
            s.actor(k, c, 'NW', spr, fac)
            pos[i] = cell[i] = c
            face8[i] = 'NW'
            on.add(i)
            alive.add(i)
            if e['ride'] and e['die'] is not None:
                tk = f'낙마#{i}'
                thrown[i] = tk
                s.actor(tk, (-80, -34), 'NW', 'light_infantry', 'wei', Off=True)

    blows_by = defaultdict(list)
    for b in rec['blows']:
        blows_by[b['a']].append(b)
        blows_by[b['b']].append(b)

    steps = []
    seq = [0]

    def emit(t, **st):
        seq[0] += 1
        steps.append([t, seq[0], st])
        return steps[-1]

    emit(T0, Actor='cam#1', Move=[U1, V], Ease='line', Speed=CS, Free=True)

    # Launch Wu landing boats cleanly
    boat_landed = set()
    for i, bu in boat_slot.items():
        e = ENTS[i]
        t0 = r2(e['start'])
        k = key[i]
        boat = f'boat_v#{k}'
        emit(t0, Actor=k, Enter=[bu, 10], Move=[bu, SHORE], Ease='line', Speed=1.6, _boat=True)
        emit(t0, Prop=[boat, bu, 10])
        emit(t0 + 0.02, Prop=[boat, k], _ride=True)
        t_land = t0 + (10 - SHORE - 1) * STEP / 1.6
        emit(t_land, Prop=[boat, bu, SHORE + 1.2])
        e['landT'] = t_land + 0.35

    free_at = defaultdict(float)
    stuck = defaultdict(float)
    last_move = {}
    done_blow = set()
    goal = {}
    running = set()
    dur_total = r2(run_dist * per + T0)

    def pace(i, far):
        if ENTS[i]['ride']:
            if far >= 4.5:
                running.add(i)
            elif far <= 2.0:
                running.discard(i)
            return 1.55 if i in running else 1.2
        if ENTS[i]['side'] == 'wu':
            if far >= 3.5:
                running.add(i)
            elif far <= 1.5:
                running.discard(i)
            return 1.3 if i in running else 1.0
        if far >= 3.5:
            running.add(i)
        elif far <= 1.5:
            running.discard(i)
        return 0.95 if i in running else 0.72

    def foe_of(i, t):
        best, bd = None, 1e9
        for bl in blows_by[i]:
            d = bl['t'] - t
            if -1.0 <= d <= 1.4 and abs(d) < bd:
                o = bl['b'] if bl['a'] == i else bl['a']
                if o in alive and o in on and o not in gone:
                    best, bd = o, abs(d)
        return best

    def fell(o, t):
        alive.discard(o)
        if ENTS[o]['ride'] and o in thrown:
            emit(t, Actor=key[o], Drop=thrown[o], Sprite='light_cavalry_horse')
            far = (-82, max(-34, pos[o][1] - 4))
            d = math.hypot(far[0] - pos[o][0], far[1] - pos[o][1])
            emit(t + 0.05, Actor=key[o], Move=list(far), Ease='in', Free=True, Speed=2.0)
            emit(t + 0.05 + d * STEP / 2.0 + 0.1, Actor=key[o], Hide=True)
            gone.add(o)
        else:
            down[o] = pos[o]

    def strike(i, t, occ):
        for bl in blows_by[i]:
            if bl['a'] != i or id(bl) in done_blow or t < bl['t'] - IMPACT:
                continue
            o = bl['b']
            if o not in alive or o not in on or o in gone:
                done_blow.add(id(bl))
                continue
            if cheb(pos[i], pos[o]) > 1 or free_at[o] > t + 0.05:
                if t > bl['t'] + 0.9:
                    done_blow.add(id(bl))
                continue
            done_blow.add(id(bl))
            last_move.pop(i, None)
            free_at[o] = max(free_at[o], t + IMPACT + 0.08)
            st = dict(Actor=key[i], Strike=key[o], Tempo=STRIKE_TEMPO, FaceTarget=True)
            if bl['kill'] and not ENTS[o]['ride']:
                st['Kill'] = True
            elif bl['hit'] or bl['kill']:
                st['React'] = 'hit'
                if not bl['kill'] and t >= free_at[o] - 1e-9:
                    du, dv = pos[o][0] - pos[i][0], pos[o][1] - pos[i][1]
                    if (du == 0) != (dv == 0):
                        pc = (pos[o][0] + (1 if du > 0 else -1 if du < 0 else 0),
                              pos[o][1] + (1 if dv > 0 else -1 if dv < 0 else 0))
                        if pc not in occ and pc not in down.values() and open_land(pc):
                            st['Push'] = 1
                            occ.discard(pos[o])
                            occ.add(pc)
                            pos[o] = pc
                            last_move.pop(o, None)
                            free_at[o] = max(free_at[o], t + IMPACT + 0.38)
            emit(t, **st)
            face8[i] = dir8(pos[o][0] - pos[i][0], pos[o][1] - pos[i][1])
            if bl['kill']:
                fell(o, t + IMPACT)
            free_at[i] = t + SWING
            return True
        return False

    def step(i, t, occ):
        g = goal.get(i)
        if g is None or g == pos[i]:
            return False
        here = octile(pos[i], g)
        best, bs = None, here - 0.01 + (0.6 if stuck[i] > 0.4 else 0)
        for du, dv in STEP8:
            c = (pos[i][0] + du, pos[i][1] + dv)
            if c in occ or not open_land(c):
                continue
            if du and dv and ((pos[i][0] + du, pos[i][1]) in occ or (pos[i][0], pos[i][1] + dv) in occ):
                continue
            sc = octile(c, g) + (0 if face8[i] == dir8(du, dv) else 0.02)
            if sc < bs:
                best, bs = (du, dv), sc
        if best is None:
            stuck[i] += WDT
            return False
        stuck[i] = 0
        du, dv = best
        c = (pos[i][0] + du, pos[i][1] + dv)
        sp = pace(i, here)
        dur = math.hypot(du, dv) * STEP / sp
        d = dir8(du, dv)
        back = False
        f = foe_of(i, t)
        if f is not None and cheb(pos[i], pos[f]) <= 2 and du * (pos[f][0] - pos[i][0]) + dv * (pos[f][1] - pos[i][1]) < 0:
            back = True
            if pos[f] != pos[i]:
                fd = dir8(pos[f][0] - pos[i][0], pos[f][1] - pos[i][1])
                if fd != face8[i]:
                    emit(t, Actor=key[i], Face=key[f])
                    face8[i] = fd
                    last_move.pop(i, None)
        lm = last_move.get(i)
        if lm and lm['dir'] == (du, dv) and lm['sp'] == sp and lm['back'] == back and abs(lm['end'] - t) < 0.03:
            lm['st']['Move'] = list(c)
            lm['end'] = t + dur
        else:
            st = dict(Actor=key[i], Move=list(c), Ease='line', Free=True, Speed=sp)
            if back:
                st['Back'] = True
            e_st = emit(max(0, t - (0.017 if lm and abs(lm['end'] - t) < 0.03 else 0)), **st)
            last_move[i] = dict(st=e_st[2], dir=(du, dv), sp=sp, back=back, end=t + dur)
        if not back:
            face8[i] = d
        occ.discard(pos[i])
        occ.add(c)
        pos[i] = c
        free_at[i] = t + dur
        return True

    ticks = [k * TICK for k in range(int(round(dur_total / TICK)) + 1)]
    for a, b in zip(ticks, ticks[1:]):
        # Bring on off-stage Wu units at their start time (boats join land walker at landT)
        for i in sorted(alive - on - gone):
            e = ENTS[i]
            if e['boat']:
                if a >= e['landT'] and i not in boat_landed:
                    boat_landed.add(i)
                    pos[i] = cell[i] = (boat_slot[i], SHORE)
                    on.add(i)
                    free_at[i] = a
            elif e['off'] and a >= e['start']:
                c = pos[i]
                if c not in set(pos[j] for j in on) and s.outside(*c, cam=cam_at(a), margin=8):
                    on.add(i)
                    emit(a, Actor=key[i], Enter=list(c))
                    free_at[i] = a

        used = set(down.values())
        for i in sorted(on & alive - gone):
            u, v = plan_uv(i, min(b + LEAD, SEND))
            if math.hypot(u - cell[i][0], v - cell[i][1]) <= 0.72 and cell[i] not in used:
                used.add(cell[i])
                goal[i] = cell[i]
            else:
                c = near_free((u, v), used, reach=5) or cell[i]
                cell[i] = c
                used.add(c)
                goal[i] = c

        t = a
        while t < b - 1e-9:
            occ = set(pos[j] for j in on & alive - gone) | set(down.values())
            for i in sorted(on & alive - gone):
                if i not in alive or t < free_at[i] - 1e-9:
                    continue
                now = max(free_at[i], t - WDT) if t - free_at[i] < WDT else t
                if strike(i, now, occ):
                    continue
                step(i, now, occ)
            t += WDT

        # Arrows in (a, b]
        for ar in rec['arrows']:
            if not a < ar['t0'] <= b:
                continue
            i, o = ar['from'], ar['to']
            if i not in on or i not in alive or i in gone:
                continue
            land = [ar['u'], min(SHORE - 0.5, ar['v'])]
            st = dict(Actor=key[i], Play='attack', Arrow=land)
            if ar['fire']:
                st['FireArrow'] = True
            if o in on and o in alive and o not in gone and math.hypot(pos[o][0] - land[0], pos[o][1] - land[1]) < 2.2:
                st['ArrowAt'] = key[o]
                st['Arrow'] = [pos[o][0], pos[o][1]]
            emit(max(0, ar['t0'] - RELEASE), **st)
            free_at[i] = max(free_at[i], ar['t0'] + 0.35)
            last_move.pop(i, None)

    steps.sort(key=lambda x: (x[0], x[1]))
    g = []
    for t, _, st in steps:
        after = r2(max(0, t))
        if after:
            st['After'] = after
        g.append(st)
    g.append(dict(Wait=dur_total))
    s.extra['End'] = r2(dur_total - 0.5)
    s.group(g)
    # audit sub-second halts between walks
    at = {k: tuple(a['At']) for k, a in s.cast.items()}
    busy, acted, halts, walked, nwalks = {}, {}, 0, 0.0, 0
    for st in g:
        k = st.get('Actor')
        if st.get('Strike') or st.get('Play'):
            acted[k] = st.get('After', 0)
        if st.get('Enter'):
            at[k] = tuple(st['Enter'])
        if st.get('Move') and k and not k.startswith('cam#'):
            du, dv = st['Move'][0] - at[k][0], st['Move'][1] - at[k][1]
            sp = st.get('Speed', 1)
            t0 = st.get('After', 0)
            if k in busy and 0.05 < t0 - busy[k] < 1.0 and acted.get(k, -9) < busy[k] - 0.3:
                halts += 1
            d = math.hypot(du, dv)
            walked += d
            nwalks += 1
            busy[k] = t0 + d * STEP / sp
            at[k] = tuple(st['Move'])
    print(f'shore audit: {nwalks} walks, {halts} halts (<1s) in {walked:.0f} cells ({halts / max(1, walked) * 100:.1f} per 100 cells)')
    return s
