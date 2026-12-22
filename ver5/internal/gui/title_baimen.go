package gui

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"math/rand/v2"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"srpg/internal/scenemap"
)

const (
	titleBaimenFrames = 180 // 3 seconds at 60fps
	baimenCanvasW     = 450
	baimenCanvasH     = 300
)

// titleBaimen renders "백문루의 비" live at native 1x pixel art using the game's
// real rampart tiles (floor_rampart, rwall, rrim crenelations), flooded city tiles
// (automatic flood water + sunken buildings + waterlines), baimen_tower, brazier,
// and Lu Bu holding his upright 35px Sky Piercer in the rain.
type titleBaimenState struct {
	field      *Field
	canvas     *ebiten.Image
	mist       *ebiten.Image
	lubuStill  Sprite
	lubuWind   Sprite
	ox, oy     float64 // camera origin so (ox, oy) maps to (0, 0) on the 450x300 native canvas
	lubuX      float64 // Lu Bu anchor in native canvas coordinates
	lubuY      float64
	eavesBaseX float64 // tower eaves start in native canvas coordinates
	eavesBaseY float64
}

func (g *Game) newTitleBaimen() *titleBaimenState {
	const (
		origU, origV = -22, -26
		gridW, gridH = 72, 48
	)
	ground := make([]string, gridH)
	height := make([]string, gridH)
	for row := range gridH {
		v := origV + row
		if v >= 0 && v <= 7 {
			ground[row] = strings.Repeat("Q", gridW)
			height[row] = strings.Repeat("3", gridW)
		} else {
			ground[row] = strings.Repeat("F", gridW)
			height[row] = strings.Repeat("0", gridW)
		}
	}

	// Place flooded city buildings/stalls/willows in the NE lower city (v < 0)
	// and baimen_tower + brazier on the elevated rampart (v in 0..7).
	m := &scenemap.Map{
		ID:     "S_title_baimen_live",
		Name:   "백문루의 비",
		Format: 2,
		Size:   [2]int{12, 6},
		Origin: [2]int{origU, origV},
		Ground: ground,
		Height: height,
		Objects: []scenemap.Object{
			// Rampart structures (elevated at height 3, lift = 120)
			{Name: "baimen_tower", U: 4, V: 3, DX: -8, DY: 0},
			{Name: "brazier", U: 10, V: 6, DX: -2, DY: -2},
			// Flooded city below to the NE (v < 0, automatically sunk into flood water)
			{Name: "house_tile", U: 0, V: -14},
			{Name: "house_tile_x", U: 7, V: -17},
			{Name: "house_thatch", U: 13, V: -18},
			{Name: "house_tile", U: 3, V: -11},
			{Name: "market_stall_cloth", U: 7, V: -12},
			{Name: "market_stall", U: 11, V: -11},
			{Name: "stree_willow", U: 16, V: -14},
			{Name: "grain_cart", U: 12, V: -8},
			{Name: "stree_willow", U: 16, V: -8},
			{Name: "market_stall_jar", U: 19, V: -8},
		},
	}

	art := sceneMapArt(m)
	f := NewField(g.assets, art)

	// Center camera so baimen_tower is on the upper-left, Lu Bu is center-left
	// looking NE over the real brick crenelations (rrim_ne), and flooded stalls
	// fill the upper-right while leaving room on the right for the title menu.
	// Small tile (u, v) on rampart (height 3, lift 120) maps to:
	//   wx = (u - v) * 16, wy = (u + v + 1) * 8 - 120
	// Lu Bu stands at small tile (12.5, 1.8) -> game cell (6.25, 0.9).
	luU, luV := 6.25, 0.9
	lux, luy := f.Center(luU, luV)
	luy -= f.groundLift(luU, luV)

	// Place Lu Bu at native canvas (194, 150) to balance the flooded city above and stone wall below.
	ox := math.Round(lux - 194)
	oy := math.Round(luy - 150)

	// Tower eaves reference in native canvas coordinates (tower at small tile 4,3 lift 120).
	tx, ty := f.Center(2.0, 1.5)
	ty -= f.groundLift(2.0, 1.5)

	still, wind := g.buildBaimenLubuSprites()

	// Soft mist sheet drifting over the flooded lower city (NE side above the rampart).
	mistImg := image.NewRGBA(image.Rect(0, 0, baimenCanvasW, baimenCanvasH))
	for x := range baimenCanvasW {
		// Rampart NE crenelation line runs along dy = dx/2.
		bank := 64 + float64(x)/2 + 5*math.Sin(float64(x)/26)
		for y := 0; y < baimenCanvasH && float64(y) < bank+36; y++ {
			drift := float64(y) + 4*math.Sin(float64(x)/31) + 2*math.Cos(float64(x)/13)
			near := math.Exp(-math.Pow((float64(y)-bank)/30, 2))
			wisps := (1 + math.Cos(drift/4+math.Cos(float64(x)/40))) / 2
			a := int(12 + 18*wisps + near*(58+32*wisps))
			if a > 255 {
				a = 255
			}
			af := float64(a) / 255
			i := mistImg.PixOffset(x, y)
			mistImg.Pix[i] = uint8(math.Round(210 * af))
			mistImg.Pix[i+1] = uint8(math.Round(228 * af))
			mistImg.Pix[i+2] = uint8(math.Round(229 * af))
			mistImg.Pix[i+3] = uint8(a)
		}
	}

	return &titleBaimenState{
		field:      f,
		canvas:     ebiten.NewImage(baimenCanvasW, baimenCanvasH),
		mist:       ebiten.NewImageFromImage(mistImg),
		lubuStill:  still,
		lubuWind:   wind,
		ox:         ox,
		oy:         oy,
		lubuX:      lux - ox,
		lubuY:      luy - oy,
		eavesBaseX: tx - ox - 36,
		eavesBaseY: ty - oy + 14,
	}
}

