package gui

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"sort"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"srpg/internal/content"
	"srpg/internal/core"
	"srpg/internal/session"
)

type hoverCell struct {
	x, y int
	ok   bool
}

type toast struct {
	text string
	col  color.Color
	t    float64
}

const toastTime = 3.5

func (g *Game) toast(s string, c color.Color) {
	if s == "" {
		return
	}
	if c == bad {
		g.sfx("ui-denied")
	}
	g.toasts = append(g.toasts, &toast{text: s, col: c})
	if len(g.toasts) > 4 {
		g.toasts = g.toasts[len(g.toasts)-4:]
	}
}

// updateHover finds the battlefield cell under the cursor (not under a HUD panel).
func (g *Game) updateHover() {
	g.hover = hoverCell{}
	if g.field == nil || g.popupPending() {
		return
	}
	if !g.onMap() {
		return
	}
	cx, cy := g.toCanvas(cursorWorld())
	mx, my := g.field.Cell(cx, cy)
	if g.field.Inside(mx, my) {
		g.hover = hoverCell{mx, my, true}
	}
}

// cursor outlines the hovered cell at ground level, even on a lifted castle wall.
func (g *Game) cursor(dst *ebiten.Image) {
	if !g.hover.ok {
		return
	}
	cx, cy := g.field.Center(float64(g.hover.x), float64(g.hover.y))
	pts := [][2]float64{{cx, cy - 8*K}, {cx + 16*K, cy}, {cx, cy + 8*K}, {cx - 16*K, cy}}
	pulse := uint8(180 + 60*math.Sin(g.clockMS/160))
	if g.deploying() {
		pulse = uint8(150 + 105*(deploymentPulse(g.uiSeconds)-.12)/.18)
	}
	for i := range pts {
		ax, ay := g.toScreen(pts[i][0], pts[i][1])
		bx, by := g.toScreen(pts[(i+1)%4][0], pts[(i+1)%4][1])
		strokeLine(dst, float32(ax), float32(ay), float32(bx), float32(by), 2, color.NRGBA{R: 255, G: 240, B: 190, A: pulse})
	}
}

// briefing is what the briefing window says about a battle: how it is won and lost, and the bonus goals.
type briefing struct {
	win, lose string
	subs      []briefSub
}

// briefSub is a bonus goal with how it stands: lit while it holds, its state named on a switch-like chip.
type briefSub struct {
	text, state string
	lit         bool
}

// subState names how a bonus goal stands. One that only keeps someone alive is judged at the victory, so
// during the battle it is being kept or has failed; any other holds once met.
func subState(sub content.Objective, done bool, battle bool) (string, bool) {
	keep := len(sub.If) > 0
	for _, s := range sub.If {
		c, err := content.ParseCond(s)
		keep = keep && err == nil && c.Op == "alive" && !c.Not
	}
	switch {
	case keep && battle && done:
		return "지키는 중", true
	case keep && battle:
		return "실패", false
	case done:
		return "달성", true
	}
	return "미달성", false
}

// subWatch is which of a battle's bonus goals have been met, so each sounds once.
type subWatch struct {
	stage string
	round int
	met   []bool
}

// watchSubs sounds a bonus goal met on the field once the replay that met it is over, with its text on a toast. One
// that only keeps someone alive is judged at the victory and stays silent; so do the goals already met when a
// battle is first seen (a loaded save, a retry).
func (g *Game) watchSubs(o core.Observation) {
	if o.Phase != "battle" || o.Map == nil || g.S.Engine == nil {
		g.subsMet = subWatch{}
		return
	}
	g.noteSubs(o, g.S.Engine.SubDone())
}

// noteSubs is watchSubs with which of the bonus goals hold now.
func (g *Game) noteSubs(o core.Observation, done []bool) {
	w := &g.subsMet
	fresh := w.stage != o.Map.ID || o.Round < w.round || len(w.met) != len(done)
	w.stage, w.round = o.Map.ID, o.Round
	if fresh {
		w.met = make([]bool, len(done))
	}
	for i, sub := range o.Map.Sub {
		if i >= len(done) || w.met[i] || !done[i] {
			continue
		}
		w.met[i] = true
		if state, _ := subState(sub, true, true); state == "달성" && !fresh {
			g.sfx("subgoal")
			g.toast("부목표 달성 · "+sub.Text, gold)
		}
	}
}

func (g *Game) objective(o core.Observation) briefing {
	st := g.S.Data.Stages[o.Stage]
	if o.Map != nil {
		st = *o.Map // the goals an event changed
	}
	wins := []string{}
	for _, goal := range st.Victory {
		wins = append(wins, goal.Text)
	}
	lose := g.lordDefeat(st)
	for _, goal := range st.Defeat {
		if goal.Text != "" {
			lose = append(lose, goal.Text)
		}
	}
	if st.TurnLimit > 0 {
		lose = append(lose, fmt.Sprintf("%d턴 초과", st.TurnLimit))
	}
	b := briefing{win: strings.Join(wins, " 또는 "), lose: strings.Join(lose, " / ")}
	done := g.S.Engine.SubDone()
	for i, sub := range st.Sub {
		state, lit := subState(sub, i < len(done) && done[i], o.Phase == "battle")
		b.subs = append(b.subs, briefSub{sub.Text, state, lit})
	}
	return b
}

func (g *Game) lordID() string {
	for _, id := range g.S.Data.Campaign.Roster {
		if g.S.Data.Characters[id].Lord {
			return id
		}
	}
	return ""
}

func (g *Game) lordName() string {
	if id := g.lordID(); id != "" {
		return g.name(id)
	}
	return "아군 지휘관"
}

func (g *Game) lordDefeat(st content.Stage) []string {
	if slices.Contains(st.Excluded, g.lordID()) {
		return nil
	}
	return []string{g.lordName() + " 퇴각"}
}

