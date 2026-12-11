package gui

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"srpg/internal/scenemap"
)

// The flood is never still: its streaks sway and stretch, the foam along dry ground reaches in and draws back, and the
// foam round what stands in it (waterline) laps out from the walls. One loop of floodFrames frames, floodFrameMS each.
const (
	floodFrames  = 16
	floodFrameMS = 160
)

// floodTiles is how many scenemap.DrawFlood tiles there are: its sides that meet dry ground | variant<<4.
const floodTiles = 16 * scenemap.FloodVariants

// floodAtlas is the flood water of every tile at every frame of its loop, 32 x 16 each, frame k of tile t at
// (32k, 16t): the rules' muddy colour over the tile's diamond, thinning toward the sides that meet dry ground and
// rimmed with foam there, with a few lighter streaks laid by variant so the sheet does not repeat tile by tile.
func (a *Assets) floodAtlas() *ebiten.Image {
	if a.floodSheet != nil {
		return a.floodSheet
	}
	fl := a.SceneRules.Rules.Flood
	water, foam := hexColor(fl.Color), hexColor(fl.Foam)
	w := 32 * floodFrames
	pix := make([]byte, w*16*floodTiles*4)
	for tile := range floodTiles {
		for k := range floodFrames {
			paintFlood(pix, w, 32*k, 16*tile, tile, float64(k)/floodFrames, water, foam, fl.Alpha)
		}
	}
	a.floodSheet = ebiten.NewImage(w, 16*floodTiles)
	a.floodSheet.WritePixels(pix)
	return a.floodSheet
}

// floodFrame is where frame k of flood tile tile lies on floodAtlas.
func floodFrame(tile, k int) image.Rectangle {
	return image.Rect(32*k, 16*tile, 32*k+32, 16*tile+16)
}

// floodTile is frame 0 of flood tile tile.
func (a *Assets) floodTile(tile int) *ebiten.Image {
	return a.floodAtlas().SubImage(floodFrame(tile, 0)).(*ebiten.Image)
}

// paintFlood paints flood tile tile at loop time t (0 to 1) into pix (stride pixels a row) with its top left at
// (x0, y0).
func paintFlood(pix []byte, stride, x0, y0, tile int, t float64, water, foam color.RGBA, alpha0 float64) {
	sides, variant := tile&15, tile>>4
	// how far in from dry ground the foam reaches: in and out once a loop, each variant at its own time
	reach := .05 + .08*(.5+.5*math.Sin(2*math.Pi*(t-float64(variant)/4)))
	for y := range 16 {
		for x := range 32 {
			cx, cy := float64(x)+.5-16, float64(y)+.5-8
			du, dv := cx/32+cy/16, cy/16-cx/32 // toward the +u and +v edges, ±.5 on them
			if math.Abs(du) > .5 || math.Abs(dv) > .5 {
				continue
			}
			shore := 1.0 // how far, in small tiles, to the nearest side on dry ground
			for bit, d := range []float64{dv + .5, .5 - du, .5 - dv, du + .5} {
				if sides&(1<<bit) != 0 {
					shore = math.Min(shore, d)
				}
			}
			c, alpha := water, alpha0
			if shore < reach {
				c, alpha = mixRGBA(water, foam, .6), .7
			} else {
				if shore < reach+.05 { // the foam's thin edge, rolling in after it
					c = mixRGBA(c, foam, .25)
				}
				if shore < .4 {
					alpha *= .55 + .45*shore/.4 // shallow by the bank: the ground shows more
				}
				switch rippled(x, y, variant, t) {
				case 1:
					c = mixRGBA(c, foam, .45)
				case 2:
					c = mixRGBA(c, color.RGBA{A: 255}, .18)
				}
			}
			i := 4 * ((y0+y)*stride + x0 + x)
			pix[i], pix[i+1], pix[i+2], pix[i+3] = premul(c.R, alpha), premul(c.G, alpha), premul(c.B, alpha), uint8(alpha*255+.5)
		}
	}
}

