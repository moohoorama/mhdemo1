# 도원결의 타이틀과 후속 장면 작업 노트

[적벽대전 3안 본편 적용](../../result/20261221/redcliff-apply/summary.md) · [타이틀 1배](../../result/20261221/redcliff-apply/title/frame-0096.png) · [12초 영상](../../result/20261221/redcliff-apply/title.mp4) · [갑판 확대](../../result/20261221/redcliff-apply/decks.png)

승인된 적벽 3안에서 전선 16척 중 5척의 갑판에 위군 전사자를 한 명씩 추가했다. 흙둑과 잔교 주변의 19명은 그대로 두었다. 배와 전사자, 화염은 같은 위치를 기준으로 움직인다. 본편과 단독 데모가 `title_redcliff.go`에서 장면을 실시간으로 그린다. ver5에서 `python3 tools/title_reel/redcliff.py`로 배치를 재생성한다. `caffeinate -d -i go run ./cmd/_uidemo-vm -ui title -node c27-summary -preset desktop1x -frames 97 -at 96`로 메뉴를 포함해 확인한다. 메뉴를 숨기려면 `-ui titleredcliff`를 쓴다.

**본편 필수 조건** 게임 시작 인트로와 진행도별 타이틀은 모두 실시간 렌더링한다. 완성 화면을 미리 그린 프레임은 검토용으로만 쓴다. 2026-12-21 [전면 실시간 렌더 전환](../../result/20261221/title-realtime-render/summary.md)으로 회맹·서주·백문루·융중 및 보관용 장판교의 구운 타일 아틀라스(`bakedLoop`, `.png`/`.idx` ~38.7MB)를 모두 제거하고 실시간 렌더링(`ebiten.FilterPixelated`)으로 전환했다. 회맹은 단상 계단 우측 하부를 지면까지 목재 벽·보·기둥으로 마감했고, 백문루는 임시 폴리곤 성가퀴 대신 게임 기존 `floor_rampart`·`rwall`·`rrim` 성가퀴 타일과 `scenemap` 수몰 타일을 사용한다.

2026-12-21 본편은 **도원결의 → 반동탁연맹 회맹 → 서주 불탄 마을 → 백문루의 비 → 융중의 봄 → 연의 적벽대전 → 연의 수몰된 번성** 순서로 진행된다. 타이틀은 게임 배속과 관계없이 1배속이다. 당양과 장판교는 본편 타이틀에서 제외하고 전용 데모로 보존했다. 5장 사수관 전투 진입부터 11장까지는 회맹을 보여준다. 12장 첫 기록인 불탄 마을(c12-start)부터 15장까지 서주를 보여준다. 16장 하비성(c16-flood)부터 23장까지는 백문루를 보여준다. 24장(c24-start)부터 연의 적벽 전투 진입까지는 융중을 보여준다. 연의 27장 결산(c27-summary) 또는 그 이후 연의 기록이 있으면 적벽을 보여준다. 연의 번성 전투 이후 38장 맥성부터 정상 기록이 있으면 다른 경로의 기록과 함께 있어도 번성을 우선한다. 가상 기록만 있으면 융중을 유지한다. 낙봉파는 후보에서 제외했다. 방통의 전투·평복 조형은 별도로 본편에 적용했다.

## 다음 세션에서 이어가기

적벽까지 본편 적용 완료. 후속 장면은 미정이다. 아래는 제작 당시의 검토 기록이다.

## 적벽대전 제작 이력

[적벽대전 3안 실시간 시안](../../result/20261221/redcliff-live/summary.md) · [게임 캡처 1배](../../result/20261221/redcliff-live/final/frame-0096.png) · [12초 반복](../../result/20261221/redcliff-live/index.html). 전사자 1안 하체 수정본과 4안, 흙둑·목재 잔교, 전선 16척, 영천 화염과 화계 지면 효과를 장면 엔진에서 구동한다. ver5에서 `caffeinate -d -i go run ./cmd/_uidemo-vm -ui titleredcliff -preset desktop1x -frames 720 -at 96`로 확인한다. 배치와 모션 검토 중이며 본편 미적용, 해금 시점 미정.

[전사자 1안 하체 경계 수정](../../result/20261221/prone-hip/summary.md). 1안 수정본 승인, 4안 유지. 본편 미적용.


[적벽 경보병 원화 기반 새 도트와 검토](../../result/20261221/prone-blind/summary.md). 직전 체격 수정 도트는 폐기하고 언덕과 황무지 구도는 유지한다. 1·4안 흑백 그림체 검토 5/5. 사용자 검토 후 배치 예정이며 본편 미적용.


[적벽 3안 언덕과 황무지 및 전사자 체격 수정](../../result/20261221/redcliff-ridge/summary.md). 나무가 있는 구도는 폐기했다. 경보병 1·4안의 팔과 다리를 다시 그렸다. 단독 검토 후 전장 배치 예정. 본편 미적용.


[경보병 전사자 재작화](../../result/20261221/prone-redraw/art.png) 기준 [1·4안 네 방향 도트](../../result/20261221/prone-art-dot/compare.png) 이후 [투구와 팔 수정안](../../result/20261221/prone-elbows/compare.png) 검토 중. 본편 미적용.

[적벽 타일 구도와 전사 경보병 4안](../../result/20261221/redcliff-prone/summary.md) 중 1·4안 선택. [경보병 네 방향](../../result/20261221/prone-four/compare.png) 검토 중. 타이틀 및 본편 미적용.

