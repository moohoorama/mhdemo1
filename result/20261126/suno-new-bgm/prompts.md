# Suno 새 BGM 11곡 (2026-11-26)

목적: 너무 자주 나오는 곡(empty-mountain 71, quiet-water 67, suno-story 66, golden-bamboo 60, chinese-traditional 전투 19)을 나누고,
도주·추격·습격·전사/상실/굴욕 장면용 곡을 새로 만든다. 장르(중국 전통 악기 RPG BGM, 인스트루멘털, 루프)는 기존과 같게, 느낌은 완전히 다르게.

Suno 무료 v6-mini, Advanced 모드, Lyrics 비움(인스트루멘털). 한 번 생성에 2곡. 하루 약 5번 생성 후 "Out of songs"(11-26 확인).

## 만든 것 (11-26, 4번 = 8곡)
| 제목 | 대체할 곳 | 스타일 프롬프트 |
|---|---|---|
| 11 탐험 추수 마을 (2:57, 3:00) | golden-bamboo | 얀친 아르페지오 + 샤오 플루트, 108 BPM 핸드 드럼·나무 딱딱이, 해맑은 민속 춤곡 |
| 12 관청 회의 (2:50, 3:03) | empty-mountain | 72 BPM, 사원 종·낮은 현 드론, 생(笙)·구친, 절제된 긴장 |
| 13 주막 저녁 (3:06, 3:08) | quiet-water | 84 BPM 느슨한 스윙, 구친·쉰(훈), 나무 블록, 아늑한 작은 방 |
| 14 밤 대화 (3:10, 3:19) | suno-story | 62 BPM, 얼후 솔로·비파 트레몰로, 현 패드, 모닥불 곁 대화 |

## 11-27 추가 생성: 16 기병 돌격, 17 혼전 난전, 18 도주, 19 추격, 20 습격 (각 2곡, 아래 프롬프트 그대로). 21 전사 상실 굴욕(3:44, 3:46), 22 공성 중전투(92 BPM, 대형 징·저음 북·낮은 합창 패드·디즈+저음 얼후, 쒀나·비파·행군 북 제외; 생성 중). 계획한 곡은 모두 만들었다

## 남은 것 (아래 표 중 21번만 남음)
제목 접두 번호를 이어 쓴다. 공통 꼬리말: `instrumental, seamless loopable arrangement`.

| 제목 | 용도 | 스타일 프롬프트 초안 |
|---|---|---|
| 16 기병 돌격 | 전투, 기본 전투 분산 | Chinese traditional RPG cavalry charge battle music, instrumental; galloping 160 BPM taiko and hooves-like hand drums, staccato erhu runs, urgent suona calls, bold and exhilarating, loopable |
| 17 혼전 난전 | 전투, 기본 전투 분산 | Chinese traditional RPG chaotic melee battle music, instrumental; frenetic pipa tremolo and rapid guzheng runs over irregular taiko hits and clashing gongs, 135 BPM, gritty and relentless, loopable |
| 18 도주 | 도망 장면(c18-flight 등) | Chinese traditional RPG escape chase music, instrumental; breathless 150 BPM, fast erhu ostinato and a pounding frame-drum heartbeat, strings rising without resolution, panicked and desperate, loopable |
| 19 추격 | 쫓기는 장면 | Chinese traditional RPG pursuit music, instrumental; relentless 128 BPM galloping low taiko, ominous low brass pulses and pizzicato strings tightening, a hunter closing in, dark and sustained tension, loopable |
| 20 습격 | 복병·기습 직후 | Chinese traditional RPG ambush music, instrumental; sudden explosive taiko hits and sharp pizzicato stabs separated by silent gaps, 170 BPM bursts, suona screams, shock and chaos, loopable |
| 21 전사 상실 굴욕 | 전사·상실·굴욕 직후(c07-scene-2, c25-start 등) | Chinese traditional RPG grief and humiliation music, instrumental; very slow 48 BPM, low string drone and single guqin notes with long silences, a broken solo erhu and a muffled funeral drum, bleak, heavy, bitter, loopable |

