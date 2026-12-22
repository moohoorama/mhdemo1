package gui

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/colorm"
	"srpg/internal/content"
	"srpg/internal/scenemap"
)

// A night stage is drawn under a blue dark, cut open round the fires burning on its cells, its
// torches (Stage.Lights), the lights its objects carry (a campfire, a lantern) and every unit (the torches the soldiers carry, so they can be told apart),
// with a warm glow over the fires. Radii are world pixels at zoom 1.
const (
	flameLight   = 150.0
	bigFireLight = 440.0
	emberLight   = 95.0
	torchLight   = 80.0
	unitLight    = 62.0
)

var (
	nightColor  = color.NRGBA{R: 8, G: 14, B: 38, A: 165}
	fireGlow    = color.NRGBA{R: 255, G: 150, B: 60, A: 255}
	crimsonGlow = color.NRGBA{R: 255, G: 95, B: 28, A: 255}

	battleTimeColors = map[string]color.NRGBA{
		"night":   nightColor,
		"dusk":    {R: 70, G: 28, B: 12, A: 95},
		"crimson": {R: 72, G: 15, B: 10, A: 122},
		"dawn":    {R: 30, G: 40, B: 80, A: 85},
	}
)

// nightLayers holds what a night needs between frames.
type nightLayers struct {
	on        bool
	lights    []image.Point
	fires     []nightFire      // a scene's fires
	props     []scenemap.Light // the lights the map's objects carry (scenemap.Attachment), canvas points
	color     color.NRGBA      // the dark's colour; nightColor when unset (a scene's dusk or dawn is lighter)
	glowColor color.NRGBA      // fire glow colour; fireGlow when unset
	glowAlpha float32          // fire glow alpha for normal flames; 0.22 when <= 0
	flat      bool             // an even wash with no lights cut out (a scene remembered)
	// torchless: the units carry no light of their own; extra lights the frame's own (burning arrows), canvas points
	torchless bool
	storm     bool        // under black clouds: rain and dust look wet
	grade     *lightGrade // the land recoloured instead of a wash (storm, ashen); nil for none
	extra     []scenemap.Light
	dark      *ebiten.Image // canvas-size scratch
	light     *ebiten.Image // a soft disc: opaque at the centre, clear at the rim
}

// nightFire is a scene fire at fractional cells; a big fire is a house or a quarter burning, seen from afar.
type nightFire struct {
	u, v float64
	big  bool
}

// lightCells are a stage's torch cells as points.
func lightCells(ps []content.Point) []image.Point {
	out := make([]image.Point, len(ps))
	for i, p := range ps {
		out[i] = image.Pt(p.X, p.Y)
	}
	return out
}

func (f *Field) setNight(on bool, lights []image.Point) {
	f.night.on, f.night.lights = on, lights
}

func (f *Field) setBattleTime(night bool, tod string, lights []image.Point) {
	if tod == "" && night {
		tod = "night"
	}
	f.night.on = tod != ""
	f.night.lights = lights
	f.night.color = battleTimeColors[tod]
	f.night.glowColor = color.NRGBA{}
	f.night.glowAlpha = 0
	if tod == "crimson" {
		f.night.glowColor = crimsonGlow
		f.night.glowAlpha = 0.065
	}
	f.night.flat = false
	f.night.torchless = false
	f.night.storm, f.night.grade = false, nil
}

// stormGround darkens the ground under black clouds, so the people stand out on it.
var stormGround = [3]float32{.66, .60, .68}

// stormColor is the light under black clouds: most of the colour gone, darker and bluer. The Xiangyang title shares it.
func stormColor() colorm.ColorM {
	var m colorm.ColorM
	m.ChangeHSV(0, .61, 1)
	m.Scale(.72, .79, .90, 1)
	m.Translate(-.045, -.031, .012, 0)
	return m
}

