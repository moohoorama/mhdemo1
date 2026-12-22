# ver6 테스트 설계 지침 (tests-guide.md)

2026-12-19 · 테스트 설계 리드. 영역별 테스트 설계자(A·B·C·D·E 특성, S 시스템)는 이 문서만 읽고 같은 품질로 사례를 쓴다. 규칙 원본은 [rules-traits.md](rules-traits.md)(특성, 0절 공통식)·[catalog.json](catalog.json)·[rules-systems.md](rules-systems.md)(시스템)·[codemap.md](codemap.md)이고, 기획서는 `ver5/idea/ver6_concept.md`·`ver6_officer_styles.md`, 검증 지침은 `result/20261219/v6-trait-test-plan/검증설계.md`다.

## 0. 사용자 원칙 (어기면 사례 전체가 무효)

1. **구현 전에** 특성마다 단일 2건(기본 발동 1 + 경계 1)과 조합 1건 이상의 테스트와 예상값을 확정한다.
2. 예상값은 **명세·기획서로 손계산**한다. 실행 결과를 정답으로 복사하지 않는다.
3. **구현 결과에 맞춰 예상값을 바꾸지 않는다.** 동결 뒤 바꿔야 하면 검증 역할이 정오표(근거·전후)로 남긴다.
4. 구현 코드를 쓰지 않는다. 엔진 코드는 시험용 이음매(5절) 말고 건드리지 않는다.

## 1. 파일과 이름 규약

| 무엇 | 규약 | 예 |
|---|---|---|
| 기대값 파일 | `ver5/internal/core/testdata/v6/expected-<영역>.json` (영역 A·B·C·D·E·S) | `expected-C.json` |
| 테스트 파일 | `ver5/internal/core/v6_<영역 소문자>_<주제>_test.go`, 첫 줄 `//go:build v6<영역 소문자>` | `v6_c_counter_test.go` + `//go:build v6c` |
| 빌드 태그 | 영역 A `v6a` … E `v6e`, 시스템 `v6s`, 시범 `v6p`. 설계 중 서로를 깨지 않게 하는 장치이고 동결 때 오케스트레이터가 지운다 | |
| 테스트 함수 | `TestV6<영역>_<주제 CamelCase>` — 영역 접두사로 겹침을 막는다 | `TestV6C_Reprisal` |
| 서브테스트 | `t.Run("<사례 id>", …)` — 이름이 정확히 사례 id | `t.Run("C-reprisal-2", …)` |
| 사례 id | `<영역>-<특성 id>-<번호>`, 특성 id는 catalog의 무리 id(1단계 id). S는 `S-<rules-systems.md 절 번호>-<번호>` | `A-crit_boost-1`, `S-8-2` |
| 도우미 | 영역 접두사 `v6a…`·`v6s…` (하네스 `v6H`·`v6…`와 다른 영역 것과 겹치지 않게) | `func v6cRetaliateArena(...)` |
| 결과 표 | `ver5/docs/ver6/tests-<영역>.md` (9절 형식) | `tests-C.md` |

- `go` 필드 = `TestV6C_Reprisal/C-reprisal-2`. 하네스가 실행 때 `t.Name()`과 맞는지 보고(어긋나면 실패), 커버리지 메타 테스트가 그 함수 본문에 사례 id 문자열이 있는지 정적으로 본다.
- 한 함수에 여러 특성의 사례를 넣어도 된다. 다른 영역 파일의 도우미를 부르지 않는다(태그가 달라 컴파일되지 않는다). 공통으로 필요하면 하네스에 넣어 달라고 오케스트레이터에게 요청한다.

## 2. 실행

8GiB 맥이다. 반드시 lockf로 줄 세우고 패키지 하나·필요한 테스트만 돌린다. `-count` 반복·병렬 금지.

```bash
cd /Users/younwookim/orca/mhdemo1-ver6/ver5
# 내 영역 사례
lockf -k /Users/younwookim/orca/mhdemo1-ver6/.v6.lock env GOFLAGS=-p=1 go test -tags v6c ./internal/core -run 'TestV6C_' -v
# 사례 하나
lockf -k /Users/younwookim/orca/mhdemo1-ver6/.v6.lock env GOFLAGS=-p=1 go test -tags v6c ./internal/core -run 'TestV6C_Reprisal/C-reprisal-2' -v
# 형식·커버리지 점검 (태그 없이 항상 컴파일됨). 평소엔 보고만, V6_COVERAGE=1이면 빈칸도 실패
lockf -k /Users/younwookim/orca/mhdemo1-ver6/.v6.lock env GOFLAGS=-p=1 go test ./internal/core -run 'TestV6Coverage|TestV6Harness' -v
```