func (b *titleBaimenState) dispose() {
	if b == nil {
		return
	}
	if b.field != nil {
		b.field.dispose()
		b.field = nil
	}
	if b.canvas != nil {
		b.canvas.Deallocate()
		b.canvas = nil
	}
	if b.mist != nil {
		b.mist.Deallocate()
		b.mist = nil
	}
	if b.lubuStill.Image != nil {
		b.lubuStill.Image.Deallocate()
		b.lubuStill.Image = nil
	}
	if b.lubuWind.Image != nil {
		b.lubuWind.Image.Deallocate()
		b.lubuWind.Image = nil
	}
}

// buildBaimenLubuSprites constructs Lu Bu's NE standing pose with his upright 35px
// Sky Piercer halberd (and a wind-fluttered plume frame) directly from the loaded
// lubu_foot_halberd and lubu sheets in CPU memory.
func (g *Game) buildBaimenLubuSprites() (Sprite, Sprite) {
	footSheet := g.assets.Lib.Sheet(g.reel.reel.Baimen.Foot)
	mountSheet := g.assets.Lib.Sheet(g.reel.reel.Baimen.Mount)
	if footSheet == nil {
		return Sprite{}, Sprite{}
	}
	footRGBA := footSheet.Render(nil)
	neRow := slices.Index(footSheet.Rows, "NE")
	if neRow < 0 {
		neRow = 0
	}
	col := footSheet.Animations["idle"].FirstColumn
	cw, ch := footSheet.Cell[0], footSheet.Cell[1]
	actor := image.NewRGBA(image.Rect(0, 0, cw, ch))
	draw.Draw(actor, actor.Bounds(), footRGBA, image.Pt(col*cw, neRow*ch), draw.Src)

	// Remove the diagonal blade behind the plumes, restoring their black contour.
	ends := []int{34, 34, 34, 34, 34, 38, 39, 40, 41, 42, 43, 43, 43, 43, 42}
	for row, end := range ends {
		if row >= ch {
			break
		}
		for x := end + 1; x < min(52, cw); x++ {
			actor.SetRGBA(x, row, color.RGBA{})
		}
		if row >= 6 && row <= 12 && end < cw {
			actor.SetRGBA(end, row, color.RGBA{0, 0, 0, 255})
		}
	}

	pose := image.NewRGBA(image.Rect(0, 0, 80, 72))
	draw.Draw(pose, image.Rect(0, 16, cw, 16+ch), actor, image.Point{}, draw.Over)

	// Upright 35px halberd shaft (matching approved baimen-short).
	for y := 30; y <= 55; y++ {
		pose.SetRGBA(48, y, color.RGBA{0, 0, 0, 255})
		pose.SetRGBA(49, y, color.RGBA{0, 0, 0, 255})
		pose.SetRGBA(50, y, color.RGBA{0, 0, 0, 255})
	}
	for y := 31; y <= 54; y++ {
		pose.SetRGBA(49, y, color.RGBA{0x66, 0x38, 0x20, 255})
	}

	if mountSheet != nil {
		mountRGBA := mountSheet.Render(nil)
		// Tassel / collar pixels (56..58, 10..15) -> (48..50, 29..34).
		for j := 10; j < 16; j++ {
			for i := 56; i < 59; i++ {
				if c := mountRGBA.RGBAAt(i, j); c.A > 0 {
					pose.SetRGBA(i-8, j+19, c)
				}
			}
		}
		for _, i := range []int{46, 47, 51} {
			pose.SetRGBA(i, 29, color.RGBA{0, 0, 0, 255})
		}
		// Crescent halberd blade (51..62, 2..9) -> (43..54, 21..28).
		for v := range 8 {
			for u := range 12 {
				if c := mountRGBA.RGBAAt(51+u, 2+v); c.A > 0 {
					pose.SetRGBA(43+u, 21+v, c)
				}
			}
		}
	}
	// Restore Lu Bu's gauntlet gripping the shaft.
	for y := 27; y < 31; y++ {
		for x := 46; x < 51; x++ {
			if c := actor.RGBAAt(x, y); c.A > 0 {
				pose.SetRGBA(x, y+16, c)
			}
		}
	}

	// Wind-fluttered plume frame: shift the plume tips 1px left.
	wind := image.NewRGBA(pose.Bounds())
	copy(wind.Pix, pose.Pix)
	for y := 21; y < 24; y++ {
		for x := 33; x < 40; x++ {
			wind.SetRGBA(x, y, color.RGBA{})
		}
	}
	for y := 21; y < 24; y++ {
		for x := 33; x < 40; x++ {
			wind.SetRGBA(x-1, y, pose.RGBAAt(x, y))
		}
	}

	px := float64(footSheet.Pivot[0])
	py := float64(footSheet.Pivot[1] + 16)
	return Sprite{ebiten.NewImageFromImage(pose), px, py}, Sprite{ebiten.NewImageFromImage(wind), px, py}
}

