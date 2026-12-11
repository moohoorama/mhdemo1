# 세로 화면(portrait) 지원

범위: Android에서 화면 방향 설정(가로·세로·자동), 펀치홀까지 채워 그리기, 세로일 때 장면 대사·탐험·전투·창의 배치.
기준: 현재 동작은 `internal/gui/skin.go`(`fit`, `setUnits`), `hud_corner.go`, `hud_panel.go`, `command.go`, `dialogue_box.go`,
`ui_kit.go`, `mobile/mobile.go`, `android/`를 따른다. 이 문서는 앞으로 할 일이고, 끝난 결정은 [history.md](../history.md)로 옮긴다.

시안(1080×2400, 실제 캡처 위에 그린 것. 지도 확대 배율은 설명용이다):

| 장면 대사 | 탐험 | 전투 |
|---|---|---|
| ![](img/portrait-dialogue.png) | ![](img/portrait-explore.png) | ![](img/portrait-battle.png) |

## 1. 목표

- 휴대폰에서만 설정에 `화면 방향: 가로 / 세로 / 자동`을 둔다. 데스크톱에는 이 줄이 없다.
- 세로에서도 가로와 같은 게임을 한다. 화면을 따로 만들지 않고, 같은 화면이 `uiW < uiH`일 때 배치만 바꾼다.
- 맵·장면·패널 바탕은 펀치홀(디스플레이 컷아웃)까지 화면 끝까지 그린다. 글자와 버튼만 컷아웃을 피한다.
- 가로 화면은 지금과 한 픽셀도 달라지지 않는다(기존 `_uidemo-vm` 캡처로 회귀 확인).

## 2. 방향 인식: Ebiten은 크기만 준다

Ebiten(v2.10)에는 방향 API나 회전 이벤트가 없다. 회전하면 다음 프레임의 `Layout(w, h)`에 가로세로가 바뀐 크기가 들어온다.
`Game.LayoutF`가 매 프레임 `g.fit(w*d, h*d)`를 부르므로 **방향 판정은 `fit` 한 곳에서 `h > w`로 한다.**

데스크톱에서도 창을 세로로 길게 만들면 같은 길로 세로 배치가 된다. 개발과 캡처는 폰 없이 `-size 1080x2400`으로 한다.

## 3. 배율: base를 방향과 무관하게

지금 `fit`은 `base = min(w/1280, h/850)`이다. 세로 1080×2400이면 `base = 0.84`, Android 기본 UI 130%에서 `uiPx ≈ 1.1`이라
UI 15px 글자가 기기 16px(약 6dp)로 읽을 수 없다.

바꿀 식:

```go
long, short := max(w, h), min(w, h)
base := min(long/Width, short/Height) // 가로면 지금과 같은 값
portrait = h > w
```

- 가로에서는 지금 식과 같은 값이라 회귀가 없다.
- 같은 폰에서 가로·세로의 `base`가 같아진다. 2400×1080 폰은 둘 다 `1.27`이다. 타일·유닛 크기가 회전해도 그대로다.
- 세로 1080×2400, UI 130%: `uiPx = 1.65`, UI 캔버스 `uiW×uiH ≈ 654×1454`. 시안의 글자 크기가 이 값 기준이다.
- `fixedLayout()`(맵 에디터·갤러리)은 지금처럼 1280×850 고정이다. 휴대폰에서 쓰지 않는다.

`skin.go`에 전역 둘을 더한다. `uiW`, `uiH`와 같은 자리다.

```go
var portrait bool          // uiH > uiW로 배치한다
var safe image.Rectangle   // UI px, 글자·버튼을 둘 영역 (컷아웃·제스처 영역 제외). 데스크톱은 (0,0,uiW,uiH)
```

`renderFrame`처럼 `uiW`/`uiH`를 잠시 바꾸는 곳(`scene_edit_ui.go`도)은 `portrait`/`safe`도 같이 저장·복원한다.

### 회전하는 순간

