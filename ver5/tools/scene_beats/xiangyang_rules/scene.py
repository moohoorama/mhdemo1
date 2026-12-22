#!/usr/bin/env python3
"""26장 양양 성문 앞 (scene c26-start on S_xiangyang_wall) from the rule-based rehearsal.

sim.cpp decides what happens (who goes where, who strikes whom, who falls); walk.cpp turns every track into
strides over whole cells; this script writes both as scene steps and lays the lines and the camera of cuts.py over
them.

The battle runs on one clock from 유비's order on; the dialogue nodes before it take the volley and 장비's step.

  python3 scene.py --cut tidy --out scene.json     # a scene file for _uidemo-vm -ui scenefile / scenenode
  python3 scene.py --cut tidy --apply              # into assets/scenes/ch26.json
"""
import argparse
import hashlib
import json
import math
import random
import subprocess
import sys
import tempfile
from collections import defaultdict
from pathlib import Path

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[2]
sys.path.insert(0, str(ROOT / "tools/scene_maps"))
from scene_format import write  # noqa: E402

SCENARIO, SEED = HERE / "scenario-game.txt", 11
SCENE, MAP = "c26-start", "S_xiangyang_wall"
NODES = [SCENE] + [f"c26-a{i:02d}" for i in range(1, 7)]
TICK = .07              # game seconds of the walk's clock: a quarter of a stride at walking speed 1
STEP = .28              # seconds a cell at walking speed 1 (internal/gui/player.go stepTime)
TEMPO = 1.6             # a blow's motions play this much faster: 0.56 s
IMPACT, SWING = .29, .62  # seconds from a swing's start to its blow, and till he can move again
DIRS = [(1, 0), (1, 1), (0, 1), (-1, 1), (-1, 0), (-1, -1), (0, -1), (1, -1)]   # as walk.cpp numbers them
NAMES = ["SE", "S", "SW", "W", "NW", "N", "NE", "E"]
COMMONERS = ["commoner_man", "commoner_woman", "commoner_elder", "commoner_oldwoman"]
CHILDREN = ["child_girl_noncombat", "child_boy_noncombat"]     # never struck: their sheets only stand and walk
CHILD_SPOTS = (2, 4, 10, 12, 20, 22, 26, 30, 34, 38, 42)      # refugees by count, each beside a woman (n % 4 == 1 or 3)
# 채모's and 조조's men in black iron (helmets, armour, shields), so 유비's stand out in silver.
BLACK_IRON = {"흑철": {"iron": ["#6b6f80", "#454857", "#262833"], "themeA": ["#4a4c5a", "#343643", "#1f202a"],
                      "themeB": ["#5a5c6a", "#3f414e", "#282a34"]}}
SEATED = {"commoner_man", "commoner_elder"}     # the sheets with someone sitting on the ground
GATE = (7, 8)           # the bridge's cells; whoever comes out is first seen behind the battlements
HIDDEN = -4
NORTH = -46             # the last row of open ground a bolting horse makes for
ARCHERS = [(u, 1) for u in (-1, 0, 1, 2, 3, 12, 13, 14, 15, 16)]
WALL = {"채모": (11, 2), "채중": (4, 2), "괴월": (13, 3), "형주병#1": (15, 3)}
BANDS = {"유비": "liubei_mounted_sword", "장비": "zhangfei_heavy_cavalry", "조운": "zhaoyun"}
JIANYONG = 43           # 간옹 is the crossbowman of 유비's band who lives through it
RANGE = 15              # cells an archer on the wall shoots


def field(x, y):
    """A place of the rehearsal in game cells: four of its cells to one, the gate at u 7.5, the bank at v -7."""
    return 7.5 + (x - 65) / 4, -6.5 + (y - 109) / 4


def cheb(a, b):
    return max(abs(a[0] - b[0]), abs(a[1] - b[1]))


class Clock:
    """The scene's clock: stretches of the rehearsal played one after another, each at its own rates, given as
    [(second, rate from there on), ...]."""

    def __init__(self, stretches):
        self.parts, self.marks, at = [], [], 0      # marks: (tick, second, rate), one for every change of rate
        for node, line, a, b, rates in stretches:
            start = at
            for (s, rate), e in zip(rates, [s for s, _ in rates[1:]] + [b]):
                self.marks.append((at, s, rate))
                at += (e - s) / rate / TICK
            at = math.ceil(at)
            self.parts.append(dict(node=node, line=line, a=a, b=b, start=start, end=at))
        self.ticks = at

    def sim(self, tick):
        """The rehearsal's second at a tick."""
        t, s, rate = next(m for m in reversed(self.marks) if m[0] <= max(tick, 0))
        part = next(p for p in self.parts if tick <= p["end"] or p is self.parts[-1])
        return min(part["b"], s + (tick - t) * TICK * rate) if t >= part["start"] else part["a"]

    def tick(self, s):
        """The tick (not whole) of a second of the rehearsal; the nearest edge when it is not played."""
        part = next((p for p in self.parts if s <= p["b"]), None)
        if not part:
            return self.ticks
        s = max(s, part["a"])
        t, a, rate = next(m for m in reversed(self.marks) if m[1] <= s and m[0] >= part["start"])
        return t + (s - a) / rate / TICK

    def rate(self, s):
        return next((m[2] for m in reversed(self.marks) if m[1] <= s), self.marks[0][2])


