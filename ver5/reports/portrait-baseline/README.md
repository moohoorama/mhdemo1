# Landscape regression baseline for portrait-mode work

`capture.sh` plays 15 `_uidemo-vm` demos at three screen sizes and saves PNG frames under
`<root>/<size-tag>/<demo>/frame-NNNN.png` (45 demo runs, 156 frames; a full run takes 9 to 14 minutes). `compare.py` checks a new
capture against this baseline pixel by pixel.

Run both from `ver5/`.

    reports/portrait-baseline/capture.sh [output-root] [demo-name...]   # default root: reports/portrait-baseline
    python3 reports/portrait-baseline/compare.py [--tol N] <baseline_dir> <new_dir> <diff_out_dir>

Re-check after a stage:

    reports/portrait-baseline/capture.sh reports/portrait-after/stage1
    python3 reports/portrait-baseline/compare.py --tol 2 --max-frac 0.001 reports/portrait-baseline reports/portrait-after/stage1 reports/portrait-after/stage1-diff

`compare.py` prints same / DIFF / MISSING / SIZE / EXTRA per PNG, writes red-on-dim diff images for
differing files, and exits 1 on any difference.

## Sizes (tag: `-size` / `-uiscale`)

- `desktop`: 1280x850 / default
- `phone130`: 2400x1080 / 130
- `phone160`: 2400x1080 / 160

## Demos and frames

| demo | flags | saved frames |
|---|---|---|
| uiscale (opening, battle HUD, command menu) | `-stage B03`, 760 frames | 260,380,480,720 |
| popups (title, settings, unit list, load, menu, objective, trait modal, sortie prep) | 560 | 30,90,180,240,300,360,420,540 |
| deploy | `-stage B03`, 180 | 20,100,175 |
| deploy-deputy (deputy window, sheet/table views) | `-stage B10`, 230 | 70,100,220 |
| duel | 420 | 60,200,350 |
| dialogue | 400 | 60,150,300 |
| explore | 600 | 100,300,590 |
| scenenode | `-stage c25-e04,c25-e05`, 600 | 60,300,590 |
| hudpanel (minimap, log, unit list, roster window, detail) | `-stage B03`, 900 | 20,100,190,280,480,600 |
| menu (command menu, skill list) | `-stage B03`, 240 | 60,115,190 |
| forecast (attack forecast) | `-stage B03`, 30 | 20 |
| party (party window) | 360 | 160,220,280,340 |
| officercards (열전/장비 cards) | `-node c10-battle`, 90 | 20,40,60,80 |
| equip (equipment window) | 340 | 100,160,330 |
| settings | 60 | 50 |

`-stage` is needed because the default stage crashes some demos on load: the first stage fails
`menu`/`uiscale` with `CorruptSave: unit zhangshiping shares (7,6)` (demo `pair()` drops an enemy
onto an ally), and `deploy-deputy` panics on B03 (fewer than 4 cards). B03 and B10 work.

## Determinism

- The title screen prints the executable's mtime and git HEAD. `capture.sh` pins them with
  `GOFLAGS=-ldflags=-X ...BuildTime/BuildRef`, so commits and clock do not change captures.
- The renderer is not bit-stable run to run: two runs of the same code differ in a few hundred
  pixels per frame by +-1 or +-2 per channel (most likely GPU blending), and a few frames at phone
  sizes also have a thin 1-2 px line or a glyph-sized patch that differs more (popups 30/90/240,
  deploy-deputy 70, scenenode 60/300, forecast, settings; at most 0.08% of a frame).
  Strict `compare.py` (tol 0) reports 119 of 156 frames different between two runs; with
  `--tol 2 --max-frac 0.001` a second run is 0 different (verified against this baseline).
  Diff images of anything that fails the gate are written for inspection.
- Nothing was excluded from the list; every demo in it is reproducible within that gate.