func (g *Game) pending(o core.Observation) (left, total int) {
	for _, u := range o.UnitViews {
		if u.Faction == "ally" && !u.AI && u.HP > 0 {
			total++
			if !u.Done {
				left++
			}
		}
	}
	return left, total
}

// infoW is the width of the HUD panel in the right column.
const infoW = 320

func (g *Game) endPhase() {
	if g.popupPending() {
		return
	}
	if left, _ := g.pending(g.S.View()); left > 0 {
		g.ask(fmt.Sprintf("아직 행동하지 않은 부대가 %d개 있습니다.\n진영을 종료하시겠습니까?", left), g.endTurn)
		return
	}
	g.endTurn()
}

func (g *Game) endTurn() {
	if g.popupPending() {
		return
	}
	g.clearOrder()
	g.request(session.Request{Op: "command", Command: core.Command{Kind: "end"}})
}

// infoUnit is the unit whose terrain the panel rates: the hovered one, else the acting or selected one.
func (g *Game) infoUnit(o core.Observation) *core.UnitView {
	if u := g.hoveredUnit(o); u != nil {
		return u
	}
	for _, id := range []string{g.ord.actor, g.selected} {
		if u := g.unitView(o, id); u != nil && u.HP > 0 {
			return u
		}
	}
	return nil
}

func (g *Game) hoveredUnit(o core.Observation) *core.UnitView {
	if !g.hover.ok {
		return nil
	}
	for i := range o.UnitViews {
		if u := &o.UnitViews[i]; u.HP > 0 && u.X == g.hover.x && u.Y == g.hover.y {
			if g.fogHiddenUnit(o, *u) {
				return nil
			}
			return u
		}
	}
	return nil
}

func teamColor(u *core.UnitView) color.NRGBA {
	if u.AI && u.Faction == "ally" {
		return good
	}
	if u.Faction == "enemy" {
		return bad
	}
	if u.Faction == "third" {
		return color.NRGBA{R: 245, G: 166, B: 54, A: 255}
	}
	return color.NRGBA{R: 120, G: 180, B: 240, A: 255}
}

// briefTraitRows is how many trait names the card stacks before it starts another column.
const briefTraitRows = 8

// brief is the small card right of the cursor while it rests on a cell: the unit on it, if
// any, then the terrain. While a target is being picked the forecast takes its place.
func (g *Game) brief(dst *ebiten.Image, o core.Observation) {
	if portrait {
		return
	}
	if shown := g.player.shownTurn(o); shown.Turn != "ally" || (g.player.ai && g.player.Busy()) {
		return
	}
	if !g.hover.ok || g.ord.stage == "target" || g.ord.stage == "menu" || g.ord.stage == "sub" {
		return
	}
	if g.fogHiddenCell(o, g.hover.x, g.hover.y) {
		return
	}
	u := g.hoveredUnit(o)
	var move *content.Terrain
	class := "병종"
	if iu := g.infoUnit(o); iu != nil {
		if t, ok := g.engine().Terrain(iu.ID, g.hover.x, g.hover.y); ok {
			move, class = &t, g.S.Data.Classes[iu.Class].Name
		}
	}
	cell := g.engine().Cell(g.hover.x, g.hover.y)
	weather, windDir := o.Weather, o.WindDir
	if weather == "" && o.Map != nil {
		weather = o.Map.Weather
	}
	if windDir == "" && o.Map != nil {
		windDir = o.Map.WindDir
	}
	lines := terrainInfoLinesWithWeather(g.S.Data, cell, move, class, weather, windDir)
	w, uh := 226, 0
	for _, l := range lines {
		w = max(w, int(math.Ceil(g.width(l, 12)))+26)
	}
	var traits []string // the unit's traits, listed under the terrain, briefTraitRows to a column
	if u != nil {
		uh = 74
		if u.Faction == "ally" {
			uh += 16
		}
		traits = u.Traits
	}
	var traitCols []float64
	rowStep := 14
	for i, id := range traits {
		if i%briefTraitRows == 0 {
			traitCols = append(traitCols, 0)
		}
		extra := 12.0
		if fam := g.S.Data.TraitFamily(id); len(fam) > 1 && g.S.Data.TraitStage(id) >= 2 {
			extra = 14.0 + stagePipsWidth(len(fam))
			rowStep = 16
		}
		traitCols[i/briefTraitRows] = max(traitCols[i/briefTraitRows], g.width(g.S.Data.Traits[id].Name, 11)+extra)
	}
	base := uh + 36 + len(lines)*16
	h := base + 4
	if len(traits) > 0 {
		h = base + 16 + min(len(traits), briefTraitRows)*rowStep
		sum := 0.0
		for _, cw := range traitCols {
			sum += cw
		}
		w = max(w, 28+int(sum))
	}
	x, y := cursorPos()
	x += 22
	if x+w > uiW-8 {
		x -= w + 44
	}
	most := uiH - h - 8
	if portrait && g.battleLayered() { // clear of the sheet or the bar
		most = g.layers.bottom - h - 6
	}
	y = max(8, min(most, y-h/2))
	g.window(dst, image.Rect(x, y, x+w, y+h))
	if u != nil {
		g.label(dst, u.Name, float64(x+14), float64(y+9), 15, teamColor(u))
		lv := fmt.Sprintf("Lv%d", u.Level)
		g.label(dst, lv, float64(x+22)+g.width(u.Name, 15), float64(y+12), 12, ink)
		if of := g.officer(o, u.Character); of != nil && of.Deputy != "" {
			dx := float64(x+32) + g.width(u.Name, 15) + g.width(lv, 12)
			g.label(dst, ellipsis(g, "부관 "+g.name(of.Deputy), 12, x+w-14-int(dx)), dx, float64(y+12), 12, muted)
		}
		row := func(i int, name string, now, maxV int, k float64, c color.Color) {
			ry := float64(y + 36 + i*16)
			g.label(dst, name, float64(x+14), ry-4, 11, muted)
			bar(dst, float32(x+60), float32(ry), 100, 7, k, c)
			g.label(dst, fmt.Sprintf("%d/%d", now, maxV), float64(x+166), ry-4, 11, ink)
		}
		k := float64(u.HP) / float64(max(1, u.Stats.MaxHP))
		row(0, "병력", u.HP, u.Stats.MaxHP, k, hpColor(k))
		row(1, "병법치", u.MP, u.Stats.MaxMP, float64(u.MP)/float64(max(1, u.Stats.MaxMP)), mpColor(u.MP, u.Stats.MaxMP, g.uiSeconds))
		if u.Faction == "ally" {
			row(2, "경험치", int(u.XPProgress), 100, u.XPProgress/100, xpC)
		}
		rect(dst, float32(x+12), float32(y+uh-2), float32(w-24), 1, goldDim)
	}
	g.label(dst, fmt.Sprintf("%s  (%d,%d)", g.S.Data.CellName(cell), g.hover.x, g.hover.y), float64(x+14), float64(y+uh+8), 14, gold)
	g.label(dst, strings.Join(lines, "\n"), float64(x+14), float64(y+uh+28), 12, ink)
	if len(traits) == 0 {
		return
	}
	rect(dst, float32(x+12), float32(y+base), float32(w-24), 1, goldDim)
	tx := float64(x + 14)
	for i, id := range traits {
		if i > 0 && i%briefTraitRows == 0 {
			tx += traitCols[i/briefTraitRows-1]
		}
		t := g.S.Data.Traits[id]
		ty := float64(y + base + 6 + i%briefTraitRows*rowStep)
		st := g.S.Data.TraitStage(id)
		fam := g.S.Data.TraitFamily(id)
		if st >= 2 && len(fam) > 1 {
			g.label(dst, t.Name, tx, ty, 11, toneInk[t.Tone])
			drawStagePips(dst, tx+g.width(t.Name, 11)+5, ty+7.5, st, len(fam))
		} else {
			g.label(dst, t.Name, tx, ty, 11, toneInk[t.Tone])
		}
	}
}

