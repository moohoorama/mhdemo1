"""towngen 결과를 게임에 반영한다 (사용자 승낙 뒤).

1. 지역 건물(work/reg)·줄 타일(work/lines)·회남 흙탕물 판(_mud)을 assets_candidate/tiles에 넣고 tiles.json에 올린다.
2. tools/build_extra.py로 extra 시트를 다시 굽는다.
3. scene.json에 줄 조각 집안(walls)과 건물 바닥(footprints)을 넣는다.
4. 미리보기 루트(work/root)에서 생성한 맵과 towngen이 고친 탐험·장면 파일을 ver5/assets로 옮긴다.

  python3 tools/towngen/apply.py [WORK]
"""
import json
import math
import re
import os
import shutil
import subprocess
import sys

from PIL import Image

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from recolor import burnt, mud  # noqa: E402

HERE = os.path.dirname(os.path.abspath(__file__))
VER5 = os.path.dirname(os.path.dirname(HERE))
CAND = os.path.join(os.path.dirname(VER5), 'assets_candidate')


ROOMS = {'S_tool_shop', 'S_tavern', 'S_zhuo_office', 'S_xiaopei_office', 'S_council', 'S_liu_house', 'S_mansion'}
MADE = 'regional town building / wall line, pixel art on the small-tile grid (tools/towngen)'


def items(work):
    """(이름, 그림 경로, 그림자 마스크 경로 또는 None, 메타, 줄 조각인가)"""
    out = []
    reg = os.path.join(work, 'reg')
    for region in sorted(os.listdir(reg)):
        d = os.path.join(reg, region)
        if not os.path.isdir(d):
            continue
        for n, m in json.load(open(os.path.join(d, 'meta.json'))).items():
            mask = os.path.join(d, n + '_shadow.png')
            out.append((f'{region}_{n}', os.path.join(d, n + '.png'), mask if os.path.exists(mask) else None, m, False))
            if not n.startswith('field_'):
                if region == 'huainan':
                    out.append((f'{region}_{n}_mud', os.path.join(d, n + '.png'), mask if os.path.exists(mask) else None, m, 'mud'))
                out.append((f'{region}_{n}_burnt', os.path.join(d, n + '.png'), mask if os.path.exists(mask) else None, m, 'burnt'))
    lines = os.path.join(work, 'lines')
    for region in sorted(os.listdir(lines)):
        lp = os.path.join(lines, region, 'lines.json')
        if not os.path.exists(lp):
            continue
        for n, m in json.load(open(lp)).items():
            mask = os.path.join(lines, region, n + '_shadow.png')
            out.append((n, os.path.join(lines, region, n + '.png'), mask if os.path.exists(mask) else None, m, 'line'))
    props = os.path.join(work, 'props')
    if os.path.exists(os.path.join(props, 'meta.json')):
        for n, m in json.load(open(os.path.join(props, 'meta.json'))).items():
            out.append((n, os.path.join(props, n + '.png'), None, m, 'prop'))
    return out


