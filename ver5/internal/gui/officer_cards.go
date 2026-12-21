package gui

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"srpg/internal/core"
)

// The officer's detail in cards (docs/plan-party-ui.md): 열전 with the face card, the hexagon card of the battle
// stats over the attributes that feed them and the biography card; 특성 with a card for each shelf; 장비 with what
// the gear adds in all and a card for each slot.

// officerBio is the 열전 tab: the face card (class, level, move, range, spell points and their recovery,
// experience) and beside it, as tall, the hexagon card; the biography card fills what is left under them. On a
// short screen (a phone) the face is small with the class and move beside it, the hexagon smaller and the
// biography a size down, so that everything stays inside its card.
func (g *Game) officerBio(dst *ebiten.Image, o core.Observation, of *core.Character, r image.Rectangle) {
	stats, attrs, err := g.S.Engine.DeputyStats(of.ID, "")
	if err != nil {
		return
	}
	if portrait || r.Dx() < 560 {
		// Agent 1 square-card proportions (spacious 3x2 near-square cards + unified bottom strip + bio)
		cl := g.S.Data.Classes[of.Class]
		reach := fmt.Sprint(cl.Range)
		if cl.MinRange > 1 {
			reach = fmt.Sprintf("%d~%d", cl.MinRange, cl.Range)
		}
		gap := 10
		cw := (r.Dx() - 2*gap) / 3
		ch := min(142, max(108, (r.Dy()-240)/2))
		for i, a := range hexAxes {
			col, row := i%3, i/3
			cr := image.Rect(r.Min.X+col*(cw+gap), r.Min.Y+row*(ch+gap), r.Min.X+col*(cw+gap)+cw, r.Min.Y+row*(ch+gap)+ch)
			g.drawSquareStatCard(dst, cr, a.stat, fmt.Sprint(a.get(stats)), fmt.Sprintf("%s %d", a.attr, attrs[a.attrIdx]), ink)
		}
		sy := r.Min.Y + 2*(ch+gap) + 2
		g.drawSquareStatCard(dst, image.Rect(r.Min.X, sy, r.Min.X+cw, sy+68), "이동", fmt.Sprint(cl.Move), "", ink)
		g.drawSquareStatCard(dst, image.Rect(r.Min.X+cw+gap, sy, r.Min.X+2*cw+gap, sy+68), "사거리", reach, "", ink)
		mpVal := fmt.Sprintf("%d (+%d)", stats.MaxMP, stats.Recovery)
		g.drawSquareStatCard(dst, image.Rect(r.Min.X+2*(cw+gap), sy, r.Min.X+3*cw+2*gap, sy+68), "병법치", mpVal, "", mpC)

		progress := core.ExperienceProgress(of.XP)
		ey := sy + 78
		g.label(dst, fmt.Sprintf("경험치 %.0f / 100", progress), float64(r.Min.X+4), float64(ey), 12, muted)
		bar(dst, float32(r.Min.X+116), float32(ey+5), float32(r.Dx()-120), 7, progress/100, gold)

		bio := image.Rect(r.Min.X, ey+24, r.Max.X, r.Max.Y)
		if bio.Dy() > 54 {
			g.card(dst, bio)
			g.label(dst, "열전", float64(bio.Min.X+16), float64(bio.Min.Y+12), 14, gold)
			text := g.S.Data.Characters[of.Def].Biography
			if text == "" {
				text = "등록된 열전이 없습니다."
			}
			lines := max(1, (bio.Dy()-48)/24)
			g.labelSpaced(dst, clipLines(wrapWidth(text, g.face(15), float64(bio.Dx()-32)), lines), float64(bio.Min.X+16), float64(bio.Min.Y+40), 15, 1.65, ink)
		}
		return
	}
	const faceW, gap = 184, 12
	compact := r.Dy() < 400
	topH := min(290, r.Dy()-120)
	if compact {
		topH = r.Dy() - 96
	}
	face := image.Rect(r.Min.X, r.Min.Y, r.Min.X+faceW, r.Min.Y+topH)
	g.card(dst, face)
	x, y := float64(face.Min.X+16), float64(face.Min.Y+16)
	cl := g.S.Data.Classes[of.Class]
	reach := fmt.Sprint(cl.Range)
	if cl.MinRange > 1 {
		reach = fmt.Sprintf("%d~%d", cl.MinRange, cl.Range)
	}
	if compact {
		const size = 56
		g.portrait(dst, of.ID, "", x, y-2, size)
		g.classRank(dst, of.Def, of.Class, of.Level, fmt.Sprintf(" · Lv%d", of.Level), x+size+10, y-2, 13, muted)
		g.label(dst, fmt.Sprintf("이동 %d", cl.Move), x+size+10, y+17, 13, muted)
		g.label(dst, "사거리 "+reach, x+size+10, y+36, 13, muted)
		y += size + 8
	} else {
		size := float64(max(56, min(150, topH-140)))
		g.portrait(dst, of.ID, "", x, y, size)
		y += size + 12
		g.classRank(dst, of.Def, of.Class, of.Level, fmt.Sprintf(" · Lv%d", of.Level), x, y, 13, muted)
		g.label(dst, fmt.Sprintf("이동 %d · 사거리 %s", cl.Move, reach), x, y+22, 13, muted)
		y += 44
	}
	mp := fmt.Sprintf("병법치 %d", stats.MaxMP)
	g.label(dst, mp, x, y, 13, muted)
	g.label(dst, fmt.Sprintf("(+%d)", stats.Recovery), x+g.width(mp, 13)+5, y, 13, good)
	progress := core.ExperienceProgress(of.XP)
	g.label(dst, fmt.Sprintf("경험치 %.0f / 100", progress), x, y+22, 13, muted)
	bar(dst, float32(x), float32(y+44), float32(faceW-32), 8, progress/100, xpC)

	hex := image.Rect(face.Max.X+gap, r.Min.Y, r.Max.X, r.Min.Y+topH)
	g.card(dst, hex)
	g.statsCard(dst, hex, compact, stats, attrs, g.rosterBest(o))

	bio := image.Rect(r.Min.X, face.Max.Y+gap, r.Max.X, r.Max.Y)
	g.card(dst, bio)
	head, size, lead := 14.0, 15.0, 1.75
	if compact {
		head, size, lead = 10, 14, 1.5
	}
	g.label(dst, "열전", float64(bio.Min.X+18), float64(bio.Min.Y)+head, 13, gold)
	text := g.S.Data.Characters[of.Def].Biography
	if text == "" {
		text = "등록된 열전이 없습니다."
	}
	top := head + 24
	lines := int((float64(bio.Dy()) - top - 8) / (size * lead))
	g.labelSpaced(dst, clipLines(wrapWidth(text, g.face(size), float64(bio.Dx()-36)), lines), float64(bio.Min.X+18), float64(bio.Min.Y)+top, size, lead, ink)
}

