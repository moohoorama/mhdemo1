package gui

import (
	"image"
	"image/color"
	"math"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"srpg/internal/content"
	"srpg/internal/sprite"
)

const (
	titleCoalitionFrames = 720 // 12 seconds at 60fps
	coalitionW           = 816
	coalitionH           = 544
	coalitionScale       = 1.25
)

type coalitionActor struct {
	id, faction, face string
	u, v, z           float64
	px, py            float64 // native 816x544 position
	isFlag            bool
	flagH             float64
	art               *sprite.Art
	frames            int
	cycles            int
	offset            int
}

// titleCoalitionState renders the Anti-Dong Zhuo Coalition oath assembly (반동탁연맹 회맹)
// live at native 1x pixel art using the game's real unit sprites, command tents,
// braziers, flames, waving faction banners, and a solid-sided wooden dais staircase.
type titleCoalitionState struct {
	canvas    *ebiten.Image
	groundBg  *ebiten.Image
	daisBg    *ebiten.Image
	back      []coalitionActor
	front     []coalitionActor
	banners   map[string][]*ebiten.Image // faction + h -> 16 waving frames
	swordImg  *ebiten.Image
	braziers  [2][2]float64
	tents     [2][2]float64
	tentSp    Sprite
	brazierSp Sprite
}

func coalPt(x, y float64) (float64, float64) {
	return math.Round((x + 24) * coalitionScale), math.Round((y + 24) * coalitionScale)
}

func coalProj(u, v, z float64) (float64, float64) {
	return coalPt(418+u-v, 112+(v+u)/2-z)
}