// detailH is the selected unit's panel height: the gauges, the tab row and the hexagon of its
// first tab. The other tabs page or scroll inside it.
const detailH = 400

// detailRect is where the HUD panel shows the selected unit.
func (g *Game) detailRect() image.Rectangle { return g.hudBody }

func (g *Game) detailUnit(o core.Observation) *core.UnitView {
	if g.selected == "" {
		return nil
	}
	if g.ord.sandbox != nil {
		o = g.view()
	}
	if u := g.unitView(o, g.selected); u != nil && u.HP > 0 {
		if g.fogHiddenUnit(o, *u) {
			return nil
		}
		return u
	}
	return nil
}

// detail describes the selected unit under the minimap: gauges, a hexagon of its unit
// stats against the battle's best, and its owned or learnable traits; a trait opens its
// explanation in the middle of the screen.
func (g *Game) detail(dst *ebiten.Image, o core.Observation) {
	u := g.detailUnit(o)
	if u == nil {
		return
	}
	if g.ord.sandbox != nil {
		o = g.view()
	}
	if g.traitOf != u.ID {
		g.traitOf, g.traitTop = u.ID, 0
		g.detailTab, g.detailPage = 0, 0
	}
	r := g.detailRect()
	x, y, w, h := r.Min.X, r.Min.Y, r.Dx(), r.Dy()
	compact := (portrait && h < 420) || h < 360
	faceSz := 56.0
	nameX := x + 82
	if compact {
		faceSz, nameX = 44, x+66
	}
	g.portrait(dst, u.ID, u.Class, float64(x+14), float64(y+10), faceSz)
	g.label(dst, u.Name, float64(nameX), float64(y+8), 18, teamColor(u))
	def := ""
	if u.Faction == "ally" && !u.AI {
		def = u.Def
	}
	clsY := y + 40
	if compact {
		clsY = y + 32
	}
	g.classRank(dst, def, u.Class, u.Level, fmt.Sprintf("  Lv%d", u.Level), float64(nameX), float64(clsY), 13, ink)
	state := ""
	switch {
	case u.AI:
		state = "동맹군 · AI"
	case !u.ActsIn(o.Turn, o.Army):
	case u.Done:
		state = "행동 완료"
	case u.Moved:
		state = "이동함"
	}
	g.label(dst, state, float64(x+w-16)-g.width(state, 12), float64(y+10), 12, muted)
	points := fmt.Sprintf("특성치 %d", u.Points)
	g.label(dst, points, float64(x+w-16)-g.width(points, 13), float64(clsY), 13, gold)
	recovery := g.unitRecovery(u.ID, o.Revision)
	gauge := func(by int, name string, now, maxV int, k float64, c color.Color, recovery int, showRecovery bool) {
		v := fmt.Sprintf("%d / %d", now, maxV)
		right := float64(x + w - 16)
		if showRecovery {
			extra := fmt.Sprintf("+%d", recovery)
			left := right - g.width(extra, 12)
			g.label(dst, extra, left, float64(by), 12, healC)
			right = left - 8
		}
		left := right - g.width(v, 12)
		g.label(dst, name, float64(x+16), float64(by), 12, muted)
		bar(dst, float32(x+70), float32(by+6), float32(max(20, left-float64(x+80))), 7, k, c)
		g.label(dst, v, left, float64(by), 12, ink)
	}
	of := g.officer(o, u.Character)
	if of != nil && of.Deputy != "" {
		depX := float64(nameX) + g.width(u.Name, 18) + 8
		depRight := float64(x + w - 16)
		if state != "" {
			depRight -= g.width(state, 12) + 8
		}
		avail := depRight - depX
		if avail >= 42 {
			dName := g.name(of.Deputy)
			lblW := g.width("부관", 12)
			nmW := g.width(dName, 12)
			face := 18.0
			pillH := 22
			if compact {
				face = 16
				pillH = 20
			}
			fullW := 4 + face + 4 + lblW + 3 + nmW + 6
			showFace := avail >= fullW
			pillW := fullW
			if !showFace {
				pillW = min(avail, 6+lblW+3+nmW+6)
			}
			py := y + 8
			if compact {
				py = y + 9
			}
			pr := image.Rect(int(depX), py, int(depX+pillW), py+pillH)
			rect(dst, float32(pr.Min.X), float32(pr.Min.Y), float32(pr.Dx()), float32(pr.Dy()), uiTheme.WellBg)
			strokeRect(dst, float32(pr.Min.X)+.5, float32(pr.Min.Y)+.5, float32(pr.Dx()-1), float32(pr.Dy()-1), 1, depRim)
			tx := float64(pr.Min.X + 6)
			if showFace {
				if d := g.officer(o, of.Deputy); d != nil {
					g.portrait(dst, d.ID, d.Class, float64(pr.Min.X+3), float64(pr.Min.Y)+(float64(pillH)-face)/2, face)
				}
				tx = float64(pr.Min.X+3) + face + 4
			}
			ty := float64(pr.Min.Y) + (float64(pillH)-16)/2
			g.label(dst, "부관", tx, ty, 12, muted)
			nx := tx + lblW + 3
			g.label(dst, ellipsis(g, dName, 12, max(12, pr.Max.X-4-int(nx))), nx, ty, 12, ink)
		}
	}
	if !compact {
		g.label(dst, "+수치: 다음 자기 턴 회복 · 현재 위치", float64(nameX), float64(y+62), 10, muted)
	}
	gY0, gStep := y+81, 18
	if compact {
		gY0, gStep = y+60, 17
	}
	k := float64(u.HP) / float64(max(1, u.Stats.MaxHP))
	gauge(gY0, "병력", u.HP, u.Stats.MaxHP, k, hpColor(k), recovery.HP, recovery.TerrainHP || recovery.HP > 0)
	gauge(gY0+gStep, "병법치", u.MP, u.Stats.MaxMP, float64(u.MP)/float64(max(1, u.Stats.MaxMP)), mpColor(u.MP, u.Stats.MaxMP, g.uiSeconds), recovery.MP, true)
	if u.Faction == "ally" {
		gauge(gY0+2*gStep, "경험치", int(u.XPProgress), 100, u.XPProgress/100, xpC, 0, false)
	}
	tabStep, tabW, tabH, tabY := 75, 72, 30, y+138
	if compact {
		tabStep, tabH, tabY = (w-24)/4, 32, y+113
		tabW = tabStep - 3
	} else if portrait { // fullscreen sheet's width, in touch-sized buttons
		tabStep, tabH = (w-24)/4, touchH-10
		tabW = tabStep - 3
	}
	for i, title := range []string{"능력", "특성", "장비", "열전"} {
		bx := x + 12 + i*tabStep
		var click func()
		if g.detailTab != i {
			click = func() { g.detailTab, g.detailPage = i, 0 }
		}
		g.btn(dst, image.Rect(bx, tabY, bx+tabW, tabY+tabH), title, click)
		if g.detailTab == i {
			rect(dst, float32(bx), float32(tabY+tabH-2), float32(tabW), 2, gold)
		}
	}
	body := image.Rect(x+16, tabY+tabH+10, x+w-16, y+h-10)
	switch g.detailTab {
	case 0:
		// Short compact dock (portrait battle with top terrain strip): hexagon on the left, 2x3 stat grid on the right.
		if compact && body.Dy() < 120 {
			rad := max(22.0, min(32.0, float64(body.Dy()-8)/2))
			hcx := float64(body.Min.X) + rad + 4
			hcy := float64(body.Min.Y+body.Max.Y) / 2
			g.statHexagonCore(dst, o, u, hcx, hcy, rad, false)
			gx0 := int(hcx + rad + 12)
			gw := body.Max.X - gx0
			colW := gw / 2
			rowH := min(24, max(19, (body.Dy()-2)/3))
			gy0 := body.Min.Y + max(0, (body.Dy()-rowH*3)/2)
			for i, a := range hexAxes {
				col, row := i%2, i/2
				lx := float64(gx0 + col*colW)
				ly := float64(gy0 + row*rowH)
				top := fmt.Sprintf("%s %d", a.stat, a.get(u.Stats))
				sub := fmt.Sprintf("%s %d", a.attr, u.Attributes[a.attrIdx])
				g.label(dst, top, lx, ly, 12, ink)
				subX := lx + g.width(top, 12) + 5
				if subX+g.width(sub, 10.5) <= lx+float64(colW-4) {
					g.label(dst, sub, subX, ly+1, 10.5, muted)
				}
			}
			break
		}
		// the statuses stand two (three when many) to a row under the hexagon, which shrinks to leave them room
		status := []string{}
		for _, k := range sorted(u.Status) {
			status = append(status, statusText(k, u.Status[k]))
		}
		if p := u.ComebackPercent(); p > 0 {
			status = append(status, comebackText(p))
		}
		if len(status) == 0 {
			status = append(status, "상태 이상 없음")
		}
		const statusRowH = 18
		cols := 2
		if len(status) > 6 {
			cols = 3
		}
		rows := (len(status) + cols - 1) / cols
		minRad, topPad, botPad := 32.0, 40, 42
		if compact {
			minRad, topPad, botPad = 26.0, 34, 34
		}
		radius := max(minRad, min(48, float64(body.Dy()-rows*statusRowH-topPad-botPad-14)/2))
		top := body.Min.Y + int(radius) + topPad
		g.statHexagon(dst, o, u, float64(x+w/2), float64(top), radius)
		sy := top + int(radius) + botPad
		for i, s := range status {
			ry := sy + i/cols*statusRowH
			if ry+statusRowH > body.Max.Y+4 {
				break
			}
			g.label(dst, s, float64(body.Min.X+i%cols*body.Dx()/cols), float64(ry), 12, ink)
		}
	case 1:
		g.detailTraits(dst, body, g.unitTraitRows(o, u))
	case 2:
		g.detailEquipment(dst, o, u.Character, body)
	case 3:
		for i, name := range []string{"통솔", "무력", "지력", "민첩", "운", "매력"} {
			g.label(dst, fmt.Sprintf("%s  %d", name, u.Attributes[i]), float64(body.Min.X+i%2*144), float64(body.Min.Y+i/2*24), 14, ink)
		}
		g.label(dst, "열전", float64(body.Min.X), float64(body.Min.Y+80), 14, gold)
		bio := g.S.Data.Characters[u.Def].Biography
		if bio == "" {
			bio = "등록된 열전이 없습니다."
		}
		g.detailText(dst, image.Rect(body.Min.X, body.Min.Y+108, body.Max.X, body.Max.Y), bio)
	}
}