func (b *titleBaimenState) draw(dst *ebiten.Image, g *Game, sec float64) {
	if b == nil || b.field == nil {
		return
	}
	tick := int(math.Round(sec*60)) % titleBaimenFrames
	if tick < 0 {
		tick += titleBaimenFrames
	}
	step := tick / 5 // 36 rain/plume steps over 3 seconds (12fps cadence)

	// Render the real tile-based rampart, crenelations, tower, brazier, and flooded city.
	// Synchronize flood water animation cleanly across the 3-second loop.
	ms := float64(tick) * float64(floodFrames*floodFrameMS) / titleBaimenFrames
	b.field.prepareRender(1, b.ox, b.oy, baimenCanvasW, baimenCanvasH)
	b.field.DrawBounds = image.Rect(int(b.ox)-64, int(b.oy)-96, int(b.ox)+baimenCanvasW+64, int(b.oy)+baimenCanvasH+96)
	b.field.Draw(ms, nil, nil)

	b.canvas.Clear()
	b.canvas.DrawImage(b.field.Canvas, nil)

	// Cool stormy blue-slate atmosphere over the scene.
	fillDeviceRect(b.canvas, 0, 0, baimenCanvasW, baimenCanvasH, color.NRGBA{28, 56, 82, 86})

	// Drifting mist over the flooded lower city (NE side).
	b.canvas.DrawImage(b.mist, nil)

	// Expanding rain ripples on the flooded city water (upper-right NE of rampart).
	rng := rand.New(rand.NewPCG(1621, 9))
	for range 46 {
		rx := 135 + rng.IntN(315)
		ry := 6 + rng.IntN(max(1, rx/2-2))
		rad := (rng.IntN(12) + step) % 12
		if rad >= 2 {
			drawNativeEllipseRing(b.canvas, float64(rx), float64(ry), float64(rad), float64(rad)/3, color.NRGBA{216, 232, 244, uint8(max(0, 110-9*rad))})
		}
	}

	// Ground shadow + Lu Bu standing on the rampart with fluttering plumes.
	drawNativeEllipseFill(b.canvas, b.lubuX, b.lubuY, 13, 4, color.NRGBA{8, 12, 25, 125})
	sp := b.lubuStill
	switch step % 18 {
	case 2, 3, 4, 5, 11, 12:
		sp = b.lubuWind
	}
	drawNativeSprite(b.canvas, sp, b.lubuX, b.lubuY, 1)

	// Roof eaves water drips from baimen_tower.
	for i := range 6 {
		ax := b.eavesBaseX + float64(i*18)
		ay := b.eavesBaseY - float64(i*9)
		drop := float64((step + i*5) % 9)
		drawNativeSlantLine(b.canvas, ax, ay, -1, 6, color.NRGBA{202, 230, 247, 110})
		drawNativeSlantLine(b.canvas, ax-math.Floor(drop/3), ay+7+drop*2, 0, 3, color.NRGBA{202, 230, 247, 165})
	}

	// Crisp 1x slanted rain streaks across the whole frame.
	rainRng := rand.New(rand.NewPCG(1621, 77))
	for range 900 {
		sx := rainRng.IntN(baimenCanvasW)
		sy := rainRng.IntN(baimenCanvasH)
		length := 3 + rainRng.IntN(11)
		age := (step + rainRng.IntN(18)) % 18
		rx := ((sx-5*age)%baimenCanvasW + baimenCanvasW) % baimenCanvasW
		ry := (sy + 17*age) % baimenCanvasH
		alpha := (24 + rainRng.IntN(80)) * min(3, min(age, 18-age)) / 3
		drawNativeSlantLine(b.canvas, float64(rx), float64(ry), -float64(length/3), float64(length), color.NRGBA{207, 234, 255, uint8(alpha)})
	}

	drawTitleCanvas(dst, b.canvas, titleCanvasSpec{
		focusX:        b.lubuX,
		portraitScale: 1.32,
		portraitYMode: 1,
		portraitY:     -0.28,
	})
}

