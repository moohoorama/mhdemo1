package gui

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"srpg/internal/core"
)

// A card lights up at once and dims over sortieDimSeconds.
const sortieDimSeconds = 0.2

type sortieTransition struct {
	from, started float64
	active        bool
}

func (f sortieTransition) value(now float64) float64 {
	if f.active {
		return 1
	}
	return max(0, f.from-(now-f.started)/sortieDimSeconds)
}

func (f *sortieTransition) update(now float64, active bool) float64 {
	if f.active != active {
		*f = sortieTransition{from: f.value(now), started: now, active: active}
	}
	return f.value(now)
}

func (g *Game) sortieGrid(dst *ebiten.Image, o core.Observation, r image.Rectangle) {
	g.label(dst, "출전 부대", float64(r.Min.X+4), float64(r.Min.Y+6), 15, gold)
	if slot := g.campaignSlot(); slot != nil {
		g.cornerButton(dst, image.Rect(r.Max.X-90, r.Min.Y, r.Max.X-2, r.Min.Y+30), slot)
	}
	if slot := g.campaignPolicySlot(); slot != nil {
		g.cornerButton(dst, image.Rect(r.Max.X-184, r.Min.Y, r.Max.X-94, r.Min.Y+30), slot)
	}
	ids := g.sortieSlots(o)
	top := r.Min.Y + 34
	slots := len(ids)
	area := image.Rect(r.Min.X, top, r.Max.X, r.Max.Y)
	avail := area.Dx() - tableBarW - 4
	cols := sortieColumns(avail)
	cw := max(1, avail/cols)
	g.listRows(dst, &g.party.sortieSlots, area, (slots+cols-1)/cols, sortieCellH, func(row int, rr image.Rectangle) {
		for col := range cols {
			if i := row*cols + col; i < slots {
				g.sortieCell(dst, o, ids, i, rr.Min.X+col*cw+(cw-sortieCellW)/2, rr.Min.Y)
			}
		}
	}, nil)
}

// sortieSlots are the grid's cards: the officers who start on a cell, empty slots up to the stage's limit, then the
// ambush, who come in during the battle but are picked, geared and given deputies here like the rest ("" is an empty slot).
func (g *Game) sortieSlots(o core.Observation) []string {
	ids := g.placeable(o)
	for len(ids) < min(g.S.Data.Stages[o.Stage].Max, 18) {
		ids = append(ids, "")
	}
	for _, id := range o.Deployment {
		if g.sortieReserve(o, id) {
			ids = append(ids, id)
		}
	}
	return ids
}

// sortieColumns is how many cards a row holds in avail px.
func sortieColumns(avail int) int { return max(1, avail/sortieCellW) }

// The card is sized in fixed pixels, not for the window: the officer's card, the deputy's medal that overhangs its
// bottom-right corner (sizes per platform in platform_*.go), and the margin around both.
const (
	sortiePad   = 3
	sortieOutX  = sortieMedal / 11
	sortieOutY  = sortieMedal * 9 / 56
	sortieCellW = 2*sortiePad + sortieLeadW + sortieOutX
	sortieCellH = 2*sortiePad + sortieLeadH + sortieOutY
)

