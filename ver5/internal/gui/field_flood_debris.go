package gui

import (
	"image"
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
)

// Flotsam on a flood (a scene map's flooded ground, scenemap.Flood): planks, straw bundles, baskets and barrels the
// water lifted off the town, each riding where it lies — drifting a few pixels to and fro, bobbing, the bottom of it
// under the water and a broken rim of foam round it. Laid evenly by the map: in each block of floatBlock x floatBlock
// small tiles, at most one, at a spot of open water the block picks, kept clear of what stands in the flood.
const (
	floatBlock = 8   // small tiles a side of the block that holds at most one piece
	floatShare = 3   // of every 5 blocks, how many try to hold one
	floatClear = 2.0 // small tiles kept clear round an object's anchor
	floatLoopS = 2.56
)

// floatArt are the pieces, one glyph a pixel: o outline, b l wood, y Y straw, k K wicker.
var floatArt = [][]string{
	{"....oooo..........",
		"..oobbbboooo......",
		".obllbbbbbbboooo..",
		"..oobbbbbbbbbbbbo.",
		"......ooooobbbbo..",
		"...........oooo..."},
	{"..........oooo....",
		"......ooookbbbo...",
		"..ooookbbbbbbo....",
		".obbbbbblboo......",
		"..obbboooo........",
		"...ooo............"},
	{"..oooooo..",
		".oyYyyYyo.",
		"oyyYyyyYyo",
		"oYyyoyyyyo",
		".oyyyyYyo.",
		"..oooooo.."},
	{"..ooooo..",
		".okKkKko.",
		"okkKkkKko",
		"oKkkKkkKo",
		".okkkkko.",
		"..ooooo.."},
	{"..oooo..",
		".obbbbo.",
		"oolllloo",
		"obbbbbbo",
		"oolllloo",
		".oooooo."},
}

var floatPalette = map[byte]color.RGBA{
	'o': {58, 40, 26, 255}, 'b': {132, 92, 54, 255}, 'l': {172, 128, 80, 255}, 'y': {190, 164, 88, 255},
	'Y': {222, 200, 120, 255}, 'k': {112, 80, 48, 255}, 'K': {150, 112, 70, 255},
}

// floater is one piece of flotsam: its art, where it rides (canvas pixels, its top left at rest) and its own time.
type floater struct {
	art   int
	x, y  float64
	phase float64
	amp   float64
}

// floatFrames are the pictures of piece art at each of the flood's frames: the rim of foam flickers.
func (a *Assets) floatFrames(art int) []*ebiten.Image {
	if a.floats == nil {
		a.floats = map[int][]*ebiten.Image{}
	}
	if fr, ok := a.floats[art]; ok {
		return fr
	}
	rows := floatArt[art]
	aw, ah := 0, len(rows)
	for _, r := range rows {
		aw = max(aw, len(r))
	}
	foam := hexColor(a.SceneRules.Rules.Flood.Foam)
	w, h := aw+4, ah
	var out []*ebiten.Image
	for k := range floodFrames {
		pix := make([]byte, w*h*4)
		put := func(x, y int, c color.RGBA, alpha float64) { // over what is there
			i := 4 * (y*w + x)
			for j, v := range []uint8{c.R, c.G, c.B} {
				pix[i+j] = uint8(float64(v)*alpha + float64(pix[i+j])*(1-alpha) + .5)
			}
			pix[i+3] = uint8(255*alpha + float64(pix[i+3])*(1-alpha) + .5)
		}
		for x := range w { // the rim, two rows where the piece meets the water
			if (x+k)%3 != 0 {
				put(x, h-2, foam, .7)
			}
			if (x+k)%4 == 0 {
				put(x, h-1, foam, .35)
			}
		}
		for y, r := range rows {
			alpha := 1.0
			if y >= ah-2 {
				alpha = .4 // under the water
			}
			for x := range len(r) {
				if c, ok := floatPalette[r[x]]; ok {
					put(x+2, y, c, alpha)
				}
			}
		}
		img := ebiten.NewImage(w, h)
		img.WritePixels(pix)
		out = append(out, img)
	}
	a.floats[art] = out
	return out
}

// layFloaters scatters the flotsam over the open water of the field's scene map, at canvas offset (ox, oy).
func (f *Field) layFloaters(ox, oy float64) {
	m := f.Map.SceneMap
	if m == nil || f.A.SceneRules == nil {
		return
	}
	glyphs := f.A.SceneRules.Rules.Flood.Glyphs
	if glyphs == "" {
		return
	}
	wet := func(u, v int) bool {
		return m.Inside(u, v) && strings.IndexByte(glyphs, m.Glyph(u, v)) >= 0 && m.Step(u, v) == 0
	}
	for by := 0; by < m.H(); by += floatBlock {
		for bx := 0; bx < m.W(); bx += floatBlock {
			h := hashInt(bx*31+7, by*17+3)
			if h%5 >= floatShare {
				continue
			}
			u, v := m.Origin[0]+bx+int(h/5%floatBlock), m.Origin[1]+by+int(h/40%floatBlock)
			if !wet(u, v) || !wet(u-1, v) || !wet(u+1, v) || !wet(u, v-1) || !wet(u, v+1) {
				continue
			}
			open := true
			for _, ob := range m.Objects {
				if math.Hypot(float64(ob.U-u), float64(ob.V-v)) < floatClear {
					open = false
					break
				}
			}
			if !open {
				continue
			}
			g := hashInt(u*13+5, v*29+11)
			cx, cy := 16*(u-v), 8*(u+v+1)
			f.floaters = append(f.floaters, floater{art: int(g % uint32(len(floatArt))), x: ox + float64(cx) - 8,
				y: oy + float64(cy) - 4, phase: float64(g>>8%1000) / 1000, amp: 2 + float64(g>>4%3)/2})
		}
	}
}

// floaterItems are the flotsam in view, each drawn among what stands in the flood by where it rides.
func (f *Field) floaterItems() []drawItem {
	k := int(f.clockMS/floodFrameMS) % floodFrames
	t := math.Mod(f.clockMS/1000/floatLoopS, 1)
	var items []drawItem
	for i := range f.floaters {
		p := &f.floaters[i]
		img := f.A.floatFrames(p.art)[k]
		s := 2 * math.Pi * (t + p.phase)
		x := math.Round(p.x + p.amp*math.Sin(s))
		y := math.Round(p.y + p.amp*.5*math.Sin(s) + .8*math.Sin(2*s+1))
		r := img.Bounds().Add(image.Pt(int(x), int(y)))
		if !f.DrawBounds.Empty() && !r.Overlaps(f.DrawBounds) {
			continue
		}
		items = append(items, drawItem{y: float64(r.Max.Y) - 2, rect: r, draw: func() {
			op := &ebiten.DrawImageOptions{}
			f.shadeScenery(f.Canvas, op, x, float64(r.Max.Y))
			op.GeoM.Translate(x, y)
			f.renderOp(f.Canvas, op)
			f.Canvas.DrawImage(img, op)
		}})
	}
	return items
}
