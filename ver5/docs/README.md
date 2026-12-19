# 문서 색인

문서 이름은 `<분류>-<기능>.md`다. 분류는 다음과 같다.

| 분류 | 맡는 것 |
|---|---|
| logic | 게임이 어떻게 돌아가는가(규칙과 처리 순서) |
| data | 그 위에 어떤 데이터를 태우는가(데이터 형식과 내용) |
| presentation | 화면, 연출, 그림 |
| tools | 에디터와 빌드 |
| system | 구조, 저장 |

규칙은 세 가지다.
- 분류 문서는 **현재 코드와 데이터가 하는 일만** 현재형으로 쓴다. 값이 다르면 문서 3~4줄에 적힌 기준(코드·데이터)을 따른다.
- 한 사실은 한 문서에만 쓰고 나머지는 링크한다.
- 앞으로 할 일은 `todo/`, 작업 중 plan은 `temp/`(git ignore), 결정과 이유는 [history.md](history.md)에 쓴다.

## 방향과 이야기

| 문서 | 내용 |
|---|---|
| [design.md](design.md) | 게임 방향, 성장·재미 목표, 설계 원칙 |
| [story/README.md](story/README.md) | 이야기 문서 위치와 기본 줄거리·후속 결정·3장 초안의 관계 |
| [fullstory.md](story/fullstory.md) | 전체 이야기: 기획, 인물, 공통부 1~24, 연의·가상모드 |
| [story-branches-outline.md](story/story-branches-outline.md) | 장판파 이후 연의·가상모드의 전투와 사이 이야기 작업용 얼개, 최신 사용자 결정 |
| [story-writing.md](story-writing.md) | 이야기·대사 쓰는 법: 기조, 서사·대사·연출 원칙, 작업 순서 |
| [history.md](history.md) | 설계 결정과 이유 |

## logic

| 문서 | 내용 |
|---|---|
| [logic-combat.md](logic-combat.md) | 전투 흐름, 능력치, 피해 계수·명중·치명·연타, 병법·MP, 행동 순서·격퇴 후속, 회복, 버프, 지형 |
| [logic-growth.md](logic-growth.md) | 경험치, 레벨·특성치, 승급, 부관 |
| [stage_lv_balance.md](stage_lv_balance.md) | 스테이지 레벨 정책, 적 수, 재는 법 |
| [balance-battle.md](balance-battle.md) | 전투 밸런스 정리본(사본): 규칙·병종·특성·책략·장비·인물·1~10판 짜임과 계산 수치 |
| [balance-traits-sim.md](balance-traits-sim.md) | 특성 대결 시뮬레이션: 같은 병종끼리 한쪽만 특성을 줬을 때의 승률·남은 병력 차이 |
| [logic-traits.md](logic-traits.md) | 특성 단계·학습·계통 무료 특성·병법서·준비병법·발휘 조건·책략 계통·병종 학습 풀·고유 후보·부관 |
| [logic-duel.md](logic-duel.md) | 일기토 규칙 |
| [logic-battle-event.md](logic-battle-event.md) | 전투 이벤트와 승패 판정 |
| [logic-campaign.md](logic-campaign.md) | 진행 구조, 출전·배치, 보상 |
| [ver6/README.md](ver6/README.md) | ver6 육성 개편(2026-12-20 적용)의 설계 기록: 특성·시스템 명세, 특성 목록(catalog.json), 코드 지도, 테스트 설계. 지금 규칙은 위 logic 문서가 기준 |

## data

| 문서 | 내용 |
|---|---|
| [data-scenario-node.md](data-scenario-node.md) | 시나리오 노드·스테이지·이벤트 JSON 필드 |
| [data-map.md](data-map.md) | 맵 문서 형식과 저장 |
| [data-character.md](data-character.md) | 장수 열전 |
| [data-item.md](data-item.md) | 장비와 아이템, 대장간 강화, 병법서 |
| [data-speech-style.md](data-speech-style.md) | 장수별 말투 |

