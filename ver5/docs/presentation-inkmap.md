# 수묵 지도 연출 (지난 이야기 배경, 융중대, 막 사이 요약)

범위: 장면 위에 수묵풍 중국 지도를 띄우고 그 위에서 세력이 번지고 이름·초상·칼·붓선이 나타나는 연출, 그리고 막 사이 요약의 하단 나레이션.
기준: 값이 다르면 `internal/gui/scene_inkmap.go`, `internal/gui/dialogue_box.go`(`drawBareNarration`), `internal/scenes/check.go`(Ink 단계 검사), `tools/ui/chronicle_map_drafts.py`, `tools/ui/inkmap_bake.py`, 각 쇼의 `assets/graphics/inkmap/<쇼>/show.json`을 따른다.
지난 이야기 창의 지도 배경은 [system-chronicle.md](system-chronicle.md)에 있다.

## 쓰는 곳

| 쇼 | 어디 | 무엇 |
|---|---|---|
| `longzhong` | 24장 융중대(`assets/scenes/ch24.json`의 `c24-longzhong`) | 제갈량의 계책: 군웅 이름 → 조조·손권의 먹 → 형주·익주 금빛 → 완·낙양, 진천으로 붉은 화살. 유비의 반문에 지도가 사라진다 |
| `act1` | 1막 끝(`story16.json`의 `c16-summary`~`c16-sum7`, `ch16.json`) | 1막 요약. 끝나면 17장 궁궐 알현으로 바로 이어진다 |
| `act2` | 2막 끝 연의(`story27.json` `c27-summary`~`c27-sum5`)·가상(`story27v.json` `c27v-…`) | 2막 요약과 3막 앞 세력 구도. 마지막 줄은 서쪽(유장·장로·마초)으로 눈을 돌리는 세 세력 |
| 지난 이야기 | 오른쪽 7할 배경(공유 `assets/graphics/inkmap/map.png`) | 고른 지점이 오른쪽 아래 빈 자리에 오도록 지도를 옮기고 물결 고리를 띄운다 |

## 그림을 만드는 방법

벡터로 한 획씩 그린 것이 아니다. 실제 지리 자료를 래스터(픽셀)로 만든 뒤 픽셀마다 계산으로 수묵 효과를 입혀 PNG로 굽고, 게임은 그 그림을 시간에 따라 드러내기만 한다.

### 1. 땅·강·고도 (map.png)

- 고도: AWS terrain tiles(terrarium, 줌 6, x 49–54 · y 23–27)를 붙여 메르카토르 한 장으로 만든다. 픽셀 값이 해발 고도다(`R*256+G+B/256-32768`).
- 강·호수: Natural Earth `ne_10m_rivers_lake_centerlines`·`ne_10m_lakes`(geojson). 이건 벡터라서 선·다각형을 PIL로 래스터에 그린다. 큰 강일수록 굵게.
- 바다: 고도 0 이하. 바다·강·호수는 칠하지 않는다(창 배경이 그대로 보인다).
- 수묵 효과(갈필 계단, 지난 이야기 지도 시안의 2안): `chronicle_map_drafts.style(2, …)`.
  - 땅 = 바탕보다 조금 밝게(잉크 색을 알파로 얹음).
  - 고도를 0–3000m로 정규화해 네 단으로 끊고, 단의 경계에 값 노이즈를 섞어 마른 붓 자국처럼 들쭉날쭉하게 한 뒤 높을수록 덜 밝게 한다(산은 땅보다 어둡지만 바다보다는 밝다).
  - 해안선 근처 띠에 성긴 노이즈 점을 찍어 마른 붓 해안선을 만든다.
- 결과는 "잉크 색 + 밝기를 알파로" 한 장(`assets/graphics/inkmap/map.png` + `map.json`, 2400×1936, 동경 98.5°~127.5°·북위 23.0°~42.5°, 가장자리 페이드아웃 없음)이다. 모든 쇼(`act1`, `act2`, `longzhong`)와 지난 이야기 배경이 이 한 장을 공유해 런타임에 각자의 `Lon0~Lat1` 범위로 위치·배율만 맞춰 그린다.
- 시대 보정(`tools/ui/era_han.json`, `chronicle_map_drafts.era`): 자료는 오늘의 지형이라 후한 말(200년 무렵)에 맞게 덧씌운다. 담기양 『중국역사지도집』 동한·삼국 도면을 기준으로 적당히 맞춘 것이다.
  - 뺀다: 후대에 생긴 호수(홍쩌호·가오유호·웨이산호·뤄마호), 현대 저수지(단장커우·관팅·신안장 등 `Shuiku`), 회수가 홍쩌호를 거쳐 장강으로 가는 후대 물길(`Hudi`의 동쪽 구간).
  - 더한다: 회수가 회포 쪽으로 곧장 바다에 드는 하구, 운몽택(강한평원의 습지: 노이즈로 군데군데 물이 고인 모습). (거야택은 늪지대 성격을 감안해 생략)
  - 바다로 되돌린다: 황하가 흙을 쌓아 넓힌 장쑤 해안, 황하 삼각주(둥잉), 발해 서안.

