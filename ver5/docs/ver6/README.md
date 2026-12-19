# ver6 육성 개편 구현 작업 공간

이 폴더는 ver6 육성 개편을 구현하는 동안의 규칙 명세·테스트 명세를 담는다. 개편은 2026-12-20 게임에 적용됐다. 지금 규칙의 기준은 [logic-traits.md](../logic-traits.md)·[logic-growth.md](../logic-growth.md)·[logic-combat.md](../logic-combat.md)·[data-item.md](../data-item.md)·[system-save.md](../system-save.md)이고, 이 폴더의 명세는 **설계 기록**이다. 구현 결정과 맞춘 곳에는 결정 번호(D-6xx)를 붙였다.

## 이 폴더

| 파일 | 만든 역할 | 내용 |
|---|---|---|
| `rules-traits.md` | 명세(특성) | 개편 후 모든 특성의 규칙: 판정 공통식(0절), 발동 시점·대상·조건·단계·중첩·소모·종료, 삭제·통합, 판정 우선순위, 기획서 근거 |
| `catalog.json` | 명세(특성) | 기계가 읽는 특성 목록: id·한글 이름·단계·비용·등급·상태(유지/개편/신설/통합/재배치)·출처·영역·묶음·발휘 조건, `removed` 42개. 테스트 하네스(`TestV6Coverage`·영역 S)가 읽는다 |
| `rules-systems.md` | 명세(시스템) | 특성치·학습과 강화·무료 특성·병종 경로·일반병 계획·장수 배정표·병법서·부관 공유·무작위 배정·경험치·장비 조율·저장 이관 |
| `codemap.md` | 명세(시스템) | 각 규칙이 코드·데이터 어디에 사는가, 새 필드, 테스트가 쓸 이음매 |
| `tests-guide.md` | 테스트 설계 리드 | 하네스(`internal/core/v6harness_test.go`) API·사례 형식·손계산 규약·분류 방법·시범 사례 결과 |
| `tests-A.md`~`tests-E.md`, `tests-S.md` | 테스트 설계(영역별) | 사례 표(사례 번호·주 특성·관련 특성·단계·준비·행동·손계산 예상값·구현 전 결과). A 확률·피해 120, B 강화·회복 126, C 반격·연쇄·상태 129, D 책략·지형·이동 119, E 부관·장비 142, S 시스템 63 |
| `tests-X.md` | 테스트 설계(보충 X) | 동결 뒤 변형 시험이 드러낸 공백(발휘 조건·기술 게이트, 예측 화면 = 실제, 질주·지리활용 vs 요극, 급소 vs 경계) 보충 20사례(D-310) |

## 코드 쪽

| 위치 | 내용 |
|---|---|
| `internal/core/testdata/v6/expected-<영역>.json` | 사례 예상값 원본(A·B·C·D·E·S·X, 719사례). **동결 후 구현 결과에 맞춰 바꾸지 않는다.** 바꾸려면 독립 검증 역할이 정오표로 기록한다 |
| `internal/core/v6_<영역>_*_test.go`, `v6harness_test.go` | 사례를 실행하는 테스트(`go test ./internal/core -run TestV6`)와 하네스·커버리지 메타 테스트(`TestV6Coverage`, `V6_COVERAGE=1`이면 엄격) |
| `internal/core/bundle4_rules_test.go`, `bundle5_rules_test.go` | 동결 사례가 닿지 않는 규칙의 회귀 시험(저지는 사격에만, 파진 순서, 일기토 격퇴 후속 등) |
| `assets/data/migration.json` | 저장 이관표(D-680) |

## 기록 폴더 `~/orca/mhdemo1/result/20261219/20261219-ver6-growth-impl/`

| 파일·폴더 | 내용 |
|---|---|
| `결정사항.md`·`진행상황.md`·`문제와해결.md`·`기존테스트변경.md` | 결정(D-번호)·진행·문제(P-번호)·바꾼 기존 테스트(T-번호). append-only |
| `frozen/` | 동결 사본: `expected/`·`tests/`·`docs/`, 해시 `SHA256-expected.txt`·`SHA256-tests.txt`·`SHA256-docs.txt`, 보충 X `supplement/`·`SHA256-supplement*.txt`, 구현 전 결과 `before-impl*.json*` |
| `frozen/ERRATA.md` | 정오표: 동결 뒤 예상값·사례 준비를 바꾼 기록(E-번호, 근거·변경 전후·`SHA256-after`) |
| `v6status.py` | 진척 스크립트: 모든 `TestV6` 실행(lockf) → 사례별 통과·실패, 묶음·영역 집계, 회귀(구현 전 PASS → 지금 실패), 동결 해시(정오표 반영) 확인. `--no-run`·`--bundle N`·`--list-fail` |
| `baseline/` | 개편 전부터 실패하던 테스트(기준선) |
| `briefs/` | 설계·구현 역할 공통 지침 |
| `spec-traits-gen/`·`spec-systems-gen/` | 명세 표 생성기 |
| `tests-lead/`·`tests-B/`~`tests-X/` | 테스트 설계 생성기·실행 기록 |
| `impl-1-data/`·`impl-3-bundle3/`·`impl-4-bundle4/` | 데이터 생성·적용 스크립트(개편 전 데이터 `impl-1-data/orig/`) |
| `verify-mid/` | 중간 독립 검증 보고(`검증보고.md`)·변형 시험 |
| `balance/` | 개편 전후 밸런스 측정 |

`frozen/SHA256-docs.txt`는 동결 시점 명세의 해시다. 명세는 그 뒤 결정(D-3xx·D-6xx)에 맞춰 고쳤으므로 `rules-traits.md`·`rules-systems.md`·`codemap.md`·`catalog.json`은 그 해시와 다르다. 비교의 기준은 예상값(`SHA256-expected.txt`)과 정오표다.

## records/ (작업 기록 요약본, 2026-12-20)

원본은 `~/orca/mhdemo1/result/20261219/20261219-ver6-growth-impl/`(저장소 밖)에 있다. 여기에는 결정사항·문제와해결·기존테스트변경·진행상황·정오표·기준선 실패 목록·밸런스 전후·결과 요약·HTML 보고서의 사본을 둔다.
