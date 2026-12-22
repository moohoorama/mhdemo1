package gui

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"srpg/internal/content"
	"srpg/internal/mapedit"
	"srpg/internal/sprite"
)

const (
	changbanFrames = 480
	changbanW      = 408
	changbanH      = 272
)

// titleChangban renders the Changban bridge standoff (장판교) live at 1x pixel art
// using the game's real river/bridge map tiles, swaying broad trees, and unit sprites.
type titleChangban struct {
	field   *Field
	canvas  *ebiten.Image
	shade   *ebiten.Image
	ox, oy  float64 // offset placing cell (16,16) at (110,202)
	guards  *sprite.Art
	riders  *sprite.Art
	leaders map[[2]int]*sprite.Art
	hero    *sprite.Art
}

type changbanActor struct {
	y, x, kind int
}

var changbanActors = []changbanActor{
	{1, 164, 0}, {2, 351, 0}, {3, 122, 0}, {4, 309, 0}, {5, 80, 0}, {6, 267, 0}, {7, 38, 0}, {8, 225, 0},
	{9, -4, 0}, {10, 183, 0}, {10, 412, 0}, {12, 141, 0}, {12, 370, 0}, {14, 99, 0}, {14, 328, 0}, {16, 57, 0},
	{16, 286, 0}, {18, 15, 0}, {18, 244, 0}, {20, 202, 0}, {20, 431, 0}, {22, 160, 0}, {22, 389, 0}, {24, 118, 0},
	{24, 347, 0}, {26, 76, 0}, {26, 305, 0}, {28, 34, 0}, {28, 263, 0}, {30, -8, 0}, {30, 221, 0}, {31, 408, 0},
	{32, 179, 0}, {33, 366, 0}, {34, 137, 0}, {35, 324, 0}, {36, 95, 0}, {37, 282, 0}, {38, 53, 0}, {39, 240, 0},
	{40, 11, 0}, {40, 427, 0}, {41, 198, 0}, {42, 385, 0}, {43, 156, 0}, {44, 343, 0}, {45, 114, 0}, {46, 301, 0},
	{47, 72, 0}, {48, 259, 0}, {49, 30, 0}, {50, 217, 0}, {52, 175, 0}, {52, 404, 0}, {54, 133, 0}, {54, 362, 0},
	{56, 91, 0}, {56, 320, 0}, {58, 49, 0}, {58, 278, 0}, {60, 236, 0}, {62, 423, 0}, {64, 152, 0}, {64, 381, 0},
	{66, 12, 3}, {66, 110, 0}, {66, 339, 0}, {68, 68, 0}, {68, 297, 0}, {70, 255, 0}, {73, 400, 0}, {75, 358, 0},
	{76, 129, 0}, {77, 316, 0}, {78, 41, 4}, {78, 87, 0}, {79, 274, 0}, {82, 419, 0}, {84, 377, 0}, {86, 178, 1},
	{86, 335, 0}, {87, 106, 0}, {88, 293, 0}, {90, 68, 3}, {94, 396, 0}, {96, 354, 0}, {98, 312, 0}, {104, 415, 0},
	{106, 220, 1}, {106, 373, 0}, {108, 331, 0}, {110, 132, 1}, {115, 392, 0}, {117, 350, 0}, {124, 411, 0}, {126, 369, 0},
	{127, 260, 1}, {130, 172, 1}, {134, 430, 0}, {136, 388, 0}, {146, 407, 0}, {148, 302, 1}, {150, 214, 1}, {155, 426, 0},
	{166, 403, 0}, {168, 342, 1}, {171, 254, 1}, {176, 422, 0}, {178, 380, 0}, {188, 399, 0}, {190, 357, 0}, {192, 296, 1},
	{197, 418, 0}, {199, 376, 0}, {201, 334, 0}, {202, 110, 2}, {208, 395, 0}, {210, 353, 0}, {218, 414, 0}, {220, 372, 0},
	{230, 391, 0}, {239, 410, 0}, {248, 429, 0},
}

