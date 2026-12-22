package gui

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"srpg/internal/content"
	"srpg/internal/core"
)

// The equipment window shows the selected officer's three slots as cards: each piece's icon,
// name, what it adds to the officer's stats and the traits it brings. A card opens the picker,
// a table of the pieces in the warehouse the officer can wear in the slot, each with how it changes
// the stats against what is worn now; the picked one is shown in full below and put on with 확인. A trait badge opens its description over both.

var equipSlots = []string{"weapon", "armor", "accessory"}

var slotNames = map[string]string{"weapon": "무기", "armor": "방어구", "accessory": "장신구", "accessory2": "장신구2"}

// slotIcons stand in, dimmed, for an empty slot.
var slotIcons = map[string]string{"weapon": "sword", "armor": "robe", "accessory": "ration", "accessory2": "ration"}

// equipUpgradeProgress returns (done, total) upgrade steps for equipment id along its UpgradeTo chain.
// Non-upgradeable items return (0, 0).
func (g *Game) equipUpgradeProgress(id string) (done, total int) {
	if id == "" || g.S == nil || g.S.Data == nil {
		return 0, 0
	}
	// Walk backwards to find chain root
	prevOf := map[string]string{}
	for eid, eq := range g.S.Data.Equipment {
		if eq.UpgradeTo != "" {
			prevOf[eq.UpgradeTo] = eid
		}
	}
	cur := id
	for prevOf[cur] != "" && done < 10 {
		cur = prevOf[cur]
		done++
	}
	// Walk forwards from id to count remaining upgrades
	rem := 0
	cur = id
	for g.S.Data.Equipment[cur].UpgradeTo != "" && rem < 10 {
		cur = g.S.Data.Equipment[cur].UpgradeTo
		rem++
	}
	total = done + rem
	return done, total
}

// equipSlotsFor returns the slots available to officer of (4 slots when extra_sub_slot is active or occupied).
func (g *Game) equipSlotsFor(of *core.Character) []string {
	if of != nil && ((g.S.Engine != nil && g.S.Engine.HasExtraSubSlot(of.ID)) || of.Equipment["accessory2"] != "") {
		return []string{"weapon", "armor", "accessory", "accessory2"}
	}
	return equipSlots
}

const (
	equipCardH   = 132
	equipInfoW   = 460
	equipInfoH   = 290
	dragStartPx  = 8
	pickNothing  = "-" // the picker's "take it off" row
	equipCurrent = ""  // no pick yet
)

// equipState is the equipment window's state beyond the overlay name.
type equipState struct {
	slot string // the slot whose picker is open, "" when closed
	pick string // the picked piece, pickNothing to take the slot's piece off
	list tableList
	info equipChip
}

// equipRow is one row of the picker: a piece, or taking the slot's piece off (id pickNothing).
type equipRow struct {
	id, name string
	bonus    [6]float64
	chips    []equipChip
	worn     bool
}

// equipChip is one trait or skill a piece brings: given while worn, learnable while worn, or
// a skill usable while worn.
type equipChip struct {
	from, id string // trait, learn, skill, deputy
}

// itemEffect is what a piece does for the officer: its stat gain over the empty slot and the
// change from what is worn now, or why it cannot be worn.
type itemEffect struct {
	gain, change []statDelta
	err          string
}

type itemEffectKey struct {
	engine            *core.Engine
	revision          uint64
	actor, slot, item string
}

type statDelta struct {
	name string
	d    int
}

func (g *Game) officer(o core.Observation, id string) *core.Character {
	for i := range o.Characters {
		if o.Characters[i].ID == id {
			return &o.Characters[i]
		}
	}
	return nil
}

