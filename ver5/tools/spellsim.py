#!/usr/bin/env python3
"""Spell effect drafts for water, fire and earth: particles and rocks simulated in the battle map's iso space,
then drawn as iso pixel art by a renderer made for each element.

    uv run --with numpy --with scipy --with pillow python tools/spellsim.py              # every spell
    uv run --with numpy --with scipy --with pillow python tools/spellsim.py hwaryong geoam --out reports/spellsim
    uv run --with numpy --with scipy --with pillow python tools/spellsim.py --bake          # into the game

World units: x, y run along the map's two cell axes, 32 units to a cell (a cell is the 64x32 diamond on screen),
h is height in screen pixels, so screen x = x - y and screen y = (x + y) / 2 - h. The target stands on the cell at
the origin. Each spell writes <name>.gif (over grass, its cells outlined, infantrymen for scale) and <name>.png
(every frame, five to a row).

- water: Clavet et al. 2005's double density relaxation (incompressible, with surface tension) and render_water
  (flat see-through puddles, deep body with a narrow lit band and a glint, streams stretched along their motion).
- fire: hot particles that rise by their heat, sway in a moving noise field and cool; render_fire colours the
  blurred heat from white through yellow, orange and red, with smoke where it has cooled and a glow on the ground.
- earth: rocks (voxel lumps that tumble) that shatter when they land hard into smaller rocks, grit and dust;
  render_earth shades the rocks by face and draws the dust as soft see-through clouds.
"""
import argparse
import json
import math
from pathlib import Path

import numpy as np
from PIL import Image, ImageDraw
from scipy.ndimage import gaussian_filter
from scipy.spatial import ConvexHull, cKDTree

ROOT = Path(__file__).resolve().parents[1]
G = 900.0          # gravity, units/s^2
FPS = 15           # frames written a second
SUB = 8            # simulation steps a frame
VOX = 2.0          # voxel edge in world units: 1/16 of a cell, a 4x4 px dot on screen
SIZE, ORIGIN = (420, 360), (210, 260)   # the working canvas and where the world origin falls on it
CROSS = [(0, 0), (32, 0), (-32, 0), (0, 32), (0, -32)]
SQUARE = [(32 * dx, 32 * dy) for dx in (-1, 0, 1) for dy in (-1, 0, 1)]
LINE = [(32 * i, 0) for i in range(6)]  # 폭염's line (skills.json Length 6) from the cell in front of the caster
LAYOUTS = {  # cells outlined and where the caster stands
    "single": ([(0, 0)], (-96, 0)), "cross": (CROSS, (-96, 0)), "square": (SQUARE, (-96, 0)),
    "line": (LINE, (-32, 0)), "line_back": ([(-x, y) for x, y in LINE], (32, 0)),
}
LIGHT = np.array([.2, .7, 1.0]) / np.linalg.norm([.2, .7, 1.0])   # from up and screen-left
VIEW = np.ones(3) / math.sqrt(3)


def screen(p, origin=ORIGIN):
    return p[:, 0] - p[:, 1] + origin[0], (p[:, 0] + p[:, 1]) / 2 - p[:, 2] + origin[1]


def stencil(s):
    """Pixels of one voxel cube (edge s units) relative to the screen point of its (x0, y0, h0) corner, with
    the face each shows: 0 top, 1 left (+y face), 2 right (+x face)."""
    out = []
    for py in range(-int(2 * s) - 2, int(2 * s) + 2):
        for px in range(-int(2 * s) - 2, int(2 * s) + 2):
            cx, cy = px + .5, py + .5
            x, y = cy + s + cx / 2, cy + s - cx / 2
            if 0 <= x < s and 0 <= y < s:
                out.append((px, py, 0))
                continue
            y = s - cx
            h = (s + y) / 2 - cy
            if 0 <= y < s and 0 <= h < s:
                out.append((px, py, 2))
                continue
            x = cx + s
            h = (x + s) / 2 - cy
            if 0 <= x < s and 0 <= h < s:
                out.append((px, py, 1))
    return np.array(out)


ST = stencil(VOX)


def zbuffer(keys, tone_of, size):
    """Voxels (integer voxel indices) drawn front-most per pixel. tone_of(face (n*m,), voxel (n*m,)) gives each
    pixel's tone; returns (mask, tone, thickness) arrays."""
    w, h = size
    x0, y0, z0 = keys[:, 0] * VOX, keys[:, 1] * VOX, keys[:, 2] * VOX
    vx = np.round(x0 - y0 + ORIGIN[0]).astype(int)
    vy = np.round((x0 + y0) / 2 - z0 + ORIGIN[1]).astype(int)
    n, m = len(keys), len(ST)
    px = (vx[:, None] + ST[None, :, 0]).ravel()
    py = (vy[:, None] + ST[None, :, 1]).ravel()
    face = np.tile(ST[:, 2], n)
    vox = np.repeat(np.arange(n), m)
    dep = np.repeat(x0 + y0 + z0, m) + (face == 0) * .01
    ins = (px >= 0) & (px < w) & (py >= 0) & (py < h)
    px, py, face, vox, dep = px[ins], py[ins], face[ins], vox[ins], dep[ins]
    flat = py * w + px
    thick = np.bincount(flat, minlength=w * h).reshape(h, w)
    order = np.lexsort((dep, flat))
    last = np.r_[flat[order][1:] != flat[order][:-1], True]
    sel = order[last]
    mask = np.zeros((h, w), bool)
    mask[py[sel], px[sel]] = True
    tone = np.zeros((h, w), int)
    tone[py[sel], px[sel]] = tone_of(face[sel], vox[sel])
    return mask, tone, thick


def ring(mask):
    """Pixels just outside mask."""
    grow = mask.copy()
    grow[1:] |= mask[:-1]
    grow[:-1] |= mask[1:]
    grow[:, 1:] |= mask[:, :-1]
    grow[:, :-1] |= mask[:, 1:]
    return grow & ~mask


def shadows(img, p, min_h=4):
    h, w = img.shape[:2]
    sx, sy = screen(p * (1, 1, 0))
    sh = np.zeros((h, w), bool)
    for x, y, hh in zip(sx.astype(int), sy.astype(int), p[:, 2]):
        if hh > min_h and 0 <= y < h - 1 and 1 <= x < w - 3:
            sh[y:y + 2, x - 1:x + 3] = True
    sh &= img[:, :, 3] == 0
    img[sh] = (20, 40, 20, 90)


def streaks(img, p, v, k, cols, max_len=5):
    """Short lines from each point back along its motion, head first in cols[0]."""
    h, w = img.shape[:2]
    hx, hy = screen(p)
    tx, ty = screen(p - v * k)
    for ax, ay, bx, by in zip(hx, hy, tx, ty):
        ln = max(1.0, math.hypot(bx - ax, by - ay))
        for j in range(int(min(max_len, ln)) + 1):
            x, y = int(round(ax + (bx - ax) * j / ln)), int(round(ay + (by - ay) * j / ln))
            if 0 <= x < w and 0 <= y < h:
                img[y, x] = (*cols[min(j, len(cols) - 1)], 255)


def aim(src, dst, t):
    """Launch velocity to fly from src to dst (x, y, h) in t seconds."""
    src, dst = np.asarray(src, float), np.asarray(dst, float)
    v = (dst - src) / t
    v[2] += .5 * G * t
    return v


def over_cells(rng, n, cells=CROSS, reach=2.2):
    """Velocities that land n falling things spread over the cells."""
    c = np.array(cells, float)[rng.integers(0, len(cells), n)]
    return np.column_stack([c[:, 0] * reach, c[:, 1] * reach, np.zeros(n)]) + rng.normal(0, 18, (n, 3))


def helix(height, turn, r0=48, r1=6):
    """A whirl drawing in from a wide ring into a twisting column over the centre, reached at tau = 0.6."""
    def path(tau):
        tau = np.asarray(tau)
        u = np.clip(tau / .6, 0, 1)
        r = r0 * (1 - u) ** 1.5 + r1 + 4 * u
        a = tau * turn
        return np.column_stack([np.cos(a) * r, np.sin(a) * r, height * u ** 1.3])
    return path


class Particles:
    """Positions, velocities and birth times, with guided stretches: until `release` after its birth a guided
    particle follows path(tau) + its offset, then it is let go with its own fling velocity."""

    def __init__(self, seed):
        self.rng = np.random.default_rng(seed)
        self.p = np.zeros((0, 3))
        self.v = np.zeros((0, 3))
        self.born = np.zeros(0)
        self.dead = np.zeros(0, bool)
        self.guides = []  # (indices, path, release, offsets, fling)
        self.triggers = []  # [x, y, radius, fn(sim, t, (x, y)), fired]: set off by the first guided one landing near
        self.t = 0.0
        self.hit = None     # when the blow first lands (falling things hitting the ground), for the game's timing

    def _grow(self, n, **cols):
        for name, val in cols.items():
            setattr(self, name, np.concatenate([getattr(self, name), val]))

    def add(self, t, p, v, **extra):
        n = len(p)
        self.p = np.vstack([self.p, p])
        self.v = np.vstack([self.v, v])
        self._grow(n, born=t if np.ndim(t) else np.full(n, float(t)), dead=np.zeros(n, bool), **extra)
        return np.arange(len(self.p) - n, len(self.p))

    def guide(self, idx, path, release, offsets, fling):
        self.guides.append((idx, path, release, offsets, fling))

    def on_landing(self, cells, fn, radius=22):
        """fn(sim, t, cell) runs once in each cell, when the first guided particle lands near it."""
        for x, y in cells:
            self.triggers.append([x, y, radius, fn, False])

    def landed(self, idx):
        if not len(idx) or not self.triggers:
            return
        guided = np.zeros(len(self.p), bool)
        for g in self.guides:
            guided[g[0]] = True
        q = self.p[idx[guided[idx]]]
        if not len(q):
            return
        for tr in self.triggers:
            if not tr[4] and (np.hypot(q[:, 0] - tr[0], q[:, 1] - tr[1]) < tr[2]).any():
                tr[4] = True
                tr[3](self, self.t, (tr[0], tr[1]))

    def steer(self, dt):
        """Moves the guided particles along their paths; returns the mask of those held."""
        held = np.zeros(len(self.p), bool)
        for idx, path, release, off, fling in self.guides:
            tau = self.t - self.born[idx]
            on = (tau >= 0) & (tau < release)
            if on.any():
                i = idx[on]
                new = path(tau[on]) + off[on]
                self.v[i] = (new - path(tau[on] - dt) - off[on]) / dt
                self.p[i] = new
                held[i] = True
            let = (tau >= release) & (tau < release + dt + 1e-9)
            if let.any():
                self.v[idx[let]] = fling[let]
        return held

    def fade(self, k):
        """Past 60% of the effect, a growing share of what is left goes, so it ends empty."""
        if not hasattr(self, "_gone"):
            self._gone = self.rng.random(len(self.p))
        if len(self._gone) < len(self.p):
            self._gone = np.concatenate([self._gone, self.rng.random(len(self.p) - len(self._gone))])
        if k > .6:
            self.dead |= self._gone[:len(self.p)] < (k - .6) / .4


# --- water

H = 5.0            # interaction radius, world units (particles sit about 2 apart)
RHO0 = 6.5         # rest density
K, K_NEAR = .006, .02
VISC = .04
WATER = {"deep": (19, 48, 106), "body": (36, 87, 168), "light": (77, 143, 219), "hi": (168, 220, 255),
         "w": (255, 255, 255), "edge": (11, 31, 69)}


