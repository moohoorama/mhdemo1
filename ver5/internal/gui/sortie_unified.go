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

// sortieWaitingLeads returns living non-deployed officers who are not serving as another officer's deputy.
func (g *Game) sortieWaitingLeads(o core.Observation) []string {
	var out []string
	for _, id := range g.sortieCards(o) {
		if slices.Contains(o.Deployment, id) || g.sortieReserve(o, id) {
			continue
		}
		if g.servedBy(o, id) != "" {
			continue
		}
		out = append(out, id)
	}
	return out
}

// sortieGrid draws the top deployed portrait(+deputy) card grid in Page 0 (출전 편성).
func (g *Game) sortieGrid(dst *ebiten.Image, o core.Observation, r image.Rectangle) {
	g.label(dst, "출전 부대", float64(r.Min.X+4), float64(r.Min.Y+6), 15, gold)
	g.label(dst, "얼굴 클릭으로 대기 이동", float64(r.Min.X+82), float64(r.Min.Y+10), 11, muted)
	if slot := g.campaignSlot(); slot != nil {
		g.cornerButton(dst, image.Rect(r.Max.X-90, r.Min.Y, r.Max.X-2, r.Min.Y+30), slot)
	}
	if slot := g.campaignPolicySlot(); slot != nil {
		g.cornerButton(dst, image.Rect(r.Max.X-184, r.Min.Y, r.Max.X-94, r.Min.Y+30), slot)
	}
	ids := g.sortieSlots(o)
	top := r.Min.Y + 32
	slots := len(ids)
	area := image.Rect(r.Min.X, top, r.Max.X, r.Max.Y)
	avail := area.Dx() - tableBarW - 4
	cols := sortieColumns(avail)
	cw := max(1, avail/cols)
	g.listRows(dst, &g.party.sortieSlots, area, (slots+cols-1)/cols, sortieCellH, func(row int, rr image.Rectangle) {
		for col := range cols {
			if i := row*cols + col; i < slots {
				g.sortieCell(dst, o, ids, i, rr.Min.X+col*cw+(cw-sortieCellW)/2, rr.Min.Y, false)
			}
		}
	}, nil)
}

