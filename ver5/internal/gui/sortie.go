package gui

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"srpg/internal/core"
	"srpg/internal/session"
)

// The sortie preparation is a unified morphing screen between two states:
//   - Page 0 (출전 편성): wide portrait(+deputy) card grid with deployed units on top and waiting units below,
//     clicking any card toggles deploy/wait (playing ui-denied + shake if locked or full), and a peeking detail
//     drawer tucked along the right edge (or bottom edge in portrait).
//   - Page 1 (장수 관리): the peeking detail drawer slides into place via math.Sin(0..90°) while all portraits
//     morph smoothly into a single roster column (with deputies detaching onto their own indented row underneath
//     in landscape, or to the right of their lead inside a dashed rounded rectangle in portrait) and list labels
//     fade in once the portraits settle.

const (
	sortieSlideDur       = 0.34
	sortieJumpDur        = 0.24
	sortieShakeDur       = 0.28
	sortieDrawerLipW     = 36
	sortieDrawerPeekW    = 68
	sortieDrawerLipH     = 40
	sortieDrawerPeekH    = 74
	sortiePortraitStripH = 112
)

var sortieManageTabs = []string{"장비", "특성", "부관", "열전"}

// sortieCardMotion tracks smooth deploy<->wait travel and denial shake for one officer card.
type sortieCardMotion struct {
	fromX, fromY float64
	curX, curY   float64
	at           float64
	shakeAt      float64
	hasCur       bool
}

// inSortie reports whether the sortie preparation screen is currently active.
func (g *Game) inSortie() bool {
	if g.S.Engine == nil {
		return false
	}
	o := g.S.View()
	return o.Phase == "scenario" && o.Dialogue.Kind == "battle" && !g.sortieForced(o)
}

// sortieForced tells whether the battle of node o skips the preparation: the stage sends everyone at once.
func (g *Game) sortieForced(o core.Observation) bool {
	return g.S.Data.Stages[o.Stage].Forced
}

// sortieSlidePos returns the current eased morph position (0 = 편성, 1 = 관리) using math.Sin(0..90°).
func (g *Game) sortieSlidePos() float64 {
	p := &g.party
	if !p.sortieSlideInit {
		return float64(p.sortiePage)
	}
	k := phase(g.uiSeconds, p.sortieSlideAt, sortieSlideDur)
	eased := math.Sin(k * math.Pi / 2)
	return p.sortieSlideFrom + (float64(p.sortiePage)-p.sortieSlideFrom)*eased
}

// setSortiePage transitions smoothly between Page 0 (출전 편성) and Page 1 (장수 관리).
func (g *Game) setSortiePage(page int) {
	if page < 0 {
		page = 0
	} else if page > 1 {
		page = 1
	}
	p := &g.party
	if p.sortiePage == page && p.sortieSlideInit {
		return
	}
	p.sortieSlideFrom = g.sortieSlidePos()
	p.sortiePage = page
	p.sortieSlideAt = g.uiSeconds
	p.sortieSlideInit = true
	p.tip = ""
}

// snapSortiePage jumps immediately to page (0 or 1) without animation.
func (g *Game) snapSortiePage(page int) {
	if page < 0 {
		page = 0
	} else if page > 1 {
		page = 1
	}
	p := &g.party
	if g.S.Engine != nil {
		p.sortieNode = g.S.View().Node
	}
	p.sortiePage = page
	p.sortieSlideFrom = float64(page)
	p.sortieSlideInit = false
	p.tip = ""
}

// openSortieManage selects officer id, switches to tab (if >= 0), and morphs into Page 1 (장수 관리).
func (g *Game) openSortieManage(id string, tab int) {
	if id != "" {
		g.selected = id
	}
	g.party.trait, g.party.tip = "", ""
	if tab >= 0 && tab < len(sortieManageTabs) {
		g.party.sortieManageTab = tab
	}
	g.setSortiePage(1)
}

// sortieListWidth returns the left roster column width in landscape management mode.
func sortieListWidth(vpW int) int {
	return max(210, min(260, vpW*28/100))
}

