"""Builds index.html: a proposed new cost for every trait that costs 500 today, grouped by where it is learned."""
import html
import json
import os
import sys

ROOT = sys.argv[1]  # ver5 directory
OUT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "index.html")
load = lambda p: json.load(open(os.path.join(ROOT, p)))
traits = load("assets/data/traits.json")["Traits"]
classes = load("assets/data/classes.json")["Classes"]
chars = {**load("assets/data/characters.json")["Characters"], **load("assets/data/characters_story.json")["Characters"]}
equip = load("assets/data/equipment.json")
equip = equip.get("Equipment", equip)

PRE = {"유비", "관우", "장비", "간옹", "번궁", "조운", "손건", "진진", "고순", "번아", "미축", "미방", "관평", "주창", "유벽"}
TIER = {0: "초급", 1: "중급", 2: "상급"}
DEL = {"disrupt_prep", "press_prep", "slander_prep"}

# id -> (proposed cost, reason). Cost equal to 500 means it stays.
P = {
    # learned by officers who join after 강하
    "vanguard": (1500, "매 자기 차례 공격력 +20% 버프라 사실상 상시 +20%. 공격력 증가(+10%)가 1000이다."),
    "forced_march": (1500, "자신과 주변 8칸 아군의 이동력 +2를 매 차례. 이동 특성 가운데 가장 세다."),
    "insight": (1500, "적의 공격·상태 책략을 하나도 받지 않는다. 원거리 공격만 막는 간접공격면역이 1200이다."),
    "deep_scheme": (1500, "성공한 책략이 모두 치명타. 물리 쪽 같은 효과인 필살이 1500이다."),
    "cunning": (1000, "책략 사거리 +2. 원거리 사거리 +2인 원시가 1000이다."),
    "eight_formation": (1200, "3×3 범위 강화·약화를 한 번에 거는 병법. 무쌍술·난사가 1200이다."),
    "chain": (1200, "단일 책략이 한 명에게 더 걸린다. 범위를 넓히는 고유 특성."),
    "civil_martial": (1000, "공격력·정신력 중 낮은 쪽을 평균까지. 근성·개전 같은 상시 보정이 1000이다."),
    "iron_lock": (1200, "주변 아군 모두에게 매 차례 방어력 +20%. 자신만 +10%인 방어력 증가가 1000이다."),
    # stays: tuned by the user for officers who join before 강하, or fixed by an earlier decision
    "medicine": (500, "번아 고유. 강하 전 장수라 직접 맞추신 값."),
    "generosity": (500, "미축 고유. 강하 전 장수라 직접 맞추신 값."),
    "first_aid": (500, "미방 고유이자 흉적·권사 풀. 강하 전 장수라 직접 맞추신 값."),
    # class pools
    "diagonal": (700, "초급 강(4방 → 8방, 공격 범위를 넓힘)."),
    "drain": (700, "중급 중(권사 풀). 물리 피해의 10% 회복."),
    "dash": (700, "초급 강. 기병 전용이 되지만 이동력 +1은 큰 효과. 이름은 기병기동술로."),
    "accuracy_up": (500, "초급 중. 명중 +5%p."),
    "evade_up": (500, "초급 중. 회피 +5%p(보법 +15%p가 1000)."),
    "grass_footing": (500, "초급 중. 지형 보정 +5%."),
    "aim_prep": (500, "자기 강화 병법. 대비·장전·기합과 같은 무리."),
    "fire_arrow_art": (700, "중급 중(노병 풀). 같은 단계의 원거리 병법 저격이 700이다."),
    "plunder": (500, "초급 중. 돈만 얻는다."),
    "fire": (500, "책략 뿌리(11-15 규칙: 구휼·화계·수계·지계 500)."),
    "water": (500, "책략 뿌리. 11-15에 500 그대로 두기로 지정하셨다."),
    "earth": (500, "책략 뿌리(11-15 규칙)."),
    "focus": (500, "자기 강화 병법. 같은 중급의 장전을 11-15에 500으로 지정하셨다."),
    "brace_prep": (500, "자기 강화 병법."),
    "counter_art": (500, "자기 태세 병법."),
    "reload_prep": (500, "11-15에 500 그대로 두기로 지정하셨다."),
    "spirit_prep": (500, "자기 강화 병법."),
    "status_cure": (700, "구휼 갈래 특성. 구휼강화·구휼확산이 700이다."),
    "castle_footing": (500, "11-26 병종 개편에서 500으로 정했다."),
    "water_footing": (500, "11-26 병종 개편에서 500으로 정했다."),
    "mountain_footing": (500, "11-26 병종 개편에서 500으로 내렸다(법정도 배움)."),
    "counter_ward": (500, "11-15에 500 그대로 두기로 지정하셨다."),
    "foresight": (500, "초급 중. 병법치 1/4로 시작."),
    "pierce": (1000, "상급(전차대 Lv60)·장팔사모. 뒤 1칸 50%로, 횡격(양옆 40%) 1200·횡베기(네 칸 30%) 1500보다 한 단계 아래."),
    # equipment only: no one pays points for these
    "gale": (1200, "이동력 +2. 기병기동술(+1) 700의 두 배 효과."),
    "rough_terrain": (1000, "지형 이동 비용 무시. 규칙을 바꾸는 효과."),
    "meditate_art": (700, "병력 5%로 병법치 20%를 바꾸는 병법."),
    "half_cost": (1500, "병법치 소모 절반. 책략 장수의 화력을 두 배 가까이 늘린다."),
    # enemy officers only
    "retaliate": (1200, "사거리와 관계없이 모든 물리 공격에 반격. 규칙을 바꾸는 효과."),
    "charge": (1000, "견제(ZOC) 무시."),
    "horse_archery": (1200, "근접 기병이 2칸 사격. 규칙을 바꾸는 효과."),
    "ironwall": (1200, "한 번에 최대 병력 10% 넘는 피해는 절반."),
    "diamond": (1000, "치명타를 막는다."),
    "spell_reflect": (1500, "공격 책략을 그대로 되돌린다."),
    "counter_scheme": (1000, "반계 위에서 상태 책략까지 되돌린다."),
    "strict_order": (1000, "군율(700) 위에서 인접 아군까지 상태이상 면역."),
    "self_ward": (1000, "방어력·정신력 중 낮은 쪽을 평균까지. 문무겸비와 같은 방식."),
    "fire_god": (1500, "화계 위력 +20%, 반드시 명중·치명타."),
    "blood_pay": (700, "병법치가 모자랄 때 병력으로 대신 낸다."),
    "tenacity": (1000, "개전(1000)의 책략판."),
    "flood": (1200, "수계 책략 필살."),
    "deadly_poison": (700, "독 피해 2배(독공 위에)."),
    "taoism": (1200, "인접 아군이 매 차례 10% 회복. 자신만 회복하는 의협이 1000이다."),
    "four_generations": (700, "주변 아군 1기당 +3%. 일당백(적 1기당 +3%)이 700이다."),
    "shift_blame": (1200, "해로운 상태를 풀고 인접 적에게 넘긴다. 풀기만 하는 침착이 1200이다."),
    "spell_leech": (1000, "공격 책략마다 10% 회복. 매 차례 10% 회복하는 의협이 1000이다."),
    # no one has these
    "square_strike": (700, "사방격(원)에 대각선 20%를 더할 뿐이다."),
    "fallen_phoenix": (1000, "상대 조건(문관) 필살. 추살(병력 절반 이하 필살)이 1000이다."),
    "feint": (1000, "공격 책략 반드시 명중. 백발백중이 1000이다."),
    "rapid_growth": (1000, "병법치 회복 2배."),
    "inspire_prep": (1000, "아군 1기의 다음 물리 공격 필살."),
    "extend_prep": (1000, "아군 1기의 사거리 +1."),
    "stance_prep": (1200, "아군 공격 범위를 찔러·사방·팔방으로 바꾼다."),
}
for d in DEL:
    P[d] = (None, "효과 없는 특성 삭제 결정(연결된 책략이 폐지됨).")

