#!/usr/bin/env python3
"""Generate seamless 60fps alpha-blended ROARING wildfire strips for battle tile fire states
using the actual turbulent Fire particle simulation from spellsim.py:
- flame_t_small.png (ember / 불씨): crackling, ragged low ground fire (24x24, 48 frames @ 17ms)
- flame_t.png       (flame / 불길): fierce, roaring, multi-tongued blaze (32x40, 48 frames @ 17ms)

Also updates their entries in ver5/assets/graphics/index.json.
"""
import json
import sys
from pathlib import Path

import numpy as np
from PIL import Image

TOOLS = Path(__file__).resolve().parent
ROOT = TOOLS.parent
GFX = ROOT / "assets/graphics"
sys.path.insert(0, str(TOOLS))
import spellsim as ss


def sim_looping_fire(w, h, n_frames, overlap, radius, up, spread, life, rate, ember_rate, seed, scale=1.0):
    """Simulate a continuous roaring Fire particle plume, warm it up to steady turbulence,
    render n_frames + overlap frames with render_fire_blend, and cross-fade the overlap for a
    seamless 60fps loop."""
    fps = 60
    sub = 2
    dt = 1.0 / (fps * sub)
    warmup = 40
    total = warmup + n_frames + overlap
    dur = total / fps

    sim = ss.Fire(seed)
    sim.blend = True
    sim.soft_embers = True

    # Emit turbulent flame bursts continuously across the whole duration
    t = 0.0
    step_emit = 1.0 / 60.0
    while t < dur + 0.1:
        # slight jitter in emission center so multiple ragged tongues split & dance
        ox = sim.rng.normal(0, radius * 0.35)
        oy = sim.rng.normal(0, radius * 0.35)
        sim.burst(t, (ox, oy), radius, rate, up=up, spread=spread, life=life, drag=2.6)
        if sim.rng.random() < ember_rate:
            sim.embers(t, (ox, oy), 2, speed=up[1] * 0.9, radius=radius * 0.8, h=(2, 10), life=(.22, .42))
        t += step_emit

    ox, oy = ss.ORIGIN
    # Crop box centered horizontally on ORIGIN, bottom a few px below ORIGIN
    pad_bottom = 5
    x0, x1 = ox - w // 2, ox + (w - w // 2)
    y0, y1 = oy - (h - pad_bottom), oy + pad_bottom

    raw = []
    for f in range(total):
        for _ in range(sub):
            sim.step(dt)
        if f >= warmup:
            fr = sim.render()
            crop = fr[y0:y1, x0:x1].astype(np.float32)
            raw.append(crop)

    # Cross-fade the last `overlap` frames into the first `overlap` frames for a seamless loop
    # Use premultiplied-alpha linear blend so halos & cores merge without dark fringes
    loop = []
    for i in range(n_frames):
        if i < overlap:
            k = (i + 1) / (overlap + 1)  # 0->1: fades from tail frame into head frame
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

    # Soft 3px border taper so outer glow never shows a hard crop box edge on the map
    yy, xx = np.mgrid[0:h, 0:w].astype(np.float32)
    edge = np.minimum(np.minimum(xx, w - 1 - xx), np.minimum(yy, h - 1 - yy))
    mask = np.clip(edge / 3.0, 0.0, 1.0)

    strip = np.zeros((h, w * n_frames, 4), np.uint8)
    for i, fr in enumerate(loop):
        fr[:, :, 3] = np.clip(fr[:, :, 3].astype(np.float32) * mask, 0, 255).astype(np.uint8)
        strip[:, i * w:(i + 1) * w] = fr
    return strip, [w // 2, h - pad_bottom]


def main():
    specs = {
        "flame_t_small": dict(
            w=24, h=24, n_frames=48, overlap=14,
            radius=4.5, up=(36, 95), spread=30, life=(.16, .34), rate=6, ember_rate=0.25, seed=501,
        ),
        "flame_t": dict(
            w=32, h=40, n_frames=48, overlap=14,
            radius=6.5, up=(75, 165), spread=42, life=(.22, .46), rate=10, ember_rate=0.45, seed=602,
        ),
    }
    idx_path = GFX / "index.json"
    idx = json.loads(idx_path.read_text())
    for name, sp in specs.items():
        strip, pivot = sim_looping_fire(**sp)
        out = GFX / "effects" / f"{name}.png"
        Image.fromarray(strip, "RGBA").save(out, optimize=True)
        idx["anims"][name] = {
            "image": f"effects/{name}.png",
            "rect": [0, 0, sp["w"], sp["h"]],
            "frames": sp["n_frames"],
            "ms": 17,
            "pivot": pivot,
        }
        print(f"{name}: {sp['w']}x{sp['h']} x {sp['n_frames']}f @ 17ms pivot={pivot} ({out.stat().st_size} bytes)")
    idx_path.write_text(json.dumps(idx, ensure_ascii=False, indent=1) + "\n")


if __name__ == "__main__":
    main()
