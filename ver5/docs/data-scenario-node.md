# 시나리오·스테이지 자료 형식

범위: 시나리오 폴더(`assets/scenario/`)의 시나리오 파일(`Campaign`·`Chapters`), 장 파일의 노드, 스테이지 파일의 `Stage`(스폰·이벤트·일기토 기록)의 JSON 필드와 로드 검증 규칙.
기준은 `internal/content/content.go`(구조체), `internal/content/scenario.go`(로더), `internal/content/validate.go`·`battle_events.go`·`spawn.go`(검증)이고, 값이 다르면 코드와 `assets/scenario/`를 따른다.

동작은 [logic-campaign.md](logic-campaign.md)(노드·배치·재도전), [logic-battle-event.md](logic-battle-event.md)(이벤트·승패), [logic-duel.md](logic-duel.md)(일기토)가 설명한다.
맵 문서(`maps/mapNN.json`)의 지형·그림 영역·좌표계는 [data-map.md](data-map.md)를 본다. 이 문서는 스테이지 파일의 `Stage` 객체만 다룬다.

JSON은 `DisallowUnknownFields`로 읽으므로 이 문서에 없는 키는 로드 오류다. 필드 이름은 파스칼 케이스다. 인물·아이템·병종 이름은 `assets/data/README.md`의 ID 규칙(영어 스네이크 케이스)을 따르고, 한글은 `Name`·`Desc`·`Text`와 선택지 이름에만 쓴다.

## 0. 파일 구성

```
assets/data/                 공용 데이터 묶음(인물·병종·아이템·규칙…)
assets/scenario/
  scenario.json              {"Scenarios":[{"ID","Name","Path"}]} — 게임은 첫 항목을 연다
  <시나리오>/
    scenario.json            시작 상태(Campaign 필드)와 Chapters
    storyNN.json             장 하나의 노드 배열 {"Nodes":[…]}
    stageNN.json             스테이지 규칙·배치 (Map이 맵 파일을 가리킴, 없으면 Tiles를 직접 가짐)
    maps/mapNN.json          지형 문서
```

- 로더(`content.Load(<data 폴더>)`)는 데이터 묶음과, 그 옆(`../scenario`) 또는 안(`scenario/`)의 시나리오 폴더를 함께 읽는다. 해시에는 두 쪽의 모든 파일이 들어간다.
- 장(`Chapters`)은 `{ID, File}`의 배열이고 순서가 진행 순서다. 장 파일의 노드는 파일 안 배열 순서가 의미를 가진다.
- 장 번호는 장 ID의 앞자리 숫자다(화면의 「제 N 장」, 지점 목록, 저장 칸). 앞 장과 번호가 같은 장(`25v`는 `25`의 다른 갈래)은 분기(`branch`)로만 들어가는 다른 이야기다. 이런 장의 전투 순번(레벨)은 같은 번호의 첫 장이 시작할 때의 순번에서 다시 센다(가상 `B25V`도 연의 `B25`처럼 25번째 전투). 갈래 앞 장의 끝은 `end`로 캠페인을 닫아 기본 순서로 다른 갈래에 흘러들지 않게 한다(연의 `c27-end`).
- 스테이지 파일은 `stage*.json`이면 모두 읽는다. 스테이지 ID는 시나리오를 통틀어 유일해야 한다.

## 1. 캠페인(시나리오 파일)

| 필드 | 뜻 |
|---|---|
| `Start` | 첫 노드 ID. 노드에 있어야 한다. |
| `Roster` | 처음부터 가진 인물 ID. 모두 `Playable`이어야 한다. |
| `Deployment` | 처음 출전 명단. 모두 `Playable`이어야 한다. |
| `Inventory` | 처음 인벤토리. 키는 `items.json`에 있는 아이템, 개수는 0 이상. |
| `Warehouse` | 처음 창고. 아무도 차지 않은 장비. 키는 `equipment.json`에 있는 장비, 개수는 0 이상. 생략 가능. |
| `Chapters` | `[{"ID","File"}]`. 장 ID는 유일, 파일은 비어 있지 않은 노드 배열. |

## 2. 노드(장 파일)

파일은 `{"Nodes": [...]}` 하나다. 모든 노드는 같은 필드 집합을 쓰고, `Kind`에 따라 일부만 의미가 있다.