def tiles(work):
    tj = os.path.join(CAND, 'tiles/tiles.json')
    doc = json.load(open(tj))
    sprites = doc['sprites']
    scene_path = os.path.join(VER5, 'assets/graphics/scene.json')
    scene = json.load(open(scene_path))
    walls, feet = {}, {}
    n_new = 0
    for name, png, mask, m, kind in items(work):
        im = Image.open(png).convert('RGBA')
        if kind == 'mud':
            im = mud(im)
        elif kind == 'burnt':
            im = burnt(im)
        dst = f'tiles/{name}.png'
        im.save(os.path.join(CAND, dst))
        e = {'file': dst, 'size': list(im.size), 'pivot': list(m['pivot']), 'layer': 'object', 'scale': 'scene', 'made': MADE}
        if kind == 'prop':                      # 문 햇빛·이정표: 바닥 칸을 차지하지 않는다
            e['layer'], e['shadow'] = m['layer'], False
            n_new += name not in sprites
            sprites[name] = e
            continue
        field = '_field_' in name
        piece = kind == 'line' and '_gate_' not in name and name.rsplit('_', 1)[-1].isdigit()
        if field:
            e['layer'] = 'ground'
            e['shadow'] = False
        if mask:
            mdst = f'tiles/{name}_shadow.png'
            shutil.copyfile(mask, os.path.join(CAND, mdst))
            e['shadow_mask'] = {'file': mdst, 'pivot': list(m['shadow_pivot'])}
        elif piece:
            e['shadow'] = False
        n_new += name not in sprites
        sprites[name] = e
        if piece:
            fam = name.rsplit('_', 1)[0]
            if fam not in scene['walls']:
                walls[fam] = {'piece': fam}
        elif not field:
            fu, fv = m['footprint']
            if name not in scene['footprints']:
                feet[name] = [-fu / 2, -fv / 2, fu, fv]
    json.dump(doc, open(tj, 'w'), ensure_ascii=False, indent=1)
    open(tj, 'a').write('\n')
    scene_text(scene_path, walls, feet)
    return n_new


def scene_text(path, walls, feet):
    """scene.json은 손으로 다듬은 모양이라 다시 쓰지 않고 줄을 끼워 넣는다: walls 끝에 줄 조각 집안, footprints 첫머리에 건물"""
    t = open(path).read()
    c = lambda x: json.dumps(x, ensure_ascii=False, separators=(', ', ': '))
    if walls:
        a = t.index('\n "walls": {')
        b = t.index('\n', a + 1)
        line = t[a:b]
        assert line.endswith('}},'), line
        add = ''.join(f',\n  {c(k)}: {c(v)}' for k, v in walls.items())
        t = t[:a] + line[:-2] + add + '},' + t[b:]
    if feet:
        a = t.index('\n "footprints": {') + len('\n "footprints": {')
        t = t[:a] + ''.join(f'\n  {c(k)}: {c(v)},' for k, v in feet.items()) + t[a:]
    json.loads(t)
    open(path, 'w').write(t)


def map_text(m):
    """저장소 맵 파일 모양: 위 단계 키 한 줄씩, 바닥 줄·물건·줄은 한 줄에 하나"""
    c = lambda x: json.dumps(x, ensure_ascii=False, separators=(',', ':'))
    out = []
    for k, v in m.items():
        if isinstance(v, list) and v and isinstance(v[0], (str, list)) and k in ('ground', 'height', 'objects', 'walls'):
            body = ',\n'.join('  ' + c(x) for x in v)
            out.append(f' {c(k)}: [\n{body}\n ]')
        else:
            out.append(f' {c(k)}: {c(v)}')
    return '{\n' + ',\n'.join(out) + '\n}\n'


def smith_scene(root):
    """2장 대장간 장면은 저장소 글 모양을 살려 맵·걸음·방향만 바꾼다"""
    sc = json.load(open(os.path.join(root, 'scenes/ch02.json')))['Scenes']['c02-e-smith']
    k1 = sc['Beats']['c02-k1'][0]
    move, faces = k1[0][0]['Move'], {st['Actor']: st['Face'] for st in k1[1]}
    p = os.path.join(VER5, 'assets/scenes/ch02.json')
    t = open(p).read()
    a = t.index('"c02-e-smith": {')
    b = t.index('"c02-k2": [', a)
    seg = t[a:b]
    seg = re.sub(r'"Map": "[^"]*"', f'"Map": "{sc["Map"]}"', seg, count=1)
    seg = re.sub(r'\{"Actor": "유비", "Move": \[[^\]]*\]\}', f'{{"Actor": "유비", "Move": [{move[0]}, {move[1]}]}}', seg, count=1)
    seg = re.sub(r'\{"Actor": "유비", "Face": "[A-Z]+"\}, \{"Actor": "대장장이", "Face": "[A-Z]+"\}',
                 f'{{"Actor": "유비", "Face": "{faces["유비"]}"}}, {{"Actor": "대장장이", "Face": "{faces["대장장이"]}"}}', seg, count=1)
    open(p, 'w').write(t[:a] + seg + t[b:])
    return 'scenes/ch02.json (c02-e-smith)'


