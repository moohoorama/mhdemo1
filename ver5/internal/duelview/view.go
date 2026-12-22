package duelview

import (
	"image"
	"image/color"
	"math"
	"sort"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/colorm"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"srpg/internal/duel"
	"srpg/internal/sprite"
)

const width, height = 1280, 850

const PlaybackSpeed = 2.0

// Params tunes the transition between battle and duel screens. Entering first scrolls
// the meeting point to the screen centre while the battle UI fades out (PanTime), then
// zooms the battle in by ZoomFactor as the duel's battlefield grows from StartScale to full
// size (ZoomTime), and last fades the duel's own UI (portraits, speech) in (UITime).
// Leaving plays the same in reverse.
type Params struct {
	PanTime, ZoomTime, UITime, ZoomFactor, StartScale float64
}

var Transition = Params{PanTime: .6, ZoomTime: .5, UITime: .4, ZoomFactor: 5, StartScale: .06}

func (p Params) Intro() float64 { return p.PanTime + p.ZoomTime + p.UITime }

type Fighter struct {
	Name        string
	Art, Troops *sprite.Art
	Alt         *sprite.Art // the look he takes in a feigned flight or a shot (his bow), when he duels in another first
	Portrait    *ebiten.Image
	CutIn       *ebiten.Image // widescreen close-up for the duel cut-in (graphics/portraits/cutin/<key>.jpg)
}

type View struct {
	Bubble   *Bubble
	Fighters [4]Fighter
	Story    duel.Story
	// Axis is the direction from the ally to the enemy on screen: SE (default), SW, NE or NW.
	Axis string
	// Tint is the arena's ground colour; the zero value keeps the default dirt.
	Tint color.NRGBA
	// Staged views follow the battle transition; others (the gallery) always show everything.
	Staged bool
	// Decor is the arena's scenery; nil leaves the ground bare.
	Decor *Decor
	// BubbleScale enlarges the speech bubbles (0 is 1), for screens where they read small.
	BubbleScale float64

	// Quiet hides the speech bubbles, while something plays over the duel's opening.
	Quiet bool
	// Focus is where the duelists meet, in battle canvas coordinates, for the camera.
	Focus [2]float64
	Time  float64
	// Clock is real seconds since the duel began; Time follows it between the two transitions.
	Clock   float64
	canvas  *ebiten.Image
	uiLayer *ebiten.Image
	// cw×ch is the arena canvas: the width×height design at (ox, oy) in its middle, widened
	// or deepened to the screen's shape so a screen of another shape sees more ground
	cw, ch int
	ox, oy float64
}

// fit shapes the arena canvas for a w×h screen and returns its images, cw×ch.
func (g *View) fit(w, h int) (canvas, uiLayer *ebiten.Image) {
	g.cw, g.ch = width, int(math.Round(width*float64(h)/float64(w)))
	if w*height > h*width {
		g.cw, g.ch = int(math.Round(height*float64(w)/float64(h))), height
	}
	g.ox, g.oy = float64(g.cw-width)/2, float64(g.ch-height)/2
	if g.canvas == nil || g.canvas.Bounds().Dx() != g.cw || g.canvas.Bounds().Dy() != g.ch {
		if g.canvas != nil {
			g.canvas.Deallocate()
			g.uiLayer.Deallocate()
		}
		layer := &ebiten.NewImageOptions{Unmanaged: true} // its own texture, off the shared atlas (gui.newLayer)
		g.canvas = ebiten.NewImageWithOptions(image.Rect(0, 0, g.cw, g.ch), layer)
		g.uiLayer = ebiten.NewImageWithOptions(image.Rect(0, 0, g.cw, g.ch), layer)
	}
	return g.canvas, g.uiLayer
}

// Length is the real duration of the whole presentation, transitions included.
func (g *View) Length() float64 {
	return g.Story.Duration()/PlaybackSpeed + 2*Transition.Intro()
}

