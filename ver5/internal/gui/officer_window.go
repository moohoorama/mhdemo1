package gui

import (
	"fmt"
	"image"
	"image/color"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"srpg/internal/content"
	"srpg/internal/core"
)

// officerTabs are the tabs available even during battle.
var officerTabs = []string{"열전", "특성", "장비"}
var officerManagementTabs = append(slices.Clone(officerTabs), "부관")

// partyWindow is the officers' window of the walk, filling the screen: the officers listed on the left and the
// picked one on the right, where traits, equipment and deputies are managed.
// It can show the officers as a table instead, or the belongings.
func (g *Game) partyWindow(dst *ebiten.Image, x, y, w, h int) {
	if g.S.Engine == nil {
		return
	}
	o := g.S.View()
	p := &g.party
	roster := g.roster(o)
	if p.learning { // a level-up's learning lists only the officers waiting to learn
		waiting := slices.DeleteFunc(slices.Clone(roster), func(c core.Character) bool {
			return !slices.ContainsFunc(g.learn, func(l core.Learner) bool { return l.ID == c.ID })
		})
		if len(waiting) > 0 {
			roster = waiting
		}
	}
	roster = pairRoster(roster)
	if !containsID(roster, g.selected) && len(roster) > 0 {
		g.selected = roster[0].ID
	}
	// one switch at the top left for the three views: the list beside the picked officer, the table, the belongings
	view := 0
	switch {
	case p.items:
		view = 2
	case p.table:
		view = 1
	}
	narrow := sheetNarrow(w)
	tabX := x + 8
	if narrow {
		tabX = x + portraitEdgeInset
	}
	viewsEnd := g.tabRow(dst, tabX, y+4, []string{"목록", "표", "소지품"}, view, func(i int) { p.table, p.items, p.insu = i == 1, i == 2, insuState{} })
	if view == 2 && g.overlay() == "party" && slices.ContainsFunc(roster, func(c core.Character) bool {
		return len(g.equipmentAdvice(o, c.ID)) > 0
	}) {
		recommendationRim(dst, g.tabRect(tabX, y+4, []string{"목록", "표", "소지품"}, 0).Inset(4))
	}
	seal, promote := g.promoteGuide()
	promote = promote && g.overlay() == "party"
	if promote && view != 2 {
		g.promoteRim(dst, g.tabRect(tabX, y+4, []string{"목록", "표", "소지품"}, 2))
	}
	switch {
	case p.items:
		rect(dst, float32(x+8), float32(y+52), float32(w-16), 1, goldDim)
		g.moneyLabel(dst, float64(x+w-16), float64(y+16), 15)
		if p.insu.item != "" {
			g.insuPicker(dst, o, x, y+64, w, h-64-64)
			acts := g.insuActs()
			g.closeRow(dst, x+w-16, y+h-60, func() { p.insu = insuState{} }, acts...)
			if promote && p.insu.item == seal && p.insu.pick != "" {
				g.promoteRim(dst, g.actionRect(x+w-16, y+h-60, insuPreviewLabel, acts...))
			}
			return
		}
		cur := g.belongingsTab(dst, o, x, y+64, w, h-64-64)
		var acts []action
		if eff := g.S.Data.Items[cur].Effect; eff == content.ItemPromote || eff == content.ItemLearnTrait {
			var open func()
			if g.insuUsable(o, cur) {
				open = func() { g.openInsu(cur) }
			}
			lbl := "승급하기"
			if eff == content.ItemLearnTrait {
				lbl = "사용하기"
			}
			acts = append(acts, action{lbl, true, open})
		}
		g.closeRow(dst, x+w-16, y+h-60, g.closeOverlay, acts...)
		if promote && cur == seal {
			g.promoteRim(dst, g.actionRect(x+w-16, y+h-60, "승급하기", acts...))
		}
		return
	case p.table:
		g.officerTable(dst, o, roster, image.Rect(x, y, x+w, y+h), viewsEnd)
		g.closeRow(dst, x+w-16, y+h-60, g.closeOverlay)
		return
	}
	if narrow {
		// Portrait / narrow master-detail: paired horizontal drag-scroll officer strip + square-ish detail below!
		padX := portraitEdgeInset
		rect(dst, float32(x+padX), float32(y+52), float32(w-2*padX), 1, goldDim)
		cntTxt := fmt.Sprintf("%d명", len(roster))
		g.label(dst, cntTxt, float64(x+w-padX)-g.width(cntTxt, 14), float64(y+18), 14, muted)
		stripY := y + 58
		const stripH = 116
		stripR := image.Rect(x+padX, stripY, x+w-padX, stripY+stripH)
		g.drawPortraitOfficerStrip(dst, o, roster, stripR, &p.rosterStrip, g.overlay() == "party",
			func(id string) { g.selected, p.trait = id, "" },
			func(_, depID string) { g.selected, p.trait = depID, "" },
		)

		var of *core.Character
		for i := range o.Characters {
			if o.Characters[i].ID == g.selected {
				of = &o.Characters[i]
			}
		}
		if of == nil {
			g.mBtn(dst, image.Rect(x+w-padX-148, y+h-60, x+w-padX, y+h-60+touchH), "닫기", false, g.closeOverlay)
			return
		}
		dy := stripY + stripH + 6
		rect(dst, float32(x+padX), float32(dy), float32(w-2*padX), 1, goldDim)
		dy += 8
		nx := float64(x + padX)
		if p.learning {
			g.tag(dst, "레벨 업", nx, float64(dy+8))
			nx += g.width("레벨 업", 13) + 28
		}
		g.label(dst, g.name(of.ID), nx, float64(dy+6), 18, gold)
		cls := fmt.Sprintf("%s · Lv%d", g.S.Data.Classes[of.Class].Name, of.Level)
		g.label(dst, cls, nx+g.width(g.name(of.ID), 18)+10, float64(dy+10), 13, muted)
		dy += 40
		tabs := officerTabs
		if o.Dialogue.Kind == "explore" && !p.learning {
			tabs = officerManagementTabs
		}
		p.tab = min(p.tab, len(tabs)-1)
		tw := (w - 2*padX - (len(tabs)-1)*6) / len(tabs)
		for i, tname := range tabs {
			idx := i
			tr := image.Rect(x+padX+i*(tw+6), dy, x+padX+i*(tw+6)+tw, dy+touchH)
			g.mBtn(dst, tr, tname, p.tab == idx, func() { p.tab = idx })
			if p.tab == idx {
				rect(dst, float32(tr.Min.X+4), float32(tr.Max.Y-4), float32(tr.Dx()-8), 3, gold)
			} else if g.overlay() == "party" && i == 2 && len(g.equipmentAdvice(o, of.ID)) > 0 {
				rect(dst, float32(tr.Max.X-13), float32(tr.Min.Y+7), 7, 7, gold)
			}
		}
		body := image.Rect(x+padX, dy+touchH+10, x+w-padX, y+h-68)
		var acts []action
		switch p.tab {
		case 0:
			g.officerBio(dst, o, of, body)
		case 1:
			acts = append(acts, g.officerTraits(dst, of, body)...)
		case 2:
			if lead := g.servedBy(o, of.ID); lead != "" {
				g.label(dst, "부관은 장비를 장착할 수 없습니다. "+g.name(lead)+"의 부관을 그만두면 장비를 들 수 있습니다.", float64(body.Min.X), float64(body.Min.Y+16), 14, muted)
			} else {
				g.officerEquipment(dst, of, body)
			}
		case 3:
			acts = g.officerDeputy(dst, o, of, body)
		}
		if len(acts) == 0 {
			g.mBtn(dst, image.Rect(x+w-padX-148, y+h-60, x+w-padX, y+h-60+touchH), "닫기", false, g.closeOverlay)
		} else {
			g.closeRow(dst, x+w-padX, y+h-60, g.closeOverlay, acts...)
		}
		return
	}
	listW := 300
	if w >= 1100 {
		listW = 340
	}
	rect(dst, float32(x+listW), float32(y+8), 1, float32(h-16), goldDim)
	rect(dst, float32(x+8), float32(y+52), float32(listW-16), 1, goldDim)
	g.label(dst, fmt.Sprintf("%d명", len(roster)), float64(viewsEnd+10), float64(y+19), 13, muted)
	g.listRows(dst, &p.officers, image.Rect(x+6, y+54, x+listW-4, y+h-6), len(roster), listRowH, func(i int, rr image.Rectangle) {
		c := roster[i]
		note, noteC := fmt.Sprintf("특성치 %d", c.Points), muted
		if g.hasAffordable(c) {
			noteC = good
		}
		g.officerPairRow(dst, o, rr, c, pairRowKind(roster, c), c.ID == g.selected, note, noteC)
		if g.overlay() == "party" && len(g.equipmentAdvice(o, c.ID)) > 0 {
			left := rr.Min.X + 62
			right := left + int(g.width(g.name(c.ID), 16)) + 4
			recommendationRim(dst, image.Rect(left-4, rr.Min.Y+4, right, rr.Min.Y+29))
		}
	}, func(i int) { g.selected, p.trait = roster[i].ID, "" })

	var of *core.Character
	for i := range o.Characters {
		if o.Characters[i].ID == g.selected {
			of = &o.Characters[i]
		}
	}
	if of == nil {
		return
	}
	rx := x + listW + 16
	nx := float64(rx)
	if p.learning {
		g.tag(dst, "레벨 업", nx, float64(y+14))
		nx += g.width("레벨 업", 13) + 30
	}
	g.label(dst, g.name(of.ID), nx, float64(y+12), 18, gold)
	tx := int(nx+g.width(g.name(of.ID), 18)) + 18
	tabs := officerTabs
	if o.Dialogue.Kind == "explore" && !p.learning {
		tabs = officerManagementTabs
	}
	p.tab = min(p.tab, len(tabs)-1)
	g.tabRow(dst, tx, y+4, tabs, p.tab, func(i int) { p.tab = i })
	if g.overlay() == "party" && p.tab != 2 && len(g.equipmentAdvice(o, of.ID)) > 0 {
		recommendationRim(dst, g.tabRect(tx, y+4, officerTabs, 2).Inset(4))
	}
	rect(dst, float32(rx), float32(y+52), float32(x+w-16-rx), 1, goldDim)
	body := image.Rect(rx, y+60, x+w-16, y+h-64)
	var acts []action
	switch p.tab {
	case 0:
		g.officerBio(dst, o, of, body)
	case 1:
		acts = append(acts, g.officerTraits(dst, of, body)...)
	case 2:
		if lead := g.servedBy(o, of.ID); lead != "" {
			g.label(dst, "부관은 장비를 장착할 수 없습니다. "+g.name(lead)+"의 부관을 그만두면 장비를 들 수 있습니다.", float64(body.Min.X), float64(body.Min.Y+16), 14, muted)
		} else {
			g.officerEquipment(dst, of, body)
		}
	case 3:
		acts = g.officerDeputy(dst, o, of, body)
	}
	g.closeRow(dst, x+w-16, y+h-60, g.closeOverlay, acts...)
}

