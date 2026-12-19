# ver6 육성 개편 — 코드·데이터 지도

> 2026-12-20 게임에 적용됨. 지금 규칙의 기준은 [logic-traits.md](../logic-traits.md)·[logic-growth.md](../logic-growth.md)·[logic-combat.md](../logic-combat.md)·[data-item.md](../data-item.md)·[system-save.md](../system-save.md)이고, 이 문서는 설계 기록이다. 구현 결정(D-6xx)과 어긋나던 곳은 2026-12-20 문서 정리에서 그 결정 번호를 붙여 고쳤다.

작성: 명세(시스템) 역할, 2026-12-19. 규칙 본문은 [rules-systems.md](rules-systems.md)(절 번호 §), 결정은 결정사항.md D-200~D-222. 줄 번호는 워크트리 기준선(5bf4146d + 미추적 파일 29개)의 것이다. 특성별 전투 효과(효과 키, 판정 순서)는 명세(특성)의 `rules-traits.md`가 맡는다. 여기에는 시스템 규칙이 닿는 곳만 적는다.

## 1. 규칙별 지도

| 규칙 (§) | 바꿀 코드 (파일:함수, 줄) | 바꿀 데이터 | 관련 기존 테스트 | 깨질 것으로 예상(이유) |
|---|---|---|---|---|
| 특성치 레벨×100 (§1, D-200) | `internal/core/engine.go:addCharacterAt`(315) `Points: P*(level-1)` → `P*level`; `internal/core/waypoint.go:arrive`(163, 174줄) 같은 식 | game.json `PointsPerLevel` 100(그대로) | `core/campaign_content_test.go`, `story_test.go`, `excluded_level_test.go`, `resortie_test.go`, `away_test.go` | `campaign_content_test` "Yi Ji joins…"(`P*(39-1)` → `P*39`), "the initial roster…"(`Zero` → 100), `story_test TestJoiningOfficerCatchesUpWithTheStory`(1200 → 1300). `excluded_level`·`resortie`·`away`는 차이만 보므로 통과 예상 |
| 정액 비용·괄목상대 삭제 (§2.1·2.5, D-201) | `engine.go:TraitCost`(630) 할인 분기 삭제; `content/content.go Rules`에 `LearnCost int`; `content/validate.go`(55~79줄 특성 검사)에 `LearnCost>0 → Cost∈{0,LearnCost}`, Pool·Learn·Free·병법서 `Cost==LearnCost`; `content/vocab.go` `FxTraitDiscount` 삭제 | traits.json `Cost` 전부(학습 가능 1000, 장비 전용 0), `rapid_growth` 삭제, game.json `Rules.LearnCost: 1000` | `core/trait_stage_test.go` | `TestTraitStageEngineFeatures`(Cost 700·괄목상대 −200 기대). `Cost`를 직접 읽는 `core/api.go:LegalActions`(18줄), `autoplay/prep.go:bestTrait`, `autoplay/variety.go`, `gui/officer_window.go`(350), `gui/ui_kit.go`(987)는 할인이 없어져 `TraitCost`와 같아지므로 고칠 필요 없음 |
| 학습 가능 조건 (§2.2) | `engine.go:learnable`(649): 풀에 무료 특성 무리 추가, self에 무료 특성 추가, `tr.Cost <= 0` 분기는 그대로(Cost 0 제외) | — | `core/core_test.go TestLearningWindow·TestPrerequisitesGateLearning·TestDeputyTraitDoesNotBlockLeaderLearning`(mini 데이터, LearnCost 0) | mini는 LearnCost 0이라 그대로 통과 예상 |
| MinClassTier 식 (§2.3, D-202) | 코드 변경 없음(`learnable`이 이미 본다). 신설 감사 `content/v6_trait_tier_test.go TestV6MinClassTierRule` | traits.json `MinClassTier` 전수 | `content/trait_plan_audit_test.go`(Plan MinClassTier ≤ Tier) | 없음(데이터를 식대로 쓰면) |
| 무료 특성 (§3, D-204) | `content/content.go Class`에 `Free string`; 새 `Data.FreeTrait(class) string` = `Classes[ClassLine(class)[0]].Free`; `engine.go:traits`(540) 본인·부관에 `FreeTrait` 추가; `engine.go:learnable` self·풀; `formation.go:DeputyTraits`(131) 무료 포함; `formation.go:CanLearnTraitOfficer`(254) 이미 가짐 판정; `read_cache.go`(traits 캐시는 `traits()`를 거치므로 자동); `content/validate.go` Free 검증 | classes.json 8개 병종 `Free` | `core/officer_traits_test.go`, `core/trait_rules_test.go` "a held trait is idle…" | `traits()` 결과에 무료 특성이 하나 늘어 정확한 목록을 비교하는 테스트(예: `trait_stage_test` "expected only highest stage brace_prep_2 active")가 바뀔 수 있음 |
| 병종 경로·전차대 폐지 (§4, D-205) | 코드 변경 없음. `content/spawn.go:PromotedAt`(44)·`ClassLine`·`PromotedFrom`이 그대로 처리 | classes.json(chariot 삭제, pikeman Tier 2·Bonus·Move·MPBase, heavy_infantry.Promotes, horse_archer·horse_crossbow 공격, 28개 Pool·Plan), characters*.json Class 7명, stage42v.json Spawn Class 1곳, mapeditor.json chariot | `content/promotes_test.go`, `class_pools_test.go TestDeprecatedClassesAreOutOfUse`, `core/close_shot_test.go`(pikeman을 근접 병종으로만 씀) | `content/officer_palette_test.go TestOfficerPaletteDistinction`·`faction_colors_test.go`(7명 그림이 전차대 → 장창병·중보병) 위험. `close_shot_test` 통과 예상 |
| 일반병 계획 (§5, D-207) | 코드 변경 없음 | classes.json `Plan` 28개 | `content/trait_prerequisite_audit_test.go TestClassPlannedTraitPrerequisites`, `trait_plan_audit_test.go TestOfficerTraitsDataPlanAndNeeds`, `class_pools_test.go` | `content/officer_traits_data_test.go TestRuffianLineTeachesMountainFooting`·`TestLifeStealIsAvailableToPugilistAndOutlaw`(의적 풀에서 심공 빠짐)·`TestOfficerTraitDecisions/spells…`(상서 풀에 지형정비 없음); `spell_roots_test.go TestSpellRootsAreLearnableAndTaught`(혼란을 가르치는 병종이 없어짐) |
| 장수 배정·PlanSkip (§6, D-208~D-213) | `content/content.go Character`에 `PlanSkip []string`; `content/spawn.go:PlannedTraits`(118) 병종 계획을 더할 때 `PlanSkip` id 건너뜀; `validate.go`(230~244줄) PlanSkip id 존재 검사 | characters.json·characters_story.json 151명(배정 142 + 배정표 밖 7(동탁·목순 포함) + 템플릿 2), stage27r.json 조조 Spawn.Traits 삭제 | `trait_prerequisite_audit_test.go` 4종, `character_traits_learn_test.go`, `core/npc_deputy_test.go`, `core/officer_traits_test.go TestTraitAtLevels` | `TestOfficerLearnContainsTraitsAndTraitAt`(제갈현 신서가 Cost 0이 되어 Learn에서 빠짐 → 시험에 "Cost 0 제외" 추가 필요), `officer_traits_data_test.go TestFazhengLearnsMountainFooting`, `core/officer_traits_test.go TestTraitAtLevels`(조조 TraitAt), `npc_deputy_test TestCaoCaoAmbitionAndDeputy`(패기 2단계 삭제) |
| 병법서 (§7, D-216) | `formation.go:CanLearnTraitOfficer`(254): 고유 계획 검사·`TraitIdle` 검사 삭제, "같은 무리 같거나 높은 단계를 본인이 가짐"으로 교체(`Learned`·무료·innate, `HasTraitOrHigher`); `learnTraitAway`(232) 그대로; `content/validate.go`(212줄) learn_trait의 Trait이 `Cost==LearnCost`·Stage≤1 | items.json `manual_rapid_growth.Trait` = erudition | `core/learn_trait_item_test.go` 2개, `core/shop_advert_test.go`, `content/stock_test.go` | `TestManualAutoMetaNeedsAndRandomizer`(이름 "병법서·선견" → "병법서·군략", 유비 기사 거부 → 허용, 무작위 병법서 선행 없음 → 허용). `TestLearnTraitConsumableItem` 통과 예상 |
| 부관 공유 (§8, D-217) | `engine.go:traits`(540) 부관 무료 특성; `engine.go:fxOf`(584) `FxStatIncrease` 부관 합산 분기(594~613줄) 삭제; `read_cache.go`(약 70~92줄) 같은 분기 삭제; `formation.go:attributes`·`DeputyBlend` 그대로 | — | `core/class_reform_test.go TestFormationAndDeputyStatIncrease`, `core_test.go TestDeputyBlend·TestDeputyNeedsTheAppointTrait`, `traits_test.go TestDeputySharesExperience` | `TestFormationAndDeputyStatIncrease`(0.2 → 0.1), `gui/uidemo_deputy_trait.go`(attack_increase와 "합산" 화면을 시연, 테스트는 아니나 데모가 깨짐) |
| 무작위 (§9, D-218) | `content/randomize.go:ForRandom`(111) 재작성: `costBand` 삭제, `randomizeOfficerList`·`pickOfficerChain` 교체, 새 `standalone`·`elementPaths`·`ensureElement`; Owner 병법서 분기(193~223줄). 연전·필살 제외 목록은 `random_seeds.json` `RandomSeeds.ExcludedUniques`(D-681) | — | `content/randomize_test.go TestForRandomRules`, `content/trait_stage_test.go TestTraitStagesAndRules`(무작위 부분), `core/learn_trait_item_test.go`, `core/randomize_test.go` | `TestForRandomRules` "officers keep count…"(Learn 개수 = 4 + wield, 계열 풀 판정 방식), `TestManualAutoMetaNeedsAndRandomizer`(선행 없는 병법서 기대). `core/randomize_test.go`는 내용 확인 필요 |
| 경험치 (§10, D-219) | `internal/core/combat.go:castSpell`(1253): `apply` 안의 `e.xp(u.Character, e.supportXP(u, q))`(약 1389~1392줄)와 `for _, q := range struck { … e.actionXP(u, q, true, …) }`(약 1418~1424줄)를 대상별 단일값 모으기로 바꾸고 시전 끝(연환 처리 뒤)에 한 번 지급; `Prep` 기술이면 지원 경험치 0; `growth.go`에 `areaXP(singles []int) int` | game.json `Rules.ExpAreaShare: 0.3`(content.Rules 새 필드), skills.json `snipe`·`first_aid` `Prep: true`, `ambition` `Prep` 삭제 | `core/trait_stage_test.go TestPrepSkillLevelUpDefersLearningUntilTurnEnds`, `core/defense_xp_test.go`, `traits_test.go TestAssistEarnsItsOwnExperienceAndFall`, `core/merit_test.go` | `TestPrepSkillLevelUpDefersLearningUntilTurnEnds`(대비로 레벨업하던 전제가 사라짐 → 일반 공격 레벨업으로 바꿔 `PendingLearning`을 시험), `officer_traits_test.go "패기 is a spell…"`(준비병법 → 행동 소모), mini 데이터의 범위 책략 경험치 단정이 있으면(ExpAreaShare 0이면 현행) 통과 |
| 장비 조율 (§11, D-203) | 코드 변경 없음 | traits.json: catalog.json `learnable: false` 29단계 `Cost 0`(exhort_2·exhort_3·brace_prep_3·focus_3·palm_wind_2(palm_range만, palm_melee 없음 — D-307)·crush_2(새 효과)·dash_2·rough_terrain_2·ranged_ward_2·armor_pierce_2·half_cost_2·pierce_2·pierce_3·evade_up_3 + 장비 전용 특성 16개), `removed` 42개 삭제(ranged_ward_2·evade_up_3의 Requires도 지움); skills.json `swift_wit`·`uplift`·`forced_march` Requires exhort, `rally` exhort_2, `fortify_line` exhort_3, `terrain_fire`·`terrain_water`·`terrain_earth` spread_2 | `core/trait_stage_test.go TestReformSupersededStage1SkillsHidden`, `content/trait_stage_test.go`(대비 무리 3단계), `core/b24_bowang_test.go`(절영 dash_2), `core/traits_test.go`(crush_2 목록) | `TestReformSupersededStage1SkillsHidden`·`TestTraitStageEngineFeatures` 등 `core/trait_stage_test.go`(ambition_2·aim_prep_3·spirit_prep_3·swiftness_3·range_shot_3·relentless_2·deadly_2 삭제, pierce_2·pierce_3 학습 불가, exhort_2 의미), `traits_test.go`의 liaolai·deadly_2·crush_2 목록 단정(622줄, deadly_2 삭제)·terrain_craft 사용(567줄), `tier2_traits_test.go "trample…"`(칼날바퀴 삭제)·"double_power boosts 2nd strike share by +50%p"(연속공격지원 개편) |
| 이관 (§12, D-220) | `core/types.go` `RulesVersion = "rules-16"`; `core/api.go:restore`(530) rules-15 → ChangedContent; `api.go:RestoreChanged`(428) rules-15이면 `migrateV6`(본체·Checkpoint); `api.go:adaptCharacters`(471) `unavailable`에서 Owner 조건 삭제; 새 `core/migrate_v6.go`(`migrateV6` 절차; 이관표·ver5 Cost 표는 데이터 `assets/data/migration.json`, D-680); `cmd/srpg-cli/main.go`(65줄) ChangedContent 처리 확인 | — | `core/restore_lenient_test.go`, `core/chronicle_test.go`, `storage/migrate_test.go`, `session/session_test.go`, `core_test.go TestSaveRoundTripThroughJSON` | 저장 고정값(fixture)에 rules-15가 없어(grep 결과 types.go와 history.md뿐) 기존 테스트는 통과 예상. 새 테스트 필요 |

