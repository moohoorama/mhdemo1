# ver6 육성 개편 — 시스템 규칙 명세

> 2026-12-20 게임에 적용됨. 지금 규칙의 기준은 [logic-traits.md](../logic-traits.md)·[logic-growth.md](../logic-growth.md)·[logic-combat.md](../logic-combat.md)·[data-item.md](../data-item.md)·[system-save.md](../system-save.md)이고, 이 문서는 설계 기록이다. 구현 결정(D-6xx)과 어긋나던 곳은 2026-12-20 문서 정리에서 그 결정 번호를 붙여 고쳤다.

작성: 명세(시스템) 역할, 2026-12-19. 기준 문서: `ver5/idea/ver6_concept.md`(이하 기획서), `ver5/idea/ver6_officer_styles.md`(이하 배정 초안), `result/20261219/v6-trait-test-plan/검증설계.md`, `result/20261219/v6-other-enemy-tens/검토.md`(기타 적 개인 추천). 이 문서가 정한 결정은 `result/20261219/20261219-ver6-growth-impl/결정사항.md`의 **D-200~D-222**이다.

이 문서는 특성 하나하나의 전투 효과를 다루지 않는다. 그것은 명세(특성)의 `rules-traits.md`·`catalog.json`이 정한다. 여기서는 성장·학습·무료 특성·승급 경로·병법서·부관 공유·무작위 배정·경험치·장비 조율·배정표·이관을 정한다. 특성 id는 명세(특성)가 정한다. 새 특성의 id는 같은 날 나온 `catalog.json`(명세(특성))의 id를 붙였다. 삭제·장비 전용 단계 목록도 catalog.json(`removed` 42개, `learnable: false` 단계 29개)이 기준이며 이 문서의 표는 그것을 그대로 옮겼다. 둘이 다르면 catalog.json을 따르고 이 문서를 고친다.

코드·데이터 위치는 [codemap.md](codemap.md)에 있다.

## 0. 공통 표기

- **P** = `Rules.PointsPerLevel` = 100. **LC** = `Rules.LearnCost` = 1,000(새 값, D-201).
- **학습 가능 특성** = `Cost == LC`. **학습 불가 특성** = `Cost == 0`(장비·지급 전용, 2.1절). LC가 0인 데이터(시험용 `internal/testdata/mini`)는 현행처럼 특성마다 다른 Cost를 쓴다.
- **무리** = `Group`(없으면 자기 id). **k단계** = `Stage`. "1단계"는 단계가 없는 특성도 포함한다.
- **계통 첫 병종** = `Data.ClassLine(병종)[0]`. **계열 풀** = 그 장수가 오를 수 있는 모든 병종(갈래 포함)의 `Pool` 합집합.
- 레벨 계산의 "계획 레벨"은 `TraitPlanStep` 15로 k번째(0부터) 고유 계획이 `k × 15 + 1`레벨에 열린다: 1·16·31·46·61.
- 예시 계산은 손계산값이다. 테스트 예상값은 이 표기를 그대로 쓴다.

## 1. 특성치

| 상황 | ver6 규칙 | 현행 | 코드 |
|---|---|---|---|
| 새로 만드는 장수(새 게임 명단, 합류, 전투 중 합류, 스폰으로 처음 생기는 플레이어 장수) | `Points = P × 레벨` | `P × (레벨 − 1)` | `engine.go addCharacterAt` |
| 레벨업 | 오른 레벨마다 `+P` | 같음 | `growth.go gainXP` |
| 이미 있는 장수가 이야기 합류 노드를 다시 만남(`joinAt`) | 모자란 레벨만큼 `+P × 차` | 같음 | `growth.go raiseTo` |
| 떠났다 돌아옴(`Away` 복귀) | 놓친 기준 레벨 상승분 `+P × max(missed, 0)`. 시작 점수를 다시 주지 않는다 | 같음 | `growth.go welcome` |
| 웨이포인트 정확 레벨(`Start.ExactLevel`) | `Points = P × 레벨`, `Learned` 비움 | `P × (레벨 − 1)` | `waypoint.go arrive` |
| 다시 출전(`retry` keepGrowth) | 체크포인트 점수 + `P × 오른 레벨` | 같음 | `engine.go retry` |

- 특성치는 이월된다. 상한은 없다.
- 레벨 L의 장수가 지금까지 받은 특성치 합은 언제나 `P × L`이다(중간 합류여도). 구매 횟수 상한 = `floor(P × L / LC)`. 무료 특성(3절)·장비·병법서·부관 효과는 이 횟수에 들지 않는다.

**예시 계산**

| 경우 | ver6 | 현행 |
|---|---:|---:|
| 새 게임 유비 1레벨 | 100 | 0 |
| 1레벨에서 10레벨까지 레벨업 9번 | 100 + 900 = 1,000 → 첫 구매 가능 | 900 |
| 이적 22장 합류 39레벨(`c22-join-yiji`) | 3,900 | 3,800 |
| 간옹 7장 앞 합류 13레벨(`story_test` 시나리오) | 1,300 | 1,200 |
| 20레벨에 떠나 놓친 기준 레벨 +6으로 복귀, 떠날 때 남은 점수 400 | 400 + 600 = 1,000 | 같음 |
| 기획서 표: 40레벨 누적 | 4,000 → 4회 | — |

## 2. 학습과 강화

### 2.1 비용

- 모든 학습 가능 단계는 `LC` = 1,000점이다. 1단계 학습과 강화(2·3단계)가 같다.
- `TraitCost(장수, 특성) = Cost`. 할인은 없다(괄목상대 삭제, 2.5절).
- 검증(`LC > 0`일 때): 모든 특성의 `Cost ∈ {0, LC}`. 병종 `Pool`·장수 `Learn`·장비 `Learn`·`Class.Free`·병법서 `Trait`은 `Cost == LC`여야 한다.
- **Cost 0의 뜻**: 학습 창에 나오지 않고 특성치로 살 수 없으며 병법서도 가르치지 않는다. 장비 `Traits`, NPC 계획(`Traits`·`TraitAt`·`Spawn.Traits`)으로만 붙는다. 장비 전용 특성과 장비 전용 단계(11절)가 여기에 든다.
- 병법서 `Price`와 대장간 `UpgradeCost`는 데이터의 숫자를 그대로 둔다. 가격 조정은 범위 밖이다(D-221).

### 2.2 학습 가능 조건 (`engine.go learnable`)

현행 다섯 조건을 유지하고 아래만 바꾼다.

1. **학습 풀** = 고유 `Learn` ∪ 지금 병종 `AllPool` ∪ 배운 것(`Learned`) ∪ **무료 특성**(3절) ∪ 장비 `Learn`, 그리고 각 무리의 모든 단계(`TraitFamily`).
2. `Cost == LC`(현행 `Cost ≥ 1`).
3. 지금 병종 `Tier ≥ MinClassTier`(2.3절), `ClassOnly`가 있으면 지금 병종이 그 안.
4. 선행(`Requires`)을 모두 가짐. 판정 대상은 `traits()`(본인·장비·부관·무료 특성 포함)이고 같은 무리의 더 높은 단계도 된다(현행).
5. 본인이 아직 갖지 않음: innate ∪ `Learned` ∪ 장비 `Traits` ∪ **무료 특성**.

- 학습 창이 열리는 조건(`canLearn`)은 현행 식 그대로다: 학습 가능한 것이 하나라도 있고 `Points ≥ TraitCost`. 정액이므로 사실상 `Points ≥ 1,000`이다.
- 전투 중 레벨업 학습 알림, 이야기 모드 관리 창의 학습, `learn_close`, 남은 점수 이월은 현행 그대로다.
- **강화는 새 자리를 차지하지 않는다**는 설계상의 셈법이다. 엔진에는 자리 수 제한이 없다. 배운 특성 수를 세는 코드를 새로 만들지 않는다.

### 2.3 단계별 병종 등급 (`MinClassTier`, D-202)

```text
T(무리) = 그 무리 1단계를 자기 Pool에 둔 병종(폐기 병종 제외) 가운데 가장 낮은 Tier
          어느 병종도 가르치지 않는 무리(고유 전용)는 0
MinClassTier(1단계) = 0          예외: 부관임명 1, 보조칸 추가 2
MinClassTier(k단계, k ≥ 2) = min(2, T + k − 1)
```

- 병종 풀 특성은 그 병종에 올라야 풀에 들어오므로 1단계에 따로 등급을 둘 필요가 없다. 고유 후보는 초급부터 살 수 있다.
- "초급 특성은 중급부터 강화, 중급 특성은 상급부터, 상급은 상급에서"를 그대로 계산한다.
- 감사 테스트(신설 `TestV6MinClassTierRule`)가 모든 특성의 `MinClassTier`를 이 식으로 검산한다. catalog.json의 `minTier`는 이 식과 모두 일치한다(2026-12-19 대조, 학습 가능 단계 227개).

| T | 2단계 이상이 있는 무리 (catalog.json, 1단계 id) | 2단계 등급 | 3단계 등급 |
|---:|---|---:|---:|
| 0 | 결사(do_or_die) · 일당백(hundred_foes) · 안하무인(arrogance) · 기습(charge_aim) · 공격명중률증가(accuracy_up) · 보법(footwork) · 기동전(mobile_tactics) · 인덕(virtue) · 대비(brace_prep) · 조준(aim_prep) · 기합(spirit_prep) · 집중(focus) · 감군(guard_commission) · 반격술(counter_art) · 위압(intimidate) · 침식(erosion) · 혼란(stratagem) · 반계(spell_reflect) · 보복(reprisal) · 금강(diamond) · 책략회피(magic_ward) · 저격(snipe_prep) · 유격전(guerrilla) · 탈취(plunder) · 봉책(spell_seal) · 방호(ward_physical) · 방책(ward_magic) · 구휼지원(relief_support) · 치명타부여(inspire_prep) · 타격범위 변경(stance_prep) | 1 | — |
| 1 | 물리피해감소(physical_ward) · 밀집대형(formation_guard) · 군략(foresight) · 응급치료(first_aid) · 심공(drain) · 약화(weaken, 3단계) · 상태이상치료(status_cure) · 철갑(iron_armor) · 확산(spread) · 이동속도 저하(spell_slowness) | 2 | 2 |
| 2 | 치명타지원(crit_boost) · 연속공격지원(double_power) · 권법(fist_art) · 물리피해증가(physical_power) · 방패술(shield_art) · 속공(swiftness) · 협동(assist) · 파진(break_formation) · 범위사격(range_shot) · 돌격(charge) · 약화 연장(status_double, 선술사 풀) | 2 | — |

- 예: 반격술 2단계 = min(2, 0 + 1) = 1 → 중보병·권사(20레벨)부터. 약화 3단계 = min(2, 1 + 2) = 2 → 세객 경로는 종횡가, 간옹(고유)은 연노병(40레벨)부터. 속공은 노기병 풀(T = 2)이 가장 낮으므로 관우·관흥·주창(고유)도 속공 2단계는 상급(40레벨)부터.
- 돌격(charge)·횡격·돌파·수영·방진처럼 수군·도독 풀(T = 2)에 있는 무리도 식 그대로다: 돌격 2단계 = 2. 수군이 적 전용이어도 예외를 두지 않는다.
- 선술사(보류, Tier 2) 풀의 약화 연장은 T = 2 → 2단계 = 2. 봉책은 폐기된 방술사 풀에만 있어 T = 0 → 2단계 = 1. 능력치 저하 다섯과 부동·봉격은 단계가 없어 영향이 없다.

### 2.4 학습 회계 검산 (기획서 2절 표)

| 레벨 | 누적 특성치 | 구매 횟수 | 고유 2회 + 부관임명 뒤 남는 횟수 |
|---:|---:|---:|---|
| 10 | 1,000 | 1 | 셋 다 살 수 없음 |
| 20 | 2,000 | 2 | 셋 다 살 수 없음 |
| 40 | 4,000 | 4 | 1 |
| 70 | 7,000 | 7 | 4 |
| 99 | 9,900 | 9 | 6 |

### 2.5 괄목상대 (rapid_growth)

- 특성과 효과 키 `trait_discount`(`FxTraitDiscount`)를 지운다. `TraitCost`의 할인 분기도 지운다.
- 병법서 `manual_rapid_growth`는 아이템 id를 유지하고 박학(erudition)을 가르친다(D-216). 이름·설명은 `fillLearnTraitItem`이 "병법서·박학"으로 채운다.
- 저장에 배워 둔 괄목상대는 12절대로 지우고 1,000점 돌려준다.

## 3. 무료 특성 (D-204)

| 계통 첫 병종 (id) | `Free` | 적용 경로 |
|---|---|---|
| 경보병 (light_infantry) | 대비 (brace_prep) | 근위병, 장창병 |
| 경기병 (light_cavalry) | 공격명중률증가 (accuracy_up) | 친위대, 노기병 |
| 궁병 (archer) | 조준 (aim_prep) | 연노병, 발석거 |
| 서생 (scholar) | 화계 (fire) | 군사, 종횡가, 상서 |
| 적병 (bandit) | 탈취 (plunder) | 의적 |
| 무도가 (brawler) | 기합 (spirit_prep) | 권성 |
| 도독 (dudu, 단일) | 수계 (water) | 도독 |
| 수군 (marine, 단일) | 수영 (swim) | 수군 |
| 황건적·민중·방술사(폐기)·선술사 | 없음 | 개편 보류(D-221) |

- **정의**: `FreeTrait(c) = Classes[ClassLine(c.Class)[0]].Free`. 1단계 하나뿐이다.
- **지급 시점**: 따로 지급하지 않는다. `traits(c)`가 계산할 때 본인 것과 (살아 있는) 부관 것을 더한다. 그래서 새 게임·합류·상위 병종으로 합류·승급·복귀·웨이포인트 어디서 와도 같은 하나를 갖고, 승급해도 유지된다. 저장에는 남지 않는다.
- **학습**: 무료 특성은 "본인이 가진 것"이라 학습 목록에 나오지 않는다. 그 무리의 2단계는 학습 가능(1,000점, 2.3절 등급)하고 선행(1단계)은 무료 특성으로 만족한다.
- **병법서**: 무료 특성을 가르치는 병법서는 그 장수에게 "이미 가짐"으로 거부된다(7절).
- **NPC**: 일반병 계획 1레벨(5절)이 같은 특성을 주므로 결과가 같다. `traits()`는 NPC에게도 더하되 중복은 한 번이다.
- **검증**: `Free`가 있으면 그 병종 자신의 `Pool`에 있고, 그 병종은 `Tier 0`이거나 `PromotedFrom`이 없는 병종이며, `Cost == LC`이고 1단계여야 한다.
- **이미 배운 장수(저장)**: `Learned`에 무료 특성 id가 있으면 지우고 max(ver5 Cost, 1,000)을 돌려준다(12절).

**예시**

- 고순 45레벨 합류: 병종 장창병, `ClassLine` = [경보병, 중보병, 장창병] → 무료 대비. `Learned` = [], `traits` ∋ 대비. 학습 목록에 대비 2단계(등급 1 ≤ 2)가 있다.
- 황충 46레벨(노기병): 무료 공격명중률증가(+5%p). 1,000점으로 2단계(+15%p)를 산다.
- 주창(의적)을 부관으로 둔 관우: 관우 무료 공격명중률증가 + 부관 무료 탈취를 함께 가진다(8절).

## 4. 병종 경로 11개와 등급별 목록

### 4.1 경로표 (기획서 3절과 부록)

`Pool` 열은 그 병종 **자신의** 풀이다(상위 병종은 아래 병종 것을 다시 적지 않는다, `TestClassPoolDoesNotDuplicateAncestors`). ★ 하나 = 강화 한 번. 굵은 글씨는 무료.

