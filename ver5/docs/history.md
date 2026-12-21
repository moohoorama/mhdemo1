## 2026-12-21 연의 루트 출진 축소 8개 스테이지 밸런스 재조정

- ver5/assets/scenario/hero/stage22.json, stage29r.json, stage30r.json, stage31r.json, stage32r.json, stage34r.json, stage35r.json, stage36r.json: 출진 정원 축소에 맞춰 네임드 장수·전선 구도·기믹은 유지하면서 적 일반병 머릿수와 `Shift`를 재조정하고(B22는 `Allies` 본군/별동대 교차 배치로 6명 출진 시 관우 단독 배치 방지, B29R은 `TurnLimit 25→28`), `rule` AI(`hard · romance`) 기준 B22 `+7`, B29R `+4`, B30R `-2`, B31R `+3`, B32R `+2`, B34R `+5`, B35R `+6`, B36R `+7`로 전 스테이지 목표 난이도 달성 — 줄어든 출진 수에 맞는 전투 난이도와 턴 피로도 균형 확보.
- result/20261221/romance-sortie-max-reduction/balance-report.md: 12개 스테이지 전후 밸런스 측정·조정 결과 기록.

## 2026-12-21 연의 루트 12개 스테이지 출진 정원(Max) 축소

- ver5/assets/scenario/hero/stage22.json, stage23.json, stage24.json, stage25.json, stage29r.json, stage30r.json, stage31r.json, stage32r.json, stage34r.json, stage35r.json, stage36r.json, stage39r.json: 각 스테이지 `Max`를 B22=6, B23=6, B24=5(+2), B25=6, B29R=7(+1), B30R=6, B31R=6, B32R=6(+2), B34R=6, B35R=6, B36R=8, B39R=10으로 축소 — 중·후반 출진 부대 과다로 인한 조작 피로를 줄이고 후속 밸런스 조정 기준으로 삼기 위함.
- ver5/assets/scenario/hero/stage25.json, story25.json: B25 전투 명칭을 `신야 전투` → `백하 전투`로 변경 — B23(`신야 전투`)과의 명칭 중복 해소.
- result/20261221/romance-sortie-max-reduction/report.md: 변경 내역과 B23/B25 명칭 제안 정리.

## 2026-12-21 B22 강하 전투 고순 강제 출전 해제 및 2턴 장무 총공세 이벤트

- ver5/assets/scenario/hero/stage22.json: `Required`·`Groups[1].Required`에서 `gaoshun`을 제거하고 `StandIns`를 삭제했으며, 북측 산적 초기 정책을 `react`로 맞추고 2턴 복면군 등장 직후 장무 대사·공격 모션(`attack`)·총공격 선언과 적군(`north`·`south`) `assault` 전환 이벤트(`zhangwu-charge`) 추가 — 강하 전투 편성 자유도를 높이고 2턴 복면군 등장에 대한 장무의 반응과 적 총공세 연출을 구현.
- ver5/internal/core/split_sortie_test.go: B22 필수 출전 검증 갱신 및 `TestB22Turn2ZhangWuCharge` 추가 — 고순 강제 해제와 2턴 장무 대사·공격 모션·총공세 AI 전환 회귀 방지.
- result/20261221/b22-gaoshun-and-zhangwu-event/: B22 출진 화면 캡처, 2턴 장무 이벤트 프레임·MP4 및 검증 리포트 저장.

## 2026-12-21 적벽 군선 전사자와 본편 타이틀 적용

- ver5/tools/title_reel/redcliff.py, ver5/assets/graphics/title/redcliff/shot.json: 전선 16척 중 5척에 위군 경보병 1·4안의 자세와 선체 기준 위치를 지정 — 불길과 깃대를 피해 갑판에 한 명씩 배치한다.
- ver5/internal/gui/title_redcliff.go, uidemo_titleredcliff.go, title_reel.go: 본편과 데모에서 실시간 적벽 장면을 공유하고 연의 27장 결산부터 연의 번성 해금 전까지 표시 — 선체와 전사자의 움직임을 맞추고 세로 메뉴 위에 갑판 두 곳을 보여준다.
- ver5/internal/gui/title_redcliff_test.go, title_fancheng_test.go, ver5/internal/sprite/testdata/units/prone_1.png, prone_4.png: 진행 기록, 반복, 게임 복귀 및 전사자 도트 검증 추가 — 가상 단독 기록과 연의 번성의 우선순위를 지킨다.
- docs/intro_new_concept/README.md: 적벽 승인과 적용 시점, 검토용 캡처 및 재현 방법 기록 — 이전 시안과 본편 상태를 구분한다.

## 2026-12-21 타이틀 배경 전면 실시간 렌더링 전환 및 회맹 계단·백문루 성가퀴 수정

- ver5/internal/gui/title_canvas.go, title_reel.go, title_fancheng.go: 사전 렌더링 타일 아틀라스(`bakedLoop`)를 완전히 제거하고 모든 타이틀 배경이 네이티브 1× 픽셀 아트에서 `ebiten.FilterPixelated`로 균일하게 출력되도록 전환 — 비정수 `FilterNearest` 이중 리샘플링으로 인한 도트 우그러짐을 해소한다.
- ver5/internal/gui/title_coalition.go: 반동탁연맹 회맹을 게임 원본 `.spr`·소품·실시간 군기·화로 화염으로 실시간 렌더링하고, 단상 계단 우측면(`u=+23`)을 지면(`z=0`)까지 목재 판벽·하단 걸레받이·경사 보·기둥·지면 그림자로 마감했으며, 외곽 프로시저럴 목책을 게임 기존 울타리 스프라이트(`fence_05`, `fence_10`, `fence_09`, `fence_12` + 그림자)로 교체 — 계단 하부 공백과 이질적인 울타리를 게임 본편 자산과 통일한다.
- ver5/internal/gui/title_baimen.go: 백문루의 비를 게임 실제 `scenemap` 타일(`floor_rampart`, `rwall`, `rrim` 성가퀴, `F` 수몰 타일, `baimen_tower`, `brazier`)과 CPU 조합 여포 35px 방천화극 스프라이트·실시간 빗줄기·안개로 실시간 렌더링 — 폴리곤 임시 성가퀴를 기존 성벽/성가퀴 타일 기반으로 교체한다.
- ver5/internal/gui/title_xuzhou.go, title_longzhong.go, title_changban.go: 서주 불탄 마을(실시간 하천/파손 목교 `Field` + 실시간 회전 수차 + 불꽃·연기·불씨), 융중의 봄(`S_vil_peace` `drawSceneMap` + 호흡/기울임 + 햇살 + 대잎), 장판교(`map03` 하천·목교 `Field` + 실시간 장수/병사/수목 흔들림)를 전면 실시간 렌더링으로 전환한다.
- ver5/assets/graphics/effects/{coalition,xuzhou,baimen,longzhong,changban}.{png,idx}: 구운 타일 아틀라스 10개 파일(~38.7 MB) 삭제 — APK 및 저장소 용량을 절감한다.
- ver5/internal/gui/title_coalition_test.go, title_dangyang_test.go, docs/intro_new_concept/README.md: 실시간 타이틀 전환에 맞춰 단위 테스트와 문서를 갱신한다.

## 2026-12-21 적벽대전 3안 실시간 렌더링 시안

- .agents/skills/title-intro/SKILL.md, docs/intro_new_concept/README.md: 게임 시작과 진행도별 타이틀에 장면 엔진 실시간 렌더링을 명시하고 적벽 시연 경로 기록 — 검토용 영상과 런타임 에셋을 구분한다.
- ver5/tools/title_reel/redcliff.py, assets/graphics/title/redcliff/{map.json,shot.json,galley.png}: 언덕, 황무지, 흙둑과 잔교, 잔해를 배치하고 육구 전선을 원본 크기로 사용 — 군세가 지나간 나루를 구현한다.
- ver5/tools/doteditor/units/prone_{1,4}.yaml, assets/sprites/prone_{1,4}.spr: 1안 하체 수정본과 4안을 경보병 진영색 태그로 추가 — 네 방향 전사자를 개별 배우로 배치한다.
- ver5/internal/gui/uidemo_titleredcliff.go, uidemo_titleredcliff_test.go: 실제 장면 맵과 전장 화염을 쓰는 12초 데모와 배우 고정·갑판 화염 순환 검사 추가 — 본편 해금 변경 없이 검토한다.
- ver5/internal/gui/field_night.go: 지면 불빛을 기존 셀 정렬 순으로 합성 — 광원이 겹치는 곳에서 순회 순서에 따른 밝기 오차를 줄인다.

## 2026-12-21 타이틀 렌더링 방식 확인

- docs/intro_new_concept/README.md, result/20261221/title-render-audit/summary.md: 실시간 장면 렌더링 필수 조건과 전환 대상 네 배경, 전사자 1안 승인 기록 — 제작용 미리보기와 본편 재생 방식을 구분한다.

## 2026-12-21 전사자 1안 하체 경계

- result/20261221/prone-hip/make.py, docs/intro_new_concept/README.md: 1안만 엉덩이와 다리 사이의 검은 선을 진영색으로 변경 — 하체가 자연스럽게 이어지도록 한다.

## 2026-12-21 적벽 경보병 원화 기반 도트

- result/20261221/prone-blind/{1,4}-{SW,NW}.txt, draw.py, export.py, docs/intro_new_concept/README.md: 원화에서 네 자세를 새로 찍고 흑백 비교 검토와 진영색 검사 결과를 기록 — 서 있는 경보병과의 화풍 일치 여부를 본편 적용 전에 확인한다.

## 2026-12-21 적벽 나루와 경보병 전사자 시안

- result/20261221/redcliff-ridge/make.py, battle.png, docs/intro_new_concept/README.md: 전사자 체격 재작화 및 구형 나무를 낮은 언덕과 황무지로 교체한 원화 기록 — 전사자의 체격과 나루 지형을 본편 적용 전에 검토한다.

## 2026-12-21 정수 배율 UI 캡처 프리셋 및 스킬 추가

- ver5/cmd/_uidemo-vm/main.go, preset_test.go: 정확한 정수 배율(`uiPx = 2.0` 또는 `1.0`)로 캡처하는 `-preset` 플래그(`desktop2x`, `phone-land2x`, `phone-port2x`, `desktop1x`, `phone-land1x`, `phone-port1x`)와 정수 배율 검증 테스트 추가 — 비정수 배율(예: `2400×1080 @ 160%`의 `uiPx=2.033`)로 인한 1px 도트·테두리 우그러짐과 1배 저해상도 한글 뭉개짐을 방지한다.

## 2026-12-21 출전 준비 모핑 UI 및 수납형 상세 서랍 개편

- ver5/internal/gui/sortie.go, sortie_unified.go, party.go: 출전 편성(위 출전칸/아래 대기칸 얼굴+부관 카드, 클릭 시 출전↔대기 토글 및 고정·정원초과 시 `ui-denied` 취소음+흔들림)과 장수 관리(얼굴 1열 정렬, 부관 1줄 들여쓰기 분리, 이동 완료 후 목록 텍스트 페이드인)를 `math.Sin(0..90°)` 모핑 및 수납형 상세 서랍(Peek Drawer)으로 통합 — 별도 2페이지 전환 대신 하나의 화면에서 직관적으로 편성과 관리를 오간다.
- ver5/internal/gui/officer_window.go: 세로(Portrait) 상단 1줄 가로 장수 스트립에서 부관을 주장 오른쪽에 약간 작고 가깝게 배치하고 주장+부관을 점선 rounded rectangle(`strokeDashedRoundedRect`)로 묶도록 개편 — 세로 관리 모핑 도착점과 시인성을 일치시킨다.
- ver5/internal/gui/uidemo_sortie.go, sortie_deputy_test.go: 모핑 전환·수납 서랍·출전/대기 토글 및 `ui-denied` 취소음 검증과 데모 스크립트 갱신 — 데스크톱 가로(1280×850) 및 모바일 세로(1080×2400) 캡처와 단위 테스트로 회귀를 방지한다.

## 2026-12-21 타이틀 인트로 스킬 제작 순서 보완

- .agents/skills/title-intro/SKILL.md: 벡터 구도 다음에 기존 게임 스프라이트를 첨부한 AI 그림 시안 제작과 승인 시안의 도트화 단계 추가 — 반동탁연맹에서 사용한 실제 작업 순서를 재현한다.

## 2026-12-20 백문루의 비 구도 검토

- docs/intro_new_concept/README.md, result/20261220/baimen-rain-2/{design.md,draw.py,index.html,PNG}: 백문루와 여포의 시선 및 화면 크기를 달리한 세 구도와 재현 경로 기록 — 서주 다음 타이틀 구도를 본편 적용 전에 비교한다.

## 2026-12-20 서주 불탄 마을 타이틀 적용

- ver5/internal/gui/title_reel.go, title_coalition.go: 12장부터 서주를 선택하고 회맹과 타일 재생기를 공유 — 당양과 번성의 우선순위를 유지하면서 서주를 10초마다 반복한다.
- ver5/tools/title_reel/coalition.js, xuzhou.sh, ver5/assets/graphics/effects/xuzhou.png, xuzhou.idx: 승인된 동향 물살 원본 120장을 타일과 인덱스로 패킹 — 원본 도트와 수차 방향을 보존한다.
- ver5/internal/gui/title_coalition_test.go, result/20261220/xuzhou-title-apply/check.js: 진행도 경계, 배속, 주기와 원본 일치 검사 추가 — 타이틀 전환과 재생을 검증한다.
- docs/intro_new_concept/README.md: 적용 현황과 재현 명령, 백문루 재개 문구 기록 — 다음 세션에서 후보 검토부터 이어간다.

## 2026-12-20 서주 물살과 인트로 스킬 등록

- .agents/skills/title-intro/{SKILL.md,agents/openai.yaml}: 타이틀 인트로 제작 절차와 바닥 타일 재사용, 색감 조정 기준 등록 — 다음 인트로에서도 본편의 질감을 유지한다.
- docs/intro_new_concept/{README.md,xuzhou-east-flow.zip}, result/20261220/xuzhou-east-flow-2/{village.js,rotor.js,verify.js,xuzhou.mp4}: 수면 무늬와 수차 회전을 반전하고 연속 프레임 검증 추가 — 서에서 동으로 흐르는 방향을 맞춘다.

## 2026-12-20 서주 인트로 전투맵 타일 시안

- docs/intro_new_concept/README.md, xuzhou-game-tiles.zip: 단양의 풀 설정과 본편 지형, 물결, 목교를 렌더링한 서주 시안 및 재생성 코드 추가 — 본편과 지면 표현을 맞춘다.
- result/20261220/xuzhou-game-tiles/{native.png,xuzhou.mp4,verify.js}: 1배 도트와 10초 영상 및 반복 검증 추가 — 기존 수차와 마을 연출을 새 지형에서 확인한다.

## 2026-12-20 인트로 스킬 설계 제안

- result/20261220/title-intro-skill-plan/{summary.md,SKILL.md}: 단계별 재개 방법과 검토 기준 초안 — 장면별 선택과 공통 작업을 구분한다.

## 2026-12-20 서주 마을 전체 도트 시안

- docs/intro_new_concept/README.md, xuzhou-village.zip: 승인된 방앗간과 불탄 민가, 쓰러진 주민, 끊어진 다리, 수레 및 짚신 배치 — 1:1 구도와 10초 반복 검토.

## 2026-12-20 서주 방앗간과 수차 단독 도트 시안

- tools/spritetool/assets/xuzhou-mill/{mill.png,mill-sheet.png,settings.json}: 고정축 120프레임과 팔레트 보관 — 게임 원본 크기에서 회전 확인.
- docs/intro_new_concept/README.md, xuzhou-mill.zip: 3D 투영, 참조 그림, 제작 코드와 영상 기록 — 전체 구도 작업 전에 단독 검토.

## 2026-12-20 서주 물레방아 제작 계획

- result/20261220/xuzhou-wheel-plan/summary.md: 도트 기준과 회전·반복 검토 순서 정리 — 승인 구도를 본편에 옮길 방법 공유.

## 2026-12-20 서주 물레방아 구도 시안

- ../docs/intro_new_concept/README.md, xuzhou-waterwheel.zip: 불탄 마을과 물레방아의 쿼터뷰 벡터 및 10초 반복 영상 원본 보관 — 인적이 끊긴 마을과 계속 흐르는 물의 대비 확인.

## 2026-12-20 서주 인트로 구도 검토

- result/20261220/xuzhou-intro-ideas/summary.md: 서쪽에서 동쪽으로 진입하는 조조군과 피해를 입은 마을을 담은 다섯 구도 정리 — 기병이 호위대로 읽히는 문제를 피한다.

## 2026-12-20 반동탁연맹 회맹 타이틀 적용

- internal/gui/title_reel.go, title_coalition.go, title_coalition_test.go: 5장 전투부터 회맹을 선택하고 전환·반복 및 배속을 검사 — 당양·번성 우선순위와 원형 릴을 유지한다.
- tools/title_reel/coalition.sh, coalition.js, assets/graphics/effects/coalition.png, coalition.idx: 승인한 12초 애니메이션을 중복 제거한 타일과 프레임 순서로 저장 — 매 프레임 전체 이미지를 메모리에 올리지 않고 재생한다.
- ../docs/intro_new_concept/README.md, xuzhou-road.svg: 재촬영 방법과 서주 피난길 구도 초안 기록 — 다음 장면 검토.

## 2026-12-20 회맹 오른쪽 군웅 다섯 명 선두 배치

- ../docs/intro_new_concept/README.md, coalition-five-ahead.zip: 조조부터 장비까지 6~10번째로 이동 — 앞에 다섯 명을 둔 구도 확인.

## 2026-12-20 회맹 오른쪽 장수 순서 조정

- ../docs/intro_new_concept/README.md, coalition-right-row.zip: 조조부터 장비까지 다섯 명을 두 자리 뒤로 이동 — 간격을 유지하며 단상에서 조금 떨어진 구도 확인.

## 2026-12-20 회맹 대열 연장

- ../docs/intro_new_concept/README.md, coalition-extended.zip: 군막과 울타리를 정렬하고 좌우 보병 간격 통일, 색상별 군웅 14명 추가 — 화면 밖까지 이어지는 연합군 구도 검토.

## 2026-12-20 회맹 보병 도열 정리

- ../docs/intro_new_concept/README.md, coalition-ranks.zip: 양쪽 보병을 5×5 네 대형으로 재배치하고 군기를 이동 — 가장자리와 깃발 뒤의 빈자리를 없앤 PNG 확인.

## 2026-12-20 회맹 대기 애니메이션 시안

- ../docs/intro_new_concept/README.md, coalition-idle-loop.zip: 화로, 군기, 보병별 무작위 대기 위상과 전환 속도를 적용한 반복 영상 보관 — 도열 동작의 동시성을 줄이고 반복 경계를 확인한다.

## 2026-12-20 회맹 그림자 수정

- ../docs/intro_new_concept/README.md, coalition-shadows.zip: 원소 검 축소, 바위 제거, 군기·장병·막사에 기존 투영 그림자 적용 — 본편과 같은 비례와 접지감을 검토한다.

## 2026-12-20 반동탁연맹 회맹 도열 시안

- ../docs/intro_new_concept/README.md, coalition-muster.zip: 메뉴 없는 벡터와 생성 그림, 게임 조형 기반 도트 시안 보관 — 조조와 하후돈에 이어 선 삼형제와 진영별 보병 배치를 검토한다.

## 2026-12-20 제후들의 회맹 구도 검토

- ../docs/intro_new_concept/README.md, coalition-layout.svg: 단상과 제후, 삼형제를 쿼터뷰로 배치 — 메뉴와 인물이 겹치지 않는지 확인한다.

## 2026-12-20 빈 도원 원본 도트 확정

- ../docs/intro_new_concept/README.md, orchard-original.zip: 연의 엔딩의 무기를 1:1 비교 구판으로 확정하고 재작업본을 비교용으로 구분 — 기존 도원의 화풍을 유지한다.

## 2026-12-20 빈 도원 원본 배율 비교

- ../result/20261220/orchard-native/{prepare.py,capture.sh,native.sh,verify.py}: 구판과 신판의 렌더 배율을 1로 맞추고 동일 픽셀 반복을 제거해 PNG로 기록 — 소수 배율에 의한 픽셀 폭 차이를 배제한다.

## 2026-12-20 빈 도원의 무기 도트 검토본

- ../docs/intro_new_concept/README.md, orchard-weapons.zip: 기존 두 캡처를 참조한 ChatGPT 생성 시안과 새 도트 YAML 4종, 재촬영 방법을 보관 — 무기의 형태와 장식이 타이틀 크기에서도 구별되는지 비교한다.

## 2026-12-20 연의 번성 타이틀과 빈 도원 재촬영

- internal/gui/title_reel.go, title_dangyang.go, title_fancheng.go: 타이틀 선택을 한 곳에 모으고 연의 38장부터 비와 물결, 관우를 태운 선미를 반복 재생 — 장판파와 번성 이후의 기록을 구별한다.
- assets/scenes/title/reel.json, internal/scenes/reel.go, tools/title_reel/build.py: Flood에 배역과 지도, 시점, 날씨를 기입 — 타이틀 재생성 후에도 번성 구도를 유지한다.
- assets/graphics/index.json, maps/S_title_fancheng.json, tools/doteditor/units/title_stern.yaml, assets/sprites/title_stern.spr: 건물 없는 수면과 노를 뺀 선미를 등록 — 승인된 조형을 사용한다.
- internal/gui/title_dangyang_test.go, title_fancheng_test.go: 연의와 가상 기록이 섞인 경우와 1배속 반복을 검증 — 번성 전투 전에는 당양을 유지한다.
- ../docs/intro_new_concept/README.md: 번성 촬영 방법과 빈 도원 검토용 화면을 연결 — 무기 수정 전 상태를 비교할 수 있게 한다.

## 2026-12-20 당양 이후 타이틀과 고정 배속

- assets/scenes/title/reel.json, tools/title_reel/build.py, internal/scenes/reel.go: 당양 지도와 배역 원형을 Chase 항목으로 추가 — 장수·병종·진영은 타이틀 데이터에서 읽는다.
- internal/gui/title_reel.go, title_dangyang.go: 연의 27장·가상 26장부터 정상 기록을 확인하고 장판파 길에서 협공과 연속 베기를 반복 — 장판파를 마친 뒤 타이틀에서 조운을 보여 준다.
- tools/doteditor/units/title_*.yaml, assets/sprites/title_*.spr: 승인된 조운과 경기병 도트 11종을 편집 원본과 게임 파일로 추가 — 손을 거두는 두 컷과 검광을 유지한다.
- internal/gui/view.go: 타이틀 재생률을 1로 고정 — 게임의 저장 배속은 유지한다.
- internal/gui/uidemo_title.go, uidemo_titleprogress.go, title_dangyang_test.go: 지난 이야기 기록으로 실제 타이틀을 열고 전환과 배속을 검사 — 두 경로와 원형 릴의 동작을 확인한다.
- ../docs/intro_new_concept/README.md: 본편 재생 조건과 촬영 명령을 기록 — 이전 후보 영상과 적용본을 구분한다.

## 2026-12-20 당양 협공과 질주 복귀

- ../docs/intro_new_concept/README.md, dangyang-flanks.zip: dots.py에 복귀 두 컷을 추가하고 plan.py와 duel.txt에서 단독·좌우 협공·우측 진입 후 분기와 연속 베기를 구성 — 검격 종료를 명확히 하고 추격 간격과 방향을 다양화.

## 2026-12-20 당양 조운의 검격과 회수 시간 연장

- ../docs/intro_new_concept/README.md, dangyang-hold.zip: duel.txt에서 조운의 검격 8컷을 각 2프레임, 마지막은 총 4프레임 재생하고 verify.py로 확인 — 경기병의 타격 시점을 유지하며 베기와 회수 자세를 더 오래 보여 준다.

## 2026-12-20 당양 검격 강약 강조

- ../docs/intro_new_concept/README.md, dangyang-accent.zip: dots.py의 검끝 간격과 검광을 조정하고 duel.txt에서 준비를 한 프레임 앞당김 — 타격 시점을 지키며 1·2·6·7·3·2로 가속과 감속을 강조.

## 2026-12-20 당양 조운의 검격 속도 조절

- ../docs/intro_new_concept/README.md, dangyang-snap.zip: 좌우 검격 6종의 손목과 검각을 재배치하고 검광을 3~4컷에 집중 — 준비와 관성, 회수가 구분되도록 시안 수정.

## 2026-12-20 당양 경기병의 창과 조운의 선제 베기

- ../docs/intro_new_concept/README.md, dangyang-first-cut.zip: 원본 경기병의 창 준비와 조운의 청홍검 검광을 참고해 선제 베기 시안과 재현 방법을 보관 — 적은 3프레임, 조운은 공격 중 1프레임마다 큰 자세로 교체.
- ../result/20261220/dangyang-first-cut/clean.mp4, title.mp4, slow.mp4, verify.py: 막기를 뺀 여섯 차례의 교전을 촬영하고 자세별 노출 시간을 검사 — 정속과 확대 화면에서 공격 선후 관계 확인.

## 2026-12-20 당양 조운·기병 도트 수정

- ../docs/intro_new_concept/dangyang-retouch.zip, README.md: 청홍검 조운 질주 4컷과 말·안장에 게임 원본을 쓰고 투구, 팔꿈치, 손목 및 검날을 조정 — 기존 도트와 동작 중 실루엣의 차이를 줄임.
- ../result/20261220/dangyang-retouch/compare.mp4, clean.mp4, title.mp4, slow.mp4: 같은 교전 순서로 이전과 수정 영상을 나란히 촬영하고 일반·타이틀·확대 영상 기록 — 수정 효과 비교.

## 2026-12-20 당양 청홍검 반격 도트 최종 시안

- ../docs/intro_new_concept/README.md, dangyang-parry.zip: 기존 조운·기병 도트와 3D 자세, 생성 그림, 도트 제작 및 영상 재현 원본 보관 — 기병의 선공과 조운의 막기·반격을 좌우 양쪽에서 확인하고 접근 각도와 시간을 다시 추첨할 수 있게 함.
- ../result/20261220/dangyang-parry/dots.py, neutral.py, duel.txt, plan.py: 게임의 말 보행에 맞춰 청홍검과 적 기병의 상체를 그리고 24프레임 간격으로 두 검격을 연출 — 적의 검이 막히고 반격을 받는 순서를 구분.
- ../result/20261220/dangyang-parry/clean.mp4, title.mp4, slow.mp4, verify.py: 60fps 원본과 타이틀 합성, 확대 영상을 촬영하고 시트 11개와 여섯 교전의 타이밍을 대조 — 본편 도원결의를 보존하며 최종 시안 검토.

## 2026-12-20 당양 조운 후방 기병 추격 3안

- ../docs/intro_new_concept/README.md, chase-both-flanks.zip: 좌우 후방 기병을 향해 상체를 돌리는 3D 동작과 낙마 연출 원본을 보관하고 번성·빈 도원 수정본 승인 기록 — 조운 검술 선택과 후속 도트 작업 재개.
- ../result/20261220/chase-both-flanks/three.mp4, slow.mp4, verify.py: 동일한 네 차례 추격으로 세 가지 베기를 촬영하고 좌우 타격 위치와 검 길이를 대조 — 기수 높이에서의 동작 검토.

## 2026-12-20 당양 조운 청홍검 3D 모션 비교

- ../result/20261220/zhaoyun-sword-motion-2/gait.py, sword.py, fall.py, arc.py, movie.py, render.sh: 고정 길이 청홍검과 백마를 3D로 렌더하고 보병 접근 속도를 낮춰 세 가지 베기를 영상화 — 정면 공격의 자세와 궤적을 선택하기 위한 비교.
- ../docs/intro_new_concept/README.md, sword-review.zip: 3D 시안 원본과 번성·빈 도원 데모 교정본을 추가 — 배의 노와 배경 건물을 빼고 언월도의 날과 자루 연결 및 무기 윤곽을 정리해 재검토.

## 2026-12-20 도원결의 타이틀과 방통의 전투·평복 조형

- assets/scenes/title/reel.json, tools/title_reel/build.py, internal/scenes/reel.go: 기존 28컷을 유지하고 첫 화면에서 반복할 `Loop`에 `oath`를 지정 — 처음 실행해도 도원결의 한 편만 재생.
- internal/gui/title_reel.go, portrait_design.go, uidemo_title.go, uidemo_titlereel.go, uidemo_titleprogress.go: 도원결의를 전체 화면에 어둡게 띄우고 메뉴에 맞춰 구도를 잡아 세 형제의 동작만 반복하도록 변경 — 꽃잎과 카메라가 끊기지 않게 하고 원형 재생과 진행도 데모를 보존.
- tools/doteditor/profile/pangtong.md, units/pangtong.yaml, units/pangtong_noncombat.yaml, tools/story_heads.py, tools/civ3d.py: 책사 기반의 매듭 두건·죽선 전투 도트 8방향 6동작과 같은 머리·배색의 평복 보행·포권·절을 제작 — 전장과 이야기에서 같은 인물로 알아보게 함.
- assets/data/characters.json, assets/sprites/pangtong.spr, assets/sprites/pangtong_noncombat.spr: 방통의 전투 7개 병종과 비전투 조형을 연결 — 병종 승급 경로와 능력을 유지하면서 장면에 맞게 무기를 듦.
- internal/gui/title_reel_test.go, internal/gui/look_test.go, internal/sprite/testdata/units/pangtong.png, pangtong_noncombat.png: 첫 진입과 두 주기 반복, 기존 원형 재생, 승급별 조형, 평복 동작 및 렌더 기준을 추가 — 타이틀과 방통 조형의 회귀 검출.
- ../docs/intro_new_concept/README.md, oath.jpg, branches.jpg, preview-source.zip: 본편 적용 범위, 연의·가상 12편의 연출과 별도 실행용 원본을 보관 — 이전 결과 폴더 없이 시안 작업을 재개.
- ../result/20261220/oath-title-pangtong/index.html, oath.mp4, summary.md: 방통의 두 조형을 동작·방향별로 비교하고 타이틀 반복 영상과 게임 화면을 기록 — 실제 적용 상태 확인.

## 2026-12-20 타이틀 3차 시안 MP4

- result/20261220/title-isometric-v3-mp4/title-isometric-v3.mp4, chapters.txt, clips.txt, preview.jpg, verify.py, summary.md: 3차 시안 12편을 원본 화질로 연결하고 장면별 챕터와 프레임 대조 검사를 추가 — 연의와 가상을 한 파일에서 연속 재생하고 원하는 장면으로 이동.

## 2026-12-20 타이틀 3차 시안

- result/20261220/title-isometric-v3/preview.go.txt, shots.py, maps.py: 당양의 좌하·우상 공격 방향과 정면 창 찌르기, 강릉의 디딤 동작, 군막 조명과 등극 대열을 다시 배치 — 진행 방향과 공격을 일치시키고 발이 미끄러지거나 난간을 뚫어 보이는 문제 해소.
- result/20261220/title-isometric-v3/reference.py, refs/concept.png, dots.py, ship.py, art/: 게임 원본 도트와 3D 자세를 첨부한 이미지 시안에서 인물을 도트로 옮기고 실제 경보병의 눈과 칼을 강조한 뒤 원본 다리·목책으로 두 배를 제작 — 인물 비율과 선박 재질을 본편에 맞춤.
- result/20261220/title-isometric-v3/index.html, artwork.html, title-isometric-v3.zip: 여덟 장면의 2·3차 영상을 같은 시점에서 비교하고 타격·발 디딤·칼날에서 멈추는 기능 추가 — 기존 인트로를 보존하며 이동과 그림의 차이를 함께 검토.

## 2026-12-20 타이틀 아이소메트릭 2차 시안

- result/20261220/title-isometric-v2/index.html, preview.go.txt, shots.py: 낙봉파를 빼고 당양의 후방 추격·협공·정면 돌진, 강릉의 사다리 진입, 임저의 바람과 여섯 장면씩 두 경로의 반복 영상 구성 — 1안 메뉴를 유지하면서 바뀐 여덟 장면을 이전 화면과 비교.
- result/20261220/title-isometric-v2/models.py, bow.py, artwork.html, dots.py, art/*.yaml, art/*.spr: 직교 투영 3D와 ChatGPT Image를 거쳐 누선, 침상의 장비와 유비, 부복한 제갈량, 헌제, 적토마를 도트로 옮기고 도보 관우의 바람 동작 추가 — 실제 게임 크기에서 실루엣과 손발, 무기 위치 확인.
- result/20261220/title-isometric-v2/maps.py, maps/S_v2_*.json, demo_assets.go.txt: 강릉 성벽과 등극 단상을 재설계하고 검토용 지도 7개와 스프라이트 7개를 게임 엔진으로 대조 — 본편의 기존 인트로와 진행 데이터를 보존하고 데모 안에서 검증.

## 2026-12-20 당양 연속 돌파와 두 갈래 타이틀 시안

- result/20261220/title-dangyang-rush/index.html, summary.md, dangyang.mp4: 1안에 연의·가상 타이틀 영상 5편과 정지 구도 8개 구성 — 조운의 매 프레임 창 동작과 두 엔딩을 기존 인트로 보존 상태에서 검토.
- result/20261220/title-dangyang-rush/pangtong/idle.html: 책사 기반 방통 외형 네 안과 A안 8방향 대기 32컷 제작 및 윤곽 보강 — 전투용 고유 외형 선정과 낙봉파 구도 검토.

## 2026-12-20 조조 착석과 여남 수문장, 융중 안내와 신야 출진

- ver5/assets/scenes/ch15.json: 첫 대사의 기립 및 선 자세 손짓 제거 — 조조가 군막에서 기존 착석 도트로 방석 위에 앉아 있도록 유지.
- ver5/assets/scenes/ch21.json: 수문장 왕복 지점을 성 안쪽으로 연장 — 가로·세로 화면 밖에서 보고한 다음 복귀.
- ver5/assets/scenario/hero/story23.json, ver5/assets/scenes/ch23.json: 적로 B·융중 A·출전 A와 조운 등장, 서서의 동행 및 읍 반영 — 유비가 서서의 실력을 미리 짐작하지 않고 재회의 정을 나누도록 구성.
- ver5/assets/scenario/hero/explore23.json: 서서의 행선지와 방문 전후 대화, 조운의 수성 대사 수정 — 첫 방문에만 서서가 안내하고 급보 뒤 관청에서 만나도록 배치.
- ver5/docs/story/fullstory.md, ver5/docs/data-speech-style.md: 적로 반환 경위와 첫 방문·출진 개요 및 대사 예시 갱신 — 확정안과 문서 일치.

## 2026-12-20 박망파 여울 구원과 여남·신야 연출

- ver5/assets/scenario/hero/stage24.json, ver5/tools/mapgen/layouts/hero/stage24gen.py: 추격 때 우금·이전의 역할 분담과 화공 직후 여울 부대 돌격, 하후돈 생존 시 구원 대사를 반영 — 군량 수비와 구원 명령의 시점을 실제 행동에 맞춤.
- ver5/internal/core/b24_bowang_test.go: 추격과 화공 직후 부대 정책 확인 — 여울 병사의 두 턴 대기 재발 방지.
- tools/spritetool/assets/dais-cushion/{README.md,dais_cushion.xpm}, ver5/assets/graphics/{index.json,map/props.png,maps/S_council_cao.json}, ver5/assets/scenes/ch15.json: 등받이 없는 붉은 방석 단상 도트와 군막 변형 추가 — 조조의 군막에만 적용.
- ver5/assets/scenes/ch21.json: 여남 수문장의 자동 퇴장·재등장을 명시적 왕복과 대기로 변경 — 성 밖으로 다시 걸어 나가는 현상 해소.
- ver5/assets/scenario/hero/story23.json, ver5/assets/scenes/ch23.json: 양양 관청 앞 복귀, 신야 적로 문답 위치와 이적의 진입로, 장터 관우 동선 조정 — 가림과 일행 이탈 해소.
- ver5/assets/scenes/ch23.json, ch24.json: 신야 관청 전령 세 명의 보고 자리와 진입·퇴장 방향 지정 — 유비와 전령 사이 통로 확보.
- ver5/assets/scenes/ch24.json, ver5/internal/gui/scene_bamboo.go: 제갈량의 독백을 초가 안에서 먼저 들려주고 햇살 양 가장자리를 투명하게 처리 — 낭송과 등장의 순서 및 햇빛 경계 개선.
- result/20261220/bowang-xinye-scene-fixes/dialogue.html: 적로 설명 한 줄 축약, 조운 수성·서서 안내, 출전 대화 재제안 — 사용자 선택 전 대사 변경 보류.

## 2026-12-20 연의·가상 타이틀 장면 제안

- result/20261220/title-branch-scenes/summary.md: 한중왕 단상과 모드별 배경 후보 정리 — 각 경로의 사건과 결말을 타이틀에 반영하기 위한 구도 검토.

## 2026-12-20 도원결의 반복 재생 검토

- result/20261220/oath-loop-study/summary.md, oath.mp4: 타이틀 1안 반복 영상과 진행별 배경 후보 정리 — 암전 없는 재생 가능성 확인.

## 2026-12-20 클라우드 제보 11건 화면 검토

- result/20261220/cloud-qa-scenes-bowang/index.html, summary.md: 연출 9건과 박망파 퇴각·진영 장애물을 캡처와 행동 기록으로 대조 — 수정 대상과 연출 제안 구분.

## 2026-12-20 도원결의 타이틀 시안

- result/20261220/title-oath-preview-2/summary.md: 도원결의 전체 화면과 오른쪽 메뉴를 겹친 게임 캡처 비교 — 기존 인트로를 보존하며 구도와 밝기 검토.

## 2026-12-20 반격 상태이상 1턴 보정

- ver5/internal/core/combat.go: 반격으로 부여한 혼란·독·명중 상태이상에 1턴 추가 — 공격자 턴 종료 직후 료래가 풀리는 제보 #15 해결.
- ver5/internal/core/status_unify_test.go: 반격·호위·협동 직후와 턴 종료 후 지속 시간 비교 — 반격에만 보정되는지 검증.
- ver5/docs/logic-combat.md: 반격 1턴 보정과 적용 범위 명시 — 기존 턴 차감 규칙과의 관계 설명.

## 2026-12-20 상태이상 지속 시간 설계

- result/20261220/status-timing-design/summary.md: 자기 차례 시작을 기준으로 상태이상 지속 시간을 세는 방안과 재부여 사례 정리 — 반격 직후 만료와 지속 피해 횟수 누락 방지 검토.

## 2026-12-20 료래 지속 시간 확인

- result/20261220/liaolai-duration-review/summary.md: #15 반격 혼란과 다른 상태이상의 턴 차감 규칙 비교 — 발동 직후 해제되는 이유 기록.

## 2026-12-20 클라우드 제보 검토

- result/20261220/cloud-bug-review-1220/summary.md: 제보 13건과 박망파 세이브, 복병 수정 이력을 정리 — 재현이 필요한 항목 구분.

## 2026-12-20 디스크 정리

- result/, ver5/reports/: 생성 후 48시간 지난 파일 17,745개 삭제 — 최근 작업을 보존하며 디스크 공간 확보.
- result/20261220/cleanup-old-reports-colima/summary.md: Go 캐시와 Colima 이미지 및 빌드 캐시 정리 결과 기록 — 확보 용량과 보존 항목 확인.

## 2026-12-20 디스크 정리 후보 조사

- result/20261220/disk-cleanup-audit/summary.md: 캐시와 프로젝트 산출물의 용량 및 정리 시 주의점 기록 — 삭제 없이 확보 가능한 공간 판단.

## 2026-12-19 육성 개편 검증 설계

- result/20261219/v6-trait-test-plan/검증설계.md: 구현 지침과 특성별 단일·조합 검증안 작성 — 상대 특성에 따른 판정 차이 확인.

## 2026-12-19 육성 개편 기획서 반영

- ver5/idea/ver6_concept.md: 무작위 배정 기준과 장비 유지 원칙, 특성 변경에 따른 조율안 기록 — 합의한 규칙과 검토할 효과 구분.

## 2026-12-19 육성 개편 논의 범위 확인

- result/20261219/v6-outline-check/정리.md: 논의 결과와 후속 작업 구분 — 기획 마감 범위 확인.

## 2026-12-19 장비 유지와 예외 조율안

- result/20261219/v6-equipment-review-2/검토.md: 사라지는 특성 단계와 장비 효과 대조 — 기존 장비의 활용법 유지.

## 2026-12-19 무작위 특성 배정 검토

- result/20261219/v6-random-outline/검토.md: 장수별 단독 활용과 회차별 책략 확보 방안 제안 — 조합 탐색의 여지 유지.

## 2026-12-19 병법서 자유 학습 확정

- ver5/idea/ver6_concept.md, ver5/idea/ver6_officer_styles.md: 장수 전용 특성도 병법서로 자유롭게 학습 — 고유 배정과 습득 경로 구분.
- result/20261219/v6-manual-open/검토.md: 구매·학습 원칙 기록 — 발동 조건과 판매 목록 구분.

## 2026-12-19 병법서 구매와 학습 검토

- ver5/idea/ver6_concept.md: 회차별 구매 제한 제외 — 가격 조정은 추후 검토.
- result/20261219/v6-book-learning/검토.md: 병법서 다섯 종류의 학습 범위 제안 — 부관임명 시기와 물리 치명타 조합 확인.

## 2026-12-19 부관 전부 공유 확정과 병법서 검토

- ver5/idea/ver6_concept.md: 병법서까지 포함한 전부 공유 원칙 명시 — 주장 부대에서 발동 조건 판정.
- result/20261219/v6-manual-outline/검토.md: 상점과 전투 보상의 역할 분리 제안 — 초반 부관임명 우회 확인.

## 2026-12-19 부관 전부 공유 검토

- result/20261219/v6-deputy-share-cases/검토.md: 연타 확정과 무쌍 회복 사례 검토 — 의도한 조합과 미검증 위험 구분.

## 2026-12-19 부관과 병법서 구조 검토

- result/20261219/v6-deputy-book-outline/검토.md: 부관의 편성·성장과 병법서의 획득·강화 구조 제안 — 서로의 가치를 떨어뜨리는 사례 우선 검토.

## 2026-12-19 기타 적장 여섯 명과 순유 강화

- ver5/idea/ver6_officer_styles.md: 조성·조홍·순유·유엽·진교·우번 특성 배치 — 순유만 백출을 40레벨에 습득.
- ver5/idea/ver6_concept.md: 순유의 수계와 유엽의 투석 반영 — 군사와 발석거 역할 분리.
- result/20261219/v6-minor-six-final/검토.md: 수진과 격류의 사거리 확인 — 두 전투의 순유 운용 검토.

## 2026-12-19 기타 적장 선별 검토

- result/20261219/v6-minor-review/검토.md: 기타 적장 87명 중 여섯 명 선별 — 특성 연계와 장비 설명 불일치 확인.

## 2026-12-19 동맹군과 제3군 확정 및 기타 적장 검토

- ver5/idea/ver6_officer_styles.md: 손견·순욱·곽가·주유의 고유 특성 순서 확정 — 등장 시점별 운용 기록.
- result/20261219/v6-other-enemy-tens/검토.md: 기타 적장 87명을 열 명씩 비교 — 첫 적대 레벨과 기존 고유 특성 및 재등장 정리.

## 2026-12-19 수군 돌격 확정과 동맹·제3군 검토

- ver5/idea/ver6_concept.md: 수군 20레벨 돌격 확정 — 측면 접근과 횡격 연계.
- ver5/idea/ver6_officer_styles.md: 방덕·손권의 직전 후보 반영 — 장수표와 검토안 일치.
- result/20261219/v6-marine-confirm-next/검토.md: 손견·순욱·곽가·주유의 등장 레벨과 특성 비교 — 실제 습득 가능 수 확인.

## 2026-12-19 수군 이동 특성 재검토

- ver5/idea/ver6_concept.md: 횡격·돌파·방진 확정 및 돌격 제안 — 수군의 측면 접근과 횡격 연계.
- result/20261219/v6-marine-mobility/검토.md: 수군의 이동 비용 대조 — 이동 특성 선정 근거 기록.

## 2026-12-19 육손과 사마의 확정 및 수상 특성 재검토

- ver5/idea/ver6_officer_styles.md: 육손 명가와 사마의 심모 반영, 감녕·주유 설명 조정 — 보류 특성에 대한 의존 제거.
- ver5/idea/ver6_concept.md: 심모의 지력 조건과 수영의 우천 강화 반영 — 나머지 수상 전용 특성 네 자리 재검토.
- result/20261219/v6-rain-water-rethink/검토.md: 시작 날씨와 대체 후보 비교 — 육상 활용성 점검.

## 2026-12-19 물과 여울의 특성 비교

- result/20261219/v6-water-traits/검토.md: 수상 특성 다섯 가지 정리 — 지형별 발동 조건 구분.

## 2026-12-19 감녕·여몽과 남은 주요 적장 검토

- ver5/idea/ver6_officer_styles.md: 감녕의 접현 활용과 여몽의 수공 배치 반영 — 이전 제안과 장수표 일치.
- result/20261219/v6-main-enemy-07/검토.md: 접현 설명 및 방덕·육손·손권·사마의의 전투와 특성 비교 — 기존 특성 보존 검토.

## 2026-12-19 서황 등 네 장수 확정과 강릉 이후 적장 검토

- ver5/idea/ver6_officer_styles.md: 서황·하후돈·하후연·가후 고유 순서 확정 — 병종 특성과 장비 연계 반영.
- result/20261219/v6-main-enemy-06/검토.md: 감녕·여몽·황충·장임의 고유 특성과 레벨 비교 — 강릉 제3군과 적군 출전 구분.

## 2026-12-19 하후연의 행군 검토

- ver5/idea/ver6_officer_styles.md, ver5/idea/ver6_concept.md: 하후연의 기습·저지·기동전술·행군 배치안 반영 — 이동과 사격 연계.
- result/20261219/v6-xiahouyuan-march/검토.md: 행군기와 행군의 이동력 계산 — 등장 전투별 습득 시점 확인.

## 2026-12-19 서황부터 주요 적장 네 명 검토

- result/20261219/v6-main-enemy-05/검토.md: 서황·하후돈·하후연·가후의 기존 특성과 추천 순서 비교 — 병종 중복과 장비 연계 확인.

## 2026-12-19 허저 고유 특성 확정

- ver5/idea/ver6_officer_styles.md: 허저의 심공·호위·철갑·호운 순서 확정 — 호위 반격으로 회복하고 후반에 호운 습득.
- result/20261219/v6-xuchu-drain/검토.md: 경로별 호운 첫 등장 기록 — 현행 전투 레벨 대조.

## 2026-12-19 조조 학습 순서 확정과 허저 검토

- ver5/idea/ver6_officer_styles.md: 조조의 문무겸비부터 대혼란까지 습득 시점 확정 — 후반 보스 구성 반영.
- result/20261219/v6-xuchu-review/검토.md: 허저의 기존 특성과 조조 인접 여부 대조 — 호위 발동 조건 확인.

## 2026-12-19 후반 조조의 대혼란

- ver5/idea/ver6_concept.md, ver5/idea/ver6_officer_styles.md: 조조의 문무겸비·패기·간파·혼란과 후반 강화 반영 — 보스의 광역 견제 허용.
- result/20261219/v6-caocao-late-confusion/검토.md: 경로별 등장 레벨 비교 — 혼란과 대혼란 습득 시점 제안.

## 2026-12-19 조조의 간파와 혼란 검토

- result/20261219/v6-caocao-confusion/검토.md: 문무겸비·패기·간파·혼란 구성 검토 — 기병의 공격력 보완과 단일 대상 견제 확인.

## 2026-12-19 조조의 기병 기반과 책략 대응

- result/20261219/v6-caocao-balanced/검토.md: 서주성 고유 특성과 허실의 지력 조건 검토 — 기병의 돌파력과 책략 대응을 함께 유지.

## 2026-12-19 조조군 네 장수 원안 확인

- result/20261219/v6-wei-original-four/검토.md: 서주성 고유 특성과 이후 습득 특성 대조 — 직전 추천에서 제외한 특성 확인.

## 2026-12-19 서주와 소패 확정 및 서주성 검토

- ver5/idea/ver6_officer_styles.md: 우금·조인·악진·고순의 고유 특성 순서 확정 — 고순의 영입 조건 명시.
- result/20261219/v6-main-enemy-04/검토.md: 조조·허저·서황·하후돈의 전투별 레벨과 후보 정리 — 기세와 진형 연계 검토.

## 2026-12-19 서주와 소패 주요 적장 검토

- result/20261219/v6-main-enemy-03/검토.md: 우금·조인·악진·고순의 전투별 레벨과 고유 특성 정리 — 동맹 증원 제외 및 미영입 조건 구분.

## 2026-12-19 원소 밀집대형 확정

- ver5/idea/ver6_officer_styles.md: 원소의 대군 제안을 밀집대형으로 교체 — 주변 부대 수와 방어력 연계.
- result/20261219/v6-yuanshao-formation/검토.md: 계교 초기 배치 확인 — 인접 세 부대 보너스 계산.

## 2026-12-19 계교 국의와 원소

- ver5/idea/ver6_officer_styles.md: 국의의 대기병 전술과 협동 우선 배치, 원소의 대군 제안 — 기병 견제 및 현재 병력 연계.
- result/20261219/v6-quyi-yuanshao/검토.md: 명가 적용 전 병력 기준의 대군 계산 예시 — 병력 손실에 따른 공격력 확인.

## 2026-12-19 거록과 계교 주요 적장 검토

- result/20261219/v6-main-enemy-02/검토.md: 안량·원소·국의·문추의 레벨과 고유 특성 후보 기록 — 안량의 조건부 재등장 구분.

## 2026-12-19 장합 고유 특성 순서 확정

- ver5/idea/ver6_officer_styles.md: 범위사격·기습·낙봉·교화 순서 반영 — 문관 견제와 약화 해제 순서 구분.
- result/20261219/v6-zhanghe-order/검토.md: 확정 순서 기록 — 첫 등장 추천과 구분.

## 2026-12-19 화웅·여포·장합 고유 특성

- ver5/idea/ver6_officer_styles.md, ver5/idea/ver6_concept.md: 화웅 일기당천 우선, 여포 기사·비장, 장합 문관 견제 반영 — 적장별 전투 의도 유지.
- result/20261219/v6-huaxiong-first/검토.md: 이숙 인접 확인 — 일기당천 발동 조건 구분.
- result/20261219/v6-lubu-flying/검토.md: 비장 조건 정리 — 무력 동률 처리 명시.
- result/20261219/v6-zhanghe-mage/검토.md: 장합 특성 및 장비 시점 확인 — 봉책과 책략방어 조합 복원.

## 2026-12-19 주요 적장 첫 네 명

- result/20261219/v6-main-enemy-01/검토.md: 화웅·여포·장료·장합의 전투별 레벨과 특성 후보 기록 — 기타 적장 제외 및 첫 등장 구분.

## 2026-12-19 일반병 확정과 황건적 검토

- ver5/idea/ver6_concept.md: 의적과 권성 자동 학습표 확정 — 대각공격과 심공 습득 시점 반영.
- result/20261219/v6-enemy-first-four/검토.md: 첫 네 적장의 전투와 레벨 계산 — 등장 역할별 고유 특성 제안.

## 2026-12-19 수군·도독 학습표 확정

- ver5/idea/ver6_concept.md: 수군·도독 자동 학습표 반영 — 병종 후보와 실제 습득 순서 구분.
- result/20261219/v6-navy-confirm/검토.md: 수전 확정표와 의적·권성 검토안 대조 — 미확정 순서 구분.

## 2026-12-19 권법 확정과 수전 병종 검토

- ver5/idea/ver6_concept.md, ver5/idea/ver6_officer_styles.md: 권법을 +20·40%p로 확정 — 부관 공유 예시와 확률표 갱신.
- result/20261219/v6-fist-confirm-navy/검토.md: 수군과 도독 학습 순서 제안 — 수상 근접전과 지휘 역할 구분.

## 2026-12-19 권법 연속공격률 제안

- result/20261219/v6-fist-20-40/검토.md: 권법 20·40%p의 기대 피해와 확정 조건 비교 — 강화 선택과 부관 조합 검토.

## 2026-12-19 권사 심공과 위연 보법

- ver5/idea/ver6_concept.md, ver5/idea/ver6_officer_styles.md: 무도가 화계 복원, 권사 심공과 위연 보법 배치, 번궁 설명 수정 — 고유 특성 중복 방지.
- result/20261219/v6-weiyan-footwork/검토.md: 권법과 연속공격지원의 기대 피해 비교 — 반격 강화안 검토.

## 2026-12-19 권법과 보법 확인

- result/20261219/v6-fist-footwork/검토.md: 기본 및 강화 수치 대조 — 연속공격과 물리 회피 구분.

## 2026-12-19 심공 이동과 의적 재배치

- ver5/idea/ver6_concept.md: 흉적에 대각공격 복원, 의적에 치명타지원 배치, 무도가에 심공 이동 — 반격과 회복 연계.
- ver5/idea/ver6_officer_styles.md: 위연의 회춘 후보 기록 — 병종 심공 중복 해소.
- result/20261219/v6-bandit-drain/검토.md: 일반병 학습 순서 제안 — 승급 시점 반영.

## 2026-12-19 의적 병법 구성 재검토

- result/20261219/v6-outlaw-review/검토.md: 현행과 개편안의 병종 후보 및 자동 학습 비교 — 대각공격 미확정안 구분.

## 2026-12-19 의적 계통 대각공격 확인

- result/20261219/v6-bandit-diagonal/검토.md: 현행 20레벨 대각공격과 개편안 비교 — 초반 복원 방법 검토.

## 2026-12-19 일반병 서생 확정과 적병·무도가 검토

- ver5/idea/ver6_concept.md: 서생 세 계통의 학습표 확정 — 공격 속성을 화계로 유지.
- result/20261219/v6-troop-bandit-martial/검토.md: 적병과 무도가 학습 순서 제안 — 치명타 회복과 연속 반격 구분.

## 2026-12-19 일반병 궁병 확정과 서생 검토

- ver5/idea/ver6_concept.md: 궁병 학습표 확정 — 연속공격과 범위사격 구분.
- result/20261219/v6-troop-after-archery/검토.md: 서생 세 계통의 학습 순서 제안 — 공격과 약화 및 지원 분화.

## 2026-12-19 일반병 기병 확정과 궁병 검토

- ver5/idea/ver6_concept.md: 기병 학습표 확정 — 두 계통에서 책략회피 제외.
- result/20261219/v6-troop-archery/검토.md: 궁병 학습 순서 제안 — 연속공격과 범위사격 구분.

## 2026-12-19 일반병 보병 확정과 기병 검토

- ver5/idea/ver6_concept.md: 일반병 자동 학습 기준과 보병 학습표 기록 — 근위병과 장창병의 역할 구분.
- result/20261219/v6-troop-cavalry/검토.md: 기병 학습 순서 제안 — 선공과 이동 견제 구분.

## 2026-12-19 일반병 학습 순서 검토

- result/20261219/v6-troop-learn/검토.md: 보병 계열 자동 학습 순서 제안 — 근위병의 반격과 장창병의 협동 구분.

## 2026-12-19 맹달과 장임 동맹군 분류

- ver5/idea/ver6_officer_styles.md, ver5/idea/ver6_concept.md: 맹달과 장임을 동맹군으로 이동 — 직접 육성 대상 38명으로 조정.
- result/20261219/v6-allied-mengda-zhangren/검토.md: 동맹군 특성 후보 기록 — 변절 배치안 구분.

## 2026-12-19 가상 경로 추가 장수

- result/20261219/v6-virtual-extra/검토.md: 맹달과 장임 고유 특성 제안 — 정규 합류와 최종전 증원 구분.

## 2026-12-19 장포 기합 확정

- ver5/idea/ver6_officer_styles.md: 장포의 결사를 기합으로 교체 — 병력과 무관하게 보복 연계.
- result/20261219/v6-zhangbao-focus/검토.md: 장포 고유 특성 확정안 기록 — 교체 이유 보존.

## 2026-12-19 관흥 다음 장포 검토

- result/20261219/v6-after-guanxing/검토.md: 장포의 네 특성 후보 정리 — 연의 합류순과 관흥 연계 확인.

## 2026-12-19 관흥 행군 확정

- ver5/idea/ver6_officer_styles.md, ver5/idea/ver6_concept.md: 관흥의 위압을 행군으로 교체 — 격파와 연계한 추격전 설계.
- result/20261219/v6-guanxing-march/검토.md: 관흥의 고유 특성 네 가지 기록 — 합의안 보존.

## 2026-12-19 관흥의 위압 대안

- result/20261219/v6-guanxing-alt/검토.md: 행군 대체안 검토 — 격파로 추격거리 확보.

## 2026-12-19 범위책략 보복과 연의 합류순

- ver5/idea/ver6_officer_styles.md: 보복을 범위책략 전체에 적용 — 주 대상 제한 삭제.
- result/20261219/v6-reprisal-29-32/검토.md: 마대부터 관흥까지 후보 정리 — 왕보의 일시 합류 구분.

## 2026-12-19 법정의 지공과 보복

- ver5/idea/ver6_officer_styles.md, ver5/idea/ver6_concept.md: 법정의 유계·격파를 지공·보복으로 교체 — 지계 치명타와 피격 누적 조합 검토.
- result/20261219/v6-fazheng/검토.md: 연의 네 장수 합의안 기록 — 보복 적용 제안 구분.

## 2026-12-19 합류순 25~28번

- `result/20261219/v6-allies-25-28/검토.md`: 경로별 고유 특성 후보 비교 — 법정과 오의의 지형 활용 검토.

## 2026-12-19 장완의 수공과 방통의 격파

- `ver5/idea/ver6_officer_styles.md`, `ver5/idea/ver6_concept.md`: 장완의 수계·수공과 방통의 격파 반영 — 상용 급습과 연환 조합 표현.
- `result/20261219/v6-jiangwan-pangtong/검토.md`: 두 장수의 조합 기록 — 치명타와 회복 효과 확인.

## 2026-12-19 감군의 피해 감소율 검토

- `ver5/idea/ver6_concept.md`, `result/20261219/v6-commission-30/검토.md`: 인내·교변 30%p 통일안 비교 — 반격과 연타의 중복 감소 확인.

## 2026-12-19 위연과 장완의 방어 특성

- `ver5/idea/ver6_concept.md`, `ver5/idea/ver6_officer_styles.md`: 위연의 호위를 안하무인으로 교체 제안 — 단독 반격과 연계.
- `result/20261219/v6-weiyan-jiangwan/검토.md`: 심공 습득처와 감군·방책 대조 — 피해 감소와 차단 구분.

## 2026-12-19 합류순 21~24번

- `result/20261219/v6-allies-21-24/검토.md`: 경로별 후보 정리 — 가상 28장 대화 순서 구분.
- `result/20261219/v6-allies-17-20/검토.md`: 가상 20번째 정정 — 필수 탐색 합류 반영.

## 2026-12-19 마속의 귀모와 제갈량의 화공

- `ver5/idea/ver6_officer_styles.md`: 마속에게 귀모, 제갈량에게 화공 제안 — 원거리 파진과 화계 특화 구분.
- `result/20261219/v6-masu-zhugeliang/검토.md`: 부관 조합 비교 — 번궁과 마속의 활용 변화 검토.

## 2026-12-19 문관 특성 확인

- `result/20261219/v6-tactician-traits/검토.md`: 네 특성의 현행 효과 정리 — 장수별 후보 비교.

## 2026-12-19 박학 중복 조정안

- `ver5/idea/ver6_officer_styles.md`, `ver5/idea/ver6_concept.md`: 마량은 확산, 마속은 지계로 교체 제안 — 아군의 박학 중복 축소.
- `result/20261219/v6-erudition-split/검토.md`: 병종별 연계 정리 — 교체 근거 기록.

## 2026-12-19 합류순 17~20번

- `result/20261219/v6-allies-17-20/검토.md`: 연의와 가상 합류 순서 대조 — 경로별 후보 구분.

## 2026-12-19 수성 효과 확인

- `result/20261219/v6-castle-effect/검토.md`: 단계별 효과 기록 — 서서의 방어 보정 확인.

## 2026-12-19 주창과 서서의 네 번째 특성

- `ver5/idea/ver6_concept.md`, `ver5/idea/ver6_officer_styles.md`: 주창의 기합과 서서의 수성 확정 — 자체 강화와 거점 방어 반영.
- `result/20261219/v6-xushu-zhoucang/검토.md`: 기세 계산 기록 — 공격력 강화 중복 제외.

## 2026-12-19 이적의 침식 확정

- `ver5/idea/ver6_concept.md`, `ver5/idea/ver6_officer_styles.md`: 이적의 침식 확정과 주창·서서 후보 보류 — 선택 결과 반영.
- `result/20261219/v6-yiji-erosion/검토.md`: 기습과 반계 검토 — 추격과 책략 대응 비교.

## 2026-12-19 서서의 검술 제안

- `ver5/idea/ver6_officer_styles.md`: 주창·이적의 문무겸비 제외 — 역할별 대체 특성 제안.
- `result/20261219/v6-xushu-sword/검토.md`: 서서의 검술과 파진 조합 검토 — 검 장착과 책략 연결.

## 2026-12-19 행군과 합류순 13~16번

- `ver5/idea/ver6_concept.md`, `ver5/idea/ver6_officer_styles.md`: 관평 특성명을 행군으로 확정 — 병법치 효과 유지.
- `result/20261219/v6-allies-13-16/검토.md`: 주창·진진·이적·서서 후보 정리 — 합류순 검토.

## 2026-12-19 관평의 이동 병법

- `ver5/idea/ver6_concept.md`, `ver5/idea/ver6_officer_styles.md`, `result/20261219/v6-march-name/검토.md`: 가칭을 행군술로 변경 — 병법을 활용한 기동 강조.

## 2026-12-19 미축과 관평의 두 번째 특화

- `ver5/idea/ver6_concept.md`, `ver5/idea/ver6_officer_styles.md`: 화덕성군 유지와 신속 가안 반영 — 화계 면역과 기동력 특화.
- `result/20261219/v6-mizhu-guanping-traits/검토.md`: 보유 병법치별 이동력 기록 — 증가와 감소 기준 확인.

## 2026-12-19 미축과 관평의 두 번째 특화

- `result/20261219/v6-mizhu-guanping-options/검토.md`: 포상과 추격 사격 제안 — 회복과 약화 외의 전술 추가.

## 2026-12-19 회복 특성 세 가지

- `result/20261219/v6-heal-trio/검토.md`: 격려·회춘·재기 효과 정리 — 치료자와 대상의 역할 구분.

## 2026-12-19 돌무더기와 합류순 9~12번

- `ver5/idea/ver6_concept.md`: 돌무더기 진입 비용을 2·3·4로 조정 — 침식의 이동 제한 부각.
- `result/20261219/v6-allies-09-12/검토.md`: 고순·미축·미방·관평 후보 비교 — 합류순 육성 검토.

## 2026-12-19 손건의 침식 강화

- `ver5/idea/ver6_concept.md`, `ver5/idea/ver6_officer_styles.md`: 손건의 속공을 침식으로 교체 — 지형 불이익 2배·3배 적용.
- `result/20261219/v6-erosion-triple/검토.md`: 단계별 효과 비교 — 추가 이동 비용 계산 확인.

## 2026-12-19 침식 상태이상 제안

- `ver5/idea/ver6_concept.md`, `result/20261219/v6-erosion-status/검토.md`: 침식을 지형 불이익 증폭으로 변경 — 약점공략과 역할 구분.

## 2026-12-19 침식과 약점공략 비교

- `result/20261219/v6-erosion-compare/검토.md`: 피해량별 효과 대조 — 손건의 역할 중복 검토.

## 2026-12-19 침식과 지형 흔적

- `result/20261219/v6-erosion-terrain/검토.md`: 침식 원안과 지형 조합안 비교 — 손건의 공격 책략 활용 검토.

## 2026-12-19 육성 시너지 회고

- `result/20261219/v6-synergy-recap/검토.md`: 기존 조합을 12가지로 분류 — 손건의 대안 탐색 기준 정리.

## 2026-12-19 손건의 이간 검토

- `result/20261219/v6-sunqian-disrupt/검토.md`: 적의 호위·협동 차단 제안 — 종횡가의 방해 역할 강조.

## 2026-12-19 손건의 속공 대안

- `result/20261219/v6-sunqian-options/검토.md`: 주선·방책·박학 비교 — 사신과 지원 역할 반영.

## 2026-12-19 손건의 고유 특성 검토

- `result/20261219/v6-sunqian-four/검토.md`: 네 후보와 학습 순서 비교 — 병법치 지원과 원거리 약화 연결.

## 2026-12-19 조운의 간파

- `ver5/idea/ver6_officer_styles.md`, `ver5/idea/ver6_concept.md`: 침착을 간파로 교체 — 적의 책략 차단.
- `result/20261219/v6-zhaoyun-insight/검토.md`: 간파 적용 범위 기록 — 고유 후보 확인.

## 2026-12-19 조운의 지형 적응

- `ver5/idea/ver6_officer_styles.md`, `ver5/idea/ver6_concept.md`: 조운의 공방 중심 후보 제안 — 지형 적응과 단독 전투 연결.
- `result/20261219/v6-zhaoyun-terrain/검토.md`: 지형별 공방 비교 — 곱연산 확인.

## 2026-12-19 조운의 고유 특성 검토

- `result/20261219/v6-zhaoyun-four/검토.md`: 일신시담의 단계별 효과 제안 — 단독 돌파와 구출 연결.

## 2026-12-19 화공의 확정 치명타 유지

- `ver5/idea/ver6_concept.md`, `ver5/idea/ver6_officer_styles.md`: 화공의 현행 효과 유지 — 물리 공격과 책략 구분.
- `result/20261219/v6-fire-critical/검토.md`: 확률 가산안 철회 — 심모와 별도 검토.

## 2026-12-19 번궁의 회피와 화계

- `ver5/idea/ver6_officer_styles.md`: 번궁의 고유 후보 변경 — 간옹과 역할 구분.
- `result/20261219/v6-fangong-fire/검토.md`: 화계 경로와 화공 대안 정리 — 부관 공유 영향 검토.

## 2026-12-19 진도 확정과 번궁 검토

- `ver5/idea/ver6_officer_styles.md`: 진도 보복 강화 확정 — 인접 아군 피격 반영.
- `result/20261219/v6-chendao-fangong/검토.md`: 번궁의 약화와 약점공략 제안 — 연타 조합 비교.

## 2026-12-19 진도 고유 후보 검토

- `result/20261219/v6-chendao-four/검토.md`: 보복 강화 대안과 결사 비교 — 인접 아군을 지키는 운용 검토.

## 2026-12-19 합류순 두 번째 네 명

- `result/20261219/v6-allies-05-08/검토.md`: 진도·번궁·조운·손건의 고유 후보 비교 — 합류순 육성 검토.

## 2026-12-19 간옹의 고유 특성 확정

- `ver5/idea/ver6_officer_styles.md`, `result/20261219/v6-jianyong-final/검토.md`: 보조칸 추가 확정 — 승인한 네 특성 기록.

## 2026-12-19 간옹의 약화 3단계 확정

- `ver5/idea/ver6_concept.md`, `ver5/idea/ver6_officer_styles.md`: 간옹의 약화 3단계 허용 — 세객과 학습 효과 통일.
- `result/20261219/v6-jianyong-approved/검토.md`: 단계별 효과 기록 — 확정 범위 명시.

## 2026-12-19 간옹의 약화 단계

- `result/20261219/v6-jianyong-weaken/검토.md`: 세객과 강화 단계 대조 — 미정 사항 구분.

## 2026-12-19 간옹의 고유 특성 검토

- `result/20261219/v6-jianyong-four/검토.md`: 약화 통합과 보조칸 추가 검토 — 사격과 지원 선택 확대.

## 2026-12-19 일당백 상향

- `ver5/idea/ver6_concept.md`, `ver5/idea/ver6_officer_styles.md`: 일당백의 적 한 명당 보정 4% — 세 명부터 방어 이점 확보.
- `result/20261219/v6-surrounded-four/검토.md`: 일기당천과 비교 — 아군 인접 조건 구분.

## 2026-12-19 장비의 무쌍과 투지

- `result/20261219/v6-zhangfei-four/검토.md`: 고유 네 후보와 투지 회복량 비교 — 무쌍 재사용 조건 검토.

## 2026-12-19 관우의 관통과 기세

- `ver5/idea/ver6_concept.md`: 관통 합산 확정과 기세 대안 기록 — 장비와 부관 조합 검토.
- `result/20261219/v6-guanyu-momentum/검토.md`: 속공 학습처 대조 — 현행과 개편안 구분.

## 2026-12-19 관우의 돌진과 격퇴

- `ver5/idea/ver6_concept.md`: 위압·질주·격파·속공 및 계산 예시 수정 — 돌진과 격퇴 조합 반영.
- `ver5/idea/ver6_officer_styles.md`: 관우 후보 교체 — 두 운용 방향 기록.
- `result/20261219/v6-guanyu-four/검토.md`: 수치와 비용 기록 — 투자 순서 비교.

## 2026-12-19 관우의 첫 일격

- `ver5/idea/ver6_officer_styles.md`, `ver5/idea/ver6_concept.md`: 질주·참장 제안 — 장거리 돌진과 강적 상대에 집중.
- `result/20261219/v6-guanyu-charge/검토.md`: 안량 상대 예시 — 적토마와 관통의 조합 확인.

## 2026-12-19 자동 대비와 응급치료

- `ver5/idea/ver6_concept.md`, `ver5/idea/ver6_officer_styles.md`: 자동 대비에도 인덕 적용 — 조합 효과 유지.
- `result/20261219/v6-auto-defense/검토.md`: 자동 회복량 예시 — 강화별 차이 확인.
- `result/20261219/v6-heal-scope/검토.md`, `ver5/idea/ver6_concept.md`: 응급치료 별도 개편 명시 — 유비의 네 후보 유지.

## 2026-12-19 인덕 강화의 중복 회복

- `ver5/idea/ver6_concept.md`, `ver5/idea/ver6_officer_styles.md`: 현재 강화 종류당 5%씩 두 범위에서 각각 회복하도록 조정 — 기존 강화와 배치의 효과 반영.
- `result/20261219/v6-indeok-overlap/검토.md`: 기민의 중복 회복 비교 — 강화 종류와 회복 횟수 구분.

## 2026-12-19 유비의 행동 비용과 관우의 첫 학습

- `ver5/idea/ver6_concept.md`: 패기의 행동 소모와 강화 폐지, 인덕 강화 10%, 응급치료와 의협 통합 반영 — 한 번의 행동과 1,000점 투자에 맞춰 효과 정리.
- `ver5/idea/ver6_officer_styles.md`: 유비·미방의 운용 설명 수정과 관우 검토 연결 — 장수별 효과 일치.
- `result/20261219/v6-guanyu-review/검토.md`: 위압·개전·격파·기습의 첫 학습 및 조합 비교 — 관우의 첫 타와 격퇴 선택 검토.

## 2026-12-19 독려 일괄 학습과 인덕의 범위

- `ver5/idea/ver6_concept.md`: 독려 다섯 책략 일괄 학습과 상서 비용 반영, 인덕의 전파·회복 단계 분리 — 무료 대비부터 인덕을 활용하고 범위 강화의 배치 가치를 살린다.
- `ver5/idea/ver6_officer_styles.md`: 유비의 첫 학습과 감화 후보 재검토 표시 — 바뀐 학습 순서 반영.
- `result/20261219/v6-indeok-area/검토.md`: 기민의 두 중심과 겹치는 칸 도식화 — 적용 범위와 회복 횟수 구분.

## 2026-12-19 유비의 인덕 회복과 감화

- `ver5/idea/ver6_officer_styles.md`: 유비를 독려·용인술·패기·인덕으로 정리 — 강화와 회복을 함께 지휘하는 역할 반영.
- `ver5/idea/ver6_concept.md`: 인덕의 대상별 회복, 독려 강화의 감화와 패기 전파, 두 단계 비용안 기록 — 배치로 강화 대상을 정하는 구상 검토.
- `result/20261219/v6-liubei-healing/검토.md`: 인덕 회복 예시 정정 — 최대 병력 증가안 폐기.
- `result/20261219/v6-gamhwa/검토.md`: 분기와 패기의 추가 대상 비교 — 확정 사항과 세부 제안 구분.

## 2026-12-19 유비의 강화 횟수와 병력

- `result/20261219/v6-liubei-ren-2/검토.md`: 강화 대상별 병력 5% 누적과 회복안 비교 — 유비의 지휘와 고유 특성 조합 검토.

## 2026-12-19 초반 네 장수의 1,000점 투자 가치

- `ver5/idea/ver6_officer_styles.md`: 유비에게 용인술을 복귀시키고 간옹의 허점을 순발력 저하로 교체 — 부관 편성과 명중 투자를 살리는 안 검토.
- `result/20261219/v6-first-four-cost/검토.md`: 독려 강화와 감화 통합, 개전·추살·기습 조정 비교 — 장비의 네 후보처럼 첫 구매가 전술을 바꾸는지 점검.

## 2026-12-19 합류 순서별 고유 특성 1차

- `result/20261219/v6-first-four/검토.md`: 유비·관우·장비·간옹의 고유 후보 네 개씩과 첫 학습 추천 기록 — 초반 역할과 행동 순서를 함께 검토.

## 2026-12-18 ver6 고유 후보 네 자리와 위연의 반격

- `ver5/idea/ver6_officer_styles.md`: 초반 동료와 주요 적장 재분류, 아군 40명·주요 적장 27명의 네 후보와 위연 권성안 작성 — 등장 시기와 반격 중심 운용을 반영.
- `ver5/idea/ver6_concept.md`: 이야기 전용 번아를 육성 집계에서 제외하고 권성 검토안 연결 — 현행 자료와 설계 대상을 구분.
- `result/20261218/v6-four-traits/검토.md`: 분류와 네 자리 검토 결과 기록 — 후속 논의 기준 보존.

## 2026-12-18 ver6 장수별 전투 스타일 논의

- `ver5/idea/ver6_officer_styles.md`: 아군 41명과 적군 114명을 주요·기타로 분류하고 운용, 대응, 고유 후보 제안 — 단독 확정 없이 장수 조합에 따라 달라지는 전술 검토.
- `ver5/idea/ver6_concept.md`: 후속 논의 문서 연결 — 기존 채택 사항과 새 제안을 구분.
- `result/20261218/v6-officer-styles-2/검토.md`: 명단 대조 기준과 논의 요약 기록 — 영입 전후 같은 인물의 분류 확인.

## 2026-12-18 ver6 육성 개편 논의 통합

- `ver5/idea/ver6_concept.md`: 승급 경로와 특성표 갱신, 자연 발동률 70%와 특성 가산 원칙 및 연전·필살 희소화 검토 기록 — 확률 투자와 부관 조합의 가치를 보존.
- `result/20261218/v6-trait-handoff/이어가기.md`: 새 세션 시작 문구와 통합 문서 링크 작성 — 아군 확정 발동 효과 논의를 이어가기 위해 정리.

## 2026-12-18 권사와 권성의 승급 가치

- `result/20261218/martial-arts-deputy/검토.md`: 보법과 권법의 배치 및 연노병의 단계별 연타율 비교 — 권성을 부관으로 육성할 때의 효과 확인.

## 2026-12-18 흉적과 연노병의 확률 특성

- `result/20261218/crit-double-support/검토.md`: 치명타지원·연속공격지원의 연속 발동 확률과 단계별 기대 피해 비교 — 기본 능력치가 높은 장수의 강화 가치를 확인.

## 2026-12-18 병종별 특성 개편표

- `result/20261218/class-trait-roster-v2/병종별특성.md`, `index.html`: 28개 병종의 등급별 특성 효과·현행 대비 상태·경로별 비용 정리 — 병종 상성과 장수 조합을 비교하고 이동 거리 조건과 중복 연타를 걷어낸 검토안 기록.

## 2026-12-18 기병의 강화 선택 재검토

- `result/20261218/cavalry-trait-upgrades/기병.md`: 물리피해증가·견제사격 강화와 반격피해감소 단일 단계 제안, 유격 효과 정리 — 선공과 적 차례의 피해를 구분해 학습 가치를 비교.

## 2026-12-18 전차대 폐지와 장창병 상급 승급 검토

- `result/20261218/infantry-pike-cavalry-proposal/설계안.md`: 중보병 이후 근위병·장창병 분기와 기병의 물리 공방 배치, 반격 피해 중복 계산 — 보병의 역할을 구분하고 기병의 피해 감소 효과가 겹치는 지점 확인.

## 2026-12-18 병종별 무료 1개와 유료 2·3·2개 설계

- `result/20261218/class-traits-232/병종설계.md`: 13개 계통의 학습·강화 배치, 병법 5종과 문관별 선택 비용 비교 — 병종마다 여덟 칸을 유지하면서 승급 후 전투 방식이 달라지도록 설계.

## 2026-12-18 ver6 육성 개편 구상 문서화

- `ver5/idea/ver6_concept.md`: 성장·학습, 병종과 부관, 군략·비책과 수계 배정, 시너지와 경험치 논의를 한 문서에 정리 — 채택한 방향과 미확정 수치·배치를 구분해 다음 설계의 기준으로 사용.

## 2026-12-18 유비군 수계 배정 결정

- `result/20261218/water-trait-three-officers/결정.md`: 이적·마량·주창에게 고유 학습 후보로 수계를 추가하고 수군은 적 전용으로 유지하기로 기록 — 유비군 기존 병종을 유지하면서 수계와 부관 조합을 확보.

## 2026-12-18 유비군 수군 후보 검토

- `result/20261218/liubei-navy-candidates/후보.md`: 주창·관우·오반·진식의 수전 근거와 번성 필수 편성 대조 — 수군 출전과 부관을 통한 수계 확보 가능성 구분.

## 2026-12-18 문관의 군략과 확산 강화

- `result/20261218/scholar-trait-progression/설계안.md`: 선견 개명과 회복 강화, 확산의 지형 책략 통합, 군사 전용 책략지원의 학습 경로 정리 — 속성 선택을 보존하면서 문관 학습 목록을 줄이는 안 검토.

## 2026-12-18 현행 병종 특성 수 확인

- `result/20261218/current-class-pool-count/집계.md`: 승급 경로별 학습 후보와 강화 포함 단계 수 집계 — 무료 포함 8개 안의 축소 폭 확인.

## 2026-12-18 강화와 약화 종류별 피해 증가

- `result/20261218/trait-buff-debuff-count/설계안.md`: 약점공략·기세등등의 집계 기준과 위압·요극 예시 정리 — 다양한 책략과 공격 순서에 보상하는 조합 검토.

## 2026-12-18 병종 8개와 장수 고유 4개 검토

- `result/20261218/class-eight-officer-four/설계안.md`: 관우의 부관 매력 보정과 41명의 고유 후보 수 확인, 병종 학습 칸과 편성 예시 비교 — 최종장까지 육성할 장수와 부관을 고르는 재미 검토.

## 2026-12-18 상급 병법과 문관 부관 설계

- `result/20261218/class-tactics-adviser/설계안.md`: 상급 병법 5종의 배치와 문관의 선견·조언, 관우와 제갈량의 부관 효과 계산 — 병법치 축적과 소비가 부관·장비 선택에 미치는 영향 검토.

## 2026-12-18 보유 병법치와 전투력

- `result/20261218/mana-reserve-traits/설계안.md`: 공격병법·방어병법·회피법의 비율과 장수 5명의 장비 효과 비교 — 병법치 최대량과 회복 장비가 각각 유리한 시점을 검토.

## 2026-12-18 특성 178종 시너지 전수 검토

- `result/20261218/trait-synergy-inventory/설계안.md`: 178종의 유지·개편·통합·삭제 판단과 신설 후보 12종, 효과 발동 순서 정리 — 균일 학습 비용에서 조합과 강화의 가치를 비교.
- `result/20261218/trait-synergy-inventory/index.html`: 현행 263단계 설명과 배정처를 제안에 연결한 검색표 작성 — 장수·장비·조합별 영향 확인.

## 2026-12-18 회복과 격퇴 연쇄로 배우는 특성 조합

- `result/20261218/healing-intimidation-synergy/설계.md`: 회춘·재기 후보와 관우의 위압·요극 연쇄를 정리하고 추가 격퇴 시 위압 미발동을 재현 — 기본 모드에서 발견한 원리를 고난도 무작위 모드에서 응용하도록 설계.

## 2026-12-18 병종·고유 특성·장비의 시너지 설계

- `result/20261218/trait-synergy-concept/설계안.md`: 병종별 역할과 고유 특성 분리, 무작위 배정 기준 및 장비 교환에 따른 전술 예시 작성 — 매 판 얻은 효과로 진형과 공격 순서를 새롭게 선택하도록 설계.

## 2026-12-18 병종 특성 1,000점 단위 개편 제안

- `result/20261218/class-trait-1000-proposal-2/제안.md`: 13개 계통의 무료 특성, 단계별 유료 특성, 강화 효과, 장수별 투자 예시와 경험치 산식 정리 — 40레벨에 상급 특성 하나만 배워도 승급한 병종의 역할이 드러나도록 설계. 게임 데이터와 규칙은 유지.
- `result/20261218/class-trait-1000-proposal-2/index.html`: 개인 특성 예산과 부관임명 여부를 반영하는 레벨별 조합 계산표 작성 — 제한된 구매 횟수 안에서 전투 특성과 강화의 선택 비용 비교.

## 2026-12-18 강화·약화 20% 고정, NPC 화계·혼란, 방통 병법서, 부동·봉격 2단계 삭제, 방술사 폐기

- `ver5/internal/core/combat.go`, `engine.go`, `ver5/internal/ai/eval.go`: 능력치 버프·디버프는 출처와 상관없이 ±`Rules.BuffPercent` — `applyStatus`가 부호만 보고 비율을 맞추고, 책략 약화(`spell_stat:`)·차례 버프(`turn_buff:`)·진형(`aura_buff_self:`·`cross_aura_buff:`·`aura_buff:`)이 데이터 숫자 대신 공통 비율을 씀. 개편(82d370d3) 때 책략 약화 값이 1로 들어가 −1%만 걸리던 버그 수정, AI도 20%로 평가.
- `ver5/assets/data/traits.json`, `ver5/internal/testdata/mini/traits.json`, `ver5/internal/content/vocab.go`: 위 효과 키의 값을 있음 표시 1로 통일·주석 수정 — 숫자가 비율로 오해되지 않게.
- `ver5/assets/data/characters_story.json`: 황보숭·번궁·허사 계획(`Traits`)에 화계를 화공 바로 앞에, 곽가 계획에 혼란을 논변 바로 앞에 넣음 — 선행 없이 화공·논변만 있어 효과가 없던 것.
- `ver5/internal/content/randomize.go`, `ver5/internal/core/formation.go`: 무작위 모드의 방통 병법서는 방통이 연환을 가졌으면 연환, 아니면 방통 특성 중 선행 없는 가장 비싼 것을 가르치고 이름·설명을 그 특성으로 다시 씀("방통이 남긴 병법서" 설명 삭제) — 다른 특성을 가르쳐도 "병법서·연환"으로 남던 것.
- `ver5/assets/data/traits.json`, `equipment.json`: 부동·봉격 2단계 삭제(여는 책략이 없었음), 1단계는 단계 없는 특성으로. 2단계만 주던 대장간 강화 정신부→정신부·강 삭제.
- `ver5/internal/core/api.go`: 데이터가 바뀐 뒤 불러오는 세이브는 빠진 아이템·창고 장비를 버리고(`adaptStock`), 들 수 없게 된 장착 장비는 인벤토리가 아니라 창고로 보냄 — 정신부·강을 가진 세이브가 열리고, 장비가 아이템 주머니에 들어가 불러오기가 거부되던 버그 수정.
- `ver5/internal/content/content.go`, `ver5/assets/data/classes.json`: 병종 `Deprecated` 필드, 방술사에 표시 — 선술사가 풀을 물려받아 데이터엔 남기되 쓰지 않는 병종.
- `ver5/internal/content/*_test.go`: 병종 설계 점검(풀·계획·선행·책략 뿌리·숲 이동·팔레트·명칭)에서 폐기 병종을 건너뜀, `TestDeprecatedClassesAreOutOfUse` 추가(장수·승급·배치가 폐기 병종으로 가지 않음). `ver5/internal/core/learn_trait_item_test.go`(40개 시드로 연환 유지·대체 둘 다 확인), `core_test.go`(세이브 적응·20% 고정) 보강, `area_target_test.go`·`event_waves_test.go`·`scene_actions_test.go`(이벤트 −30·−40 → −20)·`gear_ch22_test.go`(효과 값 1)·`trait_stage_test.go`(정신부 강화 목록 제외) 현행화.
- `ver5/docs/logic-traits.md`, `logic-combat.md`, `balance-battle.md`, `data-item.md`: 20% 고정 규칙, 병법서 `Owner`, 방술사 폐기, 세이브 적응 반영, 부동·봉격 2단계 미결 항목 삭제. 결과: `result/20261218/trait-cleanup-buff20-npc-fire/`.

## 2026-12-18 규칙 데이터 한 벌로 합치기(현규칙만 남김)·문서 현행화

- `ver5/assets/data/{traits,classes,skills,equipment,items}.json`: 개편 데이터(`assets/data_reform`)로 통째로 교체 — 게임이 이미 쓰던 현규칙을 유일한 데이터로. 옛 규칙은 git에 남는다.
- `ver5/assets/data/{characters,characters_story,shops}.json`: 키마다 개편 항목으로 덮고 개편에 없던 항목(이통·조진·마충·관흥·이이·일반 부대 발석거, 상점 50곳)은 그대로. 왕보·조루의 `Look`은 더 완전한 옛 쪽(초상 없음·팔레트)을 살림 — 합친 결과가 게임이 쓰던 데이터와 같은지 전 항목 비교로 확인.
- `ver5/assets/data/game.json`: `Rules`에 개편 규칙 값(`MagicHitByMorale`·`PoisonNonLethal`·`PlunderOnVictory`·`MaxRangeExtend` 2·`SideShareMax` 0.6) 반영.
- `ver5/assets/data_reform/`, `ver5/tools/build_reform_data.py`: `trash/20261218-rules-single-dataset/`로 옮김 — 두 벌을 같이 고치던 일을 없앰.
- `ver5/internal/content/ruleset.go` → `trait_stage.go`, `content.go`: 규칙세트 전환(`ForRuleSet`·`HasReform`·`RuleSet`·data_reform 탐색·gob 키) 삭제, 단계 특성 함수만 남김.
- `ver5/internal/core/{engine,api,waypoint,types}.go`, `ver5/internal/session/session.go`: `NewGameWithOptions`·`Start.RuleSet`·`State.RuleSet`·`Request.RuleSet` 삭제 — 새 게임·이어하기·지점 시작이 늘 한 데이터.
- `ver5/internal/gui/{windows,game,waypoints}.go`, `uidemo_reform.go` → `uidemo_traitstage.go`: 디버그 "특성 체계: 강화안/현행" 토글 삭제, 데모 이름 `reform`→`traitstage`, `smith_reform`→`smith-upgrade`.
- `ver5/cmd/srpg-cli/main.go`, `ver5/cmd/_packassets/main.go`: `-ruleset` 옵션·`data_reform.gob` 삭제 — srpg-cli·자동전투·밸런스 측정 등 모든 도구가 현규칙으로 돈다.
- `ver5/internal/content`·`core`·`gui`·`autoplay` 테스트: 옛 규칙 결정을 고정하던 테스트(병종 풀 목록, 2026-11-17 특성 결정, 원시·곽가 논변·독계 순서, 장전 등) 삭제·현행화, 단계 특성 규칙(위 단계만 계획에 둬도 됨, 반 풀 포함)에 맞춰 선행·Learn 점검 수정.
- `ver5/docs/logic-traits.md` 외 문서: 현규칙만 기술하도록 다시 씀(승급 20·40, 단계 특성, 책략 명중 사기 등), 옛 개편 설계 노트는 trash로. `AGENTS.md`에 데이터는 `assets/data` 한 벌이라는 줄 추가. 결과: `result/20261218/rules-single-dataset/`.

## 2026-12-18 보조칸 추가를 병종 풀에서 빼 간옹 고유 특성으로

- `ver5/assets/data_reform/classes.json`: 상급 병종 14종 학습 풀에서 `extra_sub_slot`(보조칸 추가) 삭제 — 병종마다 같은 범용 특성이 끼어 상급 정체성을 흐리고 비용 합만 1,000 늘렸기 때문.
- `ver5/assets/data_reform/characters.json`: 간옹 `Learn`·`Traits`에 `extra_sub_slot` 추가 — 고유 특성이 약한 개인에게 개성을 주려고.
- `ver5/assets/data_reform/traits.json`, `ver5/tools/build_reform_data.py`: 보조칸 추가 설명에서 "상급 공통" 삭제, 생성 스크립트의 병종 풀에서도 제거 — 데이터와 스크립트 일치.

## 2026-12-17 실행 오류(패닉) 발생 시 버그 리포트 자동 업로드 구현

- `ver5/internal/gui/bug_report.go`, `bug_report_test.go`: 수동 버그 리포트의 메타/세이브 스냅샷 조립 로직을 `buildBugReport`로 공통화(엔진 상태 손상 시 `recover` 보호 포함)하고, `[AUTO-CRASH]` 접두사·6000자 안전 절단(`formatCrashSymptom`)을 적용해 초기 부팅(`g == nil`) 및 실행 중 크래시를 `/v1/bug-reports`로 전송하는 `ReportCrash` 및 단위 테스트(`TestFormatCrashSymptom`, `TestReportCrashStartupAndRuntime`) 추가 — 치명적 오류 발생 시 사용자가 직접 제보하지 않아도 스택 트레이스와 직전 세이브를 자동 수집하기 위함.
- `ver5/mobile/mobile.go`, `mobile_test.go`: `StartWithProgress`에서 `savesDir`·`activeGame`을 보관하고 프로세스당 1회만 업로드하는 `ReportCrash(errText) (int64, error)`(`sync.Once`) 및 단위 테스트(`TestReportCrashUploadsOncePerProcess`) 추가.
- `ver5/android/src/com/orca/srpg/ver5/MainActivity.java`: `showError()`에서 "실행 오류" 다이얼로그를 띄우는 동시에 백그라운드 스레드로 `Mobile.reportCrash()`를 호출해 자동 전송 중/완료(`#ID`)/실패 상태를 다이얼로그에 실시간 표시(Go 패닉과 Java 부팅 예외 스택 모두 포함).
- `ver5/cmd/srpg-gui/main.go`: 데스크톱 `ebiten.RunGame(g)` 실행을 `runGameWithCrashReport`로 감싸 비검증 모드(`!g.Verify`) 패닉 시 스택 출력 후 `g.ReportCrash`로 자동 업로드하도록 추가. 결과: `result/20261217/auto-crash-bug-report/summary.md`.

## 2026-12-17 출전 준비 UI(B안 + 좌우 슬라이드 관리 전환) 설계 및 구현

- `ver5/docs/plan-sortie-slide-ui.md`: 기존 `◀`/`▶` 화살표 버튼을 제거하고 페이지 1(좌측 `출전 부대` 얼굴+부관 카드 메인 + 우측 `대기 장수` 원클릭 표)에서 우측 `상세`·카드 클릭 시 왼쪽으로 슬라이드되어 페이지 2(`장수 관리` 전체 화면: 좌측 아군 목록 + 우측 `장비·특성·부관·열전`)가 펼쳐지는 2페이지 슬라이드 UI 설계서 작성.
- `ver5/internal/gui/{party.go,sortie.go,sortie_unified.go,game.go,campaign_auto.go}`: 2페이지 가로 슬라이드(`phase`+`bezier` 0.26s ease-out, 전환 중 오프스크린 버튼 차단, `ESC`로 편성 복귀) 구현 — `◀`/`▶` 화살표 제거, 좌측 출전 카드에 벡터 X `제외` 칩·카드 클릭(관리 슬라이드)·부관 메달(`부관` 탭 직행) 연결, 우측 대기 장수 리스트(`출전`/`상세`, `기본·전투·열전` 뷰) 및 좌/우 세로 슬라이드 핸들(`관리`/`편성`) 추가, 페이지 2 좌측 `pairRoster` 아군 목록 + 우측 4탭(`장비·특성·부관·열전`) 기존 렌더러 통합.
- `ver5/internal/gui/{skin.go,ui_kit.go,sortie.go,sortie_unified.go}`: 공통 버튼 렌더러(`btnFace`, `mBtn`)에 목판 운문 부조 재질(`BtnWood`)과 음각 목조 9-slice 테두리(`BtnRim`)를 적용하고 역할별 컬러 버튼(`roleBtn`: `출전` 초록·`부관` 남청·`제외` 붉은색)을 도입, 세로(`sheetNarrow`) 출전 화면에서 중복 세로 핸들을 제거하고 탭 액션 줄을 푸터 위로 분리해 겹침 해소.
- `ver5/internal/gui/{sortie_deputy_test.go,scroll_test.go,uidemo_sortie.go,uidemo_zz_tmp_sortie_deputy.go}`: 페이지 0/1 전 해상도(세로 `1080×2400@160` 포함) 버튼 겹침·이탈 검사, `TestSortieSlideNavigation`, 데모 갱신 및 실게임 캡처(`result/20261217/sortie-slot-ui-proposal/sortie_slide.mp4`, `after_sortie/`, `portrait_sortie/`) 검증 완료.

## 2026-12-17 조조군 주요 무장 전용 장비, `EquipmentAt` 착용 시기 시스템 및 `SS` 등급 표기 추가

- `ver5/internal/content/{content.go,scenario.go,spawn.go,validate.go}`, `ver5/internal/core/{engine.go,gear_tier_test.go}`: `Character.EquipmentAt`(장비 ID → 장착 시작 챕터 번호)과 `Stage.Chapter`를 추가해 NPC 무장이 지정 챕터부터 자동으로 해당 슬롯 장비를 장착하도록 구현(`ApplyEquipmentAt`) 및 단위 테스트(`TestEquipmentAtFollowsChapter`) 추가 — 초반 등장 시기와 후반 격파 보상 시기에 따라 무장 장비를 캐릭터 데이터 한 곳에서 관리하기 위함.
- `ver5/internal/gui/{acquire.go,equipment_window_test.go}`: `bonusGrade()`에 `+6 → "SS"` 등급을 추가하고 `TestBonusGrades` 갱신 — 허저 `대도`(공 +6, 특성 없음)의 깡공 특화 정체성을 UI에서 직관적으로 표시하기 위함.
- `ver5/assets/{data,data_reform}/traits.json`: `palm_wind`(장풍) 1·2단계(`palm_wind_2`, `palm_range: 2`) 및 물리 명중 시 2턴 부동 특성 `hit_root`(부동 공격) 추가.
- `ver5/assets/{data,data_reform}/equipment.json`: 신규 장비 6종(`great_axe` 대부, `heavy_blade` 대도, `featherless_arrow` 몰우전, `azure_halberd` 청룡극, `black_iron_armor` 흑철갑, `crimson_bow` 적궁백시) 추가.
- `ver5/assets/{data,data_reform}/{characters.json,characters_story.json}`, `ver5/assets/scenario/hero/{stage25.json,stage34v.json}`: 조조(`맹덕신서`), 서황(`대부`), 허저(`대도`+`몰우전`), 하후연(`적궁백시`+`행군기`, 특성 `기습·저지·속공·기동전술`, `stage34v` 하후연 격파 보상도 `적궁백시`로 변경), 장합(`이광의 활`·`백은갑옷` 26장부터, `책략방어`→`교화`로 책사 킬러화), 조인(`흑철갑`, `stage25` 보조목표 보상도 `흑철갑`으로 변경), 악진(`청룡극`+`거울갑옷`), 우금(`금흉갑` 24장부터·`가절월` 35장부터) 반영. 결과: `result/20261217/wei-officer-equipment/summary.md`.

## 2026-12-17 세로(Portrait) 모바일 UI 전면 재설계 구현 및 사례 조사

- `ver5/internal/gui/{portrait_battle.go,ui_kit.go,portrait_layout_audit_test.go}`: 비활성 세로 커맨드 버튼(`click == nil`)이 `addButton`에 등록되어 탭 시 `runButton`에서 `nil pointer dereference`로 크래시나던 버그 수정 — `drawPortraitStyledTile`에서 `click != nil`일 때만 버튼을 등록하고, `runButton`에도 `b.click == nil` 방어 가드 추가 및 `TestPortraitBattleFixedDockAndAlignment`에 전 버튼 `click != nil` 검증 추가.
- `ver5/internal/gui/{portrait_battle.go,hud_corner.go,sortie_unified.go}`: 세로 전투에서 장수 선택·이동·명령 시 **50% 4탭 장수 상세 | 21% 상시 타일 정보(`이동 대상` 또는 `현재 지형`, 날씨+속성 책략 보정 포함) | 26% 1열 명령 스택** 3단 구성 도입, 대상 지정(`target`) 시 축약 카드를 폐기하고 기존 `g.side()`/`g.gauge()` 기반 **풀 전투 예측(양측 병력·치명타·잔여 병법치·예상 경험치/`LV UP`·명중/치명/2회%·반격 여부/피해/확률·격파/효과/다중 대상)**을 좌측 70% 카드에 직접 표시, 대기 카드에 `기상` 효과 요약 및 상단 바 `위협` 토글 추가, 출전 준비 대기 목록(`sortieWaitPanel`)에 누락된 `사기·병법회복`(전투) 및 `민첩·운`(열전) 6대 능력치 전량 복구·세로 터치 크기(`기본/전투/열전` 38px, `출전/상세` 42px) 상향 완료. 결과: `result/20261217/portrait-mobile-ui-redesign/qa_captures/{battle_full,sortie_full}/`.
- `ver5/internal/gui/{table.go,ui_kit.go,party.go,officer_window.go,sortie.go,sortie_unified.go,deployment.go,windows.go,portrait_layout_audit_test.go,portrait_sheets_test.go}`: 수평 터치 드래그·관성 스크롤(`beginHScroll`/`pressTableAxis`/`tableHBar`)을 도입하고, 장수 관리(`partyWindow`)와 출진 준비 관리(`sortieManageStrip`) 상단 장수 스트립을 공통 **주장(큰 초상화)+우하단 부관 메달 묶음 카드 + 수평 드래그 스크롤바**(`drawPortraitOfficerStrip`, `이전`/`다음` 버튼 제거)로 통합, 출진 준비(`sortie.go`/`sortie_unified.go`) 및 배치(`deployment.go`) 세로 화면에 모바일 UI 규칙(`portraitEdgeInset=18`, `편성/관리`/`출전/제외` 40px, 탭·하단 버튼 `touchH=48`, 출전 카드 우상단 제외 `×` 버튼 `18→28 UI px`·터치 영역 `38×38 UI px` 확대 및 이름 좌측 정렬, 특수기호 제거) 적용 및 전담 회귀 감사 테스트(`TestPortraitSortieAndOfficerStripRules`) 추가·실게임 캡처(`result/20261217/portrait-mobile-ui-redesign/qa_captures/{sortie_portrait,party_strip}/`) 검증 완료.
- `ver5/internal/gui/{theme.go,hud.go,portrait_battle.go,portrait_battle_test.go,portrait_layout_audit_test.go,hud_units.go,hud_corner.go}`: 세로 전투 하단 고정 독을 가로폭(`100%`) 기준 백분율 비례 설계(독 높이 `58%`, 좌측 정보창 `70%` / 간격 `2%` / 우측 1열 세로 명령 스택 `28%`, 4개 버튼 `25%×4`·6개 버튼 `16.7%×6` 상하단 일치 및 물리 `140px` 미만 유지)로 개편 — 대기 좌측에 `전황 요약 + 전투 목표`, 유닛 선택·명령 좌측에 기존 네이티브 `g.detail(dst, o)` 4탭(`능력|특성|장비|열전`) 직접 임베드(`hud.go` 컴팩트 헤더 분기), 우측 1열 명령 버튼에 UI 컬러 아트 디렉터 서브에이전트 시안 중 확정된 **안 3(훈연 칠기 고금속 패티나: `L 20~28%` 훈연 엄버 기조 + 통일된 고청동/백동 테두리 + 상아금 서체)** 적용, `전장 부대 일람` 필터(`40px`)·행(`44px`) 상향 및 우상단 `닫기` 정렬 일치 완료. 결과: `result/20261217/portrait-mobile-ui-redesign/qa_captures/battle_final/`.
- `ver5/internal/gui/{theme.go,theme_test.go,game.go,skin.go,ui_kit.go,hud.go,windows.go,portrait_battle.go,acquire.go,waypoints.go}`, `ver5/internal/storage/storage.go`: UI 색상 시스템을 `theme.go`(`guiTheme` 구조체)로 중앙 집중화하고 `수묵(ink)`·`갈색(lacquer)` 2가지 테마를 도입 — `Settings.Theme`와 설정 화면 `UI 테마` 행을 추가해 가로·세로 어떤 화면에서도 두 톤을 자유롭게 전환할 수 있도록 통합(미지정 시 세로 기본 `수묵`, 가로 기본 `갈색`), 곳곳에 흩어져 있던 `if portrait` 색상 분기와 인라인 RGB 리터럴을 전부 `uiTheme` 토큰 참조로 치환 및 단위 테스트(`TestThemeSwitchingInLandscapeAndPortrait`) 검증 완료.
- `ver5/internal/gui/{portrait_battle.go,party.go,view.go,skin.go,ui_kit.go,windows.go,hud.go,hud_units.go,hud_corner.go,officer_window.go,uidemo_portraitbattle.go,portrait_layout_audit_test.go}`: 실기기 Android QA 피드백 7건 전량 수정 — ① `✕`/`←`/`◀`/`▶` 등 미지원 특수기호 제거(`닫기`/`명령`/`이전`/`다음`) 및 금지 원칙 명문화, ② 전투 전체 화면 정보창(`drawPortraitUnitOverlay`)을 기존 네이티브 `g.detail(dst, o)` 재사용으로 전환해 버프·부관·경험치·특성(특성치/구분/단계/강화 미리보기)·장비(성능/부착 특성) 정보 100% 보존, ③ 화면 좌우 최외각 `portraitEdgeInset=18` UI px 터치 안전 여백을 상단 바·하단 독·관리·소지품 전반에 적용, ④ 병법 서브독(`cardH=54`)과 소지품 그리드의 `▲/▼` 버튼 스크롤을 네이티브 드래그 연동 스크롤바(`beginScroll`/`tableBar`/`endScroll`)로 교체, ⑤ `clampCam`에 고정 하단 독 높이(`extraBot`)를 반영해 1배율 축소 시 전장 하단 잘림 해소, ⑥ `titledPattern`(전투 목표·메뉴·확인), `arrow`, `rowBack`, 특성 팝업, 길 안내 호버 등 잔존 갈색 톤을 수묵 차콜로 완전 통일, ⑦ `portraitDockH=304`·`panelTable().rowH=34`로 조정해 `전장 부대 일람` 하단 빈 여백 해소 및 회귀 테스트·실게임 캡처(`result/20261217/portrait-mobile-ui-redesign/qa_captures/`) 검증 완료.
- `ver5/docs/survey/others/ui.md`: 파이어 엠블렘 히어로즈, 폴리토피아, Into the Breach, 삼국지 조조전 온라인, 랑그릿사 모바일, 소드 오브 콘발라리아의 모바일 UI/UX 사례를 정리하고 `ver5` 세로 모바일 최종 설계 원칙을 도출.
- `ver5/internal/gui/skin.go`, `ui_kit.go`, `portrait_battle.go`, `officer_window.go`, `officer_cards.go`: 세로 모드(`portrait == true`)의 창·카드·버튼(`btnFace`, `choiceBtn`, `tabRow`) 전체를 안 1(수묵·여백형) 색감(수묵 차콜·주홍 인주·남청·고금)으로 일관 통일하고 여유로운 비례(풀폭 2줄 게이지, 3열 헤어라인 지형 스트립, 정사각 3×2 열전 카드, 50px 상단 초상화 스트립)를 적용하되, 기존 게임의 `ruyiPanel` 여의운 구름 무늬·`window_rim`·`btn-wood-tile`(부조 A)·`btn-rim-9slice`(슬림 음각 목조) 문법을 그대로 유지. 결과: `result/20261217/portrait-mobile-ui-redesign/ink_screens/`.
- `ver5/internal/gui/portrait_layout_audit_test.go`, `portrait_battle.go`, `hud_corner.go`, `officer_window.go`, `officer_cards.go`, `party.go`: 세로 UI 자동 레이아웃 감사 테스트(`TestPortraitBattleFixedDockAndAlignment`, `TestPortraitTopBarButtonGeometry`)를 추가하고, 3×2 명령 패드 1줄 `18 UI px` 수평선 통일·색상 위계 정돈·텍스트 그림자 절제, 세로 상단 바 터치 높이 `44 UI px`(물리 73px) 상향, 병법 서브독 잔여 `병법치` 및 `MP` 표기, 장수 관리 `8명` 우측 정렬·3행 수평선 통일(`79 (+12)`), 소지품 `창고`/장착자 색상 분리를 적용. 결과: `result/20261217/portrait-mobile-ui-redesign/polish_report.md` 및 4인 서브에이전트 시안 `result/20261217/portrait-mobile-ui-redesign/proposals/README.md`.
- `ver5/assets/graphics/ui/btn-{wood,silk,metal}-tile.png`, `btn-rim-9slice.png`, `ver5/internal/gui/assets.go`: 세로 모바일 버튼·카드용 저대비 회색조 재질 3종(메인 조각 목판 운문 부조 A, 초저대비 능라 비단·단조 청동 비늘)과 5px 슬림 음각 홈 목조 9-slice 프레임을 확정 적용하고 RGB 곱하기(`texturedFill`, `nineSliceTinted`) 파이프라인에 통합.
- `ver5/internal/gui/portrait_battle.go`, `hud_panel.go`, `hud.go`, `command.go`, `hud_corner.go`: 전투 세로 화면을 높이 고정 하단 독(`portraitDockH=264`)으로 전면 개편 — 좌하단 통합 정보칸(폰트 확대 + `지형/보정/이동` 3칸 미니카드, 맵 가림 0%), 우하단 재질·9-slice 컴팩트 커맨드 패드(3×2 / 2×2, `›` 제거, 아군·적군 공통 `정보` 전체 화면 상세창), 고정 앵커 병법/도구·전투 기록(스크롤)·전장 일람 서브독, 바깥 탭 취소 및 상단 슬림 바(`배속·목표·지도·관리·메뉴`) 적용.
- `ver5/internal/gui/officer_window.go`, `officer_cards.go`, `party.go`, `windows.go`, `portrait_sheets_test.go`: 세로 장수 관리를 균등폭 상단 스트립(`◀/▶`, 추천 점 분리) + 하단 정사각 상세(`열전` 3×2 목패결 카드, 컴팩트 `닫기`)로 개편하고, `소지품` 3열 정사각 그리드(장비 정상 밝기, 컴팩트 `▲/▼`, 겹침 없는 상세 카드) 및 모바일 설정 터치 안내문 적용. 결과: `result/20261217/portrait-mobile-ui-redesign/report.md`.

## 2026-12-17 여포(lubu) NPC 특성 플랜 2단계 상향

- `ver5/assets/data_reform/characters.json`: `lubu`(여포)의 `Learn` 목록은 1단계 그대로 유지하고 NPC 플랜인 `Traits`만 `["deadly_2", "hundred_foes_2", "horse_archery", "ranged_ward_2", "ambition_2"]`로 변경 — 특성 강화안 적용 후 적 여포가 필살·일당백·원거리피해감소 1단계로 매핑되어 약해진 문제를 해소하면서, 향후 아군 합류 시에는 관우·장비와 동일하게 1단계부터 육성하도록 분리. 결과: `result/20261217/lubu-reform-traits/summary.md`.

## 2026-12-17 자웅일대검 연전 1단 하향 및 낙양 병법서 점원 대사 수정

- `ver5/assets/data_reform/equipment.json`: `twin_swords`(자웅일대검)의 특성을 `relentless_2`(연전 2단)에서 `relentless`(연전 1단)로 변경하고 설명 문구를 맞춤.
- `ver5/assets/scenario/hero/explore03.json`: 낙양 `도구점 점원`의 병법서 안내 대사를 낙양·업·하비·양양·성도 등 대도시에서 판매하며 "허창? 거기도 큰 도시가 되면 팔겠지요."라고 덧붙이는 대사로 수정 — 반동탁 이전 시대에 허창이 아직 대도시가 아니었던 고증 반영. 결과: `result/20261217/twin-swords-and-luoyang-bookshop/summary.md`.

## 2026-12-17 전투맵 이동 가능 칸 파동 밝기 애니메이션 적용

- `ver5/internal/gui/command.go`: `order`에 `moveCosts map[content.Point]int`와 `setMoveOptions()`를 추가해 이동 가능 칸별 소모 이동력을 캐시하고, `orderMarks`의 `"move"` 단계에서 `moveWaveColor()`로 1초 주기(60fps 기준 60프레임)의 `math.Sin((frame - cost*8) / 60 * 2π)` 파동 밝기·투명도 변조(RGB `±9%`, Alpha `±10`)를 적용 — 이동 불가 칸과 혼동되지 않는 가시성을 유지하면서 아군 중심으로 바깥쪽으로 은은하게 퍼지는 이동 범위 연출 구현.
- `ver5/internal/gui/move_wave_test.go`: `moveWaveColor`의 2초 주기 반복 및 소모 이동력 증가에 따른 바깥쪽 위상 지연(파동 전파)을 검증하는 단위 테스트 추가. 결과: `result/20261217/move-range-ripple/summary.md`.

## 2026-12-16 Android 버그리포팅 텍스트 입력 누락 및 키보드 닫기 불가 수정

- `ver5/internal/gui/bug_report.go`: `bugReportInput()`에서 `AndroidTextInput != nil`일 때 `exp/textinput.Composer.Update()` 호출을 건너뛰고 뒤로가기(`KeyEscape`)만 처리하도록 수정 — Android에서 매 프레임 Ebitengine `exp/textinput`이 `EbitenView`에 IME를 강제 재활성화해 한글 음절이 누락되고 소프트 키보드가 닫히지 않던 문제 해소, 입력은 네이티브 `RequestAndroidTextInput` 다이얼로그로 일원화.
- `ver5/android/src/com/orca/srpg/ver5/MainActivity.java`: `showTextInputDialog()`의 비마스킹(`!masked`) 입력 타입을 `TYPE_TEXT_VARIATION_VISIBLE_PASSWORD`에서 `TYPE_CLASS_TEXT | TYPE_TEXT_FLAG_MULTI_LINE`(최대 5줄)으로 변경하고 `OnShowListener`에서 포커스·소프트 키보드 표시를 요청 — 한글 IME 조합 및 다중 줄 버그 증상 입력과 정상적인 키보드 닫기 지원.
- `ver5/internal/gui/bug_report_test.go`: Android 환경(`AndroidTextInput != nil`)에서 `bugReportInput()`이 `exp/textinput`을 호출하지 않고 뒤로가기로 오버레이를 닫는지 검증하는 단위 테스트 추가.
- `ver5/internal/core/{types.go,engine.go,reform_test.go}`: 버그 리포트 #2(`장비가 대비 후공격 안됨`) 수정 — `Prep` 책략(`대비` 등) 사용 시 경험치 획득으로 레벨업하면 즉시 `state.Learning`이 열려 `LegalActions`/`MoveAttackOptions`가 공격·이동·도구를 막던 문제를 해소하기 위해 `State.PendingLearning`에 보류했다가 해당 유닛의 행동 종료(`attack`/`item`/`skill`/`wait`/`end_turn`) 시 `Learning`으로 반영하도록 변경 및 회귀 테스트(`TestPrepSkillLevelUpDefersLearningUntilTurnEnds`) 추가. 결과: `result/20261216/android-bugreport-keyboard/summary.md`.

## 2026-12-15 군량고(`G`) 구조물 타일(`granary`, `burnt_granary`) 신규 제작 및 `B28V` 적용

- `tools/spritetool/assets/ver5-sites/{granary.png,burnt_granary.png}`, `ver5/assets/graphics/map/extra.png`, `ver5/assets/graphics/index.json`: B1(초가 차양 + 3단 쌀가마니 + 보급 상자·곡식 바구니·손수레)과 B3(불타 무너진 목조 뼈대·잿더미·부서진 수레) 기반으로 `64×56`(`pivot: [32, 40]`) 도트 타일 제작 — 바닥 땅을 제거하고 투명 배경 + 반투명 알파 접지 그림자만 적용해 초원·성내 돌바닥·흙길 어디에 얹어도 자연스럽게 어우러지도록 구현.
- `ver5/assets/data/{game.json,terrain.json}`, `ver5/internal/gui/field_native.go`, `ver5/tools/mapgen/mapgen.py`: 신규 구조물 `G`("군량고", `Grounds: "gdil"`, 전 병종 이동 불가 `Cost: 0`)와 `siteSprite['G'] = "granary"`, `burntSite['G'] = "burnt_granary"` 등록.
- `ver5/tools/mapgen/layouts/hero/map28v.txt`, `ver5/assets/scenario/hero/maps/map28v.json`, `ver5/assets/scenario/hero/stage28v.json`: `B28V` 완성 내 군량고를 4칸 나란히(`(10..13,3)` `iG-`, 이동 불가) 확장하고, 황충 방화 트리거 `Area 11`을 군량고 4동 근접 전 칸(앞쪽 `(10..13,4)` 4칸 + 우측 `(14,3)` 1칸 = `10..14, 3..4`)으로·군량고 4동 본체 화염 구역 `Area 102`를 `(10..13,3)`(`Area 11` 불씨 `e` 후 `Area 102` 화염 `F` 적용 → 진화 시 `burnt_granary` 4동)으로 연결 — `rule` AI `hard` 기준 **`+2 (Lv44, 4/5, 8.4턴)`** 목표 등급 **중** 달성, `internal/content` 테스트 및 인게임 `battlecanvas` 캡처 육안 검수 완료. 결과: `result/20261215/granary-tile-impl/summary.md`.

## 2026-12-15 `B28V(남양 보급고 급습)` 단일 완성 군량고 기습 & 조운 동쪽 양동 전면 재설계

- `.agents/skills/scenario-impl/SKILL.md`: 전투맵 제작 규칙에 곡선 도로(`l--`), 굽이치는 강변(`w--`/`s--`/`g-w`), 비정형 구릉(`u--`)·숲(`gt-`)·바위(`d-r`)·촌락(`gv-`)·성내 가옥(`iv-`) 등 자연 지형화 및 `battlecanvas` PNG 육안 검수 기준을 명시.
- `ver5/tools/mapgen/layouts/hero/map28v.txt`, `ver5/assets/scenario/hero/maps/map28v.json`: 기존 `36×28` 3창고 맵을 `28×24` 단일 완성 군량고 전장(완성 서문 안쪽 군량고 `lk-` 2동 + 남문 + 굽이치는 한수 나루·물웅덩이·선박 3척 + 곡선 도로 + 비정형 구릉·숲·바위·촌락)으로 전면 재제작 및 자연 지형화.
- `ver5/assets/scenario/hero/stage28v.json`: 4단계 순차 오프닝 컷신(배 앞 전원 집합 → 조운+오합지졸 근위병 NPC 3기 먼저 동쪽 양동 → 조홍 "번성 습격이다!" 남하 → 황충+`ally@area:1` 완성 서쪽 우회 및 발각), 황충의 완성 군량고 도달(`at:huangzhong:11`) 시 본체 4칸 통행 가능 불씨(`State: "e"`) 무조건 점화 + 측면 화염(`F`, 소프트락 0%), R4 경고 전용("절반쯤 왔다") / R7 선봉 기병 4기 / R10 조순 호표기 8기 분리, 황충·조운 배 앞 나루(`Area 1`) 복귀 승리 조건 구현 — `rule` AI `hard` 기준 **`+3 (Lv45, 4/5, 11.0턴)`** 목표 등급 **중** 달성.
- `ver5/internal/ai/subgoals.go`: `applyVictoryAreaPlan`이 `at:ally:<area>`뿐 아니라 `at:<unit>:<area>`(예: `at:huangzhong:11`) 특정 장수 지정 선행 구역과 `eventLeavesUnit` 기반 탈출 구역을 정확히 구분해 추적하도록 확장. 결과: `result/20261215/b28v-impl/report.md`.

## 2026-12-15 승리 조건 선행 `flag:` 점령 구역 추적(`applyVictoryAreaPlan`) 전 아군 AI 확대 적용

- `ver5/internal/ai/subgoals.go`: 승리 조건의 선행 `flag:` 점령 구역(`at:ally:<area>`) 및 `fled:<me>` 탈출 구역 추적 로직을 `applyVictoryAreaPlan`으로 분리해 `SubGoals=false`인 `deep`·`rule`·`rushdeep`에도 항상 적용되도록 수정하고, 소규모 편성(비필수 6인 미만)의 분산 각개격파를 막아 가까운 미점령 구역(`open[0]`)부터 합동 순차 점령하도록 개선.
- `ver5/internal/ai/eval.go`: 목표 구역으로 이동 중(`far > 0`) 비필수 유닛의 `capVal`을 `0.85 * x.W * w` 이하로 제한해 이동 도중 치사 범위 자살 돌격 방지. `B28V` Lv57 기준 `deep`·`campaigndeep` 모두 `0/5 → 2/5` 개선(전원 생존 14턴 승리 확인). 결과: `result/20261215/b28v-victory-area-ai-fix/report.md`.

## 2026-12-15 `ContextFeatures` 버그 수정·`deep` 스테이지별 재학습 및 `complete` → `campaign` 개명·재학습

- `ver5/internal/ai/context_weights.go`: `ContextFeatures`의 플레이어 유닛 판별 버그(`u.Faction == "player"` → `!u.AI`) 및 `DefeatTargets` 위협 감지·`o.Map == nil` 가드를 수정하고 `ContextHiddenDim`을 `24 → 12`(612파라미터)로 축소 — 기존에 목표 거리·아군 수·군주 위협·교전 거리 피처가 `0`으로 들어가던 문제 해소.
- `ver5/internal/ai/campaign_weights{,_test}.go`, `ver5/internal/autoplay/prep.go`, `ver5/cmd/_autoplay/main.go`, `ver5/cmd/_aideep/campaign.go`, `AGENTS.md`: `complete` / `completedeep`(`CompleteWeightNet`)을 `campaign` / `campaigndeep`(`CampaignWeightNet`, `-mode campaign`, `-campaign-net docs/tools-ai-campaign-deep-weights.json`)으로 전면 개명하고 구 `tools-ai-complete-deep-weights.json` 제거.
- `ver5/cmd/_aideep/{main.go,stage.go}`, `ver5/docs/{tools-ai-deep-weights.json,tools-ai-campaign-deep-weights.json}`: 단일 스테이지 승률 최적화용 `_aideep -mode stage`를 추가해 `deep` 재학습(`B09·B10·B16·B23·B28R·B30R·B32R·B36R` 1~3레벨 단축, 전체 평균 `+1.14`) 및 `campaigndeep` 재학습(OOD 10시드 37스테이지 완클 `10/10`, Trim8 재도전 `18.38 → 17.00 (-1.38)`, 최악 시드 `28 → 20`) 완료. 결과: `result/20261215/deep-fix-and-campaign-retrain/report.md`.

## 2026-12-15 최단 턴 속공 승리 학습 AI (`RushWeightNet` / `rushdeep`) 구현 및 학습

- `ver5/internal/ai/{weights.go,eval.go,context_weights.go}`: 전투 평가기에 하위 호환 속공 파라미터 6종(`VictoryTargetWeight`, `ClearTargetWeight`, `AggroScale`, `VictoryWalkPull`, `RoutWalkPull`, `VitalKeepBackScale`) 추가 — 보스 집중 타격·경로 차단 적 제거·지형 우회 최단 접근을 상황별로 조절하기 위함.
- `ver5/internal/ai/{rush_weights.go,rush_weights_test.go}`: 24차원 속공 상황 피처(`RushFeatures`)와 `24→8(Tanh)→24`(416파라미터) `RushWeightNet` 및 군주 생존 하한 가드레일(`SafeRushWeightsFromResiduals`) 구현·단위 테스트 추가.
- `ver5/internal/autoplay/prep.go`, `ver5/cmd/_autoplay/main.go`, `ver5/cmd/_aideep/{main.go,rush.go}`: `RulePlayer.RushNet`, `_autoplay -player rushdeep`(`-rush-net docs/tools-ai-rush-deep-weights.json`), `_aideep -mode rush` CEM 학습 파이프라인 추가 — `deep` 기준 레벨에서 10회 시도(실패 시 재시도 포함) 평균 클리어 턴 수를 최소화하도록 학습(전체 37스테이지 OOD 10회 시도 평균 턴 `DEEP 16.66 → RUSHDEEP 15.60`, `-1.06`턴/`+6.36%` 단축, 1트 승률 `78.1% → 79.5%`).
- `ver5/docs/{tools-ai-rush-deep-weights.json,tools-ai-rush-deep-weights.md}`: 학습된 `RushWeightNet` 가중치 및 설계·검증 문서 백업. 결과: `result/20261215/rush-deep-ai/report.md`.

## 2026-12-15 난이도 5단계 재편 및 비율 기반 확률 보정 개편

- `ver5/assets/data/game.json`, `ver5/internal/content/{content.go,validate.go}`: `극한 1·2`를 매우 어려움 + `SmartAI` 단일 **"극한"**(`extreme`)으로 통합(5단계: 쉬움·일반·어려움·매우 어려움·극한), 전 난이도 적 레벨 보정 `EnemyShift: 0.15` 통일, 아군 피격 보정 `TakenPct`를 `40/60/80/100/100`으로 조정, `HitBias`를 100% 대비 비율(`float64`, 쉬움 `2/3`·일반 `1/3`), `LuckBias`를 `string`(`"both"`/`"defense"`/`""`)으로 변경.
- `ver5/internal/core/combat.go`: `effectiveHit`을 비율 블렌드(아군 공 `raw*(1-r)+100*r`, 적 공 `raw*(1-r)`), 치사 치명타·연격 보정(`effectiveCrit`, `effectiveDouble`)을 0%/100% 확정 대신 평균값(아군 공 `(p+100)/2`, 적 공 `p/2`)으로 완화하고 `어려움`은 피격(`"defense"`)에만 적용.
- `ver5/internal/{content/officer_traits_data_test.go,core/difficulty_test.go,ai/enemy_eval_test.go,autoplay/b02_pacing_test.go}`: 5단계 난이도 및 비율/평균 확률 보정 테스트 갱신. 결과: `result/20261215/difficulty-bias-rebalance/report.md`.

## 2026-12-15 개편안(`data_reform`) 2·3단계 상시/자동 전환 시 1단계 중복 병법 숨김 처리

- `ver5/internal/content/content.go`, `ver5/internal/core/engine.go`, `ver5/internal/core/read_cache.go`: `Skill.RequiresExact` 필드를 추가하고 `Engine.skills`(비캐시·`readCache` 경로 모두)에서 `RequiresExact: true`인 스킬은 `HasTraitOrHigher` 대신 활성 특성(`TraitHighest` 적용 결과)에 정확히 일치할 때만 열리도록 수정 — 상위 단계로 상시/자동 전환된 1단계 병법의 중복 표시·MP 낭비·`저격` 사거리 이중 적용 방지.
- `ver5/assets/data_reform/skills.json`: 상시 패시브 또는 매 차례 자동 버프로 전환되는 12개 1단계 병법(`penetrate`, `cross_shot`, `deadly_prep`, `relentless_prep`, `counter`, `snipe`, `brace`, `spirit`, `aim`, `focus`, `ambition`, `swiftness_prep`)에 `"RequiresExact": true` 적용(상위 광역 책략을 추가 해금하는 `독려`·`혼란`·`각성` 등은 기존 유지).
- `ver5/internal/core/reform_test.go`: `TestReformSupersededStage1SkillsHidden` 회귀 테스트 추가 — 12개 스킬의 1단계 표시·2/3단계 숨김(학습·장비·장비 해제 포함, 캐시/비캐시 모두) 및 책략 계열 유지 검증. 결과: `result/20261215/hide-superseded-stage1-tactics/summary.md`.

## 2026-12-15 강화 단계 표시(특성·장비 핍)를 세로 누적 막대형으로 변경

- `ver5/internal/gui/trait_icon.go`: 가로 나열 방식이던 `drawStagePips`·`drawEquipPips`(자체 벡터 사각형 드로잉)를 공통 `drawVerticalPips`로 통합해 글씨 높이에 맞춘 **세로 스택(아래→위 누적)** 형태로 변경(2칸: 6×6 × 2 / 총 14px, 3칸: 6×4 × 3 / 총 16px, 가로 폭 6px). `reform` UI 데모 캡처 및 GUI 테스트 검증. 결과: `result/20261215/vertical-stage-pips/summary.md`.

## 2026-12-15 특성 설명 단계 전환 버튼 확대 및 장비 UI 특성 단계 상자(핍) 표시 추가

- `ver5/internal/gui/ui_kit.go`, `game.go`, `windows.go`: 특성 설명 카드(`traitCardStyled`)의 `1단`/`2단`/`3단` 전환 버튼을 36×22(11pt) → **54×32(14pt)**로 확대하고 마우스 호버뿐 아니라 클릭·터치 고정(`traitCardPreview`)도 지원하도록 개선. 특성 모달(`drawTraitModal`)의 `1단계`/`2단계`/`3단계` 버튼도 78×32(13pt) → **92×38(15pt)**로 확대.
- `ver5/internal/gui/officer_cards.go`, `officer_window.go`, `ui_kit.go`, `equipment_window.go`: 장수 창 장비 탭(`gearCard`, `officer_window.go`), 소형 칩(`smallChips`/`smallChipWFor`), 유닛 정보창·상점·획득 팝업 공용 장비 특성 칩(`chip`, `chipWindow`) 모두에서 `heldTraitEntry`/`TraitStage`/`TraitFamily`를 반영해 다단계 특성의 **단계 상자(핍)**와 단계별 테두리 색이 일관되게 표시되도록 수정.
- `ver5/internal/gui/reform_ui_test.go`, `uidemo_reform.go`: `TestTraitCardStageTabsAndEquipmentStagePips` 회귀 테스트 추가 및 `reform` UI 데모 캡처 검증. 결과: `result/20261215/trait-stage-ui-and-equip-pips/summary.md`.

## 2026-12-15 승리표 탈취(`plunder`) 보상 한글 이름 및 돈 아이콘 표시 수정

- `ver5/internal/content/explore.go`, `ver5/internal/core/engine.go`: 전투 중 탈취(`FxPlunder`)로 누적해 승리 시 정산하는 전리품 ID를 `content.Plunder` 상수로 정의해 사용 — 문자열 리터럴 `"plunder"` 중복 제거.
- `ver5/internal/gui/result_merit.go`, `ver5/internal/gui/acquire.go`, `ver5/internal/gui/result_merit_test.go`, `ver5/internal/gui/uidemo_victory.go`: 승리표 `spoils`에서 `content.Plunder`가 `plunder ×200`과 빈 아이콘으로 나오던 문제를 수정해 돈(`content.Money`) 바로 뒤에 정렬하고, 데이터에서 `FxPlunder` 특성 이름(`탈취 200`, 미정의 시 `"돈"` 폴백)을 조회해 동전 아이콘(`pieceIcon`)과 함께 표시되도록 변경. `TestSpoilLabelAndOrder` 단위 테스트 및 `victory` UI 데모(`frame-0410.png`) 캡처 검증. 결과: `result/20261215/victory-plunder-display/summary.md`.

## 2026-12-14 길게 누르기 4배속(최대 16배) 변경 및 HUD 좌상단 버그 리포팅 클라우드 업로드 구현

- `ver5/internal/gui/view.go`, `hud_corner.go`, `game.go`, `scene_skip_test.go`: 이벤트 화면 길게 누르기 배속을 고정 16배속(`holdFastRate`)에서 **현재 배속 × 4 (최대 16배속)**(`holdFastSpeed`: ×1→×4, ×2→×8, ×4→×16, ×8→×16)으로 변경하고 `TestSceneNoSkip` 회귀 테스트 갱신 — 저배속 재생 중 급격한 속도 점프 완화.
- `ver5/internal/storage/storage.go`: 로컬 슬롯을 건드리지 않고 현재 `core.State`·`core.History`를 표준 `.json.gz` 세이브 포맷으로 메모리 직렬화하는 `MarshalSaveGzip` 헬퍼 분리.
- `ver5/internal/cloudsave/bugreport.go`, `bugreport_test.go`: 증상 텍스트·메타데이터·gzip 세이브 스냅샷을 `POST /v1/bug-reports`로 multipart 업로드하는 `SubmitBugReport` 구현 (비로그인 전송 지원, 로그인 시 Bearer 토큰 및 `account_id` 첨부).
- `ver5/internal/gui/bug_report.go`, `hud_corner.go`, `windows.go`, `game.go`, `boot_metrics.go`, `uidemo_portraitsheets.go`: 좌상단 `leftPanel` 오른쪽에 `버그 제보` 버튼 추가 및 `bug_report` 모달(안내 문구, PC 한글 IME `textEntry` + 안드로이드 네이티브 `RequestAndroidTextInput`, `확인`/`취소`, 비동기 전송 후 토스트/오류 팝업) 구현.
- Cloudflare Worker(`srpg-cloudsave`) & D1(`srpg-cloud-saves`): `bug_reports` 테이블 생성 및 `POST/GET /v1/bug-reports`, `GET /v1/bug-reports/:id/save` 엔드포인트 배포. 결과: `result/20261214/holdfast-4x-bug-report/summary.md`.

## 2026-12-14 찔러공격 3단계 개편 · 장팔사모 2단→3단 강화 및 2장 대장간 강화 예고 대사 추가

- `ver5/assets/data_reform/{traits,skills,rules}.json`, `ver5/internal/content/vocab.go`: 찔러공격(`pierce`)을 3단계로 개편 — 1단(`pierce`, 준비병법 MP 24, `prep_pierce` 35%), 2단(`pierce_2`, 상시 35%), 3단(`pierce_3`, Cost 1000, 상시 60%) 및 개편안 `SideShareMax: 0.6` 설정으로 3단 60% 피해가 0.5 상한에 잘리지 않도록 조정.
- `ver5/assets/data_reform/equipment.json`: `serpent_spear`(장팔사모)에 `pierce_2`(2단 상시 35%) + `UpgradeTo: "serpent_spear_2"`, `UpgradeCost: 5000`을 추가하고 `serpent_spear_2`(장팔사모·강, `pierce_3` 3단 상시 60%) 신설 — 관우의 `청룡언월도 → 청룡언월도·강`(5,000전)과 대장간 강화 일관성 확보.
- `ver5/assets/scenario/hero/story02.json`, `ver5/assets/scenes/ch02.json`: 2장 탁현 대장간(`c02-e-smith`)에 대장장이가 추후 무기 강화를 예고하는 대사(`c02-k7b`) 추가.
- `ver5/internal/core/reform_test.go`: `serpent_spear` 강화 목록 검증 및 `TestReformPierce3TiersAndSerpentSpear`(1단 35% 준비병법 / 2단 장팔사모 35% 상시 / 3단 장팔사모·강 60% 상시) 회귀 테스트 추가. 결과: `result/20261214/pierce-3tier-serpent-spear/report.md`.

## 2026-12-14 개편안(`data_reform`) 병종 `Plan`·`Pool` 및 장수 특성 불일치 버그 전수 수정

- `ver5/assets/data_reform/classes.json`: 11개 병종의 `Plan`/`Pool` 구버전 잔재 및 단계·중복 버그 수정 — `chariot`(전차대: `Lv30 vital_strike`→`charge`, `Lv60 pierce`→`trample`, `Lv40 mobile_tactics` 1·2단 중복을 `Lv40/55`로 분리), `royal_guard`(친위대: Pool에 없는 `Lv50 charge_aim` 1~3단 중복→`armor_pierce`), `repeating_crossbow`(연노병: `Lv30 evade_up`→`range_power`), `catapult`(발석거: `Lv30 evade_up`→`stone_mark`, `Lv50 range_shot` 1·2단 중복→`Lv40/50`), `dudu`(도독: Pool에 없는 `Lv30 scheme_support` 제거), `fist_saint`(권성: 구버전 잔재 `Lv60 scheme_support`→`diamond`), `outlaw`(의적: `Lv60 vital_strike`→`crit_boost`), `staff_officer`(책사: 3차 전용 `Lv22 focus`→`scheme_support`), `clerk`(종사: `MinClassTier: 2` 위반 `Lv21 relief_support_2` 제거), `sorcerer`(방술사: `Lv1 fire` Plan 및 장량 `tenacity`와 맞도록 `Pool`에 `fire` 추가), `marine`(수군: `Lv20 evade_up` 1~3단 및 `Lv50 counter_art` 1~2단 중복을 `Lv20/35`, `Lv45/50`으로 분리).
- `ver5/assets/data_reform/characters_story.json`: `zhuran`(주연, 도독 `dudu`)의 근접 병종 불가 특성 `sure_shot`(백발백중, `Needs: ["ranged"]`)을 도독 기본 화계와 어울리는 `firecraft`(화공)으로 교체 — 발동 불가능한 데드 특성 제거.
- `ver5/internal/content/reform_audit_test.go`: `TestOfficerTraitsDataReformPlanAndNeeds` 추가 — `make test-design`에서 `data_reform` 전 병종 `Plan`의 계통 `Pool` 소속·`MinClassTier`·물리 `Needs`·동일 레벨 그룹 중복 및 전 장수 `Traits`/`Learn`의 물리 `Needs` 위반을 자동 검출. 결과: `result/20261214/reform-class-officer-bugfix/report.md`.

## 2026-12-14 `gob` 0값 포인터(`TerrainRule.Cost = &0`, `Step.Bound = &false`) 손실 버그 수정

- `ver5/tools/android_install.sh`: `adb install -r`에 `--no-incremental` 옵션 추가 — 무선 ADB에서 Incremental Install이 APK 전체를 전송하지 않고 스트리밍 설치하다 연결이 끊기면 앱이 삭제되던 문제 방지.
- `ver5/internal/content/gob.go`, `ver5/internal/content/gob_test.go`: Go `encoding/gob`이 0을 가리키는 포인터(`*int(0)`, `*float64(0)`)를 인코딩 시 생략해 디코딩 후 `nil`로 복원하던 문제로, 안드로이드 `assets.dat` 빌드에서 울타리(`z`)·화염(`F`)·장애물(`x`)·봉화대(`B`)·파괴된 다리(`wbx`)의 `Cost: 0`이 `nil`이 되어 통과 가능해지던 버그를 `TerrainRule`/`Structure`/`State`의 `GobEncode`/`GobDecode`로 수정하고, `TestGobRoundTripAndSpeed`에 전 이동군 통행불가 타일 검증 및 `reform` 왕복 검증 추가(디코드 9.5ms 유지).
- `ver5/internal/scenes/gob.go`, `ver5/internal/scenes/gob_test.go`: 동일 원인으로 `Step.Bound = &false`(포박 해제)가 `nil`로 사라지지 않도록 `Book.EncodeGob`/`DecodeGob`에서 `Unties` 인덱스를 보존하고 `TestStepBoundFalseSurvivesGob` 회귀 테스트 추가.

## 2026-12-14 영천전투(`B02`) 남북 황건 진영 보강 및 4턴 유지 회귀 테스트 추가

- `ver5/assets/scenario/hero/stage02.json`: 북쪽(`eastcamp`) 황건적 6기 및 남쪽(`westcamp`) 황건적 8기 추가, 장보·장량 `Rank: "officer"`, 북문 앞 2기·남쪽 전열 6기 `Rank: "recruit"` 조정 — 조조·황보숭·손견·주준 등 동맹군이 2~3턴에 북·남 진영을 조기 정리하고 파재를 가로채는 현상을 방지해 3턴 파재 동쪽 진군 및 유비군 교전 흐름을 복원.
- `ver5/internal/autoplay/b02_pacing_test.go`: `TestB02NorthSouthCampsHoldUntilRound4` 추가 — 강화안 기준 전 6개 난이도(`casual`~`extreme2`)에서 4턴 시작 시점까지 북·남 황건 진영이 전멸하지 않고, 파재·황보숭이 생존하며 파재가 동쪽으로 진출하는지 회귀 검증.

## 2026-12-14 가상 42v 영천 · 장사의 밤, 다시 (`B42V`) 58기 균형 복구 및 3T/4T/5T 최종 영상 갱신

- `ver5/assets/scenario/hero/stage42v.json`: 이통 8기 증원분을 상쇄하기 위해 `east-fire`·`east-army`·`south-army`·`caocao-hq`에서 일반병 각 1기씩 감축해 총 적 규모 58기(명장 18 + 일반병 40) 유지.

## 2026-12-14 가상 42v 영천 · 장사의 밤, 다시 (`B42V`) 이통 보병 8기 강화, 제갈량 최남단 이동 및 3T/4T/5T 고정 턴 개편

- `ver5/assets/data/characters_story.json`: 이통(`litong`) 병종을 `royal_guard`→`guards`(근위병/보병), 무기를 `iron_spear`→`iron_sword`로 변경.
- `ver5/assets/scenario/hero/stage42v.json`: (1) 개전 이통 부대를 보병 위주 8기(`이통 + 근위병 5 + 연노병 2`, 총 적 62기)로 강화, (2) 제갈량·방통·서서 본군을 2T 하후돈·장합 직후인 **3턴 아군 시작(`turn3-zhugeliang`)**에 **최남단(`y=49..51`)**으로 이동, (3) 유비 조기 남하로 제갈량·조조·문빙 위치가 꼬이던 위치 트리거를 제거하고 **4턴 적 시작(`turn4-caocao-caoren`)**에 남동 숲 화공 + 조인·조조 대군 남쪽 등장(`y=44..49`) → **5턴 아군 시작(`turn5-border-reinforcements`)**에 문빙·이엄·맹달·오의가 나란히 최남단(`y=50..51`) 조조 후위에서 등장하도록 고정 턴 전개로 정비.

## 2026-12-14 가상 42v 영천 · 장사의 밤, 다시 (`B42V`) 일반 권성·전차대·의적 레벨 하향 (`hard` Lv58)

- `ver5/assets/scenario/hero/stage42v.json`: 일반병 권성 3·전차대 2·의적 2(총 7기)를 `Rank: "rabble", Shift: -0.08`(`hard` Lv58, Lv60 최종 특성 미해금)로 낮춰 특수 근접병 폭딜 완화.

## 2026-12-14 가상 42v 영천 · 장사의 밤, 다시 (`B42V`) 일반 근접병 비율 조정(근위병 13 · 권성 3 · 전차대 2 · 의적 2)

- `ver5/assets/scenario/hero/stage42v.json`: 일반 근접병 20기 풀을 `근위병 70 : 권성 20 : 전차대 10 : 의적 10` 비율(최대잔여법 배분: 근위병 13 · 권성 3 · 전차대 2 · 의적 2)로 전 웨이브에 고르게 배치.

## 2026-12-14 가상 42v 영천 · 장사의 밤, 다시 (`B42V`) 적 일반병 축소(총 58기: 명장 18 + 일반병 40)

- `ver5/assets/scenario/hero/stage42v.json`: 위군 명장 18인(조조·가후·유엽 포함) 전원 유지하며 웨이브별 일반병 16기를 균등 축소해 총 적 규모를 74기 → **58기**(`east-fire` 9 · `north-gate` 4 · `litong-grp` 4 · `east-army` 10 · `west-army` 7 · `south-army` 11 · `caocao-hq` 13)로 조정.

## 2026-12-14 가상 42v 영천 · 장사의 밤, 다시 (`B42V`) 조조 본대에 가후·유엽 합류

- `ver5/assets/scenario/hero/stage42v.json`: `south-caoren-ambush`의 조조 본대(`caocao-hq`) 일반병 2기(`(14,48)`, `(16,48)`)를 219년 생존 위나라 책사진 **가후(`jiaxu`, 종횡가)**와 **유엽(`liuye`, 발석거)**으로 교체 배치(`Rank: "recruit"`, 총 74기 유지).

## 2026-12-14 가상 42v 영천 · 장사의 밤, 다시 (`B42V`) 원거리·책사·발석거 일반병 16기를 근접 병종으로 교체

- `ver5/assets/scenario/hero/stage42v.json`: 일반병 연노병(11→5)·궁기병(6→3)·군사(5→2)를 절반으로 줄이고 발석거(4→0)를 전원 제거한 16기 자리를 근위병 8기(50%)·전차대 4기(25%)·의적 2기(12.5%)·권성 2기(12.5%)로 교체(총 74기 유지).

## 2026-12-14 가상 42v 영천 · 장사의 밤, 다시 (`B42V`) 2페이즈 승리 조건 `조조 격파` 전환

- `ver5/assets/scenario/hero/stage42v.json`: `south-caoren-ambush`의 `Kind: "goals"` 승리 조건을 `적 전멸`(`!alive:enemy>=1`)에서 **`조조 격파`(`defeated:caocao`)**로 변경 — 조조·유비 상호 저격 대사 및 남쪽 후위 원군 협공 구도와 일치.

## 2026-12-14 가상 42v 영천 · 장사의 밤, 다시 (`B42V`) 개전 강행군 디버프 제거

- `ver5/assets/scenario/hero/stage42v.json`: `open` 이벤트에서 유비 선봉대(`ally@area:2`) 강행군 공·방 −20% 5턴 디버프 제거 — 초반 46기 압박과 후반 조조 본대 격돌 시 아군 과소모 완화.

## 2026-12-14 가상 42v 영천 · 장사의 밤, 다시 (`B42V`) 남쪽 조인·조조 합동 출현·전원 즉시 공세·장합 2턴·유비 단독 생존 개편

- `ver5/assets/scenario/hero/stage42v.json`: (1) `Defeat`를 `유비 퇴각`(`defeated:liubei`) 단독으로 변경하고 보조목표 `b42v-brothers-alive` 제거, (2) `turn4-caocao`·`caocao-advance` 제거 및 유비 남하(`at:liubei:14`) 시 남쪽 길목에 조인·서황·만총(전위 `y=43..45`)과 조조·허저·조순·하후상(후위 `y=46..48`)이 함께 등장해 전원 대기 없이 즉시 `assault` 돌격(조조·유비 상호 저격 대사 추가), (3) 국경 원군(`border-reinforcements`)을 남하 `+1턴`으로 앞당김, (4) `zhanghe`·`guohuai`를 **2턴 적 시작(`turn2-zhanghe`)**으로 당겨 유비 쪽으로 먼저 이동한 뒤 3턴 장비·마초·마대·법정이 측후방을 치는 구도로 조정.

## 2026-12-14 `uidemo_autoplay.go` 턴 단위 `PlayAI` 동시 이동 및 카메라 추적 적용

- `ver5/internal/gui/uidemo_autoplay.go`: 기존 1커맨드씩 `g.replayOne()`으로 재생하던 방식을 실제 게임의 `ResolvePhase()`와 동일하게 턴(페이즈) 단위로 액션을 묶어 `replay.Link(actions)` + `g.player.PlayAI(before, actions, final)`로 재생하도록 개선 — `autoplay` 리플레이 영상에서도 동맹군·적군·아군 카메라 자동 스크롤 추적과 비스킬 유닛 동시 이동이 정상 동작하도록 수정.

## 2026-12-14 가상 42v 영천 · 장사의 밤, 다시 (`B42V`) 동쪽 하후돈→조조 / 남쪽 조인·서황·만총 재배치 및 서쪽 NPC 제거

- `ver5/assets/scenario/hero/stage42v.json`: 지리·스토리 정합성 및 조조 조기 패퇴 방지를 위해 웨이브 전면 재배치 — (1) 2T 동쪽(울타리–남동 숲 사이)에 하후돈·장료·악진·이전(14기, `assault`), (2) 3T 북서쪽 장비·마초·마대·법정 4인(`Reserve`에 `madai` 추가) 합류 시 서량 NPC 4기 제거(서쪽 장합·곽회 10기 대비 긴장감 강화), (3) 4T 동쪽 후방에 조조·허저·조순·하후상(14기, `hold` 대기), (4) 유비 남하(`at:liubei:14`, `y≥30`) 시 남동 숲 화공(99T) + 남쪽 길목 조인·서황·만총(14기, `assault`) 차단 + 승리 `적 전멸` 전환, (5) 남하 +3T 아군 국경 원군(문빙·이엄·맹달·오의·장임·왕평) 도착 직후 적 턴에 동쪽 조조 본대 14기 전원 `assault` 총공격.

## 2026-12-14 가상 42v 영천 · 장사의 밤, 다시 (`B42V`) 조조 본대 즉시 진격·조조 단독 2턴 후 출진 분리

- `ver5/assets/scenario/hero/stage42v.json`: `south-caocao-ambush`에서 허저·조순·하후상 및 친위병 13기(`caocao-hq`)는 등장 즉시 `assault`로 먼저 진격하고, 조조 본인(`caocao-lord`)만 2턴 `hold` 대기 후 `caocao-advance`에서 `assault`로 합류하도록 분리.

## 2026-12-14 가상 42v 영천 · 장사의 밤, 다시 (`B42V`) 관우·관평 `Groups` 분할 출진 전환 및 국경 원군 `+4`턴 지연

- `ver5/assets/scenario/hero/stage42v.json`: `guanyu`·`guanping`을 `Reserve`+개전 `join`에서 엔진 표준 분할 출진(`Groups`: `장사성 수비(Area 1: y=14..18)` 2칸 + `유비 선봉대(Area 2: y=19..22)` 10칸, `Max: 12`, `Required: ["liubei", "guanyu", "guanping"]`, `Recommend` 지정)으로 전환해 개전 시 관우·관평 팝인 현상 해소; `border-reinforcements` 출현 시점을 `since:south-caocao-ambush>=1` → `>=4`(조조 친정 `+2`턴 이후 2턴 교전 뒤 후위 급습)로 늦추고 `caocao-advance` 대사를 순서에 맞게 정리.

## 2026-12-14 가상 42v 영천 · 장사의 밤, 다시 (`B42V`) 화계 턴 99·이통 축소·성내 NPC 제거·남동 숲 축소 및 하후돈 진입로 변경

- `ver5/tools/mapgen/layouts/hero/map42v.txt`, `ver5/assets/scenario/hero/maps/map42v.json`: 남동쪽 숲의 동쪽 폭을 울타리선(`x=23`)에 맞춰 `x=18..23, y=34..42`로 축소하고, 남쪽 울타리(`y=25`)와 남동쪽 숲(`y=34`) 사이의 동쪽 진입로(`x=24..28, y=27..32`) 잡목을 정리.
- `ver5/assets/scenario/hero/stage42v.json`: 성내 AI 수비 NPC 4기(`Party`) 제거, 이통 복병을 8기→4기(`이통 + 근위병 2 + 궁기병 1`)로 줄여 남쪽 유인 인상을 강화, 울타리·불씨대·남동 숲 화계(`Area 10~13`) `Turns`를 `0`→`99`로 상향(`weatherSpreadFire`에서 `Turns<=0`일 때 확산 불씨가 3턴으로 꺼지던 문제 해소), 4턴 하후돈·장료·악진·이전 원군 출현 위치를 울타리와 남동쪽 숲 사이(`x=25..28, y=27..31`)로 이동.

## 2026-12-14 가상 42v 영천 · 장사의 밤, 다시 (`B42V`) 옥새 설명 및 임의 조정 5건 원복

- `ver5/assets/data/equipment.json`, `ver5/assets/data_reform/equipment.json`: `imperial_seal`(`옥새`) 설명에서 제거된 `regen` 잔재 문구 삭제(`"매 차례 인접 아군의 공격·방어·사기를 20% 강화한다."`).
- `ver5/assets/scenario/hero/stage42v.json`: 임의로 변경했던 5건 전부 원복 — (1) 관우·관평·장사성 수비대 개전 방어·사기 버프 제거, (2) 유비 선봉대 강행군 디버프 공·방 −20% 5턴 복구, (3) 조조 등장 시 `Kind: "goals"`의 패배 조건 덮어쓰기 제거(전 구간 `유비 또는 관우 퇴각` 유지), (4) 조비·사마의(`east-fire`) 개전 즉시 `assault` 복구, (5) 적 규모 78기(`east-fire` 12·`north-gate` 6·`litong-grp` 8·`south-army` 14·`west-army` 10·`east-army` 14·`caocao-hq` 14) 복구.

## 2026-12-14 가상 42v 영천 · 장사의 밤, 다시 (`B42V`) `hard` 밸런스 레벨 `+15`(Lv78) 캘리브레이션

- `ver5/assets/data/traits.json`, `ver5/assets/data_reform/traits.json`: `옥새` 특성 `천명`(`heaven_mandate`)에서 2배 병력(`제황갑`)+100% 회심 반격(`헌원검`)과 겹쳐 40턴 교착을 유발하던 매 턴 자동 회복(`regen`)을 제거하고 순수 인접 아군 공·방·사기 +20% 오라로 정리.
- `ver5/assets/scenario/hero/stage42v.json`: 초반 돌파 목표를 유비 기준(`at:liubei:15`)·남하 트리거(`Area 14`)를 `y≥30`으로 정비, 조비·사마의(`east-fire`)가 동쪽 울타리 화공 직후 불길로 뛰어들지 않고 4턴 하후돈 도착 시 합류하도록 변경, 2페이즈 조조 등장 시 `Kind: "goals"`로 승리=`적 전멸`·패배=`유비 퇴각` 동적 전환(관우·장비 생존은 보조목표 유지), `TurnLimit: 50`, 위군 명장 19인 전원 유지하며 적 58기 및 순수 `Rank` 조정(조조·사마의·허저 `officer` Lv80, 5주장 `troop` Lv74, 부장 `recruit` Lv69, 일반병 `rabble` Lv64) — `hard · virtual · deep` 캘리브레이션 **`+15` (Lv78, 4/5승, 평균 36.4턴)** 달성 및 39턴 클리어 MP4·전투맵 캡처 갱신(`result/20261214/42v-impl/report.md`).

## 2026-12-14 가상 42v 영천 · 장사의 밤, 다시 (`B42V`) 동쪽 6칸 축소(`30×52`), 초반 돌파 승리 조건 동적 전환 및 `round>=7` 제거

- `ver5/tools/mapgen/layouts/hero/map42v.txt`, `ver5/assets/scenario/hero/maps/map42v.json`: 동쪽 여백 6칸을 잘라 `36×52` → `30×52`로 압축하고 동남쪽 숲(`Area 13`)을 `x=20..27`(폭 8칸)으로 조밀하게 정리 — 과도하게 넓어 보이던 동쪽·동남쪽 숲 공간 해소.
- `ver5/assets/scenario/hero/stage42v.json`: 초반 승리 조건을 `유비·관우가 남쪽 끝으로 돌파한다`(`at:liubei:15, at:guanyu:15`, `Area 15: y=48..51`)로 설정해 AI와 플레이어 모두 남하 목표를 명확히 인지하도록 개선, `south-caocao-ambush`의 임시 백업 조건 `round>=7`을 제거하고 순수 위치 조건(`any:[at:liubei:14, at:guanyu:14]`) + `"Kind": "goals"`로 조조 등장 시점에 `적 전멸`(`!alive:enemy>=1`)으로 동적 전환, 4턴 하후돈 증원 좌표를 `x=26..29`로 조정.

## 2026-12-14 가상 42v 영천 · 장사의 밤, 다시 (`B42V`) 개전 화공·이통 복병 통합 및 북문 수비병 추가

- `ver5/assets/scenario/hero/stage42v.json`: 기존 1턴 적턴 이벤트(`turn1-fire-litong`)의 조비·사마의 동·북 울타리 영구 화공과 남쪽 후방 이통 복병 등장을 개전 이벤트(`open`, 1턴 아군 턴 시작)로 통합해 전투 시작 즉시 화공·복병이 발동하도록 변경하고, 북쪽 울타리 북문 바깥(`(15..17, 6..7)`)에 북문 수비병 6기(`north-gate`: 근위병 2·중기병 2·연노병 2, `Facing: "SW"`, `Policy: "assault"`)를 추가해 북쪽 공백 해소.

## 2026-12-14 유비 경보병 남서 전투 조형

- `tools/doteditor/heroes/liubei/grid/*/SW-*.txt`, `tools/doteditor/units/liubei.yaml`: 경보병 유비의 남서 6동작 24장에 비전투의 작은 금관·상투·눈 간격과 턱수염 윤곽을 맞추고 어깨부터 소매와 손까지 다시 그림 — B를 대기, A를 보행, C를 막기 준비, D를 피격 회복과 탈진에 활용하고 공격에서도 표정과 팔의 연결을 유지.
- `assets/sprites/liubei.spr`, `internal/sprite/testdata/units/liubei.png`: 남서 조형을 빌드하고 비교용 시트를 갱신 — 나머지 168칸과 공격 궤적, 재생 시간, 대기 발 위치를 보존. 네 가지 대기 교체본과 전장 비교는 `result/20261214/liubei-light-infantry-sw/index.html`에 보관.

## 2026-12-14 마초 친위대 기반 전용 기마 조형(`machao`) 신규 제작 및 경기병·중기병·친위대 전체 적용

- `ver5/tools/doteditor/tools/mounted_kits/heroes.py`, `ver5/tools/doteditor/units/machao.yaml`, `ver5/assets/sprites/machao.spr`, `ver5/internal/sprite/testdata/units/machao.png`: 마초 전신 일러스트(`fullbody/machao.png`)를 반영해 친위대(`royal_guard`) 기반의 은빛 사자갑·사자투구+순백 깃털 술·흩날리는 흑발·진홍 테두리 흰 망토·진홍 허리띠/안장·백마·은창 8방향 조형 `machao`를 제작·빌드하고 골든/팔레트 테스트 통과
- `ver5/assets/{data,data_reform}/characters_story.json`: 마초 `Look.Sprite = "machao"` 및 `Look.Sprites`의 `light_cavalry`·`heavy_cavalry`·`royal_guard` 전부에 `machao` 적용 — 8방향×6동작 애니메이션 MP4(`result/20261214/machao-sprite/machao_animations.mp4`) 생성 및 Google Drive 업로드 완료

## 2026-12-14 연의 35r 정군산 전개 정합성 정리 (연대기·씬 Cast·전후 대사·스토리 문서)

- `ver5/assets/scenario/hero/chronicle.json`: `c35r-start` 요약의 예전 잔재 `"법정의 깃발 작전"` → `"법정의 화공과 정군산 고지 포격 작전"`으로 수정
- `ver5/assets/scenes/ch35r.json`: `c35r-camp-scene`·`c35r-open` `Cast`에 조운(`At: [10.5, 12], Face: "NE"`) 추가 — 유비가 자룡에게 화공을 지시하는 대사와 화면 출연 인물 일치
- `ver5/assets/scenario/hero/story35r.json`: 전후 대사(`c35r-z01`~`z03`)를 일기토 성립 여부에 의존하지 않는 중립 표현으로 정리
- `ver5/docs/story/{fullstory.md,story-branches-outline.md}`: 연의 정군산 항목의 예전 `"서황 원군"` 기재를 실제 구현된 남풍 화공·정군산 고지발석병·하후연 전사 시 북동 퇴각·장합 추격·왕평 합류 전개로 갱신

## 2026-12-14 황충 일기토용 경기병 조형(`huangzhong_light_cavalry`) 신규 제작 및 연결

- `ver5/tools/doteditor/tools/mounted_kits/story_cast.py`, `ver5/tools/doteditor/units/huangzhong_light_cavalry.yaml`, `ver5/assets/sprites/huangzhong_light_cavalry.spr`, `ver5/internal/sprite/testdata/units/huangzhong_light_cavalry.png`: 기존 황충 기마 조형(`huangzhong_horse_archer`·`huangzhong_horse_crossbow`)의 백발·긴 흰 수염·강철 어깨갑·붉은 띠·갈색 군마에 기마 대도 휘두르기(`HE.swordsman`)를 결합한 8방향 경기병 조형 `huangzhong_light_cavalry`를 추가·빌드하고 골든 테스트(`go test ./internal/sprite/...`) 통과
- `ver5/assets/{data,data_reform}/characters_story.json`, `ver5/assets/scenario/hero/{stage29r,stage34v,stage35r}.json`: 황충 `Look.Sprites["light_cavalry"] = "huangzhong_light_cavalry"` 등록 및 `B29R`(관우–황충)·`B34V`·`B35R` 일기토 `Melee.huangzhong`을 `light_cavalry`로 통일(`B28V` 포함 황충 일기토 4건 전부 전용 경기병 조형 적용, `result/20261214/huangzhong-light-cavalry/report.md`)

## 2026-12-14 연의 35r 정군산 전투(`B35R`) 남풍·울타리 타깃 화시·플레이어블 컷신 이동 수정·맵 지형 보강·적 레벨 정상화

- `ver5/internal/core/battle_events.go`, `ver5/internal/core/types.go`, `ver5/internal/content/battle_events.go`, `ver5/internal/gui/cutscene.go`: (1) `playCutscene`에서 `moveTogether`가 유닛 좌표를 먼저 변경한 뒤 `e.matching(st.Unit)`을 호출해 `player@area:N` 플레이어블 무리의 컷신 이동 애니메이션이 누락되던 버그 수정(`preMatched` 스냅샷 선행); (2) 컷신 `strike` 스텝에 좌표 타깃 `To: {X, Y}` 지원 추가 — 연노병이 장합 본인이 아닌 남쪽 울타리 타일에 직접 화시를 쏘도록 하기 위함
- `.agents/skills/scenario-impl/SKILL.md`, `.claude/skills/battle-map/SKILL.md`: 전투맵 `Armies[].Name`은 반드시 직전 시나리오들의 군 이름 작법(`유비군`, `익주군`, `조조군` 등)을 읽고 따르도록 규칙 추가
- `ver5/tools/mapgen/layouts/hero/map35r.txt`, `ver5/assets/scenario/hero/maps/map35r.json`, `ver5/assets/scenario/hero/{stage35r,story35r,explore35r_camp,chronicle}.json`: `WindDir: "S"`(남풍, 좌하단→우상단·북쪽 연소) 명시, 동맹군명 `익주군 지원대`→`익주군`, 연노병 `strike` 타깃을 울타리 `(8,18)`·`(12,18)`로 지정하고 남쪽 진입로 `(10,18)`을 제외한 울타리 구역(`Area 31~34`)에만 착화, 곡선 도로·황무지·숲·남쪽 산 침범과 소나무가 어우러진 대형 정군산으로 맵 보강, 과도하던 적 `Shift(+0.12/+0.14)` 제거 및 표준 순수 `Rank` 레벨 정상화 — `rule` AI `hard · romance` 캘리브레이션 **`+4`(Lv56, 4/5승, 평균 8.8턴)** 달성 및 Lv56 8라운드 클리어 MP4(18,244프레임) Google Drive 업데이트 완료(`result/20261214/35r-dingjun-impl/report.md`)

## 2026-12-14 최상위 난이도 "극한 1·2"(`extreme1`, `extreme2`) 추가 및 정책 보존형 적 전술 AI(`EXTREME-BASE`) 적용

- `ver5/assets/data/game.json`, `ver5/internal/content/content.go`, `ver5/internal/core/api.go`, `ver5/internal/gui/windows.go`, `ver5/internal/content/officer_traits_data_test.go`: `Difficulty`에 `SmartAI` 필드를 추가하고 **극한 1**(`extreme1`: 어려움 기준 `EnemyShift: 0`, `LuckBias: true` + `SmartAI: true`)과 **극한 2**(`extreme2`: 매우 어려움 기준 `EnemyShift: 0.15`, `LuckBias: false` + `SmartAI: true`) 신설, 6단계 난이도 선택창 높이(`difficultyRowH: 78`, `w: 680`) 조정 및 `Engine.Difficulty()` 공개.
- `ver5/internal/ai/{enemy_weights.go,enemy_eval.go,enemy_eval_test.go,enemy_deep_weights.json,ai.go}`: 스테이지 정책(`hold`·`react`·`flee`·`run`·`march`·`DuelFirst`·`UseItems`)을 100% 유지하면서 점사·킬각·주군/힐러 저격·보스 보호·진형·원거리 카이팅·거점 침투를 평가하는 20가중치 `EnemyEval`과 순수 Go `EnemyWeightNet` 구현 — OOD 벤치마크 최고점인 `EXTREME-BASE`(`DefaultEnemyWeights()`)를 기본 내장(`{}`), 데스크톱·안드로이드 공통 무의존 초고속 동작.
- `ver5/cmd/_aideep/{enemy.go,main.go}`, `ver5/docs/tools-ai-enemy-deep-weights.{json,md}`: `deep` 아군 AI를 상대로 적 승리·빠른 턴·아군 레벨 상승 승리에 가산점을 주는 `-mode enemy` Disjoint CEM 학습기 구현 및 1차/2차 학습 수행 — OOD 96전(`+0/+2/+4`) 기준 `GREEDY (hard)` 85.98(적 승률 43.8%, 10.2턴) → `EXTREME-BASE` **103.60(52.1%, 8.1턴)** / `EXTREME-DEEP` 100.82(51.0%, 8.4턴). 결과 및 중간 점수 기록: `result/20261214/extreme-difficulty-enemy-ai/report.md`.

## 2026-12-14 여남 전투(`B21`) 도로 황무지(`d`) → 평지(`l`) 수정

- `ver5/assets/scenario/hero/maps/map21.json`, `ver5/tools/mapgen/layouts/hero/map21.txt`, `ver5/tools/mapgen/layouts/hero/map21gen.py`: 여남성 남문 아래 본길 상단 18칸(`(10,16..27)`, `(10,30..35)`)이 황무지(`d`, 기병 이동력 소모 2)로 찍혀 하단(`y=36..48`, 평지 `l`)과 어긋나던 것을 평지(`l`, 이동력 소모 1)로 통일 — `deep` AI (`hard` · `romance`) 전후 측정 결과 `B21` `+10`→`+11`(Lv42, 4/5, 12.4r). 결과: `result/20261214/road-wasteland-fix/report.md`.

## 2026-12-14 가상 42v 영천 · 장사의 밤, 다시 (`B42V`, 최종전 + 엔딩) 구현

- `ver5/assets/data/characters_story.json`: 신규 적장 `litong`(이통), `caozhen`(조진) 등록(`royal_guard`, 고유 팔레트) — 42v 완성 복병 및 서안 추격 증원 구성을 위함.
- `ver5/assets/scenario/hero/{story40v,explore40v_xiangyang,stage40v}.json`, `ver5/assets/scenes/ch40v.json`: 완 구원 기병 선발대를 관우·관평으로 일원화해 황충·위연이 본군에 남도록 정리 — 42v 필수/이벤트 7인 편성과 정합성 일치.
- `ver5/assets/data/{traits,equipment}.json`, `ver5/assets/data_reform/{traits,equipment}.json`: 최종 보스 조조 전용 3신기 `헌원검`(`xuanyuan_sword`, 타격·책략 100% 회심 `resolve_strike`), `제황갑`(`jehwang_armor`, 3000급 `제황` `imperial_hp` 최대 병력 2배), `옥새`(`imperial_seal`, 3000급 `천명` `heaven_mandate`) 추가.
- `ver5/tools/mapgen/layouts/hero/map42v.txt`, `ver5/assets/scenario/hero/maps/map42v.json`: 2장 `map02.json` 원본을 `(7,2)`에 보존하고 북·동 축소, 남쪽 20칸 확장(`36×52`), 단일 남여울(`y=30..32`), 동남쪽 숲(`y=34..43`) 구성.
- `ver5/assets/scenario/hero/stage42v.json`: v3 최종전 구도 구현 — 초반 목표 `유비·관우 남하`(조조 미등장), 1T 조비·사마의 동·북 울타리 영구 화공 & 이통 남쪽 차단 → 2T 조인·만총·서황 → 3T 장합·곽회 & 북서 장비·마초·법정 → 4T 하후돈·장료·악진·이전 & 남쪽 제갈량 본군 → 유비 남하(`y≥34`) 시 동남 숲 화공 + 조조 대군(3신기 장착, 2턴 후 친정) 첫 등장 + 목표 `적 전멸` 전환 & 전 적군 신속 버프 → 조조+1T 최남단 조조 후위 형주군(`문빙·이엄·맹달·오의`) & 서안 장안군(`장임·왕평`) 원군 총집결. 결과: `result/20261214/42v-impl/report.md`.

## 2026-12-14 가상 41v 장안 공략전(`B41V`) 거대 서문 맵·4세력 분리·마대 궁기병 개편

- `ver5/assets/data/characters_story.json`, `ver5/assets/data_reform/characters_story.json`: 마대(`madai`) 병종을 `royal_guard`→`horse_archer`, 기본 무기를 `copper_spear`→`short_bow`로 변경 — 연의·가상 공통으로 마대를 궁기병으로 운용하기 위함.
- `ver5/tools/mapgen/layouts/hero/map41v.txt`, `ver5/assets/scenario/hero/maps/map41v.json`: 남·북 진채를 장안성 앞(`x=15..20`)으로 당겨 광폭 연계 배치하고, 위수에서 이어지는 장안성 해자(`x=23`)·목교(`wb-`)·1칸 성벽+성문 위아래 1칸 돌출(ㄷ/ㄱ 옹성 통로)·성벽 안쪽 2칸 및 성문~관청 대로 구간은 민가 없는 석재 광장(`i--`), 북·남 외곽 구획만 석재 민가(`iv-`)로 정비한 거대 장안성 서문 맵으로 개편.
- `ver5/assets/scenario/hero/stage41v.json`: 군단 구분을 `장비군(shu)`/`익주군(liuqi)`/`서량군(gongsun)`/`조조군(wei)` 4세력으로 분리, 서량군 NPC를 기병 3·궁기병 3(절반 궁기병)으로 조정, 진채 돌파 조건을 지휘관 격파/진채 4명 이하로 정비해 남·북 진채 전원에게 대사+이속 `+3` 버프로 장안성 통합 후퇴하도록 변경, 적 총퇴각 조건 `4명 이하(!alive:enemy>=5)` 및 쉬움 난이도(`completedeep` `-10`) 적용. 결과: `result/20261214/41v-impl/report.md`.

## 2026-12-14 연의 35r 정군산 전투(`B35R`) 북풍·조운+연노병 화시·대형 정군산·하후연 원군 6기 개편

- `ver5/internal/content/battle_events.go`: `validateCutscene`의 `move`/`play`/`face`가 `player@area:N` 등 구역 타깃(`refs.validTarget`)을 허용하도록 확장 — 컷신에서 자유 배치 플레이어블 무리 전체 이동 지원
- `ver5/tools/mapgen/layouts/hero/map35r.txt`, `ver5/assets/scenario/hero/maps/map35r.json`, `ver5/assets/scenario/hero/{stage35r,story35r,explore35r_camp,chronicle}.json`: 정군산을 기존 4×4의 약 4배(약 62칸)로 키워 동쪽 산지대에 붙이고, 위연→조운 교체, `Weather: "wind"`(북풍), 좌하단 남쪽 길 입구 출발(`Facing: NE`), 개전 컷신(법정 신호 → 조운 무리+동맹 연노병 4기 전진·화시 `strike` → 남·남서·남동 울타리 3면 점화 → 하후연 원군 6기 서쪽 파견 → 유비 본군+고지발석병 2기 정군산 구릉 끝에서 2칸 안쪽 `v=19` 등반 → 곽회 만류·총공격) 및 26합 일기토 보강 — `rule` AI `hard · romance` **`+10` (Lv62, 5/5승, 평균 15.4턴)** 달성(`result/20261214/35r-dingjun-impl/report.md`)

## 2026-12-14 연의 35r 정군산 전투(`B35R`) 최종 전술 구도 개편 (고지발석병·화공 개전 컷신·북동 퇴각·백은갑옷)

- `ver5/assets/{data,data_reform}/characters_story.json`: 신규 일반병 `troop_highland_catapult`(고지발석병 — 거치·고지사격·원시/저격·백보천양·사방격, 사거리 11칸 십자 광역) 추가
- `ver5/tools/mapgen/layouts/hero/map35r.txt`, `ver5/assets/scenario/hero/maps/map35r.json`, `ver5/assets/scenario/hero/{stage35r,story35r,explore35r_camp,chronicle}.json`: 40×32 분지(좌측 장합 진영, 우측 하후연·곽회 진영, 우측 하단 4×4 정군산 고지, 북동 퇴각로; 뾰족 `r--` 능선 제거)로 전면 개편; 개전 컷신(법정 화공+위연 급습 → 하후연 원군 파견 → 유비+익주군 고지발석병 정군산 등반 → 곽회 만류·하후연 총공격) 구현, 승리=적 전멸(하후연 전사 시 적 전군 북동 `flee` 퇴각), 보조목표=장합 퇴각 전 격파(`silver_armor` 백은갑옷) + 황충-하후연 일기토(`march_banner` 행군기) — `rule` AI `hard · romance` 캘리브레이션 **`+10` (Lv62, 4/5승, 평균 11.4턴)** 달성(`result/20261214/35r-dingjun-impl/report.md`)

## 2026-12-14 신규 산길 타일(`r--`) 추가 및 연의 35r 정군산 중앙 고지 쟁탈 기믹 강화

- `ver5/tools/worldmap/gen_terrain.py`, `ver5/assets/graphics/map/{terrain.png,terrain.json}`, `ver5/assets/data/{game.json,terrain.json}`, `ver5/internal/gui/{field_native.go,field_grass.go,hud.go,uidemo_mountaintrail.go}`, `ver5/internal/cli/ascii.go`, `ver5/tools/mapgen/mapgen.py`, `ver5/internal/core/officer_traits_test.go`: 구릉(`Highland`) 높이와 `knollLift`를 유지하면서 오솔길·돌계단 경사로를 자동 연결하는 신규 지형 타일 `r--`(산길, 봉화대 `rB-` 지원) 추가 — 산악 맵에서 평지 도로(`l--`/`d--`)가 산등성이를 파고들던 어색함 해소(`result/20261214/mountain-trail-tile/report.md`)
- `ver5/tools/mapgen/layouts/hero/map35r.txt`, `ver5/assets/scenario/hero/maps/map35r.json`, `ver5/assets/scenario/hero/stage35r.json`: 정군산 정상(봉화대 `rB-`, 하후상 수비)을 맵 중앙 요충지로 이동하고 산길 전체에 `r--` 적용; 개전 시 하후연 본진 철벽 방어(`방어·공격 +20%`) 부여 및 정군산 고지 점령 시 법정의 깃발로 철벽 붕괴·수비대 혼란·아군 내리꽂기 버프(`공격 +20%`, `이동력 +2`) 발동 기믹 추가 — `rule` AI `hard · romance` 캘리브레이션 **`+7` (Lv59, 4/5승, 평균 16.6턴)** 달성(`result/20261214/35r-dingjun-impl/report.md`)

## 2026-12-14 연의 35r 정군산 전투(`B35R`) 재기획 기준 전면 재구현

- `ver5/tools/scene_maps/shu_dingjun_camp.py`, `ver5/assets/graphics/maps/S_dingjun_camp.json`, `ver5/assets/graphics/index.json`: 정군산 남쪽 산기슭 야전 진영 전용 씬·탐험 맵 신규 제작 — 양평관 안 시작 모순을 없애고 정군산 남쪽 진입 서사에 맞추기 위함
- `ver5/tools/mapgen/layouts/hero/map35r.txt`, `ver5/assets/scenario/hero/maps/map35r.json`, `ver5/assets/scenario/hero/{stage35r,story35r,explore35r_camp,chronicle}.json`, `ver5/assets/scenes/ch35r.json`: 남쪽 익주 방면 유비군 단독 진입(`Max 10`, 본대 6 + 정군산 별동대 4, 동맹군·양평관 성벽 제거), 정면 장합 전진 영채·서쪽 정군산 깃발 고지·북동 하후연 본진·3턴 서황 원군(`speed +2` 4턴)·왕평 전초 및 전후 합류, 승리=하후연·장합 격파, 패배=유비 퇴각, 보조목표=황충 vs 하후연 일기토 1개(`march_banner` 행군기)로 전면 재구현 — `rule` AI `hard · romance` 캘리브레이션 **`+6` (Lv58, 4/5승, 평균 9.2턴)**으로 목표 등급 `상` 달성(`result/20261214/35r-dingjun-impl/report.md`)
- `ver5/assets/{data,data_reform}/characters_story.json`, `ver5/assets/data/shops.json`: 불필요한 `leiding`(뇌정) 제거, `yangping_depot` → `dingjun_depot`(정군산 보급소) 변경

## 2026-12-14 연의 35r 정군산 전투 재기획서 작성 (남쪽 진입 · 정군산 고지 쟁탈 + 서황 원군)

- `result/20261214/35r-dingjun-plan/plan.md`·`map_overview.svg`, `request/35r-dingjun-replan.md`: 기존 35r(양평관 시작·북쪽 포위·무도 저족 동맹)의 서사 모순을 폐기하고, `34r` 성도 출정 결단 직후 남쪽 익주 방면에서 유비군 단독(`Max 12`, 본대 8 + 정군산 별동대 4)으로 북상해 장합 전진 영채·정군산 깃발 고지·하후연 본진·6턴 서황·왕평 원군과 맞붙는 48×38 재기획서 및 전술 맵 SVG 작성(승리=하후연·장합 격파, 패배=유비 퇴각, 보조목표=황충 vs 하후연 일기토 1개 → 행군기, 목표 난이도 상)

## 2026-12-14 연의 35r 정군산 전투(`B35R`) 48×38 맵 확장 및 양평관 본대 중심 구도 개편

- `ver5/tools/mapgen/layouts/hero/map35r.txt`, `ver5/assets/scenario/hero/maps/map35r.json`, `ver5/assets/scenario/hero/stage35r.json`: 맵을 32×26 → **48×38**(1.5배)로 확장해 거점 간격을 벌리고, 아군 편성을 **양평관 유비 본대 7명 / 북서 장비 무리 3명 / 북동 위연 무리 2명**으로 재편하며, 주 공세(장합 진채 11명·평야 순찰 기병 3명·한중 동쪽 원군)가 유비 본대를 향하고 북쪽 두 길(조홍·조휴·곽회)은 소수 압박으로 조정 — 초판의 밀집 구도와 장비 쪽 공세 쏠림을 해소하고 양평관 유비 본군 중심 전선을 세우기 위함. `rule` AI `hard · romance` 재캘리브레이션 결과 **`+7` (Lv59, 4/5승, 평균 11.8턴)**으로 목표 등급 `상` 유지, 1x 전투맵 캡처·Lv59 8라운드 클리어 MP4 및 Drive 업데이트 완료(`result/20261213/35r-dingjun-impl/report.md`).

## 2026-12-13 연의 35r 정군산 전투(`B35R`) 구현

- `ver5/assets/scenario/hero/{story35r,explore35r_camp,stage35r}.json`, `assets/scenes/ch35r.json`, `maps/map35r.json`, `tools/mapgen/layouts/hero/map35r.txt`: 정군산 전투(세 갈래 진채, 법정의 깃발, 황충 vs 하후연, 장비 vs 조홍, 증원 쪽당 2번) 스토리·씬·탐험·스테이지·전투맵 신규 — 기획서(`result/20261213/35r-dingjun-plan`)대로 구현, `rule` AI `+7`(Lv59, 4/5)로 목표 등급 상 달성
- `ver5/assets/scenario/hero/{scenario,chronicle,story34r}.json`: `35r` 등록·연대기 2건 추가, `story34r`의 `c34r-end` 제거 — 34r에서 35r로 이어지게 하려고
- `ver5/assets/data/equipment.json`, `assets/data_reform/equipment.json`: 장착 보조템 `march_banner`(행군기, 추행진 `forced_march`, 이동 +1) 추가 — 보조목표 "황충이 하후연을 벤다" 보상
- `ver5/assets/data/characters_story.json`, `assets/data_reform/characters_story.json`: 이름 있는 NPC `leiding`(뇌정, 초상 없음, 고유 팔레트) 추가 — 무도 저족 길잡이
- `ver5/assets/data/shops.json`: `yangping_depot`(양평관 보급소) 추가 — 이전에 팔던 상급 인수를 이어 팔게 하려고
- 결과: `result/20261213/35r-dingjun-impl/report.md`

## 2026-12-13 연의 35r 정군산 전투 기획서 작성 (게임 데이터 미반영)

- `ver5/assets/data/equipment.json`, `ver5/assets/data_reform/equipment.json`: `yujin_tally`의 표시 이름 `우금의 절월` → `가절월`(강화판 `가절월·강`) — 우금 전용 이름을 일반 보조템 이름으로 바꿔 다른 인물의 가절 계열과 겹치지 않게 하려는 사용자 결정(ID·효과는 그대로)

- `result/20261213/35r-dingjun-plan/plan.md`·`map_overview.svg`, `request/35r-dingjun-plan.md`: 연의 35r 「정군산 전투 · 노장의 깃발」 기획(세 갈래 구도, 황충 vs 하후연, 법정의 깃발, 왕평 합류, 목표 난이도 상 +6~+8)과 32×26 전술 맵 개략도 SVG 작성 — 33r·34r 구도를 따라 구현 전에 합의하려는 기획 단계라 게임 데이터는 수정하지 않음

## 2026-12-14 APK 비압축 `assets.dat` 직접 `pread` (최초 압축 해제 0초) 및 `gui_assets` 부팅 단축

- `internal/assetpack/pack.go`, `cmd/_packassets/main.go`, `internal/gui/sound.go`, `mobile/mobile.go`, `android/src/com/orca/srpg/ver5/MainActivity.java`, `tools/build_android.py`: 오디오(`.ogg`)까지 `assets.dat`에 통합하고 APK에 비압축(`aapt2 -0 dat`)으로 직접 수록해 `AssetFileDescriptor` 오프셋 기반 직접 `pread` 스트리밍(`SectionReader`)으로 전환 — 설치 직후 2.59초 압축 해제 및 폰 내부 저장소 187 MiB 중복 복사 완전 제거
- `internal/gui/game.go`, `assets.go`: 릴리즈 빌드에서 부팅 시 전 챕터 한글 대사 줄바꿈 전수 검증(`validateUIContent`)을 생략하고, 대형 소품 PNG 시트 4종을 병렬 디코딩 — `gui_assets` 부팅 시간 대폭 단축

## 2026-12-14 `assets.dat` 단일 팩(`pread`) + `gob` 빌드 타임 직렬화 + `urgentCh` 백그라운드 프리로더

- `internal/assetpack/pack.go`, `pack_test.go`, `cmd/_packassets/main.go`: 음악·효과음을 제외한 모든 런타임 에셋(PNG·SPR·TTF·JSON)과 사전 검증·인코딩된 `gob/{data,data_reform,scenes,title_reel}.gob`을 단일 `assets.dat`로 패킹하고 POSIX `pread`(`*os.File.ReadAt`)로 락 없이 병렬 읽기 지원(미마운트 시 로컬 폴더 투명 폴백)
- `internal/content/{gob.go,gob_test.go,content.go,ruleset.go}`, `internal/scenes/{gob.go,scenes.go,reel.go}`: `gob` 직렬화·역직렬화 추가 (`TestGobRoundTripAndSpeed`: JSON 2,118 ms → `gob` 12.6 ms, 168× 단축)
- `internal/sprite/art.go`, `internal/gui/{preloader.go,assets.go,shots.go,sound.go,game.go,effects.go,scene_strike.go,duel_decor.go,field_weather.go,glyph.go,field_scenery.go,field_snow.go,field_surge.go,scene_inkmap.go,title_reel.go}`, `internal/duelview/bubble.go`, `internal/scenemap/catalog.go`, `mobile/mobile.go`, `tools/build_android.py`: `.spr` 166개·`effects/*.png`(53 MB)·장면맵(`S_*.json`)을 `urgentCh` 우선순위 백그라운드 프리로더 + 지연 GPU 업로드로 전환하고 `EnableSoundAsync()` 비동기 사운드 초기화 및 안드로이드 `assets.dat` 패키징 적용 — 부팅 속도 대폭 단축

## 2026-12-14 클라우드 오류 안내 팝업(`notice` 오버레이) 추가

- `internal/gui/game.go`, `windows.go`, `cloud_sync.go`: 클라우드 로그인·동기화 실패 시 한 줄로 잘려 보이던 에러 문구를 자동 줄바꿈되는 전용 팝업(`notice` 오버레이, `확인` 버튼)으로 표시하고, TCP 끊김·방화벽·타임아웃 오류에 알기 쉬운 한글 안내 + `[상세]` 원문을 함께 출력 — 사용자 요청 반영

## 2026-12-14 안드로이드 부팅 단계 실시간 표시 및 클라우드 부팅 시간 리포팅

- `android/src/com/orca/srpg/ver5/MainActivity.java`: 초기 로딩 문구를 `"도원결의를 불러오는 중…"` → `"불러오는 중…"`(어두운 옻칠 배경 + 금빛 글자)으로 교체하고, 하단에 현재 진행 단계(`에셋 확인/압축 해제` → `게임 데이터` → `저장 데이터` → `글꼴` → `장면 데이터` → `그래픽·스프라이트` → `사운드` → `화면 준비`)를 실시간 출력
- `mobile/mobile.go`, `internal/gui/boot_metrics.go`, `internal/gui/game.go`, `internal/cloudsave/telemetry.go`: 단계별 소요 시간(`unpack_assets`, `content_load`, `session_new`, `gui_fonts`, `gui_scenes`, `gui_assets`, `gui_sound`, `ebiten_attach`, `first_frame`)을 측정해 첫 화면 렌더 직후 비동기로 `POST /v1/telemetry/boot` 전송
- Cloudflare Worker(`srpg-cloudsave`) & D1(`srpg-cloud-saves`): `boot_metrics` 테이블 생성 및 `POST/GET /v1/telemetry/boot` 엔드포인트 배포 — 사용자 요청 반영

## 2026-12-14 앱 아이콘을 초원 타일 위 비전투 유비(SW) 도트로 교체

- `assets/graphics/ui/app_icon.png`, `android/res/mipmap-*/ic_launcher.png`, `tools/windows/app.ico`, `cmd/srpg-gui/icon_windows_amd64.syso`: 좌우 모서리를 정확한 2:1 아이소메트릭 계단으로 정리한 초원·흙·암반 납작 육각면체 타일 위에 비전투 유비(SW, 촉 진영색)를 배치한 256×256 도트 아이콘으로 데스크톱·안드로이드·윈도우 아이콘 일괄 교체 — 사용자 요청 반영

## 2026-12-14 지도설명·스토리·일기토 좌상단 배속/넘김 UI 통일 및 화면 홀드 16배속

- `internal/gui/hud_corner.go`, `duel.go`, `game.go`, `recap_play.go`: 지도설명(`Solid` 잉크맵 포함)·스토리·일기토·지난 이야기 재생 모두에 좌상단 통일 패널(`배속 ×N` + `장면 넘기기`/`건너뛰기`/`넘기기`)이 끊김 없이 표시되도록 정리하고, 우하단 깜빡이던 `클릭: 넘기기` 및 `일기토 건너뛰기` 제거(일기토 중 전투 좌상단 패널 중복 표시도 차단)
- `internal/gui/view.go`, `scenario.go`, `dialogue_box.go`, `scene.go`, `scene_inkmap.go`, `scene_skip_test.go`: 스토리·지도설명·일기토에서 `배속` 버튼 활성화 및 화면(HUD 바깥)을 누르고 있는 동안 16배속(`holdFastRate=16`) 재생 지원(0.25초 이상 홀드 시 대사·내레이션 자동 연속 진행), 연출 클릭 즉시 스킵 대신 홀드 16배속으로 전환, 잉크맵(`inkShow.tick`) 및 내레이션 페이드(`textSeconds`)도 배속/홀드에 연동 — 사용자 요청 반영

## 2026-12-14 특성 체계 기본값을 강화안(`reform`)으로 전환, 현행(`legacy`)은 디버그 전용

- `internal/gui/game.go`, `windows.go`, `uidemo_reform.go`, `reform_ui_test.go`: `reformMode`를 `legacyMode`로 전환해 일반(릴리즈) 빌드에서는 항상 `강화안`이 기본 적용되고, 디버그 빌드 새 게임 난이도 창에서만 `특성 체계: 강화안 / 현행` 전환으로 `현행`을 선택할 수 있도록 수정 — 사용자 요청 반영

## 2026-12-13 특성·장비 강화안 UI 다듬기 (우하단 HUD 투명도·brief 세로선 제거·장비 강화 핍)

- `internal/gui/hud_panel.go`: 전투맵 우하단 패널 비호버 투명도 `hudFadeAlpha`를 `0.55` → `0.84`로 상향 — 마우스가 떨어져 있을 때 우하단 패널이 지나치게 흐려 가독성이 떨어지던 문제 해결
- `internal/gui/hud.go`: 전투맵 `brief` 툴팁에서 2·3단 강화 특성 왼쪽에 붙던 2px 파랑·금색 세로선 제거 — 오른쪽 네모 핍(`drawStagePips`)만으로 단계를 깔끔하게 표현하기 위함
- `internal/gui/trait_icon.go`, `equipment_window.go`, `shop.go`, `officer_window.go`: 장비 창에서 `"대장간에서 … 강화 가능"` 문구를 제거하고, `equipUpgradeProgress`·`drawEquipPips`를 추가해 강화 가능한 장비 이름 오른쪽에 완료 단계는 채운 금색 네모(`▪`), 미강화 단계는 빈 네모(`▫`)로 표시(강화 불가 장비는 미표시) — 사용자 요청 반영

## 2026-12-13 3막 진입 시 `chapter3` 플래그 설정 누락 수정 (유비·관우·장비·조조·관구이 3막 초상화 활성화)

- `assets/scenario/hero/story27.json`, `story27v.json`, `story25v.json`, `internal/core/act3_portraits_test.go`: `characters.json`의 3막 초상화(`liubei_late`, `liubei_late_ideal`, `guanyu_late`, `zhangfei_late`, `caocao_late`, `guanqiuyi_late`)가 `flag:chapter3`에 묶여 있었으나 정작 캠페인에서 `chapter3` 플래그가 설정되지 않아 3막에서도 2막 초상화(`*_mid`)가 나오던 누락을 수정(`story27`/`story27v` 말미에 `chapter3: 1` 추가, `story25v` 분기 초입에 `chapter3: 0` 명시)하고 사실(연의)·가상 양 루트 3막 초상화 회귀 테스트 추가 — 사용자 제보 반영

## 2026-12-13 한중왕 유비 대례복 보행 모션 개선 및 씬 맵 계단 높이 보간·가림 수정

- `internal/scenemap/plan.go`: `topStamps()`가 카펫(`C`)·목재 바닥 등 비타일(`!f.Tile`) 바닥 글리프 위에 야외 자갈/균열 스탬프를 뿌리지 않도록 필터링하고, `blocks()`의 면 립(lip) 클립 복사를 실제로 상단 위로 튀어나오는 절벽(`d.Y < c`)에만 적용하도록 보완 — 붉은 카펫 위 흰 삼각 얼룩·자갈 완전 제거
- `tools/scene_maps/hanzhong_altar.py`, `assets/graphics/maps/S_hanzhong_altar.json`: 1단 중앙 계단(`c`)을 짝수 행(`V=28`)에서 2·3·4단과 동일한 홀수 행(`V=27`)으로 정렬 — `floor_carpet` 2×2 바닥이 계단 위로 돌출해 1단 돌계단을 가리던 현상 해소
- `internal/scenes/scenes.go`, `internal/gui/scene.go`, `tools/scene_maps/hanzhong_altar_scene.py`, `assets/scenes/ch34v.json`: 씬 오프닝 페이드인 시간(`FadeIn`) 지원 추가 및 `c34v-altar` 첫 노드부터 유비가 기존 6초 지점(`(16, 32)`)에서 이미 걸어가는 상태로 `FadeIn: 2.0` 동안 서서히 밝아지도록 연출 변경 — 사용자 피드백 반영
- `assets_candidate/tools/gen_pixel_altar.py`, `assets_candidate/tiles/altar/altar_step_*.png`, `assets_candidate/tiles/tiles.json`, `assets/graphics/map/extra.png`, `assets/graphics/index.json`: `step_face`에서 돌출 계단의 앞쪽 인접 컨텍스트(`b=+1` / `a=+1`)를 제거해 `altar_step_04_*`·`08_*` 계단 끝단 측면(end-cap)이 깎여 속이 비어 보이던 결함을 메우고 실게임 아틀라스(`extra.png`) 재빌드 — 사용자 검수 피드백 반영
- `internal/gui/field_scene.go`, `field.go`, `field_scene_stair_test.go`: `groundLift`를 보행 가능 단차(`<= stepLift`)에 대해 인접 소타일 중심 4점 이중선형 보간(절벽은 현 타일 클램프)으로 바꿔 계단 등단 시 z축이 한 프레임에 8px 턱 오르는 현상을 제거하고, 계단 남측(앞쪽)에 선 유닛의 머리가 뒤쪽 상단 바닥(`l.top`)에 가려 반투명 유령 처리되던 문제를 `unitSceneLevel` 레벨 승격으로 수정(절벽 뒤는 기존대로 가림 유지) — 계단 등단 연출이 자연스럽게 이어지도록 사용자 피드백 반영
- `tools/doteditor/units/liubei_king_noncombat.yaml`, `assets/sprites/liubei_king_noncombat.spr`, `internal/sprite/testdata/units/liubei_king_noncombat.png`: 3D 보행 포즈를 실제 좌우 보폭(`U.pose(1,0/2)`)으로 교체하고 1px 수직 보폭 바운스·대수포 소매 교차 스윙·적석 보행·고정 축 비단 물결을 아스키 Pass 2 수동 리터치로 다듬고, 무게감 있는 왕의 걸음 템포(`walk.ms: [185, 185]`) 유지 — 사용자 피드백 반영

## 2026-12-13 한중왕 즉위 대단장(S_hanzhong_altar) 롱테이크 장면, 4단 석조 제단·의장 소품·대례복 유비·은갑옷 무관 시트 및 3D→아스키 스프라이트 스킬 구축

- `.claude/skills/class-sprite-3d/SKILL.md`, `.agents/skills/class-sprite-3d`, `.claude/skills/unit-sprite/SKILL.md`: 3D 모델링→4× 슈퍼샘플 축소→아스키 그리드(`NN|...`)→6× 도트 검수→수동 아스키 리터치(Pass 2~N)→비교 재검수→`units/*.yaml`·`.spr` 빌드 파이프라인으로 스킬 갱신 및 `.agents/skills/` 심볼릭 링크 추가 — 대례복·병종·장수 스프라이트 제작 절차를 재사용 가능한 공식 스킬로 정립
- `internal/scenemap/format.go`, `catalog.go`, `plan.go`, `altar_test.go`: 높이맵 문자를 `0-9`·`a-z`(최대 35단)로 확장하고 다단 `footLift` 배치, 계단·난간·고단 그림자 정렬 및 `S_pond_deck` 회귀 테스트 추가 — 4단 동심 방단 제단(`0→8→16→24→32px`)을 씬 맵에서 자연스럽게 렌더링·보행하기 위함
- `assets_candidate/tools/gen_pixel_altar.py`, `tools/unit3d/altar_props3d.py`, `assets_candidate/tiles/altar/*`, `assets_candidate/tiles/altar_props/*`, `assets_candidate/tiles/tiles.json`, `assets_candidate/anims/anims.json`, `assets/graphics/map/extra.png`, `assets/graphics/effects/ceremonial_ding.png`, `assets/graphics/scene.json`, `assets/graphics/index.json`: 4단 석조 제단 타일 61종과 야외 의장 소품 4종(황개 일산 `han_king_canopy`, 제단 공안 `altar_offering_table`, 연기 나는 청동 정 `ceremonial_ding`, 붉은 금자 `漢` 대장기 `shu_great_banner`) 제작 및 `extra.png`/씬 규칙 통합 — 면양 한중왕 즉위 야외 대단장 구성을 위함
- `tools/doteditor/units/liubei_king_noncombat.yaml`, `military_officer*_noncombat.yaml`, `assets/sprites/liubei_king_noncombat.spr`, `military_officer*_noncombat.spr`, `internal/sprite/testdata/units/*`: 바닥에 치렁치렁 끌리는 12류 면류관·곤룡포 대례복 유비 1종과 무기·방패 없이 은빛 갑옷 통일+전포 색(홍·자·청·녹·백·암·금)으로 구별되는 비무장 무관 8종을 3D→아스키 도트 공정으로 제작 및 `.spr` 베이크 — 사용자 요청에 따른 왕복 유비와 은갑옷 무관 도열 구현
- `tools/scene_maps/hanzhong_altar.py`, `tools/scene_maps/hanzhong_altar_scene.py`, `assets/graphics/maps/S_hanzhong_altar.json`, `assets/scenario/hero/story34v.json`, `assets/scenes/ch34v.json`: `33×56` 야외 4단 대단장 맵과 564인(대형 방진 병사·문관·은갑옷 무관·제갈량/방통/법정·장비/조운/황충·3단 중신·대례복 유비) 도열 롱테이크 즉위 씬(`c34v-altar`~`c34v-c04`) 구현 — 면양 설단장·진병열중·어왕관 한중왕 등극 연출

## 2026-12-13 41v 장안 공략전 (B41V) 신규 구현 및 검증

- `tools/mapgen/layouts/hero/map41v.txt`, `assets/scenario/hero/maps/map41v.json`: 북쪽 위수, 북로(서량군 vs 곽회 진채)·남로(장비 익주군 vs 장합 진채), 동쪽 장안성(쌍서문·동관/무관 퇴로) 구도의 34×24 전투맵 신규 제작(진채 바닥 평지화) — 사용자 확정 41v 기획 반영
- `assets/scenario/hero/stage41v.json`, `story41v.json`: B41V '장안 공략전'(마초·마대 정식 `join`, 플레이어블 4명 장비·법정·마초·마대 강제출전, 본군·형주군·상용군 27명 전원 `Excluded`, 남쪽 익주 NPC 동맹 장임·왕평+보병/궁병 4기 및 북쪽 서량 기병 NPC 동맹 5기 vs 조조군 23기 곽회·장합·조홍, 장비–장합 비강제 일기토, 진채 돌파 시 `march`→장안성 `hold` 재수비, 8기 이하 `speed +4` `flee` 동관 일제 퇴각, 보조목표 16턴 이내 공략) 구현 — `virtual-army-split.md` 4군단 분할 기준 준수, `completedeep` 기준 `0`(Lv61, 4/5승, 평균 15.4턴) 검증 완료
- `assets/scenario/hero/story41v.json`, `explore41v_chencang.json`, `assets/scenes/ch41v.json`, `scenario.json`: 진창 군영 출진·탐험 및 장안 관청 급보·암전 장면 구현 및 시나리오 연결 — `test-design`·`jargon` 0건 통과

## 2026-12-13 발석거 50레벨 '거치' 학습 추가 및 40v 신야 재수비·전원 퇴각 후 유비 대사 정비

- `assets/data/classes.json`: `catapult`(발석거) `Plan`에 40레벨 `cross_strike`, 50레벨 `emplaced_reach`(거치: 이동하지 않으면 사거리 +2 → 최대 5칸) 추가 — 성내 깊숙이 배치된 발석거도 성벽 너머로 원거리 포격이 가능하도록 사용자 요청 반영
- `assets/scenario/hero/stage40v.json`: 1차 번성→신야성 철수 정책을 `flee`(도착 시 자동 이탈)에서 `march`로 수정해 신야성 도착 후 `xinye-regroup-defend`(`Every: 1`)로 실제 `hold` 재수비가 유지되게 하고, 보조목표 2번(동쪽 보급 진영)을 제거해 1번(16턴 내 공략)만 유지하며 22턴·`Shift -0.06`으로 조정해 `completedeep` AI 기준 `0`(Lv60, 4/5승, 평균 20.8턴) 달성 — 사용자 요청

## 2026-12-13 40v 번성 공략전 32×28 대규모 공성맵 및 2단계 철수 기믹 재구축

- `assets/data/characters_story.json`: 발석거 일반 부대 템플릿 `troop_catapult` 추가 — 번성·신야성 수성 발석거 배치용
- `tools/mapgen/layouts/hero/map40v.txt`, `assets/scenario/hero/maps/map40v.json`: 가로로 확장한 32×28 한수·백하 자연 합류 지형으로 재제작하고, 유비군 출진지와 번성 남문 사이 공성 진입 거리를 4칸 이상 확보 — 기존 24×26 맵이 빈약하고 성문과 지나치게 붙어 있다는 지적 반영
- `assets/scenario/hero/stage40v.json`, `story40v.json`: 전투명 `"번성 공략전"`·적 군명 `"조조군"`으로 통일, 번성 남문 근위병·성내 연노병/발석거/상서/조인 `hold` 수성(23기), 입구 근위병 퇴각+번성 입성 다음 적 턴 이속 버프(`speed +2`) 및 신야성 철수, 조조군 8기 이하 적 턴 전군 북쪽 일제 퇴각 구현 및 `rule` AI 기준 `+1`(Lv61, 5/5, 평균 12.8턴) 달성 — 사용자 요청

## 2026-12-13 40v 번성 · 열린 문 전면 재구현 및 난이도 캘리브레이션

- `tools/mapgen/layouts/hero/map40v_full.txt`(백업), `map40v.txt`, `assets/scenario/hero/maps/map40v.json`: 기존 40행 남양 돌파전 맵을 백업하고 한수(남)·백하(동) 자연 합류 지형의 24×26 번성·신야 맵으로 재제작 — 사용자 확정 기획 반영
- `assets/scenario/hero/stage40v.json`: B40V를 '번성 · 열린 문'(16턴, 유비·제갈량·조운 필수 9기, 관우 선발대·서부군 제외, 조인·만총·하후상 15기, 6·8턴 북쪽 완성 방면 질서 철수, 보조목표 10턴 함락·6턴 전 곳간 확보)으로 전면 교체하고 `officer -0.07`/`troop -0.11`로 조정해 `rule` AI 기준 `+1`(목표 난이도 하) 달성 — 사용자 확정 기획 및 밸런스 기준 반영
- `assets/scenario/hero/story40v.json`, `explore40v_xiangyang.json`, `assets/scenes/ch40v.json`: 강릉 만류·관우 설득·양양 선발대 배웅·열흘 뒤 한수 남안·번성 관청 빈 곳간 대사 및 씬 연출 전면 교체 — 확정 대사집 반영 및 `test-design`·`jargon` 0건 통과

## 2026-12-13 가상모드 종막(40v~42v + 엔딩) 대사집 및 전투 구도 확정

- `docs/story/README.md`: 이야기 문서 목록에 `endgame-plan.md` 추가 — 종막 기획서 접근성 확보
- `docs/story/endgame-plan.md`: 40v~42v 및 엔딩 확정 대사집(괄호 지문 제거)과 수정된 42v 구도(서쪽 여울 2곳·장비 서쪽 돌입·장합/조진/조인 합류·조비/사마의 잔류·유비 본군 5턴 강행군 디버프·마을/화계서 제거·8장 벼랑/17장 논영회 회수 조조 최후·삼 형제 아침·헌제 선양) 반영 — 사용자 협의 결과 확정

## 2026-12-13 회복 소모품 3막 단계 정비 및 복합 회복 군량 '건량'·'호병' 추가

- `internal/content/vocab.go`, `content.go`, `validate.go`, `internal/core/types.go`, `combat.go`, `api.go`, `recovery_events_test.go`, `internal/gui/battle_log.go`, `player.go`, `internal/ai/tactics.go`, `internal/autoplay/explore.go`, `battle_features.go`, `preparation_model.go`: 병력과 병법치를 함께 회복하는 소모품 효과 `hp_mp`(`MPAmount`)를 엔진·미리보기·전투 로그·연출·AI/자동실행에 추가 — 복합 회복 군량 아이템을 데이터로 다루기 위함
- `assets/data/items.json`: `보리(barley)` 회복량을 1400→2000(가격 500), `쌀(rice)` 회복량을 4400→4000(가격 1000)으로 맞추고, 복합 회복 군량 `건량(dry_ration)`(HP +2000, 병법치 +30, 가격 800)과 `호병(hubing)`(HP +4000, 병법치 +60, 가격 1600)을 추가 — 사용자 요청
- `assets/data/shops.json`, `assets/scenario/hero/explore03.json`, `explore14.json`, `explore17.json`, `explore28v_xiangyang.json`, `explore29v_xiangyang.json`, `internal/content/stock_test.go`, `internal/core/shop_advert_test.go`: 1막(콩·술) → 2막 시작 17장 허도(보리·건량·특급주 해금) → 3막 시작 28r 강하/28v 양양(쌀·호병·빼갈 해금, 3막 양양 주점을 `xiangyang_tavern_act3`로 분리) 순으로 상점 재고와 입구 점원 안내를 정비 — 사용자 요청

## 2026-12-12 22장 이적의 호칭을 '장군'으로 통일하고 고향 말을 바로잡음

- `assets/scenario/hero/story22.json`, `assets/scenario/hero/explore22b.json`, `docs/story/fullstory.md`: 이적이 유비를 부르는 말을 '황숙'에서 '장군'으로 되돌리고(23장과 같게), 'xx 장군 … 장군'이 겹쳐 읽히는 "채 장군은 장군을 크게 견제하고"를 "채 장군의 견제가 큽니다"로, 이적이 유표와 '문하'에 있었다는 말을 "같은 고향, 산양 사람입니다"로 고침 — 사용자: 동문이 아니라 고향이 같다는 뜻이었고 이적 호칭은 장군으로 통일

## 2026-12-12 22장 강하: 전투맵·복병·일기토, 이적 막사 대화, 쌀 도착, 미방 사과

- `tools/mapgen/layouts/hero/map22.txt`, `assets/scenario/hero/maps/map22.json`: 초원·진손 진채 바닥을 모두 황무지로, 유비 진지(강 북쪽, 문 셋)·관우 진지(강 남쪽, 문 둘)와 나루 배 넷을 두고, 화면 맨 위 꼭짓점 둘레(x0~6·y0~5)를 숲으로 채움 — 사용자 요청: 강하 진지 탐험맵처럼 두 진지가 강 양쪽에 있고 관우·고순은 배가 아니라 진지에서 시작, 복면 무리는 좌상단 숲에서 나옴. 유비 진지 뒷문은 복병이 울타리 너머로 쏘는 동안 본군이 묶여 `_balance ai` +8 승률이 6/10으로 떨어져 낸 것(10/10, 80% 승률 레벨은 HEAD와 같은 +7~8)
- `assets/scenario/hero/stage22.json`, `tools/mapgen/layouts/hero/stage22.txt`: 출진 칸을 진지 안으로, 복면 무리를 북서쪽 숲에 놓고(구역 3 이름도 맞춤) `masked-wake`에서 채화가 숲에서 걸어 나오게, 채중·채화를 전투용 `caizhong_masked`·`caihe_masked`("???")로 바꾸고, 조운 대 장무 일기토를 장무가 말을 모으는 사람이라 서로 상대 말에 감탄하는 결로(조운이 말을 빼앗는 beat를 뺌) 고침 — 사용자 요청
- `assets/data/characters_story.json`, `internal/content/officer_palette_test.go`: 전투 중 이름이 "???"인 `_masked` 인물 둘을 더하고(능력은 원본과 같고 초상은 일반 병사), 장무·진손의 `NoPortrait`를 걷고 기존 병종 초상(`royal_guard`·`horse_crossbow`)을 지정 — 엔진에 가명 기능이 없고 채중·채화는 27v에서 정체를 드러낸 채 다시 나오므로 전투용 사본으로 해결
- `assets/scenes/ch22.json`, `assets/scenes/ascii/c22-*.txt`, `assets/scenario/hero/explore22_camp.json`: 군량 사신이 나루 판자에서 배 쪽으로 돌아서서 사라지게(물 위를 걷던 퇴장 좌표를 고침), c22-rice의 유비·미방이 마주 서게(미방 배역 자리가 탐험 자리와 어긋나 4칸 떨어졌음), 고순의 유비 대사를 짧은 합쇼체로 — 사용자 요청
- `assets/scenario/hero/story22.json`, `assets/scenes/ch22.json`, `assets/scenario/hero/explore22b.json`: 양양 성 밖 막사에서 이적이 채 장군의 군량 지원이 쉽지 않고 채씨·괴씨가 유종을 후계로 민다고 말하는 줄(t07a~f)을 넣고, 싸움 뒤 장비·이적·유비 대화를 '눈빛이 수상했다'·'유표와 같은 고향 문하'로 고치고, 출진 직전 쌀이 남쪽 진지에 닿는 장면(c22-arrive, 고순 있음/없음 두 갈래)과 미방 사과 장면(감독관 때문에 말씀드리지 못해 송구, 관우 하오체)을 새로 넣음. B22가 적 전멸로만 끝나 채중이 반드시 쓰러지므로 `c22-bow-br`와 활 없음 갈래 `c22-x01~x10`을 지우고 한 줄기로 합침 — 사용자가 고른 대본과 '활은 무조건'
- `assets/scenario/hero/story36v.json`, `docs/story/fullstory.md`, `docs/data-speech-style.md`: 36v 관우의 미방 대사를 하오체로 맞추고, fullstory 22장(S#4·6·7·9)과 고순의 "황숙을 따른 사람이니"→"주공을"을 고치고, 고순 항목(말수 적은 합쇼체, 말머리 '……', 유비를 합류 전 '현덕 공'·합류 뒤 '주공')을 더함 — 대본을 고친 대로 기록하려고

## 2026-12-12 부관 연결선을 그림으로, 특성 탭 토글 유지·부관 카드 분리·정렬 기준

- `assets/graphics/ui/ui.png`, `ui.json`: 시트 맨 아래에 `pair_hook`(둥근 모서리에 끝점이 있는 ㄴ자 연결선, 48·56 높이 두 프레임)을 더함 — 벡터 선이 투박해 보인다는 지적. 흰색으로 그려 `depRim`으로 물들여 씀
- `internal/gui/table.go`, `officer_pair.go`: 부관 행의 벡터 ㄴ선과 왼쪽 띠를 `pair_hook` 그림으로 바꾸고, 주장 얼굴 아래에서 부관 얼굴로 이어지게 함(들여쓰기 36, 장수 창 목록의 부관 얼굴은 x+50) — 연결선이 주장 얼굴에서 시작하게
- `internal/gui/officer_cards.go`: 장수를 바꿀 때 `부관 보기`가 꺼지던 것을 고침(부관이 없는 장수에선 토글만 숨기고 상태는 유지). 부관 보기는 고유·병종 카드를 파란 반쪽이 아니라 주장 카드와 같은 모양의 카드 둘로 나눔 — 주장과 같은 디자인이어야 한다는 요청
- `internal/gui/trait_order.go`: 배울 수 있음 기준을 `learnable`(선행만 충족)이 아니라 `affordable`(지금 배울 수 있음, 초록 점선)으로 바꿔 획득 → 지금 배울 수 있음 → 지금 못 배움 순으로 정렬 — 사용자가 정한 최종 순서가 안 지켜졌음

## 2026-12-12 특성 탭: 획득·배울 수 있음 순 정렬, 미획득·부관 토글, 칸 이름을 위쪽으로

- `internal/gui/trait_order.go`(신규): 칩 정렬(획득 → 배울 수 있음 → 못 배움, 각각 종류 특기·전법·책략, 그 안에서 성격 공격·방어·이동·강화·약화·책략술·회복, 다음 비용·이름)과 칩을 줄바꿈해 놓는 `chipFlow`(종류가 바뀌면 실선, 덩어리가 바뀌면 점선 구분선, 줄 머리의 구분선은 뺌) — 특성이 많아져 분류가 안 보인다는 지적에 칩 모양·색 그대로 정렬만 더함
- `internal/gui/officer_cards.go`: 특성 탭 우상단에 `미획득 보기`·`부관 보기` 토글을 두고, 선반 카드의 이름·몇 개 배웠는지를 왼쪽 열이 아니라 위쪽 한 줄에 둬 칩이 카드 폭 전체를 씀. `부관 보기`를 켜면 고유·병종 카드가 가로로 반씩 나뉘어 오른쪽(파랑)에 부관이 가진 특성이 놓임. 터치 높이를 맞추려고 토글 줄을 48로 키움
- `internal/gui/ui_kit.go`(`shelf.dep`·`depName`·`held`·`total`, `shelvesOf`가 부관 특성을 채움), `internal/gui/party.go`(`hideUnlearned`·`showDeputy`): 위 토글과 부관 몫을 담으려고
- `assets/data/traits.json`·`internal/content/content.go`: 6열 분류용 `Group`·`Sub`를 지움 — 6열 보드를 되돌려 쓰이지 않게 됐고, 정렬은 기존 `Kind`·`Tone`을 씀

## 2026-12-12 저장 칸을 그룹마다 20개로

- `internal/storage/storage.go`: `SlotCount` 10 → 20. 수동·자동 시나리오·자동 전투(와 옛 자동) 모두 20칸 — 사용자 결정: 칸이 모자라 번호가 겹치고 자동 저장이 빨리 밀려남. 저장 파일은 `state`만 3~8 KB라 용량 부담이 없고, 있던 저장은 그대로 읽힘
- 저장·불러오기 창(`internal/gui/save_window.go`)은 표(`drawTable`)의 스크롤(휠·스크롤바·밀기)이 이미 있어 코드를 바꾸지 않음. 데스크톱과 폰 크기 캡처로 11~20칸까지 넘어가는 것을 확인
- `internal/gui/uidemo_saves.go`: 수동 칸 3~20을 채우고 180프레임에 목록을 끝까지 내리는 장면 추가 — 스크롤 확인용
- `internal/storage/storage_test.go`, `autosave_test.go`, `internal/session/autosave_test.go`: 10칸 순환을 값으로 박아 둔 기대를 `SlotCount` 기준으로 바꿈
- `cmd/srpg-cli/main.go`, `internal/cloudsave/cloudsave.go`, `docs/cloud-save.md`: "1~10" 표기를 "1~20"으로 고침

## 2026-12-11 장수 목록에서 주장 밑에 부관을 붙여 보임

- `internal/gui/table.go`: 표에 `pair`(행의 장수와 그 장수가 모시는 주장)를 두고 `groupPairs`가 정렬 뒤 부관 행을 주장 행 바로 아래로 옮김. 짝은 연한 파란 바탕과 왼쪽 파란 띠로 묶고, 부관 행은 22px 들여 쓰고 ㄴ선을 그리며 글자를 1 줄임(줄 높이 48은 그대로) — 누가 누구의 부관인지 헷갈린다는 지적. 정렬은 주장 값 기준이라 부관이 따로 흩어지지 않음
- `internal/gui/officer_window.go`(장수 창 표·카드 목록), `internal/gui/sortie_unified.go`(출전 준비 표): 행에 `boss`를 넣고 `pair`를 연결. 장수 창 목록은 `pairRoster`로 부관을 주장 밑에 놓고 부관 행의 얼굴을 26으로 줄임
- `internal/gui/officer_pair.go`(신규): `pairRoster`, `pairRowKind`, `officerPairRow` — 카드 목록의 짝 묶음 그리기
- `internal/gui/table_pair_test.go`(신규): 부관이 주장 밑으로 가고, 주장이 목록에 없으면 제자리인지 검사
- `internal/gui/sortie_deputy_test.go`: 부관 행을 고르면 표가 스크롤되어야 한다는 검사를 뺌 — 부관이 이미 주장 바로 밑에 있어 스크롤할 필요가 없어서

## 2026-12-11 특성 탭 여섯 열 보드 되돌림

- `internal/gui/trait_board.go`, `trait_board_test.go`(삭제), `officer_cards.go`, `ui_kit.go`: 장수 창 특성 탭을 옛 선반(고유·병종·장비 카드)으로 되돌리고 부관 띠·`shelf.deputy`를 뺌 — 사용자: 열 폭이 100px대로 좁아 칩이 열마다 한 줄씩 놓여 별로다
- `assets/data/traits.json`·`internal/content/content.go`의 `Group`·`Sub` 분류 칸은 화면에 쓰이지 않지만 그대로 둠 — 다음 보기 방식에서 다시 쓸 수 있고 해가 없어서

## 2026-12-11 특성 탭을 공격·방어·공간·책략·견제·지원 여섯 열로

- `assets/data/traits.json`: 특성 224개에 `Group`(공격·방어·공간·책략·견제·지원)과 `Sub`(열 안 묶음) 추가 — 특성이 많아져 어디에 무엇이 있는지 안 보인다는 지적에, 서브에이전트 셋이 설명만 보고 나눈 분류(`result/20261211/trait-classify-blind/`) 중 A안을 사용자가 열 이름만 고쳐(기동·범위→공간) 정함
- `internal/content/content.go`: `Trait.Group`, `Trait.Sub` — 위 분류를 담으려고
- `internal/gui/trait_board.go`(신규), `internal/gui/officer_cards.go`: 장수 창 특성 탭의 선반(`shelfCards`)을 출처 가로 띠(고유·병종·장비, 부관 고유·부관 병종) × 여섯 열 보드(`traitBoard`)로 바꾸고, 칩은 이름만 두어 열 폭에 맞춤. 부관 선반은 부관이 가진 특성만 파란 띠로 보임 — 분류가 한눈에 보이고 부관 몫도 같이 보이게
- `internal/gui/ui_kit.go`: `shelf.deputy` — 부관 띠 표시용
- `internal/gui/trait_board_test.go`(신규): 모든 특성이 보드 자리(열·묶음)를 갖는지 검사 — 새 특성에 분류를 빠뜨리지 않게

## 2026-12-11 마을별 상점 분리와 인수 연속 판매

- `assets/data/shops.json`: 여러 마을이 같이 쓰던 `tools`·`tools_cure`·`tavern`·`camp`·`jiangxia`를 마을·진영별 상점(`zhuo_tools`, `pingyuan_tools/_tavern`, `xindu_*`, `beiping_*`, `roadtown_tavern`, `camp_coalition/gongsun/caocao`, `xiapi_tavern`, `runan_tools/_tavern`, `xinye_tools/_tavern`, `xiangyang_tavern`, `jiangling_tools/_tavern`, `chengdu_tavern`, `jiangxia_camp`, `*_depot`, `*_camp`)로 나누고 새로 `mangdang`(망탕산 주막)을 둠. 서주에서 팔기 시작한 중급 인수·만능약·군량 주머니·지도·말과 빼갈은 그 뒤 모든 마을·진영 상점이 계속 팔고(미축 상단 포함), 상급 인수는 강하 이후 연의 쪽 보급소 전부가 판다 — 사용자: 한번 팔기 시작하면 끝까지 팔아야 하고 상점은 마을 전용이어야 한다. 여남은 북해 상점을 쓰고 인수가 없었고, 망탕산 주모는 조운이 경기병인 채 돌아올 때 인수를 살 곳이 없었음
- `assets/scenario/hero/explore{01,02,05~11,11_camp,15_camp,18,20~25_*,27_jiangxia,27v_*,28v~38v_*,29r~34r_*}.json`: 위 상점 ID로 교체, `explore08`의 `Notice`(`shop:pingyuan_tools`)도 맞춤, `explore20` 주모·미축 대사를 이것저것 판다는 말로 고침 — 상점 ID와 파는 물건에 대사를 맞추려고
- `internal/content/stock_test.go`(`TestShopsKeepWhatWasSoldBefore` 추가, 첫 판매 표 키 `pingyuan_tools`), `internal/core/shop_advert_test.go`, `internal/gui/explore_shop_plate_test.go`: 새 상점 ID에 맞추고 "서주 이후 판 물건은 같은 갈래 뒤 판에서도 판다"를 검사 — 되돌림 방지. 대장간(`weapons*`)은 장 단계별 등급이라 그대로 둠

## 2026-12-11 세로 화면 결정 정리와 문서 분류

- `ver5/docs/todo/portrait-mode.md`: 구현 중 확정한 결정을 반영해 남은 일만 남기도록 줄임 — 결정: (1) `Settings.Orientation` 기본값 `""`(가로)을 유지하고 `자동`으로 바꿀지는 폰 확인 뒤 정한다, (2) 장면 대사 위에 직전 대사 두 줄은 넣지 않는다, (3) 탐험의 대상 카드·`말 걸기` 단추는 만들지 않고 탭 동작을 그대로 둔다, (4) 장면 카메라 확대는 그대로 두고 잘리는 장면은 목록(`result/20261211/portrait-mode/stage1/cutoff-scenes.md`)만 낸다, (5) 세로 대화 상자 높이는 화면의 30%가 아니라 26%(`tallDialogueBox`), (6) `fit`의 `base`는 방향과 무관(`min(긴변/Width, 짧은변/Height)`), (7) 3단계에서 목록→상세 두 단계는 관리 창(party)만, 장비·부관·소지품·인수는 위아래로 쌓음, (8) 4단계 설계 화면은 틀의 설계 폭을 폰 폭으로 둠(`designSize`/`fitWidth`) — 끝난 결정은 todo가 아니라 분류 문서로 옮기기 위해
- `ver5/docs/presentation-ui.md`, `ver5/docs/tools-build.md`: 세로 화면 현재 동작(방향 설정·`portrait`/`safe`·층 구성·창 규칙·캡처 방법)과 Android 방향·컷아웃 설정을 분류 문서에 기록 — todo에서 현재 동작을 분리하기 위해
- `result/20261211/portrait-mode/report.md`: 세로 화면 0~4단계 최종 보고(단계별 커밋, 가로 회귀 결과, 컷오프 장면, Android 확인 목록, 남은 문제) — 결과 기록

## 2026-12-11 세로 화면 3단계 시트 창: 목록→상세 두 단계, 보통 창 폭 맞춤

- `ver5/internal/gui/skin.go`: `renderFrame`이 `safe`가 화면 전체가 아닐 때만 창 틀 위치를 `safe` 안으로 밀어 넣음, `ui_kit.go`에 `safeHeight()` 추가(시트 높이·좁은 목록 창 높이가 펀치홀 밑에서 시작) — 창이 컷아웃을 가리지 않게. 화면 전체가 `safe`면(데스크톱·기준 캡처) 그대로.
- `ver5/internal/gui/ui_kit.go`: `sheetNarrowW`(760)·`sheetNarrow(w)` 신설, `sheetSize()`가 좁은 시트(폭 760 미만)는 높이 제한 720을 풀어 `uiH-16`까지, `endRow`/`closeRow`가 `g.rowSpan`이 있으면 `spanRects`로 단추들을 라벨 폭 비례로 줄 전체 폭에 깔고 `actionLabels` 추가 — 세로에서 아래 단추 줄(닫기·행동)이 왼쪽 빈틈 없이 전체 폭을 쓰도록. 폭 760 이상은 같은 식이라 가로 그대로.
- `ver5/internal/gui/game.go`, `ver5/internal/gui/windows.go`, `ver5/internal/gui/gear_guide.go`: `Game.rowSpan` 필드, `overlayWindow`가 좁은 시트 창에서 `rowSpan=w-32`를 잡았다 풀고, `actionRect`(안내 테두리)도 같은 배치를 따름 — 안내 테두리가 늘어난 단추에 맞게.
- `ver5/internal/gui/officer_window.go`, `ver5/internal/gui/party.go`: 관리 창(`partyWindow`)이 좁으면 목록 → 상세 두 단계(`partyView.detail`, 창을 열 때 목록으로), 상세는 `‹ 목록` 단추 + 이름 + 탭 줄이 한 줄, 한 명만 학습 중이면 바로 상세; 표 보기에서 장수를 누르면 상세로; 소지품은 표 아래에 물건 설명 카드(`belongingsTab`) — 폭 ~638에서 두 칸을 나눌 수 없어서.
- `ver5/internal/gui/equipment_window.go`: 장비 창이 좁으면 슬롯 셋을 위에 가로로, 고른 칸의 장비 목록을 가운데, 고른 장비 설명을 아래에(`slotRect`/`listR`/`top`) — 세 칸을 못 나눠서 세로로 쌓음(높이가 넉넉).
- `ver5/internal/gui/deputy_window.go`: 부관 창이 좁으면 후보 표 아래에 고른 후보 설명(`tableR`/`top`) — 위와 같은 까닭.
- `ver5/internal/gui/unit_window.go`: `unitHead`가 좁으면 부관 가중치 줄·부관 안내 문장을 얼굴 아래 줄로 내림 — 폭 ~606에서 글자가 잘리던 것.
- `ver5/internal/gui/insu.go`: 인수 고르기(`insuPicker`)가 좁으면 장수 표 아래에 카드.
- `ver5/internal/gui/windows.go`: 폭 776 미만(세로 폰)에서 시트가 아닌 창의 폭을 `uiW-40`(바탕 틀이 화면에 딱 맞게)으로 줄이고, 장면 이동·지난 이야기·병력일람은 높이/폭을 키움; 설정 줄을 `settingsRows`/`settingsSetter`로 나누고 `choiceRow`가 선택지가 안 들어가면 여러 줄(`choiceLines`, `choiceLineH`)로 접으며 높이를 돌려줘 창 높이가 따라 늘어남, 조작 안내 문구 줄바꿈 — 가로에서는 한 줄이라 그대로.
- `ver5/internal/gui/save_window.go`, `ver5/internal/gui/waypoints.go`, `ver5/internal/gui/chronicle.go`, `ver5/internal/gui/shop.go`: 좁으면 저장·불러오기 표 열 폭 줄임, 장면 이동은 설정을 목록 아래로·안내문 줄바꿈, 지난 이야기는 그래프 위·상세 아래(지도 생략), 상점은 합계를 개수 단추 위 한 줄로 — 글자·단추가 겹치거나 잘리던 것.
- `ver5/internal/gui/uidemo_portraitsheets.go`(신설), `ver5/internal/gui/portrait_sheets_test.go`(신설): `portrait-sheets`(관리 목록→상세 탭들→표→소지품→인수 고르기→장비 창→부관 창)·`portrait-unit`(부대 상세 네 탭·부관·장비)·`portrait-windows`(설정·메뉴·저장·불러오기·난이도·지난 이야기·장면 이동·병력일람·확인·클라우드·시드·전투 목표·특성 모달)·`portrait-shop` 데모와 시트 크기·두 단계 상태·줄 전체 폭·창 안 단추 테스트.
- 결과물: `result/20261211/portrait-mode/stage3/`(세로 캡처, 가로·세로 나란히, 회귀 요약), `ver5/reports/portrait-after/stage3/`(가로 회귀 캡처).

## 2026-12-11 세로 화면 2단계 전투: 위쪽 띠·하단 시트·명령 바·예측 카드·미니맵 겹침

- `ver5/internal/gui/portrait_battle.go`(신설): 세로 전투의 층 — `battleLayers`(맵 보이는 범위·시트 손잡이·끌어 정한 높이·미니맵 확대), `hudTabsHeight`(세로 탭 줄은 `touchH`), `battleLayered`/`battleBias`(카메라가 보이는 맵 영역의 가운데를 잡게), `sheetRoom`/`sheetBodyHeight`/`sheetWindow`(시트 높이 화면의 45%까지·가장자리까지 깔리는 바탕), `drawCommandBar`/`commandBarRects`(취소·공격·병법 ›·도구 ›·대기, 단추 `touchH`), `forecastCard`(전체 폭 예측 카드, 대상·내 부대가 가리면 위쪽 띠 밑), `miniOverlay`/`drawMiniOverlay`(맵 오른쪽 위 겹침 미니맵), `updateSheetDrag`(시트 위 가장자리 끌기, 내리면 접힘), `keepActorInView`(선택·명령 중인 장수가 시트·바에 가리면 카메라를 한 번 올림), `battleHeadRight` — 세로 전투를 위(`battleLeftPanel` 띠)·가운데(맵)·아래(시트 또는 명령 바) 세 층으로.
- `ver5/internal/gui/hud_panel.go`: `battleHUDPanel`이 세로에서는 오른쪽 위 패널 대신 시트만 그림(폭 안전 영역 전체, 바탕은 화면 아래 끝까지, 손잡이 막대, 명령 중엔 `drawCommandBar`가 시트를 덮음), `hudTabRow`가 폭을 받아 세로 탭·접기 단추를 넓게 — 가로는 같은 수식이라 그대로.
- `ver5/internal/gui/hud_corner.go`: `cornerSlot.rim`(안내 테두리), `manageRim`(관리 단추 안내 테두리를 `manageMenu`에서 나눔), 세로 `battleLeftPanel`이 관리·메뉴를 띠의 슬롯으로 합치고 머리줄 오른쪽에 차례·턴(`leftHead`)을 얹음, `leftPanel`이 `leftBottom`을 기록.
- `ver5/internal/gui/command.go`, `ver5/internal/gui/menu_panel.go`: `drawMenuAt`의 병법·도구 목록 그리기를 `drawSubMenu`로 나눠 세로에서는 명령 바 위 전체 폭으로 펼침(`panelBounds`가 맵 보이는 범위, `panelRowH`로 행 `touchH`, 설명 줄 폭은 패널 폭에 맞춤), `drawMenu`는 세로에서 명령 바에 맡김, `forecast`는 세로에서 전체 폭 카드 — 엄지가 닿고 유닛을 가리지 않게.
- `ver5/internal/gui/{portrait_view.go,camera_pan.go,hud.go,battle_log.go,game.go}`: `mapView`에 전투 층 추가, `panTo`가 `battleBias`로 보정, 미니맵은 세로에서 첫 탭이 확대·다음 탭이 카메라 이동(`miniPx`가 작게/크게), 쪽지·토스트·`brief` 카드가 층을 피함, 상세 탭 단추 세로 폭, 로그 손잡이는 세로에서 시트 끌기가 맡음 — 가로 그리기는 한 픽셀도 바꾸지 않음(회귀 캡처로 확인).
- `ver5/internal/gui/uidemo_portraitbattle.go`(신설), `ver5/internal/gui/portrait_battle_test.go`(신설): `-ui portrait-battle` 데모(선택→이동→명령 바→병법·도구 목록→예측→타격→시트 탭·접기·미니맵 확대→진영 종료 질문→적 차례)와 명령 바·시트·예측 카드·미니맵·맵 보이는 범위·카메라 보정 사각형 테스트.
- 결과물: `result/20261211/portrait-mode/stage2/`(세로 캡처, 가로·세로 나란히 비교, 회귀 요약).

## 2026-12-11 세로 화면 1단계 장면·탐험: 세로 대화 상자, 위쪽 띠·아래쪽 바, `mapView`

- `ver5/internal/gui/dialogue_box.go`: `dialogueLayout`에 `textTop`·`tall`을 더하고 `tallDialogueBox`(세로: 좌우 30을 뺀 폭, 높이 화면의 26%, 글자 `boxFont` 그대로, 초상 150이 상자 왼쪽 위에 걸치고 이름표는 그 오른쪽, 상자는 늘 전체 폭)를 추가, `dialogueFit`·`drawDialogue`가 `textTop`을 쓰고 세로면 초상·이름표를 새 자리에 그림, 맨 나레이션 글자는 `safe.Max.Y` 위 — 세로에서 글자 수가 늘고 초상이 글자를 가리지 않게. 상자 무늬·진영색·테두리는 `drawBoxBody` 그대로(가로 출력 동일).
- `ver5/internal/gui/portrait_view.go`(신설): `g.mapView()`(위 띠와 아래 층 사이의 보이는 맵 사각형, 가로는 화면 전체)와 `g.mapBias()`(그 가운데를 화면 가운데로 맞추려는 카메라 보정, 가로 0) — 카메라가 대상을 맵이 보이는 영역의 가운데에 두게.
- `ver5/internal/gui/{scene.go,windows.go}`: `sceneCam`·`keepInView`(정지 구역 판정)·`focus`가 `mapBias`를 쓰고, `bubble`·`bubbleRect`는 `bubbleSize`(세로에서 말풍선 폭을 화면의 70%로 제한)를 쓰며 탐험 중 세로 말풍선 바닥은 아래쪽 바 위 — 인물이 위 띠·대화 상자 밑에 가려지지 않게.
- `ver5/internal/gui/{hud_corner.go,game.go}`: 세로 `leftPanel`을 안전 영역 폭-24의 띠로 하고 머리줄에 파티 요약(`leftNote`)을 얹으며, 세로 탐험에서는 오른쪽 패널 대신 화면 아래 안쪽에 `관리`·`메뉴` 큰 단추 바(`exploreBar`, `touchH` 이상)를 둠(장면에서는 오른쪽 패널을 숨김). `cornerButtons`의 단추 그리기를 `manageMenu`로 나눠 두 곳이 같이 씀 — 세로 3층 배치.
- `ver5/internal/gui/scenario.go`: `클릭: 넘기기` 글자가 안전 영역을 따름.
- `ver5/internal/gui/orientation_test.go`: 세로 대화 상자가 안전 영역 안에 있는지, `mapView`·`mapBias`·아래 바 자리 테스트.
- `ver5/internal/gui/uidemo_zz_tmpcutoff.go`(임시): `-ui zz-cutoff -stage all|노드,…`로 모든 장면 노드의 줄마다 이름 있는 인물이 보이는 맵 밖에 나가는지 출력 — 세로에서 잘리는 장면 목록(`result/20261211/portrait-mode/stage1/cutoff-scenes.md`)용.

## 2026-12-11 세로 화면 0단계 기반: 방향 무관 base, 안전 영역, 화면 방향 설정·Android 브리지

- `ver5/internal/gui/skin.go`: `fit`의 `base`를 `min(긴변/Width, 짧은변/Height)`로 바꿔 가로·세로가 같은 값을 갖게 하고(가로는 이전과 동일), 전역 `portrait`·`safe`(UI px)와 `SetSafeArea`(기기 px, 잠금 저장)·`setSafe`·`setPortrait`·`g.reoriented()`(방향이 바뀌면 드래그 상태 종료)를 추가, `renderFrame`이 `portrait`/`safe`도 저장·복원, `uiBounds`는 안전 영역을 반영 — 세로 배치와 펀치홀 회피의 기반.
- `ver5/internal/gui/{scene_edit_ui.go,hud_panel.go,hud_corner.go,deployment.go,battle_log.go,dialogue_box.go}`: 장면 편집기 안팎 전환 시 `portrait`/`safe` 저장·복원, `hudTop()`·패널 좌우 12 여백·아래 여백·대화 상자(글자·초상·아래 여백)가 `safe`를 따르게 함 — 글자·버튼은 컷아웃을 피하고 바탕은 끝까지(가로 데스크톱은 안전 영역 0이라 출력 동일).
- `ver5/internal/storage/storage.go`, `ver5/internal/gui/windows.go`: `Settings.Orientation`(`""`·`portrait`·`auto`)과 검증, 휴대폰(touchUI)에서만 설정 창에 `화면 방향 [가로][세로][자동]` 줄과 높이 +64 — 세로 지원의 설정 진입점.
- `ver5/internal/gui/{android_bridge.go,game.go}`, `ver5/mobile/mobile.go`: `AndroidSetOrientation`, `PlatformBridge.SetOrientation`, `mobile.SetSafeArea`, `Update`가 마지막으로 보낸 값과 다르면 방향 요청 — 시작·불러오기·설정 변경을 한 곳에서 Android로 전달.
- `ver5/android/AndroidManifest.xml`, `ver5/android/src/com/orca/srpg/ver5/MainActivity.java`: `configChanges`에 `screenLayout|smallestScreenSize`, `SHORT_EDGES` 컷아웃 모드, 인셋 리스너(컷아웃·제스처 중 큰 값)→`Mobile.setSafeArea`, `setOrientation`(SENSOR_LANDSCAPE/SENSOR_PORTRAIT/FULL_USER)과 `SharedPreferences` 저장, `onCreate`에서 `setContentView` 전에 적용 — 펀치홀까지 그리고 설정대로 회전.
- `ver5/internal/gui/uidemo.go`, `ver5/cmd/_uidemo/main.go`, `ver5/cmd/_uidemo-vm/main.go`: `-safe l,t,r,b`(기기 px) 플래그와 컷아웃 모양 검은 원 — 데스크톱에서 겹침을 눈으로 확인.
- `ver5/internal/gui/orientation_test.go`, `ver5/internal/storage/storage_test.go`: `fit`의 방향·base·안전 영역 변환, `Orientation` 검증 단위 테스트.

## 2026-12-11 가상모드 40v 남양 돌파전 구현, 후음(이통) 초상·남양성 관청 맵 신설 및 난이도 캘리브레이션

- `tools/illustrations/portraits/fullbody/houyin.png`, `tools/illustrations/portraits/houyin.png`, `ver5/assets/graphics/portraits/houyin.png`, `ver5/assets/data/characters_story.json`: 남양 의병장 후음(실은 42v 관도에서 정체를 드러내는 위장 장수 이통)의 수묵 담채 전신·상체·`256×256` 게임용 초상화(`codex-image` 스킬로 재제작해 `4-ink-wash.png` 화풍과 정합) 및 캐릭터 데이터(`heavy_infantry`, `discipline`·`composure`·`bodyguard`) 추가.
- `ver5/tools/mapgen/layouts/hero/map40v.txt`, `ver5/assets/scenario/hero/maps/map40v.json`: `24×40` 남양 분지 자연 지형 종단 돌파 맵 신설 — 남쪽 한수 도하점, 백하·당하 지류와 여울·다리, 불규칙한 복우산맥·구릉·황무지·숲·촌락 사이에 번성(서남)·신야성(중동)·남양성(북서)을 S자로 배치하고, 번성·신야성 좌우에 직교 울타리(목책)와 방어 진영을 둘러 정면/진영 돌파를 유도.
- `ver5/assets/graphics/maps/S_nanyang_hall.json`, `ver5/assets/graphics/index.json`: 전후 후음 대면용 남양성 관청 전용 장면 맵 신설 및 등록.
- `ver5/assets/scenario/hero/{story40v.json,explore40v_xiangyang.json,stage40v.json,scenario.json}`, `ver5/assets/scenes/ch40v.json`: 조조 사망·조비 황제 등극과 예주·서주·남양 봉기 급보 도입부(`S_jiangling`), 양양성 출진 탐험(`S_xiangyang`), `B40V 남양 돌파전`(유비·관우·제갈량 필수, 장비·법정·장임·왕평 장안 압박 제외, 번성 조인→신야 만총·조홍→남양 포위 서황·조순 호표기, 남양성 후음 동맹 수비, 비강제 `관우 vs 서황` 일기토, 14턴 속공 보조목표), 전후 남양성 관청 후음 대면(`S_nanyang_hall`) 및 `41v 낙양 근교 대회전` 연결 구현. `rule` AI(`hard`) 캘리브레이션 오프셋 `+5`(`Lv65`, 4/5 승, 평균 24.6턴, 목표 중 `+2 ~ +5` 달성).
- 결과물: `result/20261211/40v-nanyang-plan/` (`plan.md`, `map_overview.svg`), `result/20261211/40v-nanyang-impl/` (`report.md`, `battlemap.png`, `explore.png`, `scene_intro_1.png`, `scene_after_1.png`, `b40v_clear.mp4`).

## 2026-12-13 `Excluded` 강제 미출전 장수 +1레벨 보정 및 `mustFlee` 단독 돌진 가드

- `ver5/internal/autoplay/prep.go`: `sortie()`에서 `st.Excluded` 장수에 묶인 부관을 자동 해제(`undeputy`)하고, `st.Excluded` 장수를 출진 후보 및 군주 강제 포함에서 제외하도록 수정 — `Excluded` 장수가 `deploy` 명단에 섞여 `deploy`가 거부되면서 `B35V` 등에서 `Required` 3명만 출전하던 버그 수정. 수정 후 가상 루트 40스테이지(`B01~B40V`, `hard`) `completedeep` 최초 완클(`seed 202·203` 40/40 완주, 보조목표 `23/30`, `B28V`·`B35V`·`B37V`·`B38V` 보조목표 100% 달성) 확인(`result/20261213/b35v-diagnosis/report.md`).
- `ver5/internal/core/{engine.go,excluded_level_test.go}`: 전투 승리 시 스테이지 `Excluded` 목록으로 출전이 강제 차단된 아군 장수에게 스테이지당 `+1`레벨(+특성 포인트)을 자동 보정(`raiseTo`)하도록 추가 및 단위 테스트 작성 — 후반부 다전선 교차 진행 시 장기 미출전 장수의 레벨 낙후를 방지하되, 이탈 복귀(1.5레벨/판)보다 낮춰 다수 제외 장수의 과성장을 억제하기 위함.
- `ver5/internal/ai/{subgoals.go,eval.go}`: 다중 구역 점령(`len(mustFlee) > 0 && len(open) >= 2`) 시 비핵심 아군을 `open[0]`에도 분산 배치해 `mustFlee` 핵심 장수의 단독 돌진을 방지하고, 비탈출 구역 점령 중(`!sub.goalLeaves`) 핵심 장수의 2턴 웨이브 위험 평가와 적 사거리 진입 가산 억제를 유지하도록 수정.
- 검증(`result/20261213/excluded-lv-and-b28v-guard/report.md`): 가상 루트 `completedeep` OOD 4시드(`hard`, `-resortie`) 기준 `B28V` `1/4 → 4/4`, `B33V` `0/1(20패) → 4/4(3시드 1트)`, `B34V` `4/4(전원 1트)` 돌파 확인.

## 2026-12-10 `B28V`·`B25V` 보조목표 밸런스 조정 및 `B31R` 낙봉파 방통 전사 오프닝 컷신 추가

- `ver5/assets/scenario/hero/stage28v.json`: 서·북·동 창고 3곳의 1턴 대기(`since>=1`, `turnstart:ally`) 조건을 제거해 즉시 점령으로 변경하고, 호표기 등장(`spawn-hubao`)을 `round>=8` → `round>=13`(12턴 제한), `wave-hubao`를 `round>=15`, `msg-turn11`을 `round>=11`, `TurnLimit`을 `16` → `20`으로 조정 — 7턴 내 32칸 이동+대기 점령의 물리적 극악 조건을 해소하기 위함.
- `ver5/assets/scenario/hero/stage25v.json`: `TurnLimit`을 `20` → `30`으로 확대 — 조조 격파 보조목표 달성 여유 확보(`B26V`는 `TurnLimit=0` 15턴 방어전, `B29R`은 12턴 유지).
- `ver5/internal/content/battle_events.go`, `ver5/internal/core/{types.go,battle_events.go}`, `ver5/internal/gui/cutscene.go`, `ver5/assets/scenario/hero/{stage31r.json,stage02.json}`: 컷신 전용 `strike` 단계(`Kind: "strike"`, `Unit` → `By`)를 추가해 실제 전투 공격과 동일하게(숫자·경험치 제외) 대상 조준(`face`)·활/검 효과음(`shoot`/`swing`)·화살 투사체(`arrow`) 비행·정확한 착탄 시점 타격 이펙트(`slash`)·피격음(`hit`)·흔들림(`shakeT`)·백색 플래시(`flash`)·`hit` 모션이 재생되도록 구현하고 `B31R`(낙봉파 연노 일제 사격)과 `B02`(영천 전투)에 적용 — 컷신 공격에 화살·피격 이펙트·효과음·타이밍이 빠져 어색하던 문제 해결.
- `ver5/internal/gui/game.go`: `replayOpening()`이 `g.sync(final)` 직후 오프닝 이벤트 중 `damage`·`retreat`·`cutscene` `fall`/`leave` 대상 유닛을 `v.gone = false`, `v.dying = -1`, `v.shownHP = v.maxHP`로 되감도록 수정 — 오프닝 컷신에서 전사·이탈하는 유닛(방통 등)이 컷신 시작 전부터 화면에서 사라지던 버그 수정.
- `ver5/assets/scenario/hero/stage31r.json`: 별동대(`Area 2`)를 낙봉파 샛길 동쪽 입구 `(21..22, 18..20)`에 배치하고 `luofengpo-ambush` 시작 이벤트에 방통·위연 소로 진입(`move`) → 장임 `(10,19)→(14,19)` 돌출 및 연노병(`repeating_crossbow`, `ambush-xbow`) 4기·복병 출현 → 연노 일제 사격(`play: attack`×2) → 방통 피격(`play: hit`, `damage 99`)·유언(`face SE`)·쓰러짐(`fall`)·전사 이탈(`remove`) 컷신 추가 및 `_facecheck`·게임 화면 캡처 검증(`result/20261210/b28v-b25v-b31r-tuning/`).

## 2026-12-10 `completedeep` 보조목표 올클 AI 구현·학습 및 7유형 범용 파서 보강

- `ver5/internal/ai/{subgoals.go,eval.go,weights.go}`: 전체 37개 보조목표를 7개 범용 유형(`kill`, `protect`, `duel`, `reach`, `avoid`, `defend`, `rush`/`hold`)으로 자동 분류하도록 `!flag:at:ally`(진입 금지 `avoidAreas`), `!defeated:ally`(전원 보호), `flag:at:ally`(구역 도달), `flag:at:enemy`(도착 전 `noKill` + 후퇴 트리거 일기토), `!flag:at:<specific_enemy>`(`killUrgent`), 3+ 구역 병렬 속공을 보강하고 보조목표 전용 가중치 6종을 `ai.Weights`에 추가 — 스테이지 데이터 무변경으로 보조목표 전량 달성 기반을 구축하기 위함.
- `ver5/internal/ai/{complete_weights.go,complete_weights_test.go,context_weights.go}`, `ver5/internal/autoplay/prep.go`: 32차원 입력(판세 24 + 보조목표 8유형)과 30차원 출력(기본 24 + 보조목표 가중치 6)을 예측하는 `CompleteWeightNet`을 구현하고 `SubPlayer.CompleteNet`에 연결 — 기존 `basicdeep`(`ContextWeightNet`)과 분리된 보조목표 특화 모델을 지원하기 위함.
- `ver5/cmd/_autoplay/main.go`, `ver5/cmd/_aideep/{main.go,complete.go}`, `ver5/docs/tools-ai-complete-deep-weights.json`: `-player completedeep` 및 `_aideep -mode complete` Disjoint CEM 학습·OOD 10시드 검증 파이프라인 추가 — 정사 34스테이지 OOD 10시드 기준 완클 `10/10`, 보조목표 `195/260 (75.0%)`(기존 `basicdeep` `56.9%` 대비 `+18.1%p`), Trim8 재도전 `14.12` 달성 및 B23 이후 병목(`B29R`, `B31R`, `B25V`, `B28V`) 리플레이 진단 완료(`result/20261210/completedeep-subgoals-ai/report.md`).

## 2026-12-10 Autoplay / Core / AI CPU·Heap 최적화 및 Go PGO(`default.pgo`) 적용

- `ver5/internal/core/{read_cache.go,engine.go,equipment_advice.go}`: AI 결정 구간용 참조 카운팅 읽기 캐시 `BeginReadCache()`(`fxOf`·`traits`·`skills`·`Threat`·`Observe` 캐싱, 포인터 일치 검증), 무할당 `codeError` 기반 `fail(code)`, `[32]string` 스택 버퍼 기반 `traits`·`skills` 구현.
- `ver5/internal/core/{rules.go,api.go}`: `Ranges`·`Threat`·`FogVisionCells`의 `copyOf(*v)`(JSON 직렬화)를 값 복사 `u := *v`로 교체하고, 평탄 그리드 `reachStopIndices` 및 `[]bool`/`[]uint8` 스캔 기반 `Threat`·`Ranges`로 개편.
- `ver5/internal/ai/{ai.go,eval.go,tactics.go,route.go}`, `ver5/internal/autoplay/run.go`: `walkingFromWith` BFS 큐 `sync.Pool` 재사용, `evaluator.reaches` 평탄 `cellSet` 전환 및 `BeginReadCache()` 연결.
- `ver5/cmd/_autoplay/default.pgo`: `B09`+`B39V` 병합 CPU 프로파일(37 KB) 배치로 PGO 자동 적용 — `B39V` 순수 전투 **10.3s → 3.4s (3.0×)**, `B09` 캘리브레이션 `-par 4` **5s → 2s (2.5×)**, 힙 객체 **−59%**, 트레이스 SHA-256 100% 동일.
- 결과물: `result/20261210/autoplay-cpu-heap-pgo-opt/summary.md`.

## 2026-12-10 `_autoplay` 딥러닝 플레이어(`-player deep`) 연결 및 `B39V` 말릉 공방전 80% 승률 캘리브레이션·영상 업로드

- `ver5/cmd/_autoplay/main.go`: `-player deep` 옵션과 `-weight-net`(기본 `docs/tools-ai-deep-weights.json`) 플래그를 추가해 `autoplay.RulePlayer.WeightNet`(`ContextWeightNet`)으로 `calibrate`·`trace`를 직접 실행할 수 있도록 연결 — 새로 학습된 신경망 가중치 기반 플레이어로 스테이지 적정 레벨 측정 및 리플레이 녹화를 지원하기 위함.
- `result/20261210/39v-moling-impl/{report.md,B39V_deep_lv61_720p.mp4}`: `B39V`(가상 `hard`) `deep` 캘리브레이션 결과 **기준 Lv58 → `+3` (Lv61, 5/5 승, 평균 19.8턴; 기존 `rule` `+10` Lv68 대비 −7레벨)** 확보 및 Lv61 15턴 클리어 720p 30fps 영상 생성·Google Drive 업로드.

## 2026-12-10 적벽대전(`S_chibi_wreck`, `map_redcliff`) 난파선·표류목 소품 추가

- `ver5/tools/scene_maps/chibi_wreck.py`, `ver5/assets/graphics/maps/S_chibi_wreck.json`: 적벽 부서진 선단 씬 맵의 배 5척을 반파된 배(`wreck_boat_half`)로 교체하고, 부서진 갑판 사이 수로에 표류 판자(`drift_planks`) 8개 추가.
- `ver5/assets/data/game.json`, `ver5/internal/content/map_graphics.go`: `Structures.x`(장애물)의 `Grounds`에 `w`(물)를 추가(`gdislw`)하고, `SmallTiles` 생성 시 `wx-` 셀은 지면 글리프 `'~'`(물)를 유지하도록 보정해 물 위 장애물 아래에 불필요한 흙섬 둑이 생기지 않게 처리.
- `ver5/assets/scenario/hero/maps/map_redcliff.json`, `ver5/internal/gui/uidemo_beacon.go`: `B27R` 적벽 전투 맵 안쪽 수역 12곳(서쪽·남쪽·동쪽 강물, 유닛·퇴로 비간섭 위치)을 이동 불가 장애물(`wx-`)로 지정하고 `wreck_boat_half`·`drift_planks` 배치(외곽 수역 8개 포함 총 20개 `Props`) 및 `redcliff-props` 확인 데모 카메라 조정.
- 결과물: `result/20261210/redcliff-wreck-props/` (`summary.md`, `chibi_wreck.mp4`, `redcliff_inner.mp4`).

## 2026-12-10 수송(Transport) 1안 도트 기반 비취 청룡 기류 및 줌아웃→추적→줌인 카메라 구현

- `ver5/internal/gui/effects.go`: 수송(`heal_orb`) 이펙트를 도트 스프라이트 파츠(`spell_transport_orb`, `heal_mote`, `spell_transport`)와 수학적 기하 조합으로 개편 — 역회전 이중 팔괘 시전진(`transport_cast`), S자 사인 리본 + 3D 금빛 이중 나선 + 지면 빛 그림자(`transport_flight`), 착탄 8엽 장미곡선 연꽃 파문 + 황금각 상승 입자 추가.
- `ver5/internal/gui/{camera_pan.go,player.go,ai_view.go}`: `panZoomTrack` 줌아웃→궤적 추적→줌인 카메라 워크 추가 및 원거리 `heal_orb` 시전 시 시전자 포커싱 후 비행 추적 적용.
- `ver5/cmd/_uidemo`: `f3970a99`에서 삭제된 `_uidemo-vm` guest 패키지 복원.
- 결과물: `result/20261210/transport-jade-ribbon-impl/` (`summary.md`, `transport_ingame.mp4`, `transport_ingame_sheet.png`).

## 2026-12-10 전체 테스트 실패 핵심 버그 일괄 수정

- `ver5/internal/core/engine.go`: `spawn`/`spawnDeputy`에서 `PlannedTraits`가 `nil`일 때 non-nil 포인터(`&held`)를 할당해 세이브 JSON 라운드트립이 깨지던 버그 수정(`held != nil`일 때만 대입).
- `ver5/internal/core/api.go`: 세이브 검증 4곳(`stage.Enemies`·이벤트 스폰·`u.Faction`·`s.Turn`)에 제3세력(`"third"`) 지원 추가(`B28R` `CorruptSave` 해결).
- `ver5/internal/content/stock.go`: `telling(act)`로 `2막/3막` 연의·가상 루트를 일반화하여 루트 간 상점 신상품(`explore29v_xiangyang/weapons_steel`) 충돌 버그 수정.
- `ver5/internal/gui/editor_ui.go`: 에디터 장수 선택 팝업의 병종 필터 버튼을 한 줄 8개 자동 줄바꿈으로 변경해 서생 계열 9개 병종 오버플로 버그 수정.
- `ver5/assets/scenario/hero/story33r.json`: `c33r-end`를 제거하고 `c33r-z08`을 `c34r-start`로 연결(`B34R` `InvalidDeployment` 및 `c34r` 단절 해결).
- `ver5/assets/data/characters_story.json`: `guojia`·`liuye`·`wuyi`·`zhuling` 선행특성 위반 수정(`TraitAt` 이동), `liupi`·`xusi`·`fangong`·`huangfusong` 병종 중복 특성 제거, `fan_elder`·`yanghuai`·`gaopei` `Look.NoPortrait: true` 추가.
- `ver5/assets/graphics/maps/`: `S_jiameng_pass.json`·`S_yangping_pass.json` 고지대 겹침 산 프롭 제거 및 19개 v2 씬 맵 정규 포맷 재인코딩.
- `ver5/assets/scenario/hero/explore*.json`: `explore33v_camp` `mizhu` `Whereabouts` 추가, `explore34r` 미합류 `Whereabouts` 정리, `PopulationNote` 9건 정비, 전시 시가지 5개 불필요 `Lord` 제거.
- `ver5/internal/{core,content,autoplay,gui}/*_test.go`, `ver5/internal/sprite/testdata/units/*.png`: 테스트 코드 버그 및 3막/개편 반영 노후 기대값 갱신, `golden.py`로 스프라이트 기준 PNG 재생성.
- `ver5/assets/graphics/portraits/cutin/xuhuang.jpg`: 고해상도 원본(`tools/illustrations/portraits/candidates/xuhuang-axefix-new.png`, 1254×1254)에서 얼굴 중심으로 `560×214` 일기토 컷인 생성(`TestDuelCutInPortraitsExist` 통과).
- `ver5/assets/scenario/hero/stage{12,21,28r,29r,32r,32v,33r,33v,34r,34v,35v,36v,37v}.json`: 일기토 16건(기존 2건 합수 조정 + 3막 신규 14건 공방 리듬·중간 대사·결착 연출 전면 보강)을 `max(5, 30 - 무력 차)` 규칙에 맞춰 보강(`internal/duel` 전체 통과).
- `ver5/internal/content/{content.go,randomize.go,purity_test.go}`, `ver5/internal/gui/{effects.go,player.go,field_snowprints.go}`, `ver5/assets/data/{items.json,skills.json}`: `Item.Owner`·`Skill.VFX`·`unitVis.mounted` 기반 데이터 주도로 하드코딩 ID(`pangtong`, `pangtong_manual`, `transport`, `cavalry`, `chariot`) 제거 및 `uidemo_*.go` 데모 하네스 예외 정리(`TestEngineSourceNamesNoGameContent` 통과).
- 결과물: `result/20261210/fix-full-test-failures/report.md`, `editor_after/frame-0030.png`.

## 2026-12-10 책략방어(-50%) 상향 및 책략피해감소 → 책략회피(-30%p) 개편

- `ver5/internal/content/vocab.go`: `StatusEffects["magic_guard"]`의 `FxMagicWard` 값을 `0.2`에서 `0.5`로 상향 — 지력 감쇄 강화(`40/110`) 이후 책략 방어 버프의 체감 가치를 확보.
- `ver5/assets/data/traits.json`, `ver5/assets/data/skills.json`, `ver5/assets/data/equipment.json`: `adaptable`(책략방어), `commission_magic`(교변), `commission_magic_cross`(교변 확산), `silver_armor`(백은갑옷)의 설명을 `책략 피해 −50%`로 갱신; `magic_ward` 특성의 이름을 `책략회피`로, 효과를 `spell_ward: 30`(적의 책략 명중률 −30%p)으로 개편.
- `ver5/internal/core/traits_test.go`: `named_guard_reduces_only_its_damage_kind`의 `magic_guard` 기대 배율을 `0.8`에서 `0.5`로 갱신.
- 결과물: `result/20261210/magic-guard-and-evade/summary.md`.

## 2026-12-10 공격 책략 대상 지력 감쇄 감소폭 조정 (`40 / 110`)

- `ver5/assets/data/game.json`: `Rules.MagicWardSpan`을 `150`에서 `110`으로 변경(`MagicWardFrom: 40` 유지) — 지력 30~40대 일반 병사 및 저지력 장수의 책략 취약성은 유지하면서, 부관 등으로 지력 60~80대 및 90대로 올라갈수록 책략 피해 감소 체감(지력 10당 6.7% → 9.1%, 지력 95 기준 50% 감소)을 강화.
- 결과물: `result/20261210/magic-ward-span-110/summary.md`.

## 2026-12-10 가상모드 봉화대 불 위치 수정 및 3안 확정 반영

- `ver5/internal/core/api.go`: `FogVisionCells()`에서 점화된 봉화대(`B` + `F`/`L`) 주변 맨해튼 거리 3타일 이내의 안개를 걷히도록 시야 보정 추가.
- `ver5/internal/gui/{field.go,field_native.go,field_state.go,uidemo_beacon.go}`: 말릉 공방전(`map39v.json` `uBF`)과 육구 안개전(`stage37v.json` `L`) 봉화대(`B`)에 **3안(봉화 전용 굵은 불꽃 + 높은 연기 기둥, 화로 좌표 `dy = -27` 보정)**을 기본 렌더링(`beaconStyle == 0`)으로 확정 반영하고, `×4` 확대 `_uidemo-vm` 데모(`beacon-b39v`, `beacon-b37v`, `beacon-opt1..3`) 추가.
- 결과물: `result/20261210/beacon-fire-position/` (`summary.md`, `b39v_final_x4.mp4`, `b37v_final_x4.mp4`, `b39v_before_x4.mp4`, `proposal1..3_*_x4.mp4`).

## 2026-12-10 배치 병렬 메타·밸런스 최적화 CLI(`_metaopt`) 및 `meta-balance` 스킬 추가

- `ver5/cmd/_metaopt/main.go`: `rule` AI 기반 10시드 절사평균(`Trim8Score`, 최소·최대 1개 제외)으로 복수의 특성·부관·전직 운영 제안을 한 번에 병렬 평가하는 CLI 구현 — `content.Data` 기반 장수/특성/병종 ID 사전 검증, 기준선 스테이지 스냅샷 분기, 4시드 조기컷(`-screen 4 -cut 25`), 상위 2개 개선안 자동 조합(`-combine`), 병목 리포트 및 `best.json` 자동 갱신 지원.
- `.agents/skills/meta-balance/SKILL.md`: 에이전트가 병목 분석 후 5~8개 가설을 배치 제안하고 `_metaopt`로 검증·반복하는 밸런싱/메타 최적화 스킬 추가.
- 결과물: `result/20261210/meta-balance-skill/` (`report.md`, `base.json`, `round1.json`, `round1.log`, `best.json`).

## 2026-12-10 진도(`chendao`) 특성 개편 (`호위`·`반격강화`·`결사`)

- `ver5/assets/data/characters.json`: `chendao`의 `Traits`·`Learn`을 기존 `physical_ward`·`discipline`·`bodyguard`에서 `bodyguard`·`counter_boost`·`do_or_die`로 변경 — 같은 `guards` 병종인 미방(`mifang`)과 수동 탱킹 특성이 겹치는 문제를 해소하고, 아군 호위·반격 및 위기 시 결사 반격 특화 정예 호위무장으로 개성 부여.
- 결과물: `result/20261210/chendao-traits-update/summary.md`.

## 2026-12-10 Cloudflare Workers + D1 클라우드 세이브 백엔드 및 자동 동기화 구현

- `ver5/tools/cloudsave/{wrangler.toml,package.json,tsconfig.json,src/index.ts,README.md}`: Cloudflare D1(`srpg-cloud-saves`, `45f2ffa3-e121-4647-972d-e39cb328f82c`) 기반 세이브 저장·조회·삭제 Worker(`srpg-cloudsave`) 구현 및 배포(Google OAuth ID 토큰 검증 및 개발용 `DEV_AUTH_TOKEN` 지원).
- `ver5/internal/cloudsave/{cloudsave.go,cloudsave_test.go}`, `ver5/internal/storage/storage.go`: 수동 슬롯(`1..10`)과 시나리오 자동저장(`auto-scenario1..10`)만 동기화하고 매 턴 전투 자동저장(`auto-battle*`)은 제외하는 클라우드 동기화 클라이언트·단위 테스트(`httptest`) 및 `storage.OnSave` 비동기 업로드 훅 추가.
- `ver5/internal/gui/{cloud_sync.go,android_bridge.go,save_window.go,game.go,windows.go}`, `ver5/internal/cloudsave/oauth.go`, `ver5/mobile/mobile.go`, `ver5/android/{AndroidManifest.xml,src/com/orca/srpg/ver5/MainActivity.java}`: 타이틀 화면 `이어하기` 위 별도 디자인 `클라우드 저장` 버튼, 인증 동의 확인창(`예`/`아니오`), 자체 ID/PW(`^[a-zA-Z0-9_-]{3,32}$`) 로그인·회원가입 모달(`cloud_login`), Android 네이티브 `EditText` 입력창 브리지, Google OAuth PKCE 로그인·계정 연동(Android 딥링크 `com.orca.srpg.ver5:/oauth2callback` + PC 루프백), 불러오기 창 `클라우드 동기화` 버튼 및 Android `INTERNET` 권한 추가; Worker(`srpg-cloudsave`) D1 `accounts` 테이블 및 `/v1/auth/{register,login,google-exchange,link-google}` 엔드포인트 배포.
- `ver5/docs/cloud-save.md`: Cloudflare Workers + D1 인프라, Google OAuth 클라이언트 ID·SHA-1 설정, 동기화 정책 및 추후 앱 로그인 연동 TODO 정리 문서 작성.
- 결과물: `result/20261210/android-release-build-install/` (`summary.md`).

## 2026-12-10 39v 말릉 공방전 구현 및 난이도 캘리브레이션

- `ver5/tools/mapgen/layouts/hero/map39v.txt`, `ver5/assets/scenario/hero/maps/map39v.json`: `26×22` 말릉 근교 안개전 전술 맵(서쪽 장강 수로, 중앙 유비 본영, `(22,5)` 봉화대, 남쪽 단양 산기슭) 작성.
- `ver5/assets/graphics/maps/S_moling_camp.json`, `ver5/assets/graphics/index.json`: 말릉 근교 유비군 진영 전용 장면 맵 신설 및 등록.
- `ver5/assets/scenario/hero/stage39v.json`: `B39V` 말릉 공방전 구현 — 안개전, 오프닝 `(22,5)` 봉화 스크롤·동맹 보병 경보, 2턴 3방향(육손 수군·반장 중군·감녕 육군) 일제 노출 및 남쪽 `고순`·`관구의`(`guanqiuyi_late`)·단양병 8기 복병, 5턴 `황충`·`방통`(+해군 3)·`위연`(+기병 3) 외곽 복귀, 비강제 일기토 2종(`조운 vs 감녕`, `고순 vs 반장`). `rule` AI(`hard`) 캘리브레이션 오프셋 `+3`(`Lv61`, 4/5 승, 평균 18.0턴, 목표 중 `+2 ~ +5` 달성).
- `ver5/assets/scenario/hero/story39v.json`, `ver5/assets/scenes/ch39v.json`, `ver5/assets/scenario/hero/explore39v_jiangling.json`, `ver5/assets/scenario/hero/scenario.json`: 전투 전 호족 접대·여강 육씨 인연·거짓 항복·유비 결단, 전후 관구의 재회·작별, 육손 강화 협상·`"육가와 손가의 다리"` 거절, 양양·강하 `문빙` 주둔, 강릉 귀환 탐험(육손 분사 소문) 및 `39v` 챕터 연결.
- `ver5/assets/data/characters_story.json`, `ver5/internal/content/officer_palette_test.go`: `gaoshun` 전투 시인성 팔레트(`Look.Palette`) 추가 및 `lowDistinctionOfficerBaseline`에서 `gaoshun|han|chariot` 제거.
- 결과물: `result/20261210/39v-moling-impl/` (`report.md`, `battlemap.png`, `explore.png`, `scene_*.png`, `B39V_clear.mp4`).

## 2026-12-09 3장 단양전투·시나리오·팽성전투 관구의 등장 반영

- `ver5/assets/data/characters_story.json`: 신규 인물 `guanqiuyi`(관구의, `archer`, `sure_footing`·`terrain_footing`, 청년·노년기 초상 `guanqiuyi`/`guanqiuyi_late` 및 `Look.Palette`) 추가.
- `ver5/assets/scenario/hero/stage03.json`: 단양 전투(`B03`) 3턴 도겸 증원(`taoqian-arrives`)의 `troop_archer`(`(0,5)`, `SE`)를 `guanqiuyi`로 교체하고 대사 추가.
- `ver5/assets/scenario/hero/story04.json`, `ver5/assets/scenes/ch04.json`: `c04-start`(단양 · 고순의 마을)에서 관구의가 도겸 일행과 함께 등장하도록 `Cast`/`Beats`/`Nodes` 순서를 맞추고, `c04-peng`(팽성 성문 앞)에서 장세평을 빼고 간옹·수레(`grain_cart_v`)·전령이 남서쪽 화면 밖(`[6,13]`·`[7,13]`·수레 `[6,14]`)에서 자연스럽게 걸어 올라오도록 수정하며, 전령의 깃발·말투 보고(`c04-b2`, 한자 `張` 제거)로 도겸이 장순의 무리임을 알아채도록 대사 보완(`c04-b3`) 및 간옹 `c04-b5` 대사 맥락 정비.
- `ver5/assets/scenario/hero/stage04.json`: 팽성 전투(`B04`) `Party`의 성문 수비 궁병(`(16,12)`, `NE`)을 `guanqiuyi`로 교체하고 개전 대사 추가.
- `ver5/assets/scenario/hero/story05.json`, `ver5/assets/scenes/ch05.json`: `c05-reunion`(팽성 · 싸움이 끝난 들판)에 관구의의 팽성 정착 인사(`c05-gq1`·`c05-gq2`, 유비 호칭 `"관구의 님"`) 추가.
- 결과물: `result/20261209/guanqiuyi-danyang-pengcheng/` (`README.md`).

## 2026-12-09 39v 말릉 공방전 스토리·전투 설계 문서 및 관구의 초상 일러스트 추가

- `ver5/docs/story/_design_39v_moling.md`, `ver5/docs/story/README.md`: 가상모드 39v 말릉 공방전(호족 접대·거짓 항복·5턴 안개 역포위·고순/관구의 복병·육손 강화 협상·문빙 강하 주둔·강릉 육손 분사 소문) 및 신규 인물 관구의(`guanqiuyi`) 설정 문서화.
- `tools/illustrations/portraits/fullbody/guanqiuyi{,_late}.png`, `tools/illustrations/portraits/guanqiuyi{,_late}.png`, `ver5/assets/graphics/portraits/guanqiuyi{,_late}.png`: 단양 출신 궁수 관구의의 청년·장년기(`guanqiuyi`) 및 노년기(`guanqiuyi_late`) 전신 수묵 담채 일러스트 생성 후 상체 크롭·`256×256` 게임용 초상 저장.
- 결과물: `result/20261209/39v-moling-design-and-guanqiuyi/` (`README.md`, `guanqiuyi_comparison.png`, `guanqiuyi_fullbody.png`, `guanqiuyi_late_fullbody.png`, `guanqiuyi_256.png`, `guanqiuyi_late_256.png`).

## 2026-12-09 병법서 신상품 제외 해제, 하비·서주 상점 분리 및 호객꾼 대사/제목 자동 생성

- `ver5/internal/content/stock.go`: `NewStock`에서 `ItemLearnTrait` 제외를 해제하고, `missingStockNames`·`CrierChatter`·`CrierTalk`을 추가해 `Notice: "shop:<id>"` 호객꾼이 아직 언급하지 않은 `NewStock` 상품 제목을 말풍선(`<상품명> 팝니다!`)과 대화 마지막 줄(`새로 들어온 물건은 ... 이오.`)로 자동 생성하도록 개선 — 랜덤 특성 모드에서 병법서 구성이 바뀌어도 이름 안내가 항상 실제 판매 목록과 일치하도록 함.
- `ver5/internal/gui/explore.go`, `ver5/internal/scenegraph/rules.go`: 탐험 말풍선·대화 및 `shopIssues` 검사가 `CrierChatter`·`CrierTalk`를 사용하도록 연결.
- `ver5/assets/data/shops.json`, `ver5/assets/scenario/hero/explore18.json`: 하비 도구점(`xiapi`)을 서주 도구점(`xuzhou`)에서 분리해 하비(`explore18`)에 병법서 4종(`선봉`·`추살`·`기사`·`간접공격면역`)이 신상품으로 잡히도록 수정.
- `ver5/assets/scenario/hero/explore{03,17,18,19_ye,22_xiangyang,31v_chengdu}.json`: 6대 주도 도구점 문 앞에 `도구점 점원` 호객꾼(`Notice: "shop:<id>"`)을 배치하고, 병법서의 공통 용도·제약을 설명하는 대사를 추가(특정 특성명·수치 하드코딩 없음).
- `ver5/internal/content/stock_test.go`, `ver5/internal/core/shop_advert_test.go`: 6대 주도 병법서 신상품·하비/서주 분리·랜덤 특성 모드 호객꾼 자동 대사 검증(`TestCrierAutoLineAdaptsToRandomizedManuals`) 반영.
- 결과물: `result/20261209/manual-shop-criers-and-xiapi-split/` (`README.md`).

## 2026-12-08 8장 평원현(`explore08.json`) 장비와 훈련 현병 배치 일치

- `ver5/assets/scenario/hero/explore08.json`: 평원현 거리에서 훈련 대사를 외치는 `장비@town`(`[1, 6]` → `[1, 7]`, `Face: "SE"`)과 달리 현청 앞(`[33, 15]`·`[31, 15]`)에 떨어져 있던 훈련 대상 `현병`·`현병#1`(`Play: "attack"`, `Face: "NW"`)을 장비 앞 돌바닥 마당(`[5, 6]`·`[5, 8]`)으로 이동해 장비와 마주 보고 훈련하도록 수정하고, 현청 앞 경비 `현병#2`는 현청 입구(`[33, 15]`, `Face: "SW"`)에 배치.
- 결과물: `result/20261208/ch05-pingyuan-zhangfei-soldiers/` (`README.md`, `before/frame-0350.png`, `before/frame-0440.png`, `after/frame-0350.png`, `after/frame-0440.png`).

## 2026-12-09 안개 날씨 시 턴 시작 아군 영향 범위 시야 제한 및 안개 밖 상호작용 차단

- `ver5/internal/core/api.go`: 턴 시작/배치 시 살아있는 아군 전원의 이동·기본 공격·모든 비자신 대상 스킬/책략 도달 범위를 합산하는 `Engine.FogVisionCells()` 추가(전투 규칙·AI 판정은 변경 없음).
- `ver5/internal/gui/field_weather.go`: `Field.SetFogVisionCells` 및 `drawFogShroud`를 추가해 시야 밖 타일을 짙은 안개 장막으로 가리고 시야 범위 타일만 `softDisc` `BlendDestinationOut`으로 부드럽게 걷어내며, 시야 변경 시 직전 안개맵(`fogPrevCells`)과 비교해 새로 걷히는 곳·다시 생기는 곳을 0.45초 smoothstep으로 보간하도록 구현.
- `ver5/internal/gui/{game,player,field,hud,hud_units,command}.go`: `updateFogVision`으로 매 턴 시작(라운드 전환)마다 시야를 1회 계산·캐싱하고, 시야 밖 적 유닛은 클릭·호버·브리프·상세창·미니맵·일람 목록·전체 위협범위(`threatUnion`)에서 즉시 차단하되 전장 출현·소멸 시 `fogFade`(0.30초 알파 블렌딩)로 부드럽게 나타나고 사라지도록 개선.
- `ver5/internal/gui/{field_weather_test,uidemo_weather}.go`: `TestFogVisionBlocksHiddenEnemyInteraction`, `TestFogShroudAndEnemyFadeTransitions` 및 `fog_vision` 데모 추가.
- 결과물: `result/20261209/fog-ally-reach-vision/` (`README.md`, `fog_reach_vision.mp4`, `fog_transitions.mp4`, `frames/`, `frames_transition/`).

## 2026-12-08 랜덤 시드 위치 데이터(`random_seeds.json`) 및 천하도 피커 겹침 개선

- `ver5/assets/data/random_seeds.json`: (1) `province` 레이어를 일관된 14주(`주(14)`)로 정비해 중복 `형남`·`형북`·`사주`를 제거하고, `양주`(강동)와 구별되도록 마초 근거지 량주를 `서량`으로 추가; (2) 춘추전국 고국명 13종(`진·초·제·연·조·위·한·오·월·파·촉·송·노`)을 `고국(13)`(`kingdom`) 레이어로 신설; (3) `macro` 레이어에 `형초`·`영남`(`jing`)을 추가하고 추상어 `고금`을 정리해 모든 권역이 비지 않도록 보완; (4) `city` 레이어를 권역별 핵심 도성 38개로 간추려 최소 `0.73°+` 간격을 확보하고, `landmark` 중복 지명(`당양`, `효정`, `사곡`) 정리 및 `번성`을 전장으로 이동.
- `ver5/internal/gui/seed_picker.go`: 24개 초과 시 라벨을 숨기던 제한을 제거하고 위·아래·오른쪽·왼쪽 4방향 비겹침 배치(`tagCandidates`)와 핀 점 회피를 적용했으며, 그려진 라벨 박스 자체도 클릭/호버 히트박스로 등록해 인접 지명도 쉽게 선택할 수 있도록 개선.
- `ver5/internal/content/randomize_test.go`: 모든 `(Layer, Region)` 조합 비공백 검증 및 동일 레이어 내 인접 좌표 겹침(`0.11°` 미만) 방지 회귀 테스트 추가.
- 결과물: `result/20261208/random-seed-place-cleanup/` (`README.md`, `frames_final/frame-0080.png`, `frames_final/frame-0100.png`).

## 2026-12-08 산악지형보조(`mountain_footing`)에 황무지(`d`) +5% 추가

- `ver5/internal/content/terrain.go`, `ver5/internal/core/rules.go`, `ver5/assets/data/traits.json`, `ver5/internal/core/officer_traits_test.go`: `GroundWasteland = 'd'` 상수를 추가하고 `FxAmbushFactor`(`산악지형보조`)가 `Ambush`·`Highland` 외에 구조물 없는 황무지(`d`)에서도 지형 보정 +5%를 주도록 확장(기습·고지사격 판정은 변경 없음), 특성 설명과 회귀 테스트 갱신 — 지계 책략 보정 지형(`d`, `u`, `U`)을 산악지형보조가 빠짐없이 다루도록 일관성 확보.
- 결과물: `result/20261208/mountain-footing-wasteland/` (`README.md`).

## 2026-12-08 동탁 추격전(`B07`) 비 날씨 적용 및 스토리 장면 날씨·점진 페이드인 지원

- `ver5/internal/scenes/{scenes,check}.go`, `ver5/internal/gui/{field_weather,scene,explore}.go`: `scenes.Scene.Weather` 및 `scenes.Step.{Weather,WeatherFade}`와 `Field.SetWeatherFade`·`SnapWeatherFade`·`weatherIntensity`(smoothstep 0→1 보간으로 입자 수·알파·분위기 색조 점진 전환)를 추가해 스토리 장면에서도 데이터만으로 비/바람/안개/눈을 서서히 시작·강화·해제할 수 있도록 지원 — `c07-march`에서 비가 서서히 내리기 시작해 빗속 추격전으로 자연스럽게 이어지게 하기 위함.
- `ver5/assets/scenario/hero/story07.json`, `ver5/assets/scenes/ch07.json`: `c07-march` 행군 장면의 어색한 후방 연기(`smoke`) 먼지 표현을 제거하고 장비 대사를 밤 행군에 맞게 다듬었으며(`c07-e2`), 조조의 `c07-e9` 직후 `rain:1`(2.5초 페이드인) → `rain:2`(2.5초 강화) 연출과 유비(`c07-e10`)·조조(`c07-e11`)의 빗속 추격 대사를 추가.
- `ver5/assets/scenario/hero/stage07.json`: 동탁 추격전(`B07`)에 `"Weather": "rain"`(화계 피해 −30%, 바닥 불꽃 지속시간 절반)을 적용.
- `ver5/internal/gui/field_weather_test.go`: `TestWeatherFadeRampAndSnap` 추가.
- 결과물: `result/20261208/b07-rain-and-scene-weather/` (`README.md`, `c07_march_rain.mp4`, `c07_march_rain_e9_e11.mp4`, `frames/`, `frames_rain/`).

## 2026-12-08 바람 날씨 속도 절반 하향 및 배속 무관 날씨 시계 고정

- `ver5/internal/gui/field_weather.go`: `drawWind`에 `windTimeScale = 0.5`를 적용해 바람 띠·낙엽·먼지 이동 및 흔들림/프레임 속도를 절반으로 하향하고, `Field.SetWeatherClock(sec)` 및 `Field.weatherTime(clockMS)`를 추가해 날씨 오버레이(비·바람·안개·눈)가 배속과 무관한 별도 실초 시계를 사용하도록 변경 — 2·4·8배속 플레이 시 날씨 효과가 지나치게 빨라 어지럽던 문제와 기본 바람이 너무 빠르던 문제를 함께 해소.
- `ver5/internal/gui/{game,scene,worldmap,uidemo_battlecanvas}.go`: `g.field.Draw` 호출 직전에 `g.field.SetWeatherClock(g.uiSeconds)`를 전달해 1×/2×/4×/8× 배속과 상관없이 날씨가 항상 1배속 속도로 재생되도록 연결.
- `ver5/internal/gui/field_weather_test.go`: `SetWeatherClock` 폴백·우선 적용, 1/2/4/8배속별 `weatherTime` 동일성 및 `windTimeScale == 0.5` 단위 테스트 추가.
- 결과물: `result/20261208/weather-wind-speed/` (`README.md`, `wind_half_speed.mp4`, `frames/frame-0030.png`, `frames/frame-0120.png`).

## 2026-12-08 랜덤 특성(`ForRandom`) 중복 적용 버그 수정

- `ver5/internal/content/content.go`, `ver5/internal/content/randomize.go`: `Data`에 적용된 랜덤 옵션을 보관하는 `random RandomOptions` 필드와 `RandomOptions.normalized()`를 추가하고, `ForRandom`이 이미 동일한 옵션으로 랜덤화된 `Data`에 대해서는 재추첨 없이 그대로 반환(멱등성 보장)하도록 수정 — `fromState`가 `Engine.Apply`, `EquipmentUpgrades`, `core.Restore` 등에서 `e.data`를 재사용할 때마다 장비·장수 특성이 반복 재랜덤화되어 UI 표시(`장풍`)와 추천 문구(`추살 효과`)·엔진 내부 특성이 어긋나던 문제를 해소.
- `ver5/internal/content/randomize_test.go`, `ver5/internal/core/equipment_advice_test.go`: `ForRandom` 반복 호출 및 `ForDifficulty` 연계 멱등성 테스트와 랜덤 모드에서 `Apply`/`EquipmentUpgrades` 후에도 `serpent_spear` 특성이 유지·일치함을 검증하는 회귀 테스트 추가.
- 결과물: `result/20261208/fix-forrandom-double-apply/` (`summary.md`).

## 2026-12-08 일기토 컷신 전용 가로형 JPG 도입, `TestDuelCutInPortraitsExist` 강제 및 서성·맹달 초상 재제작

- `tools/illustrations/portraits/fullbody/{xusheng,mengda}.png`, `tools/illustrations/portraits/{xusheng,mengda}.png`, `ver5/assets/graphics/portraits/{xusheng,mengda}.png`: 화풍 참조 이미지(유비)의 큰 귓불·관모 특징이 전이되었던 서성(`xusheng`)·맹달(`mengda`) 초상을 고유 외형(서성: 의성계 도면·환도·붉은 망토·강변 갈대 가짜 성벽, 맹달: 용지가관 무수염 미남 무장 상체 구도·휘날리는 상투·금동 사자 견갑·철찰갑·자주 망토·검)으로 전면 재제작.
- `ver5/assets/graphics/portraits/cutin/*.jpg` (53종, 총 2.1 MB), `tools/illustrations/build_duel_cutin.py`, `tools/illustrations/README.md`: 일기토 등장 무장 53명(시기별 `Later`·병종 폴백 포함)에 대해 이미지 모델(B안) 기반 얼굴·눈매 중심 가로형 컷신 JPEG(`560×214`, q86) 생성 및 누락분만 생성하는 자동화 스크립트·문서 추가 — 상체 초상 크롭 시 감녕 등 얼굴이 위로 잘리던 문제와 PNG 용량 부담을 동시에 해소.
- `ver5/internal/duelview/view.go`, `ver5/internal/gui/{assets,look,duel,duel_cutin}.go`: `Fighter.CutIn`, `Assets.cutInPortrait` (`_ "image/jpeg"` 추가), `Game.cutInArt`를 도입하고 `cutPane`이 가로형 컷신 이미지를 비율 유지 커버·세로 중앙 정렬로 렌더링하도록 수정(없으면 기존 `Portrait` 폴백).
- `ver5/internal/content/duel_cutin_test.go`, `ver5/Makefile`: 모든 스테이지 `Duels` 참가 무장의 `cutin/<키>.jpg` 존재를 검사하는 `TestDuelCutInPortraitsExist`를 추가해 `make test-design`에 편입 — 컷신 없는 장수로 일기토를 만들면 즉시 테스트 실패하도록 방지.
- 결과물: `result/20261208/duel-cutin-portrait-samples/` (`comparison_sheet.jpg`, `recent_faces.jpg`, `all_53_cutins.jpg`, `ingame_zhaoyun_ganning/`).

## 2026-12-08 병법서(특성 습득 소모품) 6대 주도 상점 도입 · 자동 메타 · 아이콘 합성 · 랜덤 연동

- `ver5/internal/content/content.go`, `ver5/internal/content/stock.go`: `ItemLearnTrait` 아이템의 `Icon`(기본 `primer`)·`Name`(`병법서·<특성명>`)·`Desc`를 `Trait` ID에서 자동 생성하는 `fillLearnTraitItem`을 `Data.link()`에 추가하고, 지역 특산 병법서가 전역 신상품 알림(`NewStock`)에 섞이지 않도록 제외 — `Trait` ID와 가격만 적으면 병법서가 자동 구성되도록 단순화.
- `ver5/internal/content/randomize.go`: `ForRandom`에서 `out.Items`를 복제해 `ItemLearnTrait` 아이템을 `Requires` 없는 동급(`costBand`) 특성으로 중복 없이 랜덤 치환하고 이름·설명을 갱신하며, `pangtong_manual`은 랜덤화된 방통의 `Requires` 없는 최고 비용 특성과 연동 — 랜덤 모드에서도 병법서와 방통의 유품 설정이 일관되게 동작하도록 함.
- `ver5/internal/core/formation.go`, `ver5/internal/core/learn_trait_item_test.go`: `CanLearnTraitOfficer` 추가 및 `CanLearnTraitAway`에 `!e.TraitIdle`(`Needs` 충족 여부) 검사를 추가, 자동 메타·조건 차단·랜덤화 단위 테스트 추가 — 보병 유비에게 `기사`를 먹이는 등 조건 미달 실수를 방지하고 상점에서도 사용 가능 장수를 조회할 수 있도록 함.
- `ver5/assets/data/items.json`, `ver5/assets/data/shops.json`, `ver5/assets/scenario/hero/explore{22,23,28v,29v,35v}_xiangyang.json`, `ver5/assets/scenario/hero/explore31v_chengdu.json`: 6개 주(州) 주도(`luoyang`, `xuzhou`, `xudu`, `ye`, `xiangyang`, `chengdu`)에 지역·세력 색깔을 살린 병법서 24종(5,000~15,000금)을 배치하고 양양·성도 전용 상점 연결, `pangtong_manual` 아이콘을 실존 책 스프라이트(`sanlue`)로 교정.
- `ver5/internal/gui/{equipment_window,acquire,goods,shop,party,insu,uidemo_manuals}.go`: 책 아이콘 우하단에 특성 아이콘을 런타임 합성하는 `itemIconByID`·`drawManualTraitBadge` 추가, 상점 `shopGainStrip` 및 소지품 상세에 사용 가능 동료 목록과 클릭 가능한 특성 칩 표시, `manuals` UI 데모 추가.
- `ver5/internal/gui/{look,player,look_test}.go`: 고유 스프라이트를 가진 장수(관우·장비·조운 등)가 전용 `horse_archer` 스프라이트 없이 `기사`로 원거리 사격할 때 일반 궁기병으로 변신하지 않고 원래 모습 그대로 공격 모션을 취하며 화살이 나가도록 수정.
- 결과물: `result/20261208/trait-manuals-and-shops/` (`README.md`, `captures/frame-0080.png`, `captures/frame-0110.png`).

## 2026-12-08 탐험 중 난이도 변경, 성장 속도 통일 및 히든 확률 보정 도입

- `ver5/assets/data/game.json`, `ver5/internal/content/content.go`, `ver5/internal/content/validate.go`: `flat_easy`·`flat_normal`·`flat_hard` 완만 난이도를 삭제하고 4단계(`casual` 쉬움 / `easy` 일반 / `normal` 어려움 / `hard` 매우 어려움)의 성장 속도를 매우 어려움(`XPPct: 80`)으로 통일, `Rules.JoinShiftFixed: 0.15`와 `Rules.JoinLevelShift()`를 추가해 신규 합류 장수 레벨도 매우 어려움 기준으로 고정, `Difficulty`에 공방 보정(`DealtPct`/`TakenPct`)·일반 명중 보정(`HitBias`: 쉬움 15, 일반 10)·행운 보정(`LuckBias`: 쉬움·일반·어려움 true) 필드를 추가 — 시나리오 진행 도중 난이도를 자유롭게 변경해도 성장 곡선 역전이나 영입 꼼수가 생기지 않도록 구조 통일.
- `ver5/internal/core/combat.go`: 표시 확률은 유지한 채 실제 판정 시점에만 동작하는 히든 확률 보정(`effectiveHit`, `luckCrit`, `luckDouble`)을 구현(0%·100% 및 동일 진영은 미적용; 일반 보정은 적대적 명중에 아군 +HitBias / 적 -HitBias; 행운 보정은 치명타·연속공격으로 아군이 쓰러질 상황이면 발동 차단, 적이 쓰러질 상황이면 반드시 발동) — 체감 난이도를 자연스럽게 조절하기 위함.
- `ver5/internal/core/api.go`, `ver5/internal/core/history.go`, `ver5/internal/core/growth.go`, `ver5/internal/session/session.go`, `ver5/cmd/_chain/main.go`: `Engine.CanChangeDifficulty()`·`Engine.SetDifficulty()`(탐험 중 `Phase == "scenario" && Explore != ""`만 허용), 리플레이용 `OpDifficulty`, 세션 `Op: "difficulty"` 추가 — 탐험 중 자유 양방향 난이도 변경과 리플레이 재현 지원.
- `ver5/internal/gui/windows.go`, `ver5/internal/gui/skin.go`, `ver5/internal/gui/uidemo_settings.go`: 설정 창 최상단에 플레이 중 난이도 선택 행을 추가(탐험 중 변경 가능, 전투·이벤트 중에는 `난이도 (탐험 중에만 변경 가능)` 안내 및 비활성화 스타일), `choiceBtn` 비활성 텍스트 색을 `muted`로 구분, `settings_difficulty` 데모 추가.
- `ver5/internal/content/{officer_traits_data_test,stage_level_test}.go`, `ver5/internal/core/{difficulty_test,campaign_content_test,story_test}.go`, `ver5/internal/session/session_test.go`: 4단계 난이도 통일·히든 보정·탐험 중 변경·리플레이 재현 테스트 추가 및 기존 테스트 갱신.
- 결과물: `result/20261208/mid-scenario-difficulty-change/` (`proposal.md`, `summary.md`, `settings_difficulty/frame-0020.png`, `settings_difficulty/frame-0055.png`).

## 2026-12-08 장수 vs 일반 병종 시인성 개선 (개별 `Look.Palette` 우선순위 수정 및 4대 진영 `OfficerColors` 선명화)

- `ver5/internal/gui/look.go`, `ver5/internal/gui/look_palette_test.go`: `palette()`가 진영의 `OfficerPalette`를 기본값으로 먼저 깔고 캐릭터 개별 `Look.Palette`를 그 위에 덮어쓰도록 우선순위를 변경(`TestCharacterPaletteOverridesOfficerPalette` 갱신) — 위나라 등에서 `OfficerPalette.themeA`가 장패·손관·순유 등의 개별 옷색을 지워버리던 문제를 해소.
- `ver5/assets/data/game.json`: 4대 주요 진영(`wei`, `wu`, `dong`, `yuan`)의 `OfficerColors`를 일반 적병과 뚜렷하게 구분되도록 선명화(`wei` 하늘청, `wu` 금주황, `dong` 자보라 신규, `yuan` 레몬황금) — 말 안 탄 보병·문관·수군·의적 장수의 전장 시인성 강화.
- `ver5/assets/data/characters.json`, `ver5/assets/data/characters_story.json`: 고유 조형 없는 촉 아군 동일 병종 장수 24건(친위대·군사·근위병·연노병·상서·의적·노기병·전차대) 및 위·오·동탁여포·원소 적군 주요 장수 19건(보병·의적·수군·문관 중심, 이각의 보병 `horseSkin` 오기입 수정 포함)에 캐릭터별 `Look.Palette` 부여.
- `ver5/internal/content/officer_palette_test.go`, `ver5/Makefile`, `ver5/docs/presentation-sprite.md`, `AGENTS.md`: 좌하(SW) 대기 모션 기준 병종 재색 면적(`faction ≥ 7%`, 합계 `≥ 30%`)·무효 `Look.Palette`·아군 동병종 쌍 색차(`Mean dE ≥ 25`)·전장 장수 vs 일반 병종 색차(`Mean dE ≥ 30`, `OnlyShrink` 23건 베이스라인)를 자동 검증하는 `TestOfficerPaletteDistinction` 추가 및 `make test-design` 편입, 문서 규칙화 — 신규 병종·장수 추가 시 시인성 회귀를 자동으로 방지하기 위함.
- 결과물: `result/20261208/officer-class-distinction/` (`report.md`, `report_palette_focus.md`, `ally_same_class_before_after.png`, `enemy_4factions_before.png`, `enemy_4factions_after_plan1.png`, `enemy_4factions_after_plan2.png`).

## 2026-12-08 가상 37v 육구 안개전 오군 진막 제거 · 장비 별동대 확정 · 초반 오군 대기 및 서성 본진 돌격 개편

- `ver5/assets/scenario/hero/story37v.json`, `ver5/assets/scenes/ch37v.json`: 전투 전 오군 수군 진막(`c37v-wuplan`)과 선택지(`c37v-choice`)를 제거해 강릉 관청 군의(`c37v-council`)부터 시작하고 장비·방통 남쪽 보루 기습 별동대를 무조건 확정으로 통합. 유비 수락 대사를 *"본대는 강 위에서 오나라 수군과 맞붙어 시선을 끌겠네. 익덕과 사원은 형남 샛길로 돌아 남쪽 보루를 기습하며 호응해 주게."*로 능동화하고, `leave`/`rejoin` 대신 `Excluded` 예비군 방식으로 전환해 5턴 합류 시 아군 본대 레벨·승급 병종·장비를 그대로 유지하도록 버그 수정.
- `ver5/assets/scenario/hero/explore37v_jiangling.json`, `ver5/assets/scenario/hero/stage37v.json`: 서서 대사에서 봉화 신호 스포일러 제거, 강릉 백성 대사를 강안개·기후 묘사로 변경, 2턴 봉화 직후 감녕 대사 간결화("별동대가 북안 육지에 고립됐다!") 및 유비 대사를 육상 별동대 우선 섬멸 지시로 다듬음.
- `ver5/assets/scenario/hero/stage37v.json`: 초반(1턴) 감녕(`wu-rescue`)·서성(`wu-bait`)을 모두 `hold` 대기로 설정해 봉화를 기다리는 유인 태세를 구현, 2턴 봉화 점화 직후 육손 수군 7기(`Shift: 0`, 레벨 저하 없음)를 더 북서쪽(`u=3..5, v=1..3`)에서 출현시키고 감녕(`assault`)·서성(`march`, `GoalArea: 10` 유비 본진 직행)이 남쪽 보루를 즉시 비우고 북안으로 돌격하도록 변경. `rule` AI `hard · virtual` 캘리브레이션 **`+7` (Lv62, 4/5승, 평균 15.6턴)**으로 목표 등급 상(`+6 ~ +10`) 달성.

## 2026-12-08 가상 37v 육구 안개전 배치·육손 전원 수군·5턴 장비 합류·남쪽 보루 3문 및 점령 디버프 추가

- `ver5/tools/mapgen/layouts/hero/map37v.txt`, `ver5/assets/scenario/hero/maps/map37v.json`: 서성 남쪽 보루에 서문 `(19,22)`·동문 `(26,22)`·북문 `(22,20)` 3문을 개방하고 중앙 성타일 `(22,22)`로 도로를 연결.
- `ver5/assets/scenario/hero/story37v.json`, `ver5/assets/scenario/hero/stage37v.json`: 아군 수군 선봉(`Area 2`, 4명)을 더 서쪽(`u=4..6`)으로 이동해 육손 출현 시 수군과 즉각 충돌하지 않도록 조정, 육손 별동대 10기를 전원 `marine`(수군)으로 통일하고 `Shift` 하향(`luxun -0.10`, 병사 `-0.22`)해 육지전 취약성 반영, 장비·방통 남쪽 별동대 합류를 **5턴 시작** 서문 앞(`17,22`/`16,22`)으로 조정, 보조목표(`Sub`: 서성이 지키던 남쪽 보루 `Area 50` 점령 → 보상 `water_manual` 수계서 + 군자금 3000) 및 점령 시 잔여 오군 전군 공격·방어 `-20` 디버프 이벤트(`b37v-fort-captured`) 추가. `rule` AI `hard · virtual` 캘리브레이션 **`+8` (Lv63, 5/5승, 평균 18.4턴)** 달성.

## 2026-12-08 가상 37v 육구 안개전 봉화대 타일(`beacon`/`beacon_lit`) 추가 및 2턴 역전·육손 10기 개편

- `assets_candidate/tiles/{beacon,beacon_lit,tiles.json}`, `ver5/assets/graphics/map/extra.png`, `ver5/assets/graphics/index.json`: 한대 석조 봉화대 도트 스프라이트(불 꺼진 `beacon.png` / 화염·연기 점화 `beacon_lit.png`, `64×72`, `pivot [32,56]`) 신규 제작 및 `build_extra.py` 패킹.
- `ver5/assets/data/{game,terrain}.json`, `ver5/internal/gui/{field_native,hud}.go`, `ver5/tools/mapgen/mapgen.py`: 신규 지형 구조물 `B`(봉화대, 이동불가) 및 점화 상태 `L`(`Look: "lit"`) 등록 — 이벤트 `terrain` 액션으로 불 꺼진 봉화대가 불 켜진 봉화대로 즉시 전환되도록 구현.
- `ver5/tools/mapgen/layouts/hero/map37v.txt`, `ver5/assets/scenario/hero/maps/map37v.json`, `ver5/assets/scenario/hero/stage37v.json`: 동쪽 강변 언덕 `(31,9)`에 봉화대 `gB-`(`Area 60`) 배치, 여몽 사망·반장 오판 봉화 점화(`State: "L"`)·육손 복병 출현 이벤트를 **2턴 시작(`round>=2, turnstart:ally`)**으로 앞당기고, 육손 별동대를 **10기**(육손 + 근위병 3 + 노병 3 + 수군 3)로 증원해 전멸 위기감을 강화. 이에 맞춰 3턴 장비·방통 남쪽 별동대 대사를 2턴 봉화 사건 이후 빈 보루 상황에 맞게 수정. `rule` AI `hard · virtual` 캘리브레이션 **`+8` (Lv63, 4/5승, 평균 20.8턴)**으로 목표 등급 상(`+6 ~ +10`) 유지.

## 2026-12-08 가상 37v 육구 안개전 · 오인 봉화와 주둔지 포위 (`B37V`) 구현 및 안개 시각 효과 전환

- `ver5/internal/core/weather.go`, `ver5/internal/core/weather_test.go`, `ver5/internal/gui/field_weather.go`, `ver5/internal/gui/hud.go`: `Weather: "fog"`에서 전장의 안개 시야 숨김·매복 조우 혼란·어두운 장막(`veil`)을 제거하고 짙은 강안개 시각 효과(`mist` + 연무)만 유지하도록 변경 — 안개 전투의 불합리한 부딪힘 혼란을 없애고 시인성과 연출을 살리기 위함.
- `ver5/assets/scenario/hero/stage36v.json`: 개전 시 여몽 `damage: 30` 이벤트를 제거해 `36v`·`37v` 모두 여몽 HP 100% 시작으로 통일.
- `ver5/assets/data/equipment.json`: 신규 보물 장신구 `water_manual`(수계서, 지력+2, `flood` 수공) 추가.
- `ver5/tools/mapgen/layouts/hero/map37v.txt`, `ver5/assets/scenario/hero/maps/map37v.json`: `38×26` 육구 안개전 전투맵 제작(좌상단 육손 복병 숲, 우측 유비 울타리·진영 주둔지 + 본진 `16,5`, 주둔지 아래 장강 + 모래톱 + 유비 수군 선봉/오군 수병, 남안 서성 미끼 보루).
- `ver5/assets/scenario/hero/{story37v,explore37v_jiangling,stage37v,scenario}.json`, `ver5/assets/scenes/ch37v.json`: `37v` 스토리(오나라 수군 진막 여몽·육손·서성·반장 전략 씬 + 강릉 관청 방통·서서 도하/봉화 논의 및 장비·방통 남쪽 성 기습 별동대 `choice` 분기)·탐험(강릉성)·전투(3턴 여몽 지병 사망 → 반장 오판 봉화·하구 후퇴 → 육손 좌상단 숲 복병 조기 출현으로 유비 주둔지·수군 사이 포위 → 감녕·서성 육손 구원 육지 역공, 승리 조건 적 전멸 / 패배 조건 유비 퇴각·유비 진영 점령·25턴, 조운 대 감녕 일기토, 보상 수계서 + 군자금 5000) 구현. `rule` AI `hard · virtual` 캘리브레이션 **`+7` (Lv62, 5/5승, 평균 20.8턴)**으로 목표 등급 상(`+6 ~ +10`) 달성.
- 결과물: `result/20261208/37v-yangtze-impl/` (`report.md`, 전투맵·탐험맵·스토리 씬 PNG, `B37V_lv62_clear.mp4`).

## 2026-12-08 오나라 적 전용 해군 병종 `marine`(수군) 스프라이트 및 데이터 추가

- `ver5/tools/doteditor/tools/mounted_kits/marine.py`, `ver5/tools/doteditor/units/marine.yaml`, `ver5/assets/sprites/marine.spr`: 청린 옻칠 경갑·금테 경투구·휜 수군 만도·청록 둥근 방패 콘셉트(후보 4)로 8방향 × 6동작(192프레임) 도트 스프라이트 신규 제작·빌드 — 진영색(`faction`)과 청록 갑옷(`themeA`)·금테(`themeB`)·감청 속옷(`themeC`) 태그 완전 분리, 셀 잘림 0건 검수.
- `ver5/assets/data/classes.json`, `ver5/assets/data/terrain.json`, `ver5/assets/data/mapeditor.json`, `ver5/assets/data/characters.json`, `ver5/internal/content/terrain_test.go`, `ver5/internal/gui/uidemo_marine.go`: 승급 없는 Tier 2 오군 정예 수군 병종 `marine`(수군, 이동 5, 보너스 `[13,13,6,11,11,20]`, Lv1 `swim` 포함 수전 특화 특성 풀·플랜), 템플릿 캐릭터 `troop_marine`, `navy` 지형 보정(숲·황무지·구릉 90% / 여울 125% / 물웅덩이 +10%p / 배 전투 수상 130%, `swim` 합산 140%), 무도가 계열(`brawler`·`pugilist`·`fist_saint`) 전용 `brawler` 지형 보정(보병과 수군의 중간: 숲 100% / 황무지·구릉 95% / 여울 115% / 물웅덩이 +5%p / 배 전투 수상 120%), 수군 vs 중보병·근위병 전투 데모(`-ui marine`) 추가.
- `ver5/assets/data/characters_story.json`, `ver5/assets/scenario/hero/{stage27r,stage27v,stage28r,stage36v}.json`: 오군 해군 장수 감녕(`ganning`)·서성(`xusheng`)·반장(`panzhang`) 병종을 `marine`(수군)으로 전환(클래스 풀 중복 특성 `swim`/`breakthrough` 정리 및 검·갑옷 장비 정합), 기존 오군 전투 4곳(`B27R` 적벽 3기, `B27V` 양양 2기, `B28R` 강릉 탈취 3기, `B36V` 강릉 구원 4기)에 `troop_marine`을 보병·궁병과 함께 혼합 배치.
- 결과물: `result/20261208/wu-navy-unit-candidates/` (후보 5종 비교 시트·HTML 및 최종 8방 6동작·진영색 검수 시트).

## 2026-12-08 가상 36v 강릉 구원 · 열지 않은 문 (`B36V`) 구현

- `tools/illustrations/portraits/fullbody/{xusheng,panzhang}.png`, `ver5/assets/graphics/portraits/{xusheng,panzhang}.png`, `ver5/assets/data/characters_story.json`: 동오 장수 서성(`xusheng`)·반장(`panzhang`) `codex-image` 수묵 담채 전신 원본 및 256×256 게임용 초상 제작·등록.
- `ver5/assets/data/equipment.json`: 신규 보물 장신구 `brocade_bell`(금범령, 무력+1·순발+1, `brocade_raider` 금범적 — 직접 물리 첫 타격 명중 시 적 최대 병법치 50% 한도로 깎고 절반 흡수) 추가.
- `ver5/tools/mapgen/layouts/hero/map36v.txt`, `ver5/assets/scenario/hero/maps/map36v.json`: `34×26` 강릉 구원 전투맵 제작(남쪽만 장강 `w--`, 중앙 직각 강릉성 서·북·동 3문 + 중앙 성타일 `16,16`, 북쪽 끝 관우 본군 도로).
- `ver5/tools/scene_maps/jiangling_camp.py`, `ver5/assets/graphics/maps/S_jiangling_camp.json`, `ver5/assets/graphics/index.json`: 강릉 외곽 오군 진영 전용 씬 맵 신규 제작·등록.
- `ver5/assets/scenario/hero/{story36v,explore36v_jiangling,stage36v,scenario}.json`, `ver5/assets/scenes/ch36v.json`: `36v` 스토리·탐험(강릉성 `Hero: mifang`)·씬·전투(서·북·동 삼면 포위, 성문 3곳 동맹 유비군 근위병 `lockmove`+`hold`, 중앙 성타일 미방 + 1명, 북쪽 끝 관우 본군 6명, 2턴 미방 회유 거절 22장 복선 회수, 일기토 관평 대 서성 / 주창 대 반장, 승리 확정 보상 금범령 + 군자금 4000) 구현. `rule` AI `hard · virtual` 캘리브레이션 **`+4` (Lv58, 4/5승, 평균 11.2턴)**으로 목표 등급 중(`+2 ~ +5`) 달성.

## 2026-12-07 가상 35v 번성 수전 · 큰비와 칠군 (`B35V`) 구현

- `tools/illustrations/portraits/fullbody/pangde.png`, `tools/illustrations/portraits/pangde.png`, `ver5/assets/graphics/portraits/pangde.png`, `ver5/assets/data/characters_story.json`: 백마장군 방덕(`pangde`) 수묵 담채 전신 원본 및 256×256 게임용 초상 제작·연결.
- `ver5/assets/data/equipment.json`: 신규 보물 장신구 `yujin_tally`(우금의 절월, 방어+2, `patience` 인내) 추가.
- `ver5/tools/mapgen/layouts/hero/map35v.txt`, `ver5/assets/scenario/hero/maps/map35v.json`: `34×28` 번성 수전 전투맵 제작(남쪽 한수 `w--`, 북서~중앙 대규모 여울·물웅덩이 침수 저지대 + 제방 2곳, 동쪽 직각 번성 내부 침수 묘사, 북쪽 북진 대로 — `35v`·`38r`·`41v` 공용).
- `ver5/tools/scene_maps/fancheng_camp.py`, `ver5/assets/graphics/maps/S_fancheng_camp.json`, `ver5/assets/graphics/index.json`: 번성 북쪽 침수 진영 전용 씬 맵 신규 제작·등록.
- `ver5/assets/scenario/hero/{story35v,explore35v_xiangyang,stage35v,scenario}.json`, `ver5/assets/scenes/ch35v.json`: `35v` 스토리·탐험(양양성 `Hero: guanyu`, 미방·미축·이적 강릉 수비 제외)·씬(우금·방덕 개전, 한중왕 승전보, 전후 우금 압송 → fade out & in → 군량 미도착 → 미방 신뢰 양양 후퇴)·전투(`Weather: rain`, `Boats: true`, 칠군 전 능력치 -20%·HP 60% 시작, 우금 본대 `assault`, 방덕 매 턴 패기, 관우 대 방덕 일기토, 10턴 내 격파 보조목표 보상 우금의 절월 + 군자금 3000) 구현. `rule` AI `hard · virtual` 캘리브레이션: 우금 `react` 기준 `+1` (Lv53, 5/5승, 12.8턴, 클리어 MP4 생성) → 우금 `assault` 전환 후 `+7` (Lv59, 5/5승, 평균 9.8턴).

## 2026-12-07 `scenario-plan` 스킬에 SVG XML 유효성 검증 규칙 추가

- `.agents/skills/scenario-plan/SKILL.md`, `.claude/skills/scenario-plan/SKILL.md`: 전술 맵 개략도 SVG 작성 시 XML 주석(`<!-- ... -->`) 내 타일 코드 `--` 혼입으로 이미지가 깨지는 문제를 방지하기 위해 XML 파싱 검증(`ET.parse`) 규칙 추가.

## 2026-12-07 특성 랜덤 모드 연의 20시드 벤치마크 (`rule` · `hard` · 아군+장비)

- `cmd/_autoplay/main.go`: `random-bench`에 `-random-count` 플래그와 20개 시드 풀 지원 추가.
- `result/20261207/random-romance-rule-20/`: `rule` · `hard` · `romance` 기준 1회 + 아군·장비 랜덤 20시드(총 21회, 11분 17초) 측정 결과(`report.md`, `bench.json`) — 완주율 19/20(95%, 나머지 1건도 최종전 B31R 30/31 도달), 기준 16회 대비 중앙값 17회·평균 19.4회(11~36회).

## 2026-12-07 특성 랜덤 모드 캠페인 난이도(총 재도전) 벤치마크 추가 및 실행

- `cmd/_autoplay/main.go`: `-random-seed` · `-random-enemies` 플래그와 `random-bench` 서브커맨드 추가 — `growth` 플레이어 · `hard` 난이도(`-resortie -tries 15`)로 기준 1회 + 랜덤 시드 10개(아군+장비 5, 적 포함 5) 캠페인 완주율 및 총 재도전 횟수 측정.
- 결과물: `result/20261207/random-campaign-bench/` (`report.md`, `bench.json`).

## 2026-12-07 장비·장수 특성 랜덤 모드 및 삼국지 시드 UI 추가

- `internal/content/randomize.go`, `internal/content/randomize_test.go`: 결정론적 특성 랜덤화(`Data.ForRandom(RandomOptions)`) 및 `지역(128) × 형용사(64) × 장수(128)`(1,048,576조합) 시드 생성기(`GenerateRandomSeed`, FNV-1a `HashSeed`) 구현 — 비용 ±1단계 밴드 매칭, 장비 아이콘(`Kind`·`Tone`) 우선 + `subkind`/`subtone`(예: `move` 부족 시 지형 특성) 단계적 폴백, 장비 선행 특성 제외 및 아이템 간 중복 금지, 장수 남은 슬롯 기준 선행 특성 묶음 배치, `Enemies` 플래그 분기 및 단위 테스트 추가.
- `internal/core/{types,engine,waypoint,randomize_test}.go`, `internal/session/session.go`: `State.Random` (`content.RandomOptions`) 저장·복원 및 `fromState`의 `ForRandom` 적용, `NewGameWithRandom`·`Start.Random`·`session.Request.Random` 연동과 세이브/로드 시 `s.Data` 동기화 구현.
- `internal/gui/{game,windows,waypoints}.go`: 새 게임 난이도 선택 창에 `특성 랜덤 모드` · `적 장수도 랜덤` 토글, 한글 IME 입력 가능한 시드 입력창, `다시 뽑기` 버튼 추가.
- 결과물: `result/20261207/trait-random-mode/summary.md`.

## 2026-12-07 특성 비용 표준화(27종) 및 장풍(`palm_wind`) 원거리 판정 전환

- `internal/content/vocab.go`, `internal/core/{rules,needs,palm_range_test}.go`: 근접 병종에 거리 2 원거리 물리 공격을 여는 `FxPalmRange` (`palm_range`) 효과 키 및 `canRange`·`rangedBand`·`NeedRanged` 연동 구현과 단위 테스트(`TestPalmRange`) 추가 — 장풍이 거리 1은 근접, 거리 2 이상은 원거리 판정으로 `원시`·`난사`·`사방격(원)` 등 원거리 특성과 조합되도록 개선.
- `assets/data/traits.json`, `docs/logic-traits.md`: `palm_wind` 효과를 `palm_range: 2`로 전환; `화공`·`지공`·`수공` 1000 통일, `괄목상대` 1500, `구휼강화`·`구휼확산` 1000, 800·900·1100 특성(`방호`·`방책`·`연속공격강화`·`칼날바퀴`·`투석` → 1000, `방호 확산`·`방책 확산` → 1200) 정리 및 비용 0 장비 전용 14종 비용 부여(0·800·900·1100 구간 제거).
- 결과물: `result/20261207/trait-cost-and-palm-wind/summary.md`.

## 2026-12-07 전체 특성(223종) 탐욕 AI 10:10 50전 정밀 시뮬레이션

- `result/20261207/trait-all-greedy-10v10-50/`: 재배정된 병종 기준으로 탐욕 AI(`both-greedy`) 10:10 항목당 50전(총 11,200전, 7분 48초)을 돌려 표본 편차를 줄인 전체 Score 순위 리포트(`report.md`, `index.html`, `sim.json`) 생성.

## 2026-12-07 전체 특성(223종) RulePlayer(w=0.05) + 병종 재배정 시뮬레이션

- `cmd/_traitsim_mixed/main.go`: `RulePlayer` 위협 회피 완화(`-ai both-rule -rule-w 0.05`) 및 역할에 맞지 않던 특성 대상 병종 재배정(`인내`·`명가`·`호운`·`경계`·`수호` → 근위병, `화공`·`백출`·`봉격` → 군사, `구휼/강화/확산`·`상태이상치료`·`독려/강화` → 선술사, `질풍`·`마중적토`·`횡격`·`답파` → 친위대, `독공` → 의적 등) 적용 후 전체 223종(10:10·20:20, 4,480전) 재측정.
- 결과물: `result/20261207/trait-all-rule-sim/` (`report.md`, `index.html`, `sim.json`).

## 2026-12-07 전체 특성(223종) 혼합 부대 16×16 시뮬레이터 확장 및 Score 측정

- `cmd/_traitsim_mixed/main.go`: 전체 특성 자동 병종 배정(`Pool`·`Learn`·`Needs` 기반), 선행·발휘 전제 특성 양측 공통 부여(`resolveBaseTraits`), `-cost -1`(전체 실행) 및 `Score = 0.5×(승률%−50) + 1.5×HP차(%p)` 출력 추가 — 전체 223종(10:10·20:20, 총 4,480전)을 동일 기준으로 측정해 비용대별 밸런스 이상치 도출.
- 결과물: `result/20261207/trait-all-mixed-sim/` (`report.md`, `index.html`, `sim.json`).

## 2026-12-07 특성치 500 혼합 부대 16×16 시뮬레이터 추가 및 측정

- `cmd/_traitsim_mixed/main.go`: Lv40 10병종 혼합 부대(10:10·20:20)를 16×16 점대칭 4지형(초원·성내·언덕·여울) 맵에서 대전시켜 승률·남은 유닛 수 차이·HP 비율 차이를 측정하는 시뮬레이터 추가 — 특성치 500 전체 22종(항목당 20전, 총 920전)의 실전 전투 기여도 검증.
- 결과물: `result/20261207/trait-500-mixed-sim/` (`report.md`, `sim.json`).

## 2026-12-07 영천 전투 후 조조·하후돈 퇴장 방향 수정, 승리 띠 색상 완화, 도원결의 BGM 후보 정리

- `assets/scenes/ch01.json`, `ch16.json`, `ch27.json`, `ch27v.json`, `assets/music/CREDITS.md`: 도원결의(`c01-e-oath`) BGM을 `china-trailer` → `emerald-peaks`로 변경(미사용 `themes/china-trailer.ogg` 제거, 원본은 `tools/music/sources/` 보관); 1·2막 수묵 지도 해설 장면(`c01-prologue`, `c16-summary`, `c27-summary`, `c27v-summary`) BGM을 `suno-journey` → `mountains-rivers`로 통일.
- `assets/scenes/ch02.json`: `c02-camp-empty`의 `c02-e9` 퇴장 스텝에 `"Move": [3, -18]`(조조)·`"Move": [4, -19]`(하후돈)을 명시해, 화계서를 건넨 뒤 기본 출구(좌하/SW) 대신 원래 입장했던 우상(NE) 길로 돌아가도록 수정.
- `assets/graphics/ui/victory-ribbon.png`: 과도하게 강한 적색 채도를 부드러운 수묵 고동·자주 톤으로 완화하고 금박 장식·먹선·투명 윤곽은 보존(`victory` UI 데모 캡처로 전후 확인).
- 결과물: `result/20261207/yingchuan-exit-oath-bgm-victory-ribbon/` (`oath-bgm-candidates.md`, `summary.md`, `c02-e9-exit/`, `victory-before/`, `victory-after/`).

## 2026-12-07 4방위 바람·불씨 전용 번짐, B안 불씨·화염 초열 그래픽 적용 및 지형 카드 기상 보정 표시

- `internal/content/content.go`, `internal/core/{types,engine,battle_events,weather,weather_test}.go`: `WindDir`(`"E"` 동풍·우하→좌상 / `"S"` 남풍·좌하→우상 / `"W"` 서풍·좌상→우하 / `"N"` 북풍·우상→좌하) 4방위 바람 체계 추가; `weatherSpreadFire`가 정확히 풍하 1칸으로만 번지며 통행 차단 밸런스 영향을 막기 위해 항상 `불씨("e")`만 생성하도록 변경; `WeatherDisplayName`·`WeatherSpellModPct`·`WindDirName`·`WindDownwind` 및 4방위/불씨 전용 번짐 단위 테스트 추가.
- `internal/gui/{field,field_state,field_weather,game,hud_corner,sortie,windows,uidemo_firefx}.go`: 4방위 바람 줄기·낙엽·불꽃 기울임(`Skew`)·연기 흐름 연동; 2중(불씨)/3중(화염) `spell_scorch` 0.32배속 크로스페이드 루프(B안)를 전장 불타일 기본 연출로 적용; HUD·출진·전투 목표에 풍향 표시(`강풍(동풍)` 등) 추가.
- `internal/gui/{hud,editor_test}.go`: 타일 지형 카드(`terrainInfoLinesWithWeather`)에 지형+기상 합산 원소 책략 보정(예: 초원+강풍 → `불 책략 피해 +45% (강풍 +30%)`)과 기상 부가 효과(`동풍 · 원거리 명중 -15%` 등) 추가, 카드 폭 자동 확장 및 단위 테스트 추가.
- 결과물: `result/20261207/wind-fire-fx-ideas/` (`firefx_compare_all.mp4`, `firefx_b_wind.mp4`, `firefx_4winds.mp4`, `summary.md`).

## 2026-12-07 게임 시작 화면(타이틀) 우하단 빌드 시간 및 Git 태그/커밋 표시

- `internal/gui/build_info.go`, `internal/gui/build_info_test.go`: 링크 타임 `-ldflags`로 주입되는 `BuildTime`·`BuildRef`와 개발 실행(`go run`·`go build`) 폴백(실행 파일 수정 시각 + `git describe --tags --exact-match HEAD` / `vcs.revision` / `git rev-parse --short HEAD`)을 해석·포맷하고 타이틀 화면 우하단에 렌더링하는 `drawBuildStamp` 구현 및 단위 테스트 추가.
- `internal/gui/game.go`: `title()`에서 `inFrame` 이후 전체 화면(`uiW × uiH`) 기준 우하단에 `drawBuildStamp(dst)`를 호출해 데스크톱·와이드 모바일 화면 모두 우하단에 일관되게 표시되도록 연결.
- `Makefile`, `tools/build_android.py`: 데스크톱(`desktop-mac`, `desktop-mac-intel`, `desktop-win`, `desktop-win-plain`, `windows-portable-plain`)과 Android(`ebitenmobile bind`) 빌드 `-ldflags`에 `BuildTime`과 `BuildRef`(HEAD에 태그가 있으면 태그, 없으면 short commit)를 자동 주입하도록 추가.
- 결과물: `result/20261207/title-build-info/` (`summary.md`, `desktop-commit/frame-0030.png`, `phone-tag/frame-0030.png`).

## 2026-12-06 전장 날씨 시스템(`rain`/`wind`/`fog`/`snow`) 구현 및 `B16` 하비 전투 난이도(`+8`) 조정

- `internal/content/content.go`, `internal/core/{types,weather,combat,rules,engine,battle_events,weather_test}.go`: 전장 날씨 4종 구현 — `rain`(화계 −30%·수계 +30%·화재 2배 빠르게 진화), `wind`(화계 +30%·원거리 물리 명중 −15%·화재 풍하 SE→NW 50% 번짐), `fog`(3칸 시야 외 적 은신·이동 중 조우 시 1턴 혼란), `snow`(전 병종 이동력 −1, 최소 1·수계 +15%) 및 `weather` 이벤트 액션·단위 테스트 6종 추가.
- `internal/gui/{field_weather,field,field_state,editor,view,game,hud_corner,windows,sortie,uidemo_weather}.go`: 비·강풍(불꽃/연기 기울임 포함)·안개(3칸 시야 밖 밀키 안개)·눈(설원 팔레트 자동 전환) 시각 효과 및 좌상단 HUD·출진 준비·전투 목표 모달 날씨 안내 UI 구현.
- `assets/scenario/hero/stage{02,09,16,21,24,26v,27r,32v,33v,34v}.json`: 10개 스테이지 날씨 적용(`wind`: B02·B24·B27R, `rain`: B16·B21·B26V·B33V, `snow`: B09·B32V·B34V) 및 B02·B09·B16 개전 1줄 대사 단서 추가.
- `assets/scenario/hero/stage16.json`: 하비 전투(`B16`)의 적군 23기는 원판 그대로 유지하고, 우군 조조군(`cao-nw`·`cao-se` 8기)의 레벨을 상향(조인·허저·하후연·이전 `commander` + `Shift: 0.06` hard Lv36, 보병 4기 `Shift: 0.06` hard Lv31)하고 개전 시 조조군 전체에 이동력 `+2`(`speed: +2`) 버프를 부여해 성안 구원 합류를 앞당김 (`rule` AI `hard · romance` `+14` → **`+7`**, Lv31, 4/5승, 평균 9.8턴).
- 결과물: `result/20261206/battle-weather-fx/` (`weather_all_2x2.mp4`, `weather_all_2x2.png`, `difficulty_calibration.md`).

## 2026-12-06 신규 장면 산악 타일(`sc_mtn_*` 12종) 전면 삭제 및 `extra.png`·씬 맵 7종 정리

- `assets_candidate/tiles/sc_mtn_*.png`(12종 삭제)·`assets_candidate/tiles/tiles.json`·`ver5/assets/graphics/scene.json`·`ver5/assets/graphics/map/extra.png`·`ver5/assets/graphics/index.json`: 사용자 지적에 따라 새로 추가된 장면용 산악 그래픽 12종(`sc_mtn_peak_0..2`, `sc_mtn_huge_0`, `sc_mtn_cliff_0..2`, `sc_mtn_spire_0..1`, `sc_mtn_slate_0..1`, `sc_mtn_ridge_0`) 자체를 완전 삭제하고 `build_extra.py`로 `extra.png`와 `index.json`을 재패킹.
- `ver5/tools/scene_maps/shu_luofengpo.py`·`ver5/assets/graphics/maps/{S_shu_fork,S_fushui_camp,S_jiameng_pass,S_jiameng_road,S_yangping_pass,S_chengdu,S_wudu_camp}.json`: 7개 씬 맵에서 해당 12종 오브젝트 참조를 전면 제거(`S_shu_fork`·`S_fushui_camp`는 대나무·소나무 숲으로 재구성) 및 `scene_2_horse.png`·`scene_3_guanping.png` 재캡처 확인(`go test ./internal/scenes/...` PASS).

## 2026-12-06 연의 31r 낙성 · 낙봉파 전면 개편 (좁은 산악 샛길·복병 등장 연출·촉 전용 씬 맵 2종)

- `tools/mapgen/layouts/hero/map31r.txt`·`assets/scenario/hero/maps/map31r.json`: 낙봉파 구간에서 넓고 반듯한 포장 도로(`l--`)를 전면 제거하고 양옆 바위산(`n--`) 사이 구릉(`u--`)·나무(`gt-`)·거친 흙(`d--`)으로 이루어진 좁은 산악 샛길로 재설계; 동쪽 평지에 황무지(`d--`)·소나무 숲(`gt-`)·북동쪽 산맥에서 뻗어 내린 구릉 능선(`u--`) 배치.
- `assets/scenario/hero/stage31r.json`: 1턴 개전 시 방통·위연이 산길을 지나다 장임의 매복대 9기가 사방에서 갑자기 등장(`spawn`)하고 장임의 일격 화살(`damage` 99 + `remove`)로 방통이 즉사하는 연출로 전면 개편; 낙성 수비군(10기) 출격 + 2턴 남동쪽 후방 퇴로에 복병 4기(`spawn`) 출현으로 후방 차단. `rule` AI 캘리브레이션 결과 `+2` (`Lv48`, 4/5, 목표 등급 중 `+2 ~ +5` 달성).
- `tools/scene_maps/shu_luofengpo.py`·`assets/graphics/maps/S_shu_fork.json`·`S_fushui_camp.json`·`assets/graphics/index.json`·`assets/scenes/ch31r.json`: 기존 재사용 맵(`S_field_road`, `S_army_camp`)을 폐기하고 촉 산악 절벽(`sc_mtn_*`)·대나무(`stree_bamboo_*`)·소나무(`stree_pine_*`)·파촉 목책(`bashu_fence`)으로 `c31r-horse`(촉도 갈림길 `S_shu_fork`)와 `c31r-after`(부수관 촉 진영 `S_fushui_camp`) 씬 맵 2종을 백지부터 신규 제작.
- 결과물: `result/20261206/31r-luocheng-impl/report.md`, `battlemap_B31R.png`, `scene_2_horse.png`, `scene_3_guanping.png`, `B31R_lv48_clear.mp4`.

## 2026-12-07 32v 무도 진지·34v 양평관 탐험맵 설원(`Snow: 1`) 적용

- `assets/scenario/hero/explore32v_camp.json`·`explore34v_yangping.json`: 직후 전투(`B32V`, `B34V`)의 `"Weather": "snow"`와 계절감을 일치시키기 위해 탐험 구역에 `"Snow": 1` 적용.
- 검증: `go test ./internal/scenes`, `mapaudit` 1배율 설원 캡처 육안 확인(`result/20261207/32v-34v-snow-explore/`).

## 2026-12-06 `scenario-plan`·`scenario-impl` 스킬에 탐험·장면 맵 신규 제작 원칙 반영

- `.claude/skills/scenario-plan/SKILL.md`·`.claude/skills/scenario-impl/SKILL.md`: 탐험·장면 맵(`S_*.json`)은 이미 해당 지역·장소의 전용 맵이 존재할 때만 재사용하고, 새로운 지형·장소는 실제 지형 모습·지역 상징(지역별 건물·나무·색감)·스토리 묘사를 반영해 전용 맵을 새로 제작하도록 규칙 갱신(관문·산악 맵 외곽 비보행 타일 `g`/`h` 봉쇄 포함).

## 2026-12-06 가맹관·양평관·무도 진지 외곽 비보행 지형(`g`/`h`) 봉쇄 적용

- `assets/graphics/maps/S_jiameng_pass.json`·`S_yangping_pass.json`·`S_wudu_camp.json`: 산악 외곽·관문 바깥 구간 바닥을 시각적으로 동일한 비보행 타일(`g` 풀밭·`h` 흙길)로 설정해, 탐험 시 주인공이 산 모서리나 관문 옆을 우회해 성벽 뒤로 돌아가는 문제를 완전 차단(`_walkcheck` 30v~34v 오류 0건).

## 2026-12-06 전투맵 산 타일 복원 및 가맹관·양평관·무도·큰길 연속 산맥 협곡 확장·성도성 북쪽 자연 군락 재구성

- `assets_candidate/tiles/sc_mtn_*.png`·`ver5/assets/graphics/map/extra.png`: 기존 전투맵 `mountains.png` 기반 산·절벽 타일 12종으로 복원 패킹.
- `assets/graphics/maps/S_jiameng_pass.json`·`S_yangping_pass.json`·`S_wudu_camp.json`·`S_jiameng_road.json`: 외곽 여백을 대폭 확장(`108×76`, `104×96`, `96×80`, `72×58`)하고 관문·진지 양옆을 겹겹이 이어지는 **연속 산맥(골짜기 협곡)**으로 채워 산이 일찍 끊기거나 경계를 삐져나가는 문제 완전 해소.
- `assets/graphics/maps/S_chengdu.json`: 규칙적 외곽 배치를 제거하고 북쪽 성벽 뒤편에 디더링 브러쉬 형태로 자연스럽게 모인 산맥 군락과 불규칙한 대나무·소나무 숲으로 재구성.
- 검증: `mapaudit` 5종 1배율 전체 육안 확인 완료. 리포트: `result/20261206/act3v-maps-remake/report.md`.

## 2026-12-06 장면용 1:1 네이티브 픽셀 산악·관문 절벽 타일 12종 신설 및 성도성 북쪽 산맥·경계 삐져나감 수정

- `assets_candidate/tiles/sc_mtn_*.png`·`tiles.json`·`ver5/assets/graphics/scene.json`·`map/extra.png`: 전투맵 2배 확대(`2×2` 뭉개짐·미니 나무)를 폐기하고, 장면 1:1 픽셀 해상도·넓은 명암 면 분할·이끼 낀 관문 수직 암벽(`sc_mtn_cliff_0..2`)·산봉우리(`sc_mtn_peak_0..2`, `sc_mtn_huge_0`)·첨봉(`sc_mtn_spire_0..1`)·회청색 바위산(`sc_mtn_slate_0..1`, `sc_mtn_ridge_0`) 12종을 신규 제작해 `extra.png`에 패킹.
- `assets/graphics/maps/S_chengdu.json`: 서·동·남 외곽의 산발적 산을 제거하고 북쪽 성벽 뒤로 연속 산맥(민산 산맥)을 배치, 서·동·남 외곽은 대나무·소나무 평야로 정리.
- `assets/graphics/maps/S_jiameng_road.json`: 외곽 경계를 삐져나가던 산·능선 좌표를 맵 안쪽으로 보정해 5종 맵 모두 경계 삐져나감 0건 확인.
- 결과물: `result/20261206/act3v-maps-remake/report.md`, `result/20261206/act3v-maps-remake/mountain_tiles_sheet.png`.

## 2026-12-06 성도성 4배 확장·무도 경계 보정·가맹관 중앙 정렬·양평관 일체형 대칭 성루(`baimen_tower_v`) 적용

- `assets_candidate/tiles/baimen_tower_v.png`·`baimen_gate_v_0..3.png`·`tiles.json`·`ver5/assets/graphics/scene.json`·`map/extra.png`: 좌하↔우상(SW-NE) 흑석 성벽 전용 대칭 성루·아치 관문 타일 5종 제작 및 패킹.
- `assets/graphics/maps/S_chengdu.json`·`explore31v_chengdu.json`: 성도성을 가로·세로 2배(`48×40`, 총 4배 면적)로 대폭 확장하고 외곽 사방에 촉 산봉우리 배치.
- `assets/graphics/maps/S_wudu_camp.json`·`explore31v_camp.json`·`explore32v_camp.json`: 맵 외곽 여백을 `34×26`으로 확장해 좌하단 등 경계 삐져나감 완전 제거.
- `assets/graphics/maps/S_jiameng_pass.json`·`explore30v_jiameng.json`·`explore30v_after.json`·`ch30v.json`: 성벽·성루·관문을 정중앙(`u=17..20`)에 정렬하고 양끝을 산악 암벽 어깨에 밀착 연결.
- `assets/graphics/maps/S_yangping_pass.json`: 좁은 `swall` 틈을 제거하고 끊김 없는 일체형 `rdwall` 성벽 + `baimen_tower_v`·`baimen_gate_v_0..3` + 남북 산악 암벽 연결로 전면 개편.
- 검증: `go test ./internal/scenes`, `mapaudit` 1배율 4종 육안 확인 완료. 리포트: `result/20261206/act3v-maps-remake/report.md`.

## 2026-12-06 장면용 산악·암벽 타일 12종 신설 및 가맹관 통합 대맵·대형 양평관·가맹관 큰길·무도 산악 진지 리메이크

- `assets_candidate/tiles/sc_mtn_*.png`·`tiles.json`·`ver5/assets/graphics/scene.json`·`map/extra.png`·`index.json`: 장면 맵 전용 2배율 픽셀 산악·수직 암벽·첨봉·회청색 바위산 타일 12종(`sc_mtn_peak_0..2`, `sc_mtn_huge_0`, `sc_mtn_cliff_0..2`, `sc_mtn_spire_0..1`, `sc_mtn_slate_0..1`, `sc_mtn_ridge_0`) 신설 및 `build_extra.py` 패킹 — 네모난 `tcliff` 박스 대체.
- `assets/graphics/maps/S_jiameng_pass.json`, `assets/scenes/ch30v.json`, `assets/scenario/hero/explore30v_jiameng.json`·`explore30v_after.json`: 가맹관 성벽 위 씬(`c30v-wall`, `c30v-after2`)과 가맹관 남쪽 진영 탐험을 하나의 `36×28` 좌상↔우하 흑석 요새 대맵(`S_jiameng_pass`)으로 통합.
- `assets/graphics/maps/S_yangping_pass.json`, `assets/scenario/hero/explore34v_yangping.json`: 양평관을 `36×28` 좌하↔우상 흑석 요새 성벽 + 남북 수직 암벽 + 대형 내성 수비 기지로 대폭 확장.
- `assets/graphics/maps/S_jiameng_road.json`·`S_wudu_camp.json`, `assets/scenario/hero/explore31v_camp.json`·`explore32v_camp.json`: `S_jiameng_road`를 강 없는 촉 산협 큰길로 백지 재설계, `S_wudu_camp`를 `30×22` 회청색 산봉우리·암벽 협곡 야전 진지로 재설계.
- 검증: `_mapcheck`(0건), `go test ./internal/scenes`, `mapaudit` 1배율 육안 확인. 리포트: `result/20261206/act3v-maps-remake/report.md`.

## 2026-12-06 가상 3막 (`29v`~`34v`) 전용 탐험·시나리오 맵 7종 신규 제작 및 `33v` 양양성 전환

- `assets/graphics/maps/S_changan_hall.json`, `assets/scenes/ch29v.json`·`ch32v.json`: `S_tent_lux` 대신 수춘 대전급 화려한 붉은 칠벽·금병풍·단상·전략 지도탁자 `S_changan_hall` 신규 제작 및 적용.
- `assets/graphics/maps/S_jiameng_camp.json`·`S_jiameng_road.json`·`S_jiameng_wall.json`, `assets/scenario/hero/explore30v_jiameng.json`·`explore30v_after.json`, `assets/scenes/ch30v.json`: 해자 없는 **좌상↔우하(NW-SE)** 절벽 관문·촉땅 색감·대나무·파촉 건물(`bashu_*`)로 가맹관 진영·남쪽 큰길·성벽 위 전용 맵 제작.
- `assets/graphics/maps/S_chengdu.json`, `assets/scenario/hero/explore31v_chengdu.json`: 양양성 재사용을 폐기하고 100% 파촉 건물·대나무·매화 기반 내륙 대도시 `S_chengdu` 신규 제작.
- `assets/graphics/maps/S_wudu_camp.json`·`S_yangping_pass.json`, `assets/scenario/hero/explore31v_camp.json`·`explore32v_camp.json`·`explore34v_yangping.json`: 무도·양평관 남쪽을 성벽·해자 없는 산악 협곡 야전 진지(`S_wudu_camp`)로, 양평관 방어를 **좌하↔우상(SW-NE)** 절벽 관문(`S_yangping_pass`)으로 신규 제작해 `S_luzhi_camp` 중복 도배 전면 제거.
- `assets/scenario/hero/explore33v_camp.json`: 단계 회전 탐험을 관우 시점 양양성(`S_xiangyang`)으로 전환. `assets/graphics/index.json`에 신규 7종 등록.
- 검증: `_mapcheck`(7종 모두 경고 0건), `go test ./internal/scenes`, `mapaudit` 1배율 51장 렌더링 및 육안 확인. 리포트: `result/20261206/act3v-maps-remake/report.md`.

## 2026-12-06 가상 3막 (`28v`~`34v`) 탐험맵·시나리오 씬 1배율 전체 감사 캡처 도구(`mapaudit`) 및 리포트

- `internal/gui/uidemo_mapaudit.go`: 지정한 챕터(`-stage 28v,29v,...`)의 모든 탐험 구역(주인공+NPC)과 시나리오 씬(출연 인물 전원)을 1프레임·1배율 원본 캔버스로 일괄 PNG 저장하는 `mapaudit` 데모 추가.
- 결과물: `result/20261206/act3v-maps-audit/report.md` (탐험 18장 + 씬 31장 = 총 49장 1배율 임베드 및 부조화 재사용 요약).

## 2026-12-06 34v 양평관 방어(`B34V`) 수비대 5명 조정 및 `scenario-impl` 리포트·트레이스 MP4 완료

- `assets/scenario/hero/stage34v.json`: 초기 양평관 수비대를 5명(`Max: 5`, 동문 곽준·황충·법정 + 내성 2명)으로 축소하고, 장합 선봉대 2칸 이격(`x=13..15`)·하후상 남익대 `react` 전환으로 `rule` AI 기준 난이도 `중`(**`+2`**, Lv53, 4/5승, 평균 11.0턴)에 맞춤.
- 검증·산출물 (`scenario-impl` 절차): `_autoplay trace -want-win`(Lv53 seed 2, 12라운드 승리) → `_uidemo-vm -ui autoplay` 검증 리플레이 MP4(`b34v_clear.mp4`, 17497f), 전투맵·탐험맵·한중/남정 씬 PNG 캡처 및 `result/20261206/34v-impl/report.md` 작성.

## 2026-12-06 가상 3막 34v 양평관 방어(`B34V`) 전용 맵(`map34v.json`) 및 삼면 포위 개편

- `assets/scenario/hero/maps/map34v.json`: 양평관을 서쪽(`x=2..6`)에 두고 북쪽 진창 산관 도로(`x=15..18`), 남쪽 정군산 구릉(`y=16..20`), 동쪽 한중 대로(`x=8..29`)를 배치한 전용 맵(`30×22`) 제작 — `map31v.json` 공유 시 서쪽 절반이 비어 보이던 문제 해소.
- `assets/scenario/hero/stage34v.json`·`explore34v_yangping.json`·`story34v.json`: 하후연군을 21기 3제대(장합 선봉 7 + 하후상 남익 6 + 하후연 본대 8) 대군으로 증강, 2턴 북쪽 산관(장비·방통 + 진창 선봉 NPC 3기)과 3턴 동쪽 대로(제갈량·조운·위연 + 상용 선봉 NPC 2기) 원군 합류로 삼면 포위 구도 구현, 탐험·전후 대사 정합성 반영.
- 검증: `jargon.tsv`(0건), `_facecheck B34V`, `go test ./internal/scenes`, `_autoplay calibrate -player rule -route virtual -stage B34V`(`+1`, Lv52, 5/5승, 평균 8.4턴), `B34V.png`·`B34V_play.mp4`(Lv52, 10800f) 갱신.

## 2026-12-06 가상 3막 34v 양평관 방어(`B34V`) 구현 및 `battleplay` 스케일 일치

- `assets/scenario/hero/story34v.json`·`explore34v_yangping.json`·`stage34v.json`·`assets/scenes/ch34v.json`·`scenario.json`·`chronicle.json`: 가상 3막 34v 양평관 방어 추가 — 한중 본영(하후연의 철군령 거역) → 황충 시점 양평관 수비 탐험 → `B34V`(양평관 `map31v.json` 공유, 3막 상위 병종 하후연·장합·하후상군, 관청 `(19,8)` 방어, 6턴 장비·방통 서쪽 원군 합류, 황충-하후연 일기토) → 남정 한중왕 즉위.
- `internal/gui/uidemo_battleplay.go`: `e.SetDamagePct(storage.DefaultScalePct)`·`e.SetXPPct(storage.DefaultScalePct)` 적용 — `_autoplay calibrate`와 동일한 피해·경험치 스케일로 플레이 영상을 녹화하도록 일치.
- 검증: `jargon.tsv`(0건), `_facecheck B34V`, `go test ./internal/scenes`, `scenegraph`(34v 0건), `_autoplay calibrate -player rule -route virtual -stage B34V`(`+3`, Lv54, 4/5승, 4.0턴), `B34V:hard:54` 60fps 승리 영상(`4라운드 승리`, `result/20261206/34v-yangping-defense/B34V_play.mp4`).

## 2026-12-06 연의 31r 낙성 · 낙봉파 전투 구현 및 특성 습득 소모품(`봉추의 병법서`) 추가

- 사용자: `31r 낙성 · 낙봉파 전투` 기획·구현 및 보조목표 보상으로 소모 시 `연환`(`chain`) 특성을 영구 습득하는 `봉추의 병법서` 구현 요청.
- `internal/content/{vocab,content,validate}.go`, `internal/core/{api,combat,formation}.go`, `learn_trait_item_test.go`, `internal/gui/{command,party,officer_window,insu}.go`, `assets/data/items.json`: 비전투 소모품 효과 `learn_trait`(`ItemLearnTrait`)과 `pangtong_manual`(`봉추의 병법서`, 소모 시 `연환` 습득) 엔진·GUI·단위 테스트 구현.
- `tools/mapgen/layouts/hero/map31r.txt`, `assets/scenario/hero/maps/map31r.json`: `34×28` 직교 낙성·낙봉파 맵(32r 재공략 공용, 서쪽 강·금안교 `wb-` 포함) 신규 제작.
- `assets/scenario/hero/{scenario,story30r,story31r,explore31r_camp,stage31r}.json`, `assets/scenes/ch31r.json`: `31r` 등록·연결, 부수관 군의·진영 탐험·흰 말 대여·1턴 방통 전사(`remove`) 및 위연 혼란·장임 매복/동쪽 차단 돌파·전후 빈 안장 및 관평 형주 급파(`leave`) 구현.
- 검증: `internal/content`, `internal/scenes`, `TestLearnTraitConsumableItem`, `jargon.tsv`(0건), `_facecheck B31R` 통과, `rule` AI(`hard · romance`) **`+2 (Lv48, 4/5, 3.8턴)`**으로 목표 난이도(중 `+2~+5`) 달성, 전투맵·탐험맵·씬 3장 PNG 및 Lv48 4턴 클리어 MP4(`B31R_lv48_clear.mp4`, 5,216프레임 검증) 완료. 결과물: `result/20261206/31r-luocheng-impl/report.md`.

## 2026-12-06 연의 30r 부성·부수관 전투 구현 (`scenario-plan` → `scenario-impl`)

- 사용자: 공안 전투를 생략하고 29r 노숙 외교 담판에서 이어지는 30r 부성·부수관 전투(빼앗은 익주편 시작)를 `scenario-plan`으로 기획(직교 타일 그리드 산악 협곡 관문, 미방 포함 5인 형주 잔류)한 뒤 `scenario-impl`로 구현·캘리브레이션·PNG/MP4 리포트 생성 요청.
- `tools/mapgen/layouts/hero/map30r.txt`, `assets/scenario/hero/maps/map30r.json`: `24×20` 직교 산악 협곡 관문(양옆 `n--` 바위산에 직각 `c--` 관벽 맞물림, 성내 민가 없음, 단일 북문·남문·관아) 신규 제작.
- `assets/scenario/hero/scenario.json`, `story29r.json`, `story30r.json`, `explore30r_jiangling.json`, `assets/scenes/ch30r.json`: `30r` 챕터 등록 및 `29r` 연결, 방통·법정 합류, 관우·장비·조운·제갈량·미방 5인 형주 잔류(`leave`), 부성 연회·가맹관 군량 거절·부수관 배웅 연회·전후 익주의 차가운 시선 씬 구현.
- `internal/gui/status_visual.go`: 머리 위 상태이상 마크(`confusion`·`disarm`·`seal`·`root`·`poison`) 회전 주기를 `statusMarkTurn` `1.2s → 4.8s`(회전 속도 1/4)로 완화.
- `tools/spellsim_confuse.py`, `assets/graphics/effects/spells/status_mark_{disarm,seal,root}.{png,json}`: 시인성이 떨어지던 기존 빨간 X 겹침 마크를 고대비 도트 아이콘으로 전면 개편 — `root`(부동: 은빛 고리·금빛 자물쇠), `disarm`(봉격: 붉은 사선으로 부러진 검), `seal`(봉책: 황지·주홍 글씨 도사 부적). 결과물: `result/20261206/status-visual-preview/status_marks_polished.png`.
- `assets/scenario/hero/story30r.json`, `explore30r_jiangling.json`: `c30r-leave-*` 6개 노드에 고유 `"Event"` ID 부여(`guanyu`·`zhangfei`·`zhaoyun`·`zhugeliang`·`mifang`·`zhoucang` 형주 잔류, 방통 사후 공명 원군 요청용 `guanping`은 익주 원정 유지).
- `assets/scenario/hero/stage30r.json`, `tools/mapgen/layouts/hero/map30r.txt`, `assets/scenario/hero/maps/map30r.json`: 평지 돌무더기(`d-r`) 4곳 제거, 개전 관내 익주군 14기 `confusion` 1턴 + `root`(부동) 3턴 적용, 성도 전령 3기 위치를 남문 밖(`y=13..14`)에서 관내 남문 앞(`10..12, 11`)으로 옮기고 3턴부터 `y=19` 탈출구로 도주하도록 조정해 차단 가능하게 개선 (`rule` AI `-1`, Lv44 4/5).
- `.claude/skills/scenario-plan/SKILL.md`, `.claude/skills/scenario-impl/SKILL.md`: 전술 맵 SVG의 `(u, v)` 직교 좌표·관문 규칙 및 `autoplay trace` 출력 경로(`reports/autoplay/`) 보완.
- 검증: `internal/content`, `internal/scenes`, `jargon.tsv`(0건), `_facecheck B30R` 통과, `rule` AI(`hard · romance`) **`+1 (Lv46, 5/5, 8.2턴)`**으로 목표 난이도(하 `-2~+1`) 달성, 1x 전투맵·탐험맵·씬 4장 PNG 및 Lv46 7턴 클리어 MP4(`B30R_lv46_clear.mp4`, 8,416프레임 일치 검증) 완료. 결과물: `result/20261206/30r-fushui-impl/report.md`.

## 2026-12-06 29r 황충 방문 합류·장완 부고·노숙 외교 담판 반영 및 `scenario-plan` SVG 임베드 규칙 보완

- 사용자: 29r 전후 서사에서 황충 합류를 위연 합류 후 유비의 황충 자택 방문(한현 장례 예우)으로 분리하고 `철태궁`을 황충 초기 장착 무기로 변경, 관청 복귀 시 장완이 유기 부고를 전하도록 수정, 공안 전투 대신 유기 사후 노숙 조문·입촉 저지·강하 할양 외교 담판으로 다음 스토리 연결, `scenario-plan` 스킬에서 전술 맵 SVG를 기획서 MD 본문에 임베드하도록 수정 요청.
- `.claude/skills/scenario-plan/SKILL.md`: 산출물 `plan.md` 본문 안에 `![전술 맵 개략도](./map_overview.svg)`를 직접 임베드하도록 규칙 갱신.
- `assets/data/characters_story.json`: `huangzhong`의 기본 장착 무기를 `short_bow`에서 `iron_core_bow`(`철태궁`)로 변경 — 합류 시 별도 바침 이벤트 없이 바로 장착 상태로 합류.
- `assets/scenario/hero/story29r.json`, `assets/scenes/ch29r.json`: `B29R` 전후 흐름을 위연 합류·반골 독대 → `c29r-huangzhong`(장사 황충의 집 `S_house`, 한현 장례 예우로 황충 합류) → `c29r-return`(관청 복귀, 장완 합류 및 유기 부고) → `c29r-lusu-1~3`(강릉 관청, 노숙 조문·형주 요구·오의 입촉 선언→숙소 안내→유비·제갈량 밀담→유장 종친 명분 저지→우리가 촉을 취하고 형주 반환·약조로 강하 선할양)으로 개편.
- 검증: `internal/content`(관련 로드·스토리·장비·특성 테스트), `internal/scenes/...`, `jargon.tsv`(0건) 통과. 결과물: `result/20261206/29r-huangzhong-and-lusu/summary.md`.

## 2026-12-06 시나리오 기획·구현 2단계 스킬(`scenario-plan`, `scenario-impl`) 추가

- 사용자: 향후 시나리오 개발 절차를 기획 스킬(배경·오리지널 스토리 정리, 단계별 이벤트/탐험/전투 흐름, 목표 난이도 하 `-2~+1`/중 `+2~+5`/상 `+6~+10`, 전술 맵 개략도 SVG)과 구현 스킬(컨셉 보호 규칙 하 `rule` AI 난이도 조정, 전투맵·탐험맵·씬 PNG + 80% 승률 레벨 클리어 MP4 리포트 MD 생성) 2개로 구성하고 Claude Code와 Antigravity 양쪽에 등록 요청.
- `.claude/skills/scenario-plan/SKILL.md`: 정사·연의 배경 조사, `storydb.py`/`fullstory.md` 기반 오리지널 해석 정리, `이벤트→탐험→전투` 단계별 흐름, 난이도 등급(하/중/상)·불변 컨셉 목록, 나침반 기준 전술 맵 개략도 SVG 제작 절차 정의.
- `.claude/skills/scenario-impl/SKILL.md`: 확정 기획안 기반 구현 순서(기존 세부 스킬 연계), `make test-design`/`jargon`/`_facecheck` 게이트, `rule` AI 난이도 캘리브레이션 및 **컨셉 훼손 시 중단·협의 규칙**, 전투맵·탐험맵·씬 PNG + `_autoplay trace`→`_uidemo-vm -ui autoplay -mp4` 클리어 영상 포함 최종 리포트 생성 절차 정의.
- `.agents/skills/scenario-plan`, `.agents/skills/scenario-impl`: Antigravity 워크스페이스 자동 인식을 위해 `.claude/skills/` 대상 심볼릭 링크 연결.
- 결과물: `result/20261206/scenario-workflow-skills/summary.md`.

## 2026-12-06 `수성` 양방향 개편, 친위대 `고군분투` 추가 및 상급 능력치 증가 특성 정리

- 사용자: `수성`을 성내 방어·정신 중 낮은 쪽을 높은 쪽까지 올리는 양방향으로 수정, `친위대`에 주변 8방 적 1기당 방어력 +4%인 `고군분투`(Cost 1200) 추가, `상서` `정신력 증가` 제거, `전차대` `방어력 증가` 추가, `발석거`·`의적` `공격력 증가`→`사기 증가` 교체 요청.
- `internal/content/vocab.go`, `assets/data/traits.json`, `internal/core/rules.go`, `internal/core/tier2_traits_test.go`: `FxSurroundedDefense`(`고군분투`, Cost 1200) 구현 및 `FxCastleDefenseMind`(`수성`)를 `hi := max(v[1], v[2]); v[1], v[2] = hi, hi` 양방향으로 수정, 단위 테스트 추가.
- `assets/data/classes.json`: `친위대`(6개, `surrounded_defense` 추가), `상서`(7개, `mind_increase` 제거), `전차대`(7개, `defense_increase` 추가), `발석거`(5개, `morale_increase` 교체), `의적`(5개, `morale_increase` 교체).
- 검증: `TestClassPoolDoesNotDuplicateAncestors`, `TestTier2NewTraits`(8/8), `go vet ./...` 통과.

## 2026-12-06 병종 풀 중복 감사 테스트, 전차·친위대 스탯 조정 및 종횡가 `확산`·`반전` 추가

- 사용자: 상위 병종 `Pool`의 하위 병종 특성 중복을 막는 `make test-design` 테스트 추가, `전차대`(`[16,12,5,9,9,19]`)·`친위대`(`[17,12,5,9,9,16]`) 스탯 조정, `종횡가`에 `확산`과 `반전`(책략 피격 시 적의 모든 강화 상태를 약화로 전환) 추가 요청.
- `internal/content/trait_prerequisite_audit_test.go`, `Makefile`: `TestClassPoolDoesNotDuplicateAncestors`를 신설하고 `DESIGN_CONTENT_RE`(`make test-design`)에 편입.
- `internal/content/vocab.go`, `assets/data/traits.json`, `assets/data/skills.json`, `internal/core/combat.go`, `internal/core/tier2_traits_test.go`: `FxSpellInvert`(`반전`, Cost 1000) 효과 및 `invertBuffs` 공용 헬퍼로 적대 책략 적중 시 강화→약화 반전 구현, 기존 원거리 `관통`(`penetrate_art`/`penetrate`)을 `찌르기`로 개명하고 신규 방어력 10% 무시 패시브 `FxArmorPierce`(`관통`, Cost 1000, 반격 포함) 구현 및 단위 테스트 추가.
- `assets/data/classes.json`: `전차대`·`친위대` 스탯 조정, `친위대`(중복 `charge_strike` 제거 → `armor_pierce` 추가, 5개)·`노기병`(중복 `close_shot` 제거 → `armor_pierce` 추가, 5개), `종횡가` 풀에 `spread`(`확산`)·`spell_invert`(`반전`) 추가.
- 검증: `TestClassPoolDoesNotDuplicateAncestors`, `TestTier2NewTraits`(6/6), `go vet ./...` 통과.

## 2026-12-06 상급 병종(발석거·전차대·연노병) 특성 보강 및 이엄·오의·유엽 개편

- 사용자: 5개 미만이던 상급 병종 3곳(`발석거`·`전차대`·`연노병`) 특성 보강(`투석`·`거치`·`돌격(ZOC무시)`·`칼날바퀴`·`연속공격강화`), `이엄` 근위병 전환, `오의` 발석거 특화(`팔방격(원)` 포함), `유엽` 책사+발석거 특성 3개 부여 요청.
- `internal/content/vocab.go`, `assets/data/traits.json`, `assets/data/classes.json`: `FxStoneMark`(`투석`, 피격 칸 돌무더기 `r` 생성), `FxEmplacedReach`(`거치`, 미이동 시 원거리 사거리 +2), `FxTrample`(`칼날바퀴`, 근접 공격 시 바퀴 양옆 칼날로 자신 기준 좌우 90° 2칸 40% 피해), `FxDoublePower`(`연속공격강화`, 2타째 피해 배율 +50%p) 신설 및 `발석거`(5개)·`전차대`(6개, `charge`+`trample`)·`연노병`(5개) 특성 풀 보강.
- `internal/core/rules.go`, `internal/core/combat.go`, `internal/core/api.go`, `internal/core/tier2_traits_test.go`: 4개 신규 효과 엔진 구현 및 단위 테스트 추가.
- `assets/data/characters_story.json`: `이엄`(`liyan`) 병종 `guards`(근위병)·장비(`copper_sword`) 전환, `오의`(`wuyi`) 특성을 `팔방격(원)`·`원거리 위력`·`저지`로 개편, `유엽`(`liuye`)에 `팔방격(원)`·`확산`·`귀모` 3종 부여.
- 검증: `TestTier2NewTraits`(4/4), `go vet ./...` 통과. 결과물: `result/20261206/tier2-pool-and-catapult-officers/`.

## 2026-12-06 제갈량 신규 특성 `책략모방` 추가

- 사용자: 제갈량(기존 특성 4개)에 4방 인접한 아군·적군의 책략을 사용할 수 있는 `책략모방`(특성치 1200) 특성 추가 요청.
- `internal/content/vocab.go`, `assets/data/traits.json`, `assets/data/characters_story.json`: `FxSpellMimic`(`spell_mimic`) 효과 키 및 `책략모방` 특성(`Cost: 1200`, `Kind: "talent"`, `Tone: "craft"`)을 신설하고 제갈량(`zhugeliang`)의 `Traits`·`Learn`에 5번째 특성으로 추가.
- `internal/core/engine.go`, `internal/core/rules.go`, `internal/core/api.go`, `internal/core/spell_mimic_test.go`: `Engine.unitSkills(u)`를 신설해 `FxSpellMimic` 보유 유닛이 4방(맨해튼 거리 1)에 인접한 생존 아군·적군의 책략(`Kind != physical && Tab != martial`)을 함께 사용할 수 있도록 `LegalActions`·`validateSkillUse`·`unitView`·`Strike`·`StrikeAtWorst`·`Threat`에 연동하고 단위 테스트 추가.
- 검증: `TestSpellMimic`, `internal/content` 로드·검증, `go vet ./...` 통과. 결과물: `result/20261206/zhugeliang-spell-mimic/`.

## 2026-12-06 상서 1회 방어 책략(`방호`·`방책`) 및 그래픽·효과음 추가

- 사용자: 회복계 상급 병종 `상서`에 물리 공격 1타를 막는 `방호`와 적대 책략(피해·혼란·약화 포함) 1회를 막는 `방책`, 각각의 십자 확산 책략(선행→후행 특성 4개)을 부여하고, 별개 버프 중첩·기본 1턴(연장 시 4턴)·기존 버프 효과음·시전/유지/차단 그래픽 효과를 함께 구현 요청.
- `assets/data/traits.json`, `assets/data/skills.json`, `assets/data/classes.json`, `internal/content/vocab.go`: `ward_physical`(`방호`, MP 26), `ward_physical_spread`(`방호 확산`, MP 52), `ward_magic`(`방책`, MP 30), `ward_magic_spread`(`방책 확산`, MP 60) 특성·책략 4종(`Duration: 2`, `Kind: "buff"`)을 추가하고 `상서`(`minister`) 특성 풀에 편입.
- `internal/core/combat.go`, `internal/core/ward_test.go`, `internal/ai/eval.go`: `ward_physical`의 물리 1타 완전 차단(`strike` 단위 소모로 연발 1타만 차단), `ward_magic`의 적대 책략(피해·상태이상·약화·혼합 적대) 1회 완전 차단(아군 회복·버프 비소모), 별개 버프 중첩 및 `lasting_buffs` 4턴 연장 검증 테스트와 AI 평가 가중치 추가.
- `tools/spellsim_ward.py`, `assets/graphics/effects/spells/ward_{physical,magic}_{aura,cast,break}.{png,json}`, `internal/gui/effects.go`, `internal/gui/status_visual.go`, `internal/gui/field.go`, `internal/gui/events.go`, `internal/gui/player.go`, `internal/gui/uidemo_wardfx.go`: 벡터 그리기를 전면 제거하고 알파블렌딩 기반 프리렌더링 스프라이트 시트 6종으로 교체 — 위쪽만 은은하게 막으며 외곽·하단으로 자연스럽게 퍼지는 3D 반구 지속 오라(`*_aura`), 흐릿한 빛·안개가 안쪽으로 뭉쳐지며 또렷해지는 시전 연출(`*_cast`), 피격 시 균열이 빛나며 반투명 파편과 빛가루로 깨져 발산하는 차단 연출(`*_break`) 및 기존 버프(`buff`)·차단(`block`) 효과음 연결.
- 검증: `TestWardPhysicalAndMagic`, `internal/content` 로드 검증, `internal/ai`, `go vet ./...`, `_uidemo-vm -ui wardfx -frames 560` 캡처(`wardfx-v4.mp4`, 주요 프레임 및 `wardfx-v3-sheet.png`) 시각 확인 완료. 결과물: `result/20261206/minister-ward-spells/`.

## 2026-12-06 `c26-bridge` 장판교 장면 보강 (맵 확장·흙먼지·조조군 52기·장비 가속)

- 사용자: `c26-bridge` 영상 35초 단축, `S_changban` 서남·동북 확장 및 서남 깊은 숲 조성, 촛불 연기 대신 굵은 흙먼지 이펙트 신설, 조조군 보병·기병 등 50여기 배치, 장비 공격 모션 1프레임/단계(`Tempo: 3`) 가속 요청.
- `tools/scene_maps/southern_routes.py`, `assets/graphics/maps/S_changban.json`, `assets/graphics/maps/S_changban_broken.json`: `S_changban`을 `origin=[-12, -34], grid=[65, 92]`로 서남(`+v`)·동북(`-v`) 각 8칸 확장하고 서남 깊은 영역(`v=14..24`)에 소나무·활엽수·고목·덤불 숲을 추가해 흙먼지가 숲에서 피어오르도록 재생성.
- `internal/gui/scene.go`, `internal/gui/scene_edit_side.go`, `internal/scenes/check.go`: 18겹 황토빛 픽셀 구름이 넓게 피어오르는 `dustcloud`(흙먼지) 씬 이펙트 신규 구현 및 검증/에디터 라벨 등록.
- `assets/scenes/ch26.json`: `c26-bridge`에 하후돈·선봉 3기·본대 48기(경보병·중보병·경기병·궁병) 총 52기 배치(나무 수관 겹침 회피) 및 전원 동북 퇴각 처리, 장비 모든 `attack`/`block`/`Strike`에 `Tempo: 3` 적용, `c26-br04` 카메라를 서남 숲 `[8, 17]`으로 이동해 `dustcloud` 3곳+`birds`를 3.5초간 보여준 뒤 `[8, -4]`로 스크롤 복귀(`Wait: 0.9`) 후 대사 출력.
- 검증: `go test ./internal/scenes/...` 통과, `cmd/_uidemo-vm -ui scenenode -frames 2100`으로 35초 `c26-bridge-v2.mp4` 및 주요 프레임 시각 검증 완료. 결과물: `result/20261206/c26-bridge-polish/`.

## 2026-12-06 전투 승리 연출 프리렌더링 일러스트·가산 빛 파티클 교체 (`victoryBanner`)

- 사용자: 벡터 기반 승리 배너 대신 프리렌더링된 일러스트(수묵·금박 띠, 손각 `승전` 낙관), 중앙 `승리`를 `NotoSerifKR`로 변경, 32×32 세제곱 감쇠(`(1-d/16)^3`) 흰색 빛 이미지를 가산 블렌드(`BlendLighter`)로 그려 아지랑이·빛 입자 연출 요청.
- `tools/illustrations/ui/victory-ribbon.png`, `victory-seal.png`, `prompts.md`: `codex-image`로 `4-ink-wash.png` 화풍 기준 승리 띠 및 손각 `승전` 낙관 원본 생성 및 프롬프트 기록.
- `ver5/assets/graphics/ui/victory-ribbon.png`, `victory-seal.png`, `victory-glow.png`: 투명 배경 후처리한 띠(1280×360)·낙관(128×256)과 32×32 세제곱 감쇠 빛 파티클 에셋 저장.
- `internal/gui/assets.go`, `internal/gui/victory_banner.go`, `internal/gui/victory_banner_test.go`: 벡터 띠·선·낙관·원을 모두 프리렌더링 이미지와 `BlendLighter` 아지랑이·빛 입자로 교체하고, 중앙 `승리`를 `NotoSerifKR` 900으로 통일.
- 검증: 관련 GUI 테스트·`go vet ./...` 통과, 10초 시퀀스 영상(`victory-10s-v2.mp4`) 및 데스크톱·모바일 캡처 시각 확인 완료. 결과물: `result/20261206/victory-banner/`.

## 2026-12-06 전투 승리 연출 강화 (`victoryBanner`)

- 사용자: 전투 종료 시 단순한 `승리` 사각형 띠만 뜨는 연출을 강화해 달라는 요청.
- `internal/gui/victory_banner.go`: 풀스크린 수묵·주홍·금선 띠 스윕, 붓글씨 `승리`, 붉은 낙관(`승전`) 타격 및 금빛 번쩍임, 전장 이름·`제N턴 · ○○군 승리` 부제·금빛 밑줄, 광택 스윕, 흩날리는 금빛 불티 연출과 클릭/Enter 건너뛰기·2배속 대응 구현 — 턴 배너·장수 소개와 통일된 수묵·붓글씨 화풍으로 승리의 여운을 강화.
- `internal/gui/game.go`, `internal/gui/view.go`, `internal/gui/player.go`, `internal/gui/windows.go`: 기존 단순 사각형 `banner`/`bannerT` 제거 및 `victoryBanner` 연결, 연출 동안 `busy()` 유지로 결과 창과 겹침 방지, 승리 효과음 중복 재생 방지(`victorySounded`).
- `internal/gui/victory_banner_test.go`, `internal/gui/uidemo_victory.go`: 승리 배너 대기·건너뛰기·고속 재생 단위 테스트 및 전장→승리 배너→공훈 시상대 결과 창까지 이어지는 10초 시퀀스 데모(`cmd/_uidemo-vm -ui victory`) 추가.
- `docs/presentation-ui.md`: 승리 배너 동작 및 확인 방법 기록.
- 결과물: `result/20261206/victory-banner/`.

## 2026-12-06 1~10장 시나리오 스크립트 점검 및 일괄 교정

- 사용자: 1~10장 시나리오 스크립트 점검 후 합의된 항목(7장 백마 약속·조조 퇴장 복구, 2장 노식 보병 500 지원, 방향·시간 오기, 8장 변수→동탁 추격전 및 당예개갑 분기, 1~3장 탐험 NPC 조건, 빈 막사 출입 제거, 번궁 하오체 등 말투·무기·지문 오류) 일괄 수정 요청(5장 주막 `Leave: true` 및 장비 개그 톤·간옹 제4의 벽·튜토리얼 NPC는 기존 유지).
- `assets/scenario/hero/story07.json`, `assets/scenes/ch07.json`: `c07-start` 술자리(`c07-a6`~`c07-a12`)에 공손찬 백마 약속과 조조 막사 밖 퇴장 전환 복구(공손찬 캐스트 및 이동 비트 추가), `c07-e1` 행군 시간 `새벽`→`밤`, 조조 어미(`다행이네`) 교정 및 괄호 지문 5건 제거.
- `assets/scenario/hero/story01.json`, `story02.json`, `story03.json`, `story04.json`, `story08.json`, `story09.json`, `story10.json`, `assets/scenes/ch10.json`: 2장 장사성 `남·북·동` 및 노식 보병 500 지원 대사 추가, 3장 `영천 동쪽 울타리`·회상 `그날 낮` 수정, 4장 유비 `소인`·도겸 반말·장비 `형님`·괄호 지문 수정, 8장 괄호 지문 제거, 9장 번궁 합쇼체 전환 및 유비 말투 교정, 10장 중복 분기(`c10-01`/`c10-b1`) 정리·조운/유비/공손찬 말투 교정.
- `assets/scenario/hero/explore01.json`, `explore02.json`, `explore03.json`, `explore05.json`, `explore05_town.json`, `explore06.json`, `explore07.json`, `explore08.json`, `explore09.json`, `explore10.json`: 1~3장 타이밍 불일치 NPC `If` 조건·사실관계 보완, 1장 `camp_tent` 및 5·6·7장 빈 막사 4곳 출입 제거, `explore05_town.json` 간옹 `Whereabouts` 교정, 5·6장 무안국 스프라이트 `pikeman` 교체 및 하후돈 평어·괄호 지문 정리, 8장 `견습공` `동탁 추격전` 반영 및 `flag-bianshui-lubu` 분기 추가, 9·10장 번궁 합쇼체 및 10장 관우 `"창 쓰는 법"`→`"마상 무예"` 수정.
- `assets/scenario/hero/stage02.json`, `stage05.json`, `stage06.json`, `stage08.json`, `stage09.json`, `stage10.json`: 2장 유비 파재전 하오체·관우/하후돈 말투 교정, 5장 사수관 승리 문구(`화웅 격파`) 및 관우 마무리 대사 보완, 6장 여포/관우 대사 교정, 8장 유비 하게체 교정, 9장 안량 일기토 제목 `칼`→`창` 통일, 10장 원소 어미 통일.
- 검증: 40개 JSON 파싱 및 `ch07`/`ch10` 씬-노드 참조 통과, `go test ./internal/scenes/... ./internal/session/...` 전원 통과(`content`·`duel`의 1~10장 관련 테스트 전원 통과). 결과물: `result/20261206/ch01-10-script-fixes/summary.md`.

## 2026-12-06 `c26-bridge` 장판교 스토리 장면 구현 및 캡처

- 사용자: 안 A 바탕에 조조군 선봉 연속 돌파 시도를 장비가 단칼에 격퇴 → 하후돈 돌격 후 돌파 효과로 밀려남 → 뒤쪽 숲 흙먼지 → 조조군 철수 → 장비가 다리를 끊고 퇴장하는 `c26-bridge` 장면 구현 요청.
- `assets/scenario/hero/story26.json`: `c26-battle`과 `c26-camp` 사이에 `c26-bridge`, `c26-br01`~`c26-br05` 노드 추가.
- `assets/scenes/ch26.json`: `S_changban` 장판교 구역(`u=8, v=-3..3`)에서 장비(`zhangfei_heavy_cavalry`)·하후돈(`heavy_cavalry`)·조조 선봉 5명 배치, 연속 `Strike+Kill`(`Fall`), 하후돈 `Strike+Crit+Push:3`, 남쪽 숲 `smoke`+`birds`, 조조군 철수, 장비 다리 파괴(`attack`+`Shake`) 후 `Exit` 연출 구현 및 `scenefmt` 포맷.
- 검증: `go test ./internal/scenes/...` 통과, `cmd/_uidemo-vm -ui scenenode`로 `c26-bridge.mp4` 및 주요 프레임 시각 검증 완료. 결과물: `result/20261206/b26-bridge-scene/`.

## 2026-12-06 B26 장판교 `bridge-roar` 전투 컷신 제거 및 스토리 장면 시안 3종 작성

- 사용자: 조운이 다리를 건넌 뒤 전투 안에서 나오던 장비·하후돈 `bridge-roar` 이벤트를 제거하고, 스토리 장면(`c26-bridge`)으로 옮기기 위한 대본·연출 시안 작성 요청.
- `assets/scenario/hero/stage26.json`, `internal/core/changban_content_test.go`: `bridge-roar` 이벤트 제거 및 승리 조건을 `at:zhaoyun:70`으로 단순화(장판파 테스트 4/4 통과).
- `c26-bridge` 대본·연출 시안 3종 HTML 비교 페이지 작성: `result/20261206/b26-bridge-scene-draft/drafts.html`.

## 2026-12-06 B26 장판파 전투 개편 (보조목표·적 AI·배치·대사·조운 매 턴 패기)

- 사용자: B26 장판파에서 "장판교 건너편엔 조운만 간다" 보조목표 제거, 조운↔장비 원거리 대화 및 소극적/홀드 적 AI 수정, 가까운 조조군 약화 + 멀리서 오는 조조 대군과 흩어진 아군 보병·민중 배치, 조운 매 턴 패기 부여 요청.
- `assets/scenario/hero/stage26.json`: `bridge` 보조목표·`Area 76`·`bridge-left*` 이벤트 제거, 시작 컷신 대사를 위치에 맞는 독백/외침으로 수정(`bridge-spotter` `NW` 회전 포함, `-listen` 경고 0건), 근접 추격군(`wenpin-force`·`archers`) 전원 `assault` + 약화(`rabble Shift -0.07`, 문빙 `Shift -0.15`), 원거리 조조 대군(`y=3..7`) 1턴부터 `assault` + 흩어진 아군 보병 6기·민중(`refugees`) 6기 배치, 조운 매 아군 턴 패기(`zhaoyun-ambition`, 5능력치 +20) 추가.
- `internal/core/changban_content_test.go`: 제거된 `TestStageChangbanBridgeObjective`를 `TestStageChangbanAmbitionAndForces`(매 턴 패기, 피난민·패잔병 배치, `hold` 적 없음 검증)로 교체.
- 검증: 장판파 테스트 4/4 통과, `-listen` 경고 0건, `hard` 기준 Lv39 `10/10` 및 MP4(`B26-changban-lv39.mp4`) 검증 완료. 결과물: `result/20261206/b26-changban-redesign/`.

## 2026-12-05 `calibrate` 고속화, 캠페인 성장·절약형 `growth` AI 추가, 서주·박망파 MP4 제작

- 사용자: `calibrate` 고속화(스냅샷 재사용·조기 중단·코어 풀가동), 기존 `rule`은 유지하면서 경험치·아이템 절약을 노리는 `growth` AI 추가, 서주(B12)·박망파(B24) MP4 녹화 요청.
- `internal/autoplay/calibrate.go`: `(stage, level)`당 준비 스냅샷 1회 생성 후 시드만 바꿔 재사용(`prepareStageSnapshot`/`playStageFromSnapshot`), 이진 탐색 조기 중단(`earlyStop`), 최대 3개 스테이지 동시 실행으로 코어 유휴 손실 제거.
- `internal/ai/eval.go`, `tactics.go`, `internal/autoplay/prep.go`, `cmd/_autoplay/main.go`: `Eval.ConserveItems`(긴급 시에만 HP 아이템 사용, MP 아이템 보존)·`Eval.FarmKills`(턴 여유·안전 상태에서 조기 클리어 억제 후 잔여 적 격퇴) 및 `-player growth`(`NewGrowthPlayer`) 추가 — 기존 `rule`/`ai.Player` 동작은 불변.
- 비교 검증(`hard` 연속 캠페인 시드 1~3): `rule` 0/3 B06 돌파(최고 레벨 점수 10.0, B06 자금 1,400~1,500금) → `growth` **2/3 B06 돌파**(시드 1 B09 거록 도달, 레벨 점수 **16.7**, B06 자금 **2,800~4,400금**).
- MP4 3편 렌더링·상태 일치 검증 완료: `B12-xuzhou-lv20.mp4`(10R, 13,295f), `B18-xuzhoucheng-lv36.mp4`(14R, 14,865f), `B24-bowang-lv40.mp4`(20R, 23,182f). 결과물: `result/20261205/calibrate-fast-growth-and-videos/`.

## 2026-12-05 전투 엔진 `occupied`·`zoc`·`around` 무할당 순회 및 `swing` 캐시 최적화

- 사용자: `calibrate` 소요 시간 원인 프로파일링 및 단순한 구조의 성능 개선 요청.
- `internal/core/rules.go`, `combat.go`: 반환값이 정렬 순서에 의존하지 않는 `occupied()`, `zoc()`, `around()`에서 매 호출마다 `keys(e.unitIDs)`로 슬라이스 할당·문자열 정렬하던 부분을 `e.unitIDs` 직접 순회로 변경(`around`는 8칸 × 전체 순회를 1회 순회로 축소).
- `internal/ai/eval.go`: `swing()`에서 매 칸마다 재계산되던 `e.StrikeAtWorst`를 `x.worsts` 맵에 캐시.
- `cmd/_autoplay/main.go`: `-cpuprofile`, `-memprofile` 플래그 추가.
- `internal/core/engine.go`: `fxOf()`가 매 호출마다 `traits()`의 `map[string]bool` 생성과 `keys()` 정렬을 거치던 부분을 스택 버퍼(`[32]string`) 기반 중복 제거로 변경(할당 0).
- `internal/ai/eval.go`: `rankEval` 시작 시 살아있는 아군/적군 슬라이스(`allyUnits`, `enemyUnits`)를 1회 캐시해 `opponents()`의 반복 슬라이스 할당 제거.
- 검증(B24 Lv40 20R 1전투): JSONL 트레이스 **100% 비트 일치**, 전투 CPU 시간 **`13.12s → 4.49s`(2.92배 단축)**, 힙 할당 **`8.00GB → 2.47GB`(69% 감소)**.

## 2026-12-05 개량된 전술 AI 거록·계교·소패 MP4 제작 및 연의 27개 전 구간 재측정

- 사용자: 개량된 전술 AI(아이템 제한 + 전술 영향맵)로 거록(B09)·계교(B10)·소패(B15) MP4 제작 및 연의 27개 전 구간 재측정 요청.
- MP4 3편 렌더링 및 상태 일치 검증 완료: `B09-julu-lv18-v2.mp4`(8R, 7,786f), `B10-jieqiao-lv22-v2.mp4`(6R, 7,961f), `B15-xiaopei-lv26-v2.mp4`(11R, 21,964f).
- 연의 27개 전 구간 재측정(`hard`, `romance`, `rule`, 아이템 제한 적용, 10회 중 8승): 27개 전부 달성, 평균 오프셋 `+1.63`, 중앙값 `+2.0`, 범위 `-10 ~ +13`. 최난관 구간은 B16 하비(`+13`), B21 여남(`+12`), B18 서주성(`+9`), B19 연주(`+9`). 결과물: `result/20261205/tactical-ai-videos-and-full-calibrate/`.

## 2026-12-05 전투 AI 로직 개선 및 전술 영향맵 도입 (거록·계교 집중 개량)

- 사용자: 아이템 제한 적용과 함께 위협맵·전술맵 도입 및 전투 행동 판단 로직을 거록(B09)·계교(B10) 중심으로 로그 기반 반복 개량 요청.
- `internal/core/waypoint.go`: `StoryGear` 모드에서 `waypointStock=9` 전체 아이템 지급 대신 시기별 기본 회복약만 소량 지급하는 `storySupplies` 추가(아이템 ID 하드코딩 없이 `Effect`·`Price` 기반).
- `internal/ai/tactics.go`: 지형 보정맵(`Move.Factor`), 아군 집결맵, 군주 호위/길막맵, 집중 화력 점사맵, 원거리 카이팅, 치유 유도 전술맵(`tacticalMaps`) 신규 추가.
- `internal/ai/eval.go`: `action`·`stayRisk`의 `risk` 이중 감산 버그 수정, 병법 없는 무장 MP 아이템 금지·가격 반영·AI 동맹 아이템 사용 금지, 사거리 밖 허공 `counter`/버프 금지, 비군주 전위의 2턴 공포 후퇴 제거 및 치명타 안전마진(35%)·반격/막타 위협 제거·`move`/`action`/`wait` 대칭 보정 적용.
- 측정 결과(`hard`, `rule`, 아이템 제한, 10회 중 8승): B09 거록 `+8(Lv21)` → **`+5(Lv18)`**(-3레벨, 1차 승급 전 8/10), B10 계교 `+8(Lv23)` → **`+7(Lv22)`**(7.2턴), 회귀 검증 B05 사수관 `0(Lv7, 8/10)` 정상화, B15 소패 `+10(Lv32)` → **`+4(Lv26)`**(-6레벨). 결과물: `result/20261205/tactical-ai-improvement/report.md`.

## 2026-12-05 사수관·거록·계교·소패 autoplay 플레이 트레이스·MP4 제작

- 사용자: 사수관(B05)·거록(B09)·계교(B10)·소패(B15) 4개 스테이지의 `autoplay` 플레이를 MP4로 제작 요청.
- `internal/autoplay/calibrate.go`, `cmd/_autoplay/main.go`: 지정 스테이지·정확한 레벨·`StoryGear` 조건에서 `uidemo-vm -ui autoplay`용 JSONL 트레이스를 기록하는 `TraceStageAtLevel` 및 `trace` 서브커맨드(`-stage`, `-level`, `-want-win`, `-out`) 추가.
- `B05`(Lv2, 15R), `B09`(Lv20, 9R), `B10`(Lv20, 15R), `B15`(Lv32, 10R) 트레이스 기록 후 `cmd/_uidemo-vm -ui autoplay`로 4개 MP4 렌더링·상태 일치 검증 완료. 결과물: `result/20261205/autoplay-stage-videos/`.

## 2026-12-05 autoplay 스테이지별 난이도 측정(`calibrate`) 기능 추가 및 연의 전 구간 측정

- 사용자: 매우 어려움(`hard`, 기준 레벨 `1 + round(1.5 × (n - 1))`) 기준 연의 끝까지 각 스테이지에서 10회 시도 시 8회 이상 승리하는 최소 레벨(기준 레벨 대비 오프셋)을 자동 측정하는 기능을 `autoplay`에 추가하고 실행 요청.
- `internal/core/waypoint.go`: `Start`에 `ExactLevel`(합류 레벨보다 낮더라도 정확한 레벨·특성치·승급 병종으로 설정)과 `StoryGear`(미래 장비 전체 지급 대신 해당 시점까지 획득한 스토리 장비 + 장별 일반 장비 티어만 유지) 옵션 추가 — 기존 웨이포인트 점프 동작은 유지하면서 스테이지별 정확한 레벨·장비 조건 측정 지원.
- `internal/autoplay/calibrate.go`, `calibrate_test.go`: 루트별(`romance`, `virtual`, `all`) 전투 웨이포인트 필터(`RouteBattleNodes`)와 스테이지별 이진 탐색 기반 8/10 달성 오프셋 자동 측정기(`Calibrate`, `CalibrationReport.Markdown`) 구현 및 단위 테스트 추가.
- `cmd/_autoplay/main.go`: `calibrate` 서브커맨드(`-route`, `-stage`, `-trials`, `-target`, `-min-offset`, `-max-offset`, `-md`, `-out`) 추가.
- 측정 결과(`hard`, `romance` B01~B27R, `rule`, 오프셋당 10회, 목표 8/10): 27개 전 스테이지 달성(평균 오프셋 -0.11, 중앙값 0.0, 범위 -10 ~ +10). 결과물: `result/20261205/autoplay-difficulty-measure/` (`hard-romance-rule.md`, `hard-romance-rule.json`).

## 2026-12-05 부관 보유 특성 UI 표시 및 중복 학습 확인 팝업 추가

- 사용자: 부관이 이미 배운 특성은 목록에서 UI로 구분해 보여주고, 배우기 클릭 시 하이라이트된 경고 팝업으로 한 번 더 확인하도록 구현 요청(프로토타입 승인).
- `internal/gui/trait_catalog.go`: `traitEntry`에 `deputy`·`deputyStack` 필드와 `traitStacksWithDeputy` 헬퍼 추가; `updateLearning`이 `"party"` 위에 `"learn_confirm"`이 열려도 레벨업 학습을 닫지 않도록 `!slices.Contains(g.overlays, "party")`로 수정.
- `internal/gui/ui_kit.go`: `shelvesOf`에서 살아 있는 부관 보유 특성을 채우고, `traitChipW`·`traitChip`이 비합산 중복 특성은 부관 파랑 틴트·파랑 점선 + `부관` 배지(합산 가능한 능력치 증가 특성은 기존 초록 점선 + `부관` 배지)로 그리도록 수정; `traitCardStyled`에 `[부관 보유]` 배지와 안내 색 지원 추가.
- `internal/gui/officer_cards.go`, `internal/gui/unit_window.go`: 부관 보유 특성 선택 시 설명 카드에 `[부관 보유]` 배지 및 중복/합산 안내를 표시하고, 비합산 중복 특성의 `배우기` 클릭 시 확인 팝업(`askLearnConfirm`)을 열도록 수정.
- `internal/gui/game.go`, `internal/gui/windows.go`: `learnConfirm` 상태와 `"learn_confirm"` 오버레이(`drawLearnConfirm`, 강조 경고 박스 + `그래도 배우기` / `취소`) 추가.
- `internal/gui/modal_flow_test.go`, `internal/gui/uidemo_deputy_trait.go`: 단위 테스트(`TestDeputyTraitShelfAndConfirmOverlay`) 및 인게임 캡처용 데모(`deputy_trait`) 추가.
- 결과물(실제 인게임 캡처 2종): `result/20261205/deputy-trait-ui-confirm/`.

## 2026-12-05 부관이 가진 특성을 주장이 못 배우는 버그 수정

- 사용자: 간옹(부관 고순, 남은 특성치 1000)의 병종 특성 `공성(1000)`이 비활성으로 표시되며 하단에 `특성치가 0 모자랍니다 (1000 필요, 1000 있음)`가 뜨고 배워지지 않는 버그 보고.
- `internal/core/engine.go`: `learnable`이 이미 보유한 특성을 거를 때 부관 특성까지 포함하는 `e.traits(c)` 대신 본인 보유분(`innate`·`Learned`·장비 `Traits`)만 검사하도록 수정 — 부관이 배운 특성이 주장의 학습을 막는 문제 해소(선행 특성 `Requires` 판정은 기존대로 `e.traits(c)` 유지).
- `internal/gui/officer_cards.go`, `internal/gui/unit_window.go`: `!picked.learnable`이면서 `picked.requires == ""`인 경우(예: `LearnAfter` 미도달) `!picked.affordable` 분기로 떨어져 `특성치가 0 모자랍니다` 같은 문구가 나오지 않도록 `"아직 배울 수 없습니다"` 분기 추가.
- `internal/core/core_test.go`: `TestDeputyTraitDoesNotBlockLeaderLearning` 추가.
- `docs/logic-traits.md`: `learnable` 설명에 부관이 가진 특성은 본인의 학습을 막지 않음을 명시.
- 결과물: `result/20261205/fix-trait-learn-bug/`.

## 2026-12-05 장비 술집 술상(`table_wine`) 소품 다시 제작

- 사용자: 장비 술집(`S_tavern`)의 책상(`table_wine`)이 위쪽으로 불룩 튀어나와 보여 이상하므로 다시 제작 요청.
- `../tools/unit3d/props.py`: `table('wine')`의 상판·에이프런·다리를 또렷하게 다듬고, 나무 상판(`PLANK`)과 같은 갈색으로 뭉개져 혹처럼 보이던 술병(`JAR`)을 주점 카운터(`counter`)·술독(`wine_jar`)과 통일된 적갈색 도기 술병(`CLAY`/`CLAY_DARK`) + 삼베 마개(`HEMP`)와 밝은 백자 술잔(`LINEN`) 2개로 교체, 높이와 위치를 낮춰 상판 윤곽 위로 불룩 튀어나오지 않게 수정.
- `../tools/spritetool/assets/ver4-props/props.png`, `props.json`, `assets/graphics/map/props.png`, `assets/graphics/index.json`: `props.py` 재빌드 및 `ver5` 반영(`table_wine`: 25×23 pivot [13, 17] → 27×20 pivot [14, 14]; 그 외 모든 소품 픽셀·피벗 동일 검증).
- 결과물(`c01-e-tavern` 인게임 전/후 캡처 및 8배 스프라이트 비교): `result/20261205/tavern-table-wine-remake/`.

## 2026-12-06 스토리·탐험·전투맵 6축 평가 체크리스트 문서화

- 사용자: 정리된 스토리 평가 기준과 전투맵의 실제 전장·서사 묘사 일치 기준을 `story-writing.md`와 `AGENTS.md`에 반영 요청.
- `ver5/docs/story-writing.md`: 6축 평가 체크리스트(서사 핍진성·대사 호흡·인물/어휘·연출/체험·탐험 NPC 배치/검증·전투맵과 실제 전장 및 서사 묘사 일치) 섹션 추가.
- `AGENTS.md`: 위 6축 평가 체크리스트 및 전투맵의 실제 전장·서사 묘사 1:1 일치 원칙 반영.

## 2026-12-06 24장 분기 ~ 연의모드(25~26장) & 가상모드(25v~31v) 개편 및 NPC 배치 정비

- 사용자: 연의모드와 가상모드의 분기 핍진성 확보, 26장 장판교/미부인/조운 귀환 연출 보강, 가상모드(25v~31v) 스크립트 자연스러움 및 양양 아군 과밀·`scenegraph` 누락 정비 요청.
- `assets/scenario/hero/story24.json`, `assets/scenes/ch24.json`: 채모 군량 압박 해결 직후 유비·제갈량 독대 분기(`c24-private`) 신규 추가(연의: "먼저 배신하면 싸우겠다"·박망파 후 유기 호출 유지 / 가상: 박망파 전 유기 강하 선파견·제갈량 신야 잔류).
- `assets/scenario/hero/story25.json`, `assets/scenes/ch25.json`: 연의모드 양양 야습·신야 화공 승낙(`c25-office`) 보강, 번성 가는 길(`c25-hill`) 백성 동행 변수에 관우·장비 지지 및 서서 영천 회수 대사·제갈량 양양 백성 위탁 및 강하 철수 계획 반영.
- `assets/scenario/hero/story26.json`, `assets/scenes/ch26.json`: `c26-hill` 유비 일행을 다리에서 남쪽으로 이격 배치하고 장비 공격 모션 대신 씩씩한 대사(`c26-h10~11`) 추가, `c26-village` 바닥 `broken_spear`·시체(`Pose: "lie"`) 배치 및 미부인 안 보이는 위치 탐색 구도 분리, `c26-camp` 조운 귀환 후 유비 실패감·자책(`c26-c05~c06b`) 추가.
- `assets/scenario/hero/story25v.json`, `assets/scenes/ch25v.json`: `c25v-z01~02` 중복 제거, 제갈량 조조 남하 선제 포착·이적 급보·양양 기습/신야 방화 거절·강동 선출발 반영, `c25v-gate`를 한수 길목 장윤 수군 물길 차단·서서 강릉 선회 판단(`c25v-river`)으로 교체.
- `assets/scenario/hero/story26v.json`, `story27v.json`, `explore27v_town.json`: 곽준 환영 개문 대사·장강 본류 합류 대사·위연 부곡장 설정 제거(강릉파, 자 문장) 반영, 주유 `"유 예주"`→`"유 황숙"`, `explore27v_town` 아군 슬림화 및 `Whereabouts` 기록.
- `assets/scenario/hero/story28v.json`, `story29v.json`, `explore28v_xiangyang.json`, `explore29v_xiangyang.json`, `assets/scenes/ch28v.json`: 양양 아군 과밀(13→6명, 9→5명) 해소·주민 보강·`Whereabouts`·`"유비의 관저"`(`Residence: "large"`) 정비, 서서 `"신야에서 데었으니"`·방통 `"유 예주"`·장문 분할·초면 자 자기소개 제거·유기 임종 호흡 보강(+장완 대사)·법정/맹달 상용 샛길 통합.
- `assets/scenario/hero/story30v.json`, `story31v.json`, `explore30v_jiameng.json`, `explore30v_after.json`(신규), `explore31v_chengdu.json`(신규), `explore31v_camp.json`, `assets/scenes/ch30v.json`, `ch31v.json`: 가맹관 진지 탐험(`explore30v_after`) → 방통 대화 → 보급 차단·익주 장수 탄식(`c30v-shortage`) → 2차 공세 직후 성벽 시체·파서/상용 보급 합류(`c30v-after2`) → 성도 격론·유장 결단·유순 사자(`c30v-chengdu`, `c30v-liuxun`) → 출구 클릭으로 성도 성문 밖 유장 영접(`c30v-surrender`) 구현; 31v 성도 관청 → 성도 탐험(`explore31v_chengdu`) → 성문 클릭 → 가맹관 막사 회의(`c31v-camp-council`) → 하후연·왕평·조운 대사 보강 및 `Whereabouts`·`Population` 정비.
- 결과물: `result/20261205/virtual-mode-review/` (`report.md`, `divergence_ideas.md`, `revision_plan.md`, `full_script_and_staging.md`).

## 2026-12-05 23~25장(강하 전투 후 ~ 신야 수공) 시나리오 스크립트 및 NPC 배치 개선

- 사용자: 강하 전투 이후~신야 수공(23~25장) 구간의 스크립트 자연스러움과 양양 아군 과밀 배치 문제 개선 요청.
- `assets/scenario/hero/explore23_xiangyang.json`, `explore23.json`, `explore24.json`, `explore24b.json`, `explore25_back.json`, `explore25_report.json`: 양양성 강하 보고 시 아군 5인 배치를 조운·이적으로 슬림화, 23장 융중 관우·장비 분신 해소(`!flag:c23-alarm`), 24장 신야 관청 연회 전후 대사 분기 및 박망파 출진 직전 8인 과밀 정리, 25장 문병 후 양양 복귀 동선은 유지하되 문병 전과 중복된 주민·병사 대사를 삼엄해진 공기로 전면 교체.
- `assets/scenario/hero/story23.json`, `assets/scenes/ch23.json`: 적로 성문 반환에서 유표 속말·이적 귀띔을 빼고 신야 도착 직후 이적 문답 장면(`c23-dilu-talk`) 신규 추가, 서서 호칭 통일(`황숙`→`주공`) 및 '동굴과 등불' 비유·성루 재천거 중복 제거.
- `assets/scenario/hero/story24.json`, `assets/scenes/ch24.json`: 양양 연회 출발(`c24-s07`)을 채모 경계로 변경, 삼고초려(`c24-longzhong`)를 문답형 및 제갈현 생존 분기(읍+감사+두 길 제시)로 개편하고 수묵화 지도 `Ink` 비트 동기화, 채모 식량 압박에 대한 이적 설명과 제갈량 역공 장면(`c24-caimao`) 신규 추가, 박망파 브리핑 관우·장비 임무를 `stage24.json` 실제 스폰(관우=후방 군량, 장비=중군)과 일치시키고 말투 정리.
- `assets/scenario/hero/story25.json`, `assets/scenes/ch25.json`: 유표 병상 유언(`c25-start`)에 문병 인사·작별 인사 보강, `c25-z01~02` dead node 삭제 및 송충 호칭(`유 형주`→`형주목`) 수정, 신야 포기(`c25-office`)에 제갈량으로 인한 변화와 관우의 어색함·아쉬움 대비를 넣어 백하 나루(`c25-dike`)와 직결, 조인 신야 입성(`c25-night`) 호흡 보강.
- 결과물: `result/20261205/gangha-to-xinye-review/` (`report.md`, `proposal.md`, `script_draft.md`).

## 2026-12-05 막 시작 카드 제거 (`c01-card`, `c28v-card`)

- 사용자: 막 끝 카드만 표시하고 막 시작 카드는 제거 요청.
- `assets/scenario/hero/scenario.json`: `Start`를 `c01-card`에서 `c01-prologue`로 변경 — 새 게임이 바로 1막 서막 지도 설명으로 시작되도록 함.
- `assets/scenario/hero/story01.json`, `story28v.json`: 막 시작 카드 노드(`c01-card` "1막 난세도래", `c28v-card` "3막 한실중흥") 제거 — 막 끝 카드(`c16-end`, `c27-card`, `c27v-card`)만 남도록 통일.
- 결과물: `result/20261205/remove-act-start-cards/`.

## 2026-12-05 수묵 전체 지도 단일 공유 이미지 통합(`inkmap/map.png`)

- 사용자: `act1`, `act2`, `longzhong`, `chronicle`이 각자 들고 있던 `map.png` 4장을 단일 이미지 1장으로 통합하고 런타임에 위치·배율만 바꿔 그리며, 가장자리 페이드아웃 처리는 제거 요청.
- `tools/ui/inkmap_bake.py`: `--base` 모드 추가(`assets/graphics/inkmap/map.png`·`map.json`, 2400×1936, 동경 98.5°~127.5°·북위 23.0°~42.5°, 가장자리 페이드아웃 제거) 및 쇼별 `map.png` 생성 제거.
- `assets/graphics/inkmap/map.{png,json}`(신규), `assets/graphics/inkmap/{act1,act2,longzhong}/map.png` 및 `assets/graphics/ui/chronicle/map.{png,json}`(삭제): 중복 지도 4장 제거 후 단일 공유 지도 1장으로 통합.
- `internal/gui/assets.go`, `internal/gui/scene_inkmap.go`, `internal/gui/chronicle.go`: `Assets.inkBaseMap()`으로 공유 지도와 메르카토르 경계를 1회 로드하고, 각 쇼의 `Lon0~Lat1` 및 `chronicle` 패널 배율에 맞춰 런타임 위치·배율 변환으로 출력.
- `docs/presentation-inkmap.md`, `docs/system-chronicle.md`: 단일 공유 지도 구조 반영.
- `assets/graphics/inkmap/act2/show.json`, `region_{cao,yuan,hebei}.png`: 2막 요약의 원소·조조·하북 경계 폴리곤을 1막(`act1/show.json`)의 199년 고증 경계(동관 서쪽 관중 제외, 청주 북부 원소 소유)와 동기화 후 재굽기.
- 결과물(`act1`, `act2`, `longzhong` 인게임 캡처 및 전후 비교): `result/20261205/inkmap-single-base/`.

## 2026-12-04 수묵 전체 지도에서 거야택(`juye`) 제거

- 사용자: 1막 전체 수묵 지도에서 진류 부근에 과도하게 크게 표시되던 거야택(약 3,200 km², 실제 동한·삼국기 추정치의 약 3배)을 늪지대 성격을 감안해 표현하지 않도록 제거 요청.
- `tools/ui/era_han.json`: `Lakes.juye` 폴리곤 제거 — 과장된 호수 구멍을 없애고 화북 평원을 자연스럽게 표시.
- `assets/graphics/inkmap/{act1,act2,longzhong}/map.png`, `region_*.png`, `assets/graphics/ui/chronicle/map.png`: `inkmap_bake.py` 및 `chronicle_map_drafts.py --bake`로 재굽기 완료(거야택 영역과 겹치는 지도·세력 마스크만 갱신).
- `docs/presentation-inkmap.md`: 시대 보정 항목에서 거야택 추가 설명을 생략 표기로 갱신.
- 결과물(전후 비교 및 인게임 캡처): `result/20261204/hanmap-remove-juye/`.

## 2026-12-05 동탁 컷 A (`dongzhuo1`) 화극 원거리 투척 타이밍·위치 조정

- 사용자: 동탁이 화면 밖(SW)에서 들어와 화면 왼쪽 살짝 아래에 보이자마자 `!`를 한 번 띄우고 바로 여포에게 화극을 던지도록 조정 요청.
- `tools/title_reel/dongzhuo_sim.py`, `assets/scenes/title/reel.json`: `dongzhuo1` 동탁 시작 위치를 화면 밖 `(7, 17)`(`Off=True`)으로 옮기고 `After=0.1` 진입 → 좌하단 `(7, 12)` 정지 시점(`2.1s`)에 `!` 후 `2.75s`에 정원을 가로질러 화극 투척하도록 수정. 결과: `result/20261205/dongzhuo1-throw-timing/dongzhuo1_stream.mp4`(2.6MB).

## 2026-12-04 동탁의 죽음 3컷 전면 업그레이드(`lubu_foot_halberd`·돌파 밀쳐내기·50+군세 추격) & 강동 평정 v2 구도

- 사용자: 동탁 컷 A 화극 발사 원점을 동탁 위치로 수정, 컷 B 돌파식 사방 밀쳐내기 → 좌하단 도주 → 말 안 탄 방천화극 여포(`lubu_foot_halberd`) 배신 참살, 컷 C 이각 기병 20기·여포군 보병 30기·장안성문 보병 12기 대규모 군중 교전·치명타 강타 밀침·우하단 동반 후퇴·추격으로 전면 개편, 손책·주유 강동 평정 v2 벡터 프리뷰 제작 요청.
- `internal/gui/scene.go`, `internal/gui/scene_shot.go`: `halberd_throw`에 `Actor`가 지정되면 `e.from`을 저장해 해당 인물 위치에서 화극이 날아가도록 수정(`Actor` 미지정 시 기존 원문사극 12칸 SW 원점 유지).
- `tools/doteditor/tools/mounted_kits/heroes.py`, `tools/doteditor/units/lubu_foot_halberd.yaml`, `assets/sprites/lubu_foot_halberd.spr`: 말 안 탄 방천화극 여포(`lubu_foot_halberd`, 8방향·6동작 192프레임) 신규 제작·빌드.
- `tools/title_reel/dongzhuo_sim.py`, `assets/scenes/title/reel.json`: 컷 B 동탁 사방 `React='block', Push=2` 밀쳐내기 → SW 도주 → `lubu_foot_halberd` 앞 `!!!` → `flash` + `Crit` 참살(`lie` 잔류), 컷 C 20기병+30보병+12기습보병(6명 후방 즉사·24명 동시다발 `!` 교전·여포 치명타 `Push=3` 후 SE 후퇴·여포군 동반 후퇴·양면 추격) 반영. 전체 28샷 `build.py` 검증 0문제.
- 결과물(모바일·브라우저 즉시 스트리밍 MP4): `result/20261204/dongzhuo-upgrade/dongzhuo_upgrade_stream.mp4`(10MB), `result/20261204/jiangdong-plan-v2/jiangdong_v2_stream.mp4`(1.8MB).

## 2026-12-04 동탁의 죽음 3컷 타이틀 릴(`dongzhuo1~3`) 인게임 구현 및 초선·동탁 시체 도트 제작

- 사용자: 동탁의 죽음 3컷(봉의정 초선·여포·동탁 화극 투척 후 여포 NW 먼 쪽 도주, 하진 암살 동일 맵에서 여포의 동탁 처단, 장안성 앞 여포 vs 이각 일기토 압도 → 성내 화재·성문 보병 후방 기습 → 여포와 여포군 동반 도주) 인게임 구현 요청.
- `tools/unit3d/scene_people.py`, `tools/doteditor/tools/civ3d.py`, `tools/doteditor/units/{diaochan,dongzhuo}_noncombat.yaml`, `assets/sprites/{diaochan,dongzhuo}_noncombat.spr`: 초선 비전투 도트(`diaochan_noncombat`) 신규 제작 및 동탁(`dongzhuo_noncombat`) 엎드린 시체(`lie`) 포즈 추가·빌드.
- `tools/scene_maps/title_dongzhuo.py`(신규), `assets/graphics/maps/S_title_dongzhuo_{garden,changan}.json`, `assets/graphics/index.json`: 봉의정 정원(`S_title_dongzhuo_garden`, NW 도주길 포함)과 장안성 앞(`S_title_dongzhuo_changan`, 4단 성벽 + `baimen_tower`/`baimen_gate_0..3`) 맵 제작·등록 (컷 B는 `S_title_eunuchs_palace` 재사용).
- `tools/title_reel/dongzhuo_sim.py`(신규), `tools/title_reel/build.py`, `assets/scenes/title/reel.json`, `assets/scenes/title/unlock.json`: `dongzhuo1~3` 3컷 추가(`luoyang` 뒤·`gyeqiao` 앞, `c11-start` 해금). 전체 28샷 `build.py` 검증 0문제.
- 결과물(`2560×1700` 60fps `dongzhuo_3cut_2x.mp4`, 키프레임 6장): `result/20261204/title-reel-dongzhuo/`.

## 2026-12-04 타이틀 릴 연출·실내 높이 벽·피격/시체 포즈 스킬 추가 및 보강

- 사용자: 십상시의 난 4컷 작업에서 익힌 노하우 3가지를 스킬로 반영하고 커밋 요청.
- `.claude/skills/title-reel-directing/SKILL.md`(신규): 무성 타이틀 릴·고정속도 강제스크롤 연출 절차(선 Python 벡터 구도 검증, `Exit` 역주행·`lie` 시체 잔류·지속 교전·말 옆 하마·3초 여운 체크리스트, `2560×1700` 60fps `flags=neighbor` 2× 캡처 규격) 정리.
- `.claude/skills/pixel-iso-kit/SKILL.md`: 96px 3D 황궁 실내 벽 높이 타일(`palace_iwall.py`, `height='8'`/`I`)과 4단 성벽 네이티브 성문(`baimen_tower`+`baimen_gate_0..3`) 패턴 추가.
- `.claude/skills/scene-staging/SKILL.md`: `Strike`의 `React="hit"`(`"slash"`) vs `"block"` 이펙트 구분 및 `scene_people.py`/`civ3d.py --poses` `sit`/`lie` 포즈 추가 레시피 보강. 결과: `result/20261204/skills-title-reel-directing/`.

## 2026-12-04 십상시의 난 A·B·C·D 씬 5가지 정밀 보완 (피격 이펙트·A정원 연계·B장벽 연장·C긴 복도·D 3초 여운)

- 사용자: A씬 황궁 문 도달 전 페이드아웃 당김 및 황궁 너머 B정원 연계, B씬 궁궐 담벼락 양끝 연장, C씬 복도 대폭 연장으로 퇴장 중 역주행 원천 차단, B·D씬 피격 이펙트를 방어 타원 대신 실제 피격 효과로 수정, D씬 `!` 후 3초 여운 유지 요청.
- `internal/gui/scene_strike.go`: `updateStrike`에서 `k.react == "hit"`일 때 `"block"`(방어 타원) 대신 전투의 실제 피격 이펙트 `"slash"`를 스폰하도록 수정.
- `tools/scene_maps/title_eunuchs.py`, `assets/graphics/maps/S_title_eunuchs_{gate,palace,hall}.json`: A씬 전용 `S_title_eunuchs_gate`(`S_title_luoyang` 기반 + 황궁 담벼락 너머에 B씬 붉은 카펫·기둥·등불·정원수 배치), B씬 `pwall_u`를 `su=-28..56`으로 화면 끝까지 연장, C씬 NE 복도를 `v=-24`까지 대폭 연장.
- `tools/title_reel/eunuchs_sim.py`, `assets/scenes/title/reel.json`: A씬 `S_title_eunuchs_gate` 사용·하진 `Exit=True` 제거 및 `End=3.35`로 문 도달 시점에 암전, C씬 전원 `Exit=True` 제거 및 원거리 목표(`v=-18..-23`)로 암전까지 계속 전진, D씬 `End=16.8`(`Wait=17.5`)로 `!` 이후 약 3초 여운 유지. 전체 25샷 `build.py` 검증 0문제.
- 결과물(`2560×1700` 60fps `eunuchs_abcd_2x.mp4`, 검증 키프레임 5장): `result/20261204/title-reel-eunuchs-abcd/`.

## 2026-12-04 십상시의 난 3차 마무리 수정 (컷2 실제 황궁 건물·컷3 단일 퇴장 경로·컷4 백문루 성문 구조)

- 사용자: 컷2 환관 도주처를 칸막이 대신 실제 황궁 건물로 교체, 컷3 Y자 복도 퇴장 시 일부 인물이 되돌아오는 현상 수정, 컷4 낙양 성벽 좌하단 성문을 `S_baimen` 백문루 본래 성문·문루 구조로 자연스럽게 교체 요청.
- `tools/scene_maps/title_eunuchs.py`, `assets/graphics/maps/S_title_eunuchs_{palace,escape}.json`: 컷2 상단 `wall_lacquer_ne` 칸막이 제거 → 실제 황궁 담벼락(`pwall_u`·`pwall_u_gate_*`) + 대형 황궁 문루(`palace_gate`) + 내전 지붕(`hall_u`) 배치. 컷4 억지 `swall`+`sgate_open` 제거 → `S_baimen`과 동일한 성루 문루(`baimen_tower`) + 4단 성벽 좌하단 밀착 성문 4조각(`baimen_gate_0..3`)으로 교체.
- `tools/title_reel/eunuchs_sim.py`, `assets/scenes/title/reel.json`: 컷2 환관#1 `palace_gate` 입구(`[6, 4]`) 진입, 컷3 퇴장 10인의 분할 `Move`를 단일 `Via`→`Move`→`Exit` 경로로 통일해 되돌아오는 현상 완전 제거. 전체 25샷 `build.py` 검증 0문제.
- 결과물(`2560×1700` 60fps `eunuchs_4cut_2x.mp4`, 검증 키프레임 4장): `result/20261204/title-reel-eunuchs-fix3/`.

## 2026-12-04 십상시의 난 4컷 연출·황궁 실내 벽 타일(`iwall`)·시체 도트(`lie`) 보완

- 사용자: 컷1 실제 낙양 맵 동북쪽 황궁 진입, 컷2 바닥 불꽃 제거→등불·하진 피살 시 주변 환관 `!`·원소 비전투 지휘·유닛 통과/소멸 제거 및 피격 효과 통일, 하진·장양 엎드린 시체(`lie`) 도트 제작, 컷3 절벽 단차 방식의 황궁 실내 전용 벽 타일로 위쪽 복도 가림, 컷4 낙양 성벽 좌하단 성문 추가·동탁 말 옆 하마, 2배 해상도(`2560×1700`) 60fps 캡처 요청.
- `tools/unit3d/scene_people.py`, `tools/doteditor/tools/civ3d.py`, `tools/doteditor/units/{hejin,eunuch}_noncombat.yaml`, `assets/sprites/{hejin,eunuch}_noncombat.spr`: `hejin`과 `eunuch`에 `lie` 엎드린 시체 포즈 추가·재빌드.
- `tools/scene_maps/palace_iwall.py`(신규), `assets_candidate/tiles/{iwall_*,floor_iwall}.png`, `assets/graphics/map/extra.png`, `assets/graphics/index.json`, `assets/graphics/scene.json`: 96px 높이 황궁 실내 벽 타일(`iwall_04/08/12_0..2`, 석재 기단·붉은 옻칠 하부·크림 회벽/목재 기둥 상부·금선 몰딩)과 상단 단면 타일(`floor_iwall`, `I`), 높이 단차 `"8"` 신규 제작·패킹·등록.
- `tools/scene_maps/title_eunuchs.py`, `assets/graphics/maps/S_title_eunuchs_{palace,hall,escape}.json`: 컷2 등불 배치, 컷3 `height='8'`/`ground='I'` 실체 황궁 벽 Y자 복도(위쪽 복도 가림·장막 제거), 컷4 4단 낙양 성벽 좌하단 `swall` + `sgate_open` 성문 추가.
- `tools/title_reel/eunuchs_sim.py`, `assets/scenes/title/reel.json`: 컷1 `S_title_luoyang` 동북쪽 `palace_gate` 진입, 컷2 `bigfire` 제거·하진 `Pose='lie'` 시체 유지·주변 환관 `!`·비전투 원소/원술 지휘·지속 교전(`React='hit'` 통일·우회 경로로 통과 0건), 컷4 동탁 말 옆(`[8, 7]`) 하마·선두 환관 `Pose='lie'` 시체 유지. 전체 25샷 `build.py` 검증 0문제.
- 결과물(`2560×1700` 60fps `eunuchs_4cut_2x.mp4`, 10장 키프레임): `result/20261204/title-reel-eunuchs-polish/`.

## 2026-12-04 십상시의 난 4컷 고정속도 강제스크롤 인게임 구현 (`eunuchs1~4`)

- 사용자: 승인된 4컷 고정속도 강제스크롤(SW→NE) 구도를 실제 인게임 맵·타이틀 릴에 구현. 컷2 하진 이동 중 사방 기습·주변 환관 배치·마지막 환관 도주 시까지 교전 유지, 컷4 영천 황보숭 씬(`S_changshe_wall`) 수준의 4단 높이 낙양 성벽 반영.
- `tools/scene_maps/title_eunuchs.py`, `assets/graphics/maps/S_title_eunuchs_{gate,palace,hall,escape}.json`, `assets/graphics/index.json`: 4컷 전용 맵 작성·등록 — `S_title_eunuchs_gate`(낙양 궁문), `S_title_eunuchs_palace`(야외 정원 길·양측 복병 공간·내전 입구), `S_title_eunuchs_hall`(뒤편 벽 양끝에 복도가 감싸는 Y자형 실내), `S_title_eunuchs_escape`(`S_changshe_wall`과 동일한 `height: '4'`·`ground: 'Q'` 5칸 두께 낙양 성벽 + 성루 등불·깃발·화로 + 성 밖 끝없는 밤 평원).
- `tools/title_reel/eunuchs_sim.py`, `tools/title_reel/build.py`, `assets/scenes/title/reel.json`, `assets/scenes/title/unlock.json`: `eunuchs1~4` 4컷 고정속도 스크롤 구현 및 전체 25샷 `build.py` 검증(0문제) 통과 — 컷2 이동 중 기습·주변 환관 8인 추가·3파 교전 지속(도주 중에도 싸움 유지)·환관 1인 끊어 뒷걸음질 후 중앙 부근 급도주, 컷3 스크롤 중 대화·우하단 우회·NE 복도 퇴장, 컷4 4단 성벽 뒤에서 탈출·`dongzhuo_mounted`와 서량 기병 선봉 조우 시 스크롤 정지·하마 처단·0.5초 내 시차 `!` 암전.
- `internal/gui/uidemo_titlereel.go`: `-ui titlereel -node <id>` 지정 시 잠금 해제 없이 후속 컷을 순서대로 연속 프리뷰할 수 있도록 `r.unlock = nil` 처리.
- 결과물(60fps 인게임 캡처 `eunuchs_4cut.mp4`, 10장 키프레임): `result/20261204/title-reel-eunuchs-4cut/`.

## 2026-12-04 십상시의 난 강제스크롤 구도 프리뷰, 하진 앉기(`sit`) 및 동탁 기마(`dongzhuo_mounted`) 도트 제작

- 사용자: 십상시의 난 4컷 고정속도 강제스크롤(SW→NE) 구도를 Python 벡터 MP4로 먼저 확인하고, 3장 담양 직전 조조 회상용 하진 도트(`sit` 포함)와 컷4용 말탄 동탁 도트 제작 요청.
- `tools/doteditor/tools/civ3d.py`, `tools/doteditor/units/hejin_noncombat.yaml`, `assets/sprites/hejin_noncombat.spr`: `STORY_POSES`에 `hejin=['sit']` 추가 후 재생성·빌드 — 3장 조조 회상(`ch03.json`)의 `Pose: "sit"` 및 `Play: "action"` 지원.
- `assets/data/characters_story.json`: `hejin.Look.Scene`을 `official_black_noncombat` → `hejin_noncombat`으로 연결.
- `tools/doteditor/tools/mounted_kits/heroes.py`, `tools/doteditor/units/dongzhuo_mounted.yaml`, `assets/sprites/dongzhuo_mounted.spr`: `make_dongzhuo_mounted`(`dongzhuo_mounted`) 추가 및 8방향·6동작(224프레임) 빌드 — 친위대 갑옷(왕관 문양 제거, `belly=True`) + 덥수룩한 수염 관모 + 직검, 흑마(`horseSkin`)·보라(`themeA`) 팔레트.
- 결과물(벡터 강제스크롤 프리뷰 `eunuchs_plan.mp4`, 4컷 키프레임, 도트 시트): `result/20261204/eunuchs-forced-scroll-plan/`.

## 2026-12-04 가상모드 3막(28v~29v) 주요 장수 6인 초상 제작·v2 구도 개편 및 유기 병상(`liuqi_sick`) 추가

- 사용자: 가상모드 3막(28v~29v) 주요 장수 중 초상이 없는 6인(`pangtong`·`maliang`·`masu`·`jiangwan`·`xiahoushang`·`fazheng`)의 초상을 수묵 담채(`4-ink-wash.png`) 전신 원본 → 상체 크롭 → 256×256 절차로 제작 및 데이터 연결. 이어 2차 피드백으로 생김새를 유지한 채 구도 중복 해소·소품 수정 및 병든 유기(`liuqi_sick`) 초상 신규 추가.
- `tools/illustrations/portraits/fullbody/{pangtong,maliang,masu,jiangwan,xiahoushang,fazheng,liuqi_sick}.png`: Codex 이미지 생성으로 1254×1254 전신 원본 제작. v1 6인은 `result/20261204/act3v-portraits/v1/`에 백업 후 얼굴 참조를 넘겨 v2로 개편 — `liuqi_sick`(기존 `liuqi.png` 얼굴 유지, 하얀 병상 소복·붕대 끝·은은한 고통과 피로), `pangtong`(술통/호리병 제거), `fazheng`(하이 앵글·아래에서 치켜뜨는 시선), `masu`(고개를 뒤로 젖힌 오만한 구도), `xiahoushang`(정면 반듯한 절도 있는 자세·양손 연노), `maliang`(서안 앞 앉은 학자 구도·256px에서도 뚜렷한 흰 눈썹 강조), `jiangwan`(오른쪽 3/4 재상 구도).
- `tools/illustrations/portraits/{...}.png`·`ver5/assets/graphics/portraits/{...}.png`: 인물별 자세·소품에 맞춘 상체 정사각 크롭 및 256×256 게임용 초상 저장 (`liuqi.png` 및 `liuqi`의 `Look.Portrait`는 유지).
- `tools/illustrations/portraits/fullbody-prompts-2026-12-04.md`: 7인 v2 프롬프트 및 크롭 규격 기록.
- `ver5/assets/data/characters.json`(`pangtong`)·`ver5/assets/data/characters_story.json`(`maliang`, `masu`, `jiangwan`, `xiahoushang`, `fazheng`): 각 `Look.Portrait` 연결. 결과·비교 시트: `result/20261204/act3v-portraits/`.

## 2026-12-04 가상모드 3막 구현 설계서 작성 (도입부 ~ 29v 상용 전투)

- 사용자: `_design_28_end.md`와 앞선 2막 스크립트를 함께 검토해 장면 구성·대사·전투맵·목표·이벤트와 연속성 보강안까지 포함한 29v까지의 구현 설계 `.md` 작성 요청.
- `docs/story/_impl_28v_29v.md`: 신규 작성 및 보완 — 엔진 조건(`cond.go`)·데이터(`characters_story.json`) 사전 검증 결과, 2막 말미(`story25v`·`explore27v_town`·`story27v`) 연속성 보강안, S#0(유기의 양양 수문 중상·먼저 퇴장 후 유비·제갈량 대화)·S#1(형남 4군 하례·명 받듦, 방통 '봉추' 언급 제거)·S#2(노숙 "군세가 강합니다" → 장비 의문 → 방통의 형주 군사 소모 간파 → 노숙 퇴장 후 내부 군의: 관우·장비·위연 번성 양동으로 남양 원군 유도 + 별동대 남양 보급고 급습)·S#3~S#7 장면·대사, `B28V`(36×28 레이아웃 전면 개편: 북쪽 완성 남벽·동남쪽 번성 큰길 원군 복귀·남서쪽 한수 나루 탈출, `황충 vs 조순` 일기토)·`B29V`(30×26) ASCII 맵·배치·목표·이벤트 설계.
- `docs/story/README.md`: `_impl_28v_29v.md` 항목 추가. 결과: `result/20261204/act3v-impl-design-28v-29v/`.

## 2026-12-04 유비 보병 전 티어 쌍검술 및 말탄 쌍검술 조형(`liubei_mounted_sword`)

- 사용자: 유비 중보병·근위대가 한 칼로 바뀌는 문제를 고쳐 보병 전 티어를 쌍검술로 통일하고, 비전투 말탄 조형(`liubei_mounted`)을 근간으로 말 탄 채 쌍검술을 쓰는 조형도 제작.
- `tools/doteditor/tools/grid3d.py`: `guards_twin_armour`(방패 없이 은빛 흉갑·금빛 어깨·긴 진영 망토)와 `HERO_KITS[('liubei', 'guards')]` 추가, `twin_sword_patch`·`TWIN_SWORD_ATTACK`(쌍검 교차 베기 + 쌍궤적)·`TWIN_SWORD_BLOCK`(쌍검 X자 교차 막기) 추가 — 유비 중보병·근위대 모두 8방향·6동작에서 쌍고검이 뚜렷하게 보이도록.
- `tools/doteditor/units/liubei_heavy_infantry.yaml`, `liubei_guards.yaml`, `assets/sprites/liubei_heavy_infantry.spr`, `liubei_guards.spr`, `internal/sprite/testdata/units/liubei_heavy_infantry.png`, `liubei_guards.png`: 쌍검술 시트로 재생성·빌드·골든 갱신.
- `tools/doteditor/tools/mounted_kits/heroes.py`: `make_liubei_mounted_sword`(`liubei_mounted_sword`) 등록 — `liubei_mounted`의 아이보리 도포(`themeB` 3단 램프)·금빛 어깨·가죽 띠·작은 금관·검은 상투·염소수염과 갈색 말을 유지하고, `iron` 태그 쌍고검 2자루와 기마 쌍검 교차 베기(쌍궤적)·X자 막기·대기·이동·피격·탈진(8방향)을 구현. 비전투 `liubei_mounted`는 장면용으로 그대로 유지.
- `tools/doteditor/units/liubei_mounted_sword.yaml`, `assets/sprites/liubei_mounted_sword.spr`, `internal/sprite/testdata/units/liubei_mounted_sword.png`: 신규 생성·빌드·골든 추가. 결과: `result/20261204/liubei-twin-swords-and-mounted-combat/`.

## 2026-12-03 25~26장 연의 흐름: 번성 백성, 양양 성문의 기습, 장판교 언덕, 무너진 마을

- 사용자: 신야 전투 뒤 번성 백성이 길을 막고(서주 학살·원소군 생매장 이야기를 말풍선으로) 유비가 양양으로 가고, 양양에서 채모의 화살은 유비군에 꽂혀 보병이 막고 백성이 당황한 뒤 물러나다 "조조군이다!", 북서쪽에서 조조 기병이 덮쳐 장비·조운(말 탄 전투 차림)이 먼저 베고 막고, 성문이 열리며 채모 "호응한다"·형주병 반문·"닥쳐!!!!", 조조군 일부가 백성에게 달려들어 죽이고, 장비 "형! 도망쳐!". 장판교를 넘어 숨 돌리는 장면(서서 피랍, 부인·공자 실종, 백성 희생, 조운 투항설과 미방의 의심, 유비가 장비에게 다리를 맡김), 마을에서는 미 부인이 이미 숨졌고 조운이 아두만 안고 간다.
- `docs/story/fullstory.md`: 위 대본(S#1~S#4) — 한 단락씩 승낙받은 그대로.
- `assets/scenario/hero/story25.json`, `assets/scenes/ch25.json`, `assets/data/characters_story.json`: c25-hill을 `S_field_road`로 옮겨 번성 백성 열다섯이 길을 막는 장면(c25-f06~f13 새 줄, 옛 f06·f07은 f14·f15), 노인 `fan_elder`·아낙 `fan_woman`.
- `assets/scenario/hero/story26.json`: c26-a04 "모두 물러나라!", c26-a05 채모 "성문을 열어라! 승상의 군사에 호응한다!"(간옹·유비의 두 줄은 25장으로), 새 장면 c26-hill(c26-h01~h09), c26-village는 조운 세 줄(c26-b01~b03, 미 부인 대사 삭제).
- `tools/scene_beats/xiangyang_gate.py`(새): 양양 성문 장면을 시각으로 계산해 쓰는 생성기 — 화살이 앞줄 방패에 닿는 때 막기, 퇴각, 외침, 기병 돌입 시각에 장비·조운이 닿게, 성문 열림, 형주병 출격, 백성 추격·도주, 유비 이탈. `S_castle_out_siege`(나무를 걷은 성문 밖 들판)에 성문을 `Gate`로 닫아 둠.
- `assets/scenes/ch26.json`: c26-start(생성기 결과), c26-hill(`S_changban` 새벽, 뒤처진 일행이 다리를 건너옴, 장비가 기병을 데리고 다리목으로), c26-village(조운이 말 타고 들어와 내리고, 미 부인은 엎드려 숨진 채, 강보의 아두가 울면 숙여 안아 들고 무릎 꿇은 뒤 흰 빈 말(`Mount: baima`)에 올라 떠남).
- 엔진: 장면 단계 `Gate`(`internal/scenes`, `Field.swingGates` — 성문 그림만 바꿔 서 있는 층을 다시 굽고 공유 맵은 그대로, 등불 빛은 한 번만), `Hide`(그 자리에서 바로 무대에서 치움). `scenemap.Catalog.IsGate`. 시험 `TestScenePlanInField`의 성문 하위 시험. `check_scenes.py`가 `Hide`를 퇴장으로 셈.
- 사용자 2차: S#1 맵을 새로(자주 쓴 맵 금지), 유비는 말·장수는 전투 차림·병력과 함께 남서로 행군, 관우 등은 화면 밖에서 들어오기, 백성은 아래쪽에서 올라와 만남, "애구구 어서 가자" 뒤 노인 "저희를 버리지 마십시오!", 유비의 항복 권유와 노인의 생매장 반박, 관우·제갈량은 오른쪽 아래(강하)로; 형주 풀색. → `tools/scene_maps/fan_road.py`(새 맵 `S_fan_road`, 60칸 길, 백하 여울·강하 샛길), `tools/scene_beats/fan_road.py`(생성기), story25 c25-f06~f16 다시, 아낙 인물 삭제.
- 사용자 2차: S#4 맵도 새로, 아두는 조운이 안아 드는 바로 그 칸에. → `tools/scene_maps/dangyang_village.py`(새 맵 `S_dangyang_village`, 흙담 마당·우물·무너진 틈), c26-village 다시.
- 사용자 2차: S#2 양양은 구도가 틀림(양양은 남쪽, 성 안에서 벽 너머로 쏘는 것처럼 보임, 조운 옆걸음, 딱딱하고 멀뚱한 병사, 말없이 엉뚱한 쪽으로 도망치는 유비). 맵과 상관없이 평면 구도도부터 → `result/20261203/ch26-rework/s2-plan/index.html`(선·동그라미 애니메이션). 게임 반영은 구도 승낙 뒤.
- 사용자 3차: S#1 승낙 — 웅성웅성 대신 "…/!!!/???", 유비 마지막 줄 "……안 되겠네. 양양으로 가세. 백성만 받아 달라고 하면 받아 주겠지." S#3은 미축·미방이 다리를 거의 건넌 데서 시작해 유비와 다리 사이에 멈추고, 첫 줄을 미축의 서서 소식으로, 끝에 장비 혼자 다리 3할 지점에. S#4는 남쪽 불탄 집 삭제, ㄷ자 기와담 대신 집마다 담·울타리가 있는 보통 마을, 미 부인은 살아서 다친 다리로 우물 옆 담에 기대 있다가 아두를 건네고 우물에 몸을 던지고, 암전 뒤 무너진 담이 우물을 덮음(새 장면 c26-well, 맵 `S_dangyang_village_buried`), 미 부인 전용 도트(`lady_mi_noncombat`) 제작. 양양 구도도의 병사 움직임은 Fable 에이전트에게.
- 양양 성문 앞 게임 반영(사용자: 구도도 5판 승낙, "게임맵쪽에 하는걸로"): 새 맵 `S_xiangyang_wall`(`tools/scene_maps/xiangyang_wall.py` — `S_wall_top` 시점에 백문루 누각·안쪽 벽면 통로 입구·성안 포석 길, 성벽에서 네 칸 띄운 해자와 다리, u −52~84 넓은 들판), 생성기 `tools/scene_beats/xiangyang_gate.py`를 새로 씀: 구도도 시뮬레이션(`tools/scene_beats/xiangyang_plan/sim.js`, `export.js`가 node로 돌려 기록을 뽑음)을 0.5초마다 정수 칸으로 옮겨 곧은 걸음(`Move`+`Ease`+`Free`, 뒷걸음 `Back`)·`Strike`(쓰러짐 `Kill`, 기병 낙마 `Drop`)·`Arrow`·`Say`·`Shout`·`Follow`로 바꾼다(배역 187, 단계 약 7,100). 옛 생성기는 `trash/`. `assets/scenes/ch26.json`은 c26-start만 바뀜. 성문 열림은 이 시점에서 보이지 않아(바깥 문짝이 성벽 뒤) `Gate`는 쓰지 않았다. 결과·비교: `result/20261203/ch26-rework/s2-game/`.
- 양양 게임 장면 2판(12-04, 사용자: 화면 좁은 것·막기 불꽃은 그대로, 성문 열리는 그림 없이 채모를 왼쪽 아래에 두는 화면에서 다리로, 유닛이 갑자기 빨라지고 방향이 틀어짐 → 구도도 위치는 목적지로만 쓰고 8방향·엔진 걸음 빠르기로 걷게, 화살 꽂히는 자리 흩뜨리기): `tools/scene_beats/xiangyang_gate.py`에 사람마다의 걸음 계산(한 칸씩 8방향, 보병 1배·기병 1.5배, 칠 때 상대 쪽, 서서 도는 것은 싸우는 상대 쪽으로만)과 `audit`. 걸음 5,728번 모두 8방향, 가장 빠른 걸음 2배(프레임당 0.119칸). 1판은 `result/20261203/ch26-rework/s2-game-v1/`.
- `internal/gui/scene_speaker_view_test.go`: 장면마다 남은 수공 연출(`g.show`)을 비움 — 앞 장면의 연출이 카메라 갱신을 막아 따라가는 카메라(`Follow`) 장면이 모두 화면 밖으로 잡혔음.
- `.claude/skills/scene-staging/check_scenes.py`: 장면 다리(`sbridge_*`)는 바닥으로 셈.
- S#1 행군: 길이 휘는 만큼의 옆걸음이 칸 경로 끝에 몰려 멈추기 직전 좌상으로 꺾이던 것을 한 번의 곧은 비스듬한 걸음(`Ease`)으로. `internal/gui/scene_walk_test.go`가 `Ease` 걸음을 엔진처럼 곧게(경유점 무시) 따라감. `S_fan_road` 길가 나무를 한 칸 더 물림.
- S#4: `assets/data/characters_story.json` 미 부인 `Look.Scene` = `lady_mi_noncombat`(새 도트: lean·lean_baby·rise), c26-village·c26-well 연출. `internal/sprite/testdata/units/adou_baby_noncombat.png`·`zhaoyun_adou_noncombat.png` 기준 그림 추가.
- 양양 구도도 2판(Fable 에이전트): 페이지를 열 때 46초를 시뮬레이션해 기록 — 궁병은 가장 가까운 앞줄로 나란히, 유비군은 원진·옆구리 맞섬·빈 손은 가까운 싸움으로, 돌파 때 기병·형주병 추격.
- 사용자 4차: 양양 구도 승낙(구도도 3판), 채모 반박·유비 부정 승낙 → story26 c26-a01~a07 다시 번호(유비 새 첫 줄, 채모 "수작", 유비 "아니오! 나는 성에 들지 않겠소. 백성만이오!", 쏴라, 장비, 유비 물러나라, 채모 성문). 진영 장면에서 S#3과 겹치는 손건 두 줄(c26-c05·c06) 삭제 — 조운 보고·미축·유비 줄은 새 흐름(미 부인이 다리를 다쳐 말에 오르지 않음)과 다시 맞음.
- `tools/unit3d/scene_props3d.py`, `assets_candidate/tiles/well_rubble*.png`, `tiles.json`, `assets/graphics/map/extra.png`, `index.json`: 26장 우물을 덮은 흙더미 소품 `well_rubble`(3D 흙더미+흙담 덩이+기와 갓+드러난 우물 돌테·부러진 기둥, 모델 그림자) — 돌무더기(rubble_*)를 흩은 것이 어색하다는 의견에 한 무더기로 읽히게. `S_dangyang_village*`는 towngen 원칙대로 보통 마을(길을 향한 초가 셋, 우물 광장·흙담, 남쪽 밭)로 다시, 미 부인은 우물에 기대앉았다가 반 걸음 기울어 우물로.
- (해결) 남은 일: 26장 마지막 진영 장면(c26-camp)의 조운 "다리를 다치셔서" 줄과 손건 두 줄은 새 흐름과 맞지 않음 — 수정안 승낙 대기.

## 2026-12-03 수공 조홍군 절반·엇박 행군, 첫 샷은 대군이 걸어 들어오기

- 사용자(2): 조홍의 "건너라!" 뒤 대군이 이미 강을 메운 채로 보이는 대신, 페이드아웃·인 뒤 병사들이 오른쪽 아래에서 걸어와 강을 건너는 것부터.
- `uidemo_suigong.go`: `suigongArmy`는 컷 때의 칸(`suigongSoldier`), `suigongOpening`이 첫 샷 출발 칸 — 행마다 첫 병사를 첫 샷 화면(`suigongOpenCam`, `suigongZoom`, 게임 화면 크기) 밖 한두 칸에, 뒤는 컷 간격 그대로, 조홍은 한 칸 앞. `marchLead` 삭제. 첫 샷 2.5→5.0초(`tFadeOut`, 뒤 시각은 그만큼 밀림), 장면 어두워짐·밝아짐 .35/.5→.6/.6.
- `field_surge_show.go`·`field_surge_scene.go`: `suigongMarch{open, cut}`를 병사 id로 쇼에 넘김, 화면이 까매지는 순간 모두 컷 자리로(`jumped`), 외치는 병사는 컷 칸으로 찾음, 행군은 이 병사들만. `assets/scenes/ch25.json` 관우 `After` 4.1/4.2 → 6.6/6.7.
- 사용자: 25장 수공에서 조홍군이 너무 많고 딱딱 간격 맞춰 촘촘히 행군한다. 병력은 절반, 걸음은 약간 엇박으로.
- `internal/gui/uidemo_suigong.go`: `marchKeeps` — 행마다 시작점을 달리한 4칸 묶음에서 둘(여울 첫 두 행은 셋)을 `marchNoise`로 남기고 외치는 병사 칸은 늘 남김, 552명 → 298명. `marchPhase(u, v)` — 첫 칸 출발점을 행마다 + 병사마다(반 칸 미만) 다르게. `marchCell` — 출발할 때마다(처음, 언덕 샷 뒤) 걷기 동작을 병사마다 다른 지점에서 시작(전엔 언덕 샷 뒤 모두 0프레임부터 걸어 발이 맞았다). 물은 다시 굽지 않음(구운 수공에 병사 없음).
- `field_surge_show.go`·`field_surge_test.go`(행군 테스트 병사는 `surge#` id로 고름)·`docs/logic-suigong.md`(5.2 행군, 데모 `-frames 1120` — 937은 11-28 여울 샷이 길어진 뒤 물이 닿기 전에 끝남).

## 2026-12-02 (2) 장구→상태이상연장 통합, 장면의 바라보는 대상, 걸린 장면 수정

- 사용자: 물리·책략 명중 시 디버프 특성의 특성치는 그대로. 장구는 없애고 상태이상연장을 약화·혼란·상태이상 전부 +2턴, 1000으로. 장면의 "무엇을 바라본다"를 고치고 바라보는 대상을 스크립트에 넣기. 장면은 고치기 전·후 캡처로 확인. 피난민 방어 +20 유지.
- `assets/data/traits.json`: `lasting`(장구) 삭제, `status_double`(상태이상연장) 효과 `debuff_turns: 2`·1000. 선봉 500→1000, 금쇄·추행진 500→1200, 고무 1000→1200, 지균·호인 1500→1200(같은 일을 하는 강화 특성끼리 한 값). `classes.json`: 종횡가 풀·계획의 장구 → 상태이상연장.
- `internal/core/combat.go`·`internal/content/vocab.go`: 두 배 연장(`FxStatusDouble`) 삭제, `debuff_turns` 하나로. `internal/testdata/mini/traits.json`·`traits_test.go`·`officer_traits_data_test.go` 기대값.
- `internal/scenes/scenes.go`·`check.go`·`internal/gui/scene.go`·`explore.go`: 단계 `Face`·`Look`·`End`에 배역 이름을 적으면 그 사람 쪽을 봄(`scene.toward`). `Move`+`Face` 한 단계는 걸음이 끝난 뒤 방향 — 161곳이 그렇게 적혀 있었는데 걷는 동안 덮어써져 도착 방향이 걸음 방향이었다. 건너뛰기(`skipBeats`)도 도착 방향을 적용.
- `assets/scenes`: ch05 손견(병사를 잠깐 `Look` 뒤 유비에게)·장비(`Look` 관우), ch13 장비(`Face` 유비), ch15 순유(`Face` 조조), ch19 진진(`Face` 원소), ch17 정원 밖 목소리 다섯 줄 `Mute`, ch27 말하는 엑스트라 `군사#1` → `병사`(화자와 배역 이름 일치).
- `tools/addressee/guesses.tsv`: 곽도 c19-y11c는 원소에게, 다른 세션이 다시 쓴 23장 저잣거리 16줄 재추측. `scene_listener_test.go`: 여럿에게 하는 말은 그중 하나만 보면 됨.
- `internal/gui/uidemo_sceneline.go`: 노드의 첫 줄이 뜬 순간을 한 장씩 찍는 데모(`-ui sceneline -stage 노드,노드 -at 50,110,…`), `settleScene`을 시험 파일에서 옮김.
- 점검 결과: 스토리 화자 등 돌림 36→21, 화자 무대 밖 9→2, 비껴 봄 76→53. 전·후 캡처는 결과 폴더 `before/`·`after/`·`compare/`.

## 2026-12-02 대사마다 듣는 이 적기·장면 점검, 이벤트 버프 ±20% 고정

- 사용자: 대사마다 누구에게 하는 말인지를 대사·화자·장소만으로 추측해 적고, 그 값으로 이동·방향을 평가해 이상한 스크립트를 걸러 내자. 이벤트 버프·디버프 수치는 20%로 고정. 버프·디버프 특성의 특성치는 제각각이라 정리(안만 냄, 승낙 대기).
- `internal/content/content.go`·`validate.go`·`battle_events.go`·`cond.go`: `Node.Listener`, 전투 `Speech.Listener`·컷신 `Step.Listener`(인물/유닛 ID를 `·`로, 또는 `all`·`foe`·`self`), `content.Listeners`, 로드 검증 — 대사 상대를 자료에 남겨 연출과 점검이 같은 값을 보게 함.
- `storyNN.json` 30개·`stageNN.json` 30개: 대사 1,917줄 중 1,912줄에 `Listener`(이름을 못 푼 5줄은 비움). 추측 원본은 `tools/addressee/guesses.tsv`(확신 상/하·메모 포함).
- `tools/addressee/`(`lines.py`·`dump.py`·`apply.py`·`report.py`·`report_head.html`): 대사만 뽑기 → 추측 써넣기 → 점검 결과 페이지 만들기.
- `internal/gui/scene.go` `faceSpeaker`·`addressees`: 화자가 앞서 말한 사람 대신 `Listener`의 사람을 봄(없으면 예전 짐작), `self`면 돌지 않음, 멀리 있는 듣는 이도 화자를 봄.
- `internal/gui/scene_listener_test.go` `TestSceneListeners`: 모든 장면을 줄 단위로 재생해 화자·듣는 이의 무대 유무, 등 돌림, 비껴 봄, 8칸 초과, 멀어지며 말함을 기록(`SRPG_LISTEN_REPORT`). 실패시키지 않고 목록만 냄 — 의도한 연출이 섞여 있어 사람이 고름.
- `internal/core/engine.go`·`battle_events.go`: `Engine.OnLine` 점검 고리(전투 대사가 나올 때 화자·듣는 이의 그 순간 위치). `cmd/_balance -listen`이 자동 전투 중 나온 대사를 같은 기준으로 찍음.
- `internal/content/content.go` `EventBuffPercent`·`BuffPercentStats`, `battle_events.go`: 이벤트의 퍼센트 버프는 ±20만(다른 값은 로드 오류). `stage17`·`stage20`(−10→−20), `stage23`(−15→−20), `stage25`(−30→−20), `stage25v` 피난민 방어(+100→+20), `stage27v` 주유 방어(+30→+20), `plan/_engine_22_27.md` 예제.
- `docs/data-scenario-node.md`·`presentation-scene.md`·`logic-battle-event.md`: 위 규칙.

## 2026-12-01 여남·양양 피드백, 출전창 복병, 구휼·궁병·노병 특성, 합류 장비, 책략 공식 비교

- 사용자: 여남 직전 조운의 "두 분 다녀오십시오"가 관우·장비가 나간 뒤라 어색, 여남 아군은 성 중앙에서, 손건은 이탈 대신 복병, 복병도 출전창 왼쪽에 보여 장비·특성·부관을 고치게, 손건 등장 때 카메라, 여남 뒤 유벽 방향. 구휼 800·간옹 고유, 궁병은 회피율보조, 노병에 구릉 사거리 +2(800). 신규 합류 장수는 최하위 장비. 22장 채모 "약졸", 연회 "정도대로", 이적 길안내 합류, 성 밖 진영 회의(관우+고순 또는 관우+번궁 별동대), 미방 이벤트.
- `story21.json`·`assets/scenes/ch21.json`: c21-a09b(간옹)·a10(조운이 유비에게, 군호)·a11(유비) — 둘이 나간 뒤의 말로. 손건 이탈(`c21-leave-sunqian`)·복귀(`c21-back-sunqian`) 삭제. c21-p01 유벽이 (5,2)로 걸어 와 NW(유비 쪽)를 봄.
- `stage21.json`: `Allies`·`Recommend`를 성 중앙 (10,8)~(11,10)으로, `Reserve`에 손건. 손건은 `out` 이벤트의 `join`으로 남쪽 성에 나타남 — 복병 경로라 합류 알림창 없이 카메라가 감(대기·턴 종료 두 경우 캡처 확인).
- `internal/gui/player.go` `eventPlaying`: 전투 이벤트의 등장(`unit-arrival`)·대사(`speech`)가 재생되는 동안도 카메라를 잠금 — 자기 차례 중 이벤트라 잠기지 않아, 대사를 넘기려는 클릭이 4px 넘게 끌리거나 화면 가장자리 화살표에 걸리면 손건에게 가던 카메라 이동이 취소·덮어써졌다(사용자 지적, 12-01).
- `internal/gui/sortie_unified.go`·`sortie.go`·`deputy_window.go`: 출전창 왼쪽 카드에 복병(`Reserve`)을 빈 칸 뒤에 붙이고(`sortieSlots`) 눌러서 장비·특성·부관 탭을 바로 씀. 화면 글자는 "복병" 대신 "이벤트 출전"(계략은 사람에게 드러내지 않음, 사용자 12-01) — 카드 표지·상태 칸·표·출전 수·안내 문구.
- `assets/data/traits.json`: 구휼 500→800, 새 `evade_up` 회피율보조(적 물리 명중 −5%p, 500), 새 `highland_shot` 고지 사격(구릉에서 원거리 사거리 +2, 800; 이름은 사용자 12-01). `classes.json`: 궁병 풀 relief→evade_up, 노병 풀 +highland_shot, 연노병·발석거 계획의 relief→evade_up. `characters.json`: 간옹 `Traits`·`Learn`에 relief. 서생 계열은 구휼 그대로.
- `internal/content/vocab.go`·`internal/core/rules.go`: 효과 `highland_reach` — 쏘는 칸이 구릉(`Highland`)이면 사거리 +값(`rangedBand`가 쏘는 칸을 받음). `class_pools_test.go` 기대값.
- `internal/core/growth.go`: 새로 합류하는 장수(`welcome`, 떠났다 돌아오는 장수 제외)는 장의 등급과 상관없이 1등급(D) 장비 — 부관으로 삼아 장비를 빼앗는 편법을 막음. `content.GearTierAt` 삭제.
- `internal/content/content.go`·`validate.go`·`internal/core/engine.go`·`formation.go`·`deployment.go`·`internal/gui/deployment.go`: 스테이지 `StandIns`(필수 장수가 없으면 대신 서는 장수, 출전 무리까지) — `Engine.stage()`·`Engine.Required`. `stage22.json` `StandIns: {gaoshun: fangong}`. `split_sortie_test.go` TestStandIn.
- `story22.json`·`explore22.json`·새 `explore22_camp.json`·`assets/scenes/ch22.json`: 채모 "약졸들", 연회 후사 대화(유비 "정도대로 하시면 됩니다", 채모 반응), 유표가 이적을 길잡이로 붙이고 합류(전투 뒤 합류 삭제). 사용자 지시대로 양양 성 안(explore22) → 서문 `성 밖` → 임시 막사(S_tent_mid) 회의: 이적이 강하 지리·한수 별동대를 말하고 관우+고순(없으면 번궁) → 강하 진지(explore22_camp, 원래 강 북·남 기슭 그대로; 관우·고순/번궁은 처음부터 남쪽 기슭 별동대 진지, 회의 이벤트·회의 전 사람만 뺌). 처음에 진영을 하나로 합쳐 남쪽 기슭을 지웠던 것을 바로잡음. 미방 쌀 대화·전투 뒤 미방 장면은 11-19 원문 그대로. 강하 진지 탐험 첫머리(`Opening` c22-grain)에 남쪽 기슭 군량 시비를 되살림(11-19 개편 때 빠졌던 이전 판 c22-s406~409·g01~03·n01): 고순이 있으면 고순이 말려 관우가 참고, 없으면 번궁이 "미 장군께서 설마……" 했다가 관우가 강하게 나오자 동의하고 관우가 꾸짖는 서신 — 고순이 없을 때 오해가 쌓여 강릉·형주 상실로 가는 흐름(사용자 12-01). 전투 뒤 이적은 달려오지 않고 그 자리에서 정체를 밝히며 잔칫상의 "정도"를 짚음. `campaign_content_test.go` 이적 합류 레벨(한 판 이르게).
- 책략 공식(사용자 선택 H2·D0): `internal/core/combat.go` `healAmount` = ((레벨+10)×`HealLevelScale` 9 + 정신력×`HealMindShare` 0.5)×계수 — 정신력에만 비례해 높으면 너무 세고 낮으면 너무 약하던 것을 레벨 몫으로 받침. `api.go` 예상치 같은 식. `content.go` Rules 두 값, `assets/data/game.json`·`internal/testdata/mini/game.json`. 공격 책략은 현행 유지. `docs/logic-combat.md`. 비교 페이지 `result/20261201/runan-xiangyang-trait-spell-feedback/`.

## 2026-12-01 지난 이야기 갈림길에 안 간 갈래도

- 사용자: 한 갈래만 가면 다른 갈래가 있는지 알 수 없음 — 갈림길·선·분기 조건을 보이게.
- `internal/gui/chronicle.go` `layoutChronicle`: 기록이 있는 갈래가 하나라도 있는 갈림길은 모든 갈래의 선과 조건을 그림. 안 간 갈래는 어두운 선이 첫 지점 자리의 빈 고리(`stubs`)에서 멈춤. `docs/system-chronicle.md`.
- 확인: `_uidemo-vm -ui chronicle -size 2560x1700` 캡처(`result/20261201/chronicle-round/v3/`).

## 2026-12-01 지난 이야기 그래프를 둥근 원으로, 서주 갈래 이름

- 사용자: 노드가 조잡해 보임 — 둥근 원으로 깔끔하게. 글자가 아래로 밀림(그다음 살짝 높음), 고른 원 고리 안으로 선이 삐져나옴, 선 위쪽 여백이 적어 쏠림.
- `internal/gui/chronicle.go`: 오수전 도트·노끈 이미지 대신 벡터 원(장 시작 녹청·전투 구리·안 간 곳 쇠색)과 2px 금선, 꺾임은 곡선(`chronLine`), 고른 원은 금 고리, 갈래 이름은 테두리 없이. 이름 글자 y를 줄 상자 윗변 기준으로 고침(`chronicleCaption`), 원 둘레 여백을 고리 밖까지.
- `assets/scenario/hero/scenario.json`: 서주 갈래 이름 고순 격퇴 / 고순 생존 / 고순&제갈현 생존(제갈현만 산 경우는 격퇴 갈래와 같은 길이라 따로 없음). `docs/system-chronicle.md`.
- 확인: `_uidemo-vm -ui chronicle -size 2560x1700` 캡처(`result/20261201/chronicle-round/`).

## 2026-12-01 19~21장 다듬기·상점 이름표는 회색 금지

- 사용자: 19장 연주 부근 간옹 혼잣말이 뜬금없음, 원소가 시켜서 문추를 따라가는 게 부자연스러움 — 유비가 제 눈으로 보겠다고 청하게. 연진 문추는 잿빛 대신 당양 조운처럼 번쩍 뒤 바닥에 쓰러지게. 망탕산 기와집은 초가집으로. 채양은 관우 가까운 후방(16,16)에. 사자 장면 끝에 유비가 번궁에게 다가가는 동작 삭제. 유벽 대사(황건에 잠시 몸담았다 뛰쳐나옴, 원소 명으로 조조를 쳤으나 형세가 급함, 천자의 뜻으로 조조에 맞선 황숙을 모심), 공도 무례 양해. 주점 상인 이름표가 색이 없음 — 시험과 로직으로 막기.
- `assets/scenario/hero/explore19.json`: 간옹 `Chatter` 삭제. `story19.json`·`assets/scenes/ch19.json`: c19-y11b·y11c(유비 청, 곽도 의심), c19-y12·m06 대사. `c19-yj13` 문추 `Dead` → `Drop`(`royal_guard_horse`, `낙마#문추` `fallen_royal_guard`).
- `assets/graphics/maps/S_mangdang.json`: `huainan_mansion_2` 넷 → `huainan_cottage_2`·`huainan_cottage_3`, 기와 담(`twall`)·기와 대문 → 흙담·흙 대문, 둘은 울타리.
- `assets/scenario/hero/stage20.json`: 채양 (10,13) → (16,16), 그룹 `chief`(3라운드 `cai-pushes`에 끌려 나오지 않음). `story20.json` 마을 사람 "앞장선" → "군사를 이끄는". `assets/scenes/ch20.json`: c20-envoy-03 유비 이동 삭제.
- `story21.json`·`assets/scenes/ch21.json`: c21-r02·r02b·r04~r07, `chronicle.json` c21 요약.
- `internal/gui/explore.go`: `shopPlate` — 상점은 새 상품 빨강·인수 하늘·둘 다 보라, 그 밖은 노랑(11-29 개편 뒤 장비 추천이 없는 상점이 회색이 되던 것). `shopMark.gear` 삭제. `internal/content/explore.go`: 아무것도 팔지 않는 상점은 읽을 때 오류. `internal/gui/explore_shop_plate_test.go`.

## 2026-12-01 지난 이야기에 깬 지점만

- 사용자: 다시 하기(지난 이야기)에서 아직 안 깬 스테이지, 즉 저장 안 된 지점은 아예 안 나오게.
- `internal/gui/chronicle.go` `layoutChronicle`: 기록이 있는(읽을 수 있는) 지점만 그래프에 깔고, 갈림길은 기록이 있는 갈래만 레인으로(없으면 갈림길째 생략). 막 사이 요약은 뒤 지점 기록이 있으면 남김. 디버그 `설정하고 시작`을 켜면 전부 다시 깖. `internal/gui/uidemo_chronicle.go`: 디버그 켤 때 다시 깔기. `docs/system-chronicle.md`.
- 확인: `_uidemo-vm -ui chronicle` 캡처(`result/20261201/chronicle-hide-unplayed/`).

## 2026-11-30 19~27장 승리 보상에 상급 인수, 가상 27v 유기 생존 정리

- `assets/scenario/hero/stage19~27v.json`(stage19·20·21·22·23·24·25·25v·26·26v·27r·27v) `Reward`: 승리 보상에 `insu_high` 1 — 사용자: 19~27에서는 꾸준히 상급 인수를 줘야 함, 승리 조건에 걸기. 부목표 보상은 그대로 둠(더 얹는 몫). B27R은 승리 보상이 없어 새로 둠.
- `tools/mapgen/layouts/hero/stage24gen.py`·`stage25gen.py`·`stage26gen.py`·`southern_battles.py`·`stage27vgen.py`: 같은 보상. `stage25gen.py`는 지금 `stage25.json`(11-24 옛 지도 복원)과 맞지 않아 다시 돌리면 안 됨, `stage27vgen.py`는 `KeyError: 'Group'`으로 지금도 돌지 않음(이번 변경과 무관).
- `docs/fullstory.md` 18장 앞에 상급 인수 규칙. `docs/story-branches-outline.md`: 27v에서 유기가 죽는 옛 줄거리를 지우고 유기 생존·3장 유언 추대로, 가상 3장 앞머리(번성 보급로→상용→유기 유언·한중 기습→익주), 하후연 전사, 연의 형주 군부 시각(반골=충성 확인) — 사용자 11-30.
- 확인: `go test -p 1 ./internal/content/`, `./internal/core -run 'Merit|Objective|Reward|Campaign|Stage'`.

## 2026-11-30 당양 돌파 마지막 베기에 검 궤적

- 사용자 지적: 마지막에 칼을 꺼내 휘두를 때 번쩍은 하는데 휘둘렀다는 느낌이 없음 — 소드 트레일 모션 추가 요청.
- `tools/doteditor/tools/mounted_kits/zhaoyun_scene.py` `make_sword`(`zhaoyun_sword_scene`), `tools/doteditor/units/zhaoyun_sword.yaml`, `assets/sprites/zhaoyun_sword.spr`, `internal/sprite/testdata/units/zhaoyun_sword.png`: 검 시트 장면 줄 `sweep`(8프레임, 3D 변환 8방향) — 달리는 채로 검을 오른 어깨 위로 들었다가 앞을 지나 왼쪽으로 휘두르고, 쓸고 간 띠가 날 뒤에 남아 닿는 프레임에서 가장 크고 뒤 두 프레임에 흐려짐. 옛 줄은 그대로.
- `tools/scene_beats/changban_break.py` → `assets/scenes/ch26.json`: 마지막 베기를 `sweep_end`에서 `sweep`으로, 검을 뽑는 섬광을 0.5초 앞당겨(`DRAW`) 휘두르기와 궤적이 섬광에 묻히지 않게. 사용자: 칼 휘두르기가 너무 늦음(스프라이트 한 프레임 ≒ 화면 3프레임 느낌으로) → 섬광 0.5초 전.
- 사용자 지적: 두 기병이 함께 찌를 때 막기 효과만 있고 조운이 가만히 있음 — 창으로 같이 찔러 막아내듯. `internal/gui/scene_strike.go`: 앞 찌르기가 끝났는지 볼 때 그 사이 건 `Play`를 달리기로 덮어쓰던 것을, 찌르기가 서기 자세로 끝났을 때만 달리기로. `changban_break.py`: 두 기병이 0.3초 차(6.6 오른쪽, 6.9 왼쪽)로 찌르고 조운이 그쪽으로 찔러 창끝으로 맞받음(막기 방패 효과 유지), 7.2·7.5초에 하나씩 떨어뜨림. 처음 시도한 창대 내지르기 `parry`와 방패 효과 끄기(`React: none`)는 사용자가 "막는 모션이라기엔 애매, 방어막 느낌 사라짐"으로 거절해 되돌림.
- 사용자: 조운만 찌르기·칼 휘두르기를 화면 1프레임으로, 말은 그대로 — 몸이 재빠르게. `zhaoyun_scene.py` `THRUST_MS` 80·70·60·17·17·150·80·17·17·80, `SWEEP_MS` 50·50·17·17·120·80·80·100(몸이 옮겨 가는 프레임만 17ms, 다리는 `paced`로 같은 빠르기). `zhaoyun.yaml` `thrust_r`·`thrust_l`, `zhaoyun_sword.yaml` `sweep` 다시 굽기, 다른 줄은 그대로. 기병 셋은 칼날이 닿기 직전 창끝을 냄. 검 시트에 없는 7.6초 `look_l` 뺌. 영향 문서: presentation-scene-ride-fight.md, presentation-scene-action.md.

## 2026-11-30 조운은 청홍검을 찬 채 장판파에 출전

- `assets/scenario/hero/story26.json` `c26-grant-qinggang`: `Character: zhaoyun` — 사용자: 관우 적토마처럼 장착된 채 출전 목록에 뜨게, 다재다능 전이라 벗으면 다시 못 차도 됨.
- `internal/core/types.go`(`Character.Gifts`), `engine.go`(`dress`·`gift`·`ungift`·`keeps`, `wear`·`unequip`·`refitGear`), `formation.go`(승급), `api.go`(불러오기 정리·손상 검사): `grant`의 `Character`가 들 수 없는 장비도 이야기의 선물로 입히고, 벗거나 바꿀 때까지 저장·불러오기·승급에서 지움. 예전에는 들 수 없으면 창고에 남았음. `internal/core/changban_content_test.go`(`TestChangbanQinggangWornAsGift`). 영향 문서: data-scenario-node.md `Character`.

## 2026-11-30 당양 돌파: 기병이 쉴 새 없이 달려듦

- `tools/scene_beats/changban_break.py` → `assets/scenes/ch26.json`: 추격 기병이 오는 간격을 절반으로(첫 기병 줍기 뒤 1.2초, 이후 0.35~0.95초 간격, 마지막 셋은 8.1초 — 예전 14.15초). 기병이 더 일찍 돌아서고(`CUT` 1.0→0.6초) 숨 돌릴 틈이 없는 찌르기 둘(5·9 뒤)은 `Tempo` 1.6, 고개 돌리기는 틈이 나는 세 군데만. 뒤따르던 기병의 빈 말은 u -4로 빠짐(앞 말과 겹치지 않게) — 사용자: 조운에게 쉴 새 없이 달려들어 여유가 없게.
- `docs/presentation-scene-ride-fight.md`(새, 색인 등록): 이 장면을 어떻게 만들었는지 — 이야기 결정, 맵, 말이 멈추지 않는 장면 도트(`paced`·`look`·닿는 프레임), 엔진 `Gait`·검 효과, 한 시계 연출 생성기와 검사, 확인 방법, 사용자 지적과 고친 것 — 사용자 요청.

## 2026-11-30 당양 돌파 다듬기: 고개 돌리며 빠르게 찌르기, 멈추지 않는 질주

- 사용자 지적: 하후은 대사 "검을 메는"이 어색함, 앞만 보며 팔과 창만 스르륵 움직이는 찌르기가 어색함, 적 기병은 당기기만 하고 찌르지 않음, 검을 지나친 뒤에 줍는 모션이 나옴, 줍기 뒤 말이 다리를 멈춘 채 미끄러짐, 마지막에 벤 자세로 멈춰 있음.
- `assets/scenario/hero/story26.json` `c26-e01`: 하후은 "패잔병이 여기도 있었군. 죽어라!". `docs/fullstory.md`에도 적음.
- `tools/doteditor/tools/mounted_kits/zhaoyun_scene.py`, `units/zhaoyun.yaml`, `assets/sprites/zhaoyun.spr`: 새 줄 `ride`(목 위로 숙여 달리기, 반복)·`look_l`·`look_r`(숙인 채 고개만 좌우로), `thrust_r`·`thrust_l`을 10프레임으로 다시(고개를 먼저 돌리고, 당겼다가 네 프레임 만에 몸을 옆으로 꺾으며 길게 찌름, 30·30ms). 고개는 머리 도장을 45도씩 옆 방향 것으로 찍음(`look`). 다리 위상은 프레임 시간으로 걷기 빠르기에 맞춤(`paced`). `zhaoyun_sword.yaml` `sweep_end` 900→260ms.
- `internal/gui/player.go`(`walking`, `update`): 걷는 중에 `Play`한 동작이 끝나면 서기 대신 걷기로 돌아감 — 줍기 뒤 말이 선 채 미끄러지던 원인. `internal/scenes/scenes.go`·`check.go`, `internal/gui/scene.go`·`scene_strike.go`: 장면 단계 `Gait`(걷는 동작을 시트의 반복 줄로; `-`면 걷기). 영향 문서: presentation-scene.md 단계 표, presentation-scene-action.md "달리며 싸우기".
- `tools/scene_beats/changban_break.py` → `assets/scenes/ch26.json`: 조운 `Gait: ride`, 찌르기 사이 `look_l`/`look_r`(왼쪽 보고 오른쪽 보고), 기병의 찌르기 `Tempo` 2.4로 짧게 하고 막힌 기병의 `hit`는 찌르는 프레임이 보인 뒤에, 마지막 셋도 창끝이 나가는 순간 섬광. 청강검은 손이 닿는 자리(조운 위치 +0.3칸)로. 마지막 베기 뒤 멈추지 않고 같은 빠르기로 화면 밖까지 달림.

## 2026-11-29 장판파: 청강검은 장면에서, 보조 목표는 장판교 지키기

- `assets/scenario/hero/stage26.json`(`tools/mapgen/layouts/hero/stage26gen.py`로 생성): 하후은과 일기토·청강검 보조 목표를 빼고, 구역 76(장판교 북쪽)과 보조 목표 `bridge`(조운 말고 아무도 다리 건너편에 가지 않음)를 넣음. 시작 컷신에 조운 "익덕 장군, 상황이 위급합니다! 저를 맞으러 건너오지 마시고 장판교를 지켜 주십시오!"·장비 "걱정 말유! …", 어기면 조운 "건너오지 마십시오! …"(`bridge-left`: 조운이 북쪽에 있을 때 아군 둘 이상, `bridge-left-alone`: 조운이 떠난 뒤 하나라도). `story26.json` `c26-grant-qinggang`: 우물 장면 뒤 청강검 확정 지급 — 사용자: 하후은 돌파는 장면 연출로, 청강검은 얻은 채 출진, 조운을 덜 키우면 보조 목표를 어기고 구하러 내려가야 할 수도.
- `internal/content/cond.go`: 조건의 대상도 행동처럼 `X@area:N`을 받음(엔진 `matching`은 이미 지원). `internal/core/changban_content_test.go`(`TestStageChangbanBridgeObjective`).
- `assets/scenario/hero/story26.json`(`c26-break` 장면 노드 "당양 · 장판 들길", `c26-e01` 하후은 "패잔병이 여기도 있었군. 죽어라!"), `assets/scenes/ch26.json`(`c26-break`, `NoSkip`), `tools/scene_beats/changban_break.py`(새, 한 시계로 짜고 칼 닿는 거리·겹침을 검사한 뒤 씀): 우물 장면 뒤 돌파 — 하후은과 엇갈리는 한 번의 크리티컬, 하후은 낙마(`fallen_royal_guard`), 청강검이 핑글핑글 돌며 날아가 하후은 뒤 땅에 70도로 꽂힘, 조운이 달리며 몸을 숙여 뽑음, 기병 10기가 돌아서 추격: 오른쪽·왼쪽 하나씩, 좌우 하나씩, 셋(찌르기→양쪽 창 한꺼번에 막기→연속 찌르기 둘), 셋 동시(섬광·검 소리·셋 낙마, 벤 자세로 멈췄다가 다시 질주). 떨어진 기병의 말은 길 밖으로 빠지며 느려져 화면 밖으로 — 사용자 연출(11-29).
- `tools/scene_maps/changban_road.py`(새), `assets/graphics/maps/S_changban_road.json`, `index.json`: 12×150 장판 들길(누런 풀·`mottle_ground` 얼룩, 가운데 흙길, 길가에 피난민이 버린 자루·부러진 창·쓰러진 깃발·수레, 기병 줄과 빈 말이 빠지는 땅(u -3~14)은 비움) — 원문사극 긴 맵(광릉 들판)은 풀빛·소품이 광릉이라 새로 만듦.
- `tools/doteditor/tools/mounted_kits/zhaoyun_scene.py`(새), `tools/doteditor/units/zhaoyun.yaml`, `zhaoyun_sword.yaml`, `assets/sprites/zhaoyun*.spr`, `internal/sprite/testdata/units/zhaoyun*.png`: 조운 장면 줄 `thrust_r`·`thrust_l`·`parry`·`pickup`(3D 변환, 8방향, 말은 계속 달림, 몸 옆으로 숙이기 `bend`), 검 시트 `sweep_end`(공격 마지막 프레임에서 궤적을 지운 한 프레임). 옛 줄 192프레임은 그대로임을 확인.
- `internal/gui/scene_sword.go`(새)·`scene.go`·`internal/scenes/scenes.go`·`check.go`: 장면 효과 `sword_throw`(배우에게서 튕겨 돌며 날아가 `At`에 비스듬히 꽂힘)·`sword_take`(뽑아 감). 장면 검사는 장면 안 `Sprite` 단계로 바꾼 시트의 동작도 `Pose`로 인정. 영향 문서: presentation-scene.md 효과, presentation-scene-action.md "달리며 싸우기".
- 확인: `go test ./internal/scenes/ ./internal/content/ ./internal/sprite/`, `./internal/gui -run 'TestScene|TestScenario|TestUIContent'`, `./internal/core -run 'TestStageChangban|TestCampaign|Waypoint'`, `_uidemo-vm -ui scenenode -stage c26-break,c26-e01` 녹화 `result/20261129/changban-breakthrough/`.

## 2026-11-29 장판파 자동실행 속도, 융중 꽃잎, 화면 밖 화자

- `internal/ai/ai.go`(`steps`)·`route.go`: 도달 목표 경로 탐색이 칸을 고칠 때마다 `Engine.StepCost`로 그 유닛의 특성 효과를 다시 계산하던 것 — 한 번의 탐색(과 `goalRoute`의 다섯 번)에서 칸당 한 번만 묻고 기억. 결정은 같음(B26 2라운드 최종 위치·HP 동일). `cmd/_actprof`(임시) B26 2라운드 46.6초 → 5.6초 — 사용자: 장판파 자동 진행이 느림.
- `assets/scenes/ch24.json`(`c24-cottage3`), `explore24.json`·`explore24_return.json`(융중): 복숭아 꽃잎 효과 뺌 — 사용자: 대나무 초록에 분홍 꽃잎이 어색함, 좋은 효과를 찾기 전까지 빼 둠.
- `internal/gui/scene_bamboo.go`(새, `sunrays`·`bambooleaves`), `scene.go`·`scenario.go`(잎은 대화창 뒤에 한 번 더 그림), `internal/scenes/check.go`, `scene_edit_side.go`, `../tools/spritetool/assets/ver5-fx/bamboo_leaf.py`(새)·`pixels.json`·`settings.json` → `assets/graphics/effects/fx.*`(fx만 구움), `assets/scenes/ch24.json`(`c24-cottage3` Ambient): 융중 셋째 방문에 봄볕 줄기(스크롤에 따라 줄기마다 기울기가 바뀜, 가장 크게)와 렌더한 대나무 잎(그림자·착륙 없이 떨어지다 사라짐, 대화창 앞) — 사용자가 시안 `result/20261129/longzhong-fx/`에서 A+B를 고름.
- `internal/gui/scene.go`(`turnToSpeakers`·`outOfShot`·`offShot`, `scene.framed`): 말하는 사람이 화면 밖이면 그 줄에서 포커스를 옮김(직접 잡은 카메라·`Mute` 노드 제외) — 사용자: 형주 즈음부터 아군이 말하는데 화면에 안 나옴. 11-21에 자동 포커스를 `Focus` 노드에만 쓰게 바꾼 뒤, 탐험에서 이어지는 장면(`adoptScene`)은 카메라가 걷던 자리에 남아 `c22-meet`·`c22-rice` 등에서 화자가 화면 밖이었음. `internal/gui/scene_speaker_view_test.go`(`TestSceneSpeakersInView`), `campaign_e2e_test.go`(`SRPG_E2E_VIEW=1`) · 영향 문서: presentation-scene.md `Focus`

## 2026-11-28 make android-install: 연결된 기기마다 한 번씩

- `tools/android_install.sh`(새), `Makefile`: adb에 같은 폰이 무선 IP와 mDNS 이름으로 두 번 잡혀 "more than one device"로 설치가 멈추던 것 — 연결마다 `ro.serialno`를 읽어 같은 기기는 한 번만, 여러 기기면 모두에 설치하고 기기마다 결과를 출력. `ANDROID_SERIAL`이 있으면 그 기기만. 사용자 요청.

## 2026-11-28 장면 액션·바닥 무늬 문서와 스킬

- `docs/presentation-scene-action.md`(색인 등록): 점프·쓰러짐·일기토·교전의 지켜야 할 것(사용자 지적 모음), 엔진 단계, 생성 도우미와 검사, 고친 함정. `docs/presentation-scene.md` "바닥 무늬": `smooth_ground`·`mottle_ground`.
- `~/orca/mhdemo1/.claude/skills/scene-action`, `ground-patches`: 위 문서를 따라 같은 일을 하는 스킬 — 사용자 요청(황건적보다 이런 연출 기술을 스킬로).

## 2026-11-28 세력 모습 정리 문서·스킬

- `docs/presentation-faction-look.md`(색인 등록), `~/orca/mhdemo1/.claude/skills/faction-look/SKILL.md`: 황건적 작업(비전투 도트·병사 표식·세력 색·진채·외침)을 다섯 겹의 절차와 걸린 점으로 정리 — 다른 세력에 같은 일을 이어 하기 위해(사용자 요청). 결과 화면 `result/20261128/turban-look/`.

## 2026-11-28 황건병 노란 머리띠

- `tools/doteditor/units/{bandit,ruffian}.yaml`, `assets/sprites/{bandit,ruffian}.spr`, `internal/sprite/testdata/units/`: 산적·무뢰배 192프레임씩 머리띠를 한 줄 굵게 하고 뒤로 날리는 매듭 꼬리 두 가닥(측면·뒷모습)을 프레임마다 손으로 찍음 — 1배율에서도 황건 띠가 읽히게.
- `internal/content/content.go` `Faction.PlainExtras`, `assets/data/game.json`(turban), `internal/gui/scene.go`·`look.go`: 장면 엑스트라(`#` 붙은 배우)가 장수용 진영색(황건은 흰빛)으로 칠해져 머리띠가 희게 보이던 것을, 황건만 전투의 일반 병사처럼 노란색으로. 전투의 장수급은 그대로 흰 띠.
- 효과 이름 `blaze` → `bonfire`(스킬 ID와 겹쳐 엔진 순수성 검사에 걸림).

## 2026-11-28 타이틀 영상: 황건 진채와 외침 글자

- `internal/gui/scene_shout.go`, `scene.go`, `internal/scenes/scenes.go`: `Shout`·`ShoutSize` — 머리 위에 굵은 고딕(Noto Sans KR 800) 글자를 노란 글자에 어두운 테두리로 크게 찍어 외침, 필름 색 전에 그려 함께 바램. 문구는 데이터 문자열이라 번역은 문구만 바꿈. `Chatter "-"`가 떠 있던 웅성거림 말풍선도 거둠.
- `tools/title_reel/turban_camp.py`, `assets/graphics/maps/S_title_turban_camp.json`, `index.json`: 평원에 제단·향로·노란 깃발·화로, 문 난 목책·망루·군막을 맵 오브젝트로 세운 황건 진채.
- `tools/title_reel/build.py` `rally`: 진채 앞에서 군중이 조용해지고 장각이 "창천이사!" "황천당립!", 장량·장보가 받아 외치고 군중 몇이 앞줄부터 따라 외침; 군중은 머리띠 맨 산적·무뢰배만 — 사용자 승인 시안(https://claude.ai/artifact/8pddAmQH5uVYw4kNxTM6wP, 고딕).

## 2026-11-28 여울을 걷는 대군이 버벅이지 않게: 다리 잠김을 레이어 없이

- `internal/gui/field_wade.go`, `field.go`, `field_render.go`, `editor.go`: 물에 선 사람을 그릴 때 사람마다 화면 크기 임시 레이어를 비우고 합성하던 것(552명이면 매 프레임 1천 번 넘게 그릴 곳이 바뀜)을, 그림을 물 높이에서 잘라 위는 그대로·아래는 물빛으로 어둡게 반투명하게 캔버스에 바로 그리게 바꿈. 다리 둘레 물결은 매 프레임 벡터로 긋던 것을 크기(반 픽셀 단위)·앞뒤·배율별로 한 번 그려 둔 그림으로(`rippleRing`). 백하 하류 장면 1500프레임 재생 56.7초 → 24.4초, 유닛 그리기 CPU 1.62초 → 0.20초. 물 높이의 1px 밝은 줄은 없어짐 — 사용자 지적(버벅임).

## 2026-11-28 백하 여울을 전투 맵 여울처럼, 둑 위 자루 없앰, 여울에서 다리 잠김

- `internal/scenemap` `Rules.Ford`, `plan.go` `ground`, `scene.json`(`"ford": "S"`, `S`는 물 땅): 장면 지도의 여울은 강물 타일 위에 전투 맵 여울 돌바닥(`ford_bed_0..7`)을 얹음. 앞서 만든 흙탕물 위 맑은 물(`Flood.Kinds`)은 가장자리에 흙색 테두리가 보이고 전투 맵 여울과 달라 지움 — 사용자 지적.
- `internal/scenemap/scenery.go`: 깊은 강이 여울(`S`)과 맞닿는 가장자리에 거품을 두르지 않음.
- `internal/gui/field_wade.go`: 장면 지도 여울(`S`)에서도 사람의 다리가 물에 잠기고 물결이 생김(전투 맵 `s`와 같게) — 사용자 요청.
- `tools/scene_maps/baihe_dike.py`, `S_baihe_dike.json`: 둑 위 곡식 자루 줄을 없앰(수공 둑 샷에 판자 위로 자루가 보였음) — 사용자 요청.

## 2026-11-28 수공 여울 샷: 북동쪽이 끊기지 않게 실제 거리로 다시 굽고 2.4초 길게, 백하 장소 이름, 여울은 얕은 물, 영천 방위

- `tools/floodsim.py`: 둑과 여울 사이를 8칸으로 줄여 계산하고 여울 샷을 14칸 밀어 그리던 것(`GAP`)을 실제 22칸 거리로(`FORD` 30, `GAP` 0, 하류 v 50까지, 저수지 v −20까지) — 2배율 여울 샷 우상단에서 물이 직선으로 끊겨 보이던 것. 두 샷 모두 모든 줄을 굽고, 여울 샷은 1.9~5.8초(물머리는 4.7초 무렵 여울에 닿음, `T_SPRAY`). 계산 영역 위·옆 끝에 벽 압력이 없어 고인 물이 경계에 쌓여 발산하던 것을 반사벽으로 고침(옛 굽기에서는 그 줄이 화면 밖이라 안 보였음, 계산도 빨라짐). 프레임은 잘라 눌러 들고 있음(`squeeze`), `--probe`(물머리 위치만), `FLOOD_V0`·`FLOOD_POOL`·`FLOOD_END`·`FLOOD_OUT`. 미리보기는 2배율 틀.
- `assets/graphics/effects/flood/suigong.*`: 다시 구움(390프레임, idx 12MB). 여울 샷이 2.2초 → 4.56초.
- `internal/gui/field_surge_show.go`, `uidemo_suigong.go`: `fordWater` 상수 대신 구운 여울 샷 길이(`fordSecs`)로 흰 화면 시작·끝을 정함, 물이 부서지는 소리·물보라 소리·병사 외침은 구운 물보라 시작(`strike`) 기준, `marchAfter` 4.6.
- `tools/sfx/flood.py` `--longer`(기본 2.36): `flood-surge`의 부풂을 흰 화면 정점까지 늘려 다시 만듦.
- `internal/scenes/scenes.go` `Step.DamPlace`, `field_surge_scene.go`, `hud_corner.go`: 쇼가 둑과 관우를 보는 동안 장소 칸에 "백하 · 상류". `story25.json`: 수공 장면 Place "백하 · 나루" → "백하 · 하류", 둑 위 대화 장면 "백하 · 둑 위" → "백하 · 나루". `ch25.json` `DamPlace`. 사용자 지정.
- `internal/scenemap` `Flood.Kinds`, `field_flood.go`, `scene.json`(`S`: 맑은 강물 색 얕은 물, 걸을 수 있음), `tools/scene_maps/baihe_dike.py`: 백하 여울(v 30 이하)을 마른 흙 띠(황무지로 보임) 대신 얕은 물로 — 깊은 강이 남서쪽으로 여울로 이어짐.
- `assets/scenario/hero/story02.json`, `stage02.json`, `tools/mapgen/layouts/hero/stage02.txt`, `docs/fullstory.md`: 영천 방위를 화면 기준(우상단 북)으로 — 남동→동, 동북→북, 남서→남, 서북→서, 성문은 북문·남문.
- `docs/logic-suigong.md`: 위 내용 반영.

## 2026-11-28 장각·장량·장보 비전투 도트, 타이틀 장각의 외침

- `tools/doteditor/tools/civ3d.py`, `story_heads.py` `loose`, `tools/doteditor/units/{zhangjiao,zhangliang,zhangbao}_noncombat.yaml`, `assets/sprites/…_noncombat.spr`: 황건 세 형제를 도사로 — 상투 없이 풀어헤친 머리 위에 노란 천 띠 한 줄, 등 뒤로 늘어진 머리, 누런 도포와 황색 띠. 장각은 희끗한 머리와 긴 수염에 두 팔을 하늘로 치켜드는 동작, 장량은 검은 머리와 염소수염, 장보는 검은 머리와 텁석부리. 머리털·띠는 말갈기·안장 태그에 두어 전투 도트용 `Look.Palette`(themeA·themeC·hair)가 바꾸지 않게 함.
- `assets/data/characters.json`·`characters_story.json`: 세 사람 `Look.Scene`.
- `tools/title_reel/build.py`: 장각의 외침 컷에서 양옆 황건병 대신 장량·장보, 장각은 두 팔을 치켜들고 외침 — 사용자 피드백(황건적 느낌).

## 2026-11-28 25장 신야 서문, 방위 규칙, 영천 파재 대사, 수공 배율 2

- `assets/scenario/hero/story25.json`, `docs/fullstory.md`, `docs/presentation-scene.md`: 조홍 대사를 "동문·남문·북문은 불, 서문만 불이 없다 — 서문으로!"로, 백하는 신야에서 서쪽 — 조인군이 서쪽으로 건너가는 방향과 맞춤.
- `tools/scene_maps/xinye_town.py`, `S_xinye_town`: 열린 문을 동문에서 서문으로(동문은 닫힘). `assets/scenes/ch25.json`: 불 효과를 서문 대신 동문 자리로.
- `assets/scenario/hero/stage02.json`, `docs/fullstory.md`: 파재 "북쪽에도…… 남쪽에도…… 동쪽에도!"(장보 북·장량 남·파재 동 진영 위치 기준).
- `internal/gui/field_surge_show.go`, `uidemo_suigong.go`: 수공 연출 배율 4 → 2.
- `../AGENTS.md`: 화면 방위(우상단 북·좌상단 서·우하단 동·좌하단 남) 규칙 추가.

## 2026-11-28 타이틀 영상: 평원 얼룩, 이미 뛰는 중에 열리는 서주, 쉬지 않는 관우, 정박선 피하는 상륙

- `internal/scenes/reel.go`, `internal/gui/title_reel.go`: 컷의 `Lead` — 열리기 전 어둠 속에서 그만큼 먼저 돌림(서주는 백성이 이미 뛰는 중에 밝아짐).
- `tools/title_reel/extend_map.py` `mottle_ground`, `S_title_long_field.json`, `S_title_gyeqiao.json`: 진군·삼영전·계교의 평원에 황무지 얼룩을 덩어리로 얹음(흙길은 그대로).
- `tools/title_reel/build.py`: 서주는 백성을 벤 조조군이 곧장 관우 쪽으로 달려와, 관우가 첫 적을 벤 뒤 0.7초 만에 다음 적과 붙음(전에는 다음 적이 아직 멀어 3.7초 서 있었음), 유비·장비가 한두 합 싸울 즈음 어두워짐; 적벽은 원이 실제로 가는 곧은 길을 따라 들어오는 병사의 등장 위치를 계산(원 안에서 나타나던 병사), 상륙하는 배는 매어 둔 배·부두가 있는 줄과 그 양옆을 피함 — 사용자 피드백.

## 2026-11-28 타이틀 영상: 움직이는 중에 닫기, 숨 쉬지 않는 일기토, 갑자기 생기는 것 검사, 나루에서 시작하는 적벽, 땅 무늬

- `internal/scenes/reel.go`, `internal/gui/title_reel.go`: 컷의 `End` — 마지막 무리가 시작한 지 그만큼 지나면 사람들이 움직이는 채로 어두워짐(전에는 모든 동작이 끝나 멈춘 뒤 어두워졌음). 관도·서주·삼영전·계교·적벽에 씀, 잘라 내던 뒤 동작은 남김.
- `tools/title_reel/build.py` `duel`: 막은 쪽이 칼이 닿는 순간 되받아침, 같은 사람이 이어 칠 때만 휘두름이 끝나길 기다림, 센 일격은 멈추는 힘 모으기 대신 크게 밀어냄, 밀려날 때 때린 쪽이 함께 들어감, 네 합마다 한 칸 물러섰다 다시 붙음 — 합 사이 대기 자세로 서는 순간이 없게.
- `internal/gui/title_reel_test.go` `TestTitleReelNoPopIn`: 컷을 프레임마다 돌려 원 안쪽에서 갑자기 나타나거나 사라지는 사람·소품을 잡음. 잡힌 것: 적벽에서 겹침 검사로 뺀 병사의 배가 물 위에 남았다가 나루로 순간이동(병사와 함께 뺌), 곡식 나눔의 자루가 손 앞에 생겨남(뺌).
- 적벽은 부두·매어 둔 배·등롱이 보이는 나루에서 시작해 북서로 쫓아감.
- `tools/title_reel/extend_map.py` `smooth_ground`: 초원·황무지가 긴 띠로 놓여 화면에서 지그재그 가로선과 대각선이 되던 맵(강하 나루→적벽, 관도 들판)을, 황무지 비율은 그대로 두고 세 크기 노이즈를 그 비율로 잘라 둥근 덩어리로 다시 깖.

## 2026-11-28 타이틀 영상: 일기토 뒷걸음·템포, 구출 관우, 서주·적벽 다시 짬, 칸 크기 바로잡음

- `internal/gui/scene.go`: 곧은 한 번 이동(`Ease`)의 뒷걸음(`Back`)이 몸을 먼저 돌려 늘 등을 보이던 것을 고침, 뒷걸음 뒤 보통 걸음은 다시 앞을 봄; 타이틀 영상은 카메라가 목표점에 바로 붙음(늦게 따라가 관도 화면이 대열로 늦게 돌아오고 작은 방이 원 가장자리로 밀리던 것).
- `internal/gui/player.go`, `scene_strike.go`, `internal/scenes/scenes.go`: `Tempo` — 때리는 동작과 받는 쪽 동작을 배속으로; 일기토는 2배에 합 사이 쉼 없앰.
- `internal/gui/scene_arrow.go`: 불화살 연기 꼬리(타원) 뺌.
- `tools/title_reel/build.py`, `assets/scenes/title/reel.json`: 화면 칸 크기를 64×32로 바로잡음(32×16으로 계산해 원이 두 배 넓은 줄 알았음); 등장해야 할 이름 있는 인물이 끝내 안 나오면 검사 실패(구출의 관우가 진입 경로가 막혀 빠지던 것); 서주는 북서쪽에서 백성을 베고 계속 쫓던 조조군을 동쪽에서 온 관우가 한 칼에 베고, 이어 3~4합씩, 유비·장비 합류, 남서쪽 조조군은 원 밖에서 들어옴, 유비군이 보일 즈음 닫힘, 화면 오른쪽으로 2칸; 관도는 기병과 창병이 한창 싸울 때 닫음; 적벽은 배로 강을 건너 나루에 내리는 손권군부터, 한 줄 걸러 달려 겹치지 않음 — 사용자 피드백.
- `tools/title_reel/turn_map.py`, `assets/graphics/maps/S_title_chibi_shore.json`, `assets/graphics/index.json`: 강하 나루를 반 바퀴 돌린 적벽 진영(강·나루가 남서쪽).

## 2026-11-27 타이틀 영상: 관도 밤 불화살, 적벽 추격 다시 짬, 회피 방향·삼영전·서주·구출 고침

- `internal/gui/scene_arrow.go`, `internal/gui/field_night.go`, `internal/gui/scene.go`, `internal/scenes/scenes.go`: `FireArrow` 불화살(촉의 불꽃·연기 꼬리·주변 빛, 꽂힌 자리에서 잠시 탐), `Time` `deepnight`(짙은 어둠, 사람은 횃불 없이 불빛 곁만 보임), `bonfire` 효과(화로의 큰 불빛, 처음엔 blaze였으나 스킬 ID와 겹쳐 바꿈) — 관도를 밤으로.
- `tools/title_reel/guandu_camp.py`, `assets/graphics/maps/S_title_guandu_field.json`: 진영 녹각·목책·망루와 화로 둘을 맵 오브젝트로(장면 소품은 밤 어둠 위에 그려져 밝게 뜸), 목책은 원 가장자리 쪽 양옆에만.
- `tools/title_reel/build.py`, `assets/scenes/title/reel.json`: 일기토 회피는 피하는 쪽이 상대를 보고 뒷걸음, 따라붙는 쪽은 앞을 봄(예전엔 따라붙는 쪽이 등을 보임); 삼영전은 여포가 우세; 서주에 유비·장비가 실제로 나옴(등장 전 경로 계산이 실패해 빠지던 것), 남서쪽 조조군이 허공을 찌르던 것 대신 백성을 쫓다 관우에게 몰림; 구출은 황건적이 포위를 좁히고 유관장이 달려와 베고 유비가 다가가 인사받음; 헌제 맞이를 백문루 앞으로; 관도는 몇 기가 둘째 줄에 닿을 즈음 닫음; 적벽은 줄마다 달아나는 조조군을 화면이 북서로 따라가고 손권군(조조군과 비슷한 수)이 맨 뒤부터 베거나 둘러싸며 남서·북동에서도 옴, 진영 곳곳 불; 조조 도주 컷 뺌 — 사용자 피드백.
- `assets/graphics/maps/S_title_jiangxia_harbor.json`: 추격을 따라가게 사방 66칸으로 넓힘.

## 2026-11-27 타이틀 영상: 구출·삼영전·헌제 맞이 추가, 관도·서주·적벽·계교 다시 짬

- `tools/title_reel/build.py`, `assets/scenes/title/reel.json`: 장세평·소쌍 구출, 호뢰관 삼영전, 헌제 맞이 컷 추가; 관도는 화면이 기병 돌격을 따라간 뒤 대열로 돌아오고 대열은 합친 자리를 지키며 진영 입구(녹각·울타리·망루)를 둠, 기병은 닿는 대로 2~3합 뒤 돌파; 서주는 들판의 학살과 관우 쪽으로 몰리는 조조군; 적벽은 서 있던 병사 정리; 계교 피하기는 마주 본 채 뒷걸음; 진군 유비 부대 6×6 경보병과 다른 제후 상급 병종, 유비 부대가 보이면 닫음; 사람을 따라다니는 소품 없앰; 정해진 합수의 `fight`·일기토 `duel`; 검사가 걸음·밀려남을 시간 순으로 계산 — 사용자 피드백.
- `tools/title_reel/cliff_map.py`, `assets/graphics/maps/S_title_gyeqiao.json`, `S_title_guandu_field.json`, `S_title_jiangxia_harbor.json`(넓힘), `assets/graphics/index.json`: 서에서 북으로 곧은 절벽의 계교 들판, 넓힌 관도 들판.

## 2026-11-27 장면 맵 화면 크기 렌더·타이틀 난전 다시 짬

- `internal/gui/scene.go` `drawScene`: 장면 맵도 전투 맵처럼 `prepareRender`로 화면 크기 캔버스에 보이는 것만 그리고 확대 없이 옮김 — 맵 전체 크기 캔버스(넓힌 평원 레이어당 361MB)가 메모리와 속도를 잡아먹던 것. 전후 픽셀 비교(장면 맵 60종·타이틀 컷).
- `internal/gui/scene.go` 소품 그리기: 사람을 따라다니는 소품(배) 위에 그 사람을 다시 그림 — 배에 탄 병사가 가려지던 것.
- `tools/title_reel/build.py`, `assets/scenes/title/reel.json`: 칼이 닿는 순간의 거리 검사, 추격은 도착하는 칸에서 벰, 약탈 아낙은 원 밖에서 곧게 쫓아온 황건적이 등 뒤에서 벰, 나루터·서주·관도를 차례식 난전으로(아무도 서 있지 않음), 관도는 궁병이 원 밖까지 빠지고 창병 네 줄이 메운 대열을 기병이 줄마다 뚫음(순간이동하던 `Through` 뺌) — 사용자 피드백.

## 2026-11-27 타이틀 평원 맵 크기 줄임

- `tools/title_reel/extend_map.py`, `assets/graphics/maps/S_title_long_field.json`: 165칸 긴 들판을 타이틀이 쓰는 줄·칸(v −30~92, u −50~62)만 남기고 자름 — 장면은 맵 전체를 한 장에 그려서, 넓힌 평원 한 장이 13248×6816px(레이어당 361MB, 텍스처 최대 8192 초과)이 되어 도주 컷이 느리고 메모리를 3GiB 넘게 썼음. 7840×4112px(129MB)로 줄고 캡처 기준 400프레임 20초 → 10초.

## 2026-11-27 타이틀 영상 4차: 진군 줄 맞춤·서주 고을 난전·관도 궁병 교대

- `tools/title_reel/build.py`, `assets/scenes/title/reel.json`: 진군 병사의 자리·출발 흩어짐을 줄임, 서주를 성벽 안 큰 고을(`S_title_xuzhou_town`)의 곳곳 약탈·학살과 진행 방향대로 베고 지나가는 관우·합류하는 유비군으로 다시 짬, 관도를 녹각 앞 궁병의 짝수 자리 후퇴·옆걸음과 그 틈으로 오르는 창병의 교대, 기병 충돌과 둘째 줄 난전으로 다시 짬, 관군과 황건적의 싸움 컷을 뺌, 같은 편끼리는 도망길에서 비켜 지나가고 추격 줄은 피함 — 사용자 피드백.
- `assets/graphics/maps/S_title_xuzhou_town.json`, `assets/graphics/index.json`: 서주 고을의 타이틀용 넓힌 사본.

## 2026-11-27 타이틀 영상 3차: 필름 색감·무음·말풍선·화면 밖 그리기 생략·엇갈림 검사

- `internal/gui/title_film.go`, `title_reel.go`: 바랜 색·밝기 흔들림·필름 입자·긁힘·먼지의 옛 필름 효과, 원 오른쪽 끝을 메뉴 왼쪽에, 디버그 빌드의 컷 넘기기 줄 — 사용자 요청(옛 영화 느낌, 특정 장면 전환 버튼).
- `internal/gui/sound.go`: 타이틀 영상 중 `ui-` 아닌 효과음을 내지 않음 — 회상은 소리 없이 장면으로.
- `internal/gui/scene.go` `bubble`·`bubbleRect`: 타이틀 영상의 말풍선을 절반 크기로 — 1배율 장면에 맞춤.
- `internal/gui/scene.go` `drawScene`: 장면 맵 전체 캔버스에서 카메라에 들어올 범위(`DrawBounds`)만 그림, 바꾸기 전과 픽셀 동일 — 큰 타이틀 맵(평원)에서 300프레임 286초 → 18초.
- `internal/gui/scene_shot.go` `sceneFlash`: 타이틀 영상의 섬광을 30%로 — 치명타 섬광이 원 전체를 하얗게 덮던 것.
- `internal/gui/scene_melee.go`: `Brawl`이 떨어진 상대에게는 휘두르지 않음 — 허공 칼질 방지.
- `tools/title_reel/build.py`, `assets/scenes/title/reel.json`: 걷는 도중 편이 다른 사람끼리 지나치는지 시간별 검사, 쓰러진 몸 위는 지나가되 선 사람은 돌아가는 길, 궁수는 난전 중 쏘지 않음, 서주 학살·방어를 한 컷(관우 돌입)으로, 나루터는 배로 와서 배를 남기고 북서쪽으로 공격·조조군 흐트러짐, 관도는 낙마 말이 다섯 칸 뒤 옆으로 빠지고 기병 40기가 문을 뚫고 진영 안을 휘저음, 백문루 뒷걸음 미끄러짐 제거와 카메라 위치 — 사용자 피드백.

## 2026-11-27 타이틀 영상 2차: 회상 원·1배율·쓰러짐·난전·검사

- `internal/gui/title_reel.go`: 컷을 1배율로, 무작위 자리의 회상 원(가운데 밝고 바깥으로 어두워짐, 메뉴 왼쪽)에 보이게, 메뉴 쪽 어둠은 옅게 — 사용자 요청(작게, 회상 느낌, 자리 무작위).
- `internal/scenes/scenes.go`, `internal/gui/scene_melee.go`, `scene.go`, `scene_strike.go`, `player.go`, `field.go`: 단계 `Fall`(피격→탈진→넘어져 누움, 민중은 엎드림)·`Kill`·`Hop`(환호 점프)·`Brawl`(배경 난전)·`Drop`(낙마, 빈 말은 계속 달림)·`End`(도착 후 방향), `pant` 자세, 쓰러진 배역은 남은 길을 걷지 않음 — 회색 사망·제자리 칼질·가만히 선 병사 지적.
- `internal/gui/scene_arrow.go`: 화살이 떨어진 자리에 꽂혀 남고, 멀리 쏠수록 높게 솟음 — 화살이 어디로 갔는지 모르겠다는 지적.
- `cmd/_reelgrid`, `tools/title_reel/build.py`, `tools/title_reel/extend_map.py`, `assets/graphics/maps/S_title_*.json`, `assets/graphics/index.json`: 엔진 보행 판정으로 걸음·겹침·칼 거리·원 밖 퇴장·맵 끝을 검사하는 생성기, 길 찾기, 넓힌 타이틀용 맵 사본 — 벽·강 통과, 중간에 사라짐, 맵 끝 노출 지적.
- `assets/scenes/title/reel.json`: 21컷으로 다시 씀 — 곡식은 들어서 건넴, 기호만 쓰는 말풍선, 진군은 장수 1+8×8 방진 3진, 계교·백문루·관도(궁병→기병 돌격→녹각 난전, 발석차 뺌)·삼고초려 눈·나루터 북서 공격·화용도 관우 북서 배치.
- `internal/gui/title_reel_test.go`, `docs/presentation-scene.md`: 새 단계와 타이틀 영상 설명 — 문서 동기화.

## 2026-11-27 타이틀 영상 맵: 관도 들판·부서진 선단

- `tools/scene_maps/guandu_field.py`, `assets/graphics/maps/S_guandu_field.json`, `assets/graphics/index.json`: 관도 들판 장면 맵 새로 만듦 — 북동쪽 40칸 들판을 달려오는 원소 기병, 녹각·목책과 문 넷을 지키는 창병, 그 뒤 넓은 맨땅의 궁병 60명을 타이틀 영상에 세우려고(배율 1에서 판 끝이 안 보이게 사방 30칸).
- `tools/scene_maps/chibi_wreck.py`, `assets/graphics/maps/S_chibi_wreck.json`, `assets/graphics/index.json`: `S_chibi_fleet`의 긴 갑판을 물로 가른 조각 다섯·끊긴 난간·부러진 창과 깃발로 바꾼 맵, 지도 탁자 뺌, 물을 사방 30칸으로 넓힘 — 가운데 긴 갑판이 무엇인지 헷갈린다는 사용자 의견, 가라앉은 배의 잔해로 읽히게.
- `docs/presentation-scene.md` 장면 맵 표: 두 맵 줄 추가 — 문서 동기화.

## 2026-11-27 타이틀 영상용 화용도·계교 장면 맵

- `tools/scene_maps/huarong_pass.py`, `assets/graphics/maps/S_huarong_pass.json`, `assets/graphics/index.json`: 화용도 — 북동 절벽과 물러선 남서 절벽 사이 25칸 고개 길, 북서 끝 14×14 평지, 양 끝으로 이어지는 흙길 — 타이틀 영상에서 관우가 길을 막는 컷을 줌 1 원 안에서 판 끝 없이 보이려고.
- `tools/scene_maps/gyeqiao_gully.py`, `assets/graphics/maps/S_gyeqiao_gully.json`, `assets/graphics/index.json`: 계교 골짜기 — 남동 들판(개울·나무다리)에서 막다른 골짜기로, 북동쪽 옆 골짜기로 조운이 들어옴 — 공손찬이 문추에게 쫓기다 조운에게 구해지는 컷.
- `docs/presentation-scene.md` "장면 맵": 두 맵 설명 — 문서 동기화.

## 2026-11-27 타이틀 배경 영상

- `internal/scenes/reel.go`, `internal/gui/title_reel.go`, `internal/gui/view.go`, `internal/gui/scene.go` `sceneCam`: 타이틀에서 장면 컷 묶음을 대사 없이 자동 재생(컷이 끝나면 머물고 어두워진 뒤 다음 컷, 끝나면 처음으로), 메뉴를 피해 카메라를 오른쪽으로 비켜 겨눔, 타이틀을 떠나면 컷을 닫음 — 메뉴만 있던 타이틀에 이야기 흐름을 보여 주려고.
- `internal/gui/game.go` `title`·`titleMenu`: 영상 위에 옅은 어둠과 오른쪽으로 짙어지는 그라데이션, 제목과 메뉴를 오른쪽 세로 줄로(이어하기·시작하기·불러오기 순), 초상 셋을 뺌 — 사용자 요청 배치.
- `tools/title_reel/build.py`, `assets/scenes/title/reel.json`: 황건적 곡식 나눔부터 화용도까지 17컷 — 사용자가 고른 장면들(백문루는 내용 미정이라 뺌).
- `internal/gui/uidemo_titlereel.go`, `internal/gui/title_reel_test.go`: 컷부터 재생하는 데모, 맵·스프라이트·배역·동작 시험 — 컷 확인과 오타 방지.
- `docs/presentation-scene.md` "타이틀 영상", `docs/presentation-ui.md`: 타이틀 배경·메뉴 설명 — 문서 동기화.

## 2026-11-27 하비 남서문·후원 입장·여남 일기토 배치·진도 삭제·양양 좌석·유표 후사 대화

- `assets/scenario/hero/stage16.json`, `docs/fullstory.md`: 개전 사건에서 북서·남동문 개방과 앞 대기, 조조군 돌입 이동 컷신을 없애고 남서문만 열림. 조인 "유비군을 구해라!"·하후연 "우리도 들어가자!"로 컷신 종료, 북서·남동 견제 보병 8기는 남서를 바라봄 — 조조군은 총공세 AI가 열린 문으로 들어가게 하려고.
- `assets/scenes/ch17.json`: 후원 비트 c17-h24에서 관우 [3,5]·장비 [2,5]로 멈춤 — 정자에 너무 가까워 반투명해지던 것을 막으려고.
- `assets/scenario/hero/stage21.json`: 형제 합류 장비 (18,21)·공도 (16,21), 하후연 궁기병(Class horse_archer) (19,12)·기병 (19,11)·(18,12)에서 등장해 공도에게 달려온 뒤 일기토 — 사용자 요청 배치.
- `assets/scenario/hero/stage19.json`: 조운-장합 일기토 Melee에 장합 light_cavalry — 일기토에서 장합이 기병으로 나오게(해석 확인 필요).
- `assets/data/characters_story.json`: 진도 삭제, 관평 궁기병·단궁, 진진 지력 75, 허저 민첩·운 95 — 사용자 결정.
- `assets/scenario/hero/story19.json`, `story20.json`, `story27.json`, `explore20.json`, `explore27_*.json`, `assets/scenes/ch19.json`·`ch20.json`·`ch27.json`·`ascii/c19-mangdang·c20-alarm·c20-reunion.txt`, `internal/core/campaign_content_test.go`, `internal/gui/uidemo_zz_tmp_sortie_deputy.go`, `docs/fullstory.md`, `docs/todo/data.md`, `hero_ver5.md`: 진도의 대사·합류·NPC·장면 배치 제거 — 인물 삭제.
- `assets/graphics/maps/S_council.json`, `S_mansion.json`: dais를 앉은 사람 자리로 옮김(게임 칸 (1,3)·(4,1)) — 앉은 사람이 단 옆 걸상에 등지고 앉던 어긋남 수정.
- `assets/scenes/ch13.json`·`ch14.json`·`ch27v.json`: 서주 홀의 도겸·유비, 유기에 Pose sit — 단 위에 선 채 있던 것.
- `internal/gui/scene_seats_test.go`: 장면·탐험 좌석 규칙 시험(앉은 사람은 좌석 위, 선 사람은 좌석·걸상 위 금지) — 재발 방지.
- `assets/scenario/hero/story22.json`, `assets/scenes/ch22.json`, `docs/fullstory.md`: 유표의 후사 대화를 안 B(아까 관청에서)로 교체, 노드 c22-s214·s215 추가, 시선 비트 정리 — 후사 이야기의 맥락과 이음.

## 2026-11-26 논변 시점과 장수 병종 중복 수정

- `assets/data/traits.json`, `assets/data/characters_story.json`: 논변 선행을 혼란으로 정하고 곽가의 논변을 40레벨로 이동 — 병종 계획에서 혼란을 얻은 시점에 논변이 등장.
- `assets/data/characters.json`, `assets/data/characters_story.json`: 유비 등 8명의 개인 계획에서 병종 학습 특성 중복 제거, 허사·순유·하후연의 고유 특성 구성 조정 — 사용자가 지정한 고유 특성과 병종 중복 금지 반영.
- `internal/content/spawn.go`, `internal/core/engine.go`: NPC 선행 자동 보완 철회 — 계획에 명시된 특성만 지급.
- `internal/content/trait_prerequisite_audit_test.go`, `internal/content/guojia_plan_test.go`, `internal/core/traits_test.go`: 자동 보완 없는 계획 선행 검증과 곽가의 변경된 계획 반영 — 실제 선행 누락을 검출.

## 2026-11-25 밀집사격 병종별 피해 비교

- `request/20261125-dense-volley-class-comparison.md`·`result/20261125/dense-volley-class-comparison/`: 실제 병종 보너스·지형과 피해식으로 공격력·피해 보정 비교 — 방어력에 따른 효과 파악.

## 2026-11-25 밀집사격 보정 방식 검토

- `request/20261125-dense-volley-damage-review.md`·`result/20261125/dense-volley-damage-review/summary.md`: 공격력과 피해 보정 차이 확인 — 밀집사격 수치 비교 근거 마련.

## 2026-11-25 전차대 직선 돌격 스타일 검토

- `request/20261125-chariot-straight-charge-design.md`·`result/20261125/chariot-straight-charge-design/summary.md`: 전차의 평지 직선 돌격과 게임 규칙 검토 — 병종 역할 설계.

## 2026-11-25 병종 계열·등급별 스타일 논의

- `request/20261125-class-style-discussion.md`·`result/20261125/class-style-discussion/summary.md`: 병종 역할 우선 설계와 사용자 제약 기록 — 특성 후보 선정의 기준 마련.

## 2026-11-25 병종 특성 현황과 후보 검토

- `request/20261125-class-trait-candidates.md`·`result/20261125/class-trait-candidates/summary.md`: 부족한 병종의 현재 특성과 기존 특성 후보 검토 — 병종별 추가 선택 지원.

## 2026-11-25 병종 등급별 학습 풀 개수 확인

- `request/20261125-class-trait-counts.md`·`result/20261125/class-trait-counts/summary.md`: 병종별 학습 풀 개수 집계 — 등급별 특성 현황 파악.

## 2026-11-25 새 상품 안내 숫자 제거 요청

- `request/20261125-shop-advert-no-numbers.md`·`result/20261125/shop-advert-no-numbers-request/summary.md`: 새 상품 안내의 가격·효과 숫자 제거와 검증 수정 요청 — 밸런스 변경 시 대사 불일치 방지.

## 2026-11-25 최근 요청 결과 확인

- `request/20261125-recent-work-results.md`·`result/20261125/recent-work-results/summary.md`: 최근 요청 결과와 남은 검증 확인 — 구현 상태 전달.

## 2026-11-25 궁기병 최소 사거리와 근접사격 특성

- assets/data/classes.json: 궁기병·노기병 `MinRange` 1 → 2(최대 3 유지), 두 병종 풀에 근접사격 추가 — 궁병 계열과 같은 기본 최소 사거리
- assets/data/traits.json·internal/content/vocab.go·internal/core/rules.go: 근접사격(`close_shot`, 특성치 800) 추가, `rangedBand`가 원거리 병종의 최소 거리를 1로 낮춤 — 주장·부관 어느 쪽이든 한 번만 적용, 근접 병종엔 효과 없음, 책략 사거리 불변
- internal/core/close_shot_test.go·internal/content/class_pools_test.go·docs/logic-traits.md·docs/logic-combat.md: 회귀 테스트와 문서 갱신 — 설계 `result/20261125/20261125-close-range-archery/design.md`

## 2026-11-25 궁기병 사거리·근접사격 특성 요청

- `request/20261125-close-range-archery.md`·`result/20261125/close-range-archery-request/summary.md`: 궁기병 기본 사거리 조정과 부관 공유가 가능한 근접사격 특성 요청 — 원거리 병종의 인접 공격을 학습으로 제공.

## 2026-11-25 지난 이야기 이름 반영

- internal/gui/(game,windows,chronicle,uidemo_chronicle).go·docs: 사용자에게 보이는 `역사서`를 `지난 이야기`로 바꾸고 창 안내에 "지나온 시점부터 다시 시작"을 넣음 — 저장 디렉터리 `chronicle/`·데이터 형식·코드 식별자는 그대로라 기존 기록 호환.

## 2026-11-25 지난 이야기 이름 확정 요청

- `request/20261125-chronicle-name.md`·`result/20261125/chronicle-name-request/summary.md`: 사용자용 저장 기록의 이름을 지난 이야기로 확정하고 UI 반영 요청 — 기능을 알기 쉽게 표시.

## 2026-11-25 탐험↔장면 전환 연속성 수정

- `result/20261125/20261125-explore-scene-continuity-fix/result.md`: 탐험→장면은 걸어서 자리 잡기, 같은 방 복귀는 암전 생략(seamless), 13·14·23~25장 데이터 수정, 회귀 시험 추가 — 순간이동·불필요한 페이드 제거.

## 2026-11-25 사용자용 역사서: 도달 지점의 실제 저장

- internal/core/engine.go, waypoint.go, types.go: `Engine.Entered`(들어간 노드)·`Engine.Reached(from)`(이번 명령이 닿은 웨이포인트)·`State.Run/Steps`·`ClearLine` 추가 — 장이 가운데로 들어가는 25v장까지 도달을 한 곳에서 판정하려고, 줄 번호는 엔진 상태가 아니라 저장 때만 적는다.
- internal/storage/chronicle.go(새): 줄·지점 파일(체크섬, 쓰기 전용, 부모 줄 공유) — 기존 수동·10칸 순환 저장을 건드리지 않고 지점별 스냅샷을 영구 보존하려고.
- internal/session/chronicle.go(새), session.go: 지점 기록, 되돌아가 새 지점에 닿을 때 새 줄로 갈라짐, `chronicle_load` 요청, 저장에 줄 표시 — 같은 지점을 다른 결과로 다시 지나도 처음 기록이 덮이지 않게. 디버그 `jump`는 기록하지 않는다.
- internal/gui/chronicle.go(새), windows.go, game.go, events.go, uidemo_chronicle.go(새): 역사서 창(진행 탭, 행마다 유비 Lv·저장 날짜, 확인 뒤 불러오기), 시작 화면과 게임 메뉴 진입 — 장면 이동과 어울리되 임의 레벨·플래그 조작 없이 닿은 곳만.
- internal/core/chronicle_test.go, internal/session/chronicle_test.go(새): 모든 웨이포인트 도달 검사, B12 전→제갈현·고순 생존/전사→24장 가상/연의 분기, 줄 갈라짐·보존·재시작·손상·쓰기 실패·일반 저장 격리.
- docs/system-chronicle.md(새), docs/README.md, docs/system-save.md: 지점 시점·줄·UI·B12 분기 답을 문서로 고정. 기능 이전 진행은 소급 복원하지 않는다(지점별 저장이 남아 있지 않음).

## 2026-11-25 사용자용 역사서와 분기 검토 요청

- `request/20261125-campaign-chronicle.md`·`result/20261125/campaign-chronicle-request/summary.md`: 도달 지점별 숨은 저장과 역사서 UI, 서주 구원전 분기 검토 요청 — 플레이 경험을 보존한 재시작 기능 설계.

## 2026-11-25 탐험·시나리오 전환 문제 수정 요청

- `request/20261125-explore-scene-continuity-fix.md`·`result/20261125/explore-scene-continuity-fix-request/summary.md`: 전수 조사에서 확인한 순간이동·불필요한 페이드 수정과 회귀 검증 요청 — 장면 전환의 연속성 보장.

## 2026-11-25 최근 요청·결과 및 테스트 시각 확인

- `request/20261125-recent-requests-summary.md`·`result/20261125/recent-requests-summary/summary.md`: 오늘 대화 요청과 수행 결과·테스트 시각 정리 — 완료 상태와 검증 범위 구분.

## 2026-11-25 2장 노식 진영 전후 콩 판매 확인

- `request/20261125-ch02-bean-shop-check.md`·`result/20261125/ch02-bean-shop-check/summary.md`: 2장 탐험의 주점·상점 재고 확인 — 영천 전 콩 판매 여부 파악.

## 2026-11-25 실내 점원과 탁현 주점 판매 확인

- `request/20261125-shop-indoor-zhuo-check.md`·`result/20261125/shop-indoor-zhuo-check/summary.md`: 실내 거래 직원 유지 여부와 탁현 주점 판매 이력 확인 — 광고 점원 변경과 재고 해석 구분.

## 2026-11-25 현재 요청 진행 상황 확인

- `request/20261125-request-progress-now.md`·`result/20261125/request-progress-now/summary.md`: 대기열과 완료된 새 상품 안내 작업 상태 확인 — 진행 상황 전달.

## 2026-11-25 요청 작업 5분 진행 확인

- `request/20261125-request-progress-every-five-minutes.md`·`result/20261125/request-progress-every-five-minutes/summary.md`: 요청 진행 상황 5분 확인 설정 기록 — 작업 상태 정기 전달.

## 2026-11-25 새 상품 점원을 야외 입구로, 요청 처리에 test 단계와 1분 기록

- internal/content/stock.go, stock_test.go(새): `Data.NewStock(탐험, 상점)` — 앞선 탐험의 어느 상점도 팔지 않은 물건을 이야기 순서(장·노드 순서, 연의/가상 갈래 분리, 1장은 시작 재고)로 계산 — 사람이 손으로 표시하던 `Mark`는 재방문 상점(서주성 14·18장)을 가를 수 없어서.
- internal/content/explore.go, assets/data/shops.json: 상점 `Mark` 삭제, `Notice` 주석에 NewStock 연결 — 손 표시를 계산으로 대체.
- internal/core/explore.go, internal/gui/explore.go: `Engine.ExploreName()` 추가, 안내 판 빨강을 `NewStock`으로 — 새 상품이 처음 나오는 탐험에서만 빨강.
- internal/scenegraph/rules.go, graph_test.go: `shop-notice`를 새 상품 계산 기반으로 다시 씀 — 문 앞(6칸·건물 앞·문이나 길 쪽을 봄) 점원이 새 물건을 말풍선과 말 걸기에서 이름·값·회복량으로 맞게 알리는지, 가게 안이나 이미 판 물건 점원은 없는지 검사.
- internal/core/shop_advert_test.go(새): 실제 이야기를 걸어 야외 점원 찾기 → 말 걸기 → 가게에서 새 물건 구매까지, 서주성 재방문 미안내 — 안내와 판매 일치 회귀 방지.
- assets/scenario/hero/explore03·08·14·19_ye.json: 가게 안쪽 `점원#1`(말 걸어도 말 없음) 삭제, 주점·도구점·대장간 입구 바깥에 점원 추가(Notice·말풍선·물건별 설명), 03 주점 특급주 누락 보완, 19 견습공 설명 보강 — 새 상품 야외 안내(대사 문구는 판본 선택 전 임시 A판).
- tools/request_mcp/requestflow.py, server.py, test_requestflow.py(새): request→process→test→result 이동을 원자적·무덮어쓰기로, process/<name>/progress.md에 1분마다 실제 시각 기록, test/<name>/test-log.md 시험 기록, 필수 시험 전부 통과해야 result로 이동 — 요청 처리 절차 변경.
- ~/.claude/skills/request-watcher/SKILL.md, AGENTS.md: 새 절차 반영(요청 기록 위치 확인) — 스킬·지침과 실제 동작 일치.
- docs/presentation-explore.md, docs/data-item.md: 새 상품 안내 절 추가, Mark 서술 교체 — 문서와 동작 일치.

## 2026-11-25 새 상품 안내와 요청 처리 절차 변경 요청

- `request/20261125-shop-advert-workflow.md`·`result/20261125/shop-advert-workflow-request/summary.md`: 신규 상품 안내 전수 조사·테스트·수정과 요청 처리 진행·테스트 단계 변경 요청 — 상점 안내와 작업 검증 추적.

## 2026-11-25 탐험·시나리오 연속성 조사 결과 확인

- `request/20261125-explore-scene-audit-result-check.md`·`result/20261125/explore-scene-audit-result-check/summary.md`: 조사 보고와 재현·검증 범위 확인 — 결과 전달.

## 2026-11-25 탐험↔시나리오 전환 연속성 전수 조사

- `cmd/_contaudit/main.go`(새, 읽기 전용 임시 도구): 44개 탐험 노드의 장면→탐험·탐험→이벤트·이벤트→탐험 전환 154건을 맵·인물 좌표·방향과 함께 표로 뽑는다 — 순간이동·불필요한 페이드 후보를 데이터에서 찾으려고.
- `internal/gui/explore_continuity_trace_test.go`(새): `SRPG_TRACE_STAGE`를 줄 때만 도는 프레임별 추적(화면 키·장면·페이드·한 프레임에 0.25칸 넘게 움직인 인물) — 실제 게임 흐름에서 자리가 튀는 프레임을 재현하려고. 게임 코드·데이터는 바꾸지 않았다.
- `result/20261125/20261125-explore-scene-continuity-audit/`: 조사 결과·분류표·13장 등 캡처·추적 기록 — 후속 결정 자료.

## 2026-11-25 탐험·시나리오 연속성 조사 상태 확인

- `request/20261125-explore-scene-audit-status.md`·`result/20261125/explore-scene-audit-status/summary.md`: 조사 산출물과 최종 보고서 상태 확인 — 진행 범위 전달.

## 2026-11-25 장면 이동 막별 분류와 앞선 전투 결과 스크롤

- `assets/scenario/hero/scenario.json`: 각 장에 `Act`(1막·2막·2막-연의·2막-가상) 추가 — 장면 이동 목록을 이야기 구조대로 나누려고.
- `internal/content/content.go`·`scenario.go`: `Chapter.Act`, `Waypoint.Act`, `Data.WaypointActs()` — 지점의 막을 데이터에서 읽게.
- `internal/gui/waypoints.go`: 막 탭, 공통 `scroller`(목록·앞선 전투 결과 둘 다 스크롤), 결과 문구 줄바꿈과 `n/22` 표시, 결과 행은 놓을 때 토글 — 결과가 창 밖으로 잘리고 닫기 위로 겹치던 문제.
- `internal/gui/game.go`: 메뉴에서 열 때 `waypointList` 초기화 — 필드 구조 변경에 맞춤.
- `internal/gui/uidemo_waypoints.go`: 두 목록 스크롤과 2막-가상 탭 전환을 데모에 추가 — 캡처 확인용.
- `internal/content/waypoint_acts_test.go`, `internal/gui/waypoints_test.go`: 분류 누락·경계, 막 탭, 결과 마지막까지 스크롤·토글·모두/없음·드래그·썸, 실제 점프 플래그 테스트.
- `docs/waypoint-groups.md`: 설계 기록.
- 결과: `result/20261125/20261125-waypoint-groups/result.md`.

## 2026-11-25 탐험·시나리오 전환 연속성 조사 요청

- `request/20261125-explore-scene-continuity-audit.md`·`result/20261125/explore-scene-continuity-audit-request/summary.md`: 인물 배치 순간이동과 불필요한 페이드 전수 조사·테스트 기준 요청 기록 — 장소 연속성 검증 준비.

## 2026-11-25 장면 이동 분류와 전투 결과 표시 요청

- `request/20261125-waypoint-groups.md`·`result/20261125/waypoint-groups-request/summary.md`: 막별 장면 이동 분류와 잘린 앞선 전투 결과 개선 요청 기록 — 선택 대상 탐색과 결과 표시 개선.

## 2026-11-24 시나리오 규칙 부족분 보강 (양양·유표 병상·제갈량 인사·22~27장 인물)

- `assets/graphics/maps/S_xiangyang.json`: 채씨·괴씨 저택(담장 두 채, 관청·정자·태호석·깃발) 삭제, 그 자리에 민가 8채·우물·매화로 동네를 만듦 — 사용자: 너무 크고 스토리에 필요 없음.
- `explore22_xiangyang`·`explore23_xiangyang`·`explore24`·`explore25_back`·`explore25_visit`·`explore27v_town`: 채씨·괴씨 저택 출구·구역·하인 삭제 — 같은 이유.
- `tools/unit3d/scene_people.py`·`tools/doteditor/tools/civ3d.py`·`units/liuyan_noncombat.yaml`·`sprites/liuyan_noncombat.spr`: 유표(유언 모습)에 도겸과 같은 방식의 `bed` 자세(3D 누운 머리 + 도겸 RETOUCH 재사용) — 위독한 유표가 앉아 있었음.
- `scenes/ch25.json` `c25-start`: 유표 `Pose bed`, 의원·시녀를 곁에, 유비가 걸어 들어옴. `explore25_back` 유표의 저택 안에 누운 유표·시녀·의원 — 같은 이유.
- `story25.json`·`scenes/ch25.json` `c25-road`: 제갈량이 돌아온 유비를 맞는 인사 세 줄(c25-yr-00~00c)과 유비 입장 비트, c25-yr-01의 "군사," 뺌 — 사용자: 인사 없이 들어가는 장면이 어색함. `docs/fullstory.md` 25장 반영.
- `explore22*`~`explore27*`, 앞 장 `explore11·12·13·14·18·19·19_ye·20·20_depart·01·08·09`: 부대원(관우·장비·조운·간옹·미축·손건·제갈량)과 성·마을 사람 배치, 소식 알리는 사람(Notice news:*), 업 대장간 새 쇠 알림, 신야 유비의 거처(S_liu_house) — 시나리오 규칙(whereabouts·population·talk-ratio·news·shop-notice·residence) 부족분 보강. 이야기 근거가 있는 부재만 `Whereabouts`로 기록.
- `scenario.json`: 소식 dongzhuo-dead 11장만, guandu-standoff 18~20장(17장은 아직 역경, 21장은 관도 패전 소식), `SwornBrothers` 추가.
- `internal/scenegraph`: 규칙 hanja·hyung·talk-line·portrait 추가(기준선 testdata), `Env.Portrait`, 같은 이슈 중복 제거. `internal/content` `Campaign.SwornBrothers`.
- 기록: `result/20261124/map-admin/fix-log.md`.

## 2026-11-24 요청 대기열 확인

- `request/20261124-request-queue-check.md`·`result/20261124/request-queue-check/summary.md`: 요청 대기열과 최근 결과 상태 확인 — 파일 이동과 작업 완료 구분.

## 2026-11-24 신야 수공 본편 적용 확인

- `request/20261124-xinye-suigon-code-check.md`·`result/20261124/xinye-suigon-code-check/summary.md`: 본편 수공 이벤트·둑 장면 연결과 관련 테스트 확인 — 적용 범위와 미커밋 상태 전달.

## 2026-11-24 스크롤바 그라데이션 진행 확인

- `request/20261124-scrollbar-gradient-progress.md`·`result/20261124/scrollbar-gradient-progress/summary.md`: 결과 폴더와 프로세스 확인 — 진행 여부의 확인 범위 기록.

## 2026-11-24 도트 스크롤바 그라데이션 상태 확인

- `request/20261124-scrollbar-gradient-status.md`·`result/20261124/scrollbar-gradient-status/summary.md`: 시안 결과 존재 여부 확인 — 현재 상태 전달.

## 2026-11-24 도트 스크롤바 그라데이션 시안 요청

- `request/20261124-scrollbar-gradient.md`·`result/20261124/scrollbar-gradient-request/summary.md`: 도트 스크롤바의 명암 그라데이션과 게임 스크린샷 요청 기록 — 디자인 비교.

## 2026-11-24 출전 카드·도트 스크롤바 상태 확인

- `request/20261124-scroll-sortie-pixel-status.md`·`result/20261124/scroll-sortie-pixel-status/summary.md`: 카드 축소와 시안 결과·미검증 항목 확인 — 상태 전달.

## 2026-11-24 출전 카드 크기 정정과 도트 스크롤바 요청

- `request/20261124-scroll-sortie-pixel.md`·`result/20261124/scroll-sortie-pixel-request/summary.md`: 출전 영역을 넓히지 않는 카드 축소와 창 테두리에 어울리는 도트 시안 요청 — 사용자 의도에 맞춘 수정.

## 2026-11-24 통합 스크롤 작업 완료 상태 확인

- `request/20261124-scroll-execute-final-status.md`·`result/20261124/scroll-execute-final-status/summary.md`: 구현 보고와 시안·테스트 한계 확인 — 완료 범위 전달.

## 2026-11-24 공통 스크롤 영역과 출전 3·5열, 스크롤바 시안 5종

- 목록 화면의 스크롤 영역에서 누름을 탭(놓을 때 실행)과 드래그(스크롤)로 나눠 처리하고, 놓은 뒤 관성을 이어 가게 했다. 설계는 `ver5/docs/scroll-window.md`. 경유지 목록에 스크롤바 썸 드래그를 추가했다.
- 출전 부대 카드를 모바일 3열, PC 5열로 바꿨다(`sortieCols`, `sortieColumns`). 출전 시트 폭을 넓혀 PC 5열이 들어가게 했다.
- 스크롤바 디자인 시안 5종(+현행 참고)을 같은 출전 화면에서 실제 게임 캡처로 비교했다. 비교 페이지와 캡처는 `result/20261124/20261124-scroll-execute/`. 최종 채택은 아직 없다.
- 결과와 한계: `result/20261124/20261124-scroll-execute/result.md`.

## 2026-11-24 통합 스크롤 작업 상태 확인

- `request/20261124-scroll-execute-status.md`·`result/20261124/scroll-execute-status/summary.md`: 통합 요청의 1단계 보고와 미완료 범위 확인 — 진행 상태 전달.

## 2026-11-24 스크롤 작업 실행 재요청

- `request/20261124-scroll-execute.md`·`result/20261124/scroll-execute-request/summary.md`: 기존 변경을 검토하고 스크롤 구현·시안 제작을 실제 진행하도록 재요청 — 미착수 반복 해소.

## 2026-11-24 스크롤 요청 미착수 이유 확인

- `request/20261124-scroll-request-investigation.md`·`result/20261124/scroll-request-investigation/summary.md`: 전달 지시와 처리기 미착수 이유 대조 — 사용자가 승인한 범위 확인.

## 2026-11-24 스크롤 작업 상태 확인

- `request/20261124-scroll-work-status.md`·`result/20261124/scroll-work-status/summary.md`: 공통 스크롤 구현과 디자인 시안의 미착수 상태 확인 — 실제 작업 범위 전달.

## 2026-11-24 기존 변경 커밋 후 스크롤 구현 요청

- `request/20261124-scroll-sortie-checkpoint.md`·`result/20261124/scroll-sortie-checkpoint-request/summary.md`: 기존 변경의 안전한 커밋과 공통 스크롤·출전 배치 구현 재개 요청 — 미커밋 변경을 이유로 중단된 작업 진행.

## 2026-11-24 스크롤바 디자인 시안 요청

- `request/20261124-scrollbar-design.md`·`result/20261124/scrollbar-design-request/summary.md`: 스크롤바 5종 디자인과 게임 화면 캡처 요청 기록 — 사용자 비교와 선택 지원.

## 2026-11-23 공통 스크롤·출전 배치 모두 수행 요청

- `request/20261123-scroll-sortie-implement.md`·`result/20261123/scroll-sortie-resume-request/summary.md`: 두 작업 모두 수행하라는 답과 후속 구현 요청 기록 — 미착수된 작업 재개.

## 2026-11-23 공통 스크롤·출전 배치 진행 상태 확인

- `request/20261123-scroll-sortie-status.md`·`result/20261123/scroll-sortie-status/summary.md`: 처리 결과와 미착수 상태 기록 — 사용자에게 작업 상황 전달.

## 2026-11-23 공통 스크롤과 출전 카드 열 수 요청

- `request/20261123-scroll-sortie-layout.md`·`result/20261123/scroll-sortie-request/`: 공통 스크롤 적용과 모바일 3열·PC 5열 요청, 현재 PC 화면 캡처 — 화면별 카드 배치 확인.

## 2026-11-23 새 세션 요청 처리와 MCP 대기 안내

- `request/20261123-request-mcp-guidance.md`·`result/20261123/request-mcp-guidance/summary.md`: 기존 요청 대기 MCP와 폴더 경로 조사 — 새 세션 실행 방법 안내.

## 2026-11-23 스크롤 시안 처리 경로 확인

- `request/20261123-scroll-request-workflow.md`·`result/20261123/scroll-request-workflow/summary.md`: 시안 작성과 요청 처리 순서 기록 — 요청 등록 방식에 대한 사용자 의도 반영.

## 2026-11-23 공통 스크롤 영역 검토와 시안

- `request/20261123-scroll-window-proposal.md`·`result/20261123/scroll-window-proposal/index.html`·`summary.md`: 출전 부대 드래그 누락 원인과 공통 스크롤 동작 시안 기록 — 통일 방식과 화면 확인.

## 2026-11-23 스크롤 입력 조사와 부분 수정

- `internal/gui/table.go`·`deputy_window.go`·`sortie_unified.go`: 공통 표의 휠 영역 등록과 중복 등록 정리 — 휠이 빠진 표에 입력 연결.
- `internal/gui/battle_log.go`·`game.go`·`battle_log_test.go`: 전투 기록 본문 드래그와 회귀 테스트 추가 — 마우스와 터치로 기록 스크롤.
- `request/20261123-scroll-input-audit.md`·`result/20261123/scroll-input-audit/`: 조사·설계·테스트·캡처와 미완료 작업 기록 — 전체 화면 검증과 후속 작업 추적.

## 2026-11-23 S_bridge 삭제

- `assets/graphics/maps/S_bridge.json` 삭제, `assets/graphics/index.json`에서 등록 한 줄 제거. 장면·코드 참조는 없었다(`grep`). `docs/plan-small-tile-maps.md`·`docs/presentation-scene.md` 표의 행 제거. 옛 결정·이력 문서는 그대로 둠. 공유 다리 타일 `b`는 건드리지 않음. 삭제는 git에서 복구 가능.
- 검증: `go test ./internal/scenemap/` 통과. `internal/gui` 테스트는 다른 작업의 미커밋 `sortie_unified.go` 빌드 오류로 실행하지 못함.
- `request/20261123-s-bridge-removal.md`·`result/20261123/20261123-s-bridge-removal/result.md`

## 2026-11-23 S_bridge 삭제 요청

- `request/20261123-s-bridge-removal.md`·`result/20261123/s-bridge-removal-request/summary.md`: 미사용 장면맵 삭제와 관련 등록 정리 요청 기록 — 사용하지 않는 맵 제거.

## 2026-11-23 S_bridge 사용 장면 확인

- `request/20261123-s-bridge-usage.md`·`result/20261123/s-bridge-usage/summary.md`: S_bridge 참조 현황 기록 — 현재 사용 장면과 남은 등록 구분.

## 2026-11-23 수공 해상도 작업 완료 확인

- `request/20261123-suigong-resolution-final-status.md`·`result/20261123/suigong-resolution-final-status/summary.md`: 해상도 개선 결과와 검증 한계 확인 — 완료 여부 전달.

## 2026-11-23 수공 해상도 작업 상태 확인

- `request/20261123-suigong-resolution-watch.md`·`result/20261123/suigong-resolution-watch/summary.md`: 진행 중 작업의 주기적 상태 확인 요청 기록 — 완료 여부 전달.

## 2026-11-23 수공 해상도 개선 상태 확인

- `request/20261123-suigong-resolution-status.md`·`result/20261123/suigong-resolution-status/summary.md`: 미착수 보고와 실행 중인 굽기 프로세스 확인 — 현재 상태를 구분해 전달.

## 2026-11-23 수공 물·파편 해상도 개선 요청

- `request/20261123-suigong-resolution.md`·`result/20261123/suigong-resolution-request/summary.md`: 물과 둑 파편의 선형 해상도 2배 개선 및 비교 영상 요청 — 거친 표현 완화.

## 2026-11-23 수공 장면 연결 수정 완료 확인

- `request/20261123-suigong-continuity-final-status.md`·`result/20261123/suigong-continuity-final-status/summary.md`: 수정 결과와 검증 한계 확인 — 완료 여부 전달.

## 2026-11-23 수공 장면 연결 수정 상태 확인

- `request/20261123-suigong-continuity-status.md`·`result/20261123/suigong-continuity-status/summary.md`: 작업 중인 캡처와 결과 보고서 상태 확인 — 진행 상황 전달.

## 2026-11-23 수공 장면 연결과 표시 수정 요청

- `request/20261123-suigong-continuity.md`·`result/20261123/suigong-continuity-request/summary.md`: 조홍·둑 지형·바위·그림자 및 전투 전환의 확인과 수정 요청 — 본편 연출의 연속성과 표시 개선.

## 2026-11-23 수공 본편 작업 결과 확인

- `request/20261123-suigong-campaign-final-status.md`·`result/20261123/suigong-campaign-final-status/summary.md`: 결과물과 검증 한계 확인 — 구현 상태 전달.

## 2026-11-23 수공 본편 작업 상태 확인

- `request/20261123-suigong-campaign-status.md`·`result/20261123/suigong-campaign-status/summary.md`: 정정된 요청의 결과 존재 여부 확인 — 작업 상태 전달.

## 2026-11-23 수공 본편 요청 대상 정정

- `request/20261123-suigong-campaign-corrected.md`·`result/20261123/suigong-campaign-clarification/summary.md`: 백하 둑 장면과 동쪽 신야성이 불타는 기존 전투로 요청 대상 정정 — 하비 회상 맵과의 혼동 해소.

## 2026-11-23 수공 본편 적용 결과 확인

- `request/20261123-suigong-campaign-result-review.md`·`result/20261123/suigong-campaign-result-review/summary.md`: 조사에 그친 처리 결과와 질문을 확인 — 미완료 사유와 판단 가능한 선택지 설명.

## 2026-11-23 수공 본편 적용과 장면·전투 재구성 요청

- `request/20261123-suigong-campaign.md`·`result/20261123/suigong-campaign-request/summary.md`: 승인된 수공 적용과 하비 회상 장면맵·신야 전투 재구성 요청 기록 — 본편의 연출과 전투 맥락 연결.

## 2026-11-23 수공 행군·물소리 작업 완료 확인

- `request/20261123-suigong-march-status.md`·`result/20261123/suigong-march-status/summary.md`: 작업 보고서와 영상 확인 — 완료 여부 및 검증 한계 전달.

## 2026-11-23 수공 행군·속도·물소리 수정 요청

- `request/20261123-suigong-march-water-audio.md`·`result/20261123/suigong-march-water-audio-request/summary.md`: 장면 엔진 행군, 붕괴 후 속도 조정과 효과음 파형 분석·재구성 요청 기록 — 움직임과 소리를 새 영상에서 함께 검증.

## 2026-11-23 수공 움직임 수정 완료 확인

- `request/20261123-suigong-motion-status.md`·`result/20261123/suigong-motion-status/summary.md`: 작업 보고서와 영상 존재 확인 — 완료 여부와 검증 한계 전달.

## 2026-11-23 수공 페이드·파편 회전·행군 요청

- `request/20261123-suigong-motion.md`·`result/20261123/suigong-motion-request/summary.md`: 물 정지 원인과 페이드·파편·행군 수정 요청 기록 — 움직임이 자연스러운 새 영상 제작.

## 2026-11-23 수공 수정 완료 대기

- `request/20261123-suigong-watch.md`·`result/20261123/suigong-watch/summary.md`: 수공 수정 작업의 주기적 상태 확인 요청 기록 — 완료 시 결과 전달.

## 2026-11-23 수공 속도와 인물 투명도 수정 요청

- `request/20261123-suigong-speed-opacity.md`·`result/20261123/suigong-speed-opacity-request/summary.md`: 둑과 물의 속도 조절 및 인물 투명도 확인·수정 요청 기록 — 새 영상으로 결과 검증.

## 2026-11-23 수공 시간·효과음 작업 완료 확인

- `request/20261123-suigong-timing-completion-check.md`·`result/20261123/suigong-timing-completion-check/summary.md`: 작업 결과와 영상의 오디오 스트림 확인 — 완료 여부와 남은 한계 전달.

## 2026-11-23 수공 연출 시간·효과음 수정 요청

- `request/20261123-suigong-timing-and-sound.md`·`result/20261123/suigong-timing-request/summary.md`: 연출 순서·시간·효과음 변경과 새 영상 제작 요청 기록 — 후속 작업에 사용자 의도 전달.

## 2026-11-23 수공 영상 속도 확인

- `request/20261123-suigong-speed-check.md`·`result/20261123/suigong-speed-check/summary.md`: 영상 프레임과 연출 시간 계산 확인 — 2배속 여부 설명.

## 2026-11-23 수공 데모 완료 여부 확인

- `request/20261123-suigong-completion-check.md`·`result/20261123/suigong-completion-check/summary.md`: 구현 결과와 영상 존재 여부 확인 기록 — 완료 상태와 한계 전달.

## 2026-11-23 수공 연출 구현 요청 전달

- `request/20261123-suigong-implementation.md`·`result/20261123/suigong-implementation-request/summary.md`: 기존 코드에 기반한 실제 수정과 새 영상 제작을 요청 — 문서 정리에 그쳤던 이전 요청을 바로잡음.

## 2026-11-23 수공 데모 코드 경로 확인

- `request/20261123-suigong-code-paths.md`·`result/20261123/suigong-code-paths/summary.md`: 기존 데모의 코드와 에셋 경로 기록 — 후속 수정 위치 확인.

## 2026-11-23 수공 수정 요청 진행 상태 확인

- `result/20261123/suigong-status-check/summary.md`·`request/20261123-suigong-status-check.md`: 처리 결과와 상태 조회 요청 기록 — 실제 구현 여부 확인.

## 2026-11-23 수공 연출 수정 요청 정리

- `request/20261123-suigong-revision.md`·`result/20261123/suigong-revision-request/summary.md`: 기존 데모 경로와 수정 요구를 기록 — 후속 작업에 필요한 맥락 보존.

## 2026-11-23 수행 결과 목록 확인

- `request/20261123-result-inventory.md`·`result/20261123/result-inventory/summary.md`: 결과 목록 조회 요청과 확인 내용 기록 — 완료 항목과 남은 작업을 구분.

## 2026-11-23 요청 기록 파일 복구

- `request/20261123-request-recording.md`: 사라진 요청 기록 복원 — 이전 답변의 경로를 다시 사용할 수 있게 함.
- `request/20261123-request-link-repair.md`·`result/20261123/request-link-repair/summary.md`: 파일 열기 오류와 확인 결과 기록 — 복구 내역 추적.

## 2026-11-23 요청과 수행 결과 기록

- `AGENTS.md`: 요청별 Markdown 기록과 결과 조회 규칙 추가 — 이후 요청과 수행 내역을 연결해 확인.
- `request/20261123-request-recording.md`·`result/20261123/request-recording/summary.md`: 이번 요청과 수행 내용 기록 — 요청과 결과를 추적.

## 2026-11-23 연의 장판파와 적벽

- `plan/changban-redcliff.md`: 장판교 방어·강하와 번구의 왕복·적벽 화공·전후 군령 장면 계획 — 두 전투의 역할과 연의 경로를 일치시킴.
- `stage26.json`·`stage26gen.py`·`story26.json`·`ch26.json`: 조운의 돌파, 체력 약 3분의 2인 잔류 보병, 장비의 교두보 고정, 하후은 일기토와 하후돈 상대 후 두 장수 철수 — 장판교 방어를 실제 승리 과정에 연결.
- `stage27r.json`·`map_redcliff.json`·`map_redcliff.txt`·`southern_battles.py`: 적벽 수로와 장윤 수군, 황개 화공과 오군 진격, 조조 본대 퇴로 배치 — 유비군의 육상 지원과 조조 철수를 한 판에 구현.
- `story27.json`·`ch27.json`·`explore27_changban.json`·`explore27_ferry.json`·`explore27_redcliff.json`·`explore27_jiangxia.json`: 부하와 재회, 번구 회의, 강하 정비와 세 장수의 복병 출발, 유기 부상과 관우의 군령 위반 보고 — 이동에서 정황을 듣고 전투 전후의 사건을 당사자에게서 확인.
- `stage27.json`·`map27.json`·`stage27gen.py`·`stage27.txt`·`explore27_retreat.json`: 독립 화용도 전투와 그 귀환 탐험 제거 — 복병 결과는 강하 관청에서 보고.
- `content.go`·`battle_events.go`(content/core)·`api.go`·`formation.go`·`deployment.go`·`cmd/_balance/main.go`·`types.go`·`rules.go`·`combat.go`·`engine.go`·`play.go`(CLI)·`cutscene.go`: 출전 제외, 지정 승리 조건, 강제 이동 고정, 장판교의 피격·흙먼지 재생 — 장판파의 전투 조건과 연출을 진행과 저장에서 유지.
- `scenes.go`·`transition.go`·`explore.go`(GUI): 같은 맵에서도 새 장면으로 암전할 수 있게 함 — 강하 관청의 정비 확인 뒤 제갈량 귀환을 새로 연출.
- `hud.go`·`ui_content_validation.go`·`windows.go`: 출전하지 않은 군주의 퇴각 조건을 표시에서 제외 — 장판파 목표와 패배 표시를 실제 규칙에 맞춤.
- `uidemo_zz_tmp_changban.go`: 장판교 결말과 적벽 개막 데모 추가 — 실제 전투 화면을 재생하고 위치와 연출을 확인.
- `20261123-changban-redcliff.md`·`result/20261123/20261123-changban-redcliff/summary.md`: 요청과 결과 기록 및 게임 캡처 저장 — 구현·검증 범위 확인.
- `zhugeliang_noncombat.yaml`·`zhugeliang_noncombat.spr`·`zhugeliang_noncombat.png`: 제갈량 무릎 꿇는 자세와 검증 이미지 추가 — 강하 관청에서 유비와 마주 절하는 장면을 표현.
- `explore22_xiangyang.json`·`explore23.json`·`explore23_xiangyang.json`·`explore23b.json`·`explore24.json`·`explore24_return.json`·`explore25_back.json`·`explore25_report.json`·`explore25_visit.json`·`explore27v_town.json`·`explore27v_travel.json`: 대화·상점·이벤트가 없는 배치를 엑스트라로 표시 — 기존 마을 탐험의 콘텐츠 로딩 오류 해소.
- `campaign_content_test.go`·`gear_tier_test.go`·`changban_content_test.go`·`redcliff_content_test.go`·`core_test.go`: 연의 전투 순서, 장판교 고정과 승리, 적벽 화공과 철수, 저장 스테이지 재연결 검증 — 시나리오 연결과 새 전투 조건의 회귀 방지.
- `fullstory.md`·`data-speech-style.md`: 두 전투의 흐름, 강하의 군령 장면과 화법 예시 갱신 — 게임 데이터와 이야기 문서의 일치.

## 2026-11-22 출전 부관 선택과 교체

- `internal/gui/sortie_unified.go`: 기존 병종 대기 애니메이션을 복원하고 전환을 0.1초로 조정, 빈 부관 칸에 선택 창 연결 — 출전 준비에서 배정할 부대를 바로 선택.
- `internal/core/formation.go`·`internal/core/deployment_test.go`: 두 부대의 부관 배정을 한 번에 검증하고 갱신 — 기존 부관을 맞교환하거나 자리가 비었으면 한쪽만 이동.
- `internal/gui/deputy_window.go`·`internal/gui/officer_cards.go`·`internal/gui/table.go`: 임명·해임·교체를 선택 대상에 따라 한 버튼으로 표시하고 현재 부관 행을 고정 — 휠로 나머지 후보를 탐색.
- `internal/gui/sortie_deputy_test.go`·`internal/gui/uidemo_zz_tmp_story_farewell.go`: 현재 부관 고정과 전환 시간을 검증하고 새 버튼 이름 적용 — 출전 준비와 장수 관리에서 동작 확인.
- `reports/sortie-portraits/deputy-picker-design.md`·`reports/sortie-portraits/deputy-exchange/`: 배정 규칙과 실제 게임 캡처 기록 — 빈 칸에서 임명 창을 열고 두 부대의 부관을 바꾸는 흐름 확인.

## 2026-11-22 출전 초상 선택 표시 조정

- `internal/gui/sortie_unified.go`·`internal/gui/party.go`: 겹침과 초상 밝기에는 같은 0.2초 전환을 쓰고 노란 테두리는 현재 선택을 즉시 표시 — 클릭 응답과 초상 전환을 구분.
- `internal/gui/sortie_deputy_test.go`: 전환 시간과 진행 중 방향 전환을 검증 — 선택이나 마우스 위치가 빠르게 바뀌어도 밝기와 겹침이 이어지도록 확인.
- `reports/sortie-portraits/fast-transition/transition.mp4`: 클릭 직후 테두리 이동과 주장·부관 초상 밝기 변화를 게임 화면으로 캡처 — 선택 표시 확인.

## 2026-11-22 출전 준비 초상 겹침

- `internal/gui/sortie_unified.go`: 주장 이름을 외곽선과 함께 하단 중앙에 표시하고 필수를 좌상단으로 이동 — 초상 위의 검은 띠를 제거.
- `internal/gui/party.go`·`internal/gui/sortie_unified.go`·`internal/gui/sortie_deputy_test.go`: 부관별 전환 상태를 UI 시간으로 계산해 겹친 부분만 0.5초 동안 합성하고 클릭과 전환을 검증 — 가리거나 선택하면 부관이 앞으로 보이고 해제하면 주장으로 복귀.

## 2026-11-22 조창·오의·마속 전신 시안 재제작

- `reports/officer-illustrations-2026-11-22.html`: 조창·오의·마속을 새 프롬프트로 다시 그린 시안으로 교체 — 복식 색을 재질·갑주·배경에 처음부터 어우러지게 구성.

## 2026-11-22 조창·오의·마속 일러스트 색 조정

- `reports/officer-illustrations-2026-11-22.html`: 조창의 눈매와 청색 옷·망토, 오의의 녹색 천, 마속의 밝은 연녹색 도포를 반영 — 장수별 표정과 색감 구분.

## 2026-11-22 조창 기마 구도 수정

- `reports/officer-illustrations-2026-11-22.html`: 조창이 왼쪽 뒤에서 오른쪽 앞으로 말을 타고 다가오는 시안으로 교체 — 정면에 가까운 구도에서 고개를 들고 진행 방향을 바라보도록 조정.
- `reports/sortie-portraits/fade/transition.mp4`: 마우스 진입, 클릭 후 유지, 선택 해제 후 복귀를 게임 화면으로 캡처 — 겹친 영역의 전환 확인.

## 2026-11-22 주장 초상 확대

- `internal/gui/sortie_unified.go`: 주장 칸을 (1,1)~(9,9)로 확대 — 출전 준비에서 주장 얼굴을 더 크게 표시.
- `reports/sortie-portraits/larger-lead/frame-0002.png`: 주장 초상을 확대한 출전 준비 화면 캡처 — 부관과 함께 표시될 때의 크기 확인.

## 2026-11-22 주장·부관 초상 배치 조정

- `internal/gui/sortie_unified.go`: 주장 칸을 초상 크기로 줄이고 이름과 필수 표시를 위에 배치, 부관 칸을 우하단으로 옮기고 하단 중앙에 이름 추가 — 두 초상의 겹침을 줄이고 이름을 바로 확인.
- `reports/sortie-portraits/revised/frame-0002.png`: 변경한 출전 준비 화면 캡처 — 주장과 부관의 초상 및 이름 배치 확인.

## 2026-11-22 조창·방덕·오의 일러스트 시안 재조정

- `reports/officer-illustrations-2026-11-22.html`: 조창의 기마 걸음, 방덕의 투구·수염·다리 갑주, 오의의 표정을 수정 — 자연스러운 움직임과 절제된 인상을 반영.

## 2026-11-22 출전 부대 초상

- `internal/gui/sortie_unified.go`: 주장 초상을 슬롯 중앙에 배치하고 우하단에 빈 부관 칸 또는 부관 초상을 표시 — 출전 부대의 주장과 부관을 바로 확인하고 선택.
- `internal/gui/table.go`·`internal/gui/sortie_deputy_test.go`: 선택된 부관 행이 보이도록 목록을 스크롤하고 실제 클릭을 검증 — 목록 아래에 있는 부관도 바로 확인.
- `reports/sortie-portraits/index.html`: 변경 전후와 부관 클릭 전후의 게임 캡처를 비교 — 슬롯 배치와 선택 동작 확인.

## 2026-11-22 장수 일러스트 자세 수정

- `reports/officer-illustrations-2026-11-22.html`: 마속·마초·방덕·조창·오의·가후·조비·이엄·하후상의 검토 시안을 교체하고 데스크톱 갤러리를 3열로 조정 — 서로 다른 시선·자세·복장과 기마 구도를 비교하기 쉽게 구성.

## 2026-11-22 장수 전신 일러스트 검토

- `reports/officer-illustrations-2026-11-22.html`: 방통·마속·마초·방덕·조창·오의·가후·조비·이엄·하후상의 수묵 담채 전신 시안을 비교하고 확대할 수 있게 구성 — 게임 적용 전 외형과 병종 표현 검토.

## 2026-11-22 양양 진영 이름과 엔진 데이터 분리

- `assets/scenario/hero/stage27v.json`·`tools/mapgen/layouts/hero/stage27vgen.py`: 영채를 지키는 유비군의 턴 이름 등록 — 보조군 턴에 이름을 표시하고 재생성 시 보존.
- `assets/scenario/hero/scenario.json`·`internal/content/content.go`·`internal/core/growth.go`: 첫 합류 레벨에 난이도 보정을 생략할 장수를 시나리오에 명시 — 관우·장비의 초기 레벨을 유지하며 엔진 내 장수 키를 제거.
- `internal/gui/uidemo_zz_tmp_equipment_advice.go`·`internal/gui/uidemo_zz_tmp_sortie_deputy.go`·`internal/gui/uidemo_zz_tmp_story_farewell.go`: 특정 장면을 재현하는 데모를 콘텐츠 검증용 파일 규칙에 맞춰 이동 — 기존 데모 이름과 재생 절차 유지.

## 2026-11-22 마속·방덕·오의·이엄 병종 조정

- `assets/data/characters_story.json`: 마속을 종횡가로 바꾸고 백출·박학 부여, 방덕을 궁기병으로 바꾸고 기사를 십자사격으로 교체, 오의를 발석거로 이엄을 전차대로 변경 — 장수별 역할을 구분하고 병종의 무기 규격에 맞춰 장비를 조정.
- `docs/officer-trait-reform-final.md`: 네 장수의 병종과 특성 표를 갱신 — 등록 데이터와 일치.

## 2026-11-22 장수 능력치와 책략·특성 개편 일괄 적용

- `assets/data/characters.json`·`assets/data/characters_story.json`: 여몽·육손·감녕·장료 등의 특성, 신규 장수와 능력치, 병종 학습 중복 교체 적용 — 장수 역할과 고유 특성 배정.
- `assets/data/classes.json`·`assets/data/traits.json`·`assets/data/skills.json`·`assets/data/equipment.json`: 세객·책사·군사·연노병, 혼란·약화, 신규 특성·감군·분기 및 삼략 명상 적용 — 확정된 병종과 책략 변경 반영.
- `assets/scenario/hero/story27v.json`: 양양 공방전 이후 방통 합류 연결 — 가상 경로 참여 시점 반영.
- `internal/content/content.go`·`internal/content/vocab.go`·`internal/content/validate.go`·`internal/core/api.go`·`internal/core/battle_events.go`·`internal/core/combat.go`·`internal/core/engine.go`·`internal/core/rules.go`·`internal/core/types.go`: 피해·약화·이동·회복·지형과 소유자 및 해금 처리 — 책략 적용과 저장 호환.
- `internal/ai/ai.go`: 해제 후 공격 가능성을 기준으로 혼란 치료 가치를 계산 — 혼란의 명중률 0%가 치료 우선순위를 가리지 않도록 보완.
- `internal/cli/cli.go`·`internal/cli/play.go`·`internal/gui/command.go`·`internal/gui/events.go`·`internal/gui/uidemo_terrain_spell.go`: 지형 책략의 좌표 선택과 새 상태 표시, 화면 데모 — 빈 칸 지정과 실제 적용 확인.
- `internal/content/class_pools_test.go`·`internal/content/spell_roots_test.go`·`internal/core/campaign_content_test.go`·`internal/core/traits_test.go`: 새 학습 계통과 이적의 병종, 명중·중복·지형 효과 검증 — 배치와 실행 규칙의 회귀 확인.
- `docs/officer-trait-reform-final.md`·`docs/officer-trait-reform-pending.md` 및 각 HTML: 실제 적용과 후속 장에 남은 연결 정리 — 문서와 게임 상태 일치.

## 2026-11-22 방통의 연환·화공·이동속도 저하와 곽가의 논변

- `assets/data/characters.json`·`assets/data/characters_story.json`: 방통을 군사로 등록하고 연환·화공·이동속도 저하를 지정, 곽가를 종횡가 계통으로 옮겨 논변 배정, 제갈량의 허실 회수 — 각 장수의 책략 역할 구분.
- `assets/data/traits.json`·`internal/content/vocab.go`·`internal/core/combat.go`: 화계 치명타, 공격 책략 피해 시 이동력 −2, 논변의 혼란 확정과 허실의 공격 책략 확정을 적용 — 연환의 추가 대상과 면역 판정도 반영.
- `internal/core/traits_test.go`: 두 확정 명중의 범위, 연환을 통한 이동력 저하 및 병종 학습 중복 검증 — 전투 규칙 확인.
- `docs/officer-trait-reform-final.md`·`docs/officer-trait-reform-pending.md` 및 각 HTML: 완료한 배치와 남은 합류·병종 개편 갱신 — 게임 데이터와 문서 일치.

## 2026-11-22 감녕·방통의 역할과 논변·허실 정리

- `docs/officer-trait-reform-final.md`·`docs/officer-trait-reform-pending.md` 및 각 HTML: 감녕 배치 후보를 장수별 본표로 이동하고 방통의 연환 역할과 논변·허실의 명중 범위를 갱신 — 인물 역할과 특성 배정 기준 명확화.

## 2026-11-22 여몽의 심공과 곽가의 병종 특성 정정

- `docs/officer-trait-reform-final.md`·`docs/officer-trait-reform-pending.md` 및 각 HTML: 여몽을 심공 50% 흡수 중심으로 수정하고 곽가의 민첩·사기 저하와 약점공략을 병종에만 배정 — 재배치 제안과 개인 슬롯 중복 정리.

## 2026-11-22 미적용 개편안과 채택 후보 정리

- `docs/officer-trait-reform-pending.md`·`docs/officer-trait-reform-pending.html`: 이미 적용한 변경을 제외하고 최신 채택안·추천·보류 및 장수 생성·중복 교체 후보 정리 — 다음 적용 범위 결정.

## 2026-11-22 장합·장요 초상 교체

- `tools/illustrations/portraits/sheets/zhanghe-zhangliao-approved.png`·`tools/illustrations/portraits/sheets/prompts.md`: 확정한 수묵 담채 시트와 편집 지시를 보관 — 원본과 제작 경위 추적.
- `tools/illustrations/portraits/zhanghe.png`·`tools/illustrations/portraits/zhangliao.png`: 시트에서 두 장수의 정사각형 초상을 분리 — 장합의 풍성한 수염과 빈손, 장요의 선택된 자세를 반영.
- `assets/graphics/portraits/zhanghe.png`·`assets/graphics/portraits/zhangliao.png`: 두 초상을 256×256으로 축소해 기존 초상 키에 적용 — 대화창과 일기토에 새 초상 표시.

## 2026-11-22 태사자·한당·장합의 사격 배치 적용

- `assets/data/characters.json`·`assets/data/characters_story.json`: 장합이 궁기병과 활을 사용하고 금강 대신 십자사격을 익히며, 한당의 저격을 십자사격으로 교체하고 태사자에게 난사를 추가 — 후반과 초기 궁수의 역할 구분.
- `assets/data/skills.json`·`assets/data/traits.json`: 병법치 32를 쓰는 선택형 십자사격 등록 — 중심 피해 100%, 상하좌우 피해 50%.
- `internal/content/content.go`·`internal/content/validate.go`·`internal/core/combat.go`: 물리 십자 병법의 중심·주변 비율 모델링과 공격 범위 계산 — 미리보기와 실제 피해의 범위를 일치시킴.
- `internal/core/combat_followup_test.go`: 장수별 해금과 미리보기·비용·타격을 검증 — 사격의 실제 동작 확인.
- `idea.md`·`docs/officer-trait-reform-final.md`·`docs/officer-trait-reform-final.html`: 사격 배치를 반영 완료로 갱신 — 문서와 게임 일치.

## 2026-11-22 태사자·한당·장합의 사격 배치 조정

- `idea.md`·`docs/officer-trait-reform-final.md`·`docs/officer-trait-reform-final.html`: 태사자 난사와 한당 십자사격을 채택하고 장합 궁기병·십자사격 검토안을 추가 — 황충 난사를 유지하며 사격 무예 배분 갱신.

## 2026-11-22 장수 능력치·특성 개편 최종안 문서

- `docs/officer-trait-reform-final.md`·`docs/officer-trait-reform-final.html`: 채택 사항, 게임 반영 항목과 미정 후보를 최신 기준으로 정리하고 원본에서 HTML 생성 — 검토와 구현의 기준을 한 문서로 맞춤.

## 2026-11-22 화계 소모량 확정과 후반 장수 특성 검토

- `assets/data/skills.json`: 화룡 48→40, 폭염 54→48 병법치 적용 — 사용자 지정 비용 반영.
- `idea.md`·`docs/officer-trait-reform-preview.html`: 업화 비용과 새 효율, 가후 집요 채택, 주유 주변 정신력 강화 및 황충 십자사격 후보 정리 — 확정 수치와 역할 제안 확인.

## 2026-11-22 양양 진채 함락에 따른 조조군 강화

- `stage27vgen.py`·`stage27v.json`: 진채 누적 함락 수에 따라 조조군의 사기·민첩·방어·공격·정신에 단계별 20% 보정. 네 곳 함락 뒤에도 서문과 주유를 지키며 계속 싸울 수 있도록 패배 조건 수정 — 함락 순서와 관계없이 압박이 강해짐.
- `xiangyang_content_test.go`·`plan-jingzhou-battles.md`: 서쪽과 남쪽에서 먼저 함락되는 경우, 조조군에만 적용되는 보정과 마지막 진채 이후의 진행을 검증 — 단계와 대상 확인.

## 2026-11-22 범위 책략 효율 재검토와 능력치 보정 변경

- `internal/core/rules.go`·`internal/content/vocab.go`·`assets/data/traits.json`: 문무겸비와 수호를 장비가 반영된 능력치 비교로 변경 — 장비를 바꾸면 낮은 쪽 보정도 달라지도록 적용.
- `internal/core/guard_traits_test.go`: 장비 반영, 일시 약화 적용 순서와 두 특성의 정신력 보정 검증 — 보정 중첩 및 기존 수호 비용 할인 회귀 검출.
- `idea.md`·`docs/officer-trait-reform-preview.html`: 범위 책략 효율, 혼란·대혼란의 독립 시전, 장수와 연노병 배치 기록 — 새 비교와 구현 범위 확인.

## 2026-11-22 강릉·양양 진채 및 양양 수문과 신야 침수 조정

- `jingzhou_battles.py`·`map25.txt`·`map26v.txt`·`map27v.txt`·`maps/{map25,map26v,map27v}.json`: 강릉과 양양의 숲을 경계 안쪽 군락으로 배치하고, 진채의 민가를 없애고 울타리를 연결함. 신야의 침수 가장자리를 비정형으로 변경 — 반복 무늬를 줄이고 지형과 진채의 용도를 드러냄.
- `stage27vgen.py`·`stage27v.json`·`fullstory.md`: 양양성 내부를 6×6으로 줄이고 북동 수문만 개방. 조인과 성내 수비 네 부대, 진채별 보·궁병, 장판파의 조조군 장수 22명 배치 — 주유·유기의 선단이 채모 수군을 격파하고 관청을 점령하는 순서로 진행.
- `plan-jingzhou-battles.md`·`reports/jingzhou-battles/index.html`: 세 전투의 실행 화면과 점검 기록 갱신 — 숲, 울타리, 수문, 침수 지형 비교.

## 2026-11-22 병종 계통과 공격 책략의 약화 개편 검토

- `docs/officer-trait-reform-preview.html`: 세객·종횡가, 책사·군사, 궁수·연노병 검토안과 장수 배치, 현행 피해 계수·약화 책략 대조 추가 — 배치 중복과 효과 변경을 함께 검토.
- `idea.md`: 최신 검토안 링크와 이전 논의 기준 추가 — 서로 다른 시점의 배치 혼동 방지.

## 2026-11-22 신야·강릉·양양 전투맵과 장판파 증원

- `jingzhou_battles.py`·`stage25gen.py`·`map25.txt`·`map26v.txt`·`map27v.txt`·`maps/{map25,map26v,map27v}.json`: 불타는 신야성과 범람한 백하, 강릉성 밖 진채와 나루, 한수에 면한 양양성 제작 — 화공 추격, 수비, 공성이 각 지형에서 다른 방식으로 진행됨.
- `stage25.json`·`stage26v.json`·`stage27v.json`·`fullstory.md`: 새 지형에 출전과 등장 방향, 신야 퇴각로와 양양 수문 동선을 반영 — 기존 목표와 후속 이야기를 연결.
- `southern_battles.py`·`map_changban.txt`·`map_changban.json`·`stage26gen.py`·`stage26.json`: 여울을 깊은 강으로 바꾸고 연의 장판파 출전을 장비·조운과 추가 두 명으로 조정 — 조운이 장판교를 건너 진영에 합류하는 전투.
- `stage25vgen.py`·`stage25v.json`·`characters_story.json`·`changban_content_test.go`: 가상 장판파에 20·20·40기와 지정 장수·병종을 배치하고, 피란민과 유비가 철수하면 다리를 끊도록 변경 — 대군을 상대로 피란 행렬을 지키는 전투. 증원 순번과 철수 판정을 시험함.
- `field_floors.go`: 외곽 음수 좌표에서도 여울 바닥 그림의 번호를 0~7로 선택 — 강릉 지형을 읽을 때 렌더러가 멈추는 오류 해결.
- `plan-jingzhou-battles.md`·`reports/jingzhou-battles/index.html`: 전장 설계와 실행 화면 기록 — 세 전장과 장판파 두 경로 확인.

## 2026-11-22 연환 전용화와 지략가·궁수 특성 검토

- `idea.md`: 방통에게 연환을 전용 배정하고 주유의 연환을 문무겸비로 교체, 순유의 연환을 회수 — 개인 특성 구분.
- `docs/officer-trait-reform-preview.html`: 지략가와 궁수의 역할별 배치, 불씨 연계와 사격 효과 후보 추가 — 반복되는 치명타·사거리·명중 조합 대체 검토.

## 2026-11-22 장료 특성 확정과 병종 학습 중복 검증

- `idea.md`: 장료의 확정 배치를 일당백·연전·돌파·신속·료래로 수정 — 금강이 남아 있던 이전 제안 정정.
- `docs/officer-trait-reform-preview.html`: 현행·개편안 중복과 대체 후보, 유사 효과 비교, 괄목상대 개편안, 장수별 추가·삭제 목록 정리 — 검증 근거와 비교 편의 개선.

## 2026-11-22 장판교·적벽·화용도 전투맵 개편

- `maps/{map_changban,map_redcliff,map27}.json`·`tools/mapgen/layouts/hero/{southern_battles.py,map_changban.txt,map_redcliff.txt,map27.txt}`: 목교와 여울, 오림 앞 수로, 늪지 둑과 산목의 새 지형 제작 — 세 전장의 지형을 구분하고 장면과 방향을 맞춤.
- `stage25v.json`·`stage26.json`·`stage27.json`·`tools/mapgen/layouts/hero/{stage26gen,stage27gen}.py`: 조운과 피란민의 도강, 장비의 복병과 조조의 퇴로를 새 지형에 배치 — 기존 목표와 전투 이벤트를 새 좌표에 연결.
- `stage27r.json`·`story27.json`·`ch27.json`·`c27-chibi.txt`·`campaign_content_test.go`: 오림 상륙이 목표인 적벽 수전을 추가하고 기존 유기의 추격 대사를 수전으로 이동 — 오림에서 화용도로 이어지는 진행을 플레이로 연결.
- `S_changban.json`·`S_changban_broken.json`·`assets/graphics/index.json`·`southern_routes.py`·`ch25v.json`·`{c25v-camp,c26-camp,c27-detour}.txt`: 장면의 목교 폭과 대체 경로의 파괴 상태를 조정 — 전투 뒤에도 건넌 방향과 다리 상태가 이어짐.
- `uidemo_battleview.go`·`docs/plan-southern-battles.md`·`reports/southern-battles/index.html`: 전장 전체와 끊어진 장판교를 실제 게임에서 캡처 — 이동 경로와 시작 배치 확인.

## 2026-11-22 장수 능력치·특성 개편 미리보기

- `docs/officer-trait-reform-preview.html`: 개편안과 현행 장수·병종·특성·전투 코드 비교 — 적용 후 전투 변화와 구현이 필요한 부분 검토. 장료의 금강은 제안 배치로 명시.

## 2026-11-22 장판교·한진·강하·적벽·화용도 장면맵과 여남성 바깥 지면

- `tools/scene_maps/southern_routes.py`·`assets/graphics/index.json`·`S_changban.json`·`S_hanjin_ferry.json`·`S_jiangxia_harbor.json`·`S_chibi_fleet.json`·`S_huarong_marsh.json`: 장판교 목교와 피란민 야영지, 한진 나루, 강하 부두, 적벽 선단과 화용도 둑길을 제작 — 장소와 사건이 화면에서 구별됨.
- `tools/scene_maps/runan.py`·`S_runan.json`: 여남성 북동쪽 지면과 성문 앞 흙길을 연장 — 말을 탄 삼형제 뒤로 성 밖 길이 이어짐.
- `ch25v.json`·`ch26.json`·`ch27.json`·`explore27_changban.json`·`explore27_ferry.json`·`explore27_redcliff.json`·`explore27_retreat.json`: 새 지형에 배역, 카메라, 이동과 출구를 연결 — 장판교의 두 경로와 강하행·번구행·화용도 귀환 조작을 이어감.
- `assets/scenes/ascii/c21-arrival.txt`·`c21-gate.txt`·`c25v-camp.txt`·`c26-camp.txt`·`c27-detour.txt`·`c27-arrive.txt`·`c27-chibi.txt`: 새 지면과 자리 배치를 도면에 반영 — 장면맵과 연출 좌표 확인.
- `docs/plan-southern-scene-maps.md`·`reports/southern-scenes/index.html`: 장소별 설계와 실제 게임 캡처 기록 — 화면과 이동 의도 확인.

## 2026-11-22 신야 관청에서 제갈량의 보고와 송충의 등장

- `explore25_report.json`·`story25.json`: 신야성에 들어와 관청까지 걷고 안에서 기다리던 제갈량에게 말을 건다 — 문병 뒤 귀환의 동선과 보고 장소 연결.
- `ch25.json`·`assets/scenes/ascii/c25-road.txt`: 제갈량의 답 직후 장비가 송충을 관청 문으로 데려오는 배치와 걸음 수정 — 대화가 한 장소에서 이어짐.
- `docs/plan-story-travel.md`·`reports/story-travel/index.html`: 신야 관청 동선과 수정 후 캡처 갱신 — 실행 화면과 비교 자료 일치.

## 2026-11-22 단복 초상 체형 보강

- `tools/illustrations/portraits/xushu.png`·`ver5/assets/graphics/portraits/xushu.png`·`fullbody-prompts-2026-11-19.md`: 왼쪽을 보는 단복의 어깨와 팔, 몸통을 적당히 보강 — 마른 인상을 줄이고 대사창의 팔짱 자세 유지.

## 2026-11-22 단복 초상의 시선 방향

- `tools/illustrations/portraits/{fullbody/xushu.png,xushu.png,fullbody-prompts-2026-11-19.md}`·`ver5/assets/graphics/portraits/xushu.png`: 전신과 상체 초상을 좌우 반전하고 자르기 좌표 갱신 — 단복·서서가 왼쪽을 바라보도록 조정.

## 2026-11-22 이야기 장면의 단색 배경과 단복 초상

- `internal/gui/scene.go`·`field.go`·`field_night.go`·`uidemo_scenespots.go`: 장면 뒤에 갈색을 한 번 깔고 시간대의 어둠을 맵 픽셀에 합성 — 장면 캔버스 경계에서 배경색이 달라지는 현상 제거.
- `internal/gui/assets.go`·`internal/scenes/scenes.go`·`assets/graphics/index.json`·`assets/scenes/ch02.json`·`ch03.json`·`ch05.json`·`ch06.json`·`ch07.json`·`ch15.json`·`ch16.json`·`ch18.json`·`ch21.json`·`ch25.json`: 원경 필드와 런타임 등록 제거 — 장면의 원경을 단색 배경으로 통일.
- `tools/scene_maps/{backdrops,ch14_15_scenes,ch21_scenes,scene_format}.py`·`docs/presentation-scene.md`·`docs/scene-composition.html`: 장면 작성 도구와 문서를 단색 배경 규칙에 맞춤 — 기존 원경 그림은 참고용으로 보관.
- `tools/illustrations/portraits/fullbody/xushu.png`·`portraits/xushu.png`·`candidates/xushu-2026-11-19-fullbody.png`·`fullbody-prompts-2026-11-19.md`·`ver5/assets/graphics/portraits/xushu.png`: 기둥에 기대 팔짱을 낀 단복으로 전신 및 게임 초상 교체, 이전 전신과 제작 지시 보관 — 이적과 자세·차림을 구분하고 서서가 본명을 밝힐 때 같은 초상 유지.

## 2026-11-22 장면과 전투맵의 배경 구성

- `docs/scene-composition.html`: 원경 전환이 가능한 실제 장면 캡처와 전투맵 외곽을 한 페이지에 정리 — 타일 밖의 색이 어디서 생기는지 비교.
- `docs/scene-composition.html`: 장면 예시의 원경을 제거하고 타일 밖을 단색으로 통일한 시안으로 교체 — 기존 캔버스 경계에서 색이 갈린 이유 설명.

## 2026-11-22 망탕산 이후 여남과 형주의 이동

- `story20.json`·`ch20.json`·`explore20_depart.json`: 재회 뒤 공동 대응을 청하는 유벽의 사자와 여남성 출구 추가 — 유비의 결정 뒤 직접 출발.
- `story21.json`·`ch21.json`·`explore21.json`: 기마 삼형제의 여남 성문 검문과 관청 입장 — 성 안 탐험에서 첫 접견으로 이어짐.
- `story22.json`·`ch22.json`·`explore22_travel.json`·`explore22_xiangyang.json`·`explore22b.json`: 양양행과 접견 전 논쟁, 강하 진채의 막사 대화와 출구 연결 — 유비의 이동을 플레이어가 맡고 관우·미방의 두 경위 유지.
- `story23.json`·`ch23.json`·`explore23_xiangyang.json`: 양양 관청에서 신야를 받고 성문에서 적로·이적을 만남 — 신야에 도착한 뒤 단복을 만나는 순서.
- `story24.json`·`explore24_return.json`·`story25.json`·`ch25.json`·`story25v.json`·`explore25_visit.json`·`explore25_back.json`·`explore25_report.json`: 융중 귀환과 유표 문병 동선, 신야에서 제갈량의 보고 직후 송충 등장 — 두 경로로 갈리기 전 출발과 귀환의 이유를 표시.
- `story27.json`·`ch27.json`·`explore27_changban.json`·`explore27_ferry.json`·`explore27_redcliff.json`·`explore27_retreat.json`: 한진에서 강하까지 배로 이동하고 적벽과 화용도를 유비 일행이 오감 — 시상 협상과 관우의 일을 유비가 보고로 들음.
- `story27v.json`·`explore27v_travel.json`·`explore27v_town.json`: 강릉에서 양양 연합 진영으로 출발하고 전투 뒤 양양 관청으로 입장 — 대체 경로의 장소 전환 연결.
- `assets/scenes/ascii/c20-reunion.txt`·`c21-arrival.txt`·`c21-south.txt`·`c22-start.txt`·`c22-debate.txt`·`c22-mifang.txt`·`c23-start.txt`·`c25-road.txt`·`c27-detour.txt`·`c27-arrive.txt`·`c27-chaisang.txt`·`c27-end-camp.txt`: 변경된 자리와 걸음을 도면에 반영하고 `c23-whisper.txt`·`c27-huarong.txt`·`c27-start.txt` 정리 — 장면 데이터와 도면 일치.
- `docs/fullstory.md`·`docs/plan-story-travel.md`·`docs/data-speech-style.md`: 확정된 이동·접견·보고 순서와 말투 정리 — 줄거리와 실제 진행 일치.
- `reports/story-travel/index.html`: 수정 전후 실제 게임 캡처를 진행 순서대로 비교 — 주요 이동과 대사를 화면으로 검토.

## 2026-11-22 조운 송별 데모의 부관 임명 준비

- `internal/gui/uidemo_insu.go`·`uidemo_story_farewell.go`: 송별 데모를 첫 승급 레벨에서 시작 — 전투 기준 레벨이 낮아진 뒤에도 부관임명 특성과 관리 조작을 재현.

## 2026-11-22 전투 재생 중 선택과 승패 음악

- `officer_focus.go`·`hud_units.go`: 재생 중 부대 선택을 잠그고 미등장 부대는 표에서 숨김 — 소패 원군의 조기 선택 방지.
- `sound.go`: 결과 창과 같은 시점까지 전투 음악 유지 — 마지막 연출 뒤 승패 음악 시작.
- `player.go`: 진영 종료 사건에서 일기토 뒤 퇴각을 분리 — 망탕산의 채양이 일기토 뒤 한 번만 퇴각.
- `duel_lead_test.go`·`ai_view_test.go`: 진영 종료 일기토, 재생 중 선택, 승리 음악 시험 — 조기 퇴각과 화면 전환 검증.
- `docs/plan-replay-guards.md`: 수정 범위와 확인 기준 기록 — 기존 계산과 재생 큐 유지.

## 2026-11-22 여남 이후 유비 시점과 이동 검토

- `docs/story-pov-review.html`: 망탕산 재회 뒤 여남행 대본 두 안과 동선 미리보기, 21~27장 및 대체 경로 검토 작성 — 출발의 이유를 유비가 듣고 플레이어가 목적지까지 이동하는 흐름 제안.

## 2026-11-22 첫 전투 기준 레벨 조정

- `assets/data/game.json`: 첫 전투 기준 레벨을 3에서 1로 조정 — 정규 전투는 `1 + round(1.5 × (n − 1))`로 계산.
- `internal/core/engine.go`: 초기 명단을 첫 전투 기준 레벨로 생성 — 유비도 관우·장비와 함께 Lv1로 시작.
- `internal/core/campaign_content_test.go`·`coalition_test.go`·`difficulty_test.go`·`story_test.go`·`internal/content/stage_level_test.go`: 초기 명단·신규 합류·직급별 레벨을 새 기준으로 검증 — 난이도별 성장과 첫 전투 초기화 확인.
- `docs/stage_lv_balance.md`·`logic-campaign.md`: 기준 레벨 공식과 예시 갱신 — 시작 장수와 전투 순번별 기준의 관계를 설명.

## 2026-11-22 신규 합류 장수의 레벨

- `internal/core/growth.go`·`engine.go`: 신규 합류 장수를 전투 진행도가 정한 레벨과 그에 맞는 특성치·병종·장비로 생성 — 이적처럼 캐릭터 기본 레벨이 높은 장수도 합류 시점의 성장에 맞춤.
- `internal/core/campaign_content_test.go`: 이적의 난이도별 합류 레벨과 특성치·병종 검증 — 캐릭터 기본 레벨이 합류 레벨의 하한이 되던 문제를 재현.
- `docs/logic-growth.md`·`stage_lv_balance.md`: 신규 합류의 초기화와 복귀의 성장 보정 규칙을 정리 — 실제 합류 동작을 문서에 반영.

## 2026-11-22 어려움과 매우 어려움 경험치 조정

- `assets/data/game.json`: 어려움 경험치 배율 100%에서 90%, 매우 어려움 85%에서 80%로 조정 — 아군의 전투 성장 속도를 낮춤.
- `docs/stage_lv_balance.md`: 두 난이도의 경험치 배율과 조정 이유를 갱신 — 밸런스 기준을 게임 설정과 일치시킴.

## 2026-11-22 하비의 항복 사신과 새벽 개전

- `story16.json`·`ch16.json`: 군막의 사신 접견과 삼형제의 밤길 추가 — 유비가 남문에 앞장서는 이유와 기존 개전 대사를 연결.
- `stage16.json`: 밤 전장과 조조군 초기 배치, 복병 공개 뒤 양익 진입 — 유비군이 먼저 함정에 들어가는 순서 반영.
- `scenario.go`: 장면에서 출전 준비로 넘어갈 때 화면을 어둡게 전환 — 밤길의 마무리.
- `fullstory.md`·`plan-xiapi-envoy.md`: 확정된 장면과 전투 순서 정리 — 대본과 개전 일치.

## 2026-11-21 스토리 관리의 부관과 조운 송별

- `internal/gui/officer_window.go`·`officer_cards.go`·`deputy_window.go`·`sortie.go`·`windows.go`: 탐험의 관리 창에 부관 탭과 특성 설명을 연결 — 스토리에서 출전 여부와 관계없이 자격 있는 장수가 부관을 임명·해임.
- `assets/scenario/hero/story13.json`·`explore13_farewell.json`, `assets/scenes/ch13.json`: 장비의 알림 뒤 소패 관아에서 조운에게 말을 거는 탐험 추가 — 이탈 전에 저장과 장비 해제 기회 제공.
- `internal/gui/uidemo_story_farewell.go`·`sortie_deputy_test.go`: 13장 흐름의 캡처와 관리 창 임명·해임 시험 추가 — 실제 화면과 조작 확인.
- `docs/plan-story-management-farewell.md`·`fullstory.md`·`data-speech-style.md`: 스토리 관리의 부관 탭과 송별 전 탐험·대사 기록 — 달라진 조작과 진행 순서 설명.

## 2026-11-21 출전 준비의 부관 표시와 출전 칸

- `internal/gui/sortie.go`·`sortie_unified.go`·`table.go`: 부관 행을 회색으로, 부관 상태를 흰색 굵은 글씨로 표시하고 필수를 굵게 표시. 부관의 출전 추가 버튼을 비활성화하고 출전 한도만큼 반투명 검은 칸을 그림 — 출전 가능 여부와 자리를 구분.
- `internal/gui/sortie_deputy_test.go`·`uidemo_sortie_deputy.go`, `docs/plan-sortie-display.md`: 검증 기준과 부관 선택 화면 추가 — 출전 버튼과 격자 확인.

## 2026-11-21 시나리오와 전투 자동 저장 분리

- `internal/storage/storage.go`: 시나리오와 전투의 자동 저장 슬롯 열 칸씩을 독립 순환 — 전투 턴 저장이 출진 직전 저장을 밀어내지 않도록 함.
- `internal/gui/save_window.go`, `internal/cli/play.go`: 자동 시나리오·자동 전투·수동 분류와 기존 자동 저장 접근 지원 — 원하는 저장을 찾아 복원.
- `internal/storage/autosave_test.go`, `internal/session/autosave_test.go`, `internal/gui/autosave_render_test.go`·`uidemo_saves.go`: 회전과 복원 시험 및 저장·불러오기 화면 재현 — 저장 분리와 호환 검증.
- `docs/plan-autosave-tabs.md`·`system-save.md`·`logic-campaign.md`: 탭, 슬롯 ID, 보존 규칙 기록 — 실제 저장 동작 설명.

## 2026-11-21 전투 부대 선택 속도 개선

- `internal/core/api.go`·`rules.go`: 이동 범위를 한 번 구하고 일반 공격 사거리를 각 후보에 적용 — 후보마다 전투 상태를 복제하는 비용을 줄이고 기존 이동 비용 순서를 유지.
- `internal/gui/command.go`: 선택 시 계산한 이동칸을 표시와 입력에 재사용 — 그리기 중 전체 명령 목록 재계산을 제거.
- `internal/gui/quick_attack_test.go`·`move_cancel_test.go`: 기존 구현과 이동칸·공격 위치를 비교하고 동일 전투에서 벤치마크 — 상태이상, 원거리 공격, 퇴각 및 취소 동작 검증.
- `docs/plan-quick-attack.md`: 선택 처리 최적화와 퇴각 예외의 검증 계획 기록 — 기존 조작 유지 기준을 명시.

## 2026-11-21 출전과 관리 장비 추천

- `internal/core/equipment_advice.go`·`engine.go`: 창고 장착 가능 판정과 능력치·이동력·특성·사용 가능한 기술·학습 기회 비교 — 기존 효과를 유지하면서 이득이 생기는 장비 식별.
- `internal/gui/equipment_advice.go`·`game.go`·`sortie.go`·`sortie_unified.go`·`officer_window.go`·`officer_cards.go`·`equipment_window.go`·`gear_guide.go`: 목록 이름부터 장비 슬롯과 후보까지 녹색 테두리와 이유 표시, 실제 교체 순서로 미리보기 계산 — 장착과 재고 변동을 즉시 반영.
- `internal/core/equipment_advice_test.go`, `internal/gui/equipment_window_test.go`·`uidemo_equipment_advice.go`: 능력치 교환, 특성 유지, 공유 재고 및 장착 전후 화면 검증 — 추천 조건과 화면 흐름 확인.
- `docs/plan-equipment-recommendations.md`·`presentation-ui.md`: 추천 기준과 표시 위치 기록 — 출전과 관리의 공통 동작 설명.

## 2026-11-21 출전 준비 표시와 이야기 연출

- `internal/gui/sortie_unified.go`: 격자 스프라이트 기준 1배율과 낮은 창에서 공통 축소, 무기·말 적용, 출전 행 녹색 배경, 부관 포함 실수치와 노란 증감량 표시 — 편성·장비의 효과와 장수의 원래 크기 차이를 한눈에 확인.
- `internal/core/formation.go`·`types.go`, `internal/gui/duel.go`·`events.go`: 합동 일기토의 첫 대결 장수를 엔진에서 정하고 화면·로그·경험치에 적용 — 여포와 먼저 맞붙은 장수에게 보상.
- `internal/scenes/scenes.go`, `internal/gui/scene.go`·`scenario.go`·`dialogue_box.go`, `assets/scenes/ch01.json`·`ch19.json`: 자동 포커스를 노드별 선택으로 바꾸고 결의 대열에 카메라를 맞추며 해설을 아래로 이동 — 장면 구도와 세 장수의 위치를 함께 보여 줌.
- `internal/storage/storage.go`, `internal/gui/game.go`: 첫 실행의 재생 1배속과 지도 2배율 지정 — 기본 표시와 재생 속도를 통일.
- `internal/core/auto_duel_test.go`, `internal/gui/duel_lead_test.go`·`scene_skip_test.go`·`uidemo_sortie_deputy.go`·`uidemo_scenenode.go`·`zoom_keep_test.go`, `internal/storage/storage_test.go`: 양쪽에서 시작한 일기토 보상, 포커스 선택, 저장 설정과 게임 화면 검증 — 새 편성과 카메라 동작의 회귀 확인.
- `docs/plan-sortie-story-feedback.md`·`logic-duel.md`·`presentation-scene.md`: 작업 범위, 일기토 보상과 장면 설정 기록 — 동작과 데이터 작성 규칙을 일치시킴.

## 2026-11-20 필수 출전 표시와 대기 동작

- `internal/gui/sortie_unified.go`·`idea/sortie-unified-proposal.md`: 모든 출전 부대에 대기 애니메이션을 적용하고 필수 장수는 칸 안의 금색 `필수` 표로 구별 — 움직임을 유지하면서 편성 제약을 알리기 위해.

## 2026-11-20 특성 습득 효과음

- `assets/sounds/trait-learn.ogg`, `assets/sounds/README.md`: 사용자 제공 getskill.mp3를 변환하고 음량·음색을 맞춘 효과음과 출처 기록 — 특성 습득 소리 적용
- `internal/gui/game.go`, `internal/gui/sound_test.go`: 특성 습득 성공 시 전용 효과음을 재생하고 회귀 시험 추가 — 습득 시에만 소리 재생

## 2026-11-20 출전 부대 진영색 수정

- `internal/gui/sortie_unified.go`: 출전 격자에 장수의 실제 진영색을 적용 — 잘못된 고정 진영명 때문에 병종이 기본 파란색으로 보이는 문제 수정.

## 2026-11-20 일반 게임 스페이스 입력 제한

- `internal/gui/game.go`, `explore.go`, `duel.go`, `windows.go`: 일반 게임에서 스페이스 진행·추천 명령을 막고 조작 안내 수정 — 디버그 모드에서만 유지
- `docs/plan-space-input.md`, `docs/presentation-ui.md`, `docs/presentation-explore.md`: 변경 계획과 조작 설명 기록 — 실제 입력과 문서 일치

## 2026-11-20 이동 후 일반 공격 단축

- `internal/gui/command.go`, `internal/core/api.go`: 아군 선택 시 이동 후 일반 공격 가능한 적을 표시하고 누르면 공격 가능한 위치로 임시 이동하여 대상 선택 — 조작 단축
- `internal/gui/quick_attack_test.go`, `internal/gui/uidemo_quick_attack.go`: 단축 조작·취소 시험과 화면 재현 데모 추가 — 동작 검증
- `docs/plan-quick-attack.md`, `docs/presentation-ui.md`: 계획과 조작 설명 기록 — 동작 명확화

## 2026-11-20 출전 준비 통합 화면 구현

- `internal/gui/sortie.go`·`sortie_unified.go`·`party.go`: 출전 격자와 편성 화살표 및 목록·장비·특성·부관 통합 탭을 구현하고 병종 그림자와 선택 출전 대기 동작을 표시 — 승인된 출전 준비 시안 반영.
- `internal/gui/officer_cards.go`: 공통 특성 화면에 남은 특성치를 항상 표시 — 특성 선택과 무관하게 잔여치를 확인.
- `internal/gui/campaign_auto.go`·`uidemo_sortie_deputy.go`·`uidemo_officercards.go`·`sortie_deputy_test.go`: 자동 진행과 화면 데모 및 부관 시험을 통합 탭에 맞춤 — 기존 조작 경로 유지.

## 2026-11-20 출전 편성 화살표 축소

- `reports/sortie-unified/index.html`·`idea/sortie-unified-proposal.md`: 편성 버튼을 작은 좌우 화살표로 변경 — 두 영역 사이 공간을 줄이기 위해.

## 2026-11-20 출전 편성 버튼 배치

- `reports/sortie-unified/index.html`·`idea/sortie-unified-proposal.md`: 출전과 출전 취소 버튼을 두 영역 사이의 위아래로 이동 — 편성 방향과 조작 위치를 분명히 하기 위해.

## 2026-11-20 출전 준비 통합 탭 개선안

- `idea/sortie-unified-proposal.md`·`reports/sortie-unified/index.html`: 출전 격자의 그림자와 대기 동작, 목록·편집 통합 탭, 남은 특성치 표시를 제안하고 대화형 시안으로 정리 — 출전 준비 화면의 새 구성을 검토하기 위해.

## 2026-11-20 장팔사모 아이콘 날 개선

- `tools/spritetool/assets/ver5-ui/sources/item_spear.png`, `tools/spritetool/assets/ver5-ui/pixels.json`, `assets/graphics/ui/ui.png`: 장팔사모 쇠날의 좌우 굴곡을 강조한 원본을 도트 변환하고 아이콘 시트를 다시 만듦 — 지그재그 날을 드러내기 위해.

## 2026-11-20 합류 레벨·조조 특성·병력 표시 계획

- `internal/core/growth.go`, `internal/core/campaign_content_test.go`: 관우·장비의 첫 전투 전 첫 합류는 모든 난이도에서 정의 레벨 3을 유지 — 유비와 시작 레벨을 맞춤.
- `assets/data/characters.json`, `internal/content/officer_traits_data_test.go`, `internal/core/officer_traits_test.go`: 조조의 문무겸비 10·패기 15·허실 20·패도 30으로 조정 — 레벨별 특성 계획 반영.
- `design/troop-display-scale.md`: 병력·피해 1/6 표시와 디버그 배율 설정 계획 — 내부 전투 수치를 유지하면서 표시 규모를 조정하기 위해.

## 2026-11-19 박망파 변경 복원

- `assets/scenario/hero/stage24.json`, 관련 엔진·화면·시험·문서와 화공 데모: 직전 박망파 변경을 되돌림 — 사용자 요청으로 기존 전투를 복원하고 다른 작업은 보존.

## 2026-11-19 일반 장비 전용 아이콘

- `tools/spritetool/assets/ver5-ui/sources/item_*.png`·`settings.json`·`pixels.json`, `assets/graphics/ui/ui.png`·`ui.json`: 검·창·활·장갑·갑옷·옷의 일반 장비 18종을 각각 그림에서 팔레트 도트로 변환해 추가 — 재질과 등급을 그림으로 구분하기 위해.
- `assets/data/equipment.json`: 일반 장비 18종을 새 전용 아이콘에 연결 — 기존 공용 아이콘 대신 각 장비의 모습을 표시.

## 2026-11-19 일반 장비 아이콘 제작 계획

- `docs/plan-equipment-icons.md`: 일반 장비 18종의 전용 아이콘 제작·검수 계획 — 같은 계열 장비를 그림으로 구별하기 위해.

## 2026-11-19 장판파 이후 두 갈래 얼개

- `docs/story-branches-outline.md`: 연의·가상모드의 전투와 사이 이야기를 대화에서 정한 수정까지 정리 — 장별 작업에 앞서 최신 결정을 보존.
- `docs/README.md`: 두 갈래 얼개 문서 연결 — 전체 이야기에서 후속 설계를 쉽게 찾도록.

## 2026-11-19 25장 하비 회상·신야 화공·백하 수공 연출

- `assets/scenes/ch25.json`, `assets/scenes/ascii/c25-*.txt`: 하비 거리 회상(`c25-flash1`)은 관우만 말 탄 `guanyu` 시트로(적토마 전이라 `Mount` 없음). 성 밖 회상(`c25-flash2`)은 `S_castle_out_siege`에 유비군 보병 위주 20(보병 15·기병 3·궁병 2)이 성문 앞에 서고 조조군 보·창·궁·기 292가 유비군에서 6칸 떨어져 맵 끝까지 세 면을 두른 줄(`Zoom 2`, 장료는 v 30에서 걸어 나오고 `S_castle_out_siege` 땅을 +v로 v 49·옆으로 ±18칸 늘려 카메라가 어느 가장자리도 못 보게), 관우·장료는 두 칸 떨어져 마주 보며 장료는 방진 사이 길로 걸어 듦, `Zoom 1`. 신야 화공(`c25-night`)은 새 맵 `S_xinye_town`에서 마지막 줄 앞에 `Zoom 1`로 물러나 서·북·남 문과 지붕 다섯이 차례로 `bigfire`. 백하 수공(`c25-ford`)은 `S_yanjin` 큰 강에 조인군이 반쯤 건넌 채 서고 관우·미축은 가까운 기슭 땅 — 사용자 결정(조인의 군세 통일, 성 안이 타는 모습, 둘이 대사 없이 전투로).
- `tools/scene_maps/castle_siege.py`, `tools/scene_maps/xinye_town.py`, `assets/graphics/maps/S_castle_out_siege.json`, `S_xinye_town.json`, `assets/graphics/index.json`: 새 장면 맵 둘 — 새 그림 없이 기존 맵 조각 재사용, 다른 장면이 쓰는 맵은 건드리지 않음.
- `assets/scenario/hero/stage25.json`: 개전 사건(`routed`)에서 미축·관우 대사 둘을 없애 바로 전투로, 군 이름 `조조군`을 `조인의 군세`로 — 사용자 결정.
- `docs/fullstory.md`, `docs/presentation-scene.md`: 25장 전투 앞 장면 줄거리와 새 맵 두 줄.

## 2026-11-19 양양·강릉 성 위 장면

- `tools/scene_maps/wall_top.py`, `assets/graphics/maps/S_wall_top.json`·`S_wall_top_flip.json`, `assets/graphics/index.json`: 하비 회상용 성 밖 맵(`S_castle_out`)을 성 위 대화에 쓰니 어색하다는 사용자 말에 따라, 영천 주준·황보숭 장면의 성벽 위 맵(`S_changshe_wall`)을 낮 장면으로 바꾼 `S_wall_top`(성 밖 우상단)과 그것을 u·v 전치로 좌우 반전한 `S_wall_top_flip`(성 밖 좌상단)을 만듦. 영천 맵은 그대로.
- `internal/scenes/scenes.go`, `internal/gui/scene.go`, `internal/gui/scene_arrow.go`, `internal/gui/scene_arrow_test.go`: `Play`와 함께 쓰는 단계 `Arrow: [u, v]`. 궁병이 시위를 놓는 프레임에 화살이 성벽 높이에서 떠나 그 칸에 떨어진다. 없는 장면은 그대로. 기존 활 쏘는 비트는 궁병이 성벽 안쪽에 반투명하게 서 있어 활도 화살도 안 보였다.
- `tools/scene_maps/wall_top_scenes.py`, `assets/scenes/ch26.json`·`ch25v.json`·`ch26v.json`: 양양(`c26-start`·`c25v-gate`)과 강릉(`c26v-start`)을 새 맵으로 재연출. 성 위에 궁병·보병·호위와 채모·채중·괴월(강릉은 장윤·곽준), 성 밑에 유비 일행·유비군 14·백성 약 70. 양양은 "쏴라!" 뒤 궁병 두 줄의 일제 사격과 달아나는 앞줄 백성, 강릉은 장윤이 궁병을 이끌고 성벽을 따라 나감. 대사·노드 순서는 그대로. 강릉 성문 열린 뒤 장면(`c26v-gate`)은 이번에 안 바꿈. `Zoom 1`(전체 보기)은 인물이 너무 작아 쓰지 않음.
- `tools/scene_maps/wall_top_scenes.py`, `assets/scenes/ch26v.json`: 사용자 "강릉에서는 민중이 유비군 뒤쪽에" — 강릉(`c26v-start`)만 유비군 34명을 성벽 쪽 앞 네 줄에, 백성 약 67명을 그 뒤(v −11 뒤)에 세움. 양양 두 장면은 바이트 그대로.
- `tools/scene_maps/wall_top_scenes.py`, `assets/scenes/ch26.json`·`ch25v.json`·`ch26v.json`, `internal/scenes/scenes.go`, `internal/gui/scene.go`·`scene_arrow.go`: 사용자 "양양도 백성들을 병력 뒤로, 강릉은 도망갈 준비 느낌으로 수군수군" — 양양은 백성을 군대 뒤 12개 무리로 옮기고 화살을 군대 앞 땅에 떨어뜨리며 백성은 한 칸 물러나 외침 말풍선("으악!"·"화살이다!"·"어머나!"), 강릉은 백성을 4~6명씩 10개 무리로 도망칠 쪽을 반쯤 보게 세우고 속삭임 열 줄을 시간차로 띄움. 엔진: `Chatter`의 첫 말풍선을 미루는 `Lag`과 빈 항목(쉼) 추가. 카메라 시작점은 (7, −5)로 올려 군대 뒤 백성이 화면에 들어오게 함.

## 2026-11-19 인물 일러스트 제작 지침

- `../tools/illustrations/README.md`: 인물별 전신 제작, 원본 보관, 상체 자르기와 256픽셀 게임 초상 검증 절차를 정리하고 고정 흉상·6인 시트를 과거 방식으로 표시 — 현재 선택한 작업 방식을 재사용하기 위해.
- `../AGENTS.md`·`../CLAUDE.md`: 인물 일러스트의 핵심 원칙과 상세 지침 위치 추가 — 작업 도구가 바뀌어도 같은 절차를 따르도록.
- `docs/plan-illustration-workflow-doc.md`: 지침 변경 범위와 취지 기록 — 문서 간 역할을 명확히 함.

## 2026-11-19 융중 대나무

- `../tools/unit3d/scene_props3d.py`, `../assets_candidate/tiles/stree_bamboo_0·1.png`·`stree_bamboo_thin.png`·`stree_sasa.png`(와 `_shadow.png`), `../assets_candidate/tiles/tiles.json`, `assets/graphics/map/extra.png`·`index.json`: 대나무 소품 4종을 3D 모델(마디 있는 줄기, 가지 끝에 휘어 드리운 긴 잎)로 만들어 소품 팩에 등록, 그림자는 모델에서 계산 — 사용자 "이참에 스킬로 대나무 한번 만들자". 기존 780개 조각의 픽셀·피벗·그림자 마스크는 그대로(시트 안 위치만 바뀜, 코드로 대조).
- `tools/build_tree_sway.py`, `assets/graphics/map/sway.png`, `index.json`: 대나무도 흔들림(줄기 고정, 잎만, 진폭 1.7배). 기존 13그루 프레임은 그대로(대조).
- `tools/scene_maps/longzhong.py`, `assets/graphics/maps/S_vil_peace.json`: 초가 뒤(북)와 서쪽 숲의 소나무·활엽수 일부를 대숲으로 바꾸고 대숲 아홉 곳, 길가 가는 줄기 셋, 조릿대 셋을 더함(손님 길 u 8~24, v 0~9는 그대로).

## 2026-11-19 23·24장 삼고초려를 탐험으로 다시 짜기

- `assets/scenario/hero/story23.json`, `story24.json`, `explore23.json`, `explore23b.json`, `explore24.json`, `explore24b.json`, `assets/scenes/ch23.json`, `ch24.json`, `assets/scenes/ascii/c23-*.txt`·`c24-*.txt`: 사용자가 승낙한 새 대본 반영 — 삼고초려의 세 방문과 양양 연회 길을 이벤트로 넘기지 않고 플레이어가 신야·융중·양양을 걸어 다니게 함. 영천 회상(`c23-flash`)·재회 통성명·서서 천거 관청 장면·수어지교·성문 뒤 유기 누각(`c24-pavilion`)은 삭제. 서서는 저잣거리에서 본명을 밝히고(단복 `danfu`는 그 앞 줄만, 그 뒤는 `xushu`), 합류(`join`)는 B23 뒤로 둠(손님 서서가 전투 안에 있어 명단에 같이 있으면 둘이 됨).
- 탐험 구조: `explore23`(신야성 `S_xiaopei`·관청·융중 `S_vil_peace` 가을, 플래그 `c23-visit1`→`c23-alarm`, 관우 출진), `explore23b`(눈 오는 날, 플래그 `c23-visit2`, 관청 문 이벤트 `c23-snow-end`가 `back Leave`로 24장 첫 장면으로 이어 줌), `explore24`(관청→신야성→양양 `S_xindu`→관청 연회→신야 성문 `c24-street`→융중 봄, 플래그 `c24-banquet`·`c24-zhang`), `explore24b`(관청의 제갈량 출진). 탐험 주인공은 늘 유비 혼자.
- 눈 오는 날 초원 색조 `{"hue": 0, "sat": 0.04, "val": 1.8}`(전엔 `0.25`·`1.3`이라 초록이 비쳤다): `assets/scenes/ch23.json` `c23-visit2`와 `explore23b`의 신야성·융중 지역에 같이 둠 — 사용자 "초원 타일에 아직 초록색이 조금 보임, 더 하얗게".
- `assets/data/characters_story.json`, `assets/scenario/hero/stage23.json`: B23 손님 장수의 이름을 단복에서 서서로 — 새 대본에서 본명을 밝힌 뒤의 전투라, 선례(`gaoshun`·`gaoshun_lu`)대로 이름만 다른 화면용 인물 `xushu_guest`를 두고 `Party`·패배 목표·이벤트 대사의 `danfu`를 바꿈(엔진 무변경).
- `assets/scenes/ch23.json` `c23-start`·`c23-whisper`: 성문 밖 장면 앞에 양양 관청(`S_ye_hall`) 적로 헌상 장면 추가. 장면 `Music`은 장면 단위라 괴월이 들어오는 뒷부분을 따로 장면으로 나눠 `suno-intrigue`를 줌. 옛 성문 밖 장면은 `c23-gate`.
- `assets/scenario/hero/story24.json` `c24-gate`: 하인이 유기의 청을 전하고 제갈량이 혼자 성문 밖으로 걸어 나가는 끝을 붙이고, 플래그 `c24-bowang`을 이 끝으로 옮김(읽는 곳 없음). 누각 장면 삭제.
- `assets/scenario/hero/story25.json`·`story25v.json`, `assets/scenes/ch25.json`·`ch25v.json`: 신야 관청 첫머리에 유비의 물음과 제갈량의 답("처지가 곤란하시다기에 강하로 몸을 피하시라 말씀드렸을 뿐입니다") 한 줄 — 25장에는 탐험이 없어 NPC 대신 장면 안에 둠(사용자 지시의 대안).
- `docs/fullstory.md` 23~25장 절을 새 흐름으로 고침.

## 2026-11-19 제갈량 간파

- `assets/data/characters_story.json`: 제갈량의 고유 특성 계획과 학습 풀에 간파 추가 — 적의 책략을 읽어내는 군사로 표현.
- `docs/data-character.md`, `docs/logic-traits.md`: 제갈량의 간파와 다섯 특성 예외 기록 — 현재 구성과 적용 시점 명시.

## 2026-11-19 사신 초상 제거

- `assets/data/characters_story.json`: 사신과 송충의 `zuofeng` 초상 연결 제거 — 사용자 요청으로 불쾌한 일러스트가 표시되지 않도록 함
- `assets/graphics/portraits/zuofeng.png`, `tools/illustrations/portraits/zuofeng.png`: 게임용 초상과 원본 삭제 — 해당 일러스트 제거

# 결정 기록

이 문서가 맡는 범위: 설계 결정과 그 이유. 현재 규칙은 각 분야 문서(`logic-*`, `data-*`, `presentation-*`, `tools-*`, `system-*`)가 말하고, 여기에는 **왜 바꿨는가**만 적는다.
변경할 때마다 적는다. 변경한 파일 이름, 수정 내역, 의도(또는 이유)를 `파일이름: 수정내역 — 의도` 형식으로 남긴다. 새 항목을 위에 쌓는다. 설계 결정은 `결정 · 이유 · 영향받는 문서` 항목으로 쓴다.

---

## 2026-11-19 형주 편 상체 초상

- `../tools/illustrations/portraits/fullbody/`: 형주 편 15명 전신 원본 보관 — 추후 재사용과 구도 수정에 대비.
- `../tools/illustrations/portraits/`와 `assets/graphics/portraits/`의 해당 15명: 원본에서 상체를 자르고 게임용 256픽셀로 축소 — 얼굴을 더 크게 보여 주면서 인물별 동작을 살림.
- `reports/portraits-jingzhou/bust-contact-sheet.png`·`docs/plan-jingzhou-portrait-crops.md`: 상체 초상 비교와 작업 범위 기록 — 결과 검토와 전신 원본 관리.

## 2026-11-19 형주 편 초상 구도 재작업

- `../tools/illustrations/portraits/{kuaiyue,liubiao,yiji,caizhong,caihe,xianglang,xushu,zhugejun,wenpin,caochun,huojun,zhangyun,weiyan,ganning,lusu}.png`·`assets/graphics/portraits/`의 동명 파일: 15명의 전신과 역할에 맞는 자세로 재작업 — 반복되는 흉상 구도를 바꾸라는 사용자 요청. 채모는 유지.
- `../tools/illustrations/portraits/fullbody-prompts-2026-11-19.md`: 전신 재작업 지시와 참조 관계 기록 — 생성 이력 보존.
- `reports/portraits-jingzhou/index.html`·`fullbody-contact-sheet.png`: 변경된 초상 목록과 전신 비교 그림 — 인물별 자세와 표시 여부 확인.
- `assets/data/characters_story.json`, `../tools/illustrations/portraits/xiahouen.png`, `assets/graphics/portraits/xiahouen.png`: 하후은의 초상 연결과 그림을 없애고 초상 숨김 설정 — 사용자 요청.
- `docs/plan-jingzhou-portraits.md`: 전신 구도와 인물별 포즈로 재작업하는 범위 기록 — 비슷한 흉상 구도를 바꾸기 위해.

## 2026-11-19 형주 편 전용 초상과 초상 숨김

- `../tools/illustrations/portraits/{kuaiyue,liubiao,yiji,caimao,caizhong,caihe,xianglang,xushu,zhugejun,wenpin,caochun,xiahouen,huojun,zhangyun,weiyan,ganning,lusu}.png`·`../tools/illustrations/portraits/sheets/prompts.md`: 17명 수묵 담채 원본과 생성 지시 — 사용자 지정 인물에 각자의 얼굴을 부여.
- `assets/graphics/portraits/{kuaiyue,liubiao,yiji,caimao,caizhong,caihe,xianglang,xushu,zhugejun,wenpin,caochun,xiahouen,huojun,zhangyun,weiyan,ganning,lusu}.png`·`assets/data/characters_story.json`: 게임용 초상 연결과 나머지 형주 편 인물 초상 숨김 — 단복·서서의 여러 인물 데이터는 같은 초상을 공유.
- `internal/content/content.go`·`internal/gui/look.go`·`internal/gui/dialogue_box.go`·`internal/gui/portrait_suppression_test.go`: `Look.NoPortrait`와 화면별 숨김 시험 — 초상을 비운 인물에게 병종 그림이 대신 나오지 않도록.
- `docs/presentation-scene.md`·`docs/plan-jingzhou-portraits.md`: 초상 숨김 규칙과 변경 계획 기록 — 데이터 설정의 의미와 범위를 명확히 함.
- `reports/portraits-jingzhou/index.html`·`new-contact-sheet.png`: 현재 인물별 초상 목록과 신규 그림 비교 — 게임에 연결한 초상을 검토하기 쉽게 함.

## 2026-11-19 형주 편 초상 목록

- `reports/portraits-jingzhou/index.html`: 22~27장 첫 등장 인물의 현재 초상과 전용·대체 사용 여부를 정리 — 형주 편에서 새로 필요한 일러스트를 한눈에 확인.

## 2026-11-19 유기·송충 초상 재작업

- `../tools/illustrations/portraits/liuqi.png`·`songzhong.png`, `assets/graphics/portraits/liuqi.png`·`songzhong.png`: 유기는 정면에 옅은 억울함과 긴장, 송충은 관모를 쓴 노학자의 오른쪽 옆모습으로 수정 — 두 인물이 유비와 닮았다는 사용자 의견 반영.
- `../tools/illustrations/portraits/sheets/prompts.md`: 재작업 지시 기록 — 초상 제작 이력 보존.

## 2026-11-19 유기·송충 초상

- `../tools/illustrations/portraits/liuqi.png`·`songzhong.png`, `../tools/illustrations/portraits/sheets/prompts.md`: 수묵 담채 원본과 생성 지시 기록 — 유기는 젊고 굳센 모습, 송충은 형주의 문관 사자로 표현.
- `assets/graphics/portraits/liuqi.png`·`songzhong.png`, `assets/data/characters_story.json`: 게임용 초상과 인물 연결 — 공용 초상 대신 두 인물의 전용 그림을 표시.
- `docs/plan-portraits-liuqi-songzhong.md`: 작업 범위와 검증 방법 기록 — 초상 교체의 영향을 명확히 함.

## 2026-11-19 조조군 색상 확인 데모 정리

- `internal/gui/uidemo_wei.go`: 색상 확인을 마친 전용 데모 삭제 — 게임 데이터 ID를 화면 코드에 두지 않는 검사 복구.

## 2026-11-19 전투 턴 군대 이름

- `internal/content/army_names_test.go`: 전투 초기 배치와 이벤트 증원의 AI 진영색을 군대 이름 목록과 대조 — 빠진 이름이 진영색 이름으로 표시되는 회귀 방지.
- `assets/scenario/hero/stage23.json`: 신야 전투의 유비군과 조인군 이름 지정 — 턴에 실제 부대 이름 표시.

## 2026-11-19 남은 결정 확인 페이지

- `reports/decisions/2026-11-19.html`: 남은 사용자 결정과 화면·시안 확인 항목을 한 페이지에 정리 — 선택과 의견을 모아 전달하기 쉽게 함.

## 2026-11-19 여남 구 생성기 정리

- `tools/mapgen/layouts/hero/stage21gen.py`: 현재 데이터와 어긋난 생성기 삭제 — 실행할 때 여남 전투와 관련 데이터를 예전 내용으로 덮어쓰는 사고를 방지.

## 2026-11-19 조조군 흑마와 채도 재조정

- `assets/data/game.json`: 장수의 말·테마 A를 장비의 회흑색 계열로, 진영색 채도를 장수 40%·병사 90%로 조정 — 사용자 요청.
- `internal/gui/uidemo_wei.go`: 양양 공방전의 조조군을 비추는 캡처 추가 — 박망파와 양양의 실제 화면 비교.
- `reports/uidemo/wei-comparison/index.html`: 두 전투 캡처를 한 화면에 배치 — 바뀐 색을 나란히 확인.

## 2026-11-19 조조군 장수·병사 색과 조인 병종

- `assets/data/game.json`: 조조군 장수는 기존 파랑, 병사는 그 파랑과 흰색의 중간색을 사용 — 장수와 병사를 구분하고 요청한 진영색을 적용.
- `assets/data/characters_story.json`: 조인을 기병 친위대에서 보병 근위병으로 바꾸고 병종에 맞는 검을 지급 — 조인의 병종 요청.
- `internal/gui/uidemo_wei.go`: 신야 전투에서 조인과 주변 조조군을 비추는 캡처 데모 — 게임에서 바뀐 색과 병종을 확인.
- `docs/history.md`: 변경 이유와 범위 기록 — 색과 병종 변경의 의도를 남김.
- `assets/data/game.json`: 조조군 병사 색을 기존 파랑 50%에서 75%로 진하게 조정 — 사용자 요청.

## 2026-11-19 조조군 채도와 장수의 검은 가죽·말

- `assets/data/game.json`: 병사 진영색은 장수색의 색상·명도를 유지하고 HSV 채도를 80%로, 장수의 테마 A와 말 몸·갈기는 절영 팔레트로 지정 — 사용자 요청.
- `internal/content/content.go`·`internal/gui/look.go`·`internal/gui/look_palette_test.go`: 진영별 장수 팔레트를 데이터로 받고 캐릭터·장비 팔레트 위에 적용하고 회귀 시험 — 조조군 장수에게 일관된 색을 적용.
- `internal/gui/uidemo_wei.go`: 조인과 기병 장수를 차례로 비추는 캡처 — 변경된 색을 게임 화면에서 확인.

## 2026-11-19 캠페인 자동실행 실패 로그

- `internal/gui/campaign_e2e_test.go`: 중단 시 마지막 실행 명령과 특성 학습 대상·학습 가능 목록·장비·부관·선행 조건을 기록 — `make e2e` 실패 원인을 확인하기 위해.
- `internal/autoplay/variety.go`·`internal/autoplay/variety_test.go`: 장비·부관이 주는 특성을 보유 및 선행 조건에 반영하고 엔진의 학습 가능 목록으로 최종 확인, 회귀 시험 추가 — 이미 가진 특성을 다시 배우려다 자동실행이 중단되는 문제를 막기 위해.

## 2026-11-19 B24 박망파: 하후돈의 직접 추격, 불은 대열 전체, 관우 중간·장비 후미

- 결정: 유인 뒤 하후돈(절영)이 조운을 직접 쫓고(`assault`) 선봉·중군이 뒤따르며, 후방(병졸 4+군량 수레 3, `loot_cart`)은 `march`로 불 구역 북쪽 자리(구역 7)에 닿는다. 불 구역(구역 6)은 길 y 9..28 전체로 늘려 대열이 길어져도 들어 있게 하고, 트리거는 `since:lure`·`at:xiahoudun:5`(깊은 곳 y 21..27)·`allat:van:6`·`allat:main:6` · 이유: 사용자 "조운이 하후돈에게 맞아가며 끌고, 불은 대열을 덮어야", `march` 모임 방식은 조운이 맞지 않음. 비율 조건 문법이 없어 그룹 구성(선봉·중군은 전원, 후방은 불 구역이 덮음)으로 대신함
- 결정: 관우는 불 구간 중간(5,19) 서쪽 숲, 장비는 후미 쪽(11,14) 동쪽 숲에 나타남(적은 남서로 진행, 후방은 북동) · 이유: 사용자 "관우는 허리, 장비는 보급과 후방"
- 시험: 기본 시험은 조운이 그냥 도망가는 한 경우(비율·조운 피해는 출력만, 불변 조건만 단언)
- 하후돈 특성 `composure`→`charge_aim` 영향: 새 설계에서 첫 추격 턴 조운 피해가 두 특성에서 같음(1311/3456)
- `assets/scenario/hero/stage24.json`, `tools/mapgen/layouts/hero/stage24gen.py`·`stage24.txt`, `internal/core/b24_bowang_test.go`

## 2026-11-18 B24 박망파를 곧은 길과 유인·화공으로 다시 설계

- 결정: 길은 화면 북동→남서로 곧은 3칸 평지(`l`, 맵 x 7..9의 y 방향), 17×42, 양옆 숲·구릉·산. 적 본대는 길 위에 처음 병력 100%·`hold`, 조운이 유인 구역(`at:zhaoyun:4`) 또는 선봉·중군이 맞으면(`hp:van<100`) `march`로 덫(구역 5)을 향함 · 이유: 사용자 "ㄱ자 길이라 불 범위 밖으로 샌다", "조운의 유인 → 하후돈·전군 추격 → 하후돈이 특정 구역에 닿으면 화공"
- 결정: 화공(`fire`)은 하후돈이 불 놓을 길(구역 6)에 있고 선봉·중군 전원이 그 안에 들었을 때(`column-in-trap`) 또는 유인 5라운드 뒤(안전장치) 발동 — 제갈량 "이때입니다", 불 6구역 순차 화염, 관우(여울 곁 숲)·장비(덫 북쪽 숲) `join`, 불 안의 조조군만(`enemy@area`) 병력 50%·혼란 2턴, 이후 전군 `flee`. 유인이 없으면 10라운드에 `assault` · 이유: 일찍 터지거나 하후돈만 앞서 불에 드는 일을 막고, 일반 AI가 유인하지 않아도 판이 끝나도록
- 결정: 하후돈에게 `Equipment`로 절영(`gale` 이동 +2)을 줌, 관우·장비는 `Reserve`, 출전은 유비·제갈량·조운(`Required`)과 선택 인원(`Max` 8)을 신야 곁 한 구역에 모음. 일기토·이전 대사·보상은 그대로
- 시험: `internal/core/b24_bowang_test.go`(스크립트 조운 유인, 조운이 3칸씩 물러나는 경우·전속력 도주 둘 다 5시드: 화공 순간 불 안 선봉·중군 18/18, 이전 병력 100%, 라운드 4). 밸런스 `-player ai -seeds 5`: 5/5 승, 8.4라운드(재설계 전 6.0, 직전 8.6), 학습형 `c24-battle` 4/4 승 10~12라운드(재설계 전 5~7, 제갈량 전사 3시드)
- `assets/scenario/hero/stage24.json`, `maps/map24.json`, `tools/mapgen/layouts/hero/stage24gen.py`·`map24.txt`·`stage24.txt`, `internal/core/b24_bowang_test.go`

## 2026-11-18 병법창 분류
- `plan/skill_tabs.md`: 병법 분류와 배치 설계 — 선택을 쉽게 하려고.
- `internal/gui/command.go`·`menu_panel.go`: 보유 병법의 분류 탭과 소모치순 목록, 확장된 창 — 많은 병법을 찾아 쓰기 쉽게.
- `assets/data/classes.json`·`internal/content/class_pools_test.go`: 궁병 특성 풀에 저격 추가 및 기대값 갱신 — 관통의 선행 특성을 습득할 수 있게.

## 2026-11-18 장비 단계(D·C·B)·고유 장비 수치·단복/제갈량 수치
- 결정 · 이유: 일반 장비를 장 단계별로 나눈다 — 1장 D(구리검·구리창·단궁·천장갑·가죽갑옷·무명옷), 2장 C(철검·철창·대궁·가죽장갑·구리갑옷·가죽옷), 3장 B(강검·강창·강궁·철장갑·철갑옷·호피복). 등급 글자는 D=1·C=2·B=3·A=4(내부 값은 숫자 그대로, 글자 표시는 GUI 몫). 적 일반 부대는 장 단계의 장비를 처음부터 입고(스폰 `Equipment`가 있으면 그것이 우선), 상점은 업(19장)부터 철 계열을 판다 · 사용자 "숫자가 레벨에 따라 다르게 느껴져 글자로", 적이 장 따라 장비가 좋아져야 한다.
- 결정 · 이유: 무도가 무기는 장갑 계열(`fist`), 방어구는 갑옷(`armor`, 무장)과 옷(`robe`, 문관·적병 계열·무도가) 두 계열이다 — 병종 `Armor`가 이미 적병 계열·무도가를 `robe`로 두고 있어 사용자의 "산적·무도가도 옷"과 맞다(어긋남 없음).
- 결정 · 이유: 2장은 17장 광릉부터, 3장은 28장부터(현재 판 없음, 2장 끝 카드 뒤) — fullstory.md가 1장은 하비 뒤 「1장 난세도래 / 끝」, 2장은 적벽 뒤 「2장 주유천하 / 끝」(연의 화용도 B27·가상 양양 B27V)로 닫는다고 하고, 3장 전투는 아직 데이터에 없다.
- `assets/data/equipment.json`: 일반 장비 18종(Line·Tier·값 추가), `iron_knuckles`·`plain_clothes` 삭제(→ `cloth_gloves`·`cotton_clothes`), `iron_sword`·`iron_spear`는 C 단계가 됨, 적로 민첩 4·특성 질풍→답파, 적토마 민첩 4, 방천화극 공격 4, 거울갑옷 방어 4, 청룡언월도 민첩 1 추가, 장팔사모 사기 1 추가 — 사용자 결정.
- `assets/data/characters.json`·`characters_story.json`·`stage02·09·14.json`·`tools/mapgen/layouts/hero/stage21gen.py`: 철검·철창·철권갑·평복 → 구리검·구리창·천장갑·무명옷 — 시작 장비는 1장 단계. `stage23.json`: 2장이라 가죽갑옷 → 구리갑옷(철창은 C 그대로).
- `assets/data/game.json`(`Rules.GearTiers`), `internal/content/content.go`·`spawn.go`·`scenario.go`·`validate.go`: 단계 표, `Equipment.Line/Tier`, `Stage.GearTier`(전투 노드의 장 번호에서), `GearAt`·`GearTierOf`·`GearTierAt`, 계열마다 모든 단계가 있는지 검사 — 스폰마다 덮어쓰지 않고 한 곳에서 장 단계를 정하려고.
- `internal/core/engine.go`·`growth.go`·`gear_tier_test.go`·`battle_goals_test.go`: 적·AI 병력은 스폰 `Equipment`가 없으면 스테이지 단계로 바꿔 입고, 새 합류 장수는 합류 전투의 단계로 입음 — 장 규칙 적용·시험.
- `assets/data/shops.json`(`weapons` 1단계·`weapons_iron` 2단계), `explore19_ye.json`(대장간 → `weapons_iron`): 철 계열은 업부터 판매 — 사용자 결정.
- `internal/content/explore.go`(`Shop.Mark`), `internal/gui/walkmap.go`(`plateHot`)·`explore.go`: 상점 단위로 안내 판 색을 정한다. `weapons_iron`만 빨강(업), 다른 상점은 노랑 그대로 — 사용자 "업에서만 빨강, 다음 스테이지는 다시 주황".
- `assets/data/characters_story.json`: 단복 지력 97 → 93, 제갈량 특성 화계·화계강화·팔진도·허실·확산 → 팔진도·허실·심모·귀모(`Learn`도 같게) — 사용자 결정.
- `docs/data-item.md`·`data-character.md`·`balance-battle.md`: 위 사실에 맞춤.

## 2026-11-18 시나리오 30장 독립 평가와 HTML 보고서
- `output/chapters/ch*.md`: `make scenario-doc`로 정규 27장·분기 3장 대본 재생성 — 현재 구현 상태의 대본만 읽는 독립 평가의 입력을 고정.
- `output/eval/2026-11-18_193445/A.jsonl`·`B.jsonl`·`C.jsonl`: 서브에이전트 셋이 대본·연출, 플레이어 경험, 전투 설계를 각 3개 기준으로 장마다 평가 — 장별 9개 점수와 구체적 노드·이벤트에 근거한 개선 의견 확보. Sonnet 선택이 불가능하여 기본 모델을 사용한 차이를 기록.
- 같은 폴더의 `metadata.json`·`sources.json`·`report-plan.md`: 실행 시점·모델 차이·대본 SHA-256과 보고서 작성 계획 기록 — 이전 평가를 덮어쓰지 않고 입력과 절차를 확인할 수 있게 함.
- 같은 폴더의 `build_report.py`·`results.json`·`index.html`: 90개 평가의 장 ID·점수 범위·합계와 입력 해시를 검증하고 단일 HTML 작성(누적 막대·추이·기준 평균, 점수표·기본 펼침 코멘트, 상하위·경향·한계, 검색·정렬·테마) — 평균 57.3/90과 수정 검토 우선순위를 확인. 탐험 호출 본문 누락·일기토 화자 표기는 게임 결함으로 단정하지 않도록 한계를 명시.
- 같은 폴더의 `browser-validation.json`·`preview-desktop.png`·`preview-charts.png`·`preview-table-dark.png`·`preview-mobile.png`·`preview-mobile-table.png`: 실제 Chrome에서 그래프 툴팁·검색·정렬·접기·장 이동·라이트/다크·모바일 넘침과 자바스크립트 오류·외부 요청 부재를 확인하고 캡처 — 산출물을 화면으로 검증. 게임 코드·데이터는 수정하지 않음.

## 2026-11-18 GUI·시스템 넷: 배 이동 모션, 장면 카메라 허용 영역, 장수 진영색, 장비 등급 글자
- 결정 · 이유(배 이동, R-17a): 물 칸에서는 걷지 않고 배에 서서 배와 함께 가고, 땅↔물 걸음에서도 배가 보여야 한다(사용자: "스르륵 이동", "걸어 나올 때 배가 안 나온다"). 배는 아래로 가라앉는 정도의 알파가 아니라 물 칸에 놓인 것으로 보고, 걸음 경계에서 유닛과 배의 자리를 따로 계산한다.
- `internal/gui/field_water.go`·`field.go`: `boat`가 `afloat{name, k, dx, dy, cu, cv, walks}`를 돌려줌 — 땅→물이면 배가 물 칸에 먼저 나타나 있고(걷는 동안 걷기 프레임), 물→땅이면 물 칸에 남은 배가 유닛이 멀어지며 가라앉음; `drawAfloat`가 배와 승조원을 따로 그리고(걸어 나가는 유닛은 땅 가림에 잘리지 않게 뒤에 그림), 그림자도 배 자리를 따름; `pose`는 물 위에서 걷기 대신 정지 — 걸어 들어올 때 배가 안 나오던 것과 물 위에서 걷는 모습을 막음
- 결정 · 이유(장면 카메라, R-25): 장면 카메라가 말하는 사람·걷는 사람을 따라 너무 자주 움직였다(사용자). 대상이 화면 가운데 허용 영역을 벗어난 축만 그 대상으로 맞추고, 안이면 그대로 둔다. `Cam`·`CamAt`·`Follow`는 연출 의도라 그대로 따른다. 영역 기본 50%×50%, debug 설정에서 20~80%.
- `internal/gui/scene.go`(`keepInView`, `zoneHeld`)·`internal/storage/storage.go`(`CamZoneW`·`CamZoneH`·`CamZonePcts`·`Settings.CamZone`, 검증)·`internal/gui/windows.go`(debug 설정 `장면 카메라 가로·세로` 두 줄, 창 높이 +128): 허용 영역 규칙 — 옛 규칙은 화면 가장자리 근처에서만 움직였으나 벗어나면 가장자리까지만 당겨 곧 또 움직였다; 벗어나면 그 자리를 새 기준으로 삼아 연이은 대사에서 되돌아가지 않게 함
- 결정 · 이유(진영색, R-24): 적 장수가 병력에 묻혀 알아보기 힘들다(사용자). 병력과 장수를 다른 색으로: 오 병력 빨강·장수 주황, 원 병력 주황·장수 노랑, 황건 병력 노랑·장수 흰노랑, 위 병력 파랑·장수 보라, 촉 그대로.
- `internal/content/content.go`·`validate.go`(`Faction.OfficerColors`, 선택·세 벌)·`assets/data/game.json`(오·원·황건·위)·`internal/gui/look.go`(`officerColor`·`unitColor`·`palette`, 이름 있는 인물과 직급 officer·commander·boss 템플릿이 장수색)·`internal/gui/view.go`: 전투 유닛 팔레트 선택. 황건 병력 색이 주황 기운에서 노랑으로, 원소 병력은 노랑에서 주황으로 바뀜. 첫 배색은 B02에서 황건 병력과 손견 장수의 중간색 거리가 66이라 오 장수를 붉은 주황으로 당김(거리 100).
- `internal/content/faction_colors_test.go`: 같은 스테이지에 나오는 진영·역할끼리 중간색 거리가 60보다 큰지 보고, 겹침이 위험한 쌍(오 장수·원 병력, 원 장수·황건 병력)이 함께 나오는 스테이지를 로그로 냄(현재 없음)
- 장비 등급 글자(C4): `bonusGrade`·`bonusText`가 11-01(70007eb)에 이미 D·C·B·A(5는 S)로 모든 장비 보너스 화면에 적용되어 있고 `equipment_window_test.go`가 변환을 시험한다. 이번에는 추가 변경 없음.

## 2026-11-18 22~27장 검토 수정(대사·호칭·서서 퇴장)
- 결정 · 이유: 22~27장 구현 검토의 이야기 어긋남을 고친다. 자세한 선택지는 `plan/_decision_22_27.md`의 [검토 수정] 항목.
- `assets/scenario/hero/story26.json`: `c26-c-path` 갈래와 `c26-c07n`(빠른 길을 고르지 않은 판의 탄식), `c26-leave-xushu`를 당양 마을 장면 앞으로(B26에 서서가 나가지 않게), 조운의 청홍검 줄을 "주공께 가져가겠다"로 — 다재다능이 없으면 검을 차지 못하므로
- `assets/scenario/hero/story25v.json`: 관우가 주창을 "창아"라 부르던 것 빼기, 유비 "자룡이 맡아 두게"(청홍검)
- `assets/scenario/hero/story27v.json`: 양양 성문에 없던 관우 대신 장비가 "지난달 화살 받던 성"을 말함
- `assets/scenario/hero/story22.json`·`story26v.json`·`stage27v.json`: 손건·곽준·유기가 유표를 자(경승)로 부르던 것을 사군·돌아가신 주공·형주목으로
- `assets/scenario/hero/stage25v.json`: 유비가 문빙을 "문중업" 대신 "문 장군"으로
- `assets/scenario/hero/story27.json`: 시상 첫머리 노숙의 제갈량 소개 `c27-b00`
- `assets/scenario/hero/stage27.json`: 화용도 장비 대 허저 일기토 대사가 신야 일기토를 전제하지 않게
- `assets/scenes/ch25v.json`(주창을 `party:zhoucang`일 때 세워 함께 퇴장)·`ch26.json`(`c26-c07n`)·`ch27.json`(`c27-b00`)·`ch27v.json`(장비 비트, 유비가 장비를 봄)

## 2026-11-17 장면 배치 검사 바로잡기와 소품에 겹친 배역 옮기기
- `.claude/skills/scene-staging/check_scenes.py`: 걸을 수 있는 바닥 글자를 `scene.json`의 `walkable`에서 읽음(돗자리 `M` 등이 빠져 있었다), 색 객체로 끝나는 맵 물체에서 멈추던 것 고침, 납작한 소품(`field_bare`·`puddle`·`rubble`)은 밟는 땅으로, 작은 칸 가운데 선 배역은 같은 작은 칸의 소품에만 걸리게(탁자 옆 작은 칸은 괜찮다) — 그동안 검사가 중간에 멈춰 22건이 묻혀 있었고, 그 가운데 9건은 잘못 걸린 것이었다.
- 소품과 같은 칸에 서 있던 배역 13명을 한 칸(작은 칸 장면은 반 칸) 옮김: `ch02` 하후돈(군기), `ch05` 객잔의 장비·유비·조조와 낙양 궁의 서량병(등롱), `ch11` 조운, `ch12` 손건·주검, `ch13` 피난민 둘(모닥불·방문), `ch14` 진등(깃발), `c14-e-sword`의 미축·유비. 하후돈·조조의 퇴장 길도 고쳐 소품을 지나지 않게 했다.
- `internal/gui/explore_test.go`: 조운 합류 테스트가 지도 데모(모든 장수가 명단에 있음) 대신 실제 캠페인 데이터로 돌게 함 — 이미 있는 장수의 합류를 건너뛰는 엔진 규칙 뒤로 조운이 합류 전부터 파티에 있어서 실패했다.

## 2026-11-17 19장 연진: 문추의 최후를 이야기 장면으로
- 결정 · 이유: 안량 다음 문추의 죽음을 전령의 보고가 아니라 유비가 언덕 위 후군에서 직접 보는 장면으로 만든다(사용자 연출). 원소가 유비를 문추와 함께 내보내고(S#3 끝·S#4 전령), 연진에서 곧장 관청 S#5로 가서 원소가 "그대 눈으로 보았지?"라고 묻는다. 틀린 선택지는 "멀어서 똑똑히 보지 못했습니다". 관우는 유비를 보지 못한 채 문추를 돌아보며 끝난다(진진의 편지가 살도록).
- `tools/scene_maps/yanjin.py`, `assets/graphics/maps/S_yanjin.json`: 연진 강가(언덕·평지·길·버려진 수레와 재물)
- `assets/scenario/hero/story19.json`: 연진 노드 `c19-yj`~`c19-yj13`, S#3 끝·S#4 전령 대사, S#5 대사와 선택지, `c19-mizhu-back` 지움(거리로 돌아가지 않고 연진으로); `explore19_ye.json`: 걸음 4의 관청·거처 입구 지움(이제 지나지 않는다)
- `assets/scenes/ch19.json`: `c19-yj` 연출(스크래치 스크립트로 생성 — 재물 줍는 하마 기병, 휘하 기병의 습격, 달리며 네 번 베기, 뒤쫓아 베기), S#5 곽도 줄
- `internal/gui/scene_strike.go` 외: 장면 `Strike`(동작·막기·밀림·흙먼지·크리티컬 번쩍임, 달리며 치기, `Through`), 이동 `Ease`(line/in/out), `Dead`(잿빛), 엑스트라의 칼은 화면을 번쩍이지 않음, 칸을 넘을 때의 지체와 휘두르기 시작 칸의 감속 제거, 장면 배역의 `Pose: exhausted`는 첫 프레임에 멈춤(15장 한 명에도 적용)
- 새 도트: 관우 `cleave`·`slash_l`·`slash_r`, 친위대 `brace`, 빈 경기병 말 `light_cavalry_horse`; 4판에서 만든 `royal_guard_horse`·`fallen_royal_guard`는 지금 쓰지 않는다
- `internal/gui/uidemo_scenenode.go`: 장면 녹화가 그 노드 앞의 `set` 깃발을 세우고 시작(17장 뒤의 2단계 초상 등이 녹화에도 보이게)

## 2026-11-17 자동 플레이 AI 학습 결과 종합
- `docs/autoplay-learning-summary.md`: 규칙·탐색 자동실행부터 모방/PPO·성공 재학습·20전투 무패 완주까지의 구현과 실험, 미사용 시드 성능·1탄 경험치 비교·데이터 버전·GUI 검증 한계·근거 파일 정리 — 흩어진 기록을 Markdown 한 파일에서 읽고, 당시 20전투 성과를 현재 B21/최신 규칙의 검증 결과로 오해하지 않게 하려고. 학습은 재개하지 않음.

## 2026-11-17 21장 여남: 성 맵·탐험·장면 연출
- 결정 · 이유: 여남성은 신도성 배치를 반 바퀴 돌려 만든다(사용자: 제작 비용을 줄이자, 배치만 180도). 돌린 그대로는 관청이 큰길을 등지고 버드나무가 집을 가려, 관청을 돌마당 동북쪽으로 올리고 성벽에 붙은 기와집을 우물 옆으로 옮겼다. 성 밖은 황무지가 아니라 풀밭 평지(사용자).
- `tools/scene_maps/runan.py`, `assets/graphics/maps/S_runan.json`: 여남성 맵(북문 (17, −1), 큰길 u 15~18, 가로길 v 11~13, 관청 (21, 20)과 마당)
- `assets/scenario/hero/explore21.json`(`tools/mapgen/layouts/hero/stage21gen.py`가 씀): 여남성 탐험 — 관도 소문을 말하는 주민, 악진의 거울갑옷 소문을 말하는 유벽의 군사, 아군 여섯의 한마디, 관우의 "관청으로 돌아가시겠습니까?"가 S#2로 넘긴다. 상점 인물은 대사를 못 가져 주점은 점원이 팔고 주인은 소문만 말한다
- `tools/scene_maps/ch21_scenes.py`, `assets/scenes/ch21.json`: S#1·S#2 관청(`S_zhuo_office`), S#3 북문 안 밤(`S_runan`; 문지기는 달아난다), S#4 남쪽 길 새벽(`S_road`; 여남성 맵을 다시 쓰면 같은 성 안으로 보여서). 관우의 무릎 꿇기는 뺐다(사용자)
- `assets/data/characters_story.json`: 악진 기본 갑옷 거울갑옷(B12부터 입고 나온다), 기령 기본 무기 삼첨도(B14부터 든다; `stage17.json`의 따로 적은 장비는 지움)

## 2026-11-17 거울갑옷(B21 부목표 2 보상)와 원거리 피해 감소 합산
- 결정 · 이유: 악진을 물리친 보상으로 갑옷을 준다(그동안 갑옷·활 보상이 없었다). 장비가 `ranged_ward`(원거리피해감소) 특성을 그대로 달면, 특성은 id로 합쳐지므로 그 특성을 배운 장수(중보병 계열)는 30%를 한 번만 받는다. 사용자: 합산돼야 하고 갑옷은 50%로 세게. 그래서 갑옷은 같은 효과 키를 가진 전용 특성을 단다 — 효과 키가 같은 서로 다른 특성은 더해진다(30+50=80%).
- `assets/data/traits.json`: `mirror_plate` 거울(`ranged_ward` 0.5, 비용 0, 장비 고유); `assets/data/equipment.json`: `mirror_armor` 거울갑옷(방어 +2·병력 +1, 특성 거울, 아이콘 `mirror`)
- `internal/core/combat.go`: 원거리 피해 감소 합을 1로 자름 — 더해도 피해가 음수가 되지 않게; `internal/core/guard_traits_test.go`: 두 특성 합산 검사
- `tools/spritetool/assets/ver5-ui`(`item_mirror`, 원화 `sources/item_mirror.png`): 거울판 둘이 큰 검은 흉갑 — 첫 원화(찰갑·붉은 매듭)는 도트로 줄이면 거울판이 뭉개져 단순한 구도로 다시 그림
- `internal/core/engine.go`(`once`): 전투의 합류 이벤트로 이미 돌아온 장수는 스토리 `join`이 말없이 지나감; `story21.json`: 전투 뒤 손건·관우·관평·주창·장비·진도·번궁 `join` — 그들이 나타나기 전에 전투가 끝나면 영영 빠져 있던 것을 막음; `internal/core/api.go`: 마지막 전투 뒤(`complete`)에는 출전 인원 상한을 검사하지 않음

## 2026-11-16 문관 AI의 책략 선호를 병종으로, 상태이상치료·대각성
- 결정 · 이유: 우이(B14)의 진궁(군사)이 소보급만 되풀이했다. 원인 두 가지 — ① 문관이 이동할 칸을 근접 기본 공격이 닿는지로만 골라 책략 사거리(3~4칸) 안으로 들어갈 칸을 따로 치지 않았고, ② 회복 점수(회복량×0.9, 적 ×0.25)가 조금만 다친 아군에게도 수백 점이 나와(병력 2000대라 소보급 한 번이 1000 넘게 찬다) 다가서기(칸당 3점, 칠 칸 40점대)를 늘 이겼다. 그래서 책략이 안 닿는 자리에 선 채 매 차례 소보급을 썼다. 사용자: 참모·군사는 지형에 맞는 화계·수계·지계, 세객·종횡가는 디버프·상태이상(독연·봉쇄), 방술사·선술사는 소보급·각성을 우선, 각성을 주는 특성이 없다.
- `assets/data/classes.json`: 문관 병종에 `Prefer` — 참모·군사·도독 `magic`, 세객·종횡가 `status`, 방술사·선술사 `heal`; 방술사 풀과 방술사·선술사 계획(Lv12)에 `status_cure` — 선호가 인물이 아니라 갈래를 따르게
- `internal/content/content.go`·`validate.go`: `Class.Prefer`(magic·status·heal만) 추가, `Character.Prefer` 삭제; `assets/data/characters_story.json`: 곽도의 `Prefer` 삭제(종횡가라 병종이 status) — 같은 뜻을 두 곳에 두지 않게
- `assets/data/traits.json`: 새 특성 `status_cure` 상태이상치료(책략·회복, 500, 선행 구휼) — 각성을 여는 전용 특성. 이름은 상태이상연장처럼 효과가 읽히게
- `assets/data/skills.json`: 각성 `Requires` 구휼+구휼강화 → 구휼+상태이상치료, 새 책략 `great_awaken` 대각성(회복, 십자, MP 60, 명중 100, 사거리 0~3, `Effect: cure`, 구휼+상태이상치료+구휼확산) — 원군(소보급의 십자판)과 같은 꼴. 그림은 각성처럼 회복 효과
- `internal/ai/ai.go`: 선호는 병종 `Prefer`로. `magic` 공격 책략 ×1.5·상태 ×0.5, `status` 상태 ×3(공격 책략 금지는 이번 차례 아직 안 걸린 적에게 닿는 상태 책략이 있을 때만 — 모두 걸려 있으면 화계를 쓴다), `heal` 회복·해제 +50·해제 ×2. 회복(`mend`)은 대상이 1/4 이상 깎였을 때만(`magic`·`status`는 절반 아래 + 이번 차례 공격·상태 책략이 닿는 적이 없을 때만). 해제(`relieve`)는 아군의 해로운 상태가 남은 차례에 빼앗는 것을 상태 책략과 같은 `burden`으로 침(전에는 −5점이라 AI가 각성을 안 썼다). 문관은 쓸 수 있는 공격·상태 책략이 적에게 닿는 칸을 칠 칸처럼 침(`offense`, `approach`). 지형 속성은 미리보기 피해에 이미 들어 있어(`ElementTerrain`) 물가에선 탁류를 고른다 — 진궁이 책략 사거리로 걸어 들어가 공격 책략을 쓰고, 회복은 정말 필요할 때만
- `internal/core/api.go`: `CanCastFrom(id, skill, from, x, y)` — AI가 이동 후보 칸에서 책략이 닿는지 묻게
- `internal/ai/caster_test.go`(새): 참모가 닿는 영웅을 태움·책략 칸으로 걸어감, 방술사가 1/4 깎인 아군 회복·살짝 다친 아군은 안 함, 혼란 걸린 아군 해제·상태이상 없으면 안 함; `route_test.go`: 상태 선호를 병종으로
- `cmd/_balance/main.go`: `-acts 이름,…`(또는 all) — 그 유닛의 행동(이동·대기·책략과 대상)을 줄마다 찍음, AI 행동 확인용
- 측정(`_balance -player ai -seeds 10`, 전→후): B14 3/10→3/10(진궁 소보급 8회 → 소보급 4회·초열 1회; 여포군 등장 직후 퇴각 목표라 대부분 진궁이 닿기 전에 끝남), B09 0/10→0/10, B19 9/10→7/10(곽도 등이 걸 데 없을 때 화계를 씀), B16 2/10→0/10. B14에서 여포군이 오면 플레이어가 기다리게 한 임시 확인(시드 1~5, 12라운드): 진궁 소보급 10회였던 시드 3이 8회 — 이 시드는 강 건너라 책략이 닿는 칸이 없어 절반 아래 아군을 고침, 다른 시드는 낙석·탁류만
- 영향받는 문서: `docs/logic-traits.md`(회복 계통 표, 방술사 풀·계획, 특성 수 145, AI 선호), `docs/balance-battle.md`(각성·대각성), `docs/system-architecture.md`(AI 절)

## 2026-11-16 장수 상세 카드가 좁은 화면에서 겹치지 않게
- `internal/gui/officer_cards.go`(`officerEquipment`, `gearPiece`·`gearLines`, `statsCard`, `statBars`): 장비 탭 슬롯 카드의 아이콘을 카드 너비의 16%(40~64)로, 이름은 줄 너비로 자르고 종류는 남는 자리에만, 능력 등급·장비 특성은 줄 끝(바꾸기 옆이면 그 앞)에서 줄바꿈해 흐르게 — 큰 특성 칩이 안 들어가면 작은 칩, 그래도 안 되면 바꾸기를 카드 아래로 내려 윗줄이 카드 너비를 다 쓰게. 열전 탭 능력 카드는 옆 꼭짓점 이름(실제 글자 너비)이 육각형과 안 겹칠 반지름이 40 아래면 장비 탭 "장비로 오른 능력"과 같은 막대(능력값, 오른쪽에 원 능력치)로 — 폰에서 등급 칩·특성 칩이 바꾸기를 덮고 육각형과 이름이 겹친다는 사용자 보고(11-16), 글자는 못 줄이니 아이콘과 배치가 비율로 줄게
- `internal/gui/uidemo_officercards.go`(새 데모 `officercards`): 출전 준비·부대 창에서 군주에게 병종이 들 수 있는 등급·특성 많은 장비를 입혀 열전·장비 탭을 보여 줌 — 폰 크기 캡처로 겹침 확인용

## 2026-11-16 혼란은 모든 대응을 막고, 만능약 판매
- `tools/spritetool/assets/ver5-status/pixels.json`·`settings.json`, `assets/graphics/status/icons.png`: 바 밑 상태 아이콘(9×9)을 머리 위 공전 표시와 같은 그림으로 — 혼란 노란 물음표, 봉격 칼·봉책 부채·속박 부츠 위 빨간 X(독은 그대로). 사용자: "새 아이콘이 더 직관적이다"(11-16). 같은 상태가 두 그림으로 보이지 않게
- `assets/data/skills.json`·`docs/balance-battle.md`: 봉책·독연·봉쇄·봉격 `Hit` 75→60, 독무 65→50 — 사용자 지시(11-16, "60,50 정도로"를 단일 60·범위 50으로 읽음). `assets/data/characters_story.json`: 진궁 허실(`feint`, 모든 책략 필중)→반계(`spell_reflect`) — 혼란이 강해진 뒤 필중 혼란이 지나쳐서, 사용자가 반계만 고름(역계는 반계 위 단계라 주지 않음)
- `internal/core/combat.go`·`rules.go`·`engine.go`·`api.go`(`confused`, `cure`), `internal/core/confusion_test.go`: 혼란 중인 유닛은 이동·병법에 더해 도구를 못 쓰고, 반격(반격 태세·응징 포함)·원호·호위·반사·역계·경계도 하지 않는다 — 혼란 걸린 관우가 반격에 성공하는 것을 본 사용자 결정(11-16): "혼란은 반격/도구사용/방어/원호/수호 등 모든 걸 막게. 그만큼 강력한 거지." 예전 "반격 무효 특성 금지"는 반격이 특성이던 때의 규칙이라 지금은 해당하지 않음(사용자). 성공률은 `assets/data/skills.json`·`docs/balance-battle.md`에서 혼란 `Hit` 70→40, 대혼란 65→35(사용자 A안 승낙 11-16: 관우 상대 봉기 혼란 54%→24%). 성공률은 기본값 + (시전자 운 − 대상 운)×0.5 그대로
- `internal/content/vocab.go`·`validate.go`(`ItemCure`), `assets/data/items.json`(`cure_all` 만능약 300, 해로운 상태 전부 해제), `internal/gui/player.go`·`battle_log.go`(상태 회복 표시), `assets/data/shops.json`(`tools_cure` = 도구점 + 만능약, 북해·서주·허도·업 도구점에도 추가), `assets/scenario/hero/explore08·09·11·11_camp.json`(도구점 `tools`→`tools_cure`): 평원(8장)부터 만능약을 판다 — 사용자 지시. 1·2장 도구점은 그대로

## 2026-11-15 호로관 출진 대화 연결 세 안
- `docs/story-ch06-camp-options.html`: 손견의 고정도 대목 뒤 진영 마당에서 조조·원술의 신경전, 여포 급보, 원소의 선봉 물색, 원술의 되받기와 유비의 수락을 중간 암전 없이 잇는 A(칭찬을 되돌리기)·B(군량 수레와 가벼운 웃음)·C(선봉과 지원 약속) 비교 대본 — 끊기는 두 장면을 같은 사건의 인과로 연결하자는 사용자 제안을 선택 가능한 세 결로 다듬으려고. 정사 손견전·연의 5회 대조와 새 각색의 범위, 조건부 고정도·후속 탐험 대사·등장/시선 메모 포함. 게임 대사와 장면 데이터는 선택 후 반영.
- `reports/story-ch06-camp/options.png`: 비교 HTML의 브라우저 캡처 확인 — 세 판의 열 배치·본문·연출 메모를 함께 읽을 수 있게 하려고.

## 2026-11-15 반동탁연합 원소와 화로 겹침
- `docs/plan-coalition-yuanshao-placement.md`·`assets/scenario/hero/explore06.json`: 화로와 같던 원소의 작은 칸 `(37,38)`을 5장과 같은 빈 자리 `(40,40)`으로 이동, `SE` 방향 유지 — 6장 연합 진영에서 몸이 불과 겹치던 문제를 원본 맵을 바꾸지 않고 고치려고.
- 검증: `TestExplorePeopleApart/explore06/camp`·`TestExploreAreasCanBeWalked/explore06/camp` 통과. `reports/uidemo/coalition-yuanshao-before/`·`coalition-yuanshao-after/`의 140프레임 게임 PNG에서 화로·원소 분리와 주변 인물/이름표 간격 확인 — 정상 탐험에서 말 걸러 갈 수 있고 불에 서 있지 않게 하려고.

## 2026-11-15 승인·안내 확인 시 취소음 제거
- `docs/plan-confirm-feedback.md`·`internal/gui/game.go`·`windows.go`: 승인 처리 중 창 정리는 무음, 작업 자체 효과음 우선·없으면 `ok` 한 번, 실패음이 나면 확인음 생략; 목표·레벨업·승급·특성 안내 확인도 `ok` — 긍정 동작에서 창이 닫혔다는 이유로 취소음이 함께 나지 않게 하려고. 일반 취소와 획득 위 설명 닫기는 `close` 유지.
- `internal/gui/sound_test.go`·`sound_audit_test.go`: 자체 효과음 전/후 중첩 창 정리·단순 승인·거부·이후 취소·다섯 종류 안내 확인 검사, 조사 시험도 공통 승인 함수를 호출 — 정상 소리는 한 번만 나고 승인 범위 밖의 취소음까지 사라지지 않게 하려고.
- `docs/audit-denied-sound.md`·`reports/uidemo/confirmation-after/`: 조사 당시 기록과 후속 수정 구분, 실제 `sound-audit` 게임 캡처 및 효과음 기록 — 210프레임 질문 승인·330프레임 목표 확인의 `close → ok`를 확인하려고. 관련 회귀 검사와 `go vet ./internal/gui` 통과.
- 검증: `go test ./internal/gui -count=1` 전체 통과 — 승인/취소·중첩 창·안내 확인 변경이 기존 GUI 흐름을 깨뜨리지 않는지 확인하려고.

## 2026-11-15 하비 미씨 저택 A안과 미축 자리 적용
- `docs/plan-xiapi-manor-a.md`: 선택한 A안의 대문·생성 원본·NPC 배치 및 검증 범위 설계 — 새 출입구에 맞춰 사람 자리도 함께 정하려고.
- `tools/scene_maps/xiapi_town.py`·`assets/graphics/maps/S_xiapi.json`: 대문을 장터 쪽 `(13,34)`로 옮기고 안채·별당·나무·등·깃발과 포석을 A안대로 재배치 — 저택 부지는 유지하며 성벽 사이 골목으로 들어가던 인상을 고치려고. 생성 결과가 선택한 `reports/xiapi-manor-options/a.json`과 같은 구성임을 대조.
- `assets/scenario/hero/explore18.json`: 미축을 옛 대문 앞 `(7,39)`에서 새 문 옆 `(16,35)`로 이동, 장터 쪽을 보는 `NE` 방향 명시 — 출입구와 연결길을 비워 두면서 저택 앞에서 플레이어를 맞게 하려고. 주변 NPC와 대사는 유지.
- 검증: 하비 탐험 접근성·NPC/이름표 간격, 건물 출입구 이름표, 장면 렌더 계획 기존 시험 통과. `reports/uidemo/xiapi-manor-a/`의 실제 탐험 데모 1800프레임에서 북문→미축 대화→새 대문 앞 접근 캡처 — 새 문 주변의 통행·인물 가림·마주 보는 방향을 확인하려고. 탐험은 기존 문 경계 규칙을 유지한다.

## 2026-11-15 잘못 누름·취소 효과음 전수 조사
- `docs/plan-denied-sound-audit.md`·`docs/audit-denied-sound.md`: 거부음 직접 재생 2곳·빨간 알림 20곳·취소음 원본 직접 재생 4곳의 조건과 상위 경로, 정상 거부·내부 오류·확인 피드백 구분 및 검증 한계 — 다른 장에서도 정상 진행 중 같은 소리가 나는지 전체 호출 경로를 조사해 달라는 요청에 답하려고.
- `internal/gui/sound_audit_test.go`: 명시적으로 켜는 조사 시험, 실제 클릭 처리의 효과음 순서·안내 확인음·89개 탐험 영역의 712개 방향 기록·151개 출구의 1,208개 명령·19개 출진 질문의 네 기준 화면 76개 배치·21개 일기토 열기 검사 — 3장 방향 오류와 같은 경로를 현재 전체 탐험 데이터에서 확인하고 관찰된 동작을 회귀 요구사항과 구분하려고.
- `internal/gui/uidemo_soundaudit.go`: `sound-audit` 데모에서 실제 비활성 메뉴·확인 질문·목표 안내 입력과 게임 캡처 — 비활성 메뉴의 `ui-denied`+`ui-select` 중복 및 정상 승인·안내 확인의 취소음 `close` 사용을 화면과 효과음 기록으로 재현하려고. 게임의 효과음 동작은 이번 조사에서 변경하지 않음.
- `reports/sfx-audit/static.json`·`runtime.txt`·`regression.txt`·`capture/`: 정적 위치 목록·조사 시험·관련 회귀 시험·실제 PNG 및 효과음 요청 기록 — 조사 결과의 근거와 반복 실행 절차를 남기려고. 조사 시험·관련 core/gui 회귀 시험·`go vet ./internal/gui` 통과.

## 2026-11-15 3장 조조 저택 대화 종료 오류음
- `docs/plan-explore-facing-sound.md`: 원인·수정 범위·검증 설계 — 하진 회상 뒤 저택 대화가 끝나면 잘못 누름 효과음이 난다는 제보를 정상 탐험 경로로 재현하고 수정 범위를 정하려고.
- `internal/core/explore.go`: 탐험 `walk` 명령의 허용 방향을 8방향으로 확장 — 마지막 대사에서 장비를 보는 유비의 `E` 방향을 위치와 함께 저장할 때 `InvalidFace` 오류와 `ui-denied`가 나던 원인을 고치고 실제 방향을 저장·복원하려고.
- `internal/core/explore_test.go`: 8방향 위치 기록·저장 복원·이벤트 출구 통과와 잘못된 방향 거부 검사 — 장면 자동 회전과 탐험 이동의 방향이 모두 기록되면서 유효하지 않은 값은 계속 거부되게 하려고.
- `internal/gui/explore_test.go`: 실제 `c03-m6`의 회전·암전·탐험 복귀·위치 기록 회귀 검사 — 정상 복귀에 오류 알림과 효과음이 없고 유비의 위치·방향이 함께 남게 하려고. 수정 전 검사 실패와 실제 탐험 데모 4980프레임의 `ui-denied`로 원인 재현.
- 검증: `go test ./internal/core ./internal/gui -count=1`·`go vet ./internal/core ./internal/gui` 통과. `reports/uidemo/ch03-mansion-before/`·`ch03-mansion-after/`의 같은 탐험 경로 효과음 대조에서 `4980 ui-denied`만 제거되고 나머지 효과음은 일치. 수정 후 4900·5040프레임 PNG로 마지막 대사와 탐험 복귀 화면 확인 — 오류음을 감추지 않고 정상 위치 기록으로 해결됐는지 확인하려고.

## 2026-11-15 하비 미씨 저택 재배치 제안
- `reports/xiapi-manor-options/plan.md`·`render.mjs`·`current.json`·`a.json`·`b.json`·`c.json`: 현행과 장터 쪽 대문·부지 이격과 진입마당·남서 대문과 넓은 앞길의 세 후보, 기존 `_scene` 미리보기와 같은 렌더 계획을 쓰는 재생성 절차 — 남서 모서리의 비좁은 인상을 고칠 안을 게임 맵에 반영하기 전에 실제 그림으로 비교하려고.
- `reports/xiapi-manor-options/index.html`·`comparison.png`·`current-proposal.png`·`a-proposal.png`·`b-proposal.png`·`c-proposal.png`·`*-map.png`: 기존 건물·담·나무를 같은 시점/배율로 렌더한 자립형 HTML, 접근 방향 표시와 전체/후보별 브라우저 캡처 — 대문 방향·성벽과의 간격·문 앞 여유를 함께 판단하게 하려고. B안 추천은 제안이며 원본 맵·그림·탐험 인물·대사는 수정하지 않음.
- `reports/xiapi-manor-options/checks.json`: 현행과 세 후보의 장터↔안마당 보행 연결, 건물/담 겹침 0건, 원본 맵 SHA-256 확인 — C안의 담에 닿던 노점을 옮기고 도달 가능한 후보만 제시하려고. 채택 후 탐험 인물의 위치·방향과 카메라는 별도로 맞춘다.

## 2026-11-15 무기 획득 확인 효과음
- `docs/plan-acquire-confirm-sound.md`: 원인·수정 범위·검증 설계 — 첫 전투 뒤 두 무기를 받는 과정에서 취소음처럼 들리는 소리를 추적하고 확인과 설명 창 닫기를 구분하려고.
- `internal/gui/windows.go`: 획득 카드 확인은 `ok`, 장비·특성 설명 창 닫기는 기존 `close` 재생 — 정상 획득 확인에 취소음 원본이 울리지 않게 하려고.
- `internal/gui/acquire_test.go`: 실제 대장간 노드의 청룡언월도·장팔사모 지급 및 중첩 창 닫기/확인 효과음 회귀 검사 — 연속 획득과 설명 창의 소리를 함께 검증하려고.
- `internal/gui/uidemo_acquire.go`: 대장간에서 두 무기를 차례로 받는 `smith-gifts` 데모 — 실제 게임 화면과 효과음 기록으로 재현하려고.
- 검증: `go test ./internal/gui -count=1`·`go vet ./internal/gui` 통과. `reports/uidemo/smith-gifts/`의 두 무기 획득 및 대사 복귀 PNG 확인, `reports/uidemo/smith-gifts-sfx.txt`의 `acquire → ok → acquire → ok` 확인 — 두 번째 무기도 취소/거부음 없이 확인되도록.

## 2026-11-15 일기토 감상·맵 목록과 에디터 선택 창 스크롤
- `docs/plan-scrollable-browsers.md`: 고정 좌표 목록의 범위·입력 경로·기존 편집 캔버스 보존과 검증 설계 — 화면 밖으로 밀린 항목에 접근할 수 없다는 사용자 요청을 고치기 전에 영향 범위를 정하려고.
- `internal/gui/browser.go`·`duel_gallery.go`·`editor.go`·`skin.go`·`game.go`: 두 목록을 UI 배율에 맞는 판과 공통 스크롤 목록으로 교체, 제목·개수·하단 닫기 고정, 독립 화면의 목록 입력 연결·매 프레임 휠 영역 갱신·복귀 시 위치 보존 — 일기토 21개·맵 20개 모두 화면 밖으로 잘리지 않고 선택되게 하려고.
- `internal/gui/editor_ui.go`: 장수·병종·특성·장비·일기토 편집을 공통 스크롤 목록으로, 하단 닫기·배치된 장수 표시·필터/검색 변경 시 처음으로 이동, 서생 계열 병종 필터 폭 수정 — 페이지별 별도 조작과 창 밖으로 넘치던 필터를 정리하려고.
- `internal/gui/ui_kit.go`·`table.go`: 소수 단위 휠 이동량을 누적 — 트랙패드의 작은 입력이 정수 변환으로 매번 사라지던 것을 고치려고.
- `internal/gui/browser_test.go`·`table_test.go`·`duel_gallery_render_test.go`: 화면별 마지막 항목 접근·독립 화면 드래그/선택 구분·실제 마지막 항목 열기·위치 보존·선택 창 필터 겹침·소수 휠 회귀 검사, 고정 대진 수를 가정하던 렌더 검사 갱신 — 목록이 늘어나도 항목과 닫기에 접근할 수 있게 하려고.
- `internal/gui/uidemo_browsers.go`·`docs/presentation-ui.md`·`docs/tools-editor.md`·`docs/presentation-duel.md`: 두 목록의 처음/끝과 에디터 선택 창 캡처 데모·현재 조작 문서 — PC·폰 130/160%·태블릿 화면으로 실제 배치를 확인하고 재현하려고.

- 검증: `go test ./internal/gui ./internal/mapedit -count=1`·해당 패키지 `go vet`·`SRPG_RENDER_TEST=1` 감상 메뉴 렌더 시험 통과. `reports/uidemo/duel-list/`·`map-list/`의 처음/끝 4개 기준 화면과 `editor-choices/`의 선택 창 PNG를 직접 확인 — 목록 끝 접근·선택·복귀와 화면 겹침을 실제 출력으로 확인하려고.

## 2026-11-15 첫 패배 기준과 특성·장비 공동 학습
- `docs/plan-campaign-finale-learning.md`·`reports/autoplay/goal20/content-transition.json`·`live-transfer17/`·`data-snapshot/`: 탐험 인물 위치 변경에 따른 콘텐츠 해시 불일치 감지, 무학습 명시적 전이·전 가중치 동일성/현재 데이터 17탄 무패 검증, 새 복사본으로 자동 반복 재개 — 게임 편집을 보존하면서 서로 다른 데이터 조건의 기록이 섞이지 않게 하려고.
- `cmd/_frontierlearn/main.go`·`main_test.go`·`tools/autoplay/finale.py`·`reports/autoplay/goal10/*teachers.json`·`reports/autoplay/goal20/b12-teacher/*json`: 새 교사/성공 표본 gzip 저장·읽기·감독 도구 연결과 형식 왕복 검사, 옛 표본은 JSON 공백만 제거 — 학습 내용이나 가중치 바이트를 바꾸지 않고 최종전 자동 반복의 저장 공간을 확보하려고.
- `internal/autoplay/battle_effects.go`·`battle_effects_test.go`·`battle_goals.go`·`battle_model.go`·`cmd/_frontierlearn/main.go`·`docs/plan-campaign-finale-learning.md`: 선택적 강화 효과·지속·원래 아이템 양/재고 관측 16개, 기존 예측/입력 확장 순서·저장/로드 검사, 옛 표본 차원 불일치 거부 — 공격/방어 강화와 회복량이 같은 아이템을 구별해 새 전투를 학습할 수 있게 하려고. 기존 배포 가중치는 바꾸지 않음.
- `docs/tools-autoplay.md`·`reports/autoplay/goal10/b01-comparison/summary.json`: 사용자의 경험치 기본 배율 80% 확인 반영 — 배율 차이를 가정하지 않고 실제 1탄 경험치 수급의 약 28.5% 격차로 기록하려고.
- `tools/autoplay/finale.py`·`tools/autoplay/test_finale.py`·`docs/plan-campaign-finale-learning.md`·`cmd/_frontierlearn/main.go`: 병렬 구간 학습과 성공 모방 감독, 더 긴 기록의 정상 새 게임 재검증·다음 실패 전투로 진행, 완주/재시도/중단 구분 검사, 보존 성공 표본에 대응하는 가중치만 고정 저장 — 사람의 수동 재시작 없이도 실제 20전투 무패 완주까지 이어가고 저장 공간을 보존하려고.
- `cmd/_frontierlearn/main.go`: 새 구간 기록을 압축된 JSON으로 원자적 저장하고 성공 표본 파일을 작업당 4묶음까지 보존 — 최종전 학습의 많은 후보 기록이 남은 저장 공간을 소진하거나 동시에 읽는 평가에 불완전하게 보이지 않게 하려고.
- `docs/plan-campaign-finale-learning.md`·`cmd/_frontierlearn/main.go`: 현재 모델부터 정상 새 게임 20전투 무패 완주 설계와 목표 진척 인자 — 사용자가 최종전까지 요청했으므로 이전 10탄 목표 파일을 완주 증거로 혼동하지 않고 실제 20탄 성공을 따로 확인하려고.
- `docs/tools-autoplay.md`·`reports/autoplay/goal10/b01-comparison/`: 현재 배포 모델의 정상 새 게임 1탄 10회 경험치 이벤트/레벨 차이 대조, 장수별 표시 경험치와 소모품·남은 적 기록 — 사용자의 무소모품 관우 232·장비 198.3·유비 147 기록에 비해 모델 평균 160.2·162.3·90.0임을 같은 표시 단위로 확인하고, 사용자 배율이 미확인임을 밝히려고.
- `assets/autoplay/battle.json`·`assets/autoplay/README.md`·`README.md`·`docs/tools-autoplay.md`·`internal/gui/uidemo_campaign_auto.go`·`reports/autoplay/goal10/`: 새 게임 11탄 무패·12탄 첫 패배 모델 배포, 현재 데이터 10탄 무패 재현, 미사용 8시드 평균 5.0→5.5/최고 6→8 대조·전체 실험량·출처/해시 보존, GUI의 준비망 로딩 로그·실제 캡처 — 10탄 목표를 재도전/자원 보정 없이 달성한 결과를 게임에서 쓰게 하되 낮은 안정성과 동일 입력 한계를 함께 밝히려고.
- `cmd/_frontierlearn/main.go`·`internal/autoplay/frontier_learning.go`: 신경망의 구간 승리 명령과 해당 가중치 별도 보존·선택적 성공 기록 재학습, 보고서 콘텐츠 해시 기록 — 드문 10탄 승리 표본이 이후 갱신에 묻히지 않도록 재현·비교하려고.
- `internal/autoplay/frontier_reward.go`·`frontier_reward_test.go`·`frontier_learning.go`·`cmd/_frontierlearn/main.go`·`docs/plan-campaign-learning.md`: 구간 패배 사이의 실제 목표 피해/접근 보조 보상(최대 0.25), 명시적 PPO 학습률·온도·반복 설정과 읽기 전용 실제 피해 관측 검사 — 모두 패배하는 10탄의 학습 신호를 구별하되 한 탄 승리를 더 높은 기준으로 유지하려고.
- `internal/autoplay/battle_model.go`·`frontier_learning.go`·`cmd/_frontierlearn/main.go`: 교사의 일기토 장수 우선 순서·주군의 초반 이동 유예 설정 — 9탄 부가 목표 누락이 10탄 지원군으로 이어지는 실제 게임 경로와 협공을 성공 사례로 탐색하려고. 실제 신경망의 합법 명령은 제한하지 않음.
- `internal/autoplay/battle_model.go`·`frontier_learning.go`·`frontier_learning_test.go`·`cmd/_frontierlearn/main.go`: 교사가 모든 행동 가능한 장수의 상위 합법 명령을 함께 비교하는 선택지와 실행 검사 — 고정된 장수 순서에서 놓치는 협공 사례를 수집하려고. 실제 신경망 추론은 교사 점수를 사용하지 않음.
- `internal/autoplay/preparation_model.go`·`frontier_learning.go`·`campaign_learning.go`·`battle_model.go`·`frontier_learning_test.go`·`cmd/_frontierlearn/main.go`·`docs/plan-campaign-learning.md`·`docs/tools-autoplay.md`: 전투별 준비망과 공통 준비망 복귀, 교사 기록 재사용·준비망 동결 비교, 준비 가중치 독립성/저장/로드 검사와 실험 재현 문서 — 9탄 준비 추가 학습이 앞 전투의 선택까지 바꾸어 무패 진척을 낮춘 결과를 해결하려고.
- `internal/autoplay/battle_goals.go`·`battle_goals_test.go`·`battle_model.go`·`battle_train.go`·`cmd/_frontierlearn/main.go`·`docs/plan-campaign-learning.md`: 선택적 승리 구역·필수 장수·거리·방향 입력, 0 가중치 확장과 저장/로드·초기 예측 보존 검사 — 8탄 무패 이후 도착형 목표를 관측할 수 있게 하되 이동 명령은 모델이 고르게 하려고.
- `internal/autoplay/frontier_learning.go`·`frontier_learning_test.go`·`campaign_learning.go`·`battle_model.go`·`cmd/_frontierlearn/main.go`: 교사의 위험/경험치 계수·일반 피격 위험·장수 행동 순서·상위 후보 탐색·병렬 반복, 성공 명령과 최종 상태 보존, 실제 준비 전 상태/가중치 독립성 검사 — 9탄의 유비 조기 패배를 분석하고 실제 자원의 성공 사례를 찾으려고. 교사 시도는 전체 새 게임 무패 기록에 포함하지 않음.
- `internal/autoplay/run.go`·`report.go`·`cmd/_autoplay/main.go`: 첫 패배와 무패 연속 승리 기록, 옛 재시도 보고서에서도 첫 패배 이전만 계산, `-tries 1` 실제 평가 — 재도전 이후 진척이 학습의 주 지표를 부풀리지 않게 하려고.
- `internal/autoplay/preparation_model.go`·`campaign_learning.go`·`battle_model.go`·`battle_features.go`·`battle_train.go`·`prep.go`·`internal/core/api.go`: 실제 장비 유지/해제/교체·특성/저축을 고르는 준비망, 장비·특성의 실제 능력 변화와 열리는 병법 정보, 온도별 행동 확률과 경사, 전투/준비 공동 캠페인 PPO·읽기 전용 장수 미리보기 — 규칙 점수표 대신 같은 첫 패배 결과로 준비와 전투를 학습하려고. 기존 모델의 추가 입력 가중치는 0에서 시작해 초기 예측 보존.
- `cmd/_campaignlearn/main.go`·`internal/gui/campaign_auto.go`·`internal/autoplay/campaign_learning_test.go`: 데이터 고정/명시적 전이·개발/최종 시드 분리·무패 진척으로 체크포인트 선택, GUI의 준비망 명령과 해제 창 표시, 첫 패배/재도전·실제 자원·장비 명령 재생·저장/로드·초기 예측 보존 시험 — CLI 학습과 실제 게임이 같은 선택 경로를 사용하게 하려고.
- `internal/autoplay/frontier_learning.go`·`cmd/_frontierlearn/main.go`·`run.go`·`battle_model.go`·`docs/plan-campaign-learning.md`: 정상 무패 캠페인의 준비 전 상태 수집, 실제 합법 교사 명령과 구간별 정책 학습, 전체 새 게임 재검증, 병렬 10탄 목표 — 전투 지점 지급이나 교사 승리를 모델의 무패 진척으로 세지 않고 반복 실패 구간을 집중 개선하려고.
- `docs/plan-campaign-learning.md`: 첫 패배 전 연속 승리 수를 최우선으로 한 실제 새 게임 평가, 특성/장비 준비망과 전투망의 공동 PPO, 실제 자원·학습/평가 시드 분리·배포 조건 설계 — 재도전 끝 도달 전투 대신 안정적인 진척을 배우고 준비 선택도 모델에 포함하라는 사용자 요청.

## 2026-11-15 첫 전투 집중 강화학습
- `docs/tools-autoplay.md`·`bin/android/srpg-ver5-debug.apk`: B01 별도 모델을 포함한 ARM64·x86_64 debug APK 재빌드·서명 검증, 패키지 모델 바이트/런타임의 모델 묶음 지원 대조 — 실제 게임에서도 추가 학습 가중치를 사용하게 하려고. 설치·실기 플레이는 하지 않음.
- `assets/autoplay/battle.json`·`assets/autoplay/README.md`·`README.md`·`docs/tools-autoplay.md`: 본 추가 학습 20,608전투 후 승리 우선 개발 평가로 고른 B01 PPO 가중치(추가 10,240회)를 배포, 다른 전투의 공통 가중치 보존 — 무소모품·일반 적 1기 이하 승리를 미사용 시드 0/512→415/512로 높이면서 더 패배가 잦은 성공 재학습 모델과 구분. 선택 모델 511승 1패, 승리당 경험치 약 3% 감소도 함께 기록.
- `docs/tools-autoplay.md`·`reports/autoplay/b01-focus/`: 정상 새 게임 첫 전투 10전승(9판 무소모품·1기 잔존), 실제 GUI의 B01 별도 모델/2장 연결 캡처, 두 최종 모델의 정상 캠페인 3시드 비교 기록 — PPO는 6·6·6탄, 성공 재학습은 5·6·6탄까지이며 완주 모두 0/3, 재시도 포함 승률도 18/40·17/36임을 명시하려고.
- `internal/autoplay/battle_train.go`·`cmd/_battlelearn/main.go`: 실제 소모품·승리 대상 외 잔존 적 기록, `growth` 보상·주기적 개발 평가·승리/목표/경험치 순 체크포인트 보존·성공 전투 자기 모방·학습률/탐색 계수 설정 — 단순 경험치 합산에서 물자를 쓰며 일찍 끝내던 행동을 학습으로 개선하고 충분한 반복을 관찰하려고.
- `internal/autoplay/battle_model.go`·`internal/gui/uidemo_campaign_auto.go`: 전투별 학습 가중치 묶음과 검증, 학습된 첫 전투 모델 사용 로그 — B01만 추가 학습하고 나머지 정책 가중치를 보존하며 실제 GUI가 어떤 모델을 쓰는지 확인하려고.
- `internal/autoplay/battle_model_test.go`: 물자·일반 적·경험치·패배/시간 보상, 전투별 가중치 선택과 저장·불일치·중첩 거부 시험 — 행동을 금지하는 규칙 없이 학습 목적과 배포 범위가 맞는지 검증하려고.
- `docs/tools-autoplay.md`: 정상 첫 전투 상태로 B01 집중 PPO, 소모품/일반 적 잔존 측정과 보상, 개발 체크포인트 선택·미사용 시드 평가·B01 가중치만 배포 설계 — 사용자가 요구한 무소모품·보스 외 적 1기 이하 경험치 습득을 실제 학습 목표와 평가에 반영하려고.

## 2026-11-15 전투 모델 평가 표현 정정
- `docs/tools-autoplay.md`·`assets/autoplay/README.md`: B06 준비를 포괄적으로 ‘약하다’고 부른 표현을 실제 출처·레벨·보급 비교로 정정, 정상 새 게임 호로관 총 7전 3승 4패(42.9%)·첫 시도 0/3 명시 — 사용자 지적에 따라 재도전 후 시드 통과를 높은 전투 승률로 오해하게 한 설명을 바로잡고, 준비 상태가 패배 원인이라는 입증되지 않은 해석을 제거하려고.

## 2026-11-15 전투 전용 강화학습 모델
- `docs/tools-autoplay.md`·`bin/android/srpg-ver5-debug.apk`: ARM64·x86_64 debug APK 재빌드·서명 검증, APK 모델과 소스 모델 일치 대조, release 자동실행 분기 시험 완료 기록 — Android에서도 수정한 버튼과 같은 전투 신경망을 사용하게 하려고. 기기 설치·실기 플레이는 이번 시험 범위에 포함하지 않음.
- `internal/autoplay/battle_features.go`·`battle_model.go`·`battle_train.go`·`mlp.go`: 현재 장수들의 합법 행동 전체를 점수화하는 2개 은닉층 정책/가치망, 실제 기록 검증·승리 모방·최종 승리/경험치 PPO·Adam·공유 역전파, 기존 준비를 계승하는 `NeuralPlayer` — 상위 후보/한 라운드 교사 점수 모방과 확정 승리 강제를 벗어나 실제 전투 결과를 학습하려고. 난이도·소모품·레벨·전투 규칙은 변경하지 않음.
- `cmd/_battlelearn/main.go`·`cmd/_autoplay/main.go`: 모방/PPO 재학습·고정 준비 비교·장수별 실제 XP/일기토 라운드 보고서, `-player neural` 정상 캠페인 평가 — 실제 캠페인 상태 재사용과 첫 장부터 성장한 결과를 분리해 검증하려고.
- `assets/autoplay/battle.json`·`README.md`: 정상 캠페인 기록으로 모방 후 PPO 640전투를 학습한 초기 모델과 출처/구조/한계 보존 — 보고서 폴더나 외부 추론 라이브러리 없이 데스크톱·Android에서 같은 모델을 관전하려고.
- `internal/gui/campaign_auto.go`·`game.go`·`hud_corner.go`·`sortie.go`·`uidemo_campaign_auto.go`·`README.md`·`docs/presentation-ui.md`: `학습(시험)` 기본 전투·중지 중 기존 탐색 선택, 준비/이야기는 기존 규칙 유지, 모델 불일치 시 시작 거부와 실제 GUI 모델 로그 — 사용자가 게임 안에서 신경망을 확인하고 기존 AI와 구분하도록. 캡처에서 긴 선택 문구가 옆 버튼과 겹쳐 짧게 고침.
- `internal/autoplay/battle_model_test.go`·`internal/gui/campaign_auto_test.go`: 합법 명령·상태 불변·PPO 유한차분/클리핑/수익 확률 증가·모델 검증·즉시 승리 강제 없음·불완전/변조 기록 제외·실제 GUI 모델 계획과 모드 변경 제한 검사 — 신경망 대신 기존 전투 규칙이 답을 고르는 일을 막고 학습/적용의 기본 정합성을 확인하려고.
- `docs/tools-autoplay.md`·`reports/autoplay/rl/`: 관련 시험·vet·신경망 race 검사, 실제 GUI 첫 전투 승리와 4개 화면 배치 캡처, 최종 고정 준비 B01 8/8·경험치 +41.3%, B06 두 정책 모두 1/8, 정상 새 게임 3시드 B06 통과(2·2·3회), 이후 두 시드 B07 5패 중단 기록 — 경험치 개선·호로관 통과와 아직 낮은 안정성/미완주를 함께 남기려고.
- `docs/tools-autoplay.md`: 준비 로직 유지·합법 전투 행동 전체 선택·정책/가치망 PPO·실제 캠페인 상태 학습과 검증 설계 — 기존 탐색 AI의 단기 판단 모방을 넘어 승리와 장수 성장의 최종 결과로 전투 행동을 개선하려는 사용자 요청.

## 2026-11-15 Suno 배경음 일곱 곡, 음량 −16 LUFS 맞춤
- 결정: Suno(무료 v6-mini)로 만든 곡을 기존 곡과 섞어 쓴다 — 스토리 기본 suno-story, 패배 suno-defeat, 길(S_road·S_field_road) suno-journey(21초), 죽음·이별 suno-farewell, 밀모·첩자·백문루 suno-intrigue, 여포 전투(B06·B16) suno-boss-battle, 밀리는 전투(B14·B18·B19) suno-last-stand. 빠진 emerald-peaks는 유비의 거처·복숭아 숲, sad-melody는 c03-start·c08-start에 남김 · 이유: 사용자 "원본 음악만 있어서 단조로우니까 suno 음악도 적절히", ACE-Step 시안은 "다 별로" · 영향 문서: assets/music/CREDITS.md
- `tools/music/encode.py`: ffmpeg 두 번 loudnorm(−16 LUFS, true peak −1.5 dB, 선형 이득)으로 인코딩 — CREDITS에 −16 LUFS라 적혀 있었지만 맞추는 단계가 없어 원본 −14.1~−16 LUFS가 그대로 나갔다. `--force`로 25곡 다시 인코딩
- `assets/music/music.json`: 위 결정, S_ye_hall(empty-mountain)·S_xudu(echoes-empire) 추가, 두 번 적힌 S_council 정리
- `assets/scenes/ch14~17.json`: c14-death·c14-retreat·c17-death `Music` suno-farewell, c15-spy·c16-baimen·c17-dong1·c17-dong2·c17-edict suno-intrigue
- `assets/music/CREDITS.md`: 한국어 음악 목록으로 다시 씀 — 쓰는 곡·Suno 곡(무료 플랜이라 개인·비상업만)·원본만 보관하는 곡을 성격·출처·쓰는 곳과 함께
- `tools/music/sources/suno-*.m4a`: Suno 원본 일곱 곡

## 2026-11-15 자동실행 명령 사이 고정 지연 제거
- `docs/tools-autoplay.md`: 회귀 시험·GUI vet 통과, 정상 새 게임 GUI의 첫 전투 3라운드 승리 캡처, Android ARM64·x86_64 debug APK 재빌드·서명 검증 완료 기록 — 수정한 실행 경로와 설치할 산출물을 함께 확인.
- `internal/gui/campaign_auto.go`·`docs/tools-autoplay.md`: 명령 전 0.8초·후 0.6초 및 재도전 후 0.8초 고정 대기와 `nextAt` 제거, 선택 표시는 한 프레임 뒤 바로 적용 — 계산이 끝나도 약 1.4초마다 클릭하는 것처럼 느려 보이던 관전 동작을 고침. 실제 재생/AI 계산을 기다리는 조건과 경험치 결과 창 읽기 시간은 유지.
- `internal/gui/campaign_auto_test.go`: 벽시계를 진행하지 않아도 준비된 두 명령이 실행되고, 앞 명령의 애니메이션이 남아 있을 때에는 다음 명령이 실행되지 않는지 검증 — 인위적인 대기 제거와 실제 연출 순서 보존을 함께 확인하려고.

## 2026-11-15 Android 자동실행용 debug 빌드 선택
- `Makefile`·`README.md`·`docs/tools-build.md`: `ANDROID_MODE=debug`로 release 태그 제외·debug APK 경로를 빌드와 설치에 함께 반영, 기본 release 유지, 실제 ARM64·x86_64 debug APK 빌드·서명 검증 및 모드별 경로 일치 확인 — `make android android-install`로 설치한 release에서 debug 전용 자동실행 버튼이 보이지 않는 이유를 명확히 하고 Android에서도 직접 관전하게 하려고.

## 2026-11-15 게임 안의 탐색 AI 자동실행
- `docs/tools-autoplay.md`: 실제 GUI 새 게임→첫 전투 3라운드 승리→경험치 결산→2장·두 번째 전투 연결, 데스크톱·폰 버튼 캡처와 검사 결과 기록 — CLI 완주와 GUI의 검증 범위를 구분. 관련 6개 패키지 시험·vet, release 버튼 시험·일반 release 빌드·실제 garble mac 빌드 통과.
- `Makefile`·`cmd/srpg-gui/main.go`·`internal/gui/build_debug.go`·`build_release.go`·`game.go`·`README.md`·`docs/tools-build.md`: 무태그 GUI는 debug 기본, release 태그에서는 디버그 활성화 차단, Make 기본 목표를 release 데스크톱으로·Android도 release로 — 개발 실행과 배포 빌드를 명시적으로 나누려는 사용자 요청.
- `internal/autoplay/campaign.go`·`prep.go`·`search.go`·`story.go`·`run.go`·`run_test.go`: 완주 평가의 고정 탐색 프로필, 선택한 준비안의 성공 명령 반환, 탐색 취소 컨텍스트, 이야기 선택 규칙 공유 — 보고서 폴더·전투 지점 지급 없이 실제 게임에서 같은 준비·판단을 사용하려고.
- `internal/gui/campaign_auto.go`·`game.go`·`hud_corner.go`·`hud_panel.go`·`scenario.go`·`sortie.go`·`windows.go`·`docs/presentation-ui.md`: 진행판 맨 오른쪽 자동실행·출전 준비 토글, 별도 콘텐츠/엔진 복사본에서 계산 후 리비전 확인, 실제 세션 명령과 학습/장비/상점 창으로 진행, 메뉴·Esc·새 게임·로드로 중지 — GUI가 계산 중에도 반응하고 준비 과정과 경험치 결산을 관전하게 하려는 것. 실제 준비 전 체크포인트로 RNG만 바꿔 최대 5회 재도전.
- `internal/autoplay/campaign_test.go`·`internal/gui/campaign_auto_test.go`: 선택한 준비의 명령 재현, 취소 시 원본 보존, 엔진/리비전이 바뀐 결과 폐기, 실제 체크포인트 자원 복원·재도전 상한, debug 버튼 분기 검증 — 자원 지급이나 오래된 계산 결과가 끼어들지 않게 하려고.
- `internal/gui/uidemo.go`·`uidemo_campaign_auto.go`: 정상 새 게임에서 실제 GUI 업데이트와 자동실행을 돌리는 캡처 데모 — 첫 장의 이야기부터 탐험·준비·전투 연결을 실제 화면으로 확인하려고.
- `docs/tools-autoplay.md`: debug 기본·Make release, 진행판 토글, 탐색 AI의 비동기 계산과 실제 준비 명령 적용 설계 — 사용자가 영상 대신 실제 게임에서 이야기·보급·장비·승급·학습·전투를 관전하도록 하려는 요청. 실제 캠페인 자원과 최대 5회 재도전 조건 유지.

## 2026-11-15 자동 플레이 관전
- `docs/tools-autoplay.md`·`reports/autoplay/watch/preview-b05.mp4`: B05 168명령·승리·경험치 결산을 대조한 2분 36초 관전 영상, B06 165명령 창 재생 확인과 B09 승리 기록 보존 — 사용자가 실제 AI 판단과 성장을 보게 하되 준비 중 특성 선택 화면은 생략됨을 명시. 녹화 재실행의 경로·결과가 이전 완주와 달라져 원본 평가와 구분하고, 필요한 전투 기록 확보 후 추가 실행 종료.
- `internal/gui/uidemo_autoplay.go`·`uidemo_autoplay_test.go`: 전투별 마지막 시도의 준비 상태와 명령을 2배속 GUI로 재생, 명령마다 이벤트·부대·진영·라운드 대조, 불완전한 기록 거부 — AI를 다시 두지 않고 실제 행동을 보여 주며 기록 변조·불일치를 조용히 넘기지 않으려고. 배치 명령도 대조한 뒤 원래 개전 연출을 사용.
- `internal/gui/uidemo.go`·`cmd/_uidemo/main.go`·`cmd/_uidemo-vm/main.go`·`sheet.go`: 관전 데모의 `-trace` 파일 옵션 연결 — 창 관전과 PNG·MP4 녹화에 같은 명령 기록을 사용하려고.
- `docs/tools-autoplay.md`: 실제 준비 스냅샷·명령을 검증하며 GUI에서 재생하는 데모 설계 — 사용자가 AI의 움직임·공격·책략을 볼 수 있게 하고, 원본 완주 보고서와 새 녹화 실행을 구분하려고.

## 2026-11-15 자동 플레이 후속 분석
- `docs/tools-autoplay.md`·`reports/autoplay/summary.md`·`reports/autoplay/followup/summary.md`: 수정 후 4개 AI의 3시드 평가 완료, S2 시드 12의 B01~B20 실제 승리·정상 종료 확인 — 난이도를 바꾸지 않고 1/3 완주(총 37/57 시도 승리)를 달성했으며, 이전 조기 엔딩 오집계와 구분. 완주 시드 총 27시도·첫 승리 15/20·부목표 6/10, 추가 두 시드 36분 24초. 원본과 합친 `run-search-reserve.json` 보존, 재현 명령·검증 결과 기록.
- `docs/tools-autoplay.md`: 시드 11·12·13을 후속 구현 선택에도 쓴 개발·회귀 평가로 명시 — 학습 시드와 분리했다는 사실을 새로운 미사용 평가라는 뜻으로 오해하지 않게 함.
- `docs/tools-autoplay.md`: M1 종국 처리 수정 후 24/46 시도 승리·세 시드 B09 도달, M2 교사 40전투·7,774/183행·최종 21/38 시도 승리와 손실 기록 — 모델 검증 손실과 실제 캠페인 성능을 나누어 남기고 준비망은 검증 손실 1.041로 개선이 확인되지 않았음을 명시.
- `internal/autoplay/models.go`·`models_test.go`: 1수 뒤 확정 승리는 우선하고 확정 패배는 가치망으로 평가하지 않음 — 학습 자료에 없던 종국의 승패 특징이 임의 가중치로 확정 결과를 뒤집던 문제를 막고, 승리에 음수를 주는 망으로 회귀 시험.
- `internal/autoplay/story.go`·`run_test.go`: 선택 뒤 탐험으로 돌아와 다음 방문에서 드러나는 조기 엔딩도 다음 전투까지 미리 확인 — 17장처럼 선택으로 세운 플래그가 나중에 판정되는 경우까지 같은 규칙으로 처리.
- `docs/tools-autoplay.md`·`reports/autoplay/followup/feature-probe/main.go`: 실제 B09 후보의 가치망 입력·출력·엔진 위협 추정 비교 — 같은 18개 특징이 서로 다른 위치 위험을 구별하지 못함을 확인하고, 이를 실제 패배 원인으로 단정하지 않고 모델 한계로 기록.
- `internal/autoplay/prep.go`·`docs/tools-autoplay.md`: 출전 순서 유지와 레벨순 편성을 별도 비교, 레벨순을 채택 — 즉시 구매·상점 없음·시드 11에서 유지안은 B06, 정렬안은 B16까지 진행했다. 필수 장수는 먼저 포함하며, 이 한 시드 비교가 모든 경우의 우세를 보장하지는 않음.
- `cmd/_autoplay/main.go`·`internal/autoplay/models.go`: 보급 구매를 끄는 비교 옵션 `-shop=false`와 정책망 기록 생성의 전투별 진행 로그 — 준비 변경의 효과를 분리하고 장시간 교사 데이터 생성의 완료·오류를 확인하기 위해.
- `internal/autoplay/story.go`·`run.go`: 선택지 첫 키를 무조건 고르던 것을 대화·중첩 선택 뒤의 조기 엔딩 여부를 엔진 복사본에서 확인해 피함 — 19장 탐험의 사망 엔딩으로 B19·B20을 건너뛰던 진행 문제를 고침. 장수·노드 이름 하드코딩 없음.
- `internal/autoplay/run.go`·`run_test.go`·`cmd/_autoplay/main.go`: 콘텐츠 해시·예상 전투 수·종료 노드를 남기고 `complete`여도 예상 전투를 전부 이기지 않았으면 완주로 세지 않음, 옛 보고서 집계도 전투 수 확인 — 이전 바이너리가 B18 뒤 B19·B20 없이 다음 시드로 넘어간 것을 발견해 20전투 완주 오판을 막음.
- `internal/autoplay/prep.go`·`prep_test.go`: 저축 여부를 CEM으로 튜닝하는 28번째 유전자로 분리 — 저축한 S1은 B06 첫 승리가 늘었지만 탐색 시드 11은 B09에서 막혀 일괄 강제하지 않음. 기존 27개 유전자는 0(즉시 구매)으로 학습 당시의 선택을 유지하고 기본 유전자는 1(저축)에서 시작. 준비안 변이는 이전 유전자들의 난수 순서를 유지.
- `internal/ai/eval.go`·`eval_test.go`: `Rank` 한 번의 유닛 쌍 피해량을 기억하고 새 평가에서는 버림 — 후보 칸마다 같은 `Strike`를 반복하던 비용을 줄이며, 직접 엔진 계산 및 상태 변경 뒤 계산과 비교해 점수 보존을 확인.
- `internal/ai/eval_bench_test.go`: 1000회 측정 결과 주석 — B16 수 평가 유비 481→167ms, 관우 611→128ms, 할당량 59→30MB·83→32MB. 실제 B09 재생의 최종 관측값도 캐시 전후 완전히 같음을 확인.
- `internal/ai/eval_bench_test.go`·`docs/tools-autoplay.md`: B16 실제 부대로 `Rank`의 1000회 벤치마크·프로파일 준비 — 장시간 학습 기록 생성에서 같은 유닛 쌍 피해량 반복 계산을 측정하고, 판단을 바꾸지 않는 지역 캐시만 검토하기 위해.
- `docs/tools-autoplay.md`: B09 고정 상태에서 K=6·깊이 2는 7라운드 패배, 후보에 대기를 남기면 8라운드 패배한 비교 기록 — 성공하지 못한 대기 후보 변경은 기본 정책에 적용하지 않고 실험 결과만 남김.
- `docs/tools-autoplay.md`: 준비 수정 전후 실제 캠페인 3시드 비교와 B06 패배 원인 기록 — 보급 구매로 B06 0/3→3/3, 특성 저축까지 하면 B06 첫 시도 3/3이지만 B09에서는 모두 패배했음을 구분. 장면 이동은 모든 장비·물자도 지급하므로 캠페인과 직접 비교하지 않음.
- `internal/autoplay/prep.go`: 필수 장수·군주를 넣고 남은 출전 자리는 레벨 순으로 다시 고름 — 합류 당시 편성을 유지하느라 나중에 들어온 강한 장수를 쓰지 못하던 준비 누락을 고침. 부상도 위험으로 치는 실험(W 1·2·4)은 같은 B09 준비 상태에서 모두 실패해 채택하지 않음.
- `cmd/_autoplay/main.go`: `replay -checkpoint <추적 JSONL>`로 실제 캠페인의 준비 상태부터 전투 정책을 비교 — 장면 이동의 자동 레벨·전체 장비 지급 없이 탐색 후보 수·깊이를 빠르게 검증하기 위해.
- `internal/autoplay/search.go`·`cmd/_autoplay/main.go`·`run_test.go`: 탐색 깊이 `-depth`(기본 1라운드, 2 이상 비교 가능) — 한 차례 뒤 적 반격만 보던 탐색과 두 라운드 탐색을 같은 규칙에서 비교하기 위해.
- `internal/autoplay/run_test.go`·`prep_test.go`: 추적 명령 재생·닫힌 출구의 상점 제외·할인 가격 지불·구매 종료·비싼 권장 특성 저축을 검증 — 준비 개선이 실제 자원과 RNG를 그대로 쓰는지 확인하기 위해.
- `internal/autoplay/prep.go`: 배울 수 있는 특성을 비용과 무관하게 먼저 비교하고 최선의 특성이 아직 비싸면 특성치를 모음 — 500점마다 기마술·초원지형보조를 사느라 700~1500점의 장수 권장 특성을 한 번도 배우지 못하던 준비 문제를 고침.
- `internal/autoplay/explore.go`·`run.go`: 네 AI가 열린 출구를 따라 상인을 찾아 실제 돈으로 사용 가능한 인수와 회복 재고를 마련함 — B06 도착 시 돈 5,000을 남긴 채 회복 물자가 0이던 준비 누락을 고침. 기존 기본 AI 비교는 유지.
- `internal/autoplay/run.go`·`cmd/_autoplay/main.go`: 선택한 전투의 시도별 준비 스냅샷·명령·이벤트·명령 뒤 부대를 JSONL로 기록하는 `-trace`·`-trace-stage` — 캠페인 상태 그대로 패배 원인을 재현하기 위해.
- `docs/tools-autoplay.md`: 진행 중 평가 보존·캠페인 전투 추적·원인별 개선·재평가 설계 — 사용자의 매우 어려움 완주를 전제로 AI의 준비·판단을 개선하기 위해.

## 2026-11-15 음악 원본과 음량 정리
- tools/music/encode.py: ffmpeg 2회 측정으로 −16 LUFS·true peak −1.5 dB 음량 보정 추가 — 곡을 바꿀 때 음량 차이를 줄이려고
- assets/music/CREDITS.md: 사용 곡·미사용 원본·새 Suno 후보의 출처와 사용 조건, 인코딩 절차 정리 — 원본 보관과 게임 연결 여부를 구분하려고
- tools/music/sources/suno-story.m4a·suno-journey.m4a·suno-farewell.m4a·suno-defeat.m4a·suno-intrigue.m4a·suno-boss-battle.m4a·suno-last-stand.m4a: 아직 게임에 연결하지 않은 음악 원본 7곡 보관 — 후속 선곡과 변환에 사용할 마스터를 남기려고

## 2026-11-15 서황 초상 도끼 수정
- tools/illustrations/portraits/xuhuang.png·assets/graphics/portraits/xuhuang.png: 서황의 무기를 옆으로 날이 달린 큰 도끼로 교체 — 낫·언월도처럼 보이던 모양을 바로잡으려고
- tools/illustrations/portraits/candidates/xuhuang-axefix-edit.png·xuhuang-axefix-new.png·sheets/prompts.md: 채택한 수정안과 새 그림 후보, 실제 프롬프트 보관 — 선택한 그림의 출처와 다음 도끼 묘사 기준을 남기려고

## 2026-11-15 UI 데모 실행 시간 확인
- cmd/_uidemo-vm/main.go: `-timing`으로 게스트 빌드·연결·프레임 재생·PNG 저장 시점 출력 — 캡처 실행에서 시간이 걸리는 단계를 확인하려고

## 2026-11-15 범위 공격과 이동의 리플레이 순서
- internal/core/combat.go·api.go: 물리 공격·반격의 주변 타격 칸을 `area` 이벤트에 기록 — 빈 관통·확산 칸으로 다른 유닛이 공격 도중 걸어드는 재생을 막으려고
- internal/replay/replay.go·replay_test.go: 이벤트가 차지하는 칸의 설명과 이동 대기 회귀 테스트 추가 — 범위 공격이 끝난 뒤 해당 칸으로 이동하는 순서를 보장
- internal/core/combat_followup_test.go·core_test.go·counter_boost_test.go·traits_test.go: 타격 범위 반환값 반영과 반격 관통 칸 검사 — 기존 피해 판정과 빈칸 범위 기록을 함께 확인
- internal/cli/play.go: 내부 `area` 이벤트의 상세 출력 생략 — 플레이어에게 불필요한 재생용 정보를 숨기려고

## 2026-11-15 자동 플레이 AI (매우 어려움 캠페인 공략, 진행 중)
- 결정: 언어 모델 대신 엔진 시뮬레이션으로 두는 AI 둘(진화 규칙, 탐색)과 맥에서 학습하는 작은 망 둘(가치망, 정책망)을 만들어 비교한다. 이유: 전투 판단은 숫자 상태 문제이고, 밸런스가 계속 바뀌므로 이름이 아니라 데이터 값과 엔진만 보는 쪽이 덜 깨진다. 평가는 시드별 승률·부목표 달성률·레벨 점수(상위 5명 N/2, 다음 5명 N/4, 다음 10명 N/8) — 사용자 지정
- internal/autoplay(새): 캠페인 진행기, 유전자 출전 준비 규칙, 판세 값, 탐색, CEM 튜닝, MLP, 모델 플레이어 — 위 결정
- internal/ai/eval.go: `Rank`(후보를 점수 순으로), `Eval.XP`·`Grow`(경험치를 키울 장수에게 모는 항, 기본 0) — 탐색이 평가기 상위 후보를 받아 쓰고, 레벨 점수를 전투 판단에 반영하려고
- cmd/_autoplay·cmd/_aibench(새, 임시 도구): 실행·튜닝·학습·요약, 전투 하나 확인
- docs/tools-autoplay.md(새): 평가 기준, 네 AI, 지금까지의 결과와 남은 일
- docs/README.md: 자동 플레이 도구 문서 링크 추가 — 평가 기준과 실행 방법을 문서 목차에서 찾게

## 2026-11-14 맵 크기 층을 매 프레임 그리기로 (GPU 메모리 최대 900 → 618MB)
- 결정: 맵 전체를 미리 한 장으로 구워 두던 층을 없애고, 그림 시트에서 매 프레임 화면에 보이는 것만 시트별 `DrawTriangles32` 한 번으로 그린다(internal/gui/batch.go). 이유: 큰 맵은 층 하나가 15~109MB였다. 사용자: 텍스처가 너무 크다, 점이 너무 많다.
- internal/gui/field_scenery.go·field_outside.go: 전투맵 장식·절벽 위 장식·바깥 돌과 소나무를 굽지 않고 좌표만 들고 그림. 나무 그림자는 화면 크기 그림자 층에서 먼저 합침(겹쳐도 안 진해지게). B16 상시 −29MB. 처음엔 장식마다 DrawImage라 프레임 +2.3ms였다가 시트별 한 번으로 묶어 원래보다 빨라짐(B02 ×1 8.5 → 7.6ms)
- internal/gui/field.go·field_native.go: 전투 구역 밖을 어둡게 덮던 exterior 층 삭제. 바깥 풀밭 층이 이미 덮고 있어 보이는 건 경계 몇 픽셀뿐이었음. 확대 ×2·×4에서 경계 안쪽 계단 모양 진한 테두리가 사라짐(픽셀 기준은 넘었지만 사용자가 더 낫다고 승낙)
- internal/gui/field_scene.go: 장면 맵 땅을 굽지 않고 작은 타일(32×16)마다 16×8 조각 4개의 조합을 맵을 열 때 시트 한 장에 한 번씩 그려 두고(전체 장면 맵 139가지, 맵당 1.2MB 이하) 매 프레임 그림. 물이 든 조합은 물 프레임마다 따로. 물 조각을 굽던 waterChunks 삭제. 그림자는 투명 캔버스 위 땅에 SourceAtop으로 얹고 배경은 DestinationOver로 깔아 땅 마스크 텍스처 없이 자름. 16×8 그대로는 화면 안 2만여 장이라 +2~5ms, 64×32 칸 조합은 물 맵에서 시트가 5MB까지 커져 32×16을 고름. 확대가 정수배가 아닐 때 타일 사이 틈이 생겨 모든 조각을 1/512px 같은 쪽으로 밀어 해결. S_long_field −108MB
- internal/gui/field.go·field_scene.go: 장면 맵 그림자 마스크 clip 층 삭제(땅 층 복사본이었음)
- assets/graphics/ui/ruyi-cloud-tile.png·shou-tile.png: 3/4 크기로 줄이고 1.334배로 그림(patternScale). 반 크기는 폰 배율 2.625에서 구름무늬 하이라이트가 뭉개져(최대 182/255) 버림
- internal/gui/field_grass.go·batch.go: 풀 색조 사본을 그림마다가 아니라 시트째로 만들고 다시 자름(cut·sheetFor) — 색조 맵에서도 한 시트로 묶어 그리게
- 검증: 수정 전후를 같은 카메라·확대·시각으로 찍어 픽셀 비교(internal/gui/measure_render_test.go), 정수배 확대는 모든 픽셀 10% 이내. 남은 일(켤 때 512MB 바닥, 아틀라스): docs/todo/vram.md

## 2026-11-14 AI 동시 진행 기본값은 보통
- internal/storage/storage.go `DefaultSettings`: Replay "together"(항상) → "spells"(보통: 책략은 따로 보여 줌). settings.json이 없는 새 설치에만 적용, 이미 고른 값은 그대로 — 사용자 요청

## 2026-11-14 인수는 소모품, 승급하기 버튼과 주황 안내, 평원의 동탁 소문
- internal/gui/party.go·officer_window.go·insu.go: 소지품 분류를 전체·무기·방어구·장신구·소모품으로(인수는 소모품, 설명엔 "소모품 · 인수"). 인수를 눌러도 바로 장수 표로 넘어가지 않고, 고르면 닫기 왼쪽의 승급하기로 연다 — 사용자: 중급 인수를 쓸 수 있다는 게 UI에서 너무 안 보임
- internal/gui/promote_guide.go(새)·gear_guide.go·table.go·hud_corner.go·sortie.go: 승급할 수 있는 장수와 맞는 인수가 있으면 장비 안내(초록)처럼 주황 테두리로 관리(출전 준비에선 소지품) → 소지품 → 소모품 → 그 인수 → 승급하기 → 장수 표의 밝은 장수 → 승급하기를 짚음. 길 안내 설정이 끄고, 쓸 수 있는 동안 계속 보임. 장비 안내가 있으면 관리 버튼은 초록이 먼저
- internal/gui/look_test.go: 인수 테스트의 레벨 15를 PromoteLevels[0]으로
- assets/scenario/hero/explore11_camp.json: 계교 뒤 평원 거리의 아낙·뱃사공·행인 하나가 동탁이 죽었다는 소문을 혼잣말 말풍선(Chatter)으로 — 사용자: 말을 걸지 않아도 그런 소문이 도는구나 알게, 여덟은 많으니 셋쯤
- internal/gui/scene.go `bubble`: 화면 밖 인물의 말풍선을 대사창 윗선(화면 65%쯤)까지만 내리던 것을, 대사창이 없는 탐험에선 화면 바닥까지 — 사용자: 화면 밖 아래에서 말한 말풍선이 너무 위에 찍힘

## 2026-11-14 승급 레벨 20·40, 규칙을 잘못 말하던 대사
- assets/data/game.json `PromoteLevels` 15·30 → 20·40. 레벨에 맞춰 내려 배치되는 적·동맹·합류 장수도 따라 한 단계씩 늦어짐(어려움 B07까지·매우 어려움 B07까지 1단계, 1부에 3단계 적 없음, 조운은 계교에 경기병으로 합류). 여포·하후연·거록 창병 등은 고정하지 않고 레벨대로 — 사용자: 매우 어려움에서 신도성 Lv20, 버프 경험치 몰이는 의도한 것, 상징 유닛 고정 없이 자연스럽게
- internal/core/campaign_content_test.go·away_test.go: 15·30을 박아 둔 기대값을 20·40에 맞춤
- 대사(explore09·10·11·11_camp·17, stage10 조운)와 classes.json 설명: 노병이 네 칸까지 쏜다(실제 궁병과 같은 2~3칸, 대신 더 셈), 장창병·권성이 기본으로 두 칸 친다(장창·장풍을 익혀야), 권사의 연타(없음), 군마가 먼저 움직이게 한다(순서 없음, 민첩은 명중·회피·연타), 노병은 앞만 본다(방향 없음, 붙은 적을 못 쏨), 호위가 늘 받아친다(50%), 인수 레벨 15·30을 바로잡음 — 사용자: 노병 사거리처럼 잘못 말한 대사, storydb 검색으로 빠진 것까지
- cmd/_campaign `-difficulty`·`-immortal`·`-subs`·`-report`, core `SetImmortal`·`SimGrant`(시뮬레이터 전용, 저장 안 됨): AI가 지는 판을 넘겨 끝까지 따라가며 판마다 병종·무기를 보려고

## 2026-11-14 난이도 이름: 일반·어려움·매우 어려움
- assets/data/game.json `Difficulties` Name: easy 쉬움→일반, normal 보통→어려움, hard 어려움→매우 어려움(디버그 완만 셋도 같은 이름으로). ID·수치는 그대로라 저장 파일은 영향 없음 — 사용자: 버프 책략을 여럿에게 거는 경험치 몰이는 의도한 것(시스템을 잘 써서 키우라는 뜻)이고, 그렇게 해야 넘는 hard(신도성 시작 주력 Lv20 안팎)는 "매우 어려움"이 맞다
- 문서의 쉬움·보통·어려움은 ID easy·normal·hard를 뜻한다(docs/stage_lv_balance.md 1.2)

## 2026-11-14 초상 8인, 초상 연결 누락 34명
- tools/illustrations/portraits/(sheets/)jiling·dongcheng·chengong·taishici·guotu·chendao·guanping·zhoucang.png, assets/graphics/portraits/같은 이름(256px), sheets/prompts.md, tools/illustrations/README.md: 대사는 있는데 초상이 없던 기령·동승·진궁·태사자·곽도·진도·관평·주창을 수묵 담채 단독 초상으로 — 사용자 요청. 주창은 더 와일드하게 늑대 모피 망토·가죽 조끼의 산적 차림으로 다시 그림(첫 판은 sheets/zhoucang-v1-single.png)
- tools/illustrations/portraits/candidates/(새), portraits/yuejin.png, assets/graphics/portraits/yuejin.png, characters_story.json yuejin `Look.Portrait`: 악진 초상(전엔 없음)을 넣고, 정보·한당·조인·조홍·허저·곽가·순욱·순유·우금·이전·서황·정욱 12명은 기존 그림을 그대로 두고 새 후보만 candidates/에 — 사용자가 고르면 교체
- portraits/zhoucang.png·xuhuang.png·lidian.png(원본·게임용): 사용자 선택 — 주창은 챙 넓은 삿갓에 정면(모피 산적 차림 유지, 이전 판 sheets/zhoucang-v2-single.png), 서황·이전은 새 후보로 교체(예전 그림 sheets/*-old.png), 나머지 10명은 기존 유지
- assets/data/characters.json·characters_story.json `Look.Portrait`: 초상 그림이 있는데 Look에 연결이 없어 대화창에 얼굴이 안 나오던 34명(목순·무안국, 파재·장량·장보·주준, 정보·한당, 조잠·이숙·서영, 조인·조홍, 교모·한복·공주·조무·사신, 조조군 8인 등)과 새 8인에 `"Portrait": "<키>"`를 넣음 — GUI는 Look.Portrait로만 초상을 찾음

## 2026-11-14 돌아오는 장수는 병종 그대로
- internal/core/growth.go `welcome`, away_test.go, docs/logic-growth.md: leave 뒤 돌아오는 장수는 빠진 판만큼(그리고 합류 레벨까지) 레벨만 오르고 병종은 떠날 때 그대로, 자동 승급 없음(승급은 인수로). 새로 합류하는 장수만 레벨에 맞는 병종으로 들어옴 — 사용자: 신규 입사와 잠깐 이탈했다 돌아오는 건 다르다(조운·관우·장비가 상급 인수 없이 친위대로 돌아오던 것)

## 2026-11-14 가게마다 손님 하나, 그때그때 아이템·특성 이야기
- assets/scenario/hero/explore01·02·03·08·09·11·11_camp·12·14·17·18.json: 가게 실내(도구점·대장간·주점)에 손님·견습공·점원을 하나씩 두고, 그 무렵 처음 나오거나 쓸 만한 아이템·특성 이야기를 하게 함(병종별 무기, 장비 보너스, 군량낭 보급, 지도 험지이동, 군마 민첩, 술의 병법치, 콩·보리, 부관임명, 승급과 장비, 빼갈). 당예개갑의 중갑은 얻은 뒤 첫 가게인 8장, 방천화극의 요극은 18장 하비 대장간에서(사용자). 중급 인수는 공손찬에게 처음 받는 11장 진영 도구점에서 군리가 쓰는 법(레벨 15, 갈래 고르기, 진중에서만)을, 처음 파는 14장 서주 도구점에서 점원이 값을 말함 — 사용자: 가게 안엔 NPC 하나쯤, 대사는 상황에 맞춰 아이템·특성 이야기, 중급 인수 처음 나오면 꼭
- 길에 선 가게 사람은 진영의 종군 상인·군수관, 19장 길의 미축, 망탕산 주모처럼 따로 가게 건물이 없는 곳만 그대로 둠

## 2026-11-14 북해성 상인들을 가게 안으로
- assets/scenario/hero/explore12.json: 길에 서 있던 상인·술장수·대장장이를 빼고 북해성 거리의 건물 셋을 도구점(기와집 22,12)·주점(주점 5,17)·대장간(기와집 28,18)으로, 안은 서주와 같은 가게 실내(S_tool_shop·S_tavern·S_weapon_shop) — 사용자: 대장장이·상인이 왜 나와 있어, 가게 안에 있어야지

## 2026-11-14 북해성·신도성 구별
- tools/scene_maps/beihai.py(새), assets/graphics/maps/S_beihai.json: 북해를 스크립트로(지금 맵 그대로 다시 그린 뒤 고침) — 성 밖 맨땅을 풀밭으로(성문 밖 큰길만 흙), 성 안 열린 북쪽·동쪽 길가에 서주 피난민 진채 넷(큰 진채: 차양 하나·움막 둘·거적·모닥불과 솥·자루·물독·수레, 작은 진채: 움막 둘·거적·모닥불·자루·물독·수레, 밑은 밟힌 흙). 북쪽 진채 자리의 나무 둘을 뺌. 12장 탐험 자리(서북 성벽 밑)는 그대로 — 사용자: 신도와 북해가 너무 비슷함, 북해가 더 큰 성이니 외부도 초록색, 동·북쪽에 서주 난민을 더
- tools/scene_maps/xindu.py, maps/S_xindu.json: 신도는 관아 동쪽 기와집(24, 4)과 동쪽 초가(27, 19)를 빼고, 초가(23, 20)를 동쪽 들판 (34, 22)로 떨어뜨림 — 사용자: 신도는 건물 두 채 없애고 한 채는 좀 떨어진 곳으로

## 2026-11-14 17장 광릉·18장 서주 공방전 피드백
- stage18.json `Reward`: 서주성 전투 클리어 보상에 상급 인수 1개 — 사용자: 중급 인수처럼 조금씩 풀며 주기 시작
- assets/scenario/hero/maps/map17.json·tools/mapgen/layouts/hero/map17.txt, stage17.json: 광릉 맵을 24×18로 키우고 불탄 서쪽 마을(울타리)·길 남쪽 마을·북쪽 구릉·여울을 더함. 원술군을 11에서 서른 남짓으로(일반병 rabble + Shift −0.2: 오합지졸), 원술(commander)을 우하단 끝 짐 수레 진지(23,15)에, 승리 목표를 원술 격퇴로. 무리는 react·hold로 나눠 4턴·7턴에 몰려옴(ai 5/5, 주력 +1.5 안팎) — 사용자: 너무 휑함, 원술군 3배·오합지졸, 원술은 우하단 끝
- stage17.json `bandits`, assets/data/characters_story.json(`leibo`·`chenlan` 새): 간옹의 "저 마을 터는 무리는…" 대신 2턴에 뇌박·진란이 서쪽 끝에서 나타나 원술 "왜 이렇게 늦었느냐!", "마을에 털 게 많아서…… 으헤헤"로 암시 — 사용자: 간옹 대사가 어색함
- stage17.json `Duels` 장비-기령: 공방 뒤 장비의 일격(`hit`)에 기령이 세 번 밀리고 네 번째 강타에 쓰러짐 — 사용자: 일기토가 너무 허무함
- story17.json c17-q08~q11(+q09b), scenes/ch17.json: 진채에서 유비가 "갚게 되었소. 다만 다시 한 번만 재물을 빌릴 수 있겠소?"로 곡식·기구를 고을에 돌려줌, 미방은 어리둥절, 미축은 마땅하다며 이어감 — 사용자 지시
- story17.json c17-o01, story18.json c18-n14, docs/fullstory.md: 처자 이야기를 뺌 — 사용자: 게임 전반으로 처자 이야기는 일단 빼자
- story18.json, scenes/ch18.json, story19.json: 손건이 원소에게 떠나지 않고 서신만 보냄(c18-leave-sun·c19-join-sun 삭제), 서주성 전투·도주에 함께 — 사용자: 서주 전투엔 관우만 빼고 다 있어야, 손건 합류가 왜 나오나
- tools/scene_maps/xiapi_town.py(새), assets/graphics/maps/S_xiapi.json, xiapi_inner.py(`--dry` 폐기), explore18.json: 18장 하비를 14장 서주성 거리에 사방 성벽·남쪽 골목 집마다 울타리·담 두른 미씨 저택·물자국 남은 집 둘로 다시 만들고, 도움받은 백성 셋·주변 소문(손책과 진등, 원담, 관도, 차주, 장패)·삼첨도 설명·장수 NPC(미축·미방·손건·간옹·번궁·고순)를 둠. 16장 물에 잠긴 하비와 전투 직후 성안은 그대로 — 사용자: 하비가 완전 휑함
- stage18.json, maps/map18.json(새: map12 + 서주성 북문 앞 여울): 유비가 동쪽 (20,9)에서 출발, 조조군 전원 assault(유비를 노림), 조조 "현덕, 안타깝군.", 전령 두 번은 유닛 없이 화면 위 상자로, 우금·이전은 (17,1)에서 중보병 여섯과. 차주는 직급 troop(장비가 차주 반격에 퇴각해 지던 것) — ai 5/6 — 사용자: 하비는 서주의 동쪽, 조조군은 왜 서주로 가나, 전령은 대화창으로, 복병 둘은 웃김
- internal/content/content.go `Speech.Offstage`, battle_events.go(검증), internal/core/battle_events.go, internal/gui/battle_speech.go, uidemo_offstage.go(새): 필드에 없는 사람이 하는 전투 대사(Offstage)를 화면 위 가운데 상자로 — 전령처럼 유닛 없이 소식만 전할 때
- scenes/ch18.json c18-flight: 서주 동쪽 길을 S_field_road에서 S_road(7장 조조와 가던 길)로, 손건 추가, 조조군 병사는 화면 밖(18,2·18,4)에서 말풍선만, 말 탄 유비의 `exhausted` 삭제(경기병 시트로 바뀌던 것) — 사용자: 이 맵 너무 자주 씀, 병사가 보이면 이상함, 유비가 경기병으로 변신

## 2026-11-14 장면 맵 판 전체 마감(나무 심기는 거절되어 되돌림), 성 맵 바닥, S_pass·S_peach_grove 삭제
- 거절·되돌림: 화면 밖 빈 판을 채우려고 만든 tools/scene_maps/dress.py(빈 풀밭에 숲, 곧은 길·물줄기를 판 끝까지)와 cmd/_walkmap `-fmt`의 dress 훅을 지우고, 심은 나무·덤불과 이은 길 칸을 모든 맵에서 뺌. 다른 세션 스크립트의 나무(S_xiapi `xiapi_town.py` 21그루, S_ye `ye.py`)는 스크립트 결과로 되살림 — 사용자: 나무를 너무 많이 넣으니 오히려 깨짐
- assets/graphics/scene.json(`decor`), internal/scenemap(catalog.go `sceneScenery`, plan.go `tile:` 장식): 장면 맵 전용 바닥 장식 비율과 옛 타일셋 풀포기 묶음(`oldtuft`). 처음 올린 비율이 너무 빽빽해 모두 4분의 1로 — 사용자: 옛 맵의 풀포기 자리를 그대로 옮기지 말고 자동 장식으로
- maps/S_road.json 등 7개: 변환기가 옛 맵의 작은 칸 글자만 읽어, 옛 그림 조각으로 판 끝까지 그리던 길이 잘렸음(S_road 좌상·우하) → 옛 그림 조각의 흙·물을 글자로 되살림 — 사용자: 좌상·우하 길이 왜 잘린거야
- maps/S_castle_out·S_castle_out_open: 옛 카메라 범위(마름모)만 포석이고 나머지가 풀밭이던 바닥을 설정대로 — 성벽·해자를 판 양 끝까지, 성안 쪽 전부 포석과 대로를 판 끝까지, 성문 앞 길을 판 끝까지(같은 문제의 S_courtyard·S_rampart·S_rampart_siege는 지움) — 사용자: 화면 밖이 텅 빈 게 어색함(빈 땅이 아니라 잘못된 바닥이었음)
- maps/S_pass.json·S_peach_grove.json, index.json, docs/presentation-scene.md·plan-small-tile-maps.md: 쓰는 장면이 없는 S_pass와 S_peach_grove2의 안 쓰는 사본 S_peach_grove를 지움
- maps/S_army_camp·S_army_camp_hungry·S_turban_camp: 판 가운데 풀밭에서 끊기던 진영 길(옛 카메라 범위 끝)을 바닥 글자만으로 판 양 끝까지. 다른 진영 맵은 길이 성벽·마당에서 끝나 그대로 — 사용자: 진영 맵은 길을 이어야 해
- maps/S_castle_out·S_castle_out_open: 옛 카메라 네모 안에만 있던 성 밖 들판의 나무를 같은 종류로 1.5배쯤(35→52, 39→58) 성벽 밖 들판 전체에 무리 지어 다시 놓음 — 길·해자·2·4·12장 장면 자리는 비움 — 사용자: 나무가 원래 네모 안에만 있음
- maps/S_zhuo·S_garden·S_danyang_village·S_beihai, tools/scene_maps/xindu.py(S_xindu)·cliff_coalition.py(S_cliff_coalition): 풀밭에서 끝나던 길을 바닥 글자만으로 판 끝까지 — 탁현 성문 밖 동서 길, 조조 후원 오솔길(남쪽), 단양 마을 남쪽 길·동쪽 길(S_mangdang는 mangdang.py가 이미 잇던 그대로라 결과 같음), 북해·신도 큰길(관아 뒤 북쪽), 연합 진영 대로(벼랑 밑 길까지). 두 스크립트는 다시 돌리면 빠지던 맵별 초원 색조(`grass`)도 스크립트에 넣음. 성문·담장·울타리·마당에서 끝나는 길(의병 진영·평원·소패·성 안 민가·불탄 마을·길가 마을 등)은 그대로 — 사용자: 풀밭에서 끝나는 길도 끝까지 이어 줘
- 이름 정리(다른 세션): 형식 2 사본이 옛 원본 이름을 이어받음 — S_zhuo2→S_zhuo, S_tavern2→S_tavern, S_mansion2→S_mansion, S_tent2→S_tent, S_tent_lux2→S_tent_lux, S_tool_shop2→S_tool_shop, S_weapon_shop2→S_weapon_shop, S_zhuo_office2→S_zhuo_office, S_peach_grove2→S_peach_grove(쓰지 않던 옛 원본은 지움), S_council2는 지우고 S_council로

## 2026-11-14 19장 업 탐험·업 관청, 연주 부근 미방, 미축 상단 75%, B19 S자 강
- assets/scenario/hero/story19.json, explore19_ye.json(새), assets/scenes/ch19.json: 원소의 진영 큰 막사(`S_tent_lux2`)와 "며칠 뒤" 해설을 업 관청(`S_ye_hall`)과 업 탐험으로 — 관청 맞이(Opening) → 거처 간옹·손건과 전령 → 관청 안량(선택) → 거처에 와 있는 미축·미방(합류)과 전령 → 관청 문추(선택) → 거처 진진(밤). 진진은 "유공, 관 장군의 편지를 가지고 왔습니다."로 들어오고 계교·목숨 갚기 말 없음, 간옹·유비가 기뻐한 뒤에 국의 이야기, 미축의 번궁 언급 빼기. 사망 끝은 「업의 관청에서」. 거리 사람들은 차례마다 백마·안량·문추 소식, 전풍·저수, 장합·고람, 군량 수레, 상급 인수(중기병→친위대, 중보병→근위병, 큰 공에만 내림), 인수는 걸을 때·출전 준비 때 씀 — 사용자: 막사 "며칠 뒤"가 어색, 업 관청에서 쉬라 한 뒤 업을 탐험하며 전령에 불려 가게, 업은 낙양급으로, 진진 계교 언급 이상
- tools/scene_maps/ye.py(새), assets/graphics/maps/S_ye.json, index.json: 업 거리 64×56 작은 칸(낙양·허도보다 큼) — 붉은 담과 관청 문루, 포석 대로·가로 거리, 연병장, 흰 담의 장군 댁, 유비의 거처, 장터·군량 곳간, 주점·도구점·대장간
- tools/scene_maps/grand_halls.py, assets/graphics/maps/S_ye_hall.json: 큰 전각에 업 관청(붉은 깃발·화로·병기 걸이·지도 탁자, 술 없음), 맵 ID를 인자로 골라 만들 수 있게
- assets/scenario/hero/explore19.json, story19.json `c19-road`: "원소의 진영 · 남쪽 길"을 "연주 부근"으로, 일행(유비·미축·손건·간옹)이 동남쪽으로 걷다 화면 밖 미방의 "큰일입니다!"에 멈춰 돌아보고, 갑옷 차림 미방이 걸어와 헐떡이며 곽도·장합 추격을 알림 → 손건·유비. 종군 상인 대신 미축 상단 — 사용자: 남쪽 길이 맥락 없이 나옴, 연주 부근으로
- internal/content/explore.go(`Shop.Rate`, `Data.Ask`), internal/core/explore.go, internal/gui/shop.go·uidemo_shop.go, internal/cli/explore.go, assets/data/shops.json(`mizhu` 75, `ye`, `ye_tavern`), internal/core/explore_test.go: 상점이 시세의 몇 %에 파는지(`Rate`), 되사는 값은 그대로 원가의 절반 — 사용자: 미축이 파는 거니 시세의 75%
- tools/mapgen/layouts/hero/map19.txt, assets/scenario/hero/maps/map19.json, stage19.json: 연주 전투 지형을 S자로 — 강 (0,8)~(14,6), 여울 (14,5), 강 (14,4)~(17,0), 강 (19,11)~(11,14), 길도 그 S를 따름(옛 다리·여울 둘 없앰). 유비군 (10,2) 둘레, 조운은 2라운드 우리 차례 시작에 (18,3)에서 합류("현덕 공이시다! 위태로우신 것 같으니, 어서 합류하자!", 강제 일기토 컷 없앰 — 맞닿으면 DuelFirst), 장합은 (6,17)에서 기병 둘·보병 하나와 react로 있다가 4라운드부터 동쪽으로 돌아 막음, 곽도 진영 기병 하나 빼고 3라운드 추가 기병 둘, 개울 건너 초병은 S자 굽이(9,12)·(8,13). `_balance` ai 9/10 — 사용자: 지형 어색, 유비군이 동쪽으로 돌아 S자로, 장합이 포위하는 형세

## 2026-11-14 전투 중 인수 회색, 장면 대기 정지, 이탈=숨김, 아군 AI 도구 남용, 진지고수
- internal/gui/command.go·menu_panel.go·insu.go: 전투 도구 목록의 인수는 회색(누르면 거절음)이고, 커서를 올리면 옆에 "전투 중에는 쓸 수 없습니다. 탐험이나 출전 준비에서 소지품을 열어 쓰십시오." 툴팁(행의 `tip`) — 사용자: 쓸 수 있는 것처럼 보이다 누르면 안 된다는 팝업, 처음부터 못 쓰는 줄 알게
- internal/gui/player.go·scene.go·player_test.go: 장면·탐험 인물(`still`)은 idle 첫 칸에 서 있고 전투 대기 반복 애니메이션을 돌리지 않음. 걷기·말할 때 동작·포즈는 그대로 — 사용자: 시나리오 모드에서 손건만 움직여 어색함
- internal/core/engine.go(dismiss·once), internal/gui/events.go, internal/core/away_test.go·story_test.go: 이탈(leave)은 숨김 — 장비를 창고로 빼지 않고 지닌 채 Away에서 기다리고, 다시 오는 join은 `return` 사건이라 합류 카드·토스트 없이 다시 보임(처음 합류만 합류 연출) — 사용자: 무리 이탈은 display=false, 안 나오고 출전·관리에서 안 보이는 상태
- internal/ai/eval.go: 자동 전투(플레이어 평가 AI)가 ① 최대치를 넘는 술도 회복량 전부를 이득으로 쳐서 병법치가 찬 장수도 술을 마셨고 ② 효과가 0인 도구도 대기(−0.5)보다 높게 쳤고 ③ 도구 값을 따지지 않아 쌀(2200)을 조금 다친 아군에 썼음 → 병법치는 최대치까지만·싸움이 두 차례 거리 안일 때만 치고, 이득이 없으면 안 쓰고, 양의 절반 이상이 쓰이거나 대상이 30% 아래일 때만 씀. 또 이동 평가가 적과의 직선 거리로 차례 수를 셌기 때문에 성벽·강 너머의 적 쪽 칸에 끌려 벽 앞에서 왔다 갔다 했음 → 공격 사거리 밖이면 가장 가까운 적까지의 걸음 거리 이상으로 셈 — 사용자: 서주 전투 자동에서 마나 충분한데 술만 쓰고 왔다 갔다
- assets/data/traits.json(`hold_ground` 진지고수), content/vocab.go(`FxHoldGround`), internal/core/combat.go·engine.go(`standFast`, 상태 `hold_ground`), internal/gui/status_visual.go, characters_story.json(미방 Traits·Learn의 brace_prep → hold_ground), internal/core/hold_ground_test.go: 자기 차례를 걷지 않고 끝내면(대기·행동·차례 끝까지 서 있음) 다음 자기 차례가 시작될 때까지 받는 피해 절반, 전투 화면엔 방어 상승 표시 — 사용자: 보병 미방의 고유 특성이 병종 책략 대비인 게 이상함, 방어용 특기로(대비는 중보병 병종으로 여전히 배움)

## 2026-11-14 모든 장면 맵을 작은 칸 규칙으로, 판 단면을 칸 규칙표로
- assets/graphics/maps/S_*.json(34개), tools/scene_maps/scene_v2.py: 옛 형식(그림 조각 좌표를 담은 "네이티브") 장면 맵 34개를 같은 ID의 형식 2로 옮김. 성벽 기둥(`swall_u`·`swall_v`)과 성문 조각은 `swall` 줄·성문 물체, `b` 다리 칸은 다리 판 물체(`sbridge_u/v`, tools/scene_maps/small_bridge.py: 전투 다리의 반 크기 — 옛 게임이 반으로 줄여 그리던 그대로), `c` 성벽 블록은 `swall` 줄, `h` 절벽 칸은 높이 2. 작은 칸 데이터가 없는 `S_camp`·`S_peach`·`S_village`는 쓰는 장면이 없어 index.json maps에서 뺌(파일 삭제는 결정 대기) — 사용자: 전부 작은칸 단위로, 규칙이 어긋난 부분 없이
- internal/gui(assets.go·field.go·field_board.go 삭제·scene_maps_test.go), tools/scene_maps(build.py·compose.py·export.mjs·trees.py·zhuo.py 삭제), cmd/_walkmap: 장면용 옛 형식 읽기·그리기(small_props·small_faces·highland 천장·cliff_repeat·small_snap·소품 그림자·판 잘라내기·성벽 기둥 그림자 대체)와 옛 형식 빌드 스크립트, 맵별 판 굽기(maps/board/, 신선도 테스트, `_walkmap` 훅)를 지움. 전투 맵의 네이티브 그리기는 그대로 — 한 형식, 한 벌의 규칙
- internal/scenemap(plan.go `section`·`topCuts`·성벽 줄과 물체 성벽의 단면, catalog.go `Board`·`Cut`·`Cuts`), assets/graphics/scene.json(`board`, `walls.*.cut`, `heights.3/4.cut`, `cuts`), tools/scene_maps/diorama.py(맵 굽기 → 조각 키트), assets_candidate/tiles·map/extra.png: 판 단면을 칸 규칙표로 — 앞 변의 작은 칸마다 땅 글자로 고른 단면 조각(`board_<집안>_pu/pv_<k>`, 네 갈래), 성벽 줄·성벽 통로·물체 성벽은 앞 변에 닿으면 자기 단면 조각. 단면은 평면층 끝에 놓여 바닥과 함께 구워지고, 실내 기단도 56px로 같은 깊이 — 맵마다의 그림·예외 없이 칸 규칙만으로
- tools/scene_maps/tall_cliff.py, assets_candidate/tiles: 옛 형식만 쓰던 `lcliff_*`·`swall_*_up`을 지움
- assets/graphics/scene.json(`walkable`에 `b`), maps/S_army_camp.json·S_road.json, assets/scenes/ch15.json: 옛 형식 맵 위에서는 검사하지 않던 장면 걸음이 형식 2 걸음 규칙에 걸린 곳 — 다리 칸은 걸을 수 있게(2장 황보숭이 해자 다리를 건넘), 2장 조조·장비·의병 퇴장 길의 나무 셋·덤불 둘을 빼고 깃발을 두 칸 옆으로, 3장 장비가 지나는 이정표를 한 칸 옆으로, 15장 순유가 술상을 돌아가게(`Via`) — 장면 걸음 검사(`TestSceneWalksStayOnOpenGround`)를 모든 맵에
- docs/plan-small-tile-maps.md(새), presentation-scene.md, tools-build.md, .claude/skills/pixel-iso-kit/SKILL.md

## 2026-11-14 탁군 성벽 끝·그림자, 물체로 놓은 성벽 단면, 안 쓰는 저택 그림 삭제
- tools/scene_maps/diorama.py, internal/gui/assets.go: S_zhuo(형식 1)의 v 방향 성벽 기둥(`swall_v`)은 작은 칸에서 반 칸 어긋나 있어 판 앞 변을 걸친 기둥이 빠지면 반 칸이 비었음 → 그 기둥 그림 중 판 안쪽 부분을 단면 조각에 함께 구워 성벽이 판 끝까지 닿고 거기서 잘림. 옛 성벽 기둥(`swall_u`·`swall_v`)의 그림자는 기둥마다 그림에서 떨어뜨린 그림자(타구가 톱니로 찍힘) 대신 형식 2 성벽과 같은 띠(`swall2_shade_pv`·`_pu`) — 사용자: 맨 왼쪽 성벽이 끊어지고 초원이 보임, 성벽 그림자가 뾰족뾰족함
- internal/scenemap/plan.go(`runsOn`), tools/scene_maps/diorama.py(`kit_cut`, `object_wall_cuts`): 물체로 한 칸씩 놓은 성벽(허도 `pwall_u`, `cwall_<mask>` 조각)이 격자 끝에 닿으면 끝 조각(`_end_m`·`_end_p`) 대신 곧은 조각을 놓아 판 밖으로 이어지게 하고(앞·뒤 변 모두, 뒤 변은 단면 없이 그냥 끝남), 앞 변에서는 그 성벽 키트의 몸체(gen_pixel_palace·gen_pixel_compound)를 판 끝에서 잘라 단면(돌 기초 켜, 회벽 겉칠 속의 다진 흙, 기와 단면)을 구움. 줄로 놓은 담장(`cwall`)도 같은 방식, 줄·물체의 색(tint)을 따름 — 사용자: 물체로 놓은 성벽도 판 앞 변에서 단면을 보이게
- assets_candidate/tools/gen_pixel_palace.py, assets_candidate/tiles(mansion_cao·mansion_liu.png 삭제), tiles.json, assets/graphics/scene.json(footprints), map/extra.png·index.json(build_extra.py), docs/presentation-explore.md, .claude/skills/pixel-iso-kit/SKILL.md: 쓰지 않는 저택 그림 `mansion_cao`·`mansion_liu`와 그 몸체 코드를 지움 — 두 저택은 이제 hall_u/hall_v 묶음(11-13)

## 2026-11-13 담장·솟을대문 키트와 색 곱하기, 조조 저택에 담
- assets_candidate/tools/gen_pixel_compound.py(새), assets_candidate/tiles/cwall_*·cgate_*(새), assets/graphics/map/extra.png, index.json: 사람 키만 한 흰 회벽·검은 기와 담(작은 칸마다 이웃 마스크로 고르는 16조각: 직선·모서리·끝·갈림길·기둥)과 솟을대문(열림·닫힘, u·v, 작은 칸 4개, 가운데 2칸 통로)을 회색으로만, 몸체·기와·나무 층을 따로 그림 — 사용자: 성벽·성문 방식 위에 낮은 담과 대문 키트, 색을 곱해 흙담·붉은 담·관청 담으로 쓰게
- internal/scenemap/format.go, catalog.go, plan.go, assets/graphics/scene.json: 물체·성벽 줄 끝에 색 객체(`{"body","roof","wood"}`), `layers`(`<이름>_wood`·`<이름>_roof` 층 그림을 함께 그림), 성벽 무리 `piece`(칸마다 이웃 마스크 그림), `cwall`·`cgate_open/closed` 등록, `Draw.Tint`; internal/gui/field_scene.go `drawPlan`이 ColorScale로 곱함 — 게임은 미리 그린 그림에 색만 곱하고 따로 계산해 그리지 않음
- tools/scene_maps/xudu.py, assets/graphics/maps/S_xudu.json: 조조의 저택을 u 2~21·v 10~20 담으로 두르고 앞 담(v 20) 가운데에 열린 솟을대문(문 점 12, 통로 (11, 20)·(12, 20) = 탐험 출구 자리, 나무 #8c5a40), 본채·곁채·디딤돌을 반 칸 +u로 옮겨 문과 일직선, 뒤뜰·정자·태호석을 담 안으로, 문 앞 포석 — 출구·문지기·병사 자리는 그대로
- tools/scene_maps/scene_ascii.py: 색 객체가 붙은 물체·성벽 줄을 읽음
- docs/presentation-scene.md(색 곱하기, 담장·솟을대문), .claude/skills/pixel-iso-kit/SKILL.md 조각 표

## 2026-11-13 장면 맵을 디오라마 판으로
- tools/scene_maps/diorama.py(새), assets/graphics/maps/board/*(새, 81개 맵): 장면 맵의 앞 두 변(+u, +v) 밑에 땅 단면(야외 56px: 풀 뿌리·겉흙·자갈 흙·진흙·자갈층·암반, 실내 40px: 마루 끝·다듬은 돌 기단)과 앞 변에 닿은 성벽·성벽 통로의 잘린 면(겉 벽돌 켜, 속 막돌)을 화소 아이소 키트 방식으로 미리 구워 맵마다 그림 묶음과 자리 json으로 씀 — 사용자: 맵이 검정 위에서 딱 끊기고 성벽이 땅 밖으로 삐져나옴, 시안 4번(디오라마 단면) 선택, 게임에서 벡터로 계산하지 말고 그림을 미리 구울 것
- internal/scenemap/plan.go, catalog.go: 판(격자) 앞 변을 넘는 물체는 통째로 빼고(방 뒷벽·모서리 기둥은 남김, `OnBoard`), 판 밖 성벽·성문 칸은 놓지 않으며 판 끝으로 이어지는 성벽 줄은 끝 성가퀴·그림자를 두지 않음, 성벽 위 통로 높이는 판 밖으로 이어지는 것으로 보아 앞 변 쪽 옆면·담을 세우지 않음 — 반쯤 잘린 그림 없이 판 끝에서 깔끔히 자르고 그 자리는 구운 단면이 채움
- internal/gui/field_board.go(새), field.go, assets.go: 판 그림을 불러 단면은 바닥 바로 위에, 잘린 면은 그 칸 성벽 조각 바로 뒤로 정렬해 그림. 형식 1 맵은 불러올 때 같은 규칙으로 소품·풀 장식을 뺌(`trimToBoard`, S_zhuo 성벽이 18·16칸까지 뻗던 것이 판 끝에서 멈춤) — 두 형식을 같은 데이터·같은 그리기로
- cmd/_walkmap: `-fmt`가 그 맵의 판도 다시 구움; internal/gui/uidemo_scenemap.go: `-node fit`으로 맵 전체 보기; internal/gui/field_board_test.go, internal/scenemap/board_test.go: 판이 맵보다 낡으면 실패, 판 규칙 — 맵 빌드 스크립트가 따로 손대지 않아도 판이 따라오게
- docs/presentation-scene.md(판 단면), tools-build.md

## 2026-11-13 허도 궁성 벽·궁문 이음, 두 저택을 탁현 저택 방식으로
- assets_candidate/tools/gen_pixel_palace.py, assets_candidate/tiles/(pwall_u·palace_gate·pwall_u_end_m/p·pwall_u_gate_m/p), assets/graphics/map/extra.png, index.json: pwall_u 한 칸 그림이 몸체 소유를 0으로 고정해 7칸짜리 벽을 통째로 담고 있었음(칸마다 앞뒤 3칸씩 삐져나와 땅 밖·궁문 속으로 겹침) → 칸 소유로 잘라 한 칸만, 땅 끝에서 끝나는 끝 칸(pwall_u_end_m/p, 기와 덮개가 끝면으로 내려앉음) 추가. 궁문은 벽과 함께 한 번에 렌더해 더 가까운 쪽이 픽셀을 갖게 함: 벽이 기단을 건너 문루 옆벽에 닿고(그 부분은 palace_gate 그림), 기단 양옆 칸(pwall_u_gate_m/p)은 문루가 가리는 부분을 빼고 그려 그리는 순서와 상관없이 맞물림 — 사용자: 성벽이 삐져나오고 관문과 성벽이 이상하다
- tools/scene_maps/xudu.py, assets/graphics/maps/S_xudu.json: 유비의 저택을 탁현 소쌍 저택처럼(hall_u 한 채, 매화 정원·등롱 둘·디딤돌, 곁에 채마밭·우물 — 허도에서 채소를 기르던 연의 장면), 조조의 저택은 같은 집의 확장(본채 hall_u + 마주 보는 곁채 hall_v 둘, 넓은 포석 마당·깃발·등롱, 뒤뜰 소나무·매화·정자·태호석). mansion_cao/mansion_liu 그림은 더 쓰지 않음(키트에 남겨 둠). 출구 자리는 그대로(유비 At 11,40·Object 11,36, 조조 At 11,20·Object 11,15, 궁궐 At 28,7·Object 28,4) — 사용자: 저택이 이상하다, 탁현 소쌍 저택을 유비 저택으로, 조조 저택은 그걸 확장해서

## 2026-11-13 망탕산 마을에서 언덕을 빼고 울타리와 숲으로
- tools/scene_maps/mangdang.py, assets/graphics/maps/S_mangdang.json: 뒤쪽 높이 2 벼랑(4장 단양 마을에서 물려받음)을 없애 땅을 평평하게, 마을 네 변을 울타리로 두르고(뒤 두 변·모서리 울타리 추가) 놀이 칸 밖 여백에 소나무·활엽수 숲(뒤는 빽빽, 앞은 성기게, 길과 동쪽 들어오는 길목은 비움), 앞으로 내려가는 길과 동쪽 길을 땅 끝까지 이음 — 사용자: 언덕이 더 어색하다, 울타리로 둘러싸인 나무 많은 마을로

## 2026-11-13 허도·하비에 주점·대장간, 19장 남쪽 길·20장 망탕산을 탐험으로
- 결정(사용자): 허도·하비 정도 도시엔 주점·대장간·도구점이 다 있어야 함. 19장은 원소 진영을 떠나 추격에 대비하는 길에서 종군 상인과 일행 대화, 손건에게 말을 걸면 예외적으로 곧바로 전투. 망탕산은 장비에게 말을 걸어 출진 — 14장 서주 뒤로 B16~B20 다섯 판 동안 주점이 없었다
- tools/scene_maps/xudu.py·assets/graphics/maps/S_xudu.json: 관청 옆 집을 주점(`tavern`)과 술독으로. tools/scene_maps/xiapi_inner.py `--dry`·S_xiapi.json: 곡물 창고 쪽 집을 주점으로(16장 물에 잠긴 성안은 그대로). assets/data/shops.json: `xudu`(서주 도구점과 같은 물건)·`xudu_tavern`
- assets/scenario/hero/explore17.json·explore18.json: 도구점·주점·대장간(서주의 가게 실내 다시 씀, 주점 손님 한마디)
- assets/scenario/hero/explore19.json(새)·story19.json: 막사 뒤 남쪽 밤길(`S_field_road`) — 간옹·미축·미방, 종군 상인, 손건 출진(B19 `Forced`라 출전 준비 없음)
- assets/scenario/hero/explore20.json(새)·story20.json·assets/scenes/ch20.json, tools/scene_maps/mangdang.py: 채양 소식을 탐험의 Opening으로, 일행 전원 대화, 집 앞 술독 옆 주모(`tavern`), 장비 출진. 진도 대사 "채비가 되면 장 장군께 말씀하십시오"
- docs/presentation-explore.md 17~20장 줄

## 2026-11-13 떠났다 돌아온 장수는 빠진 판만큼 레벨을 더 받는다
- 결정(사용자): 이탈했다 다시 들어온 장수(장비·관우·조운 등)는 전투에 빠진 만큼 레벨이 더해져야 함. 예전엔 `leave`가 인물을 지워, 다시 `join`하면 정의 레벨에서 그 판 합류 레벨로 새로 올라오고 배운 특성·레벨이 사라졌다 · 영향: logic-growth.md
- internal/core/types.go(`State.Away`, `Character.Left`), engine.go(`dismiss`가 Away에 보관), growth.go(`welcome`), battle_events.go(전투 중 join도 welcome), api.go(Away도 데이터 맞춤·세이브 검사), internal/core/away_test.go: 돌아오는 판 스테이지 레벨 − 떠날 때 다음 판 스테이지 레벨만큼 더하고 합류 레벨을 바닥으로. 지금 이야기에선 조운 +9(B13→B19), 관우 +3(B18→B20), 장비·번궁·고순 +2(B19→B20), 손건·미축·미방 +0(빠진 판 없음)

## 2026-11-13 장비는 망탕산 산속 마을에, 20장 망탕산 전투에서 관우가 채양을 벤다
- 결정(사용자): 장비가 있던 곳을 여남 고성에서 망탕산 산속 마을로. 현령을 내쫓는 일, 유비의 "그때 그 산채에……!", 진도의 따로 된 사연(13장 태산 산채)은 뺌 — 유비가 생색내는 것 같고 괜한 사연이라. 19장은 재회까지, 채양 소식부터 20장. 관우 등장에 장비의 의심은 없음(채양이 급했고 관우가 오자마자 채양을 벴으니). 관우는 관평·주창·진진과 함께, 미방은 미축과 함께 원소 진영에서 합류. 진진은 궁병, 진도는 장창병 · 영향: fullstory 19·20장, 진도·번아 소개
- tools/scene_maps/mangdang.py(새), assets/graphics/maps/S_mangdang.json, index.json: 망탕산 산속 마을 — 4장 단양 산자락 마을을 평화로운 모습으로(불탄 집을 성한 집으로, 싸움 흔적 뺌, 소나무 더함, 풀빛 조금 어둡게) — 맞는 산골 마을 맵이 이미 있어 다시 씀
- assets/scenario/hero/story19.json·assets/scenes/ch19.json: 막사에 미방이 미축과 함께 옴("형님 뒤만 따라 산길로 숨어 다녔습니다…"), 미축이 장비의 소식을 망탕산으로, 진진에게 "운장에게 망탕산으로 와 달라", 미방 재합류(`join-mifang-2`). 고성 장면을 망탕산 산속 마을 재회로(진도는 "진도라 합니다. 예주 사람입니다."만, 장비가 "창 솜씨가 보통이 아니길래, 형 찾으러 같이 가자고 했지 뭐유")
- assets/scenario/hero/story20.json·assets/scenes/ch20.json(새), scenario.json(20장): 마을 사람이 채양의 조조군이 산을 오른다고 알림 → 유비 "마을을 등지고 싸우면 마을이 다친다. 산길을 내려가며 막는다." → B20 → 산기슭에서 관우·관평·주창·진진과 재회, 관우 "그 은혜는 언젠가 갚아야 할 것입니다"
- assets/data/characters_story.json: 채양(`caiyang`, 위), 주창(`zhoucang`, 중보병, Playable), 마을 사람(`villager`, 대사용 틀), 관평 정의 레벨 3→20, 진진 서생→궁병(단궁·가죽 갑옷), 진도 경보병→장창병(철창), 진도 소개글에서 여남·태산 사연 뺌
- internal/core/campaign_content_test.go: B20까지, 관우·관평·주창·진진·미방 합류 기대
- tools/mapgen/layouts/hero/map20.txt → assets/scenario/hero/maps/map20.json: 망탕산 20×20 새 낮 맵 — 위 모서리에 산속 마을 한 칸(1,1)과 빈터, 산·벼랑 사이로 굽이치는 산길(평지)이 아래 모서리까지, 동쪽 숲 골짜기(막다른 곳) 하나·서쪽 숲 웅덩이 하나. 풀색은 영천 값(−4/0.95) — 산이 막아 길 밖으로는 못 가고, 산길에서 밀고 내려가는 싸움이 되게
- assets/scenario/hero/stage20.json B20 망탕산 전투: 유비·장비 필수(장비가 쓰러지면 패배), 최대 6. 조조군(`wei`, 병사 Shift −0.07) — 산길 앞 무리 셋 곧장 돌격, 동쪽 골짜기 둘 react, 채양(대장)·호위 넷 hold(3라운드나 앞 무리 전멸 때 돌격), 뒤 둘 react, 3라운드 적 차례에 기병 둘 증원. 4라운드(또는 유비·장비가 산길 중턱에 들어서면) 적 차례에 관우·관평·주창·진진이 아래 모서리에서 `join`, 채양이 살아 있으면 관우 앞으로 나와 일기토 — 관우가 한칼에 벰(채양 사망). 채양이 쓰러지면 골짜기 무리는 골짜기 끝으로 도주, 전원 사기 −20·공격 −10. 승리는 조조군 전멸, 보상 1000. 처음 판(증원 셋)은 ai 3/5라 증원 보병을 빼 진도·간옹·손건·조운 편성 9/10, 미축·손건 편성 3/5, 번아·미축·번궁 편성 1/5
- tools/mapgen/layouts/hero/stage20.txt: `stage_ascii.py dump` 배치 그림 — 배치 확인용

## 2026-11-13 서주에서 장비가 남아 막고, 고성에서 번아·진도
- assets/scenario/hero/stage18.json: 패배 조건에 "장비가 쓰러진다" — 이 전투는 유비·장비 둘 다 살아야 함(사용자). 난이도는 그대로 두어 AI 5/10(사용자: 5/10이면 됨)
- assets/scenario/hero/story18.json·assets/scenes/ch18.json: 18장 끝을 장면으로 — 서주를 빠져나온 밤 유비(말, 지친 몸짓)·장비(말)·간옹, 화면 밖 추격 함성, 장비가 남아 막겠다며 "헌화! 형 잘 모셔야 돼!…", 간옹 "난 두 번 죽기 싫어!", 장비가 함성 쪽으로 달려가고 암전 → 원소 진영(사용자 대사)
- assets/data/characters_story.json(진도 `chendao`, Playable), assets/scenario/hero/story19.json·assets/scenes/ch19.json: 고성에서 장비가 길을 잃었다 번아를 만나 여남에 닿았고 진도의 도움으로 성에 자리 잡았다고 함, 번아·진도 합류 — 진도는 13장 태산 산채에서 번아와 함께 풀려난 예주 사람으로(유비에게 받은 은혜)
- internal/core/campaign_content_test.go: 번아·진도 합류 기대

## 2026-11-13 18장 하비를 걸어 다니게, 원술 이야기 뺌, 헌제가 떠나보낸 종친
- assets/scenario/hero/story18.json·explore18.json(새), assets/scenes/ch18.json: 하비 의논 장면(원술의 죽음·꿀물, 서주 의논)을 빼고 18장을 탐험으로 — 물이 빠진 하비 거리를 걷다 관청에 들면 간옹의 급보(음악 바뀜), 출진은 장비에게(관우는 "하비는 제가 지키겠습니다."만) — 사용자 지시
- assets/scenario/hero/story17.json·explore17.json: 의대조 끝 헌제 "좋소. 그것이 짐의 뜻이오. 짐은 유화도, 유장도 모두 그렇게 떠나보냈소. 그리고 지금도 기다리고 있소." / "황숙도…… 기다리겠소.", 허도 거리 노인의 소문(종친 도령들을 하나둘 밖으로 내보내셨다지) — 헌제가 종친을 일부러 밖에 심는다는 해석을 은근히(사용자)
- docs/fullstory.md, docs/presentation-explore.md(18장 줄)

## 2026-11-13 의대조에서 동승의 서명 요청 뺌, "국구" 대신 "동 장군"
- assets/scenario/hero/story17.json·story18.json, docs/fullstory.md: `c17-i04`(동승이 이름 올린 이들을 대며 서명을 청함) 삭제 — 뒤이은 유비의 "그리해 봐야 힘이 없습니다"가 서명을 꺼리는 비겁함으로 읽혔다(사용자). 유비는 밤에 동승이 옥대의 비밀을 알릴 때 이미 이름을 올린 것으로 치고, 의대조 끝은 "……폐하. 뜻을 받들겠습니다."
- 같은 파일: "국구"(낯선 말) → 동승의 당시 벼슬 거기장군을 따 "동승 장군"·"동 장군"
- `c17-death` 궁문 앞을 낮으로 — 의대조가 관청 뒤 곧바로라서

## 2026-11-13 유비 저택 안을 수수하게, 장비 "막을 수는 있을 것 같슈!"
- tools/scene_maps/liu_house.py(새), assets/graphics/maps/S_liu_house.json, assets/scenario/hero/explore17.json·assets/scenes/ch17.json: 유비 저택 안을 3장 조조의 낙양 저택(붉은 칠 벽·금 병풍·단·휘장) 대신 같은 방·같은 가구 자리의 수수한 방(널마루와 갈대 자리, 흰 회벽, 나무 기둥, 종이 병풍, 촛대 하나)으로 — 빨강·금빛이 황실급으로 화려하다(사용자)
- assets/scenario/hero/story17.json `c17-h23`: "막을 수는 있을 것 같슈!"(사용자)

## 2026-11-13 흩어진 형제들의 소식은 미축이, 진진은 한 번 더 관우에게
- 결정(사용자): 18장 끝 유비 곁엔 간옹만, 미축도 흩어졌다가 진진이 관우에게 편지를 전할 무렵 원소 진영의 유비를 찾아와 장비(번궁과 고성)의 소식을 전함 → 유비 "두 아우의 소식을 다 알았으니 거리낄 것이 없다", 진진에게 한 번 더 관우를 여남 고성으로 부르게 함(진진은 아직 합류하지 않음) / 안량 소식은 "수염이 긴 장수"로만, 원소는 "현덕 공의 아우 가운데 그런 사람이 있지 않소?"(반동탁 연합에서 본 사이) / 원소의 편지 분부 뒤 곧바로 유비의 막사 / 16장 손건 "성안의 식량 사정을 챙기겠습니다"(잇속을 챙기는 듯해서)
- assets/scenario/hero/story16.json·story18.json·story19.json, assets/scenes/ch18.json·ch19.json, internal/core/campaign_content_test.go(진진 미합류·미축 재합류), docs/fullstory.md. B19는 넷(유비·간옹·손건·미축)으로 AI 10/10, 6라운드

## 2026-11-13 18장 하비는 물이 빠진 맵으로, 재물 대사
- tools/scene_maps/xiapi_inner.py(`--dry`), assets/graphics/maps/S_xiapi.json(새), assets/scenes/ch18.json: 18장 하비 의논·급보를 몇 달 뒤의 마른 하비(`S_xiapi`: 마당은 풀, 물웅덩이·바퀴 자국·떠밀린 지푸라기 없음, 진흙 얼룩 없는 집)로 — 16장의 잠긴 뒤 젖은 동네를 그대로 쓰니 이상했다(사용자)
- assets/scenario/hero/story17.json: 재물 장면 — 고을 이름(여강·구강·진국)과 "오수전"을 빼고 "이게 다 돈이고 보물입니다", 유비는 돈과 재물은 미축에게, 곡식과 기구는 고을에 돌려주려 하고 미축이 상단으로 실어 나르겠다며 호응(사용자)

## 2026-11-13 17장 흐름 다시: 논영회 문밖 목소리, 사냥 뺌, 동승은 밤, 관청 뒤 곧바로 의대조
- 결정(사용자): 논영회의 관우·장비는 문밖 목소리로(허저가 막고 장비가 따지고 조조가 들임) → "고기와 술을 가져왔소?" → "현덕에게는 번쾌가 있구려!"(홍문연의 번쾌와 백정 번쾌) / 허전 사냥 뺌 / 논영회 뒤 밤에 유비의 저택으로 오면 동승이 옥대의 비밀을 알리고 유비는 "때를 엿보겠다" / 관청에서 원술을 치기로 한 뒤 곧바로 궁궐 의대조(유비가 먼저 원술을 치러 간다고 아뢰고 밖에서 호응하겠다 함) / 정욱의 "범을 산에 놓아 주는 격"에 조조 "무슨 말인지 아오. 하지만 한번 보고 싶소. 늑대인지 개인지." / 안 3 "승상 곁에 오래 있다 보니 배운 것이지요"
- assets/scenario/hero/story17.json·explore17.json·assets/scenes/ch17.json: 위 흐름, `c17-step` 순서 바꿈(동승 5→6, 관청 6→7 → `c17-edict`로 바로), 밤은 3~5
- ../assets_candidate/tools/gen_pixel_palace.py, tiles/mansion_liu.png, assets/graphics/map/extra.png: 유비 저택을 회갈색 흙담·나무 판자 문·칠 없는 기둥으로 — 붉은 칠·금징·황토색이 황실급으로 화려하다(사용자)

## 2026-11-13 논영회 번개·너스레, 서주성의 조조군을 서쪽 강 너머로
- assets/scenario/hero/story17.json·assets/scenes/ch17.json: "형주의 유경승은 어떠십니까?"(말투), 유비의 변명 뒤 조조 "……현덕, 너스레가 많이 늘었구려."(`c17-h18b`), 번개를 `lightning` 효과로 — 사용자 지시
- internal/gui/scene_shot.go, internal/gui/scenario_test.go, docs/presentation-scene.md: 장면 효과 `lightning`(단번에 하얘졌다가 잠깐 머문 뒤 2초쯤 서서히 돌아옴) — 번개가 "확 밝았다가 서서히 원래 화면으로"(사용자)
- internal/core/waypoint_test.go: 떠났다 돌아오는 장수(손건 18→19장)를 노드 순서대로 따짐 — 떠남을 영구로 보던 가정이 새 장에서 틀림
- assets/scenario/hero/stage18.json: 조조 본대(조조·허저·서황·장료·하후돈과 병사 20)를 서쪽 강 북쪽 (0~5, 5~11)에서, 모두 서주성으로 행군(하후돈도), 장패·손관은 서쪽 끝에서 — 대군이 좁은 서쪽 다리로 몰려 성으로 가고 유비는 동쪽 다리로 빠져 마주치는 병력이 적게(사용자). AI 9/10, 14.8라운드

## 2026-11-13 원소를 바보로 두지 않음·하비 성안은 짧게
- 결정(사용자): 안량 때 유비는 "운장이라는 보장이 있느냐"로 받고 원소는 직접 확인하겠다고 물림, 문추 때 원소가 제 눈으로 보고 와서 "아닐 수도 있다 하지 않았소?"라고 우아하게 되묻고 유비가 "맞다, 그러니 축하드린다 — 편지 한 통이면 운장이 온다"로 뒤집음, 원소가 웃으며 진진을 붙여 줌. 앞 초안의 "안량은 운장이 아니었고…"라는 원소 대사는 원소를 바보로 만들어 거절됨
- 결정(사용자): 하비 성안은 짧게 — 수습하러 흩어지고 곧바로 백문루 부름
- assets/scenario/hero/story19.json·assets/scenes/ch19.json(`c19-y-c1`·`c19-y10`~`y27`·`c19-dead1/2`), story16.json·ch16.json(`c16-inner` 7줄), docs/fullstory.md 16장 S#2·19장 S#2·S#3
- assets/scenario/hero/maps/map12.json·stage18.json: (22,1) 나무를 성 한 칸(동쪽 끝 소성)으로 바꿔 B18이 map12를 함께 씀, map18.json·layouts/hero/map18.txt 삭제. B18을 새로 짬 — 유비·장비가 북쪽(B12 출진 칸)에서 서주성의 차주(장수, 성안 react, 7라운드나 문지기 둘이 쓰러지면 직접 나와 assault)를 치고, 차주가 쓰러지는 순간 북쪽 끝에서 조조·허저·서황·장료(성으로 march)와 하후돈(assault), 서쪽 끝에서 장패·손관 무리(assault)가 나타나며 전령 둘(하비 포위, 손건 "원소가 손을 잡겠다, 청주로")이 컷신으로 와서 말하고 떠난 뒤 목표가 "유비가 동쪽 끝 소성에 닿는다"로 바뀜. 유비가 마을과 다리에 있으면 다음 차례에 우금·이전이 소성 앞에 매복. 유대·왕충 삭제. 성문 칸이 아니라 문 안쪽에 문지기를 둠(문 칸 위의 수비병은 회복·방어 보정으로 AI가 10라운드 넘게 막혔다), 차주는 commander가 아닌 officer(근위병 승급 Lv35에 성 칸 회복이 붙어 유비를 혼자 쓰러뜨렸다) — 사용자 설계(하비에서 관우·손건이 갈라진 뒤 차주를 치러 감). `_balance -player ai` 10시드 8/10(시드 11~20 7/10), 평균 14.7라운드

## 2026-11-13 인수는 전투 밖에서만, 승급으로 벗겨진 무기는 초록 안내로
- 결정: 인수는 탐험·출전 준비·배치 중에만 쓴다. 전투 중에는 거부하고, 도구 메뉴에서 인수를 고르면 쓰는 곳을 알리는 알림(부목표 달성 알림과 같은 금색)만 뜬다. 승급해서 새 병종이 들 수 없게 된 장비는 창고로 돌리고, 새 장비는 저절로 끼우지 않고 초록 안내로 이끈다 · 이유: 사용자 "인수는 비전투시 … 보병이 창병으로 갔을때의 무기, 경기병이 궁기병으로 갔을때의 무기, 이때 생기는 딜레마가 사라질거같아", "전투 중 인수는 그냥 거부되고 … toast". 전투 중 승급은 병종만 바꾸고 무기는 두어 검 든 장창병·창 든 궁기병이 생겼고, 전투 중엔 장비를 못 바꿨다. 잃는 것: 승급으로 병력·병법을 채우는 전투 중 회복 전술 · 영향 문서: design.md, logic-growth.md 4절, logic-combat.md, data-item.md, presentation-ui.md
- internal/core/combat.go(`useItem`), api.go(`LegalActions`), formation.go: 전투 중 인수는 `PromoteAway`, 합법 명령에서 뺌, 전투 중 승급(`promote`) 삭제. `promoteAway`가 새 병종이 못 드는 장비를 창고로 돌리고 `unequip` 이벤트
- internal/gui/command.go·events.go·insu.go(`insuWhere`)·party.go: 전투 도구 메뉴의 인수는 누르면 알림, `PromoteAway` 한국어 문구, 소지품의 쓰는 곳 "탐험 · 관리 · 소지품, 출전 준비 · 소지품"
- internal/gui/gear_guide.go·equipment_window.go·officer_cards.go·sortie.go: 초록 안내가 "그 칸에 맞는 아무 장비"(`gearTarget.piece` 빈 값)도 이끔 — 승급으로 벗겨진 무기 칸, 장비 창에서는 목록 전체에 테두리. 안내 자리(`guidePlace`)에 출전 준비 추가, 출전 준비 화면에서는 장수 줄 → `장비` 탭에 테두리
- internal/gui/command.go·windows.go·game.go·player.go·effects.go·field.go, uidemo_branch.go·uidemo_branch_deputy.go(삭제): 전투 중 갈래 고르기 단계, 전투 중 승급 연출(인수가 머리 위로, 흰 실루엣, 빛 알갱이)과 그 데모 삭제 — 쓰이는 곳이 없어짐. 효과 그림(`promote_gather`·`promote` FX 시트)은 assets에 남아 있음
- docs/archive-battle-promotion-fx.md(새), git 태그 `archive/battle-promotion-fx`(5147a31): 지운 승급 연출 코드와 흐름을 보관 — 탐험·출전 준비 승급에 다시 쓸 수 있게
- internal/core/promotion_away_test.go·core_test.go·traits_test.go, internal/gui/look_test.go: 전투 중 거부, 승급 시 장비 반환, 탐험에서 갈래 둘 고르기와 벗겨진 무기 칸 안내를 시험

## 2026-11-13 하비 성안·원술의 재물·국의로 푸는 원소의 웃음
- 결정(사용자): 16장 전투 뒤 성 안을 먼저 살피고 백성을 구하라 명한 뒤 조조의 부름으로 백문루로 / 광릉 전투 뒤 원술이 약탈해 쌓은 재물을 찾아 미축에게 빚을 갚음 / 19장 원소는 겉으로 유비의 말에 넘어간 듯 웃고, 진진이 국의의 일(공을 세우고 잔치에서 베임)로 그 웃음을 풀어 경고함
- tools/scene_maps/xiapi_inner.py(새), assets/graphics/maps/S_xiapi_inner.json: 하비 성안 — 왼쪽 아직 잠긴 단양 사람들 동네(초가), 가운데 마른 거리, 뒤 관아, 오른쪽 곡식 창고
- assets/scenario/hero/story16.json, assets/scenes/ch16.json: `c16-inner` 장면(백문루 앞)
- assets/scenario/hero/story17.json, assets/scenes/ch17.json: 광릉 전투 뒤 `c17-hoard` 장면(광릉 진영 맵 + 재물 소품)
- assets/scenario/hero/story19.json, assets/scenes/ch19.json: 원소 `c19-y23`·`c19-y23b`, 진진 `c19-n02`~`n03b`, 간옹 `c19-n04` — 원소가 곽도와 흉계를 짰다는 직접 전언 대신 국의의 선례로
- docs/fullstory.md: 16장 S#2, 17장 S#12, 19장 S#3·S#4 반영

## 2026-11-13 원술의 재물 소품(17장)
- ../assets_candidate/tools/gen_pixel_hoard.py(새 파일), tiles.json·map/extra.png·index.json: 장면 소품 `hoard_coin_chest`(오수전 꿰미가 쌓인 열린 칠기 궤짝)·`hoard_chests`(쇠띠·자물쇠 칠기 궤짝 더미)·`hoard_tools`(괭이·삽·낫을 기댄 농기구 시렁)·`hoard_silk`(비단 필 다섯 단)를 아이소 픽셀 키트로, 각 작은 칸 하나·피벗은 칸 중심·땅 그림자는 엔진이 깖 — 광릉 뒤 원술이 쌓아 둔 재물 장면(곡식은 기존 `grain_*`)

## 2026-11-12 전투 밖 인수 쓰기 · 주인 장비 자동 장착 없애고 초록 안내
- 결정: 인수는 탐험(걸을 때)과 출전 준비(배치 중 포함)에서도 쓴다. 소지품에서 지금 쓸 수 있는 것만 진하게, 누르면 장수 표(이름·병종·레벨)에서 골라 `승급하기`, 승급 창은 전투와 같은 것 · 이유: 사용자 "일반 탐험, 또는 출진상태에서도 인수를 사용할 수 있게 하자" · 영향 문서: data-item.md 3절, presentation-ui.md 장수 창·출전 준비, presentation-explore.md
- 결정: 주인(`Owner`) 있는 장비는 플레이어 게임에서 저절로 차지 않는다. 탐험 이벤트가 주면 그 지역에 있는 동안 초록 안내가 관리 → 장비 → 장착으로 이끈다 · 이유: 사용자 "장팔사모,청룡언월도는 자동장착 아닌데, 화계서는 자동장착되니 이상함 … 대장간을 나가면 그 가이드는 사라지고" · 영향 문서: data-item.md `Owner`, logic-campaign.md 장면 이동, presentation-ui.md, presentation-explore.md
- internal/core/formation.go: `promote`의 검사(갈래·단계·레벨·재고)를 `promotion`으로 떼고, 전투 밖 `promoteAway`(`Target`이 승급할 장수, 배치 중이면 그 유닛 병력·병법을 채움)·`awayPromotion`·공개 `PromotionsAway(item, id)`를 더함 — 전투와 같은 규칙을 한 곳에서
- internal/core/engine.go(`execute`): 전투 밖의 `item` 명령은 `promoteAway`로(인수가 아니면 `WrongPhase`) — 위 결정
- internal/core/growth.go: `CanLearn`의 "준비할 수 있는 때"를 `preparing`으로 떼어 인수와 같이 씀 — 학습과 인수가 같은 때 열리게
- internal/core/promotion_away_test.go(새 파일): 탐험·출전 준비에서 승급, 레벨·재고 부족, 다른 아이템, 이벤트 대사 중 거절 — 위 규칙 시험
- internal/core/waypoint.go(`arrive`), waypoint_test.go: 장면 이동은 아이템·장비를 채우기 전에 `OwnerPiece`를 돌려 그 지점까지 이야기가 준 주인 장비만 채움(1·2장 시작에 받지도 않은 화계서를 유비가 차고 있던 것), 시험은 3장 시작은 화계서·청룡언월도를 차고 1장 시작은 화계서가 창고에 — 자동 장착이 이상하다는 지적
- internal/gui/game.go(`assist`): 출전 노드의 `OwnerPiece`는 자동 진행·검증 실행에서만. 플레이어의 `Space`(추천 명령)가 화계서를 채우던 것을 막음. `record`가 `noteGearGrants`를 부름, 장수 창이 열려 있어도 승급 창(모달)을 그 위에 그림(`promotionOverWindow`, Esc는 승급 창부터 닫음) — 위 결정
- internal/gui/insu.go(새 파일): 소지품의 인수 쓰기 — `insuUsable`(진하게/여리게), 장수 표 `insuPicker`, `승급하기`(`insuActs`, 갈래가 여럿이면 병종 카드 `drawInsuBranches`), `useInsu` — 요청 A
- internal/gui/party.go, officer_window.go: 소지품 표가 쓸 수 있는 줄만 진하게(`dim`), 쓸 수 있는 인수를 누르면 인수 쓰기 보기, 인수의 쓰는 곳에 `관리 · 소지품`. 전환 탭이 인수 쓰기를 닫음 — 요청 A
- internal/gui/windows.go: 병종 카드 그리기를 `branchCards(dst, branch, pick)`로 떼어 전투(`drawBranches`)와 소지품이 같이 씀, 장수 창 위에 인수의 병종 카드 — 같은 창을 두 번 그리지 않게
- internal/gui/sortie.go: 출전 준비 할 일 줄 `출진` 왼쪽에 `소지품`(장수 창을 소지품 보기로) — 출진 전 인수 쓰기
- internal/gui/gear_guide.go(새 파일), hud_corner.go, officer_window.go, officer_cards.go, equipment_window.go: 초록 안내(`gearStep`·`guideRim`) — 관리 버튼, 주인 줄, `장비` 탭, 칸의 `바꾸기`, 장비 창의 칸·장비 줄·`○○로 바꾸기`(다른 장수 창이면 `닫기`, 표·소지품이면 `목록`). 지역을 나가거나 다 차면 끝, `길 안내` 끄면 숨김 — 요청 B
- internal/gui/gear_guide_test.go(새 파일): 2장 대장간 이벤트를 실제로 돌려 무기가 창고에 남고 안내가 관우→장비 순으로 가며, 길 안내 끄기·지역 떠나기에 사라짐을 시험
- internal/gui/uidemo_insu.go(새 파일): 데모 `insu`(소지품 → 장수 표 → 병종 카드 → 승급 창, `-node`가 전투 노드면 출전 준비의 `소지품`부터)·`gearguide`(주인 장비를 주는 첫 탐험 이벤트를 돌리고 안내를 따라 장착) — 화면 확인
- docs/data-item.md, logic-campaign.md, presentation-ui.md, presentation-explore.md: 위 규칙·화면

## 2026-11-12 장창병 남동(SE) 창 보이기
- internal/sprite/testdata/units/guanyu_heavy_cavalry.png: 기준 그림을 지금 시트로 다시 뽑음 — c68f7ca(관우 중기병 SE 탈진)가 `.spr`·yaml만 바꾸고 기준 그림을 두고 가서 `TestRenderMatchesExporter`가 실패했다
- tools/doteditor/units/pikeman.yaml, assets/sprites/pikeman.spr, internal/sprite/testdata/units/pikeman.png: SE 대기·걷기 전 프레임과 피격 1·2프레임에 창대 윗부분과 창날(철 `b`·붉은 술 `r`·외곽선)을 손에서 투구 왼쪽 바깥으로 기울여 그림. 피격 3·4(창을 내림)·공격·탈진·막기와 다른 방향은 그대로 — 사용자 "고순 장창병으로써 우하로 볼때, 창이 안보임". 원인: 3D 변환(grid3d.py) 때 SE에서 세운 창이 얼굴 한가운데(x=40, 17~28행)를 지나는데, 경보병에서 복사해 덮은 머리 상자(12행×15열)가 그 부분을 통째로 가려 손 아래 창 자루 끝만 남았다(장창병은 `front_weapon` 다시 그리기도 안 함). 얼굴을 가리지 않도록 창을 투구 바깥으로 빼서 SW·S처럼 읽히게 함
- 같은 파일들: 위 손 그림을 버리고 SE 대기·걷기 8프레임만 SW 프레임의 좌우 반전(x → 79−x)으로 바꾸고, 공격·피격·탈진·막기는 원래 그림으로 되돌림. 반전으로 뒤바뀌는 명암은 고치지 않음 — 사용자 "장창병 남동의 창 완전 이상해. 차라리 남서를 좌우 flip해", "대기,걷기만 그렇게 하고 창 공격은 냅둬. 그늘도 그대로 냅두고". 다시 만들 때: 스크래치 `pike/flip.py` 후 `tools/spritebuild/build.py units/pikeman.yaml`, golden `render()`

## 2026-11-12 난이도·병종 레벨 규칙·AI 동시 진행·전투 손보기(사용자 피드백 묶음)
- 결정: 난이도를 11-11 이전의 쉬움·보통·어려움으로 되돌린다(기준 레벨 기울기 1.5, 행동 XP 24%, 칸 수 보정, 일기토 1레벨, 합류 장수도 난이도만큼 옮김). 11-11~12의 완만한 곡선은 디버그 난이도 `flat_*`로 남김 · 이유: 사용자 "기존의 쉬움,보통,어려움(스테이지당 레벨이 2씩 오르고, 경험치 지금보단 잘주는거)으로 돌아가자" · 영향 문서: stage_lv_balance.md 1·1.2·2절, logic-growth.md 1·2절, logic-duel.md
- assets/data/game.json: 기본 `Rules`를 옛 값으로, `Difficulties` 쉬움 −0.15·130 / 보통 0·100 / 어려움 +0.15·85, `old_*` → `flat_*`(완만 쉬움·보통·어려움, 디버그) — 위 결정
- internal/content/stage_level_test.go, internal/core/difficulty_test.go·campaign_content_test.go·coalition_test.go·story_test.go: 기대값을 옛 곡선으로, 완만 곡선은 `flat_*`로 시험. 캠페인 시험의 차례 넘기기가 레벨업 학습 창을 닫고 넘김(`endTurn`) — 경험치가 늘어 전투 중 학습 창이 떠 `LearningPending`으로 멈췄다
- internal/core/engine.go(`promotedAt`), internal/content/spawn.go(`Data.PromotedFrom`): 병종은 레벨이 정한다 — 정해진 병종(인물·스폰 `Class`)보다 레벨이 낮으면 앞 단계로 내리고, 넘으면 첫 갈래로 올린다. 적·AI 동맹·템플릿 배치, 합류, 웨이포인트가 모두 이 하나를 쓴다 — 사용자 "고순이 레벨9인데 장창병으로 나옴 … 동맹군 또한 설정된 병종 그대로 나오는게 아니라 레벨을 고려 … 적도 마찬가지, 명확한 하나의 규칙으로". 지금 데이터에서 바뀌는 배치: 보통·어려움은 B03·B04 고순(경보병), 쉬움은 그 밖에 B09 장창병 셋·봉기(서생), B10 국의·노병 둘(궁병) · 영향 문서: logic-growth.md 4절, logic-traits.md
- internal/core/spawn_override_test.go: 레벨이 못 미치는 `Class` 덮어쓰기는 앞 단계로 내려옴을 시험, 저장 복원 시험은 0단계 병종(무도가)으로
- assets/data/classes.json(`Plan`): 보병 계열 Lv10 대비 → 대각공격(경보병·중보병·장창병·전차대·근위병), 중보병·근위병은 Lv20 대비 — 사용자 "적의 plan 특성으로 보병은 레벨 10에 대각공격"
- assets/data/classes.json(`turban` 황건적 새 병종), characters.json(`troop_turban` 병종), stage11.json(북해 황건 도적은 `Class: bandit`), internal/content/class_pools_test.go: 적병과 같되 순발 10→6·사기 15→9, 승급 없음. B01~B03 황건 잡병 전용 — 사용자 "황건적 병종을 따로 분리, 순발/사기를 낮추자, 1,2,3탄까지만 … 초반 난이도 낮추기용"
- internal/gui/ai_view.go, windows.go, internal/storage/storage.go: 설정 "AI 동시 진행" 항상(`together`)·보통(`spells`, 책략은 다른 행동과 겹쳐 재생하지 않음)·안 함(`one`) — 사용자
- assets/scenario/hero/stage16.json: 하비에 여포군 기병 다섯(북서·남동 각 하나, 남동 궁기병 하나, 남쪽 둘) — 사용자 "하비전투 너무 쉬움, 적 기병을 늘리자". `_balance -stage B16 -player ai -seeds 4`: 3/4·9.2라운드 → 2/4·15라운드
- assets/scenario/hero/maps/map09.json, stage09.json: 거록 (12~14, 10~11) 여섯 칸 산, (8~9, 6) 황무지 → 초원, 심배와 그 대사 삭제 — 사용자 "아래쪽으로 활을 공격하니 어렵다", "심배는 빼자, 너무 쌔다"
- assets/scenario/hero/maps/map10.json, stage10.json: 계교 여울 동남쪽 줄(13, 15~17)을 초원으로(기병이 건너는 여울 4칸 → 3칸), 패배 조건 "공손찬 퇴각" 삭제 — 사용자
- assets/scenario/hero/story16.json: 조조 "칼을 뽑은 보람" → "한번 떠본 보람"(칼을 들지 않으므로), 장료 "……살려주셨으니, 목숨값은 하겠습니다." — 사용자
- internal/gui/sound.go: 반복하는 배경음이 마지막 6초 동안 줄어들고 다시 돌 때 1초 동안 커짐(`loopEnvelope`) — 사용자 "백문루 bgm 마무리가 갑자기 끊어지는 느낌". 60초짜리 emerald-peaks가 끝 2초에 뚝 떨어진 뒤 바로 처음으로 돌았다
- assets/graphics/maps/S_road.json: 길 바닥 조각을 길 방향(16,8 픽셀)으로 복사해 바닥 끝까지 이음 — 사용자 "단양전 직전 시나리오에서 우하단 길이 잘려보임"(3장 c03-depart, 5·7장도 같은 맵)
- assets/graphics/maps/S_road.json: 풀 장식·나무가 바닥 가운데 마름모에만 있어 바닥 가장자리(오른쪽 길 끝 둘레 포함)가 맨 초원으로 잘려 보였다. 장식이 없는 바닥 칸 562개에 기존 밀도대로 풀 1~4포기(1032개)를, 길 줄(sy −1~3) 밖에는 나무 41그루(기존 나무 종류, 서로 3칸 이상 떨어짐)를 시드 고정으로 심음 — 사용자 "길만 늘어났고 우측에 초원의 꾸밈이라던가 나무는 여전히 쑥 잘려있어"
- docs/fullstory.md: 거록(심배 삭제·산), 계교(패배 조건), 백문루 대사

## 2026-11-12 백문루 포로: 밧줄 도트·호송병
- 결정: 백문루의 고순·진궁·여포·장료가 묶이지 않고 혼자 걸어 들어와 손짓까지 했다(사용자). 포로는 밧줄에 묶인 채 걷고 돌아보기만 하며, 호송병이 데리고 들고 난다. 밧줄은 사람마다 그리지 않고 팔~엉덩이를 두르는 고리 한 벌을 모든 비전투 시트에 얹는다(사용자 제안)
- internal/scenes/scenes.go: 배역 `Bound`(묶인 포로), 단계 `Bound`(false면 풀어 줌, true면 묶음) — 포로를 데이터로 표시하고 "결박을 풀어라" 뒤에 풀 수 있게
- internal/gui/scene_rope.go(새): 밧줄 아스키 도트(두 겹, 꼬인 가닥·그늘·1px 외곽선, 끝이 몸 뒤로 한 점 올라감)를 시트의 모든 칸에 피벗 기준으로 찍고, 밧줄 바깥으로 흔들려 나온 손은 지운다 — 비전투 시트는 몸 틀이 같아 한 무늬로 여포·장료·진궁·고순의 네 방향·걷기에 다 맞고, 시트에 구워 넣어 깊이 정렬·밤·흐려짐이 유닛과 같다
- internal/sprite/art.go: `Art.Variant(이름, Edit)` — 같은 시트·팔레트를 칸마다 고쳐 한 번 굽고 보관하는 변형(그림자는 공유)
- internal/gui/scene.go: 묶인 배우는 화자 줄의 저절로 하는 `action`, 비트 `Play`, `Pose`를 받지 않고 서 있으며 걷기·돌아보기만 한다. `Sprite` 단계도 밧줄을 유지한다(`tie`)
- internal/gui/scenario_test.go: 묶인 배역에 `Pose`가 있으면 실패 — 묶인 포로는 선다
- assets/scenes/ch16.json: 네 포로 `Bound`, 호송병#1·#2(경보병, 위) 추가 — 포로 뒤 한 칸씩 (13, 5)·(14, 5)에서 들어와 (6, 5)·(7, 5)에서 `NW`로 포로를 지키고, 나갈 때 앞장서 오른쪽으로 퇴장. c16-b20 마지막 줄 뒤 장료 `Bound: false` 후 호송병 퇴장, c16-b21의 장료 `Play: action` 삭제
- docs/presentation-scene.md, docs/fullstory.md(16장 S#3): 묶인 포로·호송병 연출 기록
- 확인: reports/rope/lubu-walk-in.png, lubu-bound-escorts.png, zhangliao-untied.png

## 2026-11-12 허도 새 맵: 궁문·조조 저택·유비 저택을 아이소 픽셀로
- 결정: 17장 허도 거리를 낙양 거리 재사용에서 새 맵 `S_xudu`로. 저택이 둘(조조·유비) 있어야 하고, 황궁 입구를 아이소 픽셀 방식으로 새로 그린다(사용자)
- ../assets_candidate/tools/gen_pixel_palace.py(새): `pwall_u`(붉은 궁성 담, 화강암 굽·회색 기와 지붕), `palace_gate`(9×5 화강암 기단 위 세 칸 문루, 징 박힌 붉은 문 셋, 2층 격자창, 겹처마 우진각 지붕, 앞 계단), `mansion_cao`(13×9 흰 담·높은 대문·2층 안채·곁채 둘), `mansion_liu`(9×7 황토 담·작은 대문·안채 하나) — 기존 `hall_u`가 작아 저택으로 읽히지 않았음
- ../assets_candidate/tiles/(그림 넷·tiles.json), assets/graphics/map/extra.png·index.json(build_extra), assets/graphics/scene.json(`footprints` 셋) — 새 그림을 장면 맵 물체로
- tools/scene_maps/xudu.py(새), assets/graphics/maps/S_xudu.json — 뒤쪽 궁성 담과 궁문, 궁문 앞 광장, 가운데 대로, 뒤 왼쪽 조조 저택 앞마당, 앞 왼쪽 유비 저택, 뒤 오른쪽 관청, 앞 오른쪽 장터
- assets/scenario/hero/explore17.json, assets/scenes/ch17.json(`c17-death`), story17.json: 거리를 `S_xudu`로, 출구 이름 `거처`→`유비의 저택`, 저택 문지기 둘 — 새 맵에 맞춤

## 2026-11-12 17~19장 초안: 허도의 황숙·서주 공방전·원소의 진영 (사용자 흐름대로 한 벌)
- 결정: 사용자가 준 흐름(알현 → 거처·궁궐·조조의 저택·관청을 오가는 허도 탐험, 옥대 선택, 논영회 번개 컷신, 허전 사냥, 의대조 → 광릉 → 서주성 → 원소의 진영 선택 둘 → 연주 → 고성 장비 합류)을 대본·데이터로 한 번에 만들었다. 승낙 전 초안이며 사용자가 보고 고친다.
- 이유: 사용자가 "좌악 만들어 봐, 보고 피드백" — 한 단락씩 승낙하는 평소 순서 대신 전체를 먼저 보이기로 함
- 선택지: 이야기 쓰는 법은 "선택지를 만들지 않는다"이지만, 사용자 지시로 옥대(주지 않는다 두 번)와 원소의 물음(안량 아니오·문추 맞소) 두 곳만 둔다. 틀리면 사망 끝
- docs/fullstory.md: 17·18·19장을 새 대본으로, 옛 19(고성)~24장을 20~25장으로 번호 이동, 진진·번아·단복 장 번호 참조 고침, 20장 고성은 관우 도착으로 다시 쓸 것을 적음 — 새 흐름에 맞춤
- assets/scenario/hero/story17.json·explore17.json·story18.json·story19.json, assets/scenes/ch17.json·ch18.json·ch19.json, scenario.json(17~19장): 새 장 — 허도 탐험은 플래그 `c17-step` 1~8로 건물 출구의 이벤트를 차례로 연다
- assets/data/characters_story.json: 동승·유대·왕충·곽도·종정 추가, 진진 `Playable` — 새 장의 인물, 진진은 19장에 합류
- assets/data/equipment.json: 삼첨도(`sanjian_blade`, 공격 B·예리) — 기령의 칼, B17 부목표 보상(그림은 청룡언월도 아이콘을 임시로 씀)
- 논영회 번개: 처음엔 codex 그림을 화면 가운데 띄우는 장면 단계(`Picture`)를 만들었으나 사용자가 그림이 별로라며 장면 연출로 하자고 함 → 단계·그림 모두 지우고, 번쩍임·흔들림 뒤 유비가 엎드렸다가(`prostrate`) 변명하며 다시 앉는 연출로(ch17 `c17-h14`~`h16`)
- internal/core/engine.go·types.go·api.go, internal/gui/game.go, internal/content/explore.go: `end` 노드에 `Text`가 있으면 사망 끝 — 완료 창 대신 `끝` 창(제목 = Text), 상태 `Ending`, 탐험 이벤트의 갈래를 닫을 수 있음 — 옥대를 준 길·원소 앞 오답의 끝
- internal/gui/scenario_test.go: 장면 효과 목록에 `flash`(이미 엔진에 있음) — 시험이 빠뜨리고 있었음
- cmd/_c17walk: 임시 도구 — 장 웨이포인트에서 탐험 안내·선택지를 따라 끝까지 걸어 흐름·끝을 확인
- tools/mapgen/layouts/hero/map17.txt → assets/scenario/hero/maps/map17.json: 광릉 20×16 새 맵 — 남동 모서리에서 북서로 가는 길, 길을 끊는 개울(다리 8,8·여울 8,3·끝은 늪 여울), 마을 하나(11,12), 숲, 구릉·산은 위 모서리에만. 풀색은 서주 맵 값
- tools/mapgen/layouts/hero/map18.txt → assets/scenario/hero/maps/map18.json: map12(서주) 지형 그대로에 (22,1) 나무 자리를 성 한 칸으로(동쪽 끝 소성) — B12와 같은 땅에서 다시 싸우고, 원소 쪽으로 빠지는 출구 하나만 더함
- tools/mapgen/layouts/hero/map19.txt → assets/scenario/hero/maps/map19.json: 연주 20×20 새 밤 맵 — 위 모서리 울타리 안 원소 진영(주둔지 한 칸, 틈 둘), 남쪽 모서리 연주 경계까지 길, 화면 가로로 지나는 개울(x+y 16~17, 다리 8~9,8·여울 둘)
- assets/scenario/hero/stage17.json B17 광릉 전투: 기령(대장 −0.07, 삼첨도, DuelFirst, react)·원술군 보병·궁병·뇌박·진란 무리 산적 셋, 병사는 모두 오합지졸 11명. 장비 대 기령 일기토(기령 사망), 부목표 보상 삼첨도. 승리는 원술군 전멸 — 기령이 쓰러지면 대사·산적 도주(남서쪽 끝)·사기 −20·공격 −10. 사용자 "수는 좀 있지만 보병에 산적 위주로 비교적 쉽게": 굶주려 흩어지는 원술군이라 오합지졸, 처음 판(대장 그대로·병사 신병 14명)은 ai 0/5였고 기령이 hold→assault면 유비를 쳐서 7/10이라 react로 둠. 승리를 `defeated:jiling`으로 두지 않은 것은 기령이 쓰러진 뒤의 사기 붕괴·도주가 보이도록
- assets/scenario/hero/stage18.json B18 서주성 전투: 서주성 안 출진, 북쪽에서 유대·왕충(장수)과 오합지졸 여섯. 둘이 꺾이면(또는 7라운드) 조조 본대 — 허저·장료·서황 무리가 성벽에 붙어 서주성 안으로 march(성을 차지), 조조는 북쪽 모서리에서 서주성으로, 하후돈과 기병 둘은 유비를 쫓음 — 와 손건의 하비 포위 소식, `goals`로 승리가 "유비가 동쪽 끝 소성에 닿는다". 조조 본대 뒤 유비가 마을·다리에 들어서면 다음 아군 차례 시작에 다리 동쪽 위(소성 앞)에 이전·우금 매복. 유대 둘이 꺾이면 남은 병사는 북동쪽 끝으로 도주. 처음 판(조조 무리까지 전부 assault, 매복이 다리 끝)은 ai 0/5 — 다리 끝에서 매복과 남은 병사에 막혀 조조군에 갇힘. 지금 ai 7/10
- assets/scenario/hero/stage19.json B19 연주 전투(밤, 강제 출전): 원소 진영에서 장합(DuelFirst)·기병 셋은 곧장, 곽도(대장)·보병 셋·궁병 둘은 2라운드부터 추격, 3라운드 적 차례에 기병 셋 더, 개울 건너 초병 둘. 2라운드 적 차례(또는 유비가 개울 건너)에 조운이 `join`으로 합류해 세 마디, 장합이 조운 앞으로 돌아서고 `duel` 동작으로 조운 대 장합 무승부 — 자리 맞닿음만으로는 기병이 조운 둘레를 먼저 막아 장합이 닿지 못했다(6시드 0회). 연주 경계는 남쪽 모서리 3×3, ai 10/10·6라운드
- tools/mapgen/layouts/hero/stage17.txt·stage18.txt·stage19.txt: `stage_ascii.py dump` 배치 그림 — 배치 확인용

## 2026-11-11 북해: 태사자 빼고 해자로 북해군을 전장에서 떼어 냄
- 결정: B11에서 태사자를 빼고(11장 길에서 먼저 성으로 돌아감, `c11-r6`·`c11-r7`), 북해성 남·동·서 바깥에 해자(`map11.json` x 2·11, y 4), 공융은 (7,0)·북해병은 (6,1)·(8,1)에 hold, 부목표(태사자 생존) 삭제, 12장 인수는 조건 없이 줌
- 이유: 공융이 책략으로 적을 치고 태사자가 멀리서 막타를 가져가 주력 경험치가 모자랐다(사용자). 해자 너머 가장 가까운 칸까지 공융 5칸(초열 사거리 4), 북해병 4칸(궁병 사거리 3)이라 서로 닿지 않는다
- 측정: `_balance -stage B11 -player ai -seeds 6` 주력 평균 +0.67 → +0.88(조운 +1.4, 장비 +0.4), 퇴각 장비 1 → 주력 넷이 한 번씩. 관해 `DuelFirst`로 4.7라운드에 끝나는 것은 그대로
- 영향 문서: fullstory.md 11장 S#4·북해 전투·12장 S#1

## 2026-11-11 성장 곡선 낮춤·경험치 보정을 능력치 비율로·구 난이도 보존
- 결정: 기준 레벨 `StageLevelStep` 1.5→1, `ExpAction` 24→16, 일기토 경험치 1→0.7레벨(`DuelXPPct` 70), 경험치 레벨 보정을 칸 수 대신 능력치 비율 `((대상+10)/(행동자+10))⁴`(`ExpRatioPower` 4, 상한 `ExpMaxFactor` 3)로, 합류 장수는 난이도 보정 없이 기준 레벨(`JoinShift` false), 난이도는 쉬움 −0.05·150% / 보통 0·110% / 어려움 +0.12·65%
- 이유: 어려움에서 서주 관우·장비 25, 소패 33~34(사용자). 목표는 어려움 서주 최강 14~15, 조운 Lv10 안팎 합류(12도 됨). 기울기 1.5 자체가 높았고, 어려움이 적 레벨을 올리면 칸 수 보정 때문에 아군이 적 레벨까지 따라붙어 오히려 레벨이 더 높았다. 적 Shift는 비율인데 보정은 칸 수라 후반엔 같은 비율 차에 경험치를 훨씬 많이 줬다(10칸 차가 Lv10에서 50%, Lv50에서 17%인데 같은 2.82배). 비율 보정이면 경험치 배율 하나로 아군이 적과 일정한 비율 격차에 머문다. 상한이 없으면 저레벨에 막타를 몰아 한 판에 수십 레벨이 뛰어 3배로
- 측정: `cmd/_chain`(새 임시 도구, 판마다 장수 레벨을 이어 받음) 4시드, 지금 규칙 어려움이 서주 최고 26.4·소패 33.3으로 사용자 체감과 맞음 → 새 규칙 서주 출전 평균 쉬움 15.7·보통 15.0·어려움 13.7, 최고 17~18. 승률은 AI 플레이어가 지금 규칙에서도 호로관·계교·서주를 자주 져 판단 근거 아님
- 구 규칙 보존: `Difficulty.Debug`·`Difficulty.Rules`(규칙 덮어쓰기, `Data.ForDifficulty`, 엔진은 `fromState`에서 그 난이도의 규칙을 씀). 구 쉬움·보통·어려움은 GUI 디버그 모드에서만
- 영향: 조운이 계교에 Lv12로 들어와 1차 승급(15) 전이라 경기병(예전 Lv17 중기병). `PromoteLevels` 15·30은 그대로 — 어려움 기준 첫 승급이 서주~태산 무렵. 기존 세이브의 easy/normal/hard는 새 규칙으로 이어진다
- 파일: `internal/content/content.go`(`ExpRatioPower`·`DuelXPPct`·`JoinShift`·`Difficulty.Debug/Rules`·`ForDifficulty`), `validate.go`, `internal/core/growth.go`(`levelFactor`·`joinLevel`), `formation.go`(일기토), `engine.go`(`fromState`), `internal/gui/windows.go`(디버그 난이도 숨김), `assets/data/game.json`, `testdata/mini/game.json`, `cmd/_chain`(새), `cmd/_balance`(탐험 이벤트 합류 장수 빠지던 것·난이도 규칙), 테스트 `level_factor_test.go`·`difficulty_test.go`·`campaign_content_test.go`·`coalition_test.go`·`story_test.go`·`stage_level_test.go`
- 문서: `logic-growth.md` 1·2절, `stage_lv_balance.md` 1·1.2절

## 2026-11-11 13~15판 장수 고유 특성 채움·정원지 선봉→위압
- `assets/data/characters.json`·`characters_story.json`(`Traits`): `hero_ver5.md` 등급(A 3·B 2)보다 모자랐던 서황(충격·군율·위압, 파진 뺌)·순욱(간파·강론·지균)·곽가(심모·귀모)·순유(수공·백출)·진등(간파·계략)·여포군 고순(함진·군율·돌파)을 채우고, 15판에서 둘째 칸이 비던 정욱(귀모→유계·짐독)·이전(+침착)·후성(기마술→기습·근성)·위속(초원지형보조→호위·결사)·송헌(+급소)·조표(+침착)·조성(+저격). 후성·위속의 옛 특성은 병종 Plan과 겹쳐 실제로는 0개였다. 정원지 선봉→위압(1판 총대장에게 상시 공격 +20%는 셈). 손견·악진 선봉은 그대로 — 사용자
- 문서: `logic-traits.md` 4.1(13~15판 표), 메모리 고유 특기 예약(연환=방통, 괄목상대=여몽)

## 2026-11-11 돌진은 자기 차례에만
- `internal/core/combat.go`(차례 끝), `internal/core/traits_test.go`, `docs/logic-traits.md`: 걸은 칸 수(`Steps`)를 그 유닛 쪽 차례가 끝날 때 0으로. 예전엔 다음 자기 차례 시작에야 지워서, 6칸 달려온 송헌(친위대 Lv32, 어려움)이 상대 차례 내내 공격 954→1240(+30%)으로 병력 일람에 여포 다음으로 뜨고 반격도 그 값으로 했다 — 사용자 스샷(소패 전투)

## 2026-11-11 화시는 맞힌 칸에 불씨
- `internal/content/content.go`(`Skill.Mark`), `internal/core/combat.go`(`attackOn`), `assets/data/skills.json`(화시 `Mark`·설명), `internal/core/crit_marks_test.go`, `docs/logic-combat.md`: 화시가 맞힌 대상의 칸에 치명타가 아니어도 화계 치명 흔적과 같은 불씨(3라운드)를 남김. 두 번 치기까지 끝난 뒤에 놓아 화시 자신은 +45%를 받지 않고, 뒤따르는 화계가 받음 — 사용자

## 2026-11-11 병종 특성 계획 Lv10~60 (무관·군사계·적병·무도가)
- `assets/data/classes.json`(`Plan`): 보병·창병·기병·궁기병·궁병·발석거 계열에 Lv10~60 열 단위로 하나씩(보병 대비·대각공격·원거리피해감소·중갑·침착·방어확률증가 등), 각 병종엔 그 병종이 나오는 레벨까지만 — 일반병이 레벨이 올라도 대각공격·초원지형보조 하나뿐이었다(사용자 표)
- `classes.json`(`Plan`): 군사계 Lv1 화계·10 구휼·15 수계·20 지계·25 선견·30 확산·40 화계강화·50 명상·60 수계강화(옛 참모 확산·격파·지계강화 뺌), 적병 반격술·대각공격·지계·독공·구휼·급소, 무도가 반격술·대각공격·화계·압박·장풍·화계강화, 궁병 40 관통·발석거 40 원시. 세객·방술사·도독은 그대로 — 사용자
- `internal/content/validate.go`: 병종 특성 계획 안에서 선행 특성이 그것을 요구하는 특성보다 늦게 오면 데이터 오류 — 30 중갑·60 대비 같은 거꾸로 된 안이 걸리지 않았다
- 문서: `logic-traits.md` 4.1.1(계열 표), 4.2(부관임명 비용 700으로 바로잡음)

## 2026-11-10 수성→중갑(금흉갑·백이 통합)·허저 특성·출진 표시·화시 연출
- `assets/data/traits.json`, `equipment.json`, `internal/core/combat.go`, `internal/content/vocab.go`(`fortify` 삭제), `testdata/mini/traits.json`, `core_test.go`: 수성을 중갑(매 차례 방어력 +20%, 성 두 배 없음)으로 바꾸고, 같은 효과인 금흉갑·백이를 없앰. 당예개갑은 중갑을 준다 — 사용자
- `characters_story.json`: 허저 고유 특성 계획 호위·철갑·철벽·필살(Lv1·16·31·46), 고순 정의 레벨 5→20(장창병은 1차 병종이라 15 미만이면 세이브 검사에 걸려 편집기 시험판이 CorruptSave) — 사용자
- `internal/gui/officer_marks.go`(새 파일), `hud.go`, `command.go`, `ui_kit.go`, `sortie.go`, `deployment.go`, `hud_units.go`, `officer_window.go`: 승급할 수 있는 장수의 병종 이름을 주황으로, 출전 준비·배치 목록에서 빈 무기·갑옷 칸을 병종 무기·갑옷 아이콘에 빨간 X로, 전투 HUD 장수 칸에 부관 얼굴과 이름 — 사용자
- `internal/gui/player.go`, `effects.go`: 화시는 붉은 불화살이 날아가 불꽃으로 터지고, 쏘는 소리와 불 소리를 냄(예전엔 화살 없이 불꽃만, 휘두르는 소리). 반격 돌파로 밀린 공격자의 원거리 판정은 밀리기 전 자리로 — 사용자

## 2026-11-10 특성 정리(중가 삭제·협동 장창병·방어확률증가)·돌파 반격·콩주머니·빈 병법치 책사 AI
- `assets/data/traits.json`, `characters.json`, `characters_story.json`, `game.json`(`ForageItems`·마을 `Village`), `internal/content/{vocab,content,terrain,validate}.go`, `internal/core/combat.go`, `internal/cli/play.go`, `internal/gui/events.go`, `cmd/_traitsim`: 중가(마을에서 보리·콩) 삭제, 미축·이각·원술에서 뺌 — 남에게서 뺏어 오는 느낌(사용자)
- `traits.json`·`classes.json`: 부관임명 500→700, 협동 500→700에 중보병 풀에서 장창병 풀로 옮김, 중보병엔 새 특성 방어확률증가(`block_up`, 적 물리 명중률 −10%p, 700), 인덕 선행을 독려→부관임명 — 사용자
- `traits.json` 수성 설명: 어디서나 매 차례 방어 버프, 성·관문 위에서 두 배임을 밝힘(엔진은 원래 어디서나 걸었다) — 사용자 "항상 동작해야"
- `characters_story.json`, `assets/scenario/hero/stage15.json`: 고순(합류·여포군 둘 다) 장창병·철창, 스테이지 15의 중보병 덮어쓰기 뺌. 미방 수성 → 응급처치(수성은 근위병 풀) — 사용자
- `internal/core/api.go`(`adaptCharacters`): 데이터가 바뀐 세이브를 열 때 없어진 특성은 잊고, 병종 줄이 바뀐 장수(고순)는 레벨이 되면 새 병종으로, 못 드는 장비는 소지품으로 — 진행 중인 세이브가 CorruptSave로 막히지 않게
- `internal/core/combat.go`(`attackOn`·`strikeBack`): 돌파가 반격에서도 공격자를 밀어냄(협동·호위는 그대로 안 밂) — 반격 때 돌파가 안 됐다(사용자)
- `internal/core/combat.go`(`pouchHeal`), `traits.json` 콩주머니 설명, `events.go`·`cli/play.go`: 콩주머니에도 물심양면(회복량 ×1.5)과 보급(주변 가장 약한 아군도 회복, `pouch-heal` 이벤트의 Target이 콩 주인) 적용 — 사용자
- `internal/ai/ai.go`(`spentCaster`), `internal/core/rules.go`(`SkillCost`·`HPCost`): 정신력이 공격력보다 큰 책사가 책략은 있는데 병법치가 모자라면 앞으로 걸어 나가지 않고 제자리, 명상할 수 있고 명상 뒤 병력이 1/5 넘게 남으면 명상 — 병법치 없는 서생·군사가 돌진했다(사용자)
- 테스트: `core_test.go`(반격 돌파, 세이브 맞춤), `traits_test.go`(콩주머니 물심양면·보급), `combat_followup_test.go`, `ai/policy_test.go`(빈 병법치 책사 대기), `content/class_pools_test.go`, `terrain_test.go`, `testdata/mini/traits.json`(`bounty_t`)
- 문서: `logic-traits.md`, `logic-combat.md`, `data-character.md`

## 2026-11-12 영천 장사성 성루를 성벽 띠로
- 결정: 2장 `c02-castle`(황보숭·주준, 밤)을 백문루와 같은 성벽 띠 구도로, 수공 흔적 없이, 성루(문루)는 두지 않음 · 이유: 사용자 "영천전투에서의 성곽에, 현 구성의 아이디어를 살릴 수는 없나? 수공 흔적만 없애면", "단층만 없게, 진행해봐"
- `assets_candidate/tools/gen_pixel_rampart.py`: `rdwall_{04,08,12}_{0..2}` 마른 벽면(물 자국·이끼 없음, 이끼 변형은 벽돌 하나 빠진 것으로). `assets/graphics/scene.json` 높이 4 = 120px `rdwall`·`rim: rrim`
- `tools/scene_maps/changshe_wall.py`(새)·`maps/S_changshe_wall.json`: 14×5칸 통로(포석 Q), 성가퀴 따라 등롱·깃발·지휘기, 군량 자루·화로·향로, 부상병 거적·피 묻은 천·약탕기(옛 S_rampart_siege 배치를 u+6, 앉은 부상병은 앞 담에 걸쳐 보여 (3,3)으로). 성 밖은 마른 풀·흙, 황건 군막 13·노란 지휘기 2·모닥불 11이 어둠 속으로 퍼지고, 성벽에서 3~4칸 노란 깃발 다섯은 끝만 성가퀴 위로. 성 안은 맨땅에 기와집 다섯
- `assets/scenes/ch02.json` `c02-castle`: 맵 교체, 배역 u+6(황보숭 (6,1), 주준 (11,4)→(7,2) 등), 순찰 (12,1), 화톳불 효과를 성가퀴에 가리지 않는 6~15칸 밖으로, 카메라 c0 (7,−5)(성 밖 진영)·c1 (3.6,−1.4)
- 확인: `go test ./internal/scenemap/`, `./internal/gui -run 'Scene|Tour'` 통과, `_uidemo-vm -ui scenenode -stage c02-castle,…`로 reports/uidemo/c02_castle 0200·0450·0700·1000·1290

## 2026-11-12 장면 노드 캡처가 마지막 줄 뒤 박자를 건너뜀
- `internal/gui/uidemo_scenenode.go`: `-ui scenenode`가 노드의 마지막 줄 뒤에 둔 박자(퇴장 등, `Beats[node][줄 수]`)를 재생하지 않아, 백문루 캡처에서 앞서 나간 포로(고순·진궁·여포)가 포로 자리에 남아 다음 포로와 겹쳐 보였다(사용자 "진궁, 공대, 장료들이 겹쳐있는거 같은데"). 게임(`nextNode`)은 그 박자를 재생한다 — 캡처 도구만 고침: 마지막 줄 다음에 그 박자를 한 번 재생하고 다음 노드로
- 확인: c16_baimen 다시 캡처(0900·2100·2700·3300·3690), 포로 자리에 한 사람씩

## 2026-11-12 백문루를 성벽 띠로 다시
- 결정: 성벽 위 장면은 폭 6칸 성벽 띠가 화면을 대각선으로 가로지르고, 우상단 성가퀴 너머로 물이 빠진 젖은 성 밖(흙·풀·물웅덩이, 해자는 여울), 좌하단은 안쪽 담 아래로 벽돌 면이 성 안 맨땅까지 떨어지며 문루 아래로 성문 통로가 뚫리고, 통로 가운데 뒤쪽에 2층 문루. 조각은 모두 새로 그리고 기존 성벽(전투 성벽·장면 성곽 그림)은 쓰지 않는다 · 이유: 사용자 "물이 어느정도 빠져서 병력이 들어갔고 전투한거잖아… 우상단으로 성밖이 보이는데 젖어있는 땅, 남서쪽은 성벽의 윗부분이 보이는 식", 검증은 "기존 성벽을 쓰지 않아야 하고, 이음매가 보이지 않게, 그림을 subagent에게 물어봤을 때 예상한 묘사가 나와야"
- `assets_candidate/tools/gen_pixel_rampart.py`(다시 씀): 하비 성벽 전용 회색 벽돌(4px 단, 8점 벽돌, 벽돌 색은 단과 타일 안 짝으로 정해 타일을 건너도 같은 색), 물 빠진 자국(물결선 아래 짙은 젖은 벽돌·흰 자국선), 변형 셋은 타일 가장자리를 피한 금·이끼·배수구 얼룩만 달라 어느 변형끼리 붙어도 이음매 없음. `rwall_{04,08,12}_{0..2}` 120px 벽면(윗면 비움, 꼭대기에 돌출 돌띠), `rrim_{sw,se}_{0..3}` 안쪽 담(돌띠에서 조금 물러선 흰 회벽 15px에 검은 기와 머리), `rrim_{ne,nw}_{0..3}` 바깥 성가퀴(타일마다 가운데 타구 하나·활구멍, 이빨 빠진 것·이끼 변형), `floor_rampart`(통로 포석, 글자 `Q`), `baimen_tower`(돌 기단 위 2층 문루: 앞 회랑 붉은 기둥·격자문, 아래 처마 위 마루와 난간, 위층 현판, 우진각 지붕·용마루), `baimen_gate_{0..3}`(안쪽 벽면에 뚫린 성문 통로: 돌 테 아치, 어두운 안쪽, 양쪽으로 젖혀 둔 문짝. 작은 칸 하나 폭으로 네 쪽 — 한 장이면 사각 범위가 통로 윗면과 겹쳐 시험이 막음. 픽셀은 시선이 벽면을 지나는 칸이 가져감: 깊은 안쪽이 옆 칸 벽면에 덮이지 않게). 옛 `bwall_*`(장면 성곽 그림을 쓰던 것)과 첫 시안 `rbat_*`은 지움
- `internal/scenemap/catalog.go`·`plan.go`(`rims`)·`order.go`(`RankRim`): 높이 규칙에 `rim` — 높은 땅 가장자리 위에 서는 것(담·성가퀴)을 그 땅의 바닥(flat)이 아니라 서 있는 조각으로 그린다. 바닥에 깔면 다음 칸 바닥이 담 윗부분을 덮어 앞 담이 톱니처럼 끊겼다. 같은 앞줄 순서에서는 사람보다 뒤에 그려(그 칸에 선 사람은 담 뒤)
- `internal/gui/field.go`·`field_scene.go`(`drawItem.low`): 담 뒤 사람의 발이 반투명 유령으로 비치지 않게(담은 발만 가림)
- `assets/graphics/scene.json`: 높이 3 = 120px `rwall`·`rim: rrim`, 바닥 `Q`, `walkable`에 Q, 발자리 `baimen_tower` [-5,-2.2,10,4.4]·`baimen_gate_*` [-0.5,0,1,0.2]
- `tools/scene_maps/xiapi_baimen.py`·`maps/S_baimen.json`: 12×6칸 통로가 그림 끝까지 이어지고, 뒤 36·앞 12 작은 칸 그림. 성 밖은 흙·풀 무늬, 성벽 발치 해자는 잠긴 흙(여울), 덩어리진 물웅덩이 30개(`~`), 문에서 나가는 흙길, 성벽에서 3~4칸 나무(줄기는 성가퀴에 가리고 머리만 보여 성 밖이 낮은 것이 읽힘 — 계산: 120px 통로·21px 성가퀴면 2.5~4.4칸), 풀색은 젖어 어둡게(`grass`). 성 안은 맨땅. 문루 (5,0.9), 단 (5,2.9), 성문 (5,5.5) 벽면, 화로는 포로 길(5행) 밖
- `assets/scenes/ch16.json` `c16-baimen`: 조조 (5,3)·허저 (6,3), 관우 (4,3)·유비 (4,4)·장비 (4,5), 위병 (6,4)·(7,4), 포로 (5,5), 입·퇴장 (12,5), 관우 (5,4)↔(4,3), 카메라 (2.6,0.6)(카메라는 땅 높이 기준이라 통로 높이만큼 당김)
- 확인: `go test ./internal/scenemap/`, `./internal/gui -run 'Scene|Tour'` 통과. `_uidemo-vm -ui scenenode`로 c16_baimen 0240·0900·2100·2700·3300. 확대 크롭으로 벽면·성가퀴·바닥 이음매 없음 확인. 맥락 없는 서브에이전트에게 0240을 묘사시킴 — 1·2차: "넓은 성벽 꼭대기 통로, 2층 누각, 바깥쪽 세로면"은 맞혔고 "앞 가장자리에 여장이 없어 낭떠러지 같다", "성 밖 풀밭이 낮은지 모호", "광장처럼 넓다", "문루 아래 성문 통로가 없다" 지적 → 안쪽 담을 돌띠·흰 회벽·기와 머리로, 통로 7→6칸, 나무를 성벽 가까이, 성문 통로를 추가

## 2026-11-12 백문루를 성벽 위로
- `assets_candidate/tools/gen_pixel_rampart.py`(새), `assets_candidate/tiles/bwall_*.png`·`tiles.json`, `assets/graphics/map/extra.png`·`index.json`(build_extra), `assets/graphics/scene.json`(높이 3: 66px, `bwall`), `internal/scenemap/plan.go`(`topFloor`: 높은 땅 윗면에도 포석·칸 바닥), `tools/scene_maps/xiapi_baimen.py`·`maps/S_baimen.json`, `assets/scenes/ch16.json`(카메라 (4,1)), `docs/presentation-scene.md`, `.claude/skills/pixel-iso-kit/SKILL.md`: 성문 앞마당처럼 보였다(사용자) — pixel-iso-kit으로 성 돌·벽돌·성가퀴 면을 그려 사람이 선 바닥을 성벽 높이로 올리고, 앞으로 성가퀴와 벽돌 면이 거리로 떨어지게. 낮은 땅 성벽 줄은 돌려 본 시점에서 통로를 가려(`TestLevelsCoverOnlyWhatStandsBehind`) 빼고, 백문루는 통로 위 건물(`hall_u`)로. 포로는 거리(통로 아래)에서 올라올 수 없어 통로를 따라 오른쪽 (12,3)에서 들어오고 나가며, 그 길을 비우려 위병을 (6,2)·(6,4)로

## 2026-11-11 백문루 장면 맵 S_baimen
- `tools/scene_maps/xiapi_baimen.py`, `assets/graphics/maps/S_baimen.json`, `index.json`, `assets/scenes/ch16.json`(`c16-baimen` 배역·박자), `docs/fullstory.md`: 영천 장사성 성루와 같은 S_rampart는 너무 허했고 화로가 조조와 포로 사이에 있어 관우가 끼어들 때 어색했다(사용자) — 새 맵: 뒤로 성벽과 백문루 문루, 그 앞 금 병풍·단(조조 앉음), 거적 길을 따라 포로가 앞쪽에서 들어와 단 앞 두 칸에 서고, 관우는 그 사이 빈칸으로 나선다. 유관장은 길 왼쪽, 허저·위병은 오른쪽, 깃발·병기가·갑옷걸이는 가장자리, 화로는 네 귀퉁이

## 2026-11-11 16장 S#3 백문루
- `assets/scenario/hero/story16.json`(c16-baimen·c16-b-gao·c16-b01~b22), `assets/scenes/ch16.json`(`c16-baimen`, S_rampart), `assets/scenes/ascii/c16-baimen.txt`, `docs/fullstory.md`: 〔고순〕→진궁→여포→장료가 계단에서 끌려와 조조 앞에 섰다가 나감. 연의 19회와 너무 같다 하여 우리 이야기의 말투로 — 진궁은 짧게 거절하고 스스로 나가며 조조가 집안을 돌보겠다 함, 여포는 적반하장으로 녹봉을 챙기다 유비의 "정원과 동탁, 그리고 나의 일"에 "귀 큰 놈"으로 돌아섬, 관우가 "주인에게 충성을 다한 것뿐"이라 막아서 장료를 살림(사용자 대본). 장료 비전투 시트에 읍(bow)이 없어 마지막 감사는 `action` 동작

## 2026-11-11 B16 보상에 방천화극
- `assets/scenario/hero/stage16.json` `Reward`: 돈 2500에 방천화극(`fangtian_halberd`) — 하비 전투의 보상(사용자)

## 2026-11-11 B16 수공에 지친 여포군, 조조군 증원 뺌
- `assets/scenario/hero/stage16.json`, `docs/fullstory.md`: 여포군 전원 약화를 세 단계로 — 개전 민첩 −20(수공에 지침), 후성·송헌·위속 항복 때 사기 −20, 장료 일기토 패배 때 방어 −20(새 이벤트 `zhangliao-beaten`, 여포 한마디). 배신 때 가운데 무리 공격·방어 −15%는 뺌. 일기토 끝 관우가 지친 장료를 꺾고 싶지 않았다고 말함(사용자). 조조군 증원(조인·우금·순유·궁병)을 빼고 여포군 기병 하나 더함 — AI 4/6·9.2턴, 주력 레벨 +0.7~+2.5(증원 있을 때 +0.8에서 늘어남). 적을 넷 더하면 3/6이라 하나만

## 2026-11-11 B16 해자 한 칸
- `tools/mapgen/layouts/hero/map16gen.py`(`MOAT` 1), `map16.txt`·`map16.json`, `docs/fullstory.md`: 해자를 두 칸에서 한 칸으로(사용자). AI 5/6·7.2턴 → 6/6·6.2턴

## 2026-11-11 B16을 성 밖에서 돌입하는 판으로
- `tools/mapgen/layouts/hero/map16gen.py`·`map16.txt`, `assets/scenario/hero/maps/map16.json`, `stage16.json`, `docs/fullstory.md`: 성 밖에서 돌입(사용자) — 28×28, 해자는 여울(수공), 밖은 초원·평지·나무·물웅덩이, 성 안은 성내 칸을 깔지 않고 바둑판(포석 큰길·성벽 안 길, 평지 구역에 민가·뜰·연못)으로 규격화된 성처럼(사용자). 문 곁 무너진 성벽 틈(돌무더기) 넷. 유비·조조군은 해자 밖에서 시작, 적 배치는 성 안으로 옮김
- 밸런스: 성 밖에서 시작하니 AI 2/6(외길 문·여울에서 조조군 8기가 녹고 유비 혼자 여포에게) → 조조군에 조인·우금·순유(방술사)·궁병 둘을 더해 AI 5/6·7.2턴, 돌격 0/6. 여포는 boss 그대로

## 2026-11-11 명상을 책사 병종에서 뺌
- `assets/data/classes.json`(서생 `Pool`, 군사 `Plan` Lv50), `internal/content/class_pools_test.go`, `docs/logic-traits.md`, `docs/balance-battle.md`: 명상(병력 5% → 병법치 20%)을 서생 배움 목록과 군사 Lv50에서 뺌 — 너무 세서 장수들의 병법치 회복이 무의미해졌다(사용자). 특성·책략 자체는 남김(가진 장수 없음)
- 허사의 선견은 고유가 아니라 서생·참모·군사와 함께 쓰는 특성으로 둠(사용자)
- `internal/core/campaign_content_test.go`: 캠페인 끝까지 치르는 시험에 B16, `internal/gui/uidemo_mpover.go`: 술 이름을 쓰지 않고 병법치 도구를 데이터에서 찾음(엔진 코드에 게임 내용 이름 금지 시험)

## 2026-11-11 B16 하비 전투
- `assets/scenario/hero/stage16.json`, `maps/map16.json`, `tools/mapgen/layouts/hero/map16gen.py`·`map16.txt`, `story16.json`(c16-battle), `assets/data/characters_story.json`(허사 `xusi`), `docs/fullstory.md`: 사용자 설계 — 유비 남서문, 조조군 북서·남동문에서 돌입(세 문 처음부터 열림), 여포·기병 둘 가운데에서 버팀, 북서 장료·위속, 남동 진궁·조성, 남서 송헌·후성, 가운데 허사(무도가, 화계·화계강화·선견, 초상 없음), 여포군은 기병·궁기병(넷)·보병, 승리는 여포군 전멸. 후성·송헌·위속은 아군이 닿으면 셋이 함께 퇴각(`adjacent` → 컷신 `leave`). 일기토 관우 대 장료
- 밸런스: 첫 안은 게임 AI 1/6 승(여포 boss가 관아 칸 방어 보정을 받으며 유비를 두 대에) → 여포를 관아 옆 칸, 허사를 관아로, 북서·남동 병사는 `react`, 남서 보병 하나 뺌, 배신 때 가운데 공격·방어 −15%(배신에 기가 꺾임) → AI 5/6·7.8턴, 돌격 2/6
- 맵: 바깥 그림이 성벽 칸 복사로 두꺼운 벽 덩어리가 되어 `--flood`로 놀이 칸 밖을 물로, 두 칸 성문이 문루 덩어리로 보여 문은 한 칸씩

## 2026-11-11 16장 S#1 물에 잠긴 하비성 밖
- `assets/scenario/hero/story16.json`(c16-flood·c16-f01~f08, 〔고순〕 줄은 `branch` party:gaoshun), `scenario.json`(16장), `assets/scenes/ch16.json`, `docs/fullstory.md`: 조조군이 수공을 마친 뒤 유비·관우·장비·손건·미축·미방·〔고순〕이 벼랑 끝에 올라 잠긴 성 밖을 내려다봄 — 미방 장터, 미축 거래하던 장터 사람들, 손건 논·곡식, 장비 군사 식구, 고순 단양 사람들, 유비 "하루라도 빨리 끝내야 하네"(사용자). 일행은 아래 왼쪽에서 걸어 올라 북동(물)을 보고 서고, 관우는 `Hold`로 물을 보다가 마지막 줄에 유비에게 돌아서 읍한다. 카메라는 `CamAt (2,1)`: 벼랑 위 사람은 146px 높이 그려져 칸보다 위를 겨눈다

## 2026-11-11 장면 절벽의 뒤쪽 벼랑 끝, 하비성 맵을 좌하 절벽 구도로
- `tools/scene_maps/cliff_lip.py`, `assets_candidate/tiles/blip_*.png`·`tiles.json`, `assets/graphics/map/extra.png`·`index.json`(build_extra), `internal/scenemap/plan.go`(`brinks`), `catalog.go`(`Heights.Back`), `assets/graphics/scene.json`(높이 2 `"back": "blip"`), `docs/presentation-scene.md`: 높은 땅이 화면 뒤쪽(우상·좌상)으로 떨어지는 변에 닳아 둥글게 넘어가는 벼랑 끝 도트 — 그 방향 절벽 면은 그려지지 않아 윗면과 아래 물이 구별 없이 맞닿았다(사용자). 솟은 바위·세로 줄무늬안은 "발딱 솟은", "울타리 같다"로 거절, 변을 따라 어두워지는 띠로(사용자)
- `tools/scene_maps/xiapi_flood.py`, `assets/graphics/maps/S_xiapi_flood.json`, `assets/graphics/scene.json`(노점 `sink`): 성벽·해자를 빼고 좌하에 영천 철벽 높이의 맨흙 벼랑, 우상에 잠긴 성 밖 장터·지붕 줄 — 해자와 성벽이 남으니 어색했다(사용자)

## 2026-11-11 물에 잠긴 땅(장면 맵), 물에 잠긴 하비성 맵
- `internal/scenemap/plan.go`(`flood`·`sunk`·`clipAbove`, `DrawFlood`·`DrawWaterline`, `Draw.Line`), `catalog.go`(`Rules.Flood`), `assets/graphics/scene.json`(`flood`, `surfaces`의 `F`·`R`), `internal/gui/field_flood.go`(흙탕물 칸·거품 줄 그림), `field_scene.go`(잠긴 물체는 땅 그림자 없음), `assets.go`, `docs/presentation-scene.md`: 잠긴 땅 바닥 — 원래 땅 위에 흙탕물을 덮고, 선 물체는 가라앉혀 물높이에서 자르고 거품 줄을 붙임. 물에 비친 거꾸로 그림은 쿼터뷰에서 어색해 뺌(사용자). 풀밭을 물 칸으로 바꾸기만 하니 "물 모양 코팅 위에 집과 나무"로 보였다(사용자)
- `tools/scene_maps/xiapi_flood.py`, `assets/graphics/maps/S_xiapi_flood.json`, `assets/graphics/index.json`: 물에 잠긴 하비성 — 성벽·닫힌 남문, 성 밑 해자(원래 물), 잠긴 들판의 초가·짚더미·수레·울타리·버드나무·이정표, 성 안 기와지붕, 앞쪽 마른 둑. 16장 S#1과 뒤의 수공 이야기에 다시 쓸 맵(사용자). 처음 안의 배는 원래 물이 없던 곳이라 뺌(사용자)

## 2026-11-11 물웅덩이는 기병만 묶는다, 16장 장면 목록
- `assets/data/terrain.json`(기병 `State.w`: `Cost 3`·`Shift −0.1`), `assets/data/game.json`(물웅덩이 `Factor` 뺌), `internal/content/terrain.go`(`TerrainRule.Shift`, `State.Factor` 지움), `internal/testdata/mini/game.json`, `internal/core/crit_marks_test.go`, `docs/balance-battle.md`: 물웅덩이는 기병만 이동 비용 3·방어 보정 −10%, 다른 병종은 바닥 그대로 — 드문드문 깔린 웅덩이를 비용 2면 그냥 돌아가니 3, 수공이 기병을 묶는다는 순유의 말대로(사용자). 병종별 규칙은 값을 덮어쓰기만 해서 더하는 `Shift`를 둠
- `docs/fullstory.md`: 16장 장면 목록(S#1 둑 / 하비 전투 / S#3 백문루, 여포 진영 막간 없음), 후성·송헌·위속은 아군이 닿으면 셋이 바로 퇴각, 일기토 관우 대 장료, 백문루를 17장에서 16장 S#3으로(〔고순〕→진궁→여포→장료 순)

## 2026-11-11 15장 S#6 아군 막사·조조군 장수들의 수공 이야기
- `assets/scenario/hero/story15.json`(c15-t01~t07), `assets/scenes/ch15.json`(`c15-tent` 노드·박자), `docs/fullstory.md`: 막사 장면을 손건·미축·간옹이 조조군이 너무 빨리 온 것을 짚고, 장비가 "다들 그놈 손바닥 위에서 놀아난 거여!", 관우가 수공에 노하고, 유비가 "손쓸 도리가 없다"로 — 장비가 못 알아듣던 줄과 간옹의 조표 이야기는 뺌(장비가 너무 멍청해 보였다, 사용자)
- `assets/scenario/hero/explore15_camp.json`: 순유·곽가·조인·서황 대사를 수공 쪽으로, 고순(말을 걸면)은 단양 사람들이 서주를 지키려 여포를 들였는데 그 서주가 물에 잠긴다는 말로. 순욱의 곡식 줄은 넣지 않음 — 조조의 "준비하고 있다"는 '신경 쓰지 마시오'일 뿐(사용자)

## 2026-11-11 15장 S#5 조조의 군막: 순유의 수공
- `assets/scenario/hero/story15.json`(c15-k11~k18), `assets/scenes/ch15.json`(`c15-cao` 노드·박자), `assets/scenes/ascii/c15-cao.txt`, `docs/fullstory.md`: 순유가 사수·기수를 성 안으로 끌어들이는 수공을 꺼내고(땅이 젖으면 여포 기병이 묶인다), 곽가가 거들고(안에서 무너진다), 유비가 백성 피해를, 순유가 빨리 끝내는 편이 덜하다고, 관우가 둘레 논밭을 걱정하자 조조가 "따로 준비하고 있다, 여포만 잡으면 끝난다"로 덮음. 옛 곽가 "서두를 것 없다"는 뺌, 옛 k12·k13은 k17·k18로 — 소패 뒤 회의부터 수공 이야기가 나오게(사용자)

## 2026-11-10 치명 자국 위 속성 책략 +45%, 조조 진영 하후연·이전 대사 나눔, 하비 수공 설계
- `internal/content/terrain.go`(`ElementTerrain`), `content.go`(`Rules.CritMarkPower`), `assets/data/game.json`(`CritMarkPower: 45`), `internal/core/core_test.go`, `docs/logic-combat.md`: 치명 책략이 남긴 자국(불씨·물웅덩이·돌무더기) 위의 대상은 그 속성 책략에 +45%, 땅 보정보다 크면 이것으로 — 하비 수공 전투의 물웅덩이와 같은 규칙(사용자)
- `assets/scenario/hero/explore15_camp.json`: 하후연은 하후돈 이야기만(눈값, 형이 누워 있는 꼴), 여포의 기사(말 달리며 쏘기) 이야기는 이전에게로 옮기고 "성문이 열리면 우리 노병이 먼저 쏘겠소" — 하후연 혼자 두 이야기를 다 하니 이상했다(사용자)
- `docs/fullstory.md`: 16장 하비 전투를 수공으로(성 안 곳곳 물웅덩이로 시작), S#6 하후연·이전 줄

## 2026-11-10 상점 첫 정렬은 비싼 순, 재생 배속은 설정으로 저장
- `internal/gui/shop.go`(`byPrice`): 사기·팔기 표가 처음엔 가격 내림차순, 살 돈이 모자란 물건을 아래로 내리던 띠(`rank`)를 뺌(흐리게만) — 새로 넣은 중급 인수(2000)가 맨 아래에 묻혀 잘 안 보였다(사용자)
- `internal/storage/storage.go`(`Settings.Speed`), `internal/gui/game.go`(`setSpeed`·`savedSpeed`), `hud_corner.go`, `windows.go`, `duel.go`: 재생 배속(×1·2·4·8)을 설정 파일에 저장하고 켤 때 불러옴 — 바꾼 배속이 자꾸 풀렸다(사용자)

## 2026-11-10 상점 노란 표시·상점 갈래 정리·술은 최대치를 넘어 오른다
- `assets/scenario/hero/explore14.json`: 서주 장터 상인 둘의 "새 목백 나리" → "새 사군 나리" — 목백은 문어라 백성 입에 어색, 자사·목은 사군(사용자)
- `internal/gui/explore.go`(`exploreGuide`): 상인(가게 주인)과 가게로 들어가는 문을 노란 이름표로 — 이야기 목적지 초록처럼 상점도 보이게, 초록이 이김(사용자)
- `assets/data/shops.json`, `explore03.json`·`explore14.json`(주점 주인 `Shop`), `explore12.json`(술장수 새로): 대장간=무기·갑옷, 주점=콩·보리·술, 도구점=장신구·인수로 갈래를 나눔. 낙양·서주·북해 도구점이 먹을거리와 술까지 팔던 것을 `luoyang_tavern`·`xuzhou_tavern`·`beihai_tavern`으로 떼고, 북해성엔 술장수를 (11,5)에 세움 — 세 가게가 파는 것이 불분명했다(사용자)
- `internal/core/combat.go`(도구 사용, 턴 회복·기운 오라·refill·meditate), `api.go`(저장 검사): 병법치 회복 도구는 최대치를 넘어서도 그만큼 오르고(70/80에 술 +30 → 100), 턴 회복·오라는 넘친 값을 깎지 않음, 저장 검사도 넘친 값을 받음. `assets/data/items.json` 술·특급주·빼갈 설명에 "최대치를 넘어서도 오른다" — 사용자
- `internal/gui/skin.go`(`mpColor`·`overMPPulse`), `hud.go`, `command.go`, `menu_panel.go`, `unit_bar.go`, `player.go`: 병법치가 최대치를 넘으면 게이지 색이 sin으로 2초에 한 바퀴 밝아졌다 어두워짐(맵 막대·HUD·예측·병법 메뉴 머리) — 넘친 걸 알아보게(사용자)
- `internal/gui/uidemo_mpover.go`, `internal/core/recovery_events_test.go`: 넘친 병법치 확인용 데모와 테스트

## 2026-11-10 열전 탭 초상·능력치 육각형, 고른 부대의 제자리 공격 테두리
- `internal/gui/officer_window.go`(`officerBio`): 열전 탭을 위쪽은 초상(왼쪽)·열전 글(오른쪽), 아래쪽은 탭 가로 가운데에 능력치 육각형(0~100 고정, 50·100 보조선)으로 바꿈. 능력치 꼭짓점은 전투력 육각형에서 그 능력치가 만드는 전투 수치 자리(무력=공격 …) — 능력치 한 줄과 글뿐이라 허했다(사용자)
- `internal/gui/ui_kit.go`(`hexagon`): 값 여섯·테두리 값·보조선 비율을 받는 육각형으로 나누고 `hexChart`(전투력)는 그걸 부름
- `internal/core/api.go`(`Ranges.Strike`), `internal/gui/command.go`(`rangeBorder`), `field.go`(`Field.RangeBorder`), `field_goals.go`(`drawRangeBorder`, `areaBorder` 재사용), `game.go`: 명령 중이 아닐 때 고른 부대가 제자리에서 기본 공격·물리 병법으로 칠 수 있는 칸을 빨간 테두리로 두름 — 이동 범위 칠과 별도로 사거리를 보이게(사용자)
- `internal/gui/uidemo_ranges.go`: `traitcard` 데모에 간옹 열전(프레임 220)

## 2026-11-10 특성 카드 높이·열전·남의 부대 범위·간옹 사기꺾기·수성
- `internal/gui/ui_kit.go`(`traitCardBelow`·`traitCardHeight`·`traitCardDesc`), `officer_window.go`, `unit_window.go`: 특성 카드 높이를 설명 줄 수와 안내 줄에 맞춰 계산하고(최소 84), 두 창이 같은 함수로 놓음 — 관우 개전처럼 설명이 두 줄을 넘으면 고정 84px 카드에서 "특성치 …" 줄과 겹쳤다(사용자 지적). 카드를 그리는 곳은 이제 높이를 직접 정하지 않는다
- `internal/gui/officer_window.go`(`officerBio`): 열전 탭은 능력치 여섯과 열전 글만, 특성 줄 뺌 — 특성 탭이 따로 있다(사용자)
- `internal/core/api.go`(`Engine.Ranges`, `Threat`은 그 공격·책략 칸의 합), `internal/gui/command.go`(`rangeMarks`, `ranges`), `game.go`: 명령 중이 아닐 때 고른 부대(적·동맹군·행동 끝난 아군)의 다음 차례 범위를 이동 초록, 이동+공격 빨강, 책략만 닿는 칸 보라로 칠함. 예전엔 적만, 빨간 위협 범위 하나로 보였다(사용자 지적). 이동 칸은 다른 부대가 선 칸을 뺌
- `internal/gui/uidemo_ranges.go`: 확인용 데모 `ranges`(적을 차례로 골라 범위), `traitcard`(관우·간옹 특성 카드, 관우 열전)
- `assets/data/traits.json`(`dispirit` 사기꺾기: `hit_debuff:morale`, 비용 700), `characters.json`: 간옹의 의술을 빼고 사기꺾기 — 물리 공격이 명중하면 대상 사기 저하(사용자 요청)
- `traits.json`(수성 설명), `internal/core/combat.go`, `internal/content/vocab.go`, `internal/core/core_test.go`: 수성(`fortify`)이 어디서나 매 자기 차례 방어 +20%, 성·성내·관문에선 +40% — 성 칸에서만 걸려 늘 걸리는 선봉 같은 특성보다 약했다(사용자 지적)

## 2026-11-10 북해로 가는 길: 일행이 함께 걷고 태사자가 마주 달려옴
- `assets/scenes/ch11.json`(`c11-road`), `assets/scenes/ascii/c11-road.txt`: 일행 다섯(유비·관우·장비·조운·손건)을 두 칸 아래(v 8·9)에 세우고 `c11-r1` 첫 줄 앞 한 그룹에서 다 같이 북동으로 세 칸 걷게 함(앞줄 관우(4,5)·유비(5,5)·장비(6,5), 뒷줄 조운(4,6)·손건(6,6)), 같은 그룹에서 태사자가 (11,3)에서 나타나 (5,3)까지 달려옴(Speed 2). 다음 그룹에서 태사자 SW, 일행 NE로 마주 봄 — 태사자·손건·유비가 그룹 셋으로 하나씩 차례로 움직이고 관우·장비·조운은 서 있기만 해서 어색했다(사용자 지적)

## 2026-11-09 기병 성격 나누기·동맹군 난이도·서생 병법치 특성
- 결정: 중기병은 수비, 친위대는 공격. 병종 보너스(공격/방어) 중기병 16/9→14/11, 친위대 18/10→16/12, 궁기병 14/8→13/7(노병과 같게), 노기병 15/9→15/7(연노병과 같게), 경기병 14/8 그대로. 궁기병·노기병은 합계가 2 줄지만 이동력이 있어 돌려주지 않는다(돌려주면 노병·연노병이 너무 약함). · 이유: 중반 이후 선봉·개전·필살 같은 공격 특성이 얹혀 기병의 공격이 과했다(사용자). · 영향받는 문서: `logic-traits.md` 3.3, `balance-battle.md` 병종·특성·병법 표
- `assets/data/classes.json`: 위 보너스; 풀 — 경보병 대각공격·화계·대비(응급처치 뺌), 중보병 부관임명·협동·원거리피해감소, 중기병 부관임명·반격피해감소, 친위대 대각공격·돌진·충격·급소(질풍 뺌), 서생에 명상·선견 — 철갑(20% 넘는 피해 절반)은 평범한 공격에도 10% 남짓 걸려 병종 특성으론 세서 뺐고, 철벽(조인)·호위(허저)·답파·금강·근성은 장수 고유급으로 풀에 넣지 않음(사용자 결정)
- `assets/data/traits.json`: `ranged_ward`(원거리피해감소 0.3), `counter_ward`(반격피해감소 0.5), `foresight`(선견, `start_mana` 0.25), `meditate_art`(명상); 대비 설명; 개전 `opening` 0.5→1(병력 100%면 +50%, 비용 1000 그대로) — 개전이 평균 +9%로 필살(늘 ×1.5)이나 초원지형보조보다 값어치가 없었음
- `assets/data/skills.json`: 대비 `Effect` defense→defense+mind(책략 피해도 줄임 — 잘 안 쓰여서), `meditate`(명상: `Effect: meditate`, `Coeff` 0.2, `HPCost` 0.05, 병법치 0)
- `internal/content/vocab.go`(`FxRangedWard`·`FxCounterWard`·`FxStartMana`, 병법 효과 `meditate`), `content.go`(`Skill.HPCost`), `internal/core/combat.go`(원거리 물리 피해 감소, `counterTaken`이 반격·호위 반격에 곱함, `hpCost` 지불, `meditate`), `rules.go`(`hpCost`, 병력이 모자라면 `InsufficientHP`), `api.go`(`CounterDamage`에 반격피해감소), `engine.go`(`spawn`: 선견이면 병법치 1/4로 시작), `internal/gui/events.go`("병력이 부족합니다"), `internal/core/guard_traits_test.go`, `internal/content/class_pools_test.go`
- `internal/core/engine.go`(`spawn`), `difficulty_test.go`, `docs/stage_lv_balance.md`: AI 동맹군 스폰도 적과 같은 난이도 `EnemyShift`를 받음 — 어려움에서 적만 오르고 동맹군은 보통 레벨이라 동맹군이 맥을 못 췄다(사용자 지적)
- `assets/scenario/hero/stage15.json`: 앞서(같은 날) 보통 기준으로 넣었던 레벨 Shift를 원래대로 되돌림(궁기병 둘로 줄인 것·지형 띠는 유지) — 어려움 기준 불균형은 위 동맹군 난이도 규칙이 원인이었음
- `stage15.json`: 여포 무리(여포·진궁·조표·조성·고순, 기병 여섯)는 서쪽(x 4~9, y 15~21)에서 조조군을 맞고, 장료 무리(장료·후성·송헌·위속, 기병 여섯)는 동북쪽 끝(y 0~3)에서 늦게 닿게, 둘 다 처음부터 `assault`. 조성은 서쪽 무리 맨 앞 (4,15)이라 하후돈과 1턴에 일기토. 하후돈 선봉·조조 본대는 북서쪽 가장자리(x 0~2)에서 남동쪽을 보고, 본대는 3턴째(하후돈이 물러난 뒤) — 조조군이 여포 바로 옆에서 나와 유비가 가만히 있어도 이겼음(사용자). `_balance` 5판 AI/가만히: 쉬움 2/5·5/5, 보통 5/5·3/5, 어려움 1/5·0/5
- `stage12.json`: 우금군 궁병 하나 더 (21,11), 제갈현 쪽 조조군 보병 둘(오합지졸) — 고순이 다리목 마을에서 끝까지 버텼음(사용자). 가만히 있을 때 고순은 5~8턴, 제갈현은 4~8턴에 물러남
- `cmd/_balance/main.go`: `-player idle`(플레이어 장수는 기다리기만: AI 동맹군이 혼자 얼마나 버티나), `-show`에 회복·치료 이벤트

## 2026-11-09 우이 뒤 진영·원문사극 화살·찔러공격 대각·소패 전투 조정·초원 보정 표시
- `internal/gui/hud.go`(`brief`, `terrainInfoLines`), `internal/core/api.go`(`Engine.Terrain`), `internal/gui/editor_test.go`: 지형 카드의 보정을 병종 기본값이 아니라 엔진이 그 장수에게 계산한 값(특성 포함)으로 보임 — 초원지형보조가 있는 중기병이 초원에서 110%가 아니라 105%로 보였음(사용자 지적)
- `internal/core/combat.go`(`victims`), `core_test.go`: 찔러공격(관통)이 대각선으로 치면 대각선 뒤 칸을 침. 예전엔 가로 성분 쪽 뒤 칸을 쳤음 — 공격한 방향대로(사용자 지적)
- `internal/gui/scene_shot.go`, `assets/scenes/ch15.json`·`tools/scene_maps/ch14_15_scenes.py`(`c15-p11` Shoot 4초·높이 50): 원문사극 화살 — 카메라가 화살과 그 그림자의 가운데를 따라가 길이 화면에서 흘러가게(스크롤), 추격 지연을 줄여(Chase .94→.86) 화살이 화면 밖으로 달아나지 않게, 포물선을 낮춰 화살이 길 위를 날게. 화극은 날아오며 끝이 땅을 향해 비스듬히(150°) 박히고, 화살은 그 자루 20px 높이를 맞히며, 맞으면 자루가 북동쪽으로 넘어가 남서쪽에 머리를 두고 누움(예전엔 거의 누운 채 박혀 화살이 빈 공중을 맞히고 250° 가까이 돌았음) — 쏘는 곳·화살·맞는 곳이 다 이상하다, 스크롤해야 한다(사용자 지적)
- `tools/scene_maps/ch14_15_scenes.py`·`assets/scenes/ch14.json`(`c14-retreat` S_courtyard→S_army_camp, 밤), `story14.json`(장소 "우이 · 서쪽 진영"), `stage14.json`·`maps/map14.json`(서쪽 성 칸 (2,21) 성→주둔지, 지역·승리·대사 "서쪽 진영"), `docs/fullstory.md`: 우이 전투 뒤 성에 있는 것이 어색함 — 진영으로(사용자 지적)
- `maps/map15.json`: 소패 위(화면 북쪽, 맵 대각선 x≈y)로 숲(x+y 25~31)·구릉(17~24)·산(16 이하, 진입 불가) 띠 — 화면 동서(여포 본대·하후돈 쪽과 장료 쪽)가 쉽게 오가지 못하게(사용자 설계)
- `stage15.json`: 여포군 궁기병 넷→둘(무리마다 하나) — 궁기병 비율을 낮추라는 사용자 지시. (같은 날 넣은 레벨 Shift는 위 항목에서 되돌림)

## 2026-11-08 합류 레벨에 난이도
- `internal/content/spawn.go`(`Rules.JoinLevel`), `internal/core/growth.go`(`joinLevel`), `engine.go`(`once`의 join, `begin`이 난이도를 받음), `battle_events.go`(전투 중 join): 합류 장수를 스테이지 레벨에 난이도 `EnemyShift`를 병사(troop) 비율로 더한 레벨로 — 계교 조운이 어려움에서도 17이라 적 졸병(19)보다 낮았다(사용자 "난이도 반영 해야지"). 쉬움 13 · 보통 17 · 어려움 21. `begin`이 난이도를 먼저 정해 시작 지점 앞 합류(`joinBefore`)도 난이도를 따른다
- `internal/core/campaign_content_test.go`, `difficulty_test.go`: 난이도별 조운 레벨 확인, 옛 규칙(합류는 난이도 무관) 시험을 새 규칙으로
- `docs/stage_lv_balance.md`, `logic-growth.md`, `AGENTS.md`: 위 규칙

## 2026-11-08 사용자 점검 묶음: 북해 콩, HUD 상태, 계교 진채, 조조 소개, 공훈 시상대, 부관 일기토 컷인, 퇴장 순서, 화극 화살
- `assets/data/shops.json`(`beihai`), `assets/scenario/hero/explore12.json`(상인 `Shop`): 북해 상인이 콩·보리·술·특급주까지 파는 도구점 — 북해에는 주점이 없어 콩을 살 곳이 없었다(사용자 "상인이 팔아야")
- `internal/gui/hud.go`(`detail` 능력 탭): 상태를 육각형 아래 두 칸(일곱 개부터 세 칸) 격자로 늘어놓고 육각형을 그만큼 줄임(반지름 32 아래로는 안 줄임) — 상태가 많으면 한 줄짜리 글이 이전/다음 쪽 넘김이 되어 버튼에 가려졌다(사용자 지적)
- `tools/mapgen/layouts/hero/map10.txt`, `assets/scenario/hero/maps/map10.json`: 공손찬 진채 (0,8)을 길로 — 맵 밖 여백이 가장자리 칸을 복제해 진채가 다섯 칸 이어졌다(사용자 "진영·성은 떨어져서"). `map03.json`(마을)·`map07.json`(진채)의 맵 밖 복제도 땅만 남김
- `tools/mapgen/mapgen.py`(`SINGLE`): 맵 밖 여백을 채울 때 가장자리의 진채·성·마을·관문은 복제하지 않고 땅만 — 같은 일이 다시 생기지 않게
- `assets/scenario/hero/story05.json`(`c05-f2`), `docs/fullstory.md`: 조조가 손견을 "영천에서 함께 싸운 그 장사 태수, 꾸밈을 싫어하는 무인이니 있는 그대로 대하면 되오"로 소개 — "공은 그냥 아무 말 마시오" 삭제(사용자 지적)
- `internal/core/types.go`(`State.Merit`, `Merit`), `engine.go`(`start`·승리·`spoil`), `growth.go`(`gainXP`), `internal/core/merit_test.go`: 전투의 장수별 경험치·시작 레벨·획득물(스테이지 보상+부목표 보상)을 상태에 둠 — GUI 메모리에만 있어 전투 중 저장·불러오기하면 공훈이 비었고, 부목표 보상(여포 퇴각의 당예개갑)은 어디에도 안 나왔다(사용자 지적)
- `internal/gui/result_merit.go`(새 파일), `windows.go`(`resultWindow`), `game.go`·`view.go`(`battleXP`·`startLevel`·`resultPage` → `resultSkip`), `combat_results_render_test.go`: 승리 창을 공훈 시상대로 — 3위 오른쪽 아래, 2위 왼쪽 아래, 1위 위 가운데 차례로 위에서 떨어지며 메달 색 번쩍임, 4위부터는 짧은 줄(8명 넘으면 "외 n명"), 그 아래 획득(돈 먼저, 아이콘과 개수). 창을 누르면 연출을 건너뜀 — 사용자 요청
- `internal/gui/duel.go`(`duelView`): 부관이 싸우는 일기토도 `Staged` — 부관은 맵 위 유닛이 없어 전환 연출과 초상 컷인이 빠졌다(사용자: 관우 부관 고순 vs 손관 컷신 안 나옴)
- `internal/gui/duel_cutin.go`: 검은 막·띠·번쩍임을 UI 폭보다 1px 넓게 — `uiW`가 기기 폭을 내림해 오른쪽(·아래) 끝 1~2 기기 픽셀에 전장이 비쳐 띠처럼 보였다(사용자 지적)
- `assets/scenes/ch02.json`(`c02-e9`), `ch14.json`(`c14-lh10`): 조조·하후돈, 진궁의 퇴장을 그 줄 뒤 비트(마지막 줄 뒤 비트)로 — 줄 앞 비트에 퇴장이 있어 화면 밖으로 나간 뒤에 대사가 나왔다(사용자 지적). 진궁은 여포가 먼저 나간 뒤 유비에게 읍하고 말한 다음 나간다
- `internal/gui/scene_shot.go`(`ShotTune`): 원문사극 화살을 화면 (.25, .5)에, 여포를 (.3, .6)에 — (.1, .9)는 화면 맨 아래라 대사창 쪽에 묻혀 안 보였다(사용자 지적)
- `internal/gui/uidemo_zz_tmp_result.go`: 승리 창 확인용 임시 데모(`meritresult`)
- `tools/doteditor/tools/civ3d.py`(`lubu`), `tools/doteditor/units/lubu_noncombat.yaml`, `assets/sprites/lubu_noncombat.spr`, `internal/sprite/testdata/units/lubu_noncombat.png`, `assets/data/characters.json`(`lubu.Look.Scene`): 여포 비전투 도트를 civ3d 3D 변환으로 — 꿩깃 두 가닥 금투구(전투 시트의 붉은 themeB), 수염 없음, 철빛 팔·소매, 진영색 가슴, 금 어깨·띠, 붉은 도포와 등의 붉은 망토(themeA), 앉기 자세. 서주 관청에 말 탄 전투 모습으로 걸어 들어와 어색했다(사용자 지적)

## 2026-11-08 청룡언월도 아이콘을 언월도로
- `tools/spritetool/assets/ver5-ui/settings.json`·`pixels.json`·`sources/item_yanyuedao.png`, `assets/graphics/ui/ui.{png,json}`: 청룡언월도 전용 아이콘 `item_yanyuedao`(codex 그림 → 도트 변환) — 붉은 긴 자루 끝에 초승달 날, 날 밑 청록 용머리와 붉은 술, 금 물미. 극·창과 같은 대각선 구도
- `assets/data/equipment.json` `qinglong_blade` `Icon`: `dao` → `yanyuedao` — 고정도와 같은 손잡이 짧은 도 아이콘이라 자루에 단 월도로 보이지 않았다(사용자 지적). 고정도는 `dao` 그대로

## 2026-11-08 장면 이동에 난이도, 승급한 채로
- `internal/core/waypoint.go`·`engine.go`(`beginAt`)·`session.go`: `NewAt`이 난이도를 받고, 인물을 레벨만 올리던 것(`raiseTo`)을 합류 때처럼 그 레벨의 승급 병종까지(`joinAt`) — 사용자 "장면이동할때 난이도 설정 가능하게", "아군 승급이 안 되어 있는데 승급 시켜 주고"
- `internal/gui/waypoints.go`·`windows.go`·`game.go`(`jumpNode`): 장면 이동 목록에서 고르면 난이도 창을 거쳐 시작
- `internal/core/waypoint_test.go`: 승급·난이도 확인

## 2026-11-08 복숭아 숲 맵을 가로세로 두 배로
- `assets/graphics/maps/S_peach_grove2.json`: 바닥 격자 48×44 → 96×88 작은 칸(`origin` (−14, −14) → (−38, −36), 가운데 그대로), 새로 늘어난 테두리에 복숭아나무 386그루(기존과 같은 간격, 가장 가까운 나무 3.3칸 이상)와 떨어진 꽃잎 14개 — 숲에 들어서자마자 왼쪽 아래로 맵 끝 검은 바탕이 보였다(사용자 지적)

## 2026-11-08 11장 평원 성문으로 떠나기, 손건 11장 합류, 간옹 농담, 계교 전풍, 공손찬 칼 세워 듦, 서주성 강 없앰
- `internal/content/explore.go`(`ExploreExit.Node`), `internal/core/explore.go`(`leaveBy`, `Goal.do`), `internal/gui/explore.go`(출구 페이드 뒤), `internal/cli/explore.go`, `internal/core/explore_test.go`: `To` 대신 `Node`를 단 출구는 걸어 나가면 그 이벤트를 연다(walk 명령의 `Option`이 비고 X,Y가 출구 칸), 안내는 본 이벤트처럼 — 탐험이 끝나는 길이 출진 질문과 `Leave` 이벤트뿐이라, 성문을 걸어 나가 떠나는 연출을 할 수 없었음
- `assets/scenario/hero/explore11_camp.json`, `story11.json`(`Events`: `c11-envoy-pingyuan`~`c11-p-back`, `c11-gate`), `assets/scenes/ch11.json`: 현청 조운의 출진 질문을 없애고, 조운에게 말하면 공손찬의 전령이 현청 문으로 달려 들어와 "공손 장군께서 급히 찾으십니다. 서주에서 사자가 왔습니다", 유비 "곧 가겠다." → 평원 북문 `북평으로`가 열리고 걸어 나가면 북평 — 사용자: 조운의 질문이 출진처럼 보임, 성문으로 걸어 나가게
- `story11.json`(`c11-b6` join sunqian), `story13.json`(`c13-r21` 삭제): 손건 합류를 13장 서주 계승에서 11장 북평(길잡이로 나설 때)으로 — 사용자 결정
- `story11.json`(`c11-e2b`), `ch11.json`, `tools/unit3d/scene_people.py`(`draw`), `tools/doteditor/units/gongsunzan_noncombat.yaml`, `assets/sprites/gongsunzan_noncombat.spr`, `internal/sprite/testdata/units/gongsunzan_noncombat.png`: 공손찬이 "나를 농락하는구나!" 하고 일어나 진진을 본 뒤 칼을 뽑아 든다; `draw` 자세를 앞으로 겨눈 찌르기에서 경보병 대기처럼 칼을 세워 든 자세로 civ3d 다시 변환 — 사용자 요청
- `explore01.json`·`explore02.json`(Chatter·대사), `story04.json`(`c04-c3`), `story13.json`(`c13-x05`), `explore13.json`, `explore14.json`, `docs/data-speech-style.md`(간옹 항목): 외상값 농담은 1장 첫 만남 한 번만, 나머지는 지금 상황을 비트는 재치로 — 사용자 "옛 약점을 들추지 말고 재치 있게"
- `assets/scenario/hero/stage10.json`(`opening`·`vanguard-clear`·`all-out`): 원소·전풍·국의의 시작 대화를 A안으로(전풍은 강가 수비, 원소는 백마를 끌어들여 노병으로 꺾자), 말하는 쪽을 보게 `face` 컷신 단계 — 사용자 승낙 A안
- `tools/scene_maps/xuzhou_town.py`, `assets/graphics/maps/S_xuzhou_town.json`, `explore14.json`(뱃사공→짐꾼): 서주성 탐험 맵의 사수·나루·배를 없애고, 북쪽 성벽을 맵 끝까지 이어 틈을 막고, 동쪽을 집과 채마밭으로 — 사용자 "강 없애"
- `internal/gui/uidemo_opening.go`: 배치하는 스테이지는 60프레임에 기본 배치로 시작(B10 시작 캡처용)
- `docs/fullstory.md`, `presentation-explore.md`, `presentation-scene.md`: 위 내용 반영

## 2026-11-08 재생 카메라가 유닛을 따라가고, 대사가 배속을 따름
- `internal/gui/camera_pan.go`(`onScreenAt`·`glideFirst`·`followWalk`·`nearMiddle`·`glideToLead`), `view.go`, `game.go`(`follow`): 재생 중 걷는 유닛(적 이동·컷신·강제 이동)이 화면 가운데 영역을 벗어나면 카메라가 걸음이 끝날 때까지 부드럽게 따라감, 재생 중 카메라 이동은 배속을 따름 — 긴 경로가 화면 밖으로 걸어 나가던 문제
- `internal/gui/cutscene.go`(`walkCells`), `player.go`: 컷신 단계 묶음과 이벤트 강제 이동이 화면 밖이면 먼저 카메라를 그쪽으로 옮기고 시작(이벤트 행동은 주체가 없어 AI 턴 카메라가 가지 않았음, 파재가 두리번거리는 장면 등)
- `internal/gui/battle_speech.go`: 전장 대사의 카메라 순간 이동을 화면 밖일 때만 미끄러지듯 옮기는 것으로
- `internal/gui/turn_banner.go`: 아군 차례가 오면 군주(없으면 아직 안 움직인 첫 아군)가 화면 밖일 때 그쪽으로 카메라 이동 — 적이 마지막에 움직인 곳에 카메라가 머물던 문제
- `internal/gui/game.go`(`textSeconds`), `view.go`, `scenario.go`, `explore.go`, `battle_speech.go`: 글자가 나오는 속도·재촉·자동 넘김·전장 말풍선을 배속이 곱해진 시계로 — 스토리 대사가 ×2·×4를 무시했고, ×4 전장에서는 말풍선이 글자가 다 나오기 전에 사라졌음
- `internal/gui/uidemo_camfollow.go`(새: `camfollow`, `camfollow-x4`, `textspeed`, `textspeed-x4`), `camera_pan_test.go`(새): 확인용 데모와 시험

## 2026-11-07 큰 창은 960 폭으로 가운데
- `internal/gui/ui_kit.go`(`sheetMax` 1180→960), `officer_window.go`, `unit_window.go`: 화면을 채우던 창(장수 창·출전 준비·부대 상세·부관 임명·장비)을 960 폭으로 묶어 넓은 화면에서는 가운데, 좁은 화면에서는 꽉 차게; 장수 창 전투력은 큰 육각형과 능력별 막대·이동·사거리로 채우고, 열전 글은 창 안에서 줄바꿈 — 사용자 "창이 무의미하게 가로로 긴 거 같은데", "열전이나 전투력 … 뭔가 훵한 거 같았거든"

## 2026-11-07 닫기는 오른쪽 아래 끝, HUD 장수 칸은 예전으로, 장수 창 전환 한자리
- `internal/gui/ui_kit.go`(`closeRow`), `officer_window.go`, `unit_window.go`, `deputy_window.go`, `equipment_window.go`, `levelup.go`, `windows.go`, `save_window.go`, `shop.go`: 모든 창의 닫는 버튼을 오른쪽 아래 끝 `닫기` 하나로(`다 배웠음`·`나중에`·`취소`·`확인` 없앰), 다른 할 일은 그 왼쪽에 조금 떨어뜨림; 옛 창은 내용 밑 띠에 `닫기`, 상점은 `N개 사기`/`N개 팔기` — 사용자 "다 배웠음 이렇게 나오니 헷갈려", "물건 살 때도 확인이라고 적혀 있으니 무슨 의미인지 모르겠음"
- `internal/gui/hud.go`, `hud_panel.go`, `equipment_window.go`, `unit_tabs_render_test.go`(되살림), `hud_brief.go`(삭제): HUD 장수 탭을 간단 보기에서 예전 상세(상태·경험치·능력/특성/장비/열전 탭)로 되돌림, 능력 탭 육각형은 패널이 낮으면 줄어듦, 정보 패널 위 여백·손잡이 띠를 줄여 폰 160%에서 다 들어가게 — 사용자 "상태이상도 안 보이고 경험치도 안 보이고 … 예전 게 훨씬 좋았음"
- `internal/gui/officer_window.go`: 장수 창의 `목록`·`표`·`소지품`을 왼쪽 위 전환 탭 하나로, `목록으로`·`장수로` 없앰 — 사용자 "표로 전환하는 버튼은 좌상단에 있고, 목록 전환하는 버튼은 우하단에 있고"

## 2026-11-07 왼쪽 위 판은 있는 버튼만
- `internal/gui/hud_corner.go`, `skin.go`: 진행판의 빈칸(`emptySlot`)을 없애고 그 화면에 있는 버튼만 붙여 놓으며, 판 폭을 버튼과 머리줄에 맞춤 — 사용자 "빈칸 그냥 없애주고, 활성화된 버튼만"

## 2026-11-07 전투력 탭에는 전투 능력만
- `internal/gui/unit_window.go`, `officer_window.go`: 부대 상세·장수 창의 전투력 탭에서 통솔·무력 같은 열전 능력 표를 빼 열전 탭으로 옮김(부대 상세 열전은 주장·부관·부대 표), 전투력은 육각형과 병력·병법치·공격·방어… 표만 — 사용자 "전투력은 부대 전투력, 병력/병법/공격/방... 이런 것만"

## 2026-11-07 장수·부대·특성 화면 개편 (폰 크기 기준)
- 결정: 장수·부대·특성 화면을 폰 914×411dp 기준으로 다시 짠다 — 누르는 것 48, 본문 14·최소 12, 할 일 버튼은 오른쪽 아래(맨 오른쪽 주 행동), 창 오른쪽 위에는 버튼 없음 · 이유: 사용자 "터치하고 글씨 읽는다고 했을 때 저게 될 거 같냐", "주요 액션 버튼을 우하단으로", "창 닫는 걸 이야기해야 했어" — 이전 화면은 폰에서 버튼 약 25dp, 글자 약 11dp였다 · 영향받는 문서: [plan-party-ui.md](plan-party-ui.md), [presentation-ui.md](presentation-ui.md)
- `internal/gui/ui_kit.go`(새): 48 버튼·탭 줄·목록 줄·할 일 줄·특성 칩과 선반·특성 설명 카드·육각형, 화면을 채우는 판(`sheetWindows`)
- `internal/gui/officer_window.go`(새), `party.go`, `scenario.go`, `trait_catalog.go`: 관리 창의 장수 탭을 왼쪽 목록 + 오른쪽 탭 넷(전투력·특성·열전·장비)으로, 표로 보기, 소지품 — 스토리에서도 특성을 배우고 장비를 바꾼다(사용자 "스토리에서 특성 배움, 장비 장착 가능하도록")
- `internal/gui/sortie.go`(새), `game.go`: 전투 노드에서 출전 준비 화면을 그리고(강제 출전 스테이지는 지금처럼 바로), 출진이 배치로 넘어간다 — 사용자 "출전과 부관, 이거 직관적이야"
- `internal/gui/unit_window.go`(새), `internal/core/formation.go`(`DeputyBlend`): 부대 상세 — 부관 가중치와 혼자/보정/부대, 주장·부관 특성 선반을 나눠 보기
- `internal/gui/deputy_window.go`, `equipment_window.go`: 부관 임명과 장비를 화면을 채우는 목록 + 오른쪽 미리보기로, 장비 고르기 창을 장비 창에 합침
- `internal/gui/deployment.go`: 아래 카드 띠와 배치의 장수 창을 없애고 오른쪽 위 `전투 시작`, 오른쪽 아래 출전 부대 — 사용자 "하단을 채워버리니 더 길쭉해서 이상해", 장비·부관·출전 여부는 출전 준비에서
- `internal/gui/hud_panel.go`, `hud_brief.go`(새), `hud.go`, `battle_log.go`: 전투 HUD를 오른쪽 위(차례·진영 종료·관리·메뉴)와 오른쪽 아래(탭 정보 패널)로 나눔, 장수 탭은 간단 보기와 `자세히 보기`(부대 상세, 보기만), 기록 높이 손잡이는 패널 위쪽, 터치에서는 패널이 흐려지지 않음 — 사용자 "정보나 그런 건 우상단에서 우하단으로, 배속 같은 보조적인 건 좌상단에", 진영 종료는 원래대로 위
- `internal/gui/levelup.go`(새), `windows.go`: 레벨 업 창에 지금 배울 수 있는 특성 칩과 `나중에`/`특성 배우기 ›`, 학습 창은 배울 장수만

## 2026-11-07 세객·종횡가의 허리 인장 대신 서신
- `tools/doteditor/tools/mounted_kits/orator.py`, `units/orator.yaml`·`diplomat.yaml`, `assets/sprites/orator.spr`·`diplomat.spr`, `internal/sprite/testdata/units/`: 허리 인장을 빼고, 비어 있던 왼손에 서신(흰 비단 두루마리·붉은 끈·봉인, 종횡가는 금 봉인)을 모든 동작에서 듦. 공격은 부채와 목소리 고리 그대로 — 사용자 "핵심이 말빨", "허리 빼고", "서신은 무기 없는 한팔에 들고있는거고, 종횡가는 봉인을 금색으로"
- 서신을 iron1(두건·망토 테두리와 같은 칸)에서 말 털색 칸(horseSkin)으로 옮기고 누런 황색으로 — 사용자 "서신이 너무 하예… 머리의 띠랑 종횡가의 망토색이 하예졌어. 테마색 다른거 써서… 누리끼리한 황색으로"

## 2026-11-07 세객·종횡가는 부채에 두건·인장·목소리 고리
- `tools/doteditor/tools/mounted_kits/orator.py`, `units/orator.yaml`·`diplomat.yaml`, `assets/sprites/orator.spr`·`diplomat.spr`, `internal/sprite/testdata/units/`: 붓을 버리고 회색 부채로; 세객은 흰 천 두건(복건), 종횡가는 금 장식 관모; 허리 앞에 금 인장과 붉은 끈(말 안장색 키, 걸을 때 흔들림, 종횡가는 두 가닥); 공격은 카메라를 향한 목소리 고리(세객 두 겹, 종횡가 세 겹) — 사용자 "붓이 막상 보니 좀 어색하다. 세객도 책 계열로", 구별은 A(머리)·B(허리 인수)·D(공격 효과)로 승낙

## 2026-11-07 세객·종횡가는 붓, 군사는 부채
- `tools/doteditor/tools/mounted_kits/orator.py`, `units/orator.yaml`·`diplomat.yaml`, `assets/sprites/orator.spr`·`diplomat.spr`: 절(사신의 깃대)을 크게 그린 붓(대나무 붓대·금 고리·흰 붓털·먹 끝)으로, 공격은 허공에 굵은 먹 획을 긋고 먹방울을 튀김 — 사용자 "세 단 달린 절이 잘 안 보인다. 붓은 어때?", "크게 그려서 좀 튀게". 붓대는 말 털색 키(horseSkin)로 따로 둠 — themeA는 종횡가의 관모라 함께 바뀌었다
- `tools/doteditor/tools/mounted_kits/grand_strategist.py`, `units/grand_strategist.yaml`, `assets/sprites/grand_strategist.spr`: 군사의 금 여의를 참모의 깃털 부채로(여의 함수 삭제) — 사용자 "이상한 망치같은거 들고 있는데, 참모처럼 부채로". 원래처럼 denoise까지
- `internal/sprite/testdata/units/orator.png`·`diplomat.png`·`grand_strategist.png`: 기준 그림 갱신
- `units/grand_strategist.yaml`(themeB), `grand_strategist.spr`: 군사 부채를 붉은색에서 회색으로 — 사용자 "빨간색이 너무 튀어. 회색계열로"

## 2026-11-07 장면 이동은 디버그 모드 밖에서도
- `internal/gui/game.go`: 타이틀 메뉴의 "장면 이동"을 `Debug` 조건 밖으로 — 사용자 "debug 모드 아니어도 되게". 일기토·맵에디터·데미지/경험치 배율은 그대로 디버그 전용

## 2026-11-07 실패하던 테스트 정리
- `internal/content/purity_test.go`: "관리"(화면 메뉴 낱말)를 엔진 어휘로 허용, 임시 도구(`cmd/_이름`, `uidemo_zz_tmp*`)는 검사에서 뺌 — 임시 도구는 확인하려는 데이터 이름을 쓰는 게 정상이고, "관리"는 대장군부 관리 인물 이름과 겹쳤을 뿐
- `internal/sprite/testdata/units/`: 세객·종횡가·여포·여포(맨손)·유비 기마·유비·장비 비전투 기준 PNG를 `golden.py`의 `render`로 다시 뽑음 — 시트는 바뀌었는데 기준 그림이 옛것이었다
- `tools/scene_maps/ch14_15_scenes.py`(→ `assets/scenes/ch14.json`·`ch15.json`): 서주 관청의 유비·조정 사자가 책상 옆 5열 대신 3열로 오감 — 책상 자리를 밟고 지나갔다
- `tools/scene_maps/long_field.py`(→ `S_long_field`): 들머리의 나무를 군사가 빠지는 줄(v 4~14) 밖으로, 이정표를 기령이 달리는 줄 밖(u 10)으로 — 퇴장·질주가 나무와 이정표를 뚫고 지나갔다
- `assets/scenes/ch11.json`(`c11-envoy`): 공손찬이 칼을 뽑을 때 걸어 나가지 않고 제자리에서 일어선다 — 나가던 칸(2, 2)이 지도 탁자 위였다
- `internal/gui/scenario_test.go`: 장면 효과 목록에 화극(`halberd`, `halberd_throw`) 추가; 14장 전투 뒤 나레이션은 15장 첫 장면(`c15-g00`)으로 옮김 — 장면 없는 나레이션이었다

## 2026-11-07 문관 세 갈래, 번아는 19장 고성 합류
- 결정: 책략 병종을 공격(참모·군사)·방해(세객·종횡가)·회복(방술사·선술사) 세 갈래로 나누고 서생은 화계·구휼·집중만 배운다 · 이유: 사용자 "책략 계열을 공격책략, 방해책략(&디버프), 회복책략(버프) 이렇게 병종을 셋으로", "서생에서 너무 많은 책략을 배우니 별로" — 방해 책략은 데이터에 있는데 배우는 병종이 없었고 서생 Lv10이면 승급할 이유가 적었다. 갈래 이름은 군사·책사가 비슷하다고 해서 세객·종횡가 · 영향받는 문서: logic-traits.md, logic-combat.md
  - `assets/data/classes.json`: 서생 풀 화계·구휼·집중, 승급 갈래에 세객 추가; 참모 풀 부관임명·확산·수계·지계·격파, 구휼은 서생에서 이어받음; 세객(`orator`, 보너스 6·7·13·10·11·12, 병법치 34, 이동 5)·종횡가(`diplomat`, 6·7·15·11·12·13, 40, 5) 추가; 방술사·선술사 계획에서 수계·지계 삭제 — 갈래를 섞지 않게
  - `assets/data/traits.json`·`skills.json`·`equipment.json`(삼략): 화계·수계·지계확산을 `확산` 하나로, `계략확산` 신설(대혼란·독무·위축·와해를 연다), 견제강화 삭제, 격파·상태이상연장·약점공략 신설 — 사용자가 정한 규칙
  - `internal/content/vocab.go`, `internal/core/combat.go`: `absorb_mana`(퇴각시킨 적의 병법치를 빨아들임), `status_double`(자신이 건 디버프·상태이상 지속 2배), `crit_vs_ailing`(상태이상이 걸린 적에게 공격·책략 치명타)
  - `internal/core/traits_test.go`, `internal/testdata/mini/traits.json`: 세 규칙 테스트; `internal/content/spell_roots_test.go`·`class_pools_test.go`: 견제·계략도 병종이 가르치는 뿌리로
  - `assets/data/characters.json`: 손건 `Look.Sprites`를 서생·세객·종횡가로 묶음 — 합류 때 자동 승급이 참모로 가지 않게; `assets/scenario/hero/stage09.json`: 봉기를 세객으로 — 사신으로 간 인물만 세객, 이유·전풍 등은 참모 그대로(사용자)
  - `assets/data/mapeditor.json`(서생 묶음에 세객·종횡가), `items.json`(인수 설명 "갈래가 여럿이면")
  - `tools/doteditor/tools/mounted_kits/orator.py`, `units/orator.yaml`·`diplomat.yaml`: 세객(참모 몸·서생 상투·절 세 술)·종횡가(군사 몸·망토·관모·절 네 술) 3D 변환 도트 — 스크립트가 픽셀을 만든 예외 경로(class-sprite-3d)
- 결정: 번아는 13장에 합류하지 않고 소패에 남아 피난민을 돌보다가 19장 고성에서 합류한다 · 이유: 사용자 "이 타이밍에 미축,미방 둘까지 같이 합류하니까 신규 캐릭터가 너무 많아서 정신이 없다" · 영향받는 문서: fullstory.md
  - `assets/scenario/hero/story13.json`: `c13-d11` 합류 삭제, `c13-d04` "저는 소패에 남아 함께 내려온 사람들을 마저 돌보겠습니다."; `internal/core/campaign_content_test.go`: 번아는 파티에 없음, 합류 레벨 테스트는 미축 합류(`c14-d16`)로
  - `docs/fullstory.md`: 13장 S#7, 15장 S#1(약재 수레, 대본 승낙 전), 19장 고성 합류

## 2026-11-06 합류 장수 특성치는 레벨에서 계산
- 결정: 장수 정의의 `Points`를 없애고 인물을 만들 때 `PointsPerLevel × (Level − 1)`로 준다 · 이유: 사용자 "유입되는 장수는 특성치가 100x(레벨-1)여야함" — 손으로 적던 값이 고순(Lv5 200)·미축·미방·번아(Lv20 0)에서 어긋나 있었다 · 영향받는 문서: logic-growth.md, stage_lv_balance.md
  - `internal/content/content.go`(`Character.Points` 삭제), `validate.go`, `internal/core/engine.go` `addCharacter`, `assets/data/characters.json`·`characters_story.json`(`Points` 줄 삭제), `internal/gui/uidemo_zz_tmpjulu.go`(레벨만 지정)

## 2026-11-06 번아의 침술
- 결정: 번아의 의술(방술사 Lv25 병종 특성과 같음)을 빼고 고유 특성 「침술」을 준다: 아군에게 책략(회복·버프 등)을 걸면 그 아군의 상태이상이 모두 풀린다. 비용 1000 · 이유: 사용자 "번아의 특성은 전부 병종 특성 아냐?", "침술 좋네… 특성 1000은 되야겠는데" — 방술사는 회복과 각성(해제)에 두 번 행동해야 하는데 번아는 한 번에 한다
  - `internal/content/vocab.go` `FxSpellCure`(`spell_cure`), `internal/core/combat.go` `spell`: 같은 편에게 건 상태이상 아닌 책략이면 대상의 해로운 상태를 지움
  - `assets/data/traits.json` `acupuncture`, `assets/data/characters_story.json` 번아 `Learn`: 침술·도술
  - `internal/testdata/mini/traits.json` `needles`, `internal/core/traits_test.go` `TestSpellCureEndsTheAllysAilments`
  - `docs/logic-traits.md`: 1000 비용 목록, 번아 줄

## 2026-11-06 우이 전투 손질, 14~15장 미리보기를 본편으로
- 결정: 여포군·동탁군 진영색을 원래 남색으로 되돌린다 · 이유: 사용자 "둘 다 원래의 남색으로" — `assets/data/game.json`
- 결정: 장료는 경기병·중기병·친위대 모두 전용 도트 `zhangliao`로 그린다 · 이유: 사용자 요청 — `assets/data/characters.json` `Look.Sprites`
- 결정: 합류 장수가 최대 출전보다 많으면 필수·군주를 넣고 레벨 높은 순으로 채워 기본 출전을 만든다. B14 최대 출전 8 · 이유: 사용자 "레벨 높은 8명이 기본 출전 후 조율" — 전에는 명단이 넘친 채 출전 준비에 들어가 플레이어가 덜어 내야 했다
  - `internal/core/engine.go` `fitSortie`, `internal/core/core_test.go`(넘친 명단 기대값 3 → 2), `internal/core/campaign_content_test.go`(일기토 장수가 기본 명단에서 빠지면 마지막 자리와 바꿈), `docs/logic-campaign.md`, `assets/scenario/hero/stage14.json`(Max 8)
- 결정: cmd/_scene15 미리보기의 대본·장면을 본편에 넣는다 · 이유: 사용자 "미리보기에 있는 것도 본편에 적절히 넣어죠"
  - `assets/scenario/hero/story14.json`: 서주 순시 뒤에 서주성 앞(`c14-gate`)·관청(`c14-hall`)·조서(`c14-envoy`)·수춘(`c14-yuanshu`), 그다음 우이 전투와 "광릉으로 물러났다". 임시 연결 해설 `c14-march`는 삭제. 미리보기의 c15-lg·lh·e·y 노드는 c14-로 이름을 바꿈
  - `assets/scenario/hero/story15.json`(새 파일), `scenario.json` 15장: 광릉 진영 밖(`c15-grain`)·군막(`c15-spy`)·들판 원문사극(`c15-clash`). 미리보기 끝 노드와 전투 자리 해설은 뺌
  - `assets/scenes/ch14.json`(도겸 임종 옆에 넷), `ch15.json`(새 파일): `tools/scene_maps/ch14_15_scenes.py`(옛 `cmd/_scene15/gen_scenes.py`)가 만든다
  - `assets/data/characters_story.json`: 조정 사자(`court_envoy`)·양홍(`yanghong`)·수문장(`gatekeeper`) — 미리보기의 cast.json에서 옮김
  - `cmd/_scene15`: story·cast·scenes.json을 지우고 본편 장(14·15장)을 띄우는 화살 연출 조율 도구로 남김

## 2026-11-06 우이 전투(B14) 구현: 다리를 건너면 여포가 앞뒤로
- 결정: 우이 전투를 사용자 설계대로 다시 짠다. 회수가 북쪽 모서리를 감싸고, 다리를 건너 원술군의 작은 성을 치면 북쪽(출발지)과 남쪽 진채에서 여포군이 나오고 건너편 원술군도 함께 덮친다. 승리는 유비가 서쪽 성으로 물러나는 것, 부목표·보상 아이템은 없다 · 이유: 사용자 설계("승리 목표는 서쪽의 성으로 유비가 도망가는 곳… 딱히 보조목표나 보상은 없음")
  - `tools/mapgen/layouts/hero/map14gen.py`·`map14.txt` → `assets/scenario/hero/maps/map14.json`: 24×24, 회수 호·다리·건너편 성·남쪽 울타리 진채·서쪽 성
  - `assets/scenario/hero/stage14.json`: 원술군 16(기령·보병·무도가·산적·궁병), 이벤트 `opening`·`bridge`(목표를 건너편 성으로)·`lubu`(여포군 18 등장, 원술군 assault, 목표를 서쪽 성으로), 관우 대 기령 무승부 일기토, 출전 10
  - `assets/scenario/hero/story14.json`: `c14-march`(임시 연결 해설)·`c14-battle`·`c14-after` — 여포 도착·조서·수춘 장면은 아직 미리보기에만 있어 그 자리를 해설 한 줄로 잇는다
  - `assets/data/characters_story.json`: 후성·송헌·위속(중기병)·조성(궁기병) 추가, 능력치 통솔 67·무력 71·지력 32 언저리, 일러스트 없이 투구(iron)·말·안장 색으로 구별 — 테마색(themeA)은 기병 시트에서 창대에만 칠해져 구별이 안 됐다
  - `assets/data/game.json`: `dong` 진영색을 검은색 계열로 바꿨다가 위 항목에서 되돌림
  - `internal/core/campaign_content_test.go`: 전투 수 13 → 14
  - 밸런스(`_balance -player ai`, L23): 승 1/5. 다리 앞에서 원술군과 오래 싸우는 AI가 여포군 등장 뒤 3~8턴에 유비를 잃는다. 원술군 일반병은 Shift −0.12, 다리 앞 보병은 react
- `docs/fullstory.md`: 14장 [전투] 우이 전투를 구현 내용으로 바꿈(옛 설계의 순정·5턴 깃발·삼첨도 부목표 삭제)

## 2026-11-05 합류 카드·장수 창 넘침, 특성 배우기를 특성 목록으로, 폰 출전 준비 창
- 결정: 따로 된 학습 창과 "특성 배우기" 버튼을 없애고 관리 창 특성 탭에서 배운다. 레벨업·웨이포인트로 학습이 열리면 관리 창이 그 장수의 특성 탭으로 열리고, 닫으면 기다리던 학습이 닫힌다 · 이유: 사용자 "조운 합류 시 특성 배우기가 경험치 바 침범, 차라리 지우고 특성 목록에서 배우기 넣자"
  - `internal/core/growth.go`: `learn`이 대기열 밖에서도 `CanLearn`이면 배움, `Learnable` 공개; `internal/gui/trait_catalog.go`: 상태 칸(습득·배울 수 있음·특성치 부족·미습득), 설명 칸의 `배우기 · 특성치` 버튼, `updateLearning`; `scenario.go`: 특성 배우기 버튼 삭제, 표에 배울 수 있음 표시; `party.go` `learning`; `game.go`: 학습 창 그리기·목록 스크롤 삭제; `learning.go`·`uidemo_learn.go` 삭제(CLI 학습 화면은 그대로)
- `internal/gui/acquire.go`: 합류·획득 카드 높이를 가장 긴 카드의 특성 칩·장비 칩·도구 설명에 맞춤(`acqCardHeight`), 장수 창 높이를 특성 줄 높이 합으로(`traitRowHeight`), 열전 줄바꿈 폭을 좁힘 — 조운처럼 특성이 넷이면 칩이 카드 밑 안내 문구와 확인 버튼을, 장수 창의 특성 줄이 창 밖으로 넘쳤다(사용자 "특성 삐져나옴, 아이템도")
- `internal/gui/deployment.go` `deploymentOfficer`: 세로가 모자라면(폰) 창을 두 단으로 넓혀 왼쪽에 초상·능력치, 오른쪽에 장비·부관·대기로 돌리기를 두고, 줄 높이를 34까지 줄여 한 줄로 — 폰 160%에서 창이 204px라 대기로 돌리기가 능력치 위에 얹히고 장비 줄은 아래 카드 띠에 가려졌다(사용자 "모바일에서 대기로 돌리기 등 장비 창이 가려짐")

## 2026-11-05 태산을 단순하게, 일기토 여섯 판 대사, 장비의 말
- 결정: 태산(B13)은 절벽을 걷어 낸 A안(길 위쪽 구릉 + 작은 바위산 셋, 아래쪽 들), 서쪽 능선 우회로와 산채 쪽문, 백성 우리를 없애고 부목표 없는 판으로 · 이유: 사용자 "절벽 사이 좁은 길, 전투 경험 매우 나쁨", "절벽은 화면 위쪽으로만", "민중 빼고 서브목표 없는 간단한 안", "좌상단 우회로는 없애자"
  - `tools/mapgen/layouts/hero/map13.txt` → `maps/map13.json`(mapgen), `stage13.json`: 백성 셋·`Sub`·`pen-open`·구역 1·3·능선 산적 삭제, 우리 산적은 `field` 그룹 `react`, 언덕 궁병 `react`, 번궁 개전 대사를 길 하나뿐인 산길에 맞춤
  - `story13.json`: 백성 구출 분기(`c13-d08`)를 지우고 번아가 답례로 약낭을 늘 준다("구해 주신 은혜를 갚을 길이 없습니다…"), `campaign_content_test.go`에서 `flag-taishan-captives` 뺌, `fullstory.md` B13·S#7
- 결정: 장비는 사람으로는 여포·안량과 견줄 만하나 말이 밀린다. 추격전에서 "말아, 내 말 좀 들어라!"/여포 "적토는 아직 숨도 차지 않았다", 거록에서 안량이 요리조리 피하자 "니 말 탐난다. 바꾸자!", 7장 술자리에서 공손찬의 백마 제안을 반긴다 · 이유: 사용자 제안 — 8장 "백마 골라 타게 해 주신다던 거, 아직 유효하쥬?"의 까닭이 된다. 연의에 장비가 말 때문에 밀렸다는 대목은 없고 "사람 중엔 여포, 말 중엔 적토"에 기댄 창작
  - `stage07.json` `bianshui-zhangfei-lubu` 대사 세 줄, `stage09.json` `julu-zhangfei-yanliang` 대사 네 줄과 마지막 줄, `fullstory.md` 7장 술자리
- `stage11.json`·`stage12.json`·`stage13.json`: 북해 조운–관해, 서주 장비–우금, 태산 관우–장패·고순–손관 일기토에 대본(`Beats`)을 씀 — 대본이 없어 모두 같은 기본 연출이었다(사용자 "북해 관해 이후 일기토 천편일률"). 판본은 사용자가 고름: 조운 "다음 합에서 끝내겠소", 우금은 호로관 이야기를 들은 조조의 장수, 장패는 거둔 사람/가둔 사람, 고순은 "칼로 하겠다"
- `characters_story.json` 번아 `Level` 1 → 20: 방술사(2단계)인데 Lv1이라 모든 장수를 넣는 편집기 시험판(일기토 미리보기 포함)이 `CorruptSave`로 멈췄다. 미축과 같게

## 2026-11-05 난이도, 합류 병종, 장수 능력치, 거록·계교·태산 손질
- 결정: 새 게임에서 쉬움·보통·어려움을 고른다. 기준 레벨 공식은 그대로 두고, 난이도는 적 전원의 직급에 Shift를 더하고(쉬움 −0.15, 어려움 +0.15) 파티 경험치에 배율을 곱한다(130%·100%·85%). 플레이어에게는 이름과 설명만 보인다 · 이유: 사용자 결정. 계수(1.0/1.5/2.0)로 바꾸면 판이 갈수록 차이가 벌어지고(B40에서 81 대 62) 어려움은 49판째에 레벨 상한에 닿으며, 경험치가 레벨 차로 붙어 플레이어도 따라 올라와 차이가 흐려진다. Shift는 직급과 같은 "능력치 비율"이라 끝까지 같은 세기 차이가 난다. 기준 레벨이 그대로라 합류·웨이포인트 레벨도 그대로다
  - `assets/data/game.json` `Difficulties`, `internal/content/content.go` `Difficulty`·`DifficultyOf`, `validate.go`; `internal/core/engine.go` `NewGame`·`difficulty`·`xpScale`, 적 스폰에 `EnemyShift`; `growth.go` 경험치 두 곳이 `xpScale`; `api.go` 저장 복원이 규칙에 있는 난이도를 받음; `internal/session/session.go` `Request.Difficulty`; `internal/gui/windows.go` 난이도 창, `game.go` "새로 시작"이 그 창을 엶; `internal/cli/play.go` 난이도 화면; `cmd/_balance` `-difficulty`; `internal/core/difficulty_test.go`
- 결정: 합류하는 장수는 합류 레벨에 닿는 병종으로 들어온다(자기 승급 경로의 첫 갈래, NPC의 `promotedAt`과 같다). 뒤에 전투가 아직 없는 합류는 마지막으로 치른 전투의 레벨로 · 이유: 사용자 "조운이 최저 병종으로 합류" — 계교 Lv17 조운은 이제 중기병. 번아는 13장 끝 합류라 다음 전투가 없어 Lv3 방술사(저장 검증 위반)로 들어왔다
  - `internal/core/growth.go` `joinAt`, `engine.go` `once`·`joinOrder`, `battle_events.go` 전투 중 합류(승급 뒤 스폰해 병력이 새 병종으로 찬다), `internal/content/content.go` `LastBattleOrder`, `campaign_content_test.go`
- `assets/data/characters.json`·`characters_story.json`, `docs/data-character.md`: 관우 민 83→65, 장비 민 92→87·운 72→88, 조운 민 96→94·운 90→65, 장료 86/88/72/80/62/70 → 93/96/80/89/90/87(문서 표 값에 무력·운 상향), 고순 민 62→82·운 50→36. 문서 표의 고순은 데이터와 맞춤 — 사용자: 관우는 통무지매가 높으니 민첩 낮게, 조운은 민첩 특화, 장비는 민첩·운 둘 다 높게, 장료는 너무 박함
- `characters.json` 봉기, `docs/logic-traits.md`: 귀모 → 전가 — 사용자 "귀모가 있다고 할 만한 장수가 아님". 책략 최대 사거리 4에 +2, 이동까지 더하면 10칸 가까이에서 날아와 어디서 맞는지 모른다. 전가는 전풍을 참소한 봉기다움
- `assets/scenario/hero/stage09.json` `zhanghe-out`: 장합이 나서면 창병·고람·심배·성의 셋까지 모두 `assault` — 사용자 결정
- `assets/scenario/hero/stage10.json`: 전풍 `hold` → `react`(가만히 서 있기만 했다). 노병 두 기를 `xbows` 그룹으로 떼어 국의와 따로 본다. 문추가 쓰러질 때 노병이 남았으면 `all-out`, 다 쓰러졌으면 `all-out-broken`으로 대사가 갈린다. 전풍의 "제가 아뢰었다는 것만은 기억해 주십시오" 버릇을 지우고 계책을 내면 원소가 물리치는 대사로(사용자가 판본을 고름) — 사용자: 노병이 거의 전멸했는데 "노병을 앞에 두고" 대사가 나와 이상했다
- `assets/scenario/hero/stage13.json`: 우리를 지키는 산적 둘 `react` → `hold`, 우리가 열리면 `assault` — 1턴 적 차례에 백성을 치러 와 시작하자마자 백성이 죽었다

## 2026-11-05 원술과의 전투는 우이 전투, 광릉은 물러난 곳
- 결정: 14장 전투를 「광릉 전투」에서 「우이 전투」(B14)로 바꾼다. 조서 장면에서 유비가 "우이까지 나가 진을 치겠네"라 했고, 정사도 우이·회음에서 원술을 막는 사이 하비가 떨어진다. 설계: 회수 여울 둘·나루, 북쪽 유비 진채, 기령·순정(관우 일기토), 5턴에 하비 쪽 여포·조표(〔고순 퇴각〕 고순) 깃발과 서주병 이탈, 승리 기령 퇴각, 부목표 5턴 안에 기령 격파 → 삼첨도. 하비를 잃고 광릉으로 물러난 뒤 미방의 곡식 실수·첩자·원문사극(15장)으로 이어진다 · 이유: 사용자 "광릉전투였나? 우이전투인가?", 기존 미리보기 장면을 포함해 설계
- `docs/fullstory.md` 14장 S#6·우이 전투·S#7, 15장 S#1~S#3; `cmd/_scene15/story.json` c15-b00 문구, c15-b01 광릉으로 물러남

## 2026-11-05 14장 여포의 의탁 장면 초안, 고순의 갈래
- 결정: 서주 순시 뒤 S#3 서주성 앞에 여포가 패잔병을 끌고 와 몸을 맡기고, S#4 관청에서 미축·장비·관우가 말리지만 유비가 "궁해서 찾아온 사람을 내치면……" 하며 성 안에 들이지 않고 소패를 내어 준다. 여포에게는 "서주는 아직 조조를 두려워하니 소패에서 조조를 견제해 달라"고 한다. 여포는 연주 공격을 "조조로부터 서주를 구하려던 내 계획"으로, 연주를 잃은 것을 "잠시 맡겨 두었다"로 스스로 믿게 비튼다. 유비가 서주를 내주는 연의 대목과 여포가 고순을 탐내는 복선은 넣지 않는다. 고순: 〔퇴각〕이면 중상·가족 몰살 뒤 조표와 함께 하비로 가서 하비가 넘어갈 때 여포의 부하가 되고, 〔생존〕일 때만 끝까지 유비 편 · 이유: 사용자 지시
- `cmd/_scene15/story.json` c15-gate·lg01~lg10, c15-hall·lh01~lh10(c15-g·h는 곡식 장면 노드와 겹쳐 lg·lh로), c15-e00 "얼마 뒤"; `cast.json` 수문장; `gen_scenes.py` c15-gate(S_xuzhou_gate)·c15-hall(S_xuzhou_hall)
- `docs/fullstory.md` 12장 고순 퇴각의 갈래, 14장 S#3~S#5 초안

## 2026-11-05 정세 소문: 평원의 동탁 죽음, 북해의 장안 혼란, 서주 순시
- 결정: 11장 계교 화친 뒤 계교 진영을 걷다 좌상단 뒷문으로 평원에 가고, 평원 거리에서 동탁이 여포에게 죽은 소식을 듣고, 현청의 조운("공손 장군께서 유공을 찾으십니다")을 따라 북평으로 간다. 12장 북해 피난민이 이각·곽사의 장안 공격과 여포의 떠돎을 말한다(안 읽어도 됨). 14장 도겸 장례 뒤 서주성을 돌며 조조의 연주 회복·여포의 동쪽 패주·천자를 모신 조조(사공·거기장군) 소문을 듣는다. 서주 도구점에서 중급 인수를 2000에 판다 · 이유: 사용자 지시. 동탁 죽음(192 봄)은 계교 직후, 장안 혼란·여포 유랑(193)은 북해 무렵이라 연대가 맞음. 조운의 처지는 따로 말하지 않음(사용자). "조조가 쓰는 글은 다 조서" 류의 줄은 이 시점에 조조의 뜻을 모르므로 뺌(사용자)
- `assets/scenario/hero/story11.json`(c11-e11 해설, c11-camp 탐험), `explore11_camp.json`(새: 계교 진영·평원·현청·주점·도구점·대장간), `explore12.json`(피난민#2 소문), `story14.json`(c14-d18 해설, c14-walk), `explore14.json`(새), `assets/scenes/ch14.json`(c14-d18)
- `tools/scene_maps/xuzhou_town.py`(새), `assets/graphics/maps/S_xuzhou_town.json`(새, 24×20, 117개 물체), `index.json` 한 줄
- `assets/data/shops.json` xuzhou 도구점, `assets/data/items.json` insu_mid Price 2000
- `cmd/_scene15/story.json` c15-e00 "관청에 돌아오니, 조정에서 사자가 와 있었다."
- `docs/fullstory.md` 11장 S#2-1, 12장 북해 소문, 14장 S#2

## 2026-11-05 조서 장면: 진등의 시간 끌기를 유비가 거절
- 결정: 사자가 떠난 뒤 관우·미축이 조조의 간계라 말리고, 유비가 "간계라 해도 천자의 조서"라 하자 진등이 "받들기만 하고 군량·군사 채비를 핑계로 달포만 끌면 흐지부지될 것"이라 권한다. 유비는 "천자를 속이는 일"이라 거절하고, 진등이 "지금은 꾀를 쓰셔야 할 때"라 거듭하자 "꾀를 꾀로 받으면 나도 조조와 다를 게 무엇이겠나" 하며, 대신 우이까지만 나가 진을 치고 싸울 만하지 않으면 돌아오겠다고 한다. 진등 "……뜻대로 하십시오." · 이유: 사용자 지시 — 꾀와 속임을 거부하는 유비가 패도를 걷는 조조와 갈라지고, 그 결과 서주를 잃는 첫 패착. 뒤에 형주를 취하라는 말을 거부해 당양에서 백성을 잃는 일의 시초. 진등은 정사에서 전농교위로 군량을 맡았고 뒤에 여포를 꾀로 무너뜨리는 사람이라 이 말에 맞음. 우이는 정사에서 유비가 원술을 막은 곳
- `cmd/_scene15/story.json`: e03c·e06 고침, e06a~e06g 새로; `gen_scenes.py`: 조서 장면에 진등(2,5) 추가, 엎드리는 사람에 넣음, e06a 진등이 나서고 e06g 물러남

## 2026-11-05 14장 첫 장면: 도겸의 임종을 게임에 넣음
- 결정: 미리보기(cmd/_scene15)의 도겸 임종 장면을 14장 S#1로 승낙받아 게임에 넣는다. 장소는 도겸의 집 침소(관청 뒤 살림채), 첫 서술은 13장이 이미 소패 관아에서 끝나므로 "며칠 뒤, 서주에서 사람이 달려왔다"로. 미축·미방은 이 자리에서 "저희 형제도 장군을 모시겠습니다" 하므로 장면 끝에 합류한다 · 이유: 사용자 "자택 맞지? 이걸로 진행해보자". fullstory는 원래 미축·미방이 14장 첫머리에 합류한다고 적어 두었음
- `assets/scenario/hero/story14.json`(새, c14-death·d00~d17), `scenario.json` 14장 추가, `assets/scenes/ch14.json`(새, c14-death), `docs/fullstory.md` 14장 S#1·13장 끝 주석
- `tools/scene_maps/xuzhou_room.py`, `S_xuzhou_room.json`: 맵 이름 "서주 관청 내실" → "도겸의 집 침소"
- `cmd/_scene15`: c15-death 노드·장면 삭제(본편 14장으로 옮김), 미리보기는 본편 14장 뒤 조서 장면부터

## 2026-11-05 도겸 임종을 누운 자세로
- 결정: 임종 장면의 도겸을 침상에 앉힌 모습 대신 도겸 시트의 새 `bed` 자세(남색 이불을 덮고 침상에 누운 모습, 침상째 그림, a91bac3)로 바꾸고, 내실 맵의 침상 물체는 뺀다. 눈 감는 줄(d13)의 action 동작도 뺀다 · 이유: 사용자 "도겸 임종 장면 만든 거 보면서 할 수 있어?" — 다른 세션이 누운 자세를 만듦. 침상이 시트에 들어 있어 맵 침상과 겹치고, action은 선 자세로 바뀜
- `cmd/_scene15/gen_scenes.py`: 도겸 Pose sit → bed, d13 비트 삭제; `tools/scene_maps/xuzhou_room.py`, `S_xuzhou_room.json`: 침상 물체 삭제

## 2026-11-05 도겸의 임종, 조서를 의심하는 대화, 들판 넓힘
- 결정: 14장 첫 장면으로 도겸의 임종을 넣는다. 소패로 돌아오자 도겸이 위독하다는 전갈, 서주 관청 내실에서 도겸이 침상에 일으켜 앉아 서주를 맡기고 진등·미축·미방이 동조, 유비 사양, 도겸이 다시 청하고 관우·장비가 거든 뒤 유비 승낙, 도겸이 웃으며 눈을 감고 모두 고개를 숙이며 조표가 "……". 조서 장면에서는 사자가 떠난 뒤 관우가 "조조가 천자를 모신 뒤로 제가 천자인 양 조서를 내린다, 홀홀단신일 때에도 조서를 거짓으로 꾸민 사람"이라 하고, 미축이 "조조의 간계인데" 하고, 유비가 "그래도 천자의 조서일세" 하며 받는다 · 이유: 사용자 지시. 도겸은 앉은 자세만 있고 누운 자세는 예전에 머리가 안 보여 거절된 터라 침상에 일으켜 앉힘. 관우 대사의 조조가 꾸민 조서는 연의에서 반동탁 때 조조가 돌린 거짓 조서
- `tools/scene_maps/xuzhou_room.py`(새), `assets/graphics/maps/S_xuzhou_room.json`(새, 7×6, 침상은 맵 물체 — 장면 소품은 배우 위에 그려져 도겸을 가림), `index.json` 한 줄
- `tools/scene_maps/long_field.py`, `S_long_field.json`: 맵 그림이 북서·남동으로 6칸에서 16칸까지 뻗게 — 화살을 높이 띄우면 맵 밖이 보였음(사용자 "좌상, 우하로 좀 더 넓혀죠")
- `cmd/_scene15`: story.json c15-death·d00~d15, e03·e03b·e03c·e06; gen_scenes.py c15-death

## 2026-11-05 행군의 끝을 목적지답게
- 결정: 행군 목적지를 활 쏘는 자리(화극에서 150칸, v=159)로 맞춘다(전에는 113칸에서 멈추고 암전에 순간 이동). 길은 거기서 끝나고 흙 공터가 열리며, 길이 열리는 곳에 이정표, 공터 가에 정자·고목·돌무더기를 둔다. 대사를 빨리 넘기면 "나를 따라와 보시오" 뒤 2배 속도로 달려 마저 간다. r12를 "이렇게 대립만 하면 끝이 없지 않소. 그럼 하늘의 뜻에 맡깁시다."로 · 이유: 사용자 "이대로는 끝이 없겠군 하니 꼭 걷는 게 끝이 없겠다고 하는 거 같아", "목적했던 위치에서는 길이 좀 정리되는 느낌, 아 여기가 목적지구나"
- `tools/scene_maps/long_field.py`, `assets/graphics/maps/S_long_field.json`: 길 끝 v=159, 반지름 4.5칸 공터, 이정표·정자·고목·돌무더기, 주변 나무는 공터를 비움
- `cmd/_scene15`: story.json r12, gen_scenes.py 행군 목적지 FAR, 따라잡기 속도 2

## 2026-11-05 말 탄 유비는 대각선만
- `tools/doteditor/heroes/liubei_mounted/grid`, `tools/doteditor/units/liubei_mounted.yaml`, `assets/sprites/liubei_mounted.spr`: E·S·W·N 행(경기병 기본 그림이 남아 있던 칸)을 시계 방향 45° 옆 대각선 그림으로 채움(E←SE, S←SW, W←NW, N←NE), 모든 동작 — 사용자 "수직, 수평을 보면 일반 경기병이 되어버려. 유비는 대각선만 보게". 장면이 정면·측면을 골라도 유비 모습이 나온다

## 2026-11-05 활 쏘기 기본값을 사용자가 맞춘 값으로
- `internal/gui/scene_shot.go` `ShotTune`: c 시작 0.94·끝 0.60, 도착 출렁 0.40·세기 60, 멈춤 10프레임, 조준 3초, 비행 2.5초, 화살 포물선 160, 화극 포물선 40, 멈춰 보기 4초, 화살 화면 위치 (0.10, 0.90), 여포 (0.25, 0.75) — 사용자가 조정판으로 맞춘 값 "이값을 일단 default로"
- `cmd/_scene15/gen_scenes.py`: 장면 데이터의 Shoot도 Time 2.5·Peak 160으로

## 2026-11-05 던진 화극: 낮은 포물선, 나는 시간 조정, 꽂힌 뒤에 놀람
- 결정: 화극 포물선 높이 기본 40, 나는 시간(기본 0.55초)을 조정값으로. 비트는 화극이 꽂힐 때까지 기다리고, 서로 달려 나가던(Free) 관우·장비·기령은 꽂히는 순간 그 자리에 선 뒤에 놀란다 · 이유: 사용자 "화극 포물선 높이 default 40, 화극 속도도 숫자로", "화극이 오기 전부터 놀라는데, 꽂히고 놀라고 말을 멈추게"
- `internal/gui/scene_shot.go`: `ShotTune.ThrowTime`, `halberdThrow()`; `internal/gui/scene.go`: `halberd_throw` 단계가 착지까지 비트를 붙잡고, 착지 때 Free로 걷던 배우를 세움
- `cmd/_scene15`: 조정판 "화극 나는 시간", 플래그 -throwtime, 돌진을 Free 속도 0.6으로

## 2026-11-05 원문사극 손질 2: 늦게 쫓다 급히 따라붙는 카메라, 도착 출렁, 비켜서기
- 결정: 화살 추적의 c를 놓은 직후 0.9에서 도착 무렵 0.6으로 낮춰, 화살이 먼저 튀어 나가고 카메라가 급히 따라붙게 한다. 명중하면 카메라가 속도를 이어받은 스프링(감쇠 0.35)으로 화극을 지나쳤다 돌아와 멈춘다. 화극을 던지는 포물선 높이를 조정값으로(기본 300). 남서쪽 행군은 원래 속도(1배, 100칸). 암전 뒤 쏘기 전에 유비·관우·장비는 북서쪽, 기령·장료는 남동쪽으로 비켜서고 여포 혼자 화살길에 남는다 · 이유: 사용자 "스크롤이 더 동적이었으면" → 제안 1(c를 시간에 따라)·3(도착에서 지나쳤다 돌아옴)을 고름, "방천화극 포물선 높이도 정할 수 있게", "애니메이션을 원래 속도로", "좌우로 벌어지면서 비켜지고, 여포가 떨어져 있게"
- `internal/gui/scene_shot.go`: `ShotTune`에 ChaseEnd·Damping·Stiff·ThrowPeak
- `internal/gui/uidemo_zz_tmptrial.go`: `StartTrial`이 진행 중인 게임을 버리고 다시 시작(Discard) — 조정판의 구간 이동이 "DiscardRequired"로 거절되던 문제
- `cmd/_scene15/tuner.go`: 구간 이동 키를 a·g·s·d·f로(쉼표·마침표 등은 이동이 거절돼 안 먹는 것처럼 보였음), 숨기기 h(`` ` ``는 게임의 명령 입력), 조정판이 쓴 키는 그 프레임에 게임으로 넘기지 않음(f는 게임 재생 속도). 값: c 시작·c 끝·도착 출렁·도착 세기·화극 포물선 높이 추가
- `cmd/_scene15/gen_scenes.py`: 행군 속도 1·거리 100, 쏘기 전 비켜서는 자리(ASIDE)

## 2026-11-05 원문사극 손질: 동시 철수, 두 배 빠른 행군, 따라와 보시오, 활 겨누기와 늦게 쫓는 카메라
- 결정: 물러나는 병사는 모두 동시에 걷는다(시간차로 걸으면 줄이 겹침). 말 타고 가며 이야기할 때 속도 0.25 → 0.5(걷기 애니메이션도 두 배, 행군 60칸). 대사를 빨리 넘겨 아직 가는 중이면 여포가 "나를 따라와 보시오" 하며 끝까지 이끈다. 활은 당긴 채 "어디……" 말풍선으로 1.2초 머물고, 그동안 카메라가 여포를 화면 왼쪽 아래(0.25, 0.75)로 가감속하며 옮긴다. 놓으면 6프레임 카메라가 멈췄다가 S = S·c + A·(1−c)(A: 화살을 화면 왼쪽 아래에 두는 카메라, c 기본 0.8)로 쫓는다 · 이유: 사용자 지시. 제안된 sin(90°·t/T)은 감속만 해서 가속도 있는 (1−cos(180°·t/T))/2로 함
- `internal/scenes/scenes.go`: `IfWalking`(배우가 아직 가는 중일 때만 그 단계), `Shoot.Say`
- `internal/gui/scene_shot.go`: 조준·멈춤·추적 단계, 조정값 `ShotTune`(Aim·Freeze·Chase·Hold·Shooter·Arrow·Flight·Peak)
- `internal/gui/scene.go`: `IfWalking`
- `cmd/_scene15`: 기본 시작을 대치 장면(c15-clash)으로, 조정 플래그 -c -freeze -aim -flight -peak -hold -ax -ay -sx -sy, 창 왼쪽 조정판(`tuner.go`: 게임이 안 쓰는 키로 — [ ] 값 고르기, - = 바꾸기, , . / ; 대치부터·좌하로 이동 시작·활 달라는 줄·활 쏘기로 건너뛰기, ` 숨김. 마우스 버튼은 대화창이 클릭을 가져가 키로 바꿈) — 사용자 "수정 가능한 버튼, 특정 시간대로 이동하는 버튼도"
- `internal/gui/scene.go`: `RestartScene`(같은 장면 안에서 건너뛸 때 장면을 새로 엶), 시험에서 만든 장면처럼 `free`가 비어 있어도 걷기가 멈추지 않게

## 2026-11-04 원문사극을 한 장면으로: 던진 화극, 말 타고 가며 나누는 이야기, 실제 맵 위 화살
- 결정: 들판 대치와 회담을 한 장면(S_long_field)으로 합친다. 유비도 말 타고 서고, 여포가 던진 화극이 포물선으로 날아와 날부터 비스듬히 꽂힌다. 여포는 장료를 뒤 왼쪽에 달고 들어와 양쪽 군사를 물리게 하고, 유비·여포·기령이 말머리를 나란히 남서쪽으로 천천히 가며(관우·장비·장료가 뒤따름) 이야기하다 여포가 멈춘다. "활을 가져오너라" 뒤 암전에 150보 떨어진 곳에 서 있고, 여포가 북동쪽으로 쏜 화살이 실제 맵 위를 1초 날아가 화극을 맞힌다 · 이유: 사용자 지시. 화살이 너무 크고 너무 길다는 지적에 장면 배율 그대로 1초, "타일 500개를 실제로 날아가고 스크롤로 쫓아가게" — 맵은 한 장의 그림이라 500칸은 그림 한도 16384px를 넘어, 연의의 백오십 보에 맞춰 150칸
- `internal/scenes/scenes.go`: 단계 `Free`(대사가 이어져도 계속 걷는 걸음)·`Stop`·`Follow`(카메라가 배우를 따라감)·`Place`(암전 중 자리 옮김), `Shoot`은 Time·Peak만(화극 효과를 겨눔)
- `internal/gui/scene_shot.go`: 가짜 잔디 추적 화면을 지우고 실제 맵 위 비행으로 — 화살 속도에 맞춘 스프링 카메라(떠날 때 밀렸다 따라잡음), 그림자·잔상, 명중 시 번쩍·흔들림, 화극이 넘어가고 화살이 튕겨 돌다 떨어짐, 멈췄다가 암전 뒤 쏜 자리로. 효과 `halberd_throw`(남서쪽 12칸에서 포물선으로 날아와 날 11줄을 땅에 박음, 맞으면 쓰러짐)
- `internal/gui/scene.go`: 위 단계들과 효과의 `hit` 시각, 화살 카메라를 장면 카메라 뒤에 적용
- `tools/scene_maps/long_field.py`(새), `assets/graphics/maps/S_long_field.json`(새, 12×165칸), `index.json` 한 줄
- `cmd/_scene15`: 대본(c15-c01~13 대치·철수, c15-r01~19 말 타고 가며, p11~ 쏜 뒤)과 배치, 기존 회담 장면(S_gongsun_camp)은 뺌

## 2026-11-04 말 탄 유비 시트(liubei_mounted)
- 결정: 장면용으로 말 탄 유비를 만든다. 대기·걷기만, SW·NW를 3D 변환하고 SE·NE는 좌우 반전 · 이유: 사용자 "유비가 말탄 스프라이트 만들어죠. 그냥 타서 좌하/좌상 대기, 걷기, 이정도만"
- `tools/doteditor/tools/mounted_kits/heroes.py`: `make_liubei_mounted` — 평복 유비 키트(금빛 어깨·가죽 띠·흰 속깃)를 경기병 몸에 얹고, 말 위에서는 도포가 몸 대부분을 덮으므로 윗옷·도포·팔을 흰 도포색(IVORY → themeB)으로, 머리는 검은 상투·작은 금관·염소수염(civilian.SMALL_CROWN). 무기 없음
- `tools/doteditor/units/liubei_mounted.yaml`(새), `assets/sprites/liubei_mounted.spr`(새): 색은 liubei_noncombat을 따르되 옷(변환에서 철 태그로 들어감)은 아이보리 #e9dcb8·#c6b48a·#87764f, 머리·수염은 검게 #3c3842·#25232b·#141318 — 사용자 "옷이 너무 하얘. 아이보리틱하게", "수염도 좀더 검게… 흰머리난 할아버지같아". 공격·피격 등 다른 동작과 W·E·N·S는 경기병 기본 시트가 남아 있어 장면 대기·걷기 말고는 쓰지 않는다

## 2026-11-04 여포 방천화극 고침, 맨손 여포 시트
- 결정: 여포 전투 시트의 화극 날을 털색(hair) 태그로 옮겨 은빛으로 칠하고, 화극을 길게(대 1.8, 끝 2.3) 해 양쪽에 월아를 단다. 화극을 땅에 꽂은 장면용으로 무기 없는 기마 시트 `lubu_unarmed`를 만든다 · 이유: 사용자 "여포 전투 조형에서 방천화극이 제대로 안나와", "방천화극 꽂았을떄 … 그냥 무기 없이 나오는걸로". 날이 철 태그로 칠해지는데 여포는 검은 갑옷 때문에 철 색이 거의 검정이라 날이 테두리만 남았고, 짧은 화극 머리는 꿩깃에 가려 SE에서 안 보였다
- `tools/unit3d/units.py`: 기마 `halberd` — 대를 늘리고 창끝을 키우고 월아 둘, 금 테·붉은 술, MOUNT_REACH 2.3
- `tools/doteditor/tools/mounted_kits/heroes.py`: `lubu_steel`(날 색 `#d6e7ec` → 털색 키 7·8·9, 깃털 뿌리 hair2 → horseMane2), `lubu_unarmed` 등록
- `tools/doteditor/tools/grid3d_mounted.py`: 변환 반복문이 동작 번호 `row`를 격자 줄 변수로 덮어써 둘째 프레임부터 모든 기마 변환이 멈추던 버그 고침(11-01 커밋에서 들어옴)
- `tools/doteditor/units/lubu.yaml`·`lubu_unarmed.yaml`(새), `assets/sprites/lubu.spr`·`lubu_unarmed.spr`: 다시 변환, 털색을 은빛(#f2f6f8·#b8c4cc·#7c8894)으로. 옛 격자와 비교해 날 색 1,767픽셀 말고는 같아 손으로 고친 곳은 없었다
- `cmd/_scene15`: 들판 등장과 회담은 `lubu_unarmed`, 쏘기 직전 병사가 활을 건네면 `lubu_bow`로 바뀜

## 2026-11-04 수춘 대전과 낙양 궁궐 대전(13×12)
- 결정: 원술 장면을 막사(S_tent_lux2, 6×5, 셋)에서 수춘 대전으로 옮기고, 5장 동탁·헌제 장면(c05-palace)도 같은 크기의 낙양 궁궐 대전으로 키운다 · 이유: 사용자 "원술내가 너무 초라해… 유비내 서주 관청보다 좀더 크게, 신하가 많아서 양쪽에 백관이 빽빽한 식으로", "수춘 대전으로 하고 낙양도 같이 키워줘"
- `tools/scene_maps/grand_halls.py`(새 파일), `assets/graphics/maps/S_shouchun_hall.json`·`S_luoyang_hall.json`(새 맵), `assets/graphics/index.json`(두 줄): 13×12, 뒤 가운데 단·금빛 병풍, 붉은 깔개 u=6, 양쪽 세 줄 백관 자리와 붉은 기둥. 수춘은 옥좌·누런 깃발·술상·술독·화로(황제 흉내와 사치), 낙양은 휘장·촛대·향로·등롱(술 없음)
- `assets/scenes/ch05.json` c05-palace: 맵 S_luoyang_hall, 대신 4→36(앞줄부터 자주·진홍·청·녹·검정, 옥좌를 향해 읍), 서량병 2→10(벽을 따라, 문, 옥좌 곁), 헌제 (6, 1)·동탁 (7, 1), 마지막 서술에서 카메라가 대신 줄로 내려감. 대사는 그대로
- `cmd/_scene15`: c15-yuanshu를 S_shouchun_hall로, 원술 옥좌에 앉음, 문관 17·무관 17·양홍·기령·호위 4, 문관(남동)·무관(북서)이 깔개를 사이에 두고 마주 봄 — 사용자가 셋 중 2안을 고름
- 수춘 대전에서 회색 돌단 옥좌(`throne_u`)를 빼고 금빛 감실 자리(`dais`)만 둠 — 두 양식이 겹쳐 단이 깔개 오른쪽으로 삐져나옴

## 2026-11-04 유비·관우·장비·간옹의 읍·엎드림 자세
- 결정: 절 자세가 없는 장수는 관리 시트(official_noncombat)의 bow·prostrate 몸을 빌려 그 장수 옷 색으로 칠하고, 머리(수염 포함)만 각자 대기 자세의 것을 옮겨 붙인다 · 이유: 사용자 "절 자세가 없는 경우는 그냥 절자세에서, 그 장수의 고유색만 입히면", 머리는 색만 바꾸면 관리의 관모가 남아 누군지 안 보이므로 따로 붙임
- `tools/doteditor/tools/bow_poses.py`(새 파일): 대기 자세 같은 픽셀끼리 맞대 관리 태그→장수 태그 표를 뽑고(몸통 줄을 4배로 셈, 엎드리면 등이 보이므로), 관리 머리를 자세 프레임에서 찾아 그만큼 옮겨 장수 머리를 얹음
- `tools/doteditor/units/{liubei,guanyu,zhangfei,jianyong}_noncombat.yaml`, `assets/sprites/` 같은 이름 .spr: bow·prostrate 추가(기존 프레임은 그대로)
- `cmd/_scene15`: 조서는 모두 엎드려 받고(유비 "신 유비, 삼가 조서를 받듭니다") 사자가 나간 뒤 일어나 의논, 사자는 상석(4, 1)에 서고 엎드린 사람은 모두 북동쪽(사자 쪽)을 봄, 서 있던 서주병 둘은 뺌, 미방 "다른 고을 상인들도 불러와야겠습니다", 들판에 양군 병사 각 30여 명 — 사용자 지적

## 2026-11-04 원문사극 미리보기(cmd/_scene15)와 화살 추적 연출
- 결정: 14~15장(조서 → 원술 출병 → 광릉 → 미방의 곡식 → 첩자 → 기령 대치 → 원문사극)의 대본 초안과 장면 배치를 `assets/` 밖 `cmd/_scene15/`(story·cast·scenes JSON, `gen_scenes.py`)에 두고 실제 이야기 화면으로 돌려 본다 · 이유: 사용자 "이 씬에 대해 cmd/_scene15/ 에다가 미리 만들어줘봐". 대본은 아직 승낙 전이라 fullstory·storyNN에 넣지 않는다
- `internal/scenes/scenes.go`: 비트 단계 `Shoot`(Time·Cells·Peak·Dir), `Book.Add`로 장면 파일 하나를 더 읽음 — 화살을 쏘면 카메라가 쫓는 연출, 시험 장면 주입
- `internal/gui/scene_shot.go`(새 파일), `internal/gui/scene.go`: `Shoot` — 활을 당기고, 끝없는 잔디 위로 컷, 화살 속도에 맞추는 스프링 카메라(화살이 치고 나가면 밀렸다 따라잡음), 속도만큼 잔디 잔상·속도선, 그림자 대비 포물선, 화극 명중 시 흰 번쩍·흔들림·화극 쓰러짐·화살이 튕겨 돌다 비스듬히 떨어짐, 화극 위 멈춤 뒤 장면으로 페이드. 장면 효과 `halberd`(하늘에서 꽂히는 방천화극, 착지 번쩍·흔들림)·`flash`. 화극은 아스키 도트, 잔디는 타일 녹색 팔레트 — 사용자가 그린 연출(소닉처럼 밀리는 카메라, 잔상, 포물선, 10초 비행, 번쩍 후 정지)
- `internal/gui/uidemo_zz_tmptrial.go`(새 파일): `trial` 데모와 `AddTrialChapter`·`StartTrial` — `_uidemo-vm -ui trial -stage cmd/_scene15`로 시험 장을 헤드리스 캡처

## 2026-11-03 사방격은 원거리 전용 사방격(원)
- 결정: 발석거 풀의 사방격(`cross_strike`)을 사방격(원)으로 바꿔 원거리 물리 공격에만 십자 범위(주변 50%)를 준다. 팔방격(`square_strike`)도 팔방격(원)으로 원거리 3×3. 새 효과 키 `splash_cross_ranged`·`splash_square_ranged`, 태세(`stance_cross`)의 `splash_cross`는 그대로 · 이유: 부관의 학습 특성이 주장에게 건너가므로 발석거 부관이 관우·장비에게 근접 사방격을 줄 수 있었다. 사용자 "사방격(원) 해서 원거리 전용 사방격으로 하자", "팔방격도 팔방격(원)으로". 부관 문서의 "병종 특성은 안 온다"를 고침(병종 풀에서 배운 특성도 학습 특성이라 온다)
- `assets/data/traits.json`, `internal/content/vocab.go`, `internal/core/combat.go`, `docs/logic-traits.md`, `docs/balance-battle.md`

## 2026-11-03 고유 특성 비용 차등
- 결정: 병종 풀·장비 학습 자격에 있는 특성은 500, 장수 고유 풀에만 있는 특성은 700·1000·1200·1500 네 단계 · 이유: 사용자 "병종특성은 500, 개인 고유 특성은 1000정도", "병종에도 있는 특성은 500으로", 차등안에 "그 목록 좋아". 세기는 일기토 시뮬레이터 상승폭으로(필살 +27~40%p → 1500, 의협·돌파 등 +11~23%p → 1000, 조건부·보조 → 700). 700 단계가 있어 유관장이 Lv8쯤 첫 고유 특성을 산다
- `assets/data/traits.json`, `docs/logic-traits.md` 2.3절

## 2026-11-03 황충 고유 특성 넷
- 결정: 황충 `Traits`·`Learn`을 난사·백발백중·난전·답파로 · 이유: 사용자 "난사,백발백중,난전,답파로 가자". 원시(사거리 +2)는 난사 범위를 약 2.5배로 넓혀 빼고 백발백중으로, 난전(산·숲 확정 치명타)은 정군산, 답파는 노장의 굳건함
- 황충 등급 A → S(오호대장, 고유 특성 넷과 맞춤) — 사용자 "황충 S"
- `assets/data/characters_story.json`, `docs/logic-traits.md`, `docs/data-character.md`

## 2026-11-03 전차대는 중기병처럼 돌진·충격, 번궁 학습에서 화계 뺌
- 결정: 전차대 학습 풀 공성·필살·무쌍술 → 공성·돌진·충격. 필살·무쌍술은 관우·장비 고유로만 남는다 · 이유: 사용자 "전차대가 필살,무쌍술이 있는게 이상한거야", "돌진, 충격 정도가 전차대에게 좋을거같아. 중기병처럼 되는거지"
- 번궁 `Learn`에서 화계를 빼 `Traits`(보법·반격강화)와 맞춘다 — 시작 특성 화계 시절의 잔재. 반격술은 무도가 병종 풀 몫
- `assets/data/classes.json`, `assets/data/characters_story.json`, `docs/logic-traits.md`, `docs/balance-battle.md`

## 2026-11-03 계교·서주 적 직급 올림
- 결정: 계교(10판) 문추 commander(Lv19→21), 국의 휘하 쇠뇌병 보정 −12% 제거(Lv14 궁병→Lv17 노병), 원소·전풍은 그대로. 서주(12판) 조인·악진 commander(Lv22→25), 두 증원군 병사 12명 recruit→troop(Lv18→20) · 이유: 사용자 "계교랑 서주, 특히 서주 난이도를 높이고 싶은데", 증원병은 "troop 정도로", 국의를 올렸으니 원소·전풍은 둠
- `assets/scenario/hero/stage10.json`, `assets/scenario/hero/stage12.json`
- 확인: `cmd/_balance -player ai -seeds 20` B10 17→15/20, B12 18→11/20

## 2026-11-02 문관 계열 병종 계획은 책략을 촘촘히, 민중은 승급하지 않음
- 결정: 서생→참모→군사는 Lv1 화계·3 수계·6 지계·10 구휼·15/18/21 확산·30/33/36 강화, 방술사→선술사는 Lv1 구휼·3 화계·6 수계·10 지계·15 독려·18 구휼강화·21 구휼확산·25 의술·30 독려강화·35 장구, 도독은 Lv1 화계·수계·구휼·독려와 30·35에 강화·확산 · 이유: 사용자 "문관은 좀 많이 줘야해. 화계, 수계, 지계, 회복하는거. 레벨좀 빡빡하게라도 책략 많이 줘야해"
- 민중 템플릿 셋(`troop_commoner_*`)에 `Look.Sprites`(경보병만)를 두어 승급하지 않게 한다 — AI 동맹 승급을 켜자 12판 피난민이 Lv20 중보병으로 나왔다
- `assets/data/classes.json`, `assets/data/characters.json`, `docs/logic-traits.md` 4.1·4.1.1절
- 확인: `cmd/_balance -player ai -seeds 20` B02 20/20, B06 20/20, B09 15/20, B10 17/20, B12 18/20

## 2026-11-02 난사는 황충 몫
- 결정: 병종 풀에서 뺀 난사를 황충의 고유 특성 계획 첫째와 고유 학습 풀에 둔다 · 이유: 사용자 "난사는 황충에게 줘"
- `assets/data/characters_story.json`(황충 `Traits`·`Learn`), `docs/logic-traits.md` 5절

## 2026-11-02 반격강화 추가, 번궁의 둘째 고유 특성
- 결정: 새 특성 반격강화(`counter_boost`, 반격 피해 비율 +50%p)를 번궁의 고유 특성 계획 둘째와 고유 학습 풀에 넣는다. 반격술 태세와 함께면 50% + 50% + 50% = 150% · 이유: 사용자 "반격 강화를 주자. 반격 강화는 그냥 반격에 +50%야. 반격술과 같이 하면 +150%. 즉 공격하는것보다 더 쌔게 반격하는거지"
- `assets/data/traits.json`, `assets/data/characters_story.json`(번궁 `Traits`·`Learn`), `internal/content/vocab.go`(`FxCounterBoost`), `internal/core/combat.go`(`counterShare`)
- 시험: `internal/core/counter_boost_test.go`. 문서: `docs/logic-traits.md` 4.1절

## 2026-11-02 시작 특성을 없애고 고유·병종 특성 계획, 동맹 승급, boss +22%
- 결정: 플레이어 장수는 특성 없이 합류해 직접 배운다. 인물의 `Traits`는 NPC로 나올 때의 고유 특성 계획(순서대로 Lv1~15 첫째, 16~30 둘째, 31~45 셋째, 46~60 넷째)이고, 연의 속 위상 등급(S 4·A 3·B 2·C 1·D 0)으로 길이를 정했다. 병종마다 레벨별 병종 특성 계획(`Class.Plan`)을 두어 `Rules.EnemyTraits`를 대신한다. 장수는 둘 다, 일반병은 병종 계획만 따르고, 일반병 특성은 사거리·공격 범위(대각공격·장창·원시·사방격·장풍)와 기병의 초원지형보조만. AI 동맹도 적처럼 레벨대로 승급하고 계획을 따른다. boss 직급 +30% → +22%, 7판 여포 commander → boss(Lv15 → Lv17). 조운 고유 풀 일당백 → 간접공격면역 · 이유: 사용자 "시작 특성을 없애고, 즉 무특성에서 고유특성을 일일이 찍게 하고, 대신 동맹/적들을 위해 권장 특성 트리를 만들까해", "s급은 특성 4개, a급 3개, b급 2개, c급 1개", "1~15레벨일때 첫번째 특성, 16~30일때 2번째 … 고유특성 계획", "일반병 특성은 사거리, 공격범위 같은거 위주만", "동맹도 레벨대로 승급해야해", "boss는 +22% 어때?", 조운은 "노병이 강한 계교 전투에서 활약하게"
- `internal/content/content.go`: `Rules.TraitPlanStep`, `Class.Plan`, `Rules.EnemyTraits` 삭제. `spawn.go`: `PlannedTraits`. `validate.go`: 병종 계획 검사
- `internal/core/engine.go`: `spawn`이 `Temp`(적·AI 동맹·템플릿) 유닛을 승급시키고 `PlannedTraits`를 `TraitsOverride`로 둔다, `innate`(편성 장수는 고유 특성 없음), `grantLevelTraits` 삭제. `formation.go`(`DeputyTraits`)·`api.go`(저장 검사)가 `innate`를 쓴다
- `assets/data/game.json`: `TraitPlanStep` 15, `EnemyTraits` 삭제, boss 0.22. `classes.json`: `Plan`. `characters*.json`: 1~12판 인물의 고유 특성 계획, 조운 `Learn`. `stage02.json`·`stage07.json`: 조조 `Traits`(다재다능이 계획 맨 앞이라 필요 없음) 삭제, 7판 여포 boss
- `cmd/_traitsim`: 아군 쪽 특성은 배운 것으로, 적 쪽은 `Spawn.Traits`로, 병종 계획은 끈다
- 시험: `internal/core/reach_test.go`(`TestNPCsHoldTheirPlansFromALevel`), `core_test.go`(`addSage`), `content/stage_level_test.go`(boss), `gui/editor_test.go`, `internal/testdata/mini/game.json`
- 문서: `docs/logic-traits.md` 2.1·2.2·2.4·4.1·4.1.1·4.2·5절, `docs/stage_lv_balance.md` 직급 표, `docs/balance-traits-sim.md`
- 미정: 번궁의 둘째 고유 특성. 문관 계열 병종 계획은 Lv1 화계(방술사·선술사는 구휼)라 전풍·심배의 수계는 빠졌다. 기존 저장의 플레이어 장수는 시작 특성을 잃는다(배운 특성은 그대로)

## 2026-11-02 선등 → 대기병 전술(근접·원거리 모두)
- 결정: 특성 선등(`first_climb`, 기병을 원거리 공격하면 확정 치명)을 대기병 전술(`anti_cavalry`, 기병을 물리 공격하면 확정 치명)로 바꾼다 · 이유: 사용자 "선등이 무슨뜻이야? 와닿질 않아", 오환 기병을 상대한 공손찬에게 주려는데 기사를 빼면 원거리 공격이 없어 발동하지 않음
- `assets/data/traits.json`, `assets/data/characters_story.json`(국의), `internal/content/vocab.go`(`FxCritMounted` 값 `crit_vs_mounted`), `internal/core/combat.go`(`critForced`에서 원거리 조건 삭제)
- `docs/logic-combat.md` 2.3절, `docs/logic-traits.md` 4.1절

## 2026-11-02 장구직입 삭제
- 결정: 특성 장구직입(대상의 방어 버프를 빼고 피해 계산)을 없앤다 · 이유: 사용자 "장구직입이 뭔지 모르겠는데 지워. 방어 디버프 무시하는거잖아. 안좋아. 이름도 이해 안가." 배우거나 가진 장수도 없었다
- `assets/data/traits.json`: `straight_drive` 삭제. `internal/content/vocab.go`: `FxIgnoreGuardBuff` 삭제(나머지 줄은 gofmt 정렬). `internal/core/combat.go`: 방어 버프를 빼던 계산 삭제
- `docs/logic-combat.md` 2절, `_newfeature.md` 장구직입 행·서황 배정

## 2026-11-02 기병·궁병 계열 학습 풀 재편, 원거리 사거리 2~3 고정, 3단계 이동 +1
- 결정: 경기병 풀을 기마술·공격명중률증가(신규, 명중 +5%p)·초원지형보조(신규, 맨 초원 지형 배율 +0.05)로 바꾸고 기병 초원 기본 배율을 1.1 → 1.05로 내린다. 교란은 적병 풀로. 중기병에서 돌격을 빼고(적토마·전해 몫), 친위대에 대각공격. 궁병 저격 → 공격명중률증가, 궁기병 응징 → 조준, 노기병 난사·간접공격면역 → 화시·연발, 발석거 난사 뺌. 원거리 병종 사거리는 모두 2~3, 원시는 발석거만. 3단계 병종 이동 +1(근위병·연노병·군사·선술사·권성·도독 5, 발석거 2 → 4) · 이유: 사용자 "경기병이 특성을 너무 찍을게 없어. 다 경기병에 안맞고 찍기 아까운거 같아", "초원은 기병의 땅", "응징, 난사는 너무 고급", "사거리를 전부 2~3으로 고정", "3단계에서는 이동 1씩 빠르게"
- `assets/data/traits.json`: `accuracy_up`·`grass_footing` 추가. `assets/data/classes.json`: 풀·`Range`·`Move`. `assets/data/terrain.json`: 기병 초원 1.05
- `internal/content/vocab.go`·`terrain.go`: `FxGrassFactor`, `GroundGrass`. `internal/core/rules.go`: `terrain`이 맨 초원에서 `grass_factor`를 배율에 더함
- `internal/content/class_pools_test.go`·`terrain_test.go`: 새 풀·배율
- `docs/logic-traits.md` 3.1.1·3.3, `docs/balance-battle.md` 1.5·2.1
- 확인: `cmd/_balance -seeds 10`(rush) 전후 B01~B12 승률 차이는 판마다 ±2 이내. content 시험은 다른 세션 임시 파일의 순수성 시험만 실패, core 통과

## 2026-11-02 도달 승리는 행동을 마친 뒤, 적 전멸은 늘 승리
- 결정: 승패 검사도 일기토·전투 이벤트처럼 명령받은 유닛이 이동만 하고 행동을 마치지 않았으면 기다린다. 승리 목표와 상관없이 적군이 모두 쓰러지면 승리 · 이유: 사용자 "목적지로 이동하는 퀘스트의 경우, 이동 후 대기 안눌렀는데도 승리로 감, 이동이 전투목표여도, 적이 전멸하면 알아서 승리로 되었으면 좋겠음" · 영향받는 문서: `logic-battle-event.md`, `logic-combat.md`, `balance-battle.md`
- `internal/core/engine.go`: `midAction`(세 곳의 같은 검사를 하나로), `settle`이 그동안 승패를 보지 않고, 나왔던 적이 다 쓰러지면 `win`. `battle_events.go`·`formation.go`: `midAction` 사용
- `internal/core/objectives_test.go`: `TestReachGoalWaitsForTheMoverToFinishItsAction`, `TestRoutWinsWhateverTheGoal`

## 2026-11-02 서주 전투: 5턴에 악진군 증원
- 결정: 5턴에 악진이 조인과 같은 규모(악진·기병 둘·보병 둘·궁병 둘, 병사는 recruit)로 유비군 배치 띠 바로 동쪽 (17~20, 1~2)에 나타나 서주성(영역 2)으로 `march` · 이유: 사용자 "5턴 즈음에 유비군이 처음 나타난 북동쪽에서 살짝 더 동쪽 … 조인이랑 비슷한 규모로 악진군이 원군 오게 해죠". 13,2는 배치 영역 한가운데라 그 동쪽 길목으로 잡음
- `assets/data/characters_story.json`: 악진 추가(경보병, 철검·가죽갑옷, Lv12, 고유 특성 선봉 — "언제나 선봉에 섰다"). `assets/scenario/hero/stage12.json`: `yuejin` 이벤트. `docs/logic-traits.md` 표, `docs/fullstory.md` 12장 전투
- 확인: `cmd/_balance -player ai -stage B12 -seeds 20` 18/20(전 19/20), 고순 퇴각 4 → 8/20, 간옹 퇴각 14/20. core 시험 통과, content는 다른 세션 임시 파일의 순수성 시험만 실패

## 2026-11-02 서주 전투: 백성은 서주성 안에 들면 빠지고, 조인은 3턴, 우금은 보병
- 결정: 피난민과 고순 곁의 팽성 사람들 모두 `run`(1장 장세평·소쌍처럼)으로 서주성 안(영역 2)에 들면 맵에서 빠진다. 조인 증원 5턴 → 3턴, 우금 궁병 → 경보병(철검·가죽갑옷) · 이유: 사용자 "서주성의 백성들은 서주성에 들어가면 퇴각 성공해서 사라지는걸로 … 고순 주변의 백성들도 서주성으로 도망가게 … 조인은 3턴 … 우금은 보병으로"
- `assets/scenario/hero/stage12.json`: 백성 다섯 `Group` `refugees`·`Policy` `run`·`GoalArea` 2, 영역 1(서문 문간 한 칸) 삭제 — 서주병 문지기가 그 칸에 서 있어 피난민이 닿지 못하고 문 앞에 서 있었다. `caoren` 이벤트 `round>=3`. `assets/data/characters_story.json` 우금
- `docs/fullstory.md` 12장 전투 설명
- 확인: `cmd/_balance -player ai -stage B12 -seeds 20` 19/20(5턴일 때도 19/20, 제갈현은 두 경우 모두 20/20 쓰러짐), 시드 1~5에서 백성 다섯이 3~4턴에 서문(18,20)·북동문(20,18)으로 들어가 빠짐. core 시험 통과, content는 다른 세션 임시 파일의 순수성 시험만 실패

## 2026-11-02 시작 창고·약낭 받기 삭제, 돌아다니기 페이드 인이 한 번만 어두워지게
- 결정: 처음 창고(병법입문 1·군마 2)와 간옹 합류 뒤 약낭 받기(`c04-c7`)를 없앤다. 나중에 따로 받게 한다 · 이유: 사용자 "병법입문,군마,약낭 다 창고에서 제거해줘. 받는 장면 없애죠"
- `assets/scenario/hero/scenario.json`: `Warehouse` 삭제. `story04.json`·`assets/scenes/ch04.json`: `c04-c7` 삭제. `docs/balance-battle.md`: 간옹 시작 장비에서 약낭 뺌. `internal/core/campaign_content_test.go`: 병법입문 확인 뺌
- `internal/gui/scene.go`: `drawScene`이 장면 페이드로 어둡게 칠하지 않고 부르는 쪽(`scenario.go`, `explore.go`, `tour.go`, `uidemo_scenefile.go`)이 한 번만 칠한다 — 돌아다니기·둘러보기는 `drawScene` 안에서 한 번, 끝에서 또 한 번 칠해 밝기가 (1−f)²로 올라 마지막에 팍 나타났다. 사용자: "돌아다니기로 갈때 다시 밝아지는거 안되는거 같아. 팍 하고 나타나"

## 2026-11-02 이야기로 받은 장비는 언제나 창고로, 누가 찰지는 장비의 추천 주인으로
- 결정: `grant`가 장비를 곧바로 입히지 않는다(화계서만 유비가 자동 장착하던 것을 없앰). 대신 장비에 추천 주인 `Owner`를 두고, 게임 AI가 스테이지를 진행할 때(GUI 자동 진행, `_campaign`, `_balance`)와 장면 이동 게임이 출전 전에 그 주인에게 채운다 · 이유: 사용자 "무조건 창고로 하고, 대신 주인 추천 치를 둬서, ai가 스테이지 진행할때는 그렇게 장착하도록" · 영향받는 문서: `data-item.md`, `data-scenario-node.md`, `logic-campaign.md`, `balance-battle.md`
- `internal/content/content.go`·`validate.go`: `Equipment.Owner`(Playable이고 시작 병종이 들 수 있어야 함), `grant`의 `Character`는 로드 오류, `Campaign.Loadout` 삭제(장면 이동 게임도 `Owner`로 채움)
- `internal/core/engine.go`: `once`의 grant 장착 삭제, `OwnerPiece`(창고의 장비를 그 주인에게 채우는 다음 `equip` 명령; 그 칸에 이미 자기 장비를 찬 주인은 건너뜀). `waypoint.go`: Loadout 대신 `OwnerPiece`
- `internal/gui/game.go` `assist`, `cmd/_campaign`: 출전 노드에서 `start` 전에 `OwnerPiece`를 다 적용. `cmd/_balance`: 전투 앞까지 이야기(탐험 대화·부목표 보상 포함)가 주는 장비를 창고에 넣고 채운다
- `assets/data/equipment.json`: 주인 — 화계서·고정도 유비, 청룡언월도·절영 관우, 장팔사모·콩주머니 장비, 백마 조운. 약낭은 주인 없음(간옹이 구휼을 직접 가짐). `assets/scenario/hero/scenario.json`: `Loadout` 삭제. `story02.json`: 화계서 grant의 `Character` 삭제
- `internal/core/campaign_content_test.go`·`waypoint_test.go`: 화계서는 창고에, 장면 이동 게임은 주인 장비를 다 찬다

## 2026-11-01 관우·장비·조운 고유 특성 가르기, 개전·기습·호통, 질타 삭제

- 결정: 같은 기병 계열을 타는 세 장수의 고유 특성이 겹쳐(일당백 셋, 연전 둘) 역할을 가른다. 관우는 성한 적을 크게 벤다(위압·연전·필살·반격술·개전·돌진), 장비는 둘러싸여 버티며 맞은 적을 꺾는다(무쌍술·근성·일당백·호통, 연전·사방격·팔방격 뺌), 조운은 홀로 파고든다(일당백·다재다능·일기당천). 질타는 삭제 — 사용자 결정. 영향받는 문서: `logic-traits.md`, `logic-combat.md`.
- `assets/data/traits.json`: 개전(`opening` 0.5: 대상 병력이 50%를 넘은 만큼의 절반을 피해 배율에 더함, 100%면 +25%), 기습(`charge_accuracy` 3: 이번 차례에 걸은 칸 수 × 물리 명중률 +3%p), 호통(`hit_debuff:attack`) 추가, 옛 기습(산·숲 반드시 치명타, `ambush_crit`)은 이름을 난전으로, 질타(`rebuke_prep`) 삭제. `assets/data/skills.json`: 질타 책략(`rebuke`) 삭제(공격 봉쇄 `disarm`은 봉격이 계속 씀). `assets/data/characters.json`: 세 장수 `Learn`.
- `internal/content/vocab.go`, `internal/core/combat.go`: `FxOpening`(피해 계산)·`FxChargeAccuracy`(물리 명중, `Unit.Steps`). `internal/core/traits_test.go`: 걸은 칸만큼 명중이 오르는지, 성한 적에게 +25%이고 절반 이하에선 보너스가 없는지. `internal/content/class_pools_test.go`: 질타 줄 뺌.
- 이어서: 관우는 반격술·돌진을 빼고 기습(위압·연전·필살·개전·기습), 조운은 돌파를 더한다. 중기병 풀은 돌파를 내주고 돌진·충격을 받아 부관임명·돌격·돌진·충격, 충격의 선행(돌진)은 없앤다 — 사용자 결정: 관우만 개인 특성이 많고 조운이 적다, 셋이 거치는 중기병 풀은 개인 특성과 겹치지 않게. `assets/data/classes.json`·`traits.json`·`characters.json`, `internal/content/class_pools_test.go`.
- `assets/data/traits.json`: 특성 대결 시뮬레이션(`cmd/_traitsim`, 같은 병종 1:1·3:3·5:5, 한쪽만 특성)에서 양생+의협이 남은 병력 차이 +42%p로 가장 셌다(양생만 +18%p, 필살 +28%p). 의협을 잃은 병력의 10%로 낮췄다가, 이어서 옛 의협을 지우고 양생을 의협으로 바꿈 — 사용자 결정.
- `assets/data/characters.json`: 관우 `Learn`에서 연전을 뺀다 — 사용자 결정. Lv30 대결 시뮬레이션에서 필살 +40%p·연전 +35%p로 관우만 두드러졌고, 유관장조가 개인 특성 4개씩이 된다.
- `assets/data/skills.json`, `internal/content/content.go`, `internal/core/rules.go`: 수계 책략의 물가 조건(`Condition: water`, 시전자나 대상이 물에 닿아야 씀)과 `waterNear`를 지운다. 모든 책략은 어느 지형에서든 쓰고, 지형은 속성 피해 보정(`ElementTerrain`)으로만 다르다 — 사용자 결정. 평지 대결 시뮬레이션에서 수계 계통이 한 번도 쓰이지 못했다.
- `assets/data/characters.json`·`characters_story.json`: 플레이어 장수가 고유 특성 하나를 지닌 채 합류한다 — 유비 독려, 관우 개전, 장비 호통, 조운 돌파, 간옹 구휼(약낭 대신), 번궁 화계. 관평의 군마를 빼 아군은 장신구 없이 합류한다 — 사용자 결정. 시작 특성은 그 장수다움이 바로 보이되 시뮬레이션에서 중간 이하 세기인 것(필살·연전 같은 확정형은 배우는 목표로 남김). `assets/data/README.md`, `docs/logic-traits.md`.
- `cmd/_traitsim`: 병사 틀·제외 특성을 코드에 적지 않고 데이터에서 찾는다(승급 줄 첫 병종의 틀 중 스테이지에 가장 많이 나오는 것, 부관·아이템·마을·무기 효과를 가진 특성) — 콘텐츠 이름 금지 검사(`purity_test.go`).
- `assets/data/characters.json`·`characters_story.json`, `assets/scenario/hero/stage02·05·06·07·09·10.json`: 12전투까지의 적 장수에게 고유 특성 하나를 인물 `Traits`로 준다(문관은 책략 계통과 함께, 판 배치의 `Traits`는 지움). 초반 장수와 이숙·조잠·장료·순우경·관해는 특성 없이. 서영은 변수의 복병답게 경보병(난전)으로 — 사용자 결정. 표는 `docs/logic-traits.md` 4.1.
- `assets/data/characters.json`·`characters_story.json`: 동맹 장수에게도 고유 특성 하나 — 황보숭 화계, 하후돈 근성, 하후연 신속, 손견 선봉, 황개 고육, 고순 함진, 공손찬 기사, 한당 조준, 조홍 보급, 전해 돌격, 태사자 백발백중, 공융·손건 강론, 제갈현 구휼 — 사용자 결정. 동맹 AI가 강해지지 않게 조건이 있거나 약한 것 위주.
- `assets/data/traits.json`, `internal/content/vocab.go`, `internal/core/combat.go`: 발묘담정(`unflinching`, `crit_rally`)을 지운다 — 사용자: 이상한 특성. 하후돈 고유로 검토했다가 접었다. `docs/logic-combat.md`·`logic-traits.md`, 루트 `_newfeature.md`·`_newfeature-editor.html`.
- `assets/data/traits.json`, `internal/content/vocab.go`, `internal/core/combat.go`: 소요진(`xiaoyao_ford`, `wounded_haste`)을 지운다 — 사용자 결정. 배우는 곳이 없었고 장료 고유로 줄 것도 접었다. `docs/logic-combat.md`·`logic-traits.md`, 루트 `_newfeature.md`·`_newfeature-editor.html`에서도 뺐다.
- `docs/balance-traits-sim.md`(새 문서), `docs/README.md`: 특성 대결 시뮬레이션의 재는 법·결과·한계를 남긴다 — 사용자: 시뮬레이션 결과를 docs에.
- `cmd/_traitsim`(임시): 같은 병종끼리 평지에서 한쪽에만 특성을 주고 양쪽을 적 AI로 싸워 승률·남은 병력 차이를 잰다. 시드마다 특성 쪽 선공/후공, 거리 2칸/6칸을 섞어 누가 먼저 때리나의 치우침을 지운다.

## 2026-11-01 고유한 색의 말, 장수별 권장 배치

- `internal/content/content.go`, `assets/data/equipment.json`: 장비 `Palette` — 백마(흰 털·흰 갈기)·절영(검은 말)·적토마(붉은 말). `internal/core/rules.go`·`engine.go`·`types.go`: 기마 병종이 그 장신구를 차면 `UnitView.Mount`. `internal/gui/look.go`·`view.go`·`game.go`·`deployment.go`·`duel.go`·`duel_gallery.go`·`editor.go`·`editor_ui.go`: 전투 도트(배치 미리보기·전투·일기토·승급)가 말의 색을 장수 팔레트 위에 덮어 그림 — 사용자: 말 아이템에 고유 색이 있고 타면 장수의 말 색이 바뀌게.
- `internal/content/content.go`·`map_document.go`·`validate.go`, `internal/core/deployment.go`: 스테이지 `Recommend`(장수 → `Allies` 칸) — 기본 배치(배치 화면·자동 진행·강제 출전)가 그 장수를 그 칸에 먼저 세우고 나머지는 칸 순서대로. 사용자: 배치 영역을 넓혀 두 길 중 하나를 고르게 할 때, 권장 배치로 시작하고 AI도 그 상태에서 출발하게.
- `internal/core/deployment_test.go`, `internal/gui/look_test.go`: 권장 칸에 서고 나머지가 칸 순서를 지키는지, 말 색이 그림에 들어가고 `Mount`가 보이는지.
- `docs/data-item.md`, `docs/data-scenario-node.md`, `docs/logic-campaign.md`: 두 필드.

## 2026-11-01 문관·무도가 계열 방어 보정

- `assets/data/classes.json`: 병종 방어 보정(`Bonus` 둘째 값)을 문관 계열 +3(서생·참모·군사 4→7, 방술사 5→8, 선술사 6→9), 무도가 계열 +2(무도가·권사 6→8, 권성 7→9) — 사용자: 문관과 무도가의 방어력이 너무 약하다. 서주 전투 시안의 제갈현(서생 Lv22)이 방어 276으로 적 중보병(공격 550)에게 2~3턴에 쓰러졌다. Lv20·통솔 50 문관은 283→373, 궁병(6)·노병(7)과 비슷한 선.
- `plan/ch11_12/`(시안): 제갈현을 방술사로, 제갈현을 치는 보병 둘을 신병으로. 시안 도구(`cmd/_draft1112sim`, `uidemo_zz_draft1112.go`)는 출전 명단을 `sortie.json`에서 읽는다(소스에 장수 이름을 두지 않으려고).
- 이어서(시안): 제갈현을 치는 보병을 하나로, 유비군 출발을 위쪽 띠 가운데 (9,2) 언저리로(동·서 두 길 중 고르게) — 사용자 결정. 게임 AI 10판: 승 4·패 6, AI가 서쪽 길을 골라 4턴에 북쪽 꼭대기에 나타난 조인 무리와 부딪쳐 유비가 7~9턴에 퇴각하는 판이 많음.
- 이어서(시안): 조인 등장을 북쪽 맵 끝(0,0 언저리)으로, 산줄기를 맵 끝까지 이어 조인이 서쪽 다리로만 가게, 배치 영역을 (8~16, 1~2) 18칸으로 넓히고 칸 순서로 가운데부터 채움 — 사용자 결정(조인은 서쪽 다리로 가는 게 컨셉, AI는 깰 수 있고 사람은 부목표까지). 게임 AI 10판 10승(9~12턴), 고순 10판 생존, 제갈현은 4~7턴 퇴각.

## 2026-11-01 고유 병종 도독, 밀려나는 연출의 감속과 흙먼지

- 결정: 오의 대도독 넷(주유·육손·여몽·노숙)을 위한 승급 없는 고유 병종 `도독`을 둔다. 검·갑옷의 근접 보병이면서 책략을 쓰는 올라운더, 3단계 취급. 손권은 경보병 그대로. 도트는 있는 것만 쓴다 — 사용자 결정. 주유·육손이 보검을 들 근거(삭제된 유장)를 병종이 대신한다.
- `assets/data/classes.json`: `dudu` 추가(보정 12·10·13·10·11·17, MP 30·회복 6, 풀 부관임명·화계·화계강화·화계확산·수계·수계강화·수계확산·구휼·독려, `civil` 태그 없음).
- `assets/data/characters_story.json`: 주유·육손·여몽을 도독으로, 주유·육손은 보검·가죽갑옷으로 되돌림, 전투 도트는 주유·육손 군사 시트, 여몽 근위병 시트. 노숙은 아직 장수 데이터가 없다.
- `../_newfeature.md`(2절 고유 병종), `docs/logic-traits.md`(3.3 표).
- `internal/core/campaign_content_test.go`: 일기토 테스트가 턴을 넘기기 전에 승리 목표가 아닌 구역마다 아군을 하나씩(군주 먼저) 세움(`enterAreas`) — 거록의 안량처럼 아군이 특정 위치에 가야 나오는 상대를 다루려고. `internal/gui/look_test.go`: 경기병 조운 도트를 `zhaoyun_light`로, 인수 갈래 테스트는 관우 대신 병종별 도트가 없는 기병 관평을 출전시켜 검사 — 데이터가 바뀐 뒤 남아 있던 실패.
- `assets/data/characters_story.json`: 관평(경기병, 82/85/63/78/73/81, 플레이어 장수, 병종별 도트 없음 — 경기병 계열 기본 도트) 추가. `docs/data-character.md`: 관평 병종을 경기병으로 — 사용자: 관평은 조형 없는 기병으로 새로 만든다.
- `cmd/_routesim`: 삭제(거록 밸런스용 임시 도구, 판·장수 id를 코드에 박아 순수성 검사에 걸림) — 사용자 결정. `internal/ai/route.go`: 주석의 도구 이름을 뺌.
- `internal/gui/player.go`: 돌파로 밀려난 대상이 0.4초 동안 sin(0~90°)로 처음엔 빠르게 끝엔 천천히 미끄러지고, 시작·40%·멈춤에 흙먼지. `walkState`에 `dur`·`ease`·`marks` — 사용자: 팍 밀렸다가 스르륵 흙먼지 내며 멈추게. `projectile.go`: `dustAt`.

## 2026-11-01 새 특성 체계(_newfeature.md) 반영

- 결정: 특성·병법·책략을 저장소 루트 `_newfeature.md`의 분류안으로 바꾼다. 학습 비용은 모두 500, 장수는 아무 특성도 배우지 않은 채 시작하고(인물 특성도 전부 학습), 적·동맹은 판 배치 `Traits`와 병종 레벨 표(`Rules.EnemyTraits`: 적 보병 계열 10레벨 대각공격, 장창병·전차대 15레벨 장창)로 갖는다. 공격 범위는 공격 방법마다 모양이 있고, 근접·원거리는 거리가 아니라 무기로 정한다. 허실·심모·질타·간파는 능력치를 비교하지 않는다. 버프 기본 20%·3턴. 용인술은 주장 매력 +20(N이 1을 넘는 것은 의도). 백마는 기사로 통일, 용장·신장·투신·응사·유장·찌르기·연속찌르기는 삭제 — 사용자 결정. 영향받는 문서: `logic-traits.md`, `logic-combat.md`, `logic-growth.md`, `data-character.md`.
- `../_newfeature.md`: 위 결정(비용·적 특성·공격 범위·근접 판정·버프 기본값·응징·답파·돌파·공성·용인술 문구, 중기병 돌격·친위대 급소, 장비 학습 특성 유지, 4절 결정 목록)을 반영.
- `assets/data/traits.json`: 144개 특성으로 다시 씀(비용 500, 장비 전용 0). `skills.json`: 찌르기·연속찌르기 삭제, 도발을 십자 사기 저하 책략으로, 압박·질타(`Sure`)·참언·집중·기합·기합확산·패기·휘기·사거리 확장·찔러/사방/팔방 태세 추가, 팔진도를 복합 책략(`mixed`, 3×3 아군 버프·적 디버프)으로, 탈취는 `steal_art` 특성이 연다. `classes.json`: 병종 풀을 2절대로, 장창병·전차대 기본 사거리 1, 병종 고정 특성·적병 고정 탈취·`light` 태그 삭제, 문관 병종에 `civil` 태그(낙봉). `characters*.json`: 모든 `Traits`를 비우고 플레이어 장수 `Learn`을 3절대로, 조조 기본 무기는 철창(판에서 의천검). `equipment.json`: 청룡언월도 → 참격, 적토마는 이동력 +2·ZOC 무시. `game.json`: `BuffTurns` 3, `CounterShare` 1.0(반격술 50%→100%), `EnemyTraits`, `ForageItems`, 산 `Ambush`·성내 `Castle`·마을 `Village`. `scenario/hero/stage02·05·06·07·09·10.json`: 장량·조조·화웅·여포(필살)·이유·심배·봉기·전풍의 특성을 판 배치로.
- `internal/content`: 새 효과 키(`vocab.go`), `Skill.Sure`, `KindMixed`, `+`로 잇는 능력치 효과, `StatusEffects`(태세), `Rules.EnemyTraits`·`ForageItems`, 땅의 `Ambush`·`Castle`과 구조물 `Village`, `Class.Traits` 삭제, 검증.
- `internal/core/rules.go`: 맨해튼 거리 하나 대신 `meleeReach`(4방·대각·장창 큰 십자·마름모)·`rangedBand`(활 고리·기사 2칸)·`weaponReach`, 수호 비용 반감. `combat.go`: 무기 기준 `rangedAttack`, 응징·호위·참격·돌파(밀어내기·막히면 +25%, `knockback` 이벤트)·공성/답파 지형·장구직입·결사·근성·인내·집요·화신·치명 확정(추살·낙봉·선등·자오곡·휘기)·치명타강화·함진·충격·위압/위풍·발묘담정·간파/허실/교변·엄명·역계·연환·보급(주변 8칸 중 병력이 가장 적은 1기)·파진·유계·물심양면·짐독·전가·의협·오라(강론·급행·금쇄·지균)·중가·소요진. `engine.go`: 상태가 주는 효과, `grantLevelTraits`, `turnBuffs`, 걸은 칸 `Steps`, 배치 `Rank`. `formation.go`: 용인술 매력 +20. `api.go`: `ActionCells`·`CanStrikeFrom`·`ShootsAt`, 모양 기준 `Threat`. `types.go`: `RulesVersion` rules-15.
- `internal/gui`: 목표 칸 표시를 `ActionCells`로, 밀려난 대상은 피격 모션 그대로 미끄러짐, 사격 모습은 창이 닿지 않을 때(`ShootsAt`, 밀리기 전 자리로), 팔진 상태 표시 삭제, 새 상태 이름. `uidemo_knockback.go`: 돌파 밀어내기 데모. `internal/ai/ai.go`: 접근 판단을 `CanStrikeFrom`으로. `internal/cli/play.go`: 밀어내기·중가 줄.
- 테스트: `reach_test.go`(공격 범위 모양, 장창의 근접 판정, 적 레벨 특성, 연환) 추가, 사라진 규칙의 테스트를 새 규칙으로 고침, `testdata/mini`의 특성·병법 갱신.
- 밸런스(`_balance -player ai -seeds 3`): B09 거록 2/3 → 1/3, B10 계교 3/3 → 1/3. B10은 적 보병 대각공격을 빼면 3/3으로 돌아온다. 수치 조정은 하지 않았다.

## 2026-11-01 서주 전투 승리 조건과 배치

- `docs/fullstory.md`: 서주 전투 승리를 "유비가 서주성에 들어간다"로, 부목표를 승리까지 제갈현 생존(인수)·고순 생존(13장 고순 합류)으로(육도·고순 가족 조건은 뺌), 조인을 북쪽 꼭대기로 올리고 유비군은 동쪽 끝에서 출발, 산줄기는 조인과 동쪽 사이로 옮김 — 사용자: 조인 기병과 제갈현이 너무 가까웠다.
- `plan/ch11_12/`(시안): map12, `stage12.json`.
- 이어서: 유비군 출발을 (15,2) 언저리로, 강에 닿는 산줄기 끝을 풀밭·구릉 한 칸씩으로 터 강을 따라 서쪽 다리로 빨리 가게, 제갈현을 치는 보병 둘을 강 건너로, 조인은 처음부터 있지 않고 4턴 이벤트로 나타남 — 사용자: 제갈현이 쓰러지기 전에 구하러 가기에 동선이 어렵다.
- 이어서: 사수 물길을 1:1 계단 대신 서쪽은 곧게(맵 끝~서쪽 다리), 가운데는 2~3칸으로 굽이치게, 동쪽 다리 아래에서 동쪽 끝까지 곧게; 물을 나무보다 나중에 깔아 나무가 물길을 끊던 것을 고침; 서주성 북동문까지 길을 이음 — 사용자: 강이 곧은 사선처럼 지그재그로 보였다(반 칸만 물로 칠한 그림 시안은 "게임이 깨진 것 같다"며 되돌림). 바깥 227칸·안쪽 252칸.

## 2026-11-01 12장 서주 전투 구도

- `docs/fullstory.md`: 서주 전투를 사수가 맵을 반으로 가르는 구도로 — ㄱ자 바깥 지역, 동·서 다리, 남쪽의 큰 서주성(성곽), 동쪽 다리 건너 고순(우금이 침, 4턴 안팎에 뚫림), 북서쪽 조인(산줄기로 유비군과 갈림, 서쪽 다리로 서주성), 서쪽 다리 건너 제갈현(보병 둘이 침), 백성은 서주성으로 도망, 우금은 궁병 — 사용자: 이전 안(피난 수레 호위)이 별로였다. 피난 수레는 뺌.
- `plan/ch11_12/`(시안): `gen.py`의 map12, `stage12.json`.

## 2026-11-01 12장 세부: 불탄 마을 대사, 북해성 안, 해자 앞 배치

- `docs/fullstory.md`: 불탄 마을의 조운("싸움이라기엔……. 쓰러진 건 백성들뿐이군요")·노인("조조 놈이 지 아비 원수를 갚는다면서…… 살아 있는 건 다 죽이고 다녔어") 대사, 관우는 "……" 말풍선 한 번(주검을 덮는 연출은 뺌), 주검은 엎드린 백성, 북해성 안 탐험(새 맵 S_beihai), 북평 탐험은 신도성 S_xindu 그대로, 해자 앞 배치(조운 빼고 공융 옆 태사자, 그 뒤 북해병, 유비 뒤 양쪽에 관우·장비) — 사용자 결정.
- `plan/ch11_12/`(시안, 게임 미반영): `beihai.py` → `S_beihai.json`(북해성 안: 공융의 부중, 학당, 성벽 아래 피난민 거처, 가로 거리 상점), 해자 앞 덤불 다섯만 걷은 렌더(`trim.json`), 불탄 마을 주검을 엎드린 백성으로.

## 2026-11-01 엎드린 백성 자세(prone)

- `tools/doteditor/tools/mounted_kits/commoners.py`: 민중 키트의 장면 자세 `prone`(엎드려 죽은 백성) — 완성된 몸을 앞으로 눕히고(얼굴이 땅), 팔은 몸 옆에 늘어뜨리고, 치마 입은 둘은 발이 단 밖으로 나오게. 대각선 방향에서는 몸을 화면 가로 쪽으로 조금 돌려(`PRONE_SKEW`) 시선 방향으로 짧아 보이지 않게, 머리는 시트 자신의 NW(뒤통수) 2D 머리를 옆으로 눕혀 찍음(`prone_heads`), 노인·노파의 지팡이는 몸 옆 땅에. 숨쉬기 없이 한 칸, 피 없음 — 12장 불탄 마을의 백성 주검
- `tools/doteditor/tools/grid3d_mounted.py`: `--anims`에 전투 행이 아닌 자세 이름을 받아 `build(이름, f)`로 그리고 키트가 준 자세 머리(`heads['poses']`)를 찍음, 프레임 수는 시트의 애니메이션에서, 기준 시트 효과는 전투 행에만. `--mirror`: NE·E·SE를 NW·W·SW 격자를 기준점에서 좌우 반전해 씀 — 민중 시트(8방향 전투 형식)에 자세 행을 3D 변환으로 더하고, 비전투 시트처럼 NE·SE가 NW·SW의 거울이 되게
- `tools/doteditor/tools/grid.py`: `poses`가 비전투 시트만이 아니라 시트의 모든 행에 idle 복사본을 더함, `prone`은 계속 유지되는 자세(`LOOPING`) — 8방향 시트에도 자세 칸을 붙이려고
- `tools/doteditor/units/commoner_{man,woman,elder,oldwoman}.yaml`: `prone` 애니메이션(24열, 1프레임, 반복) 8방향 추가, 기존 행·태그 색은 그대로 — 장면에서 `"Pose": "prone"`
- `assets/sprites/commoner_{man,woman,elder,oldwoman}.spr`, `internal/sprite/testdata/units/commoner_*.png`: 위 시트를 다시 빌드한 결과와 비교용 PNG
- `docs/presentation-scene.md`: `Pose` 목록에 `prone`, 민중 시트의 자세

## 2026-11-01 12장 흐름: 북해성 정비, 새 불탄 마을, 제갈현·우금

- `docs/fullstory.md`: 12장을 북해성 문 앞(S#1) → 북해성 안 탐험(정비·출진) → 불탄 마을(S#2) → 서주 전투로. 불탄 마을은 조조가 쳐들어온 것을 이미 아는 일행이 그 참상을 처음 보는 자리로 고침 — 사용자: 구원 요청으로 이미 아는데 장비가 "조맹덕 깃발 아니유?" 하는 건 맞지 않다. 이름 모를 선비를 제갈현으로, 조카(어린 제갈량)는 나오지 않음. 서주 전투 적장은 우금.
- `plan/ch11_12/`(시안, 게임 미반영): 새 장면 맵 `S_xuzhou_ruin`(불탄 집·탄 밭·잔해·주검), S_castle_out 해자 앞 나무를 걷어 낸 렌더.

## 2026-11-01 특성 수정안 HTML 편집기

- `../../_newfeature-editor.html`: 146개 특성·25개 병종·61명 장수의 초안을 포함하는 독립 HTML/JavaScript 편집기 추가. 이름·본문·분류·발동·선행과 병종·장수별 학습 배정을 편집하고 특성의 학습 대상을 역산 — 사용자가 수정안을 직접 작성하면서 양쪽 목록을 일치시키려는 요청.
- `../../_newfeature-editor.html`: 고정 ID로 개명 후에도 참조를 유지하고 본문 이름 치환을 선택적으로 지원. 장수 고유 학습·선택 병종의 상속 풀·학습 경로에 없는 선행을 구분하는 동적 SVG 트리, 복수 선행과 순환 차단 추가 — 장수별 성장 경로를 확인하며 선행을 정리하려는 요청.
- `../../_newfeature-editor.html`: 브라우저 자동 저장, 실행 취소·다시 실행, JSON 저장·불러오기, 현재 수정안을 포함한 HTML 저장, 분류별 Markdown 내보내기 추가 — 서버 설치 없이 수정안을 보관·전달하도록 함. 원본 Markdown·게임 데이터는 직접 변경하지 않음.
- `plan/trait-editor/design.md`: 데이터 연결·화면·검증 기준과 사용법 기록 — 구현 전 설계를 남기고 편집기 사용·검증을 재현할 수 있도록 함.
- `plan/trait-editor/editor.test.cjs`: 원문 일치·이름 변경·양방향 배정·선행 순환·병종 상속·삭제·내보내기·잘못된 가져오기를 검증하는 Node 회귀 검사 9개 추가 — 연결과 수정안 보관의 오류를 방지. DOM 편집 검사와 실제 Chrome 18개 검사 통과, 데스크톱·좁은 화면·장수 트리 캡처 확인.

## 2026-11-01 특성 정리안을 분류별 Markdown 문서로 재구성

- `../../_newfeature.md`: 자동 특기·공격 병법·공격/방해/강화/회복/복합 책략의 7개 절로 146개 항목을 재배치. 자동 특기는 효과 분야별로, 책략은 계통 해금과 직접 사용으로 나누고 장비 특기는 자동 특기에 포함 — 분류까지 정리한 Markdown 문서를 작성해 달라는 사용자 요청.
- `../../_newfeature.md`: 각 항목의 효과·선행·발동·학습 대상, 병종·인물별 학습 목록과 미정·검토 사항을 보존 — 문서 구조를 정리하면서 기존 설계 결정을 바꾸지 않음.

## 2026-11-01 새 특성안의 자동 효과·사용 기술 분류

- `../../_newfeature.md`: 모든 특성에 발동(자동·사용·계통 해금)과 분류(특기·공격 병법·공격/방해/강화/회복/복합 책략)를 표시하고 엔진의 표시 분류와 기술 처리 종류를 구분 — 상시 효과, 직접 쓰는 기술, 계통을 여는 학습 특성이 섞여 있다는 사용자 지적을 반영.
- `../../_newfeature.md`: 용장을 삭제해 필살로 통합하고 전차대·관우·여포에 배정, 투신·회유 삭제, 간파를 소수 인물의 능력치 비교 없는 적 책략 면역으로 변경 — 사용자 결정. 장비의 대체 특성과 마량의 고유 특성은 미정이며, 일갈은 미채택 대체 후보로만 기록.
- `../../_newfeature.md`: 질타·교란·새 도발은 피해 없이 적을 방해하는 사용 책략, 조준·화시는 공격 병법, 금쇄는 자동 특기로 명시 — 대상·효과·발동을 구분해 설계 의도를 읽을 수 있게 함. 허실·심모·질타의 비교 조건은 검토 상태를 유지하며, 게임 데이터·엔진은 변경하지 않음.

## 2026-11-01 새 특성안의 학습 대상·공격 판정 정리

- `../../_newfeature.md`: 병종·인물 표를 학습 가능 목록으로 명시하고, 각 특성에 직접 배정된 병종·인물을 역으로 표시. 미배정 학습처와 엄안·진궁의 미정 특성은 그대로 표시 — 학습 대상을 한눈에 확인하고 남은 배정을 구분하려는 사용자 요청.
- `../../_newfeature.md`: 단두·신장·모주를 목록과 인물 배정에서 삭제하고 독행의 공격력·방어력 보정을 +20%에서 +10%로 변경 — 퇴각 후 반격의 처리 복잡성, 중복·불명확한 효과와 고립 보정의 과한 위력을 줄이려는 사용자 결정.
- `../../_newfeature.md`: 사거리 증가에도 근접 공격 판정을 유지하고, 위압의 동반 타격 피해는 기본 50%에 +30%p를 더한 80%로 명시. 전술적 조건이 핵심인 수치 보정을 허용하며 선행은 새 표를 기준으로 추가 정리 — 거리와 공격 종류를 구분하고 조건 중심 설계의 뜻을 정확히 기록하려는 사용자 설명.
- `../../_newfeature.md`: 무력·지력 비교 특성 6개와 매력 비교 특성 질타를 검토 목록으로 정리하되 효과는 유지 — 비교 조건의 삭제 여부를 결정하기 전에 해당 특성을 확인하려는 사용자 요청. 게임 데이터·엔진은 변경하지 않음.

## 2026-11-01 장면에 세우는 사람

- `docs/story-writing.md`: 장면에는 유비·관우·장비와 그 장면에 필요한 사람만 세운다 — 사용자: 인물이 계속 늘어나는데 장면마다 다 나오면 낭비다. 11장 S#3부터와 12장 장면 안에서 간옹·번궁을 뺐다(조운은 이야기상 필요해 남김).
- `docs/fullstory.md`: 북해 전투 일기토는 조운 대 관해로 확정.

## 2026-11-01 구릉의 지형 배율

- `assets/data/terrain.json`: 구릉(`u`)의 배율을 적병류 1.2, 기병류 0.8, 보병·궁병·문관·기계 1.0으로(기병 비용 2는 그대로) — 사용자 결정. 구릉이 높이만 보이고 싸움에는 차이가 없었다. 산적·황건 같은 적병이 언덕을 끼고 버티고, 기병은 언덕에서 힘을 못 쓰게 한다.
- `docs/data-map.md`: 구릉 배율 설명.

## 2026-11-01 11장 북해 전투 구도

- `docs/fullstory.md`: 북해 전투를 작은 맵(16×15)의 여울 건너기로 — 남쪽 모퉁이 길, 길가의 성 한 칸, 여울, 성벽과 닫힌 성문의 북해성(공융은 안), 태사자는 AI 아군으로 공격, 강 북쪽에 아군이 있을 때 적 차례가 오면 남동쪽 구릉에 황건 다섯, 부목표 태사자 생존 → 인수 — 사용자 결정. 길가의 성으로 뒤를 지키게 하려는 구도다. 증원은 출전 칸에서 너무 가까운 남동쪽 대신 남서쪽 구릉(6,14 언저리)에서, 길가의 성은 그 증원이 여울로 오는 길목(10,11)에 둠.

## 2026-11-01 직함·호칭 원칙, 11장 북평·손건, 승급·부관 안내 대사

- `../AGENTS.md`: 이야기 쓰기 항목에 직함·호칭 원칙 — 그 해의 직함(194년 도겸은 서주목), 자사·목은 "사군", 부하는 남 앞에서 주군을 자로 부르지 않음, 자는 대등한 만남이나 앞으로 자로 부를 사이에서 밝힘 — 사용자가 손건의 "도공조" 초안을 짚고 원칙으로 적으라 했다.
- `docs/fullstory.md`: 11장 S#2 뒤 공손찬이 막아서 준 것이 고맙다며 유비에게 중급 인수를 줌, 해설로 화친과 북평 귀환, S#3 북평 부중에서 손건이 서주목 도겸 공의 막료로 구원을 청하고 길잡이로 동행(합류는 13장 그대로), 북평 탐험(궁병·무도가 승급, 부관 임명 안내), S#4 길 위에서 태사자를 만남(전투 흔적 없는 들판), 북해 전투 출전 여섯 — 사용자 결정. 승급과 부관 임명을 쓸 시기라 인수를 주고 NPC가 알려 준다.
- `assets/scenario/hero/explore10.json`: 공손찬 진영에 보병 군관(경보병→중보병·장창병)과 백마의종 기병(경기병→중기병·궁기병) — 같은 이유. 백마의종은 말 위에서 쏘는 기병이었다. 두 사람 모두 끝에 고유 조형 장수의 승급은 정해져 있다는 줄(유비는 중보병, 관우·장비·조운은 중기병)을 붙임 — 사용자 지적: 갈래를 고르는 건 일반 장수뿐이다.
- `assets/scenario/hero/explore09.json`: 신도성 번궁의 첫 대사로 몸이 날래 피하고 되받아친다는 말 — 무도가(반격술)인 번궁의 싸움법을 합류 직후에 알린다.

## 2026-11-01 11장 진진 장면을 공손찬의 막사로, 진진의 뒷이야기

- `docs/fullstory.md`: 11장 S#2를 공손찬의 막사(S_tent_mid)로 옮기고 흐름을 고침 — 유비가 공손찬을 막아선 채 관우를 보며 말없는 말풍선, 관우가 사자의 쉴 곳으로 안내한다며 진진을 데리고 나감, 공손찬이 자리에 앉아 원소의 양쪽 조롱을 욕하다 머리가 식어 화친·병력 정비를 정하고 유비가 받음. 진진 인물 설명과 18장에 유비↔관우 편지의 사자, 원소의 흉계 밀고, 탈출 뒤 합류를 적음 — 사용자 결정. 진진을 일부러 살려 두는 것은 18장에서 쓰고 합류시키기 위해서다(연의에서도 진진이 유비의 편지를 관우에게 전하고, 정사에서 촉의 신하가 된다).

## 2026-11-01 일기토 합 늘리기

- `assets/scenario/hero/stage01.json`, `stage02.json`, `stage05.json`, `stage07.json`, `stage08.json`, `stage09.json`, `stage10.json`: 일기토의 공방(합)을 늘림 — 등무·정원지·파재 4→12합, 화웅 13→20, 변수 장비vs여포 10→20, 순우경 3→12, 안량 4→20, 문추 3→20(호로관 삼형제전 22~28합보다 길지 않게). 대사는 그대로 두고 막기·밀림·피하기·받아치기를 끼움. 호로관 삼형제전과 목순·방열은 그대로 — 사용자가 일기토가 전반적으로 너무 짧다고 했다. 밀림이 쌓여 장수가 병사 대열까지 가지 않게 한쪽으로만 밀리지 않도록 섞음.
- `stage01.json`: 등무의 "네놈의 사모쯤이야"를 "네놈의 창쯤이야"로 — 장비는 2장 대장간에서 장팔사모를 받는다.
- `docs/presentation-duel.md`: 탁현 두 일기토 설명과 합 수 원칙.

## 2026-10-31 물 있는 장면 맵의 바닥을 한 번만 굽기

- `internal/gui/field_scene.go`, `field.go`, `editor.go`: 형식 2 장면 맵의 바닥을 물 프레임마다 맵 크기로 8장 굽던 것을 한 장만 굽고, 물이 닿는 128px 조각만 8프레임어치 따로 구워 프레임이 바뀔 때 바닥에 복사(`makeWaterChunks`·`playWater`) — 10장 공손찬 진영(강)이 바닥만 텍스처 112MB, 진입 때 그리기 20만 번이라 모바일에서 대화 장면이 크게 느렸다. 이제 진영은 조각 22개(약 11MB 추가), 진입 첫 프레임 257ms→151ms(데스크톱). 8장 평원도 같다.
- `internal/gui/water_chunks_render_test.go`: 조각을 깐 바닥이 그 프레임으로 통째 구운 바닥과 픽셀 단위로 같은지 확인(`SRPG_RENDER_TEST=1`).

## 2026-10-30 구릉과 산: 단양·거록의 절벽을 산으로, 둥근 구릉 추가

- `assets/data/game.json`, `terrain.json`: 땅 `u` 구릉(기병 비용 2, 나머지 1, 배율 1)과 `n` 산(모두 진입 불가) — 사용자가 평평한 대지 대신 "둥근 구릉 하나에 지금 산들(이동 불능)"을 골랐다.
- `internal/gui/field.go`, `field_goals.go`: `Lift`가 구릉에서 +7, 표시는 새 `markLift`로 땅 높이 — 물처럼 높이는 그림과 유닛에만 두고 칸 선택·클릭은 평평한 격자 그대로 두려고(평평한 대지에 땅 높이 표시는 둑과 격자가 비껴 보여 거절).
- `internal/gui/field_native.go`: 구릉은 이웃 연결 16가지 둔덕(`bt_knoll_<mask>`)을 바닥층에, 산은 바위산(`wm_mtn_rock_*`, 사방이 산이면 가끔 `wm_mtn_big_*`)을 서 있는 물체로 — 숲·마을과 같은 1배 도트.
- `tools/worldmap/gen_terrain.py` → `assets/graphics/map/terrain.png`·`terrain.json`, `assets/graphics/index.json` `terrain`, `internal/gui/assets.go`: 지형 조각 시트를 소품으로 읽음 — extra 시트(다른 작업이 재생성하는 파일)와 분리해 따로 굽는다.
- `tools/mapgen/layouts/hero/map03.txt`, `map09.txt` → `maps/map03.json`, `map09.json`: 절벽(`h`)을 모두 산으로, 단양은 고갯길 동쪽 출구·북쪽 들판, 거록은 서쪽 접근로·북동쪽에 구릉.
- `internal/gui/hud.go`, `internal/cli/ascii.go`, `tools/mapgen/stage_ascii.py`, `mapgen.py`: 미니맵 색, 글자 지도(` n ` 구릉, `MMM` 산).
- `internal/gui/uidemo_hills.go`: 구릉 위 아군과 이동 범위를 보이는 데모(`-ui hills -stage B03 -node 7,9`).

## 2026-10-30 고유 조형 장수의 승급 갈래와 병종별 도트

- 결정: 병종마다 전용 도트(`Look.Sprites`)가 있는 장수는 도트가 있는 병종으로만 승급한다. 유비는 경보병→중보병→근위병, 관우·장비·조운·원소는 경기병→중기병→친위대, 여포·조조는 한 도트로 세 병종(여포는 궁기병도). `Look.Sprite`만 있는 원술·손견은 승급하면 병종 공용 도트에 색만 바뀐다 · 이유: 고유 조형 장수가 아무 갈래로나 승급하면 승급해도 모습이 안 바뀌거나 갈래마다 시트가 필요해서, 사용자가 근위·친위 계열로 묶었다 · 영향받는 문서: `logic-growth.md`, `presentation-scene.md`.
- `internal/content/spawn.go`: `Data.Promotes(캐릭터, 병종)` — `Look.Sprites`가 있으면 그 병종만 남긴 승급 목록. `promotes_test.go`로 확인.
- `internal/core/formation.go`, `api.go`, `engine.go`: 인수 사용·인수 갈래 명령·적 자동 승급(`promotedAt`)이 `Data.Promotes`를 따름 — 아군과 적 모두 같은 갈래를 탄다.
- `internal/content/content.go`, `internal/gui/look.go`: `Look.Sprite`는 캐릭터 자신의 병종에서만 쓰고, 승급한 병종은 `Look.Sprites` 아니면 병종 도트 — 원술·손견이 승급하면 공용 도트가 되게.
- `internal/gui/look_test.go`: 조운 경기병은 `zhaoyun_light`, 중기병은 `zhaoyun`, 유비 근위병, 손견 승급 후 병종 도트 검사.
- `assets/data/characters.json`: 유비·관우·장비·조운·원소·여포·조조의 `Look.Sprites`; `characters_story.json`: 약탈 수레 `Sprites`(경보병) — 레벨로 자동 승급해 수레 모습을 잃지 않게.
- `tools/doteditor/units/`, `assets/sprites/`, `internal/sprite/testdata/units/`: `liubei_heavy_infantry`·`liubei_guards`(3D 변환, 경보병의 아이보리 도포, 머리는 유비 시트), `guanyu_`·`zhangfei_heavy_cavalry`·`_royal_guard`(경기병 시트에 병종 갑옷 픽셀을 덮음), `zhaoyun_light`·`zhaoyun_royal`·`yuanshao_light`·`yuanshao_heavy`(3D 변환) — 사용자가 3D로 새로 그린 관우·장비(녹포·다른 무기)를 거절하고 경기병 시절 모습에 갑옷만 덮기를 골랐다.
- `tools/doteditor/tools/armour_over.py`: 장수 경기병 시트 + (병종 시트 − light_cavalry) 갑옷 픽셀, 투구 영역은 장수 것 유지 — 관우·장비의 머리·무기를 그대로 두려고.
- `tools/doteditor/tools/mounted_kits/heavy_cavalry.py`: 중기병 말 엉덩이의 진영색 마의·밝은 테두리를 철판으로 바꿈(진영색은 가슴 술만), `heavy_cavalry`·`lubu`·`lubu_bow`·`yuanshao_heavy` 다시 변환(중기병 피격 E 2의 손질 한 점은 되살림), 관우·장비 중기병 다시 덮음 — 사용자가 "철색이 맞을 거 같다, 모든 중기병 다"라고 했다.
- `tools/doteditor/tools/grid3d.py`: `--hero liubei`(`HERO_CLOTHES` 아이보리 도포, `HERO_KITS` 쌍검 중보병), 머리 상자는 장수 시트에서 heavy_infantry 기준 위치로 가져오고 옛 칼은 뺌, `short_armour` — 장수를 병종 키트에 입히려고. `mounted_kits/heavy_cavalry.py`는 같은 `short_armour`를 씀(결과 동일). `mounted_kits/heroes.py`: 조운 경기병·친위대, 원소 경기병·중기병 등록.

## 2026-10-30 삼국지 9 타일 지도 참고 자료 수집

- `../../koei9/PLAN.md`: 수집 범위·검증 방식과 결과 기록 — 사용자 요청인 타일 지도 제작용 자료 보관의 범위를 명확히 한다.
- `../../koei9/README.md`: 파일 안내·출처·확보 범위와 원본 압축파일 다운로드 실패 기록 — 오프라인 자료를 찾아 쓰고 미확보 데이터를 구분하게 한다.
- `../../koei9/map-data.md`: 200×200 논리 격자·Square 인덱스·속성에 관한 모딩 연구 요약 — 타일 좌표와 통행 판정을 설계할 근거를 제공한다.
- `../../koei9/tile-guide.md`: 레이어·타일 분류·작업 순서 제안 — 지도 이미지를 직접 타일로 옮길 때 참고하게 한다.
- `../../koei9/cities.csv`, `../../koei9/cities.json`: 도시 45곳·이민족 거점 5곳과 주변 지역명 136개, 도시·주의 한국어 독음 정리. 미확인 좌표는 공란/null — 원작 좌표를 지어내지 않고 배치 체크리스트를 제공한다.
- `../../koei9/images/official-map.jpg`: 공식 전체 지도(3200×1650) 저장 — 전토의 지형과 거점 배치를 참고한다.
- `../../koei9/images/fan-01.jpg`, `../../koei9/images/fan-02.jpg`: 팬 게시글의 부분 확대 예시와 전체 지도 미리보기 저장 — 시설 표현과 전체 구도를 대조한다.
- `../../koei9/sources.json`: 원출처·이미지 크기·SHA-256·다운로드 상태 기록 — 자료를 추적하고 원본 압축파일 미확보를 명시한다.

## 2026-10-30 전투 밸런스 정리본

- `docs/balance-battle.md`: 전투 규칙 요약, 병종표·같은 장수 비교표, 특성 전체(얻는 곳 포함), 병법·책략 전체, 장비·소모품, 아군 여섯과 1~10판 적·동맹 인물(계산 레벨), 판별 짜임과 대결 수치(관우·유비 기준 레벨, 데미지 80%), 측정 결과와 쟁점을 한 문서에 모음 — 사용자 "전투 벨런스에 대한 정리용 문서로 … 총 망라한 md파일 하나". 분류 문서의 사본이므로 기준은 데이터와 logic 문서로 두고, 데이터를 크게 고치면 다시 뽑는다
- `docs/README.md`: 색인에 추가

## 2026-10-30 계교 진영: 일행은 북서쪽 뒷문으로, 강은 더 멀리, 계교 다리를 도트로, 공손찬의 명에 "자룡과 함께"

- 결정: 공손찬 진영(S_gongsun_camp)에 뒷문(−u 울타리)을 내고 유비 일행이 거록 쪽 길에서 북서쪽으로 걸어 들어온다. 계수는 앞문 밖 u 44~49(울타리에서 13칸)로 물리고, 앞문 길이 그대로 계교 다리로 이어진다. 강둑에 녹각(`antler_barrier_v`, 2칸마다, footprint 1×2)을 맵 끝까지 둘러 탐험에서 다리에 못 가게 하고, 녹각 앞에 백마병 둘이 "다리 건너편 둑은 원소군입니다"라고 막는다 · 이유: 사용자 "강을 더 동남쪽으로 밀어. 강이랑 너무 가까워", "유관장이 북서에서 나타나는게 맞을거같아", "가까이는 못가게 해야겠지. 적이 다리 건너편에 있는데"(전에는 일행이 강 바로 옆 칸에서 나타나 강에서 나오는 것처럼 보였다)
- 결정: 부상병은 뒷문 안쪽 거적 다섯 장 위에 앉는다(`sitground`), 거적과 약탕기·물통도 뒷문 곁으로 · 이유: 사용자 "부상병들이 왜 서있어? 앉아있는건 없나?"
- 결정: 형식 2 장면 맵에는 다리가 없어 `scene_bridge_u`(8×4 작은 칸, 돌 축대 위 판자 다리, 말뚝 줄과 멍에, 양쪽 난간)를 `gen_pixel_kit.py`로 그렸다. 물은 평평하게 두고 다리 밑 칸은 `b`(물로 그리고 장식이 피함), 다리는 그림 하나에 footprint `[-3.5, -1.5, 8, 4]` · 이유: 사용자 "다리는 그래픽상 없어? 없으면 아이소메트릭 픽셀 스킬로 만들어봐"
- 결정: 출진 명을 "현덕, 자룡과 함께 다리 앞을 맡아 다오." / "자룡은 원본초 밑에 있었으니 저쪽 군사가 어떻게 움직이는지 안다. 나는 남은 백마를 다 모아 뒤를 받치마." / 유비 "형님, 맡겨 주십시오. ……자룡, 잘 부탁하오."로. 따로 붙이던 "자룡, 내일은 현덕 곁에서 싸워라"는 뺌 · 이유: 사용자 "자룡과 함께 뭐뭐해라, 이런식으로 자연스럽게 조운을 합류" → 안을 보고 "대사는 좋아"
- `tools/scene_maps/gongsun_camp.py`(뒷문, 강·다리·녹각, 막사 줄을 u 11~26으로, 무기 시렁을 앞문 곁으로), `assets/graphics/maps/S_gongsun_camp.json`, `assets/graphics/scene.json` footprints, `../assets_candidate/tools/gen_pixel_kit.py` `scene_bridge`, `../assets_candidate/tiles/scene_bridge_u.png`·`antler_barrier_v.png`(녹각 좌우 반전)·`tiles.json`, `map/extra.png`·`index.json`
- `assets/scenes/ch10.json`(입장·자리·방향), `ch11.json`(강가 대화 자리를 녹각 앞 (19,9)·(19,10)으로), `assets/scenario/hero/story10.json`, `explore10.json`(부상병 앉힘, 앞문 백마병을 깃발 칸에서 문 안으로, 녹각 앞 백마병 둘), `docs/fullstory.md`
- 결정: 11장 강가에서 조운이 유비가 다친 군사부터 물렸다고 짚고 유비가 "내가 맨 앞에 서면…"으로 답하고 조운이 "공의 군사들이 왜 공을 따르는지" 깨닫는 세 줄(c11-08~10)을 뺀다. 조운은 "현덕 공, 공손 장군께서 당분간 공의 곁에 있으라 하셨습니다…"로 바로 들어간다(녹각 앞으로 걸어가는 연출은 이 줄로 옮김) · 이유: 사용자 "조운이 또 유비가 병사들 돌보고 어쩌고는 빼죠. 너무 유비 띄우기야"
- `internal/gui/uidemo_scenemap.go`: `-ui scenemap`이 `-node u,v`로 그 게임 칸을 비춘다(맵 가장자리 확인용)
- 확인: `_walkmap`으로 녹각 줄이 u 41에서 끊김 없이 막는 것, `-ui scenenode`로 10장 입장~조운 합류와 11장 강가 밤 장면

## 2026-10-30 거록은 원소군이 2턴부터 달려들고, 고람·심배·봉기가 함께 나오며, 일기토는 장비 대 안량, 신도성의 적장은 순우경

- 결정: B09 안량 무리(안량·기병 셋)는 처음부터 `assault`, 이벤트 `all-out`(2턴)에 장합이 "창병은 길목을 지켜라. 나머지는 들이쳐라!" 하고 고람·심배·숲길 군사가 `assault`, `zhanghe-out`(4턴)에 장합·봉기·병사 둘이 진채 앞(18~19,6~8)에서 `hold`를 풀고 `assault`. 길목 창병·궁병만 `react`로 길목에 남는다. 일반병은 모두 신병에서 병졸(`troop`, L)로. 옛 이벤트 `pass-open`·`pass-fill`은 지움 · 이유: 사용자 "거록 전투가 너무 쉬운데다가 적들이 가만히 있어서 이상해", "창병은 원래 최소 레벨 15여야", "신병을 전부 병졸로", "원소군이 그냥 한 2턴부터 달려들도록", "장합이 너무 빨리 죽네. 장합을 후방에 병사 둘과 함께 두고, 4턴부터". 이전에는 15명 중 8명(창병·궁병·장합·뒤의 보병)이 끝까지 제자리였다. 창병까지 달려들게 하면 AI 플레이어가 1/10(유비가 거의 매번 퇴각)이라 창병은 길목에 남긴다. 장합이 2턴에 함께 나오면 4턴에 쓰러져 판이 끝났다(영상). 장합 곁에 병사 둘을 더하고 숲길 보병 하나·심배 곁 보병 하나를 빼 적은 16명
- 결정: 영걸전 거록의 전투처럼 고람·심배·봉기도 나온다. 배치는 앞에서부터 창병 → 궁병 고람(14,7) → 심배(16,8)·보병 → 장합(18,7)·봉기(19,7)·병사 둘, 숲길 군사 둘. 심배·봉기는 문관(서생)으로 심배 수계, 봉기 화계·계략. 고람은 궁병(단궁) · 이유: 사용자 "심배, 봉기도 출연시켜죠. 문관으로. 그리고 고람도 출전시켜주고", "장합과 봉기는 병력의 비교적 후위쪽에 같이", "고람은 궁수로". 심배에 구휼을 주면 길목을 계속 회복시켜 판이 끝나지 않았다
- 결정: 일기토를 관우 대 안량·장비 대 장합에서 장비 대 안량(안량 퇴각) 하나로. 부목표·계교의 안량 대사·10장 해설도 장비로 · 이유: 사용자 "장비랑 장합 일기토는 없애주고, 장비랑 안량 일기토로 바꿔. 관우대 안량 일기토 없애고". 영걸전 거록도 장비 대 안량
- 결정: B08 신도성의 적장을 고람에서 순우경으로(대장 직급·일기토·대사 그대로, 대사에 술기운). 고람은 거록으로 · 이유: 사용자 "신도성은 순우경으로 바꿔죠". 영걸전 신도의 적장이 순우경
- `assets/scenario/hero/stage03·04·08·09.json`(`Armies`): 진영 이름을 군주 이름 + 군으로 — 황건 잔당 → 황건군, 도겸·고순 → 도겸군, 장순과 오환 기병 → 장순군, 원소 별동대·안량·장합 → 원소군, 번궁과 신도 수비대 → 공손찬군(진영색도 한 황실 `han` → 공손찬 `gongsun` 흰색) — 사용자 "뭐뭐&뭐뭐 이런식으로 하지 말고 간단히", "공손찬군은 흰색"
- `cmd/_uidemo-vm`: `-still 초`, 화면이 그만큼 그대로면 녹화를 멈춘다 — 사용자 "동영상 녹화가 무의미하게 긴데, 전투 끝나면, 또는 정지 화면이 지속되면 레코딩 멈추게"
- `assets/data/characters.json`: 심배 서생·부채·평복·수계, 고람 궁병·단궁, 새 인물 `fengji` 봉기(서생, 69/38/83/64/53/57, 화계·계략). `assets/data/mapeditor.json`: 봉기 진영 `yuan`. `assets/graphics/portraits/fengji.png`, `tools/illustrations/portraits/fengji.png`·`sheets/fengji-single.png`: 수묵 담채 초상(프롬프트는 `sheets/prompts.md`)
- `assets/scenario/hero/stage09.json`: 위 정책·직급·장수·이벤트·일기토·부목표. `stage10.json`·`story10.json`: 안량을 꺾은 이가 장비. `stage08.json`: `gaolan` → `chunyuqiong`, 일기토 ID `xindu-guanyu-chunyuqiong`. `explore09.json`, `tools/mapgen/layouts/hero/map08.txt`: 고람 → 순우경
- 측정(ai, 10시드): B09(`-roster jianyong,fangong`) 이전 10/10(10.3라운드, 장수 퇴각 장비×2) → 8/10(10.0라운드, 퇴각 번궁×3 관우×2 간옹×2 유비×2 장비×2). B08(`-roster jianyong`) 10/10(6.8라운드). B10(`-roster jianyong,fangong,zhaoyun`) 5/10

## 2026-10-29 모든 화면의 위쪽 두 모서리에 같은 판: 왼쪽은 장소·장·돈과 배속·확대·자동 넘김·장면 넘기기·전투 목표, 오른쪽은 부대·메뉴, 부대 창에 소지품 탭

- 결정: 화면마다 제각각이던 왼쪽 위(전투 `×1`·`전투 목표` 92×60·140×60, 장면 `자동 넘김 꺼짐/켜짐`·`장면 넘기기` 150×44, 탐험 지역 이름·돈 글자와 대화 중 (24,84)의 자동 넘김)와 오른쪽 위(`메뉴` 96×29, 탐험 `부대`)를 접을 수 있는 판 두 개로 통일. 칸은 늘 같은 순서·자리, 화면에 없는 칸은 빈칸. 켜고 끄는 것은 `목표 안내`와 같은 토글 · 이유: 사용자 "좌상단에 보이는 버튼들이 제각각이야", "자동넘김 꺼짐 같은걸 토글로", "그 화면에 해당 안하는건 비워두는 식으로", "좌상단의 버튼들, 돈 이런것들도 다 확장/축소", "좌상단에 화면 확대 배율도", "우상단의 부대, 매뉴도 마찬가지로", "부대쪽에는 아이템 목록도" — 시안 https://claude.ai/artifact/8ZXyLF1BuWS1J8FsjJ6Txu · 영향받는 문서: presentation-ui.md("모서리 판"), presentation-explore.md, presentation-scene.md
- `internal/gui/hud_corner.go`(새 파일): `leftPanel`(폭 540, 좁으면 칸을 여러 줄로)·`rightPanel`·`cornerButtons`·`foldButton`, 칸 `speedSlot`·`zoomSlot`·`autoSlot`·`skipSlot`·`goalSlot`, 화면별 `storyPanels`·`battleLeftPanel` — 칸 정의를 한곳에 모아 화면마다 자리가 같게
- `internal/gui/skin.go`: `btn`의 몸통을 `btnFace`로 떼고 `centeredBtn`·`toggleBtn`·`emptySlot` 추가. `windows.go`: `objectiveButtons`가 `toggleBtn`·`centeredBtn`을 씀 — 토글 모양을 하나로
- `internal/gui/scenario.go`: `autoButton`·`skipButton` 삭제(`skipGuard`는 hud_corner.go로). `explore.go`: 지역 이름·돈 글자와 `부대`·자동 넘김 버튼 삭제. `game.go`: `speedButton` 삭제, 이야기 화면은 `storyPanels`, 전투는 `battleLeftPanel`, 탐험에서 판 위 클릭은 걷기로 넘기지 않음, `leftFolded`·`party` 필드 — 옛 버튼들을 판으로 대체
- `internal/gui/hud_panel.go`: 머리줄 34px·위 10px로 진행판과 맞추고 접기 버튼을 오른쪽 끝으로, 머리줄 아래 `부대`(병력일람)·`메뉴` 줄, 접으면 머리줄만(전에는 탭 줄도 남음), `기타` 탭에서 `전투 목표`·`메뉴` 뺌, `menuButtonRect` 삭제. `battle_log.go`·`battle_log_test.go`: 기록 높이 한도에서 버튼 줄을 뺌 — 전투에서도 같은 자리에 부대·메뉴
- `internal/gui/deployment.go`: 40px 제목 띠와 `메뉴` 대신 두 판, 미니맵은 오른쪽 판 아래(`hud.go` `minimap`이 위치를 받음)
- `internal/gui/party.go`(새 파일, `shop.go`에서 `partyWindow` 옮김): 부대 창에 `장수`·`소지품` 탭. 소지품은 `Inventory`·`Warehouse`·장착 장비를 한 목록(`belongings`)으로 모아 종류별로 거르고, 고른 것의 설명·가진 수·장착·쓰는 곳, 장비는 `장비 바꾸기`
- `internal/gui/uidemo_party.go`(새 파일): `party` 데모(부대 창 두 탭) — 캡처 확인용
 위쪽 가장자리로 스크롤되고 가장자리 띠는 화면 폭의 5%, 보조목표의 도망 목적지가 보이며, 데이터가 바뀐 뒤의 저장도 묻고 불러온다

- `internal/gui/view.go`: 가장자리 스크롤이 HUD 위인지(`onMap`)가 아니라 전장 화면(`battleViewport`) 안인지로 판단, 띠 두께를 8 전장 px에서 화면 폭의 5%로 — 사용자 "병력 배치할때 스크롤이 위쪽으로 안되", "화면폭 한 5%로 하자" — 배치 화면 위쪽 40px 제목 띠가 가장자리 8px을 덮어 위로 밀 수 없었다
- `internal/core/goal_marks.go`: 보조목표의 부정 조건(`!fled:carts`)도 표시해 도망 목적지 구역을 회색으로 그림. 같은 유닛·구역이 두 번 표시되지 않게 합침. 승패 목표의 부정 조건은 여전히 빼는데, B01 "장세평 퇴각"(`defeated`, `!fled`)의 목적지는 달아나면 지지 않는 곳이라 패배 색이 틀린 뜻이 되기 때문. 부정 깃발 조건도 대기(pending)로 바르게 판단 — 사용자 "팽성에서 마차 도망갈때, 어디로 도망가는지 방향을 몰라 … 보조목표와 관련된거, 가령 목적지 같은거, 그것도 다 표현되도록". 유닛 옆 방향 화살표도 그려 봤으나 "화살표는 지워. 그냥 목적지 구역 표시면 되"로 뺌
- `internal/core/battle_goals_test.go`: B04 수레 표시·퇴로 구역 테스트
- `internal/core/api.go`: 데이터 해시(`ContentHash`)만 다른 저장은 `IncompatibleSave` 대신 `ChangedContent`, `RestoreChanged`가 지금 해시로 바꿔 불러옴(버전 상수가 다르면 여전히 거부). `internal/session/session.go`: `load`의 `Changed`(`load_changed`). `internal/gui/game.go`·`events.go`: `ChangedContent`면 "게임 데이터가 바뀌기 전의 저장입니다. 그래도 불러오시겠습니까?"를 묻고 확인 시 다시 불러옴. `cmd/srpg-cli/main.go`: 경고를 찍고 불러옴. `internal/session/session_test.go`: 테스트 — 사용자 "지금은 테스트 용이니까... sha256 다르면 경고 후 불러오기 되는걸로 하자" — json 한 글자만 바뀌어도 모든 저장이 깨졌다

## 2026-10-29 영천 황건 진영 대화는 언덕 맵 성벽 밑에서 하고 카메라가 언덕으로 흐르며, 하진의 망설임은 지문 대신 1초 쉼

- 결정: 2장 `c02-camp` 장면(숲길 옆 작은 진영 `S_turban_camp`)을 없애고 그 대사(c02-camp, t1~t3)를 `c02-hill`(`S_cliff_camp`) 앞에 붙임. 성벽 밑 진영에 파재·장량·도적 9을 두고, 나레이션(c02-05)에서 카메라가 벼랑 위 유관장으로 흐른다 · 이유: 사용자 "황건적 진영이 장면에 나오는데, 너무 작고 상황에 안맞는거 같아. 성을 포위하고 있다는 느낌이 안들어 … 거기서 슥 스크롤 해서 언덕위의 유관장을 보여주는거지" · 영향받는 문서: presentation-scene.md
- `assets/scenes/ch02.json`: `c02-camp` 삭제, `c02-hill`에 황건 배역·잡담·비트와 시작 카메라(`Ambient` `CamAt [2,5]`), c02-05 `CamAt [10,3]`. 파일을 `scene_format.py` 배치로 다시 씀 — 한 장면으로 이어 진영과 언덕이 한 맵에 있음을 보이기
- `assets/scenes/ascii/c02-*.txt`: 다시 뽑음, `c02-camp.txt` 삭제 — ch02 배치 그림을 지금 데이터에 맞춤
- `internal/gui/scene.go`: 장면을 열 때 배우 가운데를 `Ambient`보다 먼저 잡아, `Ambient`의 `CamAt`이 시작 카메라가 됨 — 이름 있는 배우가 진영과 언덕에 나뉘어 있으면 가운데 허공에서 시작했음
- `assets/scenario/hero/story03.json`(c03-f13), `docs/fullstory.md`: 하진 대사의 "(잠시 생각하다)" 지문 삭제, `assets/scenes/ch03.json`: c03-f13 앞에 `Wait 1.0` — 사용자 "(잠시생각하며)이런 지문 없애고, 실제로 딜레이 주도록 … 1초 정도"

## 2026-10-29 1장 상인은 민중 병종으로 맹목적으로 성문까지 달아난다

- 결정: 새 행동 정책 `run`(목표로 걷기만 하고 공격·기술·도구를 쓰지 않음, 목표에 닿으면 `flee`처럼 맵을 빠짐)과 새 병종 `commoner`(민중: 경보병과 같고 사거리 0이라 공격도 반격도 못 함)를 두고, B01의 장세평·소쌍을 민중·`run`으로 · 이유: 사용자 "1탄에서 장세평,소쌍이 안도망가. 도구로 회복하고 있어. 그냥 맹목적으로 도망가는 ai 추가하고, 그 ai를 쓰게 해죠", "민중은 경보병이랑 비슷한 대신 사거리 0. 즉 공격도 반격도 안하도록" — `flee`는 공격·기술만 빼서, 다친 상인은 도구 회복(회복량×0.85)이 한 칸 다가가기(3)보다 점수가 높아 제자리에서 회복만 했다 · 영향받는 문서: logic-battle-event.md 5.4, data-scenario-node.md
- `internal/content/content.go`: `Policies`에 `run`, `Leaves`(목표에 닿으면 빠지는 정책), `ValidPolicy`가 `run`에도 목표를 요구. `internal/content/validate.go`: 병종 `Range` 0 허용
- `internal/ai/ai.go`: `run`은 도구도 쓰지 않음. `internal/core/engine.go`(`leaveByFlight`), `internal/core/goal_marks.go`: `flee` 대신 `content.Leaves`
- `assets/data/classes.json`: `commoner`(민중). `assets/data/characters_story.json`: 장세평·소쌍을 `commoner`로. `assets/scenario/hero/stage01.json`: 둘의 `Policy`를 `run`으로
- `internal/ai/policy_test.go`: 다친 도주 유닛이 `flee`는 도구, `run`은 이동. `internal/core/core_test.go`: 사거리 0 병종은 공격 명령이 없고 반격하지 않음
- 확인: `_balance -stage B01 -player ai` 5/5 승. `TestRushWinsTheFirstStages`의 B01 패배(시드 3·4)는 이 변경 전에도 같음

## 2026-10-29 5장의 조조는 삿갓 쓴 베옷 차림으로 나온다

- 결정: 주막 구석의 사내와 이튿날 관문의 조조는 삿갓을 눌러쓰고 수수한 베옷을 입는다(`caocao_hat_noncombat`). 주막에서 "삿갓을 벗으며"(`c05-c5`) 삿갓만 벗고 베옷 차림은 그대로(`caocao_plain_noncombat`), 관문에서는 다시 삿갓을 쓴다 · 이유: 사용자 "조조가 삿갓 쓰고 있다고 하는데, 삿갓이 없으니 아쉽네", "삿갓 쓴 조조 그려죠" · 영향받는 문서: 없음(fullstory.md에 이미 삿갓 연출이 적혀 있음)
- `tools/doteditor/tools/civ3d.py`: `satgat_mask`·`satgat`·`satgat_heads`(낮고 넓은 원뿔 삿갓을 윤곽으로 계산해 찍음 — 꼭짓점에서 테 끝까지 옆선이 곧게, 23칸 폭, 짚색은 themeC), `POSE_HEADS`(앉으면 삿갓을 앞으로 기울여 눈가를 가림), `caocao_hat`·`caocao_plain`. 처음 그린 손 도안은 원뿔과 테가 ㄴ자로 꺾여 보여 바꿈 — 사용자 "꼭대기랑 끝이 일자로", "낮고 펑퍼짐한" `tools/doteditor/units/caocao_hat_noncombat.yaml`, `caocao_plain_noncombat.yaml`, `assets/sprites/*.spr`
- `assets/scenes/ch05.json`(`c05-inn`, `c05-gate`), `assets/scenario/hero/explore05_town.json`(삿갓 쓴 사내)
- 대사는 장비@town 안 1, 장비@inn 안 2("간이 배 밖에 나왔구먼유"), 장꾼 안 1, 유비 안 2("무도한 자일세")로 정함

## 2026-10-29 장면의 시간 전환은 어두워졌다 밝아지고, 팽성 수레는 되찾았을 때만 들판에 선다

- 결정: 장면 연출 묶음에 `Time`이 있으면 0.5초 검게 어두워진 뒤 시간을 바꾸고 다시 밝아지며, 대사는 다 밝아진 뒤 뜬다. 장면 `Ambient` 단계에 `If`(이야기 조건)를 붙일 수 있다. 이름 있는 탐험 인물은 대사·이벤트·상점·출진 중 하나를 가져야 한다 · 이유: 사용자 "술집에서 이야기하고 어두워지는데, 뭔가 깜빡하고 번쩍 하는거같아", "수레 있는 장면, 없는 장면 둘", "장비가 대사 가능처럼 표시는 되는데 눌러도 말을 안해", "단양 마을 망가진거 보여주는 용도로 울타리 바깥에 짓밟힌 밭", "스승님 그래버리니 개인적인 원한때문에 토벌하는 느낌" · 영향받는 문서: fullstory.md
- `internal/gui/scene.go`: `nightfall`, `changesTime`. `internal/scenes/scenes.go`: `Step.If`. `internal/core/cond.go`: `Engine.Holds`. `internal/gui/scenario_test.go`: `If` 조건 검사, 비트에서는 금지
- `internal/content/explore.go`: 할 일 없는 이름 있는 인물을 막음. `internal/core/explore_test.go`
- `assets/graphics/maps/S_pengcheng_field.json`: 곡식 수레·자루를 맵에서 뺌. `assets/scenes/ch05.json`(`c05-reunion`): `flag-pengcheng-carts`일 때만 수레·자루를 소품으로 놓음
- `tools/unit3d/scene_props3d.py`: `field_trampled`(말이 가로지른 조밭). `assets/graphics/maps/S_danyang_village.json`: 울타리 밖 두 곳. `assets/graphics/map/extra.png`, `index.json` 다시 묶음
- `explore05_town.json`(장비@town, 장비@inn), `explore08.json`(장꾼), `explore03.json`(조조@in) 대사. `story05.json`(`c05-d14`) 유비 대사를 "무도한 자일세…"로. `docs/fullstory.md` 반영

## 2026-10-29 간옹은 4장 팽성에서 합류하고, 1·2장 탁현에 미리 나온다

- 결정: fullstory의 간옹 합류(4장 S#2 팽성, 장세평의 말 장사 행렬)를 게임에 옮긴다. 1장·2장 탁현 거리에 간옹 NPC(복선 대사), 4장 팽성 성문 앞에 군량 수레와 장세평·간옹이 걸어 들어와 합류. 외상값 생색 대사 "탁현 외상값은 한 푼도 안 남기고 갚았네. 술집 주인이 울더군, 단골 하나 잃는다고." 8장의 임시 합류(`c08-join`)는 지운다. B04~B07 출전 최대 3 → 4 · 이유: 사용자 "난 당연히 된줄 알았는데 막상 해보니 등장 안해서 놀랐네", "진행해" · 영향받는 문서: fullstory.md
- `assets/scenario/hero/story04.json`(`c04-c1`~`c04-c6`, `c04-b5`), `assets/scenes/ch04.json`(`c04-peng`: 행렬 입장, 전령 자리), `explore01.json`·`explore02.json`(탁현 거리의 간옹), `story08.json`(`c08-join` 삭제), `stage04~07.json`(`Max` 4)
- `internal/content/stage_level_test.go`: 간옹이 B04 앞에서 합류(`c04-c6`)
- 측정(ai, 10시드, 간옹 포함): B04 10/10, B05 9/10, B06 10/10, B07 10/10(간옹 없을 때와 거의 같음)

## 2026-10-29 조운은 계교부터 유비군으로 싸운다

- 결정: 10장 진영 장면 끝에 공손찬이 "자룡, 내일은 현덕 곁에서 싸워라" 하고 조운이 합류한다. B10에서 조운은 필수 출전(최대 여섯), 11장 강가에서 "공손 장군께서 당분간 공의 곁에 있으라 하셨습니다"로 북해·서주까지 함께한다 · 이유: 사용자 "조운을 유비 진영으로 놓으면 스토리가 많이 이상할까? 어차피 이후, 북해 공융에 대한 원군, 서주 팽성 전투까지 같이할텐데", "조운 같은편 되게 고쳐죠". 정사 「조운별전」에서 공손찬이 유비를 전해에게 보낼 때 조운이 따라가 유비의 기병을 맡았다 · 영향받는 문서: fullstory.md
- `assets/scenario/hero/story10.json`(`c10-18`~`c10-20`), `story11.json`, `explore10.json`(조운 대사), `assets/scenes/ch10.json`. `assets/scenario/hero/stage10.json`: 조운을 아군 AI에서 빼고 `Required`·`Max` 6, 조운 첫 대사, 조운이 들어온 만큼 문추 기병 하나·궁병 하나를 되돌림
- `internal/core/campaign_content_test.go`: 조운 합류 확인
- 측정(ai, 10시드, 간옹·번궁·조운 포함): 거록 부목표 실패(안량 출현) 5/10, 달성 9/10

## 2026-10-29 신도성은 번궁이 성 안에서 호응해 나오고, 거록은 벼랑과 숲, 책략은 속성 지형에서 더 아프다

- 결정: B08 번궁은 성 안에 있다가 3턴에 "우리도 호응하자" 하고 성문을 열고 나온다(패배 조건 번궁 퇴각 삭제). 전투맵의 마을·진채는 붙여 두지 않는다(B08 진채 하나·마을 둘 흩어서, B09·B10 진채 한 칸씩). 거록은 계교와 같은 강·다리 대신 벼랑 능선의 길목과 남쪽 숲길, 숲이 많은 지형으로 바꾸고 길목 북서쪽에 회복용 성을 둔다. 신도성 장면 맵은 탁현·평원과 달리 성벽이 북서·남서쪽(성문 남서쪽 벽)인 새 맵. 9장 S#1 대사를 줄이고 번궁이 "더 중요한 것은 계교의 대결, 계교로 원군을 가자"고 말한다. 번궁은 지력 73, 고유 학습 풀에 화계. 책략은 속성에 맞는 지형에서 피해가 늘어난다(화계 초원 +15%·숲 +30%, 수계 여울 +15%·물 +30%, 지계 황무지 +15%) · 이유: 사용자 "신도 성 전투는 왜 신도성주가 나와있어", "마을은 있다면 클러스터링 되어 있지 않게", "신도성이나 탁군이나 평원이나 너무 비슷", "계교랑 거록이랑 지형이 똑같네", "번궁의 화계가 은근 쏠쏠히 쓸만하게" · 영향받는 문서: fullstory.md, logic-combat.md, logic-traits.md
- `internal/content/content.go`: `Rules.ElementTerrain`. `internal/core/combat.go`: `elementTerrain`(구조물 값이 있으면 그 값, 없으면 땅의 값), 공격 책략(`KindMagic`)에만. `assets/data/game.json`: `ElementTerrain`. `internal/core/core_test.go`: `TestSpellGainsOnItsElementsTerrain`
- `assets/data/characters_story.json`: 번궁 지력 32 → 73, `Learn: ["fire"]`, 소개글
- `tools/scene_maps/xindu.py`(새 파일), `assets/graphics/maps/S_xindu.json`, `index.json`. `assets/scenes/ch09.json`, `explore09.json`: 새 맵 자리
- 장면의 마지막 대사 뒤 퇴장(8장 현청, 9장 전해)을 대사 다음 줄로 옮김: 같은 줄에 두면 대사가 나오기 전에 나가 버림
- 측정(ai/rush, 10시드): B08 10/10 · 7/10, B09 10/10 · 1/10, B10 4/10(안량 출현) · 7/10(부목표 달성)

## 2026-10-29 8~11장: 신도성·거록·계교 전투와 그 사이 이야기

- 결정: 8장 평원에서 이어 신도성 전투(B08, 원소 별동대 고람, 번궁 구원) → 9장 신도성(번궁 합류, 전해의 영) → 거록 전투(B09, 안량·장합, 부목표 관우 대 안량 일기토) → 10장 계교 공손찬의 진영(백마의종 패배, 조운 첫 만남) → 계교 전투(B10, 국의의 노병·문추·원소 총공격) → 11장 첫 장면(백마, 조운과의 강가 대화)까지 새로 만든다. 판마다 보상: 번궁 합류, 계교에 안량이 오지 않음, 백마 · 이유: 사용자 "아예 전반적으로 계교전투까지… 신도,거록,계교의 전투와 이야기를 만든 다음, 장면장면의 스샷과 함께 대본, 설명, 구도 해서 html로". 정사·연의: 원소의 기주 탈취 뒤 계교에서 국의의 노병이 백마의종을 꺾음, 조운은 이 무렵 공손찬 휘하에서 유비를 만남. 영걸전 오마주로 신도 번궁, 거록 안량·장합 · 영향받는 문서: fullstory.md, presentation-explore.md, stage_lv_balance.md
- 부목표를 "10턴 안에"에서 "관우가 안량을 일기토로 물리친다"로 바꿈: 빨리 이기기만 하면 저절로 달성되어 무엇을 해야 하는지 보이지 않음. 안량이 관우에게 꺾여 체면을 잃는 것은 훗날 백마의 복선
- `tools/mapgen/layouts/hero/map08~10.txt`, `assets/scenario/hero/maps/map08~10.json`: 새 전투맵(신도성 20×16, 거록 22×16 강·다리·여울, 계교 24×18 계수·다리·여울·양쪽 진채). `assets/scenario/hero/stage08~10.json`: 새 스테이지
- `assets/scenario/hero/story08.json`(`c08-battle`), `story09~11.json`, `explore09~10.json`, `scenario.json`(9~11장), `assets/scenes/ch09~11.json`
- `tools/scene_maps/gongsun_camp.py`(새 파일), `assets/graphics/maps/S_gongsun_camp.json`, `index.json`: 계교 공손찬의 진영 장면 맵
- `assets/data/equipment.json`: `baima`(백마, 보조, 이동 +2·질주 습득, 값 임시)
- `cmd/_balance/main.go`: `-roster`(합류한 장수를 명단·출전에 더해 잰다)
- `internal/core/campaign_content_test.go`, `internal/content/stage_level_test.go`: 캠페인 B01~B10, 거록 부목표·번궁 합류·백마·계교 안량 출현 여부 확인
- 측정(ai, 10시드, 합류 장수 포함): B08 8/10, B09 10/10, B10 5/10(거록 부목표 실패, 안량 출현) · 7/10(달성)

## 2026-10-29 8장 S#3 평원현: 부임과 기주는 해설로, 이야기는 현청의 급보에서 시작한다

- 결정: 연합이 흩어진 뒤 몇 달을 건너뛴다. 평원 거리 위 해설로 평원현령 부임과 원소의 기주 탈취(한복의 죽음, 공손찬과 원소의 대립)를 알리고, 현청에서 전령이 원소 별동대의 신도 공격을 알리면서 장면이 시작된다. 평원현은 하북의 탐험 거점(현청·훈련장·상점·운하 나루)이고 관우에게 말하면 신도성으로 출진한다 · 이유: 사용자 "어차피 삼국지 영걸전 오마주야", "현승 맞이하는 장면 없애자… 시간이 지났다는 걸로", "사자가 문으로 뛰어 들어와 엎드립니다부터 시작하자". 옛 9장 첫머리(길에서 간옹이 서신을 가져옴)는 간옹이 4장부터 함께 있어 맞지 않음 · 영향받는 문서: fullstory.md, presentation-explore.md
- `tools/scene_maps/pingyuan.py`(새 파일), `assets/graphics/maps/S_pingyuan.json`(새 파일), `index.json`: 평원현 장면 맵. 북문을 탁현(서쪽 문)과 다른 오른쪽 벽에, 운하로 하북 평원 고을 느낌
- `assets/scenario/hero/story08.json`: `c08-p1`~`c08-p12`(해설·현청 급보), `c08-join`(간옹 합류 — 4장 팽성 합류를 만들기 전까지 B08이 간옹을 요구해서 여기 둠), `c08-walk`(explore08). `assets/scenario/hero/explore08.json`(새 파일). `assets/scenes/ch08.json`: `c08-p1`(평원 거리, 행인·현병), `c08-p5`(현청, 전령이 들어와 엎드림, 끝에 모두 걸어 나감)
- 8장 S#3 이후의 옛 구현을 모두 삭제(git에 남음): `assets/scenario/hero/story09~11.json`, `stage08~10.json`, `maps/map08~10.json`, `assets/scenes/ch09~11.json`, `assets/scenes/ascii/c09-*·c10-*·c11-*`, `tools/mapgen/layouts/hero/stage08~10.txt`, `docs/plan-yuanshao-retreat.md`, `scenario.json`의 9~11장. 8장은 평원 탐험에서 끝나고 관우에게 출진하면 캠페인이 끝난다 · 이유: 사용자 "여기 이후의 전투맵이나 그런거 다 이상하거든. 그냥 지워버려. 햇갈리지 않게". 시험: 캠페인 끝까지 B01~B07, 계교 원소 퇴각 시험 삭제, 합류 레벨 시험은 B07 앞에 둔 시험용 합류 노드로
- `../tools/unit3d/scene_people.py`: 보병 비전투 도트에 `prostrate`(전령이 엎드림). `tools/doteditor/units/infantry_noncombat.yaml`, `assets/sprites/infantry_noncombat.spr`
- `internal/content/stage_level_test.go`, `internal/core/story_test.go`: 간옹 합류 노드 `c09-11` → `c08-join`, 합류 뒤 다음 노드가 탐험이라 `start` 명령 없이 확인

## 2026-10-29 전투맵 땅은 반 칸마다 합성한 바닥을 깊이만큼 내려 그리고, 높은 칸 앞에 벽을 세운다

- 결정: 전투맵 땅을 맵 전체 한 장으로 굽지 않고, 반 칸마다 땅 조각·여울 돌을 32×16 한 장으로 합성(그리는 목록을 열쇠로 캐시)해 깊이(땅 0, 여울 5, 물 9)만큼 내려 먼 칸부터 그린다. 그다음 뒤 칸이 높은 변에만 뒤 칸 깊이부터 이 칸 깊이까지 벽을 먼 칸부터 그린다. 경계 번짐은 같은 깊이끼리만, 벽은 옆 칸 바닥보다 깊은 줄을 그 칸 마름모 위에서 지운다. 벽·여울 돌 원본은 128×128 틀, 반 칸 중심 (64, 64) · 이유: 층 분해(https://claude.ai/artifact/6Th8NszPxW4r6uTSDHVwz9)로 물 덧칠이 물가 번짐을 지우고, 모든 둑 조각이 위쪽을 땅 높이로 가정해 여울·물 사이 턱과 여울 뒤 경계가 5px 올라가며, 둑 조각이 먼 칸부터 그려지지 않음이 드러남. 사용자 "타일방식으로 매번 출력", "128x128 png… 64x64가 기준점", "합칠만한건 없으려나", "가리면 안될걸 가릴까봐 걱정", 시험 렌더러(https://claude.ai/artifact/3UWtDaSk9hvBimRcHCvGsB)를 보고 "훨씬 자연스러워졌네", "'같은 높이끼리만'이 맞을거 같고. 벽 가림 처리 켜는것도 맞고" · 영향받는 문서: plan-tile-floors.md(새 파일), plan-naval-water.md, data-map.md
- `internal/gui/field_floors.go`(새 파일): `floorTile`, `makeFloors`, `floorPicture`, `wallsOf`, `drawFloors`, `drawWalls`. `internal/gui/field.go`: 전투맵은 `f.ground`·`f.clip`을 굽지 않음, 그리는 순서 바닥 → 성 바닥 → 벽 → 장식 → 물 반짝임 → 다리. `internal/gui/field_water.go`: `makeBanks` 삭제. `internal/gui/field_native.go`: `drawNativeWater`는 전투맵이 아닌 맵만. `internal/gui/field_scenery.go`: 장식·물결을 놓인 칸 깊이만큼 내리고 더 가까운 높은 바닥에 덮이면 뺌(`lowerOnFloor`). `internal/content/map_graphics.go`: `GroundLevel`
- `../assets_candidate/tools/gen_banks.py`: `wall_{grass,soil,stone,weir}_{nw,ne}_{위}{아래}_{옆 칸 깊이}`, 128 틀의 `ford_bed_*`. 옛 `bank_*`·`ford_*_{grass,soil}`·`ford_back_*` 삭제. `tools/build_extra.py`: `"frame": 128` 조각은 투명 테두리를 잘라 묶고 기준점을 계산
- 확인: `_uidemo-vm -ui rivercross`·`rivercross-b07`·`naval` 캡처, `go test ./internal/gui/`

## 2026-10-29 간옹은 4장 팽성에서 합류, 콩주머니는 호로관 부목표로 공융이 준다

- 결정: 간옹을 4장 팽성에서 합류시킨다. 탁현에서 의병의 외상값을 정리하고 장세평의 군량을 챙기다가 그의 말 장사 행렬에 끼어 온다. 유비의 어머니는 다루지 않는다(사용자: "간옹이 왔다면 어머니는 어떻게 하고 왔다는건가"). 1장 탁현 거리에 NPC로 미리 세운다 · 이유: 사용자 "7탄까지면 꽤 긴데, 유관장만 나오는게 아쉬워. 대충 4탄쯤 간옹을 등장", 안 A(상인 행렬) 선택, "1장 탁군 스토리에서도 npc로 간옹 있으면 좋지 않을까? 복선 식으로" · 영향받는 문서: fullstory.md
- 결정: 판마다 다음 판의 동기(새 장수·아이템·특성)를 하나씩: 1 청룡언월도·장팔사모, 2 화계서, 3 간옹, 4 보리, 5 고정도, 6 콩주머니, 7 절영 · 이유: 사용자 "다음판,다음판을 이어갈 수 있는 원동력으로 새로운 특성/인물/아이템" · 영향받는 문서: fullstory.md
- 결정: 자웅일대검은 간옹 합류 때가 아니라 더 나중 · 이유: 사용자 "자웅일대검은 더 나중에 주도록" · 영향받는 문서: fullstory.md
- 결정: 콩주머니(조조전식, 피격마다 콩을 먹음)는 6장 호로관 부목표(상당·하내 병사가 한 부대라도 산 채로 여포를 물리침) 보상으로 공융이 준다. 콩 회복량 220 → 400 · 이유: 사용자 "콩주머니가 너무 일찍나오긴 한다. 호로관에서 부목표", "공융 어떄? 공융은 좀 인격자로", 공융의 은혜가 11장 북해 구원의 복선 · 영향받는 문서: fullstory.md, data-item.md
- `docs/fullstory.md`: 출전 원칙(4장부터 넷)과 판마다 받는 것, 1장 간옹 복선, 4장 S#2 간옹 합류, 5~7장 아군에 간옹, 6장 부목표와 전투 뒤 S#5 공융, 8장 개요의 간옹 합류 삭제

## 2026-10-29 플레이어 AI는 기대전투력으로 고르고, 쓰러질 수 있는 칸만 피하며, 목표 구역으로 간다

- 결정: 플레이어 유닛(자동 진행·측정)은 기대전투력 `max(공격, 지력) × (r^0.5 + 1)/2`(퇴각 0, 군주 ×5, 격파 대상 ×2)의 아군 합 − 적 합 증가로 공격·책략·회복·도구·버프·이동을 함께 매긴다. 군주와 장수는 쓰러질 수 있는 칸만 피한다. 승리 목표가 보내는 구역으로 남은 라운드에 맞춰 가고, 치르고 남는 일기토를 연다. 적·동맹 AI는 그대로. 정책 `greedy-12` · 이유: 옛 점수는 피해량만 보아 버프를 안 쓰고, 회복 점수(회복량 × 0.85)가 다가가기(40점 안팎)를 늘 이겨 호로관에서 궁수 둘 앞에 18라운드를 머물렀고, 도달 목표를 몰라 B07을 늘 졌다. 사용자 "HP비율^n × 공격력(문관은 정신력)을 기대전투력이라 하고… 최대화", "(hp비율^n+m)/(m+1) 같은게 더 좋지 않아?", "3번에서 난 군주만 두는게 아니라 장수도", "몇가지 안으로 시뮬레이션 돌려봐", "d안+목표 이게 맞다는 거였어. 즉 바꾸라는 거" · 영향받는 문서: system-architecture.md, logic-battle-event.md, stage_lv_balance.md, system-save.md
- 시뮬레이션(B01~B07 각 10 시드, 승리 수 합 / B06 라운드): 옛 AI 56 / 21.8. n 0.5·m 1에 위험을 장수까지 닿는 공격 전부·가중 0.3 56 / 21.4, 센 둘만 55 / 18.5, 가중 0.5 49 / 31(반응형 적 앞에서 멈춤), 가중 1은 B06에서 30라운드 맴돎, 군주만 50 / 18.5, n 1 54(B01 6/10), m 0 54, m 2 55, **쓰러질 수 있는 칸만 56 / 13.9(B06 9/10)** — 이것을 택함. 목표 이동을 더해 B07 0/10 → 10/10
- `internal/ai/eval.go`(새): `Eval`·`Player`·`ParseEval`·`chooseEval`. `ai.go`: 플레이어 유닛은 `chooseEval`. `internal/core/api.go`: `Engine.Strike`(어디서든 한 대의 기대 피해), `Preview.Damage`(대상별 피해). `cmd/_balance`·`cmd/_campaign`: `-eval`
- 테스트: internal/ai/eval_test.go(B07에서 먼저 후위를 치고, 목표가 바뀌면 유비가 빠져나감)
- 결정: 군주 ×5는 서 있는 몫에만, 패배 조건이 지켜야 하는 아군도 군주처럼, 그들을 칠 수 있는 적은 ×2 · 이유: 사용자 "b03은 왜 지는거야?" — 값 전체에 ×5를 곱하니 멀쩡한 관우가 77%인 유비에게 콩을 주는 게 황건을 치는 것보다 8배 커서 2~4라운드를 콩만 먹었고, 고순(패배 조건)을 지킬 이유가 없어 고순 혼자 본대 여섯과 싸우다 6~7라운드에 쓰러졌다. 고친 뒤 B03 7/10 → 10/10, B01~B07 69/70
- 측정(`_campaign`, 시드 1~3): B01~B08을 이김(B03에서 한두 번 다시). B07 뒤 관우 15 · 유비 14~15 · 장비 14~15(B08 기준 14). B07은 4~5라운드에 빠져나가 장비 대 여포 일기토는 열리지 않음

## 2026-10-29 전투 목표는 이벤트가 바꿀 수 있고, B07은 후위 전멸에서 여포가 나타나면 동쪽 끝 도달로 바뀐다

- 결정: 전투 이벤트 동작 `goals`(`Victory`·`Defeat`)가 그 전투의 승패 목표를 바꾼다. 바뀐 목표는 상태 `Goals`에 남고 승패 판정·목표 안내·출현 방향·`Observe`의 지도·AI가 모두 그것을 쓴다. 바뀌면 `전투 목표` 창이 다시 열린다 · 이유: 사용자 "전투 목표가 중간에 바뀌게 하는건 어때?… b07하나만을 위해서가 아니라 이벤트 중에 전투 목표가 바뀌는 걸로 엔진에서 지원" — B07은 "여포가 나타난 뒤 동쪽 끝 도달" 한 목표라, 1라운드에 동쪽 끝에 가서 기다리면 3라운드에 이기는 빈틈이 있었고 측정 AI는 도달 목표를 몰라 늘 졌다 · 영향받는 문서: logic-battle-event.md, logic-combat.md, presentation-ui.md
- 결정: B07 처음 목표는 동탁군 후위 전멸, `lords-and-lubu`(3라운드) 끝에 유비가 동쪽 끝(구역 1)으로 빠져나가기로 바뀜 · 이유: 사용자 "적 전멸 목표였다가 남동쪽 도달로 바꾸면? 여전히 3턴에 여포 나오는걸로"
- `internal/content`: `Goals`, `Action.Victory`·`Defeat`, `DefeatTargets`, `validateGoals`(스테이지 목표와 이벤트 목표가 함께 씀). `internal/core`: `State.Goals`, `battleGoals`, `goals` 동작과 이벤트, `clearBattle`이 지움, `Observe`의 지도에 반영. `internal/gui`: 목표 창이 `Observe`의 지도를, `goals` 이벤트에서 목표 창, 일기토 시험의 격파 대상
- 테스트: battle_goals_test.go(바뀐 목표·안내·저장·승리·다음 전투), campaign_content_test.go `winStage`가 지금 목표로, objective_test.go
- 측정(B07, 10 시드): 지금 측정 AI 0/10(도달 목표를 모름), 목표 이동을 아는 시험 평가식 10/10·4.6라운드. 여포가 서쪽 끝에 나타나 빠져나가기가 쉬움 — 스테이지 조정은 남김

## 2026-10-29 동탁 추격전 뒤: 새벽 앞마당과 벼랑의 작별, 조조가 패도로 돌아서는 자리

- 결정: 추격전 뒤 선물은 의천검이 아니라 절영 · 이유: 사용자 "앞에서 고정도를 얻었어. 둘다 칼이야. 칼 쓰는 사람은 유비밖에 없거든" · 영향받는 문서: fullstory.md, data-item.md
- 결정: 원소의 밤 술자리를 빼고, 원소가 새벽 앞마당에 와서 동군을 맡기며 "본초" 소리에 맹주를 내세우고 조조가 읍한다 · 이유: 사용자 제안("원소가 오는거야… 니 처지가 감히 나랑 맞먹을 수 있겠느냐"), 정사에서 형양 패전 뒤 조조가 원소에게 반쯤 기댔다가 동군태수가 됨. 원소의 하대 이유는 조조의 헛소문에 제후들이 망신당한 것 · 영향받는 문서: fullstory.md
- 결정: 절영은 새벽이 아니라 벼랑의 작별에서 준다("이제 나한테는 어울리지 않는 말이오" 다음 "천하를 버릴지언정") · 이유: 사용자 "이 작별 자리 이거 좋은거같아" · 영향받는 문서: fullstory.md
- 결정: 제후들은 술판이 아니라 몸을 사렸을 뿐(비파·술 소리 뺌), 말은 그리지 않고 대사로만, 일행은 동시에 걸어 들어오고, 말리기는 서술 대신 위협 자세·말풍선·읍 · 이유: 사용자 지적(첫 영상) · 영향받는 문서: presentation-scene.md
- 결정: 벼랑 장면은 2장 벼랑의 사본이 아니라 진영이 벼랑 남서쪽 아래에 펼쳐진 새 맵 · 이유: 진영이 벼랑 뒤(북서쪽)에 있으면 벽이 카메라 반대편이라 "절벽이란 느낌이 안 들어", 벼랑 위 풀 칸은 "초록색 초원 같은게 점점점점" · 영향받는 문서: presentation-scene.md
- `assets/scenario/hero/story07.json`·`assets/scenes/ch07.json` `c07-scene-2`: 새벽 앞마당(S_coalition_camp 조조 진영 앞마당, 거적 덮인 주검, 원소와 호위, 부목표 실패 분기). `story08.json`·`ch08.json`: 옛 원소 막사·언덕 대신 벼랑의 작별(S_cliff_coalition, 봉화대 연기, 절영 grant)
- `assets/data/equipment.json`: `jueying`(절영, 장신구, 민첩 +2·사기 +1, 질주; 수치 임시). `characters_story.json`: 하후돈 `Look.Scene` `xiahoudun_noncombat`. `internal/core/campaign_content_test.go`: 의천검 → 절영
- `internal/scenes/scenes.go`·`internal/gui/scene.go`: `Via`(Move 전에 거치는 모퉁이), 소품 이름 `#` 뒤는 같은 소품의 다른 한 개(`straw_mat#2`), 장면 효과가 높은 땅 높이만큼 올라감. `internal/scenemap/plan.go`: 높은 땅 윗면에도 그 땅의 지면 장식(`topStamps`)
- `tools/unit3d/scene_people.py`·`tools/doteditor/tools/civ3d.py`: 자세 `fist`(하후돈)·`point`(장비)·조조 `bow`. `tools/unit3d/scene_props3d.py`: `beacon`(봉화대), `rock_pile_0~2`(만들었으나 사용자 "어색해"로 맵에서 뺌). `tools/scene_maps/cliff_coalition.py`: S_cliff_coalition

## 2026-10-29 스테이지 레벨은 전투마다 +1.5, 도구도 경험치를 주고, 유비는 화계서를 든다

- 결정: 기준 레벨을 `3 + round(1.5 × (n − 1))`로(`StageLevelStep` 1.5, 실수). 경험치·일기토·특성치·승급 레벨은 그대로 · 이유: 사용자 "전투당 +1.5 정도로", "promote level은 15,30으로 그대로… 기존이 promote가 너무 빨리 와서 조정하자고 한거", "특성치도 100으로 그대로", "경험치를 24로" — 공통부 24·연의 13·가상 16 전투로 +2면 끝이 Lv75~81(거물 Lv95 안팎). +1.5면 장판파 38, 연의 끝 57, 가상 끝 62. B01부터 성장을 이어 가는 캠페인 측정에서 경험치 24로 평균이 기준 레벨을 따라감(경험치는 레벨차로 스스로 조절됨) · 영향받는 문서: stage_lv_balance.md, logic-campaign.md
- 결정: 도구로 병력·병법치를 실제로 채우면 지원 병법과 같은 경험치(대상마다 `ExpSupportPercent`, 레벨차 보정) · 이유: 사용자 "유비는 도구, 버프를 통해 경험치를 좀 획득했으면… 도구 사용도 경험치 올라가게" · 영향받는 문서: logic-growth.md
- 결정: 황보숭이 준 화계서를 유비가 곧바로 찬다(`grant` 노드의 `Character`). 병법입문은 창고로 · 이유: 사용자 "이게 유비에게 가고, 유비가 화계 책략을 쓰는게 기본", 장신구 칸이 하나라 버프와 화계 중 "화계서로 교체"를 고름 · 영향받는 문서: data-scenario-node.md
- `internal/content/content.go`: `StageLevelStep` float64. `spawn.go`: `StageLevel` 반올림. `validate.go`: `grant`의 `Character`는 장비·플레이 장수만
- `internal/core/engine.go`: `wear`(창고에서 꺼내 차고 옛 장비는 창고로) — 장비 명령·`grant`·장면 이동 `Loadout`이 함께 씀. `grant` 이벤트의 대상은 아이템 ID만. `combat.go` `useItem`: 경험치. `api.go`: 도구 미리보기에 경험치
- `assets/data/game.json`: `StageLevelStep` 1.5. `story02.json` `c02-grant`: `Character: liubei`
- `cmd/_campaign`(새, 임시): B01부터 이야기를 따라 게임 AI로 싸우며(지면 난수를 바꿔 다섯 번까지) 유관장 레벨과 유비의 행동을 낸다
- 테스트: stage_level_test.go·coalition_test.go·story_test.go 기대 레벨, campaign_content_test.go 화계서는 유비가 참, damage_pct_test.go 도구 경험치
- 측정(`_campaign`, 시드 1~3, B07 기준 Lv12 앞): 고치기 전 관우 14~15 · 장비 11~13 · 유비 7~8 → 고친 뒤 관우 14 · 장비 13~14 · 유비 13~14. 유비는 B01 견고, B03부터 초열을 판마다 2~7번, 콩을 1~7번 씀. 셋 평균이 기준보다 +1.5~2 높음. B07은 고치기 전에도 늘 지던 스테이지

## 2026-10-29 다리 밑으로 둑이 잇고 교각이 서며, 여울은 땅과 물 사이 높이의 돌바닥

- 결정: 낮은 물의 건넘목을 그림으로 잇는다. 다리는 땅 높이 그대로 두되 다리 밑에도 둑(끝은 돌 축대)을 잇고 옆판·교각·난간을 단다. 여울은 땅보다 5px 낮고 물보다 4px 높은, 맑은 얕은 물 아래 돌바닥으로, 땅 쪽에 흙 턱, 아래쪽 물 쪽에 울퉁불퉁한 돌 사이로 물이 흘러내리는 턱, 뒤쪽 물과는 물빛이 번져 섞임 · 이유: 사용자 "물타일이 내려가면서 절벽생긴게, 다리등에는 적용되지 않으니까 좀 어색해", 시안 네 가지 중 "1안이 훨씬 좋은거같아", 여울은 "평지와 강의 중간 정도… 돌이랑 진흙이랑 징검돌다리 이런거 있어서 살짝 솟았다는 느낌", "물 담그기는 냅두고", 첫 구현을 보고 "여울이랑 물이 너무 칼같이 구별", "땅에 가깝게 높아보여", "울퉁불퉁한 돌이 있어서 거기로 물이 흘러내린다는 느낌", "흙탕물처럼 보여서", 강둑 절벽이 여울과 만나는 곳에서 "b가 a를 끊어버리잖아", 층 분해 페이지(https://claude.ai/artifact/6Th8NszPxW4r6uTSDHVwz9)를 보고 "3번이 덮어버리면서", "7번 턱의 높이가 여울의 높이-물이 높이", "11이 밑에가 깍여있어", "위쪽 찍고 그 다음에 아래쪽" · 영향받는 문서: plan-naval-water.md, data-map.md
- `../assets_candidate/tools/gen_banks.py`: `bank_*_stone`·`bank_*_ford`·`ford_*_{grass,soil}`·`ford_back_*`·`ford_bed_0~7`·`bridge_edge_{se,sw}`·`bridge_rail_{nw,ne}`, 옆 칸 여울로 넘어가는 부분은 5px만 남는 강둑 `bank_*_cutford`. `tools/build_extra.py`로 `extra.png`에 묶음
- `internal/gui/field_water.go`: `fordDepth`, `makeBanks`가 다리 칸·여울 칸에도 면을 깖, `bridgeEdges`, 여울 칸에는 배를 띄우지 않음. `internal/gui/field.go`: 여울 칸 `Lift` −5, 다리는 둑 다음에 그림(`bridges`). `internal/gui/field_native.go`: 다리를 `bridges`로. 앞에 여울이 있는 물 칸엔 어두운 선을 긋지 않음, 둑 조각을 먼 칸부터(같은 칸에선 턱 → 절벽 → 선) 그림, 여울 턱은 옆 칸이 땅일 때만 자름, `Field.Layers`(디버그 층 스위치). `internal/gui/field_native.go`: 낮은 물 위에도 여울 쪽 경계 번짐(`content.FordTile`)은 다시 얹음 `internal/gui/field_wade.go`: −5에서도 발이 잠김
- 확인: `_uidemo-vm -ui rivercross`(폭 2칸 강에 다리·여울)와 `-ui rivercross-b07`(B07 맵) 캡처

## 2026-10-29 외길을 지나는 AI 유닛이 한 칸 간격으로 함께 걷는다

- 결정: 클레임 리플레이에서 두 행동이 둘 다 걸어서 지나가기만 하는 칸은, 뒤 행동이 앞 행동 전체가 아니라 앞 유닛이 그 칸을 벗어날 때까지만 기다린다(`Trail`) · 이유: 사용자 "좁은 지형이 있고, 거기에 지나갈 때는 무조건 한번에 1기씩 애니메이션이야? AI 특유의 동시에 전개되는게 갑자기 안되네" — B07 여포군 보병이 3턴부터 움직이며 다리 앞에서 한 기씩 건너는 게 드러남 · 영향받는 문서: presentation-replay.md
- `internal/replay/replay.go`: `Claim`(키, 걷는 칸인지, 머무는 걸음 `In`~`Out`), `Action.walk`(첫 명령이 이동일 때의 길), `Action.Trail`·`Lead`. `Link`가 걷는 칸끼리는 `After` 대신 `Trail`에 출발 지연(걸음 수)을 적음
- `internal/gui/player.go`: 재생 시계 `clock`, 행동별 출발 시각 `started`. `Trail`의 앞 행동이 출발하고 `걸음 × stepTime`이 지나야 출발
- `internal/replay/replay_test.go`: 한 줄로 걷는 셋이 한 걸음씩 뒤따름, 멈춘 자리를 지나가는 행동은 도착 뒤, 싸우는 칸을 지나가는 행동은 끝까지 기다림
- 확인: B07 3턴부터 끝내기를 반복하는 GUI 캡처에서 4턴 동탁군 차례에 기병 둘·셋이 한 칸 간격으로 다리 위를 함께 건넘

## 2026-10-29 동탁 추격전: 제후군은 이벤트 안에서 물러나고, 여포군은 서쪽 끝 세 줄, 여포는 가운데

- 결정: 컷신 단계 `leave`(가장 가까운 가장자리로 걸어가 도주 퇴장)를 두고, B07 제후군의 퇴각을 `ai flee` 대신 이벤트 안의 `leave`로. 여포군은 x 0~2 세 줄, 여포는 가운데 (1,5). 보병은 나오자마자 `assault` · 이유: 사용자 "여포가 나온 후 아군을 이동시키면 한참 메뉴가 안 뜸… 우하단 동맹군이 후퇴하는 모션이 나오더라", "여포가 나타난 후 동맹군이 여포다! 하더니 바로 후퇴하는 모션이 이벤트에 나온 후, 조조군과 유비군만 남아 대화", "여포가 병력들 가운데 있어야", "같이 나온 보병들은 멀뚱멀뚱", "좌상단 끝 3,2,1칸" · 영향받는 문서: logic-battle-event.md, data-scenario-node.md, presentation-replay.md
- 원인: 제후군은 동쪽 끝(구역 2) 바로 옆에 나와 일부가 이미 구역 안에 서 있었고, 도주 유닛의 퇴장(`leaveByFlight`)은 다음 정산, 곧 플레이어의 다음 행동 뒤에 일어났다. 그래서 이동 직후 제후군 열세 명의 퇴장 연출이 끝날 때까지 행동 메뉴가 나오지 않았다
- `internal/core/battle_events.go`: 컷신 단계 `leave` — `leave`가 가장 가까운 가장자리 칸(걸을 수 있는 땅)까지의 길을 내고 HP 0, `fled-` 기록. `internal/gui/cutscene.go`: 그 길을 걸은 뒤 `leaveField`. `internal/content/battle_events.go`·`content.go`: 검증·설명. `internal/cli/play.go`: `[컷신] X 퇴장`
- `assets/scenario/hero/stage07.json`: `lords-and-lubu`의 `ai lords flee`를 `cutscene [[leave lords]]`로. 여포군 스폰을 앞줄 x 2(보병 (2,3) · 기병 (2,4~7) · 보병 (2,8)), 가운데 줄 x 1(보병 (1,3)(1,4) · 여포 (1,5) · 보병 (1,6)(1,7)), 뒷줄 x 0(보병 (0,3)(0,5~7))으로. 화면에서 여포 바로 위 칸 (0,4)는 비워 보병이 여포의 HP 막대·말풍선을 가리지 않게 함. 보병 그룹 `lubu-foot`을 `lubu`에 합치고 `assault`로 나오게 해 `lubu-foot-follows`를 지움. 여포는 그대로 `react` → 4턴 `assault`(`lubu-charges`). 스폰 순서가 기병 → 여포 → 보병이고 여포가 다리 줄(y 5)에 있어, 텍스트 추적에서 4턴에 여포가 보병보다 먼저 다리를 건넘을 확인

## 2026-10-29 여울·평지 지형, 여울에 잠기는 발, 탁군 길은 평지로

- 결정: 땅에 여울(`s`, 강가의 얕게 물이 고인 땅)과 평지(`l`, 초원과 황무지 사이)를 더하고, 물·황무지처럼 경계가 번지게 한다. 여울은 청회색에 늪 수풀, 여울에 선 병력은 발이 잠긴다. 탁군 전투의 황무지 길은 평지로 · 이유: 사용자 "강근처, 약간 축축한 지형", "초원보다는 흙길이지만 황무지만큼 척박하진 않음", "여울을 좀 더 청회색 계열로… 늪지대처럼 수풀", "병력이 들어갔을 때 발쪽이 여울에 잠긴 스프라이트", 시험 화면에 "아주 좋아" · 영향받는 문서: data-map.md, tools-build.md
- `assets/data/game.json`: 땅 `s` 여울·`l` 평지, `Surface`를 층 번호로(물 0, 여울 1, 초원·성벽·성문 2, 평지 3, 황무지·성내·절벽 4). 나무·울타리는 여울·평지에, 마을·주둔지·성은 평지에도 선다
- `assets/data/terrain.json`: 평지는 모든 병종군 배율 1·비용 1, 여울은 기병만 0.9·2(말이 빠짐), 나머지 1·1
- `internal/content/map_graphics.go`: 땅 조각 층을 물·초원·흙 세 층 고정 표에서 층 목록(`groundSets`)으로 — 조각마다 가장 높은 꽉 찬 층을 바탕으로 그 위 층들의 경계를 얹음
- `tools/build_ground_tiles.py`(새 파일): 여울(70~84)·평지(86~100) 경계 조각을 `tileset.png`에 추가. 경계 모양과 음영은 물가(풀→물)·흙길(흙→풀) 조각에서 빌려 이음이 기존 땅과 같고, 여울은 얕은 물빛 청회색에 물 반짝임·진흙 점
- `../assets_candidate/tools/gen_scenery.py`: 여울 늪 수풀 네 종(갈대 덤불·부들·사초·가는 갈대, 아스키 도트), 여울·평지 장식 묶음과 밀도. `internal/scenemap/scenery.go`: `s`는 ford, `l`은 plain 장식, 늪 수풀은 모여 남
- `internal/gui/field_wade.go`(새 파일), `field.go`, `player.go`, `field_render.go`: 여울 칸의 병력은 0.2초에 걸쳐 잠김. 유닛을 따로 그린 판에서 수면선(보병 5px, 기병 8px) 아래를 물빛으로 물들이고 반쯤 비치게 하며, 수면선에 물결 고리(뒤 반은 유닛 뒤, 앞 반은 앞, 걸을 때 빨리 퍼짐), 그림자는 옅게. 새 스프라이트 없이 모든 병종·8방향에 맞음
- `internal/gui/uidemo_wading.go`·`uidemo_terrainmix.go`(새 데모): 여울을 걸어 드나드는 장수 둘과 8방향 보병·기병 줄 / 여울·평지가 다른 땅·성벽·절벽·나무·마을·울타리와 맞붙는 견본 20개
- `internal/gui/hud.go` 미니맵 색, `internal/cli/ascii.go`·`tools/mapgen/stage_ascii.py` 배치 글자
- `assets/scenario/hero/maps/map01.json`, `tools/mapgen/layouts/hero/stage01.txt`: 탁군의 황무지 28칸(가운데 길)을 평지로

## 2026-10-29 1장 상인 한 칸 성문 쪽으로

- `assets/scenario/hero/stage01.json`, `tools/mapgen/layouts/hero/stage01.txt`: 장세평 (7,5)→(7,6), 소쌍 (8,5)→(8,6) — 사용자 "1탄 난이도를 낮추려고 상인을 성과 가깝게 한 칸씩 좌하로". 등무와 한 칸 벌어지고 성문까지 한 칸 줄어듦. `_balance -seeds 20`: rush 11/20 → 15/20(유비 퇴각 9 → 5), ai 20/20 그대로, 두 방식 모두 상인은 전후 한 번도 쓰러지지 않음.
- `cmd/_balance/main.go`: 퇴각 집계에 AI 아군(상인·수비대)이 쓰러진 것도 `npc:` 접두어로 넣음(성문으로 빠져나간 `flight`는 뺌) — 호위 대상이 쓰러지는지 볼 수단이 없었음.

## 2026-10-29 전투 목표 안내

- `internal/core/goal_marks.go`(새 파일, `Engine.GoalMarks`·`DuelMarks`): 승리·패배 조건에서 표시할 유닛·지역을 뽑음 — `defeated`는 그 유닛, `at`은 지역과(아군이면) 그 유닛, 군주는 늘 패배 쪽, `flag`·`round`가 아직이면 `Pending`. 남은 일기토의 장수(대신 나설 `Supports` 포함)와 그 묶음 번호 — 사용자 "특정 위치 이동, 특정 세력 전멸이 뭔지 인식이 안 됨", "장비랑 등무가 싸우는지 정원지랑 싸우는지 헷갈림".
- `internal/content/content.go`(`Stage.DuelGroups`, 테스트 `duel_groups_test.go`): 장수를 공유하는 대진을 한 묶음으로 — 사용자 "한 장수가 여럿이랑 걸리면 같은 색".
- `internal/gui/field_goals.go`(새 파일), `field.go`: 바닥 색칠 뒤·지형물과 유닛 앞에 초록 실선(승리, 칸 크기)·빨강 실선(패배, 작게)·묶음 색 점선(일기토, 그 사이) 마름모와 지역 테두리, 미충족 목표는 흐리게. 일기토 색은 초록·빨강과 먼 다섯 색을 돌려 씀 — 사용자 안(겹친 유닛은 큰 초록·작은 빨강, 표시는 배경 타일 쪽 발밑, 일기토는 좀 작게, 먼 색). 조건 줄에 올리면 밝아지는 연결은 "정 필요하면 나중에"로 뺌.
- `internal/gui/game.go`(`speedButton`·`openObjective`), `hud_panel.go`, `windows.go`: 속도 버튼 오른쪽 `전투 목표` 버튼이 옛 `작전 개요` 모달(이름을 `전투 목표`로)을 염. 모달 아래에 `목표 안내` 토글(켜지면 금빛으로 눌림)과 `확인`, 아무 데나 클릭해 닫던 것은 확인으로만 — 사용자 "그냥 '목표'라고 쓰니 투박", 토글을 모달 안에 두자는 안. 일기토 줄 앞에 그 색의 점선 마름모. `internal/storage/storage.go`(`NoGoalGuide`): 기본 켜짐, 설정에 저장. `scene.go`: 장면은 안내를 지움.
- `internal/gui/windows.go`(`objectiveDuels`): 일기토 줄에 대신 나설 장수(`Supports`)도 `장비·관우·유비 대 여포`처럼 함께 — 사용자 "호로관은 관우 대 여포, 유비 대 여포도 있는데 전투 목표에 안 나옴".
- `internal/gui/uidemo_goals.go`(새 파일): 표시 중심으로 카메라를 맞추고 100프레임에 모달을 열어 150프레임에 안내를 끄는 데모. `docs/presentation-ui.md`·`presentation-replay.md`: 설명.

## 2026-10-29 5장 주막 조조 사연·관문 대사

- `assets/scenario/hero/story05.json`: 주막 c05-c6~c05-c8을 동탁의 폐립·처형·약탈·궁녀 희롱·도굴로, c05-c8b("칼을 품고 그자를 찾아갔으나…… 실패했소")·c05-c8c(관문마다 붙은 방 → 짚신) 추가, 옛 "벼슬을 내리겠다" 줄은 뺌 — 조조가 쫓기는 몸임을 S#3에서 밝히라는 사용자 요청(연의의 칼 품은 암살 시도).
- `assets/scenario/hero/story05.json`: 관문 나레이션 c05-d1·c05-d2·c05-d5를 지우고 관리(official)·유비의 범양 대화 c05-d1~d1d, 관리의 "지나가시오" c05-d2로 — 지문을 나레이션으로 두지 않음(사용자 승낙 대본).
- `assets/scenes/ch05.json` `c05-inn`·`c05-gate`, `ascii/c05-gate.txt`: 일행이 동쪽 길에서 걸어와 방문 앞에서 조조가 삿갓을 눌러씀, 관리 놀람(!), 유비·관리의 장날 말풍선 사이 조조가 관리 곁을 지나 문 안으로, 일행이 문을 지나 서쪽 길을 걷다 이정표(`Prop` milestone) 앞에 멈춤, 관문 병사 둘.

## 2026-10-28 주막 이벤트 뒤 바로 관문

- `internal/content/content.go`(`Node.Leave`), `internal/core/engine.go`(`back`), `internal/content/explore.go`(검사): `back` 노드에 `Leave`를 두면 탐험을 마치고 탐험 노드 다음으로 이야기가 이어진다 — 탐험은 출진(`Sortie`)으로만 끝났는데, 사용자가 주막 이벤트가 끝나면 바로 관문으로 가길 원함.
- `assets/scenario/hero/story05.json` `c05-c-back`: `Leave`. `explore05_town.json`: 관우의 "그만 쉬시겠습니까?"(`Sortie`)를 뺌 — 승낙 안 된 줄.
- `docs/presentation-explore.md`: `Leave` 설명, 5장 흐름.

## 2026-10-28 전투맵 성문을 마당형으로, 관문은 열린 성문으로, 성벽 뒤 유닛은 30%로

- 결정: 전투맵 성문을 옛 관문의 옹성 구성(바깥 문 → 담 두른 마당 → 안쪽 문)으로 다시 그려 닫힌 성문과 열린 성문 둘 다 이 그림으로, 관문(`p`)은 열린 성문과 같은 그림으로 한다. 성벽·성문 뒤 유닛은 30%로 비친다 · 이유: 사용자 "관문이랑 성문이랑 사실상 같은 것", 옛 관문은 높이·색·느낌이 성벽과 달랐고, 문루 지붕 시안은 성문 칸의 유닛을 가렸다. 시안 셋 중 "붉은 기둥 네 개와 검은 평판" 안을 엇갈리지 않게 맞춰 고름, "문을 타일이 허용하는 거의 최대로", "디자인 딱 좋아". 반투명은 끄고 보니 "병사 30, 원래꺼 70 정도로" · 영향받는 문서: data-map.md, tools-build.md
- `../assets_candidate/tools/gen_pixel_kit.py`: `battle_gate(orient, closed)` — 양옆 담, 앞뒤 문 담에 마당 폭 거의 끝까지 넓은 아치(높이 13px), 문 위 성벽에 붉은 기둥 넷과 검은 평판. 닫힌 것은 문짝 두 장이 아치를 막고 열린 것은 마당 양옆 담에 붙음. 우진각 지붕 문루 삭제. `cut`이 칸 중심선(u+v=2) 뒤를 조각 0, 앞을 조각 3으로 — 작은 칸으로 자르면 유닛과 같은 깊이인 옆 조각이 앞 문 담을 유닛 발밑에 깔았다
- `internal/gui/field_native.go`: 관문(`g`)과 열린 성문을 `gatehouse_open_*`로 그리고 그 아래 성 안 바닥, 옛 `sites.png`의 `gate_u`·`gate_v`는 쓰지 않음. 성벽 조각은 셋 다(닫힘·열림·관문)를 이어지는 벽으로 봄(`sameBlock`) — 열린 성문 옆 성벽이 끝면 테두리를 그려 세로 선이 생겼다
- `internal/gui/field.go`: 성벽·성문 조각(`drawItem.hides`)이 유닛을 덮으면 유닛을 30%로 덧그림(나무·집은 50%), `drawUnit`이 투명도를 받음. 반투명은 유닛 단위라 50%가 성문 담 위로도 비쳤다
- `assets/scenario/hero/maps/map01.json`·`stage01.json`: 탁군 관문 두 칸 → (7,10) 한 칸, 상인이 피하는 구역도 한 칸 — 성문 둘이 나란히 있어 어색했다
- `assets/scenario/hero/maps/map04.json`: 팽성 성문 (15,11)을 열린 상태로 — 닫힌 성문 위에 도겸이 서 있었고, "적이 성 안에 들어옴" 패배 조건이 일어날 수 없었다
- 시도 후 거절: 성(`o`) 칸을 성벽 안이면 관청, 들판이면 네 방향 문의 작은 성으로 — "성 별로야, 관청도 너무 높고 뾰족해". 성은 옛 그림 그대로

## 2026-10-28 전투맵 성벽·성문과 실내 벽·바닥을 2:1 도트로 (스킬 pixel-iso-kit)

결정 · 장면 성벽(10-24)과 같은 방식 — 칸 단위 상자의 면에 아스키 도트 무늬를 놓아 가로 2·세로 1로 쌓는 렌더 — 으로 전투맵 성벽 16종·성문, 실내 벽 3종·바닥 4종을 다시 그린다. 성문은 작은 칸마다 서던 작은 집 네 채 대신 게임 칸 하나를 덮는 문루 하나를 작은 칸 넷으로 자른다 · 이유: 사용자 "훨씬 깨끗하다. 적용하고 이거 스킬로 만들어죠" · 영향받는 문서: tools-build.md
- `../assets_candidate/tools/gen_pixel_kit.py`(새 파일): `gen_pixel_castle.py`의 렌더러로 전투 성벽 `wall_clean_00..15`(높이 16px, 트인 면에 성가퀴, 위 길에 판석, 닫힌 면·그 사이 대각선 이웃을 문맥으로 그려 이음에 잉크 점 없음), 성문 `gatehouse_closed_{u,v}_{0..3}`(아치·닫힌 문·우진각 지붕, 작은 칸 위치 du+2dv), 실내 벽 `wall_{plaster,lacquer,canvas}_{nw,ne}`(높이 34px), 바닥 `floor_{wood,carpet,palace,tent}`(64×32, 도트 하나가 화소 하나). `--compare`로 지금 그림과 나란히, `--write`로 tiles에. 실내 벽·바닥은 props.png와 같은 이름이라 extra.png가 덮음
- `internal/gui/field_native.go`: `gateSprite`가 게임 칸의 이웃으로 성벽 방향을 정하고 칸 안 위치로 조각을 고름 — 작은 칸 이웃으로 정하면 v 방향 성문의 한쪽 조각이 옆 성문 칸을 성벽으로 보아 u로 잘못 골랐음
- `internal/gui/field_state_test.go`: 성문 그림 이름
- `../assets_candidate/tools/gen_walls.py`·`gen_gatehouse.py` 삭제, `build_all.py`·`viewer_template.html`(성문 C 시연)에서 뺌, 옛 `gatehouse_closed_{u,v}`·`gatehouse_floor_{u,v}` 삭제 — 새 그림을 덮어쓰지 않게
- `assets/graphics/map/extra.png`·`index.json`: `build_extra.py`로 다시 묶음
- `.claude/skills/pixel-iso-kit`(새 스킬): 방법·문맥 몸체·자르기·비교·적용 순서

## 2026-10-28 동탁 추격전 조정

- 결정: B07 조조군 일반병을 줄이고(장수 다섯은 그대로), 여포를 `boss`에서 `commander`로, 여포군을 기병 앞줄 → 여포 → 보병 뒷줄로 세워 한 칸 다리를 줄지어 건너오게 한다 · 이유: 사용자 "조조군이 너무 많다, 장수는 두고 병사를 줄여", "여포 등장 뒤의 다리가 두 칸, 한 칸으로", "여포 병사 조금 줄여", "여포는 대장 직급 유지, 기병 앞줄·여포·보병 뒷줄로, 여포가 먼저 돌진하지 않게" · 영향받는 문서: fullstory.md
- `assets/scenario/hero/stage07.json`: 조조군 일반병 여섯 → 셋(보병 (15,4)(15,6)·궁병 (16,5), x=16 줄의 보병 둘·궁병 하나를 뺌) — 동맹군이 후미를 다 가져가 주력 몫이 없었다.
- `assets/scenario/hero/stage07.json`: 여포 `Rank` `boss` → `commander`(Lv15 스테이지에서 Lv23 → Lv19, 주력 Lv15). 레벨 표(3절)의 '거물'에서 벗어남 — 사용자가 "대장" 직급을 원했고, 이 전투는 여포를 이기는 길이 아니라 물러나는 전투라 L+8은 한 대에 관우 HP의 60%를 깎았다. 일기토 둘(하후돈 패배·장비 무승부)은 결과가 정해져 있어 레벨과 무관하게 그대로다.
- `assets/scenario/hero/stage07.json`: 여포 원군 경기병 여덟 → 기병 넷 + 보병 열하나. 앞줄 기병 (5,3~6), 그 뒤 줄에 여포 (4,3)과 보병 다섯 (4,4~8), 맨 뒷줄 보병 여섯 (3,3~8), 모두 `SE` — 사용자 "여포 줄에 보병 다섯, 뒷줄 보병을 여섯으로". 서쪽 둑은 x 0~2가 y 4~7 네 칸뿐이라 진형을 x 3~5로 옮김. 여포를 줄 가운데 (4,5)에 두면 뒷줄 (3,4)의 보병이 화면에서 여포 바로 위에 겹쳐 HP 막대가 여포 머리를 가리고 말풍선이 보병을 가리켰다 — 여포를 줄의 북쪽 끝 (4,3)에 두어 그 칸 (3,2)가 나무가 되게 함. 스폰 순서는 기병 → 여포 → 보병(같은 진영은 스폰 순서대로 움직인다). 여포와 보병(그룹 `lubu-foot`)은 `react`로 나와 3턴에는 기병만 달려오고, `lubu-charges`(`flag:flag-b04-lubu`, `round>=4`)가 기병·여포(그룹 `lubu`)를, `lubu-foot-follows`(`round>=5`)가 보병을 `assault`로 — 보병을 여포와 같은 턴에 풀면 여포가 다리 앞에서 멈춘 사이 보병이 다리에 먼저 올라 여포를 가로막았다. 텍스트 추적으로 4~6턴 내내 기병 → 여포 → 보병 순으로 다리를 건넘을 확인.
- `tools/mapgen/layouts/hero/map07.txt`, `assets/scenario/hero/maps/map07.json`(`mapgen.py`로 다시 만듦): 서쪽 강의 다리 (7~8,5~6) 두 줄 → (7~8,5) 한 줄, (7~8,6)은 물. 이 칸을 가리키는 구역·이벤트 좌표는 없다.
- `assets/scenario/hero/stage07.json`: `Night: true`, `Lights` 횃불 셋 — 다리 양쪽 머리 (6,5)(9,5)와 동쪽 연합 진영 (27,7) — 사용자 "앞 이야기가 계속 밤이니 밤 전투로". 그림만 바뀌고 규칙은 같다. 유닛마다 작은 빛이 있어 양 군이 보이고, 다리 머리의 횃불이 여포군이 건너올 한 칸 다리를 밝힌다.
- `tools/mapgen/layouts/hero/stage07.txt`: `stage_ascii.py dump B07`로 다시 찍음(횃불 `Trc` 포함).
- `assets/data/terrain.json`: 기병 무리(경기병·중기병·궁기병·노기병·친위대·전차대)의 다리(`b`) 배율 1.1 → 1.0 — 사용자 요청. 다리가 있는 전투맵은 B07(2칸)과 B10 계교(2×2)뿐이라 B10의 다리 위 기병(백마의종·원소 기병 양쪽)이 10% 약해진다.
- 측정(Lv15, 10~20 시드): `_balance` rush 0/10 · ai 0/10(전·후 같음 — 두 플레이어 모두 동쪽 끝으로 물러나지 않고 끝까지 싸워 이 전투에는 맞지 않는 잣대). 임시 도구로 "여포가 나온 뒤 N라운드부터 동쪽으로 물러나는" 플레이어를 돌린 승률: 4라운드 10/10 → 20/20, 5라운드 5/10 → 15/20, 6라운드 2/10 → 8/20(앞은 바꾸기 전). 조조군 병사를 둘까지 줄이면 4라운드 퇴각도 18/20으로 떨어진다(서영 Lv19의 치명타 두 번에 유비가 쓰러지는 판) — 그래서 셋에서 멈춤. 보병 아홉을 더한 뒤(20 시드): 3라운드 20/20, 4라운드 20/20, 5라운드 15/20, 6라운드 7/20 — 보병은 다리 뒤에 줄을 서서 퇴각하는 쪽에 거의 닿지 않는다.
- `assets/scenario/hero/stage06.json`: 호로관 여포 `Rank` `boss` → `commander`(Lv13 스테이지에서 Lv20 → Lv16) — 사용자 "호로관 여포도 대장으로". 레벨 표의 '거물'에서 벗어남(같은 이유). `_balance` 10 시드: rush 2/10 · ai 5/10, 바꾸기 전과 같음 — 진 판은 여포에 닿기 전 진채·서량 기병에서 무너진다. 목순·방열 일기토와 삼영전(`hulao-brothers`)은 그대로 열리고 삼영전 뒤 여포가 퇴각해 승리함을 확인.
- `tools/mapgen/layouts/hero/stage06.txt`: `stage_ascii.py dump B06`로 다시 찍음.
- `internal/gui/events.go`: 이벤트로 나타난 유닛의 기록 줄 — 아군 편이 아니면 "○○ 등장"(CLI와 같은 말), 아군 편은 그대로 "○○ 동맹군 합류". 적 원군도 "동맹군 합류"로 찍혔다(B07 여포군). `internal/gui/battle_log_test.go`: `TestUnitArrivalLogNamesTheSide`.
- B10 다리 위 기병 10% 약화(위 `terrain.json`)는 사용자가 받아들임.

## 2026-10-28 7장 낙양이 타는 밤 대본

- 결정: 7장 S#1~S#6을 밤으로 잇고, 제후들은 여포가 무서워 추격을 꺼리고, 조조가 조용히 나간 뒤 유비가 따라 나와 자청한다. 승전 술자리는 대화창 없이 말풍선으로, 진영에는 보물 소문이 돈다 · 이유: 사용자 7장 설계("여포를 보고 겁난 연합군이 추격을 꺼려", "삼형제도 같이 쫓겠습니다", "동탁추격전 직전은 밤", "술자리는 말풍선 식으로") · 영향받는 문서: fullstory.md(7장, 먼저 고침)
- `assets/scenario/hero/story07.json`: 나레이션 노드 c07-a1(옛)·a2~a5·b5·b7·c2·c6·d4·e1을 지우고, S#1은 조조의 "(잔을 내려놓으며) ……." 한 줄로, S#3에 원소·원술의 여포 걱정과 조조의 두 번째 설득·원소 "오늘은 그만합시다"(c07-c4a·c4b), S#4는 유비의 자청·장비의 병력 걱정·조조 두 줄·장비·관우(c07-d3a·d6) — 지문을 대사·연출로
- `assets/scenes/ch07.json`: c07-start는 원소·원술·교모·한복·공융·장비·관우의 말풍선과 조조의 "…"로, c07-out·c07-out2는 맹주 막사 앞(조조·유비가 막사 문에서 걸어 나옴, 전령은 동쪽 길에서 달려옴, 조조는 서쪽 길로 떠나고 형제는 "?"), c07-council은 조조·유비가 문으로 들어오고 제후들 웅성임, c07-march는 밤 — 사람은 걸어 들고 나게
- `assets/scenario/hero/story07.json`·`assets/scenes/ch07.json` c07-start: S#1 자리표시 줄 "(잔을 내려놓으며) ……"를 승낙받은 대본으로 — 말풍선 뒤 공손찬이 자리에서 일어나 삼형제에게 걸어와 두 마디, 장비의 "검은 놈으로 주슈", 관우가 잔을 들고(동작), 조조가 자리에서 걸어와 유비에게 잔을 권하고 "바람이나 쐽시다". 조조 자리를 (7,1)로 옮기고 하후돈은 그 뒤 (8,0), 삼형제는 (9,6)(10,6)(9,7), 공손찬은 (7,5)에 앉힘 — 걸어오는 길이 탁자·사람에 막히지 않게
- `assets/scenario/hero/explore07.json`: 진영을 밤("반동탁 연합 · 진영, 밤", `Time` night)으로, 보물 소문(흘리며 간다·무기를 버렸다·천자의 보물·조조가 혼자 차지하러 갔다), 원술 진영 병사·맹주 막사 위병·순찰병·조조 진영 남은 병사(조련 동작 뺌)·교모·공융·공손찬·원소군 병졸·장비·관우 출진 말 — 조조가 흘린 소문이 진영을 움직이는 밤

## 2026-10-28 5장 고을 탐험·주막·맹주의 막사 대사

- 결정: 5장 소문 나레이션(S#2)을 작은 고을 탐험으로, 주막(S#3)·맹주의 막사(S#6·S#7)의 나레이션을 대사·연출·장면 전환으로 바꾼다. 장면이 바뀔 때 앞 장면이 어두워진다 · 이유: 사용자 승낙 대본(fullstory.md 5장 S#2·S#3·S#6·S#7), "지문이 나레이션이 되어 버렸다", "손견이 나가자마자 전령이 오는 게 광속 같다, 페이드" · 영향받는 문서: fullstory.md, presentation-scene.md, presentation-explore.md
- `internal/gui/scene.go`·`scenario.go`: `scene.leaving`과 `nextNode` — 다음 노드가 다른 장면을 열면 지금 장면을 0.5초 동안 검게 어둡게 한 뒤 넘어간다(새 장면은 전처럼 검은 화면에서 밝아진다). 탐험·전투로 넘어갈 때는 그대로 — 손견이 나간 뒤 며칠 뒤 장면이 바로 붙어 보였다.
- `assets/graphics/maps/S_road_town.json`(새 파일), `index.json` `maps`, `plan/draft_maps/road_town/gen.py`(새 파일): 낙양 가는 길의 작은 고을 — 사용자 "고을맵은 새로 작은걸로".
- `assets/scenario/hero/explore05_town.json`(새 파일): 고을(소문 다섯, 노인은 이벤트로 `c05-hejin`, 장비의 하진 소문 뒤 대사, 관우, 행인·장꾼 혼잣말)과 주막(주인 상점, 삿갓 쓴 사내 = 조조 이벤트, 이벤트 뒤 관우 `Sortie` "그만 쉬시겠습니까?"). 주막 앞 아이는 아이 그림이 없어 주막 머슴으로 — 탐험은 출진으로만 끝나서 관문으로 가는 길을 관우의 `Sortie`로 둠.
- `assets/scenario/hero/story05.json`: `c05-rumor`·`c05-b1~b5`(소문 나레이션)와 본문의 `c05-inn`을 탐험 노드 `c05-walk-town`(Opening `c05-e-town`)으로, 주막은 `Events`(`c05-e-town`·`c05-e-elder`·`c05-inn`)로. 주막의 나레이션 `c05-c1`·`c12`·`c17`을 빼고 `c05-c5`(삿갓을 벗으며)·`c17`(먼저 눕겠소)·`c17b` 주인·`c20` 장비를 대사로. 맹주의 막사: 조조의 귀띔 `c05-f1·f1b·f1c`, 유비 `f3` "그렇군요. 알겠습니다.", 공융과 통성명 `f3a~f3c`, 나레이션 `f7`·`f11`·`f16`·`f21`·`f24`·`f28` 삭제, `f16` 조조 "자, 자, 공로. 고정하시오.", 화웅 급보 `f21`·원소 `f21a`·손견 자청 `f22`·원소의 명 `f22a`·보급 `f22b`, 새 장면 노드 `c05-council2`("며칠 뒤 · 맹주의 막사").
- `assets/data/characters_story.json`: 대사용 `innkeeper`(주인), `town_elder`(노인).
- `assets/scenes/ch05.json`: `c05-rumor` 삭제, `c05-e-town`(형제가 동쪽 길에서 걸어 들어옴), `c05-e-elder`, `c05-inn`(유비가 사내 앞에 서고 장비·관우가 문에서 따라 들어옴, 삿갓 쓴 사내를 조조로 바꿔 세움, 조조가 일어나 안쪽 방으로 걸어 나감), `c05-council`(조조와 형제가 입구에서 귀띔을 나눈 뒤 조조는 자리로, 원술이 잔을 놓고, 장비가 일어서려 하고, 전령, 손견이 걸어 나감), `c05-council2`(전령, 제후들의 웅성임, 유비가 한 걸음 나섬). `assets/scenes/ascii/c05-*.txt`: 다시 찍음(`c05-inn`은 탐험 칸 자리라 그림 없음).
- `assets/scenario/hero/story05.json`·`assets/scenes/ch05.json`·`assets/scenes/ascii/c05-start.txt`: 연합 진영 출진 뒤의 `c05-start`(`c05-n1` 나레이션, `c05-s1` 유비)를 지워 출진이 바로 사수관 출전 준비로 — 사용자 "불필요한 장면". 손견군 퇴각과 서량 기병 추격은 B05 개전 컷신이 이미 보인다.
- `docs/fullstory.md`: 5장 S#2의 주막 앞 아이 → 주막 머슴.

## 2026-10-28 팽성 전투 수레 추격

- 결정: 장순과 오환 기병을 북서쪽으로 옮기고, 동쪽 들의 수레가 장순 쪽 북서 모퉁이로 달아나게, 장순은 혼자 다른 시트·색으로, 곁에 `hold` 호위, 공손찬은 남서쪽에서 · 이유: 사용자 "수레 되찾기가 너무 어려움", "유비가 포위를 각오하고 북쪽으로 바로 올라가야", "장순이 일반 기병과 구분이 안 됨", "장순이 공손찬 등장 위치와 가까워졌으니 공손찬은 남서쪽에서" · 영향받는 문서: fullstory.md
- `assets/scenario/hero/stage04.json`: 장순 (9,2) → (3,2), 호위 기병 셋 `hold`(그룹 `guards`, (4,2)(3,3)(2,3), `SE`), 오환 기병 여섯(모두 `assault`) → 다섯: `assault` 둘 (7,5)(6,7)과 수레 길목의 `react` 셋 (9,2)(11,4)(8,4). 약탈 수레 셋(16~18,7~8) → 둘(17,4)(17,6), `Facing` `NW`. 구역 2 "북쪽 끝"(y=0 한 줄) → "북서쪽 퇴로" (0~1,0~1). 공손찬 3턴 등장 (0,1)(0,0)(1,2) `SE` → (0,13)(0,12)(1,14) `NE`(장순 쪽). 개전 대사: 장순 "수레는 이리로 몰고 와라. 기병은 성문을 들이쳐라!", 유비 "장순에게 닿기 전에 막아야 하네!" — 수레가 장순 쪽으로 가니 유비가 곧장 북쪽으로 올라가 기병 사이로 들어가야 막을 수 있다. 수레 둘·`react` 기병으로 한꺼번에 붙는 수를 줄여 되찾기는 쉬워지되 길목의 기병이 긴장을 남긴다.
  측정(10 시드, Lv9): `ai` 10/10 승(이전 8/10), 수레 둘을 모두 되찾음 0/10(게임 AI는 장순을 먼저 노림, 한 대 9/10). 관우·장비가 수레만 쫓는 플레이(임시 도구) 9/10 승·되찾기 10/10, 셋 다 쫓으면 10/10 승·10/10. `rush` 2/10(이전 1/10, B04는 rush 기준 밖 — 유비가 맨 앞에서 기병에 에워싸여 퇴각).
- `assets/data/characters_story.json`: 장순 `Look.Sprite` `heavy_cavalry`(마갑 두른 기존 시트), `Palette` 검은 말(`horseSkin` #202026)·붉은 안장·금빛 쇠(`iron` #e0c060, 투구·마갑 판) — 같은 경기병 시트·같은 이민족 보라색이라 호위·일반 기병과 구별이 안 됐다. 새 그림 없이 화웅(`Sprite: cavalry`)처럼 기존 시트와 팔레트로.
- `tools/mapgen/layouts/hero/map04.txt`: 머리 주석의 배치 설명(장순·수레·공손찬 자리)만 고침. 지형은 그대로.
- `tools/mapgen/layouts/hero/stage04.txt`: `stage_ascii.py dump B04`로 다시 찍음.
- `docs/fullstory.md`: 팽성 전투의 맵·NPC·적·흐름 줄을 새 배치에 맞춤(공손찬 남서쪽, 수레 둘이 북서 모퉁이로, 장순의 외형).

## 2026-10-28 관문 장면 넓힘

- `assets/graphics/maps/S_checkpoint.json`: 두 절벽 사이 골짜기를 작은 칸 13줄에서 28줄로 넓힘(남쪽 절벽을 v=30부터로 내리고 `size` 12×8 → 12×15), 성벽 줄을 새 남쪽 절벽까지 늘이고(v 2~29), 넓어진 풀밭에 나무·덤불 일곱 — 앞 절벽(높이 146px)의 윗면이 골짜기 안 사람을 덮어 `c05-gate`의 조조·관우·장비가 반투명으로 보였다(사용자 지적).
- `assets/scenes/ascii/c05-gate.txt`: 넓어진 맵으로 다시 찍음. 배우 자리는 그대로.

## 2026-10-28 5장 연합 진영 사람들

- `assets/scenario/hero/explore05.json`: 연합 진영에 원소·교모·한복·원술·하후돈·조홍·무안국·공손찬과 원소군·원술 진영·북해·하내·상당 병사, 손견 진영 부상병, 백마 기병을 세우고, 말이 없던 맹주 막사 위병·순찰병·조조군 병사·장터 손님에게 대사를 줌 — 진영이 넓은데 사람이 없다는 사용자 지적. 술판·비방은 줄이고 화웅·사수관·전장 이야기로(사용자 요청).
- `docs/fullstory.md` 5장 S#7 탐험 목록: 같은 대사.
- `assets/scenario/hero/explore06.json`, `docs/fullstory.md` 6장 S#4: 6장 진영에 교모·한복·무안국(5장 큰소리와 짝)·정보·황개·한당·공손찬·조홍과 병사들, 여포·호로관 이야기 — 같은 지적.

## 2026-10-28 단양 전투 아군 진영 이름, 단양 마을·팽성 들판 맵 시안

- `assets/scenario/hero/story04.json`, `assets/scenes/ch04.json`·`ascii/c04-start.txt`: 나레이션 "도겸이 군사를 이끌고 다가온다."(c04-a7)를 지우고, 도겸 일행이 걸어 들어오는 비트를 도겸의 첫 대사 c04-a8로 옮김 — 걸어오는 모습이 보이므로(사용자 결정).
- `assets/scenario/hero/stage03.json`: NPC 진영 이름 "고순·도겸" → "단양병" — 차례 표시에 도겸 이름이 먼저 나와 3턴 등장이 예고되었다(사용자 지적).
- `plan/draft_maps/danyang_village/`(새 폴더): 단양 고순의 마을 세 안(어귀 앞 `dy_gate`, 마을 마당 `dy_square`, 산자락 마을 전체 `dy_whole`)과 `gen.py` — 지금 `S_vil_peace`(6×5)가 좁다는 사용자 지적. 비교 페이지 https://claude.ai/artifact/4sa3t5CVtM2NnsdgFk5C7N
- `plan/draft_maps/pengcheng_field/`(새 폴더): 팽성 싸움 뒤 공손찬과 만나는 들판 두 안(북문 밖 `pc_wall`, 북쪽 언덕 아래 `pc_hills`)과 `gen.py` — 성문 맵 `S_castle_out`이 너무 자주 쓰여 새 맵으로(사용자 요청, 전투 맵의 북동쪽 풀밭).
- `assets/graphics/maps/S_danyang_village.json`(새 파일), `index.json` `maps`: 사용자가 고른 C안(산자락 마을 전체, 16×12) — 절벽 아래 십자 골목·우물·고목 마당, 부서진 집, 남동 목책의 어귀, 개울 낀 동쪽 계곡 길. 마당 앞(남동)의 초가 둘과 문가 평상은 뺐다(마당에 모인 사람을 가렸다).
- `assets/graphics/maps/S_pengcheng_field.json`(새 파일), `index.json` `maps`: 나안을 바탕으로 절벽을 빼고 북동쪽에 구비 도는 강(버드나무·덤불), 가운데는 모양이 제각각인 짓밟힌 흙자리, 되찾은 군량 수레 넷과 부린 자루, 모닥불, 부러진 창·쓰러진 깃발(14×10) — 사용자 "적당한 들판, 가운데가 단조로움, 북동쪽에 강이 구비구비". 원본은 `plan/draft_maps/pengcheng_field/gen.py`의 `pc_field`.
- `assets/scenes/ch04.json` `c04-start`: 맵을 `S_danyang_village`로. 마을 사람 일곱이 마당에서 고순을 둘러싸 웅성이고(Chatter), 유관장은 계곡 길에서 어귀로 걸어 들어와 고순 앞에 선다. 도겸과 서주병 셋은 같은 길로 맵 밖에서 들어와 어귀 안쪽에 서고, 유관장은 그쪽으로 돌아선다.
- `assets/scenes/ch05.json` `c05-reunion`: 맵을 `S_pengcheng_field`로. 도겸·고순·유관장은 수레 곁, 서주병 둘은 수레를 지킨다. 공손찬은 백마기 둘과 남서쪽(맵 밖)에서 말을 타고 들어와(`light_cavalry`, 백마 팔레트) 유비를 알아본 뒤 말에서 내리고(`gongsunzan_noncombat`), 잔을 나눌 때 도겸 곁으로 간다 — 공손찬이 전투에서 남서쪽으로 들어오게 바뀐 것에 맞춤.
- `assets/scenes/ascii/c04-start.txt`·`c05-reunion.txt`: 다시 찍음. `plan/draft_maps/danyang_village/README.md`·`pengcheng_field/README.md`(새 파일): 고른 안.

## 2026-10-28 낙양 거리·술집·대장군부 회상 다시 연출

- 결정: 3장 낙양 저잣거리를 탁현과 다른 새 맵으로, 장비를 술집에 관우와 함께 앉히고 이야기 뒤 둘이 걸어 나간 뒤 밤이 되게, 대장군부 회상에 하진의 부하를 채우고 하진이 입을 열기 전까지 웅성거리게 · 이유: 사용자 "낙양맵이 탁군이랑 너무 똑같음", "장비가 술집에 관우랑 같이 있는게 더 자연스러울듯", "팡 하고 사라져서 어색함", "조조에게 말을 거니 확 밤이 되는게 어색함. 술집에서 이벤트 후 나오면 밤", "하진의 군영에 사람이 너무 없어서 어색함" · 영향받는 문서: presentation-explore.md, presentation-scene.md
- `internal/content/explore.go`: 지역의 `Times`(`ExploreTime{If, Time}`)와 조건 검사 — 플래그에 따라 시간대가 바뀌는 지역
- `internal/core/explore.go`: `AreaTime` / `internal/gui/explore.go`: 지역을 펼칠 때 `AreaTime`
- `tools/scene_maps/luoyang.py`(새 파일) → `assets/graphics/maps/S_luoyang.json`, `index.json`: 궁성 담·궁문·포석 광장과 대로·버드나무와 등롱·조조의 저택 마당(소나무·괴석)·관아와 방문·기와집 골목·장터·술집(초가 주막 그림)·도구점
- `assets/scenario/hero/explore03.json`: 저잣거리를 `S_luoyang`으로, 출구·방문 자리 새로, 낮에는 장사꾼·손님·행인·선비·수레꾼, 밤에는 순라군. 거리·저택·술집이 `c03-rumor` 뒤로 밤. 장비를 거리에서 술집 관우 맞은편 자리로(둘 다 앉음), 관우에게 말을 걸어도 손님 이야기가 열림
- `assets/scenario/hero/story03.json`: `c03-r9` 해설 "관우와 장비가 먼저 자리를 털고 일어나 술집을 나선다."
- `assets/scenes/ch03.json`: `c03-e-rumor` 유비가 탁자 곁으로 걸어가 손님 쪽을 봄, `c03-r8`에 밤이 되며 관우·장비가 일어섬, `c03-r9`에 장비·관우가 차례로 문까지 걸어 나감. `c03-e-flash` 관리 다섯·무관 넷·호위 둘로 좌석을 채우고(조조는 말석), 첫 줄부터 웅성임·혼잣말, 급보 뒤 단양 이야기로 바뀌고 하진이 말할 때 그침
- `internal/gui/uidemo_explore.go`: 비트가 재생되는 동안 대사를 넘기지 않음(캡처에 걸어 나가는 장면이 보이게)

## 2026-10-28 공격 책략 소모·계수 정리

- 결정: 화·수·지 공격 책략의 MP를 기본 24, 강화·확산 48, 강화+확산 64로 낮추고, 화계만 세던 초열(×1.5→1.0)·업화(×2.25→1.5)를 수·지와 맞춤. 강화+확산 책략(폭염·해일·거암·용)의 계수는 계통마다의 개성으로 그대로 둠 · 이유: 사용자 "데미지가 약한 대신, 크리티컬이면 지형변화를 노리는 식", "초열, 업화만 나머지랑 데미지 맞추면" · 영향받는 문서: logic-traits.md
- `assets/data/skills.json`: 15개 공격 책략의 `Cost`, 초열·업화의 `Coeff`
- `docs/logic-traits.md`: 계통별 계수 설명

## 2026-10-28 책략 치명타와 바닥 흔적

- 결정: 공격 책략도 일반 공격처럼 사기비로 치명타를 굴리고, 치명타가 난 대상 칸에 속성별 흔적을 3라운드 남긴다. 화계 불씨(턴 시작 병력 −10%, 배율은 그대로), 수계 물웅덩이(배율 −0.1), 지계 돌무더기(들어가는 비용 3) — 체력 피해·지형 보정·이동력 중 무엇을 깎을지 책사를 고르게. 상태의 배율은 아래층 값에 더한다(120→110, 80→70). 여울 지형과 원소 피해 ±30%는 넣지 않았다 · 이유: 사용자 "책략도 일반 공격 마냥 사기에 의해 치명타", "체력적 피해냐, 지형보정이냐, 이동력 저하냐를 선택", "-10%를 더했으면 하는거야" · 영향받는 문서: logic-combat.md, data-map.md, presentation-ui.md
- `internal/content/terrain.go`: `State.Factor`(서 있는 병종의 배율에 더함), `Move`가 상태의 `Factor`를 더함, `CritMarks`가 없는 상태를 가리키면 데이터 오류
- `internal/content/content.go`: `Rules.CritMarks`(속성 → 상태)·`CritMarkTurns`
- `assets/data/game.json`, `internal/testdata/mini/game.json`: `CritMarks {fire:e, water:w, earth:r}`, `CritMarkTurns 3`, 불씨 `RestHP` −20→−10·`Then s`·`Grounds gdi`, 새 상태 `w` 물웅덩이(`Factor` −0.1, Look `wet`)·`r` 돌무더기(Look `rubble`)
- `assets/data/terrain.json`, `internal/testdata/mini/terrain.json`: 상태 `e`의 배율 0.8을 지우고 `r`의 비용 3을 모든 병종에
- `internal/core/combat.go`: 책략도 치명타 확률을 굴리고 치명타 면역이 막음, `strike`가 치명타 여부도 돌려줌, 책략 치명타면 `markCell`, `critChance`가 책략의 확정 조건을 봄
- `internal/core/battle_events.go`: `markCell`(놓을 수 있는 칸에만, 이벤트 상태는 덮지 않음, `mark` 이벤트)·`markState`
- `internal/core/api.go`, `types.go`: 미리보기가 공격 책략의 치명 확률도 보임
- `internal/core/crit_marks_test.go`(새 파일), `fire_test.go`, `defense_xp_test.go`, `core_test.go`, `internal/content/terrain_test.go`, `internal/gui/editor_test.go`: 새 규칙과 바뀐 불씨 수치
- `../assets_candidate/tools/gen_ground_marks.py`(새 파일) → `../assets_candidate/tiles/{charred,wet,rubble}_0..4.png`·`tiles.json`, `tools/build_extra.py`로 `assets/graphics/map/extra.png`·`index.json`: 그을린 땅(불씨 밑)·젖은 땅·돌무더기 그림 다섯 가지씩. 번짐은 가로 2 : 세로 1 블러 — 사용자와 시안 7번을 보며 고름(웅덩이·자갈은 거절, 마름모 반듯함 거절, 돌 반 크기와 둘레 어두운 흙)
- `internal/gui/field_state.go`: 흔적 칸마다 그림 하나(칸으로 고른 변형), `markLook`
- `internal/gui/player.go`, `events.go`, `internal/cli/play.go`: `mark` 이벤트를 재생·기록·CLI에 반영
- `internal/gui/uidemo_marks.go`(새 파일): `-ui marks`

## 2026-10-28 탐험에서 성문 밖으로 걸어 나가지 않기

- 결정: 탐험의 걸을 수 있는 칸을 지역의 `At`에서 성문을 지나지 않고 닿는 곳과 성문 통로로 한정한다. 성 밖으로는 성문의 출구로만 나간다 · 이유: 사용자 "탁군 장면에서 유비가 바깥으로 갈 수 있잖아" — 열린 성문 통로가 성벽 줄을 뚫어 성 밖 풀밭까지 걸을 수 있었다(낙양 저잣거리도 같음) · 영향받는 문서: presentation-explore.md
- `internal/scenemap/walk.go`: `Walk`가 성문 통로 칸을 기억하고, `Within(u, v)`가 그 점에서 성문을 지나지 않고 닿는 칸과 성문 통로만 남긴다. `plan_test.go`: `TestWalkWithin`(탁현 성문 통로는 열리고 문 밖·북벽 밖 풀밭은 닫힘)
- `internal/gui/explore.go`: 지역을 펼칠 때 `Within(a.At)`
- `assets/graphics/maps/S_zhuo2.json`: 서쪽 성벽 밖 나무 셋(소나무 둘·활엽수)을 u −4·−3에서 −7로 — 그림자가 오른쪽 아래로 드리워 성벽을 뚫고 성 안 바닥에 비쳤다(사용자 지적)
- `assets/graphics/maps/S_castle_town.json`: 낙양 저잣거리도 같은 자리의 나무 셋을 u −7로 — 같은 그림자
- `assets/scenario/hero/story02.json`: 추정 대화 끝(`c02-z9`)에 "그날 성문으로 들인 중산 상인들이 그대를 찾더이다. 저택에 묵고 있으니 떠나기 전에 들러 보시오.", 뒤 노드를 `c02-z10`·`z11`로. `assets/scenes/ch02.json`: 그 줄에서 유비가 추정 쪽(SE)을 다시 본다. `docs/fullstory.md` S#1 — 사용자 "대화 마지막에 구해준 상인들이 너 부른다더라. 저택으로 가봐라": 관청에서 다음 갈 곳을 바로 알려 준다

## 2026-10-28 무도가 무기 철권갑

- 결정: 무도가 계열(무도가·권사·권성)의 무기 종류 `fist`에 맞는 장비가 하나도 없어 무기 칸이 늘 비었다. 기본 무기들과 같은 급의 `iron_knuckles`(철권갑, 무력 +1, 300냥)를 더하고 대장간에서 팔며 번궁이 처음부터 찬다 · 이유: 사용자 "무도가대용 무기를 만들자"
- `assets/data/equipment.json`: `iron_knuckles`(Type `fist`, Icon `knuckles`)
- `assets/data/shops.json`: 대장간(`weapons`)에 철권갑
- `assets/data/characters_story.json`: 번궁 `Equipment`에 철권갑
- `../tools/spritetool/assets/ver5-ui/settings.json`·`sources/item_knuckles.png`·`pixels.json`, `assets/graphics/ui/ui.png`·`ui.json`: `item_knuckles` — codex 그림(가죽을 감은 주먹에 쇠 덧댐) → `pixelize_icon.py` → `build_effects.py`
- `internal/gui/uidemo_waypoints.go`: 출전 준비 뒤 첫 장수의 장비 창(210)과 무기 고르기(240)까지 보임

## 2026-10-28 장면 이동(검증용 지점 시작)

- 결정: 시작 메뉴에 "장면 이동"을 두어 각 장의 시작과 각 전투를 스크롤 목록으로 고르면 바로 그곳에서 새 게임을 연다. 레벨은 1 + 2×(다음 전투 순번), 아이템·장비는 모두 가진 채, 관우 청룡언월도·장비 장팔사모를 찬다(적토마·방천화극은 아직 여포의 것이라 창고에만) · 이유: 사용자 "스토리, 전투를 검증하기가 어려운데, 편하게 왔다갔다", "모든 아이템은 얻은걸로", "관우는 청룡언월도, 장비는 사모" · 영향받는 문서: logic-campaign.md, data-scenario-node.md
- `internal/content/scenario.go`: `Waypoint`, `Data.Waypoints`(장마다 첫 노드와 전투 노드, 장소는 첫 장면의 `Place` 또는 첫 탐험의 시작 지역 이름) — 목록과 엔진이 같은 지점을 쓰게
- `internal/content/content.go`·`validate.go`: `Campaign.Loadout`과 그 검사 — 엔진에 인물·장비 이름을 두지 않으려고
- `internal/core/waypoint.go`(새 파일), `engine.go`: `NewAt`(앞 이야기를 기본 길로 지나감, 레벨·학습 창, 아이템, `Loadout`), `New`를 `begin`+`enter`로 나누고 `join`·`grant` 처리를 `once`로 뽑아 함께 씀
- `internal/core/waypoint_test.go`(새 파일): 모든 지점이 열리고 저장 복원되는지, 앞 전투 승리·합류, `Loadout`, 없는 지점 거부
- `internal/session/session.go`: `jump` 요청(`Request.Node`) — 새 게임처럼 버릴지 묻고 엔진을 바꿈
- `internal/gui/waypoints.go`(새 파일), `game.go`·`windows.go`: 시작 메뉴 "장면 이동"과 목록 창(휠·끌기로 스크롤, 끌지 않고 놓은 줄로 이동, 줄마다 레벨)
- `internal/gui/scenario.go`: 출전 준비의 "군량 · 도구"가 창 아래를 넘으면 들어가는 줄까지만 보이고 "…" — 아이템을 모두 가지면 넘쳤음
- `internal/gui/uidemo_waypoints.go`(새 파일): `-ui waypoints` — 목록, 끝까지 스크롤, 마지막 전투로 이동해 학습 창과 출전 준비

## 2026-10-28 수전: 낮은 물과 배

- 결정: 전투맵의 물은 한 종류로, 수면을 땅보다 9px 낮게 그리고 좌상·우상 강둑에 흙 절벽을 세운다. 스테이지의 `Boats`가 물을 진입 불가로 둘지 배로 건널지 정하고, 배 전투의 물 칸은 보병류 우대(보병·적병 1·1.1, 궁병·서생 1·1.0, 기병 2·0.9, 병기 불가). 기병은 말 탄 채 긴 배에 탄다. 배는 들린 배 · 이유: 사용자가 시안(https://claude.ai/artifact/NwKVGU8HAq8mZP5UFovE36)을 보고 "느낌 되게 좋다", 얕은물·깊은물 구분 대신 "물은 이것으로 고정", "전투에 설정이 있어서 ... 둘 중 하나만", 배 밑 점선 물결 대신 기존 그림자 생성기로 · 영향받는 문서: plan-naval-water.md(새 문서), data-scenario-node.md, data-map.md, logic-combat.md
- `internal/content/terrain.go`·`content.go`: `Stage.Boats`, `Data.Boats`(병종군 → 물 땅 → 규칙), `Move(group, cell, boats)`가 배 전투에서 `Boats` 규칙을 땅 바로 위 층으로 덧씌움(다리·상태는 그 위라 부서진 다리는 그대로 막힘), `validateTerrain`이 `Boats`의 병종군·물 땅을 검사 — 스테이지 하나의 설정으로 물의 쓰임을 바꾸려고
- `assets/data/terrain.json`: `Boats` 표
- `internal/core/rules.go`·`battle_events.go`·`api.go`, `internal/content/map_document.go`, `internal/gui/editor.go`·`hud.go`: `Move` 호출처에 배 여부를 넘김(`Engine.Boats()`), 저장 검사가 배 전투에서는 물 위 유닛을 허용, `waterNear`가 자기 칸도 봄(배 위에서 물 병법) — 배 전투에서 물 위에 설 수 있게
- `internal/gui/field_water.go`(새 파일): `makeBanks`(물 작은 칸의 NW·NE 변에 땅 이웃이면 강둑 면, 그 쪽 아래 변의 이웃도 땅이면 잘린 면, SE·SW 변에 1px 선), `boat`·`pose`·`drawAfloat`(물 위 유닛을 배 → 병사(걷기 대신 대기 프레임) → 앞 뱃전으로 조립해 출렁이고, 앞쪽 땅 칸의 발자국으로 지운 뒤 캔버스에) — 물을 실제로 내리지 않고 낮아 보이게: 물 텍스처가 이음새 없이 반복되므로 강둑 면만 덮으면 됨
- `internal/gui/field.go`·`field_native.go`·`field_render.go`·`assets.go`·`player.go`·`view.go`: `MapArt.SunkWater`(전투맵만), 물 칸 `Lift` −9(유닛·바·효과가 따라 내려옴), 하이라이트는 땅 높이, 낮은 물에서는 물가 블렌드를 그리지 않음, 강둑을 물 장식 다음에 그림, 배 그림자(배 소품 그림자 + 대기 프레임 그림자), `unitVis.mounted`·`boatAxis`
- `internal/gui/uidemo_naval.go`(새 파일): `-ui naval` — 가장 큰 맵에 강을 칠하고 `Boats`를 켜, 물 위 아군과 강을 건너는 AI를 보임
- `../tools/unit3d/boats3d.py`(새 파일): 들린 배 3D 모델(뱃전이 양 끝으로 휘어 오르고 이물·고물 기둥), 보병용 `boat_{u,v}`·기병용 `boat_l_{u,v}`와 앞 뱃전 `_rim`(그림자 없음), `--review`
- `../assets_candidate/tools/gen_banks.py`(새 파일): 강둑 면 `bank_{nw,ne}_{grass,soil}[_cut]`(9px 흙 절벽, 풀·흙 테두리, 발치 물거품)과 `bank_line_{se,sw}`, `--review`
- `../assets_candidate/tiles/boat*.png`·`bank_*.png`, `tiles.json`, `assets/graphics/map/extra.png`·`index.json`(extra): 위 그림, `build_extra.py`로 다시 묶음
- `internal/content/terrain_test.go`: 배 전투 규칙 시험, 다른 `Move` 시험은 배 없음으로

## 2026-10-28 진영 맵

- 결정: 탐험 진영 셋을 넓게 다시 짓는다. 진영마다 두 안을 실제 형식 2 맵으로 그려 비교 페이지로 보이고, 사용자가 의병 A·노식 B·연합 A를 골랐다 · 지금 진영은 60×60 풀밭 가운데 게임 칸 5×5에 천막 일곱 개뿐이라 초라했고(사용자 지적), 연합군 진영은 제후마다 막사가 있고 들어갈 수 있어야 했다.
- `assets/graphics/maps/S_militia_camp.json`(다시 씀): 탁현 성벽·성문 아래 길가 주둔지 — 모병소, 장비의 훈련장(허수아비 갑옷걸이), 의병 천막과 거적 자리, 삼형제의 막사, 취사, 짓다 만 목책·망루(38×34 작은 칸). 성벽에 붙은 나무는 잘려 보여 뺐다(사용자 지적).
- `assets/graphics/maps/S_luzhi_camp.json`(새 파일): 개울 건너 광종성(닫힌 성문)을 따라 녹각, 전영(방패벽·망루)·중군(노식의 큰 막사)·후영(군량 수레 셋, 사신의 막사, 취사)이 한 줄, 길 하나가 셋을 꿰어 동쪽 끝 탁군으로(64×34) — 출구에서 들어오면 사신과 군량부터 지나치게.
- `assets/graphics/maps/S_coalition_camp.json`(새 파일): 바깥 목책 안 십자 대로, 가운데 맹주의 큰 막사, 제후 진영 여덟(원소군·원술(큰 막사, 군량 수레 넷)·조조(큰 막사, 조련장)·공융·손견(약솥·피 묻은 천)·하내 왕광·상당 장양·공손찬(삼형제 막사)), 종군 상인 거리, 망루(80×72). 진영 사이 길은 세 칸, 문은 모두 큰길 쪽.
- `assets/graphics/maps/S_tent2.json`·`S_tent_lux2.json`·`S_council2.json`(새 파일, `scene_v2.py --copy 2`): 군막·원술의 막사·맹주 회의 막사의 형식 2 사본 — 탐험은 형식 2 맵만 걷기 때문에. 옛 맵은 장면이 그대로 쓴다.
- `assets/graphics/maps/S_army_camp2.json`(지움), `index.json` `maps`: 쓰는 곳이 없어짐(노식·연합 진영이 새 맵으로).
- `assets/scenario/hero/explore01.json`·`explore02.json`·`explore05~07.json`: 진영 지역을 새 맵으로, 사람·출구 자리를 다시 잡고, 막사 출구(`Object` 막사)와 실내 지역(`camp_tent`, `luzhi_tent`, `meng_tent`·`yuanshu_tent`·`cao_tent`·`our_tent`)을 더함. 엑스트라(훈련하는 의병, 노식 막사 위병·순찰병, 맹주 막사 위병, 대로 순찰병, 조조군 조련, 장터 손님)를 더함. 사람은 대본의 진영 자리에(조조는 영채 문, 공융은 북해 진영 문, 원소·원술은 막사 앞). 막사 안 인물·대사는 아직 없음.
- `assets/graphics/maps/S_coalition_camp.json`: 제후 진영 문 옆 세 칸 안의 천막 다섯을 뺌 — 게임 캡처에서 영채 문 앞의 조조가 천막에 겹쳐 보였다.
- `assets/scenes/ch01.json` `c01-sortie`: 정찰병이 대흥산 길(남쪽)에서 달려오고, 형제가 그쪽을 본다. `ch02.json` `c02-e-luzhi`: 맵을 `S_luzhi_camp`로, 사신과 노식이 마주 보고 사신은 동쪽 문으로 나가며 유비는 노식 옆으로. `ch03.json` `c03-start`: 맵을 `S_luzhi_camp`로, 함거와 호송병은 후영 길 위, 형제는 동쪽 문에서 들어온 자리. `assets/scenes/ascii/`: 다시 찍음.
- `plan/draft_maps/camps/`(새 폴더): 고르지 않은 세 안(`militia_b`·`luzhi_a`·`coalition_b`)과 여섯 안을 다시 쓰는 `gen_camps.py`, `README.md` — 사용자가 고르지 않은 안도 지우지 말라고 함.
- `docs/presentation-explore.md`: 1부 탐험 표의 진영 맵과 막사 출구 설명.
- `../tools/unit3d/scene_props3d.py`: 새 소품 `grain_cart`(군량 자루를 싣고 끈으로 묶은 두 바퀴 수레, u 방향)·`grain_cart_v`(같은 모델을 v 방향으로 돌림)·`command_tent`(큰 막사: 기둥 위 천 벽, 용마루 있는 우진각 지붕, 붉은 물결 처마띠, 앞(SW)면에 열어 묶은 문과 두 기둥 차양, 용마루 양끝 깃발) — 사용자 요청으로 노식 진영 사신이 세는 수레·원술의 떠나지 않는 수레와, 맹주·노식·조조처럼 들어가는 막사를 다른 천막과 한눈에 가르기 위해. 3D 모델 → 셀 렌더(기존 소품 경로).
- `../assets_candidate/tiles/grain_cart.png`·`grain_cart_v.png`·`command_tent.png`, `tiles.json`: 위 렌더(50×45, 50×45, 113×102).
- `assets/graphics/map/extra.png`·`index.json`(extra): `build_extra.py`로 다시 묶음.
- `assets/graphics/scene.json` `footprints`: `grain_cart` [-1, -0.55, 2.2, 1.1], `grain_cart_v` [-0.55, -1, 1.1, 2.2], `command_tent` [-1.75, -1.45, 3.5, 2.9](천 벽까지, 문 앞 차양 아래는 걸을 수 있게) — 걷기와 그리는 순서.

## 2026-10-28 1장 주점·도원 대사, 영천 새벽 골목 장면, 노모 도트

결정 · 관우가 주점에 며칠째 있던 설정을 "무섭게 마셔 둘레에 사람이 없다"로 바꾸고, 결의는 유비가 "가족"을 꺼내고 장비가 "진짜 형제"를 제안하는 흐름으로. 영천 불을 끈 뒤 새벽 골목에서 서복의 인사와 화계서 전달을 보이고, 광종으로 돌아가는 동기를 둔다 · 이유: 사용자 "관우가 며칠째 있는건 ... 의병 되기 무서워서 저러는거 같잖아", "불끄고 돌아오니 진영에 노숙(노식)이 있다니", "불이 꺼진 마을을 보여주고, 서복이 감사합니다" · 영향받는 문서: fullstory.md
- `assets/scenario/hero/story01.json`·`explore01.json`·`assets/scenes/ch01.json`: S#1~S#3 대사, 주점·도원 노드 번호를 새로 매기고 연출을 옮김(관우가 일어서고 다시 앉는 자세 추가). 결의 전 관우는 "현덕" + 부드러운 존댓말, 유비는 형제에게 하게체
- `assets/scenario/hero/story02.json`·`assets/scenes/ch02.json`: 새 장면 `c02-dawn`(S_castle_town_burnt, 새벽, 서복·노모·병사). 화계서 지급과 "새벽녘에야 불이 꺼졌다"를 빈 진영 장면에서 이 장면으로 옮김. 조조·하후돈 퇴장은 `c02-e9`로
- 불은 성 안이 아니라 장사성 남동쪽, 유비 진영 가까운 마을에 났다(성 안에 불이 났는데 황보숭이 손견·조조를 치하하는 것은 이상하다는 지적). `story02.json`·`characters_story.json`(서복 소개)·fullstory의 "성 안 민가·골목"을 마을로, `c02-dawn` 지도는 아래 `S_village_burnt`. 서복·노모·병사는 화면 밖에서 걸어 들어오고 걸어 나감
- `story03.json`·`ch03.json`: 3장 S#1을 광종 진영 앞이 아니라 광종으로 돌아가는 길(`S_road`)에서 쉬고 있는 함거와 마주치는 장면으로(연의 2회). 형제가 화면 밖에서 걸어 들어오고, 장비 "저 안에, 스승님 아녀유?" 한 줄 추가, 노드 번호 다시 매김.
- `assets/graphics/maps/S_village_burnt.json`(새 형식 2 맵)·`index.json`: 옛 `S_vil_burnt`(6×5)는 좁고 다닥다닥해서 10×8 불탄 마을을 새로 — 불탄 집 셋, 성한 초가 둘, 흙길·갈림길, 재·물통·우물·울타리·나무. `c02-dawn`에 정리하는 백성 셋(웅성임)을 둠. 유비의 마지막 줄은 "황보 장군께 인사 올리고, 광종 스승님께 돌아가세"(황보숭을 만나는 장면은 생략)
- `internal/gui/scene.go`·`internal/scenes/scenes.go`·`scenario_test.go`: 장면 비트 `Prop: [이름, 배우]` — 놓인 소품이 그 배우를 따라 움직이고 배우가 퇴장하면 함께 사라진다. 3장 함거가 그 자리에서 사라지고 호송병이 형제를 뚫고 지나가던 것을, 형제가 길가로 비키고 함거가 노식과 함께 끌려 나가며 호송병이 뒤따르게 고침
- `tools/doteditor/tools/mounted_kits/commoners.py`: `commoner_oldwoman`(노파) — 긴 치마, 쪽진 흰머리(테두리 없는 덩어리, 뒷모습에서 눈처럼 보이지 않게), 허리 위만 앞으로 꺾는 `hunch`(lean은 무릎부터 몸 전체를 기울여 넘어지는 것처럼 보임), 땅까지 곧은 지팡이, 뒷짐. 노인과는 치마·수염 없음·굽은 허리로 구별
- `tools/doteditor/units/commoner_oldwoman.yaml`, `assets/sprites/commoner_oldwoman.spr`, `internal/sprite/testdata/units/commoner_oldwoman.png`: 새 시트

## 2026-10-28 영천: 조조·손견도 울타리로 걸어가 불을 놓고, 원군은 장수만, 성 안 수비병은 넷

결정 · 개전 재생에서 이벤트로 도착하는 군대의 컷신 걸음·모션이 빠지던 것을 고치고, 조조군·손견군은 장수만, 황보숭군 수비병은 절반으로 · 이유: 사용자 "조조,손견은 가만히 있는데 갑자기 불이 나는 형세라 어색해", "조조,손견군이 너무 많은데, 주요 장수들만 나오고", "황보순군은... 절반 정도로 줄여죠". `_balance` B02 ai 10판은 바꾸기 전과 같음(10/10, 장비 퇴각 5) · 영향받는 문서: fullstory.md
- `internal/gui/cutscene.go`: `walkTimeline`·`cutsceneTimeline`이 유닛을 타임라인을 만들 때가 아니라 각 박자가 올 때 찾음(`onUnit`) — `replayOpening`이 도착 전 군대를 판에서 빼 두므로, 만들 때 찾으면 조조·손견의 이동·공격이 통째로 빠지고 불만 났음
- `assets/scenario/hero/stage02.json`: 조조군 spawn에서 보병·궁병 여섯, 손견군 spawn에서 보병·궁병 여섯을 뺌(조조·하후돈·하후연, 손견·정보·황개·조무만). 성 안 수비병 여덟 중 (8,13)·(8,16)·(9,14)·(9,15) 넷을 뺌 — 황보숭·주준 곁에 둘씩
- `tools/mapgen/layouts/hero/stage02.txt`: 다시 dump
- `docs/fullstory.md`: 영천 NPC 줄에 수비병 넷과 원군 장수 이름

## 2026-10-27 위압을 "줄지 않는 타격"으로, 옛 위압은 급소로

결정 · 청룡언월도의 위압을 "연격·반격·주변 타격이 100%"인 규칙 변경형 특성으로 바꾸고, 빗나감 50% 효과는 이름을 급소로 바꿔 화웅에게 준다 · 이유: 사용자 "청룡언월도는 반격,이연격,사방격,팔방격,청공 등 데미지 100% 미만으로 들어가는걸 전부 100%로", "위압으로 하고, 기존 위압의 이름을 바꾸면? 무게와 위압감으로 어떤 상황에서도 적에게 충분한 피해를 준다", "기존의 위압은 ... 적의 약점을 찌른다는 식", "급소로 하고, 화웅은 급소를 주자". 응사·협동·급소 빗나감은 범위에서 뺌 · 영향받는 문서: logic-combat.md, logic-traits.md
- `assets/data/traits.json`: `intimidate`(위압)의 효과를 `full_share`로, 새 `vital_strike`(급소, `miss_half` 0.5)
- `assets/data/characters.json`: 화웅 `intimidate` → `vital_strike` — 화웅의 효과는 그대로
- `internal/content/vocab.go`: `FxFullShare`. `internal/core/combat.go`: `full_share`면 `attackOn`이 두 번째 타격에 `DoubleShare`를 곱하지 않고, `counterShare`가 1을 주고, `victims`의 주변·뒤 칸(사방격·팔방격·청공·찔러공격)이 상한 없이 1. 찔러공격의 뒤 칸도 같은 `side` 규칙을 쓰므로 함께 1이 됨
- `internal/core/combat_followup_test.go`: `TestFullShareStrikesInFull`, `internal/testdata/mini/traits.json`에 `full_share_t`
- `docs/logic-traits.md`: 고정도의 특성을 위압으로 적어 둔 것은 틀렸음(실제 `keen_edge` 예리). 바로잡음

## 2026-10-27 전원 반격을 설정에서 빼고 규칙으로 고정

결정 · 모든 유닛이 사거리 안의 물리 공격자에게 반격하는 것을 끌 수 없는 기본 규칙으로 한다 · 이유: 사용자 "지금 전원반격이 기본이거든. 전원 반격인걸로 그냥 코드나 그런거 고정해줄레?" · 영향받는 문서: logic-combat.md, data-item.md, presentation-ui.md, system-architecture.md, stage_lv_balance.md
- `assets/data/game.json`, `internal/testdata/mini/game.json`, `internal/content/content.go`: `Rules.PlainCounterShare`(0.5) — 태세·특성 없는 반격 배율을 코드 상수 `counterAllShare`에서 규칙 데이터로 옮김
- `internal/core/combat.go`, `api.go`: `counterShare`가 반격 배율과 투신 여부를 정하고 `counterBack`·`CounterDamage`가 같이 씀. `State.CounterAll`·`SetCounterAll`과 관찰 캐시의 비교를 지움
- `internal/storage/storage.go`: `Settings.CounterAll`(`counter_all`) 삭제. 예전 설정 파일의 키는 읽을 때 무시됨
- `internal/gui/windows.go`: 설정 창의 `전원 반격` 줄 삭제, 창 높이 732 → 668. `internal/cli/play.go`의 설정 줄, `internal/session`의 엔진 동기화, `cmd/_balance`의 `-counter`도 삭제
- `internal/core/core_test.go`: `TestEveryUnitCountersAndStancesCounterHarder` — 태세 없는 반격, 반격 예측이 보통 < 태세 < 투신
- 문서의 "전원 반격은 연타 없음"은 코드와 달랐다(전원 반격도 `strikeBack`으로 연타를 굴렸음). 코드대로 연타를 굴린다고 고침

## 2026-10-27 맵 바깥 테두리와 미니맵을 벡터 경로 대신 이미지로

- `internal/gui/field_outside.go`: 바깥 풀밭·장식·안개·비네트를 화면 크기 이미지 하나에 모아 전투 영역을 삼각형 두 개(`cutBattleArea`)로 한 번 오려 내고 한 번 합성함. 안개와 비네트는 맵 중심에서의 거리만으로 정해지므로 둘을 겹친 색을 텍스처 하나(`hazeTexture`)에 미리 구움. 경계의 어두운 그림자와 깜빡이는 테두리 선은 1픽셀 폭 세로 띠 이미지(`dropBand`, `rimBand`)를 네 변의 사각형에 늘려 찍고, 이웃한 변은 모서리 이등분선에서 만나 겹치지 않게 함(`drawBorder`). 띠 두께는 찍을 때 확대 배율에 맞추므로 ×4에서도 선명함 — 매 프레임 안티에일리어싱 경로 7개(오려 내기 3·선 4)와 화면 전체 합성 3번이 들던 것을 경로 0·합성 1로. 월드 크기로 미리 굽는 안은 확대하면 선이 계단지고 배율마다 구우면 메모리가 커서 쓰지 않음. 비교 페이지: https://claude.ai/artifact/26wMvxb3wVzYZyzaoECgEC
- `internal/gui/hud.go`, `game.go`: 미니맵 지형을 맵·크기·기기 픽셀 위치가 같은 동안 이미지 한 장(`miniGround`)에 두고 매 프레임 그 한 장만 찍음.
- `internal/gui/skin.go`: `fillCircle`이 원 경로 대신 미리 만든 원 이미지를 찍음. 마름모 오려 내기용 `whitePixel`을 둠 — B02(유닛 51)에서 벡터 경로 처리가 CPU의 12~15%였고, 거의 전부 미니맵 유닛 점(유닛마다 안티에일리어싱 원)이었음. ebiten은 경로를 모아 두었다 다음 그리기에서 처리하므로 프로파일에는 그 자리(미니맵 카메라 틀)가 비싸 보였음.
- `internal/gui/editor.go`: 해제할 이미지 목록을 새 텍스처로 바꿈.
- 측정(Mac, B02 불 붙은 상태, 실제 게임 루프): Draw CPU 중앙값 5.2ms→4.0ms, 벡터 경로 처리 12~15%→0%, 미니맵 11~13%→1.2%, 바깥 테두리 5.3%→1%. 줌 1·4 캡처 비교에서 바뀐 픽셀은 전체의 0.15% 미만(최대 차이 52/255, 테두리 선·미니맵 점 가장자리·안개 반올림).

## 2026-10-27 Observe가 상태를 복사하지 않고 공유함

- `internal/core/engine.go`: `Observe`가 상태·장수·유닛·대화 노드·스테이지를 JSON으로 왕복 복사하던 것을 그만두고 공유함(칸 상태를 쓰는 맵 줄만 새로 만듦). 상태를 모으는 부분을 `current`로 떼어 `Snapshot`은 그것을 한 번에 깊은 복사함 — 명령은 복사본에서 실행해 통째로 갈아 끼우므로(Apply) 확정된 상태는 그 자리에서 바뀌지 않아, 화면이 읽기만 하면 복사가 필요 없음. B02(유닛 51) `Observe` 한 번 1~2ms·419KB→0.20ms·122KB.
- `internal/core/observation_cache_test.go`: 받은 결과가 이후 명령·설정 변경 뒤에도 그대로인지 확인.

## 2026-10-27 화면이 읽는 엔진 상태를 바뀔 때만 만듦

- `internal/core/engine.go`: `ObservationCache` 추가 — 엔진이 바뀌거나 상태가 바뀔 때(명령의 Revision, Revision을 올리지 않는 설정 세 가지)만 `Observe`를 다시 부르고, 그 사이에는 같은 결과를 돌려줌. 결과는 함께 쓰므로 읽기만 함. 장사의 밤(B02) 실제 게임 루프 측정: 프레임마다 `Observe`를 8번(팝업 확인 2·Update·전투 기록 2·키 입력·advance·그리기) 불러 상태 전체를 JSON으로 왕복 복사했고(한 번 1~2ms, 419KB) CPU의 44%를 차지 — 사용자: 안드로이드에서 전투가 끝난 뒤 스크롤이 버벅임. 바꾼 뒤 Update 8.1ms→0.06ms, 할당 4.9→1.4MB/프레임, 프레임 간격 p95 32~40ms→17~19ms.
- `internal/session/session.go`: `Session.View()`가 캐시된 결과를 줌. session 안의 `Engine.Observe()`도 이것으로 바꿈. 설정 변경에 Revision을 올리는 방법은 JSON 줄 프로토콜의 Revision 약속(명령마다 하나)을 깨서(`StaleRevision`) 쓰지 않음.
- `internal/gui/*.go`: `g.S.Engine.Observe()` 63곳을 `g.S.View()`로, 임시 이동 뒤 sandbox를 읽는 곳은 `g.view()`(sandbox 전용 캐시)로 바꿈. 한 번만 쓰는 sandbox·데모 준비 코드는 그대로 둠.
- `internal/core/observation_cache_test.go`: 상태가 그대로일 때 재사용, 명령·설정·엔진 교체 뒤 다시 만듦을 확인.

## 2026-10-26 유비 호칭: '유씨' 대신 돗자리 장수, 관우가 종친을 말함

- `assets/scenario/hero/explore01.json`, `explore02.json`, `story01.json`, `story02.json`: 백성·술꾼·소쌍이 유비를 "유씨 댁 아들"·"짚신 장수" 대신 "돗자리 장수"로 부르고, 유비 대사에 돗자리를 넣음. 도원 술자리의 관우 주공 대사를 "황실 종친이시며, 우리 셋 중 가장 사람을 잘 이끌 수 있는 이"로 바꿈 — 사용자: 황제의 성인 유씨를 백성이 들먹이는 건 무도해 보임. 유비는 짚신과 함께 돗자리도 팔았음.
- `assets/data/characters.json`, `docs/data-character.md`: 유비 소개에 돗자리를 더함.
- `docs/fullstory.md`: 유비 설정을 "종친임은 형제만 안다(도원에서 관우가 한 번 말함), 세상이 아는 건 17장"으로 고치고, 백성은 이름·자를 모른 채 "돗자리 장수"라 부른다고 적음. 같은 대사들을 맞춤.

## 2026-10-25 탐험 이름표 색: 색조는 뜻, 밝기는 가리킴

- `internal/gui/walkmap.go`: 이름표 색을 보통 회색·본편 가이드 초록·곁이야기 가이드 노랑으로 바꾸고, 가리키면 같은 색조에서 바탕이 밝아지고(밝기 약 64→128) 글자가 흰색이 되게 함. `plateHover`를 없애고 `namePlate`가 가리킴을 따로 받음 — 사용자: 가이드 노랑·보통 갈색·가리킴 검붉은색이 섞여 고르고 있는지 헷갈림. 가리키면 가이드 색이 사라지던 문제도 없앰. 초록은 유비의 색.
- `internal/gui/explore.go`, `tour.go`: 가리킴을 색 대신 따로 넘기고, 가리킨 이름표를 맨 위에 그림.
- `internal/gui/uidemo_explore.go`: 나레이션이 사라진 뒤 다음 노드로 넘기는 처리(게임 Update의 것)를 데모에도 넣음 — 나레이션 페이드가 들어간 뒤 탐험 데모가 1장 오프닝에서 멈췄음.

## 2026-10-25 탁현 관아 앞 태호석 치움

- `assets/graphics/maps/S_zhuo2.json`, `S_zhuo.json`, `tools/scene_maps/zhuo.py`: 관아 앞 태호석을 뺌 — 사용자: 관아로 가는 길을 막음.

## 2026-10-25 장면 소품 그림자를 실루엣 투영으로

- `internal/sprite/render.go`: 유닛 그림자의 투영·키움·흐림을 `castShadow`로 떼어 내고 그림 한 장용 `ImageShadow` 추가(시트 그림자는 결과 그대로, 파이썬 골든 일치) — 소품도 유닛과 같은 규칙으로 그림자를 만들려고.
- `internal/sprite/art.go`: 그림자 색 입히기를 `Tint`로 떼어 냄.
- `internal/gui/assets.go`: 서 있는 소품마다 `Prop.Shadow`, 흔들리는 나무는 프레임마다 `SwayShadow`를 로드할 때 만듦.
- `internal/gui/field_scene.go`, `field.go`, `scene.go`: 장면 소품·비트 소품의 폭 맞춤 타원(`propShadow`)을 지우고 실루엣 그림자를 깖. 흔들리는 나무는 잎과 같은 프레임(`swayFrame`)의 그림자를 고름 — 사용자 요청: 가옥·나무·우물·바위에 모양대로 그림자, 나무가 흔들리면 그림자도 흔들리게. 탁군·도원 캡처로 확인.

## 2026-10-25 장면 나무 잎 흔들림(F3)을 탁군·복숭아 숲·의병 주둔지에

- `tools/build_tree_sway.py`(새): 잎 있는 장면 나무 13종에 F3(밝은 잎·꽃 조각 1px 들썩 + 테두리 3px 살랑)를 8프레임·160ms로 만들어 `../assets_candidate/tiles/sway/`에 쓰고 `assets/graphics/map/sway.png`·`index.json` `"sway"`로 묶음. 줄기 옆 두 픽셀 이하의 초록 음영은 줄기로, 테두리 규칙 밖의 어두운 선(매화 잔가지)은 고정, 움직이는 조각은 잎 면적의 25%까지(밝은 흰 꽃이 많은 매화가 전체로 들끓지 않게), 버드나무는 가지 끝이 더 흔들림 — 사용자가 1차·2차 시안 중 F3를 골라 세 장면에 시험 적용.
- `internal/gui/assets.go`: `"sway"` 표를 `Assets.Sway`(나무별 `FrameStrip`)·`SwayMaps`로 읽음.
- `internal/gui/field_scene.go`: `drawSway` — `SwayMaps`에 든 형식 2 맵의 나무를 위치 해시로 정한 시작 프레임·시간에서 재생(숲이 한꺼번에 움직이지 않게).
- 적용 맵: `S_zhuo2`(탁군 성 안), `S_peach_grove2`(복숭아 숲), `S_militia_camp`(의병 주둔지) — 1장의 세 장면. 맵 파일 형식은 바꾸지 않고 표에 적어, 맵을 다시 쓰는 도구가 지우지 않게 함.
- `docs/presentation-scene.md`: 잎 흔들림 항목 추가.

## 2026-10-25 활엽수 잎 살랑임 2차 시안: C·D·E 조합과 3D 정보 이용

- `tools/tree_sway_variants.py`: 조합 F1~F5(가장자리 살랑을 바탕으로 3px 잎 반짝임·수관보다 넓은 바람 물결·5px 이하 밝은 잎 조각의 1px 들썩임, F5는 12프레임 고요→돌풍→고요)와 3D 이용 G1~G4(활엽수 3D 모델의 잎덩이 45개를 도트 크기에 맞춰 렌더해 앞 덩이의 움직임대로 도트를 옮김, 3D 면 방향 기준으로 잎 조각을 기울여 명암 한 단계, 둘의 합, 가장자리·돌풍 주기까지) 추가 — 사용자: C는 울렁거려 잎 느낌이 안 살고, E는 국소적이라 어색, D는 가운데가 그대로라 이상. 큰 덩이 대신 작은 잎 조각이 수관 전체에서 움직이게 함.
- `docs/tree-sway-variants.html`: 2차 조합·3D·1차 묶음으로 나누고 안마다 프레임 수(8·12)를 따름.

## 2026-10-25 활엽수 잎 살랑임 다섯 안

- `tools/tree_sway_variants.py`(새): `stree_broad_0` 원본 도트에서 수관째 휘청·물결·잎덩이별·가장자리만·바람 띠 다섯 방식의 8프레임 시트를 만듦. 원본 8색만 쓰고 줄기는 고정, 외곽선은 원본과 같은 상하좌우 규칙으로 다시 그림, 캔버스 좌우 3px 여유 — 3D·그림 재생성 없이 기존 도트를 살린 움직임을 비교하기 위해.
- `../tools/spritetool/assets/tree-sway-variants/stree_broad_0/`(새): `original.png`, 다섯 안 시트, `variants.json` — 시안 결과 보관.
- `docs/tree-sway-variants.html`(새): 원본·다섯 안의 확대 반복·여러 그루(시작 프레임 엇갈림)·프레임 띠, 간격·배율 조절 — 사용자가 고르게 하기 위해. 게임 에셋은 바꾸지 않음.

## 2026-10-25 나무 움직임 두 가지 비교 시안

- `docs/tree-motion-experiments-plan.md`: 표면 법선 햇살과 ⅓ 진폭 잎 움직임의 비교 범위 기록 — 두 방식을 분리해 검토하기 위해.
- `tools/tree_motion_experiments.py`: 활엽수 법선 맵·햇살 4프레임과 버드나무 0.04 진폭 3D·도트 렌더 추가 — 위치와 기둥을 고정한 약한 변화량을 비교하기 위해.
- `tools/spritetool/assets/tree-motion-experiments/README.md`, `stree_broad_0/normal-map.png`, `stree_broad_0/sunlight-sheet.png`, `stree_willow/reference-3d.png`, `stree_willow/dot-sheet.png`: 실험 설정과 결과 원화 추가 — 재생성과 시각 검토를 위해.
- `docs/tree-motion-experiments.html`: 원본·법선·햇살 변화와 버드나무의 기존·약한 흔들림을 250ms로 비교하는 페이지 추가 — 게임 적용 전에 두 시안을 검토하기 위해.

## 2026-10-25 장면 나무 전체 4프레임 산들바람 시안

- `docs/tree-sway-all-plan.md`: 잎·꽃이 있는 13개 변형을 4프레임·250ms로 만드는 범위와 검수 기준 기록 — 나무마다 같은 제작 규칙을 적용하기 위해.
- `tools/render_scene_tree_sway.py`: 기존 3D 모델의 줄기·가지 면을 고정하고 잎·꽃 면만 네 자세로 렌더 — 기둥이 흔들리지 않는 공통 참조를 만들기 위해.
- `tools/prepare_scene_tree_sway.py`: 원화 시트를 나무별 원본 캔버스·뿌리 기준점·팔레트로 도트화하고 줄기 색 픽셀을 고정 — 네 프레임의 배치와 화풍을 맞추기 위해.
- `tools/spritetool/assets/scene-tree-sway/README.md`: 대상·프레임 설정·제작 명령·원화 생성 요청 기록 — 시안의 출처와 재생성 방법을 남기기 위해.
- `tools/spritetool/assets/scene-tree-sway/stree_pine_0`, `stree_pine_1`, `stree_broad_0`, `stree_broad_1`, `stree_willow`, `stree_old`, `stree_bush_0`, `stree_bush_1`, `stree_plum_0`, `stree_plum_1`, `peach_bloom_0`, `peach_bloom_1`, `peach_bloom_2`의 `reference-3d.png`·`painted-sheet.png`·`dot-sheet.png`: 13개 장면 나무의 3D 참조·원화·최종 도트 시트 추가 — 모든 잎나무를 같은 4프레임 방식으로 비교하기 위해.
- `docs/tree-sway-all-preview.html`: 13개 나무의 원본·250ms 애니메이션·3D 참조·네 프레임과 불탄 나무 정지 그림을 보여주는 HTML 추가 — 게임 적용 전에 한 화면에서 검토하기 위해.

## 2026-10-25 줄거리 문서를 fullstory.md 하나로

- `docs/fullstory.md`: 사용자의 원안 「한실중흥 설정과 시놉시스」에 구현된 1~2장, 1부 대본(3~7장), 구현 계획의 결정(화웅 사망, 목순 유지, 장료 추가, 7장 허리끈 장면 삭제, 화계서 무조건 지급)을 합침 — 여기저기 흩어진 줄거리 문서를 한 기준으로 모으기 위해.
- `docs/fullstory.md` 17장: 허도에서 헌제가 족보로 유비가 종친임을 확인하고 황숙이라 부르는 장면을 논영회 앞에 둠 — 2장에서 유언이 빠져 종친 설정을 처음 꺼낼 자리가 없어졌기 때문.
- `docs/fullstory.md` 22장: 단복은 영천에서 노모를 구해 준 서복이고, 유비가 알아보고도 가명의 사정을 묻지 않음 — 영천의 밤에 서복이 먼저 나오기 때문.
- `docs/fullstory.md` 23장: 박망파 뒤 영천 불 이야기("형님의 불은 백성을 태우지 않았습니다") 삭제 — 지금 영천에서는 유비의 불이 민가로 번지므로.
- `story_2026_10_23.md`, `docs/conceptual_scenario.md`, `../scenario_v1.txt`: 삭제(내용은 git 기록에 남음). 링크는 `docs/README.md`, `design.md`, `data-character.md`, `story-writing.md`, `todo/*.md`, `plan/*.md`, scene-staging·stage-debug 스킬에서 `fullstory.md`로 바꿈.
- `assets/scenario/hero/stage02.json`, `stage06.json`: 일기토 문구의 "쌍고검으로"를 "검으로" — 유비는 쌍고검을 받은 적이 없으므로.

## 2026-10-25 복숭아나무 줄기 고정, 꽃·잎만 흔들림

- `docs/tree-sway-plan.md`: 줄기·가지 고정과 꽃·잎 움직임으로 시안 기준 수정 — 나무 기둥이 흔들리는 이전 결과를 바로잡기 위해.
- `tools/render_peach_sway.py`, `tools/spritetool/assets/scene-peach-sway/reference-3d.png`: 갈색 줄기·가지의 3D 면은 그대로 두고 꽃·잎 면만 여덟 자세로 렌더 — 줄기 움직임을 없애기 위해.
- `tools/spritetool/assets/scene-peach-sway/painted-sheet.png`, `README.md`: 새 3D 자세를 바탕으로 꽃 표현을 다시 그리고 중간 원화의 역할과 프레임 규칙 기록 — 3D의 둥근 꽃 모양을 최종 도트에 남기지 않기 위해.
- `tools/prepare_peach_sway.py`, `tools/spritetool/assets/scene-peach-sway/dot-sheet.png`: 원화 칸을 뿌리 기준으로 정렬해 팔레트·외곽선 처리하고 줄기·가지 픽셀을 첫 프레임으로 통일 — 최종 도트에서도 나무 몸통을 고정하기 위해.
- `docs/tree-sway-preview.html`: 원화 중간 화면을 빼고 기존 나무·고정 줄기 3D·최종 도트만 비교 — 실제 검토 대상인 꽃·잎 움직임에 집중하기 위해.

## 2026-10-25 복숭아나무 3D 자세 기반 8프레임 시안

- `docs/tree-sway-plan.md`: 3D 자세·한 장 원화·팔레트 처리·HTML 검수 순서를 기록 — 시안 제작 범위와 기준을 분명히 하기 위해.
- `tools/render_peach_sway.py`: 기존 복숭아나무 모델의 가지를 여덟 자세로 굽혀 같은 카메라와 뿌리 자리에서 렌더 — 픽셀 이동 대신 실제 모델의 움직임을 참조하기 위해.
- `tools/spritetool/assets/scene-peach-sway/README.md`, `reference-3d.png`, `painted-sheet.png`, `dot-sheet.png`: 프레임 설정과 3D 참조·다시 그린 원화·팔레트 적용 도트 시트 추가 — 제작 경로를 보존하고 비교하기 위해.
- `tools/pixelize_tree.py`: 입력 이미지와 고정된 프레임 범위를 받도록 확장 — 여덟 칸에 기존 팔레트·외곽선 처리를 동일하게 적용하기 위해.
- `tools/prepare_peach_sway.py`: 원화 시트를 뿌리 기준으로 정렬한 뒤 93×96 도트 시트로 변환 — 프레임마다 크기와 기준점이 흔들리지 않게 하기 위해.
- `docs/tree-sway-preview.html`: 기존 그림·3D 자세·다시 그린 원화·최종 도트를 나란히 재생하고 여덟 프레임을 보여줌 — 게임 적용 전에 움직임과 그림체를 검토하기 위해.

## 2026-10-25 영천 전투까지의 유비 인물 초상 후보

- `tools/illustrations/portraits/story-preview/guanyu-early-portrait.png`, `zhangfei-early-portrait.png`, `caocao-early-portrait.png`, `xiahoudun-early-portrait.png`: 관우·장비·조조·하후돈의 초기 인물 초상 후보 추가 — 유비와 같은 시점의 성격을 얼굴과 태도로 비교하기 위해.
- `tools/illustrations/portraits/story-preview/early-portraits.prompts.md`: 네 인물의 묘사와 공통 수채화 프롬프트 기록 — 후보를 재생성하거나 수정할 수 있도록.
- `tools/illustrations/portraits/story-preview/liubei-early-portrait.png`: 짚신 장수 출신 의병장의 온화함과 걱정, 조용한 결단을 얼굴과 자세로 표현한 초상 후보 추가 — 1~2장의 인물상에 맞추기 위해.
- `tools/illustrations/portraits/story-preview/liubei-early-portrait.prompt.md`: 줄거리에서 뽑은 인상과 사용한 수채화 프롬프트 기록 — 초상을 재생성하거나 수정할 수 있도록.

## 2026-10-25 계교 전투 원소의 일반 퇴각

- `docs/plan-yuanshao-retreat.md`: 자동 퇴각 삭제 범위와 확인 방법 기록 — 원소 격파 승리 경로를 분명히 하기 위해.
- `assets/scenario/hero/stage10.json`: 인접하거나 병력이 절반 아래로 내려가면 원소를 즉시 제거하던 `yuanshao-retreat` 이벤트 삭제 — 원소의 병력이 0이 되었을 때 일반 퇴각으로 승리하도록 함.
- `internal/core/campaign_content_test.go`: 실제 계교 전투에서 원소가 인접·병력 49%에도 남고, 병력 0에서 승리하는 회귀 시험 추가 — 자동 퇴각이 다시 들어오지 않게 함.

## 2026-10-25 영천 일기토의 거리와 대사 순서

- `docs/plan-yingchuan-duel.md`: 강제 일기토 원인, 수정 범위와 확인 방법을 기록 — 전투 데이터와 화면 재생을 함께 고치기 위해.
- `assets/scenario/hero/stage02.json`: 파재 체력만으로 유비를 불러 일기토를 강제하는 이벤트를 제거 — 유비가 파재와 인접할 때만 기존 자동 일기토가 시작되게 함.
- `internal/gui/player.go`: 일기토 재생을 이벤트 순서에 놓고 일기토 결과를 종료 뒤에 적용 — 같은 행동의 대사가 일기토 뒤에 나오거나 파재가 일기토 전에 사라지던 오류 수정.
- `internal/gui/duel_scene.go`: 공격 연출 뒤 일기토 화면이 열릴 때까지 미리보기가 기다림 — 순서를 바로잡은 재생 방식에 맞춤.
- `internal/gui/duel_render_test.go`: `SRPG_DUEL_ID`로 특정 일기토만 캡처 가능 — 영천 연출을 독립적으로 확인하기 위해.
- `internal/core/campaign_content_test.go`: 관우가 파재를 공격하고 유비가 떨어져 있는 영천 배치를 검사 — 먼 거리의 유비 일기토 재발 방지.

## 2026-10-25 안드로이드 업데이트 뒤 옛 스테이지 파일 정리

- `android/src/com/orca/srpg/ver5/MainActivity.java`: 새 런타임 압축을 푼 뒤 압축에 없는 옛 파일을 런타임 폴더에서 제거 — 업데이트 후 남은 B03 스테이지가 여포의 옛 `Level` 값으로 시작을 막지 않게 함. 저장 파일은 별도 `saves` 폴더에 둔다.
- `docs/history.md`: 안드로이드 런타임 파일 정리 변경을 기록 — 업데이트 오류의 원인과 수정 의도를 남김.

## 2026-10-25 전투맵 배치 그림과 ascii-layout 스킬

- 결정: 장면뿐 아니라 전투맵 유닛 배치도 한 칸 3글자 그림으로 뽑고 고쳐서 되돌린다. 순서는 스킬 `ascii-layout`으로 묶는다 · 앞으로 배치 작업에 이 방식을 쓰기로(사용자 결정) · `data-map.md` 유닛 배치 그림, `presentation-scene.md`.
- `tools/mapgen/stage_ascii.py`(새 파일): `dump`·`load`. 지형 글자는 srpg-cli를 따르되 빈 땅은 `...`. 장수 코드는 `scene_ascii.py`의 `OFFICER`를 같이 쓴다. 평범한 들여쓰기 JSON이 아닌 스테이지 파일은 다시 쓰지 않는다.
- `tools/mapgen/layouts/hero/stage01.txt`~`stage10.txt`(새 파일): 지금 배치 그림.
- `tools/scene_maps/scene_ascii.py`: 같은 장수가 여럿일 때 코드 예비 후보(`Xu1`…).
- `../.claude/skills/ascii-layout/SKILL.md`(새 파일).

## 2026-10-25 스토리 장면 전부 정수 칸, 아스키 배치 그림

- 결정: 2장·3장 이후 모든 스토리 장면의 사람 위치와 카메라를 정수 칸으로 옮긴다. 겹치거나 막힌 사람은 가장 가까운 빈 정수 칸으로 · 정수 칸 규칙을 옛 장에도(사용자 결정. 전후 비교에서 앉은 사람이 의자·옥좌에서 벗어나는 것을 보고도 우선 전부 바꾸고 고칠 곳은 그림으로 고치기로) · `presentation-scene.md`.
- 결정: 장면 배치를 한 칸 3글자 아스키 그림으로 뽑고, 그 그림을 고쳐 다시 넣는다 · 사용자 제안(조조 `Cao`, 탁자 `Tbl`, 벽 `###`). JSON 좌표보다 한눈에 보고 고치기 쉽다. 그림은 첫 무대(배역 자리)만 고치고 걸음은 주석으로 보인다.
- `tools/scene_maps/scene_ascii.py`(새 파일): `whole`·`dump`·`load`. 서 있는 물체 목록은 `check_scenes.py`와 같게.
- `assets/scenes/ch02.json`·`ch03`·`ch05`~`ch11.json`: 정수 칸. 반올림한 칸이 막혀 옆으로 옮긴 곳이 88곳(회의 장면 제후들, 누운 부상병 등). `assets/scenes/ascii/*.txt`(새 파일 32개): 2장·3장 이후 장면 그림. 1장은 다른 작업이 진행 중이라 그대로.
- `../.claude/skills/scene-staging/check_scenes.py`: 자리 없는 배역(`Stay`, 탐험에서 이어받는 사람)을 건너뛴다 — 1·2장 탐험 이벤트 장면에서 멈췄다.

## 2026-10-25 성문 앞 화로, 스토리 장면은 정수 칸

- 결정: 스토리 장면의 위치는 1칸 단위 정수로만 잡는다 · 반 칸씩 옮겨 겹침을 피하는 배치를 사용자가 원하지 않음(사용자 결정) · `presentation-scene.md` 장면 맵.
- 결정: 성문 장면의 화톳불은 땅 위에 뜬 불 대신 화로 소품 위의 불로 · 땅 위의 불이 소나무 꼭대기에 붙어 보였다(사용자 제안).
- `tools/scene_maps/build.py`(`EXTRA`), `assets/graphics/maps/S_castle_out_open.json`: 다리 앞 길 양쪽 (2, 3)·(4, 3)에 화로. 맵 소품이라 사람과 앞뒤가 맞게 그려진다(장면 `Prop`은 사람 위에 그려진다).
- `assets/scenes/ch02.json`: `c02-night`·`c02-gate`·`c02-camp-empty`의 모든 위치를 정수 칸으로. 황보숭은 두 화로 사이 (3, 3)에 선다 — (3, 4)이면 왼쪽 화로와 화면 같은 줄이라 불이 머리 위에 겹쳤다. 진영 맵은 막사·깃발이 소수 자리에 있어 비어 있는 정수 칸을 검사로 찾아 썼다.

## 2026-10-25 장면의 등장·퇴장을 서서히, 성문 앞 다리, 파재 전사

- 결정: 장면 배우의 `Exit`는 갑자기 사라지지 않고 전투 퇴각처럼 한 칸 반 더 걸어 나가며 흐려지고, `Enter`는 서서히 나타난다. 들고 나는 자리는 화면 밖(맵 끝 쪽)에 둔다 · 형제가 불 끄러 나갈 때, 조조가 오고 갈 때 그 자리에서 나타나고 사라져 어색했다(사용자 지적) · `presentation-scene.md`.
- `internal/gui/player.go`: `unitVis.arriving`(나타나는 남은 시간), `leaving()`이 나타나는 중에도 흐림 정도를 준다. `internal/gui/scene.go`: 경로 끝의 `Exit`에 `leave`(바라보는 쪽 `sceneStep`), `Enter`에 `arriving`, 건너뛰기·중간 진입은 바로 끝 상태.
- `assets/scenes/ch02.json`: 서복은 남서쪽 화면 밖 (2.5, 23)에서 들어오고 형제·의병은 그쪽으로 나간다. 조조·하후돈은 북동쪽 화면 밖 (2.5, −18)에서 오고 그리로 돌아간다. 황보숭은 성문 통로 (3, 0.4)에서 나타난다.
- `tools/scene_maps/build.py`, `assets/graphics/maps/S_castle_out.json`·`S_castle_out_open.json`: 다리 소품이 놓인 물 칸을 `b`로 — 다리가 바닥과 함께 구워져 움직이는 물에 덮여, 황보숭이 물 위를 건너는 것처럼 보였다(사용자 지적). 게임은 `b` 칸의 다리를 물 다음에 그린다.
- `assets/scenario/hero/stage02.json`: 유비와 파재의 일기토에서 파재가 죽는다(`EnemyResult: death`, 마지막 비트 `win`) · 사용자 결정.
- `assets/scenario/hero/story01.json`, `assets/scenes/ch01.json`: 탁군 출진 장면의 관우 대사 "쫓는 데 정신이 팔린 놈들은 등이 비는 법이오."를 뺀다 — 형제가 등 뒤가 아니라 성문 앞에서 맞는 새 배치와 어긋났다.

## 2026-10-25 영천의 밤: 2장 끝을 서복·황보숭·빈 진영의 조조로

- 결정: 영천 전투 뒤 장면을 통째로 바꾼다. 서복이 성 안 불을 알리고 형제가 달려감 → 성문 앞에서 손견·조조(말에서 내린 채)가 말 탄 황보숭을 맞음 → 조조·하후돈이 빈 진영에서 형제의 목소리만 듣고 책을 병사에게 맡김 · 조조와 유비가 여기서 마주치지 않아 3장 낙양의 첫 대면이 산다. 연출 다섯 안을 찍어 보고 사용자가 고른 6안(밤, 남서쪽 불빛, 화면 밖 말풍선) · `../story_2026_10_23.md` 2장 끝, `presentation-scene.md`.
- 결정: 대본은 장면 1·3 다판(서복의 어머니, 바람 탓 불), 장면 2 나판(손견의 호방함·조조의 "물동이"). 화계서는 조건 없이. 하후돈은 조조를 "맹덕"이라 부르며 평어(사용자 결정) · `data-speech-style.md`.
- 결정: 황보숭이 말에서 내리는 연출은 없앤다. 말 탄 사람은 장면 배역 `Sprite: light_cavalry`로 그 인물의 색을 입힌 기병 시트를 쓴다 · 말→보병 전환이 어색했다(사용자 지적).
- `internal/gui/scene.go`·`field_night.go`: 효과 `bigfire`(불꽃 셋·연기, 밤에 반지름 440·느리고 큰 흔들림·짙은 불빛). 말풍선이 화면 밖 사람이면 화면 가장자리(대화창 위)에 붙고 꼬리가 그쪽을 가리킴. `scenario_test.go`: 효과 목록. 이름 `blaze`는 데이터의 기술 이름과 겹쳐 순수성 시험에 걸렸다.
- `assets/scenario/hero/story02.json`: `c02-dawn`~`c02-end`를 `c02-night`(n1~n7)·`c02-gate`(g1~g8)·`c02-camp-empty`(e1~e9)·`c02-grant`·`c02-end`로. `assets/scenes/ch02.json`: 세 장면(진영·성 밖 성문 열림·진영, 모두 밤).
- `assets/data/characters_story.json`: 서복(`xufu`, 비전투 보병 도트, 초상 없음). 하후돈·하후연 초상 연결(그림은 있었는데 `Portrait`가 빠져 대화창에 안 나왔다).
- `assets/scenario/hero/stage07.json`: 하후돈 일기토 말 둘을 "맹덕"으로.
- `../story_2026_10_23.md`: 3장의 옛 S#1(영천 성문 앞)·S#2(유비의 진영)를 지우고, 노식의 죄목을 "재물을 빼돌렸다"로(2장에서 백성에게 돌려준 재물).

## 2026-10-25 탁군 전투를 한 줄 배치로

- 결정: B01을 남쪽부터 탁현(추정 혼자) → 유관장 → 상인 → 등무 → 정원지의 한 줄로 세우고 성 밖 정원지 주둔지를 없앤다 · 형제가 상인과 성문 사이에 서야 상인을 지키기 쉽다(사용자 요청) · `../story_2026_10_23.md` 탁군 전투.
- `assets/scenario/hero/stage01.json`: 아군 (6,9)(6,8)(9,8), 개전 걸음 한 칸 북쪽. 상인 (7,5)(8,5)는 2라운드에 성문에 닿는다(6행이면 1라운드라 지킬 것이 없었다). 등무 조 4행, 정원지 조(`camp`→`rear`) (7,0)(6,1)(8,1) — 정원지를 병졸 뒤에 둔다. 길가 무리 `road1`·`road2`를 성문 옆 (4,7)(11,8)에서 등무 줄 양옆 (4,4)(11,4)로 — 성문 옆이면 개전에 유비를 둘러싸 막 나가는 플레이어가 2라운드에 유비를 잃었다. 수비병 삭제. 적 수·직급은 그대로.
- `tools/mapgen/layouts/hero/map01.txt`·`assets/scenario/hero/maps/map01.json`: 주둔지 칸 (2,4)(1,5)를 초원으로.
- `internal/core/spawn_override_test.go`: 덧붙이는 시험 병력을 빈 칸 (12,2)로 — (9,4)에 추격조가 선다.
- 수치(`cmd/_balance`, 20판/10판): 막 나가는 플레이어 20/20(전 10/10), 게임 AI 10/10(장비가 대부분 한 번 퇴각, 관우 +2.7), `TestRushWinsTheFirstStages` 통과. 정원지를 병졸 앞 (7,1)에 두거나 줄을 더 북쪽으로 몰면 B01이 3라운드로 짧아져 성장이 모자라 B05에서 졌다.

## 2026-10-25 1부 줄거리 문서를 1·2장 대본 B에 맞춤

- 결정: `story_2026_10_23.md`의 1장(도원결의·탁군 전투)과 2장 스토리(영천 전투 직전까지)를 구현된 대본 B로 고쳐 쓴다 · 구현이 문서와 달라졌는데 문서는 그대로였다(사용자 요청). 영천 전투와 3장 이후는 그대로 둔다.
- 원안과 달라진 점과 이유: 첫 장면을 방문 앞 장비로(탐험이 열리자마자 시작) · 결의 전에 유비가 주점의 술꾼을 설득해 첫 지원자로 만들고 관우가 그걸 보고 "주공"을 꺼낸다(관계에는 근거 장면이 먼저) · 탁군 전투는 성 포위 대신 장세평·소쌍을 쫓는 등무를 치고, 상인이 2장 저택의 감사와 대장간의 청룡언월도·장팔사모로 이어진다(일화를 여러 장에 엮기) · 치하와 출진 명은 유언 대신 추정이 맡고, 탁군을 지킬 사람이 있어 유비가 떠날 수 있다(동기를 앞에서 깔기) · 노식 진영은 포위 중이 아니라 싸움이 끝난 뒤, 노식이 약탈품을 달라는 좌풍을 물리치고 재물을 백성에게 돌려준다(말보다 행동).
- `../story_2026_10_23.md`.

## 2026-10-25 이야기 쓰는 법 문서

- 결정: 확정한 1·2장 대본 B의 기조(연의의 정조 위에 생활감과 웃음, 지위·관계는 근거 장면 먼저, 말보다 행동, 판본 2~3개를 html로 비교해 고르기)를 문서로 남기고 AGENTS.md에서 가리킨다 · 새 세션도 같은 기조로 쓰게 하기 위해(사용자 요청) · `story-writing.md`.
- `docs/story-writing.md`(새 파일), `docs/README.md`, `../AGENTS.md`.

## 2026-10-25 용무늬 대화창과 타이틀

- 결정: 대나무 두루마리 대화창을 용무늬 배경 + 검은 테두리 상자로 바꾸고, 첫 화자의 진영색으로 물들인다 · 사용자 요청(HTML 시안 확인 후). 진영색은 또렷이 갈릴 필요 없는 장식 · `presentation-scene.md` 대화창.
- 결정: 진영마다 그림을 미리 만들지 않고 회색조 한 장에 색 배율 · 파일 하나로 끝나고 진영이 늘어도 할 일이 없으며 화자가 바뀔 때 색을 넘기기 쉽다. 원본(1254px)을 1/4로 줄여 75KB.
- `internal/gui/dialogue_box.go`(`dialogue_scroll.go`에서 이름 바꿈): 두루마리 부품 대신 `drawDragon`(한 사각형에 `AddressRepeat` — 타일을 여러 장 찍으면 선형 필터가 가장자리에서 투명을 읽어 이음선이 보였다), `factionTint`, 검은 테두리·펼침 끝 막대, 밝은 글자, 초상·이름패 검은 테두리. `scrollAnim`→`dialogueAnim`(쓰지 않던 닫힘 동작 삭제).
- `internal/gui/game.go`: 타이틀 배경을 용무늬로(천천히 흐름, 가장자리 어둡게). `internal/gui/assets.go`: `Assets.Scroll`→`Dragon`. `internal/gui/uidemo_title.go`(새 파일): `-ui title`.
- `assets/graphics/ui/dragon.png`·`tools/ui/dragon_tile.py`(새 파일). `assets/graphics/ui/scroll/`·`tools/ui/scroll_parts.py` 삭제. UI 시트의 `scroll_curl`·`scroll_grain`은 이제 쓰지 않는다(`../tools/spritetool/assets/ver5-ui`에 남아 있음).

## 2026-10-24 탐험 모드와 1부 1~2장 (계획 2026_10_24_explore_mode)

- 결정: 전투 사이의 이야기를 유비가 걸어 다니는 탐험으로 진행한다. 사람에게 말을 걸면 이벤트(기존 장면 연출), 심복에게 말을 걸면 출진, 무기점·도구점·주점은 실제 상점, 재화는 "돈" · 사용자가 영걸전처럼 마을·주둔지·진영을 돌며 이야기를 보고 싶어 함(1부 계획의 "엔진 신규 기능 없음"을 바꿈) · `presentation-explore.md`, `plan/2026_10_24_explore_mode.md`.
- 결정: 이벤트 뒤 사람의 자리는 저장하지 않고 늘 플래그로 다시 세운다 · 저장은 지역·유비의 칸·방향·돈·플래그만으로 되게 · `presentation-explore.md`.
- `internal/content/explore.go`(새 파일)·`content.go`·`scenario.go`·`validate.go`: 탐험 파일 `exploreNN.json`, 노드 `explore`·`back`, 스토리 파일의 `Events` 목록(흐름 밖 노드, 이벤트끼리만 이어짐), 상점 `Shops`, `Price`, `Campaign.Money`, 보상·지급의 `money`. 이벤트가 모든 갈래에서 `back`으로 끝나는지 검사.
- `internal/core/explore.go`(새 파일)·`engine.go`·`api.go`·`types.go`: `State.Money`·`Explore`·`Spot`, 명령 `walk`·`talk`·`sortie`·`buy`·`sell`, `Visitors`·`OpenExits`·`ExploreNext`(완주 시험·자동 진행). 탐험 중에도 장비·부관 변경. 저장 형식 5(옛 저장은 받지 않음). 보상 장비는 창고로.
- `internal/cli/explore.go`(새 파일)·`cli.go`·`play.go`: 탐험 번호 메뉴와 상점.
- `internal/gui/explore.go`·`shop.go`·`walkmap.go`(새 파일), `tour.go`·`scene.go`·`scenario.go`·`game.go`·`windows.go`: 탐험 화면(사람의 순찰·배회·모션, 대화, 출진 확인, 이벤트는 같은 무대에서 이어받기 `adoptScene`, 상점·부대 창), 작은 칸 걷기는 둘러보기와 한 코드. `internal/scenes`: 배역의 `Stay`.
- `cmd/_town`, `internal/town`, `internal/gui/town.go`·`uidemo_town.go`, `assets/towns/zhuo.json` 삭제 — 옛 마을 데모(사용자 결정).
- 장·전투 번호를 1부 최종 번호로: 이야기 1→2, 2→3, 3→5 … 9→11, 전투 B01→B02, B02→B05 … B07→B10. 1·3·4장과 B01·B03·B04는 탁군·단양·팽성 자리.
- `assets/scenario/hero/explore01.json`·`explore02.json`·`story01.json`(새 파일), `story02.json`, `assets/scenes/ch01.json`(새 파일)·`ch02.json`: 1장(방문 앞 장비 → 주점 → 복숭아 숲 결의 → 의병 주둔지 출진)과 2장(관청 추정 → 노식의 진영 → 출진). 노식 진영 첫 장면은 이벤트로 옮김.
- `assets/scenario/hero/stage01.json`·`maps/map01.json`(새 파일), `tools/mapgen/layouts/hero/map01.txt`(초안에서 옮김): 탁군 전투. 정원지·등무와 두 일기토를 영천에서 옮김. 3턴에 등무 조가 성문에서 돌아서 본진 쪽으로.
- `assets/scenario/hero/stage02.json`: 영천에서 정원지·등무·두 일기토·`chengyuanzhi-sorties`·부목표를 뺌, 파재 출격은 5라운드. 보상에 돈.
- `assets/data/characters_story.json`: 추정, 좌풍. `assets/data/shops.json`(새 파일), `equipment.json`·`items.json`의 `Price`, `scenario.json`의 `Money`.
- `assets/graphics/maps/S_peach_grove2.json`·`S_army_camp2.json`(형식 2 사본), `S_militia_camp.json`(새 파일, 진영 사본에서 막사를 줄이고 무기대·모닥불): 탐험 지역.
- `cmd/_walkmap`(새 임시 도구), `internal/gui/uidemo_explore.go`(`-ui explore`), `internal/gui/explore_test.go`.
- 앞에 전투가 하나 들어와 뒤 전투의 스테이지 레벨이 한 단계씩 올랐다(시험 기대값 갱신). 9장 이후 난이도는 다시 볼 일.

## 2026-10-24 장면 편집기 2~4단계: 물체·성벽·성문·검사 (`cmd/_scene`)

- `internal/scenemap/plan.go`: 물체 그림(`Draw`)에 맵 물체 번호(`Object`, JSON `o`) — 편집기가 클릭한 그림의 물체를 알기 위해. 게임은 쓰지 않는다.
- `internal/scenemap/check.go`(새 파일)·`check_test.go`: `Check` — 성벽 줄 위에 선 물체, 같은 자리에 같은 물체 둘, 한 칸 이상 넓은 물체끼리 겹침. 작은 물체가 모여 선 것과 얇은 것(벽·휘장)이 붙은 것, 격자 밖 물체는 일부러 그렇게 놓은 맵이 있어 묻지 않는다(지금 맵들에는 문제 0개).
- `cmd/_scene/main.go`: `POST /api/check`(문제와 걷는 칸).
- `cmd/_scene/static/editor.js`·`viewer.js`·`index.html`·`style.css`: 물체(선반·놓기·고르기·끌기·화살표·지우기·칸에 맞춤·U V dx dy 고치기·그림 바꾸기), 성벽(끌어서 줄, 오른쪽 끌기로 칸 빼기), 성문(성벽 위 클릭, 열림/닫힘, 지우기), 검사 표시. 커서 칸을 맵의 점 변환(`point`)의 역으로 다시 계산하고 높은 칸 윗면을 잡는다 — 1단계의 땅 높이 한계를 고침.

## 2026-10-24 장면 편집기 1단계: 바닥·높이 (`cmd/_scene`)

- 결정: 장면 맵 편집기는 게임 안이 아니라 브라우저 뷰어(`cmd/_scene`)를 키워 만든다. 규칙 계산은 서버의 `internal/scenemap`이 하고 브라우저는 입력과 그리기만 · 같은 규칙을 Go 한 곳에 두면서 입력 화면(붓 목록·썸네일·팝업)을 ebiten으로 새로 짜는 비용을 피함(사용자와 합의) · `tools-scene-viewer.md`.
- `internal/scenemap/format.go`: `Map.Encode` — 맵 파일 모양(키 한 줄, 격자 한 줄, 물체·성벽 줄 한 줄, 숫자 붙여 씀) 그대로 쓰기. `format_test.go`: 형식 2 맵 전부가 읽고 다시 쓰면 글자 그대로.
- `cmd/_scene/main.go`: `POST /api/preview`(보낸 맵의 그리기 목록), `POST /api/save/<id>`(읽기·그려 보기가 되면 덮어쓰기).
- `cmd/_scene/static/editor.js`(새 파일)·`viewer.js`·`index.html`·`style.css`: 편집 줄(보기·바닥·높이, 붓, 붓 크기, 격자, 되돌리기·다시·저장), 칠하기·집기, 편집 중 맵은 회전·다시 읽기에도 유지, 저장 안 한 편집 경고.

## 2026-10-24 성문 통로 안쪽 면을 어둡게

- `../assets_candidate/tools/gen_pixel_castle.py`: 아치 어깨의 면 중 줄 방향을 보는 면(통로 안쪽)과 통로 옆벽 전체를 통로 색으로 — 열린 문에서 아치 위 어깨 면만 바깥 벽돌색으로 밝게 남아 어색하던 것(사용자 지적). 성벽 바깥면에 보이는 어깨는 돌 그대로. 성문 조각 40장, `map/extra.png`·`index.json` 다시 묶음.

## 2026-10-24 성벽·성문을 도트로 직접 (형식 2)

- 결정: 형식 2 성벽·성문은 3D 렌더 대신 작은 칸 격자에 도트를 직접 찍는다 · 3D 키트는 칸 정렬을 지키려 모든 부품을 성벽 면에 붙이자 성문이 "구멍 낸 성벽에 집을 얹은" 꼴이 되고 기둥이 떠 보였다. 사용자가 아스키 벽돌 무늬를 2:1로 기울여 쌓자고 제안 · `presentation-scene.md`, `tools-build.md`.
- `../assets_candidate/tools/gen_pixel_castle.py`(새 파일): 칸 단위 상자·볼록 다면체를 화면 투영으로 광선 판정해 면마다 무늬로 칠함. 성벽 몸통 `swall2`, 성가퀴 `sparapet_{mu,mv,pu,pv}`, 밑동 그림자 `swall2_shade_{pu,pv,pc}`, 성문 `sgate2_{open,closed}_{u,v}_{0..9}`(v 방향도 반전 없이 직접 그려 +v면 밝게·+u면 그늘). 돌은 사용자가 고른 문루 돌, 문루는 성벽과 같은 높이, 지붕은 처마·위 두 단 처진 기와(기와골·막새·용마루·치미). 열린 문 통로는 반투명 검정 — 밝은 바닥이 비쳐 어색하던 것(사용자 지적). `swall2_u`·`swall2_v` 삭제.
- `internal/scenemap/catalog.go`·`plan.go`, `assets/graphics/scene.json`: `walls`는 `{block, parapet, shade}`. 성벽 칸은 몸통 + 보기 기준으로 옆 칸이 성벽·성문이 아닌 옆면의 성가퀴(뒤쪽 먼저), 칸마다 앞이 트인 면에 바닥 그림자 먼저. 줄이 겹치는 칸은 하나로(성문 우선). 모서리 그림자는 줄 방향 대신 앞에 성벽 칸이 없는 면에서(`wallAxis` 삭제) — 두 줄이 만나는 모서리에서 성가퀴가 교차하던 것(사용자 지적), 성벽 밑 바닥이 너무 밝던 것(사용자 지적).
- `../assets_candidate/tools/gen_3d_castle.py`, `../tools/unit3d/render.py`: 블록 키트(`--write2`)와 `owner` 인자를 되돌림 — 쓰는 곳이 없어짐.
- `internal/scenemap/plan_test.go`(성가퀴·그림자 규칙, 모서리 그림자 높이 72), `internal/gui/scene_maps_test.go`: 새 그림 이름. `map/extra.png`·`index.json` 다시 묶음.

## 2026-10-24 성벽·성문 부품을 칸 안으로 (블록 키트)

- `../assets_candidate/tools/gen_3d_castle.py`: 블록 키트의 모든 부품을 자기 작은 칸 안에 둔다(`FLUSH`): 기둥은 성벽과 같은 두께의 1×1 탑으로 성벽보다 1.4칸 높게, 받침돌·윗단 띠·성문 처마·기둥 받침은 칸 밖으로 나가지 않게. 성가퀴는 걷는 길 앞뒤 양쪽에 낮게(`parapets`). 성문은 양옆에 성벽 블록을 붙여 렌더해 끝에 바깥선이 생기지 않게 하고, 그 둘의 픽셀은 버린다. 성벽 블록은 뒤 이웃 위의 바깥선만 뺀다 — 장면 규칙은 칸 단위로 앞뒤를 정하므로, 칸 밖으로 튀어나온 부품(두께 1.4칸 기둥)은 앞쪽 끝에서 앞 칸 성벽에 덮이고 뒤쪽 끝에서는 튀어나와 두 기둥이 가이드선에서 다르게 보였다(사용자 지적). 성가퀴가 앞쪽에만 높게 있어 성벽이 한 칸 두께로 보이지 않던 것도.
- `../tools/unit3d/render.py`: `owner`는 보이는 면에서 시선 방향으로 아주 조금 안쪽 점으로 판정 — 칸 경계에 걸친 면이 바깥 칸 몫으로 잡혀 기둥 면이 비던 것.
- 그림 44장, `map/extra.png`·`index.json` 다시 묶음.

## 2026-10-24 장면 성벽·성문을 3D로 다시 (형식 2)

- 결정: 형식 2 맵의 성벽은 작은 칸 하나를 통째로 그린 블록, 성문은 작은 칸 10개를 칸마다 나눈 조각으로 바꾼다 · 옛 성벽 그림은 앞면 16px 띠만 잘라 써서 걷는 길과 뒤쪽이 잘려 얇게(성가퀴가 붙은 듯) 보였고, 성문 기둥이 칸 밖으로 넘쳐 이어지는 성벽과의 앞뒤가 어색했다(사용자 지적) · `presentation-scene.md`.
- `../tools/unit3d/render.py`: `render(..., owner=, owners=)` — 모델 좌표로 각 픽셀을 차지한 부분을 알려 준다(기존 호출은 그대로) — 그림을 칸 단위로 나누기 위해.
- `../assets_candidate/tools/gen_3d_castle.py`: 블록 키트(`--write2`, `--preview2`): `swall2_u`·`swall2_v`, `sgate2_{open,closed}_{u,v}_{0..9}`. 높이 3.2·두께 1칸·성문 구조는 옛 것과 같다. `../assets_candidate/tiles/tiles.json`과 새 그림 44장, `build_extra.py`로 `map/extra.png`·`index.json`을 다시 묶음.
- `internal/scenemap/plan.go`·`catalog.go`·`walk.go`, `assets/graphics/scene.json`: 성문 조각은 모두 그 칸 성벽 블록을 대신한다(가장자리 조각 예외와 앞뒤 비교 삭제), 회전 시 조각 순서는 뒤집기, `gates`는 물체 이름 → 조각 이름, 통로 칸은 `gate_passage`.
- `assets/graphics/maps/S_castle_town.json`: u 방향 성벽 줄을 뒤 모서리 칸(−1, −1)부터 — 두꺼운 성벽에서 모서리가 비지 않게.
- `internal/scenemap/plan_test.go`, `internal/gui/scene_maps_test.go`: 새 그림 이름과 성문 조각 자리.

## 2026-10-24 성문 앞쪽 기둥과 성벽의 앞뒤

- `internal/scenemap/plan.go`: 성문 가장자리 조각(기둥 끝)과 성벽 조각이 한 칸에 있으면 깊이로 순서를 정한다: 그 칸이 성문 중심보다 가까우면 성벽을 나중에 — 성 안 민가·탁군처럼 성문 앞쪽(화면 왼쪽 아래)으로 성벽이 이어지는 곳에서 성문 기둥이 더 가까운 성벽 위에 그려지던 것. 옛 `seat_gates`의 "가장자리 조각은 성벽 조각 뒤에" 규칙은 뒤쪽 끝에만 맞았다. 성 안 민가 비교 차이 14,391 → 15,198픽셀(의도).
- `docs/presentation-scene.md`: 위 규칙.

## 2026-10-24 형식 2 둘러보기 데모 `cmd/_town2`

- `cmd/_town2/main.go`·`internal/gui/tour.go`·`uidemo_tour.go`·`game.go`(새 파일·연결): 유비가 형식 2 장면 맵을 작은 칸 단위로 걸어 다니고, 출구(이름판·건물·출구 자리)를 누르면 다음 맵으로 가는 데모 — 새 규칙으로 그린 맵을 직접 걸으며 보기 위해. 사람·대사는 없다.
- `internal/scenemap/walk.go`(새 파일), `assets/graphics/scene.json`(`walkable`): 걸을 수 있는 작은 칸을 땅 글자·높이·물체 footprint·성벽 줄(성문 통로는 열림)로 정하는 규칙 — 마을 파일의 `Footprints`·`Ground` 목록 같은 따로 둔 데이터 없이 맵 규칙에서 바로 정하기 위해.
- `assets/towns/tour2.json`(새 파일): 탁군 사본 6곳·관문·성 안 민가·군막과 출구.
- `assets/graphics/maps/S_zhuo2.json` 외 5개(새 파일), `index.json`: 옛 탁군 맵의 형식 2 사본 — 원본과 `cmd/_town`을 그대로 두기 위해.
- `tools/scene_maps/scene_v2.py`: `--copy <접미어>`로 사본을 만들고 `index.json`의 `maps`에 올린다.
- `internal/scenemap/plan_test.go`(`TestWalkable`), `internal/gui/scene_maps_test.go`(`TestTourAreas`): 관문의 길·절벽·성벽·성문 통로·망루 아래, 둘러보기 지역마다 출구에 닿는지.
- `docs/presentation-town.md`: 둘러보기 사용법과 데이터.

## 2026-10-24 장면 렌더링 규칙과 장면 맵 형식 2 (계획 2026_10_24_scene_render 1~3단계)

- 결정: 장면 맵의 그리기 규칙을 Go 패키지 `internal/scenemap` 한 곳에 두고, 뷰어(`cmd/_scene`)와 게임(`internal/gui`)이 같은 그리기 목록을 쓴다 · 계획은 뷰어(JS)와 게임(Go)에 같게 두 번 구현하고 비교 시험으로 맞추는 것이었으나, 한 곳에 두면 어긋날 일이 없다 · `presentation-scene.md`, `tools-scene-viewer.md`.
- `internal/scenemap/format.go`·`catalog.go`·`plan.go`·`order.go`: 형식 2(땅 글자·높이·물체·성벽 줄)를 읽어 평면층 → 입체층 순서의 그리기 목록을 만든다. 바닥은 입체층을 덮지 않고, 입체층은 footprint 앞 모서리·높이·종류·화면 x로, 여러 칸 물체는 footprint 앞뒤로 정렬한다. 높은 땅 블록·성문 조각·모서리 그림자·절벽 밑동 띠를 규칙으로 고르고, 회전은 데이터를 돌린 뒤 같은 규칙을 쓴다 — 맵마다 붙던 예외(앞 절벽을 반 칸 늦게 그리기, 성벽 `_up`, 회전 시 성문 조각·그림자 숨김)를 없애기 위해.
- `internal/scenemap/scenery.go`, `internal/gui/field_scenery.go`: 바닥 장식(풀·꽃·돌·물가)의 흩뿌리기 계산을 패키지로 옮겨 전투 맵·장면 맵(게임)·뷰어가 같은 함수를 쓴다 — 장면 맵 장식을 뷰어와 게임이 같게 그리기 위해. 전투 맵의 결과는 그대로다.
- `assets/graphics/scene.json`(새 파일): 땅 글자의 이음 성질, 실내 바닥 글자(`T`·`W`·`P`·`C`)와 포석 `i`, 높이 단계 2(높은 절벽), 성벽 계열, 성문, 모서리 그림자 위치, 여러 칸 물체의 footprint — 물체·규칙 정보를 맵이 아니라 목록에 두기 위해.
- `assets/graphics/maps/S_checkpoint.json`·`S_tent_mid.json`·`S_castle_town.json`: 형식 2로 옮김(197KB→7.4KB, 8KB→1KB, 114KB→4KB) — 시험 맵 셋. `S_checkpoint_closed`·`S_castle_town_burnt`는 아직 옛 형식.
- `tools/scene_maps/scene_v2.py`(새 파일): 옛 맵(파일 또는 git 판)을 형식 2로 옮김. 물체 위치는 옛 뷰어가 그리던 픽셀에 맞춰 반올림한다 — 4단계에서 나머지 맵에도 쓰기 위해.
- `tools/scene_maps/build.py`: `floor_half`가 음수 짝수를 한 칸 틀리게 내림하던 버그 수정 — 맵 바깥 가장자리에 물 테두리가 생기던 원인.
- `tools/scene_maps/compose.py`: 이미 형식 2인 맵은 덮어쓰지 않음 — 4단계에서 도구를 형식 2로 바꾸기 전까지 시험 맵을 지키기 위해.
- `tools/build_extra.py`, `assets/graphics/index.json`: 성문 조각의 `gate_offset`을 넘김. `../assets_candidate/tiles/tiles.json`(휘장·병풍)과 `../tools/unit3d/props.py`·`index.json`(방 벽 `wall_*`)에 `"shadow": false` — 그림자를 이름으로 거르던 게임 코드의 예외를 데이터로 옮기기 위해.
- `internal/gui/field_scene.go`(새 파일)·`field.go`·`assets.go`·`editor.go`: 형식 2 맵은 평면층을 한 번 구워 두고, 입체층 조각(여러 그림인 블록은 미리 한 장으로 합침)을 사람과 함께 `scenemap.Order`로 정렬해 그린다. 높은 땅 위의 사람은 그 높이만큼 올린다. 물체 그림자의 `wall_`·`curtain_`·`screen_` 이름 예외를 지움 — 뷰어와 같은 그림을 내기 위해.
- `internal/gui/scene_maps_test.go`: 옛 관문 형식 시험을 지우고, 게임 Field의 입체층 목록이 규칙 패키지 목록과 같은지·관문 성벽 앞뒤의 사람 순서를 시험. 관문 그리기 벤치마크: 맵 전체 1.25ms, 1280×720 화면 약 1.0ms(옛 형식 0.65ms; 높은 땅 2,340칸이 각자 정렬되는 비용) — 성능 기록.
- `internal/scenemap/plan_test.go`(새 파일): 회전, 정렬, 성문 조각, 모서리 그림자, 실내 바닥 시험.
- `internal/cli/scenes.go`, `../.claude/skills/scene-staging/check_scenes.py`: 형식 2 맵을 읽음(실내 바닥 글자는 설 수 있는 곳) — 텍스트판 장면 지도와 배치 검사가 계속 돌게 하기 위해. 배치 검사 0건.
- `cmd/_scene/main.go`·`static/viewer.js`·`index.html`·`style.css`·`legacy.js`(새 파일): 형식 2는 규칙 목록으로 그리고, 층 단계·새 규칙/기존/비교 보기·장식·footprint·정렬 번호 표시를 더함. 옛 형식은 옛 코드(`legacy.js`)로 그대로 — 기존 데이터와 픽셀로 비교하기 위해. 비교 기준은 태그 `scene-render-base`(백업 커밋 46282a6).
- 비교 결과(장식 없이, 0°): 관문 6,922·군막 6,423·성 안 민가 14,391픽셀이 다르고, 모두 이유가 있다: 바닥이 덮던 물체 발치·절벽 밑동 띠, 마루 틈의 풀, 옛 `floor_half` 버그의 가장자리 물 테두리, 맵 바깥에 지던 밑동 띠, 포석, 모서리 그림자 세로 1px(두 맵의 옛 위치가 서로 달랐다), 윗면 외곽선 끝 반투명 픽셀. 회전하면 미세 위치를 정수 픽셀로 적은 탓에 소품이 1px 밀리는 곳이 있다.
- `docs/presentation-scene.md`·`tools-scene-viewer.md`·`tools-build.md`: 형식 2와 그리기 규칙, 뷰어 사용법, 변환 도구.

## 2026-10-24 공통 장면 맵 뷰어

- `cmd/_scene/main.go`: `S_` 장면 맵 40개와 게임 그림 자료를 제공하는 로컬 뷰어 서버 추가 — 관문 외 장면도 같은 화면에서 고르기 위해.
- `cmd/_scene/static/index.html`·`style.css`·`viewer.js`: 바닥·장식·소품을 공통 순서로 그리고 배율·스크롤·회전·바닥 기준 커서와 하이라이트를 제공; 자유 소품은 작은 칸 중심, 면 소품은 피벗 보정, 높은 절벽은 한 번 출력 — 확정한 관문 그리기 규칙을 비교 스위치 없이 여러 장면에 적용하기 위해.
- `docs/tools-scene-viewer.md`: 실행법과 기존 `props` 장면의 좌표 처리 범위를 설명 — 맵 자료 형식에 따른 화면 의미를 기록하기 위해.
- `docs/README.md`: 공통 장면 맵 뷰어 문서 연결 — 도구를 찾기 쉽게 하기 위해.
- `docs/history.md`: 변경 파일과 이유를 기록 — 공통 뷰어 추가 이력을 남기기 위해.

## 2026-10-24 관문 장면 기본 배치 확정

- `assets/graphics/maps/S_checkpoint.json`·`S_checkpoint_closed.json`: `small_snap: true`, `cliff_repeat: false`를 저장 — 자유 소품을 작은 칸 중심에 놓고 절벽을 한 번만 그리기 위해.
- `tools/scene_maps/compose.py`: 관문 맵을 다시 생성해도 같은 기본 설정을 기록 — 재생성 후 장면 출력이 달라지지 않게 하기 위해.
- `internal/gui/assets.go`·`field.go`: 맵의 두 설정을 읽어 자유 소품 위치와 절벽 출력 횟수에 적용 — 실제 장면이 선택한 배치를 사용하게 하기 위해.
- `internal/gui/scene_maps_test.go`: 관문 두 상태의 설정과 소품 좌표를 검사하고 절벽 한 번 그리기 벤치마크를 기록 — 장면 출력 회귀를 확인하기 위해.
- `docs/S_checkpoint.html`: 기본 선택을 `끄기`·`반올림 O`·`작은 칸 기준`으로 맞추고 장면 설정을 표시 — 비교 화면의 첫 상태를 실제 장면과 일치시키기 위해.
- `docs/scene-tile-faces.md`·`presentation-scene.md`: 관문 장면의 배치 설정과 절벽 출력 횟수를 설명 — 자료와 출력 규칙을 분명히 하기 위해.
- `docs/history.md`: 변경 파일과 이유를 기록 — 관문 장면 기본 설정의 이력을 남기기 위해.


## 2026-10-24 관문 회전 시 바닥·절벽 논리 좌표 정렬

- `docs/S_checkpoint.html`: 바닥 조각의 위 꼭짓점 대신 조각 중심을 소품과 같은 논리 좌표계에서 회전하고 다시 꼭짓점으로 변환 — 90°·180°·270°에서 바닥과 절벽이 대각선 격자만큼 어긋나던 문제를 해결하기 위해.
- `docs/scene-tile-faces.md`: 바닥 조각 중심을 기준으로 하는 회전 공식을 기록 — 각 회전 방향에서 바닥 2×2조각과 면 소품의 중심을 일치시키기 위해.
- `docs/history.md`: 회전 좌표 수정 이력 기록 — 관문 뷰어의 기준 좌표 변경을 추적하기 위해.

## 2026-10-24 관문 절벽 겹그리기 비교 스위치

- `docs/S_checkpoint.html`: 높은 절벽 그림을 현재처럼 두 번 그리거나 원래 위치에 한 번만 그리는 버튼을 추가하고 커서 하이라이트도 선택에 맞춰 변경 — 모서리의 중복 천장·벽면 원인을 화면에서 비교하기 위해.
- `docs/history.md`: 비교 스위치 변경 이력을 기록 — 관문 뷰어의 진단 기능을 추적하기 위해.

## 2026-10-24 관문 바닥 기준 포인팅과 절벽 윗면 높이

- `docs/S_checkpoint.html`: 커서 칸을 천장·벽 높이와 무관하게 원래 바닥 평면으로 역투영하고 벽 픽셀은 별도 표시; 절벽 그림의 윗부분을 이어 그려 146px 천장과 맞춤 — 높은 천장 때문에 아래 칸을 가리킬 수 없던 문제와 윗면의 높이 차이를 해결하기 위해.
- `internal/gui/field.go`: 관문 고지대 천장을 146px 올리고 높은 절벽의 윗부분을 8px 이어 그리되 밑동은 유지 — 게임 화면에서도 천장·절벽 높이와 접지를 맞추기 위해.
- `docs/scene-tile-faces.md`: 바닥 기준 포인팅과 천장·절벽의 픽셀 높이 및 이음 방식을 기록 — 좌표와 높이의 의미를 분명히 하기 위해.
- `docs/history.md`: 변경 파일과 이유를 기록 — 관문 렌더링 수정 이력을 남기기 위해.

## 2026-10-24 관문 벽면 위 커서 선택 복구

- `docs/S_checkpoint.html`: 바닥·천장뿐 아니라 실제 그려진 절벽·성벽·소품의 불투명 픽셀을 커서로 선택하고 해당 칸의 면과 천장을 함께 하이라이트; 파일에서 직접 열어도 동작하도록 그림의 작은 불투명 비트 마스크를 문서에 포함 — 벽 그림 위에서 선택이 끊기던 문제를 해결하기 위해.
- `docs/history.md`: 벽면 선택 복구 이유를 기록 — 뷰어의 진단 동작 변경을 추적하기 위해.

## 2026-10-24 관문 바닥 타일 하이라이트

- `docs/S_checkpoint.html`: 그려진 바닥 조각의 순서를 이용해 커서 아래 실제 지면·고지대 천장 칸을 고르고, 해당 칸의 바닥을 소품과 같은 2초 주기로 흰색 펄스 표시 — 높아진 천장의 위치와 바닥·벽 이음을 눈으로 확인하기 위해.
- `docs/history.md`: 바닥 선택과 하이라이트 변경 이유를 기록 — 관문 뷰어의 진단 기능 이력을 남기기 위해.

## 2026-10-24 관문 고지대 천장과 뒤쪽 경계선

- `tools/scene_maps/compose.py`: 절벽을 흙 지형으로 바꾸기 전에 작은 칸별 고지대 여부를 `highland`에 보존 — 벽이 없는 내부 칸에도 천장을 그리기 위해.
- `assets/graphics/maps/S_checkpoint.json`·`S_checkpoint_closed.json`: 두 문 상태에 같은 고지대 행을 저장 — 천장 판정과 절벽 면 판정을 분리하기 위해.
- `internal/gui/assets.go`·`field.go`: 고지대 천장을 실제 절벽 윗면 높이에 출력하고 같은 화면 깊이의 조각을 미리 묶으며 0°의 NW·NE 노출 면에 얇은 선을 그림 — 낮은 이웃만 벽을 갖게 하면서 매 프레임 그리기 비용을 줄이기 위해.
- `internal/gui/scene_maps_test.go`: 내부 천장·낮은 이웃·닫힌 문 자료를 검사하고 그리기 비용을 측정 — 경계 규칙과 성능을 확인하기 위해.
- `docs/S_checkpoint.html`: 네 회전의 고지대 천장과 뒤쪽 외곽선을 표시하고 배치 순서 설명을 갱신 — 각 방향의 지형을 직접 확인하기 위해.
- `docs/scene-tile-faces.md`·`presentation-scene.md`: 천장과 벽의 독립 규칙 및 높이·정렬 방식을 기록 — 장면 맵 자료 의미를 명확히 하기 위해.
- `docs/history.md`: 변경 파일과 이유를 기록 — 고지대 표현 결정의 경위를 남기기 위해.

## 2026-10-24 관문 고지대의 원본 노출 면과 회전 표시

- `tools/scene_maps/compose.py`: 고지대 네 이웃과 그림 범위 밖을 비교해 원본 NW·NE·SE·SW 면을 기록하고 앞쪽 면의 강제 뒤집기를 제거 — 같은 고지대 사이에 벽이 생기지 않고 90° 왼쪽 및 270° 모서리의 면을 정확히 돌리기 위해.
- `assets/graphics/maps/S_checkpoint.json`·`S_checkpoint_closed.json`: 두 문 상태의 절벽 마스크를 원본 고지대 이웃 관계로 재생성하고 새 동쪽 절벽 발치 그림자를 저장 — `(-18,n)`과 `(41,15)`를 포함한 네 경계를 같은 규칙으로 정의하기 위해.
- `internal/gui/field.go`·`scene_maps_test.go`: 기본 0° 카메라에서 화면을 등진 절벽 면을 생략하고 경계·모서리 자료를 검사 — 높은 바닥 위에 뒷면 외곽선이 나타나지 않게 하기 위해.
- `docs/S_checkpoint.html`: 내장 맵과 회전별 면·발치 그림자 선택을 갱신하고 반대 방향 그림이 없는 모서리 그림자를 숨기며 실제 바닥 범위를 명시 — 90°·270° 비교와 좌표 확인을 정확하게 하기 위해.
- `docs/scene-tile-faces.md`·`presentation-scene.md`: 고지대와 노출 면의 구분 및 회전 규칙 설명 — 절벽 타일의 의미를 배치·렌더 문서에 반영하기 위해.
- `docs/history.md`: 고지대 면 판정 변경 이력 기록 — 파일별 수정 이유를 남기기 위해.

## 2026-10-24 관문 절벽의 남동쪽·남서쪽 끝과 윗면 경계

- `tools/scene_maps/compose.py`: 맵 동쪽·남쪽 바깥을 열린 공간으로 판정해 `SE`·`SW` 절벽 면을 만들고 면이 없는 내부 절벽 그림을 생략 — 바깥 모서리의 암벽을 채우고 높은 바닥의 불필요한 외곽선을 없애기 위해.
- `assets/graphics/maps/S_checkpoint.json`·`S_checkpoint_closed.json`: `(41,n)`, `(n,33)`의 절벽 면과 `(41,33)` 두 면 모서리를 저장하고 내부 `tcliff_00_*`을 제거 — 두 문 상태에서 같은 지형 경계를 표시하기 위해.
- `docs/S_checkpoint.html`: 갱신한 맵 데이터와 절벽 끝 설명을 반영하고 회전 시 화면을 등진 외곽 면을 숨김 — 네 방향 뷰어에서 바깥 경계를 선 조각 없이 확인하기 위해.
- `internal/gui/scene_maps_test.go`: 동쪽·남쪽 면, 모서리, 내부 윗면 생략을 검사 — 절벽 끝이 다시 비거나 외곽선이 생기지 않게 하기 위해.
- `docs/scene-tile-faces.md`: 외곽 면과 내부 바닥의 구분 기록 — 작은 칸 면 배치 규칙을 명확히 하기 위해.
- `docs/history.md`: 절벽 경계 변경 이력 기록 — 파일별 수정 이유를 남기기 위해.

## 2026-10-24 관문 앞쪽 절벽의 장면 높이 복원

- `tools/scene_maps/compose.py`: 앞쪽 절벽을 높은 그림으로 바꾸고 원래 바닥 접점과 `NE` 면 소유를 유지 — 관문 앞 절벽을 뒤쪽과 같은 장면 높이로 표시하기 위해.
- `assets/graphics/maps/S_checkpoint.json`·`S_checkpoint_closed.json`: 두 문 상태의 앞쪽 절벽 이름과 피벗 보정을 높은 그림에 맞게 갱신 — 게임에서도 절벽이 관문 앞을 실제 높이로 가리게 하기 위해.
- `docs/S_checkpoint.html`: 내장 맵과 회전별 절벽 그림 선택을 갱신하고 자연스러운 가림을 유지 — 네 각도에서 같은 높이의 절벽을 검토하기 위해.
- `internal/gui/scene_maps_test.go`: 앞쪽 절벽의 그림·소유 면·바닥 보정을 확인 — 낮은 절벽으로 되돌아가지 않게 하기 위해.
- `docs/scene-tile-faces.md`·`presentation-scene.md`: 앞뒤 절벽 높이와 가림 규칙 설명 수정 — 자료 형식과 장면 문서를 현재 배치에 맞추기 위해.
- `docs/history.md`: 절벽 높이 변경 이력 기록 — 파일별 수정 이유를 남기기 위해.

## 2026-10-24 관문 회전 화면의 절벽 접점과 성문 끝 정리

- `docs/S_checkpoint.html`: 낮은 절벽의 늦은 그리기 보정을 회전 후 화면 좌표에 적용하고 180°·270°에서는 앞뒤 절벽의 높이를 화면 방향에 맞춰 바꾸며 반대편 그림이 없는 성문 끝 조각을 숨김 — `(17,15)` 주변 절벽이 두 칸 아래로 밀리고 관문 오른쪽이 깨져 보이던 문제를 바로잡기 위해.
- `docs/history.md`: 회전 화면 수정 내역 기록 — 파일별 수정 이유를 남기기 위해.

## 2026-10-24 관문 절벽·성벽·그림자의 작은 칸 면 배치

- `docs/scene-tile-faces.md`: 작은 바닥 칸의 SW·SE·NW·NE 면 좌표, 면별 그림 소유 관계와 관문 확인 기준 기록 — 구조물과 그림자의 위치를 바닥 칸에 명시적으로 연결하기 위해.
- `tools/scene_maps/compose.py`: 절벽의 열린 면·성벽·성문·접촉 그림자·삼각형 그림자를 `small_faces`로 내보냄 — 구조물과 그림자의 소속 칸·면을 명시하기 위해.
- `tools/scene_maps/tall_cliff.py`·`assets_candidate/tiles/tcliff_*.png`: 높은 절벽 생성에서 잘리던 밑단 10px를 복구하고 기준점은 유지 — 절벽 아래 타일의 이음새를 온전히 그리기 위해.
- `assets/graphics/map/extra.png`: 복구한 높은 절벽 그림만 기존 아틀라스 칸에 다시 채움 — 게임 런타임과 HTML에 같은 절벽 그림을 사용하기 위해.
- `assets/graphics/maps/S_checkpoint.json`·`S_checkpoint_closed.json`: 두 문 상태에 200개의 면 배치 항목을 저장하고 삼각형 그림자를 `(18~22,1)`의 SW 면에 귀속 — 게임과 뷰어가 같은 면 자료를 읽게 하기 위해.
- `internal/gui/assets.go`·`field.go`·`scene_maps_test.go`: 면 항목을 읽어 칸의 면 중심에서 렌더하고 관문·절벽·그림자 소유 칸을 확인 — 런타임에 면 배치 규칙을 적용하기 위해.
- `docs/S_checkpoint.html`: 면 배치를 읽고 반올림·회전·마우스 강조에서 소속 면을 표시 — 관문 이음새를 작은 칸과 면별로 살펴보기 위해.
- `docs/scene-small-grid-trial.md`·`presentation-scene.md`: `small_faces` 자료 형식과 관문 적용 범위 설명 — 장면 맵 문서를 실제 배치 방식에 맞추기 위해.
- `docs/history.md`: 작은 칸 면 배치 변경 이력 기록 — 파일별 수정 이유를 남기기 위해.

## 2026-10-24 관문 해설 화면의 절벽 높이·좌표·회전 비교

- `docs/S_checkpoint.html`: 절벽 그림을 픽셀 단위로 올리는 슬라이더, 커서의 원본 작은 칸·논리 좌표 표시, 0°·90°·180°·270° 회전과 방향별 바닥 경계·절벽·성벽·성문 그림 전환 추가 — 절벽 높이와 사방 배치를 한 화면에서 검토하기 위해.
- `docs/history.md`: 관문 해설 화면 조작 기능의 변경 이유 기록 — 문서 변경 이력을 남기기 위해.

## 2026-10-24 관문 성벽의 바닥 정렬과 남서쪽 끝 조정

- `tools/scene_maps/compose.py`: 성벽·성문 중심을 작은 바닥 칸에 맞게 8px 올리고 앞쪽 언덕 턱에서 성벽 줄을 끝내며 작은 격자 보정 기준을 바닥 칸 중심으로 바꿈 — 관문과 성벽의 이음 및 정수 배치 기준을 바로잡기 위해.
- `assets/graphics/maps/S_checkpoint.json`·`S_checkpoint_closed.json`: 두 문 상태의 성벽·성문·모서리 그림자 기준점을 옮기고 언덕까지 이어지던 성벽 20조각을 제거하며 기존 소품의 화면 위치를 새 보정값으로 보존 — 실제 장면 배치를 생성 설정에 맞추기 위해.
- `internal/gui/assets.go`: `small_props` 정수 칸을 바닥 작은 칸 중심에서 읽도록 변경 — 반올림 배치가 바닥에서 반 칸 아래로 밀리지 않게 하기 위해.
- `internal/gui/scene_maps_test.go`: 두 문 상태의 새 위치와 성벽 끝 범위를 확인 — 관문 배치가 다시 어긋나지 않게 하기 위해.
- `docs/S_checkpoint.html`: 바뀐 맵 데이터를 다시 넣고 바닥 칸 중심 기준의 반올림 배치 및 관문 위치 설명을 갱신 — 전체 맵 뷰어가 게임 배치와 일치하게 하기 위해.
- `docs/scene-small-grid-trial.md`: 작은 격자 중심의 변환식을 바닥 칸 중심으로 수정 — 좌표 자료 형식을 정확히 설명하기 위해.
- `docs/presentation-scene.md`: 관문 좌표와 언덕 앞 성벽 끝을 갱신 — 장면 배치 규칙을 현재 맵에 맞추기 위해.
- `docs/history.md`: 관문 정렬 변경 기록 — 수정 이유를 남기기 위해.

## 2026-10-24 관문 장면의 작은 배치 격자 시도

- `docs/scene-small-grid-trial.md`: 관문 두 맵의 정수 작은 칸·픽셀 보정 형식과 확인 기준 기록 — 논리 칸의 2×2 격자를 소품 배치에도 적용하기 위해.
- `tools/scene_maps/compose.py`: 관문 소품을 `small_props`로 변환해 내보내는 단계 추가 — 절벽·성문 조각을 정수 작은 칸에 배치하고 기존 픽셀 위치를 보존하기 위해.
- `assets/graphics/maps/S_checkpoint.json`·`S_checkpoint_closed.json`: 2,456개 소품을 작은 칸 정수 좌표와 픽셀 보정으로 저장 — 관문 두 상태에서 새 배치 형식을 시험하기 위해.
- `internal/gui/assets.go`·`scene_maps_test.go`: `small_props`를 기존 소품 좌표로 읽고 관문의 절벽·성문·일반 소품 위치를 확인 — 새 형식과 기존 장면 맵을 함께 읽기 위해.
- `docs/S_checkpoint.html`: 작은 칸 위치의 소품을 표시하고 인물의 2×2 점유 범위를 마우스 강조에 표시 — 배치 격자를 전체 맵에서 살펴보기 위해.
- `docs/S_checkpoint.html`: 반올림 O에서도 작은 칸 `(U,V)`를 유지하고 픽셀 보정만 제거 — 이웃 절벽 조각이 큰 칸 정수화 때문에 같은 위치로 합쳐지던 비교 화면을 바로잡기 위해.
- `docs/presentation-scene.md`: 관문 맵의 `small_props` 형식과 시도 범위 설명 — 장면 맵의 현재 자료 형식을 명확히 하기 위해.
- `docs/history.md`: 작은 배치 격자 시도 변경 이력 기록 — 파일별 변경 이유를 남기기 위해.

## 2026-10-24 관문 맵 렌더링 해설

- `docs/S_checkpoint.html`: `S_checkpoint.json`의 바닥·장식·소품을 게임 타일과 소품 그림으로 단계별 재구성하고 좌표·깊이 정렬 방식을 설명 — 관문 맵의 완성 모습과 그리는 과정을 한 문서에서 확인하기 위해.
- `docs/S_checkpoint.html`: 망루·게시판의 원래 소수 좌표와 정수 칸 반올림 배치를 같은 배경에서 확대 비교 — 좌표를 정수로 바꿀 때 소품이 실제로 얼마나 이동하는지 보여 주기 위해.
- `docs/S_checkpoint.html`: 부분 확대 비교를 스크롤 가능한 전체 맵 뷰어로 바꾸고 ×1·×2·×4·×8 배율, 전체 소품 좌표 반올림 전환, 마우스를 올린 칸의 소품을 2초 주기 사인 곡선으로 하얗게 강조하는 기능 추가 — 관문 전체의 이음새와 칸별 배치를 직접 탐색하기 위해.
- `docs/history.md`: 관문 맵 해설 HTML 추가 기록 — 문서 변경 이력을 남기기 위해.

## 2026-10-24 마을 걷기의 클릭 고리를 도트 시트로, 바닥에

결정 · 누른 타일에 퍼지는 고리를 화면 위 벡터 선 대신 알파 있는 도트 시트(`click_ring`, 금빛 고리 한 겹)로 그리고, 맵 바닥 층에 깐다 · 이유: 사용자 제안("알파값 있는 스프라이트로 애니메이션"), 금빛 한 겹·바닥으로 정함. 효과는 픽셀 시트, 벡터는 맵 칸 도형만이라는 기준과도 맞다 · 영향받는 문서: presentation-town.md, ver5-fx README
- `../tools/spritetool/assets/ver5-fx/seed.py`·`settings.json`·`pixels.json`: `click_ring` 48×26, 8프레임, 감속 퍼짐, 프레임별 알파 1 → 0.18, 밝은 금 `#ffd166` 위 짙은 금 `#a8741e` 테두리
- `assets/graphics/effects/fx.*`: fx 시트만 다시 구움(`build_effects.py`의 다른 시트는 건드리지 않음)
- `internal/gui/field.go`: `groundMarks` — 그림자 위·서 있는 것 아래에 까는 그림
- `internal/gui/town.go`: 벡터 고리(`strokeEllipse`)를 지우고 `click_ring` 프레임을 누른 타일 가운데 바닥에

## 2026-10-24 장수 초상 화풍 시안 롤백

- `tools/illustrations/portraits/painted/*`: 유화풍 장수 초상 후보와 프롬프트를 제거 — 기존 수묵 담채 초상을 유지하기 위해
- `tools/illustrations/portraits/sheets/{watercolor-six-rough,watercolor-six-broad-brush,crayon-six}*`: 수채·과슈·크레파스 6인 시트와 프롬프트를 제거 — 화풍 시안을 롤백하기 위해
- `ver5/docs/history.md`: 시안 추가 기록을 롤백 기록으로 정리 — 삭제된 파일을 현행 제작물로 오해하지 않도록

## 2026-10-24 소품 그림자 끄기 속성, 관문 앞쪽 기둥과 앞 절벽 잇기

결정 · 장면 소품 밑에 엔진이 까는 타원 땅 그림자는 이름 접두어 대신 index.json(`extra`) 항목의 `"shadow": false`로 끈다. 관문 앞 절벽은 반 칸 늦게 그려지는 같은 절벽 그림으로 깔아 성문 앞쪽 기둥 밑동을 덮게 한다 · 이유: 사용자 "삼각형 그림자와 밑동 띠 밑에 동그란 그림자가 또 깔린다", "성문 앞쪽 끝과 앞쪽 절벽이 끊어져 있다". 앞 절벽을 v≥8로 물린 뒤로 기둥과 절벽 사이에 땅이 보였고, v≥7.5에 두면 기둥 조각이 절벽 턱보다 늦게 그려져 턱 위로 삐져나왔다 · 영향받는 문서: presentation-scene.md
- `internal/gui/assets.go`: `propEntry.Shadow`, `Prop.NoShadow`; `field.go`는 `tcliff_` 접두어 예외 대신 `NoShadow`를 봄; `scene.go`의 비트 소품 그림자도 같음
- `tools/build_extra.py`: tiles.json의 `shadow: false`를 index.json에 옮김; `tall_cliff.py`·`join_overlay.py`의 그림에 `shadow: false`
- `tools/scene_maps/tall_cliff.py`: `lcliff_<mask>_<variant>`(원래 높이, 기준점 16px 아래); `compose.tall_cliffs(..., kind='lcliff')`는 기준점을 반 칸 뒤로 옮겨 놓아 그림은 제자리, 그리기 순서만 반 칸 늦음. `S_checkpoint`의 앞 절벽(v≥7.5) 전체에 적용

## 2026-10-24 모서리 그림자를 삼각형으로, 절벽 밑동 그림자, 관문 양쪽을 절벽에 붙임

결정 · 해를 서북서에 두고, 안쪽 모서리에서 왼쪽 면이 오른쪽 면에 드리우는 그림자를 또렷한 직선 경계의 반투명 삼각형으로 그린다. 절벽이 바닥과 만나는 곳에는 밑동 그림자 띠를 깐다. 관문의 양 끝이 절벽에 닿게 성문과 길을 반 칸 옮긴다 · 이유: 사용자 "디더링하는 식이 아니라 알파값을 가진 걸로", "그림자가 절벽에 삼각형처럼", "관문 왼쪽이 절벽과 떨어져 있어", "절벽과 바닥 사이 그림자가 없으니 좀 어색해". 엔진(패킹·로더·그리기)은 부분 알파를 그대로 살린다. 점무늬는 앞 판 덧그림이 밑동 기울기를 열마다 반올림하고 알파를 열마다 바꿔 생긴 것이었다 · 영향받는 문서: presentation-scene.md, tools-build.md
- `tools/scene_maps/join_overlay.py`: 다시 씀. `jshade_<높이>_<j>`(삼각형, 반 칸 조각), `cfoot_sw`·`cfoot_se`(바닥 층). 앞 판의 `join_*` 80장은 지움
- `tools/scene_maps/compose.py`: `corner_shadow`, `wall_corners`(앞 판 `join_overlays` 대신), `cliff_feet`. `S_checkpoint`는 성문 (8.5, 4.5), 길 v≈4~5, 성벽 v 1.0~7.25, 앞 절벽 v≥8. 앞 절벽을 v≥7.5에 두면 성문 앞쪽 기둥의 왼쪽 조각이 절벽 턱 위로 삐져 나왔다. `S_castle_town`·`_burnt` 뒤쪽 성벽 모서리에 모서리 그림자를 넣음

## 2026-10-24 이음 덧그림: 구조물이 높은 면에 붙는 자리의 외곽선과 그림자

결정 · 구조물과 절벽이 붙는 세로 이음선에는 알파만으로 된 덧그림을 얹어 외곽선과 그림자를 준다. 그림 색이 없으므로 어떤 구조물·면 조합에도 쓸 수 있다. 외곽선은 픽셀로 찍고, 부드러운 알파는 파이썬으로 계산한다 · 이유: 사용자 "성벽이랑 절벽이랑 이어지는 부분에 외곽선을 주고 그림자도 있었으면 해. 다만 이게 타일로써 범용적으로 쓸 수 있게끔 알파값이었으면 좋겠어" · 영향받는 문서: presentation-scene.md, tools-build.md
- `tools/scene_maps/join_overlay.py`(새): 이음선 1px 외곽선, 오른쪽 면 그림자(16px 폭, 이음에서·위로 갈수록 옅음, 면 축의 밑동 기울기를 따름), 맨 아래 단의 접촉 그림자. 면 축 조합 uu·uv·vu·vv × 8px 단 20개 = 80장
- `tools/scene_maps/compose.py`: `join_overlays` — 성벽·성문 줄의 뒤쪽 끝 너머 반 칸이 절벽이면, 끝 조각의 가장자리 열(그림의 알파에서 밑동·꼭대기를 잼)에 끝 조각 높이만큼 단을 쌓음. `S_checkpoint`(+닫힌 판)에 적용
- 시험 합성(맵은 바꾸지 않음): u 방향 성벽 끝이 왼쪽 절벽에 닿는 경우, 집이 높은 절벽 앞에 선 경우

## 2026-10-24 관문 양옆 절벽: 전투 맵 절벽을 높게 쌓아서

결정 · 관문 너머 절벽은 전투 맵 절벽 칸의 그림을 그대로 쓰고 바위 면 행만 열두 단 더 쌓아 관문 지붕보다 조금 높게 한다. 길 이쪽 절벽은 한 단 그대로 둔다 · 이유: 처음에 3D 블록아웃을 참고로 codex가 그린 절벽을 도트로 바꿔 썼는데, 사용자가 "안 어울린다"며 기존 절벽을 수직으로 더 쌓으라고 했다(그 그림과 도구 `gen_3d_cliff.py`·`pixelize_cliff.py`·`sources/cliffs.json`은 지웠다). 3D 렌더만 쓴 절벽은 가는 띠 무늬와 밋밋한 옆면이 어설퍼서 처음부터 쓰지 않았다 · 영향받는 문서: presentation-scene.md, tools-build.md
- `tools/scene_maps/tall_cliff.py`(새): 48개 블록(16 모양 × 3 변형) → `tcliff_<mask>_<variant>`, 바위 면 행 21~31을 단마다 다음 변형에서 가져와 쌓음
- `tools/scene_maps/compose.py`: `tall_cliffs`(엔진의 blockSprite·blockVariant와 같은 규칙으로 모양·변형을 고름, 그림 밖은 절벽이 이어진다고 봄); `S_checkpoint`는 v<1 절벽을 높이고 여백을 9칸으로(절벽 끝이 땅 모서리에서 세로로 잘려 보이던 것이 화면 밖으로 감)
- `internal/gui/field.go`: `tcliff_` 소품에는 타원 땅 그림자를 깔지 않음
- 같은 높은 절벽이 어울릴 맵(바꾸지 않음): `S_pass`(거록 협곡)

## 2026-10-23 마을 걷기를 아이소메트리 타일 이동으로

결정 · 마을 걷기를 타일 단위로 바꾼다. 지역은 게임 칸 격자이고 타일마다 걸을 수 있는지 정해지며(소타일·소품 발자국·사람), 유비는 A*로 찾은 길을 따라 타일 중심에서 타일 중심으로 우하·좌상·좌하·우상 네 방향으로만 한 칸씩 걷는다 · 이유: 사용자가 "맵은 타일 위에 배치되고, 그 타일로 이동 가능/불가가 나뉘고, A*로 길을 찾아 네 방향으로 움직이게"를 요청함 · 영향받는 문서: presentation-town.md
- `internal/gui/town.go`: ¼칸 격자·직선 줄이기를 지우고 `tile`·`tileMap`(타일 판정)·A*(네 이웃, 맨해튼 길잡이)·`nearestReachable`로; 사람·표지는 맞닿은 네 타일로 감; 커서·누른 타일·`F3`을 타일 마름모로 그림
- `internal/gui/scene.go`·`player.go`: 앞서 넣은 `even`·`walkState.dur`(고른 걸음)를 되돌림 — 타일 걸음은 한 칸씩이라 장면 걸음 그대로
- `tools/scene_maps/zhuo.py`: 거리의 건물·소품을 타일 중심으로 다시 놓고, 저택 문과 뒷길을 막던 관사 등롱을 빼고, 우물 모퉁이를 넓힘
- `assets/towns/zhuo.json`: 시작·사람·표지·문 자리를 타일 위로, 노인은 큰길 동쪽(7~10)을 오감
- 타일 보기는 `F3` 대신 `R` 키·오른쪽 클릭(사용자 요청). 누른 자리 표시는 마름모 대신 처음의 퍼지는 고리를 누른 타일 가운데에(사용자가 고리가 좋았다고 함)
- `internal/gui/town_test.go`: 타일로 닿는지, `TestTilePath`(네 방향 걸음, 막힌 목표, 가장 가까운 타일)

## 2026-10-23 마을 걷기 데모: 탁군

결정 · 이야기 밖에서 유비가 탁군을 걸어 다니는 데모를 장면 화면(`scene.go`) 위에 얹는다. 지역 하나가 비트 없는 장면 하나, 사람은 배역, 유비는 경로를 걷는 배우 하나다. 클릭한 땅으로 걷고, 사람을 누르면 그 앞까지 가서 대화창으로 이야기하고, 건물을 누르면 문 앞까지 가서 그 건물 안으로 들어간다 · 이유: 사용자가 지금 로직·데이터로 RPG처럼 유비가 돌아다니는 탁군(주점·관사·무기점·도구점·저택)을 요청함 · 영향받는 문서: presentation-town.md(새), README.md
- `internal/town/town.go`(새): 마을 파일(지역·사람·표지·문·소품 발자국) 읽기, 문이 이어진 지역에 돌아오는 문이 있는지 검사
- `internal/gui/town.go`(새): 걷기 모드 — ¼칸 격자 최단 길 찾기와 곧은 다리 줄이기, 사람·건물 그림·표지·땅 클릭 판정, 대화(장면과 같은 두루마리), 문 지나기(어두워졌다 밝아짐), 건물 이름판·커서 이름, `F3` 격자 보기
- `internal/gui/game.go`: `town` 필드, `Update`·`drawFrame`이 걷기 모드로 갈림
- `internal/gui/scene.go`: `even` — 이 배우의 걸음은 길이만큼 시간이 걸림(유비가 짧은 걸음에 느려지지 않게). 이야기 장면은 그대로
- `internal/gui/player.go`: `walkState.dur` — 걸음 시간(0이면 `stepTime`)
- `internal/gui/scenario.go`·`dialogue_scroll.go`: `line.portrait` — 인물 데이터가 없는 사람(유언·추정·장세평·소쌍)의 초상 키
- `assets/towns/zhuo.json`(새): 거리·주점·관사·무기점·도구점·저택과 장비·관우·유언·추정·대장장이·상인·장세평·소쌍·백성들의 대사
- `tools/scene_maps/zhuo.py`(새): `S_zhuo`(12×10 성 안 거리)·`S_zhuo_office`·`S_weapon_shop`·`S_tool_shop`·`S_mansion`을 `compose.py`의 `room`·`outdoor`로 만들고 이 다섯 맵만 씀(다른 맵은 건드리지 않음). 문은 거리 쪽 면으로 돌림(`house_*` +v, `house_*_x` +u). 성문 형식이 바뀌면 다시 돌리면 따라감
- `assets/graphics/maps/S_zhuo.json`·`S_zhuo_office.json`·`S_weapon_shop.json`·`S_tool_shop.json`·`S_mansion.json`(새), `assets/graphics/index.json`: 맵 목록에 다섯 맵 추가
- `cmd/_town`(새): 창으로 걷기. `internal/gui/uidemo_town.go`(새): `-ui town -stage "person:장비,door:주점,…"`으로 클릭을 화면 좌표로 흉내 내 캡처
- `internal/gui/town_test.go`(새): 모든 지역에서 각 입구로부터 문·표지·말하는 사람에 닿는지
- 소품 축척: 소품 카메라 한 칸(모델 1)이 게임 칸 반이라 민가 발자국은 u 1.1·v 0.75칸. 장세평·소쌍은 장면 시트가 없어 문관 시트(`official_black_noncombat`·`official_noncombat`)를 빌림

## 2026-10-23 성문을 아치 가운데에서 갈라 반 칸 조각으로: 성벽과 같은 깊이 순서

결정 · 넓은 성문 그림을 성벽 조각과 같은 반 칸 폭 세로 조각으로 자르고, 각 조각이 자기 땅 위 기준점을 가진 채 그 자리의 성벽 조각을 대신한다 · 이유: 사용자 "쿼터뷰이므로 항상 Y좌표상 위쪽(뒤쪽)에 있는 것을 먼저 찍고 아래쪽을 나중에 찍어야 하는데, 아래쪽 성벽을 찍은 뒤 성문을 찍어서 성문이 이상하게 튀어나온 듯이 보인다" — 다섯 칸 폭 그림 한 장이 성문 점 하나로 정렬되니 앞쪽 성벽과 뒤쪽 성벽의 순서를 한꺼번에 맞출 수 없었다. 날개 자리 성벽 걷어내기와 따로 뗀 먼 쪽 기둥(`sgate_post_*`)은 이 문제를 가린 예외였으므로 없앤다 · 영향받는 문서: presentation-scene.md
- `../assets_candidate/tools/gen_3d_castle.py`: 성문 전체(양쪽 날개·기둥 포함)를 한 번 그려 `slices()`로 반 칸 조각 13장(`sgate_<state>_<axis>_<k>`, `gate_offset`)으로 자름; 옛 두 쪽 그림(`_first`·`_second`)과 `sgate_post_*`는 tiles.json과 파일에서 지움
- `tools/scene_maps/build.py`: `seat_gates`는 성벽 줄을 반 칸씩 깔고 성문 조각으로 그 자리를 바꾸기만 함(옛 viewer 맵의 `_first` 표시도 성문 점으로 읽음); 성문 점이 없는 그림 이름 검사에서 `sgate_`를 뺌
- `tools/scene_maps/compose.py`: `gate()`는 성문 점 하나만 적음; 관문의 가까운 절벽을 반 칸 물림(기둥 밑동이 절벽 그림에 덮여 깨지던 것)
- 사용자 추가 지시 "아치형 문의 중앙을 기준으로 좌우를 나눠서 … 좌상 쪽 반을 먼저 찍고, 성문을 지나가는 병력을 찍은 뒤, 우하 쪽 반을 찍어야 한다": 조각 경계를 아치 가운데에 맞춤(`gate_offset`이 0.5의 배수). `seat_gates`는 성벽 줄의 반 칸 격자를 성문에 맞춰 깔아, 성문이 맵이 정한 자리(길·다리 위)에 그대로 서게 함. 열린 문 통로 안을 막던 어두운 판과 바닥판은 앞쪽 반에 들어가 통로를 지나는 사람을 덮었으므로 뺌(이제 성벽이 성문 뒤로 이어지지 않으니 필요 없음)
- 성 안 민가의 성벽 모서리를 두 줄 모두 −0.25부터(−0.75부터면 바깥 모서리 위로 여장이 삐죽 나옴)
- `tools/scene_maps/export.mjs`: viewer가 이름만 남은 옛 성문 그림(`sgate_*_first/second`)을 찾아도 멈추지 않게
- 확인: 옥문 앞 거리와 관문에서 성문 앞·문 안·뒤, 날개·기둥 앞뒤에 엑스트라를 세운 게임 화면(앞은 위에, 뒤는 반투명으로 가려짐), 팽성(u)·관문(v)·성 안 민가(v) 성문을 병사 둘이 걸어 지나가는 프레임

## 2026-10-23 장면 나무를 codex 그림 → 도트 변환으로

결정 · 장면 나무 14종(소나무 2·활엽수 2·버드나무·고목·불탄 나무·덤불 2·매화 2·복숭아 3)을 3D 렌더 대신, 그 렌더를 참고로 codex가 손도트처럼 다시 그린 그림을 도트로 바꾼 것으로 쓴다(아이템 아이콘과 같은 길). 크기·피벗·팔레트는 3D 렌더 그대로라 심는 자리·그림자는 바뀌지 않는다 · 이유: 사용자가 3D 나무의 의도·실루엣·배치는 좋지만 "어설프게 렌더한 3D 모델" 같다고 했고, 5종 시험을 "매우 좋다, 완전 합격"이라 함 · 영향받는 문서: presentation-scene.md 나무, tools-build.md
- `tools/pixelize_tree.py`(새): 마젠타 키 → 나무로 자르기 → 캔버스(1px 테두리 뺀 크기)로 늘림 → Lab 팔레트 스냅 → 6×6 블록 투표 → 외톨이 정리 → 1px 외곽선. `penalty`·`dark`·`bark`/`foot`/`speck`/`inner` 값
- `../assets_candidate/tiles/sources/`(새): 나무별 codex 그림 512px와 `trees.json`(그림·3D 렌더 팔레트·변환 값·codex 요청문)
- `../assets_candidate/tiles/stree_*.png`·`peach_bloom_*.png`: 변환한 도트로 교체(크기·피벗 그대로, tiles.json 손대지 않음)
- `../tools/unit3d/scene_props3d.py`: 인자 없이 돌려도 `trees.json`에 있는 나무는 덮어쓰지 않음, `--3d`는 그 렌더를 `output/scene-props3d/`에 참고용으로 씀
- 요청문: 참고를 "같은 실루엣으로"라고만 하면 codex가 3D 공 덩이·구멍까지 베껴 변환해도 그대로였다. "참고는 실루엣·크기·빛 방향만, 공·구멍 베끼지 말 것, 16비트 손도트처럼"으로 바꾸고서 됨. 버드나무는 가닥을 굵게(4~6px), 소나무는 밝은 잎을 덜(`penalty`), 복숭아·매화는 덩이 사이 어두운 홈(`dark` .12~.18, 복숭아는 그늘색 `penalty` −8)
- 확인: 나무 쓰는 장면 맵 18개를 `_uidemo-vm -ui scenefile`로 찍어 봄, `check_scenes.py` 0건, `go test ./internal/gui -run 'TestScenesData|TestScenarioNodesAreStaged|TestSceneMap'` 통과

## 2026-10-23 넓은 성문: 날개와 기둥이 붙은 성문을 끊지 않은 성벽 위에

결정 · 장면용 성문 그림에 문루 양옆으로 성벽과 같은 날개(한 칸)와 굵은 기둥을 붙이고, 성벽은 성문 자리에서 끊지 않고 깐 뒤 성문을 그 위에 놓는다. 손으로 적던 성벽 틈(gap) 인자는 없앤다 · 이유: 사용자가 `S_castle_town` 성문 옆 빈틈, `S_jail_street` 성문 옆 어긋남, `S_castle_town_burnt` 성벽 끝 끊김을 찾았다. 틈 숫자를 맵마다 손으로 적어 반 칸씩 어긋났고(조각 하나가 반 칸이라 틈이 남거나 성벽 끝면·뒤 바닥이 비침), 성벽은 땅 끝보다 앞에서 끝났다 · 영향받는 문서: presentation-scene.md
- `../assets_candidate/tools/gen_3d_castle.py`: 성문에 `wing`(성벽 몸체·벽돌 줄·처마·여장)과 `post`(굵은 돌기둥) 추가, 열린 문 통로 안쪽을 어둡게 채움, 먼 쪽 기둥은 `sgate_post_u/v` 그림으로 따로; `--write`가 자기 항목만 tiles.json에 고쳐 씀(gen_all.py는 tiles.json 전체를 다시 씀)
- `tools/scene_maps/build.py`: `seat_gates` — 성벽 줄을 반 칸씩 메우고, 성문보다 뒤에 그려질 날개 자리 조각을 걷고, 먼 쪽 기둥을 놓음. viewer 맵(`S_castle_out`·`S_castle_out_open`)과 compose 맵 모두 이 함수를 거침
- `tools/scene_maps/compose.py`: `wall_u`·`wall_v`에서 gap 인자 삭제, 새 맵의 성벽을 여백 끝까지(`TOWN_M`·`JAIL_M`), 관문 성문을 길 가운데(8.5, 4.0)로 옮기고 수비 진지를 성벽 뒤로
- 확인: 성문을 반 칸 안에서 0·0.1·0.25·0.4·0.5칸 어긋나게 놓은 그리기 시험(u·v, 열림·닫힘)에서 이음이 모두 맞음. 성문과 같은 높이의 조각이 동점으로 성문 위에 그려지던 것을 함께 고침

## 2026-10-23 장면 나무를 실제 크기 3D 나무로, 새 맵의 성문을 장면용으로, 성 안 땅 섞기

결정 · 장면 맵의 나무를 모두 장면용 3D 나무(`stree_*`, 사람 키의 2~3.5배)로 다시 심고, 새 맵의 성문·성벽은 `S_castle_out`의 장면용 성벽·성문(`swall_*`, `sgate_*`)으로, 성 안 맵 땅은 포석 길·흙길·황무지·풀밭을 섞는다. `S_vil_peace`·`S_vil_burnt`의 "미니 집"(전투 맵 마을 칸 그림 `hut`, 작은 둥근 초가 묶음)은 장면 민가로 바꾼다 · 이유: 사용자 "나무가 사람에 비해 너무 작아", "전투 맵용 성문", "S_jail_street 땅이 밋밋", "미니 집 크기가 안 맞아" · 영향받는 문서: presentation-scene.md 장면 맵 표·나무·상석과 방향
- `../tools/unit3d/scene_props3d.py`: 소나무 2·활엽수 2·버드나무·고목·불탄 나무·덤불 2·매화 2, 복숭아나무를 두 배 크기로, 포석 조각 2·우물
- `tools/scene_maps/trees.py`(새): 나무 자리 솎기와 배우 자리 지키기(배우 1.2칸 안·앞을 가리는 나무는 덤불로 바꾸거나 뺌)
- `tools/scene_maps/build.py`: viewer의 타일 나무·숲·매화·불탄 나무를 `trees.plant`로, 물가는 버드나무; `OPEN`(연출 전 맵에서 사람이 설 곳); `HOUSES`
- `tools/scene_maps/compose.py`: `wall_u`·`wall_v`·`gate`·`avenue`·`blobs`; `S_castle_town`·`S_jail_street`·`S_checkpoint`의 전투용 문(`gate_u`)·성벽 칸(`c`)을 장면용 성벽·성문으로; 변형 `S_checkpoint_closed`; 나무를 종 이름으로
- 바뀐 기존 맵(나무): `S_army_camp`·`S_turban_camp`·`S_army_camp_hungry`·`S_road`·`S_hill`·`S_castle_out`·`S_castle_out_open`·`S_garden`·`S_bridge`·`S_pass`·`S_vil_peace`·`S_vil_burnt`(+ 집). 배치 검사 `check_scenes.py`는 바꾸기 전과 같이 0건

## 2026-10-23 1부 새 이야기의 장면 맵과 소품

결정 · 1부(도원결의~동탁 추격전) 장면에 없던 곳을 새 장면 맵 8개로 만들고, 소품은 3D로 모델링해 더한다. 탁군성·궁궐·단양·팽성·맹주 막사는 기존 맵(`S_office`·`S_palace`·`S_vil_peace`·`S_castle_out_open`·`S_council`)을 다시 쓴다 · 이유: `story_2026_10_23.md`, `plan/2026_10_23_story_impl.md` 6.3~6.4, 사용자 규칙(소품은 3D 모델 후 리터칭, 재사용 우선) · 영향받는 문서: presentation-scene.md 장면 맵 표·소품, tools-build.md
- `../tools/unit3d/scene_props3d.py`: 함거·물통·물동이·모닥불·방문 게시판·복숭아나무 3종·떨어진 꽃잎·노점 3종·국밥 솥·걸상·계산대·민가 5종; `--review`가 새 소품(옛 그림 없음)과 이름 고르기·`--out`을 받음; 방문의 수배 얼굴은 `RETOUCH` — 바퀴는 disc()가 세로축만 돌아 따로 짬, 함거 창살은 보는 쪽 두 면만(네 면이면 외곽선이 붙어 갇힌 사람이 안 보임)
- `tools/scene_maps/compose.py`: `S_tavern`·`S_inn`(방), `S_peach_grove`·`S_castle_town`·`S_jail_street`·`S_market`·`S_checkpoint`(야외, `margin`으로 땅이 화면 끝까지), 변형 `S_castle_town_burnt`; `room(pillar=)`, `outdoor(margin=)`, `scatter()`; 변형이 같은 실행에서 만든 맵을 바탕으로 쓸 수 있게
- `internal/gui/field_scenery.go`: `floor_*` 소품이 덮은 칸에는 풀·돌 장식을 뿌리지 않음 — 방 맵(`S_council`·`S_tent_lux` 등)의 마루·깔개 위에 풀이 돋던 것
- `internal/gui/field.go`, `scene.go`: 비트의 `Prop`으로 놓은 서 있는 소품에도 땅 그림자(`beatShadows`) — 함거 등
- `internal/gui/uidemo_scenefile.go`: `-ui scenefile -stage <장면 JSON>`이 이야기 노드 없이 장면 파일 하나를 열어(Cast·Ambient) 새 맵을 게임 화면으로 확인

## 2026-10-23 영역 도주 목표와 `fled` 조건, B04 조조 퇴각 부목표

결정 · `march`·`flee`의 목표로 칸 대신 영역(`GoalArea`)을 줄 수 있고, `fled:X` 조건이 맵 밖으로 빠져나간 유닛을 쓰러진 유닛과 구분한다. B04의 조조군은 여포가 나타나면 `march` 대신 `flee`로 동남쪽 가장자리 전체(영역 2)로 빠져나가고, 부목표는 "조조가 동남쪽 끝으로 무사히 빠져나간다"(`fled:caocao`) · 이유: 사용자 "변수 추격전의 조조도 이상해. 여포 나타나면 도망가야 할거 같은데, 여포랑 싸우고있어", "조조가 성공적으로 동쪽에서 맵 바깥으로 퇴각하는걸 부목표로", "동맹군이 후퇴할때 특정 한 타일로 퇴각 … 동남쪽 전반을 길~게 다 퇴각지점으로 … 아니면 대군이 뭉쳐서 가버리거든" — `march`는 가는 길에 칠 수 있으면 치므로 따라잡은 여포 기병과 싸웠고, `flee`로 빠져나가면 HP 0이라 `alive:caocao`가 거짓이 됐다. 제후군 14명은 (27,1) 한 칸, 조조군은 (26,6) 한 칸을 향해 줄을 섰다 · 영향받는 문서: logic-battle-event.md 4·5절, data-scenario-node.md, conceptual_scenario.md 5장
- `internal/content/content.go`: `Spawn.GoalArea`·`Action.GoalArea`, `ValidPolicy`를 `Stage.ValidPolicy(policy, goal, area)`로(칸·영역 중 하나만, 전투 영역 안에 칸이 있어야), `Stage.GoalCells`
- `internal/content/cond.go`, `internal/core/cond.go`: `fled:X` — `Executed["fled-<스테이지>-<유닛>"]`
- `internal/core/engine.go`: `leaveByFlight`가 목표 칸들 중 어디서든 이탈하고 `fled` 기록을 남김; `types.go`·`battle_events.go`: `Unit.GoalArea`를 스폰·`ai` 동작에서 옮김
- `internal/ai/ai.go`: 목표 길 찾기의 씨앗을 `GoalCells` 전부로, 같은 거리면 덜 걷는 칸(−0.01×걸음) — 동점에서 첫 후보로 돌아가던 것
- `assets/scenario/hero/stage04.json`: 영역 2 "동남쪽 끝"(x=27 열 전체), `lubu-appears`의 `lords`·`wei`를 `flee`·`GoalArea: 2`로, 부목표 `generals`를 `fled:caocao`로
- `internal/gui/uidemo_flee.go`: 데모 도주 목표를 영역 2로; `cmd/_balance`: `-show`가 도주 이탈의 칸을 찍음
- 확인: `_balance -stage B04 -show` 제후군·조조군 15명 넘게 (27,2)~(27,8)에 흩어져 이탈, 조조 8라운드 (27,4); `-ui flee -stage B04` 캡처에서 조홍 (27,2)·조인 (27,3)·일반 부대1 (27,4)로 각자 걸어 나감

## 2026-10-23 AI 정책: "없음" 폐지, 아군 사리기 폐지, 사거리 끝에서 치기

결정 · 적과 AI 아군은 `hold`·`react`·`assault`·`march`·`flee` 중 하나를 반드시 갖고, 적의 `assault`를 보고 아군 AI 전체가 사리던 `charging`을 없애며, 다가가는 이동은 칠 수 있는 칸 중 상대와 가장 먼 칸을 고른다 · 이유: 사용자 "stage1 전투에서 손견, 조조군의 움직임이 이상해. 적에게 달려들지 않고 자기 자리에서 밍기적" — 황건 남쪽 병사가 `assault`라 맵 전체의 아군 AI가 "칠 수 없는데 적 사거리 안인 칸 −40"으로 사거리 바로 밖에서 멈췄다(srpg-cli 5턴 동안 조조군이 북동 모서리에서 맴돎). 사리기가 내 정책이 아니라 맵 어딘가의 적 정책으로 켜졌고, 사리기가 우연히 가려 주던 궁병(최소 사거리 2)이 적 바로 옆에 붙어 못 쏘는 문제도 드러났다("궁병이 달라붙어서 공격 못하는 정책은 없어야"). "없음"은 `react`와 거의 같아(보병은 깨는 거리가 5 대 5) 스토리 상황에 맞춰 둘 중 하나로 고르게 했다 · 영향받는 문서: logic-battle-event.md 5.4, data-scenario-node.md
- `internal/ai/ai.go`: `hold()`·`assaulting()`·적 기본 5걸음 대기를 지우고 `approach()`(칠 수 있는 칸은 40 + 가장 가까운 상대와의 거리, 최소 사거리 안쪽 칸 −5, 아니면 걸어서 다가간 칸당 3); 군주의 위험 칸 감점을 10×n에서 50×n으로 — 사격 칸 점수(40+)에 묻히지 않게
- `internal/core/types.go`: `AIPolicyVersion` greedy-11
- `internal/content/validate.go`, `battle_events.go`: 적 스폰·`AI` 아군 스폰·이벤트 `spawn`에 정책 필수
- `internal/gui/editor.go`, `editor_ui.go`: 에디터가 새로 놓는 적은 `react`, 초기화는 정책·목표를 유지
- `assets/scenario/hero/stage01·02·03·04·06·07.json`: B01 황건 진영 `react`(잠든 진영, 개전 이벤트가 바꿈)·조조군·손견군 `assault`, B02 굶주린 손견군 `react`, B03 목순·무안국 `assault`, B04 제후군 `assault`, B06 안량 `react`, B07 문추·국의·선봉 `react`(2라운드에 `assault`)·공손찬군 `react`(다리 북쪽을 지킴)
- `internal/testdata/mini/scenario/mini/stage01·02.json`: 적에 `react`(예전 기본처럼 기다림)
- `internal/ai/policy_test.go`: 궁병이 사거리 끝(3)에서 쏘는 시험, `assault` 아군이 돌격해 오는 적의 사거리에 들어가는 시험 — 예전 코드에서는 각각 거리 1·8
- 밸런스(10시드, 이전 → 이후): rush B01 9→8, B02 10→9, B03 8→8, B05 0→1 / ai B01 10→10, B02 10→10, B03 9→9, B05 1→0. B04 이후 0승과 `TestRushWinsTheFirstStages` 2/5(B03 패배)는 이전부터 같다

## 2026-10-22 도주 유닛의 전장 이탈 연출

결정 · 도주 유닛은 목표 칸에 닿는 즉시 전장 밖으로 걸어 나가며 어두워지고 사라진다 · 이유: 사용자 "동탁 추격전에서 원술을 비롯 동맹군이 후퇴하는게 매우 어색. 병력이 타일 한곳에 겹쳐서 배치되는 증상" — 이동 재생이 같은 명령의 `retreat` 이벤트를 무시해 퇴각한 유닛이 목표 칸에 그대로 보이고, 다음 유닛이 그 칸으로 걸어 들어가 겹쳤다 · 영향받는 문서: presentation-replay.md
- `internal/core/engine.go`: `leaveByFlight`의 `retreat` 이벤트에 `Text: "flight"` — 화면이 쓰러짐과 이탈을 구분하게
- `internal/gui/player.go`: `unitVis.leave`·`leaving`, `leaveField`(가장 가까운 가장자리 바깥으로 1.5칸, 모서리면 걸어온 방향 `heading`), `perform`이 어떤 명령이든 `flight` 퇴각에 이탈 박자를 깔고 `strike`는 깜빡임을 하지 않는다
- `internal/gui/field.go`, `field_outside.go`: 이탈 중인 유닛은 `edgeShade`(가장자리를 넘은 첫 칸에 걸쳐 바깥 땅 밝기 `exteriorDim`까지)로 어둡게, 진행의 제곱으로 투명하게, 그림자도 함께 옅게
- `internal/gui/view.go`: `syncUnit`이 살아 있는 유닛의 `leave`를 지운다
- `internal/gui/uidemo_flee.go`(새): AI 아군 넷을 동쪽 끝 목표로 도주시키는 데모(`-ui flee -stage B04`)

## 2026-10-22 전원 반격 기본 켬, _balance가 게임 기본 설정으로 측정

결정 · 전원 반격을 기본으로 켠다 · 이유: 사용자 "전원반격 모드를 기본으로 하자" · 영향받는 문서: logic-combat.md, presentation-ui.md, system-architecture.md, stage_lv_balance.md
- `internal/storage/storage.go`: `DefaultSettings().CounterAll = true`, `counter_all`의 `omitempty`를 빼서 끈 값이 저장되게(키가 없는 예전 설정 파일은 기본값 켬으로 읽힘)
- `internal/storage/storage_test.go`: 예전 설정 파일은 켬, 끈 값은 끈 채로 저장
- `internal/session/coalition_test.go`: 요청 전 설정을 엔진에 옮기는 줄에 `SetCounterAll`
- `cmd/_balance`: `-damage`(기본 80)·`-xp`(기본 80)·`-counter`(기본 켬)로 게임 기본 설정과 같은 조건에서 재고, `-offset`으로 주력 레벨을 L에서 띄워 레벨별로 잰다. 전에는 데미지·경험치 100%, 반격 끔으로 쟀다
- `internal/core/engine.go`, `battle_events.go`: 합류 보정(`raiseTo`)을 `spawn` 안에서 빼 이벤트 `join`과 이야기 `join` 노드에서만 — `spawn`에 두었더니 출전할 때마다 모든 주력이 L까지 올라갔다. `internal/core/story_test.go`: 출전 때는 올리지 않는다

## 2026-10-22 스테이지 레벨을 순번·직급으로 계산

결정 · 스테이지 파일에서 절대 레벨을 없애고, 엔진이 스테이지 순번(이야기 속 몇 번째 전투인지)의 기준 레벨 L = 3 + 2(n − 1)에 직급 몫을 더해 계산한다. 직급 몫은 레벨 차가 아니라 `(L + 10)`에 대한 비율이다. 합류 장수는 합류할 때 L까지 올린다 · 이유: 사용자 "아군 레벨 10인데 여포가 20, 간옹은 2로 합류, 번궁은 레벨 12인데 3으로 합류", "현재의 스테이지를 기록해두고 그거에 맞춰 강제로 보정", "lv1과 5는 엄청난 차이지만 lv50과 55는 차이가 적지 않아?" — 능력치·피해가 `(레벨 + 10)`에 비례해서 같은 +5가 Lv3에서 38%, Lv50에서 8%다 · 영향받는 문서: stage_lv_balance.md, data-scenario-node.md, logic-growth.md, AGENTS.md
- `internal/content/content.go`, `spawn.go`, `scenario.go`, `validate.go`: `Rules.StageLevelBase`·`StageLevelStep`·`RankLead`, 스폰 `Rank`·`Shift`, 로드 때 `battle` 노드 순서로 `Stage.Order`, `StageLevel`·`SpawnLevel`·`StageOrder`·`NextBattleOrder`. 스테이지 레벨을 쓰는 규칙에서 스폰 `Level`은 검증 실패(시험용 mini 묶음은 규칙이 없어 예전처럼 `Level`)
- `internal/core/engine.go`, `growth.go`: 임시 인물(적·템플릿·AI)은 `SpawnLevel`, 합류하는 플레이 장수는 `raiseTo`로 L까지 올리고 오른 레벨마다 특성치 100. 이야기 `join` 노드는 다음 전투의 L. `SpawnPreview`가 스테이지 ID를 받는다
- `assets/data/game.json`: `StageLevelBase` 3, `StageLevelStep` 2, `RankLead` troop 0 · officer 0.08 · commander 0.15 · boss 0.30(B03 여포 12를 그대로 두는 값)
- `assets/scenario/hero/stage01~07.json`: `Level`을 모두 지우고 `Rank`·`Shift`로. B01~B03은 계산 결과가 예전 레벨과 같다. B04~B07은 정책 레벨로 올라간다(B04 여포 20 → 15, 서영 8 → 12, 복병 5 → 8, 조조군·제후군 장수 11; B05 순우경 14, 병력 10, 번궁 13; B06 안량 16, 장합 15, 병력 11; B07 원소 19, 장수 17, 병력 13)
- `assets/data/characters.json`, `characters_story.json`: 간옹·조운·번궁 `Points`를 정의 레벨에 맞춰 `100 × (레벨 − 1)` — 합류 보정 뒤 주력과 같은 특성치(간옹 Lv11 1000, 번궁 Lv13 1200, 조운 Lv15 1400)
- `internal/gui/editor.go`, `editor_ui.go`: 맵 편집기의 `LV ±`를 직급 순환 버튼으로(선택한 병력은 `장수 · LV 17`처럼 계산된 레벨도 보임)
- `cmd/_balance`: 주력 레벨을 `Rules.StageLevel`로(`-base`·`-step` 플래그 삭제)
- `internal/content/stage_level_test.go`(새), `internal/core/story_test.go`, `spawn_override_test.go`: 순번·직급 계산, 절대 레벨 거부, 간옹 합류 Lv11·특성치 1000

## 2026-10-22 장비 아이콘 19종 모두 그림에서 변환

- `tools/spritetool/assets/ver5-ui/sources/item_*.png`(16장 새), `settings.json`(`"source"`, 칼·창 `"solid": .35`, 활 .2), `pixels.json`, `assets/graphics/ui/ui.{png,json}`: 무기·말·장신구도 codex 그림에서 변환 — 사용자 "다 같은 방식으로. 이제 아이템 도트는 이런 식으로 하자"
- `tools/pixelize_icon.py`: 그림의 짙은 선을 외곽선 `k`로 세고, 칸의 4분의 1을 덮는 색이 이를 이김(가는 활시위·칼날이 외곽선에 묻히던 것), 짙은 선뿐인 듬성한 칸은 비움(활 안쪽이 검게 메워지던 것), 칠할 덮임 비율 `"solid"` — 칸 절반 미만인 칼날이 지워지던 것. 내부 선이 살아 갑옷도 또렷해짐
- `tools/spritetool/assets/ver5-ui/README.md`: 장비 도트는 손으로 찍지 않고 이 방식으로
- `.claude/skills/item-icon/SKILL.md`(새): 이 과정(이름·팔레트 → codex 그림 → 512px 원본 → 변환 → 확인 → 게임 캡처)을 스킬로 — 사용자 "스킬로 등록했어?"

## 2026-10-22 갑옷 아이콘을 그림에서 도트로 변환

결정 · 장비 아이콘이 손 도트로 각지고 무거우면, codex로 그린 그림을 팔레트 도트로 변환한다 · 이유: 사용자 "갑옷류·보조류가 너무 각져", 손 도트 재작업도 "나아지긴 했지만 별로", 사용자 제안 "지금 그린 거 주면서 codex로 그리고, 축소·지정한 색으로 색을 줄인 후(색이 많으면 그라데이션이 부드러워 도트처럼 안 보이니) 외곽선" → 결과 "훨씬 좋아" · 영향받는 문서: tools/spritetool/assets/ver5-ui/README.md
- `tools/pixelize_icon.py`(새): 마젠타 빼기 → 30도트 맞춤 → 큰 그림에서 픽셀마다 팔레트 색(Lab) → 칸마다 최다 색 → 외톨이 점 정리 → 1px 외곽선 → `pixels.json`. 평균 내어 줄이면 강철 위 붉은 끈이 흙탕색이 되고, 줄인 뒤 색을 줄이면 질감이 얼룩이 되어서 이 순서로
- `tools/spritetool/assets/ver5-ui/sources/item_{leather,robe,diamond}.png`(새, codex 그림 512px), `settings.json`(`"source"`), `pixels.json`, `assets/graphics/ui/ui.{png,json}`: 갑옷 3종을 3/4 각도의 둥근 실루엣으로. 가죽갑옷·금강갑은 섬세한 그림이 줄이면 얼룩져 "32x32 도트 아이콘, 큰 덩어리, 3단 명암"으로 다시 그림
- 장신구 4종(지도·병법입문·화계서·옥쇄)은 손 도트를 기울이고 둥글게 다시 그림
- `internal/gui/equipment_window.go`: 창고에 입은 것과 같은 장비가 또 있으면 `착용 중` 행이 두 번 나오던 것 — 입은 장비는 한 번만. `equipment_window_test.go`: `TestPickerListsTheWornPieceOnce`
- `internal/gui/uidemo_equip.go`: `EQUIP_SLOT`(기본 `weapon`)으로 고르기 창의 칸을 고름

## 2026-10-22 특성 분류 아이콘(책략·전법·특기 × 효과 색)

결정 · 특성 아이콘을 특성마다 그리지 않고, 모양 3종(책략 두루마리·전법 교차한 무기·특기 메달)을 효과 색 7종(공격 빨강·회복 흰색·강화 초록·약화 검정·방어 파랑·이동 노랑·책략술 보라)으로 물들인다 · 이유: 사용자 "책략, 전법, 특기로 분류해 단색 아이콘… 공격은 빨간색, 회복은 흰색, 버프는 초록색, 디버프는 검은색", 초록이 31개로 몰려 방어·이동·책략술 색을 더함. `병법`은 책략과 무기 기술을 함께 부르는 명령 이름이라 무기 기술 쪽 분류는 `전법`(공격력으로 적을 치는 기술), 늘 적용되는 특성은 `특기`로 · 영향받는 문서: logic-traits.md, presentation-ui.md
- `assets/data/traits.json`, `internal/testdata/mini/traits.json`, `internal/content/content.go`, `validate.go`: 특성 `Kind`(`strategy`·`tactic`·`talent`)·`Tone`(`attack`·`heal`·`buff`·`debuff`·`guard`·`move`·`craft`), 없거나 모르는 값이면 검증 실패. 대비·경계는 책략이지만 `guard`, 교란은 디버프 책략, 도발은 전법, 화신은 책략술
- `internal/gui/trait_icon.go`(새): 아이콘 그리기(약화의 검정은 옅은 테를 둘러 어두운 창에서 보이게), 기술은 종류로 모양·색을 정함
- `internal/gui/equipment_window.go`: 장비 특성 표식을 분류 아이콘으로, 배울 수 있는 특성은 이름 뒤 `배움`, 설명 창 제목 `특기 · 방어` 식. 메달 `trait_badge`(첫 글자) 폐기
- `internal/gui/hud.go`(특성 탭), `windows.go`(특성 모달), `learning.go`(학습 창), `scenario.go`(출전 준비 습득 특성): 특성 이름 앞에 아이콘
- `tools/spritetool/assets/ver5-ui/{settings,pixels}.json`, `README.md`, `assets/graphics/ui/ui.{png,json}`: `trait_strategy`·`trait_tactic`·`trait_talent`(26×26 회색 도트, 에이전트가 그리고 7색으로 검수)
- `internal/gui/equipment_window_test.go`: 모든 특성의 분류 아이콘과 색이 있는지

## 2026-10-22 장비 아이콘과 장비 창 개편

결정 · 장비 창을 명령 목록(`해제 철검`, `장착 청공검 ×1`, 페이지 넘김)에서 칸 카드 + 고르기 팝업으로 바꾸고, 장비마다 아이콘을 둔다 · 이유: 사용자 "장수가 장착하는 장비의 아이콘이 있어야함", "무기·방어구·보조 셋만 나오고 각 장비의 능력치·특성, 특성 아이콘을 누르면 설명… 장비를 누르면 목록 팝업, 고른 뒤 확인/취소… 스크롤" · 영향받는 문서: presentation-ui.md, data-item.md
- `internal/gui/equipment_window.go`(새): 무기·방어구·장신구 카드(아이콘·이름·그 장수에게 더하는 능력치·특성 표식), 카드를 누르면 뜨는 고르기 팝업(장비 벗기·착용 중·장착 가능·병종에 안 맞는 장비 순, 지금 장비와 견준 변화, 휠·끌기 스크롤, 확인/취소), 특성 표식을 누르면 뜨는 설명 창, 전투 HUD 장비 탭(`detailEquipment`) — 능력치는 게임 사본에 해제·장착을 적용해 계산(`itemEffect`, 캐시)해 장비 `Bonus`(성장 배율)가 아니라 실제 오르는 수치를 보이려고
- `internal/gui/scenario.go`: 출전 준비 상세의 장비 줄에 아이콘, 옛 `equipmentWindow`는 부관 전용 `deputyWindow`로
- `internal/gui/windows.go`, `game.go`: 장비 창 크기, 고르기·설명 창을 장비 창 위에 그림, `Esc`가 설명 → 고르기 → 장비 창 순으로 닫음, `updateEquipPicker` 입력
- `internal/gui/hud.go`: 장비 탭을 글 목록에서 아이콘·특성 표식으로
- `internal/gui/events.go`: `IncompatibleEquipment`·`MissingEquipment`·`InvalidActor` 한국어 문구 — 고르기 목록에 사유로 보이므로
- `internal/content/content.go`, `assets/data/equipment.json`: 장비 `Icon` 필드, 19종 모두 자기 그림
- `tools/spritetool/assets/ver5-ui/{settings,pixels}.json`, `seed.py`, `README.md`, `assets/graphics/ui/ui.{png,json}`: 장비 아이콘 19종(36×36 수제 도트, 에이전트가 그리고 x8·x2·x1로 검수)
- `tools/build_effects.py`: 스프라이트 `"dot": k` — 칸보다 k배 작은 격자를 최근접으로 키워 굽기(도트 아이콘을 UI 4배 그림 규격에 맞추려고)
- `internal/gui/uidemo_equip.go`(새): 데모 `equip`, `internal/gui/equipment_window_test.go`: 모든 장비 아이콘이 시트에 있는지

## 2026-10-21 설정에 전원 반격 옵션

- `internal/storage/storage.go`: `Settings.CounterAll`(`counter_all`, 기본 끔) — 사용자 요청 "100% 확률로 모든 캐릭터가 데미지 배율 50%로 반격, 설정에서 켜고 끄기"
- `internal/core/types.go`, `api.go`, `combat.go`: `State.CounterAll`·`SetCounterAll`, 켜면 반격 태세·특성이 없는 유닛도 사거리 안의 물리 공격에 일반 공격 ×0.5(`counterAllShare`)로 한 번 반격(연타 판정 없음). 태세·특성 반격은 기존 규칙(×0.7, 연타) 그대로. `CounterDamage` 예측도 같은 비율 — 데미지 배율처럼 엔진 상태에 실어 예측·시험 복사본·AI가 같은 규칙을 쓰게
- `internal/session/session.go`: 요청마다 설정을 엔진으로 동기화
- `internal/gui/windows.go`: 설정 창에 `전원 반격` 켜기/끄기 줄, 창 높이 604 → 668
- `internal/cli/play.go`: CLI 설정 화면에 같은 토글
- `internal/core/core_test.go`: `TestCounterAllAnswersEveryAttack`

## 2026-10-22 장면 사람·소품 손질(사용자 검수 반영)

- `../tools/unit3d/scene_props3d.py`(새), `tools/scene_maps/scene_props.py`, `tools/scene_maps/pixel_props.py`(삭제), `../assets_candidate/tiles/*`, `assets/graphics/map/extra.png`, `assets/graphics/index.json`: 장면 소품 14종(병기가·갑옷대·촛대·녹각·망루·방패 벽·거적·피 묻은 천·약탕관·부러진 창·쓰러진 깃발·솥·군량 자루·술독)을 손으로 찍은 정면 그림에서 3D 모델 렌더(소품 카메라·셀 셰이딩·외곽선, 손 리터칭 표 `RETOUCH`)로 바꿈. 망루는 사람 키에 맞춰 줄이고 초가 지붕을 세움, 솥·약탕관은 위가 열린 그릇(`bowl`)과 납작한 원통(`disc`) — 사용자 "2d 판대기 같아서 별로, 3d modeling 후 리터칭". 새·반짝임은 `scene_props.py`로 옮김
- `../tools/unit3d/scene_people.py`(`throne`, `POSE_KEY_TAGS`, `POSE_COLORS`), `tools/doteditor/tools/civ3d.py`(`sheet_head`, `to_tags`), `assets/sprites/xiandi_noncombat.spr`, `internal/sprite/testdata/units/xiandi_noncombat.png`: 헌제 옥좌를 사람보다 높은 등받이·금 장식 관·팔걸이·디딤단으로 키우고, 나무는 시트가 안 쓰는 말 색 칸에 붉은 옻칠로(헌제 팔레트가 themeA를 검게, themeB를 금색으로 바꾸므로). 시트 머리는 맨 윗 픽셀 대신 렌더된 머리 픽셀 위에 붙여 등받이에 머리가 가거나 얼굴이 둘 되던 것을 고침. 안 쓰던 `POSE_TAG_SWAP`은 지움 — 사용자 "헌제옥좌에 앉아있는거 같지가 않아"
- `../tools/unit3d/scene_people.py`, `assets/scenes/ch05.json`, `docs/presentation-scene.md`: 부축 2인(`helped_noncombat`)을 없앰(시트·스프라이트·비교 PNG 삭제, 5장 패잔병 장면에서 뺌) — 사용자 "부축은 그냥 없애죠". `tools/doteditor/heroes/helped_noncombat/` 작업 폴더는 남아 있다
- `AGENTS.md`: 장면 데이터 위치를 `assets/scenes/chNN.json`으로(옛 `scenes.json`이 남아 있었다)
- `internal/gui/field.go`(`propShadow`, `eachProp`이 소품 이름을 넘김): 이야기 장면 맵의 서 있는 소품마다 부드러운 땅 그림자(벽·휘장·병풍 제외), 소품보다 조금 넓게 오른쪽 아래로 — 사용자 "소품에도 그림자가 필요". 처음엔 너비의 70%로 소품 밑에 가려 안 보였다
- `tools/doteditor/tools/robe_colors.py`(새), `units/official_{crimson,purple,blue,green}_noncombat.yaml`, `assets/sprites/*.spr`, 비교 PNG, `assets/scenes/ch02.json`: 품계별 조복(삼공 진홍·구경 자주·대부 청·낭관 녹, 원로 검정)과 궁궐에서 옥좌에 가까울수록 높은 품계 — 사용자 "중신들이 계급별로 색이 다르잖아, 황제와 가까울수록 계급이 높다"
- `../tools/unit3d/scene_people.py`, `tools/doteditor/tools/civ3d.py`(`turned`): 눕기와 들것 위 부상병은 3D 작은 머리 대신 시트의 2D 머리를 옆으로 눕혀 찍고 흰 붕대, 부축은 둘 사이를 벌리고 부상병이 허리 숙여 어깨에 팔을 걸침 — 사용자 "머리가 안 보여", "오른쪽 아래 사람이 왼쪽 위 사람을 들고 가는 느낌"
- 같은 파일, `assets/scenes/ch09.json`: 엎드린 강노병을 빼고(`crossbow_prone_noncombat`의 시트·스프라이트·비교 PNG 삭제) 계교 방패 벽 뒤에는 선 강노병 — 사용자 "끔찍해, 누운 표현은 생략". `tools/doteditor/heroes/crossbow_prone_noncombat/` 작업 폴더는 남아 있다
- 같은 파일(`POSE_KITS`): 유비 앉기를 녹색 외투(시트 theme B) + 진영색 안옷으로 다시 그림 — 진영색 칸을 통째로 녹색으로 바꿔 외투가 사라져 보였다. 사용자가 본 관우(잿빛)·헌제(면류관 없음)는 고치기 전 첫 시도를 페이지에 올린 것이었다
- `tools/scene_maps/backdrops.py`: 원경을 다시 그림(구름, 세 겹 능선의 햇빛·그늘 면과 안개, 나무 실루엣, 관문·성벽의 망루·처마·깃발, 불타는 낙양의 두 겹 지붕·불규칙한 불길과 연기·불티) — 사용자 "전경은 좀 부족해"
- `tools/scene_maps/pixel_props.py`: 새 그림을 9×4로 키움(5×3은 화면에서 안 보였다). `internal/gui/scene.go`: 회상 색을 바랜 잿빛 갈색으로(노을과 구분되지 않았다)

## 2026-10-22 장면을 채우는 사람·자세·소품·맵·원경

결정 · 이야기 장면에는 앉은 자세를 그린다(2026-10-05의 "앉기 빼기"는 전투 모드 이야기였다) · 이유: 사용자 확인 · 영향받는 문서: presentation-scene.md
- `internal/scenes/scenes.go`, `internal/gui/scene.go`, `player.go`(`unitVis.pose`·`rest`): 쉬는 자세 `Pose`(배우·단계), 보초 왕복 `Patrol`, 웅성거림 `Chatter`, 장면 `Backdrop`, 시간대 `memory`(회상), 효과 `birds`·`glint`, 장면이 열릴 때 0.5초 암전 — 사용자 "인물 나와서 대사만", "진영인데 병사가 너무 안 보인다", 거록 매복의 복선
- `internal/gui/field_night.go`(`night.flat`), `assets.go`(`Backdrops`): 회상은 불빛 없이 고른 색, 원경 그림 읽기
- `internal/gui/field.go`: 이야기 장면 맵은 캔버스를 바닥색으로 채우지 않고 비움 — 채우면 그 뒤에 깐 원경이 가려졌다(그림 밖의 색은 장면 화면이 같은 바닥색으로 먼저 칠한다)
- `tools/scene_maps/scene_format.py`: `Backdrop`을 쓰고, 모르는 장면 키가 있으면 멈춤 — 처음엔 `Backdrop`을 조용히 버려 원경이 사라졌다
- `internal/gui/scenario_test.go`: 자세 이름이 그 배우 시트에 있는지 검사(오타면 그냥 서 있어 눈에 안 띄므로)
- `../tools/unit3d/scene_people.py`(새), `tools/doteditor/tools/civ3d.py`, `grid.py`(`poses`), `tools/spritebuild/build.py`(비전투 시트의 임의 동작): 3D 변환으로 문관(진현관·넓은 소매·홀, 조복은 진영색)·중신(검은 조복)·환관·부상병(누움·기대 앉음)·부축 2인·들것 3인·엎드린 강노병, 원술·공손찬 평복 시트, 장수 시트에 `sit`(헌제는 `throne`)만 덧붙임(다른 프레임은 다시 그리지 않음; 유비는 진영색 칸을 녹색 칸으로, 관우·헌제는 시트의 머리를 붙임) — 사용자 "신하가 신하 같은 모습이 아니다", "누워 있는 병사", 막사의 제후가 서 있기만 한 것. 픽셀은 스크립트가 만들었다
- `tools/doteditor/units/*_noncombat.yaml`(새 9·자세 추가 10), `light_cavalry_white.yaml`(새, 말 색만 흰색), `assets/sprites/*.spr`, `internal/sprite/testdata/units/*.png`: 위 시트와 비교용 PNG
- `assets/data/characters.json`: 원술·공손찬 `Look.Scene` — 회의·막사 장면에서 평복으로 앉게
- `tools/scene_maps/pixel_props.py`(새), `scene_props.py`, `../assets_candidate/tiles/*`, `assets/graphics/map/extra.png`·`index.json`: 병기가·갑옷대·촛대·녹각·망루·방패 벽·거적·피 묻은 천·약탕관·부러진 창·쓰러진 깃발·솥·금빛 병풍, 새·반짝임 그림
- `tools/scene_maps/compose.py`: 맹주의 막사 12×8(상석·좌석 8·수행 장수 자리), 장수의 군막·원술의 사치 막사(6×5), 계교 강과 다리, 거록 협곡 길목, 굶주린 진영, 포위된 성루의 부상병 자리, 궁궐의 옥좌 상자를 금빛 병풍·촛대로 — 사용자 "막사가 너무 작다", "거록 길목", "전풍과 매복을 논하는 장면"
- `tools/scene_maps/backdrops.py`(새), `assets/graphics/backdrops/*.png`: 원경 먼 산·관문·성벽·불타는 낙양
- `assets/scenes/ch01~09.json`: 위를 장면에 적용 — 궁궐(옥좌의 헌제, 동탁 곁 이유, 읍하다 동탁이 웃자 부복하는 문관들, 환관), 맹주의 막사 넷(앉은 제후와 뒤에 선 하후돈·정보·안량·문추, 웅성거림), 원술의 사치 막사, 손견의 굶주린 진영(거적의 부상병, 사수관 성벽 원경), 포위된 성루(누운 부상병, 신음, 오가는 보초), 패잔병 귀환(들것·부축), 공손찬의 군막(침상 곁에 앉은 공손찬), 거록 협곡(새 떼와 창끝 반짝임 뒤 번궁의 경고), 계교 다리(방패 벽 뒤 엎드린 강노병, 건너편 백마), 낙양 길 회상(`memory`), 원경
- `docs/presentation-scene.md`, `tools-build.md`, `.claude/skills/scene-staging/SKILL.md`, `check_scenes.py`: 위 형식·맵·사람·자세, 바닥 소품은 서 있을 수 있음

## 2026-10-21 장면 연출 개편(장면별 데이터·새 비트·새 맵), 전투와 이야기의 어긋남 수정

### 장면
결정 · 장면 데이터를 노드별 `assets/scenes.json`에서 장(章)별 `assets/scenes/chNN.json`의 장면(구간)별 항목으로 바꾼다 · 이유: 노드 238개가 같은 배우를 복사해 들고 있어 배우가 걸어간 자리·불이 노드마다 초기화되고(불이 한 줄 만에 꺼짐), 자동 배치(0.8칸 한 줄)가 겹침·바닥 밖·엉뚱한 인물 구성을 만들었다 · 영향받는 문서: presentation-scene.md, tools-build.md, system-architecture.md, system-save.md
- `internal/scenes/scenes.go`(새 패키지): 장면 파일 읽기, 노드 → 장면 색인, 엑스트라 키(`병사#2`) — GUI와 CLI가 같은 읽기를 쓰게
- `internal/gui/scene.go`: 장면 안에서는 배우 자리·효과·시간대를 노드가 바뀌어도 유지, 중간 노드로 들어오면 앞 노드 비트를 한 번에 맞춤(`settleNode`). 새 단계 `Enter`·`Exit`·`Speed`·`After`·`Look`·`Say`(맵 위 말풍선)·`Shake`·`Cam`/`CamAt`·`Zoom`·`Time`·`Sprite`·`Prop`, 효과 `smallfire`·`smoke`·`steam`, 화자가 말할 때 주변 배우가 화자 쪽으로 돌아봄(`faceSpeaker`, `Hold`로 막음), 엑스트라 대기 동작 어긋남 — 사용자 "인물 나와서 대사만 하는 경우가 대부분… 이동·액션·뒤돌아보기·말풍선", "불 모양이 있었다가도 갑자기 사라져"
- `internal/gui/field_night.go`: 밤 어둠의 색(`night.color`, 노을·새벽은 옅게)과 장면의 소수 칸 불빛(`night.fires`) — 장면의 `Time`이 전투맵 밤 렌더를 그대로 쓰게
- `internal/gui/game.go`, `internal/cli/scenes.go`: `scenes.Load(assets/scenes)`로 읽기. CLI는 장면이 바뀔 때 배우를 새로 세우고 노드의 비트(등장·이동·퇴장·말풍선)를 글로 보임
- `internal/gui/scenario_test.go`, `scene_maps_test.go`, `officer_intro_test.go`: 새 형식 검사(배우 이름·스프라이트·진영·단계 이름·소품·비트 노드가 장면에 속함)
- `assets/scenes/ch01~04.json`: 1~4장을 콘티대로 다시 연출(황건 진영 밤 술판과 꺼지지 않는 불, 포위된 성루의 수비병·성 밖 화톳불, 새벽 진영에 말 타고 들어오는 조조·하후돈·하후연과 지나가는 손견·황개, 관우·장비와 함께인 유비, 낙양 길의 조조 기병, 대신이 두 줄로 선 궁궐, 상석·좌석·입구가 있는 맹주의 막사, 사수관 들판에서 멀리 나타나는 화웅과 동쪽에서 달려오는 유비군, 관우의 출진·북소리·귀환) — 사용자 지적(동탁·헌제만 있는 궁궐, 조조·유비 단둘, 병사 없는 진영, 겹침, 2~4장 반동탁 연합 장면)
- `assets/scenes/ch05~09.json`: 5~9장도 같은 방법으로 연출(산조 원소의 막사를 `S_council` 밤 술자리로, 공손찬의 막사를 `S_tent`로, 조조의 영채·패잔병 귀환, 하북 길에 말 타고 오는 간옹, 신도성 안의 병사들, 거록 길목의 안량 진과 양옆 매복, 계교 원소가 언덕에서 다리 건너 백마를 내려다봄). 산조 언덕의 '붉은 서쪽 하늘'은 하늘에 뜬 불 대신 노을(`dusk`)과 먼 연기로
- `assets/scenes.json`: 삭제. 런타임이 읽지 않던 옛 형식 맵 원본(`maps`)도 함께 지움(맵 파일 `S_peach`·`S_village`·`S_camp`는 그대로)
- `tools/scene_maps/compose.py`(새): viewer에 없는 방 `S_council`(9×6 맹주의 막사), `S_hall`(7×9 궁궐 전각)과 변형 `S_turban_camp`(누런 깃발·술독·군량), `S_rampart_siege`(군량·화로·깃발) — 4×4 막사·5×5 궁궐에는 제후 회의·대신 줄이 들어가지 않고, 황건 진영이 관군 붉은 깃발 맵을 쓰던 문제
- `tools/scene_maps/scene_props.py`(새), `../assets_candidate/tiles/{banner_yellow,command_flag_yellow,grain_sack,wine_jar}.png`, `tiles.json`, `assets/graphics/map/extra.png`, `index.json`: 누런 깃발(붉은 깃발 색만 바꿈)·군량 자루·술독(아스키 픽셀) — 새 그림은 대체할 것이 없는 소품만
- `tools/scene_maps/wire_story.py`: 장면이 없는 구간에 빈 장면(맵·노드)만 만들고 연출한 장면은 건드리지 않음(전에는 모든 노드의 배우를 자동 한 줄 배치로 덮어씀). 장소 표에 새 맵 반영
- `tools/scene_maps/scene_format.py`(새): 장면 파일 줄 배치(배우 하나, 비트 그룹 하나가 한 줄) — 비트 diff가 읽히게
- `tools/subset_fonts.py`: 글자 수집에 `assets/scenario`, `assets/scenes` 포함(전에는 이야기 파일이 빠져 있었다)
- `.claude/skills/scene-staging/check_scenes.py`: 새 형식, 비트를 차례로 재생하며 그룹마다 겹침·바닥·소품 검사, 야외 맵은 그림 범위까지 설 수 있음

### 전투와 이야기
- `story02.json`, `assets/scenes/ch02.json`: 급보 앞에 두 장면 추가 — 남양 원술의 막사(손견이 호진을 벴다는 첩보에 "늑대를 쫓고 범을 들이는 꼴"이라며 군량 수레를 막음), 사수관 앞 손견의 진영 밤(군량이 끊긴 지 열흘, 그날 밤 서량 기병의 야습, 동쪽으로 퇴각) — 사용자 "손견이 왜 화웅이랑 싸우게 되었는지, 왜 위기에 빠졌는지 설명이 없다". 연의 5회의 원술 참소·군량 단절
- `story03.json`, `stage02.json`, `assets/scenes/ch03.json`: 3장 들판 대화(손견 퇴각·황개의 경고·화웅의 외침·유비 도착·작전)를 B02 첫 차례 컷신(`field-meeting`)으로 옮기고, 전투 전 이야기는 유비가 서쪽의 패잔병을 보고 서두르는 두 줄만 남김 — 사용자 "전투씬 첫부분이랑 똑같다, 그 대사는 전투씬 처음에 나오는 게 맞다"
- `stage02.json`: 사수관 관우 대 화웅 일기토를 화웅 퇴각으로(`EnemyResult: retreat`, 기획서 대사 "수염 긴 놈, 죽기 전에 이름이나 대라!" / "이 원한은 잊지 않겠다!") — 일기토에서 화웅이 죽고도 막사 장면에서 다시 관우에게 베이던 이중 사망, 일기토가 막사 장면의 "소장이 나가 화웅의 목을…"을 미리 쓰던 중복. 기획서는 처음부터 퇴각이었다. 시험 `internal/duel/scripts_test.go`도 "화웅이 막히고 달아난다"로(퇴각 걸음, 관우는 제자리, 쓰러지지 않고 사라짐)
- `story09.json`, `stage07.json`: 전투 전 원소 장면을 다리 앞 매복을 자신하는 대화로 바꾸고, "공손찬을 놓쳤다·백마의종을 꺾었다·원군이 왔다" 자축과 총공격 명령은 B07 2라운드 `all-out` 이벤트의 전장 대사로 옮김 — 개전 컷신이 보여 주기 전에 결과를 말하던 순서 뒤집힘 · 영향받는 문서: conceptual_scenario.md(구현 메모)
- `story09.json`, `conceptual_scenario.md`: 공손찬 "포로는 돌려보내지" → "사자는 돌려보내지"(잡은 포로가 없고 돌려보낼 사람은 사자 진진)
- `story02.json`, `conceptual_scenario.md`: 손견 "도적의 북쪽 진" → "남쪽 진"(1장은 북쪽이 강, 유비가 불 놓은 곳은 남쪽)
- `story05.json`: 의천검 `grant`를 조조가 칼을 건네는 지문·대사 뒤로(획득 표시가 먼저 뜨던 순서)
- `stage01.json`: 파재·유비의 부르는 대사가 일기토 첫 줄과 겹치지 않게("불을 놓은 놈, 썩 나와라!" → "썩 나와라!", "탁현의 유비가 여기 있다!" → "그대의 상대는 나다!"), 장비 일기토 첫 줄이 돌격 컷신의 "연인 장익덕이 여기 있다"를 되풀이하지 않게
- `stage01·03·04·05·06·07.json`: 장비 일기토 대사의 "~랑께"를 이야기 말씨 "~유·~슈"로 — 화면마다 다른 지방 말을 쓰던 것

## 2026-10-21 장면(scene) 용어, 장면 캡처 데모

- `AGENTS.md`: 이야기 화면에서 전투 사이에 보이는 장면 맵·배우·엑스트라·비트·카메라를 "장면(scene)"이라 부른다고 적음 — 사용자 "스토리 영역을 구성하는 모습을 장면, scene이라고 칭한다"
- `internal/gui/uidemo_scenenode.go`, `uidemo.go`(`Demo.replace`): `-ui scenenode -stage <노드,...>`가 지정한 이야기 노드의 장면을 줄마다 재생 — 장면 개선안을 실제 화면 캡처로 비교하려고. 엔진에 노드로 건너뛰는 길이 없어 관찰값의 노드만 바꿔 그린다
- `.claude/skills/scene-staging/SKILL.md`, `check_scenes.py`: 장면 연출 스킬(이야기를 감독처럼 읽기 → 맵 고르기 → 콘티 → scenes.json → 배치 검사 → scenenode 캡처)과 배치 검사 스크립트(배우 1칸 미만·바닥 밖·소품 위·맵 밖). 지금 데이터에서 714건 — 사용자 "다음에 스토리 할 때도 비슷한 기조로 할 수 있도록"
- `.claude/skills/scene-staging/SKILL.md`: 장면 앞뒤 전투의 이벤트·일기토 대사를 이야기와 이어 읽고 중복·순서·생사·지급 순서·말투를 맞추는 단계 추가 — 사용자 "전투 시의 스토리랑 장면에서의 스토리랑 안 맞는다"(B02 화웅 이중 사망, 9장 순서 뒤집힘 등)

## 2026-10-20

### 유비 대 파재 일기토, 지원 병법 경험치 레벨 보정
- `stage01.json`: 유비 대 파재 일기토(파재 퇴각) 추가, 파재 `DuelFirst` — 사용자 제안. 일기토 경험치가 관우·장비에게만 가서 유비가 기준 레벨보다 처지던 문제(B01 유비 +1.0 → +2.0)
- `internal/core/growth.go`(`supportXP(u, q)`), `api.go`, `combat.go`: 회복·버프 경험치에 행동 경험치와 같은 레벨차 보정(대상 레벨 − 시전자 레벨) — 사용자 "아군 레벨이 높으면 보정해 경험치도 높여줬으면" · 시험: `core/defense_xp_test.go` · 영향받는 문서: logic-growth.md
- 서툰 AI 캠페인 시험은 5판 중 3판 승(기준 4판 미달). stage_lv_balance.md 3.2에 원인을 적음

### 일기토 이동, 전장 대사 넘기기, B02 손견군, B03 샛길
- `internal/gui/command.go`: 일기토 상대 옆 칸을 고르면 확인 창 없이 바로 이동하고 걸음과 일기토를 재생(`moveIntoDuel`이 `request`로) — 사용자 "일기토 메시지가 떴는데 정작 일기토는 없었어", "팝업 지워죠". 원인: 확인 뒤 명령만 보내고(`send`) 재생하지 않아 엔진에선 일기토가 났지만 화면엔 안 보였다
- `internal/ai/ai.go`: `DuelFirst`는 이번 차례에 닿는 일기토 칸이 있을 때만 그리로, 아니면 평소대로 — 사용자 "일기토 위해 무작정 달려오는 거 이상해" · 영향받는 문서: logic-battle-event.md 5.4, data-scenario-node.md
- `internal/gui/battle_speech.go`, `player.go`, `cutscene.go`: 전장 대사는 클릭하면 빨리, 다 나온 뒤 클릭하면 다음 줄로. 끝난 말풍선은 1초에 걸쳐 흐려짐(`dropSpeech`, `Player.Fading`, `nextLine`) — 사용자 요청 · 영향받는 문서: presentation-replay.md
- `stage02.json`, `story03.json`: 손견군이 퇴각(`march`)하지 않고 함께 싸움, 대사도 그렇게. 화웅 공세 3 → 6라운드 — 사용자 요청
- `characters.json`: 이각을 경보병으로(자기 그림 없이 경기병 병종 그림을 쓰던 장수, 이동이 길어 달려오던 문제) — 사용자 제안
- `tools/mapgen/layouts/hero/map03.txt`, `stage03.json`: 호로관 15×26, 동쪽 샛길. 이유 무리는 관 앞을 지키다 이각이 쓰러지면 출진, 전진 병력이 전멸하면 목순·무안국이 샛길로 우회해 나타나고 여포는 다음 라운드에 진격(`lubu-ready`), 동맹군 일기토 뒤 유비·장비·관우 대사 교체 — 사용자 요청 · 영향받는 문서: logic-battle-event.md 8절, conceptual_scenario.md 4장

### 진영별 차례, 등장 카메라, 재생 시점의 기록
- 결정: 차례를 플레이어의 군 → 아군 편 AI 진영 하나씩 → 적 진영 하나씩으로. 진영은 스테이지 `Armies`(진영색, 이름, 플레이어 편 여부)로 정한다 · 이유: 사용자 "조조&손견&황보숭군이 동시에 움직이면 동맹군을 포커싱해도 움직임이 안 들어옴, 진영색도 그럴싸하게" · 영향받는 문서: logic-battle-event.md 1절, data-scenario-node.md, presentation-ui.md
- `internal/content`(`Stage.Armies`, 검증), `internal/core`(`State.Army`, `Unit.ActsIn(turn, army)`, `armyOrder`·`nextArmy`, `turn` 이벤트 `Text`), `internal/session`(`ResolvePhase`는 한 진영), `internal/ai`, `assets/scenario/hero/stage01~07.json`(`Armies`): 위 결정의 구현. `Army`가 빈 AI 차례(옛 저장·시험)는 그 편 전체
- `internal/gui/turn_banner.go`, `hud_panel.go`: 차례 배너와 HUD 머리를 진영 이름·진영색으로(황보숭군의 차례, 조조군의 차례)
- `internal/gui/enemy_camera.go`: AI 진영 카메라를 동맹군 차례에도 — 사용자 "동맹군이 움직이는 것도 자동으로 포커싱"
- `internal/gui/player.go`(`perform`), `field_state.go`(`areaCenter`): 병력 등장·지형 변화가 이어지면 그 장면 전에 카메라가 먼저 그곳으로 — 사용자 "병력이 나오는 걸 몰라서 화면이 멈춰 있는 줄"
- `internal/gui/battle_log.go`, `player.go`, `cutscene.go`: 대사·병력 등장 기록을 재생이 그 장면에 닿을 때 씀 — 사용자 "조조가 나오지 않았는데 조조 대사가 일람에 찍힘"
- `stage01.json`: 컷신에서 유비가 남쪽 울타리 통로 앞(17,21)까지 나아감, 출격 5라운드 / `stage02.json`: 화웅만 나서고 이숙은 관문을 지킴 — 진영별 차례로 B01이 짧아지며 유비 성장이 다시 처져서(단순 AI 캠페인 시험: 5판 중 4판 이상 승, stage_lv_balance.md 기준과 맞춤)

### 레벨 정책, 텍스트 CLI, B01·B03 다시 짜기
- 결정: 스테이지 레벨 정책 — 주력은 스테이지 n에 3 + 2×(n − 1), 적 병사 L 또는 L − 1, 적 장수 L + 1, 총대장 L + 2~3(거물 L + 5까지), 동맹 장수 L + 1. 한꺼번에 붙는 적 수와 무리 나누기까지 정했다 · 이유: 사용자 기획 · 영향받는 문서: stage_lv_balance.md(새), AGENTS.md(스테이지 편집 지침)
- 결정: B01 이야기를 플레이어 조작 없이 이벤트로 끝까지(등장 → 작전 대화 → 관우·장비가 울타리로 가서 불 → 번짐 → 조조·손견 → 출격 → 퇴각). 등무·정원지 일기토는 그대로 살림 · 이유: 사용자 "a~f까지는 조작이 아니라 이벤트로", 옛 B01 일기토 살리기 · 영향받는 문서: logic-battle-event.md 8절, conceptual_scenario.md 1장
- 결정: 가장 가까운 적만 치는 서툰 플레이어(`ai.RushNext`)로 B01~B03을 이기게 · 이유: 사용자 "단순 AI로 3스테이지 정도는 쉽게" · 시험: `ai/rush_test.go`(시드 1~5, 성장 이어받음)
- `assets/data/characters.json`, `internal/content`(`Character.Points`), `internal/core/engine.go`: 유관장 Lv3·특성치 200으로 시작 — 사용자 제안
- `tools/mapgen/layouts/hero/map01.txt`, `stage01.json`: 26×26으로 넓혀 성과 울타리 사이 띠를 여섯 칸으로, 울타리마다 통로 두세 곳(사용자: 울타리가 좁아 동맹군이 의미 없음). 울타리 불은 꺼지지 않고(사용자: 화공이 너무 빨리 꺼짐) 진영 안에 불씨(차례 시작 시 병력 20% 손실)를 군데군데. 불이 난 진영은 사기·순발·방어 약화(사용자 제안). 레벨은 정책대로(조조 Lv14 등 동맹 장수 Lv4로), 조조·손견군은 장수를 앞줄에 세운 세 줄 진형(사용자: 삼각형으로 빼곡함). 불에 쫓긴 남쪽 병사 셋이 유관장에게 덤벼 유비도 싸울 상대가 생김, 출격은 4라운드
- `tools/mapgen/layouts/hero/map03.txt`, `stage03.json`: 호로관을 좁고 긴 골짜기(11×26)로, 서량 전진 병력을 선봉·이각·이유 세 무리로 나눠 `react`로 길목에 세움. 여포가 나서면 이유 무리는 관으로 물러남 — 사용자 제안(맵을 좁고 길게, 닿으면 공격, 이야기 이벤트)
- `stage02.json`: 정책 레벨에 서량 기병 셋(L − 1) 돌격, 보병 넷(L − 2) 화웅 곁 대기 — 측정해서 정함(stage_lv_balance.md 3.2)
- `internal/content/content.go`, `internal/ai/ai.go`: 정책 `react` — 이동+사거리 안에 상대가 들어올 때만 움직여 친다. `AIPolicyVersion` `greedy-10` · 영향받는 문서: logic-battle-event.md 5.4, data-scenario-node.md, system-save.md
- `internal/ai/ai.go`: `DuelFirst` 장수는 일기토 상대가 살아 있는 동안 상대 쪽으로만 걷고 아무도 치지 않음 — 화웅이 관우 대신 유비를 쳐서 군주가 퇴각하던 문제
- `internal/core/formation.go`: 일기토의 `Supports`가 맞닿아도 일기토가 벌어지고, 주역이 퇴각했으면 첫 지원군이 대신 치름 — 호로관의 관우·유비 선공 연출이 데이터에만 있던 문제, 장비가 먼저 퇴각하면 여포를 이길 길이 없던 문제 · 영향받는 문서: presentation-duel.md, data-scenario-node.md
- `internal/gui/duel.go`: 먼저 나선 장수를 일기토 화면 앞에 세우고 주역은 지원군 자리로 — 변형 연출의 대사와 그림이 어긋나던 문제(전부터 있던 것)
- `internal/gui/game.go`(`replayOpening`), `view.go`: 전투를 연 명령(출전·배치 완료)이 낸 첫 차례 이벤트도 재생하고, 첫 작전 개요 창을 닫을 때까지 재생을 멈춤 — 사용자 "불이 붙는 걸로 시작하는 게 아니라 모션이 있어야지". 원인은 이 경우 GUI가 재생 없이 끝 상태를 바로 그리던 것 · 영향받는 문서: presentation-replay.md
- `internal/gui/view.go`, `game.go`(`briefed`): 첫 차례 재생이 기다리는 작전 개요 창은 재생이 남아 있어도 그리고 클릭으로 닫게 함 — 사용자 "1스테이지 전투 시작하면 아무것도 안 하고 가만히 있음". 창은 재생이 끝나야 그려지고, 재생은 창이 닫히길 기다려 서로 멈춰 있었다. 앞서 확인 데모가 창을 코드로 닫아서 놓쳤고, 이번엔 창이 등록한 클릭 버튼을 눌러 확인함
- `internal/gui/player.go`, `field_state.go`: 재생 중 지형 상태는 재생 전 모습을 들고 있다가 `terrain` 이벤트 차례에 바꿈, 전투 대사 여러 줄은 한 줄씩 — 사용자: 조조·하후돈, 손견·정보가 동시에 말함
- `internal/gui/field_night.go`: 밤에 유닛 둘레도 밝힘 — 사용자: 너무 어두워 누가 있는지 모름 · 영향받는 문서: presentation-ui.md 밤
- `internal/gui/dialogue_scroll.go`, `officer_intro.go`: 이야기(대화창·장수 첫 등장)는 인물 자신의 일러스트만, 병사·일러스트 없는 장수는 얼굴 없음(`storyPortrait`) — 사용자 요청 · 영향받는 문서: presentation-scene.md 초상
- `internal/cli/play.go`·`ascii.go`·`scenes.go`(새), `cmd/srpg-cli`: 번호 메뉴로 하는 텍스트 플레이. 장면·전투를 칸당 네 칸 글자 지도로, 대상은 번호와 능력치·예상 피해로. `-slot`으로 실행 사이를 이어 감 — 사용자 요청(에이전트가 창 없이 배치·이야기·난이도를 확인) · 영향받는 문서: system-architecture.md
- `cmd/_balance`(새, 임시): 정책 레벨로 스테이지를 시드마다 돌려 승률·성장·퇴각을 냄. `internal/ai/rush.go`(새): 서툰 플레이어 AI
- `.claude/skills/stage-debug`(새): 수치(`_balance`) → 텍스트 플레이(`srpg-cli`) → 화면 캡처 세 단계 스테이지 점검 스킬 — 사용자 요청, 직접 써 보고 등록

### B01을 "포위를 불로 뚫는 밤"으로 다시 짬
- 결정: 장사성을 맵 가운데 두고 남·서·동 세 진영이 에워싼 밤(북쪽은 강)으로 바꾸고, 유관장의 화공 → 조조·손견의 화공 → 성문 출격 → 황건 붕괴를 이벤트로 잇는다. 마을·서복(서서 복선)은 뺀다 · 이유: 사용자 기획. 옛 B01은 성이 서쪽 끝에 있어 포위가 보이지 않았고 마을 구도와 이야기가 따로 놀았다(약탈대 구도도 사용자가 어색하다고 봄) · 영향받는 문서: conceptual_scenario.md 1장, logic-battle-event.md 8절, logic-campaign.md 4절, data-map.md, data-scenario-node.md, presentation-ui.md(밤)
- `internal/content`(`Stage.Forced`·`Night`·`Lights`, `State.Grounds`), `internal/core/engine.go`, `deployment.go`: 강제 출전은 `start`가 `DeploymentPlan`대로 놓고 전투로 들어감, 전투 중의 `DeploymentPlan`은 빈 명령열(호출처 20여 곳이 그대로 동작) — 사용자: 강제출전 유관장, 배치 없이
- `assets/data/game.json`·`terrain.json`: 상태 `O` 열린 성문(성문 땅에만, 비용 1) — 땅을 바꾸지 않고 상태만으로 성문을 열려고. 맨 위 층이 비용을 정하는 규칙 덕에 엔진 변경 없이 지나갈 수 있다. 탄 울타리는 울타리 비용 0이 그대로라 못 지나간다(사용자 결정)
- `internal/gui/field_night.go`(새), `field.go`, `field_native.go`: 밤 어둠과 불·횃불 빛, 밤에는 HP 막대를 어둠 위에, 열린 성문은 문루 없이 바닥(`gatehouse_floor_*`)
- `assets/scenario/hero/maps/map01.json`(`tools/mapgen/layouts/hero/map01.txt`), `stage01.json`, `story01.json`, `assets/scenes.json`, `characters_story.json`: 새 맵(20×20)과 이벤트, 성루·황건 진영 장면, 병서는 늘 받음, 조무 추가·서복 삭제. 승리는 붕괴 플래그와 파재 격파 — 파재가 진입로 가까이 있어 불을 놓기 전에 끝나 버리지 않게
- 시험: `core/deployment_test.go`(강제 출전), `core/campaign_content_test.go`(`TestChangsheSiegeUnfolds`: 불 → 번짐 → 조조·손견 → 출격·퇴각 → 승리)

### 대화창을 줄이고 대사를 한 글자씩
- `internal/gui/dialogue_scroll.go`: 두루마리 도트 배율 4→3, 글자 34→26, 높이 UI 24%(150~190), 초상 최대 200, 이름패도 함께 줄임 — 사용자: 대화창과 글씨가 너무 크다
- `internal/storage/storage.go`, `gui/scenario.go`, `gui/windows.go`: 게임 화면용 `InstantText`(기본 꺼짐)를 새로 두고 대사를 45ms에 한 글자씩. `TextDelayMS`는 CLI의 글자 사이 대기로만 남김 — 사용자: 글씨가 팍 뜨지 말고 말하듯 한 글자씩. 저장된 설정의 `text_delay_ms: 0`이 기본값으로 쓰여 있어 기본값만 바꿔서는 반영되지 않아 새 항목으로 뺐다
- `internal/gui/scenario.go`, `game.go`: 줄 시작 시각을 게임 틱 대신 UI 초(`lineAt`)로 — 말풍선과 같은 시계를 쓰고, 틱을 올리지 않는 데모에서도 찍히게
- `internal/gui/scenario.go`(`typing`, `hurry`), `battle_speech.go`(`rushSpeech`), `game.go`: 찍히는 중에 클릭하면 남은 글자를 8배 빠르게(장면 대사는 한 번 더 누르면 다 나옴) — 사용자: 아무 데나 클릭하면 8배쯤 빨리. 한 번에 채우던 것보다 말하는 느낌을 남기려고
- `internal/duelview/bubble.go`(`DrawTyped`), `gui/battle_speech.go`: 전투맵 말풍선도 한 글자씩, 크기는 전체 문장에 맞춰 고정. 일기토 말풍선은 그대로 한 번에 — 사용자: 일기토는 실시간·급박한 연출이라 예외

### 벡터로 그리던 그림을 수제 픽셀 시트로
- 결정: 그림 역할을 하는 것(효과·입자·아이콘·장식 테두리·무늬·맵 장식)은 수제 픽셀 시트로 그리고, 맵 칸 도형·능력치 육각형·단색 채우기·단순 테두리·글자는 벡터로 둔다 · 이유: 도트 유닛 사이에서 안티앨리어싱된 매끈한 도형이 화풍이 따로 놀았다. 칸 마스크는 마름모 PNG로 찍어 봤으나 소수 배율에서 경계가 들쭉날쭉해(이미지 확대의 한계) 화면 해상도로 칠하는 도형으로 되돌렸다 · 영향받는 문서: tools-build.md, 각 원본 README
- `tools/build_effects.py`(새, `build_projectiles.py` 대신), `tools/pixelgrid.py`(새), `../tools/spritetool/assets/ver5-fx`·`ver5-outside`·`ver5-ui`(새): 스프라이트를 레이어(아스키 격자 또는 `gen.py`의 부드러운 반투명 그림)로 쌓고 레이어마다 투명도·합성(보통/빛)을 줘 보통 시트와 빛 시트로 굽는다 — 사용자 제안: 불투명으로 찍고 레이어별 알파, 부드러워야 하는 것만 Python
- `internal/gui/shots.go`(새), `effects.go`, `damage_popup.go`, `projectile.go`: 책략(회복·물·불·버프·디버프)·전투(베기·화살 16방향·크리티컬·방어막)·피격(베기 궤적·먹물·치명 고리·회복 줄기) 효과와 모든 입자, 투석 그림자를 시트로 그림. 버프·불똥처럼 색이 바뀌는 것은 흰색을 물들이고 방어막은 좌우를 뒤집어 씀 — 화살은 도트를 돌리지 않으려고 방향을 프레임으로
- `field.go`, `field_deployment.go`: 하이라이트와 배치 음영을 칸 경로(`cellPath`) 하나로 칠함, 배치 음영은 배치 칸만 남기고 화면 전체를 어둡게 — 벡터 마름모 이미지·화면 크기 마스크와 캐시를 없애고 소수 배율의 칸 이음매를 없앰
- `scene.go`, `duelview`, `field_outside.go`, `unit_bar.go`, `skin.go`, `menu_panel.go`, `hud_units.go`, `dialogue_scroll.go`: 장면 모닥불(불길 줄 + 빛)·꽃잎, 일기토 섬광·바닥 반점, 맵 밖 소나무·돌, HP바, 창 테두리(17×17을 9조각), 메뉴 아이콘·삼각 표시, 두루마리 말림 그늘·나뭇결을 시트로 그림. 창 테두리는 그림 1px = UI 1px 최근접(4배 그림을 선형 축소하면 밉맵으로 1px 선이 번졌다), 아이콘·표시는 4배 그림을 선형 축소하고 8px 여백(이웃 그림이 섞여 들었다)
- 확인: 매 단계 scratchpad 사본 두 벌의 실제 렌더를 같은 프레임으로 캡처해 비교. `_uidemo-vm` 기본 크기는 UI를 절반 버퍼에 그려 키우므로 1px 비교는 `-size 2560x1700`

## 2026-10-18

### 후보 그림을 게임에 연결: 성문·울타리·불·그을음·다리 손상, 장면 맵 14개
- 결정: 후보 그림(`assets_candidate/`) 중 옛 기둥 성문 A(`gate_*`)와 숲 속 덤불 시안은 넣지 않는다. 성문 C는 "진입 불가 성문 타일"로, 성벽 줄의 한 칸을 대신하는 새 땅 `m`(성문)으로 둔다(구조물이 아니라 땅인 까닭: 성벽 위에는 구조물이 없다는 규칙을 지키고, 방향은 이웃 성벽이 정한다). 울타리는 구조물 `z`(진입 불가), 다리의 손상·파괴는 `On: "b"`인 상태 `d`·`x`로 둔다(이벤트로 다리를 끊을 수 있다)
- `tools/build_extra.py`(새): 후보 그림 108장(+ 짚집 `hut`)을 `assets/graphics/map/extra.png` 한 장으로 묶고 불·연기 줄 6개를 `graphics/effects/`로 옮겨 `index.json`의 `extra`·`effects`에 올림 — 게임이 후보를 바로 읽게
- `assets/graphics/index.json`, `internal/gui/assets.go`: `extra`를 소품으로, `effects`를 `Assets.Flames`로 읽고 `wall_clean_NN`을 전투맵 성벽(`wall_NN`)으로 대신 씀(이음새 눈금 없는 성벽) — 성벽이 이어진 줄이 깨끗이 보이게
- `assets/data/game.json`, `terrain.json`, `mapeditor.json`: 땅 `m` 성문, 구조물 `z` 울타리, 상태 `d` 손상·`x` 파괴(`On`, `Look`)와 병종군별 비용(성문·울타리·파괴 0, 손상 2) — 위 결정
- `internal/content/terrain.go`, `internal/core/battle_events.go`: 상태의 `On`·`Look`, `terrain` 동작이 놓을 수 없는 칸(다리가 아닌 칸의 손상)을 건너뜀 — 풀밭에 다리 파괴가 놓이지 않게
- `internal/gui/field_state.go`(새), `field_native.go`, `field.go`: 칸의 상태 모양(`Looks`)을 필드에 알려 불씨·화염은 후보 불꽃 줄과 연기, 그을음은 바닥 덧씌움·불탄 마을·주둔지·숲으로, 다리는 손상·파괴 그림으로 그리고 성문은 성문 누각, 울타리는 이웃과 이은 울타리(칸 두 배 크기)로 그림. 옛 절차 불꽃(`fire.go`)은 지움 — 그림 불꽃으로 바꿨고 둘이 겹치지 않게
- `internal/gui/uidemo_mapfx.go`, `uidemo_scenemap.go`(새), `uidemo.go`: 데모 `mapfx`(전투맵 새 요소 모음)·`scenemap`(장면 맵 보기), `battle`이 맵을 바꾼 채 시작하는 `battleWith`, `uidemo_fire.go`가 맵 밖 칸에 불을 놓아 `CorruptSave`가 나던 것을 고침
- `tools/scene_maps/export.mjs`, `build.py`(새): 후보 viewer의 JS 장면을 Node로 돌려 그림 배치를 뽑아 장면 맵 14개(`graphics/maps/S_vil_*`·`S_tent`·`S_road`·`S_hill`·`S_army_camp`·`S_castle_out*`·`S_courtyard`·`S_rampart`·`S_office`·`S_palace`·`S_house`·`S_garden`)를 만듦 — 시나리오에서 `scenes.json`의 `map`으로 쓰게. 후보의 한 칸이 게임 소타일과 같은 크기라 네이티브 맵으로 만들어 그림 픽셀을 그대로 둠. 유닛·불꽃·하늘·밤 색은 뺌
- `internal/gui/assets.go`, `field.go`: 맵 파일의 `native`·`visual`·`small_tiles`·`scene`을 읽고 `scene` 맵은 외곽 그늘·바닥 무늬 채움 없이 그림 — 장면 맵이 끝나는 곳까지만 그려지게
- `tools/scene_maps/wire_story.py`(새), `assets/scenes.json`: 이야기의 `scene` 노드 장소 22곳을 맵에 대응시켜 대화 노드 235개를 장면 맵 위에 올리고 그 구간에서 말하는 인물을 맵의 빈 땅에 마주 보게 세움(배우, 비트는 비워 둠) — 장면 맵을 만들어 두기만 하고 `scenes`가 비어 있어 게임에서 하나도 안 쓰이던 것을 고침
- `internal/gui/scene.go`: 배우가 없는 장면의 카메라를 맵 가운데로 — 배우 평균 위치를 쓰던 계산이 배우 없이는 맵 모서리를 비추어서
- 시험: `content/terrain_test.go`(성문·울타리·다리 상태), `core/fire_test.go`(다리 상태는 다리에만), `gui/field_state_test.go`·`scene_maps_test.go`(그림 로드, 장면 맵 14개 로드·그리기)
- 영향: 이전 저장은 `Rules` 변경 없이도 콘텐츠 해시가 달라 호환되지 않는다

### 지형을 땅·구조물·상태 세 층으로 나눔
- 결정: 한 칸(대타일)이 규칙의 근간이고 `{땅, 구조물, 상태}`다. 소타일은 그림을 매끈하게 하는 표현이라 저장하지 않고 땅을 2×2로 펼쳐 그림 쪽에서 만든다(1~7장 맵의 소타일은 전부 2×2로 균일해서 잃는 정보가 없었다). 우선순위는 땅 < 구조물 < 상태이고, 이동 비용·배율·회복은 값을 말하는 가장 위층이 이기며 `Water`·`Castle`·`Ambush`는 어느 층이든 가지면 참인 조건이다. 글자 하나가 땅·구조물·상태를 한꺼번에 나타내 마을·숲 위에 불을 붙일 수 없고 그을음을 더할 수 없던 한계를 풀려고
- 결정: 구조물은 놓을 수 있는 땅이 정해져 있다(관문은 성내, 다리는 물, 나무는 초원·황무지, 마을·주둔지는 초원·황무지·성내, 성은 초원·성내). 성벽·절벽은 구조물이 없다. 불씨(영구, 배율 0.8, 차례 시작 병력 -20%, 비용은 아래층)와 화염(진입 불가, 라운드마다 줄어 끝나면 그을음)과 그을음(규칙 효과 없음)이 상태이며 이벤트로만 생긴다. 구조물을 없애는 `Burns`는 두지 않는다
- `assets/data/game.json`: `Tiles`를 `Grounds`·`Structures`·`States`로 나누고 `EdgeTile`을 3글자(`w--`)로 바꿈 — 위 결정
- `assets/data/terrain.json`: 병종군마다 `Ground`·`Structure`·`State` 표로 바꿈. 값을 말하는 칸만 적음 — 위층이 정의하면 이기고 아니면 아래층을 따르게
- `assets/data/mapeditor.json`: 브러시를 층+글자 두 글자(`gg`·`st`·`ee`…)로 바꿈 — 브러시가 자기 층만 칠하게
- `assets/scenario/hero/maps/map01~07.json`, `tools/mapgen/layouts/hero/*.txt`: 3글자 칸 형식(`MapVersion` 2)으로 다시 만듦. 옛 `Resolved` 글자와 칸마다 대조해 모두 같음을 확인함. 관문 4칸(맵 1·3·5)은 땅이 초원에서 성내로 바뀜
- `assets/scenario/hero/stage01.json`: `terrain` 동작의 `Tile`을 `State`로 바꿈 — 황건적이 놓는 불(4라운드)은 화염 `F`, 마을이 타는 불은 불씨 `e`
- `tools/mapgen/mapgen.py`: 공백으로 구분한 3글자 칸을 받고 한 글자 옛 표기는 별칭으로 풂 — 새 형식, 옛 배치 호환
- `internal/content/terrain.go`(새): `Ground`·`Structure`·`State`·`Cell`과 합성 조회(`Move`·`Props`·`CellName`·`Glyph`·`ValidCell`) — 규칙 합성을 한 곳에 둠
- `internal/content/content.go`, `validate.go`, `battle_events.go`: `Tile`·`Tiles`를 새 표로, 동작 `Tile` → `State`, 표 검증 — 새 형식
- `internal/content/map_document.go`, `map_graphics.go`, `scenario.go`: 3글자 `Cells`, 층별 `Paint`(구조물이 설 수 있는 땅만, 땅을 바꾸면 설 수 없는 구조물은 지움), `Resolved`·다수결·소타일 저장 제거, 그림용 소타일과 글자 행은 칸에서 만듦 — 소타일은 표현
- `internal/core/*.go`: `Cell`·`CellProps`로 합친 칸을 읽고, `TileOverrides`를 `TileStates`(상태만, 끝나면 `Then`)로 바꿈, `Format` 4·`rules-14`, 물 위 배치 금지는 구조물 없는 물만, `NextTurnRecovery`의 불 피해 표시(`RestHP != 0`) — 상태 규칙
- `internal/ai/ai.go`: 회복 칸 선호를 글자 비교(`k`·`v`)에서 `RestHP > 0`으로 바꿈, `AIPolicyVersion` `greedy-9` — 성·관문도 회복 칸이라서(주석이 원래 "village or castle floor"라 했다)
- `internal/gui/*.go`: 불꽃을 상태의 `Blaze`로, 정보창을 칸 기준으로(불 피해 줄 `차례 시작 병력 -N%` 추가), 에디터를 칸 단위 칠하기·층별 브러시·세 층 표시로 바꿈, `uidemo_fire`의 복원 오류(맵 밖 칸) 고침
- `internal/cli/cli.go`: 지도 출력이 칸의 구조물/땅 글자와 상태(`*`)를 보임
- `internal/testdata/mini/*`, 각 패키지 시험: 새 형식으로 옮기고 합성·상태 흐름·구조물 검증 시험(`content/terrain_test.go`, `core/fire_test.go`)을 더함
- `docs/data-map.md`, `logic-combat.md`, `logic-battle-event.md`, `data-scenario-node.md`, `tools-editor.md`, `system-save.md`, `system-architecture.md`, `todo/engine.md`, `assets/data/README.md`: 현재 동작으로 고침 — 문서가 코드와 맞게
- 영향: 이전 저장은 모두 호환되지 않는다. 숲 비용(다른 세션의 미커밋 변경)은 그대로 옮겼다

### 1~9장 일기토를 이야기와 성격에 맞춰 다시 씀
- `assets/scenario/hero/stage01.json`: 영천에 등무(북쪽 진영)와 정원지(등무가 쓰러지면 등장)를 놓고 옛 캠페인의 두 일기토(장비·관우 승, 둘 다 전사)를 되살림 — 새 시나리오로 옮기며 빠졌던 연의 1회의 두 장면이라서. 정원지의 "등무가 죽었다" 대사가 맞도록 등장 순서를 이벤트로 묶음
- `assets/scenario/hero/stage04.json`: 변수에 여포 대 하후돈(하후돈 열세·퇴각)과 여포 대 장비(무승부, 장비가 호로관보다 수세에 몰리지만 버팀)를 더하고 여포에 `DuelFirst`, 부목표를 "조조 생존"으로 줄이고 승리를 "유비만 동쪽 끝에 도달", 패배에서 조조 퇴각을 뺌 — 하후돈이 퇴각하면 "조조군 장수 전원 생존"을 못 이루고, 조조 퇴각이 패배면 "조조 생존"이 늘 참이라서
- `assets/scenario/hero/stage05·06·07.json`: 신도성 순우경(술기운·코 복선), 거록 안량(결과를 무승부에서 장비 압승으로 바꾸고 관우 대 화웅 정도의 격차), 계교 문추(조운을 언급한 오기, 장비 승)의 `Beats`를 새로 씀. 계교 오프닝은 컷신 근사를 버리고 일기토 공손찬 대 문추(무승부, 둘 다 생존)를 `duel` 동작으로 치르게 함
- `internal/content/battle_events.go`, `validate.go`, `map_document.go`: 일기토의 아군은 `Party`에 있어도, 적은 이벤트가 `Side: "enemy"`로 만들어도 되게 풂 — 하후돈·공손찬(처음부터 있는 NPC)과 여포·정원지(이벤트 등장)를 일기토에 쓰려고
- `internal/core/campaign_content_test.go`: 이벤트로 나타난 호위병을 치워 일기토 상대 옆자리를 비움
- `docs/data-speech-style.md`: 장비는 형들을 `형`(관우는 `형님`)으로 부르고 방언은 살짝만, 하후돈·순우경·안량·문추·공손찬 말투와 여포의 `애꾸` 호칭을 더함
- 영향: `docs/conceptual_scenario.md`, `data-scenario-node.md`, `todo/data.md`

### 숲을 지나갈 수 있게 하고 병력이 나무 사이에 서도록 그림
- `assets/data/terrain.json`: 숲(`f`)의 비용을 0에서 보병·궁병·서생·적병 그룹 1, 기병 그룹 2로 바꿈. 발석거는 궁병 그룹에 묶여 있어서 `machine` 그룹을 새로 만들고(궁병 표 복사, 숲 비용 2·배율 1.1) `classes.json`의 `catapult`가 쓰게 함. 그룹 이름은 `siege`로 하려다 엔진 소스에 게임 내용을 쓰지 않는 시험(`purity_test`)이 병종 태그 `siege`와 겹쳐 막아서 `machine`으로 함
- `internal/gui/field.go`·`field_native.go`: 숲 그림의 깊이값을 칸 중심보다 0.1 뒤로 옮겨 숲 칸의 병력보다 나중에 그림 — `assets_candidate`의 "숲 속 병력" 시연 중 ② 나무 사이(반투명)를 고름. 가려진 부분의 반투명은 기존 규칙
- `internal/content/forest_terrain_test.go`: 숲 비용이 병종 태그(`mounted`·`siege`)와 맞는지 시험
- 영향: 숲 비율이 높은 맵 2·4·6은 길이 크게 열림. 매복·스테이지 설계는 아직 안 맞춰 봄

### 스테이지 번호를 1부터 이어서 다시 매김
- `assets/scenario/hero/stage03~09.json`·`maps/map03~09.json`·`tools/mapgen/layouts/hero/map03~09.txt`: 이야기 번호(1·3·4·5·7·8·9)를 따르던 이름과 ID를 `B01~B07`·`stage01~07`·`map01~07`로 바꿈, 전투 노드(`story03·04·05·07·08·09`)의 `Stage`와 변수 추격전의 `flag-b05-lubu`를 `flag-b04-lubu`로 맞춤 — 스테이지 2가 없는 번호 구멍을 없애려고(스토리 번호는 그대로)
- `internal/*/coalition_test.go`·`gui/*_render_test.go`·`core/campaign_content_test.go`·`cmd/_m8check`·`docs/data-map.md`: 새 ID에 맞춤
- 영향: 옛 저장은 `ContentHash`로 어차피 거부됨

### 시나리오 1~9장을 데이터로 만들고 옛 캠페인을 교체함
- 도원결의·사수관·호로관 세 판짜리 옛 캠페인을 지우고 `conceptual_scenario.md`의 1~9장(영천~계교)을 장 9개·스테이지 7개·맵 7개로 만듦. 맵은 글자 배치에서 생성(`tools/mapgen`). 새 인물 26명(`characters_story.json`)과 화계서(`fire_manual`)를 더함. 책략 「화계」 보상은 부목표 플래그를 전투 뒤 `branch`가 읽고 `grant`로 장비를 주는 방식이라 새 노드 종류 없이 해결함. 일기토 연출은 새로 쓴 것 대부분이 기본 연출이고 호로관·사수관의 것만 옛 연출을 이어씀.
- 호로관의 삼영전을 일기토 하나(`hulao-brothers`)와 `Variants`(먼저 맞닿은 장수)로 합침 — 일기토가 인접하는 순간 자동으로 벌어져 셋으로 나눠 두면 셋이 따로 벌어질 수 있어서.
- 영향: `assets/scenario/hero/`, `assets/data/characters_story.json`, `internal/core/campaign_content_test.go`, `tools/mapgen/`, `docs/todo/data.md`

### 전투 연출용 이벤트 동작(`buff`·`join`·`move`·`cutscene`·`duel`)을 둠
- 전투 도중 능력치 보정(손견군 약화)·조작 가능한 인물의 합류(조운)·이동력과 무관한 여럿 동시 이동(백마의종)·전투 위의 연출(`cutscene`: 묶음별로 동시/순차, 병력·병법은 바꾸지 않고 끝 위치만 남김)·인접하지 않은 일기토를 지금 치르기. 연출은 전투 화면 위에서 기존 병종 동작(`attack` `hit` `block` `exhausted`)으로 하고 새 스프라이트가 필요 없음. 일기토를 명령 종류와 상관없이 앞 동작 뒤에 보이도록 재생을 고침(자동 일기토가 이동 뒤에 나오도록).
- 영향: `internal/core/battle_events.go`, `internal/gui/player.go`·`cutscene.go`, `docs/logic-battle-event.md`·`presentation-replay.md`

### 불을 타일 두 종류와 `terrain` 동작으로 표현함
- 불붙은 땅(`F`: 모든 병종 배율 0.8, 자기 차례가 시작될 때 선 병력은 최대 병력의 20%를 잃음, 지나가기만 하면 피해 없음)과 불길(`W`: 진입 불가). 불이 붙는 것은 이벤트 `terrain` 동작이 칸의 타일을 바꾸는 것으로만 일어나고, 변경은 상태에 저장되며 `Turns`로 꺼지게 할 수 있음(병법이 나중에 같은 수단을 쓸 수 있게). 불이 번지는 규칙은 두지 않음.
- 영향: `internal/core/battle_events.go`·`combat.go`·`rules.go`, `internal/gui/fire.go`, `assets/data/game.json`·`terrain.json`

### 유닛 행동 정책(`hold`·`assault`·`march`·`flee`)과 `ai` 동작을 둠
- 스폰의 `Guard`(제자리)와 스테이지 `Charge`(적이 처음부터 진군)를 유닛별 `Policy`로 바꾸고 `march`(목표 칸으로 가며 교전)·`flee`(목표 칸으로 달아나 맵을 떠남)를 더함. 이벤트 `ai` 동작이 정책을 바꿈. `charge`라는 이름은 데이터의 특성 ID와 겹쳐 엔진 소스에 못 써서 `assault`로 했고, `flee`가 맵을 떠나는 것은 AI가 아니라 엔진 규칙(`retreat`)이라 `defeated` 조건으로 볼 수 있음. 정책을 이벤트가 바꿀 수 있어 저장 검증은 정책의 모양만 봄.
- 영향: `internal/ai/ai.go`, `internal/core/engine.go`·`battle_events.go`, `docs/logic-battle-event.md`·`data-scenario-node.md`

### 일기토를 인접하는 순간 자동으로 벌이고 연출을 스테이지 파일에 합침
- 공격이 일기토로 바뀌던 방식을 없애고, 지정한 두 장수가 인접한 상태가 되면(이동·소환·개전 어느 경우든) `settle()`의 첫 단계에서 벌어지게 함. 결과는 지금처럼 데이터로 고정. 미리보기 이동에서는 일기토를 보일 수 없어서 일기토가 벌어지는 칸으로 이동할 때 확인 창을 한 번 거침(`DuelAt`). 이동해서 맞닿은 장수(`First`)에 따라 연출 변형(`Variants`)을 고름.
- `assets/duels.json`을 없애고 연출(`Beats`·`Supports`)을 스테이지 파일의 일기토 항목에 합침 — 규칙 결과와 연출이 한 곳에 있어 어긋나지 않게. 연출의 마지막 장면이 `Outcome`과, 떠나는 장수의 결과(`retreat`)와 맞는지 로드 때 확인함.
- 영향: `internal/core/formation.go`, `internal/duel/scripts.go`, `internal/gui/command.go`·`duel.go`, `docs/logic-duel.md`·`data-scenario-node.md`·`presentation-duel.md`

### 승패를 목표 목록으로 바꾸고 부목표와 필수 출전을 둠
- `Boss`·`Threshold`·`Goal`·`Limit`를 없애고 스테이지가 `Victory`·`Defeat`(`[{If, Text}]`)·`Sub`·`Required`·`Max`를 가지게 함. 목표의 조건은 전투 이벤트 조건 문자열을 그대로 써서 도달(`at`/`allat`)·점령(`at:enemy:구역`)·전멸(`alldefeated:enemy`)·버티기(`round>=N`)에 별도 어휘를 만들지 않음. 군주 퇴각과 아군 전멸은 `Defeat`와 무관하게 늘 패배. `TurnLimit`은 "마지막 라운드까지 이길 수 있다"는 규칙이 달라 그대로 둠.
- 부목표는 승리 순간 판정해 보상과 이야기 플래그를 줌. 책략 습득 같은 보상은 플래그를 읽는 전투 뒤 노드가 맡음.
- 영향: `internal/core/engine.go`, `internal/content/battle_events.go`, `internal/gui/hud.go`·`windows.go`, `docs/logic-battle-event.md`·`data-scenario-node.md`

### 전투 이벤트를 조건과 동작(`If`/`Do`)으로 통합함
- 옛 `Trigger`(`boss-alone`·`duel`)와 `Spawns`·`Dialogue` 필드를 없애고, 이벤트가 상태 조건(`round` `turnstart` `defeated` `at` `adjacent` `hp` `duel` `flag` `any` …)과 동작(`say` `spawn` `remove` `flag`)을 갖게 함. 스폰에 `Group`·`Side`, 스테이지에 번호 붙은 `Areas`. 시점 필드 없이 `turnstart:진영` 조건으로 "한 차례를 버텼다"를 표현하고, 전투 중 `flag`는 승리 때 합쳐지는 `PendingFlags`에 적음. 반복 이벤트(`Repeat`)는 조건이 거짓에서 참이 될 때만 발동하고 `spawn`은 쓰지 못하게 함 — 저장 검증이 이벤트 스폰을 기준으로 삼기 때문.
- 영향: `internal/core/battle_events.go`·`cond.go`, `internal/content/battle_events.go`·`cond.go`, `docs/logic-battle-event.md`·`data-scenario-node.md`

### 민중 도트 3종(남자·여자·노인) 추가
- `tools/doteditor/tools/mounted_kits/commoners.py`(신규): 서생 몸체에 베 튜닉·바지/치마·맨발·등짐을 입힌 무기 없는 민중 키트 3종(`commoner_man`·`commoner_woman`·`commoner_elder`). 남자는 수건 두른 상투, 여자는 쪽머리 없이 어깨까지 내려오는 머리, 노인은 회색 줄무늬 백발에 흰 수염과 지팡이 — 진영색을 쓰지 않아 스테이지 진영에 물들지 않게 하고, 셋을 한눈에 구분하려고
- `tools/doteditor/units/commoner_{man,woman,elder}.yaml`(신규): idle·walk·hit·exhausted·block 변환 결과(attack 없음)와 태그 색 — 비전투 시트도 같은 파일을 쓰려고
- 결정: 아이 손잡기·업기와 할머니는 뺌 — 아이가 5px 기둥처럼 읽혀 어색했고 할머니는 여자와 구분이 안 돼서
- `assets/sprites/commoner_{man,woman,elder}.spr`, `internal/sprite/testdata/units/commoner_*.png`(신규): 위 도트를 빌드한 결과와 비교용 PNG — 스프라이트 시험이 .spr마다 PNG를 요구해서
- `assets/data/characters.json`: 템플릿 캐릭터 `troop_commoner_man`·`troop_commoner_woman`·`troop_commoner_elder`(민중, 경보병 병종, 맨손)를 추가 — 스테이지·장면에서 `Character`로 바로 세울 수 있게

### 시나리오를 `assets/scenario/`로 옮기고 장 파일과 스테이지·맵 파일로 나눔
- `assets/data/script.json`·`maps/B0x.json`을 `assets/scenario/<시나리오>/`의 `scenario.json`(`Campaign`+`Chapters`)·`storyNN.json`(장의 노드)·`stageNN.json`(스테이지)·`maps/mapNN.json`(지형)으로 나눔 — 장 흐름이 한 곳에서 보이고, 큰 `Cells`가 사람이 고치는 스테이지 규칙과 섞여 diff를 해치지 않게. 스테이지 ID는 그대로(`B01`)이고 파일은 접두어를 뗀 번호. `Stage.Next`는 없애고 노드 `Next`와 장 순서(`Data.After`)가 대신함. 옛 데이터와 같은 시드의 AI 완주 상태 해시가 같음을 확인.
- 영향: `internal/content/scenario.go`, `internal/mapedit/store.go`, `docs/data-scenario-node.md`·`logic-campaign.md`·`data-map.md`

### 스토리 노드를 늘리고 플래그를 둠
- `say`·`narrate`·`scene`·`set`·`branch`·`end`를 더하고 `preparation`을 `battle`로, 문자열 안의 `이름:` 파싱(`dialogue`)을 `Speaker` 필드로 바꿈. `State`에 `Flags`·`Choices`·`Place`(저장 `Format 3`). 분기 조건은 문자열(`flag:` `alive:` `choice:노드=옵션` `won:` …)로 적고 로드 때 파싱·검증함.
- 영향: `internal/core/engine.go`·`cond.go`, `internal/content/cond.go`, `docs/todo/engine.md`

### 후보 그림(assets_candidate) 첫 묶음
- `assets_candidate/`: 새 폴더(게임 자산은 건드리지 않음). 닫힌 관문, 불탄 숲·나무·마을·주막, 그을음 3단계, 울타리 16종, 손상·파괴 다리, 화로·지도 탁자, 불길·연기 프레임과 장면 4개 시연(`viewer.html`) — 불·연기·그을음·울타리·관문·다리로 시나리오 장면을 꾸미려면 무엇이 필요한지 눈으로 보고 고르려고. 기존 그림을 바탕으로 만들어 도트 스타일을 맞춤. 이어서 전투맵(데포르메)·장면 크기를 나눔: 성문은 주둔 가능한 관문 타일과 구분되게 새로 그린 한 칸 성문으로(바닥 + 통로 앞뒤 끝의 문틀 두 개, 문 위는 비움 — 열리면 병사가 걸어 지나가도 어색하지 않게). 문짝에 두께와 외곽선을 주고 안쪽으로 열려 옆 성벽에 붙게 한 뒤, 다시 슬레이트 지붕을 얹되 기둥을 32px로 높여 기병이 지나갈 높이로 함(바닥·뒤 문틀·앞 문틀·지붕 4층). 도개교 성문은 어색해서 접고, 처음 형태(돌 블록 + 아치 + 지붕)를 주변 성벽 높이로 낮춘 성문 C로 대체(열리면 그림이 사라짐). 성문 C는 성벽 블록 그림 위에 만들고 아치를 반원 머리로 고침 — 바닥 외곽선이 안쪽으로 들어가 보이고 문 오른쪽 위가 눌려 보이던 것을 바로잡음. 성벽 칸 이음새의 세로 눈금을 지운 성벽 `wall_clean_*`도 추가. 시나리오 장면 후보 9개(길·언덕·진영·성 밖·성 안·성루·관아·궁궐·동승의 집·조조의 후원)와 새 소품 11종(병풍·침상·등롱·휘장·계단·정원석·매화·정자·이정표·향로)을 추가 — 시나리오 52장면의 장소를 전부 덮기 위해. 성루는 바닥 전체를 돌 통로로 하고 오른쪽 위 가장자리만 성가퀴로, 길은 길 방향을 따라 걷게, 관아·궁궐은 단상과 융단 중심으로 배치를 다시 짜고 휘장을 벽 방향에 맞춤. 이어서 모든 실내·마당·진영 배치를 isometric의 두 축(오른쪽 아래·왼쪽 아래 대각선)에 맞춰 다시 짬: 옥좌 단상 `throne_*`를 새로 그려 오른쪽 위 벽에 붙이고 융단·기둥·신하를 단상에서 왼쪽 아래로 줄세움, 병풍은 방향이 벽과 맞게 고침 — 화면 세로 대칭 구도가 어색했음. 성 안 관청(`hall_*`)·매화·태호석·정자는 2D로 그린 것이 어색해서 `tools/unit3d` 셀 렌더러로 3D 모델링해 다시 그림(`tools/gen_3d_props.py`). 야외 장면은 지형 규칙을 화면 끝까지 이어 그리고 둘레에 나무를 흩어 검은 여백을 없앴으며, 성루·성 안에는 하늘(낮·저녁·밤) 배경과 화면 끝까지 이어진 돌바닥을 넣고, 후원은 정자를 가운데로 옮김. 성 밖은 성벽을 화면 끝까지 늘리고 앞에 해자·나무다리, 뒤에 성 안(돌바닥·관청들)이 보이게 다시 짬. 이어서 장면용 큰 성벽 세트(성가퀴 달린 성벽·성문 누각)를 3D 모델로 새로 만들어 성 밖에 쓰고(성벽 두께는 한 칸 전체로 성문과 면을 맞추고 성가퀴는 칸 안에서 온전히 끝나게(칸마다 하나·활구멍), 조각은 그 칸의 앞면 기준으로 잘라 성문과 이어지는 곳이 비지 않게, 성문은 네 칸 폭에 통로 두 칸·가로로 반씩 두 조각(왼쪽 반은 유닛 앞, 오른쪽 반은 유닛 뒤에 그려 통로 안 병사가 오른쪽 기둥에 가림; 통째로 그린 그림을 화소 단위로 나눠 잘린 곳에 외곽선이 없음), 다리는 전투맵 한 칸 그대로에 해자 두 칸 폭), 성 안·성루는 기존 전투맵 성벽이 어울려 되돌림, 성내 큰길 타일과 격자로 가지런한 관청 배치를 넣음 — 전투맵 성벽은 데포르메되어 낮고 성문 열림 쪽 끝 면도 깨졌음, 불꽃은 좁은 불꽃 여러 개 타원 배치로, 울타리는 전투맵용 낮은 것과 장면용 두 벌로 다시 만듦. 숲 칸에 선 병력의 표현 시연 "숲 속 병력"(현재 / 발치 덤불 / 나무 사이 반투명 / 그늘+덤불)과 덤불 `cover_bush_*` 3종을 추가 — 현재는 병력이 자기 칸의 나무 앞에 온전히 서서 숲에 있다는 느낌이 없었음.

### 설정에 경험치 배율을 추가
- `internal/storage/storage.go`: `Settings.XPPct`(60~100, 기본 80)와 검증, 선택지 목록을 `ScalePcts`로 데미지와 공용 — 레벨업 속도를 사용자가 조절하게.
- `internal/core/types.go`, `api.go`, `growth.go`: `State.XPPct`·`SetXPPct`, `actionXPAmount`·`supportXP`에서 곱함(최소 1) — 전투 행동·방어·지원 경험치와 예측 창이 같은 값을 쓰게. 이벤트 보상으로 한 칸을 주는 경우(`formation.go`)는 곱하지 않음.
- `internal/session/session.go`, `internal/gui/windows.go`: 요청마다 엔진에 동기화, 설정 창에 `경험치 배율` 줄 추가(창 높이 604).
- 테스트와 `docs/system-architecture.md`, `presentation-ui.md` 갱신.

### 초열 병법 소모 40, 이유 통솔 70, 문관 계열 회복 기본값 8
- `assets/data/skills.json`: 초열 `Cost` 50 → 40 — 첫 화계를 더 자주 쓰게.
- `assets/data/characters.json`: 이유 통솔 61 → 70 — 병법 최대치 68 → 73.
- `assets/data/classes.json`: 서생·참모·군사·방술사·선술사 `RecoveryBase` 5 → 8 — 문관 계열의 병법치 회복을 올림(이유 17 → 20). `docs/logic-combat.md` 갱신.

### 데미지 배율 선택지를 60~100%로, 기본 80%
- `internal/storage/storage.go`, `session/session.go`: 선택지 30·50·70·100 → 60·70·80·90·100, 값이 없으면 80(`DefaultDamagePct`). 세션은 `DamageScale()`을 엔진에 동기화 — 30%는 너무 느려져 쓸모가 적고 기본을 100%보다 낮게 두고 싶다는 요청.
- 테스트와 `docs/system-architecture.md`, `presentation-ui.md` 갱신.

### 2회 공격의 두 번째 타격을 ×0.7로
- `internal/content/content.go`, `assets/data/game.json`, `internal/testdata/mini/game.json`: `Rules.DoubleShare`(0.7) 추가 — 연타가 첫 타와 같은 피해를 내면 치명과 겹쳐 한 대상 3.0배까지 가서 과함.
- `internal/core/combat.go`: `attackOn`과 `counterBack`의 두 번째 타격에 곱함. 요극 추가 공격은 처음 해석(후속타 = 요극)이 틀려 되돌렸고 비율이 없다. 한 대상 최대는 1.5 + 1.5×0.7 = 2.55배(반격은 ×0.7 더).
- `internal/core/double_share_test.go`: 비율 검사. `docs/logic-combat.md` 갱신.

### 설정에 데미지 배율을 추가하고 선택지를 버튼 줄로 바꿈
- `internal/storage/storage.go`: `Settings.DamagePct`(30·50·70·100, 0은 100)와 검증 — 전투 속도를 사용자가 조절하게.
- `internal/core/types.go`, `combat.go`, `api.go`: `State.DamagePct`와 `SetDamagePct`, `damage()`에서 곱하고 최소 1 — 설정을 엔진 상태에 실어야 `Restore`한 예측·시험 복사본이 같은 피해를 내고 정렬·세이브가 어긋나지 않음. 지속 피해·회복은 곱하지 않음.
- `internal/session/session.go`: 요청 처리 끝에 설정값을 엔진에 동기화 — 불러온 세이브의 값이 아니라 현재 설정이 이기게.
- `internal/gui/windows.go`, `skin.go`: 설정 창을 `choiceRow`(이름 위·선택지 버튼 줄 아래, 고른 것은 눌린 채 금색)로 바꿈. 적 AI·전투 기록·대사 속도·재생 속도·UI 크기·데미지 배율 모두. 순환 버튼(`nextUIScale`)은 삭제 — 여러 값 중 지금 값을 한눈에 보고 바로 고르려고.
- `internal/storage/storage_test.go`, `session/session_test.go`, `core/damage_pct_test.go`: 설정 검증, 엔진 동기화, 배율 적용 테스트.

### 일람 탭을 간소화하고 병력일람 창을 추가
- `internal/gui/hud_units.go`: 일람 탭을 장수명·병력·병법치·명령 한 줄 목록으로 줄이고(보기 전환 제거), 정렬 순서를 `무정렬 → 내림 → 오름`으로 바꿈. 목록 상태를 `unitList`, 열 배치를 `unitTable`로 묶어 탭과 팝업이 같은 표 코드를 씀 — 우상단 패널(폭 320)에 6칸 두 줄은 너무 좁아서.
- `internal/gui/hud_roster.go`: 새 파일. `기타 › 병력일람` 오버레이(`roster`). 화면을 거의 채우는 창에 한 줄·큰 글씨(17)로 기본(병종·레벨·병력·병법치·명령)·전투력·열전·장비 네 보기를 보이고 같은 정렬을 씀. 행을 누르면 창을 닫고 그 장수로 이동.
- `internal/gui/hud_panel.go`, `windows.go`, `game.go`, `uidemo_hudpanel.go`, `hud_units_test.go`: 기타 탭에 `병력일람` 버튼(높이 180→220), 오버레이 크기·제목, 필드 `unitsList`/`rosterList`, 데모 프레임, 테스트 갱신.
- `docs/presentation-ui.md`: 일람 탭·기타 탭 설명을 새 동작에 맞춤.
- `internal/gui/hud_roster.go`: 필터·보기 버튼 폭을 창 폭에 맞춰 줄임 — UI 160%에서 `아군/적군/전체`와 `기본/전투력/열전/장비`가 겹쳤음.
- `internal/gui/layout_overlap_test.go`: 새 파일. 화면 5종 × UI 크기 5종 × 화면 13종(HUD 탭·메뉴·설정·작전 개요·병력일람 보기)을 그려 버튼끼리 겹치거나 화면을 벗어나면 실패 — 그리는 동안 `g.buttons`에 쌓이는 사각형만 읽으므로 네이티브 렌더러 없이 `go test`로 돎.
- `internal/gui/hud_panel.go`: 탭 순서를 미니맵·장수·일람·기록·기타로 바꾸고 `장수` 탭을 선택 없이도 고를 수 있게 함(선택 해제 뒤 돌아갈 기본 탭이 될 수 있음, 비면 안내 문구) — 장수를 기본 화면으로 두고 싶다는 요청.
- `internal/gui/events.go`: `deployment_finish` 이벤트를 기록에서 숨김 — 배치 종료마다 `deployment_finish  0`이 기본 형식으로 새어 나왔음.
- `internal/gui/hud_units.go`, `hud_roster.go`: 병력일람 창의 머리·값을 칸 가운데 정렬, 전투력의 `회복`을 `병법회복`으로 바꿈 — `회복`이 병력 회복으로 읽혔지만 실제로는 턴당 병법치 회복량(`Stats.Recovery`).

### 헌제 캐릭터 추가
- `assets/data/characters.json`: 헌제(`xiandi`)를 추가 — 경보병(전투 모습을 따로 만들 필요가 없어 일반 보병), 레벨 1, 능력치 28/14/72/33/40/78(통솔·무력은 낮고 지력·매력이 높은 황제), 장비 없음, `Look.Scene`은 `xiandi_noncombat`, 진영은 `han`. 초상은 아직 없어 병종 초상이 나온다. 사용자 요청.
- `assets/sprites/xiandi_noncombat.spr`, `internal/sprite/testdata/units/xiandi_noncombat.png`: 헌제의 장면용 비무장 도트를 빌드 — 면류관과 바닥에 끌리는 도포.
- `docs/todo/data.md`, `docs/data-character.md`: 헌제·손견이 `characters.json`에 있다고 적음. 하비 전투의 여포 백마·`DuelFirst`는 이미 `todo/data.md`에 적혀 있어 그대로 둠.

### 조조의 시작 장비를 의천검으로
- `assets/data/characters.json`: 조조의 `Equipment`를 철창에서 의천검(+가죽갑옷)으로 바꿈 — 사용자 결정. 조조가 `다재다능`이라 검을 장착할 수 있고, 검을 들었으니 검 든 도트(`caocao_sword`)로 보이며 적의 물리 공격 명중률이 15%p 낮다.

### 청공검(부채꼴 5칸)과 의천검(회피 15%p) 추가
- `assets/data/equipment.json`: 청공검(`qinggang_sword`, 검, 공격 +3)과 의천검(`yitian_sword`, 검, 공격 +4)을 추가 — 조운이 청공검을 빼앗아 드는 이야기와 조조의 보검을 장비로 만들려고. 무기 종류가 검이라 장착하면 조조·조운의 검 든 도트가 나온다.
- `internal/content/vocab.go`, `internal/core/combat.go`: 효과 키 `sweep_arc`(근접 일반 공격이 앞 칸을 중심으로 공격자를 둘러싼 5칸의 적도 비율만큼 침, `arcAhead`)와 `evade`(방어자의 회피, 물리 명중률에서 %p만큼 뺌)를 추가 — 사용자가 정한 장비 효과. 부채꼴은 화면 방향 8칸 고리(N NE E SE S SW W NW)에서 앞을 중심으로 좌우 둘씩이며 앞이 E면 N·NE·E·SE·S다. 사용자가 처음 적은 E 예시에서 N이 빠진 것은 실수라 정정함.
- `assets/data/traits.json`: 장비 전용(비용 0) 특성 `qinggang_edge`(청공: `sweep_arc` 0.5)와 `heaven_blade`(의천: `evade` 15)를 추가. 처음에 임시로 넣었던 찔러공격·사방격 효과는 이것으로 바꿈.
- `internal/core/traits_test.go`, `internal/testdata/mini/traits.json`: 부채꼴(NE·SW·E 앞에서 맞는 칸, 거리가 있으면 안 닿음)과 회피(명중률이 정확히 15%p 내려감) 시험을 추가.
- `docs/logic-traits.md`, `logic-combat.md`, `data-item.md`, `todo/data.md`: 장비 전용 특성, 물리 명중식, 청공·의천 효과 설명, 아이템 할 일(육도만 남음)을 갱신.
- 누가 언제 얻는지(`grant` 노드, 시작 장비)는 시나리오 데이터에서 정한다. 지금 조조·조운의 시작 장비는 철창 그대로.

### 장비한 무기에 따라 도트가 바뀜(조조·조운), 검 색을 어두운 회색으로
- `internal/content/content.go`, `validate.go`: `Look.Sprites`의 키를 `병종` 또는 `병종:무기 종류`로 넓히고 검증도 맞춤 — 청공검을 빼앗아 드는 조운처럼 무기를 바꿔 들면 모습이 바뀌게 하려고.
- `internal/core/types.go`, `engine.go`: `UnitView.Weapon`(장착 무기 종류) 추가 — 화면이 무기 종류를 알아야 해서.
- `internal/gui/look.go`, `view.go`, `deployment.go`, `duel.go`, `duel_gallery.go`, `editor.go`, `editor_ui.go`: `battleClassArt`와 `duelFighter`가 무기 종류를 받아 `병종:무기` → `병종` → `Look.Sprite` → 병종 스프라이트 순으로 고름. 정의만 있는 곳(일기토 보조·갤러리)은 정의의 무기 장비로 판정(`startingWeapon`).
- `assets/data/characters.json`: 조조·조운의 `Look.Sprite`를 창 든 `caocao`·`zhaoyun`으로 두고, 경기병·중기병·친위대가 검을 들면 `caocao_sword`·`zhaoyun_sword`가 나오게 함 — 사용자 결정(무기에 따라 다르게).
- `tools/doteditor/tools/mounted_kits/heroes.py`: 검 날을 흰색(철1)에서 어두운 회색(철3·철2 램프, 날 가장자리만 철1에 가까움)으로 바꾸고 `caocao_sword`·`zhaoyun_sword`를 다시 변환 — 사용자 요청("좋은 검이 너무 하얗다"). 날 색은 도트의 철 태그를 따르므로 조운은 은빛이라 조조보다 밝은 회색이다.
- `assets/sprites/{caocao,zhaoyun}.spr`와 PNG: 창 든 도트를 빌드, `caocao_sword`·`zhaoyun_sword`는 다시 빌드.
- `internal/gui/look_test.go`: 무기에 따른 선택(창·검·없음·다른 무기) 시험을 추가.
- `docs/presentation-scene.md`, `data-character.md`, `todo/data.md`: 무기별 스프라이트 규칙, 조조·조운 열전, 청공검 아이템 할 일을 갱신.

### 검 든 조운(zhaoyun_sword)
- `tools/doteditor/tools/mounted_kits/heroes.py`: 검 든 조운 유닛 추가. 조조의 검 설정(관우의 `언월도 횡베기` 휘두르기에 짧은 곧은 검)을 `swordsman`으로 뽑아 두 유닛이 같이 쓰고, 은빛 갑옷 기병은 `silver_rider`로 뽑아 창 든 조운과 나눔 — 사용자 요청(조운도 조조처럼 검). 같은 코드를 쓰므로 조조의 검은 그대로.
- `tools/doteditor/units/zhaoyun_sword.yaml`, `assets/sprites/zhaoyun_sword.spr`, `internal/sprite/testdata/units/zhaoyun_sword.png`: 새 파일(기반 중기병, 태그 색은 `zhaoyun`과 같음). 조운의 `Look.Sprite`는 아직 창 든 `zhaoyun`이고, 검 든 도트를 쓸지는 사용자 결정을 기다림.

### 일기토 우선 AI 설정, 여포의 백마는 하비에서, 나머지 장수 도트 연결
- `internal/content/content.go`, `internal/core/types.go`, `engine.go`, `api.go`: 스폰 설정 `DuelFirst`를 `Guard`와 같은 경로(스폰 → 유닛 → 저장 검증)로 추가하고 AI 정책 버전을 `greedy-8`로 올림 — 백마로 활을 쏘는 여포가 일기토 상대를 멀리서 죽여 일기토가 사라지는 문제를, 호로관만 특성을 덮어쓰는 대신 AI 설정으로 풀려고(옛 저장·리플레이는 버전 검사로 거부됨).
- `internal/core/formation.go`: `pendingDuel`을 `duelFor`에서 떼어 내고 `DuelPending(a, b)`를 공개 — 위치와 상관없이 치르지 않은 일기토 상대인지 AI가 물을 수 있게.
- `internal/ai/ai.go`: `DuelFirst` 유닛은 일기토 상대와 맞닿는 이동 칸을 1500점으로 먼저 고르고, 상대를 맞닿기 전의 공격(원거리 포함)은 건너뜀. 일기토가 꺼져 있으면(`duels` 거짓) 무시.
- `internal/ai/coalition_test.go`: 호로관 테스트를 `coalitionDuels`로 나누고, 여포에게 백마를 줘도 일기토 두 건이 일어나는지 보는 시험을 추가 — `DuelFirst`를 끄면 무안국이 먼저 쓰러져 실패함을 확인.
- `assets/data/maps/B03.json`: 호로관의 여포와 연합 장수(목순·무안국)에 `DuelFirst`를 켬. 앞서 넣은 여포 특성 덮어쓰기(`Traits: ["valor"]`)는 뺌.
- `assets/data/characters.json`: 여포의 기본 특성에서 `white_horse`를 뺌 — 사용자가 마지막 전투(하비) 즈음에 얻게 하려고 함. 하비 스테이지가 아직 없어 `docs/todo/data.md`에 "하비 스폰에 `Traits`와 `DuelFirst`" 할 일로 적음.
- `assets/data/characters.json`, `assets/sprites/{yuanshao,zhaoyun,yuanshu,sunjian}.spr`, `internal/sprite/testdata/units/*.png`: 원소·조운·원술은 `Look.Sprite`를 새 도트로 연결하고(원소의 `themeA` 노랑과 조운의 말 색 `Look.Palette`는 도트에 이미 있어 지움), 손견은 열전 수치로 새 캐릭터를 추가(경기병·오 진영, 초상은 아직 없어 병종 초상) — 사용자 요청.
- `internal/gui/scenario_test.go`: 캐릭터 스프라이트 검사가 `Look.Sprites`의 값도 확인하도록 넓힘 — 병종별 스프라이트 ID가 틀려도 잡히게.
- `docs/data-scenario-node.md`, `logic-battle-event.md`, `system-save.md`, `todo/data.md`, `data-character.md`: `DuelFirst`, 저장 AI 버전, 하비의 여포, 열전을 갱신.

### 여포의 백마와 활 든 도트, 병종별 스프라이트, 근접 판정을 8칸으로
- `internal/content/content.go`, `validate.go`: `Look.Sprites`(병종 ID → 스프라이트 ID)와 `Class.Shoot`(`mounted_range`로 쏠 때 취하는 병종) 추가, 검증은 없는 병종과 원거리가 아닌 `Shoot`를 막음 — 한 인물이 병종마다 다른 모습을 갖게 하고(병종을 바꾸면 보이는 모습이 바뀜), 근접 병종이 쏠 때의 모습을 데이터로 정하려고.
- `internal/core/combat.go`, `rules.go`, `types.go`, `engine.go`: 근접·원거리 판정을 `|dx|<=1 && |dy|<=1`(`adjacent`)로 바꾸고, `UnitView.Shoot`(`shootClass`)을 추가 — 사선으로 붙은 적을 칠 때 창을 휘두르는데 규칙은 원거리가 되는 어긋남을 없애려고(사거리는 그대로 `|dx|+|dy|`).
- `internal/gui/look.go`, `player.go`, `view.go`: 전투·장면 스프라이트가 `Look.Sprites[병종]`을 먼저 보고, 기본 공격이 8칸 밖이면 공격 동안 `shoot` 모습으로 바꿔 화살을 쏨(`shootArt`, `shootsFromRange`) — 여포가 평소엔 화극을 들고 거리가 벌어지면 활을 쏘게 하려고.
- `assets/data/classes.json`(경기병·중기병·친위대 `Shoot: horse_archer`), `traits.json`(`white_horse`의 `mounted_range` 2→3, 설명 갱신), `characters.json`(여포 `Traits`에 `white_horse`, `Look.Sprite`=`lubu`, `Look.Sprites`=경기병 `lubu`·궁기병 `lubu_bow`, 도트에 구워 넣은 `Look.Palette` 제거) — 백마의 최대 사거리를 궁기병의 사거리(3)로 맞추고 여포에게 줌.
- `assets/data/maps/B03.json`: 호로관의 여포 스폰에 `Traits: ["valor"]`를 덮어씀 — 백마를 주자 여포가 3칸 밖에서 무안국을 쏴서 일기토(`hulao-wuanguo`)가 일어나지 않아 호로관 AI 통합 테스트가 깨졌고, 연출된 일기토 흐름을 지키려고.
- `tools/doteditor/tools/mounted_kits/heroes.py`, `units/lubu_bow.yaml`, `lubu.yaml`: 활 든 여포(`lubu_bow`, 궁기병 키트의 활·화살통·사격 포즈에 여포의 중갑·마갑·꿩깃 머리)를 추가하고 `lubu`를 전 동작으로 확정, `assets/sprites/lubu.spr`·`lubu_bow.spr`와 스프라이트 비교용 PNG를 빌드 — 여포의 두 모습.
- `internal/core/traits_test.go`, `internal/gui/look_test.go`, `internal/testdata/mini/classes.json`: 시험 추가 — 8칸 판정과 `Shoot`, 병종별 스프라이트와 활 모습 전환 조건.
- `docs/logic-combat.md`, `logic-traits.md`, `presentation-scene.md`, `data-character.md`: 근접 판정, 백마, 병종별 스프라이트와 활 모습 전환, 여포 열전을 현재형으로 갱신.

### 조조·조운에게 다재다능(검·창 겸용), 조조는 검 든 도트로
- `internal/content/vocab.go`: 효과 키 `wield:<무기 종류>`(`FxWield`) 추가 — 병종 무기와 다른 무기를 장착하는 규칙을 데이터(특성)로 주려고. 접두 키라 `validate.go`의 키 검사가 그대로 통과한다.
- `internal/content/spawn.go`: `Data.Carries(class, traits, equipment)`와 `Data.SpawnTraits(spawn)` 추가, 스폰 장비 검증이 `Carries`를 씀 — 장비 호환 판정이 엔진·저장·스폰·편집기 여러 곳에 복사돼 있어서 한 함수로 모음.
- `internal/content/validate.go`, `internal/core/engine.go`, `internal/core/api.go`, `internal/gui/editor.go`, `internal/gui/editor_ui.go`: 각자의 `Weapon`/`Armor` 비교를 `Data.Carries`로 교체(저장 검증은 장수 정의·학습·덮어쓴 특성으로 판정) — 특성으로 무기를 얻은 장수가 장착·저장·편집기 목록에서 막히지 않게.
- `assets/data/traits.json`: `versatile`(다재다능, 비용 0: `wield:spear`, `wield:sword`) 추가. `assets/data/characters.json`: 조조 `Traits`에 `versatile`, `Look.Sprite`를 `caocao_sword`로, 조운 `Traits`에 `versatile` — 사용자 결정(조조는 검 든 도트를 쓰고 조조·조운이 검과 창을 모두 든다). 조운의 `Look.Sprite`는 아직 그대로(새 도트는 `.spr` 빌드 전).
- `assets/sprites/caocao_sword.spr`, `internal/sprite/testdata/units/caocao_sword.png`: 새 파일. `build.py`로 `.spr`만 빌드(`make apply` 전체는 돌리지 않음)하고, 스프라이트 테스트가 시트마다 비교용 PNG를 요구해 이 유닛만 `golden.py`와 같은 방식으로 PNG를 만듦.
- `internal/testdata/mini/traits.json`, `internal/core/core_test.go`: 시험용 특성 `lancer`(`wield:lance`)와 `TestEquipmentRules` 확장 — 특성으로 다른 무기는 장착되고 그 밖의 종류는 여전히 거부됨을 확인.
- `docs/logic-traits.md`, `docs/data-item.md`, `docs/data-character.md`: 다재다능 규칙과 장착 규칙, 조조·조운 열전을 현재형으로 갱신.

### 장수 7명의 전용 도트를 3D 변환(class-sprite-3d)으로 시작
- `tools/doteditor/tools/mounted_kits/heroes.py`: 새 파일. 조조(친위대 + 관모·검은 수염), 여포(중기병 + 방천화극 + 꿩깃 금관), 원소(친위대 + 금투구, 장식 높이 절반), 조운(은빛 갑옷 기병 + 붉은 깃), 손견(두건 쓴 경기병), 헌제(바닥에 끌리는 도포의 서생 + 면류관), 원술(가는 몸 + 금 문양 + 원소에서 옮긴 긴 장식)을 기존 키트의 머리·갑옷·몸 변형으로 등록 — 병종 도트 위에 팔레트만 바꾸면 한 병종의 장수들이 구별되지 않아서. S 방향 얼굴은 양쪽 1px씩 좁혀 경기병 폭에 맞춤. 금투구 하이라이트 키 `n`은 말 가죽 키와 겹쳐 `m`으로 합침.
- `tools/doteditor/units/{caocao,yuanshao,lubu,zhaoyun,sunjian,yuanshu}.yaml`: 새 파일. 대기(idle) 8방향 × 4프레임만 3D 변환이고 나머지 동작은 기반 병종(친위대·중기병·경기병·경보병)의 프레임 그대로 — 사용자가 먼저 대기 모션만 요청했기 때문.
- `tools/doteditor/units/xiandi_noncombat.yaml`: 새 파일. 헌제는 비무장(NW·SW, 대기 1 + 걷기 2 + 동작 1)만 — 장면용 인물이라 전투 모션이 필요 없다는 결정.
- 태그 색은 `grid.py colors`로 장수별로 지정: 여포 적토마(붉은 말), 조운 백마·은빛 철 색·붉은 깃(themeC), 조조·손견·헌제 검은 머리카락(수염이 가장 밝은 hair1), 원술·헌제 금 장식(themeC).
- `tools/doteditor/units/lubu.yaml`: 말 피부·갈기 태그 색을 이전 `Look.Palette` 값(`#e06050/#b03020/#741a10`, `#901818/#601010/#300808`)으로 되돌림 — 미리보기용 어두운 적토마 색보다 기존 색이 더 선명해서 사용자가 기존 색을 선택.
- `tools/doteditor/units/lubu.yaml`: 철(`#6a6a78/#3a3a46/#1a1a22`)과 themeA(`#d04848/#9a2424/#5a1010`)도 이전 `Look.Palette` 값으로 맞춤 — 기존 여포의 어두운 철과 붉은 가죽 톤을 유지하려고.
- 여포 진영색은 검정으로 바꾸지 않고 기존 `dong`(동탁과 같은 색)을 유지 — 검정은 3D 미리보기에서만 쓴 임시 색이었고, `game.json`의 `dong`을 바꾸면 동탁까지 바뀌기 때문. 변경한 파일 없음.
- `tools/doteditor/units/{caocao,yuanshao,lubu,zhaoyun,sunjian,yuanshu}.yaml`: 걷기·공격·피격·탈진·막기까지 3D 변환(+`--denoise`)해 8방향 전 동작을 채움 — 대기만 바꾸면 움직일 때 기반 병종으로 보이기 때문. 원술 막기 행에서 `Bl.foot`의 `style` 인자를 빠뜨려 실패해 `heroes.py`에서 `Bl.SELECTED`를 넘기도록 고침.
- `assets/data/game.json`: 진영 `han`(한 황실, `#ffd85a/#e0a81e/#9a6a10`)을 추가 — 헌제의 옷(진영색 도포)을 황색으로 보이게 하려는데, 진영색 태그는 도트에서 장수별로 못 바꾸고 `yuan`(원소·원술의 레몬 노랑)과 구분되는 황금색이 필요해서. 헌제 캐릭터를 만들 때 `Look.Faction: han`으로 쓴다.
- `tools/doteditor/tools/mounted_kits/heroes.py`: `caocao_sword` 유닛 추가(검 든 조조, 대기·걷기·공격·피격·탈진·막기 8방향). 관우의 기마 코드를 재사용해 `units.glaive_at` 자리에 곧은 검(손잡이·금 날밑·길이 1.35 날)을 그리고, `언월도 횡베기` 휘두르기와 궤적을 그대로 따르되 무기 도달 거리를 언월도의 약 2/3(`MOUNT_REACH['glaive']` = (.45, 1.5))로 줄임 — 창대 달린 언월도보다 짧되 적에게 닿지 않아 보이지 않게.
- `tools/doteditor/units/caocao_sword.yaml`: 새 파일(기반 친위대, 머리카락 태그 색은 `caocao`와 같음). 창 든 `caocao`는 그대로 두고 둘 중 게임에서 쓸 것을 나중에 고른다.

- 게임 반영(`make apply`, `Look.Sprite` 연결, 여포 진영색 검정)은 하지 않음 — 스킬의 정지선이며 `dong` 진영색 변경은 동탁에도 영향을 주므로 사용자 결정을 기다린다.

### 소비 아이템을 영걸전 방식으로 바꿈
- 병력 회복은 콩·보리·쌀(소·중·대), 병법치 회복은 술·특급주·빼갈(30·60·120). 군량은 화폐로만 쓴다.
- 이유: 화폐 군량과 소비 아이템 "소군량·중군량"의 이름이 겹쳤다. 영걸전의 회복 아이템 이름(콩·보리·쌀, 술 계열)을 따랐다.
- 영걸전의 술 계열은 사기 회복(PC판)이지만 여기서는 병법치 회복으로 쓴다. ver5에 병법치가 있고 소병법단이 이미 병법치 회복이었기 때문이다. 회복량은 기존 소병법단 15가 낮다고 보아 30·60·120으로 올렸다.
- ID는 `bean`, `barley`, `rice`, `liquor`, `fine_liquor`, `baijiu`. 쌀 2200은 임시 값이다. 상약·서 계열은 나중에 정한다.
- 영향: `data-item.md`, `todo/data.md`

## 2026-10-17

### 변경 기록 규칙 추가
- `AGENTS.md`: 변경할 때마다 `history.md`에 `파일이름: 수정내역 — 의도`를 적는다는 규칙을 추가 — 무엇을 왜 바꿨는지 한곳에서 추적하려고.
- `docs/history.md`: 머리말의 "커밋에 남는 것은 적지 않는다"를 새 규칙에 맞게 고침 — 규칙이 서로 어긋나지 않게.

### 비무장 스프라이트와 장수 도트 범위 확정
- `docs/todo/graphics.md`: "비무장(장면용)"을 신규 제작에서 기존 병종 도트 + 옷색·진영색 재사용으로 바꿈(서복·선비·헌제는 서생, 병사는 경보병, 피난민·촌민·노인은 서생/경보병, 전령은 경보병/경기병) — 장면 배우가 `cast`·`Look.Scene`·병종 스프라이트 순으로 스프라이트를 찾으므로 새로 그릴 필요가 없다.
- `docs/todo/graphics.md`: 전용 도트 장수를 조조·여포·조운·손견·원소로 확정, 동탁·공손찬은 보류, 나머지는 병종 도트 + 팔레트 — 시나리오 등장 비중이 큰 인물만 그려 작업량을 줄이려고. `_noncombat` 시트는 장면에서 어색할 때만 추가.

### 전용 도트 장수에 공손찬·동탁 추가
- `docs/todo/graphics.md`: 전용 도트 장수를 조조·여포·조운·손견·원소·공손찬·동탁(배불뚝이)로 확정, 보류 표기 삭제 — 공손찬은 언급 49회로 비중이 크고, 동탁은 배불뚝이 체형으로 병종 도트와 달라 전용이 필요하다.

### 전용 도트 장수를 12명으로 확장
- `docs/todo/graphics.md`: 전용 도트 장수에 고순·원술·헌제·허저·문추를 추가(조조·여포·원소·조운·공손찬·손견·동탁 포함 12명), 비무장 목록에서 헌제를 뺌 — 언급 횟수가 많거나 체형·역할이 병종 도트와 달라 팔레트만으로는 부족한 인물이라서.

### 문서 구조를 `<분류>-<기능>.md`로 바꿈
- 분류: logic(어떻게 돌아가는가) / data(그 위에 어떤 데이터를 태우는가) / presentation / tools / system.
- 이유: 한 사실이 여러 문서에 되풀이되어 어긋났다(경험치·부관·일기토가 `battle.md`와 `design.md`에 중복 등). 한 사실은 한 문서에만 두고 나머지는 링크한다.
- 본문은 현재 코드·데이터가 하는 일만 현재형으로 쓴다. 미구현 설계는 `todo/`, 작업 중 plan은 `temp/`(git ignore). 구현이 끝나면 분야 문서로 옮기고 todo는 지운다.
- 정리 전 문서는 `docs_old/`에 보존한다(`design.md` 원본, 후반 시나리오 계획 `scenario.md`, `script-c1.md`, 옛 `scenario-system.md`, 특성 문서 3종, `ui-design.md`, `plans/`).

### 시나리오 v1(1~20)을 ver5의 기준 시나리오로 채택
- 원본(`scenario_v1.txt`)은 현재 게임 시스템 이전에 쓴 것이라, 큰 줄기에 맞으면 수정을 허용한다. 문서 이름은 `conceptual_scenario.md`(뼈대 이야기).
- 기존 B01~B03은 폐기하고 새로 만든다. 도원결의로 시작하던 흐름을 영천(노식)으로 바꾼다.
- 범위는 1~20 전체. "이벤트 스테이지"는 별도 시스템이 아니라 전투 없이 장면만 나오는 스테이지(2 낙양, 6 산조, 12 서주 계승, 16 허도)다.

### 군량을 화폐로 삼고 출전을 필수/정원/증원 3단계로 함
- 금 보상은 군량으로 바꾼다. 출전 비용, 상점 매매, 보상이 한 화폐로 정리된다.
- 필수(반드시 출전), 정원(무료로 채우는 인원), 증원(정원을 넘어 최대까지, 군량을 내고 출전). 어려우면 군량을 들여 병력을 늘리고, 아낄 수 있으면 아낀다. 시나리오의 "4기부터 병량 소모"는 이 증원 비용이 대신한다.
- 출전 전 회의장(조조전식)에서 대화와 군수물자 매매를 한다.
- 영향: `todo/engine.md`, `todo/data.md`

### 쓰러뜨릴 수 없는 적(`Unyielding`)을 두지 않음
- 여포는 그냥 강하게 만든다. 일기토 외의 이유로 퇴각해도 그대로 둔다. HP 임계 회복(`hp`+`heal`)도 쓰지 않는다.
- 영향: `todo/engine.md`

### 일기토 디버프를 없애고 이벤트로 처리함
- `AttackDown`/`DefenseDown` 필드와 `attack-down`/`defense-down` 상태를 지웠다. 디버프는 스킬 디버프 하나뿐이다. 일기토 승리 뒤의 효과는 `duel:ID` 조건 이벤트의 `buff` 동작으로 건다(이벤트 시스템 구현 전까지 옛 B01의 두 효과는 비어 있다).
- 영향: `logic-duel.md`, `data-scenario-node.md`, `todo/engine.md`

### 일기토는 인접하는 순간 자동 발생
- 공격이 일기토로 바뀌던 방식을 버린다. 지정한 두 장수가 인접한 상태가 되면(이동 뒤 대기·공격·소환·합류 어느 경우든) `settle()`의 첫 단계에서 벌어진다. 결과는 지금처럼 데이터로 고정이다.
- 영향: `todo/engine.md` 2.5

### 이벤트 트리거는 상태 조건 하나로 통일함
- 엣지 트리거(`enter`·`stay`·`adjacent`·`hp`·`defeated`)를 없애고 상태 조건(`at`·`adjacent`·`hp`·`defeated`…)으로 줄인다. 검사 시점 필드는 두지 않고, 시점이 필요하면 `turnstart:진영` 조건을 쓴다. 방화병의 "1턴 생존"은 `turnstart:enemy`(적 차례 시작, 아군이 한 번 행동한 뒤)에 `at`을 검사하는 것으로 한다.
- 영향: `todo/engine.md` 2.2

### 불은 타일 두 종류로 표현함
- 불길(진입 불가)과 불붙은 땅(배율 0.8, 차례를 맞으면 최대 병력의 20% 손실). 지나가기만 하면 피해가 없다. 불이 붙는 것은 `terrain` 동작이 타일을 바꾸는 것으로만 일어난다.
- 영향: `todo/engine.md` 2.6

### 스테이지는 전투, 스토리는 장면·대사
- 스테이지는 전투이고 스토리는 장면·대사 노드의 흐름이다. 전투 앞뒤의 장면(1 영천의 노식 대사 등)도 스토리이고, 2 낙양, 6 산조, 12 서주 계승, 16 허도, 24 삼고초려는 스토리만 있는 번호다("전투 없는 장"이라는 별도 범주는 없다). 전투 중 이벤트와 구별한다.
- 영향: `conceptual_scenario.md`, `todo/engine.md`, `todo/data.md`

### 호로관의 연합 장수는 목순으로 통일
- 방열과 목순이 비슷하고, ver5에 이미 목순·무안국과 `hulao-mushun` 일기토가 있다.

### 병종 도트는 새로 그리지 않음
- 백마의종은 기병+흰색 진영색, 쇠뇌 노병대는 기존 노병, 함진영은 색을 바꾼 창병으로 쓴다. 장면 배경 맵은 막사류·성내류·궁궐류로 합쳐 쓴다.
- 영향: `todo/graphics.md`

### `design.md`를 방향과 원칙만 남기고 줄임
- 옛 `design.md`(ver2/ver4, 5437줄)는 `docs_old/`에 보존한다. 경험치·부관·일기토 규칙은 `logic-*`가 맡는다.
- 옛 설계서의 다음 서술은 현재 코드·데이터와 달라 버렸다: 레벨별 필요 경험치 곡선(실제는 모든 레벨 10,000 고정), "피격·방어 경험치 없음"(실제는 `ExpDefenseShare` 0.5), 부관 임명 특성을 병종이 준다는 서술(실제는 학습 특성).
- 특성 문서 3종은 `logic-traits.md` 하나로 합쳤다. 병종 `Grants` 폐지, 승급 레벨 15·30(옛 문서는 20·40) 등 데이터를 따랐다.

## 2026-10 (옛 `battle.md` 개정 이력에서 옮김)

현재 값은 `logic-combat.md`, `logic-growth.md`와 `assets/data/`가 말한다. 아래는 바꾼 이유만 남긴다.

- **물리 피해식**을 `max(1, 공격−방어+(레벨+10)×20)`으로 바꿨다(`PhysicalLevelScale` 20). 공방비 보정(0.8~1.2배)과 `DamageCurve` 규칙값은 없앴다. 이유: 같은 수치끼리면 레벨이 높은 쪽이 강하도록.
- **책략 피해식**을 `max(1, 정신차+(레벨+10)×10)`으로 바꿨다(`MagicLevelScale` 10). 이유: 물리와 같은 레벨 기반 구조로 통일.
- **최대 MP와 MP 회복**을 `Rules`의 곡선(`ManaMaxFactor`, `ManaRecoveryFactor`)으로 바꿨다. `MPCoeff`·`RecoveryCoeff`는 없앴다. 이유: 능력치 곡선을 다른 전투 수치와 맞추려고.
- **상위 병종 HP 보너스**를 직접 올리고 별도 승급 배율은 폐기했다. 이유: 매력 80 기준으로 2단계 약 +10%, 3단계 약 +20%를 맞추려고.
- **초열·업화 재조정**: 책략 피해식 개정에 맞춰 MP와 계수를 조정했다. 업화 MP와 물리 병법 MP, 저장 MP 정책은 유지했다.
- **`troop_scholar` 지력 30→60, 조조의 병종 경로를 경기병→중기병→친위대로, 사마의 운을 100으로** 바꿨다.
- **문무겸비**(`civil_martial`/`blend_bonus`)를 신설했다. 부여 대상은 조조·강유·등애뿐이고 학습 비용은 정하지 않았다(부여만 가능). 이유: 문무 양쪽 병종 보너스를 평균으로 올려 조조 같은 총대장형을 표현하려고.
- **규칙 버전을 올려 옛 저장을 불러오지 못한다.** 추가 행동(`free_skill`·`free_item`)과 국사무쌍·부호를 없앴다. 병종 `Grants`를 없애고 책략 권한을 학습 특성으로 옮겼다. 이유: 규칙을 단순화하고 병종과 특성의 역할을 분리하려고.
- **부관 보정률에 상한이 없다**는 점을 문서에 못박았다. 이유: 보정률이 1을 넘으면 부관이 앞선 능력치가 부관 수치를 넘을 수 있어서.
- **밸런스 점검 항목**(동급 전투의 격퇴까지 타격 수, 병종 간 대결, 문관의 지속 병법 횟수, 부관 유무별 성장 차)은 `design.md`의 밸런스 축에 있다. 수치를 바꿀 때는 같은 시드·정책·편성으로 전후를 비교하고, 코어를 바꾼 뒤에는 `go test ./... && go vet ./...`를 돌린다.

## 2026-10-18 모바일 조작·일기토 컷신 정리
- `internal/gui/unit_bar.go`: 흰 trail이 남은 상태에서 회복하면 `trailRate`가 음수가 되어 trail이 끝없이 늘어나던 버그를 절댓값 속도와 `hold=0`으로 고침 — 간옹 HP바 하얀 막대가 무한히 길어짐. 회귀 테스트 `unit_bar_test.go` 추가.
- `internal/gui/hud.go`: 행동 메뉴(menu/sub) 단계에서는 지형 `brief`를 그리지 않음 — 메뉴 4개 항목을 가림.
- `internal/gui/command.go`: 터치 입력에서 이동 목적지·공격/병법 대상을 처음 누르면 노란 하이라이트로만 표시하고(`order.armed`, `arm`, `marks`) 같은 칸을 다시 눌러야 명령 — 롤오버가 없어 지형 정보를 못 보이고 오터치가 잦아서.
- `internal/gui/duel_cutin.go`: 컷인 초상을 확대(1.35배, 크게 오프셋)하지 않고 패널 폭에 맞춤, 이름 글씨 크기를 밴드 높이에 비례해 줄임 — 얼굴이 너무 커지고 모바일에서 이름이 밴드를 넘침.
- `internal/gui/duel_decor.go`, `battle_speech.go`: 낮은 화면(`smallScreen`)에서 하단 장수 카드를 줄이고 말풍선을 키움 — 모바일에서 카드는 크고 대사는 작음.
- `internal/gui/duel_cutin.go`: 컷신 이름과 "아군/적군 장수" 표기를 각 초상 패널의 보이는 영역 중앙(x 25%·76%)에 가운데 정렬 — 이름이 화면 가운데에 몰려 있었음.
- `internal/duelview/view.go`, `internal/gui/duel.go`: 일기토 말풍선에 `BubbleScale` 추가, 낮은 화면에서 1.6배 — 모바일에서 대사가 작음. `DrawText`가 좌표에도 배율을 곱하므로 x/k, y/k로 넘겨 위치를 유지.
- `internal/duelview/bubble.go`, `view.go`, `internal/gui/battle_speech.go`: 말풍선 글자를 화면 해상도로 다시 그리는 `DrawSharp` 추가, 일기토는 캔버스를 확대한 뒤 그 위에 그림(`drawBubbles`) — 1x로 그린 글자를 확대해서 모바일에서 뭉개져 보였음.
- `internal/duelview/decor.go`: 일기토 진영의 깃발을 3개에서 6개(군기 4·지휘 깃발 2)로 늘리고, 기존 `banner`/`command_flag` 그림을 열 단위로 물결치게 비튼 4프레임 애니메이션(`wave`, 170ms)을 런타임에 만들어 씀 — 새 그림 없이 펄럭임을 내려고. 깃발마다 위상이 달라 같이 움직이지 않음.
- `internal/gui/duel.go`: 낮은 화면의 일기토 말풍선 배율 1.6→2 — 대사가 아직 작다는 의견.
- `internal/gui/duel_gallery.go`: 메뉴의 일기토 모드 뷰어에도 `Decor: g.duelDecor()`를 넘김 — 깃발·바위·풀이 없는 빈 경기장이었고, 깃발 펄럭임이 전투 중 일기토에만 보였음.
- `tools/doteditor/units/{caocao,sunjian,yuanshao,zhaoyun,dongzhuo,infantry}_noncombat.yaml`, `assets/sprites/*_noncombat.spr`, `internal/sprite/testdata/units/*_noncombat.png`: 조조·손견·원소·조운·동탁의 장면용 비무장 도트와 일반 보병 시트를 새로 빌드 — 장면에서 기병 장수만 말을 타고 나와 어색했음. 에이전트가 손으로 그린 초안은 원본 스프라이트와 달라 버리고, `tools/unit3d`의 평복 3D 모델을 도트로 변환하는 방식으로 만들었다.
- `tools/doteditor/tools/civ3d.py`, `model3d.py`, `model3d.html`: 3D 평복 모델에서 `<id>_noncombat`을 만드는 도구와 3D 모델 뷰어(머리는 방향별 2D 도트를 붙임).
- `tools/unit3d/civilian.py`: 평복 걷기에서 팔이 무기 든 병사 자세로 파닥거리던 것을 앞발과 같은 쪽 팔이 뒤로 가는 팔 흔들기(`walk_arms`)로 바꿈.
- `assets/data/characters.json`: 조조·손견·원소·조운·동탁의 `Look.Scene`을 `<id>_noncombat`으로 연결.
- `assets/data/classes.json`, `internal/content/content.go`, `internal/gui/look.go`: 병종에 `Scene` 필드를 추가하고 기마 병종(경기병·중기병·궁기병·노기병·친위대·전차)에 `infantry_noncombat`을 지정, `sceneArt`가 캐릭터 `Look.Scene` 다음에 병종 `Scene`을 쓰게 함 — 장면용 시트가 없는 공손찬·화웅 같은 기병 장수가 걸어서 서도록.
- `assets/data/characters_story.json`: 번궁을 경기병에서 무도가(`brawler`)로 바꾸고 장비를 평복으로, 말 팔레트를 뺌 — 사용자 요청.
- `tools/doteditor/units/bandit.yaml`, `assets/sprites/bandit.spr`, `internal/sprite/testdata/units/bandit.png`: 적병 시트를 3D 변환으로 다시 만듦 — 기존 시트는 경보병 기본형에서 방패만 지워서 팔이 방패·칼 든 자세 그대로(팔꿈치가 바깥으로 꺾인 L자, 걷기에서 팔이 안 움직임)이고 칼 궤적이 칼과 어긋났음. 머리는 기존 손그림 머리를 유지한다.
- `tools/doteditor/tools/grid3d.py`: `--kit bandit` 추가(맨팔 삼베옷, 허리띠, 칼, 방패 없음) — 방패 없는 병종은 양팔을 몸 옆에 내리고 칼 든 손을 허리에 두는 자세(`relaxed_pose`)를 쓰고, 걷기에서 빈 팔이 다리와 반대로 흔들린다. 머리 상자를 기존 시트에서 복사할 때 상자 안의 옛 칼 픽셀과 칼에만 붙은 외곽선을 빼고(칼이 두 자루로 보이고 목에서 잘리던 원인), 머리 앞에 있는 3D 칼 픽셀은 머리 위에 다시 그림(`front_weapon`), 공격 궤적은 기존 시트에서 붙이지 않고 3D 칼 경로로 생성(`TRAILS`), 정면(S)·후면(N) 내려베기는 칼이 점이 되므로 몸 앞을 가로지르는 베기(`overhead_s`)와 칼 납작한 면을 카메라 쪽으로 돌리는 처리(`face_camera`)를 씀, 궤적 폭을 1.3→1.1로 줄여 칸 밖으로 잘리던 것을 없앰.

## 2026-10-21 전투맵 배경 장식과 숲 변형
- `internal/gui/field_scenery.go`(신규): 장식 정의(`scenery.json`) 로더, 맵 ID·좌표 해시와 값 잡음으로 소타일마다 풀포기·꽃·자갈·얼룩(황무지·성내·숲 바닥은 각자의 세트)을 정해 한 장에 굽는 `makeScenery`, 숲 칸마다 소나무 4~8그루를 변형·위치·위상을 달리해 놓는 `nativeForest`(그루마다 깊이 정렬, 프레임 4장 흔들림, 그림자는 장식 층에 같이 구움), 보이는 부분만 그리는 `drawBaked` — 땅 타일은 그대로 두고 그 위 장식만 늘려 이음새가 드러나지 않게 하고, 같은 소나무 묶음이 격자로 반복되던 숲을 없애려고. 장식 위치는 저장하지 않고 계산한다.
- `internal/gui/field.go`: `Field`에 `decor`·`treeShadow`·`clockMS` 추가, `NewField`가 `makeScenery`/`finishScenery`를 부르고 `Draw`가 땅·바닥 다음에 장식 층을 그림 — 성내 바닥이 장식을 덮지 않게 바닥 뒤에 그림.
- `internal/gui/field_native.go`: `nativeObjects`가 장식 자료가 있으면 `nativeForest`를 쓰고 없으면 예전 `forest_N` 묶음 그대로 — 자료가 없어도 게임이 도는 안전장치.
- `internal/gui/assets.go`: `Assets.Scenery`와 `loadScenery` 호출 추가(`graphics/map/scenery.json`이 없으면 nil).
- `internal/gui/editor.go`: `dispose`가 `decor`·`treeShadow`도 해제.
- `internal/gui/uidemo_scenery.go`(신규): `scenery` 데모 — 환경변수 `SCENERY_TOUR`의 칸 좌표·배율 목록대로 카메라를 30프레임마다 옮김 — 전후 그림을 같은 카메라로 뽑으려고.
- `assets/graphics/map/scenery.png`, `scenery.json`(신규): `assets_candidate/tools/gen_scenery.py --install`이 만든 장식·소나무 10종×4프레임·그림자 도장과 놓는 밀도.
- `assets_candidate/tools/gen_scenery.py`(신규): 장식(외곽선 없음, 땅과 가까운 톤, 반투명)과 소나무(기존 숲의 외곽선·팔레트, 원뿔 더미를 왼쪽 빛으로 래스터화, 흔들림 4프레임)를 만듦.
- `tools/mapshots/shots.py`, `compare.py`(신규): 맵 지형에서 촬영 지점을 골라 창 없이 `cmd/_uidemo-vm`으로 PNG·GIF를 뽑고 전후 비교 HTML을 만듦 — 눈으로 확인하는 반복을 프로그램으로 하려고.
- `internal/gui/field_scenery.go`: 물(`sceneWater`: 물가 거품 줄기·갈대, 물 안쪽 연잎, 깊이 얼룩, 반짝임·잔물결 반복 효과 `waterFX`/`drawWaterFX`), 절벽 윗면(`cliffTop`: 윗면 높이 `cliff_rise`만큼 올려 구워 절벽 블록과 같은 깊이 순서로 `drawCliffTop`), 구조물 생기(`siteLife`/`drawSite`: 주둔지 깃발 천을 지운 그림 위에 펄럭임 4프레임, 마을 일부 칸 지붕의 연기, 성 망루 깃발; 위상은 나무와 같은 바람) 추가 — 물과 절벽 윗면이 평평한 단색으로 남아 있었고 구조물은 정지해 있었음.
- `internal/gui/field_native.go`: 절벽 블록 그리기에 윗면 장식 추가, 구조물이 `siteLife`가 있으면 `drawSite`로 그림.
- `internal/gui/assets.go`: `Assets.CliffRise`(index.json `cliff_rise`) 읽기.
- `assets_candidate/tools/gen_scenery.py`, `assets/graphics/map/scenery.{png,json}`: 물·절벽 윗면 소재와 주둔지 깃발·성 깃발·연기 프레임, `sites`·`anim` 설명 추가, 절벽 금 밀도 조정.
- `tools/mapshots/shots.py`, `compare.py`: 절벽·주둔지·마을·성 촬영 지점과 GIF 종류(`--gifkind`) 추가.
- `internal/gui/field_deployment.go`, `field_outside.go`: `shadeScenery`가 전투 영역 밖에 선 물체(나무·절벽·성벽·구조물)를 `exteriorShade`로 어둡게 함(영역 안은 그대로, 밖은 `exteriorDim` 0.55에 비네트 곡선으로 멀수록 더 어둡게, 발 밑 칸 기준이라 경계의 나무가 반으로 갈리지 않음) — 바닥만 어두워서 숲과 절벽이 떠 보였음. 배치 화면의 기존 어둡게 하기와 함께 쓰며 편집기의 외곽 어둡게 보기 전환도 따른다.

## 2026-10-21 B01 장사의 밤 다시 짜기

- `assets/scenario/hero/stage01.json`: 정원지를 처음부터 남쪽 진영에 둠(옛 `chengyuanzhi-comes` 스폰 삭제). 오프닝을 이벤트 하나로 — 유관장 화공 → 숲에 숨기 → 황건 당황 → 남쪽 병사가 바깥·안쪽으로 뛰쳐나옴 → 유관장 급습 → 파재 돌격 명령 → 조조군·손견군 화공 → 황보숭 출성 → 파재가 사방을 돌아보고 당황 → 황건 전원 공격·방어 −20%. 정원지·파재는 앞 장수 일기토 뒤 차례로 출진, 파재 병력 70% 아래면 유비와 일기토. 옛 불 번짐·측면 화공·도주 이벤트와 `b01-routed` 플래그 삭제, 승리는 파재 격파 — 사용자가 정한 진행 순서대로, 일반병 → 등무 → 정원지 → 파재 순으로 자연스럽게 만나게.
- `tools/mapgen/layouts/hero/map01.txt`, `assets/scenario/hero/maps/map01.json`: 26×26 → 32×32. 성, 두 칸 띠, 안쪽 울타리(성을 가둠), 다섯 칸 황건 진영 띠(주둔지 12곳 여섯 칸 간격, 황무지 조각), 바깥 울타리, 바깥 네 칸(남쪽 숲, 북쪽 강). 울타리 틈은 모두 두 칸 — 울타리 사이 길이 한 칸이라 너무 좁았음.
- `internal/core/battle_events.go`: `shift`(동작·컷신 `move`)의 길을 직선에서 걸을 수 있는 땅의 최단 길(`walk`, 다른 유닛 무시, 길 없으면 직선)로 — 컷신에서 병사가 울타리를 뚫고 걸어 나갔음. `buff` 동작이 대상마다 `status` 이벤트를 냄 — 이벤트 디버프가 화면에 아무것도 안 보였음.
- `internal/gui/player.go`, `internal/gui/events.go`: 이어진 같은 능력치 `status` 이벤트를 한 박자에 모든 대상 위 버프·디버프 효과와 "공격 -20%" 수치로 보임, 기록 줄은 내지 않음.
- `internal/cli/play.go`: `status` 이벤트를 능력치·값마다 한 줄(대상 이름 나열)로 출력.
- `internal/core/campaign_content_test.go`: `TestChangsheSiegeUnfolds`를 새 흐름(세 곳 화공, 성문, 병사 뛰쳐나옴, 디버프, 정원지·파재 차례 출진)으로.
- `docs/conceptual_scenario.md`, `docs/logic-battle-event.md`: B01 전투 중 흐름, `buff`의 `status` 이벤트, 컷신 길 찾기.
- 측정(10 시드): rush 10/10(6.0라운드, 관우 +2.6 · 유비 +2.3 · 장비 +2.3), ai 10/10(7.3라운드, 관우 +2.8 · 유비 +1.4 · 장비 +2.3, 장비 퇴각 2). 남쪽 바깥 병사를 여섯에서 넷으로 줄임 — 관우가 +3.1로 기준을 넘고 퇴각했음.

- `assets/scenario/hero/story01.json`: `c01-05` 서술을 두 겹 울타리 진형으로 — 새 맵과 맞춤.

## 2026-10-25 중국 전통 문양 타일 시안

- `tools/illustrations/ui/tile-patterns/README.md`: 시안 범위, 재생성 방법, 세 이미지의 생성 프롬프트 기록 — 그림의 출처와 제작 의도를 남기려고.
- `tools/illustrations/ui/tile-patterns/ruyi-cloud.png`, `leiwen.png`, `shou.png`: 여의운문·뇌문·수자문 원본 3종 생성 — 먹빛 청록 배경의 전통 문양 후보를 비교하려고.
- `tools/illustrations/ui/tile-patterns/build_tiles.go`: 가장자리 혼합과 수자문 대칭 반복 처리 추가 — 반복 경계에서 문양이 끊기지 않게 하려고.
- `tools/illustrations/ui/tile-patterns/ruyi-cloud-tile.png`, `leiwen-tile.png`, `shou-tile.png`: 반복용 이미지 3종 생성 — HTML과 이후 배경 시안에 바로 쓰려고.
- `tools/illustrations/ui/tile-patterns/preview.html`: 세 문양의 반복 보기, 크기·경계선·원본 비교·PNG 저장 기능 추가 — 넓은 화면에서 이음새와 밀도를 확인하려고.

## 2026-10-25 전통 문양 타일 대비 조정

- `tools/illustrations/ui/tile-patterns/build_tiles.go`: 여의운문·수자문 대비를 원본의 70%, 뇌문을 17%로 낮추고 뇌문의 평균색을 어둡게 조정 — 뇌문이 다른 두 배경보다 튀지 않게 하려고.
- `tools/illustrations/ui/tile-patterns/ruyi-cloud-tile.png`, `leiwen-tile.png`, `shou-tile.png`: 조정한 대비로 반복용 PNG 재생성 — 세 배경을 더 은은하게 보이게 하려고.
- `tools/illustrations/ui/tile-patterns/README.md`: 대비 계수와 최종 명암 편차 기록 — 시안을 다시 만들 때 같은 톤을 유지하려고.

## 2026-10-25 전통 문양 대비 미리보기 조절

- `tools/illustrations/ui/tile-patterns/preview.html`: 문양마다 독립적인 0~150% 대비 슬라이더, 선택값 표시·브라우저 저장, 화면 명암만 바꾸는 필터 추가 — 사용자가 세 문양의 원하는 대비를 직접 정하려고.
- `tools/illustrations/ui/tile-patterns/README.md`: 슬라이더 값은 PNG에 반영하기 전 미리보기 설정임을 기록 — 선택값을 받은 뒤 최종 타일을 다시 만들려고.

## 2026-10-25 전통 문양 대비 확정

- `tools/illustrations/ui/tile-patterns/build_tiles.go`: 여의운문·수자문 대비를 이전 시안의 80%로 낮추고 뇌문은 유지 — 사용자가 고른 명암을 최종 타일에 반영하려고.
- `tools/illustrations/ui/tile-patterns/ruyi-cloud-tile.png`, `shou-tile.png`: 대비를 낮춘 반복용 PNG 재생성 — 선택한 모습을 파일로 저장하려고.
- `tools/illustrations/ui/tile-patterns/preview.html`: 대비 슬라이더 저장 키를 새 기준으로 바꿈 — 이전 80% 선택값이 새 PNG에 중복 적용되지 않게 하려고.
- `tools/illustrations/ui/tile-patterns/README.md`: 확정된 대비 계수와 명암 편차 기록 — 시안의 재생성 기준을 남기려고.

## 2026-10-25 대사·나레이션·중앙 창 시안

- `docs/ui-mockup/story-ui-proposal.md`: 화면별 문양·나레이션 동작·문구 검사의 범위와 구현 전 확인점 기록 — HTML 시안을 게임 변경과 구분해 검토하려고.
- `docs/ui-mockup/img/story-ui-scene.png`: 현재 게임의 장면 화면 캡처 추가 — 시안을 실제 장면 위에서 판단하려고.
- `docs/ui-mockup/story-ui-proposal.html`: 여의운문 대사창, 용무늬 80% 불투명 중앙 나레이션(우하단 그림자·화면 높이 5% 이동과 페이드), 수자문 UI·중앙 창, 문구 길이 통과/거부와 창 자동 크기 예시 추가 — 사용자가 구현 전에 네 화면과 길이 제한을 비교하려고.
- `docs/ui-mockup/README.md`: 새 HTML 시안 링크 추가 — 기존 UI 시안에서 찾을 수 있게 하려고.

## 2026-10-25 중앙 창 색과 나레이션 표기 조정

- `docs/ui-mockup/story-ui-proposal.html`: 작전 개요·출진 확인의 수자문을 어두운 갈색 계열로 보이게 조정하고 나레이션의 '해 설' 표기를 제거 — 창의 색을 기존 UI에 맞추고 나레이션 문장만 보이게 하려고.
- `docs/ui-mockup/story-ui-proposal.md`: 중앙 창의 갈색 문양과 나레이션 표기 제거를 시안 설명에 반영 — 검토 기준을 화면과 일치시키려고.

## 2026-10-25 대사·나레이션·중앙 창 게임 반영

- `assets/graphics/ui/ruyi-cloud-tile.png`, `assets/graphics/ui/shou-tile.png`: 확정한 타일을 런타임 에셋으로 추가 — 대사창과 중앙 창에 문양을 쓰려고.
- `internal/gui/assets.go`: 문양 타일을 읽고 회색 명도로 변환 — 기존 진영색과 갈색 UI 색을 런타임에서 입히려고.
- `internal/gui/dialogue_box.go`: 대사창에 여의운문을 적용하고 글이 길면 높이를 늘리며, 중앙 용무늬 나레이션의 투명도·그림자·중앙 정렬·5% 이동과 페이드를 구현 — 확정한 화면과 글자 잘림 방지를 적용하려고.
- `internal/gui/scenario.go`, `internal/gui/game.go`: 나레이션을 대사창과 분리하고 퇴장 동작이 끝난 뒤 다음 노드로 진행 — 문장이 사라지는 애니메이션을 보이려고.
- `internal/gui/skin.go`, `internal/gui/windows.go`, `internal/gui/explore.go`: 일반 UI 창에 은은한 수자문을, 작전 개요·출진 확인에 진한 갈색 수자문을 입히고 내용에 맞춰 크기를 조정하며 출진 확인 제목을 구별 — UI 바탕 문양과 중앙 창의 글자 넘침을 고치려고.
- `internal/gui/ui_content_validation.go`, `internal/gui/ui_content_validation_test.go`: 실제 글꼴로 시나리오·탐색 문구·전투목표의 표시 가능 여부를 GUI 초기화 때 검사하고 초과 사례를 시험 — 잘리는 문구를 로딩 때 거부하려고.
- `internal/gui/uidemo_storyconfirm.go`: 출진 확인 창 캡처용 데모 추가 — 실제 렌더링을 확인하려고.
- `assets/scenario/hero/AGENTS.md`: 문구 작성 후 길이 검사 실행 규칙 추가 — 시나리오 작성자가 검사를 빠뜨리지 않게 하려고.
- `docs/ui-mockup/story-ui-proposal.md`: 게임 반영 설계와 적용 범위 기록 — 시안에서 구현으로 옮긴 기준을 남기려고.
- `docs/ui-mockup/story-ui-proposal.html`: 게임 반영 상태를 안내 문구에 반영 — 시안의 이전 문구가 현재 상태를 잘못 설명하지 않게 하려고.
- `docs/presentation-scene.md`: 대사창·나레이션 문양과 배치, 문구 검사를 현행 동작으로 갱신 — 작성 문서가 게임 화면과 일치하게 하려고.

## 2026-10-25 3~5장 이야기·무대·전투맵 비교 시안

- `docs/story-ch03-05-options.html`: 영천의 밤 뒤부터 사수관까지 3~5장 이야기 대본·무대와 단양·팽성·사수관 전투맵에 각각 세 가지 선택안을 정리 — 구현 전에 사건 연결, 장면 연출, 전투 동선을 비교해 고르려고.

## 2026-10-25 궁·상·우 선법의 삼국지 음악 여섯 곡

- `tools/music/README.md`: 여섯 테마의 선법·편성·제작 범위·재생성·음색 출처·검증 결과 기록 — 작곡 의도와 음원의 재현 방법을 남기려고.
- `tools/music/compose.py`: 직접 작성한 악구를 각 32마디로 편곡하고 MIDI Type 1·MP3·전체 MIDI ZIP·독립 HTML 생성 — 궁·상·우 세 선법을 여섯 게임 상황에 맞춰 감상하려고.
- `tools/music/player.html`: 여섯 곡 선택, 재생·일시정지·정지·탐색·음량·한 곡 반복·전체 연속 재생·개별 저장을 갖춘 반응형 플레이어 원본 추가 — 음악을 브라우저에서 비교하고 악보를 가져가려고.
- `assets/music/themes/01-village.mid`, `assets/music/themes/01-village.mp3`: 궁조식 「버들 아래 장터」 추가 — 마을과 정겨움을 피리풍 선율과 발현으로 표현하려고.
- `assets/music/themes/02-court.mid`, `assets/music/themes/02-court.mp3`: 궁조식 「높은 처마의 조회」 추가 — 관청과 높은 사람들의 위엄을 느린 관악·종으로 표현하려고.
- `assets/music/themes/03-intrigue.mid`, `assets/music/themes/03-intrigue.mp3`: 우조식 「발 너머의 밀담」 추가 — 음모를 낮은 발현·관악·쉼으로 표현하려고.
- `assets/music/themes/04-battle.mid`, `assets/music/themes/04-battle.mp3`: 상조식 「진군하는 깃발」 추가 — 전투를 군악풍 선율과 큰북으로 표현하려고.
- `assets/music/themes/05-urgency.mid`, `assets/music/themes/05-urgency.mp3`: 우조식 「봉화가 오르는 밤」 추가 — 다급함을 빠른 발현과 엇박·북으로 표현하려고.
- `assets/music/themes/06-victory.mid`, `assets/music/themes/06-victory.mp3`: 궁조식 「돌아오는 깃발」 추가 — 성취와 환희를 밝은 관악·발현 합주로 표현하려고.
- `assets/music/themes/six-themes-midi.zip`: 여섯 MIDI 악보 묶음 추가 — 전체 곡을 한 번에 저장하려고.
- `docs/music-themes.html`: 여섯 MP3와 MIDI·ZIP을 내장한 오프라인 감상 페이지 추가 — HTML 파일 하나만 열어 모든 곡을 듣고 저장하려고.

## 2026-10-25 인물이 바라보는 방향: 전투 목표 쪽 시작, 이벤트 이동의 끝 방향

- `internal/core/facing.go`: 방향이 없는 스폰을 전투 목표 쪽으로 돌리는 `faceObjective` 추가(행군·퇴각은 목표 칸, 아군은 승리 조건의 대상·구역, 적은 패배 조건의 대상·구역, 없으면 가장 가까운 상대; 출진 장수는 출진 칸 가운데에서, 그룹은 무리 가운데에서 본다) — 출진 칸에 방향이 없으면 모두 `SE`로 서서 탁군에서 유관장이 적을 등지고 등장했고, 도망 전투도 있어 "적 쪽"이 아니라 목표 쪽이어야 해서.
- `internal/core/engine.go`, `internal/core/deployment.go`, `internal/core/battle_events.go`: 스테이지 시작·출진 배치·이벤트 `spawn`/`join` 때 `faceObjective`를 부름 — 처음 놓일 때 한 번 정하려고.
- `internal/core/deployment.go`: `DeploymentPlan`이 빈 칸을 먼저 채우고 막힐 때만 앞 사람을 밀어냄 — 늘 첫 칸부터 빼앗아 출진 순서와 칸 순서가 거꾸로 되어 유비·장비 자리가 바뀌었다.
- `internal/core/battle_events.go`: `moveTogether` 추가, `move` 동작과 컷신 한 묶음의 `move`를 함께 출발시켜 동료가 비울 칸을 빈 칸으로 보고, 끝 방향(`Facing`, 없으면 마지막 걸음)을 `Unit.Facing`에 남기고 이벤트·컷신 단계로 보냄 — 앞사람 자리를 목표로 쓰면 옆으로 비켜 서고, 이동 뒤 방향이 길 찾기에 맡겨지고 불러오면 사라졌다.
- `internal/content/content.go`, `internal/content/battle_events.go`: `Toward`(두 칸 사이 대각선 방향, 같으면 x축) 추가, `Move`에 `Facing` 추가, `Move.Facing`·컷신 `move`의 `Facing` 검증 — 이동 끝 방향을 이벤트가 정하게 하려고.
- `internal/core/types.go`: `Event.Facing`(move의 끝 방향) 추가 — 화면이 끝 방향을 받게 하려고.
- `internal/gui/cutscene.go`, `internal/gui/player.go`, `internal/gui/view.go`: 걷기가 끝나면 받은 방향으로 서고, 규칙 상태의 방향이 바뀌면 화면 유닛도 돌아섬 — 엔진이 정한 방향을 화면이 따르게 하려고.
- `assets/scenario/hero/stage01.json`: 시작 컷신에서 관우 (6,6)·유비 (6,7)·장비 (9,7)로 곧장 앞(`NE`)으로 나서고 `Facing: NE` — 옛 끝 위치(밸런스 그대로)에 교차 없이 적을 보며 서게.
- `assets/scenario/hero/stage02.json`: `Allies` 순서를 옛 실제 배정(유비 (31,29), 관우 (29,31), 장비 (30,30))대로 바꿈 — 배정 순서를 고쳐도 영천 컷신 31개가 전제한 자리가 그대로이게.
- `internal/testdata/mini/scenario/mini/stage01.json`: `Allies` 앞 두 칸 순서를 바꿈 — 옛 배정을 전제한 테스트들이 같은 자리를 쓰게.
- `internal/core/facing_test.go`: 시작 방향(승리 대상·도달 구역·적·적힌 방향), 출진 칸 순서, 컷신 이동의 함께 출발과 끝 방향 테스트.
- `internal/gui/uidemo_opening.go`: `opening` 데모 추가(이야기에서 출전한 것처럼 스테이지를 시작해 배치·시작 컷신 재생) — 시작 방향을 게임 화면으로 확인하려고.
- `cmd/_facecheck/main.go`: 스테이지별 시작 위치·방향과 컷신 이동 경로·끝 방향을 찍는 임시 도구.
- `docs/presentation-facing.md`: 방향이 왜 중요한지(탁군 사례), 시작 방향 규칙, 이벤트 이동 뒤 방향, 출진 칸 순서, 점검 순서 문서 추가 — 이벤트·장면에서 방향을 기본값에 맡기지 않게.
- `../AGENTS.md`, `docs/README.md`, `docs/story-writing.md`, `docs/logic-battle-event.md`, `docs/data-scenario-node.md`: 방향 문서로 이어 주고 `move`의 `Facing`·함께 출발·생략 시 목표 쪽 방향을 적음.
- `docs/fullstory.md`: 3장 낙양 대본을 다시 씀(뇌물 거절로 함거 → 낙양 길에서 조조와 통성명 → 조조의 저택에 묵으며 저잣거리·술집 탐험 → 하진·십상시 이야기 하나로 저택 이벤트 → 노식 상서 복직과 대장군부의 단양 명), 옥 앞 국밥집·하진 회상 삭제, 조조·하진 인물 메모 수정 — 정사·연의의 경위와 인물 처지에 맞추려고.
- `../AGENTS.md`: 이야기의 핵심 원칙(매니아와 가볍게 즐기는 사람 모두가 만족할 표현 거리감과 개연성) 추가 — 학술 용어·강의식 설명·근거 없는 인물 비하를 막으려고.
- `docs/story-ch03-05-build.html`: 3~5장 무대·대본·전투맵 비교 페이지(3장은 다시 쓴 대본, 근거와 다른 장 점검 포함).

## 2026-10-27 영천 구도 회전: 남동 유관장·동북 조조·남서 손견, 한 겹 울타리와 세 칸 문

- `tools/mapgen/layouts/hero/map02.txt`, `assets/scenario/hero/maps/map02.json`: 32x32 → 26x30. 장사성이 서북쪽 강에 등을 대고, 황건 진영을 한 겹 울타리가 ㄷ자로 감쌈(동북·남동·남서 가운데에 세 칸 문). 진영 안쪽 폭 9칸 → 4~5칸, 성문은 동북·남서 벽, 남동쪽에 유관장의 숲 — 두 겹 울타리에 유관장이 흩어지고 진영이 넓어 사모·청룡도로 문 하나를 두고 싸우는 느낌이 없었다.
- `assets/scenario/hero/stage02.json`: 유관장 남동 숲, 조조 동북, 손견 남서에서 각자 제 앞 울타리를 태움(구역 14개 → 10개). 관우 왼편·장비 오른편·유비 문 옆 화공, 불에 쫓긴 황건 넷이 남동 문으로 나와 숲의 유관장에게 급습당함. 성 쪽으로 달아나던 안쪽 울타리 병사 넷(si1~si4)은 파재 곁 so5~so8로 바꿈. 황보숭·주준은 동북·남서 성문으로 나와 `assault`. 파재 출격 5라운드 → 3라운드, 목표는 남동 문 밖 — 바깥에 불이 났는데 안쪽 도적이 성으로 달리는 건 어색했고, 파재가 가운데로 오며 조조·손견·수비대가 먼저 쓰러뜨려 유비 일기토가 사라져서(rush 5판 모두 일기토, B05까지 승리).
- `assets/scenario/hero/story02.json`, `docs/fullstory.md`: 언덕을 남동쪽으로, 두 겹 울타리 묘사를 한 겹·세 문으로, 남쪽 울타리 → 남동쪽, 동·서 → 동북·남서, 3라운드 출격 — 새 구도에 맞춤.
- `internal/core/campaign_content_test.go`: `TestChangsheSiegeUnfolds`의 불·성문 칸, 문 밖으로 나간 병사, 수비대 `assault`, 3라운드 출격으로 고침.
- `tools/mapgen/layouts/hero/stage02.txt`: 새 배치로 다시 뽑음.
- docs/fullstory.md: 2장 S#4를 좌풍의 재물 셈 → 이름 없는 '사신'이 군량 수레를 세며 예물을 바라는 장면으로, 장각은 흩어진 것이 아니라 광종성에 갇힌 것으로 고침. 3장 S#1도 사신으로 맞춤. 유비가 아우에게 하는 말을 하게체로, 결의 전 관우에게는 하오체로 바꿈 — 3장 참소("진채만 높이 쌓았다")와 이어지게, 전문 용어(황문·중랑장)를 빼고, 해라체·반말이 섞이던 유비 말투를 하나로
- docs/data-speech-style.md: 유비 말투를 듣는 사람별로 정리(아우 하게체, 남 하오체, 윗사람 합쇼체, 혼잣말만 해라체) — 대본과 전투 대사의 말투가 달라 같은 사람처럼 들리지 않던 문제
- docs/fullstory.md: 장비가 유비를 '형', 관우를 '둘째 형'(결의 전엔 '운장 형')으로 부르게 맞춤. 3장 S#2의 기도위·노 중랑장·황문을 '황보 장군 휘하'·'노식 공'·'사신'으로 — 호칭 표와 대본이 어긋나던 것, 전문 용어 빼기
- `internal/gui/game.go`: 시작 재생(`replayOpening`)에서 이벤트로 등장하는 유닛(`unit-arrival`)을 등장 차례 전까지 화면에서 뺌 — 끝난 상태로 한꺼번에 그려 조조군·손견군이 첫 화면부터 서 있었다(옛 구도는 구석이라 화면 밖이었을 뿐).
- `internal/gui/hud.go`: 미니맵 점을 규칙 상태 대신 필드에 보이는 유닛 위치로 그림 — 재생 중 미니맵이 아직 오지 않은 군대와 컷신 뒤 자리를 미리 보여 줬다.
- docs/data-speech-style.md: 유비는 아우를 자로 부르고 정이 드러날 때만 '아우'라 함, 장비가 결의 전 관우를 '운장 형'이라 함 — 이름 호칭은 낮추는 말이라
- `internal/gui/game.go`, `internal/gui/turn_banner.go`: 전투가 시작되면(시작·마지막 배치) 개전 재생·브리핑·장면이 모두 끝나 조작할 수 있을 때 "제1턴 · 유비군의 차례"를 띄움 — 1턴 표시는 진영 종료 때만 나와 어느 전투도 첫 턴을 알리지 않았다.
- docs/fullstory.md: 3장 S#4 노인 대사를 벼슬값·세금 → 궁궐 고치는 밭세(영제기 185년)로 — 술집 손님 대화와 겹치지 않게
- docs/fullstory.md: 3장 S#5 관우가 노식을 '노식 장군님'으로, 노인 손님은 조조 집안을 낮춰 말하지 못하고 목소리를 낮춰 '조 기도위 나리'로, S#2 조조 소개는 '기도위'로 되돌림 — 관우는 노식의 제자가 아니고, 서민이 권세 있는 집안을 함부로 부를 수 없으며, 기도위·북부위 정도의 관직명은 매니아에게 익숙하고 처음 보는 사람도 직책으로 읽음
- ../AGENTS.md: 표현 원칙에 '연의 독자에게 익숙한 관직명(기도위·북부위·태수·자사)은 둔다'를 더함 — 전문 용어를 빼다가 관직명까지 지우지 않게
- docs/fullstory.md: 3장 S#5 손님들이 조조를 그냥 '조조'로 부르고, 노인 손님도 '조조 말이오? …였다더군'처럼 들은 소문으로 말하게 함 — 모르는 사람은 유명인을 이름으로 막 부르지만, '그 집 아들'은 아는 사이에서나 쓰는 말이라
- docs/fullstory.md: 3장 S#6 노식 복직을 황보숭의 상주 → 조조가 대장군부 회의에서 하진에게 건의(의병을 단양에 보내고, 그 대가로 노식을 풀어 명성을 얻음)하는 회상으로 바꿈. 제남상·노식의 전언·군보를 빼고 '이번만큼은 작게라도 벼슬'로. 근거와 하진 인물 소개도 맞춤 — 유비가 단양에 가는 이유와 노식이 풀리는 이유를 한 흥정으로 묶고, 하진·조조가 각자 이익으로 움직이게
- docs/fullstory.md: 3장 단양 전투를 '고순 혼자 동남쪽 마을 입구 주둔지에서 버티고, 유비는 남서쪽 고갯길을 뚫고, 도겸은 3턴 북서쪽에서' 치는 구도로. 일정 피해 퇴각·부목표·매복 제거, 두목은 이름 없이, 도겸 대사 교체 — 시간 압박이 있는 구원전으로, 유비에게 아직 무거운 매복은 빼고
- docs/fullstory.md: 단양 전투 입구를 목책-주둔지-목책으로, 고순은 정면 한 명만 상대, 턴 제한 추가 — 에워싸이는 그림이 아니라 입구를 막은 형세
- docs/fullstory.md: 4장 S#1 고순·도겸과 통성명, 도겸이 서주 난을 수습하다 고향을 구하러 왔고 망가진 마을 사람들을 서주로 데려가기로 함, S#2 팽성에서 헤어지려다 장순의 급보. 단양 전투 개요의 도겸도 맞춤 — 도겸의 서주자사 행적과 맞추고, 유비가 팽성에 남는 이유를 길동무로 자연스럽게
- docs/fullstory.md: 팽성 전투에서 협공 이벤트·바깥 고을·일정 피해 퇴각을 빼고 도겸·고순이 함께 싸우고 공손찬이 3턴에 합세하는 구도로 — 사용자가 협공 이벤트를 거절
- docs/fullstory.md: 팽성 전투 부목표를 '달아나는 약탈 수레 되찾기'(보상: 도겸의 군자금)로 — 단양에서 곡식을 털린 일과 잇고 기병 추격과 장순 공격 사이 판단을 만들려고
- docs/fullstory.md: 5장 S#1 공손찬과 유비를 동문 재회로(선주전: 함께 노식에게 배우고 형으로 섬김, 개·말을 좋아한 일화), 팽성 부목표 보상을 보리 4개로 — 처음 만난 사이처럼 쓴 것이 정사와 어긋남, 곡식 수레에서 곡식 보상
- docs/fullstory.md: 5장 S#2와 관우·장비 케미 메모의 장비 호칭을 '형'·'둘째 형'으로 — 호칭 표에 맞춤
- docs/fullstory.md: 5장 S#2 '황제가 붕어하셨다' → '천자께서 돌아가셨대' — 장터 사람 말로
- docs/fullstory.md: 5장 S#3 유비가 조조에게 합쇼체로 맞추고, 노식 소식을 조조가 전하고 유비가 받는 줄을 넣음 — 스승을 위해 움직인 3장과 이어지게
- docs/fullstory.md: 5장 S#3에 동탁 군사의 약탈과 조조가 벼슬을 거절하고 도망친 까닭을, 노식 소식은 '맞서다 벼슬을 잃고 쫓겨났다' 정도로. S#4 관문 대사를 '고향 말 한마디에 마음이 풀린다'로, 갈림길에 조조가 패국에서 군사를 일으키려는 까닭과 유비가 스스로 가는 까닭을 넣음 — 동탁을 치러 가는 동기가 비어 있었고 '수다가 쌉니다'가 가벼웠음
- docs/fullstory.md: 5장 S#5 패국(군사 모으기)·S#6 조조의 막사(가짜 밀조)를 빼고 관문 갈림길에서 서술 한 단락으로 바로 반동탁 연합으로, 뒤 장면 번호와 하후돈 첫 만남 메모를 맞춤 — 패국 장면이 늘어지고 어색해서
- docs/fullstory.md: 5장 가짜 밀조·'형님이 참되시면 됩니다'를 S#3 주막 밤으로 옮기고, S#4 갈림길에서 조조가 유비를 '같이 갑시다'로 꼬드기게 함 — 짚신 장면에서 이어지는 흐름이 자연스럽고, 조조가 유비를 마음에 들어 하는 구도
- docs/fullstory.md: 5장 S#4 조조가 '같이 갑시다'로 꼬드기고 장비가 '패국은 술이 일품'에 넘어감. S#5 동탁 막간을 영걸전 오프닝 오마주 예외로 확정, 헌제 호칭 '태사' → '동상국'(189년의 관직), 정할 것 목록에서 뺌
- docs/fullstory.md: 5장 S#6 공융 인사를 '공자의 후손'으로, 막사 밖 조조·유비 대화를 뺌 — 앞에 없던 상소 이야기가 뜬금없고, 막사 밖 일화는 군더더기
- docs/fullstory.md: 5장 S#6 원소의 중재를 조조의 중재(받기로 한 벼슬이 하진의 죽음으로 흐지부지)로 바꾸고 원술의 코웃음으로 끝냄, 선봉·군량 배정은 S#7로 옮겨 논의 — 조조가 유비를 감싸는 구도
- docs/fullstory.md: 5장 S#7 손견 선봉·원술의 '범에게 날개' 복선, 전령의 급보, 원소가 걱정하는 척 원술을 지목하고 유비의 자원을 맹주의 명으로 바꿈, 조조의 '현덕' 부르기 뺌. 원소 인물 소개에서 '나는 말렸소만' 말버릇을 지우고 행동으로 보이게 — 말버릇 반복이 거슬리고 음흉함이 오히려 사라짐
- docs/fullstory.md: 5장 사수관 전투를 구현된 stage05(손견·정보·황개·한당, 굶주림, 6턴 화웅 출진, 부목표 손견 생존)에 맞추고 화웅은 일기토에서 죽는 것으로. 전투 뒤 온주참화웅(화웅이 다시 싸움을 거는 이야기)은 쓰지 않음 — 사용자 결정
- docs/fullstory.md: 5장 S#8 사수관 들판에서 손견의 감사·고정도(부목표)·원술의 핑계를 되뇌는 한 줄 — 온주참화웅을 빼면서 사라진 보상 장면과 '범에게 날개' 복선의 회수
- docs/fullstory.md: 6장 S#1(손견 감사·고정도, 진무)을 5장 S#8로 합치고 지움 — 같은 장면이 두 번 나오고, 진무는 이때 손견의 병졸일 수 없는 실존 인물. 감사를 병사들에게 돌리는 유비는 살림
- docs/fullstory.md: 5장 S#7 조조의 샛길 군량 대목과 6장 S#2 관우·조조 치하 장면을 지움, 조조 인물 소개에 '관우 한 사람이 아니라 삼형제 모두와 친분' — 전투에 군량이 나오지 않고, 조조와 유관장 전체의 친분이 스토리의 모토
- docs/fullstory.md: 6장 S#3(배탈 난 제후들, 병졸과 밥 나누기)을 지우고 서술 한 줄로 호로관에 이음 — 사용자가 장면을 거절
- docs/fullstory.md: 6장 S#3 맹주의 막사(원소의 안량·문추 탄식, 원술이 의병을 밀고 원소가 '선봉에 서시오'), S#4 연합 진영 탐험(조조의 귀띔, 하후돈·장비 첫 만남, 목순·무안국의 속내, 배앓이 소문), 호로관은 stage06 그대로+장료 — 왜 삼형제만 나가는지와 목순·무안국이 끼어드는 까닭을 이야기로 메움
- docs/fullstory.md: 5장·6장 연합 진영 탐험(도구상, 대사에 나오는 제후만, 6장은 제후마다 제 성격의 핑계), 호로관 NPC를 연의 5회대로 목순(상당)·방열(하내)로 바꾸고 무안국은 공융의 말로만, 목순·방열이 쓰러진 뒤 삼형제 대사를 삼영전으로 이어지게, 7장 원소 대사의 이름 맞춤 — 공융이 비겁하게 보이지 않게, 목순 소속 오류 수정
- docs/fullstory.md: 7장 S#1 원소가 승전의 공을 '맡긴 보람'으로 가져가고 목순·방열의 죽음을 그 주공 탓으로 넘김, 장비가 '뒤를 받친다더니 술상만 받쳤네유' — 말버릇 대신 행동으로, '먼저 내뺀'은 아직 맞지 않음
- docs/fullstory.md: 7장 S#2 전령 대사를 요약에서 대사로
- docs/fullstory.md: 7장 S#3 조조가 추격을 청하는 대사(一戰而天下定)와 웃으며 물러나는 끝을 넣음 — 화내며 박차고 나가면 다음 장면의 꾀와 앞뒤가 어긋남
- docs/fullstory.md: 7장 S#4~S#6을 '막사 밖에서 조조가 출진을 재촉 → 진영 탐험에서 보물 소문을 들음 → 행군 중 흙먼지와 함께 조조가 꾀를 밝힘'으로, 조조의 '보물이 있다고 한 것도 준다고 한 것도 아닌데', 조조 인물 소개의 ★ 말버릇을 지움 — 소문을 먼저 듣고 정체를 나중에 알게 하는 구조, 말버릇 반복 금지
- docs/fullstory.md: 7장 동탁 추격전을 구현된 stage07 근간으로, 복병 없이 후미와 싸우다 3턴에 제후군과 여포가 한 이벤트로 이어져 제후군이 싸우지도 않고 달아나게 함. 조조 쪽 장수 넷을 NPC로, 유비 말투 정리 — 제후들의 비겁함을 더 선명하게, 조조가 약조한 적 없는 소문 꾀와 맞춤
- assets/scenario/hero/story01.json·explore01.json·stage01.json, story02.json·explore02.json·stage02.json: 유비가 아우에게 하게체, 결의 전 관우에게 하오체, 장비가 유비를 '형'·관우를 '운장 형'으로, 관우가 유비에게 합쇼체·노식을 '노식 장군님'으로 — fullstory·data-speech-style의 말투 기준에 맞춤
- assets/scenario/hero/story02.json, assets/scenes/ch02.json(c02-e-luzhi), explore02.json, assets/data/characters_story.json(zuofeng): 2장 노식 진영을 '사신이 군량 수레를 세며 대접을 바라고 노식이 거절, 장각은 광종성에 갇힘'으로 다시 씀. 이름표를 '사신'으로, 비트를 새 줄 순서에 맞춰 옮김(세기 동작 l4, 장비를 달래는 유비 l3, 퇴장 l7), 병사들 대사를 포위 중인 진영으로 — 3장 참소와 이어지게, 재물 자의 처분 삭제
- assets/scenario/hero/story05.json, assets/scenes/ch05.json, assets/scenes/ascii/c05-field.txt(c05-camp.txt 삭제): 사수관 뒤 진영의 온주참화웅을 빼고 들판에서 손견이 감사를 병사들에게 돌리는 유비에게 고정도(부목표)를 주고 '군량 수레가 길이 험해 늦었다지'로 끝냄 — 화웅이 다시 싸움을 거는 이야기가 이상하다는 사용자 결정
- assets/scenario/hero/stage05.json: 화웅 일기토 결과를 퇴각 → 전사(관우의 일격), 유비 대사 하게체 — 같은 결정
- assets/scenario/hero/stage06.json, assets/data/characters.json(fangyue·zhangliao 추가): 호로관에서 무안국 대신 방열(하내)을 목순과 함께 샛길로 내고 둘 다 여포에게 전사, 여포 곁에 장료, 목순·방열이 쓰러진 뒤 삼형제 대사를 '셋이 함께 가세'로, 삼영전 대사의 호칭·말투 — 연의 5회 순서, 공융을 비겁하게 그리지 않음
- assets/scenario/hero/stage07.json(+story07·story08·docs/presentation-facing.md의 이름): '변수 추격전'을 '동탁 추격전'으로, 복병 대신 서영의 후미가 처음부터 길 위, 3턴에 제후군 도착→여포 등장→제후군 즉시 도주→유비·조조가 함께 물러나기로를 한 이벤트로, 원술의 '약조대로 왔소' 삭제 — 어려운 지명을 피하고 제후들의 비겁함을 선명하게
- internal/core/coalition_test.go, internal/duel/coalition_test.go·motion_continuity_test.go·scripts_test.go: 무안국 → 방열(전사), 삼형제 대사 두 묶음, 화웅 전사에 맞춤
- docs/story-writing.md, docs/data-speech-style.md: 노식 예시를 사신 판으로, 군사 전체에게 외치는 명령은 해라체로 둔다는 예외
- docs/story-ch03-05-build.html: fullstory.md의 3~7장을 그대로 읽어 만드는 페이지로 바꾸고, 게임 데이터에 반영한 것·남은 구현을 맨 위에 — 대본과 페이지가 따로 놀지 않게(생성기: 스크래치패드 gen/build2.py)
- docs/fullstory.md, assets/scenario/hero/story02.json(c02-g5~g7): 영천 문 앞에서 손견은 의병장의 이름도 모르고, 조조는 유비가 불 끄러 간 줄 모른 채 진영으로 찾아가겠다고만 함 — 처음 듣는 사람의 버릇과 다음 장면에서야 알 일을 미리 말하던 것
- assets/scenario/hero/story03.json·explore03.json, assets/scenes/ch03.json: 3장을 새 대본으로 — 광종 함거(함거 소품), 낙양 가는 길의 통성명, 낙양 탐험(저택·저잣거리·도구점·술집), 술집 손님 둘의 하진·십상시 대화로 저택 이벤트를 열고, 대장군부 회상(Time memory), 출진 → 단양
- assets/scenario/hero/stage03.json, maps/map03.json, tools/mapgen/layouts/hero/map03.txt·stage03.txt: 단양 전투 — 동남쪽 마을 입구 목책-주둔지-목책에 고순 혼자, 남서 고갯길의 무리, 북동 본대, 3턴 북서에서 도겸, 패배 고순 퇴각·턴 15. 고순은 동맹이지만 직급 commander — 혼자 입구를 막는 전투라 officer면 AI 1/5만 이김(commander로 8/8)
- assets/scenario/hero/story04.json, stage04.json, maps/map04.json, assets/scenes/ch04.json, scenario.json(04장 추가): 4장 — 단양 마을의 통성명·도겸의 제안, 팽성 급보, 팽성 전투(도겸·고순 동맹, 3턴 공손찬, 북쪽으로 달아나는 약탈 수레 셋, 부목표 수레 모두 되찾기 → 5장에서 보리 4)
- assets/data/characters_story.json: gaoshun·taoqian·zhangchun·kongrong·hejin·turban_chief·loot_cart와 대사용 servant·attendant·official·aide·guest_a·guest_b, assets/data/shops.json: 낙양 도구점(luoyang)·종군 상인(camp) — 3~7장 인물과 소모품 상점
- assets/scenario/hero/story05.json·explore05.json, assets/scenes/ch05.json: 5장 앞부분 — 공손찬 재회와 수레 보상, 소문, 주막(짚신·가짜 밀조), 관문과 갈림길, 동탁 막간, 맹주의 막사(공융·원술·조조의 중재·선봉과 군량·급보·원소의 명), 연합 진영 탐험 뒤 사수관
- assets/scenario/hero/story06.json·explore06.json, assets/scenes/ch06.json: 6장 — 원술 투덜거림, 맹주의 막사(안량·문추 탄식, 선봉), 연합 진영 탐험(조조의 귀띔, 하후돈·장비, 제후들의 핑계, 목순·방열), 호로관. 옛 전투 뒤 장면은 7장과 겹쳐 지움
- assets/scenario/hero/story07.json·explore07.json, assets/scenes/ch07.json: 7장 — 원소의 술자리, 막사 밖(장점 찾기·급보), 추격을 거절하는 제후, 조조의 재촉, 보물 소문 탐험, 서쪽으로 가는 길(흙먼지와 조조의 꾀), 동탁 추격전. 전투 뒤 의천검 장면은 그대로 두고 '숲' → '여울가'
- internal/content/stage_level_test.go, internal/core/campaign_content_test.go·coalition_test.go·story_test.go: 전투가 B03·B04 둘 늘어 순번·기준 레벨이 2단계씩 밀린 것, 팽성 부목표와 보리를 확인
- docs/presentation-explore.md: 1부 탐험 표에 3장 낙양과 5~7장 연합 진영
- docs/fullstory.md: 7장 S#6 '동쪽으로 가는 길' → '서쪽으로 가는 길' — 동탁을 쫓아 서쪽으로 간다
- docs/presentation-explore.md, assets/data/characters_story.json(guest_a·guest_b·servant 틀 해제), explore03.json(상인·주인 등 Sprite): 탐험에서 틀 인물과 인물 데이터에 없는 이름은 Sprite가 없으면 보이지 않음 — 낙양 술집 손님들이 화면에 나오지 않던 문제
- assets/scenes/ch06.json·ch07.json, assets/scenes/ascii/c06-start.txt·c07-out.txt·c07-out2.txt: 6장 시작(원술의 투덜거림)과 7장 막사 밖 두 장면(장점 찾기·급보, 조조의 재촉)을 옛 좁은 `S_army_camp`에서 `S_coalition_camp` 맹주 막사 앞 십자 대로로 옮김. 전령은 동쪽 대로에서 달려오고 조조는 대로를 따라 동쪽으로 떠남 — 반동탁 연합 장면에 아직 좁은 진영이 쓰이던 것
- assets/scenario/hero/stage05.json, docs/fullstory.md: 사수관 — 이숙·서량 보병 넷 `hold` → `assault`, 손견·정보·황개·한당 `react` → `assault`. 화웅 출진은 6턴 고정 → 서량병이 모두 쓰러지거나 8턴(`any:[alldefeated:xiliang, round>=8]`), 대사 "이숙, 관문을 지켜라" → "쓸모없는 놈들! 비켜라, 이 화웅이 직접 놈들의 목을 베어 주마!" — 동탁군 절반과 손견군이 제자리에서 움직이지 않아 싸움이 안 되던 것(ai 20판 19승·평균 7.8라운드, rush 17승)
- internal/gui/acquire.go(새 파일)·windows.go·game.go·equipment_window.go, internal/core/explore.go, internal/gui/uidemo_acquire.go·acquire_test.go, internal/core/explore_test.go: 획득 창 — 이야기·탐험 지급과 상점 구매(구매도 `grant` 이벤트를 냄)로 무언가 들어오면 화면 가운데 '획득' 아래 물건마다 패가 한 장씩 차례로 올라옴(처음 얻는 것은 '처음' 표시와 금빛). 장비 패는 특성을, 도구 패는 쓰임을 보여 주고, 누르면 장비·도구 창(설명·보정·특성 단추 / 효과·가진 수), 특성 단추는 장비 창의 특성 설명 창(`chipWindow`로 떼어 냄)을 위에 엶. 창은 바깥 클릭·Esc로 한 겹씩 닫히고 패는 다시 움직이지 않으며, 패는 확인으로만 닫힘. 전투 보상은 결산 창 그대로 — 아이템을 얻어도 화면에 아무것도 뜨지 않던 것(`g.notice`는 그려지지 않았음), 사용자가 고른 시안 C(나란한 패)
- assets/data/items.json, internal/content/content.go(`Item.Icon`), tools/spritetool/assets/ver5-ui(settings·pixels·sources/item_bean·barley·rice·liquor·fine_liquor·baijiu·scroll.png), assets/graphics/ui, internal/gui/events.go(`itemIconOf`)·acquire.go·shop.go·uidemo_acquire.go: 도구 아이콘 7종 — 콩(콩 자루), 보리(보릿단), 쌀(쌀 사발), 술(붉은 천 덮은 술독), 특급주(청자 술병), 빼갈(황토 봉인 술독), 승급서(죽간, 12종 공용). codex 그림→도트 변환. 획득 패·도구 창·상점 줄에 나옴 — 도구가 아이콘 없이 빈 칸으로 나오던 것

## 2026-10-29 전투 맵 울타리·마을·주둔지를 도트 상자로

- ../assets_candidate/tools/gen_pixel_kit.py(battle sites 절), ../assets_candidate/tiles(fence_00..15, village, camp, burnt_village, burnt_camp), assets/graphics/map/extra.png: 성벽·성문과 같은 방식(작은 칸 가로2·세로1 격자 위 상자에 도트 무늬)으로 다시 그림. 울타리는 가로대 두 줄 나무 울타리, 마을은 초가·기와집·짚더미·우물·울짱, 주둔지는 말뚝 목책·지휘 막사·병사 막사·보급 꾸러미·깃대, 불탄 판은 지붕·천막이 없어진 숯 색 — 옛 울타리는 작은 그림을 2배로 키워 성겼고 마을은 노란 네모 넷뿐이던 것
- internal/gui/field_native.go: 울타리를 1배로 그림, 마을·주둔지는 같은 이름의 extra 그림이 있으면 sites.png 대신 그림. internal/gui/field_scenery.go: 깃발 없는 주둔지 대체 그림(`base`) 처리 삭제
- assets/graphics/map/scenery.json, ../assets_candidate/tools/gen_scenery.py: 주둔지 `base`(camp_base) 삭제, 마을 연기를 새 굴뚝 꼭대기(-9,-27)·(20,-24)로
- ../assets_candidate/tools/gen_all.py: 옛 전투 울타리와 sites.png에서 만들던 불탄 마을·주둔지를 뺌(장면 울타리 sfence는 그대로)
- ../assets_candidate/tools/gen_pixel_kit.py(village_0..3, house·ruin), internal/gui/field_native.go(`siteVariants`), assets/graphics/map/scenery.json·../assets_candidate/tools/gen_scenery.py(`village_<n>` 연기): 마을 그림을 네 판으로 — 초가·기와집, ㄱ자 초가와 장독대·텃밭, 부잣집 기와집과 곳간·흙담, 오두막 셋. 칸 좌표 (x+2y) mod 4로 골라 붙은 여덟 칸이 늘 다른 판, 불탄 판은 벽 껍데기만 들쭉날쭉 — 단양처럼 마을이 모인 맵에서 같은 그림이 줄지어 보이던 것
- assets/scenes/ch07.json(c07-out, c07-out2): 막사 밖 두 장면을 S_army_camp에서 연합 진영(S_coalition_camp, 밤) 맹주 막사 앞으로 옮김. 위병 둘이 문을 지키고, 전령은 남쪽 길로 뛰어 들어오며, S#4에서는 삼형제가 막사에서 걸어 나오고 조조는 동쪽 대로로 떠남 — 10/28 "맹주 막사 밖은 연합군 진영, 밤" 결정이 구현 지시에서 빠져 영천 의병 진영 그림이 쓰이던 것
- assets/scenario/hero/explore05_town.json: 주막의 삿갓 쓴 조조 자리를 작은 칸 (2,4)→(3,5)로, c05-inn 장면의 자리와 맞춤 — 말을 걸면 조조가 반 칸 아래로 튀던 것
- internal/gui/scenario.go: 장면이 어두워지는 동안 이미 사라진 마지막 나레이션을 다시 그리지 않음; internal/gui/uidemo_explore.go: 나레이션 끝을 Update와 같은 turnPage로 넘김 — 5장 궁궐 "대신들 가운데…" 나레이션이 사라졌다 다시 뜨던 것
- internal/gui/field.go·field_scene.go·field_render.go(`raisedShadows`, `shadowLayer`, `drawRaisedShadow`): 장면 맵의 높은 땅 위 그림자(사람·덤불·소품)를 따로 모아 두었다가 윗면 칸을 그릴 때 그 칸 마름모만큼 그림 — 맨땅 그림자 층 위에 윗면 조각이 덮여, 8장 연합 진영 위 벼랑의 조조 일행에게 그림자가 없던 것
- assets/scenes/ch08.json(c08-s1): 철군 행렬·공손찬·삼형제가 진영 동·서 문 칸 (38,18)·(1,18)로 드나들고 진영 안은 17행으로 걸음, 군량 수레도 (39,18)로 — 17행 그대로 문 옆 울타리 기둥을 뚫고 지나가던 것

## 2026-10-30 호로관 부목표는 첫 일기토 뒤에 나타나고, 콩주머니는 맞고 버티면 콩을 먹는다

- 결정: 6장 부목표는 처음에 보이지 않고, 목순·방열의 첫 일기토 뒤 유관장 대사("동맹군의 피해가 막심하네…")와 함께 전투 목표 창이 다시 열리며 나타난다. 조건은 "연합군 병사 셋 이상 생존"(여섯 부대 가운데, 상당·하내 구분 없음) · 이유: 사용자 "처음에 그런 부목표가 나오면 이후의 동맹군 병사가 나오는게 예상이 될거아냐", "그냥 연맹군으로 하고, 연맹군이 셋 이상 남아야 한다" · 영향받는 문서: fullstory.md, logic-battle-event.md
- 결정: 콩주머니는 장신구. 공격을 받아 다치고도 버티면 공격 한 번에 한 번 병력을 400 회복한다(가진 콩은 줄지 않는다) · 이유: 사용자 "피격할때마다 알아서 콩을 먹는거야"
- `internal/content`: `goals` 동작에 `Sub`, `Goals.Sub`, `validateSubs`, 조건 `alive:X>=N`, 효과 키 `pouch_heal`. `internal/core`: 바뀐 부목표가 승리 판정·`SubDone`·`SubMarks`·`Observe`를 따름, `pouchHeal`(이벤트 `pouch-heal`). GUI·CLI에 회복 표시
- `assets/scenario/hero/stage06.json`: 연합군 병사 여섯에 `Group: coalition`, `brothers-challenge`에 대사 둘과 `goals`(부목표 `coalition`, 플래그 `flag-hulao-coalition`). `equipment.json`·`traits.json`: `bean_pouch`
- 확인: `go test ./internal/core/ ./internal/cli/ ./internal/session/`, GUI 임시 데모로 일기토 → 대사 → 전투 목표 창 캡처
- 결정: 콩주머니는 7장 첫머리 S#0에서, 호로관에서 돌아온 삼형제가 진영 문으로 들어올 때 살아 돌아온 연합군 병사가 어머니가 콩을 볶아 넣어 준 주머니를 준다. 미달성이면 S#0 없이 막사 안으로 간다. 공융은 주지 않고, 11장 북해는 서주로 가는 길에 황건적에게 공격받는 북해를 본 것뿐이다 · 이유: 사용자 "진영 바깥에서 안쪽으로 걸어오는데, 병사가 나서서 고맙다고 콩주머니 주고 가는건", "북해 구원은 그냥 서주에서 구원 요청이 와서 가는데, 가는길에 북해를 들렀다가 황건적에게 공격받는걸 본거 뿐" · 영향받는 문서: fullstory.md
- 거절: 7장 S#2 막사 밖에 공융·관우·장비를 두고 공융이 주는 안 — 공융이 막사를 들락거리고 조조가 뒤에 나오는 동선이 어색함. 그 전 초안의 공융 대사("안에서는 목순과 방열을 아깝다고만 하더이다")는 다른 인물을 깎아내리는 대사라 거절
- `assets/scenario/hero/story07.json`: 첫머리 `c07-gate-branch`(`flag:flag-hulao-coalition`) → `c07-gate`, `c07-g1`~`c07-g7`(지급 `grant-bean_pouch`). `assets/scenes/ch07.json` `c07-gate`: S_coalition_camp 밤, 화톳불(33,19) 곁 경보병 셋, 삼형제가 동문(38,17)으로 들어와 (30,17)·(31,17)·(31,18), 병사가 (30,18)로 뛰어옴(무릎 꿇기·두드림 지문은 빼기로 함)
- `tools/spritetool/assets/ver5-ui/settings.json`·`pixels.json`·`sources/item_bean_pouch.png`, `assets/graphics/ui/ui.png`·`ui.json`: 콩주머니 아이콘 `item_bean_pouch` — codex 그림(입 벌린 삼베 주머니에 볶은 콩, 붉은 끈) → `pixelize_icon.py`, 콩 사이가 끈의 검붉은색으로 잡혀 콩 그림자색 `v`를 더함. 군량낭(`item_ration`)과 구별되게 입을 벌려 콩을 보임. `equipment.json` `bean_pouch.Icon`
- `assets/scenes/ch07.json` `c07-gate`·`story07.json`: 병사가 넘어진 것처럼 보이던 무릎 꿇기를 빼고 서서 맞음, 유비 "(병사를 일으키며) 일어나게."와 장비 "(병사 어깨를 두드리며)" 지문을 뺌 — 사용자 "병사가 넘어져서 보이고, 일으켜주고 없애주고, (어깨를 두드리며)도 없애죠"

## 2026-10-30 잡병 직급 오합지졸·신병, B01·B02는 오합지졸

- 결정: 직급에 `rabble` 오합지졸(−0.14)과 `recruit` 신병(−0.07)을 더한다. B01·B02 황건 잡병은 오합지졸(L3에서 Lv1, L5에서 Lv3), 다른 판의 "병졸 + Shift −0.07" 잡병은 신병으로 이름만 바꾼다(레벨 그대로) · 이유: 사용자 "잡병을 두고… 오합지졸", "신병 -0.07 오합지졸 -0.14", "1,2탄을 오합지졸, 3,4탄을 신병". 1탄 맵 길을 초원으로 바꾸는 안은 측정(20판 11 → 13승)만 하고 원래대로 둠
- 결정: 영천 유비 대 파재 일기토는 강제하지 않는다(체력 절반에서 일기토 열기, 승리 조건을 일기토로 바꾸기 둘 다 거절). 러시 시험에서 그 요구를 뺌 · 이유: 사용자 "둘다 별로인데"
- 측정: B01 서툰 플레이 40판 16 → 37승(장비 퇴각 33 → 16), 일반 AI 40/40 그대로. 일반 AI의 B01 레벨 상승 관우 +1.8 → +1.7, 유비 +0.9 → +0.7, 장비 +1.7 그대로. 이어서 키우면 서툰 플레이는 절반이 B03에서 멈추고, 게임 AI는 다섯 판 중 넷이 B10까지 깸(stage_lv_balance.md 3.2)
- `assets/data/game.json` `Rules.RankLead`, `assets/scenario/hero/stage01~10.json` 잡병 `Rank`, `internal/ai/rush_test.go`, `docs/stage_lv_balance.md`, `docs/data-scenario-node.md`
- `AGENTS.md`: 체력이 떨어졌다고 일기토를 강제하는 안(체력 절반 이벤트 일기토, 승리 조건을 일기토로 바꿔 그 장수만 끝낼 수 있게 하기) 금지를 적음, 스테이지 직급 목록에 오합지졸·신병, 레벨 식 3 + round(1.5×(n − 1))로 바로잡음 — 사용자 "버그도 많이나고 흐름도 이상하고 도무지 수용할 수 없는 안이야"

## 2026-10-30 장면 맵의 높은 땅은 높이별 층으로 그린다

- 결정: 형식 2 장면 맵을 높이 0의 바닥 → 그림자 → 높이 0에 선 것(절벽 옆면 포함, 정렬) → 높은 땅마다 윗면층(구워 둠) → 그 높이 그림자 → 그 높이에 선 것(정렬) 순서로 그린다. 높은 칸 하나하나를 입체층에서 정렬하지 않는다 · 이유: 8장 「연합 진영 위 벼랑」(S_cliff_coalition)에서 높은 칸 3,840개가 매 프레임 정렬·그리기 대상이고, 그 위 그림자를 칸마다 끼워 그리느라 GPU 명령이 프레임당 530개로 끊겨 버벅임. 사용자 "레이어로 생각했어… Z축 1순위, Y축 2순위", "낮은 땅 & 절벽 옆면, 장식, 그림자, 구조물&인물, 높은땅, 높은땅 장식, 높은땅 그림자, 높은땅 구조물과 인물"에서 옆면만 낮은 땅 정렬로 옮김(뒤에 선 사람을 가려야 해서) · 영향받는 문서: presentation-scene.md
- 거절: 여러 칸 물체(막사·집·실내 벽 등)를 칸 너비 세로 띠로 잘라 단순 y 정렬하는 안 — 정수 배율이 아닐 때(전투 확대 전환 중) 띠 이음매에 빈 픽셀·색 어긋남이 생김(1.37배에서 한 줄 15픽셀 비침, 부드러운 필터는 옅은 줄). 맵마다 수십 개라 기존 `scenemap.Order`로 충분
- `internal/scenemap/plan.go`: `Plan.Levels`(`Level`: `Lift`·`Flat`·`Solid`·`Tops`), `Plan.Pieces`, `blocks`가 윗면을 높이별 층으로·옆면만 조각으로(키 높이는 발치 땅), `Draw.Clip`(옆면 입술). `Build`가 땅마다 따로 정렬
- `internal/gui/field_scene.go`·`field.go`·`field_render.go`·`editor.go`: `sceneLevel`(윗면 그림·그림자 층), `drawSceneLevels`, `castShadow`가 높이별 그림자 층에, `drawItem.level`·`tops`(윗면에 가린 사람의 반투명 표시). `raisedShadows`·`drawRaisedShadow`(칸마다 그림자 조각) 삭제. `cmd/_scene/static/viewer.js`가 층을 그림
- 확인: 8장 벼랑 장면에서 입체 조각 4,141 → 436, 프레임당 GPU 명령 530 → 23, 같은 재생의 CPU 시간 약 절반 이하. 2·4·5·8장 언덕 장면을 바꾸기 전과 픽셀 비교 — 5장 같음, 8장 벼랑 위 화로·덤불 밑단이 앞 칸 윗면에 잘리던 것이 온전히 보임, 4장 윗면 풀 장식이 나무 그림자 아래로 들어감, 2장은 밤 조명 합성 순서 차이(1~2단계 색)뿐
- 결정: 높은 땅 뒤쪽(NW·NE) 가장자리가 떨어지는 곳에 긋던 1px 테두리 선(`scene.json` `heights.2.rim` `#4a3a25`)을 없앤다 · 이유: 선 있음·없음 비교(5장 관문, 2장 언덕 진영 밤 — https://claude.ai/artifact/WQ9JQNkz1JjHazvN1En8eb) 뒤 사용자 "선 없애죠"
- `internal/scenemap`: `Draw.Lines`·`DrawLines`, `Heights.Rim`, `height`의 rim 반환 삭제, `blocks`는 앞쪽 두 면만 봄. `internal/gui/field_scene.go` `drawPlan`의 선 긋기, `cmd/_scene/static/viewer.js`의 `lines` 삭제. `assets/graphics/scene.json`에서 `rim`

## 2026-10-30 장수 합류 패, 무기·병종에 따른 외형, 인수와 승급 연출

- 결정: 전투 유닛 그림을 병종·무기가 바뀔 때마다 다시 고른다 · 이유: 처음 그릴 때 고른 그림을 계속 써서 출진 준비 때 검으로 바꾼 조운이 창 조운으로, 전투 중 노병으로 승급한 간옹이 궁병으로 남음 — 사용자 "검을 장착시켜도 조형이 바뀌지 않는데", "간옹이 노병으로 승급했을때 안바뀌는 것도 같은 문제인가?"
- `internal/gui/view.go` `syncUnit`, `player.go` `unitVis.look`; `look_test.go` `TestBattleUnitTakesItsNewLookWhenItsWeaponOrClassChanges`
- 결정: 승급 아이템 이름을 승급서에서 인수(관인과 인끈)로, 아이콘을 거북 손잡이 청동 관인과 청록 인끈 도트로 — 사용자 "승급서는... 인수, 도장으로 하고, 인수 도트를 찍어죠". 그림 6안 중 머리·인장·술이 가장 읽히는 안
- `assets/data/items.json`(`promote_*` 이름·설명·`Icon: insu`), `tools/spritetool/assets/ver5-ui`(`item_insu`, `sources/item_insu.png`), `internal/gui/party.go` 거름 「인수」, `docs/data-item.md`·`logic-campaign.md`·`presentation-explore.md`
- 결정: 승급 연출은 인수가 머리 위로 떠오름 → 하얗게 변하며 금빛 고리 두 겹과 알갱이가 발밑으로 모임 → 화면 번쩍임 → 새 병종 그림으로 바뀌며 금빛 기둥·솟는 줄기·퍼지는 고리 → 흰빛이 빠짐 → 승급 창(옛 모습 → 새 모습, 새 병종 설명, 이동·사거리, 능력치 전후와 차이, 익힐 수 있는 특성). 효과는 벡터가 아니라 아이소 픽셀 격자로 — 사용자 "승급시 효과도 벡터가 아니라 아이소 픽셀로 해죠"
- 거절: 빛기둥을 더하기 합성으로 — 풀밭 위에서 연두색이 됨. 기둥만 보통 합성
- `tools/spritetool/assets/ver5-fx`(`promote_gather`·`promote`·`promote_mote`, `seed.py`), `internal/gui/effects.go`(`insu`·`promote_gather`·`promote` 효과, 모이는 입자 `particle.in`), `player.go` `promotion`·`unitVis.bleach`, `field.go` 흰 실루엣, `windows.go` `promotionWindow`, `game.go` `promotionUp`, `uidemo_promotion.go`
- 보류: 전용 도트가 있는 장수(유비·관우·장비·조운·여포·조조·원소·원술·손견)는 승급해도 같은 그림. 병종별 장수 도트는 나중에 — 사용자 "병종별 도트는 하긴 해야 하는데 나중에"
- 결정: 스토리에서 장수가 합류하면 획득 창에 장수 패(수묵 초상, 이름, 병종·레벨, 특성, 붉은 「새 장수」 띠)를 아이템보다 먼저 세우고, 장수만이면 제목을 「합 류」로. 패를 누르면 장수 창(초상, 열전, 능력치, 특성) — 사용자 "장수가 새로 추가되었을떄, 그 장수를 얻었다는걸, 아이템 얻듯이 해죠". 장면 넘기기는 다른 창처럼 이 패에서 멈춘다
- `internal/gui/acquire.go`(`gain.officer`, `officerCard`, `officerWindow`, `joined`), `acquire_test.go` `TestStoryJoinOpensAcquire`, `scene_skip_test.go`(4장 간옹 패에서 멈춤), `uidemo_join.go`
- 결정: 이야기 중 획득·합류 창이 뜨면 대화창을 닫고, 확인을 누르면 새 대화창으로 다음 대사가 이어진다. 장수 창은 열전(약전)·전투력·열전 능력치(통솔~매력)·특성과 그 설명을 보인다 — 사용자 "합류가 대화창 끝나고, 대화창 닫긴 상태에서 나오는 식으로는 안되나? 그리고 합류창 끝으면 대화 이어서 가고", "전투력만이 아니라, 열전, 특성도 봤으면 해"
- `internal/gui/scenario.go`(`g.held` 동안 대화창을 그리지 않음), `acquire.go` `officerWindow`(760 폭)
- 확인: `go run ./cmd/_uidemo-vm -ui promotion` (reports/uidemo/promotion.mp4), `-ui join` (reports/uidemo/join.mp4)
- 결정: 인수를 병종마다 두지 않고 중급 인수(`insu_mid`, 1차 승급)·상급 인수(`insu_high`, 2차 승급) 둘로. 갈래가 둘 이상이면 쓸 때 병종 카드(새 모습·설명·이동·사거리·능력치 변화)를 나란히 띄워 고르고, 하나면 바로 승급 — 사용자 "중급인수, 상급인수 이렇게 인수는 두종류로 하고, 선택해야하면 인수 쓸때 선택할 수 있게". 이전엔 궁기병·장창병·전차대·노기병·발석거·권사·권성 인수가 없어 그 갈래로 갈 수 없었음
- `content.Item.Tier`(옛 `Class` 대신), `core.Command.Option`이 고른 병종, `LegalActions`가 병종마다 명령 하나, `promote`가 `Tier`와 `Promotes`를 확인. `internal/gui/command.go` 단계 `branch`, `windows.go` `branches`·`drawBranches`·`gainColor`(내려간 능력치는 빨강), `game.go` `promotionBetween`, `uidemo_branch.go`; `look_test.go` `TestInsuOffersEachClassAndThePickDecides`; `assets/data/items.json`, `internal/testdata/mini/items.json`, `docs/data-item.md`, `assets/data/README.md`


## 2026-10-30 승급 보너스는 한 번에 +2 하나·+1 셋

- 결정: 상위 병종 `Bonus`를 바로 아래 병종에서 승급마다 한 수치 +2, 세 수치 +1(합계 +5)만 붙여 다시 정한다. 깎는 값은 없앤다. 1단계 병종(경보병·경기병·궁병·서생·적병·무도가)은 그대로 · 이유: 사용자 "지금 승급하니까 너무 쌔지는거같아", "+1, 많아야 +2 정도 하는게 적정", "깍는건 그냥 없애자". 능력치 항 `400/(140−능력치)`가 90에서 8, 99에서 9.8뿐이라 병종 보너스가 전투 수치를 정했고, 1차 승급이 병력 +28~33%(레벨 7~8개), 2차까지면 승급 안 한 장수의 1.6배였음(옛 목표 2단계 +10%·3단계 +20%의 2~3배). 같은 장수끼리 일반 공격으로 쓰러뜨리는 타수가 근위병 유비 8.2대(경보병 4.3대) → 수정안 5.1대. 같은 병종끼리의 타수는 레벨과 상관없음(병력·공방 차·레벨 항이 모두 `레벨+10`에 비례)
- 붙는 값: 중보병·근위병 방+2 공·사·병+1 / 장창병·전차대 공+2 방·순·병+1 / 중기병 공+2 방·사·병+1 / 친위대 공+2 방·순·병+1 / 궁기병 순+2 정·사·병+1 / 노기병 순+2 공·방·병+1 / 노병 공+2 방·순·병+1 / 연노병 공+2 순·사·병+1 / 발석거 사+2 공·방·병+1 / 참모·군사 정+2 순·사·병+1 / 방술사·선술사 정+2 방·사·병+1 / 흉적 사+2 공·순·병+1 / 의적 사+2 공·방·병+1 / 권사 순+2 공·사·병+1 / 권성 순+2 공·방·병+1
- `assets/data/classes.json` `Bonus` 19개 병종
- 확인: `cmd/_balance` B04·B08·B09·B10 rush·ai 5판씩 바꾸기 전과 같음(이때는 유비·관우·장비만 출전 — 합류 장수 전부로 다시 잰 값은 아래 「밸런스 측정은 합류한 장수 전부로」). 아군 승급은 측정에 들어가지 않음
- 보류: 병력은 보너스가 커서 +1이 +3~4%뿐 — 승급 체감이 약하면 병력만 +3으로 올리는 안

## 2026-10-30 밸런스 측정은 합류한 장수 전부로

- 결정: `cmd/_balance`가 그 판 전투 전까지 합류한 장수 전부(시작 명단 + 스토리 `join` 노드, 필수 출전 먼저, 스테이지 `Max`까지)를 스테이지 레벨로 내보낸다. `-roster` 플래그 삭제 · 이유: 사용자 "측정도구는 출전할 수 있는, 레벨 높은 모든 장수 나가는걸로 하자". 이전엔 시작 명단(유비·관우·장비)만 나가 간옹·번궁·조운을 손으로 `-roster`에 적어야 했고, 빠뜨리면 B09·B10이 0/5로 나옴
- `cmd/_balance/main.go` `sortie`, `docs/stage_lv_balance.md` 4절, `.claude/skills/stage-debug/SKILL.md`
- 확인(5 시드 rush·ai): B04 4/5·5/5, B05 3/5·5/5, B06 5/5·5/5, B07 0/5·5/5, B08 4/5·5/5, B09 0/5·5/5, B10 2/5·3/5

## 2026-10-30 적은 15·30레벨이면 승급한 병종으로 배치

- 결정: 적 유닛은 배치될 때 레벨이 15·30 이상이면 그만큼 승급한 병종으로 나온다. 갈래는 `Promotes`의 첫 병종(무기가 안 바뀌는 쪽: 중보병·중기병·노병·참모·흉적·권사, 다음 근위병·친위대·연노병·군사·의적·권성). 스폰 `Class`도 거기서 승급. 동맹군은 그대로 · 이유: 사용자 "적은 lv 15, 30넘으면 승급한 채로 배치되어야해"
- `internal/core/engine.go` `spawn`·`promotedAt`, `docs/logic-growth.md` 4절, `docs/data-scenario-node.md` 스폰 `Class`
- 확인(5 시드 rush·ai): B08 4/5·5/5(Lv14, 변화 없음), B09 0/5·5/5 → 0/5·3/5, B10 2/5·3/5 → 0/5·3/5. B09 적은 중기병·중보병·노병·참모로, 장창병은 이미 1단계라 그대로
- 남은 일: 지금 스토리·상점 어디에도 인수(`insu_mid`·`insu_high`)를 주는 곳이 없어 아군은 B09부터 승급한 적을 승급 없이 상대함

## 2026-10-31 후반 장수 6명의 계열별 전투 도트, 사마의 죽간·주유와 육손 보검

- 결정: 제갈량·사마의·주유·육손(서생→참모→군사), 황충(궁병→노병→연노병), 여몽(경보병→중보병→근위병)이 계열 3단계마다 전용 전투 도트를 갖는다. `Look.Sprites`가 있으니 이 계열로만 승급한다. 머리는 비전투 도트와 같은 삼국지14 외형, 진영색은 몸 일부(서생 바지, 도포 안 저고리)에 남긴다 · 이유: 사용자 "전투 조형 만들어죠 … 전투조형이 있으면 계열이 정해져", 계열은 사용자가 고름
- 결정: 제갈량은 세 단계 모두 백우선을 든다(서생의 죽간·군사의 여의 대신) · 이유: 사용자 "제갈량도 서생 군사일때도 백우선으로 해죠"
- 결정: 사마의는 죽간(`bamboo_slips`, 부채 계열, 죽선과 같은 수치, 아이콘 `item_scroll`)을 들고 세 단계 모두 죽간을 펼쳐 책략을 쓴다. 주유·육손은 보검(`treasure_sword`, 검, 공격+1·정신+1, 비매품)을 들고 칼끝을 내지르며 책략을 쓰며, 서생 계열이 검을 장착하도록 특기 `scholar_general`(유장, `wield:sword`)을 갖는다 · 이유: 사용자 "사마의는 죽간, 주유와 육손은 검으로 해죠. 검 중에서 보검."
- `assets/data/characters_story.json`, `equipment.json`, `traits.json`, `assets/sprites/<hero>[_<class>].spr` 18개, `internal/sprite/testdata/units/` golden
- `tools/doteditor/tools/mounted_kits/story_cast.py`(장수 키트), `staff_officer.py`(참모 3D 키트: 몸·손에 든 물건을 바꿔 끼움), `story_heads.py`(관모·깃털 투구 머리, S·W·N 방향 추가, `civ3d.py`도 사용 — 비전투 시트는 바이트 단위로 그대로)
- `tools/spritetool/assets/ver5-ui/settings.json`·`pixels.json`·`sources/item_treasure_sword.png`, `assets/graphics/ui/ui.{png,json}`: 보검 아이콘(codex 그림 → 도트 변환)

## 2026-11-01 연격 두 번째 타격 ×0.5, 상급 보병 순발 +1~2, 번궁 민첩 88

- 결정: 연격의 두 번째 타격 피해를 ×0.7에서 ×0.5로 낮춘다(`DoubleShare`) · 이유: 사용자 "두번째 타격일때 0.5 … 이런식으로 알았는데", "연격 두 번째 타격 0.5". 순발이 명중·연격에 함께 들어가 순발 보너스 1점이 다른 능력치 2.5점 몫(같은 능력치 1:1 교환비 +11.9%)이었음
- 결정: 보병 계열 상급 병종의 순발 보너스를 올린다 — 중보병 7→8, 장창병 8→9, 근위병 7→9, 전차대 9→10. 경보병은 7 그대로 · 이유: 사용자 "보병에 순발력 가산을 더 줘야 겠다", "A안 해주고". 보병 계열만 세 단계 내내 순발 7이라 공격·방어 상승이 서로 상쇄되는 동안 기병과의 차가 순발로만 벌어져, 관우/유비 교환비가 1·2·3차 1.29·1.30·1.40으로 커졌음 → 1.29·1.19·1.16. 초반엔 비정규군(적병·무도가)이 세고 상급에선 정규군이 따라잡는 방향
- 결정: 번궁 민첩 62→88 · 이유: 사용자 "번궁 민첩 88로 올려죠". 무도가 1단계에서 순발이 장비(경기병)와 비슷해짐(Lv14 448 대 440)
- `assets/data/game.json` `DoubleShare`, `assets/data/classes.json` `Bonus`(중보병·장창병·근위병·전차대), `assets/data/characters_story.json` `fangong.Stats`, `docs/logic-combat.md`·`docs/balance-battle.md` 연타 배율
- 확인(`cmd/_balance` 5 시드, 바꾸기 전 → 후): rush B03 4→3, B04 4→3, B05 3→2, B06 5→3, 나머지 같음(B07·B09·B10 0/5). ai B01~B08 모두 5/5 그대로, B09 0/5 그대로, B10 3/5→4/5. 연격 피해가 줄어 아군 장수의 일방적인 연격 이득이 작아진 만큼 막 돌진하는 플레이가 조금 어려워짐
- 보류: 무도가·적병 계열은 상급에서도 1·2위(같은 단계 근위병 대비 권성 1.69·의적 1.37) — 상급 승급 때 순발 상승폭을 줄이는 안. 연격 기울기 `Double.Per` 30→20 안

## 2026-11-01 거록은 숲길의 성을 지나 동남쪽 성으로 우회하면 이긴다(시안)

- 결정: 거록(B09) 승리를 "유비가 동남쪽 끝의 성(19,15)에 들어선다"로 바꾸고, "장합을 물리친다"를 부목표로 더해 중급 인수 1을 준다 · 이유: 사용자 "그 성을 통과해서 더 남쪽, 즉 동남쪽, 화면적으로 거의 제일 밑에 있는 성에 들어가는거야", "장합을 물리치면 보조목표, 보조목표 달성하면 중급 인수". 판 레벨 15라 적은 모두 승급해 나오는데 아군은 인수를 얻을 곳이 없었음(rush·ai 0/5)
- 결정: 남쪽 숲길이 벼랑을 빠져나오는 곳(12,13)에 성 한 칸을 두고 숲길 궁병과 보병 둘(`recruit`)이 지킨다(`fort`, 제자리 수비). 가운데 벼랑 산 8개(10~11, 9~12)와 그 동쪽 산 3개(15~16, 10~11)를 남서쪽으로 휘는 산줄기(12~15,12)·(15,11)로 이어, 가운데에서 남쪽으로 바로 내려가는 길을 막는다. 남쪽 길은 숲길 성을 지나야 들어가고 동쪽(장합 쪽)으로만 열려 있다 · 이유: 사용자 "남서쪽의 성을 돌파해 … 우회루트가 만들어지잖아"
- 결정: 원소군은 유비가 길목(구역 2)에 들거나 안량과 맞붙으면(`adjacent:liubei:yanliang`) 총공격(옛 2턴 고정에서 바꿈)으로 에워싸고, 유비가 숲길 성을 지나면(구역 3) 장합이 우회를 알아채고 전군이 공격한다(`bypass`). 장합 4턴 출격은 그대로 · 이유: 사용자 "유비가 안량을 공격하면 돌격, 또는 … 안량과 장합 사이의 위치에 이동하면 공격 … 포위하려고 했는데 어그러지는 구도", "남서쪽 성을 유비가 지나면 장합이나 이런 애들이 '유비가 우회한다'라는걸 알아차려서, 그때부터 공격태세"
- 결정: 성은 한 칸씩만 둔다 · 이유: 사용자 "성체 뭐야 … 따닥따닥 붙이는거 하지 말라고했지? 성은 1개만 둬"(처음엔 2×2로 붙였음)
- `assets/scenario/hero/maps/map09.json` 성 (12,13)·(19,15), 산 (12~15,12)·(15,11), `assets/scenario/hero/stage09.json` `Victory`·`Sub`·`Areas` 1~3·`Enemies`(fort)·`Events`(all-out 조건, bypass)
- 확인: `cmd/_balance` ai 0/5 — 측정용 AI가 유비를 가운데 길목으로 앞세워 3턴에 퇴각시킴. 숲길로 도는 플레이는 재지 못함
- 남은 일: `docs/fullstory.md` 거록 단락, 유비 개전 대사, 장합 우회 대사 확정, 인수 받는 장면

## 2026-11-01 동탁 추격전의 하후돈 대 여포 일기토 삭제

- 결정: B07의 일기토 `bianshui-xiahoudun-lubu`(하후돈이 밀려 퇴각)를 없앤다 · 이유: 사용자 "하후돈은 후퇴 안하고 싸워야지 스토리에 맞을꺼야", "하후돈 여포 일기토는 없(애자)". 7장 S#7에서 관우가 "맨 끝은 하후 장군이 지켰소" 하는데 일기토에서는 하후돈이 먼저 물러났고, 대사의 "애꾸"는 아직 눈을 잃기 전(fullstory 1310행)이라 맞지 않았음
- `assets/scenario/hero/stage07.json` `Duels`
- 확인: `cmd/_balance -stage B07 -player ai` 5/5

## 2026-11-01 아군 AI는 목적지로 가는 길을 적이 적은 쪽으로 고른다

- 결정: 승리 목표가 유닛을 어느 구역으로 보낼 때(`at:`), 아군 AI는 가장 짧은 길 대신 "걸음 ÷ 이동력 + 길 근처 적 수 × 0.5턴"이 가장 적은 길을 따른다. 길 근처는 길에서 4칸 안, 제자리를 지키는(`hold`) 적은 1칸 안. 후보는 최단 길과 적 근처 칸에 1·2·4·8배 가산을 준 길 · 이유: 사용자 "이동경로를 탐색할때, 해당 경로에 존재하는 적의 수를 세도록", "0.5 정도로 해보고". 거록에서 유비가 가운데 길목(약 20칸, 적 10여)으로 들어가 포위돼 쓰러졌음. `cmd/_routesim`(임시): 빈 초원·폭 3 길에서 Lv15 출전 다섯이 23칸 가는 데 덤비는 적은 하나당 0.5~0.9라운드, 길을 막고 지키는 적은 0.65라운드 늦추고, 3칸 비켜 지키는 적은 늦추지 않았음
- `internal/ai/route.go` `goalRoute`·`RouteEnemyTurns`, `internal/ai/ai.go` `walkingFromWith`, `internal/ai/eval.go` `chooseEval`, `cmd/_routesim`(임시)
- 확인(`cmd/_balance` ai 10판, 전 → 후): B04 10/10 그대로, B07 10/10 그대로, B09 0/10 그대로(라운드 3.1 → 4.8~5.1). 거록에서 유비는 이제 남쪽 숲길로 가지만, 숲길 들머리(9,10)가 가운데 길목에서 2~3칸이라 길목의 고람·창병(`react`)이 나와 3~4턴에 쓰러뜨림

## 2026-11-01 목적지로 가는 장수를 나머지가 따라가며 길을 연다, 거록 길목 군사는 제자리

- 결정: 승리 목표가 한 유닛을 구역으로 보낼 때(`at:`), 나머지 아군 AI는 그 유닛이 갈 길 중 이동 두 번 거리 안의 칸으로 따라붙고(칸마다 내 가치 × 0.2), 그 구간 근처의 적을 두 배로 노린다 · 이유: 사용자 "유비가 왜 병력들과 함께 가지 않지?", "유비의 이동을 돕도록 유비를 쫓아가며, 길목의 적을 제거하는걸로". 거록에서 유비 혼자 숲길로 내려가 길목 군사에게 쓰러졌음
- 결정: 거록 길목의 창병·궁병(`pikes`)과 고람을 `react`에서 `hold`로 · 이유: 사용자 "길목 군사를 hold로 바꾸는건 해야하고"
- `internal/ai/route.go` `goalRoute`(길도 돌려줌)·`downhill`·`escort`, `internal/ai/eval.go` `escort`·`clear`·`escortPull`, `assets/scenario/hero/stage09.json` `Enemies`
- 확인(`cmd/_balance` ai 10판): B09 0/10 → 5/10(라운드 12.0, 유비가 숲길 성을 지나 동남쪽 성 옆까지 감. 진 판은 우회를 알아챈 장합 쪽 보병이 성 칸을 먼저 막음), B07 10/10 그대로, 나머지 판 바뀐 것 없음. rush는 이 AI를 쓰지 않아 그대로

## 2026-11-01 거록의 안량군은 북서쪽 숲에 숨은 매복, 제한 20턴

- 결정: 안량과 기병 셋은 처음엔 맵에 없고, 안량이 서 있던 북동쪽 가장자리(4~7, 1~3)를 숲으로 바꿔 거기 숨는다(구역 4). 아군이 가운데 길목(구역 2)에 들면 숲에서 나와 기습하고 장합이 앞뒤로 에워싼다(`ambush-sprung`, 플래그 `flag-julu-ambush-sprung`). 기습이 먼저 터지지 않은 채 아군이 숲에 먼저 들면 매복이 들켜 공격·방어 −20%로 3턴 동안 나오고 장합이 총공격을 명한다(`ambush-found`, 플래그 `flag-julu-ambush-found`). 유비가 숲길 성을 지나면(구역 3) 안량군도 나와 쫓는다. 옛 `all-out`(안량과 맞붙거나 길목) 삭제 · 이유: 사용자 "안량은 장합, 봉기의 작전에 의해 포위할 작정으로", "안량의 군대를 매복으로 치고 … 지금 안량 있는 곳을 숲으로 해. 그리고 안량군은 처음에는 없어", "유비군이 안량군이 있는 숲에 먼저 간다? 그러면 매복이 들켰구나 … 공격력/방어력 디버프", "장비와 안량 일기토가 있는데 안량이 없네. 하면서 유저가 추리하는거야"
- 결정: 제한 턴 15 → 20 · 이유: 사용자 "제한 턴수는 20으로 좀 넉넉히"
- 대사: 개전 장합·유비, 매복 기습 안량·장합·심배, 매복 들킴 안량·장합 — 사용자 "대사는 좋네"
- 확인(rush, `cmd/_routesim -trace B09 -rush`): 2턴에 길목 기습 대사가 나오고 들킴 대사는 나오지 않음(처음엔 둘 다 나와 들킴 쪽을 기습 플래그로 막음). rush 0/10
- `assets/scenario/hero/maps/map09.json` 숲 (4~7, 1~3), `assets/scenario/hero/stage09.json` `TurnLimit`·`Enemies`(안량군 뺌)·`Areas` 4·`Events`
- 확인(`cmd/_balance` ai 10판): 7/10, 평균 11라운드. 측정 AI는 숲길로 우회해 매복이 터지기 전에 지나가고, 안량군은 우회 뒤에 숲에서 나와 뒤쫓음(시드 1: 6턴 우회, 8턴 승리)

## 2026-11-01 유비 고유 특성 넷: 의협·도술·인덕·호운
- 결정: 옛 의협(잃은 병력 10%)을 없애고 양생(최대 병력 10% 회복)을 의협으로, 인덕(인접 아군 회복)을 도술로, 용인술(부관 섞을 때 매력 +20)을 인덕으로 이름을 바꾸고, 보급은 유비 목록에서 뺌(간옹·군량낭은 그대로) · 이유: 사용자 "의협 없애고, 양생을 의협으로… 보급 없애고. 용인술을 인덕으로, 인덕을 도술로"
- `assets/data/traits.json`: `chivalry`(옛 의협) 삭제, `vitality` → `chivalry`(의협), `benevolence` → `taoism`(도술), `employment` → `benevolence`(인덕, 선행 도술) — id를 이름과 맞춤
- `assets/data/characters.json`: 유비 `Learn` 6 → 4 (의협·도술·인덕·호운)
- `docs/logic-traits.md`·`logic-growth.md`·`logic-combat.md`, `internal/core/formation.go`·`core_test.go` 주석, `cmd/_traitsim/main.go`: 새 이름·id로

## 2026-11-01 유비는 도술 대신 독려를 배우고, 아군은 장신구를 차지 않고 시작한다
- 결정: 유비 고유 특성 도술 → 독려(인덕의 선행도 독려로), 시작 장수의 장신구는 모두 창고로 · 이유: 사용자 "도술 특성 빼고 독려 특성 주자. 병법입문 등, 초기에 보조구는 다 장착 안한 걸로"
- `internal/content/content.go`: `Campaign.Warehouse`(처음 창고) 추가, `validate.go`가 장비 id 검사, `internal/core/engine.go` `begin`이 창고에 옮겨 담음 — 시작 장비를 차지 않은 채 갖고 시작하게
- `assets/data/characters.json`: 유비 `Learn` 의협·독려·인덕·호운, 유비·관우·장비·간옹 `Equipment`에서 장신구(병법입문·군마·군마·약낭) 뺌
- `assets/data/traits.json`: `benevolence`(인덕) `Requires` taoism → exhort (도술은 정의만 남음)
- `assets/scenario/hero/scenario.json`: `Warehouse` 병법입문 1·군마 2
- `assets/scenario/hero/story04.json`·`assets/scenes/ch04.json`: 간옹 합류 뒤 `c04-c7` grant 약낭(창고로) — 간옹이 가져온 약낭은 차지 않은 채 들어옴
- `docs/data-scenario-node.md`·`docs/logic-campaign.md`: `Warehouse` 설명
- 확인: 새 게임 창고 {병법입문 1, 군마 2}, 유비 철검·가죽갑옷, 관우 철창·가죽갑옷. core·content(다른 세션 임시 파일의 순수성 시험 제외)·gui·ai·session 시험 통과

## 2026-11-01 11·12장을 게임에 넣음: 진진의 사자 길, 북평의 손건, 태사자와 북해 전투, 북해성, 불탄 마을, 서주 전투
- 결정: `plan/ch11_12` 시안(장면·대사·전투맵)을 그대로 게임 데이터로 · 이유: 사용자 "계교, 서주까지 다 반영하자"
- `assets/scenario/hero/story11.json`: S#2 공손찬의 막사(`c11-envoy`~, 인수 `grant-c11-insu`), 해설 화친, S#3 북평(`c11-beiping`~), 탐험 `explore11`, S#4 북해로 가는 길(`c11-road`~), 전투 B11
- `assets/scenario/hero/story12.json`(새 장) · `scenario.json` `Chapters` 12: 북해성 문 앞(`c12-start`, 태사자 부목표면 인수 `grant-c12-taishici`), 탐험 `explore12`, 불탄 마을(`c12-village`~), 전투 B12
- `assets/scenario/hero/explore11.json`(북평성: S_xindu, 궁병 군관·무술 사범·공손찬의 막료·손건), `explore12.json`(북해성: S_beihai, 공융·손건·피난민·상인·대장장이)
- `assets/scenario/hero/stage11.json`·`maps/map11.json`(북해 16×15, 보상 콩 8·보리 4·술 4·1500), `stage12.json`·`maps/map12.json`(서주 24×24, 제갈현 부목표 보상 중급 인수, 보상 2000)
- `stage12.json` 조정: 조인 증원 4턴 → 5턴, 서주병 하나를 서문 문간 (17,20)에 — 다른 세션의 특성·병종 변경 뒤 AI 6/10이던 것이, 조인이 서문으로 곧장 드는 판을 막아 19/20(`cmd/_balance -player ai`, 시드 1~20). B11은 10/10, 평균 5.1라운드
- `assets/data/characters_story.json`: 태사자·관해·우금·제갈현 추가, 진진을 원소의 사자(문관, 학자)로
- `assets/scenes/ch11.json`(`c11-envoy`·`c11-beiping`·`c11-road`), `ch12.json`(`c12-start`·`c12-village`): 시안 배치에서 공손찬 자리를 화로 앞 (1,1) → (2,1)로(불꽃이 머리에 겹침), 탁자를 지나는 걸음을 빼고 그 자리에서 칼을 뽑음, 손건의 읍(그 시트에 없는 동작) 뺌, 태사자·정찰병은 무대 밖에서 등장
- `assets/graphics/maps/S_beihai.json`·`S_xuzhou_ruin.json`·`S_field_road.json` 추가(`index.json` maps), `S_castle_out.json` 해자 앞 덤불 다섯 삭제(4장 팽성 장면도 같은 맵)
- `internal/core/campaign_content_test.go`: 캠페인이 B12까지, 부목표 플래그 셋 확인, 나중에 합류하는 일기토 장수는 명단에 넣고 시험
- `docs/fullstory.md`: 11·12장 [구현] 표시, 조인 5턴·서문 문지기
- 확인: core·content(순수성 시험 제외)·gui·ai·session·cli 시험 통과, 장면 넷 게임 캡처(`reports/uidemo/c11env2`, `c11-beiping`, `c11-road`, `c12-start`, `c12-village`)
- 남은 것: 태사자·관해·우금·제갈현 초상과 전투 도트(지금은 병종 시트), 손건 비전투 도트, 탐험 속 장비·간옹 등 일행 대사

## 2026-11-01 서주까지의 날짜를 뺌
- `assets/scenario/hero/story12.json` `c12-v1`: "내려온 지 사흘" → "남쪽으로 내려가 서주 땅에 들어서자", `explore12.json` 손건: "서주까지는 사흘 길" → "청주만 지나면 바로 서주입니다" — 북해에서 서주성까지는 사흘로 갈 수 없는 거리라, 날짜 대신 땅 이름으로 · 이유: 사용자 "날짜 관련된거 없애죠"

## 2026-11-01 고순의 고유 특성: 함진·군율·돌파
- `assets/data/characters_story.json` 고순 `Learn`: 함진(`break_line`)·군율(`discipline`)·돌파(`breakthrough`), `docs/logic-traits.md` 표에 고순 — 13장에 합류할 고순의 몫. 함진은 혼자 싸울 때 약해(시뮬레이션 경보병 1:1 61.7%, 돌파 71.7%) 돌파로 이어 치고, 군율은 엄한 군기 · 이유: 사용자 "고순은 일당백, 엄명, 철벽 빼고 돌파를 주자"

## 2026-11-04 13장 소패의 손님 구현
- `docs/fullstory.md` 13장 S#1~S#7과 태산 전투, `assets/scenario/hero/story13.json`·`explore13.json`·`stage13.json`·`maps/map13.json`(`tools/mapgen/layouts/hero/map13.txt`), `assets/scenes/ch13.json`, `scenario.json` 13장 — 제갈현의 선물, 서주 관청 서신 논쟁, 조조 철수와 조표 반발, 소패, 조운 귀환, 소패 소문, 태산(장패·손관, 우리의 백성 셋, 일기토 관우-장패·고순-손관), 번아 합류.
- 엔진: 이야기 노드 `leave`(`internal/core/engine.go` `dismiss`, 처음 장비는 함께 떠나고 입힌 장비는 창고로), 장면 배역 `If`(`internal/scenes`, `internal/gui/scene.go`). 문서 data-scenario-node.md·presentation-scene.md.
- 데이터: 진등·허탐·손관·피난 상인·약방 아낙, 손건·고순 정식 합류, 진영 `taishan`, 틀 `troop_bandit`. 장면 맵 S_xuzhou_gate·S_xuzhou_hall·S_xiaopei_office·S_xiaopei(`tools/scene_maps/*.py`), 문관 색 시트 7장(`tools/doteditor/tools/cast_robes.py`), 아이 시트 `child_boy`·`child_girl_noncombat`.
- 서주 관청 대청을 수수하게: 붉은 휘장·옻칠 벽·붉은 기둥·금 병풍·금 단·붉은 깔개를 팔레트만 바꾼 `curtain_slate_*`·`wall_umber_*`·`pillar_umber`·`screen_paper`·`dais_plain`·`floor_mat`(땅 글자 `M`)으로(`assets_candidate/tools/plain_hall_props.py`) · 이유: 사용자 "빨간색에 황색에 너무 화려해서 왕성같아. 팔레트 스왑으로 좀 수수하게".
- 초상 9장 연결: 미축·미방·번아·장패·조표, 새로 진등·허탐·제갈현·손관. 미방은 덜 미형인 A안에 손만 어른 손으로, 미축·번아·조표는 좌우 반전 · 이유: 사용자 "미방 얼굴이 너무 미형", "손이 너무 애기 같아". 미축 열전에서 누이 이야기를 뺌 · 이유: 사용자 "누이를 바친다… 최근 시대에 너무 불편".
- 제갈현의 선물 병법입문 → 『삼략』(`sanlue`, 화계·수계·지계 확산, "장량이 하비에서 노인에게 얻었다는 병법서") · 이유: 사용자가 확산 책을 원함, 이름은 장량의 『태공병법』→『삼략』.
- `tools/spritetool/assets/ver5-ui/settings.json`·`pixels.json`·`sources/item_baima.png`·`item_sanlue.png`, `equipment.json` `Icon`: 절영은 이미 그려 둔 검은 말 `jueying`으로, 백마는 흰 말 `baima`(붉은 굴레), 삼략은 남색 끈의 죽간 세 두루마리 `sanlue` — 세 말이 모두 갈색 군마 아이콘이었다 · 이유: 사용자 "절영이니 백마니 아이콘, 색깔이 그 제대로 색이 아니라".

## 2026-11-08 B01 탁군 전투: 적 여섯
- `assets/scenario/hero/stage01.json`: 적 10 → 6. 추격조 (9,4), 정원지 뒤 (8,1), 길가 react (13,7)·(11,4)를 뺌. 남은 것: 등무·추격 졸개 (7,4)·(6,4), 정원지·뒤 졸개 (7,0)·(6,1), 길가 react (12,6)·(4,4). 개전 연출(상인이 쫓기고 형제가 나서는 컷신)은 원래대로 둠. 상인이 길 끝에서 뛰어 내려오고 황건이 나중에 나타나는 연출을 넣었다가 사용자 요청으로 되돌림 — 사용자 "적이 너무 많다, 반으로", 이어 "개전 애니메이션은 원래대로, 적은 여섯".
- `tools/mapgen/layouts/hero/stage01.txt` 다시 뽑음, `docs/fullstory.md` B01 맵·세력을 맞춤.

## 2026-11-11 거록 안량 일기토 부목표에도 중급 인수
- 결정: B09 부목표 "장비가 안량을 일기토로 물리친다"에 중급 인수 1을 더한다(`flag-julu-clear`는 그대로). 장합 부목표의 중급 인수 1과 합쳐 거록에서 인수 둘 · 이유: 사용자 "안량도 인수 주자". 일기토 부목표는 계교에 안량이 오지 않는 것 말고는 보상 화면에 받는 게 없었음
- `assets/scenario/hero/stage09.json` `Sub[duel].Reward`, `docs/fullstory.md` 거록 부목표

## 2026-11-14 16·17장 피드백: 장료 일기토, 하비 돌격, 허도 가는 길, 알현 계보, 허도 사람들
- `assets/scenario/hero/stage16.json`: 일기토 첫 두 마디를 "관우! 내 진작부터 너와 승부를 겨루고 싶었다!" / "장료, 나 또한 그러했다. 오너라!"로, 3턴 이벤트 `lu-sortie`(여포 외침 + 여포군 네 무리 `assault`), 허저 병종 `light_infantry` — 사용자 "장료가 갑자기 통성명하는 게 이상함, 전투2부터 나왔는데", "적들이 너무 가만히 있음, 3턴부터 적극적으로"
- `assets/scenario/hero/story16.json`·`assets/scenes/ch16.json`: 백문루 끝에 조조 "수고했네, 현덕 … 폐하를 알현하러 가세" / 유비 "예, 승상", 새 장면 `c16-march`(S_road, 조조·유비·관우·장비 뒤로 위병 열둘이 2열 종대로 걸어 들어오고, 해설 "유비 일행은 조조와 함께 황제가 있는 수도, 허도로 향했다" 뒤 화면 밖으로 행군) — 사용자 "백문루 이후 바로 허도가 나오니 이상함"
- `assets/scenario/hero/story17.json`·`assets/scenes/ch17.json`: 알현을 헌제 "호오…… 유비라, 유씨군. 혹시 그대의 조상은 어떻게 되는가?" → "여봐라, 어서 가서 확인해 보거라!" → 신하 "예!"(걸어 나감) → 헌제 "주변에 종친이 없어 쓸쓸했는데" → 조조 "……" → 신하가 돌아와 연의 20회 계보를 말줄임 없이 다섯 창에. 동승 자리 (4,3)→(3,3)(신하 길). 헌제 "유우의 아들 유화도, 유언의 아들 유장도"(사용자는 "유유"라 썼으나 유화의 아버지는 유우) — 사용자 "종정은~ 하니까 뭔지 잘 모르겠음", "그대의 조상은 뭐요? 가 아니라"
- `assets/data/characters_story.json`: `zongzheng` 이름 종정 → 신하. 허저 병종 `ruffian` → `light_infantry`, 갑옷 가죽갑옷, 산적 시트의 주황·황토(themeB·themeC)를 팔레트로 — 사용자 "허저가 산적 상태로 나오니 어색, 보병이되 산적 시절과 비슷한 색상". `stage15.json` 허저 병종도 같게(계열 검사)
- `assets/scenes/ch17.json` 유비의 저택(c17-dong1·c17-xuchu·c17-dong2): 동승·허저·유비가 (8,3)에서 곧게 들고 곧게 나감. 반 칸 `Via`(5.75,4.25)·(7.25,3.25)가 ㄷ자 길·옆걸음을 만들고, 장면 걸음은 칸마다 같은 시간을 쓰므로 0.25칸 걸음이 느렸다 빨라지는 가속처럼 보였다 — 사용자 "동승이 나갈 때 옆으로 걷듯, ㄷ자, 가속도가 이상함, 허저도"
- `assets/scenes/ch17.json` 조조의 저택(c17-ask): 맵 S_council(막사) → S_mansion2(3장 낙양 조조의 저택), 조조는 단 위, 유비는 깔개 길로 들어옴 — 사용자 "군대 진영처럼 됨, 낙양 시절 조조의 집이 더 어울림"
- `assets/scenes/ch17.json` 후원(c17-garden): "중강, 들여보내게" 뒤 허저가 먼저 길로 들어와 조조 앞 (2,4)에 SW로 막아 서고, 그 뒤 관우 (2,5)·장비 (3,5) — 사용자 "허저가 먼저 들어와서 조조 앞에, 들여보내 주지만 경호하겠다는 듯". 새 정자 맵은 시안만(https://claude.ai/artifact/6nvJHi25Cd2NJzfJavYEhq), 승낙 전
- `assets/scenario/hero/explore17.json`: 궁문·저택·관청 막는 말을 병사가 화자로. 유비 저택 안에는 하인·관우·장비만, 간옹(주점 앞)·손건(관청 앞)·미축·미방(장터)·번궁(궁성 담 아래)·〔고순〕은 거리로. 새 사람: 관리(조정은 승상부가 정함·동승·공융), 병사(원소의 역경 포위 → 함락 뒤 관도), 승상부 교관(허저의 호위 특성, 특성치로 특성 익힘), 대장장이(방천화극 요극), 주점 구석 손님 둘(거짓 중풍, 여백사 일가) — 사용자 "허도 NPC랑 대화할 게 너무 없음", "주점에 조조 뒷담화", "유비 저택에 사람이 너무 많음"
- `docs/fullstory.md` 16장·17장 해당 줄
- `tools/scene_maps/pond_deck.py`(새), `assets/graphics/maps/S_pond_deck.json`(새), `assets/graphics/index.json`(한 줄): 논영회 후원 새 장면 맵 — 못(게임 칸 u4~8, v0~3)에 반쯤 걸친 5×3 나무 마루(지붕·기둥·난간 없음), 가운데 술상, 마루 두 귀퉁이 등롱, 술 항아리, 마루 아래 화로, 남서 흙길, 매화·태호석, 바깥 숲은 S_garden의 먼 나무를 가져옴. `assets/scenes/ch17.json` c17-garden을 이 맵으로: 조조 (3,2) SE·유비 (5,2) NW 앉음, 시종 (1,3), "들여보내게" 뒤 허저가 길로 먼저 들어와 (3,3)에서 SW로 조조 앞을 막고 관우 (3,4)·장비 (2,4). 천둥 비트 그대로 — 사용자가 시안 B안(https://claude.ai/artifact/6nvJHi25Cd2NJzfJavYEhq)을 고름. S_garden은 다른 세션이 고치는 중이라 그대로 둠
- 후원 마루를 지붕 없는 정자로 다시(사용자: frame-0690 "어색함", 한 단 높은 기단·널마루·나무 난간·계단 한 곳만 뚫림): `assets_candidate/tools/gen_pixel_pavilion.py`(새, pixel-iso-kit) — `pdeck_{04,08,12}_{0..2}` 화강암 기단 16px에 나무 띠, `prail_{sw,se,ne,nw}_{0..3}` 붉은 옻칠 난간(양끝 기둥·윗살·가운데살, 14px), `pstep_{04,08,12}_*` 계단 칸의 면: 아랫단 8px와 그 뒤 윗단 디딤면(8→16px)을 한 면 그림에 — 테두리(rim)로 두면 마루 윗면이 그 위를 덮는다(TestLevelsCoverOnlyWhatStandsBehind). `assets/graphics/scene.json` heights `5`(lift 16, pdeck, rim prail)·`6`(lift 8, pstep). 마루 앞뒤로 마루 윗면에 닿는 나무는 빼거나 멀리 옮김(어느 회전에서도). `tools/scene_maps/pond_deck.py`: 높이 격자(마루 5, 계단 두 칸 6, 디딤 바닥 `i`), 등롱을 마루 두 귀퉁이 (4,6)·(13,2)로, 술 항아리 (12,7). `python3 ver5/tools/build_extra.py`로 extra 다시 묶음(새 그림 38). 비교 https://claude.ai/artifact/FEmopUPKRkMnWjDHrZETjG
- `internal/gui/scene_walk_test.go`: 장면 걸음이 높이를 바꿀 때 한 칸 차이가 8px(계단 한 단, `stepLift`) 이하면 허용 — 계단으로 마루에 오르는 걸음을 벼랑 오르기로 잡지 않게

## 2026-11-14 대본 검색 도구(storydb), 낯선 말 훑기
- `tools/storydb/storydb.py`(새): fullstory·story·explore·stage를 덩어리로 나눠 bge-m3(Ollama)+sqlite-vec로 색인. `index`(바뀐 덩어리만 임베딩, 줄 번호는 매번 새로)·`search`(뜻+낱말)·`grep`·`jargon`. DB는 gitignore — 사용자 "대사, 묘사들을 vector db에 저장해 두고 스토리 전개할 때 조회"
- `tools/storydb/jargon.tsv`(새): 에이전트 넷이 1~20장 대사 1,924줄을 훑어 낸 낯선 말 후보 45개 중 사용자가 고른 바꿈/유지 목록. 관직명·백마의종·객장·녹각·번쾌 등은 유지 — 사용자 "상서, 사공, 거기장군, 상국, 승상 이런 거 다 알아들어", "번쾌는 백정 출신, 홍문연 둘 다 따라서 고심해 넣은 것"
- 대사: 손건 "새 목백께" → "새 사군께"(explore14), 장면 제목 "공손찬의 부중" → "관저"(story11, 세계 지도 메모 han.json·gen_hanmap.py도), 간옹 "원소 공 막하엔" → "밑에는"(explore19_ye), 국의 "현묘한" → "눈부신"(stage10), 북해 손님 "공 북해께서" → "공융 공께서"(explore12). 경하드리오·영채·달포·너나들이·군심을 게을리는 그대로 — 사용자 "이 정도는 들을 만한 어휘"
- 아이템 `medicine_pouch` 이름 약낭 → 약주머니(`equipment.json`, 번아 대사 story13, fullstory·balance-battle·logic-traits) — 사용자 "약낭도 약주머니로 바꾸자"
- `assets/data/equipment.json`: 약주머니 특성 구휼·의술 → 구휼만, 병법입문 독려·침착·신속 → 독려만(`balance-battle.md` 특성·장비·유비 줄도) — 사용자 "약주머니는 구휼만, 병법입문은 독려만"

## 2026-11-14 궁궐 표현은 황제가 있는 곳만: 낙양에 붉은 궁장, 업은 석축 성벽
- `tools/scene_maps/luoyang.py`·`S_luoyang.json`: 3장 낙양 저잣거리의 회색 석벽·성문 → 붉은 궁장(`pwall_u`)과 2층 궁궐 문(`palace_gate`), 맵에만 있던 초원 색조를 스크립트에도. `explore03.json` 관병 둘을 궁궐 문 앞 (25,7)·(31,7)로
- `tools/scene_maps/ye.py`·`S_ye.json`: 19장 업 거리의 붉은 궁장·궁궐 문 → 석축 성벽(`swall`)·성문(`sgate_open`). `explore19_ye.json` 장교를 소나무 뒤에서 (46,11)로
- `tools/scene_maps/grand_halls.py`·`S_ye_hall.json`: 업 관청 대전을 서주 관청처럼 고동색 벽·기둥, 종이 병풍, 수수한 단상, 돗자리 길로(`UMBER`). 붉은 옻칠·금 병풍은 낙양 궁궐 대전과 원술의 수춘만 — 사용자 "업 관청이 너무 화려, 낙양이나 허도 같이 황제가 있는 곳만 저렇게"
- `assets/data/traits.json`·`skills.json`·`internal/content/class_pools_test.go`: 패기(`ambition`)를 스스로 거는 책략에서 매 자기 차례 공격·정신·방어·순발·사기 +20% 버프 특기(`turn_buff:*`)로 바꾸고 패기 책략은 지움 — 사용자 "조조에게 매턴 패기 특성", 같은 이름에 두 효과를 두지 않음
- `assets/data/characters.json`: 조조 고유 특성 계획을 다재다능 · 패기 · 문무겸비 · 허실로(패기 넷째 → 둘째) — 계획 특성으로 Lv16부터 패기를 갖게, B18 서주성 조조에 적용
- `internal/content/content.go`·`spawn.go`, `internal/core/engine.go`(`spawnDeputy`)·`api.go`(복원 검증에 NPC 부관 허용 4줄), `internal/core/npc_deputy_test.go`: 스폰 `Deputy` — 적·AI 동맹 장수에게 유닛 없는 NPC 부관을 붙여 특성·능력치를 빌려줌 — 조조가 순유를 통해 공격 책략을 쓰게
- `assets/scenario/hero/stage18.json`: B18 조조 스폰에 `"Deputy": "xunyou"` — 순유의 화계·수계·지계로 초열·탁류·낙석
- `assets/data/characters_story.json`: 순유 선술사 → 군사, 순욱 군사 → 선술사(방술사 계열), 정욱 군사 → 종횡가(곽가는 이미 군사) — 사용자 지정 모사 계열
- `docs/logic-traits.md`·`data-scenario-node.md`·`data-character.md`: 패기 특기, NPC 부관(`Spawn.Deputy`), 모사 병종 계열, 만총 계획 병종(서생→방술사) 반영
- `assets/scenario/hero/story19.json`(c19-y04·y05), `assets/scenes/ch19.json`(c19-yan 전령), `docs/fullstory.md`: 업 관청 급보 — 전령이 먼저 와 원소 앞에 서 있고("Off" 빼고 NE), 원소 "백마에서 급보가 왔소. 다시 아뢰어라." → 전령 "예! 백마에서 안량 장군이…", 들어오는 비트 삭제 — 원소가 급보를 말한 뒤에 전령이 들어오던 순서 어긋남(사용자 지시)
- `assets/scenes/ch19.json`(c19-k03): 번궁·번아·진도·고순이 걸어간 뒤 둘째 그룹에서 `Face: SE` — 같은 단계의 `Move`+`Face`는 걷기가 끝 방향을 덮어써(번아 NE, 진도 SW) 장비 "형 쫓아가려다…" 때 딴 데를 봤다
- `assets/scenario/hero/explore20.json`(조운): "산길에서는 말이 제 발을 못 씁니다…" → "산은 기병에게 이로운 땅이 아닙니다. 다행히 적이 산에서 내려와 싸우려 드니, 말을 달릴 틈은 있겠습니다." — 조운이 걸어 싸우는 것처럼 읽혀서(사용자 지시)
- `assets/scenario/hero/story20.json`(c20-r07), `assets/data/characters_story.json`(주창 열전), `docs/fullstory.md`: 주창 칼 들기 전승 삭제 → "한동안 산적 노릇을 했습니다만, 장군을 뵙고 손을 씻었습니다" — 게임이 칼 든 모습을 보일 수 없어서(사용자 지시)
- `assets/scenario/hero/story20.json`(c20-r10b 새 줄, c20-r11), `assets/scenes/ch20.json`(노드 목록에 c20-r10b, 장비 SE·관우 NW), `docs/fullstory.md`(20장, 적벽 화용도 회수 메모): 관우 "그 은혜는 언젠가 갚아야" → 장비 "거 조조한테 마음이 남아 있는 거 아니유?" / 관우 "익덕, 걱정하지 마라. 조조가 나를 후하게 대하려 한 것은 맞다. 그 값은 안량과 문추의 목으로 치르고 왔다." — 사용자 지시
- `internal/core/engine.go`(`once`·`dress`), `internal/content/validate.go`, `internal/gui/gear_guide.go`, `internal/core/grant_wear_test.go`, `docs/data-scenario-node.md`·`data-item.md`: `grant` 노드에 `Character`를 적으면 받은 장비를 그 인물(편성 중이든 `leave`로 떠나 있든)에게 곧바로 채우고 원래 장비는 창고로 — 이야기로 장수를 특정 장비에 태울 방법이 없어서. 장비가 아닌 아이템에 쓰면 로드 오류, 들 수 없거나 전사했으면 창고에 남음, 이미 찬 grant는 장비 안내를 띄우지 않음
- `assets/scenario/hero/story20.json`(c20-red-hare), `assets/data/equipment.json`(적토마 `Owner: guanyu`), `docs/fullstory.md`: B20 출진 직전 관우에게 적토마를 채우고 밀려난 장신구(절영 등)는 창고로 — 망탕산에서 관우가 적토마를 타고 오게(사용자 지시). Owner는 AI가 창고의 절영(Owner 관우)으로 도로 바꿔 끼우지 않게
- `assets/scenario/hero/stage20.json`, `docs/fullstory.md`: B20 부목표 「관우가 일기토로 채양을 벤다」(`duel:mangdang-guanyu-caiyang`, flag-b20-caiyang-duel) → 상급 인수 1 — 사용자 지시
- `internal/gui/field.go`(`siteMarks`), `internal/gui/field_native.go`(`tintSite`): 이동·공격 범위 칸에 마을·주둔지·성 그림이 서 있으면 그 그림 위에 칸의 범위 색을 실루엣으로 한 번 더 입힘(땅 색의 0.8배, 그림 순서 안에서 그려 앞에 선 유닛은 덮지 않음) — 범위 칠이 땅에 먼저 깔리고 구조물이 그 위를 덮어 마을·성 칸이 범위인지 안 보여서(사용자 피드백)
- `internal/gui/view.go`(`clampCam`·`camCanGo`, `camRange` 삭제), `internal/gui/edge_scroll.go`: 전투 맵 카메라 중심이 전장 마름모 안(가장자리 칸 바깥 테두리까지)으로만 묶임 → 화면이 각 가장자리 밖으로 화면 반만큼 더 나감. 키보드·끌기·가장자리 스크롤·확대·panTo가 모두 같은 clampCam을 씀 — 전에는 화면이 전장을 두른 사각형 안에 갇혀 가장자리 칸이 HUD 판 밑에 가려졌음(사용자 피드백)
- `internal/gui/walkmap.go`(`objectHit`·`objectPiece`·`objectRect`·`opaqueAt`, `namePlate`가 판 영역을 돌려줌): 출구 건물 클릭 판정이 물체 조각의 첫 그림만 보던 것을 모든 그림·성벽에 박힌 문(벽 조각, RankWall)까지 봄 — 업 관청 문루(sgate2)는 벽 조각이고 첫 그림이 그늘이라 건물을 눌러도 안 들어가지고 이름판 근처 땅(출구 자리)을 눌러야 했음
- `internal/gui/explore.go`(`exploreTargetAt`·`explorePlate`·`talkable`·`exitOpenAt`, `exitPlatePoint(e)`), `internal/gui/explore_layout_test.go`(`TestExploreExitPlatesOnBuildings`, 말 거는 엑스트라도 이름판 겹침 검사, 같은 엑스트라의 다른 자리는 비교 안 함): 탐험에서 말을 걸면 반응하는 엑스트라(`#` 키에 Talk·Event·Shop·Sortie)도 머리 위에 이름판(`행인`·`관청 문지기`·`원소군 병사` 등, 키의 # 앞 이름)을 보임 / 사람·출구 이름판 자체도 클릭 대상(판 → 사람 몸 → 출구 자리·건물 순) / 사람 몸 판정 폭을 ±14로, 높은 땅(groundLift)도 반영 / 출구 이름판은 문 자리 위에 두되 건물 그림 영역 안으로 당겨 옴(허도 조조의 저택처럼 문 자리가 마당 밖이면 판이 맨땅에 떠 있었음) — 허도·업에서 말 거는 사람 다수가 이름이 없고, 이름판을 눌러도 안 되고, 건물 이름이 건물에서 떨어져 있다는 사용자 피드백. 데이터 이름 채우기 대신 엔진에서 일괄 처리
- `assets/data/traits.json`: 특성치 협동 700→1200, 공성 500→1000, 연발 500→1000, 난전 500→1000, 독려·계략·견제 500→700(반격피해감소·장전·수계·상태이상연장은 500 그대로) — 사용자 지정(2026-11-15), 중급 이후 특성이 500에 몰린 것 바로잡기
- `assets/data/classes.json`: 장창병 풀 찔러공격→공성, 전차대 풀·계획 공성→급소, 방술사 풀·계획과 선술사 계획에서 의술 제거 — 사용자 지정, 의술은 번아 고유로
- `assets/data/skills.json`: 화시 병법치 40→20 — 사용자 지정
- `assets/data/characters_story.json`: 번아 고유 특성 도술→의술 / `characters.json`: 장각 고유 계획에 도술 — 사용자 지정, 도술은 장각에게
- `internal/content/class_pools_test.go`: 장창병 풀 기대값을 공성으로 / `docs/logic-traits.md`: 풀·계획 표와 비용 규칙 갱신
- `assets/data/traits.json`: 장구(lasting) 버프 지속 연장 1턴→3턴, 설명 갱신 — 사용자 지정(2026-11-15)
- `assets/scenario/hero/maps/map18.json`(삭제), `stage18.json`(`Map` → map12.json, 구역 2 「북쪽 여울목」 → 「동쪽 다리목」 같은 칸 18~23, 8~11), `tools/mapgen/layouts/hero/stage18.txt`(다시 덤프), `docs/fullstory.md`(B18 맵·매복 줄): 서주성 북문 앞 여울(19~21, 12~13, 6d1a94a에서 더함)을 걷어 12장 서주 맵 그대로 — 사용자: 자동 전투가 성에 못 닿는 건 맵이 아니라 AI로 고칠 일. map18은 여울 여섯 칸 말고 map12와 같아서 지우고 map12를 함께 씀. 매복 구역은 원래 다리 동쪽 끝(성→소성으로 가려면 반드시 지나는 땅)이라 칸은 그대로 두고 이름·설명만 고침
- `internal/ai/route.go`(`planCost`·`plan`·`farthest`), `ai.go`(march·flee), `eval.go`(`stop`·`onWay`·`engaged`), `internal/ai/route_test.go`(새): 목적지로 가는 유닛이 먼저 출발 칸→목표까지 길 전체를 짜고(지형 비용, 아군은 지나감, 적 칸은 이동력 4배·적 옆 칸은 1배 더) 이번 차례에 그 길에서 가장 멀리 닿는 칸으로 감. 자동 전투에서 구역 목표를 받은 장수는 그 길에 발을 올릴 수 있는 동안 제자리 행동 없이 먼저 걷고 멈춘 칸에서 행동. 버프는 「5칸 안에 적」이 아니라 다음 차례에 실제로 적과 서로 닿는(`Threat`) 아군에게만 값을 침 — 강 건너 닿지 않는 적 때문에 버프만 걸고 서 있던 것(사용자 피드백). 원래 이동은 직선 탐욕이 아니라 지형 걸음 거리장(`walkingFrom`/`goalRoute`)의 기울기를 따랐고, 멈춘 원인은 버프 점수가 걸음 점수보다 컸던 것. `goalRoute`의 위협 회피 장은 그대로 둠(유닛 비용을 장에도 넣으면 B19가 9.5→10.5라운드·퇴각 증가). `_balance -player ai` 10시드: B18(여울 없음) 이전 6/10 → 5~7/10(패배는 장비 퇴각), B19 10/10·9.6라운드(이전 9.5), B07 10/10 그대로
- `internal/content/content.go`(`Character.Prefer`), `validate.go`, `internal/ai/ai.go`(`hinder`·`schemeCost`), `assets/data/characters_story.json`(곽도 군사→종횡가 `diplomat`, `Prefer: "status"`, NPC 특성 계획 `["stratagem", "stratagem_boost"]`), `internal/ai/route_test.go`(`TestASchemerCastsStatusSpellsFirst`), `docs/system-architecture.md`(AI 절): 적·동맹 AI가 상태 책략을 아예 안 쓰던 것(피해 0이라 −5점) → 지력>공격인 유닛은 상태 책략을 막는 피해량으로 평가(혼란 전부, 봉격·봉책은 대상의 주 공격일 때, 봉쇄 0.3, 능력치 저하 버프 비율, 독은 병력 깎임, 최대 2차례). `Prefer: status` 인물은 그 점수 ×3이고 상태 책략 값을 낼 병법치가 있는 동안 공격 책략을 쓰지 않음. 곽도는 B19 레벨(36)에서 세객으로 나와 수계·지계 없이 혼란·봉책·독연·견제를 갖고, 특성 계획으로 계략강화(봉쇄=부동·봉격)까지 가짐(화계 초열은 병법치가 모자랄 때만). 시뮬레이션에서 6라운드부터 봉격·혼란만 씀 — 사용자: 곽도가 화계·지계보다 계략(혼란·부동)을 써서 번아의 쓸모를 느끼게. B19 `_balance` 10/10 → 8/10·9.6라운드(유비 퇴각 2). 자동 전투의 번아는 각성(상태 해제)을 아직 점수로 치지 않음(eval의 `action`이 cure를 모름) — 남은 일. 지력 높은 다른 적 책사(정욱 등)도 이제 상태 책략을 씀. `AIPolicyVersion`은 올리지 않음(세이브가 거부됨)
- `assets/scenario/hero/explore20.json`(조운): "다행히 적이 산에서 내려와 싸우려 드니" → "그래도 산길을 내려가며 싸우니" — 20장은 조조군이 산을 올라오고 유비군이 산길을 내려가며 막으므로 방향을 맞춤
- `internal/gui/sortie.go`, `officer_cards.go`(`officerDeputy`·`deputyCard`, `officerBio`·`officerEquipment` 짧은 화면), `deputy_window.go`(`deputyRows`·`deputyColumns`·`deputyTable`, 안 쓰던 `traitList` 삭제), `ui_kit.go`(`officerRow`→`officerGround`+`officerLines` 두 줄, `depBand`·`depPlate`, 작은 칩 `layoutSmallChips`·`smallChips`), `table.go`(`back`), `party.go`(`depAll`), `officer_window.go`, `windows.go`(`deputyFresh`), `uidemo_sortie_deputy.go`·`sortie_deputy_test.go`(새), `docs/presentation-ui.md`: 출전 준비 폰 시안에서 사용자가 고른 안 4 「후보 표」 — 부관 탭을 후보·지금·매력·가중치(막대)·오르는 능력·특성 수의 표로 바꾸고 머리로 정렬(처음 가중치 ▾), 고른 후보의 특성은 표 밑 카드에 작은 칩으로 줄바꿈해 다 보이고 넘치면 `+n`. 부관 임명 창도 같은 표. 다섯 안 공통의 부관 색 표시(현재 부관 줄 파란 바탕·왼쪽 띠·`현재 부관` 표, 고른 후보 금 테두리, 목록에서 부관은 파란 바탕과 `부관 · 상관`, 부관을 거느린 장수는 `부관 이름` 표). 폰 캡처에서 보인 겹침 넷을 품: 제목 줄의 `목표`·`메뉴`를 목록 밑으로(제목·출전 수가 잘림), 장수 줄을 이름·Lv / 병종·특성치 두 줄로(특성치가 이름 위에 겹침), 24sp 가중치가 Lv와 부딪치던 상세를 카드 한 줄로, 칩 루프의 `break`로 잘리던 특성을 줄바꿈+`+n`으로. 914×411에서 같이 넘치던 열전 탭(경험치·육각형 이름표가 카드 밖)과 장비 탭(슬롯 카드 특성 칩이 다음 카드·할 일 줄을 덮음)도 짧은 화면 배치로 고침. 오르는 능력·특성 수는 시안의 예시 값 대신 엔진 값(`DeputyStats`·`DeputyTraits`)
- `assets/data/skills.json`(책략 `Cost` 전부 다시 매김, 대혼란 `Duration` 2→1, 팔진도 3→2, 회복 `Coeff` 절반: 소보급·원군·대원군·응급처치 1.5, 수송 3, 중보급→「대보급」(ID `medium_supply` 유지, ×3, 44), 옛 대보급 `grand_supply` 삭제, 새 「분발」 `rally`(강진과 같은 십자·독려+독려강화, 공격 +20% 3턴, 40), 무쌍 54→40, 난사 40→80), `docs/logic-combat.md`(4.1 병법치 규칙·회복 계수), `docs/logic-traits.md`(회복·버프 계통 표, 계통 특성 비용·책략 MP 줄), `internal/content/spell_costs_test.go`(새): 병법치 = 기본값 × 효과 × 범위(단일 1·십자 2·직선 2·3×3 3·자기 중심 십자 1) × 사거리 × 지속, 짝수 반올림, 12~84 — 범위를 칸 수만큼 곱하던 값이 범위 책략을 지나치게 비싸게 했고, 소보급 한 번이 최대 병력을 거의 채워 상위 회복이 쓸모없던 것을 사용자 결정(11-15)대로 고침. 분발은 강진의 공격판(효과는 버프 공용 그림이 `attack` 붉은 색조로, AI는 버프 점수 그대로)
- `assets/data/traits.json`(격파·구휼강화·구휼확산·저격·독공 700, 철갑·장창·확산·중갑·돌진·치명타강화·지계강화·독려강화·원시·화계강화·충격·장구·관통·기합확산·계략강화·급소·수계강화 1000, 침착·사방격(원)·장풍·계략확산·약점공략 1200), `docs/logic-traits.md`(비용 규칙): 남은 특성치를 중급 강 1000·중 700, 상급 강 1200·중 1000으로 — 사용자 결정(11-15) 5번 추천안
- `assets/scenario/hero/stage17.json`(B17 광릉), `docs/fullstory.md`(B17 설명): 기령이 덤비는 4턴(또는 앞 무리 전멸)에 앞·기령·뒤·호위 무리가 한꺼번에 `assault`로 바뀌고(원술 본인은 승리 대상이라 hold), 그때 원술 "무얼 하느냐! 짐의 길을 막는 놈들을 쓸어버려라!"가 함께 나옴 — 7턴/기령 격파 때 뒤 무리만 움직이던 `rear-moves` 이벤트는 삭제. `jiling-falls`에서 뇌박·진란 무리의 `flee`(Area 1)를 빼고 남은 적 전원 `assault`, 유비 대사 "…원술의 군사는 이제 흩어진다…"→"기령이 쓰러졌다! 이대로 원술까지 몰아쳐라!", 뇌박 "기령이 뻗었으면 공은 우리 차지다! 얘들아, 마저 털어라!"·원술 "그래, 유비의 목을 가져오면 짐이 후히 상을 내리마!" 추가, 안 쓰게 된 Area 1(남서쪽 끝) 삭제 — 사용자: 적이 서 있다가 하나씩 썰리고 뇌박 무리가 말없이 달아나던 것을, 기령이 칠 때 다 같이 치고 기령이 죽어도 산적은 재물 욕심에 계속 덤비게. Rank·Shift는 그대로(사용자가 따로 고름). `_balance -stage B17 -player ai -difficulty hard -seeds 3`: offset 11(Lv38) 3/3·11.3라운드 → 3/3·17.7라운드(퇴각 8), offset 5(Lv32) 3/3·12.7 → 0/3·9.3(유비 퇴각), offset 8(Lv35) 후 3/3·20.0
- `internal/ai/eval.go`(`relief`, `action`의 cure 분기, 버프는 혼란 중인 아군에게 안 셈), `internal/ai/eval_test.go`(`TestPlayerCuresAConfusedAlly`): 자동 전투가 각성(상태 해제)을 점수로 못 쳐서 번아가 절대 풀지 않던 것 — 해제 값 = 그 상태가 막는 것을 `hinder`와 같은 비율로(혼란 전부, 봉격·봉책은 주 공격일 때 1 아니면 0.1, 부동 0.3, 능력치 저하 버프 비율, 독·화상은 깎일 병력), 남은 턴(최대 2) 만큼, 단위는 eval의 버프 점수(2턴 버프 = 대상 가치 × 버프 비율)에 맞춤. 싸움에서 먼 아군은 독·화상만 셈
- `assets/scenario/hero/stage17.json`: B17 일반병 오합지졸(Shift −0.2 제거)·무리마다 절반(34→16), 기령 commander→officer −0.07, 뇌박·진란 officer −0.07(매우 어려움 36→33) — 사용자 1안(2026-11-15), 다 같이 덤비게 된 뒤 난이도 맞추기
- `tools/mapgen/layouts/hero/map17.txt`·`assets/scenario/hero/maps/map17.json`: 광릉 개울을 남쪽 끝까지 늘림 — (11,10) 여울 한 칸, (11~12,11)에서 동쪽으로 꺾여 x 12를 따라 남쪽 끝까지, (12,13) 여울 한 칸. 건너는 곳은 여울(10,3)·다리(10,8)·여울(11,10)·여울(12,13) 네 곳 모두 한 칸. Grass 값 유지 — 사용자(2026-11-15) "강을 더 길게 해서 지형을 좁게", 다 같이 덤비는 적을 길목에서 받게
- `assets/scenes/ch20.json`(c20-reunion): 관우·관평·주창·진진이 들어와 서는 자리를 (14~15, 4~5)로, 장비가 다가가는 자리를 (13,4)로 — 캡처에서 관우·장비가 소나무(15,8) 뒤에 가려 대화하는 사람이 안 보였음
- `internal/scenes/scenes.go`·`internal/gui/scene.go`·`internal/gui/look.go`·`internal/gui/scenario_test.go`: 장면 배역에 `Mount`(장비 id) — 말 탄 도트가 그 말의 색을 입는다(전투의 mountLook과 같은 방식), 시험은 색 있는 말인지 확인 — 망탕산 재회에 적토마를 탄 관우를 보이려고
- `assets/scenario/hero/story20.json`·`assets/scenes/ch20.json`·`docs/fullstory.md`: 재회 대화를 적토마로 — 장비 "그 말은 뭐유? …이거 적토마 아니유?" / 관우 "조조가 주었다." / 장비 "조조한테 많이도 받았구먼유. 거 조조한테 마음이 남아 있는 거 아니유?" / 관우 "걱정 마라, 익덕. 안량과 문추의 목으로 그 말 값은 치르고 왔다." 관우는 친위대 도트에 적토마 색으로 말 타고 들어오고(절 대신), 장비는 말 쪽으로 다가가 (13,5)에서 마주 봄, 번궁은 소나무 뒤에서 (11,3)으로 — 사용자 제안(2026-11-15)
- `assets/scenes/ch20.json`(c20-reunion): 관우 도트를 친위대→중기병(guanyu_heavy_cavalry)으로 — 떠났던 장수는 떠날 때 병종 그대로 돌아오므로 20장 관우는 중기병(사용자 지적)
- `assets/scenes/ch20.json`(c20-reunion): 관우 장면 도트를 중기병→경기병(guanyu)으로 — 마갑 없이 적토마 몸통 전체가 붉게 보이게. 장면 도트는 병종과 무관하게 고른다(사용자 11-15)
- `assets/scenario/hero/stage16.json`·`assets/scenario/hero/maps/map16.json`·`docs/fullstory.md`: 하비 전투(B16)를 거짓 항복·매복으로 — 세 성문을 닫힌 채 시작(map16 `m-O`→`m--`, 구역 1~3), 개전 사건에서 유비가 남서문 앞으로 가 "후성, 약속대로 문을 열어 주시오." → 세 문이 차례로 열리고(문마다 카메라 이동) 유비군이 문 안으로 → 후성 "……지금이다!" → 서쪽·동쪽 옆구리와 큰길 위쪽에 여포·장료·진궁·허사·조성·기병이 나타나 진궁·여포·장료·유비·관우·장비 대사. 여포군은 전원 돌격, 북서·남동문 안 보병 둘씩만 hold. 후성·송헌·위속 항복 사건과 3턴 총출격 사건 삭제. 관우-장료 일기토 대사를 "수공에 지친 상대를 이겨 아쉽다"로, 장료 퇴각 때 여포군 공격·방어 −20. 매복 기병은 옆구리 둘씩(여포군 19)으로 줄임 — 사용자 설계(2026-11-16): 조조 참모들이 거짓 항복을 내다보고 유비군을 여포의 돌격을 받는 방패로 쓴 구도. 학습형 AI 어려움 5/10
- `internal/core/cond.go`·`internal/content/battle_events.go`·`docs/logic-battle-event.md`·`docs/data-scenario-node.md`: 전투 이벤트 대상 `player`(플레이어가 조작하는 아군 전부, 그룹 이름으로는 예약) — 출전 명단이 판마다 달라도 유비군만 컷신으로 옮기려고(`ally`는 조조군 AI까지 움직임)
- `cmd/_stageneural/main.go`: 전투 노드 하나를 학습형 AI(neural)·탐색·규칙 플레이어로 여러 시드 두어 보는 임시 도구(모델의 콘텐츠 해시는 검사하지 않음) — 스테이지를 고친 뒤 학습형 AI로 난이도를 재려고
- `tools/spritetool/assets/ver5-ui/`(settings·pixels·sources/item_cure_all.png)·`assets/graphics/ui/ui.{json,png}`: 만능약 아이콘 `item_cure_all` — codex 그림(흰 자기 약병·푸른 띠·붉은 천 마개·환약 세 알)→pixelize_icon 변환. 술·특급주·빼갈이 모두 붉은 마개 항아리라 흰·청 자기로 구별
- `tools/spellsim_confuse.py`(새)·`tools/spellsim.py`(`baked()`를 시트 이름→만드는 함수로, `--bake 이름…`은 그 시트만)·`assets/graphics/effects/spells/spell_confuse`·`spell_great_confusion`·`status_confusion_back`·`_front`·`internal/gui/status_visual.go`(`drawConfusion`)·`internal/gui/field.go`(`drawUnit`)·`docs/tools-build.md`: 혼란·대혼란 효과를 보라 안개에서 물음표 넷으로 — 대상 위 두 칸 높이에서 뱅그르르 돌며 내려와 머리 둘레 고리(아이소 타원)에 앉고, 몸 뒤로 지날 땐 가려진다. 혼란인 동안은 같은 물음표 넷이 머리 둘레를 계속 돈다(몸 뒤 절반은 스프라이트 전에, 앞 절반은 뒤에). 빗나가면 기존대로 대상이 막기 모션·"막음!"(확인함) — 사용자 11-16: 혼란은 물음표 넷이 하늘에서 돌며 내려와 머리 쪽에서 돌고, 걸리면 계속 돈다
- `assets/scenario/hero/maps/map16.json`·`docs/fullstory.md`: 하비성 성벽의 돌무더기 틈 네 곳((22,9)·(5,17)·(9,22)·(17,22))을 성벽으로 메움 — 문이 닫혀 있다가 열리는 거짓 항복 장면과 어긋나고, 좁은 성문에 기대 막는 전술이 헐거워진다는 사용자 결정(2026-11-16)
- `tools/spellsim_confuse.py`(`MARKS`·`status_marks`)·`assets/graphics/effects/spells/status_mark_{confusion,disarm,seal,root,poison}`(새, `status_confusion_back`·`_front` 삭제)·`spell_confuse`·`spell_great_confusion`(다시 구움)·`internal/gui/status_visual.go`(`drawConfusion`→`drawStatusMarks`)·`docs/presentation-ui.md`·`docs/tools-build.md`: 상태 표시가 머리 둘레를 공전하되 자전하지 않고 똑바로 선다(시전 효과도 궤도에 앉은 뒤엔 똑바로) — 사용자 11-16, 앞으로 상태 표시의 기본 규칙. 같은 궤도로 봉격(칼+빨간 X)·봉책(부채+X)·속박(신발+X)·독(독 아이콘 물방울) 추가, 여럿이면 한 궤도에 번갈아(하나 넷·둘셋 둘씩·넷 이상 하나씩), 물음표는 한 단계 키움(8×9→9×11). 궤도는 구운 루프가 아니라 게임이 그려서 상태 조합마다 시트가 필요 없다
- `internal/core/waypoint.go`(`RaiseParty`)·`cmd/_stageneural/main.go`(`-level`)·`tools/mapgen/layouts/hero/map16gen.py`: 전투 지점에서 시작한 파티를 지정 레벨로 올려 재는 옵션, 맵 생성 스크립트도 닫힌 문·틈 없는 성벽으로 맞춤 — 매우 어려움은 아군 Lv38쯤으로 재라는 사용자 지시(2026-11-16, 직접 깬 레벨). B16 학습형 AI: 어려움 Lv26 5/10, 매우 어려움 Lv38 10/10
- `assets/scenario/hero/stage16.json`·`docs/fullstory.md`: 하비 전투에서 조조군도 속은 것으로 — 문이 열리면 북서·남동의 조조군도 컷신으로 문 안에 들어서고, 문을 지키던 보병 대신 조조군을 붙잡는 매복 보병을 문마다 넷씩, 서황 "매복이다! 항복은 거짓이었다!" 추가, 큰길 기병 하나를 궁기병으로(여포군 22) — 사용자 결정(2026-11-16): 조조 참모들이 내다봤다는 구도를 버리고 여포군을 늘려 학습형 AI 어려움 5/10쯤으로(잰 값 16/30, 매우 어려움은 Lv40에서 10/10)
- `internal/core/waypoint.go`(`Start`·`NewAtWith`·`passed`, `RaiseParty` 삭제)·`internal/content/scenario.go`(`StoryFlags`)·`internal/content/content.go`(`Action.Text`)·`internal/session/session.go`(`jump`의 `flags`·`level`)·`internal/gui/waypoints.go`(`waypointSetup`·`jump`)·`assets/scenario/hero/stage07.json`(플래그 글)·`cmd/_stageneural`·`docs/logic-campaign.md`·`docs/logic-battle-event.md`: 장면 이동 창 오른쪽에 아군 레벨과 앞선 전투 결과(고순 생존·제갈현 생존 같은 전투 플래그) 설정을 두고, 왼쪽에서 지점을 고르면 그 설정대로 시작 — 사용자 요청(2026-11-16). 플래그가 뜻을 가지도록 지점 앞 이야기를 분기 따라 지나가게 바꿈: 플래그를 켜지 않은 장면 이동에서는 고순이 합류해 있지 않다(전에는 갈래와 상관없이 합류)
- `assets/scenes/ch14.json`(`c14-lh10`): 여포·진궁의 퇴장 비트를 줄 앞(`[0]`)에서 마지막 줄 뒤(`[1]`)로 옮김 — 진궁이 관청을 나간 뒤에 "장군의 뜻, 잊지 않겠습니다"가 나오던 오류(사용자 11-16)
- `internal/content/content.go`·`internal/duel/timeline.go`(`Beat.Tired`, `tired`)·`internal/duel/scripts.go`·`assets/scenario/hero/stage14.json`(`xuyi-guanyu-jiling`)·`docs/presentation-duel.md`: 일기토 `rest`·`draw` 비트에 지친 쪽을 고르는 `Tired`(`ally`·`enemy`·`none`, 비우면 둘 다) 추가, 우이의 관우·기령 무승부는 기령만 탈진 — 무승부라고 늘 둘 다 지친 게 아니다(관우는 멀쩡한데 유비가 걱정되어 물러남, 사용자 11-16)
- `assets/data/characters.json`(여포 `Look.Sprites`의 `light_cavalry:unarmed`): 화극 없는 기마 시트 `lubu_unarmed`를 여포의 경기병 그림으로 등록 — 장면 배우의 말 탄 여부(`riderArt`)가 이 시트를 못 알아봐 광릉 들판에서 여포가 남서쪽으로 갈 때 말발굽 대신 발소리가 났다(사용자 11-16)
- `internal/content/content.go`(`Node.Card`)·`internal/content/validate.go`·`internal/gui/dialogue_box.go`(`drawCard`·`riseTime`)·`internal/gui/scenario.go`·`assets/scenario/hero/story16.json`(`c16-end`)·`docs/fullstory.md`: 장 끝 카드 — `narrate`에 `Card`를 켜면 앞 장면이 어두워진 검은 화면 가운데 큰 첫 줄과 아랫줄이 떠오른다. 백문루(장료가 살아남) 뒤 「1장 난세도래 / 끝」, 2장 제목 없이 허도로 가는 길로 이어짐 — 사용자 11-16(2장은 삼고초려 뒤 「2장 주유천하 / 끝」, 그 장면은 다른 세션에서 작성 중)
- `assets/scenario/hero/story15.json`(`c15-k10`·`k11`)·`story16.json`(`c16-b04`)·`docs/fullstory.md`: 하비에서 진궁이 꾀를 쓰는 것으로 바뀌었으니, 순유의 "진궁이 꾀를 내도 받아들이지 않을 것"을 "성 안에서는 기병이 제 힘을 못 쓰고 말은 젖은 땅에 더 약하니 수공"으로, 백문루 조조의 "진언을 귀담아들을 주인"을 "여포는 좋은 장수이나 좋은 주인이라 하기 어렵다, 나를 섬기라"로 — 사용자 11-16
- `internal/gui/scene.go`(`drawScene`)·`internal/gui/explore.go`(`namedPlate.footX·footY`, 이름표 정렬)·`internal/gui/explore_layout_test.go`(`TestExplorePeopleSpaced` 새, `together`)·`assets/scenario/hero/explore10·11_camp·12·13·14·15·20.json`: 탐험에서 겹친 사람과 이름표가 프레임마다 앞뒤가 바뀌며 깜빡이던 것을 고침 — 배우는 이름순으로 모은 뒤 화면 y가 큰(아래) 쪽, 같으면 x가 큰 쪽을 나중에 그리는 안정 정렬, 이름표도 가리킴·안내 색 다음에 같은 순서(발 위치). 탐험 처음 배치에서 함께 설 수 있는 두 사람은 작은 칸 체비셰프 거리 2 이상(사이에 작은 칸 하나)이어야 하고 시험이 어기면 실패(돌아다니다 붙는 건 허용); `together`가 `피난민`과 `피난민#1`을 같은 사람으로 보던 것도 고침. 옮긴 사람: 12장 피난민 (2,5)→(3,4)·피난민#2 (3,6)→(1,6), 15장 미방 (23,9)→(22,10), 13장 단양병#1 (15,4)→(14,4)·#2 (17,4)→(17,3), 14장 행인#1 (14,17)→(14,15), 20장 고순 (13,11)→(14,11), 10장·11장 진영 백마병#5 (40,14)→(40,15) — 사용자 11-16: 북해성 피난민, 소패 미방·창고 병사 이름표가 겹쳐 깜빡임
- `docs/logic-combat.md`: 지계 지형 보정에 빠져 있던 구릉 +30%를 적고, 보정은 더하기만 한다는 것과 AI가 이 보정이 든 예상 피해로 속성을 고른다는 것을 덧붙임 — 사용자 질문(11-16)
- `cmd/_balance/main.go`(`printSpellChoices`, `-player idle-late`): `-acts`로 찍는 공격 책략마다 그 대상에게 쓸 수 있던 다른 책략의 예상 피해·명중과 대상 칸의 땅을 함께 찍고, 여포가 나온 뒤에만 아군이 기다리는 시험 모드를 더함 — 진궁이 풀밭이 많은 우이에서 왜 탁류·낙석을 골랐는지 확인(사용자 질문 11-16)
- `assets/scenario/hero/stage07.json`·`stage04·05·06·09·12·17.json`(`Later`)·`internal/content/content.go`(`Objective.Later`, `Action.Text` 삭제)·`internal/content/scenario.go`(`StoryFlags`는 부목표 플래그만)·`internal/gui/waypoints.go`·`docs/data-scenario-node.md`·`docs/logic-battle-event.md`·`docs/logic-campaign.md`: 동탁 추격전의 숨은 조건 "조조가 무사히 빠져나간다"(8장 절영)를 부목표로 올리고(조조가 나타나는 3라운드 목표 갱신 때 등장, `caocao-escaped` 이벤트 삭제), 장면 이동 창의 전투 결과 줄마다 뒤에 달라지는 일을 적음 — 사용자 결정(2026-11-16): 절영이 걸린 조건인데 화면에 안 보였음
- `internal/ai/ai.go`(`tieBreak`)·`internal/ai/caster_test.go`(`TestEqualSpellsTakeTurns`)·`docs/logic-combat.md`: AI가 점수가 똑같은 행동 중 늘 목록 첫 번째(평지 대상엔 늘 낙석)를 고르던 것을, 전투 시드·라운드·행동자로 정해지는 값으로 고르게 함 — 다시 불러와 같은 수를 두면 같은 선택, 판·라운드가 바뀌면 낙석·탁류·초열이 골고루. 엔진 난수 상태는 건드리지 않음. 다리 위 탁류 +30%는 그대로 — 사용자 11-16: 플레이어에게 다양한 책략을 보여 주게
- `assets/data/equipment.json`(`twin_swords` 새)·`assets/scenario/hero/story14.json`(`Events`: `c14-e-sword`)·`explore14.json`(미축 이벤트, 미방 (21,25)→(20,12), `관우@sword`·`장비@sword`)·`assets/scenes/ch14.json`(`c14-e-sword`)·`tools/spritetool/assets/ver5-ui`(`item_twin`: codex 그림→pixelize_icon, 칼 둘 X자)·`docs/fullstory.md`·`docs/logic-traits.md`: 14장 서주 순시에서 미축이 장세평이 맡긴 자웅일대검(무력 +4, 연전)을 전하고 유비가 곧바로 참. 2장 대장장이 "나리 몫도 벼리는 중"과 4장 "장세평이 서주에 말을 판다"를 회수 — 사용자 결정(11-17): 고정도 뒤 미방 합류 즈음, 효과는 칼 두 자루라 연속 공격 100%
- `internal/gui/battle_speech.go`·`internal/gui/game.go`(`play`)·`internal/content/content.go`·`docs/data-scenario-node.md`·`docs/fullstory.md`: 전장에 없는 사람의 대사(`Offstage`, B18 전령)를 화면 위 가운데 말풍선 대신 스토리 대사창(초상 없이 이름판만)으로 띄움. 전투 중 매 프레임 대사창 애니메이션을 초기화하던 것은 전령 대사가 떠 있는 동안 멈춤 — 사용자 11-17: 말풍선 꼬리가 성벽을 가리켜 성벽이 말하는 것처럼 보였음
- `assets/scenes/ch19.json`(`c19-yj`): 연진 장면의 `Backdrop: mountains`를 지움 — 사용자 11-17: 연진 문추 장면 뒤로 보이는 먼 산 그림 삭제
- `internal/gui/scene.go`(`scene.focus`, `startStep`, `stageStep`, `drawScene`, `keepInView`·`panCamera` 새)·`internal/gui/scene_skip_test.go`(`TestSceneKeepInView`)·`internal/gui/uidemo_zz_tmpyanjin.go`(임시 `scenenode4`): 장면 카메라가 마지막으로 움직이거나(들어옴·걷기·치기·감정·말풍선·동작) 말한 이름 있는 배우를 기억하고, 그가 화면 안쪽 영역(좌우 가장자리에서 화면 반폭의 40%·최대 96px, 대사창 위 여백) 밖에 있으면 그 영역에 들어올 만큼만 카메라 목표를 옮김(가장자리에 딱 붙이면 대사창 초상에 가려 답답해서 여백을 둠). `CamAt`·`Cam`·`Follow`가 나오면 다시 연출 구도를 따름. 이야기 장면의 카메라는 초당 화면 너비 1.2배보다 빨리 움직이지 않아 먼 곳으로는 휙 넘어가지 않고 미끄러지며, 화면이 어두운 동안(fade > .9)에는 바로 옮김 — 사용자 11-17: 4배 확대에서 연진 장면 초점이 이상함, 최신 이벤트 위치로 스크롤하되 이벤트 간격이 큰 경우도 어색하지 않게
- `internal/scenes/scenes.go`(`Scene.NoSkip`·`Scene.Mute` 새, 장면에 없는 노드를 적으면 읽기 오류)·`internal/gui/scenario.go`(`advanceDialogue`)·`internal/gui/scene.go`(`drawScene`)·`assets/scenes/ch19.json`(`NoSkip: c19-yj11`, `Mute: c19-yj10b`)·`internal/gui/scene_skip_test.go`(`TestSceneNoSkip`): `NoSkip` 노드의 동작은 클릭해도 서둘러 끝내지 않고 끝까지 재생(관우가 문추를 몰아치는 연진 일기토 — 건너뛰면 밀려나는 거리가 한 번만 들어가 관우가 문추보다 12칸 앞에 서 있었음), `Mute` 노드의 화자는 맵 위 말풍선(•••) 없이 대사창만 — 사용자 11-17: 일기토 건너뛰기 막기, "문추, 네 이놈!"은 대화창만
- `internal/gui/game.go`(`acquire` 창의 `held`)·`internal/gui/walk_leave_draw_test.go`(`TestEveryWalkSortieDraws`·`TestStoryDrawsFromEveryWaypoint` 새): 출진하자마자 아이템 창이 뜨면(망탕산 적토마) 화면이 이미 떠난 탐험의 관측값을 붙잡고 탐험을 그리다 nil 역참조로 죽던 것을, 탐험을 떠난 뒤에는 붙잡지 않게 고침. 모든 탐험의 출진을 화면 요청으로 실행해 프레임을 그려 보는 시험과, 모든 웨이포인트에서 이야기를 넘기며 매번 그려 보는 시험을 더함 — 사용자 11-17: 망탕산 출진 시 항상 멈추거나 죽음, 이런 버그는 시험으로 막아야 함
- `internal/gui/assets.go`(`backdrop`)·`internal/gui/scene.go`(`drawBackdrop`)·`internal/gui/walk_leave_draw_test.go`(커서를 멀리): 먼 배경 그림 아래 땅 색을 매 프레임 GPU에서 읽지 않고 읽을 때 한 번 계산 — 게임이 돌기 전(시험)에도 장면을 그릴 수 있게, 매 프레임 픽셀 읽기도 없앰
- `internal/core/waypoint.go`(`pass`)·`internal/core/waypoint_test.go`: 장면 이동이 지나간 전투의 합류 이벤트(B19 조운, B20 관우·관평·주창)를 반영 — 사용자 11-17: 여남·망탕산으로 장면 이동하면 관우·조운·관평·주창·진진이 명단에 없음
- `mobile/mobile.go`(`Start(root, zone)`, `time/tzdata`)·`android/src/com/orca/srpg/ver5/MainActivity.java`: 안드로이드에서 Go가 시간대를 못 읽어 세이브 시각이 UTC로 보이던 것을, 폰의 시간대 ID를 넘겨 `time.Local`로 씀 — 사용자 11-17
- `internal/gui/view.go`(`fitZoom`, `clampCam`): 전투 최소 확대를 "화면이 전투 영역 사각형 안"에서 "화면이 맵 캔버스(전투 영역과 바깥 어두운 땅) 안"으로 넓히고, 멀리 볼 때 카메라가 캔버스 밖으로 나가지 않게 함 — 데스크톱은 모든 전투 맵에서 1배 가능, 폰 130%는 큰 맵에서 1배 — 사용자 11-17: 맵이 넓어도 1배가 안 됨
- `internal/scenemap/catalog.go`(`Board.Indoor`)·`internal/scenemap/plan.go`(`indoor`)·`assets/graphics/scene.json`(`board.indoor: TWPCM`)·`internal/scenemap/board_test.go`: 바닥이 모두 실내 바닥(천막·목재·궁전·카펫·자리)인 장면 맵은 판 단면을 그리지 않음 — 사용자 11-17: 실내에서는 디오라마 느낌의 바닥 밑 장식을 없애자, 나갈 때 이상함
- `internal/core/combat.go`(`applyStatus`가 바뀌었는지 돌려줌, 반대 버프·디버프 상쇄, 같은 쪽은 센 값·긴 턴 유지; `spell`의 `useful`; `stripBuffs`)·`internal/core/status_step_test.go`: 버프가 걸린 능력에 디버프를 걸면 버프가 사라지고(반대도), 버프·디버프 책략은 대상에게 무언가 달라졌을 때만 경험치(같은 버프를 같은 턴으로 다시 걸면 없음, 장구로 더 길면 있음, 회복·병법 회복·해제도 같음) — 사용자 11-17
- `internal/core/engine.go`(`Engine.pooling·pool·pooled`, `Apply`)·`internal/core/growth.go`(`xp`, `flushXP`): 한 명령(공격·책략·아이템) 동안 얻은 경험치를 장수별로 모아 명령 끝에 한 번씩 줌 — 사용자 11-17: 5명에게 버프를 걸면 경험치가 5번 뜨던 것을 행동이 끝날 때 한 번에, 공격·방어도 마지막에
- `internal/content/vocab.go`(`start_buff:`·`crush`·`scorn`·`plain:` 효과, `clear_marks` 책략 효과)·`internal/core/engine.go`(`startStatus`)·`internal/core/combat.go`(`crush`, `damage`의 안하무인, `boost`·`strike`의 화덕성군, `spell`의 지형정비)·`internal/core/battle_events.go`(`clearMarks`)·`internal/gui/battle_log.go`·`internal/core/officer_traits_test.go`: 패기(나설 때 한 번 5능력 +20%), 위진화하(가득 찬 적을 한 번에 퇴각시키면 주변 8칸 적 5능력 -20%), 안하무인(무력 10 이상 낮은 적의 물리 피해 절반), 화덕성군(화염 책략에 지형 보정·치명·불씨 없음), 지형정비(아군 주변 3×3 불씨·물웅덩이·돌무더기 제거) — 사용자 11-17
- `internal/content/content.go`(`Character.TraitAt`)·`internal/content/spawn.go`(`PlannedTraits`)·`internal/content/validate.go`: NPC가 정해진 레벨부터 갖는 특성 — 조조 패기 15, 패도 35(전에는 첫 전투부터 매턴 패기)
- `assets/data/traits.json`·`skills.json`·`classes.json`·`characters.json`·`characters_story.json`: 패기(`ambition`, 1000)를 나설 때 한 번으로, 매턴 버프는 패도(`hegemony`, 1500, 패기 선행)로 분리; 유비 패기, 관우 위진화하(1500, 위압 선행), 장비 안하무인(1500, 호통 선행), 조운 일신시담(1500, 일기당천 선행, 홀로일 때 +20%), 미축 화덕성군(1500), 간옹 흥돋우기(1500, 인접 사기), 손건 발빠른사신(1000, 이동력 +2), 지균은 순발만·1500, 강론 1000, 진지고수 30%·1200, 응급처치 병법치 10, 선술사 배울 거리에 지형정비(1000, 책략 병법치 20) — 사용자 11-17
- `internal/content/spell_costs_test.go`: 응급처치만 병법치 12 아래(10)를 허용
- `assets/scenario/hero/stage19.json`: 연주 전투의 적이 처음부터 모두 공세(곽도·장합 부대가 2·4라운드에 공세로 바뀌던 이벤트의 `ai` 동작 삭제) — 사용자 11-17
- `internal/core/combat.go`(`crush`)·`assets/data/traits.json`(`awe`): 위진화하를 위압 선행으로 두고, 조건 없이 적을 퇴각시키면 주변 8칸 적에게 역패기(5능력 -20%) — 사용자 11-17
- `internal/content/vocab.go`(`plain:` → `immune:`)·`internal/core/combat.go`(`strike`)·`assets/data/traits.json`(`fire_star`): 화덕성군은 화염 책략에 피해 자체를 입지 않음 — 사용자 11-17: 이름이 화덕성군이니
- `assets/data/traits.json`·`characters.json`: 일신시담 +10%(일기당천과 합쳐 +20%), 흥돋우기 → 호인, 인덕 → 용인술, 손건은 발빠른사신 대신 기존 신속(매 자기 차례 이동력 +2 버프) — 사용자 11-17
- `internal/scenes/scenes.go`(`Scene.NoFocus`)·`internal/gui/scene.go`·`assets/scenes/ch19.json`(`NoFocus: c19-yj10b`): 초점을 따라가지 않는 노드 목록 — 기본은 마지막 동작·대사의 배우를 따라가고, 적힌 노드에서는 카메라가 하던 구도를 지킴. "문추, 네 이놈!"에서 관우→문추→관우로 오가던 것 — 사용자 11-17
- `internal/core/formation.go`(`attributes`, `DeputyBlend`이 부관 매력도 돌려줌)·`internal/content/vocab.go`(`deputy_charm` → `deputy_plus`)·`internal/gui/unit_window.go`·`deputy_window.go`·`assets/data/traits.json`(`benevolence`)·`internal/testdata/mini/traits.json`·`internal/core/core_test.go`: 용인술은 주장 매력 +20 대신 부관의 모든 능력치를 +10으로 보고 섞음 — 관우 부관일 때 유비 공격 999→1268(전에는 1163). 부관이 낮던 능력도 +10으로 넘으면 섞임 — 사용자 11-17: 용인술이 너무 약함
- `internal/content/terrain.go`(`Ground.Wet`·`State.Wet`·`CellProps.Wet`)·`assets/data/game.json`(물·여울·물웅덩이 `Wet`)·`internal/testdata/mini/game.json`·`internal/content/vocab.go`(`wet_factor`, `ward:`)·`internal/core/rules.go`(`terrain`)·`internal/core/combat.go`(`damage`)·`assets/data/traits.json`(`swim`)·`characters_story.json`(주창)·`internal/core/officer_traits_test.go`: 주창 고유 특성 수영(1000) — 물·여울·물웅덩이에서 지형 보정 +20%, 수계 책략 피해 절반 — 사용자 11-17
- `assets/scenes/ch19.json`(`c19-yj13`): 문추를 쓰러뜨리는 관우의 마지막 일격을 좌베기에서 첫 공격과 같은 내려치기(`cleave`)로 — 사용자 11-17
- `assets/data/characters_story.json`(주창): 고유 특성에 신속(매 자기 차례 이동력 +2 버프) 추가 — 사용자 11-17
- `assets/data/skills.json`·`traits.json`·`classes.json`·`internal/content/class_pools_test.go`: 도발(책략·특성) 삭제, 교란은 인접 1기에서 2칸 안 1기로(근접 → 사거리 1~2) — 사용자 11-17: 적병 특성 도발·교란이 너무 약함
- `internal/content/vocab.go`(`ambush_factor`)·`internal/core/rules.go`(`terrain`)·`assets/data/traits.json`(`mountain_footing`)·`characters_story.json`(유벽)·`internal/core/officer_traits_test.go`: 유벽 고유 특성 산악지형보조(1000, 산·숲에서 지형 보정 +5%)와 지계강화 — 사용자 11-17
- `internal/core/engine.go`(`Apply`): 시험 중 엔진이 패닉으로 `InternalError`를 내면 호출 스택을 오류에 붙임 — 한 번만 나고 재현 안 된 B15·B16 nil 오류를 다음에 잡도록
- `internal/gui/campaign_e2e_test.go`(`TestCampaignEndToEnd` 새, `SRPG_E2E=1`)·`internal/gui/render_test.go`(`TestMain`)·`internal/gui/game.go`(`fastTest`)·`internal/gui/campaign_auto.go`(`campaignPrep`, 시험 모드에서 결과 화면·창 대기 생략): srpg-gui와 같은 게임 루프(`ebiten.RunGame`)에서 새 게임(일반)을 디버그 자동실행으로 엔딩까지 플레이하는 통합 시험. 재생 32배, 학습 모델이 이 데이터로 학습되지 않았으면 탐색 플레이어가 후보 하나(바로 1순위)로 둠 — 사용자 11-17: 스토리 끝까지 깨는 최종 통합 테스트
- `internal/autoplay/variety.go`·`variety_test.go`(새): 통합 시험의 출진 준비 — 시드 하나로 출전 장수·부관 무작위, 아직 안 끼운 보물 먼저, 부관임명 최우선, 나머지 특성은 무작위 목표(선행부터, 특성치 모으기), 다시 할 때 새로 뽑고 다섯 번째는 탐색 플레이어 준비. 끝나면 찍은 특성·끼운 보물·부관·출전 횟수를 보고 — 사용자 11-17
- `assets/data/game.json`(`casual` 쉬움: 적 강도 -0.30, 경험치 150%, 목록 맨 앞)·`internal/gui/campaign_e2e_test.go`: 쉬움 난이도 추가, 통합 시험은 쉬움으로 — 사용자 11-17: GUI 시험은 흐름만 통과하면 되고 쉬움 모드도 필요(불사는 생존·사망 갈림길을 막아서 쓰지 않음)
- `Makefile`(`e2e`, `E2E_SEED`·`E2E_MINUTES`): `make e2e`로 쉬움 처음부터 엔딩까지 통합 시험 — 사용자 11-17
- `internal/content/content.go`(`Difficulty.DealtPct`·`TakenPct`)·`validate.go`·`internal/core/combat.go`(`damage`)·`assets/data/game.json`(쉬움 120%·80%)·`internal/core/officer_traits_test.go`·`internal/content/officer_traits_data_test.go`·`internal/gui/campaign_e2e_test.go`(패배 이유 기록): 쉬움에서 아군이 주는 피해 +20%, 받는 피해 -20%(일기토는 따로 진행되어 그대로) — 사용자 11-17: 쉬움이 별로 안 쉬움
- `assets/scenario/hero/stage21.json`(유벽·남문 군사 `flee` GoalArea 2, 부목표 `fled:liupi` "유벽이 남쪽 성으로 무사히 빠져나간다", `liupi-falls`는 빠져나가면 나오지 않음)·`docs/fullstory.md`·`internal/core/b21_liupi_test.go`: 유벽이 남쪽 성 칸을 차지해 유비가 승리 칸에 못 들어가던 것을, 유벽은 성에 닿으면 싸움터를 떠나게 — 사용자 11-17
- `assets/data/equipment.json`(`dilu` 적로·`yang_youji_bow` 양유기의 활·`formation_manual` 진법서·`silk_robe` 비단 도포·`golden_breastplate` 금흉갑·`mengde_book` 맹덕신서·`meteor_hammer` 유성추·`white_feather_fan` 백우선·`crane_robe` 학창의·`zhuge_kerchief` 제갈건, 청공검 → 청홍검 이름, 의천검 설명에 보법 30%p)·`assets/data/traits.json`(장비 전용 백보천양·풍채·금흉·신서·유성·학창·윤건): 22~27장 새 장비, 아이콘은 기존 그림을 빌림(D5) — 설계 _design_22_27.md "새 장비"
- `internal/content/vocab.go`(`hit_status:`·`double_ward`·`charm`·`mana_max`·`mana_plus`)·`internal/core/combat.go`(`blow.second`, `strike`)·`rules.go`(`stats`)·`formation.go`(`attributes`, `DeputyBlend`)·`internal/core/gear_ch22_test.go`(새): 맞히면 반드시 상태이상(유성추 봉격 2턴), 연타 둘째 타 막기(금흉갑), 매력 +(비단 도포, 최대 병력·부관 보정률), 최대 병법치 +(제갈건), 차례마다 병법치 회복 +(맹덕신서) — 새 장비 효과를 일반 효과 키로
- `docs/data-item.md`·`logic-traits.md`·`logic-combat.md`·`logic-growth.md`·`plan/_decision_22_27.md`: 새 효과 키와 22~27장 장비, 구현 결정(칸 배치·청홍검·제갈량 주인 보류) 기록
- `assets/data/characters_story.json`(새 인물 28: 이적·곽준·위연(합류), 단복, 유표·채모·채중·채화·괴월·향랑·유기·장무·진손·송충·문빙·장윤, 조순·하후은·하후걸, 감녕·노숙, 미 부인·감 부인·동자·제갈균·군량관·노파·호족; 서서·제갈량 Playable과 배울 특성, 제갈량 시작 장비 백우선·학창의·제갈건)·`assets/data/equipment.json`(양유기의 활 `Owner: yiji`)·`assets/data/game.json`(진영 `jing` 형주)·`assets/data/characters.json`(유비 3장 초상 조건 `flag:ideal` → `flag:flag-mode-virtual`): 22~27장 인물 기반, 그림은 빌림 — 설계 _design_22_27.md, 결정 _decision_22_27.md [기반]
- `assets/scenario/hero/scenario.json`·`story22~27.json`·`story25v~27v.json`(새): 22~27장 뼈대(장면·자리 표시 나레이션, 합류·떠남), 24장 융중대 대사와 모드 판정(`flag-mode-yanyi`·`flag-mode-virtual`, 「빠른 길」/「느린 길」), 25장 공통 S#1·S#2와 갈래, 두 결말의 「2장 주유천하 / 끝」과 `end` — 장 담당 에이전트가 채울 틀
- `internal/content/scenario.go`(`Chapter.Number`·`ChapterNumber`, 갈래 장 전투 순번)·`content.go`(`LastBattleOrder`)·`internal/gui/hud_corner.go`·`scenario.go`·`save_window.go`·`internal/content/scenario_test.go`·`internal/core/mode_longzhong_test.go`(새)·`docs/data-scenario-node.md`: 장 번호를 ID 숫자로, `25v` 같은 갈래 장은 같은 번호 장이 열릴 때의 순번에서 전투를 다시 세 가상 B25V~B27V도 연의와 같은 레벨 — 갈래 장이 「제 28 장」·28번째 전투로 잡히던 것
- `docs/data-speech-style.md`: 형주·적벽 사람들 말투 표
- `internal/content/content.go`(`Stage.Groups`·`AllyGroup`·`GroupAt`·`GroupOf`·`InArea`, `BattleEvent.Every`, `Spawn.HPPct`, `BuffAilments`)·`validate.go`(`validateGroups`)·`battle_events.go`·`cond.go`(조건 `since:`)·`spawn.go`·`internal/core/deployment.go`·`battle_events.go`·`cond.go`·`engine.go`·`api.go`·`types.go`(`State.Fired`)·`internal/gui/deployment.go`·`events.go`·`player.go`·`internal/cli/play.go`: 출전 무리(무리의 필수 장수는 제 구역 칸에만), N라운드마다 다시 도는 이벤트 `Every`, 이벤트 뒤 라운드를 세는 `since:`, 처음 병력 비율 `HPPct`, `buff`로 혼란·봉책·속박·봉격 — 22~27장 강하·박망파·신야·장판파·강릉 전투(설계 _design_22_27.md)를 데이터로 쓰려고
- `internal/core/split_sortie_test.go`·`event_waves_test.go`·`internal/content/stage_mechanics_test.go`·`cookbook_test.go`(새): 위 기능 테스트와 요리책 JSON 블록 로드 검증 — 장 담당이 그대로 옮겨 쓸 수 있게
- `plan/_engine_22_27.md`(새)·`plan/_decision_22_27.md`([엔진] 결정)·`docs/data-scenario-node.md`·`docs/logic-battle-event.md`·`docs/logic-campaign.md`: 22~27장 전투 장치를 스테이지 JSON으로 쓰는 요리책, 새 필드·조건 문서 — 장 담당 에이전트의 기준

## 2026-11-17 24장 삼고초려·박망파 구현

- `assets/scenario/hero/story24.json`: 자리표시 줄을 설계(`plan/_design_22_27.md` 24장) 대사로 채움 — S#1 양양 연회(비육지탄), S#2 신야 관청(서서의 천거, "주공"으로 고침), S#3 초가 앞 세 방문을 장면 셋(가을·눈 오는 날·이듬해 봄)으로, 셋째에 공명의 「큰 꿈을 누가 먼저 깨는가」, S#4 융중대는 기존 `c24-mode`·`c24-path`·`c24-join` 그대로, S#5 박망 출전(검과 인수를 넘김), 전투 노드 `c24-battle`(B24), S#6 성문의 술상, S#7 유기의 누각(사다리), 끝 `c24-bowang` 플래그 — 22~27 설계 반영
- `assets/scenario/hero/stage24.json`·`maps/map24.json`(새, 원본 `tools/mapgen/layouts/hero/stage24gen.py`·`map24.txt`·`stage24.txt`): B24 박망파 30×24. 북동 여울→남서 길(2칸 폭 계단), 북서 예산(구릉·산), 남동 안림(숲), 북동 강. 무리 셋(본대 유비·조운, 예산 관우와 둘, 안림 장비와 둘). 개전 컷신: 조운이 하후돈과 세 합 뒤 거짓으로 물러나고 하후돈이 쫓고, 우금이 말리고 이전이 늦고, 관우·장비가 불을 질러 길가 아홉 구역에 불이 번지고(3라운드 뒤 그을음, 복병 틈 둘), 하후돈이 대열 가운데로 물러나며 전원 혼란 2턴. 적 모두 병력 절반, 길 무리는 여울 너머로 달아남. 승리 하후돈 격퇴(달아남 포함), 부목표 건너기 전에 격퇴 → 상급 인수, 관우 대 이전 일기토(이전 퇴각), 보상 2000·유성추 — 설계의 "가벼운 전투"
- `assets/scenes/ch24.json`(새): 아홉 장면 배치(연회 `S_mansion`, 관청 `S_xiaopei_office`, 초가 `S_vil_peace` 셋은 장면 `Grass`로 계절, 초가 안 `S_house`, 성문 `S_castle_out_open` 술상 소품, 누각 `S_garden`) — 기존 장면 맵 재사용
- `plan/_decision_22_27.md`: [24장] 결정 넷(제갈량 출전은 선택, 세 방문과 계절, 박망파 맵과 불, 서서 호칭)

## 2026-11-18 연의 25~27장(불타는 신야·장판파·적벽과 화용도) 구현

- `assets/scenario/hero/story25.json`: 연의 25장 자리표시를 설계 대사로 채움 — S#3 신야 관청(공명의 "빠른 길" 줄은 `choice:c24-path=빠른 길`일 때만, 아니면 융중대 설득을 되받는 줄로 갈래 `c25-c-path`), S#4 백하 둑(하비 거리·하비 성 밖 회상 장면 둘을 끼움), S#5 신야 성 안 밤과 백하 나루(관우 "……터라."를 더함), B25 출전, S#6 강 건너 언덕, 끝에 관우·제갈량 `leave`(강하로 먼저 감) — 설계 연의 25장
- `assets/scenario/hero/story26.json`: S#1 양양 성문, S#2 당양 무너진 마을(미 부인은 화면 밖으로, 하후은을 한 번에 베고 `grant` 청홍검 → 조운, "……부인?"·"청홍……" 두 줄을 더함), B26 출전, S#3 장판교 동쪽 진영(손건이 서서가 잡혔다고 전함) 뒤 기존 `c26-leave-xushu` — 설계 연의 26장
- `assets/scenario/hero/story27.json`: S#1 강하 나루(관우·제갈량 `join`), S#2 시상, S#3 곽준(기존 `c27-join-huojun`), S#4 적벽 강 위(관우 `leave`, 화용도 끝), B27 출전, S#5 화용도 길 끝, S#6 강하 진영(관우 `join`) 뒤 기존 끝 카드 — 설계 연의 27장
- `assets/scenario/hero/stage25.json`·`maps/map25.json`(새, 원본 `tools/mapgen/layouts/hero/stage25gen.py`·`map25.txt`): B25 신야 26×24. 북동 신야성을 불타는 울타리·집이 두르고, 들판에 물웅덩이, 남동쪽에 넘친 백하(물·여울). 무리 둘(본대 남서 유비와 다섯, 둑의 군사 남동 관우·미축과 둘). 조인군 전원 병력 70%·능력 −30%·`flee`로 북서쪽 끝(구역 20), 조인 무리는 이동 −2, 허저는 약화 한 턴. 들판에 아군이 들면 허저·기병이 `react`로 돌아섬. 승리 조인 격퇴(빠져나가도), 부목표 빠지기 전 격퇴 → 금흉갑, 장비 대 허저 일기토(허저 퇴각), 보상 2000 — 화공·수공 뒤의 추격전
- `assets/scenario/hero/stage26.json`(새, 원본 `tools/mapgen/layouts/hero/stage26gen.py`): B26 장판파, 맵은 가상 담당이 만든 공유 `maps/map_changban.json`. 조운 혼자 서북쪽 마을(칸 하나짜리 무리), 본군 일곱 다리 동쪽 어귀. 들판에 문빙·장합·허저와 병사(대부분 `hold`), 남쪽 숲길 셋, 조순의 호표기가 다리 서쪽 머리로 `march`·3·6라운드에 넷씩(`Every`). 승리 조운이 진영 도착, 패배 조운·장비 퇴각·적이 진영·20턴. 부목표 여울로 돌지 않기 → 거울갑옷. 끝에 장비가 다리 위에서 호통, 하후걸이 떨어지는 컷신 — 조운의 돌파
- `assets/scenario/hero/stage27.json`·`maps/map27.json`(새, 원본 `tools/mapgen/layouts/hero/stage27gen.py`·`map27.txt`): B27 화용도 28×26 밤. 남동 불타는 오림 수채, 가운데 갈대 늪(여울·갈대·진흙 물웅덩이)과 둑길, 북서 세 칸 길목. 무리 둘(본군 남동 유비와 다섯, 복병 북서 장비와 둘). 조조·허저·장료·서황, 보병 열, 기병 넷 모두 병력 60%·`flee`. 조조가 길목 앞에 오거나 3라운드면 장비가 외치고 허저·장료가 덤빔, 본군이 늪에 들면 서황·기병이 돌아섬. 일기토 장비 대 허저(무승부), 조운 대 서황(서황 퇴각). 부목표 빠지기 전 격퇴 → 맹덕신서·의천검, 보상 2500 — 적벽에서 진 조조를 붙들고 쫓는 싸움
- `assets/scenes/ch25.json`·`ch26.json`·`ch27.json`(새): 장면 배치(25장 공통 S#1 유표의 침소 `S_xuzhou_room`·S#2 신야 길목 `S_road` 포함). 기존 장면 맵 재사용(관청 `S_xiaopei_office`, 둑·나루·강하 나루·적벽 `S_bridge`, 회상 `S_xiapi`·`S_castle_out`(`memory`), 신야 성 안 `S_castle_town` 밤 큰불, 언덕 `S_road` 원경 `burning_city`, 양양 성문 `S_castle_out`, 당양 `S_village_burnt`, 진영 `S_guangling_camp`, 시상 `S_xuzhou_hall`, 화용도 `S_field_road` 밤)
- `plan/_decision_22_27.md`: [25장]·[26장]·[27장]·[25~27장] 결정 여덟(공명의 갈래 줄, 장면 맵, B25 이동 −2, 관우·제갈량 leave/join, B26 부목표와 보상, 하후은 장면, B26 수 줄임, B27 복병 조건)
- `story25v.json`: 가상 25장 S#3 신야 관청(신야를 태우지 않음, 제갈량·관우·관평·주창 떠남)·S#4 양양 성문 앞·B25V 출전·S#5 장판교 동쪽 진영(하후은 일기토를 치렀으면 조운이 청홍검을 찬다)을 채웠다 — 설계 `plan/_design_22_27.md` 가상 25장을 게임에 넣음
- `stage25v.json, maps/map_changban.json, tools/mapgen/layouts/hero/map_changban.txt`: B25V 장판파(36×22, 연의 B26과 같은 맵) — 피난민 여섯 무리(동맹 `run`)가 다리를 건너면 승리·하나라도 잃으면 패배, 호표기 매 턴 셋, 4턴 문빙·5턴 여울 호표기·7턴 장합·10턴 조조·허저·장료, 조운 대 하후은 일기토, 조조 격퇴 → 맹덕신서·의천검, 끝에 장비가 다리를 끊음 — 들판에서 버티는 가상 장판파
- `story26v.json`: 가상 26장 S#1 강릉 성문(곽준이 문을 엶)·S#2 강릉 관청(위연)·B26V·S#3 강릉 성문(곽준·위연 합류), 관우 셋이 전투에서 못 돌아왔을 때의 이야기 `join` — 강릉 수비전 대본
- `stage26v.json, maps/map26v.json, tools/mapgen/layouts/hero/map26v.txt`: B26V 강릉 수비전(28×26) — 목책 진채 셋과 강릉군 동맹 AI(진채 무너짐 규칙), 위연·곽준 동맹 AI, 3턴마다 보병 넷, 6턴 장윤의 배, 9턴 관우·관평·주창 합류, 13턴 급보·15턴 조인 퇴각, 위연 대 문빙·관우 대 조인(13턴 뒤) 일기토, 부목표 진채 지킴 → 상급 인수·장윤 → 비단 도포 — 설계 B26V
- `story27v.json`: 가상 27장 S#1 연합 진영(제갈량 복귀)·B27V·S#2 양양 관청·2장 끝 카드 — 가상모드 2장의 끝
- `stage27v.json, maps/map27v.json, tools/mapgen/layouts/hero/map27v.txt`: B27V 양양 공방전(34×28) — 성벽·서문·남문·수문, 진채 넷, 주유·감녕·황개·유기 동맹 수군, 채모 수군, 조조 본대(3턴마다 여섯, 10턴 조조), 감녕이 채중·채화를 벰, 유기 대사로 수문 수군 둘이 돌아서고 수문이 열림, 장비 대 허저·관우 대 장료 일기토, 부목표 진채 넷 → 상급 인수·채모 → 보검 — 설계 B27V
- `assets/scenes/ch25v.json, ch26v.json, ch27v.json`: 가상 25~27장 장면(신야 관청·양양 성문·장판교 진영·강릉 성문·강릉 관청·연합 진영·양양 관청), 기존 장면 맵 재사용 — 대본 장면 배치
- `plan/_decision_22_27.md`: [25v장]~[27v장] 구현 결정(공유 맵, 피난민·진영 손질, 청홍검, 강릉·양양 짜임, 채모 보상 보검, 시험 길) — 설계에 없던 선택 기록

## 2026-11-18 22장 유표의 손님·강하 전투 구현

- `assets/scenario/hero/story22.json`: 자리표시를 설계(`plan/_design_22_27.md` 22장) 대사로 채움 — S#1 양양 관저 대청, S#2 환영 연회, S#3 유표의 서재, S#4 신야 관청(관우 별동대, 군량관 "추가 배급 없음", `party:gaoshun`이면 고순이 미방을 믿어 달라 말려 관우가 참고 아니면 꾸짖는 서신), 탐험 뒤 `c22-rice`(군량 도착: 고순 갈래는 "장부에 없는 쌀"), B22, S#5 강하 싸움터(채중을 물리쳤는지 `flag-b22-caizhong`로 활 있는/없는 판본), 이적 합류, 적로 `grant`(조운 일기토 여부로 대사만 갈림), `c22-mifang` 곳간 앞(고순 갈래: 관우가 절하고 `flag-guanyu-mifang`) — 22장 구현
- `assets/scenario/hero/stage22.json`·`maps/map22.json`(새, 원본 `tools/mapgen/layouts/hero/map22.txt`): B22 강하 24×28, 가운데 강(배로만), 북쪽 언덕 장무 진채·남쪽 갈대밭 뒤 진손 진채·동쪽 끝 나루·북서 숲. `Groups` 본군 6(유비)·별동대 4(배 위, 관우·고순), 기각지세 `Every: 3` 증원, 대장이 쓰러지면 나루로 `flee`·물길을 막으면 항복(`remove`), 두 대장 뒤 아군 차례에 복면 습격(채중·채화·궁병 넷·보병 셋, `taishan`)·이적 전투 `join`·목표 바꿈(여섯 턴 `since:ambush>=6` 또는 둘 격퇴), 채중이 쓰러지면 복면 무리가 숲으로 달아남, 일기토 조운 대 장무·관우 대 진손(사망), 부목표 배 → 상급 인수·채중 → 양유기의 활, 보상 1500 — 1단계 승리는 `since:ambush`를 붙여 습격 전에 끝나지 않게
- `assets/scenario/hero/explore22.json`(새): 신야성 탐험(소패 맵 `S_xiaopei`·`S_xiaopei_office` 재사용) — 미방 곳간 앞 "쌀은 제가 셉니다", 양양 감시역 관리, 주민, 행상(`ye`), 관우에게 말을 걸어 출진
- `assets/scenes/ch22.json`(새): 일곱 장면(`S_ye_hall` 관저, `S_council` 연회, `S_xuzhou_room` 밤 서재, `S_xiaopei_office` 관청 둘, `S_field_road` 싸움터, `S_xiaopei` 곳간 앞)
- `plan/_decision_22_27.md`: [22장] 결정 여섯(적로 grant, 복면 부목표, 이적 join, 적 수 줄임, 군량 도착·탐험 맵, 복면 진영색). 측정(_balance ai, 시험 묶음은 23장 이후를 뺀 사본): 어려움 3/6, 쉬움 4/4

- `assets/scenario/hero/story23.json`: 23장 자리표시 줄을 대본으로 채움 — S#1 양양 성문 밖(유표가 적로를 돌려줌·이적의 귀띔), S#2 신야 저잣거리(단복의 노래 → 회상 장면 `c23-flash` 영천 → 단복의 통성명), S#3 신야 관청(조인의 진 급보), 전투 `c23-battle`(B23), S#4 신야 성루(서서의 본명) 뒤 `c23-join-xushu` — 설계 `plan/_design_22_27.md` 23장을 게임에 넣음
- stage23.json(새): B23 신야 전투·팔문금쇄진 — 문 여덟(보병 둘·궁병 하나, `hold`, 맞으면 양옆 문이 `march`), 축(장창병 넷)·깃발수, 개전 방어 +20, 사문·상문 매복 기병 셋, 깃발수가 쓰러지면 버프 걷기·혼란 한 턴·`assault`·조인 출진·`goals`로 목표 "조인을 물리친다", 16턴에 조인이 참지 못하고 나옴, 조인 병력 30% 아래면 이전이 구하러 옴, 조운 대 이전 일기토(이전 퇴각, `DuelFirst`), 단복 `Party` AI 손님, 패배 단복·신야성, 25턴, 부목표 진법서, 보상 1500 — 설계 B23
- maps/map23.json(새), tools/mapgen/layouts/hero/map23.txt(새): 26×26 들판, 울타리 두 겹의 팔문진(바깥 문 여덟, 안쪽은 동남쪽만 열림), 남쪽 신야성과 언덕, 북쪽 조인 본진·북동쪽 이전 진채 — B23 맵
- assets/scenes/ch23.json(새): 23장 장면 여섯(양양 성문 밖=서주성 앞 맵, 저잣거리=소패 성 안, 회상=불탄 마을 memory, 관청=소패 관청, 성루=백문루 노을) — 장면 맵은 있는 것을 다시 씀(D5)
- plan/_decision_22_27.md: [23장] 결정 여섯 덧붙임 — 진 모양·두 단계 목표·조인 출진 턴·깃발수·적로·회상과 본명

## 2026-11-18 망탕산 일기토는 채양이 선 자리에서

- `internal/content/content.go`(`Step.By`), `battle_events.go`(`validateCutscene`), `internal/core/battle_events.go`(`playCutscene`·`standing`·`shift`): 컷신 `move`가 `To` 대신 `By`(유닛)를 받으면 그 유닛이 그때 서 있는 곳 옆 칸으로 걸어가 그쪽을 보고, `face`도 `By`로 그 유닛을 봄. 같은 거리의 빈칸이 여럿이면 걷는 유닛 쪽 칸 — 사용자: 채양이 북쪽에서 "기병도 올려 보내라" 하다가 관우가 나타나면 일기토 전에 고정 칸(16,16)으로 사라짐
- `assets/scenario/hero/stage20.json`(`cai-duel`): 채양은 제자리, 관우가 채양 옆으로 걸어가 서로 마주 보고 일기토

## 2026-11-18 장비 찬 채 들어오는 장수는 획득 카드 없이, 여남 악진은 기병 뒤로

- `internal/gui/acquire.go`(`wornAway`), `game.go`(`record`): 이야기가 일행에 없는 장수에게 곧바로 채운 장비(`grant`의 `Character`)는 획득 카드·알림을 띄우지 않음 — 사용자: 출진하는데 갑자기 적토마 습득이 뜸(관우는 B20 도중 합류). 일행에 있는 장수(적로·청홍검)는 그대로 보임
- `assets/scenario/hero/stage21.json`: 악진을 (10,3)→(10,2) 성문 앞으로 물리고 기병 셋을 그 앞 한 줄로 — 시작하자마자 유비 옆에 붙어 첫 턴에 조운 일기토(악진 퇴각)로 끝나던 문제(사용자: 악진 일기토가 지나치게 쉬움). `_stageneural -node c21-battle -player neural -seeds 6 -difficulty normal` 5/6 → 3/6; 일기토에 `hp:yuejin<50`까지 걸면 0/6이라 빼 둠

## 2026-11-18 여남 성 밖 병력은 라운드로, 거록 고람은 떠벌이

- `assets/scenario/hero/stage21.json`: 허저 "남문을 통과할 수 있을 것 같으냐!"(남문밖에 길이 없어 "나올 줄 알았다"가 뻔함). "남문 밖" 구역을 문 앞 5×3에서 성벽 남쪽 강 북쪽 전체(0,16 20×10)로 — 유비가 지나쳐 버림. 들판·여수 강가·남쪽 기슭 도착으로 나오던 동쪽 숲 복병·관우 장비 합류와 하후연·강 건너 복병을 3·5·6라운드로, 장합 기병을 남문 밖 도착에서 떼어 4라운드로; 구역 3·4·5 삭제 — 사용자: 가만히 있다가 유벽 퇴각 뒤 천천히 내려가니 너무 쉬움
- `assets/scenario/hero/stage09.json`(`gaolan-boast`·`zhanghe-out`·`gaolan-blurts`): 고람 대사 셋 — 2라운드 허세, 4라운드 장합 출진 뒤 허세와 봉기의 "자중하시오", 처음 맞으면(`hp:gaolan<100`) 계교의 국의 노병 팔백을 흘리고 봉기가 막고 유비가 서두름. 21장 여남에서 고람이 만총 대신 떠벌이가 될 복선 — 사용자 승낙
- `tools/mapgen/layouts/hero/map21gen.py`(새), `map21.txt`, `maps/map21.json`, `stage21.json`: B21 맵을 20×32에서 20×52로 — 성(0~15행)은 그대로, 남문 밖 들판에서 산에 둘린 골짜기로 좁아져 동쪽 샛길·서쪽 골짜기·여수(다리 10, 여울 14)·서쪽 굽이를 지나 (9,49)의 작은 성까지. 복병 3(동쪽 숲)·4(장합)·5(관우·장비·하후연)·6(강 건너)·7(굽이, 새)·8(성 앞, 새)라운드, 북문 증원 3·5·7·9 → 3·6·9, 턴 제한 25 → 30, 유비·간옹 대사 넷 — 사용자: 맵이 너무 짧음, 좁고 길게. 측정: `_balance ai` 0/3, `_stageneural neural` 어려움 0/6·쉬움 0/4(쉬움은 네 판 모두 31라운드 시간 초과로 유비 생존 — 학습형 AI가 새 맵에서 남쪽으로 가지 않음). `stage21gen.py`는 맵을 빼면 더는 지금 stage21.json을 만들지 않음(오래된 생성기)

## 2026-11-18 여남 조조군 부관을 만총에서 고람으로

- 결정: 21장 여남(B21)의 악진 부관과 S#3 북문 안 대사의 계책 떠벌이를 만총에서 고람으로 바꿈 · 이유: 9장 거록에서 입 가벼운 수다쟁이로 그려 둔 고람의 복선("21장 여남에서 조조군으로 다시 나와 계책을 떠벌린다")을 잇기 위해(사용자 결정). 정사에서 고람은 관도에서 장합과 함께 조조에게 항복해 조조군 장수가 됨
- `assets/scenario/hero/story21.json`·`tools/mapgen/layouts/hero/stage21gen.py`: `c21-g05`(유비 "……악진. 원소 밑에 있던 고람까지.")·`c21-g06`·`g07`·`g09`(고람이 허도의 깃발·군호와 관우·장비를 떼어 놓는 계책을 자랑하다 "진짜는……"에서 끊김)·`c21-g10`(악진 "고 장군, 말은 그쯤 하시오!")
- `assets/scenario/hero/stage21.json`(`Deputy: gaolan`)·`assets/scenes/ch21.json`·`tools/scene_maps/ch21_scenes.py`(장면 캐스트 `고람`, `Faction: wei`): 부관·장면 인물 교체. `characters_story.json`의 `manchong`은 다른 곳에 쓰이지 않아 삭제
- `docs/fullstory.md`·`logic-traits.md`·`data-speech-style.md`(고람 항목 새로)

- 결정: 패기(`ambition`)는 책략 — 패기를 가진 장수가 패기 책략으로 자신에게 공격·정신·방어·순발·사기 버프를 건다 · 이유: 개전 시 자동 버프가 아니라 직접 쓰는 책략이어야 한다는 사용자 지시. 매 차례 버프는 패도가 맡는다
- `assets/data/traits.json`(패기: `strategy`, 효과 없음)·`skills.json`(`ambition` 책략, MP 36, 3턴, 자신)·`internal/content/vocab.go`·`internal/core/engine.go`(쓰는 데가 없어진 `start_buff:` 효과와 `startStatus` 안의 반복 삭제)·관련 시험 셋
- 결정: 장판파(25v) 피난민은 민중 도트와 "민중" 군으로, 양양 공방전(27v)의 유기 함대는 "유기군"으로 · 이유: 피난민이 경보병 도트·유비군 차례로, 유기 함대가 유비군으로 나왔다(사용자 지적)
- `assets/data/characters_story.json`(`villager`에 `Sprite: commoner_man`, `villager_woman`·`villager_elder` 새로)·`assets/scenario/hero/stage25v.json`(피난민 여섯을 세 모습으로, `Faction: han`, `Armies`에 민중)
- `assets/data/game.json`(`liuqi` 진영)·`stage27v.json`(유기 함대 `Faction: liuqi`, 군 이름 유기군)
- 결정: 22장 강하의 정체불명 무리는 태산 도적 진영 대신 새 진영 "복면군"(`masked`, 회색)으로 · 이유: 13장 장패의 태산 도적과 이름·색이 겹쳐 어색하다(사용자 지적)
- `assets/data/game.json`(`masked` 진영)·`assets/scenario/hero/stage22.json`(복면 유닛 `Faction: masked`, 군 이름 복면군)
- `stage23.json`, `maps/map23.json`, `tools/mapgen/layouts/hero/map23.txt`: B23 팔문금쇄진을 큰 진영(북쪽 모서리가 전투 영역 밖으로 이어짐)으로 다시 설계 — 울타리에 둘러싸인 남서(분기)·남동(견고) 군사 둘이 서 있는 동안 적 전군 공격·방어 +20%, 퇴각하면 매 턴 −20%, 둘 다 퇴각하면 정신·순발·사기 −15%와 조인의 놀람. 단복이 개전 때 설명. 자동 AI(5시드) 군사 처치 전 0/5 → 둘 다 처치 5/5, 학습 AI 0/4 → 4/4.

## 2026-11-19 눈 오는 날 나무와 덤불은 눈 맞은 그림으로

- 결정: 눈 오는 장면·탐험에서 나무·덤불의 잎은 눈 맞아 하얗고 줄기는 회색조 · 이유: 초원만 희고 나무가 초록으로 남아 눈 온 느낌이 깨졌다(사용자 요청). 눈 버전은 원본 시트를 건드리지 않고 별도 시트로 구워 대나무처럼 시트에 새로 들어오는 나무도 도구를 다시 돌리면 눈 버전이 생기게 했다
- `tools/snow_props.py`(새)·`tools/test_snow_props.py`(새): `index.json`의 흔들림 나무 띠와 `stree_*` 정지 그림을 픽셀 색으로 변환 — 초록(색상 60~170°)은 밝기 구조를 남긴 채 흰색(그늘은 청회색), 갈색(0~55°)은 청회색조, 외곽선은 짙은 청회색, 알파·그 밖의 색은 그대로. 소품군별 규칙표 `PROFILES`, 눈의 양 `--amount`. 대나무는 잎은 연녹빛 흰색, 줄기는 옅은 회녹색(노랑 초록 팔레트를 잎과 나눠 세로로 5픽셀 이어지면 줄기), 잎 없음(a)·조금(b)·전부(c) 세 변형
- `assets/graphics/map/props_snow.png`·`props_snow.json`(새): `<이름>_snow`(대나무는 `_snow_a|b|c`) 그림과 띠(프레임 수·시간·중심점은 원본과 같음)
- `internal/gui/field_snow.go`(새)·`field.go`·`assets.go`·`field_grass.go`·`scene.go`·`explore.go`·`internal/scenes/scenes.go`·`internal/content/explore.go`: 장면·탐험 지역·`MapArt`의 `Snow`(0~1, 0 초과면 켬)를 두고, 켜면 `snowAssets`가 나무 그림 자리에 눈 그림을 넣은 `Assets` 사본(한 번 만들어 둠)을 쓰고 `Grass`가 없으면 눈 오는 날 풀색을 씀. `Snow`가 0~1을 벗어난 탐험 지역은 데이터 검증이 거절. 시험 `TestSnowAssetsMatchTheOriginals`·`TestExploreAreaSnowStaysWithinZeroAndOne`
- `assets/scenario/hero/explore23b.json`(신야성·융중)·`assets/scenes/ch23.json`(`c23-visit2`): `"Snow": 1`

## 2026-11-19 22장 양양 알현·강하 진지 탐험·이적 별가, 번아·유벽은 합류하지 않음

- 결정: 번아는 19장 망탕산에서 장비를 만난 자리에서 서주로 돌아가고(합류 없음), 유벽은 21장 끝에서 작별하며 상급 인수를 건네고 떠난다(합류 없음) · 이유: 사용자 개편안(scenario-22) · 영향받는 문서: fullstory.md(19~23장), 번성 관우 치료는 "서주의 번아가 불려 와"
- 결정: 22장은 양양 인사→관청 다툼→잔칫상(신야를 내리는 줄)→강하 진지 탐험(회의·미방과 군량 대화)→B22→이적의 경고→적로→곳간 앞. 신야 장면·서재·별동대 막사·군량관 장면은 지움. 이적은 "별가", 괴월은 "괴 공"
- `story19.json`·`assets/scenes/ch19.json`·`ch20.json`·`explore20.json`: 번아 작별 두 줄과 걸어 나감, 합류 노드·20장 번아 배역 삭제
- `story21.json`·`stage21.json`·`ch21.json`: 유벽 작별 대사·`grant insu_high`, 합류 삭제, B21 부목표 `liupi` 보상 제거("(유벽이 인수를 남긴다)")
- `story22.json`·`explore22.json`(강하 진지 `S_luzhi_camp`)·`ch22.json`: 새 구조, `story23.json`·`ch23.json`(성문 밖 이적 동행)·`story24.json`·`story25.json`(괴 별가→괴 공)
- `internal/core/campaign_content_test.go`: 유벽·번아 합류 기대를 합류 없음·인수 지급으로

## 2026-11-19 출전 준비 UI 시안

- `reports/sortie-proposal/index.html`: 출전 부대·전체 목록·부대 상세의 슬라이딩 전환과 편성, 전력 열 및 창 취소 동작을 살펴보는 대화형 HTML 시안 — 출전창 개편에 대한 이해와 UI 통일성 검토
- `reports/sortie-proposal/index.html`: 출진·확인 버튼을 닫기 왼쪽으로 이동 — 취소 버튼을 우하단 맨 끝에 두는 배치로 수정
- `docs/plan-sortie-slide.md`: 출전 준비의 세 영역, 편성 제약, 전력 계산 및 검증 범위를 설계 — 구현 전 기존 기능과 개편안의 접점을 정리
- `internal/gui/officer_window.go`: 관리 표 기본 항목에 전력 열 추가 — 장수 단독 전투 능력과 직접 습득한 특성 비용을 한 수치로 확인

## 2026-11-19 UI 닫기·취소 통일성 검토

- `reports/ui-consistency/index.html`·`reports/ui-consistency/*.png`: 주요 창의 버튼 위치와 창 밖 클릭·우클릭·Esc 처리 차이를 실제 게임 캡처와 개선 시안으로 정리 — 실행과 취소의 위치 및 중첩 창의 뒤로 가기 동작을 검토하기 위해
- `internal/gui/sortie.go`·`sortie_slide.go`·`party.go`·`game.go`: 출전 준비를 출전 도트·부대 표·상세의 두 슬라이딩 보기로 바꾸고 화살표 편성 및 닫기·다시 열기 추가 — 선택과 장수 준비를 한 창에서 수행
- `internal/gui/officer_window.go`·`officer_cards.go`: 관리 표와 출전 표의 전력 계산을 공유하고 짧은 상세 화면의 능력 막대 간격 조정 — 전력 비교와 작은 화면의 가독성
- `internal/gui/sortie_slide_test.go`·`uidemo_sortie_slide.go`·`uidemo_sortie_deputy.go`: 전력·편성·전환·닫기 시험과 화면 캡처 데모 갱신 — 동작과 실제 배치 검증
- `docs/presentation-ui.md`: 출전 준비의 새 화면과 전력 정의 기록 — 구현에 맞게 사용법 갱신
- `internal/gui/campaign_auto.go`·`uidemo_sortie.go`: 자동 진행의 부관 상세와 출전 취소 데모를 새 화면에 연결 — 기존 자동 진행과 시연 경로 유지

## 2026-11-19 출전 준비 슬라이딩 시안 보류

- `idea/sortie-slide-prototype.md`: 화면 구성·전력 계산·시험 결과와 당시 코드 변경을 한 문서에 보관 — 사용자가 시안을 다시 검토하기로 함
- `internal/gui/sortie.go`·`sortie_slide.go`·`party.go`·`game.go`·`officer_window.go`·`officer_cards.go`·`campaign_auto.go`·`uidemo_sortie.go`·`uidemo_sortie_deputy.go`·`uidemo_sortie_slide.go`·`sortie_slide_test.go`·`docs/presentation-ui.md`·`docs/plan-sortie-slide.md`: 출전창 개편과 전력 열을 이전 상태로 복원하고 새 구현·설계 파일 제거 — 시안 보류 요청

## 2026-11-20 장면 바깥과 공격 예측·장팔사모 아이콘

- `internal/gui/field.go`·`internal/gui/scene.go`: 장면 바깥 잔디 배경을 없애고 넓은 화면의 캔버스 바깥을 어두운 붉은색으로 통일 — 무대 바깥 색 경계 제거
- `internal/core/api.go`·`internal/core/counter_odds_test.go`: 반격 가능 조건과 명중·치명·연속 공격 확률 제공 및 시험 — 실제 반격 규칙에 맞는 예측
- `internal/gui/command.go`·`internal/gui/uidemo_forecast.go`: 대상과 받는 공격 확률을 위에, 행동자와 반격 확률을 아래에 배치하고 캡처 데모 추가 — 피해 대상별로 결과를 읽기 쉽게 정렬
- `tools/spritetool/assets/ver5-ui/sources/item_spear.png`·`pixels.json`·`assets/graphics/ui/ui.png`: 장팔사모 쇠날을 물결 모양으로 바꾸고 아이콘 시트 재생성 — 무기의 특징을 표현
- `docs/plan-forecast-scene-icon.md`: 변경 범위와 검증 방법 기록 — 구현 설계 보존

## 2026-11-20 공격 예측 영역 구분

- `internal/gui/command.go`: 공격과 반격에 제목을 달고 반격 불가 또는 적 생존 조건을 표시 — 각 수치가 어느 행동의 결과인지 구별하기 위해.

## 2026-11-20 Windows 설치 빌드

- `Makefile`·`tools/windows/installer.nsi`: Windows release 실행 파일과 게임 에셋을 사용자별 폴더에 설치하고 시작 메뉴·제거 항목을 만드는 설치 대상 추가 — Windows에서 설치해 실행할 수 있도록 함.
- `cmd/srpg-gui/main.go`·`main_test.go`: 실행 파일 옆의 에셋 탐색과 경로 우선순위 시험 추가 — 바로가기와 임의의 작업 폴더에서 실행할 수 있도록 함.
- `README.md`·`docs/tools-build.md`·`docs/plan-windows-installer.md`: 빌드 명령·의존성·설치 및 저장 위치와 설계 기록 — 재현과 배포 안내.

## 2026-11-20 Windows 아이콘

- `tools/windows/app.ico`·`app.rc`·`cmd/srpg-gui/icon_windows_amd64.syso`: Android와 같은 그림을 크기별 Windows 아이콘과 실행 파일 리소스로 추가 — 탐색기와 시작 메뉴에서 게임을 식별.
- `tools/windows/installer.nsi`: 설치·제거 프로그램에도 게임 아이콘 적용 — 설치 파일과 제거 항목의 모양을 통일.
- `Makefile`·`docs/tools-build.md`·`docs/plan-windows-icon.md`: 아이콘 재생성 명령과 필요한 도구, 설계 기록 — 원본 변경 시 다시 빌드할 수 있도록 함.

## 2026-11-20 Windows 난독화 없는 비교 빌드

- `Makefile`·`tools/windows/installer.nsi`: garble을 쓰지 않는 Windows release 실행 파일과 별도 설치 파일 빌드 대상 추가 — Defender 탐지를 기존 빌드와 비교.
- `docs/tools-build.md`: 비교 빌드 명령과 결과 경로 기록 — 기존 난독화 빌드를 보존하면서 재현할 수 있도록 함.

## 2026-11-20 Windows 단일 실행 파일

- `Makefile`·`tools/windows/append_assets.py`: 에셋을 포함하는 난독화 없는 Windows release 실행 파일 빌드 추가 — 설치 없이 파일 하나로 전달.
- `cmd/srpg-gui/main.go`·`portable.go`·`portable_disabled.go`·`portable_test.go`: 내장 에셋을 버전별 사용자 캐시에 안전하게 풀어 기존 로더로 읽고 재사용 — 별도 에셋 배포 없이 기존 저장 경로 유지.
- `README.md`·`docs/tools-build.md`·`docs/plan-windows-portable.md`: 빌드와 캐시 동작·설계 기록 — 단일 파일의 사용과 디스크 공간 안내.

## 2026-11-23 수공 3초 데모 (백하 둑 붕괴)

- `tools/floodsim.py`: 둑 붕괴를 얕은물방정식 높이장(2단위 격자, 정수압 재구성+Rusanov)으로 풀어 아이소 도트로 굽는 도구 추가. 프레임을 칸 대각선(u+v) 줄별 조각으로 자르고, 자리별 물 깊이·모래자루 궤적·여울 물보라(spellsim 입자 물)를 함께 낸다 — `~/idea/suigong-3sec.md`의 "강 전체가 아니라 붕괴와 충돌 두 순간만"을 기존 책략 시뮬레이션 방식으로 구현.
- `assets/graphics/effects/flood/suigong.{png,json}`·`suigong_depth.png`: 위 도구가 구운 결과(67프레임, 시트 2048×2339, 약 0.5MB) — 게임이 읽는 자료.
- `internal/gui/field_surge.go`: 구운 범람(`Surge`)을 읽어 줄별 조각을 유닛·절벽과 같은 깊이 정렬에 끼워 그리고, 자루는 맵의 `rock_pile_*` 그림으로, 물보라는 맨 위에 그린다 — 물이 뒤 절벽은 가리고 앞 절벽·앞 병사에게는 가려지도록.
- `internal/gui/field.go`·`field_wade.go`·`player.go`·`assets.go`: `Field.Surge`/`SurgeT`, 유닛의 `flood`(발 위 물 깊이)를 더해 여울 발 잠김 렌더가 범람 깊이만큼 잠기게 함 — 새 그림 없이 기존 여울 걷기 렌더 재사용.
- `internal/gui/uidemo_suigong.go`·`field_surge_test.go`: `-ui suigong -stage B25` 데모(협곡의 둑, 관우·미축, 여울을 건너는 조홍의 군세, 암전→"무너뜨려라!"→붕괴→물살→화이트아웃)와 그 설정 테스트 — 3초 연출을 게임 화면으로 확인.
- `internal/gui/uidemo.go`: 바꾼 맵이 전투를 못 열면 nil 포인터 대신 검증 메시지를 돌려줌 — 데모 맵 오류 원인을 바로 보이게.
- `docs/tools-build.md`: `floodsim.py` 사용법과 구조 기록.

### 수공 3초 데모 2차: 두 장면으로 분리·바위 협곡·4배율 (2026-11-23)

- `tools/floodsim.py`: 협곡과 둑을 절벽 타일·자루 그림 대신 높이장 바위로 바꿈(턱진 언덕에 반쯤 묻힌 바위, 둑은 바위 더미, 무너진 바위는 프레임에 함께 찍음). 물과 같은 도트 화가로 그리고 시뮬레이션 바닥에도 반영. 연출을 둑 장면(`T_CUT` 1.6초 전)과 여울 장면으로 나누고 장면마다 보이는 줄만 구움. 여울은 게임 맵에서 `GAP` 14칸 더 하류에 놓음 — "둑과 수공 당하는 곳이 한 화면에 보이면 안 된다", "바위도 물처럼 울퉁불퉁하게" 요청.
- `tools/floodsim.py`: 바위 조각은 줄 번호를 `UNDER`만큼 낮춰 모든 유닛보다 먼저 깔리게 함 — 앞 칸 바위 윗면이 언덕 위 관우·미축의 발치를 덮던 문제 수정. 미리보기는 배경 캡처 없이 장면별 4배율 구도로 바꿈.
- `assets/graphics/effects/flood/suigong.{png,json}`·`suigong_depth.png`: 다시 구움(61프레임, 시트 2048×1661, 약 0.4MB). 자루 궤적(`sacks`) 삭제, 장면 전환 시각 `cut` 추가.
- `internal/gui/field_surge.go`: 자루 그리기 삭제, `Surge.Cut()` 추가, 줄 조각의 정렬 기준을 유닛과 같은 식(`Field.Center`)으로 계산.
- `internal/gui/uidemo_suigong.go`: 맵을 26×44로 늘려 여울을 30행으로 옮기고 절벽 타일 제거. 관우·미축은 둑 위 언덕(`suigongStand`, 높이 27)에서 좌하단(SW)을 봄. 암전 뒤 둑 장면과 여울 장면을 4배율로, 장면 전환은 이동 없이 컷. 물이 올 때 병사 둘이 상류로 돌아서 "물이다!", "피해라!"를 외침(`suigongCries`).
- `internal/gui/player.go`·`battle_speech.go`: `SpeechScale` 추가(전장 말풍선 배율) — 4배율 클로즈업에서 말풍선 글자가 너무 작아서.
- `internal/gui/field_surge_test.go`: 관우·미축이 언덕 위에서 SW를 보는지 확인 추가.
- `docs/tools-build.md`: 범람 설명을 두 장면·바위 방식으로 고침.

## 2026-11-23 이벤트 포커스·장면 고정·출진 카드·7~8장 연출
- internal/content/content.go, internal/core/types.go, internal/core/battle_events.go: 컷신 Step/CutStep에 `NoFocus` 추가 — 영천 전투에서 관우·장비 쪽으로 카메라가 따라가지 않게 하려고
- internal/gui/cutscene.go, camera_pan.go, player.go: NoFocus 단계는 카메라 이동·걸음 추적에서 제외 (`unitVis.noFocus`)
- assets/scenario/hero/stage02.json: 관우·장비 컷신 단계 12곳에 NoFocus — 영천 이벤트 포커스 끄기
- internal/gui/ai_view.go, player.go: 장면 중·전투 이벤트(컷신·강제 이동) 재생 중 카메라 잠금 (`eventPlaying`) — 이벤트 중 스크롤 방지
- internal/gui/scene.go, view.go, hud_corner.go, game.go: 스토리 장면은 확대 2배·배속 1.5 고정(`sceneZoom`, `sceneSpeed`, `speedRate`), 장면 Zoom 단계 무시, F키·배속 버튼 비활성; 탐험은 그대로 — 사용자 요청
- internal/gui/sortie_unified.go, party.go: 출전 부대 카드를 2열·2배(도트 정수 배율, 이름 글씨 확대), 넘치면 스크롤 — 가독성
- assets/scenario/hero/explore07.json: 반동탁 진영 병사 말풍선(원술군=군장·보물, 원소군=소문 확인), 원소군 병졸 2명 추가 — 말 안 걸어도 분위기가 느껴지게
- assets/scenes/ch08.json: 군량 수레가 지날 때 유관장이 길을 비켰다가 돌아옴, 좌하단 왕복 병사(병사#2) 제거 — 수레가 일행을 뚫고 지나가던 문제
- assets/scenario/hero/stage10.json: 문추·기병을 시작 배치에서 빼고 이벤트(ambush/ambush-crossed/ambush-late/hint-wait)로 유비군 출발점 근처에 등장, 여울을 건너면(또는 4턴) 원소·공손찬 전군 공격, 3턴 전풍 대기 대사, 초반 원소·전풍 대사 교체 — 사용자 계교 전환 요청
- assets/scenario/hero/explore01.json, explore02.json: 간옹 튜토리얼 말풍선(주점→성문→주둔지, 2장 무기 관리) 상태별 변형 — 제3의 벽을 넘나드는 가이드
- assets/scenario/hero/explore03·08·14·19_ye.json: 새 상품이 처음 나오는 주점·도구점·대장간 입구에 `점원#1`을 두고 상품 광고 말풍선 — 상점 광고
- tools/unit3d/props.py, assets/graphics/map/props.png, index.json, tools/spritetool/assets/ver4-props/*: 단(dais)의 금 병풍을 양쪽 벽(ㄱ자)에서 의자 뒤 한 면(세 폭 지그재그)으로 — 황금 벽 의자 교체
- tools/illustrations/portraits/fullbody-prompts-2026-11-23.md: 원소(귀공자)·원술(마른 원숭이상) 초상 프롬프트와 이전 초상 백업(prev/) — Codex 사용 한도로 생성은 보류

## 2026-11-23 원소·원술 초상
- assets/graphics/portraits/yuanshao.png, yuanshu.png: 새 초상(원소=잘생긴 귀공자, 원술=가늘고 약간 원숭이 느낌) — 사용자 요청 10번. 전신 원본은 tools/illustrations/portraits/fullbody/, 이전 초상은 portraits/prev/에 백업.
- yuanshu.png: 너무 마른 느낌이라 살을 조금 붙여 다시 생성(전신 v1은 portraits/prev/yuanshu-v1-gaunt-2026-11-23.png) — 사용자 피드백

## 2026-11-24 수공을 시나리오 소속으로, 배속과 무관하게
- 수공은 전투 이벤트가 아니라 25장 이야기 장면의 연출: `assets/scenes/ch25.json`의 새 장면 `c25-flood`(노드 `c25-flood`·`c25-e05`, 조홍 "물이 얕다! 건너라, 건너!")가 `c25-e05`의 줄 뒤 비트(`Surge` 단계)로 재생하고, 끝나면 출전 준비로 넘어감. 사용자 지적: "출진 하고 나서 나온다고? 출진하기 전에 나와야지.", "수공이 시나리오에 소속될 수 없는 거야?"
- `internal/scenes` `Step.Surge`(구운 수공 이름)·`Step.Army`(병사 배역 둘: 보병·기병); `internal/gui/field_surge_scene.go`(신규): 이야기 장면의 필드·배역 위에서 재생, 단계의 배우가 병사를 이끌고 나머지 배역은 둑 위 언덕에 선다. 병사는 `Army` 배역의 모습으로 장면이 만들고 끝나면 지움. 장면 지도 `S_baihe_dike`를 48×44로 늘려 여울(v 30 이하)을 포함(`tools/scene_maps/baihe_dike.py`). 물은 다시 굽지 않음.
- `internal/gui/field_surge_show.go`: 쇼가 전투 필드 대신 장면 배역(`units()`)을 움직일 수 있게 함; 장면 쇼는 흰 화면을 이야기가 다음 노드(출전 준비)로 넘어갈 때까지 붙들었다가 걷음. `scene.go`: `Surge` 단계 시작, 쇼 동안 장면 카메라 중단.
- `internal/gui/view.go`: 수공이 도는 동안 `speedRate`는 1 — 시나리오 1.5배속·전투 배속이 구워 둔 속도에 곱해지지 않음.
- B25 전투 이벤트 `suigong` 삭제, 직전 임시 방식(엔진 사본으로 출전 준비 앞에서 재생, `field_surge_prelude.go`)과 전투 컷신의 `surge` 건너뜀 삭제. 전투 지도용 개발 데모 `suigong`(`-stage B25`)은 이야기 장면의 `Surge` 단계에서 배역을 읽어 그대로 둠.

## 2026-11-28 수공 문서
- `docs/logic-suigong.md`(새): 수공을 만든 방법을 한 문서로 — 구운 데이터(`floodsim.py`·형식), 게임이 그리는 법, 쇼 시간표, 이야기 장면 연결(`Surge`·`Army`, 25장 데이터), 소리, 데모·테스트, 바꾸는 법, 한계. `docs/tools-build.md`에서 가리킴. 사용자 요청.

## 2026-11-24 수공 앞 도강을 일반 시나리오 연출로
- `assets/scenes/ch25.json` `c25-flood`: 병사가 강을 건너는 데까지는 보통 장면 연출 — 동쪽 기슭의 조홍과 병사 열(보병 8·기병 2)이 `Move`(`Free`)로 모래톱을 건너 서쪽으로 걷고, 그 사이 조홍의 줄이 뜸. 줄을 넘기면 `Surge`가 이어받고, 장면의 병사는 어둠 속에서 수공의 대군에게 자리를 내줌(`Army`는 장면 병사 하나씩). 사용자 지적: 대사와 병사가 건너는 지점이 안 맞음, 건너는 데까지는 일반 시나리오로.
- `assets/scenario/hero/story25.json` `c25-e05`: "물이 얕다! 건너라, 건너!" → "강바닥이 드러났다! 유비가 달아난 길이다, 놓치지 말고 건너라!" (사용자 의견: 대사 자체가 별로).
- `internal/gui/field_surge_scene.go`: 수공이 이어받을 때 걷던 배우의 길을 끊음.

## 2026-11-24 수공 장면 손질, B25 옛 지도 복원
- `assets/scenes/ch25.json` `c25-flood`: 관우를 전투 조형(`guanyu_heavy_cavalry`, 적토마)으로 두고 칼을 휘두르며(`Play attack`) "지금이다!"(옛 "……터라." 대신). 사용자 의견.
- `internal/gui/field_surge_show.go`·`field_surge_scene.go`: 장면에서 수공으로 넘어갈 때 장면이 먼저 어두워지고(`sceneDarken`), 어둠 속에서 병사들이 나타나고 조홍이 행군 자리로 가며, 밝아지면서 첫 샷이 열림 — 깜빡이는 컷 제거. 사용자 지적: 조홍이 잠깐 나오고 깜빡이더니 강 맵이 보임.
- `tools/scene_maps/baihe_dike.py`: 여울(v 30 이하)을 모래(`d`)로, 병사가 깊은 강이 아니라 모래톱을 건넘(전투 지도의 여울처럼).
- B25 전투 지도·배치를 수공 땅으로 바꾼 것(`maps/map25.json`, `map25.txt`, `stage25.json`의 아군·적군 위치·구역)을 되돌려 `702d2c5`의 신야 26×24(북동 불타는 신야성, 남동 범람한 백하)로 복원. 사용자 지적: "후속으로 나오는 신야 전투 맵이 너무 별로, 그전이 훨씬 좋아. 신야의 화공 자체가 나오지도 않아." 전투 지도용 개발 데모 `suigong`은 수공 땅을 코드로 칠함(`d.battleWith`).

## 2026-11-23 수공 본편 적용 (25장)
- 전투 컷신 단계 `surge`(`internal/content/battle_events.go`, `internal/core/battle_events.go`, `internal/gui/field_surge_show.go`, `cutscene.go`): 승인된 수공 장면(`uidemo_suigong.go`의 시간표·물 소리)을 전투 화면 위에서 재생한다. 데모와 전투가 같은 `suigongShow`를 쓰고, 데모(`-ui suigong`)는 스테이지의 `suigong` 이벤트 묶음을 그대로 읽는다.
- B25: `maps/map25.json`을 구워 둔 수공 땅(48×44; `tools/mapgen/layouts/hero/map25flood.py`)으로 바꾸고 동쪽에 불타는 신야성을 둠. 조인군은 서쪽 기슭(x 2~11, y 12~17), 유비군은 남서쪽(x 2~5, y 33~35), 완으로 가는 길은 북서쪽 끝(구역 20). 첫 이벤트 `suigong`이 수공 장면을 재생하고 조홍·관우의 줄(옛 `c25-e05`·`c25-e06`)이 그 안에서 나온다. 옛 이야기 장면 `c25-ford`(S_yanjin)와 노드 `c25-ford`·`c25-e05`·`c25-e06`은 뺌.
- 25장 백하 둑 장면맵 `S_baihe_dike`(36×30, 옛 `S_bridge` 12×10의 3배, `tools/scene_maps/baihe_dike.py`): 수공 장면이 터뜨리는 협곡·둑과 같은 칸. `c25-dike`·`c25-dike2`가 쓴다.
- internal/gui/sortie_unified.go: 출전 카드를 창 높이에 맞추던 방식을 버리고 고정 크기(카드 104×124, 부관 칸 52, `sortieLeadW/H/Deputy`)로, 도트는 항상 정수 2배로 — 사용자 지적 "창에 맞춤된 것 같다, 기존엔 배율 없는 픽셀". 칸이 모자라면 목록이 스크롤
- internal/gui/sortie_unified.go, party.go, sortie_deputy_test.go: 부관 칸을 카드 위에 항상 그려(전면) 보이게 하고, 카드·부관 칸은 평소 어둡다가 마우스를 올리거나 선택하면 즉시 밝아지고 0.2초에 걸쳐 어두워짐(`sortieLight`, `sortieDimSeconds`; 옛 겹침 페이드 `sortieFades` 제거). 이름 글씨가 카드 아래 테두리를 넘던 위치를 위로 올림 — 사용자 지적
- internal/gui/sortie_unified.go: 이름을 카드 안 위쪽 가운데로(`sortieLeadName`), 부관 칸을 카드 기준 (60%,60%)~(110%,110%)로 — 사용자 지시(기존 75%~125%). 카드 칸 크기는 부관 튀어나온 만큼(10%)으로 줄임
- internal/gui/sortie_unified.go, party.go: 부관 칸을 정사각형(카드 폭의 절반, 60%~110%)·둥근 모서리로, 초상은 위쪽 기준 정사각 크롭, 비었으면 + 표시(`sortieDeputyPlate`, `roundedPath`; 4배 크기 레이어에 그려 둥근 마스크) — 사용자 지시 "비율이 이상, 정사각형·RoundedRectangle, 비면 +"

## 2026-11-23: 수공 물·둑 해상도 2배

- `tools/floodsim.py`: `FLOOD_RES`(기본 2)로 도트를 반으로 줄임 — 물 격자 2→1단위(캔버스 1×1픽셀), 둑 복셀 한 변 4→2(몸 하나는 그대로, 복셀 8개로 나뉘어 그려짐, 물리·난수 흐름 불변). 높이·폴리곤·거품 무늬는 도트 크기로 나눠 같은 모양을 유지. `FLOOD_RES=1`은 옛 굽기와 모양이 같다(흙 알갱이 난수만 다름).
- 시트가 4096×17048(RGBA 279MB)이 되어 ebiten 아틀라스가 거부(too big)하므로 저장을 바꿈: 프레임마다 팔레트 번호를 deflate로 눌러 `suigong.idx`에, 게임(`field_surge.go`)은 보이는 프레임의 조각만 그림으로 만들고 지난 프레임은 `Dispose`. 스프레이도 같은 방식. `suigong.png`는 없어짐.
- 측정과 비교는 `result/20261123/20261123-suigong-resolution/`.

## 2026-11-23: 출전 준비 카드 재설계 + 플랫폼 상수

- `-tags mobile`(안드로이드 빌드, `tools/build_android.py`)이면 `touchUI = true`와 폰용 크기(`platform_mobile.go`: 카드 120×124, 부관 메달 72(카드 면적 약 35%), 스왑 표시 40; 폰은 좌측 패널을 넓혀 2열), 아니면 PC 값(`platform_desktop.go`: 104×124, 56, 20). 다른 화면도 이 상수로 갈라 쓴다.
- 출전 카드: 도트 대신 초상 일러스트만(없으면 도트), 이름은 위 중앙 그늘 위에, 부관은 우하단에 걸친 원형 메달(비면 +). 그림=그 사람 선택, 스왑 표시(⇄)/+ = 주장의 부관 임명 창. PC는 메달에 올리면 ⇄, 폰은 선택된 부관 메달에만 ⇄, 눌림 영역 6 확장. 열 수는 폭에 맞춰 1~2열.
- `cmd/_uidemo-vm`: 환경변수 `UIDEMO_TAGS=mobile`로 게스트 빌드에 태그를 더함(폰 모드 캡처).
- 테스트는 두 태그 모두 통과(`go test -p 1 [-tags mobile] ./internal/gui -run 'Sortie|Party|Deputy'`).

- process/request-session-setup/request-session-setup.md: 요청 처리 전용 세션의 지시를 기록 — 기존 처리기가 설정 요청을 중복 수신하지 않도록 보존.
- result/20261123/request-session-setup/result.md: MCP 연결 및 기존 프로세스 확인 결과와 미완료 사항을 기록 — 처리기 중복과 연결 문제를 확인할 수 있도록 함.

- process/jiejiao-wenchou-condition/jiejiao-wenchou-condition.md: 문추 출연 조건 확인 요청을 기록 — 조사 요청을 보존.
- result/20261123/jiejiao-wenchou-condition/result.md: 계교 전투의 등장 조건과 판정 시점을 기록 — 여울 통과 후 미등장 원인을 설명.

- ver5/assets/scenario/hero/stage10.json: 여울 건너편을 문추 복병 판정 구역으로 바꾸고 시작 대사에서 전술 노출을 제거 — 여울 도하에 반응하고 복병의 의외성을 살림.
- ver5/docs/fullstory.md: 계교 전투의 복병 위치·발동과 시작 대사를 실제 전개에 맞춤 — 줄거리와 스테이지 일치.
- ver5/docs/data-speech-style.md: 계교의 원소·전풍 대사 예시 추가 — 인물 말투 기록.
- process/jiejiao-ford-ambush/jiejiao-ford-ambush.md: 여울 복병과 시작 대사 수정 요청 기록 — 작업 지시 보존.
- result/20261123/jiejiao-ford-ambush/: 설계·화면 캡처·검증 결과 기록 — 변경과 남은 검증 확인.

- process/jiejiao-battle-dialogue-draft/jiejiao-battle-dialogue-draft.md: 계교 전투 대사 수정안 요청 기록 — 사용자 지시 보존.
- result/20261123/jiejiao-battle-dialogue-draft/result.md: 시작 대사 두 안과 전투 중 분기 대사 초안 작성 — 인물과 전투 맥락을 비교해 선택할 수 있도록 함.

- ver5/assets/scenario/hero/stage10.json: 계교 전투 대사 B안과 분기 대사를 적용하고 안량의 거록 빚 대사를 교체 — 인물의 처지와 전투 경과에 맞춤.
- ver5/docs/fullstory.md: 계교 시작 대사 설명을 B안에 맞춤 — 줄거리와 실제 대사 일치.
- ver5/docs/data-speech-style.md: 계교 원소·전풍·안량의 말투 예시를 갱신 — 인물 대사 기록.
- process/jiejiao-dialogue-b/jiejiao-dialogue-b.md: B안 적용과 안량 대사 수정 요청 기록 — 작업 지시 보존.
- result/20261124/jiejiao-dialogue-b/: 설계와 검증 결과 및 미완료 사항 기록 — 작업 결과 확인.

- process/zhaoyun-farewell-analysis/zhaoyun-farewell-analysis.md: 13장 조운 작별 장면 흐름 분석 요청 기록 — 조사 지시 보존.
- result/20261124/zhaoyun-farewell-analysis/result.md: 대사와 장면·탐험 전환의 어색한 지점을 분석하고 캡처 실패 기록 — 수정 방향을 검토할 근거 마련.

- process/zhaoyun-farewell-revised/zhaoyun-farewell-revised.md: 조운 작별 장면의 사용자 정정과 재검토 요청 기록 — 대사의 의도 보존.
- result/20261124/zhaoyun-farewell-revised/result.md: 작별 이유를 유지하고 탐험 전환을 없애는 장면 흐름 제안 — 수정 전 사용자 검토 지원.

- process/zhaoyun-farewell-script/zhaoyun-farewell-script.md: 조운 작별 대본 작성 요청 기록 — 요청 조건과 대사 의도 보존.
- result/20261124/zhaoyun-farewell-script/: 소패 관청 대본 두 안과 비교 페이지 작성 — 선택 전에 대사와 연출을 검토할 수 있도록 함.

- ver5/assets/scenario/hero/story13.json: 조운 작별 B안과 귀환 선언 직후 정비 탐험을 연결 — 조운이 떠나기 전에 준비할 기회 제공.
- ver5/assets/scenario/hero/explore13_farewell.json: 관청 일행을 기존 위치에 배치하고 조운에게 말 걸어 이어지게 함 — 인물의 갑작스러운 소실 방지.
- ver5/assets/scenes/ch13.json: 작별 대화와 성문 배웅 연출을 B안에 맞춤 — 자연스러운 대화와 퇴장.
- ver5/internal/content/content.go: 탐험 노드의 자동저장 선택 필드 추가 — 필요한 이야기 구간만 저장.
- ver5/internal/session/session.go: 지정 탐험 진입 시 시나리오 자동저장 — 조운의 장비를 정비할 시점 복원.
- ver5/internal/session/autosave_test.go: 탐험 진입 자동저장·이동·복원 검사 추가 — 중복 저장과 복원 오류 방지.
- ver5/docs/fullstory.md, ver5/docs/data-speech-style.md: 소패 대본과 조운 말투 예시 갱신 — 구현된 이야기와 일치.
- ver5/docs/system-save.md, ver5/docs/presentation-explore.md: 탐험 진입 자동저장 규칙 문서화 — 저장 시점 명시.
- process/zhaoyun-farewell-implementation/zhaoyun-farewell-implementation.md: B안·정비 탐험·자동저장 요청 기록 — 작업 지시 보존.
- result/20261124/zhaoyun-farewell-implementation/: 설계·장면 캡처·검증 결과 기록 — 결과와 미완료 사항 확인.

- process/learned-model-ollama-check/learned-model-ollama-check.md: Ollama와 학습 자동실행 조사 요청 기록 — 조사 범위 보존.
- result/20261124/learned-model-ollama-check/result.md: 학습 모델 보존 및 콘텐츠 해시 불일치 재현과 Ollama 상태 기록 — 실행 거부 원인 확인.
- ver5/tools/storydb 색인: bge-m3로 변경된 이야기 305개 청크를 갱신 — 최근 대본의 의미 검색 복구.

- process/unified-campaign-model-design/unified-campaign-model-design.md: 단일 모델의 게임 전체 학습 설계 요청 기록 — 목표 입력과 전용 가중치 제외 조건 보존.
- result/20261124/unified-campaign-model-design/result.md: 현재 구조·연구 자료·목표 입력·학습과 검증 단계 설계 — 구현 전 범용 모델 접근 검토.

- process/laya-resource-strategy/laya-resource-strategy.md: 성장·물자 최적화와 Laya 검토 요청 기록 — 목표와 평가 조건 보존.
- result/20261124/laya-resource-strategy/result.md: 경험치·아이템·턴의 장기 가치와 Laya 비교 실험 설계 — 단일 모델 방향 검토.

## 2026-11-24 출전 카드 축소·도트 스크롤바 시안

- 출전 창 폭 확장을 되돌리고, 카드를 PC 44×52(5열)·모바일 70×84(3열)로 줄여 원래 왼쪽 칸에 맞춤. 설계는 `docs/plan-sortie-card-scrollbar.md`.
- 스크롤바 A~E(죽간 등) 거부분을 빼고, UI 시트의 도트 조각 5종(금테 쪽매·구슬 줄·두루마리 축·옥 장식·점무늬)으로 교체. `tools/spritetool/assets/ver5-ui/seed.py`.
- 결과와 캡처: `result/20261124/20261124-scroll-sortie-pixel/`. 최종 시안 선택 전.

- result/20261124/unified-model-30min-comparison/request-draft.md: 숫자형 단일 모델과 Laya의 매우 어려움 30분 비교 요청 작성 — 실험 조건과 자원·성장 평가 기준 보존.
- request/unified-model-30min-comparison.md: 두 단일 모델의 30분 학습 및 공정 평가 요청 등록 — 요청 처리기에 실험 전달.

- process/unified-model-progress-check/unified-model-progress-check.md: 단일 모델 비교 진행 상태 확인 요청 기록 — 조사 범위 보존.
- result/20261124/unified-model-progress-check/result.md: 프로세스와 결과 폴더 확인 결과 기록 — 실제 실행 여부 판단 근거 보존.

- process/model-30min-status/model-30min-status.md: 30분 실험 경과 확인 요청 기록 — 조사 요청 보존.
- result/20261124/model-30min-status/result.md: 경과 시간과 실험 완료·미완료 현황 기록 — 상태 확인.

- result/20261124/disk-space-review/result.md: 디스크 잔여 용량과 정리 후보 기록 — 저장 공간 점검 결과 보존
- request/disk-space-review-20261124.md: 디스크 공간 점검 요청 기록 — 요청과 결과 연결
- ver5/docs/history.md: 디스크 공간 점검 기록 추가 — 작업 이력 유지

- result/20261124/disk-cache-cleanup/result.md: 캐시 및 다운로드 정리 결과 기록 — 확보 공간과 uv 캐시 보류 사유 보존
- request/disk-cache-cleanup-20261124.md: 디스크 정리 요청 기록 — 요청과 결과 연결
- ver5/docs/history.md: 디스크 정리 이력 추가 — 작업 이력 유지

- result/20261124/class-trait-count/summary.md: 병종별 신규·누적 학습 특성 개수 조사 기록 — 등급별 특성 수 확인
- request/class-trait-count-20261124.md: 병종 등급별 특성 개수 조회 요청 기록 — 요청과 결과 연결
- result/20261124/strategist-envoy-traits/summary.md: 책사·세객 및 권사 병종 특성 조사 기록 — 특성 구성 비교
- request/strategist-envoy-traits-20261124.md: 책사·세객 특성 목록 조회 요청 기록 — 요청과 결과 연결
- result/20261124/class-trait-revision-notes/notes.md: 책사·세객 특성 조정안과 군사·종횡가 현황 기록 — 게임 변경 전 논의 보존
- request/class-trait-discussion-20261124.md: 병종 특성 조정안 기록 요청 정리 — 요청과 결과 연결
- result/20261124/scholar-class-trait-projection/summary.md: 문관 계열 조정 후 예상 특성과 현행 방술사 계열 정리 — 변경안 비교
- request/scholar-class-trait-projection-20261124.md: 문관 계열 특성 구성 조회 요청 기록 — 요청과 결과 연결
- result/20261124/strategist-orator-officers/summary.md: 장구·약점공략 이동 결정과 문관 장수 목록 기록 — 파진·격파 배정 검토
- request/strategist-orator-officers-20261124.md: 문관 장수 조회 및 특성 조정 논의 요청 기록 — 요청과 결과 연결
- result/20261124/future-counsellors/summary.md: 이후 문관 후보의 스토리·인물 데이터 확인 기록 — 특성 배정 검토 참고
- request/future-counsellors-20261124.md: 이후 문관 추가 후보 확인 요청 기록 — 요청과 결과 연결
- result/20261124/civilian-class-names/notes.md: 법정·장완·비위의 병종과 병종명 후보 기록 — 후속 논의 보존
- request/civilian-class-names-20261124.md: 문관 병종 및 명칭 논의 요청 기록 — 요청과 결과 연결
- result/20261124/fazheng-jiangwan-feiyi-design/design.md: 법정·장완·비위 능력치와 병종·특성 설계 초안 및 격파 배정 기록 — 장수 설계 논의
- request/fazheng-jiangwan-feiyi-design-20261124.md: 세 문관 설계와 격파 배정 요청 기록 — 요청과 결과 연결
- result/20261124/fazheng-jiangwan-feiyi-traits/design.md: 법정 4개·장완과 비위 각 3개 개인 특성 보완안 기록 — 기존 설계 유지와 특성 수 조정
- request/fazheng-jiangwan-feiyi-traits-20261124.md: 문관 개인 특성 수 보완 요청 기록 — 요청과 결과 연결
- result/20261124/spell-critical-traits/summary.md: 제갈량 및 책략 치명타 특성·보유자 조사 기록 — 장수 특성 설계 참고
- request/spell-critical-traits-20261124.md: 제갈량과 책략 치명타 특성 조회 요청 기록 — 요청과 결과 연결
- result/20261124/firecraft-officer-decisions/notes.md: 허사·황보숭의 화공 교체 결정 기록 — 책략 치명타 특성 배정 정리
- request/firecraft-officer-decisions-20261124.md: 허사·황보숭 특성 교체 요청 기록 — 요청과 결과 연결
- result/20261124/fazheng-earth-reprisal/design.md: 법정의 지계 치명타와 보복 특성 구상 기록 — 공격형 책사 설계 논의
- request/fazheng-earth-reprisal-20261124.md: 법정 지계·보복 특성 구상 요청 기록 — 요청과 결과 연결
- result/20261124/fazheng-reprisal-counterspell/notes.md: 법정 응징 구상과 반계 현행 동작 조사 기록 — 부관 활용 및 책략 반격 설계
- request/fazheng-reprisal-counterspell-20261124.md: 응징·반계 논의 요청 기록 — 요청과 결과 연결
- result/20261124/retaliation-stack-duration/notes.md: 보복 중첩과 버프 지속 턴 재사용 가능성 기록 — 특성 설계 구체화
- request/retaliation-stack-duration-20261124.md: 보복 중첩 구현 방식 검토 요청 기록 — 요청과 결과 연결
- ver5/internal/gui/uidemo_counterspell.go: 화계 공격에 대한 반계 UI 재생 데모 추가 — 반계 연출 직접 캡처 및 확인
- result/20261124/counterspell-capture/result.md: 반계 코드 확인과 캡처 실패 원인 기록 — Mac 잠금 해제 후 재실행 준비
- request/counterspell-capture-20261124.md: 반계 화면 재현·캡처 요청 기록 — 요청과 결과 연결
- result/20261124/counterspell-real-casting/notes.md: 반계의 치명타·지형·부가효과 처리 조사 및 보복 차례 종료 소멸 규칙 기록 — 실제 책략 시전 방향 확인
- request/counterspell-real-casting-20261124.md: 반계 책략 처리와 보복 소멸 규칙 요청 기록 — 요청과 결과 연결
- result/20261124/class-traits-proposed-count/summary.md: 병종 조정안 반영 등급별 신규 특성 수 기록 — 누적 제외 비교
- request/class-traits-proposed-count-20261124.md: 등급별 병종 특성 수 조회 요청 기록 — 요청과 결과 연결
- result/20261124/class-trait-system-design/design.md: 등급별 병종 특성·상급 단련 중첩·궁기병 차별화 설계안 작성 — 육성 선택지와 병종 개성 검토
- request/class-trait-system-design-20261124.md: 병종 특성 수·상급 중첩·궁기병 차별화 설계 요청 기록 — 요청과 결과 연결
- result/20261124/class-trait-additions-audit/audit.md: 파진 고유화 결정과 병종 추가 특성별 효과·보유자 조사 — 기존 장수 특성과의 중복 검토
- request/class-trait-additions-audit-20261124.md: 병종 추가 특성 및 보유자 비교 요청 기록 — 요청과 결과 연결
- result/20261124/class-trait-system-design/design.md: 승급 레벨과 특성치 기준을 20·40 및 1,900·3,900으로 정정 — 현행 데이터와 일치
- result/20261124/promotion-level-verification/summary.md: 실제 승급 레벨과 판정 코드 확인 — 이전 안내 오류 정정
- request/promotion-level-verification-20261124.md: 승급 레벨 확인 요청 기록 — 요청과 결과 연결
- result/20261124/infantry-martial-traits-redesign/design.md: 고유 특성 제외와 보병·무도가 차별화 및 번궁 특성 교체안 작성 — 병종 개성 재설계
- request/infantry-martial-traits-redesign-20261124.md: 고유 특성 보호와 병종 특성 재설계 요청 기록 — 요청과 결과 연결
- result/20261124/castle-defense-trait-design/notes.md: 수성의 현행·과거 기록 확인과 새 수성 및 방진 중첩 우려 기록 — 병종 방어 특성 재검토
- request/castle-defense-trait-design-20261124.md: 수성·방진 중첩 검토 요청 기록 — 요청과 결과 연결
- result/20261124/castle-defense-formation-decisions/notes.md: 번궁 화공·수성 지형 결정과 방진 4% 구상 기록 — 병종 및 부관 조합 검토
- request/castle-defense-formation-decisions-20261124.md: 수성·방진 및 번궁 특성 논의 요청 기록 — 요청과 결과 연결
- result/20261124/horse-archer-close-range/design.md: 방진·철갑 계산과 근접 궁기병·저지 사격 설계 방향 기록 — 병종 차별화
- request/horse-archer-close-range-20261124.md: 방진 합산과 궁기병 인파이터 방향 요청 기록 — 요청과 결과 연결
- result/20261124/horse-archer-range-houyuan/notes.md: 궁기병 1~3칸 및 하후연 저지 특성 선행·합산 결정 기록 — 궁기병 사각 제거 설계
- request/horse-archer-range-houyuan-20261124.md: 궁기병 사거리와 하후연 저지 특성 요청 기록 — 요청과 결과 연결
- result/20261124/implementation-decisions-summary/summary.md: 병종·장수·전투 특성 결정 및 미정 사항 통합 — 적용 범위 검토
- request/implementation-decisions-summary-20261124.md: 병종 특성 개편 적용 사항 정리 요청 기록 — 요청과 결과 연결
- result/20261124/stat-increase-trait-names/notes.md: 상급 병종 능력치 특성의 직관적인 증가 명칭 기록 — 효과 가독성 개선
- request/stat-increase-trait-names-20261124.md: 상급 단련 특성 명칭 변경 요청 기록 — 요청과 결과 연결
- result/20261124/retaliation-damage-condition/notes.md: 보복이 실제 피해를 받은 피격에서만 중첩된다는 결정 기록 — 발동 조건 확정
- result/20261124/implementation-decisions-summary/summary.md: 보복의 빗나감·0피해 중첩 여부 정정 — 최신 결정 반영
- request/retaliation-damage-condition-20261124.md: 보복의 피해 조건 요청 기록 — 요청과 결과 연결
- result/20261124/story-act-naming/notes.md: 본편 대단락의 장→막 명칭 결정과 종료 카드 위치 기록 — 개별 장 번호와 구분
- request/story-act-naming-20261124.md: 이야기 대단락 명칭 변경 요청 기록 — 요청과 결과 연결
- assets/data/classes.json: 문관 풀·NPC 계획, 궁기병 사거리·능력치·저지 사격과 상급 능력치 증가 및 일부 병종 특성 반영 — 승급별 육성과 병종 차별화
- assets/data/traits.json·internal/content/vocab.go: 지공·보복·방진·수성·능력치 증가·저지 강화 정의 — 논의된 특성 구현
- assets/data/characters_story.json: 허사·황보숭·번궁·정욱·하후연 특성과 법정·장완·비위 데이터 반영 — 장수 특성 정리
- internal/core/engine.go·internal/core/rules.go·internal/core/combat.go: 부관 능력치 증가 합산, 방진·수성·보복·반계 책략 처리 — 전투 효과 적용
- internal/gui/player.go·internal/gui/events.go·internal/gui/uidemo_counterspell.go: 반계 책략 연출, 보복 중첩 표시, 검증 데모 — 전투 표현
- internal/core/class_reform_test.go·internal/content/class_pools_test.go: 보복·반계·부관 합산과 변경된 병종 풀 시험 — 규칙 회귀 방지
- assets/scenario/hero/story16.json·story27.json·story27v.json·docs/fullstory.md: 큰 이야기 종료 카드의 장을 막으로 표기 — 이야기 단위 명칭 통일
- docs/logic-traits.md: 능력치 증가 중복 예외와 방진·수성·보복 규칙 기록 — 전투 규칙 설명
- result/20261124/class-trait-implementation/design.md·result.md: 개편 설계와 적용·검증·미완료 사항 기록 — 변경 범위 추적
- request/class-trait-implementation-20261124.md: 논의된 변경 적용 요청 기록 — 요청과 결과 연결
- assets/data/traits.json·assets/data/classes.json: 궁기병 기마사격 학습 특성과 NPC 계획 추가 — 이동 후 사격의 병종 개성 반영
- internal/content/vocab.go·internal/core/combat.go·internal/core/api.go: 이동 후 직접 원거리 사격 명중률과 예측·AI 평가 연결 — 반격과 협동은 제외
- internal/core/mounted_shot_test.go·internal/content/class_pools_test.go: 이동 조건, 직접·자동 공격, 면역, 예측과 병종 풀 확인 — 기마사격 회귀 방지
- docs/logic-traits.md: 기마사격 조건과 효과 설명 — 전투 규칙 기록
- result/20261125/mounted-archery/design.md·result.md: 기마사격 설계·적용과 검증 결과 기록 — 요청 이력 보존
- request/mounted-archery-20261125.md: 기마사격 누락 확인 및 적용 요청 기록 — 요청과 결과 연결
- result/20261125/remaining-implementation-audit/summary.md: 기존 병종·장수 개편의 미구현 및 미검증 사항 조사 — 남은 작업 구분
- request/remaining-implementation-audit-20261125.md: 미구현 사항 확인 요청 기록 — 요청과 결과 연결
- assets/data/characters_story.json: 법정 고유 특성·학습 풀에 산악지형보조 추가 — 산림 지형에 강한 군사 표현
- internal/content/officer_traits_data_test.go: 법정 산악지형보조 보유·학습 검증 — 고유 특성 배정 유지
- result/20261125/fazheng-terrain-traits/summary.md: 지형 보조와 관련 특성·실제 발동 지형 조사 기록 — 효과 비교
- request/fazheng-terrain-traits-20261125.md: 법정 특성 추가 및 지형 특성 조회 요청 기록 — 요청과 결과 연결
- assets/data/game.json·internal/content/terrain.go·internal/core/rules.go·internal/content/vocab.go: 두 구릉을 산악지형보조 대상에 추가하고 기존 매복 조건은 유지 — 구릉 의도 반영
- assets/data/traits.json·assets/data/classes.json: 심공 물리 피해 회복을 10%로 낮추고 권사·의적 학습 및 NPC 계획에 추가 — 무도가·적병 계열 회복 선택지
- internal/core/officer_traits_test.go·internal/core/traits_test.go·internal/core/class_reform_test.go·internal/content/officer_traits_data_test.go: 구릉·매복 판정 및 심공 비율과 병종 배정 검증 — 규칙 회귀 방지
- docs/logic-traits.md·docs/officer-trait-reform-final.md·docs/balance-battle.md: 산악지형보조와 심공 설명·수치 갱신 — 현재 데이터와 일치
- result/20261125/hills-and-life-drain/design.md·result.md: 산악지형보조·심공 변경 설계 및 시험 결과 기록 — 변경 이력 추적
- request/hills-and-life-drain-20261125.md: 구릉 보정·심공 적용 요청 기록 — 요청과 결과 연결
- result/20261125/turn-bonus-economy/idea.md: 빠른 승리 금전 보상과 기존 가격·소비처 후보 조사 및 설계 기록 — 턴 제한과 추가 보상 분리 검토
- request/turn-bonus-economy-20261125.md: 턴 단축 보상과 골드 소비처 구상 요청 기록 — 요청과 결과 연결
- result/20261125/turn-bonus-existing-equipment/summary.md: 기준 턴 보상 상향 의견과 업 대장간 장비 매매·가공안 중복 확인 기록 — 경제 구상 정정
- request/turn-bonus-existing-equipment-20261125.md: 기준 턴 보상액 및 기존 장비 개선 확인 요청 기록 — 요청과 결과 연결
- result/20261125/consumable-item-ideas/ideas.md: 소모 아이템 10종의 역할·효과·게임 규칙 영향 및 관련 사례 조사 — 금전 소비처 아이디어 비교
- request/consumable-item-ideas-20261125.md: 서로 다른 소모 아이템과 사례·어휘 조사 요청 기록 — 요청과 결과 연결
- assets/scenario/hero/explore03·08·14·19_ye.json: 새 상품 야외 점원의 대화에서 값·회복량·능력치 숫자 제거(이름·용도·"한 급 위" 비교만 유지) — 수치 변경 시 대사가 어긋나지 않게
- internal/scenegraph/rules.go·graph_test.go: `shop-notice`가 가격·회복량 일치 대신 안내 문구의 상품 수치(숫자·"이천 냥" 등) 금지를 검사, 가격 변경에도 통과하는 시험 추가 — 이름 정합은 계속 검증
- internal/core/shop_advert_test.go: 안내 문구에 숫자 없음 확인으로 변경 — 시험 정합
- docs/presentation-explore.md: 새 상품 안내에 수치 숫자 금지 규칙 — 지침 반영
- result/20261125/20261125-shop-advert-no-numbers/: 숫자 없는 A·B·C 문구 판본과 결과 기록 — 사용자 선택 대기

- `result/20261125/class-combat-identity-discussion/summary.md`: 병종별 공격·방어 정체성 제안과 현재 피해식의 관계 기록 — 병종 상성 논의 근거 보존.

- `result/20261125/class-trait-overhaul-proposal/proposal.md`: 병종 승급 단계별 특성 후보와 신규 효과 초안 기록 — 병종 정체성과 상성 논의에 활용.

- `result/20261125/class-trait-overhaul-html/index.html`: 병종 특성 개편안을 반응형 HTML로 정리 — 병종별 후보와 신규 효과를 쉽게 비교.
- result/20261125/temporary-gear-trait-items/ideas.md: 한 전투용 장비와 특성 부여 소모품 구상 및 기존 규칙 비교 — 새로운 금전 소비처 논의
- request/temporary-gear-trait-items-20261125.md: 일회용 장비·전투 한정 특성 소모품 구상 요청 기록 — 요청과 결과 연결

- `result/20261125/class-trait-faction-revision/index.html`: 병종 특성 수정 의견과 진영별 구성안을 기존 여부와 함께 정리 — 후속 밸런스 설계에 활용.
- result/20261126/temporary-equipment-consumption/notes.md: 일회용 장비의 실제 출진·승리 소모 조건과 명칭 후보 기록 — 소비 규칙 명확화
- request/temporary-equipment-consumption-20261126.md: 일회용 장비 소모 조건과 접두사 논의 요청 기록 — 요청과 결과 연결

- ver5/internal/core/combat.go: 전가 대상을 인접 적으로 바꾸고 독공을 적 대상 책략에 적용 — 특성이 의도한 효과를 내도록 함.
- ver5/assets/data/traits.json: 전가·독공 설명과 짐독의 독공 선행 추가 — 특성 설명과 의존 관계 일치.
- ver5/assets/data/characters_story.json: 정욱·이유 등 장수의 선행 특성 누락과 순서 수정 — 계획 특성이 선행을 갖춘 뒤 나타나도록 함.
- ver5/assets/data/classes.json: 연노병 계획에 저격을 관통보다 먼저 추가 — 병종 계획 선행 충족.
- ver5/assets/scenario/hero/stage15.json: 조조 본군을 4턴 이후 북쪽으로 늦춰 옮기고 궁병 제외 — 여포군과 붙어 등장하는 문제 완화.
- ver5/internal/content/trait_prerequisite_audit_test.go: 장수 보유·계획 및 병종 계획 선행, 소패 증원 검증 — 누락 재발 방지.
- ver5/internal/core/poison_transfer_test.go: 전가·책략 독공과 면역 검사 — 효과 회귀 방지.
- ver5/internal/core/traits_test.go: 개인 계획의 선행으로 필요한 병종 중복만 허용 — 기존 중복 검사와 선행 조건 양립.
- ver5/internal/content/vocab.go: 독공·전가 효과 주석 수정 — 실제 효과 반영.
- ver5/docs/data-character.md, ver5/docs/logic-traits.md, ver5/docs/fullstory.md: 특성과 소패 증원 설명 갱신 — 현재 데이터와 문서 일치.
- process/traits-xiaopei-fixes-2/traits-xiaopei-fixes-2.md: 수정 요청 기록 — 요구사항 보존.
- result/20261126/traits-xiaopei-fixes-2/: 설계·수정 목록·검증 결과 기록 — 사용자가 변경과 미검증 항목 확인.
- ver5/tools/storydb 색인: 소패 전투 문서 변경분 반영 — 현재 줄거리 검색 유지.
- test/traits-xiaopei-fixes-2/test-log.md: 특성 검사 통과와 소패 화면 캡처 실패 기록 — 미검증 항목 추적.

- `result/20261126/class-trait-movement-revision/index.html`: 병종 특성 수정과 이동 보너스 지속 시점 및 현재 동작을 기록 — 후속 설계 논의에 활용.

- process/trait-pool-vs-plan-20261126/trait-pool-vs-plan-20261126.md: 유벽·유비 선행 특성 질문 기록 — 확인 요청 보존.
- result/20261126/trait-pool-vs-plan-20261126/result.md: 병종 학습 목록과 NPC 자동 계획의 차이 확인 — 선행 특성 중복 추가의 영향 명시.

- process/trait-prereq-count-review/trait-prereq-count-review.md: 선행 특성 추가의 수량·배치 영향 검토 요청 기록 — 사용자 우려 보존.
- result/20261126/trait-prereq-count-review/result.md: 개인·병종 계획에 선행을 추가한 영향과 검토 방향 기록 — 특성 수 증가와 습득 시점 변화 확인.

- `result/20261126/repeating-crossbow-traits/summary.md`: 연노병 특성 풀과 NPC 특성 계획 조회 결과 기록 — 기존 특성과 개편안을 구별.

- process/trait-pool-test-check/trait-pool-test-check.md: 병종과 고유 특성 중복 검사 확인 요청 기록 — 사용자 질문 보존.
- result/20261126/trait-pool-test-check/result.md: 기존 중복 검사 및 직전 선행 예외 추가 사실 기록 — 잘못 완화된 검사의 원인 명시.
- tools/scenario_doc/progression.py: 장별 합류·보물·상점·전투 부목표 및 동맹을 데이터에서 정적 추출 — 스테이지별 새 요소 점검
- tools/scenario_doc/README.md: 신규 요소 추출기 사용법과 분기·시간 순서의 한계 기록 — 결과 오해 방지
- result/20261126/progression-inventory/design.md·chapters-01-11.md·result.md: 1~11장 추출 결과와 조건 조사 기록 — 보물·장수 도입 시점 검토
- request/progression-inventory-20261126.md: 신규 요소 스크립트 추출 요청 기록 — 요청과 결과 연결

- process/officer-prerequisite-review-request/officer-prerequisite-review-request.md: 장수별 병종 중복과 선행 특성 변경 조사 요청 기록 — 조사 대상 보존.
- result/20261126/officer-prerequisite-review-request/: 실제 NPC 계획 출력과 대상별 중복·습득 시점·특성 수 조사 기록 — 재배치 판단 근거 제공.
- result/20261126/progression-inventory-all/all-chapters.md·summary.md: 현재 01~27장과 연의·가상 분기의 신규 요소 전체 추출·정리 — 1~11장에 한정된 조사 보완
- request/progression-inventory-all-20261126.md: 시나리오 전체 신규 요소 조사 요청 기록 — 요청과 결과 연결

- process/officer-trait-plans-detail/officer-trait-plans-detail.md: 장수별 고유 특성과 계획 특성 상세 요청 기록 — 사용자 확인 범위 보존.
- result/20261126/officer-trait-plans-detail/result.md: 변경 전후 고유 목록과 NPC·최종 병종 계획의 특성 및 레벨 정리 — 특성 수와 배치 검토 지원.

- ver5/internal/core/traits_test.go: 선행 특성의 병종·개인 중복 허용 예외 제거 — 기존 중복 금지 테스트 복구.
- process/trait-prerequisite-correction-proposal/trait-prerequisite-correction-proposal.md: 중복 검사 복구 및 특성 재배치 수정안 요청 기록 — 사용자 요구 보존.
- result/20261126/trait-prerequisite-correction-proposal/: 복구 테스트 실패 내역과 장수·병종별 수정안 기록 — 개인 특성 수와 선행 순서 검토.

- `result/20261126/repeating-crossbow-long-range/summary.md`: 연노병 독려를 장거리 물리 피해 특성으로 교체하는 설계 결정 기록 — 병종 특성 개편에 반영.

- `result/20261126/class-trait-final-proposal/index.html`: 병종별 특성 명칭·공식·비용과 미확정 수치를 최종 제안으로 정리 — 구현 전 밸런스 논의에 활용.

- process/huangfusong-fire-manual-review/huangfusong-fire-manual-review.md: 황보숭의 화계서 선행 지적 기록 — 사용자 정정 보존.
- result/20261126/huangfusong-fire-manual-review/result.md: B02 스폰·화계서·장비 선행 검증 조사 — 실제 전투와 가상 NPC 계획 구분.
- result/20261126/trait-prerequisite-correction-proposal/result.md: 황보숭 수정안을 화계서 착용과 실제 스폰에 맞춰 정정 — 불필요한 보병 병종 변경 제안 제거.

- `result/20261126/trait-name-defense-revision/summary.md`: 정지 방어 20% 변경과 특성 이름 후보 및 기존 중갑과의 중복 기록 — 특성 개편 설계에 반영.

- process/trait-correction-user-decisions/trait-correction-user-decisions.md: 장수별 특성과 도독·연노병 사용자 지시 기록 — 후속 재배치 기준 보존.
- result/20261126/trait-correction-user-decisions/result.md: 사용자 지정 구성과 병종 학습·NPC 계획의 차이를 수정안에 반영 — 특성 수와 선행의 남은 쟁점 명시.
- result/20261126/trait-prerequisite-correction-proposal/result.md: 장수별 확정 지시와 저격 학습 계열 정정 연결 — 이전 잘못된 예시와 구분.

- ver5/assets/data/classes.json: 연노병 NPC 계획을 저격 50·관통 60·원시 70으로 조정 — 선행을 먼저 갖고 이후 순서를 뒤로 미룸.
- ver5/internal/content/trait_prerequisite_audit_test.go: 궁병 계열 저격 학습 상속과 연노병 계획의 레벨 경계 검사 — 플레이어 학습과 NPC 계획의 혼동 방지.
- ver5/docs/logic-traits.md: 연노병 NPC 계획과 궁병부터 저격 학습 가능함을 기록 — 두 경로 구분.
- process/repeating-crossbow-trait-order/repeating-crossbow-trait-order.md: 연노병 계획 순서 수정 요청 기록 — 사용자 지시 보존.
- result/20261126/repeating-crossbow-trait-order/design.md: 계획 순서 변경 범위와 검증 설계 기록 — 기존 데이터 보존.

- `result/20261126/ironwall-name-correction/summary.md`: 기존 철벽 특성 확인 및 중복 명칭 후보 정정 — 특성 개편 시 이름 충돌 방지.

- process/npc-class-prerequisite-design/npc-class-prerequisite-design.md: NPC 고유 특성의 병종 선행 동반 보유 설계 요청 기록 — 곽가 예시와 사용자 의도 보존.
- result/20261126/npc-class-prerequisite-design/result.md: 실제 스폰·장비·병종 학습 목록을 고려한 선행 보충 설계 기록 — 고유 특성 중복 없이 적용할 방안 검토.
- result/20261126/repeating-crossbow-trait-order/result.md: 연노병 계획 변경과 레벨 경계 테스트 결과 기록 — 요청 처리 결과 보존.
- result/20261126/trait-correction-user-decisions/result.md, result/20261126/trait-prerequisite-correction-proposal/result.md: 연노병 후속 결정을 반영하고 이전 교체 예시 정정 — 수정안 혼동 방지.

- `result/20261126/level50-formation-simulation/summary.md`: 방비·원사강화 명칭과 레벨 50 방어 중첩별 기병·책략 예상 피해 기록 — 방진 공략 가능성 검토.

- `result/20261126/guard-offense-level50/summary.md`: 50레벨 근위병의 친위대·연노병 공격 피해 계산 기록 — 병종 상성 검토.

- `result/20261126/combat-coefficient-audit/summary.md`: 현행 능력치·피해·반격 보정의 합산과 곱셈 순서 조사 — 전투 계수 설계 검토.

- `result/20261126/proposed-damage-formula-crossbow/summary.md`: 제안 피해식과 연노병 대 친위대 계산 및 레벨 항 위치의 영향 기록 — 전투식 설계 검토.

- `result/20261126/combat-class-overhaul-consolidated/plan.md`, `index.html`: 전투 계수·병종 특성·진영 구성 대화와 미확정 항목을 통합 — 후속 설계와 구현의 기준으로 활용.

- `docs/logic-traits.md` 4.1절 표 삭제 후 계획 특성 개념·배치 규칙(선행·길이·학습 풀과의 관계)으로 재작성, `tools/scenario_doc/trait_plans.py` 추가, 도독 계획 11개·중보병/근위병 Lv20 부관임명·화계/수계/지계 선행 고유 계획 추가, 중복 검사를 `Learn` 기준으로 정정 — 문서가 데이터와 어긋나지 않게 하고 계획 선행 검사를 통과시키기 위해.

- `tools/scene_maps/jingzhou_towns.py`, `assets/graphics/maps/S_xiangyang.json`: 양양성에서 관청·유표 저택을 북쪽 두 길 끝(hall_u (24,13)·(35,13))으로 옮기고 민가 9채 추가, 남쪽 성벽 2칸 이내 건물 삭제(남쪽 줄은 나무·덤불만), 우물 (14,31) — 구조물이 남쪽에 몰린 문제와 성벽을 뚫고 보이는 집 해소.
- `internal/scenemap/check.go`, `check_test.go`: 넓은 물체가 앞쪽 성벽과 2칸 이내이면 오류인 규칙과 시험 추가 — 같은 실수 방지.
- `assets/scenario/hero/explore22_xiangyang.json`, `explore23_xiangyang.json`, `explore24.json`, `explore25_visit.json`, `explore25_back.json`, `explore27v_town.json`: 양양 출구를 새 관청·저택 위치로 바꾸고 미축을 지움, 아군 재배치, 짐꾼·소금 장수·빨래하는 아낙·아이 둘·대장장이·젊은 선비·주점 심부름꾼 추가 — 아군이 많던 양양에 시민을 늘리기 위해(시안, 사용자 확인 대기).
- `tools/scene_maps/jiangxia_camp.py`, `assets/graphics/maps/S_jiangxia_camp.json`, `index.json`: 강을 사이에 두고 북쪽 본진·남쪽 별동대 진지를 둔 새 맵 — 대사·줄거리에 강하 진지 맵을 맞추기 위해.
- `assets/scenario/hero/explore22.json`, `explore22b.json`, `assets/scenes/ch22.json`: 강하 진지를 새 맵으로 바꾸고 남쪽 구역(관우·고순)과 나룻배 출구 추가, 회의 장면의 관우·고순이 나루에서 걸어 들고 나게 함 — 사용자가 고른 (b)안.

- `result/20261201/deputy-trait-combinations/index.html`: 전략별 부관 방침과 실제 배정·출전 장수의 특성을 한글 이름으로 정리 — 실험 조합을 쉽게 비교하기 위해.
- `result/20261201/deputy-trait-combinations/index.html`: 기본 장수 데이터의 이름을 추가해 장수 ID를 한글로 표시 — 장수와 부관을 알아볼 수 있도록 수정.
- `result/20261201/deputy-trait-combinations/index.html`: 상단 전략 표를 제거하고 접기 제목에 특성·부관·출전 방침을 표시 — 전략 번호만 보고도 의미를 찾을 수 있도록 정리.
- `result/20261201/zhugeliang-gaoshun-deputy/summary.md`: 제갈량·고순 부관 배정의 AI 선택 기준과 기록의 한계 정리 — 실제 배정 이유와 추정을 구분하기 위해.
- `result/20261201/trait-class-tags-analysis/summary.md`: 원거리·기병 특성의 현행 판정과 병종 태그·궁합 설계 관점 기록 — 부관 조합 개선 논의를 위한 근거 정리.
- `result/20261201/trait-affinity-design/design.md`: 병종별 특성 유효 조건과 상황별 부관 궁합·회복 수요 평가 설계 및 사례 작성 — 초반 회복 부족과 후반 회복 중복을 함께 고려하기 위해.
- `result/20261201/steam-release-path/summary.md`: 스팀 출시 준비의 우선순위와 공식 절차·확인 사항 기록 — 출시 범위와 실행 순서를 판단할 수 있도록 정리.
- `result/20261201/steam-onboarding-details/summary.md`: 스팀 개인 판매자 계좌·세무·심사 절차와 국내 확인 사항 기록 — 가입 준비물을 구체적으로 확인하기 위해.
- `result/20261201/korean-solo-steam-cases/summary.md`: 한국 1인 개발자의 스팀 등록과 국내 등급·심사 경험 및 출처 정리 — 실제 행정 절차를 살펴보기 위해.
- `result/20261201/steam-rating-fee-check/summary.md`: 국내 게임 등급분류 수수료 표와 감면·간소화 공지 확인 — 사례 비용과 실제 적용 금액을 구별하기 위해.
- `result/20261201/stove-game-rating/summary.md`: 스토브 자체등급분류와 과거 비용 지원 및 스팀 병행 시 확인 사항 정리 — 국내 심사 비용의 대안을 검토하기 위해.
- `result/20261201/stove-exclusivity-rating-options/summary.md`: 스토브 공개 계약의 타 플랫폼 동시 출시 조항과 에픽·마이크로소프트 등급분류 경로 조사 — 독점 여부와 대안을 비교하기 위해.
- `result/20261201/ai-solo-steam-release-cases/summary.md`: AI 활용 1인 개발 게임의 실제 스팀 출시 사례와 국내 행정 정보의 확인 한계 기록 — 출시 절차에 관한 추정을 줄이기 위해.
- `result/20261201/indie-rating-cost-reality/summary.md`: 1인 개발자의 무료 등급분류 이용 사례와 미분류 유통 가능성 및 확인 한계 정리 — 실제 심사비 부담 경로를 파악하기 위해.
- `result/20261201/strategy-flags-status/summary.md`: 전략별 AI 실험 완료 상태와 최종 결과 요약 — 추가 확인 실행의 현재 상태를 파악하기 위해.

## 2026-12-01 문명에서 비롯한 재미의 의도 분석

- `result/20261201/civilization-fun-intent/analysis.md`: 현재 설계에 비춘 장기 성장과 다음 목표의 순환에 대한 추론 기록 — 게임의 핵심 재미에 관한 질문을 살피기 위함.
- `request/civilization-fun-intent.md`: 요청 내용과 결과 경로 기록 — 작업 추적을 위함.

## 2026-12-01 엇갈린 보상과 체험 관점 검토

- `result/20261201/staggered-rewards-review/analysis.md`: 초기 보상 순서와 체험·다음 기대의 개선 가설 기록 — 전투를 이어 가고 싶은 흐름을 점검하기 위함.
- `request/staggered-rewards-review.md`: 요청과 결과 경로 기록 — 작업 추적을 위함.

## 2026-12-01 그래픽 첫인상 비교 시안

- `graphics-pixel-unify/index.html`, `1-1.html…3-5.html`, `img/`, `README.md`: 여섯 화면의 전경과 열다섯 가지 원본·후보 확대 비교를 작성 — 그래픽 변경을 항목별로 고르기 위함.
- `assets_candidate/graphics-pixel-unify/preview.py`: 캡처 합성과 HTML 생성 절차를 보존 — 같은 프레임으로 비교를 재현하기 위함.

## 2026-12-01 나무·산 게임 캡처 재작업

- `redraw/render.py`, `redraw/pages.py`, `graphics-pixel-redraw/trees/index.html`, `graphics-pixel-redraw/mountains/index.html`: 별도 자산 루트에서 수관과 산 타일을 교체하고 원본·후보를 같은 프레임에서 캡처 — 장면 전체 필터에서 생긴 왜곡을 없애고 실제 자산 교체 결과를 판단하기 위함.
- `graphics-pixel-unify/index.html`, `first-review.html`: 첫 화면에 새 비교를 올리고 이전 합성 시안을 별도 링크로 보존 — 검증한 후보를 먼저 볼 수 있게 함.

## 2026-12-01 전투맵 산을 그린 조각으로

- `tools/spritetool/assets/ver5-mountains/sheet1.png`, `sheet2.png`, `README.md`: codex로 그린 산 그림 원본 두 장(한 칸짜리 7, 큰 산 5, 낮은 능선·숲 언덕 3) — 칸마다 같은 원뿔을 세우던 산이 못판처럼 보여, 사용자가 시안 셋 중 그린 조각 안을 골랐다.
- `tools/mountains/pixelize.py`, `tools/mountains/build_mountains.py`: 마젠타 바탕 그림을 조각으로 자르고 전투맵 팔레트로 바꿔 도트로 줄이고 발치의 외곽선을 지움 — 아이템 아이콘과 같은 그림→도트 변환을 산에 쓰기 위함.
- `assets/graphics/map/mountains.png`, `mountains.json`, `assets/graphics/index.json`: 산 조각 시트와 그 목록(`mountains`) 추가.
- `internal/gui/assets.go`: `index.json`의 `mountains` 시트를 지형 시트처럼 소품으로 읽음.
- `internal/gui/field_native.go`: `nativeMountains`가 2×2 산 자리에 큰 조각(가장자리는 낮은 조각)을 먼저 놓고 남은 칸을 한 칸짜리로 채움, `mountainDepth` 추가 — 산에 크기 위계와 산줄기 느낌을 주기 위함. 평지·구릉과 덜 구별되는 점은 사용자가 그대로 두기로 함.
- `tools/worldmap/gen_terrain.py`, `docs/data-map.md`: 전투맵 산이 이제 어느 그림을 쓰는지로 설명 고침. 월드맵 시안과 장면맵 먼 산(`sc_mtn_*`)은 예전 원뿔 그대로.

## 2026-12-01 직육면체 절벽을 산으로

- `assets/scenario/hero/maps/map20.json`(망탕산): 절벽(`h`) 25칸을 모두 산(`n`)으로 — 네모난 흙덩이 절벽이 그린 산 조각 옆에서 가장 어색하다는 사용자 판단. 절벽과 산은 모든 병과가 못 들어가는 칸이라 전투 규칙은 그대로다.
- `assets/scenario/hero/maps/map05.json`(사수관): 숲 가장자리의 절벽 13칸을 산으로(이 맵에는 관문 칸이 없다).
- `assets/scenario/hero/maps/map06.json`(호로관): 관문 성벽이 박힌 줄과 그 뒤(y ≤ 1)의 절벽 126칸만 남기고 골짜기 벽 332칸을 산으로 — 관문에 붙은 절벽만 남기라는 지시.

## 2026-12-01 장면맵 잎나무·대나무 색 가라앉히기

- `tools/tree_tone.py`: 잎나무 8종(`stree_broad_*`, `stree_old`, `stree_bush_*`, `stree_willow`, `stree_pine_*`)의 초록 다섯 단계와 대나무 4종(`stree_bamboo_*`, `stree_sasa`)의 잎·줄기 색을 정확한 색 치환으로 바꾸는 도구 — 나무가 장면 바닥·지붕보다 훨씬 밝아 따로 놀고, 대나무는 혼자 청록·연노랑이라 가장 이질적이라는 사용자 판단. 꽃나무(`stree_plum_*`, `peach_bloom_*`)는 화사함을 지키려고 그대로 둠.
- `assets_candidate/tiles/stree_*.png`(12종), `assets/graphics/map/extra.png`: 위 도구로 원본과 시트의 같은 칸을 함께 바꿈.
- `tools/build_tree_sway.py`: 잎 색 단계(`RAMPS`)와 대나무 줄기·잎 색(`BAMBOO_WOOD`, `BAMBOO_RAMP`)을 새 색으로 — 흔들림 시트를 새 색으로 굽기 위함. `assets/graphics/map/sway.png`, `assets_candidate/tiles/sway/*.png` 다시 구움(`index.json`의 칸 위치는 그대로).
- `assets/graphics/map/props_snow.png`, `props_snow.json`: `tools/snow_props.py`로 눈 버전 다시 구움.

## 2026-12-02 호로관 절벽을 그린 암벽으로, 복숭아나무 색

- `internal/gui/field_native.go` `nativeMountains`: 절벽(`h`) 칸을 직육면체 블록 대신 그린 암벽 조각으로 — 산을 그린 조각으로 바꾼 뒤 관문 옆에만 남은 직육면체가 어색하다는 사용자 판단, 시안 나안(관문 양옆 높은 암벽) 채택. 2×2칸마다 `mtn_cb*`, 남은 칸에 `mtn_cs*`. `nativeObjects`는 절벽 블록을 더 그리지 않는다(`drawCliffTop`은 부르는 곳이 없어짐).
- `tools/mountains/build_mountains.py`: 시트마다 배율을 두고 조각 종류 `c`(한 칸 암벽)·`C`(2×2 암벽)를 추가, 시트를 1024 폭 선반으로 — 암벽 조각 6개를 같은 빌드에 넣기 위함. 원본 `tools/spritetool/assets/ver5-mountains/sheet3.png`.
- `assets/scenario/hero/maps/map06.json`(호로관): 성벽에서 두 칸 안의 산·절벽은 절벽으로, 그 밖의 절벽은 산으로 — 암벽을 관문 둘레에만 세움.
- `tools/tree_tone.py`, `tools/build_tree_sway.py`: 복숭아나무(`peach_bloom_*`) 분홍 네 단계도 가라앉힘 — 색만 바꾸는 안에 복숭아나무도 포함이라는 사용자 지시. 매화는 그대로. `extra.png`, `sway.png`, 눈 버전 다시 구움.
- 성벽 끝 전용 암벽 블록, 성벽 아래 바위 덧그림, 바위 셋, 성벽·암벽을 이어 그린 조각을 차례로 시도했으나 모두 어색하다는 사용자 판단으로 빼고 시안 나안 그대로 둠.

## 2026-12-02 산·구릉·대나무 추가 손질

- `assets/data/game.json`, `terrain.json`, `internal/gui/field_native.go`, `hud.go`, `internal/cli/ascii.go`, `tools/mapgen/stage_ascii.py`: 땅 `N`(황무지 산) 추가, 값은 산과 같고 바닥 층만 황무지 — 황무지 맵에서 산 아래 초록 바닥과 초록 발치가 얼룩처럼 보여서(사용자 승낙 1번). 조각은 풀색을 흙색으로 바꾼 `mtd_*`(`tools/mountains/build_mountains.py`).
- `assets/scenario/hero/maps/map22.json`(강하 107칸), `map03`·`06`·`09`·`12`(1~6칸): 황무지와 맞닿은 산 칸을 `N`으로.
- `tools/mountains/build_mountains.py`, `nativeMountains`: 2×2 산 4개(`sheet5.png`)와 3×3 산 2개(`sheet6.png`, `mtn_h*`) 추가, 산줄기 안쪽 3×3 자리에 먼저 놓음 — 큰 조각이 다섯뿐이라 같은 봉우리가 반복돼서(3번). ㄱ자·긴 능선은 그림 생성이 대각선을 못 맞춰 만들지 않음.
- `internal/gui/worldmap.go` `relief`: 월드맵 산을 같은 조각으로(북서쪽은 돌색 `mts_*`·눈색 `mtw_*`) — 아직 쓰지 않는 화면이지만 나중을 위해 맞춰 두라는 지시(2번). 화면으로 확인 못 함.
- `tools/worldmap/gen_terrain.py` `knoll`: 구릉의 밝은 면·그늘 면 차이를 키우고 바위색 돌을 드문드문 — 그린 산 옆에서 매끈한 얼룩으로 보여서(5번). 높이·이어짐은 그대로.
- `tools/bamboo_redraw.py`, `tools/spritetool/assets/ver5-trees/bamboo.png`: 대나무 4종을 그림에서 다시 구움, 잎은 덩어리·외곽선은 둘레만 — 잎마다 검은 선이라 숲이 지글거려서(6번). `extra.png`, `sway.png`, 눈 버전 다시 구움.
- 되돌림(같은 날): 다시 그린 대나무는 버림 — 사용자 "대나무는 버려. 후 엄청 별로야." 타일 4종·`extra.png`의 네 칸·`sway.png`·눈 버전을 다시 그리기 전(색만 바꾼 판)으로 되돌리고 `tools/bamboo_redraw.py`와 그림 원본은 trash로 옮김. 황무지 산·큰 산 조각·구릉은 그대로 반영.
- 전투맵 숲(4번)은 소나무가 산 조각 속 소나무와 이미 같은 팔레트라 바꾸지 않음. 장면맵 먼 산(`sc_mtn_*`)은 쓰는 맵이 없음.

- result/20261202/trait-discussion/특성-구상.md: 횡격 범위 예시를 문서에 직접 추가 — 별도 그림 없이 구상을 이해하도록 함.

## 2026-12-02 23~24장 피드백 (출전 수·승급 선택·부관 장비·융중·서서 동선)
- `assets/scenario/hero/stage22.json`, `stage25.json`: 출전 `Max` 10→8 — 세력을 얻기 전(적벽 전)엔 8명이면 충분(사용자 12-02).
- `internal/gui/insu.go`: 인수 미리 보기에서 갈래가 둘 이상이면 아무 병종도 안 골라진 채로 열고(탭 테두리 강조·"승급할 병종을 하나 고르세요"), 고르기 전엔 승급하기 꺼짐 — 이미 골라져 있어 고를 수 있다는 걸 몰라서. `look_test.go`에 검사 추가.
- `internal/gui/officer_window.go`, `equipment_window.go`, `sortie.go`: 부관의 장비 탭·장비 창은 "부관은 장비를 장착할 수 없습니다" 안내만 — 관리 창에서는 부관에게도 장비 카드가 떠서.
- `internal/gui/door_light.go`, `tools/towngen/light_props.py`, `docs/plan-scene-exits.md`: 실내 문 햇빛에서 비스듬한 빛기둥(door_beam)을 빼고 바닥 마름모만 — 한 갈래가 삐죽 튀어 보여서.
- `assets/scenario/hero/explore23.json`, `story23.json`, `assets/scenes/ch23.json`: 서서는 조운과 신야에 남고 첫 융중 방문엔 관우·장비가 따라감(장면·탐험 모두), 관청에도 서서가 서 있음; 융중 농부·장비의 "저 아래 초가"→"저 위 초가" — 초가가 화면 위쪽이라서.
- `assets/scenario/hero/explore24.json`, `explore24_return.json`, `explore24b.json`: 관청·귀환 신야·출진 관청에 서서를 세움(장면에서는 말하는데 탐험에선 없어서); 융중 탐험에 햇살·대나무잎을 처음부터 깖 — 동자에게 말을 걸어야 효과가 켜져서.
- `assets/scenes/ch24.json`: 24장 거리 장면을 탐험과 같은 신야성 맵(S_xinye) 북문으로 옮기고 유비가 성문으로 걸어 들어옴(전엔 소패 맵); 초가 앞 제갈량을 [4,1](건물 오른쪽 아래)로 — 건물에 가려 반투명해서.
- `assets/scenario/hero/story24.json`, `stage24.json`, `story25.json`, `story25v.json`: 제갈량이 관우·장비·조운을 운장·익덕·자룡 대신 관 장군·장 장군·조 장군으로 — 만난 지 얼마 안 되고 나이도 아래라서. 24장 유표 대사 "아닐세, 현덕. 자네도 차차 알게 될 걸세."로.
- `docs/fullstory.md`: 23장 요약에 서서가 신야에 남고 관우·장비가 따라가는 흐름 반영.
- 23장 저잣거리: 단복을 없앴다. 노래하는 사람은 이름표 "청년"(xushu_youth)으로 나와 "황숙을 뵙습니다" 하고, 유비("가만, 아는 얼굴인데")와 장비("그 뭐더라")가 알아본 뒤 서서로 바뀌어 본명을 밝힌다. 설정: 본명이 서서이고, 서복은 젊어서 칼 차고 쫓기던 때의 가명(위략과 순서 반대, 사용자 결정). 끝은 서서가 조운과 성에 남고 관우·장비가 융중에 따라간다. 지난 이야기 제목 "저잣거리의 노래", 서서·서복 열전, fullstory·문서의 단복을 고쳤다.
- 남아 있던 검사 실패 수리: 22장 양양 탐험에 관우를 세우고 조운·손건·미축은 성 밖 진영(Whereabouts), 양양·신야 탐험의 미축 행방 기록, 양양 장터 상인 대사 둘(말 걸 수 있는 비율), 19장 간옹 관도 소식 말풍선, 강하 진지 남쪽 PopulationNote(고순·번궁은 한 명만), 유표의 저택 크기는 같은 공백 목록에 추가(큰 실내 지도는 따로). autoplay의 핵심 장수 목록을 scenario.json SortieCore로 옮김(엔진에 인물 id 금지). 21장 유벽 걷기가 덤불을 피해 돌아감. 23장 동자·제갈균 반 칸 → [3,2].

- 24장 성문 술상: 제갈량이 술상 옆([5,4])에 서 있다가 유기의 하인이 들판 쪽에서 오고, "다녀오겠습니다" 뒤 하인과 함께 성 밖 들판으로 나간다(전에는 성안으로 들어감). 25장 문병: 양양에는 조운만 따라가고 관우·장비(신야 성문)·손건·간옹·미축(신야 관청)은 신야에서 배웅, 문병 뒤 양양에서도 조운만. 양양 장터 상인·우물가 아낙 대사로 말 걸기 비율 유지.
## 2026-12-02 특성 발휘 조건(spe.md)·특성치 500 정리·관평 특성
- `assets/data/traits.json`·`internal/core/needs.go`(새, `TraitIdle`·`abilities`)·`internal/content`(`Trait.Needs`, `Need*`, `Skill.Categories`, 검증): 특성마다 보유자 부대에 바라는 조건을 태그로(기병·근접 공격·근접 공격 아님·원거리 사격·책략·단일 대상 책략·약화·계략·공격/계략/회복/강화 책략, 42개) — 사용자 "특성에 태그를 붙이는 식으로 표현하고, 발휘 안 되면 회색". 판정은 병종과 부관 것까지 합친 책략으로.
- `internal/gui/ui_kit.go`(`traitChip`·`smallChips`의 회색, `traitNeeds`·`idleNote`, 카드 머리에 "○○일 때"), `officer_cards.go`·`unit_window.go`·`deputy_window.go`: 발휘되지 않는 보유 특성을 회색 칩과 "지금은 발휘되지 않습니다" 안내로. 부관이 주는 특성은 주장 부대로 판정. 게임 캡처(특성 탭·부관 임명 창)로 확인.
- 규칙 변경은 둘: 기마술 → 기병기동술(`mount_move`, 기병일 때만 이동력 +1, 500 그대로 — 사용자 "이동력 1밖에 안 되고 한 기만"), 기마사격은 기병일 때만(`combat.go`). 질풍(절영·백마)·마중적토(적토마)는 장군이 탄 말이라 누구나 — 사용자 결정. 질풍의 선행 특성(기마술) 삭제. 십자사격의 활 무기 조건 삭제(기사 기병도 씀) — 사용자 "활 사격은 원거리 사격으로 합쳐야".
- 책략 분류 공격·계략·회복·강화(사용자: 혼란은 계략으로 따로). 팔진도(`mixed`)는 아군 쪽 강화·적 쪽 계략이라 강화 연장·상태이상연장·파진이 쪽마다 붙음(`castSpell`).
- 상태이상연장(+2턴)이 물리 명중 약화·충격·위압에도 붙음(`debuffTurns`) — 설명 "자신이 건 능력치 약화"대로.
- 효과 없는 특성 5개 삭제(견제·계략강화·교란·압박·참언)와 그것을 요구하던 폐지 기술 11개(`skills.json`). 상태이상연장은 다른 작업에서 장구를 합쳐 살아남음.
- 특성치(사용자 지정): 특성치 500인 특성을 출처별로 다시 매김(안·근거: `result/20261202/trait-cost-500`, https://claude.ai/artifact/UFCzEdxRzujVMBjMZ3N8yb). 초급 병종 강 700·중 500, 심공 1000, 800 → 700(고지 사격·구휼·밀집대형·근접사격), 약화는 공격력·방어력·정신력 저하류 1200(호통·함진·충격 포함)·그 밖 700(저지·이동속도 저하 포함), 연전 1500, 청공 1500. 의협·도술 회복 10% → 20%(사용자 "10%가 너무 약하더라").
- 청공 → 횡베기(`sweep` 0.3, 근접 공격 때 공격자 주변 8칸 중 대상 쪽 좌우 90° 안의 네 칸, 바로 앞 칸 제외). 관평 고유를 기습·결사·추살에서 둔격(물리 명중 시 민첩 저하, 700)·몰아치기(약화된 적에게 연속 공격 확정, `double_vs_ailing`, 1000)·횡격(`flank` 0.4, 근접·원거리 대상 양옆, 1200)으로 — 사용자 "신규 셋이 들어가고 기존 셋은 없어져서 셋 유지". 사방격(원) 30%·팔방격(원) 대각선 20%. 옆 칸 방향은 찔러공격처럼 긴 축(`blowDir`).
- `internal/core/trait_rules_test.go`(새): 기병기동술·기마사격·횡베기·횡격·몰아치기·물리 약화 연장·팔진도 양쪽·회색 판정(부관 책략 포함)·데이터. 기존 테스트의 근접사격·밀집대형 특성치, 기마사격(기병으로), 지운 교란 검사 고침.

- `docs/story/fullstory.md`, `docs/story/story-branches-outline.md`, `docs/story/_design_28_end.md`: 핵심 이야기 문서 이동; `docs/story/README.md`: 문서 위치·역할·결정과 초안 상태 기록 — 흩어진 이야기 기준을 한곳에서 찾도록 함.
- `AGENTS.md`, `docs/README.md`, 관련 문서·도구 주석: 이야기 문서의 새 위치와 목차 연결 — 작업자가 현재 경로를 찾도록 함.
- `tools/storydb/storydb.py`, `tools/script_edit/apply.py`: 전체 이야기 파일 경로 변경 — 검색과 대사 반영 도구가 이동한 문서를 읽도록 함.

## 2026-12-03 박망파 이후 장판파까지 변경 확인
- `result/20261203/ch25-changban-status/summary.md`: 관련 요청·결과 기록과 현재 이야기 데이터의 확인 결과를 기록 — 기존 요청 반영 여부와 확인 한계 전달.
- `result/20261203/ch25-changban-status/summary.md`: 대상이 신야 전투 이후이며 요청 시점이 오늘 아침이라는 정정과 재검색 결과 추가 — 이전 작업과 오늘 요청을 구분.

## 2026-12-03 신야 전투 후 장판파 직전 녹화
- `result/20261203/xinye-changban-video/story.mp4`·`summary.md`: 연의 모드 신야 전투 직후부터 장판 들길까지 현재 이야기 장면을 녹화 — 장면 확인 요청.

## 2026-12-03 아두(강보) 비전투 도트
- `../tools/unit3d/scene_people.py`(저장소 루트): 강보에 싸인 갓난아기 3D 모형(`bundle`·`baby`)과 아기를 두 팔로 안은 사람 빌더(`carrying`: idle·walk·hush·kneel·stoop, 한쪽 무릎 `one_knee_pose`), 아기 얼굴 2D 도장(`BABY_FACE`·`HELD_FACE`) 추가 — 26장 무너진 마을에서 조운이 아두를 찾아 안고 미 부인 앞에 무릎 꿇는 장면에 아기 그림이 없었음.
- `tools/doteditor/tools/civ3d.py`: `adou_baby`·`zhaoyun_adou` 등록, 강보 색을 horseSkin 태그로(`SWADDLE_COLORS`) — 비전투 시트가 쓰지 않는 태그라 다른 색과 겹치지 않게.
- `tools/doteditor/units/adou_baby_noncombat.yaml`·`zhaoyun_adou_noncombat.yaml`, `assets/sprites/adou_baby_noncombat.spr`·`zhaoyun_adou_noncombat.spr`: 새 시트(조운 쪽은 `zhaoyun_noncombat`과 같은 머리·태그 색, `Pose: kneel`·`stoop` 줄) — 장면에서 바로 쓸 수 있게. 미리보기 `result/20261203/adou-sprites/`.

## 2026-12-03 미 부인 비전투 도트
- `../tools/unit3d/scene_people.py`(저장소 루트): 미 부인 빌더 `lady` 추가 — 2D 머리 `LADY_HEAD`(검은 머리를 귀 덮어 빗어 뒤통수 위로 높이 튼 쪽, 금비녀), 바닥까지 끌리는 심의(深衣)에 짙은 단(緣)·상아색 속깃·교령, 아래로 처진 넓은 소매, 비단신, 남자보다 1할 가는 몸(`LADY_SLIM`), 줄 idle·walk(소매 속 두 손 모음)·greet(액션, 고개 숙임)·lean(담에 기대 앉아 다친 다리 뻗음)·lean_baby(같은 자세로 아두 안기, `placed_baby`·`HELD_FACE` 재사용)·rise(한 무릎 세우고 벽 짚으며 반쯤 일어남) — 26장 당양에서 미 부인이 일반 아낙네 시트(`commoner_woman`)를 써 귀부인으로 보이지 않았음.
- `tools/doteditor/tools/civ3d.py`: `lady_mi` 등록(자줏빛 themeB·자두빛 단 themeA·상아 iron·바랜 금 themeC·검은 머리·강보 horseSkin), 포즈 lean·lean_baby·rise, 액션 greet — 삼국지 14 그림을 구하지 못해 연의·한대 복식으로 지음.
- `tools/doteditor/units/lady_mi_noncombat.yaml`, `assets/sprites/lady_mi_noncombat.spr`, `internal/sprite/testdata/units/lady_mi_noncombat.png`: 새 시트와 골든 — 장면에서 `Look.Scene`과 `"Pose": "lean"`·`"lean_baby"`·`"rise"`로 쓰게(연결은 데이터 작업에서). 미리보기 `result/20261203/lady-mi-sprite/`.

## 2026-12-04 26장 양양 성문 앞(c26-start) 연출 보강 및 1초 키프레임 MP4
- `cmd/_uidemo-vm/main.go`: MP4 인코딩(`libx264`)에 `-g 60` 추가 — 60fps 영상에서 1초마다 키프레임을 넣어 seek가 매끄럽게 되도록.
- `internal/gui/scene_arrow.go`: `arrowLands`에서 화살 피격(`hit`) 시에도 스파크 이펙트(`block`)가 나오도록 보강 — 화살 착탄 시 시각 반응이 분명하게 보이도록.
- `tools/scene_beats/xiangyang_gate.py`, `assets/scenes/ch26.json`: 목적지 진행 속도 상향(`K=1.6`, `LEAD=0.7`), 유비 셀 우선 예약·체류 반경(`0.95`)·속보 히스테리시스로 포커스 구간 흔들림/끊김 해소, `c26-a04` 일제사격 앞줄 14명 전체 분산 배치 및 착탄 대기 연장(`V1=9.0`), 교전 화살 근접 반응 반경 확대(`0.55`→`0.9`), 채모 성문 개방 직전(`ORDER-0.6*K`) 스크롤 정렬. 결과 `result/20261204/ch26-s2-polish/`.
- `tools/scene_beats/xiangyang_plan/sim.js`, `export.js`, `tools/scene_beats/xiangyang_gate.py`, `assets/scenes/ch26.json`: 채모 합류 명령 지연(`ORDER=28.2`, 장비·조운 교전 약 5.6초 확보), 형주병이 좌상단 교전선과 우하단 백성 호위대 사이로 파고들어 진열을 무너뜨린 뒤 후퇴(47.8), 유비를 쌍검 전투 보병(`liubei`)으로 바꿔 백성 호위 교전, 추격 기병(`bandD`)·점진적 흩어짐·난전 말풍선 14종 추가로 끝까지 추격 난전 유지. 결과 `result/20261204/ch26-s2-battle-retreat/`.
- `internal/gui/scene.go`, `internal/gui/scene_strike.go`, `tools/scene_beats/xiangyang_gate.py`, `assets/scenes/ch26.json`: 조운 흰색 진영색(`gongsun`), 유비 기마 쌍검(`liubei_mounted_sword`), 조조군 친위대(`royal_guard`/`royal_guard_horse`), 유비군 근위병(`guards`)·노병(`crossbow`) 개편; 공격 `Tempo=1.6`·`SWING=0.62`로 4프레임(`900ms`) 1-2-3-4 완주; 공격 모션(`s.swing`) 중 이동 방향 덮어쓰기 방지 및 타격/피격 시 대상 방향 유지; `Push`·`Back`·`hit` 시 일기토와 동일한 흙먼지(`dustPuff`) 추가. 결과 `result/20261204/ch26-s2-units-motion-dust/`.
- `internal/scenes/scenes.go`, `check.go`, `internal/gui/scene.go`, `../.claude/skills/scene-staging/check_scenes.py`, `assets/scenario/hero/story26.json`, `assets/scenes/ch26.json`, `tools/scene_beats/xiangyang_gate.py`: 장면 `CheckIgnore`(Who·Prop·Reason 필수) 예외 시스템 추가 및 `c26-village` 미 부인 우물 투신 예외 기록, `c26-camp` 조운의 미 부인 보고 대사("공자를 제게 맡기시고, 스스로 우물에 몸을 던지셨습니다.") 및 `백성#2` 위치 보정, 장면 `Fade: "out"/"in"` 단계 추가로 `c26-start` `"조조군이 따라붙는다!"` 직후 1.2초 암전 마무리.
- `../.claude/skills/scene-crowd-sim/SKILL.md`: 2D 벡터 구도 시뮬레이션 → 8방향 격자 보행 및 일기토 참조 전투 변환(`Tempo=1.6`, `Push`/`Back` 흙먼지, `ArrowAt`, `Fade:"out"`, `CheckIgnore`, 1초 키프레임 MP4 검증) 워크플로우를 다른 장면에서도 재사용할 수 있도록 스킬로 정리. 결과 `result/20261204/scene-crowd-sim-skill/`.
- `tools/title_reel/chibi_shore_plan/sim.js`, `export.js`, `tools/title_reel/chibi_shore_sim.py`, `tools/title_reel/build.py`, `assets/scenes/title/reel.json`, `internal/gui/uidemo_titlereel.go`, `internal/gui/scene_arrow.go`: 타이틀 릴 컷 19 `shore`(적벽 나루·평지 조조군 도주 & 오군 추격)를 `scene-crowd-sim` 방식으로 개편하고, 보행 속도(`pace`)·선행 시야(`LEAD=1.4`, `TICK=0.4`)·대각선 교차 방지로 끊김 해소; `-ui titlereel -node <컷>` 즉시 오픈 및 `scene_arrow.go` 음수 좌표 불화살 인덱스 패닉 수정. 결과 `result/20261204/chibi-shore-sim/`.
- `tools/scene_beats/xiangyang_gate.py`, `assets/scenes/ch26.json`: `shore`와 동일한 보행 끊김 해소 적용(`TICK=0.4`, `LEAD=1.1`, 보병·백성 기본 속도 `0.8~0.9` 하향) — 1초 미만 멈춤 `701`→`646`건, 걸음 분절 `4354`→`3996`건, 유효 타격 `851`→`887`건으로 개선.
- `../.claude/skills/scene-crowd-sim/SKILL.md`: 보행 끊김(`꾹꾹 끊김`) 원인·조정 기준(`TICK=0.4`, `LEAD=1.1~1.4`, 거리 히스테리시스 기반 `pace(i, far)` 하향 매칭, 대각선 X-교차 방지, `audit()` 멈춤/타격 동시 측정) 보강.
- `../tools/unit3d/scene_people.py`, `tools/doteditor/tools/civ3d.py`, `assets/sprites/{hejin,empress_he,liuxie,palace_maid}_noncombat.spr`, `tools/scene_maps/title_eunuchs.py`, `assets/graphics/maps/S_title_eunuchs_{palace,hall,escape}.json`, `assets/graphics/index.json`, `tools/title_reel/eunuchs_sim.py`, `build.py`, `assets/scenes/title/{reel,unlock}.json`: 십상시의 난 타이틀 릴을 3부작(`eunuchs1` 하진 피살·원소/원술 돌입·환관 도주 → `eunuchs2` 내전 소제/하태후/유협 뒷문 탈출 → `eunuchs3` 낙양성 밖 동탁 하마·환관 처단·0.5초 시차 `!`)으로 전용 맵 3종·신규 도트 4종(`SP.lady` `sit` 포함)과 함께 개편 (`Shot.check()` 0 problems). 결과 `result/20261204/title-reel-eunuchs/`.
- `internal/scenes/scenes.go`, `internal/gui/scene_strike.go`, `tools/scene_beats/xiangyang_gate.py`, `tools/title_reel/chibi_shore_sim.py`, `assets/scenes/ch26.json`, `assets/scenes/title/reel.json`, `../.claude/skills/scene-crowd-sim/SKILL.md`: `Step.FaceTarget` 옵션 추가 및 `startStrike` 조건을 `!k.riding || st.FaceTarget`으로 분리, 군중 시뮬레이션 생성기(`xiangyang_gate.py`·`chibi_shore_sim.py`)만 `FaceTarget: true`를 넣도록 수정 — 당양벌 조운 씬(`c26-break`)에서 기마 직진 중 측면 찌르기 때 조운이 좌상(`NW`)으로 돌아서던 부작용 해소. 결과 `result/20261204/crowd-sim-strike-face/`.
- `internal/gui/chronicle.go`: `layoutChronicle`에서 갈래 공유 지점의 행 높이(`sharedRow`)를 맞추고, 같은 갈래에 이전 기록이 없을 때의 `Recap`(`1막 요약`) 오표시를 막으며, 중간 합류 갈래(`firstRow > 0`, 예: `고순&제갈현 생존` 삼고초려 → `고순 생존` 박망파 전투)는 직전 도달 갈래에서 곡선으로 이어지도록 수정. 결과 `result/20261204/chronicle-cross-branch/`.

## 2026-12-04 가상 3막 28v·29v장 구현 및 신규 초상화
- `../tools/illustrations/portraits/`(`liuqi_sick`, `pangtong`, `fazheng`, `masu`, `xiahoushang`, `maliang`, `jiangwan`), `assets/graphics/portraits/`, `assets/data/{characters,characters_story}.json`: 가상 3막 신규·개선 초상화 7종 제작(구도·복장 피드백 반영) 및 `liuqi.Look.Later`(`flag-liuqi-sick`) 연결; `kuaiqi`·`shentan`·`troop_hubao`·`huangzhong/maliang/masu Playable` 반영. 결과 `result/20261204/act3v-portraits/`.
- `assets/scenario/hero/{story25v,explore27v_town,story27v}.json`, `assets/scenes/ch27v.json`: `c25v-mode`를 `c25v-z01`에 직결하고 `27v` 엔딩을 수문 부상·유기 퇴장·내부 대화 중심으로 재정리(`c28v-join-pangtong` 이관).
- `tools/mapgen/layouts/hero/map{28v,29v}.txt`, `assets/scenario/hero/maps/map{28v,29v}.json`, `assets/scenario/hero/stage{28v,29v}.json`, `assets/data/shops.json`: `28v 남양 보급고 급습`(황충 vs 조순 16합 `draw` 일기토·4턴 회군·8턴 호표기)과 `29v 상용 전투`(6턴 신탐 뒷문 개방·괴기 서신·한중 차출 반영 수비 밸런싱)·`weapons_steel` 상점 추가 및 오프닝·대화 `cutscene` 방향(`face`) 보완.
- `assets/scenario/hero/{scenario,chronicle,explore28v_xiangyang,explore29v_xiangyang,story28v,story29v}.json`, `assets/scenes/ch{28v,29v}.json`: `3막-가상` 28v·29v 스토리/장면/탐색(야외 `대장간 견습공` 상점 안내 포함)/연대기 구현.
- `internal/core/api.go`, `cmd/_balance/main.go`, `internal/content/{stock_test,waypoint_acts_test}.go`, `internal/core/{traits_test,shop_advert_test,campaign_content_test}.go`: `_balance`용 `Engine.SimLevel` 추가 및 3막-가상 테스트 기대치 동기화 (`check_scenes.py` 0 problems, `duel`/`content`/`scenes`/`core` 테스트 전체 통과, `B29V` `_balance` 4/5승). 결과 `result/20261204/act3v-impl-28v-29v/`.
- `internal/gui/uidemo_battlecanvas.go`: 스토리 출진 파티를 배치한 전체 전투맵을 잘림 없이 정확한 1x 배율(`1:1` 유닛 픽셀) PNG(`<out>/<stage>.png`)로 저장하는 `battlecanvas` 데모 추가 (`B28V` `2848×1616`, `B29V` `2592×1488` 캡처). 결과 `result/20261204/act3v-impl-28v-29v/`.
- `tools/mapgen/layouts/hero/map{28v,29v}.txt`, `assets/scenario/hero/maps/map{28v,29v}.json`, `assets/scenario/hero/stage{28v,29v}.json`: `28v`·`29v` 전투맵 지형·구도 전면 개편 — 두 맵의 구도를 실제 지형에 맞게 분리(`28v` 남양 내륙 정사각 완성+남서 한수 나루 굽이+남동 내륙 번성 큰길, `29v` 남동 양양 방면 출진→북서 산악 정사각 상용성+우측 계곡천+중앙 자연 산줄기+남서 신씨 마을), 성벽이 `y=0` 경계에 닿아 5칸 두께로 복제되던 문제와 성내 어색한 민가(`iv-`) 제거 (`B29V` `_balance` 4/5승·`LISTEN` 0건). 결과 `result/20261204/act3v-impl-28v-29v/captures/b{28v,29v}-map-1x.png`.
- `../assets_candidate/tools/gen_pixel_kit.py`, `assets/graphics/map/extra.png`, `assets/graphics/index.json`, `internal/gui/field_native.go`: 성내 돌바닥(`i--`)에 자연스럽게 어우러지는 성내용 기와 민가 타일 4종(`city_house_0..3` 및 소각본 `burnt_city_house_0..3`, 청회색 돌마당·기와지붕·백회 담장·상점 차양·우물)을 추가하고, `nativeSites`가 성내 `iv-` 셀에서 이를 자동 선택하도록 연결; `map28v`/`map29v` 성문을 모두 1칸 단일 성문으로 정리하고 교외 뭉친 마을·진영을 1칸 단위(보급고별 진영 1칸, 괴기 관문 진영 1칸+목책, 무소속 진영 제거)로 정비, `28v` 한수 나루 정박 배 3척(`Props`) 및 `29v` 남동쪽 양양 방면 진입 큰길(`l--`) 추가 (`B29V` `_balance` 4/5승·`LISTEN` 0건). 결과 `result/20261204/act3v-impl-28v-29v/captures/`.
- `../.claude/skills/battle-map/SKILL.md`: 전투맵 설계·제작·검수 전용 `battle-map` 스킬 추가(실제 지리 구도 분리, 진입 경로 핍진성, 성벽 외곽 마진 복제 방지·정사각 성·단일 성문·성내 `city_house`, 자연 산악, 마을/진영 1칸 원칙, `battlecanvas` 1x 전체 맵 육안 검수). 결과 `result/20261204/battle-map-skill/`.

## 2026-12-04 자동실행 상점 갑옷·무기 구매 및 불필요 장비 매각

- `ver5/internal/autoplay/explore.go`: `purchase`에 갑옷 우선(점수 30)·무기 차선(점수 20) 상점 구매와 불필요한 창고 무기·갑옷 매각(점수 40, 특성·전용 장비 제외) 추가, `equipNeed` 도우미 추가 — 자동실행 AI가 후반부까지 기본 갑옷만 입고 싸우다 쓰러지는 문제를 줄이기 위해 승급 예비금(`reserve`)을 지키는 범위에서 상점 장비를 업그레이드하도록 함.

## 2026-12-04 장료·우금·악진 능력치 수정 및 전 장수 Traits/TraitAt/Learn 검토

- `ver5/assets/data/characters.json`: `zhangliao` 능력치 `[93, 96, 80, 89, 90, 87]` → `[88, 96, 80, 89, 90, 87]` 수정.
- `ver5/assets/data/characters_story.json`: `yujin` 능력치 `[92, 78, 60, 91, 32, 48]`, `yuejin` 능력치 `[78, 86, 46, 82, 88, 72]` 수정.
- `result/20261204/officer-traits-learn-audit/summary.md`: 전체 208명 고유 장수의 `Traits`·`TraitAt`·`Learn` 일치 여부 검토 결과 기록.

## 2026-12-04 전 장수 Learn ⊇ Traits ∪ TraitAt 일괄 적용 및 테스트 추가

- `ver5/assets/data/characters.json`, `characters_story.json`: 고유 장수 119명(20명 + 99명)의 `Learn`에 `Traits`와 `TraitAt`의 누락 특성을 모두 포함하도록 정비 — NPC와 플레이어블 여부는 시나리오가 결정하므로 장수 데이터는 동일한 기준으로 관리하기 위함.
- `ver5/internal/content/character_traits_learn_test.go`: `TestOfficerLearnContainsTraitsAndTraitAt` 추가(규칙 의도 주석 포함) — 앞으로 추가·수정되는 장수도 `Learn ⊇ Traits ∪ TraitAt` 규칙을 지키도록 검증.

## 2026-12-04 주유·장료·조조 능력치 조정

- `ver5/assets/data/characters.json`, `characters_story.json`: 주유 통솔 98·운 28, 장료 운 82·매력 78, 조조 운 96으로 조정.

- 2026-12-04: `ver5/tools/mapgen/layouts/hero/map30v.txt`, `ver5/assets/scenario/hero/maps/map30v.json`, `ver5/assets/scenario/hero/stage30v.json`, `ver5/assets/scenario/hero/story30v.json`, `ver5/assets/scenario/hero/explore30v_jiameng.json`, `ver5/assets/scenes/ch30v.json`, `ver5/assets/scenario/hero/story29v.json`, `ver5/assets/scenario/hero/scenario.json`, `ver5/assets/scenario/hero/chronicle.json`, `ver5/assets/data/characters_story.json`, `ver5/assets/graphics/portraits/{zhangren,liuzhang,liyan,wuyi,wulan,leitong,feiyi}.png`: 가상모드 3막 30v 가맹관 구원(B30V) 전투맵·스테이지·스토리·탐험·장면 연출 및 신규 장수 7인 수묵 초상화 구현 (`flag-29v-swift` 연계 8/12턴 장합 회군, 10턴 군량 고갈, 장비 vs 장합 21합 일기토, 장임 생존 부목표 `flag-30v-zhangren`, 백성 곡식 및 유장 양도 → 익주 장수 합류, `battle-map` 스킬 기준 1x `battlecanvas` 및 `_balance` 4/5승·LISTEN 0건 검증 완료) — 3막 가상모드 29v 상용 전투 직후 익주 구원·인수 전개 완성

## 2026-12-04 완만 매우 어려움(`flat_hard`) 난이도 교체 및 특성 비용 배율 지원

- `ver5/internal/content/content.go`: `Rules.TraitCostPct` 필드 추가 및 `ForDifficulty`에서 양수 특성 비용에 배율 적용 후 100단위 내림(최소 100) 처리 — 난이도별로 완만 성장에 맞춘 특성 비용을 적용하기 위함.
- `ver5/assets/data/game.json`: `flat_hard`(완만 매우 어려움)를 `EnemyShift: 0`, `XPPct: 53`, `Rules: {"StageLevelStep": 1, "TraitCostPct": 67}`로 교체.

- 2026-12-04: `ver5/tools/mapgen/layouts/hero/map30v.txt`, `ver5/assets/scenario/hero/maps/map30v.json`, `ver5/assets/scenario/hero/stage30v.json`, `ver5/assets/scenario/hero/story30v.json`, `ver5/assets/scenario/hero/explore30v_jiameng.json`, `ver5/assets/graphics/portraits/zhangren.png`: 30v 가맹관 전투맵을 사각형 성+강 구도에서 촉도 금우도 **산악 협곡 관문(`24×26`, 양옆 산악 능선·관벽 맞물림·강/성내 민가 제거)**으로 전면 재설계하고(`_balance` 4/5승, `internal/content`·`internal/scenes` 통과), 장임 초상을 정면 노(쇠뇌) 양손 조준 구도로 재작업 — 가맹관 실제 지형·관문 고증 반영 및 장임 초상 구도 개선

## 2026-12-04 실내 장면 출구·입구 좌표 수정 및 전수 검사 테스트 추가

- `ver5/assets/scenes/ch01.json`: `c01-e-tavern`(`c01-t27`, `c01-t32`) 장비·관우 퇴장 경로를 `explore01.json/tavern`의 현재 `SW` 출구(`[5, 11]` → `[2.25, 5.25]`)로 수정 — 변경된 주점 문 위치가 장면에 반영되지 않았던 문제 해결.
- `ver5/assets/scenes/ch03.json`: `c03-e-rumor`(`c03-r9`) 장비·관우 퇴장 경로 및 유비 시선(`SW`)을 `explore03.json/tavern`의 현재 `SW` 출구(`[2.25, 5.25]`)로 수정 — 옛 동쪽 출구 좌표를 쓰던 불일치 해결.
- `ver5/assets/scenes/ch05.json`: `c05-inn`(`c05-c2`) 장비·관우 `Enter` 좌표를 `explore05_town.json/inn`의 `SE` 출구(`[13, 5]` → `[6.25, 2.25]`)로 정렬 — 문 위치와 어긋나게 등장하던 문제 수정.
- `ver5/assets/scenes/ch17.json`: `c17-dong1`, `c17-dong2`, `c17-xuchu` 동승·허저의 `Enter`/`Exit` 경로를 `explore17.json/home`의 `SE` 출구(`[15, 3]` → `[7.25, 1.25]`)로 정렬 — 문 위치(햇빛)와 어긋나던 입·퇴장 수정.
- `ver5/assets/scenes/ch25.json`: `c25-road`(`c25-b01`, `c25-b08`) 장비·송충의 `Enter`/`Exit` 경로를 `S_xiaopei_office`의 `SE` 출구(`[15, 9]` → `[7.25, 4.25]`)로 수정 — 테스트에서 추가 검출된 반대쪽 벽 출입 불일치 해결.
- `ver5/internal/gui/scene_exit_test.go`: `TestRoomSceneEntersAndExitsUseDoors` 추가 — 탐험 구역에서 이어지는 모든 실내 장면의 `Enter`/`Exit`가 해당 구역의 실제 문(`Exits`) 좌표·방향과 일치하는지 자동 검증(안쪽 방 연출 `c05-inn/c05-c18/조조` 1건만 명시적 예외).

- 2026-12-04: `ver5/assets/graphics/portraits/zhangren.png`, `tools/illustrations/portraits/zhangren.png`, `tools/illustrations/portraits/fullbody/zhangren.png`: 장임 초상 v3 재작업 — 상체와 고개를 숙여 눈을 청동 가늠자(왕산)에 맞추고 노를 좌하(왼쪽 아래)로 겨누는 본격 조준 구도로 개선

## 2026-12-05 완만 매우 어려움(`flat_hard`) 정식 난이도 공개

- `ver5/assets/data/game.json`: `flat_hard`의 `"Debug": true`와 설명의 `(디버그)` 제거 — 일반 모드에서도 선택 가능하도록 변경.

## 2026-12-05 종사(`clerk`)·상서(`minister`) 병종 스프라이트 제작

- `ver5/tools/doteditor/tools/mounted_kits/minister.py`: `clerk`(종사: 흑관모·목홀·붉은 인수·상승 빛 고리 2겹)와 `minister`(상서: 평정 조관·붉은/금빛 폐슬·흰 소맷단·금테 옥홀·금인·상승 빛 고리 3겹) 3D 변환 빌더 추가 — 서생의 구휼·독려 문관 계열(`종사 → 상서`) 전용 외형을 기존 책사·세객·방술사 계열과 구분되도록 제작.
- `ver5/tools/doteditor/units/clerk.yaml`, `ver5/tools/doteditor/units/minister.yaml`, `ver5/assets/sprites/clerk.spr`, `ver5/assets/sprites/minister.spr`: 8방향×6동작(192프레임) 도트 원본 및 런타임 `.spr` 빌드 생성, 진영색 치환 검수 완료.

- 2026-12-05: `ver5/assets/data/characters_story.json`, `ver5/assets/graphics/portraits/mengda.png`, `ver5/assets/scenario/hero/{story29v,stage29v,explore29v_xiangyang,story30v,stage30v}.json`, `ver5/assets/scenes/ch29v.json`: 29v 법정(군사)·맹달(전차대, 신규 초상 추가) 합류 및 상용 출전 제외(`liubei,zhangfei,huangzhong,pangtong,zhugeliang,guanyu,mifang,fazheng`), 30v 가맹관 출전 제외(`zhaoyun,weiyan,zhugeliang,guanyu,mifang`) 및 성도 합류를 이엄(발석거)·장임(부목표 노기병)으로 정비 (`_facecheck B29V/B30V`, `internal/content`·`internal/scenes` 통과) — 29v~30v 합류 규모·병종 균형 및 양동 작전 출전 제한 일치

- 2026-12-05: `ver5/tools/mapgen/layouts/hero/map31v.txt`, `ver5/assets/scenario/hero/maps/map31v.json`, `ver5/assets/scenario/hero/stage31v.json`, `ver5/assets/scenario/hero/story31v.json`, `ver5/assets/scenario/hero/explore31v_camp.json`, `ver5/assets/scenes/ch31v.json`, `ver5/assets/scenario/hero/story30v.json`, `ver5/assets/scenario/hero/scenario.json`, `ver5/assets/scenario/hero/chronicle.json`, `ver5/assets/data/characters_story.json`, `ver5/assets/graphics/portraits/wangping.png`: 가상모드 3막 31v 양평관 확보(B31V) 전투맵(32×24 산마루 관문, 34v 공용)·스테이지·스토리·탐험·장면 및 신규 장수 왕평(연노병) 데이터·수묵 초상화 구현 (`_facecheck B31V`, `_balance` 5/5승·LISTEN 0건, `internal/content`·`internal/scenes` 통과, 1x `battlecanvas` 검수 완료) — 30v 가맹관 이후 한중 두 전선 작전 전개 구현

## 2026-12-05 문관 6종(책사·군사·세객·종횡가·종사·상서) 고정색 덧옷·실루엣 차별화 정식 반영

- `ver5/tools/doteditor/tools/mounted_kits/grand_strategist.py`, `staff_officer.py`: 공용 덧옷(`draw_vest`) 추가 및 `책사(strategist)`·`군사(grand_strategist)` 기본 병종에 먹색 배자·먹색 망토 적용(`story_cast.py` 영웅 호환 유지) — 밀집 전장에서 문관 병종 구분성 강화.
- `ver5/tools/doteditor/tools/mounted_kits/orator.py`: `세객(orator)`·`종횡가(diplomat)`를 상아색 배자/긴 겉옷 + 붉은 띠 + 사신 절봉(짧은 2단·긴 3단 술)으로 개편하고 절봉 전용 공격 자세로 셀 잘림 제거.
- `ver5/tools/doteditor/tools/mounted_kits/minister.py`: `종사(clerk)`·`상서(minister)`를 비취색 배자/금테 조복 + 사모·평정 조관 + 양손 목홀/옥홀·금인으로 확정.
- `ver5/tools/doteditor/units/{strategist,grand_strategist,orator,diplomat,clerk,minister}.yaml`, `ver5/assets/sprites/{strategist,grand_strategist,orator,diplomat,clerk,minister}.spr`: 6개 병종 8방향×6동작(192프레임) 재생성 및 `.spr` 빌드 완료.

## 2026-12-05 종사·상서 병종 데이터 신설 및 방술사·선술사 적 전용 도술 계열 분리

- `ver5/assets/data/classes.json`: `scholar.Promotes`를 `staff_officer·orator·clerk`로 변경, `clerk(종사) → minister(상서)`에 구휼·독려·각성·지형정비(`Prefer: heal`) 이관, `sorcerer(방술사) → mystic(선술사)`를 적 전용 독립 도술 계열(`Prefer: status`, 약화 5종 + 봉책·부동·봉격)로 재편 — 아군 회복·강화 문관과 적 도술 계열의 정체성 분리.
- `ver5/assets/data/traits.json`, `ver5/assets/data/skills.json`: `spell_seal(봉책)`·`spell_root(부동)`·`spell_disarm(봉격)` 특성 및 `seal_spell`(Deprecated 해제)·`root_spell`·`disarm_spell` 스킬 연결.
- `ver5/assets/data/characters_story.json`, `ver5/assets/data/mapeditor.json`: `장각·장보·장량`만 `mystic(선술사)` 유지하고 `제갈현·미축·번아·순욱·마량·장완·비위`를 `minister(상서)`로 변경, `mapeditor.json`에 `clerk`·`minister` 추가.
- `ver5/internal/content/class_pools_test.go`, `spell_roots_test.go`, `officer_traits_data_test.go`: `clerk`·`minister` 병종 풀·스펠 루트·지형정비 검증 반영 (`internal/content`·`internal/ai` 통과).

- 2026-12-05: `ver5/tools/mapgen/layouts/hero/map31v.txt`, `ver5/assets/scenario/hero/maps/map31v.json`, `ver5/assets/scenario/hero/stage31v.json`: 31v 양평관 전투맵을 사용자 스케치 구도(상단·하단 산악 사이에 위아래로 맞물린 우측 이중 관벽 양평관 + 좌측→하단우로 흐르는 한수와 2칸 목교 + 좌하단 유비군 출진→좌중단 왕평 전초→우측 양평관 공략)로 재설계하고 `_balance` 4/5승(13.6턴)·LISTEN 0건·1x `battlecanvas` 검증 완료 — 성처럼 보이던 기존 구도를 실제 관문 구도로 교정

- 2026-12-05: `ver5/internal/gui/uidemo_battleplay.go`: 스테이지 자동 전투 플레이 MP4 녹화용 `battleplay` UI 데모 추가 (`B29V_play.mp4` 3600프레임 60fps 녹화 및 Google Drive 업로드) — 전투 AI 진행 양상 시각 확인

- 2026-12-05: `ver5/tools/mapgen/layouts/hero/map29v.txt`, `ver5/assets/scenario/hero/maps/map29v.json`, `ver5/assets/scenario/hero/{stage29v,story29v,explore29v_xiangyang,chronicle}.json`, `ver5/assets/scenes/ch29v.json`: 29v 상용 전투 전면 개편 — 괴월·신씨 마을·"한중 병력 차출" 모순 제거, 신탐·괴기가 험한 지세와 전방 목책을 믿고 방비하는 상황에서 조운 전방 유인 + 법정·맹달·위연의 촉 산길(서북/한중 방면) 후방 기습으로 적군 혼란 유발, 신탐/괴기 격파 승리로 변경 (`_balance` normal 4/5승·8.4턴·LISTEN 0건, `internal/content`·`internal/scenes` 통과, 1x `battlecanvas` 검증 완료) — 상용 전투의 지리·전략적 개연성 및 양면 기습 재미 강화

- 2026-12-05: `ver5/internal/gui/scenario.go`: `Bare` 서술(`drawBareNarration`)과 막 마감 카드(`drawCard`)도 일반 서술(`drawNarration`)과 동일하게 `!staged || !g.scene.leaving` 조건으로 가드 — 오프닝 수묵 지도 마지막 서술(`c01-pro4`) 페이드아웃 직후 장면 암전(`g.scene.leaving`) 중에 서술이 다시 밝게 찍히며 재페이드아웃되던 버그 수정

- 2026-12-05: `ver5/assets/data/characters_story.json`, `ver5/internal/content/trait_prerequisite_audit_test.go`: 법정(`earth`)·순유(`water`)·여몽(`swim`)·장패(`mountain_footing`)·유벽(`mountain_footing`)의 자기 병종 중복 특성 제거 및 전수 감사 테스트 `TestOfficerTraitsDoNotDuplicateOwnClass` 추가 (`go test ./internal/content/...` 통과) — 장수 고유 특성과 자기 병종 특성 중복 방지

- 2026-12-06: `ver5/internal/content/vocab.go`(`IsHarmful`), `ver5/internal/core/combat.go`(`cure`, `ailing`), `ver5/internal/ai/ai.go`(`relieve`), `ver5/internal/ai/eval.go`(`relief`), `ver5/assets/data/skills.json`(`awaken`, `great_awaken`), `ver5/assets/data/traits.json`(`status_cure`, `acupuncture`), `ver5/internal/core/confusion_test.go`, `ver5/internal/ai/eval_test.go`: 상태이상 해제 병법(각성·대각성) 및 `cure`/`ailing` 공유 경로(침술·만능약)가 `content.Harmful` 외에 능력치 약화(`attack`·`defense`·`mind`·`morale`·`agility` 음수)와 이동력·사거리 약화(`speed`·`range` 음수)도 해제하고 버프는 유지하도록 수정, AI 평가(`relieve`/`relief`)와 설명 문구 일치 및 단위 테스트 추가 — 상태이상 해제 병법이 아군 약화를 해제하지 못하던 문제 수정

- 2026-12-06: `ver5/internal/content/vocab.go`(`IsAilment`, `IsDebuff`, `IsHarmful`, `disrupt` 제거), `ver5/internal/core/rules.go`, `ver5/internal/core/combat.go`, `ver5/internal/ai/eval.go`, `ver5/internal/gui/events.go`, `ver5/assets/data/traits.json`, `ver5/internal/testdata/mini/skills.json`, `ver5/internal/core/core_test.go`, `ver5/internal/core/status_unify_test.go`(새): 폐지된 `disrupt` 잔재 제거 및 상태이상·약화 관련 특성 일괄 통일 — 침착(`cleanse`)은 `cure()` 공용으로 상태이상+약화 해제, 교화(`aura_clean_stats`)는 `IsDebuff`로 능력치+이동/사거리 약화 해제, 화전(`pass_ailments`)·군율/엄명(`status_immune`/`status_ward`)·몰아치기(`double_vs_ailing`)·약점공략(`crit_vs_ailing`)은 `IsHarmful`/`ailing` 기준으로 상태이상+약화 전체 처리, 간파(`dispel`)·역계(`reflect_status`)는 `KindMixed`(팔진도) 적군 효과 포함(역계 반사 시 시전자에게 버프가 아닌 약화로 적용), 상태이상연장(`debuff_turns`)은 독공·치명타 혼란·물리 상태이상·이속 감소까지 일괄 +2턴 적용 — 상태이상·약화 특성 간 중구난방 불일치 해소

- 2026-12-06: `ver5/tools/spellsim.py`(`SQUARE`, `banghwa`, `RainWater`/`sumol`, `CrackEarth`/`nakjin`), `ver5/assets/graphics/effects/spells/spell_terrain_{fire,water,earth}.{png,json}`, `ver5/internal/gui/player.go`, `ver5/internal/gui/effects.go`: 3×3 원소 지형 조성 책략 3종(방화 불똥 소나기·수몰 빗줄기+동심원 물결·낙진 지면 균열+돌덩이 파쇄) 시뮬레이션 및 스프라이트 시트 추가, 빈 칸 시전(`c.Target == ""`) 시에도 대상 칸 좌표(`c.X, c.Y`) 기준으로 책략 이펙트가 재생되도록 `player.go` 보강 — 지형 조성 3종 책략의 전용 연출 부재 및 빈 땅 시전 무연출 해결
- 2026-12-06: `ver5/tools/spellsim.py`(`over_blend`, `render_fire_blend`, `render_water_blend`, `CrackEarth` 흙먼지 개편, `FPS_60_SPELLS` 60fps 베이크), `ver5/assets/graphics/effects/spells/spell_terrain_{fire,water,earth}.{png,json}`, `ver5/internal/gui/uidemo_terrain_spell.go`(`terrainspell_water`, `terrainspell_earth` 추가): 지형 조성 3종 책략을 15fps→60fps(1프레임당 1애니메이션)로 상향하고 불·물을 재사용 가능한 알파블렌딩 렌더러로 개편, 낙진은 애매한 작은 돌 대신 지진 균열+자욱한 알파블렌딩 흙먼지로 재구성 — 오버라이트 느낌 제거, 프레임 부드러움 개선, 낙진 시인성 강화
- 2026-12-06: `ver5/internal/gui/player.go`, `ver5/internal/gui/field_state.go`, `ver5/tools/gen_tile_flames.py`(새), `ver5/assets/graphics/effects/flame_t{,_small}.png`, `ver5/assets/graphics/index.json`, `ver5/tools/spellsim.py`, `ver5/assets/graphics/effects/spells/spell_{scorch,blaze,fire_array,fire_dragon,inferno,inferno_back,torrent,rapids,water_array,water_dragon,tsunami}.{png,json}`: 롤백 체크포인트(`4d403018`) 커밋 후 (1) 책략 `hit` 시점에 `mark` 타일 상태를 즉시 반영해 방화 불비·지면 화염과 타일 불꽃이 동시에 붙도록 동기화, (2) 타일 불붙임 2종(`flame_t_small` 불씨·`flame_t` 불길)을 6f@110ms→36f@17ms(60fps) 알파블렌딩 발광 불꽃으로 교체, (3) 기존 불 6종·물 5종 공격 책략 전체에도 60fps 알파블렌딩(`render_fire_blend`·`render_water_blend`, 최대 4096px 시트) 일괄 적용 — 타일 점화 이음새 제거 및 불·물 연출 품질 통일
- 2026-12-06: `ver5/tools/gen_tile_flames.py`, `ver5/assets/graphics/effects/flame_t{,_small}.png`, `ver5/assets/graphics/index.json`: 타일 불꽃 2종(`flame_t_small` 24×24, `flame_t` 32×40, 각 48f@17ms)을 촛불형 수식 대신 `spellsim.py`의 난류 `Fire` 입자 시뮬레이션 + 크로스페이드 루프 + 가장자리 페더링으로 재제작, 고해상도 PNG·60fps MP4·GIF를 Google Drive(`20261206-spell-blend-overhaul`)에 업로드 — 촛불 느낌을 없애고 이글거리는 들불 질감 구현
- 2026-12-06: `ver5/tools/spellsim.py`(`render_earth` 알파블렌딩 흙먼지 + `Earth.fade` FPS 독립 침강 + `FPS_60_SPELLS = set(SPELLS)` + 상태·팔진도 60fps 베이크), `ver5/tools/spellsim_confuse.py`, `ver5/tools/spellsim_formation.py`, `ver5/assets/graphics/effects/spells/spell_{rockfall,landslide,earthquake,boulder,earth_dragon,poison_mist,poison_fog,seal_spell,root_spell,disarm_spell,confuse,great_confusion,eightfold,eightfold_ally,eightfold_enemy}.{png,json}`: 남아있던 기존 15fps 책략 13종(지계 공격 5종 + 상태이상·팔진도 8종) 전체를 60fps로 상향하고 지계 흙먼지를 알파블렌딩 구름으로 개편, 60fps MP4를 Google Drive(`earth-and-status-60fps`)에 업로드 — 모든 책략 이펙트를 60fps(1프레임당 1애니메이션)로 통일
- 2026-12-06: `ver5/tools/spellsim_formation.py`(`add_vertical_extrusion`), `ver5/tools/spellsim.py`(`poly_rock`, `render_earth` 강체 3D 다면체 렌더러), `ver5/assets/graphics/effects/spells/spell_{eightfold,rockfall,landslide,earthquake,boulder,earth_dragon}.{png,json}`: 팔진도에 바닥 진 완성 직후 백금빛 섬광과 함께 진 문양 전체가 수직 빛 커튼·상승 문양으로 솟아오르는 연출 추가, 지계 5종(낙석·산사태·지진·거암·지룡)의 복셀 덩어리를 모양이 고정된 채 회전하는 강체 3D 다면체 바위(`ConvexHull` 평면 셰이딩)로 전면 교체 — 팔진도 입체감 강화 및 지계 바위의 진흙/자갈 뭉침 해소
- 2026-12-06: `ver5/tools/spellsim_support.py`(새), `ver5/tools/spellsim.py`, `ver5/assets/graphics/effects/spells/spell_{heal,buff,debuff}.{png,json}`, `ver5/internal/gui/effects.go`: 회복(`spell_heal`, 에메랄드 이중 나선·지면 고리·반짝임)·버프(`spell_buff`, 능력치별 틴트가 적용되는 백은빛 상승 고리·빛줄기·상승 화살표)·약화(`spell_debuff`, 자홍빛 하강 고리·안개·하강 화살표)를 10~12f → 66~72f(60fps) 알파블렌딩 시트로 개편 및 `effects.go` 연동 — 회복·버프·약화 책략도 60fps 알파블렌딩 품질로 통일
- 2026-12-06: `ver5/tools/spellsim_support.py`, `ver5/tools/spellsim.py`, `ver5/assets/graphics/effects/spells/spell_{medium_supply,transport,reinforce,grand_reinforce,mp_heal,cure,item_hp,item_mp,item_cure,debuff}.{png,json}`, `ver5/internal/gui/effects.go`, `ver5/internal/gui/player.go`: 회복 책략 6종(소보급·대보급 천광·수송 유성·원군 십자파동·대원군 3×3파동·MP회복 수렴·각성 정화고리) 및 아이템 3종(식량 원기방울·술 청색기포·만능약 정화파문)을 60fps 알파블렌딩 시트로 세분화·연동하고, `spell_debuff`도 `buffTint` 색상 틴트 체계로 통일(전체 능력치 색상 보강) — 회복 등급·종류 및 아이템·강화/약화 시각 구분 강화
- 2026-12-06: `ver5/internal/gui/effects.go`(`transport_flight`), `ver5/internal/gui/player.go`(`transportShot`), `ver5/tools/spellsim_support.py`(`transport_frames` 착탄 파동 분리), `ver5/assets/graphics/effects/spells/spell_transport.{png,json}`, `ver5/internal/gui/uidemo_terrain_spell.go`(`transport` 데모): `수송` 책략이 실제 시전자 좌표(`e.fu, e.fv`)에서 대상 좌표(`e.tu, e.tv`)까지 거리에 비례하는 포물선 금록빛 유성으로 동적 비행한 뒤 착탄 시 `spell_transport` 치유 파동이 터지도록 개편 — 원거리 보급의 출발·도착 연결감 강화
- 2026-12-06: `ver5/tools/spellsim_support.py`(`transport_orb_frames`), `ver5/tools/spellsim.py`, `ver5/assets/graphics/effects/spells/spell_transport_orb.{png,json}`, `ver5/internal/gui/effects.go`: `수송` 동적 비행 빛줄기를 작은 `heal_mote` 점 대신 대형 발광 구체·십자 광채(`spell_transport_orb`) 23중 알파 궤적으로 교체 — 멀리서도 빛줄기처럼 크고 화사하게 보이도록 보강

- 2026-12-06: `ver5/tools/mapgen/layouts/hero/map32v.txt`, `ver5/assets/scenario/hero/maps/map32v.json`, `ver5/internal/gui/uidemo_mapcanvas.go`: 가상모드 3막 32v 무도 돌파(B32V) 34×26 전투맵 초안 제작(하변·저족 마을 → 4칸 한 줄 고도 잔도 / 서쪽 여울·산길 저족 샛길 우회로 → 이중 관벽 대산관 → 진창성) 및 `mapcanvas`가 단독 맵 JSON 파일도 바로 렌더링할 수 있도록 지원 — 잔도 파괴 시 우회로 강제(1안) 구도를 전장 맵에 먼저 구현하고 1x 게임 캡처로 검수

- 2026-12-06: `ver5/docs/story/_impl_28r.md`(새), `ver5/docs/story/_design_28_end.md`, `ver5/docs/story/README.md`: 연의모드 3막 첫 전투 이름을 가상모드 강릉 방어전과 구별되는 `강릉 탈취전`으로 확정하고, 2막 말미(`story27.json`) 연결 정비·탐험(`explore28r_jiangxia`)·장면 대본(`S#1~S#4`)·32×26 전투맵(`map28r.json`)·전투 배치/3단계 흐름/이벤트/장비 대 조홍 일기토 구현 설계서 작성 — 연의모드 3막 첫 전투 착수 전 설계 확정
- 2026-12-06: `ver5/tools/mapgen/layouts/hero/map28r.txt`(새), `ver5/assets/scenario/hero/maps/map28r.json`(새), `ver5/docs/story/_impl_28r.md`: 연의모드 28r 강릉 탈취전 32×26 전투맵 제작(남서 유구 상륙 나루·서쪽 샛길·서문, 중앙 강릉성·관청, 북쪽 조인 본채·북문, 동쪽 주유 진채·동문, 북동쪽 전선, 남쪽 장강) 및 `cmd/_uidemo-vm -ui mapcanvas` 시각 검수(단일 성문·모서리 패딩·들판 정리 반영) — 3진영 적대 및 영역 침범/턴 경과 발각 구도 구현 준비
- 2026-12-06: `ver5/tools/mapgen/layouts/hero/map28r.txt`, `ver5/assets/scenario/hero/maps/map28r.json`, `ver5/docs/story/_impl_28r.md`: `map28r`을 `36×26`으로 확장해 강릉성을 좌상단(`x=7..17, y=8..16`)으로 당기고, 조인 본채(`24,4`)·주유 진채(`30,16`)를 오른쪽으로 충분히 벌려 성과 전선 사이 완충 평야 확보 및 `map28r.png` 재검수 — 성에 진영이 너무 가깝던 문제 해결
- 2026-12-06: `ver5/tools/mapgen/layouts/hero/map28r.txt`, `ver5/assets/scenario/hero/maps/map28r.json`, `ver5/docs/story/_impl_28r.md`: `map28r`을 `36×28`로 다듬어 조인 본채를 북문 직결 상단(`14,3`)으로 올리고, 서쪽·동쪽 길 끝에 다리 타일(`wb-`) 나루 및 배경용 배(`boat_l_u`·`boat_u` 5척 `Props`) 배치, 강변 여울(`s--`) 제거, 북서·북동·들판 구릉(`u--`) 및 산(`n--`) 장식 추가 후 `map28r.png` 재검수 — 사용자 피드백 반영
- 2026-12-06: `ver5/tools/mapgen/layouts/hero/map32v.txt`, `ver5/assets/scenario/hero/maps/map32v.json`: 32v 전투맵을 실제 진창(보계) 지형 기반의 '진창 급습' 구도(남서 진령 산맥 소로 출진 → 서→동 위수 서쪽 여울·중앙 2칸 목교 → 북안 구릉 위 진창성·동쪽 관중 평원 + 우하단 4칸 잔도 4턴 조휴 원군 진입)로 전면 재설계하고 1x `mapcanvas` 검수 완료 — 무도 돌파 이후 진창 급습 구도와 실제 진창 지형(진령·위수·북안 대원) 일치
- 2026-12-06: `ver5/assets/data/characters_story.json`, `tools/illustrations/portraits/fullbody/guohuai.png`, `tools/illustrations/portraits/guohuai.png`, `ver5/assets/graphics/portraits/guohuai.png`, `ver5/assets/scenario/hero/{story32v,explore32v_camp,stage32v,scenario,chronicle}.json`, `ver5/assets/scenes/ch32v.json`: 가상모드 3막 32v 진창 급습(B32V) 전체 구현 — 신규 장수 곽회(근위병, 수묵 전신→256×256 초상)·뇌정(저족 궁기병) 데이터 추가, 양평관 수비(황충·법정·곽준 제외) vs 진창 급습(유비·장비·방통 필수 + 저족 동맹) 분담, 4턴 우하단 잔도 조휴 원군·잔도 방화(`wbx`)·곽회 서문 봉쇄·장비 vs 조휴 일기토 및 진창·장안(조조·유엽) 후속 장면 구현 (`jargon.tsv` 0건; 병렬 작업 중인 `stage28r.json` 파싱 오류 해소 뒤 `go test`/`_facecheck`/`_balance`/`battlecanvas` 검수 예정)
- 2026-12-06: `ver5/internal/ai/subgoals.go`(새), `ver5/internal/ai/eval.go`, `ver5/internal/autoplay/{prep,story,run,calibrate}.go`, `ver5/cmd/_autoplay/main.go`, `ver5/internal/core/engine.go`(`Engine.spawn`): 스테이지·장수 하드코딩 없이 `Sub`/`Victory`/`Defeat`/`Duels`/`Events`/`Areas`에서 전술 신호를 자동 추출하는 보조목표 달성 AI(`-player sub`)와 `-route`/`-require-subs`/`subcheck` 러너를 구현하고, `Party` 게스트 장수(`AI: false`, 예: `B28V` 황충)가 신규 스폰 시 `SpawnLevel` 보정을 받지 못하던 엔진 버그(`wasNew → c.Temp = true`)를 수정 — 가상모드 자동플레이에서 보조목표 달성률 개선(`B01`~`B20` 12/12 100%, `B01`~`B27V` 27연승 19/21 90.5% 달성) 및 게스트 장수 레벨 불일치 해소
- 2026-12-06: `ver5/docs/story-writing.md`: 평가 체크리스트 6번(전투맵과 실제 전장·서사 묘사의 일치)에 새 전투맵 착수 전 실제 지리·수계·방위 사전 조사, 관문(산악 관벽)과 성곽(강안·구릉·평원 입지) 형태 구분, 단독 `mapcanvas` 1x 선검수 절차를 명문화 — 향후 전투맵 제작 시 실제 지형과 화면 방위를 일관되게 반영
- 2026-12-06: `ver5/assets/scenario/hero/{explore32v_camp,stage32v}.json`, `ver5/assets/data/characters_story.json`: `stage28r.json` 파싱 복구 후 32v 검증 완료 — `explore32v_camp` NPC 규모·상인/병사 화자 정비, `liuye`·`leiting` `NoPortrait` 설정, 조휴 4턴 원군 4기(`Shift: -0.2`)로 조정 (`_facecheck B32V` 통과, `_balance` 4/5승·평균 18.8턴, `internal/scenes`·32v `scenegraph` 0건 통과) — 32v 진창 급습 밸런스 및 데이터 무결성 확정
- 2026-12-06: `ver5/tools/mapgen/layouts/hero/map33v.txt`, `ver5/assets/scenario/hero/maps/map33v.json`: 가상모드 3막 33v 단계 회전(B33V) 34×26 전투맵 제작(북쪽 한수 상류 여울·본 여울 → 서북 만산 구릉 → 중앙 단계 들판·단계 개울 → 동쪽 양양성 서벽·서문) 및 1x `mapcanvas` 검수 완료 — 실제 양양 서쪽(한수·만산·단계·양양성) 지형과 조인 정면 도하 + 조순 상류 우회 각개격파 구도 일치
- 2026-12-06: `ver5/tools/mapgen/layouts/hero/map33v.txt`, `ver5/assets/scenario/hero/maps/map33v.json`: 33v 단계 회전 전투맵을 사용자 구도(아래쪽 3×3 실내 양양성, 양양성 우상단을 두르며 남쪽으로 흐르는 한수·중앙 여울, 양양성 좌하단 산과 언덕, 좌상단 강·산맥 사이 3턴 기병 출현 평지)로 재제작 및 1x `mapcanvas` 검수 완료 — 실제 양양·한수 유로와 단계 회전 각개격파 구도 일치
- 2026-12-06: `ver5/tools/mapgen/layouts/hero/map33v.txt`, `ver5/assets/scenario/hero/maps/map33v.json`: 33v 단계 회전 맵에 한수 건너편 북안 번성(3×3 실내, 서문·남문) 추가 및 들판 전역에 마을·목책/울타리·숲 무리·황무지·전략 언덕을 보강하고 1x `mapcanvas` 검수 완료 — 양양·번성 쌍성 구도 완성 및 평지 시인성·전술 밀도 강화
- 2026-12-06: `ver5/internal/content/{cond,battle_events,vocab}.go`, `ver5/internal/core/{engine,battle_events,combat,growth}.go`, `ver5/internal/gui/{turn_banner,events,hud,hud_units,command,sound,player}.go`: 제3진영 상호 적대(`third`) 지원(턴 순환·스폰·경험치·GUI) 및 책략 적중 적에게 부동을 부여하는 `FxSpellRoot`(`spell_root`) 추가 — 28r 강릉 탈취전 3파전 및 보물 `책사의 부적` 구현
- 2026-12-06: `ver5/assets/data/{traits,equipment}.json`, `ver5/assets/scenario/hero/{scenario,story27,story28r,explore28r_youkou,stage28r}.json`, `ver5/assets/scenes/ch28r.json`, `ver5/cmd/_autoplay/main.go`: 연의모드 3막 `28r 강릉 탈취전` 스토리·탐험·장면·전투 구현 완료(아군 5명 기습 vs 성내 6명 + 북쪽 조인군 15기 + 동쪽 주유군 15기 `third`, 발각 전 북동쪽 전선 `Area 50` 행군, 영역 침범/10턴 경과 시 북·동문 개방 및 적 전멸 전환, 비노출 보조목표 보물 `책사의 부적` 지급), `_autoplay` `-player` 플래그 기본/특수용 주석 정리 — `rule` 플레이어 `hard` 캘리브레이션 오프셋 `+1`(Lv43 4/5, +3 5/5) 달성
- 2026-12-06: `ver5/assets/scenario/hero/maps/map33v.json`, `ver5/tools/mapgen/layouts/hero/map33v.txt`: 33v 단계 회전 전투 영역(`Play`)을 `34×26` → `29×22`로 줄여 북쪽·동쪽 빈 초원 여백을 전투 영역 밖(`Visual`)으로 정리하고 번성(`23..27, 1..5`)이 음영 경계에 걸리지 않도록 정렬 및 1x `mapcanvas` 재검수 완료 — 불필요한 빈 초원 제거 및 전장 집중도 향상
- 2026-12-06: `ver5/assets/data/equipment.json`, `ver5/assets/scenario/hero/stage28r.json`, `tools/spritetool/assets/ver5-ui/{settings.json,pixels.json,sources/item_talisman.png}`, `ver5/assets/graphics/ui/{ui.png,ui.json}`: 보물 `strategist_talisman`을 `정신부`(부채 무기 `Slot: weapon, Type: fan, Bonus: [0,0,3,0,0,0]`)로 확정하고, 부채 손잡이 끝에 황금 도가 부적이 달린 36×36 도트 아이콘(`item_talisman`)을 제작·아틀라스 빌드 — 부채 분류에 맞는 보물 정체성과 전용 아이콘 완성
- 2026-12-06: `ver5/assets/data/characters_story.json`, `tools/illustrations/portraits/fullbody/manchong.png`, `tools/illustrations/portraits/manchong.png`, `ver5/assets/graphics/portraits/manchong.png`, `ver5/assets/scenario/hero/{story33v,explore33v_camp,stage33v,scenario,chronicle}.json`, `ver5/assets/scenes/ch33v.json`: 가상모드 3막 33v 단계 회전(B33V) 전체 구현 — 신규 장수 만총(책사, 위 남색 조복·먹색 배자 수묵 전신→256×256 초상) 추가, 관우·관평·주창 필수(+ 형주 잔류 장수, 한중·상용·성도 20명 제외), 양양성 NPC 보병 1 배치, 조인 대규모 보병 여울 도하 + 3턴 좌상단 상류 평지 조순 호표기 측후방 기습(적 증원 없음) + 관평 vs 조순 무승부 일기토 구현 (`_facecheck B33V`, `_balance` rush 5/5승·LISTEN 0건, `internal/scenes` 통과, 1x `battlecanvas` `B33V.png` 검수 완료) — 32v 진창 급습 직후 형주 전선 각개격파 회전 완성
- 2026-12-06: `AGENTS.md`: "전투 난이도 측정해줘" 요청의 측정 기준 명문화 — `hard`(매우 어려움) 기준 `-offset`을 탐색해 승률 약 80%에 도달하는 기준 레벨 대비 오프셋(예: `-4` 쉬움, `+4` 다소 어려움, `+8` 매우 힘듦)으로 보고
- 2026-12-06: `ver5/assets/data/{characters,characters_story}.json`, `ver5/Makefile`, `AGENTS.md`: 전투 출전 NPC 중 특성이 비어 있던 19명(`곽가·조휴·곽회·만총·한호·주령·뇌정` + 초·중반 단역 12명)에게 병종 중복 없는 `Traits`/`Learn`을 채우고 `TestOfficerTraitsDoNotDuplicateOwnClass` 및 선행 특성 테스트(1.09s) 통과 확인; `ver5/Makefile`과 `AGENTS.md`에 3분류 테스트 타깃(`make test-design`, `make test-balance`, `make test-bug`) 추가 — 장수·시나리오 설계 시 초고속 정적 검증 강제
- 2026-12-06: `ver5/Makefile`, `AGENTS.md`: `test-bug`가 `test-design`과 `test-balance`의 정확한 여집합(`content -skip DESIGN_CONTENT_RE` + `go list ./internal/...` 나머지 전체 패키지 동적 포함)이 되도록 3분류 테스트 구조 보강 — 신규 패키지 추가 시에도 테스트 누락 방지
- 2026-12-06: `ver5/assets/data/{items,shops}.json`, `ver5/assets/scenario/hero/{explore28r_jiangxia,story28r}.json` (`explore28r_youkou.json` 삭제): 28r 탐험을 유구 나루에서 강하 나루(`강하 · 나루` → `강하 · 관청`)로 변경하고, `insu_high`(상급 인수, 가격 5000)를 판매하는 `jiangxia`(강하 보급소) 상점 신설 및 5인 정예 기습 브리핑 반영 — `test-design` 통과 확인
- 2026-12-06: `AGENTS.md`: "전투 난이도 측정해줘" 명령을 `_balance -player ai` 대신 `go run ./cmd/_autoplay calibrate -player rule -route <romance|virtual> -stage <ID> -trials 5 -target 4 -par 4`로 정정 — 실제 장비·특성·룰 기반 AI 기준의 80% 승률 오프셋 측정으로 통일
- 2026-12-06: `ver5/assets/scenario/hero/stage33v.json`: `B33V 단계 회전`의 적 병력 및 `Shift`를 원래 규모(조인·만총 `Shift: 0`, 보병 6·궁병 3 `Shift: -0.05`, 3턴 조순·호표기 3 `Shift: 0`)로 복구 — `_autoplay calibrate -player rule` 기준 `-10`으로 지나치게 쉬워졌던 난이도를 `+2`~`+4` 목표로 정상화 (현재 병렬 작업 중인 `internal/core` 변경 정리 뒤 캘리브레이션·`battleplay` 녹화 재실행 예정)
- 2026-12-06: `ver5/internal/core/rules.go` (`baseStats`), `ver5/internal/autoplay/calibrate.go` (`prepareStageState`): `SpawnPreview`(`Stage == -1`) 시 `FxCastleDefenseMind`의 `CellProps` 호출 경계 가드(`e.state.Stage >= 0`) 추가 및 `p.Prepare` 이후 새로 열린 전직 특성 학습 창(`LearningPending`) 해소 루프 추가 — `battleplay` 녹화 패닉 및 `_autoplay calibrate` 중단 버그 수정
- 2026-12-06: `result/20261206/33v-tanxi-battle/B33V_play.mp4`: `B33V 단계 회전` 3600프레임 60fps `battleplay` 영상 녹화 완료 및 `_autoplay calibrate -player rule -route virtual -stage B33V` 측정(`+12`, base 2/5, +7 3/5, +12 4/5) 기록
- 2026-12-06: `ver5/internal/gui/uidemo_battleplay.go`, `ver5/assets/scenario/hero/stage33v.json`: (1) `battleplay`가 `editorTrial`(Lv1 초기 장비) 대신 `core.NewAtWith(..., StageLevel, StoryGear: true)`로 실제 스테이지 레벨·3막 장비·전직 상태로 전투를 시작하도록 수정, (2) `B33V`의 적 일반병·호표기·양양성 NPC 수비병을 3막 상위 병종(`guards`·`heavy_infantry`·`repeating_crossbow`·`crossbow`·`royal_guard`·`heavy_cavalry`)으로 전직 적용 후 `B33V_play.mp4` 60fps 재녹화 완료 — Lv1 아군이 싸우지 않고 도망만 치던 녹화 버그와 3막 최하급 병종 노출 해결
- 2026-12-06: `ver5/tools/mapgen/layouts/hero/map29r.txt`(새), `ver5/assets/scenario/hero/maps/map29r.json`(새), `ver5/assets/data/{characters_story,equipment}.json`, `ver5/assets/scenario/hero/{scenario,story28r,story29r,explore29r_jiangling,stage29r}.json`, `ver5/assets/scenes/ch29r.json`: 연의모드 3막 `29r 형남 4군 전투` 전체 구현 완료 — 40×30 네 성(무릉·영릉·계양·장사) 전투맵, 초상 없는 단역 6명(`금선·유도·형도영·조범·진응·한현`), 보물 2종(`금쇄갑` 12턴 내 4성 점령 보상·`철태궁` 관우·황충 일기토 보상), 장사 관우·황충 단판 일기토 직후 위연의 한현 격살·장사군 혼란·위연 합류·황충 퇴각, 뒤 장면 공개 자리("주인을 벤 장수")와 유비·제갈량 독대(한고조 옹치 봉후 역발상·반골의 상 경고·날카로운 창 응답·유기 부고) 반영 및 `test-design`·`jargon.tsv` 0건 통과
- 2026-12-06: `ver5/internal/gui/uidemo_battleplay.go`: `battleplay`의 아군 턴을 인게임 기본 `ai`(`g.autoplay`) 대신 `autoplay.RulePlayer`(`Prepare`·`Learn`·`Act`)로 교체 — `rule` 플레이어 기준으로 실제 적극적인 전투 플레이를 60fps MP4로 녹화하도록 개선
- 2026-12-06: `ver5/assets/scenario/hero/stage29r.json`: `StrictVictory: false`로 조정해 4성 관아 점령(잔병 항복)과 적 전멸 모두 승리 처리되도록 보강 — `rule` 플레이어 `hard` 캘리브레이션 기준 `L=43` `5/5`, 4/5 달성 오프셋 **`-3`**(`Lv40`, `-4: 0/5`, `-3: 4/5`, `0: 5/5`) 확인
- 2026-12-06: `ver5/internal/gui/window_anim.go`, `ver5/internal/gui/transition.go`, `ver5/internal/gui/title_reel.go`, `ver5/internal/gui/transition_test.go`, `ver5/internal/gui/uidemo_transition.go`: 화면 전환(`watchScreen`) 시 이전 화면의 팝업 캐시(`g.windows`)를 `dropPopups()`로 즉시 정리하고, 팝업이 그려진 프레임이나 타이틀 배경 릴의 암전이 전체 화면 암전(`g.darkness`)으로 오인되지 않도록 수정 — 난이도 창·불러오기·결과 창 등 팝업이 열린 상태에서 페이드 아웃 후 새 화면 페이드 인 직전에 이전 팝업이 닫히는 애니메이션으로 다시 번쩍이던 현상 해결
- 2026-12-06: `ver5/internal/gui/uidemo_battleplay.go`, `result/20261206/33v-tanxi-battle/B33V_play.mp4`: 아군 턴 판별(`o.Army == ""`, `u.ActsIn`, `!u.Done`, `Kind: "end"`) 교정 후 `autoplay.RulePlayer`(Lv49·상위 병종·3막 장비·특성 학습) 기준 `B33V 단계 회전` 60fps(3600프레임) 전투 플레이 영상 재녹화 완료 — 실제 `rule` 플레이어 전투 양상 확인용
- 2026-12-06: `ver5/assets/scenes/ch02.json`, `ver5/assets/scenes/ch01.json`, `ver5/internal/gui/{player,scene_exit,scene,scene_exit_pace_test}.go`: (1) 2장 노식의 진영(`c02-e-luzhi`, `c02-l7`) 사신의 이동 끝 칸을 `[30, 10]` → `[30, 9]`로 고쳐 마지막 걸음이 `SW`로 꺾이며 망루·울타리로 나가던 문제를 동쪽 출구 길(`SE`)로 곧게 나가도록 수정, (2) 1장 방문 앞(`c01-e-notice`, `c01-n3`) 장비 등장 좌표를 주점 뒤 풀밭 `[4, 7]` → 주점 문 `[4, 10]`으로 옮겨 주점에서 나오도록 수정, (3) 건물 문(`Door: true`) 출입 시 투명화 거리를 `leaveCells`(1.5칸) 대신 `doorLeaveCells`(0.65칸)로 단축하고 문 `Enter` 페이드인도 같은 속도로 맞춰 실내로 들어가는 느낌 강화 및 `TestDoorExitFadesWithinOneCell` 추가 — `_uidemo-vm` 전·후 영상/프레임 검증 완료
- 2026-12-06: `ver5/assets/scenario/hero/maps/map33v.json`, `ver5/tools/mapgen/layouts/hero/map33v.txt`: 조인군이 막 여울을 건너온 남안에 있던 진채·목책(`14,8` 일대) 및 들판 울타리를 제거하고 목책·울타리를 번성 앞 북안(`21..26, 1..6`)으로 이동 — 방금 도하한 적군이 아군 영토 남안에 미리 울타리를 쳐 둔 부자연스러운 구도 교정
- 2026-12-06: `ver5/internal/gui/explore.go`, `ver5/internal/gui/uidemo_transition.go`: 탐험 출구(`w.fade`)로 같은 맵의 다른 구역(`layOutExplore`)이나 이벤트(`adoptScene`)로 진입할 때 `g.explore.fade`를 새 장면의 `s.fade`로 이어받도록 수정하고 `victory-transition` 데모 추가 — 암전 직후 페이드 인 없이 화면이 갑자기 확 밝아지던 현상 해소 및 전투 승리 후 화면 전환 검증
- 2026-12-06: `ver5/internal/scenemap/{order,plan_test}.go`: `Key.behind`에서 인물(`RankPerson`)은 1×1 박스 전체가 아니라 발 중심점(`sortBox`)으로 넓은 건물과 앞뒤를 판정하도록 수정 및 `TestOrder` 케이스 추가 — 주점 남서쪽 앞길(정수 칸 `v=10`, 소타일 경계 `cv=21.0`)을 걷는 장비의 상자가 주점 발자국(`v1=21.0`)과 0.5타일 겹쳐 건물 뒤에 그려지며 반투명 고스트가 되던 깊이 정렬 버그 해결
- 2026-12-06: `ver5/internal/ai/tactics.go` (`positionBonus`), `ver5/internal/ai/tactics_fire_test.go`(새): 정적 맵(`o.Map.Cell`) 대신 동적 타일 상태(`e.Cell`, `e.CellProps`)를 읽도록 변경해 물웅덩이(`w`)·돌무더기(`r`)의 실시간 지형 보정을 반영하고, 불씨(`e`)·화염(`F`) 타일(`RestHP < 0`, `Blaze > 0`)에 예상 화상 피해 및 화계 취약 페널티를 추가 (`go test ./internal/ai` 통과) — 적 AI 및 `RulePlayer`가 불타는 칸에 무턱대고 들어가는 문제 해결
- 2026-12-06: `ver5/internal/gui/transition.go`: 비강제 출진 준비 화면(`o.Dialogue.Kind == "battle" && !g.sortieForced(o)`)이 `screenKey()`에서 빈 문자열 대신 `"sortie:<stageID>"`를 반환하도록 수정 — 출진 준비 화면 진입 시 페이드 인이 생략되거나, 장수 선택 후 "출진 ›" 클릭 시 `g.lastFrame`이 갱신되지 않아 이전 이야기 화면·암전 프레임이 튀던 현상 해결
- 2026-12-06: `ver5/assets/scenes/{ch03,ch07,ch08,ch09,ch11,ch18,ch21,ch22,ch23,ch25v}.json`: 전수 점검으로 발견된 13개 장면의 `Exit` 마지막 축 꺾임(9개 장면 11건: `c03-e-in` 조조, `c07-start` 조조·유비, `c07-council` 조조, `c08-p5` 장비, `c18-flight` 간옹, `c21-runan` 공도, `c21-alarm` 장비, `c21-south` 유벽, `c22-mifang` 관우)과 맵 한가운데 `Enter` 등장(4건: `c09-start` 번궁, `c11-road` 태사자, `c23-dilu-talk` 이적, `c25v-camp` 장비) 일괄 수정 — `internal/scenes`, `TestSceneExitsWalkToFrontEdge`, `TestRoomSceneEntersAndExitsUseDoors` 통과 및 `c23-dilu-talk` 막힌 땅 걷기 오류도 함께 해소
- 2026-12-06: `ver5/assets/scenario/hero/stage33v.json`, `ver5/internal/gui/uidemo_battleplay.go`, `result/20261206/33v-tanxi-battle/B33V_play.mp4`: 조인군을 한수 중간 여울(`y=3..6`)로, 관우군을 여울 남서쪽 5칸(`y=11..13`)으로 재배치하고 적 `Shift`를 `-0.22/-0.16`으로 조정해 `_autoplay calibrate -player rule` 기준 **`+5`(Lv54, 5/5승, 평균 8.2턴; +4 3/5승)** 80% 승률 밸런스 확정, `battleplay`에 `stage:difficulty:level` 인자 지원을 추가해 `B33V:hard:54` 60fps(5400프레임) 영상 녹화 완료 — 여울 도하 직후 육지 접전 구도 및 80% 승률 기준 실제 전투 영상 확보
- 2026-12-06: `ver5/tools/gen_tile_flames.py`, `ver5/assets/graphics/effects/{flame_t,flame_t_small}.png`, `ver5/assets/graphics/index.json`, `ver5/internal/gui/field_state.go`, `assets_candidate/tools/gen_ground_marks.py`, `assets_candidate/tiles/{wet,rubble}_*.png`, `ver5/assets/graphics/map/extra.png`: (1) 바닥 불꽃을 도트 하이브리드 + 낮고 선명한 잔불 입자 스타일로 전면 개편하여 치명타 불씨(`flame_t_small`: `24×28` 48f @ 40ms, 타일당 3개 `k=1.18`)는 안 4 큰불 규격으로, 대형 불길(`flame_t`: `28×36` 48f @ 40ms, 타일당 5개 `k=1.38` + 느리고 옅은 연기 `life=3.6s, alpha=0.52`)은 그보다 한 단계 큰 불로 계층화하고, (2) 물웅덩이(`wet_0..4`)와 돌무더기(`rubble_0..4`)를 반해상도 2배 확대 대신 네이티브 `64×32`·`64×40` 도트(젖은 테두리·하늘 반사광·각진 다면 바위·1px 외곽선·접지 그림자)로 재제작해 `extra.png`에 패킹 — 과도하게 세고 빠르던 바닥 불꽃의 가독성·속도 개선 및 지형 상태 마크 도트 품질 향상
- 2026-12-06: `ver5/internal/gui/field_state.go`, `assets_candidate/tools/gen_ground_marks.py`, `assets_candidate/tiles/{wet,rubble}_*.png`, `ver5/assets/graphics/map/extra.png`, `ver5/assets/graphics/index.json`, `ver5/internal/gui/uidemo_marks.go`: (1) 큰불(`flame`)도 불씨(`ember`)와 동일하게 비불연(`!ashless`) 지형 위에 `charred_0..4` 바닥 그을음을 그리도록 추가, (2) 물웅덩이(`wet_0..4`)와 돌무더기(`rubble_0..4`)를 각각 5종의 뚜렷하게 다른 배치 패턴(대각선·쌍둥이·곡선·산개·비대칭)으로 재설계해 다수 타일 배치 시 반복감을 제거, (3) `uidemo_marks`를 6개 지형(`g·d·l·i·u·U`)×4상태(`e·F·w·r`) 3×2 패치 쇼케이스로 확장해 전 지형 캡처 검증 완료
- 2026-12-06: `ver5/internal/gui/{field_weather,uidemo_weather,field,editor}.go`: 전장 날씨 4종(`rain` 비, `wind` 강풍, `fog` 안개 5타일 아군 시야 개방+운무, `snow` 눈) 그래픽 오버레이와 `-ui weather -stage <rain|wind|fog|snow>` 데모 구현 및 60fps MP4 시안 촬영(`result/20261206/battle-weather-fx/`) — 규칙 구현 전 날씨 시각 연출 검수용
- 2026-12-06: `ver5/internal/gui/{field_state,field_weather,uidemo_weather}.go`: 날씨 연출 3종 보강 — (1) 강풍 시 불길 기울임(`Skew`)과 연기 이동 벡터를 풍향(`SE→NW`)에 맞춰 연동하고 바람결 선명도 상향, (2) 안개를 아군 기준 3칸 내 옅은 운무 / 3칸 밖 짙은 장막(`A=215`, 경계 선명한 `makeFogDisc`)으로 분리, (3) 눈 데모에 `snowGrass` 설원 초원 팔레트 적용 및 2×2 비교 MP4 재촬영 완료
- 2026-12-06: `ver5/internal/content/content.go`, `ver5/internal/core/{types,weather,weather_test,combat,rules,engine,battle_events}.go`, `ver5/internal/gui/{view,game,hud_corner,windows,sortie}.go`, `ver5/assets/scenario/hero/stage{02,09,16,21,24,26v,27r,32v,33v,34v}.json`: 전장 날씨 시스템(`rain`/`wind`/`fog`/`snow`) 규칙·UI·스테이지 반영 완료 — (1) 비(화계−30%·수계+30%·바닥불 2배속 소멸), 강풍(화계+30%·매 턴 50% `SE→NW` 불꽃 확산·원거리 명중−15%), 안개(아군 3칸 시야·대기 전 시야 미갱신·미확인 적 조우 시 직전 칸 정지+혼란), 눈(전 병종 이동력−1·수계+15%·설경 자동 적용), (2) 출진 준비 화면·전투 상단 HUD(`기상 · <날씨>`)·전투 목표 모달에 기상 및 효과 표시, (3) 10개 스테이지(`B02/B24/B27R` 강풍, `B16/B21/B26V/B33V` 비, `B09/B32V/B34V` 눈) 적용 및 첫 등장 3전투(`B02/B09/B16`) 개전 대사 1줄씩 보강, (4) `weather_test.go` 6개 단위 테스트 및 `internal/core`·`internal/gui` 검증 완료
- 2026-12-06: `ver5/assets/scenario/hero/stage34v.json`, `ver5/internal/ai/{eval,tactics,eval_test}.go`: (1) `B34V 양평관 방어`의 승리 조건을 `defeated:xiahouyuan`에서 적 전멸(`alldefeated:enemy`)로 변경하고 `xiahouyuan-fallen` 대사를 전투 지속에 맞게 보완, (2) `eval.go`·`tactics.go`에서 `Defeat` 방어 구역(`at:enemy:<area>`)을 `rule` AI도 상시 인식·스크리닝하도록 추가, 비-vital 전위 유닛이 아군과 함께 전선을 형성할 때의 과잉 위협 합산(`incoming`) 완화, `vital` 유닛이 안전한 칸 중 구석 도주 대신 아군 전선 뒤 안전지대를 유지하도록 개선 — `B34V` `rule` AI가 사방으로 분산 도주 후 하후연만 암살하던 비정상 플레이를 해소하고 기준 레벨(Lv51) 적 전멸 `5/5` 승(`-2` Lv49 5/5승, 평균 12.4턴) 달성 및 `TestPlayerDefendsDefeatArea` 추가 (`result/20261206/34v-rule-ai-play-fix/`)
- 2026-12-06: `ver5/assets/scenario/hero/stage16.json`: `B16 하비 전투`(`rain`)의 적 일반 부대 14명 `Shift`를 `-0.07` → `-0.32`, 보조 장수 5명(후성·송헌·위속·조성·허사) `Shift`를 `-0.07`로 조정(여포·장료·고순·진궁은 유지)해 `hard · rule` 80% 승률 오프셋을 `+14` → **`+8` (Lv32, 4/5승, 평균 9.4턴)**으로 교정 — 1막 최종전다운 초고난도(`+8`) 유지 및 비 날씨 반영 밸런스 안정화
- 2026-12-06: `ver5/internal/gui/{field_grass,field,assets,editor}.go`, `ver5/internal/gui/field_snowprints.go`(새): (1) 설경(`Snow > 0`) 팔레트 셰이더(`grassShaderSrc`)를 초원뿐 아니라 `Props`의 자연 지형 소품(`bt_knoll_*` 구릉, `mtn_*`/`mtd_*` 산·절벽, `forest_*` 숲, `wall_grass_*`)과 `Scenery.pines`·`Scenery.anim`(흔들리는 소나무)까지 확장하고, 눈 날씨 시 따뜻한 바위·황무지 흙 위에도 서리/설산 톤을 적용, (2) 눈 날씨에서 병력이 눈 쌓인 지형(초원·숲·구릉·황무지·도로)을 이동할 때 보병 발자국/기병 말발굽 눈길 흔적이 실시간으로 남고 눈이 내리며 서서히 옅어지는 `snowPrints` 연출 추가 및 `B34V` 캡처·영상 검증 완료 (`result/20261206/snow-palette-footprints/`)
- 2026-12-06: `ver5/assets/data/{traits,equipment}.json`, `ver5/assets/scenario/hero/{maps/map34v,stage34v,story34v}.json`: `B34V 양평관 방어` 전면 개편 — (1) `adaptable` 특성명을 `교변` → `책략방어`로 변경하고, 보물 2종 `이광의 활`(`liguang_bow`, 십자사격 `cross_shot_art`)과 `백은갑옷`(`silver_armor`, 책략방어 `adaptable`) 추가, (2) `map34v.json` 우상단(`x=24..26, y=0..6`)에 흥세산 좁은 산길(퇴각 구역 `Area 20`) 개설, (3) 원군 순서를 2턴 상용(제갈량·조운·위연) → 4턴 진창 산관(장비·방통)으로 변경하고 사마 곽회(`guohuai`) 합류, 4턴 장비 등장 시 하후연이 장합·하후상·곽회 및 일반 위군에게 흥세산 길 퇴각(`run`, `GoalArea: 20`)을 명하고 하후연과 친위 궁기병 3기가 후위 결사 항전(`assault`)하는 전개 구현, (4) 부목표 2종(황충 vs 하후연 일기토 → 이광의 활, 퇴각 전 장합 격파 → 백은갑옷) 반영 및 `_autoplay calibrate` (`L=51 5/5`, `-4` Lv47 4/5)·`jargon.tsv` 0건·60fps 클리어 영상 검증 (`result/20261206/34v-retreat-overhaul/`)
- 2026-12-07: `ver5/assets/scenes/{ch15,ch19}.json`: (1) `ch15.json` `c15-c11` 유비군 병사 44명의 퇴장 스텝에 서쪽 후방(`Move: [-10, v]`)을 추가해 원술군 쪽으로 돌진하던 퇴장 버그 수정, (2) `ch19.json` `c19-yj13` 문추 격파 씬에서 Cast 키를 `낙마#문추`→`문추#낙마`(`Sprite: guards`, 문추 금빛 갑주 팔레트 상속) + `Dead: true`(grayscale 사망)로 교체, 문추 도주 목적지 `[6, 14]` 연장 및 `Drop` `After: 1.18` 동기화로 빈 말 `NE` 방향 유지 및 관우 베기 선행 낙마·시신 90도 회전 버그 수정 (`go test ./internal/scenes` 통과; `stage32r.json`의 `b32r-zhangfei-zhangren` `"clash"` 로드 오류 해소 후 MP4 재녹화 예정, `result/20261207/fix-yanjin-wenchou-fall/`)
- 2026-12-07: `ver5/assets/scenes/ch25.json` (`c25-flood` / `c25-e05`): 초반 백하 좌상단 정찰 이동 시 `조홍·조인군#1~#10` 11명 중 5명이 `[8,30]`·`[8,32]`·`[8,35]`에 2~3중으로 겹쳐 멈추던 좌표를 11개 고유 진형 좌표(`u=6..10, v=29..36`, 기병 선봉·조홍 중앙·보병 2열)로 분리 — 정찰병·기병 겹침 버그 수정
- 2026-12-07: `ver5/assets/scenes/ch26.json` (`c26-start`): 장판파 직전 양양성문 앞 씬의 유비 스프라이트를 `liubei_mounted_sword` → `liubei`(보병 전투 조형)로 변경 — 백성·보병 대열 앞에서의 시각적 어색함 해소
- 2026-12-07: `ver5/internal/gui/{field,scene}.go`: (1) `field.go`의 사망 회색조(`u.grey`) 덮어쓰기 패스에 `u.toppled()` 회전 변환이 누락되어 바닥에 눕혀진 시체 위에 회색 탈진 병사가 이중(귀신처럼) 겹쳐 보이던 렌더링 버그 수정, (2) `scene.go` `castActor`에서 `Pose: "lie"`인데 `lie` 모션이 없는 전투 병사 스프라이트(`c26-village` 등)를 쓰러진 회색조 시신 상태로 자동 배치하도록 수정
- 2026-12-07: `.agents/skills/scenario-plan/SKILL.md`, `ver5/assets/data/characters_story.json`, `tools/illustrations/portraits/{fullbody/yanyan.png,yanyan.png}`, `ver5/assets/graphics/portraits/yanyan.png`, `ver5/tools/mapgen/layouts/hero/map32r.txt`, `ver5/assets/scenario/hero/maps/map32r.json`, `ver5/tools/scene_maps/shu_luocheng_hall.py`, `ver5/assets/graphics/maps/S_luocheng_hall.json`, `ver5/assets/graphics/index.json`, `ver5/assets/scenario/hero/{story31r,story32r,explore32r_camp,stage32r,scenario,chronicle}.json`, `ver5/assets/scenes/ch32r.json`: 연의모드 3막 `32r 낙성 재공략 · 금안교(B32R)` 전체 구현 — 신규 아군 장수 엄안(`yanyan`, 연노병 Tier 2, 수묵 전신→256×256 초상), 서안 5칸 확장·서문 개방·금안교 통행 유지 `map32r.json(38×28)`, 신규 파촉 관아 씬 맵 `S_luocheng_hall.json`, 전투 전 장비·엄안·제갈량·조운 합류 및 총 10명 편성(필수 4명 유비·장비·조운·제갈량 + 자유 6명, 제갈량·조운 8턴 서안 `Reserve` 매복), 장비 vs 장임 5합 무승부 일기토 및 금안교 포획 보조목표(오의·오란·뇌동 합류) 구현, `rule` AI `hard` 캘리브레이션 **`+3`(Lv51, 5/5승, 평균 17.4턴, 목표 중)** 달성 및 60fps 클리어 영상·리포트 작성 (`result/20261207/32r-luocheng-retake-impl/`)
- 2026-12-07: `ver5/assets/data/characters_story.json`: 엄안(`yanyan`) `Traits`/`Learn`에서 `sure_shot`(백발백중)·`grit`(근성)을 제거해 `["ambush_crit", "mountain_footing"]`(난전·산악지형보조) 2개로 간결화 — 사용자 요청 반영
- 2026-12-07: `ver5/assets/scenario/hero/story32r.json`: 금안교 포획 보조목표 달성 시 오란·뇌동 합류를 제거하고 **오의(`wuyi`)만 합류**하도록 수정 — 사용자 요청 반영
- 2026-12-07: `ver5/tools/mapgen/layouts/hero/map01.txt`, `ver5/assets/scenario/hero/maps/map01.json`: 1장 첫 전투 `B01 탁군 전투` 전투맵 전면 미관 개편(16×13 → 18×17, 기존 `stage01.json` 좌표 100% 유지) — 허공에 ㄷ자로 끊겨 있던 성벽과 텅 빈 성내 돌바닥을 닫힌 탁현 성곽(`x=2..12, y=10..15`, 현아 `io-`·민가 `iv-` 4채·성내 십자로 `l--`·단일 북문 `ip-`·남문 `m--`)으로 완성하고, 완만히 굽어지는 가도·성문 앞 광장·성 밖 객잔/민가(`gv-`)·2칸 연결 목책(`gz-`)·서쪽 태항산 기슭 산줄기(`n--`)·구릉(`u--`)·숲 군락(`gt-`)·동쪽 탁수 지류 개울(`w--`·여울 `s--`·나무다리 `wb-`) 및 외곽 자연 프레이밍·소품 `Props` 5종(`command_flag_yellow`, `banner_yellow`, `campfire`, `grain_cart`, `grain_sack`) 배치 (`internal/content`, `internal/scenes`, `internal/mapedit`, `internal/ai`, `_facecheck B01`, `_autoplay calibrate B01` Lv1 5/5승·평균 3.6턴 통과, 전후 JPG 캡처: `result/20261207/ch01-battle1-map-improvement/`)
- 2026-12-08: `ver5/tools/mapgen/layouts/hero/map01.txt`, `ver5/assets/scenario/hero/maps/map01.json`: `B01` 동쪽 나무다리 `(14,7)` 양측 끊긴 길(`(9,7)`, `(17,7)`)을 평지(`l--`)로 이어 중앙 가도에서 동쪽 맵 끝까지 자연스럽게 연결 및 JPG 재캡처 (`result/20261207/ch01-battle1-map-improvement/B01_after.jpg`)
- 2026-12-08: `ver5/assets/data/{characters_story,traits,equipment}.json`, `ver5/assets/scenario/hero/stage32r.json`: (1) 황충(`huangzhong`) 고유 특성 `sure_shot`(백발백중) → `range_power`(원거리 위력)으로 교체해 철태궁(`sure_shot`)과 중복 해소, (2) 피격 시 2턴 봉책 부여 특성 `hit_seal`(`봉책사격`, `hit_status:seal: 2`) 추가 및 `liguang_bow`(`이광의 활`) 특성을 `hit_seal`로 설정, (3) `B32R` 승리 보상에 `liguang_bow` 1개 추가 — 사용자 요청 반영
- 2026-12-08: `ver5/assets/data/{game,terrain}.json`, `ver5/internal/cli/ascii.go`, `ver5/internal/content/terrain_test.go`, `ver5/tools/mapgen/layouts/hero/map01.txt`, `ver5/assets/scenario/hero/maps/map01.json`: 투명 이동 불가 구조물 `x`(**장애물**, 전 병종 `Cost: 0`) 추가 및 `B01`의 소품(`banner_yellow`, `command_flag_yellow`, `campfire`, `grain_cart`)을 소수점 좌표에서 정수 칸 중심 `(6,0)`·`(9,0)`·`(9,1)`·`(4,8)`으로 정렬해 `dx-`(장애물)·`gz-`(울타리) 칸과 1:1 일치시킴 — 소품 타일 어긋남 및 유닛 겹침 방지 (`result/20261207/ch01-battle1-map-improvement/B01_after.jpg`)
- 2026-12-08: `ver5/assets/data/{shops,characters_story}.json`, `tools/illustrations/portraits/{fullbody/,}{machao,madai,liuba}.png`, `ver5/assets/graphics/portraits/{machao,madai,liuba}.png`, `ver5/assets/scenario/hero/{story32r,story33r,explore33r_jiameng,stage33r,scenario,chronicle}.json`, `ver5/assets/scenes/ch33r.json`: 연의모드 3막 `33r 가맹관 전투 · 횃불 아래(B33R)` 전체 구현 — (1) `shops.json` `jiangxia`에 회복 소모품 5종 추가(`insu_mid`·`insu_high` 동시 판매 유지), (2) 마초 무력 `97`·`reprisal`(보복) 추가 및 마초·마대·유파 수묵 초상화 3종 제작, (3) `map30v.json` 야간전(`Night: true`)·소수 정예 `Max: 6`(유비·장비 필수)·적 전멸·장비 vs 마초 20비트 장편 무승부 일기토 1회·보물/상급 인수 없음·성도 항복(마초·마대·이엄 합류 및 유파 첫 등장) 구현, `rule` AI `hard` 캘리브레이션 **`-1`(Lv48, 4/5승, 평균 8.0턴, 목표 하)** 달성 및 60fps 클리어 영상·리포트 작성 (`result/20261208/33r-jiameng-impl/`)
- 2026-12-08: `tools/illustrations/portraits/{fullbody/,}{machao,madai,liuba}.png`, `ver5/assets/graphics/portraits/{machao,madai,liuba}.png`: 유비 화풍 참조 이미지(`4-ink-wash.png`)로 인해 유비 얼굴이 복제되었던 마초·마대·유파 초상 3종을 유비 참조 없이 각각 독립된 골격·연령·수염(마초 27세 무수염 맹장 / 마대 36세 사각 턱·짧은 수염·철투구 백전 기병 / 유파 42세 창백·무수염·오만한 귀족 문관)으로 전면 재생성·교체 — 사용자 지적 반영
- 2026-12-08: `tools/illustrations/portraits/{fullbody/,}madai.png`, `ver5/assets/graphics/portraits/madai.png`: 마대 초상을 새 마초 초상 참조 기반의 어린 사촌동생(22~23세·무수염·가족 닮은 눈매·단출한 철투구와 수수한 실전 철갑)으로 재작업·교체 — 사용자 요청 반영
- 2026-12-08: `tools/illustrations/portraits/{fullbody/,}madai.png`, `ver5/assets/graphics/portraits/madai.png`: 마대 초상의 어린 사촌동생 얼굴과 자세는 유지하고 복식을 마초와 통일감 있는 서량 마씨 계열(은회색 찰갑·진홍 테두리·단정한 흰색 짧은 망토·은철 투구와 짧은 흰 깃털)로 격상·교체 — 사용자 요청 반영
- 2026-12-08: `ver5/tools/towngen/town_lines.py`, `assets_candidate/tiles/{bashu,huabei,huainan,jiangnan,zhongyuan}_{tgate,egate}_{u,v}.png`, `ver5/assets/graphics/map/extra.png`, `ver5/assets/graphics/index.json`: 대문 소유 경계(`own`)가 `[0, 2)`로 되어 `tgate` 상인방 앞면(`a = 2.0`)이 투명하게 잘려 박공 아래 구멍이 생기던 버그를 `own_tile`과 같은 `(0, 2] × (0, 1]`로 수정하고 5개 지역 대문 20종 재생성 및 `extra.png` 아틀라스 재빌드 — 1장 탁군(`S_zhuo`) 기와집 입구 구멍 해소 및 전/후 비교(`result/20261208/zhuojun-gate-hole-fix/`)
- 2026-12-08: `ver5/assets/data/characters.json`, `ver5/assets/scenario/hero/{story05,explore05_town,stage05,stage06,stage07,stage08}.json`, `ver5/assets/scenes/ch05.json`: (1) `chendao`(진도, `guards` 계열·통76/무72/지65/정72/매74/운72·`physical_ward`/`discipline`/`bodyguard`·초상화 `chendao.png`, 백이병 언급 제외) 추가, (2) 팽성 전투(`B04`) 직후 `c05-reunion`에 A안 합류 대본(`c05-cd1`~`c05-cd-join`, 수레 부목표 성패 무관 합류)과 씬 연출(`진도`·`간옹` 배치 및 이동/방향 비트) 반영, (3) `explore05_town.json`에 `chendao` `Whereabouts` 기록 및 `B05`~`B08` 최대 출진 인원 `Max: 5` 확장 — 초반 전열 보강 및 `scenes` 테스트·`_uidemo-vm` 씬 캡처 검증 (`result/20261208/chendao-ch05-join/`)
- 2026-12-08: `ver5/internal/core/{engine,api,rules}.go`, `ver5/internal/core/clone_state_test.go`(새), `ver5/internal/ai/ai.go`: 프로파일 기반 `autoplay` 경량 최적화 4건 적용 — (1) `fromState`의 `ecs.NewWorld()` 기본 용량(1024)을 `ecs.NewWorld(64)`로 축소 및 `charIDs`/`unitIDs` 사전 용량 지정, (2) `terrain()`에서 이동비용 전용 `moveCost()` 분리(`reach`/`StepCost`의 불필요한 `fx()` 6회 제거), (3) `Snapshot()`/`Restore()`의 JSON 기반 `copyOf()`를 직접 깊은 복사 `cloneState()`로 교체 및 동등성 테스트 추가, (4) `reach()`와 `ai.walkingFromWith()`의 맵 기반 BFS/점유 스캔을 평탄 슬라이스로 교체 — `growth` `B01~B10` 1시드 기준 **13s → 5s (2.6× 가속)**, 힙 할당 **8.13 GB → 4.04 GB (−50%)**, 시드 결정성 100% 일치 (`result/20261208/autoplay-perf-opt/`)
- 2026-12-08: `ver5/internal/core/{api,engine}.go`, `ver5/internal/ai/{ai,route,eval,rush,subgoals}.go`: `autoplay` 2차 프로파일 경량 최적화 — (1) `Preview(item)`의 `fromState`/`Snapshot` 왕복을 `useItem`과 동일한 직접 계산으로 교체(`ecs.newStorage` −46%), (2) `Engine.current()`·`Observe()` 슬라이스 사전 할당(`current` −70%, `Observe` −60%), (3) `internal/ai` 내부 `walkingFromWith`/`walkingFrom` 반환 타입을 `map[Point]int`에서 평탄 `*walkGrid`로 교체(`walkingFromWith` −66%) — 3시드 `B01~B10` 기준 힙 할당 **11.77 GB → 7.02 GB (−40%, 1차 전 대비 누적 −71%)**, 총 CPU 샘플 **22.97s → 17.98s (−22%)**, 3시드 병렬 **8s → 7s**, 결정성 100% 일치 (`result/20261208/autoplay-perf-opt/`)
- 2026-12-08: `ver5/assets/scenes/ch{03,13,15,18,19,21,23,24}.json`, `ver5/assets/graphics/maps/S_xiaopei.json`, `ver5/assets/scenario/hero/explore*.json`(23개 파일): (1) 실내 장면 12개(`c03-e-in` 조조 저택 퇴장 등)의 `Enter`/`Exit` 좌표·방향을 해당 챕터 탐험 구역의 실제 문 위치·방향에 맞추고 `explore33v_camp`/`explore35v_xiangyang` `tavern` 출구 `Face` 오기(`SW`→`SE`) 수정, (2) `S_xiaopei.json` `창고 병사` 뒤에 `grain_cart`·`grain_sack` 3개 배치, (3) 낙양 궁성 관병·탁군 관병·서주 게시판 겹침·양양 채씨/성문 병사·강릉 성문 근위병·허도 승상부/궁문/저택 병사·업성 장교·실내 저택 문지기 등 병사 NPC 46건의 위치·방향을 실제 지형과 대사에 맞게 일괄 정비 (`TestExplore*`, `TestSceneExits*`, `internal/scenemap`, `internal/content` 통과, `result/20261208/scene-exit-and-soldier-fix/`)
- 2026-12-08: `ver5/internal/autoplay/run.go`: `Options.Start *core.State` 필드 추가 및 `core.Restore` 분기 재개 지원 — 동일 접두사 스테이지를 스킵하는 스냅샷 분기 탐색(`B08` 재개 vs `B01` 풀런 100% 일치 확인, `B01~B16` 144런 기준 41.7% 스테이지 스킵) 구현 (`result/20261208/habei-b16-trait-branch/`)
- 2026-12-08: `ver5/assets/scenes/ch05.json`: 5장 팽성 전투 후 장면 `c05-reunion`에서 `진도` 초기 위치(`[5, 6]`)와 `c05-a1` `공손찬` 도착 위치(`[5, 6]`)가 겹치던 버그를 `진도` 초기 위치 `[3, 4]`(`SE`)로 이동해 해소 (`result/20261208/ch05-pengcheng-overlap-fix/c05-a1_after.png`)
- 2026-12-08: `ver5/assets/scenario/hero/stage04.json`, `ver5/assets/data/characters.json`: 팽성 전투(`B04`)에서 고순(`(16,10)`) 옆 도겸군 보병(`troop_footman`, `(17,10)`)을 진도(`chendao`)로 교체하고, 진도의 `Look.Palette`에 회색조(`themeA/B/C`) 테마색을 지정해 타 병사와 구별되도록 설정 (`internal/content`, `_facecheck B04` 통과, `result/20261208/ch04-pengcheng-chendao-color/`)
- 2026-12-08: `ver5/assets/data/traits.json`: `deputy_appoint`(부관임명) 습득 비용을 `700` → `500`으로 인하 — 중반 전직 직후 부관 운용 진입 장벽 완화 및 연의 끝(`B33R`)까지 부관 조합 검증
- 2026-12-08: `ver5/internal/autoplay/explore.go`: 상점 인수 구매(`ItemPromote`) 및 인수 예산 유보(`sealReserve`) 대상을 상위 8명(`party`)에서 전체 아군(`all`)으로 확장 — 레벨 8위 밖 주력·보조 장수들도 자금이 있으면 인수를 구매해 레벨 높은 순으로 빠르게 전직하도록 개선
- 2026-12-08: `tools/spritetool/assets/ver5-weather/{README.md,build.py}`, `ver5/assets/graphics/effects/weather.{png,json}`, `ver5/internal/gui/{assets.go,field_weather.go,uidemo_weather.go}`: 전투 4종 날씨(`rain`, `wind`, `fog`, `snow`)를 런타임 벡터 생성에서 미리 만든 도트 아틀라스(`FilterPixelated`) 기반으로 교체하고, 카메라 중심 약한 원근 3D 좌표계 `(wx, wy, h)`(`p = 1 + k·h`)로 스크롤 연동(지면 파문·저층 안개 1:1 고정, 공중 입자 고도별 시차) 및 3단계 스타일 프리셋(`SetWeatherStyle(1..3)`, 기본값: 비 v2 / 강풍·안개·눈 v3 확정) 적용 — 4종×3버전 스크롤 MP4·JPG 비교 산출 (`result/20261208/weather-3d-dot-sprites/`)
- 2026-12-08: `ver5/internal/gui/{windows,game,text_entry}.go`, `ver5/internal/gui/{difficulty_window_test,text_entry_test,uidemo_difficulty}.go`: 난이도 선택 창 랜덤 모드·시드 UI 개편 — (1) 글리프가 깨지던 `☐/☑` 체크박스를 `toggleBtn` 토글 버튼(`특성 랜덤 모드`, `적 장수도 랜덤`)으로 교체, (2) 랜덤 모드 ON/OFF 시 창 크기(`w=640, h=84+len*96+136`)가 변하지 않도록 고정하고 비활성 시에도 동일 레이아웃 유지, (3) `g.btn`이 덮어쓰던 시드 입력창을 전용 편집 필드(`addButton`+음각 배경+금색 활성 테두리+클리핑/가로 스크롤+`지우기` 버튼+`Cmd/Ctrl+A`·`Cmd+Backspace`+팝업 기준 `caretRect` 보정)로 수정하고 바깥 클릭/창 닫기 시 편집 커밋 처리 (`result/20261208/difficulty-random-ui/`)
- 2026-12-08: `ver5/assets/data/random_seeds.json`(새), `ver5/internal/content/{content,randomize,randomize_test}.go`, `ver5/internal/gui/{seed_picker,windows,game,difficulty_window_test,uidemo_difficulty}.go`: 난이도 창 시드 자유 텍스트 입력을 제거하고 3슬롯(`위치`·`형용사`·`장수`) 선택형 피커로 전면 교체 — (1) `randomize.go` 하드코딩 단어 사전을 `assets/data/random_seeds.json`(`Places` 128·`Adjectives` 64·`Officers` 128, 계층·좌표·분류·진영·문무 메타 포함)으로 분리해 엔진 순수성(`TestEngineSourceNamesNoGameContent`) 시드 이름 위반 제거, (2) 천하도(`inkmap/map.png`) 레이어/권역 줌인 선택 창(`seed_place`), 4분류 4×4 형용사 선택 창(`seed_adj`), 진영·문무·초상화 장수 선택 창(`seed_officer`) 구현 및 `gui`/`content`/`core` 테스트·4종 해상도 시트 검증 (`result/20261208/difficulty-random-ui/`)
- 2026-12-08: `ver5/internal/gui/{windows,seed_picker,difficulty_window_test,uidemo_difficulty}.go`: 사용자 피드백 반영 — (1) `적 장수도 랜덤` 토글 및 적용을 디버그 전용(`g.Debug`)으로 제한해 일반 난이도 창에서 숨김, (2) `seed_officer` 장수 선택 창을 초상화·부제 없이 이름 전용 버튼으로 단순화하고 `golang.org/x/text/collate` 기반 로캘 표시 이름 오름차순 정렬(추후 다국어 확장 대응) 적용 (`result/20261208/difficulty-random-ui/`)
- 2026-12-08: `ver5/assets/scenario/hero/{story37v,explore37v_jiangling,stage37v}.json`, `ver5/assets/scenes/ch37v.json`: 가상 `37v 육구 안개전`의 3전선 진용·스토리 정합성 정비 — (1) 강릉 구원 급보 직후 남정 관청 씬(`c37v-hanzhong`)을 추가해 장비·법정·오의·이엄·맹달·장임의 한중 잔류(장안 견제)를 명시, (2) 강릉 관청 씬(`c37v-council`)에서 관우·미방 치하 및 관우·서서·관평·미방·주창의 형주 수비 인계 반영, (3) `B37V` 5턴 남쪽 보루 별동대를 장비→위연(+방통)으로 교체하고 `Excluded`·`Whereabouts` 정비 및 육손 복병대 `Shift: -0.03` 재캘리브레이션(`+9`, Lv64, 4/5, 상 등급 유지) (`result/20261208/37v-roster-story-fix/`)

## 2026-12-09 (가상 38v 양양 대공방 구현 및 37v 복선 보강)
- `ver5/assets/scenario/hero/story37v.json`, `ver5/assets/scenes/ch37v.json`, `ver5/assets/scenario/hero/explore37v_jiangling.json`: 서서의 한중·양양 위협 경고와 제갈량의 양양 집중 예측·상용 원군(이엄·맹달·오의) 대기 복선 추가 — 37v에서 38v 양양 대공방으로 자연스럽게 연결
- `ver5/tools/mapgen/layouts/hero/map38v.txt`, `ver5/assets/scenario/hero/maps/map38v.json`: `36×28` 양양 대공방 전장 맵 신규 생성 — ㄱ자 한수·서쪽 여울 단독 도하·만산/현산 고개·서/남 강변 진채·중앙 양양성(3×3 내곽 4성문) 구현
- `ver5/assets/scenario/hero/story38v.json`, `ver5/assets/scenario/hero/explore38v_xiangyang.json`, `ver5/assets/scenes/ch38v.json`, `ver5/assets/scenario/hero/scenario.json`: 38v 시나리오(말릉 본영·번성 위군 본영·양양 작전회의·오의 합류·양양성 탐험·승전 보고) 작성 및 `3막-가상` 등록 — 3전선 구도 및 39v 말릉 연계
- `ver5/assets/scenario/hero/stage38v.json`: `B38V` 양양 대공방 전투 스테이지 구현 및 난이도 **상 (`+9`, Lv66, 4/5승, 8.2턴)** 캘리브레이션 — 4방향 위군 공세·진채 함락 증원·인접 일기토 2종·비법서 보상 구성
- `ver5/internal/autoplay/calibrate.go`: `TraceStage`에 `post-prepare learn` 루프 추가 — 신규 합류 장수 승급 시 `LearningPending` 오류 방지
- `ver5/tools/mapgen/layouts/hero/map38v.txt`, `ver5/assets/scenario/hero/maps/map38v.json`, `ver5/assets/scenario/hero/story38v.json`, `ver5/assets/scenario/hero/explore38v_xiangyang.json`: 한수·만산/현산 지형을 자연 곡선으로 개정하고 산기슭 강변 2칸 평지길(양양-서쪽진채-상용, 양양-남쪽진채-남쪽)만 남기며 대사 지형명 일치 — 직선 강·산 및 도하 도로 어색함 해소
- `ver5/assets/scenario/hero/stage38v.json`: 위군 4방향 AI를 `Policy: march` + `GoalArea`(진채 점령 후 증원·양양 본진 전환)로 변경, 양양 4성문+본진 수비병 배치, 일기토 2종을 무승부(`draw`) 및 무력 차 합수(22합/25합)로 보강, 난이도 **상 (`+7`, Lv64, 4/5승, 13.6턴)** 재캘리브레이션 — 진채 점령 압박 강화 및 일기토 공식 테스트 충족
- `ver5/assets/scenario/hero/stage38v.json`: 아군 출전을 필수 4인(`관우·서서·미방·이엄`) 포함 9인(`Max: 9`)으로 조정하고 위군 대군을 초기 25부대(최대 33부대)로 복원, 난이도 **상 (`+7`, Lv64, 4/5승, 13.4턴)** 재캘리브레이션 및 클리어 MP4 44.8 MiB(`894 kbps`, 30fps) 압축 — 압도적 대군 수성 구도 확보 및 영상 용량 경량화
- `ver5/internal/ai/eval.go`, `ver5/internal/ai/tactics.go`: `rule` AI `defendCells`에 미발동 적 증원 이벤트(`at:enemy:<Area>`) 구역을 포함하고 6칸 이내 적 접근 시 거점 사수 가중치 강화 — 진채 포기 후 증원 유발로 인한 난이도 과장 해소
- `ver5/assets/scenario/hero/stage38v.json`: 양양성 동맹 AI 수비병 전면 제거(순수 아군 9인 vs 위군 25~33부대), 개선된 AI 기준 난이도 **상 (`+8`, Lv65, 4/5승, 평균 7.0턴)** 재캘리브레이션 및 7턴 승리 영상(~45 MiB, 30fps) 갱신 — 순수 9인 수성 구도 확립
- `ver5/assets/scenario/hero/stage38v.json`, `ver5/assets/scenario/hero/story38v.json`: 전투명을 `형주공방전`으로, 승리 조건을 `적 전멸`(`alldefeated:enemy`, `TurnLimit: 25`), 보조목표를 `서쪽·남쪽 두 강변 진채 모두 사수`로 변경하고 난이도 **상 (`+8`, Lv65, 5/5승, 평균 12.0턴)** 재캘리브레이션 — 사용자 확정안 반영
- `ver5/assets/scenario/hero/stage38v.json`: 서황을 `Policy: march, GoalArea: 10`으로 복원(`Shift: -0.33/-0.27`, 캘리브레이션 `+11`, Lv68, 4/5승, 평균 9.8턴) — 서황 전차 밀치기로 양양 본진을 위협하는 전술 기믹 유지

## 2026-12-10
- `ver5/internal/content/randomize.go`, `ver5/internal/content/randomize_test.go`: `computeOfficerCaps`가 직전 상위 병종(`cl.Promotes`)의 `Pool`만 1단계 확인해 2단계 승급 병종(`royal_guard` 조운 등)에서 0단계 병종(`light_cavalry`) 풀의 `초원지형보조`(`grass_footing`) 등이 랜덤 고유특성 후보로 등장하던 버그를 `cl.AllPool()` 및 `cl.Plan` 전체를 제외하도록 수정하고 회귀 테스트 추가 — 랜덤 특성 시 병종 특성 중복 출현 방지 (`result/20261210/zhaoyun-random-trait-plain-assist/`)
- `ver5/assets/data/characters_story.json`, `ver5/assets/graphics/portraits/{guanqiuyi,guanqiuyi_late,zhoutai,lingtong,zhuran,zhuhuan,quanzong,zhugejin,zhangzhao,lufan,guyong,yufan}.png`, `tools/illustrations/portraits/`: 관구의(청년/노년) 및 39v 말릉 공방전용 오나라 신규 장수 10명(주태·능통·주연·주환·전종·제갈근·장소·여범·고옹·우번) 수묵화 초상화·능력치·고유특성(제갈근/장소 4개, 나머지 3개) 및 손권·고순 팔레트 추가 — 단양~팽성~말릉 서사 연결 및 오나라 총동원 장수 풀 확충 (`result/20261210/39v-moling-impl/`)
- `ver5/assets/scenario/hero/{stage03,story04,stage04,story05}.json`, `ver5/assets/scenes/{ch04,ch05}.json`: 3장 단양전투~팽성전투·후일담에 관구의(`관구의 님`)를 합류시키고 팽성 간옹·수레(`grain_cart_v`)·급보 화면 밖 등장 및 한자 제거 정비 — 말릉 공방전 재회 복선 구축 (`result/20261209/guanqiuyi-danyang-pengcheng/`)
- `ver5/docs/story/{_design_39v_moling.md,README.md}`, `ver5/tools/mapgen/layouts/hero/map39v.txt`, `ver5/assets/scenario/hero/maps/map39v.json`, `ver5/assets/graphics/maps/S_moling_camp.json`, `ver5/assets/graphics/index.json`, `ver5/assets/scenario/hero/{stage39v,story39v,explore39v_jiangling,scenario}.json`, `ver5/assets/scenes/ch39v.json`, `ver5/internal/content/officer_palette_test.go`, `ver5/internal/autoplay/b39v_fog_test.go`: 가상 39v 말릉 공방전(`B39V`)을 `40×32` 다층 유비 본영(20기) + 2턴 고순·관구의·단양병(8기) + 5턴 황충·방통·위연 복귀군(10기) vs 손권군 3면 총동원(40기, 장수 16명) 규모로 구현하고, 1턴 시작 안개 은폐(적 0기)→1턴 적 이동 삼면 동시 노출 회귀 테스트(`TestB39VFogConcealsEnemiesAtTurn1`) 및 난이도 **중 (`+3`, Lv61, 4/5승, 평균 19.0턴)** 캘리브레이션·클리어 영상 검수 완료 (`result/20261210/39v-moling-impl/`)
- `ver5/tools/mapgen/layouts/hero/map39v.txt`, `ver5/assets/scenario/hero/maps/map39v.json`, `ver5/assets/scenario/hero/stage39v.json`: `B39V` 전장을 자연 지형(초원·평지·황무지·구릉·황무지 구릉·산·숲)과 이중 사각형 목책 군영(`x=13..27, y=9..23` 외곽 + `x=17..23, y=13..19` 내곽)으로 개편, 연속 주둔지(`dk-`) 타일을 전면 제거(4입구 단독 `dk-` + 중앙 단독 `dk-`), 각 입구에 동맹 보병·울타리 뒤에 동맹 궁병 배치, 일기토 2종을 무력 차 공식(`합 = max(5, 30 − |무력 차|)`)에 맞춰 `조운 vs 감녕` 27합·`고순 vs 반장` 18합으로 교정 — 맵 자연성·군영 구조 개선 및 `TestDuelRoundsFollowTheMightGap`·`TestB39VFogConcealsEnemiesAtTurn1` 충족 (`result/20261210/39v-moling-impl/`)
- `ver5/assets/data/characters_story.json`, `ver5/tools/doteditor/heroes/luxun_candidates/`: `B39V` 오나라 장수 12명(`sunquan`, `zhoutai`, `quanzong`, `lingtong`, `zhuhuan`, `handang`, `zhuran`, `zhugejin`, `zhangzhao`, `guyong`, `lufan`, `yufan`)의 병종별 유효 태그 팔레트를 고대비 개성 색으로 정비(`TestOfficerPaletteDistinction` 통과)하고, 육손(`luxun`) 좌하(SW) 신규 전투조형 디자인 후보 4종(A~D) 도트 시안 작성 — 전장 장수 시인성 확보 및 육손 리디자인 후보 선정 대기 (`result/20261210/39v-moling-impl/`)
- `ver5/internal/gui/{field,field_native,field_shadow}.go`, `ver5/internal/gui/assets.go`: 전투맵(native map)에서 성벽(`wall_clean_*`), 성문(`gatehouse_*`), 울타리(`fence_*`), 배치 소품(`eachProp(false, ...)`), 비장식 숲 폴백 등의 그림자를 `f.shadows`에 `maxBlend`로 투사하도록 보완하고, 성벽·성문·울타리에는 아이소메트릭 바닥 투영 마스크(`isoBoxShadow`/`fenceShadow`)를 적용 (성 타일·민가·진지는 사용자 요청으로 그림자 미적용) (`result/20261210/battle-map-prop-shadows/`)
- `ver5/assets/data/characters_story.json`, `ver5/assets/scenario/hero/stage39v.json`: 반장(`panzhang`) 무력을 `74` → `88`로 상향하고, 무력 차 공식(`|86-88|=2 → 28합`)에 맞춰 `moling-gaoshun-panzhang` 일기토를 28합으로 갱신 (`TestDuelRoundsFollowTheMightGap` 통과) — 반장 위상 반영 및 일기토 공식 정합성 유지
- `ver5/tools/mapgen/layouts/hero/map39v.txt`, `ver5/assets/scenario/hero/maps/map39v.json`: 구릉지(`u`/`U`)와 산기슭(`n`/`N`)의 네모난 경계를 제거하고 불규칙하게 깎인 자연 능선으로 재조각 (`TestB39VFogConcealsEnemiesAtTurn1` 통과) — 전장 지형 자연미 개선 (`result/20261210/39v-moling-impl/battlemap.jpg`)
- `ver5/tools/doteditor/heroes/luxun_noncombat/`, `ver5/tools/doteditor/units/luxun_noncombat.yaml`, `ver5/assets/sprites/luxun_noncombat.spr`: 기존 육손 도트 본체를 유지하면서 투구를 벗고 말총머리(`g/h/i` + `s/t`)를 한 비전투 조형(`NW`/`SW` 대기·걷기·손짓·앉기·읍하기 `bow` → `NE`/`SE` 좌우반전 빌드) 제작·반영 및 전투 시안 임시 파일 정리 — 시나리오 씬 육손 비전투 조형 완성 (`result/20261210/39v-moling-impl/luxun_noncombat_sheet.jpg`)
- `ver5/tools/doteditor/units/luxun_noncombat.yaml`, `ver5/assets/sprites/luxun_noncombat.spr`: 육손 비전투 말총머리를 원래 투구 쓴 머리로 복원하고 투구 버전 `bow`(읍하기) 포즈 색상 보정·4방향 재빌드 완료 — 기존 육손 조형 일관성 유지 (`result/20261210/39v-moling-impl/luxun_noncombat_sheet.jpg`)
- `ver5/tools/mapgen/layouts/hero/map39v.txt`, `ver5/assets/scenario/hero/maps/map39v.json`: 이중 사각형 울타리 내부 바닥을 다져진 군영 바닥(`d--`)으로 정리하고, 상하좌우·대각선으로 서로 붙지 않는 2칸 간격 규칙 대칭 격자로 주둔지(`dk-`) 타일 21칸(4입구 4 + 외곽 12 + 내곽 5) 배치 (`TestB39VFogConcealsEnemiesAtTurn1` 통과) — 대규모 원정군 본영 밀도 보강 (`result/20261210/39v-moling-impl/battlemap.jpg`)
- `result/20261210/39v-moling-impl/{B39V_clear_720p.mp4,fog_check_1.jpg,report.md}`: 최종 개편된 이중 사각형 군영(주둔지 21칸·자연 구릉)·반장 무력 88·일기토 27/28합 기준으로 `B39V` 재캘리브레이션(`+3`, Lv61, 4/5승, 평균 21.2턴 — 목표 중 등급 유지) 및 네이티브 720p(`1280×720`, 30fps, 2.13Mbps, 170MB) 17턴 클리어 영상 녹화·가독성 검수·구글 드라이브 업로드 완료 — 최종 영상 검증 및 공유
- `ver5/internal/ai/route.go`, `ver5/internal/ai/route_test.go`, `ver5/internal/ai/policy_test.go`: 목적지 행군 경로 탐색(`planCost`)을 적 점유 칸 `+6` · 주변 8방향 적 1기당 `+4` 소프트 페널티로 개편하고, `downhill()`이 `dist(q) + enterCost(q)`로 정확한 최단 경로를 추적하도록 수정 및 단위 테스트 추가 — 소수 수비병 앞에서 불필요한 대우회 방지 및 밀집 적군 측면 우회 구현
- `ver5/assets/scenario/hero/stage39v.json`: 유비 진영 동맹 주둔군(`Party` 12기)을 전원 `Policy: "hold"`(입구 보병 4기 `troop` 보강)로, 손권군(`Enemies` 40기)을 전원 `Policy: "assault"`(총공세, `Shift -0.12 ~ -0.32`)로 전환하고 1턴 안개 테스트(`visibleEnemies=[]` → 서 3·북 6·동 6 동시 노출) 및 난이도 **중 (`+4`, Lv62, 5/5승, 평균 16.0턴)** 재캘리브레이션 완료 — 입구 사수 및 오나라 총공세 구도 확립
- `assets_candidate/tiles/{wreck_boat_half,drift_planks,shu_clinging_log,shu_wreck_exhausted}.png`, `assets_candidate/tiles/tiles.json`, `ver5/assets/graphics/map/extra.png`, `ver5/assets/graphics/index.json`, `ver5/assets/graphics/maps/{S_moling_river_raid,S_moling_manor_raid,S_moling_camp}.json`, `ver5/assets/scenario/hero/story39v.json`, `ver5/assets/scenes/ch39v.json`: 장강 육손 기습 직후 황충 등장 씬(`S_moling_river_raid`, 반파된 배·나무조각·나무에 매달린 촉병·배 조각 위 탈진 촉병·화염·연기 신규 소품 4종 제작·패킹)과 호족 대저택 감녕 약탈 직후 위연 등장 씬(`S_moling_manor_raid`, 불탄 저택·주저앉은 문관)을 39v 본영 회의 직전에 추가하고 `S_moling_camp` 강물 타일(`w`→`~`)도 함께 수정 (`result/20261210/39v-moling-impl/`)
- `assets_candidate/tiles/{wreck_boat_half,drift_planks,shu_clinging_log,shu_wreck_exhausted}.png`, `assets_candidate/tiles/tiles.json`, `ver5/assets/graphics/map/extra.png`, `ver5/assets/graphics/index.json`: 장강 기습 소품 4종을 기존 PIL 수동 도트에서 저장소 기본 3D 셀 셰이딩 파이프라인(`tools/unit3d/`의 `boats3d.py`·`props.py`·`units.py`·`scene_people.py`·`heads.py`·`render.py`)으로 전면 재제작하고 `build_extra.py`로 재패킹 — 기존 보트·병사 도트와 동일한 화풍·외곽선·비율 확보 (`result/20261210/39v-moling-impl/{raid_props_preview,scene_river_raid}.jpg`)
- `ver5/tools/scene_maps/moling_scenes.py`, `ver5/assets/graphics/maps/{S_moling_river_raid,S_moling_manor_raid,S_moling_camp}.json`, `ver5/assets/scenario/hero/maps/map39v.json`, `ver5/assets/scenario/hero/explore39v_jiangling.json`, `ver5/assets/scenes/ch39v.json`: 39v 말릉 시나리오 맵 3종에 12셀 여백(`origin: [-24, -24]`)과 외곽 배경을 추가해 화면 모서리 노출을 완전히 제거하고, `S_moling_manor_raid`를 강남 기와담(`jiangnan_twall`)·대문(`jiangnan_tgate_u`)·불탄 본채(`jiangnan_yamen_burnt`)·별채·정자·태호석과 주변 마을(초가·주막·상점·우물·논밭·대장간) 구도로 전면 개편했으며, `map39v.json`·39v 전 시나리오/탐험 맵에 단양·형주·강남 남방 풀색(`{"hue": 14, "sat": 1.3, "val": 0.86}`)을 일괄 적용 (`result/20261210/39v-moling-impl/`)
- `ver5/tools/mapgen/layouts/hero/map34r.txt`, `ver5/assets/scenario/hero/maps/map34r.json`, `ver5/tools/scene_maps/shu_waguan_camp.py`, `ver5/assets/graphics/maps/S_waguan_camp.json`, `ver5/assets/graphics/index.json`, `ver5/assets/scenario/hero/{story34r,explore34r_chengdu,explore34r_camp,stage34r,scenario,chronicle}.json`, `ver5/assets/scenes/ch34r.json`: 연의모드 3막 `34r 와구관 전투 · 술 취한 장비(B34R)` 전체 구현 — `34×26` 자연 산악 협곡·안개 전장(`Weather: "fog"`), 성도·형주 주둔군 제외 및 8명 편성(장비·위연 필수 + 추가 6명 3거점 자유 배치), 동맹 뇌동+궁병 남쪽 본진 고수, 장비 서쪽 샛길 중앙 양단 기습·위연 북쪽 장합 본진 영채 기습·장비 vs 장합 5합 일기토, 전후 성도 관아 한중 공격 vs 내치 논쟁(제갈량 반박·유파 설득 및 퇴장 독백), `rule` AI `hard` 캘리브레이션 **`+3`(Lv54, 4/5승, 평균 7.0턴, 목표 중)** 달성 및 60fps 클리어 영상·리포트 작성 (`result/20261210/34r-waguan-impl/`)
- `ver5/tools/mapgen/layouts/hero/map34r.txt`, `ver5/assets/scenario/hero/maps/map34r.json`, `ver5/assets/scenario/hero/{stage34r,story34r,explore34r_chengdu,explore34r_camp,chronicle}.json`: 와구관 성벽을 제거하고 `36×30` 규모의 험준한 산악 골짜기·좁은 틈(`B34R 파서 전투 · 술 취한 장비`)으로 지형 전면 개편, 개전 시 조조군 전체 민첩·사기 저하(`agility -20`, `morale -20`, 3턴) 적용 및 `rule` AI `hard` 재캘리브레이션 **`+2`(Lv53, 4/5승, 평균 8.2턴, 목표 중)** 달성 (`result/20261210/34r-waguan-impl/`)
- `assets_candidate/tiles/{jiangnan_manor_burnt_u,jiangnan_wing_burnt_v}{,_shadow}.png`, `assets_candidate/tiles/tiles.json`, `ver5/assets/graphics/map/extra.png`, `ver5/assets/graphics/{index,scene}.json`: 어색하던 2D 톱니 절단형 `jiangnan_*_burnt` 대신 `tools/unit3d/` 3D 셀 셰이딩으로 강남 흰 회벽·검은 기와·무너진 서까래·재더미·그림자 마스크를 갖춘 `jiangnan_manor_burnt_u`·`jiangnan_wing_burnt_v` 2종을 신규 제작·패킹하고 `S_moling_manor_raid`에 적용 — 호족 대저택 화풍 일관성 확보 (`result/20261210/39v-moling-impl/{burnt_manor_3d_preview,scene_manor_weiyan}.jpg`)
- `ver5/tools/scene_maps/moling_scenes.py`, `ver5/assets/graphics/maps/S_moling_camp.json`, `ver5/assets/data/shops.json`, `ver5/assets/scenario/hero/{explore39v_camp,story39v}.json`: `S_moling_camp`를 `B39V` 전투맵과 닮은 이중 사각형 목책 군영(내곽 본영 + 외곽 4문·망루·녹각·대칭 막사 + 서쪽 장강 + 남서쪽 종군 도구상 노점)으로 개편하고, `c39v-a17` 직후 출진 전 탐험(`explore39v_camp`, `c39v-walk-camp`)을 추가해 출발 직전의 제갈량(출진)·방통·조운·황충·위연·고순("출발 준비 되었습니다. 명을 완수하겠습니다.")·종군 도구상(`moling_camp`)·진영 수비병 5인을 배치 및 `walkcheck`·인게임 탐험 캡처 검증 완료 (`result/20261210/39v-moling-impl/{explore_camp_overview,explore_camp_gaoshun,explore_camp_shop}.jpg`)
- `ver5/assets/scenes/ch39v.json`: `c39v-pre4`(호족 대저택 약탈 직후 위연 씬)에서 어색하던 `smallfire` 이펙트를 제거하고 무너진 지붕·별채에서 피어오르는 `smoke` 연기만 남김 — 감녕 약탈대가 이미 떠난 뒤의 현장감 보강 (`result/20261210/39v-moling-impl/scene_manor_weiyan.jpg`)
- `ver5/tools/mapgen/layouts/hero/map34r.txt`, `ver5/assets/scenario/hero/maps/map34r.json`, `ver5/assets/scenario/hero/stage34r.json`: 서쪽·북동쪽 샛길을 바위산 사이의 구릉(`u--`)·숲(`gt-`) 험로로 개편하고, 장비 무리(`Area 1`)가 샛길을 빠져나와 협곡 중앙(`X=14..16, Y=14..15`)에서 장합 본대(`Y=10..13`)와 선봉(`Y=18..20`)을 물리적으로 양단하며 위연 무리(`Area 2`)가 장합 본진 영채 옆구리(`X=20..22, Y=4..6`)를 치는 형세로 배치 조정, `rule` AI `hard` 재캘리브레이션 **`+3`(Lv54, 4/5승, 평균 7.8턴, 목표 중)** 달성 (`result/20261210/34r-waguan-impl/`)
- `ver5/assets/scenes/ch39v.json`, `ver5/assets/scenario/hero/explore39v_camp.json`: 장강 기습 현장(`c39v-pre1`)의 황충을 무장 기마노병(`huangzhong_horse_crossbow`) + 촉군 수군·궁병·보병 7기 대동으로, 호족 대저택 약탈 현장(`c39v-pre4`)의 위연을 무장 근위기병(`royal_guard`) + 촉군 기병대 5기 대동으로 교체하고 출진 전 진영 탐험(`explore39v_camp`)의 황충·위연도 무장 조형으로 통일 — 기습 토벌 출동 장면에 맞는 무장·병력 스케일 반영 (`result/20261210/39v-moling-impl/{scene_river_raid,scene_manor_weiyan}.jpg`)
- `result/20261210/39v-moling-impl/{B39V_clear_720p.mp4,report.md}`: 최종 39v 빌드(`hold`/`assault` AI · 강남 풀색 · 이중 사각형 군영 · Lv62 `+4` 시드 1, 14턴 승리) 기준 네이티브 720p 30fps(`1280×720`, 10분 2초, 2.40Mbps, 172MB) 클리어 영상 재녹화·가독성 검수 및 구글 드라이브 업로드(`14QiofSqGHKDositEiciBHmH43ryYrA4q`) 완료
- `ver5/assets/scenario/hero/stage39v.json`: `B39V` 말릉 공방전 2턴 단양 원군으로 등장하는 노년 관구의(`guanqiuyi`)의 병종을 `"Class": "repeating_crossbow"`(연노병)으로 지정 — 후반전 위상에 맞춘 상급 궁병 전직 반영
- `ver5/assets/scenario/hero/stage39v.json`: `B39V` 말릉 공방전 적 일반병 레벨을 전원 3차 전직권(`recruit -0.15` Lv53 · `rabble -0.18` Lv47 · 문관병 `-0.20` Lv45)으로 상향하고 적 지휘관/장수(`-0.11 / -0.15 / -0.22`)를 조정해 `hard · virtual · rule` 캘리브레이션 **`+10` (Lv68, 4/5승, 평균 16.2턴; `0:1/5, +8:2/5, +9:3/5, +10:4/5, +12:4/5, +16:5/5`)** 달성 — 사용자 요청(`10~13급`) 반영 (`result/20261210/39v-moling-impl/`)
- `ver5/cmd/_metaopt/main.go`: `-detail-seed` 플래그 및 `learnLog` 추가 — 지정 시드의 스테이지별 시도 횟수·퇴각·부가목표·평균 레벨 및 학습 이력을 출력해 특정 특성 조합의 병목 원인 분석 지원
- `ver5/internal/ai/{weights,eval,tactics}.go`, `ver5/internal/autoplay/prep.go`, `ver5/cmd/_aievo/main.go`: 전투 AI 휴리스틱 상수 20개를 `ai.Weights` 구조체로 변수화(기본값 `DefaultWeights()` 100% 하위 호환)하고, `best.json` 특성 고정 상태에서 10개 병목 스테이지 스냅샷 대상 CEM 진화 CLI(`_aievo`) 구축·검증 (`result/20261210/ai-weights-evo/`)
- `ver5/internal/ai/context_weights{,_test}.go`, `ver5/internal/autoplay/prep.go`, `ver5/cmd/_aideep/main.go`: 라운드당 1회 24차원 상황 피처로 `ai.Weights`+`Genome` 잔차를 예측하는 `ContextWeightNet`(가드레일 클램핑·EMA 평활화·OOD 폴백) 구현 및 Disjoint CEM 학습·34스테이지 OOD 회귀 검증(`201..210`, 완클 `8/10→10/10`, `Trim8Score +225.78`) 완료 (`result/20261210/ai-deep-weights/`)
- `ver5/cmd/`, `ver5/tools/`: 미사용 1회성 디버그·구형 실험 `cmd/_*` 27개(`_aievo`, `_uidemo`, `_firecheck`, `_c17walk`, `_scene15`, `_m8check`, `_cnmap`, `_town2`, `_trebuchet`, `_duel-transition`, `_bubble`, `_maplight`, `_uiexport`, `_actprof`, `_aibench`, `_campaign`, `_battlelearn`, `_campaignlearn`, `_frontierlearn`, `_stageneural`, `_unifiedlearn`, `_traitcount`, `_traitsim`, `_traitsim_mixed`, `_traituse`, `_walkmap`, `_script`) 및 1회성 `ver5/tools/` 18개 정리 삭제 (Git 히스토리 보존, `result/20261210/cleanup-cmd-tools/`)
- `ver5/assets/scenario/hero/stage39v.json`: 변경된 책략 계산법 기준으로 `B39V` 말릉 공방전을 재캘리브레이션해 적 `Shift`를 총지휘관 `-0.12`(Lv70)·전열 무장 `-0.16`(Lv63)·문관 `-0.23`(Lv58)·정예 일반병 `-0.14`(Lv54)·오합지졸 `-0.17`(Lv48)·문관병 `-0.20`(Lv45)로 확정 — `hard · virtual · rule` **`+10` (Lv68, 4/5승, 평균 20.8턴; `0:0/5, +8:3/5, +9:2/5, +10:4/5, +12:4/5, +16:5/5`)** 달성 (`result/20261210/39v-moling-impl/report.md`)
- `result/20261210/39v-moling-impl/{B39V_lv68_magic110_720p.mp4,report.md}`: 변경된 책략 계산법(`MagicWardSpan: 110`) · 관구의 연노병 · `+10` (Lv68 시드 1, 19턴 승리) 빌드 기준 720p 30fps(`1280×720`, 11분 42초, 2.42Mbps, 202MB) 클리어 영상 녹화 및 구글 드라이브 업로드(`10LxQJd88GubLOX4hHr-U0ZuOcdIGTTHL`) 완료
- `ver5/assets/data/characters_story.json`: 오나라 장수 6명의 병종 편중을 해소 — 여범(`repeating_crossbow` 연노병), 서성(`pikeman` 장창병), 주연(`dudu` 도독), 장소·고옹(`minister` 상서), 전종(`pikeman` 장창병, `pikeman` 풀 중복 `assist`→`physical_ward` 교체) 및 병종별 장비 정합 (`internal/content` 설계 감사 통과)
- `ver5/assets/data/characters_story.json`: 감녕(`ganning`) 고유특성에 `terrain_footing`(전지형보조)·`side_strike`(횡격)을 추가해 5특성(`기습·금강·전지형보조·횡격` + Lv20 `금범적`) 완성 (`internal/content` 특성 감사 통과)
- `ver5/assets/data/traits.json`: 감녕이 `side_strike`(횡격)을 함께 보유할 수 있도록 `side_strike`의 `Owner: "guanping"` 전용 제한 해제
- `ver5/assets/data/classes.json`, `ver5/assets/data/characters_story.json`: 수군(`marine`) Lv30 기본 특성(`Plan`) 및 학습 풀(`Pool`)의 `breakthrough`(돌파)를 `water`(수계)로 교체하고, 반장(`panzhang`) 고유특성에 `armor_pierce`(관통)·`vanguard`(선봉)을 추가해 5특성(`추살·호통·기습·관통·선봉`) 구성 (`internal/content` 병종·특성 감사 통과)
- `ver5/internal/gui/scene.go`, `ver5/internal/gui/sound.go`, `ver5/internal/gui/scene_footfall_test.go`: 스토리 장면 진입(`enterScene`) 시 이전 탐험의 `g.explore` 상태를 초기화하고 `sceneFootfall`·`bubble`의 탐험 판정을 `g.exploring()`으로 제한 — 13장 소패 조운 작별(`c13-farewell`/`c13-f01b`) 등 탐험(`explore13_farewell`) 직후 이어지는 스토리 장면에서 직전 탐험 NPC 목록(`g.explore.people["조운"]`)이 남아 말발굽·발걸음 효과음이 무음 처리되던 버그 수정 (`result/20261211/ch13-xiaopei-zhaoyun-hoofbeat/`)
- `ver5/internal/gui/portrait_design.go`, `skin.go`: 세로 설계 화면 공통 — `designSize`/`designBox`/`fitWidth`(세로에서 틀을 화면 폭에 맞춘 설계 크기)와 `shrunkFrame` 훅(세로에서 줄여 그려지는 틀을 알림), 세로 타이틀 `titleMenuPortrait` — 세로에서 1280×850 틀이 51%로 줄던 것을 없애려고
- `ver5/internal/gui/game.go`, `title_reel.go`: 타이틀 메뉴 항목을 `titleItems`로 빼고 세로에서는 틀 없이 하단 단추 열로 그림, 타이틀 릴 원은 세로 폭에 맞추고 베일은 아래로 짙어지게, 완료 창 `completeBox` 세로 폭 맞춤 — 세로 타이틀·완료 화면
- `ver5/internal/gui/windows.go`, `result_merit.go`, `levelup.go`: 결과(승리 시상대 세로 쌓기·패배 단추 한 줄씩 `defeatPortrait`)·레벨업·승급·특성 모달을 `designBox` 기준으로 세로 폭에 맞춤 — 줄여 그려지지 않게
- `ver5/internal/gui/acquire.go`: 획득·합류 카드를 세로에서 여러 줄(`acqLayout`)로 놓고 장수 창은 전투력·열전을 위아래로 쌓음(`officerStacked`) — 폭 531~654에서 풀 크기
- `ver5/internal/gui/duel_decor.go`: 일기토 카드 폭·이름 글자를 세로 폭에 맞춤 — 카드 틀이 줄던 것
- `ver5/internal/gui/deployment.go`, `portrait_view.go`: 배치 화면의 오른쪽 막대를 세로에서 상단 띠 아래 한 줄(`deploymentBar`), 출전 부대 목록은 하단 전체 폭, `mapView` 반영 — 막대가 위쪽 띠와 겹치던 것
- `ver5/internal/gui/battle_log.go`, `hud_units.go`: 세로 하단 시트의 기록 탭 줄바꿈을 폭 기준(`logWrapChars`), 일람 탭을 전체 폭 표(`panelTable`)로 — 좁은 열 배치 해소
- `ver5/internal/gui/uidemo_portraitdesign.go`, `uidemo.go`, `portrait_design_test.go`: 세로 확인 데모(`portrait-modals`·`portrait-result`·`portrait-duel`·`portrait-events`)와 데모의 SHRUNK 출력, 상자 사각형·줄어듦 없음 테스트 — 눈으로·테스트로 확인
- `ver5/assets/data/traits.json`, `internal/content/content.go`, `internal/content/validate.go`, `internal/core/engine.go`: 확산의 `LearnAfter: B21`과 `Trait.LearnAfter` 필드·검증·`learnable`의 전투 순서 게이트 삭제 — "형주 즈음 확산"은 배치 기획일 뿐 배움 규칙이 아니었고, 랜덤 특성 모드에서 확산을 못 배우던 문제
- internal/gui/portrait_battle.go, hud_panel.go, game.go, docs/presentation-ui.md: 세로 하단 시트 끌기(updateSheetDrag·layers.body·grip) 제거 — 시트가 줄어 6각형이 탭 줄과 겹치던 문제, 높이를 탭별 고정으로
- internal/gui/skin.go, windows.go: renderFrame 축소 기준을 안전 영역 크기로, 병력일람 높이를 safeHeight 기준으로 — 폴드 상단 인셋에서 창 아래(닫기·사기 버튼)가 잘리던 문제
- android/src/com/orca/srpg/ver5/MainActivity.java: 안전 영역 보고를 아래쪽(컷아웃·홈 제스처)만 남기고 좌·위·우는 0으로 — 컷아웃 모드로 배경이 구멍까지 그려진 뒤에도 UI가 구멍·뒤로가기 제스처 폭만큼 안쪽에 떠 있던 것을 화면 끝 12px로
- internal/gui/hud_panel.go, hud_corner.go, deployment.go, portrait_battle.go: 외곽 패널 여백 12를 상수 edgeGap으로 모음 — 한 곳에서 조절

- result/20261212/deploy-clarity-ideas/ideas.md: 출전 준비 화면의 상태 표시와 편성 조작 개선안 기록 — 출전 여부와 부대·장수 연결을 쉽게 파악하도록 제안
- result/20261212/deploy-more-ideas/ideas.md: 출전 준비 화면의 추가 편성 방식 여섯 가지와 장단점 기록 — 서로 다른 화면 구성과 조작 흐름 비교
- result/20261212/deploy-selection-settings/ideas.md: 출전 선택과 장비·특성·부관 설정을 함께 할 수 있는 화면안 기록 — 편성 중에도 선택 장수의 설정을 유지하도록 구체화
- request/20261212_proposal/: 출전 준비 화면 독립 제안용 게임 데이터와 초상화·상태 아이콘 자료 구성 — 제공 자료만으로 화면을 새롭게 구상할 수 있도록 준비
- result/20261212/20261212_proposal/index.html: 출전 준비 화면의 독립 제안 3종과 조작 시연 저장 — 출전 선택과 부대 설정을 함께 비교

- 2026-12-12 `result/20261212/class-traits-proposal/proposal.md`: 네 병종 갈래의 3·3·3 특성과 유료 강화 후보를 제안 — 부관임명·보조칸 공통화 및 특성치 예산 검토.

- 2026-12-12 `result/20261212/all-class-traits/proposal.md`: 자기강화 3단계·진형·확산 강화와 전체 병종별 특성 후보를 정리 — 병종 육성과 범위 강화의 선택지 검토.

- 2026-12-12 `result/20261212/all-class-traits/proposal.md`: 책략 명중의 사기 사용과 안행진·원진 재검토 반영 — 운 버프의 전투 효과를 분명히 하고 진형 이름과 역할을 맞춤.
- 2026-12-12 `result/20261212/strategy-hit-formations/summary.md`: 책략 명중과 진형 명칭의 수정 이유 기록 — 후속 설계 및 구현 시 참고.

- 2026-12-12 `result/20261212/all-traits-upgrade-catalog/catalog.md`: 현행 특성 224종의 강화 통합 후보와 장비 단계·진형 개명 원칙 정리 — 사용자가 단계별 채택 여부를 비교할 수 있도록 함.
- 2026-12-12 `result/20261212/all-traits-upgrade-catalog/build_catalog.py`: 특성 ID별 후보 대응과 누락 검사 작성 — 전체 특성의 검토 누락 방지.
- 2026-12-12 `result/20261212/all-class-traits/proposal.md`: 언월진·학익진·금쇄진의 능력치와 기존 특성 개명을 사용자 결정에 맞게 수정 — 병종 제안과 진형 명칭의 일관성 유지.

- 2026-12-12 `result/20261212/equipment-upgrade-price/summary.md`: 현행 병법서 가격과 장비 강화의 경제적 차이를 비교 — 대장간 강화 비용의 초기 기준 검토.

- 2026-12-12 `result/20261212/upgrade-price-and-groups/summary.md`: 장비 강화비를 다음 단계 특성치 ×5전으로 결정하고 특성 후보 항목 수를 집계 — 병법서 가격과 구분하고 개편 범위를 명확히 함.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 보조칸과 특성 강화 후보 136개에 대한 순차 논의 기록 시작 — 사용자 결정을 빠짐없이 보존.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 보조칸 추가의 강화 없음 및 특성치 1,000 소모를 확정 — 상급 공통 특성 결정 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 대각공격·장창·장풍 기본 700점과 장풍 강화 700점을 기록 — 사용자 지정 비용 반영.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 장창은 강화 없이 직선 2칸 공격으로 확정 — 사용자 선택 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 장풍 기본은 대각공격, 강화는 대각공격과 장창의 조합으로 수정 — 사용자 지정 공격 범위 반영.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 장풍 변경안을 보류하고 현행 권성 학습 및 소유 병종을 기록 — 사용자 재검토 지원.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 장풍을 강화 없이 1,200점에 대각공격과 장창의 범위를 합친 특성으로 확정 — 두 특성의 개별 학습과 비용·시점 선택지 구분.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 몰아치기·약점공략, 연전, 연속공격강화의 분리와 단계별 효과를 사용자안으로 기록 — 조건부·사용형·피해강화의 역할 구분.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 약점공략·연전·연속공격강화의 이름과 단계별 특성치 확정 — 사용자 선택 반영.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 약점공략이 상태이상과 능력치 약화 양쪽에 발동하도록 확정 — 기존 적용 범위 유지.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 난전·낙봉·대기병전술·추살의 조건부 피해와 필살의 사용형 및 강화 효과·비용을 기록 — 치명타 계열 개편 결정 반영.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 집요를 추살과 별도 특성으로 유지 — 사용자 결정 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 약점공략 강화의 치명타를 첫 타로 제한하고 치명타강화 20%·40% 및 단계별 700점을 기록 — 연속공격 조합 조정.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 치명타강화의 실제 배율 170%·190%와 첫 타·연속공격 적용 근거 확정 — 피해 배율 해석 명확화.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 응징을 반격술에서 분리하고 반격술의 사용형·자동형 버프를 기록 — 사용자 선택 반영.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 반격술 단계별 700점과 응징 1,500점 확정 — 특성 비용 결정 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 응징을 강화 없는 단일 특성으로 확정 — 사용자 선택 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 협동의 기본·강화 피해를 35%·70%, 비용을 각각 1,000점으로 확정 — 사용자 결정 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 사방격(원)과 팔방격(원)을 단계별 1,200점으로 통합 — 원거리 범위 특성 결정 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 찔러공격 강화 효과와 현행 비용 안내 요청 기록 — 후속 특성 논의에 기존 가격 제공.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 찔러공격 기본 1,200점·강화 500점 확정 — 단계별 비용 결정 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 돌파를 1,200점의 강화 없는 밀치기 특성으로 기록 — 사용자 선택 반영.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 돌파의 밀치기 불가 시 피해 +25% 유지 확정 — 기존 효과 보존.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 공성의 기본 지형 보정 상한 100%·강화 90%와 비용 1,500·1,200점 확정 — 사용자 결정 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 독공·짐독을 700점씩 통합하고 독 피해의 병력 최저 1을 결정 — 독만으로 퇴각하지 않도록 개편 방향 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 심공 회복량 10%·20%와 비용 1,000·1,500점 확정 — 특성 강화 결정 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 급소의 빗나간 공격 피해 35%·70%와 비용 1,200·1,000점 확정 — 특성 개편 결정 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 고군분투·일당백을 일당백으로 통합하고 방어·공방 3%와 단계별 1,000점을 확정 — 특성 개편 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 위압·위진화하를 위압 단계형으로 통합하고 비용 700·1,200점 확정 — 사용자 결정 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 일기당천과 일신시담의 통합 및 현행 출처 조사 기록 — 사용자 결정과 소유 범위 확인.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 일기당천과 일신시담을 별도 특성으로 유지하고 각각 1,000점으로 수정 — 사용자 최종 선택 반영.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 일신시담의 일기당천 선행 조건 유지 확정 — 사용자 선택 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 공격명중률증가·예리를 5%p·10%p 단계로 통합하고 백발백중을 독립 특성으로 기록 — 사용자 결정 반영.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 백발백중을 강화 없는 1,000점 독립 특성으로 확정 — 사용자 선택 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 돌진·충격을 기습 3단계로 통합하고 이동 거리별 명중·공격·방어 약화 효과와 비용 기록 — 사용자 결정 반영.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 개전의 발동 병력 기준·최대 피해 증가와 단계별 700점 기록 — 사용자 선택 반영.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 개전의 피해 증가량을 대상 병력 비율의 단계별 기준 초과분으로 확정 — 계산식 명확화.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 결사·근성을 결사의 공격력 및 공방 단계로 통합하고 비용을 각 1,000점으로 기록 — 사용자 선택 반영.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 결사의 병력 감소에 따른 능력치 증가 계산식 확정 — 단계별 효과 명확화.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 함진·호통·사기꺾기·둔격의 독립 특성과 현행 효과·비용 유지 — 사용자 결정 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 호위의 현행 효과와 1,000점 유지 — 사용자 결정 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 이동력상승의 +1·+2와 단계별 500점 기록 — 이동 특성 개편 결정 반영.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 이동력상승을 모든 병종에 적용하도록 확정 — 사용자 결정 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 회피율보조 등 물리 회피 특성을 5·10·15%p, 단계별 700점으로 통합 — 사용자 결정 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 고지 사격의 피해 강화와 단계별 700점 확정 — 사용자 결정 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 지형보조 다섯 종류를 각각 별도 특성으로 유지 — 사용자 결정 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 지형보조의 현행 효과와 비용 유지 확정 — 사용자 선택 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 돌격·마중적토를 ZOC 무시와 이동력 +2의 두 단계로 통합하고 각각 1,000점으로 확정 — 사용자 선택 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 신속의 사용형·자기 자동·사방 자동 3단계와 비용 500·500·1,500점 확정 — 사용자 선택 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 신속 비용을 700·700·1,500점, 이동력상승을 700·700점으로 수정 — 사용자 정정 반영.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 추행진의 팔방 이동력 +2, 1턴과 비용 1,500점 기록 — 사용자 결정 반영.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 추행진이 자기 자신을 포함하도록 확정 — 사용자 결정 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 추행진의 강화 없음 확정 — 사용자 선택 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 험지이동과 답파를 이동 저하 제거 및 지형 보정 최소 100%의 두 단계로 통합 — 사용자 결정 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 원시와 백보천양을 사거리 +1·+2, 각 700점으로 통합 — 사용자 결정 기록.
- 2026-12-12 `result/20261212/traits-discussion/grouped-review.md`: 남은 특성 후보 103개 항목을 유사 효과별 표로 재배열하고 결정한 특성의 참고표 추가 — 관련 특성을 함께 검토하기 위함.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 기사 유지, 거치 강화, 원시를 저격의 상시 사거리 강화로 통합하고 기마사격 배정을 조사 — 관련 사거리 특성 사용자 결정 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 근접사격의 현행 유지 정정을 기록 — 사거리 특성 결정 명확화.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 기마사격 삭제와 궁기병 대체 특성 추후 결정을 기록 — 사용자 선택 반영.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 원거리 위력과 밀집사격을 각각 3%·5%, 단계별 1,000점으로 기록 — 사용자 결정 반영.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 원거리 위력의 인접부터 거리 비례 피해 증가와 밀집사격 최대값 확정 — 사용자 확인 반영.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 무쌍술·난사·십자사격 현행 유지와 찌르기 병법 배정 조사 기록 — 사용자 요청 반영.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 찔러공격·사방공격을 각각 사용형과 상시형 단계로 재설계하고 비용을 수정 — 사용자 정정 반영.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 찔러·사방공격의 주변 피해 현행 유지와 팔방격 별도·사방공격 선행 확정 — 사용자 결정 반영.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 사방·팔방 공격을 범위사격 3단계로 통합하고 3단계 700점 확정 — 사용자 결정 반영.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 화시 현행 유지와 연발의 병종 배정 조사 기록 — 연전과 비교하기 위한 근거 정리.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 연노병·노기병 연발 삭제, 연전 대체 배정 없이 병종 특성 추후 검토 결정 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 자기강화 특성의 현행 병종·고유 배정과 장전 삭제 영향 조사 기록 — 병종별 강화 체계 검토.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 장전 삭제와 노병·노기병 대체 특성 추후 결정을 기록 — 사용자 선택 반영.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 대비·조준·집중·기합의 3단계 효과와 비용 700·700·1,500점 확정 — 사용자 선택 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 방진·장사진·금쇄진·학익진·언월진을 팔방 1턴, 강화 없는 각 1,500점 특성으로 확정 — 사용자 결정 반영.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 수계·지계 기본 및 화수지 강화, 확산 비용을 기록 — 속성 책략 개편 비용 논의 반영.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 화수지계·확산의 단계별 비용과 확산 강화의 속성 강화 선행 조건 확정 — 효과 없는 강화 선구매 방지.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 확산 강화 비용을 1,000점으로 정정 — 사용자 수정 반영.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 구휼의 위력과 확산을 별도 강화 축으로 나누는 구조 확정 — 사용자 결정 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 구휼 3단계 통합 구조와 700·1,000·1,500점 비용 확정 — 사용자 확인 반영.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 구휼 책략을 세 단계에 배치하고 간언의 병법치 소모 24·회복 48로 변경 결정 — 사용자 승인 반영.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 상태이상치료와 감군의 십자 확산을 각 특성의 유료 강화로 전환 — 사용자 결정 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 방호·방책의 단일·십자 강화와 비용 700·1,000점 확정 — 사용자 결정 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 독려 3단계 및 휘기의 치명타부여 개명·단일/사방 강화 후보와 비용, 현행 출처 조사 기록.

- 2026-12-12 `result/20261212/exhort-three-levels/proposal.md`: 현행 독려 책략의 효과·비용과 3단계 배치 후보 정리 — 사용자 검토 지원.
- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 치명타부여 개명 및 강화안 승인과 독려 배치 논의 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 독려 단계별 비용을 500점으로 정하고 강진·분발을 분기·견고에 통합하는 사용자안 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 독려 1단계 분기·견고와 3단계 강진·분발의 이름을 유지 — 단일·사방 책략 구분.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 독려 세 단계의 책략 배치와 현행 책략 효과 유지 확정 — 사용자 승인 반영.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 공격 책략의 능력치 약화 다섯 특성을 현행 유지 — 사용자 결정 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 물리·책략 능력치 및 이동 약화 통합과 하후연 전용 사격 저지 제안을 기록 — 기존 약화 체계 재검토.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 상태이상연장의 물리·책략 공통 적용과 하후연 전용 저지의 이동력 감소 합산 의도 기록 — 사용자 정정 반영.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 하후연 전용 저지를 선행 조건 없는 독립 학습 특성으로 확정 — 사용자 결정 반영.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 하후연 전용 사격 저지 비용을 500점으로 수정 — 공통 물리·책략 저하 대비 적용 범위 반영.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 물리·책략 통합 약화 여섯 특성의 단계별 비용을 기존 기준으로 확정 — 사용자 승인 반영.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 상태이상연장을 기본 +2턴·강화 총 +4턴으로 기록 — 사용자 결정 반영.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 강화연장을 상태이상연장의 강화로 통합하고 단계별 1,000점 기록 — 사용자 설명 반영.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 강화 연장·약화 연장을 분리하고 각각 +2·+4턴, 700·700점으로 수정하며 혼란을 제외 — 사용자 정정 반영.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 약화 연장의 대상을 능력치 약화로 한정하고 상태이상을 제외 — 사용자 결정 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 혼란·부동·봉책·봉격을 단일·십자 두 단계, 각 700점으로 통일 — 사용자 결정 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 반계·역계 및 군율·엄명 통합과 비용 확정, 간파 현행 유지 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 철갑·방패술과 물리 피해 감소 특성의 강화 및 비용, 인내 삭제·장수 대체 결정 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 우금의 절월에 물리피해감소 1단계 부여 및 인내 책략의 물리피해감소 버프 적용 결정 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 금강·금흉 통합, 간접공격면역 삭제 및 대체와 책략회피·책략방어 배정 조사 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 간접공격면역 병법서를 없애고 필살 병법서로 교체하는 결정 기록 — 강화 단계 병법서 직판매 회피.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 책략회피를 −15·−30%p 단계로, 책략방어를 −30% 단일 특성으로 확정 — 사용자 결정 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 수호·수성의 장수 및 병종 배정 조사 — 중복 특성 통합 검토 지원.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 수호·수성을 지형 한정 수성 두 단계로 합치고 진지고수의 단계별 방어력 보정과 비용 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 침착과 교화를 침착으로 통합하는 사용자 결정 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 군율·침착·교화 및 엄명의 장수·병종·장비 소유 현황 조사 기록 — 통합 영향 확인.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 군율·침착 통합과 엄명·교화 분리, 비용 및 면역·해제 효과 재결정 기록.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 침착·엄명·교화의 비용과 상태이상·능력치 약화 적용 확정 — 사용자 정정 반영.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 교화의 자기 포함 팔방 범위와 차례 시작 발동 확정 — 사용자 확인 반영.

- 2026-12-12 `result/20261212/traits-discussion/decisions.md`: 백출·고육·선견·괄목상대·명상 현행 유지 결정 기록.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 박학·윤건 특성치를 각각 1,000점으로 기록 — 사용자 결정 반영.
- 2026-12-13 `result/20261213/traits-mana-costs/summary.md`: 병법치 특성 비용 결정 요약 — 날짜별 작업 결과 보존.

- 2026-12-13 `result/20261213/rapid-growth-trait-discount/summary.md`: 괄목상대의 특성치 할인 구현 위치와 손익·경계 조건 검토 — 특성 개편 설계 지원.

- 2026-12-13 `result/20261213/rapid-growth-breakeven/summary.md`: 괄목상대 할인 특성의 구매 횟수·레벨별 손익 계산 — 사용자 설계 판단 지원.
- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 괄목상대 회복 효과 교체 방향과 할인 비용 미확정 상태 기록.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 괄목상대를 1,000점의 다른 특성 학습비 200점 할인 효과로 확정하고 기존 병법치 회복 효과 삭제 기록.
- 2026-12-13 `result/20261213/rapid-growth-decision/summary.md`: 괄목상대의 비용 및 효과 결정 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 신서·지구전·강론의 현행 효과와 비용 유지 확정 — 사용자 선택 기록.
- 2026-12-13 `result/20261213/mana-support-traits/summary.md`: 병법치 회복 특성의 유지 결정 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 의협·도술을 잃은 병력 비례 회복으로 변경하고 의술·물심양면 비용 및 나머지 유지 결정 기록.
- 2026-12-13 `result/20261213/recovery-support-traits/summary.md`: 병력 회복과 지원 특성 논의 결정 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 밀집대형·사세삼공을 아군 1기당 방어·공방 3%의 각 1,000점 단계로 통합 결정 기록.
- 2026-12-13 `result/20261213/formation-guard-trait/summary.md`: 밀집대형 강화 결정 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 기동방어·기동공격을 방어 선행의 기동전술로 통합하는 결정 기록.
- 2026-12-13 `result/20261213/mobile-tactics-trait/summary.md`: 기동전술 통합안과 미결정 비용 기록.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 기동전술의 물리 피해 감소·증가 10% 및 단계별 1,000점 확정.
- 2026-12-13 `result/20261213/mobile-tactics-confirmed/summary.md`: 기동전술 수치와 비용 결정 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 화공·수공·지공·심모·화신 현행 유지 결정 기록.
- 2026-12-13 `result/20261213/strategy-critical-traits/summary.md`: 책략 치명타 특성 유지 결정 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 파진·반전 통합과 귀모 사거리 강화 단계·비용 기록.
- 2026-12-13 `result/20261213/strategy-utility-traits/summary.md`: 책략 운용 특성 결정 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 허실·논변·연환 현행 효과와 비용 유지 결정 기록.
- 2026-12-13 `result/20261213/strategy-utility-maintain/summary.md`: 책략 운용 특성 유지 결정 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 능력치 증가 다섯 특성의 현행 효과 유지 및 병종 특성 제거 결정 기록.
- 2026-12-13 `result/20261213/stat-traits-class-removal/summary.md`: 능력치 증가 특성 개편 결정 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 안하무인과 보복의 강화 수치·비용 및 일반 병사 원본 무력 조사 기록.
- 2026-12-13 `result/20261213/arrogance-reprisal/summary.md`: 장비와 일반 병사의 무력 비교 및 특성 결정 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 집요의 기존 효과와 1,000점 유지 결정 기록.
- 2026-12-13 `result/20261213/tenacity-trait/summary.md`: 집요 특성 유지 결정 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 호운을 2,000점의 첫 퇴각 방지 및 다음 차례까지 피해 방지로 변경 결정 기록.
- 2026-12-13 `result/20261213/fortune-trait/summary.md`: 호운 개편 결정 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 명가 강화 시 최대 병력 +100%, 강화 비용 1,500점 결정 기록.
- 2026-12-13 `result/20261213/noble-house-trait/summary.md`: 명가 강화 결정 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 화덕성군의 현행 효과와 비용 유지 결정 기록.
- 2026-12-13 `result/20261213/fire-star-trait/summary.md`: 화덕성군 현행 유지 결정 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 수영·지형정비·지형 조성·투석의 현행 유지 결정 기록.
- 2026-12-13 `result/20261213/terrain-traits-maintain/summary.md`: 지형 특성 결정 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 탈취 금액과 저장·로드를 거친 전투 보상 집계, 격파·금범적 통합 및 비용 결정 기록.
- 2026-12-13 `result/20261213/plunder-crush-traits/summary.md`: 탈취·병법치 흡수 개편과 미결정 사항 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 탈취 강화 500점과 격파·금범적 통합의 단계 순서 확정.
- 2026-12-13 `result/20261213/plunder-crush-confirmed/summary.md`: 탈취 및 병법치 흡수 단계 결정 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 격파를 퇴각 시 병법치 10 증가, 강화 시 타격마다 5 흡수로 수정 — 사용자 정정 반영.
- 2026-12-13 `result/20261213/crush-mana-revision/summary.md`: 격파의 최신 결정과 미결정 조건 기록.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 격파 강화가 반격과 연속공격 2타를 포함한 물리 명중마다 발동하도록 확정.
- 2026-12-13 `result/20261213/crush-hit-confirmed/summary.md`: 격파 강화 타격 범위 결정 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 문무겸비·다재다능·부관임명·용인술 현행 유지, 부관임명 비용 500점 기록.
- 2026-12-13 `result/20261213/officer-equipment-traits/summary.md`: 장비·부관 운용 특성 결정 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 횡베기·칼날바퀴·횡격·요극 현행 유지 결정 기록.
- 2026-12-13 `result/20261213/multi-target-traits/summary.md`: 다중 대상 공격 특성 유지 결정 요약.

- 2026-12-13 `result/20261213/stance-implementation-check/summary.md`: 타격범위 변경의 책략·상태·전투 처리와 병법서 습득 경로 조사 — 구현 여부 확인.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 타격범위 변경을 찔러·사방 두 단계로 개편하고 비용·범위 피해 비율 확정.
- 2026-12-13 `result/20261213/stance-trait-redesign/summary.md`: 타격범위 변경 특성 개편 결정 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 참격 소유처를 청룡언월도로 조사 기록.
- 2026-12-13 `result/20261213/heavy-blow-ownership/summary.md`: 참격 소유 현황 조사 결과 요약.

- 2026-12-13 `result/20261213/physical-damage-traits/summary.md`: 물리 피해·공격력·타격 배율 관련 현행 특성과 확정 개편안을 분류 — 청룡언월도 특성 검토 지원.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 난전·낙봉·대기병전술·추살 피해율 15%·30%와 청룡언월도 방어관통 부여 기록.
- 2026-12-13 `result/20261213/conditional-damage-and-qinglong/summary.md`: 조건부 피해 및 청룡언월도 개편 결정 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 참격 삭제 및 청룡언월도 관통 1·2단계 부여 결정 기록.
- 2026-12-13 `result/20261213/qinglong-armor-pierce/summary.md`: 청룡언월도 참격 교체 결정 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 관통 단계별 1,000점 및 청룡언월도 강화비 5,000전 확정.
- 2026-12-13 `result/20261213/armor-pierce-cost/summary.md`: 관통 비용 결정 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 회심·책략모방·팔진도 현행 유지 확정.
- 2026-12-13 `result/20261213/special-traits-maintain/summary.md`: 특수 책략 특성 유지 결정 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 응급처치 2단계와 경계·방호 통일 검토 기록.
- 2026-12-13 `result/20261213/first-aid-guard/summary.md`: 응급처치 결정 및 경계·방호 현행 차이 조사 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 경계와 방호를 별도 유지하면서 경계에 동일한 1타 방호 버프를 적용하도록 확정.
- 2026-12-13 `result/20261213/guard-ward-unification/summary.md`: 경계·방호 버프 통일 결정 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 전가·유계의 현행 효과와 비용 유지 확정.
- 2026-12-13 `result/20261213/shift-blame-spell-leech/summary.md`: 전가·유계 결정 요약.

- 2026-12-13 `result/20261213/drain-spell-leech/summary.md`: 심공과 유계의 물리·책략 적용 범위와 회복 기준 조사.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 유계를 책략의 실제 피해 비례 회복으로 바꾸는 결정 기록.
- 2026-12-13 `result/20261213/spell-leech-revision/summary.md`: 유계의 심공 대응 개편 방향 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 유계의 실제 책략 피해 비례 회복 10%·20% 및 단계별 비용 확정.
- 2026-12-13 `result/20261213/spell-leech-confirmed/summary.md`: 유계 강화 단계 결정 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 패기·패도를 사용형·자기 자동의 패기 두 단계로 통합하고 각 1,200점 확정.
- 2026-12-13 `result/20261213/ambition-trait/summary.md`: 패기 통합 결정 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 옥쇄의 회심을 자기 포함 팔방 패기 3,000점 효과로 변경하는 결정 기록.
- 2026-12-13 `result/20261213/imperial-seal-ambition/summary.md`: 옥쇄 효과 변경 결정 및 남은 단계·지속시간 선택 기록.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 옥쇄 팔방 패기를 기존 패기와 별도 특성으로 확정.
- 2026-12-13 `result/20261213/imperial-seal-separate-trait/summary.md`: 옥쇄 별도 특성 결정 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 옥쇄의 팔방 패기 특성 이름을 천명으로 확정.
- 2026-12-13 `result/20261213/heavens-mandate-trait/summary.md`: 천명 명칭 결정 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 천명의 팔방 자동 부여·1턴 지속 확정.
- 2026-12-13 `result/20261213/heavens-mandate-duration/summary.md`: 천명 발동 방식 결정 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 반격피해감소 두 단계 수치·비용과 팔진도 병법치 조사 기록.
- 2026-12-13 `result/20261213/counter-ward-eightfold/summary.md`: 반격피해감소와 팔진도 조사 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 팔진도 병법치 80, 백우선의 백출 1단계 및 반격피해감소의 배율 차감 확정 기록.
- 2026-12-13 `result/20261213/eightfold-white-fan/summary.md`: 팔진도·백우선·반격피해감소 결정 및 백출 단계 확인 사항 정리.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 백출을 병법치 소모 25%·50% 감소 두 단계로 개편하고 백우선이 1단계를 제공하도록 확정.
- 2026-12-13 `result/20261213/baichu-stages/summary.md`: 백출 단계 결정 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 백출 기본·강화 각 1,000점 확정.
- 2026-12-13 `result/20261213/baichu-cost/summary.md`: 백출 비용과 백우선 강화비 결정 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 료래의 현행 효과 및 1,500점 유지 확정.
- 2026-12-13 `result/20261213/liaolai-maintain/summary.md`: 료래 유지 결정 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 풍채 유지, 콩주머니의 회복량 50% 강화·물심양면 중복 적용 결정 기록.
- 2026-12-13 `result/20261213/bean-pouch-upgrade/summary.md`: 풍채·콩주머니 특성 결정 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 콩주머니 강화 비용을 1,000점으로 정정.
- 2026-12-13 `result/20261213/bean-pouch-upgrade-cost/summary.md`: 콩주머니 강화 비용 정정 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 콩주머니 강화와 물심양면의 회복 증가율을 합산하기로 확정.
- 2026-12-13 `result/20261213/bean-recovery-stack/summary.md`: 콩 회복량 합산 계산 기록.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 봉책사격·유성을 봉책 공격·봉격 공격으로 개명하고 나머지 현행 유지 기록.
- 2026-12-13 `result/20261213/seal-attack-names/summary.md`: 봉책·봉격 공격 특성 명칭 결정 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 대각공격의 강화 없음 확정.
- 2026-12-13 `result/20261213/diagonal-trait/summary.md`: 대각공격 결정 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 양유기의 활 백보천양 유지 및 사거리 +1로 변경 결정 기록.
- 2026-12-13 `result/20261213/hundred-paces-bow/summary.md`: 백보천양 특성 결정 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 백보천양과 저격의 사거리 증가 합산 확정.
- 2026-12-13 `result/20261213/hundred-paces-stacking/summary.md`: 백보천양·저격 합산 결정 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 선봉·중갑·학창을 각각 기합·대비·집중 2단계로 교체하는 결정 기록.
- 2026-12-13 `result/20261213/auto-buffs-tier-two/summary.md`: 자기 자동 강화 통합과 선봉 병법서의 미결정 사항 기록.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 모든 병법서는 특성 1단계만 판매하고 선봉 병법서를 기합 1단계로 교체하는 원칙 확정.
- 2026-12-13 `result/20261213/manual-base-only/summary.md`: 병법서 기본 단계 판매 결정 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 괄목상대 할인을 기본 특성과 모든 강화 단계 구매에 적용하도록 확정.
- 2026-12-13 `result/20261213/rapid-growth-upgrade-discount/summary.md`: 괄목상대 강화 단계 할인 결정 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 괄목상대 할인 후 최소 구매 비용 100점 확정.
- 2026-12-13 `result/20261213/rapid-growth-minimum/summary.md`: 할인 최소 비용 결정 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 괄목상대 할인은 습득한 장수 자신에게만 적용하도록 확정.
- 2026-12-13 `result/20261213/rapid-growth-self-only/summary.md`: 괄목상대 할인 적용 범위 결정 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 격파 강화의 병법치 흡수량을 상대 보유량 이내로 제한.
- 2026-12-13 `result/20261213/crush-absorb-cap/summary.md`: 격파 흡수 한도 결정 요약.

- 2026-12-13 `result/20261212/traits-discussion/decisions.md`: 강화 연장을 진형 버프에도 적용하고 중복 질문을 피하는 논의 원칙 기록.
- 2026-12-13 `result/20261213/buff-extension-formations/summary.md`: 진형 버프 지속 증가 결정과 논의 방식 수정 요약.

- 2026-12-13 `idea/traits_reform_consolidated.md`: 지금까지의 특성·강화·책략·장비 개편 결정을 최신 정정 기준으로 통합하고 미결 사항과 현행 특성 224개를 정리 — 전체 기획 검토 및 후속 구현 기준 마련.
- 2026-12-13 `result/20261213/traits-reform-consolidated/summary.md`: 특성 개편 통합 문서 작업 요약.

- 2026-12-13 `result/20261213/traits-before-after/index.html`: 현행 특성과 확정·미결 개편안을 항목별 전후 비교하는 검색·분류 HTML 작성 — 기획 비교와 의사결정 지원.
- 2026-12-13 `result/20261213/traits-before-after/build.py`: 통합 기획 문서와 현행 데이터를 비교 HTML로 변환 — 전후 비교 근거 추적.

- 2026-12-13 `result/20261213/class-officer-before-after/index.html`: 병종·장수의 현행 풀과 고유 특성, 개편 영향 및 미결정 배정을 비교하는 검색 HTML 추가 — 특성 개편의 배정 영향 검토.
- 2026-12-13 `result/20261213/class-officer-before-after/build.py`: 현행 병종·장수 데이터와 기획 결정을 비교 페이지로 변환 — 영향 및 이전 검토 추적.
- 2026-12-13 `result/20261213/class-officer-before-after/summary.md`: 병종·장수 비교 작업 결과 요약.
- 2026-12-13 `result/20261213/traits-before-after/index.html`·`build.py`: 병종·장수 비교 페이지 연결 추가 — 비교 화면 간 탐색 지원.

- 2026-12-13 `idea/classes_officers_reform_comparison.md`: 병종별 학습·NPC 계획과 장수별 고유 학습·NPC 계획을 개편 영향과 비교하는 Markdown 작성 — 병종·장수 수정안 검토 지원.
- 2026-12-13 `result/20261213/class-officer-before-after-md/build_md.py`: 현행 데이터와 기획 대응에서 병종·장수 비교 Markdown 생성 — HTML과 동등한 비교 기록 유지.
- 2026-12-13 `result/20261213/class-officer-before-after-md/summary.md`: 병종·장수 전후 Markdown 작업 요약.

- 2026-12-13 `result/20261213/class-officer-before-after/index.html`: 특성 개편 비교를 개요·특성·병종의 세 탭으로 단순화하고 전후 표·강화 칩·상시 메모판을 제공 — 사용자 검토와 수정 의견 기록 지원.
- 2026-12-13 `result/20261213/traits-review-redesign/build.py`: 결정 기록과 현행 특성·병종 데이터에서 단순 비교 화면 생성 — 224개 특성 분류 및 미확정 병종 배정 구분.
- 2026-12-13 `result/20261213/traits-review-redesign/test_ui.js`: 탭·메모 자동 저장·검색 동작을 DOM 모의 환경에서 검증.
- 2026-12-13 `result/20261213/traits-review-redesign/design.md`·`summary.md`: 화면 구성·메모 저장 방식과 검증 범위 기록.

- 2026-12-13 `result/20261213/phone-traits-review/server.py`: 특성 개편 검토 화면과 연결된 기획 문서만 Wi-Fi에서 제공하는 Python HTTP 서버 작성 — 휴대폰 검토 지원.
- 2026-12-13 `result/20261213/phone-traits-review/summary.md`: 서버 접속 주소와 검증 결과 기록.

- 2026-12-13 `result/20261213/traits-review-redesign/build.py`·`result/20261213/class-officer-before-after/index.html`: 대각공격을 변화됨에서 그대로로 이동 — 현행과 개편안의 효과·비용이 모두 700점으로 같음.
- 2026-12-13 `result/20261213/diagonal-category-fix/summary.md`: 대각공격 분류 오류 수정 기록.

- 2026-12-13 `idea/full_traits_classes_officers_reform.md`: 특성·강화·책략과 병종·장수 전후 비교를 하나의 전체 개편안으로 통합 — 한 파일에서 전체 기획 검토.
- 2026-12-13 `result/20261213/full-reform-plan/summary.md`: 전체 개편안 통합 작업 요약.

- 2026-12-13 `idea/full_traits_classes_officers_reform.md`: 출현·중복 규칙, 강화 병종 조건 초안, 범위사격(사방격) 통합, 신규·변경 책략 병법치 및 판정 공식 확정 반영.
- 2026-12-13 `result/20261213/traits-reform-review/index.html`: 개요·특성 변화(강화로 묶임/변화됨/그대로)·병종 변화와 우측 고정 메모칸을 포함한 검토용 HTML 대시보드 생성.
- 2026-12-13 `idea/full_traits_classes_officers_reform.md`·`result/20261213/traits-reform-review/index.html`: 개전 특성치 1,000/1,000 조정 및 56개 특성 단계의 병종 요구등급 반영, 병종 계통/장수 편집기·요구등급 실시간 연동 추가.
- 2026-12-13 `idea/full_traits_classes_officers_reform.md`·`result/20261213/traits-reform-review/index.html`: 구휼/화·수·지계 강화 삭제 및 구휼지원(종사)·책략지원(책사) 신설, 밀집대형 요구등급 조정 및 13개 병종 풀 변경 반영.
- 2026-12-13 `idea/full_traits_classes_officers_reform.md`·`result/20261213/traits-reform-review/index.html`: 신속→속공 개명, 대비(18)·찔러공격(24)·난사(60)·기민/고양(20)·강진/분발(30)·화/수/지룡·폭염/해일/거암(48)·혼란/대혼란(32/48) 병법치 및 사거리 확장(+2) 반영.

- 2026-12-13 `assets/scenario/hero/story30v.json`·`story31v.json`·`story38v.json`·`assets/scenes/ch31v.json`·`ch38v.json`: 최종전 불참 장수인 장임(`30V`)·왕평(`31V`)의 플레이어블 `join` 제거(NPC 우군 유지) 및 오의 `join`을 `38V`에서 `31V` 성도 입성 직후로 이동 — 가상 루트 후반부 4군단 분할과 합류 시점 핍진성 정비.
- 2026-12-13 `assets/scenario/hero/stage28v.json`~`stage40v.json`: 4군단(본군 16명 / 형주군 8명 / 상용군 3명 / 익주군 2명) 기준으로 `Excluded` 전면 통일, `B30V~B34V` 맹달 누락 보정, `B35V` 미방 강릉 잔류 예외 유지, 가상 루트 미합류 잔재 ID(`오란·뇌동·비위`) 제거.
- 2026-12-13 `assets/scenario/hero/explore37v_jiangling.json`·`explore38v_xiangyang.json`·`explore39v_camp.json`·`explore39v_jiangling.json`·`explore40v_xiangyang.json`: 비플레이어블 전환된 장임·왕평의 `Whereabouts` 제거, `explore37v` 오의 추가, 이엄·맹달·오의(양양 구원 후 형주군 합류→`B40V` 북상), 곽준·미축·이적·마속(본군) 문구 통일.
- 2026-12-13 `result/20261213/virtual-army-split-plan/summary.md`: 4군단 분할 적용 내역과 `make test-design`·`rule` 캘리브레이션 검증 결과 기록.
- 2026-12-13 `result/20261213/traits-reform-review/index.html`: 박학·윤건, 일기당천·일신시담, 진형·약화·지형보조 등 묶여있던 칩 개별 분리 및 친위대·8명 장수(관우·간옹·여포·손건·심배·원술·조조·장료) 개편 기본값 반영.
- 2026-12-13 `result/20261213/traits-reform-review/index.html`: 7. 병법치순 탭 추가 및 주준·서영·조인 외 34명 장수 고유특성 개편 기본값 반영.
- 2026-12-13 `idea/traits_classes_officers_reform_final.md`·`result/20261213/traits-reform-review/final_reform_spec.md`: 특성·병법·병종·장수(189명) 개편 최종 확정안을 단일 마크다운 문서로 통합 정리.
- 2026-12-13 `tools/build_reform_data.py`·`assets/data_reform/*.json`: 확정 개편안(특성 261·병법 75·병종 33·장수 189·장비 65·아이템 36)을 현행 `assets/data/`와 분리된 오버레이 데이터셋으로 생성 — 현행 보존 및 메뉴 전환 지원.
- 2026-12-13 `internal/content/vocab.go`·`content.go`·`ruleset.go`·`randomize.go`·`ruleset_test.go`: `ForRuleSet("reform")` 로더, 다단계 `Group`/`Stage`/`MinClassTier`/`ClassOnly` 메타데이터, 랜덤 모드 1500~3000 밴드 통합 및 2단 이상 제외 구현.
- 2026-12-13 `internal/core/types.go`·`engine.go`·`read_cache.go`·`growth.go`·`rules.go`·`combat.go`·`waypoint.go`·`api.go`·`reform_test.go`·`internal/session/session.go`: 그룹 최상위 1개 적용, `Prep` 준비병법(이동·공격 유지)·1회성 버프 소모, `accessory2` 2슬롯 및 동일 장신구 중복 방지, 대장간 `upgrade_equip`, 괄목상대 할인, 비치사 중독·사기 기반 책략 명중·호운 무적·탈취 승리 정산 등 개편안 전투/책략 규칙 일체 구현.
- 2026-12-13 `internal/gui/game.go`·`waypoints.go`·`windows.go`·`trait_icon.go`·`trait_catalog.go`·`ui_kit.go`·`unit_window.go`·`officer_cards.go`·`hud.go`·`equipment_window.go`·`officer_window.go`·`party.go`·`events.go`·`uidemo_reform.go`·`reform_ui_test.go`·`cmd/srpg-cli/main.go`: 난이도 창 `특성 체계: 현행/강화안` 토글, 분류색 유지 + 1/2/3단 테두리·점 기반 1칩 특성표, 전투맵 2열 상세정보(`Prep:` 제거·클릭 팝업) 및 `brief` 강화 테두리, 4슬롯 장비창·대장간 강화 버튼, CLI `-ruleset` 옵션 구현 및 캡처 검증.
- 2026-12-13 `result/20261213/traits-reform-impl/summary.md`: 강화안 전체 구현 요약, `_uidemo-vm` 6종 캡처 검수, 테스트 결과 및 자율 결정 사항·후보·이유 기록.
- 2026-12-13 `result/20261213/trait-ui-redesign/render_mockups.py`·`option_a_lacquer_gold.png`·`option_b_jewel_enamel.png`·`option_c_obsidian_tactical.png`·`summary.md`: 특성치별 프레임 화려함 차등 + 1/2/3단 글씨 효과(흰색 / 흰테 검은글씨 / 흑테 발광금빛) 기반 06 Battle Brief 및 05 전투맵 특성 모달 3종 PNG 시안 제작.
- 2026-12-13 `internal/gui/windows.go`·`reform_ui_test.go`·`uidemo_reform.go`: 특성 체계(`현행/강화안`) 선택을 디버그 모드(`g.Debug`)의 새 게임 난이도 창 전용으로 제한 — 일반 모드 및 게임 도중 전환 차단.
- 2026-12-13 `tools/build_reform_data.py`·`assets/data_reform/equipment.json`·`shops.json`·`skills.json`·`internal/content/explore.go`·`internal/core/combat.go`·`engine.go`·`reform_test.go`: 강화 가능 장비 9종(10단계) 전체 자동 연결, 대장간 `Smith: true` 플래그, `stance_cross_30` 파진 해제·`FxRangedSlow` 약화연장·`extend_range` `Coeff=2` 보정.
- 2026-12-13 `internal/gui/shop.go`·`equipment_window.go`·`trait_icon.go`·`ui_kit.go`·`hud.go`·`windows.go`·`uidemo_reform.go`: 탐험 대장간 「장비 강화」 탭 정식 구현(장비창 임시 강화 버튼 제거), 칩·상세정보·Brief 테두리 기존 디자인 원복 및 1단(특성색)·2단(특성색+흰 테두리)·3단(특성색 테두리+밝은 황금색) 글씨 표현 적용.
- 2026-12-13 `internal/gui/trait_icon.go`·`windows.go`·`ui_kit.go`·`shop.go`·`equipment_window.go`·`uidemo_reform.go`: 텍스트 특수문자(`▲`·`▶`·`→`)를 벡터 GUI 도형·네이티브 배지로 전면 교체하고, 전투맵 특성 모달과 특성표 하단 카드를 "현재 단계 1개만 표시 + 마우스 오버 단계 버튼으로 다른 단계 미리보기" 구조로 개편.
- 2026-12-13 `internal/gui/shop.go`·`trait_icon.go`·`ui_kit.go`·`hud.go`·`windows.go`: 대장간 강화 테이블의 중복 `강화 결과` 칼럼을 `강화 특성`(예: `집중 3단계`)으로 교체하고, 1·2·3단 칩·모달·Brief를 게임 원톤(직각 프레임 + 옻칠/청은/주홍금박 + 사각 픽셀 단계 점)으로 룩앤필 통일.
- 2026-12-13 `tools/doteditor/tools/mounted_kits/royal_guard.py`·`heroes.py`·`tools/doteditor/units/{zhaoyun_royal,caocao,caocao_sword,yuanshao}.yaml`·`assets/sprites/{zhaoyun_royal,caocao,caocao_sword,yuanshao}.spr`·`internal/sprite/testdata/units/{zhaoyun_royal,caocao,caocao_sword,yuanshao}.png`: `royal_armour`의 친위대 투구 장식 제거를 고정 월드 Z 높이(`> 2.45`) 필터 대신 `rider_armour(p, crest=False)` 파라미터로 교체하고, 상체를 숙이는 `exhausted` f1·f3에서 투구 장식이 누출되던 4종 스프라이트의 `exhausted` 프레임을 재생성·빌드·골든 PNG 갱신 — 조운 친위대 등 탈진 모션에서 파란 투구 장식이 창끝·투구 위로 깜빡이던 결함 제거.
- 2026-12-13 `result/20261213/app-icon-liubei-tile/`: 초원 타일 + 장면맵 단면(흙·암반) 위에 유비(SW 대기)가 선 앱 아이콘 시안 생성 — 아이콘 교체 전 확인용(`app_icon.png`는 아직 미교체).
- 2026-12-13 `result/20261213/app-icon-liubei-tile/{make,fix}.py`: 아이콘 시안 v2 — 아이콘용 유비 프레임에서 굽은 다리를 곧게 세운 두 다리로, 턱수염을 뺨+턱끝 수염으로 다시 찍음(게임 `liubei.spr`는 변경 없음), 풀 질감 단순화 — 어색한 다리·수염 수정.
- 2026-12-13 `ver5/tools/doteditor/tools/grid3d.py`·`heroes/liubei_light_infantry/grid/idle/SW-*.txt`·`result/20261213/app-icon-liubei-tile/light.py`: 유비 쌍검 경보병(`HERO_KITS[("liubei","light")]`, 방패 없음) 3D Pass 1을 SW 대기만 렌더하고, 칼이 뭉개져 아이콘용은 기존 유비 도트에 경보병 장구(가죽 어깨끈·허리띠·정강이 감개·장화)와 곧은 다리를 손도트로 얹어 v3 시안 생성 — 유비를 경보병 차림으로 아이콘화(units yaml·.spr는 미변경).
- 2026-12-13 `ver5/tools/doteditor/heroes/liubei_light_infantry/grid/idle/SW-0.txt`: 3D Pass 1을 비전투 유비(`liubei_noncombat` SW 대기) 기반 손도트로 교체 — 곧은 두 다리·가죽 허리띠(금 버클)·정강이 감개 추가, 얼굴·염소수염은 비전투 그대로. 아이콘 v4 시안용(units yaml·.spr 미변경, 3D Pass 1 원본은 result/.../pass1/).
- 2026-12-13 `ver5/tools/doteditor/heroes/liubei_light_infantry/grid/idle/SW-0.txt`: 쌍검 유비 도트(SW 대기)에 비전투 유비의 머리·염소수염을 이식하고 곧은 다리·가죽 어깨끈·허리띠·정강이 감개를 손도트 — 비전투 조형 기반 경보병 유비, 아이콘 v5 시안(units yaml·.spr 미변경).
- 2026-12-13 `result/20261213/app-icon-liubei-tile/liubei_light_3d/`·`app_icon_liubei_tile_v6.png`: `class-sprite-3d` 파이프라인으로 비전투 유비 조형(`liubei_noncombat`) 근간의 경보병 쌍검 유비를 3D 모델링→4x 슈퍼샘플(Pass 1)→아스키 수동 도트 수정(Pass 2·3)으로 새로 제작하고 초원 타일+장면맵 단면 위에 합성한 아이콘 시안 v6 생성 — 잘린 염소수염·기괴한 팔·굽은 다리 전면 해결(`app_icon.png`·`.spr`는 승인 전 미교체).
- 2026-12-13 `result/20261213/app-icon-liubei-tile/liubei_light_3d/liubei_v7_3d.py`·`refine_v7_pass2.py`·`app_icon_liubei_tile_v7.png`: v6의 고개 치우침과 기괴한 왼팔 자세를 전면 폐기하고, 3/4 SW 시선에 맞춘 정중앙 염소수염 머리 + 오른손 발도(한검)·왼손 허리 검집 짚은 자연스러운 무장 자세로 3D 재모델링 및 Pass 2 수동 도트 수정한 아이콘 시안 v7 생성(`app_icon.png`·`.spr`는 승인 전 미교체).
- 2026-12-13 `assets/graphics/maps/S_zhuo.json`·`assets/scenario/hero/explore01.json`·`explore02.json`·`assets/scenes/ch01.json`·`ch02.json`·`assets/towns/tour2.json`·`internal/gui/scene_exit_pace_test.go`: 탁군 성 안(`S_zhuo`) 장면맵을 15×13(54×50 소타일)에서 20×17(66×60 소타일)로 확장해 동서·남북 대로를 3소타일, 보조 거리를 2소타일로 넓히고 모든 건물·담장·시장 노점 사이에 2~4타일 이상의 여유 간격을 확보. `explore01`·`explore02` 출구·사인·NPC를 대사 맥락(성문 위쪽 간옹, 관청 앞 관병, 시장 노점 장꾼, 우물·큰길 백성/노인, 주점·대장간 앞 인물)에 맞춰 재배치하고, `c01-e-notice` 백성·아낙의 대장간 굴뚝 겹침을 방문 앞 거리로 수정 — 도시 장면맵 과밀 해소 시범 적용(`result/20261213/zhuo-scene-map-widen/`).
- 2026-12-13 `docs/story/virtual-army-split.md`·`docs/story/README.md`: 가상모드 후반부(`B28V~B40V`) 4군단 분할 및 장수 행적 정리도(편성표·4레인 흐름도·스테이지별 출진/미출전 기준표) 문서화 및 목차 등록.
- 2026-12-13 `tools/scene_maps/widen_town.py`·`assets/graphics/maps/{S_xindu,S_beihai,S_xiaopei}.json`·`assets/scenario/hero/explore{09,11,12,13,15}.json`·`assets/scenes/ch{09,13,23}.json`: 직교 도로형 성·도시 장면맵을 강체 클러스터 기반 안전 절개선(safe seam) 삽입으로 자동 확장하고 탐험·장면 좌표 및 이상탐지 리포트를 생성하는 `widen_town.py`를 작성해 `S_xindu`·`S_beihai`·`S_xiaopei` 3개 성에 시범 적용, LLM 후처리로 나무/노점 가림 NPC 2건(`explore09` 간옹, `explore12` 공융) 보정(`result/20261213/widen-towns-pilot/report.md`).
- 2026-12-14 `tools/scene_maps/widen_town.py`·`assets/graphics/maps/{S_pingyuan,S_runan,S_xuzhou_town,S_xiapi,S_xinye,S_xiangyang,S_jiangling,S_ye}.json`·연동 `explore*.json`·`scenes/ch*.json`·`internal/scenemap/check_test.go`: 나머지 직교 도로형 성벽 도시 8곳에 `widen_town.py` 일괄 적용, 강/운하(`~`) 연속성 유지 로직 보강 및 평원·양양·강릉 물 타일 복구, 전방 가림 NPC 19건 자동 보정 및 `make test-design` 전체 통과(`result/20261214/widen-towns-batch/report.md`).
- 2026-12-14 `tools/scene_maps/widen_town.py`·`assets/graphics/maps/{S_luoyang,S_xudu}.json`·`assets/scenario/hero/explore{03,17}.json`·`assets/scenes/ch17.json`: 물체 기반 궁벽(`pwall_u`·`palace_gate`) 강체 묶기 및 절개선 구간 `pwall_u` 자동 보간을 `widen_town.py`에 추가하고 낙양(`S_luoyang`)·허도(`S_xudu`) 확장 및 연동 탐험·장면 리매핑(`result/20261214/widen-luoyang-xudu/report.md`).
- 2026-12-14 `tools/scene_maps/widen_town.py`·`assets/graphics/maps/S_chengdu.json`·`assets/scenario/hero/explore{31v,34r}_chengdu.json`·`assets/scenes/ch{33r,34r,35r}.json`: `widen_town.py`가 성벽 밖 배경 산(`sc_mtn_*`)에 막히지 않도록 보완하고 성도(`S_chengdu`)를 48×40→49×46으로 확장 및 연동 탐험·장면 리매핑(`result/20261214/widen-chengdu/report.md`).
- 2026-12-14 `tools/scene_maps/tidy_fields.py`·`tools/scene_maps/widen_town.py`·밭 포함 장면맵 14종(`S_dangyang_village`, `S_dangyang_village_buried`, `S_xuzhou_ruin`, `S_moling_manor_raid`, `S_vil_peace`, `S_xuzhou_gate`, `S_xinye_town`, `S_xuzhou_town`, `S_danyang_village`, `S_runan`, `S_xiaopei`, `S_road_town`, `S_beihai`, `S_xindu`): 흩어지거나 겹쳐 있던 밭을 5소타일 정격자(바둑판) + 반듯한 1칸 밭길(`d`)로 정비하고 농지 수를 대폭 확장(건물·성벽·NPC·장면 경로 회피, `make test-design` 통과, `result/20261214/tidy-farm-fields/report.md`).
- 2026-12-14 `assets/graphics/maps/S_vil_peace.json`: 작은 민가 하나인 맵 성격에 맞춰 숲 속까지 늘렸던 밭(18개)을 되돌리고, 집 앞 원래 자리에만 깔끔한 3×2 바둑판 6필지 + 반듯한 밭길로 정리(`result/20261214/tidy-farm-fields/S_vil_peace_compare.jpg`).
- 2026-12-14 `.agents/skills/scenario-plan/SKILL.md`: 구현 전 기획 합의 단계에 타일맵 기반 턴별 전술 얼개 애니메이션 MP4 제작(1280×720, 30fps, 이동·기믹·대사 포함), 프레임 검수, `gdrive` 업로드 및 드라이브 링크 공유 절차(4-2항·5항) 추가 — 정적 SVG만으로 파악하기 어려운 턴별 전개·기믹·대사 호흡을 사전 검증하기 위함(`result/20261214/36r-plan/36r_tactical_anim.mp4`).
- 2026-12-14 `tools/mapgen/layouts/hero/map36r.txt`·`assets/scenario/hero/maps/map36r.json`·`story36r.json`·`story35r.json`·`scenario.json`·`explore36r_yangping.json`·`stage36r.json`·`assets/scenes/ch36r.json`: 연의모드 36r 「양평관 · 한수 방어전 · 계륵」 신규 구현 — 한수(서→동) 3개 여울을 사이에 둔 순수 10턴 대영채 방어전(3파 34기 공세, 마초↔허저 일기토, 영채 무침입 보조목표→진법서, 10턴 사수 시 조조의 안정적 계륵 철수), 성도 빈 창고·한중왕 즉위·37r 번성 예고까지 연결, `rule` AI `hard` 기준 `+7`(Lv61, 4/5, 10.8턴, 목표 등급 상) 캘리브레이션 달성(`result/20261214/36r-impl/report.md`).
- 2026-12-14 `tools/mapgen/layouts/hero/map36r.txt`·`assets/scenario/hero/maps/map36r.json`·`assets/scenario/hero/stage36r.json`: 연의 36r `B36R`을 북안 3대 조조 진영(서쪽 장합·서황 10기 + 중앙 조조·허저·조홍 14기 + 동쪽 곽회·조휴 10기 = 34기 전원 1턴 초기 배치, 증원 `spawn` 제거 후 4·6턴 대기 출격) 및 남안 삼면 포위 유도 지형(서·동 대로 + 강변 숲·바위 차단 + `march` `GoalArea` 21/22 → `assault` 전환 + 아군 3면 분산 배치)으로 개편하고 `rule` AI `hard` 기준 `+8`(Lv62, 4/5, 10.8턴, 상 등급) 재캘리브레이션 완료(`result/20261214/36r-impl/report.md`).
- 2026-12-14 `tools/mapgen/layouts/hero/map36r.txt`·`assets/scenario/hero/maps/map36r.json`·`assets/scenario/hero/stage36r.json`·`.agents/skills/scenario-impl/SKILL.md`·`.claude/skills/battle-map/SKILL.md`: `B36R` 전투맵의 직각 지형을 비정형 산세·자연 곡선 한수·굽은 도로로 전면 자연화하고, 기병 페널티(`d--` Factor 0.9/Cost 2)를 유발하던 진영 바닥 황무지를 초원(`g--`, Factor 1.05/Cost 1)+도로(`l--`)로 교체했으며 유비 대영채 북·서·동 3개 입구 살짝 안쪽에 주둔지(`lk-`, Factor 1.1+회복)를 배치해 `rule` AI `hard` 기준 `+7`(Lv61, 5/5, 11.0턴) 달성. 자연 지형화 및 `terrain.json` 병종별 지형 보정 사전 확인 원칙을 `scenario-impl`·`battle-map` 스킬에 공통 규칙으로 반영(`result/20261214/36r-impl/report.md`).
- 2026-12-14 `internal/ai/rush.go`·`internal/autoplay/prep.go`·`internal/autoplay/calibrate.go`·`cmd/_autoplay/main.go`: `ai.RushAct`·`autoplay.RushPlayer`를 추가해 `_autoplay`(`run`·`calibrate`)에서 `-player rush`를 지원하고, `CalibrateOptions`에 콤마 구분 `Stage` 목록 및 `Stages` 개수 제한을 추가 — `rush` AI로 4개 난이도(`casual`·`easy`·`normal`·`hard`) B01~B10 80% 승률 밸런스 기준 레벨 측정(`result/20261214/rush-difficulty-balance-b01-b10/README.md`).
- 2026-12-14 `assets/data/game.json`·`internal/content/officer_traits_data_test.go`: `casual`(쉬움) 난이도의 아군 피해 배율(`DealtPct`)을 `120` → `140`, 아군 피격 배율(`TakenPct`)을 `80` → `60`으로 조정 — `rush` AI 기준 B07·B09 패배를 해소하고 실제 캠페인 B01~B10 5/5 전원 완주(첫 시도 승률 49/50) 달성(`result/20261214/casual-damage-140-60/README.md`).
- 2026-12-14 `assets/data/game.json`·`internal/content/officer_traits_data_test.go`: `casual`(쉬움)·`easy`(일반)의 아군 피해 강화(`DealtPct`)를 제거(100%)하고 피격 경감(`TakenPct`)만 `casual` 60%·`easy` 80%(나머지 100%)로 통일 — 아군 화력 과다로 인한 초반 성장 저하를 완화하면서도 `casual` 5/5 B10 완주·전 시드 보조목표 6/6 및 `easy` B07·B09 오프셋 개선(`+3 → +2`) 확인(`result/20261214/taken-only-60-80/README.md`).
- 2026-12-14 `assets/scenario/hero/story34v.json`·`story36r.json`·`assets/scenes/ch34v.json`·`ch36r.json`: 한중왕 즉위식의 역사 연호(`건안 이십사년`)·사전식 표현(`사단 제단`) 및 장비 호칭(`형님`→`형`)을 정리하고, 가상(`34v`: 미합류 마초·마대·유파 및 형주 잔류 마량 제거 → 방통·장임·곽준·마속·진진 배치 및 방통 대사 추가)과 연의(`36r`: 엄안 추가, 복붙 버그 `"c34v-altar"` 비트 키→`"c36r-altar"` 교정)의 구성원 차이를 반영(`internal/scenes`·`internal/scenegraph` 통과, `result/20261214/hanzhong-king-coronation-drafts/index.html`).
- 2026-12-15 `assets/scenario/hero/stage35v.json`·`story35v.json`·`explore35v_xiangyang.json`·`assets/scenes/ch35v.json`: 가상모드 세계선 정합성(서량 건재·적벽 부재)을 위해 `B35V` 번성 수전에서 방덕·기병 선봉 및 일기토를 제거하고 **채모·장윤의 조조 형주 수군(`cao-navy`)**으로 개편, `rule` AI `hard` 기준 `+4`(Lv56, 4/5, 17.4턴, 중 등급) 캘리브레이션 달성(`result/20261215/37r-impl/report.md`).
- 2026-12-15 `assets/scenario/hero/stage30r.json`~`stage36r.json`·`explore30r_jiangling.json`~`explore36r_yangping.json`·`story30r.json`·`assets/scenes/ch36r.json`: 연의모드 `마량·장완·번궁`을 형주(관우 휘하) 잔류로 통일(`Excluded`·`Whereabouts`·`story30r` 대사·`ch36r` 대단장 마량→마속 교체) — 연의 `37r` 형주 6인 편성 및 전후 바둑 장면 정합성 확보.
- 2026-12-15 `assets/scenario/hero/story37r.json`·`explore37r_fancheng.json`·`stage37r.json`·`assets/scenes/ch37r.json`·`scenario.json`·`story36r.json`: 연의모드 `37r` 「번성 전투 · 칠군 수몰」 신규 구현 — 강릉 관청(한중왕·전장군 인수 + 미방 군량 경고) → 번성 북쪽 우금 진영(방덕 관 결의) → 번성 남쪽 진영 탐험(`S_fancheng_camp`) → `B37R` 번성 전투(장맛비 자연 범람 1턴 침수 `map35v` 공용, 형주 6인 `관우·관평·주창·마량·장완·번궁` 수군 출진, 우금·방덕 칠군 & 관우↔방덕 일기토 `b37r-guanyu-pangde` 이식) → 전후 서주 번아의 괄골요독(마량 바둑) & 동오 우번의 미방 회유·강릉 개문까지 구현, `rule` AI `hard` 기준 `+2`(Lv57, 4/5, 17.2턴, 중 등급) 캘리브레이션 달성(`result/20261215/37r-impl/report.md`).
- 2026-12-15 `tools/mapgen/layouts/hero/map35v.txt`·`assets/scenario/hero/maps/map35v.json`·`stage35v.json`·`stage37r.json`: 번성 공용 전장(`map35v`)을 `34×28` → `26×22`로 축소하고 격자 줄무늬 침수를 자연 곡선 범람원으로 정비했으며, 번성 성안에 성내 가옥(`iv-`)·관청(`io-`)·십자 석판 도로·남서 일부 침수 흔적 및 외곽 구릉·촌락·숲을 채워 시각 밀도를 개선함(`result/20261215/37r-impl/b35v_map_26x22.png`). `B35V`·`B37R` 좌표를 이전하고 난이도를 **하 (`-2 ~ +1`)** 등급(`rule` AI · `hard`)으로 재캘리브레이션(`B35V` `+1` Lv53 4/5, `B37R` 하 등급).
- 2026-12-15 `assets/data_reform/items.json`·`assets/data_reform/traits.json`: 허도 도구점(`xudu`) 판매 병법서를 `허실`(`feint`) → `문무겸비`(`civil_martial`, 10,000전)로, 낙양 도구점(`luoyang`) 판매 병법서를 `집중`(`focus`) → `속공`(`swiftness`, 7,000전)으로 교체하고, `백보천양`(`hundred_paces`) 특성치를 `1000` → `700`으로 조정 — 도시별 병법서 구성 및 원거리 특성 비용 밸런스 조정(`result/20261215/manual-shop-and-hundred-paces-adjust/README.md`).
- 2026-12-15 `internal/gui/command.go`·`internal/gui/game.go`·`internal/gui/view.go`·`internal/gui/portrait_battle.go`·`internal/gui/move_cancel_test.go`: 이동 가능 칸(이동 명령 `orderMarks` 및 범위 미리보기 `rangeMarks`) 색상을 병종 지형 보정(`Engine.Terrain` `Factor`) 6단계(<80 빨강·<90 주황·<100 노랑·<110 연두·<120 초록·≥120 파랑)로 표시하고, 준비병법(`Skill.Prep`)을 엔진 수정 없이 `order.sandbox`의 `pending` 스택으로 처리해 선택 유지 및 1단계씩 취소(취소 시 `ui-back` 효과음 재생)를 지원(`result/20261215/terrain-move-color-and-prep-undo/summary.md`).
- 2026-12-15 `docs/story/_draft_romance_gaoshun_branch.md`·`docs/story/README.md`: 연의모드에서 `고순 생존` + `관우·미방 화해` 달성 시 `37r` 번성 이후 갈라지는 제3분기 가안(반준·사인 등 형주 인사 불참에 따른 미방 전사·관우 익주 후퇴 → 제갈량 각성·조비 밀약 → 한수 안개 기습전 → 육손·손권 처단 시나리오·제갈근 자결 → 오 내분·강동 전투 및 강화 → 조창 낙양 점거·조인 중재 중 급사·사마의 조창 토벌 → 마초 양주·장안 및 유비 번성 북벌 → 허도 평원 정면 결전)을 정리하고 스토리 길잡이에 링크(`result/20261215/romance-gaoshun-branch-draft/summary.md`).
- 2026-12-15 `docs/story/_draft_romance_gaoshun_branch.md`·`docs/story/README.md`: 연의모드 고순 생존 분기 가안을 입촉(30장) 방통의 빠른 길(패도의 길·발권)/느린 길(중도) 2단계 분기로 개정 — 형주 인사 지원+미방 분투 둘 다 있어야 관우 생존 규칙 확립, 패도의 길은 방통·관우·장비(복수 않는 유비에 실망) 모두 사망 후 유비가 인내해 위 동맹·한수 기습·강동 강화·허도 평원 정면 결전으로 쓸쓸히 천하를 쥐는 구도로, 중도는 장비만 생존해 백제성 유비 사망 후 홀로 남는 엔딩으로 정리(`result/20261215/romance-gaoshun-branch-draft/summary.md`).

## 2026-12-15 초원 민가 시안
- tools/spritetool/assets/ver5-sites/grass-house.png: B01의 village_3 자리에 64×45 단일 초가집을 시험 렌더링 — 흙판을 없애 초원이 처마 밑까지 이어지도록 확인. 배포용 그림은 유지.

- 2026-12-15 `internal/content/content.go`·`internal/core/engine.go`·`internal/gui/windows.go`: `Stage.ContinueOnDefeat` 지원 추가 — `38r` 맥성 탈출전에서 관우가 전투 중 퇴각해도 게임 오버 대신 컷신 없이 바로 성도 씬으로 이어지되, `_autoplay calibrate`는 서쪽 성 타일 도착(`at:guanyu:10`)만 승리로 측정하도록 분리.
- 2026-12-15 `assets/data/characters_story.json`·`tools/mapgen/layouts/hero/map38r.txt`·`assets/scenario/hero/maps/map38r.json`·`assets/graphics/maps/S_maicheng.json`·`assets/graphics/maps/S_linju_river.json`·`assets/graphics/index.json`·`assets/scenario/hero/explore38r_maicheng.json`·`story38r.json`·`stage38r.json`·`assets/scenes/ch38r.json`·`story37r.json`·`scenario.json`: 연의모드 `38r` 「맥성 탈출전 · 서쪽 성채」 신규 구현 — `mazhong`(마충) 추가 및 마충·왕보·조루 `NoPortrait`/팔레트 구분 적용, 동쪽 맥성 미표시·북쪽 험산 능선 & S자 협곡 산길·서쪽 단일 성 타일(`1,11 go-`)·오군 3단계(1단계 서성 → 2단계 하단 반장 + 상단 길 없는 우회 평지 `Area 6` & 숲 복병 마충 → 3단계 여몽·육손)·3턴 동쪽 조인·서황 추격대 구현, 도착 시 임저 강가 최후 컷신(적토마 물 먹임 → 말풍선 → 백전환 → 오군 포위 → *"형님과 익덕이 기다릴 텐데…"* → 일제 돌격 → 백전환·암전 → 성도 관아 황제 즉위·장비 피살 보고) 및 퇴각 시 컷신 생략 분기 완성. `rule` AI `hard` 기준 `+10`(Lv67, 4/5 승, 평균 5.0턴, 상급 목표 달성). (`result/20261215/38r-impl/report.md`)
- 2026-12-16 `assets/data/characters_story.json`·`tools/illustrations/portraits/fullbody/{guanxing,zhangbao,shamoke,sunhuan}.png`·`assets/graphics/portraits/{guanxing,zhangbao_shu,shamoke,sunhuan}.png`·`assets/graphics/portraits/cutin/{guanxing,zhangbao_shu}.jpg`·`tools/mapgen/layouts/hero/map39r.txt`·`assets/scenario/hero/maps/map39r.json`·`assets/graphics/maps/S_zigui_camp.json`·`assets/graphics/index.json`·`assets/scenario/hero/explore39r_zigui.json`·`story39r.json`·`stage39r.json`·`assets/scenes/ch39r.json`·`story38r.json`·`scenario.json`: 연의모드 `39r` 「서릉 전투 · 구하러 오지 않는 도독」 신규 구현 — 관흥(`guanxing`)·장포(`zhangbao_shu`, 황건적 `zhangbao`와 분리)·사마가(`shamoke`)·손환(`sunhuan`) 수묵 담채 초상화 4종 제작 및 이이·사정 잡장 추가, 장강 남안 서릉 들판 `34×24` 전장(`map39r`)·자귀 본영(`S_zigui_camp`)·육손 부구 막간극(`S_tent_lux`)·4턴 사마가 참전·5턴 대화창 부구 통보·6턴 손환 동쪽 후퇴 vs 도주 전 직접 격파 보조목표(`manual_pursuit`+특급주 3, 상급 인수 삭제)·전후 숲속 연영 및 마량 성도행 시나리오까지 구현. `rule` AI `hard` 기준 `-2`(Lv56, 4/5 승, 평균 7.4턴, 쉬움 목표 달성). (`result/20261216/39r-impl/report.md`)
- `ver5/tools/export_scenario_yaml.py`: 스토리·전투 이벤트 대사 및 나레이션을 챕터별 YAML(`result/scenario/chapter_*.yaml`)로 추출하는 스크립트 추가 — 탐험 NPC 대화를 제외한 이벤트 대본을 YAML 포맷으로 산출하기 위함
- 2026-12-16 `assets/scenario/hero/stage31r.json`~`stage39r.json`·`internal/gui/windows.go`: 연의모드 31장~39장 전투 이름의 부제(`· ~`)를 모두 걷어내고 1~30장과 같은 간결한 `지명 + 전투` 형식(`낙봉파 전투`, `낙성 전투`, `가맹관 전투`, `파서 전투`, `정군산 전투`, `한수 전투`, `번성 전투`, `맥성 전투`, `서릉 전투`)으로 통일, `windows.go`의 `ContinueOnDefeat` 안내 문구도 범용 표현으로 정리 (`result/20261216/romance-31r-39r-rename/summary.md`).
- `.agents/skills/scenario-eval/SKILL.md`: 시나리오 이벤트 대사 YAML 추출 및 삼국지 매니아 관점 엄격 채점 스킬 추가 — 챕터 재작성 전후로 동일한 기준(07/14/22 기준점, Show vs Tell, 매니아 관점)으로 반복 평가하기 위함
- `.agents/skills/scenario-polish/SKILL.md`: 평가자·시나리오 라이터·연출가 3-에이전트 협업으로 대본 보강(4.5점+정합성 통과)→사용자 승인→게임 연출 구현→스샷/영상 라이터 검수→최종 납품까지 수행하는 스킬 추가
- `ver5/assets/scenario/hero/story12.json`, `ver5/assets/scenes/ch12.json`, `ver5/assets/scenario/hero/stage12.json`: 12장(서주 대학살) 대본 및 장면·전투 연출 보강(19줄→57줄, 말줄임표 제거·노인 현장 반응·손건/장비 인과 정리·전투 대사 경량화) — `scenario-polish` 파이프라인으로 초반부 유일 저평가 챕터의 서사·연출 밀도를 기준점 수준으로 끌어올리기 위함
- `ver5/assets/graphics/maps/S_xuzhou_ruin.json`, `ver5/assets/scenes/ch12.json`: 서주 불탄 마을 맵 외곽 사방 10칸 확장(좌상·우상 공백 제거) 및 `c12-start` 태사자 스프라이트를 `horse_crossbow`(궁기병)로 통일
- `ver5/docs/multilang/README.md`: 향후 다국어(한·영·일·중간체·중번체) 지원 계획 초안 추가
- `ver5/assets/scenario/hero/story38r.json`, `ver5/assets/scenes/ch38r.json`, `ver5/assets/scenario/hero/stage38r.json`, `ver5/assets/graphics/maps/S_linju_river.json`: 38r장(관우 순절·칭제·장비 부고·동오 출병) 대본 및 임저 강가 100명 오군 포위·불화살·최후 일격 풀 연출 구현, `S_linju_river` 외곽 16칸 확장 — `scenario-polish` 파이프라인으로 최하점(1.0점) 챕터를 대표 명장면 수준으로 보강하기 위함
- `ver5/assets/scenario/hero/story31r.json`, `ver5/assets/scenes/ch31r.json`, `ver5/assets/scenario/hero/stage31r.json`, `ver5/assets/graphics/maps/S_shu_fork.json`, `ver5/assets/graphics/maps/S_fushui_camp.json`: 31r장(낙봉파 · 방통 순절) 대본 및 연출 보강, 두 장면 맵 외곽 6타일 확장(공백 제거) — `scenario-polish` 파이프라인으로 1.5점 챕터 서사·연출 보강
- `ver5/tools/doteditor/units/guanyu_foot.yaml`, `ver5/assets/sprites/guanyu_foot.spr`, `ver5/assets/scenario/hero/story38r.json`, `ver5/assets/scenes/ch38r.json`: 도보 관우 전투 스프라이트(`guanyu_foot`) 신규 제작, `c38r-maicheng` 실내 관청(`S_xiaopei_office`) 변경, `c38r-linju` `Time: night` 밝기·적토마 하마·도보 전투·랜덤 화살 타이밍 반영, `c38r-expedition` 유비 분노 축적 대사 보강
- `ver5/tools/doteditor/units/guanyu_foot.yaml`, `ver5/assets/sprites/guanyu_foot.spr`, `ver5/internal/sprite/testdata/units/guanyu_foot.png`: `class-sprite-3d` 정석 6단계 파이프라인(3D 갑주·녹포·망토·청룡언월도 조형 → 4x 슈퍼샘플 축소 + 2D 관우 머리/긴 수염 합성 → Pass 1→Pass 2 아스키 수동 도트 리터칭)으로 도보 전투 관우(`guanyu_foot`) 전면 재제작 — 기존 임시 비전투 기반 조형을 폐기하고 `NE` 핵심 방향 포함 4방향 6동작(`idle`/`walk`/`attack`/`cleave`/`block`/`hit`, 96×76 셀, 104프레임) 완성도 확보
- `ver5/assets/scenario/hero/story38r.json`, `ver5/assets/scenes/ch38r.json`, `ver5/assets/graphics/maps/S_linju_river.json`, `ver5/tools/doteditor/units/guanyu_foot.yaml`, `ver5/assets/sprites/guanyu_foot.spr`: `class-sprite-3d` 6단계로 도보 관우 전투 스프라이트(`guanyu_foot`) 전면 재제작(Pass 2 수동 아스키 리터칭), `c38r-maicheng` 암전 후 관평 등장 분리(`Cut: true`), `S_linju_river` 강안 점선 제거 및 자연 굴곡화, `c38r-linju` 88명 소수 좌표 산개 포위·초기 보병 선포위·후방 원군 랜덤 유입·적토마 강가 유지 반영
- `ver5/assets/scenario/hero/story38r.json`, `ver5/assets/scenes/ch38r.json`: `38r` 장면 2(`c38r-linju`) 최종 연출 마무리 — `c38r-l06`/`l07` 대사 수정, 사방 9명 동시 돌격 → 도보 관우 `slash_r` 24프레임 360° 횡대베기 일격 격파(`Tempo` 생략=1배속, `Gather: 0.35`, 회전 시차 `0.52~0.66s` 방사형 넉백+쓰러짐 & 반장·마충 경악 후퇴), `c38r-l07` 활 사격 전면 제거 및 포위망 함성 압박, `c38r-l08` 생존 오군 전원(77명+반장·마충) 동시 총돌격 도중 관우 청룡언월도 대베기 기세+`flash`/`lightning` 화이트아웃 피날레 적용
- `ver5/assets/scenario/hero/story38r.json`, `ver5/assets/scenes/ch38r.json`: `c38r-linju` 마충 해군(`marine`) 변경, 사방 9명 돌격·횡대베기 넉백 무정지 타이밍 보정, 관우 독백(`c38r-l08`)→반장 명령(`c38r-l07`)→77명 무정지 총돌격 화이트아웃 순서 정리
- `ver5/assets/scenario/hero/story38r.json`, `ver5/assets/scenes/ch38r.json`: `c38r-linju` 초반 순서 재배치(적토마 대사→하마→가족/부하 걱정→오군 습격) 및 사방 9명 선돌격→초고속 `Gather(0.08s)`→`slash_r` 무정지 타격 타이밍 완성
- `ver5/internal/gui/player.go`, `ver5/assets/scenes/ch38r.json`: `Ease: "out"` 이동 시 걷기/달리기 애니메이션 재생 속도가 순간 이동 속도 `(π/2)·cos(raw·π/2)`에 맞춰 자연스럽게 감속되도록 개선하고, `c38r-linju` 오프닝을 우하→좌상 감속 등장 후 하마 연출로 보강
- `ver5/assets/scenario/hero/story33r.json`, `ver5/assets/scenes/ch33r.json`, `ver5/assets/scenario/hero/stage33r.json`: 33r장(가맹관 마초전 · 익주 평정) 나레이션 0줄 대본 및 3개 장면 연출 구현(낙성 관청·가맹관 새벽 귀순·성도 광장 항복/유파 대면) — `scenario-polish` 파이프라인으로 1.5점 챕터 보강
- `ver5/assets/scenario/hero/story39r.json`, `ver5/assets/scenes/ch39r.json`, `ver5/assets/scenario/hero/stage39r.json`: 39r장(이릉 초전) 나레이션 0줄 대본 및 3개 장면 연출 구현(자귀 관흥·장포 선봉 다툼, 오군 본영 육손 방관, 마른 숲 연영 및 마량 진영도 복선) — `scenario-polish` 파이프라인으로 1.5점 챕터 보강
- `ver5/assets/graphics/maps/S_chengdu.json`: 성도 관아 앞 갈색 나무 대문(`bashu_tgate_u`) y 오프셋(`-4`→`2`) 및 양쪽 흰 담장 끝(`44/50`→`45/49`)을 맞춰 대문과 담장 사이 틈·어긋남 해소
- `ver5/assets/scenario/hero/story33r.json`, `ver5/assets/scenes/ch33r.json`: 33r장 v2 개정 반영(이회 삭제→제갈량 직접 설득, 마초·장비 자웅 겨루기 및 선물 제안, `c33r-chengdu` 성도 열린 성문 앞 `S_castle_out_open` 교체·유장 저자세 항복·문무 관원 일제 읍·유파 혼잣말)
- `tools/illustrations/portraits/fullbody/zhugeliang.png`, `tools/illustrations/portraits/zhugeliang.png`, `ver5/assets/graphics/portraits/zhugeliang.png`: 기존 제갈량 초상의 창백하고 병약해 보이는 인상을 개선해 전신→상체 워크플로우로 건강하고 기품 있는 젊은 책사 버전(수묵 담채, 제갈근 전신 초상의 건강한 혈색·체격·화풍 참조)으로 재제작 — 무관식 근육질이 아닌 단정하고 활력 있는 문관 책사 인상 확보
- `ver5/assets/scenario/hero/story32v.json`, `ver5/assets/scenes/ch32v.json`, `ver5/assets/scenario/hero/stage32v.json`: 32v장(진창 급습, 가상 루트) 나레이션 0줄 대본 및 3개 장면 연출 구현(무도 산길 기습, 진창 성안 방통 경고, 장안 위군 본영 조조 역공 명령) — `scenario-polish` 파이프라인으로 1.5점 챕터 보강
- `ver5/assets/scenario/hero/story33v.json`, `ver5/assets/scenes/ch33v.json`, `ver5/assets/scenario/hero/stage33v.json`: 33v장(번성 · 단계 방어전, 가상 루트) 나레이션 0줄 대본 및 4개 장면 연출 구현(서서 형주 참모 복원, 주창 공손한 말투, 관우–관평 부자 교감, 여몽 배후 복선) — `scenario-polish` 파이프라인으로 최우선 6개 챕터 보강 완료
- `ver5/assets/data_reform/characters_story.json`: 개편 룰셋(`data_reform`)에 미등록되어 있던 신규 장수 4명(사마가·손환·사정·장포)의 개편 특성 등록(`근성`→`결사`, `군율`→`방진`, `호통`→`공격력 저하`) — `cmd/_packassets` 및 `TestOfficerTraitsDataReformPlanAndNeeds` 검증 통과 및 Android release 빌드 복구
- `ver5/tools/doteditor/units/guanyu_surgery.yaml`, `ver5/assets/sprites/guanyu_surgery.spr`, `ver5/assets/scenario/hero/story37r.json`, `ver5/assets/scenes/ch37r.json`, `ver5/assets/scenario/hero/stage37r.json`: 37r장(번성 · 수몰 칠군 · 괄골요독) 대본 및 연출 보강, `class-sprite-3d`로 괄골요독 전용 도트(`guanyu_surgery`) 신규 제작, 장면 3 미방 컷신 삭제(38r장 급보로 반전 유지)
- `tools/unit3d/scene_props3d.py`, `ver5/assets/graphics/map/extra.png`, `ver5/assets/graphics/index.json`, `ver5/assets/scenes/ch37r.json`, `ver5/assets/graphics/maps/S_fancheng_camp.json`: 3D 셀셰이딩 바둑판 탁자 소품(`go_table`) 제작 및 `c37r-surgery` 관우·마량 정가운데 배치, `S_fancheng_camp` 외곽 12소타일 확장(공백 0%)
- `ver5/assets/graphics/maps/S_fancheng_camp.json`, `ver5/assets/scenes/ch37r.json`: `S_fancheng_camp` 외곽 대폭 확장(공백 0%)·목책/막사/화로/망루·촉군 병사 엑스트라 8명(순찰 포함) 배치, `c37r-surgery`를 야외에서 실내 장수 군막(`S_tent_mid`, `Time: night`)으로 변경

- `ver5/assets/scenario/hero/story32r.json`, `ver5/assets/scenario/hero/stage32r.json`, `ver5/assets/scenes/ch32r.json`: 32r장(엄안 의석 · 금안교 장임 처형 · 오의 항복) 재작성 대본 및 연출 반영(나레이션 0줄, 전투 7줄 경량화, `c32r-start`/`c32r-after` 동선·시선 보강) — 저평가 2.0점 챕터 보강.
- `ver5/assets/graphics/maps/S_fushui_camp.json`, `ver5/assets/scenario/hero/story32r.json`, `ver5/assets/scenes/ch32r.json`: `S_fushui_camp` 진영 오브젝트(군막·깃발·무기 거치대·모닥불·보급품·방패벽 등) 풍성하게 보강, `c32r-start` 고정 병사 8명 배치, 엄안 자기 자랑 대사를 장비가 대신 전하고 엄안이 겸손히 답하도록 수정 — 사용자 피드백 반영.
- `ver5/assets/scenario/hero/story32r.json`, `ver5/assets/graphics/maps/S_fushui_camp.json`, `ver5/assets/scenes/ch32r.json`: `c32r-a06`/`c32r-a07`에서 엄안 "목 잘리는 장수는 없다" 일화 자체 제거, `S_fushui_camp` 좁은 목책 울타리 제거 및 화면 사방 너머까지 이어지는 대형 진채(군막·깃발·무기 거치대·모닥불·보급품 130개)로 확장, `c32r-start` 고정 병사 14명 분산 배치 — 사용자 피드백 2건 반영.
- `ver5/assets/graphics/maps/S_fushui_camp.json`: 중앙 지휘 본진과 외곽 병사 숙영·보급 구역을 `bashu_fence` 목책 16개로 깔끔하게 구획하고 오브젝트를 130개→66개로 줄 맞춰 정돈 — 난잡함 해소 및 대군 진채 중심부 구도 확립.
- `ver5/tools/doteditor/units/veteran_officer*_noncombat.yaml`, `ver5/assets/sprites/veteran_officer*_noncombat.spr`, `ver5/assets/data*/characters_story.json`, `ver5/internal/gui/uidemo_scenenode.go`: `huangzhong_noncombat` 기반 범용 노장 비전투 스프라이트 8색 세트 제작·빌드 및 엄안(`yanyan`) 적용(`veteran_officer_green_noncombat`); `uidemo_scenenode`의 `storySoFar`가 연의 루트 캡처 시 `flag-mode-virtual`을 상속하던 버그 수정 — 노장 비전투 시인성 확보 및 연의 3막 유비 일러스트(`liubei_late.png`) 정상 출력.
- `ver5/assets/scenario/hero/story35v.json`, `ver5/assets/scenario/hero/stage35v.json`, `ver5/assets/scenes/ch35v.json`: 35v장(우금 수몰 · 관우의 미방 신뢰 회군, 가상 루트) 재작성 대본 및 연출 반영(나레이션 0줄, 전투 6줄, 관우의 미방 신뢰 회군 결단).
- `ver5/assets/scenario/hero/story36v.json`, `ver5/assets/scenario/hero/stage36v.json`, `ver5/assets/scenes/ch36v.json`, `ver5/assets/data*/characters_story.json`: 36v장(강릉 수성 · 미방의 충성, 가상 루트) `c36v-start` 제거 후 바로 `B36V` 전투 진입, 강릉성 수비 동맹군 4명(`panjun`·`xihong` 상서, `shiren`·`haopu` 보병) 추가 및 매턴 성내 아군 전군 5대 능력치 버프 구현, `c36v-after` 5줄 대본·연출 반영.
- `ver5/assets/scenario/hero/story41v.json`, `ver5/assets/scenario/hero/stage41v.json`, `ver5/assets/scenes/ch41v.json`: 41v장(장안 탈환 · 남양 급보, 가상 루트) 재작성 대본 및 연출 반영(나레이션 0줄, 법정 존댓말 통일, 남양 호응 복선, 전투 8줄 경량화, `c41v-after` 남양 급보 전령 진입 및 장비 충격 직후 페이드아웃).
- `tools/illustrations/portraits/fullbody/zhangren.png`, `tools/illustrations/portraits/zhangren.png`, `ver5/assets/graphics/portraits/zhangren.png`: 장임 초상을 양눈 뜬 곧고 굳센 얼굴에 석궁을 어깨에 멘 자세로 교체 — 기존 찡그린 조준 표정이 얍삽해 보인다는 피드백 반영 (백업 `result/20261216/zhangren-portrait-redo/old_*.png`)
- `ver5/assets/scenario/hero/stage22.json`: B22 `masked-wake` 이벤트의 복면 병사 6명(보병 3·궁병 3) 정책을 `react`에서 `assault`로 변경 — `react`는 적이 사거리에 들어와야만 움직이는데 북서쪽 숲 구석에서는 영영 닿지 않아 복병 졸개가 가만히 서 있었음(채중·채화만 돌격). 수정 후 rule AI 보정 +9(5/5)
- `ver5/internal/ai/enemy_eval.go`: 극한(SmartAI) 적의 `tileRisk`를 `assault` 정책의 비보스 졸개(rabble·recruit·troop)에 한해 절반으로 — 위험 칸을 꺼려 달려들지 않던 졸개가 덤비게. B08 -10→-5, B16 +10→+7, B22 +8→+9 (rule, extreme, 나머지 16개 변화 없음). 측정 reports/risk/

## 2026-12-18 기병 승급 특성 검토

- `result/20261218/trait-promotion-review-2/trait-promotion-review-2.md`: 경기병부터 친위대까지 3·3·2개 구성과 비용 검산 기록 — 승급 시 동료와 함께 싸우는 역할을 논의하기 위해.

## 2026-12-18 병종·장수 특성 개편 3안 비교

- `result/20261218/trait-reform-options/개편안.md`: 33개 병종의 승급별 특성과 41명 장수의 전투 방식, 비용, 중복 조정안을 정리 — 상급 병종의 역할과 공략법을 살리면서 특성 칸을 줄이기 위해.

## 2026-12-18 특성 학습 비용과 알림 검토

- `result/20261218/trait-price-1000/검토.md`: 1,000점 통일 시 첫 학습 시점과 단계별 비용, 재알림 조건 비교 — 저축 중 반복 알림을 줄이고 초반 선택을 유지하기 위해.

## 2026-12-18 첫 학습과 서생 기본 책략 논의

- `trait-flat-cost-summary.md`: 시작액별 첫 학습과 잔액 정리 — 초반 추가 지급 없이 현행 알림 유지 검토.
- `scholar-basic-spells.md`: 서생의 초열·소보급 기본 제공안 기록 — 첫 학습 전에도 문관 역할을 갖도록 검토.

## 2026-12-18 병종별 기본 특성 검토

- `class-starting-trait.md`: 계열마다 기본 특성 하나를 선정 — 첫 유료 학습 전부터 병종별 역할을 살리기 위해.

## 2026-12-18 초기 특성 강도 재검토

- `starting-trait-revision.md`: 무료 특성 후보와 적 전용 배정 구분 — 초반 공격 범위와 공방 보정이 과해지는 문제 완화.

## 2026-12-18 준비병법 강화와 경험치

- `prep-upgrade-xp.md`: 준비병법의 시전 경험치와 상시화 이후 보상 차이 검토 — 레벨을 위해 강화를 미루는 유인 제거.

## 2026-12-18 준비병법 경험치 대상 분류

- `prep-xp-list.md`: 상시화되는 준비 특성 11개와 경계·저격 분류 — 시전 경험치 폐지 범위 확인.

## 2026-12-18 준비병법·저격과 범위 경험치 설계

- `result/20261218/skill-xp-design/경험치개편안.md`: 저격 준비병법 전환과 기민·고양·화진 추가 대상 경험치 비교 — 강화 이전의 시전 보상 문제와 범위 사용 보람을 함께 검토. 사용자 범위 확인 후 임시 구현과 관련 테스트·규칙 문서 변경은 모두 원복했다.

## 2026-12-18 범위 경험치 추가 대상 30% 검토

- `area-xp-ratio-30.md`: 50%안과 30%안의 지원·화진 경험치 비교 — 밀집 대상 보상과 성장 속도 조율.

## Android 원격 대화 음성 지원 확인

- `android-codex-voice.md`: 음성 지원 범위와 접근성 사용법 기록 — 모바일에서 작업 대화를 이어가기 위해.

## ver6 테스트 하네스·시범 사례 (2026-12-19, 테스트 설계 리드)

- `internal/core/engine.go`: 상태에 저장하지 않는 `pinned map[rollKind]int`, `rollKind`(명중·치명·연타·지원/상태 책략 명중), `roll(kind, n)` 추가, Apply·replace가 pinned를 넘김 — 시험에서 판정 종류별로 난수를 고정하기 위해(nil이면 현행과 같음).
- `internal/core/combat.go`: 명중(508)·치명(514)·연타(640)·지원/상태 책략 명중(1303) 판정을 `rand` → `roll`로 — 같은 이유. 그 밖의 엔진 코드는 그대로.
- `internal/core/v6harness_test.go`: ver6 테스트 하네스(실제 정의 + 평지 전장, 배치·상태·지형·난수 고정·명령·사건 모으기·대조 실행·기대값 로더), 커버리지 메타 테스트 `TestV6Coverage`, 하네스 자체 시험 `TestV6Harness` 신설 — 구현 전에 손계산 예상값으로 특성 시험을 쓰기 위해.
- `internal/core/v6_p_pilot_test.go`(태그 v6p), `internal/core/testdata/v6/expected-A.json`·`expected-B.json`: 시범 12사례(연속공격지원·물리피해증가·인덕·대비) — 사례 형식 증명.
- `docs/ver6/tests-guide.md`, `docs/ver6/README.md`: 영역 테스트 설계자 지침과 파일 목록 — 영역별 설계를 같은 품질로 하게.

## 2026-12-19 ver6 육성 개편 — 구현 1 데이터 기반

- `internal/content/content.go`: `Rules.LearnCost`·`Rules.ExpAreaShare`, `Class.Free`, `Character.PlanSkip`, `Data.FreeTrait(class)` 추가 — ver6 정액 학습비·범위 경험치·무료 특성·NPC 계획 제외를 데이터로 둘 자리(0·빈 값이면 현행).
- `internal/content/validate.go`: LearnCost > 0이면 특성 Cost ∈ {0, LearnCost}, 병종 Pool·장수 Learn·장비 Learn·Free·병법서 Trait은 학습 가능(Cost == LearnCost, 병법서는 1단계 이하), Free는 계통 첫 병종 자기 Pool의 1단계, PlanSkip id 존재 검사, 장수 장비 검사에 TraitAt 특성 포함 — 정액제(D-201)·무료 특성(D-204)·조조 의천검(D-210) 검증.
- `internal/content/spawn.go`: PlannedTraits가 PlanSkip을 건너뜀, SpawnTraits가 TraitAt 특성도 셈 — 유엽 범위사격 강화 제외(D-213), TraitAt 다재다능의 장비 검사.
- `internal/content/vocab.go`: catalog 새 효과 키 40개 등록, `trait_discount` 삭제, Needs `knockback`, 기술 효과 `heal_missing`·`swift`·`prep_square_shot`, 상태 `prep_square_shot`·`erosion`·`encourage`·`reversal`, physical_guard·magic_guard 0.3·사방격 0.4 — 개편 특성·기술이 데이터 검증을 통과하게(처리 구현은 다음 묶음).
- `internal/core/engine.go`: TraitCost의 괄목상대 할인 분기 삭제 — 삭제된 효과 키 정리(2.1절).
- `internal/core/needs.go`: 돌파(knockback 효과) 보유를 Needs knockback으로 판정 — 유인의 발휘 조건(D-171·D-300).
- `internal/gui/uidemo_deputy_trait.go`: 삭제된 공격력 증가 → 순발력 증가 — 데모가 지운 특성을 쓰지 않게.
- `assets/data/traits.json`: catalog.json 기준 195종·261단계(학습 가능 232·장비 전용 Cost 0 29), 삭제 42단계 제거, 정액 1,000·단계 등급·새 효과·설명, 몰우전은 palm_range만(D-307) — ver6 특성 체계.
- `assets/data/skills.json`: 독려 책략 선행(분발 2단계·강진 3단계), 방화·수몰·낙진 확산 2단계, 패기 행동 소모, 저격·응급치료 준비병법, 대응급처치 삭제, 속공 준비병법 공격력+이동력, 사방격 2단계에서도 남김, 팔방격 신설 — 명세 4.3절.
- `assets/data/classes.json`: 전차대 삭제, 장창병 상급(Tier 2·능력치 시험안), 경보병 갈래는 중보병 하나, 궁기병·노기병 공격 보정 14, 계통 첫 병종 8개 Free, 28개 병종 Pool·Plan 교체 — 병종 경로 11개와 일반병 자동 학습표(D-204·D-205·D-207·D-511).
- `assets/data/mapeditor.json`: 전차대 제거 — 병종 폐지.
- `assets/data/characters.json`, `assets/data/characters_story.json`: 배정표 155개 자료의 Class·Traits·Learn·TraitAt(유비 계획 순서 D-510), 유엽 PlanSkip, 배정표 밖 장수·템플릿 이관(황보숭·주준·제갈현·고패·조루·목순·동탁·호표기·고지발석병), 전차대 7명 → 장창병 — 장수 배정표(6절).
- `assets/data/game.json`: Rules.LearnCost 1000, ExpAreaShare 0.3 — 정액 학습비와 범위 책략 경험치 30%.
- `assets/data/terrain.json`: 돌무더기 상태 이동 비용 3 → 2 — D-121.
- `assets/data/items.json`, `assets/data/shops.json`: 괄목상대 병법서 → 박학, 신설 병법서 5권(전의·반전·승세·허점·유인, 10,000)을 허도·하비·업·양양·성도 병법서 상점에 — D-216·D-300·D-514.
- `assets/data/equipment.json`: 금범령·병법입문 1·2·3 설명 — 격파 2단계·독려 책략 재배치에 맞춤(효과는 그대로).
- `assets/scenario/hero/stage27r.json`: 적벽 조조 Spawn.Traits 삭제 — 같은 인물은 같은 계획(D-214).
- `assets/scenario/hero/stage42v.json`: 친위대 계통 일반병의 전차대 덮어쓰기 삭제 — 병종 폐지.
- `internal/content/officer_traits_data_test.go`, `spell_costs_test.go`, `spell_roots_test.go`, `stock_test.go`, `terrain_test.go`, `character_traits_learn_test.go`: 옛 규칙 단정을 ver6로(기존테스트변경 T-001~T-009) — 의도한 데이터 변경 반영.
- `internal/core/combat.go`: castSpell에 `heal_missing`(잃은 병력 × Coeff 회복)·`swift`(공격력 강화 + 이번 차례 이동력) 처리 — 응급치료·속공 준비병법 데이터 교체로 기존 회복·이동력이 사라지지 않게(회춘·인덕 연결은 묶음 3).
- `internal/core/close_shot_test.go`, `coalition_test.go`, `combat_followup_test.go`, `crit_marks_test.go`, `learn_trait_item_test.go`, `npc_deputy_test.go`, `officer_traits_test.go`, `shop_advert_test.go`, `trait_rules_test.go`, `trait_stage_test.go`, `traits_test.go`: 옛 규칙·삭제 특성 단정을 ver6로(기존테스트변경 T-010~T-023) — 의도한 데이터 변경 반영.

## 2026-12-19 ver6 육성 개편 — 구현 2 공통식·묶음 1·2
- `internal/core/combat.go`: 피해 계수 K를 damageAt 한 곳에서 합성(둘째 타 = 첫 타 rule × 0.5 + 연속공격지원 2단계 가산, 치명 +0.5(치명타지원 2단계 +1.0), 반격술·반격피해감소·돌파(밀 수 없음)·보복을 가산·감산으로, 물리피해증가·개전(75% 이상 +0.3)·기세·약점공략(강화·약화 종류, 최대 5)·지리활용·유격전·질주 관통 추가), 치명·연타 확률 = 자연분 0~70 + 특성 %p(100 이상 굴림 생략), 비장·심모 확정과 심모 확정 명중, 안하무인·비장·심모는 유효 능력치 비교, 금강이 막은 타격엔 급소 없음, 피해 0 명중이면 돌파 밀기 없음, 보복 2단계 주변 아군 쌓기, 유격전 차례 시작 병법치·병력 회복, 철갑은 발휘 중인 특성만, 마지막 내림 floorDown — rules-traits.md 0절·3절(D-102~D-113, D-620~D-630).
- `internal/core/rules.go`: 다섯 전투 능력치를 "1 + 가산 합" 계수 하나로(능력치 증가 곱셈 → 가산), 병법치 비례(mp_stat) 틀, 능력치 내림 여유 — D-107·D-623.
- `internal/core/engine.go`: traits()에 본인·부관의 계통 무료 특성, 부관은 DeputyTraits 그대로 공유, 능력치 증가 주장·부관 합산 예외 삭제, 효과는 Needs를 채운 특성만(activeTraits), 무료 특성 엔진 단위 캐시, 요극 표시(sweeping) — D-155·D-204·D-217·D-301·D-631.
- `internal/core/needs.go`: Needs 판정 meetsNeeds 공유, 책략 없이 보는 abilitiesOf(spells=false) — 게이트 비용 줄이기(D-631).
- `internal/core/read_cache.go`: 읽기 캐시의 특성 효과도 activeTraits로, 능력치 증가 합산 예외 삭제 — D-301·D-155.
- `internal/core/formation.go`: DeputyTraits에 부관의 무료 특성 — D-204·D-217.
- `internal/core/battle_events.go`: 요극 연쇄 동안 sweeping 표시 — 질주는 명령한 공격 첫 타만(D-130·D-627).
- `internal/core/api.go`: 공격 예측·반격 예측·StrikeAtWorst를 새 K로(명령한 공격 첫 타, 표시 확률은 100에서 자름) — D-630.
- `internal/content/spawn.go`: PromotedFrom을 정렬 없이 한 번 훑기(결과 같음) — 무료 특성 조회 비용(D-631).
- `internal/core/counter_boost_test.go`, `combat_followup_test.go`, `class_trait_overhaul_test.go`, `class_reform_test.go`, `close_shot_test.go`, `traits_test.go`: 옛 규칙·옛 함수 단정을 ver6로(기존테스트변경 T-100~T-106).

## 2026-12-19 ver6 육성 개편 — 독립 검증(중간)
- `internal/core/testdata/v6/expected-S.json`: S-11-3 `palm_wind_2` 예상값 {palm_melee 1, palm_range 2} → {palm_range 2}(calc에 정오표 표시) — 동결 전 결정 D-307이 이 사례에 반영되지 않았음(정오표 E-1, P-300). 동결 사본은 그대로.
- `internal/core/v6_s_classes_test.go`: S-6-3 own_at 단정에서 예상값도 정렬해 집합 비교 — own()이 실제 값만 정렬하던 비교 결함(정오표 E-2, P-302, 예상값 불변).
- `internal/core/v6_a_coeff_test.go`: A-pursuit-1 대상 병력 최대/4 → 최대/3 — 기대 피해 858이 병력 855보다 커서 잘리던 준비 결함(정오표 E-3, P-320, 예상값 불변).
- `internal/core/v6_a_pierce_test.go`: A-gallop-3 대상에 군마(순발 +1) — 청룡언월도 순발 +1로 순발비가 1을 넘던 준비 결함, 자연 명중 80 전제를 맞춤(정오표 E-4, P-321, 예상값 불변).

## 2026-12-19 ver6 육성 개편 — 보충 사례 X(D-310)
- `internal/core/v6harness_test.go`: TestV6Coverage가 영역 X를 받아들임(id 정규식 `[A-ESX]`, X는 특성 영역 검사·특성별 집계 제외, 상대 비율 보고에 X) — 보충 사례 파일이 태그 없는 커버리지 시험을 깨지 않게(D-520, 정오표 E-5, 기존 사례 값·검사 불변).
- `internal/core/testdata/v6/expected-X.json`: 보충 20사례(발휘 조건 게이트·기술 게이트·예측 화면 = 실제·질주/지리활용 vs 요극/협동·급소 vs 경계 상태) — 변형 시험이 잡지 못한 공백(P-405)을 손계산 사례로 메움, 작성 즉시 동결.
- `internal/core/v6_x_gate_test.go`·`v6_x_preview_test.go`·`v6_x_sweep_test.go`: 보충 사례 테스트(도우미 접두사 v6x) — 같은 이유.
- `docs/ver6/tests-X.md`: 보충 사례 표·분류·판별력 확인 결과 — 같은 이유.

## 2026-12-19 ver6 육성 개편 — 묶음 3(강화·회복·병법치)과 중간 검증 지적 수정
- `internal/core/combat.go`: 병력 회복 공통 함수 heal(회춘 ×2 → 최대까지 → 재기 누적, 적용마다 heal 사건, Text = 같은 회복을 보여 주는 화면 사건)으로 책략 회복·응급치료·도구·콩주머니·심공·유계·전의·차례 시작 회복·주변 오라를 모음 — D-303·D-640.
- `internal/core/combat.go`: 재기·격려를 명령한 공격 시작에 꺼내 주 대상 첫 타(ext.aim)에만, 격려 상태는 차례로 줄지 않음 — D-126·D-127·D-641~D-643.
- `internal/core/combat.go`: 인덕 전파(두 번째 중심 고르기)와 2단계 강화 회복, 차례 시작 자동 강화도 전파 — D-125·D-306·D-644.
- `internal/core/combat.go`: 차례 시작을 손실(독·화상·지형) 먼저, 그다음 회복·강화로 두 단계 — 다른 유닛을 회복시키는 인덕 전파도 recover-hp에 들게(D-645).
- `internal/core/combat.go`: 아군지원이 독려·상태이상치료 책략을 한 모양 넓힘, 투지(공격 끝·반격 전 병법치 +10), 전의(교환 끝 치명 회복) — D-145·D-128·D-167·D-646~D-648.
- `internal/core/combat.go`: 막힌 물리 타격 판정 physicalBlock 하나(경계에 막힌 타격에 급소 없음), 지리활용은 요극 제외 — P-401·P-403, D-410·D-309·D-650·D-651.
- `internal/core/engine.go`: skills = 발휘 중인 특성이 여는 기술만, activeTraits의 책략 Need 판정을 그 기술로(순환 끊기); aimAt·aimShare·critLanded 필드 — P-402, D-308·D-649.
- `internal/core/needs.go`: abilitiesOf가 기술 목록을 받음, 아군지원 책략(Support)이 spell:support를 채움 — D-649·D-646.
- `internal/core/types.go`: Unit.Comeback(재기로 쌓인 회복 병력) — D-641.
- `internal/core/api.go`: 공격 예측·StrikeAtWorst에 주 대상 첫 타(재기·격려), 예측 대상에 넓어진 모양, 저장 검사에 Comeback 범위 — D-643·D-646·D-641.
- `internal/core/rules.go`: SkillShape(아군지원으로 넓어진 모양) — 화면 범위 표시가 실제와 같게(D-646).
- `internal/content/content.go`·`vocab.go`: Skill.Support, Need 토큰 spell:support — D-304·D-646.
- `assets/data/skills.json`: 분기·견고·기민·고양·강행·분발·강진·각성·대각성에 Support — 아군지원이 넓히는 책략(D-646, 결과 폴더 impl-3-bundle3/apply_data.py).
- `assets/data/traits.json`: 아군지원 Needs spell:buff|spell:heal → spell:support — 구휼만으로는 발휘하지 않게(D-304).
- `internal/gui/player.go`·`events.go`, `internal/cli/play.go`: Text가 있는 heal 사건은 따로 보이지 않음(그 회복은 recover-hp·item·pouch-heal이 보임) — 이중 표시 방지(D-640).
- `internal/gui/events.go`: 상태 이름표 팔방격·격려·반전·침식, 격려 상태 글 — 새 상태(D-607·D-642), TestStatusLabels.
- `internal/gui/command.go`: 책략 범위 표시가 SkillShape를 따름 — 아군지원(D-646).
- `internal/gui/ui_kit.go`: 발휘 조건 이름표 "독려·상태이상치료 책략" — spell:support(D-646).
- `internal/core/trait_stage_test.go`, `internal/content/purity_test.go`, `internal/gui/editor_test.go`: 새 규칙 반영(기존테스트변경 T-200~T-202).

## 2026-12-19 ver6 육성 개편 — 묶음 4(반격·격퇴·연쇄·상태·사거리·이동·지형)
- `internal/core/combat.go`: 격퇴 후속을 afterFalls 하나로 — 격퇴마다 격퇴자의 격파(최대 병법치 20% 회복, recover-mp 사건) → 위압 → 주변 8칸 아군 승세(공격력 강화 1턴) → 요극(연쇄 밖일 때) 순서, 요극 연쇄의 교환마다도 격파·위압·승세 — D-108·D-169, D-660.
- `internal/core/battle_events.go`: 요극 연쇄가 교환마다 그 교환의 격퇴 후속을 처리(요극은 다시 부르지 않음), 대상은 범위 안 병력 최소·같으면 ID 순 — D-108, D-660.
- `internal/core/combat.go`: 반전(피한 물리 타격 → reversal 상태, 다음 반격 첫 타 확정 치명·소모, 자기 차례 시작에 사라짐)·허점(명령한 물리 공격의 빗나감 → 대상 순발력 약화, 행동당 대상 한 번) — 방호·경계·금강·혼란 공격자는 '피함' 아님(D-168·D-170, D-661·D-662).
- `internal/core/combat.go`: 침식(공격 책략 명중·피해 1 이상 → erosion 3턴 값 = 배율), 차례 시작 불씨 손실 = floor(최대×10×배율/100), 화덕성군은 불씨 손실 면제 — D-121·D-453·D-114, D-663.
- `internal/core/rules.go`: 침식 상태면 흔적 칸의 돌무더기 추가 비용과 흔적의 불리한 배율(기병 물웅덩이)을 배율만큼(험지이동은 그 뒤 비용 1), 행군 이동력 +floor(min(병법치, 최대)/20) — D-121·D-131, D-663.
- `internal/core/combat.go`: 한 타격의 이동력 저하를 한 번만 — 대상 = max(이동속도 저하 + 사격이면 저지, 주변 저하), 사방 적 = 견제사격(명령한 일반 공격의 사격)·유인(실제로 밀었을 때) 중 큰 값, 지속 1턴 + 약화 연장(책략 이동속도 저하도) — D-134·D-135·D-171·D-302·D-311, D-664.
- `internal/core/combat.go`: 호운이 출처 없는 지형 손실에도 발동, 차례 시작에 발동한 무적은 다음 자기 차례 시작까지(InvulnTurns를 차례 시작마다 1씩 줄임) — D-111·D-451, D-665.
- `internal/core/combat.go`: 변절(자기 차례 시작, 침착·전가 뒤, 주변 8칸 적 중 7종 강화가 가장 많은 1명의 강화를 같은 값·남은 턴으로 가져옴), 교화의 주변 아군 상태이상도 해제 — D-133·D-454, D-666·D-667.
- `internal/core/combat.go`: 파진은 상태이상·복합 책략에서도 그 책략의 약화를 걸기 전에(반사돼 돌아온 상태 책략에는 시전자 자신의 파진 없음) — 명세 1.3 파진 "약화 부여 전", D-668.
- `internal/core/engine.go`: 행동 끝·대기의 준비 상태 정리를 prep_* 전체로(팔방격 prep_square_shot 포함), 수영 비 강화를 차례 시작 자동 강화(turnBuffs)에 — P-406·D-136, D-669·D-670.
- `internal/content/vocab.go`: erosion을 상태이상(Harmful)에, 새 효과 키 shot_slow(저지: 사격에만), 쓰이지 않는 kill_mana 삭제 — D-121·D-311, D-663·D-664·D-670.
- `assets/data/traits.json`: 저지 효과 ranged_slow 2 → shot_slow 2, 설명 "(이동속도 저하와 합산)" — 사격 명중에만 걸게(D-311, D-664).
- `assets/data/skills.json`: 경계 기술 설명 "다음 근접 물리 공격 1회를 완전히 피한다" → "다음 물리 공격 1회를 완전히 막는다(2턴)" — 효과(방호)가 원거리도 막으므로 설명을 효과에 맞춤(명세 1.3 경계).
- `internal/core/status_unify_test.go`: 교화(aura_clean_stats)가 주변 아군의 상태이상도 푼다 — D-454(기존테스트변경 T-300).
- `internal/core/bundle4_rules_test.go`: 동결 사례가 닿지 않는 묶음 4 규칙 넷(저지는 사격에만, 파진은 약화 전, 요극 연쇄 격퇴의 승세, 유인·이동속도 저하·약화 연장을 한 번에 적용) — 회귀 방지.
- `internal/core/api.go`: 반격 예측(CounterOdds)의 치명 확률은 반전을 쥔 대상이면 100 — 예측 = 실제 첫 타(D-523, D-661).

## 2026-12-19 ver6 육성 개편 — 구현 5 시스템 규칙·묶음 5 마무리
- `internal/core/engine.go`·`internal/core/waypoint.go`: 새로 만드는 장수·웨이포인트 정확 레벨의 특성치를 P × (레벨 − 1) → P × 레벨 — D-200(1레벨 100점, 10레벨에 첫 구매).
- `internal/core/engine.go`: 학습 목록(learnable)에 계통 무료 특성을 "이미 가짐"으로 넣고 그 무리의 강화 단계를 학습 풀에 — 무료 특성은 사지 않고 2단계만 1,000점에(D-204).
- `internal/core/formation.go`: 병법서 거부를 "본인(innate·배운 것·무료)이 같은 무리 같거나 높은 단계를 가짐"뿐으로, 고유 계획·발휘 조건(TraitIdle) 검사 삭제; 일기토로 한쪽이 쓰러지면 afterFall(격파·위압·승세·요극) — D-216·D-312, D-685·D-687.
- `internal/core/combat.go`: 격퇴 후속을 afterFall(u, v)로 분리; 책략 경험치를 대상마다 큰 값 하나로 모아 시전 끝에 최대 + 0.3 × 나머지(Rules.ExpAreaShare), 준비병법은 지원 경험치 0 — D-219·D-683.
- `internal/core/growth.go`: areaXP(범위 책략 경험치 합산식) — D-219.
- `internal/core/api.go`: 예측 경험치도 같은 식, rules-15 저장은 ChangedContent → RestoreChanged에서 본체·Checkpoint 각각 이관, adaptCharacters가 Owner 특성을 지우지 않음 — D-220·D-684.
- `internal/core/types.go`: RulesVersion rules-15 → rules-16 — D-220.
- `internal/core/migrate_v6.go`(새): ver5 저장 이관(전차대·등급 초과 병종 내림, 삭제·통합 특성 바꿈/환급, 무료 특성 환급, 플레이어 +100) — D-220·D-682.
- `internal/content/content.go`·`internal/content/validate.go`: Data.Migration(삭제 특성 → 통합 대상, 옛 비용)과 검증 — 이관표를 엔진 소스 밖 데이터로(D-680).
- `assets/data/migration.json`(새): 삭제 42개의 통합 대상과 삭제·장비 전용·무료 특성의 ver5 비용 — D-680.
- `assets/data/random_seeds.json`: RandomSeeds.ExcludedUniques ["relentless", "deadly"] — 무작위 고유 후보 제외(D-681).
- `internal/content/randomize.go`: 무작위 배정 재작성(가격대 삭제, 고유 후보 = 계열 풀 밖·standalone 첫 자리·선행 사슬·wield 유지, 장비 톤 단계, 병법서 Owner 우선·선행 허용, 경로별 수계·지계 보완) — D-218·D-686.
- `internal/core/bundle5_rules_test.go`(새): 일기토 격퇴의 격파·위압·승세와 요극 — D-312 회귀 방지.
- `internal/core/campaign_content_test.go`·`story_test.go`·`trait_stage_test.go`·`learn_trait_item_test.go`·`auto_duel_test.go`, `internal/content/randomize_test.go`, `internal/autoplay/calibrate_test.go`·`strategy_test.go`·`prep_test.go`·`variety_test.go`: 옛 규칙 단정을 새 규칙으로 — 기존테스트변경 T-400~T-409.

## 2026-12-20 ver6 육성 개편 — 문서 갱신(문서만, 코드·데이터 변경 없음)
- `docs/logic-traits.md`: 개편 후 동작으로 다시 씀 — 단계(장비 전용 단계, 2단계 상시화 무리), 최상위 단계·부관 합산 예외 폐지, MinClassTier 식(D-202), 출처표에 계통 무료 특성, 3.2 계통 무료 특성 표, 3.3 특성치 레벨×100·정액 1,000·10레벨 첫 구매·학습 조건, 3.4 병법서 제한 해제(거부는 본인 같거나 높은 단계뿐, 신설 5권·박학), 4 준비병법 14종(패기 제외, 저격·응급치료·팔방격), 5.2 발휘 조건 토큰·효과 게이트(D-301)·기술 게이트(D-308), 5.3 새 특성 메모, 5.4 책략 계통(비책·확산 2단계·아군지원), 5.5 병종 경로 11개와 무료 특성(전차대 폐지), 6.1 고유 후보 넷, 6.2 NPC 계획(PlanSkip·일반병 계획 구조), 6.3 Owner·장비 전용 목록, 6.4 부관 공유, 6.5 무작위 모드, 7 기본 모드에서 얻을 곳 없는 특성 — 구현이 끝난 ver6 규칙을 현행 규칙 문서로(코드가 기준).
- `docs/logic-growth.md`: 경험치(준비병법 0, 책략 한 번 = 최대 + 나머지 30%, 명령 끝 일괄 지급), 특성치 P×레벨·정액 1,000, 유효 능력치 비교, 승급(전차대 폐지·장창병 상급·PromotedAt 두 갈래 설명), 코드 줄 함수명 — 개편 후 동작과 맞춤.
- `docs/logic-combat.md`: 피해 계수 K 합성(가산·감산·종류 세기), 능력치 계수 하나(병법치 비례 포함), 치명·연타 자연분 0~70 + 특성 %p·100 이상 확정, 확정 치명 목록·금강·급소, 반격 계수(반격술 가산)·협동·돌파 +0.25, 차례 끝·차례 시작 두 단계 순서(변절·침식·화덕성군·인덕·응급치료 2단계·유격전), 4.2 행동 순서·4.3 격퇴 후속(격파→위압→승세→요극, 일기토 포함)·4.4 피해 0 명중, 5 상태 덮어쓰기 규칙(상쇄)·이동력 저하 한 번 적용·새 상태, 6 공통 회복 경로·재기·격려, 7 지형(돌무더기 비용 2·물웅덩이 그룹별 값·흔적 땅·침식·호운), 군략 시작 병법치 50% — 코드와 다르던 곳 고침(선견 1/4, 공성 2단계, 상태 덮어쓰기, 물웅덩이 모든 병종 −0.1, 흔적 땅 gdi 등).
- `docs/data-item.md`: 2절 장비 전용 특성·단계 표(병법입문·당예개갑·학창의·몰우전·금범령 등 장비 조율), 요극(격퇴 후속 뒤·보복만 받음·반격 격퇴 포함), 콩주머니·신서·백보천양, 대장간 값 설명(5배 식 → 데이터 값 그대로), 병법서 `Trait`·`Owner`·사용 조건·서른 권과 판매처, `hp` 아이템 회복 설명 — 개편 후 동작과 맞춤.
- `docs/data-character.md`: 병종 열의 창 계열(경보병→중보병→장창병), 전투 스타일 열이 배정 전 구상임과 실제 배정 위치, 미방·장포 행의 옛 단계·전차 표현, logic-traits 절 번호 — 전차대 폐지·무료 특성 반영.
- `assets/data/README.md`: classes(Free·Pool·Plan, Grants 삭제)·characters·items 행, migration.json·random_seeds.json·shops.json 행 추가, 특성 규칙 절(LearnCost·무료 특성·Owner·책략 계통), 책략 뿌리 학습 가능, 요극 설명(존재하지 않던 counter_always·turn_defense 삭제) — 데이터 번들 설명을 현행으로.
- `docs/system-save.md`: 호환 표(Format 5, rules-16), rules-15 저장은 ChangedContent → 규칙 이관 절(migrateV6 순서, migration.json, 환급 = max(옛 비용, 1,000), +100점, 기록 재생) — 저장 이관 규칙을 문서로.
- `docs/README.md`: logic-combat·logic-growth·logic-traits·system-save 설명 갱신, ver6/README.md 행 추가 — 색인을 현행으로.
- `docs/presentation-ui.md`·`docs/data-scenario-node.md`·`docs/balance-battle.md`·`docs/todo/engine.md`·`tools/scenario_doc/README.md`: logic-traits·logic-combat 절 번호 참조 고침 — 다시 쓴 문서의 절 번호에 맞춤.
- `docs/ver6/rules-traits.md`: 머리에 "게임에 적용됨, 설계 기록" 안내, 아군지원 Needs `spell:support`(D-646), 저지 사격에만·효과 키 `shot_slow`(D-311·D-664), 이동속도 저하 + 저지 표, 화시 Needs ranged·근접사격 Needs no_melee(P-230·D-522), 4.3 데이터 요약 — 명세의 남은 불일치를 결정 번호와 함께 정리.
- `docs/ver6/catalog.json`: 아군지원 needs `spell:support`(D-304·D-646), 저지 fx `shot_slow`·요약(D-311·D-664), 화시 needs ranged·근접사격 needs no_melee(D-522), 몰우전(장풍 2단계) 요약에서 "1단계 +" 삭제(D-307) — 명세 목록을 구현과 맞춤(테스트가 읽는 id·단계·비용·등급은 그대로).
- `docs/ver6/rules-systems.md`: 머리 안내, 이관표 위치 migration.json(D-680)·이관 순서 병종 먼저(D-682), 무작위 연전·필살 제외 목록 RandomSeeds.ExcludedUniques(D-681) — 구현 결정 반영.
- `docs/ver6/codemap.md`: 머리 안내, 몰우전 palm_melee 없음(D-307), 이관표 데이터(D-680), ExcludedUniques(D-681), 새 필드 표에 Data.Migration·RandomSeeds.ExcludedUniques·Skill.Support·Unit.Comeback — 구현 결과와 맞춤.
- `docs/ver6/README.md`: 산출물 표 최신화(tests-X, 코드 쪽 예상값·테스트·이관표, 기록 폴더의 frozen·ERRATA·v6status 등) — 작업 공간 안내.
- `ver5/idea/ver6_concept.md`·`ver5/idea/ver6_officer_styles.md`(본 저장소 `~/orca/mhdemo1/ver5/idea/`, 워크트리에는 없음): 맨 위에 "2026-12-20 게임에 적용됨 — 구현 기준 문서·설계 결정" 한 단락 — 논의 기록 본문은 그대로 두고 기준 문서를 가리킴.
- `internal/core/v6_b_heal_test.go`·`v6_b_buff_test.go`·`v6_e_spell_test.go`·`testdata/v6/expected-S.json`(최종 독립 검증, 정오표 E-6~E-9): B-battle_will-2/double의 a 매력 100·B-virtue-2 InDelta·E-medicine-3의 d 매력 120(사례 준비, 예상값 불변), S-10-4 준비병법 목록에 팔방격(D-141 반영 예상값 정오표) — 사례 쪽 결함 4건(P-340·341·380·381)을 고쳐 v6 사례 719/719.

## 2026-12-19 ver6 육성 개편 — 수정(최종 검증 후)
- `internal/core/api.go`: FogVisionCells가 자기 대상 사거리 강화(저격 준비)로 늘어날 기본 공격 사거리까지 시야로 셈(D-750), Preview가 칸에 쓴 책략의 주 대상을 그 칸의 유닛으로 봄(P-431) — 개편 전 저격(사거리+2 공격)의 시야 복원, 예측 = 실제 첫 타.
- `internal/core/combat.go`: rangeBuff(사거리 강화 값, MaxRangeExtend)를 castSpell과 시야가 함께 씀, 준비병법이 새로 건 사거리 상태에 Prep 표시(원정 등과 합쳐지면 없음)·invertBuffs가 Prep 지움, UnitView.ComebackPercent(재기 누적 %, 내림) — 저격 사거리는 그 사격에만(P-360), 재기 누적 표시(P-430).
- `internal/core/types.go`: Status.Prep(행동이 끝나면 사라질 준비병법 상태) — P-360.
- `internal/core/engine.go`: dropPrep이 Prep 표시된 상태도 지움 — P-360.
- `internal/core/fixfinal_rules_test.go`(새 파일): 저격 시야·칸 대상 예측의 재기·저격 사거리 정리·재기 % 시험 — 최종 수정 회귀 시험.
- `internal/gui/hud.go`·`events.go`: 유닛 창 상태 목록에 "재기 +N%"(comebackText) — P-430.
- `internal/gui/ui_kit.go`: needLabels에 knockback "밀어내기 수단" — 유인 발휘 조건 빈칸(P-470).
- `internal/gui/need_labels_test.go`(새 파일): content.Needs의 모든 토큰에 이름표가 있는지 — P-470 회귀 방지.
- `internal/cli/play.go`: 장수 줄에 "재기 +N%" — P-430.
- `assets/scenario/hero/stage39v.json`: 아군 노병 계열 일반병 8기 Spawn에 Traits [snipe_prep] — B39V 안개 연출의 시야 보존(D-313, 시야 330칸 = 개편 전).
- `assets/data/items.json`: 병법서 13권(manual_relief_support·ward_physical·ward_magic·xushi(허실)·fire_arrow_art·extend_prep·agility_increase·close_shot·pierce·venom·shift_blame·spell_disarm·spell_seal, 값 10,000) — 기본 모드에서 얻을 곳 없는 특성(D-314, D-752).
- `assets/data/shops.json`: 13권을 허도·하비·업·양양·성도 도구점에, 구휼지원은 서주 도구점(14장)에도 — D-314(2부 첫 상점부터, 구휼지원은 1막 후반).
- `assets/data/equipment.json`: 의천검(보법과 함께 25%p·2단계 35%p)·거울갑옷(30%)·청홍검(대상 쪽 네 칸 30%)·백은갑옷(받는 책략 피해 늘 30%) 설명을 효과대로 — P-472.
- `assets/data/skills.json`: 인내·인내 확산(−30%)·교변·교변 확산(−30%) 설명을 상태 효과(D-607)대로 — P-472.
- `internal/content/stock_test.go`·`internal/core/shop_advert_test.go`: 서주·허도 첫 판매 목록에 새 병법서(T-500·T-501) — D-314의 의도된 변경.
- `docs/logic-traits.md`·`docs/data-item.md`·`docs/logic-combat.md`: 7절 1번(NPC만 가진 특성)·병법서 마흔세 권·저격 사거리 정리와 시야·재기 표시·칸 대상 예측 — 코드와 맞춤.
- `internal/core/combat.go`(D-760): 보복 가산을 요극 타격에서 뺌(`x.ordered && !e.sweeping`, 지리활용과 같은 범위) — D-316, 보충 X2 X-reprisal-1. 동결 C-reprisal-5(요극 포함 0.6)는 정오표 대기(P-480).
- `internal/core/fixfinal_rules_test.go`: 자기 차례 요극 타격에 보복 없음 시험 — D-316 회귀 방지.
- `docs/data-item.md`·`docs/logic-combat.md`: 요극에 보복이 붙지 않음 — D-316.

## 2026-12-20 ver6 육성 개편 — 보충 사례 X2(D-530)
- `internal/core/testdata/v6/expected-X.json`: 끝에 보충 사례 X2 11건(허점 행동당 대상 한 번·보복 범위·병법서 획득처·재기 표시 값·칸 대상 책략 예측) 덧붙임, 앞 20사례는 그대로 — 최종 검증의 공백 P-439와 결정 D-316·D-314, 수정 P-430·P-431을 손계산 사례로 고정(하네스가 별도 파일을 받지 못해 같은 파일, D-530).
- `internal/core/v6_x_scope_test.go`·`v6_x_sources_test.go`·`v6_x_aim_test.go`(새 파일): 위 11사례 시험(TestV6X_ExposedOnce·ReprisalScope·ManualSources·ComebackView·CellAim) — 하네스 명령·공개 API(Preview·Observe·UnitView.ComebackPercent)만 씀.
- `docs/ver6/tests-X2.md`(새 파일): 사례 표·분류(PASS 10·FAIL-의도 1 — X-reprisal-1은 D-316 미반영)·판별력 확인 — 사례 문서.
- `internal/core/combat.go`·`internal/core/fixfinal_rules_test.go`·`docs/data-item.md`·`docs/logic-combat.md`(D-761): 바로 위 D-760(보복 요극 제외)을 되돌림 — 오케스트레이터 D-317이 D-316을 철회(보복은 자기 차례 요극 포함, 현행 유지).
- `assets/data/shops.json`(D-762): 성도(31v) 전용 병법서 4권(치명타부여·타격범위 변경·반계·박학)을 강하 보급소(28r)에, 낙양 병법서 4권(군략·부관임명·탈취·속공)을 허도(17장)에도 — D-318(병법서는 연의·가상 두 경로 모두 2부 이후 한 상점 이상).
- `internal/content/stock_test.go`(T-502): 강하(28r) 첫 판매에 병법서 4권 — D-318.
- `assets/data/items.json`·`assets/data/shops.json`(D-763): NPC 전용이던 학습 가능 1단계 15종(돌격·논변·심모·밀집사격·교화·화신·비장·기동전술·사기 증가·개전·방패술·지구전·혼란·엄명·저지)의 병법서를 허도·하비·업·양양·성도에 — D-319(기본 모드에서 얻을 곳 없는 특성 0).
- `internal/content/stock_test.go`·`internal/core/shop_advert_test.go`(T-503·T-504): 허도 첫 판매에 새 병법서 15권 — D-319.
- `internal/gui/uidemo_portraitsheets.go`(D-764): 데모 장수 특성치 900 → max(900, Rules.LearnCost) — 정액 비용 1,000에서도 특성 탭 "배우기" 버튼이 보이게(D-320, TestNarrowSheetRowsSpanTheWindow 순서 의존 실패 제거).
- `docs/data-item.md`·`docs/logic-traits.md`: 병법서 쉰여덟 권·NPC 전용이던 15종 판매(D-319), 7절 1번을 "병법서로만 얻는 특성"으로 — 데이터와 맞춤.
- `internal/core/testdata/v6/expected-X.json`(최종 독립 검증, 정오표 E-11): X-reprisal-1의 자기 차례 요극 K 0.5 → 0.6(at100 50 → 60, calc·decisions D-317) — 철회된 D-316으로 손계산한 보충 사례를 D-317·D-129에 맞춤(다른 사례 바이트 불변).

## 2026-12-19 최근 보물 조사

- result/20261219/recent-treasures-1219-2/summary.md: 몰우전 등 신규 보물 6종과 착용자·효과 정리 — 데이터 통합으로 옮겨진 강화형과 구분.

## 2026-12-19 보물 외형 조사

- result/20261219/treasure-visual-research/summary.md: 보물 9종의 문헌 근거와 디자인 제안 정리 — 게임 효과와 외형을 연결하기 위해.

## 2026-12-19 위군 보물도감 시안

- result/20261219/treasure-nine-design/{index.html,sheet.png,build.py,pixelize.py,template.html,check.py,summary.md}: 몰우전 등 9종 원화와 36×36 아이콘 비교 및 브라우저 검증 — 적용 전 크기와 배경별 시인성 확인.

## 2026-12-19 보물 도트 화풍 비교

- result/20261219/treasure-tone-check/{compare.py,index.html,compare.png,light.png,summary.md}: 기존 UI 시트와 시안 9종을 실제 크기와 3배로 비교 — 색감과 축소 시 가독성 검토.

## 2026-12-19 헌원검 세부 묘사

- result/20261219/xuanyuan-icon-refine/{refine.mjs,헌원검-36.png,index.html,items.html,gallery.html,test.py}: 헌원검 도트의 별자리와 검날·용 장식 명암 복원 및 비교 검증 — 원화의 특징을 작은 아이콘에서도 유지.

## 2026-12-19 검신 윤곽 비교

- result/20261219/blade-contour-review/{contour.mjs,index.html,verify.py,summary.md,*.png}: 헌원검·의천검·고정도·대도 도트의 검신 윤곽과 반사광을 정리한 비교 시안 — 축소 상태의 울렁임 완화.

## 2026-12-19 보물 9종과 기존 검 2종 아이콘 반영

- tools/spritetool/assets/ver5-ui/{sources/item_*.png,settings.json,pixels.json}: 보물 원화 9장과 전용 도트를 추가하고 고정도·의천검 도트를 교체 — 헌원검·대도까지 검신 4종의 승인된 윤곽을 유지.
- ver5/assets/data/equipment.json: 보물 9종에 전용 Icon 연결, 몰우전 설명을 허저가 던지는 돌덩이로 수정 — 공유 그림과 설명 불일치 해소.
- ver5/assets/graphics/ui/{ui.png,ui.json}: 기존 pair_hook 프레임을 보존하고 시트 갱신 — 승인된 11종 외의 기존 UI 픽셀과 좌표 유지.
- tools/illustrations/portraits/cutin_raw/guards/guards.png, ver5/assets/graphics/portraits/cutin/guards.jpg: 기존 guards 초상으로 일기토 컷인 생성 — 필수 설계 검사 중 확인한 B42V 이통의 누락된 병종 초상 보완.
- result/20261219/apply-treasure-icons/{summary.md,icons.json,apply.py,preserve.py,verify.py,treasures.go,capture.sh,captures.png}: 시트 대조 및 획득 화면 기록 — 최종 적용 검증.

## 2026-12-19 보조도구 보강안

- result/20261219/accessory-ideas/summary.md: 상점 보조장비 6종과 보조목표 보물 3종 제안 — 전장별 장비 선택 폭 확대.

## 2026-12-20 머리 위 글자 비교 데모

- internal/gui/uidemo_words.go: 데모 words-image·words-brushfont·words-bodyfont 추가 — 붓글씨 글자판 그림과 대체 글꼴·대사 글꼴의 글씨 느낌을 같은 장면으로 비교하려고.

## 2026-12-20 머리 위 말: 붓글씨 그림과 대사 글꼴 나누기, 탈취 돈 표시

- internal/gui/player.go: 머리 위 말을 say(대사 글꼴)·sayBrush(붓글씨 그림)·sayMoney(초록 "돈 +N")로 나누고, EXP·상태 회복·막음!만 붓글씨로, 방호!·방책!을 막음!으로 통일, plunder 이벤트를 돈으로 표시 — 붓글씨는 바뀌지 않는 낱말만 써서 통일성을 지키고 새 이름이 생겨도 글자를 그릴 필요가 없게(사용자 결정).
- internal/gui/glyph.go·game.go: wordFace(대화창 굵은 명조)·drawWord 추가, 대사 글꼴 말 16 → 24(1.5배), 쌓이는 줄 간격 18 → 27 — 붓 말(22)과 나란히 읽히게.
- internal/core/combat.go: 탈취가 붙은 타격마다 plunder 이벤트(행동자·대상·금액) — 화면이 번 돈을 보여 줄 수 있게.
- internal/cli/play.go: plunder 이벤트를 "탈취: 돈 +N"으로 출력.
- internal/gui/glyph_test.go: 글자판 시험을 붓글씨로 남는 낱말(숫자·+·제1턴·치명·막음!·EXP·상태 회복)만 보도록 — 상태 이름표는 이제 대사 글꼴.
- internal/gui/uidemo_words.go: 데모 words(명조)·words-gothic(비교용 고딕)으로 교체 — 게임과 같은 함수로 모든 종류의 말을 띄워 확인.
- docs/presentation-ui.md: "머리 위 말" 절 추가.
- internal/gui/player.go·glyph.go·glyph_test.go·uidemo_words.go, docs/presentation-ui.md: 상태 회복도 글꼴로, 글꼴을 굵은 UI 고딕(NotoSansKR 700)으로, 데모는 words 하나로 — 사용자가 영상을 보고 고딕과 붓글씨 범위를 확정(2026-12-20).

## 2026-12-20 데모 battle 겹침(CorruptSave)·B28V 곳간 그림 없음

- internal/gui/uidemo.go: pair가 첫 적을 첫 아군 동쪽 칸에 그 칸 임자를 가리지 않고 놓던 것을, pairWith(동·남·서·북 순으로 빈 칸이고 그 적이 들어설 수 있는 칸)로 바꾸고 pairOwn도 이것으로 — damage·words·menu·portrait 데모가 B01(정원지가 관우 동쪽 (7,6)의 상인 장세평과 겹침)·B10(국의가 진도 동쪽 (9,15)의 관우와 겹침)에서 `CorruptSave: unit … shares`로 시작도 못 하던 것. 스테이지 데이터·편집기 시험·실제 게임 배치에는 겹침이 없었다.
- internal/gui/uidemo_portraitbattle.go: 옛 pairOwn(겹친 유닛을 아래 칸으로 밀어 다시 겹칠 수 있던 것) 삭제 — uidemo.go의 pairWith 하나로.
- internal/gui/field_native.go: 곳간 칸('G')의 그림 이름 "granary"(어느 시트에도 없음)를 extra.png의 높은 곳간 "granary_raised"로 — B28V(남양 보급고 급습) 전투 필드를 만들 때 nil 그림으로 패닉, 실제 게임에서도 그 전투가 열리지 않던 것(5bf4146d에서 'G' 칸을 넣을 때 그림을 잇지 않음).
- internal/gui/uidemo_battle_test.go: TestDemoBattleKeepsUnitsApart(모든 스테이지를 데모 battle 경로로 열어 복원되고, pair가 적 하나만 아군 옆 칸으로 옮기는지; -short는 B01·B02·B10), TestEverySiteHasAPicture(모든 거점 칸 글자에 그림이 있는지) 추가 — 같은 겹침과 그림 빠짐이 다시 생기지 않게.
- internal/core/battle_goals_test.go: TestEveryStageRestoresOnceDeployed가 start 뒤에 배치 계획대로 출진시킨 다음에도 복원되는지 보게 — 실제 경로의 배치가 스테이지 유닛과 겹치지 않음을 지키려고.

## 2026-12-21 백문루 1안 쿼터뷰

- docs/intro_new_concept/README.md, result/20261221/baimen-quarter/draw.py, design.md, 1.png, 1@2.png: 성벽 위 여포와 침수된 장터를 한 화면에 배치 — 2대1 쿼터뷰에서 시선과 가림 확인.

- docs/intro_new_concept/README.md, result/20261221/baimen-mist/{design.md,draw.py,index.html,mist.png,mist@2.png}: 백문루 1안의 카메라를 당기고 장터 수면에 안개 추가 — 여포와 성 아래 장터의 높이 차이를 강조한다.
- docs/intro_new_concept/README.md, result/20261221/baimen-ji, lubu-combat-ref: 별도 월아 시안과 전투 대기 원형 비교 — 무기 중복과 투구 깃 가림 확인.
- result/20261221/{baimen-upright,baimen-short}/draw.py 및 PNG, docs/intro_new_concept/README.md: 전투 날을 세운 뒤 전체 길이를 53px에서 35px로 조정 — 여포의 키와 비례를 맞춘다.

## 2026-12-21 백문루의 비 타이틀 적용

- ver5/tools/title_reel/baimen.py, ver5/assets/graphics/effects/baimen.png, baimen.idx: 35px 방천화극 시안을 3초 반복 타일로 제작 — 여포를 고정하고 비와 낙숫물, 파문, 깃만 움직인다.
- ver5/internal/gui/title_reel.go, title_coalition.go, title_coalition_test.go: 16장부터 백문루 재생 및 세로 구도 조정, 프레임 회귀 검사 — 서주와 당양 사이에 넣고 메뉴 위에 여포를 보인다.
- docs/intro_new_concept/README.md, result/20261221/baimen-apply/: 재생성 경로와 가로·세로 캡처, 24장 삼고초려 두 후보 기록 — 다음 구도 검토를 이어간다.
- result/20261221/longzhong-wait/{wait.go,render.sh,index.html,game}, docs/intro_new_concept/README.md: 삼고초려 1안의 전경과 근경을 데모로 캡처 — 유비와 두 아우의 거리 및 초가 가림을 비교한다.
- result/20261221/longzhong-spring/{wait.go,render.sh,check.sh,index.html,spring.mp4}, docs/intro_new_concept/README.md: 삼고초려 2안 전경에서 햇살과 댓잎을 8초 주기로 재생 — 세 사람의 기다리는 자세를 유지하며 봄날의 움직임을 검토한다.
- result/20261221/longzhong-breeze/{wait.go,render.sh,check.sh,index.html,spring.mp4}, docs/intro_new_concept/README.md: 나무와 세 사람의 움직임을 살리고 잎의 회전과 등속 이동을 교체 — 융중 전경의 도트와 동작 리듬을 맞춘다.

## 2026-12-21 융중 초가와 마당

- ver5/assets/graphics/maps/S_vil_peace.json, ver5/tools/scene_maps/longzhong.py: 두 초가를 한 울타리로 감싸고 길에서 두 집까지 흙길을 연결했다. 현재 수목·밭·출구 배치와 _mapfmt를 생성기에 반영했다 — 세 차례 방문과 재방문에서 같은 마당을 쓰고 재생성해도 유지한다.
- ver5/assets/scenes/ch24.json, ascii/c23-visit1.txt, c23-visit2.txt, c24-cottage3.txt: 관우와 장비는 길에서 우상을 보고 동자는 옆으로 비키며 제갈량이 문에서 유비 앞으로 나온다 — 울타리와 사람을 통과하지 않고 서로 마주 보게 한다.
- docs/intro_new_concept/README.md, result/20261221/longzhong-yard/: 2안의 움직임을 유지한 타이틀과 본편의 세 계절을 캡처했다 — 시선과 입구를 확인한다.

## 2026-12-21 융중 타이틀 적용

- S_dingjun_camp.json, S_fushui_camp.json, S_shu_fork.json: 값은 그대로 두고 표준 형식으로 저장했다 — 맵 저장 형식 검사를 통과한다.
- explore22_xiangyang.json, explore28v_xiangyang.json, explore37r_fancheng.json: 양양 도구점과 주점 점원을 출입구 옆으로 옮기고 번성 병력의 승선 사유를 기록했다 — 상점으로 접근할 수 있게 하고 빈 진영의 설정을 명시한다.
- title_reel.go, title_coalition.go, longzhong.png, longzhong.idx: 24장부터 당양 해금 전까지 융중 전경 80장을 8초간 반복한다 — 우상을 보는 관우와 장비, 유비와 초가를 가로·세로 구도에 담는다.
- title_coalition_test.go, docs/intro_new_concept/README.md, longzhong.zip: 해금 순서와 반복 주기, 배속을 검사하고 재생성 원본을 보관했다 — 분기별 타이틀 전환을 검증하고 재현한다.

- docs/intro_new_concept/README.md, result/20261221/changban-options-2/options.go, render.sh, review.sh: 장판교 세 화각을 게임에서 캡처했다 — 조운 다음 장비와 추격군의 대치 구도를 고른다.
- docs/intro_new_concept/README.md, result/20261221/changban-vector/layout.py, bridge.svg: 1안의 장판교를 2대1 벡터로 구성했다 — 다리를 비워 장비와 선봉의 대치를 보여준다.
- result/20261221/changban-center/layout.py, bridge.svg, docs/intro_new_concept/README.md: 목교 양끝을 흙길까지 연장하고 장비를 중앙으로 옮겼다 — 양안과 이어진 다리에서 길을 막는 구도다.
- result/20261221/changban-offset/layout.py, bridge.svg, docs/intro_new_concept/README.md: 장비와 흑마만 좌하단으로 판자 두 칸 옮겼다 — 선봉과의 간격을 조금 넓힌다.
- result/20261221/changban-army/layout.py, bridge.svg, docs/intro_new_concept/README.md: 장판교 중앙을 화면 좌하단에 두고 우상단에 보병과 기병을 배치했다 — 장비와 대군의 규모 차이를 강조한다.
- result/20261221/changban-front/layout.py, bridge.svg, docs/intro_new_concept/README.md: 다리 앞 기병 두 줄을 배치하고 인물과 말 크기를 맞췄다 — 선봉과 장비가 같은 축척에서 대치하도록 한다.
- .agents/skills/title-intro/SKILL.md, docs/intro_new_concept/README.md, result/20261221/changban-bank/layout.py, bridge.svg: AI 그림에 첨부할 벡터와 타일·전투 스프라이트를 명시하고 나무 밑동과 그림자를 둑 위로 옮겼다 — 물 위에 나무가 서는 오류를 막고 시안 제작 순서를 분명히 한다.
- docs/intro_new_concept/README.md, result/20261221/changban-ai/preview.png, refs.sh, prompt.txt: 수정 벡터와 장판교 게임 화면 및 세 전투 도트를 참조해 AI 시안을 만들었다 — 장비와 기병 선봉의 대치 구도를 검토한다.
- result/20261221/changban-dot/terrain.js, capture.sh, compose.py, bridge.png, docs/intro_new_concept/README.md: 장판교 지형과 장비·친위대·근위병을 승인 구도에 맞춰 배치했다 — 모션 전에 실제 도트의 비율과 간격을 검토한다.
- result/20261221/changban-leaders/compose.py, verify.py, docs/intro_new_concept/README.md: 선두 친위대 세 기의 갑옷과 말, 장식에 테마색을 입혔다 — 진영색을 유지하며 적 장수를 구별한다.
- result/20261221/changban-motion/motion.py, bridge.mp4, docs/intro_new_concept/README.md: 장비의 창 들기와 군세 대기, 수목과 강물의 8초 반복을 제작했다 — 장수 세 명의 테마색과 양군의 거리를 유지하며 대치를 표현한다.

## 2026-12-21 장판교 교대 재생

- title_reel.go, title_coalition.go, changban.png, changban.idx: 당양 768틱과 장판교 480틱을 교대하고 전환 양쪽 12틱씩 배경을 어둡게 했다 — 장판파 이후 두 장면을 모두 보여 주고 세로 메뉴 위로 장비가 보이게 한다.
- title_dangyang_test.go: 장판교 구간과 전체 주기, 퇴장 시 해제를 검사한다 — 양 경로에서 배속과 재진입을 확인한다.
- docs/intro_new_concept/README.md, changban.zip, result/20261221/changban-apply/redcliff.py: 재생성 자료와 적벽 벡터 세 안을 기록했다 — 화공의 어느 순간을 보여줄지 비교한다.

- result/20261221/dangyang-2x/render.sh, verify.sh, docs/intro_new_concept/README.md: 당양만 2배로 낮춘 메뉴 영상을 캡처했다 — 본편 5.3배와 화각을 비교한다.
- result/20261221/dangyang-4x/render.sh, verify.sh, docs/intro_new_concept/README.md: 조운 4배 타이틀을 녹화하고 양쪽 영상을 검증했다 — 2배 및 본편 5.3배와 비교한다.

## 2026-12-21 당양과 장판교 타이틀 보관

- title_reel.go, uidemo_title.go: 당양과 장판교 교대 재생을 titledangyang 데모로 한정했다 — 본편 타이틀에서만 빼고 기존 연출과 자산을 보존한다.
- title_coalition_test.go, title_fancheng_test.go, title_dangyang_test.go: 기본 타이틀의 융중 유지와 번성 우선순위, 전용 데모의 양 경로 재생을 검사한다 — 이전 연출도 계속 검증한다.
- docs/intro_new_concept/README.md, result/20261221/title-to-redcliff/contact.py: 적벽 화선 접촉 구도를 추가했다 — 황개의 화공이 시작되는 순간을 검토한다.
- result/20261221/redcliff-compare/index.html, refs.sh, 3/preview.png, 4/preview.png, docs/intro_new_concept/README.md: 적벽 진채 화재와 화선 충돌을 별도의 AI 그림으로 제작했다 — 같은 게임 자료로 두 구도를 비교한다.
- result/20261221/redcliff-ferry/layouts.py, index.html, docs/intro_new_concept/README.md: 실제 맵의 나루와 선단에 맞춰 두 안을 다시 구성했다 — 큰 돛을 빼고 잔교로 육지와 물을 잇는다.
- result/20261221/redcliff-1x/draw.py, terrain.js, capture.sh, index.html, docs/intro_new_concept/README.md: 육구 안개전 전선과 게임 타일을 1280×850에 1배 배치했다 — 나루 화재와 함대 화공의 규모를 같은 화면에서 비교한다.
