# 이벤트 에디터 진행 기록

계획: result/20261129/event-editor-plan/plan.md (결정 사항 포함)

| 단계 | 내용 | 상태 |
|---|---|---|
| 1 | 데이터층: Clone·Write(Go 형식기)·Check | 완료 5b9d4d47·6838f9fb |
| 2 | 한글 입력(exp/textinput) 시험 | 완료(실제 입력기 확인은 사용자) |
| 3 | 보기 전용 편집 화면·핫 리로드 | 대기 |
| 4 | 편집 기능(오른쪽 패널·이동·방향·자세·저장) | 대기 |
| 5 | 탐험 이벤트 Stay → 걸어가 자리 잡기 | 대기 |

## 기록
- 11-29 시작. 14·15·21장 생성 스크립트 삭제(72bc8671).
- 1단계: internal/scenes/format.go(Format·WriteFile·Clone, 배역·장면 순서 보존), check.go(TestScenesData 검사를 함수로), cmd/scenefmt, scene_format.py는 Go를 부름. 모든 장면 파일을 Go 형식으로 다시 씀(의미 같음, 왕복 시험).
- 2단계: internal/gui/text_entry.go(textinput.Composer, 조합 중 글자 밑줄, Backspace·화살표·Home/End, Shift+Enter 줄바꿈). F12 의견 창이 이것을 씀 → 사용자가 F12로 한글을 쳐 보면 시험됨. 캡처 result/20261129/event-editor/step2/frame-0040.png