// unitTraitRows are the traits of a unit's officer: those held, and for the player's own officers those they have
// not learned yet, to be shown dimmed.
func (g *Game) unitTraitRows(o core.Observation, u *core.UnitView) []traitEntry {
	if !g.S.Data.Characters[u.Def].Playable {
		rows := make([]traitEntry, len(u.Traits))
		for i, id := range u.Traits {
			fam := g.S.Data.TraitFamily(id)
			maxSt := 0
			if len(fam) > 1 {
				maxSt = len(fam)
			}
			rows[i] = traitEntry{id: id, have: true, stage: g.S.Data.TraitStage(id), maxStage: maxSt}
		}
		g.sortTraits(rows)
		return rows
	}
	var equip []string
	for _, c := range o.Characters {
		if c.ID == u.Character {
			for _, id := range c.Equipment {
				equip = append(equip, id)
			}
		}
	}
	rows := g.traitCatalog(u.Def, u.Class, equip, u.Traits)
	g.sortTraits(rows)
	return rows
}

func (g *Game) detailTraits(dst *ebiten.Image, r image.Rectangle, traits []traitEntry) {
	const rowH, arrowH, cols, colGap = 28, 18, 2, 6
	totalRows := (len(traits) + cols - 1) / cols
	rows := max(1, (r.Dy()-28-2*arrowH-4)/rowH)
	g.traitTop = max(0, min(max(0, totalRows-rows), g.traitTop))
	held := 0
	for _, t := range traits {
		held += b2i(t.have)
	}
	g.label(dst, fmt.Sprintf("보유 특성 %d / %d", held, len(traits)), float64(r.Min.X), float64(r.Min.Y), 13, gold)
	var up, down func()
	if g.traitTop > 0 {
		up = func() { g.traitTop-- }
	}
	if g.traitTop+rows < totalRows {
		down = func() { g.traitTop++ }
	}
	y := r.Min.Y + 26
	g.arrow(dst, image.Rect(r.Min.X, y, r.Max.X, y+arrowH), true, up)
	y += arrowH + 2
	colW := (r.Dx() - (cols-1)*colGap) / cols
	for ri := 0; ri < rows; ri++ {
		for ci := 0; ci < cols; ci++ {
			idx := (g.traitTop+ri)*cols + ci
			if idx >= len(traits) {
				break
			}
			t := traits[idx]
			id := t.id
			cx := r.Min.X + ci*(colW+colGap)
			cell := image.Rect(cx, y+ri*rowH, cx+colW, y+(ri+1)*rowH-3)
			g.addButton(cell, "", func() {
				if !g.popupPending() {
					g.modals = append(g.modals, &modal{kind: "trait", trait: id})
				}
			})
			pipsW := 0
			if t.maxStage > 1 {
				pipsW = int(stagePipsWidth(t.maxStage)) + 6
			}
			labelText := ellipsis(g, g.traitName(id), 12, cell.Dx()-28-pipsW)
			if t.have {
				drawTierChipFrame(dst, cell, t.stage, hovered(cell))
				g.traitIconOf(dst, id, float64(cell.Min.X+4), float64(cell.Min.Y+4), 16)
				g.label(dst, labelText, float64(cell.Min.X+23), float64(cell.Min.Y+4), 12, tierTextColor(t.stage))
			} else {
				bg := uiTheme.WellBg
				if hovered(cell) {
					bg = uiTheme.WellHover
				}
				rect(dst, float32(cell.Min.X), float32(cell.Min.Y), float32(cell.Dx()), float32(cell.Dy()), bg)
				strokeRect(dst, float32(cell.Min.X)+.5, float32(cell.Min.Y)+.5, float32(cell.Dx()-1), float32(cell.Dy()-1), 1, uiTheme.WellRim)
				g.drawDimmedTraitIcon(dst, id, float64(cell.Min.X+4), float64(cell.Min.Y+4), 16)
				g.label(dst, labelText, float64(cell.Min.X+23), float64(cell.Min.Y+4), 12, dimInk)
			}
			if t.maxStage > 1 {
				drawStagePips(dst, float64(cell.Max.X-pipsW+2), float64(cell.Min.Y+cell.Dy()/2), t.stage, t.maxStage)
			}
		}
	}
	if len(traits) == 0 {
		g.label(dst, "(없음)", float64(r.Min.X+8), float64(y+4), 13, muted)
	}
	g.arrow(dst, image.Rect(r.Min.X, y+rows*rowH, r.Max.X, y+rows*rowH+arrowH), false, down)
}