// scaleAlpha scales the existing alpha channel of c by a (0..1) for fade-in/fade-out transitions.
func scaleAlpha(c color.Color, a float64) color.NRGBA {
	if a <= 0 {
		return color.NRGBA{}
	}
	n := color.NRGBAModel.Convert(c).(color.NRGBA)
	if a >= 1 {
		return n
	}
	n.A = uint8(math.Round(float64(n.A) * a))
	return n
}

// drawSortie draws the preparation over the battle node, filling the screen up to sheetMax.
func (g *Game) drawSortie(dst *ebiten.Image, o core.Observation) {
	w, h := sheetSize()
	x, y := (uiW-w)/2, (uiH-h)/2
	g.window(dst, image.Rect(x, y, x+w, y+h))
	g.block(image.Rect(x, y, x+w, y+h))

	p := &g.party
	if o.Node != p.sortieNode {
		p.sortieNode = o.Node
		p.sortieMotion = nil
		g.snapSortiePage(0)
	}
	ids := g.sortieCards(o)
	if !slices.Contains(ids, g.selected) && len(ids) > 0 {
		g.selected = ids[0]
	}

	narrow := sheetNarrow(w)
	padX := 8
	if narrow {
		padX = portraitEdgeInset
	}
	st := g.S.Data.Stages[o.Stage]
	g.label(dst, "출전 준비", float64(x+padX+2), float64(y+10), 18, gold)
	count := fmt.Sprintf("출전 %d / %d", g.sortieCount(o, o.Deployment), st.Max)
	if len(st.Reserve) > 0 {
		count += " (이벤트 출전 제외)"
	}
	g.label(dst, count, float64(x+padX+100), float64(y+15), 13, muted)
	if name := core.WeatherDisplayName(st.Weather, st.WindDir); name != "" {
		g.label(dst, fmt.Sprintf("기상: %s — %s", name, core.WeatherDesc(st.Weather)), float64(x+padX+2), float64(y+34), 12, gold)
	}

	// Fixed top-right page switcher: 편성 / 관리 (touch-sized & edge-inset in portrait)
	swW, swH, swGap := 68, 32, 6
	hdrBot := y + 52
	if narrow {
		swW, swH, hdrBot = 74, 40, y+58
	}
	swRight := x + w - padX
	if !narrow {
		swRight = x + w - 14
	}
	g.mBtn(dst, image.Rect(swRight-swW, y+10, swRight, y+10+swH), "관리", p.sortiePage == 1, func() { g.setSortiePage(1) })
	g.mBtn(dst, image.Rect(swRight-2*swW-swGap, y+10, swRight-swW-swGap, y+10+swH), "편성", p.sortiePage == 0, func() { g.setSortiePage(0) })
	rect(dst, float32(x+padX), float32(hdrBot), float32(w-2*padX), 1, goldDim)

	foot := y + h - 60
	vpBot := foot - 6
	actY := foot
	if narrow && p.sortiePage == 1 && (p.sortieManageTab == 1 || p.sortieManageTab == 2) {
		actY = foot - touchH - 6
		vpBot = actY - 6
	}
	vp := image.Rect(x+padX, hdrBot+4, x+w-padX, vpBot)
	pos := g.sortieSlidePos()
	sliding := pos > 0.001 && pos < 0.999

	var acts []action
	switch {
	case !sliding && pos <= 0.001:
		g.drawSortiePage1(dst, o, vp, narrow)
		g.drawSortieDetailDrawer(dst, o, vp, narrow, 0, false)
	case !sliding && pos >= 0.999:
		g.drawSortieManageLeft(dst, o, vp, narrow)
		acts = g.drawSortieDetailDrawer(dst, o, vp, narrow, 1, true)
	default:
		// While morphing, clip everything to vp and drop intermediate buttons/wheels so nothing overlaps.
		savedBtns, savedWheels := len(g.buttons), len(g.wheelAreas)
		cdst := clipped(dst, vp)
		g.drawSortieMorph(cdst, o, vp, narrow, pos)
		g.drawSortieDetailDrawer(cdst, o, vp, narrow, pos, false)
		g.buttons = g.buttons[:savedBtns]
		g.wheelAreas = g.wheelAreas[:savedWheels]
	}

	// Fixed bottom footer (shared across 편성 and 관리)
	btnW := 88
	startLabel := "출진 ›"
	if narrow {
		btnW = 74
		startLabel = "출진"
	}
	g.mBtn(dst, image.Rect(x+padX, foot, x+padX+btnW, foot+touchH), "목표", false, g.openObjective)
	g.mBtn(dst, image.Rect(x+padX+btnW+8, foot, x+padX+2*btnW+8, foot+touchH), "메뉴", false, func() { g.openOverlay("menu") })
	right := x + w - padX
	if !narrow {
		right = x + w - 16
	}
	belongings := action{"소지품", false, func() { // the seals can be used before the battle too
		p.items, p.table, p.insu = true, false, insuState{}
		g.openOverlay("party")
	}}
	row := []action{belongings, {startLabel, true, g.startSortie}}
	left := g.actionRow(dst, right, foot, row...)
	if len(acts) > 0 {
		if actY != foot {
			g.actionRow(dst, right, actY, acts...)
		} else {
			g.actionRow(dst, left-closeGap, foot, acts...)
		}
	}
	if _, ok := g.promoteGuide(); ok && g.overlay() == "" {
		g.promoteRim(dst, g.rowActionRect(right, foot, belongings.label, row...))
	}
	if g.overlay() == "" && g.deputyInfo.id != "" {
		g.chipWindow(dst, "sortie:deputy-info", g.deputyInfo, func() { g.deputyInfo = equipChip{} })
	}
}

