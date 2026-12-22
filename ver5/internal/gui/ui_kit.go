package gui

import (
	"fmt"
	"image"
	"image/color"
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"srpg/internal/content"
	"srpg/internal/core"
)

// The officer, unit and trait screens are laid out for a 914×411 phone (UI px as dp): whatever is pressed is at
// least touchH high, text is 14 (names 16, the smallest 12), and the buttons of what to do sit in one row at the
// bottom right, the main one last (docs/plan-party-ui.md).
const (
	touchH    = 48
	listRowH  = 56
	chipH     = 40
	sheetMax  = 960
	sheetMaxH = 720
)

var (
	selBg    = color.NRGBA{R: 58, G: 42, B: 30, A: 255}
	cardBg   = color.NRGBA{R: 60, G: 36, B: 28, A: 255}
	cardRim  = color.NRGBA{R: 74, G: 56, B: 40, A: 255}
	faintInk = color.NRGBA{R: 125, G: 115, B: 102, A: 255}
	pillOut  = color.NRGBA{R: 74, G: 58, B: 28, A: 255}
	pillDep  = color.NRGBA{R: 35, G: 56, B: 74, A: 255}
	depRim   = color.NRGBA{R: 106, G: 154, B: 192, A: 255}
	depInk   = color.NRGBA{R: 207, G: 227, B: 242, A: 255}
)

// sheetWindows are the windows that fill the screen up to sheetMax×sheetMaxH, with no title plate and no 닫기 at the
// top: they close from their own action row.
var sheetWindows = map[string]bool{"party": true, "unit": true, "deputy": true, "equipment": true}

// sheetNarrowW is the width under which a sheet gives up its left list and right detail for one view at a time or
// one above the other: a phone held upright.
const sheetNarrowW = 760

// sheetNarrow tells whether a sheet window w wide is laid out for a screen held upright: any portrait screen, however
// wide (an unfolded foldable), and a window too narrow for two columns.
func sheetNarrow(w int) bool { return portrait || w < sheetNarrowW }

// sheetSize is the sheet windows' size: up to sheetMax×sheetMaxH, and a narrow one as tall as the screen allows.
func sheetSize() (int, int) {
	room := safeHeight() - 16
	w, h := min(uiW-16, sheetMax), min(room, sheetMaxH)
	if sheetNarrow(w) {
		h = room
	}
	return w, h
}

// sortieRect is the sortie preparation's window: the whole safe area less a thin margin, since no map lies behind it.
func sortieRect() image.Rectangle {
	r := safe
	if r.Empty() {
		r = image.Rect(0, 0, uiW, uiH)
	}
	return r.Inset(8)
}

// safeHeight is the height of the safe area, the screen's when none is set.
func safeHeight() int {
	if safe.Empty() {
		return uiH
	}
	return safe.Dy()
}

// mBtn is a button of the phone layout: wood-textured with a 9-slice carved rim, gold accent when main.
func (g *Game) mBtn(dst *ebiten.Image, r image.Rectangle, label string, main bool, click func()) {
	fg, sz := g.btnFace(dst, r, label, click)
	if main && click != nil {
		fg = gold
		if g.assets != nil && g.assets.BtnRim != nil {
			var cs ebiten.ColorScale
			cs.Scale(float32(gold.R)/180, float32(gold.G)/180, float32(gold.B)/180, 1)
			nineSliceTinted(dst, g.assets.BtnRim, 8, 5, r, cs)
		} else {
			strokeRect(dst, float32(r.Min.X)+.5, float32(r.Min.Y)+.5, float32(r.Dx()-1), float32(r.Dy()-1), 1.5, gold)
		}
	}
	if r.Dy() >= 28 {
		sz = 15
	}
	tx := float64(r.Min.X) + (float64(r.Dx())-g.width(label, sz))/2
	ty := float64(r.Min.Y) + (float64(r.Dy())-sz*1.45)/2
	g.label(dst, label, tx, ty+1, sz, color.NRGBA{10, 7, 4, 110})
	g.label(dst, label, tx, ty, sz, fg)
}

// roleBtn draws a semantic-colored wood-textured 9-slice button ("item" green, "gold" slate-blue,
// "deputy" deputy-blue, "atk" crimson, "wait" amber, "info" neutral slate, "cancel" dark charcoal, "end" warm crimson).
func (g *Game) roleBtn(dst *ebiten.Image, r image.Rectangle, label, tag, role string, click func()) {
	g.roleBtnStyled(dst, r, label, tag, role, false, click)
}

func (g *Game) roleBtnStyled(dst *ebiten.Image, r image.Rectangle, label, tag, role string, goldRim bool, click func()) {
	if tag == "" {
		tag = label
	}
	baseC, rimC, titleC := uiTheme.BtnBg, uiTheme.BtnRim, ink
	switch role {
	case "item":
		baseC, rimC, titleC = uiTheme.ItemBg, uiTheme.ItemRim, uiTheme.ItemTitle
	case "gold":
		baseC, rimC, titleC = uiTheme.GoldBg, uiTheme.GoldRim, uiTheme.GoldTitle
	case "deputy":
		baseC, rimC, titleC = color.NRGBA{R: 34, G: 62, B: 86, A: 255}, depRim, depInk
	case "atk":
		baseC, rimC, titleC = uiTheme.AtkBg, uiTheme.AtkRim, uiTheme.AtkTitle
	case "wait":
		baseC, rimC, titleC = uiTheme.WaitBg, uiTheme.WaitRim, uiTheme.WaitTitle
	case "info":
		baseC, rimC, titleC = uiTheme.InfoBg, uiTheme.InfoRim, uiTheme.InfoTitle
	case "cancel":
		baseC, rimC, titleC = uiTheme.CancelBg, uiTheme.CancelRim, uiTheme.CancelTitle
	case "end":
		baseC, rimC, titleC = uiTheme.EndBg, uiTheme.EndRim, uiTheme.EndTitle
	}
	if click != nil {
		g.addButton(r, tag, click)
		if goldRim {
			rimC = gold
		}
		if hovered(r) {
			rimC = gold
		}
	} else {
		baseC, rimC, titleC = uiTheme.BtnDisabled, uiTheme.WellRim, uiTheme.BtnDisFg
	}
	var tex *ebiten.Image
	var mean float64
	if g.assets != nil {
		tex, mean = g.assets.BtnWood, g.assets.BtnWoodMean
	}
	rect(dst, float32(r.Min.X+1), float32(r.Min.Y+2), float32(r.Dx()), float32(r.Dy()), color.NRGBA{A: 72})
	g.texturedFill(dst, r, tex, mean, baseC, 1)
	if g.assets != nil && g.assets.BtnRim != nil {
		var cs ebiten.ColorScale
		cs.Scale(float32(rimC.R)/180, float32(rimC.G)/180, float32(rimC.B)/180, float32(rimC.A)/255)
		nineSliceTinted(dst, g.assets.BtnRim, 8, 5, r, cs)
	} else {
		strokeRect(dst, float32(r.Min.X)+.5, float32(r.Min.Y)+.5, float32(r.Dx()-1), float32(r.Dy()-1), 1, rimC)
	}
	sz := 14.0
	if r.Dy() >= 42 {
		sz = 15.0
	} else if r.Dy() < 30 {
		sz = 12.0
	}
	tx := float64(r.Min.X) + (float64(r.Dx())-g.width(label, sz))/2
	ty := float64(r.Min.Y) + (float64(r.Dy())-sz*1.45)/2
	g.label(dst, label, tx, ty+1, sz, color.NRGBA{10, 7, 4, 110})
	g.label(dst, label, tx, ty, sz, titleC)
}

