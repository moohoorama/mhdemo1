#!/usr/bin/env python3
"""Generate calm, crisp pixel-hybrid + low-ember wildfire strips for battle tile fire states:
- flame_t_small.png (ember / 불씨, crit fire mark): low crisp pixel tongues + warm ember/spark bed (24x28, 48f @ 40ms)
- flame_t.png       (flame / 불길, event fire wall): taller multi-tongued pixel blaze + richer ember bed (28x36, 48f @ 40ms)

Also updates their entries in ver5/assets/graphics/index.json.
"""
import json
import math
import sys
from pathlib import Path

import numpy as np
from PIL import Image
from scipy.ndimage import gaussian_filter

TOOLS = Path(__file__).resolve().parent
ROOT = TOOLS.parent
GFX = ROOT / "assets/graphics"
sys.path.insert(0, str(TOOLS))
import spellsim as ss

WARM_DEEP = [
    (165, 36, 14),   # deep ember red
    (218, 72, 18),   # burnt orange-red
    (246, 132, 34),  # warm amber
    (255, 198, 78),  # golden yellow
    (255, 240, 168), # soft warm white-gold
]

PIXEL_PAL = [
    (186, 48, 22),   # crimson outer
    (234, 102, 28),  # warm orange
    (252, 178, 64),  # bright gold
    (255, 236, 152), # soft yellow core
]


class CalmFire(ss.Fire):
    """Fire particle simulation with gentler buoyancy & sway speed for calmer ground flames."""

    def __init__(self, seed, buoy_scale=0.38, sway_scale=0.30, sway_freq=0.40):
        super().__init__(seed)
        self.buoy_scale = buoy_scale
        self.sway_scale = sway_scale
        self.sway_freq = sway_freq

    def step(self, dt):
        self.t += dt
        live = (self.born <= self.t) & ~self.dead
        held = self.steer(dt)
        free = np.flatnonzero(live & ~held)
        if not len(free):
            return
        self.age[free] += np.where(self.heavy[free], 0, dt)
        p, ht = self.p[free], self.heat()[free]
        t = self.t * self.sway_freq
        sway = np.column_stack([
            np.sin(p[:, 1] * .11 + p[:, 2] * .07 + t * 7.1) + np.sin(p[:, 2] * .19 - t * 5.3),
            np.sin(p[:, 0] * .13 - p[:, 2] * .09 + t * 6.3) + np.sin(p[:, 2] * .17 + t * 4.7),
            np.zeros(len(p)),
        ]) * (ss.SWAY * self.sway_scale) * ht[:, None] * dt
        hv, em = self.heavy[free], self.ember[free]
        rise = np.where(hv, -ss.G, np.where(em, -ss.G * .25, ss.BUOY * self.buoy_scale * ht)) * dt
        self.v[free, 2] += rise
        self.v[free] += np.where((hv | em)[:, None], 0, sway)
        self.v[free] *= np.exp(-np.where(hv, 0, self.drag[free]) * dt)[:, None]
        self.p[free] += self.v[free] * dt
        low = self.p[free, 2] < 0
        self.p[free[low], 2] = 0
        self.v[free[low & ~hv], 2] = np.abs(self.v[free[low & ~hv], 2]) * .2
        self.dead |= self.age > self.life