실제 데이터 읽기(약 1.7초)는 테스트 바이너리당 한 번이고, 전장 하나는 수 밀리초다. 영역 전체 사례도 몇 초면 끝난다.

## 3. 하네스 설계 요지

파일: `ver5/internal/core/v6harness_test.go` (태그 없음, 현행 코드로 컴파일·통과).

- **전장(arena)** = 16×12 평지(`l--`, 모든 이동 계열의 지형 배율 1.0) 하나뿐인 시험용 시나리오. 난이도는 `hard`(명중·운 편향 없음, 받는 피해 비율 없음). `StrictVictory`라 적을 다 쓰러뜨려도 전투가 끝나지 않는다. 시작하면 필드는 비어 있고, 테스트가 모든 유닛을 놓는다.
- **정의는 실제 데이터**: 특성·병법(skills)·장비·아이템·병종·지형·`Rules`는 `assets/data`의 것이다. 그래서 구현이 바꾼 traits.json·skills.json·classes.json·game.json까지 시험된다. mini 데이터(`internal/testdata/mini`)는 Rules가 실제와 달라(DoubleShare 0.7, BuffTurns 2, MagicPower 1 …) ver6 손계산에 쓸 수 없다.
- **한 번 읽고 테스트마다 복사**: `v6Base`가 sync.Once로 읽고, `v6Data`가 테스트마다 특성·병법·장비를 깊은 복사, 아이템·병종·장수는 얕은 복사한다(항목을 통째로 바꿔 넣기만 하고 안쪽 슬라이스·맵을 제자리에서 고치지 않는다). 시나리오 부분만 전장으로 바꾼다.
- **유닛 배치는 게임이 파티 장수를 놓는 방식 그대로**: 장수 정의(능력치)를 만들고 → 캐릭터에 병종·레벨·배운 특성·장비·부관을 채운 뒤 → `spawn`이 최대 병력, 전투 시작 병법치(군략 등), 배치 때 강화(2단계 자동 강화)를 준다. 적은 같은 방식으로 놓은 뒤 진영만 적으로 바꾼다. 레벨에 따른 자동 승급·병종 계획(Plan) 특성·스테이지 장비는 붙지 않는다(테스트가 적은 것만 가진다). 개편 뒤의 **무료 특성은 붙는다**(병종 계통 첫 병종의 것, 6절 주의).
- **없는 id는 즉시 실패**: 특성 `unknown trait <id>`, 병법 `unknown skill <id>`, 병종 `unknown class <id>`, 장비 `unknown equipment <id>`. 그래서 구현 전에는 신설 특성 사례가 바로 이 이유로 실패한다(= FAIL-의도).
- **AI는 돌지 않는다**: `endSide`는 그 진영 차례를 끝내고 다음 진영의 차례 시작 처리를 한다. 적 차례에 적 유닛을 움직이는 것은 테스트의 명령이다.
- **경험치는 거의 0**(`XPPct` 1)이고 학습 창은 명령마다 닫힌다. 레벨이 테스트 도중 오르지 않게 하려는 것이다. 시스템(S) 테스트는 `h.e.state.XPPct = 0`(원래대로)·`h.KeepLearning = true`로 되돌린다.
- **엔진 내부를 직접 부르지 않는다**: 확률·피해 계산은 `h.doubleChance` 같은 래퍼로만. 구현이 내부 함수를 바꾸면 하네스만 고친다(영역 파일은 그대로).

## 4. 하네스 API

모든 메서드는 `h := v6Arena(t)`의 `*v6H`에 있다. **Apply가 유닛을 새로 만들므로 명령 뒤에는 `h.unit(id)`로 다시 얻는다**(이전 `*Unit`은 낡는다).