// action is one button of an action row; a nil click draws it disabled.
type action struct {
	label string
	main  bool
	click func()
	role  string // optional semantic role for roleBtn ("item", "deputy", "atk", "wait", "info", "cancel", "end")
}

// actionBtn draws one action button using its semantic role when set, else mBtn.
func (g *Game) actionBtn(dst *ebiten.Image, r image.Rectangle, label string, a action) {
	if a.role != "" {
		g.roleBtnStyled(dst, r, label, a.label, a.role, a.main, a.click)
		return
	}
	g.mBtn(dst, r, label, a.main, a.click)
}

// actionRow draws the actions in a row touchH high ending at right, y, the last one rightmost, and gives the row's
// left edge.
func (g *Game) actionRow(dst *ebiten.Image, right, y int, acts ...action) int {
	x := right
	for i := len(acts) - 1; i >= 0; i-- {
		a := acts[i]
		w := max(96, int(g.width(a.label, 15))+36)
		g.actionBtn(dst, image.Rect(x-w, y, x, y+touchH), a.label, a)
		x -= w + 8
	}
	return x + 8
}

// closeGap is the space between 닫기 and the actions to its left.
const closeGap = 30

// closeRow is a window's bottom row ending at right, y: 닫기 always at the far right in dark cancel style, and left
// of it, across a divider, the window's actions, the main one nearest 닫기. It gives the row's left edge.
func (g *Game) closeRow(dst *ebiten.Image, right, y int, close func(), acts ...action) int {
	return g.endRow(dst, right, y, "닫기", close, acts...)
}

// endRow is closeRow with another word than 닫기 at the far right, 취소 where 닫기 could be read as going ahead.
func (g *Game) endRow(dst *ebiten.Image, right, y int, end string, close func(), acts ...action) int {
	if g.rowSpan > 0 {
		labels := actionLabels(end, acts)
		rects := g.spanRects(right-g.rowSpan, right, y, labels)
		for i, a := range acts {
			g.actionBtn(dst, rects[i], ellipsis(g, a.label, 15, rects[i].Dx()-12), a)
		}
		last := rects[len(rects)-1]
		g.roleBtn(dst, last, end, end, "cancel", close)
		return rects[0].Min.X
	}
	g.roleBtn(dst, image.Rect(right-96, y, right, y+touchH), end, end, "cancel", close)
	if len(acts) == 0 {
		return right - 96
	}
	sepX := float32(right - 96 - closeGap/2)
	rect(dst, sepX, float32(y+8), 1, float32(touchH-16), goldDim)
	return g.actionRow(dst, right-96-closeGap, y, acts...)
}

// actionLabels are the labels of a bottom row: the actions, then the end button.
func actionLabels(end string, acts []action) []string {
	labels := make([]string, 0, len(acts)+1)
	for _, a := range acts {
		labels = append(labels, a.label)
	}
	return append(labels, end)
}

// spanRects lays a bottom row's buttons across left to right, each as wide as its label asks for and the spare room
// shared by those widths, so a narrow sheet's row has no gap on its left.
func (g *Game) spanRects(left, right, y int, labels []string) []image.Rectangle {
	const gap = 8
	nat := make([]float64, len(labels))
	sum := 0.0
	for i, l := range labels {
		nat[i] = max(64, g.width(l, 15)+28)
		sum += nat[i]
	}
	k := (float64(right-left-gap*(len(labels)-1)) / sum)
	out := make([]image.Rectangle, len(labels))
	x := float64(left)
	for i := range labels {
		w := nat[i] * k
		out[i] = image.Rect(int(math.Round(x)), y, int(math.Round(x+w)), y+touchH)
		x += w + gap
	}
	out[len(out)-1].Max.X = right
	return out
}

// tabRow draws tabs touchH high from x, y; the one on is gold and underlined. It gives the right edge.
func (g *Game) tabRow(dst *ebiten.Image, x, y int, labels []string, on int, pick func(int)) int {
	for i, l := range labels {
		w := max(72, int(g.width(l, 15))+28)
		r := image.Rect(x, y, x+w, y+touchH)
		fg := muted
		if i == on {
			bg := color.NRGBA{R: 46, G: 32, B: 25, A: 255}
			if portrait {
				bg = color.NRGBA{R: 38, G: 42, B: 47, A: 255}
			}
			rect(dst, float32(r.Min.X), float32(r.Min.Y), float32(w), touchH, bg)
			rect(dst, float32(r.Min.X), float32(r.Max.Y-3), float32(w), 3, gold)
			fg = gold
		} else if pick != nil {
			i := i
			g.addButton(r, l, func() { pick(i) })
			if hovered(r) {
				rect(dst, float32(r.Min.X), float32(r.Min.Y), float32(w), touchH, color.NRGBA{R: 255, G: 240, B: 210, A: 14})
			}
		}
		g.label(dst, l, float64(r.Min.X)+(float64(w)-g.width(l, 15))/2, float64(r.Min.Y)+(touchH-15*1.45)/2, 15, fg)
		x += w
	}
	return x
}

// wheelArea is a scroll area: a list the wheel and the press scroll while the pointer is over it, with its rows
// of rowH px. The buttons drawn from begin to end (indexes into g.buttons) belong to it: a press on one is held
// as a tap or a drag (pressButton).
type wheelArea struct {
	r        image.Rectangle
	l        *tableList
	rowH     int
	horiz    bool
	from, to int
}

// beginScroll opens the vertical scroll area r of l. The returned index is for endScroll, which closes the buttons the area owns.
func (g *Game) beginScroll(r image.Rectangle, l *tableList, rowH int) int {
	g.wheelAreas = append(g.wheelAreas, wheelArea{r: unframed(r), l: l, rowH: rowH, from: len(g.buttons)})
	return len(g.wheelAreas) - 1
}

// beginHScroll opens a horizontal drag-scroll area r of l with card pitch stepW.
func (g *Game) beginHScroll(r image.Rectangle, l *tableList, stepW int) int {
	g.wheelAreas = append(g.wheelAreas, wheelArea{r: unframed(r), l: l, rowH: max(1, stepW), horiz: true, from: len(g.buttons)})
	return len(g.wheelAreas) - 1
}

