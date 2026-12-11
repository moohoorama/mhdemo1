# 빌드 도구

이 문서가 맡는 범위: 에셋·앱 빌드 명령(스프라이트, 상태 아이콘, 거점 그림, Android APK)과 Android 빌드의 설계.
값이 다르면 `Makefile`, `tools/build_android.py`, `tools/spritebuild/build.py`를 따른다.

## debug와 release

`go run ./cmd/srpg-gui`는 debug가 기본이며 디버그 메뉴와 탐색 AI `자동실행`을 사용할 수 있다. `-debug=false`는 이 도구를 숨긴다. `go build -tags release`로 만든 앱에서는 `-debug=true`를 주어도 활성화되지 않는다.

`make`의 기본 목표는 `desktop`이며 기존 garble 데스크톱 빌드에 `-tags release`를 사용한다. `make desktop-mac`·`desktop-mac-intel`·`desktop-win`으로 대상을 고른다. `make android`·`android-arm64`도 `--release`로 빌드하며 설치 대상은 `bin/android/srpg-ver5-release.apk`다. 개발 APK는 `make android android-install ANDROID_MODE=debug`로 빌드·설치한다. 모드가 빌드 태그와 APK 경로를 함께 결정하도록 연결해, debug를 빌드하고 예전 release를 설치하는 일이 없게 한다. 기본 `ANDROID_MODE=release`는 유지한다. 이미 debug APK를 빌드했다면 `make android-install ANDROID_MODE=debug`로 설치만 한다.

## Windows 설치 프로그램

`make windows-portable-plain`은 garble 없는 Windows x64 release 단일 실행 파일 `bin/win/srpg-ver5-portable-plain.exe`를 만든다. 설치하지 않고 이 파일만 실행할 수 있다. 최초 실행 시 파일 안의 에셋을 `%LOCALAPPDATA%\srpg-portable`에 풀고 이후 재사용하므로 캐시 디스크 공간이 필요하다. 새 빌드는 별도 캐시를 사용하며 오래된 캐시는 자동 삭제하지 않는다. 저장 데이터와 설정은 기존 `%APPDATA%\srpg-cli`에 둔다. Windows 코드 서명은 없다.

Defender 탐지 비교용으로 `make windows-installer-plain`을 실행하면 garble 없이 같은 release 태그와 설치 구성을 사용해 `bin/win/srpg-ver5-setup-plain.exe`를 만든다. 기존 난독화 빌드는 보존한다. 탐지가 해소되는지는 Windows에서 확인해야 한다.

Go와 garble, NSIS (`makensis`)를 설치한 뒤 `make windows-installer`를 실행한다. macOS에서도 Windows x64 실행 파일을 교차 빌드하고 `bin/win/srpg-ver5-setup.exe`를 만든다. macOS에서 NSIS는 `brew install makensis`로 설치한다. 빌드 도구 경로는 `GARBLE`과 `MAKENSIS`로 지정할 수 있다.

설치 파일은 게임 실행 파일과 `assets/`를 함께 담는다. Windows에서 실행하면 현재 사용자의 `%LOCALAPPDATA%\Programs\SRPG`에 설치하고 시작 메뉴 바로가기 및 앱 제거 항목을 만든다. 저장과 설정은 `%APPDATA%\srpg-cli`에 별도로 남으며 게임을 제거해도 지우지 않는다. 설치 파일은 코드 서명하지 않았다. 기존 `make desktop-win`은 설치 파일 없이 실행 파일만 만든다.

Windows 실행 파일과 설치 프로그램은 Android와 같은 그림의 `tools/windows/app.ico`를 사용한다. 실행 파일 리소스 `cmd/srpg-gui/icon_windows_amd64.syso`도 함께 보관하므로 일반 빌드에는 추가 도구가 필요 없다. 그림을 변경한 뒤에는 uv·Pillow와 LLVM의 `llvm-rc`, `llvm-cvtres`를 설치하고 `make windows-icon`으로 둘을 다시 만든다. 도구가 PATH에 없으면 `LLVM_RC=/경로/llvm-rc LLVM_CVTRES=/경로/llvm-cvtres`를 지정한다.