| 분류 | API | 설명 |
|---|---|---|
| 전장 | `v6Arena(t) *v6H` | 평지 전장, 아군 차례 1라운드, 유닛 없음 |
| 데이터 | `v6Data(t)`, `v6StoryData(t)`, `v6Base(t)` | 전장용 복사본 / 이야기를 남긴 복사본(S: `NewAtWith`·무작위·캠페인) / 원본(읽기 전용, 절대 고치지 않는다) |
| 배치 | `h.place(id, v6Unit{Side, Class, Level, Stats, X, Y, Traits, Equip, Deputy})` | 기본값: 아군, 경보병, Lv20, 능력치 전부 50. `Stats` 순서 [0]통솔→방어 [1]무력→공격 [2]지력→정신 [3]민첩→순발 [4]→사기 [5]매력→병력·부관 반영률, 120 이하. `Deputy`는 `<id>_dep` 캐릭터로 붙는다 |
| 특성 | `h.learn(id, traits...)`, `h.forget(id, traits...)`, `h.traitsOf(id)`, `h.skillsOf(id)` | 배운 특성 추가·제거(부관은 `"a_dep"`), 지금 세는 특성(TraitHighest 뒤), 지금 고를 수 있는 기술. learn/forget은 배치 강화·병력을 다시 계산하지 않는다(배치 전에 정해야 할 것은 `place`에) |
| 병력·병법치 | `h.setHP(id, n)`, `h.setMP(id, n)`, `h.maxHP(id)`, `h.stats(id) Stats` | 전투 수치(Attack·Defense·Mind·Agility·Morale·MaxHP·MaxMP·Recovery) |
| 위치 | `h.moveTo(id, x, y)` | 명령 없이 옮김(걸은 칸 0). 걸은 칸이 필요하면 `h.move` |
| 상태 | `h.status(id, name, turns, value)`, `h.buff(id, stats...)`, `h.debuff(id, stats...)`, `h.unstatus(id, names...)`, `h.clearStatus(id)`, `h.statusOf(id, name) Status` | 능력치 강화·약화는 값 ±20(`BuffPercent`), 지속 `BuffTurns` 3. 인내 `physical_guard`(값 1)·교변 `magic_guard`, 치명타부여 `sure_crit`, 연전 준비 `prep_sure_double`, 필살 준비 `prep_sure_crit`, 이동력 `speed`(값 ±칸), 상태이상 `poison`·`burn`·`confusion`·`seal`·`root`·`disarm`·`weak` |
| 지형·흔적·날씨 | `h.ground(x, y, "n--")`, `h.mark(x, y, element, rounds)`, `h.weather("wind", "E")`, `h.cell(x, y)` | 칸 = 지면·구조물·상태 세 글자: 평지 `l`, 초원 `g`, 산 `n`, 구릉 `u`, 물 `w`, 성내 `i` / 구조물 숲 `t`, 마을 `v`, 성 `o` / 상태 불씨 `e`, 물웅덩이 `w`, 돌무더기 `r` (`assets/data/game.json` Grounds·Structures·States) |
| 난수 | `h.pin(kind, v)`, `h.unpin(kind)`, `h.sure()` | 5절 |
| 명령 | `h.attack(a, v)`, `h.skill(a, skill, target)`, `h.skillAt(a, skill, x, y)`, `h.move(a, x, y)`, `h.wait(a)`, `h.do(Command)`, `h.try(Command) (Result, error)` | 거부되면 `do` 계열은 실패, `try`는 오류를 돌려준다(거부 시험) |
| 차례 | `h.endSide()`, `h.nextOwnTurn()` | 아군 → (지원군) → 적 → 아군. 차례를 끝내는 진영의 상태 지속이 1 준다 |
| 사건 | `v6Blows(r)`, `h.blows(r, actor, target)`, `h.heals(r, target)`, `h.events(r, kind)` | `v6Blow{Actor, Target, Second, Hit, Crit, Miss, Damage, Text}` — 순서대로. 피해 0 명중도 한 타격(`damage` 0). 자기 병력 비용은 타격이 아니다 |
| 순수 계산 | `h.rawDamage(a, v, skill)`, `h.hitChance(a, v, skill)`, `h.critChance(…)`, `h.doubleChance(…)` | `skill` ""은 일반 공격. rawDamage = 반올림·몫·철갑 전, 모든 계수를 곱한 첫 타 피해 |
| 대조 | `h.fork() *v6H`, `h.baseWithout(a, v, skill, strip)` | 지금 상태의 독립 복사(데이터는 공유하므로 fork에서는 상태만 바꾼다). baseWithout = fork에서 strip으로 계수 항목을 다 뺀 rawDamage = **B** |
| 기대값 | `v6Expect(t, id) v6X`, `v6CaseOf(t, id)` | `x.Int/Float/Bool/Str/Ints/Floats/Strs/Sub/Has/IsNull/Keys` — 키가 없거나 형이 다르면 실패 |
| 내림 | `v6Floor(b, k)` | floor(b×k), 이진 소수 오차만 흡수(1e-9). 모든 기대 피해에 쓴다 |

### 예 (시범 사례 A-physical_power-1, 전체는 `v6_p_pilot_test.go`)

