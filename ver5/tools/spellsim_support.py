#!/usr/bin/env python3
"""60fps alpha-blended support & item visual effects:
- spell_heal:            소보급/응급처치 (66f) — emerald twin spiral + ground ring + sparkles
- spell_medium_supply:   대보급 (78f) — warm golden-emerald heavenly light beam + double ground ring
- spell_transport:       수송 (72f) — incoming golden-emerald comet from caster side + warm burst
- spell_reinforce:       원군 (84f, cross) — cross-shaped emerald-gold healing wave + rising light
- spell_grand_reinforce: 대원군 (90f, 3x3) — 3x3 square emerald-gold concentric healing wave + light
- spell_mp_heal:         헌책/간언/명상 (66f) — converging sapphire-cyan motes + calm blue ripple
- spell_cure:            각성/대각성 (66f) — white-gold purification ring sweeping upward + shards
- spell_item_hp:         콩/보리/쌀 (42f) — light cheerful golden-green vitality droplets + warm pulse
- spell_item_mp:         술/특급주/빼갈 (42f) — refreshing jade-cyan fizzy bubbles + shimmer
- spell_item_cure:       만능약 (42f) — crisp silver-mint cleansing pop ring + star glints
- spell_buff:            강화 (72f) — white-silver ascending rings/beams/chevrons (tinted per stat)
- spell_debuff:          약화 (66f) — white-silver sinking rings/streaks/chevrons (tinted per stat)
"""
import math

import numpy as np
from scipy.ndimage import gaussian_filter

import spellsim as S
from spellsim import CROSS, ORIGIN, SIZE, SQUARE


def iso_ring(buf, cx, cy, rx, ry, val):
    """Draw a smooth 1px isometric ellipse into float accumulator buf."""
    h, w = buf.shape
    steps = max(32, int(max(rx, ry) * 6))
    ang = np.linspace(0, 2 * math.pi, steps, endpoint=False)
    px = np.round(cx + np.cos(ang) * rx).astype(int)
    py = np.round(cy + np.sin(ang) * ry).astype(int)
    ok = (px >= 0) & (px < w) & (py >= 0) & (py < h)
    np.maximum.at(buf, (py[ok], px[ok]), val)


def draw_spark(buf, cx, cy, r, val):
    """Draw a tiny 4-point star glint into float accumulator buf."""
    h, w = buf.shape
    ix, iy = int(round(cx)), int(round(cy))
    if not (1 <= ix < w - 1 and 1 <= iy < h - 1):
        return
    buf[iy, ix] = max(buf[iy, ix], val)
    for d in range(1, r + 1):
        v = val * (1.0 - d / (r + 1.2))
        if ix - d >= 0:
            buf[iy, ix - d] = max(buf[iy, ix - d], v)
        if ix + d < w:
            buf[iy, ix + d] = max(buf[iy, ix + d], v)
        if iy - d >= 0:
            buf[iy - d, ix] = max(buf[iy - d, ix], v)
        if iy + d < h:
            buf[iy + d, ix] = max(buf[iy + d, ix], v)


def draw_circle(buf, cx, cy, r, val):
    """Draw a soft filled circle/droplet into float accumulator buf."""
    h, w = buf.shape
    x0, x1 = max(0, int(cx - r - 1)), min(w, int(cx + r + 2))
    y0, y1 = max(0, int(cy - r - 1)), min(h, int(cy + r + 2))
    if x0 >= x1 or y0 >= y1:
        return
    yy, xx = np.mgrid[y0:y1, x0:x1].astype(np.float32)
    dist = np.hypot(xx - cx, yy - cy)
    v = np.clip(1.0 - dist / max(r, 0.5), 0.0, 1.0) * val
    buf[y0:y1, x0:x1] = np.maximum(buf[y0:y1, x0:x1], v)