// sortieCell draws the sortie slot i, an officer's card with its deputy's medal, with its corner at (x, y).
// Rule: clicking the portrait opens Page 1 (장수 관리) for that officer; clicking the top-right remove chip returns
// a non-locked officer to the waiting list; clicking the deputy medal opens Page 1 directly on the 부관 tab.
func (g *Game) sortieCell(dst *ebiten.Image, o core.Observation, ids []string, i, x, y int) {
	lead := image.Rect(x+sortiePad, y+sortiePad, x+sortiePad+sortieLeadW, y+sortiePad+sortieLeadH)
	if i >= len(ids) {
		g.sortieEmptySlot(dst, lead)
		return
	}
	id := ids[i]
	of := g.officer(o, id)
	if of == nil {
		g.sortieEmptySlot(dst, lead)
		return
	}

	var medal image.Rectangle
	var deputy *core.Character
	canDeputy := of.Deputy != "" || g.S.Engine.CanDeputize(id)
	if canDeputy {
		medal = image.Rect(lead.Max.X+sortieOutX-sortieMedal, lead.Max.Y+sortieOutY-sortieMedal, lead.Max.X+sortieOutX, lead.Max.Y+sortieOutY)
		deputy = g.officer(o, of.Deputy)
	}

	locked := g.sortieLocked(id)
	var remR image.Rectangle
	if !locked {
		remSz, outX, outY := 18, 0, 0
		if portrait {
			remSz, outX, outY = 26, 6, 4
		}
		remR = image.Rect(lead.Max.X-remSz+outX, lead.Min.Y-outY, lead.Max.X+outX, lead.Min.Y+remSz-outY)
	}

	idle := g.overlay() == "" && len(g.modals) == 0 && !touchUI
	onMedal := idle && canDeputy && hovered(medal)
	onRem := idle && !locked && hovered(remR)
	g.sortieSlot(dst, lead)
	lit := id == g.selected || idle && hovered(lead) && !onMedal && !onRem
	g.sortieLeadArt(dst, of, lead, g.sortieLight(id, lit))
	if locked {
		tags := []string{"필수"}
		if g.sortieReserve(o, id) { // an ambush is a stratagem: the player sees only that the officer comes by an event
			tags = []string{"이벤트", "출전"}
		}
		for idx, tag := range tags {
			tx, ty := float64(lead.Min.X+2), float64(lead.Max.Y-16-15*(len(tags)-1-idx))
			write(dst, tag, g.boldFace(13), tx+1, ty+1, color.Black)
			write(dst, tag, g.boldFace(13), tx, ty, gold)
		}
	}
	g.sortieLeadName(dst, lead, id, lit)
	// Keep the lead button at exact sortieLeadW × sortieLeadH (label "") so drag-scroll and card clicks work cleanly.
	g.addButton(lead, "", func() { g.openSortieManage(id, -1) })

	if !locked {
		g.sortieRemoveChip(dst, remR, onRem)
		remHit := remR
		if portrait {
			remHit = remR.Inset(-4)
		}
		g.addButton(remHit, g.name(id)+" 제외", func() { g.togglePrep(id) })
	}

	if canDeputy {
		hit := medal
		if touchUI {
			hit = hit.Inset(-4)
		}
		if deputy != nil {
			g.sortieMedalPlate(dst, medal, deputy, g.sortieLight(id+"/deputy", deputy.ID == g.selected || id == g.selected || onMedal))
			g.addButton(hit, g.name(deputy.ID), func() { g.openSortieManage(id, 2) })
		} else {
			g.sortieMedalPlate(dst, medal, nil, g.sortieLight(id+"/deputy", onMedal))
			g.addButton(hit, g.name(id)+" 부관 선택", func() { g.openSortieManage(id, 2) })
		}
	}
	switch {
	case g.overlay() == "" && len(g.equipmentAdvice(o, id)) > 0:
		recommendationRim(dst, lead)
	case id == g.selected:
		g.sortieSlotRim(dst, lead, gold)
	case deputy != nil && deputy.ID == g.selected:
		g.sortieRoundRim(dst, medal, gold)
	}
}

// sortieEmptySlot draws an unfilled sortie slot with a subtle + mark.
func (g *Game) sortieEmptySlot(dst *ebiten.Image, lead image.Rectangle) {
	g.sortieSlot(dst, lead)
	px := float32(drawPx)
	cx := (float32(lead.Min.X) + float32(lead.Dx())/2)*px + float32(drawOX)
	cy := (float32(lead.Min.Y) + float32(lead.Dy())/2)*px + float32(drawOY)
	arm := 7 * px
	vector.StrokeLine(dst, cx-arm, cy, cx+arm, cy, 2*px, goldDim, true)
	vector.StrokeLine(dst, cx, cy-arm, cx, cy+arm, 2*px, goldDim, true)
	g.addButton(lead, "", func() { g.toast("우측 대기 장수에서 출전을 누르세요", muted) })
}

// sortieRemoveChip draws a compact vector X button at the top-right corner of a removable sortie card.
func (g *Game) sortieRemoveChip(dst *ebiten.Image, r image.Rectangle, hot bool) {
	bg := uiTheme.AtkBg
	if hot {
		bg = color.NRGBA{R: min(255, bg.R+35), G: min(255, bg.G+18), B: min(255, bg.B+18), A: 255}
	}
	rect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), bg)
	strokeRect(dst, float32(r.Min.X)+.5, float32(r.Min.Y)+.5, float32(r.Dx()-1), float32(r.Dy()-1), 1, uiTheme.AtkRim)
	px := float32(drawPx)
	cx := (float32(r.Min.X) + float32(r.Dx())/2)*px + float32(drawOX)
	cy := (float32(r.Min.Y) + float32(r.Dy())/2)*px + float32(drawOY)
	arm := float32(r.Dx()) * 0.22 * px
	sw := max(float32(1.6), float32(r.Dx())*0.085) * px
	vector.StrokeLine(dst, cx-arm, cy-arm, cx+arm, cy+arm, sw, uiTheme.AtkTitle, true)
	vector.StrokeLine(dst, cx+arm, cy-arm, cx-arm, cy+arm, sw, uiTheme.AtkTitle, true)
}

