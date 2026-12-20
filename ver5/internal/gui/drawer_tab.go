package gui

import (
	"image"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"
)

const drawerTabScale = 1 // 1 pixel-art dot = 1 logical UI px

type drawerTabKey struct {
	horiz       bool
	railLen     int
	earProtrude int
	earStart    int
	earEnd      int
}

// drawerTabArt holds the 1:1 native pixel-art pieces for the slim double-gold rail and protruding
// bookmark ear, assembled onto an exact integer offscreen image and cached so edges and corners
// never suffer fractional sub-pixel step mismatches when scaled by drawPx.
type drawerTabArt struct {
	pieces map[string]*ebiten.Image
	cache  map[drawerTabKey]*ebiten.Image
}

var drawerTabPieceNames = []string{
	"v-rail-top", "v-rail", "v-rail-bot",
	"v-ear-tl", "v-ear-bl", "v-ear-top-join", "v-ear-bot-join",
	"v-ear-top", "v-ear-bot", "v-ear-left", "v-ear-right", "v-ear-center",
	"h-rail-left", "h-rail", "h-rail-right",
	"h-ear-tl", "h-ear-tr", "h-ear-left-join", "h-ear-right-join",
	"h-ear-top", "h-ear-bot", "h-ear-left", "h-ear-right", "h-ear-center",
	"arrow-left", "arrow-right", "arrow-up", "arrow-down",
}

func loadDrawerTabArt(dir string) *drawerTabArt {
	art := &drawerTabArt{
		pieces: make(map[string]*ebiten.Image, len(drawerTabPieceNames)),
		cache:  make(map[drawerTabKey]*ebiten.Image),
	}
	for _, name := range drawerTabPieceNames {
		im, err := loadRGBA(filepath.Join(dir, name+".png"))
		if err != nil {
			return nil
		}
		art.pieces[name] = ebiten.NewImageFromImage(im)
	}
	return art
}

// stampPiece blits a piece onto an integer-coordinate offscreen canvas at exact 1:1 pixels.
func (a *drawerTabArt) stampPiece(dst *ebiten.Image, name string, x, y, w, h int) {
	if w <= 0 || h <= 0 {
		return
	}
	src := a.pieces[name]
	if src == nil {
		return
	}
	b := src.Bounds()
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterNearest}
	op.GeoM.Scale(float64(w)/float64(b.Dx()), float64(h)/float64(b.Dy()))
	op.GeoM.Translate(float64(x), float64(y))
	dst.DrawImage(src, op)
}

func (a *drawerTabArt) stampTileV(dst *ebiten.Image, name string, x, y0, y1 int) {
	src := a.pieces[name]
	if src == nil || y1 <= y0 {
		return
	}
	b := src.Bounds()
	stepH := b.Dy() * drawerTabScale
	w := b.Dx() * drawerTabScale
	for y := y0; y < y1; y += stepH {
		rem := y1 - y
		if rem >= stepH {
			a.stampPiece(dst, name, x, y, w, stepH)
		} else {
			sub := src.SubImage(image.Rect(b.Min.X, b.Min.Y, b.Max.X, b.Min.Y+min(b.Dy(), rem))).(*ebiten.Image)
			op := &ebiten.DrawImageOptions{Filter: ebiten.FilterNearest}
			op.GeoM.Translate(float64(x), float64(y))
			dst.DrawImage(sub, op)
		}
	}
}

func (a *drawerTabArt) stampTileH(dst *ebiten.Image, name string, x0, x1, y int) {
	src := a.pieces[name]
	if src == nil || x1 <= x0 {
		return
	}
	b := src.Bounds()
	stepW := b.Dx() * drawerTabScale
	h := b.Dy() * drawerTabScale
	for x := x0; x < x1; x += stepW {
		rem := x1 - x
		if rem >= stepW {
			a.stampPiece(dst, name, x, y, stepW, h)
		} else {
			sub := src.SubImage(image.Rect(b.Min.X, b.Min.Y, b.Min.X+min(b.Dx(), rem), b.Max.Y)).(*ebiten.Image)
			op := &ebiten.DrawImageOptions{Filter: ebiten.FilterNearest}
			op.GeoM.Translate(float64(x), float64(y))
			dst.DrawImage(sub, op)
		}
	}
}

func (a *drawerTabArt) buildVertical(railH, earProtrude, earStart, earEnd int) *ebiten.Image {
	const (
		railW  = 6 * drawerTabScale
		capH   = 6 * drawerTabScale
		corner = 8 * drawerTabScale
	)
	if railH <= 0 || earProtrude <= 0 {
		return nil
	}
	canvas := ebiten.NewImage(earProtrude+railW, railH)
	rx := earProtrude
	a.stampPiece(canvas, "v-rail-top", rx, 0, railW, capH)
	a.stampTileV(canvas, "v-rail", rx, capH, earStart)
	a.stampTileV(canvas, "v-rail", rx, earEnd, railH-capH)
	a.stampPiece(canvas, "v-rail-bot", rx, railH-capH, railW, capH)

	midW := max(0, earProtrude-corner)
	midH := max(0, (earEnd-earStart)-2*corner)
	a.stampPiece(canvas, "v-ear-tl", 0, earStart, corner, corner)
	a.stampPiece(canvas, "v-ear-bl", 0, earEnd-corner, corner, corner)
	a.stampPiece(canvas, "v-ear-top-join", rx, earStart, railW, corner)
	a.stampPiece(canvas, "v-ear-bot-join", rx, earEnd-corner, railW, corner)
	if midW > 0 {
		a.stampPiece(canvas, "v-ear-top", corner, earStart, midW, corner)
		a.stampPiece(canvas, "v-ear-bot", corner, earEnd-corner, midW, corner)
	}
	if midH > 0 {
		a.stampPiece(canvas, "v-ear-left", 0, earStart+corner, corner, midH)
		a.stampPiece(canvas, "v-ear-right", rx, earStart+corner, railW, midH)
		if midW > 0 {
			a.stampPiece(canvas, "v-ear-center", corner, earStart+corner, midW, midH)
		}
	}
	return canvas
}