def heal_frames(fps=60):
    """66 frames @ 60fps (1.1s): luminous emerald-jade healing spiral, ground blossom & sparkles."""
    secs = 1.1
    n = int(round(secs * fps))
    w, h = SIZE
    ox, oy = ORIGIN
    rng = np.random.default_rng(701)
    motes = [(rng.uniform(-16, 16), rng.uniform(-6, 6), rng.uniform(.04, .52),
              rng.uniform(34, 58), rng.uniform(.42, .72), int(rng.choice([1, 2, 2]))) for _ in range(28)]
    frames = []
    for f in range(n):
        t = f / fps
        u = t / secs
        img = np.zeros((h, w, 4), np.uint8)
        env = math.sin(min(1.0, u * 4.5) * math.pi * 0.5) * (1.0 - max(0.0, (u - 0.55) / 0.45) ** 1.4)

        glow_a = np.zeros((h, w), np.float32)
        yy, xx = np.mgrid[oy - 62:oy + 16, ox - 32:ox + 32].astype(np.float32)
        gx = (xx - ox) / 14.0
        gy = (yy - (oy - 22.0)) / 24.0
        glow_a[oy - 62:oy + 16, ox - 32:ox + 32] = np.exp(-(gx * gx + gy * gy)) * 0.42 * env
        aura_rgb = np.zeros((h, w, 3), np.float32)
        aura_rgb[:, :] = (92.0, 238.0, 152.0)
        S.over_blend(img, aura_rgb, glow_a)

        ring_a = np.zeros((h, w), np.float32)
        for delay in (0.0, 0.22):
            k = (t - delay) / 0.72
            if 0.0 < k < 1.0:
                rad = 5.0 + 17.0 * (1.0 - (1.0 - k) ** 2.0)
                ra = math.sin(min(1.0, k * 4.0) * math.pi * 0.5) * (1.0 - k) ** 1.2 * 0.88
                iso_ring(ring_a, ox, oy, rad, rad * 0.5, ra)
        if (ring_a > 0).any():
            soft = gaussian_filter(ring_a, 1.1) * 0.65
            comb = np.maximum(ring_a, soft)
            wh = np.clip(ring_a * 1.1, 0.0, 1.0)
            rgb = np.zeros((h, w, 3), np.float32)
            rgb[:, :, 0] = 86.0 * (1 - wh) + 230.0 * wh
            rgb[:, :, 1] = 236.0 * (1 - wh) + 255.0 * wh
            rgb[:, :, 2] = 148.0 * (1 - wh) + 235.0 * wh
            S.over_blend(img, rgb, comb)

        rib_a = np.zeros((h, w), np.float32)
        rib_w = np.zeros((h, w), np.float32)
        for arm in (0.0, math.pi):
            for s_i in range(42):
                trail_t = t - s_i * 0.008
                if trail_t < 0.0 or trail_t > 0.92:
                    continue
                k = trail_t / 0.92
                ang = arm + k * math.pi * 3.4
                rad = 15.0 * (1.0 - k * 0.35)
                px = ox + math.cos(ang) * rad
                py = oy - 50.0 * k + math.sin(ang) * rad * 0.42
                al = (1.0 - s_i / 42.0) * math.sin(k * math.pi) * 0.92
                ix, iy = int(round(px)), int(round(py))
                if 0 <= ix < w and 0 <= iy < h and al > rib_a[iy, ix]:
                    rib_a[iy, ix] = al
                    rib_w[iy, ix] = max(0.0, 1.0 - s_i / 18.0)
        if (rib_a > 0).any():
            halo = gaussian_filter(rib_a, 1.5) * 0.65
            comb = np.clip(np.maximum(rib_a, halo), 0.0, 0.92)
            wh = gaussian_filter(rib_w, 0.9)
            rgb = np.zeros((h, w, 3), np.float32)
            rgb[:, :, 0] = 104.0 * (1 - wh) + 245.0 * wh
            rgb[:, :, 1] = 244.0 * (1 - wh) + 255.0 * wh
            rgb[:, :, 2] = 160.0 * (1 - wh) + 238.0 * wh
            S.over_blend(img, rgb, comb)

        sp_a = np.zeros((h, w), np.float32)
        for mx, my, t0, rise, life, sz in motes:
            age = t - t0
            if age <= 0.0 or age >= life:
                continue
            k = age / life
            px = ox + mx + math.sin(k * 6.0 + mx) * 2.2
            py = oy + my - rise * (k ** 0.85)
            al = math.sin(k * math.pi) * 0.95
            draw_spark(sp_a, px, py, sz, al)
        if (sp_a > 0).any():
            sp_g = gaussian_filter(sp_a, 0.8) * 0.55
            comb = np.clip(np.maximum(sp_a, sp_g), 0.0, 0.95)
            rgb = np.zeros((h, w, 3), np.float32)
            rgb[:, :] = (238.0, 255.0, 232.0)
            S.over_blend(img, rgb, comb)
        frames.append(img)
    return frames


def medium_supply_frames(fps=60):
    """대보급 (78f @ 60fps = 1.3s): warm golden-emerald heavenly beam descending from above,
    blooming into double concentric ground rings and rich rising golden-jade light motes."""
    secs = 1.3
    n = int(round(secs * fps))
    w, h = SIZE
    ox, oy = ORIGIN
    rng = np.random.default_rng(711)
    motes = [(rng.uniform(-22, 22), rng.uniform(-8, 8), rng.uniform(.10, .68),
              rng.uniform(44, 82), rng.uniform(.45, .75), int(rng.choice([1, 2, 3]))) for _ in range(42)]
    yy, xx = np.mgrid[0:h, 0:w].astype(np.float32)
    frames = []
    for f in range(n):
        t = f / fps
        u = t / secs
        img = np.zeros((h, w, 4), np.uint8)

        # 1. Descending heavenly beam (soft golden-emerald pillar)
        beam_in = min(1.0, t / 0.24)
        beam_env = math.sin(min(1.0, u * 4.5) * math.pi * 0.5) * (1.0 - max(0.0, (u - 0.52) / 0.48) ** 1.4)
        if beam_env > 0.02:
            top_y = oy - 125.0
            bot_y = top_y + (oy + 4.0 - top_y) * (1.0 - (1.0 - beam_in) ** 2.2)
            # slightly wider at ground, narrower up high
            width_x = 13.0 + 7.0 * np.clip((yy - top_y) / max(oy - top_y, 1.0), 0.0, 1.0)
            horiz = np.exp(-((xx - ox) / width_x) ** 2 * 1.6)
            vert = np.clip((yy - top_y) / 36.0, 0.0, 1.0) * np.clip((bot_y - yy) / 10.0, 0.0, 1.0)
            # shimmer stripes inside the beam
            shimmer = 0.85 + 0.15 * np.sin((xx - ox) * 0.45 + t * 9.0)
            ba = np.clip(horiz * vert * shimmer * 0.62 * beam_env, 0.0, 0.72)
            core = np.exp(-((xx - ox) / 5.5) ** 2) * vert * beam_env
            rgb = np.zeros((h, w, 3), np.float32)
            wh = np.clip(core * 0.95, 0.0, 1.0)
            rgb[:, :, 0] = 135.0 * (1 - wh) + 255.0 * wh
            rgb[:, :, 1] = 242.0 * (1 - wh) + 255.0 * wh
            rgb[:, :, 2] = 140.0 * (1 - wh) + 215.0 * wh
            S.over_blend(img, rgb, np.maximum(ba, core * 0.55))

        # 2. Double concentric golden-emerald ground rings blooming once beam touches down
        ring_a = np.zeros((h, w), np.float32)
        for delay, r_max in ((0.14, 26.0), (0.30, 21.0), (0.46, 16.0)):
            k = (t - delay) / 0.76
            if 0.0 < k < 1.0:
                rad = 5.0 + r_max * (1.0 - (1.0 - k) ** 2.0)
                al = math.sin(min(1.0, k * 4.5) * math.pi * 0.5) * (1.0 - k) ** 1.2 * 0.90
                iso_ring(ring_a, ox, oy, rad, rad * 0.5, al)
        if (ring_a > 0).any():
            soft = gaussian_filter(ring_a, 1.3) * 0.68
            wh = np.clip(ring_a * 1.1, 0.0, 1.0)
            rgb = np.zeros((h, w, 3), np.float32)
            rgb[:, :, 0] = 165.0 * (1 - wh) + 255.0 * wh
            rgb[:, :, 1] = 246.0 * (1 - wh) + 252.0 * wh
            rgb[:, :, 2] = 128.0 * (1 - wh) + 204.0 * wh
            S.over_blend(img, rgb, np.clip(np.maximum(ring_a, soft), 0.0, 0.94))

        # 3. Abundant rising golden-emerald sparkles
        sp_a = np.zeros((h, w), np.float32)
        for mx, my, t0, rise, life, sz in motes:
            age = t - t0
            if age <= 0.0 or age >= life:
                continue
            k = age / life
            px = ox + mx + math.sin(k * 5.5 + mx) * 3.0
            py = oy + my - rise * (k ** 0.85)
            al = math.sin(k * math.pi) * 0.95
            draw_spark(sp_a, px, py, sz, al)
        if (sp_a > 0).any():
            glow = gaussian_filter(sp_a, 0.9) * 0.58
            rgb = np.zeros((h, w, 3), np.float32)
            rgb[:, :] = (248.0, 255.0, 214.0)
            S.over_blend(img, rgb, np.clip(np.maximum(sp_a, glow), 0.0, 0.96))

        frames.append(img)
    return frames