| 경로 | 초급 Pool | 중급 Pool | 상급 Pool | 강화(시점) | 유료 7 + 강화 = 총비용 |
|---|---|---|---|---|---:|
| 경보병 → 중보병 → 근위병 | **대비**★, 대각공격, 반격술★ | 부관임명, 밀집대형★, 철갑★ | 방어전술(mp_defense), 호위 | 대비·반격술(중급), 밀집대형·철갑(상급) | 7,000 + 4,000 = 11,000 |
| 경보병 → 중보병 → 장창병 | 위와 같음 | 위와 같음 | 장창, 협동★ | 위 넷 + 협동(상급) | 7,000 + 5,000 = 12,000 |
| 경기병 → 중기병 → 친위대 | **공격명중률증가**★, 이동력상승, 물리피해감소★ | 부관임명, 반격피해감소, 대각공격 | 공격전술(mp_attack), 물리피해증가(physical_power)★ | 명중·물리피해감소(중급), 물리피해증가(상급) | 7,000 + 3,000 = 10,000 |
| 경기병 → 궁기병 → 노기병 | 위와 같음 | 부관임명, 이동속도 저하★, 험지이동 | 견제사격(suppress_shot), 속공★ | 명중·물리피해감소(중급), 이동속도 저하·속공(상급) | 7,000 + 4,000 = 11,000 |
| 궁병 → 노병 → 연노병 | **조준**★, 저격★, 공격명중률증가★ | 부관임명, 고지사격, 공성 | 물리피해증가(physical_power)★, 연속공격지원★ | 조준·저격·명중(중급), 물리피해증가·연속공격지원(상급) | 7,000 + 5,000 = 12,000 |
| 궁병 → 노병 → 발석거 | 위와 같음 | 위와 같음 | 거치, 범위사격★ | 조준·저격·명중(중급), 범위사격(상급) | 7,000 + 4,000 = 11,000 |
| 서생 → 책사 → 군사 | **화계**, 구휼, 집중★ | 부관임명, 군략★, 확산★ | 책략전술(mp_mind), 비책 | 집중(중급), 군략·확산(상급) | 7,000 + 3,000 = 10,000 |
| 서생 → 세객 → 종횡가 | 위와 같음 | 부관임명, 약화(weaken)★★, 약점공략 | 파진★, 확산★ | 집중(중급), 약화 2·3·파진·확산(상급) | 7,000 + 5,000 = 12,000 |
| 서생 → 종사 → 상서 | 위와 같음 | 부관임명, 독려, 상태이상치료★ | 아군지원(ally_support), 기세(momentum) | 집중(중급), 상태이상치료(상급) | 7,000 + 2,000 = 9,000 |
| 적병 → 흉적 → 의적 | **탈취**★, 지계, 유격전(guerrilla)★ | 부관임명, 응급치료★, 대각공격 | 지휘전술(mp_morale), 치명타지원★ | 탈취·유격전(중급), 응급치료·치명타지원(상급) | 7,000 + 4,000 = 11,000 |
| 무도가 → 권사 → 권성 | **기합**★, 화계, 반격술★ | 부관임명, 장풍, 심공★ | 기동전술(mp_agility), 권법(fist_art)★ | 기합·반격술(중급), 심공·권법(상급) | 7,000 + 4,000 = 11,000 |

- 현행 id: 대비 brace_prep, 대각공격 diagonal, 반격술 counter_art, 부관임명 deputy_appoint, 밀집대형 formation_guard, 철갑 iron_armor, 호위 bodyguard, 장창 long_spear, 협동 assist, 공격명중률증가 accuracy_up, 이동력상승 dash, 책략회피 magic_ward, 물리피해감소 physical_ward, 반격피해감소 counter_ward, 이동속도 저하 spell_slowness, 험지이동 rough_terrain, 속공 swiftness, 조준 aim_prep, 저격 snipe_prep, 고지사격 highland_shot, 공성 siegecraft, 연속공격지원 double_power, 거치 emplaced_reach, 범위사격 range_shot, 화계 fire, 구휼 relief, 집중 focus, 군략 foresight, 확산 spread, 비책 scheme_support, 약점공략 weak_point, 파진 break_formation, 독려 exhort, 상태이상치료 status_cure, 탈취 plunder, 지계 earth, 응급치료 first_aid, 치명타지원 crit_boost, 기합 spirit_prep, 장풍 palm_wind, 심공 drain.
- 총비용 검산: 유료 7개 × 1,000 + ★ 개수 × 1,000. 무료 1단계는 0이다. 기획서 표의 11,000·12,000·11,000·11,000·12,000·11,000·10,000·12,000·9,000·11,000·11,000과 일치한다.
- 단일 병종: 도독 `Pool` = 수계(**무료**)·화계·수영·부관임명·구휼·독려·확산★·방진, 수군 `Pool` = 수영(**무료**)·대각공격·반격술★·부관임명·돌격·방패술★·횡격·돌파. 수군은 적 전용이다(플레이어 장수 없음).
- 황건적(turban)·선술사(mystic)·방술사(sorcerer, 폐기)·민중은 현행 `Pool`·`Plan`을 그대로 둔다(보류, D-221). 이 풀에 지워지는 id는 없다.

### 4.2 classes.json에서 바뀌는 것

| 병종 | Tier | Promotes | Bonus (공,방,정,민,사,병) | Move / MPBase | 그 밖 |
|---|---:|---|---|---|---|
| 중보병 heavy_infantry | 1 | [guards, pikeman] | 현행 | 현행 | — |
| 장창병 pikeman | 1 → **2** | [chariot] → **없음** | [14,11,5,9,8,19] → **[15,13,5,9,9,20]** | 4/20 → **5/26** | Desc를 상급 창병으로. 시험안(D-205) |
| 전차대 chariot | **삭제** | — | — | — | 스프라이트 파일은 남긴다(미사용) |
| 궁기병 horse_archer | 1 | 현행 | 공격 15 → **14** | 현행 | 승급으로 공격 보정이 줄지 않게 |
| 노기병 horse_crossbow | 2 | 현행 | 공격 17 → **14** | 현행 | 기획서 시험안 13~14의 상한 |
| 계통 첫 병종 8개 | — | — | — | — | `Free` 추가(3절) |
| 28개 비폐기 병종(황건적·민중·선술사 제외) | — | — | — | — | `Pool`·`Plan` 교체(4.1·5절) |

- 근위병 Bonus [14,14,5,9,10,20]과 장창병 시험안 [15,13,5,9,9,20]: 합계 72 대 71. 장창병은 공격 +1·방어 −1로 "공방을 고르게"를 맞췄다. 전차대(70)보다 1 높다. 균형은 `make test-balance`로 확인한다.
- 노기병 순발력 보정 10은 연노병(12)보다 낮아 "궁병보다 순발력을 낮춘다"를 이미 만족하므로 그대로 둔다.

### 4.3 전차대 폐지와 장창병 이동의 영향

| 대상 | 현행 | 처리 |
|---|---|---|
| 장수 Class = chariot | 동탁·고순·고순(gaoshun_lu)·악진·서황·오란·맹달 | Class = pikeman. 그 레벨이 40 미만이면 `PromotedAt`이 중보병(20~39)·경보병(1~19)으로 내린다 |
| 장수 Class = pikeman | 서성·전종(34레벨) | 그대로. 34레벨이면 중보병으로 나온다(창 장비는 `refitGear`가 바꾼다) |
| 스테이지 stage42v.json | troop_cavalry Spawn `Class: chariot` | `Class` 덮어쓰기를 지운다(친위대 계통으로 나온다). 같은 계열(`ClassFamily`)이 아니라 장창병으로는 못 바꾼다 |
| 스테이지 stage09.json | troop_footman 3기 `Class: pikeman` | 그대로. 15레벨 전투라 지금도 경보병으로 내려 나온다 |
| mapeditor.json | Families 보병에 chariot | 지운다 |
| 장면·탐험 `Sprite: pikeman` | 그림 이름 | 그대로(병종과 무관) |
| 승급 아이템 | 장창병은 중급 인수, 전차대는 상급 인수 | 장창병은 상급 인수(insu_high)로 중보병에서 오른다. 데이터 변경 없음 |
| 저장(12절) | 장창병(옛 중급) 20~39레벨, 전차대 | 장창병 20~39레벨은 중보병으로 내리고 창은 창고로. 전차대는 레벨대로 장창병(40↑)·중보병으로. 인수는 돌려주지 않는다(같은 등급에 머무르거나 올라간다) |
| 스프라이트 시험 | 고순 등 7명이 전차대 → 장창병 그림 | `TestOfficerPaletteDistinction` 위험(14절) |

### 4.4 보류와 단일 병종

- 황건적·방술사 계통 개편, 주창의 수군 승급, 수군 확보용 새 장수 영입: 하지 않는다(기획서 3절).
- 도독과 수군은 승급이 없는 상급(Tier 2) 단일 병종이다. 그 풀의 강화(확산 2·반격술 2·방패술 2)는 2.3절 식에 따라 Tier 2에서 바로 살 수 있다.

## 5. 일반병 자동 학습표 (`classes.json` `Plan`, D-207)

- 기획서 3절 확정안을 옮긴다. 일반병은 부관임명을 건너뛴다. 강화는 한 자리로 센다(2단계 id).
- 각 병종에는 그 병종이 쓰이는 레벨까지만 적는다: 초급 10까지, 중급 30까지, 상급·단일 60까지. 같은 초급을 나누는 경로는 초급·중급 칸이 같다(현행 배치 규칙 4).
- NPC 장수는 이 계획과 고유 계획(6절)의 합을 갖는다(`content.PlannedTraits`, 현행).

```text
light_infantry      [1 brace_prep, 10 diagonal]
heavy_infantry      [1 brace_prep, 10 diagonal, 20 formation_guard, 30 counter_art]
guards              heavy_infantry + [40 bodyguard, 50 counter_art_2, 60 iron_armor]
pikeman             heavy_infantry + [40 long_spear, 50 assist, 60 assist_2]
light_cavalry       [1 accuracy_up, 10 dash]
heavy_cavalry       light_cavalry + [20 counter_ward, 30 physical_ward]
royal_guard         heavy_cavalry + [40 mp_attack, 50 physical_power, 60 physical_power_2]
horse_archer        light_cavalry + [20 spell_slowness, 30 rough_terrain]
horse_crossbow      horse_archer + [40 suppress_shot, 50 swiftness, 60 accuracy_up_2]
archer              [1 aim_prep, 10 accuracy_up]
crossbow            archer + [20 highland_shot, 30 siegecraft]
repeating_crossbow  crossbow + [40 double_power, 50 physical_power, 60 double_power_2]
catapult            crossbow + [40 range_shot, 50 emplaced_reach, 60 range_shot_2]
scholar             [1 fire, 10 relief]
staff_officer       scholar + [20 spread, 30 foresight]
strategist          staff_officer + [40 scheme_support, 50 mp_mind, 60 spread_2]
orator              scholar + [20 weaken, 30 weak_point]
diplomat            orator + [40 break_formation, 50 weaken_2, 60 spread]
clerk               scholar + [20 exhort, 30 status_cure]
minister            clerk + [40 ally_support, 50 status_cure_2, 60 momentum]
bandit              [1 plunder, 10 guerrilla]
ruffian             bandit + [20 diagonal, 30 earth]
outlaw              ruffian + [40 mp_morale, 50 crit_boost, 60 crit_boost_2]
brawler             [1 spirit_prep, 10 counter_art]
pugilist            brawler + [20 palm_wind, 30 drain]
fist_saint          pugilist + [40 fist_art, 50 counter_art_2, 60 fist_art_2]
dudu                [1 water, 10 swim, 20 fire, 30 spread, 40 iron_lock, 50 relief, 60 spread_2]
marine              [1 swim, 10 diagonal, 20 charge, 30 shield_art, 40 side_strike, 50 counter_art, 60 breakthrough]
turban·mystic·sorcerer  현행 그대로
```

- 감사 테스트가 지키는 성질: Plan의 모든 특성은 계열 풀 무리에 속한다(`TestOfficerTraitsDataPlanAndNeeds`), `MinClassTier ≤ Tier`, Needs가 병종 공격 방식과 맞는다, 같은 레벨에 같은 무리 둘 없음, 2단계는 1단계보다 같거나 뒤(`TestClassPlannedTraitPrerequisites`). 위 표는 모두 만족한다. 확산 2단계 선행에서 비책을 빼는 것(기획서 6절)이 전제다. 빼지 않으면 도독 계획이 감사에 걸린다.
- 상서 40 아군지원: 독려(20)·상태이상치료(30) 뒤라 기획서의 사용 조건을 만족한다.
- 종횡가 60은 확산 1단계다(일반병 강화 없음).
- 일반병 템플릿 `troop_highland_catapult`의 고유 목록 `emplaced_reach_2`·`highland_shot_2`는 남는 단계로 내린다: `emplaced_reach`·`highland_shot`(12절 NPC 열).

## 6. 장수 배정표

### 6.1 배정 규칙 (D-208)

1. **Learn** = 고유 후보 네 개(+ 장비 조건 특성, D-210). 플레이어 장수가 학습 풀로 쓰고, 모든 장수가 NPC로 나올 때의 계획을 덮는다(`TestOfficerLearnContainsTraitsAndTraitAt`).
2. **Traits(NPC 계획 순서)** = 대표 후보 먼저, 나머지는 표 순서. 대표 = 주요 18명은 배정 초안의 굵은 글씨, 기타 20명·적은 첫째.
3. 계획에는 **1단계 id만** 적는다. 예외는 기획서가 단계를 정한 것: 조조 61레벨 대혼란 = 혼란 2단계(stratagem_2).
4. **선행 끼우기**: 고유 특성의 선행(`Requires`, 같은 무리 아래 단계 제외)이 그 슬롯 레벨까지의 병종 계획에 없으면 그 특성 바로 앞에 선행을 끼운다(현행 배치 규칙 2-2). 적용: 유비 부관임명(용인술 선행), 번궁·허사 화계(화공), 주연 화계(화공), 주유 화계(화신). 명세(특성)가 선행을 더하거나 빼면 같은 규칙으로 다시 계산한다.
5. **TraitAt**는 기획서·배정 초안이 레벨을 정한 것만 둔다: 조조 다재다능 1, 순유 백출 40, 서황 철갑 20(병종 몫, "서황의 철갑은 병종에서 배운다"), 주유 파진 24·학익진 27(현행 유지). 그 밖의 현행 TraitAt(장합 범위사격 20, 조조 문무겸비·패기·허실·패기 2단계, 육손 대비 2단계·명가, 여몽 심공, 감녕 격파 2단계, 순유 박학, 곽가 논변, 유엽·오의 범위사격 3단계)는 지운다. 태사자(배정표 밖) 난사 20은 둔다.
6. 계열 풀 중복 금지(`TestOfficerTraitsDoNotDuplicateOwnClass`): 네 후보는 새 계열 풀(4.1절)과 무리가 겹치지 않는다. 위 4번으로 끼운 선행은 예외다(감사의 neededEarly). 아래 표는 이것을 계산으로 확인했다.
7. 무료 특성 열은 3절 결과다. 데이터에 적지 않는다.

### 6.2 아군 38명 (주요 18 + 기타 20)

