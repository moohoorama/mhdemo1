package gui

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"
)

// victoryBanner is the battle's victory presentation before the merit window opens:
// a pre-rendered ink-wash crimson-gold ribbon unrolls across the screen, "승리" appears
// in stately serif, a pre-rendered hand-carved vermilion seal ("승전") stamps beside it
// with a soft additive glow burst, the stage name and army victory line appear, and
// pre-rendered 32x32 cubic-falloff glow particles drift upward in additive blend as both
// luminous rising haze (아지랑이) and warm light motes.
type victoryBanner struct {
	stage string
	army  string
	round int
	t     float64
	haze  []victoryParticle
	motes []victoryParticle
}

type victoryParticle struct {
	x, y       float64 // normalized screen coordinates (0..1)
	vx, vy     float64 // normalized units/sec
	swayAmp    float64 // horizontal sinusoidal sway amplitude
	swayFreq   float64
	size       float64 // diameter in UI px at z=1
	brightness float64 // peak additive brightness
	phase      float64
	delay      float64
	warm       bool // warm gold tint vs soft white-ivory
}

const (
	vicDim       = .38
	vicRibbonAt  = .04
	vicRibbonDur = .52
	vicWriteAt   = .32
	vicWriteDur  = .48
	vicSealAt    = .76
	vicSealDur   = .26
	vicBurstDur  = .55
	vicSubAt     = .90
	vicSubDur    = .36
	vicHoldUntil = 2.38
	vicFade      = .45
	vicLength    = vicHoldUntil + vicFade
	vicHazeCount = 26
	vicMoteCount = 36
)

func (g *Game) showVictory(stageID string) {
	if g.fastTest {
		return
	}
	stageName := ""
	round := 0
	if g.S != nil {
		for _, st := range g.S.Data.Stages {
			if st.ID == stageID {
				stageName = st.Name
				break
			}
		}
		o := g.S.View()
		if stageName == "" && o.Stage >= 0 && o.Stage < len(g.S.Data.Stages) {
			stageName = g.S.Data.Stages[o.Stage].Name
		}
		round = o.Round
	}
	army := "아군 승리"
	if g.S != nil {
		army = g.lordName() + "군 승리"
	}
	r := rand.New(rand.NewPCG(91, uint64(len(stageName)*31+round+1)))

	// Soft rising haze puffs (아지랑이) drawn additively with victory-glow.png
	haze := make([]victoryParticle, vicHazeCount)
	for i := range haze {
		haze[i] = victoryParticle{
			x:          .06 + r.Float64()*.88,
			y:          .36 + r.Float64()*.36,
			vx:         (r.Float64() - .5) * .018,
			vy:         -(.028 + r.Float64()*.042),
			swayAmp:    .010 + r.Float64()*.018,
			swayFreq:   1.6 + r.Float64()*1.8,
			size:       95 + r.Float64()*135,
			brightness: .09 + r.Float64()*.11,
			phase:      r.Float64() * 2 * math.Pi,
			delay:      .05 + r.Float64()*.55,
			warm:       r.Float64() < .45,
		}
	}

	// Crisp glowing light motes rising across the screen
	motes := make([]victoryParticle, vicMoteCount)
	for i := range motes {
		motes[i] = victoryParticle{
			x:          .06 + r.Float64()*.88,
			y:          .34 + r.Float64()*.38,
			vx:         (r.Float64() - .5) * .035,
			vy:         -(.045 + r.Float64()*.085),
			swayAmp:    .006 + r.Float64()*.014,
			swayFreq:   2.4 + r.Float64()*2.6,
			size:       14 + r.Float64()*22,
			brightness: .42 + r.Float64()*.48,
			phase:      r.Float64() * 2 * math.Pi,
			delay:      .12 + r.Float64()*.75,
			warm:       r.Float64() < .68,
		}
	}

	g.victoryBanner = &victoryBanner{
		stage: stageName,
		army:  army,
		round: round,
		haze:  haze,
		motes: motes,
	}
	g.victorySounded = true
	g.sfx("victory")
}

// skipVictory finishes the victory banner early when the player clicks or presses Enter.
func (g *Game) skipVictory() bool {
	b := g.victoryBanner
	if b == nil {
		return false
	}
	if b.t < vicHoldUntil {
		b.t = vicHoldUntil
	} else {
		g.victoryBanner = nil
	}
	return true
}

// advanceVictoryBanner runs on real time; fast replay plays it twice as fast.
func (g *Game) advanceVictoryBanner(dt float64) {
	b := g.victoryBanner
	if b == nil {
		return
	}
	if g.speed > 1 || g.autoplay {
		dt *= 2
	}
	if b.t += dt; b.t >= vicLength {
		g.victoryBanner = nil
	}
}