| 필드 | 쓰는 Kind | 뜻 |
|---|---|---|
| `ID` | 모두 | 비어 있지 않고 유일해야 한다. |
| `Kind` | 모두 | `say` `narrate` `choice` `battle` `scene` `set` `branch` `join` `leave` `grant` `end` 중 하나. 다른 값은 로드 오류. |
| `Text` | `say` `narrate` `choice` `battle` `end` | 화면에 보이는 글. `say`·`narrate`는 비어 있을 수 없다. `end`의 `Text`는 주인공이 쓰러져 이야기가 끝나는 곳(사망 끝)의 제목으로, 완료 창 대신 `끝` 창에 보인다(17장 「허도의 궁문 앞에서」). 이런 `end`는 탐험 이벤트의 갈래를 `back` 대신 닫을 수 있다. |
| `Card` | `narrate` | 참이면 장 끝 카드다. 앞 장면이 어두워진 검은 화면 가운데 `Text`의 첫 줄이 크게, 다음 줄(`\n`)이 그 아래 떠오른다(16장 `c16-end` 「1장 난세도래 / 끝」). 장면(`assets/scenes`)의 `Nodes`에 넣지 않는다. |
| `Speaker` | `say` | 말하는 인물 ID. 여럿이 함께 말하면 `·`로 잇는다. 모두 인물이어야 한다. `narrate`에는 쓰지 않는다. |
| `Listener` | `say` | 그 대사를 듣는 사람. 인물 ID를 `·`로 잇거나, `all`(그 자리의 모두·자기 군사·군중), `foe`(싸움터의 상대편 무리), `self`(혼잣말) 중 하나. 인물은 있어야 하고 화자 자신일 수 없다. 장면에서 화자는 이 사람을 본다([presentation-scene.md](presentation-scene.md)). 비우면 화면이 앞뒤 화자로 짐작한다. 전투 사건의 `say` 줄(`Lines` 항목)과 컷신 `say` 단계에도 같은 `Listener`를 쓰며 값은 유닛 ID다. 값은 `tools/addressee`(대사만 보고 추측한 `guesses.tsv` → `apply.py`)가 써넣고, `go test ./internal/gui -run TestSceneListeners`(스토리 장면)와 `go run ./cmd/_balance -listen`(전투)이 이 값으로 방향·거리·등퇴장을 점검한다. |
| `Place` | `scene` | 이야기가 지금 있는 장소. 비어 있을 수 없고 화면 배경 위에 표시된다. |
| `Next` | `say` `narrate` `battle` `scene` `set` `join` `leave` `grant` | 다음 노드 ID. 비어 있지 않으면 노드에 있어야 한다. 비어 있으면 아래의 기본 순서를 따른다. |
| `Choices` | `choice` | 선택지 이름 → 노드 ID. 가리키는 노드가 모두 있어야 한다. |
| `Cases` | `branch` | `[{If, Next}]`. `If`는 조건 문자열 배열(비어 있을 수 없음), `Next`는 있는 노드. 위에서부터 보아 처음 참인 칸으로 간다. |
| `Else` | `branch` | 어느 칸도 참이 아닐 때 갈 노드(없으면 기본 순서). |
| `Flags` | `set` | 플래그 이름 → 값(정수). 비어 있을 수 없다. |
| `Stage` | `battle` | 출전할 스테이지 ID. 스테이지에 있어야 한다. |
| `Character` | `join`, `grant` | `join`: 합류하는 인물 ID. `Playable`이어야 한다. `grant`: 받은 장비를 곧바로 채울 `Playable` 인물(편성에 있든 `leave`로 떠나 있든). 그 칸에 있던 장비는 창고로 가고, 전사했으면 창고에 남는다. 그 인물이 아직 들 수 없는 장비(다재다능 전 조운의 검)도 이야기가 준 선물로 차고 나온다(`Character.Gifts`): 저장·불러오기·승급에도 그대로이고, 벗으면 선물이 아니게 되어 보통 규칙대로 다시 찰 수 없다. 장비가 아닌 아이템에 쓰면 로드 오류다. 비우면 받은 장비는 창고로 간다(누가 찰지는 장비 `Owner`, [data-item.md](data-item.md)). 예: 20장 `c20-red-hare`가 B20 직전 관우에게 적토마를, 26장 `c26-grant-qinggang`이 장판파 직전 조운에게 청홍검을 채운다. |
| `Item` | `grant` | 주는 아이템 또는 장비 ID. 둘 중 하나에 있어야 한다. |
| `Count` | `grant` | 개수. |
| `InheritOn` | `join` | 선택 사항. 사망을 처리한 `leave` 노드 ID. 그 노드의 `Event`가 실행됐고 해당 장수가 이탈 명단에 있으면 첫 합류 때 레벨·경험치·잔여 포인트·병종·학습 내역·고유 특성 목록을 물려받는다. 시작 병종이 같은 다른 장수만 지정한다. 능력치와 장비는 합류하는 장수의 것을 쓴다. 재합류에는 적용하지 않는다. |
| `Event` | `join`, `leave`, `grant` | 한 번만 실행하기 위한 `Executed` 키. 규칙은 `join-<인물ID>`, `leave-<인물ID>`, `grant-<아이템ID>`. |
| `Character` | `leave` | 편성에서 빠지는 인물 ID. `Playable`이어야 한다. 그 인물의 처음 장비는 함께 떠나고 나중에 입힌 장비는 창고로 간다. 그를 부관으로 둔 장수는 부관이 비고, 출전 명단에서도 빠진다. 다시 합류시킬 때는 다른 `Event` 키(`join-<인물ID>-2`)를 쓴다. |