// sortieGridBounds splits the left/top area of Page 0 into the deployed grid (top) and waiting grid (bottom).
func (g *Game) sortieGridBounds(o core.Observation, vp image.Rectangle, narrow bool) (gridPane, depR, waitR image.Rectangle, divY int) {
	if narrow {
		gridPane = image.Rect(vp.Min.X, vp.Min.Y, vp.Max.X, vp.Max.Y-sortieDrawerPeekH-6)
	} else {
		gridPane = image.Rect(vp.Min.X, vp.Min.Y, vp.Max.X-sortieDrawerPeekW-8, vp.Max.Y)
	}
	avail := gridPane.Dx() - tableBarW - 4
	cols := sortieColumns(avail)
	depCount := len(g.sortieSlots(o))
	waitCount := len(g.sortieWaitingLeads(o))
	depRows := max(1, (depCount+cols-1)/cols)
	waitRows := max(1, (waitCount+cols-1)/cols)

	const hdrH = 32
	const gapDiv = 10
	needDep := hdrH + depRows*sortieCellH
	needWait := hdrH + waitRows*sortieCellH
	totalH := gridPane.Dy()

	var depH int
	if needDep+gapDiv+needWait <= totalH {
		depH = needDep
	} else {
		minDep := min(totalH-gapDiv-hdrH-sortieCellH/2, hdrH+sortieCellH)
		if minDep < hdrH+sortieCellH/2 {
			minDep = max(hdrH+40, totalH*54/100)
		}
		depH = max(minDep, totalH*54/100)
		depH = min(depH, max(minDep, totalH-gapDiv-hdrH-sortieCellH/2))
	}
	depR = image.Rect(gridPane.Min.X, gridPane.Min.Y, gridPane.Max.X, gridPane.Min.Y+depH)
	divY = depR.Max.Y + gapDiv/2
	waitR = image.Rect(gridPane.Min.X, divY+gapDiv/2, gridPane.Max.X, gridPane.Max.Y)
	return gridPane, depR, waitR, divY
}

// drawSortiePage1 renders Page 0 (출전 편성): wide portrait+deputy grids with deployed units on top
// and waiting units below. Clicking any card toggles deploy <-> wait.
func (g *Game) drawSortiePage1(dst *ebiten.Image, o core.Observation, vp image.Rectangle, narrow bool) {
	_, depR, waitR, divY := g.sortieGridBounds(o, vp, narrow)
	g.sortieGrid(dst, o, depR)
	rect(dst, float32(depR.Min.X+2), float32(divY), float32(depR.Dx()-4), 1, goldDim)
	g.sortieWaitGrid(dst, o, waitR)
}