func (g *Game) newTitleChangban() *titleChangban {
	doc := &mapedit.Document{
		Version: 2,
		Grass:   &content.GrassTint{Hue: 14, Sat: 1.3, Val: 0.86},
		Play:    content.MapRect{X: 0, Y: 0, W: 32, H: 32},
		Visual:  content.MapRect{X: -4, Y: -4, W: 40, H: 40},
		Cells:   make(map[string]string, 40*40),
	}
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
			switch {
			case bank <= 2 && u == 16:
				doc.Cells[fmt.Sprintf("%d,%d", u, v)] = "wb-"
			case bank <= 2:
				doc.Cells[fmt.Sprintf("%d,%d", u, v)] = "w--"
			case du <= 1:
				doc.Cells[fmt.Sprintf("%d,%d", u, v)] = "d--"
			default:
				doc.Cells[fmt.Sprintf("%d,%d", u, v)] = "g--"
			}
		}
	}
	art := artFromDocument(doc, g.S.Data)
	f := NewField(g.assets, art)
	cx, cy := f.Center(16, 16)

	// Build crisp oval ground shadows once on a 1x RGBA buffer.
	shRGBA := image.NewRGBA(image.Rect(0, 0, changbanW, changbanH))
	radii := [5]int{7, 12, 12, 16, 16}
	for _, a := range changbanActors {
		paintAlphaEllipse(shRGBA, a.x+1, a.y, radii[a.kind]+1, 4, color.NRGBA{16, 17, 27, 99})
	}

	cast := g.reel.reel.Changban
	c := &titleChangban{
		field:   f,
		canvas:  ebiten.NewImage(changbanW, changbanH),
		shade:   ebiten.NewImageFromImage(shRGBA),
		ox:      110 - cx,
		oy:      202 - cy,
		guards:  g.assets.Lib.Art(cast.Guard, nil),
		riders:  g.assets.Lib.Art(cast.Rider, nil),
		leaders: map[[2]int]*sprite.Art{},
		hero:    g.assets.Lib.Art(cast.Hero, g.palette(cast.Faction, content.Look{})),
	}

	// Three leading Wei commanders opposite the bridge with distinct armour, mount, and trim.
	type leaderSpec struct {
		pos       [2]int
		iron      [3]color.RGBA
		horseSkin [3]color.RGBA
		trim      color.RGBA
	}
	hex := func(s string) color.RGBA { return hexColor(s) }
	for _, ls := range []leaderSpec{
		{
			[2]int{130, 172},
			[3]color.RGBA{hex("#fff3d0"), hex("#c3b69b"), hex("#766248")},
			[3]color.RGBA{hex("#f5edda"), hex("#cdc2ae"), hex("#857c70")},
			hex("#bd5734"),
		},
		{
			[2]int{150, 214},
			[3]color.RGBA{hex("#fff4b2"), hex("#e0b553"), hex("#926022")},
			[3]color.RGBA{hex("#626172"), hex("#383846"), hex("#202026")},
			hex("#d03030"),
		},
		{
			[2]int{171, 254},
			[3]color.RGBA{hex("#eaf6ff"), hex("#92b1c6"), hex("#425775")},
			[3]color.RGBA{hex("#da8456"), hex("#b0502a"), hex("#653328")},
			hex("#dbac4e"),
		},
	} {
		pal := sprite.Palette{
			"iron":      ls.iron[:],
			"horseSkin": ls.horseSkin[:],
			"themeA":    {ls.trim, ls.trim, ls.trim},
			"themeC":    {ls.trim, ls.trim, ls.trim},
			"saddle":    {ls.trim, ls.trim, ls.trim},
		}
		c.leaders[ls.pos] = g.assets.Lib.Art(cast.Rider, pal)
	}
	return c
}

func (c *titleChangban) dispose() {
	if c == nil {
		return
	}
	if c.field != nil {
		c.field.dispose()
		c.field = nil
	}
	if c.canvas != nil {
		c.canvas.Deallocate()
		c.canvas = nil
	}
	if c.shade != nil {
		c.shade.Deallocate()
		c.shade = nil
	}
}

