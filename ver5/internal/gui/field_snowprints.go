package gui

import (
	"image"
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
)

// snowPrint is one footprint or hoofprint stamped into snowy ground as a unit walks across it.
type snowPrint struct {
	u, v    float64 // map cell coordinates
	lift    float64 // vertical lift on knolls
	angle   float64 // screen-space travel angle (radians)
	mounted bool    // cavalry / mounted archer hoofprints vs infantry boot prints
	side    float64 // -1 or +1 alternating left/right stride
	bornMS  float64 // clockMS when stamped
}

type snowPrintTrack struct {
	u, v  float64
	step  int
	valid bool
}

type snowPrints struct {
	items  []snowPrint
	tracks map[string]snowPrintTrack
	boot   *ebiten.Image
	hoof   *ebiten.Image
}

const (
	snowPrintMax       = 640
	snowPrintStride    = 0.28 // cell distance between consecutive troop tracks
	snowPrintFadeStart = 6000 // ms before falling snow starts softening the track
	snowPrintFadeSpan  = 30000
	snowPrintMinAlpha  = 0.45
)

func (sp *snowPrints) dispose() {
	for _, im := range []*ebiten.Image{sp.boot, sp.hoof} {
		if im != nil {
			im.Deallocate()
		}
	}
	sp.boot, sp.hoof = nil, nil
	sp.items = nil
	sp.tracks = nil
}

// snowPrintGround reports whether small-tile glyph t holds snow that takes footprints.
func snowPrintGround(t byte) bool {
	switch t {
	case '.', 'f', 'u', 'U', 'd', 'r', 'l', 'z':
		return true
	}
	return false
}

func isMountedLook(look string) bool {
	return strings.Contains(look, "cavalry") ||
		strings.Contains(look, "horse") ||
		strings.Contains(look, "chariot") ||
		strings.Contains(look, "rider") ||
		strings.Contains(look, "tiger")
}

// updateAndDrawSnowPrints records fresh tracks under moving units on snowy maps and draws all
// accumulated prints on the ground layer (below units and standing props).
func (f *Field) updateAndDrawSnowPrints(dst *ebiten.Image, clockMS float64, units []*unitVis) {
	if f.weather.kind != "snow" && (f.Map == nil || f.Map.Snow <= 0) {
		return
	}
	if !f.Map.Native {
		return
	}
	sp := &f.snowPrints
	if sp.tracks == nil {
		sp.tracks = map[string]snowPrintTrack{}
	}
	if sp.boot == nil {
		sp.boot = makeBootPrint()
		sp.hoof = makeHoofPrint()
	}

	// 1. Track unit movement and stamp footprints along their stride.
	seen := make(map[string]bool, len(units))
	for _, u := range units {
		if u == nil || u.dying >= 0 || u.killed {
			continue
		}
		seen[u.id] = true
		tr := sp.tracks[u.id]
		if !tr.valid {
			sp.tracks[u.id] = snowPrintTrack{u: u.u, v: u.v, valid: true}
			continue
		}
		du, dv := u.u-tr.u, u.v-tr.v
		dist := math.Hypot(du, dv)
		// Ignore teleports / map resets (jump > 2.5 cells in one frame).
		if dist > 2.5 {
			sp.tracks[u.id] = snowPrintTrack{u: u.u, v: u.v, step: tr.step, valid: true}
			continue
		}
		if dist < snowPrintStride {
			continue
		}
		// Screen-space isometric direction: dx = (du - dv) * 16, dy = (du + dv) * 8.
		angle := math.Atan2((du+dv)*8, (du-dv)*16)
		mounted := isMountedLook(u.look)
		cx, cy := int(math.Round(u.u)), int(math.Round(u.v))
		t := f.small(2*cx, 2*cy)
		if snowPrintGround(t) {
			lift := 0.0
			if isKnoll(t) {
				lift = knollLift * 0.45
			}
			side := 1.0
			if tr.step%2 == 1 {
				side = -1.0
			}
			// Stamp slightly behind the unit's current feet so the trail emerges naturally behind it.
			bu := u.u - du*0.25
			bv := u.v - dv*0.25
			sp.items = append(sp.items, snowPrint{
				u:       bu,
				v:       bv,
				lift:    lift,
				angle:   angle,
				mounted: mounted,
				side:    side,
				bornMS:  clockMS,
			})
			if len(sp.items) > snowPrintMax {
				sp.items = sp.items[len(sp.items)-snowPrintMax:]
			}
		}
		sp.tracks[u.id] = snowPrintTrack{u: u.u, v: u.v, step: tr.step + 1, valid: true}
	}
	for id := range sp.tracks {
		if !seen[id] {
			delete(sp.tracks, id)
		}
	}

	if len(sp.items) == 0 {
		return
	}

	// 2. Render footprints onto the ground canvas.
	for _, p := range sp.items {
		px, py := f.Center(p.u, p.v)
		py -= p.lift * K
		// Offset slightly perpendicular to travel direction for alternating left/right stride.
		perpX := -math.Sin(p.angle)
		perpY := math.Cos(p.angle) * 0.55 // foreshortened for isometric plane
		spread := 3.6
		if p.mounted {
			spread = 5.0
		}
		px += perpX * p.side * spread
		py += perpY*p.side*spread + 3.0

		if !f.DrawBounds.Empty() {
			r := image.Rect(int(px)-20, int(py)-20, int(px)+20, int(py)+20)
			if !r.Overlaps(f.DrawBounds) {
				continue
			}
		}

		alpha := float32(0.95)
		if age := clockMS - p.bornMS; age > snowPrintFadeStart {
			frac := math.Min(1.0, (age-snowPrintFadeStart)/snowPrintFadeSpan)
			alpha = float32(0.95*(1.0-frac) + snowPrintMinAlpha*frac)
		}
		img := sp.boot
		if p.mounted {
			img = sp.hoof
		}
		b := img.Bounds()
		op := &ebiten.DrawImageOptions{}
		f.shadeScenery(dst, op, px, py)
		op.GeoM.Translate(-float64(b.Dx())/2, -float64(b.Dy())/2)
		op.GeoM.Rotate(p.angle)
		op.GeoM.Scale(1.0, 0.78) // isometric ground foreshortening
		op.GeoM.Translate(math.Round(px), math.Round(py))
		f.renderOp(dst, op)
		op.ColorScale.ScaleAlpha(alpha)
		dst.DrawImage(img, op)
	}
}

