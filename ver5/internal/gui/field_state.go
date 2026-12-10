package gui

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"sort"

	"github.com/hajimehoshi/ebiten/v2"
	"srpg/internal/content"
	"srpg/internal/core"
)

// How the cells' states look on the field. The game sets it from the observed map before it draws; a
// cell without an entry has no state to show.
func (f *Field) SetLooks(looks map[image.Point]string) { f.looks = looks }

// Looks lists the cells of the map whose state has a look, by the data's name for it.
func Looks(data *content.Data, m *content.Stage) map[image.Point]string {
	var out map[image.Point]string
	if m == nil {
		return out
	}
	for y := 0; y < m.Height; y++ {
		for x := 0; x < m.Width; x++ {
			if look := data.States[string(m.Cell(x, y).State)].Look; look != "" {
				if out == nil {
					out = map[image.Point]string{}
				}
				out[image.Pt(x, y)] = look
			}
		}
	}
	return out
}

// shownLooks are the looks the field shows now, when it shows final's battle map; else those the
// stage starts with.
func (g *Game) shownLooks(final core.Observation) map[image.Point]string {
	if g == nil || g.S == nil || final.Map == nil {
		return nil
	}
	out := map[image.Point]string{}
	if g.field != nil && g.field.Map != nil && g.field.Map.ID == final.Map.ID && g.field.looks != nil {
		for p, l := range g.field.looks {
			out[p] = l
		}
		return out
	}
	stage := g.S.Data.Stages[final.Stage]
	for p, l := range Looks(g.S.Data, &stage) {
		out[p] = l
	}
	return out
}

// areaCenter is the middle cell of a stage area of the battle being replayed.
func (g *Game) areaCenter(id int) (int, int, bool) {
	if m := g.player.final.Map; m != nil {
		for _, a := range m.Areas {
			if a.ID == id {
				return a.Rect.X + a.Rect.W/2, a.Rect.Y + a.Rect.H/2, true
			}
		}
	}
	return 0, 0, false
}

// areaCells are the cells of the area with the id that lie on the map.
func (g *Game) areaCells(id int) []image.Point {
	o := g.player.final
	if o.Map == nil {
		return nil
	}
	var cells []image.Point
	for _, a := range o.Map.Areas {
		if a.ID != id {
			continue
		}
		for y := a.Rect.Y; y < a.Rect.Y+a.Rect.H; y++ {
			for x := a.Rect.X; x < a.Rect.X+a.Rect.W; x++ {
				if x >= 0 && y >= 0 && x < o.Map.Width && y < o.Map.Height {
					cells = append(cells, image.Pt(x, y))
				}
			}
		}
	}
	return cells
}

// setLook puts a look on a cell of the replay's looks, none taking it off.
func (g *Game) setLook(c image.Point, look string) {
	if look == "" {
		delete(g.player.looks, c)
	} else {
		g.player.looks[c] = look
	}
}

// changeLooks applies one terrain event (a state put on an area) to the looks a replay holds.
func (g *Game) changeLooks(e core.Event) {
	if g.player.looks == nil || g.player.final.Map == nil {
		return
	}
	look := g.S.Data.States[e.Target].Look
	for _, c := range g.areaCells(e.Amount) {
		g.setLook(c, look)
	}
}

// litCell is a cell a fire is to take, with the look it takes.
type litCell struct {
	at   image.Point
	look string
}

// fireSeedReach is how far from a fire's cells (in cells, along the grid) a unit may stand and still be the one who
// lit it.
const fireSeedReach = 3