// sortieLeadArt fills the card with the officer's portrait, cropped from the top to the card's shape; an officer
// without one keeps the dot sprite.
func (g *Game) sortieLeadArt(dst *ebiten.Image, of *core.Character, r image.Rectangle, brightness float64) {
	look := g.laterLook(g.S.Data.Characters[of.Def].Look)
	var src *ebiten.Image
	if !look.NoPortrait {
		src = g.assets.portrait(look.Portrait)
	}
	if src == nil {
		g.sortieLeadSprite(dst, of, r, brightness)
		return
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w*r.Dy() > h*r.Dx() {
		w = h * r.Dx() / r.Dy()
	} else {
		h = w * r.Dy() / r.Dx()
	}
	x0 := b.Min.X + (b.Dx()-w)/2
	sub := src.SubImage(image.Rect(x0, b.Min.Y, x0+w, b.Min.Y+h)).(*ebiten.Image)
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(float64(r.Dx())/float64(w), float64(r.Dy())/float64(h))
	op.GeoM.Translate(float64(r.Min.X), float64(r.Min.Y))
	shade := float32(brightness)
	op.ColorScale.Scale(shade, shade, shade, 1)
	drawScaled(dst, sub, op)
}

func (g *Game) sortieLeadSprite(dst *ebiten.Image, officer *core.Character, r image.Rectangle, brightness float64) {
	weapon := g.S.Data.Equipment[officer.Equipment["weapon"]].Type
	faction := g.S.Data.Characters[officer.Def].Look.Faction
	art := g.battleClassArt(officer.Def, officer.Class, weapon, g.mountOf(*officer), faction)
	if art == nil {
		return
	}
	const scale = 2.0
	x, y := float64(r.Min.X+r.Dx()/2), float64(r.Max.Y-15)
	frame := art.FrameIndex("idle", g.uiSeconds*1000)
	dst = clipped(dst, r)
	draw := func(src *ebiten.Image, px, py float64) {
		if src == nil {
			return
		}
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate(x-px*scale, y-py*scale)
		shade := float32(brightness)
		op.ColorScale.Scale(shade, shade, shade, 1)
		drawScaled(dst, src, op)
	}
	draw(art.Shadow("SW", "idle", frame), art.ShadowPivot[0], art.ShadowPivot[1])
	draw(art.Frame("SW", "idle", frame), art.Pivot[0], art.Pivot[1])
}

// sortieLeadName writes the officer's name at the top of the card, centred, over a shade, and the class small at
// its bottom.
func (g *Game) sortieLeadName(dst *ebiten.Image, r image.Rectangle, id string, lit bool) {
	const size = 14
	for i := range 20 {
		rect(dst, float32(r.Min.X), float32(r.Min.Y+i), float32(r.Dx()), 1, color.NRGBA{A: uint8(150 * (20 - i) / 20)})
	}
	name := ellipsis(g, g.name(id), size, r.Dx()-4)
	g.outlined(dst, name, float64(r.Min.X+r.Dx()/2)-g.width(name, size)/2, float64(r.Min.Y)+3, size)
}

// sortieMedalName writes the deputy's name inside the lower part of its medal.
func (g *Game) sortieMedalName(dst *ebiten.Image, r image.Rectangle, id string) {
	size := min(15, float64(r.Dx())/5)
	name := ellipsis(g, g.name(id), size, int(float64(r.Dx())*.8))
	g.outlined(dst, name, float64(r.Min.X+r.Dx()/2)-g.width(name, size)/2, float64(r.Max.Y)-size*1.9, size)
}

// sortieMedalPlate draws the deputy's round medal: the portrait cropped square from the top, or a + on an empty one.
func (g *Game) sortieMedalPlate(dst *ebiten.Image, r image.Rectangle, deputy *core.Character, brightness float64) {
	const k = 4
	w, h := r.Dx()*k, r.Dy()*k
	p := &g.party
	if p.deputyLayer == nil || p.deputyLayer.Bounds().Dx() != w {
		p.deputyLayer, p.deputyMask = ebiten.NewImage(w, h), ebiten.NewImage(w, h)
		var path vector.Path
		roundedPath(&path, 0, 0, float32(w), float32(h), float32(w)/2)
		vector.FillPath(p.deputyMask, &path, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScaleWhite()})
	}
	layer := p.deputyLayer
	layer.Fill(color.NRGBA{R: 31, G: 24, B: 20, A: 255})
	if deputy != nil {
		if look := g.laterLook(g.S.Data.Characters[deputy.Def].Look); !look.NoPortrait {
			if src := g.assets.portrait(look.Portrait); src != nil {
				b := src.Bounds()
				side := min(b.Dx(), b.Dy())
				x0 := b.Min.X + (b.Dx()-side)/2
				sub := src.SubImage(image.Rect(x0, b.Min.Y, x0+side, b.Min.Y+side)).(*ebiten.Image)
				op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
				op.GeoM.Scale(float64(w)/float64(side), float64(h)/float64(side))
				shade := float32(brightness)
				op.ColorScale.Scale(shade, shade, shade, 1)
				layer.DrawImage(sub, op)
			}
		}
	} else {
		c := color.NRGBA{R: 138, G: 122, B: 96, A: 255}
		m := float32(w) / 2
		vector.StrokeLine(layer, m, m-float32(w)/6, m, m+float32(w)/6, 3*k, c, true)
		vector.StrokeLine(layer, m-float32(w)/6, m, m+float32(w)/6, m, 3*k, c, true)
	}
	layer.DrawImage(p.deputyMask, &ebiten.DrawImageOptions{Blend: ebiten.BlendDestinationIn})
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(1.0/k, 1.0/k)
	op.GeoM.Translate(float64(r.Min.X), float64(r.Min.Y))
	drawScaled(dst, layer, op)
	if deputy != nil && touchUI { // the name needs the phone's medal: on the desktop it would be a few px high
		g.sortieMedalName(dst, r, deputy.ID)
	}
	g.sortieRoundRim(dst, r, cardRim)
}