// drawPortraitOfficerStrip draws a horizontal touch-drag-scrollable officer strip where each lead officer
// is grouped with their deputy (large lead portrait + bottom-right deputy medal, matching the sortie grid).
func (g *Game) drawPortraitOfficerStrip(dst *ebiten.Image, o core.Observation, roster []core.Character, r image.Rectangle, l *tableList, showAdvice bool, onPickLead func(id string), onPickDeputy func(leadID, depID string)) {
	// Group lead + deputy into a single card by listing only non-deputy officers on the strip.
	cards := make([]core.Character, 0, len(roster))
	for _, c := range roster {
		if g.servedBy(o, c.ID) == "" {
			cards = append(cards, c)
		}
	}
	if len(cards) == 0 {
		return
	}
	const gap = 8
	const barH = 8
	cardArea := image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Max.Y-barH-4)
	fit := min(len(cards), max(1, (cardArea.Dx()+gap)/96))
	cardW := (cardArea.Dx() - (fit-1)*gap) / fit
	stepW := cardW + gap

	l.top = max(0, min(l.top, len(cards)-fit))
	l.end = max(0, len(cards)-fit)

	area := g.beginHScroll(r, l, stepW)
	for i := 0; i < fit && l.top+i < len(cards); i++ {
		c := cards[l.top+i]
		cx := cardArea.Min.X + i*stepW
		cr := image.Rect(cx, cardArea.Min.Y, cx+cardW, cardArea.Max.Y)
		dep := g.officer(o, c.Deputy)
		leadSel := c.ID == g.selected
		depSel := dep != nil && dep.ID == g.selected
		id := c.ID
		g.mBtn(dst, cr, "", leadSel || depSel, func() { onPickLead(id) })

		face := min(58, cardW-20)
		fx := cr.Min.X + (cardW-face)/2
		fy := cr.Min.Y + 6
		g.portrait(dst, c.ID, c.Class, float64(fx), float64(fy), float64(face))
		if dep != nil {
			const medalSz = 28
			mx := min(cr.Max.X-4, fx+face+6)
			my := fy + face + 2
			medalR := image.Rect(mx-medalSz, my-medalSz, mx, my)
			g.sortieMedalPlate(dst, medalR, dep, g.sortieLight(c.ID+"/strip-dep", depSel))
			if depSel {
				g.sortieRoundRim(dst, medalR, gold)
			}
			depID := dep.ID
			g.addButton(medalR.Inset(-3), g.name(depID), func() { onPickDeputy(id, depID) })
		}
		nm := ellipsis(g, g.name(c.ID), 13, cardW-8)
		g.label(dst, nm, float64(cr.Min.X+cardW/2)-g.width(nm, 13)/2, float64(fy+face+4), 13, ink)
		lv := fmt.Sprintf("Lv.%d", c.Level)
		if dep != nil {
			lv = ellipsis(g, fmt.Sprintf("Lv.%d·%s", c.Level, g.name(dep.ID)), 10, cardW-6)
		}
		g.label(dst, lv, float64(cr.Min.X+cardW/2)-g.width(lv, 10)/2, float64(fy+face+21), 10, muted)
		if showAdvice && len(g.equipmentAdvice(o, c.ID)) > 0 {
			rect(dst, float32(cr.Max.X-11), float32(cr.Min.Y+5), 7, 7, gold)
		}
	}
	if len(cards) > fit {
		track := image.Rect(r.Min.X, cardArea.Max.Y+4, r.Max.X, r.Max.Y)
		g.tableHBar(dst, l, track, fit, len(cards))
	}
	g.endScroll(area)
}