func drawNativeSlantLine(dst *ebiten.Image, x, y, dx, dy float64, c color.NRGBA) {
	if c.A == 0 {
		return
	}
	steps := int(max(math.Abs(dx), math.Abs(dy)))
	if steps < 1 {
		steps = 1
	}
	for i := 0; i <= steps; i++ {
		q := float64(i) / float64(steps)
		fillDeviceRect(dst, math.Round(x+dx*q), math.Round(y+dy*q), 1, 1, c)
	}
}

func drawNativeEllipseFill(dst *ebiten.Image, cx, cy, rx, ry float64, c color.NRGBA) {
	if rx <= 0 || ry <= 0 || c.A == 0 {
		return
	}
	for dy := -int(ry); dy <= int(ry); dy++ {
		span := math.Floor(rx * math.Sqrt(max(0, 1-float64(dy*dy)/(ry*ry))))
		fillDeviceRect(dst, math.Round(cx-span), math.Round(cy)+float64(dy), 2*span+1, 1, c)
	}
}

func drawNativeEllipseRing(dst *ebiten.Image, cx, cy, rx, ry float64, c color.NRGBA) {
	if rx <= 0 || ry <= 0 || c.A == 0 {
		return
	}
	n := max(12, int(rx*4))
	for i := range n {
		a := 2 * math.Pi * float64(i) / float64(n)
		px := math.Round(cx + rx*math.Cos(a))
		py := math.Round(cy + ry*math.Sin(a))
		fillDeviceRect(dst, px, py, 1, 1, c)
	}
}
