#!/usr/bin/env python3
"""Pre-render soft, alpha-blended 3D upper-hemisphere ward effects for 방호 & 방책.

Outputs 6 sprite sheets into ver5/assets/graphics/effects/spells/:
  - ward_physical_aura.{png,json}   (16-frame seamless loop, warm golden upper veil)
  - ward_magic_aura.{png,json}      (16-frame seamless loop, cool cyan-violet upper veil)
  - ward_physical_cast.{png,json}   (18-frame misty coalesce-inward cast)
  - ward_magic_cast.{png,json}      (18-frame misty coalesce-inward cast)
  - ward_physical_break.{png,json}  (16-frame impact flash -> shatter & disperse outward)
  - ward_magic_break.{png,json}     (16-frame impact flash -> shatter & disperse outward)
"""

import json
import math
from pathlib import Path
import numpy as np
from PIL import Image, ImageFilter

OUT_DIR = Path(__file__).resolve().parent.parent / "assets" / "graphics" / "effects" / "spells"
SIZE = 96
ANCHOR_X, ANCHOR_Y = 48, 72  # unit feet position in 96x96 canvas


def smoothstep(e0, e1, x):
    t = np.clip((x - e0) / (e1 - e0), 0.0, 1.0)
    return t * t * (3.0 - 2.0 * t)


def make_grid():
    yy, xx = np.mgrid[0:SIZE, 0:SIZE].astype(np.float32)
    return xx, yy


XX, YY = make_grid()


def blur_premul(img, radius):
    """Gaussian blur in premultiplied alpha so transparent pixels never bleed dark fringes."""
    if radius <= 0.05:
        return img
    arr = np.array(img, dtype=np.float32)
    a = arr[:, :, 3:4] / 255.0
    pm = np.zeros_like(arr)
    pm[:, :, :3] = arr[:, :, :3] * a
    pm[:, :, 3] = arr[:, :, 3]
    blurred = np.array(Image.fromarray(np.clip(pm, 0, 255).astype(np.uint8), "RGBA").filter(ImageFilter.GaussianBlur(radius=radius)), dtype=np.float32)
    ba = np.maximum(blurred[:, :, 3:4] / 255.0, 1e-5)
    out = np.zeros_like(blurred)
    out[:, :, :3] = np.where(blurred[:, :, 3:4] > 0.5, blurred[:, :, :3] / ba, 0.0)
    out[:, :, 3] = blurred[:, :, 3]
    return Image.fromarray(np.clip(out, 0, 255).astype(np.uint8), "RGBA")