// statBarStep is how far apart statBars' lines are.
const statBarStep = 26

// statBars draws hexAxes' six stats a line each from x, y, w wide: the stat's name, its value in valueC, a bar of
// its share from barX on and, when given, a tail in gold at the right end.
func (g *Game) statBars(dst *ebiten.Image, x, y, w, barX float64, values, tails [6]string, valueC color.Color, shares [6]float64) {
	tailW := 0.0
	for _, t := range tails {
		if t != "" {
			tailW = max(tailW, g.width(t, 13)+10)
		}
	}
	for i, a := range hexAxes {
		g.label(dst, a.stat, x, y, 13, ink)
		g.label(dst, values[i], x+44, y, 13, valueC)
		bar(dst, float32(x+barX), float32(y+6), float32(w-barX-tailW), 8, shares[i], gold)
		if tails[i] != "" {
			g.label(dst, tails[i], x+w-g.width(tails[i], 13), y, 13, gold)
		}
		y += statBarStep
	}
}

// statsCard fills the 열전 tab's card c with the battle stats over the attributes that feed them: a hexagon with its
// labels beside the corners, or, when c is too narrow for the labels to clear the hexagon, a bar a stat as in the
// 장비 tab's sum.
func (g *Game) statsCard(dst *ebiten.Image, c image.Rectangle, compact bool, stats core.Stats, attrs, best [6]int) {
	side := 0.0 // the widest label beside a corner: the stat over its attribute
	for i, a := range hexAxes {
		if i != 0 && i != 3 {
			side = max(side, g.width(fmt.Sprintf("%s %d", a.stat, a.get(stats)), 14), g.width(fmt.Sprintf("%s %d", a.attr, attrs[a.attrIdx]), 13))
		}
	}
	// a side label starts 2 past its corner, 1.14 radius out at 30°
	byWidth := (float64(c.Dx())/2 - 16 - 2 - side) / (1.14 * math.Cos(math.Pi/6))
	radius := min(84, float64(c.Dy()-120)/2, byWidth)
	cy := float64(c.Min.Y+c.Max.Y)/2 + 4
	if compact { // the labels, two lines above the top corner and below the bottom one, inside the card
		radius = min(84, (float64(c.Dy())-2*42-12)/2/1.14, byWidth)
		cy = float64(c.Min.Y+c.Max.Y) / 2
	}
	if radius >= 44 {
		g.hexChartAttrs(dst, float64(c.Min.X+c.Max.X)/2, cy, radius, stats, attrs, best)
		return
	}
	var values, tails [6]string
	var shares [6]float64
	valueW := 0.0
	for i, a := range hexAxes {
		v := a.get(stats)
		values[i], tails[i] = fmt.Sprint(v), fmt.Sprintf("%s %d", a.attr, attrs[a.attrIdx])
		shares[i] = float64(v) / float64(max(1, best[i]))
		valueW = max(valueW, g.width(values[i], 13))
	}
	const head = 30
	w := float64(c.Dx() - 36)
	h := head + 6*statBarStep - (statBarStep - 18)
	x, y := float64(c.Min.X+18), float64(c.Min.Y)+max(16, float64(c.Dy()-h)/2)
	g.label(dst, "능력", x, y, 13, gold)
	g.statBars(dst, x, y+head, w, 44+valueW+10, values, tails, ink, shares)
}

// labelSpaced draws s line by line, lead times the size apart.
func (g *Game) labelSpaced(dst *ebiten.Image, s string, x, y, size, lead float64, c color.Color) {
	for i, line := range strings.Split(s, "\n") {
		g.label(dst, line, x, y+float64(i)*size*lead, size, c)
	}
}

// shelfStep is how far one step of the wheel or of dragging moves the trait shelves.
const shelfStep = 24