// spreadOrder sorts the cells of a fire by how far each lies from where it was lit, so that it can spread one cell
// at a time: it starts at the cell nearest each unit that stands by it (the officers who set it), or else in the middle.
func (g *Game) spreadOrder(cells []litCell) {
	if len(cells) == 0 {
		return
	}
	dist := func(a, b image.Point) int { return abs(a.X-b.X) + abs(a.Y-b.Y) }
	var seeds []image.Point
	for _, u := range g.vis {
		at := image.Pt(int(math.Round(u.u)), int(math.Round(u.v)))
		near := cells[0].at
		for _, c := range cells {
			if dist(c.at, at) < dist(near, at) {
				near = c.at
			}
		}
		if dist(near, at) <= fireSeedReach {
			seeds = append(seeds, near)
		}
	}
	if len(seeds) == 0 {
		seeds = []image.Point{cells[len(cells)/2].at}
	}
	from := func(c litCell) int {
		d := math.MaxInt
		for _, s := range seeds {
			d = min(d, dist(c.at, s))
		}
		return d
	}
	sort.SliceStable(cells, func(i, j int) bool { return from(cells[i]) < from(cells[j]) })
}

// markLook applies one mark event (a state a critical spell left on a cell) to the looks a replay holds.
func (g *Game) markLook(e core.Event) {
	if g.player.looks == nil || len(e.Path) == 0 {
		return
	}
	g.player.looks[image.Pt(e.Path[0].X, e.Path[0].Y)] = g.S.Data.States[e.Target].Look
}

// LooksOf is Looks of an observation.
func LooksOf(data *content.Data, o core.Observation) map[image.Point]string {
	return Looks(data, o.Map)
}

func (f *Field) look(u, v int) string { return f.looks[image.Pt(u, v)] }

// ashless are the grounds and structures the soot does not mark: nothing to blacken, or nobody walks there.
func ashless(g byte) bool { return g == 'c' || g == 'h' || g == 'm' || g == '~' || g == 'b' }

// markSprites are the ground pictures of the states a critical spell leaves, by look: markVariants of each,
// one to a cell (assets_candidate/tools/gen_ground_marks.py).
var markSprites = map[string]string{"ember": "charred", "flame": "charred", "wet": "wet", "rubble": "rubble"}

const markVariants = 5

// looksInOrder lists the cells with a look from the top row down, left to right. The pictures overlap their
// neighbours and tie in depth, so ranging over the map would draw them in another order every frame and flicker.
func (f *Field) looksInOrder() []image.Point {
	cells := make([]image.Point, 0, len(f.looks))
	for p := range f.looks {
		cells = append(cells, p)
	}
	sort.Slice(cells, func(i, j int) bool {
		if cells[i].Y != cells[j].Y {
			return cells[i].Y < cells[j].Y
		}
		return cells[i].X < cells[j].X
	})
	return cells
}

// drawStateGround lays the ground marks: soot over the burnt ground, four small marks on a cell, and one
// picture of charred, wet or stony ground on a cell a critical spell marked.
func (f *Field) drawStateGround(dst *ebiten.Image) {
	for _, p := range f.looksInOrder() {
		look := f.looks[p]
		if name, ok := markSprites[look]; ok {
			if look == "flame" && ashless(f.small(2*p.X, 2*p.Y)) {
				continue
			}
			if s, ok := f.A.Props[fmt.Sprintf("%s_%d", name, int(hash3(p.X, p.Y, 7)*markVariants))]; ok {
				px, py := f.mapCenter(float64(p.X), float64(p.Y))
				f.blitMap(dst, s.Sprite, px, py, nil)
			}
			continue
		}
		if look != "soot" || ashless(f.small(2*p.X, 2*p.Y)) {
			continue
		}
		for j := 0; j < 2; j++ {
			for i := 0; i < 2; i++ {
				x, y := 2*p.X+i, 2*p.Y+j
				s, ok := f.A.Props["ash_2_"+string(rune('0'+int(hash3(x, y, 5)*3)%3))]
				if !ok {
					return
				}
				px, py := f.mapCenter((float64(x)+.5)/2-.5, (float64(y)+.5)/2-.5)
				f.blitMap(dst, s.Sprite, px, py, nil)
			}
		}
	}
}