`fit`에서 `portrait`가 바뀐 프레임에 `g.reoriented()`를 부른다.
- 드래그 중 상태(`g.dragging`, 카메라 팬, 하단 시트·로그 드래그)를 끝낸다. 손가락 위치가 회전 전 좌표라서 이어가면 엉뚱하게 움직인다.
- 크기로 다시 만드는 캔버스(`fixedCanvas`, `g.frames`)는 이미 크기를 비교해서 다시 만들므로 따로 할 일이 없다.
- 열린 창·명령 단계는 그대로 둔다. 다음 프레임에 새 배치로 그려진다.

## 4. 설정: 화면 방향

`storage.Settings`에 한 필드를 더한다.

```go
Orientation string `json:"orientation,omitempty"` // 휴대폰 화면 방향: "" 가로, "portrait" 세로, "auto" 회전 따라
```

- 검증(`storage.go`의 `Validate` 줄)에 `"", "portrait", "auto"`만 허용을 더한다.
- 설정 창(`windows.go` `case "settings"`)의 `UI 크기` 줄 위에 `touchUI`일 때만 `화면 방향 [가로] [세로] [자동]` 줄을 넣는다.
  창 높이(`windows.go:187`의 `668+64`)도 `touchUI`면 64 늘린다.
- 기본값 `""`은 지금처럼 가로 고정이다. 세로 배치가 모든 화면에 들어가면(아래 7절 4단계) 기본값을 `auto`로 바꿀지 정한다.

### Go → Android로 방향 요청

`mobile.PlatformBridge`에 메서드 하나를 더하고, 기존 `AndroidOpenURL`처럼 `gui`의 함수 변수(`android_bridge.go`)로 연결한다.

```go
// mobile/mobile.go
type PlatformBridge interface {
	OpenTextInput(reqID int, title, initial string, masked bool)
	OpenURL(url string)
	SetOrientation(mode string) // "", "portrait", "auto"
}
// SetBridge: gui.AndroidSetOrientation = b.SetOrientation
```

`gui`는 `Update`에서 `g.S.Settings.Orientation`이 마지막으로 보낸 값과 다르면 `AndroidSetOrientation`을 부른다.
시작, 불러오기, 설정 변경이 모두 이 한 곳으로 들어간다.

Java(`MainActivity`)는 값을 `setRequestedOrientation`으로 바꾸고 `SharedPreferences`에도 적는다.

| 설정 | `ActivityInfo` | 뜻 |
|---|---|---|
| `""` 가로 | `SCREEN_ORIENTATION_SENSOR_LANDSCAPE` | 지금과 같다. 가로 두 방향만 |
| `"portrait"` 세로 | `SCREEN_ORIENTATION_SENSOR_PORTRAIT` | 세로 두 방향만 |
| `"auto"` 자동 | `SCREEN_ORIENTATION_FULL_USER` | 네 방향, 사용자의 자동 회전 잠금을 따른다 |

- `onCreate`에서 `setContentView` 전에 `SharedPreferences`의 마지막 값으로 먼저 방향을 정한다. 그러지 않으면 세로를 고른 사람도
  로딩 화면이 가로로 떴다가 게임이 설정을 읽은 뒤 한 번 돈다.
- `AndroidManifest.xml`의 `android:screenOrientation="sensorLandscape"`는 첫 실행 기본값으로 둔다.
  `android:configChanges`에 `screenLayout|smallestScreenSize`를 더한다. 지금 `orientation|screenSize`가 있어 회전해도
  Activity가 다시 만들어지지 않는다. `Mobile.Start`가 `startOnce`라 이 조건이 꼭 필요하다. 폴더블과 화면 분할도 같은 이유다.

## 5. 펀치홀까지 그리기와 안전 영역

지금 `immersive()`는 `SYSTEM_UI_FLAG_FULLSCREEN | LAYOUT_FULLSCREEN | HIDE_NAVIGATION …`만 켠다.
컷아웃 모드를 따로 정하지 않아(`LAYOUT_IN_DISPLAY_CUTOUT_MODE_DEFAULT`) 전체화면일 때 컷아웃 쪽 띠는 검게 비고 게임이 그 안쪽에만 그려진다.

### Android