// rippled marks the short streaks on the flood at loop time t, four to a tile laid by variant: 1 for a streak's
// light top, 2 for its dark underside, 0 elsewhere. Each sways a few pixels to and fro and stretches and shrinks as
// it goes, at its own time.
func rippled(x, y, variant int, t float64) int {
	for k := range 4 {
		h := hashInt(variant*7+k, 31)
		rx, ry, n := 4+int(h%22), 3+int(h/22%10), 2+int(h/220%3)
		p := 2 * math.Pi * (t + float64(k)/4 + float64(variant)*.37)
		rx += int(math.Round(2.5 * math.Sin(p)))
		n = min(max(n+int(math.Round(1.5*math.Cos(p))), 0), 5)
		switch {
		case y == ry && x >= rx && x < rx+n:
			return 1
		case y == ry+1 && x > rx && x <= rx+n:
			return 2
		}
	}
	return 0
}

func hashInt(a, b int) uint32 {
	h := uint32(a)*374761393 + uint32(b)*668265263
	h = (h ^ h>>13) * 1274126177
	return h ^ h>>16
}

func premul(v uint8, alpha float64) uint8 { return uint8(float64(v)*alpha + .5) }

func mixRGBA(a, b color.RGBA, k float64) color.RGBA {
	m := func(x, y uint8) uint8 { return uint8(float64(x)*(1-k) + float64(y)*k + .5) }
	return color.RGBA{m(a.R, b.R), m(a.G, b.G), m(a.B, b.B), 255}
}

// waterline is the foam line along where the flood meets something standing in it (scenemap.DrawWaterline: its
// left, bottom and right footprint corners, canvas points) at frame k of the flood's loop, and where its top left
// sits. The line brightens and dims along its length, and a broken line laps out below it and fades, as water slaps
// against a wall.
func (a *Assets) waterline(pts [][2]int, k int) (*ebiten.Image, image.Point) {
	if len(pts) != 3 {
		return nil, image.Point{}
	}
	w, s, e := pts[0], pts[1], pts[2]
	x0, y0 := w[0], min(w[1], e[1])-1
	// each line laps at its own time, by where it stands
	lag := int(hashInt(w[0], w[1])%4) * floodFrames / 4
	key := [6]int{s[0] - w[0], s[1] - w[1], e[0] - w[0], e[1] - w[1], lag, k}
	if img, ok := a.waterlines[key]; ok {
		return img, image.Pt(x0, y0)
	}
	if a.waterlines == nil {
		a.waterlines = map[[6]int]*ebiten.Image{}
	}
	foam := hexColor(a.SceneRules.Rules.Flood.Foam)
	width, height := e[0]-x0+1, s[1]-y0+8
	pix := make([]byte, width*height*4)
	set := func(x, y int, alpha float64) {
		if x < 0 || y < 0 || x >= width || y >= height || alpha <= 0 {
			return
		}
		i := 4 * (y*width + x)
		if pix[i+3] != 0 {
			return // the line itself first: the lap does not cover it
		}
		pix[i], pix[i+1], pix[i+2], pix[i+3] = premul(foam.R, alpha), premul(foam.G, alpha), premul(foam.B, alpha), uint8(alpha*255+.5)
	}
	t := float64((k+lag)%floodFrames) / floodFrames
	for x := w[0]; x <= e[0]; x++ {
		var y float64
		if x <= s[0] {
			y = float64(w[1]) + float64(s[1]-w[1])*float64(x-w[0])/math.Max(1, float64(s[0]-w[0]))
		} else {
			y = float64(s[1]) + float64(e[1]-s[1])*float64(x-s[0])/math.Max(1, float64(e[0]-s[0]))
		}
		ly, lx := int(math.Round(y))-y0, x-x0
		set(lx, ly, .7+.25*(.5+.5*math.Sin(2*math.Pi*(t+float64(lx)/23))))
		if (lx/2+k)%2 == 0 {
			set(lx, ly+1, .4)
		}
		lap := math.Mod(2*t+float64(lx)/37, 1) // 0 at the wall, 1 where it has faded out
		if o := 2 + int(lap*4); (lx+o)%3 != 0 {
			set(lx, ly+o, .65*(1-lap))
		}
	}
	img := ebiten.NewImage(width, height)
	img.WritePixels(pix)
	a.waterlines[key] = img
	return img, image.Pt(x0, y0)
}