## 2. 새 필드·상수

| 이름 | 위치 | 값·뜻 |
|---|---|---|
| `Rules.LearnCost int` | `content/content.go Rules`, game.json | 1000. 0이면 현행(특성별 Cost) |
| `Rules.ExpAreaShare float64` | 같음 | 0.3. 0이면 현행(대상마다 전액) |
| `Class.Free string` | `content/content.go Class`, classes.json | 계통 첫 병종의 무료 특성 id |
| `Character.PlanSkip []string` | `content/content.go Character`, characters_story.json(유엽) | NPC 병종 계획에서 뺄 정확한 id |
| `Data.FreeTrait(class string) string` | `content` | `Classes[ClassLine(class)[0]].Free` |
| `RulesVersion` | `core/types.go` | "rules-15" → "rules-16" |
| `migrateV6(d, *State)` | 새 `core/migrate_v6.go` | §12.2 절차. 이관표는 코드가 아니라 데이터 `assets/data/migration.json`(D-680, 아래 `Data.Migration`) |
| `Data.Migration{Removed, OldCost}` | `content/content.go`, `assets/data/migration.json` | 구현 추가(D-680): 삭제 42개 → 통합 대상, 삭제·장비 전용·무료 특성의 ver5 비용. `validate.go`가 Removed 키 부재·대상 존재를 본다 |
| `RandomSeeds.ExcludedUniques` | `content/randomize.go`, `assets/data/random_seeds.json` | 구현 추가(D-681): 무작위 고유 후보에서 빼는 무리(연전·필살) |
| `Skill.Support` | `content/content.go`, skills.json | 구현 추가(D-646): 아군지원이 넓히는 책략(독려 계열 일곱·각성·대각성), Needs 토큰 `spell:support` |
| `Unit.Comeback` | `core/types.go` | 구현 추가(D-641): 재기 누적(회복한 병력 합, 최대 병력까지). 저장 검사 0 ≤ Comeback ≤ 최대 병력 |
| `areaXP(singles []int, share float64) int` | `core/growth.go` | `max + round(share × (sum − max))` |
| (시험용) `Engine.pinned map[rollKind]int` | `core/engine.go` | 4절 |

