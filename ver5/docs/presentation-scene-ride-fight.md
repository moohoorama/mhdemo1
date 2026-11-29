# 달리며 싸우는 장면 만들기 (26장 당양 돌파)

26장 장면 `c26-break`는 조운이 아두를 품고 장판 들길을 남서쪽으로 달리는 장면이다. 하후은과 한 번 엇갈려 떨어뜨리고,
튕겨 나와 땅에 꽂힌 청강검을 말 위에서 숙여 뽑는다. 뒤쫓아 붙는 기병 열 기는 창과 검으로 떨어뜨리며 끝까지 멈추지 않는다.
이 문서는 장면을 어떻게 만들었는지(이야기 결정, 맵, 도트, 엔진, 연출 생성기, 확인)와 사용자가 지적해 고친 점을 적는다.
다른 장수로 비슷한 장면(말 위 추격전, 돌파)을 만들 때 그대로 따라 하면 된다.

| 부분 | 파일 |
|---|---|
| 대사·노드 | `assets/scenario/hero/story26.json` (`c26-break`, `c26-e01`, `c26-grant-qinggang`) |
| 장면 | `assets/scenes/ch26.json` `c26-break` — 손으로 고치지 않고 생성기로 쓴다 |
| 연출 생성기 | `tools/scene_beats/changban_break.py` |
| 맵 | `tools/scene_maps/changban_road.py` → `assets/graphics/maps/S_changban_road.json` |
| 조운 장면 도트 | `tools/doteditor/tools/mounted_kits/zhaoyun_scene.py` → `tools/doteditor/units/zhaoyun.yaml` → `assets/sprites/zhaoyun.spr` |
| 검 든 조운 | `tools/doteditor/units/zhaoyun_sword.yaml` `sweep_end` |
| 엔진 | `internal/gui/scene_sword.go`(검 효과), `player.go`(`walking`), `scene.go`·`scene_strike.go`(`Gait`), `internal/scenes/` |

## 1. 이야기 정하기

- 처음 생각은 전투 안의 일기토로 청강검을 얻는 것이었다. 사용자는 하후은 돌파를 장면 연출로 보여 주기로 했다. 청강검은 항상
  얻은 채로 출진하고(`c26-grant-qinggang`), 전투의 보조 목표는 "장판교 건너편엔 조운만 간다"로 바꿨다(`stage26.json` `bridge`).
- 순서는 사용자가 정했다. 하후은과 한 번 엇갈린다 → 떨어진다 → 검이 돌며 날아가 70도로 꽂힌다 → 달리며 숙여 뽑는다 →
  기병 열 기가 돌아서 추격한다 → 오른쪽·왼쪽 하나씩 → 좌우 하나씩 → 셋(찌르기, 양쪽 창 한꺼번에 막기, 연속 찌르기) →
  마지막 셋 동시(섬광, 검 소리, 셋 다 낙마) → 계속 달린다.
- 대사는 하후은 한 줄뿐이다: "패잔병이 여기도 있었군. 죽어라!" "조 승상의 검을 메는 하후은이다"는 어색하다는 지적으로 뺐다.
  나머지는 동작으로 보여 준다.

## 2. 맵: 긴 들길

`changban_road.py`가 만든다. 12×150 칸의 띠 맵이고, 가운데 u 5~7에 흙길이 있다. 풀은 장판 맵과 같은 누런 색조다.
바닥에는 `mottle_ground`(`tools/title_reel/extend_map.py`)로 둥근 황무지 얼룩을 넣었다. 길가에는 피난민이 버린 자루, 부러진 창,
쓰러진 깃발, 수레를 놓아 속도감이 보이게 했다.
**u -3~14는 비운다.** 기병이 다니는 줄(u 2~10)과 빈 말이 빠져나가는 땅이다. 원래 쓰려던 광릉 들판 맵은 풀빛과 소품이 광릉이라
새로 만들었다.

## 3. 도트: 말이 멈추지 않는 장면 줄

전투 시트의 공격은 제자리에서 휘두르는 동작이라, 달리는 중에 쓰면 말이 멈춘다. 그래서 조운 시트에 장면 전용 줄을
3D 변환으로 더했다. 이 키트(`zhaoyun_scene.py`)는 관우 연진 줄(`guanyu.py`)과 같은 방식이다.

| 줄 | 프레임 | 하는 일 |
|---|---|---|
| `ride` | 4, 반복 | 목 위로 숙여 달리기(`lean` -.3, 걷기는 -.18). 장면 `Gait`로 걷기 대신 씀 |
| `look_l` / `look_r` | 8 | 숙인 채 고개만 왼쪽/오른쪽으로 돌렸다가 돌아옴 |
| `thrust_r` / `thrust_l` | 10 | 고개를 먼저 돌리고 창을 당겼다가 **네 프레임(80·70·60·30ms) 만에** 몸을 옆으로 꺾으며 길게 찌름. 끝까지 뻗은 프레임에서 150ms 멈춘 뒤 되돌림 |
| `parry` | 8 | 창을 가로로 들어 양쪽 창을 한꺼번에 받음 |
| `pickup` | 12 | 왼쪽으로 깊이 숙여 땅의 검을 쥐고 들어 올림 |