func (g *Game) newTitleCoalition() *titleCoalitionState {
	c := &titleCoalitionState{
		canvas:    ebiten.NewImage(coalitionW, coalitionH),
		banners:   map[string][]*ebiten.Image{},
		tentSp:    g.assets.Props["command_tent"].Sprite,
		brazierSp: g.assets.Props["brazier"].Sprite,
	}
	tx0, ty0 := coalProj(-165, -28, 0)
	tx1, ty1 := coalProj(165, -28, 0)
	c.tents = [2][2]float64{{tx0, ty0}, {tx1, ty1}}
	bx0, by0 := coalProj(-48, 35, 38)
	bx1, by1 := coalProj(48, 35, 38)
	c.braziers = [2][2]float64{{bx0, by0}, {bx1, by1}}

	// Build ground background (sandy parade ground, grass tufts, dais & stair shadow, red carpet)
	// and composite the game's real wooden fence sprites (fence_05/10/09/12) around the perimeter.
	groundRGBA := image.NewRGBA(image.Rect(0, 0, coalitionW, coalitionH))
	paintCoalitionGround(groundRGBA)
	c.groundBg = ebiten.NewImage(coalitionW, coalitionH)
	baseImg := ebiten.NewImageFromImage(groundRGBA)
	c.groundBg.DrawImage(baseImg, nil)
	baseImg.Deallocate()
	c.drawCoalitionFence(c.groundBg, g)

	// Build dais & solid staircase layer (dais walls, timber deck, railings, solid stairs down to z=0).
	daisRGBA := image.NewRGBA(image.Rect(0, 0, coalitionW, coalitionH))
	paintCoalitionDais(daisRGBA)
	c.daisBg = ebiten.NewImageFromImage(daisRGBA)

	// Yuan Shao's raised sword glint sprite (pivot at Yuan Shao's feet).
	c.swordImg = buildYuanShaoSword()

	// Pre-render 16 waving frames per faction+height for crisp, zero-GC banner playback.
	factionHex := map[string]string{
		"yuan":    "#e1a03b",
		"han":     "#9d8a74",
		"wu":      "#cd5042",
		"gongsun": "#e3e7ec",
		"wei":     "#246dc2",
		"shu":     "#71a442",
	}
	for f, hx := range factionHex {
		col := hexColor(hx)
		for _, h := range []int{30, 44} {
			key := f + ":" + string(rune('0'+h))
			frames := make([]*ebiten.Image, 16)
			for k := range 16 {
				frames[k] = buildCoalitionBannerFrame(col, float64(h), k)
			}
			c.banners[key] = frames
		}
	}

	// Build the cast & flags matching the approved coalition-five-ahead placement.
	var all []coalitionActor
	addPerson := func(u, v, z float64, id, faction, face string) {
		px, py := coalProj(u, v, z)
		var art *sprite.Art
		if id == faction {
			art = g.assets.Lib.Art("light_infantry", g.palette(faction, content.Look{}))
		} else {
			var look content.Look
			if ch, ok := g.S.Data.Characters[id]; ok {
				look = ch.Look
			}
			art = g.assets.Lib.Art(id+"_noncombat", g.palette(faction+officerMark, look))
		}
		all = append(all, coalitionActor{
			id: id, faction: faction, face: face,
			u: u, v: v, z: z, px: px, py: py, art: art,
		})
	}
	addFlag := func(u, v, z, h float64, faction string) {
		px, py := coalProj(u, v, z)
		all = append(all, coalitionActor{
			faction: faction, u: u, v: v, z: z, px: px, py: py,
			isFlag: true, flagH: h,
		})
	}

	left := []string{"yuanshu", "sunjian", "kongrong", "taoqian", "gongsunzan"}
	leftFac := []string{"yuan", "wu", "han", "han", "gongsun"}
	right := []string{"caocao", "xiahoudun", "liubei", "guanyu", "zhangfei"}
	for i := range 5 {
		v := 78.0 + 32*float64(i)
		addPerson(-64, v, 0, left[i], leftFac[i], "SE")
		fac := "shu"
		if i < 2 {
			fac = "wei"
		}
		addPerson(64, v+160, 0, right[i], fac, "NW")
	}
	addPerson(0, 14, 38, "yuanshao", "yuan", "SW")

	extraLeft := []string{"official_purple", "military_officer_gold", "veteran_officer_crimson", "official_green", "military_officer_white", "official_blue"}
	extraLeftFac := []string{"han", "yuan", "wu", "shu", "gongsun", "wei"}
	extraRight := []string{"military_officer_purple", "veteran_officer_dark", "official_crimson", "military_officer_green", "veteran_officer_gold", "official_black"}
	extraRightFac := []string{"han", "wei", "wu", "shu", "yuan", "han"}
	for i := range 6 {
		addPerson(-64, 238+32*float64(i), 0, extraLeft[i], extraLeftFac[i], "SE")
		base := 78.0
		if i >= 5 {
			base = 238.0
		}
		addPerson(64, base+32*float64(i), 0, extraRight[i], extraRightFac[i], "NW")
	}
	addPerson(64, 430, 0, "military_officer_white", "gongsun", "NW")
	addPerson(64, 462, 0, "official_purple", "han", "NW")

	leftRankFac := []string{
		"yuan", "yuan", "yuan", "wu", "wu", "han", "han", "han", "gongsun", "gongsun",
		"yuan", "yuan", "yuan", "yuan", "yuan", "wu", "wu", "wu", "wu", "wu",
		"wei", "wei", "wei", "wei", "wei",
	}
	rightRankFac := []string{
		"wei", "wei", "wei", "wei", "wei", "shu", "shu", "shu", "shu", "shu",
		"han", "han", "han", "han", "han", "wu", "wu", "wu", "wu", "wu",
		"han", "han", "han", "han", "han",
	}
	for j := range 5 {
		for i := range 25 {
			u := 104.0 + 20*float64(j)
			v := 40.0 + 20*float64(i)
			addPerson(-u, v, 0, leftRankFac[i], leftRankFac[i], "SE")
			addPerson(u, v, 0, rightRankFac[i], rightRankFac[i], "NW")
		}
	}
	for u := -60.0; u <= 60; u += 30 {
		addPerson(u, -110, 0, "yuan", "yuan", "SW")
	}
	leftFlags := []string{"yuan", "wu", "han", "gongsun", "yuan", "wu"}
	rightFlags := []string{"wei", "wei", "shu", "han", "wei", "wu"}
	for i := range 6 {
		addFlag(-226, 76+60*float64(i), 0, 30, leftFlags[i])
		addFlag(226, 76+60*float64(i), 0, 30, rightFlags[i])
	}
	addFlag(-59, -35, 38, 44, "yuan")
	addFlag(59, -35, 38, 44, "yuan")

	// Deterministic animation phase/cadence per soldier and banner.
	rng := newCoalRNG(478)
	for i := range all {
		a := &all[i]
		moving := a.isFlag || a.id == a.faction
		if a.isFlag {
			a.frames = 16
			a.cycles = 9 + rng.next(4)
		} else if moving {
			a.frames = 4
			a.cycles = 13 + rng.next(8)
		} else {
			a.frames = 1
		}
		if moving {
			a.offset = rng.next(360 * a.frames)
		}
	}

	slices.SortStableFunc(all, func(a, b coalitionActor) int {
		if a.py < b.py {
			return -1
		}
		if a.py > b.py {
			return 1
		}
		return 0
	})
	for _, a := range all {
		if a.z == 0 && (a.u < 0 || a.v < 0) {
			c.back = append(c.back, a)
		} else {
			c.front = append(c.front, a)
		}
	}
	return c
}