def transport_frames(fps=60):
    """수송 착탄 파동 (54f @ 60fps = 0.9s): plays at the target the moment the dynamic comet
    from the caster arrives — warm arrival flash, double golden-emerald rings & rising sparkles."""
    secs = 0.9
    n = int(round(secs * fps))
    w, h = SIZE
    ox, oy = ORIGIN
    rng = np.random.default_rng(712)
    motes = [(rng.uniform(-18, 18), rng.uniform(-7, 7), rng.uniform(0.0, .28),
              rng.uniform(32, 58), rng.uniform(.38, .66), int(rng.choice([1, 2, 2]))) for _ in range(34)]
    frames = []
    for f in range(n):
        t = f / fps
        u = t / secs
        img = np.zeros((h, w, 4), np.uint8)

        # 1. Warm arrival bloom flash
        fl = math.exp(-(t / 0.14) ** 2)
        if fl > 0.03:
            fl_a = np.zeros((h, w), np.float32)
            draw_circle(fl_a, ox, oy - 16, 18.0 * (0.65 + 0.55 * u), fl * 0.88)
            fl_a = gaussian_filter(fl_a, 3.0)
            rgb = np.zeros((h, w, 3), np.float32)
            rgb[:, :] = (242.0, 255.0, 208.0)
            S.over_blend(img, rgb, np.clip(fl_a, 0.0, 0.88))

        # 2. Double expanding golden-emerald healing rings
        ring_a = np.zeros((h, w), np.float32)
        for delay, r_max in ((0.0, 24.0), (0.14, 18.0)):
            k = (t - delay) / 0.65
            if 0.0 < k < 1.0:
                rad = 4.0 + r_max * (1.0 - (1.0 - k) ** 2.0)
                al = math.sin(min(1.0, k * 5.0) * math.pi * 0.5) * (1.0 - k) ** 1.2 * 0.92
                iso_ring(ring_a, ox, oy, rad, rad * 0.5, al)
        if (ring_a > 0).any():
            soft = gaussian_filter(ring_a, 1.2) * 0.65
            wh = np.clip(ring_a * 1.1, 0.0, 1.0)
            rgb = np.zeros((h, w, 3), np.float32)
            rgb[:, :, 0] = 112.0 * (1 - wh) + 248.0 * wh
            rgb[:, :, 1] = 244.0 * (1 - wh) + 255.0 * wh
            rgb[:, :, 2] = 146.0 * (1 - wh) + 220.0 * wh
            S.over_blend(img, rgb, np.clip(np.maximum(ring_a, soft), 0.0, 0.94))

        # 3. Rising golden-emerald sparkles
        sp_a = np.zeros((h, w), np.float32)
        for mx, my, t0, rise, life, sz in motes:
            age = t - t0
            if age <= 0.0 or age >= life:
                continue
            k = age / life
            px = ox + mx + math.sin(k * 6.0 + mx) * 2.5
            py = oy + my - rise * (k ** 0.85)
            draw_spark(sp_a, px, py, sz, math.sin(k * math.pi) * 0.95)
        if (sp_a > 0).any():
            glow = gaussian_filter(sp_a, 0.85) * 0.55
            rgb = np.zeros((h, w, 3), np.float32)
            rgb[:, :] = (242.0, 255.0, 218.0)
            S.over_blend(img, rgb, np.clip(np.maximum(sp_a, glow), 0.0, 0.96))

        frames.append(img)
    return frames


