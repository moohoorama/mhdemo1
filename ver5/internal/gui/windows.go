package gui

import (
	"fmt"
	"image"
	"image/color"
	"math"
	mathrand "math/rand/v2"
	"slices"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"srpg/internal/content"
	"srpg/internal/core"
	"srpg/internal/session"
	"srpg/internal/sprite"
	"srpg/internal/storage"
)

var overlayTitles = map[string]string{"menu": "메뉴", "save": "저장", "load": "불러오기", "settings": "설정",
	"confirm": "확인", "notice": "안내", "learn_confirm": "특성 배우기 확인", "equipment": "장비", "deputy": "부관 임명", "roster": "병력일람", "shop": "상점", "party": "관리", "unit": "부대", "waypoints": "장면 이동", "chronicle": "지난 이야기", "difficulty": "난이도",
	"seed_place": "시드 위치 선택", "seed_adj": "시드 형용사 선택", "seed_officer": "시드 장수 선택", "cloud_login": "클라우드 저장", "bug_report": "버그 리포팅", "title_intro": "타이틀 배경"}

func (g *Game) popupPending() bool {
	return len(g.overlays) > 0 || len(g.modals) > 0 || len(g.learn) > 0 ||
		(g.S.Screen == "playing" && len(g.S.View().Learners) > 0)
}

// overlay is the top window, the one that takes the input; "" when none is open.
func (g *Game) overlay() string {
	if len(g.overlays) == 0 {
		return ""
	}
	return g.overlays[len(g.overlays)-1]
}

// openOverlay opens a window over the open ones; closing it shows the one beneath again.
func (g *Game) openOverlay(name string) bool {
	if name == "bug_report" {
		if g.overlay() == "bug_report" {
			return false
		}
	} else if len(g.overlays) == 0 && g.popupPending() {
		// While an AI/event replay is busy, queued level-up modals and learners are not shown yet;
		// allow opening menu/roster/etc. unless a modal is actually on screen.
		modalVisible := len(g.modals) > 0 && (!g.busy() || g.briefed())
		if !g.busy() || modalVisible {
			return false
		}
	}
	g.stopCampaignAuto()
	g.overlays = append(g.overlays, name)
	g.page = 0
	if name == "equipment" {
		g.equip = equipState{}
	}
	if name == "deputy" {
		g.deputyFresh()
	}
	if name == "party" {
		g.party.detail = false
	}
	g.autoplay = false
	if name == "save" || name == "load" {
		g.openSaves(name)
	}
	if name == "chronicle" {
		g.openChronicle()
	}
	return true
}

// closeOverlay closes the top window.
func (g *Game) closeOverlay() {
	g.stopCampaignAuto()
	if len(g.overlays) > 0 {
		if !g.accepting {
			g.sfx("close")
		}
		g.overlays = g.overlays[:len(g.overlays)-1]
	}
}

// closeOverlays closes every window.
func (g *Game) closeOverlays() {
	if len(g.overlays) > 0 && !g.accepting {
		g.sfx("close")
	}
	g.overlays = nil
}

// acceptConfirmation lets the approved action sound; window cleanup is silent, with ok as the fallback.
func (g *Game) acceptConfirmation() {
	if g.overlay() != "confirm" {
		return
	}
	before, previous := g.sfxCalls, g.accepting
	g.accepting = true
	defer func() { g.accepting = previous }()
	f := g.answer
	g.closeOverlay()
	if f != nil {
		f()
	}
	g.sfxUnless(before, "ok")
}

// ask opens a confirmation window; ok runs on 확인.
func (g *Game) ask(message string, ok func()) { g.askWith(message, "확인", "취소", ok) }

// askWith is ask with its own button labels; ok runs on yes.
func (g *Game) askWith(message, yes, no string, ok func()) bool {
	if !g.openOverlay("confirm") {
		return false
	}
	g.confirmScroll = tableList{}
	g.question, g.yes, g.no, g.answer, g.confirmTitle = message, yes, no, ok, "확인"
	return true
}

// learnConfirm holds the duplicate-trait confirmation shown when a leader tries to learn a non-stacking trait their
// deputy already holds.
type learnConfirm struct {
	actor, deputy, trait string
	cost, points         int
}

func (g *Game) askLearnConfirm(actor, deputy, trait string, cost, points int) {
	g.learnAsk = learnConfirm{actor: actor, deputy: deputy, trait: trait, cost: cost, points: points}
	g.openOverlay("learn_confirm")
}

// modal is a window shown after a replay, closed with a click.
type modal struct {
	kind         string // objective, levelup, promotion, trait, acquire
	manual       bool   // an objective opened from the panel rather than at the battle's start
	level        levelUp
	promo        promotionUp
	trait        string
	traitPreview string    // optional clicked stage preview on touch screens
	gains        []gain    // acquire: the cards
	piece        string    // acquire: the card whose window is open
	chip         equipChip // acquire: the trait open over that window
	heard        bool      // acquire: its sound has played, with the first card
	t            float64
	scroll       tableList // objective: vertical scroll when rows exceed tight screen height
}

type levelUp struct {
	id            string
	from, to      int
	before, after core.Stats
	progress      float64
}

// promotionUp is what the promotion window shows: who, the class left and the one taken, the looks of
// both and the stats before and after.
type promotionUp struct {
	cmd           core.Command // a seal's preview: the command that makes this class
	id, from, to  string
	old, new      *sprite.Art
	before, after core.Stats
}

// drawOverlay draws the open windows bottom first, each dimming the ones beneath; only the top
// one takes clicks and shows the cursor's hover.
func (g *Game) drawOverlay(dst *ebiten.Image) {
	cursor := cursorPos
	defer func() { cursorPos = cursor }()
	for i, name := range g.overlays {
		g.buttons, g.blocks, g.wheelAreas = nil, nil, nil
		cursorPos = cursor
		if i < len(g.overlays)-1 {
			cursorPos = func() (int, int) { return -1000, -1000 }
		}
		g.drawWindow(dst, name)
	}
}

func (g *Game) drawWindow(dst *ebiten.Image, name string) {
	w, h := 560, 440
	switch name {
	case "confirm":
		w, h, _, _, _ = g.confirmRenderLayout(g.question, uiW, safeHeight())
	case "learn_confirm":
		w, h = min(540, uiW-32), 296
	case "save":
		w, h = saveW, saveH-46
	case "load":
		w, h = saveW, saveH
	case "equipment":
		w, h = 760, 80+3*(equipCardH+14)+10
	case "deputy":
		w, h = deputyW, deputyH
	case "settings":
		w, h = 640, 668+64
		if touchUI {
			h += 64
		}
		if g.Debug {
			h += 192
			if g.S.Engine != nil {
				h += 64
			}
		}
	case "roster":
		w, h = uiW-100, safeHeight()-90
	case "shop":
		w, h = 880, 720
	case "party":
		w, h = 1100, 720
	case "waypoints":
		w, h = waypointW, waypointH
	case "chronicle":
		w, h = chronicleW, chronicleH
	case "menu":
		h += 54
	case "difficulty":
		w, h = 680, 84+len(g.difficulties())*difficultyRowH+136
	case "seed_place":
		w, h = seedPlaceW, seedPlaceH
	case "seed_adj":
		w, h = seedAdjW, seedAdjH
	case "seed_officer":
		w, h = seedOfficerW, seedOfficerH
	case "cloud_login":
		w, h = 560, 476
	case "bug_report":
		w, h = 560, 380
	case "title_intro":
		w, h = g.titleIntroWindowSize()
	case "notice":
		w = 560
		if uiW < sheetNarrowW+16 {
			w = min(w, uiW-40)
		}
		lines := g.noticeLines(w - 64)
		h = min(safeHeight()-60, max(190, 48+len(lines)*24+74))
	}
	// the window in a frame with room for its title plate and shadow; a sheet has no plate
	pad, strip := 40, closeStrip
	switch {
	case sheetWindows[name]:
		w, h = sheetSize()
		pad, strip = 16, 0
	case name == "confirm", name == "notice", name == "learn_confirm", name == "bug_report":
		strip = 0
	}
	if uiW < sheetNarrowW+16 && !sheetWindows[name] { // a phone held upright: the window as wide as the screen
		w = min(w, uiW-pad)
		if name == "waypoints" || name == "chronicle" {
			h = safeHeight() - pad - strip - 8
		}
		if name == "roster" {
			w = uiW - pad
		}
	}
	if name == "settings" {
		for _, r := range g.settingsRows(g.settingsSetter()) {
			if r.opts != nil {
				h += (g.choiceLines(w-64, r.opts) - 1) * choiceLineH
			}
		}
	}
	dimAlpha := uint8(150)
	if name == "title_intro" {
		dimAlpha = 90
	}
	g.popup(dst, "overlay:"+name, dimAlpha, w+pad, h+strip+pad, image.Rect(0, 0, w+pad, h+strip+pad), func(dst *ebiten.Image) { g.overlayWindow(dst, name, w, h, strip) })
	if name == "equipment" && g.equip.info.id != "" {
		g.drawEquipInfo(dst)
	}
	if name == "party" && len(g.party.insu.preview) > 0 {
		g.drawInsuPreview(dst)
	}
	if name == "shop" && g.shopView.info.id != "" {
		g.chipWindow(dst, "overlay:shop-info", g.shopView.info, func() { g.shopView.info = equipChip{} })
	}
	partyDeputy := name == "party" && !g.party.items && !g.party.table && g.party.tab == 3
	if (name == "deputy" || partyDeputy) && g.deputyInfo.id != "" {
		g.chipWindow(dst, "overlay:deputy-info", g.deputyInfo, func() { g.deputyInfo = equipChip{} })
	}
}