// tableHBar draws a horizontal scrollbar for a drag-scrollable horizontal strip.
func (g *Game) tableHBar(dst *ebiten.Image, l *tableList, track image.Rectangle, fit, n int) {
	rect(dst, float32(track.Min.X), float32(track.Min.Y), float32(track.Dx()), float32(track.Dy()), trough)
	if n <= fit || track.Dx() <= 0 {
		return
	}
	tw := max(28, track.Dx()*fit/n)
	tx := track.Min.X + (track.Dx()-tw)*l.top/max(1, n-fit)
	thumb := image.Rect(tx, track.Min.Y, tx+tw, track.Max.Y)
	c := goldDim
	if hovered(thumb) || (g.tableDrag != nil && g.tableDrag.l == l && g.tableDrag.perPx > 0) {
		c = gold
	}
	rect(dst, float32(thumb.Min.X), float32(thumb.Min.Y), float32(thumb.Dx()), float32(thumb.Dy()), c)
	g.addGrab(track, func() {
		x, y := cursorPos()
		p := image.Pt(x, y)
		if p.In(thumb) {
			g.tableDrag = &tableDrag{l: l, horiz: true, press: p, top: l.top, perPx: float64(n-fit) / float64(max(1, track.Dx()-tw))}
			return
		}
		if x < thumb.Min.X {
			l.top = max(0, l.top-fit)
		} else {
			l.top = min(n-fit, l.top+fit)
		}
	})
}

