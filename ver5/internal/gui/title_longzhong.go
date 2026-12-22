package gui

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"srpg/internal/content"
	"srpg/internal/scenes"
	"srpg/internal/sprite"
)

const titleLongzhongFrames = 480

// longzhongSceneDef builds the real-time Longzhong (융중의 봄) title scene:
// Liu Bei waiting at the cottage yard while Guan Yu and Zhang Fei wait on the road,
// matching c24-c05 on S_vil_peace with spring grass tint.
func longzhongSceneDef(names [3]string) *scenes.Scene {
	return &scenes.Scene{
		Map:   "S_vil_peace",
		Nodes: []string{"title-longzhong"},
		Grass: &content.GrassTint{Sat: 1.1, Val: 1},
		Cast: map[string]scenes.Actor{
			names[0]: {At: []float64{4, 2}, Face: "NE", Hold: true},
			names[1]: {At: []float64{5, 4}, Face: "NE", Hold: true},
			names[2]: {At: []float64{4, 4}, Face: "NE", Hold: true},
		},
	}
}

func (g *Game) openLongzhong() {
	def := longzhongSceneDef(g.reel.reel.Longzhong)
	g.openScene(def)
	g.scene.node, g.scene.held = def.Nodes[0], map[string]bool{}
	g.scene.fade = 0
}

// drawLongzhong renders the Longzhong spring title screen live at native 1x
// through g.drawSceneMap (FilterPixelated), with breathing, sun rays, and bamboo leaves.
func (g *Game) drawLongzhong(dst *ebiten.Image) {
	s := g.scene
	if s == nil || g.field == nil {
		return
	}
	names := g.reel.reel.Longzhong
	yu := s.actors[names[0]]
	if yu == nil {
		return
	}
	vp := g.battleViewport()
	vw, vh := float64(vp.Dx()), float64(vp.Dy())
	ux, uy := g.field.Center(yu.u, yu.v)

	if portrait {
		// Frame the three brothers cleanly above the portrait title & menu.
		g.zoom = max(vw/210, vh/420)
		g.camX = ux - 16
		g.camY = uy + 56
	} else {
		// Match the approved 640x425 scenic framing (exact zoom=2 on 1280x850), showing more bamboo grove on wider screens.
		g.zoom = max(vw/640, vh/425)
		if vw/vh > 1.55 {
			g.zoom = vh / 425
		}
		g.camX = ux + 55
		g.camY = uy + 8
	}

	f := int(math.Round(g.reel.t*60)) % titleLongzhongFrames
	phase := float64(f) / titleLongzhongFrames

	var original [3]*sprite.Art

	for i, name := range names {
		v := s.actors[name]
		if v == nil || v.art == nil {
			continue
		}
		original[i] = v.art
		n := (f*[3]int{3, 4, 5}[i] + [3]int{70, 270, 390}[i]) % titleLongzhongFrames
		if n >= 250 && n < 435 {
			v.art = v.art.Variant("spring-breath", longzhongBreathe)
		}
		if i == 2 && (f >= 174 && f < 205 || f >= 361 && f < 384) {
			v.art = v.art.Variant("spring-lean", longzhongLean)
		}
	}

	effects, clock := s.effects, g.clockMS
	s.effects = nil
	// Four eight-frame tree sway cycles. The breeze gathers, then eases.
	g.clockMS = 1280 * (4*phase - .08*math.Sin(4*math.Pi*phase))
	g.drawSceneMap(dst, nil)
	g.clockMS, s.effects = clock, effects

	for i, name := range names {
		if original[i] != nil {
			s.actors[name].art = original[i]
		}
	}

	inWorld(func() {
		g.drawSunRays(dst, ux, uy, 6+3.5*math.Sin(2*math.Pi*phase))
		// Anchor the drifting bamboo blades in world coordinates across the bamboo grove above the yard.
		g.drawLongzhongBamboo(dst, ux+55-320, uy+8-212, g.reel.t*10)
	})
}

// Keep the feet and the bottom of the robe unchanged while breathing.
func longzhongBreathe(img *image.RGBA, cell, pivot [2]int) {
	for y := 0; y < img.Bounds().Dy(); y += cell[1] {
		for j := y + pivot[1] - 7; j > y; j-- {
			copy(img.Pix[j*img.Stride:(j+1)*img.Stride], img.Pix[(j-1)*img.Stride:j*img.Stride])
		}
	}
}

func longzhongLean(img *image.RGBA, cell, pivot [2]int) {
	for y := 0; y < img.Bounds().Dy(); y += cell[1] {
		for j := y; j <= y+pivot[1]-12; j++ {
			line := img.Pix[j*img.Stride : (j+1)*img.Stride]
			copy(line, line[4:])
		}
	}
}

var longzhongBlades = [][]string{
	{"     +#", "   ++#", " ++##", "##"},
	{"  ++++", "##+++##", "  ##"},
	{"##", " ++##", "   ++#", "     #"},
	{"  ++++#", "##"},
	{"   +", "  +#", " +#", " #", "#"},
}

func (g *Game) drawLongzhongBamboo(dst *ebiten.Image, originX, originY, step float64) {
	paths := [][3]int{
		{183, 24, 0}, {212, 38, 5}, {276, 34, 10}, {315, 46, 19},
		{396, 39, 23}, {360, 52, 34}, {182, 42, 40}, {210, 28, 44},
		{304, 47, 51}, {250, 28, 60}, {151, 12, 69}, {353, 21, 75},
	}
	keys := [][4]int{
		{0, 0, 0, 0}, {5, -7, 8, 4}, {10, -22, 17, 3}, {14, -32, 14, 1},
		{17, -34, 14, 2}, {23, -30, 27, 2}, {28, -29, 39, 4}, {35, -46, 50, 0},
		{39, -60, 48, 3}, {42, -64, 49, 1}, {49, -60, 63, 2}, {53, -63, 74, 4},
		{60, -81, 83, 0}, {64, -87, 82, 3}, {69, -90, 84, 1}, {79, -90, 84, 1},
	}
	z := g.zoom
	for i, p := range paths {
		t := math.Mod(step+80-float64(p[2]), 80)
		if t >= 69 {
			continue
		}
		a, b := keys[0], keys[1]
		for j := 1; j < len(keys); j++ {
			a, b = keys[j-1], keys[j]
			if t < float64(b[0]) {
				break
			}
		}
		lerp := func(k int) float64 {
			return float64(a[k]) + float64(b[k]-a[k])*min(1, (t-float64(a[0]))/float64(b[0]-a[0]))
		}
		wx := originX + (float64(p[0])+lerp(1)*float64(7+i%5)/10)*640.0/450.0
		wy := originY + (float64(p[1])+lerp(2)*float64(9+i%4)/10)*425.0/300.0
		shape := longzhongBlades[a[3]]
		alpha := uint8(min(5, t, 69-t) * 51)
		x0, y0 := g.toScreen(wx, wy)
		for j, row := range shape {
			for k, c := range row {
				if c == ' ' {
					continue
				}
				ink := color.NRGBA{46, 78, 48, alpha}
				if c == '+' {
					ink = color.NRGBA{118, 150, 84, alpha}
					if i%3 == 0 {
						ink = color.NRGBA{178, 184, 112, alpha}
					}
				}
				rect(dst, float32(x0+float64(k)*z), float32(y0+float64(j)*z), float32(z), float32(z), ink)
			}
		}
	}
}
