#!/usr/bin/env python3
"""26장 당양 돌파 (scene c26-break on S_changban_road): 조운, 아두 at his chest, rides south-west down the road; 하후은
and his ten riders bar it. One pass: 하후은 is thrown from the saddle, the 청강검 he carried spins up and stands in the
ground behind him; 조운 bends from the saddle, pulls it out and rides on. The riders turn and chase. They come up one
at a time (right, then left), then one on each side, then three at once — one speared, two whose spears he takes on
his shaft together and spears as theirs are knocked aside — and at last three together: a flash, the sound of a
sword, all three fall, and he rides straight on. They come hard on each other's heels (half a second or so apart), so
he never has a breath between them.

  python3 tools/scene_beats/changban_break.py     # writes the scene into assets/scenes/ch26.json (checks first)

Everything runs on one clock from the end of 하후은's line (the beats after it). 조운 rides straight down the road at
a steady gallop (Ease line), so where he is at any moment is known; each rider is moved to come up beside him (one
lane over) exactly when the blow lands, and keeps pace there until it falls. A rider thrown (Drop) leaves its horse
running on; the horse then slows and drifts out to the side as 조운 draws away from it. The script checks that every
blow lands within reach and that no two riders share a lane at the same place.
"""
import json
import math
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / 'tools/scene_maps'))
from scene_format import write  # noqa: E402

STEP = .28
SCENE, LINE = 'c26-break', 'c26-e01'
ZY = '조운'
EN = '하후은'
GALLOP = 1.6                       # 조운's speed
ZY_CPS = GALLOP / STEP             # cells a second
ZY_U, ZY_V0 = 6, 10                # where he waits during 하후은's line
IMPACT = {'thrust_r': .244, 'thrust_l': .244, 'parry': .24, 'pickup': .43, 'attack': .46, 'sweep': .134}
LOOK = 1.0                         # look_l / look_r
QUICK = 1.6                        # tempo of the two thrusts after the parry
FOE_TEMPO = 2.4                    # the riders' own blows: quick and short, so the stab shows
FOE_STAB = .46 / FOE_TEMPO         # their attack's impact at that tempo (light_cavalry attack frames 180,280,240,200)
FOE_HOLD = .24 / FOE_TEMPO         # the stab frame shown before anything cuts it


def r2(x):
    return round(x, 3)


def zy_v(t):
    return ZY_V0 + ZY_CPS * t


class Track:
    """An actor's straight legs on the clock, for the checks: (t0, t1, from, to)."""

    def __init__(self, at):
        self.legs, self.at0 = [], tuple(at)

    def move(self, t0, to, speed):
        frm = self.pos(t0)
        dur = math.hypot(to[0] - frm[0], to[1] - frm[1]) * STEP / speed
        self.legs = [l for l in self.legs if l[0] < t0]
        if self.legs and self.legs[-1][1] > t0:  # a new move cuts the old one short where it is
            a, b, f, g = self.legs[-1]
            self.legs[-1] = (a, t0, f, frm)
        self.legs.append((t0, t0 + dur, frm, tuple(to)))
        return dur

    def pos(self, t):
        p = self.at0
        for a, b, f, g in self.legs:
            if t < a:
                break
            k = 1 if b <= a else min(1, (t - a) / (b - a))
            p = (f[0] + (g[0] - f[0]) * k, f[1] + (g[1] - f[1]) * k)
        return p


steps, tracks, blows = [], {}, []


def step(**kw):
    kw = {k: (r2(v) if isinstance(v, float) else v) for k, v in kw.items()}
    steps.append(kw)


def move(actor, t, to, speed, **kw):
    dur = tracks[actor].move(t, to, speed)
    step(Actor=actor, Move=[r2(to[0]), r2(to[1])], Speed=r2(speed), Ease=kw.pop('Ease', 'line'), After=t, **kw)
    return t + dur


def speed_for(actor, t0, to, t1):
    p = tracks[actor].pos(t0)
    return math.hypot(to[0] - p[0], to[1] - p[1]) * STEP / max(.05, t1 - t0)


