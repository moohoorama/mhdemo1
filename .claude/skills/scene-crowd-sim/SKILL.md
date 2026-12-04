---
name: scene-crowd-sim
description: Builds large-scale or multi-unit dynamic scenes in ver5 using a 2-stage pipeline — (1) a 2D vector composition simulation (HTML canvas sketch + headless Node export) to get fast user approval on macro flow, formations, timing and camera beats, followed by (2) a grid-based 8-direction walker & duel-referenced combat converter (goal-driven movement, full 1-2-3-4 attacks at Tempo 1.6, Push/Back/hit dust puffs, ArrowAt shield sparks, speech bubbles without freezing combat, Fade:"out" endings) baked into assets/scenes/chNN.json and verified with 1-second-keyframe MP4 captures. Use for "벡터 구도 시뮬레이션", "구도도로 먼저", "대규모 전투 장면", "군중 이동/후퇴 연출", "난전 장면", "보행 변환", or any story scene with dozens of moving/fighting units.
---

# Scene Crowd Sim (벡터 구도 시뮬레이션 → 8방향 보행·전투 장면 변환)

Work from `ver5/`. Read `docs/presentation-scene.md`, `docs/presentation-scene-action.md`, and `docs/presentation-facing.md` before starting. Reference implementation: `tools/scene_beats/xiangyang_plan/` + `tools/scene_beats/xiangyang_gate.py` (`c26-start`). Report to the user in Korean.

## Stage 1 — 2D 벡터 구도도 시뮬레이션 (`sim.js` + `index.html`)

Build a standalone HTML canvas prototype (`result/YYYYMMDD/<task>/plan/index.html`, seekable via `#t=<sec>`) first so macro choreography is approved before baking game steps.

- **Compass & coordinates:** Match `AGENTS.md` — east (`+u`, down-right), north (`-v`, up-right), west (`-u`, up-left), south (`+v`, down-left).
- **Simulation rules:**
  - Simulate at 30 Hz (`DT = 1/30`) with body separation (`separate()`), map bounds/bridges, and per-role `think` loops (guard, seek, hero, bow, folk, retreat).
  - **Nobody idle:** every unit fights, braces, flees, or pursues. Enter/exit off-screen.
  - **Active combat uses speech bubbles (`Say`), not dialogue modals:** dialogue boxes freeze the stage; put mid-battle orders and chaos chatter in staggered `Say` / `Shout` bubbles.
  - **Keep a headless exporter (`export.js`):** runs `sim.js` under `node` and prints JSON (`ents, x, y, f, blows, falls, arrows, bubbles` sampled at 10 Hz). Register every unit group in `export.js`'s `mark(...)`.

## Stage 2 — 8방향 보행 & 일기토 참조 전투 변환 (`tools/scene_beats/<scene>.py`)

Convert the exported vector record into static `assets/scenes/chNN.json` steps. Never interpolate raw continuous coordinates directly — use them only as **goals** for grid walkers:

1. **Goal-driven 8-direction walking & anti-stutter tuning:**
   - Map vector px → game cells (`S = 20.0` px/cell, or 1:1 cell coords) every `TICK = 0.4s`, looking ahead `LEAD = 1.1s` (dense melee) to `1.4s` (open pursuit/rout) at time compression `K = 1.0–1.6`.
   - **Preventing stutter (`꾹꾹 끊김`):** stuttering happens whenever walker speed (`Speed / 0.28` cells/s) outruns the vector goal speed, making units arrive early and pause until the next `TICK`. Fix by matching base `pace(i, far)` to the sim's steady speed (e.g. `0.72–0.90` for foot/folk) and using distance hysteresis to accelerate (`1.25–1.4×` foot, `1.5–2.0×` cavalry) only when `far` grows. Always measure sub-second halts per 100 cells in `audit()` alongside landed blow counts.
   - Step 1 cell at a time in 8 directions (`STEP = 0.28s/cell`), avoiding occupied and fallen cells, and guard diagonal steps (`du != 0 and dv != 0`) against occupied orthogonal corners so opposing units never `X`-cross each other. Merge consecutive same-direction steps into one `Move` (`Ease: "line", Free: true, Speed`).
   - **Smooth camera `Follow` target:** reserve the followed unit's cell *first*, use a wider stay radius (`<= 0.95`), and widen speed hysteresis so camera tracking never oscillates 1 cell back-and-forth.
   - **Facing & `Back`:** normal retreat marches forward. Set `Back: true` only when giving ground to an active melee foe within 2 cells (`scene.go` preserves facing and kicks up a `dustPuff`).