func (g *Game) detailText(dst *ebiten.Image, r image.Rectangle, text string) {
	lines := strings.Split(wrap(text, 23), "\n")
	rows := max(1, (r.Dy()-28)/20)
	pages := max(1, (len(lines)+rows-1)/rows)
	g.detailPage = max(0, min(pages-1, g.detailPage))
	start := g.detailPage * rows
	g.label(dst, strings.Join(lines[start:min(len(lines), start+rows)], "\n"), float64(r.Min.X), float64(r.Min.Y), 12, ink)
	if pages <= 1 {
		return
	}
	var prev, next func()
	if g.detailPage > 0 {
		prev = func() { g.detailPage-- }
	}
	if g.detailPage+1 < pages {
		next = func() { g.detailPage++ }
	}
	g.btn(dst, image.Rect(r.Min.X, r.Max.Y-26, r.Min.X+64, r.Max.Y), "이전", prev)
	g.btn(dst, image.Rect(r.Max.X-64, r.Max.Y-26, r.Max.X, r.Max.Y), "다음", next)
	g.centered(dst, fmt.Sprintf("%d / %d", g.detailPage+1, pages), float64(r.Min.X+r.Dx()/2), float64(r.Max.Y-22), 12, muted)

}

// hexAxes are the hexagon's corners clockwise from the top: each unit stat with the
// officer attribute it grows from (core/rules.go: stats).
var hexAxes = []struct {
	stat, attr string
	attrIdx    int
	get        func(core.Stats) int
}{
	{"공격", "무력", 1, func(s core.Stats) int { return s.Attack }},
	{"방어", "통솔", 0, func(s core.Stats) int { return s.Defense }},
	{"정신", "지력", 2, func(s core.Stats) int { return s.Mind }},
	{"순발", "민첩", 3, func(s core.Stats) int { return s.Agility }},
	{"사기", "운", 4, func(s core.Stats) int { return s.Morale }},
	{"병력", "매력", 5, func(s core.Stats) int { return s.MaxHP }},
}

