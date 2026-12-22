package gui

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// Spring light in a bamboo grove: rays of sun slanting down through the canes (sunrays), drawn with the stage under
// the dialogue scroll, and bamboo leaves tumbling down (bambooleaves), drawn over the scroll. Both are pure functions
// of the effect's age and the camera, like the petals.

// A ray falls on its own spot of ground and points back at a sun hanging far up and to the left of the screen, which
// does not scroll: as the camera pans, a ray's spot crosses the screen and its slant turns. The nearer the sun, the
// more it turns.
const (
	sunDepth   = 250.0 // canvas px the sun hangs above the screen's top edge
	sunSlant   = .55   // canvas px across per px down of a ray at the middle of the screen
	rayStep    = 95.0  // the least canvas px between the spots of two rays; each adds up to 60 more
	rayReach   = 2400  // canvas px each way from the effect's spot that rays fall on
	moteCount  = 44    // dust motes in the light, per ray-lit screen
	leafWindow = 120   // canvas px the leaves' window reaches past the screen sideways
)

// sunRay is one ray: its spot of ground (canvas px), its width, opacity, and how fast it breathes.
type sunRay struct {
	x, y, w, a, speed, phase float64
}

// sunRays are the rays of an effect at (x, y): their spots along a line through it, a screen height below.
func (g *Game) sunRays(x, y float64) []sunRay {
	widths := [...]float64{46, 26, 58, 34, 40, 30, 52}
	alphas := [...]float64{.13, .10, .12, .09, .11, .10, .12}
	var out []sunRay
	vh := float64(g.battleViewport().Dy()) / g.zoom
	for i, gx := 0, x-rayReach; gx < x+rayReach; i++ {
		out = append(out, sunRay{x: gx, y: y + vh/2, w: widths[i%7], a: alphas[i%7], speed: .17 + float64(i%5)*.04, phase: float64(i) * 1.37})
		gx += rayStep + float64((i*37)%60)
	}
	return out
}

// rayLine is where a ray crosses the screen's top and bottom edges, in canvas x, with the camera where it is.
func (g *Game) rayLine(r sunRay) (top, bottom float64) {
	vp := g.battleViewport()
	vw, vh := float64(vp.Dx())/g.zoom, float64(vp.Dy())/g.zoom
	left, up := g.camX-vw/2, g.camY-vh/2
	sunY := -sunDepth
	sunX := vw/2 - sunSlant*(vh-sunY)
	ax, ay := r.x-left, r.y-up // the spot on screen
	at := func(y float64) float64 { return sunX + (ax-sunX)*(y-sunY)/(ay-sunY) }
	return left + at(0), left + at(vh)
}

func (r sunRay) alpha(t float64) float64 { return r.a * (.65 + .35*math.Sin(t*r.speed*2+r.phase)) }

// drawSunRays draws the rays of an effect at (x, y) t seconds in, added onto the stage, and the dust in them.
func (g *Game) drawSunRays(dst *ebiten.Image, x, y, t float64) {
	vp := g.battleViewport()
	vw, vh := float64(vp.Dx())/g.zoom, float64(vp.Dy())/g.zoom
	up := g.camY - vh/2
	rays := g.sunRays(x, y)
	op := &ebiten.DrawTrianglesOptions{Blend: ebiten.BlendLighter}
	for _, r := range rays {
		top, bottom := g.rayLine(r)
		if math.Max(top, bottom)+r.w < g.camX-vw/2 || math.Min(top, bottom)-r.w > g.camX+vw/2 {
			continue
		}
		a := r.alpha(t)
		// Fade to zero on both sides as well as at the foot of each shaft.
		var vs [3 * 9]ebiten.Vertex
		var indices [2 * 8 * 6]uint16
		n := 0
		for row, s := range [...]struct{ k, half, a float64 }{{0, .35, 1.2 * a}, {.7, .465, .75 * a}, {1, .5, 0}} {
			cx := top + (bottom-top)*s.k
			cy := up + vh*s.k
			for col := range 9 {
				side := float64(col-4) / 4
				px, py := g.toScreen(cx+side*s.half*r.w, cy)
				weight := 1 - side*side
				i := uint16(row*9 + col)
				vs[i] = ebiten.Vertex{DstX: float32(px), DstY: float32(py), SrcX: 1.5, SrcY: 1.5,
					ColorR: 1, ColorG: 236.0 / 255, ColorB: 170.0 / 255, ColorA: float32(s.a * weight * weight)}
				if row > 0 && col > 0 {
					n += copy(indices[n:], []uint16{i - 10, i - 9, i - 1, i - 9, i, i - 1})
				}
			}
		}
		dst.DrawTriangles(vs[:], indices[:], whitePixel(), op)
	}
	z := g.zoom
	for i := range moteCount {
		r := rays[int(hash3(i, 7, 0)*float64(len(rays)))]
		top, bottom := g.rayLine(r)
		if math.Max(top, bottom)+r.w < g.camX-vw/2 || math.Min(top, bottom)-r.w > g.camX+vw/2 {
			continue
		}
		k := math.Mod(hash3(i, 7, 1)+t*(2+4*hash3(i, 7, 2))/vh, 1)
		half := r.w * (.35 + .15*k)
		mx := top + (bottom-top)*k + (hash3(i, 7, 3)-.5)*2*half + 3*math.Sin(t*.7+6.28*hash3(i, 7, 4))
		twinkle := .5 + .5*math.Sin(t*3+18.8*hash3(i, 7, 4))
		a := (.35 + .6*twinkle) * math.Min(1, r.alpha(t)*9)
		px, py := g.toScreen(math.Round(mx), math.Round(up+vh*k))
		rect(dst, float32(px), float32(py), float32(z), float32(z), color.NRGBA{R: 255, G: 246, B: 214, A: uint8(255 * a)})
	}
}

