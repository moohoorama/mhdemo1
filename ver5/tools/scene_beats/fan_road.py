#!/usr/bin/env python3
"""25장 번성 가는 길 (scene c25-hill on S_fan_road): 유비's host, just over the 백하, marches down the road toward the
lower left of the screen — 유비 and 장비 riding, 제갈량, 간옹 and the foot in a column, a rider on each flank. 관우
and 미축, last off the dike, ride up from the ford behind and fall in beside 유비. The folk of 번성, fleeing too
("애구구, 어서 가자!"), come up the road from the lower left and meet the host; an old man hurries out in front and
kneels: "황숙, 저희를 버리지 마십시오!". The folk cry out over each other; 유비 tells them to stay and yield to
조조; the old man answers that 조조 buried 원소's surrendered men alive; the officers weigh it; 유비 takes them along.
제갈량 will go to 강하 for ships, and he and 관우 turn off on the path to the lower right while the host and the
folk go on down the road together.

  python3 tools/scene_beats/fan_road.py     # writes the scene into assets/scenes/ch25.json (checks first)

Whole cells; the title reel's Shot (tools/title_reel/build.py) routes the walks round the trees and the people
standing, and checks reach, overlaps and that the two sides never pass through each other.
"""
import json
import random
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / 'tools/scene_maps'))
sys.path.insert(0, str(ROOT / 'tools/title_reel'))
from scene_format import write  # noqa: E402
import build as R  # noqa: E402

SCENE = 'c25-hill'
MAP = 'S_fan_road'
NODES = ['c25-hill'] + [f'c25-f{i:02d}' for i in range(1, 17)]
MARCH = 24          # cells the host goes down the road before the folk meet it
SHIFT = -2          # the road bends this much across over that stretch
r2 = R.r2
rnd = random.Random(25)

s = R.Shot(SCENE, MAP, (6, 10), radius=.45)
s.cams = []
lines = {n: [] for n in NODES}


def beat(node, i, steps):
    while len(lines[node]) <= i:
        lines[node].append([])
    lines[node][i].append([dict(st) for st in steps])
    s.group(steps)


def cast(key, at, face, sprite='', faction='', **kw):
    return s.actor(key, at, face, sprite, faction, side=kw.pop('side', None), **kw)


# --- the host, in column just over the river, facing down the road (south-west, +v) --------------------------------
leaders = {'유비': ((7, 14), 'liubei_mounted'), '장비': ((9, 13), 'zhangfei_heavy_cavalry'),
           '제갈량': ((5, 13), 'zhugeliang_strategist'), '간옹': ((7, 12), 'repeating_crossbow')}
for k, (at, sprite) in leaders.items():
    cast(k, at, 'SW', sprite)
foot = [cast(f'유비군#{i + 1}', (u, v), 'SW', 'light_infantry', 'shu') for i, (u, v) in
        enumerate((u, v) for v in (10, 8, 6, 4) for u in (5, 7, 9))]