class Water(Particles):
    def __init__(self, seed, colliders=()):
        super().__init__(seed)
        self.life = np.zeros(0)        # seconds it may lie on the ground before draining away
        self.ground = np.zeros(0)
        self.colliders = list(colliders)  # (x, y, radius, height): units that water parts round
        self.blend = True              # smooth alpha-blended water renderer

    def add(self, t, p, v, life=(.15, .5)):
        n = len(p)
        return super().add(t, p, v, life=self.rng.uniform(*life, n), ground=np.zeros(n))

    def blob(self, t, centre, r, n, vel, jitter=20.0, life=(.15, .5)):
        d = self.rng.normal(size=(n, 3))
        d /= np.linalg.norm(d, axis=1, keepdims=True)
        p = np.asarray(centre) + d * (r * self.rng.random(n) ** (1 / 3))[:, None]
        return self.add(t, p, np.asarray(vel) + self.rng.normal(0, jitter, (n, 3)), life)

    def step(self, dt):
        self.t += dt
        live = (self.born <= self.t) & ~self.dead
        held = self.steer(dt)
        free = np.flatnonzero(live & ~held)
        if not len(free):
            return
        self.v[free, 2] -= G * dt
        q = self.p[free]
        pairs = cKDTree(q).query_pairs(H, output_type="ndarray") if len(free) > 1 else np.zeros((0, 2), int)
        if len(pairs):
            i, j = pairs.T
            d = q[j] - q[i]
            r = np.maximum(np.linalg.norm(d, axis=1), 1e-6)
            n = d / r[:, None]
            w = 1 - r / H
            u = ((self.v[free[i]] - self.v[free[j]]) * n).sum(1)  # closing speed
            imp = np.where(u > 0, dt * w * VISC * u * u / 60, 0)[:, None] * n
            np.add.at(self.v, free[i], -imp / 2)
            np.add.at(self.v, free[j], imp / 2)
        prev = self.p[free].copy()
        self.p[free] += self.v[free] * dt
        if len(pairs):
            q = self.p[free]
            d = q[j] - q[i]
            r = np.maximum(np.linalg.norm(d, axis=1), 1e-6)
            w = np.clip(1 - r / H, 0, None)
            rho = np.bincount(i, w ** 2, len(free)) + np.bincount(j, w ** 2, len(free))
            near = np.bincount(i, w ** 3, len(free)) + np.bincount(j, w ** 3, len(free))
            P, Pn = K * (rho - RHO0), K_NEAR * near
            D = ((P[i] + P[j]) / 2 * w + (Pn[i] + Pn[j]) / 2 * w * w)[:, None] * d / r[:, None]
            delta = np.zeros_like(q)
            np.add.at(delta, i, -D / 2)
            np.add.at(delta, j, D / 2)
            self.p[free] += delta
        hit_any = np.zeros(len(free), bool)
        for cx, cy, rad, hgt in self.colliders:
            rel = self.p[free, :2] - (cx, cy)
            dist = np.linalg.norm(rel, axis=1)
            hit = (dist < rad) & (self.p[free, 2] < hgt)
            if hit.any():
                self.p[free[hit], :2] = (cx, cy) + rel[hit] / np.maximum(dist[hit, None], 1e-6) * rad
                hit_any |= hit
        vz = self.v[free, 2].copy()
        touch = free[self.p[free, 2] < 0]
        if self.hit is None and (vz[self.p[free, 2] < 0] < -150).any():
            self.hit = self.t
        landed = (self.p[free, 2] < 0) & (vz < -280) & (self.rng.random(len(free)) < .25)
        self.p[free, 2] = np.maximum(self.p[free, 2], 0)
        self.v[free] = (self.p[free] - prev) / dt
        if landed.any():  # water that hits the ground hard throws up a crown of splash
            k = free[landed]
            speed = -vz[landed]
            ang = self.rng.uniform(0, 2 * math.pi, len(k))
            self.v[k, 0] += np.cos(ang) * speed * self.rng.uniform(.1, .28, len(k))
            self.v[k, 1] += np.sin(ang) * speed * self.rng.uniform(.1, .28, len(k))
            self.v[k, 2] = speed * self.rng.uniform(.15, .4, len(k))
        if hit_any.any():
            k = free[hit_any]
            self.v[k, 2] += self.rng.uniform(0, 40, len(k))
        flat = free[self.p[free, 2] <= .5]
        self.v[flat, :2] *= math.exp(-3 * dt)
        self.ground[flat] += dt
        self.dead |= self.ground > self.life
        self.landed(touch)

    def render(self):
        on = (self.born <= self.t) & ~self.dead
        if self.blend:
            return render_water_blend(self.p[on], self.v[on])
        return render_water(self.p[on], self.v[on])


def render_water(p, v):
    """Puddles flat on the ground (see-through, a bright rim, glints); the moving body splatted stretched along
    its motion so fast water runs in streams and sheets, toned deep with a narrow lit band and a white glint, a
    bright rim on its upper-left edge; free drops as short streaks."""
    w, h = SIZE
    img = np.zeros((h, w, 4), np.uint8)
    if not len(p):
        return img
    ground = p[:, 2] < 1.5
    gp = p[ground]
    if len(gp):
        idx = np.floor(gp[:, :2] / VOX).astype(int)
        lo = idx.min(0) - 3
        g2 = np.zeros(idx.max(0) - lo + 4, np.float32)
        np.add.at(g2, tuple((idx - lo).T), 1)
        wet = gaussian_filter(g2, 1.3) > .22
        at = np.argwhere(wet)
        rim = np.zeros_like(wet)
        rim[1:-1, 1:-1] = wet[1:-1, 1:-1] & ~(wet[:-2, 1:-1] & wet[2:, 1:-1] & wet[1:-1, :-2] & wet[1:-1, 2:])
        for (a, b), r in zip(at, rim[tuple(at.T)]):
            x0, y0 = (a + lo[0]) * VOX, (b + lo[1]) * VOX
            sx, sy = int(round(x0 - y0 + ORIGIN[0])), int(round((x0 + y0) / 2 + ORIGIN[1]))
            glint = (a * 7 + b * 13) % 23 == 0
            col, al = (WATER["hi"], 230) if r else (WATER["w"], 255) if glint else (WATER["body"], 150)
            for dx, dy in ((-1, 0), (0, 0), (1, 0), (2, 0), (0, 1), (1, 1)):
                x, y = sx + dx, sy + dy
                if 0 <= x < w and 0 <= y < h:
                    img[y, x] = (*col, al)
    bp, bv = p[~ground], v[~ground]
    if not len(bp):
        return img
    sp = np.vstack([bp] + [bp - bv * .012 * k for k in (1, 2, 3)])
    sp = sp[sp[:, 2] > 0]
    idx = np.floor(sp / VOX).astype(int)
    lo = idx.min(0) - 4
    grid = np.zeros(idx.max(0) - lo + 5, np.float32)
    np.add.at(grid, tuple((idx - lo).T), 1)
    dens = gaussian_filter(grid, .85)
    occ = dens > .55
    occ[:, :, :max(0, -lo[2]) + 1] = False
    cell = tuple((np.floor(bp / VOX).astype(int) - lo).T)
    drops = ~occ[cell] & (dens[cell] <= .55)
    shadows(img, bp)
    at = np.argwhere(occ)
    if len(at):
        gx, gy, gz = np.gradient(dens)
        nrm = -np.column_stack([gx[tuple(at.T)], gy[tuple(at.T)], gz[tuple(at.T)]])
        nrm /= np.maximum(np.linalg.norm(nrm, axis=1, keepdims=True), 1e-6)
        dif = nrm @ LIGHT
        refl = 2 * dif[:, None] * nrm - LIGHT
        tone = np.where(refl @ VIEW > .975, 4, np.where(dif > .8, 3, np.where(dif > .3, 2, np.where(dif > -.2, 1, 0))))
        body, col, thick = zbuffer(at + lo, lambda face, vox: tone[vox], SIZE)
        col = np.where((thick > 40) & (col == 2), 1, col)
        ramp = np.array([WATER[c] for c in ("deep", "body", "light", "hi", "w")])
        img[body, :3] = ramp[col[body]]
        img[body, 3] = 240
        up = np.zeros_like(body)
        up[1:, 1:] = body[1:, 1:] & ~body[:-1, :-1]
        img[up & (col < 3), :3] = WATER["hi"]
        edge = ring(body)
        img[edge, :3] = WATER["edge"]
        img[edge, 3] = 255
    if drops.any():
        streaks(img, bp[drops], bv[drops], .02, [WATER["w"], WATER["hi"], WATER["light"]])
    return img


def unit(at=(0, 0)):
    return (at[0], at[1], 9.0, 40.0)


def tak():
    """탁류: a lump of water drops straight on the target's head and bursts, spreading in a crown."""
    s = Water(3, [unit()])
    s.blob(0, (0, 0, 120), 9, 480, (0, 0, -260), 10)
    return s, 1.0, "single"


def geyser(s, t0, at, n=30, up=330):
    """A column of water thrown up out of the ground at a cell."""
    for i in range(30):
        p = np.column_stack([s.rng.normal(at[0], 4, n), s.rng.normal(at[1], 4, n), np.zeros(n)])
        v = np.column_stack([s.rng.normal(0, 30, n), s.rng.normal(0, 30, n), s.rng.normal(up, up * .085, n)])
        s.add(t0 + i * .01, p, v)


def gyeok():
    """격류: the ground bursts under the target and a geyser throws a column of water up, raining back down."""
    s = Water(6)
    geyser(s, 0, (0, 0))
    s.hit = .05  # the blow is the burst, not the water falling back
    return s, 1.0, "single"


def sujin():
    """수진: five lumps of water rain down, one on each cell of the cross, one after another."""
    s = Water(8, [unit(c) for c in CROSS])
    for k, (cx, cy) in enumerate(CROSS):
        s.blob(k * .06, (cx, cy, 90), 5.5, 150, (0, 0, -150), 8)
    return s, 1.1, "cross"


def suryong():
    """수룡: a whirl draws water in from a wide ring into a twisting spout over the centre, which breaks and
    falls on the five cells, a smaller 격류 bursting up in each where it lands."""
    s = Water(12)
    n = 1100
    idx = s.add(np.linspace(0, .3, n), np.zeros((n, 3)), np.zeros((n, 3)))
    phase = s.rng.uniform(0, 2 * math.pi, n)
    off = np.column_stack([np.cos(phase) * 3, np.sin(phase) * 3, s.rng.normal(0, 3, n)])
    s.guide(idx, helix(85, 32), .6, off, over_cells(s.rng, n) + (0, 0, -120))
    s.on_landing(CROSS, lambda sim, t, c: geyser(sim, t, c, 14, 240))  # a smaller 격류 bursts where it lands
    return s, 2.0, "cross"


def haeil():
    """해일: a huge lump of water crashes down on the target from up-left, one hard slap, a wide splash."""
    s = Water(14, [unit()])
    src = (-70, -10, 150)
    s.blob(0, src, 16, 1400, aim(src, (0, 0, 30), .26), 14)
    return s, 1.1, "single"


def over_blend(dst, src_rgb, src_a):
    """Alpha-composite (Porter-Duff source-over) float RGB (0..255) and alpha (0..1) onto uint8 RGBA dst in-place."""
    a = np.clip(src_a, 0.0, 1.0)
    m = a > 1.0 / 255.0
    if not m.any():
        return
    da = dst[m, 3].astype(np.float32) / 255.0
    sa = a[m]
    out_a = sa + da * (1.0 - sa)
    safe = np.maximum(out_a, 1e-6)
    out_rgb = (src_rgb[m] * sa[:, None] + dst[m, :3].astype(np.float32) * (da * (1.0 - sa))[:, None]) / safe[:, None]
    dst[m, :3] = np.clip(out_rgb, 0, 255).astype(np.uint8)
    dst[m, 3] = np.clip(out_a * 255.0, 0, 255).astype(np.uint8)