// officerTraits is the 특성 tab: a card for each shelf (고유, 병종, 장비) over the picked trait's card, which stays
// at the bottom while the shelves scroll above it. It gives the action that learns the picked trait.
func (g *Game) officerTraits(dst *ebiten.Image, of *core.Character, r image.Rectangle) []action {
	p := &g.party
	shelves := g.shelvesOf(of)
	hasDeputy := shelves[0].depName != ""
	split := p.showDeputy && hasDeputy
	g.label(dst, fmt.Sprintf("남은 특성치 %d", of.Points), float64(r.Min.X+8), float64(r.Min.Y+10), 15, gold)
	right := r.Max.X - 4
	toggle := func(label string, on bool, click func()) {
		w := int(g.width(label, 15)) + 28
		g.toggleBtn(dst, image.Rect(right-w, r.Min.Y+2, right, r.Min.Y+2+touchH-8), label, on, click)
		right -= w + 6
	}
	toggle("미획득 보기", !p.hideUnlearned, func() { p.hideUnlearned = !p.hideUnlearned })
	if hasDeputy {
		toggle("부관 보기", p.showDeputy, func() { p.showDeputy = !p.showDeputy })
	}
	r.Min.Y += touchH
	for i := range shelves {
		shelves[i].total = len(shelves[i].traits)
		for _, e := range shelves[i].traits {
			if e.have {
				shelves[i].held++
			}
		}
		shelves[i].traits = g.shelfShown(shelves[i].traits, p.hideUnlearned)
		shelves[i].dep = g.shelfShown(shelves[i].dep, p.hideUnlearned)
	}
	all := []traitEntry{}
	for _, s := range shelves {
		all = append(all, s.traits...)
		if split {
			all = append(all, s.dep...)
		}
	}
	var picked *traitEntry
	if i := slices.IndexFunc(all, func(e traitEntry) bool { return e.id == p.trait }); i >= 0 {
		picked = &all[i]
	} else if p.trait != "" {
		wantGrp := g.S.Data.TraitGroup(p.trait)
		if i := slices.IndexFunc(all, func(e traitEntry) bool { return g.S.Data.TraitGroup(e.id) == wantGrp }); i >= 0 {
			picked = &all[i]
		}
	}
	if picked == nil {
		if i := slices.IndexFunc(all, func(e traitEntry) bool { return e.affordable }); i >= 0 {
			picked = &all[i]
		} else if len(all) > 0 {
			picked = &all[0]
		}
	}
	badge, note, cardH := "", "", 0
	var noteC color.Color = muted
	upgrading := false
	if picked != nil {
		upgrading = picked.have && picked.nextID != ""
		switch {
		case picked.have && picked.idle:
			note = g.idleNote(picked.id)
		case upgrading && !picked.learnable:
			note = g.traitLockReason(of, *picked)
		case upgrading && !picked.affordable:
			note = fmt.Sprintf("%d단계 강화에 특성치가 %d 모자랍니다 (%d 필요, %d 있음)", picked.stage+1, picked.cost-of.Points, picked.cost, of.Points)
		case upgrading && !g.canLearnNow(of.ID):
			note = "탐험이나 출전 준비 중에 강화할 수 있습니다"
		case upgrading:
			noteC = good
			note = fmt.Sprintf("%d단계 강화 · 특성치 %d → %d", picked.stage+1, of.Points, of.Points-picked.cost)
		case picked.have:
		case !picked.learnable:
			note = g.traitLockReason(of, *picked)
		case !picked.affordable:
			note = fmt.Sprintf("특성치가 %d 모자랍니다 (%d 필요, %d 있음)", picked.cost-of.Points, picked.cost, of.Points)
		case !g.canLearnNow(of.ID):
			note = "탐험이나 출전 준비 중에 배울 수 있습니다"
		default:
			note = fmt.Sprintf("특성치 %d → %d", of.Points, of.Points-picked.cost)
		}
		if picked.deputy && !picked.have && of.Deputy != "" {
			badge = "부관 보유"
			if picked.deputyStack {
				noteC = good
				note = fmt.Sprintf("%s도 보유 중 · 각각 +10%% 합산됨 (%s)", g.name(of.Deputy), note)
			} else {
				noteC = color.NRGBA{R: 252, G: 198, B: 102, A: 255}
				note = fmt.Sprintf("%s이 이미 보유 중 · 중복 적용되지 않습니다 (%s)", g.name(of.Deputy), note)
			}
		}
		cardH = g.traitCardHeight(picked.id, note, r.Dx()) + 10
	}
	pick := ""
	if picked != nil {
		pick = picked.id
	}
	g.shelfCards(dst, image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Max.Y-cardH), shelves, split, pick, &p.shelves, func(id string) { p.trait = id })
	if picked == nil {
		return nil
	}
	g.traitCardStyled(dst, image.Rect(r.Min.X, r.Max.Y-cardH+10, r.Max.X, r.Max.Y), picked.id, picked.group, badge, note, noteC)
	if (picked.have && !upgrading) || !picked.learnable {
		return nil
	}
	targetID := picked.id
	if upgrading {
		targetID = picked.nextID
	}
	var learn func()
	if picked.affordable && g.canLearnNow(of.ID) {
		id, dep, trait, cost, pts := of.ID, of.Deputy, targetID, picked.cost, of.Points
		if picked.deputy && !picked.have && !picked.deputyStack && dep != "" {
			learn = func() { g.askLearnConfirm(id, dep, trait, cost, pts) }
		} else {
			learn = func() { g.command(core.Command{Kind: "learn", Actor: id, Trait: trait}) }
		}
	}
	label := fmt.Sprintf("%s 배우기 · %d", g.traitName(picked.id), picked.cost)
	if upgrading {
		label = fmt.Sprintf("%s %d단계 강화 · %d", g.traitName(picked.id), picked.stage+1, picked.cost)
	}
	return []action{{label: label, main: true, click: learn, role: "item"}}
}

// shelfShown is the entries sorted for the shelves, the ones not held left out when hide is set.
func (g *Game) shelfShown(es []traitEntry, hide bool) []traitEntry {
	out := slices.Clone(es)
	if hide {
		out = slices.DeleteFunc(out, func(e traitEntry) bool { return !e.have })
	}
	g.sortTraits(out)
	return out
}

// shelfCards draws the shelves in r, a card each 10 apart: the head on top (where the traits come from, whose, how
// many are learned) and the chips under it over the card's whole width, pick ringed. With dep set the 고유 and 병종
// cards are cut in half, the right half (blue) holding what the deputy has. When the cards are taller than r they
// scroll by the wheel, by dragging or by the scrollbar on the right (l.top in shelfSteps), clipped to r.
func (g *Game) shelfCards(dst *ebiten.Image, r image.Rectangle, shelves []shelf, dep bool, pick string, l *tableList, choose func(id string)) {
	const pad, gap, headH = 10, 10, 26
	right := r.Max.X - tableBarW - 4 // room for the scrollbar
	type layout struct {
		split           bool
		left, rightHalf []chipSpot
		height          int
		mid             int
	}
	build := func(right int) ([]layout, int) {
		ls := make([]layout, len(shelves))
		total := 0
		for i, s := range shelves {
			ly := layout{split: dep && i < 2}
			lines := 1
			if ly.split {
				ly.mid = r.Min.X + (right-r.Min.X)/2
				var n int
				ly.left, n = g.chipFlow(s.traits, r.Min.X+pad, ly.mid-gap/2-pad)
				lines = max(lines, n)
				ly.rightHalf, n = g.chipFlow(s.dep, ly.mid+gap/2+pad, right-pad)
				lines = max(lines, n)
			} else {
				var n int
				ly.left, n = g.chipFlow(s.traits, r.Min.X+pad, right-pad)
				lines = max(lines, n)
			}
			ly.height = pad + headH + lines*touchH + pad
			ls[i] = ly
			total += ly.height + gap
		}
		return ls, total - gap
	}
	layouts, total := build(right)
	steps := max(0, int(math.Ceil(float64(total-r.Dy())/shelfStep)))
	if steps == 0 {
		right = r.Max.X
		layouts, total = build(right)
	}
	l.top = max(0, min(l.top, steps))
	l.end = steps
	area := -1
	if steps > 0 {
		area = g.beginScroll(r, l, shelfStep)
	}
	clip := clipped(dst, r)
	g.buttonClip = r
	chips := func(es []traitEntry, spots []chipSpot, top int) {
		for i, e := range es {
			sp := spots[i]
			cy := top + sp.line*touchH
			if sp.gap.line != 0 {
				gx := float32(sp.x - sp.gap.w/2)
				if sp.gap.line == 1 {
					rect(clip, gx, float32(cy+9), 1, 30, goldDim)
				} else {
					for y := cy + 9; y < cy+39; y += 6 {
						rect(clip, gx, float32(y), 1, 3, goldDim)
					}
				}
			}
			id := e.id
			g.traitChip(clip, sp.x, cy, e, e.id == pick, func() { choose(id) })
		}
	}
	y := r.Min.Y - l.top*shelfStep
	for i, s := range shelves {
		ly := layouts[i]
		c := image.Rect(r.Min.X, y, right, y+ly.height)
		if ly.split {
			c.Max.X = ly.mid - gap/2
		}
		if c.Max.Y > r.Min.Y && c.Min.Y < r.Max.Y {
			head := func(c image.Rectangle, title, sub, count string) {
				g.card(clip, c)
				hx, hy := float64(c.Min.X+pad+4), float64(c.Min.Y+pad)
				g.label(clip, title, hx, hy, 14, ink)
				sx := hx + g.width(title, 14) + 8
				if sub != "" {
					g.label(clip, ellipsis(g, sub, 12, max(0, c.Max.X-pad-int(sx)-70)), sx, hy+2, 12, muted)
				}
				g.label(clip, count, float64(c.Max.X-pad)-g.width(count, 11), hy+3, 11, faintInk)
			}
			head(c, s.head, s.sub, fmt.Sprintf("%d / %d 배움", s.held, s.total))
			if len(s.traits) == 0 && s.empty != "" {
				g.label(clip, s.empty, float64(c.Min.X+pad+4), float64(c.Min.Y+pad+headH+14), 12, faintInk)
			}
			chips(s.traits, ly.left, c.Min.Y+pad+headH)
			if ly.split {
				d := image.Rect(ly.mid+gap/2, y, right, y+ly.height)
				head(d, "부관 "+s.head, s.depName, fmt.Sprintf("%d개", len(s.dep)))
				if len(s.dep) == 0 {
					g.label(clip, s.empty, float64(d.Min.X+pad+4), float64(d.Min.Y+pad+headH+14), 12, faintInk)
				}
				chips(s.dep, ly.rightHalf, d.Min.Y+pad+headH)
			}
		}
		y += ly.height + gap
	}
	g.buttonClip = image.Rectangle{}
	if steps > 0 {
		fit := max(1, r.Dy()/shelfStep)
		g.tableBar(dst, l, image.Rect(r.Max.X-tableBarW, r.Min.Y, r.Max.X, r.Max.Y), fit, fit+steps)
		g.endScroll(area)
	}
}