// hash3 is a deterministic spread of three integers over [0, 1).
func hash3(a, b, c int) float64 {
	h := uint32(a*73856093) ^ uint32(b*19349663) ^ uint32(c*83492791)
	h = (h ^ h>>13) * 1274126177
	return float64(h^h>>16) / 4294967296
}

// stateItems are the depth-sorted pictures of the states: tongues of fire and the smoke over them.
func (f *Field) stateItems(clockMS float64) []drawItem {
	var items []drawItem
	for _, p := range f.looksInOrder() {
		look := f.looks[p]
		if f.Tile(p.X, p.Y) == 'B' && f.beaconStyle >= 0 && (look == "flame" || look == "lit") {
			cx, cy := f.Center(float64(p.X), float64(p.Y))
			cy -= f.Lift(p.X, p.Y)
			items = append(items, f.beaconFireItems(p, cx, cy, clockMS)...)
			continue
		}
		if look != "ember" && look != "flame" {
			continue
		}
		tongue, n, spread, kScale := f.A.Anims["flame_t_small"], 3, 10.5, 1.18
		if look == "flame" {
			tongue, n, spread, kScale = f.A.Anims["flame_t"], 5, 12.5, 1.38
		}
		if len(tongue.Frames) == 0 {
			continue
		}
		cx, cy := f.Center(float64(p.X), float64(p.Y))
		cy -= f.Lift(p.X, p.Y)
		wind := f.weather.kind == "wind"
		leanSign := 1.0
		if wind {
			if dx, _ := windScreenVec(f.weather.windDir); dx > 0 {
				leanSign = -1.0 // blowing right -> top of flame tilts right
			}
		}
		for i := 0; i < n; i++ {
			a := float64(i)/float64(n)*2*math.Pi + hash3(p.X, p.Y, 1)*6.28
			r := spread * (.48 + float64((i*7)%3)*.26)
			x, y := cx+math.Cos(a)*r*2, cy+math.Sin(a)*r
			k := kScale * (0.88 + 0.24*hash3(p.X+i*3, p.Y+i*5, 13))
			frame := tongue.Frames[(int(clockMS/float64(tongue.MS))+i*7+p.X*5+p.Y*11)%len(tongue.Frames)]
			if wind {
				lean := leanSign * (0.28 + 0.10*math.Sin(clockMS/180+float64(i)*1.9+float64(p.X)*0.7))
				items = append(items, drawItem{y: y, draw: func() {
					op := &ebiten.DrawImageOptions{}
					f.shadeScenery(f.Canvas, op, x, y)
					op.GeoM.Translate(-frame.PivotX, -frame.PivotY)
					op.GeoM.Skew(lean, 0)
					op.GeoM.Scale(k, k)
					op.GeoM.Translate(math.Round(x), math.Round(y))
					f.renderOp(f.Canvas, op)
					f.Canvas.DrawImage(frame.Image, op)
				}, rect: image.Rect(int(x)-28, int(y)-48, int(x)+24, int(y)+8)})
			} else {
				items = append(items, drawItem{y: y, draw: func() { f.blitK(f.Canvas, frame, x, y, k) },
					rect: image.Rect(int(x)-24, int(y)-48, int(x)+24, int(y)+8)})
			}
		}
		if look == "flame" {
			items = append(items, f.smoke(p, cx, cy, clockMS)...)
		}
		// Default (fireStyle == 0) uses the confirmed B-style layered scorch glow; negative disables it (for demos).
		if f.fireStyle >= 0 {
			items = append(items, f.scorchFireItems(p, look, cx, cy, clockMS, wind, leanSign)...)
		}
	}
	return items
}