// sortieSwapHit is the swap mark's touch target: touchH square on the phone, centred on the mark, else the mark with a margin.
func sortieSwapHit(swap image.Rectangle) image.Rectangle {
	if !touchUI {
		return swap.Inset(-6)
	}
	c := swap.Min.Add(swap.Size().Div(2))
	return image.Rect(c.X-touchH/2, c.Y-touchH/2, c.X+touchH/2, c.Y+touchH/2)
}

// sortieSwapMark draws the swap mark (two opposite arrows on a round chip) in r.
func (g *Game) sortieSwapMark(dst *ebiten.Image, r image.Rectangle) {
	px := float32(drawPx)
	cx := (float32(r.Min.X)+float32(r.Dx())/2)*px + float32(drawOX)
	cy := (float32(r.Min.Y)+float32(r.Dy())/2)*px + float32(drawOY)
	rad := float32(r.Dx()) / 2 * px
	vector.DrawFilledCircle(dst, cx, cy, rad, color.NRGBA{R: 58, G: 40, B: 29, A: 255}, true)
	vector.StrokeCircle(dst, cx, cy, rad, px, color.NRGBA{R: 160, G: 124, B: 60, A: 255}, true)
	half, gap, head, width := rad*.5, rad*.24, rad*.22, max(px, rad*.1)
	arrow := func(y, dir float32) {
		vector.StrokeLine(dst, cx-half, y, cx+half, y, width, gold, true)
		tip := cx + dir*half
		vector.StrokeLine(dst, tip, y, tip-dir*head, y-head, width, gold, true)
		vector.StrokeLine(dst, tip, y, tip-dir*head, y+head, width, gold, true)
	}
	arrow(cy-gap, 1)
	arrow(cy+gap, -1)
}

// sortieRoundRim outlines the deputy's round medal.
func (g *Game) sortieRoundRim(dst *ebiten.Image, r image.Rectangle, rim color.Color) {
	var path vector.Path
	px := float32(drawPx)
	roundedPath(&path, float32(r.Min.X)*px+float32(drawOX), float32(r.Min.Y)*px+float32(drawOY), float32(r.Dx())*px, float32(r.Dy())*px, float32(r.Dx())*px/2)
	var rimScale ebiten.ColorScale
	rimScale.ScaleWithColor(rim)
	vector.StrokePath(dst, &path, &vector.StrokeOptions{Width: 2 * px}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: rimScale})
}

// roundedPath adds a rectangle with rounded corners of radius rad to path.
func roundedPath(path *vector.Path, x, y, w, h, rad float32) {
	path.MoveTo(x+rad, y)
	path.LineTo(x+w-rad, y)
	path.Arc(x+w-rad, y+rad, rad, -math.Pi/2, 0, vector.Clockwise)
	path.LineTo(x+w, y+h-rad)
	path.Arc(x+w-rad, y+h-rad, rad, 0, math.Pi/2, vector.Clockwise)
	path.LineTo(x+rad, y+h)
	path.Arc(x+rad, y+h-rad, rad, math.Pi/2, math.Pi, vector.Clockwise)
	path.LineTo(x, y+rad)
	path.Arc(x+rad, y+rad, rad, math.Pi, 3*math.Pi/2, vector.Clockwise)
	path.Close()
}

func (g *Game) sortieSlot(dst *ebiten.Image, r image.Rectangle) {
	rect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), color.NRGBA{R: 31, G: 24, B: 20, A: 255})
	g.sortieSlotRim(dst, r, cardRim)
}

func (g *Game) sortieSlotRim(dst *ebiten.Image, r image.Rectangle, rim color.Color) {
	strokeRect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), 1, rim)
}

// sortieLight is how bright a card or deputy slot (key) is drawn: dim at rest, full while active.
func (g *Game) sortieLight(key string, active bool) float64 {
	if g.party.sortieBrightness == nil {
		g.party.sortieBrightness = make(map[string]sortieTransition)
	}
	transition := g.party.sortieBrightness[key]
	amount := transition.update(g.uiSeconds, active)
	g.party.sortieBrightness[key] = transition
	return 0.7 + 0.3*amount
}

func (g *Game) sortiePortrait(dst *ebiten.Image, officer *core.Character, r image.Rectangle, brightness, opacity float64) {
	look := g.laterLook(g.S.Data.Characters[officer.Def].Look)
	if look.NoPortrait {
		return
	}
	if src := g.assets.portrait(look.Portrait); src != nil {
		shade := uint8(brightness*255 + 0.5)
		tint := color.NRGBA{R: shade, G: shade, B: shade, A: uint8(opacity*255 + 0.5)}
		blit(dst, src, float64(r.Min.X), float64(r.Min.Y), float64(r.Dx()), float64(r.Dy()), tint)
	}
}