func (c *titleCoalitionState) drawCoalitionFence(dst *ebiten.Image, g *Game) {
	// Step 25.6 in coalition (u, v) equals exact (32, 16) px at coalitionScale=1.25,
	// matching the tile grid of the game's fence_05 / fence_10 / fence_09 / fence_12 sprites.
	const (
		step = 25.6
		uMin = -268.8 // -10.5 * step
		uMax = 268.8  // +10.5 * step (21 steps across)
		vMin = -180.0
	)
	type piece struct {
		name string
		x, y float64
	}
	var pieces []piece
	add := func(name string, u, v float64) {
		px, py := coalProj(u, v, 0)
		pieces = append(pieces, piece{name, px, py})
	}
	// Back NW->SE line (v = vMin) with top-left (fence_12) and top-right (fence_09) corners.
	for k := 0; k <= 21; k++ {
		u := uMin + float64(k)*step
		name := "fence_05"
		switch k {
		case 0:
			name = "fence_12"
		case 21:
			name = "fence_09"
		}
		add(name, u, vMin)
	}
	// Left (u = uMin) and right (u = uMax) NE->SW lines.
	for m := 1; m <= 28; m++ {
		v := vMin + float64(m)*step
		add("fence_10", uMin, v)
		add("fence_10", uMax, v)
	}
	slices.SortStableFunc(pieces, func(a, b piece) int {
		if a.y < b.y {
			return -1
		}
		if a.y > b.y {
			return 1
		}
		return 0
	})
	// Cast shadows first, then sprites in depth order.
	for _, p := range pieces {
		if pr, ok := g.assets.Props[p.name]; ok && pr.Shadow.Image != nil {
			drawNativeSprite(dst, pr.Shadow, p.x, p.y, 0.55)
		}
	}
	for _, p := range pieces {
		if pr, ok := g.assets.Props[p.name]; ok {
			drawNativeSprite(dst, pr.Sprite, p.x, p.y, 1)
		}
	}
}

func (c *titleCoalitionState) dispose() {
	if c == nil {
		return
	}
	for _, img := range []*ebiten.Image{c.canvas, c.groundBg, c.daisBg, c.swordImg} {
		if img != nil {
			img.Deallocate()
		}
	}
	for _, frames := range c.banners {
		for _, img := range frames {
			if img != nil {
				img.Deallocate()
			}
		}
	}
	c.canvas, c.groundBg, c.daisBg, c.swordImg, c.banners = nil, nil, nil, nil, nil
}

func (c *titleCoalitionState) draw(dst *ebiten.Image, g *Game, sec float64) {
	if c == nil || c.canvas == nil {
		return
	}
	// 360 steps over 12 seconds (30 Hz cadence matching original timing, smooth at 60fps).
	t := math.Mod(sec*30, 360)
	if t < 0 {
		t += 360
	}

	c.canvas.Clear()
	c.canvas.DrawImage(c.groundBg, nil)

	// Command tents + shadows behind the dais.
	for _, p := range c.tents {
		if sh := g.assets.Props["command_tent"].Shadow; sh.Image != nil {
			drawNativeSprite(c.canvas, sh, p[0], p[1], 0.55)
		}
		drawNativeSprite(c.canvas, c.tentSp, p[0], p[1], 1)
	}

	// Back-row actors & banners (behind the dais).
	c.drawActorList(c.back, t)

	// Elevated wooden dais & solid staircase.
	c.canvas.DrawImage(c.daisBg, nil)

	// Braziers, warm flickering firelight, flames, and rising embers on the dais.
	flameFrames := g.assets.Anims["flame"].Frames
	smallFrames := g.assets.Anims["flame_small"].Frames
	for idx, p := range c.braziers {
		drawNativeEllipseFill(c.canvas, p[0]+2, p[1], 10, 4, color.NRGBA{28, 16, 20, 110})
		drawNativeSprite(c.canvas, c.brazierSp, p[0], p[1], 1)
		phase := 0
		rate := 19.0
		if idx == 1 {
			phase = 2
			rate = 17.0
		}
		step := int(math.Floor(t*rate*6/360)) + phase
		glowAlpha := uint8(255 * (0.045 + 0.025*math.Cos(float64(step)*math.Pi/3)))
		drawNativeEllipseFill(c.canvas, p[0], p[1]-13, 18, 8, color.NRGBA{255, 139, 35, glowAlpha})
		if len(smallFrames) > 0 {
			drawNativeSprite(c.canvas, smallFrames[(step+1)%len(smallFrames)], p[0]-5, p[1]-12, 1)
			drawNativeSprite(c.canvas, smallFrames[(step+4)%len(smallFrames)], p[0]+5, p[1]-12, 1)
		}
		if len(flameFrames) > 0 {
			drawNativeSprite(c.canvas, flameFrames[step%len(flameFrames)], p[0], p[1]-12, 1)
		}
		for k := range 3 {
			age := math.Mod(t*float64(11+k)+float64(k*127+phase*59), 360) / 360
			if age < 0.62 {
				ex := p[0] + 5*math.Sin(float64(k*3)+age*9) - age*10
				ey := p[1] - 28 - age*32
				fillDeviceRect(c.canvas, math.Round(ex), math.Round(ey), 1, 1, color.NRGBA{255, 203, 85, uint8(255 * (1 - age))})
			}
		}
	}

	// Actors on the dais (Yuan Shao & banners) and in front of it.
	c.drawActorList(c.front, t)

	drawTitleCanvas(dst, c.canvas, titleCanvasSpec{
		focusX: 492,
	})
}

