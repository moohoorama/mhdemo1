"""옛 집 그림(house_*, hall_*, tavern, granary_*, hut, 불탄 집)을 쓰는 장면 맵을 지역 그림으로 바꾼다 (11-28 전수 교체).
배치는 그대로: 같은 자리(앵커)에 비슷한 크기의 지역 그림을, 이웃 건물·성벽 줄·장면이 사람을 세우고 걷게 하는 칸과 겹치면
더 작은 그림으로 물러선다. 여러 지역 장면이 같이 쓰는 맵은 사본으로 나눠 장면의 Map을 바꾼다.

  python3 swap_old.py WORK [--apply]     → WORK/swap/<맵>.json (미리보기), --apply면 ver5/assets에 쓴다
"""
import json
import os
import re
import subprocess
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
VER5 = os.path.dirname(os.path.dirname(HERE))
sys.path.insert(0, HERE)
import stage  # noqa: E402
from towngen import load_meta, occupied, tiles_rect  # noqa: E402
import towngen  # noqa: E402

# 맵 → 지역 (장면·탐험·타이틀 릴이 그 맵을 어디로 쓰는지로 정함)
REGION = {
    'S_castle_out': 'huainan',          # 4장 팽성, 12장
    'S_castle_out_open': 'huainan',     # 24장 신야, 26v장
    'S_castle_out_siege': 'huainan',    # 25장 하비 회상
    'S_castle_town': 'zhongyuan', 'S_castle_town_burnt': 'zhongyuan', 'S_jail_street': 'zhongyuan', 'S_market': 'zhongyuan',
    'S_changshe_wall': 'zhongyuan',     # 2장 영천 장사성
    'S_village_burnt': 'zhongyuan',     # 2장 영천 장사성 서쪽 마을
    'S_wall_top': 'huainan', 'S_wall_top_flip': 'huainan',
    'S_xiapi_flood': 'huainan', 'S_xuzhou_ruin': 'huainan', 'S_vil_burnt': 'huainan',
    'S_hanjin_ferry': 'jiangnan',
    'S_title_chibi_shore': 'jiangnan', 'S_title_jiangxia_harbor': 'jiangnan', 'S_title_luoyang': 'zhongyuan',
    'S_title_road_town': 'zhongyuan', 'S_title_vil_peace': 'huainan', 'S_title_village_burnt': 'zhongyuan',
    'S_title_xuzhou_town': 'huainan', 'S_title_xuzhou_ruin': 'huainan',
}
# 다른 지역 장면이 같이 쓰는 맵: 사본 → (원본, 지역, 옮길 장면)
SPLIT = {
    'S_castle_out_open_zy': ('S_castle_out_open', 'zhongyuan', ['c02-gate']),
    'S_village_burnt_hn': ('S_village_burnt', 'huainan', ['c26-village']),
}
# 옛 그림 → 지역 그림 후보 (앞이 큰 것부터), 반전(_x·hall_v)은 _r
SWAP = [
    ('house_burnt', ['cottage_1_burnt', 'cottage_4_burnt']), ('burnt_hut', ['cottage_4_burnt']),
    ('burnt_tavern', ['tavern_burnt', 'cottage_1_burnt']),
    ('house_thatch', ['cottage_4', 'cottage_3', 'cottage_1']), ('house_tile', ['mansion_4', 'mansion_1', 'cottage_4']),
    ('hall', ['mansion_1', 'mansion_4', 'cottage_4']), ('tavern', ['tavern', 'cottage_1', 'cottage_4']),
    ('granary', ['cottage_4', 'cottage_2']), ('hut', ['cottage_4']),
]


def candidates(name):
    for prefix, cands in SWAP:
        if name == prefix or name.startswith(prefix + '_') or name.startswith(prefix):
            return cands, name.endswith('_x') or name == 'hall_v'
    return None, False


def fp_of(meta, key, flip):
    base = key[:-6] if key.endswith('_burnt') else key
    fu, fv = meta[base]['footprint']
    return (fv, fu) if flip else (fu, fv)


