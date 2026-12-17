package gui

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"srpg/internal/core"
)

// Portrait battle architecture (docs/survey/others/ui.md):
//   - Top: slim single-row corner strip (leftBottom).
//   - Middle: immutable battlefield viewport (ZERO layout shift).
//   - Bottom: fixed-height dock (portraitDockH) split into:
//       * Left (~48%): unified info card (unit summary / tile brief / combat forecast).
//       * Right (~52%): compact square command pad (~96x88 UI px tiles).
//     Sub-modes (병법/도구, 기록, 일람) open INSIDE the same fixed-height dock with
//     fixed top-anchor tabs and a scrollable body, never covering the map.

const portraitDockH = 264

// battleLayers holds portrait battle layout state.
type battleLayers struct {
	top, bottom int       // the map's view: under the top strip, over the fixed dock
	target      int       // equals bottom (zero layout shift)
	miniShow    bool      // whether the minimap overlay is visible
	miniBig     bool      // whether the minimap overlay is enlarged
	dockMode    string    // "" (split info+cmd), "log", "units"
	infoUnit    string    // non-empty while fullscreen battle unit info overlay is open
	infoTab     int       // 0: 열전(능력), 1: 특성, 2: 장비, 3: 병법
	tileCell    hoverCell // last tapped empty tile for bottom-left Tile Brief
	subScroll   int       // row scroll offset inside fixed-dock skill/item grid
	btnStyle    int       // 0: A 칠기·금선, 1: B 한지·인주, 2: C 모던 먹물
	seen        string
}

// hudTabsHeight is the sheet's tab row: a row of touch buttons in portrait.
func hudTabsHeight() int {
	if portrait {
		return touchH
	}
	return hudTabsH
}

// portraitDockTop is the fixed top edge of the portrait battle dock, clear of the gesture edge.
func portraitDockTop() int { return safe.Max.Y - 12 - portraitDockH }

// commandBarH and commandBarTop remain exported-to-package helpers aligned to the fixed dock.
const commandBarH = portraitDockH

func commandBarTop() int { return portraitDockTop() }

// battleLayered reports whether the screen is a battle with the fixed portrait dock over its map.
func (g *Game) battleLayered() bool {
	if !portrait || g.S == nil || g.S.Screen != "playing" || g.field == nil || g.scene != nil || g.exploring() || g.reelPlaying() {
		return false
	}
	p := g.S.View().Phase
	return (p == "battle" || p == "result") && g.layers.bottom > g.layers.top+100
}

// battleBias is how far the camera stands below the point it frames on a layered battle screen.
func (g *Game) battleBias() float64 {
	if !g.battleLayered() {
		return 0
	}
	return g.mapBias()
}

// sheetRoom is the tallest a portrait sheet gets (kept for compatibility with portrait helpers).
func (g *Game) sheetRoom() int {
	return min(int(float64(uiH)*.45), safe.Max.Y-12-g.leftBottom-160)
}

// sheetBodyHeight returns the content height of a HUD tab.
func (g *Game) sheetBodyHeight(tab string, o core.Observation, room int) int {
	if !portrait {
		return g.hudBodyHeight(tab, o, room)
	}
	if tab == "minimap" {
		return 0
	}
	return g.hudBodyHeight(tab, o, room)
}

// sheetWindow extends the dock frame off the screen's sides and bottom.
func sheetWindow(r image.Rectangle) image.Rectangle {
	return image.Rect(-8, r.Min.Y, uiW+8, uiH+8)
}

// commandBarUp reports whether an active officer's orders are being chosen in portrait.
func (g *Game) commandBarUp() bool {
	return portrait && (g.ord.stage == "menu" || g.ord.stage == "sub") && g.ord.actor != "" && !g.busy()
}

// texturedFill lays a grayscale material tile over r tinted to c (RGB multiply), falling back to a flat rect.
func (g *Game) texturedFill(dst *ebiten.Image, r image.Rectangle, tex *ebiten.Image, mean float64, c color.NRGBA, k float32) {
	x, y, w, h := float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy())
	rect(dst, x, y, w, h, c)
	if tex == nil || g.assets == nil || mean <= 0 || r.Dx() <= 0 || r.Dy() <= 0 {
		return
	}
	b := tex.Bounds()
	// Draw inside the tile's own bounds (no AddressRepeat atlas bleed!) with RGB multiply tint.
	m := float32(max(.01, mean)) * 255
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(float64(r.Dx())/float64(b.Dx()), float64(r.Dy())/float64(b.Dy()))
	op.GeoM.Translate(float64(r.Min.X), float64(r.Min.Y))
	op.ColorScale.Scale(float32(c.R)/m, float32(c.G)/m, float32(c.B)/m, k*float32(c.A)/255)
	drawScaled(dst, tex, op)
}

// drawSquareStatCard draws a compact vertical-stack card: Title over Value (and optional Sub) with ink-wash wood texture.
func (g *Game) drawSquareStatCard(dst *ebiten.Image, r image.Rectangle, title, value, sub string, valC color.Color) {
	var wood *ebiten.Image
	var mean float64
	if g.assets != nil {
		wood, mean = g.assets.BtnWood, g.assets.BtnWoodMean
	}
	baseC := color.NRGBA{R: 32, G: 35, B: 39, A: 245} // Agent 1 ink-card tone with wood relief A!
	g.texturedFill(dst, r, wood, mean, baseC, 1)
	if g.assets != nil && g.assets.BtnRim != nil {
		var cs ebiten.ColorScale
		cs.Scale(138.0/180, 124.0/180, 96.0/180, 0.85)
		nineSliceTinted(dst, g.assets.BtnRim, 8, 5, r, cs)
	} else {
		strokeRect(dst, float32(r.Min.X)+.5, float32(r.Min.Y)+.5, float32(r.Dx()-1), float32(r.Dy()-1), 1, goldDim)
	}
	cx := float64(r.Min.X + r.Dx()/2)
	valSz := 18.0
	if r.Dy() >= 120 {
		valSz = 26.0
	}
	if sub == "" {
		g.label(dst, title, cx-g.width(title, 12)/2, float64(r.Min.Y)+float64(r.Dy())*.17, 12, muted)
		g.label(dst, value, cx-g.width(value, valSz)/2, float64(r.Min.Y)+float64(r.Dy())*.46, valSz, valC)
		return
	}
	g.label(dst, title, cx-g.width(title, 12)/2, float64(r.Min.Y)+float64(r.Dy())*.13, 12, muted)
	g.label(dst, value, cx-g.width(value, valSz)/2, float64(r.Min.Y)+float64(r.Dy())*.38, valSz, valC)
	g.label(dst, sub, cx-g.width(sub, 12)/2, float64(r.Min.Y)+float64(r.Dy())*.74, 12, gold)
}