```java
// onCreate, API 28+
if (Build.VERSION.SDK_INT >= 28) {
    WindowManager.LayoutParams lp = getWindow().getAttributes();
    lp.layoutInDisplayCutoutMode = WindowManager.LayoutParams.LAYOUT_IN_DISPLAY_CUTOUT_MODE_SHORT_EDGES;
    getWindow().setAttributes(lp);
}
// gameView를 만든 뒤
gameView.setOnApplyWindowInsetsListener((v, insets) -> {
    DisplayCutout c = insets.getDisplayCutout();               // API 28+
    Insets g = insets.getMandatorySystemGestureInsets();       // API 29+: 아래 가장자리 홈 제스처
    Mobile.setSafeArea(left, top, right, bottom);              // 기기 px, 컷아웃과 제스처 중 큰 값
    return insets;
});
```

- `SHORT_EDGES`는 짧은 변의 컷아웃(펀치홀·노치)까지 창을 넓힌다. 세로면 위, 가로면 왼쪽이나 오른쪽이다.
- 회전하면 인셋이 바뀌므로 리스너가 다시 불린다. 따로 회전 처리를 하지 않는다.
- minSdk 23 기기(컷아웃 API 없음)는 0을 보낸다.

### Go

```go
// mobile/mobile.go: Java UI 스레드에서 부른다
func SetSafeArea(l, t, r, b int) { gui.SetSafeArea(l, t, r, b) }
```

`gui.SetSafeArea`는 값을 잠금(또는 `atomic`)으로 저장만 한다. 게임 스레드의 `fit`이 기기 px를 `uiPx`로 나눠 `safe`를 만든다.
`LayoutF`가 받은 `w*d`는 `EbitenView`의 실제 px라서 Java 인셋과 단위가 같다.

### 그리는 규칙

- **화면 끝까지:** 전투 맵, 장면, 탐험 맵, 위쪽 띠·하단 시트·명령 바의 바탕.
- **`safe` 안:** 글자, 버튼, 접기 단추, 말풍선, 피해 숫자처럼 읽거나 누르는 것. 위쪽 띠는 바탕이 y=0부터 그려지고 내용은 `safe.Min.Y` 아래에서 시작한다.
- `hudTop()`(지금 `10`)과 `uiBounds(m)`(위 `48`)는 `safe`를 더한 값을 돌려준다. 패널 좌우 `12`도 `safe.Min.X+12`, `safe.Max.X-12`가 된다.
  가로 화면의 펀치홀도 같은 규칙으로 처리된다(지금은 검은 띠).
- 데스크톱 확인용으로 `_uidemo-vm`에 `-safe 0,84,0,0`을 둔다. 해당 영역에 컷아웃 모양 검은 원을 그려 겹침을 눈으로 본다.

## 6. 화면별 세로 배치

공통: 세로는 **위쪽 띠 / 가운데 맵·장면 / 아래쪽(대화창·시트·명령 바)** 세 층이다.
가운데에서 실제로 보이는 맵 영역을 `g.mapView()`(UI px 사각형)로 둔다. 카메라가 대상을 가운데 둘 때(`focus`, 장면 카메라) 창 전체가 아니라 이 영역의 가운데를 쓴다.
위·아래 층은 지금처럼 `g.block(r)`으로 등록해서 맵 클릭이 새지 않게 한다(`overHUD`).

### 6.1 장면 대사 (`dialogue_box.go`, `scene.go`)

- `dialogueBoxFor(width, height)`에 세로 분기를 둔다. 상자는 좌우 `30`을 뺀 전체 폭, 높이는 `height*.3` 안팎, 글자는 `boxFont`(26) 그대로다.
  초상화(`portrait`)는 상자 옆이 아니라 **상자 왼쪽 위에 걸쳐** 놓고(크기 `~150`), 이름표는 그 오른쪽에 둔다. 그래서 `left`가 `30+boxPad`로 줄어 한 줄에 글자가 더 들어간다.
- 상자 그리기(`drawBoxBody`의 여의 무늬·진영색·검은 테두리·펼쳐지는 끝)는 바꾸지 않는다.
- 상자 위에 직전 대사 두 줄을 흐리게 보인다(시안). 새 기능이므로 `기록` 탭의 데이터를 쓰고, 넣을지는 열린 질문(8절)이다.
- 장면 카메라는 이미 `dialogueBox().top`을 기준으로 상자 위 영역에 인물을 맞춘다(`scene.go` 599·632행). 세로에서도 그대로 동작한다.
  - 문제는 구도다. 연출 데이터는 1280×850 기준이고, 세로에서 상자 위로 보이는 폭은 월드 px로 약 850이다(가로의 66%).
  - 기본은 확대를 바꾸지 않고 `focus`(이름 있는 인물을 화면에 둔다)와 정지 구역(`CamZone`)에 맡긴다.
  - `_uidemo-vm`로 장면별 세로 캡처를 떠서 잘리는 장면만 따로 손본다.
