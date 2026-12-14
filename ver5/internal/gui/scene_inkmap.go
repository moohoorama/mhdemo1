package gui

import (
	"encoding/json"
	"fmt"
	"image/color"
	"log"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// An ink-map show (Step.Ink) brings an ink-wash map of the Han lands up over a story scene, fading in and out, and
// plays cues on it while they talk: the warlords' names surfacing one by one, a
// power's ink spreading over its land, a region lit in gold, a brush stroke drawn as a march. Its pictures and places
// are graphics/inkmap/<show>/ (show.json, baked by tools/ui/inkmap_bake.py). A step names a cue as
// "<show> <verb> [id]": open, marks (every mark without an ID, one after another), close; wash or fade <region>
// (fade lifts a stroke too),
// stroke <stroke>, mark or unmark <mark ID>, clash or unclash <clash>. A last field "+<seconds>" holds the cue back
// that long without holding up the line (a delayed step would keep its words waiting).

// inkShowDef is a show's show.json: the stretch of land its map shows (mercator between those longitudes and
// latitudes) and what its cues draw on it.
type inkShowDef struct {
	Lon0, Lon1, Lat0, Lat1 float64
	Solid                  bool // the map stands on black and hides the stage altogether (the recaps between acts)
	Regions                map[string]inkRegion
	Marks                  []inkMark
	Strokes                map[string]inkStroke
	Clashes                map[string]inkClash
}

// inkClash is two crossed swords put down where powers fight.
type inkClash struct{ At [2]float64 }

// inkRegion is a land a wash covers: its name written at At, the ink spreading out from From, and its Tone (ink: a
// power's heavy black, deep: a cooler black for its rival, wash: a lighter grey, gold: the land the speaker points to,
// fire: a burning red, veil: the dark ground fogging what lies beyond, baked from a Soft region). Poly and
// Layer are for the baking only: regions of one layer never overlap. A region with no Label writes nothing.
type inkRegion struct {
	Label    string
	At, From [2]float64
	Tone     string
	Poly     [][2]float64
	Layer    int
}

// inkMark is a name surfacing on the map at a place; once the wash of the region it is In comes, it sinks again.
// A mark with an ID comes and goes by its own cues (mark, unmark) instead, Portrait the face shown over its name.
type inkMark struct {
	ID, Name, Portrait string
	At                 [2]float64
	In                 string
	Off                [2]float64 `json:",omitempty"` // UI px the name and face sit away from the place, when marks crowd
}

// inkStroke is a line drawn with the brush along Points, Width UI px at its start and thinning, an arrow head at
// its end when it is a march (red, or Arrow), and its Label written there.
type inkStroke struct {
	Points [][2]float64
	Width  float64
	Tone   string
	Label  string
	Arrow  bool `json:",omitempty"`
}

// inkMapBounds is the mercator stretch of the shared base map (graphics/inkmap/map.json, written with map.png by
// tools/ui/inkmap_bake.py --base).
type inkMapBounds struct{ Lon0, Lon1, Lat0, Lat1 float64 }

func mercY(lat float64) float64 { return math.Log(math.Tan(math.Pi/4 + lat*math.Pi/360)) }

// inkBaseMap loads the single shared ink-wash base map (graphics/inkmap/map.png + map.json) once.
func (a *Assets) inkBaseMap() (*ebiten.Image, inkMapBounds) {
	if a.inkMapBounds == nil {
		a.inkMapBounds = &inkMapBounds{}
		dir := filepath.Join(a.dir, "inkmap")
		if b, err := os.ReadFile(filepath.Join(dir, "map.json")); err == nil {
			if err = json.Unmarshal(b, a.inkMapBounds); err != nil {
				log.Printf("ink base map bounds: %v", err)
			}
		}
		if pix, err := loadRGBA(filepath.Join(dir, "map.png")); err == nil {
			a.inkMapImg = ebiten.NewImageFromImage(pix)
		} else {
			log.Printf("ink base map: %v", err)
		}
	}
	return a.inkMapImg, *a.inkMapBounds
}

// inkShow is a show playing in the scene: when each cue began, in frames.
type inkShow struct {
	name               string
	def                *inkShowDef
	tick               float64 // speed-scaled frame clock (60/s at 1x)
	open, close, marks int
	wash, stroke       map[string]int
	fade, on, off      map[string]int // a region's wash fading; a mark (by ID) or a clash put down and taken away
	mapImg, dab, layer *ebiten.Image
	mapBounds          inkMapBounds
	swords             *ebiten.Image
	regions            map[string]*ebiten.Image
}

const (
	inkOpenTicks   = 70  // the map coming up over the stage
	inkCloseTicks  = 60  // and going again
	inkMarkGap     = 16  // between one warlord's name and the next
	inkWashTicks   = 120 // a wash spreading over its land
	inkStrokeTicks = 80  // a march drawn from end to end
	inkMapHeight   = .88 // the map's height in screen heights
	inkFadeTicks   = 60  // a wash lifting off its land
)

var inkShader *ebiten.Shader

// inkShaderSrc draws a region's wash as far as it has spread: the picture's alpha is the ink, its grey (over the
// alpha) when the ink reaches the dot; Progress runs 0 → 1.15 and Tint is the ink's colour, premultiplied.
const inkShaderSrc = `//kage:unit pixels
package main

var Progress float
var Tint vec4

func Fragment(dst vec4, src vec2, color vec4) vec4 {
	c := imageSrc0At(src)
	if c.a <= 0.0 {
		return vec4(0)
	}
	arrive := c.r / c.a
	k := clamp((Progress-arrive)/0.14, 0.0, 1.0)
	return Tint * c.a * k
}
`

// inkCue starts a cue of a show in the playing scene, loading the show the first time it is named.
func (g *Game) inkCue(cue string) {
	if g.scene != nil {
		g.inkCueOn(&g.scene.ink, cue)
	}
}

// inkCueOn starts a cue of a show held in *slot (a scene's, or a recap played out of the game), loading the show
// into it the first time it is named.
func (g *Game) inkCueOn(slot **inkShow, cue string) {
	f := strings.Fields(cue)
	delay := 0.0
	if n := len(f); n > 2 && strings.HasPrefix(f[n-1], "+") {
		delay, _ = strconv.ParseFloat(f[n-1][1:], 64)
		f = f[:n-1]
	}
	if len(f) < 2 {
		return
	}
	if *slot == nil || (*slot).name != f[0] {
		show, err := g.loadInkShow(f[0])
		if err != nil {
			log.Printf("ink map %s: %v", f[0], err)
			return
		}
		*slot = show
	}
	k, now := *slot, int((*slot).tick)+int(delay*60)
	switch {
	case f[1] == "open":
		k.open, k.close = now, -1
	case f[1] == "close":
		k.close = now
	case f[1] == "marks":
		k.marks = now
	case f[1] == "wash" && len(f) > 2:
		k.wash[f[2]] = now
	case f[1] == "stroke" && len(f) > 2:
		k.stroke[f[2]] = now
	case f[1] == "fade" && len(f) > 2:
		k.fade[f[2]] = now
	case (f[1] == "mark" || f[1] == "clash") && len(f) > 2:
		k.on[f[2]] = now
		delete(k.off, f[2])
	case (f[1] == "unmark" || f[1] == "unclash") && len(f) > 2:
		k.off[f[2]] = now
	}
}

func (g *Game) loadInkShow(name string) (*inkShow, error) {
	dir := filepath.Join(g.assets.dir, "inkmap", name)
	b, err := os.ReadFile(filepath.Join(dir, "show.json"))
	if err != nil {
		return nil, err
	}
	def := &inkShowDef{}
	if err = json.Unmarshal(b, def); err != nil {
		return nil, err
	}
	pic := func(file string) (*ebiten.Image, error) {
		pix, err := loadRGBA(filepath.Join(dir, file+".png"))
		if err != nil {
			return nil, err
		}
		return ebiten.NewImageFromImage(pix), nil
	}
	k := &inkShow{name: name, def: def, open: -1, close: -1, marks: -1, wash: map[string]int{}, stroke: map[string]int{},
		fade: map[string]int{}, on: map[string]int{}, off: map[string]int{}, regions: map[string]*ebiten.Image{}}
	k.mapImg, k.mapBounds = g.assets.inkBaseMap()
	if k.mapImg == nil || k.mapBounds.Lon1 == k.mapBounds.Lon0 {
		return nil, fmt.Errorf("shared ink base map missing")
	}
	if k.dab, err = pic("dab"); err != nil {
		return nil, err
	}
	if len(def.Clashes) > 0 {
		if k.swords, err = pic("swords"); err != nil {
			return nil, err
		}
	}
	for id := range def.Regions {
		if k.regions[id], err = pic("region_" + id); err != nil {
			return nil, err
		}
	}
	return k, nil
}

// inkTone is the colour of a tone and how thick its ink lies.
func inkTone(tone string) (color.NRGBA, float64) {
	switch tone {
	case "ink":
		return color.NRGBA{R: 12, G: 8, B: 6, A: 255}, .66
	case "gold":
		return color.NRGBA{R: 240, G: 200, B: 120, A: 255}, .34
	case "red":
		return color.NRGBA{R: 200, G: 56, B: 38, A: 255}, .92
	case "fire":
		return color.NRGBA{R: 210, G: 70, B: 36, A: 255}, .5
	case "deep":
		return color.NRGBA{R: 16, G: 20, B: 28, A: 255}, .6
	// the powers' own colours, darkened toward the map's brown: blue, green, crimson and yellow
	case "blue":
		return color.NRGBA{R: 44, G: 54, B: 72, A: 255}, .6
	case "green":
		return color.NRGBA{R: 68, G: 84, B: 54, A: 255}, .58
	case "crimson":
		return color.NRGBA{R: 100, G: 50, B: 38, A: 255}, .58
	case "yellow":
		return color.NRGBA{R: 122, G: 100, B: 56, A: 255}, .52
	case "pale": // a lesser power: the land only a little lighter
		return color.NRGBA{R: 214, G: 196, B: 160, A: 255}, .13
	case "veil": // the land beyond the one the show tells of, fogged into the dark ground
		return color.NRGBA{R: 30, G: 20, B: 16, A: 255}, .86
	}
	return color.NRGBA{R: 44, G: 36, B: 30, A: 255}, .5
}

func ease(t float64) float64 { t = math.Max(0, math.Min(1, t)); return 1 - math.Pow(1-t, 3) }

// drawInkMap draws the scene's show over the stage, under the dialogue.
func (g *Game) drawInkMap(dst *ebiten.Image) {
	if s := g.scene; s != nil && s.ink != nil && !g.drawInkShow(dst, s.ink) {
		s.ink = nil
	}
}

// drawInkShow draws a show over dst; false once it has closed.
func (g *Game) drawInkShow(dst *ebiten.Image, k *inkShow) bool {
	now := int(k.tick)
	if k.open < 0 || now < k.open {
		return true
	}
	open := ease(float64(now-k.open) / inkOpenTicks)
	if k.close >= 0 {
		open = math.Min(open, 1-ease(float64(now-k.close)/inkCloseTicks))
		if open <= 0 {
			return false
		}
	}
	// the whole show is drawn on a layer of its own, which comes up over the stage and goes again as one
	if k.layer == nil || k.layer.Bounds() != dst.Bounds() {
		k.layer = ebiten.NewImageWithOptions(dst.Bounds(), nil)
	}
	layer := k.layer
	layer.Clear()
	// filled to the image's own bounds: uiW×uiH is rounded down and would leave the last device pixel uncovered
	ground := color.NRGBA{R: 30, G: 20, B: 16, A: 238}
	if k.def.Solid {
		dst.Fill(color.Black)
		ground.A = 255
	}
	layer.Fill(ground)
	// the map fills most of the height, its far south under the dialogue; a solid one (no dialogue) all of it
	height := inkMapHeight
	if k.def.Solid {
		height = 1
	}
	d, mb := k.def, k.mapBounds
	mh := float64(uiH) * height
	mw := mh * ((d.Lon1 - d.Lon0) * math.Pi / 180) / (mercY(d.Lat1) - mercY(d.Lat0))
	mx := (float64(uiW) - mw) / 2
	bw, bh := float64(k.mapImg.Bounds().Dx()), float64(k.mapImg.Bounds().Dy())
	u0 := (d.Lon0 - mb.Lon0) / (mb.Lon1 - mb.Lon0)
	u1 := (d.Lon1 - mb.Lon0) / (mb.Lon1 - mb.Lon0)
	v0 := (mercY(mb.Lat1) - mercY(d.Lat1)) / (mercY(mb.Lat1) - mercY(mb.Lat0))
	v1 := (mercY(mb.Lat1) - mercY(d.Lat0)) / (mercY(mb.Lat1) - mercY(mb.Lat0))
	sx, sy := mw/((u1-u0)*bw), mh/((v1-v0)*bh)
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(sx, sy)
	op.GeoM.Translate(mx-u0*bw*sx, -v0*bh*sy)
	drawScaled(layer, k.mapImg, op)
	at := func(p [2]float64) (float64, float64) {
		return mx + (p[0]-d.Lon0)/(d.Lon1-d.Lon0)*mw, (mercY(d.Lat1) - mercY(p[1])) / (mercY(d.Lat1) - mercY(d.Lat0)) * mh
	}
	g.drawInkWashes(layer, k, mh, mx, at)
	g.drawInkStrokes(layer, k, at)
	g.drawInkClashes(layer, k, at)
	g.drawInkMarks(layer, k, at)
	lop := &ebiten.DrawImageOptions{}
	lop.GeoM.Translate(float64(dst.Bounds().Min.X), float64(dst.Bounds().Min.Y))
	lop.ColorScale.ScaleAlpha(float32(open))
	dst.DrawImage(layer, lop)
	return true
}

// drawInkWashes spreads each washed region's ink as far as it has come, and writes its name once it has mostly come.
func (g *Game) drawInkWashes(dst *ebiten.Image, k *inkShow, mh, mx float64, at func([2]float64) (float64, float64)) {
	if inkShader == nil {
		sh, err := ebiten.NewShader([]byte(inkShaderSrc))
		if err != nil {
			panic(err)
		}
		inkShader = sh
	}
	ids := slices.Sorted(maps.Keys(k.def.Regions))
	rank := map[string]int{"wash": 0, "pale": 0, "deep": 1, "ink": 1, "blue": 1, "crimson": 1, "yellow": 1, "fire": 2, "gold": 3, "green": 3, "veil": 4} // the light washes first, the powers over them, the gold on top, a veil over all
	slices.SortStableFunc(ids, func(a, b string) int { return rank[k.def.Regions[a].Tone] - rank[k.def.Regions[b].Tone] })
	for _, id := range ids {
		start, ok := k.wash[id]
		r, def := k.regions[id], k.def.Regions[id]
		if !ok || r == nil {
			continue
		}
		p := (k.tick - float64(start)) / inkWashTicks * 1.15
		c, thick := inkTone(def.Tone)
		if def.Tone == "gold" {
			thick += .06 * math.Sin(k.tick/40)
		}
		gone := 1.0
		if f, ok := k.fade[id]; ok {
			gone = 1 - ease((k.tick-float64(f))/inkFadeTicks)
			if gone <= 0 {
				continue
			}
		}
		thick *= gone
		a := float32(thick)
		tint := []float32{float32(c.R) / 255 * a, float32(c.G) / 255 * a, float32(c.B) / 255 * a, a}
		b := r.Bounds()
		sc := mh / float64(b.Dy())
		op := &ebiten.DrawRectShaderOptions{Images: [4]*ebiten.Image{r}, Uniforms: map[string]any{"Progress": float32(p), "Tint": tint}}
		op.GeoM.Scale(sc*drawPx, sc*drawPx)
		op.GeoM.Translate(mx*drawPx+drawOX, drawOY)
		dst.DrawRectShader(b.Dx(), b.Dy(), inkShader, op)
		if p > .55 && def.Label != "" {
			x, y := at(def.At)
			fg := color.NRGBA{R: 236, G: 226, B: 200, A: 255}
			if def.Tone == "gold" {
				fg = color.NRGBA{R: 255, G: 220, B: 140, A: 255}
			}
			g.inkLabel(dst, def.Label, x, y, 44, fg, math.Min(1, (p-.55)/.4)*gone)
		}
	}
}

// drawInkMarks brings the names up, each with rings spreading from its place: those without an ID one after another
// on the marks cue, sinking again once a wash takes their land; those with one by their own cues, with a face.
func (g *Game) drawInkMarks(dst *ebiten.Image, k *inkShow, at func([2]float64) (float64, float64)) {
	ring := color.NRGBA{R: 240, G: 200, B: 120, A: 255}
	group := 0
	for _, m := range k.def.Marks {
		var t int
		alpha := 1.0
		if m.ID == "" {
			if k.marks < 0 {
				continue
			}
			t = int(k.tick) - k.marks - group*inkMarkGap
			group++
			if start, ok := k.wash[m.In]; ok && m.In != "" {
				alpha *= 1 - math.Min(1, math.Max(0, k.tick-float64(start)-30)/50)
			}
		} else {
			on, ok := k.on[m.ID]
			if !ok {
				continue
			}
			t = int(k.tick) - on
			if off, ok := k.off[m.ID]; ok {
				alpha *= 1 - math.Min(1, math.Max(0, k.tick-float64(off))/40)
			}
		}
		if t < 0 {
			continue
		}
		alpha *= math.Min(1, float64(t)/24)
		if alpha <= 0 {
			continue
		}
		x, y := at(m.At)
		if t < 90 { // a ring or two as the name comes up
			for j := range 2 {
				u := float64(t-j*20) / 70
				if u > 0 && u < 1 {
					circle(dst, x, y, 4+u*34, 1.6, withAlpha(ring, .6*(1-u)*alpha))
				}
			}
		}
		dot(dst, x, y, 3, withAlpha(ring, .9*alpha))
		if m.Off != [2]float64{} {
			strokeLine(dst, float32(x), float32(y), float32(x+m.Off[0]), float32(y+m.Off[1]-18), 1, withAlpha(ring, .5*alpha))
		}
		x, y = x+m.Off[0], y+m.Off[1]
		g.inkLabel(dst, m.Name, x, y-30, 30, color.NRGBA{R: 236, G: 220, B: 180, A: 255}, alpha*.9)
		if m.Portrait == "" {
			continue
		}
		if face := g.assets.portrait(m.Portrait); face != nil {
			const size = 60.0
			fy := y - 52 - size + 8*(1-math.Min(1, float64(t)/24))
			rect(dst, float32(x-size/2-3), float32(fy-3), size+6, size+6, withAlpha(color.NRGBA{R: 20, G: 13, B: 10, A: 255}, alpha))
			fop := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
			fop.GeoM.Scale(size/float64(face.Bounds().Dx()), size/float64(face.Bounds().Dy()))
			fop.GeoM.Translate(x-size/2, fy)
			fop.ColorScale.ScaleAlpha(float32(alpha))
			drawScaled(dst, face, fop)
			strokeRect(dst, float32(x-size/2-1), float32(fy-1), size+2, size+2, 1.5, withAlpha(ring, .85*alpha))
		}
	}
}

// drawInkClashes puts crossed swords down where powers fight: they land a little large and settle, shaking once.
func (g *Game) drawInkClashes(dst *ebiten.Image, k *inkShow, at func([2]float64) (float64, float64)) {
	for _, id := range slices.Sorted(maps.Keys(k.def.Clashes)) {
		on, ok := k.on[id]
		if !ok || k.swords == nil {
			continue
		}
		t := k.tick - float64(on)
		alpha := math.Min(1, t/10)
		if off, ok := k.off[id]; ok {
			alpha *= 1 - math.Min(1, math.Max(0, k.tick-float64(off))/30)
		}
		if alpha <= 0 {
			continue
		}
		x, y := at(k.def.Clashes[id].At)
		size := 100 * (1.5 - .5*ease(t/14))
		if t >= 14 && t < 26 {
			x += 3 * math.Sin(t*2.2) * (26 - t) / 12
		}
		if t >= 12 && t < 60 { // a ring of dust as they land
			u := (t - 12) / 48
			circle(dst, x, y, 18+u*40, 2, withAlpha(color.NRGBA{R: 230, G: 120, B: 80, A: 255}, .5*(1-u)*alpha))
		}
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		op.GeoM.Scale(size/float64(k.swords.Bounds().Dx()), size/float64(k.swords.Bounds().Dy()))
		op.GeoM.Translate(x-size/2, y-size/2)
		op.ColorScale.ScaleAlpha(float32(alpha))
		drawScaled(dst, k.swords, op)
	}
}

// drawInkStrokes lays each stroke with the brush as far as it has been drawn: dabs along its line, thinning toward
// the end, an arrow head on a march, and its name at the end once it is done.
func (g *Game) drawInkStrokes(dst *ebiten.Image, k *inkShow, at func([2]float64) (float64, float64)) {
	for _, id := range slices.Sorted(maps.Keys(k.def.Strokes)) {
		start, ok := k.stroke[id]
		st := k.def.Strokes[id]
		if !ok || len(st.Points) < 2 || k.tick < float64(start) {
			continue
		}
		p := ease((k.tick - float64(start)) / inkStrokeTicks)
		pts := make([][2]float64, len(st.Points))
		total := 0.0
		for i, q := range st.Points {
			x, y := at(q)
			pts[i] = [2]float64{x, y}
			if i > 0 {
				total += math.Hypot(x-pts[i-1][0], y-pts[i-1][1])
			}
		}
		c, thick := inkTone(st.Tone)
		if f, ok := k.fade[id]; ok {
			if thick *= 1 - ease((k.tick-float64(f))/inkFadeTicks); thick <= 0 {
				continue
			}
		}
		w := math.Max(2, st.Width)
		step := math.Max(1, w*.3)
		done, end := 0.0, total*p
		var last, dir [2]float64
		for i := 1; i < len(pts) && done < end; i++ {
			a, b := pts[i-1], pts[i]
			seg := math.Hypot(b[0]-a[0], b[1]-a[1])
			for d := 0.0; d <= seg && done+d <= end; d += step {
				f := (done + d) / total
				x, y := a[0]+(b[0]-a[0])*d/seg, a[1]+(b[1]-a[1])*d/seg
				r := w * (1 - .45*f)
				drawDab(dst, k.dab, x, y, r*2, c, thick)
				last, dir = [2]float64{x, y}, [2]float64{(b[0] - a[0]) / seg, (b[1] - a[1]) / seg}
			}
			done += seg
		}
		if p >= 1 && (st.Tone == "red" || st.Arrow) { // the arrow head: two short strokes back from the point
			for _, turn := range []float64{2.6, -2.6} {
				hx := dir[0]*math.Cos(turn) - dir[1]*math.Sin(turn)
				hy := dir[0]*math.Sin(turn) + dir[1]*math.Cos(turn)
				for d := 0.0; d < w*3.2; d += step {
					drawDab(dst, k.dab, last[0]+hx*d, last[1]+hy*d, w*1.1*(1-d/(w*4)), c, thick)
				}
			}
		}
		if st.Label != "" && p >= 1 {
			g.inkLabel(dst, st.Label, last[0], last[1]-46, 36, color.NRGBA{R: 255, G: 200, B: 160, A: 255}, math.Min(1, (k.tick-float64(start)-inkStrokeTicks)/30))
		}
	}
}

// drawDab presses the brush once, d UI px across, centred on (x, y), in colour c at alpha.
func drawDab(dst, dab *ebiten.Image, x, y, d float64, c color.NRGBA, alpha float64) {
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(d/float64(dab.Bounds().Dx()), d/float64(dab.Bounds().Dy()))
	op.GeoM.Translate(x-d/2, y-d/2)
	op.ColorScale.ScaleWithColor(c)
	op.ColorScale.ScaleAlpha(float32(alpha))
	drawScaled(dst, dab, op)
}

// inkLabel writes s in brush script centred on (x, y), alpha its opacity, with a dark halo so it reads on any ink.
func (g *Game) inkLabel(dst *ebiten.Image, s string, x, y, size float64, c color.NRGBA, alpha float64) {
	if alpha <= 0 {
		return
	}
	f := g.brush(size * drawPx)
	w, h := text.Measure(s, f, size*drawPx)
	for _, o := range [][2]float64{{-2, 0}, {2, 0}, {0, -2}, {0, 2}, {0, 0}} {
		op := &text.DrawOptions{}
		op.GeoM.Translate((x+o[0])*drawPx+drawOX-w/2, (y+o[1])*drawPx+drawOY-h/2)
		if o != [2]float64{} {
			op.ColorScale.ScaleWithColor(color.NRGBA{R: 14, G: 9, B: 7, A: 255})
			op.ColorScale.ScaleAlpha(float32(alpha * .7))
		} else {
			op.ColorScale.ScaleWithColor(c)
			op.ColorScale.ScaleAlpha(float32(alpha))
		}
		text.Draw(dst, s, f, op)
	}
}