// drawSquareCmdBtn draws a compact square-ish command tile with restrained color hierarchy & uniform baseline.
func (g *Game) drawSquareCmdBtn(dst *ebiten.Image, r image.Rectangle, label, note string, accent bool, click func()) {
	role := ""
	switch label {
	case "공격", "실행":
		role = "atk"
	case "병법", "다음 아군":
		role = "gold"
	case "진영 종료":
		role = "end"
	case "취소":
		role = "cancel"
	}
	if note == "›" {
		note = ""
	}
	g.drawPortraitStyledTile(dst, r, label, note, role, click)
}

func (g *Game) drawPortraitStyledTile(dst *ebiten.Image, r image.Rectangle, label, note, role string, click func()) {
	g.addButton(r, label, click)
	disabled := click == nil
	x, y, w, h := float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy())

	var tex *ebiten.Image
	var mean float64
	// Agent 1 Ink-Wash Palette applied to real carved wood relief A + slim grooved wood rim!
	baseC := color.NRGBA{34, 37, 41, 255}     // deep ink-charcoal (도구/대기/정보/기록/일람)
	rimC := color.NRGBA{122, 114, 96, 255}    // muted antique gold-stone rim
	titleC := color.NRGBA{239, 236, 228, 255} // hanji off-white
	noteC := color.NRGBA{182, 177, 166, 255}
	if g.assets != nil {
		tex, mean = g.assets.BtnWood, g.assets.BtnWoodMean
	}
	switch role {
	case "atk":
		baseC = color.NRGBA{106, 44, 39, 255}   // Agent 1 muted cinnabar (#6A2C27)
		rimC = color.NRGBA{176, 98, 89, 255}    // #B06259
		titleC = color.NRGBA{246, 240, 232, 255}
	case "gold":
		baseC = color.NRGBA{37, 54, 72, 255}    // Agent 1 calm mineral indigo (#253648) for 병법/다음 아군
		rimC = color.NRGBA{106, 138, 170, 255}  // #6283A3
		titleC = color.NRGBA{239, 244, 249, 255}
		noteC = color.NRGBA{196, 214, 232, 255}
	case "end":
		baseC = color.NRGBA{46, 36, 32, 255}    // subtle warm umber for 진영 종료
		rimC = color.NRGBA{148, 114, 82, 255}
		titleC = color.NRGBA{235, 224, 208, 255}
	case "cancel":
		baseC = color.NRGBA{26, 29, 32, 255}    // recessed dark ink (#1A1D20)
		rimC = color.NRGBA{90, 86, 78, 255}
		titleC = color.NRGBA{194, 189, 179, 255}
	}

	if disabled {
		baseC.A, rimC.A, titleC.A, noteC.A = 115, 110, 115, 95
	}
	rect(dst, x+2, y+3, w, h, color.NRGBA{A: 90})
	g.texturedFill(dst, r, tex, mean, baseC, 1)

	if g.assets != nil && g.assets.BtnRim != nil {
		var cs ebiten.ColorScale
		cs.Scale(float32(rimC.R)/180, float32(rimC.G)/180, float32(rimC.B)/180, float32(rimC.A)/255)
		nineSliceTinted(dst, g.assets.BtnRim, 8, 6, r, cs)
	} else {
		strokeRect(dst, x+.5, y+.5, w-1, h-1, 1.5, rimC)
	}

	// Restrained drop shadow (offset 0,1, alpha 0.45) + optically centered Korean baseline
	shadowC := color.NRGBA{10, 7, 4, 115}
	if disabled {
		shadowC.A = 60
	}
	cx := float64(r.Min.X + r.Dx()/2)
	if note == "" {
		const sz = 18.0
		tx := cx - g.width(label, sz)/2
		ty := float64(r.Min.Y) + (float64(r.Dy())-sz*1.32)/2 - 1
		g.label(dst, label, tx, ty+1, sz, shadowC)
		g.label(dst, label, tx, ty, sz, titleC)
		return
	}
	// Tight 2-line group vertically centered as one unit (4px gap)
	const tsz, nsz, gap = 17.0, 12.0, 4.0
	blockH := tsz*1.25 + gap + nsz*1.25
	y0 := float64(r.Min.Y) + (float64(r.Dy())-blockH)/2 - 1
	tx := cx - g.width(label, tsz)/2
	nx := cx - g.width(note, nsz)/2
	g.label(dst, label, tx, y0+1, tsz, shadowC)
	g.label(dst, label, tx, y0, tsz, titleC)
	ny := y0 + tsz*1.25 + gap
	g.label(dst, note, nx, ny+1, nsz, shadowC)
	g.label(dst, note, nx, ny, nsz, noteC)
}