## 3. 테스트 하네스가 쓸 수 있는 기존 도우미

| 도우미 | 위치 | 쓰임 |
|---|---|---|
| `data(t)` | `core/core_test.go:15` | `internal/testdata/mini` 로드(LearnCost·ExpAreaShare 0 → 현행 규칙). 특성 75개는 시험용 id(`crit_t`, `twice` 등) |
| `battle(t)` | `core_test.go:31` | mini 시나리오로 전투 시작(시드 17) |
| `arena(t)` | `core_test.go:54` | 전투에서 hero(5,6)와 boss(6,6)만 남김, `e.unchecked = true`(Apply의 복원 검사 생략) |
| `with(e, id, traits...)` | `core_test.go:66` | `Learned`에 특성 추가 |
| 합성 특성 주입 | `guard_traits_test.go:12~25` 패턴 | `e.data.Traits["x_t"] = content.Trait{Effects: map[string]float64{…}}` 로 효과 키 하나만 가진 특성을 만들어 `with`로 붙인다. 계수 단위 검사에 가장 좋다 |
| `resetActions(u)` | `core_test.go:701` | 같은 전투에서 반복 공격 |
| 실제 데이터 | `content.Load("../../assets/data")` | 로드 약 1.7초. 테스트마다 새로 읽어야 `e.data`를 고쳐도 다른 테스트에 번지지 않는다. `NewAtWith(d, seed, "<노드>", "<난이도>", Start{Level: n})`로 원하는 전투·레벨에서 시작(`learn_trait_item_test.go`) |
| 순수 계산 함수 | `combat.go` | `damage`/`damageAt`(48·52), `hitChanceFor`(207), `critForced`(278), `critChance`(312), `doubleChance`(320), `blowDamage`(435), `effectiveHit`(417)·`effectiveCrit`(448)·`effectiveDouble`(468) — 난이도 편향 |
| 경험치 계산 | `growth.go` | `actionXPAmount`(27), `supportXP`(66), `levelFactor`(47), `xp`(75, 부관 분배), `flushXP`(103). 결과는 `Result.Events`의 `experience`·`level` 이벤트와 `state.Merit.XP` |
| 학습 | `engine.go`·`growth.go` | `Learnable(id)`, `TraitCost(id, t)`, `CanLearn`, `CanLearnTraitOfficer(item, id)` |
| 부관 | 상태 직접 | `e.char(id).Deputy = "<부관 id>"`; `DeputyStats(actor, target)`, `DeputyBlend` |
| 저장 | `api.go` | `e.Snapshot()` → JSON → `Restore`/`RestoreChanged`. 이관 시험은 `Rules: "rules-15"`인 State를 만들어 `RestoreChanged` |
| 무작위 | `content` | `d.ForRandom(content.RandomOptions{Seed, Enemies})`는 Data만 돌려주는 순수 함수 |

