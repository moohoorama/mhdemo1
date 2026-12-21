package gui

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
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
			acts = append(acts, action{label: lbl, main: true, click: open, role: "item"})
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
			g.roleBtn(dst, image.Rect(x+w-padX-148, y+h-60, x+w-padX, y+h-60+touchH), "닫기", "닫기", "cancel", g.closeOverlay)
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
			g.roleBtn(dst, image.Rect(x+w-padX-148, y+h-60, x+w-padX, y+h-60+touchH), "닫기", "닫기", "cancel", g.closeOverlay)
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

// portraitStripItem holds the horizontal-strip geometry for one lead officer and optional deputy.
type portraitStripItem struct {
	lead   core.Character
	dep    *core.Character
	groupR image.Rectangle // dashed rounded box when dep != nil
	leadR  image.Rectangle // lead portrait rectangle
	depR   image.Rectangle // deputy portrait rectangle (slightly smaller, shifted close to lead's right)
	fullW  int             // total horizontal width occupied by this group
}

// portraitStripLayout computes the horizontal left-to-right 1-row layout for portrait officer management:
// each lead stands in order; if paired with a deputy, the deputy sits slightly smaller right beside the lead
// (close inner spacing) and both are enclosed in a dashed rounded rectangle.
func (g *Game) portraitStripLayout(o core.Observation, roster []core.Character, r image.Rectangle, topIdx int) (items []portraitStripItem, totalGroups, visibleGroups, avgStepW int, cardArea image.Rectangle) {
	leads := make([]core.Character, 0, len(roster))
	for _, c := range roster {
		if g.servedBy(o, c.ID) == "" {
			leads = append(leads, c)
		}
	}
	totalGroups = len(leads)
	const barH = 8
	cardArea = image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Max.Y-barH-4)
	if totalGroups == 0 || cardArea.Dy() < 24 {
		return nil, 0, 0, 72, cardArea
	}

	const (
		pairPad      = 5
		pairInnerGap = 2  // deputy shifted close to lead's right edge
		groupGap     = 12 // clear separation between distinct units/pairs
		nameBand     = 18
	)
	leadH := min(60, max(36, cardArea.Dy()-nameBand-2*pairPad))
	leadW := max(32, leadH*70/84)
	depH := max(30, leadH*78/100)
	depW := max(26, leadW*78/100)
	leadY := cardArea.Min.Y + pairPad
	depY := leadY + (leadH - depH)

	// Measure each group's width first so topIdx can be clamped safely.
	widths := make([]int, totalGroups)
	sumW := 0
	for i, c := range leads {
		if g.officer(o, c.Deputy) != nil {
			widths[i] = 2*pairPad + leadW + pairInnerGap + depW
		} else {
			widths[i] = leadW + 4
		}
		sumW += widths[i] + groupGap
	}
	avgStepW = max(56, sumW/totalGroups)

	// Determine how many groups fit from the tail to compute max valid scroll top.
	fitTail := 0
	accW := 0
	for i := totalGroups - 1; i >= 0; i-- {
		add := widths[i]
		if fitTail > 0 {
			add += groupGap
		}
		if accW+add > cardArea.Dx() && fitTail > 0 {
			break
		}
		accW += add
		fitTail++
	}
	maxTop := max(0, totalGroups-max(1, fitTail))
	topIdx = max(0, min(topIdx, maxTop))

	// Lay out all groups starting relative to topIdx (items before topIdx get negative X for smooth morphing).
	xLeft := cardArea.Min.X + 2
	xs := make([]int, totalGroups)
	xs[topIdx] = xLeft
	for i := topIdx + 1; i < totalGroups; i++ {
		xs[i] = xs[i-1] + widths[i-1] + groupGap
	}
	for i := topIdx - 1; i >= 0; i-- {
		xs[i] = xs[i+1] - groupGap - widths[i]
	}

	items = make([]portraitStripItem, totalGroups)
	for i, c := range leads {
		dep := g.officer(o, c.Deputy)
		gx := xs[i]
		gw := widths[i]
		it := portraitStripItem{lead: c, dep: dep, fullW: gw}
		if dep != nil {
			lx := gx + pairPad
			dx := lx + leadW + pairInnerGap
			it.leadR = image.Rect(lx, leadY, lx+leadW, leadY+leadH)
			it.depR = image.Rect(dx, depY, dx+depW, depY+depH)
			it.groupR = image.Rect(gx, leadY-pairPad, gx+gw, leadY+leadH+nameBand)
		} else {
			lx := gx + 2
			it.leadR = image.Rect(lx, leadY, lx+leadW, leadY+leadH)
			it.groupR = image.Rect(gx, leadY-pairPad, gx+gw, leadY+leadH+nameBand)
		}
		if i >= topIdx && it.groupR.Max.X <= cardArea.Max.X+2 {
			visibleGroups++
		}
		items[i] = it
	}
	visibleGroups = max(1, visibleGroups)
	return items, totalGroups, visibleGroups, avgStepW, cardArea
}