func (c *titleCoalitionState) drawActorList(list []coalitionActor, t float64) {
	// Ground/deck shadows first for clean layering.
	for _, a := range list {
		if a.isFlag {
			drawNativeEllipseFill(c.canvas, a.px+3, a.py, 7, 2, color.NRGBA{32, 18, 22, 90})
		} else if a.art != nil {
			frame := c.actorFrame(a, t)
			sh := a.art.Shadow(a.face, "idle", frame)
			if sh != nil {
				drawNativeSprite(c.canvas, Sprite{sh, a.art.ShadowPivot[0], a.art.ShadowPivot[1]}, a.px, a.py, 0.72)
			}
		}
	}
	// Sprites & banners in Y-sorted order.
	for _, a := range list {
		frame := c.actorFrame(a, t)
		if a.isFlag {
			key := a.faction + ":" + string(rune('0'+int(a.flagH)))
			if frames := c.banners[key]; len(frames) > 0 {
				img := frames[frame%len(frames)]
				// Banner image pivot is at (40, h_px + 8)
				hPx := int(math.Round(a.flagH * coalitionScale))
				drawNativeSprite(c.canvas, Sprite{img, 40, float64(hPx + 8)}, a.px, a.py, 1)
			}
			continue
		}
		if a.art != nil {
			img := a.art.Frame(a.face, "idle", frame)
			drawNativeSprite(c.canvas, Sprite{img, a.art.Pivot[0], a.art.Pivot[1]}, a.px, a.py, 1)
		}
		if a.id == "yuanshao" && c.swordImg != nil {
			drawNativeSprite(c.canvas, Sprite{c.swordImg, 20, 32}, a.px, a.py, 1)
		}
	}
}

func (c *titleCoalitionState) actorFrame(a coalitionActor, t float64) int {
	if a.frames <= 1 {
		return 0
	}
	return int(math.Floor((t*float64(a.cycles*a.frames)+float64(a.offset))/360)) % a.frames
}

// --- Deterministic pixel painter helpers for static coalition ground, dais, solid stairs & banners ---

type coalRNG struct{ seed uint32 }

func newCoalRNG(s uint32) *coalRNG { return &coalRNG{seed: s} }

func (r *coalRNG) next(n int) int {
	r.seed = r.seed*1664525 + 1013904223
	return int((uint64(n) * uint64(r.seed)) >> 32)
}

type coalCanvas struct {
	img *image.RGBA
}

func (cc *coalCanvas) pix(x, y float64, c color.RGBA, a float64) {
	ix, iy := int(math.Round(x)), int(math.Round(y))
	b := cc.img.Bounds()
	if ix < b.Min.X || iy < b.Min.Y || ix >= b.Max.X || iy >= b.Max.Y || a <= 0 {
		return
	}
	i := cc.img.PixOffset(ix, iy)
	if a >= 1 {
		cc.img.Pix[i], cc.img.Pix[i+1], cc.img.Pix[i+2], cc.img.Pix[i+3] = c.R, c.G, c.B, 255
		return
	}
	// Premultiplied alpha-over blend onto RGBA buffer.
	da := float64(cc.img.Pix[i+3]) / 255
	oa := a + da*(1-a)
	if oa <= 0 {
		return
	}
	cc.img.Pix[i] = uint8(math.Round(float64(c.R)*a + float64(cc.img.Pix[i])*(1-a)))
	cc.img.Pix[i+1] = uint8(math.Round(float64(c.G)*a + float64(cc.img.Pix[i+1])*(1-a)))
	cc.img.Pix[i+2] = uint8(math.Round(float64(c.B)*a + float64(cc.img.Pix[i+2])*(1-a)))
	cc.img.Pix[i+3] = uint8(math.Round(oa * 255))
}