## 에셋 빌드

```sh
python3 tools/spritebuild/build.py     # tools/doteditor/units/*.yaml → assets/sprites/*.spr (형식: presentation-sprite.md)
uv run --with pillow python tools/build_status_icons.py   # 상태 아이콘 수제 픽셀 원본 → assets/graphics/status/
uv run --with pillow python tools/build_effects.py        # 수제 픽셀 원본 → assets/graphics/{effects/projectiles,effects/fx(+_light),map/outside,ui/ui}.png, .json
uv run --with numpy --with scipy --with pillow python tools/spellsim.py --bake   # 물·불·땅 책략 시뮬레이션 → assets/graphics/effects/spells/<spell_…>.png, .json (책략마다 한 시트)
uv run --with numpy --with scipy --with pillow python tools/floodsim.py --bake   # 수공 3초(둑 붕괴) 높이장 시뮬레이션 → assets/graphics/effects/flood/suigong.json, .idx, suigong_depth.png (FLOOD_RES=1이면 옛 해상도)
```

```sh
python3 tools/build_extra.py                                   # ../assets_candidate 그림 → assets/graphics/map/extra.png, effects/*.png (index.json의 extra, anims의 불·연기·향로 줄)
python3 tools/scene_maps/scene_v2.py --rev REV S_id ...      # git 판의 옛 형식 장면 맵 → 형식 2(땅 글자·높이·물체·성벽 줄; `b`→다리 판, `c`→성벽 줄, `h`→높이 2). 지금 맵은 모두 형식 2
python3 tools/scene_maps/backdrops.py                          # 장면 원경 → assets/graphics/backdrops/*.png (index.json의 backdrops)
python3 tools/scene_maps/scene_props.py                        # 색만 바꾼 장면 그림(누런 깃발, 금빛 병풍)과 새·반짝임 → ../assets_candidate/tiles
python3 tools/scene_maps/join_overlay.py                       # 알파만 쓴 그림자: 모서리 삼각형 jshade_*, 절벽 밑동 cfoot_* → ../assets_candidate/tiles
python3 tools/scene_maps/tall_cliff.py                         # 높은 장면 절벽 tcliff_*: 전투 맵 절벽 블록의 바위 면 행을 쌓음 → ../assets_candidate/tiles (그 뒤 build_extra.py)
python3 tools/scene_maps/diorama.py --write                   # 판 단면 조각(scene.json board의 board_*_pu/pv_k, 성벽·통로·물체 성벽의 *_cut_*) → ../assets_candidate/tiles (그 뒤 build_extra.py). `--preview DIR`
python3 tools/scene_maps/small_bridge.py                       # 장면 다리 판 sbridge_u/v(전투 다리의 반 크기, 작은 칸 하나) → ../assets_candidate/tiles (그 뒤 build_extra.py)
python3 ../assets_candidate/tools/gen_3d_castle.py --write      # 옛 형식 장면용 성벽·성문(성문은 아치 가운데에서 갈라 반 칸 조각) → ../assets_candidate/tiles
python3 ../assets_candidate/tools/gen_pixel_castle.py --write    # 형식 2 성벽 칸·성가퀴·밑동 그림자·성문 조각(도트로 직접) → ../assets_candidate/tiles (--preview 경로: 확인 그림; 그 뒤 build_extra.py)
python3 ../assets_candidate/tools/gen_pixel_kit.py --write       # 전투 성벽 wall_clean_*·성문 gatehouse_{closed,open}_{u,v}_{0..3}, 울타리 fence_*·마을 village_0..3·주둔지 camp와 불탄 판, 실내 벽 wall_*_{nw,ne}·바닥 floor_*(같은 방식) → ../assets_candidate/tiles (--compare 경로: 지금 그림과 비교; 그 뒤 build_extra.py. 스킬 pixel-iso-kit)
python3 tools/build_ground_tiles.py                             # 여울·평지 땅 경계 조각 두 벌(물가·흙길 경계 모양과 음영을 빌려 새 질감) → assets/graphics/map/tileset.png, index.json의 tileset (원본 tileset.png에 한 번만)
python3 ../assets_candidate/tools/gen_scenery.py --install     # 땅 장식(풀포기·자갈·여울의 늪 수풀 …)·소나무·거점 깃발 → assets/graphics/map/scenery.png, scenery.json
python3 ../tools/unit3d/scene_props3d.py                        # 3D 모델 장면 소품 → ../assets_candidate/tiles (--review: 옛 그림과 비교, 이름을 주면 그 소품만, --out=경로; 그 뒤 build_extra.py)
python3 tools/pixelize_tree.py [이름 …]                         # 장면 나무: codex 그림(../assets_candidate/tiles/sources/*.png) → 3D 렌더와 같은 크기·피벗의 도트 (값은 sources/trees.json; 그 뒤 build_extra.py)
python3 tools/doteditor/tools/civ3d.py official wounded …       # 장면 사람 시트(3D 변환, tools/unit3d/scene_people.py)
python3 tools/doteditor/tools/civ3d.py --poses liubei …        # 기존 비전투 시트에 sit·throne 같은 자세 칸만 덧붙임(다른 칸은 그대로)
python3 tools/scene_maps/wire_story.py                         # 장면이 없는 이야기 구간에 assets/scenes/chNN.json의 빈 장면(맵·노드)을 만든다
go run ./cmd/scenefmt                                          # assets/scenes/*.json 줄 배치를 맞춘다(scene_format.py도 이것을 부른다)
```