// roundedRectPoint maps perimeter distance d along a rounded rectangle to (px, py).
func roundedRectPoint(x, y, w, h, rad, d float64) (float64, float64) {
	rad = min(rad, min(w/2, h/2))
	topL := w - 2*rad
	sideL := h - 2*rad
	arcL := math.Pi * rad / 2
	// Top straight
	if d <= topL {
		return x + rad + d, y
	}
	d -= topL
	// Top-right arc (-pi/2 -> 0)
	if d <= arcL {
		a := -math.Pi/2 + (d/max(1e-6, arcL))*(math.Pi/2)
		return x + w - rad + math.Cos(a)*rad, y + rad + math.Sin(a)*rad
	}
	d -= arcL
	// Right straight
	if d <= sideL {
		return x + w, y + rad + d
	}
	d -= sideL
	// Bottom-right arc (0 -> pi/2)
	if d <= arcL {
		a := (d / max(1e-6, arcL)) * (math.Pi / 2)
		return x + w - rad + math.Cos(a)*rad, y + h - rad + math.Sin(a)*rad
	}
	d -= arcL
	// Bottom straight
	if d <= topL {
		return x + w - rad - d, y + h
	}
	d -= topL
	// Bottom-left arc (pi/2 -> pi)
	if d <= arcL {
		a := math.Pi/2 + (d/max(1e-6, arcL))*(math.Pi/2)
		return x + rad + math.Cos(a)*rad, y + h - rad + math.Sin(a)*rad
	}
	d -= arcL
	// Left straight
	if d <= sideL {
		return x, y + h - rad - d
	}
	d -= sideL
	// Top-left arc (pi -> 3pi/2)
	a := math.Pi + min(1, d/max(1e-6, arcL))*(math.Pi/2)
	return x + rad + math.Cos(a)*rad, y + rad + math.Sin(a)*rad
}

// strokeDashedRoundedRect draws a dashed rounded rectangle outline in logical UI coordinates.
func strokeDashedRoundedRect(dst *ebiten.Image, r image.Rectangle, rad, dash, gap, width float64, c color.Color) {
	if r.Dx() <= 2 || r.Dy() <= 2 {
		return
	}
	x, y, w, h := float64(r.Min.X)+.5, float64(r.Min.Y)+.5, float64(r.Dx()-1), float64(r.Dy()-1)
	rad = min(rad, min(w/2, h/2))
	perim := 2*(w-2*rad) + 2*(h-2*rad) + 2*math.Pi*rad
	if perim <= 1 {
		return
	}
	var path vector.Path
	step := dash + gap
	for s := 0.0; s < perim; s += step {
		e := min(perim, s+dash)
		segs := max(1, int(math.Ceil((e-s)/2.5)))
		px, py := roundedRectPoint(x, y, w, h, rad, s)
		path.MoveTo(float32(px), float32(py))
		for k := 1; k <= segs; k++ {
			d := s + (e-s)*float64(k)/float64(segs)
			nx, ny := roundedRectPoint(x, y, w, h, rad, d)
			path.LineTo(float32(nx), float32(ny))
		}
	}
	var cs ebiten.ColorScale
	cs.ScaleWithColor(c)
	strokePath(dst, &path, vector.StrokeOptions{Width: float32(width), LineCap: vector.LineCapRound}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: cs})
}

