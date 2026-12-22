"""Replay the Xiangyang simulator trace. Run with uv run --with numpy --with pillow."""

import json
import random
import subprocess
import sys
from math import atan2, cos, degrees, hypot, pi, sin
from pathlib import Path

import numpy as np
from PIL import Image, ImageDraw, ImageFont

FPS = 30
W, H = 1440, 900
INK = "#10191c"
GOLD = "#ffdc79"
COLORS = {"folk": "#f1c18a", "shu": "#77d493", "cao": "#83adff", "cai": "#50d4cb"}
PROJ = np.array([[6, 3], [-6, 3]])
# The sketch's archers on the wall (x 462-750 px), in grid cells.
ARCHERS = [30, 36, 42, 48, 54, 79, 85, 91, 97, 103]


def blend(u):
    return u * u * (3 - 2 * u)


def smooth(data, radius):
    kernel = np.hanning(2 * radius + 1)
    padded = np.pad(data, ((radius, radius), (0, 0)), mode="edge")
    return np.stack([np.convolve(col, kernel / kernel.sum(), "valid") for col in padded.T], axis=1)


def gait(path, angle, horse, index):
    """Plan in world space. Each contact persists from landing through push-off."""
    forward = np.stack([np.cos(angle), np.sin(angle)], axis=1)
    right = np.stack([-forward[:, 1], forward[:, 0]], axis=1)
    stride = 4.7 if horse else 3.0
    # A pivot steps the hooves around the saddle even at zero forward speed.
    travel = np.linalg.norm(np.diff(path, axis=0), axis=1)
    travel += np.abs(np.diff(angle)) * (1.35 if horse else 0.45)
    cycle = np.r_[0, np.cumsum(travel)] / (stride * (0.93 + 0.14 * ((index * 0.618) % 1)))
    speed = np.gradient(cycle) * FPS
    weight = np.minimum(1, smooth(speed[:, None], 4)[:, 0] * 1.4)
    phase = cycle + (index * 0.317) % 1
    bob = weight * (1 - np.cos(phase * 4 * pi)) * (1.4 if horse else 0.95)
    legs = []
    for end in [-1, 1] if horse else [0]:
        for side in [-1, 1]:
            mount = path + forward * (end * 1.22) + right * (side * (0.46 if horse else 0.39))
            # Diagonal pairs trot together, with a short delay at the hind hoof.
            q = phase + (side * (end or 1)) * 0.25 + end * 0.035
            stance = np.floor(q)
            swing = np.clip((q - stance - 0.5) * 2, 0, 1)
            feet = []
            for n in [0, 1]:
                feet.append(np.stack([np.interp(stance + 0.25 + n, q, c) for c in mount.T], axis=1))
            foot = feet[0] + blend(swing[:, None]) * (feet[1] - feet[0])
            lift = np.sin(pi * swing) * weight * (5 if horse else 3.7)
            legs.append(np.c_[mount @ PROJ, foot @ PROJ, lift])
    return bob, np.stack(legs, axis=1)


def moving_path(raw, hits):
    """Distribute one-tick grid pauses across nearby steps, keeping combat exact."""
    path = raw[:, :, :2].copy()
    locked = raw[:, :, 4] != 0
    for tick, attacker, victim, _ in hits:
        locked[max(0, tick - 2) : tick + 4, attacker] = True
        locked[tick, victim] = True
    move = np.any(np.diff(path, axis=0) != 0, axis=2)
    # Average only inside a run of steps. Leave both ends and longer stops intact.
    before = move[:-3] | move[1:-2]
    after = move[2:-1] | move[3:]
    inside = before & after & ~locked[2:-2]
    mean = (path[:-4] + 2 * path[1:-3] + 2 * path[2:-2] + 2 * path[3:-1] + path[4:]) / 8
    path[2:-2][inside] = mean[inside]
    preserve_clearance(path, raw)
    return path