| 장수 (id) | 병종 | 무료 | 고유 후보 = `Learn` | NPC 계획 `Traits` (레벨 이름) | `TraitAt` | 비고 |
|---|---|---|---|---|---|---|
| 유비 (liubei) | 근위병 | 대비 | 인덕(virtue) · 독려(exhort) · 패기(ambition) · 용인술(benevolence) | 1 인덕(virtue) · 16 독려(exhort) · 31 패기(ambition) · 46 부관임명(deputy_appoint) · 61 용인술(benevolence) | — | 대표 인덕(굵게). 용인술 선행 부관임명을 계획에 더함 |
| 간옹 (jianyong) | 연노병 | 조준 | 약화(weaken) · 보조칸 추가(extra_sub_slot) · 보급(supply) · 구휼(relief) | 1 약화(weaken) · 16 보조칸 추가(extra_sub_slot) · 31 보급(supply) · 46 구휼(relief) | — |  |
| 손건 (sunqian) | 종횡가 | 화계 | 강론(lecture) · 침식(erosion) · 귀모(cunning) · 약화 연장(status_double) | 1 강론(lecture) · 16 침식(erosion) · 31 귀모(cunning) · 46 약화 연장(status_double) | — |  |
| 미축 (mizhu) | 상서 | 화계 | 물심양면(generosity) · 보급(supply) · 화덕성군(fire_star) · 격려(encourage) | 1 물심양면(generosity) · 16 보급(supply) · 31 화덕성군(fire_star) · 46 격려(encourage) | — |  |
| 미방 (mifang) | 근위병 | 대비 | 호운(fortune) · 응급치료(first_aid) · 회춘(rejuvenate) · 재기(comeback) | 1 호운(fortune) · 16 응급치료(first_aid) · 31 회춘(rejuvenate) · 46 재기(comeback) | — |  |
| 관우 (guanyu) | 친위대 | 공격명중률증가 | 기습(charge_aim) · 위압(intimidate) · 격파(crush) · 속공(swiftness) | 1 기습(charge_aim) · 16 위압(intimidate) · 31 격파(crush) · 46 속공(swiftness) | — | 대표 기습(표 2번째) 앞으로 |
| 장비 (zhangfei) | 친위대 | 공격명중률증가 | 무쌍술(sweep_art) · 일당백(hundred_foes) · 투지(fighting_spirit) · 공격력 저하(spell_lower_attack) | 1 무쌍술(sweep_art) · 16 일당백(hundred_foes) · 31 투지(fighting_spirit) · 46 공격력 저하(spell_lower_attack) | — |  |
| 조운 (zhaoyun) | 친위대 | 공격명중률증가 | 전지형보조(terrain_footing) · 일신시담(daring) · 간파(insight) · 돌파(breakthrough) · 다재다능(versatile) | 1 전지형보조(terrain_footing) · 16 일신시담(daring) · 31 간파(insight) · 46 돌파(breakthrough) | — | 다재다능은 청홍검용 장비 조건 특성(네 자리 밖) |
| 마초 (machao) | 친위대 | 공격명중률증가 | 추행진(forced_march) · 언월진(crescent_formation) · 일기당천(lone_warrior) · 보복(reprisal) | 1 추행진(forced_march) · 16 언월진(crescent_formation) · 31 일기당천(lone_warrior) · 46 보복(reprisal) | — | 적 주요와 겸임 |
| 황충 (huangzhong) | 노기병 | 공격명중률증가 | 원거리 위력(range_power) · 고지사격(highland_shot) · 난사(volley) · 추살(pursuit) | 1 원거리 위력(range_power) · 16 고지사격(highland_shot) · 31 난사(volley) · 46 추살(pursuit) | — | 적 주요와 겸임 |
| 위연 (weiyan) | 친위대 | 공격명중률증가 | 보법(footwork) · 일기당천(lone_warrior) · 안하무인(arrogance) · 공격력 저하(spell_lower_attack) | 1 보법(footwork) · 16 일기당천(lone_warrior) · 31 안하무인(arrogance) · 46 공격력 저하(spell_lower_attack) | — | 권성 전환은 보류(친위대 유지) |
| 고순 (gaoshun) | 장창병 ← 전차대 | 대비 | 돌파(breakthrough) · 방어력 저하(spell_lower_defense) · 관통(armor_pierce) · 침착(composure) | 1 돌파(breakthrough) · 16 방어력 저하(spell_lower_defense) · 31 관통(armor_pierce) · 46 침착(composure) | — | 전차대→장창병, 적 주요와 겸임(gaoshun_lu 동일) |
| 관평 (guanping) | 노기병 | 공격명중률증가 | 순발력 저하(spell_lower_agility) · 약점공략(weak_point) · 횡격(side_strike) · 행군(march) | 1 순발력 저하(spell_lower_agility) · 16 약점공략(weak_point) · 31 횡격(side_strike) · 46 행군(march) | — |  |
| 주창 (zhoucang) | 의적 | 탈취 | 속공(swiftness) · 수영(swim) · 수계(water) · 기합(spirit_prep) | 1 속공(swiftness) · 16 수영(swim) · 31 수계(water) · 46 기합(spirit_prep) | — | 대표 속공(표 2번째) 앞으로 |
| 제갈량 (zhugeliang) | 군사 | 화계 | 팔진도(eight_formation) · 책략모방(spell_mimic) · 화공(firecraft) · 박학(erudition) | 1 팔진도(eight_formation) · 16 책략모방(spell_mimic) · 31 화공(firecraft) · 46 박학(erudition) | — |  |
| 방통 (pangtong) | 군사 | 화계 | 연환(chain) · 집요(tenacity) · 이동속도 저하(spell_slowness) · 격파(crush) | 1 연환(chain) · 16 집요(tenacity) · 31 이동속도 저하(spell_slowness) · 46 격파(crush) | — |  |
| 법정 (fazheng) | 군사 | 화계 | 지계(earth) · 지리활용(terrain_use) · 지공(earthcraft) · 보복(reprisal) | 1 지계(earth) · 16 지리활용(terrain_use) · 31 지공(earthcraft) · 46 보복(reprisal) | — |  |
| 오의 (wuyi) | 발석거 | 조준 | 투석(stone_mark) · 이동속도 저하(spell_slowness) · 원거리 위력(range_power) · 지형정비(terrain_mend) | 1 투석(stone_mark) · 16 이동속도 저하(spell_slowness) · 31 원거리 위력(range_power) · 46 지형정비(terrain_mend) | — | 겸임: 적일 때 투석 먼저 |
| 진도 (chendao) | 근위병 | 대비 | 침착(composure) · 결사(do_or_die) · 호운(fortune) · 보복(reprisal) | 1 침착(composure) · 16 결사(do_or_die) · 31 호운(fortune) · 46 보복(reprisal) | — |  |
| 곽준 (huojun) | 근위병 | 대비 | 방진(iron_lock) · 수성(castle_mind) · 진지고수(hold_ground) · 책략방어(adaptable) | 1 방진(iron_lock) · 16 수성(castle_mind) · 31 진지고수(hold_ground) · 46 책략방어(adaptable) | — |  |
| 왕보 (wangbao) | 근위병 | 대비 | 독려(exhort) · 강화 연장(lasting_buffs) · 강론(lecture) · 장사진(even_hand) | 1 독려(exhort) · 16 강화 연장(lasting_buffs) · 31 강론(lecture) · 46 장사진(even_hand) | — | 감화 자리 → 강화 연장(D-209) |
| 이적 (yiji) | 근위병 | 대비 | 수계(water) · 확산(spread) · 방어력 저하(spell_lower_defense) · 침식(erosion) | 1 수계(water) · 16 확산(spread) · 31 방어력 저하(spell_lower_defense) · 46 침식(erosion) | — |  |
| 마량 (maliang) | 상서 | 화계 | 수계(water) · 금쇄진(cheer) · 확산(spread) · 강화 연장(lasting_buffs) | 1 수계(water) · 16 금쇄진(cheer) · 31 확산(spread) · 46 강화 연장(lasting_buffs) | — |  |
| 마속 (masu) | 종횡가 | 화계 | 백출(half_cost) · 지계(earth) · 귀모(cunning) · 집요(tenacity) | 1 백출(half_cost) · 16 지계(earth) · 31 귀모(cunning) · 46 집요(tenacity) | — |  |
| 장완 (jiangwan) | 상서 | 화계 | 감군(guard_commission) · 수계(water) · 보급(supply) · 수공(flood) | 1 감군(guard_commission) · 16 수계(water) · 31 보급(supply) · 46 수공(flood) | — |  |
| 비위 (feiyi) | 상서 | 화계 | 장사진(even_hand) · 강론(lecture) · 금쇄진(cheer) · 강화 연장(lasting_buffs) | 1 장사진(even_hand) · 16 강론(lecture) · 31 금쇄진(cheer) · 46 강화 연장(lasting_buffs) | — | 감화 자리 → 강화 연장(D-209) |
| 서서 (xushu) | 군사 | 화계 | 파진(break_formation) · 문무겸비(civil_martial) · 침착(composure) · 수성(castle_mind) | 1 파진(break_formation) · 16 문무겸비(civil_martial) · 31 침착(composure) · 46 수성(castle_mind) | — | xushu_youth·xushu_guest 동일 |
| 번궁 (fangong) | 권성 | 기합 | 격파(crush) · 책략회피(magic_ward) · 화공(firecraft) · 확산(spread) | 1 격파(crush) · 16 책략회피(magic_ward) · 31 화계(fire) · 46 화공(firecraft) · 61 확산(spread) | — | 화공 선행 화계를 계획에 더함 |
| 진진 (chenzhen) | 연노병 | 조준 | 대기병(anti_cavalry) · 속공(swiftness) · 경계(guard_prep) · 추살(pursuit) | 1 대기병(anti_cavalry) · 16 속공(swiftness) · 31 경계(guard_prep) · 46 추살(pursuit) | — |  |
| 왕평 (wangping) | 연노병 | 조준 | 침착(composure) · 경계(guard_prep) · 진지고수(hold_ground) · 방진(iron_lock) | 1 침착(composure) · 16 경계(guard_prep) · 31 진지고수(hold_ground) · 46 방진(iron_lock) | — | 겸임: 적일 때 침착 먼저 |
| 엄안 (yanyan) | 연노병 | 조준 | 난전(ambush_crit) · 험지이동(rough_terrain) · 진지고수(hold_ground) · 원거리 위력(range_power) | 1 난전(ambush_crit) · 16 험지이동(rough_terrain) · 31 진지고수(hold_ground) · 46 원거리 위력(range_power) | — |  |
| 유벽 (liupi) | 의적 | 탈취 | 결사(do_or_die) · 보복(reprisal) · 회춘(rejuvenate) · 투지(fighting_spirit) | 1 결사(do_or_die) · 16 보복(reprisal) · 31 회춘(rejuvenate) · 46 투지(fighting_spirit) | — |  |
| 마대 (madai) | 궁기병 | 공격명중률증가 | 추살(pursuit) · 급소(vital_strike) · 격파(crush) · 사기 저하(spell_lower_morale) | 1 추살(pursuit) · 16 급소(vital_strike) · 31 격파(crush) · 46 사기 저하(spell_lower_morale) | — | 겸임 |
| 오란 (wulan) | 장창병 ← 전차대 | 대비 | 기합(spirit_prep) · 결사(do_or_die) · 관통(armor_pierce) · 보복(reprisal) | 1 기합(spirit_prep) · 16 결사(do_or_die) · 31 관통(armor_pierce) · 46 보복(reprisal) | — | 전차대→장창병, 겸임 |
| 뇌동 (leitong) | 친위대 | 공격명중률증가 | 일기당천(lone_warrior) · 결사(do_or_die) · 난전(ambush_crit) · 추살(pursuit) | 1 일기당천(lone_warrior) · 16 결사(do_or_die) · 31 난전(ambush_crit) · 46 추살(pursuit) | — | 겸임 |
| 이엄 (liyan) | 근위병 | 대비 | 약점공략(weak_point) · 격파(crush) · 급소(vital_strike) · 방어력 저하(spell_lower_defense) | 1 약점공략(weak_point) · 16 격파(crush) · 31 급소(vital_strike) · 46 방어력 저하(spell_lower_defense) | — |  |
| 관흥 (guanxing) | 친위대 | 공격명중률증가 | 추살(pursuit) · 행군(march) · 격파(crush) · 속공(swiftness) | 1 추살(pursuit) · 16 행군(march) · 31 격파(crush) · 46 속공(swiftness) | — |  |
| 장포 (zhangbao_shu) | 친위대 | 공격명중률증가 | 공격력 저하(spell_lower_attack) · 기합(spirit_prep) · 보복(reprisal) · 일당백(hundred_foes) | 1 공격력 저하(spell_lower_attack) · 16 기합(spirit_prep) · 31 보복(reprisal) · 46 일당백(hundred_foes) | — |  |

- 직접 육성 38명 대조: 데이터의 `Playable` 41명 = 위 38명 + 번아(이야기 전용) + 맹달·장임(동맹, 6.3절). 이름·id가 모두 데이터에 있다.
- 위연의 병종은 친위대 그대로다(권성 전환 보류, D-206).
- 번궁은 Learn에 화계를 적지 않는다(무도가 풀에 있다). 계획에만 끼운다.
- 왕보·비위 넷째 자리 감화 → 강화 연장(D-209).
- 번아(fanya): 배정표 밖. 현행 침술·의술 유지(6.7절).

### 6.3 가상 경로 동맹군, 적 주요 27명, 기타 적 개별 6명, 동맹·제3군 4명

