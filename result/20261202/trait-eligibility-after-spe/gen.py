"""Classifies every trait by how it would work after ver5/idea/spe.md is applied and writes data.json."""
import json, os, sys

ROOT = sys.argv[1]  # ver5 directory
OUT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "data.json")
load = lambda p: json.load(open(os.path.join(ROOT, p)))
traits = load("assets/data/traits.json")["Traits"]
classes = load("assets/data/classes.json")["Classes"]
chars = {**load("assets/data/characters.json")["Characters"], **load("assets/data/characters_story.json")["Characters"]}
equip = load("assets/data/equipment.json")
equip = equip.get("Equipment", equip)

GROUPS = [
    ("melee_foot", "근접 보병", ["light_infantry", "heavy_infantry", "pikeman", "guards", "dudu", "bandit", "turban", "ruffian", "outlaw", "brawler", "pugilist", "fist_saint"]),
    ("melee_horse", "근접 기병", ["light_cavalry", "heavy_cavalry", "royal_guard", "chariot"]),
    ("ranged_foot", "원거리 보병", ["archer", "crossbow", "repeating_crossbow", "catapult"]),
    ("ranged_horse", "원거리 기병", ["horse_archer", "horse_crossbow"]),
    ("civil", "문관", ["scholar", "staff_officer", "strategist", "orator", "diplomat", "sorcerer", "mystic"]),
]
group_of = {c: g for g, _, cs in GROUPS for c in cs}

# Conditions that the engine already checks when the effect fires; a holder without the ability gets nothing.
COND = {
    "melee": ("근접 공격", "원거리 병종은 근접 공격을 못 해 발휘되지 않는다.", {"melee_foot": "y", "melee_horse": "y", "ranged_foot": "n", "ranged_horse": "n", "civil": "y"}),
    "ranged": ("원거리 사격", "원거리 병종, 또는 기사를 가진 근접 기병만 쏜다.", {"melee_foot": "n", "melee_horse": "k", "ranged_foot": "y", "ranged_horse": "y", "civil": "n"}),
    "bow": ("활 사격", "원거리 사격이면서 무기가 활이어야 한다. 기사로 쏘는 기병은 창이라 안 된다.", {"melee_foot": "n", "melee_horse": "n", "ranged_foot": "y", "ranged_horse": "y", "civil": "n"}),
    "ranged_class": ("원거리 병종", "원거리 병종의 기본 공격에만 붙는다. 기사 사격에는 적용되지 않는다.", {"melee_foot": "n", "melee_horse": "n", "ranged_foot": "y", "ranged_horse": "y", "civil": "n"}),
    "melee_horse": ("근접 기병", "기병이어야 하고, 원거리 기병은 이미 쏘므로 더할 것이 없다.", {"melee_foot": "n", "melee_horse": "y", "ranged_foot": "n", "ranged_horse": "n", "civil": "n"}),
    "atk_spell": ("공격 책략", "화계·수계·지계 중 하나를 본인이나 부관이 가져야 한다.", None),
    "range_spell": ("사거리 있는 책략", "자신에게만 거는 것을 뺀 책략(공격·회복·강화·혼란)이 있어야 한다.", None),
    "single_spell": ("단일 대상 책략", "한 명에게 거는 공격·혼란·강화·회복 책략이 있어야 한다.", None),
    "hostile_spell": ("적에게 거는 책략", "공격 책략이나 혼란이 있어야 한다.", None),
    "fire": ("화계", "화계를 가져야 한다.", None),
    "water": ("수계", "수계를 가져야 한다.", None),
    "earth": ("지계", "지계를 가져야 한다.", None),
    "element": ("화계·수계·지계", "셋 중 하나를 가져야 갈래가 열린다.", None),
    "confusion": ("혼란", "혼란을 가져야 한다.", None),
    "debuff_spell": ("능력치 저하·혼란", "능력치 저하 특성이 붙은 공격 책략, 또는 혼란이 있어야 한다.", None),
    "relief": ("구휼", "구휼을 가져야 한다.", None),
    "friendly_spell": ("아군에게 거는 책략", "회복·강화처럼 자신이나 아군에게 거는 책략이 있어야 한다.", None),
    "buff2": ("2턴 이상 강화", "독려 계열·대비처럼 2턴 이상 가는 강화 책략이 있어야 한다.", None),
    "exhort": ("독려", "독려를 가져야 한다.", None),
    "spirit": ("기합", "기합을 가져야 한다.", None),
    "poison": ("독을 거는 수단", "독공처럼 독을 거는 특성이 있어야 한다.", None),
    "own_deputy": ("본인 학습 + 부관", "본인이 배운 것만 센다. 부관에게서 받으면 효과가 없다.", None),
}

A = {"dash"}
B = {"gale", "red_hare"}
F = {"hinder": "디버프 책략이 모두 폐지됨", "stratagem_boost": "봉쇄·봉격 폐지", "disrupt_prep": "교란 기술 폐지",
     "press_prep": "압박 기술 폐지", "slander_prep": "참언 기술 폐지",
     "status_double": "혼란 말고 남은 상태이상 책략이 없음(혼란은 제외 대상)"}
