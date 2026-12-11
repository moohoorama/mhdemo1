package gui

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
)

// The screens drawn on the 1280×850 design (the title, the result and the windows that come over a screen) have a
// portrait layout too: the same draw functions rearranged on a design as wide as the phone, so no screen is shrunk to
// fit (docs/todo/portrait-mode.md 6.4, 7).

// portraitMargin is the gap a portrait window leaves to the screen's sides, room for its frame's rim and shadow.
const portraitMargin = 24

// fitWidth is a window's width w, or less on a portrait screen too narrow for it. It reads the design's own width,
// so it gives the same inside a frame and out.
func fitWidth(w int) int {
	if !portrait {
		return w
	}
	return min(w, uiW-2*portraitMargin)
}

// designBox is a window w×h on the design: top from the design's top on a landscape screen, and on a portrait one as
// wide as fits and in the screen's middle, where a thumb reaches it.
func designBox(w, h, top int) image.Rectangle {
	dw, dh := designSize()
	if !portrait {
		return image.Rect(dw/2-w/2, top, dw/2+w/2, top+h)
	}
	w = fitWidth(w)
	y := max(portraitMargin, (dh-h)/2)
	return image.Rect(dw/2-w/2, y, dw/2+w/2, y+h)
}

// titleMenuPortrait is the title screen on a phone held upright: the title over the cloud button and the menu, one
// button to a row across the lower part, the reel's circle above them.
func (g *Game) titleMenuPortrait(dst *ebiten.Image) {
	items := g.titleItems()
	const rowH = touchH + 8
	bw := min(uiW-2*portraitMargin-16, 440)
	left := (uiW - bw) / 2
	bottom := safe.Max.Y - 56
	top := bottom - len(items)*rowH + 8
	cloudY := top - rowH - 10
	g.centered(dst, g.S.Data.Title, float64(uiW/2), float64(cloudY-96), 60, gold)
	g.drawTitleCloudButton(dst, image.Rect(left, cloudY, left+bw, cloudY+touchH))
	for i, it := range items {
		g.btn(dst, image.Rect(left, top+i*rowH, left+bw, top+i*rowH+touchH), it.label, it.click)
	}
	g.reelPicker(dst)
}

// titleMenuShare is how far down the title menu's block starts in portrait, as a share of the screen height; the
// reel's circle stays above it.
const titleMenuShare = .5