| 장수 (id) | 병종 | 무료 | 고유 후보 = `Learn` | NPC 계획 `Traits` (레벨 이름) | `TraitAt` | 비고 |
|---|---|---|---|---|---|---|
| 맹달 (mengda) | 장창병 ← 전차대 | 대비 | 방어력 저하(spell_lower_defense) · 변절(defect) · 반전(reversal) · 약화 연장(status_double) | 1 방어력 저하(spell_lower_defense) · 16 변절(defect) · 31 반전(reversal) · 46 약화 연장(status_double) | — | 동맹(직접 육성 밖). 전차대→장창병 |
| 장임 (zhangren) | 노기병 | 공격명중률증가 | 낙봉(fallen_phoenix) · 정신력 저하(spell_lower_mind) · 원거리 위력(range_power) · 난전(ambush_crit) | 1 낙봉(fallen_phoenix) · 16 정신력 저하(spell_lower_mind) · 31 원거리 위력(range_power) · 46 난전(ambush_crit) | — | 동맹(적일 때도 같은 넷), 적 주요와 겸임 |
| 여포 (lubu) | 친위대 | 공격명중률증가 | 기사(horse_archery) · 비장(flying_general) · 일당백(hundred_foes) · 무쌍술(sweep_art) | 1 기사(horse_archery) · 16 비장(flying_general) · 31 일당백(hundred_foes) · 46 무쌍술(sweep_art) | — |  |
| 화웅 (huaxiong) | 친위대 | 공격명중률증가 | 일기당천(lone_warrior) · 개전(opening) · 기합(spirit_prep) · 사기 저하(spell_lower_morale) | 1 일기당천(lone_warrior) · 16 개전(opening) · 31 기합(spirit_prep) · 46 사기 저하(spell_lower_morale) | — |  |
| 원소 (yuanshao) | 친위대 | 공격명중률증가 | 명가(noble_house) · 밀집대형(formation_guard) · 금쇄진(cheer) · 강화 연장(lasting_buffs) | 1 명가(noble_house) · 16 밀집대형(formation_guard) · 31 금쇄진(cheer) · 46 강화 연장(lasting_buffs) | — |  |
| 국의 (quyi) | 연노병 | 조준 | 대기병(anti_cavalry) · 협동(assist) · 밀집사격(dense_fire) · 방진(iron_lock) | 1 대기병(anti_cavalry) · 16 협동(assist) · 31 밀집사격(dense_fire) · 46 방진(iron_lock) | — |  |
| 조조 (caocao) | 친위대 | 공격명중률증가 | 문무겸비(civil_martial) · 패기(ambition) · 간파(insight) · 혼란(stratagem) · 다재다능(versatile) | 1 문무겸비(civil_martial) · 16 패기(ambition) · 31 간파(insight) · 46 혼란(stratagem) · 61 대혼란(stratagem_2) | 다재다능(versatile) 1 | 대혼란=혼란 2단계(61), 다재다능은 의천검 장비 조건 |
| 악진 (yuejin) | 장창병 ← 전차대 | 대비 | 기합(spirit_prep) · 방어력 저하(spell_lower_defense) · 일당백(hundred_foes) · 관통(armor_pierce) | 1 기합(spirit_prep) · 16 방어력 저하(spell_lower_defense) · 31 일당백(hundred_foes) · 46 관통(armor_pierce) | — | 전차대→장창병 |
| 우금 (yujin) | 근위병 | 대비 | 엄명(strict_order) · 금쇄진(cheer) · 경계(guard_prep) · 진지고수(hold_ground) | 1 엄명(strict_order) · 16 금쇄진(cheer) · 31 경계(guard_prep) · 46 진지고수(hold_ground) | — |  |
| 방덕 (pangde) | 궁기병 | 공격명중률증가 | 범위사격(range_shot) · 결사(do_or_die) · 원거리 위력(range_power) · 보복(reprisal) | 1 범위사격(range_shot) · 16 결사(do_or_die) · 31 원거리 위력(range_power) · 46 보복(reprisal) | — |  |
| 안량 (yanliang) | 친위대 | 공격명중률증가 | 개전(opening) · 관통(armor_pierce) · 돌파(breakthrough) · 결사(do_or_die) | 1 개전(opening) · 16 관통(armor_pierce) · 31 돌파(breakthrough) · 46 결사(do_or_die) | — |  |
| 문추 (wenchou) | 친위대 | 공격명중률증가 | 추살(pursuit) · 돌격(charge) · 일기당천(lone_warrior) · 격파(crush) | 1 추살(pursuit) · 16 돌격(charge) · 31 일기당천(lone_warrior) · 46 격파(crush) | — |  |
| 장료 (zhangliao) | 친위대 | 공격명중률증가 | 기습(charge_aim) · 료래(liaolai) · 사기 증가(morale_increase) · 추살(pursuit) | 1 기습(charge_aim) · 16 료래(liaolai) · 31 사기 증가(morale_increase) · 46 추살(pursuit) | — |  |
| 조인 (caoren) | 근위병 | 대비 | 수성(castle_mind) · 방진(iron_lock) · 결사(do_or_die) · 진지고수(hold_ground) | 1 수성(castle_mind) · 16 방진(iron_lock) · 31 결사(do_or_die) · 46 진지고수(hold_ground) | — |  |
| 장합 (zhanghe) | 궁기병 | 공격명중률증가 | 범위사격(range_shot) · 지리활용(terrain_use) · 낙봉(fallen_phoenix) · 교화(ethical_renewal) | 1 범위사격(range_shot) · 16 지리활용(terrain_use) · 31 낙봉(fallen_phoenix) · 46 교화(ethical_renewal) | — |  |
| 하후돈 (xiahoudun) | 친위대 | 공격명중률증가 | 결사(do_or_die) · 전의(battle_will) · 보복(reprisal) · 돌격(charge) | 1 결사(do_or_die) · 16 전의(battle_will) · 31 보복(reprisal) · 46 돌격(charge) | — |  |
| 하후연 (xiahouyuan) | 노기병 | 공격명중률증가 | 개전(opening) · 저지(suppressing_shot_xhy) · 기동전(mobile_tactics) · 행군(march) | 1 개전(opening) · 16 저지(suppressing_shot_xhy) · 31 기동전(mobile_tactics) · 46 행군(march) | — | 속공은 노기병 계획(50) |
| 허저 (xuchu) | 의적 | 탈취 | 심공(drain) · 호위(bodyguard) · 철갑(iron_armor) · 호운(fortune) | 1 심공(drain) · 16 호위(bodyguard) · 31 철갑(iron_armor) · 46 호운(fortune) | — | 1·16·31·46 |
| 서황 (xuhuang) | 장창병 ← 전차대 | 대비 | 침착(composure) · 돌파(breakthrough) · 위압(intimidate) · 언월진(crescent_formation) | 1 침착(composure) · 16 돌파(breakthrough) · 31 위압(intimidate) · 46 언월진(crescent_formation) | 철갑(iron_armor) 20 | 전차대→장창병, 철갑은 병종(중보병) 몫을 TraitAt 20 |
| 가후 (jiaxu) | 종횡가 | 화계 | 수성(castle_mind) · 간파(insight) · 집요(tenacity) · 귀모(cunning) | 1 수성(castle_mind) · 16 간파(insight) · 31 집요(tenacity) · 46 귀모(cunning) | — |  |
| 사마의 (simayi) | 군사 | 화계 | 추행진(forced_march) · 심모(deep_scheme) · 귀모(cunning) · 방진(iron_lock) | 1 추행진(forced_march) · 16 심모(deep_scheme) · 31 귀모(cunning) · 46 방진(iron_lock) | — |  |
| 손권 (sunquan) | 근위병 | 대비 | 독려(exhort) · 장사진(even_hand) · 호운(fortune) · 패기(ambition) | 1 독려(exhort) · 16 장사진(even_hand) · 31 호운(fortune) · 46 패기(ambition) | — |  |
| 감녕 (ganning) | 수군 | 수영 | 기습(charge_aim) · 금강(diamond) · 전지형보조(terrain_footing) · 격파(crush) | 1 기습(charge_aim) · 16 금강(diamond) · 31 전지형보조(terrain_footing) · 46 격파(crush) | — |  |
| 여몽 (lumeng) | 도독 | 수계 | 문무겸비(civil_martial) · 심공(drain) · 수공(flood) · 격파(crush) | 1 문무겸비(civil_martial) · 16 심공(drain) · 31 수공(flood) · 46 격파(crush) | — |  |
| 육손 (luxun) | 도독 | 수계 | 지구전(still_recovery) · 교화(ethical_renewal) · 명가(noble_house) · 화공(firecraft) | 1 지구전(still_recovery) · 16 교화(ethical_renewal) · 31 명가(noble_house) · 46 화공(firecraft) | — |  |
| 조성 (caoxing) | 노기병 | 공격명중률증가 | 저격(snipe_prep) · 백발백중(sure_shot) | 1 저격(snipe_prep) · 16 백발백중(sure_shot) | — |  |
| 조홍 (caohong) | 근위병 | 대비 | 보급(supply) · 물심양면(generosity) | 1 보급(supply) · 16 물심양면(generosity) | — |  |
| 순유 (xunyou) | 군사 | 화계 | 수계(water) · 수공(flood) · 귀모(cunning) · 백출(half_cost) | 1 수계(water) · 16 수공(flood) · 31 귀모(cunning) · 46 백출(half_cost) | 백출(half_cost) 40 | 백출 40레벨 |
| 유엽 (liuye) | 발석거 | 조준 | 투석(stone_mark) | 1 투석(stone_mark) | — | PlanSkip [range_shot_2] (D-213) |
| 진교 (chenjiao) | 종횡가 | 화계 | 독려(exhort) · 집요(tenacity) | 1 독려(exhort) · 16 집요(tenacity) | — |  |
| 우번 (yufan) | 군사 | 화계 | 귀모(cunning) · 집요(tenacity) | 1 귀모(cunning) · 16 집요(tenacity) | — |  |
| 손견 (sunjian) | 친위대 | 공격명중률증가 | 기합(spirit_prep) · 위압(intimidate) · 결사(do_or_die) · 일당백(hundred_foes) | 1 기합(spirit_prep) · 16 위압(intimidate) · 31 결사(do_or_die) · 46 일당백(hundred_foes) | — |  |
| 순욱 (xunyu) | 상서 | 화계 | 강론(lecture) · 장사진(even_hand) · 방진(iron_lock) · 금쇄진(cheer) | 1 강론(lecture) · 16 장사진(even_hand) · 31 방진(iron_lock) · 46 금쇄진(cheer) | — |  |
| 곽가 (guojia) | 종횡가 | 화계 | 혼란(stratagem) · 논변(confusion_debate) · 집요(tenacity) · 귀모(cunning) | 1 혼란(stratagem) · 16 논변(confusion_debate) · 31 집요(tenacity) · 46 귀모(cunning) | — |  |
| 주유 (zhouyu) | 도독 | 수계 | 화신(fire_god) · 백출(half_cost) · 파진(break_formation) · 학익진(mind_aura) | 1 화계(fire) · 16 화신(fire_god) · 31 백출(half_cost) · 46 파진(break_formation) · 61 학익진(mind_aura) | 파진(break_formation) 24, 학익진(mind_aura) 27 | 화신 선행 화계를 계획 앞에 더함, TraitAt 현행 유지 |

- 고순·황충·마초·장임은 아군 표와 같은 넷이다(배정 초안 "양쪽에 드는 장수는 같은 네 자리"). 6.2절 행을 쓴다.
- 허저: 1·16·31·46 = 심공·호위·철갑·호운. 18장 서주성(36레벨)에서 철갑까지, 연의 26장 장판파(50레벨)부터 호운, 가상은 42장 영천(80레벨)에서 처음 호운(가상 27장 양양 42레벨은 셋). 스테이지 레벨표로 확인했다(14절 부록 A).
- 조조: 1 문무겸비·16 패기·31 간파·46 혼란·61 대혼란, TraitAt 다재다능 1(의천검). 연의 36장 한수 78레벨·가상 42장 영천 80레벨에서 대혼란, 연의 27장 적벽 59레벨은 혼란까지.
- 순유: 가상 25장 45레벨·27장 42레벨에서 백출(TraitAt 40)까지 넷.
- 유엽: 계획 투석 하나 + `PlanSkip` [range_shot_2](D-213). 발석거 계획에서 범위사격 강화만 빠진다. 비책·귀모는 주지 않는다.
- 원소: 계교 23레벨에서 명가·밀집대형. 국의: 계교 19레벨에서 대기병·협동. 손견: 영천 6·사수관 8레벨에서 기합. 순욱·곽가: 소패 29레벨에서 둘째까지(강론·장사진 / 혼란·논변). 모두 레벨표와 맞는다.
- 주유: 계획 = 화계(끼움)·화신·백출·파진·학익진, TraitAt 파진 24·학익진 27. 적벽 48·양양 44·강릉 58레벨에서 다섯 모두.
- 진교의 정신부 부동 효과 검토, 우번의 심모 제외는 배정 초안대로다(진교에게 정신부를 입히지 않는다).

### 6.4 기타 적 87명 (D-211)

76명은 아래 표, 11명(조성·조홍·순유·유엽·진교·우번·오의·왕평·오란·뇌동·마대)은 개별·겸임 표가 우선한다. 1레벨 = 등장순 검토표의 우선 추천, 16레벨 = 역할 표 후보(같으면 하나).

| 장수 (id) | 병종 | 우선 추천 → 계획 1레벨 | 역할 후보 → 계획 16레벨 | NPC 계획 `Traits` (`Learn`은 끼운 선행을 뺀 같은 목록) |
|---|---|---|---|---|
| 등무 (dengmao) | 의적 | 난전(ambush_crit) | 결사(do_or_die) | 1 난전(ambush_crit) · 16 결사(do_or_die) |
| 정원지 (chengyuanzhi) | 의적 | 진지고수(hold_ground) | 결사(do_or_die) | 1 진지고수(hold_ground) · 16 결사(do_or_die) |
| 파재 (bocai) | 근위병 | 결사(do_or_die) | (같음) | 1 결사(do_or_die) |
| 장보 (zhangbao) | 선술사 | 집요(tenacity) | (같음) | 1 집요(tenacity) |
| 장량 (zhangliang) | 선술사 | 집요(tenacity) | (같음) | 1 집요(tenacity) |
| 황건 두목 (turban_chief) | 의적 | 방어력 저하(spell_lower_defense) | 결사(do_or_die) | 1 방어력 저하(spell_lower_defense) · 16 결사(do_or_die) |
| 장순 (zhangchun) | 친위대 | 추살(pursuit) | (같음) | 1 추살(pursuit) |
| 이숙 (lisu) | 친위대 | 돌격(charge) | 허점(exposed_gap) | 1 돌격(charge) · 16 허점(exposed_gap) |
| 조잠 (caocen) | 친위대 | 기합(spirit_prep) | 개전(opening) | 1 기합(spirit_prep) · 16 개전(opening) |
| 이각 (lijue) | 근위병 | 위압(intimidate) | 수성(castle_mind) | 1 위압(intimidate) · 16 수성(castle_mind) |
| 이유 (liru) | 군사 | 혼란(stratagem) | 집요(tenacity) | 1 혼란(stratagem) · 16 집요(tenacity) |
| 서영 (xurong) | 근위병 | 난전(ambush_crit) | (같음) | 1 난전(ambush_crit) |
| 순우경 (chunyuqiong) | 근위병 | 보급(supply) | 수성(castle_mind) | 1 보급(supply) · 16 수성(castle_mind) |
| 고람 (gaolan) | 연노병 | 협동(assist) | 순발력 저하(spell_lower_agility) | 1 협동(assist) · 16 순발력 저하(spell_lower_agility) |
| 봉기 (fengji) | 종횡가 | 집요(tenacity) | 금쇄진(cheer) | 1 집요(tenacity) · 16 금쇄진(cheer) |
| 전풍 (tianfeng) | 군사 | 간파(insight) | 금쇄진(cheer) | 1 간파(insight) · 16 금쇄진(cheer) |
| 관해 (guanhai) | 의적 | 결사(do_or_die) | (같음) | 1 결사(do_or_die) |
| 장패 (zangba) | 의적 | 장풍(palm_wind) | 난전(ambush_crit) | 1 장풍(palm_wind) · 16 난전(ambush_crit) |
| 손관 (sunguan) | 의적 | 난전(ambush_crit) | (같음) | 1 난전(ambush_crit) |
| 기령 (jiling) | 친위대 | 기합(spirit_prep) | (같음) | 1 기합(spirit_prep) |
| 후성 (houcheng) | 친위대 | 개전(opening) | (같음) | 1 개전(opening) |
| 송헌 (songxian) | 친위대 | 추살(pursuit) | (같음) | 1 추살(pursuit) |
| 진궁 (chengong) | 군사 | 혼란(stratagem) | 집요(tenacity) | 1 혼란(stratagem) · 16 집요(tenacity) |
| 위속 (weixu) | 친위대 | 결사(do_or_die) | 방진(iron_lock) | 1 결사(do_or_die) · 16 방진(iron_lock) |
| 조표 (caobao) | 근위병 | 전가(shift_blame) | 방진(iron_lock) | 1 전가(shift_blame) · 16 방진(iron_lock) |
| 허사 (xusi) | 권성 | 화공(firecraft) | 난전(ambush_crit) | 1 화계(fire) · 16 화공(firecraft) · 31 난전(ambush_crit) |
| 원술 (yuanshu) | 근위병 | 탈취(plunder) | 금쇄진(cheer) | 1 탈취(plunder) · 16 금쇄진(cheer) |
| 뇌박 (leibo) | 의적 | 방어력 저하(spell_lower_defense) | 난전(ambush_crit) | 1 방어력 저하(spell_lower_defense) · 16 난전(ambush_crit) |
| 진란 (chenlan) | 의적 | 난전(ambush_crit) | (같음) | 1 난전(ambush_crit) |
| 차주 (chezhou) | 근위병 | 수성(castle_mind) | (같음) | 1 수성(castle_mind) |
| 이전 (lidian) | 연노병 | 침착(composure) | 순발력 저하(spell_lower_agility) | 1 침착(composure) · 16 순발력 저하(spell_lower_agility) |
| 곽도 (guotu) | 종횡가 | 전가(shift_blame) | 금쇄진(cheer) | 1 전가(shift_blame) · 16 금쇄진(cheer) |
| 채양 (caiyang) | 친위대 | 기합(spirit_prep) | (같음) | 1 기합(spirit_prep) |
| 장무 (zhangwu) | 친위대 | 돌파(breakthrough) | 기합(spirit_prep) | 1 돌파(breakthrough) · 16 기합(spirit_prep) |
| 진손 (chensun) | 연노병 | 호운(fortune) | 추살(pursuit) | 1 호운(fortune) · 16 추살(pursuit) |
| 조순 (caochun) | 친위대 | 돌격(charge) | 돌파(breakthrough) | 1 돌격(charge) · 16 돌파(breakthrough) |
| 하후은 (xiahouen) | 친위대 | 경계(guard_prep) | 개전(opening) | 1 경계(guard_prep) · 16 개전(opening) |
| 정욱 (chengyu) | 종횡가 | 독공(venom) | 집요(tenacity) | 1 독공(venom) · 16 집요(tenacity) |
| 한호 (hanhao) | 중보병 | 침착(composure) | 수성(castle_mind) | 1 침착(composure) · 16 수성(castle_mind) |
| 조휴 (caoxiu) | 궁기병 | 범위사격(range_shot) | 추살(pursuit) | 1 범위사격(range_shot) · 16 추살(pursuit) |
| 주령 (zhuling) | 궁기병 | 백발백중(sure_shot) | 순발력 저하(spell_lower_agility) | 1 백발백중(sure_shot) · 16 순발력 저하(spell_lower_agility) |
| 문빙 (wenpin) | 친위대 | 방진(iron_lock) | (같음) | 1 방진(iron_lock) |
| 장윤 (zhangyun) | 근위병 | 수영(swim) | (같음) | 1 수영(swim) |
| 채모 (caimao) | 근위병 | 수영(swim) | (같음) | 1 수영(swim) |
| 채중 (caizhong) | 연노병 | 수영(swim) | (같음) | 1 수영(swim) |
| 채화 (caihe) | 근위병 | 방진(iron_lock) | (같음) | 1 방진(iron_lock) |
| 금선 (jinxuan) | 근위병 | 금쇄진(cheer) | (같음) | 1 금쇄진(cheer) |
| 유도 (liudu) | 종횡가 | 금쇄진(cheer) | (같음) | 1 금쇄진(cheer) |
| 형도영 (xingdaorong) | 중보병 | 기합(spirit_prep) | (같음) | 1 기합(spirit_prep) |
| 조범 (zhaofan) | 종횡가 | 집요(tenacity) | 금쇄진(cheer) | 1 집요(tenacity) · 16 금쇄진(cheer) |
| 진응 (chenying) | 궁기병 | 난전(ambush_crit) | 추살(pursuit) | 1 난전(ambush_crit) · 16 추살(pursuit) |
| 한현 (hanxuan) | 근위병 | 탈취(plunder) | 금쇄진(cheer) | 1 탈취(plunder) · 16 금쇄진(cheer) |
| 괴기 (kuaiqi) | 군사 | 집요(tenacity) | (같음) | 1 집요(tenacity) |
| 신탐 (shentan) | 근위병 | 경계(guard_prep) | 방진(iron_lock) | 1 경계(guard_prep) · 16 방진(iron_lock) |
| 하후상 (xiahoushang) | 연노병 | 침착(composure) | 순발력 저하(spell_lower_agility) | 1 침착(composure) · 16 순발력 저하(spell_lower_agility) |
| 유순 (liuxun) | 근위병 | 수성(castle_mind) | (같음) | 1 수성(castle_mind) |
| 곽회 (guohuai) | 근위병 | 수성(castle_mind) | (같음) | 1 수성(castle_mind) |
| 만총 (manchong) | 군사 | 수성(castle_mind) | (같음) | 1 수성(castle_mind) |
| 서성 (xusheng) | 장창병 | 방진(iron_lock) | 수성(castle_mind) | 1 방진(iron_lock) · 16 수성(castle_mind) |
| 반장 (panzhang) | 수군 | 추살(pursuit) | (같음) | 1 추살(pursuit) |
| 마충 (mazhong) | 연노병 | 대기병(anti_cavalry) | 추살(pursuit) | 1 대기병(anti_cavalry) · 16 추살(pursuit) |
| 이이 (liyi) | 친위대 | 개전(opening) | (같음) | 1 개전(opening) |
| 사정 (xieqing) | 근위병 | 결사(do_or_die) | 방진(iron_lock) | 1 결사(do_or_die) · 16 방진(iron_lock) |
| 손환 (sunhuan) | 근위병 | 방진(iron_lock) | 수성(castle_mind) | 1 방진(iron_lock) · 16 수성(castle_mind) |
| 여범 (lufan) | 연노병 | 문무겸비(civil_martial) | 수영(swim) | 1 문무겸비(civil_martial) · 16 수영(swim) |
| 주태 (zhoutai) | 근위병 | 결사(do_or_die) | 방진(iron_lock) | 1 결사(do_or_die) · 16 방진(iron_lock) |
| 주연 (zhuran) | 도독 | 화공(firecraft) | 귀모(cunning) | 1 화계(fire) · 16 화공(firecraft) · 31 귀모(cunning) |
| 제갈근 (zhugejin) | 종횡가 | 간파(insight) | 귀모(cunning) | 1 간파(insight) · 16 귀모(cunning) |
| 장소 (zhangzhao) | 상서 | 엄명(strict_order) | 금쇄진(cheer) | 1 엄명(strict_order) · 16 금쇄진(cheer) |
| 고옹 (guyong) | 상서 | 수성(castle_mind) | (같음) | 1 수성(castle_mind) |
| 한당 (handang) | 연노병 | 범위사격(range_shot) | 수영(swim) | 1 범위사격(range_shot) · 16 수영(swim) |
| 능통 (lingtong) | 친위대 | 기합(spirit_prep) | (같음) | 1 기합(spirit_prep) |
| 주환 (zhuhuan) | 친위대 | 돌파(breakthrough) | 기합(spirit_prep) | 1 돌파(breakthrough) · 16 기합(spirit_prep) |
| 전종 (quanzong) | 장창병 | 응징(retaliate) | 방진(iron_lock) | 1 응징(retaliate) · 16 방진(iron_lock) |
| 조비 (caopi) | 근위병 | 패기(ambition) | 금쇄진(cheer) | 1 패기(ambition) · 16 금쇄진(cheer) |
| 이통 (litong) | 근위병 | 추살(pursuit) | 방진(iron_lock) | 1 추살(pursuit) · 16 방진(iron_lock) |