// closeStrip is the row under an older window's content that holds 닫기 at the bottom right.
const closeStrip = touchH + 16

// overlayWindow draws a window: its frame (strip px taller than the content, for 닫기 and the actions the content
// put in overlayActs), the content in w×h and the close row.
func (g *Game) overlayWindow(dst *ebiten.Image, name string, w, h, strip int) {
	x, y := uiW/2-w/2, uiH/2-(h+strip)/2
	r := image.Rect(x, y, x+w, y+h+strip)
	g.overlayActs = nil
	if sheetWindows[name] && sheetNarrow(w) {
		g.rowSpan = w - 2*portraitEdgeInset
	}
	defer func() {
		g.rowSpan = 0
		if strip > 0 {
			g.closeRow(dst, x+w-20, y+h+strip-touchH-14, g.closeOverlay, g.overlayActs...)
		}
	}()
	switch {
	case sheetWindows[name]:
		g.window(dst, r)
	case name == "confirm":
		g.titledPattern(dst, r, g.confirmTitle)
	case name == "notice":
		title := g.noticeTitle
		if title == "" {
			title = overlayTitles["notice"]
		}
		g.titledPattern(dst, r, title)
	default:
		g.titled(dst, r, overlayTitles[name])
	}
	left := x + 32
	switch name {
	case "confirm":
		fontSz, scrollable, contentH := g.confirmTextFit(g.question, w, h)
		textW := float64(w - 64)
		if scrollable {
			textW -= tableBarW + 8
		}
		wrapped := wrapWidth(g.question, g.face(fontSz), max(80, textW))
		if scrollable {
			vp := image.Rect(left, y+40, x+w-32, y+h-70)
			const step = 22
			steps := max(0, int(math.Ceil(float64(contentH-vp.Dy())/step)))
			g.confirmScroll.top = max(0, min(g.confirmScroll.top, steps))
			g.confirmScroll.end = steps
			area := g.beginScroll(vp, &g.confirmScroll, step)
			clip := clipped(dst, vp)
			g.label(clip, wrapped, float64(left), float64(vp.Min.Y-g.confirmScroll.top*step), fontSz, ink)
			g.endScroll(area)
			if steps > 0 {
				fit := max(1, vp.Dy()/step)
				g.tableBar(dst, &g.confirmScroll, image.Rect(vp.Max.X-tableBarW, vp.Min.Y, vp.Max.X, vp.Max.Y), fit, fit+steps)
			}
		} else {
			g.label(dst, wrapped, float64(left), float64(y+44), fontSz, ink)
		}
		bw := min(190, max(96, (w-64-16)/2))
		g.btn(dst, image.Rect(left, y+h-62, left+bw, y+h-28), g.yes, g.acceptConfirmation)
		g.btn(dst, image.Rect(x+w-32-bw, y+h-62, x+w-32, y+h-28), g.no, g.closeOverlay)
	case "notice":
		lines := g.noticeLines(w - 64)
		ly := float64(y + 42)
		maxY := float64(y + h - 78)
		for _, ln := range lines {
			if ly > maxY {
				break
			}
			col := ink
			if strings.HasPrefix(ln, "[상세]") {
				col = muted
			}
			g.label(dst, ln, float64(left), ly, 16, col)
			ly += 24
		}
		g.centeredBtn(dst, image.Rect(x+w/2-95, y+h-62, x+w/2+95, y+h-24), "확인", g.closeOverlay)
	case "learn_confirm":
		g.drawLearnConfirm(dst, x, y, w, h)
	case "menu":
		items := []menuItem{
			{"게임으로", func() { g.closeOverlays(); g.request(session.Request{Op: "resume"}) }},
			{"저장", func() { g.openOverlay("save") }},
			{"불러오기", func() { g.openOverlay("load") }},
			{"지난 이야기", func() { g.openOverlay("chronicle") }},
			{"설정", func() { g.openOverlay("settings") }},
			{"시작 메뉴", func() {
				g.request(session.Request{Op: "title"})
			}},
			{"종료", func() { g.request(session.Request{Op: "quit"}) }},
		}
		if g.S.Engine == nil {
			items[1].click = nil
		}
		if portrait {
			// Compact 2-column square-ish menu tiles in portrait
			const cols = 2
			gap := 10
			bw := (w - 64 - gap) / cols
			bh := 76
			for i, it := range items {
				col, row := i%cols, i/cols
				r := image.Rect(left+col*(bw+gap), y+64+row*(bh+gap), left+col*(bw+gap)+bw, y+64+row*(bh+gap)+bh)
				g.mBtn(dst, r, it.label, i == 0, it.click)
			}
		} else {
			for i, it := range items {
				g.btn(dst, image.Rect(left, y+64+i*54, x+w-32, y+64+i*54+42), it.label, it.click)
			}
		}
	case "save", "load":
		g.saveWindow(dst, name, x, y, w, h)
	case "waypoints":
		g.waypointWindow(dst, x, y, w, h)
	case "chronicle":
		g.chronicleWindow(dst, x, y, w, h)
	case "difficulty":
		g.difficultyWindow(dst, x, y, w)
	case "seed_place":
		g.seedPlaceWindow(dst, x, y, w, h)
	case "seed_adj":
		g.seedAdjWindow(dst, x, y, w, h)
	case "seed_officer":
		g.seedOfficerWindow(dst, x, y, w, h)
	case "cloud_login":
		g.cloudLoginWindow(dst, x, y, w, h)
	case "bug_report":
		g.bugReportWindow(dst, x, y, w, h)
	case "title_intro":
		g.titleIntroWindow(dst, x, y, w, h)
	case "settings":
		set := g.settingsSetter()
		rows := g.settingsRows(set)
		ry := y + 64
		for _, it := range rows {
			if it.opts == nil {
				g.guideRow(dst, left, ry, x+w-32-left, it.title, set)
				ry += 64
				continue
			}
			ry += g.choiceRow(dst, left, ry, x+w-32-left, it.title, it.opts)
		}
		spaceHint := ""
		if g.Debug {
			spaceHint = "Space 추천 한 명령 · "
		}
		help := "조작: 클릭 선택 · 우클릭/Esc 취소 · 드래그/가장자리 화살표 클릭/방향키 화면 이동 · 휠 확대\n" +
			spaceHint + "F 재생 속도 · Enter 재생 건너뛰기 · F5/F9 저장/불러오기"
		if portrait {
			help = "터치 조작: 탭으로 선택 · 이동/사거리 바깥을 탭하면 취소됩니다."
		}
		if w < 700 {
			help = wrapWidth(help, g.face(13), float64(w-64))
		}
		g.label(dst, help, float64(left), float64(ry+4), 13, muted)
	case "equipment":
		g.equipmentWindow(dst, x, y, w, h)
	case "deputy":
		g.deputyWindow(dst, x, y, w, h)
	case "roster":
		g.rosterWindow(dst, x, y, w, h)
	case "shop":
		g.shopWindow(dst, x, y, w, h)
	case "party":
		g.partyWindow(dst, x, y, w, h)
	case "unit":
		g.unitWindow(dst, x, y, w, h)
	}
}

// focus centres the camera on a cell.
func (g *Game) focus(u, v int) {
	if g.field != nil {
		g.camX, g.camY = g.field.Center(float64(u), float64(v))
		g.camY += g.mapBias()
	}
}

// drawModal draws the first queued modal; any click closes it.
func (g *Game) drawModal(dst *ebiten.Image) {
	m := g.modals[0]
	g.buttons, g.blocks = nil, nil
	if m.kind == "acquire" {
		g.drawAcquire(dst, m)
		return
	}
	if m.kind == "objective" {
		o := g.S.View()
		rows := g.objectiveRows(o, g.objective(o))
		spec := g.objectiveRenderSpec(rows, uiW, uiH)
		g.popup(dst, fmt.Sprintf("modal:%p", m), 110, uiW, uiH, spec.box.Inset(-24), func(dst *ebiten.Image) {
			g.drawObjectiveModal(dst, m, o, rows, spec)
		})
		return
	}
	if m.kind != "levelup" || !g.levelUpChoice(m) {
		g.addButton(image.Rect(0, 0, uiW, uiH), "", g.closeModal)
	}
	dw, dh := designSize()
	box := map[string]image.Rectangle{
		"levelup":   levelUpBox(),
		"promotion": g.promotionBox(m.promo, dw, 0),
		"trait":     traitBox(),
	}[m.kind]
	g.popup(dst, fmt.Sprintf("modal:%p", m), 110, dw, dh, box.Inset(-24), func(dst *ebiten.Image) { g.modalWindow(dst, m) })
}