### 3.1 난수가 굴러가는 방식

- `Engine.rand(n)`(`engine.go:510`): `state.RNG`에 0x9e3779b97f4a7c15를 더하고 splitmix64로 섞어 `z % n`. 상태에 저장되므로 `Snapshot` 전후로 재현된다.
- 물리 공격 한 번(`attackOn`, combat.go:635)의 순서: ① 연타 판정 `rand(100)`을 **먼저** 한 번(강제 연타·`Strikes>1`이면 굴리지 않음, 조준 대상 기준) → ② 대상마다 첫 타격 `strike`(492): 명중 `rand(100) < effectiveHit` → 명중이면 치명 강제(`critForced`) 아니면 `rand(100) < effectiveCrit` → ③ 연타면 둘째 타격도 같은 순서. 반격·협동·호위·요극은 각자 `strike`를 부른다.
- 책략(`castSpell`, 1253): 대상마다 `strike`(명중·치명) 또는 상태 책략의 명중 `rand(100)`(1303줄). 날씨 번짐도 `rand(2)`(weather.go:211)를 쓴다.
- 명중 고정: `e.data.Rules.HitFloor = 100`, `HitCeil = 100`이면 물리 명중이 100%다(`hitChanceFor`의 clamp). 책략은 `SpellFloor/SpellCeil`. 0으로 두면 빗나감 고정(단 `confused`·`ward` 분기는 그 앞에서 결정).
- 자연 치명·연타율: `Rules.Crit`·`Rules.Double` `{Base, Per, Max}`. `Max = 0`, `Base = 0`이면 특성 가산분만 남는다.
- 난이도 편향: `HitBias`·`LuckBias`가 있는 난이도(casual·easy·normal)는 명중·치명·연타를 바꾼다. 정확한 값을 볼 때는 `hard`(편향 없음, XPPct 80) 또는 난이도가 없는 mini 데이터(기본 `{normal, XPPct 100}`)를 쓴다.

