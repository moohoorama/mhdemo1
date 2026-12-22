# 극한 난이도 적 전용 딥 AI (`EnemyWeightNet`)

최상위 난이도 **"극한"**(`extreme`)에서 스테이지 정책 제약(`hold`·`react`·`flee`·`run`·`march`·`DuelFirst`·`UseItems`)을 100% 유지하면서 적 AI가 전술적으로 승리하도록 설계·학습한 `EnemyEval` + `EnemyWeightNet` 백업 문서다.

## 1. 구조 요약
- **난이도 추가**: [game.json](../assets/data/game.json), [content.go](../internal/content/content.go), [api.go](../internal/core/api.go)
  - `extreme` ("극한", `EnemyShift: 0.15`, `XPPct: 80`, `SmartAI: true`).
  - 기존 난이도(`casual`/`easy`/`normal`/`hard`)는 `SmartAI: false`로 기존 탐욕 적 AI와 100% 동일하게 동작.
- **정책 보존형 적 전술 평가기**: [enemy_eval.go](../internal/ai/enemy_eval.go), [enemy_weights.go](../internal/ai/enemy_weights.go), [enemy_eval_test.go](../internal/ai/enemy_eval_test.go)
  - 25개 전술 가중치(`KillBonus`, `FocusFireBonus`, `LordHuntWeight`, `HealerHuntWeight`, `CounterWeight`, `LethalRiskWeight`, `SurvRiskWeight`, `BossRiskMult`, `BossHealMult`, `HealWeight`, `StatusWeight`, `BuffWeight`, `AOEBonus`, `MoveAttackDiscount`, `ApproachWeight`, `CohesionWeight`, `TerrainDefWeight`, `RangeKeepWeight`, `GoalBlockWeight`, `ItemHealWeight`, 병법치 사용 `BuffMPBase`·`BuffMPAbundance`·`BuffMPReserveMult`·`BuffThreatBonus`·`MPCostPenalty`).
  - 정책 제약 준수: `react` 미교전 대기, `hold` 이동 금지, `flee`/`run` 목표 지점 직행(공격·아이템 금지), `march` 목표 행군, `DuelFirst` 일기토 우선.
- **순수 Go 경량 신경망 (`EnemyWeightNet`)**:
  - `20 → 20(Tanh) → 25` (**945 파라미터**, JSON 약 **25KB**, 외부 라이브러리/CGO 없음).
  - `//go:embed enemy_deep_weights.json`으로 데스크톱·CLI·안드로이드 바이너리에 직접 내장되어 플랫폼 차이 없이 마이크로초 단위로 추론.
- **학습 도구**: [cmd/_aideep/enemy.go](../cmd/_aideep/enemy.go) (`_aideep -mode enemy`)
  - 상대(아군): 학습된 `deep` AI (`docs/tools-ai-deep-weights.json`).
  - 보상 함수:
    - 적 패배 시: `45 * (1 - aliveAllies / startAllies)` (아군을 많이 줄일수록 고득점)
    - 적 승리 시: `100 + 35 * (1 - rounds / maxRounds) + 45 * max(0, allyOffset)` (승리 최우선 + 적은 턴 소비 보너스 + 아군 레벨 상승 상태 승리 시 최고 보너스)

## 2. 중간 점수 및 학습 기록 (난이도 조정 참고용)

### 2-1. 1차 학습 (10스테이지 `B06,B09,B10,B12,B15,B16,B21,B26,B30R,B31R`, Train/Val 2시드, `Pop=10, Gens=8, σ=0.14`)
- `Val Baseline [GREEDY hard]`: Score **102.02**, 적 승률 **25/40 (62.5%)**, 승리 평균 **9.0턴**
- `Val Baseline [EXTREME-BASE]`: Score **114.40**, 적 승률 **28/40 (70.0%)**, 승리 평균 **7.6턴**
- 세대별 진행:
  - `Gen 01`: TrainBest 117.67 (Mean 108.16) | Val **116.96** (28/40) ★
  - `Gen 02`: TrainBest 116.30 (Mean 108.34) | Val **119.06** (30/40) ★
  - `Gen 03`: TrainBest 124.35 (Mean 111.96) | Val **121.37** (30/40) ★
  - `Gen 04`: TrainBest 118.59 (Mean 113.47) | Val 121.25 (30/40)
  - `Gen 05`: TrainBest 124.38 (Mean 117.17) | Val 116.79 (29/40)
  - `Gen 06`: TrainBest 121.95 (Mean 119.98) | Val **123.79** (31/40) ★
  - `Gen 07`: TrainBest 121.87 (Mean 118.12) | Val 120.93 (30/40)
  - `Gen 08`: TrainBest 124.38 (Mean 120.74) | Val 121.15 (30/40)
- **OOD 120전 (`Seeds=[201..204], Offsets=[0, +2, +4]`)**:
  - `GREEDY (hard)`: **111.47** | 적 승률 66/120 (55.0%) | 평균 9.7턴
  - `EXTREME-BASE`: **125.85 (+14.38)** | 적 승률 74/120 (61.7%) | 평균 8.0턴 (아군 `+0`: 80.0%, `+4`: 47.5%)
  - `EXTREME-DEEP (1차)`: **119.01 (+7.54)** | 적 승률 69/120 (57.5%) | 평균 7.6턴 (2시드 Val 소폭 과적합 확인)