키프레임 하나는 `key(hand, dir, lean, twist, bend, shift, grip, look, gait…)`로 적는다.

- `hand`: 오른손 위치. `dir`: 창 방향.
- `lean`: 몸 앞뒤 기울기(음수는 앞). `twist`: 어깨 돌림(음수는 오른쪽). `bend`: 몸을 옆으로 꺾음(양수는 왼쪽).
- `grip`: 왼손이 자루를 쥐는 자리. `look`: 고개 돌림.

다음 셋이 이 장면을 위해 더한 것이다.

- **다리 위상 `paced`**: 각 프레임 시간으로 말 다리의 위상(`gait`)을 계산한다. 그래서 줄이 몇 ms든 다리가 걷기 속도
  (480ms에 한 걸음)로 이어진다. 줄을 바꿀 때 다리가 튀지 않는다.
- **고개 돌리기 `look`**: 머리는 3D가 아니라 방향마다 그린 2D 도장이다. `look` n이면 몸 방향에서 45도씩 n칸 옆 방향의
  머리 도장을 찍는다(`looking`, `LOOK_SIGN`). 남서쪽을 볼 때 오른쪽(`look -2`)이면 뒤통수가, 왼쪽이면 오른쪽 아래를 보는 얼굴이 된다.
- **닿는 프레임은 줄의 절반 시점**: 엔진의 `impactTime`은 앞 절반 프레임 시간의 합이다. 그래서 찌르기는 다섯째 프레임이 닿는
  프레임이다. 생성기의 `IMPACT`(초)도 이 값과 같아야 한다.

굽기:

```
grid.py rows zhaoyun <row> <n> <ms…>   # 줄 자리 만들기(이미 있으면 생략)
grid.py export zhaoyun --anim <row>
grid3d_mounted.py zhaoyun --unit zhaoyun_scene --base none --anims ride,look_l,look_r,thrust_r,thrust_l,parry,pickup --denoise
grid.py import zhaoyun
python3 tools/spritebuild/build.py tools/doteditor/units/zhaoyun.yaml
```

굽고 나서 옛 줄(전투에서 쓰는 352프레임)이 바뀌지 않았는지 비교하고, `internal/sprite/testdata/units/zhaoyun*.png` 골든을 다시 만든다.
마지막 베기는 검 시트(`zhaoyun_sword`)의 공격 마지막 프레임에서 궤적을 지운 한 프레임 `sweep_end`(260ms)를 쓴다.

## 4. 엔진

- **`sword_throw` / `sword_take`** 효과(`scene_sword.go`): 검이 배우 자리에서 솟아 세 바퀴 남짓 돌며 포물선으로 날아가
  `At` 칸 땅에 날부터 박혀 70도로 선다(0.62초, 박힐 때 쇳소리). `sword_take`는 꽂힌 검을 지운다. 줍기 동작의 손이 닿는 때에 건다.
- **`Gait`** 단계: 배우가 걷는 동작을 시트의 반복 줄로 바꾼다(`-`면 다시 `walk`). 조운은 질주 시작에 `Gait: ride`를 건다.
- **달리는 중 동작이 끝나면 걷기로**: 예전에는 이동 중에 `Play`(줍기, 고개 돌리기)가 끝나면 서기 자세로 돌아갔다. 그러면 말이
  다리를 멈춘 채 미끄러졌다. 지금은 이동 중이면 `walking()`(걷기 또는 `Gait`)으로 돌아간다(`player.go` `update`).
- 장면 검사는 장면 안 `Sprite` 단계로 바꾼 시트의 동작도 `Pose`·`Gait`로 인정한다(`check.go` `posable`).

## 5. 연출 생성기: 한 시계로 짜기

`changban_break.py`는 하후은 대사가 끝난 때를 0초로 하는 하나의 시계 위에 모든 단계를 놓는다. 검사가 통과해야
`ch26.json`에 쓴다.

1. **조운의 위치를 식으로 둔다.** 조운은 곧은 이동 한 번(`Ease: line`, 속도 1.6)으로 일정하게 달린다. 그러면 어느 때든 그의
   자리는 `zy_v(t) = 10 + 5.71·t`다. 장면이 따라가기(`Follow`)로 카메라를 붙인다.
2. **기병은 닿는 시각에 맞춰 옮긴다.** `PLAN`에 (기병, 옆 줄, 붙는 시각, 떨어지는 시각)을 적는다. 기병은 돌아서서 바깥 줄로
   들어가 따라오다, 붙기 `CUT`(0.6)초 전부터 조운 바로 옆 줄로 붙는다. 붙은 뒤에는 같은 빠르기로 나란히 달린다.
   `speed_for`가 "그 시각에 그 칸에 닿는 빠르기"를 계산한다.
   - 먼저 붙는 기병일수록 길에 가까운 바깥 줄을 쓴다(`APPROACH`). 그래야 옆으로 붙을 때 다른 기병의 줄을 가로지르지 않는다.