def render_crisp_bed(
    p, v, heat, ember, heavy,
    *,
    glow_alpha=0.12,
    glow_sigma=(2.2, 3.8),
    halo_alpha=0.07,
    halo_sigma=1.5,
    body_sigma=1.05,
    body_alpha=0.68,
    body_thresh=0.045,
    body_gain=1.40,
    core_boost=0.16,
    spark_alpha=0.80,
):
    w, h = ss.SIZE
    img = np.zeros((h, w, 4), np.uint8)
    if not len(p):
        return img
    stops = np.array(WARM_DEEP, np.float32)

    # 1. Warm ground glow
    if glow_alpha > 0:
        lowp = p[(p[:, 2] < 24) & ~ember]
        if len(lowp):
            gx, gy = ss.screen(lowp * (1, 1, 0))
            ok = (gx >= 0) & (gx < w) & (gy >= 0) & (gy < h)
            if ok.any():
                glow = np.zeros((h, w), np.float32)
                np.add.at(glow, (gy[ok].astype(int), gx[ok].astype(int)), 1.0)
                glow = gaussian_filter(glow, glow_sigma)
                ga = np.clip(glow * 0.40, 0.0, glow_alpha)
                rgb = np.zeros((h, w, 3), np.float32)
                rgb[:, :] = (235.0, 108.0, 26.0)
                ss.over_blend(img, rgb, ga)

    # 2. Restrained wisp bed + tight outer halo
    hot = (heat > .16) & ~ember
    if hot.any():
        hp, hh, hv = p[hot], heat[hot], v[hot]
        pts = np.vstack([hp] + [hp - hv * .010 * k for k in (1, 2)])
        hts = np.concatenate([hh * (1.0 - 0.16 * k) for k in range(3)])
        sx, sy = ss.screen(pts)
        ok = (sx >= 0) & (sx < w) & (sy >= 0) & (sy < h)
        if ok.any():
            mass = np.zeros((h, w), np.float32)
            temp = np.zeros((h, w), np.float32)
            iy, ix = sy[ok].astype(int), sx[ok].astype(int)
            np.add.at(mass, (iy, ix), hts[ok])
            np.add.at(temp, (iy, ix), hts[ok] * hts[ok])

            if halo_alpha > 0:
                halo = gaussian_filter(mass, halo_sigma)
                ha = np.clip(halo * 0.42, 0.0, halo_alpha)
                halo_rgb = np.zeros((h, w, 3), np.float32)
                halo_rgb[:, :] = (240.0, 92.0, 20.0)
                ss.over_blend(img, halo_rgb, ha)

            cmass = gaussian_filter(mass, body_sigma)
            ctemp = gaussian_filter(temp, body_sigma)
            tt = np.clip(ctemp / np.maximum(cmass, 1e-5), 0.0, 1.0)
            eff = np.clip(tt * 0.72 + np.clip(cmass * core_boost, 0.0, 0.35), 0.0, 1.0)
            pos = eff * (len(stops) - 1)
            i0 = np.clip(np.floor(pos).astype(int), 0, len(stops) - 2)
            frac = (pos - i0)[:, :, None]
            rgb = stops[i0] * (1.0 - frac) + stops[i0 + 1] * frac
            fa = np.clip((cmass - body_thresh) * body_gain, 0.0, body_alpha)
            ss.over_blend(img, rgb, fa)

    # 3. Gentle rising sparks
    if ember.any() and spark_alpha > 0:
        ep, ev, eh = p[ember], v[ember], heat[ember]
        hx, hy = ss.screen(ep)
        tx, ty = ss.screen(ep - ev * .018)
        sa = np.zeros((h, w), np.float32)
        sh = np.zeros((h, w), np.float32)
        for ax, ay, bx, by, ht in zip(hx, hy, tx, ty, eh):
            if ht < .15:
                continue
            ln = max(1.0, math.hypot(bx - ax, by - ay))
            n = int(min(3, ln)) + 1
            for j in range(n):
                frac = j / max(1, n - 1)
                x, y = int(round(ax + (bx - ax) * j / ln)), int(round(ay + (by - ay) * j / ln))
                if 0 <= x < w and 0 <= y < h:
                    al = min(spark_alpha, ht * spark_alpha * 1.2) * (1.0 - frac * 0.7)
                    if al > sa[y, x]:
                        sa[y, x] = al
                        sh[y, x] = ht * (1.0 - frac * 0.4)
        if (sa > 0).any():
            comb = np.maximum(sa, gaussian_filter(sa, 0.7) * 0.35)
            pos = np.clip(sh, 0.0, 1.0) * (len(stops) - 1)
            i0 = np.clip(np.floor(pos).astype(int), 0, len(stops) - 2)
            frac = (pos - i0)[:, :, None]
            rgb = stops[i0] * (1.0 - frac) + stops[i0 + 1] * frac
            ss.over_blend(img, rgb, comb)

    return img