// modalWindow draws a modal laid out on the Width×Height design.
func (g *Game) modalWindow(dst *ebiten.Image, m *modal) {
	switch m.kind {
	case "objective":
		o := g.S.View()
		rows := g.objectiveRows(o, g.objective(o))
		g.drawObjectiveModal(dst, m, o, rows, g.objectiveRenderSpec(rows, uiW, uiH))
	case "levelup":
		g.levelUpWindow(dst, m)
	case "promotion":
		g.promotionWindow(dst, m.promo, m.t)
	case "trait":
		g.drawTraitModal(dst, m)
	}
}

// drawObjectiveModal renders the battle objective modal using a precomputed objectiveSpec.
func (g *Game) drawObjectiveModal(dst *ebiten.Image, m *modal, o core.Observation, rows []objectiveRow, spec objectiveSpec) {
	st := g.S.Data.Stages[o.Stage]
	r := spec.box
	stl := spec.style
	g.titledPattern(dst, r, "전투 목표")
	g.centered(dst, st.Name, float64(r.Min.X+r.Dx()/2), float64(r.Min.Y+stl.titleY), stl.titleSz, gold)
	w, wd := o.Weather, o.WindDir
	if w == "" {
		w = st.Weather
	}
	if wd == "" {
		wd = st.WindDir
	}
	if name := core.WeatherDisplayName(w, wd); name != "" {
		g.centered(dst, fmt.Sprintf("기상: %s — %s", name, core.WeatherDesc(w)), float64(r.Min.X+r.Dx()/2), float64(r.Min.Y+stl.weatherY), stl.weatherSz, ink)
	}
	vp := image.Rect(r.Min.X+8, r.Min.Y+stl.startY, r.Max.X-8, r.Max.Y-stl.botH)
	rowRight := r.Max.X - stl.sidePad
	yOff := 0
	area := -1
	steps := 0
	const objStep = 24
	if spec.scrollable {
		rowRight = vp.Max.X - tableBarW - 12
		steps = max(0, int(math.Ceil(float64(spec.contentH-vp.Dy())/objStep)))
		m.scroll.top = max(0, min(m.scroll.top, steps))
		m.scroll.end = steps
		if steps > 0 {
			area = g.beginScroll(vp, &m.scroll, objStep)
			yOff = m.scroll.top * objStep
		}
	} else {
		m.scroll = tableList{}
	}
	rowDst := dst
	if steps > 0 {
		rowDst = clipped(dst, vp)
	}
	y := float64(r.Min.Y + stl.startY - yOff)
	for _, row := range rows {
		tx := float64(r.Min.X + stl.colX)
		if row.duel > 0 {
			tx += 32
		}
		if row.state != "" {
			tx += subChipW
		}
		tw := max(80.0, float64(rowRight)-tx)
		wrapped := wrapWidth(row.text, g.face(stl.fontSz), tw)
		g.label(rowDst, row.name, float64(r.Min.X+stl.sidePad), y+2, stl.labelSz, muted)
		drawX := float64(r.Min.X + stl.colX)
		if row.duel > 0 {
			duelSwatch(rowDst, drawX+12, y+stl.fontSz*0.72, duelColor(row.duel-1))
			drawX += 32
		}
		if row.state != "" {
			g.subChip(rowDst, drawX, y, row.state, row.lit)
			drawX += subChipW
		}
		g.label(rowDst, wrapped, drawX, y, stl.fontSz, ink)
		y += max(stl.minRow, float64(strings.Count(wrapped, "\n")+1)*stl.fontSz*1.45+stl.pad)
	}
	if area >= 0 {
		g.endScroll(area)
		fit := max(1, vp.Dy()/objStep)
		g.tableBar(dst, &m.scroll, image.Rect(vp.Max.X-tableBarW, vp.Min.Y, vp.Max.X, vp.Max.Y), fit, fit+steps)
	}
	g.objectiveButtons(dst, r)
}

// confirmTextFit picks the largest font (18 -> 16 -> 15) that fits message inside a confirm window of size w×h,
// falling back to scrolling at 15pt if the text is still taller.
func (g *Game) confirmTextFit(message string, w, h int) (fontSz float64, scrollable bool, contentH int) {
	for _, sz := range []float64{18, 16, 15} {
		lineH := int(math.Ceil(sz * 1.5))
		wrapped := wrapWidth(message, g.face(sz), max(80.0, float64(w-64)))
		ch := (strings.Count(wrapped, "\n") + 1) * lineH
		if 44+ch+86 <= h {
			return sz, false, ch
		}
	}
	sz := 15.0
	lineH := int(math.Ceil(sz * 1.5))
	wrapped := wrapWidth(message, g.face(sz), max(80.0, float64(w-64-tableBarW-8)))
	ch := (strings.Count(wrapped, "\n") + 1) * lineH
	return sz, true, ch
}

// drawTraitModal shows one trait's current stage cleanly with native GUI metadata pills and a hoverable
// stage selector bar to preview other enhancement stages without cluttering the description.
func (g *Game) drawTraitModal(dst *ebiten.Image, m *modal) {
	r := traitBox()
	g.titled(dst, r, "특성")
	fam := g.S.Data.TraitFamily(m.trait)
	multi := len(fam) > 1

	// Determine which stage is shown: mouse hover over a stage tab wins immediately; else pinned tap preview; else current stage.
	shownID := m.trait
	if m.traitPreview != "" && slices.Contains(fam, m.traitPreview) {
		shownID = m.traitPreview
	}

	// Precompute stage tab rects so hover updates shownID BEFORE drawing the header and description card.
	tabY := r.Min.Y + 114
	const tabH, tabGap = 38, 8
	stageRects := make([]image.Rectangle, len(fam))
	tabEndX := r.Min.X + 36
	if multi {
		tx := r.Min.X + 36
		for i, fid := range fam {
			lbl := fmt.Sprintf("%d단계", i+1)
			tw := max(92, int(g.width(lbl, 15))+30)
			sr := image.Rect(tx, tabY, tx+tw, tabY+tabH)
			stageRects[i] = sr
			if hovered(sr) {
				shownID = fid
			}
			tx += tw + tabGap
		}
		tabEndX = tx
	}

	shownT := g.S.Data.Traits[shownID]
	shownStage := g.S.Data.TraitStage(shownID)

	// Header: icon inside dark framed socket + stage-styled title + GUI metadata pills
	ix, iy := float64(r.Min.X+36), float64(r.Min.Y+30)
	rect(dst, float32(ix-6), float32(iy-6), 56, 56, trough)
	strokeRect(dst, float32(ix-6)+.5, float32(iy-6)+.5, 55, 55, 1, goldDim)
	g.traitIconOf(dst, shownID, ix, iy, 44)

	hx := ix + 64
	name := g.traitName(shownID)
	g.label(dst, name, hx, float64(r.Min.Y+24), 26, tierTextColor(shownStage))
	if multi {
		drawStagePips(dst, hx+g.width(name, 26)+12, float64(r.Min.Y+42), shownStage, len(fam))
	}

	// Native GUI pills under title (kind/tone, cost, class tier, current/preview state)
	px, py := hx, float64(r.Min.Y+64)
	px += g.uiPill(dst, px, py, g.traitKindName(shownID), 12, uiTheme.PillBg, goldDim, ink) + 6
	px += g.uiPill(dst, px, py, fmt.Sprintf("특성치 %d", shownT.Cost), 12, uiTheme.PillBg, goldDim, gold) + 6
	if shownT.MinClassTier == 1 {
		px += g.uiPill(dst, px, py, "중급 병종", 12, color.NRGBA{R: 48, G: 38, B: 24, A: 255}, goldDim, ink) + 6
	} else if shownT.MinClassTier >= 2 {
		px += g.uiPill(dst, px, py, "고급 병종", 12, color.NRGBA{R: 62, G: 34, B: 24, A: 255}, gold, color.NRGBA{R: 255, G: 238, B: 170, A: 255}) + 6
	}
	if multi {
		if shownID == m.trait {
			g.uiPill(dst, px, py, "현재 단계", 12, color.NRGBA{R: 96, G: 70, B: 26, A: 255}, gold, color.NRGBA{R: 255, G: 240, B: 176, A: 255})
		} else {
			g.uiPill(dst, px, py, "다른 단계 미리보기", 12, color.NRGBA{R: 34, G: 46, B: 58, A: 255}, depRim, depInk)
		}
	}

	rect(dst, float32(r.Min.X+28), float32(r.Min.Y+100), float32(r.Dx()-56), 1, goldDim)

	// Stage hover selector bar (only for multi-stage traits)
	cardTop := r.Min.Y + 114
	if multi {
		for i, fid := range fam {
			sr := stageRects[i]
			fid := fid
			g.addButton(sr, fmt.Sprintf("%d단계", i+1), func() {
				if fid == m.trait || m.traitPreview == fid {
					m.traitPreview = ""
				} else {
					m.traitPreview = fid
				}
			})
			isShown := fid == shownID
			isCurrent := fid == m.trait
			if isShown {
				drawTierChipFrame(dst, sr, i+1, false)
			} else if isCurrent {
				rect(dst, float32(sr.Min.X), float32(sr.Min.Y), float32(sr.Dx()), float32(sr.Dy()), uiTheme.StageCur)
				strokeRect(dst, float32(sr.Min.X)+.5, float32(sr.Min.Y)+.5, float32(sr.Dx()-1), float32(sr.Dy()-1), 1, goldDim)
			} else {
				rect(dst, float32(sr.Min.X), float32(sr.Min.Y), float32(sr.Dx()), float32(sr.Dy()), uiTheme.StageBg)
				strokeRect(dst, float32(sr.Min.X)+.5, float32(sr.Min.Y)+.5, float32(sr.Dx()-1), float32(sr.Dy()-1), 1, cardRim)
			}
			if isCurrent {
				rect(dst, float32(sr.Min.X+1), float32(sr.Max.Y-3), float32(sr.Dx()-2), 3, gold)
			}
			lbl := fmt.Sprintf("%d단계", i+1)
			lx := float64(sr.Min.X) + (float64(sr.Dx())-g.width(lbl, 15))/2
			ly := float64(sr.Min.Y) + (float64(sr.Dy())-15*1.45)/2
			fg := color.Color(muted)
			if isShown {
				fg = tierTextColor(i + 1)
			} else if isCurrent {
				fg = ink
			}
			g.label(dst, lbl, lx, ly, 15, fg)
		}
		hint := "단계를 가리키면 설명을 볼 수 있습니다"
		if float64(tabEndX)+8+g.width(hint, 11) <= float64(r.Max.X-36) {
			g.label(dst, hint, float64(r.Max.X-36)-g.width(hint, 11), float64(tabY)+(tabH-11*1.45)/2, 11, muted)
		}
		cardTop = tabY + tabH + 12
	}

	// Single recessed description card showing ONLY the active/hovered stage
	card := image.Rect(r.Min.X+36, cardTop, r.Max.X-36, r.Max.Y-touchH-26)
	rect(dst, float32(card.Min.X), float32(card.Min.Y), float32(card.Dx()), float32(card.Dy()), uiTheme.WellBg)
	strokeRect(dst, float32(card.Min.X)+.5, float32(card.Min.Y)+.5, float32(card.Dx()-1), float32(card.Dy()-1), 1, cardRim)
	desc := wrapWidth(g.traitDesc(shownID), g.face(17), float64(card.Dx()-36))
	g.label(dst, desc, float64(card.Min.X+18), float64(card.Min.Y+16), 17, ink)

	// Optional condition footer (Needs / ClassOnly) inside the card
	conds := []string{}
	if len(shownT.ClassOnly) > 0 {
		names := make([]string, 0, len(shownT.ClassOnly))
		for _, cid := range shownT.ClassOnly {
			names = append(names, g.className(cid))
		}
		conds = append(conds, strings.Join(names, " · ")+" 전용")
	}
	if n := g.traitNeeds(shownID); n != "" {
		conds = append(conds, n)
	}
	if len(conds) > 0 {
		g.label(dst, "적용 조건: "+strings.Join(conds, " · "), float64(card.Min.X+18), float64(card.Max.Y-26), 12, muted)
	}

	g.closeRow(dst, r.Max.X-24, r.Max.Y-touchH-14, g.closeModal)
}