적벽 3안 [게임 타일 참조 원화](../../result/20261221/redcliff-tiles/art.png) 검토 중. 잔교 간격 조정 검토. 이전 [원화](../../result/20261221/redcliff-paint/art.png) 보관. 타이틀 전반에 fallen_royal_guard 도트를 재사용하지 않는다. 흙둑과 목재 잔교로 연결하고 도트화 때 영천 울타리 및 화계 지면 불꽃을 사용한다. 본편 미적용.

이전 3안 폐기. [전투 직후 나루](../../result/20261221/redcliff-aftermath/aftermath.png)는 이전 시안. 전사자, 부러진 창, 깃발, 난파선과 불길만 남긴다. 본편 미적용. 재현은 결과 폴더 summary.md 참고.

이전 [적벽 자연 배치 3·4안](../../result/20261221/redcliff-natural/index.html). 육구 전선 1배 유지. 3안은 나루 간격과 정박 위치, 진채 배치를 변경했고 4안은 선단 사이에 빈 물길을 냈다. 선택 전. 재현은 결과 폴더 summary.md 참고.

이전 [적벽 1배 비교](../../result/20261221/redcliff-1x/index.html). 육구 안개전 galley를 원본 크기로 사용한 3안과 4안이다. 선택 전이며 재현은 결과 폴더 summary.md 참조.

이전 [나루·갑판 수정안](../../result/20261221/redcliff-ferry/index.html). 3안은 강하 나루의 돌바닥과 잔교, 4안은 적벽 선단의 목선과 갑판을 적용했다. 기존 돛단배 안을 대체하며 선택 전이다. 재현은 결과 폴더 summary.md 참조.

[적벽 3안과 4안 AI 그림 비교](../../result/20261221/redcliff-compare/index.html). 두 안은 독립 시안이며 선택 전이다. 결과 폴더에서 sh refs.sh로 참조를 준비하고 각 안의 layout.png, 공통 assets.png와 ground.png를 해당 prompt.txt에 첨부한다. 3안은 수면 반사와 진채 화재, 4안은 화선 접촉과 불씨에 초점을 둔다. 도트와 본편은 미적용.

융중 다음 작업은 적벽대전이다. 기존 세 안과 [4안 화선 접촉](../../result/20261221/title-to-redcliff/contact.png)을 비교한다. 4안은 결과 폴더에서 python3 contact.py로 재현한다. 선택과 해금 시점은 미정이며 본편에는 아직 적용하지 않았다.

## 보관한 당양과 장판교

이하 과거 기록의 당양·장판교 재생 명령은 -ui title 대신 -ui titledangyang -node c27-start를 사용한다. 본편 26장 전투와 이야기 장면은 유지한다.

장판교 1안 선택. 양안을 잇고 목교 중앙의 장비가 화면 좌하단에 오도록 구도를 옮겼다. 다리 건너 선두에 기병 두 줄을 두고 장비와 병사들의 신체 비율을 맞췄다. [벡터 구도](../../result/20261221/changban-bank/bridge.svg)를 확정했다. 결과 폴더에서 python3 layout.py로 생성한다. 나무를 둑으로 옮겼다. [AI 시안](../../result/20261221/changban-ai/preview.png) 승인. 결과 폴더의 refs.sh로 참조 자료를 준비해 layout.png, units.png, terrain.png 순으로 prompt.txt와 함께 첨부했다. AI 시안 승인 후 [정지 도트](../../result/20261221/changban-dot/bridge.png)를 제작했다. 결과 폴더에서 bash capture.sh 후 uv run --with pillow compose.py로 재현한다. 정지 도트 승인 후 [선두 세 장수의 테마색](../../result/20261221/changban-leaders/bridge.png) 승인. [장판교 8초 모션](../../result/20261221/changban-motion/bridge.mp4)을 승인 후 적용했다. changban-motion에서 uv run --with pillow --with pyyaml python motion.py로 재현한다. changban-leaders에서 uv run --with pillow --with pyyaml compose.py로 재현한다. 군세 전진과 후퇴는 제외한다.

[본편 전환 영상](../../result/20261221/changban-apply/title.mp4) · [가로·세로](../../result/20261221/changban-apply/check.png) · [재현 원본](changban.zip). 원본을 result/YYYYMMDD/에 풀고 changban-apply에서 uv run --with pillow --with pyyaml python bake.py를 실행한다. changban.png와 changban.idx를 ver5/assets/graphics/effects/에 복사한 뒤 sh capture.sh로 확인한다.

다음은 [적벽 벡터 후보](../../result/20261221/changban-apply/choices.png). 왼쪽부터 황개의 화선 접근, 조조의 선단에 번지는 불, 강변 진채로 옮겨붙는 불이다. 구도·해금 시점 미정. python3 redcliff.py로 재현한다.

[융중 본편 영상](../../result/20261221/longzhong-apply/title.mp4) · [세로 화면](../../result/20261221/longzhong-apply/portrait/frame-0006.png) · [재생성 원본](longzhong.zip)

[백문루 적용 화면과 삼고초려 두 후보](../../result/20261221/baimen-apply/index.html) · [영상](../../result/20261221/baimen-apply/title.mp4) · [세로](../../result/20261221/baimen-apply/portrait/frame-0006.png)