3. **일격은 닿는 시각에서 거꾸로 건다.** `strike(by, at, motion, land, tempo)`는 `land - IMPACT/tempo`에 `Strike`를 건다.
   떨어지면 `Drop`과 `Sprite: light_cavalry_horse`로 바꾸고, 빈 말은 길 밖(u -2, 13, -4)까지 단번에 빠지며 느려진다(`Free`).
4. **고개 돌리기**는 찌르기 사이 틈이 날 때만 `Play: look_l/look_r`로 넣는다. 찌르기가 끊어도 찌르기 첫 프레임이 이미 고개를
   돌린 상태라 튀지 않는다.
5. **적의 찌르기는 짧게**: 기병 일격은 `Tempo` 2.4다. 막힌 기병의 `hit`는 찌르는 프레임이 보인 뒤(`FOE_HOLD`)에 건다.
   먼저 걸면 당기는 모습만 보인다.
6. **쉴 새 없이**: 기병은 줍기 1.2초 뒤부터 0.35~1초 간격으로 붙는다(줍기 2.0 → 3.2, 4.0, 5.0, 5.35, 6.3, 6.65, 마지막 8.1).
   앞 찌르기가 끝나기 전에 닿는 찌르기는 `Tempo` 1.6(`QUICKS`)이다.
7. **마지막 셋**: 셋이 함께 찌르고, 창끝이 나가는 순간 섬광이 터진다. 그때 조운의 `Sprite`를 검 시트로 바꾼다(섬광이 가린다).
   한 프레임 `sweep_end`로 크리티컬 일격을 넣고 셋이 함께 떨어진다. 잡힌 이동이 끝나기 0.1초 전에 `Free` 이동을 이어 걸어,
   조운은 같은 빠르기로 화면 밖까지 달린다(끝난 뒤 걸면 한 프레임 선다).

생성기가 스스로 하는 검사(`check()`):

- 모든 일격이 닿는 시각에 둘이 1.3칸 안에 있다.
- 두 기병이 같은 줄에서 0.3초 넘게 겹치지 않는다(빈 말 포함, 화면 안만).
- 누구도 조운의 몸을 뚫고 지나가지 않는다.

간격을 바꿀 때는 `PLAN`, `PAIR`, `STOP_T`, `QUICKS`, 고개 돌리기 시각만 고치고 다시 돌린다. 검사가 걸리면(예: 빈 말 둘이 겹침)
나가는 자리를 바꾼다.

```
python3 tools/scene_beats/changban_break.py      # 검사 후 ch26.json에 씀
```

## 6. 확인

```
lockf -k <scratch>/capture.lock go run ./cmd/_uidemo-vm -ui scenenode -stage c26-break,c26-e01 -frames 1150 -mp4 <scratch>/v.mp4
go test -p 1 ./internal/scenes/ ./internal/content/ ./internal/sprite/
go test -p 1 ./internal/gui -run 'TestScene|TestScenario|TestUIContent'
go test -p 1 ./internal/core -run 'TestStageChangban'
```

녹화에서는 질주(6초쯤부터)를 0.5초 간격으로 뽑아 한 장으로 본다. 찌르기, 막기, 줍기는 조운 둘레를 잘라 크게 보고 프레임을
하나씩 넘겨 본다. 결과: `result/20261129/changban-breakthrough/`(v1), `result/20261130/changban-breakthrough-v2/`, `-v3/`.

## 7. 사용자 지적과 고친 것

| 지적 | 원인 | 고친 것 |
|---|---|---|
| 앞만 보며 팔과 창만 8프레임 동안 스르륵 움직임 | 찌르기가 팔만 움직이는 고르게 느린 줄 | 고개 먼저 → 당김 → 네 프레임 찌르기, 몸 꺾기(`bend`)와 어깨 돌림, 더 긴 뻗음. 달릴 때 숙이기(`ride`), 사이에 고개 돌리기 |
| 적 기병은 당기기만 하고 찌르지 않음 | 찌르는 프레임 전에 `hit`가 끊음 | `Tempo` 2.4, `hit`는 찌르는 프레임이 보인 뒤 |
| 검을 지나친 뒤에 줍는 모션 | 검을 조운이 닿는 자리보다 뒤에 꽂음 | 손이 닿는 때의 조운 자리 +0.3칸에 꽂음 |
| 줍기 뒤 말이 선 채 미끄러짐 | 이동 중 `Play`가 끝나면 서기로 돌아감 | 엔진: 이동 중이면 걷기(`Gait`)로 |
| 마지막에 벤 자세로 서 있음 | 멈췄다가 다시 달리게 짰음 | `sweep_end` 0.26초, 멈추지 않고 질주 |
| 기병 간격이 넉넉함 | 1.6~2.4초 간격 | 절반으로, 숨 돌릴 틈 없이 |

흰 섬광, 아두가 안 보이는 것, 황무지 땅은 사용자가 흠이 아니라고 했다.