// drawSortieManageLeft renders the left roster column (landscape) or top 1-row paired strip (portrait) on Page 1.
func (g *Game) drawSortieManageLeft(dst *ebiten.Image, o core.Observation, vp image.Rectangle, narrow bool) {
	if narrow {
		roster := g.sortieOrderedRoster(o)
		stripR := image.Rect(vp.Min.X, vp.Min.Y, vp.Max.X, vp.Min.Y+sortiePortraitStripH-4)
		g.sortieManageStrip(dst, o, roster, stripR)
		return
	}
	listW := sortieListWidth(vp.Dx())
	listR := image.Rect(vp.Min.X, vp.Min.Y, vp.Min.X+listW-6, vp.Max.Y)
	g.sortieManageRoster(dst, o, listR)
}

// drawSortieDetailDrawer renders the tucked/peeking detail drawer that slides in via math.Sin(0..90°).
//   - At pos=0 (편성): the left edge (landscape) or top edge (portrait) peeks into vp so the player sees the
//     stored detail panel and clicks anywhere on the peeking edge to pull it open.
//   - At pos=1 (관리): the drawer sits fully open; its attached edge lip flips direction to tuck it back into 편성.
func (g *Game) drawSortieDetailDrawer(dst *ebiten.Image, o core.Observation, vp image.Rectangle, narrow bool, pos float64, interactive bool) []action {
	p := &g.party
	of := g.officer(o, g.selected)
	st := g.S.Data.Stages[o.Stage]
	cnt := fmt.Sprintf("%d/%d", g.sortieCount(o, o.Deployment), st.Max)

	var drawerR, lipR, detailR image.Rectangle
	if !narrow {
		listW := sortieListWidth(vp.Dx())
		openW := vp.Dx() - listW
		closedX := vp.Max.X - sortieDrawerPeekW
		openX := vp.Min.X + listW
		dx := int(math.Round(float64(closedX) + float64(openX-closedX)*pos))
		drawerR = image.Rect(dx, vp.Min.Y, dx+openW, vp.Max.Y)
		lipR = image.Rect(drawerR.Min.X, drawerR.Min.Y, drawerR.Min.X+sortieDrawerLipW, drawerR.Max.Y)
		detailR = image.Rect(lipR.Max.X+10, drawerR.Min.Y, drawerR.Max.X-2, drawerR.Max.Y)
	} else {
		openH := vp.Dy() - sortiePortraitStripH
		closedY := vp.Max.Y - sortieDrawerPeekH
		openY := vp.Min.Y + sortiePortraitStripH
		dy := int(math.Round(float64(closedY) + float64(openY-closedY)*pos))
		drawerR = image.Rect(vp.Min.X, dy, vp.Max.X, dy+openH)
		lipR = image.Rect(drawerR.Min.X, drawerR.Min.Y, drawerR.Max.X, drawerR.Min.Y+sortieDrawerLipH)
		detailR = image.Rect(drawerR.Min.X, lipR.Max.Y+6, drawerR.Max.X, drawerR.Max.Y)
	}

	cdst := clipped(dst, vp)
	// Subtle drop shadow along the drawer's leading edge so it visibly floats above the grid/roster.
	if !narrow {
		for i := 1; i <= 6; i++ {
			a := uint8(90 * (7 - i) / 6)
			rect(cdst, float32(drawerR.Min.X-i), float32(drawerR.Min.Y), 1, float32(drawerR.Dy()), color.NRGBA{A: a})
		}
	} else {
		for i := 1; i <= 6; i++ {
			a := uint8(90 * (7 - i) / 6)
			rect(cdst, float32(drawerR.Min.X), float32(drawerR.Min.Y-i), float32(drawerR.Dx()), 1, color.NRGBA{A: a})
		}
	}
	// Drawer solid background backing
	rect(cdst, float32(drawerR.Min.X), float32(drawerR.Min.Y), float32(drawerR.Dx()), float32(drawerR.Dy()), uiTheme.WindowBg)

	// Draw actual detail panel inside drawerR (suppressing buttons/wheels when tucked or mid-morph)
	var acts []action
	if of != nil {
		p.sortieManageTab = min(max(p.sortieManageTab, 0), len(sortieManageTabs)-1)
		if interactive {
			acts = g.sortieManageDetail(cdst, o, of, detailR)
		} else {
			savedBtns, savedWheels := len(g.buttons), len(g.wheelAreas)
			g.sortieManageDetail(cdst, o, of, detailR)
			g.buttons = g.buttons[:savedBtns]
			g.wheelAreas = g.wheelAreas[:savedWheels]
		}
	}

	// When tucked (pos < 0.35), tint the peeking detail slice so it clearly reads as a tucked-away panel.
	if peekShade := clamp01(1 - pos/0.35); peekShade > 0.01 {
		peekSlice := detailR.Intersect(vp)
		if !peekSlice.Empty() {
			rect(cdst, float32(peekSlice.Min.X), float32(peekSlice.Min.Y), float32(peekSlice.Dx()), float32(peekSlice.Dy()), scaleAlpha(color.NRGBA{R: 16, G: 12, B: 9, A: 115}, peekShade))
		}
	}

	// Draw the attached drawer lip (grip handle + vector chevron + label)
	isOpen := pos >= 0.5
	if !narrow {
		g.drawSortieDrawerLipVertical(cdst, lipR, isOpen, cnt)
	} else {
		g.drawSortieDrawerLipHorizontal(cdst, lipR, isOpen, cnt)
	}

	// Register click target cleanly without overlaps:
	//   - Page 0 (tucked): entire visible peeking drawer (lip + peeking slice) opens Page 1 ("관리 화면").
	//   - Page 1 (open):   the attached lip tucks the drawer back to Page 0 ("편성 화면").
	if !interactive && pos <= 0.001 {
		hit := drawerR.Intersect(vp)
		if !hit.Empty() {
			g.addButton(hit, "관리 화면", func() { g.setSortiePage(1) })
		}
	} else if interactive {
		hit := lipR.Intersect(vp)
		if !hit.Empty() {
			g.addButton(hit, "편성 화면", func() { g.setSortiePage(0) })
		}
	}
	return acts
}