def strike(by, at, motion, land, tempo=1., **kw):
    t = land - IMPACT[motion] / tempo
    step(Actor=by, Strike=at, Motion=motion, After=t, **({'Tempo': tempo} if tempo != 1 else {}), **kw)
    blows.append((by, at, land))


# ---- the cast ----------------------------------------------------------------------------------------------------
cast = {
    ZY: dict(At=[ZY_U, ZY_V0], Face='SW', Sprite='zhaoyun', Off=True, Hold=True),
    EN: dict(At=[5, 19], Face='NE', Sprite='royal_guard', Faction='wei', Hold=True),
    '낙마#하후은': dict(At=[0, 0], Face='SW', Sprite='light_infantry', Faction='wei', Off=True),
}
# the riders behind 하후은, in six lanes clear of the road (u 2-4, 8-10), two cells apart along each
RIDERS = {0: (4, 21), 1: (8, 21), 2: (3, 23), 3: (9, 23), 4: (4, 25), 5: (8, 25), 6: (3, 27), 7: (9, 27),
          8: (2, 25), 9: (10, 25)}
for i, at in RIDERS.items():
    cast[f'기병#{i}'] = dict(At=list(at), Face='NE', Sprite='light_cavalry', Faction='wei', Hold=True)
    cast[f'낙마#{i}'] = dict(At=[0, 0], Face='SW', Sprite='light_infantry', Faction='wei', Off=True)
for k, c in cast.items():
    tracks[k] = Track(c['At'])

# ---- before the line: 조운 rides in from the village and pulls up facing the riders ---------------------------------
enter = [[dict(Actor=ZY, Enter=[ZY_U, -4], Move=[ZY_U, ZY_V0], Speed=1.6, Ease='out', End='SW'),
          dict(Actor=EN, After=.9, Emote='!')] +
         [dict(Actor=f'기병#{i}', After=r2(1 + .06 * i), Look='SW' if i % 3 else 'NE') for i in range(0, 10, 2)],
         [dict(Wait=.3)]]

# ---- after the line: the ride -------------------------------------------------------------------------------------
END_V = 140
CLASH = (10 - ZY_V0 + 9) / (ZY_CPS + 5)  # 하후은 charges at 5 cells a second: where they meet
step(Follow=ZY)
step(Actor=ZY, Gait='ride')  # leaning over the horse's neck from here on
STOP_T = 8.1  # the last three fall to one cut of the sword; 조운 rides straight on
RIDE_ON = STOP_T + 1.0  # the held ride ends here; a free one goes on past the screen's edge
move(ZY, 0, (ZY_U, zy_v(RIDE_ON)), GALLOP)
move(EN, 0, (5, 4), 5 * STEP)
strike(ZY, EN, 'thrust_r', CLASH, React='hit', Crit=True)
step(Actor=EN, Drop='낙마#하후은', Sprite='royal_guard_horse', After=CLASH + .02)
move(EN, CLASH + .3, (1, tracks[EN].pos(CLASH + .3)[1] - 3), .8, Ease='out', Free=True)

# the sword: up from 하후은's hands, spinning, down behind him beside the road; 조운 bends and takes it as he passes
GRAB = 2.0
SWORD = [6.8, r2(zy_v(GRAB) + .3)]
step(Actor=EN, Effect='sword_throw', At=SWORD, After=CLASH)
step(Actor=ZY, Play='pickup', After=GRAB - IMPACT['pickup'])
step(Effect='sword_take', At=SWORD, After=GRAB)

# the riders charge behind their leader, pull up as he falls, freeze a beat and turn after 조운
for i, at in RIDERS.items():
    key = f'기병#{i}'
    move(key, .15 + .04 * i, (at[0], at[1] - 5), 1.25, Ease='out')
    if i in (0, 3, 5, 8):  # a few of them cry out; the rest just pull up
        step(Actor=key, Emote='!', After=CLASH + .25 + .07 * i)