- `build_extra.py`는 후보의 성벽(도트 `wall_clean_*`, 게임의 `wall_*`를 대신한다)·성문(`gatehouse_{closed,open}_*`)·실내 벽·바닥(같은 이름의 props.png 그림을 덮는다)·울타리·그을음·불탄 구조물·다리 손상·장면 소품과 불·연기 줄을 게임 그림 묶음으로 옮긴다. 옛 기둥 성문(`gate_*`)과 숲 속 덤불 시안은 넣지 않는다. `../assets_candidate/anims/anims.json`의 줄(정지 그림 위에 아스키 프레임, 향로 연기)도 `effects/`에 그린다. 불·연기·향로 줄은 `index.json`의 `"anims"`로 `Assets.Anims`, 그림은 `Assets.Props`로 읽힌다(형식은 [presentation-scene.md](presentation-scene.md)).
- 장면 나무(`stree_*`·`peach_bloom_*`)는 3D 렌더를 그대로 쓰지 않는다. 다시 그리려면: `python3 ../tools/unit3d/scene_props3d.py <이름> --3d`로 렌더를 `../output/scene-props3d/`에 받고(인자 없이 돌려도 칠한 나무는 덮어쓰지 않는다), 정수배 최근접 확대해 1024 마젠타 판에 놓아 codex-image에 참고로 준다. 요청문은 `trees.json`의 `prompt`를 따른다 — "참고는 실루엣·크기·줄기 기울기·가지 배치·빛 방향(왼쪽 위)만, 공 모양 덩이·덩이 위 구멍은 베끼지 말 것, 16비트 손도트처럼 큰 잎 덩이 몇 개·3톤 셀 음영·1px 외곽선"(참고를 그대로 따르라고만 하면 3D 덩이를 그대로 베낀다). 후보 둘 중 고른 그림을 512px로 `sources/<이름>.png`에 두고 `pixelize_tree.py`를 돌린다. 변환 값: `penalty`(그 색을 덜 쓰게, 소나무 밝은 잎), `dark`(가닥·꽃 덩이 사이 어두운 틈을 살림), `bark`+`foot`/`speck`+`inner`(꽃 둘레에 칠한 적갈색 테두리가 껍질색으로 잡히는 것을 테두리·꽃 그늘로).
- 장면 맵은 모두 형식 2다: 맵마다의 스크립트(`tools/scene_maps/<맵>.py`)나 손으로 작은 칸 데이터를 쓰고, 그림은 규칙(`internal/scenemap`, `assets/graphics/scene.json`)이 정한다. [presentation-scene.md](presentation-scene.md) 참고.
- 상태 아이콘 원본·설정은 `../tools/spritetool/assets/ver5-status/`, 런타임은 `assets/graphics/status/`다.
- 수제 픽셀 원본은 `../tools/spritetool/assets/`의 `ver5-projectiles/`(돌·그림자·흙먼지), `ver5-fx/`(책략·전투·피격·장면 효과, 일기토 섬광, 입자), `ver5-outside/`(맵 밖 소나무·돌), `ver5-ui/`(창 테두리, 표시·아이콘, HP바 부품, 두루마리 무늬)다. 스프라이트는 레이어 묶음이고, 레이어는 아스키 격자(`pixels.json`, 팔레트 색) 또는 `gen.py` 함수가 그리는 부드러운 반투명 그림이다. 레이어마다 투명도(하나 또는 프레임별)와 합성(`normal`/`lighter`)이 있어 빌더가 보통 시트와 빛 시트(`_light.png`, 게임이 더하기 합성으로 겹침)로 나눠 굽는다. 각 원본의 `seed.py`는 격자 첫 판을 뽑는 도구(공용 도구 `tools/pixelgrid.py`)로, 다시 돌리면 손질이 지워진다. 런타임은 `Assets.Projectiles`·`FX`·`Outside`·`UI`(`internal/gui/shots.go`).
- 물·불·땅 책략 열다섯(탁류~지룡)의 모양은 손 그림이 아니라 `tools/spellsim.py`의 시뮬레이션이다. 물은 유체(SPH), 불은 열기로 떠오르며 식는 입자, 땅은 쪼개지는 바위 복셀과 흙먼지를 전투맵 공간에서 굴려 원소마다 다른 방식으로 아이소 도트를 찍는다. `--bake`가 프레임마다 그린 부분만 잘라 책략마다 시트 하나(`effects/spells/spell_<기술 id>.png`·`.json`)에 담고(프레임마다 기준점 `anchors`), 효과가 시작된 뒤 몇 초에 맞는지(`hit`)를 적는다. 물·불·땅 열다섯은 제 속도로는 너무 빨리 끝나서 2배 슬로모션(`ELEMENT_SLOW`, 프레임 두 배·`hit`도 두 배)으로 굽는다. 미리보기도 `--slow 2`를 줘야 게임과 같은 길이다. 게임은 그 책략을 처음 쓸 때 시트를 읽어(`assets.go`의 `lookupEffect`, 책략 전부를 부팅 때 펼치면 약 60MB라서) `spell_<기술 id>`가 있는 기술을 그 효과 하나로 범위 전체에 그리고, 피해는 `hit`까지 미룬다(`effects.go`의 `drawSpell`, `player.go`의 `swing`). 상태 책략 여덟(팔진도·혼란·대혼란·독연·독무·봉책·봉쇄·봉격)도 같은 방식으로, 원본은 `tools/spellsim_gas.py`(독)·`spellsim_seal.py`(부적·사슬)·`spellsim_confuse.py`(혼란·대혼란의 물음표)·`spellsim_formation.py`(팔진도)이고 `spellsim.py`의 `baked()`가 고른 안을 모은다. 혼란·봉격·봉책·속박·독에 걸린 유닛 머리 둘레를 도는 표시는 같은 파일의 `MARKS`에서 한 장짜리 시트 `status_mark_<상태>`로 굽고, 궤도는 게임이 계산한다(`status_visual.go`의 `drawStatusMarks`, 몸 뒤 절반은 스프라이트 전에). `--bake 이름…`은 그 시트들만 다시 굽는다. 팔진도의 진형(`spell_eightfold`)은 유닛 아래 땅 층(`groundMarks`)에 깔고, 닿은 유닛마다 같은 편이면 `_ally`, 아니면 `_enemy` 조각을 얹는다. 폭염은 일렬 첫 칸에서 그리며 `spell_inferno`(오른쪽 아래)·`spell_inferno_back`(왼쪽 위)을 좌우로 뒤집어 네 방향을 덮는다. 미리보기는 같은 도구를 이름만 주고 돌리면 `reports/spellsim/<이름>.gif`로 나온다. 만드는 방법은 `.claude/skills/isofx`.
- 수공 연출 전체(굽기·그리기·쇼·25장 연결·소리·바꾸는 법)는 `docs/logic-suigong.md`에 정리했다.
- 범람(수공 3초 데모)은 입자가 아니라 높이장이다. `tools/floodsim.py`가 데모 맵(`internal/gui/uidemo_suigong.go`와 같은 배치: 강 열·둑 행·여울 행)의 바닥 위에서 얕은물방정식을 풀고, 한 격자를 도트 하나로 먼 곳부터 기둥으로 찍는다(`FLOOD_RES=2`가 기본: 도트 1×1픽셀, 물 격자 1단위, 둑 복셀 한 변 2 — 몸 하나(판자·흙덩이)는 그대로 4 크기고 복셀 8개로 나뉘어 그려질 뿐 물리는 몸 단위. `FLOOD_RES=1`은 옛 2×2픽셀. 굽는 데 약 45분, `FLOOD_RES=1`은 약 4분). 협곡의 바위 언덕과 바위 둑도 같은 높이장·같은 화가로 그린다(관우·미축이 서는 `STAND` 둘레만 평평). 연출은 둑 장면과 여울 장면 둘이고(`T_CUT`에 전환) 장면마다 보이는 줄만 굽는다. 여울은 게임 맵에서 `GAP`칸 더 하류라 두 곳이 한 화면에 잡히지 않는다. 프레임은 칸 대각선(u+v) 줄별 조각으로 잘라 굽되 한 장 시트가 아니라 프레임마다 팔레트 번호(255는 투명)를 deflate로 눌러 `suigong.idx`에 담고(스프레이 프레임도 같은 방식, 색표는 json의 `pack.pal`), 게임은 지금 보이는 프레임의 조각만 그림으로 만들고 지난 프레임은 버린다.  게임(`field_surge.go`)이 그 줄의 유닛 바로 앞 순서로 그려 물과 병사의 앞뒤가 맞는다. 바위 조각은 줄 번호를 `UNDER`만큼 낮춰 모든 유닛 아래에 깔린다. 범람이 닿지 않은 강은 굽지 않고 게임의 물을 그대로 둔다. 자리별 물 깊이(`suigong_depth.png`, 1/4픽셀 단위)는 유닛을 그만큼 잠기게 그리는 데 쓴다(여울 발 잠김 렌더). 여울에서 부서지는 물보라만 `spellsim`의 입자 물이다. `--bake` 없이 돌리면 `reports/floodsim/suigong.gif`·`.png` 미리보기가 나온다(장면별 4배율 구도, 풀밭 단색 배경). 맵 배치나 도달 시각을 바꾸면 도구의 `RIVER`·`DAM`·`FORD`·`GAP`·`HILL`·`STAND`·`GRAV`와 데모의 상수를 함께 고친다. 확인: `go run ./cmd/_uidemo-vm -ui suigong -stage B25 -frames 250 -mp4 reports/uidemo/suigong.mp4`.
- UI 그림은 그림 4px이 UI 1px이고 부드럽게 축소한다(아이콘·삼각 표시, 이웃 그림이 섞이지 않게 둘레 8px 투명 여백). 단, 창 테두리는 그림 1px이 UI 1px이고 최근접으로 9조각 늘려 단색 사각형처럼 또렷하다. HP바 부품은 게임 화소로 맵 위에 그린다.
- `cmd/_uidemo-vm`은 기본 크기(1280×850)에서 UI를 절반 해상도 버퍼에 그린 뒤 2배로 키운다. 1px 선을 비교할 때는 `-size 2560x1700`으로 찍는다.
- 거점 그림은 `../tools/unit3d/sites.py`가 `assets/graphics/map/sites.png`로 굽는다(게임 칸 하나에 한 장, 관문은 성벽 줄 방향별 두 장). 마을·주둔지는 `gen_pixel_kit.py`의 같은 이름 그림(`extra`)이 있으면 그것을 그린다. 마을은 네 판(`village_0..3`)을 칸 좌표 (x+2y) mod 4로 골라 이웃 칸과 겹치지 않게 하고, 판마다 굴뚝 연기 자리가 `scenery.json`의 `village_<n>`에 있다(`gen_scenery.py`가 `gen_pixel_kit.smoke_points`에서 읽음). 주둔지 깃발 천은 아직 sites.png 주둔지에서 오려 낸다(`gen_scenery.py camp_parts`).