// Advance moves the real clock and the story clock it drives.
func (g *View) Advance(dt float64) {
	g.Clock = max(0, min(g.Length(), g.Clock+dt))
	g.Time = max(0, min(g.Story.Duration(), (g.Clock-Transition.Intro())*PlaybackSpeed))
}

// Finish jumps to the start of the closing transition.
func (g *View) Finish() {
	g.Clock = max(g.Clock, g.Length()-Transition.Intro())
	g.Time = g.Story.Duration()
}

func ramp(p float64) float64 { return smooth(max(0, min(1, p))) }

func smooth(p float64) float64 { return p * p * (3 - 2*p) }

// Phase is how far the camera has scrolled to the meeting point (pan), how far the battle
// has zoomed into the duel (zoom) and how visible the duel's own UI is (ui), all 0..1. Pan
// runs first when entering and last when leaving.
func (g *View) Phase() (pan, zoom, ui float64) {
	if !g.Staged {
		return 1, 1, 1
	}
	t := max(0, min(g.Clock, g.Length()-g.Clock))
	p := Transition
	return ramp(t / p.PanTime), ramp((t - p.PanTime) / p.ZoomTime), ramp((t - p.PanTime - p.ZoomTime) / p.UITime)
}

// Cover is 1 once the duel fills the screen and the battle need not be drawn.
func (g *View) Cover() float64 {
	_, zoom, _ := g.Phase()
	return zoom
}

// Compose draws the battle map and its UI with the duel growing out of the screen centre.
// battle and battleUI are full-screen layers the same size as dst; the camera is already
// scrolled to the meeting point.
func (g *View) Compose(dst, battle, battleUI *ebiten.Image) {
	pan, zoom, ui := g.Phase()
	w, h := float64(dst.Bounds().Dx()), float64(dst.Bounds().Dy())
	canvas, _ := g.fit(dst.Bounds().Dx(), dst.Bounds().Dy())
	s := w / float64(g.cw)
	g.render(canvas, ui, true)
	k := math.Pow(max(1, Transition.ZoomFactor), zoom)
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterNearest}
	op.GeoM.Translate(-w/2, -h/2)
	op.GeoM.Scale(k, k)
	op.GeoM.Translate(w/2, h/2)
	dst.DrawImage(battle, op)
	if pan < 1 {
		op = &ebiten.DrawImageOptions{}
		op.ColorScale.ScaleAlpha(float32(1 - pan))
		dst.DrawImage(battleUI, op)
	}
	// Zoom is geometric so growth reads as steady rather than bursting at the end.
	k = math.Pow(Transition.StartScale, 1-zoom) * s
	op = &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Translate(-float64(g.cw)/2, -float64(g.ch)/2)
	op.GeoM.Scale(k, k)
	op.GeoM.Translate(w/2, h/2)
	op.ColorScale.ScaleAlpha(float32(smooth(zoom)))
	dst.DrawImage(canvas, op)
}

func shade(c color.NRGBA, k float64) color.NRGBA {
	f := func(v uint8) uint8 { return uint8(min(255, float64(v)*k)) }
	return color.NRGBA{f(c.R), f(c.G), f(c.B), 255}
}

func lerp8(a, b uint8, k float64) uint8 { return uint8(float64(a) + (float64(b)-float64(a))*k) }

func box(dst *ebiten.Image, x, y, w, h float64, c color.Color) {
	vector.FillRect(dst, float32(x), float32(y), float32(w), float32(h), c, false)
}

// at mirrors a default-axis (ally upper left, enemy lower right) arena point onto Axis.
func (g *View) at(x, y float64) (float64, float64) {
	if g.flipX() {
		x = width - x
	}
	if g.flipY() {
		y = 880 - y
	}
	return x + g.ox, y + g.oy
}

func (g *View) flipX() bool { return strings.HasSuffix(g.Axis, "W") }
func (g *View) flipY() bool { return strings.HasPrefix(g.Axis, "N") }