// clipped is dst cut to r (in UI px), so that what is drawn on it past r is dropped.
func clipped(dst *ebiten.Image, r image.Rectangle) *ebiten.Image {
	dev := image.Rect(int(math.Floor(float64(r.Min.X)*drawPx+drawOX)), int(math.Floor(float64(r.Min.Y)*drawPx+drawOY)),
		int(math.Ceil(float64(r.Max.X)*drawPx+drawOX)), int(math.Ceil(float64(r.Max.Y)*drawPx+drawOY)))
	return dst.SubImage(dev.Intersect(dst.Bounds())).(*ebiten.Image)
}

// officerEquipment is the 장비 tab: on the left a card of what the gear adds in all, each battle stat's grade with a
// bar, and the traits it gives; on the right a card for each slot with the piece, its grades, its traits and 바꾸기.
// On a short or narrow screen the slot cards take the whole width. Inside a slot card the icon shrinks with the
// card's width and the grades and traits wrap short of 바꾸기, as small chips when touch chips do not fit, and with
// 바꾸기 at the bottom when even those do not.
// Pressing a gear trait shows its description in a card under it until pressed again or elsewhere.
func (g *Game) officerEquipment(dst *ebiten.Image, of *core.Character, r image.Rectangle) {
	p := &g.party
	if p.tip != "" {
		g.addButton(r, "", func() { p.tip = "" })
	}
	type tipAt struct {
		id, from string
		chip     image.Rectangle
	}
	var tip *tipAt
	chips := func(dst *ebiten.Image, key, from string, ids []string, x, y, right int) int {
		x0 := x
		for _, id := range ids {
			e := g.heldTraitEntry(id)
			if w := g.traitChipW(e); x+w > right && x > x0 {
				x, y = x0, y+touchH
			}
			k := key + "|" + id
			on := p.tip == k
			w := g.traitChip(dst, x, y, e, on, func() {
				if p.tip == k {
					p.tip = ""
				} else {
					p.tip = k
				}
			})
			if on {
				tip = &tipAt{id, from, image.Rect(x, y+(touchH-chipH)/2, x+w, y+(touchH+chipH)/2)}
			}
			x += w + 6
		}
		return y + touchH
	}

	const sumW, gap = 210, 12
	sum := image.Rect(r.Min.X, r.Min.Y, r.Min.X+sumW, r.Max.Y)
	var total [6]float64
	var gearTraits []string
	var gearFrom []string
	slots := g.equipSlotsFor(of)
	for _, slot := range slots {
		if id, ok := of.Equipment[slot]; ok {
			eq := g.S.Data.Equipment[id]
			for i, v := range eq.Bonus {
				total[i] += v
			}
			for _, t := range eq.Traits {
				gearTraits, gearFrom = append(gearTraits, t), append(gearFrom, eq.Name)
			}
		}
	}
	// a short or narrow screen (a phone) leaves out the sum, which the slots' grades tell too, and gives the slots
	// the width
	rowH := min(128, (r.Dy()-(len(slots)-1)*10)/len(slots))
	compact := rowH < 120 || r.Dx()-sumW-gap < 300
	rows := image.Rect(sum.Max.X+gap, r.Min.Y, r.Max.X, r.Max.Y)
	if compact {
		rows = r
	} else {
		g.card(dst, sum)
		x, y := float64(sum.Min.X+18), float64(sum.Min.Y+16)
		g.label(dst, "장비로 오른 능력", x, y, 13, gold)
		y += 30
		most := 5.0
		for _, v := range total {
			most = max(most, v)
		}
		var grades, none [6]string
		var shares [6]float64
		for i := range hexAxes {
			grades[i], shares[i] = "–", max(0, total[i])/most
			if total[i] != 0 {
				grades[i] = bonusGrade(total[i])
			}
		}
		g.statBars(dst, x, y, sumW-36, 76, grades, none, gold, shares)
		y += 6*statBarStep + 14
		g.label(dst, "장비 특성", x, y, 13, gold)
		y += 22
		if len(gearTraits) == 0 {
			g.label(dst, "없음", x, y, 12, faintInk)
		}
		for i, t := range gearTraits { // one chip a line keeps each one's source
			chips(dst, "sum", gearFrom[i], []string{t}, int(x)-4, int(y), sum.Max.X-12)
			y += touchH
		}
	}
	for i, slot := range slots {
		c := image.Rect(rows.Min.X, rows.Min.Y+i*(rowH+10), rows.Max.X, rows.Min.Y+i*(rowH+10)+rowH)
		g.card(dst, c)
		// the icon a share of the card's width, so that a narrow card keeps room for the name and the chips
		iconW := max(40, min(64, c.Dx()*16/100, rowH-24))
		ix, iy := c.Min.X+14, c.Min.Y+(rowH-iconW)/2
		tx := ix + iconW + max(10, min(18, c.Dx()/24))
		id, worn := of.Equipment[slot]
		eq := g.S.Data.Equipment[id]
		name, nameC, icon := eq.Name, ink, eq.Icon
		if !worn {
			name, nameC, icon = "비어 있음", muted, slotIcons[slot]
		}
		g.itemIcon(dst, icon, float64(ix+3), float64(iy+3), float64(iconW-6)/32, !worn)
		var grades []gearPiece
		for k, v := range eq.Bonus {
			if v == 0 {
				continue
			}
			stat, grade := hexAxes[k].stat, bonusGrade(v)
			grades = append(grades, gearPiece{int(math.Ceil(g.width(stat, 12) + g.width(grade, 12) + 18)), 22, func(x, y int) {
				g.gradePill(dst, stat, grade, float64(x), float64(y))
			}})
		}
		if worn && len(grades) == 0 {
			grades = append(grades, gearPiece{int(math.Ceil(g.width("능력 변화 없음", 12))), 22, func(x, y int) {
				g.label(dst, "능력 변화 없음", float64(x), float64(y+2), 12, faintInk)
			}})
		}
		big, small := slices.Clone(grades), slices.Clone(grades)
		key, from := slot, eq.Name
		for _, t := range eq.Traits {
			big = append(big, gearPiece{g.traitChipW(g.heldTraitEntry(t)), touchH, func(x, y int) {
				chips(dst, key, from, []string{t}, x, y, x)
			}})
			w := g.smallChipWFor(t, g.traitName(t))
			small = append(small, gearPiece{w, smallChipH, func(x, y int) {
				_, placed := g.smallChips(dst, []string{t}, image.Rect(x, y, x+w, y+smallChipH), 1, false, nil, nil, func(id string) {
					if p.tip == key+"|"+id {
						p.tip = ""
					} else {
						p.tip = key + "|" + id
					}
				})
				if len(placed) > 0 && p.tip == key+"|"+t {
					tip = &tipAt{t, from, placed[0].r}
				}
			}})
		}
		// 바꾸기 beside the lines as long as they fit there, the traits as touch chips, else as small chips, else
		// with 바꾸기 at the bottom so that the lines above it take the card's whole width
		top := c.Min.Y + 12
		if rowH < 120 {
			top = c.Min.Y + 8
		}
		bx := c.Max.X - 14 - 96
		var btn image.Rectangle
		var at []image.Point
		var right func(y0, y1 int) int
		var pieces []gearPiece
		for _, try := range []struct {
			pieces []gearPiece
			btnY   int
		}{{big, (rowH - touchH) / 2}, {small, (rowH - touchH) / 2}, {small, rowH - 10 - touchH}} {
			btn = image.Rect(bx, c.Min.Y+try.btnY, bx+96, c.Min.Y+try.btnY+touchH)
			right = func(y0, y1 int) int {
				if y0 < btn.Max.Y+4 && y1 > btn.Min.Y-4 {
					return bx - 10
				}
				return c.Max.X - 14
			}
			pieces = try.pieces
			var bottom int
			var fits bool
			at, bottom, fits = gearLines(pieces, tx, top+28, right)
			if fits && bottom <= c.Max.Y-6 && g.width(name, 16) <= float64(right(top, top+22)-tx) {
				break
			}
		}
		g.mBtn(dst, btn, "바꾸기", false, func() {
			g.openOverlay("equipment")
			g.openPicker(slot)
		})
		if (g.overlay() == "party" || g.overlay() == "") && len(g.equipmentAdvice(g.S.View(), of.ID)[slot]) > 0 {
			recommendationRim(dst, btn.Inset(3))
		}
		nameW := right(top, top+22) - tx
		shown := ellipsis(g, name, 16, nameW)
		g.label(dst, shown, float64(tx), float64(top), 16, nameC)
		if kx := float64(tx) + g.width(shown, 16) + 8; kx+g.width(slotNames[slot], 12) <= float64(tx+nameW) {
			g.label(dst, slotNames[slot], kx, float64(top+4), 12, muted)
		}
		for k, pc := range pieces {
			pc.draw(at[k].X, at[k].Y)
		}
	}
	if tip != nil {
		note := tip.from + "에 딸린 특성 · 벗으면 사라집니다"
		w := 340
		h := g.traitCardHeight(tip.id, note, w)
		tx := min(tip.chip.Min.X, r.Max.X-w)
		ty := tip.chip.Max.Y + 6
		if ty+h > r.Max.Y+56 {
			ty = tip.chip.Min.Y - 6 - h
		}
		box := image.Rect(tx, ty, tx+w, ty+h)
		rect(dst, float32(box.Min.X+4), float32(box.Min.Y+6), float32(w), float32(h), color.NRGBA{A: 110})
		g.traitCard(dst, box, tip.id, "장비", note)
		strokeRect(dst, float32(box.Min.X)+.5, float32(box.Min.Y)+.5, float32(w-1), float32(h-1), 1, gold)
		g.addButton(box, "", func() {})
	}
}