35px 방천화극을 세운 백문루를 본편에 적용했다. 816×544, 12fps, 36장으로 3초 반복한다. ver5에서 `uv run tools/title_reel/baimen.py`로 재생성하고 `caffeinate -d -i go run ./cmd/_uidemo-vm -ui title -node c16-flood -frames 180 -at 60 -mp4 reports/uidemo/baimen.mp4`로 확인한다. 삼고초려는 [초가 앞에서 기다리는 유비 1안](../../result/20261221/longzhong-wait/index.html)으로 진행한다. 24장 c24-c05에서 동자와 대사를 숨긴 전경과 근경을 비교했다. 결과 폴더에서 sh render.sh로 재현한다. 화각은 2안 전경으로 결정했다. [최신 시안 및 제갈량 등장 영상](../../result/20261221/longzhong-yard/index.html). 두 아우는 길에서 우상(NE)을 보고 기다린다. 융중 공유 맵과 24장 등장은 본편에 적용했다. 24장부터 816×544 융중 타이틀을 10fps로 8초간 반복한다. 재생성 원본을 result/YYYYMMDD/작업명/에 풀고 sh render.sh와 uv run bake.py를 차례로 실행해 longzhong.png와 longzhong.idx를 ver5/assets/graphics/effects/에 복사한다. 결과 폴더에서 sh render.sh, sh story.sh, bash verify.sh로 재현한다. 당양과 번성은 이미 적용했다.

[서주 본편 영상](../../result/20261220/xuzhou-title-apply/title.mp4) · [가로](../../result/20261220/xuzhou-title-apply/game/frame-0120.png) · [세로](../../result/20261220/xuzhou-title-apply/portrait/frame-0006.png) · [승인 원본](xuzhou-east-flow.zip)

서주의 수면과 수차 아래 날개는 좌상에서 우하로 움직인다. 원본 816×544, 12fps, 120장을 게임에서 한 장당 5틱씩 재생한다. 회맹과 같은 타일 재생기를 사용한다. ver5에서 재생성 및 확인한다.

```bash
bash tools/title_reel/xuzhou.sh
caffeinate -d -i go run ./cmd/_uidemo-vm -ui title -node c12-start -frames 600 -at 120 -out reports/uidemo/xuzhou -mp4 reports/uidemo/xuzhou.mp4
```

## 회맹

[회맹 본편 영상](../../result/20261220/title-coalition/title.mp4) · [본편 캡처](../../result/20261220/title-coalition/game/frame-0120.png) · [서주 피난길 초기 구도](xuzhou-road.svg)

회맹은 [승인한 배치](coalition-five-ahead.zip)의 816×544 배경에 장수 25명과 화면 밖까지 이어지는 보병을 담았다. 보병의 대기 동작, 군기, 화로와 그림자가 12초마다 이어진다. 오른쪽 줄 여섯 번째부터 조조·하후돈·유비·관우·장비다. ver5에서 아래 명령으로 원본을 다시 굽고 게임 화면을 촬영할 수 있다. 재생은 타이틀 진입 때만 중복을 제거한 타일 묶음과 프레임 인덱스를 불러온다.

```bash
bash tools/title_reel/coalition.sh
caffeinate -d -i go run ./cmd/_uidemo-vm -ui title -node c05-battle -frames 720 -at 120 -out reports/uidemo/coalition -mp4 reports/uidemo/coalition.mp4
```

[번성 본편 영상](../../result/20261220/title-fancheng/fancheng.mp4) · [빈 도원 원본 도트 확정 화면](../../result/20261220/orchard-original/empty.png) · [확정본과 재촬영 자료](orchard-original.zip)

번성은 reel.json의 Flood와 S_title_fancheng 지도, title_stern 선미를 사용한다. 60fps로 480프레임마다 배와 물결이 반복된다. ver5에서 아래 명령으로 확인한다.

```bash
caffeinate -d -i go run ./cmd/_uidemo-vm -ui title -node c38r-maicheng -frames 480 -at 110 -out reports/uidemo/fancheng -mp4 reports/uidemo/fancheng.mp4
```

[당양 본편 영상](../../result/20261220/title-dangyang/dangyang.mp4) · [당양 재생 코드](../../ver5/internal/gui/title_dangyang.go) · [타이틀 회귀 검사](../../ver5/internal/gui/title_dangyang_test.go)

승인본은 장판파 길에서 60fps로 768프레임을 반복한다. 경기병 10기가 일곱 차례 접근한다. 한 번 베고 질주로 돌아갈 때는 검격과 회수 18프레임, 복귀 2프레임이다. 협공은 12프레임 간격으로 이어 벤다. 배역은 reel.json의 Chase 항목에 있고 편집 원본은 ver5/tools/doteditor/units/title_*.yaml에 있다. 재촬영은 ver5에서 다음과 같이 한다.

```bash
caffeinate -d -i go run ./cmd/_uidemo-vm -ui title -node c27-start -frames 780 -at 99,314,326,768 -out reports/uidemo/dangyang -mp4 reports/uidemo/dangyang.mp4
```

가상은 c26v-start, 전투 진입 시점은 c26-battle과 c25v-battle로 확인한다. 아래의 3차 영상과 초기 시안 기록은 제작 당시의 버전이다.

![본편 가로 화면에서 도원결의와 오른쪽 메뉴](oath.jpg)

## 본편에서 확인할 곳