### 6.5 같은 인물의 다른 자료

| 자료 (id) | 따르는 자료 | 병종 |
|---|---|---|
| 고순 (gaoshun_lu) | gaoshun | 장창병 ← 전차대 |
| 청년 (xushu_youth) | xushu | 군사 |
| 서서 (xushu_guest) | xushu | 군사 |
| ??? (caihe_masked) | caihe | 근위병 |
| ??? (caizhong_masked) | caizhong | 연노병 |
| 문빙 (wenpin_foot) | wenpin | 중보병 |

같은 Traits·Learn·TraitAt를 쓴다.

### 6.6 배정표 밖 장수 (D-212)

데이터에 있지만 위 표 어디에도 없는 47명(노식·황보숭·주준·공손찬·정보·황개·도겸·공융·노숙·태사자·유표·괴월·조창·마등·관구의·사마가·반준·사인·학보·습굉·후음·조진·전예·저수·뇌정·조루·고패·양회·유장·유기·향랑·교모·한복·공주·전해·조무·추정·하진·심배·장각·목순·방열·제갈현·번아·마충(machong_wu)·괴기(kuaiji)·허탐 등)은 현행 목록을 유지하고 다음만 한다.

1. 12절 표의 삭제·통합 id를 바꾼다(계획 열).
2. 새 계열 풀·계획과 무리가 겹치는 항목을 뺀다.
3. Learn은 Traits 가운데 학습 가능(Cost > 0)하고 계열 풀 밖인 것을 모두 담는다.

| 장수 | 현행 → ver6 |
|---|---|
| 황보숭 huangfusong | Traits 근접피해감소 → 물리피해감소. Learn에 근접피해감소 → 물리피해감소, 화계 추가(경보병 풀에서 화계가 빠짐) |
| 주준 zhujun | 근접피해감소 → 물리피해감소(이미 있음) → 지움 |
| 제갈현 zhugexuan | Traits 신서 유지(NPC), Learn에서 신서 제거(Cost 0) |
| 고패 gaopei | 호위 제거(근위병 풀) → Traits·Learn 빈 목록 |
| 조루 zhaolei | 호위 제거 → [결사] |
| 목순 mushun | 회피율보조(evade_up) → 보법(footwork, catalog 통합) |
| 동탁 dongzhuo | Class chariot → pikeman(특성 없음) |
| 템플릿 호표기 troop_hubao | [dash, charge_aim_2, charge_aim_3] → [dash, charge_2] (기습 대신 돌격 2단계, 2026-12-22). 템플릿은 계열 풀 중복 규칙 대상이 아니다 |
| 템플릿 고지발석병 troop_highland_catapult | [emplaced_reach_2, highland_shot_2, snipe_prep_2, hundred_paces, range_shot_2] → [emplaced_reach, highland_shot, snipe_prep_2, hundred_paces, range_shot_2] |

나머지 40명은 바뀌는 것이 없다(삭제 id를 쓰지 않고 새 계열 풀과도 겹치지 않는다). 배정표 밖 장수에게 남는 2단계(사마가 결사 2단계 등)는 catalog.json에서 학습 가능 단계라 그대로 둔다.

## 7. 병법서 (D-216)

### 7.1 쓰는 조건 (`formation.go CanLearnTraitOfficer`·`learnTraitAway`)

| 조건 | ver6 | 현행 |
|---|---|---|
| 때 | 전투 밖 준비(탐험 걷기·출전 준비·배치) | 같음 |
| 대상 | 살아 있는 플레이어 장수(Temp 아님). 부관도 된다 | 같음 |
| 재고 | 1권 이상 | 같음 |
| 장수·병종·승급 단계·선행·학습 풀 | 보지 않는다 | 같음 |
| 고유 계획(`Character.Traits`)에 있는 특성 | **허용** | 거부 |
| 지금 발휘되지 않는 특성(`TraitIdle`) | **허용** | 거부 |
| `Owner`가 있는 장수 전용 특성(료래·연환·인덕·비장·용인술·일신시담·허실·논변·저지 등) | **허용** | 데이터상 막지 않았으나 저장 이관이 지웠다(12절에서 고침) |
| 거부 | 본인이 같은 무리의 **같거나 높은 단계**를 이미 가짐 — 본인 `Learned` ∪ 무료 특성 ∪ innate. 장비·부관이 준 것은 세지 않는다 | 같은 id를 배웠거나 계획에 있음 |

- 결과: `Learned`에 1단계 id를 더하고 재고 1을 뺀다(현행). 행동을 쓰지 않는다.
- 한 권 = 1단계 영구 학습. 강화(2·3단계)는 특성치로 산다. 병법서로 배운 무리는 학습 풀에 들어오므로(2.2절 1번) 2단계가 학습 목록에 나온다. 강화의 등급 조건(2.3절)은 지킨다.
- 부관임명도 병법서라면 중급 전에 배운다. 특성치로 살 때만 `MinClassTier 1`을 본다.
- 발동 조건(`Needs`)은 그대로다. 예: 비장은 무력이 낮은 상대에게만, 화공은 화계 책략이 있어야 한다. 화면은 현행대로 회색 칩·"지금은 발휘되지 않습니다"를 보인다(UI 변경 없음).
- 부관이 배운 병법서 특성도 주장에게 공유된다(8절).
- 연전·치명타부여도 병법서로 가르칠 수 있다(현행 데이터: 치명타부여 manual_inspire_prep). 필살은 폐기했다(`Trait.Deprecated`, 2026-12-22): manual_missile_immunity는 옛 저장을 위해 데이터에만 남고 어느 상점도 팔지 않는다.

### 7.2 데이터 규칙

- `learn_trait` 아이템의 `Trait`은 `Cost == LC`이고 1단계여야 한다(검증 추가). 현행 25권 모두 1단계다.
- `manual_rapid_growth`(괄목상대) → `Trait: erudition`(박학). 아이템 id·가격(10,000)·판매처(성도)는 그대로.
- `manual_foresight`는 그대로 두고 이름은 군략(선견의 새 이름)으로 자동으로 바뀐다(`fillLearnTraitItem`).
- 그 밖의 병법서·상점·보상은 바꾸지 않는다. 실제 판매 목록·가격 조정은 범위 밖(D-221).

### 7.3 예시

| 장수 | 병법서 | 결과 |
|---|---|---|
| 유비(경보병) | 기사(horse_archery, Needs mounted) | 배운다(현행은 거부). 기병이 아니라 발휘되지 않는다 |
| 관우(배운 것 없음, 무료 공격명중률증가) | 공격명중률증가를 가르치는 병법서(무작위 모드 등) | 거부: 무료 특성으로 이미 가짐 |
| 고순(대비 2단계를 배움) | 대비 | 거부: 같은 무리 높은 단계를 가짐 |
| 장수 A(당예개갑 착용 = 대비 2단계 장비) | 대비 | 배운다(장비 것은 세지 않는다) |
| 관우 | 연환(pangtong_manual, Owner 방통) | 배운다. 단일 책략이 없으면 발휘되지 않는다 |
| 주창(부관, 주장 관우) | 군략(manual_foresight) | 주창이 배우고 관우가 공유받는다 |

## 8. 부관 (D-217)

### 8.1 공유 규칙 (`engine.go traits`)

```text
traits(c) = TraitHighest( innate(c) ∪ c.Learned ∪ 장비Traits(c) ∪ {FreeTrait(c)}
                          ∪ [부관 d가 살아 있으면] innate(d) ∪ d.Learned ∪ {FreeTrait(d)} )
```

- 서로 다른 특성은 개수 제한 없이 전부 공유한다. 병종으로 산 것·고유·병법서·무료 모두다.
- 같은 무리는 가장 높은 단계 하나만 남긴다(현행 `TraitHighest`). 공격전술 둘은 하나, 공격전술과 방어전술은 둘 다.
- 부관의 장비 특성은 공유하지 않는다(현행).
- 발동 조건은 주장 부대로 판정한다(현행 `TraitIdle`·`abilities`).
- 부관을 두는 쪽(주장)이 부관임명을 가져야 한다(현행 `CanDeputize`). NPC 부관(`Spawn.Deputy`)은 요구하지 않는다(현행).
- 공유받은 특성이 여는 기술은 주장 자신의 기술처럼 쓴다. 사거리·범위·병법치는 그 기술과 주장 기준이다(현행 `skills`). 비책을 부관에게서 받은 경우도 같다.

### 8.2 효과 합산

- 서로 다른 특성이 같은 효과 키를 가지면 값을 더한다(현행 logic-traits 2.2절). 예: 권법 + 연속공격지원(연타율 %p), 기습 2단계 + 청룡언월도 관통, 행군 + 추행진(이동력), 물리피해감소 + 인내.
- **`stat_increase:` 예외 폐지**: 주장과 부관이 같은 능력치 증가 특성을 가지면 한 번만 센다. `engine.go fxOf`의 중복 합산 분기와 `read_cache.go`의 같은 분기를 지운다. 남는 능력치 증가는 순발력 증가·사기 증가뿐이다.
- **군략과 신서**: 이름·특성을 따로 둔다. 매 차례 병법치 회복 효과 키가 같으면 합산한다(+10 + 10 = +20). 군략(부관)과 군략(주장)은 같은 특성이라 한 번이다.
- 윤건(제갈건)과 박학은 따로 둔다(통합 보류, D-221).

### 8.3 용인술

- 현행 그대로: 주장 본인의 용인술만 센다(`ownFx`). 부관의 여섯 능력치를 각각 +10으로 보고 섞는다.
- `a = (주장 매력 × 2 + 부관 매력 + 10) / 300`, 부관 능력치 + 10 > 주장 능력치인 항목만 `주장 × (1 − a) + (부관 + 10) × a`.

### 8.4 예시 계산