// beaconFireItems draws fire and smoke anchored on top of a beacon tower's brazier (dy = -27 from cell center).
func (f *Field) beaconFireItems(p image.Point, cx, cy, clockMS float64) []drawItem {
	const brazierDY = -27.0
	bx, by := cx, cy+brazierDY
	wind := f.weather.kind == "wind"
	leanSign := 1.0
	if wind {
		if dx, _ := windScreenVec(f.weather.windDir); dx > 0 {
			leanSign = -1.0
		}
	}
	var items []drawItem

	addTongues := func(n int, spread, kScale float64) {
		tongue := f.A.Anims["flame_t"]
		if len(tongue.Frames) == 0 {
			return
		}
		for i := 0; i < n; i++ {
			a := float64(i)/float64(max(1, n))*2*math.Pi + hash3(p.X, p.Y, 1)*6.28
			r := spread * (.45 + float64((i*7)%3)*.25)
			if n <= 2 {
				r = spread * (float64(i) - 0.5)
				a = 0
			}
			x, y := bx+math.Cos(a)*r*1.4, by+math.Sin(a)*r*0.7
			k := kScale * (0.92 + 0.16*hash3(p.X+i*3, p.Y+i*5, 13))
			frame := tongue.Frames[(int(clockMS/float64(tongue.MS))+i*7+p.X*5+p.Y*11)%len(tongue.Frames)]
			if wind {
				lean := leanSign * (0.24 + 0.08*math.Sin(clockMS/180+float64(i)*1.9))
				items = append(items, drawItem{y: cy + 0.2, draw: func() {
					op := &ebiten.DrawImageOptions{}
					f.shadeScenery(f.Canvas, op, x, y)
					op.GeoM.Translate(-frame.PivotX, -frame.PivotY)
					op.GeoM.Skew(lean, 0)
					op.GeoM.Scale(k, k)
					op.GeoM.Translate(math.Round(x), math.Round(y))
					f.renderOp(f.Canvas, op)
					f.Canvas.DrawImage(frame.Image, op)
				}, rect: image.Rect(int(x)-24, int(y)-40, int(x)+24, int(y)+8)})
			} else {
				items = append(items, drawItem{y: cy + 0.2, draw: func() { f.blitK(f.Canvas, frame, x, y, k) },
					rect: image.Rect(int(x)-24, int(y)-40, int(x)+24, int(y)+8)})
			}
		}
	}

	addScorchLayers := func(layers int, scale, alpha, speed float64) {
		sh, ok := f.A.lookupEffect("spell_scorch")
		if !ok || len(sh.Frames) < 80 {
			return
		}
		const fStart, fSpan = 16, 60
		seed := hash3(p.X, p.Y, 19)
		for k := 0; k < layers; k++ {
			ox := 0.0
			if layers > 1 {
				ox = (float64(k) - 0.5) * 4.0
			}
			baseT := (clockMS/1000.0)*speed + seed + float64(k)*0.37
			for layer := 0; layer < 2; layer++ {
				ph := math.Mod(baseT+float64(layer)*0.5, 1.0)
				if ph < 0 {
					ph += 1.0
				}
				a := alpha * math.Sin(ph*math.Pi)
				if a < 0.03 {
					continue
				}
				idx := min(len(sh.Frames)-1, fStart+int(ph*float64(fSpan)))
				img := sh.Frames[idx]
				an := sh.anchor(idx)
				px, py := bx+ox, by
				drawA := float32(a)
				lean := 0.0
				if wind {
					lean = leanSign * (0.22 + 0.08*math.Sin(clockMS/200+float64(layer)))
				}
				items = append(items, drawItem{y: cy + 0.3, draw: func() {
					op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
					f.shadeScenery(f.Canvas, op, px, py)
					op.GeoM.Translate(-an[0], -an[1])
					if lean != 0 {
						op.GeoM.Skew(lean, 0)
					}
					op.GeoM.Scale(scale, scale)
					op.GeoM.Translate(math.Round(px), math.Round(py))
					op.ColorScale.ScaleAlpha(drawA)
					f.renderOp(f.Canvas, op)
					f.Canvas.DrawImage(img, op)
				}, rect: image.Rect(int(px)-36, int(py)-64, int(px)+36, int(py)+16)})
			}
		}
	}

	addGlow := func(gx, gy, baseAlpha float64) {
		if f.fireGlowImg == nil {
			f.fireGlowImg = makeFireGlow()
		}
		pulse := 0.88 + 0.12*math.Sin(clockMS/220+hash3(p.X, p.Y, 31)*6.28)
		alpha := float32(baseAlpha * pulse)
		items = append(items, drawItem{y: cy + 0.1, draw: func() {
			op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
			op.GeoM.Translate(-32, -18)
			op.GeoM.Scale(gx, gy)
			op.GeoM.Translate(math.Round(bx), math.Round(by-2))
			op.ColorScale.ScaleAlpha(alpha)
			op.Blend = ebiten.BlendLighter
			f.renderOp(f.Canvas, op)
			f.Canvas.DrawImage(f.fireGlowImg, op)
		}, rect: image.Rect(int(bx)-36, int(by)-24, int(bx)+36, int(by)+24)})
	}

	addSparks := func(count int, maxH, life float64) {
		if f.fireSparkImg == nil {
			f.fireSparkImg = makeFireSpark()
		}
		for i := 0; i < count; i++ {
			age := math.Mod(clockMS/1000.0/life+hash3(p.X+i*7, p.Y+i*13, 41), 1.0)
			spreadX := (hash3(p.X+i*3, p.Y+i*5, 43) - 0.5) * 12.0
			sway := math.Sin(age*math.Pi*2.5+float64(i)*1.7) * 3.0
			wx := 0.0
			if wind {
				wx = -leanSign * age * 18.0
			}
			sx := bx + spreadX + sway + wx
			sy := by - 2 - age*maxH
			sa := float32(math.Sin(age*math.Pi) * 0.92)
			sc := 0.72 + 0.45*hash3(p.X+i, p.Y, 47)
			col := color.NRGBA{R: 255, G: 205, B: 80, A: 255}
			if i%2 == 1 {
				col = color.NRGBA{R: 255, G: 130, B: 45, A: 255}
			}
			items = append(items, drawItem{y: cy + 0.4, draw: func() {
				op := &ebiten.DrawImageOptions{}
				op.GeoM.Translate(-2, -2)
				op.GeoM.Scale(sc, sc)
				op.GeoM.Translate(math.Round(sx), math.Round(sy))
				op.ColorScale.ScaleWithColor(col)
				op.ColorScale.ScaleAlpha(sa)
				op.Blend = ebiten.BlendLighter
				f.renderOp(f.Canvas, op)
				f.Canvas.DrawImage(f.fireSparkImg, op)
			}, rect: image.Rect(int(sx)-8, int(sy)-8, int(sx)+8, int(sy)+8)})
		}
	}

	addSmoke := func(puffs int, life, vy, sk float64, alpha float32) {
		puff := f.A.Anims["smoke_t"]
		if len(puff.Frames) == 0 {
			return
		}
		vx := 7.0 / life
		if wind {
			dx, dy := windScreenVec(f.weather.windDir)
			vx = dx * 48.0
			vy = dy*18.0 + vy*0.85
		}
		for k := 0; k < puffs; k++ {
			age := math.Mod(clockMS/1000/life+float64(k)/float64(puffs)+hash3(p.X, p.Y, 9), 1)
			x := bx + (hash3(p.X, p.Y, k)-.5)*7 + age*life*vx
			y := by - 10 + age*life*vy
			frame := puff.Frames[min(len(puff.Frames)-1, int(age*float64(len(puff.Frames))))]
			items = append(items, drawItem{y: cy + 40, draw: func() {
				op := &ebiten.DrawImageOptions{}
				f.shadeScenery(f.Canvas, op, x, y)
				op.ColorScale.ScaleAlpha(alpha)
				op.GeoM.Scale(sk, sk)
				op.GeoM.Translate(math.Round(x-frame.PivotX*sk), math.Round(y-frame.PivotY*sk))
				f.renderOp(f.Canvas, op)
				f.Canvas.DrawImage(frame.Image, op)
			}, rect: image.Rect(int(x)-32, int(y)-32, int(x)+32, int(y)+32)})
		}
	}

	style := f.beaconStyle
	if style == 0 {
		style = 3 // 3안(봉화 전용 굵은 불꽃 + 높은 연기 기둥) 기본 적용
	}
	switch style {
	case 1: // 1안: 화로 위치 보정 + 집약 화염
		addTongues(3, 3.5, 0.78)
		addScorchLayers(2, 0.38, 0.85, 0.36)
		addSmoke(2, 3.4, -14.0, 1.30, 0.48)
	case 2: // 2안: beacon_lit 도트 + 상단 글로우·불티·연기 하이브리드
		addGlow(0.48, 0.36, 0.45)
		addScorchLayers(1, 0.32, 0.72, 0.38)
		addSparks(6, 28.0, 1.9)
		addSmoke(2, 3.4, -15.0, 1.25, 0.44)
	case 3: // 3안: 봉화 전용 굵은 불꽃 + 높은 연기 기둥
		addGlow(0.62, 0.48, 0.55)
		addTongues(2, 2.2, 0.88)
		addScorchLayers(2, 0.46, 0.90, 0.42)
		addSmoke(4, 3.8, -24.0, 1.60, 0.60)
	}
	return items
}