def area_heal_frames(cells, secs, seed, fps=60):
    """Area healing wave (원군 cross / 대원군 3x3): concentric emerald-gold wave sweeps across
    all cells while soft vertical healing glow & sparkling motes rise from every cell."""
    n = int(round(secs * fps))
    w, h = SIZE
    ox, oy = ORIGIN
    rng = np.random.default_rng(seed)
    max_r = max(math.hypot(cx, cy) for cx, cy in cells) + 18.0
    motes = []
    for cx, cy in cells:
        dist = math.hypot(cx, cy)
        t_cell = 0.08 + (dist / max_r) * 0.34
        for _ in range(10):
            motes.append((cx + rng.uniform(-11, 11), cy + rng.uniform(-11, 11),
                          t_cell + rng.uniform(0.0, .32), rng.uniform(34, 62),
                          rng.uniform(.42, .70), int(rng.choice([1, 2, 2]))))
    frames = []
    for f in range(n):
        t = f / fps
        u = t / secs
        img = np.zeros((h, w, 4), np.uint8)

        # 1. Expanding concentric emerald-gold wave across the area
        ring_a = np.zeros((h, w), np.float32)
        for delay in (0.0, 0.22):
            k = (t - delay) / 0.82
            if 0.0 < k < 1.0:
                rad = 8.0 + (max_r * 1.45) * (1.0 - (1.0 - k) ** 1.9)
                al = math.sin(min(1.0, k * 4.5) * math.pi * 0.5) * (1.0 - k) ** 1.25 * 0.88
                iso_ring(ring_a, ox, oy, rad, rad * 0.5, al)
        # per-cell ground rings blooming as the wave reaches each cell
        for cx, cy in cells:
            dist = math.hypot(cx, cy)
            t_cell = 0.06 + (dist / max_r) * 0.32
            k = (t - t_cell) / 0.72
            if 0.0 < k < 1.0:
                sx, sy = ox + cx - cy, oy + (cx + cy) * 0.5
                rad = 4.0 + 16.0 * (1.0 - (1.0 - k) ** 2.0)
                al = math.sin(min(1.0, k * 4.5) * math.pi * 0.5) * (1.0 - k) ** 1.2 * 0.78
                iso_ring(ring_a, sx, sy, rad, rad * 0.5, al)
        if (ring_a > 0).any():
            soft = gaussian_filter(ring_a, 1.5) * 0.65
            wh = np.clip(ring_a * 1.1, 0.0, 1.0)
            rgb = np.zeros((h, w, 3), np.float32)
            rgb[:, :, 0] = 104.0 * (1 - wh) + 245.0 * wh
            rgb[:, :, 1] = 242.0 * (1 - wh) + 255.0 * wh
            rgb[:, :, 2] = 148.0 * (1 - wh) + 216.0 * wh
            S.over_blend(img, rgb, np.clip(np.maximum(ring_a, soft), 0.0, 0.90))

        # 2. Soft per-cell vertical healing shimmer columns
        col_a = np.zeros((h, w), np.float32)
        for cx, cy in cells:
            dist = math.hypot(cx, cy)
            t_cell = 0.08 + (dist / max_r) * 0.32
            k = (t - t_cell) / 0.82
            if 0.0 < k < 1.0:
                sx, sy = int(round(ox + cx - cy)), int(round(oy + (cx + cy) * 0.5))
                env = math.sin(min(1.0, k * 3.5) * math.pi * 0.5) * (1.0 - max(0.0, (k - 0.45) / 0.55) ** 1.4)
                y0, y1 = max(0, sy - 54), min(h, sy + 10)
                x0, x1 = max(0, sx - 18), min(w, sx + 18)
                yy, xx = np.mgrid[y0:y1, x0:x1].astype(np.float32)
                gx = (xx - sx) / 9.5
                gy = (yy - (sy - 18.0)) / 20.0
                col_a[y0:y1, x0:x1] = np.maximum(col_a[y0:y1, x0:x1], np.exp(-(gx * gx + gy * gy)) * 0.36 * env)
        if (col_a > 0).any():
            rgb = np.zeros((h, w, 3), np.float32)
            rgb[:, :] = (118.0, 246.0, 158.0)
            S.over_blend(img, rgb, col_a)

        # 3. Sparkling rising starlight across all cells
        sp_a = np.zeros((h, w), np.float32)
        for mx, my, t0, rise, life, sz in motes:
            age = t - t0
            if age <= 0.0 or age >= life:
                continue
            k = age / life
            sx = ox + mx - my + math.sin(k * 6.0 + mx) * 2.0
            sy = oy + (mx + my) * 0.5 - rise * (k ** 0.85)
            draw_spark(sp_a, sx, sy, sz, math.sin(k * math.pi) * 0.94)
        if (sp_a > 0).any():
            glow = gaussian_filter(sp_a, 0.85) * 0.55
            rgb = np.zeros((h, w, 3), np.float32)
            rgb[:, :] = (242.0, 255.0, 224.0)
            S.over_blend(img, rgb, np.clip(np.maximum(sp_a, glow), 0.0, 0.95))

        frames.append(img)
    return frames


