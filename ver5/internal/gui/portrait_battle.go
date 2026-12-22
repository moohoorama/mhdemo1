package gui

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"srpg/internal/content"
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

const (
	// Width-percentage layout ratios (100% = safe portrait width / inner dock width)
	// so every phone resolution keeps consistent proportions without hardcoded pixel bloat.
	portraitDockHRatio  = 0.58 // dock height = 58% of safe width (~380 UI px on 1080x2400 @ 130%)
	portraitInfoWRatio  = 0.70 // left unified info card = 70% of inner width (right 1-col command stack = 28%, gap = 2%)
	portraitDockGapRate = 0.02 // gap between left info card and right command column
	portraitBtnHRatio   = 0.13 // max command button height = 13% of inner width (~80 UI px, ~132 physical px < 140px)
	portraitEdgeInset   = 18   // keep touch targets clear of phone cases / curved screen edges (~30 physical px)
)

// battleLayers holds portrait battle layout state.
type battleLayers struct {
	top, bottom int       // the map's view: under the top strip, over the fixed dock
	target      int       // equals bottom (zero layout shift)
	miniShow    bool      // whether the minimap overlay is visible
	miniBig     bool      // whether the minimap overlay is enlarged
	dockMode    string    // "" (split info+cmd), "log", "units"
	infoUnit    string    // non-empty while fullscreen battle unit info overlay is open
	tileCell    hoverCell // last tapped empty tile for bottom-left Tile Brief
	subList     tableList // native drag-scroll state for fixed-dock skill/item grid
	btnStyle    int       // 0: default ink-wash carved wood
	seen        string
}

// hudTabsHeight is the sheet's tab row: a row of touch buttons in portrait.
func hudTabsHeight() int {
	if portrait {
		return touchH
	}
	return hudTabsH
}

// portraitDockHeight returns the fixed dock height as a percentage of portrait width,
// capped at 42% of safe screen height for unusual aspect ratios.
func portraitDockHeight() int {
	h := int(math.Round(float64(safe.Dx()) * portraitDockHRatio))
	capH := max(220, int(math.Round(float64(safe.Dy())*0.42)))
	return max(220, min(h, capH))
}

// portraitDockTop is the fixed top edge of the portrait battle dock, clear of the gesture edge.
func portraitDockTop() int { return safe.Max.Y - 12 - portraitDockHeight() }

