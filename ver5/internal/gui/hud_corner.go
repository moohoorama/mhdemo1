package gui

import (
	"fmt"
	"image"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"srpg/internal/core"
	"srpg/internal/session"
)

// The corner panels stand in the two upper corners of every playing screen, each a head and a row of
// buttons that keep their places from screen to screen: the left one the place and the progress of the
// story or the battle, the right one the party and the menu (in a battle the HUD panel, which adds its tabs).
const (
	cornerHeadH = 34
	cornerBtnH  = 34
	cornerPad   = 8
	cornerGap   = 6
	cornerSlotW = 92 // the narrowest slot that still holds 장면 넘기기
	leftPanelW  = 540
	// cornerRowH is a panel's button row under its head: the rule, the padding and the buttons.
	cornerRowH = 1 + cornerPad + cornerBtnH + cornerPad
)

// cornerSlot is a button of a corner panel; a nil click draws it disabled, a toggle is a switch.
type cornerSlot struct {
	label  string
	click  func()
	toggle bool
	on     bool
	rim    func(dst *ebiten.Image, r image.Rectangle) // drawn over the button, for a guide's highlight
}

func (g *Game) cornerButton(dst *ebiten.Image, r image.Rectangle, s *cornerSlot) {
	switch {
	case s.toggle:
		g.toggleBtn(dst, r, s.label, s.on, s.click)
	default:
		g.centeredBtn(dst, r, s.label, s.click)
	}
	if s.rim != nil {
		s.rim(dst, r)
	}
}

// headTextY is where a label of the size goes to sit in the middle of a corner panel's head at top: the line box
// centred, lifted a little as the Hangul ink sits low in it.
func headTextY(top int, size float64) float64 {
	return float64(top) + (cornerHeadH-size*1.45)/2 - size*.1
}

// foldButton is a panel's fold switch, its mark pointing up while the panel is open.
func (g *Game) foldButton(dst *ebiten.Image, x, y int, folded *bool) {
	r := image.Rect(x, y+6, x+24, y+cornerHeadH-6)
	g.btn(dst, r, "", func() { *folded = !*folded })
	g.sortMark(dst, float32(r.Min.X+r.Dx()/2), float32(r.Min.Y+r.Dy()/2), !*folded, gold)
}

// foldAnim eases a corner panel's button row open and shut: k is how far open it is, 1 open and 0 folded.
type foldAnim struct {
	k, at float64
	set   bool
}

// foldK eases a toward its folded state and returns how open the panel is.
func (g *Game) foldK(a *foldAnim, folded bool) float64 {
	target := 1.0
	if folded {
		target = 0
	}
	if !a.set {
		a.k, a.set = target, true
	} else if a.k += (target - a.k) * min(1, (g.uiSeconds-a.at)*16); math.Abs(a.k-target) < .01 {
		a.k = target
	}
	a.at = g.uiSeconds
	return a.k
}

// clipTo is dst cut to r, so a panel's buttons are covered while it is part way open.
func clipTo(dst *ebiten.Image, r image.Rectangle) *ebiten.Image {
	c := image.Rect(int(float64(r.Min.X)*drawPx+drawOX), int(float64(r.Min.Y)*drawPx+drawOY), int(math.Ceil(float64(r.Max.X)*drawPx+drawOX)), int(math.Ceil(float64(r.Max.Y)*drawPx+drawOY)))
	return dst.SubImage(c.Intersect(dst.Bounds())).(*ebiten.Image)
}