func (g *Game) originalStats(u *core.UnitView) core.Stats {
	base, err := g.S.Engine.CharacterStats(u.ID)
	if err != nil {
		return u.Stats
	}
	return base
}

func (g *Game) statHexagon(dst *ebiten.Image, o core.Observation, u *core.UnitView, cx, cy, radius float64) {
	g.statHexagonCore(dst, o, u, cx, cy, radius, true)
}

func (g *Game) statHexagonCore(dst *ebiten.Image, o core.Observation, u *core.UnitView, cx, cy, radius float64, showLabels bool) {
	base := g.originalStats(u)
	changed := false
	for _, a := range hexAxes {
		changed = changed || a.get(base) != a.get(u.Stats)
	}
	best := make([]int, len(hexAxes))
	for _, v := range o.UnitViews {
		original := g.originalStats(&v)
		for i, a := range hexAxes {
			best[i] = max(best[i], a.get(v.Stats), a.get(original))
		}
	}
	corner := func(i int, k float64) (float32, float32) {
		t := -math.Pi/2 + float64(i)*math.Pi/3
		return float32(cx + radius*k*math.Cos(t)), float32(cy + radius*k*math.Sin(t))
	}
	ring := func(k float64) *vector.Path {
		var p vector.Path
		for i := range hexAxes {
			px, py := corner(i, k)
			if i == 0 {
				p.MoveTo(px, py)
			} else {
				p.LineTo(px, py)
			}
		}
		p.Close()
		return &p
	}
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(color.NRGBA{R: 18, G: 14, B: 12, A: 200})
	fillPath(dst, ring(1), op)
	for _, k := range []float64{1, 2.0 / 3, 1.0 / 3} {
		op := &vector.DrawPathOptions{AntiAlias: true}
		op.ColorScale.ScaleWithColor(goldDim)
		strokePath(dst, ring(k), vector.StrokeOptions{Width: 1}, op)
	}
	for i := range hexAxes {
		ex, ey := corner(i, 1)
		strokeLine(dst, float32(cx), float32(cy), ex, ey, 1, goldDim)
	}
	drawShape := func(stats core.Stats, c color.NRGBA) {
		var shape vector.Path
		for i, a := range hexAxes {
			px, py := corner(i, max(.04, min(1, float64(a.get(stats))/float64(max(1, best[i])))))
			if i == 0 {
				shape.MoveTo(px, py)
			} else {
				shape.LineTo(px, py)
			}
		}
		shape.Close()
		fill := &vector.DrawPathOptions{AntiAlias: true}
		fill.ColorScale.ScaleWithColor(color.NRGBA{R: c.R, G: c.G, B: c.B, A: 35})
		fillPath(dst, &shape, fill)
		edge := &vector.DrawPathOptions{AntiAlias: true}
		edge.ColorScale.ScaleWithColor(c)
		strokePath(dst, &shape, vector.StrokeOptions{Width: 1.6, LineJoin: vector.LineJoinRound}, edge)
	}
	if changed {
		drawShape(base, color.NRGBA{R: 145, G: 145, B: 145, A: 255})
	}
	drawShape(u.Stats, color.NRGBA{R: 255, G: 255, B: 255, A: 255})

	tip := []string{"바깥선: 전투 부대의 현재·원래 최고치", "흰색: 현재 능력치"}
	if changed {
		tip = append(tip, "회색: 상태 효과 적용 전 능력치")
	}
	if showLabels {
		for i, a := range hexAxes {
			top := fmt.Sprintf("%s %d", a.stat, a.get(u.Stats))
			sub := fmt.Sprintf("%s %d", a.attr, u.Attributes[a.attrIdx])
			ex, ey := corner(i, 1)
			lx, ly := float64(ex), float64(ey)
			tw := max(g.width(top, 12), g.width(sub, 11))
			switch i {
			case 0:
				lx, ly = lx-tw/2, ly-36
			case 3:
				lx, ly = lx-tw/2, ly+3
			case 1, 2:
				lx, ly = lx+8, ly-16
			default:
				lx, ly = lx-8-tw, ly-16
			}
			g.label(dst, top, lx, ly, 12, ink)
			g.label(dst, sub, lx, ly+16, 11, muted)
			tip = append(tip, fmt.Sprintf("%s %d (원래 %d) / 최고 %d", a.stat, a.get(u.Stats), a.get(base), best[i]))
		}
	} else {
		for i, a := range hexAxes {
			tip = append(tip, fmt.Sprintf("%s %d (원래 %d) / 최고 %d", a.stat, a.get(u.Stats), a.get(base), best[i]))
		}
	}
	area := image.Rect(int(cx-radius), int(cy-radius), int(cx+radius), int(cy+radius))
	if hovered(area) {
		tw, th := 270, 14+len(tip)*19
		tx, ty := int(cx-radius)-110-tw, int(cy)-th/2
		g.window(dst, image.Rect(tx, ty, tx+tw, ty+th))
		g.label(dst, strings.Join(tip, "\n"), float64(tx+14), float64(ty+7), 12, ink)
	}
}

