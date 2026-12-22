package gui

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/colorm"
	"srpg/internal/content"
	"srpg/internal/mapedit"
)

const (
	titleXuzhouFrames = 600 // 10 seconds at 60fps (120 steps x 5 ticks)
	xuzhouW           = 816
	xuzhouH           = 544
	millW             = 224
	millH             = 176
)

type xuzhouProp struct {
	name string
	x, y int
	dir  string // non-empty for fallen commoner prone sprites
}

// titleXuzhouState renders "서주 불탄 마을" live at native 1x pixel art using the
// game's real river/broken-bridge map tiles, burnt Zhongyuan buildings, dead trees,
// fallen villagers, live rotating waterwheel mill, flames, smoke, and embers.
type titleXuzhouState struct {
	field      *Field
	canvas     *ebiten.Image
	propsLayer *ebiten.Image
	vignette   *ebiten.Image
	millImg    *ebiten.Image
	ox, oy     float64

	// Cached static mill house + axle Z-buffer so each frame only rasterizes the rotating wheel.
	baseBuf    []byte
	baseDepth  []float32
	workBuf    []byte
	workDepth  []float32
	outBuf     []byte
	lastStep   int
	loop       bool // the wheel without its odd boards and with splashes in step, so an eighth of a turn repeats (the scene prop)
}

var xuzhouFires = [][3]int{
	{53, 7, 3}, {204, 9, 1}, {531, 78, 4}, {573, 85, 1}, {756, 219, 4},
	{661, 281, 2}, {23, 275, 3}, {72, 456, 5}, {436, 503, 2}, {214, 522, 2},
	{786, 62, 2}, {397, 3, 1}, {118, 472, 1}, {814, 323, 2},
}

func (g *Game) newTitleXuzhou() *titleXuzhouState {
	// Build the Xuzhou river + broken bridge + dirt/grass terrain using map03 grass tint.
	doc := &mapedit.Document{
		Version: 2,
		Grass:   &content.GrassTint{Hue: 14, Sat: 1.3, Val: 0.86},
		Play:    content.MapRect{X: 0, Y: 0, W: 32, H: 32},
		Visual:  content.MapRect{X: -4, Y: -4, W: 40, H: 40},
		Cells:   make(map[string]string, 40*40),
	}
	topYard := [8]int{4, 5, 5, 6, 6, 5, 4, 4}
	botYard := [8]int{5, 4, 4, 5, 5, 5, 5, 5}
	for u := -4; u < 36; u++ {
		for v := -4; v < 36; v++ {
			bank := v - 16
			if bank < 0 {
				bank = -bank
			}
			du := u - 16
			if du < 0 {
				du = -du
			}
			um := ((u % 8) + 8) % 8
			thr := botYard[um]
			if v < 16 {
				thr = topYard[um]
			}
			yard := bank >= thr
			switch {
			case bank <= 1 && u == 16:
				doc.Cells[fmt.Sprintf("%d,%d", u, v)] = "wb-"
			case bank <= 1:
				doc.Cells[fmt.Sprintf("%d,%d", u, v)] = "w--"
			case du <= 1 || yard || u == 10:
				doc.Cells[fmt.Sprintf("%d,%d", u, v)] = "d--"
			default:
				doc.Cells[fmt.Sprintf("%d,%d", u, v)] = "g--"
			}
		}
	}
	art := artFromDocument(doc, g.S.Data)
	f := NewField(g.assets, art)
	f.SetLooks(map[image.Point]string{image.Pt(16, 16): "broken"})
	cx, cy := f.Center(16, 16)

	s := &titleXuzhouState{
		field:      f,
		canvas:     ebiten.NewImage(xuzhouW, xuzhouH),
		propsLayer: ebiten.NewImage(xuzhouW, xuzhouH),
		millImg:    ebiten.NewImage(millW, millH),
		ox:         420 - cx,
		oy:         316 - cy,
		baseBuf:    make([]byte, millW*millH*4),
		baseDepth:  make([]float32, millW*millH),
		workBuf:    make([]byte, millW*millH*4),
		workDepth:  make([]float32, millW*millH),
		outBuf:     make([]byte, millW*millH*4),
		lastStep:   -1,
	}

	s.buildPropsLayer(g)
	s.buildVignette()
	s.buildMillBase()
	return s
}

func (s *titleXuzhouState) dispose() {
	if s == nil {
		return
	}
	if s.field != nil {
		s.field.dispose()
		s.field = nil
	}
	for _, img := range []*ebiten.Image{s.canvas, s.propsLayer, s.vignette, s.millImg} {
		if img != nil {
			img.Deallocate()
		}
	}
	s.canvas, s.propsLayer, s.vignette, s.millImg = nil, nil, nil, nil
}