// equipmentWindow is the officer's gear, filling the screen: the three slots on the left, the pieces that fit the
// slot picked in the middle (taking the worn one off first), and the piece picked on the right with what it adds,
// what it changes against the worn one and the traits it brings. The action row puts it on.
func (g *Game) equipmentWindow(dst *ebiten.Image, x, y, w, h int) {
	o := g.S.View()
	of := g.officer(o, g.selected)
	if of == nil {
		return
	}
	if lead := g.servedBy(o, of.ID); lead != "" {
		g.label(dst, "장비", float64(x+16), float64(y+12), 18, gold)
		rect(dst, float32(x+8), float32(y+56), float32(w-16), 1, goldDim)
		g.label(dst, "부관은 장비를 장착할 수 없습니다. "+g.name(lead)+"의 부관을 그만두면 장비를 들 수 있습니다.", float64(x+24), float64(y+80), 15, muted)
		g.closeRow(dst, x+w-16, y+h-60, g.closeOverlay)
		return
	}
	if g.equip.slot == "" {
		g.openPicker("weapon")
	}
	slot := g.equip.slot
	advice := g.equipmentAdvice(o, of.ID)
	g.label(dst, "장비", float64(x+16), float64(y+12), 18, gold)
	g.label(dst, fmt.Sprintf("%s · %s · %s 고르기", g.name(of.ID), g.className(of.Class), slotNames[slot]), float64(x+28)+g.width("장비", 18), float64(y+17), 13, muted)
	rect(dst, float32(x+8), float32(y+56), float32(w-16), 1, goldDim)
	slots := g.equipSlotsFor(of)
	const slotW = 230
	narrow := sheetNarrow(w)
	cardW := slotW // the width a slot's card has for its words
	slotRect := func(i int) image.Rectangle { return image.Rect(x+6, y+58+i*72, x+slotW, y+58+(i+1)*72) }
	if narrow { // the slots across the top, the pieces under them and the one picked at the bottom
		cardW = (w - 16 - (len(slots)-1)*6) / len(slots)
		slotRect = func(i int) image.Rectangle {
			return image.Rect(x+8+i*(cardW+6), y+58, x+8+i*(cardW+6)+cardW, y+58+72)
		}
	}
	for i, sl := range slots {
		rr := slotRect(i)
		g.pickedBack(dst, rr, sl == slot)
		if len(advice[sl]) > 0 {
			recommendationRim(dst, rr.Inset(4))
		}
		sl := sl
		if !of.Dead && sl != slot {
			g.addButton(rr, slotNames[sl], func() { g.openPicker(sl) })
		}
		px, py := float64(rr.Min.X+14), float64(rr.Min.Y+14)
		g.label(dst, slotNames[sl], px+56, py-4, 12, muted)
		if id, ok := of.Equipment[sl]; ok {
			eq := g.S.Data.Equipment[id]
			g.itemIcon(dst, eq.Icon, px+3, py+3, 1.25, false)
			done, total := g.equipUpgradeProgress(id)
			pipsW := 0
			if total > 0 {
				pipsW = int(equipPipsWidth(total)) + 8
			}
			shownName := ellipsis(g, eq.Name, 16, cardW-90-pipsW)
			g.label(dst, shownName, px+56, py+12, 16, ink)
			if total > 0 {
				drawEquipPips(dst, px+56+g.width(shownName, 16)+6, py+23, done, total)
			}
			g.label(dst, ellipsis(g, bonusText(eq.Bonus, nil), 12, cardW-90), px+56, py+34, 12, muted)
		} else {
			g.itemIcon(dst, slotIcons[sl], px+3, py+3, 1.25, true)
			g.label(dst, "비어 있음", px+56, py+12, 16, muted)
		}
	}
	rows := g.pickable(o, of, slot)
	picked := func(r *equipRow) bool { return r.id == g.equip.pick || g.equip.pick == equipCurrent && r.worn }
	listX := x + slotW + 4
	listW := (w - slotW - 32) / 2
	listR := image.Rect(listX, y+58, listX+listW, y+h-6)
	if narrow {
		const detailH = 330
		listX, listW = x+6, w-12
		listR = image.Rect(listX, y+138, listX+listW, y+h-detailH-76)
		rect(dst, float32(x+8), float32(listR.Min.Y-4), float32(w-16), 1, cardRim)
		rect(dst, float32(x+8), float32(listR.Max.Y+4), float32(w-16), 1, cardRim)
	} else {
		rect(dst, float32(x+slotW+2), float32(y+58), 1, float32(h-66), cardRim)
	}
	if len(rows) == 0 {
		g.label(dst, "창고에 이 칸에 맞는 장비가 없습니다.", float64(listX+14), float64(listR.Min.Y+18), 14, muted)
	}
	g.listRows(dst, &g.equip.list, listR, len(rows), listRowH, func(i int, rr image.Rectangle) {
		r := rows[i]
		g.pickedBack(dst, rr, picked(&r))
		px, py := float64(rr.Min.X+12), float64(rr.Min.Y)
		if r.id == pickNothing {
			g.itemIcon(dst, slotIcons[slot], px+3, py+12, 1, true)
			g.label(dst, "장비 벗기", px+46, py+16, 16, ink)
			return
		}
		eq := g.S.Data.Equipment[r.id]
		g.itemIcon(dst, eq.Icon, px+3, py+12, 1, false)
		name, c := eq.Name, ink
		if r.worn {
			name, c = name+" (착용)", gold
		}
		done, total := g.equipUpgradeProgress(r.id)
		pipsW := 0
		if total > 0 {
			pipsW = int(equipPipsWidth(total)) + 8
		}
		shownName := ellipsis(g, name, 16, listW-70-pipsW)
		g.label(dst, shownName, px+46, py+7, 16, c)
		if total > 0 {
			drawEquipPips(dst, px+46+g.width(shownName, 16)+6, py+18, done, total)
		}
		sub := bonusText(eq.Bonus, nil)
		for _, ch := range r.chips {
			sub += " · " + g.chipName(ch)
		}
		sx, subWidth := px+46, listW-70
		if reason := advice[slot][r.id]; reason != "" {
			recommendationRim(dst, rr.Inset(3))
			reason = ellipsis(g, reason, 12, subWidth)
			g.label(dst, reason, sx, py+31, 12, guideYellow[1])
			used := int(g.width(reason, 12)) + 10
			sx, subWidth = sx+float64(used), subWidth-used
		}
		if subWidth > 0 {
			g.label(dst, ellipsis(g, sub, 12, subWidth), sx, py+31, 12, muted)
		}
	}, func(i int) { g.equip.pick = rows[i].id })
	rx, right, top := listX+listW+16, x+w-16, y+66
	if narrow {
		rx, top = x+16, listR.Max.Y+16
	} else {
		rect(dst, float32(listX+listW+2), float32(y+58), 1, float32(h-66), cardRim)
	}
	for i := range rows {
		r := &rows[i]
		if !picked(r) {
			continue
		}
		dx, dy := float64(rx), float64(top)
		if r.id == pickNothing {
			g.itemIcon(dst, slotIcons[slot], dx+3, dy+3, 1.5, true)
			g.label(dst, "장비 벗기", dx+64, dy+4, 20, gold)
			g.label(dst, wrapWidth(g.itemName(of.Equipment[slot])+"을(를) 창고로 돌립니다.", g.face(14), float64(right-rx)), dx, dy+64, 14, ink)
			break
		}
		eq := g.S.Data.Equipment[r.id]
		g.itemIcon(dst, eq.Icon, dx+3, dy+3, 1.5, false)
		g.label(dst, eq.Name, dx+64, dy-2, 20, gold)
		if done, total := g.equipUpgradeProgress(r.id); total > 0 {
			drawEquipPips(dst, dx+64+g.width(eq.Name, 20)+8, dy+12, done, total)
		}
		note := slotNames[slot]
		if r.worn {
			note += " · 착용 중"
		}
		g.label(dst, note, dx+64, dy+28, 12, muted)
		dy += 62
		e := g.itemEffect(of.ID, slot, r.id)
		g.label(dst, wrapWidth("보정  "+bonusText(eq.Bonus, e.gain), g.face(14), float64(right-rx)), dx, dy, 14, ink)
		dy += 26
		if !r.worn && len(e.change) > 0 {
			cx := dx
			for _, d := range e.change {
				s := fmt.Sprintf("%s %+d", d.name, d.d)
				c := good
				if d.d < 0 {
					c = bad
				}
				if cx+g.width(s, 13) > float64(right) {
					cx, dy = dx, dy+20
				}
				g.label(dst, s, cx, dy, 13, c)
				cx += g.width(s, 13) + 12
			}
			dy += 24
		}
		cx := int(dx)
		for _, ch := range r.chips {
			ch := ch
			stage := g.S.Data.TraitStage(ch.id)
			maxSt := 0
			if fam := g.S.Data.TraitFamily(ch.id); len(fam) > 1 {
				maxSt = len(fam)
			}
			e := traitEntry{id: ch.id, stage: stage, maxStage: maxSt, have: ch.from == "trait", affordable: ch.from != "trait"}
			if ch.from == "skill" {
				g.chip(dst, ch, float64(cx), dy+14, func() { g.equip.info = ch })
				cx += int(g.width(g.chipName(ch), 14)) + 50
				continue
			}
			if cx+g.traitChipW(e) > right && cx > rx {
				cx, dy = rx, dy+touchH
			}
			cx += g.traitChip(dst, cx, int(dy), e, false, func() { g.equip.info = ch }) + 6
		}
		if len(r.chips) == 0 {
			g.label(dst, "특성 없음", dx, dy+12, 13, muted)
		}
	}
	label := "바꾸기"
	switch {
	case g.equip.pick == pickNothing:
		label = "장비 벗기"
	case g.equip.pick != equipCurrent && g.equip.pick != of.Equipment[slot]:
		label = g.itemName(g.equip.pick) + "로 바꾸기"
	}
	var confirm func()
	if c, ok := g.pickCommand(of, slot); ok {
		confirm = func() {
			g.command(c)
			g.equip.pick = equipCurrent
		}
	}
	role := "item"
	if g.equip.pick == pickNothing {
		role = "wait"
	}
	act := action{label: label, main: true, click: confirm, role: role}
	g.closeRow(dst, right, y+h-60, g.closeOverlay, act)
	if confirm != nil && advice[slot][g.equip.pick] != "" {
		recommendationRim(dst, g.actionRect(right, y+h-60, act.label, act).Inset(3))
	}
}

