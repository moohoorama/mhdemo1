package gui

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"srpg/internal/sprite"
)

const titleFloodFrames = 480

func (r *titleReel) sternShadow() Sprite {
	if r.hullShadow.Image == nil {
		im := image.NewRGBA(image.Rect(0, 0, 430, 274))
		for j := range 274 {
			for i := range 430 {
				x, y := float64(i-294), float64(j-66)
				along, cross := .5*x-y, .5*x+y
				d := math.Max(math.Abs(cross)/46, math.Abs(along+120)/115)

				if d < 1.24 {
					im.Set(i, j, color.NRGBA{4, 15, 24, uint8(165 * math.Min(1, (1.24-d)*4))})
				}
			}
		}
		r.hullShadow = Sprite{ebiten.NewImageFromImage(im), 294, 66}
	}
	return r.hullShadow
}

func (g *Game) drawFancheng(dst *ebiten.Image) {
	captain := g.scene.actors["captain"]
	captain.gone = true // draw on deck, in the hull's coordinate system
	g.drawScene(dst, nil)
	n := int(math.Round(g.reel.t*60)) % titleFloodFrames
	inWorld(func() {
		t := float64(n) * 2 * math.Pi / titleFloodFrames
		w, h, z := float64(worldW), float64(worldH), g.zoom
		rect(dst, 0, 0, float32(w), float32(h), color.NRGBA{23, 60, 85, 103})
		x, y := w*.43+z*4*math.Sin(t), h*.598-z*2*math.Sin(t)
		if portrait {
			x += .15 * w
			y -= .30 * h
		}
		a := .013 * math.Sin(t*2)
		bob := z * (1.34*math.Sin(t*3) + .58*math.Sin(t*5))
		sn, cs := math.Sincos(a)
		pos := func(dx, dy float64) (float64, float64) {
			return x + (dx*cs-dy*sn)*z, y + bob + (dy*cs+dx*sn)*z
		}
		layer := func(sp Sprite, x, y float64, shadow bool) {
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(-sp.PivotX, -sp.PivotY)
			op.GeoM.Scale(z, z)
			op.GeoM.Rotate(a)
			op.GeoM.Translate(x, y)
			op.Filter = ebiten.FilterPixelated
			if shadow {
				op.ColorScale.ScaleAlpha(.89)
			} else {
				op.ColorScale.Scale(.82, .85, .95, 1)
			}
			drawScaled(dst, sp.Image, op)
		}
		frame := func(art *sprite.Art, face string, i int) Sprite {
			return Sprite{art.Frame(face, "idle", i), art.Pivot[0], art.Pivot[1]}
		}
		layer(g.reel.sternShadow(), x+z, y+25.25*z, true)
		layer(frame(g.assets.Lib.Art("title_stern", nil), "SW", 0), x, y+bob, false)
		px, py := pos(-27, 11.5)
		deckShadow(dst, px+4*z, py+z, z*11, z*3, color.NRGBA{A: 108})
		layer(frame(captain.art, captain.dir, (n/12)%4), px, py, false)
		px, py = pos(43, 40)
		for j := range 3 {
			q := float64((n+40*j)%120) / 120
			sternRipple(dst, px, py, (3+10*q)*z, 138*(1-q))
		}
		for j := range 52 {
			q := float64(j) / 52
			dx := 193*q - 150
			dy := 66 - dx*.5 - .19*max(0, dx-16)
			tx, ty := pos(dx, dy+.95*math.Sin(t*5+q*36)+float64(j%3)*1.18)
			rect(dst, float32(tx), float32(ty), float32((3+2*math.Cos(t*4+q*42))*z), float32(.76*z), color.NRGBA{153, 190, 202, uint8(105 + 74*math.Sin(t*6+q*31))})
		}
		for i := range 86 {
			rx := math.Mod(float64(i*271)+w*(1-t/(2*math.Pi)), w)
			ry := math.Mod(float64(i*i*127)+t*h*7/(2*math.Pi)*float64(i%2+1), h)
			for j := range 8 {
				rect(dst, float32(rx)-float32(j), float32(ry)+float32(j*3), 2, 4, color.NRGBA{196, 224, 241, 94})
			}
		}
	})
}
func deckShadow(dst *ebiten.Image, x, y, w, h float64, c color.NRGBA) {
	for j := -int(h); j <= int(h); j++ {
		l := math.Sqrt(1-float64(j*j)/(h*h)) * w
		rect(dst, float32(math.Round(x-l)), float32(math.Round(y)+float64(j)), float32(2*l), 1, c)
	}
}

func sternRipple(dst *ebiten.Image, x, y, w, alpha float64) {
	for j := range 64 {
		t := math.Pi * float64(j) / 32
		if j%21 < 3 {
			continue
		}
		rect(dst, float32(math.Round(x+w*math.Cos(t))), float32(math.Round(y+w*.37*math.Sin(t))), float32(w/8+1), 2, color.NRGBA{178, 213, 211, uint8(alpha)})
	}
}