func (s *titleXuzhouState) buildPropsLayer(g *Game) {
	var list []xuzhouProp
	add := func(name string, x, y int) { list = append(list, xuzhouProp{name: name, x: x, y: y}) }

	houses := []struct {
		x, y int
		kind string
	}{
		{68, 27, "cottage_1"}, {199, 20, "cottage_4"}, {397, 17, "cottage_3"},
		{541, 91, "tavern"}, {702, 22, "cottage_1"}, {813, 84, "cottage_3"},
		{751, 232, "shop"}, {651, 294, "cottage_2"}, {820, 343, "cottage_4"},
		{24, 286, "cottage_2"}, {74, 471, "shop"}, {195, 539, "cottage_3"},
		{458, 521, "tavern"}, {662, 547, "cottage_1"}, {-33, 393, "cottage_1"},
	}
	for _, h := range houses {
		add("zhongyuan_"+h.kind+"_burnt", h.x, h.y)
	}
	for _, p := range [][2]int{
		{133, 42}, {457, 80}, {627, 133}, {763, 144}, {552, 213},
		{800, 380}, {52, 357}, {129, 473}, {582, 525}, {6, 513},
	} {
		add("stree_dead", p[0], p[1])
	}
	for _, p := range [][2]int{
		{-3, 31}, {29, 47}, {61, 63}, {125, 95}, {157, 111}, {189, 127},
		{482, 139}, {514, 155}, {578, 187}, {667, 101}, {699, 117}, {731, 133},
		{16, 354}, {48, 370}, {80, 386}, {336, 428}, {368, 444}, {400, 460}, {498, 509},
	} {
		add("fence_05", p[0], p[1])
	}
	for _, p := range [][2]int{
		{123, 438}, {155, 422}, {544, 286}, {576, 270}, {713, 79}, {745, 63},
		{714, 312}, {746, 296}, {778, 280}, {134, 311}, {166, 295},
	} {
		add("fence_10", p[0], p[1])
	}
	for _, p := range []struct {
		k    string
		x, y int
	}{
		{"well_rubble", 158, 53}, {"grain_sack", 223, 374}, {"water_jar", 385, 164},
		{"water_bucket", 408, 167}, {"grain_sack", 181, 355}, {"broken_spear", 389, 383},
		{"wine_jar", 614, 206}, {"water_bucket", 92, 243}, {"grain_sack", 470, 213}, {"water_jar", 100, 409},
	} {
		add(p.k, p.x, p.y)
	}
	dirs := [8]string{"N", "NE", "E", "SE", "S", "SW", "W", "NW"}
	people := []struct {
		who     string
		dirIdx  int
		x, y    int
	}{
		{"commoner_man", 1, 177, 82}, {"commoner_woman", 7, 118, 252},
		{"commoner_elder", 3, 162, 262}, {"commoner_man", 5, 294, 346},
		{"commoner_oldwoman", 1, 352, 385}, {"commoner_man", 3, 459, 242},
		{"commoner_woman", 5, 510, 203}, {"commoner_elder", 7, 608, 240},
		{"commoner_man", 6, 263, 433}, {"commoner_woman", 1, 110, 346},
		{"commoner_man", 4, 629, 110},
	}
	for _, pe := range people {
		list = append(list, xuzhouProp{name: pe.who, x: pe.x, y: pe.y, dir: dirs[pe.dirIdx]})
	}

	// Ground shadows painted onto a clean 1x RGBA buffer (overturned cart + spilled grain included).
	extraRGBA := image.NewRGBA(image.Rect(0, 0, xuzhouW, xuzhouH))
	cc := &coalCanvas{extraRGBA}
	for _, p := range list {
		if p.dir != "" {
			cc.oval(float64(p.x+3), float64(p.y-3), 15, 4, hexColor("#34222a"), 0.48)
			continue
		}
		if pr, ok := g.assets.Props[p.name]; ok && pr.Shadow.Image != nil {
			continue // GPU shadow drawn below
		}
		switch {
		case len(p.name) >= 5 && p.name[:5] == "fence":
			cc.line(float64(p.x-10), float64(p.y-6), float64(p.x+23), float64(p.y+11), hexColor("#3e2e2c"), 0.45)
		case p.name == "stree_dead":
			for j := range 3 {
				cc.line(float64(p.x), float64(p.y+j), float64(p.x+38), float64(p.y+18+j), hexColor("#392a29"), 0.34)
			}
		default:
			cc.oval(float64(p.x+3), float64(p.y), 8, 3, hexColor("#312629"), 0.35)
		}
	}
	// Overturned wooden handcart + spilled grain.
	paintXuzhouCart(cc)
	rng := newCoalRNG(12)
	g1, g2 := hexColor("#e6c683"), hexColor("#94623d")
	for range 80 {
		col := g2
		if rng.next(2) == 1 {
			col = g1
		}
		cc.pix(float64(222+rng.next(42)), float64(374+rng.next(15)), col, 1)
	}
	extraImg := ebiten.NewImageFromImage(extraRGBA)

	// Draw GPU prop shadows first, then CPU shadows/cart, then Y-sorted props & fallen villagers.
	s.propsLayer.Clear()
	for _, p := range list {
		if p.dir != "" {
			continue
		}
		if pr, ok := g.assets.Props[p.name]; ok && pr.Shadow.Image != nil {
			drawNativeSprite(s.propsLayer, pr.Shadow, float64(p.x), float64(p.y), 0.45)
		}
	}
	s.propsLayer.DrawImage(extraImg, nil)
	extraImg.Deallocate()

	slices.SortStableFunc(list, func(a, b xuzhouProp) int {
		if a.y < b.y {
			return -1
		}
		if a.y > b.y {
			return 1
		}
		return 0
	})
	for _, p := range list {
		if p.dir != "" {
			if art := g.assets.Lib.Art(p.name, nil); art != nil {
				img := art.Frame(p.dir, "prone", 0)
				drawNativeSprite(s.propsLayer, Sprite{img, art.Pivot[0], art.Pivot[1]}, float64(p.x), float64(p.y), 1)
			}
			continue
		}
		if pr, ok := g.assets.Props[p.name]; ok {
			drawNativeSprite(s.propsLayer, pr.Sprite, float64(p.x), float64(p.y), 1)
		}
	}
}