// scorchFireItems adds layered, slowed spell_scorch cross-fade loops to burning tiles.
// fireStyle == 0 (default) renders the confirmed B-style (2-layer ember / 3-layer flame at 0.32x speed).
func (f *Field) scorchFireItems(p image.Point, look string, cx, cy, clockMS float64, wind bool, leanSign float64) []drawItem {
	sh, ok := f.A.lookupEffect("spell_scorch")
	if !ok || len(sh.Frames) < 80 {
		return nil
	}
	style := f.fireStyle
	if style == 0 {
		style = 2 // B-style is the default battlefield fire look
	}
	isFlame := look == "flame"
	var items []drawItem

	// Optional warm ground heat glow (styles 3 and 4)
	if style == 3 || style == 4 {
		if f.fireGlowImg == nil {
			f.fireGlowImg = makeFireGlow()
		}
		pulse := 0.86 + 0.14*math.Sin(clockMS/240+hash3(p.X, p.Y, 31)*6.28)
		gx, gy := 1.15, 0.95
		alpha := 0.42 * pulse
		if isFlame {
			gx, gy = 1.48, 1.22
			alpha = 0.62 * pulse
		}
		if style == 4 {
			alpha *= 0.72
		}
		items = append(items, drawItem{y: cy - 14, draw: func() {
			op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
			op.GeoM.Translate(-32, -18)
			op.GeoM.Scale(gx, gy)
			op.GeoM.Translate(math.Round(cx), math.Round(cy+3))
			op.ColorScale.ScaleAlpha(float32(alpha))
			op.Blend = ebiten.BlendLighter
			f.renderOp(f.Canvas, op)
			f.Canvas.DrawImage(f.fireGlowImg, op)
		}, rect: image.Rect(int(cx)-52, int(cy)-28, int(cx)+52, int(cy)+32)})
	}

	// Helper to append one seamless cross-fading spell_scorch loop (frames 16..76)
	addScorch := func(ox, oy, scale, alpha, speed, phaseSeed float64) {
		const fStart, fSpan = 16, 60 // grounded active flame window of spell_scorch
		baseT := (clockMS/1000.0)*speed + phaseSeed
		for layer := 0; layer < 2; layer++ {
			ph := math.Mod(baseT+float64(layer)*0.5, 1.0)
			if ph < 0 {
				ph += 1.0
			}
			env := math.Sin(ph * math.Pi) // 0 at loop seam, 1 at peak
			a := alpha * env
			if a < 0.03 {
				continue
			}
			idx := fStart + int(ph*float64(fSpan))
			if idx >= len(sh.Frames) {
				idx = len(sh.Frames) - 1
			}
			img := sh.Frames[idx]
			an := sh.anchor(idx)
			px, py := cx+ox, cy+oy
			drawA := float32(a)
			lean := 0.0
			if wind {
				lean = leanSign * (0.24 + 0.08*math.Sin(clockMS/200+phaseSeed*6.28+float64(layer)))
			}
			items = append(items, drawItem{y: py + 2, draw: func() {
				op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
				f.shadeScenery(f.Canvas, op, px, py)
				op.GeoM.Translate(-an[0], -an[1])
				if lean != 0 {
					op.GeoM.Skew(lean, 0)
				}
				op.GeoM.Scale(scale, scale)
				op.GeoM.Translate(math.Round(px), math.Round(py))
				op.ColorScale.ScaleAlpha(drawA)
				f.renderOp(f.Canvas, op)
				f.Canvas.DrawImage(img, op)
			}, rect: image.Rect(int(px)-48, int(py)-84, int(px)+48, int(py)+20)})
		}
	}

	seed := hash3(p.X, p.Y, 19)
	switch style {
	case 1: // A안: 은은한 초열 1중 보강 (0.45배속)
		if isFlame {
			addScorch(0, 2, 0.68, 0.86, 0.45, seed)
		} else {
			addScorch(0, 2, 0.42, 0.72, 0.45, seed)
		}
	case 2: // B안 (기본): 2중(화염 3중) 초열 느린 이글거림 (0.32배속)
		if isFlame {
			addScorch(-10, -2, 0.56, 0.82, 0.32, seed)
			addScorch(10, -1, 0.58, 0.82, 0.32, seed+0.33)
			addScorch(0, 5, 0.66, 0.88, 0.32, seed+0.67)
		} else {
			addScorch(-8, 0, 0.34, 0.66, 0.32, seed)
			addScorch(8, 3, 0.36, 0.66, 0.32, seed+0.47)
		}
	case 3: // C안: 초열 + 바닥 열광 글로우 (0.40배속)
		if isFlame {
			addScorch(0, 3, 0.78, 0.92, 0.40, seed)
		} else {
			addScorch(0, 2, 0.46, 0.78, 0.40, seed)
		}
	case 4: // D안: 초열 + 떠오르는 불티 (0.38배속)
		if isFlame {
			addScorch(0, 3, 0.70, 0.88, 0.38, seed)
		} else {
			addScorch(0, 2, 0.42, 0.75, 0.38, seed)
		}
		if f.fireSparkImg == nil {
			f.fireSparkImg = makeFireSpark()
		}
		count, maxH, life := 4, 28.0, 2.2
		if isFlame {
			count, maxH, life = 8, 52.0, 1.9
		}
		for i := 0; i < count; i++ {
			age := math.Mod(clockMS/1000.0/life+hash3(p.X+i*7, p.Y+i*13, 41), 1.0)
			spreadX := (hash3(p.X+i*3, p.Y+i*5, 43) - 0.5) * 32.0
			sway := math.Sin(age*math.Pi*2.5+float64(i)*1.7) * 5.0
			wx := 0.0
			if wind {
				wx = -leanSign * age * 28.0
			}
			sx := cx + spreadX + sway + wx
			sy := cy + 2 - age*maxH
			sa := float32(math.Sin(age*math.Pi) * 0.92)
			sc := 0.75 + 0.55*hash3(p.X+i, p.Y, 47)
			if isFlame {
				sc *= 1.15
			}
			col := color.NRGBA{R: 255, G: 195, B: 70, A: 255}
			if i%2 == 1 {
				col = color.NRGBA{R: 255, G: 120, B: 40, A: 255}
			}
			items = append(items, drawItem{y: cy + 36, draw: func() {
				op := &ebiten.DrawImageOptions{}
				op.GeoM.Translate(-2, -2)
				op.GeoM.Scale(sc, sc)
				op.GeoM.Translate(math.Round(sx), math.Round(sy))
				op.ColorScale.ScaleWithColor(col)
				op.ColorScale.ScaleAlpha(sa)
				op.Blend = ebiten.BlendLighter
				f.renderOp(f.Canvas, op)
				f.Canvas.DrawImage(f.fireSparkImg, op)
			}, rect: image.Rect(int(sx)-8, int(sy)-8, int(sx)+8, int(sy)+8)})
		}
	}
	return items
}