def data(work):
    """맵(roles/에 남은 것)과 미리보기 루트에서 바뀐 탐험 파일, 2장 대장간 장면"""
    root = os.path.join(work, 'root/assets')
    moved = []
    for f in sorted(os.listdir(os.path.join(work, 'root/roles'))):
        m = f[:-5]
        art = json.load(open(os.path.join(root, 'graphics/maps', m + '.json')))
        open(os.path.join(VER5, 'assets/graphics/maps', m + '.json'), 'w').write(map_text(art))
        moved.append(f'maps/{m}.json')
    moved.append(smith_scene(root))
    towns = {f[:-5] for f in os.listdir(os.path.join(work, 'root/roles'))}
    gen = os.path.join(root, 'scenario/hero')
    for f in sorted(os.listdir(gen)):
        if not f.startswith('explore') or not f.endswith('.json'):
            continue
        dst = os.path.join(VER5, 'assets/scenario/hero', f)
        new, cur = json.load(open(os.path.join(gen, f))), json.load(open(dst))
        before = json.dumps(cur, ensure_ascii=False)
        for k in list(cur.get('Areas') or {}):          # towngen이 고치는 것만: 성 맵 지역의 출구·사람·표지, 뺀 실내 대장간
            na = (new.get('Areas') or {}).get(k)
            if na is None:
                if cur['Areas'][k].get('Map') == 'S_weapon_shop':
                    del cur['Areas'][k]
                continue
            if na.get('Map') in towns or na.get('Map') in ROOMS:      # 실내는 출구 자리·방향만 바뀐다
                for field in (('Exits', 'People', 'Signs') if na.get('Map') in towns else ('Exits',)):
                    if field in na:
                        cur['Areas'][k][field] = na[field]
        if json.dumps(cur, ensure_ascii=False) != before:
            json.dump(cur, open(dst, 'w'), ensure_ascii=False, indent=1)
            moved.append(f'scenario/hero/{f}')
    return moved


def walk_ok(sc, edit, edits, gr):
    """장면에서 이 배우의 자리를 옮긴 뒤에도 걸음(u 먼저, 그다음 v)이 막힌 칸을 지나지 않는지. 순찰하는 배우는 옮기지 않는다"""
    sid, actor = edit[0], edit[1]
    mine = {(e[2], tuple(e[3])): e[4] for e in edits if e[0] == sid and e[1] == actor}
    steps = list(sc.get('Ambient') or [])
    for node in sc.get('Nodes') or []:
        for line in (sc.get('Beats') or {}).get(node) or []:
            for g in line:
                steps += g
    if any(st.get('Actor') == actor and st.get('Patrol') for st in steps):
        return False
    val = lambda k, q: mine.get((k, tuple(q)), q)
    c = (sc.get('Cast') or {}).get(actor) or {}
    pos = val('Cast', c['At']) if isinstance(c.get('At'), list) else None
    small = lambda q: (math.floor(2 * q[0] + 1), math.floor(2 * q[1] + 1))
    for st in steps:
        if st.get('Actor') != actor:
            continue
        if isinstance(st.get('Enter'), list):
            pos = val('Enter', st['Enter'])
        if isinstance(st.get('Move'), list) and pos is not None:
            u, v = pos
            for q in [val('Via', x) for x in st.get('Via') or []] + [val('Move', st['Move'])]:
                n = int(max(abs(q[0] - u), abs(q[1] - v)) * 4) + 1
                for i in range(1, n + 1):          # u 먼저
                    t = small((u + (q[0] - u) * i / n, v))
                    if t in gr.closed and t != small(pos):
                        return False
                for i in range(1, n + 1):          # 그다음 v
                    t = small((q[0], v + (q[1] - v) * i / n))
                    if t in gr.closed and t != small(q):
                        return False
                u, v = q
            pos = [u, v]
    return True