## 4. 명중·치명타·연타를 따로 고정하는 최소 이음매 (제안)

현행 순서 대기열(`rand` 호출 순서)에 기대면 시험이 순서 변경에 깨진다. 판정 종류별 고정값을 둔다.

```go
// engine.go — 상태(State)에 넣지 않는 시험용 필드. nil이면 아무 일도 하지 않는다.
type rollKind uint8
const (rollHit rollKind = iota; rollCrit; rollDouble; rollSpellHit; rollOther)
pinned map[rollKind]int   // 값 v(0~99): 그 종류의 판정은 rand를 굴리지 않고 v를 쓴다

func (e *Engine) roll(k rollKind, n int) int {
    if v, ok := e.pinned[k]; ok { return v % n }   // RNG를 진행시키지 않는다
    return e.rand(n)
}
```

- 바꿀 호출: `combat.go` 508줄(명중 → `rollHit`), 514줄(치명 → `rollCrit`), 640줄(연타 → `rollDouble`), 1303줄(상태 책략 명중 → `rollSpellHit`). 그 밖은 `rand` 그대로.
- 시험 도우미: `func pin(e *Engine, k rollKind, v int) { if e.pinned == nil { e.pinned = map[rollKind]int{} }; e.pinned[k] = v }`.
- 쓰임(검증설계 대표 사례): `pin(e, rollDouble, 95)` → 연타 확률 합계가 95 초과일 때만 둘째 타. `pin(e, rollHit, 0)` → 확률이 0보다 크면 명중. `pin(e, rollCrit, 99)` → 확률 100% 이상일 때만 치명.
- 확률 자체는 순수 함수로 검사한다. 7절 채택안(자연분 0~70% 뒤 특성 %p 합산, 100% 이상 항상 성공)을 검사하려면 `critChance`·`doubleChance`를 `naturalCrit(u, v)`(0~70로 자름) + `critBonus(u, v, s)`(%p 합) 두 함수로 나누는 것을 권한다(명세(특성) 구현 몫). 나눈 뒤에도 `critChance = 강제 ? 100 : natural + bonus`.
- 피해 계수는 `blowDamage(u, v, s, blow{share: …, second: …}, crit)`로 실제 공격 없이 계산한다(둘째 타 계수, 반격 계수).