// drawPortraitBattleDock draws the fixed-height bottom dock for portrait battles.
func (g *Game) drawPortraitBattleDock(dst *ebiten.Image, o core.Observation) {
	top := portraitDockTop()
	dock := image.Rect(safe.Min.X, top, safe.Max.X, safe.Max.Y-12)
	full := image.Rect(0, top, uiW, uiH)
	g.layers.top, g.layers.bottom, g.layers.target = g.leftBottom, top, top
	g.hudRect = full
	g.hudInfo = dock
	g.window(dst, sheetWindow(full))
	g.block(full)

	// Automatically show log during AI turns, returning to split dock on player turn.
	g.hudFollowTurn(o)

	switch {
	case g.ord.stage == "sub" && g.ord.actor != "" && !g.busy():
		g.hudShown = ""
		g.drawPortraitSubDock(dst, o, dock)
	case g.layers.dockMode == "log" || (o.Turn != "ally" && g.ord.actor == ""):
		g.drawPortraitLogDock(dst, o, dock)
	case g.layers.dockMode == "units":
		g.drawPortraitUnitsDock(dst, o, dock)
	default:
		g.hudShown = ""
		g.drawPortraitSplitDock(dst, o, dock)
	}

	if g.layers.miniShow {
		g.drawMiniOverlay(dst, o)
	}
	if g.layers.infoUnit != "" {
		g.drawPortraitUnitOverlay(dst, o)
	}
}

// drawPortraitSplitDock draws the left unified info card and right compact command pad.
func (g *Game) drawPortraitSplitDock(dst *ebiten.Image, o core.Observation, dock image.Rectangle) {
	pad := 10
	gap := 10
	inner := dock.Inset(pad)
	leftW := int(float64(inner.Dx()-gap) * 0.48)
	leftR := image.Rect(inner.Min.X, inner.Min.Y, inner.Min.X+leftW, inner.Max.Y)
	rightR := image.Rect(leftR.Max.X+gap, inner.Min.Y, inner.Max.X, inner.Max.Y)

	g.drawPortraitInfoCard(dst, o, leftR)
	g.drawPortraitCommandPad(dst, o, rightR)
}

// drawPortraitInfoCard renders all 3 battle info types inside the fixed bottom-left slot:
//  1. Combat forecast (when targeting an enemy/ally)
//  2. Unit summary (active ally, acted ally, or enemy)
//  3. Tile brief (when an empty tile was tapped)
func (g *Game) drawPortraitInfoCard(dst *ebiten.Image, o core.Observation, r image.Rectangle) {
	g.card(dst, r)
	viewO := o
	if g.ord.sandbox != nil {
		viewO = g.view()
	}

	// 1. Combat Forecast while targeting
	if g.ord.stage == "target" && !g.busy() {
		if g.drawPortraitForecastInCard(dst, viewO, r) {
			return
		}
	}

	// 2. Unit Summary (actor, selected unit, or hovered unit)
	var u *core.UnitView
	if g.ord.actor != "" {
		u = g.unitView(viewO, g.ord.actor)
	} else if g.selected != "" {
		u = g.unitView(viewO, g.selected)
	}
	if u != nil && u.HP > 0 {
		g.drawPortraitUnitBrief(dst, viewO, u, r)
		return
	}

	// 3. Tile Brief (last tapped tile or hovered tile)
	cellPt := g.layers.tileCell
	if !cellPt.ok && g.hover.ok {
		cellPt = g.hover
	}
	if cellPt.ok && !g.fogHiddenCell(viewO, cellPt.x, cellPt.y) {
		g.drawPortraitTileBrief(dst, viewO, cellPt.x, cellPt.y, r)
		return
	}

	// Default idle summary: stage status + unacted allies count
	x, y := float64(r.Min.X+12), float64(r.Min.Y+12)
	g.label(dst, "전황 요약", x, y, 12, gold)
	unacted, allies, enemies := 0, 0, 0
	for _, uv := range o.UnitViews {
		if uv.HP <= 0 {
			continue
		}
		if uv.Faction == "ally" && !uv.AI {
			allies++
			if !uv.Done {
				unacted++
			}
		} else if uv.Faction == "enemy" {
			enemies++
		}
	}
	cells := [3][2]string{
		{"미행동", fmt.Sprintf("%d", unacted)},
		{"아군", fmt.Sprintf("%d", allies)},
		{"적군", fmt.Sprintf("%d", enemies)},
	}
	cw := (r.Dx() - 24 - 12) / 3
	cy := r.Min.Y + 46
	for i, c := range cells {
		cr := image.Rect(r.Min.X+12+i*(cw+6), cy, r.Min.X+12+i*(cw+6)+cw, cy+68)
		vc := ink
		if i == 0 && unacted > 0 {
			vc = gold
		}
		g.drawSquareStatCard(dst, cr, c[0], c[1], "", vc)
	}
	g.label(dst, "유닛이나 타일을 탭하면", x, float64(r.Max.Y-42), 12, muted)
	g.label(dst, "여기에 정보가 표시됩니다.", x, float64(r.Max.Y-24), 12, muted)
}

func (g *Game) drawPortraitForecastInCard(dst *ebiten.Image, o core.Observation, r image.Rectangle) bool {
	aim := g.ord.armed
	if !aim.ok {
		aim = g.hover
	}
	if !aim.ok {
		return false
	}
	var c *core.Command
	for _, opt := range g.options(g.ord.pick) {
		if t := g.unitView(o, opt.Target); t != nil && t.X == aim.x && t.Y == aim.y {
			cmd := opt
			c = &cmd
			break
		}
	}
	if c == nil {
		return false
	}
	e := g.engine()
	p, err := e.Preview(*c)
	if err != nil {
		return false
	}
	a, t := g.unitView(o, c.Actor), g.unitView(o, c.Target)
	if a == nil || t == nil {
		return false
	}
	x, y := float64(r.Min.X+12), float64(r.Min.Y+10)
	g.label(dst, "전투 예측", x, y, 12, gold)
	g.label(dst, fmt.Sprintf("%s → %s", a.Name, t.Name), x, y+22, 14, ink)

	dmg := p.Damage[t.ID]
	heal := p.Healing
	counter := e.CounterDamage(*c) * 2 / 3
	hit := int(math.Round(p.Hit))

	lbl1, val1, col1 := "예상 피해", fmt.Sprintf("-%d", dmg), color.Color(color.NRGBA{255, 165, 165, 255})
	if heal > 0 && dmg == 0 {
		lbl1, val1, col1 = "예상 회복", fmt.Sprintf("+%d", heal), good
	}
	val3 := "없음"
	if counter > 0 {
		val3 = fmt.Sprintf("-%d", counter)
	}
	cw := (r.Dx() - 24 - 12) / 3
	cy := r.Min.Y + 58
	g.drawSquareStatCard(dst, image.Rect(r.Min.X+12, cy, r.Min.X+12+cw, cy+74), lbl1, val1, "", col1)
	g.drawSquareStatCard(dst, image.Rect(r.Min.X+12+cw+6, cy, r.Min.X+12+2*cw+6, cy+74), "명중", fmt.Sprintf("%d%%", hit), "", ink)
	g.drawSquareStatCard(dst, image.Rect(r.Min.X+12+2*(cw+6), cy, r.Min.X+12+3*cw+12, cy+74), "반격", val3, "", ink)

	g.label(dst, "대상 재탭 또는 [실행] 확정", x, float64(r.Max.Y-26), 11, muted)
	return true
}