func (g *View) facing(dir string) string {
	if g.flipX() {
		dir = strings.NewReplacer("E", "W", "W", "E").Replace(dir)
	}
	if g.flipY() {
		dir = strings.NewReplacer("N", "S", "S", "N").Replace(dir)
	}
	return dir
}

func point(q float64) (float64, float64) { return (duel.Actor{Position: q}).ScreenPosition() }

type unitDraw struct {
	art       *sprite.Art
	dir, anim string
	frame     int
	x, y      float64
	fade      float64
	gray      float64
	// prop draws a scenery image at scale in place of art; hue turns its colours.
	prop  *Sprite
	scale float64
	hue   float64
	tint  color.NRGBA // multiplies a prop's colours when set
}

func drawProp(dst *ebiten.Image, u unitDraw) {
	op := &colorm.DrawImageOptions{}
	op.GeoM.Translate(-u.prop.PivotX, -u.prop.PivotY)
	op.GeoM.Scale(u.scale, u.scale)
	op.GeoM.Translate(u.x, u.y)
	var cm colorm.ColorM
	if u.hue != 0 {
		cm.ChangeHSV(u.hue, 1, 1)
	}
	if u.tint.A > 0 {
		cm.Scale(float64(u.tint.R)/255, float64(u.tint.G)/255, float64(u.tint.B)/255, float64(u.tint.A)/255)
	}
	cm.Scale(1, 1, 1, 1-u.fade)
	colorm.DrawImage(dst, u.prop.Image, cm, op)
}

func drawUnit(dst *ebiten.Image, u unitDraw, shadow bool) {
	if u.prop != nil {
		if !shadow {
			drawProp(dst, u)
		}
		return
	}
	pivot := u.art.Pivot
	im := u.art.Frame(u.dir, u.anim, u.frame)
	if shadow {
		pivot = u.art.ShadowPivot
		im = u.art.Shadow(u.dir, u.anim, u.frame)
	}
	op := &colorm.DrawImageOptions{}
	op.GeoM.Translate(-pivot[0], -pivot[1])
	op.GeoM.Scale(3, 3)
	op.GeoM.Translate(u.x, u.y)
	var cm colorm.ColorM
	if u.gray > 0 && !shadow {
		cm.ChangeHSV(0, 1-u.gray, 1)
	}
	cm.Scale(1, 1, 1, 1-u.fade)
	colorm.DrawImage(dst, im, cm, op)
}

func (g *View) Draw(dst *ebiten.Image) {
	_, _, ui := g.Phase()
	canvas, _ := g.fit(dst.Bounds().Dx(), dst.Bounds().Dy())
	if dst.Bounds().Dx() == g.cw && dst.Bounds().Dy() == g.ch {
		g.render(dst, ui, true)
		return
	}
	s := g.render(canvas, ui, false)
	sc := float64(dst.Bounds().Dx()) / float64(g.cw)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(sc, float64(dst.Bounds().Dy())/float64(g.ch))
	dst.DrawImage(canvas, op)
	g.drawBubbles(dst, s, sc, ui, true)
}

// render draws the battlefield, then, when inCanvas, the duel's UI at the given opacity.
// Without it the caller draws the speech bubbles itself, at the screen's resolution.
func (g *View) render(dst *ebiten.Image, ui float64, inCanvas bool) duel.State {
	s := g.draw(dst)
	switch {
	case !inCanvas:
	case ui >= 1:
		g.drawBubbles(dst, s, 1, 1, false)
	case ui > 0:
		if g.uiLayer == nil || g.uiLayer.Bounds() != dst.Bounds() {
			g.fit(dst.Bounds().Dx(), dst.Bounds().Dy())
		}
		g.uiLayer.Clear()
		g.drawBubbles(g.uiLayer, s, 1, 1, false)
		op := &ebiten.DrawImageOptions{}
		op.ColorScale.ScaleAlpha(float32(ui))
		dst.DrawImage(g.uiLayer, op)
	}
	return s
}