- [타이틀 데이터](../../ver5/assets/scenes/title/reel.json)의 맨 위 `Loop`가 `oath`다. [생성기](../../ver5/tools/title_reel/build.py)도 같은 값을 쓴다. 기존 28컷과 [진행 조건](../../ver5/assets/scenes/title/unlock.json)은 보존했다. 원래 방식으로 계속 재생하려면 `Loop`를 비운다. 한 번 비교할 때는 아래의 `titlereel` 데모로 충분하다.
- [재생 코드](../../ver5/internal/gui/title_reel.go)는 `S_title_peach_grove`의 (4, 4)를 중심으로 2.65배 확대한다. 세 형제는 처음과 끝에 모두 우상단을 향한다. 마지막 쉼 1.2초 뒤 같은 무대에서 첫 동작만 다시 시작한다. 카메라와 꽃잎은 계속 흐른다. 한 주기는 60fps에서 약 422프레임이다. 화면을 눌러도 다음 컷으로 넘어가지 않는다.
- 배경 밝기는 82%로 낮추고 메뉴 쪽 48~84% 구간에서 덧씌운 검정의 불투명도를 0에서 67%로 올렸다. 가로에서는 중심이 왼쪽 36%, 위에서 54%에 놓인다. 세로에서는 메뉴를 아래에 두고 가로세로 비율에 맞춰 세 형제를 위로 올린다. 900×1200에서 장비와 로고가 겹치지 않는지, 1080×2400과 2400×1080에서 빈 가장자리가 생기지 않는지 함께 본다.
- 기존 원형 인트로는 새 게임에서 황건적 관련 컷부터 시작하고 `c01-battle` 이후 도원결의를 연다. `reelShown`은 실패 기록을 제외하고 분기된 막은 같은 막의 기록과 대조한다.

저장소 루트에서 다음 명령으로 각각 본편과 원형 도원결의를 촬영한다.

```bash
(
  cd ver5
  caffeinate -d -i go run ./cmd/_uidemo-vm -ui title -frames 900 \
    -at 90,220,421,422,423,844 -out reports/uidemo/oath -mp4 reports/uidemo/oath.mp4
  caffeinate -d -i go run ./cmd/_uidemo-vm -ui titlereel -node oath \
    -frames 100 -at 90 -out reports/uidemo/oath-circle
)
```

## 다음에 이어갈 구상

공통 흐름은 도원결의 → 반동탁연맹 → 서주 대학살 → 비 내리는 서주성과 백문루의 여포 → 삼고초려 → 당양의 조운과 장판파의 장비 → 적벽대전이다. 이후 연의와 가상으로 나뉜다. 당양과 장판교는 아래에서 두 경로의 연출을 비교한 예다. 표의 순서는 3차 검토 영상의 순서이며 실제 노출 순서는 미정이다.

![위 두 줄은 연의, 아래 두 줄은 가상. 각 줄은 왼쪽부터 표의 순서대로 읽는다.](branches.jpg)

|경로와 영상 시작|시안 ID|장면과 다시 볼 부분|
|---|---|---|
|연의 00:00|`rush`|당양의 조운. 우상에서 좌하로 추격하고 정면의 적은 좌하에서 우상을 향해 달려든다. 좌우 협공, 한쪽 연속 추격을 섞은 측면 반격 9회와 정면 기병 3회·보병 5회. 찌르기 10컷은 조운에게만 1프레임씩 적용한다. 하후은 대결은 뺐다.|
|00:08|`flood`|수몰된 번성. 비와 물결 속에서 관우가 좌하의 큰 전선 위에서 우상을 본다. 기존 나무다리 널판과 목책을 조합해 선미와 방향타만 보인다.|
|00:16|`shore`|임저의 강가. 물을 마시는 적토마의 목과 눈, 흔들리는 나무, 바닥에 댄 언월도와 간헐적으로 날리는 수염·전포를 본다.|
|00:24|`tent`|장비의 군막. 좌상 횃불과 침상, 눈을 뜬 채 자는 장비. 오른쪽 어둠 속의 두 사람은 좌상향 경보병의 윤곽을 검게 하고 눈과 칼날만 빛낸다.|
|00:32|`bed`|백제성. 넓은 침상에서 유비의 머리는 우상, 발은 좌하에 놓인다. 제갈량은 침상 옆에 엎드린다.|
|00:40|`empty`|연의 결말. 도원의 세 사람 자리에 쌍고검·청룡언월도·장팔사모만 남긴다. 도입과 같은 구도로 비교한다.|
|가상 00:48|`refuge`|장판교. 조운과 장비가 추격군을 바라보고 그 뒤로 피난민과 호위병이 건넌다.|
|00:56|`grain`|익주의 민심. 가맹관의 백성과 곡식 자루, 나누어 주는 사람의 손과 행렬을 본다.|
|01:04|`king`|한중왕 유비. 면양의 단상 위에 오른 유비와 신하들. 황제 등극과 구도가 구별되어야 한다.|
|01:12|`wall`|강릉의 미방. 근위병 차림의 미방과 성벽 위 수비병이 칼과 활로 막는다. 적은 화면 밖부터 걸어와 12프레임 걸음과 11프레임마다 한 단씩 오르는 동작을 잇는다. 항아리와 성 아래 건물, 사다리 밑에서 갑자기 생기는 병사를 피한다.|
|01:20|`mist`|육구 안개전. 아이소메트릭 배율이 같은 전선 여섯 척을 안개가 가린다. 그림자와 물결은 선체에 붙인다.|
|01:28|`crown`|가상 결말. 유비와 관우·장비 뒤쪽의 더 높은 어좌에 상황 헌제가 앉는다. 하단의 신하가 벽과 난간을 뚫지 않는지 확인한다.|

## 시안 복원

[시안 원본 묶음](preview-source.zip)에 3차 도트 YAML과 대조 PNG 11종, 지도 7개, 출연·동작 데이터와 데모 코드를 넣었다. 게임 원본과 Go, uv, ffmpeg가 있는 Mac에서 복원한다. 스크립트가 세 단계 위의 저장소를 찾으므로 작업 폴더 깊이를 유지한다. 아래 명령은 저장소 루트에서 시작한다. 결과 폴더 안에서만 시안용 SPR을 만들고 Go의 `-overlay`로 데모에 연결한다.

