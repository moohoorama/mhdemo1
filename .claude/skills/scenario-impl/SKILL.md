---
name: scenario-impl
description: 확정된 시나리오·전투 기획안(scenario-plan 산출물)을 실제로 구현하고, rule AI 캘리브레이션으로 목표 난이도를 맞추며, 전투맵·탐험맵·시나리오 씬 PNG와 80% 승률 레벨 클리어 MP4를 포함한 최종 리포트 MD를 생성하는 스킬. "기획대로 구현해줘", "시나리오 구현", "스테이지 구현하고 영상까지 만들어줘" 등의 요청에 사용.
---

# 시나리오·전투 구현 및 검증 (`scenario-impl`)

`scenario-plan`에서 확정된 기획안을 바탕으로 실제 게임 데이터·맵·탐험·씬·스테이지를 구현하고, **목표 난이도(하/중/상)를 `rule` AI로 검증**한 뒤 **PNG + 클리어 MP4 리포트**까지 완성하는 스킬이다.

## 0. 전제 및 세부 스킬 연계

- 확정된 기획서(`result/YYYYMMDD/<ch>-plan/plan.md` 및 `map_overview.svg`)를 먼저 읽고 **목표 난이도 등급**과 **불변 컨셉 목록**을 확인한다.
- 영역별 세부 작업은 기존 프로젝트 스킬의 규칙을 그대로 따른다:
  - 전투맵: `.claude/skills/battle-map/SKILL.md`
  - 탐험맵(신규 제작 시): `.claude/skills/towngen/SKILL.md`
  - 대사·스토리 편집: `.claude/skills/script-edit/SKILL.md` + `ver5/docs/story-writing.md` + `ver5/docs/data-speech-style.md`
  - 씬 연출: `.claude/skills/scene-staging/SKILL.md` + `ver5/docs/presentation-facing.md`
  - 일기토: `.claude/skills/duel-authoring/SKILL.md`
  - 신규 아이템 아이콘: `.claude/skills/item-icon/SKILL.md`
  - 스테이지 디버깅: `.claude/skills/stage-debug/SKILL.md`

## 1. 구현 순서

1. **캐릭터·장비·상점 데이터**
   - 신규 인물(`ver5/assets/data/characters_story.json`), 신규 보물/장비(`equipment.json`, `traits.json`), 상점(`shops.json`, `items.json`)을 추가한다.
   - 신규 장수의 `Traits`/`Learn`은 소속 병과 고유 특성과 중복되지 않게 설정한다(`TestOfficerTraitsDoNotDuplicateOwnClass`).
   - 신규 아이템 아이콘이 필요하면 `item-icon` 스킬로 제작해 `ver5/assets/graphics/ui/`에 반영한다.
2. **전투맵 제작 (`battle-map`)**
   - `map_overview.svg`를 바탕으로 `ver5/tools/mapgen/layouts/hero/mapNN.txt`를 작성하고 `python3 tools/mapgen/mapgen.py`로 `mapNN.json`을 생성한다(선박 등 `Props`가 있으면 주입).
   - **자연 지형화 및 타일 다양성 원칙 (필수)**:
     - 산맥(`n--`/`u--`/`U--`), 강변(`w--`/`s--`), 숲(`gt-`), 도로(`l--`)가 사각형·직각 블록이나 자로 잰 일직선(T자·ㄱ자)으로 딱딱하게 끊기지 않도록 **유기적인 곡선 도로·비정형 능선·굽이치는 강변**으로 설계한다(성벽 `c--`·목책 `gz-`만 직각 유지).
     - 넓은 평지(`g--`)가 단색으로 밋밋하게 비지 않도록 길 밖 초원·가장자리 곳곳에 **비정형 구릉(`u--`), 흩뿌려진 낱개/군락 숲(`gt-`), 바위(`d-r`), 물웅덩이(`g-w`), 길목 촌락(`gv-`), 성내 가옥(`iv-`)** 등 자연 타일과 지형 디테일을 고르게 섞어 단조로움을 없앤다.
     - `battlecanvas` PNG 육안 검수 시 직각 격자 도로·단조로운 초원 반복이 보이면 구현을 끝내지 말고 즉시 자연 지형으로 다듬는다.
   - **병종별 지형 보정(`ver5/assets/data/terrain.json`) 사전 확인 (필수)**: 진영 내부·방어선·공격로 타일을 정하기 전에 `terrain.json`의 병종별 보정을 확인한다. 특히 기병은 황무지(`d--`)에서 `Factor 0.9 / Cost 2` 불이익을 받으므로 진영 바닥을 무조건 `d--`로 채우지 말고, 아군 주력 병종(기병·보병 등)이 자기 진영 안에서 불리해지지 않도록 평지(`g--`, 기병 `1.05/Cost 1`)·길(`l--`)·입구 안쪽 주둔지(`lk-`, `1.1/Cost 1`)를 전술적으로 배치한다.
   - 나침반(`NE=북 / SE=동 / SW=남 / NW=서`), 1칸 단일 성문, 외곽 경계에 성벽/울타리 금지, 진입 경로 핍진성(도로 또는 배)을 확인한다.