// pressArea holds a press at (x, y) on the innermost scroll area under it, where no button took the press: a drag
// scrolls it and a release picks nothing. It reports whether an area was under the press.
func (g *Game) pressArea(x, y int) bool {
	for k := len(g.wheelAreas) - 1; k >= 0; k-- {
		if a := g.wheelAreas[k]; image.Pt(x, y).In(a.r) {
			g.pressTableAxis(a.l, a.rowH, a.horiz, nil)
			return true
		}
	}
	return false
}

// endScroll closes the area begun at i.
func (g *Game) endScroll(i int) { g.wheelAreas[i].to = len(g.buttons) }

// scrollAreaOf is the innermost scroll area that owns button i, nil for a button outside every area.
func (g *Game) scrollAreaOf(i int) *wheelArea {
	for k := len(g.wheelAreas) - 1; k >= 0; k-- {
		if a := &g.wheelAreas[k]; i >= a.from && i < a.to {
			return a
		}
	}
	return nil
}

// pressButton handles a press on button i: a button in a scroll area is held until the press is let go (a tap runs
// it, a drag scrolls), any other runs at once.
func (g *Game) pressButton(i int) {
	b := g.buttons[i]
	if a := g.scrollAreaOf(i); a != nil && !b.grab {
		g.pressTableAxis(a.l, a.rowH, a.horiz, func() { g.runButton(b) })
		return
	}
	g.runButton(b)
}

// runButton is a button's click with its sound: the refusal of a denied row or the select sound.
func (g *Game) runButton(b button) {
	if b.denied {
		g.sfx("ui-denied")
	}
	if b.click == nil {
		return
	}
	before := g.sfxCalls
	b.click()
	g.sfxUnless(before, "ui-select")
}

// updateWheelLists scrolls the innermost list under the pointer by the wheel.
func (g *Game) updateWheelLists() bool {
	_, wheel := ebiten.Wheel()
	if wheel == 0 {
		return false
	}
	x, y := cursorPos()
	for k := len(g.wheelAreas) - 1; k >= 0; k-- {
		if a := g.wheelAreas[k]; image.Pt(x, y).In(a.r) {
			a.l.scroll(wheel)
			return true
		}
	}
	return false
}

// listRows draws the rows of a list n long in r, rowH each from l.top: draw paints row i in rr, a press on it
// that is let go without dragging picks it, and dragging, the wheel or the scrollbar on the right (shown when
// the rows do not all fit) scrolls. A button draw adds inside the row (a status pill) is registered after the
// row's own and so takes the press first.
func (g *Game) listRows(dst *ebiten.Image, l *tableList, r image.Rectangle, n, rowH int, draw func(i int, rr image.Rectangle), pick func(i int)) {
	fit := max(1, r.Dy()/rowH)
	l.top = max(0, min(l.top, n-fit))
	l.end = max(0, n-fit)
	right := r.Max.X
	if n > fit {
		right -= tableBarW + 4
	}
	area := g.beginScroll(r, l, rowH)
	for i := l.top; i < n && i < l.top+fit; i++ {
		rr := image.Rect(r.Min.X, r.Min.Y+(i-l.top)*rowH, right, r.Min.Y+(i-l.top+1)*rowH)
		if pick != nil {
			i := i
			g.addButton(rr, "", func() { pick(i) })
		}
		draw(i, rr)
	}
	if n > fit {
		g.tableBar(dst, l, image.Rect(r.Max.X-tableBarW, r.Min.Y+2, r.Max.X, r.Min.Y+fit*rowH-2), fit, n)
	}
	g.endScroll(area)
}

// rowBack paints a list row's ground: picked rows lit with a gold bar on the left, and the line under every row.
func rowBack(dst *ebiten.Image, rr image.Rectangle, picked bool) {
	if picked {
		rect(dst, float32(rr.Min.X), float32(rr.Min.Y), float32(rr.Dx()), float32(rr.Dy()), uiTheme.SelBg)
		rect(dst, float32(rr.Min.X), float32(rr.Min.Y), 4, float32(rr.Dy()), gold)
	}
	rect(dst, float32(rr.Min.X), float32(rr.Max.Y-1), float32(rr.Dx()), 1, cardRim)
}

// pickedBack paints a list row's ground and, when the player picked it, the selection rim inside it.
func (g *Game) pickedBack(dst *ebiten.Image, rr image.Rectangle, picked bool) {
	rowBack(dst, rr, false)
	if picked {
		g.selectRim(dst, rr.Inset(rimOut))
	}
}

// depBand paints the ground of a row that serves or will serve as a deputy: blue, with a blue band on the left.
func depBand(dst *ebiten.Image, rr image.Rectangle) {
	rect(dst, float32(rr.Min.X), float32(rr.Min.Y), float32(rr.Dx()), float32(rr.Dy()-1), pillDep)
	rect(dst, float32(rr.Min.X), float32(rr.Min.Y), 4, float32(rr.Dy()-1), depRim)
}

// depPlate is a small blue plate 20 high with s at 12 from x, y, the mark of a deputy; it gives its width.
func (g *Game) depPlate(dst *ebiten.Image, s string, x, y float64) float64 {
	w := g.width(s, 12) + 12
	rect(dst, float32(x), float32(y), float32(w), 20, pillDep)
	strokeRect(dst, float32(x)+.5, float32(y)+.5, float32(w-1), 19, 1, depRim)
	g.label(dst, s, x+6, y+(20-12*1.45)/2, 12, depInk)
	return w
}

// officerRow is an officer's list row in two lines: the face, the name and level over the class and a note on the
// right. A deputy's row is blue; beside the name a blue plate says whose deputy it is (unless the row's own pill
// says so, served) or which deputy the officer leads. It gives where the class ends, for what the row adds after it.
func (g *Game) officerRow(dst *ebiten.Image, o core.Observation, rr image.Rectangle, c core.Character, picked bool, note string, noteC color.Color) float64 {
	g.officerGround(dst, o, rr, c.ID, picked)
	return g.officerLines(dst, o, rr, c, false, note, noteC)
}

// officerGround paints an officer row's ground: blue when the officer is a deputy, rimmed when picked.
func (g *Game) officerGround(dst *ebiten.Image, o core.Observation, rr image.Rectangle, id string, picked bool) {
	rowBack(dst, rr, false)
	if g.servedBy(o, id) != "" {
		depBand(dst, rr)
	}
	if picked {
		g.selectRim(dst, rr.Inset(rimOut))
	}
}