// sortieWaitGrid draws the bottom waiting portrait(+deputy) card grid in Page 0 (출전 편성).
func (g *Game) sortieWaitGrid(dst *ebiten.Image, o core.Observation, r image.Rectangle) {
	waitIDs := g.sortieWaitingLeads(o)
	g.label(dst, fmt.Sprintf("대기 장수 (%d명)", len(waitIDs)), float64(r.Min.X+4), float64(r.Min.Y+6), 15, gold)
	g.label(dst, "얼굴 클릭으로 출전", float64(r.Min.X+124), float64(r.Min.Y+10), 11, muted)
	top := r.Min.Y + 32
	area := image.Rect(r.Min.X, top, r.Max.X, r.Max.Y)
	avail := area.Dx() - tableBarW - 4
	cols := sortieColumns(avail)
	cw := max(1, avail/cols)
	// Keep at least one row of empty slot squares (and trailing row squares) so empty waiting boxes never vanish when deploying.
	slotCount := max(cols, ((len(waitIDs)+cols-1)/cols)*cols)
	if len(waitIDs) > 0 && len(waitIDs)%cols == 0 {
		slotCount = len(waitIDs)
	}
	g.listRows(dst, &g.party.sortieWaitList, area, (slotCount+cols-1)/cols, sortieCellH, func(row int, rr image.Rectangle) {
		for col := range cols {
			if i := row*cols + col; i < slotCount {
				g.sortieCell(dst, o, waitIDs, i, rr.Min.X+col*cw+(cw-sortieCellW)/2, rr.Min.Y, true)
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

// sortieCardDrawPos computes the animated (dx, dy) visual position for officer id, combining snappy
// sin(0..90°) ease-out travel (fast launch, delicate settle) with denial shake when locked/full.
func (g *Game) sortieCardDrawPos(id string, targetX, targetY int) (int, int) {
	if g.party.sortieMotion == nil {
		g.party.sortieMotion = make(map[string]sortieCardMotion)
	}
	m := g.party.sortieMotion[id]
	tx, ty := float64(targetX), float64(targetY)
	cx, cy := tx, ty
	if m.hasCur && m.at > 0 {
		if dt := g.uiSeconds - m.at; dt >= 0 && dt < sortieJumpDur {
			s := math.Sin((dt / sortieJumpDur) * math.Pi / 2)
			e := 1 - (1-s)*(1-s)
			cx = m.fromX + (tx-m.fromX)*e
			cy = m.fromY + (ty-m.fromY)*e
		}
	}
	m.curX, m.curY, m.hasCur = cx, cy, true
	g.party.sortieMotion[id] = m

	shakeX := 0.0
	if m.shakeAt > 0 {
		if dt := g.uiSeconds - m.shakeAt; dt >= 0 && dt < sortieShakeDur {
			decay := 1 - dt/sortieShakeDur
			shakeX = math.Sin(dt*42) * 5.0 * decay
		}
	}
	return int(math.Round(cx + shakeX)), int(math.Round(cy))
}

// sortieCell draws a portrait+deputy card with its slot corner at (x, y).
// Clicking anywhere on the card (lead portrait or deputy medal) toggles deploy <-> wait;
// locked/event officers or full deployments play the refusal sound (ui-denied) and shake.
func (g *Game) sortieCell(dst *ebiten.Image, o core.Observation, ids []string, i, x, y int, waiting bool) {
	leadHit := image.Rect(x+sortiePad, y+sortiePad, x+sortiePad+sortieLeadW, y+sortiePad+sortieLeadH)
	if i >= len(ids) {
		if waiting {
			g.sortieWaitEmptySlot(dst, leadHit)
		} else {
			g.sortieEmptySlot(dst, leadHit)
		}
		return
	}
	id := ids[i]
	of := g.officer(o, id)
	if of == nil {
		if waiting {
			g.sortieWaitEmptySlot(dst, leadHit)
		} else {
			g.sortieEmptySlot(dst, leadHit)
		}
		return
	}

	dx, dy := g.sortieCardDrawPos(id, x+sortiePad, y+sortiePad)
	if dx != x+sortiePad || dy != y+sortiePad {
		if waiting {
			g.sortieWaitEmptySlot(dst, leadHit)
		} else {
			g.sortieEmptySlotAlpha(dst, leadHit, 1)
		}
	}
	lead := image.Rect(dx, dy, dx+sortieLeadW, dy+sortieLeadH)

	var medal image.Rectangle
	var deputy *core.Character
	canDeputy := of.Deputy != "" || g.S.Engine.CanDeputize(id)
	if canDeputy {
		medal = image.Rect(lead.Max.X+sortieOutX-sortieMedal, lead.Max.Y+sortieOutY-sortieMedal, lead.Max.X+sortieOutX, lead.Max.Y+sortieOutY)
		deputy = g.officer(o, of.Deputy)
	}

	locked := g.sortieLocked(id)
	idle := g.overlay() == "" && len(g.modals) == 0 && !touchUI
	onCard := idle && (hovered(lead) || (canDeputy && hovered(medal)))
	g.sortieSlot(dst, lead)
	lit := id == g.selected || onCard
	bright := g.sortieLight(id, lit)
	if waiting {
		bright = 0.58 + 0.37*(bright-0.7)/0.3
	}
	g.sortieLeadArt(dst, of, lead, bright)
	if locked && !waiting {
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
	g.sortieLeadName(dst, lead, id, lit, 1)
	// Keep the lead button at exact sortieLeadW x sortieLeadH (label "") so drag-scroll and card clicks work cleanly.
	g.addButton(leadHit, "", func() { g.togglePrep(id) })

	if canDeputy {
		depBright := g.sortieLight(id+"/deputy", (deputy != nil && deputy.ID == g.selected) || id == g.selected || onCard)
		if waiting {
			depBright *= 0.85
		}
		g.sortieMedalPlate(dst, medal, deputy, depBright)
		// Clicking the overhanging deputy medal also toggles the unit (deploy <-> wait).
		g.addButton(medal, "", func() { g.togglePrep(id) })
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
	g.sortieEmptySlotAlpha(dst, lead, 1)
	g.addButton(lead, "", func() { g.toast("아래 대기 장수의 얼굴을 눌러 출전시키세요", muted) })
}

// sortieWaitEmptySlot draws an unfilled waiting slot square so empty waiting cells remain visible.
func (g *Game) sortieWaitEmptySlot(dst *ebiten.Image, lead image.Rectangle) {
	rect(dst, float32(lead.Min.X), float32(lead.Min.Y), float32(lead.Dx()), float32(lead.Dy()), color.NRGBA{R: 24, G: 19, B: 16, A: 210})
	strokeRect(dst, float32(lead.Min.X), float32(lead.Min.Y), float32(lead.Dx()), float32(lead.Dy()), 1, scaleAlpha(cardRim, 0.7))
}

func (g *Game) sortieEmptySlotAlpha(dst *ebiten.Image, lead image.Rectangle, alpha float64) {
	if alpha <= 0.01 {
		return
	}
	rect(dst, float32(lead.Min.X), float32(lead.Min.Y), float32(lead.Dx()), float32(lead.Dy()), scaleAlpha(color.NRGBA{R: 31, G: 24, B: 20, A: 255}, alpha))
	strokeRect(dst, float32(lead.Min.X), float32(lead.Min.Y), float32(lead.Dx()), float32(lead.Dy()), 1, scaleAlpha(cardRim, alpha))
	px := float32(drawPx)
	cx := (float32(lead.Min.X) + float32(lead.Dx())/2)*px + float32(drawOX)
	cy := (float32(lead.Min.Y) + float32(lead.Dy())/2)*px + float32(drawOY)
	arm := 7 * px
	c := scaleAlpha(goldDim, alpha)
	vector.StrokeLine(dst, cx-arm, cy, cx+arm, cy, 2*px, c, true)
	vector.StrokeLine(dst, cx, cy-arm, cx, cy+arm, 2*px, c, true)
}

// sortieLeadArt fills the card with the officer's portrait, cropped from the top to the card's shape; an officer
// without one keeps the dot sprite.
func (g *Game) sortieLeadArt(dst *ebiten.Image, of *core.Character, r image.Rectangle, brightness float64) {
	if r.Dx() <= 0 || r.Dy() <= 0 {
		return
	}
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
	scale := max(1.0, min(2.0, float64(r.Dy())/42.0))
	x, y := float64(r.Min.X+r.Dx()/2), float64(r.Max.Y)-15*scale/2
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

// drawMorphPortrait draws an officer's portrait clipped to a rounded rectangle of arbitrary corner radius rad
// (so deputies smoothly morph between circular medal rad=w/2 and rectangular thumbnail rad=3).
func (g *Game) drawMorphPortrait(dst *ebiten.Image, of *core.Character, r image.Rectangle, rad, brightness float64, rim color.Color) {
	if r.Dx() <= 2 || r.Dy() <= 2 {
		return
	}
	if rad <= 3.5 {
		g.sortieSlot(dst, r)
		g.sortieLeadArt(dst, of, r, brightness)
		g.sortieSlotRim(dst, r, rim)
		return
	}
	const k = 2
	w, h := r.Dx()*k, r.Dy()*k
	p := &g.party
	if p.morphLayer == nil || p.morphLayer.Bounds().Dx() < w || p.morphLayer.Bounds().Dy() < h {
		mw := max(w, 256)
		mh := max(h, 256)
		if p.morphLayer != nil {
			p.morphLayer.Deallocate()
			p.morphMask.Deallocate()
		}
		p.morphLayer = ebiten.NewImage(mw, mh)
		p.morphMask = ebiten.NewImage(mw, mh)
	}
	layer := p.morphLayer.SubImage(image.Rect(0, 0, w, h)).(*ebiten.Image)
	mask := p.morphMask.SubImage(image.Rect(0, 0, w, h)).(*ebiten.Image)
	layer.Fill(color.NRGBA{R: 31, G: 24, B: 20, A: 255})
	mask.Clear()

	var path vector.Path
	rrad := float32(min(rad, min(float64(r.Dx()), float64(r.Dy()))/2)) * k
	roundedPath(&path, 0, 0, float32(w), float32(h), rrad)
	vector.FillPath(mask, &path, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScaleWhite()})

	if look := g.laterLook(g.S.Data.Characters[of.Def].Look); !look.NoPortrait {
		if src := g.assets.portrait(look.Portrait); src != nil {
			b := src.Bounds()
			sw, sh := b.Dx(), b.Dy()
			if sw*h > sh*w {
				sw = sh * w / h
			} else {
				sh = sw * h / w
			}
			x0 := b.Min.X + (b.Dx()-sw)/2
			sub := src.SubImage(image.Rect(x0, b.Min.Y, x0+sw, b.Min.Y+sh)).(*ebiten.Image)
			op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
			op.GeoM.Scale(float64(w)/float64(sw), float64(h)/float64(sh))
			shade := float32(brightness)
			op.ColorScale.Scale(shade, shade, shade, 1)
			layer.DrawImage(sub, op)
		}
	}
	layer.DrawImage(mask, &ebiten.DrawImageOptions{Blend: ebiten.BlendDestinationIn})
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(1.0/k, 1.0/k)
	op.GeoM.Translate(float64(r.Min.X), float64(r.Min.Y))
	drawScaled(dst, layer, op)

	var rimPath vector.Path
	px := float32(drawPx)
	clampedRad := float32(min(rad, min(float64(r.Dx()), float64(r.Dy()))/2))
	roundedPath(&rimPath, float32(r.Min.X)*px+float32(drawOX), float32(r.Min.Y)*px+float32(drawOY), float32(r.Dx())*px, float32(r.Dy())*px, clampedRad*px)
	var rimScale ebiten.ColorScale
	rimScale.ScaleWithColor(rim)
	vector.StrokePath(dst, &rimPath, &vector.StrokeOptions{Width: 1.5 * px}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: rimScale})
}

// sortieLeadName writes the officer's name at the top of the card, centred, over a shade.
func (g *Game) sortieLeadName(dst *ebiten.Image, r image.Rectangle, id string, lit bool, alpha float64) {
	if alpha <= 0.01 {
		return
	}
	const size = 14
	for i := range 20 {
		a := uint8(math.Round(float64(150*(20-i)/20) * alpha))
		rect(dst, float32(r.Min.X), float32(r.Min.Y+i), float32(r.Dx()), 1, color.NRGBA{A: a})
	}
	name := ellipsis(g, g.name(id), size, r.Dx()-4)
	tx := float64(r.Min.X+r.Dx()/2) - g.width(name, size)/2
	ty := float64(r.Min.Y) + 3
	if alpha >= 0.99 {
		g.outlined(dst, name, tx, ty, size)
		return
	}
	g.label(dst, name, tx+1, ty+1, size, scaleAlpha(color.Black, alpha))
	g.label(dst, name, tx, ty, size, scaleAlpha(color.White, alpha))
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

// sortieOrderedRoster orders all living officers in exact visual correspondence with the Page 0 grids:
// deployed officers (in sortieSlots order, each immediately followed by their deputy) then waiting officers
// (in sortieWaitingLeads order, each immediately followed by their deputy). Matching grid order prevents
// portraits from crossing over each other during the morph.
func (g *Game) sortieOrderedRoster(o core.Observation) []core.Character {
	seen := make(map[string]bool)
	var out []core.Character
	appendLead := func(id string) {
		if id == "" || seen[id] {
			return
		}
		of := g.officer(o, id)
		if of == nil {
			return
		}
		seen[id] = true
		out = append(out, *of)
		if of.Deputy != "" && !seen[of.Deputy] {
			if dep := g.officer(o, of.Deputy); dep != nil {
				seen[dep.ID] = true
				out = append(out, *dep)
			}
		}
	}
	for _, id := range g.sortieSlots(o) {
		appendLead(id)
	}
	for _, id := range g.sortieWaitingLeads(o) {
		appendLead(id)
	}
	// Safety net: append any remaining living officer not covered above.
	for _, c := range pairRoster(g.roster(o)) {
		if !seen[c.ID] {
			seen[c.ID] = true
			out = append(out, c)
		}
	}
	return out
}

const (
	sortieManageRowH       = 48
	sortieManageThumbW     = 32
	sortieManageThumbH     = 38
	sortieManageDepThumbW  = 28
	sortieManageDepThumbH  = 34
	sortieManageDepIndent  = 14
)

// sortieManageThumbRect returns the portrait thumbnail rectangle inside a landscape manage row.
func sortieManageThumbRect(inner image.Rectangle, isDep bool) image.Rectangle {
	tw, th := sortieManageThumbW, sortieManageThumbH
	if isDep {
		tw, th = sortieManageDepThumbW, sortieManageDepThumbH
	}
	tx := inner.Min.X + 4
	ty := inner.Min.Y + (inner.Dy()-th)/2
	return image.Rect(tx, ty, tx+tw, ty+th)
}

// drawSortieManageRow renders one landscape roster row: background, optional portrait thumbnail, and
// right-side name/class/Lv/status badge tinted by textAlpha (0..1 for fade-in after portrait morph).
func (g *Game) drawSortieManageRow(dst *ebiten.Image, o core.Observation, c core.Character, rr image.Rectangle, textAlpha float64, showThumb bool) {
	lead := g.servedBy(o, c.ID)
	isDep := lead != ""
	picked := c.ID == g.selected
	inner := image.Rect(rr.Min.X+1, rr.Min.Y+2, rr.Max.X-2, rr.Max.Y-2)
	if isDep {
		inner.Min.X += sortieManageDepIndent
	}
	thumbR := sortieManageThumbRect(inner, isDep)

	if textAlpha > 0.01 {
		bg := uiTheme.CardBg
		if picked {
			bg = uiTheme.SelBg
		}
		rect(dst, float32(inner.Min.X), float32(inner.Min.Y), float32(inner.Dx()), float32(inner.Dy()), scaleAlpha(bg, textAlpha))
		rim := uiTheme.WellRim
		if picked {
			rim = gold
		}
		strokeRect(dst, float32(inner.Min.X)+.5, float32(inner.Min.Y)+.5, float32(inner.Dx()-1), float32(inner.Dy()-1), 1, scaleAlpha(rim, textAlpha))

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
		br := image.Rect(inner.Max.X-bw-5, inner.Min.Y+(inner.Dy()-bh)/2, inner.Max.X-5, inner.Min.Y+(inner.Dy()+bh)/2)
		rect(dst, float32(br.Min.X), float32(br.Min.Y), float32(br.Dx()), float32(br.Dy()), scaleAlpha(bbg, textAlpha))
		strokeRect(dst, float32(br.Min.X)+.5, float32(br.Min.Y)+.5, float32(br.Dx()-1), float32(br.Dy()-1), 1, scaleAlpha(brim, textAlpha))
		g.label(dst, badge, float64(br.Min.X+br.Dx()/2)-g.width(badge, 11)/2, float64(br.Min.Y+4), 11, scaleAlpha(bfg, textAlpha))

		textX := thumbR.Max.X + 7
		textW := br.Min.X - textX - 6
		nameC := ink
		if isDep {
			nameC = dimInk
		}
		nm := ellipsis(g, g.name(c.ID), 14, max(36, textW))
		g.label(dst, nm, float64(textX), float64(inner.Min.Y+4), 14, scaleAlpha(nameC, textAlpha))
		if textAlpha >= 0.99 && g.overlay() == "" && !isDep && len(g.equipmentAdvice(o, c.ID)) > 0 {
			recommendationRim(dst, image.Rect(textX-3, inner.Min.Y+3, textX+3+int(g.width(nm, 14)), inner.Min.Y+23))
		}
		sub := fmt.Sprintf("%s Lv.%d", g.className(c.Class), c.Level)
		subC := muted
		if g.hasAffordable(c) {
			subC = good
		}
		g.label(dst, ellipsis(g, sub, 11, max(36, textW)), float64(textX), float64(inner.Min.Y+25), 11, scaleAlpha(subC, textAlpha))
	}

	if showThumb {
		g.sortieSlot(dst, thumbR)
		g.sortieLeadArt(dst, &c, thumbR, g.sortieLight("roster/"+c.ID, picked))
		if picked {
			g.sortieSlotRim(dst, thumbR, gold)
		} else if isDep {
			g.sortieSlotRim(dst, thumbR, depRim)
		}
	}
}

// sortieManageRoster draws the full paired roster on the left of Page 1 (장수 관리) with left-aligned portraits
// so the grid portraits morph straight into these thumbnails.
func (g *Game) sortieManageRoster(dst *ebiten.Image, o core.Observation, r image.Rectangle) {
	p := &g.party
	roster := g.sortieOrderedRoster(o)
	g.label(dst, fmt.Sprintf("아군 장수 (%d명)", len(roster)), float64(r.Min.X+4), float64(r.Min.Y+6), 14, gold)
	area := image.Rect(r.Min.X, r.Min.Y+32, r.Max.X, r.Max.Y)
	g.listRows(dst, &p.sortieManageList, area, len(roster), sortieManageRowH, func(i int, rr image.Rectangle) {
		g.drawSortieManageRow(dst, o, roster[i], rr, 1, true)
	}, func(i int) {
		g.selected, p.trait, p.tip = roster[i].ID, "", ""
	})
}

// morphBox holds the rectangle and corner radius of one portrait at either endpoint of the morph.
type morphBox struct {
	r      image.Rectangle
	rad    float64
	isDep  bool
	locked bool
	wait   bool
}

func lerpRect(a, b image.Rectangle, t float64) image.Rectangle {
	lerpI := func(x, y int) int { return int(math.Round(float64(x) + float64(y-x)*t)) }
	x0 := lerpI(a.Min.X, b.Min.X)
	y0 := lerpI(a.Min.Y, b.Min.Y)
	w := max(4, lerpI(a.Dx(), b.Dx()))
	h := max(4, lerpI(a.Dy(), b.Dy()))
	return image.Rect(x0, y0, x0+w, y0+h)
}

// drawSortieMorph renders the live morph between Page 0 (출전 편성) and Page 1 (장수 관리):
//   - Portraits smoothly fly from the top/bottom sortie grids into the single roster column (landscape) or
//     single horizontal left-to-right strip (portrait).
//   - Deputies detach from their lead's bottom-right circular medal into their own indented row underneath
//     (landscape) or right beside their lead inside a dashed rounded rectangle (portrait), morphing circle->rect.
//   - Roster text labels / dashed pair frames fade in once the portraits settle (pos 0.58 -> 1.0).
func (g *Game) drawSortieMorph(dst *ebiten.Image, o core.Observation, vp image.Rectangle, narrow bool, pos float64) {
	p := &g.party
	roster := g.sortieOrderedRoster(o)
	sortieChromeAlpha := clamp01(1 - pos/0.35)
	manageTextAlpha := clamp01((pos - 0.58) / 0.42)

	// 1) Compute Page 0 (출전 편성) source rectangles for every lead and deputy.
	_, depR, waitR, divY := g.sortieGridBounds(o, vp, narrow)
	depSlots := g.sortieSlots(o)
	waitIDs := g.sortieWaitingLeads(o)

	fromMap := make(map[string]morphBox, len(roster))
	var emptyRects []image.Rectangle

	fillGrid := func(ids []string, areaR image.Rectangle, topRow int, waiting bool) {
		area := image.Rect(areaR.Min.X, areaR.Min.Y+32, areaR.Max.X, areaR.Max.Y)
		avail := area.Dx() - tableBarW - 4
		cols := sortieColumns(avail)
		cw := max(1, avail/cols)
		for i, id := range ids {
			row := i / cols
			col := i % cols
			cx := area.Min.X + col*cw + (cw-sortieCellW)/2
			cy := area.Min.Y + (row-topRow)*sortieCellH
			lead := image.Rect(cx+sortiePad, cy+sortiePad, cx+sortiePad+sortieLeadW, cy+sortiePad+sortieLeadH)
			if id == "" {
				if lead.Overlaps(area) {
					emptyRects = append(emptyRects, lead)
				}
				continue
			}
			of := g.officer(o, id)
			if of == nil {
				continue
			}
			fromMap[id] = morphBox{r: lead, rad: 2, locked: g.sortieLocked(id), wait: waiting}
			if of.Deputy != "" {
				medal := image.Rect(lead.Max.X+sortieOutX-sortieMedal, lead.Max.Y+sortieOutY-sortieMedal, lead.Max.X+sortieOutX, lead.Max.Y+sortieOutY)
				fromMap[of.Deputy] = morphBox{r: medal, rad: float64(sortieMedal) / 2, isDep: true, wait: waiting}
			}
		}
	}
	fillGrid(depSlots, depR, p.sortieSlots.top, false)
	fillGrid(waitIDs, waitR, p.sortieWaitList.top, true)

	// 2) Compute Page 1 (장수 관리) destination rectangles for every lead and deputy.
	toMap := make(map[string]morphBox, len(roster))
	var listArea image.Rectangle
	var stripItems []portraitStripItem
	var stripCardArea image.Rectangle

	if !narrow {
		listW := sortieListWidth(vp.Dx())
		listR := image.Rect(vp.Min.X, vp.Min.Y, vp.Min.X+listW-6, vp.Max.Y)
		listArea = image.Rect(listR.Min.X, listR.Min.Y+32, listR.Max.X, listR.Max.Y)
		rowW := listArea.Dx()
		if len(roster) > max(1, listArea.Dy()/sortieManageRowH) {
			rowW -= tableBarW + 4
		}
		for i, c := range roster {
			ry := listArea.Min.Y + (i-p.sortieManageList.top)*sortieManageRowH
			rr := image.Rect(listArea.Min.X, ry, listArea.Min.X+rowW, ry+sortieManageRowH)
			isDep := g.servedBy(o, c.ID) != ""
			inner := image.Rect(rr.Min.X+1, rr.Min.Y+2, rr.Max.X-2, rr.Max.Y-2)
			if isDep {
				inner.Min.X += sortieManageDepIndent
			}
			thumbR := sortieManageThumbRect(inner, isDep)
			toMap[c.ID] = morphBox{r: thumbR, rad: 3, isDep: isDep}
		}
	} else {
		stripR := image.Rect(vp.Min.X, vp.Min.Y, vp.Max.X, vp.Min.Y+sortiePortraitStripH-4)
		stripItems, _, _, _, stripCardArea = g.portraitStripLayout(o, roster, stripR, p.sortieStrip.top)
		for _, it := range stripItems {
			toMap[it.lead.ID] = morphBox{r: it.leadR, rad: 3}
			if it.dep != nil {
				toMap[it.dep.ID] = morphBox{r: it.depR, rad: 3, isDep: true}
			}
		}
	}

	// 3) Fade out Page 0 headers, divider, and empty slots early.
	if sortieChromeAlpha > 0.01 {
		g.label(dst, "출전 부대", float64(depR.Min.X+4), float64(depR.Min.Y+6), 15, scaleAlpha(gold, sortieChromeAlpha))
		rect(dst, float32(depR.Min.X+2), float32(divY), float32(depR.Dx()-4), 1, scaleAlpha(goldDim, sortieChromeAlpha))
		g.label(dst, fmt.Sprintf("대기 장수 (%d명)", len(waitIDs)), float64(waitR.Min.X+4), float64(waitR.Min.Y+6), 15, scaleAlpha(gold, sortieChromeAlpha))
		for _, er := range emptyRects {
			g.sortieEmptySlotAlpha(dst, er, sortieChromeAlpha)
		}
	}

	// 4) Fade in Page 1 chrome and text UI after portraits finish moving into place.
	if manageTextAlpha > 0.01 {
		if !narrow {
			listW := sortieListWidth(vp.Dx())
			listR := image.Rect(vp.Min.X, vp.Min.Y, vp.Min.X+listW-6, vp.Max.Y)
			g.label(dst, fmt.Sprintf("아군 장수 (%d명)", len(roster)), float64(listR.Min.X+4), float64(listR.Min.Y+6), 14, scaleAlpha(gold, manageTextAlpha))
			cdst := clipped(dst, listArea)
			rowW := listArea.Dx()
			if len(roster) > max(1, listArea.Dy()/sortieManageRowH) {
				rowW -= tableBarW + 4
			}
			for i, c := range roster {
				ry := listArea.Min.Y + (i-p.sortieManageList.top)*sortieManageRowH
				rr := image.Rect(listArea.Min.X, ry, listArea.Min.X+rowW, ry+sortieManageRowH)
				if !rr.Overlaps(listArea) {
					continue
				}
				g.drawSortieManageRow(cdst, o, c, rr, manageTextAlpha, false)
			}
		} else {
			cdst := clipped(dst, stripCardArea)
			for i := p.sortieStrip.top; i < len(stripItems); i++ {
				it := stripItems[i]
				if it.groupR.Min.X >= stripCardArea.Max.X {
					break
				}
				if it.groupR.Max.X > stripCardArea.Max.X+2 && i > p.sortieStrip.top {
					break
				}
				if it.dep != nil {
					var fillP vector.Path
					roundedPath(&fillP, float32(it.groupR.Min.X), float32(it.groupR.Min.Y), float32(it.groupR.Dx()), float32(it.groupR.Dy()), 8)
					var fcs ebiten.ColorScale
					fcs.ScaleWithColor(scaleAlpha(color.NRGBA{R: 217, G: 178, B: 95, A: 20}, manageTextAlpha))
					fillPath(cdst, &fillP, &vector.DrawPathOptions{AntiAlias: true, ColorScale: fcs})
					strokeDashedRoundedRect(cdst, it.groupR, 8, 5, 3.5, 1.5, scaleAlpha(color.NRGBA{R: 196, G: 158, B: 84, A: 220}, manageTextAlpha))
				}
				nm := ellipsis(g, g.name(it.lead.ID), 11, it.leadR.Dx()+4)
				g.label(cdst, nm, float64(it.leadR.Min.X+it.leadR.Dx()/2)-g.width(nm, 11)/2, float64(it.leadR.Max.Y+2), 11, scaleAlpha(ink, manageTextAlpha))
				if it.dep != nil {
					dnm := ellipsis(g, g.name(it.dep.ID), 10, it.depR.Dx()+4)
					g.label(cdst, dnm, float64(it.depR.Min.X+it.depR.Dx()/2)-g.width(dnm, 10)/2, float64(it.depR.Max.Y+2), 10, scaleAlpha(dimInk, manageTextAlpha))
				}
			}
		}
	}

	// 5) Draw morphed portraits: leads first, then deputies on top so deputies cleanly dock onto lead corners at pos=0.
	for pass := range 2 {
		wantDep := pass == 1
		for _, c := range roster {
			isDep := g.servedBy(o, c.ID) != ""
			if isDep != wantDep {
				continue
			}
			fb, hasFrom := fromMap[c.ID]
			tb, hasTo := toMap[c.ID]
			if !hasFrom && !hasTo {
				continue
			}
			if !hasFrom {
				fb = tb
			}
			if !hasTo {
				tb = fb
			}
			curR := lerpRect(fb.r, tb.r, pos)
			if !curR.Overlaps(vp) {
				continue
			}
			rad := fb.rad + (tb.rad-fb.rad)*pos
			bright := 0.85
			if c.ID == g.selected {
				bright = 1.0
			} else if fb.wait {
				bright = 0.65 + 0.2*pos
			}
			rim := cardRim
			if c.ID == g.selected {
				rim = gold
			} else if isDep {
				rim = depRim
			}
			g.drawMorphPortrait(dst, &c, curR, rad, bright, rim)
			if !isDep && sortieChromeAlpha > 0.01 {
				g.sortieLeadName(dst, curR, c.ID, c.ID == g.selected, sortieChromeAlpha)
			}
		}
	}
}

// sortieManageStrip draws the paired horizontal drag-scroll officer strip for narrow portrait screens on Page 1.
func (g *Game) sortieManageStrip(dst *ebiten.Image, o core.Observation, roster []core.Character, r image.Rectangle) {
	g.drawPortraitOfficerStrip(dst, o, roster, r, &g.party.sortieStrip, g.overlay() == "",
		func(id string) { g.selected, g.party.trait, g.party.tip = id, "", "" },
		func(_, depID string) { g.selected, g.party.trait, g.party.tip = depID, "", "" },
	)
}

// sortieManageDetail draws the detail pane inside the drawer: officer header + quick deploy toggle +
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
	if portrait || r.Dx() < 480 {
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
		// Landscape 1-row header: name + 4 full-height wood tabs + quick deploy toggle so 특성/장비/부관 get +54px vertical room.
		const (
			hdrH  = 44
			tabGp = 6
			bw    = 72
		)
		g.label(dst, nm, float64(r.Min.X+4), float64(r.Min.Y+10), 17, nameInk)
		tabLeft := r.Min.X + max(56, int(g.width(nm, 17))+14)
		tabRight := r.Max.X
		if !g.sortieLocked(of.ID) && lead == "" {
			br := image.Rect(r.Max.X-bw, r.Min.Y+2, r.Max.X, r.Min.Y+2+hdrH-4)
			if slices.Contains(o.Deployment, of.ID) {
				g.roleBtn(dst, br, "제외", "제외", "atk", func() { g.togglePrep(of.ID) })
			} else {
				g.roleBtn(dst, br, "출전", "출전", "item", func() { g.togglePrep(of.ID) })
			}
			tabRight = br.Min.X - 8
		}
		tw := (tabRight - tabLeft - (len(sortieManageTabs)-1)*tabGp) / len(sortieManageTabs)
		for i, tname := range sortieManageTabs {
			idx := i
			tr := image.Rect(tabLeft+i*(tw+tabGp), r.Min.Y, tabLeft+i*(tw+tabGp)+tw, r.Min.Y+hdrH)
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
		rect(dst, float32(r.Min.X), float32(r.Min.Y+hdrH+5), float32(r.Dx()), 1, goldDim)
		body = image.Rect(r.Min.X, r.Min.Y+hdrH+10, r.Max.X, r.Max.Y)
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