# The other session's buff/debuff cost plan (result/20261202/dialogue-addressee-and-buff-balance) for traits still at 500.
OTHER = {k: "책략 하나 사용 권한 → 500" for k in
         ["focus", "reload_prep", "spirit_prep", "inspire_prep", "disrupt_prep", "press_prep", "slander_prep", "extend_prep", "stance_prep", "eight_formation"]}


def sources(tid):
    learn_pre, learn_post, npc, eq, cls = [], [], [], [], []
    for c in classes.values():
        if tid in (c.get("Pool") or []) or any(p["Trait"] == tid for p in c.get("Plan") or []):
            cls.append((c["Tier"], c["Name"]))
    for c in chars.values():
        if c.get("Playable") and tid in (c.get("Learn") or []):
            (learn_pre if c["Name"] in PRE else learn_post).append(c["Name"])
        elif tid in (c.get("Traits") or []):
            npc.append(c["Name"])
    for e in equip.values():
        if isinstance(e, dict) and tid in (e.get("Traits") or []) + (e.get("Learn") or []):
            eq.append(e["Name"])
    return learn_pre, learn_post, npc, eq, sorted(set(cls))


GROUPS = [
    ("post", "강하 뒤 합류 장수가 배우는 특성", "이번 조정의 핵심입니다. 강하 전 장수처럼 효과의 세기로 값을 정했습니다."),
    ("class", "병종 특성", "11-15에 정하신 중급·상급 값에 초급을 더해 맞췄습니다. 초급 강 700·중 500입니다."),
    ("pre", "강하 전 장수의 고유 특성", "직접 맞추신 값이라 그대로 둡니다."),
    ("equip", "장비로만 붙는 특성", "특성치를 내고 배우는 일이 없어 표시용입니다. 청공을 1500으로 정하신 것에 맞춰 세기대로 적었습니다."),
    ("npc", "적 장수만 가진 특성", "지금은 특성치가 쓰이지 않습니다. 나중에 아군이 배우게 될 때를 위한 값입니다."),
    ("none", "가진 곳이 없는 특성", "병종·장수·장비 어디에도 없습니다. 값만 맞춰 둡니다."),
    ("del", "삭제 예정", "효과 없는 특성 삭제 결정에 따라 지웁니다."),
]