// leftPanel is the panel in the upper left: on its head the fold switch, the place, the chapter and the money;
// below it the buttons the screen has, in the order given — speed, zoom, auto text, skip scene, battle objective, end
// of phase — a nil slot left out. The panel is as wide as its buttons and head need; a window too narrow wraps the buttons.
func (g *Game) leftPanel(dst *ebiten.Image, place, sub, money string, all ...*cornerSlot) {
	slots := []*cornerSlot{}
	for _, s := range all {
		if s != nil {
			slots = append(slots, s)
		}
	}
	if s := g.bugReportSlot(); s != nil {
		slots = append(slots, s)
	}
	if s := g.campaignPolicySlot(); s != nil {
		slots = append(slots, s)
	}
	if s := g.campaignSlot(); s != nil {
		slots = append(slots, s)
	}
	const slotW = (leftPanelW - 2*cornerPad - 4*cornerGap) / 5
	need := 2*cornerPad + len(slots)*slotW + max(0, len(slots)-1)*cornerGap
	head := 42 + 12.0
	if place != "" {
		head += g.width(place, 15) + 8
	}
	head += g.width(sub, 13)
	if money != "" {
		head += 16 + g.width(money, 15)
	}
	w := min(max(need, int(head)), safe.Dx()-2*edgeGap-8-infoW)
	xEdge := edgeGap
	if portrait { // a strip across the screen: the slots wrap into rows and the party's summary sits on the head
		xEdge = portraitEdgeInset
		w = safe.Dx() - 2*xEdge
	}
	btnH := cornerBtnH
	if portrait {
		btnH = touchH // 44 UI px (~73 physical px) touch-friendly top bar in portrait
	}
	rowH := 1 + cornerPad + btnH + cornerPad
	cols := max(1, min(len(slots), (w-2*cornerPad+cornerGap)/(cornerSlotW+cornerGap)))
	rows := max(1, (len(slots)+cols-1)/cols)
	k := g.foldK(&g.leftFold, g.leftFolded)
	h := cornerHeadH
	if len(slots) > 0 {
		h += int(float64(rowH+(rows-1)*(btnH+cornerGap))*k + .5)
	}
	r := image.Rect(safe.Min.X+xEdge, hudTop(), safe.Min.X+xEdge+w, hudTop()+h)
	g.window(dst, r)
	g.block(r)
	g.leftBottom = r.Max.Y
	g.foldButton(dst, r.Min.X+8, r.Min.Y, &g.leftFolded)
	x := float64(r.Min.X + 42)
	if place != "" {
		g.label(dst, place, x, headTextY(r.Min.Y, 15), 15, gold)
		x += g.width(place, 15) + 8
	}
	g.label(dst, sub, x, headTextY(r.Min.Y, 15)+2, 13, muted)
	if portrait && g.leftNote != "" {
		nx := float64(r.Max.X-12) - g.width(g.leftNote, 13)
		if money != "" {
			nx -= 16 + g.width(money, 15)
		}
		g.label(dst, g.leftNote, nx, headTextY(r.Min.Y, 15)+2, 13, muted)
	}
	if portrait && g.leftHead != nil {
		right := float64(r.Max.X - 12)
		if money != "" {
			right -= 16 + g.width(money, 15)
		}
		g.leftHead(dst, right, headTextY(r.Min.Y, 15))
	}
	if money != "" {
		if strings.HasPrefix(money, "돈 ") {
			g.moneyLabel(dst, float64(r.Max.X-12), float64(r.Min.Y+8), 15)
		} else {
			g.label(dst, money, float64(r.Max.X-12)-g.width(money, 14), headTextY(r.Min.Y, 14), 14, ink)
		}
	}
	if k == 0 || len(slots) == 0 {
		return
	}
	dst = clipTo(dst, r)
	rect(dst, float32(r.Min.X+8), float32(r.Min.Y+cornerHeadH), float32(w-16), 1, goldDim)
	sw := (w - 2*cornerPad - (cols-1)*cornerGap) / cols
	for i, s := range slots {
		sx := r.Min.X + cornerPad + i%cols*(sw+cornerGap)
		sy := r.Min.Y + cornerHeadH + 1 + cornerPad + i/cols*(btnH+cornerGap)
		g.cornerButton(dst, image.Rect(sx, sy, sx+sw, sy+btnH), s)
	}
}

// cornerButtons is the right panel's row under its head at y: the party and the menu.
func (g *Game) cornerButtons(dst *ebiten.Image, x, y int, party func()) {
	rect(dst, float32(x+8), float32(y), float32(infoW-16), 1, goldDim)
	sw := (infoW - 2*cornerPad - cornerGap) / 2
	by := y + 1 + cornerPad
	g.manageMenu(dst, image.Rect(x+cornerPad, by, x+cornerPad+sw, by+cornerBtnH),
		image.Rect(x+cornerPad+sw+cornerGap, by, x+cornerPad+2*sw+cornerGap, by+cornerBtnH), party)
}

// manageMenu draws the buttons 관리 (the party, nil while it cannot open) and 메뉴 in the rectangles given.
func (g *Game) manageMenu(dst *ebiten.Image, manage, menu image.Rectangle, party func()) {
	g.centeredBtn(dst, manage, "관리", party)
	if party != nil {
		g.manageRim(dst, manage)
	}
	g.centeredBtn(dst, menu, "메뉴", func() { g.openOverlay("menu") })
}