func (g *Game) drawVictoryBanner(dst *ebiten.Image) {
	b := g.victoryBanner
	if b == nil {
		return
	}
	fadeOut := 1 - phase(b.t, vicHoldUntil, vicFade)
	if fadeOut <= 0 {
		return
	}

	// Atmospheric dark-warm dim
	dimA := phase(b.t, 0, vicDim) * fadeOut
	rect(dst, 0, 0, float32(uiW), float32(uiH), color.NRGBA{R: 10, G: 7, B: 6, A: uint8(148 * dimA)})

	// Responsive vertical layout centered on screen
	z := min(1, float64(uiH)/Height)
	at := func(y float64) float64 { return float64(uiH)/2 + (y-Height/2)*z }
	cx := float64(uiW) / 2

	// Layer 1: Rising luminous haze (아지랑이) behind the ribbon via additive 32x32 glow sprite
	g.drawVictoryParticles(dst, b.haze, b.t, fadeOut, z)

	// Pre-rendered ink-wash crimson-gold ribbon unrolling left to right
	ribK := bezier(.5, 0, .2, 1, phase(b.t, vicRibbonAt, vicRibbonDur))
	ribCy := at(410)
	g.drawVictoryRibbon(dst, ribCy, z, ribK, fadeOut)

	// Soft additive golden-ivory bloom behind the central title
	if bloomP := phase(b.t, vicWriteAt, vicWriteDur); bloomP > 0 {
		g.drawGlowAdditive(dst, cx-14*z, ribCy, 440*z, 190*z, .22*bloomP*fadeOut, true)
	}

	// Stage name above the ribbon (NotoSerifKR)
	if b.stage != "" {
		s := phase(b.t, vicSubAt-.08, vicSubDur)
		if s > 0 {
			sf := g.serif(24*z, 700)
			sw := spacedWidth(b.stage, sf, .28)
			sy := at(242 - 10*(1-s))
			shadowC := color.NRGBA{R: 8, G: 5, B: 4, A: uint8(200 * s * fadeOut)}
			textC := color.NRGBA{R: 240, G: 222, B: 180, A: uint8(235 * s * fadeOut)}
			writeSpaced(dst, b.stage, sf, cx-sw/2+2*z, sy+2*z, .28, shadowC)
			writeSpaced(dst, b.stage, sf, cx-sw/2, sy, .28, textC)
		}
	}

	// Central title "승리" in NotoSerifKR (matching "유비군 승리")
	if titleP := phase(b.t, vicWriteAt, vicWriteDur); titleP > 0 {
		eased := bezier(.2, .85, .25, 1, titleP)
		sf := g.serif(132*z, 900)
		const title = "승리"
		const spacing = .24
		tw := spacedWidth(title, sf, spacing)
		// Offset slightly left to balance the carved crimson seal on the right
		tx := cx - tw/2 - 28*z
		ty := ribCy - 78*z + 14*z*(1-eased)
		a := min(1, titleP/.65) * fadeOut
		shadowC := color.NRGBA{R: 12, G: 5, B: 4, A: uint8(230 * a)}
		goldIvory := color.NRGBA{R: 252, G: 238, B: 196, A: uint8(255 * a)}
		// Soft layered ink shadow for high legibility over the lacquer ribbon
		writeSpaced(dst, title, sf, tx+4*z, ty+5*z, spacing, shadowC)
		writeSpaced(dst, title, sf, tx-1.5*z, ty+1.5*z, spacing, color.NRGBA{R: 16, G: 6, B: 5, A: uint8(150 * a)})
		writeSpaced(dst, title, sf, tx, ty, spacing, goldIvory)

		// Hand-carved vermilion seal ("승전") slamming down beside "승리"
		g.drawVictorySeal(dst, tx+tw+22*z, ribCy, z, b.t, fadeOut)
	}

	// Subtitle below the ribbon: "제N턴 · 유비군 승리" in NotoSerifKR
	sub := b.army
	if b.round > 0 {
		sub = fmt.Sprintf("제%d턴 · %s", b.round, b.army)
	}
	if subP := phase(b.t, vicSubAt, vicSubDur); subP > 0 {
		sf := g.serif(36*z, 900)
		sw := spacedWidth(sub, sf, .26)
		sy := at(552 + 14*(1-subP))
		a := subP * fadeOut
		// Subtle additive light haze behind the subtitle instead of a vector underline
		g.drawGlowAdditive(dst, cx, sy+22*z, sw*1.35, 52*z, .16*a, true)
		writeSpaced(dst, sub, sf, cx-sw/2+2*z, sy+3*z, .26, color.NRGBA{R: 10, G: 6, B: 4, A: uint8(220 * a)})
		writeSpaced(dst, sub, sf, cx-sw/2, sy, .26, color.NRGBA{R: 246, G: 214, B: 118, A: uint8(255 * a)})
	}

	// Layer 2: Crisp floating light motes over the scene in additive blend
	g.drawVictoryParticles(dst, b.motes, b.t, fadeOut, z)
}

