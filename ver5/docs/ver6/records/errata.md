# 정오표 (동결 뒤 예상값·사례 준비 변경, append-only)

동결 사본(`expected/`·`tests/`·`SHA256-*.txt`)은 그대로 둔다. 워크트리 `ver5/internal/core/testdata/v6/`·`v6_*_test.go`의
변경만 여기 적는다. 예상값 변경은 독립 검증 역할만, "구현 전에 내려진 설계 결정이 사례에 반영되지 않음" 또는
"손계산이 기획서·명세와 모순"을 근거로 한다. 사례 준비(setup)의 결함은 예상값을 바꾸지 않고 준비만 고친다.

- 해시 형식: 아래 각 항목의 `SHA256-after` 줄은 `<sha256>  <파일>`(testdata/v6 또는 core 기준 경로). `v6status.py`는
  동결 해시가 다르면 이 파일의 마지막 `SHA256-after` 값과 대조한다.

## E-1 S-11-3 palm_wind_2 예상값 (2026-12-19, 독립 검증(중간)) — P-300
- 종류: **예상값 변경(정오표)**
- 변경 전: `expect.palm_wind_2 = {"palm_melee": 1, "palm_range": 2}` (calc "몰우전 장풍 2단계에 palm_melee 1을 다시 적음")
- 변경 후: `expect.palm_wind_2 = {"palm_range": 2}` (calc에 정오표 표시)
- 근거: 오케스트레이터 결정 **D-307**(동결 전, D-3xx 최우선) "몰우전 = 거리 2 원거리 물리 공격 유지, **palm_melee를 2단계에
  더하는 명세의 데이터 보정은 하지 않는다**". 동결 명세 rules-traits.md 1.3 장풍 절(1128·1130행)도 D-307대로 "palm_melee 보정은
  하지 않는다"로 갱신되어 있다. 같은 결정으로 C-palm_wind-3·E-ranged_ward-3은 동결 전에 다시 손계산했으나 S-11-3만 빠졌다
  (구현 전에 이미 내려진 설계 결정이 사례에 반영되지 않음). rules-systems.md 11.2·rules-traits.md 4.3 표·catalog fx에 남은
  palm_melee는 D-307 이전 문구다.
- 확인: `go test ./internal/core -run 'TestV6S_Equipment/S-11-3'` PASS. 데이터 traits.json palm_wind_2 Effects = {palm_range 2}(D-601).
- SHA256-after: 81f9256d1f8430f7ac07d57f3120c6c93a023b7209bc33422fd14c6fbc30a1cf  expected-S.json

## E-2 S-6-3 own_at 비교 (2026-12-19, 독립 검증(중간)) — P-302
- 종류: **준비(비교) 수정, 예상값 불변**
- 변경: `v6_s_classes_test.go` S-6-3의 own_at 단정 `oa.Strs(lv)` → `v6sSorted(oa.Strs(lv))`. `own()`이 실제 값을 정렬해 돌려주는데
  S-6-3 예상값은 계획 순서(심공·호위·철갑·호운)라 둘 이상인 레벨이 데이터와 무관하게 실패했다. 같은 `own()`을 쓰는 S-6-4는
  예상값을 정렬해 두었다. 레벨별 구성이 순서를 이미 정하므로(15 [심공], 16 [심공, 호위] …) 집합 비교로 잃는 검사는 없다.
- SHA256-after(테스트): 9119cd733afc5455d60fdced414859c98e7bb29885d1d7d57eeee5ebf3d8dfe3  v6_s_classes_test.go

## E-3 A-pursuit-1 대상 병력 (2026-12-19, 독립 검증(중간)) — P-320
- 종류: **준비 수정, 예상값 불변**
- 변경: `v6_a_coeff_test.go` A-pursuit-1 `setHP(d, 최대/4)` → `setHP(d, 최대/3)`. 최대 3,420에서 최대/4 = 855는 기대 피해
  floor(660 × 1.3) = 858보다 작아 타격이 남은 병력(855)에서 잘렸다. 최대/3 = 1,140도 병력×2 ≤ 최대(추살 조건)라 사례의 뜻은 같다.
  expected의 setup 문구("병력 = 최대/4")는 동결 파일이라 그대로 두고 여기서 고친다.
