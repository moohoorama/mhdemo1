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
	sortieJumpDur        = 0.28
	sortieShakeDur       = 0.28
	sortieDrawerRailW    = 6  // 6px 1:1 native pixel-art double-gold rail
	sortieDrawerEarW     = 26 // left-protruding bookmark ear width (landscape)
	sortieDrawerEarH     = 90
	sortieDrawerPeekW    = 46 // tucked right slice (6px rail + 40px detail preview)
	sortieDrawerRailH    = 6  // 6px 1:1 native pixel-art double-gold rail (portrait)
	sortieDrawerPEarW    = 160
	sortieDrawerPEarH    = 34 // top-protruding bookmark ear height (34+6 = 40px touch target)
	sortieDrawerPeekH    = 48 // tucked bottom slice (6px rail + 42px detail header preview)
	sortiePortraitStripH = 104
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
	return max(200, min(244, vpW*25/100))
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

	// Fixed top-right segmented page switcher: 편성 / 관리 (recessed pill style distinct from wood detail tabs below)
	swW, swH, swPad := 68, 32, 3
	hdrBot := y + 52
	if narrow {
		swW, swH, hdrBot = 74, 40+2*swPad, y+64
	}
	swRight := x + w - padX
	if !narrow {
		swRight = x + w - 14
	}
	segW := 2*swW + 2*swPad + 4
	segR := image.Rect(swRight-segW, y+10, swRight, y+10+swH)
	rect(dst, float32(segR.Min.X), float32(segR.Min.Y), float32(segR.Dx()), float32(segR.Dy()), uiTheme.WellBg)
	strokeRect(dst, float32(segR.Min.X)+.5, float32(segR.Min.Y)+.5, float32(segR.Dx()-1), float32(segR.Dy()-1), 1, uiTheme.WellRim)
	drawSeg := func(sr image.Rectangle, label string, active bool, click func()) {
		if active {
			rect(dst, float32(sr.Min.X), float32(sr.Min.Y), float32(sr.Dx()), float32(sr.Dy()), uiTheme.WaitBg)
			strokeRect(dst, float32(sr.Min.X)+.5, float32(sr.Min.Y)+.5, float32(sr.Dx()-1), float32(sr.Dy()-1), 1.5, gold)
		} else if hovered(sr) {
			rect(dst, float32(sr.Min.X), float32(sr.Min.Y), float32(sr.Dx()), float32(sr.Dy()), uiTheme.WellHover)
		}
		fg := color.Color(muted)
		if active {
			fg = gold
		}
		sz := 14.0
		g.label(dst, label, float64(sr.Min.X)+(float64(sr.Dx())-g.width(label, sz))/2, float64(sr.Min.Y)+(float64(sr.Dy())-sz*1.45)/2, sz, fg)
		g.addButton(sr, label, click)
	}
	drawSeg(image.Rect(segR.Min.X+swPad, segR.Min.Y+swPad, segR.Min.X+swPad+swW, segR.Max.Y-swPad), "편성", p.sortiePage == 0, func() { g.setSortiePage(0) })
	drawSeg(image.Rect(segR.Max.X-swPad-swW, segR.Min.Y+swPad, segR.Max.X-swPad, segR.Max.Y-swPad), "관리", p.sortiePage == 1, func() { g.setSortiePage(1) })
	rect(dst, float32(x+padX), float32(hdrBot), float32(w-2*padX), 1, goldDim)

	foot := y + h - 60
	vpBot := foot - 10
	actY := foot
	if narrow && p.sortiePage == 1 && p.sortieManageTab == 1 {
		actY = foot - touchH - 12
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

	// Horizontal divider separating page content from the global footer bar
	rect(dst, float32(x+padX), float32(foot-6), float32(w-2*padX), 1, goldDim)

	// Fixed bottom footer (shared across 편성 and 관리) with semantic color roles so neighboring buttons cannot be confused.
	btnW := 88
	startLabel := "출진 ›"
	if narrow {
		btnW = 74
		startLabel = "출진"
	}
	g.roleBtn(dst, image.Rect(x+padX, foot, x+padX+btnW, foot+touchH), "목표", "목표", "info", g.openObjective)
	g.roleBtn(dst, image.Rect(x+padX+btnW+8, foot, x+padX+2*btnW+8, foot+touchH), "메뉴", "메뉴", "cancel", func() { g.openOverlay("menu") })
	right := x + w - padX
	if !narrow {
		right = x + w - 16
	}
	startW := max(96, int(g.width(startLabel, 15))+36)
	startR := image.Rect(right-startW, foot, right, foot+touchH)
	g.roleBtnStyled(dst, startR, startLabel, startLabel, "atk", true, g.startSortie)

	const launchGap = 20
	rect(dst, float32(startR.Min.X-launchGap/2), float32(foot+8), 1, float32(touchH-16), goldDim)

	belongingsW := max(96, int(g.width("소지품", 15))+36)
	belongingsR := image.Rect(startR.Min.X-launchGap-belongingsW, foot, startR.Min.X-launchGap, foot+touchH)
	g.roleBtn(dst, belongingsR, "소지품", "소지품", "info", func() { // the seals can be used before the battle too
		p.items, p.table, p.insu = true, false, insuState{}
		g.openOverlay("party")
	})

	if len(acts) > 0 {
		if actY != foot {
			g.actionRow(dst, right, actY, acts...)
		} else {
			rect(dst, float32(belongingsR.Min.X-closeGap/2), float32(foot+8), 1, float32(touchH-16), goldDim)
			g.actionRow(dst, belongingsR.Min.X-closeGap, foot, acts...)
		}
	}
	if _, ok := g.promoteGuide(); ok && g.overlay() == "" {
		g.promoteRim(dst, belongingsR)
	}
	if g.overlay() == "" && g.deputyInfo.id != "" {
		g.chipWindow(dst, "sortie:deputy-info", g.deputyInfo, func() { g.deputyInfo = equipChip{} })
	}
}