def sim_looping_bed(
    *,
    w, h, n_frames, overlap, ms,
    radius, up, spread, life, rate, emit_every, ember_rate, seed,
    buoy_scale=0.36, sway_scale=0.30, sway_freq=0.40, drag=3.4,
    render_kw=None,
):
    render_kw = render_kw or {}
    fps = 1000.0 / ms
    sub = 2
    dt = 1.0 / (fps * sub)
    warmup = 45
    total = warmup + n_frames + overlap
    dur = total / fps

    sim = CalmFire(seed, buoy_scale=buoy_scale, sway_scale=sway_scale, sway_freq=sway_freq)
    t = 0.0
    step_emit = emit_every / fps
    while t < dur + 0.2:
        ox = sim.rng.normal(0, radius * 0.28)
        oy = sim.rng.normal(0, radius * 0.28)
        sim.burst(t, (ox, oy), radius, rate, up=up, spread=spread, life=life, drag=drag)
        if sim.rng.random() < ember_rate:
            sim.embers(t, (ox, oy), 1, speed=up[1] * 0.75, radius=radius * 0.7, h=(2, 7), life=(.30, .55))
        t += step_emit

    ox, oy = ss.ORIGIN
    pad_bottom = 4
    x0, x1 = ox - w // 2, ox + (w - w // 2)
    y0, y1 = oy - (h - pad_bottom), oy + pad_bottom

    raw = []
    for f in range(total):
        for _ in range(sub):
            sim.step(dt)
        if f >= warmup:
            on = (sim.born <= sim.t) & ~sim.dead
            fr = render_crisp_bed(
                sim.p[on], sim.v[on], sim.heat()[on], sim.ember[on], sim.heavy[on],
                **render_kw,
            )
            raw.append(fr[y0:y1, x0:x1].astype(np.float32))

    loop = []
    for i in range(n_frames):
        if i < overlap:
            k = (i + 1) / (overlap + 1)
            a = raw[n_frames + i]
            b = raw[i]
            pa_a = a[:, :, 3:4] / 255.0
            pa_b = b[:, :, 3:4] / 255.0
            pm = a[:, :, :3] * pa_a * (1.0 - k) + b[:, :, :3] * pa_b * k
            al = pa_a * (1.0 - k) + pa_b * k
            rgb = pm / np.maximum(al, 1e-5)
            out = np.zeros_like(a)
            out[:, :, :3] = np.clip(rgb, 0, 255)
            out[:, :, 3:4] = np.clip(al * 255.0, 0, 255)
            loop.append(out.astype(np.uint8))
        else:
            loop.append(raw[i].astype(np.uint8))

    yy, xx = np.mgrid[0:h, 0:w].astype(np.float32)
    edge = np.minimum(np.minimum(xx, w - 1 - xx), np.minimum(yy, h - 1 - yy))
    mask = np.clip(edge / 2.5, 0.0, 1.0)

    strip = np.zeros((h, w * n_frames, 4), np.uint8)
    for i, fr in enumerate(loop):
        fr[:, :, 3] = np.clip(fr[:, :, 3].astype(np.float32) * mask, 0, 255).astype(np.uint8)
        strip[:, i * w:(i + 1) * w] = fr
    return strip, [w // 2, h - pad_bottom]


def gen_pixel_tongues(w, h, n_frames, *, height_px, width_px, n_tongues, seed):
    """Mathematically seamless procedural pixel-art flame tongues with subtle warm ground glow."""
    rng = np.random.default_rng(seed)
    pad_bottom = 4
    cx = w / 2.0
    base_y = h - pad_bottom - 0.5

    tongues = []
    for i in range(n_tongues):
        if i == 0:
            ox, th, tw, ph, amp = 0.0, height_px, width_px, rng.uniform(0, 2 * math.pi), 1.6
        else:
            side = -1 if i % 2 == 1 else 1
            spread_k = 0.48 if i <= 2 else 0.78
            ox = side * width_px * rng.uniform(spread_k * 0.85, spread_k * 1.15)
            th = height_px * rng.uniform(0.50, 0.74)
            tw = width_px * rng.uniform(0.52, 0.70)
            ph = rng.uniform(0, 2 * math.pi)
            amp = 1.25
        tongues.append((ox, th, tw, ph, amp))

    yy, xx = np.mgrid[0:h, 0:w].astype(np.float32)
    pal = np.array(PIXEL_PAL, np.float32)
    strip = np.zeros((h, w * n_frames, 4), np.uint8)

    for fi in range(n_frames):
        theta = 2.0 * math.pi * fi / n_frames
        img = np.zeros((h, w, 4), np.uint8)

        # Subtle warm base glow
        dx_g = (xx - cx) / (width_px * 1.45)
        dy_g = (yy - (base_y - 1.0)) / (width_px * 0.65)
        g_pulse = 0.88 + 0.12 * math.sin(theta + 0.7)
        ga = np.clip(np.exp(-(dx_g * dx_g + dy_g * dy_g) * 1.6) * 0.22 * g_pulse, 0.0, 0.24)
        glow_rgb = np.zeros((h, w, 3), np.float32)
        glow_rgb[:, :] = (238.0, 102.0, 24.0)
        ss.over_blend(img, glow_rgb, ga)

        field = np.zeros((h, w), np.float32)
        for ox, th, tw, ph, amp in tongues:
            h_var = th * (0.90 + 0.10 * math.sin(theta + ph) + 0.05 * math.sin(2 * theta + ph * 1.7))
            u = (base_y - yy) / max(h_var, 1.0)
            in_y = (u >= -0.15) & (u <= 1.08)
            u_c = np.clip(u, 0.0, 1.0)
            sway = (amp * np.sin(theta + ph - u_c * 2.4) + 0.45 * amp * np.sin(2 * theta + ph * 0.8 - u_c * 3.8)) * (u_c ** 1.25)
            half_w = tw * np.where(
                u < 0,
                np.sqrt(np.clip(1.0 - (u / 0.22) ** 2, 0.0, 1.0)),
                (1.0 - u_c) ** 0.68 * (0.88 + 0.25 * np.sin(u_c * math.pi)),
            )
            dist_x = np.abs(xx - (cx + ox + sway))
            val = np.where(in_y & (half_w > 0.25), 1.0 - (dist_x / np.maximum(half_w, 0.25)) ** 1.7, 0.0)
            heat = np.clip(val * (1.05 - 0.55 * u_c), 0.0, 1.0)
            field = np.maximum(field, heat)

        tone = np.full((h, w), -1, np.int32)
        tone[field > 0.14] = 0
        tone[field > 0.34] = 1
        tone[field > 0.58] = 2
        tone[field > 0.78] = 3

        fg = tone >= 0
        if fg.any():
            rgb = np.zeros((h, w, 3), np.float32)
            rgb[fg] = pal[tone[fg]]
            fa = np.where(tone == 0, 0.82, np.where(fg, 0.94, 0.0)).astype(np.float32)
            ss.over_blend(img, rgb, fa)

        strip[:, fi * w:(fi + 1) * w] = img
    return strip


def gen_combo_strip(sp):
    """Composite crisp low pixel-art tongues (2-frame hold) over smooth calm ember/wisp bed."""
    w, h, n_frames = sp["w"], sp["h"], sp["n_frames"]
    bed, pivot = sim_looping_bed(
        w=w, h=h, n_frames=n_frames, overlap=sp["overlap"], ms=sp["ms"],
        radius=sp["radius"], up=sp["up"], spread=sp["spread"], life=sp["life"],
        rate=sp["rate"], emit_every=sp["emit_every"], ember_rate=sp["ember_rate"], seed=sp["seed"],
        buoy_scale=sp["buoy_scale"], sway_scale=sp["sway_scale"], sway_freq=sp["sway_freq"], drag=sp["drag"],
        render_kw=sp["render_kw"],
    )
    pix = gen_pixel_tongues(
        w, h, n_frames // 2,
        height_px=sp["height_px"], width_px=sp["width_px"],
        n_tongues=sp["n_tongues"], seed=sp["seed"] + 7,
    )
    pix_alpha = sp["pix_alpha"]
    out = np.zeros_like(bed)
    for fi in range(n_frames):
        bg = bed[:, fi * w:(fi + 1) * w].copy()
        pf = pix[:, (fi // 2) * w:(fi // 2 + 1) * w]
        fa = (pf[:, :, 3].astype(np.float32) / 255.0) * pix_alpha
        ss.over_blend(bg, pf[:, :, :3].astype(np.float32), fa)
        out[:, fi * w:(fi + 1) * w] = bg
    return out, pivot


def main():
    specs = {
        # ember (불씨 / 치명타 바닥 불): 안 4의 큰불 규격
        "flame_t_small": dict(
            w=24, h=28, n_frames=48, overlap=12, ms=40,
            height_px=11.5, width_px=4.2, n_tongues=3, pix_alpha=0.88,
            radius=3.8, up=(14, 38), spread=13, life=(.38, .72), rate=3, emit_every=1.5, ember_rate=0.14, seed=951,
            buoy_scale=0.36, sway_scale=0.30, sway_freq=0.40, drag=3.4,
            render_kw=dict(
                glow_alpha=0.12, glow_sigma=(2.2, 3.8),
                halo_alpha=0.07, halo_sigma=1.5,
                body_sigma=1.05, body_alpha=0.68, body_thresh=0.045, body_gain=1.40, core_boost=0.16,
                spark_alpha=0.80,
            ),
        ),
        # flame (불길 / 영천전투 화공 등 대형 불길): 안 4 큰불보다 한 단계 더 큰 불
        "flame_t": dict(
            w=28, h=36, n_frames=48, overlap=12, ms=40,
            height_px=17.0, width_px=5.3, n_tongues=4, pix_alpha=0.90,
            radius=4.6, up=(18, 48), spread=15, life=(.40, .78), rate=4, emit_every=1.35, ember_rate=0.18, seed=961,
            buoy_scale=0.38, sway_scale=0.32, sway_freq=0.40, drag=3.3,
            render_kw=dict(
                glow_alpha=0.15, glow_sigma=(2.5, 4.4),
                halo_alpha=0.09, halo_sigma=1.7,
                body_sigma=1.10, body_alpha=0.72, body_thresh=0.045, body_gain=1.45, core_boost=0.18,
                spark_alpha=0.85,
            ),
        ),
    }
    idx_path = GFX / "index.json"
    idx = json.loads(idx_path.read_text())
    for name, sp in specs.items():
        strip, pivot = gen_combo_strip(sp)
        out = GFX / "effects" / f"{name}.png"
        Image.fromarray(strip, "RGBA").save(out, optimize=True)
        idx["anims"][name] = {
            "image": f"effects/{name}.png",
            "rect": [0, 0, sp["w"], sp["h"]],
            "frames": sp["n_frames"],
            "ms": sp["ms"],
            "pivot": pivot,
        }
        print(f"{name}: {sp['w']}x{sp['h']} x {sp['n_frames']}f @ {sp['ms']}ms pivot={pivot} ({out.stat().st_size} bytes)")
    idx_path.write_text(json.dumps(idx, ensure_ascii=False, indent=1) + "\n")


if __name__ == "__main__":
    main()