// tag is a small red plate with a label, as the window titles are.
func (g *Game) tag(dst *ebiten.Image, s string, x, y float64) {
	w := g.width(s, 13) + 20
	rect(dst, float32(x), float32(y), float32(w), 24, color.NRGBA{R: 108, G: 30, B: 26, A: 255})
	strokeRect(dst, float32(x)+.5, float32(y)+.5, float32(w-1), 23, 1, gold)
	g.label(dst, s, x+10, y+3, 13, ink)
}

// hasAffordable tells whether officer c could learn a trait with the points they have.
func (g *Game) hasAffordable(c core.Character) bool {
	for _, id := range g.S.Engine.Learnable(c.ID) {
		if g.S.Data.Traits[id].Cost <= c.Points {
			return true
		}
	}
	return false
}

var attrNames = []string{"통솔", "무력", "지력", "민첩", "운", "매력"}

// measureLines is the width and height of text s at size.
func measureLines(g *Game, s string, size float64) (float64, float64) {
	n := 1
	for _, c := range s {
		if c == '\n' {
			n++
		}
	}
	return g.width(s, size), float64(n) * size * 1.45
}

// unitEquipment is the unit detail's 장비 tab: a card for each slot with the piece, what it adds and the traits it
// gives; pressing a card opens that slot's picker.
func (g *Game) unitEquipment(dst *ebiten.Image, of *core.Character, r image.Rectangle) {
	slots := g.equipSlotsFor(of)
	cw := (r.Dx() - (len(slots)-1)*8) / len(slots)
	for i, slot := range slots {
		c := image.Rect(r.Min.X+i*(cw+8), r.Min.Y, r.Min.X+i*(cw+8)+cw, r.Min.Y+190)
		g.card(dst, c)
		slot := slot
		g.addButton(c, slotNames[slot], func() {
			g.openOverlay("equipment")
			g.openPicker(slot)
		})
		if hovered(c) {
			strokeRect(dst, float32(c.Min.X)+.5, float32(c.Min.Y)+.5, float32(c.Dx()-1), float32(c.Dy()-1), 1, gold)
		}
		x, y := float64(c.Min.X+14), float64(c.Min.Y+14)
		id, worn := of.Equipment[slot]
		if !worn {
			g.itemIcon(dst, slotIcons[slot], x+3, y+3, 1.25, true)
			g.label(dst, "비어 있음", x, y+56, 16, muted)
			g.label(dst, slotNames[slot], x, y+80, 12, muted)
			continue
		}
		eq := g.S.Data.Equipment[id]
		g.itemIcon(dst, eq.Icon, x+3, y+3, 1.25, false)
		g.label(dst, eq.Name, x, y+56, 16, ink)
		if done, total := g.equipUpgradeProgress(id); total > 0 {
			drawEquipPips(dst, x+g.width(eq.Name, 16)+6, y+67, done, total)
		}
		g.label(dst, ellipsis(g, slotNames[slot]+" · "+bonusText(eq.Bonus, nil), 12, cw-28), x, y+80, 12, muted)
		cx := int(x)
		for _, t := range eq.Traits {
			e := g.heldTraitEntry(t)
			cx += g.traitChip(dst, cx, int(y+104), e, false, nil) + 6
		}
	}
	g.label(dst, "칸을 누르면 그 슬롯의 장비를 고릅니다.", float64(r.Min.X), float64(r.Min.Y+202), 13, muted)
}