// stormPeople is the storm's light on the people alone: a little darker with their colours whole, so that armies
// tell apart in green, teal and blue. The ground and the scenery take the rest of stormColor before them.
var stormPeople = [3]float64{.92, .94, .97}

// stormBackdrop is what the ground needs so that it comes out in stormColor once stormPeople has gone over it too.
func stormBackdrop() colorm.ColorM {
	m := stormColor()
	m.Scale(1/stormPeople[0], 1/stormPeople[1], 1/stormPeople[2], 1)
	return m
}

// lightGrade is a light that recolours the land and leaves the people their own colours.
type lightGrade struct {
	backdrop func() colorm.ColorM // over the ground, its shadows and the raised tops
	ground   [3]float32           // over the ground's pictures, puddles left out
	scenery  [3]float32           // over the standing pieces, which take no colour matrix
	people   [3]float64           // over the whole picture last, the people with it
}

var (
	stormGrade = &lightGrade{backdrop: stormBackdrop, ground: stormGround, scenery: [3]float32{.74, .81, .93}, people: stormPeople}
	// ashenGrade is the light over a village burning down: the colour half gone from the land, a little rose in the
	// dark. The Xuzhou title shares its matrix.
	ashenGrade = &lightGrade{backdrop: ashenColor, ground: [3]float32{1, 1, 1}, scenery: [3]float32{.93, .90, .93}, people: [3]float64{1, 1, 1}}
)

func ashenColor() colorm.ColorM {
	var m colorm.ColorM
	m.ChangeHSV(0, .54, .84)
	m.Scale(1.03, .98, .99, 1)
	m.Translate(.03, .01, .015, 0)
	return m
}

// sceneSurround is the colour past the edge of a scene map. The storm recolours the canvas alone, which is clear out
// there, so the surround takes the storm's light here; the washes of the other lights cover it on the canvas.
func (f *Field) sceneSurround() color.Color {
	brown := color.RGBA{68, 27, 13, 255}
	if !f.night.on || !f.night.storm {
		return brown
	}
	m := stormColor()
	return m.Apply(brown)
}

// recolor puts the canvas through a colour matrix.
func (f *Field) recolor(m colorm.ColorM) {
	n, c := &f.night, f.Canvas
	n.scratch(c.Bounds())
	n.dark.DrawImage(c, &ebiten.DrawImageOptions{Blend: ebiten.BlendCopy})
	colorm.DrawImage(c, n.dark, m, &colorm.DrawImageOptions{Blend: ebiten.BlendCopy})
}

// scratch readies the canvas-size layer.
func (n *nightLayers) scratch(b image.Rectangle) {
	if n.dark != nil && n.dark.Bounds() == b {
		return
	}
	if n.dark != nil {
		n.dark.Deallocate()
	}
	n.dark = newLayer(b.Dx(), b.Dy())
}