C = {
    "diagonal": "melee", "long_spear": "melee", "palm_wind": "melee", "impact": "melee", "qinggang_edge": "melee", "sweep_art": "melee",
    "far_sight": "ranged", "hundred_paces": "ranged", "highland_shot": "ranged", "range_power": "ranged", "dense_fire": "ranged",
    "sure_shot": "ranged", "cross_strike": "ranged", "square_strike": "ranged", "mounted_shot": "ranged", "volley": "ranged",
    "snipe_prep": "ranged", "penetrate_art": "ranged", "rapid_art": "ranged", "fire_arrow_art": "ranged",
    "cross_shot_art": "bow", "close_shot": "ranged_class", "horse_archery": "melee_horse",
    "deep_scheme": "atk_spell", "feint": "atk_spell", "tenacity": "atk_spell", "spell_leech": "atk_spell", "spell_slowness": "atk_spell",
    "spell_lower_agility": "atk_spell", "spell_lower_morale": "atk_spell", "spell_lower_attack": "atk_spell",
    "spell_lower_defense": "atk_spell", "spell_lower_mind": "atk_spell",
    "cunning": "range_spell", "chain": "single_spell", "break_formation": "hostile_spell",
    "firecraft": "fire", "fire_god": "fire", "fire_boost": "fire", "flood": "water", "water_boost": "water",
    "earthcraft": "earth", "earth_boost": "earth", "spread": "element", "terrain_craft": "element",
    "confusion_debate": "confusion", "stratagem_spread": "confusion", "lasting": "debuff_spell",
    "medicine": "relief", "relief_boost": "relief", "relief_spread": "relief", "status_cure": "relief",
    "acupuncture": "friendly_spell", "lasting_buffs": "buff2", "exhort_boost": "exhort", "spirit_spread": "spirit",
    "deadly_poison": "poison", "benevolence": "own_deputy",
}
MIXED = {"resolve_strike": "물리 치명은 누구나, 책략 치명은 공격 책략이 있어야 발휘된다.",
         "red_hare": "이동 +2와 견제 무시가 한 특성에 들어 있다."}
D = {"half_cost", "rapid_growth", "foresight", "blood_pay", "mengde_notes", "silk_kerchief", "erudition", "still_recovery", "crush", "meditate_art"}
NOTE = {
    "deputy_appoint": "부관을 둘 수 있게 한다. 부관에게서 받는 것으로는 부관을 둘 수 없다.",
    "versatile": "부관에게서 받아도 주장이 검·창을 장착할 수 있다(장착 판정이 부관 특성을 포함).",
    "attack_increase": "주장과 부관이 둘 다 배우면 합산되는 예외.",
    "defense_increase": "주장과 부관이 둘 다 배우면 합산되는 예외.",
    "mind_increase": "주장과 부관이 둘 다 배우면 합산되는 예외.",
    "agility_increase": "주장과 부관이 둘 다 배우면 합산되는 예외.",
    "morale_increase": "주장과 부관이 둘 다 배우면 합산되는 예외.",
    "fallen_phoenix": "상대 조건(문관 병종). 보유자 병종과 무관.",
    "anti_cavalry": "상대 조건(기병). 보유자 병종과 무관.",
    "pursuit": "상대 조건(병력 절반 이하).",
    "weak_point": "상대 조건(능력치 약화 상태).",
    "arrogance": "상대 조건(무력 10 이상 낮은 적).",
    "bodyguard": "원거리 병종도 공격자가 자기 사거리 안이면 반격한다.",
    "retaliate": "거리와 상관없이 반격하므로 원거리 병종도 발휘.",
}

src = {}
def add(t, kind, label, mounted=False):
    src.setdefault(t, []).append({"kind": kind, "label": label, "mounted": mounted})
for cid, c in classes.items():
    m = "mounted" in (c.get("Tags") or [])
    for t in c.get("Pool") or []:
        add(t, "pool", c["Name"], m)
    for p in c.get("Plan") or []:
        add(p["Trait"], "plan", c["Name"], m)
for cid, c in chars.items():
    for t in c.get("Traits") or []:
        add(t, "unique", c.get("Name", cid))
for eid, e in equip.items():
    if isinstance(e, dict):
        for t in e.get("Traits") or []:
            add(t, "equip", e["Name"])

# Each class learns only what it can use: check pools and plans against the conditions above.
mismatch = []
for cid, c in classes.items():
    g = group_of.get(cid)
    names = set(c.get("Pool") or []) | {p["Trait"] for p in c.get("Plan") or []}
    for t in names:
        cond = C.get(t)
        if cond and COND[cond][2] and g and COND[cond][2][g] == "n":
            mismatch.append(f"{c['Name']}:{traits[t]['Name']}")

out = []
for tid, t in traits.items():
    if tid in A:
        cat = "A"
    elif tid in B:
        cat = "B"
    elif tid in F:
        cat = "F"
    elif tid in C:
        cat = "C"
    elif tid in D:
        cat = "D"
    else:
        cat = "E"
    seen, srcs = set(), []
    for s in src.get(tid, []):
        k = (s["kind"], s["label"])
        if k not in seen:
            seen.add(k)
            srcs.append(s)
    out.append({
        "id": tid, "name": t["Name"], "kind": t.get("Kind"), "tone": t.get("Tone"), "cost": t.get("Cost", 0),
        "desc": t.get("Desc", ""), "requires": [traits[r]["Name"] for r in t.get("Requires") or [] if r in traits],
        "cat": cat, "cond": C.get(tid, ""), "mixed": MIXED.get(tid, ""), "dead": F.get(tid, ""),
        "note": NOTE.get(tid, ""), "src": srcs,
    })
json.dump({"traits": out, "cond": {k: {"label": v[0], "why": v[1], "matrix": v[2]} for k, v in COND.items()},
           "groups": [{"id": g, "name": n, "classes": [classes[c]["Name"] for c in cs]} for g, n, cs in GROUPS],
           "mismatch": mismatch}, open(OUT, "w"), ensure_ascii=False, indent=1)
from collections import Counter
print(Counter(o["cat"] for o in out), "mismatch", mismatch)