조건 문자열(`If`): `flag:키`(값이 1 이상) `flag:키>=N` `alive:인물` `dead:인물` `party:인물` `choice:노드=옵션` `won:스테이지`, 앞에 `!`을 붙이면 부정이다. 참조는 모두 로드 때 검증한다. 멈추지 않는 노드(`scene` `set` `branch` `join` `leave` `grant`)만으로 고리를 만들면 로드 오류다.

다음 노드는 노드의 `Next`가 정하고, 비어 있으면 같은 장 파일의 다음 노드, 장의 마지막이면 다음 장의 첫 노드, 마지막 장의 끝이면 캠페인이 끝난다. `battle` 노드의 `Next`는 그 스테이지에서 이긴 뒤의 행선지다.

```json
{"ID": "oath_choice", "Kind": "choice", "Text": "도원결의: 의용군을 일으킨다.", "Choices": {"결의": "prep1"}}
{"ID": "prep1", "Kind": "battle", "Text": "황건적의 난 — 출전 준비", "Stage": "B01"}
{"ID": "oath", "Kind": "say", "Speaker": "guanyu·zhangfei", "Text": "생사를 함께하겠습니다.", "Next": "oath_choice"}
{"ID": "m1", "Kind": "set", "Flags": {"flag-oath-sworn": 1}}
{"ID": "m2", "Kind": "branch", "Cases": [{"If": ["flag-oath-sworn"], "Next": "m3"}], "Else": "m4"}
{"ID": "join", "Kind": "join", "Event": "join-jianyong", "Next": "joined", "Character": "jianyong"}
{"ID": "sword", "Kind": "grant", "Item": "gujeong_blade", "Count": 1, "Event": "grant-gujeong_blade", "Next": "chase"}
```

## 3. 스테이지(`stageNN.json`)

`Map`(맵 파일 이름, `maps/` 아래)이 있으면 `Width`·`Height`·`Tiles`는 맵 문서에서 만들어지는 값이라 적지 않는다. `Map`이 없는 스테이지(테스트 픽스처)는 `Tiles`를 직접 적는다. 아래 좌표는 모두 맵 문서(월드) 좌표이고, 로드할 때 전투 영역 원점을 빼서 전투 좌표로 바뀐다([data-map.md](data-map.md)).