# who comes up when, on which side (inner lane), and when it falls: one at a time, one each side, three, three
RIGHT, LEFT, BEHIND = 5, 7, 6
# the lane each rider comes up: the first to arrive nearest the road, so a rider cutting in never crosses one still
# coming up behind it; the one that comes up behind him rides straight up the road
APPROACH = {6: 4, 4: 3, 8: 2, 2: 1, 0: 4, 7: 8, 5: 9, 9: 10, 3: 11, 1: 6}
CUT = .6  # seconds a rider takes to come in from its outer lane beside him
# the riders nearest him after they pull up come first, so nobody overtakes another in its lane
# they come hard on each other's heels, half a second or so apart, so he never has a breath between them
R_CLASH, L_CLASH = 6.6, 6.9  # the two who stab at him a breath apart: he meets each spear with a thrust of his own
PLAN = [  # rider, side lane, arrives, falls
    (6, RIGHT, 3.2, 3.2),
    (7, LEFT, 4.0, 4.0),
    (4, RIGHT, 5.0, 5.0),
    (5, LEFT, 5.35, 5.35),
    (8, RIGHT, 6.3, 6.3),
    (9, LEFT, L_CLASH, 7.2),
    (2, RIGHT, R_CLASH, 7.5),
    (0, RIGHT, STOP_T - .1, STOP_T + .02),
    (3, LEFT, STOP_T - .1, STOP_T + .02),
    (1, BEHIND, STOP_T - .1, STOP_T + .02),
]
QUICKS = {(5, 5.35), (9, 7.2), (2, 7.5)}  # no time for a full thrust after the one before
for n, (i, lane, arrive, fall) in enumerate(PLAN):
    key = f'기병#{i}'
    turn = CLASH + .6 + .05 * n
    step(Actor=key, Face='SW', After=turn)
    start = turn + .25
    own = RIDERS[i][0]
    gap = -1.2 if lane == BEHIND else 0
    # up its lane, then in beside him
    outer = APPROACH[i]
    side = (outer, zy_v(arrive - CUT) - (3.2 if i == 2 else 1.6))
    here = tracks[key].pos(start)
    into = (outer, here[1] + 1.5)  # into its lane at once, while the riders are still strung out along the road
    start = move(key, start, into, 1.6)
    move(key, start, side, speed_for(key, start, side, arrive - CUT))
    beside = (lane, zy_v(arrive) + gap)
    move(key, arrive - CUT, beside, speed_for(key, arrive - CUT, beside, arrive))
    move(key, arrive, (lane, zy_v(arrive + 4) + gap), GALLOP)  # keeps pace beside him
    if fall < STOP_T:
        motion = 'thrust_r' if lane == RIGHT else 'thrust_l'
        if (i, fall) in QUICKS:
            strike(ZY, key, motion, fall, QUICK, React='hit')
        else:
            strike(ZY, key, motion, fall, React='hit')
    step(Actor=key, Drop=f'낙마#{i}', Sprite='light_cavalry_horse', After=fall + .02)
    tracks[f'낙마#{i}'] = Track(tracks[key].pos(fall))
    veer = .05 if fall >= STOP_T else .12
    here = tracks[key].pos(fall + veer)
    out = {RIGHT: -2, LEFT: 13, BEHIND: -4}[lane]  # off the road altogether, still running, slowing as it goes
    move(key, fall + veer, (out, here[1] + (4 if lane == BEHIND else 6)), 2.2, Ease='out', Free=True)

# between blows he looks to either side, still bent over the neck, at who is coming up there; a look still turning
# when a thrust begins is cut by it (the thrust's first frame has the head already round)
for row, t in (('look_l', 2.45), ('look_r', 5.65)):  # none after 7.25: the sword sheet has no look rows
    step(Actor=ZY, Play=row, After=t)

# two stab at him a breath apart, right then left: he drives his own spear at each, point to point, and turns it
# aside (their blows land on him as blocks); then he spears the left one and the right one
for i, clash, row, tempo in ((2, R_CLASH, 'thrust_r', 1.), (9, L_CLASH, 'thrust_l', QUICK)):
    step(Actor=f'기병#{i}', Strike=ZY, React='none', Tempo=FOE_TEMPO, After=r2(clash - FOE_STAB))
    step(Actor=ZY, Play=row, After=r2(clash - IMPACT[row] / tempo), **({'Tempo': tempo} if tempo != 1 else {}))
    step(Actor=f'기병#{i}', Play='hit', After=r2(clash + FOE_HOLD))  # the spear knocked aside once its stab has shown