- **공유**: 주장 관우 `Learned` [기습, 위압], 무료 공격명중률증가. 부관 제갈량 `Learned` [팔진도, 화공], 무료 화계, 장비 백우선(백출). → 관우 traits = {공격명중률증가, 기습, 위압, 팔진도, 화공, 화계}. 백출은 없다. 관우 기술에 초열(화계)·팔진도가 생긴다.
- **같은 무리**: 주장 무료 대비(1단계) + 부관이 배운 대비 2단계 → 대비 2단계 하나.
- **stat_increase**: 주장·부관 모두 순발력 증가(+10%) → +10%(현행 +20%). `class_reform_test`의 0.2 → 0.1.
- **반영률(기획서 5절)**: 관우(매력 92) 주장, 제갈량(매력 95) 부관 → a = (92 × 2 + 95) / 300 = 0.93. 관우 지력 79 → 79 + (100 − 79) × 0.93 = 98.53. 통솔은 관우 100이라 그대로.
- **용인술**: 유비(91/76/82/75/87/99) 주장, 관우(100/98/79/65/85/92) 부관. 부관 + 10 = 110/108/89/75/95/102. a = (99 × 2 + 102) / 300 = 1.0. 결과 = 110/108/89/75/95/102 (민첩 75는 같으므로 주장 값 75 유지, 매력 102).
- **군략 + 신서**: 군략 2단계 부관 + 주장 맹덕신서 → 매 차례 병법치 회복 기본값 + 20.

## 9. 무작위 모드 (D-218)

### 9.1 결정성

- `ForRandom(opt)`은 `h = HashSeed(Seed)`, `rng = PCG(h, h ^ 0x9e3779b97f4a7c15)`(현행)로 한 번 굴린다. 같은 시드는 같은 Data를 만든다. 이미 적용한 Data에 다시 부르면 그대로 돌려준다(현행).
- 순회 순서: ① 장비(id 정렬) → ② 장수(id 정렬) → ③ 병법서(Owner 묶인 것 먼저, 각각 id 정렬) → ④ 경로 보완(연의, 가상 순; 각 경로에서 수계, 지계 순).
- 모든 후보 목록은 특성 id로 정렬한 뒤 `rng.IntN(len)`으로 고른다. 가격대(`costBand`)는 없앤다.
- 병종의 무료 특성·Pool·Plan은 바꾸지 않는다.

### 9.2 아군 장수 고유 후보 4개

```text
keep  = Learn 가운데 효과 키가 "wield:"로 시작하는 특성(다재다능). 네 자리 밖으로 그대로 둔다
n     = len(Learn) − len(keep)                 (배정표대로면 4)
U     = { t | Cost == LC, Stage ≤ 1, 폐기(Deprecated) 아님, 무리(t) ∉ RandomSeeds.ExcludedUniques(= 연전 relentless; random_seeds.json, D-681),
              무리(t) ∉ 계열 풀 무리(무료 포함), traitFitsOfficer(caps, t) }
S     = { t ∈ U | standalone(o, t) }
picked[0] = 균등(S)   (S가 비면 균등(U))
나머지: 남은 자리 r 안에 들어가는 후보 사슬 chain(t) = [필수 선행…, t]를 U에서 균등 추첨해 붙인다
        (이미 고른 무리는 제외, 사슬 길이 ≤ r)
Learn  = picked + keep,   Traits = picked
```

- **필수 선행**: `Requires`에서 같은 무리 아래 단계와 **책략 뿌리**를 뺀 것. 책략 뿌리 = `Requires`가 그 특성 하나뿐인 기술이 있는 특성(화계·수계·지계·구휼·혼란·독려·봉책·준비병법 1단계 등). 예: 용인술의 부관임명(중급 풀에 있어 보통 이미 계열 풀), 일신시담의 일기당천(명세(특성)가 선행을 남길 때). 책략 뿌리는 묶지 않는다: "수계가 없는 장수에게 수공이 나와도 된다"(기획서 1절). 이 장수는 부관이나 병법서로 수계를 얻어야 수공을 살 수 있다(선행 판정에 부관 특성도 센다).
- **제외 목록 위치**(D-681): 연전을 빼는 목록은 엔진·content 코드가 아니라 데이터 `random_seeds.json`의 `RandomSeeds.ExcludedUniques`(무리 id)에 둔다(엔진 순수성 시험과의 충돌, P-382). 병법서·장비 추첨에는 적용하지 않는다(7.1절: 연전도 병법서로 가르칠 수 있음). 폐기한 특성(필살)은 장수·장비·병법서 추첨 모두에서 빠진다.
- **Owner 특성 허용**: 무작위 모드의 고유 후보는 장수 전용 특성도 뽑는다(조합 발견이 목적). 무작위 데이터는 `validate`를 다시 돌리지 않는다.
- **`caps`**: 현행 `computeOfficerCaps`(데이터 병종 기준 melee/ranged/mounted/caster)와 계열 풀. 계열 풀은 계통 첫 병종부터 `Promotes(장수, ·)`로 갈 수 있는 모든 병종의 `AllPool`·`Plan`과 무료 특성이다.
- **standalone(o, t)** — "병종의 기본기만으로 활용 가능" (기획서 1절):
  1. `t.Requires`(같은 무리 아래 단계 제외)가 모두 계열 풀 무리에 있다.
  2. `traitFitsOfficer(caps, t)`.
  3. `t.Needs`에 책략 계열 토큰(`spell`, `single_spell`, `spell:*`, `debuff`)이 있으면, 계열 풀만으로 열리는 기술(모든 Requires가 계열 풀 무리에 있는 기술)이 그 토큰을 만족한다. `debuff`는 계열 풀에 `hit_debuff:`·`rout:` 효과 특성이나 계략 책략이 있으면 만족.
  4. `t`가 기술을 여는 특성이면(어떤 기술의 Requires에 `t`가 있음), 그 기술 가운데 하나는 나머지 Requires가 모두 계열 풀 무리 ∪ {t}에 있다. 예: 확산은 서생 계통(화계)에서는 독립, 기병 계통에서는 아님.
- **검증 성질**(테스트): 플레이어 장수마다 `len(picked) == n`, 무리 중복 없음, 계열 풀과 무리가 겹치지 않음, 연전(`ExcludedUniques`)·폐기 특성(필살) 없음, `standalone` 후보가 하나 이상, `keep` 보존, 선행 사슬이 앞에 있음.

### 9.3 장비

- 현행 `traitFitsEquipment`·`toneMatches` 단계(0 → 1 → 2 → 원래 특성)를 유지하고 가격대 조건만 뺀다.
- 후보 = Stage ≤ 1, `Requires` 없음, 보조칸 추가 아님, `deputy_appoint`·`deputy_plus` 효과 없음, 이미 다른 장비가 고른 것 아님. Cost 0 장비 전용 특성(회심 등)도 후보다.
- 대장간 강화 사슬(`UpgradeTo`)은 각자 따로 뽑는다(현행).

### 9.4 병법서

- **Owner 병법서**(pangtong_manual): 그 장수의 새 `Learn`에 원래 `Trait`(연환)이 있으면 그대로, 없으면 그 장수의 `picked[0]`.
- **나머지**: 후보 = `Cost == LC`, Stage ≤ 1, 다른 병법서가 고르지 않은 것. `Requires`가 있어도 된다(병법서는 선행을 보지 않는다).
- 이름·설명·아이콘은 `fillLearnTraitItem(…, forceAuto=true)`로 다시 채운다(현행).

### 9.5 적장 섞기 (`Enemies`)

- `Playable`이 아닌 이름 있는 장수(템플릿 제외)의 `Traits`를 같은 개수로 9.2절 방식(standalone 1번 포함)으로 다시 뽑는다. `Learn = Traits`. `TraitAt`·`PlanSkip`은 그대로 둔다(조조 다재다능, 순유 백출 등이 남는다).
- `Enemies`가 꺼져 있으면 NPC 장수는 바꾸지 않는다(현행).

### 9.6 수계·지계 획득 경로 보완

경로 r ∈ {연의, 가상}, 속성 e ∈ {수계 water, 지계 earth}마다:

```text
얻을 수 있음(r, e) ⇔ 다음 하나라도 참
  (a) r에서 합류하는 플레이어 장수(공통 장 포함: Campaign.Roster, 그 경로 장의 join 노드,
      그 경로 전투의 join 이벤트·Reserve)의 학습 풀(Learn ∪ 계열 풀 ∪ 무료)에 e가 있다
  (b) r에서 걷는 탐험의 상점(soldIn)·r 전투의 Reward·r 장의 grant 노드·Campaign.Warehouse/Inventory가 주는
      장비의 Traits에 e가 있다
  (c) (b)와 같은 경로로 얻는 learn_trait 병법서의 Trait이 e다
보완: 얻을 수 없으면, r의 걷기를 이야기 순서(walkRefs, telling ∈ {"", r})로 훑어 첫 걷기의 상점이 파는
      병법서(아이템 id 순) 가운데 Owner가 없고 Trait ∉ {water, earth}인 첫 권의 Trait을 e로 바꾼다
```

- 수계서(water_manual)가 주는 수공(flood)은 (b)의 e가 아니다. 무작위 모드에서 수계서의 특성 자체가 바뀌므로 그 결과의 Traits만 본다.
- 수계를 먼저 처리한다. 지계 보완은 수계로 바꾼 병법서를 건너뛴다.
- 현행 데이터에서 공통 장 첫 상점은 낙양 도구점(luoyang: manual_foresight, manual_deputy_appoint, manual_plunder, manual_focus)이다. 기본 모드에서는 수계가 이적·마량·주창·장완, 지계가 적병 계통(주창·유벽)·법정·마속으로 이미 열려 있어 이 보완이 일어나지 않는다.

## 10. 경험치 (D-219)

### 10.1 준비병법 시전 경험치 0

- `skills.json`의 `Prep: true` 기술을 쓴 행동은 시전 경험치(지원 경험치)를 주지 않는다. 그 차례의 일반 공격·도구·격퇴 경험치는 정상이다.
- 13종(기획서 9절)과 기술 id: 조준 aim, 기합 spirit, 집중 focus, 대비 brace, 속공 swiftness_prep, 응급치료 first_aid, 경계 guard, 반격 counter, 찔러공격 penetrate, 사방격 cross_shot, 필살 deadly_prep, 연전 relentless_prep, 저격 snipe. 현행에서 `Prep`이 아닌 **저격·응급치료는 `Prep: true`로**, 현행 `Prep`인 **패기(ambition)는 `Prep`을 끈다**(행동을 소모하고 그 뒤 공격할 수 없다). 명세(특성)가 준비병법 목록을 바꾸면 `Prep` 플래그가 기준이다.
- 자동 적용(2단계)이 된 효과는 시전이 없으므로 경험치도 없다. 레벨업이 준비병법 행동에서 일어날 수 없게 되므로 `PendingLearning`은 남겨 두되 그 경로의 테스트는 다른 레벨업 원인으로 바꾼다(14절).

### 10.2 범위 책략

```text
비물리 기술(Kind magic·status·buff·heal·mixed) 한 번의 시전에서
  유효 대상 q마다 단일값 x_q:
    적에게 피해 > 0           → actionXPAmount(시전자, q, spell=true, defeated = q.HP == 0)
    아군·적에게 효과가 있음    → supportXP(시전자, q)   (현행 useful 판정)
    한 대상이 둘 다면 큰 값 하나
  n = 유효 대상 수,  M = max x_q
  총 경험치 = 0                          (n = 0)
            = M + round(ExpAreaShare × (Σ x_q − M))   (n ≥ 1)
ExpAreaShare = 0.3 (Rules, 새 값). 0이면 현행(대상마다 전액)
```

- 같은 시전에서 연환(추가 대상)·인덕(두 번째 중심)으로 늘어난 대상도 유효 대상으로 센다. 한 대상의 여러 능력치가 바뀌어도 한 명이다.
- 피격자의 방어 경험치(`defenseXP`)는 현행이다(대상마다).
- 물리 범위 공격(무쌍·난사·범위사격·횡격 등)과 도구(보급 공유 포함)는 현행(대상마다 전액). 기획서가 확대하지 않았다.
- 반올림은 `math.Round`(0.5는 0에서 멀어지는 쪽). 합산은 부관 분배(`xp`) 전에 한다.

### 10.3 패기

- 패기는 강화 책략처럼 다룬다: 효과가 있었던 대상(자신, 인덕으로 전파된 아군)마다 `supportXP`, 10.2절 산식으로 합산.

### 10.4 예시 계산

공통: 시전자·대상 모두 30레벨(levelFactor 1), 난이도 XPPct 80(현행 다섯 난이도 공통), 설정 XPPct 100.

| 경우 | 단일값 | 총 경험치 |
|---|---|---:|
| 공격 책략 단일 대상 | 24% × 10,000 × 1 × 0.8 × 2(책략) = 3,840 | 3,840 |
| 화진 3명 모두 피해 | 3,840 ×3 | 3,840 + round(0.3 × 7,680) = 6,144 |
| 화진 3명 중 1명 격퇴 | 7,680, 3,840, 3,840 | 7,680 + round(0.3 × 7,680) = 9,984 |
| 기획서 표(단일 100) | 1·2·3·4·5·9명 | 100·130·160·190·220·340 |
| 기획서 예 | 200·100·100 | 260 |
| 기민(사방) 5명 강화 | 16% × 10,000 × 0.8 = 1,280 ×5 | 1,280 + round(0.3 × 5,120) = 2,816 |
| 패기 + 인덕 전파 1명 | 1,280, 1,280 | 1,664 |
| 대비(준비병법) | — | 0 |
| 대비 뒤 일반 공격 1회(30 대 30, 격퇴 없음) | 1,920 | 1,920 |

## 11. 장비 조율 (기획서 8절, D-203)

### 11.1 원칙

- 기본 모드의 장비 id·`Traits`·강화 사슬은 그대로 둔다. **equipment.json은 고치지 않는다.**
- 병종·고유 학습표에서 빠진 상위 단계 가운데 장비가 쓰는 것은 id·무리·단계를 유지하고 **Cost 0**(학습 불가)으로 둔다. 위 단계는 아래 단계를 대신하므로 그 효과 키에 아래 단계 효과를 다시 적는다(현행 2.1절).
- 장비로만 붙는 특성(요극·횡베기·회심·천명·제황·콩주머니 1·2·봉격 공격·봉책 공격·부동 공격·명상·풍채·윤건·신서·백보천양, 그리고 단계 하나만 남는 회피율보조 3단계·원거리피해감소 2단계)도 Cost 0이다. catalog.json 집계로 장비 전용 특성 16개, 장비 전용 단계 29개. 현행 1,000~3,000은 무작위 가격대에만 쓰였다.
- 삭제(`removed`) 42개는 traits.json에서 지운다. 장비가 쓰는 것은 하나도 없다(12.1절 참조 열).

### 11.2 전수표 (특성이 붙은 57개)

