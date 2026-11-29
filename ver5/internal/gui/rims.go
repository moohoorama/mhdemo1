package gui

import (
	"image"
	"image/color"
	"maps"
	"math"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
)

// The screens mark one box at a time with the select_rim picture sliced 9 ways: a line just outside the box and a
// glow fading inside it.
//   - what the player picked by hand: white, breathing once every two seconds (selectRim);
//   - a guide toward the next step: the story's green plates, yellow for gear, sky for a promotion, breathing faster
//     (breathingRim) until the player presses what it marks (the story's plates) or does what it asks. The
//     first time a game shows a guide, a rim the size of the screen centred on its box closes on it (guideIntro);
//   - what stands as it is (the deputy now, the piece worn, the tab open) is not rimmed: it keeps a still mark.

// rimOut is how far outside the box it marks the rim's picture reaches; rimCorner is its corner in UI px.
const rimOut, rimCorner = 3, 16

// glowRim draws the rim around r tinted c at opacity a.
func (g *Game) glowRim(dst *ebiten.Image, r image.Rectangle, c color.NRGBA, a float32) {
	s, ok := g.assets.UI["select_rim"]
	if !ok || len(s.Frames) == 0 {
		return
	}
	var cs ebiten.ColorScale
	cs.ScaleWithColor(c)
	cs.ScaleAlpha(a)
	r = r.Inset(-rimOut)
	nineSliceTinted(dst, s.Frames[0], rimCorner, max(0, min(rimCorner, r.Dx()/2, r.Dy()/2)), r, cs)
}

// breath goes from 0 to 1 and back once every period seconds.
func (g *Game) breath(period float64) float64 {
	return .5 + .5*math.Sin(g.uiSeconds*2*math.Pi/period)
}

// selectRim marks the row or box the player picked.
func (g *Game) selectRim(dst *ebiten.Image, r image.Rectangle) {
	g.glowRim(dst, r, white, float32(.55+.45*g.breath(2)))
}

// breathingRim marks a guide's box, breathing between its colours at rest (a) and lit (b), unless guide kind is
// having its first showing.
func (g *Game) breathingRim(dst *ebiten.Image, r image.Rectangle, kind string, a, b color.NRGBA) {
	if g.guideIntroAt(kind, r, b) {
		return
	}
	k := g.breath(1.4)
	mix := func(p, q uint8) uint8 { return uint8(float64(p) + (float64(q)-float64(p))*k) }
	g.glowRim(dst, r, color.NRGBA{R: mix(a.R, b.R), G: mix(a.G, b.G), B: mix(a.B, b.B), A: 255}, float32(.75+.25*k))
}

// guideIntroSeconds is how long the first showing of a guide takes to close on its box.
const guideIntroSeconds = 1.0

// guideIntro is a guide's first showing: a rim in its lit colour, the size of the screen and centred on the box it
// marks, closes on the box, fast at first and gently at the end, and darkens from faint as it goes. The box is
// asked for again every frame, so it follows a box that moves; when nothing asks for it for a frame the showing
// stops unseen and plays again next time. Guides that first show together close on their boxes together.
type guideIntro struct {
	start float64
	to    image.Rectangle
	c     color.NRGBA
	drawn int // the frame that last asked for it
}

// guideIntroAt starts or carries on guide kind's first showing toward r, unless the game has had it already. It
// reports whether the showing takes the rim's place this frame (every box of the kind waits for it to end);
// drawGuideIntro draws it over the whole screen.
func (g *Game) guideIntroAt(kind string, r image.Rectangle, c color.NRGBA) bool {
	if g.S.Engine == nil || g.S.Engine.Guided(kind) {
		return false
	}
	in := g.guideShows[kind]
	if in == nil {
		if g.guideShows == nil {
			g.guideShows = map[string]*guideIntro{}
		}
		in = &guideIntro{start: g.uiSeconds, c: c}
		g.guideShows[kind] = in
	}
	if in.drawn != g.drawn { // the first box asked for in a frame is the one it closes on
		in.to, in.drawn = r, g.drawn
	}
	return true
}

// drawGuideIntro draws the guide showings in progress on top of the screen and notes those that end in the game.
func (g *Game) drawGuideIntro(dst *ebiten.Image) {
	for _, kind := range slices.Sorted(maps.Keys(g.guideShows)) {
		in := g.guideShows[kind]
		if in.drawn < g.drawn || g.S.Engine == nil {
			delete(g.guideShows, kind)
			continue
		}
		t := min(1, (g.uiSeconds-in.start)/guideIntroSeconds)
		k := math.Sin(t * math.Pi / 2)
		c := in.to.Min.Add(in.to.Max).Div(2)
		from := image.Rect(c.X-uiW/2, c.Y-uiH/2, c.X+uiW/2, c.Y+uiH/2)
		lerp := func(a, b int) int { return a + int(math.Round(float64(b-a)*k)) }
		r := image.Rect(lerp(from.Min.X, in.to.Min.X), lerp(from.Min.Y, in.to.Min.Y), lerp(from.Max.X, in.to.Max.X), lerp(from.Max.Y, in.to.Max.Y))
		g.glowRim(dst, r, in.c, float32(.15+.85*k))
		if t >= 1 {
			g.S.Engine.MarkGuided(kind)
			delete(g.guideShows, kind)
		}
	}
}