// officerLines is officerRow without the ground; served leaves out whose deputy the officer is.
func (g *Game) officerLines(dst *ebiten.Image, o core.Observation, rr image.Rectangle, c core.Character, served bool, note string, noteC color.Color) float64 {
	lead := g.servedBy(o, c.ID)
	x, y := float64(rr.Min.X+12), float64(rr.Min.Y)
	right := float64(rr.Max.X - 12)
	g.portrait(dst, c.ID, c.Class, x, y+8, 40)
	name := g.name(c.ID)
	g.label(dst, name, x+50, y+6, 16, ink)
	lv := fmt.Sprintf("Lv%d", c.Level)
	g.label(dst, lv, right-g.width(lv, 12), y+10, 12, muted)
	plate := ""
	switch {
	case lead != "" && !served:
		plate = "부관 · " + g.name(lead)
	case c.Deputy != "":
		plate = "부관 " + g.name(c.Deputy)
	}
	if px := x + 58 + g.width(name, 16); plate != "" {
		if room := int(right - g.width(lv, 12) - 8 - px - 12); room > 24 {
			g.depPlate(dst, ellipsis(g, plate, 12, room), px, y+9)
		}
	}
	w := g.classRank(dst, c.Def, c.Class, c.Level, "", x+50, y+31, 12, muted)
	if note != "" {
		g.label(dst, note, right-g.width(note, 12), y+31, 12, noteC)
	}
	return x + 50 + w
}

// Small trait chips show what a deputy brings: 30 high on lines 36 apart, wrapping, and when they do not all fit,
// a last chip "+n" that shows them all (then "접기").
const (
	smallChipH     = 30
	smallChipPitch = 36
)

// idleChip fills a held trait's chip while the unit lacks what the trait needs.
var idleChip = color.NRGBA{R: 38, G: 36, B: 35, A: 255}

func (g *Game) smallChipW(name string) int {
	return int(math.Ceil(8 + 18 + 5 + g.width(name, 13) + 10))
}

func (g *Game) smallChipWFor(id, name string) int {
	w := float64(g.smallChipW(name))
	if id != "" {
		if fam := g.S.Data.TraitFamily(id); len(fam) > 1 {
			w += 5 + stagePipsWidth(len(fam))
		}
	}
	return int(math.Ceil(w))
}

func (g *Game) heldTraitEntry(id string) traitEntry {
	stage := g.S.Data.TraitStage(id)
	maxSt := 0
	if fam := g.S.Data.TraitFamily(id); len(fam) > 1 {
		maxSt = len(fam)
	}
	return traitEntry{id: id, stage: stage, maxStage: maxSt, have: true}
}

// smallChipAt is a placed chip: its trait, or "" for the chip that shows more or fewer, and where, from y 0.
type smallChipAt struct {
	id, label string
	r         image.Rectangle
}

// layoutSmallChips places the chips of ids from x0 to right on at most lines lines, the "+n" chip last when some
// are left out; when all, every chip on as many lines as they take, then "접기" (when fold) if they take more than
// lines. It gives the chips and the lines used.
func (g *Game) layoutSmallChips(ids []string, x0, right, lines int, all, fold bool) ([]smallChipAt, int) {
	place := func(labels []string, keys []string) ([]smallChipAt, int) {
		out := []smallChipAt{}
		x, line := x0, 0
		for i, l := range labels {
			w := g.smallChipWFor(keys[i], l)
			if keys[i] == "" {
				w -= 18 + 5
			}
			if x+w > right && x > x0 {
				x, line = x0, line+1
			}
			out = append(out, smallChipAt{keys[i], l, image.Rect(x, line*smallChipPitch, x+w, line*smallChipPitch+smallChipH)})
			x += w + 6
		}
		return out, line + 1
	}
	names := make([]string, len(ids))
	for i, id := range ids {
		names[i] = g.traitName(id)
	}
	out, used := place(names, ids)
	if used <= lines {
		return out, used
	}
	if all {
		if fold {
			return place(append(names, "접기"), append(slices.Clone(ids), ""))
		}
		return out, used
	}
	for n := len(ids) - 1; n >= 0; n-- {
		more := fmt.Sprintf("+%d", len(ids)-n)
		out, used = place(append(slices.Clone(names[:n]), more), append(slices.Clone(ids[:n]), ""))
		if used <= lines {
			return out, used
		}
	}
	return out, used
}

// smallChips draws the chips laid out by layoutSmallChips from r's top left within r's width: pressing a trait
// calls press, pressing "+n" or "접기" calls toggle. It gives the height used and the chips where they were drawn.
func (g *Game) smallChips(dst *ebiten.Image, ids []string, r image.Rectangle, lines int, all bool, idle func(id string) bool, toggle func(), press func(id string)) (int, []smallChipAt) {
	chips, used := g.layoutSmallChips(ids, r.Min.X, r.Max.X, lines, all, toggle != nil)
	for i := range chips {
		chips[i].r = chips[i].r.Add(image.Pt(0, r.Min.Y))
		c := chips[i]
		cr := c.r
		rect(dst, float32(cr.Min.X), float32(cr.Min.Y), float32(cr.Dx()), smallChipH, color.NRGBA{R: 46, G: 32, B: 25, A: 255})
		hit := image.Rect(cr.Min.X, cr.Min.Y-(smallChipPitch-smallChipH)/2, cr.Max.X, cr.Max.Y+(smallChipPitch-smallChipH)/2)
		ty := float64(cr.Min.Y) + (smallChipH-13*1.45)/2
		if c.id == "" {
			strokeRect(dst, float32(cr.Min.X)+.5, float32(cr.Min.Y)+.5, float32(cr.Dx()-1), smallChipH-1, 1, muted)
			g.label(dst, c.label, float64(cr.Min.X+8), ty, 13, muted)
			if toggle != nil {
				g.addButton(hit, c.label, toggle)
			}
			continue
		}
		fam := g.S.Data.TraitFamily(c.id)
		st := g.S.Data.TraitStage(c.id)
		if idle != nil && idle(c.id) {
			rect(dst, float32(cr.Min.X), float32(cr.Min.Y), float32(cr.Dx()), smallChipH, idleChip)
			strokeRect(dst, float32(cr.Min.X)+.5, float32(cr.Min.Y)+.5, float32(cr.Dx()-1), smallChipH-1, 1, muted)
			g.drawDimmedTraitIcon(dst, c.id, float64(cr.Min.X+8), float64(cr.Min.Y)+(smallChipH-18)/2, 18)
			g.label(dst, c.label, float64(cr.Min.X+31), ty, 13, faintInk)
		} else {
			drawTierChipFrame(dst, cr, st, false)
			g.traitIconOf(dst, c.id, float64(cr.Min.X+8), float64(cr.Min.Y)+(smallChipH-18)/2, 18)
			g.label(dst, c.label, float64(cr.Min.X+31), ty, 13, tierTextColor(st))
		}
		if len(fam) > 1 {
			drawStagePips(dst, float64(cr.Min.X+31)+g.width(c.label, 13)+5, float64(cr.Min.Y)+smallChipH/2, st, len(fam))
		}
		if press != nil {
			id := c.id
			g.addButton(hit, c.label, func() { press(id) })
		}
	}
	return used*smallChipPitch - (smallChipPitch - smallChipH), chips
}