func (g *View) draw(dst *ebiten.Image) duel.State {
	s := g.Story.Sample(g.Time)
	dst.Fill(color.NRGBA{21, 27, 30, 255})
	// A subdued ground keeps existing pixel art and ink-wash portraits legible.
	far, near := color.NRGBA{74, 74, 63, 255}, color.NRGBA{93, 86, 71, 255}
	speck := color.NRGBA{126, 118, 91, 55}
	if g.Tint.A != 0 {
		far, near = shade(g.Tint, .8), g.Tint
		speck = shade(g.Tint, 1.35)
		speck.A = 55
	}
	for y := 0; y < g.ch; y += 4 {
		k := max(0, min(1, (float64(y)-g.oy-160)/550))
		box(dst, 0, float64(y), float64(g.cw), 4, color.NRGBA{lerp8(far.R, near.R, k), lerp8(far.G, near.G, k), lerp8(far.B, near.B, k), 255})
	}
	if g.Decor != nil && g.Decor.Speck.Image != nil {
		for i := range 160 * g.cw * g.ch / (width * height) {
			x := float64((i * 197) % g.cw)
			y := float64((i * 113) % g.ch)
			drawProp(dst, unitDraw{prop: &g.Decor.Speck, scale: decorScale, x: x, y: y, tint: speck})
		}
	}
	var units []unitDraw
	if g.Decor != nil {
		for _, u := range g.ground() {
			drawProp(dst, u)
		}
	}
	for side := range 2 {
		dir := "SE"
		if side == 1 {
			dir = "NW"
		}
		for rank := range 24 {
			for col := -24; col <= 24; col++ {
				// Ranks run across the duel axis; depth extends behind the front rank.
				x := float64(168 + col*44 - rank*44)
				y := float64(202 - col*22 - rank*22)
				if side == 1 {
					x = width - x
					y = 880 - y
				}
				x, y = g.at(x, y)
				if x < -120 || x > float64(g.cw)+120 || y < -160 || y > float64(g.ch)+160 {
					continue
				}
				if g.Decor != nil && flagCell(col, rank) {
					units = append(units, g.flag(side, col, rank, x, y))
					continue
				}
				if rank%2 != 0 || col%2 != 0 {
					continue
				}
				art := g.Fighters[side].Troops
				frame := art.FrameIndex("idle", g.Time*1000+float64((col+24)*63+rank*91))
				units = append(units, unitDraw{art: art, dir: g.facing(dir), anim: "idle", frame: frame, x: x, y: y})
			}
		}
	}
	shake := s.Impact * 5
	if !s.Critical {
		shake *= .35
	}
	dx := math.Sin(g.Time*160) * shake
	dy := math.Cos(g.Time*137) * shake
	for i, a := range s.Actors {
		if !a.Visible {
			continue
		}
		x, y := g.at(a.ScreenPosition())
		if s.ShakeSide < 0 || s.ShakeSide == i {
			x += dx
			y += dy
		}
		art := g.Fighters[i].Art
		if a.Alt && g.Fighters[i].Alt != nil {
			art = g.Fighters[i].Alt
		}
		frame := art.FrameIndex(a.Animation, a.MS)
		if a.Hold >= 0 {
			frame = min(a.Hold, art.Animations[a.Animation].Frames-1)
		}
		units = append(units, unitDraw{art: art, dir: g.facing(a.Facing), anim: a.Animation, frame: frame, x: x, y: y, fade: a.Fade, gray: a.Gray})
	}
	sort.SliceStable(units, func(i, j int) bool { return units[i].y < units[j].y })
	for _, u := range units {
		drawUnit(dst, u, true)
	}
	for _, u := range units {
		drawUnit(dst, u, false)
	}
	if s.Arrowing && g.Decor != nil && len(g.Decor.Arrow) > 0 {
		g.drawArrow(dst, s)
	}
	if s.Impact > 0 {
		def := 1
		if s.Attacker == 1 {
			def = 0
		}
		q := (s.Actors[s.Attacker].Position + s.Actors[def].Position) / 2
		lane := (s.Actors[s.Attacker].Lane + s.Actors[def].Lane) / 2
		if s.OnTarget {
			q, lane = s.Actors[def].Position, s.Actors[def].Lane
		}
		x, y := point(q)
		x -= lane * .45
		y += lane * .89
		x, y = g.at(x, y)
		g.Clash(dst, x, y-58, s.Impact, s.Critical)
	}
	if s.Flash > 0 {
		box(dst, 0, 0, float64(g.cw), float64(g.ch), color.NRGBA{255, 255, 245, uint8(s.Flash * 225)})
	}
	return s
}