func itemChips(traits, learn, skills []string) []equipChip {
	out := []equipChip{}
	for _, id := range traits {
		out = append(out, equipChip{"trait", id})
	}
	for _, id := range learn {
		out = append(out, equipChip{"learn", id})
	}
	for _, id := range skills {
		out = append(out, equipChip{"skill", id})
	}
	return out
}

// chip draws the icon and the name after it (a learnable trait marked 배움) as one button that
// opens the description, and returns where it ends.
func (g *Game) chip(dst *ebiten.Image, c equipChip, x, y float64, click func()) float64 {
	name := g.chipName(c)
	w := traitIconSize + 6 + g.width(name, 14)
	stage, maxStage := 0, 0
	if c.from != "skill" {
		stage = g.S.Data.TraitStage(c.id)
		if fam := g.S.Data.TraitFamily(c.id); len(fam) > 1 {
			maxStage = len(fam)
			w += 6 + stagePipsWidth(maxStage)
		}
	}
	tag := ""
	if c.from == "learn" {
		tag = " 배움"
		w += g.width(tag, 12)
	}
	r := image.Rect(int(x)-2, int(y)-2, int(x+w)+4, int(y)+traitIconSize+2)
	fg := ink
	if hovered(r) {
		fg = gold
		rect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), color.NRGBA{R: 255, G: 240, B: 210, A: 24})
	}
	kind, tone := g.chipLook(c)
	g.traitIcon(dst, kind, tone, x, y, traitIconSize)
	if (c.from == "trait" || c.from == "manual") && !hovered(r) {
		g.traitLabel(dst, name, tone, stage, x+traitIconSize+6, y+1, 14)
	} else {
		g.label(dst, name, x+traitIconSize+6, y+1, 14, fg)
	}
	after := x + traitIconSize + 6 + g.width(name, 14)
	if maxStage > 1 {
		drawStagePips(dst, after+6, y+traitIconSize/2, stage, maxStage)
		after += 6 + stagePipsWidth(maxStage)
	}
	if tag != "" {
		g.label(dst, tag, after, y+3, 12, muted)
	}
	g.addButton(r, "", click)
	return x + w
}