func (g *Game) drawPortraitUnitBrief(dst *ebiten.Image, o core.Observation, u *core.UnitView, r image.Rectangle) {
	// Agent 1 proportions: generous portrait + full-width stacked HP/MP bars + hairline 3-col terrain strip
	x, y := float64(r.Min.X+14), float64(r.Min.Y+12)
	g.portrait(dst, u.ID, u.Class, x, y, 52)
	g.label(dst, u.Name, x+64, y+2, 19, teamColor(u))
	cls := fmt.Sprintf("%s · Lv.%d", g.S.Data.Classes[u.Class].Name, u.Level)
	g.label(dst, cls, x+64, y+29, 13, muted)

	// Full-width HP & MP bars (label + numbers ABOVE bar, like Agent 1!)
	bw := float32(r.Dx() - 28)
	gy := float64(r.Min.Y + 76)
	g.label(dst, "병력", x, gy, 12, muted)
	hpTxt := fmt.Sprintf("%d / %d", u.HP, u.Stats.MaxHP)
	g.label(dst, hpTxt, float64(r.Max.X-14)-g.width(hpTxt, 13), gy-1, 13, ink)
	bar(dst, float32(x), float32(gy+19), bw, 7, float64(u.HP)/float64(max(1, u.Stats.MaxHP)), color.NRGBA{92, 146, 107, 255})

	gy += 35
	g.label(dst, "병법", x, gy, 12, muted)
	mpTxt := fmt.Sprintf("%d / %d", u.MP, u.Stats.MaxMP)
	g.label(dst, mpTxt, float64(r.Max.X-14)-g.width(mpTxt, 13), gy-1, 13, ink)
	mpFrac := 0.0
	if u.Stats.MaxMP > 0 {
		mpFrac = float64(u.MP) / float64(u.Stats.MaxMP)
	}
	bar(dst, float32(x), float32(gy+19), bw, 7, mpFrac, color.NRGBA{78, 127, 168, 255})

	// Hairline divider + spacious 3-col terrain strip (Agent 1 style)
	divY := float32(r.Max.Y - 72)
	rect(dst, float32(r.Min.X+14), divY, bw, 1, color.NRGBA{140, 122, 91, 90})

	cell := g.engine().Cell(u.X, u.Y)
	tName := g.S.Data.CellName(cell)
	factorStr, costStr := "—", "—"
	if t, ok := g.engine().Terrain(u.ID, u.X, u.Y); ok {
		factorStr = fmt.Sprintf("%.0f%%", t.Factor*100)
		if t.Cost > 0 {
			costStr = fmt.Sprintf("%d", t.Cost)
		} else {
			costStr = "불가"
		}
	}
	colW := float64(r.Dx()-28) / 3
	cols := [3]struct {
		k, v string
		c    color.Color
	}{
		{"지형", tName, ink},
		{"보정", factorStr, gold},
		{"이동", costStr, ink},
	}
	for i, c := range cols {
		cx := float64(r.Min.X+14) + colW*(float64(i)+.5)
		if i > 0 {
			sx := float32(float64(r.Min.X+14) + colW*float64(i))
			rect(dst, sx, divY+12, 1, 44, color.NRGBA{140, 122, 91, 80})
		}
		g.label(dst, c.k, cx-g.width(c.k, 12)/2, float64(divY+12), 12, muted)
		g.label(dst, c.v, cx-g.width(c.v, 16)/2, float64(divY+34), 16, c.c)
	}
}

func (g *Game) drawPortraitTileBrief(dst *ebiten.Image, o core.Observation, cx, cy int, r image.Rectangle) {
	cell := g.engine().Cell(cx, cy)
	d := g.S.Data.Props(cell)
	x, y := float64(r.Min.X+12), float64(r.Min.Y+10)
	g.label(dst, "지형 BRIEF", x, y, 11, good)
	tName := g.S.Data.CellName(cell)
	g.label(dst, fmt.Sprintf("%s  (%d, %d)", tName, cx+1, cy+1), x, y+22, 16, ink)

	factorStr, costStr := "—", "—"
	if iu := g.infoUnit(o); iu != nil {
		if t, ok := g.engine().Terrain(iu.ID, cx, cy); ok {
			factorStr = fmt.Sprintf("%.0f%%", t.Factor*100)
			if t.Cost > 0 {
				costStr = fmt.Sprintf("%d", t.Cost)
			} else {
				costStr = "불가"
			}
		}
	}
	restStr := "없음"
	if d.RestHP != 0 {
		restStr = fmt.Sprintf("%+d%%", d.RestHP)
	} else if d.RestMP > 1 {
		restStr = fmt.Sprintf("MP×%d", d.RestMP)
	}
	cw := (r.Dx() - 24 - 12) / 3
	sy := r.Min.Y + 58
	g.drawSquareStatCard(dst, image.Rect(r.Min.X+12, sy, r.Min.X+12+cw, sy+74), "보정", factorStr, "", ink)
	g.drawSquareStatCard(dst, image.Rect(r.Min.X+12+cw+6, sy, r.Min.X+12+2*cw+6, sy+74), "이동", costStr, "", ink)
	g.drawSquareStatCard(dst, image.Rect(r.Min.X+12+2*(cw+6), sy, r.Min.X+12+3*cw+12, sy+74), "회복", restStr, "", good)

	g.label(dst, "빈 타일 · 바깥 탭으로 취소", x, float64(r.Max.Y-26), 11, muted)
}