// commandBarH and commandBarTop remain package helpers aligned to the fixed dock.
func commandBarH() int   { return portraitDockHeight() }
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
	g.texturedFill(dst, r, wood, mean, uiTheme.StatCardBg, 1)
	if g.assets != nil && g.assets.BtnRim != nil {
		var cs ebiten.ColorScale
		rc := uiTheme.StatCardRim
		cs.Scale(float32(rc.R)/180, float32(rc.G)/180, float32(rc.B)/180, float32(rc.A)/255)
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

// drawSquareCmdBtn draws a semantic-colored command button in the right column.
func (g *Game) drawSquareCmdBtn(dst *ebiten.Image, r image.Rectangle, label, note string, accent bool, click func()) {
	role := ""
	switch label {
	case "공격", "실행":
		role = "atk"
	case "병법", "다음 아군":
		role = "gold"
	case "도구":
		role = "item"
	case "대기":
		role = "wait"
	case "정보", "상세 정보":
		role = "info"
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
	if click != nil {
		g.addButton(r, label, click)
	}
	disabled := click == nil
	x, y, w, h := float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy())

	var tex *ebiten.Image
	var mean float64
	baseC := uiTheme.TileBg
	rimC := uiTheme.TileRim
	titleC := uiTheme.TileTitle
	noteC := uiTheme.TileNote
	darkText := false
	if g.assets != nil {
		tex, mean = g.assets.BtnWood, g.assets.BtnWoodMean
	}
	switch role {
	case "atk":
		baseC, rimC, titleC = uiTheme.AtkBg, uiTheme.AtkRim, uiTheme.AtkTitle
	case "gold":
		baseC, rimC, titleC, noteC = uiTheme.GoldBg, uiTheme.GoldRim, uiTheme.GoldTitle, uiTheme.GoldNote
	case "item":
		baseC, rimC, titleC = uiTheme.ItemBg, uiTheme.ItemRim, uiTheme.ItemTitle
	case "wait":
		baseC, rimC, titleC = uiTheme.WaitBg, uiTheme.WaitRim, uiTheme.WaitTitle
	case "info":
		baseC, rimC, titleC, noteC = uiTheme.InfoBg, uiTheme.InfoRim, uiTheme.InfoTitle, uiTheme.InfoNote
	case "end":
		baseC, rimC, titleC = uiTheme.EndBg, uiTheme.EndRim, uiTheme.EndTitle
	case "cancel":
		baseC, rimC, titleC = uiTheme.CancelBg, uiTheme.CancelRim, uiTheme.CancelTitle
	}
	darkText = (int(titleC.R)+int(titleC.G)+int(titleC.B))/3 < 128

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

	// Restrained drop shadow for light text; omit shadow for crisp black text on white/yellow buttons
	shadowC := color.NRGBA{10, 7, 4, 115}
	if disabled {
		shadowC.A = 60
	}
	cx := float64(r.Min.X + r.Dx()/2)
	if note == "" {
		sz := 17.0
		if r.Dy() < 60 {
			sz = 16.0
		}
		tx := cx - g.width(label, sz)/2
		ty := float64(r.Min.Y) + (float64(r.Dy())-sz*1.32)/2 - 1
		if !darkText {
			g.label(dst, label, tx, ty+1, sz, shadowC)
		}
		g.label(dst, label, tx, ty, sz, titleC)
		return
	}
	// Tight 2-line group vertically centered as one unit (3px gap)
	const tsz, nsz, gap = 16.0, 11.5, 3.0
	blockH := tsz*1.25 + gap + nsz*1.25
	y0 := float64(r.Min.Y) + (float64(r.Dy())-blockH)/2 - 1
	tx := cx - g.width(label, tsz)/2
	nx := cx - g.width(note, nsz)/2
	if !darkText {
		g.label(dst, label, tx, y0+1, tsz, shadowC)
	}
	g.label(dst, label, tx, y0, tsz, titleC)
	ny := y0 + tsz*1.25 + gap
	if !darkText {
		g.label(dst, note, nx, ny+1, nsz, shadowC)
	}
	g.label(dst, note, nx, ny, nsz, noteC)
}

const portraitIdleDockH = touchH + 22

// portraitDockCompact reports whether the portrait bottom dock should collapse to a minimal 1-row bar:
// true when idle on the player's turn (no unit selected, no tile brief, no sub-mode) or on an AI turn (unless log/units opened).
func (g *Game) portraitDockCompact(o core.Observation) bool {
	if g.ord.stage == "sub" && g.ord.actor != "" && !g.busy() {
		return false
	}
	if g.layers.dockMode == "log" || g.layers.dockMode == "units" {
		return false
	}
	if o.Turn != "ally" && g.ord.actor == "" {
		return true
	}
	if g.ord.stage == "target" && !g.busy() {
		return false
	}
	if g.ord.actor != "" || g.selected != "" {
		return false
	}
	if g.layers.tileCell.ok {
		return false
	}
	return true
}

// drawPortraitBattleDock draws the bottom dock for portrait battles: compact 1-row bar when idle or on AI turns
// to maximize battlefield space, expanding to the full split dock when a unit, tile brief, forecast, log, or list is active.
func (g *Game) drawPortraitBattleDock(dst *ebiten.Image, o core.Observation) {
	// Automatically follow turn state (returning to split/compact on turn transitions without forcing log open on AI turns).
	g.hudFollowTurn(o)

	if g.portraitDockCompact(o) {
		top := safe.Max.Y - 12 - portraitIdleDockH
		dock := image.Rect(safe.Min.X, top, safe.Max.X, safe.Max.Y-12)
		full := image.Rect(0, top, uiW, uiH)
		g.layers.top, g.layers.bottom, g.layers.target = g.leftBottom, top, top
		g.hudRect = full
		g.hudInfo = dock
		g.hudShown = ""
		g.window(dst, sheetWindow(full))
		g.block(full)
		g.drawPortraitCompactBar(dst, o, dock)
		if g.layers.miniShow {
			g.drawMiniOverlay(dst, o)
		}
		if g.layers.infoUnit != "" {
			g.drawPortraitUnitOverlay(dst, o)
		}
		return
	}

	top := portraitDockTop()
	dock := image.Rect(safe.Min.X, top, safe.Max.X, safe.Max.Y-12)
	full := image.Rect(0, top, uiW, uiH)
	g.layers.top, g.layers.bottom, g.layers.target = g.leftBottom, top, top
	g.hudRect = full
	g.hudInfo = dock
	g.window(dst, sheetWindow(full))
	g.block(full)

	switch {
	case g.ord.stage == "sub" && g.ord.actor != "" && !g.busy():
		g.hudShown = ""
		g.drawPortraitSubDock(dst, o, dock)
	case g.layers.dockMode == "log":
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

// drawPortraitCompactBar renders the slim single-row bottom action bar for portrait idle & AI turns.
func (g *Game) drawPortraitCompactBar(dst *ebiten.Image, o core.Observation, dock image.Rectangle) {
	inner := image.Rect(dock.Min.X+portraitEdgeInset, dock.Min.Y+10, dock.Max.X-portraitEdgeInset, dock.Max.Y-10)
	gap := 8
	if o.Turn != "ally" {
		// AI turn: army status on the left, optional 기록 / 일람 buttons on the right.
		btnW := 82
		unitsR := image.Rect(inner.Max.X-btnW, inner.Min.Y, inner.Max.X, inner.Max.Y)
		logR := image.Rect(unitsR.Min.X-gap-btnW, inner.Min.Y, unitsR.Min.X-gap, inner.Max.Y)
		side := g.armyName(o.Turn, o.Army) + " 차례"
		g.label(dst, ellipsis(g, side, 15, max(60, logR.Min.X-inner.Min.X-8)), float64(inner.Min.X+4), float64(inner.Min.Y)+(float64(inner.Dy())-15*1.45)/2, 15, g.armyColor(o.Turn, o.Army))
		g.drawPortraitStyledTile(dst, logR, "기록", "", "info", func() { g.layers.dockMode = "log" })
		g.drawPortraitStyledTile(dst, unitsR, "일람", "", "info", func() { g.layers.dockMode = "units" })
		return
	}

	// Player turn idle: 4 compact active buttons (다음 아군 / 기록 / 일람 / 진영 종료).
	var nextAlly *core.UnitView
	for i := range o.UnitViews {
		u := &o.UnitViews[i]
		if u.HP > 0 && u.Faction == "ally" && !u.AI && !u.Done {
			nextAlly = u
			break
		}
	}
	var nextFn func()
	nextLabel := "다음 아군"
	if nextAlly != nil && !g.busy() {
		u := *nextAlly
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
	w := inner.Dx()
	slot := func(i, n int) image.Rectangle {
		avail := w - (n-1)*gap
		x0 := inner.Min.X + (avail*i)/n + i*gap
		x1 := inner.Min.X + (avail*(i+1))/n + i*gap
		return image.Rect(x0, inner.Min.Y, x1, inner.Max.Y)
	}
	g.drawPortraitStyledTile(dst, slot(0, 4), nextLabel, "", "gold", nextFn)
	g.drawPortraitStyledTile(dst, slot(1, 4), "기록", "", "info", func() { g.layers.dockMode = "log" })
	g.drawPortraitStyledTile(dst, slot(2, 4), "일람", "", "info", func() { g.layers.dockMode = "units" })
	g.drawPortraitStyledTile(dst, slot(3, 4), "진영 종료", "", "end", endFn)
}

// drawPortraitSplitDock draws the fixed bottom dock:
//   - Unit selected / move / menu: 50% 4-tab unit detail | 21% always-on tile info (move target or current) | 26% 1-col commands
//   - Target forecast / idle / empty tile: 70% full forecast or summary+objectives+weather | 28% 1-col commands
func (g *Game) drawPortraitSplitDock(dst *ebiten.Image, o core.Observation, dock image.Rectangle) {
	inner := image.Rect(dock.Min.X+portraitEdgeInset, dock.Min.Y+10, dock.Max.X-portraitEdgeInset, dock.Max.Y-10)
	innerW := inner.Dx()
	viewO := o
	if g.ord.sandbox != nil {
		viewO = g.view()
	}

	// Unit selected (and not in target forecast mode) -> 3-column 50% / 21% / 26% split!
	var activeUnit *core.UnitView
	if g.ord.stage != "target" {
		if g.ord.actor != "" {
			activeUnit = g.unitView(viewO, g.ord.actor)
		} else if g.selected != "" {
			activeUnit = g.unitView(viewO, g.selected)
		}
		if activeUnit != nil && activeUnit.HP <= 0 {
			activeUnit = nil
		}
	}

	if activeUnit != nil {
		gap := 8
		unitW := int(math.Round(float64(innerW) * 0.50))
		tileW := int(math.Round(float64(innerW) * 0.21))
		unitR := image.Rect(inner.Min.X, inner.Min.Y, inner.Min.X+unitW, inner.Max.Y)
		tileR := image.Rect(unitR.Max.X+gap, inner.Min.Y, unitR.Max.X+gap+tileW, inner.Max.Y)
		rightR := image.Rect(tileR.Max.X+gap, inner.Min.Y, inner.Max.X, inner.Max.Y)

		g.card(dst, unitR)
		g.drawPortraitUnitBrief(dst, viewO, activeUnit, unitR)

		// Middle 21% card: move destination tile while moving (armed), else current tile under unit!
		tx, ty, tag := activeUnit.X, activeUnit.Y, "현재 지형"
		if g.ord.stage == "move" && g.ord.armed.ok && !g.fogHiddenCell(viewO, g.ord.armed.x, g.ord.armed.y) {
			tx, ty, tag = g.ord.armed.x, g.ord.armed.y, "이동 대상"
		}
		g.drawPortraitSideTileCard(dst, viewO, activeUnit, tx, ty, tag, tileR)
		g.drawPortraitCommandPad(dst, o, rightR, innerW)
		return
	}

	gap := max(8, int(math.Round(float64(innerW)*portraitDockGapRate)))
	leftW := int(math.Round(float64(innerW) * portraitInfoWRatio))
	leftR := image.Rect(inner.Min.X, inner.Min.Y, inner.Min.X+leftW, inner.Max.Y)
	rightR := image.Rect(leftR.Max.X+gap, inner.Min.Y, inner.Max.X, inner.Max.Y)

	g.drawPortraitInfoCard(dst, o, leftR)
	g.drawPortraitCommandPad(dst, o, rightR, innerW)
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

	// Default idle summary: stage status + battle objectives right inside the generous 70% left panel!
	x, y := float64(r.Min.X+14), float64(r.Min.Y+12)
	g.label(dst, "전황 요약", x, y, 13, gold)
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
	cw := (r.Dx() - 28 - 12) / 3
	cy := r.Min.Y + 38
	for i, c := range cells {
		cr := image.Rect(r.Min.X+14+i*(cw+6), cy, r.Min.X+14+i*(cw+6)+cw, cy+64)
		vc := ink
		if i == 0 && unacted > 0 {
			vc = gold
		}
		g.drawSquareStatCard(dst, cr, c[0], c[1], "", vc)
	}

	// Battle objectives below summary (fills the 70% idle panel with immediate tactical value)
	objY := float64(cy + 74)
	rect(dst, float32(r.Min.X+14), float32(objY), float32(r.Dx()-28), 1, color.NRGBA{140, 122, 91, 90})
	objY += 10
	g.label(dst, "전투 목표", x, objY, 13, gold)
	objY += 22
	brief := g.objective(o)
	maxW := float64(r.Dx() - 28 - 44)
	drawObj := func(tag string, tagC color.Color, text string) {
		if text == "" || objY+20 > float64(r.Max.Y-10) {
			return
		}
		g.label(dst, tag, x, objY, 12, tagC)
		wrapped := clipLines(wrapWidth(text, g.face(12), maxW), 2)
		g.label(dst, wrapped, x+42, objY, 12, ink)
		lines := strings.Count(wrapped, "\n") + 1
		objY += float64(lines)*18 + 6
	}
	drawObj("승리", good, brief.win)
	drawObj("패배", bad, brief.lose)
	for _, b := range brief.subs {
		mc := color.Color(muted)
		if b.lit {
			mc = good
		}
		drawObj(b.state, mc, b.text)
	}
	w, wd := o.Weather, o.WindDir
	if w == "" && o.Map != nil {
		w = o.Map.Weather
	}
	if wd == "" && o.Map != nil {
		wd = o.Map.WindDir
	}
	if wName := core.WeatherDisplayName(w, wd); wName != "" && objY+20 <= float64(r.Max.Y-10) {
		desc := core.WeatherDesc(w)
		wLine := wName
		if desc != "" {
			wLine += " — " + desc
		}
		drawObj("기상", gold, wLine)
	}
}

// drawPortraitForecastInCard renders the FULL landscape-grade combat/skill/item forecast directly inside
// the 70% left info card: both sides' HP/MP/XP gauges (normal & crit, LV UP), hit/crit/double odds,
// counter availability/damage/odds, lethal/effect/multi-target summary — zero map obstruction!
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
	counter := e.CounterDamage(*c) * 2 / 3
	dmg, crit := p.Damage[t.ID], p.CritDamage[t.ID]
	lines := []string{}
	switch {
	case dmg >= t.HP:
		lines = append(lines, "격파!")
	case crit >= t.HP:
		lines = append(lines, "치명타 시 격파!")
	}
	if p.Effect != "" && p.MaxDamage == 0 && p.Healing == 0 {
		if effect := statusLabels[p.Effect]; effect != "" {
			lines = append(lines, "효과: "+effect)
		}
	}
	if len(p.Targets) > 1 {
		lines = append(lines, "대상 "+strings.Join(names(g, p.Targets), " · "))
	}

	self := t.ID == a.ID
	hostile := t.Faction != a.Faction
	title := map[string]string{"attack": "공격 예측", "skill": g.skillName(c.Skill), "item": g.itemName(c.Item)}[c.Kind]
	x, y := r.Min.X+14, r.Min.Y+10
	bw := float32(r.Dx() - 28)

	g.label(dst, title, float64(x), float64(y), 14, gold)
	if len(lines) > 0 {
		summary := ellipsis(g, strings.Join(lines, " · "), 12, r.Dx()-110)
		g.label(dst, summary, float64(r.Max.X-14)-g.width(summary, 12), float64(y+2), 12, bad)
	}
	y += 22
	odds := fmt.Sprintf("명중 %.0f%%", p.Hit)
	if c.Kind == "item" {
		odds = "효과 확정"
	} else {
		odds += fmt.Sprintf("   치명 %.0f%%   2회 %.0f%%", p.Crit, p.Double)
	}

	if self {
		y = g.side(dst, a, x, y, sideChange{hp: [2]int{p.Healing, p.Healing}, mp: p.MPRecovery - p.Cost, xp: [2]int{p.XP, p.CritXP}})
		rect(dst, float32(x), float32(y+4), bw, 1, goldDim)
		g.label(dst, odds, float64(x), float64(y+10), 14, gold)
		return true
	}

	// Target side (normal & crit HP loss/heal, MP recovery) + Attack odds
	y = g.side(dst, t, x, y, sideChange{hp: [2]int{p.Healing - dmg, p.Healing - crit}, mp: p.MPRecovery})
	g.label(dst, odds, float64(x), float64(y+2), 13, gold)
	y += 22
	rect(dst, float32(x), float32(y+2), bw, 1, goldDim)
	y += 8

	// Counter header + Attacker side (counter HP loss, remaining MP, expected XP / LV UP) + Counter odds
	back := [2]int{-counter, -counter}
	if dmg >= t.HP {
		back[0] = 0
	}
	if crit >= t.HP {
		back[1] = 0
	}
	if hostile {
		cLabel := "반격 불가"
		if hit, critical, double, ok := e.CounterOdds(*c); ok {
			cLabel = fmt.Sprintf("반격(생존 시)  명중 %.0f%%  치명 %.0f%%  2회 %.0f%%", hit, critical, double)
		}
		g.label(dst, ellipsis(g, cLabel, 12, r.Dx()-28), float64(x), float64(y), 12, gold)
		y += 18
	}
	g.side(dst, a, x, y, sideChange{hp: back, mp: -p.Cost, xp: [2]int{p.XP, p.CritXP}})
	return true
}

func (g *Game) drawPortraitUnitBrief(dst *ebiten.Image, o core.Observation, u *core.UnitView, r image.Rectangle) {
	// Reuse the full native 4-tab detail() (능력 | 특성 | 장비 | 열전) directly inside the 70% left info card!
	oldSel, oldBody := g.selected, g.hudBody
	g.selected = u.ID
	g.hudBody = r
	g.detail(dst, o)
	g.selected, g.hudBody = oldSel, oldBody
}

// drawPortraitSideTileCard draws the always-on 21% middle tile info column beside the 50% unit card:
// shows move-target terrain while moving (armed) or the unit's current tile otherwise, including weather & element modifiers.
func (g *Game) drawPortraitSideTileCard(dst *ebiten.Image, o core.Observation, u *core.UnitView, cx, cy int, tag string, r image.Rectangle) {
	g.card(dst, r)
	cell := g.engine().Cell(cx, cy)
	x, y := float64(r.Min.X+10), float64(r.Min.Y+10)
	maxW := float64(r.Dx() - 20)
	tagC := color.Color(gold)
	if tag == "이동 대상" {
		tagC = good
	}
	g.label(dst, tag, x, y, 11, tagC)
	y += 18
	tName := g.S.Data.CellName(cell)
	g.label(dst, ellipsis(g, tName, 15, r.Dx()-20), x, y, 15, ink)
	y += 22
	g.label(dst, fmt.Sprintf("(%d, %d)", cx+1, cy+1), x, y, 11, muted)
	y += 20
	rect(dst, float32(r.Min.X+10), float32(y), float32(r.Dx()-20), 1, color.NRGBA{140, 122, 91, 80})
	y += 8

	var move *content.Terrain
	class := "병종"
	if u != nil {
		if t, ok := g.engine().Terrain(u.ID, cx, cy); ok {
			move, class = &t, g.S.Data.Classes[u.Class].Name
		}
	}
	w, wd := o.Weather, o.WindDir
	if w == "" && o.Map != nil {
		w = o.Map.Weather
	}
	if wd == "" && o.Map != nil {
		wd = o.Map.WindDir
	}
	lines := terrainInfoLinesWithWeather(g.S.Data, cell, move, class, w, wd)
	for _, line := range lines {
		if y+16 > float64(r.Max.Y-8) {
			break
		}
		wrapped := clipLines(wrapWidth(line, g.face(11), maxW), 2)
		lc := color.Color(ink)
		if strings.Contains(line, "보정") || strings.Contains(line, "+") {
			lc = gold
		} else if strings.Contains(line, "없음") || strings.Contains(line, "불가") {
			lc = muted
		}
		g.label(dst, wrapped, x, y, 11, lc)
		y += float64(strings.Count(wrapped, "\n")+1)*15 + 4
	}
}

func (g *Game) drawPortraitTileBrief(dst *ebiten.Image, o core.Observation, cx, cy int, r image.Rectangle) {
	cell := g.engine().Cell(cx, cy)
	d := g.S.Data.Props(cell)
	x, y := float64(r.Min.X+14), float64(r.Min.Y+10)
	g.label(dst, "지형 정보", x, y, 12, good)
	tName := g.S.Data.CellName(cell)
	g.label(dst, fmt.Sprintf("%s  (%d, %d)", tName, cx+1, cy+1), x, y+20, 16, ink)

	var move *content.Terrain
	class := "병종"
	factorStr, costStr := "—", "—"
	if iu := g.infoUnit(o); iu != nil {
		if t, ok := g.engine().Terrain(iu.ID, cx, cy); ok {
			move, class = &t, g.S.Data.Classes[iu.Class].Name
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
	cw := (r.Dx() - 28 - 12) / 3
	sy := r.Min.Y + 52
	g.drawSquareStatCard(dst, image.Rect(r.Min.X+14, sy, r.Min.X+14+cw, sy+66), "보정", factorStr, "", gold)
	g.drawSquareStatCard(dst, image.Rect(r.Min.X+14+cw+6, sy, r.Min.X+14+2*cw+6, sy+66), "이동", costStr, "", ink)
	g.drawSquareStatCard(dst, image.Rect(r.Min.X+14+2*(cw+6), sy, r.Min.X+14+3*cw+12, sy+66), "회복", restStr, "", good)

	// Full terrain & weather element modifiers below cards
	w, wd := o.Weather, o.WindDir
	if w == "" && o.Map != nil {
		w = o.Map.Weather
	}
	if wd == "" && o.Map != nil {
		wd = o.Map.WindDir
	}
	ly := float64(sy + 76)
	rect(dst, float32(r.Min.X+14), float32(ly), float32(r.Dx()-28), 1, color.NRGBA{140, 122, 91, 80})
	ly += 8
	for _, line := range terrainInfoLinesWithWeather(g.S.Data, cell, move, class, w, wd) {
		if ly+16 > float64(r.Max.Y-10) {
			break
		}
		g.label(dst, ellipsis(g, line, 12, r.Dx()-28), x, ly, 12, ink)
		ly += 18
	}
}

// drawPortraitCommandPad draws compact square-ish command tiles in the bottom-right slot.
func (g *Game) drawPortraitCommandPad(dst *ebiten.Image, o core.Observation, r image.Rectangle, innerW int) {
	// Vertical 1-column stack:
	//   - 4 buttons (25% each) and 6 buttons (16.7% each) span 100% of r.Dy() flush top-to-bottom with the left card.
	//   - 2 buttons keep the 25% (quarter) button height so they stay sleek (< 140 physical px).
	stackRect := func(i, n int) image.Rectangle {
		gap := 6
		if n <= 4 {
			gap = 9
		}
		slots := max(4, n)
		avail := r.Dy() - (slots-1)*gap
		y := r.Min.Y + (avail*i)/slots + i*gap
		yMax := r.Min.Y + (avail*(i+1))/slots + i*gap
		return image.Rect(r.Min.X, y, r.Max.X, yMax)
	}

	// Case 1: Target selection (실행 / 취소 stacked vertically)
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
		g.drawSquareCmdBtn(dst, stackRect(0, 2), "실행", note, confirmFn != nil, confirmFn)
		g.drawSquareCmdBtn(dst, stackRect(1, 2), "취소", "이전으로", false, func() { g.cancel() })
		return
	}

	// Case 2: Active Ally Selected -> 6 commands stacked vertically top-to-bottom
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
		g.drawSquareCmdBtn(dst, stackRect(0, 6), "공격", "", atkFn != nil, atkFn)
		g.drawSquareCmdBtn(dst, stackRect(1, 6), "병법", "", sklFn != nil, sklFn)
		g.drawSquareCmdBtn(dst, stackRect(2, 6), "도구", "", itmFn != nil, itmFn)
		g.drawSquareCmdBtn(dst, stackRect(3, 6), "대기", "", waitFn != nil, waitFn)
		g.drawSquareCmdBtn(dst, stackRect(4, 6), "정보", "", false, func() { g.layers.infoUnit = actorID })
		g.drawSquareCmdBtn(dst, stackRect(5, 6), "취소", "", false, func() { g.cancel() })
		return
	}

	// Case 3: Enemy or Acted Ally Selected -> 상세 정보 / 취소 stacked vertically
	if g.selected != "" {
		selID := g.selected
		g.drawSquareCmdBtn(dst, stackRect(0, 2), "상세 정보", "전체 화면", true, func() { g.layers.infoUnit = selID })
		g.drawSquareCmdBtn(dst, stackRect(1, 2), "취소", "선택 해제", false, func() { g.selected = "" })
		return
	}

	// Case 4: Idle -> 다음 아군 / 기록 / 일람 / 진영 종료 stacked vertically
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
	g.drawSquareCmdBtn(dst, stackRect(0, 4), "다음 아군", nextNote, nextFn != nil, nextFn)
	g.drawSquareCmdBtn(dst, stackRect(1, 4), "기록", "전투 로그", false, func() { g.layers.dockMode = "log" })
	g.drawSquareCmdBtn(dst, stackRect(2, 4), "일람", "부대 목록", false, func() { g.layers.dockMode = "units" })
	g.drawSquareCmdBtn(dst, stackRect(3, 4), "진영 종료", "턴 넘김", endFn != nil, endFn)
}

// drawPortraitSubDock draws the fixed-anchor 병법/도구 drawer inside the fixed dock with native touch-drag scrolling.
func (g *Game) drawPortraitSubDock(dst *ebiten.Image, o core.Observation, dock image.Rectangle) {
	hdrH := 42
	hdr := image.Rect(dock.Min.X+portraitEdgeInset, dock.Min.Y+8, dock.Max.X-portraitEdgeInset, dock.Min.Y+8+hdrH)
	backW := 84
	g.mBtn(dst, image.Rect(hdr.Max.X-backW, hdr.Min.Y, hdr.Max.X, hdr.Max.Y), "명령", false, func() {
		g.ord.stage, g.ord.sub, g.layers.subList.top = "menu", "", 0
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
		g.label(dst, mpLabel, float64(hdr.Max.X-backW-mpW), float64(hdr.Min.Y+12), 13, mpC)
		tabAreaW := hdr.Dx() - backW - mpW - 8
		if len(cats) > 0 {
			tw := min(88, (tabAreaW-max(0, len(cats)-1)*4)/len(cats))
			for i, name := range cats {
				cat := name
				tx := hdr.Min.X + i*(tw+4)
				g.mBtn(dst, image.Rect(tx, hdr.Min.Y, tx+tw, hdr.Max.Y), cat, cat == g.ord.skillTab, func() {
					g.ord.skillTab, g.layers.subList.top = cat, 0
				})
			}
		}
	} else {
		g.label(dst, "도구 선택", float64(hdr.Min.X+4), float64(hdr.Min.Y+11), 16, gold)
	}

	rect(dst, float32(hdr.Min.X), float32(hdr.Max.Y+4), float32(hdr.Dx()), 1, goldDim)

	// Native touch-drag scrollable 2-column grid with live scrollbar!
	items := g.subItems()
	body := image.Rect(dock.Min.X+portraitEdgeInset, hdr.Max.Y+10, dock.Max.X-portraitEdgeInset, dock.Max.Y-8)
	if len(items) == 0 {
		g.label(dst, "사용할 수 있는 항목이 없습니다.", float64(body.Min.X+8), float64(body.Min.Y+16), 14, muted)
		return
	}
	const cols = 2
	gap := 6
	cardH := 54
	rowStep := cardH + gap
	totalRows := (len(items) + cols - 1) / cols
	visRows := max(1, (body.Dy()+gap)/rowStep)
	l := &g.layers.subList
	l.top = max(0, min(l.top, totalRows-visRows))
	l.end = max(0, totalRows-visRows)
	right := body.Max.X
	if totalRows > visRows {
		right -= tableBarW + 6
	}
	area := g.beginScroll(body, l, rowStep)
	cardW := (right - body.Min.X - gap) / cols
	for r := 0; r < visRows && l.top+r < totalRows; r++ {
		for c := 0; c < cols; c++ {
			idx := (l.top+r)*cols + c
			if idx >= len(items) {
				break
			}
			it := items[idx]
			cr := image.Rect(body.Min.X+c*(cardW+gap), body.Min.Y+r*rowStep, body.Min.X+c*(cardW+gap)+cardW, body.Min.Y+r*rowStep+cardH)
			g.mBtn(dst, cr, "", false, it.click)
			lc := ink
			if it.click == nil {
				lc = muted
			}
			g.label(dst, it.label, float64(cr.Min.X+10), float64(cr.Min.Y+7), 14, lc)
			if it.note != "" {
				nTxt := it.note
				if g.ord.sub == "skill" && !strings.HasPrefix(nTxt, "MP") {
					nTxt = "MP " + nTxt
				}
				g.label(dst, nTxt, float64(cr.Max.X-10)-g.width(nTxt, 12), float64(cr.Min.Y+8), 12, gold)
			}
			if it.help != "" {
				help := it.help
				if i := strings.IndexByte(help, '\n'); i >= 0 {
					help = help[:i]
				}
				g.label(dst, clipLines(wrapWidth(help, g.face(11), float64(cr.Dx()-20)), 1), float64(cr.Min.X+10), float64(cr.Min.Y+30), 11, muted)
			}
		}
	}
	if totalRows > visRows {
		g.tableBar(dst, l, image.Rect(body.Max.X-tableBarW, body.Min.Y+2, body.Max.X, body.Max.Y-2), visRows, totalRows)
	}
	g.endScroll(area)
}

// drawPortraitLogDock draws the scrollable battle log inside the fixed dock.
func (g *Game) drawPortraitLogDock(dst *ebiten.Image, o core.Observation, dock image.Rectangle) {
	hdrH := 42
	hdr := image.Rect(dock.Min.X+portraitEdgeInset, dock.Min.Y+12, dock.Max.X-portraitEdgeInset, dock.Min.Y+12+hdrH)
	g.label(dst, "전투 기록", float64(hdr.Min.X+4), float64(hdr.Min.Y+11), 15, gold)
	g.mBtn(dst, image.Rect(hdr.Max.X-84, hdr.Min.Y, hdr.Max.X, hdr.Max.Y), "닫기", false, func() {
		g.layers.dockMode = ""
	})
	rect(dst, float32(hdr.Min.X), float32(hdr.Max.Y+6), float32(hdr.Dx()), 1, goldDim)
	g.hudBody = image.Rect(dock.Min.X+portraitEdgeInset, hdr.Max.Y+10, dock.Max.X-portraitEdgeInset, dock.Max.Y-6)
	g.hudShown = "log"
	g.drawBattleLog(dst)
}

// drawPortraitUnitsDock draws the scrollable battle unit roster inside the fixed dock.
func (g *Game) drawPortraitUnitsDock(dst *ebiten.Image, o core.Observation, dock image.Rectangle) {
	hdrH := 42
	hdr := image.Rect(dock.Min.X+portraitEdgeInset, dock.Min.Y+12, dock.Max.X-portraitEdgeInset, dock.Min.Y+12+hdrH)
	g.label(dst, "전장 부대 일람", float64(hdr.Min.X+4), float64(hdr.Min.Y+11), 15, gold)
	g.mBtn(dst, image.Rect(hdr.Max.X-84, hdr.Min.Y, hdr.Max.X, hdr.Max.Y), "닫기", false, func() {
		g.layers.dockMode = ""
	})
	rect(dst, float32(hdr.Min.X), float32(hdr.Max.Y+6), float32(hdr.Dx()), 1, goldDim)
	g.hudBody = image.Rect(dock.Min.X+portraitEdgeInset, hdr.Max.Y+10, dock.Max.X-portraitEdgeInset, dock.Max.Y-6)
	g.hudShown = "units"
	g.hudUnits(dst, o, g.hudBody)
}

// drawPortraitUnitOverlay opens the full-detail unit sheet reusing g.detail(dst, o) so ZERO info is lost
// (preserves buffs, deputy, XP bar, trait stages/costs/categories, equipment bonuses & attached traits, skills).
func (g *Game) drawPortraitUnitOverlay(dst *ebiten.Image, o core.Observation) {
	u := g.unitView(o, g.layers.infoUnit)
	if u == nil {
		g.layers.infoUnit = ""
		return
	}
	rect(dst, 0, 0, float32(uiW), float32(uiH), color.NRGBA{A: 210})
	r := image.Rect(safe.Min.X+portraitEdgeInset, safe.Min.Y+16, safe.Max.X-portraitEdgeInset, safe.Max.Y-16)
	g.window(dst, r)
	g.block(image.Rect(0, 0, uiW, uiH))

	// Reuse the full native detail() renderer inside the overlay body!
	oldSel, oldBody := g.selected, g.hudBody
	g.selected = g.layers.infoUnit
	g.hudBody = image.Rect(r.Min.X+6, r.Min.Y+8, r.Max.X-6, r.Max.Y-touchH-20)
	g.detail(dst, o)
	g.selected, g.hudBody = oldSel, oldBody

	// Compact close button inset cleanly from right & bottom edges
	g.mBtn(dst, image.Rect(r.Max.X-16-148, r.Max.Y-14-touchH, r.Max.X-16, r.Max.Y-14), "닫기", false, func() {
		g.layers.infoUnit = ""
	})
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