### 2-2. 2차 정규화 학습 (8스테이지 `B06,B09,B12,B15,B16,B26,B30R,B31R`, Train/Val 3시드, `Pop=8, Gens=5`, 은닉층 `σ=0.03`·출력바이어스 `σ=0.14`)
- `Val Baseline [GREEDY hard]`: Score **93.84**, 적 승률 **28/48 (58.3%)**, 승리 평균 **9.8턴**
- `Val Baseline [EXTREME-BASE]`: Score **99.63**, 적 승률 **30/48 (62.5%)**, 승리 평균 **8.0턴**
- 세대별 진행:
  - `Gen 01`: TrainBest 93.82 (Mean 86.50) | Val **100.71** (30/48) ★
  - `Gen 02`: TrainBest 100.08 (Mean 93.56) | Val **105.78** (32/48, **66.7%**) ★ ← **최종 채택**
  - `Gen 03`: TrainBest 96.89 (Mean 93.57) | Val 104.05 (31/48)
  - `Gen 04`: TrainBest 96.48 (Mean 94.14) | Val 101.86 (31/48)
  - `Gen 05`: TrainBest 96.89 (Mean 94.31) | Val 99.96 (30/48)
- **OOD 96전 (`Seeds=[201..204], Offsets=[0, +2, +4]`)**:
  - `GREEDY (hard)`: **85.98** | 적 승률 42/96 (43.8%) | 평균 생존 아군 3.40 | 승리 평균 10.2턴
  - `EXTREME-BASE`: **103.60 (+17.62)** | 적 승률 50/96 (52.1%) | 평균 생존 아군 3.55 | 승리 평균 8.1턴
  - `EXTREME-DEEP (2차)`: **100.82 (+14.84)** | 적 승률 49/96 (51.0%) | 평균 생존 아군 3.60 | 승리 평균 8.4턴
    - 아군 `+0`: GREEDY 59.4% (73.50, 11.2턴) → **EXTREME-DEEP 75.0% (95.05, 8.2턴)**
    - 아군 `+4`: GREEDY 21.9% (74.60, 7.9턴) → **EXTREME-DEEP 34.4% (109.95, 6.0턴)**
    - 특히 `B16` 83%→**100%**, `B15` 83%→**100%**, `B31R` 8%→**33%(BASE 50%)**

### 2-3. 3차 학습: 병법치·버프 가중치 5개 추가 (2026-12-22, 출력 25) — **채택하지 않음, 내장 가중치는 `{}`(`EXTREME-BASE`) 유지**
- 12스테이지 `B06,B09,B10,B12,B15,B16,B23,B26,B29R,B30R,B31R,B37R`(`#30` 제보 스테이지는 B09), Train/Val 3시드, `Pop=10, Elite=3, Gens=8`, 은닉층 `σ=0.03`·출력바이어스 `σ=0.14`.
- Val 72전: GREEDY 77.86, `EXTREME-BASE` 94.22, 최고 95.81(2세대, 42/72). 이후 세대는 넘지 못했다.
- `EXTREME-DEEP`과 `EXTREME-BASE`의 점수 차이(같은 전투끼리 짝비교, ±표준오차):

| 비교 | 전투 수 | DEEP − BASE | 바이어스만 − BASE |
|---|---:|---:|---:|
| 학습 풀, 시드 201~204 | 144 | +0.61 ± 2.22 | +0.49 ± 2.22 |
| 학습 풀, 시드 301~304 | 144 | +9.16 ± 3.44 | +6.75 ± 2.84 |
| 학습 풀, 시드 401~408 (기준을 미리 정한 최종 비교) | 288 | **−0.34 ± 1.76** | −0.25 ± 1.76 |
| 학습 밖 6스테이지, 시드 301~304 | 72 | +1.81 ± 9.28 | −2.31 ± 8.25 |
| 학습 밖 6스테이지, 시드 401~408 | 144 | +2.01 ± 2.12 | +1.93 ± 2.13 |

  학습 밖 스테이지는 `B19,B22,B28R,B36R,B38R,B40R`. 시드 401~408은 같은 날 바뀐 최신 규칙·데이터로 쟀다.
- 학습된 병법치 바이어스: `BuffMPBase` +0.41, `BuffMPAbundance` +0.10, `BuffMPReserveMult` −0.03, `BuffThreatBonus` +0.13, `MPCostPenalty` −0.19(버프를 조금 더 쓰는 쪽). 점수 차이가 없으니 뜻 있는 경향으로 보지 않는다.
- 얻을 것이 적었던 까닭으로 보이는 것: 책사가 아군과 가까운 차례에 병법치가 모자란 비율이 `EXTREME-BASE`에서 이미 0~2%다.
- 시드 4개(144전)로는 ±9점이 우연히 나온다. 다음 학습은 시드 8개 이상의 짝비교로 판정한다: `_aideep -mode enemy-eval -nets 이름=경로 -seeds ...`.
- **남은 약점**: 최종 비교에서 `EXTREME-BASE`(106.55)는 GREEDY(109.32)보다 낫지 않았다(−2.77 ± 5.73). `B12`는 적 승리 8/24 대 23/24, `B23`은 3/24 대 9/24로 전술 AI가 오히려 약하다.
- 기록: `result/20261222/enemy-ai-mp-deep/`.

## 3. 추후 난이도 하향/조정 가이드
- **가장 강한 단계**: 현재 적용된 `extreme` (`EnemyShift: 0.15`, `SmartAI: true`)
- **조금 낮추고 싶을 때**: `game.json`에서 `extreme`의 `EnemyShift`를 `0.15 → 0.08` 또는 `0.0`으로 낮추면 스탯 보정은 `어려움` 수준으로 유지하면서 똑똑한 적 전술 AI만 체험 가능.
- **중간 단계 모델로 교체하고 싶을 때**: `internal/ai/enemy_deep_weights.json`을 `{}`로 두면 즉시 `EXTREME-BASE`(`DefaultEnemyWeights()`)로 동작.
