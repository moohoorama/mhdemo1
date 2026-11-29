"""성·마을을 다시 짠 뒤 사람을 그 사람이 있어야 할 곳으로 (11-29).

절대 좌표로 적힌 탐험 인물·장면 자리가 옛 건물 자리를 가리켜 어긋나는 것을 고친다.
- 장소와 관련 있는 사람(이름으로): 매대(장사) · 건물 문(주점·도구점·관청·저택·창고) · 성문 · 연병장 · 우물 · 물가.
- 이름은 달라도 원래 맵에서 역할 건물 문 5칸 안에 서 있던 사람(간옹·관우 같은 장수 포함)은 그 건물 문으로.
- 지금 자리가 이미 그곳 가까이(6칸 안)면 그대로.
- 한 사람의 판(노인, 노인@after)은 옛 자리가 같으면 새 자리도 같게 — 갈리면 탐험과 장면이 이어지지 않는다.
- 새 자리는 홀수 소타일(정수 게임 칸), 물건·벽·물이 없고 다른 사람·출구와 한 칸 띄운 곳.
- 장면: 같은 사람이 옛 탐험 자리에 서 있던 것은 새 자리로, 옛 역할 건물 문 5칸 안의 자리는 문이 옮겨 간 만큼 옮긴다.
"""
import math
import re

# 이름 → 있어야 할 곳 (위에서부터 먼저 맞는 것)
PLACE = [
    ('stall', r'^(상인|장터 상인|장사꾼|소금 장수|비단 장수|피난 상인|장꾼|행상|늙은 장사치)$'),
    ('tavern', r'(주점|술꾼|주막|주모|술장수)'),
    ('shop', r'(도구점|늙은 점원)'),
    ('yamen', r'^(관병|관청 문지기|관청 병사|현병|양양 문지기|양양 병사|채씨 병사)$'),
    ('mansion', r'(저택 문지기|장군 댁 문지기|집안 하인|^하인$|승상부 병사|궁문 병사)'),
    ('well', r'(우물가|빨래하는)'),
    ('gate', r'^(성문 병사|수비병|하비병)$'),
    ('drill', r'^(의병|조조군|원소군 병사|교관|무술 사범|병사|단양병|북해병)$'),
    ('water', r'(뱃사공|나루 일꾼|어부)'),
]
DRILL_NAMES = PLACE[7][1]
NEAR, FAR = 5, 6


def base_name(key):
    return re.split(r'[#@]', key)[0].strip()


def place_of(key):
    n = base_name(key)
    for kind, rx in PLACE:
        if re.search(rx, n):
            return kind
    return None


def odd(x):
    return x if x % 2 else x + 1


class Ground:
    """새 맵에서 사람이 설 수 있는 소타일"""

    def __init__(self, d, closed):
        self.d, self.closed = d, closed
        self.ox, self.oy = d['origin']
        self.W2, self.H2 = 2 * d['size'][0], 2 * d['size'][1]

    def glyph(self, t):
        u, v = t
        g = self.d['ground']
        if 0 <= v - self.oy < len(g) and 0 <= u - self.ox < len(g[0]):
            return g[v - self.oy][u - self.ox]
        return '#'

    def ok(self, t, taken, exits=(), talkers=()):
        u, v = t
        if any(max(abs(u - a), abs(v - b)) < 3 for a, b in exits):      # 출구 이름표와 겹치지 않게
            return False
        if any(max(abs(u - a), abs(v - b)) < 5 for a, b in talkers):    # 혼잣말 말풍선끼리 붙지 않게
            return False
        if not (1 <= u < self.W2 - 1 and 1 <= v < self.H2 - 1):
            return False
        if self.glyph(t) in '~#' or any((u + a, v + b) in self.closed for a in (-1, 0, 1) for b in (-1, 0, 1)):
            return False
        return all(max(abs(u - a), abs(v - b)) >= 2 for a, b in taken)


def ring(center, r0, r1):
    """center 둘레 r0..r1 칸의 홀수 소타일, 가까운 것부터"""
    cu, cv = center
    out = []
    for u in range(cu - r1 - 1, cu + r1 + 2):
        for v in range(cv - r1 - 1, cv + r1 + 2):
            if u % 2 and v % 2:
                dd = max(abs(u - cu), abs(v - cv))
                if r0 <= dd <= r1:
                    out.append((math.hypot(u - cu, v - cv), (u, v)))
    return [t for _, t in sorted(out)]


