package gui

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// A trait's icon is its kind's picture (책략 a scroll, 전법 crossed weapons, 특기 a medallion),
// drawn in grey and tinted by its tone: what the trait does.

const traitIconSize = 22

var kindNames = map[string]string{"strategy": "책략", "tactic": "전법", "talent": "특기"}

var toneNames = map[string]string{"attack": "공격", "heal": "회복", "buff": "강화", "debuff": "약화",
	"guard": "방어", "move": "이동", "craft": "책략술"}

var toneColors = map[string]color.NRGBA{
	"attack": {R: 224, G: 80, B: 64, A: 255},
	"heal":   {R: 255, G: 255, B: 255, A: 255},
	"buff":   {R: 108, G: 200, B: 96, A: 255},
	"debuff": {R: 74, G: 58, B: 90, A: 255},
	"guard":  {R: 90, G: 156, B: 232, A: 255},
	"move":   {R: 240, G: 224, B: 96, A: 255},
	"craft":  {R: 192, G: 112, B: 224, A: 255},
}

// toneInk is a trait name's colour in its tone's hue, lifted to read on the dark windows.
var toneInk = map[string]color.NRGBA{
	"attack": {R: 240, G: 116, B: 96, A: 255},
	"heal":   {R: 255, G: 255, B: 255, A: 255},
	"buff":   {R: 132, G: 214, B: 116, A: 255},
	"debuff": {R: 200, G: 184, B: 216, A: 255},
	"guard":  {R: 124, G: 178, B: 240, A: 255},
	"move":   {R: 240, G: 224, B: 96, A: 255},
	"craft":  {R: 212, G: 144, B: 236, A: 255},
}

// debuffHalo rims the near-black debuff icon so it reads on the dark windows.
var debuffHalo = color.NRGBA{R: 200, G: 184, B: 216, A: 255}

// Harmonized traditional SRPG tier palette matching the game's dark walnut lacquer,
// celadon-silver (pillDep/depRim), and imperial cinnabar-gold (title seal/gold) look & feel.
var (
	tier1Bg    = color.NRGBA{R: 46, G: 32, B: 25, A: 255}
	tier1Rim   = color.NRGBA{R: 158, G: 132, B: 92, A: 255}
	tier1Pip   = color.NRGBA{R: 214, G: 194, B: 158, A: 255}

	tier2Bg    = color.NRGBA{R: 32, G: 48, B: 62, A: 255}
	tier2Rim   = color.NRGBA{R: 134, G: 184, B: 218, A: 255}
	tier2Inner = color.NRGBA{R: 188, G: 222, B: 242, A: 72}
	tier2Ink   = color.NRGBA{R: 224, G: 240, B: 250, A: 255}
	tier2Pip   = color.NRGBA{R: 146, G: 198, B: 232, A: 255}

	tier3Bg    = color.NRGBA{R: 68, G: 29, B: 23, A: 255}
	tier3Outer = color.NRGBA{R: 182, G: 62, B: 44, A: 255}
	tier3Rim   = color.NRGBA{R: 232, G: 190, B: 92, A: 255}
	tier3Inner = color.NRGBA{R: 255, G: 232, B: 152, A: 84}
	tier3Ink   = color.NRGBA{R: 255, G: 238, B: 170, A: 255}
	tier3Pip   = color.NRGBA{R: 242, G: 204, B: 98, A: 255}
)