def preserve_clearance(path, raw):
    """Revert only steps whose interpolation would break the planner's four-cell gap."""
    # Each unit moves at most sqrt(2) cells per tick. Short smoothing shifts
    # a point by at most 3*sqrt(2)/4, so all relevant pairs start within 9.
    a, b = np.triu_indices(path.shape[1], 1)
    active = raw[:-1, :, 4] == 0
    mask = active[:, a] & active[:, b]
    for axis in (0, 1):
        mask &= np.abs(raw[:-1, a, axis] - raw[:-1, b, axis]) <= 9
    k, pairs = np.nonzero(mask)
    i, j = a[pairs], b[pairs]
    while True:
        start = path[k, i] - path[k, j]
        delta = path[k + 1, i] - path[k + 1, j] - start
        length2 = np.sum(delta * delta, axis=1)
        s = np.clip(-np.sum(start * delta, axis=1) / np.maximum(length2, 1e-12), 0, 1)
        bad = np.sum((start + s[:, None] * delta) ** 2, axis=1) < 16 - 1e-8
        if not bad.any():
            return
        ticks = np.tile(np.r_[k[bad], k[bad] + 1], 2)
        ids = np.r_[i[bad], i[bad], j[bad], j[bad]]
        original = raw[ticks, ids, :2]
        if np.array_equal(path[ticks, ids], original):
            raise ValueError(f"Overlapping trace at tick {ticks[0]}")
        path[ticks, ids] = original


