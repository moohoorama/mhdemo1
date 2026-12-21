---
name: ui-capture
description: UI 개선 기획·캡처 및 Before/After 1:1 정수 배율(uiPx=2.0) 비교 PNG 제작 스킬. "UI 개선하자", "화면 캡처해줘", "before after 스샷", "도트 안 깨지게 캡처", "UI 수정" 요청 시 사용. 변경 전 방향 합의를 먼저 거치고, _uidemo-vm의 정수 2x 프리셋(desktop2x, phone-land2x, phone-port2x)으로 도트 왜곡 없는 PNG를 캡처한다.
---

# UI 개선 & 정수 2×2 배율 캡처 워크플로우

## 핵심 원칙
1. **구현 전 방향 합의**: UI 레이아웃·버튼·정보 표시를 바꾸기 전에 현재 화면(Before)을 먼저 캡처·분석하고, 개선안(옵션·배치·색상)을 사용자와 합의한 뒤 코드를 수정한다.
2. **정수 배율(`uiPx = 2.0`) 캡처 필수**:
   - `-size 1280x850 -uiscale 100`은 `uiPx = 1.0`(비레티나 1배)이라 작은 한글이 뭉개진다.
   - `-size 2400x1080 -uiscale 160`은 `uiPx = (1080/850)×1.6 = 2.03294…` 비정수 배율이라 1px 금선·도트가 2~3px로 어긋나 우그러진다.
   - 따라서 스크린샷 검수·Before/After 비교는 반드시 `cmd/_uidemo-vm`의 **정수 `uiPx = 2.0` 프리셋**을 사용한다.

## 정수 2×2 배율 프리셋 (`ver5/cmd/_uidemo-vm`)
| 프리셋 | 해상도 | UI 배율 | 논리 UI 캔버스 | `uiPx` |
|---|---|---|---|---|
| `-preset desktop2x` | `2560×1700` | `100%` | `1280×850` | `2.0` (정확) |
| `-preset phone-land2x` | `2222×1000` | `170%` | `1111×500` | `2.0` (정확) |
| `-preset phone-port2x` | `1000×2222` | `170%` | `500×1111` | `2.0` (정확) |

*(원본 1×1이 꼭 필요할 때는 `desktop1x`, `phone-land1x`, `phone-port1x` 사용)*

## 절차

### 1. Before 캡처 (변경 전)
```sh
cd ver5
caffeinate -d -i go run ./cmd/_uidemo-vm -ui <demo> [flags] -preset desktop2x    -frames <N> -at <F> -out ../result/YYYYMMDD/<task>/before_desktop2x
caffeinate -d -i go run ./cmd/_uidemo-vm -ui <demo> [flags] -preset phone-land2x -frames <N> -at <F> -out ../result/YYYYMMDD/<task>/before_phone_land2x
caffeinate -d -i go run ./cmd/_uidemo-vm -ui <demo> [flags] -preset phone-port2x -frames <N> -at <F> -out ../result/YYYYMMDD/<task>/before_phone_port2x
```
- 이미 코드를 수정한 뒤 Before가 필요하면 `git worktree add --detach`로 임시 워크트리를 만들어 같은 프리셋으로 Before를 찍고 즉시 정리한다.

### 2. 개선 방향 합의
- Before PNG를 직접 육안 확인(`read_file`)한 뒤 문제점과 개선안(배치·색상·정보량)을 사용자에게 제안하고 승인을 받는다.

### 3. 구현 및 테스트
- 승인된 방향으로 구현 후 관련 GUI 겹침·회귀 테스트(`go test ./internal/gui -run ...`, `go vet ./...`)를 통과시킨다.

### 4. After 캡처 및 1:1 무손실 비교 PNG 합성
- Before와 **완전히 동일한 `-preset`과 프레임 번호**로 After를 캡처한다.
- 리사이즈 없이 원본 1:1 픽셀 그대로 `ffmpeg`로 비교 PNG를 만든다:
  - 가로 화면(데스크톱·모바일 가로): **상하 배치 (`vstack`)**
    ```sh
    ffmpeg -y -i before.png -i after.png \
      -filter_complex "[0:v]pad=iw:ih+24:0:0:color=#e2b65d[t];[t][1:v]vstack=inputs=2" \
      compare_2x.png
    ```
  - 세로 화면(모바일 세로): **좌우 배치 (`hstack`)**
    ```sh
    ffmpeg -y -i before.png -i after.png \
      -filter_complex "[0:v]pad=iw+24:ih:0:0:color=#e2b65d[l];[l][1:v]hstack=inputs=2" \
      compare_2x.png
    ```

### 5. 육안 검수 및 납품
- 생성한 비교 PNG를 `read_file`로 직접 확인해 글자 겹침·잘림·도트 깨짐이 없는지 검증한다.
- 결과 폴더(`result/YYYYMMDD/<task>/`)의 비교 PNG와 개별 Before/After PNG를 `file://` 링크로 보고한다.