TOGETHER = 4   # 장면에서 처음부터 보이는 배우끼리 이 칸 안이면 함께 선 무리


def scene_steps(sc):
    """장면의 걸음 지시 전부 (배경 걸음, 줄마다의 묶음 순서대로)"""
    steps = list(sc.get('Ambient') or [])
    for node in sc.get('Nodes') or []:
        for line in (sc.get('Beats') or {}).get(node) or []:
            for g in line:
                steps += g
    return steps


def together(sid, sc, sedits, gr):
    """장면에서 함께 선 무리는 같이 움직인다: 무리 중 누가 옮겨지면 무리 모두를 그 사람이 옮겨진 만큼 옮기고 그 배우들의
    걸음 좌표(Enter·Move·Via)도 같이 옮긴다. 옮긴 자리가 하나라도 막히거나 걸음이 막히면 무리의 이동을 모두 취소한다.
    한 사람씩 옮기면 대화하던 사이가 갈라진다 (11-29: 하비 회상에서 관우·병사만 문을 따라 옮겨지고 노파가 남아 12칸,
    신도에서 번궁만 7칸, 평원에서 마주 서서 훈련하던 현병 하나만 떨어졌다)"""
    cast = sc.get('Cast') or {}
    here = {k: c['At'] for k, c in cast.items()
            if isinstance(c, dict) and isinstance(c.get('At'), list) and len(c['At']) == 2 and not c.get('Off')}
    moved = {e[1]: e[4] for e in sedits if e[2] == 'Cast'}
    root = {k: k for k in here}

    def find(k):
        while root[k] != k:
            k = root[k]
        return k
    names = list(here)
    for i, a in enumerate(names):
        for b in names[i + 1:]:
            if math.dist(here[a], here[b]) <= TOGETHER:
                root[find(a)] = find(b)
    groups = {}
    for k in names:
        groups.setdefault(find(k), []).append(k)
    small = lambda c: (math.floor(2 * c[0] + 1), math.floor(2 * c[1] + 1))
    out = [e for e in sedits if e[1] not in here]
    steps = scene_steps(sc)
    for members in groups.values():
        mine = [e for e in sedits if e[1] in members]
        movers = [k for k in members if k in moved]
        if not movers or len(movers) == len(members):
            out += mine
            continue
        d = (moved[movers[0]][0] - here[movers[0]][0], moved[movers[0]][1] - here[movers[0]][1])
        to = lambda q: [q[0] + d[0], q[1] + d[1]]
        group, taken = [], []
        for k in members:
            t = small(to(here[k]))
            if not gr.ok(t, taken):
                group = None
                break
            taken.append(t)
            group.append((sid, k, 'Cast', here[k], to(here[k])))
        if group is None:
            continue
        seen = set()
        for st in steps:
            k = st.get('Actor')
            if k not in members:
                continue
            for key in ('Enter', 'Move'):
                q = st.get(key)
                if isinstance(q, list) and len(q) == 2 and (k, key, tuple(q)) not in seen:
                    seen.add((k, key, tuple(q)))
                    group.append((sid, k, key, q, to(q)))
            for q in st.get('Via') or []:
                if (k, 'Via', tuple(q)) not in seen:
                    seen.add((k, 'Via', tuple(q)))
                    group.append((sid, k, 'Via', q, to(q)))
        if all(walk_ok(sc, e, group, gr) for e in group if e[2] == 'Cast'):
            out += group
    return out