```bash
mkdir -p "result/$(date +%Y%m%d)"
work="$(mktemp -d "result/$(date +%Y%m%d)/intro-resume-XXXXXX")"
python3 -m zipfile -e docs/intro_new_concept/preview-source.zip "$work"
(
  cd "$work"
  uv run --with pyyaml python bake.py
  python3 setup.py 40 rush flood shore tent bed empty refuge grain king wall mist crown
  bash check_assets.sh
  bash demo.sh rush -frames 480 -at 25,65,105,145,185,225,265,305,345,385,425,465
)
```

이제 `$work/rush/`에 40프레임마다 바뀐 열두 컷이 있다. 한 편을 온전히 재생하려면 같은 셸에서 다음을 실행한다. `rush`를 표의 다른 ID로 바꾸면 해당 장면을 녹화할 수 있다.

```bash
(
  cd "$work"
  python3 setup.py
  bash demo.sh rush -frames 480 -at 232,282 -mp4 "$PWD/rush.mp4"
)
```

## 수정할 때

1. `shots.py`의 배치와 당양 진입표를 수정하면 `python3 shots.py`로 `shots.json`과 `waves.json`을 갱신한다. 지형 생성기는 `maps.py`다. 직접 수정한 JSON은 생성기를 실행하면 덮어쓰므로 따로 보관한다.
2. 동작과 전경은 `preview.go.txt`에서 조정한다. 좌상·우상·좌하·우하는 화면 기준 NW·NE·SW·SE다. 당양에서는 접촉하는 순간 창끝과 적의 중심선을 보고, 강릉에서는 발을 딛는 동안 발바닥이 움직이는지 본다. 시안의 480프레임은 8초짜리 촬영 기준이다.
3. 새 도트는 3D로 자세를 잡고 **실제 게임의 인물·말·타일 원본을 함께 첨부**해 ChatGPT Image로 시안을 만든다. 기존 머리 크기, 팔레트, 목재 폭에 맞춰 도트 에디터에서 정리한다. `art/*.yaml`을 고치면 `bake.py`를 다시 돌리고 기준 PNG와 차이를 검토한다.
4. 폴더를 옮기거나 연출을 고쳤으면 `python3 setup.py`를 다시 실행한다. `menu.go.txt`는 시안 제작 당시의 메뉴 소스다. 본편에 넣을 때는 현재 재생 코드에 필요한 부분만 옮긴다. 특히 시안의 `grain`과 `shore`는 기존 원형 인트로의 다른 컷과 ID가 겹친다. 새 ID를 정하고 나서 해금 조건을 연결한다.
5. 적용 전에는 첫 실행, 연의·가상 각각의 진행 기록, 타이틀 복귀, 가로·세로 전환, 두 주기 이상의 꽃잎과 카메라 연속성을 캡처한다. 방통은 [조형 기록](../../ver5/tools/doteditor/profile/pangtong.md)과 `-ui deploy -stage B30R`, `-ui scenenode -stage c30v-a02`로 다시 볼 수 있다.

로컬 결과가 남아 있으면 [본편 도원결의 영상](../../result/20261220/oath-title-pangtong/oath.mp4), [3차 비교 화면](../../result/20261220/title-isometric-v3/index.html), [그림 제작 과정](../../result/20261220/title-isometric-v3/artwork.html), [12편 연속 영상](../../result/20261220/title-isometric-v3-mp4/title-isometric-v3.mp4)을 열면 된다. `result/`는 Git에서 제외된다. 이 문서의 두 이미지와 원본 묶음으로도 위 작업을 재개할 수 있다.

## 12월 20일 추가 검토 · 청홍검 3안과 번성·빈 도원

[3안 연속 영상](../../result/20261220/zhaoyun-sword-motion-2/three.mp4) · [¼배속 동시 비교](../../result/20261220/zhaoyun-sword-motion-2/slow.mp4) · [번성](../../result/20261220/zhaoyun-sword-motion-2/flood.mp4) · [빈 도원](../../result/20261220/zhaoyun-sword-motion-2/empty.mp4)

당양의 정면 공격은 이 단계에서 고정 길이 청홍검으로 검토했다. A는 어깨 위에서 내려베기, B는 수평으로 가로베기, C는 상체를 낮춘 뒤 올려베기다. 백마 속도는 초당 5.25, 보병은 1.72 모델 단위로 맞췄다. 같은 3회 접촉 조건으로 비교한다. 이 영상에서는 정면 보병만 시험했다. 선택 뒤에는 해당 3D 포즈와 기존 조운 도트를 함께 ChatGPT Image에 첨부해 도트 시안을 만든다. 본편과 기존 3차 영상은 유지했다.

[추가 원본](sword-review.zip)을 위에서 복원한 시안 폴더에 겹쳐 풀면 번성의 노와 건물이 빠지고 빈 도원의 무기 조형이 바뀐다. 아래 명령은 그 폴더 안에서 실행한다. 기존 데모의 rush는 여전히 창 시안이며 3D 영상은 별도 렌더다.

```bash
uv run --with pyyaml python bake.py
python3 setup.py
bash check_assets.sh
for s in flood empty; do
  bash demo.sh "$s" -frames 480 -at 110 -mp4 "$PWD/$s.mp4"
done
uv run --with numpy --with pillow python sword.py
uv run --with numpy --with pillow python fall.py
uv run --with numpy --with pillow python gait.py ride 0 1 2
bash render.sh
```

