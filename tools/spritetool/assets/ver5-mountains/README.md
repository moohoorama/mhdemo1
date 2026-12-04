# ver5-mountains

Paintings of the battle map's mountains on flat magenta, drawn with the codex-image skill (2026-12-01):
`sheet1.png` (3 small, 2 big, a low ridge, a forested hill) and `sheet2.png` (4 small, 2 big, a low foothill, a
big one with a cliff). `ver5/tools/mountains/build_mountains.py` cuts them apart, snaps them to the battle map's
rock, grass and pine colours and shrinks them to game dots: `ver5/assets/graphics/map/mountains.png` and `.json`.

To add pieces, paint another sheet in the same style (pass an existing sheet as the reference image; ask for
pieces well apart on #FF00FF, light from the upper left, grassy foothills with small pines) and list its pieces in
`SHEETS` of the build script.

`sheet3.png` is the tall cliffs of a pass (3 one-cell crags, 3 massifs), laid on cliff cells (`h`).

`sheet5.png` is four more massifs (2 x 2 cells) and `sheet6.png` two knots of the range (3 x 3 cells, `mtn_h*`).
