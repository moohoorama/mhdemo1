package gui

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBambooLeaves(t *testing.T) {
	defer setUnits(Width, Height, 1, 1)
	g := &Game{zoom: 2}
	for _, ui := range []float64{1, 1.6} {
		setUnits(Width*2, Height*2, 2, ui)
		g.camX, g.camY = 0, 0
		at := g.leaves(3)
		screen := func(l leaf) (float64, float64) { // device px
			cx, cy := g.leafCam()
			return (l.x - cx) * g.zoom * uiPx, (l.y - cy) * g.zoom * uiPx
		}
		x0, y0 := screen(at[0])
		w, h := (float64(uiW)/g.zoom+leafWindow)*g.zoom*uiPx, (float64(uiH)/g.zoom+80)*g.zoom*uiPx
		next := g.leaves(3 + 1./60)
		for i := range at {
			if at[i].a > .1 && next[i].a > .1 && math.Abs(at[i].x-next[i].x) < 100 {
				assert.Less(t, math.Hypot(next[i].x-at[i].x, next[i].z-at[i].z), 1.5)
			}
		}
		g.camX, g.camY = 37, 21
		x1, y1 := screen(g.leaves(3)[0])
		// as far as the ground goes, or that and a whole window
		dx, dy := (x1-x0+37*g.zoom*worldPx)/w, (y1-y0+21*g.zoom*worldPx)/h
		assert.InDelta(t, math.Round(dx), dx, 1e-9)
		assert.InDelta(t, math.Round(dy), dy, 1e-9)
	}
}