// traitBox is the trait window on the design.
func traitBox() image.Rectangle {
	if portrait {
		return designBox(600, 440, 210)
	}
	return designBox(620, 368, 206)
}

// objectiveButtons are the briefing's bottom row: the objective guide's switch, pressed in and gold
// while the guide shows, and 확인, which closes it.
func (g *Game) objectiveButtons(dst *ebiten.Image, r image.Rectangle) {
	y := r.Max.Y - 58
	pad := min(48, max(16, (r.Dx()-270)/2))
	on := !g.S.Settings.NoGoalGuide
	toggle := func() {
		v := g.S.Settings
		v.NoGoalGuide = on
		g.request(session.Request{Op: "settings", Settings: &v})
	}
	g.toggleBtn(dst, image.Rect(r.Min.X+pad, y, r.Min.X+pad+150, y+36), "목표 안내", on, toggle)
	g.mBtn(dst, image.Rect(r.Max.X-pad-96, y-6, r.Max.X-pad, y-6+touchH), "닫기", false, g.closeModal)
}

// subChip is a bonus goal's state before its line, drawn like the guide's switch: pressed in and gold while
// the goal holds, dark when it does not.
func (g *Game) subChip(dst *ebiten.Image, x, y float64, state string, lit bool) {
	cx, cy, w, h := float32(x), float32(y)+1, float32(subChipW-12), float32(26)
	tx, ty := x+(float64(w)-g.width(state, 14))/2, float64(cy)+(float64(h)-14*1.45)/2+1
	if lit {
		rect(dst, cx, cy, w, h, color.NRGBA{R: 132, G: 98, B: 34, A: 255})
		rect(dst, cx+1, cy+1, w-2, 3, color.NRGBA{A: 110})
		strokeRect(dst, cx+.5, cy+.5, w-1, h-1, 1.5, gold)
		g.label(dst, state, tx, ty, 14, color.NRGBA{R: 255, G: 238, B: 170, A: 255})
		return
	}
	col := muted
	if state == "실패" {
		col = bad
	}
	rect(dst, cx, cy, w, h, color.NRGBA{R: 24, G: 18, B: 14, A: 255})
	strokeRect(dst, cx+.5, cy+.5, w-1, h-1, 1, goldDim)
	g.label(dst, state, tx, ty, 14, col)
}

// closeModal closes the first modal, or the top window stacked inside it.
func (g *Game) closeModal() {
	if len(g.modals) == 0 {
		return
	}
	m := g.modals[0]
	if m.closeAcquire() {
		g.sfx("close")
		return
	}
	g.sfx("ok")
	g.modals = g.modals[1:]
}

// result is the end-of-battle window.
func (g *Game) result(dst *ebiten.Image, o core.Observation) {
	g.buttons, g.blocks = nil, nil
	g.hudShown = ""
	if g.windows["result:"+o.Result] == nil {
		g.meritHeard = 0
		if o.Result == "victory" {
			if !g.victorySounded {
				g.sfx("victory")
			}
			g.victorySounded = false
		} else {
			g.sfx("defeat")
		}
	}
	dw, dh := designSize()
	g.popup(dst, "result:"+o.Result, 120, dw, dh, resultBox(o.Result).Inset(-24), func(dst *ebiten.Image) { g.resultWindow(dst, o) })
}

// resultBox is the result window on the design: the victory window is taller in portrait, where its podium stacks.
func resultBox(result string) image.Rectangle {
	switch {
	case result == "victory" && portrait:
		return designBox(660, 760, 130)
	case result == "victory":
		return designBox(660, 630, 130)
	case portrait:
		return designBox(560, 468, 250)
	}
	return designBox(560, 310, 250)
}

// resultWindow draws the result window, laid out on the Width×Height design.
func (g *Game) resultWindow(dst *ebiten.Image, o core.Observation) {
	st := g.S.Data.Stages[o.Stage]
	r := resultBox(o.Result)
	if o.Result != "victory" {
		title := "패배"
		if st.ContinueOnDefeat {
			title = "전투 종료"
		}
		g.titled(dst, r, title)
		if portrait {
			g.defeatPortrait(dst, o, r)
			return
		}
		g.centered(dst, st.Name, float64(uiW/2), 290, 28, bad)
		g.centered(dst, g.defeatReason(o), float64(uiW/2), 346, 19, ink)
		if st.ContinueOnDefeat {
			g.btn(dst, image.Rect(r.Min.X+40, 404, r.Min.X+260, 440), "계속 진행", func() { g.command(core.Command{Kind: "continue"}) })
			g.btn(dst, image.Rect(r.Max.X-260, 404, r.Max.X-40, 440), "재배치", func() { g.request(session.Request{Op: "retry"}) })
			g.centered(dst, "이대로 이야기를 이어가거나, 다시 도전할 수 있습니다.", float64(uiW/2), 448, 13, muted)
		} else {
			g.btn(dst, image.Rect(r.Min.X+40, 404, r.Min.X+260, 440), "재배치", func() { g.request(session.Request{Op: "retry"}) })
			g.btn(dst, image.Rect(r.Max.X-260, 404, r.Max.X-40, 440), "재출진", func() { g.request(session.Request{Op: "resortie"}) })
			g.centered(dst, "재출진: 이번 싸움에서 오른 레벨을 지닌 채 다시 배치합니다. 저장에 그 횟수가 남습니다.", float64(uiW/2), 448, 13, muted)
		}
		g.btn(dst, image.Rect(r.Min.X+40, 466, r.Min.X+260, 502), "불러오기", func() { g.openOverlay("load") })
		g.btn(dst, image.Rect(r.Max.X-260, 466, r.Max.X-40, 502), "시작 메뉴", func() { g.request(session.Request{Op: "title"}) })
		return
	}
	g.victoryWindow(dst, o, r)
}

