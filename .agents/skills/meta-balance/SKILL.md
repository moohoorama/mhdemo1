---
name: meta-balance
description: "`rule` AI 기반 10시드 절사평균(최소·최대 제외 8시드 평균)으로 특성·부관·전직 운영 조합을 배치 병렬 검증하고 밸런싱 근거를 도출하는 스킬. '특성 조합 찾아줘', '부관 밸런스 검증', '운영 최적화', '메타 분석' 요청 시 사용."
---

# `meta-balance` — 배치 병렬 메타·밸런스 최적화 스킬

`ver5/cmd/_metaopt` CLI를 사용해 에이전트가 **가설 5~8개를 한 번에 제안**하고, 프로그램이 **스냅샷 분기 + 4시드 조기 컷 + 10시드 절사평균(`Trim8Score`) + 상위 2개 자동 결합**으로 일괄 평가·채택하는 반복 최적화 워크플로입니다.

## 핵심 원칙
1. **이상치 차단 (`Trim8Score`)**: 10시드(`seed=1..10`)를 돌린 뒤 최저 1개·최고 1개 시드를 제외한 **8시드 절사평균**으로 판정한다. (3시드 과적합·단일 시드 이상치 방지)
2. **평가식 (턴 단축 가점 없음)**:
   - 시드별 `Score = 1000(완클) - 20×재도전 + 5×부가목표 + 2×최종평균Lv - 8×퇴각`
3. **엄격한 ID 검증**: 실행 전 모든 장수·특성·병종 ID를 `content.Data`로 자동 검증해 오타(`rally` vs `exhort` 등)를 즉시 차단한다.
4. **워크스페이스 보호**: 타 세션 WIP(예: `*36v*`)로 `content.Load`가 실패할 경우 워크스페이스를 수정하지 말고 `/tmp/srpg_metaopt/` 임시 복사본에 `-data /tmp/srpg_metaopt/data`를 넘겨 실행한 뒤 종료 시 정리한다.

## JSON 포맷

### 1. 기준 조합 (`base.json`)
```json
{
  "name": "기준선",
  "prio_promo": ["liubei", "guanyu", "zhangfei", "zhaoyun", "mizhu"],
  "pairs": {
    "liubei": "fangong",
    "guanyu": "mifang",
    "zhangfei": "chendao",
    "zhaoyun": "gaoshun",
    "mizhu": "jianyong"
  },
  "trait_plan": {
    "liubei": ["exhort", "diagonal", "chivalry", "shield_art", "iron_armor"],
    "chendao": ["diagonal", "counter_boost", "do_or_die"]
  },
  "save_plan": true
}
```

### 2. 배치 제안 (`batch.json`) — 1라운드에 5~8개 제안
```json
[
  {
    "id": "P01",
    "desc": "유비 1순위 독려(exhort) 반영",
    "set_traits": {
      "liubei": ["exhort", "diagonal", "chivalry", "shield_art", "iron_armor"]
    }
  },
  {
    "id": "P02",
    "desc": "관우↔장비 부관 스왑",
    "swap_pairs": [["guanyu", "zhangfei"]]
  },
  {
    "id": "P03",
    "desc": "미축 부관 손건으로 변경",
    "set_pairs": {"mizhu": "sunqian"}
  }
]
```

## 실행 방법 (`ver5/` 기준)
```bash
CGO_ENABLED=0 go run ./cmd/_metaopt \
  -data assets/data \
  -stages 21 \
  -seeds 10 \
  -screen 4 \
  -cut 25 \
  -base /tmp/meta/best.json \
  -batch /tmp/meta/round1.json \
  -out /tmp/meta/best.json
```

### 주요 플래그
- `-stages`: 검증 스테이지 수 (`16`=하비, `21`=여남, `0`=전체 캠페인)
- `-seeds`: 전체 시드 수 (기본 `10`, 5 이상이면 최소·최대 1개씩 제외)
- `-screen`: 조기 컷 스크리닝 시드 수 (기본 `4`, `0`이면 전체 10시드 강제 실행 — 정밀 A/B 비교용)
- `-cut`: 스크리닝 시드에서 기준선 대비 이 점수 이상 밀리면 조기 컷 (기본 `25`, 재도전 약 1.25회 차이)
- `-combine`: 개선 제안이 2개 이상이면 상위 2개 결합안 자동 추가 검증 (기본 `true`)

## 라운드 반복 절차
1. **라운드 1**: 현재 최고 조합을 `best.json`으로 두고, 병목 스테이지와 장수별 풀을 확인해 **서로 다른 축의 가설 5~8개**를 `round1.json`으로 작성해 실행한다.
2. **결과 분석**: `_metaopt`가 출력한 표의 `TrimScore`, `Trim재도전`, `병목 스테이지`, `채택/조기컷` 결과를 읽고, **왜 개선/악화됐는지** 해석한다.
3. **다음 라운드**: 갱신된 `best.json`과 새 병목 로그를 바탕으로 다음 5~8개 가설을 설계해 반복한다. (보통 1라운드 ≈ 2~4분, 5~10라운드면 수렴)
4. **결과 저장**: 최종 리포트와 최종 `best.json`을 `result/YYYYMMDD/<task-name>/`에 저장하고, 필요 시 `ver5/assets/data/characters.json` 추천 특성 개편안으로 연결한다.