## Android APK

Go, Python 3, JDK 17, Android SDK Platform 33·Build-Tools·NDK를 설치한 뒤 실행한다.
Android Studio/Gradle은 필요하지 않다. macOS의 기본 SDK 경로는 `~/Library/Android/sdk`이고 다른 경로는 `--sdk` 또는 `ANDROID_HOME`으로 지정한다.

```sh
cd ver5
make android                 # APK 빌드
make android-arm64           # ARM64 휴대폰 전용으로 작게
make android-install         # 연결된 기기에 설치
make android ANDROID_SDK=/path/to/Android/sdk
```

- 스크립트를 직접 실행하려면 `python3 tools/build_android.py`. macOS에서는 `JAVA_HOME`이 없으면 설치된 JDK 17을 자동 선택한다. 직접 지정은 `JAVA_HOME=$(/usr/libexec/java_home -v 17) make android`.
- 빌드 스크립트는 Go 바인딩 생성부터 APK 서명까지 같은 JDK를 쓴다. JDK 25로 만든 클래스는 Build-Tools 34의 D8에서 내부 오류가 날 수 있다.
- Make 빌드 결과는 `bin/android/srpg-ver5-release.apk`(Python 직접 기본 실행은 `srpg-ver5-debug.apk`). ARM64 휴대폰과 x86_64 에뮬레이터를 지원한다. 최소 Android 6.0(API 23), OpenGL ES 3.0. 화면 방향은 설정 `화면 방향`(가로 기본·세로·자동)을 따른다.
- 테스트 서명 APK이며 Play Store 배포용 서명·AAB는 없다. 서명 키는 `bin/android/debug.keystore`에 있으므로 같은 기기에 업데이트하려면 이 파일을 유지한다.
- 조작: 한 손가락은 버튼·유닛 클릭과 전장 드래그 이동, 두 손가락은 지도 이동·핀치 확대/축소. 에디터에서는 한 손가락 드래그로 칠하고 두 손가락으로 이동한다. 뒤로 가기는 Escape와 같다.
- 앱 아이콘은 `android/res/mipmap-*/ic_launcher.png`(48~192px)다. 데스크톱 창 아이콘은 `assets/graphics/ui/app_icon.png`(256px)이고 Windows·Linux에서만 보인다(macOS 창에는 아이콘이 없다). 두 곳 모두 같은 그림을 줄인 것이다.
- 세이브는 앱 내부 저장소에 유지된다. 에셋이 변경된 APK 업데이트는 배포 에셋을 다시 풀기 때문에 앱에서 편집한 맵이 덮어써질 수 있다.