```go
func TestV6A_PhysicalPower(t *testing.T) {
	t.Run("A-physical_power-1", func(t *testing.T) {
		x := v6Expect(t, "A-physical_power-1")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"physical_power"}})
		h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.sure() // 명중 확정, 치명·연타는 확정일 때만
		B := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("a", "physical_power") })
		bs := h.blows(h.attack("a", "d"), "a", "d")
		require.Len(t, bs, x.Int("strikes"))
		assert.Equal(t, v6Floor(B, x.Float("first_k")), bs[0].Damage) // floor(B×1.1)
	})
}
```

## 5. 난수 고정 (시험용 이음매)

엔진(`engine.go`)에 상태에 저장되지 않는 `pinned map[rollKind]int`와 `roll(kind, n)`이 있다. 고정한 종류의 판정은 난수를 굴리지 않고 그 값을 쓰며 RNG도 움직이지 않는다. 고정하지 않으면 현행과 완전히 같다.

| 종류 | 판정 | 성공 조건 |
|---|---|---|
| `rollHit` | 물리 타격·공격 책략의 명중 | 값 < 명중률 |
| `rollCrit` | 치명(확정이 아닐 때만 굴림) | 값 < 치명률 |
| `rollDouble` | 연타(공격 한 번에 한 번, 확정이면 굴리지 않음) | 값 < 연타율 |
| `rollSpellHit` | 지원·상태 책략의 명중 | 값 < 명중률 |

- `h.sure()` = 명중 0, 치명 99, 연타 99, 지원 책략 0: 모든 타격이 맞고(막기·면역은 그대로 0%라 빗나감), 치명·연타는 확정이거나 확률 ≥ 100일 때만.
- **경계 검사**: 확률 P면 `pin(kind, P−1)`(성공)과 `pin(kind, P)`(실패)를 각각 새 전장에서. 확률 자체는 래퍼(`h.doubleChance` 등)로 따로 확인한다(검증설계: 확률과 경계 양쪽 결과).
- **명중 분리**: 피해·치명을 볼 때는 명중을 0으로 고정해 빗나감이 섞이지 않게 한다. 빗나감을 볼 때는 명중을 99로(명중률 < 100일 때).
- 공격 책략의 명중도 `rollHit`, 지원·상태 책략은 `rollSpellHit`이다. 날씨 번짐 같은 다른 난수는 고정되지 않는다.

## 6. 손계산 규약

### 6.1 대조 실행으로 B를 얻는다

능력치·레벨 식(`floor((레벨+10)×(400/(140−능력치)+병종 보너스))`)으로 절대 피해를 손으로 구하지 않는다. 기대 피해는 **"대조 기본 피해 B × 계수 K"** 로 정의한다.

- B = 같은 준비에서 **K에 드는 항목(시험하는 특성·상태)을 모두 뺀** 대조의 `rawDamage`(`h.baseWithout`). 평지·병법 계수 1이면 B는 정수(A − D + (레벨+10)×20)다.
- 기대 피해 = `v6Floor(B, K)` (rules-traits.md 0.2: **내림은 맨 마지막 한 번**, K는 소수 그대로). 몫·철갑·급소가 있으면 0.2절 순서대로 B×K×몫을 손계산해 floor.
- 대조에서 빼는 것은 **K 항목뿐**이다. 능력치를 바꾸는 특성(일당백·공격전술·강화 상태·부관 능력치 반영)을 빼면 B 자체가 달라지므로 그런 특성은 0.8절 계수로 따로 계산한다(전투 수치 = floor(기본×계수), 기본은 `h.stats`를 상태·특성 없이 잰 대조 값).
- 사례 파일에는 K(`first_k` 등)와 함께 **기본 100(또는 최대 병력 4,000)일 때의 표 값**(`at100`, `at4000`)을 적어 테스트가 `v6Floor(100, K) == at100`을 자기 검산하게 한다. 기획서·검증설계 표를 그대로 옮기기 쉽고, 파일의 산수 오류를 잡는다.
- 비율 회복은 `floor(최대 병력 × 비율)` (0.12절), 비율(예 0.15)을 적고 실제 최대 병력에 곱한다.

### 6.2 확률을 능력치에 휘둘리지 않게 고정한다

자연분 = clamp(10 + 30×(r − 1), 0, 70), r = 전투 순발력(연타) 또는 사기(치명) 비. 정확한 r을 손계산하지 말고 **자연분이 0·10·70에 걸리게** 준비한다.