func paintXuzhouCart(cc *coalCanvas) {
	x, y := 215.0, 350.0
	cc.oval(x+4, y+4, 28, 7, hexColor("#432c27"), 0.39)
	plankCols := [3]color.RGBA{hexColor("#b67a43"), hexColor("#693b26"), hexColor("#351c18")}
	for i := range 6 {
		u := x - 16 + float64(i*3)
		v := y + 2 + float64(i)
		for j := range 3 {
			cc.line(u, v+float64(j), u+24, v-12+float64(j), plankCols[j], 1)
		}
	}
	shaftCols := [3]color.RGBA{hexColor("#b27747"), hexColor("#502d1d"), hexColor("#2e1c16")}
	for _, i := range [2]float64{0, 14} {
		for j := range 3 {
			cc.line(x+i-9, y+5+float64(j), x+i-35, y+18+float64(j), shaftCols[j], 1)
		}
	}
	rimCols := [3]color.RGBA{hexColor("#191622"), hexColor("#97552f"), hexColor("#472119")}
	for _, w := range [2][3]float64{{221, 349, 8}, {251, 365, 5}} {
		u, v, b := w[0], w[1], w[2]
		cc.oval(u, v+4, 9, 4, hexColor("#312421"), 0.44)
		for j := range 8 {
			a := float64(j) * math.Pi / 4
			cc.line(u, v, u+8*math.Cos(a), v+b*math.Sin(a), hexColor("#431f14"), 1)
		}
		for i := range 160 {
			a := float64(i) * math.Pi / 80
			for r := range 3 {
				cc.pix(u+(9-float64(r))*math.Cos(a), v+(b-float64(r))*math.Sin(a), rimCols[r], 1)
			}
		}
		cc.oval(u, v, 2, 2, hexColor("#2a1c19"), 1)
		cc.pix(u, v, hexColor("#dcad66"), 1)
	}
}

func (s *titleXuzhouState) buildVignette() {
	img := image.NewRGBA(image.Rect(0, 0, xuzhouW, xuzhouH))
	for y := range xuzhouH {
		for x := range xuzhouW {
			dx := float64(x - 361)
			dy := float64(y - 235)
			d := 0.22 * (dx*dx/235000 + dy*dy/135000)
			if d <= 0 {
				continue
			}
			a := min(0.45, d)
			i := img.PixOffset(x, y)
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = 0, 0, 0, uint8(math.Round(a*255))
		}
	}
	s.vignette = ebiten.NewImageFromImage(img)
}