def render_canopy(cx, cy, rad, palette, phase=0.0, alpha_scale=1.0, blur=0.35, extra_bright=0.0):
    """Render a 3D upper-hemisphere barrier: crisp luminous upper rim, softly fading downward."""
    nx = (XX - cx) / rad
    ny = (YY - cy) / rad
    r2 = nx * nx + ny * ny
    r = np.sqrt(r2)

    # 3D sphere normal Z on the hemisphere
    z = np.sqrt(np.clip(1.0 - np.minimum(r2, 0.9999), 0.0, 1.0))

    # Crisp-yet-antialiased outer hemisphere silhouette (no hazy cotton edge)
    outer_fade = smoothstep(1.02, 0.91, r)
    # Upper-only canopy mask: strong at the top dome, fades smoothly to 0 toward the lower torso
    upper_fade = smoothstep(0.24, -0.34, ny)

    # Distinct luminous 3D perimeter rim around the upper hemisphere + smooth Fresnel volume
    rim_band = np.exp(-((r - 0.90) / 0.095) ** 2) * smoothstep(0.28, -0.22, ny)
    fresnel = np.power(1.0 - z, 1.85) * smoothstep(1.02, 0.86, r)
    interior = 0.16 * z * smoothstep(0.95, 0.30, r)

    # Glossy directional specular highlight from upper-left sunlight
    lx, ly, lz = -0.44, -0.62, 0.65
    ndotl = np.clip(nx * lx + ny * ly + z * lz, 0.0, 1.0)
    spec = np.power(ndotl, 9.0) * 0.85

    # Subtle animated shimmer along the dome surface (seamless with phase in [0, 2*pi))
    veil = (
        0.84
        + 0.10 * np.sin(nx * 5.2 + ny * 3.8 - phase)
        + 0.06 * np.cos(nx * 3.1 - ny * 6.0 + phase)
    )

    # Combined alpha: distinct bright upper perimeter, softly transparent interior & lower skirt
    body_a = (fresnel * 0.72 + interior) * outer_fade * upper_fade * veil
    rim_a = rim_band * outer_fade * 0.92
    spec_a = spec * upper_fade * outer_fade * 0.65
    alpha = np.clip((body_a + rim_a + spec_a) * alpha_scale, 0.0, 0.94)

    c_edge = np.array(palette["edge"], dtype=np.float32)
    c_mid = np.array(palette["mid"], dtype=np.float32)
    c_hi = np.array(palette["hi"], dtype=np.float32)

    # Rich edge hue -> luminous mid -> crisp bright highlight along the rim & specular
    hi_mix = np.clip(rim_band * 0.72 + spec * 1.15 + extra_bright, 0.0, 1.0)
    mid_mix = np.clip(fresnel * 1.15 + interior + rim_band * 0.5, 0.0, 1.0)

    rgb = (
        c_edge[None, None, :] * (1.0 - mid_mix[:, :, None])
        + c_mid[None, None, :] * mid_mix[:, :, None]
    )
    rgb = rgb * (1.0 - hi_mix[:, :, None]) + c_hi[None, None, :] * hi_mix[:, :, None]

    rgba = np.zeros((SIZE, SIZE, 4), dtype=np.uint8)
    rgba[:, :, :3] = np.clip(rgb, 0, 255).astype(np.uint8)
    rgba[:, :, 3] = np.clip(alpha * 255.0, 0, 255).astype(np.uint8)
    img = Image.fromarray(rgba, "RGBA")
    return blur_premul(img, blur)


def add_soft_motes(img, cx, cy, motes, color_hi, color_mid):
    """Stamp soft glowing motes/particles onto an RGBA PIL image."""
    arr = np.array(img, dtype=np.float32)
    for mx, my, mr, ma, use_hi in motes:
        if ma <= 0.01 or mr <= 0.2:
            continue
        d2 = (XX - (cx + mx)) ** 2 + (YY - (cy + my)) ** 2
        g = np.exp(-d2 / (2.0 * mr * mr)) * ma
        col = color_hi if use_hi else color_mid
        # Soft alpha-over blend
        sa = np.clip(g, 0.0, 1.0)
        da = arr[:, :, 3] / 255.0
        out_a = sa + da * (1.0 - sa)
        safe = np.maximum(out_a, 1e-5)
        for ch in range(3):
            arr[:, :, ch] = (col[ch] * sa + arr[:, :, ch] * da * (1.0 - sa)) / safe
        arr[:, :, 3] = np.clip(out_a * 255.0, 0, 255)
    return Image.fromarray(np.clip(arr, 0, 255).astype(np.uint8), "RGBA")


def build_aura(rad, cy, palette):
    frames = []
    n = 16
    for i in range(n):
        phase = 2.0 * math.pi * i / n
        breathe = 0.90 + 0.10 * math.sin(phase)
        img = render_canopy(ANCHOR_X, cy, rad, palette, phase=phase, alpha_scale=breathe, blur=0.35)
        # Subtle drifting luminous motes gliding along the upper canopy
        motes = []
        for m in range(4):
            a = phase + m * (2.0 * math.pi / 4.0)
            mx = math.cos(a) * rad * 0.62
            my = -rad * (0.48 + 0.16 * math.sin(a * 2.0))
            ma = 0.42 * (0.55 + 0.45 * math.sin(a + 0.6))
            motes.append((mx, my, 1.5, ma, m % 2 == 0))
        img = add_soft_motes(img, ANCHOR_X, cy, motes, palette["hi"], palette["mid"])
        frames.append(img)
    return frames, [75] * n