## Android 설계

기존 데스크톱 GUI와 규칙 엔진을 재사용한다. `mobile` 패키지는 Android의
앱 전용 경로로 콘텐츠·폰트·세이브를 초기화하고 Ebitengine `mobile.SetGame`에
GUI를 전달한다. Android Activity는 APK에 포함된 런타임 에셋을 앱 내부에
풀고, EbitenView의 시작·중단·재개와 뒤로 가기를 담당한다. 세이브는 에셋과
별도의 디렉터리에 저장한다. 에셋 묶음이 변경된 업데이트에서는 배포 에셋을
교체하므로 앱 내부 맵 편집은 다음 업데이트에서 덮어쓸 수 있다.

입력은 기존 GUI 버튼·카메라·에디터가 공유하는 포인터 함수를 통해 연결한다.
한 손가락은 클릭/드래그, 두 손가락은 이동/핀치 확대이며 Android 뒤로 가기는
Escape와 같다. 데스크톱 마우스와 키보드 입력은 기존 동작을 유지한다.

`tools/build_android.py`는 프로젝트에 고정된 Ebitengine 버전으로 AAR을
만들고, Android SDK의 aapt2·javac·d8·zipalign·apksigner로 테스트 APK를
패키징한다. Gradle/Android Studio 프로젝트 없이 실행할 수 있다.
기본 ABI는 arm64-v8a와 x86_64, 최소 Android 버전은 API 23이다.
앱은 첫 실행에 가로(`sensorLandscape`)로 시작하며, 인터넷/외부 저장소 권한을 요구하지 않는다.