def mp_heal_frames(fps=60):
    """헌책/간언/명상 (66f @ 60fps = 1.1s): clear sapphire-cyan light motes converging inward
    into the unit's chest/head with a serene blue ripple."""
    secs = 1.1
    n = int(round(secs * fps))
    w, h = SIZE
    ox, oy = ORIGIN
    rng = np.random.default_rng(715)
    # 28 inward-converging spirit orbs
    orbs = [(rng.uniform(0, 2 * math.pi), rng.uniform(24, 40), rng.uniform(-34, 4),
             rng.uniform(.02, .44), rng.uniform(.38, .62)) for _ in range(28)]
    frames = []
    for f in range(n):
        t = f / fps
        u = t / secs
        img = np.zeros((h, w, 4), np.uint8)
        env = math.sin(min(1.0, u * 4.5) * math.pi * 0.5) * (1.0 - max(0.0, (u - 0.55) / 0.45) ** 1.4)

        # 1. Calm sapphire aura around chest/head
        aura_a = np.zeros((h, w), np.float32)
        yy, xx = np.mgrid[oy - 64:oy + 12, ox - 32:ox + 32].astype(np.float32)
        gx = (xx - ox) / 14.0
        gy = (yy - (oy - 26.0)) / 20.0
        aura_a[oy - 64:oy + 12, ox - 32:ox + 32] = np.exp(-(gx * gx + gy * gy)) * 0.44 * env
        rgb = np.zeros((h, w, 3), np.float32)
        rgb[:, :] = (78.0, 178.0, 255.0)
        S.over_blend(img, rgb, aura_a)

        # 2. Converging sapphire-cyan spirit motes with silky inward trails
        orb_a = np.zeros((h, w), np.float32)
        orb_w = np.zeros((h, w), np.float32)
        for ang0, r0, y_off, t0, life in orbs:
            age = t - t0
            if age <= 0.0 or age >= life:
                continue
            for s_i in range(6):
                st = age - s_i * 0.012
                if st <= 0.0:
                    continue
                k = st / life
                ang = ang0 + k * 1.4
                r = r0 * (1.0 - k ** 1.5)
                px = ox + math.cos(ang) * r
                py = oy - 24.0 + y_off * (1.0 - k) + math.sin(ang) * r * 0.42
                al = math.sin(k * math.pi) * (1.0 - s_i / 6.5) * 0.94
                draw_circle(orb_a, px, py, 2.0 * (1.0 - s_i / 8.0), al)
                if s_i == 0:
                    draw_spark(orb_w, px, py, 1, al)
        if (orb_a > 0).any():
            halo = gaussian_filter(orb_a, 1.2) * 0.62
            comb = np.clip(np.maximum(orb_a, halo), 0.0, 0.94)
            wh = np.clip(gaussian_filter(orb_w, 0.7), 0.0, 1.0)
            rgb = np.zeros((h, w, 3), np.float32)
            rgb[:, :, 0] = 88.0 * (1 - wh) + 230.0 * wh
            rgb[:, :, 1] = 206.0 * (1 - wh) + 250.0 * wh
            rgb[:, :, 2] = 255.0
            S.over_blend(img, rgb, comb)

        # 3. Gentle expanding cyan ripple at chest once motes converge
        ring_a = np.zeros((h, w), np.float32)
        for delay in (0.22, 0.42):
            k = (t - delay) / 0.56
            if 0.0 < k < 1.0:
                rad = 4.0 + 18.0 * (1.0 - (1.0 - k) ** 2.0)
                al = math.sin(min(1.0, k * 4.5) * math.pi * 0.5) * (1.0 - k) ** 1.2 * 0.85
                iso_ring(ring_a, ox, oy - 20.0, rad, rad * 0.48, al)
        if (ring_a > 0).any():
            soft = gaussian_filter(ring_a, 1.1) * 0.60
            rgb = np.zeros((h, w, 3), np.float32)
            rgb[:, :] = (160.0, 232.0, 255.0)
            S.over_blend(img, rgb, np.clip(np.maximum(ring_a, soft), 0.0, 0.90))

        frames.append(img)
    return frames


def cure_frames(fps=60):
    """각성/대각성 (66f @ 60fps = 1.1s): crisp white-gold purification ring sweeping cleanly
    from feet to crown, shedding bright cleansing starlight."""
    secs = 1.1
    n = int(round(secs * fps))
    w, h = SIZE
    ox, oy = ORIGIN
    rng = np.random.default_rng(716)
    shards = [(rng.uniform(0, 2 * math.pi), rng.uniform(.14, .48), rng.uniform(14, 28),
               rng.uniform(16, 44), rng.uniform(.35, .58)) for _ in range(26)]
    frames = []
    for f in range(n):
        t = f / fps
        u = t / secs
        img = np.zeros((h, w, 4), np.uint8)

        # 1. Twin bright white-gold cleansing rings sweeping smoothly from feet to head
        ring_a = np.zeros((h, w), np.float32)
        for delay, r_base in ((0.0, 17.0), (0.18, 14.0)):
            k = (t - delay) / 0.64
            if 0.0 < k < 1.0:
                ry_pos = oy - 54.0 * (1.0 - (1.0 - k) ** 1.5)
                rad = r_base * (1.0 + 0.25 * math.sin(k * math.pi))
                al = math.sin(min(1.0, k * 4.5) * math.pi * 0.5) * (1.0 - k) ** 1.1 * 0.94
                iso_ring(ring_a, ox, ry_pos, rad, rad * 0.45, al)
        if (ring_a > 0).any():
            halo = gaussian_filter(ring_a, 1.6) * 0.72
            comb = np.clip(np.maximum(ring_a, halo), 0.0, 0.95)
            wh = np.clip(ring_a * 1.15, 0.0, 1.0)
            rgb = np.zeros((h, w, 3), np.float32)
            rgb[:, :, 0] = 255.0
            rgb[:, :, 1] = 236.0 * (1 - wh) + 255.0 * wh
            rgb[:, :, 2] = 158.0 * (1 - wh) + 245.0 * wh
            S.over_blend(img, rgb, comb)

        # 2. Bright cleansing star-shards dispersing outward as the ring passes
        sp_a = np.zeros((h, w), np.float32)
        for ang, t0, spread, y0, life in shards:
            age = t - t0
            if age <= 0.0 or age >= life:
                continue
            k = age / life
            px = ox + math.cos(ang) * (5.0 + spread * (k ** 0.75))
            py = oy - y0 - 12.0 * k + math.sin(ang) * (3.0 + spread * 0.35 * k)
            draw_spark(sp_a, px, py, 2 if k < 0.5 else 1, math.sin(k * math.pi) * 0.95)
        if (sp_a > 0).any():
            glow = gaussian_filter(sp_a, 0.9) * 0.55
            rgb = np.zeros((h, w, 3), np.float32)
            rgb[:, :] = (255.0, 250.0, 218.0)
            S.over_blend(img, rgb, np.clip(np.maximum(sp_a, glow), 0.0, 0.96))

        frames.append(img)
    return frames