### 2. 세력의 먹 번짐 (region_<id>.png)

- 세력 땅은 `show.json`의 `Poly`(경도·위도 꼭짓점, 손으로 대충 잡은 다각형)를 래스터로 그린 마스크다.
- 붓 경계: 마스크를 느린 노이즈로 평면째 휘어 읽어(domain warp) 경계가 붓처럼 일렁이게 하고, 작은 노이즈로 가장자리를 거칠게 자른다. 같은 `Layer`의 지역은 같은 휨을 쓰고, 한 점은 가장 많이 덮는 한 지역에만 속해서 이웃 세력이 한 줄에서 만나고 겹치지 않는다(형주·익주 겹침을 이렇게 없앴다). 겹쳐야 하는 지역(동탁의 낙양 → 장안, 조조가 덮는 하북)은 `Layer`를 달리 둔다.
- 마른 붓: 촘촘한 노이즈로 농도를 0.75~1 사이에서 흔들어 종이결이 비치게 한다.
- 번지는 순서: 출발점(`From`, 예: 허도·성도)에서의 거리 + 큰 노이즈를 0–1 "도착 시각"으로 만들어 그림의 회색값(RGB)에 담고, 농도는 알파에 담는다.
- 게임에서는 Kage 셰이더(`inkShaderSrc`)가 `Progress`가 0→1.15로 커지는 동안 도착 시각이 지난 점만 칠한다. 색(`Tone`)은 그릴 때 곱한다. 그래서 같은 그림이 조조의 파랑으로도, 유비의 초록으로도 번진다.

### 3. 붓선·표시·칼·초상

- 붓선(`Strokes`): 미리 그린 둥근 붓 자국(`dab.png`)을 경로를 따라 촘촘히 찍는다. 끝으로 갈수록 가늘어지고 붉은 진군선(또는 `Arrow`)은 끝에 화살촉 두 획.
- 이름·고리(`Marks`): 점과 물결 고리는 원(벡터), 이름은 붓글씨 글꼴(나눔손글씨 붓), 초상은 게임의 수묵 초상(`assets/graphics/portraits`)을 작게 액자에 넣는다. 붐비는 곳은 `Off`로 이름·초상을 비켜 놓는다.
- 칼(`Clashes`): codex(이미지 생성)로 그린 `tools/ui/art/clash_swords.png`(마젠타 바탕)를 굽기에서 마젠타를 빼고 어두운 테두리를 둘러 `swords.png`로 만든다. 게임은 크게 떨어져 자리를 잡으며 한 번 흔들리고 먼지 고리를 낸다.

### 굽기 명령

```
# 원본 자료는 저장소에 넣지 않는다(크고 다시 받을 수 있다)
curl -sf -o dem/t_X_Y.png https://s3.amazonaws.com/elevation-tiles-prod/terrarium/6/X/Y.png   # X 49–54, Y 23–27
curl -sfL -o ne/rivers.json https://raw.githubusercontent.com/nvkelso/natural-earth-vector/master/geojson/ne_10m_rivers_lake_centerlines.geojson
curl -sfL -o ne/lakes.json  https://raw.githubusercontent.com/nvkelso/natural-earth-vector/master/geojson/ne_10m_lakes.geojson

python3 -I tools/ui/inkmap_bake.py --base dem ne assets/graphics/inkmap    # 공유 바탕 지도 map.png, map.json
python3 -I tools/ui/inkmap_bake.py dem ne assets/graphics/inkmap/act1      # region_*.png, dab.png, swords.png
```

`show.json`의 지도 범위(`Lon0`~`Lat1`)는 굽기와 게임이 같이 쓴다. 화면을 꽉 채우는 쇼(`Solid`)는 범위의 가로세로 비가 화면(1280×850)과 같도록 잡는다.

## show.json

```json
{
 "Lon0": 102.79, "Lon1": 124.41, "Lat0": 30.0, "Lat1": 41.6,
 "Solid": true,
 "Regions": {"cao": {"Label": "조조", "At": [116.7, 33.4], "From": [113.85, 34.03], "Tone": "blue", "Layer": 0, "Poly": [[107, 35], …]}},
 "Marks":   [{"ID": "dongzhuo", "Name": "동탁", "Portrait": "dongzhuo", "At": [112.45, 34.62], "Off": [0, 0]}],
 "Strokes": {"qiandu": {"Points": [[112.45, 34.62], …], "Width": 8, "Tone": "red", "Arrow": false, "Label": ""}},
 "Clashes": {"guandu": {"At": [114.4, 35.3]}}
}
```