// card paints a framed panel: a drop shadow, the ruyi clouds at half contrast on a red-brown, a gold rim and
// inside it a dark line and a faint gold one.
func (g *Game) card(dst *ebiten.Image, r image.Rectangle) {
	x, y, w, h := float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy())
	bg := uiTheme.CardBg
	rect(dst, x, y+h, w, 3, color.NRGBA{A: 90})
	g.ruyiPanel(dst, float64(x), float64(y), float64(w), float64(h), bg, .5)
	strokeRect(dst, x+.5, y+.5, w-1, h-1, 1, goldDim)
	strokeRect(dst, x+2.5, y+2.5, w-5, h-5, 3, color.NRGBA{A: 70})
	strokeRect(dst, x+4.5, y+4.5, w-9, h-9, 1, color.NRGBA{R: 226, G: 182, B: 93, A: 46})
}

// dashedRect strokes r with a dashed line, for what can be learned.
func dashedRect(dst *ebiten.Image, r image.Rectangle, c color.Color) {
	x0, y0, x1, y1 := float32(r.Min.X), float32(r.Min.Y), float32(r.Max.X-1), float32(r.Max.Y-1)
	for x := x0; x < x1; x += 6 {
		w := min(3, x1-x)
		rect(dst, x, y0, w, 1, c)
		rect(dst, x, y1, w, 1, c)
	}
	for y := y0; y < y1; y += 6 {
		h := min(3, y1-y)
		rect(dst, x0, y, 1, h, c)
		rect(dst, x1, y, 1, h, c)
	}
}

// traitChipW is how wide a trait chip is: the icon, the name, optional stage pips, cost (when not held or upgradeable), and a deputy badge.
func (g *Game) traitChipW(e traitEntry) int {
	w := 10 + traitIconSize + 6 + g.width(g.traitName(e.id), 14) + 12
	if e.maxStage > 1 {
		w += 6 + stagePipsWidth(e.maxStage)
	}
	if !e.have {
		w += g.width(fmt.Sprint(e.cost), 12) + 6
	} else if e.nextID != "" && e.affordable {
		w += 10 + g.width(fmt.Sprint(e.cost), 11) + 6
	}
	if e.deputy {
		w += g.width("부관", 11) + 18
	}
	return int(math.Ceil(w))
}

// traitChip draws a trait at x, y in a band touchH high, chipH of it seen: held ones use the game-harmonized
// lacquer (1단) / celadon-silver (2단) / cinnabar-gold (3단) frame + crisp square stage pips while keeping
// the category icon colour intact.
func (g *Game) traitChip(dst *ebiten.Image, x, y int, e traitEntry, picked bool, click func()) int {
	w := g.traitChipW(e)
	r := image.Rect(x, y+(touchH-chipH)/2, x+w, y+(touchH+chipH)/2)
	fg, costC := faintInk, faintInk
	switch {
	case e.have && e.idle:
		rect(dst, float32(r.Min.X), float32(r.Min.Y), float32(w), chipH, idleChip)
		strokeRect(dst, float32(r.Min.X)+.5, float32(r.Min.Y)+.5, float32(w-1), chipH-1, 1, muted)
	case e.have:
		drawTierChipFrame(dst, r, e.stage, hovered(r))
		fg, costC = tierTextColor(e.stage), ink
	case e.affordable && e.deputy && !e.deputyStack:
		rect(dst, float32(r.Min.X), float32(r.Min.Y), float32(w), chipH, color.NRGBA{R: 35, G: 56, B: 74, A: 215})
		dashedRect(dst, r, depRim)
		fg, costC = depInk, color.NRGBA{R: 172, G: 204, B: 228, A: 255}
	case e.affordable:
		dashedRect(dst, r, good)
		fg, costC = good, good
	}
	if picked {
		strokeRect(dst, float32(r.Min.X)-3, float32(r.Min.Y)-3, float32(w+6), chipH+6, 2, color.NRGBA{R: 255, G: 248, B: 225, A: 230})
	}
	iy := float64(r.Min.Y) + (chipH-traitIconSize)/2
	if e.have && !e.idle || e.affordable {
		g.traitIconOf(dst, e.id, float64(x+10), iy, traitIconSize)
	} else {
		g.drawDimmedTraitIcon(dst, e.id, float64(x+10), iy, traitIconSize)
	}
	name := g.traitName(e.id)
	nx := float64(x + 10 + traitIconSize + 6)
	ny := float64(r.Min.Y) + (chipH-14*1.45)/2
	g.label(dst, name, nx, ny, 14, fg)
	after := nx + g.width(name, 14)
	if e.maxStage > 1 {
		drawStagePips(dst, after+6, float64(r.Min.Y)+chipH/2, e.stage, e.maxStage)
		after += 6 + stagePipsWidth(e.maxStage)
	}
	if !e.have {
		cost := fmt.Sprint(e.cost)
		g.label(dst, cost, after+6, float64(r.Min.Y)+(chipH-12*1.45)/2+1, 12, costC)
		after += 6 + g.width(cost, 12)
	} else if e.nextID != "" && e.affordable {
		drawUpArrow(dst, float32(after+10), float32(r.Min.Y)+chipH/2, 7, 6, good)
		up := fmt.Sprint(e.cost)
		g.label(dst, up, after+16, float64(r.Min.Y)+(chipH-11*1.45)/2+1, 11, good)
		after += 16 + g.width(up, 11)
	}
	if e.deputy {
		bw := g.width("부관", 11) + 12
		bx := float32(after + 8)
		by := float32(r.Min.Y + (chipH-20)/2)
		bg, rim, inkC := color.NRGBA{R: 24, G: 42, B: 58, A: 255}, depRim, depInk
		if !e.affordable {
			bg, rim, inkC = color.NRGBA{R: 28, G: 40, B: 52, A: 200}, color.NRGBA{R: 78, G: 112, B: 140, A: 200}, color.NRGBA{R: 152, G: 176, B: 196, A: 220}
		}
		rect(dst, bx, by, float32(bw), 20, bg)
		strokeRect(dst, bx+.5, by+.5, float32(bw)-1, 19, 1, rim)
		g.label(dst, "부관", float64(bx)+6, float64(by)+(20-11*1.45)/2, 11, inkC)
	}
	if click != nil {
		g.addButton(image.Rect(x, y, x+w, y+touchH), name, click)
	}
	return w
}

// shelf is one row of the trait shelves: its head, under it where the traits come from, and the traits.
type shelf struct {
	head, sub string
	traits    []traitEntry
	empty     string
	dep       []traitEntry // what the officer's deputy holds of the same source (고유 or 병종), shown beside the shelf
	depName   string
	held      int // how many of the traits are held and how many there are, before the toggles leave some out
	total     int
}