func (g *Game) sortieTable(dst *ebiten.Image, o core.Observation, ids []string, r image.Rectangle) {
	p := &g.party
	type row struct {
		c                core.Character
		s, base          core.Stats
		attrs, baseAttrs [6]int
		deputy           bool
		boss             string
	}
	rows := make([]row, 0, len(ids))
	for _, id := range ids {
		if c := g.officer(o, id); c != nil {
			s, a, _ := g.S.Engine.DeputyStats(id, c.Deputy)
			base, baseAttrs := s, a
			if c.Deputy != "" {
				base, baseAttrs, _ = g.S.Engine.DeputyStats(id, "")
			}
			boss := g.servedBy(o, id)
			rows = append(rows, row{*c, s, base, a, baseAttrs, boss != "", boss})
		}
	}
	num := func(key, label string, f func(*row) int) column[row] {
		return column[row]{key: key, label: label, get: func(r *row) (string, float64) { v := f(r); return fmt.Sprint(v), float64(v) }}
	}
	deputyNum := func(key, label string, f, base func(*row) int) column[row] {
		col := num(key, label, f)
		col.show = func(r *row, fg color.Color, _ float64) (string, color.Color) {
			value := f(r)
			if delta := value - base(r); delta != 0 {
				return fmt.Sprintf("%d (%+d)", value, delta), gold
			}
			return fmt.Sprint(value), fg
		}
		return col
	}
	statCol := func(key, label string, get func(core.Stats) int) column[row] {
		return deputyNum(key, label, func(r *row) int { return get(r.s) }, func(r *row) int { return get(r.base) })
	}
	cols := []column[row]{{key: "name", label: "장수", w: 95, text: true, left: true, get: func(r *row) (string, float64) { return g.name(r.c.ID), 0 }, after: func(dst *ebiten.Image, r *row, cell image.Rectangle) {
		if g.overlay() == "" && len(g.equipmentAdvice(o, r.c.ID)) > 0 {
			rim := cell.Inset(4)
			rim.Min.X -= 3
			rim.Max.X = min(rim.Max.X, rim.Min.X+int(g.width(g.name(r.c.ID), 13))+12)
			recommendationRim(dst, rim)
		}
	}}}
	switch p.sortieView {
	case 0:
		state := column[row]{key: "state", label: "상태", w: 80, text: true, get: func(r *row) (string, float64) {
			if g.sortieReserve(o, r.c.ID) {
				return "이벤트 출전", 0
			}
			if r.deputy {
				return "부관", 0
			}
			if g.sortieLocked(r.c.ID) {
				return "필수", 0
			}
			if slices.Contains(o.Deployment, r.c.ID) {
				return "출전", 0
			}
			return "대기", 0
		}}
		state.show = func(r *row, fg color.Color, _ float64) (string, color.Color) {
			label, _ := state.get(r)
			if label == "부관" {
				fg = color.White
			}
			return label, fg
		}
		state.bold = func(r *row) bool {
			label, _ := state.get(r)
			return label == "부관" || label == "필수"
		}
		cols = append(cols, state, column[row]{key: "class", label: "병종", text: true, get: func(r *row) (string, float64) { return g.className(r.c.Class), 0 }}, num("level", "Lv", func(r *row) int { return r.c.Level }), statCol("hp", "병력", statRows[0].get), statCol("mp", "병법치", statRows[1].get), num("points", "특성치", func(r *row) int { return r.c.Points }))
	case 1:
		for _, v := range statRows[2:] {
			v := v
			cols = append(cols, statCol(v.name, v.name, v.get))
		}
	case 2:
		for i, n := range attrNames {
			i := i
			cols = append(cols, deputyNum(n, n, func(r *row) int { return r.attrs[i] }, func(r *row) int { return r.baseAttrs[i] }))
		}
	case 3:
		for _, slot := range equipSlots {
			slot := slot
			cols = append(cols, column[row]{key: slot, label: slotNames[slot], text: true, get: func(r *row) (string, float64) {
				if id := r.c.Equipment[slot]; id != "" {
					return g.itemName(id), 0
				}
				return "—", 0
			}})
		}
	}
	tableRect := r
	drawTable(g, dst, &p.officerList, table[row]{cols: cols, rowH: touchH, headH: 32, size: 13, center: true, pair: func(r *row) (string, string) { return r.c.ID, r.boss }, dim: func(r *row) bool { return r.deputy }, selected: func(r *row) bool { return r.c.ID == g.selected }, back: func(dst *ebiten.Image, r *row, rr image.Rectangle) {
		if slices.Contains(o.Deployment, r.c.ID) || g.sortieReserve(o, r.c.ID) {
			rect(dst, float32(rr.Min.X+1), float32(rr.Min.Y+1), float32(rr.Dx()-3), float32(rr.Dy()-2), color.NRGBA{R: 78, G: 144, B: 98, A: 46})
		}
	}, pick: func(r *row) { g.selected = r.c.ID; p.trait = ""; p.tip = "" }}, rows, tableRect)
}