rows = {g[0]: [] for g in GROUPS}
missing = []
for tid, t in traits.items():
    if t.get("Cost") != 500:
        continue
    if tid not in P:
        missing.append(tid)
        continue
    pre, post, npc, eq, cls = sources(tid)
    if tid in DEL:
        g = "del"
    elif pre:
        g = "pre"
    elif cls:
        g = "class"
    elif post:
        g = "post"
    elif eq:
        g = "equip"
    elif npc:
        g = "npc"
    else:
        g = "none"
    where = []
    if cls:
        low = min(c[0] for c in cls)
        where.append(f"병종 {TIER[low]}: " + "·".join(dict.fromkeys(n for _, n in cls)))
    if pre or post:
        where.append("배우는 장수: " + "·".join(pre + post))
    if eq:
        where.append("장비: " + "·".join(dict.fromkeys(eq)))
    if npc:
        where.append("적 장수: " + "·".join(dict.fromkeys(npc)))
    cost, why = P[tid]
    rows[g].append({"id": tid, "name": t["Name"], "desc": t.get("Desc", ""), "where": where, "cost": cost, "why": why, "other": OTHER.get(tid, "")})
if missing:
    sys.exit(f"no proposal for {missing}")

total = sum(len(v) for v in rows.values())
raised = sum(1 for v in rows.values() for r in v if r["cost"] and r["cost"] > 500)
kept = sum(1 for v in rows.values() for r in v if r["cost"] == 500)
deleted = len(rows["del"])

before, after = {}, {}
for tid, t in traits.items():
    c = t.get("Cost", 0)
    before[c] = before.get(c, 0) + 1
    if tid in DEL or tid in {"hinder", "stratagem_boost"}:  # the other two dead traits cost 700 and 1000
        continue
    n = P[tid][0] if c == 500 else c
    after[n] = after.get(n, 0) + 1
for tid, n in {"roar": 1200, "break_line": 1200, "suppressing_shot": 1200}.items():
    old = traits[tid]["Cost"]
    after[old] -= 1
    after[n] = after.get(n, 0) + 1

E = html.escape


def cost_cell(r):
    if r["cost"] is None:
        return '<td class="cost"><span class="old">500</span> → <b class="del">삭제</b></td>'
    if r["cost"] == 500:
        return '<td class="cost"><b class="same">500 그대로</b></td>'
    return f'<td class="cost"><span class="old">500</span> → <b class="up">{r["cost"]}</b></td>'


def table(g):
    out = ['<div class="scroll"><table class="full"><thead><tr><th>특성</th><th>효과</th><th>가진 곳</th><th>특성치</th><th>근거</th></tr></thead><tbody>']
    order = sorted(rows[g], key=lambda r: (-(r["cost"] or 0), r["name"]))
    for r in order:
        out.append(
            f'<tr><td class="nm">{E(r["name"])}<small>{E(r["id"])}</small></td><td class="desc">{E(r["desc"])}</td>'
            f'<td class="src">{"<br>".join(E(w) for w in r["where"]) or "없음"}</td>{cost_cell(r)}<td class="why">{E(r["why"])}'
            + (f'<span class="other">다른 세션 안: {E(r["other"])}</span>' if r["other"] and r["cost"] not in (None, 500) else "") + "</td></tr>"
        )
    out.append("</tbody></table></div>")
    return "".join(out)


sections = []
for g, title, note in GROUPS:
    if not rows[g]:
        continue
    up = sum(1 for r in rows[g] if r["cost"] and r["cost"] > 500)
    sections.append(
        f'<section id="{g}"><div class="sec-head"><h2>{E(title)} <span class="count">{len(rows[g])}개 · 올림 {up}</span></h2>'
        f"<p>{E(note)}</p></div>{table(g)}</section>"
    )

costs = sorted(set(before) | set(after))
dist = "".join(
    f"<tr><td class=\"num\">{c}</td><td class=\"num\">{before.get(c, 0)}</td><td class=\"num\">{after.get(c, 0)}</td></tr>" for c in costs
)

page = open(os.path.join(os.path.dirname(os.path.abspath(__file__)), "page.src.html")).read()
page = page.replace("<!--SUMMARY-->", f"""
<div class="tiles">
  <div class="tile"><small>특성치 500</small><strong>{total}</strong><span>개</span></div>
  <div class="tile up"><small>올림</small><strong>{raised}</strong><span>개</span></div>
  <div class="tile"><small>500 그대로</small><strong>{kept}</strong><span>개</span></div>
  <div class="tile del"><small>삭제</small><strong>{deleted}</strong><span>개</span></div>
</div>""")
page = page.replace("<!--SECTIONS-->", "\n".join(sections))
page = page.replace("<!--DIST-->", dist)
open(OUT, "w").write(page)
print("total", total, "raised", raised, "kept", kept, "deleted", deleted, {g: len(v) for g, v in rows.items()})