2. **Duel-referenced combat (`scene-action` / `scene_strike.go`):**
   - **Full 1-2-3-4 attack motion:** standard 4-frame `attack` takes `900ms` (`[180, 280, 240, 200]`). Use `Tempo: 1.6` (`0.56s`), `IMPACT = 0.29`, and `SWING = 0.62` (`free_at[i] = t + SWING * K`) so no attack is ever cut off after frame 2.
   - **Facing lock:** emit `FaceTarget: true` on crowd-sim `Strike` steps so `scene_strike.go` turns the striker toward its target even while walking/riding (leaving non-crowd scenes like riding pass-by strikes untouched), while `scene.go` keeps that facing during `s.swing` and `updateStrike` turns standing/pushed targets toward the attacker.
   - **Screen-flash hygiene:** named actors (no `#`) flash and shake the screen on `Strike`. Reserve `Strike` for kills/heavy hits on named heroes and use `Play: "attack"` + target `Play: "block"/"hit"` (at `Tempo: 1.6`) for light parries.
   - **Knockback & dust (`흙먼지`):** on non-lethal hits where the cardinal cell behind the target is open and free, emit `Push: 1` (duel-style slide + `dustPuff` trail). Heavy `hit` and `Back: true` steps also emit `dustPuff`.
   - **Visual distinction:** pick distinct classes and faction colors per side (e.g. `royal_guard` + `royal_guard_horse`, `guards` + `crossbow`, `light_infantry` + `archer`, white `gongsun` for Zhao Yun).
3. **Arrows & Volleys:**
   - Fan volley targets monotonically left-to-right so arrows never cross; set `ArrowAt` so targets raise shields with block sparks, flash, shake, and SFX.
   - For battle arrows, match `ArrowAt` within `< 0.9` cell so no soldier stands oblivious next to an impact.
4. **Ending:**
   - Emit `Fade: "out"` (~1.2s smooth fade to black) right after the closing line/bubble while combat and pursuit continue — avoid trailing empty running.

## Stage 3 — 검증 및 1초 키프레임 캡처

1. **Generator self-audit (`audit()`):** verify `0` non-8-dir walks, `0` overlapping walks, and low sub-second halts per 100 cells.
2. **Placement check:** `python3 ../.claude/skills/scene-staging/check_scenes.py <scene-or-prefix>` must report `0 problems`. For intentional prop overlaps (e.g. jumping into a well), add a `CheckIgnore` entry on the scene with `Who`, `Prop`, and a mandatory `Reason`.
3. **Engine tests:**
   ```sh
   SRPG_SCENE_VIEW=<ch> go test ./internal/scenes/... ./internal/gui -run "TestScenesData|TestScenarioNodesAreStaged|TestSceneWalksStayOnOpenGround|TestSceneListeners|TestSceneSpeakersInView|TestSceneArrow"
   ```
4. **Video capture & visual review:**
   - `_uidemo-vm` encodes MP4 with `-g 60` (1 keyframe/sec for instant seeking):
     ```sh
     caffeinate -d -i go run ./cmd/_uidemo-vm -ui scenenode -stage <nodes> -frames <N> -mp4 <result>/scene.mp4
     ```
   - Extract key frames with `ffmpeg` and visually inspect arrow sparks, unit distinction, attack arcs, dust puffs, camera timing, and fade-out.
   - Build a review `index.html` with timestamp jump buttons in `result/YYYYMMDD/<task>/` and record changes in `ver5/docs/history.md`.