def render_water_blend(p, v):
    """Alpha-blended water renderer: translucent shimmering puddles, soft glassy splash body, and tapered
    rain/spray streaks with no opaque dark outline. Reusable for any Water spell."""
    w, h = SIZE
    img = np.zeros((h, w, 4), np.uint8)
    if not len(p):
        return img
    ground = p[:, 2] < 1.5
    gp = p[ground]
    if len(gp):
        sx, sy = screen(gp * (1, 1, 0))
        ok = (sx >= 0) & (sx < w) & (sy >= 0) & (sy < h)
        if ok.any():
            field = np.zeros((h, w), np.float32)
            np.add.at(field, (sy[ok].astype(int), sx[ok].astype(int)), 1.0)
            dens = gaussian_filter(field, (1.8, 3.2))
            pa = np.clip(dens * 1.85, 0.0, 0.62)
            # subtle rim highlight where puddle density transitions
            gy, gx = np.gradient(dens)
            rim = np.clip(np.hypot(gx, gy) * 4.2, 0.0, 1.0) * (dens > 0.03) * (dens < 0.35)
            rgb = np.zeros((h, w, 3), np.float32)
            t = np.clip(dens * 2.2, 0.0, 1.0)
            # blend from bright sky-cyan at thin edges to rich water-body blue in deeper pools
            rgb[:, :, 0] = WATER["light"][0] * (1 - t) + WATER["body"][0] * t
            rgb[:, :, 1] = WATER["light"][1] * (1 - t) + WATER["body"][1] * t
            rgb[:, :, 2] = WATER["light"][2] * (1 - t) + WATER["body"][2] * t
            rgb = rgb * (1 - rim[:, :, None] * 0.65) + np.array(WATER["hi"], np.float32) * (rim[:, :, None] * 0.65)
            over_blend(img, rgb, np.maximum(pa, rim * 0.72))
    bp, bv = p[~ground], v[~ground]
    if not len(bp):
        return img
    # soft spray/mist & translucent fluid volume where droplets cluster
    pts = np.vstack([bp] + [bp - bv * .010 * k for k in (1, 2)])
    sx, sy = screen(pts)
    ok = (sx >= 0) & (sx < w) & (sy >= 0) & (sy < h)
    if ok.any():
        sp = np.zeros((h, w), np.float32)
        np.add.at(sp, (sy[ok].astype(int), sx[ok].astype(int)), 1.0 / 3.0)
        mist = gaussian_filter(sp, 1.8)
        ma = np.clip((mist - 0.03) * 1.15, 0.0, 0.84)
        if (ma > 0.01).any():
            # directional top-left crest highlight on dense waves/geysers
            gy, gx = np.gradient(mist)
            crest = np.clip((-gx * 0.65 - gy * 0.75) * 3.2, 0.0, 1.0) * (mist > 0.12)
            depth = np.clip((mist - 0.18) * 0.9, 0.0, 1.0)
            rgb = np.zeros((h, w, 3), np.float32)
            # translucent light-blue outer spray -> rich azure body -> deep ocean core -> white-cyan crest
            base_r = WATER["light"][0] * (1 - depth) + WATER["body"][0] * depth
            base_g = WATER["light"][1] * (1 - depth) + WATER["body"][1] * depth
            base_b = WATER["light"][2] * (1 - depth) + WATER["body"][2] * depth
            rgb[:, :, 0] = base_r * (1 - crest * 0.72) + WATER["hi"][0] * (crest * 0.72)
            rgb[:, :, 1] = base_g * (1 - crest * 0.72) + WATER["hi"][1] * (crest * 0.72)
            rgb[:, :, 2] = base_b * (1 - crest * 0.72) + WATER["hi"][2] * (crest * 0.72)
            # bright specular foam glint at sharpest crest ridges
            foam = np.clip((crest - 0.55) * 2.4, 0.0, 1.0)
            rgb = rgb * (1 - foam[:, :, None]) + np.array(WATER["w"], np.float32) * foam[:, :, None]
            over_blend(img, rgb, np.maximum(ma, crest * 0.78))
    # silky alpha-tapered rain & splash streaks (skip dense core so big waves stay vivid azure, not white snow)
    hx, hy = screen(bp)
    tx, ty = screen(bp - bv * .026)
    streak_a = np.zeros((h, w), np.float32)
    streak_w = np.zeros((h, w), np.float32)
    core_mask = mist > 0.72 if ok.any() else np.zeros((h, w), bool)
    for ax, ay, bx, by in zip(hx, hy, tx, ty):
        ix0, iy0 = int(round(ax)), int(round(ay))
        if 0 <= ix0 < w and 0 <= iy0 < h and core_mask[iy0, ix0]:
            continue
        ln = max(1.0, math.hypot(bx - ax, by - ay))
        n = int(min(10, ln)) + 1
        for j in range(n):
            frac = j / max(1, n - 1)
            x, y = int(round(ax + (bx - ax) * j / ln)), int(round(ay + (by - ay) * j / ln))
            if 0 <= x < w and 0 <= y < h:
                al = 0.85 * (1.0 - frac * 0.78)
                wh = max(0.0, 1.0 - frac * 1.8)
                if al > streak_a[y, x]:
                    streak_a[y, x] = al
                    streak_w[y, x] = wh
    if (streak_a > 0).any():
        # slight soft cyan-blue halo around streaks
        halo = gaussian_filter(streak_a, 1.0) * 0.52
        comb_a = np.maximum(streak_a, halo)
        rgb = np.zeros((h, w, 3), np.float32)
        wh = np.clip(streak_w, 0.0, 1.0)
        # vivid azure-cyan rain body with white specular tips
        rgb[:, :, 0] = WATER["light"][0] * (1 - wh) + WATER["w"][0] * wh
        rgb[:, :, 1] = WATER["light"][1] * (1 - wh) + WATER["w"][1] * wh
        rgb[:, :, 2] = WATER["light"][2] * (1 - wh) + WATER["w"][2] * wh
        over_blend(img, rgb, comb_a)
    return img


class RainWater(Water):
    """Alpha-blended downpour water with smooth isometric concentric splash rings on the ground."""

    def __init__(self, seed, colliders=()):
        super().__init__(seed, colliders)
        self.ripples = []  # (x, y, t0, r_max, dur)
        self.blend = True

    def ripple(self, t0, x, y, r_max=14.0, dur=.38):
        self.ripples.append((x, y, t0, r_max, dur))

    def render(self):
        on = (self.born <= self.t) & ~self.dead
        img = render_water_blend(self.p[on], self.v[on]) if self.blend else super().render()
        h, w = img.shape[:2]
        ox, oy = ORIGIN
        ring_a = np.zeros((h, w), np.float32)
        ring_w = np.zeros((h, w), np.float32)
        for rx, ry, t0, r_max, dur in self.ripples:
            age = self.t - t0
            if age < 0 or age > dur:
                continue
            u = age / dur
            sx = rx - ry + ox
            sy = (rx + ry) / 2 + oy
            for ring_i, delay in ((0, 0.0), (1, .18)):
                k = (u - delay) / (1 - delay)
                if k <= 0 or k >= 1:
                    continue
                rad = 2.0 + r_max * k
                al = (0.85 if ring_i == 0 else 0.62) * (1.0 - k) ** 1.15
                if al < 0.04:
                    continue
                wh = max(0.0, 1.0 - k * 2.2)
                steps = max(24, int(rad * 5))
                ang = np.linspace(0, 2 * math.pi, steps, endpoint=False)
                px = np.round(sx + np.cos(ang) * rad).astype(int)
                py = np.round(sy + np.sin(ang) * rad * .5).astype(int)
                ok = (px >= 0) & (px < w) & (py >= 0) & (py < h)
                px, py = px[ok], py[ok]
                ring_a[py, px] = np.maximum(ring_a[py, px], al)
                ring_w[py, px] = np.maximum(ring_w[py, px], wh)
        if (ring_a > 0).any():
            soft = gaussian_filter(ring_a, 0.65) * 0.55
            comb = np.maximum(ring_a, soft)
            rgb = np.zeros((h, w, 3), np.float32)
            rgb[:, :, 0] = WATER["hi"][0] * (1 - ring_w) + WATER["w"][0] * ring_w
            rgb[:, :, 1] = WATER["hi"][1] * (1 - ring_w) + WATER["w"][1] * ring_w
            rgb[:, :, 2] = WATER["hi"][2] * (1 - ring_w) + WATER["w"][2] * ring_w
            over_blend(img, rgb, comb)
        return img


def sumol():
    """수몰 (3×3): a heavy alpha-blended downpour lashes the 3×3 square with silky rain streaks,
    throwing up concentric splashes and translucent shimmering puddles across all nine cells."""
    s = RainWater(16)
    drops = []
    for cx, cy in SQUARE:
        for _ in range(2):
            drops.append((cx + s.rng.uniform(-10, 10), cy + s.rng.uniform(-10, 10)))
    for _ in range(5):
        cx, cy = SQUARE[int(s.rng.integers(0, len(SQUARE)))]
        drops.append((cx + s.rng.uniform(-9, 9), cy + s.rng.uniform(-9, 9)))
    s.rng.shuffle(drops)
    for k, (tx, ty) in enumerate(drops):
        t0 = k * .013 + s.rng.uniform(0, .009)
        h0 = s.rng.uniform(115, 155)
        vz = s.rng.uniform(-420, -350)
        vx, vy = 32.0, -14.0
        dt_hit = (vz + math.sqrt(vz * vz + 2 * G * h0)) / G
        sx, sy = tx - vx * dt_hit, ty - vy * dt_hit
        # slender rain streaks + puddle/splash droplets
        n_drop = 16
        p = np.column_stack([s.rng.normal(sx, 1.5, n_drop), s.rng.normal(sy, 1.5, n_drop),
                             h0 + s.rng.uniform(-24, 24, n_drop)])
        v = np.column_stack([s.rng.normal(vx, 6, n_drop), s.rng.normal(vy, 6, n_drop),
                             s.rng.normal(vz, 22, n_drop)])
        s.add(t0, p, v, life=(.32, .56))
        s.ripple(t0 + dt_hit, tx, ty, r_max=s.rng.uniform(12, 17), dur=s.rng.uniform(.34, .44))
    # dense fine rain streaks across the 3x3
    n_rain = 240
    t_r = s.rng.uniform(0, .34, n_rain)
    tx_r = s.rng.uniform(-44, 44, n_rain)
    ty_r = s.rng.uniform(-44, 44, n_rain)
    h_r = s.rng.uniform(110, 170, n_rain)
    vz_r = s.rng.uniform(-460, -370, n_rain)
    dt_r = (vz_r + np.sqrt(vz_r * vz_r + 2 * G * h_r)) / G
    p_r = np.column_stack([tx_r - 32.0 * dt_r, ty_r + 14.0 * dt_r, h_r])
    v_r = np.column_stack([np.full(n_rain, 32.0), np.full(n_rain, -14.0), vz_r])
    s.add(t_r, p_r, v_r, life=(.22, .45))
    return s, .96, "square"


# --- fire

FIRE = [(255, 250, 220), (255, 222, 96), (255, 156, 40), (226, 78, 26), (150, 36, 18), (84, 22, 14)]
SMOKE = (52, 46, 44)
BUOY, SWAY = 520.0, 420.0