// drawNight lays the dark over the canvas and lights it round fires, torches and units.
func (f *Field) drawNight(clockMS float64, units []*unitVis) {
	n := &f.night
	if !n.on {
		return
	}
	c := f.Canvas
	if gr := n.grade; gr != nil {
		if gr.people != [3]float64{1, 1, 1} {
			var m colorm.ColorM
			m.Scale(gr.people[0], gr.people[1], gr.people[2], 1)
			f.recolor(m)
		}
		return
	}
	n.scratch(c.Bounds())
	if n.light == nil {
		n.light = softDisc()
	}
	type lamp struct {
		x, y   float64 // canvas point
		radius float64
		fire   bool
		big    bool
	}
	var lamps []lamp
	at := func(u, v, lift, radius float64, fire, big bool) lamp {
		x, y := f.Center(u, v)
		return lamp{x, y - lift, radius, fire, big}
	}
	cell := func(p image.Point, radius float64, fire bool) lamp {
		return at(float64(p.X), float64(p.Y), f.Lift(p.X, p.Y), radius, fire, false)
	}
	for _, p := range f.looksInOrder() {
		switch f.looks[p] {
		case "flame":
			lamps = append(lamps, cell(p, flameLight, true))
		case "ember":
			lamps = append(lamps, cell(p, emberLight, true))
		}
	}
	for _, p := range n.lights {
		lamps = append(lamps, cell(p, torchLight, false))
	}
	for _, l := range n.props {
		lamps = append(lamps, lamp{l.X, l.Y, l.Radius, l.Glow, false})
	}
	for _, p := range n.fires {
		r := flameLight
		if p.big {
			r = bigFireLight
		}
		lamps = append(lamps, at(p.u, p.v, f.Lift(int(p.u), int(p.v)), r, true, p.big))
	}
	for _, l := range n.extra {
		lamps = append(lamps, lamp{l.X, l.Y, l.Radius, l.Glow, false})
	}
	for _, u := range units {
		if !n.torchless && !u.gone && u.visible() {
			lamps = append(lamps, at(u.u, u.v, u.lift+f.groundLift(u.u, u.v), unitLight, false, false))
		}
	}
	z := f.renderZoom
	if z <= 0 {
		z = 1
	}
	t := clockMS / 1000
	place := func(l lamp, scale float64) *ebiten.DrawImageOptions {
		x, y := f.renderPoint(l.x, l.y)
		su, sv := l.x/32, l.y/16 // a phase of its own for each lamp
		flicker := 1 + .05*math.Sin(t*7.3+su*13+sv*7) + .03*math.Sin(t*13.1+su)
		if l.big { // a big fire heaves slowly and flares
			flicker = 1 + .12*math.Sin(t*2.3+su*5) + .07*math.Sin(t*5.9+sv*3) + .04*math.Sin(t*13.7+su)
		}
		r := l.radius * z * flicker * scale
		w := float64(n.light.Bounds().Dx())
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		op.GeoM.Translate(-w/2, -w/2)
		op.GeoM.Scale(2*r/w, 2*r/w*.62) // flattened like the ground it lights
		op.GeoM.Translate(x, y)
		return op
	}
	dark := n.color
	if dark.A == 0 {
		dark = nightColor
	}
	n.dark.Fill(dark)
	if n.flat {
		lamps = nil
	}
	for _, l := range lamps {
		op := place(l, 1)
		op.Blend = ebiten.BlendDestinationOut
		n.dark.DrawImage(n.light, op)
	}
	var darkOp *ebiten.DrawImageOptions
	if f.Map.Scene {
		darkOp = &ebiten.DrawImageOptions{Blend: ebiten.BlendSourceAtop}
	}
	c.DrawImage(n.dark, darkOp)
	glow := n.glowColor
	if glow.A == 0 {
		glow = fireGlow
	}
	baseGlowAlpha := n.glowAlpha
	if baseGlowAlpha <= 0 {
		baseGlowAlpha = .22
	}
	for _, l := range lamps {
		if !l.fire {
			continue
		}
		op := place(l, .8)
		op.Blend = ebiten.BlendLighter
		op.ColorScale.ScaleWithColor(glow)
		if l.big {
			op.ColorScale.ScaleAlpha(.34)
		} else {
			op.ColorScale.ScaleAlpha(baseGlowAlpha)
		}
		c.DrawImage(n.light, op)
	}
}

// softDisc is a white disc whose alpha falls from 1 at the centre to 0 at the rim.
func softDisc() *ebiten.Image {
	const s = 128
	img := image.NewNRGBA(image.Rect(0, 0, s, s))
	for y := range s {
		for x := range s {
			d := math.Hypot(float64(x)+.5-s/2, float64(y)+.5-s/2) / (s / 2)
			a := max(0, 1-d)
			img.SetNRGBA(x, y, color.NRGBA{R: 255, G: 255, B: 255, A: uint8(255 * a * a * (3 - 2*a))})
		}
	}
	return ebiten.NewImageFromImage(img)
}