func makeFireGlow() *ebiten.Image {
	const w, h = 64, 36
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dx := (float64(x) + 0.5 - float64(w)/2) / (float64(w) / 2)
			dy := (float64(y) + 0.5 - float64(h)/2) / (float64(h) / 2)
			r := math.Hypot(dx, dy)
			if r >= 1 {
				continue
			}
			k := math.Pow(1-r, 1.8)
			g := uint8(math.Min(255, 70+130*k))
			b := uint8(math.Min(255, 18+45*k))
			a := uint8(math.Min(255, k*220))
			img.SetNRGBA(x, y, color.NRGBA{R: 255, G: g, B: b, A: a})
		}
	}
	return ebiten.NewImageFromImage(img)
}

func makeFireSpark() *ebiten.Image {
	img := image.NewNRGBA(image.Rect(0, 0, 4, 4))
	img.SetNRGBA(1, 1, color.NRGBA{255, 255, 255, 255})
	img.SetNRGBA(2, 1, color.NRGBA{255, 255, 255, 255})
	img.SetNRGBA(1, 2, color.NRGBA{255, 255, 255, 255})
	img.SetNRGBA(2, 2, color.NRGBA{255, 255, 255, 255})
	img.SetNRGBA(1, 0, color.NRGBA{255, 255, 255, 130})
	img.SetNRGBA(0, 1, color.NRGBA{255, 255, 255, 130})
	img.SetNRGBA(3, 2, color.NRGBA{255, 255, 255, 130})
	img.SetNRGBA(2, 3, color.NRGBA{255, 255, 255, 130})
	return ebiten.NewImageFromImage(img)
}