// sortieWaitPanel draws the right pane of Page 0 (B안): non-deployed officers (waiting first, then deputies dimmed)
// with one-click 출전 and 상세 buttons plus compact 기본/전투/열전 stat views.
func (g *Game) sortieWaitPanel(dst *ebiten.Image, o core.Observation, r image.Rectangle) {
	p := &g.party
	var waiting, deputies []core.Character
	for _, id := range g.sortieCards(o) {
		if slices.Contains(o.Deployment, id) || g.sortieReserve(o, id) {
			continue
		}
		of := g.officer(o, id)
		if of == nil {
			continue
		}
		if g.servedBy(o, id) != "" {
			deputies = append(deputies, *of)
		} else {
			waiting = append(waiting, *of)
		}
	}
	list := append(waiting, deputies...)

	title := fmt.Sprintf("대기 장수 (%d명)", len(waiting))
	g.label(dst, title, float64(r.Min.X+4), float64(r.Min.Y+6), 15, gold)

	views := []string{"기본", "전투", "열전"}
	p.sortieView = min(max(p.sortieView, 0), len(views)-1)
	vw, vh, vgap, listTop, rowH, btnH := 46, 26, 4, 34, 52, 34
	if sheetNarrow(r.Dx()) {
		vw, vh, listTop, rowH, btnH = 54, 38, 46, 60, 42
	}
	vx := r.Max.X - len(views)*vw - (len(views)-1)*vgap
	for i, lbl := range views {
		idx := i
		vr := image.Rect(vx+i*(vw+vgap), r.Min.Y+2, vx+i*(vw+vgap)+vw, r.Min.Y+2+vh)
		g.mBtn(dst, vr, lbl, p.sortieView == idx, func() { p.sortieView = idx })
	}

	area := image.Rect(r.Min.X, r.Min.Y+listTop, r.Max.X, r.Max.Y)
	if len(list) == 0 {
		g.label(dst, "대기 중인 장수가 없습니다.", float64(area.Min.X+12), float64(area.Min.Y+18), 14, muted)
		g.label(dst, "좌측 출전 카드를 눌러 장비를 정비하세요.", float64(area.Min.X+12), float64(area.Min.Y+42), 12, muted)
		return
	}

	g.listRows(dst, &p.sortieWaitList, area, len(list), rowH, func(i int, rr image.Rectangle) {
		c := list[i]
		lead := g.servedBy(o, c.ID)
		isDep := lead != ""
		picked := c.ID == g.selected
		bg := uiTheme.CardBg
		if picked {
			bg = uiTheme.SelBg
		}
		inner := image.Rect(rr.Min.X+1, rr.Min.Y+2, rr.Max.X-2, rr.Max.Y-2)
		rect(dst, float32(inner.Min.X), float32(inner.Min.Y), float32(inner.Dx()), float32(inner.Dy()), bg)
		rim := uiTheme.WellRim
		if picked {
			rim = gold
		}
		strokeRect(dst, float32(inner.Min.X)+.5, float32(inner.Min.Y)+.5, float32(inner.Dx()-1), float32(inner.Dy()-1), 1, rim)

		// Left one-click 출전 (or 부관) wood-textured role button
		actR := image.Rect(inner.Min.X+6, inner.Min.Y+(inner.Dy()-btnH)/2, inner.Min.X+60, inner.Min.Y+(inner.Dy()+btnH)/2)
		if isDep {
			g.roleBtn(dst, actR, "부관", g.name(c.ID)+" 부관", "gold", func() { g.togglePrep(c.ID) })
		} else {
			g.roleBtn(dst, actR, "출전", g.name(c.ID)+" 출전", "item", func() { g.togglePrep(c.ID) })
		}

		// Right 상세 button -> slides left into Page 1 (장수 관리)
		detR := image.Rect(inner.Max.X-58, inner.Min.Y+(inner.Dy()-btnH)/2, inner.Max.X-6, inner.Min.Y+(inner.Dy()+btnH)/2)
		g.mBtn(dst, detR, "상세", false, func() { g.openSortieManage(c.ID, -1) })

		// Middle: name + class/Lv + stats
		midX := float64(actR.Max.X + 8)
		midW := detR.Min.X - actR.Max.X - 14
		nameC := ink
		if isDep {
			nameC = dimInk
		}
		nm := ellipsis(g, g.name(c.ID), 14, max(40, midW/2))
		g.label(dst, nm, midX, float64(inner.Min.Y+5), 14, nameC)
		clsTxt := fmt.Sprintf("%s Lv.%d", g.className(c.Class), c.Level)
		if isDep {
			clsTxt = g.name(lead) + " 부관"
		}
		clsX := midX + g.width(nm, 14) + 6
		if rem := midW - int(g.width(nm, 14)) - 6; rem > 24 {
			g.label(dst, ellipsis(g, clsTxt, 11, rem), clsX, float64(inner.Min.Y+8), 11, muted)
		}
		if g.overlay() == "" && !isDep && len(g.equipmentAdvice(o, c.ID)) > 0 {
			recommendationRim(dst, image.Rect(int(midX)-3, inner.Min.Y+4, int(midX+g.width(nm, 14))+4, inner.Min.Y+24))
		}

		st, at, _ := g.S.Engine.DeputyStats(c.ID, c.Deputy)
		var statLine string
		switch p.sortieView {
		case 0:
			statLine = fmt.Sprintf("병력 %d · 병법 %d · 특성치 %d", st.MaxHP, st.MaxMP, c.Points)
		case 1:
			statLine = fmt.Sprintf("공 %d · 방 %d · 정 %d · 순 %d · 사 %d · 회 %d", st.Attack, st.Defense, st.Mind, st.Agility, st.Morale, st.Recovery)
		default:
			statLine = fmt.Sprintf("통 %d · 무 %d · 지 %d · 민 %d · 운 %d · 매 %d", at[0], at[1], at[2], at[3], at[4], at[5])
		}
		statC := muted
		if !isDep && g.hasAffordable(c) && p.sortieView == 0 {
			statC = good
		}
		g.label(dst, ellipsis(g, statLine, 11, max(40, midW)), midX, float64(inner.Min.Y+27), 11, statC)
	}, nil)
}