// defeatReason is why the battle was lost, in a line.
func (g *Game) defeatReason(o core.Observation) string {
	st := g.S.Data.Stages[o.Stage]
	reason := "전투 목표를 달성하지 못함"
	if losses := g.lordDefeat(st); len(losses) > 0 {
		reason = losses[0] + " 또는 아군 전멸"
	}
	if st.TurnLimit > 0 && o.Round > st.TurnLimit {
		reason = fmt.Sprintf("%d턴 제한 초과", st.TurnLimit)
	}
	return reason
}

// defeatPortrait is the defeat window on a narrow screen: the four buttons one to a row under the reason, the
// note on 재출진 between the pairs it explains.
func (g *Game) defeatPortrait(dst *ebiten.Image, o core.Observation, r image.Rectangle) {
	st := g.S.Data.Stages[o.Stage]
	y := r.Min.Y + 40
	g.centered(dst, st.Name, float64(uiW/2), float64(y), 28, bad)
	g.label(dst, wrapWidth(g.defeatReason(o), g.face(19), float64(r.Dx()-64)), float64(r.Min.X+32), float64(y+56), 19, ink)
	x0, x1 := r.Min.X+32, r.Max.X-32
	row := func(i int, label string, click func()) {
		by := y + 116 + i*(touchH+8)
		g.btn(dst, image.Rect(x0, by, x1, by+touchH), label, click)
	}
	if st.ContinueOnDefeat {
		row(0, "계속 진행", func() { g.command(core.Command{Kind: "continue"}) })
		row(1, "재배치", func() { g.request(session.Request{Op: "retry"}) })
		note := wrapWidth("이대로 이야기를 이어가거나, 다시 도전할 수 있습니다.", g.face(13), float64(r.Dx()-64))
		g.label(dst, note, float64(x0), float64(y+116+2*(touchH+8)+2), 13, muted)
	} else {
		row(0, "재배치", func() { g.request(session.Request{Op: "retry"}) })
		row(1, "재출진", func() { g.request(session.Request{Op: "resortie"}) })
		note := wrapWidth("재출진: 이번 싸움에서 오른 레벨을 지닌 채 다시 배치합니다. 저장에 그 횟수가 남습니다.", g.face(13), float64(r.Dx()-64))
		g.label(dst, note, float64(x0), float64(y+116+2*(touchH+8)+2), 13, muted)
	}
	by := 3*(touchH+8) + 36
	row2 := func(i int, label string, click func()) {
		top := y + 116 + by + i*(touchH+8)
		g.btn(dst, image.Rect(x0, top, x1, top+touchH), label, click)
	}
	row2(0, "불러오기", func() { g.openOverlay("load") })
	row2(1, "시작 메뉴", func() { g.request(session.Request{Op: "title"}) })
}

func resultUnits(o core.Observation) []core.UnitView {
	units := []core.UnitView{}
	for _, u := range unitsByFaction(o, "ally") {
		if !u.AI {
			units = append(units, u)
		}
	}
	return units
}

// uiScales are the UI size steps the settings window offers.
var uiScales = []int{80, 100, 115, 130, 145, 160, 180}

// choice is one button of a choiceRow; the one that is on stays pressed.
type choice struct {
	label string
	on    bool
	click func()
}

// settingRow is a row of the settings window: its title over its choices, nil for the guides' row.
type settingRow struct {
	title string
	opts  []choice
}

// settingsSetter is how a settings choice changes the settings: a copy with the change, sent to the session.
func (g *Game) settingsSetter() func(change func(v *storage.Settings)) func() {
	return func(change func(v *storage.Settings)) func() {
		return func() {
			v := g.S.Settings
			change(&v)
			g.request(session.Request{Op: "settings", Settings: &v})
		}
	}
}

// settingsRows are the rows of the settings window.
func (g *Game) settingsRows(set func(change func(v *storage.Settings)) func()) []settingRow {
	s := g.S.Settings
	speeds, scales, damages, xps := []choice{}, []choice{}, []choice{}, []choice{}
	for _, n := range []int{1, 2, 4, 8} {
		n := n
		speeds = append(speeds, choice{fmt.Sprintf("×%d", n), g.speed == n, func() { g.setSpeed(n) }})
	}
	for _, n := range uiScales {
		n := n
		scales = append(scales, choice{fmt.Sprintf("%d%%", n), int(math.Round(g.uiScale()*100)) == n, set(func(v *storage.Settings) { v.UIScale = n })})
	}
	for _, n := range storage.ScalePcts {
		n := n
		damages = append(damages, choice{fmt.Sprintf("%d%%", n), s.DamageScale() == n, set(func(v *storage.Settings) { v.DamagePct = n })})
		xps = append(xps, choice{fmt.Sprintf("%d%%", n), s.XPScale() == n, set(func(v *storage.Settings) { v.XPPct = n })})
	}
	var camW, camH []choice
	zw, zh := s.CamZone()
	for _, n := range storage.CamZonePcts {
		n := n
		camW = append(camW, choice{fmt.Sprintf("%d%%", n), zw == n, set(func(v *storage.Settings) { v.CamZoneW = n })})
		camH = append(camH, choice{fmt.Sprintf("%d%%", n), zh == n, set(func(v *storage.Settings) { v.CamZoneH = n })})
	}
	rows := []settingRow{}
	if g.S.Engine != nil {
		obs := g.S.View()
		canChange := g.S.Engine.CanChangeDifficulty()
		title := "난이도"
		if !canChange {
			title = "난이도 (탐험 중에만 변경 가능)"
		}
		var diffOpts []choice
		for _, d := range g.difficulties() {
			id := d.ID
			var click func()
			if canChange {
				click = func() { g.request(session.Request{Op: "difficulty", Difficulty: id}) }
			}
			diffOpts = append(diffOpts, choice{d.Name, obs.Difficulty == id, click})
		}
		rows = append(rows, settingRow{title, diffOpts})
	}
	rows = append(rows,
		settingRow{"AI 동시 진행", []choice{
			{"항상", s.Replay == "together", set(func(v *storage.Settings) { v.Replay = "together" })},
			{"보통", s.Replay == "spells", set(func(v *storage.Settings) { v.Replay = "spells" })},
			{"안 함", s.Replay == "one", set(func(v *storage.Settings) { v.Replay = "one" })},
		}},
		settingRow{"전투 기록", []choice{
			{"상세", s.Detail, set(func(v *storage.Settings) { v.Detail = true })},
			{"주요 사건만", !s.Detail, set(func(v *storage.Settings) { v.Detail = false })},
		}},
		settingRow{"길 안내", nil},
		settingRow{"대사 속도", []choice{
			{"한 글자씩", !s.InstantText, set(func(v *storage.Settings) { v.InstantText = false })},
			{"즉시", s.InstantText, set(func(v *storage.Settings) { v.InstantText = true })},
		}},
		settingRow{"소리", []choice{
			{"모두", s.Sound == "", set(func(v *storage.Settings) { v.Sound = "" })},
			{"효과음만", s.Sound == "sfx", set(func(v *storage.Settings) { v.Sound = "sfx" })},
			{"음악만", s.Sound == "music", set(func(v *storage.Settings) { v.Sound = "music" })},
			{"끄기", s.Sound == "off", set(func(v *storage.Settings) { v.Sound = "off" })},
		}},
		settingRow{"재생 속도", speeds},
	)
	if touchUI {
		rows = append(rows, settingRow{"화면 방향", []choice{
			{"가로", s.Orientation == "", set(func(v *storage.Settings) { v.Orientation = "" })},
			{"세로", s.Orientation == "portrait", set(func(v *storage.Settings) { v.Orientation = "portrait" })},
			{"자동", s.Orientation == "auto", set(func(v *storage.Settings) { v.Orientation = "auto" })},
		}})
	}
	rows = append(rows, settingRow{"UI 크기", scales}, settingRow{"UI 테마", []choice{
		{"수묵", g.activeThemeName() == "ink", set(func(v *storage.Settings) { v.Theme = "ink" })},
		{"갈색", g.activeThemeName() == "lacquer", set(func(v *storage.Settings) { v.Theme = "lacquer" })},
	}})
	if g.Debug {
		rows = append(rows, settingRow{"데미지 배율", damages}, settingRow{"경험치 배율", xps}, settingRow{"장면 카메라 가로", camW}, settingRow{"장면 카메라 세로", camH},
			settingRow{"전투 글자", []choice{
				{"붓글씨 그림", !s.FontText, set(func(v *storage.Settings) { v.FontText = false })},
				{"글꼴", s.FontText, set(func(v *storage.Settings) { v.FontText = true })},
			}})
	}
	return rows
}

// choiceLines is how many lines of buttons a choice row of width w needs for every label to fit its button: one,
// unless the options are too many for a narrow window.
func (g *Game) choiceLines(w int, opts []choice) int {
	widest := 0.0
	for _, o := range opts {
		widest = max(widest, g.width(o.label, 15))
	}
	for lines := 1; lines < len(opts); lines++ {
		per := (len(opts) + lines - 1) / lines
		if float64((w-(per-1)*6)/per) >= widest+24 {
			return lines
		}
	}
	return max(1, len(opts))
}

// choiceLineH is how far apart the lines of a choice row's buttons are.
const choiceLineH = 38