func (c *titleChangban) draw(dst *ebiten.Image, g *Game, sec float64) {
	if c == nil || c.field == nil {
		return
	}
	t := int(math.Round(sec*60)) % changbanFrames
	if t < 0 {
		t += changbanFrames
	}
	waterFrame := (t * 8 / 60) % 8
	ms := float64(waterFrame) * float64(c.field.A.Animations["water"].MS)
	c.field.Draw(ms, nil, nil)

	c.canvas.Clear()
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(c.ox, c.oy)
	c.canvas.DrawImage(c.field.Canvas, op)
	c.canvas.DrawImage(c.shade, nil)

	broad0 := g.assets.Anims["stree_broad_0"].Frames
	broad1 := g.assets.Anims["stree_broad_1"].Frames

	for _, a := range changbanActors {
		phase := ((a.x*73+a.y*127)%changbanFrames + changbanFrames) % changbanFrames
		switch a.kind {
		case 3, 4:
			frames := broad0
			if a.kind == 4 {
				frames = broad1
			}
			if len(frames) == 0 {
				continue
			}
			idx := ((t*6 - floorDiv(a.x, 3)) * 8 / changbanFrames)
			idx = ((idx % len(frames)) + len(frames)) % len(frames)
			drawNativeSprite(c.canvas, frames[idx], float64(a.x), float64(a.y), 1)
		case 0:
			if c.guards == nil {
				continue
			}
			cycles := 4 + phase%4
			step := ((t*cycles + phase) * 4 / changbanFrames) % 4
			drawNativeSprite(c.canvas, Sprite{c.guards.Frame("SW", "idle", step), c.guards.Pivot[0], c.guards.Pivot[1]}, float64(a.x), float64(a.y), 1)
		case 1:
			art := c.riders
			if lead, ok := c.leaders[[2]int{a.y, a.x}]; ok && lead != nil {
				art = lead
			}
			if art == nil {
				continue
			}
			cycles := 5 + phase%3
			step := ((t*cycles + phase) * 4 / changbanFrames) % 4
			drawNativeSprite(c.canvas, Sprite{art.Frame("SW", "idle", step), art.Pivot[0], art.Pivot[1]}, float64(a.x), float64(a.y), 1)
		case 2:
			if c.hero == nil {
				continue
			}
			anim, step := "idle", (t*24/changbanFrames)%4
			if t >= 182 && t < 250 {
				anim = "block"
				step = 0
				for _, b := range [3]int{190, 203, 241} {
					if t >= b {
						step++
					}
				}
			}
			drawNativeSprite(c.canvas, Sprite{c.hero.Frame("NE", anim, step), c.hero.Pivot[0], c.hero.Pivot[1]}, float64(a.x), float64(a.y), 1)
		}
	}

	drawTitleCanvas(dst, c.canvas, titleCanvasSpec{
		focusX:        311.0 / 2.0, // 155.5 in 408x272 native space
		portraitYMode: 1,
		portraitY:     -0.35,
		fadeBottom:    true,
	})
}

// paintAlphaEllipse alpha-blends a filled pixel ellipse into an RGBA image.
func paintAlphaEllipse(img *image.RGBA, cx, cy, rx, ry int, c color.NRGBA) {
	if rx <= 0 || ry <= 0 || c.A == 0 {
		return
	}
	b := img.Bounds()
	sa := float64(c.A) / 255
	for dy := -ry; dy <= ry; dy++ {
		y := cy + dy
		if y < b.Min.Y || y >= b.Max.Y {
			continue
		}
		span := int(math.Floor(float64(rx) * math.Sqrt(max(0, 1-float64(dy*dy)/float64(ry*ry)))))
		for dx := -span; dx <= span; dx++ {
			x := cx + dx
			if x < b.Min.X || x >= b.Max.X {
				continue
			}
			i := img.PixOffset(x, y)
			da := float64(img.Pix[i+3]) / 255
			oa := sa + da*(1-sa)
			if oa <= 0 {
				continue
			}
			blend := func(src, dst uint8) uint8 {
				return uint8(math.Round((float64(src)*sa + float64(dst)*(1-sa)) / oa))
			}
			// Ebiten NewImageFromImage expects premultiplied RGBA when using image.RGBA.
			r := uint8(math.Round(float64(c.R)*sa + float64(img.Pix[i])*(1-sa)))
			g := uint8(math.Round(float64(c.G)*sa + float64(img.Pix[i+1])*(1-sa)))
			bl := uint8(math.Round(float64(c.B)*sa + float64(img.Pix[i+2])*(1-sa)))
			_ = blend
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = r, g, bl, uint8(math.Round(oa*255))
		}
	}
}