// officerView is a kind of the officers' table: the columns after the name.
var officerViews = []string{"기본", "전투력", "열전", "장비"}

// officerTable shows the officers as a table, one row each and 48 high, in the columns of the kind picked (its tabs
// right of the view switch, after); a row opens that officer in the list.
func (g *Game) officerTable(dst *ebiten.Image, o core.Observation, roster []core.Character, r image.Rectangle, after int) {
	p := &g.party
	rect(dst, float32(after+12), float32(r.Min.Y+14), 1, 28, goldDim)
	g.tabRow(dst, after+24, r.Min.Y+4, officerViews, p.view, func(i int) { p.view, p.officerList.order = i, tableSort{} })
	rect(dst, float32(r.Min.X+8), float32(r.Min.Y+52), float32(r.Dx()-16), 1, goldDim)
	type row struct {
		c     core.Character
		s     core.Stats
		attrs [6]int
		boss  string
	}
	bossOf := map[string]string{}
	for _, c := range roster {
		if c.Deputy != "" {
			bossOf[c.Deputy] = c.ID
		}
	}
	rows := make([]row, 0, len(roster))
	for _, c := range roster {
		s, a, _ := g.S.Engine.DeputyStats(c.ID, "")
		rows = append(rows, row{c, s, a, bossOf[c.ID]})
	}
	num := func(key, label string, f func(*row) int) column[row] {
		return column[row]{key: key, label: label, get: func(r *row) (string, float64) { v := f(r); return fmt.Sprint(v), float64(v) }}
	}
	cols := []column[row]{{key: "name", label: "장수", w: 180, text: true, left: true, pad: 44,
		get: func(r *row) (string, float64) { return g.name(r.c.ID), 0 },
		after: func(dst *ebiten.Image, r *row, cell image.Rectangle) {
			face := 32
			if r.boss != "" {
				face = 26
			}
			g.portrait(dst, r.c.ID, r.c.Class, float64(cell.Min.X+4), float64(cell.Min.Y+(cell.Dy()-face)/2), float64(face))
			if g.overlay() == "party" && len(g.equipmentAdvice(o, r.c.ID)) > 0 {
				cell.Min.X += 42
				recommendationRim(dst, cell.Inset(4))
			}
		}}}
	switch p.view {
	case 0:
		cols = append(cols, column[row]{key: "class", label: "병종", text: true, get: func(r *row) (string, float64) { return g.className(r.c.Class), 0 },
			show: func(r *row, ink color.Color, w float64) (string, color.Color) {
				if g.canPromote(r.c.Def, r.c.Class, r.c.Level) {
					return g.className(r.c.Class), promoteC
				}
				return g.className(r.c.Class), ink
			}},
			num("level", "레벨", func(r *row) int { return r.c.Level }), num("hp", "병력", func(r *row) int { return r.s.MaxHP }),
			num("mp", "병법치", func(r *row) int { return r.s.MaxMP }), num("points", "특성치", func(r *row) int { return r.c.Points }))
	case 1:
		for _, s := range statRows[2:] {
			s := s
			cols = append(cols, num(s.name, s.name, func(r *row) int { return s.get(r.s) }))
		}
	case 2:
		for i, a := range attrNames {
			i := i
			cols = append(cols, num(a, a, func(r *row) int { return r.attrs[i] }))
		}
	case 3:
		for _, slot := range equipSlots {
			slot := slot
			cols = append(cols, column[row]{key: slot, label: slotNames[slot], text: true, get: func(r *row) (string, float64) {
				if id, ok := r.c.Equipment[slot]; ok {
					return g.itemName(id), 0
				}
				return "—", 0
			}})
		}
	}
	drawTable(g, dst, &p.officerList, table[row]{
		cols: cols, rowH: touchH, headH: 32, size: 15, center: true,
		pair:     func(r *row) (string, string) { return r.c.ID, r.boss },
		selected: func(r *row) bool { return r.c.ID == g.selected },
		pick:     func(r *row) { g.selected, p.table, p.detail = r.c.ID, false, true },
	}, rows, image.Rect(r.Min.X+12, r.Min.Y+60, r.Max.X-12, r.Max.Y-72))
}