# the last three wind up together; a flash as he draws the sword (it hides the spear going), then one sweep round
# the front from his right to his left, its band trailing the blade, and they are down before their spears land
DRAW = .5  # the flash as he draws (0.5 s): it has all but cleared when the swing and its trail come
for i in (0, 3, 1):  # they stab together; their points are out just before the blade reaches them
    step(Actor=f'기병#{i}', Play='attack', Tempo=FOE_TEMPO, After=r2(STOP_T - FOE_STAB - .06))
step(Effect='flash', After=STOP_T - DRAW)
step(Actor=ZY, Sprite='zhaoyun_sword', After=STOP_T - DRAW)
strike(ZY, '기병#0', 'sweep', STOP_T, React='hit', Crit=True)
move(ZY, RIDE_ON - .1, (ZY_U, END_V), GALLOP, Free=True)  # on at the same gallop, before the held ride runs out
step(Follow='-', After=r2(STOP_T + 1.3))
step(Wait=r2(STOP_T + 2.8))
stop = STOP_T


# ---- checks ---------------------------------------------------------------------------------------------------------
def check():
    bad = []
    for by, at, land in blows:
        a, b = tracks[by].pos(land), tracks[at].pos(land)
        d = max(abs(a[0] - b[0]), abs(a[1] - b[1]))
        if d > 1.3:
            bad.append(f'{by} -> {at} at {land:.2f}: {d:.2f} cells apart')
    riders = [f'기병#{i}' for i in RIDERS]
    run = {}  # a pair passing across each other for a moment is fine; riding on top of each other is not
    for t in [x / 10 for x in range(0, 170)]:
        seen = tracks[ZY].pos(t)[1]
        for i, a in enumerate(riders):
            for b in riders[i + 1:]:
                p, q = tracks[a].pos(t), tracks[b].pos(t)
                if abs(p[1] - seen) > 8:  # off the screen, behind him
                    continue
                if abs(p[0] - q[0]) < .5 and abs(p[1] - q[1]) < 1.2:
                    run[a, b] = run.get((a, b), 0) + 1
                    if run[a, b] == 3:
                        bad.append(f'{a} and {b} share a lane at {t:.1f}s ({p[0]:.1f},{p[1]:.1f})')
                else:
                    run[a, b] = 0
    zy = [tracks[ZY].pos(t / 10) for t in range(0, 170)]
    for k in riders + [EN]:
        for t in range(0, 170):
            p = tracks[k].pos(t / 10)
            if abs(p[0] - zy[t][0]) < .5 and abs(p[1] - zy[t][1]) < .8:
                bad.append(f'{k} runs through 조운 at {t / 10:.1f}s')
                break
    return bad


def main():
    bad = check()
    for b in bad:
        print('CHECK', b)
    if bad:
        raise SystemExit(1)
    path = ROOT / 'assets/scenes/ch26.json'
    doc = json.loads(path.read_text())
    scene = {
        'Map': 'S_changban_road', 'Time': 'storm', 'Weather': 'rain:2', 'Steps': .33, 'Music': 'emerald-peaks',
        'Nodes': [SCENE, LINE],
        'NoSkip': [LINE],
        'Ambient': [{'CamAt': [ZY_U, 14]}],
        'Cast': cast,
        'Beats': {LINE: [enter, [sorted(steps, key=lambda s: s.get('After', 0))]]},
    }
    scenes = doc['Scenes']
    out = {}
    for k, v in scenes.items():
        if k == SCENE:
            continue
        out[k] = v
        if k == 'c26-well':
            out[SCENE] = scene
    write(path, out)
    print('wrote', SCENE, len(steps), 'steps; the last cut at', r2(zy_v(STOP_T)))


if __name__ == '__main__':
    main()