riders = [cast(f'유비군#{len(foot) + i + 1}', at, 'SW', 'light_cavalry', 'shu') for i, at in enumerate([(4, 9), (10, 9)])]
host = list(leaders) + foot + riders
# 관우 and 미축, still behind at the ford
cast('관우', (6, -4), 'SW', 'guanyu_heavy_cavalry', Off=True, Mount='red_hare')
cast('미축', (7, -4), 'SW', 'mystic', Off=True)
# the folk of 번성, down the road out of sight
folk_spots = [(3, 41), (5, 42), (7, 41), (2, 43), (4, 44), (6, 44), (8, 43), (10, 44), (3, 46), (5, 46), (7, 46), (9, 46), (4, 48), (6, 48)]
folk = []
CHILDREN = {3: 'child_boy_noncombat', 6: 'child_girl_noncombat', 11: 'child_boy_noncombat'}  # walking by their elders
for i, at in enumerate(folk_spots):
    start = (5 + (i % 3), 58 + i // 3 * 2)
    folk.append(cast(f'백성#{i + 1}', start, 'NE', CHILDREN.get(i, R.COMMONERS[i % 4]), 'merchant', Off=True))
cast('노인', (6, 56), 'NE', Off=True)  # at the head of them

# --- c25-hill: the march -----------------------------------------------------------------------------------------
g = [dict(Follow='유비')]
for k in sorted(host, key=lambda k: -s.pos[k][1]):  # the head first, so the way ahead is clear
    u, v = s.pos[k]
    end = (u + SHIFT, v + MARCH)
    st = s.move(k, end, end='SW', straight=True, Speed=.8, After=r2((14 - v) * .05 + rnd.uniform(0, .15)), Free=True)  # one even slant down the bend, no turn at the end
    g.append(st)
beat('c25-hill', 0, g)

# --- c25-f04: 관우 and 미축 ride up from the ford and fall in beside 유비 -----------------------------------------------
g = []
for k, dst, after in (('관우', (7, 39), 0.0), ('미축', (9, 36), .5)):
    u0, v0 = s.cast[k]['At']
    g.append(s.move(k, dst, Enter=[u0, v0], Speed=2.4 if k == '관우' else 1.8, After=after, end='유비'))
g.append(dict(Actor='유비', Face='관우', After=2.6))
beat('c25-f04', 0, g)

# --- c25-f06: the folk come up the road, hurrying; the old man runs out in front and kneels -------------------------
g = []
u0, v0 = s.cast['노인']['At']
g.append(s.move('노인', (5, 40), Enter=[u0, v0], Speed=1.05, end='NE'))  # the old man leads them at their pace
for i, (k, at) in enumerate(zip(folk, folk_spots)):
    u0, v0 = s.cast[k]['At']
    g.append(s.move(k, at, Enter=[u0, v0], Speed=r2(rnd.uniform(.95, 1.15)), After=r2(.25 + .2 * i + rnd.uniform(0, .15)), end='NE'))
for k, text, t in ((folk[1], '애구구, 어서 가자!', 1.4), (folk[5], '얘야, 빨리 따라오너라!', 2.4), (folk[9], '아이고, 다리야……', 3.4)):
    g.append(dict(Actor=k, Say=text, After=t))
g.append(dict(Follow='-'))
g.append(dict(CamAt=[5, 41], After=.8))
g.append(dict(Actor='유비', Emote='?', After=2.6))
g.append(dict(Actor='장비', Look='SW', After=2.9))
beat('c25-f06', 0, g)
beat('c25-f06', 0, [dict(Actor='노인', Pose='exhausted'), dict(Actor=folk[0], Emote='!', After=.4), dict(Actor=folk[2], Emote='!', After=.6)])
# the folk cry out over each other
g = []
for k, text, t in ((folk[8], '서주에서는 조조가 고을마다 사람을 죽여서 사수가 시체로 막혀 흐르지 않았답니다!', 0.2),
                   (folk[7], '여기 남으면 우리도 그 꼴 나요!', 1.7), (folk[10], '번성에 남은 사람들도 다 짐을 싸고 있어요!', 3.0),
                   (folk[4], '황숙, 제발요!', 4.2)):
    g.append(dict(Actor=k, Say=text, After=t))
beat('c25-f06', 1, g)

# --- the talk --------------------------------------------------------------------------------------------------------
beat('c25-f07', 0, [dict(Actor='유비', Face='노인')])
beat('c25-f08', 1, [dict(Actor=folk[6], Emote='…'), dict(Actor=folk[11], Emote='…', After=.3)])
beat('c25-f09', 0, [dict(Actor='장비', Look='노인')] +
     [dict(Actor=k, Chatter='…|!!!||???|…', Lag=r2(.3 + .5 * n)) for n, k in enumerate(folk[2:12:3])])
beat('c25-f13', 0, [dict(Actor=k, Chatter='-') for k in folk[2:12:3]] + [dict(Actor='유비', Emote='…', After=.2)])
g = [dict(Actor='노인', Pose='idle', After=.2)]
for n, k in enumerate(rnd.sample(folk, 6)):
    g.append(dict(Actor=k, Emote='!', After=r2(.1 + .15 * n)))
for k in rnd.sample(folk, 3):
    g.append(dict(Actor=k, Hop=2, After=r2(rnd.uniform(.3, .8))))
beat('c25-f14', 1, g)
beat('c25-f15', 0, [dict(Actor='제갈량', Face='유비')])

# --- 관우 and 제갈량 turn off toward 강하; the host and the folk go on down the road together -----------------------------
g = []
for k, after in (('제갈량', .2), ('관우', 0.0)):
    u, v = s.pos[k]
    st = s.move(k, (21, 40), Speed=1.6, After=after, Free=True)
    st['Exit'] = True
    g.append(st)
g.append(dict(Actor='유비', Look='SE', After=.4))
on = 16
for k in sorted(host + folk + ['노인', '미축'], key=lambda k: -s.pos[k][1]):
    if k in ('관우', '제갈량'):
        continue
    u, v = s.pos[k]
    g.append(s.move(k, (u, v + on), end='SW', straight=True, Speed=.8, After=r2(1.6 + rnd.uniform(0, .6)), Free=True))
g.append(dict(Wait=3.2))
beat('c25-f16', 1, g)


def tidy(x):
    if isinstance(x, dict):
        return {k: tidy(v) for k, v in x.items() if not k.startswith('_') and v not in ('', None, [], {})}
    if isinstance(x, list):
        return [tidy(v) for v in x]
    if isinstance(x, float):
        return round(x, 2)
    return x


def main():
    bad = [b for b in s.check() if 'inside the circle' not in b and 'map edge' not in b]
    for b in bad:
        print('CHECK', b)
    if bad and '--force' not in sys.argv:
        raise SystemExit(1)
    path = ROOT / 'assets/scenes/ch25.json'
    doc = json.loads(path.read_text())
    old = doc['Scenes'].get(SCENE, {})
    scene = {'Map': MAP, 'Time': old.get('Time', 'dawn')}
    if old.get('Music'):
        scene['Music'] = old['Music']
    scene.update({'Nodes': NODES, 'Ambient': [{'CamAt': [7, 13]}], 'Cast': tidy(s.cast),
                  'Beats': {n: [tidy(g) for g in groups] for n, groups in lines.items() if groups}})
    doc['Scenes'][SCENE] = scene
    write(path, doc['Scenes'])
    print('wrote', SCENE, len(s.cast), 'cast')


if __name__ == '__main__':
    main()