def item_hp_frames(fps=60):
    """콩/보리/쌀 (42f @ 60fps = 0.7s): quick, cheerful vitality droplets popping up around the unit
    with a brief warm green-gold pulse — no heavy magic circle."""
    secs = 0.7
    n = int(round(secs * fps))
    w, h = SIZE
    ox, oy = ORIGIN
    rng = np.random.default_rng(721)
    drops = [(rng.uniform(-15, 15), rng.uniform(-22, -4), rng.uniform(0.0, .24),
              rng.uniform(18, 34), rng.uniform(.28, .44), rng.uniform(1.6, 2.8)) for _ in range(18)]
    frames = []
    for f in range(n):
        t = f / fps
        u = t / secs
        img = np.zeros((h, w, 4), np.uint8)
        env = math.sin(u * math.pi)

        # Brief warm golden-green glow pulse
        glow_a = np.zeros((h, w), np.float32)
        yy, xx = np.mgrid[oy - 52:oy + 10, ox - 26:ox + 26].astype(np.float32)
        gx = (xx - ox) / 12.0
        gy = (yy - (oy - 20.0)) / 16.0
        glow_a[oy - 52:oy + 10, ox - 26:ox + 26] = np.exp(-(gx * gx + gy * gy)) * 0.36 * env
        rgb = np.zeros((h, w, 3), np.float32)
        rgb[:, :] = (165.0, 244.0, 118.0)
        S.over_blend(img, rgb, glow_a)

        # Cheerful popping vitality orbs
        da = np.zeros((h, w), np.float32)
        dw = np.zeros((h, w), np.float32)
        for dx, dy, t0, rise, life, rad in drops:
            age = t - t0
            if age <= 0.0 or age >= life:
                continue
            k = age / life
            px = ox + dx + math.sin(k * 5.0 + dx) * 1.6
            py = oy + dy - rise * (k ** 0.75)
            al = math.sin(k * math.pi) * 0.95
            draw_circle(da, px, py, rad * (1.0 - k * 0.35), al)
            draw_circle(dw, px, py, rad * 0.5, al)
        if (da > 0).any():
            halo = gaussian_filter(da, 1.1) * 0.58
            wh = np.clip(dw, 0.0, 1.0)
            rgb = np.zeros((h, w, 3), np.float32)
            rgb[:, :, 0] = 152.0 * (1 - wh) + 252.0 * wh
            rgb[:, :, 1] = 242.0 * (1 - wh) + 255.0 * wh
            rgb[:, :, 2] = 112.0 * (1 - wh) + 210.0 * wh
            S.over_blend(img, rgb, np.clip(np.maximum(da, halo), 0.0, 0.94))

        frames.append(img)
    return frames


def item_mp_frames(fps=60):
    """술/특급주/빼갈 (42f @ 60fps = 0.7s): crisp refreshing jade-cyan fizzy bubbles floating up
    with a cool azure shimmer."""
    secs = 0.7
    n = int(round(secs * fps))
    w, h = SIZE
    ox, oy = ORIGIN
    rng = np.random.default_rng(722)
    bubbles = [(rng.uniform(-14, 14), rng.uniform(-18, -2), rng.uniform(0.0, .26),
                rng.uniform(22, 40), rng.uniform(.30, .46), rng.uniform(2.0, 3.6)) for _ in range(16)]
    frames = []
    for f in range(n):
        t = f / fps
        u = t / secs
        img = np.zeros((h, w, 4), np.uint8)
        env = math.sin(u * math.pi)

        glow_a = np.zeros((h, w), np.float32)
        yy, xx = np.mgrid[oy - 54:oy + 10, ox - 26:ox + 26].astype(np.float32)
        gx = (xx - ox) / 12.0
        gy = (yy - (oy - 22.0)) / 16.0
        glow_a[oy - 54:oy + 10, ox - 26:ox + 26] = np.exp(-(gx * gx + gy * gy)) * 0.34 * env
        rgb = np.zeros((h, w, 3), np.float32)
        rgb[:, :] = (82.0, 212.0, 255.0)
        S.over_blend(img, rgb, glow_a)

        # Fizzy hollow-ish bubbles (bright rim + specular highlight dot)
        ba = np.zeros((h, w), np.float32)
        bw = np.zeros((h, w), np.float32)
        for dx, dy, t0, rise, life, rad in bubbles:
            age = t - t0
            if age <= 0.0 or age >= life:
                continue
            k = age / life
            px = ox + dx + math.sin(k * 7.0 + dx) * 2.2
            py = oy + dy - rise * (k ** 0.85)
            al = math.sin(k * math.pi) * 0.92
            iso_ring(ba, px, py, rad, rad, al)
            draw_circle(ba, px, py, rad * 0.85, al * 0.32)
            draw_spark(bw, px - rad * 0.35, py - rad * 0.35, 1, al)
        if (ba > 0).any():
            halo = gaussian_filter(ba, 0.9) * 0.55
            wh = np.clip(bw, 0.0, 1.0)
            rgb = np.zeros((h, w, 3), np.float32)
            rgb[:, :, 0] = 96.0 * (1 - wh) + 235.0 * wh
            rgb[:, :, 1] = 224.0 * (1 - wh) + 252.0 * wh
            rgb[:, :, 2] = 255.0
            S.over_blend(img, rgb, np.clip(np.maximum(ba, halo), 0.0, 0.94))

        frames.append(img)
    return frames