- SHA256-after(테스트): b6055c34749d67578a0c886e70034da2b970a6d728697df668891c16c775b63d  v6_a_coeff_test.go

## E-4 A-gallop-3 대상 순발 (2026-12-19, 독립 검증(중간)) — P-321
- 종류: **준비 수정, 예상값 불변**
- 변경: `v6_a_pierce_test.go` A-gallop-3의 d에 `Equip: war_horse`(군마, Bonus 순발 +1, 특성 없음). 사례 손계산은 "장창병끼리라
  자연 명중 80 → 첫 타 98"인데 a의 청룡언월도 Bonus [3,0,0,1,0,0]로 순발비가 1을 넘어 자연 명중 81.49·첫 타 99.49가 되었다.
  이때는 어느 정수 난수(0~99)도 첫 타를 빗나가게 하지 못해 경계(P−1/P) 자체가 성립하지 않는다(구현 2가 제안한 "난수 99에서
  [miss, miss]"도 99 < 99.49라 틀림). 대상에게 같은 순발 +1을 주면 순발비 1·자연 명중 80으로 사례의 전제가 맞고, 방어력·특성은
  그대로라 관통·K 단정(대조 Bw도 같은 준비)도 그대로다. expected setup 문구는 동결 파일이라 그대로 둔다.
- SHA256-after(테스트): 671ca7029a225fb6295744b7c7b145bc49b73af66aae7ff3fe151805777db87e  v6_a_pierce_test.go

## E-5 하네스 변경(영역 X 허용, 값 영향 없음) (2026-12-19 22:49, 테스트 설계(보충 X)) — D-310·D-520
- 종류: **하네스 변경, 예상값·검사 논리 불변**
- 변경: `v6harness_test.go` TestV6Coverage — id 정규식 `[A-ES]` → `[A-ESX]`, 영역 X는 특성 영역 검사·특성별 집계를 건너뛰고 catalog 존재만 확인, 상대 비율 보고 목록에 X. 기존 사례의 비교 값·검사 논리는 바뀌지 않는다(수정 전후 TestV6Coverage 출력 동일: 699사례·195종·끊긴 연결 0).
- 근거: 오케스트레이터 결정 D-310(보충 사례 expected-X.json), 승인한 최소 수정안(D-520).
- SHA256-after(테스트): 9ada31fe2d1436f45fcec8b461ee1dce26e3e29de741037cf8215082d57cdf10  v6harness_test.go

## E-6 B-battle_will-2/double a의 병력 (2026-12-20, 독립 검증(최종)) — P-340
- 종류: **준비 수정, 예상값 불변**
- 변경: `v6_b_heal_test.go` B-battle_will-2 double 변형만 공용 setup 대신 같은 준비를 풀어 쓰고 a에 `Stats {50,50,50,50,50,100}`(매력 100). 잃은 병력 1,000·d(매력 120)·고정 난수(치명 0·연타 0)는 그대로.
- 근거: 고정 난수는 전장 전체에 걸려 d의 반격도 치명·연타가 된다. 기본 a(최대 2,019, 병력 1,019)는 반격 두 타(660 + 남은 359)에 퇴각해 "보유자가 퇴각했으면 없음"(rules-traits.md 1.2 전의)으로 회복이 없다. 사례의 뜻은 "한 행동의 여러 치명에도 회복 한 번"이고 사례 식(`hp − 반격 피해 + 1×floor(최대×0.1)`)이 a의 생존을 전제한다. setup 문구는 a의 매력을 정하지 않았다(하네스 기본값 50). 매력은 병력에만 닿아 a의 공격 두 타·치명 판정은 그대로.
- 확인: `go test ./internal/core -run 'TestV6B_BattleWill'` PASS(no_crit·double·counter_only, B-battle_will-1·3).
- SHA256-after(테스트): 0db536be15cdc05b035fe911631fb87bdd58eea7fd176cb6bc7b7eb9a8dacc84  v6_b_heal_test.go

## E-7 B-virtue-2 부동소수 같음 비교 (2026-12-20, 독립 검증(최종)) — P-341
- 종류: **비교 수정, 예상값 불변**
- 변경: `v6_b_buff_test.go` B-virtue-2 마지막 단정 `assert.Equal(0.05×kinds, heal_ratios[0])` → `assert.InDelta(…, 1e-9)`.
- 근거: 이 단정은 엔진 값이 아니라 예상값 JSON 안의 두 수(종류 3 × 5% = 0.15)의 일관성을 본다. 0.05×3 = 0.15000000000000002라 어떤 구현에서도 성립하지 않는다. 엔진 단정(heal 사건 [floor(최대×0.15)×2]·병력 변화·at4000 표)은 그대로.
- 확인: `go test ./internal/core -run 'TestV6B_VirtueSpread'` PASS.
- SHA256-after(테스트): 7d26c175a6e120af7bceef5e65ea18f0dbd27996b04cc2aeb54fa303f0320c5b  v6_b_buff_test.go

## E-8 E-medicine-3 대상 d의 병력 (2026-12-20, 독립 검증(최종)) — P-381
- 종류: **준비 수정, 예상값 불변**
- 변경: `v6_e_spell_test.go` E-medicine-3의 d에 `Stats {50,50,50,50,50,120}`(매력 120, 최대 병력 3,420).
- 근거: 기본 d(Lv20, 최대 2,019)는 재기 첫 타 floor(B × (1 + 2,294/최대)) = 2,147보다 병력이 적어 피해 사건이 2,019로 잘렸다(P-320·E-3과 같은 성격). 매력은 병력에만 닿고 방어·정신은 그대로라 대조 B(회복 전 rawDamage)도 같다. setup 문구 "적 d (7,6)"은 능력치를 정하지 않았다.
- 확인: `go test ./internal/core -run 'TestV6E_HealPaths'` PASS(회복 2,294·재기 첫 타 모두).
- SHA256-after(테스트): 41c68e4f41c17c3f3c03130cbea34702cd326464e7fdcd38de2d9ac28fe3b68b  v6_e_spell_test.go

## E-9 S-10-4 준비병법 목록에 팔방격 (2026-12-20, 독립 검증(최종)) — P-380
- 종류: **예상값 변경(정오표)**
- 변경 전: `expect.prep` 13종(aim, brace, counter, cross_shot, deadly_prep, first_aid, focus, guard, penetrate, relentless_prep, snipe, spirit, swiftness_prep)
- 변경 후: 위 13종 + `square_shot`(팔방격) = 14종. `ambition_prep: false` 그대로. calc에 정오표 표시.
- 근거: 동결 전 결정 **D-141**("2단계 + 팔방격 준비(병법치 24, 십자 40%·대각 30%) … skills.json square_shot 신설"), 동결 명세 rules-traits.md 1.4 범위사격 2단계 "+ 준비병법 팔방격"·4.3 skills.json 행 "새 준비병법 팔방격(square_shot …)", 동결 rules-systems.md 10.1절 "명세(특성)가 준비병법 목록을 바꾸면 `Prep` 플래그가 기준이다". 사례는 10.1절의 기획서 13종 문장만 옮겨 명세(특성)가 더한 준비병법을 빠뜨렸다(구현 전에 내려진 설계 결정이 사례에 반영되지 않음 + 손계산이 명세와 모순). 팔방격은 사방격과 같은 준비병법이라 Prep이 아니면 쓴 뒤 공격할 수 없어 기술 자체가 성립하지 않는다.
- 확인: `go test ./internal/core -run 'TestV6S_Experience'` PASS.
- SHA256-after: 1014bc35a5e57df1826fef5d8851381fe36000951cc7208680129ef9ce6c0493  expected-S.json

## E-10 expected-X.json에 보충 사례 X2 11건 덧붙임(기존 20사례 불변) (2026-12-20 01:57, 테스트 설계(보충 X2)) — D-530·P-241
- 종류: **사례 추가, 기존 예상값·준비 불변**
- 변경: `testdata/v6/expected-X.json` 끝에 X2 11사례(X-exposed_gap-1·2, X-reprisal-1~3, X-sources-1·2, X-relief_support-1, X-comeback-1·2, X-encourage-1). 앞 20사례는 `frozen/supplement/expected-X.json`과 같다(생성기 tests-X2/gen_expected_x2.py가 확인). 테스트 새 파일 v6_x_scope·sources·aim_test.go. 사본 `frozen/supplement2/`, 해시 `frozen/SHA256-supplement2.txt`.
- 근거: 하네스가 별도 파일(expected-X2.json)을 받지 못함(P-241) — 하네스를 고치지 않는 방식(D-530).
- SHA256-after: ba4dec87886dfa04e2c18c6531ac7667e1cfe79e3474f49de49995ad52c58440  expected-X.json

## E-11 X-reprisal-1 자기 차례 요극의 보복 (2026-12-20, 독립 검증(최종)) — P-240·P-480, D-317
- 종류: **예상값 변경(정오표)**
- 변경 전: `expect.sweep_k = 0.5`, `sweep_at100 = 50`, calc "D-316: … 요극 K = 0.5 + 0", doc·decisions의 D-316.
- 변경 후: `expect.sweep_k = 0.6`, `sweep_at100 = 60`(B 870이면 floor(870×0.6) = 522), calc에 정오표 표시(D-317·D-129 손계산, 철회된 D-316이면 435로 구별), doc "결정 D-317(D-316 철회)·D-129", decisions [D-317, D-129, D-102]. 같은 사례의 W(둘째 타 1.1·0.6, 110·60), stacks 2·after_action 0은 그대로.
- 근거: 오케스트레이터 **D-317**(D-316 철회 — 보복은 명령한 행동 안의 타격, 자기 차례 요극 포함), 명세 **D-129** "명령한 공격의 모든 타격(둘째 타·대상 밖·요극)에 +0.05×중첩", 같은 규칙의 동결 사례 C-reprisal-5·X-terrain_use-1(K 0.6). 이 사례는 동결 뒤 결정 D-316으로 손계산되었고 그 결정이 철회되었다(손계산이 유효한 결정·명세와 모순).
- 바이트 확인: expected-X.json에서 바뀐 사례는 X-reprisal-1 하나(JSON 대조: 다른 30사례·머리 필드 동일, 텍스트 diff 4곳 모두 이 사례 안). 변경 전 사본 `verify-final/before-errata/expected-X.before-E11.json`(= frozen/supplement2/expected-X.json과 같은 내용).
- 확인: `V6_COVERAGE=1 go test ./internal/core -run 'TestV6X_ReprisalScope|TestV6X_SweepLead|TestV6C_|TestV6Coverage'` PASS — X-reprisal-1·2·3, C-reprisal-5, X-terrain_use-1, TestV6Coverage. 엔진 변경 없음(D-761로 D-316 패치는 되돌려져 있음).
- SHA256-after: 89f736260c49e4e9bc7cc8a1b1133f727df72f41658e1983e2d754c1fb36b89a  expected-X.json

## 2026-12-21 개편 이후 사용자 결정 · 궁기병 근접사격

- 기존 동결 설계의 오류 수정과 별개로, 사용자 요청에 따라 현재 학습 규칙이 바뀌었다. 동결 사본은 유지한다.
- S-4-1 궁기병 Pool과 S-5-1 궁기병·노기병 30레벨 일반병 계획의 rough_terrain을 close_shot으로 바꾼다. 양쪽 모두 1,000점 단일 학습이므로 합계는 같다.
- SHA256-after: 3af7de4c2f6262d1af733a394dabaca02eea3e334003e71829f1a87b5b2ef4b0  expected-S.json

## 2026-12-21 최종 배정 · 궁기병 화시와 노기병 근접사격

- 사용자가 앞선 배정을 변경했다. S-4-1 및 S-5-1에서 궁기병 학습과 두 병종의 30레벨은 fire_arrow_art, 노기병 학습과 40레벨은 close_shot이다. 기존 rough_terrain과 suppress_shot을 각각 교체하고 동결 사본은 유지한다.
- SHA256-after: 86552f25d363c33095df52d507cb0163382f64eb582f339e1f0a21827e3766b3  expected-S.json