// A leaf drifts down from its own height, turning as it falls, and thins away over the second half of its fall:
// it is gone before it reaches the ground, so it never lands and casts no shadow.
const (
	leafDensity = 18 / (640.0 * 425) // leaves per square canvas px of the window they fall in
	leafTurns   = 24                 // tumble frames of bamboo_leaf per colour; one more lies flat
	leafWind    = 18.0               // canvas px a second
)

type leaf struct {
	x, y, z, a float64
	frame      int
}

// leafCam is the camera over the leaves. They are drawn in UI px, before the dialogue scroll, so they grow with the UI
// size; the camera is brought to their scale, so that they still scroll exactly with the ground.
func (g *Game) leafCam() (float64, float64) {
	k := worldPx / uiPx
	return g.camX * k, g.camY * k
}

// leaves lays out the leaves t seconds in, in the window around the camera; they scroll with the ground.
func (g *Game) leaves(t float64) []leaf {
	vw, vh := float64(uiW)/g.zoom, float64(uiH)/g.zoom
	cx, cy := g.leafCam()
	x0, y0 := cx-vw/2-leafWindow/2, cy-vh/2-40
	w, h := vw+leafWindow, vh+80
	wrap := func(v, lo, span float64) float64 {
		m := math.Mod(v-lo, span)
		if m < 0 {
			m += span
		}
		return lo + m
	}
	var out []leaf
	for i := range int(leafDensity * w * h) {
		k := 6.28 * hash3(i, -2, 0)
		fall := 14 + 10*hash3(i, -2, 1)
		top := 90 + 120*hash3(i, -2, 2)
		drift := .7 + .6*hash3(i, -2, 3)
		spin := 1.5 + 2.5*hash3(i, -2, 4)
		life := top / fall
		age := math.Mod(t/life+hash3(i, -2, 5), 1) * life
		r := int(math.Floor(t/life + hash3(i, -2, 5)))
		a := math.Min(1, age/.5) * math.Min(1, (life-age)/(.45*life))
		a = a * a * (3 - 2*a)
		colour := 0 // fresh, yellowing, dry
		if c := hash3(i, -2, 6); c > .8 {
			colour = 2
		} else if c > .45 {
			colour = 1
		}
		turn := int(math.Floor((k+t*spin)/(2*math.Pi)*leafTurns)) % leafTurns
		out = append(out, leaf{
			x:     wrap(w*hash3(i, r, 6)+age*leafWind*drift+6*math.Sin(1.4*age+k), x0, w),
			y:     wrap(h*hash3(i, r, 7), y0, h),
			z:     top * (1 - age/life),
			a:     a,
			frame: colour*(leafTurns+1) + turn,
		})
	}
	return out
}

// drawFrontEffects draws the scene's effects that pass in front of everything, the dialogue scroll too: the bamboo
// leaves. It fades with the scene.
func (g *Game) drawFrontEffects(dst *ebiten.Image) {
	s := g.scene
	if s == nil || g.field == nil {
		return
	}
	for _, e := range s.effects {
		if e.kind != "bambooleaves" {
			continue
		}
		fx := g.assets.effect("bamboo_leaf")
		if len(fx.Frames) == 0 {
			return
		}
		cx, cy := g.leafCam()
		z := g.zoom
		for _, l := range g.leaves(e.t) {
			if a := l.a * (1 - s.fade); a > 0 {
				// placed by screen pixels, not whole canvas ones: a slow leaf would hop from one to the next
				x, y := (l.x-cx)*z+float64(uiW)/2, (l.y-l.z-cy)*z+float64(uiH)/2
				fx.drawAlpha(dst, l.frame, 0, 0, func(px, py float64) (float64, float64) { return x + px*z, y + py*z }, z, a)
			}
		}
	}
}