// choiceRow draws a setting's name with its choices as buttons below it that share the width w, on more lines
// when they would not fit; it gives the height the row took.
func (g *Game) choiceRow(dst *ebiten.Image, x, y, w int, title string, opts []choice) int {
	g.label(dst, title, float64(x), float64(y), 14, muted)
	lines := g.choiceLines(w, opts)
	per := (len(opts) + lines - 1) / lines
	bw := (w - (per-1)*6) / per
	for i, o := range opts {
		bx, by := x+i%per*(bw+6), y+24+i/per*choiceLineH
		g.choiceBtn(dst, image.Rect(bx, by, bx+bw, by+32), o.label, o.on, o.click)
	}
	return 64 + (lines-1)*choiceLineH
}

// guideToggles are the guides the settings turn on and off one by one: each one's colour, name and switch.
var guideToggles = []struct {
	c    color.NRGBA
	name string
	off  func(v *storage.Settings) *bool
}{
	{guideGreen[1], "이야기", func(v *storage.Settings) *bool { return &v.NoStoryGuide }},
	{guideYellow[1], "장비 추천", func(v *storage.Settings) *bool { return &v.NoGearGuide }},
	{plateColors[plateHot][1][1], "신규 장비", func(v *storage.Settings) *bool { return &v.NoNewGuide }},
	{guideSky[1], "인수", func(v *storage.Settings) *bool { return &v.NoSealGuide }},
}

// guideRow is the settings row of the guides: a button for each, its colour as a small rimmed plate on the left and
// its name on the right, greyed when it is off; a press turns it on or off.
func (g *Game) guideRow(dst *ebiten.Image, x, y, w int, title string, set func(func(v *storage.Settings)) func()) {
	g.label(dst, title, float64(x), float64(y), 14, muted)
	bw := (w - (len(guideToggles)-1)*6) / len(guideToggles)
	for i, t := range guideToggles {
		v := g.S.Settings
		on := !*t.off(&v)
		r := image.Rect(x+i*(bw+6), y+24, x+i*(bw+6)+bw, y+56)
		g.addButton(r, t.name, set(func(v *storage.Settings) { *t.off(v) = on }))
		body, rim := uiTheme.BtnBg, uiTheme.BtnRim
		if hovered(r) {
			body, rim = uiTheme.BtnHover, gold
		}
		rect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), body)
		strokeRect(dst, float32(r.Min.X)+.5, float32(r.Min.Y)+.5, float32(r.Dx())-1, float32(r.Dy())-1, 1, rim)
		c, fg := t.c, ink
		if !on {
			c, fg = color.NRGBA{R: 96, G: 92, B: 86, A: 255}, dimInk
		}
		sw := image.Rect(r.Min.X+12, r.Min.Y+9, r.Min.X+34, r.Min.Y+23)
		rect(dst, float32(sw.Min.X), float32(sw.Min.Y), float32(sw.Dx()), float32(sw.Dy()), color.NRGBA{R: c.R / 3, G: c.G / 3, B: c.B / 3, A: 255})
		strokeRect(dst, float32(sw.Min.X)+.5, float32(sw.Min.Y)+.5, float32(sw.Dx())-1, float32(sw.Dy())-1, 1.5, c)
		g.label(dst, t.name, float64(sw.Max.X+10), float64(r.Min.Y)+(32-15*1.45)/2, 15, fg)
	}
}

// objectiveDuels names the stage's duels as "ally·supports 대 enemy", each with its guide colour, the rest counted.
func (g *Game) objectiveDuels(o core.Observation) []objectiveRow {
	st := g.S.Data.Stages[o.Stage]
	groups := st.DuelGroups()
	out := []objectiveRow{}
	for i, d := range st.Duels {
		if d.Unlisted {
			continue
		}
		if len(out) == 3 {
			out = append(out, objectiveRow{text: fmt.Sprintf("외 %d건", len(st.Duels)-3)})
			break
		}
		names := []string{}
		for _, id := range append([]string{d.Ally}, d.Supports...) {
			names = append(names, g.name(id))
		}
		out = append(out, objectiveRow{text: strings.Join(names, "·") + " 대 " + g.name(d.Enemy), duel: 1 + groups[i]})
	}
	return out
}

// objectiveRow is a line of the briefing; a duel's carries 1 + its duel group, for the guide's swatch, and a
// bonus goal's its state for the chip before it.
type objectiveRow struct {
	name, text, state string
	lit               bool
	duel              int
}

// subChipW is the width a bonus goal's state chip takes before its text, the gap included.
const subChipW = 96

func (g *Game) objectiveRows(o core.Observation, brief briefing) []objectiveRow {
	st := g.S.Data.Stages[o.Stage]
	rows := []objectiveRow{{name: "승리 조건", text: brief.win}, {name: "패배 조건", text: brief.lose}}
	for i, sub := range brief.subs {
		name := ""
		if i == 0 {
			name = "부목표"
		}
		rows = append(rows, objectiveRow{name: name, text: sub.text, state: sub.state, lit: sub.lit})
	}
	turn := fmt.Sprintf("%d턴째 · 제한 없음", o.Round)
	if st.TurnLimit > 0 {
		turn = fmt.Sprintf("%d턴째 · %d턴까지", o.Round, st.TurnLimit)
	}
	rows = append(rows, objectiveRow{name: "턴", text: turn})
	duels := g.objectiveDuels(o)
	if len(duels) == 0 {
		duels = []objectiveRow{{text: "없음"}}
	}
	duels[0].name = "일기토"
	rows = append(rows, duels...)
	return rows
}

type objectiveStyle struct {
	titleY, weatherY, startY, botH, sidePad, colX int
	titleSz, weatherSz, fontSz, labelSz           float64
	minRow, pad                                   float64
}

var objectiveStyles = []objectiveStyle{
	{titleY: 32, weatherY: 68, startY: 96, botH: 80, sidePad: 48, colX: 160, titleSz: 30, weatherSz: 14, fontSz: 19, labelSz: 16, minRow: 36, pad: 9},
	{titleY: 24, weatherY: 54, startY: 78, botH: 70, sidePad: 32, colX: 132, titleSz: 24, weatherSz: 13, fontSz: 16, labelSz: 14, minRow: 28, pad: 5},
	{titleY: 20, weatherY: 46, startY: 68, botH: 66, sidePad: 24, colX: 116, titleSz: 20, weatherSz: 12, fontSz: 14, labelSz: 13, minRow: 24, pad: 4},
}

type objectiveSpec struct {
	box        image.Rectangle
	style      objectiveStyle
	scrollable bool
	contentH   int
}

func (g *Game) measureObjectiveRows(rows []objectiveRow, w int, stl objectiveStyle, scroll bool) (totalH, longest int) {
	right := w - stl.sidePad
	if scroll {
		right = w - 8 - tableBarW - 12
	}
	for _, row := range rows {
		tx := stl.colX
		if row.duel > 0 {
			tx += 32
		}
		if row.state != "" {
			tx += subChipW
		}
		tw := max(80.0, float64(right-tx))
		wrapped := wrapWidth(row.text, g.face(stl.fontSz), tw)
		lines := strings.Count(wrapped, "\n") + 1
		longest = max(longest, lines)
		totalH += int(max(stl.minRow, float64(lines)*stl.fontSz*1.45+stl.pad))
	}
	return totalH, longest
}

// objectiveRenderSpec lays out the runtime battle-objective modal so it always fits the screen:
// stepping down from normal -> compact -> tight typography, and falling back to an internal scroll
// area if a stage still has too many rows, never refusing to display.
func (g *Game) objectiveRenderSpec(rows []objectiveRow, width, height int) objectiveSpec {
	maxW := max(320, min(width-48, max(width*4/5, min(720, width-48))))
	if width-48 < 320 {
		maxW = max(240, width-24)
	}
	maxH := max(220, height-48)
	if height == uiH && !safe.Empty() {
		maxH = max(220, min(maxH, safe.Dy()-48))
	}
	startW := min(520, maxW)
	for _, stl := range objectiveStyles {
		var fallback objectiveSpec
		for w := startW; w <= maxW; w += 16 {
			ch, longest := g.measureObjectiveRows(rows, w, stl, false)
			h := stl.startY + ch + stl.botH
			if h <= maxH {
				r := image.Rect(width/2-w/2, height/2-h/2, width/2+w/2, height/2+h/2)
				spec := objectiveSpec{box: r, style: stl, contentH: ch}
				if fallback.box.Empty() {
					fallback = spec
				}
				if longest <= 2 {
					return spec
				}
			}
		}
		if !fallback.box.Empty() {
			return fallback
		}
	}
	stl := objectiveStyles[len(objectiveStyles)-1]
	ch, _ := g.measureObjectiveRows(rows, maxW, stl, true)
	r := image.Rect(width/2-maxW/2, height/2-maxH/2, width/2+maxW/2, height/2+maxH/2)
	return objectiveSpec{box: r, style: stl, scrollable: true, contentH: ch}
}

