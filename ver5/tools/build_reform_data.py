#!/usr/bin/env python3
"""Builds ver5/assets/data_reform/ from ver5/assets/data/ according to the finalized reform spec."""

import copy
import json
import os
import re

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
SRC = os.path.join(ROOT, "assets", "data")
DST = os.path.join(ROOT, "assets", "data_reform")
HTML = os.path.join(os.path.dirname(ROOT), "result", "20261213", "traits-reform-review", "index.html")


def load_json(path):
    with open(path, "r", encoding="utf-8") as f:
        return json.load(f)


def save_json(path, obj):
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, "w", encoding="utf-8") as f:
        json.dump(obj, f, ensure_ascii=False, indent=2)
        f.write("\n")


def main():
    os.makedirs(DST, exist_ok=True)

    base_traits = load_json(os.path.join(SRC, "traits.json"))["Traits"]
    base_skills = load_json(os.path.join(SRC, "skills.json"))["Skills"]
    base_classes = load_json(os.path.join(SRC, "classes.json"))["Classes"]
    base_chars = load_json(os.path.join(SRC, "characters.json"))["Characters"]
    base_chars_story = load_json(os.path.join(SRC, "characters_story.json"))["Characters"]
    base_equip = load_json(os.path.join(SRC, "equipment.json"))["Equipment"]
    base_items = load_json(os.path.join(SRC, "items.json"))["Items"]

    # ------------------------------------------------------------------
    # 1. RULES OVERLAY
    # ------------------------------------------------------------------
    rules_overlay = {
        "Rules": {
            "MagicHitByMorale": True,
            "PoisonNonLethal": True,
            "PlunderOnVictory": True,
            "MaxRangeExtend": 2,
        }
    }
    save_json(os.path.join(DST, "rules.json"), rules_overlay)

    # ------------------------------------------------------------------
    # 2. TRAITS (ReplaceTraits: true)
    # ------------------------------------------------------------------
    traits = {}

    def clone(tid, **overrides):
        t = copy.deepcopy(base_traits[tid])
        t.pop("Requires", None)
        for k, v in overrides.items():
            if v is None:
                t.pop(k, None)
            else:
                t[k] = v
        return t

    def add_tiered(base_id, template_id, name, kind, tone, stages, needs=None, owner=None, class_only_map=None):
        """
        stages: list of (cost, min_tier, desc, effects_dict, extra_requires)
        """
        prev_id = None
        for idx, st in enumerate(stages):
            stage_num = idx + 1
            cost, min_tier, desc, effects, extra_req = st
            tid = base_id if stage_num == 1 else f"{base_id}_{stage_num}"
            t = {
                "Name": name,
                "Desc": desc,
                "Kind": kind,
                "Tone": tone,
                "Cost": cost,
                "Effects": effects,
                "Group": base_id,
                "Stage": stage_num,
            }
            if min_tier > 0:
                t["MinClassTier"] = min_tier
            reqs = []
            if prev_id:
                reqs.append(prev_id)
            if extra_req:
                reqs.extend(extra_req)
            if reqs:
                t["Requires"] = reqs
            if needs:
                t["Needs"] = list(needs)
            if owner:
                t["Owner"] = owner
            if class_only_map and stage_num in class_only_map:
                t["ClassOnly"] = list(class_only_map[stage_num])
            traits[tid] = t
            prev_id = tid

    # Deleted / absorbed IDs we will NOT copy verbatim from base_traits
    SKIP_BASE = {
        # deleted
        "mounted_shot", "rapid_art", "reload_prep", "heavy_blow", "patience", "missile_immunity",
        # absorbed into tiered or unified traits
        "castle_defense", "crane_calm", "vanguard", "spirit_spread", "hegemony",
        "penetrate_art", "cross_shot_art", "cross_strike", "square_strike", "far_sight",
        "onslaught", "charge_strike", "impact", "mobile_attack", "mobile_guard",
        "surrounded_defense", "four_generations", "grit", "ironwall", "golden_guard",
        "counter_boost", "self_ward", "ward_physical_spread", "ward_magic_spread",
        "gale", "red_hare", "sure_footing", "block_up", "footwork", "heaven_blade",
        "discipline", "roar", "break_line", "blunt_strike", "dispirit", "suppressing_shot",
        "suppression_mastery", "awe", "stratagem_spread", "deadly_poison", "counter_scheme",
        "spell_invert", "fire_boost", "water_boost", "earth_boost",
        "relief_boost", "relief_spread", "exhort_boost", "brocade_raider",
        "keen_edge",
    }

    # Copy kept single-tier traits first (and adjust where needed)
    for tid, tr in base_traits.items():
        if tid in SKIP_BASE:
            continue
        traits[tid] = copy.deepcopy(tr)

    # ---- Tiered traits (Group + Stage + MinClassTier) ----
    # 2.1 Self-buffs (3-stage)
    add_tiered("brace_prep", "brace_prep", "대비", "tactic", "buff", [
        (700, 0, "대비 준비병법 사용(MP 18). 자신의 방어력·정신력 3턴 강화.", {}, None),
        (700, 1, "매 자기 차례 자신의 방어력·정신력 자동 강화.", {"turn_buff:defense": 20, "turn_buff:mind": 20}, None),
        (1500, 2, "매 자기 차례 자신과 사방 4칸 아군 방어력·정신력 자동 강화(3턴).", {"cross_aura_buff:defense": 20, "cross_aura_buff:mind": 20}, None),
    ])
    add_tiered("aim_prep", "aim_prep", "조준", "tactic", "buff", [
        (700, 0, "조준 준비병법 사용(MP 12). 자신의 순발력·사기 3턴 강화.", {}, None),
        (700, 1, "매 자기 차례 자신의 순발력·사기 자동 강화.", {"turn_buff:agility": 20, "turn_buff:morale": 20}, None),
        (1500, 2, "매 자기 차례 자신과 사방 4칸 아군 순발력·사기 자동 강화(3턴).", {"cross_aura_buff:agility": 20, "cross_aura_buff:morale": 20}, None),
    ])
    add_tiered("focus", "focus", "집중", "strategy", "buff", [
        (700, 0, "집중 준비병법 사용(MP 18). 자신의 정신력·사기 강화.", {}, None),
        (700, 1, "매 자기 차례 자신의 정신력·사기 자동 강화.", {"turn_buff:mind": 20, "turn_buff:morale": 20}, None),
        (1500, 2, "매 자기 차례 자신과 사방 4칸 아군 정신력·사기 자동 강화(3턴).", {"cross_aura_buff:mind": 20, "cross_aura_buff:morale": 20}, None),
    ])
    add_tiered("spirit_prep", "spirit_prep", "기합", "tactic", "buff", [
        (700, 0, "기합 준비병법 사용(MP 18). 자신의 공격력·순발력 강화.", {}, None),
        (700, 1, "매 자기 차례 자신의 공격력·순발력 자동 강화.", {"turn_buff:attack": 20, "turn_buff:agility": 20}, None),
        (1500, 2, "매 자기 차례 자신과 사방 4칸 아군 공격력·순발력 자동 강화(3턴).", {"cross_aura_buff:attack": 20, "cross_aura_buff:agility": 20}, None),
    ])
    add_tiered("swiftness", "swiftness", "속공", "tactic", "move", [
        (700, 0, "속공 준비병법 사용(MP 28). 자신의 이동력 +2.", {}, None),
        (700, 1, "매 자기 차례 자신의 이동력 +2 자동 강화.", {"haste": 2}, None),
        (1500, 2, "매 자기 차례 자신과 사방 4칸 아군 이동력 +2 자동 강화(3턴).", {"cross_aura_haste": 2}, None),
    ])
    add_tiered("ambition", "ambition", "패기", "tactic", "buff", [
        (1200, 1, "패기 준비병법 사용(MP 36). 자신의 5대 능력치 강화.", {}, None),
        (1200, 2, "매 자기 차례 자신의 5대 능력치 자동 강화.", {
            "turn_buff:attack": 20, "turn_buff:defense": 20, "turn_buff:mind": 20,
            "turn_buff:agility": 20, "turn_buff:morale": 20,
        }, None),
    ])

    # 2.2 Formations & Heaven Mandate
    traits["iron_lock"] = {
        "Name": "방진", "Desc": "매 자기 차례 자신과 주변 8칸 아군 방어력 강화(1턴).",
        "Kind": "talent", "Tone": "buff", "Cost": 1500, "Effects": {"aura_buff_self:defense": 20},
    }
    traits["even_hand"] = {
        "Name": "장사진", "Desc": "매 자기 차례 자신과 주변 8칸 아군 순발력 강화(1턴).",
        "Kind": "talent", "Tone": "buff", "Cost": 1500, "Effects": {"aura_buff_self:agility": 20},
    }
    traits["cheer"] = {
        "Name": "금쇄진", "Desc": "매 자기 차례 자신과 주변 8칸 아군 사기 강화(1턴).",
        "Kind": "talent", "Tone": "buff", "Cost": 1500, "Effects": {"aura_buff_self:morale": 20},
    }
    traits["mind_aura"] = {
        "Name": "학익진", "Desc": "매 자기 차례 자신과 주변 8칸 아군 정신력 강화(1턴).",
        "Kind": "talent", "Tone": "buff", "Cost": 1500, "Effects": {"aura_buff_self:mind": 20},
    }
    traits["crescent_formation"] = {
        "Name": "언월진", "Desc": "매 자기 차례 자신과 주변 8칸 아군 공격력 강화(1턴).",
        "Kind": "talent", "Tone": "buff", "Cost": 1500, "Effects": {"aura_buff_self:attack": 20},
    }
    traits["forced_march"] = {
        "Name": "추행진", "Desc": "매 자기 차례 자신과 주변 8칸 아군 이동력 +2(1턴).",
        "Kind": "talent", "Tone": "move", "Cost": 1500, "Effects": {"aura_haste_self": 2},
    }
    traits["heaven_mandate"] = {
        "Name": "천명", "Desc": "매 자기 차례 자신과 주변 8칸 아군의 5대 능력치 강화(1턴).",
        "Kind": "talent", "Tone": "buff", "Cost": 3000, "Effects": {
            "aura_buff_self:attack": 20, "aura_buff_self:defense": 20, "aura_buff_self:mind": 20,
            "aura_buff_self:agility": 20, "aura_buff_self:morale": 20,
        },
    }

    # 3.1 Attack reach & ranged
    traits["long_spear"]["Cost"] = 700
    traits["palm_wind"] = {
        "Name": "장풍", "Desc": "대각공격과 장창(직선 2칸) 범위를 함께 얻는다. 전부 근접 판정.",
        "Kind": "tactic", "Tone": "attack", "Cost": 1200, "Effects": {"palm_melee": 1}, "Needs": ["melee"],
    }
    add_tiered("pierce", "pierce", "찔러공격", "tactic", "attack", [
        (700, 1, "찔러공격 준비병법 사용(MP 24). 이번 턴 공격이 대상 뒤 적에게 50% 피해.", {}, None),
        (700, 2, "상시 찔러공격(대상 뒤 적에게 50% 피해).", {"pierce": 0.5}, None),
    ])
    add_tiered("range_shot", "cross_strike", "범위사격", "tactic", "attack", [
        (1000, 0, "사방격 준비병법 사용(MP 24). 이번 턴 원거리 공격이 십자 범위(주변 30%).", {}, None),
        (1000, 1, "원거리 공격이 상시 십자 사방 범위(주변 30%). 발석거 전용 강화.", {"splash_cross_ranged": 0.3}, None),
        (700, 2, "원거리 공격이 상시 3×3 팔방 범위(상하좌우 30%, 대각 20%). 발석거 전용 강화.", {"splash_cross_ranged": 0.3, "splash_square_ranged": 0.2}, None),
    ], needs=["ranged"], class_only_map={2: ["catapult"], 3: ["catapult"]})
    add_tiered("stance_prep", "stance_prep", "타격범위 변경", "strategy", "buff", [
        (1000, 0, "아군 1기에게 찔러 태세(뒤 50%, MP 40) 부여.", {}, None),
        (1000, 1, "아군 1기에게 사방 태세(주변 30%, MP 60) 추가 해금.", {}, None),
    ])
    add_tiered("snipe_prep", "snipe_prep", "저격", "tactic", "attack", [
        (700, 0, "저격 병법 사용(MP 18). 사거리 +2 원거리 공격.", {}, None),
        (700, 1, "상시 원거리 사거리 +2.", {"ranged_reach": 2}, None),
    ], needs=["ranged"])
    traits["hundred_paces"] = {
        "Name": "백보천양", "Desc": "원거리 공격 사거리 +1(저격 2단과 합산 +3).",
        "Kind": "talent", "Tone": "attack", "Cost": 1000, "Effects": {"ranged_reach": 1}, "Needs": ["ranged"],
    }
    add_tiered("emplaced_reach", "emplaced_reach", "거치", "talent", "attack", [
        (1000, 2, "이동하지 않은 차례 원거리 사거리 +2.", {"emplaced_reach": 2}, None),
        (1000, 2, "이동하지 않은 차례 원거리 사거리 +3.", {"emplaced_reach": 3}, None),
    ], needs=["ranged"])
    add_tiered("highland_shot", "highland_shot", "고지 사격", "talent", "attack", [
        (700, 1, "구릉에서 원거리 사거리 +2.", {"highland_reach": 2}, None),
        (700, 2, "구릉에서 원거리 사거리 +2, 원거리 물리 피해 +10%.", {"highland_reach": 2, "highland_power": 0.1}, None),
    ], needs=["ranged"])
    traits["extend_prep"]["Desc"] = "사거리 확장 책략 사용 가능. 아군 1기의 공격 사거리 +2."

    # 3.2 Double / Crit / Conditional
    add_tiered("weak_point", "weak_point", "약점공략", "talent", "attack", [
        (1200, 1, "상태이상 또는 능력치 약화인 적에게 연속공격 확정.", {"double_vs_ailing": 1}, None),
        (1200, 2, "상태이상·약화 적에게 연속공격 확정 + 첫 타 치명타 확정.", {"double_vs_ailing": 1, "crit_vs_ailing": 1}, None),
    ])
    add_tiered("relentless", "relentless", "연전", "tactic", "attack", [
        (1000, 0, "연전 준비병법 사용(MP 28). 이번 턴 공격이 연속공격 확정.", {}, None),
        (1000, 1, "모든 적에게 연속공격 확정.", {"double_always": 1}, None),
    ])
    add_tiered("double_power", "double_power", "연속공격강화", "talent", "attack", [
        (700, 0, "연속공격 2타 피해 비율 +25%p(75%).", {"double_power": 0.25}, None),
        (700, 1, "연속공격 2타 피해 비율 +50%p(100%).", {"double_power": 0.50}, None),
    ])
    add_tiered("deadly", "deadly", "필살", "tactic", "attack", [
        (1000, 0, "필살 준비병법 사용(MP 32). 이번 턴 공격이 물리 치명타 확정.", {}, None),
        (1000, 1, "모든 적에게 물리 치명타 확정.", {"crit_always": 1}, None),
    ])
    add_tiered("crit_boost", "crit_boost", "치명타강화", "talent", "attack", [
        (700, 0, "치명타 배율 150%→170%.", {"crit_boost": 0.20}, None),
        (700, 1, "치명타 배율 150%→190%.", {"crit_boost": 0.40}, None),
    ])
    add_tiered("assist", "assist", "협동", "talent", "attack", [
        (1000, 1, "조건 충족 시 지원 공격 피해 35%.", {"assist": 0.35}, None),
        (1000, 2, "조건 충족 시 지원 공격 피해 70%.", {"assist": 0.70}, None),
    ])
    add_tiered("vital_strike", "vital_strike", "급소", "talent", "attack", [
        (1200, 0, "물리 공격이 빗나가도 35% 피해.", {"miss_half": 0.35}, None),
        (1000, 1, "물리 공격이 빗나가도 70% 피해.", {"miss_half": 0.70}, None),
    ])
    traits["breakthrough"]["Cost"] = 1200
    add_tiered("siegecraft", "siegecraft", "공성", "talent", "attack", [
        (1500, 1, "물리 공격 시 대상 지형 보정 상한 100%.", {"terrain_cap": 1.0}, None),
        (1200, 2, "물리 공격 시 대상 지형 보정 상한 90%.", {"terrain_cap": 0.9}, None),
    ])
    add_tiered("armor_pierce", "armor_pierce", "관통", "talent", "attack", [
        (1000, 0, "물리 공격(반격 포함) 시 대상 방어력 10% 무시.", {"armor_pierce": 0.10}, None),
        (1000, 1, "물리 공격(반격 포함) 시 대상 방어력 20% 무시.", {"armor_pierce": 0.20}, None),
    ])
    add_tiered("ambush_crit", "ambush_crit", "난전", "talent", "attack", [
        (700, 0, "산·숲에서 주는 물리 피해 +15%.", {"dmg_ambush": 0.15}, None),
        (700, 1, "산·숲에서 주는 물리 피해 +30%.", {"dmg_ambush": 0.30}, None),
    ])
    add_tiered("fallen_phoenix", "fallen_phoenix", "낙봉", "talent", "attack", [
        (700, 0, "문관 대상 물리 피해 +15%.", {"dmg_vs_scholar": 0.15}, None),
        (700, 1, "문관 대상 물리 피해 +30%.", {"dmg_vs_scholar": 0.30}, None),
    ])
    add_tiered("anti_cavalry", "anti_cavalry", "대기병 전술", "talent", "attack", [
        (700, 0, "기병 대상 물리 피해 +15%.", {"dmg_vs_mounted": 0.15}, None),
        (700, 1, "기병 대상 물리 피해 +30%.", {"dmg_vs_mounted": 0.30}, None),
    ])
    add_tiered("pursuit", "pursuit", "추살", "talent", "attack", [
        (1000, 0, "적 병력 50% 이하 대상 물리 피해 +15%.", {"dmg_vs_wounded": 0.15}, None),
        (1000, 1, "적 병력 50% 이하 대상 물리 피해 +30%.", {"dmg_vs_wounded": 0.30}, None),
    ])

    # 3.3 Position / Move / HP conditions
    add_tiered("charge_aim", "charge_aim", "기습", "talent", "attack", [
        (700, 0, "이번 차례 이동 1칸당 물리 명중 +3%p.", {"charge_accuracy": 3}, None),
        (1000, 1, "이동 1칸당 명중 +3%p, 공격력 +4% 추가.", {"charge_accuracy": 3, "charge_power": 0.04}, None),
        (1000, 2, "위 효과 + 4칸 이상 이동 후 근접 공격 시 방어력 약화(이동칸-3턴).", {"charge_accuracy": 3, "charge_power": 0.04, "charge_shock": 4}, None),
    ])
    add_tiered("mobile_tactics", "mobile_guard", "기동전술", "talent", "move", [
        (1000, 1, "자기 차례 이동 시 다음 자기 차례까지 받는 물리 피해 -10%.", {"mobile_guard": 0.10}, None),
        (1000, 2, "이동 시 받는 물리 피해 -10%, 주는 물리 피해 +10%.", {"mobile_guard": 0.10, "mobile_attack": 0.10}, None),
    ])
    add_tiered("hundred_foes", "hundred_foes", "일당백", "talent", "guard", [
        (1000, 0, "주변 8칸 적 1기당 방어력 +3%.", {"surrounded_defense": 0.03}, None),
        (1000, 1, "주변 8칸 적 1기당 공격력·방어력 각 +3%.", {"outnumbered": 0.03}, None),
    ])
    add_tiered("formation_guard", "formation_guard", "밀집대형", "talent", "guard", [
        (1000, 1, "주변 8칸 아군 1기당 방어력 +3%.", {"formation_defense": 0.03}, None),
        (1000, 2, "주변 8칸 아군 1기당 공격력·방어력 각 +3%(최대 +24%).", {"companions": 0.03}, None),
    ])
    add_tiered("dense_fire", "dense_fire", "밀집사격", "talent", "attack", [
        (1000, 0, "주변 아군 1기당 원거리 피해 +3%(최대 +24%).", {"dense_fire": 0.03}, None),
        (1000, 1, "주변 아군 1기당 원거리 피해 +5%(최대 +40%).", {"dense_fire": 0.05}, None),
    ], needs=["ranged"])
    add_tiered("range_power", "range_power", "원거리 위력", "talent", "attack", [
        (1000, 0, "거리 1칸부터 칸당 원거리 피해 +3%(최대 +20%).", {"range_power_step": 0.03}, None),
        (1000, 1, "거리 1칸부터 칸당 원거리 피해 +5%(최대 +20%).", {"range_power_step": 0.05}, None),
    ], needs=["ranged"])
    add_tiered("opening", "opening", "개전", "talent", "attack", [
        (1000, 0, "대상 병력 75% 초과분만큼 피해 증가.", {"opening": 1, "opening_threshold": 0.75}, None),
        (1000, 1, "대상 병력 50% 초과분만큼 피해 증가.", {"opening": 1, "opening_threshold": 0.50}, None),
    ])
    add_tiered("do_or_die", "do_or_die", "결사", "talent", "attack", [
        (1000, 1, "자기 병력이 50% 아래로 줄어든 비율만큼 공격력 증가.", {"low_hp_attack": 1}, None),
        (1000, 2, "자기 병력이 50% 아래로 줄어든 비율만큼 공격력·방어력 모두 증가.", {"low_hp_attack": 1, "low_hp_defense": 1}, None),
    ])
    add_tiered("reprisal", "reprisal", "보복", "talent", "attack", [
        (1000, 1, "피격마다 중첩, 다음 직접 공격 피해 중첩당 +5%.", {"reprisal": 0.05}, None),
        (1000, 2, "피격마다 중첩, 다음 직접 공격 피해 중첩당 +10%.", {"reprisal": 0.10}, None),
    ])
    traits["lone_warrior"]["Cost"] = 1000
    traits["daring"]["Cost"] = 1000
    traits["daring"]["Requires"] = ["lone_warrior"]

    # 4. Defense / Move / Status immunity
    add_tiered("iron_armor", "iron_armor", "철갑", "talent", "guard", [
        (1000, 1, "한 번의 피해가 최대 병력 20%를 넘으면 초과분 반감.", {"bulwark": 0.20}, None),
        (1000, 2, "한 번의 피해가 최대 병력 10%를 넘으면 초과분 반감.", {"bulwark": 0.10}, None),
    ])
    add_tiered("shield_art", "shield_art", "방패술", "talent", "guard", [
        (1000, 1, "원거리 물리 피격 시 방어력 +10%.", {"ranged_defense": 0.10}, None),
        (1000, 2, "원거리 물리 피격 시 방어력 +20%.", {"ranged_defense": 0.20}, None),
    ])
    add_tiered("melee_ward", "melee_ward", "근접피해감소", "talent", "guard", [
        (1000, 1, "근접 물리 피해 -10%.", {"melee_ward": 0.10}, None),
        (1000, 2, "근접 물리 피해 -20%.", {"melee_ward": 0.20}, None),
    ])
    add_tiered("ranged_ward", "ranged_ward", "원거리피해감소", "talent", "guard", [
        (1200, 1, "원거리 물리 피해 -15%.", {"ranged_ward": 0.15}, None),
        (1200, 2, "원거리 물리 피해 -30%.", {"ranged_ward": 0.30}, None),
    ])
    add_tiered("physical_ward", "physical_ward", "물리피해감소", "talent", "guard", [
        (1500, 1, "물리 피해 -10%.", {"physical_ward": 0.10}, None),
        (1500, 2, "물리 피해 -20%.", {"physical_ward": 0.20}, None),
    ])
    add_tiered("magic_ward", "magic_ward", "책략회피", "talent", "guard", [
        (1000, 1, "적 책략 명중 -15%p.", {"spell_ward": 15}, None),
        (1000, 2, "적 책략 명중 -30%p.", {"spell_ward": 30}, None),
    ])
    traits["adaptable"] = {
        "Name": "책략방어", "Desc": "받는 책략 피해 -30%(상시 패시브).",
        "Kind": "talent", "Tone": "guard", "Cost": 1500, "Effects": {"magic_ward_passive": 0.30},
    }
    add_tiered("diamond", "diamond", "금강", "talent", "guard", [
        (1000, 1, "연속공격 2타 차단.", {"double_ward": 1}, None),
        (1500, 2, "연속공격 2타 및 치명타 공격 모두 차단.", {"double_ward": 1, "crit_immune": 1}, None),
    ])
    add_tiered("counter_art", "counter_art", "반격술", "tactic", "guard", [
        (700, 0, "반격술 준비병법 사용(MP 18). 2턴 반격 피해 비율 +50%p.", {}, None),
        (700, 1, "매 턴 자동 반격 피해 비율 +50%p.", {"counter_boost": 0.50}, None),
    ])
    add_tiered("counter_ward", "counter_ward", "반격피해감소", "talent", "guard", [
        (500, 1, "받는 반격 피해 배율 -25%p.", {"counter_ward": 0.25}, None),
        (500, 2, "받는 반격 피해 배율 -50%p.", {"counter_ward": 0.50}, None),
    ])
    add_tiered("castle_mind", "castle_mind", "수성", "talent", "guard", [
        (1000, 1, "성·성내·성벽 등에서 방어력·정신력 중 낮은 쪽을 평균까지 올림.", {"castle_balance_avg": 1}, None),
        (1000, 2, "성·성내·성벽 등에서 방어력·정신력 중 낮은 쪽을 높은 쪽까지 올림.", {"castle_defense_mind": 1}, None),
    ])
    add_tiered("hold_ground", "hold_ground", "진지고수", "talent", "guard", [
        (1000, 1, "이동 없이 턴 종료 시 다음 자기 차례까지 방어력 +10%.", {"hold_ground": 0.10}, None),
        (1000, 2, "이동 없이 턴 종료 시 다음 자기 차례까지 방어력 +20%.", {"hold_ground": 0.20}, None),
    ])
    add_tiered("arrogance", "arrogance", "안하무인", "talent", "guard", [
        (1000, 0, "상대 무력이 자신보다 20 초과 낮으면 물리 피해 -25%.", {"scorn": 0.25, "scorn_gap": 20}, None),
        (1000, 2, "상대 무력이 자신보다 20 초과 낮으면 물리 피해 -50%.", {"scorn": 0.50, "scorn_gap": 20}, None),
    ])
    traits["fortune"] = {
        "Name": "호운", "Desc": "전투 중 처음 병력 0이 되면 1로 버티고 다음 자기 차례까지 피해를 받지 않는다.",
        "Kind": "talent", "Tone": "guard", "Cost": 2000, "Effects": {"last_stand_invuln": 1},
    }
    traits["composure"] = {
        "Name": "침착", "Desc": "자기 차례 시작 자신의 상태이상·약화 해제.",
        "Kind": "talent", "Tone": "guard", "Cost": 1000, "Effects": {"cleanse": 1},
    }
    traits["strict_order"] = {
        "Name": "엄명", "Desc": "본인이 상태이상·약화에 걸리지 않는다.",
        "Kind": "talent", "Tone": "guard", "Cost": 1200, "Effects": {"status_immune": 1},
    }
    traits["ethical_renewal"] = {
        "Name": "교화", "Desc": "차례 시작 자신과 주변 8칸 아군의 상태이상·약화 해제.",
        "Kind": "talent", "Tone": "heal", "Cost": 1500, "Effects": {"aura_clean_stats": 1, "cleanse": 1},
    }
    traits["retaliate"]["Cost"] = 1500
    traits["guard_prep"]["Desc"] = "경계 준비병법 사용(MP 18). 자신에게 물리 1타 차단 방호 버프."

    add_tiered("ward_physical", "ward_physical", "방호", "strategy", "guard", [
        (700, 1, "단일 아군 물리 1타 차단 방호(MP 26).", {}, None),
        (1000, 2, "십자 범위 아군 방호 확산 해금(MP 52).", {}, None),
    ])
    add_tiered("ward_magic", "ward_magic", "방책", "strategy", "guard", [
        (700, 1, "단일 아군 적대 책략 1회 차단 방책(MP 30).", {}, None),
        (1000, 2, "십자 범위 아군 방책 확산 해금(MP 60).", {}, None),
    ])
    add_tiered("dash", "dash", "이동력상승", "talent", "move", [
        (700, 0, "모든 병종 이동력 +1.", {"move": 1}, None),
        (700, 1, "모든 병종 이동력 +2.", {"move": 2}, None),
    ])
    add_tiered("charge", "charge", "돌격", "talent", "move", [
        (1000, 0, "적의 견제(ZOC) 무시.", {"ignore_zoc": 1}, None),
        (1000, 1, "ZOC 무시 + 이동력 +2.", {"ignore_zoc": 1, "move": 2}, None),
    ])
    add_tiered("rough_terrain", "rough_terrain", "험지이동", "talent", "move", [
        (1000, 0, "지형에 따른 이동력 저하 없음.", {"ignore_move_cost": 1}, None),
        (700, 1, "이동력 저하 없음 + 지형 보정 최소 100%.", {"ignore_move_cost": 1, "terrain_floor": 1}, None),
    ])
    add_tiered("evade_up", "evade_up", "회피율보조", "talent", "guard", [
        (500, 0, "적 물리 공격 명중률 -5%p.", {"evade": 5}, None),
        (700, 1, "적 물리 공격 명중률 -10%p.", {"evade": 10}, None),
        (1000, 2, "적 물리 공격 명중률 -15%p.", {"evade": 15}, None),
    ])
    add_tiered("accuracy_up", "accuracy_up", "공격명중률증가", "talent", "attack", [
        (500, 0, "물리 공격 명중률 +5%p.", {"accuracy": 5}, None),
        (1000, 1, "물리 공격 명중률 +15%p.", {"accuracy": 15}, None),
    ])

    # 5. Debuffs & Statuses (unified physical + spell)
    traits["spell_lower_attack"] = {
        "Name": "공격력 저하", "Desc": "물리 공격 또는 공격 책략 명중 시 대상 공격력 저하.",
        "Kind": "talent", "Tone": "debuff", "Cost": 1200, "Effects": {"hit_debuff:attack": 1, "spell_stat:attack": 1},
    }
    traits["spell_lower_defense"] = {
        "Name": "방어력 저하", "Desc": "물리 공격 또는 공격 책략 명중 시 대상 방어력 저하.",
        "Kind": "talent", "Tone": "debuff", "Cost": 1200, "Effects": {"hit_debuff:defense": 1, "spell_stat:defense": 1},
    }
    traits["spell_lower_mind"] = {
        "Name": "정신력 저하", "Desc": "물리 공격 또는 공격 책략 명중 시 대상 정신력 저하.",
        "Kind": "talent", "Tone": "debuff", "Cost": 1200, "Effects": {"hit_debuff:mind": 1, "spell_stat:mind": 1},
    }
    traits["spell_lower_agility"] = {
        "Name": "순발력 저하", "Desc": "물리 공격 또는 공격 책략 명중 시 대상 순발력 저하.",
        "Kind": "talent", "Tone": "debuff", "Cost": 700, "Effects": {"hit_debuff:agility": 1, "spell_stat:agility": 1},
    }
    traits["spell_lower_morale"] = {
        "Name": "사기 저하", "Desc": "물리 공격 또는 공격 책략 명중 시 대상 사기 저하.",
        "Kind": "talent", "Tone": "debuff", "Cost": 700, "Effects": {"hit_debuff:morale": 1, "spell_stat:morale": 1},
    }
    traits["spell_slowness"] = {
        "Name": "이동속도 저하", "Desc": "물리 공격 또는 공격 책략 명중 시 이동력 -2.",
        "Kind": "talent", "Tone": "debuff", "Cost": 700, "Effects": {"ranged_slow": 2, "spell_slow": 2},
    }
    traits["suppressing_shot_xhy"] = {
        "Name": "저지", "Desc": "하후연 고유: 사격 명중 시 이동력 -2(이동속도 저하와 합산 -4).",
        "Kind": "talent", "Tone": "debuff", "Cost": 500, "Owner": "xiahouyuan", "Effects": {"ranged_slow": 2}, "Needs": ["ranged"],
    }
    add_tiered("intimidate", "intimidate", "위압", "talent", "debuff", [
        (700, 0, "적 퇴각 시 주변 8칸 적 공격력 저하.", {"rout:attack": 1}, None),
        (1200, 1, "적 퇴각 시 주변 8칸 적 5대 능력치 저하.", {"crush": 1}, None),
    ])
    add_tiered("status_double", "status_double", "약화 연장", "talent", "debuff", [
        (700, 1, "물리·책략으로 건 능력치 약화 지속 +2턴(상태이상 제외).", {"debuff_turns_only": 2}, None),
        (700, 2, "능력치 약화 지속 +4턴(상태이상 제외).", {"debuff_turns_only": 4}, None),
    ])
    add_tiered("lasting_buffs", "lasting_buffs", "강화 연장", "talent", "buff", [
        (700, 1, "자신이 건 강화(1턴 진형 포함) 지속 +2턴.", {"buff_extend_all": 2}, None),
        (700, 2, "자신이 건 강화(1턴 진형 포함) 지속 +4턴.", {"buff_extend_all": 4}, None),
    ])
    add_tiered("stratagem", "stratagem", "혼란", "strategy", "debuff", [
        (700, 0, "단일 혼란 책략 사용(MP 32).", {}, None),
        (700, 1, "십자 범위 대혼란 해금(MP 48).", {}, None),
    ])
    add_tiered("spell_root", "spell_root", "부동", "strategy", "debuff", [
        (700, 0, "단일 부동 책략 사용.", {}, None),
        (700, 1, "십자 범위 부동 해금(MP +8).", {}, None),
    ])
    add_tiered("spell_seal", "spell_seal", "봉책", "strategy", "debuff", [
        (700, 0, "단일 봉책 책략 사용.", {}, None),
        (700, 1, "십자 범위 봉책 해금(MP +8).", {}, None),
    ])
    add_tiered("spell_disarm", "spell_disarm", "봉격", "strategy", "debuff", [
        (700, 0, "단일 봉격 책략 사용.", {}, None),
        (700, 1, "십자 범위 봉격 해금(MP +8).", {}, None),
    ])
    traits["hit_seal"]["Name"] = "봉책 공격"
    traits["meteor_strike"]["Name"] = "봉격 공격"
    add_tiered("venom", "venom", "독공", "talent", "debuff", [
        (700, 0, "물리 공격 또는 적 대상 책략 명중 시 독 부여(독으로 퇴각 불가).", {"poison_on_hit": 1}, None),
        (700, 1, "독 부여 + 자신이 건 독 피해 2배.", {"poison_on_hit": 1, "poison_boost": 1}, None),
    ])
    add_tiered("spell_reflect", "spell_reflect", "반계", "talent", "guard", [
        (500, 0, "공격 책략을 시전자에게 반사.", {"reflect": 1}, None),
        (1000, 1, "공격·상태이상·약화 책략 모두 반사.", {"reflect": 1, "reflect_status": 1}, None),
    ])
    add_tiered("break_formation", "break_formation", "파진", "talent", "debuff", [
        (1500, 0, "책략에 맞은 적의 버프를 모두 지운다.", {"dispel_buffs": 1}, None),
        (1000, 1, "책략에 맞은 적의 모든 능력치 강화를 약화로 반전.", {"dispel_buffs": 1, "spell_invert": 1}, None),
    ])

    # 6. Attack spells, Scheme Support, Relief & Relief Support
    traits["fire"] = {"Name": "화계", "Desc": "화염계 기본 책략 사용(단일).", "Kind": "strategy", "Tone": "attack", "Cost": 500, "Effects": {}}
    traits["water"] = {"Name": "수계", "Desc": "수계 기본 책략 사용(단일).", "Kind": "strategy", "Tone": "attack", "Cost": 700, "Effects": {}}
    traits["earth"] = {"Name": "지계", "Desc": "토지계 기본 책략 사용(단일).", "Kind": "strategy", "Tone": "attack", "Cost": 700, "Effects": {}}
    traits["scheme_support"] = {
        "Name": "책략지원", "Desc": "보유한 화·수·지계의 강한 갈래를 연다. 확산 2단과 함께 최상위 책략 해금.",
        "Kind": "strategy", "Tone": "craft", "Cost": 1200, "MinClassTier": 1, "Effects": {},
    }
    add_tiered("spread", "spread", "확산", "strategy", "craft", [
        (1000, 1, "보유한 화·수·지계 속성의 기본 범위 갈래 해금.", {}, None),
        (1000, 2, "책략지원과 함께 최상위 속성 책략 해금.", {}, ["scheme_support"]),
    ])
    traits["relief"] = {
        "Name": "구휼", "Desc": "소보급(24)·헌책(24→24) 회복 책략 사용(단일).",
        "Kind": "strategy", "Tone": "heal", "Cost": 700, "Effects": {},
    }
    add_tiered("relief_support", "relief", "구휼지원", "strategy", "heal", [
        (1000, 1, "대보급(44), 원군(48·십자) 해금.", {}, ["relief"]),
        (1500, 2, "대원군(72·3×3), 수송(56), 간언(24→48) 해금.", {}, None),
    ])
    add_tiered("exhort", "exhort", "독려", "strategy", "buff", [
        (500, 0, "분기(단일 공), 견고(단일 방) 해금.", {}, None),
        (500, 1, "기민(사방 순·20), 고양(사방 사·20), 강행(단일 이속+2) 해금.", {}, None),
        (500, 2, "분발(사방 공·30), 강진(사방 방·30) 해금.", {}, None),
    ])
    add_tiered("status_cure", "status_cure", "상태이상치료", "strategy", "heal", [
        (700, 0, "단일 각성 책략 사용.", {}, None),
        (700, 1, "십자 대각성 책략 해금.", {}, None),
    ])
    add_tiered("guard_commission", "guard_commission", "감군", "strategy", "guard", [
        (1000, 0, "단일 인내(물리피해감소)·교변 부여.", {}, None),
        (1000, 1, "십자 범위 인내·교변 해금.", {}, None),
    ])
    add_tiered("inspire_prep", "inspire_prep", "치명타부여", "strategy", "buff", [
        (1000, 2, "아군 1기의 다음 물리 공격 치명타 확정(MP 40).", {}, None),
        (2000, 2, "사방 아군의 다음 물리 공격 치명타 확정(MP 80).", {}, None),
    ])
    add_tiered("first_aid", "first_aid", "응급처치", "strategy", "heal", [
        (500, 0, "자신을 소보급 수준 회복(MP 10).", {}, None),
        (500, 2, "자신을 대보급 수준 회복(MP 16).", {}, None),
    ])
    add_tiered("drain", "drain", "심공", "talent", "heal", [
        (1000, 1, "실제 물리 피해의 10% 회복.", {"life_steal": 0.10}, None),
        (1500, 2, "실제 물리 피해의 20% 회복.", {"life_steal": 0.20}, None),
    ])
    add_tiered("spell_leech", "spell_leech", "유계", "talent", "heal", [
        (1000, 0, "공격 책략 실제 피해의 10% 회복.", {"spell_leech_damage": 0.10}, None),
        (1500, 1, "공격 책략 실제 피해의 20% 회복.", {"spell_leech_damage": 0.20}, None),
    ])
    traits["chivalry"] = {
        "Name": "의협", "Desc": "자기 차례 시작 자신의 잃은 병력의 20% 회복.",
        "Kind": "talent", "Tone": "heal", "Cost": 1000, "Effects": {"wound_regen": 0.20},
    }
    traits["taoism"] = {
        "Name": "도술", "Desc": "자기 차례 시작 인접 아군 각자의 잃은 병력 20% 회복.",
        "Kind": "talent", "Tone": "heal", "Cost": 1500, "Effects": {"aura_wound_heal": 0.20},
    }
    traits["medicine"]["Cost"] = 1000
    traits["generosity"]["Cost"] = 1000
    traits["silk_kerchief"]["Cost"] = 1000

    # 7. Resources / Meta / Common
    traits["rapid_growth"] = {
        "Name": "괄목상대", "Desc": "습득 후 본인이 다른 특성·강화를 살 때마다 비용 200 할인(최소 100).",
        "Kind": "talent", "Tone": "craft", "Cost": 1000, "Effects": {"trait_discount": 200},
    }
    traits["extra_sub_slot"] = {
        "Name": "보조칸 추가", "Desc": "상급 공통. 보조장비 슬롯 +1(동일 보조장비 중복 장착 금지).",
        "Kind": "talent", "Tone": "craft", "Cost": 1000, "MinClassTier": 2, "Effects": {"extra_sub_slot": 1},
    }
    traits["deputy_appoint"]["MinClassTier"] = 1
    add_tiered("plunder", "plunder", "탈취", "talent", "craft", [
        (500, 0, "물리 공격 명중당 50전 누적(승리 시 정산).", {"plunder": 50}, None),
        (500, 1, "물리 공격 명중당 100전 누적(승리 시 정산).", {"plunder": 100}, None),
    ])
    add_tiered("crush", "crush", "격파", "talent", "craft", [
        (1000, 1, "적 퇴각 시 자기 병법치 10 증가.", {"kill_mana": 10}, None),
        (1000, 2, "적 퇴각 시 MP +10, 물리 명중마다 적 병법치 최대 5 흡수.", {"kill_mana": 10, "hit_mana_steal": 5}, None),
    ])
    add_tiered("half_cost", "half_cost", "백출", "talent", "craft", [
        (1000, 1, "병법치 소모 -25%.", {"cost_reduce": 0.25}, None),
        (1000, 2, "병법치 소모 -50%.", {"cost_reduce": 0.50}, None),
    ])
    add_tiered("bean_pouch", "bean_pouch", "콩주머니", "talent", "heal", [
        (1000, 0, "피격 후 잃은 병력 800 이상이면 콩 1개를 먹어 800 회복.", {"pouch_heal": 800}, None),
        (1000, 1, "콩주머니 회복량 +50%(물심양면과 합산).", {"pouch_heal": 800, "pouch_bonus": 0.50}, None),
    ])

    # Clear dangling Requires in kept traits
    for tid, tr in traits.items():
        if "Requires" in tr:
            tr["Requires"] = [q for q in tr["Requires"] if q in traits]
            if not tr["Requires"]:
                del tr["Requires"]

    save_json(os.path.join(DST, "traits.json"), {"ReplaceTraits": True, "Traits": traits})

    # ------------------------------------------------------------------
    # 3. SKILLS (ReplaceSkills: true)
    # ------------------------------------------------------------------
    skills = {}
    SKIP_SKILLS = {"reload", "rapid_fire", "spirit_wide", "stance_square", "poison_fog"}
    for sid, sk in base_skills.items():
        if sid in SKIP_SKILLS:
            continue
        skills[sid] = copy.deepcopy(sk)

    # Prep skills (self-buffs & stances & attack modifiers)
    skills["aim"]["Prep"] = True
    skills["spirit"]["Prep"] = True
    skills["focus"]["Prep"] = True
    skills["brace"]["Cost"] = 18
    skills["brace"]["Prep"] = True
    skills["ambition"]["Prep"] = True
    skills["guard"]["Prep"] = True
    skills["guard"]["Effect"] = "ward_physical"
    skills["counter"]["Prep"] = True
    skills["counter"]["Duration"] = 2

    skills["swiftness_prep"] = {
        "Name": "속공", "Desc": "자신의 이동력 +2(준비병법).",
        "Kind": "buff", "Mode": "self", "Shape": "single",
        "Cost": 28, "Hit": 100, "Duration": 1, "Coeff": 2, "Effect": "speed", "Prep": True,
        "Tab": "martial", "Requires": ["swiftness"],
    }
    skills["penetrate"] = {
        "Name": "찔러공격", "Desc": "이번 턴 공격이 대상 뒤 적에게 50% 피해(준비병법).",
        "Kind": "buff", "Mode": "self", "Shape": "single",
        "Cost": 24, "Hit": 100, "Duration": 1, "Effect": "prep_pierce",
        "Prep": True, "PrepConsume": True, "Tab": "martial", "Requires": ["pierce"],
    }
    skills["cross_shot"] = {
        "Name": "사방격", "Desc": "이번 턴 원거리 공격이 십자 사방 범위(주변 30%, 준비병법).",
        "Kind": "buff", "Mode": "self", "Shape": "single",
        "Cost": 24, "Hit": 100, "Duration": 1, "Effect": "prep_cross_shot",
        "Prep": True, "PrepConsume": True, "Tab": "martial", "Requires": ["range_shot"],
    }
    skills["deadly_prep"] = {
        "Name": "필살", "Desc": "이번 턴 공격이 물리 치명타 확정(준비병법).",
        "Kind": "buff", "Mode": "self", "Shape": "single",
        "Cost": 32, "Hit": 100, "Duration": 1, "Effect": "prep_sure_crit",
        "Prep": True, "PrepConsume": True, "Tab": "martial", "Requires": ["deadly"],
    }
    skills["relentless_prep"] = {
        "Name": "연전", "Desc": "이번 턴 공격이 연속공격 확정(준비병법).",
        "Kind": "buff", "Mode": "self", "Shape": "single",
        "Cost": 28, "Hit": 100, "Duration": 1, "Effect": "prep_sure_double",
        "Prep": True, "PrepConsume": True, "Tab": "martial", "Requires": ["relentless"],
    }

    # Updated MP costs & requirements
    skills["barrage"]["Cost"] = 60
    skills["eightfold"]["Cost"] = 80
    skills["extend_range"]["Coeff"] = 2
    skills["extend_range"]["Desc"] = "아군 1기의 공격 사거리 +2(근접은 근접 판정 유지)."

    # Stance prep
    skills["stance_pierce"]["Cost"] = 40
    skills["stance_pierce"]["Requires"] = ["stance_prep"]
    skills["stance_cross"]["Cost"] = 60
    skills["stance_cross"]["Effect"] = "stance_cross_30"
    skills["stance_cross"]["Desc"] = "아군 1기의 일반 공격이 십자 범위가 된다(주변 30%)."
    skills["stance_cross"]["Requires"] = ["stance_prep_2"]

    # Exhort (독려 1/2/3)
    skills["rouse"]["Requires"] = ["exhort"]
    skills["harden"]["Requires"] = ["exhort"]
    skills["swift_wit"]["Cost"] = 20
    skills["swift_wit"]["Requires"] = ["exhort_2"]
    skills["uplift"]["Cost"] = 20
    skills["uplift"]["Requires"] = ["exhort_2"]
    skills["forced_march"]["Requires"] = ["exhort_2"]
    skills["fortify_line"]["Cost"] = 30
    skills["fortify_line"]["Requires"] = ["exhort_3"]
    skills["rally"]["Cost"] = 30
    skills["rally"]["Requires"] = ["exhort_3"]

    # Inspire (치명타부여 40 / 80)
    skills["inspire"]["Name"] = "치명타부여"
    skills["inspire"]["Cost"] = 40
    skills["inspire"]["Requires"] = ["inspire_prep"]
    skills["inspire_cross"] = {
        "Name": "치명타부여(사방)", "Desc": "십자 범위 아군의 다음 물리 공격이 반드시 치명타.",
        "Kind": "buff", "Mode": "any", "Shape": "cross",
        "Cost": 80, "Hit": 100, "Duration": 3, "Effect": "sure_crit", "Max": 3,
        "Requires": ["inspire_prep_2"],
    }

    # First aid 2 (MP 16)
    skills["first_aid_2"] = {
        "Name": "대응급처치", "Desc": "자신의 병력을 대보급 수준으로 회복한다.",
        "Kind": "heal", "Mode": "self", "Shape": "single",
        "Cost": 16, "Hit": 100, "Effect": "heal", "Coeff": 2.0,
        "Requires": ["first_aid_2"],
    }

    # Relief & Relief Support
    skills["minor_supply"]["Requires"] = ["relief"]
    skills["petition"]["Requires"] = ["relief"]
    skills["medium_supply"]["Requires"] = ["relief_support"]
    skills["reinforce"]["Requires"] = ["relief_support"]
    skills["grand_reinforce"]["Requires"] = ["relief_support_2"]
    skills["transport"]["Requires"] = ["relief_support_2"]
    skills["counsel"]["Cost"] = 24
    skills["counsel"]["Desc"] = "병법치 24를 써서 아군 한 명의 병법치를 48 올린다."
    skills["counsel"]["Requires"] = ["relief_support_2"]

    # Status cure & Guard commission & Wards
    skills["awaken"]["Requires"] = ["status_cure"]
    skills["great_awaken"]["Requires"] = ["status_cure_2"]
    skills["commission_physical"]["Requires"] = ["guard_commission"]
    skills["commission_magic"]["Requires"] = ["guard_commission"]
    skills["commission_physical_cross"]["Requires"] = ["guard_commission_2"]
    skills["commission_magic_cross"]["Requires"] = ["guard_commission_2"]
    skills["ward_physical"]["Requires"] = ["ward_physical"]
    skills["ward_physical_spread"]["Requires"] = ["ward_physical_2"]
    skills["ward_magic"]["Requires"] = ["ward_magic"]
    skills["ward_magic_spread"]["Requires"] = ["ward_magic_2"]

    # Attack spells (scheme_support + spread 1/2, all top-tier MP 48)
    for sid, elem in [("blaze", "fire"), ("rapids", "water"), ("landslide", "earth")]:
        skills[sid]["Requires"] = [elem, "scheme_support"]
    for sid, elem in [("fire_array", "fire"), ("water_array", "water"), ("earthquake", "earth")]:
        skills[sid]["Requires"] = [elem, "spread"]
    for sid, elem in [
        ("inferno", "fire"), ("fire_dragon", "fire"),
        ("tsunami", "water"), ("water_dragon", "water"),
        ("boulder", "earth"), ("earth_dragon", "earth"),
    ]:
        skills[sid]["Cost"] = 48
        skills[sid]["Requires"] = [elem, "scheme_support", "spread_2"]

    # Status spells (confusion 32/48, root/seal/disarm cross +8)
    skills["confuse"]["Cost"] = 32
    skills["confuse"]["Requires"] = ["stratagem"]
    skills["great_confusion"]["Cost"] = 48
    skills["great_confusion"]["Requires"] = ["stratagem_2"]

    for base_sid, req2, name2 in [
        ("root", "spell_root_2", "대부동"),
        ("seal_spell", "spell_seal_2", "대봉책"),
        ("disarm", "spell_disarm_2", "대봉격"),
    ]:
        if base_sid in skills:
            sk2 = copy.deepcopy(skills[base_sid])
            sk2["Name"] = name2
            sk2["Shape"] = "cross"
            sk2["Cost"] = sk2["Cost"] + 8
            sk2["Desc"] = "십자 범위 " + sk2["Desc"]
            sk2["Requires"] = [req2]
            skills[base_sid + "_cross"] = sk2

    # Clean any stale skill requires
    for sid, sk in skills.items():
        sk["Requires"] = [q for q in sk.get("Requires", []) if q in traits]

    save_json(os.path.join(DST, "skills.json"), {"ReplaceSkills": True, "Skills": skills})

    # ------------------------------------------------------------------
    # 4. CLASSES (from finalized spec, Korean name -> trait ID mapping)
    # ------------------------------------------------------------------
    ko_to_id = {}
    for tid, tr in traits.items():
        if tr.get("Stage", 0) in (0, 1):
            if tid == "suppressing_shot_xhy":
                ko_to_id["저지(하후연)"] = tid
            else:
                ko_to_id[tr["Name"]] = tid

    # Final class pools (exact match to verified HTML & final_reform_spec.md)
    FINAL_CLASS_POOLS = {
        "light_infantry": ["대각공격", "화계", "대비"],
        "heavy_infantry": ["부관임명", "철갑", "밀집대형", "성내지형보조"],
        "pikeman": ["부관임명", "장창", "협동", "이동속도 저하"],
        "chariot": ["보조칸 추가", "공성", "기동전술", "돌격", "칼날바퀴"],
        "guards": ["보조칸 추가", "방패술", "공성", "침착", "진지고수"],
        "light_cavalry": ["이동력상승", "공격명중률증가", "초원지형보조"],
        "heavy_cavalry": ["부관임명", "반격피해감소", "책략회피", "근접피해감소"],
        "horse_archer": ["부관임명", "조준", "이동속도 저하", "근접사격"],
        "horse_crossbow": ["보조칸 추가", "화시", "관통", "원거리 위력"],
        "royal_guard": ["보조칸 추가", "대각공격", "급소", "관통", "속공"],
        "archer": ["공격명중률증가", "조준", "저격"],
        "crossbow": ["부관임명", "수계", "화시", "고지 사격"],
        "repeating_crossbow": ["보조칸 추가", "찔러공격", "원거리 위력", "밀집사격", "연속공격강화"],
        "catapult": ["보조칸 추가", "공성", "범위사격", "투석", "거치"],
        "scholar": ["화계", "구휼", "선견"],
        "staff_officer": ["부관임명", "확산", "수계", "지계", "책략지원"],
        "strategist": ["보조칸 추가", "지형 조성", "집중", "반계"],
        "orator": ["부관임명", "순발력 저하", "사기 저하", "공격력 저하", "방어력 저하", "정신력 저하"],
        "diplomat": ["보조칸 추가", "혼란", "약화 연장", "약점공략", "확산", "파진"],
        "clerk": ["부관임명", "독려", "상태이상치료", "구휼지원"],
        "minister": ["보조칸 추가", "강화 연장", "지형정비", "방호", "방책"],
        "sorcerer": ["부관임명", "봉책", "부동", "순발력 저하", "사기 저하", "공격력 저하"],
        "mystic": ["보조칸 추가", "봉격", "방어력 저하", "정신력 저하", "약화 연장"],
        "dudu": ["보조칸 추가", "부관임명", "화계", "확산", "수계", "구휼", "독려", "대비", "수영"],
        "marine": ["보조칸 추가", "수영", "대각공격", "대비", "방패술", "회피율보조", "급소", "수계", "반격술", "침착"],
        "bandit": ["반격술", "지계", "탈취"],
        "turban": ["반격술", "지계"],
        "ruffian": ["부관임명", "난전", "대각공격", "응급처치", "산악지형보조"],
        "outlaw": ["보조칸 추가", "독공", "치명타강화", "구휼", "심공"],
        "brawler": ["기합", "반격술", "화계"],
        "pugilist": ["부관임명", "대각공격", "심공", "물지형보조"],
        "fist_saint": ["보조칸 추가", "장풍", "급소", "금강", "회피율보조"],
    }

    OLD_TO_NEW_TID = {
        "castle_defense": "brace_prep_2",
        "crane_calm": "focus_2",
        "vanguard": "spirit_prep_2",
        "spirit_spread": "spirit_prep_3",
        "hegemony": "ambition_2",
        "penetrate_art": "pierce",
        "cross_shot_art": "range_shot",
        "cross_strike": "range_shot_2",
        "square_strike": "range_shot_3",
        "far_sight": "snipe_prep_2",
        "onslaught": "weak_point",
        "charge_strike": "charge_aim_2",
        "impact": "charge_aim_3",
        "mobile_guard": "mobile_tactics",
        "mobile_attack": "mobile_tactics_2",
        "surrounded_defense": "hundred_foes",
        "four_generations": "formation_guard_2",
        "grit": "do_or_die_2",
        "ironwall": "iron_armor_2",
        "golden_guard": "diamond_2",
        "counter_boost": "counter_art_2",
        "self_ward": "castle_mind",
        "ward_physical_spread": "ward_physical_2",
        "ward_magic_spread": "ward_magic_2",
        "gale": "dash_2",
        "red_hare": "charge_2",
        "sure_footing": "rough_terrain_2",
        "block_up": "evade_up_2",
        "footwork": "evade_up_3",
        "heaven_blade": "evade_up_3",
        "discipline": "composure",
        "roar": "spell_lower_attack",
        "break_line": "spell_lower_defense",
        "blunt_strike": "spell_lower_agility",
        "dispirit": "spell_lower_morale",
        "suppressing_shot": "spell_slowness",
        "suppression_mastery": "suppressing_shot_xhy",
        "awe": "intimidate_2",
        "stratagem_spread": "stratagem_2",
        "deadly_poison": "venom_2",
        "counter_scheme": "spell_reflect_2",
        "spell_invert": "break_formation_2",
        "fire_boost": "scheme_support",
        "water_boost": "scheme_support",
        "earth_boost": "scheme_support",
        "relief_boost": "relief_support",
        "relief_spread": "relief_support_2",
        "exhort_boost": "exhort_2",
        "brocade_raider": "crush_2",
        "keen_edge": "accuracy_up_2",
        "patience": "physical_ward",
        "missile_immunity": "ranged_ward_2",
        "heavy_blow": "armor_pierce",
        # deleted
        "mounted_shot": None,
        "rapid_art": None,
        "reload_prep": None,
        # stat increase removed from class plan
        "attack_increase": None,
        "defense_increase": None,
        "mind_increase": None,
        "agility_increase": None,
        "morale_increase": None,
    }

    def map_tid(tid):
        if tid in OLD_TO_NEW_TID:
            return OLD_TO_NEW_TID[tid]
        return tid if tid in traits else None

    classes = copy.deepcopy(base_classes)
    for cid, cl in classes.items():
        if cid in FINAL_CLASS_POOLS:
            cl["Pool"] = [ko_to_id[ko] for ko in FINAL_CLASS_POOLS[cid]]
        # Clean NPC Plan and ensure prerequisites appear at or before dependents
        if cl.get("Plan"):
            level_of = {}
            for lp in cl["Plan"]:
                nt = map_tid(lp["Trait"])
                if nt:
                    level_of[nt] = min(level_of[nt], lp["Level"]) if nt in level_of else lp["Level"]
            # Pull in missing prerequisites and clamp prerequisite levels <= dependent level
            changed = True
            while changed:
                changed = False
                for tid_p, lv_p in list(level_of.items()):
                    for req in traits[tid_p].get("Requires", []):
                        if req not in level_of or level_of[req] > lv_p:
                            level_of[req] = lv_p
                            changed = True
            # Topological sort by (Level, stage, id)
            ordered = []
            visited = set()
            def visit(tid_v):
                if tid_v in visited or tid_v not in level_of:
                    return
                for req in traits[tid_v].get("Requires", []):
                    visit(req)
                visited.add(tid_v)
                ordered.append({"Level": level_of[tid_v], "Trait": tid_v})
            for tid_p, _ in sorted(level_of.items(), key=lambda kv: (kv[1], traits[kv[0]].get("Stage", 0), kv[0])):
                visit(tid_p)
            cl["Plan"] = ordered
        # Clean class Skills
        if cl.get("Skills"):
            cl["Skills"] = [s for s in cl["Skills"] if s in skills]

    save_json(os.path.join(DST, "classes.json"), {"ReplaceClasses": True, "Classes": classes})

    # ------------------------------------------------------------------
    # 5. CHARACTERS (parse finalized officer table from final_reform_spec.md)
    # ------------------------------------------------------------------
    spec_path = os.path.join(ROOT, "idea", "traits_classes_officers_reform_final.md")
    spec_txt = open(spec_path, "r", encoding="utf-8").read()
    final_officer_traits = {}
    for line in spec_txt.splitlines():
        m = re.match(r"^\|\s*\*?\*?[^|]+\*?\*?\s*\|\s*`([^`]+)`\s*\|\s*[^|]+\s*\|\s*([^|]+)\s*\|$", line)
        if m:
            oid, raw = m.group(1).strip(), m.group(2).strip()
            if raw == "—":
                final_officer_traits[oid] = []
            else:
                names = [x.strip() for x in raw.split("·") if x.strip()]
                final_officer_traits[oid] = [ko_to_id[n] for n in names]

    def update_chars(src_map):
        out = {}
        for chid, ch in src_map.items():
            nc = copy.deepcopy(ch)
            if chid in final_officer_traits:
                tids = final_officer_traits[chid]
                nc["Learn"] = list(tids)
                nc["Traits"] = list(tids)
            else:
                if nc.get("Learn"):
                    nc["Learn"] = list(dict.fromkeys(x for x in (map_tid(t) for t in nc["Learn"]) if x))
                if nc.get("Traits"):
                    nc["Traits"] = list(dict.fromkeys(x for x in (map_tid(t) for t in nc["Traits"]) if x))
            if nc.get("TraitAt"):
                new_at = {}
                for t, lv in nc["TraitAt"].items():
                    nt = map_tid(t)
                    if nt and (not traits[nt].get("Owner") or traits[nt]["Owner"] == chid):
                        new_at[nt] = min(new_at[nt], lv) if nt in new_at else lv
                nc["TraitAt"] = new_at
            out[chid] = nc
        return out

    save_json(os.path.join(DST, "characters.json"), {"Characters": update_chars(base_chars)})
    save_json(os.path.join(DST, "characters_story.json"), {"Characters": update_chars(base_chars_story)})

    # ------------------------------------------------------------------
    # 6. EQUIPMENT (ReplaceEquipment: true, auto blacksmith upgrades for all upgradeable trait gear)
    # ------------------------------------------------------------------
    equip = copy.deepcopy(base_equip)
    EQUIP_OVERRIDES = {
        "qinglong_blade": ["armor_pierce"],
        "red_hare": ["charge_2"],
        "white_feather_fan": ["half_cost"],
        "yujin_tally": ["physical_ward"],
        "imperial_seal": ["heaven_mandate"],
        "yang_youji_bow": ["hundred_paces"],
        "tangni_armor": ["brace_prep_2"],
        "crane_robe": ["focus_2"],
        "bean_pouch": ["bean_pouch"],
        "mirror_armor": ["ranged_ward_2"],
        "twin_swords": ["relentless_2"],
        "serpent_spear": ["pierce_2"],
    }
    for eid, eq in list(equip.items()):
        if eid in EQUIP_OVERRIDES:
            eq["Traits"] = list(EQUIP_OVERRIDES[eid])
        else:
            if eq.get("Traits"):
                eq["Traits"] = list(dict.fromkeys(x for x in (map_tid(t) for t in eq["Traits"]) if x))
            if eq.get("Learn"):
                eq["Learn"] = list(dict.fromkeys(x for x in (map_tid(t) for t in eq["Learn"]) if x))
            if eq.get("Skills"):
                eq["Skills"] = [s for s in eq["Skills"] if s in skills]

    # Build group -> ordered trait family ids
    by_group = {}
    for tid, tr in traits.items():
        grp = tr.get("Group") or tid
        by_group.setdefault(grp, []).append(tid)
    for grp in by_group:
        by_group[grp].sort(key=lambda x: (traits[x].get("Stage", 0), x))

    # Automatically chain blacksmith upgrades for every equipment carrying a non-max tiered trait.
    # UpgradeCost = next stage trait Cost * 5 (per spec).
    upgrade_count = 0
    for eid in sorted(list(equip.keys())):
        cur_id = eid
        step = 1
        while True:
            cur_eq = equip[cur_id]
            cur_traits = cur_eq.get("Traits", [])
            next_traits = list(cur_traits)
            next_trait_id = None
            for i, tid in enumerate(cur_traits):
                grp = traits[tid].get("Group") or tid
                fam = by_group.get(grp, [tid])
                if len(fam) > 1 and tid in fam:
                    pos = fam.index(tid)
                    if pos + 1 < len(fam):
                        next_trait_id = fam[pos + 1]
                        next_traits[i] = next_trait_id
                        break
            if not next_trait_id:
                break
            nt = traits[next_trait_id]
            up_id = f"{eid}_{step + 1}"
            suffix = "·강" if step == 1 else "·극"
            cur_eq["UpgradeTo"] = up_id
            cur_eq["UpgradeCost"] = nt["Cost"] * 5
            u = copy.deepcopy(equip[eid])
            u["Name"] = equip[eid]["Name"] + suffix
            u["Desc"] = (equip[eid].get("Desc", "") + f" [강화] {nt['Name']} {nt.get('Stage', step+1)}단계({nt['Desc']})").strip()
            u["Traits"] = next_traits
            u.pop("UpgradeTo", None)
            u.pop("UpgradeCost", None)
            u.pop("Line", None)
            u.pop("Tier", None)
            equip[up_id] = u
            upgrade_count += 1
            cur_id = up_id
            step += 1

    save_json(os.path.join(DST, "equipment.json"), {"ReplaceEquipment": True, "Equipment": equip})

    # ------------------------------------------------------------------
    # 6b. SHOPS OVERLAY (mark blacksmiths with Smith: true)
    # ------------------------------------------------------------------
    base_shops = load_json(os.path.join(SRC, "shops.json"))["Shops"]
    smith_shops = {}
    for sid, sh in base_shops.items():
        if sid in ("weapons", "weapons_iron", "weapons_steel"):
            ns = copy.deepcopy(sh)
            ns["Smith"] = True
            smith_shops[sid] = ns
    save_json(os.path.join(DST, "shops.json"), {"Shops": smith_shops})

    # ------------------------------------------------------------------
    # 7. ITEMS (manuals always stage 1, vanguard->spirit_prep, missile_immunity->deadly)
    # ------------------------------------------------------------------
    items = copy.deepcopy(base_items)
    MANUAL_OVERRIDES = {
        "vanguard": "spirit_prep",
        "missile_immunity": "deadly",
    }
    for iid, it in items.items():
        if it.get("Effect") == "learn_trait":
            orig_t = it.get("Trait", "")
            if orig_t in MANUAL_OVERRIDES:
                nt = MANUAL_OVERRIDES[orig_t]
            else:
                nt = map_tid(orig_t)
                if nt and traits[nt].get("Group"):
                    nt = traits[nt]["Group"]  # Always stage 1 for manuals
            if nt and nt in traits:
                it["Trait"] = nt
                it["Name"] = ""
                it["Desc"] = ""
                if traits[nt]["Cost"] > 0:
                    it["Price"] = traits[nt]["Cost"] * 10

    save_json(os.path.join(DST, "items.json"), {"ReplaceItems": True, "Items": items})

    print(f"Built data_reform: {len(traits)} traits, {len(skills)} skills, {len(classes)} classes, {len(equip)} equip, {len(items)} items")


if __name__ == "__main__":
    main()