var miniColors = map[byte]color.NRGBA{
	'.': {104, 150, 72, 255}, 'd': {164, 142, 96, 255}, 'o': {120, 120, 132, 255}, 'f': {54, 100, 52, 255},
	'c': {150, 150, 156, 255}, 'i': {190, 180, 160, 255}, 'v': {206, 150, 72, 255}, '~': {60, 110, 170, 255},
	'b': {150, 100, 60, 255}, 'g': {110, 110, 118, 255}, 'k': {196, 120, 70, 255}, 'h': {132, 108, 72, 255}, 'B': {210, 110, 48, 255},
	's': {104, 116, 92, 255}, 'l': {150, 150, 90, 255}, 'u': {126, 160, 84, 255}, 'U': {176, 148, 98, 255}, 'r': {168, 152, 98, 255}, 'n': {118, 100, 76, 255}, 'N': {118, 100, 76, 255},
}

// miniScale is the largest number of minimap pixels per half cell width; a wide map shrinks
// to fit the panel.
const miniScale = 4.0

func (g *Game) miniPx() float64 {
	m := g.field.Map
	if portrait { // an overlay on the map: small, or enlarged by a tap
		if g.layers.miniBig {
			return min(2*miniScale, float64(safe.Dx()-60)/float64(m.W+m.H))
		}
		return min(miniScale, 150/float64(m.W+m.H))
	}
	return min(miniScale, float64(infoW-28)/float64(m.W+m.H))
}

// miniGround is the minimap's terrain, drawn for one map at one size and device pixel placement.
type miniGround struct {
	img *ebiten.Image
	key miniKey
}

type miniKey struct {
	m            *MapArt
	s, px        float64 // UI px per cell step, device px per UI px
	fracX, fracY float64 // the terrain's offset within its device pixel
}

// miniSize is the minimap's width and height.
func (g *Game) miniSize() (w, h float64) {
	m := g.field.Map
	w = float64(m.W+m.H) * g.miniPx()
	return w, w / 2
}

// minimap shows the whole field, unit dots and the visible area in a window of its own from top down:
// deployment has no HUD panel to hold it, so it hangs under the right corner panel.
func (g *Game) minimap(dst *ebiten.Image, o core.Observation, top int) {
	w, h := g.miniSize()
	x0, y0 := float64(uiW)-12-w-14, float64(top)
	g.window(dst, image.Rect(int(x0)-10, int(y0)-10, int(x0+w)+10, int(y0+h)+10))
	g.drawMinimap(dst, o, x0, y0)
}

// drawMinimap draws the minimap with its top left corner at (x0, y0); a click moves the camera.
func (g *Game) drawMinimap(dst *ebiten.Image, o core.Observation, x0, y0 float64) {
	m := g.field.Map
	s := g.miniPx()
	w, h := g.miniSize()
	r := image.Rect(int(x0)-10, int(y0)-10, int(x0+w)+10, int(y0+h)+10)
	ox := x0 + float64(m.H)*s
	at := func(u, v float64) (float32, float32) {
		return float32(ox + (u-v)*s), float32(y0 + (u+v)*s/2)
	}
	// the terrain is drawn once on a picture of its own and laid down whole every frame; it keeps the
	// device pixels it would have had, so it is remade when the map, its size or its place moves them
	gx, gy := math.Floor(x0*drawPx+drawOX), math.Floor(y0*drawPx+drawOY)
	key := miniKey{m, s, drawPx, x0*drawPx + drawOX - gx, y0*drawPx + drawOY - gy}
	if g.mini.img == nil || g.mini.key != key {
		if g.mini.img != nil {
			g.mini.img.Deallocate()
		}
		g.mini.img = newLayer(int(math.Ceil((w+2*s)*drawPx))+2, int(math.Ceil(h*drawPx))+2)
		g.mini.key = key
		keepX, keepY := drawOX, drawOY
		drawOX, drawOY = keepX-gx, keepY-gy
		for v, row := range m.Tiles {
			for u := range row {
				px, py := at(float64(u), float64(v))
				rect(g.mini.img, px, py, float32(s*2), float32(s), miniColors[row[u]])
			}
		}
		drawOX, drawOY = keepX, keepY
	}
	gop := &ebiten.DrawImageOptions{}
	gop.GeoM.Translate(gx, gy)
	dst.DrawImage(g.mini.img, gop)
	// the dots follow the units on the field, so a replay shows no army before it arrives
	for _, u := range o.UnitViews {
		v := g.vis[u.ID]
		if u.HP <= 0 || v == nil || v.gone || v.fogHidden || g.fogHiddenUnit(o, u) {
			continue
		}
		c := color.NRGBA{R: 120, G: 190, B: 255, A: 255}
		if u.Faction == "enemy" {
			c = color.NRGBA{R: 240, G: 80, B: 64, A: 255}
		} else if u.Faction == "third" {
			c = color.NRGBA{R: 245, G: 166, B: 54, A: 255}
		}
		px, py := at(v.u, v.v)
		fillCircle(dst, px+float32(s), py+float32(s/2), 2.5, c)
	}
	// visible area: screen corners → canvas → minimap (both are linear in the iso projection)
	toMini := func(sx, sy float64) (float32, float32) {
		cx, cy := g.toCanvas(sx, sy)
		mx, my := ToMap(cx, cy)
		return float32(ox + (mx-g.field.OriginX)/16*s), float32(y0 + (my-g.field.OriginY)/16*s)
	}
	ax, ay := toMini(0, 0)
	vp := g.battleViewport()
	bx, by := toMini(float64(vp.Max.X), float64(vp.Max.Y))
	ax, ay = max(ax, float32(x0)), max(ay, float32(y0))
	bx, by = min(bx, float32(x0+w)), min(by, float32(y0+h))
	if bx > ax && by > ay {
		strokeRect(dst, ax, ay, bx-ax, by-ay, 1, ink)
	}
	g.addButton(r, "", func() {
		if portrait && !g.layers.miniBig { // the first tap enlarges the overlay, the next moves the camera
			g.layers.miniBig = true
			return
		}
		g.layers.miniBig = false
		if g.cameraLocked() {
			return
		}
		mx, my := cursorPos()
		g.camX = ((float64(mx)-ox)/s*16 + g.field.OriginX) * K
		g.camY = ((float64(my)-y0)/s*16+g.field.OriginY)*K + g.battleBias()
	})
	g.block(r)
}