def scene_people(work):
    """장면 자리를 사람 옮김표(people/<맵>.json)대로: 같은 사람이 옛 탐험 자리에 서 있던 것은 새 자리로, 옛 역할 건물 문
    5칸 안의 자리는 문이 옮겨 간 만큼 옮겨 가장 가까운 빈 정수 칸으로. 장면 파일은 바뀐 좌표만 그 자리에서 고친다
    (파일마다 다른 손질된 모양을 지킨다)"""
    import place_people
    import towngen
    towngen.ROOT = os.path.join(work, 'root')
    pdir = os.path.join(work, 'root/people')
    if not os.path.isdir(pdir):
        return []
    tables = {f[:-5]: json.load(open(os.path.join(pdir, f))) for f in os.listdir(pdir)}
    roles = os.path.join(work, 'root/roles')
    feet = json.load(open(os.path.join(VER5, 'assets/graphics/scene.json')))['footprints']
    grounds = {}

    def ground(map_id):
        if map_id not in grounds:
            d = json.load(open(os.path.join(VER5, 'assets/graphics/maps', map_id + '.json')))
            region = json.load(open(os.path.join(roles, map_id + '.json')))['region']
            meta = towngen.load_meta(region)
            closed = set()
            for o in d['objects']:
                closed |= towngen.wide_tiles(o, meta, region, feet)
                if not o[0].startswith(('stree_bush', 'puddle', 'wet_patch', 'straw_mat')):
                    closed.add((o[1], o[2]))
            for w in d.get('walls') or []:
                (a0, b0), (a1, b1) = w[1], w[2]
                closed |= {(a, b) for a in range(min(a0, a1), max(a0, a1) + 1) for b in range(min(b0, b1), max(b0, b1) + 1)}
            grounds[map_id] = place_people.Ground(d, closed)
        return grounds[map_id]

    cell = lambda q: [(q[0] - 1) // 2, (q[1] - 1) // 2]
    small = lambda c: (math.floor(2 * c[0] + 1), math.floor(2 * c[1] + 1))
    changed = []
    sdir = os.path.join(VER5, 'assets/scenes')
    ledger_path = os.path.join(HERE, 'scene_people_ledger.json')   # 옮긴 장면 좌표 (원래 값 → 새 값): 다시 돌리면 먼저 되돌린다
    ledger = json.load(open(ledger_path)) if os.path.exists(ledger_path) else {}
    for f, entries in ledger.items():
        path = os.path.join(sdir, f)
        text = open(path).read()
        text = edit_scene_text(text, [(sid, actor, key, new, old) for sid, actor, key, old, new in entries])
        open(path, 'w').write(text)
    ledger = {}
    for f in sorted(os.listdir(sdir)):
        if not (f.startswith('ch') and f.endswith('.json')):
            continue
        path = os.path.join(sdir, f)
        text = open(path).read()
        book = json.loads(text)
        edits = []                                   # (장면, 배우, 키, 옛 값, 새 값)
        for sid, sc in book['Scenes'].items():
            t = tables.get(sc.get('Map'))
            if not t:
                continue
            gr = ground(sc['Map'])
            by_person = {}
            for _, key, old, new, _ in t['moved']:
                by_person.setdefault(place_people.base_name(key), []).append((tuple(old), tuple(new)))

            def shift(pt, actor):
                st = small(pt)
                for old, new in by_person.get(place_people.base_name(actor or ''), []):
                    if max(abs(st[0] - old[0]), abs(st[1] - old[1])) <= 1:
                        return cell(new)
                for dr in t['doors']:
                    if math.dist(st, dr['old']) <= place_people.NEAR:
                        want = (st[0] + dr['new'][0] - dr['old'][0], st[1] + dr['new'][1] - dr['old'][1])
                        for q in [want] + place_people.ring((place_people.odd(want[0]), place_people.odd(want[1])), 0, 6):
                            if q[0] % 2 and q[1] % 2 and gr.ok(q, []):
                                return cell(q)
                return None
            sedits = []
            for key, c in (sc.get('Cast') or {}).items():
                if isinstance(c, dict) and isinstance(c.get('At'), list) and len(c['At']) == 2:
                    n = shift(c['At'], key)
                    if n and n != c['At']:
                        sedits.append((sid, key, 'Cast', c['At'], n))
            for st in scene_steps(sc):
                for k in ('Enter', 'Move'):              # 지나가는 사람의 순찰 끝은 건물 문을 따라 옮기지 않는다
                    if isinstance(st.get(k), list) and len(st[k]) == 2 and all(isinstance(x, (int, float)) for x in st[k]):
                        n = shift(st[k], st.get('Actor'))
                        if n and n != st[k]:
                            sedits.append((sid, st.get('Actor'), k, st[k], n))
                for q in st.get('Via') or []:
                    n = shift(q, st.get('Actor'))
                    if n and n != q:
                        sedits.append((sid, st.get('Actor'), 'Via', q, n))
            edits += together(sid, sc, sedits, gr)
        edits = [e for e in edits if walk_ok(book['Scenes'][e[0]], e, edits, ground(book['Scenes'][e[0]]['Map']))]
        if not edits:
            continue
        text = edit_scene_text(text, edits)
        ledger[f] = [list(e) for e in edits]
        json.loads(text)
        open(path, 'w').write(text)
        changed.append(f'scenes/{f} ({len(edits)})')
    json.dump(ledger, open(ledger_path, 'w'), ensure_ascii=False, indent=1)
    return changed


def edit_scene_text(text, edits):
    """장면 파일 글에서 (장면, 배우, 키, 옛 값, 새 값)대로 좌표만 바꾼다 (파일 모양은 그대로)"""
    book = json.loads(text)
    sids = list(book['Scenes'])
    for sid, actor, key, old, new in edits:
        a = text.index(json.dumps(sid, ensure_ascii=False) + ': {')
        nxt = [text.find(json.dumps(x, ensure_ascii=False) + ': {', a + 1) for x in sids[sids.index(sid) + 1:]]
        b = min([x for x in nxt if x > 0] or [len(text)])
        seg = text[a:b]
        pt = r'\[\s*' + re.escape(json.dumps(old[0])) + r'\s*,\s*' + re.escape(json.dumps(old[1])) + r'\s*\]'
        new_s = json.dumps(new)
        if key == 'Cast':
            m = re.search(re.escape(json.dumps(actor, ensure_ascii=False)) + r': \{[^{}]*"At": ' + pt, seg)
            if m:
                frag = re.sub(pt, new_s, m.group(0), count=1)
                seg = seg[:m.start()] + frag + seg[m.end():]
        else:
            def fix(m):
                step = m.group(0)
                if key == 'Via':
                    return re.sub(r'("Via": \[)(.*?)(\]\])', lambda v: v.group(1) + re.sub(pt, new_s, v.group(2) + ']', count=1)[:-1] + v.group(3), step, count=1)
                return re.sub(r'"' + key + r'": ' + pt, f'"{key}": {new_s}', step, count=1)
            seg = re.sub(r'\{"Actor": ' + re.escape(json.dumps(actor, ensure_ascii=False)) + r'[^{}]*\}', fix, seg)
        text = text[:a] + seg + text[b:]
    json.loads(text)
    return text


if __name__ == '__main__':
    work = sys.argv[1] if len(sys.argv) > 1 else os.path.join(HERE, 'work')
    print('tiles: new', tiles(work))
    subprocess.run([sys.executable, os.path.join(VER5, 'tools/build_extra.py')], check=True)
    changed = data(work)
    changed += scene_people(work)
    maps = [os.path.join(VER5, 'assets/graphics', m) for m in changed if m.startswith('maps/')]
    subprocess.run(['go', 'run', './cmd/_mapfmt', *maps], cwd=VER5, check=True)     # scenemap.Encode 모양으로
    for m in changed:
        print(' ', m)
