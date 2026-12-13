---
name: class-sprite-3d
description: 병종·장수·예복·비무장 무관 등 유닛 도트 스프라이트를 3D 모델링(tools/unit3d) → 모션 렌더 → 4x 슈퍼샘플 축소 → 아스키 아트 그리드(NN|...) 변환 → 6x 확대 도트 검수 → 아스키 수동 도트 수정(Pass 2~N) → 비교 재검수 → units/*.yaml 및 .spr 빌드 파이프라인으로 제작한다. "3d로 그려줘", "3D 변환으로 병종 도트", "대례복/갑옷/병사 스프라이트 만들어줘", "아스키로 도트 찍고 검수" 요청 시 사용.
---

# 3D 모델링 → 축소 → 아스키 아트 → 수동 도트 검수·반복 스프라이트 제작 스킬

> **핵심 원칙**: 3D 모델링은 자세·원근·입체감·모션의 기반을 만들고, **최종 완성도는 아스키 아트(`.txt`) 수동 도트 리터칭과 6x 확대 눈 검수(Pass 1 → Pass 2 → Pass N 반복)**로 끌어올린다. 축소 직후의 3D 결과물을 그대로 완성본으로 삼지 않는다.

작업 전 필수 숙지 문서:
1. `tools/spritetool/assets/SPRITE_ART_GUIDE.md` — 공통 스프라이트 기준 (접지점 고정, 크기 일관성, 알파 0/255)
2. `tools/spritetool/assets/UNIT_ART_GUIDE.md` — 화풍 기준 (2.5등신, 11.5px/단위, 4단 셀셰이딩, 1px 외곽선, 2D 얼굴 `0` 2px 눈 규칙)
3. `ver5/docs/presentation-sprite.md` — `.spr` 포맷, 태그 그룹(`iron`, `skin`, `hair`, `faction`, `themeA/B/C`), 비전투 2방향(`NW`/`SW`) 자동 반전(`expand_noncombat`)

---

## 표준 6단계 제작 파이프라인

### 1단계: 3D 모델링 & 모션 설계 (`tools/unit3d/`)
- `tools/unit3d/units.py`의 인체 골격(`U.soldier(p, kit, weapon=...)`) 위에 의상·갑옷·망토·긴 대례복 자락(예미)·소매·장식을 3D 메쉬(`m.ell`, `m.box`, `m.rod`, `m.poly`)로 조형한다.
- **재질별 4단 램프**: `render.py`의 `R.RAMPS`에 재질별 4단(그림자·기본·밝은 면·반사광) 팔레트 키를 분리 등록해, 이후 아스키 아트 태그 변환 시 재질이 1:1로 깨끗이 나뉘게 한다.
  - 진영색이 따라가야 하는 부위는 진영 키(`W X Y Z`), 품계별/전포별로 색만 바꿔 재사용할 부위는 전용 램프(`themeA` 또는 `themeB` 대응 키)를 사용한다.
- **모션 정의**:
  - 비전투(`*_noncombat`): `NW`, `SW` 2방향 × `idle`(1), `walk`(2프레임 — 보폭과 옷자락/소매 좌우 흔들림 반영), `action`(1), 필요 시 `bow`(읍)·`sit`·`prostrate`. (`spritebuild/build.py`가 `NE`/`SE` 반전과 4프레임 `walk`를 자동 확장.)
  - 전투(`*`): 8방향 × `idle`/`walk`/`attack`/`hit`/`exhausted`/`block` (`grid3d.py` / `grid3d_mounted.py` 병행).
- **고해상도 3D 프리뷰 검수 (`01_3d_model_hires.png`)**: 먼저 3~4배 해상도(`scale ≈ 42`, `ss=2`)로 3D 모델 자체를 렌더링해 `Read`로 비율·실루엣·옷자락 흐름·자세를 확인한다.

### 2단계: 4x 슈퍼샘플 축소 & 2D 얼굴 합성 → 아스키 아트 변환 (Pass 1)
- `R.render(faces, direction, scale=11.5, cell, pivot, ss=4)`로 목표 도트 셀 크기로 직접 4배 슈퍼샘플 축소한다. (긴 대례복 자락·장병기가 잘리지 않도록 셀 크기를 넉넉히 확보한다 — 기본 비전투 `56×46`, 긴 트레인 포함 시 `64×52` 등.)
- 얼굴은 3D로 그리지 않고 `tools/unit3d/heads.py` 규칙의 2D 손도트 머리(`Hd.overlay`)를 투영된 머리 중심(`R.project`)에 찍는다. (세로 2px 눈 `0`, 관모/투구 위 장식은 `crest` 행 추가.)
- 모든 프레임의 픽셀 키를 **1글자 = 1픽셀 아스키 아트 파일(`NN|<row>`, 헤더에 `;` 범례·컬럼 눈금자 포함)**로 저장한다 (`ascii_pass1/<dir>-<anim>-<f>.txt` 또는 `ver5/tools/doteditor/heroes/<id>/grid/<anim>/<dir>-<n>.txt`).

### 3단계: Pass 1 확대 도트 렌더링 & 결함 목록 작성
- 아스키 그리드를 RGBA 이미지로 렌더링하고 **6x~8x 최근접 이웃(`Image.NEAREST`) 확대 시트 + 기준점(pivot) 십자선**(`02_dot_pass1_6x.png`)으로 출력한다.
- 반드시 `Read` 도구로 이미지를 직접 보고 1픽셀 단위 결함을 목록화한다. 자주 나오는 3D→축소 결함:
  - 겹친 3D 타원체/상자 경계의 **가로 계단식 줄무늬 얼룩** (망토·치마·긴 자락)
  - 1px 간격으로 과밀하게 뭉개진 장식 (면류관 옥구슬, 투구 술, 갑옷 장식)
  - 턱·목·어깨 경계에 튀어나온 **1~2px 고립 잡픽셀** (특히 `walk` bob 프레임)
  - 트레인·소매·무기 가장자리의 **끊긴 외곽선(`0`)이나 내부 검은 구멍**
  - 프레임 간 고정 부위(머리·어깨·접지점)의 미세한 깜빡임

### 4단계: 아스키 아트 직접 수동 도트 수정 (Pass 2 ~ N 반복)
- 결함이 있는 프레임의 **아스키 아트(`.txt`) 행을 직접 편집해 도트를 찍는다**:
  - 가로 줄무늬 → 천이 흘러내리는 **사선/세로 비단 주름 음영 + 중앙 자수 줄 + 매끈한 테두리**로 정리
  - 과밀 장식 → 여백을 둔 선명한 도트 패턴으로 재배치 (예: 옥구슬 4가닥)
  - 턱·어깨 잡픽셀 제거 및 `0` 외곽선 연속성 복구
  - `walk[0]`/`walk[1]`에서 옷자락·소매·보폭의 자연스러운 교차 움직임 유지
- 수정 후 다시 **6x 확대 시트(`03_dot_pass2_6x.png`)와 Pass 1 vs 수정본 나란히 비교 이미지(`04_compare_pass1_vs_pass2.png`)**를 렌더링해 `Read`로 재검수한다.
- **1픽셀이라도 어색한 점이 남으면 아스키 수정 → 재렌더 → 눈 검수 사이클을 반복(Pass 3...)**한다.

### 5단계: `units/<id>.yaml` 정식 변환 & 색 변형 파생
- 검수가 끝난 아스키 그리드를 `ver5/tools/doteditor/units/<id>.yaml` (`mhdemo-unit-pixels` v3)로 임포트한다 (`grid.py new` / `grid.py colors` / `grid.py import` 또는 동일 포맷의 YAML 라이터).
- 품계·전포 색깔만 다른 파생 시트(예: 은갑옷 통일 무관의 주홍/자주/청/녹 전포, 문관 조복)는 `ver5/tools/doteditor/tools/robe_colors.py` 방식으로 베이스 YAML의 전포 태그(`themeA`/`themeB`) 색상만 바꿔 파생 YAML을 생성한다.

### 6단계: `.spr` 빌드 & 실제 게임 맵/씬 검증
- `python3 ver5/tools/spritebuild/build.py ver5/tools/doteditor/units/<id>.yaml` → `ver5/assets/sprites/<id>.spr` 생성.
- `go test ./internal/sprite/...`로 `.spr` 로딩·렌더링·그림자 생성 검증.
- 실제 게임 맵/씬(`cmd/_uidemo-vm -ui scenenode`)에 배치해 **실제 배경·조명·2x 줌 환경에서 자연스럽게 녹아드는지** 최종 확인한다.

---

## 기존 도구 레퍼런스
- `tools/unit3d/`: `units.py`(인체/키트), `civilian.py`(비전투 보행), `scene_people.py`(예복·자세 `sit`/`bow`/`prostrate`), `heads.py`(2D 얼굴), `render.py`(4x 셀셰이딩 렌더러)
- `ver5/tools/doteditor/tools/`: `civ3d.py`(비전투 일괄 변환), `grid3d.py` / `grid3d_mounted.py`(8방향 전투 병종 변환), `grid.py`(아스키 export/import/poses/cell), `render.py`(확대 시트/리컬러 검수), `robe_colors.py`(품계/전포 색 파생), `denoise.py`(미세 잡점 정리)
- `ver5/tools/spritebuild/build.py`: `units/*.yaml` → `assets/sprites/*.spr` 베이크
- 모범 사례: `result/20261213/hanzhong-king-longtake-plan/liubei_king/` (유비 대례복 3D→Pass 1 아스키→Pass 2~3 수동 도트 수정)
