# 이벤트 에디터 진행 기록

계획: result/20261129/event-editor-plan/plan.md (결정 사항 포함)

| 단계 | 내용 | 상태 |
|---|---|---|
| 1 | 데이터층: Clone·Write(Go 형식기)·Check | 완료 5b9d4d47·6838f9fb |
| 2 | 한글 입력(exp/textinput) 시험 | 완료(실제 입력기 확인은 사용자) |
| 3 | 보기 전용 편집 화면·핫 리로드 | 완료 |
| 4 | 편집 기능(오른쪽 패널·이동·방향·자세·저장) | 완료 |
| 5 | 탐험 이벤트 Stay → 걸어가 자리 잡기 | 완료 |

## 기록
- 11-29 시작. 14·15·21장 생성 스크립트 삭제(72bc8671).
- 1단계: internal/scenes/format.go(Format·WriteFile·Clone, 배역·장면 순서 보존), check.go(TestScenesData 검사를 함수로), cmd/scenefmt, scene_format.py는 Go를 부름. 모든 장면 파일을 Go 형식으로 다시 씀(의미 같음, 왕복 시험).
- 2단계: internal/gui/text_entry.go(textinput.Composer, 조합 중 글자 밑줄, Backspace·화살표·Home/End, Shift+Enter 줄바꿈). F12 의견 창이 이것을 씀 → 사용자가 F12로 한글을 쳐 보면 시험됨. 캡처 result/20261129/event-editor/step2/frame-0040.png
- 3단계: internal/gui/scene_edit.go(재생·탐색·다시 읽기)·scene_edit_ui.go(여백 패널). 여는 곳: 디버그 시작 메뉴 `장면 편집`, 이야기 화면 위 가운데 `장면 편집` 버튼(디버그). 편집 모드에선 창을 여백만큼 키워 장면 크기를 유지. 왼쪽 장면 목록, 오른쪽 고른 사람 정보·검사 결과, 아래 재생/멈춤·처음·진행 막대(줄마다 점+화자, 파란 점=등장, 주황 점=퇴장, 누르면 그 줄로), 위 이벤트 카메라·이름 표시·닫기. 가장자리 노란 화살표로 카메라 이동(자유 카메라), 재생하면 이벤트 카메라로. 1초마다 장면·시나리오·data JSON 수정 시각을 보고 바뀌면 다시 읽어 그 줄을 다시 보임. 캡처 result/20261129/event-editor/step3/
- 4단계: scene_edit_ops.go(변경·실행 취소·저장·파일대로·단계 추가/순서/지움), scene_edit_side.go(오른쪽 패널: 배역 시작 자리·방향·무대 밖·안 돌아봄·자세, 단계 카드, 필드별 위젯을 리플렉션으로 — Step에 필드가 늘면 `+ 다른 것`에 나옴, 이름은 stepFields 표). 동작·효과 이름은 한국어로. 저장은 Check 통과해야. 사용법 docs/tools-editor.md "장면 편집기". 캡처 result/20261129/event-editor/step4/
- 5단계: 탐험 이벤트 장면 21곳에서 유비의 Stay를 빼고 말 건 사람 앞 정수 칸(그 사람을 봄)을 At·Face로 줌 — 이후 장면 걸음이 막힌 땅을 지나지 않는 칸으로 골랐고, 주점(c01-e-tavern)은 장면 첫 이동 목적지(2.25, 2.25). Opening 장면은 탐험 시작 칸. 13장 상인·약방 아낙 이벤트엔 유비를 배역에 더함. 다른 사람의 Stay는 두고 탐험 파일 자리(작은 칸→칸, .25/.75)를 At·Face로 적음(앉기 동작이 시트에 있을 때만 Pose도). 장세평(c02-e-mansion)은 시트에 앉기 동작이 없어 단 위에 서게 되므로 자리 없이 둠 — 탐험에서도 실제로는 서 있음(기존 문제).
  새로 검사에 걸린 기존 걸음 7건을 Via로 우회: c01-e-tavern(장비 t8·t27, 유비 t8, 관우 t32), c01-e-oath 관우, c02-e-luzhi 사신, c22-meet 미방. 편집기는 탐험 없이 파일대로 장면을 엶(adoptScene 안 탐).
