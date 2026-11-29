package gui

import (
	"encoding/json"
	"image/color"
	"log"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// An ink-map show (Step.Ink) brings an ink-wash map of the Han lands up over a story scene, fading in and out, and
// plays cues on it while they talk: the warlords' names surfacing one by one, a
// power's ink spreading over its land, a region lit in gold, a brush stroke drawn as a march. Its pictures and places
// are graphics/inkmap/<show>/ (show.json, baked by tools/ui/inkmap_bake.py). A step names a cue as
// "<show> <verb> [id]": open, marks, wash <region>, stroke <stroke>, close.

// inkShowDef is a show's show.json: the stretch of land its map shows (mercator between those longitudes and
// latitudes) and what its cues draw on it.
type inkShowDef struct {
	Lon0, Lon1, Lat0, Lat1 float64
	Regions                map[string]inkRegion
	Marks                  []inkMark
	Strokes                map[string]inkStroke
}

// inkRegion is a land a wash covers: its name written at At, the ink spreading out from From, and its Tone (ink: a
// power's heavy black, wash: a lighter grey, gold: the land the speaker points to). Poly is for the baking only.
type inkRegion struct {
	Label    string
	At, From [2]float64
	Tone     string
	Poly     [][2]float64
}

// inkMark is a name surfacing on the map at a place; once the wash of the region it is In comes, it sinks again.
type inkMark struct {
	Name string
	At   [2]float64
	In   string
}

// inkStroke is a line drawn with the brush along Points, Width UI px at its start and thinning, an arrow head at
// its end when it is a march (red), and its Label written there.
type inkStroke struct {
	Points [][2]float64
	Width  float64
	Tone   string
	Label  string
}

// inkShow is a show playing in the scene: when each cue began, in frames.
type inkShow struct {
	name               string
	def                *inkShowDef
	open, close, marks int
	wash, stroke       map[string]int
	mapImg, dab, layer *ebiten.Image
	regions            map[string]*ebiten.Image
}

const (
	inkOpenTicks   = 70  // the map coming up over the stage
	inkCloseTicks  = 60  // and going again
	inkMarkGap     = 16  // between one warlord's name and the next
	inkWashTicks   = 120 // a wash spreading over its land
	inkStrokeTicks = 80  // a march drawn from end to end
	inkMapHeight   = .88 // the map's height in screen heights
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
	s := g.scene
	f := strings.Fields(cue)
	if s == nil || len(f) < 2 {
		return
	}
	if s.ink == nil || s.ink.name != f[0] {
		show, err := g.loadInkShow(f[0])
		if err != nil {
			log.Printf("ink map %s: %v", f[0], err)
			return
		}
		s.ink = show
	}
	k, now := s.ink, g.ticks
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
	k := &inkShow{name: name, def: def, open: -1, close: -1, marks: -1, wash: map[string]int{}, stroke: map[string]int{}, regions: map[string]*ebiten.Image{}}
	for file, dst := range map[string]**ebiten.Image{"map": &k.mapImg, "dab": &k.dab} {
		if *dst, err = pic(file); err != nil {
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
	}
	return color.NRGBA{R: 44, G: 36, B: 30, A: 255}, .5
}

func ease(t float64) float64 { t = math.Max(0, math.Min(1, t)); return 1 - math.Pow(1-t, 3) }

// drawInkMap draws the scene's show over the stage, under the dialogue.
func (g *Game) drawInkMap(dst *ebiten.Image) {
	s := g.scene
	if s == nil || s.ink == nil || s.ink.open < 0 {
		return
	}
	k, now := s.ink, g.ticks
	open := ease(float64(now-k.open) / inkOpenTicks)
	if k.close >= 0 {
		open = math.Min(open, 1-ease(float64(now-k.close)/inkCloseTicks))
		if open <= 0 {
			s.ink = nil
			return
		}
	}
	// the whole show is drawn on a layer of its own, which comes up over the stage and goes again as one
	if k.layer == nil || k.layer.Bounds() != dst.Bounds() {
		k.layer = ebiten.NewImageWithOptions(dst.Bounds(), nil)
	}
	layer := k.layer
	layer.Clear()
	rect(layer, 0, 0, float32(uiW), float32(uiH), color.NRGBA{R: 30, G: 20, B: 16, A: 238})
	// the map fills most of the height, its far south under the dialogue
	sc := float64(uiH) * inkMapHeight / float64(k.mapImg.Bounds().Dy())
	mw := float64(k.mapImg.Bounds().Dx()) * sc
	mx := (float64(uiW) - mw) / 2
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(sc, sc)
	op.GeoM.Translate(mx, 0)
	drawScaled(layer, k.mapImg, op)
	at := func(p [2]float64) (float64, float64) {
		d := k.def
		merc := func(lat float64) float64 { return math.Log(math.Tan(math.Pi/4 + lat*math.Pi/360)) }
		return mx + (p[0]-d.Lon0)/(d.Lon1-d.Lon0)*mw, (merc(d.Lat1) - merc(p[1])) / (merc(d.Lat1) - merc(d.Lat0)) * float64(uiH) * inkMapHeight
	}
	g.drawInkWashes(layer, k, sc, mx, at)
	g.drawInkMarks(layer, k, at)
	g.drawInkStrokes(layer, k, at)
	lop := &ebiten.DrawImageOptions{}
	lop.GeoM.Translate(float64(dst.Bounds().Min.X), float64(dst.Bounds().Min.Y))
	lop.ColorScale.ScaleAlpha(float32(open))
	dst.DrawImage(layer, lop)
}

// drawInkWashes spreads each washed region's ink as far as it has come, and writes its name once it has mostly come.
func (g *Game) drawInkWashes(dst *ebiten.Image, k *inkShow, sc, mx float64, at func([2]float64) (float64, float64)) {
	if inkShader == nil {
		sh, err := ebiten.NewShader([]byte(inkShaderSrc))
		if err != nil {
			panic(err)
		}
		inkShader = sh
	}
	ids := slices.Sorted(maps.Keys(k.def.Regions))
	rank := map[string]int{"wash": 0, "ink": 1, "gold": 2} // the light washes first, the powers over them, the gold on top
	slices.SortStableFunc(ids, func(a, b string) int { return rank[k.def.Regions[a].Tone] - rank[k.def.Regions[b].Tone] })
	for _, id := range ids {
		start, ok := k.wash[id]
		r, def := k.regions[id], k.def.Regions[id]
		if !ok || r == nil {
			continue
		}
		p := float64(g.ticks-start) / inkWashTicks * 1.15
		c, thick := inkTone(def.Tone)
		if def.Tone == "gold" {
			thick += .06 * math.Sin(float64(g.ticks)/40)
		}
		a := float32(thick)
		tint := []float32{float32(c.R) / 255 * a, float32(c.G) / 255 * a, float32(c.B) / 255 * a, a}
		op := &ebiten.DrawRectShaderOptions{Images: [4]*ebiten.Image{r}, Uniforms: map[string]any{"Progress": float32(p), "Tint": tint}}
		op.GeoM.Scale(sc*drawPx, sc*drawPx)
		op.GeoM.Translate(mx*drawPx+drawOX, drawOY)
		b := r.Bounds()
		dst.DrawRectShader(b.Dx(), b.Dy(), inkShader, op)
		if p > .55 {
			x, y := at(def.At)
			fg := color.NRGBA{R: 236, G: 226, B: 200, A: 255}
			if def.Tone == "gold" {
				fg = color.NRGBA{R: 255, G: 220, B: 140, A: 255}
			}
			g.inkLabel(dst, def.Label, x, y, 44, fg, math.Min(1, (p-.55)/.4))
		}
	}
}

// drawInkMarks brings the warlords' names up one after another, each with rings spreading from its place, and lets
// the ones whose land a wash has taken sink away.
func (g *Game) drawInkMarks(dst *ebiten.Image, k *inkShow, at func([2]float64) (float64, float64)) {
	if k.marks < 0 {
		return
	}
	ring := color.NRGBA{R: 240, G: 200, B: 120, A: 255}
	for i, m := range k.def.Marks {
		t := g.ticks - k.marks - i*inkMarkGap
		if t < 0 {
			continue
		}
		alpha := math.Min(1, float64(t)/24)
		if start, ok := k.wash[m.In]; ok && m.In != "" {
			alpha *= 1 - math.Min(1, math.Max(0, float64(g.ticks-start-30))/50)
		}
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
		g.inkLabel(dst, m.Name, x, y-30, 30, color.NRGBA{R: 236, G: 220, B: 180, A: 255}, alpha*.9)
	}
}

// drawInkStrokes lays each stroke with the brush as far as it has been drawn: dabs along its line, thinning toward
// the end, an arrow head on a march, and its name at the end once it is done.
func (g *Game) drawInkStrokes(dst *ebiten.Image, k *inkShow, at func([2]float64) (float64, float64)) {
	for _, id := range slices.Sorted(maps.Keys(k.def.Strokes)) {
		start, ok := k.stroke[id]
		st := k.def.Strokes[id]
		if !ok || len(st.Points) < 2 {
			continue
		}
		p := ease(float64(g.ticks-start) / inkStrokeTicks)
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
		if p >= 1 && st.Tone == "red" { // the arrow head: two short strokes back from the point
			for _, turn := range []float64{2.6, -2.6} {
				hx := dir[0]*math.Cos(turn) - dir[1]*math.Sin(turn)
				hy := dir[0]*math.Sin(turn) + dir[1]*math.Cos(turn)
				for d := 0.0; d < w*3.2; d += step {
					drawDab(dst, k.dab, last[0]+hx*d, last[1]+hy*d, w*1.1*(1-d/(w*4)), c, thick)
				}
			}
		}
		if st.Label != "" && p >= 1 {
			g.inkLabel(dst, st.Label, last[0], last[1]-46, 36, color.NRGBA{R: 255, G: 200, B: 160, A: 255}, math.Min(1, float64(g.ticks-start-inkStrokeTicks)/30))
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