// manageRim lights the 관리 button while a guide sends the player into the party window.
func (g *Game) manageRim(dst *ebiten.Image, manage image.Rectangle) {
	if g.overlay() != "" {
		return
	}
	if _, _, _, ok := g.gearStep(); ok {
		g.guideRim(dst, manage)
	} else if _, ok := g.promoteGuide(); ok {
		g.promoteRim(dst, manage)
	}
}

// exploreBarH is the portrait walk's bottom bar: the 관리 and 메뉴 buttons, big enough for a thumb.
const exploreBarH = cornerPad + touchH + 8 + cornerPad

// exploreBarTop is where the bar's top edge is; it stands inside the safe area, clear of the gesture edge.
func exploreBarTop() int { return safe.Max.Y - edgeGap - exploreBarH }

// exploreBar is the bottom bar of the walk on a portrait screen.
func (g *Game) exploreBar(dst *ebiten.Image, party func()) {
	r := image.Rect(safe.Min.X+portraitEdgeInset, exploreBarTop(), safe.Max.X-portraitEdgeInset, safe.Max.Y-edgeGap)
	g.window(dst, r)
	g.block(r)
	sw := (r.Dx() - 2*cornerPad - cornerGap) / 2
	y0, y1 := r.Min.Y+cornerPad, r.Max.Y-cornerPad
	g.manageMenu(dst, image.Rect(r.Min.X+cornerPad, y0, r.Min.X+cornerPad+sw, y1),
		image.Rect(r.Min.X+cornerPad+sw+cornerGap, y0, r.Max.X-cornerPad, y1), party)
}

// rightPanel is the panel in the upper right of the screens without the battle's HUD panel: a summary of the
// party on its head and the fold switch at its end, the party and the menu below. It gives its bottom.
func (g *Game) rightPanel(dst *ebiten.Image, summary string, party func()) int {
	k := g.foldK(&g.hudFold, g.hudFolded)
	r := image.Rect(safe.Max.X-edgeGap-infoW, hudTop(), safe.Max.X-edgeGap, hudTop()+cornerHeadH+int(cornerRowH*k+.5))
	g.window(dst, r)
	g.block(r)
	g.label(dst, summary, float64(r.Min.X+12), float64(r.Min.Y+10), 13, muted)
	g.foldButton(dst, r.Max.X-32, r.Min.Y, &g.hudFolded)
	if k > 0 {
		g.cornerButtons(clipTo(dst, r), r.Min.X, r.Min.Y+cornerHeadH, party)
	}
	return r.Max.Y
}

func (g *Game) speedSlot() *cornerSlot {
	if g.holdFast {
		return &cornerSlot{label: fmt.Sprintf("배속 ×%d", int(g.holdFastSpeed())), toggle: true, on: true, click: func() { g.setSpeed(nextSpeed[g.speed]) }}
	}
	return &cornerSlot{label: fmt.Sprintf("배속 ×%d", g.speed), click: func() { g.setSpeed(nextSpeed[g.speed]) }}
}

// zoomSlot steps the camera through the zooms as the wheel does; nil click while the camera waits.
func (g *Game) zoomSlot(locked bool) *cornerSlot {
	cur := g.zoom
	if g.zoomT < .5 {
		cur = g.zoomTo
	}
	s := &cornerSlot{label: fmt.Sprintf("확대 %d배", int(math.Round(cur)))}
	if !locked {
		s.click = func() {
			steps := g.zoomSteps()
			next := steps[0]
			for _, z := range steps {
				if z > cur+.01 {
					next = z
					break
				}
			}
			g.setZoom(next)
		}
	}
	return s
}

func (g *Game) autoSlot() *cornerSlot {
	s := g.S.Settings
	return &cornerSlot{label: "자동 넘김", toggle: true, on: s.AutoText, click: func() {
		s.AutoText = !s.AutoText
		g.request(session.Request{Op: "settings", Settings: &s})
	}}
}

// skipGuard is how long clicks wait after a skip stops, so a second press does not run on into the next scene.
const skipGuard = 1.0

// skipSlot skips the rest of the scene on screen.
func (g *Game) skipSlot() *cornerSlot {
	s := &cornerSlot{label: "장면 넘기기"}
	if g.scene != nil && g.skipping == nil && g.uiSeconds >= g.skipUntil {
		s.click = func() { g.skipping = g.scene.def }
	}
	return s
}

func (g *Game) goalSlot() *cornerSlot {
	return &cornerSlot{label: "전투 목표", click: g.openObjective}
}

