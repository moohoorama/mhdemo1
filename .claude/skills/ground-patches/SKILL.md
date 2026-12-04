---
name: ground-patches
description: Lays the grass and waste of a ver5 SRPG scene map out again in natural rounded patches instead of long straight stripes (which show on screen as flat zigzag lines and hard diagonals) — smooth_ground keeps the waste's share and redraws both from summed value noise; mottle_ground scatters waste patches over a mostly-grass map and keeps its roads — then checks walkability and looks at the result at zoom 1 and 2. Use for "초원/황무지 경계가 어색해", "바닥이 줄무늬야", "지그재그 가로선", "땅을 얼룩지게", "초원을 자연스럽게", or when a new scene map copy is made for a wide shot.
---

# Ground patches

Work from `ver5/`. Read `docs/presentation-scene.md` "바닥 무늬 (초원·황무지)". The tools are `smooth_ground` and
`mottle_ground` in `tools/title_reel/extend_map.py` (with `value_noise`). Report to the user in Korean.

1. **See the problem** on screen: capture the map where it shows (`uidemo-vm -ui titlereel -node <컷>`,
   `-ui scenenode -stage <노드>`, or a trial scene file with `-ui scenefile -stage <file.json>`). Count the ground
   glyphs of the map JSON (`ground` rows: `.` grass, `d` waste, others untouched) and look for long `dd…` stripes and
   thin roads.
2. **Pick the method.** Grass and waste both wide (stripes, fields): `smooth_ground` (`SMOOTH` set). Mostly grass with
   a road: `mottle_ground` with a share (`MOTTLE`, start low: .3 already looked half bare). A thin road would break
   under `smooth_ground`; keep it with `mottle_ground` or leave the map.
3. **Apply to a copy.** Title maps are rebuilt by `python3 tools/title_reel/extend_map.py <base> --pad N` (then any
   script that adds objects to that copy again: `guandu_camp.py`, `turban_camp.py`, `turn_map.py`, `cliff_map.py`).
   For a story map, ask the user before changing it in place; write the new ground with the same functions from a
   small script and run `go run ./cmd/_walkmap -fmt <map>`.
4. **Check**: only `.`/`d` changed, so the walk grid is the same (`go run ./cmd/_reelgrid <map>` before and after);
   the title reel still builds (`python3 tools/title_reel/build.py`); capture at zoom 1 and 2 and tune share, seed or
   noise sizes until the patches read as natural ground.
5. Record in `docs/history.md`.