func (g *Game) chipLook(c equipChip) (kind, tone string) {
	if c.from == "skill" {
		return g.skillLook(c.id)
	}
	return g.traitLook(c.id)
}

func (g *Game) chipName(c equipChip) string {
	if c.from == "skill" {
		return g.skillName(c.id)
	}
	return g.traitName(c.id)
}

// equipPanel draws a card or a list row; picked rows get a gold rim.
func (g *Game) equipPanel(dst *ebiten.Image, r image.Rectangle, hover, picked bool) {
	body, rim := color.NRGBA{R: 44, G: 32, B: 25, A: 255}, goldDim
	if hover {
		body = color.NRGBA{R: 70, G: 48, B: 32, A: 255}
	}
	if picked {
		body, rim = color.NRGBA{R: 82, G: 56, B: 30, A: 255}, gold
	}
	rect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), body)
	strokeRect(dst, float32(r.Min.X)+.5, float32(r.Min.Y)+.5, float32(r.Dx())-1, float32(r.Dy())-1, 1, rim)
	if picked {
		rect(dst, float32(r.Min.X), float32(r.Min.Y), 4, float32(r.Dy()), gold)
	}
}

// itemIcon draws a piece's 32 UI px icon scaled k from its top-left corner; dim draws it as a
// faint stand-in for an empty slot.
func (g *Game) itemIcon(dst *ebiten.Image, icon string, x, y, k float64, dim bool) {
	rect(dst, float32(x-3), float32(y-3), float32(32*k+6), float32(32*k+6), trough)
	strokeRect(dst, float32(x-3)+.5, float32(y-3)+.5, float32(32*k+5), float32(32*k+5), 1, goldDim)
	if _, ok := g.assets.UI["item_"+icon]; !ok {
		return
	}
	c := white
	if dim {
		c = color.NRGBA{R: 70, G: 62, B: 56, A: 140}
	}
	g.drawUI(dst, "item_"+icon, 0, x, y, k, c)
}