3. **탐험맵·탐험 파일·스토리·씬**
   - **탐험·장면 맵(`S_*.json`)은 이미 해당 지역·장소의 전용 맵이 있을 때만 재사용**한다. 새로운 지형·장소라면 기존 다른 지역 맵을 억지로 재활용하지 말고, 그 지형의 실제 모습·지역 상징(화북·중원·회남·강남·파촉 건물·나무·색감)·스토리 묘사를 반영해 전용 맵을 새로 제작한다(`towngen` 또는 전용 `S_*.json` 제작 + `graphics/index.json` 등록). 관문·산악 진지처럼 우회를 막아야 하는 맵은 외곽 비보행 타일(`g`/`h`)로 보행 경계를 봉쇄한다.
   - `storyNN.json`, `exploreNN_*.json`, `chNN.json`, `scenario.json` 및 직전 챕터 연결 링크를 작성한다.
   - 모든 등장인물의 `Facing`을 명시하고, 부재 동료는 `Whereabouts`에 기록한다.
4. **전투 스테이지 (`stageNN.json`)**
   - `ver5/docs/stage_lv_balance.md`에 따라 `Rank`/`Shift`로 병력을 설정한다(레벨 하드코딩 금지).
   - **군 이름(`Armies[].Name`)은 반드시 지난 시나리오(`ver5/assets/scenario/hero/stage*.json`)를 읽고 그 작법(예: `유비군`, `익주군`, `조조군` 등 간결한 세력명)을 따른다.** 임의로 `~지원대`, `~별동대` 같은 어색한 군명을 붙이지 않는다.
   - 승리·패배 조건, 보조목표, 일기토(HP 임계값 강제 금지), 이벤트·증원·AI 정책을 기획안대로 구현한다.

## 2. 정적·연출 검증 (필수 게이트)

`ver5/`에서 아래 검증을 모두 통과시킨다:
```bash
# 1) 디자인·스토리·씬 정적 감사
make test-design

# 2) 금지 어휘 0건 확인
uv run tools/storydb/storydb.py jargon

# 3) 전장 시선·배치 검증
go run ./cmd/_facecheck <STAGE_ID>
```
- 엔진·UI 코드까지 수정했다면 `make test-bug`도 함께 통과시킨다.
- `ver5/cmd/srpg-cli -slot 9`로 스토리 순서·탐험 트리거·전투 배치를 한 번 흐름대로 점검한다.

## 3. 난이도 캘리브레이션 & 컨셉 보호 규칙

`ver5/`에서 `rule` AI(`hard`, 80% 승률 기준)로 난이도를 측정한다:
```bash
go run ./cmd/_autoplay calibrate -player rule -route <romance|virtual> -stage <STAGE_ID> -trials 5 -target 4 -par 4
```

### 목표 난이도 등급표 (스테이지 기준 레벨 대비 오프셋)
- **하**: `-2 ~ +1`
- **중**: `+2 ~ +5`
- **상**: `+6 ~ +10`

### 조정 원칙 및 중단 규칙 (CRITICAL)
- 측정된 오프셋이 기획된 등급 범위를 벗어나면, **기획안의 불변 컨셉을 해치지 않는 선**에서 `Rank`/`Shift`, 병력 수, 증원 타이밍, 지형/보급, AI 정책, 턴 제한 등을 조정하고 재측정한다.
- **중단 규칙**: 기획안의 핵심 컨셉(전장 구도, 세력 관계, 특수 기믹, 보조목표 의도 등)을 어겨야만 목표 난이도를 맞출 수 있다고 판단되면 **임의로 컨셉을 수정하지 말고 즉시 구현을 중단한 뒤 사용자와 의논한다.**