def build_cast(rad, cy, palette, seed):
    """Misty/diffuse light gathers inward and sharpens into the soft 3D upper canopy."""
    rng = np.random.default_rng(seed)
    n = 18
    # Pre-generate inward-coalescing mist motes
    mote_specs = []
    for _ in range(24):
        ang = rng.uniform(-math.pi * 0.95, -math.pi * 0.05)  # upper arch
        r_start = rad * rng.uniform(1.35, 1.95)
        r_end = rad * rng.uniform(0.30, 0.88)
        mote_specs.append((ang, r_start, r_end, rng.uniform(1.4, 2.8), rng.random() < 0.45))

    frames = []
    for i in range(n):
        k = i / (n - 1)
        ease = 1.0 - (1.0 - k) ** 2.4  # smooth ease-out inward pull
        cur_rad = rad * (1.58 - 0.58 * ease)
        # Starts very blurry/diffuse, condenses and sharpens smoothly into crisp rim
        blur = 5.5 * ((1.0 - k) ** 1.65) + 0.35
        # Smooth fade-in, slight luminous swell as it condenses, then settles to resting veil
        if k < 0.72:
            alpha = smoothstep(0.0, 0.55, k) * 1.15
        else:
            alpha = 1.15 - 0.25 * smoothstep(0.72, 1.0, k)
        extra_b = 0.32 * math.exp(-((k - 0.74) / 0.18) ** 2)

        img = render_canopy(
            ANCHOR_X, cy, cur_rad, palette,
            phase=k * math.pi * 1.8, alpha_scale=alpha, blur=blur, extra_bright=extra_b
        )

        # Inward-coalescing soft motes that dissolve into the canopy as it forms
        motes = []
        mote_fade = math.sin(min(1.0, k) * math.pi)
        for ang, rs, re, mr, hi in mote_specs:
            a_cur = ang + (1.0 - ease) * 0.35 * (1 if hi else -1)
            r_cur = rs + (re - rs) * ease
            mx = math.cos(a_cur) * r_cur
            my = math.sin(a_cur) * r_cur
            motes.append((mx, my, mr * (1.2 - 0.45 * ease), 0.55 * mote_fade, hi))
        img = add_soft_motes(img, ANCHOR_X, cy, motes, palette["hi"], palette["mid"])
        frames.append(img)
    return frames, [48] * n