// drawTierChipFrame draws a crisp square-edged lacquer/celadon-silver/cinnabar-gold chip frame
// harmonized with the game's existing UI skin.
func drawTierChipFrame(dst *ebiten.Image, r image.Rectangle, stage int, hover bool) {
	x, y, w, h := float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy())
	lift := func(c color.NRGBA) color.NRGBA {
		if !hover {
			return c
		}
		return color.NRGBA{R: uint8(min(255, int(c.R)+16)), G: uint8(min(255, int(c.G)+14)), B: uint8(min(255, int(c.B)+12)), A: c.A}
	}
	switch {
	case stage >= 3:
		rect(dst, x, y, w, h, lift(tier3Bg))
		// Restrained imperial cinnabar outer frame + antique gold inner frame + subtle top gleam
		strokeRect(dst, x-1, y-1, w+2, h+2, 1.5, tier3Outer)
		strokeRect(dst, x+.5, y+.5, w-1, h-1, 1.5, tier3Rim)
		rect(dst, x+2, y+2, w-4, 1, tier3Inner)
	case stage == 2:
		rect(dst, x, y, w, h, lift(tier2Bg))
		// Restrained celadon-silver bevel frame matching the game's depRim palette
		strokeRect(dst, x+.5, y+.5, w-1, h-1, 1.5, tier2Rim)
		rect(dst, x+2, y+2, w-4, 1, tier2Inner)
	default:
		rect(dst, x, y, w, h, lift(tier1Bg))
		strokeRect(dst, x+.5, y+.5, w-1, h-1, 1, tier1Rim)
	}
}

const pipBarW = 6

// stagePipsWidth returns the horizontal pixel span of the vertical stage pip stack.
func stagePipsWidth(maxStage int) float64 {
	if maxStage <= 1 {
		return 0
	}
	return pipBarW
}

// drawVerticalPips draws total stacked rectangular pips centred vertically at cy, filling 1..filled from bottom to top.
// 2-pip stacks use 6×6 squares (14px tall); 3-pip stacks use 6×4 bars (16px tall) to match label height.
func drawVerticalPips(dst *ebiten.Image, x, cy float64, filled, total int, onC, offRim color.NRGBA) {
	if total <= 0 {
		return
	}
	var pipH float32 = 6
	if total >= 3 {
		pipH = 4
	}
	const gap float32 = 2
	totalH := float32(total)*pipH + float32(total-1)*gap
	bottomY := float32(cy) + totalH/2
	px := float32(x)
	offBg := color.NRGBA{R: 20, G: 14, B: 12, A: 160}
	for i := 1; i <= total; i++ {
		py := bottomY - float32(i)*pipH - float32(i-1)*gap
		if i <= filled {
			rect(dst, px, py, pipBarW, pipH, onC)
		} else {
			rect(dst, px, py, pipBarW, pipH, offBg)
			strokeRect(dst, px+.5, py+.5, pipBarW-1, pipH-1, 1, offRim)
		}
	}
}

// drawStagePips draws maxStage vertically stacked pips centred at cy, rising from bottom to top:
// owned stages are filled in the stage's harmonized ink colour; unowned stages are hollow 1px frames.
func drawStagePips(dst *ebiten.Image, x, cy float64, stage, maxStage int) {
	if maxStage <= 1 {
		return
	}
	onC := tier1Pip
	if stage == 2 {
		onC = tier2Pip
	} else if stage >= 3 {
		onC = tier3Pip
	}
	offRim := color.NRGBA{R: 168, G: 152, B: 132, A: 140}
	drawVerticalPips(dst, x, cy, stage, maxStage, onC, offRim)
}

// drawEquipPips draws total vertically stacked pips for an upgradeable equipment item, rising from bottom to top:
// completed upgrades (1..done) are filled, remaining un-upgraded slots are hollow 1px frames.
func drawEquipPips(dst *ebiten.Image, x, cy float64, done, total int) {
	if total <= 0 {
		return
	}
	onC := tier3Pip
	offRim := color.NRGBA{R: 184, G: 166, B: 140, A: 180}
	drawVerticalPips(dst, x, cy, done, total, onC, offRim)
}

// equipPipsWidth returns the horizontal pixel span of the vertical equipment upgrade pip stack.
func equipPipsWidth(total int) float64 {
	if total <= 0 {
		return 0
	}
	return pipBarW
}

// tierTextColor returns the crisp readable ink colour for a held trait at stage.
func tierTextColor(stage int) color.NRGBA {
	switch {
	case stage >= 3:
		return tier3Ink
	case stage == 2:
		return tier2Ink
	default:
		return ink
	}
}

// traitLabel draws a trait name cleanly using the harmonized tier text ink (no blurry outline).
func (g *Game) traitLabel(dst *ebiten.Image, name, tone string, stage int, x, y, size float64) {
	c := tierTextColor(stage)
	if stage <= 1 {
		if tc, ok := toneInk[tone]; ok {
			c = tc
		}
	}
	g.label(dst, name, x, y, size, c)
}