| 필드 | 뜻 |
|---|---|
| `ID` | 스테이지 ID. 유일해야 한다. 노드 `Stage`가 이 값을 가리킨다. |
| `Name` | 표시 이름. |
| `Max` | 출전 인원 상한. 1 이상이고 `Allies`(배치 칸)가 이 값 이상이어야 한다. |
| `Required` | 반드시 출전해야 하는 인물 ID(선택). 플레이어블이고 중복이 없어야 하며 `Max` 이하여야 한다. |
| `Reserve` | 복병 인물 ID(선택). 출전 명단에는 자동으로 들어가 출전 준비에서 장비·병종·특성을 손볼 수 있지만 배치에서는 칸에 서지 않고, 이 스테이지의 이벤트 `join`이 부를 때 그 칸에 나타나 플레이어가 조작한다(B21 여남: 관우·장비가 5라운드에 남쪽에서 온다). `Max`에 세지 않는다(고정 출연). 검증: 플레이어블이고 군주가 아니며, 목록 안에서도 `Required`와도 겹치지 않고, `Recommend`가 없고, 이 스테이지 이벤트의 `join` 스폰에 한 번 이상 나와야 하고(안 나오면 로드 오류), 그 `join` 스폰은 `Class`·`Level`·`Equipment`·`Traits`로 출전 준비를 덮어쓸 수 없다. 6.2절 |
| `Victory` | 승리 목표 `[{If, Text}]`. 하나라도 있어야 하고 `Text`는 필수. 하나의 `If`가 모두 참이면 승리([logic-battle-event.md](logic-battle-event.md) 3절). |
| `Defeat` | 추가 패배 목표 `[{If, Text}]`(선택, `Text`는 선택). 군주의 퇴각과 아군 전멸은 늘 패배다. |
| `Sub` | 부목표 `[{ID, Text, If, Flag, Reward, Later}]`(선택). `ID`는 유일, `Text`·`If` 필수, `Reward`는 아이템 ID → 1 이상 개수. `Later`는 `Flag`가 전투 뒤에 바꾸는 일을 적은 글로, 장면 이동 창의 "앞선 전투 결과"에만 나오고 플레이 중에는 보이지 않는다. |
| `TurnLimit` | 0 이상. 0이면 무제한([logic-battle-event.md](logic-battle-event.md)). |
| `Allies` | 출전 장수를 놓을 수 있는 칸 `{X, Y}` 목록. 기본 배치는 이 순서대로 칸을 채운다. |
| `Groups` | 출전을 무리로 나눈다(선택): `[{Name, Area, Required}]`. 무리는 `Areas`의 구역 `Area` 안의 `Allies` 칸이고 칸 수가 그 무리 인원이다. 무리의 `Required` 장수는 그 무리 칸에만 설 수 있고(배치·교환·자동 배치 모두), 나머지 장수는 아무 무리에나 선다. 그래서 플레이어가 배치 화면에서 누가 어느 무리로 갈지 고른다(B22 강하: 본군 북쪽·별동대 남쪽 배 위). 6.1절. |
| `Recommend` | 장수별 권장 배치: 인물 ID → `Allies` 칸 하나. 출전한 그 장수를 기본 배치(배치 화면을 처음 열 때, 자동 진행, 강제 출전)가 그 칸에 세우고, 나머지는 `Allies` 순서대로 채운다. 칸이 막혔거나 그 병종이 설 수 없으면 건너뛴다. 플레이어는 배치 화면에서 옮길 수 있다. 없으면 `Allies` 순서만 쓴다. |
| `Enemies` | 적 스폰 목록. 비어 있을 수 없다(맵 문서 검증). |
| `Party` | 처음부터 지도에 있는 고정 아군 스폰 목록(선택). |
| `Reward` | 승리 보상. 아이템 ID → 개수. 인벤토리로 들어간다. |
| `Duels` | 일기토 목록(5절). |
| `Areas` | 번호 붙은 구역 목록(6절). |
| `Events` | 전투 이벤트 목록(7절). |
| `Faction` | 자기 `Faction`이 없는 적 스폰의 진영색. `Factions`에 있어야 한다. |

진영색 표(`game.json`의 `Factions`)는 진영마다 `Colors`(밝음·중간·어두움 세 벌)가 병력의 색이고, 선택 필드 `OfficerColors`(같은 세 벌)가 있으면 이름 있는 인물과 직급이 `officer`·`commander`·`boss`인 템플릿 병력이 그 색으로 칠해져 병력과 구별된다(`internal/gui/look.go` `officerColor`). 없는 진영은 모두 `Colors`다. 현재 값: 오 병력 빨강·장수 주황, 원 병력 주황·장수 노랑, 황건 병력 노랑·장수 흰노랑, 위 병력 파랑·장수 보라, 촉은 그대로. 같은 전투에 나오는 진영끼리 색이 가까운지는 `internal/content/faction_colors_test.go`가 본다.
| `Forced` | 참이면 강제 출전이다. 출전하면 배치 화면 없이 출전 명단을 `Allies` 칸에 놓고 곧바로 전투가 시작된다([logic-campaign.md](logic-campaign.md) 4절). |
| `Night` | 참이면 밤 전투로 그린다(그림만, 규칙에는 영향 없음, [presentation-ui.md](presentation-ui.md)의 밤). |
| `Boats` | 참이면 물을 배로 건너는 전투다. 물 칸의 비용·배율은 `terrain.json`의 `Boats` 표(병종군별)가 땅 바로 위에 덧씌우고, 물 위 병력은 배에 탄 모습으로 그린다. 없으면 물은 모두에게 진입 불가([logic-combat.md](logic-combat.md) 지형). |
| `Lights` | 밤에 둘레를 밝히는 칸 `{X, Y}`(횃불) 목록(선택). 영역 안이어야 한다. |
| `Armies` | 진영 목록(선택): `{Faction, Name, Ally}`. `Faction`은 진영색 ID, `Name`은 화면에 보이는 이름(유비군·조조군·황건군), `Ally`는 플레이어 편인지. 목록 순서가 AI 진영의 차례 순서다. 플레이어 편 진영의 색을 입은 적 유닛이 있으면 로드 오류. |

검증은 다음과 같다.