def build_break(rad, cy, palette, seed):
    """Impact flash -> glowing fracture web -> translucent shards & mist bursting outward."""
    rng = np.random.default_rng(seed)
    n = 16

    # Render base canopy once to slice into Voronoi shards
    base_img = render_canopy(ANCHOR_X, cy, rad, palette, phase=0.0, alpha_scale=1.18, blur=0.5, extra_bright=0.35)
    base_arr = np.array(base_img, dtype=np.float32)

    # Create 16 Voronoi shard seeds distributed over the upper hemisphere
    n_shards = 16
    seeds_x, seeds_y = [], []
    for s in range(n_shards):
        ang = -math.pi * (0.08 + 0.84 * (s + rng.uniform(0.15, 0.85)) / n_shards)
        rr = rad * rng.uniform(0.28, 0.88)
        seeds_x.append(ANCHOR_X + math.cos(ang) * rr)
        seeds_y.append(cy + math.sin(ang) * rr)
    seeds_x = np.array(seeds_x, dtype=np.float32)
    seeds_y = np.array(seeds_y, dtype=np.float32)

    # Assign each pixel to nearest & 2nd-nearest Voronoi seed (for crack edges)
    dx = XX[:, :, None] - seeds_x[None, None, :]
    dy = YY[:, :, None] - seeds_y[None, None, :]
    dist = np.sqrt(dx * dx + dy * dy)
    order = np.argsort(dist, axis=2)
    owner = order[:, :, 0]
    d1 = np.take_along_axis(dist, order[:, :, :1], axis=2)[:, :, 0]
    d2 = np.take_along_axis(dist, order[:, :, 1:2], axis=2)[:, :, 0]
    crack_mask = smoothstep(1.8, 0.0, d2 - d1) * (base_arr[:, :, 3] > 18)

    # Outward burst velocity for each shard
    shard_vx, shard_vy = [], []
    for s in range(n_shards):
        vx = seeds_x[s] - ANCHOR_X
        vy = seeds_y[s] - cy - 4.0
        ln = max(1.0, math.hypot(vx, vy))
        spd = rng.uniform(16.0, 30.0)
        shard_vx.append(vx / ln * spd)
        shard_vy.append(vy / ln * spd)

    # Dispersing fine mist/spark motes
    spark_specs = []
    for _ in range(22):
        ang = rng.uniform(-math.pi * 1.05, math.pi * 0.05)
        spd = rng.uniform(18.0, 38.0)
        spark_specs.append((ang, spd, rng.uniform(1.1, 2.3), rng.random() < 0.5))

    c_hi = np.array(palette["hi"], dtype=np.float32)
    c_mid = np.array(palette["mid"], dtype=np.float32)

    frames = []
    for i in range(n):
        k = i / (n - 1)
        canvas = np.zeros((SIZE, SIZE, 4), dtype=np.float32)

        if i <= 2:
            # Impact flash + glowing fracture lines lighting up across the canopy
            flash = 1.0 - i * 0.18
            canvas[:, :, :3] = base_arr[:, :, :3] * (1.0 - 0.45 * flash) + c_hi[None, None, :] * (0.45 * flash)
            canvas[:, :, 3] = np.clip(base_arr[:, :, 3] * (1.15 + 0.25 * flash), 0, 255)
            # Add bright fracture crack web
            cr = crack_mask * (0.55 + 0.45 * (i / 2.0))
            canvas[:, :, :3] = np.clip(canvas[:, :, :3] + c_hi[None, None, :] * cr[:, :, None], 0, 255)
            canvas[:, :, 3] = np.clip(canvas[:, :, 3] + 220.0 * cr, 0, 255)
            img = Image.fromarray(np.clip(canvas, 0, 255).astype(np.uint8), "RGBA")
        else:
            # Shards detach, fly outward, and fade smoothly
            t = (i - 2) / (n - 3)
            travel = math.pow(t, 0.82)
            fade = math.pow(1.0 - t, 1.35)
            for s in range(n_shards):
                mask = (owner == s) & (base_arr[:, :, 3] > 12)
                if not np.any(mask):
                    continue
                ys, xs = np.nonzero(mask)
                ox = int(round(shard_vx[s] * travel))
                oy = int(round(shard_vy[s] * travel + 4.0 * t * t))
                nx_i = xs + ox
                ny_i = ys + oy
                ok = (nx_i >= 0) & (nx_i < SIZE) & (ny_i >= 0) & (ny_i < SIZE)
                nx_i, ny_i = nx_i[ok], ny_i[ok]
                xs, ys = xs[ok], ys[ok]
                sa = (base_arr[ys, xs, 3] / 255.0) * fade
                # Brighten shard edges slightly as they catch the light
                sr = np.clip(base_arr[ys, xs, 0] * 0.78 + c_hi[0] * 0.22, 0, 255)
                sg = np.clip(base_arr[ys, xs, 1] * 0.78 + c_hi[1] * 0.22, 0, 255)
                sb = np.clip(base_arr[ys, xs, 2] * 0.78 + c_hi[2] * 0.22, 0, 255)
                da = canvas[ny_i, nx_i, 3] / 255.0
                out_a = sa + da * (1.0 - sa)
                safe = np.maximum(out_a, 1e-5)
                canvas[ny_i, nx_i, 0] = (sr * sa + canvas[ny_i, nx_i, 0] * da * (1.0 - sa)) / safe
                canvas[ny_i, nx_i, 1] = (sg * sa + canvas[ny_i, nx_i, 1] * da * (1.0 - sa)) / safe
                canvas[ny_i, nx_i, 2] = (sb * sa + canvas[ny_i, nx_i, 2] * da * (1.0 - sa)) / safe
                canvas[ny_i, nx_i, 3] = np.clip(out_a * 255.0, 0, 255)

            img = Image.fromarray(np.clip(canvas, 0, 255).astype(np.uint8), "RGBA")
            img = blur_premul(img, 0.55 + 1.2 * t)

        # Expanding soft shockwave mist + dispersing sparkles
        motes = []
        sp_fade = math.pow(1.0 - k, 1.15)
        for ang, spd, mr, hi in spark_specs:
            dist_m = rad * 0.45 + spd * math.pow(k, 0.78)
            mx = math.cos(ang) * dist_m
            my = math.sin(ang) * dist_m
            motes.append((mx, my, mr * (1.0 - 0.35 * k), 0.72 * sp_fade, hi))
        img = add_soft_motes(img, ANCHOR_X, cy, motes, c_hi, c_mid)
        frames.append(img)
    return frames, [42] * n