func (g *Game) objectiveLayout(rows []objectiveRow, width, height int) (image.Rectangle, bool) {
	maxW, maxH := width*4/5, height*4/5
	startW := min(520, maxW)
	fallback := image.Rectangle{}
	for w := startW; w <= maxW; w += 16 {
		h := 96 + 80 // title above, the buttons below
		longest := 0
		minRow, pad := 36.0, 9.0
		if len(rows) > 6 {
			minRow, pad = 28.0, 3.0
		}
		for _, row := range rows {
			tw := max(80.0, float64(w-208))
			if row.state != "" {
				tw = max(80.0, tw-subChipW)
			}
			wrapped := wrapWidth(row.text, g.face(19), tw)
			lines := strings.Count(wrapped, "\n") + 1
			longest = max(longest, lines)
			h += int(max(minRow, float64(lines)*19*1.45+pad))
		}
		if h <= maxH {
			r := image.Rect(width/2-w/2, height/2-h/2, width/2+w/2, height/2+h/2)
			if fallback.Empty() {
				fallback = r
			}
			if longest <= 2 {
				return r, true
			}
		}
	}
	return fallback, !fallback.Empty()
}

func (g *Game) confirmLayout(message string, width, height int) (int, int, bool) {
	maxW, maxH := width*4/5, height*4/5
	startW := min(480, maxW)
	fallbackW, fallbackH := 0, 0
	for w := startW; w <= maxW; w += 16 {
		wrapped := wrapWidth(message, g.face(18), max(80.0, float64(w-64)))
		lines := strings.Count(wrapped, "\n") + 1
		h := max(210, 44+lines*27+90)
		if h <= maxH {
			if fallbackW == 0 {
				fallbackW, fallbackH = w, h
			}
			if lines <= 3 {
				return w, h, true
			}
		}
	}
	return fallbackW, fallbackH, fallbackW > 0
}

// confirmRenderLayout sizes the runtime confirmation overlay so it always opens cleanly even on narrow or
// high-scale mobile screens, stepping the font down from 18 -> 16 -> 15 and scrolling if still taller.
func (g *Game) confirmRenderLayout(message string, width, height int) (w, h int, fontSz float64, scrollable bool, contentH int) {
	maxW := max(260, min(width-48, max(560, width*4/5)))
	if width-48 < 260 {
		maxW = max(240, width-24)
	}
	maxH := max(180, height-48)
	startW := min(480, maxW)
	for _, sz := range []float64{18, 16, 15} {
		lineH := int(math.Ceil(sz * 1.5))
		fbW, fbH, fbCH := 0, 0, 0
		for cw := startW; cw <= maxW; cw += 16 {
			wrapped := wrapWidth(message, g.face(sz), max(80.0, float64(cw-64)))
			lines := strings.Count(wrapped, "\n") + 1
			ch := lines * lineH
			needH := max(190, 44+ch+86)
			if needH <= maxH {
				if fbW == 0 {
					fbW, fbH, fbCH = cw, needH, ch
				}
				if lines <= 3 {
					return cw, needH, sz, false, ch
				}
			}
		}
		if fbW > 0 {
			return fbW, fbH, sz, false, fbCH
		}
	}
	sz := 15.0
	lineH := int(math.Ceil(sz * 1.5))
	wrapped := wrapWidth(message, g.face(sz), max(80.0, float64(maxW-64-tableBarW-8)))
	ch := (strings.Count(wrapped, "\n") + 1) * lineH
	return maxW, maxH, sz, true, ch
}

// objectiveBox returns the runtime battle-objective modal bounds.
func (g *Game) objectiveBox(w int) image.Rectangle {
	if g.S.Engine == nil {
		return image.Rect(w/2-260, 190, w/2+260, 510)
	}
	o := g.S.View()
	return g.objectiveRenderSpec(g.objectiveRows(o, g.objective(o)), w, uiH).box
}

// promotionW is the promotion window's width.
const promotionW = 560

// promotionChipRows are the traits the new class teaches, in the rows of chips they take inside the window.
func (g *Game) promotionChipRows(p promotionUp) [][]string {
	var rows [][]string
	room := float64(fitWidth(promotionW) - 80)
	x := room
	for _, id := range g.S.Data.Classes[p.to].Pool {
		w := traitIconSize + 6 + g.width(g.traitName(id), 14)
		if x+w > room {
			rows, x = append(rows, nil), 0
		}
		rows[len(rows)-1] = append(rows[len(rows)-1], id)
		x += w + 18
	}
	return rows
}

// promotionTabsH is the room the class tabs of a seal's preview take under the title.
const promotionTabsH = 64

// promotionBox is the promotion window on a screen screenW wide, as tall as head (the tabs) and its rows of trait
// chips need.
func (g *Game) promotionBox(p promotionUp, screenW, head int) image.Rectangle {
	h := head + 340
	if n := len(g.promotionChipRows(p)); n > 0 {
		h = head + 376 + n*30
	}
	h += touchH + 12
	top := 150 - head/2
	w := fitWidth(promotionW)
	if portrait {
		_, dh := designSize()
		top = max(portraitMargin, (dh-h)/2)
	}
	return image.Rect(screenW/2-w/2, top, screenW/2+w/2, top+h)
}

// promotionWindow is the window of a promotion made: its body and 닫기.
func (g *Game) promotionWindow(dst *ebiten.Image, p promotionUp, t float64) {
	r := g.promotionBox(p, uiW, 0)
	g.titled(dst, r, "승급")
	g.promotionBody(dst, p, t, r, float64(r.Min.Y))
	g.closeRow(dst, r.Max.X-16, r.Max.Y-touchH-12, g.closeModal)
}

// promotionBody lays in window r from top the old look beside the new, the new class's name and description with
// its move and reach, the stats before and after with the gain, and the traits the new class teaches, each
// opening its description.
func (g *Game) promotionBody(dst *ebiten.Image, p promotionUp, t float64, r image.Rectangle, top float64) {
	from, to := g.S.Data.Classes[p.from], g.S.Data.Classes[p.to]
	x := float64(r.Min.X)
	look := func(a *sprite.Art, cx, alpha float64) {
		if a == nil {
			return
		}
		z := min(3, 96/max(1, a.TopOffset()))
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(z, z)
		op.GeoM.Translate(math.Round(cx-a.Pivot[0]*z), math.Round(top+136-a.Pivot[1]*z))
		op.ColorScale.ScaleAlpha(float32(alpha))
		drawScaled(dst, a.Frame("SW", "idle", 0), op)
	}
	look(p.old, x+80, .55)
	g.centered(dst, "→", x+150, top+80, 24, gold)
	look(p.new, x+220, min(1, t/.4))
	g.label(dst, g.name(p.id), x+300, top+36, 18, muted)
	g.label(dst, from.Name+"  →", x+300, top+66, 16, muted)
	g.label(dst, to.Name, x+300, top+88, 30, gold)
	g.label(dst, wrapWidth(to.Desc, g.face(15), float64(r.Dx()-80)), x+40, top+154, 15, ink)
	move := fmt.Sprintf("이동 %d → %d", from.Move, to.Move)
	reach := fmt.Sprintf("사거리 %d → %d", from.Range, to.Range)
	g.label(dst, move, x+40, top+182, 14, muted)
	g.label(dst, reach, x+200, top+182, 14, muted)
	for i, s := range statRows {
		a, b := s.get(p.before), s.get(p.after)
		col, row := i%2, i/2
		colW, gainAt := 250, 180.0
		if portrait { // two columns share the narrow window
			colW = (r.Dx() - 80) / 2
		}
		px, py := x+40+float64(col*colW), top+216+float64(row*28)
		g.label(dst, s.name, px, py, 15, muted)
		g.label(dst, fmt.Sprintf("%d → %d", a, b), px+70, py, 15, ink)
		if b != a {
			if portrait {
				gainAt = 70 + g.width(fmt.Sprintf("%d → %d", a, b), 15) + 8
			}
			g.label(dst, fmt.Sprintf("%+d", b-a), px+gainAt, py, 15, gainColor(b-a))
		}
	}
	if rows := g.promotionChipRows(p); len(rows) > 0 {
		rect(dst, float32(x+40), float32(top+332), float32(r.Dx()-80), 1, goldDim)
		g.label(dst, "익힐 수 있는 특성 · 눌러서 설명", x+40, top+342, 13, muted)
		for i, row := range rows {
			cx := x + 40
			for _, id := range row {
				cx = g.chip(dst, equipChip{"trait", id}, cx, top+370+float64(i*30), func() {
					g.modals = append([]*modal{{kind: "trait", trait: id}}, g.modals...)
				}) + 18
			}
		}
	}
}

// branches are the promotions the commands would make, each worked out on a copy of the game.
func (g *Game) branches(cmds []core.Command) []promotionUp {
	var out []promotionUp
	before := g.view()
	for _, c := range cmds {
		sb, err := core.Restore(g.S.Data, g.engine().Snapshot())
		if err != nil {
			continue
		}
		if _, err = sb.Apply(c); err != nil {
			continue
		}
		p := g.promotionBetween(&before, sb.Observe(), c.Target)
		p.cmd = c
		out = append(out, p)
	}
	return out
}

// gainColor is how a stat change reads: green up, red down.
func gainColor(d int) color.NRGBA {
	if d < 0 {
		return bad
	}
	return good
}

const difficultyRowH = 78