## 5. 테스트 코드의 id 참조 (지우거나 바꾸는 id)

| id | 참조하는 테스트 | 처리 |
|---|---|---|
| rapid_growth | `core/trait_stage_test.go:56`, `content/stock_test.go:123`(아이템 id만) | 앞은 고침, 뒤는 그대로(아이템 id 유지) |
| grass_footing | `core/grass_footing_test.go`(합성 특성, 효과 키 `grass_factor`만 씀) | 효과 키를 vocab에서 지우지 않으면 통과 |
| mountain_footing | `core/officer_traits_test.go` 산악지형보조 2개, `content/officer_traits_data_test.go` 2개 | 고침(난전 통합) |
| trample | `core/tier2_traits_test.go` | 고침(횡격 통합) |
| chivalry | `core/trait_rules_test.go:135` | 고침(응급치료 2단계) |
| terrain_craft | `core/traits_test.go:567` | 고침(확산 2단계) |
| ranged_ward | `core/guard_traits_test.go`(합성 `ranged_ward_t`) | 통과 |
| swiftness_3, aim_prep_3, spirit_prep_3, ambition_2, range_shot_3 | `core/trait_stage_test.go:307~317` | 고침(삭제) |
| brace_prep_3, focus_3, exhort_2 | `core/trait_stage_test.go`, `content/trait_stage_test.go` | 남는 id(Cost 0)라 대개 통과. exhort_2가 rouse를 지키는 단정은 통과 |
| ambition_2 | `core/officer_traits_test.go`, `npc_deputy_test.go` | 고침 |
| crush_2, deadly_2 | `core/traits_test.go:622` | crush_2는 남는 id(Cost 0), deadly_2는 삭제 → 단정 고침 |
| relentless_2, deadly_2, pierce_2, pierce_3 | `core/trait_stage_test.go` | 연전·필살 2단계 삭제, 찔러공격 2·3단계 학습 불가 → 고침 |
| dash_2 | `core/b24_bowang_test.go:159` | 통과(절영 그대로) |
| pikeman | `core/close_shot_test.go` | 통과 예상 |
| foresight, "선견" | `core/learn_trait_item_test.go`, `core/guard_traits_test.go`(합성), `content/stock_test.go` | 이름 단정만 고침 |
| attack_increase | `gui/uidemo_deputy_trait.go`(테스트 아님) | 데모를 순발력 증가로 바꾸거나 데모 설명을 고침 |

