# ver5-weather (날씨 도트 아틀라스)

전투 화면의 4종 날씨(`rain`, `wind`, `fog`, `snow`) 오버레이에 사용하는 도트 스프라이트 시트.
`build.py`로 `ver5/assets/graphics/effects/weather.png`와 `weather.json`을 생성한다.

## 공통 규격
- 배경: 완전 투명(alpha 0)
- 확대 렌더링: `FilterPixelated` (최근접 이웃) 기준의 완성 도트
- 좌표계: `Shots` (`ver5/internal/gui/shots.go`) 포맷 준수

## 스프라이트 목록
- **비 (`rain`)**
  - `rain_drop_s`: 6×14, 앵커 (2, 13), 2프레임 — 원경 가는 빗줄기
  - `rain_drop_m`: 8×20, 앵커 (2, 19), 2프레임 — 표준 도트 빗줄기
  - `rain_drop_l`: 10×26, 앵커 (2, 25), 2프레임 — 근경 굵은 빗줄기
  - `rain_splash`: 16×8, 앵커 (8, 4), 4프레임 — 아이소메트릭 2:1 물방울 파문
  - `rain_splash_big`: 20×10, 앵커 (10, 5), 4프레임 — 큰 물방울 파문
- **강풍 (`wind`)**
  - `wind_streak_s`: 28×18, 앵커 (14, 9), 3프레임 — 2:1 대각선 도트 바람 띠 (4방위 미러링)
  - `wind_streak_l`: 44×26, 앵커 (22, 13), 3프레임 — 2:1 대각선 겹침 도트 돌풍 띠 (4방위 미러링)
  - `wind_leaf_green`: 8×8, 앵커 (4, 4), 6프레임 — 푸른 나뭇잎 회전
  - `wind_leaf_autumn`: 8×8, 앵커 (4, 4), 6프레임 — 낙엽 회전
  - `wind_straw`: 8×8, 앵커 (4, 4), 6프레임 — 마른 풀/지푸라기 회전
  - `wind_dust`: 4×4, 앵커 (2, 2), 3프레임 — 모래/먼지 알갱이
- **안개 (`fog`)**
  - `fog_wisp`: 32×16, 앵커 (16, 8), 2프레임 — 디더링 도트 얇은 안개 띠
  - `fog_cloud`: 48×24, 앵커 (24, 12), 3프레임 — 디더링 도트 운무 덩어리
  - `fog_band`: 64×20, 앵커 (32, 10), 2프레임 — 저층 지면 안개 띠
- **눈 (`snow`)**
  - `snow_dot`: 4×4, 앵커 (2, 2), 2프레임 — 원경 작은 눈송이
  - `snow_cross`: 6×6, 앵커 (3, 3), 3프레임 — 중경 십자 도트 눈송이
  - `snow_crystal`: 9×9, 앵커 (4, 4), 3프레임 — 근경 결정 도트 눈송이

## 빌드 방법
```sh
uv run --with pillow python3 tools/spritetool/assets/ver5-weather/build.py
```