// drawSortieDrawerLipVertical draws the vertical grip strip attached to the left edge of the landscape detail drawer.
//   - Closed (isOpen=false): points left (<) to pull management open ("관리").
//   - Open   (isOpen=true):  points right (>) to tuck the drawer back ("편성" + count).
func (g *Game) drawSortieDrawerLipVertical(dst *ebiten.Image, r image.Rectangle, isOpen bool, sub string) {
	hov := g.overlay() == "" && len(g.modals) == 0 && !touchUI && hovered(r)
	bg := uiTheme.BtnBg
	if hov {
		bg = uiTheme.BtnHover
	}
	rect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), bg)
	// Bright gold leading border on the left edge + subtle divider on the right edge
	rect(dst, float32(r.Min.X), float32(r.Min.Y), 2, float32(r.Dy()), gold)
	rect(dst, float32(r.Max.X-1), float32(r.Min.Y), 1, float32(r.Dy()), goldDim)

	px := float32(drawPx)
	cx := float32(r.Min.X+r.Dx()/2)*px + float32(drawOX)
	midY := float32(r.Min.Y+r.Dy()/2)*px + float32(drawOY)
	arm := 5 * px
	// Vector chevron: left when closed (pull left to open), right when open (push right to close)
	dir := float32(-1)
	if isOpen {
		dir = 1
	}
	cy := midY - 36*px
	vector.StrokeLine(dst, cx-dir*arm/2, cy-arm, cx+dir*arm/2, cy, 2.2*px, gold, true)
	vector.StrokeLine(dst, cx+dir*arm/2, cy, cx-dir*arm/2, cy+arm, 2.2*px, gold, true)

	// Three tactile grip dots
	for i := -1; i <= 1; i++ {
		fillCircle(dst, float32(r.Min.X+r.Dx()/2), float32(r.Min.Y+r.Dy()/2-18+i*5), 1.6, goldDim)
	}

	label := "관리"
	if isOpen {
		label = "편성"
	}
	runes := []rune(label)
	startY := float64(r.Min.Y + r.Dy()/2 - 4)
	for i, ch := range runes {
		s := string(ch)
		g.label(dst, s, float64(r.Min.X+r.Dx()/2)-g.width(s, 13)/2, startY+float64(i)*18, 13, gold)
	}
	if isOpen && sub != "" {
		g.label(dst, sub, float64(r.Min.X+r.Dx()/2)-g.width(sub, 11)/2, startY+float64(len(runes))*18+6, 11, muted)
	}
}