class Fire(Particles):
    """Hot particles: heat runs from 1 at birth (or on landing, for a falling fireball) down to 0 over its life;
    they rise by their heat, sway in a moving noise field and slow by their drag. Heavy ones fall like burning
    lumps and catch alight where they land."""

    def __init__(self, seed):
        super().__init__(seed)
        self.age = np.zeros(0)
        self.life = np.zeros(0)
        self.drag = np.zeros(0)
        self.heavy = np.zeros(0, bool)
        self.ember = np.zeros(0, bool)
        self.hot = np.zeros(0)
        self.soft_embers = False  # sparks cool through the ramp and add light over the flame instead of painting on it
        self.blend = True         # smooth alpha-blended fire renderer (glowing core + feathered aura)

    def add(self, t, p, v, life=(.35, .7), drag=2.5, heavy=False, ember=False, hot=(.65, 1.0)):
        n = len(p)
        return super().add(t, p, v, age=np.zeros(n), life=self.rng.uniform(*life, n), drag=np.full(n, drag),
                           heavy=np.full(n, heavy), ember=np.full(n, ember), hot=self.rng.uniform(*hot, n))

    def burst(self, t, at, radius, n, up=(60, 140), spread=40, life=(.35, .7), drag=2.5):
        a = self.rng.uniform(0, 2 * math.pi, n)
        r = radius * np.sqrt(self.rng.random(n))
        p = np.column_stack([at[0] + np.cos(a) * r, at[1] + np.sin(a) * r, self.rng.uniform(0, 4, n)])
        v = np.column_stack([self.rng.normal(0, spread, n), self.rng.normal(0, spread, n), self.rng.uniform(*up, n)])
        return self.add(t, p, v, life, drag)

    def embers(self, t, at, n, speed=160, radius=0.0, h=(4, 20), life=(.5, .9)):
        """Sparks thrown up and out; radius and h scatter where they start, through the flame rather than from one
        point."""
        a = self.rng.uniform(0, 2 * math.pi, n)
        b, r = self.rng.uniform(0, 2 * math.pi, n), radius * np.sqrt(self.rng.random(n))
        p = np.column_stack([at[0] + np.cos(b) * r, at[1] + np.sin(b) * r, self.rng.uniform(*h, n)])
        v = np.column_stack([np.cos(a) * speed * .5, np.sin(a) * speed * .5, self.rng.uniform(.6, 1.4, n) * speed])
        return self.add(t, p, v, life, 1.0, ember=True)

    def heat(self):
        """How hot each one burns, 0..1: its starting heat cooling over its life. A burning lump in flight
        flickers between orange and yellow."""
        h = self.hot * np.clip(1 - self.age / self.life, 0, 1) ** 1.4
        flick = .55 + .3 * np.sin(np.arange(len(h)) * 1.7 + self.t * 11)
        return np.where(self.heavy, flick, h)

    def fade(self, k):
        if k > .85:  # lumps still in the air at the end go out
            self.dead |= self.heavy

    def step(self, dt):
        self.t += dt
        live = (self.born <= self.t) & ~self.dead
        held = self.steer(dt)
        free = np.flatnonzero(live & ~held)
        if not len(free):
            return
        self.age[free] += np.where(self.heavy[free], 0, dt)
        p, ht = self.p[free], self.heat()[free]
        t = self.t
        sway = np.column_stack([np.sin(p[:, 1] * .11 + p[:, 2] * .07 + t * 7.1) + np.sin(p[:, 2] * .19 - t * 5.3),
                                np.sin(p[:, 0] * .13 - p[:, 2] * .09 + t * 6.3) + np.sin(p[:, 2] * .17 + t * 4.7),
                                np.zeros(len(p))]) * SWAY * ht[:, None] * dt
        hv, em = self.heavy[free], self.ember[free]
        rise = np.where(hv, -G, np.where(em, -G * .35, BUOY * ht)) * dt
        self.v[free, 2] += rise
        self.v[free] += np.where((hv | em)[:, None], 0, sway)
        self.v[free] *= np.exp(-np.where(hv, 0, self.drag[free]) * dt)[:, None]
        self.p[free] += self.v[free] * dt
        low = self.p[free, 2] < 0
        self.p[free[low], 2] = 0
        land = free[low & hv]
        if len(land) and self.hit is None:
            self.hit = self.t
        if len(land) and self.triggers:  # the lumps feed the flames their cells burst into
            self.dead[land] = True
            self.landed(land)
            land = land[:0]
        if len(land):  # a burning lump hits the ground and bursts into flame there
            self.heavy[land] = False
            self.age[land] = 0
            self.life[land] = self.rng.uniform(.45, .8, len(land))
            self.v[land] = np.column_stack([self.rng.normal(0, 60, len(land)), self.rng.normal(0, 60, len(land)),
                                            self.rng.uniform(80, 200, len(land))])
        self.v[free[low & ~hv], 2] = np.abs(self.v[free[low & ~hv], 2]) * .2
        self.dead |= self.age > self.life

    def render(self):
        on = (self.born <= self.t) & ~self.dead
        if self.blend:
            return render_fire_blend(self.p[on], self.v[on], self.heat()[on], self.ember[on], self.heavy[on])
        return render_fire(self.p[on], self.v[on], self.heat()[on], self.ember[on], self.heavy[on], self.soft_embers)