// sortieGridBounds splits the left/top area of Page 0 into the deployed grid (top) and waiting grid (bottom).
func (g *Game) sortieGridBounds(o core.Observation, vp image.Rectangle, narrow bool) (gridPane, depR, waitR image.Rectangle, divY int) {
	if narrow {
		gridPane = image.Rect(vp.Min.X, vp.Min.Y, vp.Max.X, vp.Max.Y-sortieDrawerPeekH-sortieDrawerPEarH-6)
	} else {
		gridPane = image.Rect(vp.Min.X, vp.Min.Y, vp.Max.X-sortieDrawerPeekW-sortieDrawerEarW-6, vp.Max.Y)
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

// drawSortieDetailDrawer renders the tucked/peeking detail drawer with the pixel-art C-style
// slim double-gold rail and protruding bookmark ear sliding via math.Sin(0..90°).
func (g *Game) drawSortieDetailDrawer(dst *ebiten.Image, o core.Observation, vp image.Rectangle, narrow bool, pos float64, interactive bool) []action {
	p := &g.party
	of := g.officer(o, g.selected)
	st := g.S.Data.Stages[o.Stage]
	cnt := fmt.Sprintf("%d/%d", g.sortieCount(o, o.Deployment), st.Max)

	var drawerR, detailR, earR image.Rectangle
	var railX, railY, earY0, earY1, earX0, earX1 int
	if !narrow {
		listW := sortieListWidth(vp.Dx())
		openX := vp.Min.X + listW + sortieDrawerEarW + 4
		openW := vp.Max.X - openX
		closedX := vp.Max.X - sortieDrawerPeekW
		railX = int(math.Round(float64(closedX) + float64(openX-closedX)*pos))
		drawerR = image.Rect(railX, vp.Min.Y, railX+openW, vp.Max.Y)
		detailR = image.Rect(railX+sortieDrawerRailW+10, vp.Min.Y, drawerR.Max.X-2, vp.Max.Y)
		earY0 = vp.Min.Y + (vp.Dy()-sortieDrawerEarH)/2
		earY1 = earY0 + sortieDrawerEarH
		earR = image.Rect(railX-sortieDrawerEarW, earY0, railX+sortieDrawerRailW, earY1)
	} else {
		openY := vp.Min.Y + sortiePortraitStripH + sortieDrawerPEarH + 2
		openH := vp.Max.Y - openY
		closedY := vp.Max.Y - sortieDrawerPeekH
		railY = int(math.Round(float64(closedY) + float64(openY-closedY)*pos))
		drawerR = image.Rect(vp.Min.X, railY, vp.Max.X, railY+openH)
		detailR = image.Rect(vp.Min.X, railY+sortieDrawerRailH+6, vp.Max.X, drawerR.Max.Y)
		earX0 = vp.Min.X + (vp.Dx()-sortieDrawerPEarW)/2
		earX1 = earX0 + sortieDrawerPEarW
		earR = image.Rect(earX0, railY-sortieDrawerPEarH, earX1, railY+sortieDrawerRailH)
	}

	cdst := clipped(dst, vp)
	// Subtle drop shadow along the drawer's leading edge and around the protruding bookmark ear.
	if !narrow {
		for i := 1; i <= 5; i++ {
			a := uint8(85 * (6 - i) / 5)
			if earY0 > vp.Min.Y {
				rect(cdst, float32(railX-i), float32(vp.Min.Y), 1, float32(earY0-vp.Min.Y), color.NRGBA{A: a})
			}
			if vp.Max.Y > earY1 {
				rect(cdst, float32(railX-i), float32(earY1), 1, float32(vp.Max.Y-earY1), color.NRGBA{A: a})
			}
			rect(cdst, float32(earR.Min.X-i), float32(earY0+4), 1, float32(earY1-earY0-8), color.NRGBA{A: a})
		}
		rect(cdst, float32(railX+sortieDrawerRailW/2), float32(drawerR.Min.Y), float32(drawerR.Dx()-sortieDrawerRailW/2), float32(drawerR.Dy()), uiTheme.WindowBg)
	} else {
		for i := 1; i <= 5; i++ {
			a := uint8(85 * (6 - i) / 5)
			if earX0 > vp.Min.X {
				rect(cdst, float32(vp.Min.X), float32(railY-i), float32(earX0-vp.Min.X), 1, color.NRGBA{A: a})
			}
			if vp.Max.X > earX1 {
				rect(cdst, float32(earX1), float32(railY-i), float32(vp.Max.X-earX1), 1, color.NRGBA{A: a})
			}
			rect(cdst, float32(earX0+4), float32(earR.Min.Y-i), float32(earX1-earX0-8), 1, color.NRGBA{A: a})
		}
		rect(cdst, float32(drawerR.Min.X), float32(railY+sortieDrawerRailH/2), float32(drawerR.Dx()), float32(drawerR.Dy()-sortieDrawerRailH/2), uiTheme.WindowBg)
	}

	// Draw actual detail panel inside drawerR (suppressing buttons/wheels when tucked or mid-morph).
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

	// Draw the pixel-art slim double-gold rail and protruding bookmark ear.
	isOpen := pos >= 0.5
	idle := g.overlay() == "" && len(g.modals) == 0 && !touchUI
	hov := idle && (hovered(earR) || (!isOpen && hovered(drawerR.Intersect(vp))))
	if !narrow {
		g.drawSortieBookmarkVertical(cdst, railX, vp.Min.Y, vp.Max.Y, earY0, earY1, isOpen, cnt, hov)
	} else {
		g.drawSortieBookmarkHorizontal(cdst, vp.Min.X, vp.Max.X, railY, earX0, earX1, isOpen, cnt, hov)
	}

	// Register non-overlapping click targets:
	//   - Page 0 (tucked): bookmark ear is "관리 화면" + peeking detail slice opens management.
	//   - Page 1 (open):   bookmark ear is "편성 화면" + rail segments tuck the drawer back.
	if !interactive && pos <= 0.001 {
		if !narrow {
			if hit := image.Rect(earR.Min.X, earY0, railX, earY1).Intersect(vp); !hit.Empty() {
				g.addButton(hit, "관리 화면", func() { g.setSortiePage(1) })
			}
			if hit := image.Rect(railX, vp.Min.Y, vp.Max.X, vp.Max.Y).Intersect(vp); !hit.Empty() {
				g.addButton(hit, "", func() { g.setSortiePage(1) })
			}
		} else {
			if hit := earR.Intersect(vp); !hit.Empty() {
				g.addButton(hit, "관리 화면", func() { g.setSortiePage(1) })
			}
			if hit := image.Rect(vp.Min.X, railY+sortieDrawerRailH, vp.Max.X, vp.Max.Y).Intersect(vp); !hit.Empty() {
				g.addButton(hit, "", func() { g.setSortiePage(1) })
			}
		}
	} else if interactive {
		if hit := earR.Intersect(vp); !hit.Empty() {
			g.addButton(hit, "편성 화면", func() { g.setSortiePage(0) })
		}
		if !narrow {
			if hit := image.Rect(railX, vp.Min.Y, railX+sortieDrawerRailW, earY0).Intersect(vp); !hit.Empty() {
				g.addButton(hit, "", func() { g.setSortiePage(0) })
			}
			if hit := image.Rect(railX, earY1, railX+sortieDrawerRailW, vp.Max.Y).Intersect(vp); !hit.Empty() {
				g.addButton(hit, "", func() { g.setSortiePage(0) })
			}
		} else {
			if hit := image.Rect(vp.Min.X, railY, earX0, railY+sortieDrawerRailH).Intersect(vp); !hit.Empty() {
				g.addButton(hit, "", func() { g.setSortiePage(0) })
			}
			if hit := image.Rect(earX1, railY, vp.Max.X, railY+sortieDrawerRailH).Intersect(vp); !hit.Empty() {
				g.addButton(hit, "", func() { g.setSortiePage(0) })
			}
		}
	}
	return acts
}

// drawSortieBookmarkVertical draws the pixel-art vertical double-gold rail and left-protruding bookmark ear.
func (g *Game) drawSortieBookmarkVertical(dst *ebiten.Image, railX, y0, y1, earY0, earY1 int, isOpen bool, sub string, hover bool) {
	if g.assets != nil && g.assets.DrawerTab != nil {
		g.assets.DrawerTab.drawVerticalRailAndEar(dst, railX, y0, y1, sortieDrawerEarW, earY0, earY1, hover)
	} else {
		rect(dst, float32(railX), float32(y0), float32(sortieDrawerRailW), float32(y1-y0), goldDim)
		rect(dst, float32(railX-sortieDrawerEarW), float32(earY0), float32(sortieDrawerEarW+sortieDrawerRailW), float32(earY1-earY0), uiTheme.BtnBg)
	}

	cx := railX - sortieDrawerEarW/2 + 2
	arrowDir := "left"
	label := "관리"
	if isOpen {
		arrowDir = "right"
		label = "편성"
	}
	if g.assets != nil && g.assets.DrawerTab != nil {
		g.assets.DrawerTab.drawArrow(dst, arrowDir, cx, earY0+18, hover)
	} else {
		px := float32(drawPx)
		vx := float32(cx)*px + float32(drawOX)
		vy := float32(earY0+18)*px + float32(drawOY)
		dir := float32(-1)
		if isOpen {
			dir = 1
		}
		vector.StrokeLine(dst, vx-dir*3*px, vy-5*px, vx+dir*3*px, vy, 2*px, gold, true)
		vector.StrokeLine(dst, vx+dir*3*px, vy, vx-dir*3*px, vy+5*px, 2*px, gold, true)
	}

	runes := []rune(label)
	startY := float64(earY0 + 31)
	if !isOpen {
		startY = float64(earY0 + 35)
	}
	for i, ch := range runes {
		s := string(ch)
		g.label(dst, s, float64(cx)-g.width(s, 13)/2, startY+float64(i)*18, 13, gold)
	}
	if isOpen && sub != "" {
		g.label(dst, sub, float64(cx)-g.width(sub, 10)/2, startY+float64(len(runes))*18+2, 10, muted)
	}
}

// drawSortieBookmarkHorizontal draws the pixel-art horizontal double-gold rail and top-protruding bookmark ear.
func (g *Game) drawSortieBookmarkHorizontal(dst *ebiten.Image, x0, x1, railY, earX0, earX1 int, isOpen bool, sub string, hover bool) {
	if g.assets != nil && g.assets.DrawerTab != nil {
		g.assets.DrawerTab.drawHorizontalRailAndEar(dst, x0, x1, railY, sortieDrawerPEarH, earX0, earX1, hover)
	} else {
		rect(dst, float32(x0), float32(railY), float32(x1-x0), float32(sortieDrawerRailH), goldDim)
		rect(dst, float32(earX0), float32(railY-sortieDrawerPEarH), float32(earX1-earX0), float32(sortieDrawerPEarH+sortieDrawerRailH), uiTheme.BtnBg)
	}

	label := "상세 관리 열기"
	arrowDir := "up"
	if isOpen {
		label = fmt.Sprintf("편성 접기 (%s)", sub)
		arrowDir = "down"
	}
	tw := g.width(label, 12.5)
	midX := float64(earX0+earX1) / 2
	midY := railY - sortieDrawerPEarH/2 + 2
	textX := midX - tw/2 + 10
	textY := float64(midY) - 12.5*1.45/2
	g.label(dst, label, textX, textY, 12.5, gold)

	if g.assets != nil && g.assets.DrawerTab != nil {
		g.assets.DrawerTab.drawArrow(dst, arrowDir, int(textX)-14, midY, hover)
	}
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