방향과 컷아웃: Go가 `PlatformBridge.SetOrientation(mode)`(`""`·`portrait`·`auto`)로 요청하면 `MainActivity`가
`SENSOR_LANDSCAPE`·`SENSOR_PORTRAIT`·`FULL_USER`로 `setRequestedOrientation`하고 `SharedPreferences`에 적는다.
`onCreate`가 `setContentView` 전에 마지막 값을 먼저 적용해 로딩 화면이 엉뚱한 방향으로 뜨지 않게 한다.
`AndroidManifest.xml`의 `configChanges`에 `orientation|screenSize|screenLayout|smallestScreenSize|keyboardHidden`가 있어 회전해도 Activity를 다시 만들지 않는다(`Mobile.Start`는 한 번만 시작).
API 28 이상은 `layoutInDisplayCutoutMode=SHORT_EDGES`로 펀치홀까지 그리고, 인셋 리스너가 컷아웃과 아래 제스처 영역 중 큰 값을 `Mobile.setSafeArea(l,t,r,b)`(기기 px)로 보낸다(API 23~27은 0).
화면 배치는 `docs/presentation-ui.md`의 `세로 화면`.
빌드 산출물과 테스트 서명 키는 `bin/android/`에 두고 Git에서 제외한다.

검증: 터치 상태 전환 단위 테스트, 관련 Go 패키지 테스트, APK 서명 검사,
에뮬레이터에서 시작 메뉴·새 게임·일기토 실행 및 터치/뒤로 가기 확인.
실제 휴대폰의 성능과 모든 캠페인 진행은 별도 검수가 필요하다.

## 검증 결과 (2026-10-13)

- `go test ./internal/gui ./internal/content ./internal/storage ./internal/session ./mobile`
  및 `go vet ./internal/gui ./mobile` 통과. 데스크톱 GUI 빌드도 통과.
- `python3 tools/build_android.py`로 약 20.2 MiB 테스트 APK 생성.
  APK v1/v2/v3 서명 검사 통과, ARM64/x86_64 ELF LOAD 정렬 16KB 확인.
- Android 16(API 36) ARM64 에뮬레이터에 설치·실행. 한글·초상·스프라이트,
  터치로 새 게임/일기토 감상, Android 뒤로 가기 확인.
- 터치로 슬롯 1 저장 후 같은 서명 APK 재설치. 세이브 유지와 불러오기 확인.
- 화면 증거는 로컬 `reports/android/`에 보관한다(Git 제외).
- 핀치 상태 전환은 단위 테스트로 검증했다. 실제 기기 멀티터치와 전체 캠페인,
  x86_64 실행은 아직 검수하지 않았다.