def swap_map(m, region, scenes_dir, scene_map_id):
    meta = load_meta(region)
    spots, walks, _ = stage.gather_stage(scenes_dir, scene_map_id)
    stand = {(u + a, v + b) for u, v in spots for a in (-1, 0, 1) for b in (-1, 0, 1)} | walks
    walls = set()
    for w in m.get('walls') or []:
        (a0, b0), (a1, b1) = w[1], w[2]
        walls |= {(a, b) for a in range(min(a0, a1), max(a0, a1) + 1) for b in range(min(b0, b1), max(b0, b1) + 1)}
    olds = [o for o in m['objects'] if candidates(o[0])[0]]
    rest = [o for o in m['objects'] if not candidates(o[0])[0]]
    feet = json.load(open(os.path.join(VER5, 'assets/graphics/scene.json')))['footprints']
    taken = set()
    for o in rest:                                    # 남는 물건 가운데 바닥이 넓은 것(지역 건물·매대·수레·막사 …)은 피한다
        if o[0].startswith(region + '_'):
            taken |= occupied({'objects': [o]}, meta, region)
        elif o[0] in feet:
            du, dv, w, d = feet[o[0]]
            ox, oy = (o[3], o[4]) if len(o) >= 5 and not isinstance(o[3], dict) else (0, 0)
            cu = o[1] + .5 + (ox / 16 + oy / 8) / 2
            cv = o[2] + .5 + (oy / 8 - ox / 16) / 2
            taken |= {(u, v) for u in range(int(cu + du), int(cu + du + w + .999)) for v in range(int(cv + dv), int(cv + dv + d + .999))}
    out, notes = [], []
    for o in olds:
        cands, flip = candidates(o[0])
        dx, dy = (o[3], o[4]) if len(o) >= 5 and not isinstance(o[3], dict) else (0, 0)
        cu = o[1] + .5 + (dx / 16 + dy / 8) / 2       # 옛 그림이 서 있던 바닥 가운데
        cv = o[2] + .5 + (dy / 8 - dx / 16) / 2
        placed = None
        for key in cands:
            fu, fv = fp_of(meta, key, flip)
            for du, dv in ((0, 0), (-1, 0), (0, -1), (1, 0), (0, 1), (-1, -1)):
                bu, bv = round(cu - fu / 2) + du, round(cv - fv / 2) + dv
                fp = tiles_rect(bu, bv, fu, fv)
                if fp & taken or fp & stand or fp & walls:
                    continue
                name = f'{region}_{key[:-6]}_r_burnt' if flip and key.endswith('_burnt') else f'{region}_{key}' + ('_r' if flip else '')
                placed = towngen.place_obj(name, bu, bv, fu, fv)
                taken |= tiles_rect(bu, bv, fu, fv)
                break
            if placed:
                break
        if placed is None:                            # 어디에도 안 들어가면 가장 작은 것을 제자리에
            key = cands[-1]
            fu, fv = fp_of(meta, key, flip)
            name = f'{region}_{key[:-6]}_r_burnt' if flip and key.endswith('_burnt') else f'{region}_{key}' + ('_r' if flip else '')
            placed = towngen.place_obj(name, round(cu - fu / 2), round(cv - fv / 2), fu, fv)
            notes.append(f'{o[0]} ({o[1]},{o[2]}) 자리가 좁아 {name}')
        out.append(placed)
    m = dict(m, objects=rest + out)
    return m, len(olds), notes


def scene_map(path, sid, new_map):
    """장면 하나의 Map만 바꾼다 (파일의 손질된 모양은 그대로)"""
    t = open(path).read()
    a = t.index(f'"{sid}": {{')
    b = t.index('"Map":', a)
    e = t.index('\n', b)
    t = t[:b] + re.sub(r'"Map": "[^"]*"', f'"Map": "{new_map}"', t[b:e], count=1) + t[e:]
    json.loads(t)
    open(path, 'w').write(t)


def main(work, apply):
    towngen.ROOT = os.path.join(work, 'root')
    gfx = os.path.join(VER5, 'assets/graphics')
    scenes_dir = os.path.join(VER5, 'assets/scenes')
    out_dir = os.path.join(gfx, 'maps') if apply else os.path.join(work, 'swap')
    os.makedirs(out_dir, exist_ok=True)
    jobs = [(mid, mid, r) for mid, r in REGION.items()] + [(new, src, r) for new, (src, r, _) in SPLIT.items()]
    written = []
    for new, src, region in jobs:
        m = json.load(open(os.path.join(gfx, 'maps', src + '.json')))
        if new != src:
            m = dict(m, id=new, name=m.get('name', '') + ' (' + {'zhongyuan': '중원', 'huainan': '회남', 'jiangnan': '강남'}[region] + ')')
        m, n, notes = swap_map(m, region, scenes_dir, src)
        p = os.path.join(out_dir, new + '.json')
        json.dump(m, open(p, 'w'), ensure_ascii=False)
        written.append(p)
        print(f'{new}: 옛 집 {n}채 → {region}', *notes, sep='\n  ')
    subprocess.run(['go', 'run', './cmd/_mapfmt', *written], cwd=VER5, check=True)
    if apply:
        idx_path = os.path.join(gfx, 'index.json')
        idx = json.load(open(idx_path))
        for new in SPLIT:
            if f'maps/{new}.json' not in idx['maps']:
                idx['maps'].append(f'maps/{new}.json')
        json.dump(idx, open(idx_path, 'w'), ensure_ascii=False, indent=1)
        open(idx_path, 'a').write('\n')
        for new, (src, region, sids) in SPLIT.items():
            for f in sorted(os.listdir(scenes_dir)):
                p = os.path.join(scenes_dir, f)
                if not f.endswith('.json'):
                    continue
                t = open(p).read()
                for sid in sids:
                    if f'"{sid}": {{' in t:
                        scene_map(p, sid, new)
                        print(f'  장면 {sid} → {new}')


if __name__ == '__main__':
    main(sys.argv[1] if len(sys.argv) > 1 else os.path.join(HERE, 'work'), '--apply' in sys.argv)