// drawVictoryRibbon reveals the pre-rendered ink-wash ribbon from left to right with a feathered edge.
func (g *Game) drawVictoryRibbon(dst *ebiten.Image, cy, z, k, fadeOut float64) {
	if k <= 0 || fadeOut <= 0 || g.assets == nil || g.assets.VictoryRibbon == nil {
		return
	}
	img := g.assets.VictoryRibbon
	iw, ih := img.Bounds().Dx(), img.Bounds().Dy()
	// Span full screen width; keep ribbon height proportional and dignified
	targetW := float64(uiW)
	targetH := 288 * z
	sx := targetW / float64(iw)
	sy := targetH / float64(ih)
	top := cy - targetH/2

	const featherPx = 56.0
	edge := k * (float64(iw) + featherPx)
	solid := min(iw, int(edge-featherPx))
	if solid > 0 {
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		op.GeoM.Scale(sx, sy)
		op.GeoM.Translate(0, top)
		op.ColorScale.ScaleAlpha(float32(fadeOut))
		drawScaled(dst, img.SubImage(image.Rect(0, 0, solid, ih)).(*ebiten.Image), op)
	}
	for i := max(0, solid); i < min(iw, int(edge)); i += 4 {
		w := min(4, iw-i)
		a := max(0, min(1, 1-(float64(i)-float64(solid))/featherPx))
		op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		op.GeoM.Scale(sx, sy)
		op.GeoM.Translate(float64(i)*sx, top)
		op.ColorScale.ScaleAlpha(float32(fadeOut * a))
		drawScaled(dst, img.SubImage(image.Rect(i, 0, i+w, ih)).(*ebiten.Image), op)
	}
}

// drawVictorySeal stamps the pre-rendered hand-carved crimson "승전" seal with an additive glow burst.
func (g *Game) drawVictorySeal(dst *ebiten.Image, leftX, cy, z, t, fadeOut float64) {
	p := phase(t, vicSealAt, vicSealDur)
	if p <= 0 || g.assets == nil || g.assets.VictorySeal == nil {
		return
	}
	img := g.assets.VictorySeal
	iw, ih := float64(img.Bounds().Dx()), float64(img.Bounds().Dy())

	// Slam from 1.75x down to 1.0x with subtle overshoot
	scale := 1.0 + (1.0-easeOutBack(p))*0.75
	a := min(1, p/.4) * fadeOut

	targetH := 124 * z * scale
	targetW := targetH * (iw / ih)
	centerX := leftX + (124*z*(iw/ih))/2
	centerY := cy + 4*z

	// Additive light burst behind the seal when it lands
	if burst := phase(t, vicSealAt+.08, vicBurstDur); burst > 0 && burst < 1 {
		ba := (1 - burst) * (1 - burst) * fadeOut
		rad := (110 + burst*220) * z
		g.drawGlowAdditive(dst, centerX, centerY, rad, rad, .58*ba, true)
	}

	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Translate(-iw/2, -ih/2)
	op.GeoM.Scale(targetW/iw, targetH/ih)
	op.GeoM.Translate(centerX, centerY)
	op.ColorScale.ScaleAlpha(float32(a))
	drawScaled(dst, img, op)
}

// drawVictoryParticles draws pre-rendered 32x32 cubic-falloff glow particles with additive blending.
func (g *Game) drawVictoryParticles(dst *ebiten.Image, ps []victoryParticle, t, fadeOut, z float64) {
	if g.assets == nil || g.assets.VictoryGlow == nil {
		return
	}
	for _, p := range ps {
		age := t - p.delay
		if age <= 0 {
			continue
		}
		in := min(1, age/.45)
		shimmer := .62 + .38*math.Sin(age*5.2+p.phase)
		bright := p.brightness * in * shimmer * fadeOut
		if bright <= .005 {
			continue
		}
		sway := math.Sin(age*p.swayFreq+p.phase) * p.swayAmp
		sx := (p.x + p.vx*age + sway) * float64(uiW)
		sy := (p.y + p.vy*age) * float64(uiH)
		d := p.size * z
		if sx < -d || sx > float64(uiW)+d || sy < -d || sy > float64(uiH)+d {
			continue
		}
		g.drawGlowAdditive(dst, sx, sy, d, d, bright, p.warm)
	}
}

// drawGlowAdditive stamps the 32x32 cubic-falloff white glow sprite using additive blending (BlendLighter).
func (g *Game) drawGlowAdditive(dst *ebiten.Image, cx, cy, w, h, brightness float64, warm bool) {
	if brightness <= 0 || g.assets == nil || g.assets.VictoryGlow == nil {
		return
	}
	img := g.assets.VictoryGlow
	iw, ih := float64(img.Bounds().Dx()), float64(img.Bounds().Dy())
	op := &ebiten.DrawImageOptions{
		Filter: ebiten.FilterLinear,
		Blend:  ebiten.BlendLighter,
	}
	op.GeoM.Translate(-iw/2, -ih/2)
	op.GeoM.Scale(w/iw, h/ih)
	op.GeoM.Translate(cx, cy)
	if warm {
		op.ColorScale.Scale(float32(1.0*brightness), float32(.84*brightness), float32(.46*brightness), float32(brightness))
	} else {
		op.ColorScale.Scale(float32(1.0*brightness), float32(.96*brightness), float32(.86*brightness), float32(brightness))
	}
	drawScaled(dst, img, op)
}
