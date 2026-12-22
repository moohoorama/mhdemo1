package gui

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// The air of a village burning down, as the Xuzhou title has it (title_xuzhou.go): what rises off a burning house,
// the embers over everything and the dark closing in at the screen's edge. The flames themselves are the house's
// (scene.json attachments of the *_ablaze props), so they stand behind whoever stands before it.

// blaze draws the glow, the sparks and the long violet smoke of a house burning at canvas point (x, y).
func (g *Game) blaze(dst *ebiten.Image, x, y, t float64) {
	y -= 14
	g.assets.effect("campfire_glow").drawAlpha(dst, 0, x, y-8, g.toScreen, g.zoom, .45+.1*math.Sin(t*5+x))
	seed := int(math.Abs(x))*7 + int(math.Abs(y))
	for i := range 12 {
		q := math.Mod(hash3(seed, i, 1)+t*.2, 1)
		g.spark(dst, x+hash3(seed, i, 2)*38-16-q*32, y-9-70*q, 2, 2, color.NRGBA{255, 179, 66, uint8(240 * (1 - q))})
	}
	frames := g.assets.Anims["smoke"].Frames
	for i := 0; i < 16 && len(frames) > 0; i++ {
		q := math.Mod(float64(i)/16+t*.1+x*.003, 1)
		s := frames[min(len(frames)-1, int(q*float64(len(frames))))]
		px := x - 72*math.Pow(q, 1.35) + math.Sin(q*14+t*.6+x)*q*16 + math.Sin(float64(i*5))*6
		k := (1.1 + q*2.1) * g.zoom
		sx, sy := g.toScreen(px, y-22-q*114)
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(-s.PivotX, -s.PivotY)
		op.GeoM.Scale(k, k)
		op.GeoM.Translate(sx, sy)
		op.ColorScale.Scale(.26, .21, .24, float32(.36*(1-q)))
		drawScaled(dst, s.Image, op)
	}
}

// embers drifts sparks and ash over the whole view, up and to the left; they keep their place on the ground as the
// camera moves.
func (g *Game) embers(dst *ebiten.Image, t float64) {
	const n = 110
	x0, y0 := g.toScreen(0, 0)
	w, h := float64(worldW)/g.zoom+80, float64(worldH)/g.zoom+80
	left, top := -x0/g.zoom-40, -y0/g.zoom-40
	wrap := func(v, from, size float64) float64 { return from + math.Mod(math.Mod(v-from, size)+size, size) }
	for i := range n {
		q := math.Mod(hash3(i, 3, 1)+t*.1, 1)
		c := color.NRGBA{0xed, 0xc5, 0x89, uint8(184 * math.Sin(math.Pi*q))}
		if i%4 == 0 {
			c.R, c.G, c.B = 0xff, 0x91, 0x28
		}
		g.spark(dst, wrap(hash3(i, 3, 2)*w-q*138, left, w), wrap(hash3(i, 3, 3)*h-q*150, top, h), 2, 1, c)
	}
}

// spark is a w x h dot of canvas pixels at canvas point (x, y).
func (g *Game) spark(dst *ebiten.Image, x, y, w, h float64, c color.NRGBA) {
	sx, sy := g.toScreen(math.Round(x), math.Round(y))
	rect(dst, float32(math.Round(sx)), float32(math.Round(sy)), float32(w*g.zoom), float32(h*g.zoom), c)
}

var ashenEdge *ebiten.Image

// drawAshenEdge darkens the screen toward its edges in the ashen light.
func (g *Game) drawAshenEdge(dst *ebiten.Image) {
	if g.scene.tod != "ashen" {
		return
	}
	const w, h = 192, 128
	if ashenEdge == nil {
		img := image.NewRGBA(image.Rect(0, 0, w, h))
		for y := range h {
			for x := range w {
				dx, dy := (float64(x)+.5)/w*2-1, (float64(y)+.5)/h*2-1
				img.SetRGBA(x, y, color.RGBA{A: uint8(255 * min(.42, .2*(dx*dx+dy*dy)))})
			}
		}
		ashenEdge = ebiten.NewImageFromImage(img)
	}
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Translate(-1, -1) // the outermost texels blend into nothing: off the screen with them
	op.GeoM.Scale(float64(worldW)/(w-2), float64(worldH)/(h-2))
	drawScaled(dst, ashenEdge, op)
}