## 받기와 연결
- 무료 계정은 다운로드 7회(평생)를 이미 써서 새 곡은 Suno 안에서 듣기만 가능하다. 받으려면 Pro(월 ₩12,000대, 연 결제 시 ₩8,400/월 표시, 20곡 다운로드/월, 상업 권리) 필요. 구독은 사용자가 정한다.
- 받으면 `ver5/tools/music/sources/suno-<이름>.m4a`에 두고 `assets/music/music.json`·장면 `Music`에 연결, CREDITS.md에 한 줄 추가, `python3 tools/music/encode.py --force`.

## 폐기
- 15 야전 행군(2곡): 사용자 "기존 전투곡과 완전 똑같다"(11-26)로 Suno 휴지통에 보냄. 전투곡 3곡 목표는 16 기병 돌격·17 혼전에 하나를 더해야 한다. 기존 chinese-traditional과 겹치지 않게 템포·편성·분위기를 크게 틀 것(쒀나·비파·행군 북 조합 피하기).

## 11-29 추가: 관현악+중국 전통악기 퓨전 전투곡 3종 (각 2곡)
기준: empress-joy(스릴·급박·긴장의 전투곡)처럼 전투에 어울리고, 중국 악기 선율 + 서양 관현악 뼈대. 공통 꼬리말 `seamless loopable arrangement`.
| 제목 | 스타일 |
|---|---|
| 23 관현악 웅장 쾌활 | 116 BPM, 풀 오케스트라 현·호른 + 디즈·고쟁 아르페지오, 팀파니·태고 행진 |
| 24 관현악 비장 | 76 BPM 단조, 첼로·현 + 얼후 독주, 낮은 금관, 느린 태고·팀파니 |
| 25 관현악 다급 | 158 BPM, 스타카토 현 오스티나토 + 비파·고쟁 속주, 금관 스탭, 태고·스네어 |

## 12-01 empress-joy 분석 기반 (26~29)

### 분석 (librosa, 신호 수준 — 악기 이름은 추정)
- 길이 3:15, 박 **112 BPM**, 박 간격 매우 일정(cv 0.036) → 기계적으로 곧은 추진력. 템포그램에 172(=112×1.5)도 나와 3:2 겹박 느낌 있음
- 조성 **E 단조(자연단조)**, 으뜸음 E·딸림음 B가 가장 강함. 5음이 59%, 7음이 74% → 선율보다 음 몇 개를 반복하는 오스티나토 성격
- 에너지의 **67%가 150Hz 이하**, 화성/타악 에너지비 27:1 → 저음 현·드론이 몸통, 타악은 보조. 고음(5kHz↑) 0.4%라 밝은 반짝임 거의 없음
- 구성: 0:00–0:30 도입(오스티나토) → 0:30–1:00 **얇아지는 브레이크다운** → 1:15 재상승 → 2:00–2:45 가장 촘촘(초당 4.5~5 타격) → 2:45 클라이맥스 → 3:00 급히 줄며 끝
- 다이내믹 폭 14dB, 저음 타격 1.1/s·고음 타격 1.5/s

### 프롬프트 (Advanced, 가사 없음)
**26 영천풍 정통** — Styles: `cinematic orchestral battle, relentless low string ostinato in E minor, steady 112 BPM, deep taiko and low drum pulse, dark brooding brass swells, thin breakdown in the middle then rising to a huge climax, tense and urgent, no melody hook, instrumental`
**27 영천풍 중국 악기** — `cinematic Chinese-orchestral battle, driving guzheng and pipa ostinato over low cellos and basses, E minor, 112 BPM, taiko and low drums, erhu tension line, breakdown then climax, dark urgent, instrumental`
**28 영천풍 겹박 급박** — `urgent cinematic battle, 6/8 compound feel at 168 BPM, galloping low strings ostinato E minor, war drums, brass stabs, relentless chase tension, abrupt ending, instrumental`
**29 영천풍 저음 압박(포위·공성)** — `slow-burn dark orchestral siege music, heavy low cellos and contrabass drone in E minor, 100 BPM, sparse low taiko hits, rising dread, minimal high notes, huge final surge, instrumental`