func (cc *coalCanvas) line(x0, y0, x1, y1 float64, c color.RGBA, a float64) {
	n := int(max(1, math.Abs(x1-x0), math.Abs(y1-y0)))
	for i := 0; i <= n; i++ {
		q := float64(i) / float64(n)
		cc.pix(x0+(x1-x0)*q, y0+(y1-y0)*q, c, a)
	}
}

func (cc *coalCanvas) block(x, y, w, h float64, c color.RGBA) {
	for j := 0; j < int(h); j++ {
		for i := 0; i < int(w); i++ {
			cc.pix(x+float64(i), y+float64(j), c, 1)
		}
	}
}

func (cc *coalCanvas) oval(x, y float64, rx, ry int, c color.RGBA, a float64) {
	for j := -ry; j <= ry; j++ {
		b := math.Floor(float64(rx) * math.Sqrt(max(0, 1-float64(j*j)/float64(ry*ry))))
		cc.line(x-b, y+float64(j), x+b, y+float64(j), c, a)
	}
}

func (cc *coalCanvas) poly(pts [][2]float64, fill color.RGBA, edge *color.RGBA, a float64) {
	if len(pts) < 3 {
		return
	}
	minY, maxY := pts[0][1], pts[0][1]
	for _, p := range pts[1:] {
		minY = min(minY, p[1])
		maxY = max(maxY, p[1])
	}
	for y := int(math.Floor(minY)); y < int(math.Ceil(maxY)); y++ {
		yf := float64(y)
		var xs []float64
		for i := range pts {
			p1, p2 := pts[i], pts[(i+1)%len(pts)]
			if (p1[1] <= yf && p2[1] > yf) || (p2[1] <= yf && p1[1] > yf) {
				xs = append(xs, math.Round(p1[0]+(p2[0]-p1[0])*(yf-p1[1])/(p2[1]-p1[1])))
			}
		}
		slices.Sort(xs)
		for i := 0; i+1 < len(xs); i += 2 {
			cc.line(xs[i], yf, xs[i+1], yf, fill, a)
		}
	}
	if edge != nil {
		for i := range pts {
			p1, p2 := pts[i], pts[(i+1)%len(pts)]
			cc.line(p1[0], p1[1], p2[0], p2[1], *edge, 1)
		}
	}
}

func (cc *coalCanvas) post(x, y float64, h int, gold bool) {
	kCol := hexColor("#2a1d22")
	lCol := hexColor("#ffcf71")
	cc.block(x-3, y-float64(h), 7, float64(h+1), kCol)
	cc.block(x-2, y-float64(h)+1, 5, float64(h-1), hexColor("#754331"))
	cc.block(x-2, y-float64(h)+1, 2, float64(h-1), hexColor("#bc7844"))
	if gold {
		cc.oval(x, y-float64(h), 4, 4, kCol, 1)
		cc.oval(x, y-float64(h), 3, 3, hexColor("#c78330"), 1)
		cc.block(x-2, y-float64(h)-2, 3, 3, lCol)
		cc.pix(x-1, y-float64(h)-2, hexColor("#fff4c1"), 1)
		cc.block(x-2, y-3, 5, 2, hexColor("#c28a48"))
	}
}