// drawArrow draws the arrow of a shoot beat on its way from the shooter's chest to the target's, in the frame of
// its heading.
func (g *View) drawArrow(dst *ebiten.Image, s duel.State) {
	const chest = 58
	ax, ay := g.at(s.Actors[s.Attacker].ScreenPosition())
	tx, ty := g.at(s.Actors[defenderOf(s.Attacker)].ScreenPosition())
	ay, ty = ay-chest, ty-chest
	n := len(g.Decor.Arrow)
	i := int(math.Round(math.Atan2(ty-ay, tx-ax)/(2*math.Pi)*float64(n)+float64(n))) % n
	k := s.Arrow
	drawProp(dst, unitDraw{prop: &g.Decor.Arrow[i], scale: 3, x: ax + (tx-ax)*k, y: ay + (ty-ay)*k})
}

func defenderOf(side int) int {
	if side == 1 {
		return 0
	}
	return 1
}

// Clash is the flash where the duellists' weapons meet at (x, y), impact going from 1 to 0: the
// decor's rays (wider on a critical) and the dust the blow kicks up.
func (g *View) Clash(dst *ebiten.Image, x, y, impact float64, critical bool) {
	d := g.Decor
	if d == nil {
		return
	}
	frames := d.Clash
	if critical {
		frames = d.ClashCrit
	}
	if n := len(frames); n > 0 {
		f := min(n-1, int((1-impact)*float64(n)))
		drawProp(dst, unitDraw{prop: &frames[f], scale: decorScale, x: x, y: y})
	}
	if u, ok := g.burst(x, y+58, impact, critical); ok {
		drawUnit(dst, u, false)
	}
}

// bubbleTop places a bubble of height h above the head at headY. Near the top edge it moves
// below the feet instead of being pushed down over the fighter; below reports that, and the
// bubble then points up at the fighter.
func bubbleTop(headY, footY, h float64) (top float64, below bool) {
	const margin, bottomLimit = 12, 610
	top = headY - h
	if top < margin {
		top, below = footY+6, true
	}
	return max(margin, min(bottomLimit-h, top)), below
}

// drawBubbles draws the fighters' speech bubbles; sc is device pixels per canvas pixel and
// sharp draws the text at that resolution instead of at the canvas's.
func (g *View) drawBubbles(dst *ebiten.Image, s duel.State, sc, alpha float64, sharp bool) {
	if alpha <= 0 {
		return
	}
	for i, a := range s.Actors {
		if !a.Visible || a.Speech == "" || g.Quiet {
			continue
		}
		x, footY := g.at(a.ScreenPosition())
		headY := footY - g.Fighters[i].Art.TopOffset()*3
		k := max(1, g.BubbleScale)
		w, h := g.Bubble.Size(g.Fighters[i].Name, a.Speech)
		w, h = w*k, h*k
		fx := x
		x = max(12, min(float64(g.cw)-w-12, x-28*k))
		y, below := bubbleTop(headY-g.oy, footY-g.oy, h)
		y += g.oy
		tail := Tail{X: (fx - x) / k, Up: below}
		if sharp {
			g.Bubble.DrawSharp(dst, g.Fighters[i].Name, a.Speech, tail, x*sc, y*sc, sc*k, alpha)
		} else {
			g.Bubble.DrawText(dst, g.Fighters[i].Name, a.Speech, tail, x/k, y/k, k) // DrawText scales its position too
		}
	}
}