// difficulties are the difficulties a new game offers: the debug ones only in the debug mode.
func (g *Game) difficulties() []content.Difficulty {
	var out []content.Difficulty
	for _, v := range g.S.Data.Rules.Difficulties {
		if !v.Debug || g.Debug {
			out = append(out, v)
		}
	}
	return out
}

// rollRandomSeed picks a fresh 3-word seed ("<place> <adj> <officer>").
func (g *Game) rollRandomSeed() {
	r := mathrand.New(mathrand.NewPCG(uint64(time.Now().UnixNano()), uint64(g.ticks)+1))
	g.randPlace, g.randAdj, g.randOfficer = g.S.Data.GenerateRandomSeedParts(r)
}

// ensureRandomSeed ensures the 3 seed slots are populated.
func (g *Game) ensureRandomSeed() {
	if g.randPlace == "" || g.randAdj == "" || g.randOfficer == "" {
		g.rollRandomSeed()
	}
}

// currentRandomOptions returns the active RandomOptions for a new game.
func (g *Game) currentRandomOptions() content.RandomOptions {
	if !g.randMode {
		return content.RandomOptions{}
	}
	g.ensureRandomSeed()
	seed := strings.TrimSpace(strings.Join([]string{g.randPlace, g.randAdj, g.randOfficer}, " "))
	return content.RandomOptions{Seed: seed, Enemies: g.Debug && g.randEnemies}
}

// difficultyWindow picks the difficulty of a new game, or of one started at the picked waypoint: each one a
// button with its name over its description, plus the fixed-size randomizer panel below.
func (g *Game) difficultyWindow(dst *ebiten.Image, x, y, w int) {
	diffs := g.difficulties()
	for i, v := range diffs {
		id := v.ID
		top := y + 64 + i*difficultyRowH
		g.btn(dst, image.Rect(x+32, top, x+w-32, top+difficultyRowH-12), "", func() {
			randOpt := g.currentRandomOptions()
			g.closeOverlays()
			if g.jumpNode != "" {
				g.jump(g.jumpNode, id)
				return
			}
			g.request(session.Request{Op: "new", Seed: g.seed, Difficulty: id, Random: randOpt})
		})
		g.label(dst, v.Name, float64(x+52), float64(top+8), 21, ink)
		g.label(dst, wrapWidth(v.Desc, g.face(15), float64(w-104)), float64(x+52), float64(top+36), 15, muted)
	}

	// Randomizer mode section (fixed height so toggling never shifts buttons or resizes the window).
	ry := y + 64 + len(diffs)*difficultyRowH + 8
	strokeLine(dst, float32(x+32), float32(ry-8), float32(x+w-32), float32(ry-8), 1, color.NRGBA{R: 130, G: 112, B: 88, A: 120})
	toggleMode := func() {
		g.randMode = !g.randMode
		if g.randMode {
			g.ensureRandomSeed()
		}
	}
	if g.Debug {
		toggleW := (w - 64 - 12) / 2
		g.toggleBtn(dst, image.Rect(x+32, ry, x+32+toggleW, ry+40), "특성 랜덤 모드", g.randMode, toggleMode)
		var enemyClick func()
		if g.randMode {
			enemyClick = func() {
				g.randEnemies = !g.randEnemies
			}
		}
		g.toggleBtn(dst, image.Rect(x+32+toggleW+12, ry, x+w-32, ry+40), "적 장수도 랜덤", g.randMode && g.randEnemies, enemyClick)
	} else {
		g.toggleBtn(dst, image.Rect(x+32, ry, x+w-32, ry+40), "특성 랜덤 모드", g.randMode, toggleMode)
	}

	sy := ry + 50
	seedLabelCol := muted
	if g.randMode {
		seedLabelCol = ink
	}
	g.label(dst, "시드", float64(x+34), float64(sy+11), 15, seedLabelCol)

	rollRect := image.Rect(x+w-124, sy, x+w-32, sy+42)
	slotsLeft, slotsRight := x+74, x+w-132
	const slotGap = 6
	slotW := (slotsRight - slotsLeft - 2*slotGap) / 3
	slots := []struct {
		tag, val string
		click    func()
	}{
		{"위치", g.randPlace, g.openSeedPlace},
		{"형용사", g.randAdj, g.openSeedAdj},
		{"장수", g.randOfficer, g.openSeedOfficer},
	}

	if g.randMode {
		g.ensureRandomSeed()
		slots[0].val, slots[1].val, slots[2].val = g.randPlace, g.randAdj, g.randOfficer
	}
	for i, s := range slots {
		sr := image.Rect(slotsLeft+i*(slotW+slotGap), sy, slotsLeft+i*(slotW+slotGap)+slotW, sy+42)
		if i == 2 {
			sr.Max.X = slotsRight
		}
		var click func()
		val := "-"
		if g.randMode {
			click = s.click
			val = s.val
		}
		g.seedSlotBtn(dst, sr, s.tag, val, click)
	}

	var rollClick func()
	if g.randMode {
		rollClick = g.rollRandomSeed
	}
	g.centeredBtn(dst, rollRect, "다시 뽑기", rollClick)

	hint := "특성 랜덤 모드를 켜면 장비·장수 특성이 시드 기준으로 섞입니다."
	if g.randMode {
		hint = "위치·형용사·장수를 각각 골라 시드를 정하거나 다시 뽑을 수 있습니다."
	}
	g.label(dst, hint, float64(x+34), float64(sy+50), 13, muted)
}

func (g *Game) seedSlotBtn(dst *ebiten.Image, r image.Rectangle, tag, val string, click func()) {
	fg, _ := g.btnFace(dst, r, tag, click)
	tagC := muted
	if click == nil {
		tagC = faintInk
	}
	tagW := g.width(tag, 11)
	g.label(dst, tag, float64(r.Min.X+8), float64(r.Min.Y)+(float64(r.Dy())-11*1.45)/2, 11, tagC)
	valX := float64(r.Min.X) + 12 + tagW
	valW := float64(r.Max.X-8) - valX
	w := g.width(val, 14)
	tx := valX + max(0, (valW-w)/2)
	g.label(dst, val, tx, float64(r.Min.Y)+(float64(r.Dy())-14*1.45)/2, 14, fg)
}

// drawLearnConfirm draws the confirmation popup when a leader is about to learn a non-stacking trait their deputy
// already holds, highlighting the warning box before spending points.
func (g *Game) drawLearnConfirm(dst *ebiten.Image, x, y, w, h int) {
	a := g.learnAsk
	name := g.traitName(a.trait)
	g.traitIconOf(dst, a.trait, float64(x+28), float64(y+34), 36)
	g.label(dst, name, float64(x+76), float64(y+28), 22, gold)
	g.label(dst, g.traitKindName(a.trait), float64(x+86)+g.width(name, 22), float64(y+37), 12, muted)
	g.label(dst, fmt.Sprintf("%s  특성치 %d → %d", g.name(a.actor), a.points, a.points-a.cost), float64(x+76), float64(y+59), 13, ink)

	wx, wy, ww, wh := x+24, y+96, w-48, 110
	rect(dst, float32(wx), float32(wy), float32(ww), float32(wh), color.NRGBA{R: 80, G: 35, B: 24, A: 255})
	strokeRect(dst, float32(wx)+.5, float32(wy)+.5, float32(ww-1), float32(wh-1), 1, color.NRGBA{R: 204, G: 120, B: 58, A: 255})
	rect(dst, float32(wx), float32(wy), 5, float32(wh), color.NRGBA{R: 248, G: 176, B: 68, A: 255})

	badgeW := g.width("주의", 12) + 16
	rect(dst, float32(wx+18), float32(wy+14), float32(badgeW), 21, color.NRGBA{R: 176, G: 62, B: 34, A: 255})
	strokeRect(dst, float32(wx+18)+.5, float32(wy+14)+.5, float32(badgeW)-1, 20, 1, color.NRGBA{R: 248, G: 176, B: 68, A: 255})
	g.label(dst, "주의", float64(wx+26), float64(wy+15), 12, color.NRGBA{R: 255, G: 242, B: 210, A: 255})

	headline := fmt.Sprintf("부관 %s이 이미 「%s」을 보유 중입니다.", g.name(a.deputy), name)
	g.label(dst, headline, float64(wx+26)+badgeW, float64(wy+13), 15, color.NRGBA{R: 255, G: 214, B: 106, A: 255})
	body := wrapWidth("같은 특성은 중첩되지 않으므로, 부관을 바꾸지 않는 한 지금 배워도 추가 효과가 없습니다. 그래도 배우시겠습니까?", g.face(13), float64(ww-36))
	g.labelSpaced(dst, body, float64(wx+18), float64(wy+46), 13, 1.55, color.NRGBA{R: 242, G: 228, B: 208, A: 255})

	by := y + h - touchH - 18
	g.actionRow(dst, x+w-24, by,
		action{label: fmt.Sprintf("그래도 배우기 · %d", a.cost), main: true, click: func() {
			g.closeOverlay()
			g.command(core.Command{Kind: "learn", Actor: a.actor, Trait: a.trait})
		}, role: "wait"},
		action{label: "취소", click: g.closeOverlay, role: "cancel"},
	)
}