// sortieOrderedRoster orders all living officers for Page 1's left roster: deployed officers (with deputies paired
// right beneath their leader via pairRoster) followed by waiting officers.
func (g *Game) sortieOrderedRoster(o core.Observation) []core.Character {
	var dep, wait []core.Character
	for _, c := range pairRoster(g.roster(o)) {
		if slices.Contains(o.Deployment, c.ID) || g.sortieReserve(o, c.ID) || g.servedBy(o, c.ID) != "" {
			dep = append(dep, c)
		} else {
			wait = append(wait, c)
		}
	}
	return append(dep, wait...)
}

// sortieManageRoster draws the full paired roster on the left of Page 1 (장수 관리) so the player can step
// through every officer continuously without closing the management view.
func (g *Game) sortieManageRoster(dst *ebiten.Image, o core.Observation, r image.Rectangle) {
	p := &g.party
	roster := g.sortieOrderedRoster(o)
	g.label(dst, fmt.Sprintf("아군 장수 (%d명)", len(roster)), float64(r.Min.X+4), float64(r.Min.Y+6), 14, gold)
	area := image.Rect(r.Min.X, r.Min.Y+32, r.Max.X, r.Max.Y)
	const rowH = 48
	g.listRows(dst, &p.sortieManageList, area, len(roster), rowH, func(i int, rr image.Rectangle) {
		c := roster[i]
		lead := g.servedBy(o, c.ID)
		isDep := lead != ""
		picked := c.ID == g.selected
		inner := image.Rect(rr.Min.X+1, rr.Min.Y+2, rr.Max.X-2, rr.Max.Y-2)
		if isDep {
			inner.Min.X += 12
		}
		bg := uiTheme.CardBg
		if picked {
			bg = uiTheme.SelBg
		}
		rect(dst, float32(inner.Min.X), float32(inner.Min.Y), float32(inner.Dx()), float32(inner.Dy()), bg)
		rim := uiTheme.WellRim
		if picked {
			rim = gold
		}
		strokeRect(dst, float32(inner.Min.X)+.5, float32(inner.Min.Y)+.5, float32(inner.Dx()-1), float32(inner.Dy()-1), 1, rim)

		// Status badge on the right
		badge, bfg, bbg, brim := "대기", faintInk, uiTheme.WellBg, uiTheme.WellRim
		switch {
		case isDep:
			badge, bfg, bbg, brim = "부관", depInk, pillDep, depRim
		case g.sortieReserve(o, c.ID):
			badge, bfg, bbg, brim = "이벤트", gold, pillOut, gold
		case g.sortieLocked(c.ID):
			badge, bfg, bbg, brim = "필수", gold, pillOut, gold
		case slices.Contains(o.Deployment, c.ID):
			badge, bfg, bbg, brim = "출전", gold, pillOut, goldDim
		}
		const bw, bh = 44, 22
		br := image.Rect(inner.Max.X-bw-6, inner.Min.Y+(inner.Dy()-bh)/2, inner.Max.X-6, inner.Min.Y+(inner.Dy()+bh)/2)
		rect(dst, float32(br.Min.X), float32(br.Min.Y), float32(br.Dx()), float32(br.Dy()), bbg)
		strokeRect(dst, float32(br.Min.X)+.5, float32(br.Min.Y)+.5, float32(br.Dx()-1), float32(br.Dy()-1), 1, brim)
		g.label(dst, badge, float64(br.Min.X+br.Dx()/2)-g.width(badge, 11)/2, float64(br.Min.Y+4), 11, bfg)

		textW := br.Min.X - inner.Min.X - 12
		nameC := ink
		if isDep {
			nameC = dimInk
		}
		nm := ellipsis(g, g.name(c.ID), 14, max(36, textW))
		g.label(dst, nm, float64(inner.Min.X+8), float64(inner.Min.Y+4), 14, nameC)
		if g.overlay() == "" && !isDep && len(g.equipmentAdvice(o, c.ID)) > 0 {
			recommendationRim(dst, image.Rect(inner.Min.X+5, inner.Min.Y+3, inner.Min.X+11+int(g.width(nm, 14)), inner.Min.Y+23))
		}
		sub := fmt.Sprintf("%s Lv.%d", g.className(c.Class), c.Level)
		subC := muted
		if g.hasAffordable(c) {
			subC = good
		}
		g.label(dst, ellipsis(g, sub, 11, max(36, textW)), float64(inner.Min.X+8), float64(inner.Min.Y+25), 11, subC)
	}, func(i int) {
		g.selected, p.trait, p.tip = roster[i].ID, "", ""
	})
}

// sortieManageStrip draws the paired horizontal drag-scroll officer strip for narrow portrait screens on Page 1.
func (g *Game) sortieManageStrip(dst *ebiten.Image, o core.Observation, roster []core.Character, r image.Rectangle) {
	g.drawPortraitOfficerStrip(dst, o, roster, r, &g.party.sortieStrip, g.overlay() == "",
		func(id string) { g.selected, g.party.trait, g.party.tip = id, "", "" },
		func(_, depID string) { g.selected, g.party.trait, g.party.tip = depID, "", "" },
	)
}