| 원하는 자연분 | 준비 (같은 병종이 아니어도 됨) | 예: 순발력 |
|---|---|---|
| 0 (r ≤ 2/3) | 공격자 민첩 10, 대상 민첩 120, 같은 레벨 | 궁병 392 / 경보병 810 → 0.48 |
| 10 (r = 1) | 같은 병종·레벨·능력치 | 343 / 343 |
| 70 (r ≥ 3) | 공격자 Lv30 민첩 120, 대상 Lv20 민첩 10 | 궁병 1200 / 경보병 302 → 3.97, 경보병 1080 / 302 → 3.6 |

치명은 같은 방법을 사기([4])로. 피해를 볼 사례는 공격자 무력을 너무 높이지 말고 대상 병력이 남게 한다(피해가 남은 병력에서 잘리면 비교가 깨진다).

### 6.3 준비 요령

- **반격을 빼려면** 궁병(사거리 2~3)이 거리 2에서 근접 병종을 친다. 근접끼리면 반격이 따라오고 그 타격은 `h.blows(r, "d", "a")`로 따로 읽힌다.
- **부관**: 부관 능력치를 주장보다 모두 낮게(예: 전부 10) 두면 능력치 반영이 없어 B가 흔들리지 않는다. 부관 반영을 시험할 때만 높게.
- **차례 경계**: `endSide`로 차례를 끝낸 진영의 상태 지속이 1 준다. 배치 때 2단계 자동 강화(`turn_buff`)가 이미 걸리므로 차례 시작 효과를 볼 때는 `h.clearStatus` 뒤 `h.nextOwnTurn()`.
- **무료 특성**(rules-systems.md 3절, 구현 뒤 자동): 경보병 계통 대비, 경기병 계통 공격명중률증가(+5 명중), 궁병 계통 조준, 서생 계통 화계, 적병 계통 탈취(명중마다 돈), 무도가 계통 기합, 도독 수계, 수군 수영(수계 피해 −0.5). 대비·조준·기합은 준비병법뿐이라 계수에 닿지 않는다. 명중을 고정하면 공격명중률증가도 무관하다. 수영·탈취가 닿는 사례는 병종을 바꾼다. 무료 특성 자체를 시험하는 것은 S 영역이다.
- 사건 이름 규약(현행): 피해 `damage`, 빗나감 `miss`(막힌 타격은 Text에 `ward_physical` 등), 치명 `critical`, 연타 둘째 타 `double`, 병력 회복 `heal`, 퇴각 `retreat`, 밀기 `knockback`, 병법치 비용 `cost`. 새 효과가 새 사건을 만들면 사건 이름은 명세에 없으므로 **상태·병력·병법치 변화로 검사하고 사건은 보조로** 쓴다. 횟수가 핵심이면(인덕 "600씩 두 번") `heal` 사건 목록과 병력 변화 합을 함께 본다.

## 7. 사례 형식 (expected-<영역>.json)

```json
{
 "note": "파일 설명(선택)",
 "cases": [
  {
   "id": "A-double_power-1",          // <영역>-<특성 무리 id>-<번호>, S는 S-<절>-<번호>
   "trait": "double_power",           // catalog의 무리 id (S는 관련 특성 id 또는 "")
   "name": "연속공격지원",              // 한글 이름
   "kind": "single",                  // single | boundary | combo
   "related": [],                     // 함께 쓰는 특성(catalog 무리 id 또는 단계 id). combo는 필수
   "stage": 1,                        // 시험하는 단계
   "opponent": false,                 // 상대 진영의 특성·상태가 결과에 닿는가
   "section": 8,                      // S만: rules-systems.md 절 번호(1~12)
   "setup": "준비(한국어): 유닛·병종·레벨·능력치·특성·위치·난수 고정·대조",
   "action": "행동(한국어)",
   "expect": {"chance": 20, "first_k": 1.0, "second_k": 0.5},
   "calc": "손계산 과정(식과 숫자). 다른 사람이 따라 계산할 수 있게",
   "doc": "rules-traits.md 0.6·1.1 연속공격지원 / ver6_concept.md §7",
   "decisions": ["D-103", "D-106"],
   "go": "TestV6A_DoublePower/A-double_power-1"
  }
 ]
}
```

- JSON에는 주석을 쓸 수 없다(위 `//`는 설명용). 모르는 필드는 오류다(오타 방지).
- `expect`의 키는 자유지만 **테스트가 비교하는 수치는 모두 여기서 읽는다**(코드에 숫자를 적지 않는다). 준비값(위치·능력치·고정 난수)은 코드와 `setup`에 둔다. 변형이 여럿이면 `expect.variants.<이름>`처럼 묶는다(A-double_power-3).
- "없음"은 `null`(`x.IsNull`). 상태는 `[지속, 값]`, 없으면 `[0, 0]`.
- 조합은 주 검증 특성 하나에만 집계한다(그 특성의 id로). 같은 사례를 두 특성에 세지 않는다.

