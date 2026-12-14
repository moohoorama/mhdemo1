---
name: battle-map
description: Designs, builds, and visually verifies SRPG battle maps in ver5 (`tools/mapgen/layouts/hero/mapNN.txt` → `assets/scenario/hero/maps/mapNN.json`) with realistic regional geography, natural mountains, proper castle proportions and urban `city_house` interiors, single gates, disciplined village/camp density, plausible army arrival routes (moored boats or approach roads), and 1x full-map inspection via `cmd/_uidemo-vm -ui battlecanvas`. Use for "전투맵 만들어", "전투맵 다시 그려", "전투맵 수정", "전장 레이아웃", "맵이 허전해", or when adding or redesigning any battle stage map.
---

# Battle Map Design & Verification (`battle-map`)

Work from `ver5/`. Before editing a stage alongside its map, also read `docs/stage_lv_balance.md` and `docs/presentation-facing.md`. **군 이름(`Armies[].Name`) 등 스테이지 표기 작법은 지난 시나리오(`assets/scenario/hero/stage*.json`)를 읽고 그 작법을 따른다.** Reference implementations: `tools/mapgen/layouts/hero/map26v.txt`, `map27v.txt`, `map28v.txt`, `map29v.txt`. Report to the user in Korean.

## 1. Real Geography First (구도 차별화 & 나침반)

- **Compass (`AGENTS.md`):** upper-right (`-v`) = North, upper-left (`-u`) = West, lower-right (`+u`) = East, lower-left (`+v`) = South.
- **No cookie-cutter layouts:** Never repeat the same "river along bottom-left + castle on top-right" template across stages. Place castles, rivers, mountains, and approach directions from the **real geography** of the battle:
  - Example (`B28V` 남양 완현): inland basin — compact square Wan Castle in the north, Han River bend *only* in the SW corner, open SE highway to Fancheng.
  - Example (`B29V` 상용 산성): approaching NW from Xiangyang — allies enter from the SE mountain road, compact alpine-ringed Shangyong fortress sits in the NW, upper Han tributary cuts along the NE/east valley, central mountain spur splits the east pass from the SW village trail.

## 2. Entry Plausibility (아군 진입 경로 핍진성)

Every deployed army must visibly show **how it arrived**:
- **By road:** Always open a clear, unobstructed `l--` highway all the way to the map edge behind the starting area. Never wall the starting party in with a solid border of forest (`gt-`) or hills.
- **By water / ferry:** If the party landed by boat (e.g. `B28V` 한수 나루), place moored boat props (`boat_u`, `boat_l_u`, `boat_v`, `boat_l_v`) on the adjacent water tiles in the map JSON's `"Props"` array (`[["boat_u", u, v], ...]`).

## 3. Castles, Walls, Gates, and Urban Interiors

- **Never put walls (`c--`) or fences (`gz-`) on map edges (`x = 0`, `y = 0`, `x = W-1`, `y = H-1`):** `mapgen.py` repeats edge cells into the 4-tile dark exterior margin (`pad = 4`), turning an edge wall into a 5-tile-thick dark slab and extruding phantom fences outside the map. Always leave at least 1–2 tiles of natural ground (`g--`, `gt-`, `u--`, `n--`, `w--`) outside every wall and fence.
- **Squarish proportions:** Keep castles compact and balanced (roughly `8×8` to `12×9`, e.g. `11×7` or `10×8`), not stretched flat bars (`20×5`).
- **Single gates only:** Use **1 cell** per gate (`ip-` for open gate, `m--` for a closed gate opened by event `State: "O"`). Never place two gate tiles side by side (`ip- ip-` or `m-- m--`).
- **Castle-interior houses (`iv-`):** Inside stone castle floor (`i--`), `field_native.go` (`nativeSites`) automatically renders `iv-` using the 4 grey-tiled urban townhouse tiles (`city_house_0..3`, flagstone yard + clay-tile roofs + plaster walls + awning/well, built in `assets_candidate/tools/gen_pixel_kit.py`). Place 3–4 well-spaced `iv-` cells flanking a clean paved avenue (`l--`) and main hall (`io-`).