func paintCoalitionGround(img *image.RGBA) {
	cc := &coalCanvas{img}
	rng := newCoalRNG(478)
	c1, c2, c3, c4 := hexColor("#d5ad78"), hexColor("#e6c48e"), hexColor("#dab57e"), hexColor("#e1bd87")
	for y := range coalitionH {
		for x := range coalitionW {
			d := math.Sin(float64(x)*0.067+math.Sin(float64(y)*0.15)) +
				math.Sin(float64(y)*0.06+float64(x)*0.013) +
				math.Cos(float64(x)*0.032-float64(y)*0.053)
			col := c4
			switch {
			case d > 1.9:
				col = c1
			case d < -1.7:
				col = c2
			case d > 0.22:
				col = c3
			}
			cc.pix(float64(x), float64(y), col, 1)
		}
	}
	sandDark, sandLite := hexColor("#86512b"), hexColor("#fff3b9")
	for range 11500 {
		x, y := float64(rng.next(coalitionW)), float64(rng.next(coalitionH))
		col := sandLite
		if rng.next(2) == 1 {
			col = sandDark
		}
		cc.line(x, y, x+float64(rng.next(4)), y, col, 0.09+float64(rng.next(10))*0.012)
	}
	grassCols := [4]color.RGBA{hexColor("#898242"), hexColor("#ac8d43"), hexColor("#b49b48"), hexColor("#79753e")}
	grassSh := hexColor("#836236")
	grassHi := hexColor("#e9c267")
	for range 140 {
		x, y := rng.next(coalitionW), rng.next(coalitionH)
		if y < 34 || y > 514 || x < 18 || x > 796 || (x < 220 && y > 345) {
			for range 23 {
				a := float64(x + rng.next(27) - 13)
				b := float64(y + rng.next(13) - 6)
				cc.line(a, b, a+3, b, grassSh, 0.55)
				cc.line(a, b, a+float64(rng.next(5)-2), b-float64(rng.next(6)), grassCols[rng.next(4)], 1)
				cc.pix(a-1, b-2, grassHi, 1)
			}
		}
	}
	// Dais & solid staircase ground shadow (no procedural palisade; real game fence sprites are drawn on top).

	// Ground shadow cast by dais and the solid staircase right side.
	p := func(u, v float64) [2]float64 {
		x, y := coalProj(u, v, 0)
		return [2]float64{x, y}
	}
	shCol := hexColor("#432532")
	cc.poly([][2]float64{p(-68, 46), p(68, 46), p(68, -46), p(89, -46), p(89, 46), p(-55, 46)}, shCol, nil, 0.44)
	// Staircase right-side ground shadow tapering down from dais edge to bottom step.
	cc.poly([][2]float64{p(23, 46), p(43, 46), p(31, 94), p(23, 94)}, shCol, nil, 0.42)

	// Red ceremonial carpet leading up to the stairs.
	rug := func(u, v float64) [][2]float64 {
		return [][2]float64{p(-u, 94+v), p(u, 94+v), p(u, 480-v), p(-u, 480-v)}
	}
	kCol := hexColor("#2a1d22")
	lCol := hexColor("#ffcf71")
	e2 := hexColor("#e9a24c")
	e3 := hexColor("#80362d")
	cc.poly(rug(22, 0), hexColor("#8b3029"), &kCol, 1)
	cc.poly(rug(20, 2), hexColor("#bb4631"), &lCol, 1)
	cc.poly(rug(17, 5), hexColor("#9c3024"), &e2, 1)
	cc.poly(rug(16, 6), hexColor("#b6462e"), &e3, 1)
	for _, u := range [2]float64{-12, 12} {
		for _, v := range [2]float64{107, 232} {
			cc.poly([][2]float64{p(u-4, v), p(u, v-4), p(u+4, v), p(u, v+4)}, hexColor("#9b3529"), &lCol, 1)
		}
	}
	rDark, rLite := hexColor("#7e2326"), hexColor("#eb7451")
	for range 630 {
		px, py := coalProj(float64(rng.next(30)-15), float64(103+rng.next(132)), 0)
		col := rLite
		if rng.next(2) == 1 {
			col = rDark
		}
		cc.pix(px, py, col, 0.32)
	}
}