## 6. 기준선에서 이미 실패하는 테스트 (개편과 무관)

`result/20261219/20261219-ver6-growth-impl/baseline/` 기록. 개편 전후 비교에서 빼고 본다.

- content: `TestDuelCutInPortraitsExist`(이통 컷인), `TestEveryStageNamesItsAITurnArmies/B42V`, `TestShopsKeepWhatWasSoldBefore`(explore37r_fancheng), `TestWaypointActs`.
- core: `TestCampaignPlaysThroughWithEveryBonusObjective`·`…NoBonusObjective`(전투 목록 기대값), `TestCoalitionArrivalAndControl`, `TestHiddenDifficultyCombatBiases`(LuckBias 편향 2개), `TestExcludedOfficersGainOneLevelOnVictory`, `TestSpawnOverrides`.
- duel `TestDuelRoundsFollowTheMightGap`, gui `TestBattleZoomOutToCanvas`(B28V nil 패닉), sprite `TestRenderMatchesExporter`.

## 7. 데이터 변경 체크리스트(구현 순서 권장)

1. content 필드(LearnCost·ExpAreaShare·Free·PlanSkip)와 검증 → mini 데이터로 기존 테스트 통과 확인.
2. traits.json(명세(특성) catalog.json 기준) → Cost·MinClassTier·장비 전용 Cost 0·삭제 단계 제거. skills.json Requires·Prep.
3. classes.json(§4·§5) → characters*.json(§6, rules-systems.md 표에서 기계적으로 생성) → stage27r·stage42v·mapeditor·items.
4. 엔진(§1·§3·§7·§8·§10) → 무작위(§9) → 이관(§12).
5. `make test-design` → `make test-bug` → 대표 전장 `make test-balance`(예: B10·B15·B27R·B36R·B42V, rule 플레이어). 승률은 규칙 정답과 분리해 기록한다.

## 8. 가장 위험한 부분

1. **명세(특성)와의 id·단계 불일치**: 이 지도와 rules-systems.md는 2026-12-19 catalog.json(장비 전용 29단계, 삭제 42개, minTier = D-202 식, 확산 2단계 선행 없음)에 맞췄다. catalog가 다시 바뀌면 도독 Plan 감사·장비 기술 선행·이관표·장수 표(생성 스크립트 `result/…/spec-systems-gen/`)를 함께 다시 만든다.
2. **장수 151명 데이터 일괄 교체**: 손으로 옮기면 감사 4종(선행·중복·Learn 포함·Needs)이 대량으로 깨진다. rules-systems.md 6절 표에서 스크립트로 생성하고, 생성 직후 `make test-design`을 돌린다.
3. **저장 이관**: rules-15 저장이 ChangedContent 경로로 들어가야 열린다. 본체·Checkpoint 이중 적용, 환급의 중복(통합 대상이 무료 특성과 겹치는 경우), Away 장수 누락을 시험으로 막는다. History 재생은 결과가 달라질 수 있다.
4. **무작위 모드 재작성**: 시드 결정성·standalone 판정·경로별 수계·지계 보완은 순회 순서에 민감하다. 같은 시드 두 번 비교와 여러 시드(예: 40개) 성질 시험을 같이 둔다.
5. **전투 균형과 AI**: 비용 정액화·무료 특성·장수 계획 교체·전차대 폐지·노기병 공격 하향이 한꺼번에 들어간다. 학습형 AI 가중치(`docs/tools-ai-*-weights.json`)는 옛 특성 분포로 학습되어 있다. 스프라이트 팔레트 감사(장창병 그림을 쓰게 되는 7명)도 함께 본다.
