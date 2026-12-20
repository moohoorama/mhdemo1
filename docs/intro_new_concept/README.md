# 도원결의 타이틀과 후속 장면 작업 노트

2026-12-20 기준 본편에는 **도원결의 1안만** 적용했다. 첫 실행부터 세 형제가 맹세하는 모습이 반복된다. 진행도에 따른 교체와 아래 열두 편은 시안 단계다. 낙봉파는 후보에서 제외했다. 방통의 전투·평복 조형은 별도로 본편에 적용했다.

![본편 가로 화면에서 도원결의와 오른쪽 메뉴](oath.jpg)

## 본편에서 확인할 곳

- [타이틀 데이터](../../ver5/assets/scenes/title/reel.json)의 맨 위 `Loop`가 `oath`다. [생성기](../../ver5/tools/title_reel/build.py)도 같은 값을 쓴다. 기존 28컷과 [진행 조건](../../ver5/assets/scenes/title/unlock.json)은 보존했다. 원래 방식으로 계속 재생하려면 `Loop`를 비운다. 한 번 비교할 때는 아래의 `titlereel` 데모로 충분하다.
- [재생 코드](../../ver5/internal/gui/title_reel.go)는 `S_title_peach_grove`의 (4, 4)를 중심으로 2.65배 확대한다. 세 형제는 처음과 끝에 모두 우상단을 향한다. 마지막 쉼 1.2초 뒤 같은 무대에서 첫 동작만 다시 시작한다. 카메라와 꽃잎은 계속 흐른다. 한 주기는 60fps에서 약 422프레임이다. 화면을 눌러도 다음 컷으로 넘어가지 않는다.
- 배경 밝기는 82%로 낮추고 메뉴 쪽 48~84% 구간에서 덧씌운 검정의 불투명도를 0에서 67%로 올렸다. 가로에서는 중심이 왼쪽 36%, 위에서 54%에 놓인다. 세로에서는 메뉴를 아래에 두고 가로세로 비율에 맞춰 세 형제를 위로 올린다. 900×1200에서 장비와 로고가 겹치지 않는지, 1080×2400과 2400×1080에서 빈 가장자리가 생기지 않는지 함께 본다.
- 기존 원형 인트로는 새 게임에서 황건적 관련 컷부터 시작하고 `c01-battle` 이후 도원결의를 연다. `reelShown`은 실패 기록을 제외하고 분기된 막은 같은 막의 기록과 대조한다. 새 시안의 해금 시점과 서로 다른 경로의 세이브가 섞였을 때 적용할 기준은 아직 정하지 않았다.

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

당양의 정면 공격은 창 대신 고정 길이 청홍검으로 다시 검토 중이다. A는 어깨 위에서 내려베기, B는 수평으로 가로베기, C는 상체를 낮춘 뒤 올려베기다. 백마 속도는 초당 5.25, 보병은 1.72 모델 단위로 맞췄다. 같은 3회 접촉 조건으로 비교한다. 이 영상에서는 정면 보병만 시험했다. 선택 뒤에는 해당 3D 포즈와 기존 조운 도트를 함께 ChatGPT Image에 첨부해 도트 시안을 만든다. 본편과 기존 3차 영상은 유지했다.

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