## 8. 사례 종류별 기준

| 종류 | 최소 | 통과 조건 | 쓰는 법 |
|---|---:|---|---|
| single | 특성마다 1 | 기본 단계의 정확한 효과와 횟수 | 1단계(또는 그 특성의 기본)만 갖고, 다른 효과가 섞이지 않은 준비. 수치·지속·횟수·대상을 정확히 |
| boundary | 특성마다 1 | 조건 불충족·만료·상한·강화 차이 중 **핵심** 하나 | 그 특성이 틀리기 쉬운 곳: 확률 경계(P−1/P), 자연분 상한 70, 합계 ≥ 100, 조건 직전·직후(병력 75%·50%, 거리, 칸 수), 지속 만료 차례, 최대 5종, 2단계 차이(가산 위치), "같은 특성은 한 번" 등 |
| combo | 특성마다 1 | 각 특성을 주제로 한 사례 하나 | 보통 네 특성. **영역 조합의 절반 이상은 상대 특성 포함**(`opponent: true`). **충돌 가능한 특성은 반드시 상대와**(rules-traits.md 3절 판정 우선순위 표: 심모 vs 간파, 확정 치명 vs 금강 2단계, 화공 vs 화덕성군, 엄명 vs 약화, 반전 vs 방호 …). 나머지는 아군·부관·장비·지형·연쇄. 네 특성을 억지로 채우지 않는다. 대조 실행은 같은 사례에 묶는다 |

- 단계가 여럿이면 선택하지 않은 강화 단계나 별도 발동 조건을 사례로 더한다(최소 3건은 하한이다). 장비 전용 단계(catalog `learnable: false`)는 장비를 입혀(`Equip`) 시험한다.
- 단순 등장(특성이 목록에 있다)과 효과 검증을 구분한다. 효과를 숫자로 확인하지 않는 사례는 세지 않는다.
- 유지 특성도 사례를 쓴다. 현행 코드에서 PASS해야 하는 회귀 사례가 된다(시범의 대비).
- 기존 테스트가 같은 기준을 충족해도 이 형식으로 다시 적는다(동결 대조를 한 곳에서 하기 위해). 기존 테스트 이름은 `calc`나 tests-<영역>.md 비고에 적는다.

## 9. 실행·분류와 결과 표 (tests-<영역>.md)

사례를 다 쓰면 현행 코드(구현 전)에서 돌리고 각 사례를 분류한다.

| 분류 | 뜻 | 할 일 |
|---|---|---|
| PASS | 이미 맞음(유지 특성·바뀌지 않는 규칙) | 회귀 사례로 둔다 |
| FAIL-의도 | 새·바뀐 규칙이라 실패, **실패 이유가 명세와 맞음**(예: `unknown trait <신설 id>`, 현행 수치·확률이 명세 이전 값) | 실패 메시지와 현행 값을 비고에 적는다 |
| FAIL-의외 | 하네스·사례 오류가 의심되는 실패(준비가 의도대로 안 됨, 바뀌지 않는 규칙인데 실패) | 하네스·준비를 고친다. **예상값은 명세 손계산이 맞으면 고치지 않는다**. 하네스 버그는 오케스트레이터에게 알리고 문제와해결.md에 P-번호 |
| 대기 | 규칙이 정해지지 않아 예상값을 못 씀 | JSON에 넣지 않는다. 표에만 적고 P-번호로 오케스트레이터에게. 성공으로 세지 않는다 |

마지막에 FAIL-의외는 0이어야 한다.

`ver5/docs/ver6/tests-<영역>.md` 형식:

