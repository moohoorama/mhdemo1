---
name: scenario-polish
description: 평가자·시나리오 라이터·연출가 3개 서브에이전트가 협업하여 저평가(또는 지정) 챕터의 대본을 작성·재작성·보강하고 정합성 검증(4.5점 이상)을 거친 뒤, 사용자 승인 후 게임 연출(story/scenes/stage) 구현→스샷·영상 캡처→라이터 검수→최종 영상 납품까지 수행하는 스킬. "시나리오 작성", "시나리오 재작성", "시나리오 보강해줘", "챕터 재작성", "12장 해줘", "38r 재작성하고 연출해줘", "/scenario-polish" 요청 시 반드시 사용.
---

# Scenario Polish Pipeline (`scenario-polish`)

평가자(Evaluator) · 시나리오 라이터(Scenario Writer) · 연출가(Scene Director) 3개 서브에이전트 협업으로 챕터 대본 보강부터 실제 게임 연출·영상 검수까지 완료하는 워크플로다.

## 에이전트 역할

| 역할 | 서브에이전트 타입 | 책임 |
|---|---|---|
| **평가자 (`Evaluator`)** | `research` | ① 보강 대상 챕터 선정(`scenario-eval` 기반) ② 대본 심사: 문학성/장면화(4.5점 이상) + **전체 스토리 정합성(`storydb`, `fullstory.md`, 전후 챕터, 호칭·관직·분기·`jargon.tsv`)** 충돌 검사 |
| **시나리오 라이터 (`Scenario Writer`)** | `research` | ① `story-writing.md`·`data-speech-style.md`·`presentation-scene.md` 기반으로 대본+연출 지문 작성 ② 평가자 4.5점 이상 통과까지 수정 ③ 연출가가 찍은 **스샷·영상을 직접 보고** 의도대로 연출됐는지 검수·수정 지시 |
| **연출가 (`Scene Director`)** | `self` | ① 승인된 대본+지문을 `story*.json`·`assets/scenes/chNN.json`(필요 시 `stage*.json`·새 장면맵/도트)으로 구현 ② `make test-design` 통과 ③ `cmd/_uidemo-vm`으로 스샷(PNG)·영상(MP4) 캡처 ④ 라이터 수정 지시 반영 |

---

## 실행 워크플로

### Phase 0. 대상 챕터 선정
- 사용자가 챕터를 지정했으면 그 챕터를 대상으로 한다.
- 지정하지 않았으면 `Evaluator`가 최신 `scenario-eval` 결과(`python3 ver5/tools/export_scenario_yaml.py` 후 확인)에서 가장 점수가 낮은 챕터(1.0~2.0점)를 골라 제안한다.