// itemIconByID draws an item or equipment icon by its content ID; learn_trait manuals overlay
// their trait's icon (shape by kind, colour by tone) onto the book cover.
func (g *Game) itemIconByID(dst *ebiten.Image, id string, x, y, k float64, dim bool) {
	g.itemIcon(dst, g.itemIconOf(id), x, y, k, dim)
	it, ok := g.S.Data.Items[id]
	if !ok || it.Effect != content.ItemLearnTrait || it.Trait == "" {
		return
	}
	g.drawManualTraitBadge(dst, it.Trait, x, y, 32*k, dim, 1)
}

// drawManualTraitBadge stamps a learn_trait manual's trait icon onto the bottom-right corner
// of the book icon of size s at (x, y) so both the book and the trait emblem read clearly.
func (g *Game) drawManualTraitBadge(dst *ebiten.Image, traitID string, x, y, s float64, dim bool, alpha float64) {
	badge := s * .52
	bx := x + s - badge + s*.04
	by := y + s - badge + s*.04
	pad := badge * .10
	bg := color.NRGBA{R: 16, G: 14, B: 12, A: 185}
	if alpha < 1 {
		bg = fade(bg, alpha)
	}
	rect(dst, float32(bx-pad), float32(by-pad), float32(badge+pad*2), float32(badge+pad*2), bg)
	if dim {
		g.drawDimmedTraitIcon(dst, traitID, bx, by, badge)
		return
	}
	g.traitIconOf(dst, traitID, bx, by, badge)
}

func (g *Game) openPicker(slot string) {
	g.equip.slot, g.equip.pick, g.equip.list = slot, equipCurrent, tableList{}
}

// pickable are the picker's rows: taking the piece off when one is worn, the worn one (once, even
// with more in the warehouse), then the warehouse's pieces for the slot the officer can wear.
func (g *Game) pickable(o core.Observation, of *core.Character, slot string) []equipRow {
	row := func(id string) equipRow {
		eq := g.S.Data.Equipment[id]
		return equipRow{id: id, name: eq.Name, bonus: eq.Bonus, chips: itemChips(eq.Traits, eq.Learn, eq.Skills)}
	}
	out := []equipRow{}
	worn := of.Equipment[slot]
	if worn != "" {
		out = append(out, equipRow{id: pickNothing, name: "장비 벗기"})
		r := row(worn)
		r.worn = true
		out = append(out, r)
	}
	baseSlot := slot
	if slot == "accessory2" {
		baseSlot = "accessory"
	}
	for _, id := range sorted(o.Warehouse) {
		if o.Warehouse[id] > 0 && g.S.Data.Equipment[id].Slot == baseSlot && id != worn && g.itemEffect(of.ID, slot, id).err == "" {
			out = append(out, row(id))
		}
	}
	return out
}

// pickCommand is the command 확인 sends for the picked row, if it changes anything.
func (g *Game) pickCommand(of *core.Character, slot string) (core.Command, bool) {
	worn := of.Equipment[slot]
	switch g.equip.pick {
	case equipCurrent, worn:
		return core.Command{}, false
	case pickNothing:
		return core.Command{Kind: "unequip", Actor: of.ID, Item: worn, Slot: slot}, true
	}
	return core.Command{Kind: "equip", Actor: of.ID, Item: g.equip.pick, Slot: slot}, g.itemEffect(of.ID, slot, g.equip.pick).err == ""
}

