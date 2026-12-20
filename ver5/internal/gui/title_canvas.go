package gui

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
)

// titleCanvasSpec controls how a native 1x pixel-art title canvas is framed on
// both landscape and portrait screens using FilterPixelated (uniform pixels).
type titleCanvasSpec struct {
	focusX        float64 // subject X in native canvas pixels for portrait crop
	portraitScale float64 // extra scale factor in portrait (0 or 1 = none)
	portraitYMode int     // 0: centered, 1: fraction of h (portraitY), 2: bottom-aligned
	portraitY     float64 // used when portraitYMode == 1
	fadeBottom    bool    // fade the bottom edge into black in portrait
}

// drawTitleCanvas composites a native 1x pixel-art canvas onto dst with
// FilterPixelated so every dot keeps a uniform size at any resolution.
func drawTitleCanvas(dst, src *ebiten.Image, spec titleCanvasSpec) {
	w, h := float64(dst.Bounds().Dx()), float64(dst.Bounds().Dy())
	sw, sh := float64(src.Bounds().Dx()), float64(src.Bounds().Dy())
	if w <= 0 || h <= 0 || sw <= 0 || sh <= 0 {
		return
	}
	scale := max(w/sw, h/sh)
	x := min(0., max(w-scale*sw, w/2-scale*spec.focusX))
	y := min(0., max(h-scale*sh, h/2-scale*(sh/2)))
	if h > w {
		if spec.portraitScale > 0 {
			scale *= spec.portraitScale
			x = w/2 - scale*spec.focusX
		}
		switch spec.portraitYMode {
		case 1:
			y = spec.portraitY * h
		case 2:
			y = h - scale*sh
		}
		if spec.fadeBottom {
			dst.Fill(color.Black)
		}
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(x, y)
	op.Filter = ebiten.FilterPixelated
	dst.DrawImage(src, op)

	if h > w && spec.fadeBottom {
		// Smoothly fade the bottom edge of the cropped canvas into black.
		fadeH := 56.0 * scale
		bottom := y + scale*sh
		top := bottom - fadeH
		if fadeH > 0 && top < h {
			const bands = 24
			for i := range bands {
				t0 := float64(i) / bands
				t1 := float64(i+1) / bands
				by0 := top + t0*fadeH
				by1 := top + t1*fadeH
				if by1 <= 0 || by0 >= h {
					continue
				}
				a := uint8(255 * (t0 + t1) / 2)
				fillDeviceRect(dst, 0, by0, w, by1-by0, color.NRGBA{A: a})
			}
		}
	}
}

func fillDeviceRect(dst *ebiten.Image, x, y, w, h float64, c color.NRGBA) {
	if w <= 0 || h <= 0 || c.A == 0 {
		return
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(w, h)
	op.GeoM.Translate(x, y)
	op.ColorScale.ScaleWithColor(c)
	dst.DrawImage(whitePixel().SubImage(image.Rect(1, 1, 2, 2)).(*ebiten.Image), op)
}

func drawNativeSprite(dst *ebiten.Image, sp Sprite, x, y float64, alpha float32) {
	if sp.Image == nil {
		return
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(x-sp.PivotX, y-sp.PivotY)
	if alpha < 1 {
		op.ColorScale.ScaleAlpha(alpha)
	}
	dst.DrawImage(sp.Image, op)
}