def item_cure_frames(fps=60):
    """만능약 (42f @ 60fps = 0.7s): fresh silver-mint circular pop wave expanding from chest
    with bright scattering star glints."""
    secs = 0.7
    n = int(round(secs * fps))
    w, h = SIZE
    ox, oy = ORIGIN
    rng = np.random.default_rng(723)
    stars = [(rng.uniform(0, 2 * math.pi), rng.uniform(.04, .22), rng.uniform(16, 28),
              rng.uniform(.30, .48)) for _ in range(16)]
    frames = []
    for f in range(n):
        t = f / fps
        u = t / secs
        img = np.zeros((h, w, 4), np.uint8)

        ring_a = np.zeros((h, w), np.float32)
        for delay, r_max in ((0.0, 22.0), (0.12, 16.0)):
            k = (t - delay) / 0.52
            if 0.0 < k < 1.0:
                rad = 3.0 + r_max * (1.0 - (1.0 - k) ** 2.2)
                al = math.sin(min(1.0, k * 5.0) * math.pi * 0.5) * (1.0 - k) ** 1.3 * 0.92
                iso_ring(ring_a, ox, oy - 22.0, rad, rad * 0.85, al)
        if (ring_a > 0).any():
            halo = gaussian_filter(ring_a, 1.2) * 0.62
            wh = np.clip(ring_a * 1.1, 0.0, 1.0)
            rgb = np.zeros((h, w, 3), np.float32)
            rgb[:, :, 0] = 175.0 * (1 - wh) + 245.0 * wh
            rgb[:, :, 1] = 252.0 * (1 - wh) + 255.0 * wh
            rgb[:, :, 2] = 228.0 * (1 - wh) + 250.0 * wh
            S.over_blend(img, rgb, np.clip(np.maximum(ring_a, halo), 0.0, 0.94))

        sp_a = np.zeros((h, w), np.float32)
        for ang, t0, dist, life in stars:
            age = t - t0
            if age <= 0.0 or age >= life:
                continue
            k = age / life
            px = ox + math.cos(ang) * (4.0 + dist * (k ** 0.7))
            py = oy - 22.0 + math.sin(ang) * (3.0 + dist * 0.8 * (k ** 0.7))
            draw_spark(sp_a, px, py, 2 if k < 0.45 else 1, math.sin(k * math.pi) * 0.95)
        if (sp_a > 0).any():
            glow = gaussian_filter(sp_a, 0.8) * 0.55
            rgb = np.zeros((h, w, 3), np.float32)
            rgb[:, :] = (232.0, 255.0, 246.0)
            S.over_blend(img, rgb, np.clip(np.maximum(sp_a, glow), 0.0, 0.96))

        frames.append(img)
    return frames


def buff_frames(fps=60):
    """72 frames @ 60fps (1.2s): luminous white-silver ascending energy rings, vertical surge beams,
    and upward chevrons. Monochrome white-silver so GUI drawTint colours it per stat."""
    secs = 1.2
    n = int(round(secs * fps))
    w, h = SIZE
    ox, oy = ORIGIN
    rng = np.random.default_rng(702)
    streaks = [(rng.uniform(-16, 16), rng.uniform(-5, 5), rng.uniform(.02, .48),
                rng.uniform(44, 68), rng.uniform(.35, .58)) for _ in range(16)]
    frames = []
    for f in range(n):
        t = f / fps
        u = t / secs
        img = np.zeros((h, w, 4), np.uint8)
        env = math.sin(min(1.0, u * 5.0) * math.pi * 0.5) * (1.0 - max(0.0, (u - 0.55) / 0.45) ** 1.4)

        aura_a = np.zeros((h, w), np.float32)
        yy, xx = np.mgrid[oy - 68:oy + 14, ox - 32:ox + 32].astype(np.float32)
        gx = (xx - ox) / 13.0
        gy = (yy - (oy - 24.0)) / 26.0
        aura_a[oy - 68:oy + 14, ox - 32:ox + 32] = np.exp(-(gx * gx + gy * gy)) * 0.40 * env
        white_rgb = np.full((h, w, 3), 255.0, np.float32)
        S.over_blend(img, white_rgb, aura_a)

        ring_a = np.zeros((h, w), np.float32)
        for delay, r0, r1 in ((0.0, 17.0, 11.0), (0.16, 15.0, 10.0), (0.32, 13.0, 9.0)):
            k = (t - delay) / 0.72
            if 0.0 < k < 1.0:
                rad = r0 * (1.0 - k) + r1 * k
                ry_pos = oy - 52.0 * (1.0 - (1.0 - k) ** 1.7)
                al = math.sin(min(1.0, k * 4.0) * math.pi * 0.5) * (1.0 - k) ** 1.2 * 0.90
                iso_ring(ring_a, ox, ry_pos, rad, rad * 0.46, al)
        if (ring_a > 0).any():
            soft = gaussian_filter(ring_a, 1.2) * 0.65
            S.over_blend(img, white_rgb, np.clip(np.maximum(ring_a, soft), 0.0, 0.92))

        st_a = np.zeros((h, w), np.float32)
        for sx, sy, t0, rise, life in streaks:
            age = t - t0
            if age <= 0.0 or age >= life:
                continue
            k = age / life
            head_y = oy + sy - rise * (k ** 0.8)
            al = math.sin(k * math.pi) * 0.92
            ix = int(round(ox + sx))
            if 1 <= ix < w - 1:
                for dy in range(10):
                    iy = int(round(head_y + dy))
                    if 0 <= iy < h:
                        st_a[iy, ix] = max(st_a[iy, ix], al * (1.0 - dy / 10.0))
        if (st_a > 0).any():
            glow = gaussian_filter(st_a, 0.9) * 0.55
            S.over_blend(img, white_rgb, np.clip(np.maximum(st_a, glow), 0.0, 0.95))

        ch_a = np.zeros((h, w), np.float32)
        for delay, x_off in ((0.08, -9.0), (0.24, 9.0), (0.40, 0.0)):
            age = t - delay
            if age <= 0.0 or age >= 0.62:
                continue
            k = age / 0.62
            cx = int(round(ox + x_off))
            cy = int(round(oy - 14.0 - 38.0 * k))
            al = math.sin(k * math.pi) * 0.92
            for d in range(5):
                for sgn in (-1, 1):
                    px, py = cx + sgn * d, cy + d
                    if 0 <= px < w and 0 <= py < h:
                        ch_a[py, px] = max(ch_a[py, px], al)
                        if py + 1 < h:
                            ch_a[py + 1, px] = max(ch_a[py + 1, px], al * 0.7)
        if (ch_a > 0).any():
            glow = gaussian_filter(ch_a, 0.9) * 0.55
            S.over_blend(img, white_rgb, np.clip(np.maximum(ch_a, glow), 0.0, 0.95))

        frames.append(img)
    return frames