// gradePill is a small plate with a stat's name and its grade in gold, from x, y; it gives its width.
func (g *Game) gradePill(dst *ebiten.Image, name, grade string, x, y float64) float64 {
	w := g.width(name, 12) + g.width(grade, 12) + 18
	rect(dst, float32(x), float32(y), float32(w), 22, color.NRGBA{A: 80})
	strokeRect(dst, float32(x)+.5, float32(y)+.5, float32(w-1), 21, 1, goldDim)
	g.label(dst, name, x+7, y+3, 12, ink)
	g.label(dst, grade, x+11+g.width(name, 12), y+3, 12, gold)
	return w
}

// gearPiece is one thing on a slot card's lines under the piece's name: a grade pill, the note of no grades or a
// trait chip, w by h from x, y.
type gearPiece struct {
	w, h int
	draw func(x, y int)
}

// gearLines flows the pieces from x0, y0 in lines 4 apart, each piece centred in its line's height, a line ending
// at right of its top and bottom (short of a button beside it). It gives where each piece goes, the bottom of the
// last line and whether every piece fits within its line.
func gearLines(pieces []gearPiece, x0, y0 int, right func(y0, y1 int) int) ([]image.Point, int, bool) {
	at := make([]image.Point, len(pieces))
	x, top, h, first, fits := x0, y0, 0, 0, true
	centre := func(end int) {
		for k := first; k < end; k++ {
			at[k].Y = top + (h-pieces[k].h)/2
		}
	}
	for i, pc := range pieces {
		if x > x0 && x+pc.w > right(top, top+max(h, pc.h)) {
			centre(i)
			x, top, h, first = x0, top+h+4, 0, i
		}
		if x+pc.w > right(top, top+max(h, pc.h)) {
			fits = false
		}
		at[i] = image.Pt(x, top)
		x, h = x+pc.w+6, max(h, pc.h)
	}
	centre(len(pieces))
	return at, top + h, fits
}