```markdown
# 영역 C 테스트 설계 (tests-C.md)

작성: 테스트 설계(C), YYYY-MM-DD. 기대값: internal/core/testdata/v6/expected-C.json. 테스트: internal/core/v6_c_*_test.go (태그 v6c).
재현: cd ver5 && lockf -k …/.v6.lock env GOFLAGS=-p=1 go test -tags v6c ./internal/core -run 'TestV6C_' -v

## 사례 표
| 사례 | 주 특성 | 종류 | 단계 | 관련 특성 | 상대 | 준비 | 행동 | 손계산 예상값 | 현재 결과 | 실패 이유·비고 |
|---|---|---|---|---|---|---|---|---|---|---|
| C-reprisal-1 | 보복(reprisal) | single | 1 | — | 아니오 | … | … | 세 번 맞으면 +0.15 → floor(B×1.15) | FAIL-의도 | 현행 곱셈(×1.15)이라 … |

## 집계
| 분류 | 수 |
|---|---:|
| PASS | |
| FAIL-의도 | |
| FAIL-의외 | 0 |
| 대기 | |

## 특성별 미검증 단계·상대 조합 누락
(특성마다 사례가 닿지 않은 단계, 상대 특성 조합이 없는 특성)

## 판정 대기
(P-번호, 무엇이 정해져야 하는가)
```

## 10. 커버리지 메타 테스트 (`TestV6Coverage`)

태그 없이 항상 컴파일·실행된다.

- **언제나 실패**: JSON 형식 오류·모르는 필드, 중복 id, id 형식(`<영역>-<특성>-<번호>`, S는 `S-<절>-<번호>`)·파일 영역 불일치, catalog에 없는 trait·related, 특성 영역 불일치, kind 오류, 빈 name·setup·action·calc·doc·go·expect, related 없는 combo, S의 절 번호 1~12 밖.
- **`V6_COVERAGE=1`일 때만 실패(평소엔 로그)**: catalog 195종마다 single·boundary·combo 각 1건 이상, S는 rules-systems.md 1~12절마다 2건 이상, `go` 연결(함수가 어떤 _test.go에든 있고, 서브테스트 이름 끝이 사례 id, 그 함수 본문에 사례 id 문자열이 있음 — 빌드 태그와 상관없이 파일을 파싱).
- **보고만**: 영역별 조합 중 상대 특성 포함 비율(절반 이상 권장).
- 평소 엄격하지 않은 이유: 설계 중에는 빈칸이 당연하고, 태그 없는 `go test ./internal/core`(기준선 비교)를 깨지 않기 위해서다. 동결 때 오케스트레이터가 `V6_COVERAGE=1`로 돌린다.

## 11. 금지 사항

- 구현 코드(게임 동작 변경) 작성. 데이터(traits.json 등) 수정. 엔진 코드는 5절 이음매 외 수정 금지.
- 예상값을 실행 결과로 채우기. 실행 결과를 보고 예상값을 "맞추기". 명세가 모호하면 예상값을 비우지 말고 대기로 돌리고 묻는다.
- 테스트 코드에 기대 수치 적기(준비값은 괜찮다). 엔진 내부 함수 직접 호출(하네스 래퍼만).
- 다른 영역 파일·하네스 파일 수정(하네스 변경은 오케스트레이터 경유). 공유 기록 파일은 `cat >> 파일 <<'EOF'`로만 덧붙이기.
- git commit/push/stash/checkout/reset, `rm`(지울 것은 `mv … /Users/younwookim/orca/mhdemo1/trash/`). main 작업 트리(`/Users/younwookim/orca/mhdemo1`)는 기록 폴더 말고 건드리지 않는다.
- go 명령을 lockf 없이·여러 개 동시에·`-count` 반복으로 돌리기.

## 12. 시범 사례와 결과 (2026-12-19)

파일: `internal/core/v6_p_pilot_test.go`(태그 `v6p`), 기대값은 `expected-A.json`(연속공격지원·물리피해증가)·`expected-B.json`(인덕·대비)에 이미 들어 있다. A·B 설계자는 이 사례를 자기 영역 사례로 센다. 함수(`TestV6A_DoublePower`·`TestV6A_PhysicalPower`·`TestV6B_Virtue`·`TestV6B_BracePrep`)를 통째로 자기 파일로 옮겨도 되고(이름 그대로, 시범 파일에서는 지운다 — 둘 다 남기면 동결 때 이름이 겹친다), 그대로 두어도 된다. 아래 6행은 tests-A.md·tests-B.md 표 맨 위에 옮긴다.

재현: `lockf -k /Users/younwookim/orca/mhdemo1-ver6/.v6.lock env GOFLAGS=-p=1 go test -tags v6p ./internal/core -run 'TestV6[AB]_' -v`