선미를 다시 그릴 땐 `uv run --with pyyaml --with pillow python ship.py`를 실행한다. 지도 생성기 실행 뒤에는 `CANONICAL_MAPS=yes bash check_assets.sh`로 저장 형식을 정리한다.

## 최신 검토 · 양쪽에서 따라붙는 기병

**수공 관우와 무기만 남은 도원은 위 수정본으로 승인됐다.** 노와 건물이 없는 번성, 날과 자루의 연결을 바로잡은 빈 도원을 유지한다. 수공 관우는 본편에 적용했다. 연의 엔딩 빈 도원은 1:1 비교에서 왼쪽에 놓인 원본 도트로 확정했다.

당양은 위의 정면 보병 시안에서 [후방 기병 3안](../../result/20261220/chase-both-flanks/three.mp4)으로 교체해 비교한다. [느린 화면](../../result/20261220/chase-both-flanks/slow.mp4)에서 왼편과 오른편의 타격을 차례로 본다. 각 편은 60fps, 576프레임이다. 화면 왼쪽 → 오른쪽 → 오른쪽 → 왼쪽으로 따라붙고 조운은 적 기수의 상체를 겨눈다. 검을 쓰는 손은 유지하고 허리와 어깨를 돌린다. A 내려베기, B 가로베기, C 올려베기 중 선택은 보류 중이다.

[후방 기병 3D 소스](chase-both-flanks.zip)를 저장소의 새 `result/YYYYMMDD/작업명/` 폴더에 풀고 그 안에서 `bash make.sh`, `bash render.sh`, `python3 verify.py` 순서로 실행한다. 이 묶음은 앞의 정면 보병 시안과 별도로 실행한다. 도트 작업 시 선택한 좌우 자세와 기존 조운 원본을 함께 참고한다.

## 당양 도트 최종 시안 · 기병 선공과 청홍검 반격

[메뉴 없는 영상](../../result/20261220/dangyang-parry/clean.mp4) · [타이틀 화면](../../result/20261220/dangyang-parry/title.mp4) · [여섯 교전 ¼배속](../../result/20261220/dangyang-parry/slow.mp4)

기존 조운·기병 도트와 3D 자세를 함께 첨부해 얻은 그림을 바탕으로 상체와 검을 다시 찍었다. 청홍검을 세워 적 기병의 선공을 막고, 24프레임 뒤에 반격한다. 세 가지 검술을 좌우에서 한 차례씩 사용했다. 여섯 번의 접근 방향, 시점, 거리와 각도는 영상 생성 단계에서 추첨한다. 본편은 도원결의를 유지한다.

[당양 원본](dangyang-parry.zip)을 저장소의 새로운 `result/YYYYMMDD/작업명/` 폴더에 풀고 그 안에서 `bash replay.sh 1251218664`를 실행하면 제출 영상과 같은 순서로 녹화된다. `bash replay.sh`로 실행하면 다른 조합을 추첨한다. 매번 같은 이름으로 영상을 저장하므로 이전 결과를 보존할 때는 새 폴더를 사용한다. 맥의 Go, uv, ffmpeg가 필요하다.

- `cast.png`, `motion.jpg`, `concept.png`, `review.png`는 각각 게임 원본, 3D 자세, 생성 그림, 도트 확대본이다.
- `dots.py`와 `neutral.py`가 게임의 말 보행 원본 위에 투구, 팔, 칼과 전포를 올려 YAML과 SPR을 만든다. `duel.txt`는 카메라, 발굽 먼지, 검격과 낙마를 제어한다.
- `plan.py`가 `arrivals.json`에 시드와 접근표를 저장한다. 각 행은 반격 프레임, 방향(−1은 왼쪽), 동작(0은 내려베기, 1은 가로베기, 2는 올려베기), 접근 프레임 수, 측면 이동 폭이다.

### 당양 도트 수정본

[이전·수정 비교](../../result/20261220/dangyang-retouch/compare.mp4) · [수정 영상](../../result/20261220/dangyang-retouch/clean.mp4) · [타이틀](../../result/20261220/dangyang-retouch/title.mp4)

당양 도트 원본을 새 작업 폴더에 푼 뒤 [수정 파일](dangyang-retouch.zip)을 그 위에 풀고 앞의 재현 명령을 실행한다. 청홍검 조운의 질주 4컷과 두 기병의 말·안장·장화는 게임 원본으로 맞췄다. 팔꿈치와 손목을 나눠 그리고 얼굴이 돌아가는 방향과 칼날의 윤곽을 다듬었다. 이전과 같은 추첨값으로 비교했다. 검토용 영상이며 본편에는 적용하지 않았다.

### 최신 당양 시안 · 창을 내지르기 전 선제 베기

[정속](../../result/20261220/dangyang-first-cut/clean.mp4) · [타이틀](../../result/20261220/dangyang-first-cut/title.mp4) · [⅛배속](../../result/20261220/dangyang-first-cut/slow.mp4)

이 버전에서는 경기병이 창을 당길 때 조운이 먼저 벤다. 이전 검막기 컷은 사용하지 않는다. 경기병은 준비 4컷과 피격 1컷을 각각 3프레임씩 유지한다. 조운은 타격 3프레임 전부터 8컷을 1프레임씩 재생한다. 원본 청홍검의 넓은 3색 검광과 경기병의 창 준비 자세는 `references.png`, 새 동작은 `attack.png`로 비교한다.

[선제 베기 단독 원본](dangyang-first-cut.zip)을 저장소의 새 `result/YYYYMMDD/작업명/`에 풀고 `bash replay.sh 1251218664`를 실행한다. 시드를 생략하면 새 접근표를 뽑는다. 본편은 도원결의를 유지했다.