## 4. 캡처(PNG) 및 클리어 영상(MP4) 생성

모든 캡처와 영상은 `result/YYYYMMDD/<ch>-impl/`에 저장한다. `ver5/`에서 실행하며 `_uidemo-vm`은 `caffeinate -d -i`로 감싼다.

1. **전투맵 1x 전체 PNG**
   ```bash
   caffeinate -d -i go run ./cmd/_uidemo-vm -ui battlecanvas -stage <STAGE_ID> -frames 5
   # 생성물: ver5/reports/uidemo/battlecanvas/<STAGE_ID>.png → result 폴더로 복사
   ```
2. **탐험맵 PNG**
   - 탐험 전용 맵(`S_*.json`)을 `scenemap` 또는 `explore` 데모로 캡처해 PNG로 저장한다(기존 untracked 파일 덮어쓰기를 피하기 위해 항상 새 `-out reports/uidemo/<ch>-explore` 지정).
   ```bash
   caffeinate -d -i go run ./cmd/_uidemo-vm -ui explore -node <EXPLORE_NODE_ID> -frames 60 -at 30 -out reports/uidemo/<ch>-explore
   ```
   (전용 맵 전체 조감도가 필요하면 `scenemap` 캡처도 함께 첨부한다.)
3. **주요 시나리오 씬 PNG**
   - 반드시 새 `-out` 폴더를 지정해 덮어쓰기 프롬프트를 방지한다.
   ```bash
   caffeinate -d -i go run ./cmd/_uidemo-vm -ui scenenode -stage <NODE1>,<NODE2>,... -out reports/uidemo/<ch>-scenes
   ```
   - 핵심 대사·연출 프레임(등장, 갈등, 출진, 전후 정리 등)을 선별해 `result` 폴더로 복사한다.
4. **80% 승률 기준 레벨 클리어 MP4 (`rule` AI)**
   - 캘리브레이션에서 80% 승률(4/5 이상)을 달성한 레벨 `<WIN_LEVEL>`로 승리 트레이스를 기록한 뒤 60fps MP4로 렌더링한다:
   ```bash
   go run ./cmd/_autoplay trace -player rule -route <romance|virtual> -stage <STAGE_ID> -level <WIN_LEVEL> -want-win -out reports/autoplay/<stage_id>_win.jsonl
   caffeinate -d -i go run ./cmd/_uidemo-vm -ui autoplay -stage <STAGE_ID> -trace reports/autoplay/<stage_id>_win.jsonl -frames 60000 -mp4 ../result/YYYYMMDD/<ch>-impl/<stage_id>_clear.mp4
   ```
   - MP4 생성 후 `read_file`로 캡처 PNG들을 직접 육안 확인해 UI 잘림, 시선 오류, 외곽 벽 돌출 등이 없는지 검증한다.
   - **Google Drive 업로드 (`srpgtemp`)**: 드라이브 업로드가 가능한 환경이면 생성한 MP4를 Google Drive의 `srpgtemp` 디렉토리에 업로드해 공유 링크를 리포트·보고에 포함하고, `srpgtemp` 디렉토리 내 **1주일(7일) 이상 지난 파일은 삭제**해 정리한다.

## 5. 최종 리포트 작성 및 기록

1. `result/YYYYMMDD/<ch>-impl/report.md`를 작성한다. 아래 항목을 반드시 포함한다:
   - **구현 요약**: 변경 파일, 기획안 대비 일치 여부 및 조정 내역
   - **검증 결과**: `test-design`, `jargon.tsv`, `_facecheck`, `autoplay calibrate` 수치(기준 레벨, 오프셋, 승률, 평균 턴 수, 목표 등급 달성 여부)
   - **전투맵 PNG** 임베드 (`![전투맵](./battlemap.png)`)
   - **탐험맵 PNG** 임베드 (`![탐험맵](./explore.png)`)
   - **시나리오 씬 PNG** 임베드 (핵심 장면별 캡션 포함)
   - **80% 승률 레벨 클리어 MP4** 링크 (`[전투 클리어 영상 (LvXX, rule AI)](./<stage_id>_clear.mp4)`)
2. `ver5/docs/history.md`에 변경 파일과 의도를 기록한다(`파일이름: 수정내역 — 의도`).
3. 사용자에게 `result/YYYYMMDD/<ch>-impl/report.md` 경로와 핵심 검증 결과를 보고한다.
