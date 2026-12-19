# ver6 육성 개편 구현 — 결과

- 요청: ver6 육성 개편 전부 구현(테스트 설계·구현·독립 검증 분리, 구현 전 예상값 확정·동결, 미확정 설계 자율 결정·기록, 전 회귀 통과, HTML 보고서)
- 보고서: [report/ver6-report.html](report/ver6-report.html) · 웹 https://claude.ai/artifact/Km6jM658eV2MsyTdavnNtL
- 작업 공간: git worktree `~/orca/mhdemo1-ver6`, 브랜치 `ver6-growth`. 2026-12-20 커밋 후 portrait-mode 작업 트리 전부와 병합해 **main(ba72fa51)에 fast-forward**(push 안 함, portrait-mode는 37b7670c 유지)

## 결과 요약

| 항목 | 값 |
|---|---|
| 개편 후 특성 | 195종 · 261단계 (유지 106 · 개편 46 · 신설 29 · 재배치 12 · 통합 2), 삭제·통합 단계 42 |
| ver6 사례 | 730건 모두 통과 (동결 699 + 보충 31), 구현 전 통과 사례의 회귀 0, 동결 해시 일치(정오표 반영) |
| 전 패키지 회귀 | core·content·scenes·scenemap·scenegraph·ai·autoplay·cli·cloudsave·duel·duelview·mapedit·replay·session·sprite·storage·assetpack·build·vet: 기준선 밖 새 실패 0. gui 267개(25개씩 끝까지): 새 실패 1 — TestGlyphAtlasCoversScreenText(새 이름표 격려·침식·반전의 붓글씨 글자 없음, P-500) |
| 설계 결정 | 246건 (결정사항.md) |
| 문제 기록 | 95건 (문제와해결.md) |
| 기존 테스트 변경 | 50건, 전부 기획·명세 근거 확인 (기존테스트변경.md) |
| 정오표 | 11항목, 예상값 변경 3건(동결 전 결정 누락 2, 철회된 결정 1) — frozen/ERRATA.md |
| 변형 시험 | 중간 15종, 최종 26종(25 검출 → 공백은 보충 사례로 메움), 수정 후 4종 |

## 진행 순서와 역할 분리

1. 명세: 특성 규칙(rules-traits.md·catalog.json), 시스템 규칙(rules-systems.md·codemap.md)
2. 테스트 설계: 하네스·사례 형식(리드) → 영역 A~E·S 6명 병렬 → 699사례 손계산 → **동결**(frozen/, 20:34)
3. 구현: 데이터 기반 → 공통식·묶음 1·2 → (중간 독립 검증) → 묶음 3 → 묶음 4 → 시스템·묶음 5
4. 독립 검증(최종) → 수정 → 보충 사례 X·X2(변형 시험 공백) → 재검증 → 전 회귀
5. 문서 갱신(logic-traits·logic-combat·logic-growth·data-item·system-save 등), 보고서

## 폴더

| 경로 | 내용 |
|---|---|
| 결정사항.md · 진행상황.md · 문제와해결.md · 기존테스트변경.md | append-only 기록 |
| frozen/ | 동결 예상값·테스트·명세 사본, SHA256, ERRATA, 구현 전 실행 결과 |
| baseline/ | 개편 전 기준선 테스트 결과(실패 19건 + 보충) |
| verify-mid/ · verify-final/ | 독립 검증 보고서·변형 시험·로그 |
| final-regression/ | 최종 전 회귀 로그와 판정 스크립트(check.py) |
| balance/ | 개편 전후 밸런스 레벨(rule, hard) |
| report/ | HTML 보고서와 생성기(gen_report.py) |
| briefs/ | 역할별 지침 |
| spec-*/ · tests-*/ · impl-*/ · fix-final/ | 역할별 생성기·로그 |
| v6status.py | 사례 현황 스크립트 |

## 남은 일 (사용자 결정 필요)

- 빠진 붓글씨 8자(려·침·식·전·무·적·살·연) 그려 넣기(TestGlyphAtlasCoversScreenText)
- 1막 난이도 상승(B10 +6 → +8, B15 +3 → +6) 조정 여부
- 학습형 AI 가중치 재학습(cmd/_aideep)
- 게임 화면 캡처 확인(인덕 범위·재기 표시·새 상태 이름표)