// smoke lifts two puffs at a time from a burning cell, each rising and thinning through the strip's frames.
func (f *Field) smoke(p image.Point, cx, cy, clockMS float64) []drawItem {
	puff := f.A.Anims["smoke_t"]
	if len(puff.Frames) == 0 {
		return nil
	}
	var items []drawItem
	life := 3.6
	vx, vy := 8.0/life, -16.0
	if f.weather.kind == "wind" {
		// Blow smoke strongly downwind along the active 4-way wind direction while still rising slightly
		dx, dy := windScreenVec(f.weather.windDir)
		life = 2.4
		vx = dx * 54.0
		vy = dy*22.0 - 12.0
	}
	for k := 0; k < 2; k++ {
		age := math.Mod(clockMS/1000/life+float64(k)/2+hash3(p.X, p.Y, 9), 1)
		x, y := cx+(hash3(p.X, p.Y, k)-.5)*22+age*life*vx, cy-20+age*life*vy
		frame := puff.Frames[min(len(puff.Frames)-1, int(age*float64(len(puff.Frames))))]
		items = append(items, drawItem{y: cy + 40, draw: func() {
			op := &ebiten.DrawImageOptions{}
			f.shadeScenery(f.Canvas, op, x, y)
			op.ColorScale.ScaleAlpha(0.52)
			const sk = 1.55
			op.GeoM.Scale(sk, sk)
			op.GeoM.Translate(math.Round(x-frame.PivotX*sk), math.Round(y-frame.PivotY*sk))
			f.renderOp(f.Canvas, op)
			f.Canvas.DrawImage(frame.Image, op)
		}, rect: image.Rect(int(x)-32, int(y)-32, int(x)+32, int(y)+32)})
	}
	return items
}