- 스폰(`Enemies`, `Party`)은 4절의 스폰 규칙을 통과해야 한다. 이름 있는 인물(템플릿이 아닌)은 두 목록을 통틀어 한 번만 나올 수 있고, 인물이 정의에 있어야 하며, 좌표가 영역 안이고, 다른 스폰·`Allies` 칸과 겹치지 않아야 한다.
- `Allies`의 칸은 영역 안이어야 하고 서로 또는 스폰과 겹치지 않아야 한다. 맵 문서 검증은 로스터의 병종 중 하나는 설 수 있는 지형이어야 한다고 더 요구한다.
- `Victory`·`Defeat`·`Sub`의 조건은 전투 이벤트 조건(logic-battle-event.md 5.1절)이고 참조(유닛·그룹·구역·일기토)는 로드 때 검증한다. 대상 `enemy`·`ally`는 그 진영 전체, `player`는 플레이어가 조작하는 아군 전부이고, 스폰의 `Group` 이름으로 `ally`·`enemy`·`support`·`player`는 쓸 수 없다.

```json
{"ID": "B02", "Name": "사수관 전투", "Max": 4, "TurnLimit": 30,
 "Victory": [{"If": ["defeated:huaxiong"], "Text": "화웅 격파"}],
 "Sub": [{"ID": "duels", "Text": "두 일기토에서 모두 이긴다", "If": ["duel:a", "duel:b"], "Flag": "flag-b02-duels", "Reward": {"liquor": 1}}],
 "Reward": {"money": 1000}, "Faction": "dong", "Map": "map02.json"}
```

## 4. 스폰(`Spawn`)

`Enemies`, `Party`, 이벤트의 `Spawns`가 같은 형식이다.

| 필드 | 뜻 |
|---|---|
| `Character` | 인물 정의 ID(필수). 템플릿이면 임시 인물이 번호를 붙여 만들어진다. |
| `X`, `Y` | 칸 좌표(필수). |
| `Rank` | 직급 `rabble`(오합지졸) `recruit`(신병) `troop`(병졸) `officer`(장수) `commander`(대장) `boss`(거물). 생략하면 템플릿은 `troop`, 이름 있는 인물은 `officer`. 레벨은 스테이지 순번에서 계산한다([stage_lv_balance.md](stage_lv_balance.md) 1절). |
| `Shift` | 직급 몫에 더하는 비율(선택). 대군이라 한 레벨 낮게 둘 때 −0.07, 두 레벨이면 −0.12. |
| `Level` | `Rules.StageLevelBase`가 0인 규칙(시험용 묶음)에서만: 0이면 인물의 레벨, 아니면 덮어쓴다. 스테이지 레벨을 쓰는 규칙에서는 검증 실패. |
| `Class` | 병종 덮어쓰기. 인물 병종과 같은 계열(`Class.Family`, 없으면 `Terrain`)이어야 한다. 적은 레벨이 20·40 이상이면 이 병종에서 다시 승급한다(logic-growth.md 4절). |
| `Facing` | 처음 방향. `NE`, `SE`, `SW`, `NW` 중 하나. 생략하면 엔진이 전투 목표 쪽으로 돌린다([presentation-facing.md](presentation-facing.md) 3절). |
| `HP`, `MP` | 처음 값. 생략하면 병력은 최대, 병법은 0. 최대치로 잘리고 `HP`는 1 이상, `MP`는 0 이상이어야 한다. |
| `HPPct` | `HP` 대신 최대 병력에 대한 처음 병력 비율(1~99). 레벨이 난이도마다 달라 절댓값을 정하기 어려운 "깎인 채 시작하는 적"에 쓴다(B25). `HP`와 함께 쓸 수 없다. |
| `Traits` | 특성 목록 덮어쓰기. 생략하면 인물 정의를 쓰고, 빈 배열이면 비운다. 병종·장비가 주는 특성은 그대로 붙는다. |
| `Equipment` | 장비 목록 덮어쓰기. 생략·빈 배열의 뜻은 `Traits`와 같다. |
| `Faction` | 진영색 덮어쓰기. `Factions`에 있어야 한다. 우선순위는 스폰 > 스테이지 `Faction`(적만) > 인물의 `Look.Faction`. |
| `AI` | 아군 스폰을 `support` 차례에 자동 행동하는 AI 유닛으로 만든다. |
| `Policy` | 행동 정책 `hold` `react` `assault` `march` `flee` `run`. 적 스폰과 `AI` 아군 스폰은 반드시 하나를 고른다(플레이어 유닛만 비운다). 뜻은 logic-battle-event.md 5.4절. |
| `Goal` | `march`·`flee`·`run`의 목표 칸 `{X, Y}`(맵 문서 좌표, 로드할 때 원점을 뺀다). 다른 정책에는 쓰지 않는다. |
| `GoalArea` | `Goal` 대신 `march`·`flee`·`run`의 목표 영역 번호(`Areas`). 그 영역의 아무 칸이 목표다. |
| `Group` | 같은 이름을 가진 스폰을 이벤트 조건·`remove`가 한꺼번에 가리킨다(이름 있는 인물은 인물 ID로도 가리킬 수 있다). |
| `Side` | 이벤트가 만드는 스폰만: `ally`(기본, AI 아군) 또는 `enemy`. |
| `DuelFirst` | 이번 차례에 아직 안 치른 일기토 상대와 맞닿을 칸에 닿으면 AI가 그 칸으로 먼저 간다. 닿지 않으면 평소대로 움직이고, 상대를 멀리서 치지는 않는다. |
| `Deputy` | 적·AI 동맹 장수의 부관(인물 ID). 이름 있는 NPC 장수만 둔다. 부관은 유닛 없이 주장의 레벨로 따라와 특성과 더 높은 능력치를 빌려준다([logic-traits.md](logic-traits.md) 6.4절). |

