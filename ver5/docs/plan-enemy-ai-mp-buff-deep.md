# 적 AI 병법치(MP)·버프 가중치 딥러닝 최적화 작업 명세서

> **결과 (2026-12-22)**: 구현·학습·검증 완료. 학습 모델은 채택 기준에 못 미쳐 내장 가중치는 `{}`로 유지했다. [tools-ai-enemy-deep-weights.md](tools-ai-enemy-deep-weights.md) 2-3 참고.  
> **용도**: 새 세션에서 그대로 읽고 구현·학습·검증까지 바로 진행하기 위한 핸드오프 문서  
> **관련 이슈**: 버그 리포트 `#30` (비전투 적군·책사의 `조준·대비·견고` 남발 및 MP 고갈 문제)  
> **선행 문서**: [tools-ai-enemy-deep-weights.md](tools-ai-enemy-deep-weights.md)

---

## 1. 배경 및 현재 상태 (2026-12-22 기준)

`#30` 수정에서 [ver5/internal/ai/enemy_eval.go](../internal/ai/enemy_eval.go)의 치명적 버그와 기본 안전장치는 이미 반영되어 있다.

### 이미 반영된 수정 (`enemy_eval.go`)
1. **거절 점수 역전 수정**: `enemyRejectScore = -1e6` 도입 (기존 `-5`가 `wait` 점수 `-13`을 이기던 버그 해결).
2. **중복 버프 차단**: `buffAlreadyActive()` — 지속 버프가 2턴 이상 남았으면 재시전 금지.
3. **1턴 소모형 준비 기술 차단**: `PrepConsume` 스킬(`조준` 등)은 `canStrikeAnyAllyNow()`가 참일 때만 허용.
4. **위험도 맵 + 교전 거리 게이팅**: `ev.allyThreatDmg[pt] > 0`이거나 교전 직전 거리 밖이면 버프 거절.
5. **주력 책략 MP 예약 + 병법치 여유율 가중치** *(현재 고정 휴리스틱)*:
   - [enemy_eval.go:640-713](../internal/ai/enemy_eval.go#L640-L713):
     - `if primaryCost > 0 && remMP < primaryCost && !anyThreat { return enemyRejectScore }`
     - `if inDanger { val *= 1.25 }`
     - `mpScale := 0.45 + 0.85*mpRatio`
     - `return sum*ev.wt.BuffWeight*mpScale - float64(p.Cost)*0.3`
   - 참고: [bug_30.json.gz](../../result/20261222/bug-reports-17-36/saves/bug_30.json.gz) 기준 2턴 비전투 낭비 버프 **7회 → 0회** 확인 완료.

### 아직 남아 있는 과제 (이번 작업의 목표)
위 5번의 MP 예약 배수·병법치 여유율 계수·위험도 보너스·MP 비용 페널티가 **고정 상수**로 박혀 있다.  
이를 `EnemyWeights`의 **학습 가능 파라미터**로 승격해 `EnemyWeightNet`이 전황(남은 턴, 적 전체 MP 비율 `f[18]`, 교전 거리 `f[17]`, 전선 밀집도 `f[19]`)에 따라 동적으로 조절하고, `cmd/_aideep -mode enemy` CEM 학습으로 최적화한다.

---

## 2. 아키텍처 설계

### 2-1. `EnemyWeights` 확장 (`ver5/internal/ai/enemy_weights.go`)
기존 20개 가중치에 아래 **5개(총 25개)**를 추가한다.  
*(유닛 개별 `mpRatio`는 `enemy_eval.go`에서 실시간 계산하고, `EnemyWeightNet`은 전투 전역 컨텍스트 `f[0..19]`에 따라 그 곡선의 기울기와 임계치를 조절하는 구조)*

| 인덱스 | 필드명 | 기본값 (`DefaultEnemyWeights`) | 안전 범위 (`resScale`) | 역할 |
|---:|---|---:|---|---|
| `20` | `BuffMPBase` | `0.45` | `[0.05, 1.00]` (`span 0.70`) | MP가 바닥일 때 버프 기본 배율 |
| `21` | `BuffMPAbundance` | `0.85` | `[0.05, 2.50]` (`span 0.80`) | 남은 MP 비율(`mpRatio`)에 비례하는 가산 배율 (`mpScale = BuffMPBase + BuffMPAbundance*mpRatio`) |
| `22` | `BuffMPReserveMult` | `1.00` | `[0.25, 2.50]` (`span 0.70`) | 비위급 시 버프 후 최소 남겨 둘 주력 책략 MP 배수 (`remMP < int(math.Round(float64(primaryCost)*wt.BuffMPReserveMult))`) |
| `23` | `BuffThreatBonus` | `1.25` | `[1.00, 2.50]` (`span 0.65`) | 위험도 맵(`allyThreatDmg[pt] > 0`) 안 대상에게 버프 시 추가 배율 |
| `24` | `MPCostPenalty` | `0.30` | `[0.05, 1.20]` (`span 0.75`) | `scoreCombat`/`scoreStatus`/`scoreBuff`/`scoreHeal`의 스킬 MP 소모당 페널티 (기존 고정 `0.30` / `0.25`) |

> **안전 불변식 (학습으로도 깨지지 않게 유지)**:
> - `enemyRejectScore = -1e6`, `buffAlreadyActive()`, `PrepConsume` 사거리 체크, 비교전/비위험 원거리 버프 차단은 **하드 가드**로 유지한다. 학습 파라미터는 어디까지나 "유효한 후보 안에서 MP를 얼마나 아끼고/공격적으로 쓸지"만 조절한다.

### 2-2. `EnemyWeightNet` 차원 변경 (`ver5/internal/ai/enemy_weights.go`)
- `EnemyFeatureDim = 20` (유지 — 이미 `f[17]` 평균 거리, `f[18]` 적 전체 MP 비율, `f[19]` 전선 아군 비율 포함)
- `EnemyHiddenDim = 20` (유지)
- `EnemyOutputDim = 20 → 25`
- `EnemyParamCount = 20*20 + 20 + 20*25 + 25 = 945` (기존 840 → +105 params, JSON 약 25KB, 추론 속도 변화 사실상 없음)
- **주의**: `DefaultEnemyWeightNet()`은 `len(net.W2) == EnemyOutputDim*EnemyHiddenDim`을 검사하므로, 차원을 25로 올린 뒤 기존 `enemy_deep_weights.json`(20 출력)은 자동 무시되고 `NewZeroEnemyWeightNet()`으로 폴백된다. 학습 완료 후 새 가중치를 `ver5/internal/ai/enemy_deep_weights.json`에 저장(또는 베이스라인이 더 좋으면 `{}` 유지)해야 한다.

### 2-3. `enemy_eval.go` 연결 (`ver5/internal/ai/enemy_eval.go`)
- `scoreBuff`:
  - `if inDanger { val *= ev.wt.BuffThreatBonus }`
  - `reserve := int(math.Round(float64(primaryCost) * ev.wt.BuffMPReserveMult))`
  - `if primaryCost > 0 && remMP < reserve && !anyThreat { return enemyRejectScore }`
  - `mpScale := ev.wt.BuffMPBase + ev.wt.BuffMPAbundance*mpRatio`
  - `return sum*ev.wt.BuffWeight*mpScale - float64(p.Cost)*ev.wt.MPCostPenalty`
- `scoreStatus` / `scoreHeal` / `scoreCombat`:
  - MP 비용 차감 항에 `ev.wt.MPCostPenalty` 반영 (회복은 `0.85 * ev.wt.MPCostPenalty` 등 기존 비율 유지).
  - 단, **MP 여유가 적을수록 공격/상태 책략도 낭비하지 않도록** 일반 `scoreCombat`의 마법/상태 스킬에도 경량 MP 보정(`mpRatio` 기반)을 넣을지 여부는 1차 실험 결과 보고 판단.

### 2-4. 학습 스테이지 풀 보강 (`ver5/cmd/_aideep/enemy.go`)
책사·버프 유닛이 많이 등장하고 장거리 대기 턴이 있는 스테이지를 학습·검증 풀에 반드시 포함한다.
- 기존 2차 정규화 학습 풀: `B06,B09,B12,B15,B16,B26,B30R,B31R`
- **추가 권장**:
  - `#30` 제보 스테이지(책사·활병 대기 구도가 있는 맵 — `bug_30.json.gz`의 `Stage` ID 확인)
  - 책사/군사/도사 비율이 높은 중·후반 스테이지 2~3개 추가(총 10~12스테이지)
- `cmd/_aideep/enemy.go`에 **MP/버프 진단 로그** 추가(선택):
  - 평가 요약(`enemyEvalSummary`)에 `AvgWastedBuffs`(비위협 상태 버프 수) 또는 `CasterDryRate`(교전 시 책사 MP 부족 비율)를 함께 출력하면 학습이 실제로 책사 MP 관리를 개선했는지 숫자로 확인 가능.

---

## 3. 단계별 실행 체크리스트

### Step 1. 코드 수정 & 단위 테스트
1. `ver5/internal/ai/enemy_weights.go`:
   - `EnemyWeights`에 5개 필드 추가 및 `DefaultEnemyWeights()` 기본값 설정
   - `EnemyOutputDim = 25`로 갱신
   - `SafeEnemyWeightsFromResiduals`에 `z[20..24]` 매핑 추가
2. `ver5/internal/ai/enemy_eval.go`:
   - `scoreBuff`, `scoreStatus`, `scoreHeal`, `scoreCombat`에 새 가중치 연결
3. `ver5/internal/ai/enemy_eval_test.go` & `ver5/internal/ai/caster_test.go`:
   - `TestEnemyWeightNetRoundTripAndZeroInit` 통과 확인 (`EnemyParamCount` 자동 반영)
   - `BuffMPReserveMult` 높음 vs 낮음, `BuffMPAbundance` 변화에 따른 책사 버프 선택 단위 테스트 추가
   - 기존 `TestSmartAIHoldUnitsDoNotWasteMPOnIdleBuffs` 통과 확인
4. 실행:
   ```bash
   cd ver5 && go test -v ./internal/ai -count=1
   ```

### Step 2. 베이스라인 확인 & CEM 학습 실행
1. 먼저 `enemy_deep_weights.json`을 임시로 `{}`로 두거나 새 출력 경로(`../result/YYYYMMDD/enemy-ai-mp-deep/weights.json`)로 학습:
   ```bash
   cd ver5 && caffeinate -d -i go run ./cmd/_aideep \
     -mode enemy \
     -ally-net docs/tools-ai-deep-weights.json \
     -targets B06,B09,B12,B15,B16,B26,B30R,B31R \
     -pop 10 -elite 3 -gens 8 \
     -out ../result/$(date +%Y%m%d)/enemy-ai-mp-deep/enemy_deep_weights.json
   ```
   *(필요 시 `bug_30.json.gz`의 스테이지를 `-targets`에 추가하고, 과적합 방지를 위해 `sigma`는 기존처럼 출력 바이어스 `0.14` / 은닉층 `0.03` 유지)*
2. **채택 기준 (OOD 96~120전 기준)**:
   - `EXTREME-DEEP` OOD `AvgReward`와 적 승률이 `GREEDY (hard)`는 물론 **`EXTREME-BASE` (zero-init)** 보다도 유의미하게 높을 것.
   - 만약 `EXTREME-BASE`가 OOD에서 여전히 최고점이면, 과적합된 가중치를 무리하게 넣지 말고 `DefaultEnemyWeights()`의 상수만 학습된 바이어스 평균(`b2`)으로 반영한 뒤 `enemy_deep_weights.json`을 `{}` 또는 바이어스 전용 모델로 채택한다.

### Step 3. 실전 세이브 & 전체 회귀 검증
1. `bug_30.json.gz` (`result/20261222/bug-reports-17-36/saves/bug_30.json.gz`) 로드 테스트:
   - 수정·학습된 `DefaultEnemyWeightNet()`으로 2턴 적 행동 시뮬레이션 시 비전투 `조준·대비·견고` 남발이 **0회** 유지되는지 확인.
   - 반대로 아군이 실제 사거리/위협권에 진입했을 때 책사가 MP가 남아 있어 공격·상태·회복 책략을 정상 시전하는지 확인.
2. 테스트 및 문서화:
   - `cd ver5 && go test ./internal/ai ./internal/autoplay -count=1`
   - `ver5/docs/tools-ai-enemy-deep-weights.md`에 3차 학습 기록(Train/Val/OOD 점수, 학습된 바이어스 경향) 추가
   - `ver5/docs/history.md` 기록 및 `result/YYYYMMDD/enemy-ai-mp-deep/` 결과 폴더 정리

---

## 4. 참고 파일 위치
- [ver5/internal/ai/enemy_weights.go](../internal/ai/enemy_weights.go) — `EnemyWeights`, `EnemyWeightNet`, `ExtractEnemyContextFeatures`
- [ver5/internal/ai/enemy_eval.go](../internal/ai/enemy_eval.go) — `scoreCombat`, `scoreBuff`, `scoreStatus`, `scoreHeal`, `minPrimarySpellCost`
- [ver5/internal/ai/enemy_deep_weights.json](../internal/ai/enemy_deep_weights.json) — `//go:embed` 내장 가중치 JSON
- [ver5/internal/ai/caster_test.go](../internal/ai/caster_test.go) — `TestSmartAIHoldUnitsDoNotWasteMPOnIdleBuffs`
- [ver5/internal/ai/enemy_eval_test.go](../internal/ai/enemy_eval_test.go) — `EnemyWeightNet` 및 극한 AI 단위 테스트
- [ver5/cmd/_aideep/enemy.go](../cmd/_aideep/enemy.go) — `-mode enemy` CEM 학습기 및 OOD 평가기
- [result/20261222/bug-reports-17-36/saves/bug_30.json.gz](../../result/20261222/bug-reports-17-36/saves/bug_30.json.gz) — `#30` 재현 세이브