| 사례 | 주 특성 | 종류 | 단계 | 관련 특성 | 상대 | 손계산 예상값 | 현재 결과 | 실패 이유·비고 |
|---|---|---|---|---|---|---|---|---|
| A-double_power-1 | 연속공격지원(double_power) | single | 1 | — | 아니오 | 자연분 0 + 20 = 20, 난수 15 → 두 타, 둘째 타 floor(B×0.5); 대조 한 타 | FAIL-의도 | 연타율 0(현행은 확률 가산 없이 둘째 타 몫 +25%p 곱셈) → 한 타 |
| A-double_power-2 | 연속공격지원 | boundary | 1 | — | 아니오 | 자연분 상한 70 + 20 = 90, 난수 89 → 두 타, 90 → 한 타 | FAIL-의도 | 연타율 70(가산 없음), 89에서 한 타. 자연분 70 확인은 통과 |
| A-double_power-3 | 연속공격지원 | combo | 1 | 권법·물리피해감소·감군(인내) | 예 | 검증설계 대표 표 6행(110%·50/0 … 100) | FAIL-의도 | `unknown trait fist_art`(권법 신설) |
| A-physical_power-1 | 물리피해증가(physical_power) | single | 1 | — | 아니오 | floor(B×1.1) | FAIL-의도 | `unknown trait physical_power`(신설) |
| A-physical_power-2 | 물리피해증가 | boundary | 2 | — | 아니오 | 첫 타 1.2, 둘째 타 0.5+0.2 = 0.7(0.6 아님), 초열 비 1.0 | FAIL-의도 | `unknown trait physical_power` |
| A-physical_power-3 | 물리피해증가 | combo | 2 | 치명타부여·물리피해감소·감군(인내) | 예 | 0.7 / 치명 1.2 / 반격 0.2 | FAIL-의도 | `unknown trait physical_power` |
| B-virtue-1 | 인덕(virtue) | single | 1 | 독려 | 아니오 | 견고가 인접 Y에 {3, +20}, Z·c 없음 | FAIL-의도 | `unknown trait virtue`(신설) |
| B-virtue-2 | 인덕 | boundary | 2 | 독려 | 아니오 | 겹침 15%×2(4,000이면 600·600), 한 범위 15%(600) | FAIL-의도 | `unknown trait virtue` |
| B-virtue-3 | 인덕 | combo | 2 | 독려·순발력 저하 | 예 | 상쇄로 10% + 전파 15% = 400+600, 끝에 순발력 {3, +20} | FAIL-의도 | `unknown trait virtue`. 앞부분(적 E의 순발력 저하 {3, −20})은 현행에서 통과 |
| B-brace_prep-1 | 대비(brace_prep) | single | 1 | — | 아니오 | 방어·정신 {3, +20}, 병법치 −18, 계수 1.2, 이어서 공격 가능 | PASS | 유지 특성 회귀 |
| B-brace_prep-2 | 대비 | boundary | 2 | — | 아니오 | 차례 시작 자동 {3, +20}, 옆 아군 없음, 준비병법 목록에서 빠짐 | PASS | 유지 |
| B-brace_prep-3 | 대비 | combo | 1 | 방어력 저하·약화 연장 | 예 | 첫 타 floor(B강화), 상쇄 뒤 둘째 타 floor(B보통×0.5), 방어 {5, −20}, 정신 {2, +20}, 계수 0.8 | PASS | 유지 |

집계: PASS 3 · FAIL-의도 9 · FAIL-의외 0 · 대기 0. 하네스 자체 시험 `TestV6Harness`(태그 없음, 9개)는 현행에서 모두 통과하고 개편 뒤에도 통과해야 한다.

## 13. 영역 설계자에게 꼭 전할 주의

1. **B는 대조에서, K는 명세에서.** 절대 피해를 손계산하려 하지 말고, 대조 실행의 B에 명세의 K를 곱해 마지막에 한 번 내림(`v6Floor`). 대조에서 빼는 것은 K 항목뿐(능력치 특성을 빼면 B가 달라진다).
2. **확률은 자연분 0·10·70에 걸리게 준비하고 난수는 종류별로 고정**한다. 경계는 P−1/P 두 번, 확률 자체는 래퍼로 따로.
3. **명령 뒤에는 `h.unit(id)`로 다시 얻는다.** Apply가 유닛을 새로 만든다. fork는 데이터를 공유하니 fork에서는 상태만 바꾼다.
4. **배치 전에 정할 것은 `place`에**(특성·장비·부관). `learn`은 배치 강화·병력을 다시 계산하지 않는다. 개편 뒤에는 병종 계통의 무료 특성이 자동으로 붙는다(6.3절).
5. **충돌 특성은 반드시 상대와, 조합의 절반 이상은 상대 특성 포함.** 규칙이 정해지지 않은 것은 예상값을 지어내지 말고 대기로 돌려 P-번호로 묻는다.