| 장비 (id) | 특성 | ver6 상태 | 효과 |
|---|---|---|---|
| 병법입문 tactics_primer | 독려 exhort | 효과 확대 | 독려 1단계가 분기·견고·기민·고양·강행을 모두 연다 |
| 병법입문·강 tactics_primer_2 | 독려 2단계 exhort_2 | 장비 전용 단계 | 다섯 책략 + 분발(rally). `rally.Requires` = [exhort_2] |
| 병법입문·극 tactics_primer_3 | 독려 3단계 exhort_3 | 장비 전용 단계 | 분발 + 강진(fortify_line). `fortify_line.Requires` = [exhort_3] |
| 당예개갑 tangni_armor | 대비 2단계 | 유지 | 매 턴 자신에게 대비 자동 |
| 당예개갑·강 tangni_armor_2 | 대비 3단계 brace_prep_3 | 장비 전용 단계 | 매 턴 자신과 사방 아군의 방어력·정신력 강화(현행 효과 그대로) |
| 학창의 crane_robe | 집중 2단계 | 유지 | 매 턴 자신에게 집중 자동 |
| 학창의·강 crane_robe_2 | 집중 3단계 focus_3 | 장비 전용 단계 | 매 턴 자신과 사방 아군의 정신력·사기 강화(현행 효과 그대로) |
| 몰우전 featherless_arrow | 장풍 2단계 palm_wind_2 | 장비 전용 단계 | 거리 2까지 원거리 물리 공격(palm_range 2). palm_melee는 넣지 않는다(D-307). 원시·난사와 조합 |
| 금범령 brocade_bell | 격파 2단계 crush_2 | 장비 전용 단계 | 격퇴 시 최대 병법치 20% 회복(새 격파 효과) + 물리 명중마다 적 병법치 최대 5 흡수(hit_mana_steal 5) |
| 절영 jueying, 백마 baima | 이동력상승 2단계 dash_2 | 장비 전용 단계 | 이동력 +2(현행) |
| 지도·강 route_map_2, 적로 dilu | 험지이동 2단계 rough_terrain_2 | 장비 전용 단계 | 이동 비용 무시 + 지형 배율 바닥 1(현행) |
| 거울갑옷 mirror_armor | 원거리피해감소 2단계 ranged_ward_2 | 장비 전용 단계(1단계 ranged_ward는 방패술로 통합되어 삭제, 2단계만 남음) | 원거리 물리 피해 30% 감소(현행). 2단계의 `Requires`(ranged_ward)는 지운다. 방패술 통합을 장비에 적용하지 않는다 |
| 제황갑 jehwang_armor | 제황 imperial_hp | 장비 전용 특성 | 최대 병력 2배(유지, 명가 통합 미적용) |
| 제갈건 zhuge_kerchief | 윤건 silk_kerchief | 장비 전용 특성 | 최대 병법치 +30(유지, 박학 통합 보류) |
| 자웅일대검 twin_swords | 연전 relentless | 유지 | 연전 준비병법(8절 유지) |
| 헌원검 xuanyuan_sword | 회심 resolve_strike | 장비 전용 특성 | 일반 공격·공격 책략 반드시 치명타(유지) |
| 청홍검 qinggang_sword | 횡베기 | 장비 전용 특성 | 유지 |
| 방천화극 fangtian_halberd | 요극 | 장비 전용 특성 | 유지(격퇴 연쇄 판정은 명세(특성)) |
| 옥새 imperial_seal | 천명 | 장비 전용 특성 | 유지 |
| 콩주머니·(강) bean_pouch(_2) | 콩주머니 1·2 | 장비 전용 특성 | 유지 |
| 유성추 meteor_hammer / 이광의 활 liguang_bow / 적궁백시 crimson_bow | 봉격·봉책·부동 공격 | 장비 전용 특성 | 유지(상태이상 축소 보류) |
| 삼략 sanlue | 명상 | 장비 전용 특성 | 유지 |
| 비단 도포 silk_robe | 풍채 | 장비 전용 특성 | 유지 |
| 양유기의 활 yang_youji_bow | 백보천양 | 장비 전용 특성 | 유지 |
| 맹덕신서 mengde_book | 신서 | 장비 전용 특성 | 유지. 군략 회복과 합산(8.2절) |
| 고정도 gujeong_blade, 삼첨도 sanjian_blade | 공격명중률증가 2단계 | 유지 | 학습 가능 단계와 같은 특성 |
| 적토마 red_hare | 돌격 2단계 | 유지 | — |
| 청룡언월도 qinglong_blade | 관통 1단계 | 유지 | 기습 관통과 합산(기획서 7절) |
| 청룡언월도·강 qinglong_blade_2 | 관통 2단계 armor_pierce_2 | 장비 전용 단계 | 관통 20%(현행) |
| 장팔사모(·강) serpent_spear(_2) | 찔러공격 2·3단계 pierce_2·pierce_3 | 장비 전용 단계 | 현행 효과 |
| 의천검 yitian_sword | 회피율보조 3단계 evade_up_3 | 장비 전용 단계(1·2단계는 보법으로 통합되어 삭제) | 회피 15(현행). `Requires`(evade_up_2)는 지운다 |
| 백우선 white_feather_fan | 백출 1단계 | 유지 | — |
| 백우선·강 white_feather_fan_2 | 백출 2단계 half_cost_2 | 장비 전용 단계 | 현행 효과 |
| 가절월(·강) yujin_tally(_2) | 물리피해감소 1·2단계 | 유지 | 효과 수치는 명세(특성) |
| 흑철갑 black_iron_armor | 철갑 2단계 | 유지 | — |
| 금흉갑 golden_breastplate | 금강 2단계 | 유지 | — |
| 군량낭 ration_bag / 약주머니 medicine_pouch / 화계서 fire_manual | 보급 / 구휼 / 화계 | 유지 | — |
| 지도 route_map | 험지이동 1단계 | 유지 | — |
| 진법서 formation_manual | 방진 | 유지 | — |
| 금쇄갑 golden_chain_armor / 철태궁 iron_core_bow / 백은갑옷 silver_armor | 침착 / 백발백중 / 책략방어 | 유지 | — |
| 행군기 march_banner | 추행진 | 유지 | 행군과 합산 |
| 수계서 water_manual | 수공 flood | 유지 | 수계 획득 경로 아님(9.6절) |
| 정신부 strategist_talisman | 부동 | 유지 | — |
| 대부 great_axe | 방어력 저하 | 유지 | — |
| 청룡극 azure_halberd | 공성 1단계 | 유지 | 상한 100%만(공성 2단계 삭제와 무관) |

- 기술 선행 변경(skills.json): 기민 swift_wit·고양 uplift·강행 forced_march `Requires` exhort_2 → **exhort**. 분발 rally·강진 fortify_line `Requires` exhort_3 → 분발 **exhort_2**, 강진 **exhort_3**. 방화·수몰·낙진 `Requires` terrain_craft → **spread_2**(지형 조성 통합).
- 금범령의 현행 설명과 실제 특성이 다르다(기획서 8절). 설명은 위 효과대로 고친다.
- 대장간 가격(`UpgradeCost`)은 그대로다.

## 12. 이관 (D-220)

### 12.1 삭제·통합·단계 변경 특성 전수표

"데이터 참조"는 현행 assets/data의 실제 참조(grep)다. 장수 계획(Traits·Learn·TraitAt)과 병종 Pool·Plan은 6·4·5절로 새로 쓰므로 그 열은 확인용이다. 스테이지 `Spawn.Traits`에는 아래 id가 하나도 없다(stage02 황보숭 화신·백출, stage27r 조조 다재다능·문무겸비·패기·허실뿐; 27r은 D-214로 지움).

| 현행 id (이름) | ver5 Cost | ver6 (catalog.json) | 저장 `Learned` | NPC `Traits`·`TraitAt`·`TraitsOverride` | 현행 데이터 참조 (grep) |
|---|---:|---|---|---|---|
| aim_prep_3 (조준 3단계) | 1,500 | 단계 삭제 → aim_prep_2 | aim_prep_2로 바꿈. 이미 가졌으면(보통 그렇다) 지우고 1,500 환급 | aim_prep_2 | — |
| ambition_2 (패기 2단계) | 1,200 | 단계 삭제 → ambition | ambition로 바꿈. 이미 가졌으면(보통 그렇다) 지우고 1,200 환급 | ambition | lubu.Traits; caocao.TraitAt |
| ambush_crit_2 (난전 2단계) | 700 | 단계 삭제 → ambush_crit | ambush_crit로 바꿈. 이미 가졌으면(보통 그렇다) 지우고 1,000 환급 | ambush_crit | — |
| anti_cavalry_2 (대기병 2단계) | 700 | 단계 삭제 → anti_cavalry | anti_cavalry로 바꿈. 이미 가졌으면(보통 그렇다) 지우고 1,000 환급 | anti_cavalry | — |
| armor_pierce_2 (관통 2단계) | 1,000 | 장비 전용(Cost 0) | 지우고 1,000 환급 | 그대로(장비 전용도 NPC 계획에 둘 수 있음) | equip qinglong_blade_2 |
| attack_increase (공격력 증가) | 1,000 | 삭제 | 지우고 1,000 환급 | 지움 | — |
| bean_pouch (콩주머니) | 1,000 | 장비 전용(Cost 0) | 지우고 1,000 환급 | 그대로(장비 전용도 NPC 계획에 둘 수 있음) | equip bean_pouch |
| bean_pouch_2 (콩주머니 2단계) | 1,000 | 장비 전용(Cost 0) | 지우고 1,000 환급 | 그대로(장비 전용도 NPC 계획에 둘 수 있음) | equip bean_pouch_2 |
| brace_prep_3 (대비 3단계) | 1,500 | 장비 전용(Cost 0) | 지우고 1,500 환급 | 그대로(장비 전용도 NPC 계획에 둘 수 있음) | equip tangni_armor_2 |
| castle_footing (성내지형보조) | 500 | 통합 → castle_mind | castle_mind로 바꿈. 이미 가졌으면 지우고 1,000 환급 | castle_mind | manchong.Traits; manchong.Learn; class heavy_infantry.Pool |
| castle_mind_2 (수성 2단계) | 1,000 | 단계 삭제 → castle_mind | castle_mind로 바꿈. 이미 가졌으면(보통 그렇다) 지우고 1,000 환급 | castle_mind | — |
| charge_aim_3 (기습 3단계) | 1,000 | 단계 삭제 → charge_aim_2 | charge_aim_2로 바꿈. 이미 가졌으면(보통 그렇다) 지우고 1,000 환급 | charge_aim_2 | troop_hubao.Traits |
| chivalry (의협) | 1,000 | 통합 → first_aid_2 | first_aid_2로 바꿈. 이미 가졌으면 지우고 1,000 환급 | first_aid_2 | liubei.Traits; liubei.Learn |
| counter_ward_2 (반격피해감소 2단계) | 500 | 단계 삭제 → counter_ward | counter_ward로 바꿈. 이미 가졌으면(보통 그렇다) 지우고 1,000 환급 | counter_ward | — |
| crush_2 (격파 2단계) | 1,000 | 장비 전용(Cost 0) | 지우고 1,000 환급 | 그대로(장비 전용도 NPC 계획에 둘 수 있음) | ganning.TraitAt; equip brocade_bell |
| dash_2 (이동력상승 2단계) | 700 | 장비 전용(Cost 0) | 지우고 1,000 환급 | 그대로(장비 전용도 NPC 계획에 둘 수 있음) | equip jueying; equip baima |
| deadly_2 (필살 2단계) | 1,000 | 단계 삭제 → deadly | deadly로 바꿈. 이미 가졌으면(보통 그렇다) 지우고 1,000 환급 | deadly | lubu.Traits |
| defense_increase (방어력 증가) | 1,000 | 삭제 | 지우고 1,000 환급 | 지움 | — |
| dense_fire_2 (밀집사격 2단계) | 1,000 | 단계 삭제 → dense_fire | dense_fire로 바꿈. 이미 가졌으면(보통 그렇다) 지우고 1,000 환급 | dense_fire | — |
| emplaced_reach_2 (거치 2단계) | 1,000 | 단계 삭제 → emplaced_reach | emplaced_reach로 바꿈. 이미 가졌으면(보통 그렇다) 지우고 1,000 환급 | emplaced_reach | troop_highland_catapult.Traits |
| evade_up (회피율보조) | 500 | 통합 → footwork | footwork로 바꿈. 이미 가졌으면 지우고 1,000 환급 | footwork | mushun.Traits; mushun.Learn; class marine.Pool; class marine.Plan@20; class fist_saint.Pool |
| evade_up_2 (회피율보조 2단계) | 700 | 통합 → footwork | footwork로 바꿈. 이미 가졌으면 지우고 1,000 환급 | footwork | class marine.Plan@35 |
| evade_up_3 (회피율보조 3단계) | 1,000 | 장비 전용(Cost 0) | 지우고 1,000 환급 | 그대로(장비 전용도 NPC 계획에 둘 수 있음) | equip yitian_sword |
| exhort_2 (독려 2단계) | 500 | 장비 전용(Cost 0) | 지우고 1,000 환급 | 그대로(장비 전용도 NPC 계획에 둘 수 있음) | class minister.Plan@30; equip tactics_primer_2; skill swift_wit.Requires; skill uplift.Requires; skill forced_march.Requires |
| exhort_3 (독려 3단계) | 500 | 장비 전용(Cost 0) | 지우고 1,000 환급 | 그대로(장비 전용도 NPC 계획에 둘 수 있음) | equip tactics_primer_3; skill fortify_line.Requires; skill rally.Requires |
| fallen_phoenix_2 (낙봉 2단계) | 700 | 단계 삭제 → fallen_phoenix | fallen_phoenix로 바꿈. 이미 가졌으면(보통 그렇다) 지우고 1,000 환급 | fallen_phoenix | — |
| focus_3 (집중 3단계) | 1,500 | 장비 전용(Cost 0) | 지우고 1,500 환급 | 그대로(장비 전용도 NPC 계획에 둘 수 있음) | equip crane_robe_2 |
| grass_footing (초원지형보조) | 500 | 삭제 | 지우고 1,000 환급 | 지움 | class light_cavalry.Pool; class light_cavalry.Plan@10; class heavy_cavalry.Plan@10; class horse_archer.Plan@10; class horse_crossbow.Plan@10; class royal_guard.Plan@10 |
| halberd_sweep (요극) | 1,200 | 장비 전용(Cost 0) | 지우고 1,200 환급 | 그대로(장비 전용도 NPC 계획에 둘 수 있음) | equip fangtian_halberd |
| half_cost_2 (백출 2단계) | 1,000 | 장비 전용(Cost 0) | 지우고 1,000 환급 | 그대로(장비 전용도 NPC 계획에 둘 수 있음) | equip white_feather_fan_2 |
| heaven_mandate (천명) | 3,000 | 장비 전용(Cost 0) | 지우고 3,000 환급 | 그대로(장비 전용도 NPC 계획에 둘 수 있음) | equip imperial_seal |
| highland_shot_2 (고지 사격 2단계) | 700 | 단계 삭제 → highland_shot | highland_shot로 바꿈. 이미 가졌으면(보통 그렇다) 지우고 1,000 환급 | highland_shot | troop_highland_catapult.Traits |
| hit_root (부동 공격) | 1,500 | 장비 전용(Cost 0) | 지우고 1,500 환급 | 그대로(장비 전용도 NPC 계획에 둘 수 있음) | equip crimson_bow |
| hit_seal (봉책 공격) | 1,500 | 장비 전용(Cost 0) | 지우고 1,500 환급 | 그대로(장비 전용도 NPC 계획에 둘 수 있음) | equip liguang_bow |
| hold_ground_2 (진지고수 2단계) | 1,000 | 단계 삭제 → hold_ground | hold_ground로 바꿈. 이미 가졌으면(보통 그렇다) 지우고 1,000 환급 | hold_ground | — |
| hundred_paces (백보천양) | 700 | 장비 전용(Cost 0) | 지우고 1,000 환급 | 그대로(장비 전용도 NPC 계획에 둘 수 있음) | troop_highland_catapult.Traits; equip yang_youji_bow |
| imperial_hp (제황) | 3,000 | 장비 전용(Cost 0) | 지우고 3,000 환급 | 그대로(장비 전용도 NPC 계획에 둘 수 있음) | equip jehwang_armor |
| lasting_buffs_2 (강화 연장 2단계) | 700 | 단계 삭제 → lasting_buffs | lasting_buffs로 바꿈. 이미 가졌으면(보통 그렇다) 지우고 1,000 환급 | lasting_buffs | — |
| meditate_art (명상) | 700 | 장비 전용(Cost 0) | 지우고 1,000 환급 | 그대로(장비 전용도 NPC 계획에 둘 수 있음) | equip sanlue; skill meditate.Requires |
| melee_ward (근접피해감소) | 1,000 | 통합 → physical_ward | physical_ward로 바꿈. 이미 가졌으면 지우고 1,000 환급 | physical_ward | huangfusong.Traits; huangfusong.Learn; zhujun.Traits; zhujun.Learn; class heavy_cavalry.Pool |
| melee_ward_2 (근접피해감소 2단계) | 1,000 | 통합 → physical_ward_2 | physical_ward_2로 바꿈. 이미 가졌으면 지우고 1,000 환급 | physical_ward_2 | — |
| mengde_notes (신서) | 1,500 | 장비 전용(Cost 0) | 지우고 1,500 환급 | 그대로(장비 전용도 NPC 계획에 둘 수 있음) | zhugexuan.Traits; zhugexuan.Learn; equip mengde_book |
| meteor_strike (봉격 공격) | 1,500 | 장비 전용(Cost 0) | 지우고 1,500 환급 | 그대로(장비 전용도 NPC 계획에 둘 수 있음) | equip meteor_hammer |
| mind_increase (정신력 증가) | 1,000 | 삭제 | 지우고 1,000 환급 | 지움 | — |
| mountain_footing (산악지형보조) | 500 | 통합 → ambush_crit | ambush_crit로 바꿈. 이미 가졌으면 지우고 1,000 환급 | ambush_crit | fazheng.Traits; fazheng.Learn; yanyan.Traits; yanyan.Learn; class ruffian.Pool |
| opening_2 (개전 2단계) | 1,000 | 단계 삭제 → opening | opening로 바꿈. 이미 가졌으면(보통 그렇다) 지우고 1,000 환급 | opening | — |
| palm_wind_2 (장풍 2단계) | 1,200 | 장비 전용(Cost 0) | 지우고 1,200 환급 | 그대로(장비 전용도 NPC 계획에 둘 수 있음) | equip featherless_arrow |
| pierce_2 (찔러공격 2단계) | 700 | 장비 전용(Cost 0) | 지우고 1,000 환급 | 그대로(장비 전용도 NPC 계획에 둘 수 있음) | equip serpent_spear |
| pierce_3 (찔러공격 3단계) | 1,000 | 장비 전용(Cost 0) | 지우고 1,000 환급 | 그대로(장비 전용도 NPC 계획에 둘 수 있음) | equip serpent_spear_2 |
| pursuit_2 (추살 2단계) | 1,000 | 단계 삭제 → pursuit | pursuit로 바꿈. 이미 가졌으면(보통 그렇다) 지우고 1,000 환급 | pursuit | — |
| qinggang_edge (횡베기) | 1,500 | 장비 전용(Cost 0) | 지우고 1,500 환급 | 그대로(장비 전용도 NPC 계획에 둘 수 있음) | equip qinggang_sword |
| range_power_2 (원거리 위력 2단계) | 1,000 | 단계 삭제 → range_power | range_power로 바꿈. 이미 가졌으면(보통 그렇다) 지우고 1,000 환급 | range_power | — |
| range_shot_3 (범위사격 3단계) | 700 | 단계 삭제 → range_shot_2 | range_shot_2로 바꿈. 이미 가졌으면(보통 그렇다) 지우고 1,000 환급 | range_shot_2 | liuye.TraitAt; wuyi.TraitAt |
| ranged_ward (원거리피해감소) | 1,200 | 통합 → shield_art | shield_art로 바꿈. 이미 가졌으면 지우고 1,200 환급 | shield_art | lubu.Learn |
| ranged_ward_2 (원거리피해감소 2단계) | 1,200 | 장비 전용(Cost 0) | 지우고 1,200 환급 | 그대로(장비 전용도 NPC 계획에 둘 수 있음) | lubu.Traits; equip mirror_armor |
| rapid_growth (괄목상대) | 1,000 | 삭제 | 지우고 1,000 환급 | 지움 | item manual_rapid_growth |
| relentless_2 (연전 2단계) | 1,000 | 단계 삭제 → relentless | relentless로 바꿈. 이미 가졌으면(보통 그렇다) 지우고 1,000 환급 | relentless | — |
| resolve_strike (회심) | 1,500 | 장비 전용(Cost 0) | 지우고 1,500 환급 | 그대로(장비 전용도 NPC 계획에 둘 수 있음) | equip xuanyuan_sword |
| rough_terrain_2 (험지이동 2단계) | 700 | 장비 전용(Cost 0) | 지우고 1,000 환급 | 그대로(장비 전용도 NPC 계획에 둘 수 있음) | equip dilu; equip route_map_2 |
| siegecraft_2 (공성 2단계) | 1,200 | 단계 삭제 → siegecraft | siegecraft로 바꿈. 이미 가졌으면(보통 그렇다) 지우고 1,200 환급 | siegecraft | — |
| silk_grace (풍채) | 700 | 장비 전용(Cost 0) | 지우고 1,000 환급 | 그대로(장비 전용도 NPC 계획에 둘 수 있음) | equip silk_robe |
| silk_kerchief (윤건) | 1,000 | 장비 전용(Cost 0) | 지우고 1,000 환급 | 그대로(장비 전용도 NPC 계획에 둘 수 있음) | equip zhuge_kerchief |
| spell_leech_2 (유계 2단계) | 1,500 | 단계 삭제 → spell_leech | spell_leech로 바꿈. 이미 가졌으면(보통 그렇다) 지우고 1,500 환급 | spell_leech | — |
| spirit_prep_3 (기합 3단계) | 1,500 | 단계 삭제 → spirit_prep_2 | spirit_prep_2로 바꿈. 이미 가졌으면(보통 그렇다) 지우고 1,500 환급 | spirit_prep_2 | — |
| swiftness_3 (속공 3단계) | 1,500 | 단계 삭제 → swiftness_2 | swiftness_2로 바꿈. 이미 가졌으면(보통 그렇다) 지우고 1,500 환급 | swiftness_2 | — |
| terrain_craft (지형 조성) | 1,000 | 통합 → spread_2 | spread_2로 바꿈. 이미 가졌으면 지우고 1,000 환급 | spread_2 | class strategist.Pool; class strategist.Plan@40; skill terrain_fire.Requires; skill terrain_water.Requires; skill terrain_earth.Requires |
| trample (칼날바퀴) | 1,000 | 통합 → side_strike | side_strike로 바꿈. 이미 가졌으면 지우고 1,000 환급 | side_strike | class chariot.Pool; class chariot.Plan@60 |
| venom_2 (독공 2단계) | 700 | 단계 삭제 → venom | venom로 바꿈. 이미 가졌으면(보통 그렇다) 지우고 1,000 환급 | venom | — |
| vital_strike_2 (급소 2단계) | 1,000 | 단계 삭제 → vital_strike | vital_strike로 바꿈. 이미 가졌으면(보통 그렇다) 지우고 1,000 환급 | vital_strike | — |
| water_footing (물지형보조) | 500 | 통합 → swim | swim로 바꿈. 이미 가졌으면 지우고 1,000 환급 | swim | class pugilist.Pool |
| weak_point_2 (약점공략 2단계) | 1,200 | 단계 삭제 → weak_point | weak_point로 바꿈. 이미 가졌으면(보통 그렇다) 지우고 1,200 환급 | weak_point | — |

