# 기준선 테스트 (개편 전, 워크트리 HEAD 5bf4146d + 미추적 파일 29개 복사)

실행: `make test-design`, `make test-bug`(content -skip / 나머지 internal), `go test ./internal/ai ./internal/autoplay` — 모두 GOFLAGS=-p=1, lockf로 하나씩.

## 개편 전부터 실패하던 테스트 19건 (개편과 무관한 기존 실패, 회귀 판정의 기준선)

| 패키지 | 테스트 | 첫 원인 줄 |
|---|---|---|
| content(design) | TestDuelCutInPortraitsExist | 컷인 JPEG 1개 없음 |
| content | TestEveryStageNamesItsAITurnArmies | army_names_test.go:28 |
| content | TestShopsKeepWhatWasSoldBefore | explore37r_fancheng 상점 목록(작업 중인 37장) |
| content | TestWaypointActs | waypoint_acts_test.go:57 |
| core | TestCampaignPlaysThroughWithEveryBonusObjective / NoBonusObjective | campaign_content_test.go:205 |
| core | TestCoalitionArrivalAndControl | coalition_test.go:51 |
| core | TestHiddenDifficultyCombatBiases | difficulty_test.go:156 (명중 보정 비율 혼합 변경) |
| core | TestExcludedOfficersGainOneLevelOnVictory | excluded_level_test.go:26 |
| core | TestSpawnOverrides | preview differs |
| duel | TestDuelRoundsFollowTheMightGap | b36r·b38r 일기토 합 수 |
| gui | TestBattleZoomOutToCanvas | nil pointer panic |
| sprite | TestRenderMatchesExporter | testdata png 없음 |
| autoplay | TestB02NorthSouthCampsHoldUntilRound4 | B02 진영 속도 |
| autoplay | TestRouteBattleNodesRomance | calibrate_test.go:26 |
| autoplay | TestLearningSavesForPreferredTrait | prep_test.go:41 |
| autoplay | TestVarietyLearningUsesGrantedTraits | variety_test.go:100 |

통과 패키지: assetpack, cli, cloudsave, duelview, mapedit, replay, session, storage, ai, scenes, scenemap, scenegraph.
로그: 이 폴더의 test-design.log, test-bug-content.log, test-bug-rest.log, test-ai-autoplay.log

## 보충 (구현 1이 확인, P-301)
기준선 `make test-design`이 content에서 멈춰 아래 4건이 빠져 있었다. 기준선 사본(HEAD + 미추적 파일)에서도 같은 4건이 실패함을 확인: scenemap·scenegraph 패키지의 기존 실패 4건(개편 무관). 회귀 판정 기준선에 포함.

## 보충 2 (수정 역할(최종 검증 후), 2026-12-20 — P-343·P-384·P-438)
- gui: 기준선 실행은 TestBattleZoomOutToCanvas 패닉에서 끊겨 아래 8건이 목록에 없었다. 최종 검증이 개편 전 사본(HEAD + 미추적 파일)에서 `go test ./internal/gui -skip TestBattleZoomOutToCanvas -timeout 30m`으로 같은 8건이 같은 줄·메시지로 실패함을 확인했다(verify-final/logs/gui-baseline-copy.log). 회귀 판정 기준선에 넣는다.
  - TestChangesOfPlaceAndArrangementStillFade, TestExploreDoorsMatchInside, TestMapExitsOpen, TestExplorePeopleApart, TestExplorePeopleSpaced, TestExploreChatterBubblesDoNotOverlap, TestExplorePeopleStandByTheirPost(탐험 배치·문·출구·말풍선 7, P-343), TestMapFXDemoPaintsAValidMapAndTheArtIsLoaded("the demo shows no damaged cell", P-384).
- core TestHiddenDifficultyCombatBiases: 기준선 실패는 그대로지만 effectiveDouble 하위 시험은 개편 뒤 통과한다(나머지 하위 시험의 실패 줄·메시지는 기준선과 같음).
- autoplay TestB02NorthSouthCampsHoldUntilRound4: 개편 뒤 실패 하위 시험이 easy → casual로 바뀌었다. 원인은 동맹 AI 장수·병사의 계통 무료 특성(명중 증가·대비)과 조조 다재다능 — 의도된 변화의 부작용(문제와해결 P-482, 탐침 fix-final/b02-probe-*.txt). 회귀 판정은 "이 시험의 실패"로 본다.