// makeBootPrint draws a trampled snow patch with crisp infantry footprints (pointing +X before rotation).
func makeBootPrint() *ebiten.Image {
	const w, h = 16, 10
	im := image.NewNRGBA(image.Rect(0, 0, w, h))
	trough := color.NRGBA{R: 176, G: 192, B: 212, A: 145} // compressed snow halo
	deep := color.NRGBA{R: 112, G: 128, B: 152, A: 230}   // shadowed boot indent
	mud := color.NRGBA{R: 132, G: 128, B: 122, A: 170}    // faint trampled earth under snow
	rim := color.NRGBA{R: 244, G: 248, B: 255, A: 135}    // pushed-up snow rim

	// Soft trampled oval base
	for y := 1; y < h-1; y++ {
		for x := 1; x < w-1; x++ {
			dx := (float64(x) - 7.5) / 6.8
			dy := (float64(y) - 4.5) / 3.8
			if dx*dx+dy*dy <= 1.0 {
				im.SetNRGBA(x, y, trough)
			}
		}
	}
	// Two staggered boot prints in the compressed snow
	for _, o := range [][2]int{{2, 2}, {8, 5}} {
		ox, oy := o[0], o[1]
		for _, pt := range [][2]int{{0, 1}, {1, 1}, {3, 1}, {4, 1}, {3, 2}, {4, 2}} {
			im.SetNRGBA(ox+pt[0], oy+pt[1], deep)
		}
		im.SetNRGBA(ox+1, oy+2, mud)
		im.SetNRGBA(ox+3, oy+1, mud)
		if oy > 0 {
			for _, pt := range [][2]int{{1, 0}, {3, 0}, {4, 0}} {
				im.SetNRGBA(ox+pt[0], oy+pt[1], rim)
			}
		}
	}
	return ebiten.NewImageFromImage(im)
}

// makeHoofPrint draws a churning cavalry track in snow with deep paired hoof indents and churned earth.
func makeHoofPrint() *ebiten.Image {
	const w, h = 20, 12
	im := image.NewNRGBA(image.Rect(0, 0, w, h))
	trough := color.NRGBA{R: 166, G: 182, B: 204, A: 165}
	deep := color.NRGBA{R: 96, G: 108, B: 128, A: 235}
	earth := color.NRGBA{R: 128, G: 118, B: 104, A: 200}
	rim := color.NRGBA{R: 244, G: 248, B: 255, A: 145}

	// Trampled cavalry snow rut
	for y := 1; y < h-1; y++ {
		for x := 1; x < w-1; x++ {
			dx := (float64(x) - 9.5) / 8.8
			dy := (float64(y) - 5.5) / 4.6
			if dx*dx+dy*dy <= 1.0 {
				im.SetNRGBA(x, y, trough)
			}
		}
	}
	// Three staggered horseshoe-like hoof indents with churned winter earth
	for _, o := range [][2]int{{2, 2}, {9, 6}, {13, 3}} {
		ox, oy := o[0], o[1]
		for _, pt := range [][2]int{{0, 1}, {1, 0}, {2, 0}, {3, 1}, {1, 2}, {2, 2}} {
			im.SetNRGBA(ox+pt[0], oy+pt[1], deep)
		}
		for _, pt := range [][2]int{{1, 1}, {2, 1}} {
			im.SetNRGBA(ox+pt[0], oy+pt[1], earth)
		}
		if oy > 0 {
			im.SetNRGBA(ox+1, oy-1, rim)
			im.SetNRGBA(ox+2, oy-1, rim)
		}
	}
	return ebiten.NewImageFromImage(im)
}
