# 상황 적응형 AI 가중치 딥러닝 (`ContextWeightNet`)

전투 AI 휴리스틱 상수 20개(`ai.Weights`)와 `autoplay.Genome` 전투 파라미터 4개(`N, M, W, XP`)를 변수화하고, 라운드당 1회 24차원 상황 피처로 로그-스케일 잔차를 동적 예측하는 `ContextWeightNet`의 설계·학습·검증 백업 문서다.

## 1. 구조 요약
- **가중치 변수화**: [weights.go](../internal/ai/weights.go), [eval.go](../internal/ai/eval.go), [tactics.go](../internal/ai/tactics.go)
  - `Eval.Weights`가 `nil`이면 `DefaultWeights()`를 사용해 기존 동작과 100% 호환된다.
- **신경망 & 가드레일**: [context_weights.go](../internal/ai/context_weights.go), [context_weights_test.go](../internal/ai/context_weights_test.go)
  - **입력 (`ContextFeatures`, 24차원)**: 승리 조건 타입(5), 목표 거리·턴 여유·경로 적 밀집도(5), 전력비·주군 위협·빈사 비율(8), 자원·부가목표·일기토·교전 거리(6).
  - **모델 (`ContextWeightNet`)**: `24 → 24(Tanh) → 24` (`1,200` 파라미터), 0-초기화 시 `DefaultWeights()`와 동일.
  - **가드레일 (`SafeWeightsFromResiduals`)**: 계층별 로그-스케일 클램핑(`MoveAttackDiscount <= 1.0`, `LordWeight [4.0, 7.5]`, `VitalGoalRisk [1.8, 4.0]`), 대소관계 제약(`ScreenRisk <= 0.8*WaveWeight`, `GoalDelaySubPen < LordWeight`, `SubGoalVitalCap < VitalGoalRisk`), OOD 피처(`|x| > 3`) 시 잔차 수축 폴백.
- **실행 연결**: [prep.go](../internal/autoplay/prep.go) (`RulePlayer.WeightNet`)
  - 아군 라운드 시작 시 1회 추론 후 해당 라운드 전체 유닛에 공유하며, 라운드 간 EMA 평활화(`α=0.35`)를 적용한다.
- **학습 도구**: [cmd/_aievo/main.go](../cmd/_aievo/main.go) (고정 가중치 CEM), [cmd/_aideep/main.go](../cmd/_aideep/main.go) (Disjoint Train/Val/OOD CEM)
- **학습된 가중치 백업**: [tools-ai-deep-weights.json](tools-ai-deep-weights.json)

## 2. 검증 결과 (`romance`, `hard`, `best.json` 특성 고정)
- **고정 가중치 CEM (`_aievo`, 6세대)**: `B31R`(`-0.80`)·`B10`(`-0.50`)·`B15`(`-0.50`)이 개선된 반면 `B21`(`+0.80`)·`B06`(`+0.40`)·`B16`(`+0.40`)이 악화되어 전체 `Trim8Score`는 `806.54 → 805.72(-0.82)`로 트레이드오프가 확인되었다.
- **`ContextWeightNet` Disjoint CEM (`_aideep`, `Train=[1..4]`, `Val=[101..104]`, `Pop=12, Gens=8`)**:
  - `Val` 점수: 기준선 `82.94` → `Gen 06` **`86.58`**
  - **OOD 10시드 전체 34스테이지 회귀 검증 (`Seeds = 201..210`)**:
    - `BASE`: 완클 `8/10`, `Trim8Score` **`559.60`**, `Trim8재도전` **`24.88`**, 평균 부가목표 `14.70`
    - `DEEP`: 완클 **`10/10`**, `Trim8Score` **`785.37 (+225.78)`**, `Trim8재도전` **`19.75 (-5.12)`**, 평균 부가목표 **`14.80`**
    - 비타겟 24개 스테이지 최악 퇴행: `B30R (+0.10)`
    - 타겟 10개 평균 재도전 변화: `B31R -1.30`, `B12 -0.90`, `B15 -0.80`, `B09 -0.60`, `B10 -0.60`, `B22 -0.60`, `B19 0.00`, `B16 +0.10`, `B06 +0.20`, `B21 +0.90`