func (a *drawerTabArt) buildHorizontal(railW, earProtrude, earStart, earEnd int) *ebiten.Image {
	const (
		railH  = 6 * drawerTabScale
		capW   = 6 * drawerTabScale
		corner = 8 * drawerTabScale
	)
	if railW <= 0 || earProtrude <= 0 {
		return nil
	}
	canvas := ebiten.NewImage(railW, earProtrude+railH)
	ry := earProtrude
	a.stampPiece(canvas, "h-rail-left", 0, ry, capW, railH)
	a.stampTileH(canvas, "h-rail", capW, earStart, ry)
	a.stampTileH(canvas, "h-rail", earEnd, railW-capW, ry)
	a.stampPiece(canvas, "h-rail-right", railW-capW, ry, capW, railH)

	midW := max(0, (earEnd-earStart)-2*corner)
	midH := max(0, earProtrude-corner)
	a.stampPiece(canvas, "h-ear-tl", earStart, 0, corner, corner)
	a.stampPiece(canvas, "h-ear-tr", earEnd-corner, 0, corner, corner)
	a.stampPiece(canvas, "h-ear-left-join", earStart, ry, corner, railH)
	a.stampPiece(canvas, "h-ear-right-join", earEnd-corner, ry, corner, railH)
	if midW > 0 {
		a.stampPiece(canvas, "h-ear-top", earStart+corner, 0, midW, corner)
		a.stampPiece(canvas, "h-ear-bot", earStart+corner, ry, midW, railH)
	}
	if midH > 0 {
		a.stampPiece(canvas, "h-ear-left", earStart, corner, corner, midH)
		a.stampPiece(canvas, "h-ear-right", earEnd-corner, corner, corner, midH)
		if midW > 0 {
			a.stampPiece(canvas, "h-ear-center", earStart+corner, corner, midW, midH)
		}
	}
	return canvas
}

// drawVerticalRailAndEar draws the cached 1:1 vertical rail + left-protruding bookmark ear as one unified image.
func (a *drawerTabArt) drawVerticalRailAndEar(dst *ebiten.Image, railX, y0, y1, earProtrude, earY0, earY1 int, hover bool) {
	key := drawerTabKey{horiz: false, railLen: y1 - y0, earProtrude: earProtrude, earStart: earY0 - y0, earEnd: earY1 - y0}
	im := a.cache[key]
	if im == nil {
		if len(a.cache) > 16 {
			for k, v := range a.cache {
				v.Deallocate()
				delete(a.cache, k)
			}
		}
		im = a.buildVertical(key.railLen, key.earProtrude, key.earStart, key.earEnd)
		if im == nil {
			return
		}
		a.cache[key] = im
	}
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterNearest}
	if hover {
		op.ColorScale.Scale(1.16, 1.14, 1.08, 1)
	}
	op.GeoM.Translate(float64(railX-earProtrude), float64(y0))
	drawScaled(dst, im, op)
}

// drawHorizontalRailAndEar draws the cached 1:1 horizontal rail + top-protruding bookmark ear as one unified image.
func (a *drawerTabArt) drawHorizontalRailAndEar(dst *ebiten.Image, x0, x1, railY, earProtrude, earX0, earX1 int, hover bool) {
	key := drawerTabKey{horiz: true, railLen: x1 - x0, earProtrude: earProtrude, earStart: earX0 - x0, earEnd: earX1 - x0}
	im := a.cache[key]
	if im == nil {
		if len(a.cache) > 16 {
			for k, v := range a.cache {
				v.Deallocate()
				delete(a.cache, k)
			}
		}
		im = a.buildHorizontal(key.railLen, key.earProtrude, key.earStart, key.earEnd)
		if im == nil {
			return
		}
		a.cache[key] = im
	}
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterNearest}
	if hover {
		op.ColorScale.Scale(1.16, 1.14, 1.08, 1)
	}
	op.GeoM.Translate(float64(x0), float64(railY-earProtrude))
	drawScaled(dst, im, op)
}

// drawArrow draws one of the crisp 1:1 pixel-art directional arrows centered at (cx, cy).
func (a *drawerTabArt) drawArrow(dst *ebiten.Image, dir string, cx, cy int, hover bool) {
	src := a.pieces["arrow-"+dir]
	if src == nil {
		return
	}
	b := src.Bounds()
	w := b.Dx() * drawerTabScale
	h := b.Dy() * drawerTabScale
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterNearest}
	if hover {
		op.ColorScale.Scale(1.18, 1.15, 1.05, 1)
	}
	op.GeoM.Translate(float64(cx-w/2), float64(cy-h/2))
	drawScaled(dst, src, op)
}