func (s *titleXuzhouState) draw(dst *ebiten.Image, g *Game, sec float64) {
	if s == nil || s.field == nil {
		return
	}
	tick := int(math.Round(sec*60)) % titleXuzhouFrames
	if tick < 0 {
		tick += titleXuzhouFrames
	}
	t := float64(tick) / 5.0 // 0..120 over 10 seconds
	step := int(math.Floor(t)) % 120
	angle := t * 2 * math.Pi / 120

	// 1. Render real animated river/broken-bridge terrain onto canvas with smoky burnt-village grading.
	ms := float64(s.field.A.Animations["water"].MS)
	waterFrame := int(math.Floor(t*1000/(12*ms))) % 8
	s.field.Draw(float64(waterFrame)*ms, nil, nil)

	s.canvas.Clear()
	cop := &colorm.DrawImageOptions{}
	cop.GeoM.Translate(s.ox, s.oy)
	colorm.DrawImage(s.canvas, s.field.Canvas, ashenColor(), cop)

	// 2. Subtle NW->SE flowing current streaks along the river channel.
	for i := range 34 {
		q := math.Mod(float64(i)/34+t*2/120, 1)
		band := float64(82 + (i*19)%62)
		rx := math.Mod(float64((i*73)%xuzhouW)+t*2.4, xuzhouW)
		ry := band + rx*0.5
		if ry >= xuzhouH || math.Abs(ry+rx*0.5-526) < 34 {
			continue
		}
		a := uint8(58 * math.Sin(math.Pi*q))
		if a > 4 {
			fillDeviceRect(s.canvas, math.Round(rx), math.Round(ry), 8, 1, color.NRGBA{190, 212, 216, a})
		}
	}

	// 3. Static burnt cottages, dead trees, fences, fallen villagers, cart & grain (tinted softly).
	var pcm colorm.ColorM
	pcm.ChangeHSV(0, 0.84, 0.94)
	pcm.Translate(0.015, 0.005, 0.02, 0)
	colorm.DrawImage(s.canvas, s.propsLayer, pcm, &colorm.DrawImageOptions{})

	// 4. Watermill house + live rotating waterwheel & river splashes (updated when 12fps step changes).
	if step != s.lastStep {
		s.renderMillFrame(step)
		s.millImg.WritePixels(s.outBuf)
		s.lastStep = step
	}
	mop := &ebiten.DrawImageOptions{}
	mop.GeoM.Translate(204, 94)
	s.canvas.DrawImage(s.millImg, mop)

	// Wheel foam droplets drifting SE.
	rng := newCoalRNG(344)
	for i := range 28 {
		q := math.Mod(float64(i)/28+t*6/120, 1)
		sx := math.Round(254 + float64(rng.next(43)) + 10*q)
		sy := math.Round(sx*0.5 + 83 + float64(rng.next(9)) - 5*math.Sin(q*math.Pi))
		a := uint8(222 * (1 - q))
		fillDeviceRect(s.canvas, sx, sy, 2, 1, color.NRGBA{214, 220, 186, a})
	}

	// Bobbing straw sandal and expanding ripples in the stream.
	sx := math.Round(317 + 5*math.Cos(angle*2))
	sy := math.Round(284 + 3*math.Sin(angle*2) + 2*math.Cos(angle*2))
	for i := range 3 {
		f := math.Mod(t/40+float64(i)/3, 1)
		drawNativeEllipseRing(s.canvas, sx, sy, 8+8*f, 3+4*f, color.NRGBA{221, 215, 172, uint8(132 * (1 - f))})
	}
	sandal := [7]string{
		"..22211......",
		".24333311....",
		"12334333211..",
		".12223344331.",
		"...1112223321",
		"......111221.",
		".........11..",
	}
	sandalCols := [5]color.NRGBA{
		{},
		{0x37, 0x25, 0x1a, 255},
		{0x94, 0x55, 0x31, 255},
		{0xe3, 0xb6, 0x5f, 255},
		{0xff, 0xde, 0x96, 255},
	}
	for j, row := range sandal {
		for i, ch := range row {
			if ch == '.' {
				continue
			}
			dy := math.Round(float64(i-6) * 0.21 * math.Sin(angle*2))
			fillDeviceRect(s.canvas, sx+float64(i-6), sy+float64(j-3)+dy, 1, 1, sandalCols[ch-'0'])
		}
	}

	// 5. Live burning house fires, warm glow, rising sparks, drifting smoke, and village embers.
	flameFrames := g.assets.Anims["flame"].Frames
	smallFrames := g.assets.Anims["flame_small"].Frames
	smokeFrames := g.assets.Anims["smoke"].Frames
	for _, fspec := range xuzhouFires {
		fx, fy, k := float64(fspec[0]), float64(fspec[1]), fspec[2]
		pulse := 0.08 + 0.025*math.Sin(angle*8+fx)
		drawNativeEllipseFill(s.canvas, fx, fy-8, 34, 22, color.NRGBA{255, 116, 25, uint8(255 * pulse)})
		drawNativeEllipseFill(s.canvas, fx, fy-8, 20, 13, color.NRGBA{255, 132, 32, uint8(255 * pulse * 1.1)})
		for j := range k {
			ax := fx + (float64(j)-float64(k-1)*0.5)*8 + float64(rng.next(5))
			ay := fy + math.Round((float64(j)-float64(k)*0.5)*3) - float64(rng.next(6))
			rate := float64(12 + rng.next(5))
			off := rng.next(6)
			fr := (int(math.Floor(t*rate*6/120)) + off) % 6
			if len(flameFrames) > 0 {
				drawNativeSprite(s.canvas, flameFrames[fr%len(flameFrames)], ax, ay, 0.96)
				if j == 1 || k == 1 || j == k-1 {
					drawNativeSprite(s.canvas, flameFrames[(fr+1)%len(flameFrames)], ax-2, ay-9, 0.94)
				}
			}
			if len(smallFrames) > 0 {
				drawNativeSprite(s.canvas, smallFrames[(fr+4)%len(smallFrames)], ax+5, ay+3, 1)
			}
		}
		for range 12 {
			qf := math.Mod(float64(rng.next(120))/120+t*2/120, 1)
			u := fx + float64(rng.next(38)-16) - qf*32
			v := fy - 9 - 70*qf
			fillDeviceRect(s.canvas, math.Round(u), math.Round(v), 2, 2, color.NRGBA{255, 179, 66, uint8(240 * (1 - qf))})
		}
	}
	if len(smokeFrames) > 0 {
		for _, fspec := range xuzhouFires {
			fx, fy, k := float64(fspec[0]), float64(fspec[1]), fspec[2]
			for j := range 16 {
				qf := math.Mod(float64(j)/16+t/120*2+fx*0.003, 1)
				cx := fx - 72*math.Pow(qf, 1.35) + math.Sin(qf*14+angle*2+fx)*qf*16 + math.Sin(float64(j*5))*6
				cy := fy - 22 - qf*114
				n := int(math.Floor(qf * float64(len(smokeFrames))))
				if n >= len(smokeFrames) {
					n = len(smokeFrames) - 1
				}
				sc := 1.1 + qf*2.1 + float64(k-2)*0.16
				sp := smokeFrames[n]
				if sp.Image != nil {
					op := &ebiten.DrawImageOptions{}
					op.GeoM.Translate(-sp.PivotX, -sp.PivotY)
					op.GeoM.Scale(sc, sc)
					op.GeoM.Translate(cx, cy)
					op.ColorScale.Scale(0.26, 0.21, 0.24, float32(0.36*(1-qf)))
					s.canvas.DrawImage(sp.Image, op)
				}
			}
		}
	}
	// Drifting embers across the whole village.
	for i := range 140 {
		u := math.Mod(float64(rng.next(120))+t, 120) / 120
		ex := float64(rng.next(980)) - u*138
		ey := float64(rng.next(700)) - 150*u
		col := color.NRGBA{0xed, 0xc5, 0x89, uint8(184 * math.Sin(math.Pi*u))}
		if i%4 == 0 {
			col.R, col.G, col.B = 0xff, 0x91, 0x28
		}
		fillDeviceRect(s.canvas, math.Round(ex), math.Round(ey), 2, 1, col)
	}

	s.canvas.DrawImage(s.vignette, nil)

	drawTitleCanvas(dst, s.canvas, titleCanvasSpec{
		focusX: 335,
	})
}