## presentation

| 문서 | 내용 |
|---|---|
| [presentation-ui.md](presentation-ui.md) | 전장 HUD, 조작, 배치 화면, 화면 확인 방법 |
| [presentation-scene.md](presentation-scene.md) | 장면 연출, 초상, assets/scenes |
| [presentation-scene-ride-fight.md](presentation-scene-ride-fight.md) | 달리며 싸우는 장면 만들기(26장 당양 돌파): 이야기·맵·말 위 장면 도트·엔진 `Gait`·한 시계 연출 생성기·확인·지적과 고친 것 |
| [presentation-scene-action.md](presentation-scene-action.md) | 장면 액션: 점프, 쓰러짐, 일기토, 교전 — 지켜야 할 것, 엔진 단계, 생성 도우미와 검사 |
| [presentation-faction-look.md](presentation-faction-look.md) | 세력이 한눈에 읽히게: 인물 비전투 도트, 병사 표식, 세력 색, 무대 소품, 외침 글자(황건적 사례) |
| [presentation-facing.md](presentation-facing.md) | 인물이 바라보는 방향: 전투 시작 방향(전투 목표), 이벤트 이동 뒤 방향, 출진 칸 순서, 점검 순서 |
| [presentation-explore.md](presentation-explore.md) | 탐험: 전투 사이에 걷기·대화·이벤트·상점·출진, exploreNN.json, 형식 2 둘러보기 |
| [presentation-duel.md](presentation-duel.md) | 일기토 연출 |
| [presentation-sprite.md](presentation-sprite.md) | `.spr` 형식과 태그 색 |
| [presentation-replay.md](presentation-replay.md) | 클레임 리플레이: 규칙은 턴제, 화면은 동시 재생 |
| [ui-mockup/](ui-mockup/README.md) | 전장 UI 시안(움직이는 HTML)과 확정 항목 |

## tools / system

| 문서 | 내용 |
|---|---|
| [tools-editor.md](tools-editor.md) | 맵 에디터, 도트 에디터 |
| [tools-autoplay.md](tools-autoplay.md) | 자동 플레이 AI: 매우 어려움 캠페인을 두는 네 AI, 평가 기준, 결과 |
| [tools-ai-deep-weights.md](tools-ai-deep-weights.md) | 상황 적응형 AI 가중치 딥러닝 (`ContextWeightNet`) 구조·학습·OOD 검증 백업 |
| [tools-scene-viewer.md](tools-scene-viewer.md) | 모든 장면 맵을 같은 기준으로 보는 브라우저 뷰어 |
| [tools-build.md](tools-build.md) | 에셋 빌드 명령, Android 빌드 |
| [system-architecture.md](system-architecture.md) | 패키지 구조, 데이터 번들, 결정성 |
| [system-save.md](system-save.md) | 저장, 자동 저장, 호환, 규칙 이관 |
| [system-chronicle.md](system-chronicle.md) | 지난 이야기: 도달한 장·전투마다 숨은 저장, 갈림길(갈래별 기록), 다시 하기 |

## 해야 할 일

| 문서 | 내용 |
|---|---|
| [todo/engine.md](todo/engine.md) | 시나리오 1~20을 위한 엔진 작업(미구현 설계) |
| [todo/graphics.md](todo/graphics.md) | 일러스트·초상·스프라이트·배경·타일·효과 |
| [todo/data.md](todo/data.md) | 시나리오·장수·일기토·아이템·맵·밸런스 데이터 |
| [todo/treasure-ideas.md](todo/treasure-ideas.md) | 보물 아이디어 참고 자료 |
| [todo/vram.md](todo/vram.md) | GPU 메모리(텍스처)·아틀라스 줄이기, 재는 도구 |

정리 전 옛 문서는 `../docs_old/`에 있다.
