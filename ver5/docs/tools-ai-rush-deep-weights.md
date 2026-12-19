# 최단 턴 속공 승리 AI (`RushWeightNet` / `rushdeep`)

`deep`(`ContextWeightNet`) 및 `completedeep`(`CompleteWeightNet`)과 동일한 구조로, **`deep` 기준 레벨(80% 승률 캘리브레이션 레벨)에서 10회 시도 시 재시도를 포함한 평균 클리어 턴 수를 최소화**하도록 학습된 속공 AI(`rushdeep`)의 설계·학습·검증 문서다.

> 기존 `_autoplay -player rush`는 스킬·아이템 없이 최단 적만 공격하는 난이도 측정용 `RushPlayer`이므로, 학습 기반 속공 AI는 `deep` / `completedeep` 명명 규칙에 맞춰 **`rushdeep`**(`-rush-net docs/tools-ai-rush-deep-weights.json`)으로 분리했다.

## 1. 구조 요약
- **평가기 속공 가중치 확장**: [weights.go](../internal/ai/weights.go), [eval.go](../internal/ai/eval.go)
  - 기존 기본값과 100% 하위 호환되는 6개 속공 파라미터 추가:
    - `VictoryTargetWeight` (기본 `3.0`, 속공 `[2.5, 10.0]`): 보스/승리 목표 집중 타격 가중치
    - `ClearTargetWeight` (기본 `2.0`, 속공 `[1.5, 5.5]`): 목표 경로 차단 적 제거 가중치
    - `AggroScale` (기본 `1.0`, 속공 `[0.85, 2.20]`): 회복·버프 대비 공격·처치 우선 배율
    - `VictoryWalkPull` (기본 `0.0`, 속공 `[0.0, 1.00]`): 보스까지 지형 우회 Dijkstra 최단 접근 견인력
    - `RoutWalkPull` (기본 `0.0`, 속공 `[0.0, 0.65]`): 섬멸전 전진 견인력
    - `VitalKeepBackScale` (기본 `0.35`, 속공 `[0.25, 0.85]`): 군주/필수 유닛 원거리 추격 보정
- **신경망 & 가드레일**: [rush_weights.go](../internal/ai/rush_weights.go), [rush_weights_test.go](../internal/ai/rush_weights_test.go)
  - **입력 (`RushFeatures`, 24차원)**: 승리 유형(5), 목표·보스 거리 및 HP 비율(6), 턴 진행도·전력비·군주 위협·빈사 비율(8), MP·힐러·적 HP·교전 거리(5). `u.Faction == "ally" && !u.AI`로 아군 플레이어/우군을 정확히 분리한다.
  - **모델 (`RushWeightNet`)**: `24 → 8(Tanh) → 24` (`416` 파라미터), 0-초기화 시 `DefaultWeights()`와 동일.
  - **가드레일 (`SafeRushWeightsFromResiduals`)**: 군주 생존 하한선(`LordWeight ≥ 3.8`, `VitalMargin ≥ 0.20`, `VitalGoalRisk ≥ 1.50`, `W ≥ 0.35`)을 유지하면서 비필수 유닛의 공격성·보스 집중·목표 돌파 가중치를 넓게 허용. `XP=0`, `FarmKills=false`, `SubGoals=false`, `BuffXP=false` 고정.
- **실행 연결**: [prep.go](../internal/autoplay/prep.go) (`RulePlayer.RushNet`), [cmd/_autoplay/main.go](../cmd/_autoplay/main.go) (`-player rushdeep`, `-rush-net`)
- **학습 도구**: [cmd/_aideep/rush.go](../cmd/_aideep/rush.go) (`_aideep -mode rush -deep-cal ... -out docs/tools-ai-rush-deep-weights.json`)
- **학습된 가중치 백업**: [tools-ai-rush-deep-weights.json](tools-ai-rush-deep-weights.json)

## 2. 학습 및 OOD 10회 시도 벤치마크 결과 (`romance`, `hard`, `deep` 기준 레벨)
- **분할**: Train 16스테이지 × 4시드 / Disjoint Val 8스테이지 × 6시드 / Unseen OOD 13스테이지 (전체 37스테이지)
- **적합도**: `deep` 기준 레벨에서 실패 시 재시도(최대 5회)를 포함한 평균 클리어 턴 수 단축률 (`1 - sumTurns / sumBase`)
- **Disjoint Val (8스테이지 × 6시드)**: `DEEP` `15.54`턴 (1트 `83.3%`) → `RULE(0-init)` `14.62`턴 (`+5.90%`) → `RUSHDEEP` (Gen 05) **`12.96`턴 (`+16.62%`, 1트 `91.7%`)**
- **전체 37스테이지 OOD 10회 시도 (시드 `1001..1901`, 실패 시 재시도 포함)**:
  | 구분 | 평균 턴(재시도포함) | 평균 승리턴 | 1트 승률 | 완클률 | DEEP 대비 단축 |
  |---|---:|---:|---:|---:|---:|
  | **DEEP** | **16.66** | 11.32 | 78.1% | 98.9% | - |
  | **RULE (0-init)** | **15.64** (-1.02) | 11.27 (-0.06) | 80.5% (+2.4%p) | 99.2% | **+6.13%** |
  | **RUSHDEEP** | **15.60** (-1.06) | **11.16** (-0.17) | 79.5% (+1.4%p) | 98.9% | **+6.36%** |
  - 주요 단축 스테이지: `B13` (`60.70→42.10`, `-18.60`), `B28R` (`21.20→8.30`, `-12.90`, 1트 `5/10→10/10`), `B29R` (`60.30→47.40`, `-12.90`), `B18` (`40.00→30.60`, `-9.40`), `B17` (`29.20→23.20`, `-6.00`), `B31R` (`10.50→6.20`, `-4.30`, 1트 `4/10→8/10`), `B19` (`20.90→17.10`, `-3.80`), `B23` (`23.10→20.20`, `-2.90`), `B32R` (`16.70→14.20`, `-2.50`), `B20` (`13.30→11.20`, `-2.10`), `B34R` (`13.30→11.20`, `-2.10`).

## 3. 사용법
```sh
cd ver5
go run ./cmd/_autoplay calibrate -player rushdeep -route romance -stage B28R -trials 5 -target 4
go run ./cmd/_autoplay run -player rushdeep -seeds 1 -route romance
go run ./cmd/_aideep -mode rush -route romance -diff hard -deep-cal <deep-cal.json> -pop 12 -elite 4 -gens 8 -out docs/tools-ai-rush-deep-weights.json
```