// --- Software Z-buffer isometric watermill & rotating waterwheel (ported from rotor.js) ---

var (
	millK     = math.Sqrt(1.5)
	millInk   = hexColor("#0b101b")
	millDk    = hexColor("#251812")
	millDark  = [3]color.RGBA{hexColor("#603c24"), hexColor("#3e281a"), hexColor("#845430")}
	millOak   = [3]color.RGBA{hexColor("#845430"), hexColor("#472d1d"), hexColor("#b88054")}
	millLite  = [3]color.RGBA{hexColor("#a06c46"), hexColor("#603c24"), hexColor("#ce9664")}
	millWall  = [3]color.RGBA{hexColor("#ce9664"), hexColor("#a06c46"), hexColor("#ce9664")}
	millRock  = [3]color.RGBA{hexColor("#726654"), hexColor("#5e3e2c"), hexColor("#a0947c")}
)

type millRaster struct {
	buf   []byte
	depth []float32
}

func millProj(p [3]float64) [3]float64 {
	return [3]float64{141 + p[0] - p[1], 102 + (p[0]+p[1])/2 - p[2]*millK, p[0] + p[1] + p[2]/millK}
}

func (m *millRaster) tri(a, b, c [3]float64, col color.RGBA) {
	bx, by := b[0]-a[0], b[1]-a[1]
	cx, cy := c[0]-a[0], c[1]-a[1]
	det := bx*cy - by*cx
	if math.Abs(det) < 1e-7 {
		return
	}
	invD := 1 / det
	y0 := max(0, int(math.Floor(min(a[1], b[1], c[1]))))
	y1 := min(millH, int(math.Ceil(max(a[1], b[1], c[1]))))
	x0 := max(0, int(math.Floor(min(a[0], b[0], c[0]))))
	x1 := min(millW, int(math.Ceil(max(a[0], b[0], c[0]))))
	for j := y0; j < y1; j++ {
		dy := float64(j) + 0.5 - a[1]
		for i := x0; i < x1; i++ {
			dx := float64(i) + 0.5 - a[0]
			s := (dx*cy - dy*cx) * invD
			t := (dy*bx - dx*by) * invD
			if s < -1e-6 || t < -1e-6 || s+t > 1.000001 {
				continue
			}
			l := j*millW + i
			d := float32(a[2] + s*(b[2]-a[2]) + t*(c[2]-a[2]))
			if d < m.depth[l]-0.0001 {
				continue
			}
			m.depth[l] = d
			p := l * 4
			m.buf[p], m.buf[p+1], m.buf[p+2], m.buf[p+3] = col.R, col.G, col.B, 255
		}
	}
}