def save_sheet(name, frames, ms_list):
    """Crop each frame tightly and pack into a single horizontal PNG + JSON matching shots.go."""
    crops = []
    anchors = []
    for fr in frames:
        bbox = fr.getbbox()
        if bbox is None:
            bbox = (ANCHOR_X, ANCHOR_Y, ANCHOR_X + 1, ANCHOR_Y + 1)
        cropped = fr.crop(bbox)
        crops.append(cropped)
        anchors.append([ANCHOR_X - bbox[0], ANCHOR_Y - bbox[1]])

    pad = 1
    total_w = sum(c.width + pad for c in crops)
    max_h = max(c.height for c in crops)
    sheet = Image.new("RGBA", (total_w, max_h), (0, 0, 0, 0))
    rects = []
    x = 0
    for c in crops:
        sheet.paste(c, (x, 0))
        rects.append([x, 0, c.width, c.height])
        x += c.width + pad

    OUT_DIR.mkdir(parents=True, exist_ok=True)
    sheet.save(OUT_DIR / f"{name}.png")
    meta = {
        name: {
            "anchor": [0, 0],
            "anchors": anchors,
            "frames": rects,
            "ms": ms_list,
        }
    }
    (OUT_DIR / f"{name}.json").write_text(json.dumps(meta, indent=1) + "\n", encoding="utf-8")
    print(f"wrote {name}.png ({total_w}x{max_h}, {len(frames)} frames)")


def main():
    phys_pal = {
        "edge": (235, 148, 28),
        "mid": (255, 202, 72),
        "hi": (255, 248, 205),
    }
    magic_pal = {
        "edge": (118, 108, 250),
        "mid": (68, 196, 255),
        "hi": (224, 250, 255),
    }

    # Physical ward (방호): warm golden soft upper canopy
    f, ms = build_aura(rad=22.5, cy=57.0, palette=phys_pal)
    save_sheet("ward_physical_aura", f, ms)
    f, ms = build_cast(rad=22.5, cy=57.0, palette=phys_pal, seed=101)
    save_sheet("ward_physical_cast", f, ms)
    f, ms = build_break(rad=22.5, cy=57.0, palette=phys_pal, seed=201)
    save_sheet("ward_physical_break", f, ms)

    # Magic ward (방책): cool cyan-violet soft upper canopy (slightly wider/higher so stacking nests cleanly)
    f, ms = build_aura(rad=25.5, cy=56.0, palette=magic_pal)
    save_sheet("ward_magic_aura", f, ms)
    f, ms = build_cast(rad=25.5, cy=56.0, palette=magic_pal, seed=102)
    save_sheet("ward_magic_cast", f, ms)
    f, ms = build_break(rad=25.5, cy=56.0, palette=magic_pal, seed=202)
    save_sheet("ward_magic_break", f, ms)


if __name__ == "__main__":
    main()