// drawPortraitCommandPad draws compact square-ish command tiles in the bottom-right slot.
func (g *Game) drawPortraitCommandPad(dst *ebiten.Image, o core.Observation, r image.Rectangle) {
	gap := 8
	// Helper for 2x2 grid
	grid2x2 := func(i int) image.Rectangle {
		col, row := i%2, i/2
		bw := (r.Dx() - gap) / 2
		bh := min(104, (r.Dy()-gap)/2)
		y0 := r.Min.Y + (r.Dy()-(bh*2+gap))/2
		return image.Rect(r.Min.X+col*(bw+gap), y0+row*(bh+gap), r.Min.X+col*(bw+gap)+bw, y0+row*(bh+gap)+bh)
	}
	// Helper for 3x2 grid
	grid3x2 := func(i int) image.Rectangle {
		col, row := i%3, i/3
		bw := (r.Dx() - 2*gap) / 3
		bh := min(100, (r.Dy()-gap)/2)
		y0 := r.Min.Y + (r.Dy()-(bh*2+gap))/2
		return image.Rect(r.Min.X+col*(bw+gap), y0+row*(bh+gap), r.Min.X+col*(bw+gap)+bw, y0+row*(bh+gap)+bh)
	}

	// Case 1: Target selection
	if g.ord.stage == "target" && g.ord.actor != "" && !g.busy() {
		var confirmFn func()
		note := "대상 선택"
		if g.ord.armed.ok {
			for _, opt := range g.options(g.ord.pick) {
				if t := g.targetView(g.view(), opt); t != nil && t.X == g.ord.armed.x && t.Y == g.ord.armed.y {
					cmd := opt
					confirmFn = func() { g.confirm(cmd) }
					note = "확정"
					break
				}
			}
		}
		g.drawSquareCmdBtn(dst, grid2x2(0), "실행", note, confirmFn != nil, confirmFn)
		g.drawSquareCmdBtn(dst, grid2x2(1), "취소", "이전으로", false, func() { g.cancel() })
		return
	}

	// Case 2: Active Ally Selected (move or menu stage)
	if g.ord.actor != "" && !g.busy() {
		items := g.menuItems()
		find := func(lbl string) (string, func()) {
			for _, it := range items {
				if it.label == lbl {
					return it.note, it.click
				}
			}
			return "", nil
		}
		_, atkFn := find("공격")
		_, sklFn := find("병법")
		_, itmFn := find("도구")
		_, waitFn := find("대기")
		actorID := g.ord.actor
		// All 6 command buttons strictly 1-line centered for uniform horizontal baseline!
		g.drawSquareCmdBtn(dst, grid3x2(0), "공격", "", atkFn != nil, atkFn)
		g.drawSquareCmdBtn(dst, grid3x2(1), "병법", "", sklFn != nil, sklFn)
		g.drawSquareCmdBtn(dst, grid3x2(2), "도구", "", false, itmFn)
		g.drawSquareCmdBtn(dst, grid3x2(3), "대기", "", false, waitFn)
		g.drawSquareCmdBtn(dst, grid3x2(4), "정보", "", false, func() { g.layers.infoUnit, g.layers.infoTab = actorID, 0 })
		g.drawSquareCmdBtn(dst, grid3x2(5), "취소", "", false, func() { g.cancel() })
		return
	}

	// Case 3: Enemy or Acted Ally Selected -> ONLY '상세 정보' + '취소'
	if g.selected != "" {
		selID := g.selected
		g.drawSquareCmdBtn(dst, grid2x2(0), "상세 정보", "전체 화면", true, func() { g.layers.infoUnit, g.layers.infoTab = selID, 0 })
		g.drawSquareCmdBtn(dst, grid2x2(1), "취소", "선택 해제", false, func() { g.selected = "" })
		return
	}

	// Case 4: Idle -> 2x2: 다음 아군 / 기록 / 일람 / 진영 종료
	var nextAlly *core.UnitView
	for i := range o.UnitViews {
		u := &o.UnitViews[i]
		if u.HP > 0 && u.Faction == "ally" && !u.AI && !u.Done {
			nextAlly = u
			break
		}
	}
	var nextFn func()
	nextNote := "완료"
	if nextAlly != nil && o.Turn == "ally" && !g.busy() {
		u := *nextAlly
		nextNote = u.Name
		nextFn = func() {
			g.layers.tileCell = hoverCell{}
			g.mapClick(u.X, u.Y)
			g.focus(u.X, u.Y)
		}
	}
	var endFn func()
	if !g.busy() && o.Phase == "battle" && o.Turn == "ally" {
		endFn = g.endPhase
	}
	g.drawSquareCmdBtn(dst, grid2x2(0), "다음 아군", nextNote, nextFn != nil, nextFn)
	g.drawSquareCmdBtn(dst, grid2x2(1), "기록", "전투 로그", false, func() { g.layers.dockMode = "log" })
	g.drawSquareCmdBtn(dst, grid2x2(2), "일람", "부대 목록", false, func() { g.layers.dockMode = "units" })
	g.drawSquareCmdBtn(dst, grid2x2(3), "진영 종료", "턴 넘김", endFn != nil, endFn)
}