func (m *millRaster) face(col color.RGBA, pts ...[3]float64) {
	if len(pts) < 3 {
		return
	}
	p0 := millProj(pts[0])
	prev := millProj(pts[1])
	for i := 2; i < len(pts); i++ {
		cur := millProj(pts[i])
		m.tri(p0, prev, cur, col)
		prev = cur
	}
}

func (m *millRaster) box(u, v, z, U, V, Z float64, c [3]color.RGBA) {
	m.face(c[0], [3]float64{u, V, z}, [3]float64{U, V, z}, [3]float64{U, V, Z}, [3]float64{u, V, Z})
	m.face(c[1], [3]float64{U, v, z}, [3]float64{U, V, z}, [3]float64{U, V, Z}, [3]float64{U, v, Z})
	m.face(c[2], [3]float64{u, v, Z}, [3]float64{u, V, Z}, [3]float64{U, V, Z}, [3]float64{U, v, Z})
}

func (s *titleXuzhouState) buildMillBase() {
	clear(s.baseBuf)
	for i := range s.baseDepth {
		s.baseDepth[i] = -999
	}
	m := &millRaster{buf: s.baseBuf, depth: s.baseDepth}
	rng := newCoalRNG(81)
	rf := func() float64 {
		rng.seed = rng.seed*1664525 + 1013904223
		return float64(rng.seed) / 4294967296
	}

	// Mill house walls, stone foundation, timber framing, window, doorway & thatch roof.
	m.box(-34, -24, 0, 34, 24, 37, millWall)
	m.face(hexColor("#a06c46"), [3]float64{34, -24, 37}, [3]float64{34, 24, 37}, [3]float64{34, 0, 59})
	cB8, c86 := hexColor("#b88054"), hexColor("#865838")
	for range 180 {
		a, b, z := rf()*64-32, rf()*45-23, rf()*30+2
		m.face(cB8, [3]float64{a, 24, z}, [3]float64{a + 1.5, 24, z}, [3]float64{a + 1.5, 24, z + 1}, [3]float64{a, 24, z + 1})
		m.face(c86, [3]float64{34, b, z}, [3]float64{34, b + 1.4, z}, [3]float64{34, b + 1.4, z + 1}, [3]float64{34, b, z + 1})
	}
	m.box(-34, -24, 0, 35, 25, 3, millRock)
	for _, u := range []float64{-34, -17, 0, 13, 32} {
		m.box(u, 24, 2, u+2, 26, 37, millOak)
	}
	for _, v := range []float64{-24, -11, 9, 22} {
		m.box(34, v, 2, 36, v+2, 37, millDark)
	}
	for _, z := range []float64{3, 26, 35} {
		m.box(-34, 24, z, 34, 26, z+2, millDark)
		m.box(34, -24, z, 36, 24, z+2, millDark)
	}
	dk3 := [3]color.RGBA{millDk, millDk, millDk}
	for a := range 4 {
		for b := range 3 {
			fa, fb := float64(a), float64(b)
			m.box(17+3*fa, 24, 12+3*fb, 19+3*fa, 24.2, 14+3*fb, dk3)
		}
	}
	m.box(34, -9, 3, 35, 9, 25, [3]color.RGBA{millDk, millInk, millDk})
	for j := range 3 {
		fj := float64(j)
		m.box(35+4*fj, -11, 0, 40+4*fj, 11, 5-fj*1.45, millDark)
	}

	roofPt := func(u, v, z float64) [3]float64 { return [3]float64{u, v, 60 - math.Abs(v)*0.89 + z} }
	c68, c84 := hexColor("#684a28"), hexColor("#846034")
	for _, sign := range [2]float64{-1, 1} {
		m.face(c68, roofPt(-40, 0, 0), roofPt(40, 0, 0), roofPt(40, sign*31, 0), roofPt(-40, sign*31, 0))
		m.face(c68, roofPt(40, 0, 0), roofPt(40, sign*31, 0), roofPt(40, sign*31, -4), roofPt(40, 0, -4))
		m.face(c84, roofPt(-40, sign*31, 0), roofPt(40, sign*31, 0), roofPt(40, sign*31, -4), roofPt(-40, sign*31, -4))
	}
	reed := func(a, b, c, d, z float64, col color.RGBA) {
		m.face(col, roofPt(a, b, z), roofPt(c, b, z), roofPt(c, d, z), roofPt(a, d, z))
	}
	reed(-40, 0, 40, 31, 0, hexColor("#cca260"))
	cB2, c7B := hexColor("#b2884c"), hexColor("#7b5d48")
	for u := -40.0; u < 40; u++ {
		burnt := u > 30 && rf() > 0.38
		for j := range 3 {
			v := 2 + 10*float64(j)
			l := rf() * 2
			reed(u, v+7-l, u+1, v+9, 0.12, cB2)
			reed(u, v+8.5-l*0.48, u+1, v+9, 0.2, c84)
			if rf() > 0.45 {
				reed(u, v+rf()*5, u+1, v+6, 0.1, cB2)
			}
		}
		if burnt {
			reed(u, 0, u+1, 3+rf()*7, 0.23, c7B)
		}
	}
	cD9, c60 := hexColor("#d9c698"), hexColor("#603c24")
	for _, v := range [2]float64{10, 20} {
		reed(-40, v, 40, v+0.95, 0.32, c68)
		reed(-40, v-0.38, 40, v, 0.38, cD9)
		for u := -36.0; u < 40; u += 13 {
			reed(u, v-1, u+1.3, v+1.7, 0.52, c60)
			reed(u-0.7, v-1, u, v+1, 0.62, cB2)
		}
	}
	m.box(-41, -2, 58, 41, 2, 62, millDark)
	for i := -39.0; i < 39; i += 12 {
		m.box(i, -2.2, 59, i+1, 2.2, 62.3, millOak)
	}

	// Wheel axle & support trestle.
	m.box(-11, 22, 24, -5, 72, 30, millDark)
	m.box(-11, 67, -4, -5, 71, 32, millOak)
	m.box(-22, 65, -4, 6, 72, 0, millDark)
	for _, side := range [2]float64{-1, 1} {
		pt := func(x, z float64) [3]float64 { return [3]float64{-8 + side*x, 70, z} }
		m.face(c60, pt(3, 10), pt(11, 0), pt(14, 0), pt(3, 17))
	}
	m.box(-10, 71, 25, -6, 73, 29, millDark)
}