## 4. Natural Mountains & Terrain Density

- **Never build hollow `h--` cliff boxes:** `h--` is a vertical cliff wall; wrapping `n--` in a square ring of `h--` looks like a bizarre hollow fence-box. Build mountains as an organic, asymmetrical **solid `n--` massif** tapered outward with **rolling foothills (`u--`)**, **pine groves (`gt-`)**, and **rocky scree (`d-r`)**.
- **No bare green lawns, blocky rectangles, or ruler-straight rivers:** Never carve mountains, rivers, forests, or roads into rigid rectangular blocks. Break up open grass with organically curving riverbanks (`w--` + shallow `s--` + marsh `g-w`), asymmetric mountain spurs (`n--` → `u--`/`U--` → `gt-`), forest clusters (`gt-`), and gently curving roads (`l--`).
- **Check class terrain modifiers (`assets/data/terrain.json`) before choosing ground tiles:** Cavalry suffers `Factor 0.9 / Cost 2` on wasteland (`d--`) but gets `Factor 1.05 / Cost 1` on grass (`g--`) and `Factor 1.1 / Cost 1` on camp tiles (`lk-`). Never blindly pave military camp interiors with `d--` wasteland (which penalizes friendly cavalry inside their own camp); use grass (`g--`) + road (`l--`) inside camps, and place `lk-` slightly inside defensive camp gates when defenders need a strong hold point.

## 5. Villages (`gv-`) & Military Camps (`lk-` / `dk-`) Discipline

- **Never clump villages or camps:** Do not place 2+ `gv-` or 2+ `lk-` tiles directly adjacent to each other.
  - **Suburban villages (`gv-`):** Keep sparse — at most 1–2 single unclustered `gv-` tiles across the countryside (e.g., 1 ferry village, 1 named village like 신씨 마을).
  - **Military camps (`lk-` / `dk-`):** Every camp must belong to an actual garrison or checkpoint with a clear narrative reason. Use **1 single `lk-`** inside each palisaded compound (`gz-` perimeter with an open `l--` road gate, never placing `gz-` on spawn tiles or map edges). Delete any unguarded/unexplained stray camp.

## 6. Build, Validate, and 1x Full-Map Visual Capture

1. **Generate map JSON** from `ver5/`:
   ```bash
   python3 tools/mapgen/mapgen.py tools/mapgen/layouts/hero/mapNN.txt assets/scenario/hero/maps/mapNN.json
   ```
   (If adding decorative boats or props in `"Props"`, inject them into `mapNN.json` after `mapgen.py`, and assert every `Allies`, `Party`, `Enemies`, and event `Spawns` coordinate in `stageNN.json` is walkable and not `w/c/m/n/h` or `z`.)
2. **Capture the full map at exact 1x scale (`1:1` unit pixels) with deployed units:**
   ```bash
   caffeinate -d -i go run ./cmd/_uidemo-vm -ui battlecanvas -stage BNN -frames 5
   ```
   Open `ver5/reports/uidemo/battlecanvas/BNN.png` with `read_file` and check:
   - Whole diamond fits with crisp 1-tile walls and zero edge extrusion/phantom fences.
   - Distinct geography, natural mountain silhouette, single gates, clean `city_house` castle interior.
   - No clumped villages/camps, no unexplained camps, and clear ally arrival path (boats or approach road).
3. **Verify stage rules & balance:**
   ```bash
   go run ./cmd/_facecheck BNN
   go run ./cmd/_balance -stage BNN -player ai -seeds 5 -listen
   go test ./internal/content/... ./internal/scenes/... ./internal/duel/...
   ```
4. Copy verified 1x captures to `result/YYYYMMDD/<task>/` and log changes in `ver5/docs/history.md`.