// drawEquipInfo draws the description of the badge last pressed; any click closes it.
func (g *Game) drawEquipInfo(dst *ebiten.Image) {
	g.chipWindow(dst, "overlay:equip-info", g.equip.info, func() { g.equip.info = equipChip{} })
}

// chipWindow draws badge c's description as popup key over the screen; any click calls close.
// For multi-stage traits, every stage in the family is listed so the player can inspect both current and enhanced effects.
func (g *Game) chipWindow(dst *ebiten.Image, key string, c equipChip, close func()) {
	g.addButton(image.Rect(0, 0, uiW, uiH), "", close)
	var fam []string
	if c.from != "skill" {
		if f := g.S.Data.TraitFamily(c.id); len(f) > 1 {
			fam = f
		}
	}
	popW, popH := equipInfoW, equipInfoH
	if len(fam) > 1 {
		popW = min(max(equipInfoW, 500), max(360, uiW-56))
		est := 118 + touchH + 26
		for _, tid := range fam {
			wrapped := wrapWidth(g.traitDesc(tid), g.face(13), float64(popW-72))
			est += 26 + (strings.Count(wrapped, "\n")+1)*19 + 10
		}
		popH = max(equipInfoH, min(580, est))
	}
	g.popup(dst, key, 100, popW+40, popH+40, image.Rect(0, 0, popW+40, popH+40), func(dst *ebiten.Image) {
		x, y := uiW/2-popW/2, uiH/2-popH/2
		kind, tone := g.chipLook(c)
		g.titled(dst, image.Rect(x, y, x+popW, y+popH), kindNames[kind]+" · "+toneNames[tone])
		g.traitIcon(dst, kind, tone, float64(x+28), float64(y+36), 44)
		name := g.chipName(c)
		g.label(dst, name, float64(x+90), float64(y+38), 22, gold)
		if len(fam) > 1 {
			drawStagePips(dst, float64(x+90)+g.width(name, 22)+10, float64(y+52), g.S.Data.TraitStage(c.id), len(fam))
		}
		note, desc := "착용하는 동안 지닌다.", ""
		switch c.from {
		case "trait":
			desc = g.traitDesc(c.id)
		case "manual":
			note, desc = "소모해 습득하면 영구히 지닌다.", g.traitDesc(c.id)
		case "deputy":
			note, desc = "부관으로 있는 동안 주장에게 준다.", g.traitDesc(c.id)
		case "learn":
			note = fmt.Sprintf("착용하는 동안 특성치 %d로 배울 수 있다.", g.S.Data.Traits[c.id].Cost)
			desc = g.traitDesc(c.id)
		case "skill":
			note, desc = "착용하는 동안 쓸 수 있다.", g.S.Data.Skills[c.id].Desc
		}
		g.label(dst, note, float64(x+90), float64(y+72), 13, muted)
		if len(fam) > 1 {
			sy := y + 108
			limitY := y + popH - touchH - 18
			for idx, tid := range fam {
				if sy+36 > limitY {
					break
				}
				td := g.S.Data.Traits[tid]
				cur := tid == c.id
				wrapped := wrapWidth(g.traitDesc(tid), g.face(13), float64(popW-72))
				lines := strings.Count(wrapped, "\n") + 1
				cardH := 24 + lines*19 + 8
				if sy+cardH > limitY {
					cardH = max(36, limitY-sy)
				}
				cr := image.Rect(x+24, sy, x+popW-24, sy+cardH)
				bg := uiTheme.WellBg
				rim := uiTheme.WellRim
				if cur {
					bg = uiTheme.SelBg
					rim = gold
				}
				rect(dst, float32(cr.Min.X), float32(cr.Min.Y), float32(cr.Dx()), float32(cr.Dy()), bg)
				strokeRect(dst, float32(cr.Min.X)+.5, float32(cr.Min.Y)+.5, float32(cr.Dx()-1), float32(cr.Dy()-1), 1, rim)
				stageLbl := fmt.Sprintf("%d단", idx+1)
				if cur {
					stageLbl += " · 현재"
				} else if idx+1 > g.S.Data.TraitStage(c.id) {
					stageLbl += " · 강화"
				}
				lblC := color.Color(muted)
				if cur {
					lblC = gold
				} else if idx+1 > g.S.Data.TraitStage(c.id) {
					lblC = good
				}
				g.label(dst, stageLbl, float64(cr.Min.X+10), float64(cr.Min.Y+5), 12, lblC)
				req := ""
				if td.Cost == 0 {
					req = "장비 전용"
				} else if td.MinClassTier == 1 {
					req = "중급 병종+"
				} else if td.MinClassTier >= 2 {
					req = "상급 병종+"
				}
				if req != "" {
					g.label(dst, req, float64(cr.Max.X-10)-g.width(req, 11), float64(cr.Min.Y+6), 11, muted)
				}
				g.label(dst, wrapped, float64(cr.Min.X+10), float64(cr.Min.Y+24), 13, ink)
				sy += cardH + 6
			}
		} else {
			g.label(dst, wrapWidth(desc, g.face(15), float64(popW-56)), float64(x+28), float64(y+112), 15, ink)
		}
		g.closeRow(dst, x+popW-16, y+popH-touchH-12, close)
	})
}

