package gui

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	trailLife  = 1.5 // seconds a puff behind a rider lasts
	trailEvery = .13 // seconds between a rider's puffs
)

// kickDust leaves dust behind a rider on the move.
func (s *scene) kickDust(key string, v *unitVis, dt float64) {
	if !s.def.Cast[key].Dust || v.walk == nil || v.gone || v.fallen() {
		return
	}
	if s.kick == nil {
		s.kick = map[string]float64{}
	}
	if s.kick[key] -= dt; s.kick[key] > 0 {
		return
	}
	n := len(s.trail)
	s.kick[key] = trailEvery * (.7 + .6*hash3(n, len(key), 3))
	s.trail = append(s.trail, dustPuff{u: v.u + .5*(hash3(n, 5, 1)-.5), v: v.v + .5*(hash3(n, 7, 2)-.5)})
}

// ageTrail lets the dust behind the riders settle.
func (s *scene) ageTrail(dt float64) {
	kept := s.trail[:0]
	for _, p := range s.trail {
		if p.t += dt; p.t < trailLife {
			kept = append(kept, p)
		}
	}
	s.trail = kept
}

// drawTrail draws the dust behind the riders: billows that swell, rise and thin out.
func (g *Game) drawTrail(dst *ebiten.Image) {
	puff := dustPuffImage()
	for _, p := range g.scene.trail {
		k := p.t / trailLife
		size := .5 + .75*k
		x, y := g.field.Center(p.u, p.v)
		y -= g.field.Lift(int(math.Round(p.u)), int(math.Round(p.v))) + 6 + 20*k
		sx, sy := g.toScreen(math.Round(x-24*size), math.Round(y-24*size))
		op := &ebiten.DrawImageOptions{}
		op.ColorScale.ScaleAlpha(float32(.72 * min(1, p.t/.1) * (1 - k)))
		if g.field.night.storm { // mud and spray rather than dry sand
			op.ColorScale.Scale(.8, .83, .92, 1)
		}
		op.GeoM.Scale(size*g.zoom, size*g.zoom)
		op.GeoM.Translate(math.Round(sx), math.Round(sy))
		drawScaled(dst, puff, op)
	}
}