- `Solid`: 검은 바탕에서 화면 전체를 채우고 장면 무대와 모서리 판을 가린다(막 사이 요약). 없으면 무대 위에 반투명하게 얹고 지도는 화면 높이의 88%(아래는 대화창).
- `Tone`: `ink`(먹), `deep`(차가운 먹), `wash`(옅은 먹), `pale`(땅을 살짝 밝힘: 작은 세력), `gold`(가리키는 땅), `fire`(불), `red`(진군선), 진영색 `blue`(조조)·`green`(유비)·`crimson`(손권)·`yellow`(원소). 진영색은 지도에 맞게 어두운 갈색 쪽으로 누른 색이다. 1막은 마지막 조조·원소 구도에만 진영색을 쓴다.
- `veil`(+`Soft`): 이야기하는 땅 밖을 지도 바탕색으로 가린다. `Soft`가 있는 지역은 굽기에서 `Poly` 바깥을 `Soft` px 너비로 흐리게 칠하고 한 번에 나타난다(1막 서막의 `han`: 한나라 밖과 요동을 가려 대강의 영토만 보이게, 사용자 11-30).
- `Marks`에 `ID`가 없으면 `marks` 단계에서 차례로 떠오르고 `In` 지역이 번지면 가라앉는다(융중대의 군웅).

## 장면에서 부르기 (Step.Ink)

장면 비트의 단계에 `"Ink": "<쇼> <동사> [id] [+초]"`를 둔다.

| 동사 | 하는 일 |
|---|---|
| `open` / `close` | 지도가 알파로 서서히 떠오름 / 사라짐 |
| `marks` | ID 없는 이름들을 차례로 |
| `wash <지역>` / `fade <지역>` | 먹이 번짐 / 걷힘(`fade`는 붓선에도 쓴다) |
| `stroke <붓선>` | 붓선을 긋는다 |
| `mark <ID>` / `unmark <ID>` | 이름·초상을 띄움 / 가라앉힘 |
| `clash <칼>` / `unclash <칼>` | 칼을 꽂음 / 거둠 |

`+2.6`처럼 끝에 초를 붙이면 쇼가 그만큼 늦게 시작한다. 단계의 `After`를 쓰면 그 줄의 글이 단계를 기다리지만 `+초`는 글을 붙잡지 않는다. 장면 검사(`scenes.Check`)가 동사·인자 수·`+초`를 확인한다.

## 막 사이 요약은 웨이포인트다

- 장면 노드 다음이 `Bare` 나레이션이면 막 사이 요약이다(`Data.IsRecap`). `Waypoints()`에 `Recap`으로 들어가서 장면 이동 목록(`요약 · 1막 요약`)과 지난 이야기 그래프에 함께 나온다. 이야기가 요약에 닿으면 지난 이야기 기록도 남는다(`Engine.Reached`).
- 1막 요약은 서주 이후 갈림길 구간 안이라 그래프에서 세 갈래 모두에 있다.
- 지난 이야기에서 요약을 고르면 `다시 보기`가 있다(그 요약이나 같은 갈래의 뒤 지점에 닿았으면). 누르면 게임과 상관없이 요약만 틀어 주고(`recap_play.go`: 게임은 멈춰 있고 아무것도 바뀌지 않는다) 끝나면 창으로 돌아온다. 클릭은 넘기기, Esc는 닫기. 요약 지점의 기록이 있으면 `여기서 시작`으로 그 자리부터 이어 할 수도 있다(요약을 보고 17장으로).
- 제목·설명은 `chronicle.json`의 `c16-summary`·`c27-summary`·`c27v-summary`.

## 막 사이 요약의 나레이션 (Bare)

- `narrate` 노드에 `"Bare": true`를 두면 창 없이 화면 아래(하단에서 136px)에 한 글자씩 나온다(대사와 같은 속도). 글자 둘레에 어두운 테두리를 둘러 지도 위에서 읽힌다.
- 다 나오면 2.6초 머문 뒤 0.8초에 걸쳐 사라지고 다음 노드로 넘어간다. 클릭은 처음엔 글을 다 보이고, 다음엔 바로 넘긴다.
- 지문 나레이션은 쓰지 않는 원칙의 예외다: 막 사이 요약에서만 쓴다.

## 확인하는 법

- `go run ./cmd/_uidemo-vm -ui storyplay -node c16-sum1 -frames 2400 -every 60 -mp4 act1.mp4`: 그 노드부터 클릭 없이 이야기를 흘려 본다(웨이포인트가 아닌 노드도 된다).
- 융중대: `-ui scenenode -stage c24-longzhong,c24-y01,…,c24-y12`.
- 결과 기록: `result/20261129/longzhong-inkmap/`, `result/20261129/act-recap/`.