`Traits`·`Equipment` 검증은 다음과 같다. 특성은 모두 정의에 있어야 한다. 장비는 모두 정의에 있고, 같은 칸(`Slot`)에 둘 이상 없으며, 무기·방어구는 결과 병종의 `Weapon`·`Armor` 형식과 맞아야 한다. 덮어쓴 특성이 `Requires`로 요구하는 선행 특성은 (덮어쓴 특성 + 장비가 주는 특성) 안에 있어야 한다. 병력·병법 최대치는 엔진이 계산하며 저장하지 않는다.

```json
{"Character": "mushun", "X": 24, "Y": 7, "AI": true, "Faction": "yuan", "Facing": "NE"}
{"Character": "troop_footman", "X": 23, "Y": 7, "Shift": -0.07, "Class": "light_infantry", "Faction": "yuan", "Facing": "NE"}
{"Character": "lubu", "X": 12, "Y": 3, "Rank": "boss", "Policy": "hold"}
```

## 5. 일기토 기록(`Stage.Duels`)

| 필드 | 뜻 |
|---|---|
| `ID` | 비어 있지 않고 모든 스테이지를 통틀어 유일. `Executed["duel-<ID>"]`의 키가 된다. |
| `Ally` | 아군 인물 ID. `Playable`이거나 `Party`에 있거나 이 스테이지 이벤트가 만드는 아군이어야 한다. |
| `Enemy` | 적 인물 ID. `Enemies`에 있거나 이 스테이지 이벤트가 `Side: "enemy"`로 만드는 인물이어야 한다. |
| `Outcome` | 아군 기준 결과 표시. `victory`, `defeat`, `draw` 중 하나. |
| `AllyResult`, `EnemyResult` | 각 쪽의 결과. `stay`, `retreat`, `death` 중 하나. |
| `Text` | 일기토 로그에 남는 글. |
| `Supports` | 연출에서 도중에 합류하는 두 장수의 인물 ID(선택). 둘이어야 한다. 이들이 `Enemy`와 맞닿아도 일기토가 벌어진다. `Ally`가 퇴각했으면 살아 있는 첫 지원군이 대신 치른다. |
| `Beats` | 연출 장면 목록(선택). 없으면 기본 타임라인이 `Outcome`대로 보인다. |
| `Variants` | `[{First, Beats}]`(선택). `First`(먼저 이동해 맞닿은 장수)에 따라 `Beats` 대신 쓰는 연출. `First`는 유일하고 비어 있지 않다. |

`Beats`의 장면은 `Kind`(동작)·`Title`(쓰는 사람을 위한 메모)·`Speech`(대사)·`Side`(0 아군, 1 적, 2·3 지원군)·`Duration`(초)이다. 동작 어휘와 규칙은 `internal/duel`의 `Script.Validate`가 로드 때 검증한다(GUI가 자산을 읽을 때, 그리고 테스트에서). 마지막 장면이 `Outcome`과 어긋나면 오류다. 연출은 규칙 결과를 바꾸지 않는다([presentation-duel.md](presentation-duel.md)).

```json
{"ID": "hulao-mushun", "Ally": "mushun", "Enemy": "lubu", "Outcome": "defeat", "AllyResult": "death",
 "EnemyResult": "stay", "Text": "목순이 여포에게 패하고 전사했다.",
 "Beats": [{"Kind": "talk", "Title": "도발", "Speech": "네가 여포냐?", "Side": 0, "Duration": 3.2}, {"Kind": "win", "Side": 1, "Duration": 1}]}
```

## 6. 구역(`Stage.Areas`)