// traitShelves draws the shelves in r, the heads in a column on the left and the chips wrapping to the right,
// pick ringed; pressing a chip calls choose. It gives the height used.
func (g *Game) traitShelves(dst *ebiten.Image, r image.Rectangle, shelves []shelf, pick string, choose func(id string)) int {
	const headW = 84
	y := r.Min.Y
	for _, s := range shelves {
		g.label(dst, s.head, float64(r.Min.X), float64(y+8), 13, muted)
		if s.sub != "" {
			g.label(dst, ellipsis(g, s.sub, 12, headW-6), float64(r.Min.X), float64(y+27), 12, faintInk)
		}
		x := r.Min.X + headW
		if len(s.traits) == 0 {
			g.label(dst, s.empty, float64(x), float64(y+8), 12, faintInk)
			y += 36
			continue
		}
		for _, e := range s.traits {
			if w := g.traitChipW(e); x+w > r.Max.X && x > r.Min.X+headW {
				x, y = r.Min.X+headW, y+touchH
			}
			id := e.id
			x += g.traitChip(dst, x, y, e, e.id == pick, func() { choose(id) }) + 6
		}
		y += touchH
	}
	return y - r.Min.Y
}

// ellipsis cuts s to fit w at size, ending in "…".
func ellipsis(g *Game, s string, size float64, w int) string {
	if g.width(s, size) <= float64(w) {
		return s
	}
	r := []rune(s)
	for len(r) > 0 && g.width(string(r)+"…", size) > float64(w) {
		r = r[:len(r)-1]
	}
	return string(r) + "…"
}

// traitCardBelow draws traitCard for trait id under the used height of r, as tall as its description and note
// need, raised to stay inside r.
func (g *Game) traitCardBelow(dst *ebiten.Image, r image.Rectangle, used int, id, from, badge, note string, noteC color.Color) {
	h := g.traitCardHeight(id, note, r.Dx())
	y := min(r.Min.Y+used+6, r.Max.Y-h)
	g.traitCardStyled(dst, image.Rect(r.Min.X, y, r.Max.X, y+h), id, from, badge, note, noteC)
}

// traitCardHeight is the height traitCard needs at width w: sized to fit the tallest stage in the family
// so hovering between stages never shifts the card height.
func (g *Game) traitCardHeight(id, note string, w int) int {
	maxH := 0.0
	fam := g.S.Data.TraitFamily(id)
	if len(fam) == 0 {
		fam = []string{id}
	}
	for _, fid := range fam {
		_, h := measureLines(g, g.traitCardDesc(fid, w), 14)
		if h > maxH {
			maxH = h
		}
	}
	h := maxH + 38 + 10
	if len(fam) > 1 {
		h += 6
	}
	if note != "" {
		h += 22
	}
	return max(88, int(math.Ceil(h)))
}

func (g *Game) traitCardDesc(id string, w int) string {
	return wrapWidth(g.traitDesc(id), g.face(14), float64(w-68))
}

// traitLockReason explains why a trait or its next enhancement stage cannot be learned right now.
func (g *Game) traitLockReason(of *core.Character, e traitEntry) string {
	targetID := e.id
	if e.have && e.nextID != "" {
		targetID = e.nextID
	}
	t := g.S.Data.Traits[targetID]
	if t.Cost <= 0 {
		if e.have && e.nextID != "" {
			return fmt.Sprintf("%d단계는 장비로만 얻을 수 있습니다", e.stage+1)
		}
		return "장비로만 얻을 수 있습니다"
	}
	if of != nil && t.MinClassTier > 0 {
		if cl, ok := g.S.Data.Classes[of.Class]; ok && cl.Tier < t.MinClassTier {
			tierName := "중급"
			if t.MinClassTier >= 2 {
				tierName = "고급"
			}
			if e.have && e.nextID != "" {
				return fmt.Sprintf("%d단계 강화는 %s 병종 이상 필요합니다", e.stage+1, tierName)
			}
			return fmt.Sprintf("%s 병종 이상 필요합니다", tierName)
		}
	}
	if of != nil && len(t.ClassOnly) > 0 && !slices.Contains(t.ClassOnly, of.Class) {
		names := make([]string, 0, len(t.ClassOnly))
		for _, cid := range t.ClassOnly {
			names = append(names, g.className(cid))
		}
		return strings.Join(names, "·") + " 병종 전용입니다"
	}
	if e.requires != "" && !e.have {
		return "선행 특성 " + e.requires + "을 먼저 배워야 합니다"
	}
	return "아직 배울 수 없습니다"
}

// traitCard describes trait id in r: its icon, name, kind and where it comes from, what it does, and a note.
func (g *Game) traitCard(dst *ebiten.Image, r image.Rectangle, id, from, note string) {
	g.traitCardStyled(dst, r, id, from, "", note, muted)
}

// traitCardStyled is traitCard with an optional deputy-blue pill badge before the note and a custom note colour.
// For multi-stage traits, it shows only the current stage by default and provides top-right hoverable stage pills
// to preview other stages cleanly without dumping all stages into the text.
func (g *Game) traitCardStyled(dst *ebiten.Image, r image.Rectangle, id, from, badge, note string, noteC color.Color) {
	g.card(dst, r)
	fam := g.S.Data.TraitFamily(id)
	shownID := id
	if p := g.traitCardPreview[id]; p != "" && slices.Contains(fam, p) {
		shownID = p
	}
	type stageTab struct {
		fid string
		r   image.Rectangle
	}
	var tabs []stageTab
	if len(fam) > 1 {
		const tabH, tabGap = 32, 6
		rx := r.Max.X - 12
		tabs = make([]stageTab, len(fam))
		for i := len(fam) - 1; i >= 0; i-- {
			lbl := fmt.Sprintf("%d단", i+1)
			tw := max(54, int(g.width(lbl, 14))+22)
			sr := image.Rect(rx-tw, r.Min.Y+6, rx, r.Min.Y+6+tabH)
			tabs[i] = stageTab{fid: fam[i], r: sr}
			if hovered(sr) {
				shownID = fam[i]
			}
			rx -= tw + tabGap
		}
	}

	x, y := float64(r.Min.X+12), float64(r.Min.Y+10)
	g.traitIconOf(dst, shownID, x, y+2, 32)
	name := g.traitName(shownID)
	_, tone := g.traitLook(shownID)
	g.traitLabel(dst, name, tone, g.S.Data.TraitStage(shownID), x+44, y-2, 18)
	head := g.traitKindName(shownID) + " · " + from
	if shownT, ok := g.S.Data.Traits[shownID]; ok && len(fam) > 1 {
		head += fmt.Sprintf(" · 특성치 %d", shownT.Cost)
		if shownT.MinClassTier == 1 {
			head += " · 중급"
		} else if shownT.MinClassTier >= 2 {
			head += " · 고급"
		}
	}
	if n := g.traitNeeds(shownID); n != "" {
		head += " · " + n
	}
	hx := x + 52 + g.width(name, 18)
	maxHeadW := float64(r.Max.X-14) - hx
	if len(tabs) > 0 {
		maxHeadW = float64(tabs[0].r.Min.X-8) - hx
	}
	if maxHeadW > 20 {
		g.label(dst, ellipsis(g, head, 12, int(maxHeadW)), hx, y+4, 12, muted)
	}
	for i, tb := range tabs {
		fid := tb.fid
		lbl := fmt.Sprintf("%d단", i+1)
		g.addButton(tb.r, lbl, func() {
			if g.traitCardPreview == nil {
				g.traitCardPreview = map[string]string{}
			}
			if fid == id || g.traitCardPreview[id] == fid {
				delete(g.traitCardPreview, id)
			} else {
				g.traitCardPreview[id] = fid
			}
		})
		isShown := tb.fid == shownID
		isCur := tb.fid == id
		fg := color.Color(muted)
		if isShown {
			drawTierChipFrame(dst, tb.r, i+1, false)
			fg = tierTextColor(i + 1)
		} else if isCur {
			rect(dst, float32(tb.r.Min.X), float32(tb.r.Min.Y), float32(tb.r.Dx()), float32(tb.r.Dy()), color.NRGBA{R: 46, G: 33, B: 22, A: 255})
			strokeRect(dst, float32(tb.r.Min.X)+.5, float32(tb.r.Min.Y)+.5, float32(tb.r.Dx()-1), float32(tb.r.Dy()-1), 1, goldDim)
			fg = ink
		} else {
			rect(dst, float32(tb.r.Min.X), float32(tb.r.Min.Y), float32(tb.r.Dx()), float32(tb.r.Dy()), color.NRGBA{R: 28, G: 20, B: 16, A: 255})
			strokeRect(dst, float32(tb.r.Min.X)+.5, float32(tb.r.Min.Y)+.5, float32(tb.r.Dx()-1), float32(tb.r.Dy()-1), 1, cardRim)
		}
		if isCur {
			rect(dst, float32(tb.r.Min.X+1), float32(tb.r.Max.Y-3), float32(tb.r.Dx()-2), 3, gold)
		}
		lx := float64(tb.r.Min.X) + (float64(tb.r.Dx())-g.width(lbl, 14))/2
		ly := float64(tb.r.Min.Y) + (float64(tb.r.Dy())-14*1.45)/2
		g.label(dst, lbl, lx, ly, 14, fg)
	}

	descY := y + 28
	if len(fam) > 1 {
		descY = y + 34
	}
	g.label(dst, g.traitCardDesc(shownID, r.Dx()), x+44, descY, 14, ink)
	if note != "" {
		nx, ny := x+44, float64(r.Max.Y-24)
		if badge != "" {
			bw := g.width(badge, 11) + 12
			rect(dst, float32(nx), float32(ny-1), float32(bw), 18, pillDep)
			strokeRect(dst, float32(nx)+.5, float32(ny-.5), float32(bw)-1, 17, 1, depRim)
			g.label(dst, badge, nx+6, ny, 11, depInk)
			nx += bw + 8
		}
		if noteC == nil {
			noteC = muted
		}
		g.label(dst, note, nx, ny, 12, noteC)
	}
}