### Phase 1. 대본 집필 & 정합성·품질 심사 (목표: 4.5점 이상 + 충돌 0건)
1. **초안 집필 (`Scenario Writer`)**:
   - **기존 대상 챕터 대사 원문 참조 금지 (백지 집필 원칙)**: 기존 `storyNN.json` · `stageNN.json`의 대사를 읽고 부풀리면 기존 요약본의 어색한 문장과 위키백과식 인물 설명이 그대로 남는다. 라이터에게는 **이 챕터의 상황·목적·등장인물·전후 연결 조건 브리핑**만 전달해 백지에서 자연스럽게 집필하게 한다. (시스템 노드·`join`/`leave`·트리거 정합성은 `Evaluator`와 `Scene Director`가 맞춘다.)
   - **집필 전 필수 단계 — 인물별 상황·감정·대응 설계**: 대사를 쓰기 전에, 장면마다 등장인물 각자가 **① 지금 처한 상황, ② 내면 감정(공포·당황·분노·부정·체념 등), ③ 그 인물다운 즉각적 대응**을 먼저 정리한다. 모든 인물이 침착하게 보고서처럼 말하는 "담백한 설명 톤"을 절대 피한다.
   - `ver5/docs/story-writing.md`, `ver5/docs/data-speech-style.md`, `ver5/docs/presentation-scene.md`를 참고해 **대사·나레이션 + 연출 지문**(`[연출: 맵, 시간대, 자세, 이동, Strike/Arrow/Effect, 카메라]`)을 작성한다.
   - 사건 중요도에 따라 기존 맵/도트 재사용 여부 또는 새 장면맵/도트 추가 필요 여부를 명시한다. **특히 핵심 명장면에서는 사용자 요청이나 라이터 판단에 따라 `class-sprite-3d` 파이프라인으로 전용 도트 스프라이트나 초고밀도 모션(60fps 1프레임당 1컷 = `17ms` 다중 프레임, 예: 38r 관우 24프레임 `slash_r`) 신규 제작을 적극 제안할 수 있다.**
   - **게임 대본 필수 6원칙**:
     1. **말줄임표(`……`) 남발 금지**: 소설이 아니라 게임 대화창이므로 습관적 `……`를 배제하고 짧고 단단한 문장으로 끊는다(극적 침묵 1~2곳만 예외).
     2. **인물의 처지에 맞는 현실적 반응**: 피해자·민간인에게 상황 해설자 역할을 맡기지 말고, 공포·도주·체념 같은 현장 반응(Show)으로 표현한다.
     3. **인과 순서 준수 & 변명 톤 배제**: 배경을 모르는 인물이 앞서 추측하거나, 참모가 장황하게 변명하지 않게 사실만 담백하게 짚고 감정 반응으로 잇는다.
     4. **전투 대사 경량화**: 전투(`stage*.json`) 이벤트 대사는 흐름을 끊지 않도록 이벤트당 1~2줄(전체 10~12줄 안팎)로 짧고 굵게 쓴다.
     5. **한자 병기 금지**: `TestLinesHaveNoHanja` 테스트를 통과하도록 `조(曹)` 같은 괄호 한자 병기를 쓰지 않고 순수 한글로만 작성한다.
     6. **연도·연호·시간 경과 표기 금지**: 작중 사건을 의도적으로 재배치했으므로 `건안 이십사년`, `해가 바뀌어`, `이듬해 봄`, `그해 겨울` 같은 구체적 연도·연호·시간 경과·계절 표기는 대사와 나레이션에 쓰지 않는다.
2. **심사 (`Evaluator`)**:
   - 아래 두 축을 모두 통과해야 승인한다:
     - **품질 축 (4.5점 이상)**: `scenario-eval` 4대 기준(기준점 `07·14·22`, Show vs Tell, 삼국지 매니아 관점, 분량 대비 사건 밀도).
     - **정합성·핍진성 축 (충돌 0건)**:
       - `ver5/`에서 `uv run tools/storydb/storydb.py search` / `grep` / `jargon`과 `docs/story/fullstory.md`·전후 챕터를 대조해 복선, 호칭·관직, 인물 생사·행방, 연의/가상 분기 일관성, `jargon.tsv` 금지어 여부를 검증한다.
       - **정보 비대칭·인과 검증 (Knowledge & Causality Gate)**: 모든 대사에서 화자가 언급하는 사실은 **① 이 대사 이전에 그 화자가 직접 목격했거나, ② 앞선 대사·장면에서 실제로 전해 들은 정보**여야만 한다. 화자가 아직 접하지 못한 정보(도착만 한 사자의 전언, 다른 장소에서 남이 한 독백, 아직 모르는 배후 사정 등)를 아는 것처럼 말하면 즉시 FAIL 처리한다.
   - **4.5점 미만이거나 정합성 충돌이 있으면** 구체적 수정 포인트를 `Scenario Writer`에게 전달해 재작성한다(통과할 때까지 루프).
3. **사용자 승인 (Gate 1)**:
   - 통과한 대본(+연출 지문, 필요 시 HTML 비교본)과 평가자 심사 요약을 **사용자에게 보여주고 OK를 받는다.**
   - 사용자가 수정 요청을 하면 Phase 1로 돌아간다.