- 표의 "장비 전용(Cost 0)" 행 가운데 요극·회심 같은 장비 전용 특성은 원래 학습 경로가 없어 저장에 있을 일이 거의 없다. 규칙은 일반형(12.2절 4-1)이라 표에 함께 둔다. 제갈현 Learn의 신서는 지운다(6.6절).
- 의미가 바뀌지만 id가 남는 것: 선견 foresight → 군략, 책략지원 scheme_support → 비책, 연속공격강화 double_power → 연속공격지원, 치명타강화 crit_boost → 치명타지원, 응급처치 first_aid → 응급치료, 독려 exhort(1단계가 다섯 책략), 패기 ambition(준비병법 아님), 격파 crush(최대 병법치 20%), 반격피해감소 counter_ward(1단계 50%p), 이동속도 저하 spell_slowness(2단계 신설), 확산 2단계 spread_2(선행 확산만, 지형 조성 포함), 범위사격 range_shot(1단계 십자 선택, 2단계 팔방). 저장의 `Learned`는 그대로 두고 새 효과를 받는다.
- 테스트 코드의 참조는 [codemap.md](codemap.md) 5절.

### 12.2 저장 호환 방침

1. `core/types.go` `RulesVersion` = `"rules-16"`. 콘텐츠 `Version`(game.json `ver5-1`)은 올리지 않는다.
2. `restore()`: `s.Rules == "rules-15"`이면 IncompatibleSave가 아니라 **ChangedContent**를 돌려준다(GUI가 "게임 데이터가 바뀌기 전의 저장입니다. 그래도 불러오시겠습니까?"로 묻고 `RestoreChanged`를 부른다. CLI도 같은 코드를 처리한다). 그 밖의 버전은 현행대로 IncompatibleSave.
3. `RestoreChanged`: `s.Rules == "rules-15"`이면 `migrateV6(d, &s)` 뒤 `s.Rules = RulesVersion`. `s.Checkpoint`도 따로 같은 일을 한다. 그다음 현행 `adaptCharacters`·`adaptStock`.
4. `migrateV6`는 `s.Characters`와 `s.Away`의 각 장수에 대해 순서대로(구현은 5번 병종을 맨 먼저 한다 — 무료 특성을 바뀐 계통으로 판정하려고. "이미 가짐"은 무료 특성·이미 옮긴 결과·원래 목록에서 남을 특성 가운데 같은 무리 같거나 높은 단계, D-682):
   1. **Learned 이관**(목록 앞에서부터, 결과 중복 없음). 일반형 규칙이며 12.1절 표는 그 결과다:
      - x가 catalog `removed`에 있고 `to`가 있으면 x를 `to`로 바꾼다. `to`를 이미 가졌으면(앞에서 바뀐 항목·무료 특성 포함) 지우고 환급. 같은 무리 아래 단계로 가는 "단계 삭제"는 보통 아래 단계를 이미 가지므로 지우고 환급이 된다.
      - x가 `removed`에 있고 `to`가 없으면 지우고 환급.
      - x가 데이터에 있으나 `Cost == 0`(장비 전용)이면 지우고 환급.
      - x가 데이터에도 `removed`에도 없으면 현행처럼 지운다(환급 없음).
   2. **무료 특성**: `FreeTrait(장수)`가 `Learned`에 있으면 지우고 max(ver5 Cost, 1,000) 환급(대비·조준·기합 ver5 Cost 700 → 1,000, 화계 500 → 1,000, 탈취 500 → 1,000, 공격명중률증가 500 → 1,000, 수계 700 → 1,000, 수영 1,500 → 1,500).
   3. **환급액** = max(그 id의 ver5 Cost, 1,000). ver5 Cost는 12.1절 표와 무료 특성의 값이다. 표는 데이터 `assets/data/migration.json`(`Migration.Removed` 삭제 42개의 통합 대상, `Migration.OldCost` 삭제·장비 전용·무료 특성의 ver5 비용)에 두고 특성 데이터가 다시 바뀌어도 고치지 않는다. 엔진 `migrate_v6.go`는 절차만 갖는다(D-680: 엔진 소스에 데이터 이름을 두지 않는 `TestEngineSourceNamesNoGameContent`와 충돌해 처음 안 "migrate_v6.go에 표로 고정"을 바꿈, P-382).
   4. **특성치 보정**: 플레이어 장수(`!Temp && def.Playable`)는 `Points += P`(100). 1절의 시작 점수 차이를 메운다. Temp는 하지 않는다.
   5. **병종**: chariot이면 `def.Class`(이제 pikeman)로 바꾸고, 병종 등급이 레벨에 비해 높으면(`Tier > 0 && Level < PromoteLevels[Tier−1]`) `PromotedAt(def, 병종, 레벨)`으로 내린다. 장비는 뒤의 `adaptCharacters`가 창고로 돌린다. 인수는 돌려주지 않는다.
   6. **NPC innate(`TraitsOverride`)**: `removed`의 `to`로 바꾸거나(없으면 지움) 그대로 둔다. 장비 전용(Cost 0)은 NPC 계획에 있어도 되므로 그대로. 환급 없음, 중복 제거.
5. 현행 `adaptCharacters`의 **Owner 제거를 없앤다**: `unavailable` = 데이터에 없는 id만. 병법서로 배운 장수 전용 특성을 지우지 않는다.
6. 이관은 한 번만 일어난다(버전 표시로 판별). rules-16 저장의 데이터 변경(ChangedContent)은 현행 `adaptCharacters`만 탄다.
7. 기록(History) 재생: `NewFromHistory`는 `RestoreChanged`를 쓰므로 시작 상태가 이관된다. 옛 명령을 새 규칙으로 다시 두면 결과가 달라질 수 있다(재생 도구 한정, 14절 위험).

### 12.3 예시 계산

ver5 저장의 유비(근위병, 25레벨, Points 300, `Learned` = [brace_prep, exhort, exhort_2, chivalry, deputy_appoint, benevolence]):

| 항목 | 처리 | Points |
|---|---|---:|
| 시작 | — | 300 |
| brace_prep | 무료 특성 → 지움, max(700, 1,000) | +1,000 |
| exhort | 유지 | — |
| exhort_2 | 장비 전용 단계 → 지움, max(500, 1,000) | +1,000 |
| chivalry | 통합 → first_aid_2(없음) → 바꿈 | — |
| deputy_appoint, benevolence | 유지 | — |
| 특성치 보정 | +P | +100 |
| 결과 | `Learned` = [exhort, first_aid_2, deputy_appoint, benevolence] | 2,400 |

ver5 저장의 고순(장창병 Tier 1, 30레벨, 창 장비): 병종 pikeman은 이제 Tier 2이고 30 < 40 → `PromotedAt` = 중보병. 창은 창고로. 특성치 +100.

## 13. 범위 밖과 보류 (D-221)

| 항목 | 처리 |
|---|---|
| 황건적·방술사·선술사 계통 개편 | 현행 데이터 유지 |
| 위연 권성 전환 | 보류(D-206) |
| 표시 UI 세부(무료 표시, 학습 창 권장 순서, 자리 수 표시) | 현행 화면 유지. 무료 특성은 `traits`에 들어가므로 칩으로 보인다 |
| 박학·윤건 통합, 제황→명가·원거리피해감소→방패술의 장비 적용 | 하지 않는다 |
| 상서 구휼 강화(대보급·원군) | 하지 않는다(구휼지원 무리는 그대로 남는다) |
| 판매 목록·보상 배치·가격 | 7.2절의 1권 재지정 외 하지 않는다 |
| 이적의 고유 확산 강화, 비책 공유 시 시전 범위 | 일반 규칙(2.3절, 8.1절)대로 |
| 맹달 합류 노드(가상 29장) | 이야기 소관, 건드리지 않는다 |

## 14. 부록 A — 스테이지별 레벨(확인용)

`StageLevel(order) = 1 + round(1.5 × (order − 1))`, 적·AI 동맹은 난이도 보정 +0.15를 더한 `SpawnLevel`. 아래는 배정 확인에 쓴 주요 장수 레벨이다(난이도 공통값 JoinShiftFixed 0.15 기준).

| 장수 | 전투(레벨) |
|---|---|
| 조조 | B02 6, B07 12, B18 38, B25V 51, B27V 49, B27R 59, B36R 78, B42V 80 |
| 허저 | B15 29, B16 31, B18 36, B21 40, B25 44, B25V 45, B26 50, B27R 52, B27V 42, B36R 73, B42V 80 |
| 순유 | B15 29, B25V 45, B27V 42 |
| 주유 | B27R 48, B27V 44, B28R 58 |
| 원소 | B10 23 · 국의 B10 19 · 손견 B02 6, B05 8 · 순욱·곽가 B15 29 |
| 유엽 | B25V 45, B27V 42, B42V 69(범위사격 강화 열림 → PlanSkip) |
| 서황 | B15 29, B18 36, B25V 45 … B42V 74 |

## 부록 A. 명세 이후 보충 (오케스트레이터)

- 신설 5종(전의 battle_will·반전 reversal·승세 victory_surge·허점 exposed_gap·유인 lure, D-166~D-171)은 고정 배정이 없다. 기본 모드: 병법서 `manual_<id>` 5종을 2부 첫 병법서 상점부터 판매(D-300). 무작위 모드: 장비·병법서 추첨 풀 포함. 개편 후 특성 N = 195, 단계 261(학습 가능 232, 장비 전용 29).
- 유인의 Needs 토큰 `knockback`(밀어내기 수단을 가짐: 돌파 등)을 발휘 조건 사전에 더한다.