// chapterName is "N장" for the chapter holding the node, or nothing.
func (g *Game) chapterName(node string) string {
	if n := g.S.Data.ChapterNumber(node); n > 0 {
		return fmt.Sprintf("%d장", n)
	}
	return ""
}

// partySummary is the right panel's head outside a battle: how many officers and kinds of things the party has.
func (g *Game) partySummary(o core.Observation) string {
	return fmt.Sprintf("장수 %d · 소지품 %d", len(g.roster(o)), len(g.belongings(o)))
}

// storyPanels are the corner panels of the story: a scene's place (its node's, else its map's) or the walk's, its chapter, and on the walk the
// money; the zoom only on the walk, where no scene sets the camera, and the skip only in a scene.
func (g *Game) storyPanels(dst *ebiten.Image, o core.Observation) {
	solidInk := g.scene != nil && g.scene.ink != nil && g.scene.ink.def.Solid
	place, money := "", ""
	var zoom, skip *cornerSlot
	if o.Dialogue.Kind == "explore" && g.explore != nil {
		place = g.S.Engine.ExploreFile().Areas[g.explore.area].Name
		money = fmt.Sprintf("돈 %d", o.Money)
		zoom = g.zoomSlot(false)
	} else if g.scene != nil {
		if o.Place != "" { // the scene node's own name for where it happens
			place = o.Place
		} else if art := g.mapArt(g.scene.def.Map); art != nil {
			place, _, _ = strings.Cut(art.Name, "(")
			place = strings.TrimSpace(place)
		}
		if g.show != nil && g.show.place() != "" { // the flood's shots up at the dam
			place = g.show.place()
		}
		skip = g.skipSlot()
	}
	walking := o.Dialogue.Kind == "explore" && g.explore != nil
	if portrait && walking {
		g.leftNote = g.partySummary(o)
	}
	g.leftPanel(dst, place, g.chapterName(o.Node), money, g.speedSlot(), zoom, g.autoSlot(), skip)
	g.leftNote = ""
	if solidInk {
		return
	}
	var party func()
	if walking && g.explore.talk == nil {
		party = func() { g.openOverlay("party") }
	}
	switch {
	case !portrait:
		g.rightPanel(dst, g.partySummary(o), party)
	case walking && g.explore.talk == nil:
		g.exploreBar(dst, party)
	}
}

// battleLeftPanel is the left panel of a battle and of its deployment, where the head counts who is placed. A
// battle's lines pass on their own, so it has no auto text; end is the battle's 진영 종료, nil in the deployment.
func (g *Game) battleLeftPanel(dst *ebiten.Image, o core.Observation, sub string, end *cornerSlot) {
	weather := ""
	w, wd := o.Weather, o.WindDir
	if w == "" && o.Map != nil {
		w = o.Map.Weather
	}
	if wd == "" && o.Map != nil {
		wd = o.Map.WindDir
	}
	if name := core.WeatherDisplayName(w, wd); name != "" {
		weather = "기상 · " + name
	}
	slots := []*cornerSlot{g.speedSlot(), g.zoomSlot(g.cameraLocked()), g.goalSlot(), end}
	if portrait && end != nil { // portrait top strip: 배속 · 목표 · 위협 · 지도 · 관리 · 메뉴 (진영 종료 lives in the fixed thumb dock)
		slots = []*cornerSlot{
			g.speedSlot(),
			g.goalSlot(),
			{label: "위협", toggle: true, on: g.threatAll, click: func() { g.threatAll = !g.threatAll }},
			{label: "지도", toggle: true, on: g.layers.miniShow, click: func() { g.layers.miniShow = !g.layers.miniShow }},
			{label: "관리", click: func() { g.openOverlay("roster") }, rim: g.manageRim},
			{label: "메뉴", click: func() { g.openOverlay("menu") }},
		}
		g.leftHead = func(dst *ebiten.Image, right, y float64) { g.battleHeadRight(dst, g.player.shownTurn(o), right, y) }
		defer func() { g.leftHead = nil }()
	}
	g.leftPanel(dst, g.S.Data.Stages[o.Stage].Name, sub, weather, slots...)
}

// endSlot is 진영 종료, pressable on the player's turn once the playback is done.
func (g *Game) endSlot(o core.Observation) *cornerSlot {
	s := &cornerSlot{label: "진영 종료"}
	if !g.busy() && o.Phase == "battle" && o.Turn == "ally" {
		s.click = g.endPhase
	}
	return s
}