### Phase 2. 게임 연출 구현 & 캡처 (`Scene Director`)
사용자가 OK하면 `Scene Director`가 다음을 수행한다:
1. 승인된 대본을 `ver5/assets/scenario/hero/story*.json`(및 필요 시 `stage*.json`), `ver5/assets/scenes/chNN.json`에 구현한다.
   - 새 장면맵이나 소품·도트가 필요하면 `presentation-scene.md` / `SPRITE_ART_GUIDE.md` / **`class-sprite-3d`** 규칙에 따라 추가한다(핵심 명장면의 초고밀도 `17ms` 60fps 다중 프레임 모션 포함).
   - **장면 맵 가장자리 공백 노출 금지**: 장면 맵 크기를 충분히 확보(외곽 패딩/지형 확장)하여, 카메라가 어떤 구도를 잡더라도 맵 바깥 공백(갈색 배경)이 화면 좌상·우상·모서리에 노출되지 않도록 한다.
   - **전용 도트 없는 장수의 병종 일관성**: 전용 비전투 시트가 없는 장수(예: 태사자)는 임의의 보병으로 세우지 말고, 캐릭터 데이터 및 이전 챕터와 동일한 본인 병종(`horse_crossbow` 등)으로 통일한다.
   - 모든 이동·배치의 `Face`/`Facing`을 `ver5/docs/presentation-facing.md` 규칙대로 지정한다.
2. 검증 테스트를 통과시킨다:
   - `cd ver5 && make test-design` (필수)
   - `stage*.json`을 건드렸으면 `make test-balance STAGE=<ID> ROUTE=<romance|virtual>` 추가 실행
3. 실제 게임 화면을 캡처해 `result/YYYYMMDD/<task-name>/`에 저장한다:
   ```bash
   cd ver5 && caffeinate -d -i go run ./cmd/_uidemo-vm -ui scenenode -stage <노드ID목록> -mp4 ../result/YYYYMMDD/<task-name>/<scene>.mp4
   ```
   - 주요 감정/액션 프레임은 `-at` 또는 `-every` 옵션으로 PNG 스샷도 함께 저장한다.
   - 전투 오프닝/컷신이 포함되면 `-ui opening -stage <STAGE_ID>`도 캡처한다.

### Phase 3. 시나리오 라이터 연출 검수 루프
1. `Scenario Writer`에게 캡처된 **PNG 스샷들과 MP4 영상** 경로를 전달한다.
2. `Scenario Writer`는 `read_file`로 스샷과 영상을 직접 확인하며 다음을 검수한다:
   - 대본의 감정선·호흡·타이밍이 화면에서 살아나는가?
   - 인물 시선(`Face`/`Facing`), 동선, 자세(`Pose`), 시간대·효과(`Time`/`Effect`), 카메라 구도가 연출 지문 의도와 일치하는가?
   - **시각적 결함 체크**: 화면 모서리에 맵 바깥 공백(갈색 배경)이 노출되지 않는가? 전용 도트가 없는 장수가 이전 챕터와 다른 병종으로 나오지 않았는가?
3. 미흡한 점이 있으면 `Scene Director`에게 **구체적인 수정 지시**(예: "마량 부복 타이밍을 대사 앞으로", "유비 시선을 제갈량 쪽으로", "시간대를 `deepnight`로")를 내린다.
4. `Scene Director`가 수정 → `make test-design` 재통과 → 재캡처 → `Scenario Writer` 재검수를 **OK가 나올 때까지** 반복한다.

### Phase 4. 최종 납품 (Gate 2)
- `Scenario Writer`가 연출 OK를 내리면:
  1. `python3 ver5/tools/export_scenario_yaml.py`로 YAML을 갱신한다.
  2. `ver5/docs/history.md`에 변경 내역을 기록한다.
  3. 결과 폴더(`result/YYYYMMDD/<task-name>/`)에 최종 대본, 평가 결과, 스샷, MP4 영상을 정리하고, **Google Drive `srpgtemp` 폴더에 최종 MP4 영상을 업로드**(`gdrive` 스킬 사용)한 뒤 링크와 함께 **사용자에게 영상과 스샷을 보여준다.**