func paintCoalitionDais(img *image.RGBA) {
	cc := &coalCanvas{img}
	rng := newCoalRNG(190)
	kCol := hexColor("#2a1d22")
	lCol := hexColor("#ffcf71")
	p3 := func(u, v, z float64) [2]float64 {
		x, y := coalProj(u, v, z)
		return [2]float64{x, y}
	}

	// Dais front (SW, v=46) and right (SE, u=68) timber walls.
	trimCols := [4]color.RGBA{hexColor("#42262a"), hexColor("#6b3827"), hexColor("#975239"), hexColor("#cf8652")}
	for side := range 2 {
		w := 68.0
		fill := hexColor("#915335")
		hi := hexColor("#cf8951")
		if side == 1 {
			w = 46.0
			fill = hexColor("#603733")
			hi = hexColor("#945335")
		}
		F := func(u, z float64) [2]float64 {
			if side == 1 {
				return p3(68, u, z)
			}
			return p3(u, 46, z)
		}
		cc.poly([][2]float64{F(-w, 0), F(w, 0), F(w, 38), F(-w, 38)}, fill, &kCol, 1)
		for i := -w + 2; i < w; i += 6 {
			a0, a1 := F(i, 0), F(i, 38)
			cc.line(a0[0], a0[1], a1[0], a1[1], hexColor("#492b27"), 1)
			b0, b1 := F(i+1, 0), F(i+1, 38)
			cc.line(b0[0], b0[1], b1[0], b1[1], hi, 1)
			for range 5 {
				az := float64(rng.next(28) + 4)
				g0, g1 := F(i+2+float64(rng.next(3)), az), F(i+3, az+3)
				cc.line(g0[0], g0[1], g1[0], g1[1], hexColor("#3e2230"), 0.25)
			}
		}
		for _, iz := range [2]float64{3, 32} {
			for k := range 4 {
				t0, t1 := F(-w, iz+float64(k)), F(w, iz+float64(k))
				cc.line(t0[0], t0[1], t1[0], t1[1], trimCols[k], 1)
			}
		}
		for i := -w; i <= w; i += w / 2 {
			pt := F(i, 0)
			cc.post(pt[0], pt[1], 46, false)
			for _, jz := range [2]float64{5, 37} {
				cc.block(pt[0]-2, pt[1]-jz, 4, 4, hexColor("#4b2522"))
				cc.block(pt[0]-1, pt[1]-jz, 2, 2, lCol)
			}
		}
	}

	// Dais top wooden deck (z = 38).
	T := func(u, v float64) [2]float64 { return p3(u, v, 38) }
	cc.poly([][2]float64{T(-68, 46), T(68, 46), T(68, -46), T(-68, -46)}, hexColor("#c5844d"), &kCol, 1)
	for u := -66.0; u < 68; u += 5 {
		a0, a1 := T(u, -45), T(u, 45)
		cc.line(a0[0], a0[1], a1[0], a1[1], hexColor("#935332"), 1)
		b0, b1 := T(u+1, -45), T(u+1, 45)
		cc.line(b0[0], b0[1], b1[0], b1[1], hexColor("#e6a463"), 1)
		for range 9 {
			v := float64(rng.next(81) - 44)
			g0, g1 := T(u+3, v), T(u+3, v+float64(rng.next(8)))
			cc.line(g0[0], g0[1], g1[0], g1[1], hexColor("#814128"), 0.33)
		}
	}
	e0, e1 := T(-68, 46), T(68, 46)
	cc.line(e0[0], e0[1], e1[0], e1[1], hexColor("#ffe0a0"), 1)

	// Deck balustrades on back (-v), right (+u), and left (-u) edges.
	railCols := [5]color.RGBA{kCol, hexColor("#6c4032"), hexColor("#925036"), hexColor("#d69a57"), kCol}
	for _, fn := range []func(u, z float64) [2]float64{
		func(u, z float64) [2]float64 { return p3(u, -44, z) },
		func(u, z float64) [2]float64 { return p3(65, u*2/3, z) },
		func(u, z float64) [2]float64 { return p3(-65, u*2/3, z) },
	} {
		for j := range 5 {
			r0, r1 := fn(-65, 49+float64(j)), fn(65, 49+float64(j))
			cc.line(r0[0], r0[1], r1[0], r1[1], railCols[j], 1)
		}
		for _, u := range [5]float64{-65, -32, 0, 32, 65} {
			pt := fn(u, 38)
			cc.post(pt[0], pt[1], 17, true)
		}
	}

	// Solid wooden staircase from dais front (v=46, z=38) down to ground (v=94, z=0).
	// First fill the entire solid right-side cheek wall (u=+23) from each step down to z=0
	// so the staircase is solidly grounded with no hollow gap underneath.
	sideDark := hexColor("#603733")
	sidePlankSeam := hexColor("#492b27")
	sidePlankHi := hexColor("#854c34")
	for j := range 6 {
		v0 := 46.0 + float64(j)*8
		v1 := v0 + 8
		topZ := 38.0 - float64(j)*6
		// Solid timber right cheek (u=+23, from z=0 up to step topZ).
		cc.poly([][2]float64{p3(23, v0, 0), p3(23, v1, 0), p3(23, v1, topZ), p3(23, v0, topZ)}, sideDark, &kCol, 1)
		// Vertical plank seam + highlight inside each step column on the right cheek.
		vm := v0 + 4
		s0, s1 := p3(23, vm, 1), p3(23, vm, topZ-1)
		cc.line(s0[0], s0[1], s1[0], s1[1], sidePlankSeam, 1)
		h0, h1 := p3(23, vm+1, 1), p3(23, vm+1, topZ-1)
		cc.line(h0[0], h0[1], h1[0], h1[1], sidePlankHi, 1)
	}
	// Horizontal wooden baseboard trim along the foot of the staircase right wall (z=0..3).
	for k := range 3 {
		b0, b1 := p3(23, 46, float64(k)), p3(23, 94, float64(k))
		cc.line(b0[0], b0[1], b1[0], b1[1], trimCols[k], 1)
	}
	// Sloped timber stringer beam bracing the right flank of the stairs.
	for dz := 0.0; dz < 4; dz++ {
		st0, st1 := p3(23, 46, 38-dz), p3(23, 94, 4-dz)
		cc.line(st0[0], st0[1], st1[0], st1[1], trimCols[int(dz)], 1)
	}
	// Grounded corner post at the foot of the right cheek (u=23, v=94).
	footPost := p3(23, 94, 0)
	cc.post(footPost[0], footPost[1], 12, false)

	// Step treads and front risers (step 5 extends all the way down to z=0).
	treadFill := hexColor("#d18e55")
	treadEdge := hexColor("#7c4231")
	riserFill := hexColor("#79432e")
	riserHi := hexColor("#ffca78")
	riserMid := hexColor("#a55d38")
	for j := range 6 {
		v0 := 46.0 + float64(j)*8
		topZ := 38.0 - float64(j)*6
		drop := 6.0
		if j == 5 {
			drop = topZ // rest cleanly on z=0
		}
		Q := func(u, dv, dz float64) [2]float64 { return p3(u, v0+dv, topZ-dz) }
		cc.poly([][2]float64{Q(-23, 0, 0), Q(23, 0, 0), Q(23, 8, 0), Q(-23, 8, 0)}, treadFill, &treadEdge, 1)
		cc.poly([][2]float64{Q(-23, 8, 0), Q(23, 8, 0), Q(23, 8, drop), Q(-23, 8, drop)}, riserFill, &kCol, 1)
		l0, l1 := Q(-23, 8, 0), Q(23, 8, 0)
		cc.line(l0[0], l0[1], l1[0], l1[1], riserHi, 1)
		m0, m1 := Q(-23, 8, 2), Q(23, 8, 2)
		cc.line(m0[0], m0[1], m1[0], m1[1], riserMid, 1)
	}
}

