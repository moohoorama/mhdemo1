# 이릉대전 적용 예시

이릉은 패주하는 촉군과 추격하는 오군이 불타는 연영을 통과한다. 아래 수치는 이 장면의 기준이다. 다른 전장에서는 병사 크기와 카메라, 이동 거리 및 사건에 맞춰 다시 정한다.

## 설계와 구현 위치

경로는 저장소의 `ver5/` 기준이다.

- `tools/title_reel/yiling_routes.js`에서 우하단 진입, 첫 교전, 두 갈래 패주, 측면 매복과 좌상단 이탈을 연결한다. 204초 동안 7곳 중 4~5곳에 병사가 있다. 도착한 부대가 있어도 다음 이동이 다른 곳에서 겹쳐 시작한다.
- `tools/title_reel/yiling.py`가 지형과 목책, 진영, 병종, 경로를 `assets/graphics/title/yiling/`에 내보낸다. 이 스크립트는 이릉 전용이다. 다른 전장에서는 출력 경로와 지도 입력을 먼저 분리한다.
- `internal/gui/title_yiling_melee.go`의 `companies`는 반복 경계 연결과 출발 시차를 정한다. 주력 6명의 첫 출발부터 마지막까지 평균 1.33초, 상대별 평균 추격 지연은 0.76초다. `fight`가 서로의 행동 시간을 예약한다. 피해자는 정지 방어, 피격, 회피 또는 전사로 반응한다. 다른 상대와 싸우거나 도망가던 병사는 후방에 노출될 수 있다.
- `internal/gui/uidemo_titleyiling_grid_test.go`의 `contactCell`에서 도착할 전열을 나눈다. 6×4픽셀 셀, 6프레임 간격으로 A* 경로를 생성하고 정지 시간도 예약한다. 군막 앞에서는 미리 우회시킨다. 좌표 보간 후에도 발 간격을 확인한다.
- `internal/gui/uidemo_titleyiling_contacts_test.go`가 긴 대기 구간에 접근할 빈자리를 찾는다. 처음과 끝 위치만 검사하면 이동 도중 이웃을 밀 수 있으므로 접근·정지·복귀 내내 검사한다. 활과 이동 공격은 사용하지 않는다.
- `internal/gui/title_yiling.go`가 저장된 경로와 접전 시각을 읽고 장면 엔진으로 그린다. 재생 시 A*를 돌리지 않는다. `title_reel.go`에서 연의 40장 전투 진입 기록을 확인한다.

## 재현과 검사

기존 시안 검토는 아래 검사와 캡처만 실행한다. 입력이나 배치가 바뀌었을 때는 영향받은 단계부터 순서대로 다시 만든다. 아래 생성 명령은 해당 파일을 덮어쓴다.

```sh
cd ver5
python3 tools/title_reel/yiling.py
YILING_BUILD=1 go test -count=1 ./internal/gui -run '^TestBuildYilingTracks$'
YILING_BUILD=1 go test -count=1 ./internal/gui -run '^TestBuildYilingContacts$'
```

```sh
# ver5에서 실행
go test -count=1 -v ./internal/gui -run '^Test(TitleYiling.*|YilingSweptCells)$'
caffeinate -d -i go run ./cmd/_uidemo-vm -ui titleyiling -preset desktop1x -frames 900 -mp4 reports/yiling.mp4 -crf 16
```

메뉴 포함 확인은 `-ui titleyiling`을 `-ui title -node c40r-battle`로 바꾼다. 전체 12,240프레임의 교전 공백은 3초 미만, 투영 보정한 발 간격은 16픽셀 이상, 군막 인근 속도는 초당 130픽셀 이하다. 촉군 유입보다 생존 이탈이 적고 쓰러진 병사는 디더링으로 흙에 묻힌다. 시드에 따라 특정 병사만 막히면 해당 병사의 접근 가능한 자리와 상대의 생존 시간을 확인한다.
