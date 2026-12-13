---
name: unit-sprite
description: Creates or changes unit sprites (병종 스프라이트) in this repo — new units/heroes, outfits, heads and faces, attack/hit/idle motions, effects, faction colors — with the tools/unit3d 3D cel-shaded pipeline. Use for requests like "병종 추가", "창병/기병 만들어줘", "관우 모션", "공격 모션 후보", "진영색", "스프라이트 다시 그려줘".
---

# Unit sprite workflow

> **최신 정식 파이프라인 안내**: ver5 게임용 병종·장수·예복·무관 도트 스프라이트는 **`class-sprite-3d` 스킬**의 **3D 모델링 → 고해상도 3D 검수 → 4x 슈퍼샘플 축소 → 아스키 아트(`.txt`) 변환 → 6x 도트 검수 → 아스키 수동 도트 수정(Pass 2~N 반복) → `units/*.yaml` & `.spr` 빌드** 절차를 따른다. 이 문서 아래 내용은 `tools/unit3d/` 기반 3D 키트·모션 구조 레퍼런스다.

The standards live in the repo; this skill is only the procedure. Read before changing anything:

1. `tools/spritetool/assets/SPRITE_ART_GUIDE.md` — common sprite rules
2. `tools/spritetool/assets/UNIT_ART_GUIDE.md` — unit art standard (style, faces, motions, effects, faction colors, pitfalls)
3. `tools/spritetool/assets/ver2-units/README.md` — current set: units, selected attacks, backups, cells
4. `tools/unit3d/DESIGN.md` — how the code is organized

## Where to change what

| Change | File |
|---|---|
| Body parts, outfit colors, weapons, horse, per-row poses | `tools/unit3d/units.py` (`KITS`, weapon drawers, `cavalry`) |
| Attack keyframes, swing waypoints, effect geometry, chosen style | `tools/unit3d/attacks.py` (`SWORD`/`SPEAR`/`BOW`, `SELECTED`) |
| Heads, faces, beards, expressions, team-colored head pixels | `tools/unit3d/heads.py` |
| Shading, outlines, palette ramps and extra colors | `tools/unit3d/render.py` (`RAMPS`, `EXTRA`) |
| Translucent effect drawing | `tools/unit3d/effects.py` |
| Faction hue/chroma/lightness | `tools/unit3d/factions.py` |
| Unit list, durations, output | `tools/unit3d/build.py` (`UNITS`, `DURATIONS`) |

## Steps

1. **Candidates first.** For a new look or motion, render the SW view only and offer 4 candidates
   (`python3 tools/unit3d/attack_candidates.py` for attacks; for looks, render SW idle frames into `output/`).
   Let the user pick. Keep the others as backups (definitions stay in code; only `SELECTED` changes).
2. **Look at the pixels.** Upscale (nearest, 6–10x) and read the image yourself before reporting.
   Check the face rule (rim → shadow row → 2px eyes), weapon visible in the SW wind-up, outlines, team keys only on team parts.
3. **Eight directions, then everything.**
   - `python3 tools/unit3d/build.py` → `output/ver2-units.png` (8-direction idle review; does not overwrite sheets)
   - `python3 tools/unit3d/build.py --full [--unit KEY]` → sheets + `frames.json` (~1.5 min per unit; run in background)
   - Generation asserts the idle ground row and the working-canvas edge; a failure means a pose or effect overflows.
4. **Record.** Update `ver2-units/README.md` (units, attacks, cells) and, when a rule changed, `UNIT_ART_GUIDE.md`.
   The sheets are reference material for the dot editor (`ver5/tools/doteditor`); the game reads `.spr` files built from its YAML.
5. Do not wire sprites into `assets/` or the game, and do not commit, unless the user asks.

Codex image generation (`codex-image` skill) is for illustrations, not for these sprites.