func buildCoalitionBannerFrame(col color.RGBA, h float64, frame int) *ebiten.Image {
	hPx := int(math.Round(h * coalitionScale))
	iw, ih := 48, hPx+16
	img := image.NewRGBA(image.Rect(0, 0, iw, ih))
	cc := &coalCanvas{img}
	kCol := hexColor("#2a1d22")
	lCol := hexColor("#ffcf71")
	shCol := hexColor("#39162a")

	px, py := 40.0, float64(hPx+8)
	top := py - float64(hPx)
	phase := float64(frame) * math.Pi / 8
	cc.block(px-1, top, 3, py-top, kCol)
	cc.block(px, top, 1, py-top, hexColor("#b47843"))
	for i := 2; i < 35; i++ {
		fi := float64(i)
		b := top + 2 + math.Round(math.Sin(fi*0.25-phase)*(0.3+fi*0.1)-fi*0.16+math.Sin(fi*0.12-phase)*fi*0.04)
		for j := range 21 {
			fj := float64(j)
			l := 31 + int(math.Round(1.8*math.Sin(phase-1))) - int(math.Round(3*math.Sin(fj*0.5)+min(fj, 20-fj)*0.5))
			if i > l {
				continue
			}
			cc.pix(px-fi, b+fj, col, 1)
			cc.pix(px-fi, b+fj, shCol, 0.16+0.14*math.Sin(fi*0.36+fj*0.09-phase))
			if j == 0 || j == 20 || i == l {
				cc.pix(px-fi, b+fj, kCol, 1)
			}
			if (j == 2 || j == 18 || i == 5) && i < l-2 {
				cc.pix(px-fi, b+fj, lCol, 0.75)
			}
		}
	}
	cc.oval(px, top-1, 3, 3, kCol, 1)
	cc.oval(px, top-1, 2, 2, hexColor("#db8b2a"), 1)
	cc.pix(px-1, top-2, lCol, 1)
	return ebiten.NewImageFromImage(img)
}

func buildYuanShaoSword() *ebiten.Image {
	img := image.NewRGBA(image.Rect(0, 0, 28, 36))
	cc := &coalCanvas{img}
	kCol := hexColor("#2a1d22")
	ox, oy := 20.0, 32.0
	for j := 0; j <= 10; j++ {
		bx := ox - 8 - float64(j/2)
		by := oy - 15 - float64(j)
		cc.block(bx-1, by, 3, 1, kCol)
		blade := hexColor("#f1faff")
		if j%2 == 1 {
			blade = hexColor("#bdd4dd")
		}
		cc.pix(bx, by, blade, 1)
	}
	cc.pix(ox-13, oy-26, kCol, 1)
	cc.line(ox-10, oy-13, ox-5, oy-16, kCol, 1)
	cc.line(ox-10, oy-14, ox-6, oy-16, hexColor("#e6aa41"), 1)
	cc.block(ox-7, oy-13, 2, 2, hexColor("#dfa36b"))
	return ebiten.NewImageFromImage(img)
}