def soft_sparks(img, p, v, heat):
    """Sparks coloured by how hot they still are, white through yellow and orange to red, and fading as they cool.
    Over the flame a spark adds its light to the pixel under it, so it glints in the fire rather than sitting on it;
    off the flame it is see-through in steps."""
    h, w = img.shape[:2]
    ramp = np.array(FIRE, float)
    hx, hy = screen(p)
    tx, ty = screen(p - v * .02)
    for ax, ay, bx, by, ht in zip(hx, hy, tx, ty, heat):
        if ht < .12:  # out: a dim red spark over grass reads as a speck of dirt
            continue
        tone = int(np.digitize(-ht, [-.8, -.55, -.32]))
        alpha = (60 + 195 * min(1.0, ht * 1.6)) // 50 * 50
        ln = max(1.0, math.hypot(bx - ax, by - ay))
        for j in range(int(min(4, ln)) + 1):
            x, y = int(round(ax + (bx - ax) * j / ln)), int(round(ay + (by - ay) * j / ln))
            if not (0 <= x < w and 0 <= y < h):
                continue
            col, a = ramp[min(tone + j // 2, 3)], alpha * (1 - j * .18)
            under = img[y, x]
            if under[3] == 255:
                under[:3] = np.minimum(255, under[:3] + col * a / 255 * .55).astype(np.uint8)
            elif a > under[3]:
                img[y, x] = (*col.astype(np.uint8), int(a))


def render_fire(p, v, heat, ember, heavy, soft_embers=False):
    """The ground glow under low flames, smoke where the fire has cooled, then the flame body: heat blurred in 3D
    and cut, each pixel coloured by its temperature on the ramp, hotter where the flame is thick, the silhouette
    one step darker; sparks as streaks."""
    w, h = SIZE
    img = np.zeros((h, w, 4), np.uint8)
    if not len(p):
        return img
    lowp = p[(p[:, 2] < 30) & ~ember]
    if len(lowp):  # a warm glow on the ground
        gx, gy = screen(lowp * (1, 1, 0))
        glow = np.zeros((h, w), np.float32)
        ok = (gx >= 0) & (gx < w) & (gy >= 0) & (gy < h)
        np.add.at(glow, (gy[ok].astype(int), gx[ok].astype(int)), 1)
        glow = gaussian_filter(glow, (3, 6))
        a = np.clip(glow * 60, 0, 70)
        m = a > 12
        img[m] = (255, 140, 40, 0)
        img[m, 3] = (a[m] // 20 * 20).astype(np.uint8)
    hot = (heat > .18) & ~ember
    cold = (heat <= .18) & ~ember & ~heavy
    if cold.any():  # smoke
        sp = p[cold]
        idx = np.floor(sp / VOX).astype(int)
        lo = idx.min(0) - 4
        grid = np.zeros(idx.max(0) - lo + 5, np.float32)
        np.add.at(grid, tuple((idx - lo).T), 1)
        dens = gaussian_filter(grid, 1.6)
        at = np.argwhere(dens > .12)
        if len(at):
            mask, _, thick = zbuffer(at + lo, lambda f, vox: 0, SIZE)
            a = np.clip(40 + thick * 2, 0, 130)
            a = (a // 30 * 30).astype(np.uint8)
            img[mask, :3] = SMOKE
            img[mask, 3] = np.maximum(img[mask, 3], a[mask])
    if hot.any():
        hp, hh = p[hot], heat[hot]
        hp = np.vstack([hp] + [hp - v[hot] * .012 * k for k in (1, 2, 3)])
        hh = np.concatenate([hh] * 4)
        idx = np.floor(hp / VOX).astype(int)
        lo = idx.min(0) - 4
        shape = idx.max(0) - lo + 5
        mass, temp = np.zeros(shape, np.float32), np.zeros(shape, np.float32)
        np.add.at(mass, tuple((idx - lo).T), hh)
        np.add.at(temp, tuple((idx - lo).T), hh * hh)
        mass, temp = gaussian_filter(mass, .9), gaussian_filter(temp, .9)
        occ = mass > .3
        occ[:, :, :max(0, -lo[2])] = False
        at = np.argwhere(occ)
        if len(at):
            tt = temp[tuple(at.T)] / np.maximum(mass[tuple(at.T)], 1e-6)
            tone = np.digitize(-tt, [-.85, -.68, -.5, -.32, -.18])
            body, col, thick = zbuffer(at + lo, lambda f, vox: tone[vox], SIZE)
            col = np.where(thick > 28, np.maximum(col - 1, 0), col)
            edge = body & ring(~body)
            col = np.where(edge, np.minimum(col + 1, len(FIRE) - 1), col)
            ramp = np.array(FIRE)
            img[body, :3] = ramp[col[body]]
            img[body, 3] = 255
    if ember.any() and soft_embers:
        soft_sparks(img, p[ember], v[ember], heat[ember])
    elif ember.any():
        streaks(img, p[ember], v[ember], .02, [FIRE[0], FIRE[1], FIRE[2], FIRE[3]], 4)
    return img


def scorch(s, t0, at):
    """Flames catch round a cell's feet and flare up to chest height, then die down."""
    for i in range(18):
        s.burst(t0 + i * .025, at, 9, 22, (70, 150), 30, (.45, .8))
    s.soft_embers = True
    for i in range(16):  # sparks rise out of the whole flame while it burns, thinning and dying with it
        k = 1 - i / 16 * .65
        s.embers(t0 + .04 + i * .03, at, int(9 - i * .35), 150 * k, radius=8, h=(4, 30), life=(.35 * k, .6 * k))


def choyeol():
    """초열: flames catch round the target's feet and flare up to his chest, then die down."""
    s = Fire(21)
    scorch(s, 0, (0, 0))
    return s, 1.0, "single"


def eophwa():
    """업화: a roaring pillar of fire bursts up and swallows the target, throwing sparks."""
    s = Fire(22)
    s.burst(0, (0, 0), 10, 120, (200, 320), 50, (.15, .3))  # the white-hot blast
    for i in range(28):
        s.burst(.02 + i * .025, (0, 0), 15, 50, (150, 280), 40, (.5, .9))
    s.soft_embers = True
    for i in range(24):  # sparks keep bursting out of the whole flame for as long as it roars, thinning and
        k = 1 - i / 24 * .7  # living shorter as it dies so the last go out with it
        s.embers(.03 + i * .032, (0, 0), int(34 - i * .9), 260 * k, radius=13, h=(4, 46), life=(.4 * k, .7 * k))
    return s, 1.3, "single"


def hwajin():
    """화진: a flame flares up in each of the five cells of the cross."""
    s = Fire(23)
    for k, c in enumerate(CROSS):
        for i in range(10):
            s.burst(k * .03 + i * .025, c, 8, 18, (60, 130), 28, (.4, .7))
        s.embers(k * .03 + .08, c, 40, 120)
    return s, 1.1, "cross"


def hwaryong():
    """화룡: a whirl of fire twists up into a burning column over the centre, which breaks and falls on the five
    cells, each bursting into 초열 where it lands."""
    s = Fire(24)
    n = 1500
    idx = s.add(np.linspace(0, .3, n), np.zeros((n, 3)), np.zeros((n, 3)), (.5, .8))
    phase = s.rng.uniform(0, 2 * math.pi, n)
    off = np.column_stack([np.cos(phase) * 3, np.sin(phase) * 3, s.rng.normal(0, 3, n)])
    s.heavy[idx] = True
    s.guide(idx, helix(85, 32), .6, off, over_cells(s.rng, n) + (0, 0, -120))
    s.on_landing(CROSS, scorch)  # each cell the fire falls on bursts into 초열
    return s, 2.0, "cross"


def pokyeom(back=False):
    """폭염: pillars of fire like 업화 burst up one after another along the cells of the line, a wave of flame
    rolling away from the caster, each throwing a fountain of sparks. back: the line runs up-left (-x) instead
    of down-right; mirrored, the two cover all four directions."""
    s = Fire(25)
    for k, (cx, cy) in enumerate(LINE):
        c = (-cx, cy) if back else (cx, cy)
        t0 = k * .08
        s.burst(t0, c, 9, 60, (200, 320), 50, (.15, .3))
        for i in range(16):
            s.burst(t0 + .02 + i * .025, c, 13, 36, (140, 260), 40, (.45, .8))
        s.embers(t0 + .03, c, 120, 240)
    return s, 1.5, "line_back" if back else "line"


def pokyeom_back():
    return pokyeom(back=True)


def render_fire_blend(p, v, heat, ember, heavy):
    """Alpha-blended fire renderer: smooth warm ground illumination, soft drifting smoke, continuous
    temperature-ramped flame body with feathered glow aura, and luminous tapered spark trails.
    Reusable for any Fire spell."""
    w, h = SIZE
    img = np.zeros((h, w, 4), np.uint8)
    if not len(p):
        return img
    # 1. Smooth warm ground glow under low flames
    lowp = p[(p[:, 2] < 32) & ~ember]
    if len(lowp):
        gx, gy = screen(lowp * (1, 1, 0))
        ok = (gx >= 0) & (gx < w) & (gy >= 0) & (gy < h)
        if ok.any():
            glow = np.zeros((h, w), np.float32)
            np.add.at(glow, (gy[ok].astype(int), gx[ok].astype(int)), 1.0)
            glow = gaussian_filter(glow, (4.0, 7.5))
            ga = np.clip(glow * 0.55, 0.0, 0.34)
            rgb = np.zeros((h, w, 3), np.float32)
            rgb[:, :] = (255.0, 138.0, 36.0)
            over_blend(img, rgb, ga)
    # 2. Soft translucent smoke where fire has cooled
    cold = (heat <= .20) & ~ember & ~heavy
    if cold.any():
        sx, sy = screen(p[cold])
        ok = (sx >= 0) & (sx < w) & (sy >= 0) & (sy < h)
        if ok.any():
            sm = np.zeros((h, w), np.float32)
            np.add.at(sm, (sy[ok].astype(int), sx[ok].astype(int)), 1.0)
            sm = gaussian_filter(sm, 3.0)
            sa = np.clip(sm * 0.65, 0.0, 0.30)
            rgb = np.zeros((h, w, 3), np.float32)
            rgb[:, :] = SMOKE
            over_blend(img, rgb, sa)
    # 3. Luminous alpha-blended flame body + outer warm aura
    hot = (heat > .14) & ~ember
    if hot.any():
        hp, hh, hv = p[hot], heat[hot], v[hot]
        # stretch along motion for smooth fiery tongues & falling firebrands
        pts = np.vstack([hp] + [hp - hv * .011 * k for k in (1, 2, 3)])
        hts = np.concatenate([hh * (1.0 - 0.14 * k) for k in range(4)])
        sx, sy = screen(pts)
        ok = (sx >= 0) & (sx < w) & (sy >= 0) & (sy < h)
        if ok.any():
            mass = np.zeros((h, w), np.float32)
            temp = np.zeros((h, w), np.float32)
            iy, ix = sy[ok].astype(int), sx[ok].astype(int)
            np.add.at(mass, (iy, ix), hts[ok])
            np.add.at(temp, (iy, ix), hts[ok] * hts[ok])
            # outer warm halo
            halo = gaussian_filter(mass, 4.2)
            ha = np.clip(halo * 0.55, 0.0, 0.38)
            halo_rgb = np.zeros((h, w, 3), np.float32)
            halo_rgb[:, :] = (255.0, 108.0, 24.0)
            over_blend(img, halo_rgb, ha)
            # inner continuous flame
            cmass = gaussian_filter(mass, 1.55)
            ctemp = gaussian_filter(temp, 1.55)
            tt = np.clip(ctemp / np.maximum(cmass, 1e-5), 0.0, 1.0)
            # boost temperature slightly where flame is thick so core glows white-gold
            eff = np.clip(tt * 0.72 + np.clip(cmass * 0.32, 0.0, 0.45), 0.0, 1.0)
            # smooth color interpolation along FIRE ramp (coolest FIRE[4] -> hottest FIRE[0])
            stops = np.array([FIRE[4], FIRE[3], FIRE[2], FIRE[1], FIRE[0]], np.float32)
            pos = eff * (len(stops) - 1)
            i0 = np.clip(np.floor(pos).astype(int), 0, len(stops) - 2)
            frac = (pos - i0)[:, :, None]
            rgb = stops[i0] * (1.0 - frac) + stops[i0 + 1] * frac
            fa = np.clip((cmass - 0.025) * 1.65, 0.0, 0.94)
            over_blend(img, rgb, fa)
    # 4. Smooth luminous spark trails
    if ember.any():
        ep, ev, eh = p[ember], v[ember], heat[ember]
        hx, hy = screen(ep)
        tx, ty = screen(ep - ev * .025)
        sa = np.zeros((h, w), np.float32)
        sh = np.zeros((h, w), np.float32)
        for ax, ay, bx, by, ht in zip(hx, hy, tx, ty, eh):
            if ht < .12:
                continue
            ln = max(1.0, math.hypot(bx - ax, by - ay))
            n = int(min(6, ln)) + 1
            for j in range(n):
                frac = j / max(1, n - 1)
                x, y = int(round(ax + (bx - ax) * j / ln)), int(round(ay + (by - ay) * j / ln))
                if 0 <= x < w and 0 <= y < h:
                    al = min(0.95, ht * 1.25) * (1.0 - frac * 0.75)
                    if al > sa[y, x]:
                        sa[y, x] = al
                        sh[y, x] = ht * (1.0 - frac * 0.4)
        if (sa > 0).any():
            glow = gaussian_filter(sa, 0.9) * 0.45
            comb = np.maximum(sa, glow)
            stops = np.array([FIRE[3], FIRE[2], FIRE[1], FIRE[0]], np.float32)
            pos = np.clip(sh, 0.0, 1.0) * (len(stops) - 1)
            i0 = np.clip(np.floor(pos).astype(int), 0, len(stops) - 2)
            frac = (pos - i0)[:, :, None]
            rgb = stops[i0] * (1.0 - frac) + stops[i0 + 1] * frac
            over_blend(img, rgb, comb)
    return img


def banghwa():
    """방화 (3×3): ~21 luminous alpha-blended firebrands rain down out of the sky onto the 3×3 square with
    staggered timing, each flaring into a glowing low ground flame and soft sparks where it lands."""
    s = Fire(26)
    s.soft_embers = True
    s.blend = True
    spots = []
    for cx, cy in SQUARE:
        for _ in range(2):
            spots.append((cx + s.rng.uniform(-9, 9), cy + s.rng.uniform(-9, 9)))
    for _ in range(3):
        cx, cy = SQUARE[int(s.rng.integers(0, len(SQUARE)))]
        spots.append((cx + s.rng.uniform(-8, 8), cy + s.rng.uniform(-8, 8)))
    s.rng.shuffle(spots)
    for k, (tx, ty) in enumerate(spots):
        t0 = k * .014 + s.rng.uniform(0, .01)
        h0 = s.rng.uniform(115, 155)
        dt_hit = s.rng.uniform(.22, .28)
        src = (tx - s.rng.uniform(22, 34), ty + s.rng.uniform(-8, 12), h0)
        vel = aim(src, (tx, ty, 0), dt_hit)
        n_head = 18
        p = np.asarray(src) + s.rng.normal(0, 1.0, (n_head, 3))
        v = np.asarray(vel) + s.rng.normal(0, 4, (n_head, 3))
        s.add(t0, p, v, life=(.3, .5), drag=2.0, heavy=True, hot=(.95, 1.0))
        for j in range(5):
            tp = np.asarray(src) + np.asarray(vel) * (j * .022)
            s.add(t0 + j * .022, tp[None, :] + s.rng.normal(0, 1.1, (2, 3)),
                  np.asarray(vel)[None, :] * .5 + s.rng.normal(0, 15, (2, 3)),
                  life=(.22, .36), drag=1.4, ember=True, hot=(.85, 1.0))
        t_land = t0 + dt_hit
        for i in range(7):
            s.burst(t_land + i * .028, (tx, ty), 7.0, 11, up=(38, 86), spread=22, life=(.30, .52), drag=3.0)
        s.embers(t_land + .02, (tx, ty), 9, speed=92, radius=5, h=(2, 12), life=(.28, .48))
    return s, .88, "square"


# --- earth

STONE = [(168, 158, 142), (128, 118, 104), (96, 87, 76), (70, 63, 55), (50, 44, 38)]
STONE_EDGE = (30, 25, 20)
DUST = [(222, 208, 178), (184, 166, 134)]


def chunk(rng, r):
    """Voxel offsets of an angular rock of radius about r (world units): a box-ish block cut by a dozen random
    planes, so it has flat faces and hard edges."""
    n = int(math.ceil(r * 1.2 / VOX)) + 1
    g = np.mgrid[-n:n + 1, -n:n + 1, -n:n + 1].reshape(3, -1).T.astype(float) * VOX
    keep = np.ones(len(g), bool)
    planes = rng.normal(size=(12, 3))
    planes /= np.linalg.norm(planes, axis=1, keepdims=True)
    for nv, d in zip(planes, rng.uniform(.7, 1.0, 12) * r):
        keep &= g @ nv <= d
    keep &= np.abs(g[:, 2]) <= r * .8
    return g[keep] / VOX


def poly_rock(rng, r, parts=1):
    """A rigid 3D angular boulder mesh (vertices, triangles, outward unit normals, per-face shade jitter).
    Fixed shape: rotates cleanly as a solid stone without voxel boiling."""
    n_pts = 18 if r >= 8 else 14 if r >= 4 else 11
    # Fibonacci-ish sphere directions with controlled angular roughness so boulders look chiseled, not spherical
    pts = rng.normal(size=(n_pts, 3))
    pts /= np.maximum(np.linalg.norm(pts, axis=1, keepdims=True), 1e-6)
    rad = r * rng.uniform(.78, 1.12, n_pts)
    verts = pts * rad[:, None]
    verts[:, 2] *= rng.uniform(.76, .92)
    if parts > 1:
        # slight boulder asymmetry for giant rocks (geoam) without looking like glued gravel
        verts[:, 0] *= rng.uniform(.92, 1.12)
        verts[:, 1] *= rng.uniform(.90, 1.08)
    hull = ConvexHull(verts)
    v = verts
    tris = hull.simplices
    normals = []
    fixed_tris = []
    for tri in tris:
        p0, p1, p2 = v[tri[0]], v[tri[1]], v[tri[2]]
        n = np.cross(p1 - p0, p2 - p0)
        ln = np.linalg.norm(n)
        if ln < 1e-6:
            continue
        n /= ln
        # ensure outward orientation
        if np.dot(n, (p0 + p1 + p2) / 3.0) < 0:
            n = -n
            tri = tri[[0, 2, 1]]
        normals.append(n)
        fixed_tris.append(tri)
    normals = np.asarray(normals, float)
    fixed_tris = np.asarray(fixed_tris, int)
    jitter = rng.uniform(-.06, .06, len(fixed_tris))
    return v, fixed_tris, normals, jitter


def rot(axis, a):
    axis = axis / np.linalg.norm(axis)
    x, y, z = axis
    c, s, C = math.cos(a), math.sin(a), 1 - math.cos(a)
    return np.array([[c + x * x * C, x * y * C - z * s, x * z * C + y * s],
                     [y * x * C + z * s, c + y * y * C, y * z * C - x * s],
                     [z * x * C - y * s, z * y * C + x * s, c + z * z * C]])


class Earth:
    """Rocks (voxel lumps that tumble and shatter when they land hard), grit (tiny stones) and dust."""

    def __init__(self, seed):
        self.rng = np.random.default_rng(seed)
        self.rocks = []        # dicts: p, v, r, shape, axis, ang, spin, born, guide
        self.grit = Particles(seed + 1)
        self.grit.life = np.zeros(0)
        self.dust = Particles(seed + 2)
        self.dust.life = np.zeros(0)
        self.dust.age = np.zeros(0)
        self.t = 0.0
        self.hit = None

    def rock(self, t, p, v, r, guide=None, frag=False, stay=False, parts=1):
        verts, tris, normals, jitter = poly_rock(self.rng, r, parts)
        self.rocks.append({"p": np.array(p, float), "v": np.array(v, float), "r": r,
                           "verts": verts, "tris": tris, "normals": normals, "jitter": jitter,
                           "axis": self.rng.normal(size=3), "ang": self.rng.uniform(0, 6.3),
                           "spin": self.rng.uniform(2.2, 5.5) * (6 / max(r, 3)), "born": t, "guide": guide,
                           "tone": float(self.rng.uniform(-.05, .05)), "rest": 0.0, "frag": frag, "stay": stay})

    def puff(self, t, at, n, out=90, up=(20, 70), life=(.5, 1.0), ring=0.0):
        a = self.rng.uniform(0, 2 * math.pi, n)
        rr = ring + self.rng.uniform(0, 6, n)
        p = np.column_stack([at[0] + np.cos(a) * rr, at[1] + np.sin(a) * rr, self.rng.uniform(0, 6, n)])
        sp = self.rng.uniform(.3, 1, n) * out
        v = np.column_stack([np.cos(a) * sp, np.sin(a) * sp, self.rng.uniform(*up, n)])
        self.dust.add(t, p, v, life=self.rng.uniform(*life, n), age=np.zeros(n))

    def chips(self, t, at, n, speed=150):
        a = self.rng.uniform(0, 2 * math.pi, n)
        sp = self.rng.uniform(.3, 1, n) * speed
        p = np.column_stack([np.full(n, at[0]), np.full(n, at[1]), np.full(n, max(at[2], 1.0))])
        v = np.column_stack([np.cos(a) * sp * .6, np.sin(a) * sp * .6, self.rng.uniform(.5, 1.2, n) * speed])
        self.grit.add(t, p, v, life=self.rng.uniform(.4, .8, n))

    def step(self, dt):
        self.t += dt
        new = []
        for k in self.rocks:
            if k["born"] > self.t:
                new.append(k)
                continue
            g = k["guide"]
            if g is not None:
                path, release, fling, tau0 = g
                tau = self.t - k["born"]
                if tau < release:
                    k["p"] = path(np.array([tau]))[0] + tau0
                    k["ang"] += k["spin"] * dt
                    new.append(k)
                    continue
                k["v"] = fling
                k["guide"] = None
            k["v"][2] -= G * dt
            k["p"] += k["v"] * dt
            k["ang"] += k["spin"] * dt
            bottom = k["p"][2] - k["r"] * .8
            if bottom < 0:
                k["p"][2] -= bottom
                speed = -k["v"][2]
                if self.hit is None and speed > 150:
                    self.hit = self.t
                if speed > 230 and k["r"] >= 3.5 and not k["frag"]:  # grit and a burst of dust; it shatters
                    self.chips(self.t, k["p"] - (0, 0, k["r"] * .8), int(k["r"] * 2), speed * .4)
                    self.puff(self.t, k["p"], int(k["r"] * (90 if k["stay"] else 30)), out=speed * (.45 if k["stay"] else .35),
                              up=(20, 60), life=(.7, 1.2), ring=k["r"] * .8)
                    pieces = int(self.rng.integers(3, 5))
                    for _ in range(pieces):
                        a = self.rng.uniform(0, 2 * math.pi)
                        out = self.rng.uniform(.1, .25) * speed
                        size = k["r"] * self.rng.uniform(.4, .55) * (.5 if k["stay"] else 1)
                        self.rock(self.t, k["p"] + (math.cos(a) * k["r"] * .6, math.sin(a) * k["r"] * .6, 0),
                                  (math.cos(a) * out, math.sin(a) * out, speed * self.rng.uniform(.15, .35)),
                                  size, frag=True)
                    if not k["stay"]:
                        continue
                    k["frag"] = True  # a boulder that stays: it bedded in and will not burst again
                k["v"][2] = speed * .25 if speed > 60 else 0
                k["v"][:2] *= .6
                k["spin"] *= .5
                if speed > 120:
                    self.puff(self.t, k["p"], int(k["r"] * 5), out=60)
            if k["p"][2] - k["r"] * .8 <= .5:
                k["v"][:2] *= math.exp(-6 * dt)
                k["spin"] *= math.exp(-6 * dt)
                k["rest"] += dt
            new.append(k)
        self.rocks = new
        gr = self.grit
        gr.t = self.t
        on = np.flatnonzero((gr.born <= self.t) & ~gr.dead)
        if len(on):
            gr.v[on, 2] -= G * dt
            gr.p[on] += gr.v[on] * dt
            low = on[gr.p[on, 2] < 0]
            gr.p[low, 2] = 0
            gr.v[low, 2] *= -.3
            gr.v[low, :2] *= .6
            gr.life[on] -= dt
            gr.dead |= gr.life < 0
        du = self.dust
        du.t = self.t
        on = np.flatnonzero((du.born <= self.t) & ~du.dead)
        if len(on):
            du.v[on, :2] *= math.exp(-3.5 * dt)
            du.v[on, 2] = du.v[on, 2] * math.exp(-2.5 * dt) + 12 * dt
            du.p[on] += du.v[on] * dt
            du.p[on, 2] = np.maximum(du.p[on, 2], 0)
            du.age[on] += dt
            du.dead |= du.age > du.life

    def fade(self, k):
        self.grit.fade(k)
        self._sink = ((k - .7) / .3 * 16.0) if k > .7 else 0.0

    def render(self):
        return render_earth(self)


def render_earth(e):
    """Shadows, then rigid 3D faceted stone boulders (fixed polyhedra rotating cleanly with flat chiseled
    shading and crisp dark outlines), crisp grit specks, and soft alpha-blended billowing dust."""
    w, h = SIZE
    img = np.zeros((h, w, 4), np.uint8)
    ox, oy = ORIGIN
    sink = getattr(e, "_sink", 0.0)
    # Collect active rocks sorted back-to-front by iso depth
    active = []
    centers = []
    for k in e.rocks:
        if k["born"] > e.t:
            continue
        p = k["p"] - np.array([0.0, 0.0, sink])
        if p[2] + k["r"] < 0:
            continue
        active.append((p[0] + p[1] + p[2], p, k))
        centers.append(p)
    if centers:
        shadows(img, np.array(centers), 2)
    # Render rigid faceted polyhedra onto a dedicated rock layer
    if active:
        active.sort(key=lambda item: item[0])
        rock_im = Image.new("RGBA", (w, h), (0, 0, 0, 0))
        dr = ImageDraw.Draw(rock_im)
        # 5-stop chiseled granite palette (shadowed dark -> sunlit warm stone)
        stone_stops = np.array([STONE[4], STONE[3], STONE[2], STONE[1], STONE[0]], np.float32)
        for _, p, k in active:
            R = rot(k["axis"], k["ang"])
            wv = k["verts"] @ R.T + p
            # clamp vertices below ground plane when sinking so boulder embeds cleanly into earth
            wv[:, 2] = np.maximum(wv[:, 2], 0.0)
            wn = k["normals"] @ R.T
            sx = wv[:, 0] - wv[:, 1] + ox
            sy = (wv[:, 0] + wv[:, 1]) * 0.5 - wv[:, 2] + oy
            # front-facing triangles sorted back-to-front
            faces = []
            for fi, (tri, n, jit) in enumerate(zip(k["tris"], wn, k["jitter"])):
                if float(n @ VIEW) <= -0.05:
                    continue
                c = wv[tri].mean(axis=0)
                dep = float(c[0] + c[1] + c[2])
                lit = float(np.clip((n @ LIGHT) * 0.65 + 0.42 + jit + k["tone"], 0.0, 1.0))
                pos = lit * (len(stone_stops) - 1)
                i0 = min(int(pos), len(stone_stops) - 2)
                fr = pos - i0
                rgb = stone_stops[i0] * (1.0 - fr) + stone_stops[i0 + 1] * fr
                col = (int(rgb[0]), int(rgb[1]), int(rgb[2]), 255)
                crease = (int(rgb[0] * 0.78), int(rgb[1] * 0.78), int(rgb[2] * 0.78), 255)
                poly_pts = [(float(sx[tri[0]]), float(sy[tri[0]])),
                            (float(sx[tri[1]]), float(sy[tri[1]])),
                            (float(sx[tri[2]]), float(sy[tri[2]]))]
                faces.append((dep, poly_pts, col, crease))
            faces.sort(key=lambda item: item[0])
            for _, poly_pts, col, crease in faces:
                dr.polygon(poly_pts, fill=col, outline=crease)
        rarr = np.array(rock_im)
        body = rarr[:, :, 3] > 0
        if body.any():
            img[body] = rarr[body]
            edge = ring(body)
            img[edge, :3] = STONE_EDGE
            img[edge, 3] = 255
    # Crisp flying grit specks
    gr = e.grit
    gon = (gr.born <= e.t) & ~gr.dead
    if gon.any():
        gsx, gsy = screen(gr.p[gon])
        for x, y in zip(gsx.astype(int), gsy.astype(int)):
            if 1 <= x < w - 1 and 1 <= y < h - 1:
                img[y, x] = (*STONE[1], 255)
                if img[y + 1, x, 3] == 0:
                    img[y + 1, x] = (*STONE_EDGE, 200)
    du = e.dust
    don = (du.born <= e.t) & ~du.dead
    if don.any():
        dp = du.p[don]
        u = np.clip(du.age[don] / np.maximum(du.life[don], 1e-4), 0.0, 1.0)
        fresh = np.sin(np.minimum(u * 4.0, 1.0) * math.pi * 0.5) * (1.0 - u) ** 1.35
        sx, sy = screen(dp)
        ok = (sx >= 0) & (sx < w) & (sy >= 0) & (sy < h)
        if ok.any():
            iy, ix = sy[ok].astype(int), sx[ok].astype(int)
            fr = fresh[ok]
            hh = np.clip(dp[ok, 2] / 36.0, 0.0, 1.0)
            haze = np.zeros((h, w), np.float32)
            np.add.at(haze, (iy, ix), fr)
            broad = gaussian_filter(haze, 5.4)
            puff = gaussian_filter(haze, 2.5)
            hi_acc = np.zeros((h, w), np.float32)
            np.add.at(hi_acc, (iy, ix), fr * hh)
            hi_map = gaussian_filter(hi_acc, 2.8) / np.maximum(puff, 1e-5)
            lit = np.clip(hi_map * 0.9 + 0.12, 0.0, 1.0)
            dark_dust = np.array((136.0, 116.0, 88.0), np.float32)
            mid_dust = np.array((192.0, 174.0, 140.0), np.float32)
            lit_dust = np.array((236.0, 224.0, 196.0), np.float32)
            haze_rgb = np.zeros((h, w, 3), np.float32)
            haze_rgb[:, :] = mid_dust
            over_blend(img, haze_rgb, np.clip(broad * 5.2, 0.0, 0.50))
            rgb = np.where(lit[:, :, None] < 0.5,
                           dark_dust * (1 - lit[:, :, None] * 2) + mid_dust * (lit[:, :, None] * 2),
                           mid_dust * (2 - lit[:, :, None] * 2) + lit_dust * (lit[:, :, None] * 2 - 1))
            pa = np.clip((puff - 0.01) * 6.8, 0.0, 0.76)
            over_blend(img, rgb, pa)
    return img


def nakseok():
    """낙석: a rock drops on the target from above and shatters."""
    e = Earth(31)
    e.rock(0, (0, 0, 150), (0, 0, -120), 9)
    return e, 1.1, "single"


def sansatae():
    """산사태: rocks tumble down on the target one after another from up-left, shattering in a cloud of dust."""
    e = Earth(32)
    for i in range(6):
        src = (-60 + e.rng.normal(0, 8), e.rng.normal(0, 10), 150 + e.rng.normal(0, 15))
        dst = (e.rng.normal(0, 6), e.rng.normal(0, 6), 8)
        e.rock(i * .07, src, aim(src, dst, .32), e.rng.uniform(4.5, 7))
    return e, 1.3, "single"


def jijin():
    """지진: dust bursts up out of the ground in all five cells of the cross while stones pour down on them."""
    e = Earth(33)
    for k, c in enumerate(CROSS):
        for i in range(4):
            e.puff(k * .03 + i * .08, c, 60, out=50, up=(40, 110), life=(.6, 1.1), ring=6)
        for i in range(6):
            src = (c[0] + e.rng.normal(0, 8), c[1] + e.rng.normal(0, 8), 80 + e.rng.uniform(0, 70))
            e.rock(k * .03 + i * .07 + e.rng.uniform(0, .05), src, (0, 0, -80), e.rng.uniform(2.5, 4.2))
    return e, 1.4, "cross"


def geoam():
    """거암: a huge boulder falls out of the sky on the target and lands with a bang in a ring of dust."""
    e = Earth(34)
    e.rock(0, (0, 0, 230), (0, 0, -300), 15, stay=True, parts=3)
    return e, 1.3, "single"


def jiryong():
    """지룡: a whirl of stones and dust twists up into a column over the centre, then the stones crash down on the
    five cells."""
    e = Earth(35)
    path = helix(85, 32)
    for i in range(46):
        a = e.rng.uniform(0, 2 * math.pi)
        tau0 = np.array([math.cos(a) * 3, math.sin(a) * 3, e.rng.normal(0, 3)])
        fling = over_cells(e.rng, 1)[0] + (0, 0, 80)
        e.rock(i * .0065, (0, 0, 0), (0, 0, 0), e.rng.uniform(2.5, 4.5), (path, .6, fling, tau0))
    for i in range(10):
        e.puff(i * .05, (0, 0), 30, out=90, up=(30, 90), life=(.5, .9), ring=30)
    return e, 1.5, "cross"


class CrackEarth(Earth):
    """Quake-cracked earth with billowing alpha-blended dust clouds and crisp tiny grit specks."""

    def __init__(self, seed):
        super().__init__(seed)
        self.cracks = []  # list of (pts [(x,y), ...], t_start, t_end)
        self._fade_k = 0.0

    def add_crack(self, pts, t0, t1):
        self.cracks.append((np.asarray(pts, float), t0, t1))

    def fade(self, k):
        self._fade_k = k
        self.grit.fade(k)

    def render(self):
        w, h = SIZE
        img = np.zeros((h, w, 4), np.uint8)
        ox, oy = ORIGIN
        # 1. Jagged earthquake fissures racing across the 3x3 ground
        if self.cracks:
            alpha = 1.0 if self._fade_k <= .62 else max(0.0, 1.0 - (self._fade_k - .62) / .38)
            if alpha > 0.03:
                ca = np.zeros((h, w), np.float32)
                ra = np.zeros((h, w), np.float32)
                for pts, t0, t1 in self.cracks:
                    if self.t < t0:
                        continue
                    prog = 1.0 if t1 <= t0 else min(1.0, (self.t - t0) / (t1 - t0))
                    segs = len(pts) - 1
                    reach = prog * segs
                    for i in range(segs):
                        if i >= reach:
                            break
                        frac = min(1.0, reach - i)
                        p0 = pts[i]
                        p1 = p0 + (pts[i + 1] - p0) * frac
                        ax, ay = p0[0] - p0[1] + ox, (p0[0] + p0[1]) / 2 + oy
                        bx, by = p1[0] - p1[1] + ox, (p1[0] + p1[1]) / 2 + oy
                        steps = max(2, int(math.hypot(bx - ax, by - ay) * 1.5))
                        xs = np.round(np.linspace(ax, bx, steps)).astype(int)
                        ys = np.round(np.linspace(ay, by, steps)).astype(int)
                        for px, py in zip(xs, ys):
                            if 1 <= px < w - 1 and 1 <= py < h - 1:
                                ca[py, px] = alpha * 0.95
                                ra[py + 1, px] = max(ra[py + 1, px], alpha * 0.65)
                                ra[py, px + 1] = max(ra[py, px + 1], alpha * 0.55)
                rim_rgb = np.zeros((h, w, 3), np.float32)
                rim_rgb[:, :] = STONE[2]
                over_blend(img, rim_rgb, ra)
                crack_rgb = np.zeros((h, w, 3), np.float32)
                crack_rgb[:, :] = STONE_EDGE
                over_blend(img, crack_rgb, ca)
        # 2. Tiny crisp flying earth grit specks (no blobby rocks)
        gr = self.grit
        gon = (gr.born <= self.t) & ~gr.dead
        if gon.any():
            sx, sy = screen(gr.p[gon])
            life = np.clip(gr.life[gon] / 0.35, 0.0, 1.0)
            for x, y, lf in zip(sx.astype(int), sy.astype(int), life):
                if 1 <= x < w - 1 and 1 <= y < h - 1 and lf > 0.05:
                    a = min(0.85, lf)
                    c = np.array(STONE[1], np.float32)
                    cur = img[y, x]
                    da = cur[3] / 255.0
                    oa = a + da * (1 - a)
                    img[y, x, :3] = np.clip((c * a + cur[:3] * da * (1 - a)) / max(oa, 1e-6), 0, 255).astype(np.uint8)
                    img[y, x, 3] = int(oa * 255)
        # 3. Billowing alpha-blended dust clouds rising softly from the fissures
        du = self.dust
        don = (du.born <= self.t) & ~du.dead
        if don.any():
            dp = du.p[don]
            u = np.clip(du.age[don] / np.maximum(du.life[don], 1e-4), 0.0, 1.0)
            # fast billow-in, slow misty fade-out
            fresh = np.sin(np.minimum(u * 4.0, 1.0) * math.pi * 0.5) * (1.0 - u) ** 1.35
            sx, sy = screen(dp)
            ok = (sx >= 0) & (sx < w) & (sy >= 0) & (sy < h)
            if ok.any():
                iy, ix = sy[ok].astype(int), sx[ok].astype(int)
                fr = fresh[ok]
                hh = np.clip(dp[ok, 2] / 36.0, 0.0, 1.0)
                # broad misty haze layer + dense billowing cloud puffs
                haze = np.zeros((h, w), np.float32)
                np.add.at(haze, (iy, ix), fr)
                broad = gaussian_filter(haze, 5.8)
                puff = gaussian_filter(haze, 2.5)
                hi_acc = np.zeros((h, w), np.float32)
                np.add.at(hi_acc, (iy, ix), fr * hh)
                hi_map = gaussian_filter(hi_acc, 2.8) / np.maximum(puff, 1e-5)
                lit = np.clip(hi_map * 0.9 + 0.12, 0.0, 1.0)
                # warm earth shadow underside -> sandy midtone -> sunlit cream billows on top
                dark_dust = np.array((136.0, 116.0, 88.0), np.float32)
                mid_dust = np.array((192.0, 174.0, 140.0), np.float32)
                lit_dust = np.array((236.0, 224.0, 196.0), np.float32)
                # broad translucent haze first (thick enough to read as dusty fog)
                haze_rgb = np.zeros((h, w, 3), np.float32)
                haze_rgb[:, :] = mid_dust
                over_blend(img, haze_rgb, np.clip(broad * 7.5, 0.0, 0.56))
                # billowing cloud puffs on top
                rgb = np.where(lit[:, :, None] < 0.5,
                               dark_dust * (1 - lit[:, :, None] * 2) + mid_dust * (lit[:, :, None] * 2),
                               mid_dust * (2 - lit[:, :, None] * 2) + lit_dust * (lit[:, :, None] * 2 - 1))
                pa = np.clip((puff - 0.008) * 9.5, 0.0, 0.78)
                over_blend(img, rgb, pa)
        return img


def nakjin():
    """낙진 (3×3): jagged quake fissures tear across the 3×3 ground, erupting into thick billowing
    alpha-blended dust clouds and fine earth grit that settle softly into rubble."""
    e = CrackEarth(36)
    # 8 main crack branches radiating from centre across all 9 cells, plus side forks
    for cx, cy in SQUARE:
        if (cx, cy) == (0, 0):
            continue
        dist = math.hypot(cx, cy)
        t_end = .05 + (dist / 45.0) * .13
        steps = 6
        pts = [(0.0, 0.0)]
        for i in range(1, steps + 1):
            f = i / steps
            jitter = 5.5 if i < steps else 3.0
            pts.append((cx * f + e.rng.uniform(-jitter, jitter), cy * f + e.rng.uniform(-jitter, jitter)))
        e.add_crack(pts, 0.0, t_end)
        mid = pts[steps - 2]
        ang = math.atan2(cy, cx) + e.rng.choice([-1, 1]) * e.rng.uniform(.6, 1.1)
        fork_end = (mid[0] + math.cos(ang) * 13, mid[1] + math.sin(ang) * 13)
        e.add_crack([mid, ((mid[0] + fork_end[0]) / 2 + e.rng.uniform(-3, 3),
                           (mid[1] + fork_end[1]) / 2 + e.rng.uniform(-3, 3)), fork_end],
                    t_end * .6, t_end + .06)
    # thick billowing dust plumes + tiny grit specks erupting along the cracks
    order = sorted(SQUARE, key=lambda c: math.hypot(c[0], c[1]))
    for cx, cy in order:
        dist = math.hypot(cx, cy)
        t_pop = .06 + (dist / 45.0) * .14
        for w_i in range(4):
            e.puff(t_pop + w_i * .04, (cx, cy), 55, out=62, up=(34, 108), life=(.52, .85), ring=4)
        e.chips(t_pop, (cx, cy, 1.5), 11, speed=120)
    e.hit = .16
    return e, 1.0, "square"


SPELLS = {f.__name__: f for f in (tak, gyeok, sujin, suryong, haeil, sumol,
                                   choyeol, eophwa, hwajin, hwaryong, pokyeom, pokyeom_back, banghwa,
                                   nakseok, sansatae, jijin, geoam, jiryong, nakjin)}
# the sprite each bakes into (assets/graphics/effects/spells): spell_<skill id in skills.json>
SKILL = {"tak": "torrent", "gyeok": "rapids", "sujin": "water_array", "suryong": "water_dragon", "haeil": "tsunami",
         "sumol": "terrain_water",
         "choyeol": "scorch", "eophwa": "blaze", "hwajin": "fire_array", "hwaryong": "fire_dragon",
         "pokyeom": "inferno", "pokyeom_back": "inferno_back", "banghwa": "terrain_fire",
         "nakseok": "rockfall", "sansatae": "landslide", "jijin": "earthquake", "geoam": "boulder",
         "jiryong": "earth_dragon", "nakjin": "terrain_earth"}


ELEMENT_SLOW = 2.0  # water, fire and earth spells bake in 2x slow motion: at real speed they were over too soon
FPS_60_SPELLS = set(SPELLS)


def run(name, slow=1.0, fps=FPS):
    return simulate(SPELLS[name], slow, fps)


def simulate(spell, slow=1.0, fps=FPS):
    """Runs a spell function's sim to its end: (frames, layout); run.hit is when its blow lands. slow plays it in
    slow motion: slow times the frames, each stepping the sim by 1/slow of a frame."""
    sim, secs, layout = spell()
    frames = []
    n = int(secs * fps * slow)
    sub = max(2, round(SUB * FPS / fps))
    for f in range(n):
        sim.fade(f / n)
        for _ in range(sub):
            sim.step(1 / (fps * sub * slow))
        frames.append(sim.render())
    run.hit = (sim.hit if sim.hit is not None else .1) * slow
    return frames, layout


def sheet_unit():
    im = Image.open(ROOT / "internal/sprite/testdata/units/light_infantry.png").convert("RGBA")
    fw, fh = im.width // 24, im.height // 8

    def frame(row):
        f = im.crop((0, row * fh, fw, (row + 1) * fh))
        return f, f.getbbox()[3]
    return frame


def crop_box(frames):
    ys, xs = [], []
    for fr in frames:
        a = np.argwhere(fr[:, :, 3] > 0)
        if len(a):
            ys += [a[:, 0].min(), a[:, 0].max()]
            xs += [a[:, 1].min(), a[:, 1].max()]
    ox, oy = ORIGIN
    x0, x1 = min(xs + [ox - 140]) - 6, max(xs + [ox + 80]) + 6
    y0, y1 = min(ys + [oy - 100]) - 6, max(ys + [oy + 40]) + 6
    return max(x0, ox - 190), max(y0, oy - 240), min(x1, ox + 200), min(y1, oy + 90)


def compose(name, frames, layout, out):
    unit_frame = sheet_unit()
    target, tfoot = unit_frame(1)
    caster, cfoot = unit_frame(4)
    cells, (cx0, cy0) = LAYOUTS[layout]
    x0, y0, x1, y1 = crop_box(frames)
    ox, oy = ORIGIN
    gif = []
    for fr in frames:
        bg = Image.new("RGBA", SIZE, (86, 118, 60, 255))
        d = ImageDraw.Draw(bg)
        for cx, cy in cells:
            px, py = ox + cx - cy, oy + (cx + cy) / 2
            d.polygon([(px, py - 16), (px + 32, py), (px, py + 16), (px - 32, py)], outline=(120, 150, 92, 255))
        csx, csy = ox + cx0 - cy0, oy + (cx0 + cy0) / 2
        bg.alpha_composite(caster, (int(csx - caster.width / 2), int(csy - cfoot)))
        bg.alpha_composite(target, (int(ox - target.width / 2), int(oy - tfoot)))
        bg.alpha_composite(Image.fromarray(fr, "RGBA"))
        bg = bg.crop((x0, y0, x1, y1))
        gif.append(bg.resize((bg.width * 3, bg.height * 3), Image.NEAREST).convert("RGB"))
    gif[0].save(out / f"{name}.gif", save_all=True, append_images=gif[1:], duration=1000 // FPS, loop=0)
    cols = 5
    fw, fh = (x1 - x0) * 2, (y1 - y0) * 2
    sheet = Image.new("RGB", (fw * cols, fh * ((len(gif) + cols - 1) // cols)), (40, 40, 40))
    for i, g in enumerate(gif):
        sheet.paste(g.resize((fw, fh), Image.NEAREST), ((i % cols) * fw, (i // cols) * fh))
    sheet.save(out / f"{name}.png")


def baked():
    """{sprite: () -> (frames, hit, trim)} for every look the game plays: this file's spells, the gas and seal
    spells picked from spellsim_gas / spellsim_seal, 혼란 and 대혼란 from spellsim_confuse with the status marks the
    game turns round the head of a unit under a status (status_mark_<status>), and 팔진도 from spellsim_formation as three pieces (the formation
    drawn on the ground under the units, and an ally and an enemy piece the game puts on each cell it reaches). trim
    drops a piece's empty lead-in, since the game starts it at the formation's hit."""
    import spellsim_confuse as confuse
    import spellsim_formation as formation
    import spellsim_gas as gas
    import spellsim_seal as seal
    import spellsim_support as support
    out = {}
    for name in SPELLS:
        fps = 60 if name in FPS_60_SPELLS else FPS
        def element(name=name, fps=fps):
            frames, _ = run(name, ELEMENT_SLOW, fps)
            return frames, run.hit, False, fps
        out["spell_" + SKILL[name]] = element
    picked = {"poison_mist": gas.dokyeon_b, "poison_fog": gas.dokmu_b, "seal_spell": seal.bongchaek_c,
              "root_spell": seal.bongswae_a, "disarm_spell": seal.bonggyeok_c}
    for skill, fn in picked.items():
        def status(fn=fn):
            frames, _ = simulate(fn, fps=60)
            return frames, run.hit, False, 60
        out["spell_" + skill] = status
    for skill, name in {"confuse": "honran_q", "great_confusion": "daehonran_q"}.items():
        def marks(name=name):
            frames, _ = confuse.run(name, fps=60)
            return frames, confuse.run.hit, False, 60
        out["spell_" + skill] = marks
    for sprite, frames in confuse.status_marks().items():
        out[sprite] = lambda frames=frames: (frames, 0, False, FPS)
    out["spell_eightfold"] = lambda: (formation.ground_frames("b", fps=60), .55, False, 60)
    for side in ("ally", "enemy"):
        out[f"spell_eightfold_{side}"] = lambda side=side: (formation.piece_frames("b", side, fps=60), 0, True, 60)
    out["spell_heal"] = lambda: (support.heal_frames(fps=60), .25, False, 60)
    out["spell_medium_supply"] = lambda: (support.medium_supply_frames(fps=60), .30, False, 60)
    out["spell_transport"] = lambda: (support.transport_frames(fps=60), .36, False, 60)
    out["spell_transport_orb"] = lambda: (support.transport_orb_frames(), 0, False, 60)
    out["spell_reinforce"] = lambda: (support.reinforce_frames(fps=60), .28, False, 60)
    out["spell_grand_reinforce"] = lambda: (support.grand_reinforce_frames(fps=60), .30, False, 60)
    out["spell_mp_heal"] = lambda: (support.mp_heal_frames(fps=60), .28, False, 60)
    out["spell_cure"] = lambda: (support.cure_frames(fps=60), .25, False, 60)
    out["spell_item_hp"] = lambda: (support.item_hp_frames(fps=60), .18, False, 60)
    out["spell_item_mp"] = lambda: (support.item_mp_frames(fps=60), .18, False, 60)
    out["spell_item_cure"] = lambda: (support.item_cure_frames(fps=60), .18, False, 60)
    out["spell_buff"] = lambda: (support.buff_frames(fps=60), .25, False, 60)
    out["spell_debuff"] = lambda: (support.debuff_frames(fps=60), .25, False, 60)
    return out


def bake(only=()):
    """Writes each look to its own sheet, assets/graphics/effects/spells/<sprite>.{png,json}: the game reads a
    sheet the first time it plays it, so a battle holds only the looks it uses. only limits it to those sprites."""
    ox, oy = ORIGIN
    out = ROOT / "assets/graphics/effects/spells"
    out.mkdir(parents=True, exist_ok=True)
    looks = baked()
    if only:
        looks = {k: v for k, v in looks.items() if k in only}
    else:
        for old in out.glob("*.*"):
            old.unlink()
    for sprite, make in looks.items():
        frames, hit, trim, fps = make()
        wrap = 4096 if len(frames) > 40 else 1024
        if trim:
            frames = frames[next(i for i, f in enumerate(frames) if f[:, :, 3].any()):]
        crops, anchors = [], []
        for f in frames:
            ys, xs = np.nonzero(f[:, :, 3])
            if len(xs):
                x0, x1 = max(xs.min(), ox - 190), min(xs.max() + 1, ox + 200)
                y0, y1 = max(ys.min(), oy - 240), min(ys.max() + 1, oy + 90)
            else:
                x0, x1, y0, y1 = ox, ox + 1, oy, oy + 1
            crops.append(f[y0:y1, x0:x1])
            anchors.append([int(ox - x0), int(oy - y0)])
        ms = [round((i + 1) * 1000 / fps) - round(i * 1000 / fps) for i in range(len(frames))]
        rects = [None] * len(crops)
        x = y = row_h = width = 0
        for i in sorted(range(len(crops)), key=lambda i: -crops[i].shape[0]):  # shelves, tallest first
            h, w = crops[i].shape[:2]
            if x + w > wrap:
                x, y, row_h = 0, y + row_h, 0
            rects[i] = [int(x), int(y), int(w), int(h)]
            x += w
            row_h = max(row_h, h)
            width = max(width, x)
        sheet = np.zeros((y + row_h, width, 4), np.uint8)
        for img, (px, py, w, h) in zip(crops, rects):
            sheet[py:py + h, px:px + w] = img
        Image.fromarray(sheet, "RGBA").save(out / f"{sprite}.png", optimize=True)
        entry = {"anchor": anchors[0], "anchors": anchors, "frames": rects, "ms": ms, "hit": round(hit, 3)}
        (out / f"{sprite}.json").write_text(json.dumps({sprite: entry}, indent=1) + "\n")
        print(f"{sprite}: {len(frames)} frames ({fps}fps), hit {hit:.2f}s, {width}x{y + row_h}")


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("names", nargs="*")
    ap.add_argument("--out", default=str(ROOT / "reports/spellsim"))
    ap.add_argument("--slow", type=float, default=1.0, help="slow motion: this many times the frames")
    ap.add_argument("--bake", action="store_true", help="write every look the game plays to assets/graphics/effects/spells/<sprite>.{png,json}, or only the sprites named")
    args = ap.parse_args()
    if args.bake:
        bake(set(args.names))
        return
    out = Path(args.out)
    out.mkdir(parents=True, exist_ok=True)
    for name in args.names or SPELLS:
        frames, layout = run(name, args.slow)
        compose(name, frames, layout, out)
        print(out / f"{name}.gif")


if __name__ == "__main__":
    main()