// drawSortieDrawerLipHorizontal draws the horizontal grip strip attached to the top edge of the portrait detail drawer.
//   - Closed (isOpen=false): points up (^) to pull management open ("상세 관리 열기").
//   - Open   (isOpen=true):  points down (v) to tuck the drawer back ("편성으로 접기").
func (g *Game) drawSortieDrawerLipHorizontal(dst *ebiten.Image, r image.Rectangle, isOpen bool, sub string) {
	hov := g.overlay() == "" && len(g.modals) == 0 && !touchUI && hovered(r)
	bg := uiTheme.BtnBg
	if hov {
		bg = uiTheme.BtnHover
	}
	rect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), bg)
	rect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), 2, gold)
	rect(dst, float32(r.Min.X), float32(r.Max.Y-1), float32(r.Dx()), 1, goldDim)

	label := "상세 관리 열기"
	if isOpen {
		label = fmt.Sprintf("편성으로 접기 (%s)", sub)
	}
	tw := g.width(label, 13)
	textX := float64(r.Min.X+r.Dx()/2) - tw/2 + 10
	textY := float64(r.Min.Y) + (float64(r.Dy())-13*1.45)/2
	g.label(dst, label, textX, textY, 13, gold)

	// Vector up/down chevron left of the label
	px := float32(drawPx)
	cx := float32(textX-14)*px + float32(drawOX)
	cy := float32(r.Min.Y+r.Dy()/2)*px + float32(drawOY)
	arm := 5 * px
	dir := float32(-1) // up
	if isOpen {
		dir = 1 // down
	}
	vector.StrokeLine(dst, cx-arm, cy-dir*arm/2, cx, cy+dir*arm/2, 2.2*px, gold, true)
	vector.StrokeLine(dst, cx, cy+dir*arm/2, cx+arm, cy-dir*arm/2, 2.2*px, gold, true)
}

// sortieTabs are the tabs of the picked officer in the sortie preparation: the officers' window's and 부관.
var sortieTabs = officerManagementTabs