// sortieManageDetail draws the right detail pane of Page 1 (장수 관리): officer header + quick deploy toggle +
// 4 tabs (장비 / 특성 / 부관 / 열전) reusing the existing officer management renderers.
func (g *Game) sortieManageDetail(dst *ebiten.Image, o core.Observation, of *core.Character, r image.Rectangle) []action {
	p := &g.party
	lead := g.servedBy(o, of.ID)
	nameInk := gold
	if lead != "" {
		nameInk = dimInk
	}
	nm := g.name(of.ID)
	p.sortieManageTab = min(max(p.sortieManageTab, 0), len(sortieManageTabs)-1)
	var body image.Rectangle
	if sheetNarrow(r.Dx()) {
		g.label(dst, nm, float64(r.Min.X+4), float64(r.Min.Y+8), 18, nameInk)
		cls := fmt.Sprintf("%s · Lv.%d", g.className(of.Class), of.Level)
		g.label(dst, cls, float64(r.Min.X+4)+g.width(nm, 18)+10, float64(r.Min.Y+12), 13, muted)
		if !g.sortieLocked(of.ID) && lead == "" {
			const bw, bh = 76, 40
			br := image.Rect(r.Max.X-bw, r.Min.Y, r.Max.X, r.Min.Y+bh)
			if slices.Contains(o.Deployment, of.ID) {
				g.roleBtn(dst, br, "제외", "제외", "atk", func() { g.togglePrep(of.ID) })
			} else {
				g.roleBtn(dst, br, "출전", "출전", "item", func() { g.togglePrep(of.ID) })
			}
		}
		tabY := r.Min.Y + 46
		tw := (r.Dx() - (len(sortieManageTabs)-1)*6) / len(sortieManageTabs)
		for i, tname := range sortieManageTabs {
			idx := i
			tr := image.Rect(r.Min.X+i*(tw+6), tabY, r.Min.X+i*(tw+6)+tw, tabY+touchH)
			g.mBtn(dst, tr, tname, p.sortieManageTab == idx, func() {
				p.sortieManageTab = idx
				p.tip = ""
			})
			if p.sortieManageTab == idx {
				rect(dst, float32(tr.Min.X+4), float32(tr.Max.Y-4), float32(tr.Dx()-8), 3, gold)
			} else if g.overlay() == "" && i == 0 && lead == "" && len(g.equipmentAdvice(o, of.ID)) > 0 {
				rect(dst, float32(tr.Max.X-13), float32(tr.Min.Y+7), 7, 7, gold)
			}
		}
		rect(dst, float32(r.Min.X), float32(tabY+touchH+6), float32(r.Dx()), 1, goldDim)
		body = image.Rect(r.Min.X, tabY+touchH+12, r.Max.X, r.Max.Y)
	} else {
		g.label(dst, nm, float64(r.Min.X+4), float64(r.Min.Y+10), 17, nameInk)
		tx := r.Min.X + int(g.width(nm, 17)) + 18
		g.tabRow(dst, tx, r.Min.Y, sortieManageTabs, p.sortieManageTab, func(i int) {
			p.sortieManageTab = i
			p.tip = ""
		})
		if g.overlay() == "" && p.sortieManageTab != 0 && lead == "" && len(g.equipmentAdvice(o, of.ID)) > 0 {
			recommendationRim(dst, g.tabRect(tx, r.Min.Y, sortieManageTabs, 0).Inset(4))
		}
		// Quick deploy toggle on the top right for non-locked, non-deputy officers.
		if !g.sortieLocked(of.ID) && lead == "" {
			const bw, bh = 68, 32
			br := image.Rect(r.Max.X-bw, r.Min.Y+6, r.Max.X, r.Min.Y+6+bh)
			if slices.Contains(o.Deployment, of.ID) {
				g.roleBtn(dst, br, "제외", "제외", "atk", func() { g.togglePrep(of.ID) })
			} else {
				g.roleBtn(dst, br, "출전", "출전", "item", func() { g.togglePrep(of.ID) })
			}
		}
		rect(dst, float32(r.Min.X), float32(r.Min.Y+48), float32(r.Dx()), 1, goldDim)
		body = image.Rect(r.Min.X, r.Min.Y+56, r.Max.X, r.Max.Y)
	}
	var acts []action
	switch p.sortieManageTab {
	case 0: // 장비
		p.sortieTab = 2
		if lead != "" {
			g.label(dst, "부관은 장비를 장착할 수 없습니다. "+g.name(lead)+"의 부관을 그만두면 장비를 들 수 있습니다.", float64(body.Min.X), float64(body.Min.Y+16), 14, muted)
		} else {
			g.officerEquipment(dst, of, body)
		}
	case 1: // 특성
		p.sortieTab = 1
		acts = g.officerTraits(dst, of, body)
	case 2: // 부관
		p.sortieTab = 3
		acts = g.officerDeputy(dst, o, of, body)
	case 3: // 열전
		p.sortieTab = 0
		g.officerBio(dst, o, of, body)
	}
	return acts
}
