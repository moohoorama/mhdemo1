#!/usr/bin/env python3
"""Cut a painted sheet on flat magenta into pieces and turn each into game dots.

pieces(path) -> list of RGBA arrays (keyed, cropped), left-to-right within rows.
dots(piece, scale, palette, outline=True) -> RGBA array: palette snap at full size, majority vote per dot, 1px outline.
"""
import numpy as np
from PIL import Image
from scipy import ndimage as ndi

INK = (11, 16, 27)


def key(path):
    a = np.array(Image.open(path).convert('RGBA')).astype(int)
    r, g, b = a[..., 0], a[..., 1], a[..., 2]
    mag = (r > 120) & (b > 120) & (g < np.minimum(r, b) - 50)
    a[..., 3] = np.where(mag, 0, 255)
    return a.astype(np.uint8)


def pieces(path, min_area=2000):
    a = key(path)
    lab, n = ndi.label(ndi.binary_dilation(a[..., 3] > 0, iterations=6))
    out = []
    for k, sl in enumerate(ndi.find_objects(lab), 1):
        part = a[sl].copy()
        part[lab[sl] != k] = 0
        if (part[..., 3] > 0).sum() < min_area:
            continue
        ys, xs = np.nonzero(part[..., 3])
        out.append((sl[0].start, sl[1].start, part[ys.min():ys.max() + 1, xs.min():xs.max() + 1]))
    rows = []
    for p in sorted(out, key=lambda p: p[0] + p[2].shape[0] / 2):
        cy = p[0] + p[2].shape[0] / 2
        if rows and abs(rows[-1][0] - cy) < 150:
            rows[-1][1].append(p)
        else:
            rows.append([cy, [p]])
    return [p[2] for _, r in rows for p in sorted(r, key=lambda p: p[1])]


def lab_of(rgb):
    rgb = np.asarray(rgb, float) / 255
    lin = np.where(rgb <= .04045, rgb / 12.92, ((rgb + .055) / 1.055) ** 2.4)
    m = np.array([[.4124, .3576, .1805], [.2126, .7152, .0722], [.0193, .1192, .9505]])
    xyz = lin @ m.T / np.array([.9505, 1, 1.089])
    f = np.where(xyz > .008856, np.cbrt(xyz), 7.787 * xyz + 16 / 116)
    return np.stack([116 * f[..., 1] - 16, 500 * (f[..., 0] - f[..., 1]), 200 * (f[..., 1] - f[..., 2])], -1)


def dots(piece, scale, palette, outline=True, solid=.5):
    pal = np.array(list(palette) + [INK])
    pl = lab_of(pal)
    h, w = piece.shape[:2]
    src = lab_of(piece[..., :3])
    idx = np.argmin(((src[:, :, None, :] - pl[None, None]) ** 2).sum(-1), -1)
    H, W = max(1, round(h * scale)), max(1, round(w * scale))
    yi = np.minimum((np.arange(h) * H / h).astype(int), H - 1)
    xi = np.minimum((np.arange(w) * W / w).astype(int), W - 1)
    votes = np.zeros((H, W, len(pal)))
    cover = np.zeros((H, W)); total = np.zeros((H, W))
    a = piece[..., 3] > 0
    yy, xx = np.meshgrid(yi, xi, indexing='ij')
    np.add.at(total, (yy, xx), 1)
    np.add.at(cover, (yy, xx), a)
    np.add.at(votes, (yy[a], xx[a], idx[a]), 1)
    ink = len(pal) - 1
    best = votes[..., :ink].argmax(-1)
    colour = np.where(votes[..., :ink].max(-1) >= .34 * votes.sum(-1), best, votes.argmax(-1))
    on = cover >= solid * total
    out = np.zeros((H + 2, W + 2, 4), np.uint8)
    out[1:-1, 1:-1, :3] = pal[colour]
    out[1:-1, 1:-1, 3] = 255 * on
    if outline:
        s = out[..., 3] > 0
        body = s & ~np.all(out[..., :3] == INK, -1)
        rim = ndi.binary_dilation(body, structure=ndi.generate_binary_structure(2, 1)) & ~s
        out[rim] = (*INK, 255)
    return out