def spots(kind, d, res, exits_new):
    """그 장소 둘레에 사람이 설 만한 소타일들의 중심 (여럿이면 가까운 순으로 쓴다)"""
    objs = d['objects']
    if kind in ('tavern', 'shop', 'yamen', 'mansion', 'smithy'):
        pr = (res.get('roles') or {}).get(kind)
        if not pr:
            return []
        x, y = pr['door']
        out = (0, 1) if not pr['name'].endswith('_r') else (1, 0)
        return [(x + out[0] * 2, y + out[1] * 2)]
    if kind == 'stall':
        return [(o[1] + 1, o[2] + 2) for o in objs if o[0].startswith('market_stall')]
    if kind == 'well':
        return [(o[1] + 1, o[2] + 1) for o in objs if o[0] == 'well']
    if kind == 'gate':
        st = {'SE': (1, 0), 'SW': (0, 1), 'NW': (-1, 0), 'NE': (0, -1)}
        return [(e['at'][0] - st[e['dir']][0] * 4, e['at'][1] - st[e['dir']][1] * 4) for e in exits_new if e['id'].startswith('성문')]
    if kind == 'drill':
        r = res.get('drill')
        return [((r[0] + r[2]) // 2, (r[1] + r[3]) // 2)] if r else []
    if kind == 'water':
        g = d['ground']
        ox, oy = d['origin']
        W2, H2 = 2 * d['size'][0], 2 * d['size'][1]
        return [(u + ox, v + oy) for v, row in enumerate(g) for u, c in enumerate(row)
                if c == '~' and 0 <= u + ox < W2 and 0 <= v + oy < H2][:40]
    return []


def relocate(d, res, closed, areas_old, areas_new, map_id, exits_new):
    """탐험 지역(이 맵을 쓰는 것)의 사람을 있어야 할 곳으로. 옮긴 것 [(파일/지역, 이름, 옛 자리, 새 자리, 장소)]"""
    ground = Ground(d, closed)
    old_doors = {}                                  # 역할 → 옛 문 (원래 탐험 출구)
    for (f, k), a in areas_old.items():
        for e in a.get('Exits') or []:
            if e.get('_role'):
                old_doors.setdefault(e['_role'], tuple(e['At']))
    moved = []
    for (f, k), a in areas_new.items():
        old = areas_old.get((f, k)) or {}
        people = a.get('People') or {}
        exits = [tuple(e['At']) for e in a.get('Exits') or []]
        taken = list(exits) + ([tuple(a['At'])] if a.get('At') else [])
        fixed = {}
        for key, p in people.items():
            if 'At' not in p:
                continue
            kind = place_of(key)
            op = ((old.get('People') or {}).get(key) or {}).get('At')
            if kind is None and op:                 # 원래 역할 건물 문 가까이 있던 사람
                near = [(math.dist(op, at), r) for r, at in old_doors.items() if math.dist(op, at) <= NEAR]
                if near:
                    kind = min(near)[1]
            if kind == 'smithy':
                kind = None                         # 대장장이는 이미 대장간 앞 (patch_scenario)
            centers = spots(kind, d, res, exits_new) if kind else []
            if p.get('Move', {}).get('Patrol'):     # 순찰하는 사람은 길을 따라 그대로
                centers = []
            if not centers or min(math.dist(p['At'], c) for c in centers) <= FAR:
                fixed[key] = tuple(p['At'])
                continue
            fixed[key] = None
            p['_kind'], p['_centers'] = kind, centers
        taken += [t for t in fixed.values() if t]
        talkers = [tuple(p['At']) for k, p in people.items() if p.get('Chatter') and fixed.get(k)]
        same = {}                                   # 한 사람의 판(이름@...)은 같은 옛 자리면 같은 새 자리
        for key, p in people.items():
            if fixed.get(key, 1) is not None:
                continue
            kind, centers = p.pop('_kind'), p.pop('_centers')
            who = (key.split('@')[0], tuple(p['At']))
            if who in same:
                moved.append((f'{f}/{k}', key, list(p['At']), list(same[who]), kind))
                p['At'] = list(same[who])
                continue
            ranked = sorted(centers, key=lambda c: math.dist(p['At'], c))
            new = None
            for c in ranked:
                for t in ring(c, 0, 6):
                    if ground.ok(t, taken, exits, talkers if p.get('Chatter') else ()):
                        new = t
                        break
                if new:
                    break
            if new is None:
                continue
            moved.append((f'{f}/{k}', key, list(p['At']), list(new), kind))
            p['At'] = list(new)
            same[who] = new
            taken.append(new)
            if p.get('Chatter'):
                talkers.append(new)
    return moved, old_doors