def debuff_frames(fps=60):
    """66 frames @ 60fps (1.1s): monochrome white-silver sinking rings, heavy downward streaks,
    and inverted chevrons so GUI drawTint colours it per stat (or ominous violet by default)."""
    secs = 1.1
    n = int(round(secs * fps))
    w, h = SIZE
    ox, oy = ORIGIN
    rng = np.random.default_rng(703)
    streaks = [(rng.uniform(-15, 15), rng.uniform(-4, 4), rng.uniform(.02, .45),
                rng.uniform(36, 52), rng.uniform(.35, .56)) for _ in range(14)]
    frames = []
    for f in range(n):
        t = f / fps
        u = t / secs
        img = np.zeros((h, w, 4), np.uint8)
        env = math.sin(min(1.0, u * 4.5) * math.pi * 0.5) * (1.0 - max(0.0, (u - 0.55) / 0.45) ** 1.4)
        white_rgb = np.full((h, w, 3), 255.0, np.float32)

        haze_a = np.zeros((h, w), np.float32)
        yy, xx = np.mgrid[oy - 62:oy + 14, ox - 32:ox + 32].astype(np.float32)
        gx = (xx - ox) / 14.0
        gy = (yy - (oy - 22.0)) / 24.0
        haze_a[oy - 62:oy + 14, ox - 32:ox + 32] = np.exp(-(gx * gx + gy * gy)) * 0.42 * env
        # slightly darker tint-friendly haze
        S.over_blend(img, np.full((h, w, 3), 170.0, np.float32), haze_a)

        ring_a = np.zeros((h, w), np.float32)
        for delay in (0.0, 0.16, 0.32):
            k = (t - delay) / 0.68
            if 0.0 < k < 1.0:
                rad = 17.0 * (1.0 - k * 0.35)
                ry_pos = oy - 50.0 * (1.0 - k ** 1.35)
                al = math.sin(min(1.0, k * 4.0) * math.pi * 0.5) * (1.0 - k) ** 1.15 * 0.88
                iso_ring(ring_a, ox, ry_pos, rad, rad * 0.46, al)
        if (ring_a > 0).any():
            soft = gaussian_filter(ring_a, 1.3) * 0.65
            S.over_blend(img, white_rgb, np.clip(np.maximum(ring_a, soft), 0.0, 0.90))

        st_a = np.zeros((h, w), np.float32)
        for sx, sy, t0, drop, life in streaks:
            age = t - t0
            if age <= 0.0 or age >= life:
                continue
            k = age / life
            head_y = oy - 48.0 + sy + drop * (k ** 1.1)
            al = math.sin(k * math.pi) * 0.88
            ix = int(round(ox + sx))
            if 1 <= ix < w - 1:
                for dy in range(9):
                    iy = int(round(head_y - dy))
                    if 0 <= iy < h:
                        st_a[iy, ix] = max(st_a[iy, ix], al * (1.0 - dy / 9.0))
        for delay, x_off in ((0.08, -8.0), (0.24, 8.0), (0.38, 0.0)):
            age = t - delay
            if age <= 0.0 or age >= 0.60:
                continue
            k = age / 0.60
            cx = int(round(ox + x_off))
            cy = int(round(oy - 46.0 + 34.0 * k))
            al = math.sin(k * math.pi) * 0.90
            for d in range(5):
                for sgn in (-1, 1):
                    px, py = cx + sgn * d, cy - d
                    if 0 <= px < w and 0 <= py < h:
                        st_a[py, px] = max(st_a[py, px], al)
        if (st_a > 0).any():
            glow = gaussian_filter(st_a, 0.9) * 0.55
            S.over_blend(img, white_rgb, np.clip(np.maximum(st_a, glow), 0.0, 0.94))

        frames.append(img)
    return frames


def transport_orb_frames():
    """2-frame luminous light-orb sheet for dynamic 수송 flight:
    - frame 0: wide soft emerald-gold glowing orb (for the thick luminous ribbon trail)
    - frame 1: bright incandescent white-gold head orb with soft 4-point light flare"""
    w, h = SIZE
    ox, oy = ORIGIN
    yy, xx = np.mgrid[0:h, 0:w].astype(np.float32)
    dx, dy = xx - ox, yy - oy
    r = np.hypot(dx, dy)

    # Frame 0: wide soft luminous orb (radius ~18px)
    f0 = np.zeros((h, w, 4), np.uint8)
    halo = np.exp(-(r / 11.5) ** 2) * 0.52
    core = np.exp(-(r / 4.8) ** 2) * 0.88
    rgb0 = np.zeros((h, w, 3), np.float32)
    rgb0[:, :] = (118.0, 248.0, 152.0)
    S.over_blend(f0, rgb0, halo)
    rgb0_c = np.zeros((h, w, 3), np.float32)
    rgb0_c[:, :] = (232.0, 255.0, 212.0)
    S.over_blend(f0, rgb0_c, core)

    # Frame 1: bigger radiant head orb (radius ~24px) with crisp horizontal & vertical light rays
    f1 = np.zeros((h, w, 4), np.uint8)
    h1 = np.exp(-(r / 15.0) ** 2) * 0.62
    c1 = np.exp(-(r / 6.2) ** 2) * 0.96
    ray_h = np.exp(-(np.abs(dy) / 1.8) ** 2) * np.exp(-(np.abs(dx) / 19.0) ** 2) * 0.85
    ray_v = np.exp(-(np.abs(dx) / 1.8) ** 2) * np.exp(-(np.abs(dy) / 19.0) ** 2) * 0.85
    rays = np.maximum(ray_h, ray_v)
    S.over_blend(f1, rgb0, h1)
    rgb1_c = np.zeros((h, w, 3), np.float32)
    rgb1_c[:, :] = (252.0, 255.0, 232.0)
    S.over_blend(f1, rgb1_c, np.clip(np.maximum(c1, rays), 0.0, 0.98))
    return [f0, f1]


def reinforce_frames(fps=60):
    return area_heal_frames(CROSS, 1.35, 713, fps)


def grand_reinforce_frames(fps=60):
    return area_heal_frames(SQUARE, 1.45, 714, fps)
