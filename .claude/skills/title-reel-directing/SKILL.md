---
name: title-reel-directing
description: Direct multi-cut silent Title Reel sequences (assets/scenes/title/reel.json) with constant-speed forced camera scroll, relative actor speeds, non-disappearing corpses, and crisp 2x 60fps captures. Use when designing, building, or polishing title-screen backdrop reels or silent intro sequences.
---

# Title Reel Directing (Silent Multi-Cut & Forced Scroll)

Use this workflow when designing or updating multi-cut silent Title Reel sequences (`ver5/tools/title_reel/*_sim.py`, `ver5/tools/title_reel/build.py`, `ver5/assets/scenes/title/reel.json`) that tell a story without dialogue boxes — only movement, relative scroll speed, choreography, and emotion bubbles (`…`, `!`, `!!`).

## 1. Prototype the Forced-Scroll Composition First (Python Vector MP4)

Before creating maps or sprites for a multi-cut forced-scroll sequence:
1. Write a lightweight Python (PIL + `ffmpeg`) 2D isometric vector preview (`30fps`, `-g 30` 1-second keyframes) showing the circular vignette and the right-hand title menu zone.
2. Verify **relative speeds** between the constant-speed camera (`cam#1`, `Follow='cam#1'`, `Ease='line'`) and key actors:
   - **Lead ahead of scroll:** Actor speed > scroll speed puts the actor into the upper-right (NE) of the viewport while the camera keeps gliding behind.
   - **Hold/stutter to center:** Actor stutter-stepping backward (e.g. 1 cell + pause, facing `SW` toward pursuers) lets the constant scroll catch up and center them before they bolt `NE`.
   - **Scroll stops on reveal:** In a confrontation cut, keep scrolling `NE` until only the vanguard of an opposing army fills the `NE` half (leaving the tail off-screen so the army's size feels endless), then stop the camera for the climax.
3. Get user approval on the vector MP4 before building game maps and sprites.

## 2. Engine Pitfalls & Directing Checklist

| Pitfall | Fix / Rule |
|---|---|
| `Exit=True` near a door causes premature translucency/speed-up | Omit `Exit=True` on the doorway walk and pull `s.extra['End']` forward so the cut fades to black right as the actor reaches the threshold. |
| Actors reaching the end of a corridor turn back/reverse before fade-out | Extend the corridor map far past the fade-out distance (`v = -24`), omit `Exit=True`, and give every actor ONE continuous `Via` → `Move` stroke to distant cells (`v = -18..-23`) so nobody reaches the end before `End`. |
| Important character vanishes on death (`Kill=True`) | Add a prone corpse `lie` pose (`tools/unit3d/scene_people.py` + `civ3d.py --poses`) and use `Strike` with `React='hit'` (no `Kill=True`) followed by `Pose='lie', Hold=True` so the corpse stays on the ground. |
| Bystanders stare blankly while one character flees | Keep background soldiers & enemies actively exchanging blows (`React='hit'`, staggered timers) all the way to `End`, routing reinforcements with `Via` waypoints so nobody walks over fighters or corpses. |
| White block oval appears on melee hits | Always set `React='hit'` on hits (`scene_strike.go` spawns battle `"slash"` for `hit` and `"block"` oval for `block`). |
| Dismounting in front of the horse looks awkward | Place the dismounted actor **beside** the horse (`[u±1, v]`, e.g. `[8, 7]` beside `[9, 7]`), keeping flanking units clear of that cell, then walk toward the target. |
| Climax fades out too abruptly | After staggered shock bubbles (`!` randomized within `0.5s`, e.g. `rnd.uniform(0.03, 0.47)`), hold the final tableau for **~3 seconds** (`End` = last bubble + `3.0s`) before fading out. |
| Visual break between consecutive cuts | Match the background across cuts (e.g. show Cut B's crimson-carpeted palace garden behind Cut A's palace wall, and extend Cut B's `pwall_u` past both vignette edges so it never cuts off). |
| Ground fires (`bigfire`) in non-burning interiors/palaces | Use `lantern` props for calm night illumination; reserve `bigfire` / `Glow='fire_nw'` for actual fires/raids. |

## 3. Build, Verify & Capture (2× 60fps Pixel-Perfect)

1. Validate all shots (0 problems required):
   ```sh
   cd ver5 && python3 tools/title_reel/build.py
   ```
2. Check `ver5/assets/scenes/title/unlock.json` so all cuts in a multi-cut sequence share the same unlock waypoint (or are omitted if meant to show on a fresh title screen). `cmd/_uidemo-vm -ui titlereel -node <first_cut>` clears `r.unlock` automatically so all follow-up cuts play sequentially during capture.
3. Capture at 60fps (`-crf 10`) and transcode for **instant browser/mobile pseudo-streaming** (`1920×1276` nearest-neighbor, H.264 `main` level 4.1, `-movflags +faststart`, 1-second keyframes `-g 60`, bitrate capped at `2.5 Mbps` so files stay ~5–10 MB and start playing immediately without buffering):
   ```sh
   cd ver5 && caffeinate -d -i go run ./cmd/_uidemo-vm -ui titlereel -node <id> -frames <N> -crf 10 -mp4 <tmp_1x.mp4>
   ffmpeg -y -loglevel error -i <tmp_1x.mp4> -vf "scale=1920:1276:flags=neighbor" -c:v libx264 -profile:v main -level 4.1 -preset fast -r 60 -g 60 -crf 23 -maxrate 2500k -bufsize 5000k -pix_fmt yuv420p -movflags +faststart <out_stream.mp4>
   rm -f <tmp_1x.mp4>
   ```
4. Extract key frames across every cut with `ffmpeg` and visually inspect them before reporting.