// renderMillFrame paints the mill at a wheel step into outBuf.
func (s *titleXuzhouState) renderMillFrame(step int) {
	copy(s.workBuf, s.baseBuf)
	copy(s.workDepth, s.baseDepth)
	m := &millRaster{buf: s.workBuf, depth: s.workDepth}

	tau := 2 * math.Pi
	polar := func(q, r, v float64) [3]float64 {
		return [3]float64{-8 + math.Cos(q)*r, v, 27 + math.Sin(q)*r*math.Sqrt2/millK}
	}
	arc := func(q, Q, r, R, v, V float64, c [3]color.RGBA) {
		m.face(c[0], polar(q, r, V), polar(q, R, V), polar(Q, R, V), polar(Q, r, V))
		m.face(c[1], polar(q, r, v), polar(q, R, v), polar(Q, R, v), polar(Q, r, v))
		for _, d := range [2]float64{r, R} {
			sgn := 1.0
			if d == r {
				sgn = -1
			}
			col := c[1]
			if sgn*math.Sin(q+0.5*(Q-q)) > 0.2 {
				col = c[2]
			}
			m.face(col, polar(q, d, v), polar(q, d, V), polar(Q, d, V), polar(Q, d, v))
		}
		for idx, a := range [2]float64{q, Q} {
			sgn := 1.0
			if idx == 0 {
				sgn = -1
			}
			col := c[1]
			if math.Cos(a)*sgn > 0.22 {
				col = c[2]
			}
			m.face(col, polar(a, r, v), polar(a, R, v), polar(a, R, V), polar(a, r, V))
		}
	}

	ft := float64(step % 120)
	for _, v := range [2]float64{42, 58} {
		col := millLite
		if v == 42 {
			col = millDark
		}
		for i := range 48 {
			q := float64(i) * tau / 48
			Q := float64(i+1) * tau / 48
			arc(q, Q, 21, 26, v, v+3, col)
			arc(q, Q, 21, 22, v+3, v+3.1, millDark)
			arc(q, Q, 25, 26, v+3, v+3.1, millOak)
			arc(q, Q, 0, 6, v-1, v+5, millOak)
		}
		for i := range 8 {
			q := tau * (float64(i)/8 + ft/120)
			pt := func(r, b, d float64) [3]float64 {
				return polar(q+math.Atan2(b, r), math.Hypot(r, b), d)
			}
			topC := col[0]
			if i == 5 && !s.loop {
				topC = millOak[0]
			}
			m.face(topC, pt(3, -1.5, v+2), pt(23, -1.5, v+2), pt(23, 1.5, v+2), pt(3, 1.5, v+2))
			for _, b := range [2]float64{-1.5, 1.5} {
				sc := col[1]
				if math.Cos(q)*b > 0 {
					sc = col[2]
				}
				m.face(sc, pt(3, b, v), pt(23, b, v), pt(23, b, v+2), pt(3, b, v+2))
			}
			arc(q-0.032, q+0.032, 23, 24.5, v+3.2, v+3.3, millDark)
		}
	}
	for j := range 16 {
		b := tau * (float64(j)/16 + ft/120)
		col := millOak
		if (j == 3 || j == 10) && !s.loop {
			col = millDark
		}
		arc(b-0.033, b+0.033, 22, 29, 41, 62, col)
		if !s.loop && (j == 0 || j == 3 || j == 9) {
			arc(b-0.034, b+0.034, 23, 28, 62, 62.5, millDark)
		}
	}

	// Crisp 1px pixel-art silhouette & depth-crease outline.
	copy(s.outBuf, s.workBuf)
	for i := millW + 1; i < millW*millH-millW-1; i++ {
		d := s.workDepth[i]
		n0, n1, n2, n3 := s.workDepth[i-1], s.workDepth[i+1], s.workDepth[i-millW], s.workDepth[i+millW]
		if d == -999 {
			if n0 > -999 || n1 > -999 || n2 > -999 || n3 > -999 {
				p := i * 4
				s.outBuf[p], s.outBuf[p+1], s.outBuf[p+2], s.outBuf[p+3] = 0x0b, 0x10, 0x1b, 255
			}
		} else if n0 > d+6 || n1 > d+6 || n2 > d+6 || n3 > d+6 {
			p := i * 4
			s.outBuf[p], s.outBuf[p+1], s.outBuf[p+2], s.outBuf[p+3] = 0x25, 0x18, 0x12, 255
		}
	}

	// Clip submerged wheel blades cleanly at the stream waterline and cast soft shadow + foam splashes.
	var shade [millW * millH]bool
	for y := 1; y < millH-1; y++ {
		for x := 1; x < millW-1; x++ {
			d := s.workDepth[y*millW+x]
			if d < -900 {
				continue
			}
			rise := (float64(d) - 2*float64(y-102)) * 0.375
			if rise <= 0 {
				continue
			}
			ax := x + int(math.Round(0.56*rise))
			by := y + int(math.Round(1.28*rise))
			if ax >= 0 && by >= 0 && ax < millW-1 && by < millH-1 {
				shade[by*millW+ax] = true
				shade[by*millW+ax+1] = true
				shade[(by+1)*millW+ax] = true
				shade[(by+1)*millW+ax+1] = true
			}
		}
	}
	for y := range millH {
		for x := range millW {
			i := y*millW + x
			p := i * 4
			n := float64(y) - float64(x)*0.5
			if n > 68 && s.outBuf[p+3] > 0 {
				d := s.workDepth[i]
				if d == -999 && x > 0 && x < millW-1 && y > 0 && y < millH-1 {
					d = max(s.workDepth[i-1], s.workDepth[i+1], s.workDepth[i-millW], s.workDepth[i+millW])
				}
				if float64(d) < 2*float64(y-102)-2 {
					s.outBuf[p], s.outBuf[p+1], s.outBuf[p+2], s.outBuf[p+3] = 0, 0, 0, 0
				}
			}
			if s.outBuf[p+3] == 0 && shade[i] {
				// Premultiplied dark shadow on bank/stream (alpha 0.32).
				s.outBuf[p], s.outBuf[p+1], s.outBuf[p+2], s.outBuf[p+3] = 9, 8, 12, 82
			}
		}
	}
	// White waterwheel splashes at the waterline.
	for i := range 28 {
		pace := 4
		if s.loop {
			pace = 8
		}
		qf := float64((step*pace+i*17)%120) / 120
		if qf >= 0.65 {
			continue
		}
		sx := int(math.Round(54 + float64((i*23)%44) + qf*8))
		if sx >= 55 && sx <= 67 {
			continue
		}
		sy := int(math.Round(float64(sx)*0.5 + 94 + float64(i%5) - math.Sin(qf*math.Pi)*2))
		if sx >= 0 && sx < millW && sy >= 0 && sy < millH {
			p := (sy*millW + sx) * 4
			if s.outBuf[p+3] == 0 || s.outBuf[p+3] < 200 {
				// Premultiplied splash droplet (alpha 0.88).
				s.outBuf[p], s.outBuf[p+1], s.outBuf[p+2], s.outBuf[p+3] = 203, 207, 184, 224
			}
		}
	}

}