### 당양 조운 검격 가속 시안

위 선제 베기 원본을 새 작업 폴더에 푼 뒤 [검격 변경분](dangyang-snap.zip)을 그 위에 풀고 같은 시드로 재생한다. 8컷 중 1~2는 준비, 3~4는 검광과 타격, 5~6은 감속, 7~8은 손 회수다. uv run --with pillow --with pyyaml python speed.py 로 검끝 간격을 확인한다. 형제 폴더 dangyang-first-cut에 같은 시드의 slow.mp4가 있으면 bash compare.sh 로 ⅛배속 비교 영상을 만든다.

### 당양 검격 강조 시안

선제 베기 원본 dangyang-first-cut.zip을 새 작업 폴더에 풀고 [강조 변경분](dangyang-accent.zip)을 덮어 쓴다. bash replay.sh 1251218664로 재생한다. 직전 dangyang-snap 폴더가 옆에 있으면 bash compare.sh로 비교한다. 준비를 한 프레임 앞당겨 기준 자세와 6회 이동(1·2·6·7·3·2), 회수까지 8컷이다. speed.py가 검끝 비율을 검사한다.

### 당양 조운 18프레임 시안

새 작업 폴더에 dangyang-first-cut.zip을 풀고 [18프레임 변경분](dangyang-hold.zip)을 덮어 쓴다. bash replay.sh 1251218664로 재생한다. 옆에 dangyang-accent 폴더가 있으면 bash compare.sh로 정속 비교 영상을 만든다. 기존 검격 8컷을 2프레임씩 노출하고 마지막 컷은 2프레임 더 유지한다. 타격은 9번째 프레임에 시작한다.

### 당양 조운 협공과 질주 복귀

새 작업 폴더에 dangyang-first-cut.zip을 풀고 [협공 변경분](dangyang-flanks.zip)을 덮어 쓴다. bash replay.sh 1251218664로 정속, 메뉴, 확대 영상을 재생성한다. 18프레임에 복귀 2컷을 더했다. 두 기가 협공할 때는 12프레임 간격으로 이어 베고 마지막에만 복귀한다. plan.py에서 접근 묶음과 교차 여부를 지정하고 각 묶음의 시점, 검격과 진입 폭을 시드로 변주한다.

### 빈 도원 무기 재작업 (비교용 보관)

[원본 묶음](orchard-weapons.zip) · [이전과 수정 비교](../../result/20261220/orchard-weapons/comparison.png) · [전체 화면](../../result/20261220/orchard-weapons/empty.png)

기존 게임 캡처와 무기 확대본을 ChatGPT 이미지 생성에 첨부했다. 시안에서 언월도의 용 장식, 쌍고검의 다른 손잡이 색과 금빛 가드, 장팔사모의 굽은 날을 살려 도트 4종을 제작했다. 본편은 그대로다. 저장소의 새 result/YYYYMMDD/작업명 폴더에 풀고 bash capture.sh로 촬영한다. dots.py가 YAML을 다시 만든다.

### 반동탁연맹 1안 구도 검토

[제후들의 회맹 쿼터뷰 구도](coalition-layout.svg). 좌하단 삼형제와 우상단 원소 사이에 길을 비우고 양옆에 제후들을 세웠다. 오른쪽은 타이틀 메뉴 자리다. 배치 검토용이며 본편에 적용하지 않았다.

### 2026-12-20 반동탁연맹 회맹 수정 구도

[회맹 시안과 제작 원본](coalition-muster.zip)에는 메뉴와 설명을 제외한 SVG, 게임 조형 참조표, 생성 그림, 660×440 도트가 있다. 단상의 원소를 기준으로 오른쪽에 조조·하후돈·유비·관우·장비를 한 줄로 세웠다. 본편에는 적용하지 않았다. result/날짜/coalition-muster 아래에 풀고 sh rebuild.sh로 재생성한다.

[회맹 그림자 수정본](coalition-shadows.zip)은 원소의 검을 줄이고 바위를 제거했다. 병사·막사·군기에는 게임의 shadows.py를 적용했다. 재생성 방법은 압축 파일의 summary.md에 있다.

[회맹 대기 애니메이션 시안](coalition-idle-loop.zip)은 불꽃과 군기, 보병 76명의 개별 대기 동작을 12초 주기로 재생한다. 압축을 풀고 index.html을 열면 반복된다. 본편 미적용.

[회맹 정렬 PNG와 제작 파일](coalition-ranks.zip)은 양쪽에 5×5 대형을 두 개씩 배치한 시안이다. 기존 영상은 이전 배치다.

[회맹 대열 연장 PNG 및 제작 원본](coalition-extended.zip)은 원소 기준 양쪽 울타리와 군막을 정렬하고 20 간격의 보병 및 32 간격의 군웅 대열을 좌하단 밖까지 늘린 시안이다.

[회맹 오른쪽 장수 순서 조정 PNG와 원본](coalition-right-row.zip)은 무장과 노장 뒤 3~7번째에 조조·하후돈·유비·관우·장비를 세웠다.

[군웅 다섯 명을 앞세운 회맹 PNG와 제작 파일](coalition-five-ahead.zip)에서 조조부터 장비까지는 오른쪽 6~10번째다.

### 서주 4안 · 멈추지 않는 물레방아

[벡터와 재생성 원본](xuzhou-waterwheel.zip) · [반복 영상](../../result/20261220/xuzhou-waterwheel/wheel.mp4)

