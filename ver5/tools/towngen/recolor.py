"""지역 건물 그림에서 뽑는 변형판: 물에 잠겼던 집(_mud), 불탄 집(_burnt)."""
import random

import numpy as np
from PIL import Image


def mud(im, rise=15):
    """물에 잠겼던 집: 기둥마다 발밑에서 rise px까지 흙빛으로, 맨 위에 짙은 물 자국 선"""
    a = np.array(im.convert('RGBA')).astype(float)
    h, w = a.shape[:2]
    for x in range(w):
        ys = np.nonzero(a[:, x, 3] > 0)[0]
        if not len(ys):
            continue
        foot = ys.max()
        top = max(0, foot - rise)
        seg = a[top:foot + 1, x, :3]
        ink = seg.sum(1) < 90
        tint = seg * np.array([.62, .55, .46]) + np.array([18, 12, 4])
        seg[~ink] = tint[~ink]
        a[top:foot + 1, x, :3] = seg
        if a[top, x, 3] > 0 and a[top, x, :3].sum() >= 90:
            a[top, x, :3] = a[top, x, :3] * .45
    return Image.fromarray(np.clip(a, 0, 255).astype('uint8'))


def burnt(im, seed=7):
    """불탄 집: 지붕은 무너져 군데군데 뚫리고(위쪽 절반을 들쭉날쭉 깎음), 남은 것은 그을린 숯빛, 아래쪽엔 불씨 몇 점.
    외곽선(아주 어두운 픽셀)은 살린다"""
    rnd = random.Random(seed)
    a = np.array(im.convert('RGBA')).astype(float)
    h, w = a.shape[:2]
    rows = np.nonzero(a[:, :, 3].max(1) > 0)[0]
    if not len(rows):
        return im
    top, bot = rows.min(), rows.max()
    cut = top + (bot - top) * .42                     # 이 위로는 무너짐
    step = 7
    edge = [cut + rnd.choice((-5, -2, 0, 3, 6, 9)) for _ in range(w // step + 2)]   # 들쭉날쭉, 톱니처럼 고르지 않게
    for x in range(w):
        e = edge[x // step] + (edge[x // step + 1] - edge[x // step]) * (x % step) / step
        for y in range(top, int(min(bot, e)) + 1):
            if a[y, x, 3] > 0:
                a[y, x, 3] = 0
    lum = a[:, :, :3] @ np.array([.3, .55, .15])
    ink = lum < 40
    char = np.stack([lum * .32 + 18, lum * .28 + 14, lum * .25 + 12], -1)   # 숯빛
    k = np.broadcast_to((np.clip((bot - np.arange(h)) / max(1, bot - cut), 0, 1) * .3 + .68)[:, None], (h, w))   # 위로 갈수록 더 탐
    m = (a[:, :, 3] > 0) & ~ink
    mix = a[:, :, :3] * (1 - k[:, :, None]) + char * k[:, :, None]
    a[:, :, :3][m] = mix[m]
    for x in range(w):                                 # 깎인 윗자리에 검은 테두리
        ys = np.nonzero(a[:, x, 3] > 0)[0]
        if len(ys):
            a[ys.min(), x, :3] = (26, 20, 16)
    for _ in range(max(3, w // 18)):                   # 불씨
        x = rnd.randrange(w)
        ys = np.nonzero(a[:, x, 3] > 0)[0]
        if len(ys) > 4:
            y = int(ys.max() - rnd.randrange(2, max(3, (ys.max() - ys.min()) // 2)))
            a[y, x, :3] = (232, 120, 40) if rnd.random() < .6 else (250, 190, 80)
    return Image.fromarray(np.clip(a, 0, 255).astype('uint8'))