// sortieRow is an officer's row: the state pill (출전, 필수, 부관 over whom, 대기), pressed to send out or call
// back, then the officer as in the officers' list, the missing gear after the class.
func (g *Game) sortieRow(dst *ebiten.Image, o core.Observation, rr image.Rectangle, id string) {
	of := g.officer(o, id)
	if of == nil {
		return
	}
	picked := id == g.selected
	lead := g.servedBy(o, id)
	label, body, rim, fg := "대기", color.NRGBA{}, color.NRGBA{R: 90, G: 70, B: 48, A: 255}, faintInk
	switch {
	case lead != "":
		label, body, rim, fg = "부관", pillDep, depRim, depInk
	case slices.Contains(o.Deployment, id):
		label, body, rim, fg = "출전", pillOut, gold, gold
		if g.sortieReserve(o, id) {
			label = "이벤트 출전"
		} else if g.sortieLocked(id) {
			label = "필수"
		}
	}
	// the officer's lines right of the state pill
	pill := image.Rect(rr.Min.X+10, rr.Min.Y+(listRowH-40)/2, rr.Min.X+10+sortiePillW, rr.Min.Y+(listRowH+40)/2)
	row := rr
	row.Min.X = pill.Max.X - 2
	g.officerGround(dst, o, rr, id, picked)
	note, noteC := fmt.Sprintf("특성치 %d", of.Points), muted
	if g.hasAffordable(*of) {
		noteC = good
	}
	if g.sortieReserve(o, id) && lead == "" {
		note, noteC = "이벤트 출전 · 전투 중 합류", gold
	}
	classEnd := g.officerLines(dst, o, row, *of, true, note, noteC)
	if lead == "" { // a deputy wears nothing
		g.missingGear(dst, of.Class, of.Equipment, classEnd+6, float64(row.Min.Y+28))
	}
	if body.A > 0 {
		rect(dst, float32(pill.Min.X), float32(pill.Min.Y), float32(pill.Dx()), float32(pill.Dy()), body)
	}
	strokeRect(dst, float32(pill.Min.X)+.5, float32(pill.Min.Y)+.5, float32(pill.Dx()-1), float32(pill.Dy()-1), 1, rim)
	cx := float64(pill.Min.X+pill.Max.X) / 2
	if lead != "" { // 부관 over whom it serves
		who := ellipsis(g, g.name(lead), 12, pill.Dx()-8)
		g.label(dst, label, cx-g.width(label, 13)/2, float64(pill.Min.Y+2), 13, fg)
		g.label(dst, who, cx-g.width(who, 12)/2, float64(pill.Min.Y+21), 12, fg)
	} else if first, second, two := strings.Cut(label, " "); two { // 이벤트 출전 in two lines
		g.label(dst, first, cx-g.width(first, 13)/2, float64(pill.Min.Y+2), 13, fg)
		g.label(dst, second, cx-g.width(second, 13)/2, float64(pill.Min.Y+21), 13, fg)
	} else {
		g.label(dst, label, cx-g.width(label, 13)/2, float64(pill.Min.Y)+(40-13*1.45)/2, 13, fg)
	}
	tag := label
	if lead != "" {
		tag = "부관 · " + g.name(lead)
	}
	g.addButton(image.Rect(rr.Min.X, rr.Min.Y, pill.Max.X+6, rr.Max.Y), tag, func() { g.togglePrep(id) })
}

// sortiePillW is how wide the state pill of a sortie row is.
const sortiePillW = 64

// sortieShake records a horizontal denial shake on officer id's card.
func (g *Game) sortieShake(id string) {
	if g.party.sortieMotion == nil {
		g.party.sortieMotion = make(map[string]sortieCardMotion)
	}
	m := g.party.sortieMotion[id]
	m.shakeAt = g.uiSeconds
	g.party.sortieMotion[id] = m
}

// snapshotSortieCards freezes every tracked card's current position as the start of a deploy<->wait travel.
func (g *Game) snapshotSortieCards() {
	for id, m := range g.party.sortieMotion {
		if m.hasCur {
			m.fromX, m.fromY = m.curX, m.curY
			m.at = g.uiSeconds
			g.party.sortieMotion[id] = m
		}
	}
}

// togglePrep sends a waiting officer out or calls one back; locked officers, event reserves, deputies, or
// overflowing deployments trigger the refusal sound (ui-denied via bad toast) and card shake.
func (g *Game) togglePrep(id string) {
	o := g.S.View()
	g.selected = id
	if lead := g.servedBy(o, id); lead != "" {
		g.sortieShake(lead)
		g.toast(g.name(lead)+"의 부관이라 출전할 수 없습니다", bad)
		return
	}
	if g.sortieReserve(o, id) {
		g.sortieShake(id)
		g.toast("이벤트 출전: 전투 중에 합류하며 반드시 출전합니다", bad)
		return
	}
	if g.sortieLocked(id) {
		g.sortieShake(id)
		g.toast("반드시 출전합니다", bad)
		return
	}
	deploy := slices.Clone(o.Deployment)
	if i := slices.Index(deploy, id); i >= 0 {
		deploy = slices.Delete(deploy, i, i+1)
	} else if g.sortieCount(o, deploy) >= g.S.Data.Stages[o.Stage].Max {
		g.sortieShake(id)
		g.toast("출전 인원이 찼습니다", bad)
		return
	} else {
		deploy = append(deploy, id)
	}
	g.snapshotSortieCards()
	g.request(session.Request{Op: "command", Command: core.Command{Kind: "deploy", Deployment: deploy}})
}