class Battle:
    def __init__(self, clock, work):
        self.clock = clock
        trace = work / "trace.json"
        subprocess.run([build("sim", work), SCENARIO, trace, str(SEED)], check=True, stdout=subprocess.DEVNULL)
        self.trace = json.loads(trace.read_text())
        self.units, self.frames = self.trace["units"], self.trace["frames"]
        self.when = {**self.trace["events"], "retreat": self.trace["retreat"], "gate": self.trace["gate"],
                     "cavalry": self.trace["cao"], "east": self.trace["eastOrder"]}
        self.n = len(self.units)
        self.team = [u["team"] for u in self.units]
        self.ride = {}      # rider -> the second the rehearsal has him start
        self.name_people()
        self.read_blows()
        self.plan_walks(work)
        self.dress_folk()

    def name_people(self):
        base = {"shu": "유비군", "folk": "백성", "cai": "형주병", "cao": "조조기병"}
        count = defaultdict(int, 형주병=1)     # 형주병#1 stands on the wall
        self.key = []
        for i, u in enumerate(self.units):
            if u["name"] or i == JIANYONG:
                self.key.append(u["name"] or "간옹")
                continue
            count[base[u["team"]]] += 1
            self.key.append(f"{base[u['team']]}#{count[base[u['team']]]}")
        self.who = {k: i for i, k in enumerate(self.key)}
        self.hero = {i for i, u in enumerate(self.units) if u["name"]}

    def dress_folk(self):
        """Who each refugee is: grown men and women in turn, children where nobody comes to harm."""
        struck = {h["to"] for h in self.blows} | set(self.fall)
        folk = [i for i in range(self.n) if self.team[i] == "folk"]
        self.child = {i for n, i in enumerate(folk) if n in CHILD_SPOTS and i not in struck}
        self.sprite = {i: CHILDREN[n // 2 % 2] if i in self.child else COMMONERS[n % 4] for n, i in enumerate(folk)}

    def track(self, i, s):
        """Where unit i is at a second of the rehearsal, in game cells, a little smoothed."""
        if i in self.ride and s < self.ride[i]:
            u, v = self.track(i, self.ride[i])
            return u - (self.ride[i] - s) * 2.3, v
        x = y = w = 0
        for k in range(-3, 4):
            q = min(max(s * 10 + k, 0), len(self.frames) - 1)
            a, f = int(q), q - int(q)
            p, r = self.frames[a][i], self.frames[min(a + 1, len(self.frames) - 1)][i]
            g = math.exp(-k * k / 6)
            x, y, w = x + g * (p[0] + f * (r[0] - p[0])), y + g * (p[1] + f * (r[1] - p[1])), w + g
        return field(x / w, y / w)

    def speed(self, i, s):
        """Unit i's speed about a second of the rehearsal, in game cells per second of the game."""
        a, b = self.track(i, s - .4), self.track(i, s + .4)
        return math.dist(a, b) / .8 * self.clock.rate(s)

    def look(self, i, s):
        """The way unit i faces at a second of the rehearsal, as one of the eight directions."""
        a = self.frames[min(round(s * 10), len(self.frames) - 1)][i][2]
        return round(a / (math.pi / 4)) % 8

    def read_blows(self):
        """The blows people have time to swing: the next one waits for the last to be through, a killing one first."""
        clock, frames = self.clock, self.frames
        self.fall = {}
        for t, a, b, _ in self.trace["hits"]:
            if frames[min(t, len(frames) - 1)][b][4] == 1 and b not in self.fall:
                self.fall[b] = (t, a)
        first, last = clock.parts[-1]["start"], clock.ticks
        by = defaultdict(list)
        for t, a, b, damage in self.trace["hits"]:
            at, kill = clock.tick(t / 10), self.fall.get(b) == (t, a)
            if not first + IMPACT / TICK + 1 < at < last - .4 / TICK or t > self.fall.get(b, (1e9, 0))[0]:
                continue
            if a in self.fall and at + (SWING - IMPACT) / TICK > clock.tick(self.fall[a][0] / 10):
                if not kill:
                    continue
            # Everyone stops for a blow, riders too, so on the move he strikes less.
            moving = self.speed(a, t / 10) > 1.2
            mine = by[a]
            if mine and at - mine[-1]["at"] < (1.5 if moving else SWING) / TICK:
                if not kill or mine[-1]["kill"]:
                    continue
                mine.pop()
            mine.append(dict(at=at, by=a, to=b, damage=damage, kill=kill))
        self.blows = []
        for h in sorted((h for hits in by.values() for h in hits), key=lambda h: h["at"]):
            # A blow landing on a man in the middle of his own would cut his short: the two clash when they
            # strike each other, and one from the side is not struck.
            busy = [g for g in by[h["to"]] if -IMPACT / TICK - 1 < h["at"] - g["at"] < (SWING - IMPACT) / TICK]
            h["clash"] = bool(busy) and not h["kill"]
            if h["clash"] and any(g["to"] != h["by"] for g in busy):
                continue
            self.blows.append(h)

    def plan_walks(self, work):
        clock, frames = self.clock, self.frames
        self.on, self.off, starts, faces = [], [], [], []
        for i in range(self.n):
            on, off = 0, clock.ticks
            if self.team[i] == "cao":       # riding in from further west, out of sight, than the rehearsal has them
                self.ride[i] = next(t for t, f in enumerate(frames) if f[i][4] == 0) / 10
                on = math.ceil(clock.tick(self.ride[i] - 6))
            elif self.team[i] == "cai":
                on = math.ceil(clock.tick(next((t for t, f in enumerate(frames) if f[i][1] <= 119), 9999) / 10))
            if i in self.fall:
                off = round(clock.tick(self.fall[i][0] / 10))
            gone = next((t for t, f in enumerate(frames) if f[i][4] == 2), None)
            if gone:
                off = min(off, round(clock.tick(gone / 10)))
            on, off = min(on, clock.ticks), min(off, clock.ticks)
            self.on.append(on)
            self.off.append(max(on, off))
            at = self.track(i, clock.sim(on))
            starts.append([(u, HIDDEN) for u in GATE] if self.team[i] == "cai" else [(round(at[0]), round(at[1]))])
            faces.append(self.look(i, clock.sim(on)))
        # Nobody starts on another's cell.
        taken = {}
        for i in range(self.n):
            if self.team[i] == "cai":
                continue
            u, v = starts[i][0]
            while (self.on[i], u, v) in taken:
                u += 1
            taken[self.on[i], u, v] = i
            starts[i] = [(u, v)]
        self.starts = starts
        rank = {"shu": 2, "cai": 0, "cao": 1, "folk": 3}
        order = sorted(range(self.n), key=lambda i: (i not in self.hero, rank[self.team[i]], i))
        index = {i: k for k, i in enumerate(order)}
        rows = [f"{clock.ticks} 2"]
        wall = [(u, v) for u in range(-64, 111) for v in range(-6, 15) if not (u in GATE and v <= HIDDEN)]
        rows.append(f"walls {len(wall)} " + " ".join(f"{u} {v}" for u, v in wall))
        cuts = [p["end"] for p in clock.parts[:-1]]
        rows.append(f"cuts {len(cuts)} " + " ".join(map(str, cuts)))
        rows.append(f"units {self.n}")
        stands, hits = defaultdict(list), defaultdict(list)
        for h in self.blows:
            k, a, b = round(h["at"]), h["by"], h["to"]
            begin, end = self.swing(h)
            stands[a].append((math.floor(begin), math.ceil(end), 60))
            hits[a].append((k, index[b], 6 if h["kill"] else 3))
            hits[b].append((k, index[a], 3 if h["kill"] else 1.2))
        for i in order:
            on, off = self.on[i], self.off[i]
            rows.append(f"{on} {off} {int(i in self.fall)} {faces[i]}")
            rows.append(f"starts {len(starts[i])} " + " ".join(f"{u} {v}" for u, v in starts[i]))
            rows.append(f"stands {len(stands[i])} " + " ".join(f"{a} {b} {w}" for a, b, w in stands[i]))
            rows.append(f"hits {len(hits[i])} " + " ".join(f"{t} {o} {w}" for t, o, w in hits[i]))
            for t in range(on, off + 1):
                s = clock.sim(t)
                u, v = self.track(i, s)
                speed = self.speed(i, s)
                pace = 0 if speed < .4 else min(12, max(1, round(1 / (speed * TICK))))
                rows.append(f"{u:.3f} {v:.3f} {pace}")
        rows = "\n".join(rows)
        # The same battle at the same rate walks the same way: kept between the cuts.
        kept = work / f"walk-{hashlib.sha256((rows + (HERE / 'walk.cpp').read_text()).encode()).hexdigest()[:16]}.txt"
        if not kept.exists():
            done = subprocess.run([build("walk", work)], input=rows, text=True, capture_output=True)
            if done.returncode:
                sys.exit(done.stderr)
            kept.write_text(done.stdout)
        self.strides, self.begin, self.misses, self.missed = {}, {}, 0, 0
        lines = iter(kept.read_text().splitlines())
        for line in lines:
            _, k, on, u, v, count, misses = line.split()
            i = order[int(k)]
            self.begin[i] = (int(on), (int(u), int(v)))
            self.misses += int(misses)
            self.strides[i] = [tuple(map(int, next(lines).split())) for _ in range(int(count))]
        # A blow he could not stop for is not struck.
        kept = [h for h in self.blows if not self.walks_in(h["by"], *self.swing(h))]
        for h in [h for h in self.blows if h["kill"] and h not in kept]:
            kept = self.halt_to_kill(h, kept) or self.hand_over(h, kept) or kept
        kept.sort(key=lambda h: h["at"])
        self.missed, self.blows = len(self.blows) - len(kept), kept
        self.cut = next(h for h in kept if self.team[h["to"]] == "folk")    # the first at a refugee

    def swing(self, h):
        """The ticks a blow's motion takes: a bowman's ends as his arrow lands."""
        if self.units[h["by"]]["group"] == "bows":
            return h["at"] - .7 / TICK, h["at"]
        return h["at"] - IMPACT / TICK, h["at"] + (SWING - IMPACT) / TICK

    def walks_in(self, i, begin, end):
        """Whether unit i takes a stride within the ticks."""
        return any(a < end and e > begin for a, e, *_ in self.strides[i])

    def halt_to_kill(self, h, kept):
        """He takes the slow strides about the blow at a walking pace, so as to stand still for it between them."""
        walk = self.strides[h["by"]]
        for k, ((a, e, u0, v0, u, v), (a2, e2, *_, u2, v2)) in enumerate(zip(walk, walk[1:])):
            done = min(e, a + round(4 * math.dist((u0, v0), (u, v))))
            leave = max(a2, e2 - round(4 * math.dist((u, v), (u2, v2))))
            at = max(h["at"], done + IMPACT / TICK)
            if cheb((u, v), self.cell(h["to"], h["at"] - 1)) > 1 or at - h["at"] >= 9 or done > h["at"] + 5:
                continue
            free = math.ceil(at + (SWING - IMPACT) / TICK)
            if free > leave and k + 2 < len(walk):      # the stride after next waits for this one, too
                a3, e3, u3, v3, u4, v4 = walk[k + 2]
                there = free + e2 - leave
                if there + round(4 * math.dist((u3, v3), (u4, v4))) <= e3:
                    walk[k + 2] = (max(a3, there), e3, u3, v3, u4, v4)
                    leave, e2 = free, there
            if free <= leave:
                walk[k], walk[k + 1] = (a, done, u0, v0, u, v), (leave, e2, u, v, u2, v2)
                return kept + [{**h, "at": at}]
        return None

    def hand_over(self, h, kept):
        """One of his own, standing within a spear's length, fells the man instead."""
        t, him = h["at"], self.cell(h["to"], h["at"] - 1)
        free = [(math.dist(self.cell(i, t), him), i) for i in range(self.n)
                if self.team[i] == self.team[h["by"]] and i not in self.hero and self.units[i]["group"] != "bows"
                and self.begin[i][0] <= t - 5 and t + 5 < self.off[i] and cheb(self.cell(i, t), him) <= 2
                and not any(a < t + 5 and e > t - 5 for a, e, *_ in self.strides[i])
                and not any(g["kill"] and g["by"] == i and abs(g["at"] - t) < SWING / TICK for g in kept)]
        if not free:
            return None
        i = min(free)[1]
        return [g for g in kept if g["kill"] or not (g["by"] == i and abs(g["at"] - t) < SWING / TICK
                                                     or g["to"] == i and -5 < g["at"] - t < 5)] + [{**h, "by": i}]

    def cell(self, i, tick):
        """The cell unit i stands on, or is stepping onto, at a tick."""
        at = self.begin[i][1]
        for a, _, _, _, u, v in self.strides[i]:
            if a > tick:
                break
            at = (u, v)
        return at

    def alive(self, i, tick):
        return self.begin[i][0] <= tick < self.off[i]

    def middle(self, people, tick):
        """The middle of those of the people on the field at a tick."""
        at = [self.cell(i, tick) for i in people if self.alive(i, tick)]
        return sum(c[0] for c in at) / len(at), sum(c[1] for c in at) / len(at)


def build(name, work):
    out, source = work / name, HERE / f"{name}.cpp"
    if not out.exists() or out.stat().st_mtime < source.stat().st_mtime:
        subprocess.run(["c++", "-std=c++17", "-O3", "-march=native", source, "-o", out], check=True)
    return out


class Script:
    """The steps of the scene: each with the clock's tick, sorted into the dialogue nodes at the end."""

    def __init__(self, battle, rng):
        self.b, self.rng = battle, rng
        self.steps, self.landed, self.count = [], [], 0
        self.stats = defaultdict(int)
        self.calm = []          # ticks the zoom starts to change
        self.retreat = math.inf  # tick the army turns to go

    def add(self, tick, **step):
        self.count += 1
        self.steps.append((tick, self.count, step))
        return step

    def at(self, second, **step):
        """A step at a second of the rehearsal."""
        self.add(self.b.clock.tick(second), **step)

    def scatter(self, at, spread=.3):
        """A spot for an arrow near `at`, clear of those already in the ground."""
        c = at
        for _ in range(40):
            c = [round(x + self.rng.uniform(-spread, spread), 2) for x in at[:2]]
            if all(math.hypot(c[0] - x, c[1] - y) > .22 for x, y in self.landed):
                break
        self.landed.append(c)
        return c

    def walks(self):
        b, clock = self.b, self.b.clock
        cuts = {p["start"] for p in clock.parts}
        for i in range(b.n):
            key, foes = b.key[i], [j for j in range(b.n) if hostile(b.team[i], b.team[j])]
            on, cell = b.begin[i]
            if b.team[i] in ("cao", "cai") and on < clock.ticks and on < b.off[i]:
                self.add(on, Actor=key, Enter=list(cell))
            run = None
            for a, e, u0, v0, u, v in b.strides[i]:
                d = DIRS.index((u - u0, v - v0))
                s = clock.sim((a + e) / 2)
                turn = abs((b.look(i, s) - d + 4) % 8 - 4)
                # Everyone turns and goes the way he looks. Only a man on foot with a foe on him gives a single
                # cell facing him.
                back = (b.team[i] == "shu" and i not in b.hero and turn >= 3
                        and b.when["sortie_liubei"] < s < b.when["retreat"]
                        and not (run and run["back"] and a - run["end"] < 1 / TICK)
                        and any(b.alive(j, a) and cheb(b.cell(j, a), (u0, v0)) <= 1 for j in foes))
                speed = round(math.hypot(u - u0, v - v0) * STEP / ((e - a) * TICK), 2)
                same = run and a not in cuts and (run["end"], run["d"], run["back"]) == (a, d, back)
                if same and abs(run["speed"] - speed) < .02:
                    run["step"]["Move"], run["end"] = [u, v], e
                    continue
                # A frame early on the heels of the last stride, so that he never stands a frame between two.
                step = self.add(a - (.017 / TICK if run and run["end"] == a else 0),
                                Actor=key, Move=[u, v], Ease="line", Free=True, Speed=speed)
                if back:
                    step["Back"] = True
                run = dict(end=e, d=d, back=back, speed=speed, step=step)
                self.stats["walks"] += 1

    def rests(self):
        """Whoever stands a while turns to the foe before him, refugees to the fight."""
        b, clock = self.b, self.b.clock
        first = clock.parts[-1]["start"]
        busy = defaultdict(list)
        for h in b.blows:
            busy[h["by"]].append(h["at"])
        for i in range(b.n):
            halts, last = [], max(first, b.begin[i][0])
            for a, e, *_ in b.strides[i]:
                if a - last >= 6:
                    halts.append((last, a))
                last = max(last, e)
            if b.off[i] - last >= 6:
                halts.append((last, b.off[i]))
            for a, e in halts:
                if clock.sim(a) < b.when["cavalry"] and b.team[i] == "shu":
                    # The host has walked off with its back to the wall: it turns to the riders as they are seen.
                    seen = clock.tick(b.when["cavalry"]) + 4 + i % 7
                    if a <= seen < e - 3:
                        self.add(seen, Actor=b.key[i], Face="NW")
                    continue
                facing = None
                for t in range(a + 1, e - 3, 9):
                    if any(-5 < t - h < 6 for h in busy[i]):
                        facing = None
                        continue
                    here = b.cell(i, t)
                    near = [(math.dist(here, b.cell(j, t)), j) for j in range(b.n)
                            if hostile(b.team[i], b.team[j]) and b.alive(j, t)]
                    d, foe = min(near, default=(99, None))
                    if foe is None or d > (9 if b.team[i] != "folk" else 14):
                        continue
                    o = b.cell(foe, t)
                    way = compass(o[0] - here[0], o[1] - here[1])
                    if way != facing:
                        self.add(t, Actor=b.key[i], Face=b.key[foe])
                        facing = way
                        self.stats["turns"] += 1

    def fights(self):
        b, clock = self.b, self.b.clock
        thrown = 0
        for h in b.blows:
            i, o, t = h["by"], h["to"], h["at"]
            begin, reach = t - IMPACT / TICK, cheb(b.cell(i, t - 1), b.cell(o, t - 1))
            kill, rider = h["kill"], b.team[o] == "cao"
            if reach > 1:
                self.stats["blows out of reach"] += 1
                if not kill and h is not b.cut:
                    continue
                self.stats["kills out of reach"] += 1
            # Walking is walking: a man struck on his way neither parries nor reels, the blow only sparks on him.
            afoot = b.walks_in(o, t, t + .4 / TICK)
            self.stats["blows"] += 1
            me, him = b.key[i], b.key[o]
            answer = "none" if h["clash"] or afoot else "hit" if h["damage"] else "block"
            if b.units[i]["group"] == "bows":       # shoots him
                self.add(t - .75 / TICK, Actor=me, Face=him)
                self.add(t - .7 / TICK, Actor=me, Play="attack", Tempo=TEMPO, Arrow=self.scatter(b.cell(o, t), .15),
                         ArrowAt=him, React=answer)
                if kill and not rider:
                    self.add(t, Actor=him, Fall=True)
            elif i in b.hero and (not kill or t > self.retreat
                                  or rider and any(s < t < s + 2.5 / TICK for s in self.calm)):
                # A named man's Strike flashes and shakes the screen: kept for kills, clear of the zoom's glides
                # and of the retreat, where the white screen reads as a skipped frame.
                self.add(begin, Actor=me, Face=him)
                self.add(begin, Actor=me, Play="attack", Tempo=TEMPO)
                if kill and not rider:
                    self.add(t, Actor=him, Fall=True)
                elif answer != "none":
                    self.add(t, Actor=him, Play=answer, Tempo=TEMPO)
            else:
                step = dict(Actor=me, Strike=him, Tempo=TEMPO, FaceTarget=True)
                if kill and not rider:
                    step["Kill"] = True
                elif answer != "block":
                    step["React"] = answer
                self.add(begin, **step)
        for o, (t, _) in sorted(b.fall.items()):
            t = clock.tick(t / 10)
            if not clock.parts[-1]["start"] < t < clock.ticks:
                continue
            if b.team[o] != "cao":
                if not any(h["kill"] and h["to"] == o for h in b.blows):
                    self.add(t, Actor=b.key[o], Fall=True)
                self.stats["fallen"] += 1
                continue
            # Thrown: the man falls where he rode, and the horse bolts out of sight.
            thrown += 1
            u, v = b.cell(o, t)
            self.add(t, Actor=b.key[o], Drop=f"낙마#{thrown}", Sprite="royal_guard_horse")
            far = (u - self.rng.randint(22, 28), max(NORTH, v - self.rng.randint(8, 16)))
            self.add(t + .7, Actor=b.key[o], Move=list(far), Ease="in", Free=True, Speed=2)
            self.add(t + .7 + math.dist(far, (u, v)) * STEP / 2 / TICK, Actor=b.key[o], Hide=True)
            self.stats["thrown"] += 1
        self.thrown = thrown

    def volley(self, second):
        """채모's archers shoot at the front rank: it takes the arrows on its shields."""
        b, clock = self.b, self.b.clock
        t0 = clock.tick(second)
        self.add(t0, Actor="채모", Play="action")
        front = sorted((i for i in range(b.n) if b.units[i]["group"] == "front"), key=lambda i: b.cell(i, t0)[0])
        west = [(0, 1, 2, 3, 4), (1, 2, 3, 4, 5), (0, 2, 4, 5, 6)]
        east = [(9, 10, 11, 12, 13), (8, 9, 10, 11, 12), (7, 8, 9, 11, 13)]
        for n in range(len(ARCHERS)):
            for k in range(3):
                if k == 2 and n % 3:
                    continue
                man = front[west[k][n] if n < 5 else east[k][n - 5]]
                u, v = b.cell(man, t0)
                t = t0 + (.3 + k * .95 + self.rng.uniform(0, .14)) / TICK
                short = self.rng.random() < .18
                step = dict(Actor=f"형주궁병#{n + 1}", Play="attack",
                            Arrow=self.scatter((u, min(-6.8, v + self.rng.uniform(1.1, 1.7)) if short else v + .1),
                                               .28 if short else .18))
                if not short:
                    step["ArrowAt"] = b.key[man]
                self.add(t, **step)

    def harass(self, start, end):
        """Once the gate is open the wall shoots at whoever of 유비's comes in range."""
        b, clock = self.b, self.b.clock
        swings = defaultdict(list)
        for h in b.blows:
            swings[h["by"]].append(h["at"]), swings[h["to"]].append(h["at"])
        for n, (u, v) in enumerate(ARCHERS):
            t = clock.tick(start) + self.rng.uniform(0, 18)
            while t < clock.tick(end):
                near = [j for j in range(b.n) if b.team[j] == "shu" and j not in b.hero and b.alive(j, t + 14)
                        and math.dist(b.cell(j, t + 10), (u, v)) < RANGE
                        and all(abs(t + 10 - h) > 6 for h in swings[j])]
                if near:
                    j = self.rng.choice(near)
                    self.add(t, Actor=f"형주궁병#{n + 1}", Play="attack", Arrow=self.scatter(b.cell(j, t + 10), .15),
                             ArrowAt=b.key[j])
                    self.stats["arrows from the wall"] += 1
                t += self.rng.uniform(24, 36)

    def cower(self):
        """Some of the refugees sink to the ground in their place on the bank until they have to run."""
        b, clock = self.b, self.b.clock
        for n, i in enumerate(i for i in range(b.n) if b.team[i] == "folk"):
            if b.sprite[i] not in SEATED or n % 3 == 0:
                continue
            last = clock.tick(b.when["order"]) + 20
            for a, e, *_ in b.strides[i] + [(b.off[i], b.off[i])]:
                if a - last > 50:
                    self.add(last + 8, Actor=b.key[i], Pose="sitground")
                    self.add(a - 4, Actor=b.key[i], Pose="idle")
                last = max(last, e)

    def lines(self):
        """The steps by node and line, each a group on its stretch's clock."""
        out = {n: [] for n in NODES}
        for p in self.b.clock.parts:
            group = []
            for t, _, step in sorted(self.steps, key=lambda s: s[:2]):
                inside = p["start"] <= t < p["end"] if p is not self.b.clock.parts[-1] else t >= p["start"] - 1
                if not inside:
                    continue
                after = round(max(0, t - p["start"]) * TICK, 2)
                group.append({**step, "After": after} if after else step)
            group.append(dict(Wait=round((p["end"] - p["start"]) * TICK, 2)))
            while len(out[p["node"]]) <= p["line"]:
                out[p["node"]].append([])
            out[p["node"]][p["line"]].append(group)
        return out


def hostile(a, b):
    good = {"shu", "folk"}
    return (a in good) != (b in good) and {a, b} != {"cao", "folk"}


def compass(du, dv):
    """internal/gui/player.go facing: the way of (du, dv) as it looks on screen."""
    a = math.degrees(math.atan2((du + dv) * 8, (du - dv) * 16)) % 360
    return ["E", "SE", "S", "SW", "W", "NW", "N", "NE"][int((a + 22.5) / 45) % 8]


def cast(battle, thrown, rng):
    b, out = battle, {}
    for i, key in enumerate(b.key):
        on, cell = b.begin[i]
        a = dict(At=list(cell))
        team = b.team[i]
        if team == "shu":
            a["Face"], a["Faction"] = "SW", "gongsun" if key == "조운" else "shu"
            a["Sprite"] = BANDS.get(key) or ("repeating_crossbow" if key == "간옹" else
                                             "crossbow" if b.units[i]["group"] == "bows" else "guards")
        elif team == "folk":
            a.update(Face=rng.choice(["SW", "SW", "SE", "NW"]), Sprite=b.sprite[i], Faction="merchant")
        elif team == "cai":
            a.update(Face="NE", Sprite="light_infantry", Faction="jing", Palette="흑철", Off=True)
        else:
            a.update(Face="SE", Sprite="royal_guard", Faction="wei", Palette="흑철", Dust=True, Off=True)
        out[key] = a
    for n, at in enumerate(ARCHERS):
        out[f"형주궁병#{n + 1}"] = dict(At=list(at), Face="NE", Sprite="archer", Faction="jing", Palette="흑철",
                                           Hold=True)
    for key, at in WALL.items():
        out[key] = dict(At=list(at), Face="NE", Hold=True)
        if "#" in key:
            out[key].update(Sprite="guards", Faction="jing", Palette="흑철")
    for n in range(thrown):
        out[f"낙마#{n + 1}"] = dict(At=[-49, -44], Face="SW", Sprite="guards", Faction="wei", Palette="흑철", Off=True)
    return out


def audit(battle, script):
    """What the walk is like: halts too short to rest in, sharp turns, blows dropped."""
    b = battle
    first = b.clock.parts[-1]["start"]
    swings = defaultdict(list)
    for h in b.blows:
        swings[h["by"]].append(h["at"])
    cells = halts = sharp = reversals = 0
    off = []
    for i in range(b.n):
        last = None
        for a, e, u0, v0, u, v in b.strides[i]:
            d = DIRS.index((u - u0, v - v0))
            cells += math.hypot(u - u0, v - v0)
            if last and a >= first:
                gap, turn = a - last[0], abs((d - last[1] + 4) % 8 - 4)
                fought = any(last[0] - 3 <= h <= a + 6 for h in swings[i])
                halts += 0 < gap < 1 / TICK and not fought
                sharp += turn >= 2 and gap < .5 / TICK and not fought
                reversals += turn >= 3 and gap < 1 / TICK and not fought
            last = (e, d)
        for t in range(b.begin[i][0], b.off[i], 7):
            off.append(math.dist(b.cell(i, t), b.track(i, b.clock.sim(t))))
    off.sort()
    print(f"walk: {cells:.0f} cells, {script.stats['walks']} strides run together; halts under a second {halts}"
          f" ({halts / cells * 100:.1f} a hundred cells), turns of 90 degrees or more on the move {sharp},"
          f" about-turns {reversals}; from the rehearsal's track: median {off[len(off) // 2]:.2f}, 95th"
          f" percentile {off[len(off) * 95 // 100]:.2f}, worst {off[-1]:.2f} cells; ticks two shared a cell {b.misses};"
          f" blows not stopped for {b.missed}")
    print("; ".join(f"{k} {v}" for k, v in sorted(script.stats.items())))


def main():
    from cuts import CUTS
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("--cut", choices=sorted(CUTS), required=True)
    parser.add_argument("--out", type=Path)
    parser.add_argument("--apply", action="store_true", help="write the scene into assets/scenes/ch26.json")
    parser.add_argument("--work", type=Path, help="where the compiled tools stay between runs")
    args = parser.parse_args()
    cut = CUTS[args.cut]
    work = args.work or Path(tempfile.mkdtemp())
    work.mkdir(parents=True, exist_ok=True)
    order = 7.05        # 장비 is about to step back as 유비's order is out
    clock = Clock([("c26-a04", 1, 2.5, 5.7, [(2.5, 1)]), ("c26-a05", 0, 5.8, 6.7, [(5.8, 1)]),
                   ("c26-a06", 1, order, cut.end, [(order, cut.rates[0][1])] + cut.rates[1:])])
    battle = Battle(clock, work)
    rng = random.Random(26)
    script = Script(battle, rng)
    script.walks()
    script.rests()
    script.calm = [clock.tick(s) for s in cut.zooms]
    script.retreat = clock.tick(battle.when["retreat"])
    script.fights()
    script.volley(2.5)
    extra = cut.direct(script, battle)
    lines = script.lines()
    lines["c26-a01"] = [[[dict(Actor="유비", Look="채모")]]]
    lines["c26-a05"].append([[dict(Actor="장비", Look="유비")]])
    path = ROOT / "assets/scenes/ch26.json"
    doc = json.loads(path.read_text())
    scene = dict(Map=MAP, Music=cut.music or doc["Scenes"][SCENE]["Music"], Steps=.3, Nodes=NODES,
                 Ambient=extra["ambient"], Palettes=BLACK_IRON, Cast=cast(battle, script.thrown, rng),
                 Beats={n: groups for n, groups in lines.items() if groups})
    for node, at, group in extra.get("before", []):     # a group of its own ahead of a line's others
        beats = scene["Beats"].setdefault(node, [])
        while len(beats) <= at:
            beats.append([])
        beats[at].insert(0, group)
    audit(battle, script)
    print(f"{args.cut}: {len(scene['Cast'])} in the cast, {len(script.steps)} steps,"
          f" the battle takes {(clock.ticks - clock.parts[-1]['start']) * TICK:.1f} s")
    if args.apply:
        doc["Scenes"][SCENE] = scene
        write(path, doc["Scenes"])
    if args.out:
        write(args.out, {SCENE: scene})


if __name__ == "__main__":
    main()
