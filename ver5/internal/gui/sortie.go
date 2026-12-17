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

// The sortie preparation comes between a battle node and its deployment, organized as a horizontal 2-page slide:
//   - Page 0 (출전 편성 / B안): deployed portrait(+deputy) card grid on the left, waiting officers with one-click
//     출전/상세 on the right, and a right-edge handle to slide into management.
//   - Page 1 (장수 관리 전체): left-edge handle to slide back, full paired roster on the left, and the selected
//     officer's 장비/특성/부관/열전 detail on the right (docs/plan-sortie-slide-ui.md).

const (
	sortieSlideDur    = 0.26
	sortieSlideHandle = 36
)

var sortieManageTabs = []string{"장비", "특성", "부관", "열전"}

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

// sortieSlidePos returns the current eased horizontal slide position (0 = Page 0, 1 = Page 1).
func (g *Game) sortieSlidePos() float64 {
	p := &g.party
	if !p.sortieSlideInit {
		return float64(p.sortiePage)
	}
	k := phase(g.uiSeconds, p.sortieSlideAt, sortieSlideDur)
	eased := bezier(0.22, 1.0, 0.36, 1.0, k)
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

// openSortieManage selects officer id, switches to tab (if >= 0), and slides left into Page 1 (장수 관리).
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

// drawSortie draws the preparation over the battle node, filling the screen up to sheetMax.
func (g *Game) drawSortie(dst *ebiten.Image, o core.Observation) {
	w, h := sheetSize()
	x, y := (uiW-w)/2, (uiH-h)/2
	g.window(dst, image.Rect(x, y, x+w, y+h))
	g.block(image.Rect(x, y, x+w, y+h))

	p := &g.party
	if o.Node != p.sortieNode {
		p.sortieNode = o.Node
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
		g.drawSortiePage1(dst, o, vp)
	case !sliding && pos >= 0.999:
		acts = g.drawSortiePage2(dst, o, vp)
	default:
		// While sliding, clip both pages to vp and drop their buttons/wheelAreas so nothing off-screen overlaps.
		savedBtns, savedWheels := len(g.buttons), len(g.wheelAreas)
		dx := int(math.Round(pos * float64(vp.Dx())))
		cdst := clipped(dst, vp)
		g.drawSortiePage1(cdst, o, vp.Sub(image.Pt(dx, 0)))
		g.drawSortiePage2(cdst, o, vp.Add(image.Pt(vp.Dx()-dx, 0)))
		g.buttons = g.buttons[:savedBtns]
		g.wheelAreas = g.wheelAreas[:savedWheels]
	}

	// Fixed bottom footer (shared across Page 0 and Page 1)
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

// drawSortiePage1 renders Page 0 (출전 편성 / B안): deployed portrait+deputy cards on the left, waiting officers
// with one-click 출전 and 상세 on the right, and a right-edge handle to slide into Page 1 (장수 관리).
func (g *Game) drawSortiePage1(dst *ebiten.Image, o core.Observation, vp image.Rectangle) {
	if sheetNarrow(vp.Dx()) {
		// Portrait uses the top 편성/관리 switcher instead of a side handle so cards and lists get full width.
		topH := vp.Dy() * 54 / 100
		topR := image.Rect(vp.Min.X, vp.Min.Y, vp.Max.X, vp.Min.Y+topH-4)
		botR := image.Rect(vp.Min.X, vp.Min.Y+topH+4, vp.Max.X, vp.Max.Y)
		g.sortieGrid(dst, o, topR)
		rect(dst, float32(vp.Min.X), float32(vp.Min.Y+topH), float32(vp.Dx()), 1, goldDim)
		g.sortieWaitPanel(dst, o, botR)
		return
	}
	handleR := image.Rect(vp.Max.X-sortieSlideHandle, vp.Min.Y, vp.Max.X, vp.Max.Y)
	g.drawSortieSlideHandle(dst, handleR, "관리", "", true, func() { g.setSortiePage(1) })

	content := image.Rect(vp.Min.X, vp.Min.Y, handleR.Min.X-8, vp.Max.Y)
	leftW := content.Dx() * 54 / 100
	leftR := image.Rect(content.Min.X, content.Min.Y, content.Min.X+leftW-6, content.Max.Y)
	rightR := image.Rect(content.Min.X+leftW+6, content.Min.Y, content.Max.X, content.Max.Y)
	g.sortieGrid(dst, o, leftR)
	rect(dst, float32(content.Min.X+leftW), float32(content.Min.Y+4), 1, float32(content.Dy()-8), goldDim)
	g.sortieWaitPanel(dst, o, rightR)
}

// drawSortiePage2 renders Page 1 (장수 관리 전체): left-edge handle to slide back, full paired roster on the left,
// and the selected officer's 장비/특성/부관/열전 detail on the right.
func (g *Game) drawSortiePage2(dst *ebiten.Image, o core.Observation, vp image.Rectangle) []action {
	p := &g.party
	of := g.officer(o, g.selected)

	// Narrow portrait layout: full width (top 편성/관리 switcher replaces side handle), paired drag-scroll strip + detail below.
	if sheetNarrow(vp.Dx()) {
		roster := g.sortieOrderedRoster(o)
		stripH := 116
		stripR := image.Rect(vp.Min.X, vp.Min.Y, vp.Max.X, vp.Min.Y+stripH)
		g.sortieManageStrip(dst, o, roster, stripR)
		detailR := image.Rect(vp.Min.X, stripR.Max.Y+6, vp.Max.X, vp.Max.Y)
		if of == nil {
			return nil
		}
		return g.sortieManageDetail(dst, o, of, detailR)
	}

	st := g.S.Data.Stages[o.Stage]
	cnt := fmt.Sprintf("%d/%d", g.sortieCount(o, o.Deployment), st.Max)
	handleR := image.Rect(vp.Min.X, vp.Min.Y, vp.Min.X+sortieSlideHandle, vp.Max.Y)
	g.drawSortieSlideHandle(dst, handleR, "편성", cnt, false, func() { g.setSortiePage(0) })

	content := image.Rect(handleR.Max.X+8, vp.Min.Y, vp.Max.X, vp.Max.Y)
	listW := max(200, min(260, content.Dx()*28/100))
	listR := image.Rect(content.Min.X, content.Min.Y, content.Min.X+listW, content.Max.Y)
	detailR := image.Rect(listR.Max.X+12, content.Min.Y, content.Max.X, content.Max.Y)

	g.sortieManageRoster(dst, o, listR)
	rect(dst, float32(listR.Max.X+6), float32(content.Min.Y+4), 1, float32(content.Dy()-8), goldDim)
	if of == nil {
		return nil
	}
	p.sortieManageTab = min(max(p.sortieManageTab, 0), len(sortieManageTabs)-1)
	return g.sortieManageDetail(dst, o, of, detailR)
}

// drawSortieSlideHandle draws the vertical edge handle (관리 on the right of Page 0, 편성 on the left of Page 1)
// using uiTheme tokens and vector chevron strokes (never unsupported Unicode arrow glyphs).
func (g *Game) drawSortieSlideHandle(dst *ebiten.Image, r image.Rectangle, label, sub string, pointRight bool, onClick func()) {
	hov := g.overlay() == "" && len(g.modals) == 0 && !touchUI && hovered(r)
	bg := uiTheme.BtnBg
	if hov {
		bg = uiTheme.BtnHover
	}
	rect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), bg)
	strokeRect(dst, float32(r.Min.X)+.5, float32(r.Min.Y)+.5, float32(r.Dx()-1), float32(r.Dy()-1), 1, goldDim)

	// Vector chevron centered above the vertical label.
	px := float32(drawPx)
	cx := float32(r.Min.X+r.Dx()/2)*px + float32(drawOX)
	cy := float32(r.Min.Y+r.Dy()/2-28)*px + float32(drawOY)
	arm := 5 * px
	dir := float32(1)
	if !pointRight {
		dir = -1
	}
	vector.StrokeLine(dst, cx-dir*arm/2, cy-arm, cx+dir*arm/2, cy, 2*px, gold, true)
	vector.StrokeLine(dst, cx+dir*arm/2, cy, cx-dir*arm/2, cy+arm, 2*px, gold, true)

	// Stack Korean characters vertically so it fits comfortably inside the 36px strip.
	runes := []rune(label)
	startY := float64(r.Min.Y + r.Dy()/2 - 12)
	for i, ch := range runes {
		s := string(ch)
		g.label(dst, s, float64(r.Min.X+r.Dx()/2)-g.width(s, 13)/2, startY+float64(i)*18, 13, gold)
	}
	if sub != "" {
		g.label(dst, sub, float64(r.Min.X+r.Dx()/2)-g.width(sub, 11)/2, startY+float64(len(runes))*18+6, 11, muted)
	}
	tag := label + " 화면"
	g.addButton(r, tag, onClick)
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

// togglePrep sends a waiting officer out or calls one back; the lord and the stage's required officers always go,
// and a deputy cannot go while serving.
func (g *Game) togglePrep(id string) {
	o := g.S.View()
	g.selected = id
	if lead := g.servedBy(o, id); lead != "" {
		g.toast(g.name(lead)+"의 부관이라 출전할 수 없습니다", bad)
		return
	}
	if g.sortieReserve(o, id) {
		g.toast("이벤트 출전: 전투 중에 합류하며 반드시 출전합니다", muted)
		return
	}
	if g.sortieLocked(id) {
		g.toast("반드시 출전합니다", muted)
		return
	}
	deploy := slices.Clone(o.Deployment)
	if i := slices.Index(deploy, id); i >= 0 {
		deploy = slices.Delete(deploy, i, i+1)
	} else if g.sortieCount(o, deploy) >= g.S.Data.Stages[o.Stage].Max {
		g.toast("출전 인원이 찼습니다", bad)
		return
	} else {
		deploy = append(deploy, id)
	}
	g.request(session.Request{Op: "command", Command: core.Command{Kind: "deploy", Deployment: deploy}})
}