// drawPortraitSubDock draws the fixed-anchor 병법/도구 drawer inside the EXACT SAME 264px dock.
// Category tabs are pinned to the top edge of the dock and NEVER shift vertically regardless of count.
func (g *Game) drawPortraitSubDock(dst *ebiten.Image, o core.Observation, dock image.Rectangle) {
	hdrH := 44
	hdr := image.Rect(dock.Min.X+8, dock.Min.Y+6, dock.Max.X-8, dock.Min.Y+6+hdrH)
	backW := 86
	g.mBtn(dst, image.Rect(hdr.Max.X-backW, hdr.Min.Y, hdr.Max.X, hdr.Max.Y), "← 명령", false, func() {
		g.ord.stage, g.ord.sub, g.layers.subScroll = "menu", "", 0
	})

	if g.ord.sub == "skill" {
		present := map[string]bool{}
		var curMP, maxMP int
		if u := g.unitView(g.view(), g.ord.actor); u != nil {
			curMP, maxMP = u.MP, u.Stats.MaxMP
			for _, id := range u.Skills {
				present[skillCategory(g.S.Data.Skills[id])] = true
			}
		}
		if !present[g.ord.skillTab] {
			g.ord.skillTab = ""
		}
		var cats []string
		for _, name := range []string{"무예", "공격", "계략", "회복", "강화", "진법"} {
			if present[name] {
				if g.ord.skillTab == "" {
					g.ord.skillTab = name
				}
				cats = append(cats, name)
			}
		}
		mpLabel := fmt.Sprintf("병법치 %d/%d", curMP, maxMP)
		mpW := int(g.width(mpLabel, 13)) + 14
		g.label(dst, mpLabel, float64(hdr.Max.X-backW-mpW), float64(hdr.Min.Y+13), 13, mpC)
		tabAreaW := hdr.Dx() - backW - mpW - 8
		if len(cats) > 0 {
			tw := min(88, (tabAreaW-max(0, len(cats)-1)*4)/len(cats))
			for i, name := range cats {
				cat := name
				tx := hdr.Min.X + i*(tw+4)
				g.mBtn(dst, image.Rect(tx, hdr.Min.Y, tx+tw, hdr.Max.Y), cat, cat == g.ord.skillTab, func() {
					g.ord.skillTab, g.layers.subScroll = cat, 0
				})
			}
		}
	} else {
		g.label(dst, "도구 선택", float64(hdr.Min.X+6), float64(hdr.Min.Y+12), 16, gold)
	}

	rect(dst, float32(dock.Min.X+8), float32(hdr.Max.Y+4), float32(dock.Dx()-16), 1, goldDim)

	// Fixed-height 2-column scrollable grid of skills/items
	items := g.subItems()
	body := image.Rect(dock.Min.X+8, hdr.Max.Y+10, dock.Max.X-8, dock.Max.Y-8)
	if len(items) == 0 {
		g.label(dst, "사용할 수 있는 항목이 없습니다.", float64(body.Min.X+8), float64(body.Min.Y+16), 14, muted)
		return
	}
	const cols = 2
	gap := 8
	cardH := 62
	visibleRows := max(1, (body.Dy()+gap)/(cardH+gap))
	totalRows := (len(items) + cols - 1) / cols
	maxScroll := max(0, totalRows-visibleRows)
	g.layers.subScroll = max(0, min(g.layers.subScroll, maxScroll))

	scrollW := 0
	if maxScroll > 0 {
		scrollW = 42
		upR := image.Rect(body.Max.X-scrollW+4, body.Min.Y, body.Max.X, body.Min.Y+body.Dy()/2-3)
		dnR := image.Rect(body.Max.X-scrollW+4, body.Min.Y+body.Dy()/2+3, body.Max.X, body.Max.Y)
		var upFn, dnFn func()
		if g.layers.subScroll > 0 {
			upFn = func() { g.layers.subScroll-- }
		}
		if g.layers.subScroll < maxScroll {
			dnFn = func() { g.layers.subScroll++ }
		}
		g.mBtn(dst, upR, "▲", false, upFn)
		g.mBtn(dst, dnR, "▼", false, dnFn)
	}

	cardW := (body.Dx() - scrollW - gap) / cols
	startIdx := g.layers.subScroll * cols
	for r := 0; r < visibleRows; r++ {
		for c := 0; c < cols; c++ {
			idx := startIdx + r*cols + c
			if idx >= len(items) {
				break
			}
			it := items[idx]
			cr := image.Rect(body.Min.X+c*(cardW+gap), body.Min.Y+r*(cardH+gap), body.Min.X+c*(cardW+gap)+cardW, body.Min.Y+r*(cardH+gap)+cardH)
			g.mBtn(dst, cr, "", false, it.click)
			lc := ink
			if it.click == nil {
				lc = muted
			}
			g.label(dst, it.label, float64(cr.Min.X+10), float64(cr.Min.Y+8), 14, lc)
			if it.note != "" {
				nTxt := it.note
				if g.ord.sub == "skill" && !strings.HasPrefix(nTxt, "MP") {
					nTxt = "MP " + nTxt
				}
				g.label(dst, nTxt, float64(cr.Max.X-10)-g.width(nTxt, 13), float64(cr.Min.Y+9), 13, gold)
			}
			if it.help != "" {
				help := it.help
				if i := strings.IndexByte(help, '\n'); i >= 0 {
					help = help[:i]
				}
				g.label(dst, clipLines(wrapWidth(help, g.face(11), float64(cr.Dx()-20)), 1), float64(cr.Min.X+10), float64(cr.Min.Y+34), 11, muted)
			}
		}
	}
}

// drawPortraitLogDock draws the scrollable battle log inside the fixed 264px dock.
func (g *Game) drawPortraitLogDock(dst *ebiten.Image, o core.Observation, dock image.Rectangle) {
	hdrH := 40
	hdr := image.Rect(dock.Min.X+8, dock.Min.Y+6, dock.Max.X-8, dock.Min.Y+6+hdrH)
	g.label(dst, "전투 기록", float64(hdr.Min.X+6), float64(hdr.Min.Y+10), 15, gold)
	if o.Turn == "ally" {
		g.mBtn(dst, image.Rect(hdr.Max.X-84, hdr.Min.Y, hdr.Max.X, hdr.Max.Y), "✕ 닫기", false, func() {
			g.layers.dockMode = ""
		})
	}
	rect(dst, float32(dock.Min.X+8), float32(hdr.Max.Y+4), float32(dock.Dx()-16), 1, goldDim)
	g.hudBody = image.Rect(dock.Min.X+4, hdr.Max.Y+6, dock.Max.X-4, dock.Max.Y-4)
	g.hudShown = "log"
	g.drawBattleLog(dst)
}