- 위쪽 띠는 `storyPanels`의 왼쪽 패널(장소, 장, 배속, 자동 넘김, 장면 넘기기)을 전체 폭으로 쓴다. 오른쪽 패널(관리·메뉴)은 장면 중에는 숨긴다(지금도 장면에서는 `party`가 nil이다).

### 6.2 탐험 (`hud_corner.go` `storyPanels`, `explore.go`)

- **위쪽 띠:** `leftPanel`을 `w = safe 폭 - 24`로 부른다. `leftPanel`은 이미 폭에 맞춰 슬롯을 여러 줄로 접는다(`cols`, `rows`). 머리줄에 장소·장·돈, 아래에 배속·확대·자동 넘김.
  `rightPanel`의 요약(`partySummary`, 예: 장수 28 · 소지품 14)은 머리줄 오른쪽이나 둘째 줄로 옮긴다.
- **아래쪽 바:** `rightPanel`의 단추 `관리`·`메뉴`를 화면 맨 아래 큰 단추 줄(`touchH` 이상)로 옮긴다.
  시안의 `부대`·`소지품` 단추는 자리 표시였고, 지금 코드에는 없다(관리 창 안에 있다).
- **말풍선:** `bubble`은 탐험 중 바닥을 `uiH`로 잡는다. 세로에서는 아래쪽 바 위로 바꾼다. 폭이 좁으니 말풍선 최대 폭을 `uiW*.7`로 제한하고 줄을 접는다.
- **대상 카드(시안의 `말 걸기`):** 탭한 인물 정보와 `말 걸기` 단추를 아래쪽 바 위에 띄우는 새 조작이다. 지금의 탭 동작을 바꾸는 일이라 열린 질문으로 둔다(8절).

### 6.3 전투 (`hud_corner.go`, `hud_panel.go`, `command.go`, `hud.go`)

| 지금(가로) | 세로 |
|---|---|
| 왼쪽 위 `battleLeftPanel`(전투명, 기상, 배속·확대·전투 목표·진영 종료) | 위쪽 띠 전체 폭. 머리줄 오른쪽에 `hudHead`의 차례·턴 |
| 오른쪽 위 `battleHUDPanel` 머리와 `cornerButtons`(관리·메뉴) | 관리·메뉴는 위쪽 띠의 슬롯으로 합친다 |
| 오른쪽 `battleHUDPanel` 몸통(탭 미니맵·장수·일람·기록, 폭 `infoW=320`) | **하단 시트**: 전체 폭, 화면 아래에 붙는다. 탭 장수·일람·기록 |
| 미니맵 탭 | 맵 위 오른쪽 위에 겹치는 작은 미니맵. 누르면 크게 |
| 유닛 옆 명령 메뉴(`drawMenuAt`) | 화면 맨 아래 **명령 바**: 취소 · 공격 · 병법 › · 도구 › · 대기. 하위 목록은 바 위로 펼친다 |
| 대상 옆 예측 창(`forecast` → `besideTarget`) | 명령 바 바로 위에 전체 폭 카드. 내 부대와 대상을 위아래로 비교 |

- **하단 시트:** 지금 몸통 높이 계산(`hudBodyHeight(tab, o, room)`)과 접기(`infoFolded`)를 그대로 쓴다. `room`만 `uiH*.45`로 둔다.
  접으면 탭 줄만 남고, 손잡이를 끌면 펼친다. 로그 탭의 드래그(`hudGripH`, `logDragOffset`)가 이미 같은 일을 하므로 그 코드를 시트 전체 높이로 넓힌다.
- **명령 바:** 명령 단계(`g.ord.stage == "menu" | "sub"`)일 때 하단 시트를 덮고 나타난다. 바의 항목은 `menuItems()`/`subItems()`를 그대로 쓰고, 그리는 함수만 `drawMenuBar`로 나눈다.
  손가락이 유닛을 가리지 않고, 엄지가 닿는다.