// officerDeputy is the 부관 tab: the candidates in a table (deputyTable), sorted by the weight they would get,
// and under it a rich preview card of the one picked — header with the inline 부관 임명/교체/해임 button (kept out
// of the global footer so it can never be mistaken for 소지품/출진/닫기), battle & attribute stat gains (plus
// comparison against the current deputy), and classified traits (신규/강화/중복/미발휘) with inline explanation.
func (g *Game) officerDeputy(dst *ebiten.Image, o core.Observation, of *core.Character, r image.Rectangle) []action {
	note := ""
	switch lead := g.servedBy(o, of.ID); {
	case lead != "":
		note = g.name(lead) + "의 부관입니다. 부관은 부관을 둘 수 없습니다."
	case o.Dialogue.Kind == "battle" && !slices.Contains(o.Deployment, of.ID):
		note = "출전하는 장수만 부관을 둘 수 있습니다."
	case !g.S.Engine.CanDeputize(of.ID):
		note = "지금은 부관을 둘 수 없습니다."
	}
	if note != "" {
		c := image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+64)
		g.card(dst, c)
		g.label(dst, note, float64(c.Min.X+18), float64(c.Min.Y+22), 14, muted)
		return nil
	}
	p := &g.party
	if p.depLead != of.ID {
		p.depLead, p.depAll, p.depTraitPick = of.ID, false, ""
		g.deputyFresh()
	}
	rows := g.deputyRows(o)
	var last *deputyRow
	if i := slices.IndexFunc(rows, func(d deputyRow) bool { return d.id == g.deputyShown(of) }); i >= 0 {
		last = &rows[i]
	}
	ultraCompact := r.Dy() < 250
	medCompact := !ultraCompact && r.Dy() < 370
	shortCard := r.Dy() < 460
	cardH := g.deputyPreviewHeight(last, r.Dx(), r.Dy(), ultraCompact, medCompact, shortCard, p.depAll)
	tableR := image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Max.Y-cardH-6)
	pick := g.deputyTable(dst, &p.deputies, of, rows, tableR)
	at := slices.IndexFunc(rows, func(d deputyRow) bool { return d.id == pick })
	if at < 0 {
		return nil
	}
	picked := &rows[at]
	if picked != last {
		cardH = g.deputyPreviewHeight(picked, r.Dx(), r.Dy(), ultraCompact, medCompact, shortCard, p.depAll)
	}
	cardR := image.Rect(r.Min.X, r.Max.Y-cardH, r.Max.X, r.Max.Y)
	act := g.deputyAction(of.ID, picked)
	switch {
	case ultraCompact:
		g.deputyCardCompact(dst, o, picked, cardR, act)
	case medCompact:
		g.deputyCardMedium(dst, o, picked, cardR, act)
	default:
		g.deputyCard(dst, o, picked, cardR, shortCard, p.depAll, act)
	}
	// Action button lives inside the preview card, never in the global footer beside 소지품 / 출진 / 닫기.
	return nil
}

// deputyShown is the candidate the table showed picked: the one previewed, else the deputy now.
func (g *Game) deputyShown(of *core.Character) string {
	if g.deputyPick != "" {
		return g.deputyPick
	}
	return of.Deputy
}

// deputyPreviewHeight computes the height of the candidate preview card while guaranteeing enough room for the table.
func (g *Game) deputyPreviewHeight(d *deputyRow, w, totalH int, ultraCompact, medCompact, shortCard, all bool) int {
	if ultraCompact {
		return min(86, max(78, totalH-134))
	}
	if medCompact {
		// Phone landscape 160% (~325px) & 180% (~280px): keep header + 2 rows (134px) for table, use the rest cleanly.
		if totalH >= 312 {
			return min(184, totalH-134)
		}
		return min(142, totalH-134)
	}
	statBoxH := 70
	if d != nil && d.hasCurDep && !d.current {
		statBoxH = 88
	}
	detailH := 60
	if shortCard {
		detailH = 34
	}
	if d == nil || len(d.traitItems) == 0 {
		detailH = 0
	}
	chipLines := 1
	if d != nil && len(d.traitItems) > 0 {
		maxLines := 1
		if totalH >= 600 {
			maxLines = 2
		}
		_, used := g.layoutDeputyChips(d.traitItems, 14, w-14, maxLines, all, true)
		chipLines = used
	}
	chipsH := 20
	if d != nil && len(d.traitItems) > 0 {
		chipsH = chipLines*smallChipPitch - (smallChipPitch - smallChipH)
	}
	// 8 top + 46 header + 6 gap + statBoxH + 6 gap + 20 traitHdr + chipsH + (6+detailH) + 8 bottom
	h := 8 + 46 + 6 + statBoxH + 6 + 20 + chipsH + 8
	if detailH > 0 {
		h += 6 + detailH
	}
	// Always keep at least header + 2 rows (138px) for the candidate table above unless expanding all chips.
	minTable := 138
	if totalH >= 520 {
		minTable = 190
	}
	if !all && h > totalH-minTable-6 {
		h = max(172, totalH-minTable-6)
	}
	return min(h, totalH-134)
}