// drawUpArrow draws a crisp filled upward triangle centred at (cx, cy), replacing unicode arrow glyphs.
func drawUpArrow(dst *ebiten.Image, cx, cy, w, h float32, c color.NRGBA) {
	var p vector.Path
	p.MoveTo(cx, cy-h/2)
	p.LineTo(cx+w/2, cy+h/2)
	p.LineTo(cx-w/2, cy+h/2)
	p.Close()
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(c)
	fillPath(dst, &p, op)
}

// drawRightArrow draws a crisp filled right-pointing arrow inside [x, x+w] centred at cy.
func drawRightArrow(dst *ebiten.Image, x, cy, w, h float32, c color.NRGBA) {
	shaftH := h * .34
	headW := w * .45
	var p vector.Path
	p.MoveTo(x, cy-shaftH/2)
	p.LineTo(x+w-headW, cy-shaftH/2)
	p.LineTo(x+w-headW, cy-h/2)
	p.LineTo(x+w, cy)
	p.LineTo(x+w-headW, cy+h/2)
	p.LineTo(x+w-headW, cy+shaftH/2)
	p.LineTo(x, cy+shaftH/2)
	p.Close()
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(c)
	fillPath(dst, &p, op)
}

// uiPill draws a compact native-styled GUI pill badge at (x, y) and returns its width.
func (g *Game) uiPill(dst *ebiten.Image, x, y float64, label string, size float64, bg, rim, fg color.Color) float64 {
	padX := 8.0
	h := size*1.45 + 6
	w := g.width(label, size) + padX*2
	rect(dst, float32(x), float32(y), float32(w), float32(h), bg)
	strokeRect(dst, float32(x)+.5, float32(y)+.5, float32(w)-1, float32(h)-1, 1, rim)
	g.label(dst, label, x+padX, y+(h-size*1.45)/2, size, fg)
	return w
}

// traitLook is a trait's kind and tone.
func (g *Game) traitLook(id string) (kind, tone string) {
	t := g.S.Data.Traits[id]
	return t.Kind, t.Tone
}

// skillLook is the kind and tone of a skill by what it does: a physical attack is a 전법, the
// rest are 책략.
func (g *Game) skillLook(id string) (kind, tone string) {
	switch g.S.Data.Skills[id].Kind {
	case "physical":
		return "tactic", "attack"
	case "magic":
		return "strategy", "attack"
	case "status":
		return "strategy", "debuff"
	case "heal":
		return "strategy", "heal"
	}
	return "strategy", "buff"
}

// traitIcon draws a trait icon s UI px square from its top-left corner.
func (g *Game) traitIcon(dst *ebiten.Image, kind, tone string, x, y, s float64) {
	name := "trait_" + kind
	if _, ok := g.assets.UI[name]; !ok {
		return
	}
	k := s / traitIconSize
	if tone == "debuff" {
		for _, d := range [][2]float64{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
			g.drawUI(dst, name, 0, x+d[0], y+d[1], k, debuffHalo)
		}
	}
	g.drawUI(dst, name, 0, x, y, k, toneColors[tone])
}

// traitIconOf draws trait id's icon.
func (g *Game) traitIconOf(dst *ebiten.Image, id string, x, y, s float64) {
	kind, tone := g.traitLook(id)
	g.traitIcon(dst, kind, tone, x, y, s)
}

// traitKindName is "특기 · 방어" and the like.
func (g *Game) traitKindName(id string) string {
	kind, tone := g.traitLook(id)
	return kindNames[kind] + " · " + toneNames[tone]
}

// drawDimmedTraitIcon draws trait id's icon in grey, for a trait not learned.
func (g *Game) drawDimmedTraitIcon(dst *ebiten.Image, id string, x, y, s float64) {
	kind, _ := g.traitLook(id)
	if name := "trait_" + kind; len(g.assets.UI[name].Frames) > 0 {
		g.drawUI(dst, name, 0, x, y, s/traitIconSize, dimInk)
	}
}