// drawPortraitOfficerStrip draws a horizontal touch-drag-scrollable 1-row officer strip:
// leads stand left-to-right; each deputy sits slightly smaller right next to their lead (shifted close),
// and the lead+deputy pair is grouped inside a dashed rounded rectangle.
func (g *Game) drawPortraitOfficerStrip(dst *ebiten.Image, o core.Observation, roster []core.Character, r image.Rectangle, l *tableList, showAdvice bool, onPickLead func(id string), onPickDeputy func(leadID, depID string)) {
	items, totalGroups, visibleGroups, avgStepW, cardArea := g.portraitStripLayout(o, roster, r, l.top)
	if totalGroups == 0 {
		return
	}
	l.top = max(0, min(l.top, max(0, totalGroups-visibleGroups)))
	l.end = max(0, totalGroups-visibleGroups)

	area := g.beginHScroll(r, l, avgStepW)
	cdst := clipped(dst, cardArea)
	for i := l.top; i < len(items); i++ {
		it := items[i]
		if it.groupR.Min.X >= cardArea.Max.X {
			break
		}
		if it.groupR.Max.X > cardArea.Max.X+2 && i > l.top {
			break
		}
		c := it.lead
		dep := it.dep
		leadSel := c.ID == g.selected
		depSel := dep != nil && dep.ID == g.selected

		if dep != nil {
			// Subtle tinted fill + dashed rounded rectangle binding lead and deputy
			var fillP vector.Path
			roundedPath(&fillP, float32(it.groupR.Min.X), float32(it.groupR.Min.Y), float32(it.groupR.Dx()), float32(it.groupR.Dy()), 8)
			var fcs ebiten.ColorScale
			fcs.ScaleWithColor(color.NRGBA{R: 217, G: 178, B: 95, A: 20})
			fillPath(cdst, &fillP, &vector.DrawPathOptions{AntiAlias: true, ColorScale: fcs})
			dashC := color.NRGBA{R: 196, G: 158, B: 84, A: 220}
			if leadSel || depSel {
				dashC = gold
			}
			strokeDashedRoundedRect(cdst, it.groupR, 8, 5, 3.5, 1.5, dashC)
		}

		// Lead portrait
		g.sortieSlot(cdst, it.leadR)
		g.sortieLeadArt(cdst, &c, it.leadR, g.sortieLight("strip/"+c.ID, leadSel))
		if leadSel {
			g.sortieSlotRim(cdst, it.leadR, gold)
		} else if showAdvice && len(g.equipmentAdvice(o, c.ID)) > 0 {
			recommendationRim(cdst, it.leadR)
		}
		nm := ellipsis(g, g.name(c.ID), 11, it.leadR.Dx()+4)
		g.label(cdst, nm, float64(it.leadR.Min.X+it.leadR.Dx()/2)-g.width(nm, 11)/2, float64(it.leadR.Max.Y+2), 11, ink)
		if hit := it.leadR.Intersect(cardArea); !hit.Empty() {
			id := c.ID
			g.addButton(hit, g.name(id), func() { onPickLead(id) })
		}

		// Deputy portrait (slightly smaller, close to lead's right)
		if dep != nil {
			g.sortieSlot(cdst, it.depR)
			g.sortieLeadArt(cdst, dep, it.depR, g.sortieLight("strip/"+dep.ID, depSel))
			if depSel {
				g.sortieSlotRim(cdst, it.depR, gold)
			} else {
				g.sortieSlotRim(cdst, it.depR, depRim)
			}
			dnm := ellipsis(g, g.name(dep.ID), 10, it.depR.Dx()+4)
			g.label(cdst, dnm, float64(it.depR.Min.X+it.depR.Dx()/2)-g.width(dnm, 10)/2, float64(it.depR.Max.Y+2), 10, dimInk)
			if hit := it.depR.Intersect(cardArea); !hit.Empty() {
				leadID, depID := c.ID, dep.ID
				g.addButton(hit, g.name(depID), func() { onPickDeputy(leadID, depID) })
			}
		}
	}
	if totalGroups > visibleGroups {
		track := image.Rect(r.Min.X, cardArea.Max.Y+4, r.Max.X, r.Max.Y)
		g.tableHBar(dst, l, track, visibleGroups, totalGroups)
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