// deputyCardMedium draws a rich medium-compact preview card for phone landscape 160% (~184px) and 180% (~142px):
// header with inline action button, stat gains box (4×2 grid at 160%, 1-line bar at 180%), classified trait chips,
// and an inline 1-line trait description bar so every benefit is visible without opening a modal.
func (g *Game) deputyCardMedium(dst *ebiten.Image, o core.Observation, d *deputyRow, r image.Rectangle, act action) {
	p := &g.party
	g.card(dst, r)

	btnW := max(102, int(g.width(act.label, 14))+26)
	btnH := 36
	btnR := image.Rect(r.Max.X-10-btnW, r.Min.Y+6, r.Max.X-10, r.Min.Y+6+btnH)
	g.actionBtn(dst, btnR, act.label, act)

	x := float64(r.Min.X + 12)
	y := float64(r.Min.Y + 6)
	hdrRight := btnR.Min.X - 8
	if r.Dy() >= 165 {
		if c := g.officer(o, d.id); c != nil {
			g.portrait(dst, c.ID, c.Class, x, y+1, 32)
		}
		tx := x + 38
		g.label(dst, d.name, tx, y-1, 15, gold)
		lx := tx + g.width(d.name, 15) + 8
		if c := g.officer(o, d.id); c != nil && int(lx)+40 < hdrRight {
			lx += g.classRank(dst, c.Def, c.Class, c.Level, fmt.Sprintf(" · Lv%d", c.Level), lx, y+2, 11.5, muted)
		}
		if d.reason == "" && int(lx)+52 < hdrRight {
			g.label(dst, fmt.Sprintf("가중치 %.0f%%", d.weight*100), lx+8, y+1, 12, gold)
		}
		subW := max(20, hdrRight-int(tx))
		switch {
		case d.reason != "":
			g.label(dst, ellipsis(g, d.reason, 11.5, subW), tx, y+18, 11.5, bad)
		case d.note != "":
			g.label(dst, ellipsis(g, d.note, 11.5, subW), tx, y+18, 11.5, color.NRGBA{R: 224, G: 160, B: 112, A: 255})
		case d.current:
			g.label(dst, "현재 임명 중인 부관입니다.", tx, y+18, 11.5, depInk)
		default:
			g.label(dst, ellipsis(g, fmt.Sprintf("%s · 매력 %d", d.where, d.charm), 11.5, subW), tx, y+18, 11.5, muted)
		}
		// Compact 2×4 battle stat grid + 1-line attribute / vs-current summary
		statBoxR := image.Rect(r.Min.X+10, r.Min.Y+45, r.Max.X-10, r.Min.Y+105)
		rect(dst, float32(statBoxR.Min.X), float32(statBoxR.Min.Y), float32(statBoxR.Dx()), float32(statBoxR.Dy()), uiTheme.WellBg)
		strokeRect(dst, float32(statBoxR.Min.X)+.5, float32(statBoxR.Min.Y)+.5, float32(statBoxR.Dx()-1), float32(statBoxR.Dy()-1), 1, uiTheme.WellRim)
		colW := max(72, (statBoxR.Dx()-16)/4)
		for i, s := range deputyGridStats {
			col, row := i%4, i/4
			cx := float64(statBoxR.Min.X + 8 + col*colW)
			cy := float64(statBoxR.Min.Y + 4 + row*17)
			val, delta := s.get(d.stats), s.get(d.statGains)
			g.label(dst, s.label, cx, cy, 11.5, muted)
			vx := cx + g.width(s.label, 11.5) + 4
			if delta > 0 {
				vs, ds := fmt.Sprint(val), fmt.Sprintf("+%d", delta)
				g.label(dst, vs, vx, cy, 11.5, gold)
				g.label(dst, ds, vx+g.width(vs, 11.5)+4, cy, 11.5, good)
			} else {
				g.label(dst, fmt.Sprint(val), vx, cy, 11.5, faintInk)
			}
		}
		if d.hasCurDep && !d.current {
			g.drawDeputyVsCurLine(dst, d, float64(statBoxR.Min.X+8), float64(statBoxR.Min.Y+40), statBoxR.Max.X-8)
		} else if attrTxt := deputyAttrGainText(d); attrTxt != "" {
			head := "기본 능력 보정: "
			g.label(dst, head, float64(statBoxR.Min.X+8), float64(statBoxR.Min.Y+40), 11.5, muted)
			ax := float64(statBoxR.Min.X+8) + g.width(head, 11.5)
			g.label(dst, ellipsis(g, attrTxt, 11.5, statBoxR.Max.X-8-int(ax)), ax, float64(statBoxR.Min.Y+40), 11.5, good)
		} else {
			g.label(dst, "기본 능력 보정 없음 (특성 효과만 적용)", float64(statBoxR.Min.X+8), float64(statBoxR.Min.Y+40), 11.5, faintInk)
		}
		ty := statBoxR.Max.Y + 5
		if len(d.traitItems) == 0 {
			g.label(dst, "더해지는 특성이 없습니다", float64(r.Min.X+12), float64(ty+4), 12, faintInk)
			return
		}
		focused := g.deputyFocusedTrait(d)
		focusedID := ""
		if focused != nil {
			focusedID = focused.id
		}
		g.drawDeputyTraitChips(dst, d.traitItems, image.Rect(r.Min.X+10, ty, r.Max.X-10, ty+smallChipH), 1, false, focusedID, nil,
			func(id string) { p.depTraitPick = id })
		dy := ty + smallChipH + 4
		if dy+28 <= r.Max.Y-4 && focused != nil {
			g.drawDeputyTraitDetail(dst, focused, image.Rect(r.Min.X+10, dy, r.Max.X-10, r.Max.Y-5))
		}
		return
	}
	// ~140px mode (phone landscape 180%): single-row header + stat strip + chips + 1-line inline trait description
	g.label(dst, d.name, x, y+1, 15, gold)
	lx := x + g.width(d.name, 15) + 8
	if c := g.officer(o, d.id); c != nil && int(lx)+40 < hdrRight {
		lx += g.classRank(dst, c.Def, c.Class, c.Level, fmt.Sprintf(" · Lv%d", c.Level), lx, y+3, 11.5, muted)
	}
	if d.reason == "" && int(lx)+52 < hdrRight {
		ws := fmt.Sprintf("가중치 %.0f%%", d.weight*100)
		g.label(dst, ws, lx+8, y+2, 12, gold)
		lx += g.width(ws, 12) + 16
	}
	if room := hdrRight - int(lx); room > 40 {
		switch {
		case d.reason != "":
			g.label(dst, ellipsis(g, d.reason, 11.5, room), lx, y+3, 11.5, bad)
		case d.note != "":
			g.label(dst, ellipsis(g, d.note, 11.5, room), lx, y+3, 11.5, color.NRGBA{R: 224, G: 160, B: 112, A: 255})
		case d.current:
			g.label(dst, "현재 부관", lx, y+3, 11.5, depInk)
		}
	}
	// Stat gains recessed strip
	statR := image.Rect(r.Min.X+10, r.Min.Y+44, r.Max.X-10, r.Min.Y+66)
	rect(dst, float32(statR.Min.X), float32(statR.Min.Y), float32(statR.Dx()), float32(statR.Dy()), uiTheme.WellBg)
	strokeRect(dst, float32(statR.Min.X)+.5, float32(statR.Min.Y)+.5, float32(statR.Dx()-1), float32(statR.Dy()-1), 1, uiTheme.WellRim)
	if sum := deputyStatGainSummary(d); sum != "" {
		head := "전투 보정: "
		g.label(dst, head, float64(statR.Min.X+8), float64(statR.Min.Y+3), 11.5, muted)
		sx := float64(statR.Min.X+8) + g.width(head, 11.5)
		g.label(dst, ellipsis(g, sum, 11.5, statR.Max.X-8-int(sx)), sx, float64(statR.Min.Y+3), 11.5, good)
	} else {
		g.label(dst, "전투 능력치 보정 없음 (특성 효과만 적용)", float64(statR.Min.X+8), float64(statR.Min.Y+3), 11.5, faintInk)
	}
	ty := statR.Max.Y + 4
	if len(d.traitItems) == 0 {
		g.label(dst, "더해지는 특성이 없습니다", float64(r.Min.X+12), float64(ty+4), 12, faintInk)
		return
	}
	focused := g.deputyFocusedTrait(d)
	focusedID := ""
	if focused != nil {
		focusedID = focused.id
	}
	g.drawDeputyTraitChips(dst, d.traitItems, image.Rect(r.Min.X+10, ty, r.Max.X-10, ty+smallChipH), 1, false, focusedID, nil,
		func(id string) { p.depTraitPick = id })
	dy := ty + smallChipH + 4
	if dy+26 <= r.Max.Y-3 && focused != nil {
		g.drawDeputyTraitDetail(dst, focused, image.Rect(r.Min.X+10, dy, r.Max.X-10, r.Max.Y-4))
	}
}