// drawPortraitUnitsDock draws the scrollable battle unit roster inside the fixed 264px dock.
func (g *Game) drawPortraitUnitsDock(dst *ebiten.Image, o core.Observation, dock image.Rectangle) {
	hdrH := 40
	hdr := image.Rect(dock.Min.X+8, dock.Min.Y+6, dock.Max.X-8, dock.Min.Y+6+hdrH)
	g.label(dst, "전장 부대 일람", float64(hdr.Min.X+6), float64(hdr.Min.Y+10), 15, gold)
	g.mBtn(dst, image.Rect(hdr.Max.X-84, hdr.Min.Y, hdr.Max.X, hdr.Max.Y), "✕ 닫기", false, func() {
		g.layers.dockMode = ""
	})
	rect(dst, float32(dock.Min.X+8), float32(hdr.Max.Y+4), float32(dock.Dx()-16), 1, goldDim)
	g.hudBody = image.Rect(dock.Min.X+4, hdr.Max.Y+6, dock.Max.X-4, dock.Max.Y-4)
	g.hudShown = "units"
	g.hudUnits(dst, o, g.hudBody)
}

// drawPortraitUnitOverlay draws the fullscreen unit info sheet for any ally or enemy unit.
func (g *Game) drawPortraitUnitOverlay(dst *ebiten.Image, o core.Observation) {
	u := g.unitView(o, g.layers.infoUnit)
	if u == nil {
		g.layers.infoUnit = ""
		return
	}
	rect(dst, 0, 0, float32(uiW), float32(uiH), color.NRGBA{A: 205})
	r := image.Rect(safe.Min.X+12, safe.Min.Y+14, safe.Max.X-12, safe.Max.Y-14)
	g.window(dst, r)
	g.block(image.Rect(0, 0, uiW, uiH))

	// Header
	g.portrait(dst, u.ID, u.Class, float64(r.Min.X+16), float64(r.Min.Y+16), 56)
	g.label(dst, u.Name, float64(r.Min.X+84), float64(r.Min.Y+16), 20, teamColor(u))
	cls := fmt.Sprintf("%s · Lv%d", g.S.Data.Classes[u.Class].Name, u.Level)
	g.label(dst, cls, float64(r.Min.X+84), float64(r.Min.Y+44), 13, muted)
	g.mBtn(dst, image.Rect(r.Max.X-96, r.Min.Y+16, r.Max.X-16, r.Min.Y+16+touchH), "✕ 닫기", false, func() {
		g.layers.infoUnit = ""
	})

	// Fixed 4 tabs: 능력 / 특성 / 장비 / 병법
	tabs := []string{"능력", "특성", "장비", "병법"}
	tabY := r.Min.Y + 84
	tw := (r.Dx() - 32 - 3*6) / 4
	for i, name := range tabs {
		idx := i
		tx := r.Min.X + 16 + i*(tw+6)
		g.mBtn(dst, image.Rect(tx, tabY, tx+tw, tabY+touchH), name, g.layers.infoTab == idx, func() {
			g.layers.infoTab = idx
		})
	}
	rect(dst, float32(r.Min.X+16), float32(tabY+touchH+8), float32(r.Dx()-32), 1, goldDim)

	body := image.Rect(r.Min.X+16, tabY+touchH+18, r.Max.X-16, r.Max.Y-16)
	switch g.layers.infoTab {
	case 0:
		// 3x2 Square-Stack Cards for the 6 real hexAxes stats!
		cw := (body.Dx() - 16) / 3
		ch := 92
		attrs := u.Attributes
		for i, a := range hexAxes {
			col, row := i%3, i/3
			cr := image.Rect(body.Min.X+col*(cw+8), body.Min.Y+row*(ch+8), body.Min.X+col*(cw+8)+cw, body.Min.Y+row*(ch+8)+ch)
			sub := fmt.Sprintf("%s %d", a.attr, attrs[a.attrIdx])
			g.drawSquareStatCard(dst, cr, a.stat, fmt.Sprint(a.get(u.Stats)), sub, ink)
		}
		// Move / Range / MP 3-col square stack
		cl := g.S.Data.Classes[u.Class]
		reach := fmt.Sprint(cl.Range)
		if cl.MinRange > 1 {
			reach = fmt.Sprintf("%d~%d", cl.MinRange, cl.Range)
		}
		sy := body.Min.Y + 2*(ch+8) + 8
		g.drawSquareStatCard(dst, image.Rect(body.Min.X, sy, body.Min.X+cw, sy+74), "이동", fmt.Sprint(cl.Move), "", ink)
		g.drawSquareStatCard(dst, image.Rect(body.Min.X+cw+8, sy, body.Min.X+2*cw+8, sy+74), "사거리", reach, "", ink)
		g.drawSquareStatCard(dst, image.Rect(body.Min.X+2*(cw+8), sy, body.Min.X+3*cw+16, sy+74), "병법치", fmt.Sprintf("%d/%d", u.MP, u.Stats.MaxMP), "", mpC)

		// Biography if available
		if chDef, ok := g.S.Data.Characters[u.Def]; ok && chDef.Biography != "" {
			by := sy + 88
			bioR := image.Rect(body.Min.X, by, body.Max.X, body.Max.Y)
			if bioR.Dy() > 60 {
				g.card(dst, bioR)
				g.label(dst, "열전", float64(bioR.Min.X+14), float64(bioR.Min.Y+12), 13, gold)
				txt := wrapWidth(chDef.Biography, g.face(14), float64(bioR.Dx()-28))
				g.labelSpaced(dst, clipLines(txt, max(2, (bioR.Dy()-44)/22)), float64(bioR.Min.X+14), float64(bioR.Min.Y+36), 14, 1.5, ink)
			}
		}
	case 1:
		y := body.Min.Y
		for _, tid := range u.Traits {
			tr := g.S.Data.Traits[tid]
			cr := image.Rect(body.Min.X, y, body.Max.X, y+72)
			if cr.Max.Y > body.Max.Y {
				break
			}
			g.card(dst, cr)
			g.label(dst, tr.Name, float64(cr.Min.X+14), float64(cr.Min.Y+10), 15, gold)
			g.label(dst, clipLines(wrapWidth(tr.Desc, g.face(13), float64(cr.Dx()-28)), 2), float64(cr.Min.X+14), float64(cr.Min.Y+34), 13, ink)
			y += 80
		}
		if len(u.Traits) == 0 {
			g.label(dst, "보유한 특성이 없습니다.", float64(body.Min.X+8), float64(body.Min.Y+16), 14, muted)
		}
	case 2:
		var equip map[string]string
		if of := g.officer(o, u.Character); of != nil {
			equip = of.Equipment
		}
		slots := []struct{ k, v string }{
			{"무기", g.itemName(equip["weapon"])},
			{"방어구", g.itemName(equip["armor"])},
			{"장신구", g.itemName(equip["accessory"])},
		}
		cw := (body.Dx() - 8) / 2
		for i, s := range slots {
			col, row := i%2, i/2
			cr := image.Rect(body.Min.X+col*(cw+8), body.Min.Y+row*92, body.Min.X+col*(cw+8)+cw, body.Min.Y+row*92+84)
			val := s.v
			if val == "" {
				val = "없음"
			}
			g.drawSquareStatCard(dst, cr, s.k, val, "", ink)
		}
	case 3:
		cw := (body.Dx() - 8) / 2
		for i, sid := range u.Skills {
			sk := g.S.Data.Skills[sid]
			col, row := i%2, i/2
			cr := image.Rect(body.Min.X+col*(cw+8), body.Min.Y+row*92, body.Min.X+col*(cw+8)+cw, body.Min.Y+row*92+84)
			if cr.Max.Y > body.Max.Y {
				break
			}
			g.drawSquareStatCard(dst, cr, skillCategory(sk), sk.Name, fmt.Sprintf("병법 %d", sk.Cost), ink)
		}
		if len(u.Skills) == 0 {
			g.label(dst, "보유한 병법이 없습니다.", float64(body.Min.X+8), float64(body.Min.Y+16), 14, muted)
		}
	}
}