// itemEffect plays the piece on a copy of the game: the stats with the slot empty, with the
// piece, and as they are now.
func (g *Game) itemEffect(actor, slot, item string) itemEffect {
	key := itemEffectKey{g.S.Engine, g.S.View().Revision, actor, slot, item}
	if e, ok := g.itemEffects[key]; ok {
		return e
	}
	e := g.playItem(actor, slot, item)
	if g.itemEffects == nil || len(g.itemEffects) > 256 {
		g.itemEffects = map[itemEffectKey]itemEffect{}
	}
	g.itemEffects[key] = e
	return e
}

func (g *Game) playItem(actor, slot, item string) itemEffect {
	now, err := g.S.Engine.CharacterStats(actor)
	if err != nil {
		return itemEffect{err: koreanError(err.Error())}
	}
	sb, err := core.Restore(g.S.Data, g.S.Engine.Snapshot())
	if err != nil {
		return itemEffect{err: koreanError(err.Error())}
	}
	of := g.officer(sb.Observe(), actor)
	with := now
	if of.Equipment[slot] != item {
		if _, err := sb.Apply(core.Command{Kind: "equip", Actor: actor, Item: item, Slot: slot}); err != nil {
			return itemEffect{err: koreanError(err.Error())}
		}
		with, _ = sb.CharacterStats(actor)
	}
	result := itemEffect{change: statDeltas(now, with)}
	if _, err := sb.Apply(core.Command{Kind: "unequip", Actor: actor, Item: item, Slot: slot}); err == nil {
		bare, _ := sb.CharacterStats(actor)
		result.gain = statDeltas(bare, with)
	}
	return result
}

func statDeltas(a, b core.Stats) []statDelta {
	out := []statDelta{}
	for _, s := range statRows {
		if d := s.get(b) - s.get(a); d != 0 {
			out = append(out, statDelta{s.name, d})
		}
	}
	return out
}

// detailEquipment is the unit panel's equipment tab: each slot's icon and piece, and badges
// for the traits it brings that open the trait window.
func (g *Game) detailEquipment(dst *ebiten.Image, o core.Observation, id string, r image.Rectangle) {
	of := g.officer(o, id)
	if of == nil {
		return
	}
	x := float64(r.Min.X)
	slots := g.equipSlotsFor(of)
	step := 72
	if len(slots) > 3 {
		step = min(64, r.Dy()/len(slots))
	}
	for i, slot := range slots {
		y := float64(r.Min.Y + i*step)
		item, ok := of.Equipment[slot]
		if !ok {
			g.itemIcon(dst, slotIcons[slot], x+3, y+3, 1, true)
			g.label(dst, slotNames[slot]+" · 없음", x+46, y+10, 13, muted)
			continue
		}
		eq := g.S.Data.Equipment[item]
		g.itemIcon(dst, eq.Icon, x+3, y+3, 1, false)
		g.label(dst, slotNames[slot], x+46, y, 11, muted)
		g.label(dst, eq.Name, x+46, y+14, 14, ink)
		if done, total := g.equipUpgradeProgress(item); total > 0 {
			drawEquipPips(dst, x+46+g.width(eq.Name, 14)+6, y+24, done, total)
		}
		cx := x + 46
		for _, c := range itemChips(eq.Traits, eq.Learn, nil) {
			t := c.id
			cx = g.chip(dst, c, cx, y+38, func() {
				if !g.popupPending() {
					g.modals = append(g.modals, &modal{kind: "trait", trait: t})
				}
			}) + 10
		}
	}
}