// messages fades recent log lines in under the top bar.
func (g *Game) messages(dst *ebiten.Image) {
	y := 50.0
	if g.ord.stage == "target" {
		y = 256
	}
	if portrait && g.battleLayered() {
		y = float64(g.layers.top) + 8
	}
	for _, t := range g.toasts {
		a := min(1, (toastTime-t.t)*2)
		w := g.width(t.text, 16)
		rect(dst, float32(float64(uiW)/2-w/2-14), float32(y), float32(w+28), 28, color.NRGBA{A: uint8(150 * a)})
		c := color.NRGBA{}
		r, gg, b, _ := t.col.RGBA()
		c.R, c.G, c.B, c.A = uint8(r>>8), uint8(gg>>8), uint8(b>>8), uint8(255*a)
		g.label(dst, t.text, float64(uiW/2)-w/2, y+3, 16, c)
		y += 32
	}
}

// unitsByFaction lists live units of one faction, the leader first.
func unitsByFaction(o core.Observation, faction string) []core.UnitView {
	out := []core.UnitView{}
	for _, u := range o.UnitViews {
		if u.Faction == faction {
			out = append(out, u)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].HP > 0 && out[j].HP <= 0 })
	return out
}

func (g *Game) unitRecovery(id string, revision uint64) core.RecoveryPreview {
	e := g.engine()
	if e != g.recoveryEngine || revision != g.recoveryRevision || id != g.recoveryID {
		g.recovery = e.NextTurnRecovery(id)
		g.recoveryEngine, g.recoveryRevision, g.recoveryID = e, revision, id
	}
	return g.recovery
}

// terrainInfoLines describes the cell; t is what it is to the chosen unit, nil when none is chosen.
func terrainInfoLines(data *content.Data, cell content.Cell, t *content.Terrain, class string) []string {
	return terrainInfoLinesWithWeather(data, cell, t, class, "", "")
}

// terrainInfoLinesWithWeather describes the cell with active battlefield weather modifiers combined in.
func terrainInfoLinesWithWeather(data *content.Data, cell content.Cell, t *content.Terrain, class, weather, windDir string) []string {
	d := data.Props(cell)
	var lines []string
	if t == nil {
		lines = []string{"이동·보정: 유닛 선택 시 표시"}
	} else {
		move := "진입 불가"
		if t.Cost > 0 {
			move = fmt.Sprintf("이동 비용 %d", t.Cost)
		}
		lines = []string{fmt.Sprintf("%s 보정 %.0f%%", class, t.Factor*100), move}
	}
	if d.RestHP > 0 {
		lines = append(lines, fmt.Sprintf("병력 회복 +%d%%", d.RestHP))
	} else if d.RestHP < 0 {
		lines = append(lines, fmt.Sprintf("차례 시작 병력 -%d%%", -d.RestHP))
	} else if d.RestMP > 1 {
		lines = append(lines, "병력 회복 없음")
	}
	if d.RestMP > 1 {
		lines = append(lines, fmt.Sprintf("병법치 회복 ×%d", d.RestMP))
	}
	if d.RestHP == 0 && d.RestMP <= 1 {
		lines = append(lines, "지형 회복 효과 없음")
	}
	wName := core.WeatherName(weather)
	for _, el := range elementNames {
		tMod := data.ElementTerrain(cell, el.key)
		wMod := core.WeatherSpellModPct(weather, el.key)
		total := tMod + wMod
		if wMod != 0 {
			if tMod != 0 {
				lines = append(lines, fmt.Sprintf("%s 책략 피해 %+d%% (%s %+d%%)", el.name, total, wName, wMod))
			} else {
				lines = append(lines, fmt.Sprintf("%s 책략 피해 %+d%% (%s)", el.name, total, wName))
			}
		} else if tMod != 0 {
			lines = append(lines, fmt.Sprintf("%s 책략 피해 %+d%%", el.name, tMod))
		}
	}
	switch weather {
	case "wind":
		lines = append(lines, fmt.Sprintf("%s · 원거리 명중 -15%%", core.WindDirName(windDir)))
	case "rain":
		lines = append(lines, "비 · 불꽃 지속시간 절반")
	case "snow":
		lines = append(lines, "눈 · 전 병종 이동력 -1")
	case "fog":
		lines = append(lines, "안개 · 짙은 안개 (시각 효과)")
	}
	return lines
}

// elementNames are the spell elements the terrain card names, in the order it lists them.
var elementNames = []struct{ key, name string }{{"fire", "불"}, {"water", "물"}, {"earth", "땅"}}