// needLabels name the Need tokens of a trait's Needs.
var needLabels = map[string]string{
	content.NeedMounted: "기병", content.NeedMelee: "근접 공격", content.NeedNoMelee: "근접 공격 아님", content.NeedRanged: "원거리 사격",
	content.NeedSpell: "책략", content.NeedSingleSpell: "단일 대상 책략", content.NeedDebuff: "약화·계략",
	content.NeedSpellOf + content.SpellAttack: "공격 책략", content.NeedSpellOf + content.SpellScheme: "계략",
	content.NeedSpellOf + content.SpellHeal: "회복 책략", content.NeedSpellOf + content.SpellBuff: "강화 책략",
	content.NeedSpellOf + content.SpellSupport: "독려·상태이상치료 책략", content.NeedKnockback: "밀어내기 수단",
}

// traitNeeds says what trait id needs of its holder's unit, as "기병 · 원거리 사격", "" when nothing.
func (g *Game) traitNeeds(id string) string {
	all := []string{}
	for _, need := range g.S.Data.Traits[id].Needs {
		any := []string{}
		for _, n := range strings.Split(need, "|") {
			any = append(any, needLabels[n])
		}
		all = append(all, strings.Join(any, " 또는 "))
	}
	if len(all) == 0 {
		return ""
	}
	return strings.Join(all, " · ") + "일 때"
}

// idleNote is the card note for a held trait that does nothing: what it waits for.
func (g *Game) idleNote(id string) string {
	return "지금은 발휘되지 않습니다 — " + g.traitNeeds(id) + " 발휘"
}

// shelvesOf sorts the trait catalog of an officer into the shelves 고유, 병종 and 장비: the equipment shelf holds
// what the pieces worn give or teach even when the same trait is on another shelf too.
func (g *Game) shelvesOf(of *core.Character) []shelf {
	equip := []string{}
	for _, slot := range g.equipSlotsFor(of) {
		if id, ok := of.Equipment[slot]; ok {
			equip = append(equip, id)
		}
	}
	have := slices.Clone(of.Learned)
	if of.TraitsOverride != nil {
		have = append(have, *of.TraitsOverride...)
	}
	if f := g.S.Data.FreeTrait(of.Class); f != "" {
		have = append(have, f)
	}
	for _, id := range equip {
		have = append(have, g.S.Data.Equipment[id].Traits...)
	}
	rows := g.traitCatalog(of.Def, of.Class, equip, have)
	depHas := map[string]bool{}
	depGroup := map[string]bool{}
	var depChar *core.Character
	if of.Deputy != "" {
		if dep := g.officer(g.S.View(), of.Deputy); dep != nil && !dep.Dead {
			depChar = dep
			if dep.TraitsOverride != nil {
				for _, id := range *dep.TraitsOverride {
					depHas[id] = true
					depGroup[g.S.Data.TraitGroup(id)] = true
				}
			}
			for _, id := range dep.Learned {
				depHas[id] = true
				depGroup[g.S.Data.TraitGroup(id)] = true
			}
			if f := g.S.Data.FreeTrait(dep.Class); f != "" {
				depHas[f] = true
				depGroup[g.S.Data.TraitGroup(f)] = true
			}
		}
	}
	if e := g.S.Engine; e != nil {
		learnable := e.Learnable(of.ID)
		for i := range rows {
			targetID := rows[i].id
			if rows[i].have && rows[i].nextID != "" {
				targetID = rows[i].nextID
			}
			rows[i].cost = e.TraitCost(of.ID, targetID)
			if !rows[i].have {
				rows[i].learnable = slices.Contains(learnable, rows[i].id)
			} else if rows[i].nextID != "" {
				rows[i].learnable = slices.Contains(learnable, rows[i].nextID)
			}
			rows[i].affordable = rows[i].learnable && rows[i].cost <= of.Points
			rows[i].idle = rows[i].have && e.TraitIdle(of.ID, "", rows[i].id)
			rows[i].deputy = !rows[i].have && depGroup[g.S.Data.TraitGroup(rows[i].id)]
			rows[i].deputyStack = rows[i].deputy && traitStacksWithDeputy(g.S.Data.Traits[rows[i].id])
		}
	}
	byGroup := map[string]traitEntry{}
	out := []shelf{{head: "고유", sub: g.name(of.ID)}, {head: "병종", sub: g.className(of.Class)}, {head: "장비", empty: "장비에서 오는 특성이 없습니다"}}
	for _, e := range rows {
		byGroup[g.S.Data.TraitGroup(e.id)] = e
		switch e.group {
		case "고유":
			out[0].traits = append(out[0].traits, e)
		case "병종":
			out[1].traits = append(out[1].traits, e)
		}
	}
	names := []string{}
	for _, id := range equip {
		eq := g.S.Data.Equipment[id]
		names = append(names, eq.Name)
		for _, t := range append(slices.Clone(eq.Traits), eq.Learn...) {
			grp := g.S.Data.TraitGroup(t)
			if e, ok := byGroup[grp]; ok && !slices.ContainsFunc(out[2].traits, func(x traitEntry) bool { return g.S.Data.TraitGroup(x.id) == grp }) {
				out[2].traits = append(out[2].traits, e)
			}
		}
	}
	out[2].sub = joinNames(names)
	if depChar != nil {
		out[0].depName, out[1].depName = g.name(depChar.ID), g.name(depChar.ID)
		for _, e := range g.traitCatalog(depChar.Def, depChar.Class, nil, slices.Collect(maps.Keys(depHas))) {
			switch {
			case !e.have:
			case e.group == "고유":
				out[0].dep = append(out[0].dep, e)
			case e.group == "병종":
				out[1].dep = append(out[1].dep, e)
			}
		}
	}
	return out
}