// deputyCardCompact draws an ultra-compact preview card for very short screens (e.g. 914×411 at 207%).
func (g *Game) deputyCardCompact(dst *ebiten.Image, o core.Observation, d *deputyRow, r image.Rectangle, act action) {
	g.card(dst, r)
	btnW := max(96, int(g.width(act.label, 14))+26)
	btnR := image.Rect(r.Max.X-10-btnW, r.Min.Y+6, r.Max.X-10, r.Min.Y+40)
	g.actionBtn(dst, btnR, act.label, act)

	x, y := float64(r.Min.X+12), float64(r.Min.Y+6)
	g.label(dst, d.name, x, y, 15, gold)
	lx := x + g.width(d.name, 15) + 8
	if d.reason == "" {
		ws := fmt.Sprintf("가중치 %.0f%%", d.weight*100)
		g.label(dst, ws, lx, y+2, 12, gold)
		lx += g.width(ws, 12) + 8
	}
	statRoom := btnR.Min.X - 8 - int(lx)
	if statRoom > 30 {
		switch {
		case d.reason != "":
			g.label(dst, ellipsis(g, d.reason, 11.5, statRoom), lx, y+2, 11.5, faintInk)
		default:
			if sum := deputyStatGainSummary(d); sum != "" {
				g.label(dst, ellipsis(g, sum, 11.5, statRoom), lx, y+2, 11.5, good)
			} else if d.note != "" {
				g.label(dst, ellipsis(g, d.note, 11.5, statRoom), lx, y+2, 11.5, color.NRGBA{R: 224, G: 160, B: 112, A: 255})
			}
		}
	}
	cy := r.Min.Y + 44
	if len(d.traitItems) == 0 {
		g.label(dst, "더해지는 특성이 없습니다", x, float64(cy+4), 12, faintInk)
		return
	}
	g.drawDeputyTraitChips(dst, d.traitItems, image.Rect(r.Min.X+12, cy, r.Max.X-12, r.Max.Y-4), 1, false, "", nil,
		func(id string) { g.deputyInfo = equipChip{"deputy", id} })
}

// deputyCard draws the full candidate preview card in the 부관 tab:
//   - Header: portrait, name, class/Lv, weight, note/reason, and the semantic-colored 부관 임명/교체/해임 button
//   - Stat benefit box: 4×2 battle stat grid with green +deltas, attribute gains, and vs-current-deputy comparison
//   - Trait benefit section: summary counts, classified chips (신규/강화/중복/미발휘), and inline effect description.
func (g *Game) deputyCard(dst *ebiten.Image, o core.Observation, d *deputyRow, r image.Rectangle, shortCard, all bool, act action) {
	p := &g.party
	g.card(dst, r)

	// 1. Header with inline action button on the right
	btnW := max(108, int(g.width(act.label, 14.5))+28)
	btnR := image.Rect(r.Max.X-12-btnW, r.Min.Y+8, r.Max.X-12, r.Min.Y+48)
	g.actionBtn(dst, btnR, act.label, act)

	px, py := float64(r.Min.X+12), float64(r.Min.Y+10)
	if c := g.officer(o, d.id); c != nil {
		g.portrait(dst, c.ID, c.Class, px, py, 36)
	}
	tx := px + 44
	hdrRight := btnR.Min.X - 10
	g.label(dst, d.name, tx, py-2, 16, gold)
	lx := tx + g.width(d.name, 16) + 8
	if c := g.officer(o, d.id); c != nil && int(lx)+40 < hdrRight {
		lx += g.classRank(dst, c.Def, c.Class, c.Level, fmt.Sprintf(" · Lv%d", c.Level), lx, py+2, 12, muted)
	}
	if d.reason == "" && int(lx)+56 < hdrRight {
		ws := fmt.Sprintf("가중치 %.0f%%", d.weight*100)
		g.label(dst, ws, lx+10, py+1, 13, gold)
	}
	subY := py + 21
	subW := max(20, hdrRight-int(tx))
	switch {
	case d.reason != "":
		g.label(dst, ellipsis(g, d.reason, 12, subW), tx, subY, 12, bad)
	case d.note != "":
		g.label(dst, ellipsis(g, d.note, 12, subW), tx, subY, 12, color.NRGBA{R: 224, G: 160, B: 112, A: 255})
	case d.current:
		g.label(dst, "현재 임명 중인 부관입니다.", tx, subY, 12, depInk)
	default:
		g.label(dst, ellipsis(g, fmt.Sprintf("%s · 매력 %d", d.where, d.charm), 12, subW), tx, subY, 12, muted)
	}

	// 2. Stat benefit panel (4×2 battle stats + attribute gains + vs current deputy)
	statTop := r.Min.Y + 54
	statBoxH := 70
	if d.hasCurDep && !d.current {
		statBoxH = 88
	}
	statBoxR := image.Rect(r.Min.X+12, statTop, r.Max.X-12, statTop+statBoxH)
	g.drawDeputyStatBox(dst, d, statBoxR)

	// 3. Trait benefit section: header + classified chips + inline effect description
	ty := statBoxR.Max.Y + 6
	g.label(dst, "특성 이익", float64(r.Min.X+14), float64(ty), 12, gold)
	g.drawDeputyTraitSummary(dst, d, float64(r.Min.X+14)+g.width("특성 이익", 12)+8, float64(ty))
	ty += 20
	if len(d.traitItems) == 0 {
		g.label(dst, "더해지는 특성이 없습니다", float64(r.Min.X+14), float64(ty+2), 12, faintInk)
		return
	}
	focused := g.deputyFocusedTrait(d)
	focusedID := ""
	if focused != nil {
		focusedID = focused.id
	}
	detailH := 60
	if shortCard {
		detailH = 34
	}
	bottom := r.Max.Y - 8
	chipMaxY := bottom - detailH - 6
	if chipMaxY-ty < smallChipH {
		detailH = 0
		chipMaxY = bottom
	}
	lines := max(1, (chipMaxY-ty+smallChipPitch-smallChipH)/smallChipPitch)
	usedH := g.drawDeputyTraitChips(dst, d.traitItems, image.Rect(r.Min.X+12, ty, r.Max.X-12, chipMaxY), lines, all, focusedID,
		func() { p.depAll = !p.depAll },
		func(id string) { p.depTraitPick = id })
	if detailH > 0 && focused != nil {
		dy := ty + usedH + 6
		if dy+30 <= bottom {
			g.drawDeputyTraitDetail(dst, focused, image.Rect(r.Min.X+12, dy, r.Max.X-12, bottom))
		}
	}
}