class Replay:
    def __init__(self, trace):
        self.units = trace["units"]
        self.gate, self.retreat, self.exit = (trace[name] for name in ("gate", "retreat", "exit"))
        dt = trace["dt"]
        raw = np.asarray(trace["frames"])
        self.end = round((len(raw) - 1) * dt * FPS)
        tick = np.arange(self.end + 1) / (FPS * dt)
        left = np.minimum(len(raw) - 2, np.floor(tick).astype(int))
        frac = (tick - left)[:, None, None]
        # Before combat activation the cavalry approaches its reserved start
        # line in formation. The gate garrison is visible behind the closed gate.
        riders = np.array([u["team"] == "cao" for u in self.units])
        arrival = np.arange(len(raw)) * dt
        raw[:, riders, 0] -= np.maximum(0, trace["cao"] - arrival)[:, None] * 10
        path = moving_path(raw, trace["hits"])
        path = path[left] + frac * (path[left + 1] - path[left])
        self.world = path
        self.events = trace.get("events", {})
        self.status = raw[np.floor(tick + 1e-6).astype(int), :, 4].astype(int)
        angles = np.unwrap(raw[:, :, 2], axis=0)
        self.angle = smooth(angles[left] + frac[:, :, 0] * (angles[left + 1] - angles[left]), 4)
        self.hits = [(round(t * dt * FPS), a, b, damage) for t, a, b, damage in trace["hits"]]
        for impact, attacker, _, _ in self.hits:
            self.angle[impact - 6 : impact + 10, attacker] = self.angle[impact, attacker]
        self.dead = np.full(len(self.units), self.end + 1)
        for i in range(len(self.units)):
            ids = np.flatnonzero(self.status[:, i] == 1)
            if len(ids):
                k = self.dead[i] = ids[0]
                path[k:, i] = path[k, i]
                self.angle[k:, i] = self.angle[k, i]
        self.pos = path @ PROJ
        self.folk = np.array([u["team"] == "folk" for u in self.units])
        events = self.events
        layout = trace.get("layout", "return")
        way = {
            "return": "백성이 먼저 북동쪽으로 빠지고",
            "bank": "백성이 먼저 군의 오른편으로 빠지고",
            "flank": "백성이 먼저 군의 오른편으로 비켜서고",
        }[layout]
        huddle = {
            "return": "백성들이 유비군 뒤로 내려와 몸을 웅크린다.",
            "bank": "백성들이 군 오른편을 돌아 내려와 성문 오른쪽 둑에 몸을 웅크린다.",
            "flank": "백성들이 군 오른쪽 옆에 모여 몸을 웅크린다.",
        }[layout]
        caught = {
            "return": "채모군이 유비군에게 달려들고, 그 뒤에 몰린 백성들까지 칼날에 걸린다.",
            "bank": "채모군이 유비군에게 달려들고, 곁의 둑에 몰린 백성들까지 칼날에 걸린다.",
            "flank": "채모군이 유비군에게 달려든다. 백성들은 멀리 오른쪽에 있다.",
        }[layout]
        self.stages = sorted(
            [
                (0, "유비군이 해자 앞에 늘어서고, 백성은 그 뒤에 모여 있다."),
                (events["volley"] - 0.6, "채모: 쏴라! — 성벽에서 앞줄로 화살이 쏟아진다."),
                (events["step"], "장비: 형! 저 문 내가 부수겄슈!"),
                (events["order"], "유비: 형님의 아들이 있는 성을 칠 수는 없네. 모두 물러나라!"),
                (events["withdraw"], way + ", 유비군은 성벽을 본 채 한 열씩 물러난다."),
                (trace["cao"], "조조군이다! 서쪽에서 기병이 다가온다."),
                (trace["advance"], "장비·조운이 저마다 군사를 이끌고 북쪽과 북서쪽으로 뛰쳐나간다."),
                # Once his band is out west, so the order to 장비 and 조운 stays up a while.
                (events["sortie_liubei"] + 1.5, "유비도 남은 군사를 이끌고 서쪽 기병을 막아선다."),
                (events["huddle"], huddle),
                (self.gate, "양양 성문이 열리고 채모군이 다리로 나온다."),
                (events["intercept_liubei"], "유비: 채모군을 막아라! 뒤에 백성들이 있다!"),
                (trace["contact"], caught),
                (trace["eastOrder"], "백성에게 동쪽으로 피하라는 명령이 떨어진다."),
                (self.retreat, "유비: 싸우면서 동쪽으로 물러나라!"),
                (self.retreat + 4, "백성보다 앞서 갈 수 없는 유비군이 백성 걸음에 묶여 쫓기며 쓰러진다."),
                (trace["chase"], "조조 기병이 추격을 멈추고 돌아간다."),
                (self.end / FPS, "양양 성문 앞 교전 종료"),
            ]
        )
        # Captions for the chase use the actual first losses and departures.
        for mask, text in [
            (self.status[:, self.folk] == 1, "행렬에서 처음으로 백성이 쓰러진다."),
            (self.status[:, self.folk] == 2, "선두의 백성들이 동쪽 탈출선을 넘는다."),
        ]:
            ids = np.flatnonzero(mask.any(axis=1))
            # Only where it does not cut short another caption.
            if len(ids) and ids[0] / FPS > self.retreat + 2 and all(
                abs(ids[0] / FPS - at) > 2.5 for at, _ in self.stages
            ):
                self.stages.append((ids[0] / FPS, text))
        if "rear" in events:
            # Shown a moment after the first blow so the pressure has built.
            self.stages.append((max(events["rear"], trace["contact"]) + 2.5,
                                "유비군이 빠진 서쪽에서 기병이 밀려들어"
                                " 장비·조운의 왼편과 유비군의 등을 친다."))
        self.stages = sorted((at, text) for at, text in self.stages if at >= 0)
        self.volley = self.shots(trace)
        self.camera = self.follow()
        self.gaits = [
            gait(path[:, i], self.angle[:, i], unit["horse"], i) for i, unit in enumerate(self.units)
        ]
        for impact, attacker, _, _ in self.hits:
            bob, feet = self.gaits[attacker]
            held = slice(impact - 6, impact + 10)
            bob[held] = 0
            feet[held, :, 4] = 0
        # A stop can interrupt a swing. Use a single anchor throughout each
        # uninterrupted period of ground contact, including the hold edges.
        for _, feet in self.gaits:
            for leg in feet.transpose(1, 0, 2):
                stance = leg[:, 4] < 1e-8
                frames = np.arange(len(leg))
                landing = np.maximum.accumulate(np.where(stance, 0, frames + 1))
                leg[stance, 2:4] = leg[landing[stance], 2:4]
        self.fonts = [
            ImageFont.truetype("/System/Library/Fonts/AppleSDGothicNeo.ttc", size, index=6)
            for size in (17, 20, 26)
        ]
        self.landscape = self.terrain()

    def shots(self, trace):
        """The sketch's volley: each archer shoots the nearest man of the front rank."""
        if "volley" not in self.events:
            return []
        front = [i for i, u in enumerate(self.units) if u["group"] == "front"]
        out = []
        for n, x in enumerate(ARCHERS):
            for k in range(3):
                if k == 2 and n % 3:
                    continue
                t0 = self.events["volley"] + k * 0.95 + 0.14 * ((n * 7 + k * 3) % 5) / 5
                at = self.world[round(t0 * FPS)]
                aim = min(front, key=lambda i: abs(at[i, 0] - x))
                short = (n * 5 + k * 3) % 7 < 2
                tx, ty = at[aim]
                ty += 3.5 + (n + k) % 3 * 0.6 if short else 0.4
                tx += (x - tx) * (0.15 if short else 0) + ((n * 3 + k) % 5 - 2) * 0.3
                out.append((t0, x, tx, ty, short))
        return out

    def follow(self):
        center = [65, 76] @ PROJ
        shu = np.array([u["team"] == "shu" for u in self.units])
        points = []
        for k, positions in enumerate(self.pos):
            visible = self.status[k] == 0
            focus = visible & (self.folk | shu)
            if focus.any():
                # Frame the escort and the column together, ignoring a few strays.
                lo, hi = np.percentile(positions[focus], [8, 92], axis=0)
                center = (lo + hi) / 2
            if visible.any():
                # Leave room above the vanguard for labels and the arrival of cavalry.
                ceiling = positions[visible, 1].min() + 267
                floor = positions[visible, 1].max() - 348
                points.append([center[0], max(floor, min(ceiling, center[1]))])
            else:
                points.append(center.copy())
        pan = smooth(np.array(points), FPS * 3)
        start = blend(np.minimum(1, np.arange(len(pan)) / (5 * FPS)))[:, None]
        return np.rint((1 - start) * ([65, 76] @ PROJ) + start * pan - [720, 460]).astype(int)

    def terrain(self):
        rng = random.Random(26)
        self.origin = self.camera.min(axis=0)
        im = Image.new("RGB", tuple(self.camera.max(axis=0) - self.origin + [W, H]), "#2c3932")
        d = ImageDraw.Draw(im)

        def xy(x, y):
            return (round(6 * (x - y) - self.origin[0]), round(3 * (x + y) - self.origin[1]))

        def band(y, h, c):
            d.polygon([xy(-200, y), xy(500, y), xy(500, h), xy(-200, h)], c)

        for width, color in [(295, "#374033"), (255, "#414435"), (203, "#494939"), (130, "#4d4b3a")]:
            d.line(
                [xy(x, 72 + 7 * sin((x - 15) / 34)) for x in range(-200, 501, 3)],
                color,
                width,
                joint="curve",
            )
        for _ in range(7900):
            x, y = xy(rng.uniform(-160, 390), rng.uniform(-170, 110))
            d.line(
                (x, y, x + rng.randint(1, 9), y + rng.randint(-2, 4)),
                rng.choice(["#505541", "#424b3b", "#555441"]),
            )
        for _ in range(850):
            x, y = xy(rng.uniform(-110, 365), rng.uniform(-150, -14))
            r = rng.randint(7, 20)
            d.ellipse((x - r, y - r, x + r, y + r), "#1e312d", "#162c28")
            d.ellipse((x - r * 0.73, y - r, x + r * 0.73, y + r * 0.44), "#395244")
        band(107, 121, "#172e32")
        band(108, 120, "#285057")
        for _ in range(430):
            x, y = xy(rng.uniform(-110, 370), rng.uniform(108, 120))
            d.line((x, y, x + 9, y + 1), "#366069", 2)
        band(120, 450, "#192425")
        for y in range(107, 123):
            d.polygon(
                [xy(54, y), xy(76, y), xy(76, y + 0.95), xy(54, y + 0.95)],
                rng.choice(["#987854", "#a98358", "#95754d"]),
                "#674d39",
            )
        for x in [54, 76]:
            d.line([xy(x, 107), xy(x, 123)], "#dbb685", 3)
        for a, b in [(-150, 54), (76, 400)]:

            def wall(x, u, y, v, c):
                d.polygon([xy(x, y), xy(u, y), xy(u, v), xy(x, v)], c)

            wall(a, b, 120, 134, "#485654")
            wall(a, b, 120, 122, "#828d82")
            wall(a, b, 132, 134, "#34413f")
            for x in range(a, b, 5):
                wall(x, min(x + 3, b), 119.5, 122, "#a1a996")
                d.line([xy(x, 123), xy(x, 131)], "#404c4a", 1)
        for x in [50, 80]:
            wall(x - 4, x + 4, 119, 133, INK)
            wall(x - 4, x + 4, 118, 130, "#835c46")
            wall(x - 5, x + 5, 117, 127, "#506564")
            d.line([xy(x, 117), xy(x, 127)], "#c4aa77", 3)
        return im

    def frame(self, k):
        t = k / FPS
        ox, oy = self.camera[k]
        im = self.landscape.crop(
            (ox - self.origin[0], oy - self.origin[1], ox - self.origin[0] + W, oy - self.origin[1] + H)
        )
        d = ImageDraw.Draw(im)
        small, medium, large = self.fonts

        def xy(x, y):
            return (6 * (x - y) - ox, 3 * (x + y) - oy)

        def dot(x, y, r, c, edge=None):
            d.ellipse((x - r, y - r, x + r, y + r), c, edge)

        gate = blend(min(1, max(0, (t - self.gate + 0.6) / 1.2)))
        for side in [-1, 1]:
            x = 65 + side * 11
            door = [xy(x, 120), xy(x - side * 11 * cos(gate * pi / 2), 120 + 11 * sin(gate * pi / 2))]
            for width, color in [(16, INK), (12, "#9f4f36"), (3, "#ffcb7e")]:
                d.line(door, color, width)
            for px, py in door:
                dot(px, py, 6, "#dfb569", INK)
        for y in range(-14, 108, 4):
            d.line([xy(self.exit, y), xy(self.exit, y + 2)], "#bfab70", 2)
        tx, ty = xy(self.exit, 27)
        d.rounded_rectangle((tx - 53, ty - 14, tx + 53, ty + 14), 6, INK, "#bfab70")
        d.text((tx, ty), "동쪽 탈출선", font=small, anchor="mm", fill=GOLD)
        for x in ARCHERS:
            a, b = xy(x, 123)
            dot(a, b, 6, COLORS["cai"], INK)
        for t0, x, tx, ty, short in self.volley:
            u = (t - t0) / 0.5
            if 0 < u < 1:
                ax, ay = xy(x + (tx - x) * u, 123 + (ty - 123) * u)
                bx, by = xy(x + (tx - x) * (u - 0.08), 123 + (ty - 123) * (u - 0.08))
                lift = 55 * sin(pi * u)
                tail = 55 * sin(pi * (u - 0.08))
                d.line((bx, by - tail, ax, ay - lift), "#ffdb95", 2)
            elif u >= 1 and short and t < self.events["withdraw"] + 3:
                ax, ay = xy(tx, ty)
                d.line((ax + 5, ay - 9, ax, ay), "#d7c08a", 2)
            elif 1 <= u < 1.32:
                ax, ay = xy(tx, ty)
                ay -= 12
                for m in range(5):
                    l = (u - 1) * 34
                    d.line(
                        (
                            ax + l * cos(m * 1.25),
                            ay + l * sin(m * 1.25),
                            ax + (l + 4) * cos(m * 1.25),
                            ay + (l + 4) * sin(m * 1.25),
                        ),
                        "#ffd270",
                        2,
                    )
        units = self.units
        pos = self.pos[k] - [ox, oy]
        active = [(k - f, i, j, damage) for f, i, j, damage in self.hits if -6 <= k - f <= 11]
        attacks = {i: (j, u) for u, i, j, _ in active if u <= 7}
        reactions = {j: (u, damage) for u, _, j, damage in active if u >= 0}
        labels = []
        for i in np.argsort(pos[:, 1]):
            if self.status[k, i] == 2:
                continue
            x, y = pos[i]
            if x < -45 or x > W + 45 or y < -20 or y > H + 50:
                continue
            unit = units[i]
            name, horse, g = unit["name"], unit["horse"], unit["team"]
            col = GOLD if name else COLORS[g]
            age = k - self.dead[i]
            if age >= 8:
                if age >= FPS * 9:
                    continue
                d.ellipse((x - 12, y - 4, x + 11, y + 3), "#302522")
                d.ellipse((x - 7, y - 3, x + 7, y + 2), "#6e3229")
                if age < FPS * 8:
                    d.line((x - 8, y - 4, x + 6, y + 1), INK, 7)
                    d.line((x - 6, y - 4, x + 4, y), col, 4)
                    dot(x + 7, y, 3, "#ae8763", INK)
                    d.line((x - 2, y + 2, x - 10, y + 6), "#abafa0", 1)
                else:
                    for n in range(FPS * 9 - age):
                        dot(x + (n * 13) % 17 - 8, y + n % 5 - 3, 1, col)
                continue
            a = self.angle[k, i]
            vx, vy = 6 * (cos(a) - sin(a)), 3 * (cos(a) + sin(a))
            length = hypot(vx, vy)
            vx /= length
            vy /= length
            op, dt = attacks.get(i, (-1, 0))
            u, damage = reactions.get(i, (99, 0))
            volley = self.events.get("volley", -99)
            brace = unit["group"] == "front" and volley - 0.7 <= t <= volley + 3.3
            lean = -5 * max(0, 1 - abs(u - 2) / 6) if damage else 0
            if op != -1:
                lean += -2 if dt < -3 else 4 * max(0, 1 - abs(dt - 1) / 5)
            bob = self.gaits[i][0][k]
            d.ellipse((x - (13 if horse else 8), y - 3, x + (13 if horse else 8), y + 3), "#1a241e")
            for mx, my, fx, fy, lift in self.gaits[i][1][k]:
                px, py = fx - ox, fy - oy - lift
                d.line(
                    (
                        mx - ox,
                        my - oy - (9 if horse else 6) - bob,
                        (mx - ox + px) / 2 + vx * lift * 0.5,
                        (my - oy + py) / 2 - 4 - bob,
                        px,
                        py,
                    ),
                    INK,
                    3,
                )
                d.line((px - 1, py, px + 1, py), INK, 2)
            if horse:
                coat = "#d9d4b9" if name == "조운" else "#6e4130" if name else "#906044"
                d.line((x - vx * 8, y - 9 - bob - vy * 6, x - vx * 17, y - 6 - bob - vy * 12), INK, 4)
                d.line((x - vx * 9, y - 9 - bob - vy * 6, x + vx * 9, y - 9 - bob + vy * 6), INK, 13)
                d.line((x - vx * 9, y - 9 - bob - vy * 6, x + vx * 9, y - 9 - bob + vy * 6), coat, 10)
                hx = x + vx * 14
                hy = y - 15 - bob + vy * 10
                d.line((x + vx * 7, y - 9 - bob + vy * 4, hx, hy), coat, 7)
                dot(hx, hy, 5, coat, INK)
                dot(hx + vx * 3, hy + vy * 3, 2, INK)
            xx = x + lean * vx
            yy = y - bob - (18 if horse else 9) + lean * vy
            if age >= 0:
                yy += age * (2.4 if horse else 1.2)
                xx -= age * vx
            if name:
                d.polygon(
                    [
                        (xx, yy - 6),
                        (xx - vx * 14 - 5, yy - vy * 10 + 6),
                        (xx - vx * 10 + 4, yy - vy * 10 + 9),
                    ],
                    "#a34831",
                )
            dot(xx, yy, 7 if name else 6, col, INK)
            dot(xx + vx, yy - 6, 5 if name else 4, "#d6a479", INK)
            if g == "folk":
                d.polygon([(xx - 6, yy - 7), (xx, yy - 12), (xx + 6, yy - 7)], "#dfbc81", INK)
                dot(xx - 4 * vx, yy + 1, 3, "#967454", INK)
            else:
                d.pieslice((xx - 5, yy - 12, xx + 5, yy - 3), 180, 360, INK)
                d.line((xx - 4, yy - 8, xx + 4, yy - 8), col, 2)
                if name:
                    d.line((xx, yy - 11, xx - vx * 6, yy - 14), col, 3)
                    if age < 0:
                        labels.append((x, y, name))
                if op != -1:
                    tx, ty = pos[op]
                    ty -= 17 if units[op]["horse"] else 9
                    angle = atan2(ty - yy, tx - xx)
                    turn = min(1, max(0, (dt + 6) / 12))
                    rad = min(65, max(7, hypot(tx - xx, ty - yy) - 3))
                    end = angle + (turn - 0.5) * 2.1
                    if -4 <= dt <= 5:
                        d.arc(
                            (xx - rad, yy - rad, xx + rad, yy + rad),
                            degrees(end) - 50,
                            degrees(end),
                            "#fff0b6",
                            3,
                        )
                    d.line((xx, yy, xx + cos(end) * rad, yy + sin(end) * rad), "#fff2d1", 2)
                else:
                    d.line(
                        (xx + vx * 3, yy, xx + vx * (12 if horse else 8) + 3, yy + vy * 6 - 10),
                        "#c7d4c6",
                        2,
                    )
                    if brace:
                        # Shields up against the volley.
                        dot(xx + vx * 6, yy + vy * 5 - 5, 6, "#785538", "#f3db9e")
                    elif g == "shu" or (u < 7 and not damage):
                        dot(
                            xx + vx * 6,
                            yy + vy * 5,
                            6 if (u < 7 and not damage) else 4,
                            "#785538",
                            "#f3db9e" if (u < 7 and not damage) else "#30271f",
                        )
        for u, i, j, damage in active:
            if not 0 <= u <= 11:
                continue
            x, y = pos[j]
            y -= 16 if units[j]["horse"] else 9
            if not damage:
                for z in range(6):
                    a = z * 1.047 + j
                    d.line(
                        (
                            x + cos(a) * (u + 2),
                            y + sin(a) * (u + 2),
                            x + cos(a) * (u + 7),
                            y + sin(a) * (u + 7),
                        ),
                        "#ffda80",
                        2,
                    )
            else:
                if u < 6:
                    d.line((x - 12 + u, y + 12 - u, x + 12 - u, y - 12 + u), "#ff653b", 4)
                for z in range(9):
                    a = z * 2.4 + j
                    dot(
                        x + cos(a) * (u * 1.6 + 3),
                        y + sin(a) * u + u * u * 0.12,
                        2 if u < 7 else 1,
                        "#cf4930",
                    )
        placed = []
        for ax, ay, name in labels:
            x, y = ax, ay - 55
            while any(abs(x - a) < 57 and abs(y - b) < 32 for a, b in placed):
                y -= 33
            placed.append((x, y))
            d.line((ax, ay - 30, x, y + 14), "#bc9e62", 1)
            d.rounded_rectangle((x - 26, y - 14, x + 26, y + 14), 6, INK, "#caa866")
            d.text((x, y), name, font=medium, anchor="mm", fill="#ffdf95")
        d.rectangle((0, 0, W, 74), INK)
        d.text((32, 37), "연의 26장   /   양양 성문", font=large, fill="#f6eacf", anchor="lm")
        for px, team, label in [
            (424, "folk", "백성"),
            (605, "shu", "유비군"),
            (792, "cao", "조조군 기병"),
            (1032, "cai", "채모군"),
        ]:
            loss = sum(self.dead[i] <= k for i, unit in enumerate(units) if unit["team"] == team)
            dot(px, 37, 7, COLORS[team])
            d.text((px + 16, 37), f"{label} 손실 {loss}", font=medium, fill="#dbe3de", anchor="lm")
        dot(1240, 37, 7, GOLD)
        d.text((1256, 37), "유비와 장수들", font=medium, fill="#dbe3de", anchor="lm")
        d.rectangle((0, 838, W, H), INK)
        stage = max(i for i, (at, _) in enumerate(self.stages) if at <= t)
        d.text((34, 868), f"{stage + 1:02}", font=medium, fill=GOLD, anchor="lm")
        d.text((82, 868), self.stages[stage][1], font=medium, fill="#f5f2e3", anchor="lm")
        escaped = self.status[k] == 2
        count = (escaped & self.folk).sum()
        guards = sum(escaped[i] for i, u in enumerate(units) if u["team"] == "shu")
        d.text(
            (1180, 868),
            f"동쪽 탈출     백성 {count}명    유비군 {guards}명",
            font=medium,
            fill=GOLD,
            anchor="rm",
        )

        def clock(seconds):
            m, s = divmod(int(seconds), 60)
            return f"{m:02}:{s:02}"

        d.text(
            (1400, 868),
            f"{clock(t)}   /   {clock(self.end / FPS)}",
            font=small,
            fill="#c4cdc6",
            anchor="rm",
        )
        d.rectangle((0, 897, W * k / self.end, 900), GOLD)
        return im

    def export(self, output):
        args = [
            "ffmpeg",
            "-loglevel",
            "error",
            "-y",
            "-f",
            "rawvideo",
            "-pix_fmt",
            "rgb24",
            "-s",
            f"{W}x{H}",
            "-r",
            str(FPS),
            "-i",
            "-",
            "-c:v",
            "libx264",
            "-preset",
            "veryfast",
            "-crf",
            "15",
            "-pix_fmt",
            "yuv420p",
            "-movflags",
            "+faststart",
            output,
        ]
        with subprocess.Popen(args, stdin=subprocess.PIPE) as proc:
            for k in range(self.end + 1):
                data = self.frame(k).tobytes()
                proc.stdin.write(data)
            for _ in range(FPS * 2):
                proc.stdin.write(data)
        if proc.returncode:
            raise subprocess.CalledProcessError(proc.returncode, args)


if __name__ == "__main__":
    Replay(json.loads(Path(sys.argv[1]).read_text())).export(sys.argv[2])