// commandBarRects kept for compatibility with portrait_battle_test.go and portrait helpers.
func commandBarRects(items int) []image.Rectangle {
	total := safe.Dx() - 24 - 2*cornerPad
	units := float64(items) + .75
	unit := float64(total-items*cornerGap) / units
	y0 := commandBarTop() + cornerPad
	x := float64(safe.Min.X + 12 + cornerPad)
	out := make([]image.Rectangle, 0, items+1)
	for i := 0; i <= items; i++ {
		w := unit
		if i == 0 {
			w = unit * .75
		}
		out = append(out, image.Rect(int(x+.5), y0, int(x+w+.5), y0+touchH))
		x += w + cornerGap
	}
	return out
}

// forecastCard is kept for portrait_battle_test compatibility.
func (g *Game) forecastCard(ids []string, w, h int) image.Rectangle {
	x := safe.Min.X + 12
	r := image.Rect(x, g.layers.bottom-6-h, x+w, g.layers.bottom-6)
	for _, id := range ids {
		if v := g.vis[id]; v != nil && r.Overlaps(g.unitBox(v)) {
			top := g.layers.top + 24
			return image.Rect(x, top, x+w, top+h)
		}
	}
	return r
}

// miniOverlay is where the minimap shows on the map in portrait: its upper right; a tap enlarges it.
func (g *Game) miniOverlay() image.Rectangle {
	w, h := g.miniSize()
	right, top := safe.Max.X-edgeGap, g.leftBottom+10
	return image.Rect(right-int(w)-20, top, right, top+int(h)+20)
}

func (g *Game) drawMiniOverlay(dst *ebiten.Image, o core.Observation) {
	r := g.miniOverlay()
	g.window(dst, r)
	g.drawMinimap(dst, o, float64(r.Min.X+10), float64(r.Min.Y+10))
}

// keepActorInView moves the camera once when the ordered officer (or the selected one) would stand behind a layer.
func (g *Game) keepActorInView() {
	if !g.battleLayered() || g.busy() || g.pan != nil || g.cameraLocked() || g.dragging {
		return
	}
	id := g.ord.actor
	if id == "" {
		id = g.selected
	}
	v := g.vis[id]
	if v == nil {
		g.layers.seen = ""
		return
	}
	key := fmt.Sprint(id, g.ord.stage, g.layers.top, g.layers.target)
	if key == g.layers.seen {
		return
	}
	g.layers.seen = key
	view := g.mapView()
	if b := g.unitBox(v); !b.In(view) {
		g.panTo(g.field.Center(v.u, v.v))
	}
}

// battleHeadRight writes the side to move and the turn on the left panel's head, ending at right.
func (g *Game) battleHeadRight(dst *ebiten.Image, o core.Observation, right, y float64) {
	side := g.armyName(o.Turn, o.Army) + " 차례"
	turn := fmt.Sprintf("%d턴", o.Round)
	if st := g.S.Data.Stages[o.Stage]; st.TurnLimit > 0 {
		turn = fmt.Sprintf("%d/%d턴", o.Round, st.TurnLimit)
	}
	x := right - g.width(turn, 13)
	g.label(dst, turn, x, y+2, 13, muted)
	x -= 8 + g.width(side, 15)
	g.label(dst, side, x, y, 15, g.armyColor(o.Turn, o.Army))
}