| 필드 | 뜻 |
|---|---|
| `ID` | 1 이상의 정수, 스테이지 안에서 유일. 이벤트·조건이 이 번호로 가리킨다. |
| `Rect` | `{X, Y, W, H}` 맵 문서(월드) 좌표. 폭·높이는 1 이상이고 전투 영역과 조금이라도 겹쳐야 한다. 로드할 때 전투 영역 원점을 뺀다. |
| `Name` | 비어 있을 수 없다. 사람이 보는 이름. |
| `Description` | 사람이 보는 설명(선택). |

```json
{"ID": 3, "Rect": {"X": 20, "Y": 8, "W": 3, "H": 3}, "Name": "마을 입구", "Description": "방화병이 불을 붙이러 오는 점화 지점"}
```

### 6.1 출전 무리(`Stage.Groups`)

| 필드 | 뜻 |
|---|---|
| `Name` | 무리 이름(본군, 별동대). 스테이지 안에서 유일하고 비어 있을 수 없다. 배치 화면의 출전 목록이 장수마다 이 이름을 보인다. |
| `Area` | 무리 자리인 구역 번호. 그 안의 `Allies` 칸이 하나 이상이어야 하고, 다른 무리의 구역과 `Allies` 칸을 나누면 안 된다. |
| `Required` | 이 무리 칸에서만 시작하는 장수(선택). 스테이지 `Required`에도 있어야 하고(로스터에 없으면 건너뜀), 한 무리에만, 무리 칸 수 이하. `Recommend`가 있으면 제 무리 칸이어야 한다. |

`Allies`·`Max`는 그대로 전체 출전의 칸과 인원이다. 무리 밖 `Allies` 칸이 있어도 된다(어느 무리도 아닌 자리).

```json
"Groups": [{"Name": "본군", "Area": 1, "Required": ["liubei"]}, {"Name": "별동대", "Area": 2, "Required": ["guanyu", "gaoshun"]}]
```

### 6.2 복병(`Stage.Reserve`)

복병은 출전 준비에서는 다른 출전 장수와 같고(명단에 보이고 장비·병종·특성·부관 지정 가능, 단 부관으로 삼을 수는 없다), 배치에서만 칸을 받지 않는다. 전투는 그 장수 없이 시작하고, 이벤트 `join`이 부르는 순간 `Spawns`의 칸 주변에 출전 준비의 레벨·병종·장비 그대로 나타나 조작할 수 있다. 출전 인원 `Max`에는 세지 않는다.

- 출전 준비에 들어서면(`fitSortie`) 로스터에 살아 있고 부관이 아닌 복병이 명단 뒤에 자동으로 붙고, 플레이어는 뺄 수 없다. 로스터에 없거나 전사한 복병은 건너뛰며, `join`도 그런 인물은 부르지 않는다. 복병 장수는 `join`의 환영(레벨 끌어올림)도 받지 않는다.
- 배치(수동·자동·`Recommend`·강제 출전·`DeploymentPlan`)는 복병을 칸에 놓지 않는다. 저장 복원은 "명단에 있고 지도에 유닛이 없는" 상태를 그대로 받아들이고, `join`이 지나간 뒤에는 지도에 있는 상태로 복원한다.

```json
"Reserve": ["guanyu", "zhangfei"],
"Events": [{"ID": "brothers", "If": ["round>=5", "turnstart:ally"], "Do": [
  {"Kind": "join", "Spawns": [{"Character": "guanyu", "X": 2, "Y": 25, "Facing": "SE"}, {"Character": "zhangfei", "X": 18, "Y": 20, "Facing": "NW"}]}]}]
```

## 7. 전투 이벤트 기록(`Stage.Events`)

| 필드 | 뜻 |
|---|---|
| `ID` | 비어 있지 않고 스테이지 안에서 유일. |
| `Repeat` | 참이면 조건이 거짓에서 참이 될 때마다 실행(선택). `spawn`은 쓸 수 없다. |
| `Every` | 1 이상이면 조건이 참일 때 실행하고, 그 뒤 마지막 실행에서 이 라운드 수가 지난 검사마다(조건이 참이면) 다시 실행한다(선택, N턴마다 증원). `spawn`을 쓸 수 있고 `Repeat`과 함께 쓸 수 없으며 `join`은 넣을 수 없다. |
| `If` | 조건 문자열 배열(선택). 비어 있으면 전투가 시작되는 첫 `settle()`에 실행된다. 조건은 [logic-battle-event.md](logic-battle-event.md) 5.1. |
| `Do` | 동작 배열(비어 있을 수 없음). `say`(`Lines`) `spawn`(`Spawns`) `remove`(`Targets`) `join`(`Spawns`) `ai`(`Targets`·`Policy`·`Goal`) `terrain`(`Area`·`State`·`Turns`) `buff`(`Targets`·`Stat`·`Value`·`Turns`) `move`(`Moves`) `cutscene`(`Steps`) `duel`(`Duel`) `flag`(`Flags`). 모르는 `Kind`는 로드 오류. |

