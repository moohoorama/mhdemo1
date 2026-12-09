package gui

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"srpg/internal/sprite"
)

// applyIsoShadows replaces flat ImageShadow silhouettes with true isometric ground-projected shadows for
// 3D/diagonal battle-map props (walls, gatehouses, fences).
func applyIsoShadows(a *Assets, shade color.RGBA) {
	wallSh := isoBoxShadow(0.25, 0.25, 20, shade)
	gateSh := isoBoxShadow(0.25, 0.25, 22, shade)

	set := func(name string, sh Sprite) {
		if p, ok := a.Props[name]; ok {
			p.Shadow = sh
			a.Props[name] = p
		}
	}
	for i := 0; i < 16; i++ {
		set(fmt.Sprintf("wall_clean_%02d", i), wallSh)
		set(fmt.Sprintf("fence_%02d", i), fenceShadow(i, 12, shade))
	}
	for name, p := range a.Props {
		if strings.HasPrefix(name, "gatehouse_") {
			p.Shadow = gateSh
			a.Props[name] = p
		}
	}
}

// isoShadowSlope matches sprite.slope ([0.6, 0.3]) so isometric prop shadows align with unit shadows.
const (
	isoSlopeX = 0.6
	isoSlopeY = 0.3
)

// rasterMaskShadow builds a soft tinted Sprite shadow from an arbitrary 2D boolean mask centered at (cx, cy).
func rasterMaskShadow(w, h, cx, cy int, inside func(x, y int) bool, shade color.RGBA) Sprite {
	mask := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if inside(x-cx, y-cy) {
				mask.Pix[mask.PixOffset(x, y)+3] = 255
			}
		}
	}
	sd := sprite.MaskShadow(mask, [2]int{cx, cy})
	return Sprite{
		Image:  ebiten.NewImageFromImage(sprite.Tint(sd.Image, shade)),
		PivotX: float64(sd.Pivot[0]),
		PivotY: float64(sd.Pivot[1]),
	}
}

// isoBoxShadow casts the ground shadow of an isometric box whose footprint has half-extents (ru, rv) in game-cell
// units (1 cell = 64x32 canvas pixels) and height h pixels, swept along isoSlope.
func isoBoxShadow(ru, rv, h float64, shade color.RGBA) Sprite {
	// Screen coordinates from cell (u, v): sx = (u - v) * 32, sy = (u + v) * 16.
	halfW := int(math.Ceil((ru+rv)*32 + h*isoSlopeX)) + 4
	halfH := int(math.Ceil((ru+rv)*16 + h*isoSlopeY)) + 4
	w, hh := halfW*2+1, halfH*2+1
	steps := max(1, int(math.Ceil(h)))
	return rasterMaskShadow(w, hh, halfW, halfH, func(px, py int) bool {
		for i := 0; i <= steps; i++ {
			t := float64(i) / float64(steps)
			dx := float64(px) - h*isoSlopeX*t
			dy := float64(py) - h*isoSlopeY*t
			u := (dx/32 + dy/16) * 0.5
			v := (dy/16 - dx/32) * 0.5
			if math.Abs(u) <= ru && math.Abs(v) <= rv {
				return true
			}
		}
		return false
	}, shade)
}

// fenceShadow casts the ground shadow of a 4-way fence tile (bits: 1=-u, 2=-v, 4=+u, 8=+v) of height h pixels.
func fenceShadow(mask int, h float64, shade color.RGBA) Sprite {
	arms := [4][2]float64{{-16, -8}, {16, -8}, {16, 8}, {-16, 8}}
	halfW := int(math.Ceil(16 + h*isoSlopeX)) + 4
	halfH := int(math.Ceil(8 + h*isoSlopeY)) + 4
	w, hh := halfW*2+1, halfH*2+1
	steps := max(1, int(math.Ceil(h)))
	const radius = 1.6
	return rasterMaskShadow(w, hh, halfW, halfH, func(px, py int) bool {
		for i := 0; i <= steps; i++ {
			t := float64(i) / float64(steps)
			qx := float64(px) - h*isoSlopeX*t
			qy := float64(py) - h*isoSlopeY*t
			if mask == 0 {
				if qx*qx+qy*qy <= radius*radius {
					return true
				}
				continue
			}
			for bit, arm := range arms {
				if mask&(1<<bit) == 0 {
					continue
				}
				if distToSeg(qx, qy, 0, 0, arm[0], arm[1]) <= radius {
					return true
				}
			}
		}
		return false
	}, shade)
}

func distToSeg(px, py, x0, y0, x1, y1 float64) float64 {
	dx, dy := x1-x0, y1-y0
	l2 := dx*dx + dy*dy
	if l2 == 0 {
		return math.Hypot(px-x0, py-y0)
	}
	t := ((px-x0)*dx + (py-y0)*dy) / l2
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}
	return math.Hypot(px-(x0+t*dx), py-(y0+t*dy))
}