- **카메라:** 선택·이동 때 `focus`가 `mapView()`의 가운데로 맞춘다. 시트를 펼치면 `mapView`가 줄어든다. 대상이 시트 밑에 숨으면 카메라를 올린다.
- 접기 상태 저장(`HudFolded [3]bool`)은 가로·세로가 같은 값을 쓴다. 세로에서 [0]=위쪽 띠, [2]=하단 시트로 읽는다.

### 6.4 창 (`ui_kit.go`, `windows.go`)

- **시트 창**(`sheetWindows`: party·unit·deputy·equipment): 지금 `sheetSize()`는 `min(uiW-16, 960) × min(uiH-16, 720)`이고 왼쪽 목록과 오른쪽 상세의 두 칸 구성이다.
  세로(폭 ~638)에서는 두 칸을 나눌 수 없다. `uiW < 760`이면 **목록 → 상세** 두 단계로 바꾼다. 상세에서 `‹ 목록`으로 돌아온다.
  높이 제한(720)은 세로에서 `uiH-16`까지 푼다. 아래 단추 줄(`closeRow`/`endRow`)은 전체 폭으로 깐다.
- **보통 창**(설정, 저장·불러오기, 장면 이동 등): 폭이 `uiW-32`를 넘으면 줄이고, 높이는 늘린다.
  설정 창의 `choiceRow`는 선택지가 많으면 두 줄로 접는다(UI 크기 6개, 난이도).
- **1280×850 설계 화면**(`inDesign`/`inFrame`/`popup`: `acquire.go`, `equipment_window.go`, `insu.go`, `duel_decor.go`, `window_anim.go`, `windows.go`, `game.go`):
  세로에서 `renderFrame`이 약 51%로 줄여 그린다. 글자를 읽을 수 없으므로 하나씩 세로 배치를 만든다(7절 4단계).

## 7. 순서

| 단계 | 할 일 | 끝났다는 기준 |
|---|---|---|
| 0 기반 | `fit`의 방향 무관 `base`, `portrait`/`safe` 전역, `reoriented`, `Settings.Orientation`과 검증, `PlatformBridge.SetOrientation`, 컷아웃 `SHORT_EDGES`와 `SetSafeArea`, `_uidemo-vm -safe` | 가로 기존 캡처가 같다. 폰에서 설정을 바꾸면 돈다. 가로 펀치홀 쪽 검은 띠가 사라지고 버튼이 컷아웃을 피한다 |
| 1 장면·탐험 | 6.1, 6.2. 설정에 `세로`·`자동` 노출 | 1장부터 탐험·장면을 세로로 진행할 수 있다. 세로 캡처에서 잘리는 장면 목록이 나온다 |
| 2 전투 | 6.3 | 세로로 전투 한 판을 끝낸다(명령·예측·병법·도구·진영 종료) |
| 3 시트 창 | 6.4 시트 창의 목록→상세 | 관리·부대·부관·장비를 세로로 쓴다 |
| 4 고정 설계 화면 | 6.4 1280×850 화면들의 세로판 | 출전 준비, 결과, 획득, 일기토 등 남은 화면 |

1단계에서 `세로`를 고른 사람은 2~4단계 화면에서 작게 줄어든 화면을 본다. 그 사이 정책은 8절에서 정한다.

## 8. 열린 질문

1. 다 끝나면 기본값을 `가로`로 둘지 `자동`으로 바꿀지.
2. 세로 배치가 없는 화면을 만났을 때(1~3단계 중): 줄여서 보여 준다 / 그 화면 동안만 가로를 요청한다 / 설정의 `세로`·`자동`을 4단계까지 `(시험)`으로 표시한다.
3. 장면 대사 위에 직전 대사 두 줄을 보일지.
4. 탐험의 대상 카드와 `말 걸기` 단추를 넣을지, 지금의 탭 동작을 그대로 둘지.
5. 장면 구도가 세로에서 잘릴 때 장면 데이터에 세로 전용 카메라 값을 둘지, 세로에서만 확대를 조금 낮출지.