func joinNames(s []string) string {
	out := ""
	for i, n := range s {
		if i > 0 {
			out += " · "
		}
		out += n
	}
	return out
}

// hexChart is the six battle stats on a hexagon at cx, cy: rim at the best of the roster, cur in white and, when
// given, alone (the lead without the deputy) dashed in gold. Labels are 12.
func (g *Game) hexChart(dst *ebiten.Image, cx, cy, radius float64, cur core.Stats, alone *core.Stats, best [6]int) {
	var names [6]string
	var c, al [6]int
	for i, a := range hexAxes {
		names[i], c[i] = a.stat, a.get(cur)
		if alone != nil {
			al[i] = a.get(*alone)
		}
	}
	var ap *[6]int
	if alone != nil && *alone != cur {
		ap = &al
	}
	g.hexagon(dst, cx, cy, radius, names, c, ap, best, []float64{1, 2.0 / 3, 1.0 / 3}, nil)
}

// hexChartAttrs is hexChart of the officer alone with, under each battle stat, the attribute that feeds it in gold
// (공격 over 무력, 방어 over 통솔, …), the labels a size up.
func (g *Game) hexChartAttrs(dst *ebiten.Image, cx, cy, radius float64, cur core.Stats, attrs [6]int, best [6]int) {
	var names [6]string
	var c [6]int
	var subs hexSubs
	for i, a := range hexAxes {
		names[i], c[i] = a.stat, a.get(cur)
		subs.text[i], subs.c[i] = fmt.Sprintf("%s %d", a.attr, attrs[a.attrIdx]), gold
	}
	g.hexagon(dst, cx, cy, radius, names, c, nil, best, []float64{1, 2.0 / 3, 1.0 / 3}, &subs)
}

// hexSubs are the second lines of a hexagon's labels and their colours.
type hexSubs struct {
	text [6]string
	c    [6]color.Color
}

// hexagon draws six values clockwise from the top on a hexagon at cx, cy, each against its rim value, with guide
// rings at the given shares of the rim: cur filled in white and, when given, other outlined in gold. Each corner is
// labelled with its name and value at 12, or, given subs, at 14 over its sub line at 13.
func (g *Game) hexagon(dst *ebiten.Image, cx, cy, radius float64, names [6]string, cur [6]int, other *[6]int, rim [6]int, rings []float64, subs *hexSubs) {
	corner := func(i int, k float64) (float32, float32) {
		t := -math.Pi/2 + float64(i)*math.Pi/3
		return float32(cx + radius*k*math.Cos(t)), float32(cy + radius*k*math.Sin(t))
	}
	ring := func(k float64) *vector.Path {
		var p vector.Path
		for i := range 6 {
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
	for _, k := range rings {
		op := &vector.DrawPathOptions{AntiAlias: true}
		op.ColorScale.ScaleWithColor(goldDim)
		strokePath(dst, ring(k), vector.StrokeOptions{Width: 1}, op)
	}
	shape := func(v [6]int, c color.NRGBA, fill bool) {
		var p vector.Path
		for i := range 6 {
			px, py := corner(i, max(.04, min(1, float64(v[i])/float64(max(1, rim[i])))))
			if i == 0 {
				p.MoveTo(px, py)
			} else {
				p.LineTo(px, py)
			}
		}
		p.Close()
		if fill {
			f := &vector.DrawPathOptions{AntiAlias: true}
			f.ColorScale.ScaleWithColor(color.NRGBA{R: c.R, G: c.G, B: c.B, A: 35})
			fillPath(dst, &p, f)
		}
		e := &vector.DrawPathOptions{AntiAlias: true}
		e.ColorScale.ScaleWithColor(c)
		strokePath(dst, &p, vector.StrokeOptions{Width: 1.6, LineJoin: vector.LineJoinRound}, e)
	}
	if other != nil {
		shape(*other, gold, false)
	}
	shape(cur, color.NRGBA{R: 255, G: 255, B: 255, A: 255}, true)
	for i := range 6 {
		s := fmt.Sprintf("%s %d", names[i], cur[i])
		ex, ey := corner(i, 1.14)
		if subs == nil {
			lx, ly := float64(ex), float64(ey)
			tw := g.width(s, 12)
			switch i {
			case 0:
				lx, ly = lx-tw/2, ly-16
			case 3:
				lx, ly = lx-tw/2, ly-2
			case 1, 2:
				ly -= 9
			default:
				lx, ly = lx-tw, ly-9
			}
			g.label(dst, s, lx, ly, 12, ink)
			continue
		}
		// two lines, 20 + 19 high: above the top corner, below the bottom one, beside the others
		sub := subs.text[i]
		at := func(t string, size float64) float64 {
			switch i {
			case 0, 3:
				return float64(ex) - g.width(t, size)/2
			case 1, 2:
				return float64(ex) + 2
			}
			return float64(ex) - 2 - g.width(t, size)
		}
		ly := float64(ey) - 20
		switch i {
		case 0:
			ly = float64(ey) - 40
		case 3:
			ly = float64(ey)
		}
		g.label(dst, s, at(s, 14), ly, 14, ink)
		g.label(dst, sub, at(sub, 13), ly+20, 13, subs.c[i])
	}
}

// rosterBest is the highest of each hexagon stat over the roster, the rim of hexChart.
func (g *Game) rosterBest(o core.Observation) [6]int {
	var best [6]int
	for _, c := range g.roster(o) {
		s, _, err := g.S.Engine.DeputyStats(c.ID, c.Deputy)
		if err != nil {
			continue
		}
		for i, a := range hexAxes {
			best[i] = max(best[i], a.get(s))
		}
	}
	return best
}