`spawn`의 스폰은 일반 스폰 규칙에 더해 다음을 요구한다. `Side`는 비어 있거나 `ally`/`enemy`이고, `ally`이면 `AI`가 참이며, 좌표가 영역 안이고, 인물이 `Playable`도 `Lord`도 아니고, 이름 있는 인물은 이 스테이지의 다른 스폰·이전 이벤트 스폰·플레이어블 인물과 겹치지 않는다. `Faction`은 있다면 `Factions`에 있어야 한다. 스폰의 `Group`은 조건과 `remove`가 가리킬 수 있는 이름이 된다.

`say` 검증은 다음과 같다. `Lines`가 비어 있을 수 없고, 줄의 `Text`가 비어 있을 수 없으며, 한 줄에 같은 `Actor`가 둘 있을 수 없다. `Actor`는 플레이어블 인물, 이 스테이지의 `Enemies`·`Party` 인물, 이 스테이지 이벤트가 만드는 인물 중 하나여야 한다. 줄에 `"Offstage": true`를 주면 필드에 없는 사람(전령 등)이 하는 말로, `Actor`는 아무 인물이나 되고 유닛이 없어도 나오며 스토리 대사창(초상 없이 이름판만)으로 보인다(18장 서주성 전투의 전령). `remove`·`ai`·`buff`·`damage`의 `Targets` 항목은 유닛 ID·그룹·진영(`ally` `enemy` `player`)이거나, 구역 안의 유닛을 뜻하는 `area:번호`(그 구역 안의 모든 유닛) 또는 `대상@area:번호`(그 대상 중 그 구역 안에 선 유닛, 예 `enemy@area:11`)여야 하고 구역 번호는 이 스테이지 `Areas`에 있어야 하며([logic-battle-event.md](logic-battle-event.md) 5.2절), `ai`의 `Policy`는 필수이며 `Goal`은 정책에 맞아야 하고, `join`은 반복 이벤트에 쓸 수 없고 스폰이 `Playable`이며 군주가 아니고 `AI`·`Side`·`Policy`가 없고 맵 안이며 이 스테이지의 다른 스폰에 없는 인물이어야 한다. `buff`는 `Stat`이 `attack` `defense` `mind` `morale` `agility` `speed` `range` 중 하나이고 `Value`가 0이 아닌 -100~100이거나, 상태이상 `confusion` `seal` `root` `disarm` 중 하나이고 `Value`가 없어야(0) 하며, `Turns`가 0~99이고 대상이 있어야 한다. `move`의 `Moves`는 비어 있을 수 없고 `Unit`은 유닛·그룹, `To`는 맵 안, `Facing`(선택)은 NE SE SW NW여야 한다. `cutscene`의 `Steps`는 비어 있지 않은 묶음들이고, 단계는 `move`(`Unit`·`To`·`Facing` 선택, 또는 `To` 대신 `By`: 그 유닛이 그때 서 있는 곳 옆 칸으로 걸어가 그쪽을 봄) `play`(`Unit`·`Motion`) `face`(`Unit`·`Facing`: NE SE SW NW, 또는 `Facing` 대신 `By`: 그 유닛 쪽을 봄) `say`(`Unit`·`Text`) `leave`(`Unit`) `wait`(`Seconds` 0 초과 30 이하)이며 `Unit`은 유닛·그룹이다. `duel`의 `Duel`은 이 스테이지의 일기토 ID여야 한다. `terrain`의 `Area`는 이 스테이지의 구역이고 `State`는 `game.json`의 `States`에 있는 글자이거나 `-`이며 `Turns`는 0 이상이어야 하고, `flag`의 `Flags`는 비어 있을 수 없다.

```json
{"ID": "brothers-challenge", "If": ["any:[duel:hulao-mushun, duel:hulao-wuanguo]"],
 "Do": [{"Kind": "say", "Lines": [{"Actor": "liubei", "Text": "인중여포! 역시 강하군."}]},
        {"Kind": "say", "Lines": [{"Actor": "zhangfei", "Text": "좋았어, 형!"}, {"Actor": "guanyu", "Text": "제가 상대해보겠습니다."}]}]}
{"ID": "coalition-arrival", "If": ["alive:lubu", "alldefeated:guard"],
 "Do": [{"Kind": "spawn", "Spawns": [{"Character": "mushun", "X": 24, "Y": 7, "AI": true, "DuelFirst": true, "Faction": "yuan"}]},
        {"Kind": "say", "Lines": [{"Actor": "mushun", "Text": "지금이 기회다!"}]}]}