불탄 방앗간과 끊어진 다리 사이로 물이 좌상단에서 우하단으로 흐른다. 쓰러진 주민과 수레는 움직이지 않고, 물레방아는 10초에 한 바퀴 돈다. 메뉴가 놓이는 오른쪽을 피해 바퀴와 짚신을 왼편에 뒀다. 벡터 구도 검토용으로 본편에는 아직 적용하지 않았다.

[방앗간·수차 단독 시안과 재생성 코드](xuzhou-mill.zip) · [10초 회전 영상](../../result/20261220/xuzhou-mill/mill.mp4). 224×176 셀을 12fps로 재생한다. 개울은 확인용이며 투명 시트에서는 분리했다. 본편 미적용.

[서주 전체 마을 도트 시안 및 제작 원본](xuzhou-village.zip) · [10초 반복 영상](../../result/20261220/xuzhou-village/xuzhou.mp4). 불탄 중원 마을에 기존 주민의 쓰러진 자세를 배치했다. 본편 적용 전 검토용이다.

[서주 전투맵 타일 시안과 재생성 파일](xuzhou-game-tiles.zip) · [10초 영상](../../result/20261220/xuzhou-game-tiles/xuzhou.mp4) · [원본 크기](../../result/20261220/xuzhou-game-tiles/native.png). 단양의 풀 색 설정과 본편 흙길, 강둑, 물결 8장, 끊어진 목교를 게임에서 렌더링했다. 기존 마을 배치와 수차를 유지한 검토용 시안이다.

[서주 동향 물살 영상](../../result/20261220/xuzhou-east-flow-2/xuzhou.mp4) · [재생성 파일](xuzhou-east-flow.zip). 강둑과 마을은 고정하고 수면과 수차 아래 날개가 좌상에서 우하로 움직이게 했다. 이 버전을 본편에 적용했다. [타이틀 인트로 스킬](../../.agents/skills/title-intro/SKILL.md)에 바닥 타일 재사용과 색감 조정 기준을 기록했다.

### 2026-12-20 백문루의 비

[구도 3안 비교](../../result/20261220/baimen-rain-2/index.html) · [설계 및 재현](../../result/20261220/baimen-rain-2/design.md) · [배치 원본](../../result/20261220/baimen-rain-2/draw.py)

서주 불탄 마을 다음 후보. 16장 하비성 심문 전으로 잡아 물에 잠긴 길, 성 안 시가지, 처마 너머의 여포를 비교했다. 1안을 추천하며 아직 선택된 안은 없다. 선택 후 도트와 움직임을 다듬는다. 시작 시점 미정, 본편 미적용.

### 2026-12-21 백문루 1안 쿼터뷰

[수몰 장터 구도](../../result/20261221/baimen-quarter/1@2.png) · [재현 코드](../../result/20261221/baimen-quarter/draw.py). 해당 폴더에서 `uv run draw.py`로 재현한다. 16장 장터와 백문루를 한 화면에 재배치했다. 성벽과 수면, 방천화극은 임시 표현이며 화로에 불빛이 남아 있다. 구도 확정과 반복 연출은 미정, 본편 미적용.

[백문루 1안 확대 및 수면 안개 비교](../../result/20261221/baimen-mist/index.html) · [원본](../../result/20261221/baimen-mist/mist.png) · [재현 코드](../../result/20261221/baimen-mist/draw.py). 1안의 배치와 시선을 유지하고 450×300으로 화면을 좁혔다. 성벽 너머 물에만 안개를 얹었다. 해당 폴더에서 `uv run draw.py`로 재현한다. 확대본 검토 중이며 영상과 본편 적용은 미정이다.

[여포 기마·도보 8방향](../../result/20261221/lubu-combat-ref/grid.png) · [도보 전투 원형 배치](../../result/20261221/baimen-ji/combat@2.png). 도보 NE 대기 첫 프레임을 그대로 쓰면 날이 깃과 겹친다. 별도 월아 시안은 미채택. 두 폴더에서 각각 sh show.sh, uv run combat.py 순으로 재현한다. 본편 미적용.

[방천화극 길이 비교](../../result/20261221/baimen-short/compare.png) · [단축본](../../result/20261221/baimen-short/short@2.png). 기마 전투 날과 손, 접지점을 유지해 53px에서 35px로 줄였다. 20261221의 baimen-upright, baimen-short 순으로 uv run draw.py 실행. 검토 중이며 본편 미적용.

### 2026-12-21 융중의 봄 · 움직임 수정

[전경과 확대 재생](../../result/20261221/longzhong-breeze/index.html) · [8초 영상](../../result/20261221/longzhong-breeze/spring.mp4). 2안 화각 유지. 기존 장면의 수목 8장과 그림자를 다시 재생하고 한 장뿐인 평복 대기에 인물별 호흡과 장비의 고개 움직임을 추가했다. 회전하던 잎 대신 평면 도트 5종을 10Hz로 바꿔 가며 흩날린다. 결과 폴더에서 sh render.sh와 sh check.sh로 재현한다. 동작 검토 중이며 본편 미적용.

## 당양 확대 배율 검토

[조운 2배](../../result/20261221/dangyang-2x/zhaoyun.mp4) · [장판교 전환 포함](../../result/20261221/dangyang-2x/title.mp4). 보관본 5.3배 유지. 결과 폴더에서 sh render.sh 뒤 sh verify.sh로 재현한다.

[조운 4배](../../result/20261221/dangyang-4x/zhaoyun.mp4) · [전환 포함](../../result/20261221/dangyang-4x/title.mp4) · [2배, 4배, 5.3배 비교](../../result/20261221/dangyang-4x/comparison.png). 2배와 같은 방식으로 재현하며 본편 미적용.
