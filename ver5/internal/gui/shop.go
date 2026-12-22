package gui

import (
	"fmt"
	"image"
	"image/color"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"srpg/internal/content"
	"srpg/internal/core"
	"srpg/internal/session"
)

// shopView is the shop window's state: whose shop, the tab, its table, the thing picked and how many.
// byPrice is the shop tables' first order: the dearest first.
var byPrice = tableSort{"price", 2}

// gainH is the strip above the picked thing that names the officers a buy would strengthen.
const gainH = 68

type shopView struct {
	of      string
	sell    bool
	upgrade bool
	list    tableList
	pick    string
	n       int
	info    equipChip // a badge of the thing picked, shown in full
}

type smithRow struct {
	key, actor, slot, item, to string
	cost                       int
	ok                         bool
}

func (g *Game) smithRows(o core.Observation) []smithRow {
	rows := []smithRow{}
	for _, c := range g.roster(o) {
		if c.Dead {
			continue
		}
		for _, slot := range g.equipSlotsFor(&c) {
			id := c.Equipment[slot]
			if id == "" {
				continue
			}
			eq := g.S.Data.Equipment[id]
			if eq.UpgradeTo != "" && eq.UpgradeCost > 0 {
				rows = append(rows, smithRow{
					key: c.ID + "|" + slot + "|" + id, actor: c.ID, slot: slot, item: id, to: eq.UpgradeTo,
					cost: eq.UpgradeCost, ok: o.Money >= eq.UpgradeCost,
				})
			}
		}
	}
	for _, id := range sorted(o.Warehouse) {
		if o.Warehouse[id] < 1 {
			continue
		}
		eq := g.S.Data.Equipment[id]
		if eq.UpgradeTo != "" && eq.UpgradeCost > 0 {
			rows = append(rows, smithRow{
				key: "||" + id, item: id, to: eq.UpgradeTo,
				cost: eq.UpgradeCost, ok: o.Money >= eq.UpgradeCost,
			})
		}
	}
	return rows
}

// shopRows are what the shop sells with what the party has of each, or what the party owns that it buys
// back for half.
func (g *Game) shopRows(o core.Observation, shop string, sell bool) []goodsRow {
	rows := []goodsRow{}
	if !sell {
		for _, id := range g.S.Data.Shops[shop].Items {
			r := g.goodsRow(id)
			r.price, r.count = g.S.Data.Ask(shop, id), o.Inventory[id]+o.Warehouse[id]
			r.ok = o.Money >= r.price
			rows = append(rows, r)
		}
		return rows
	}
	for _, store := range []map[string]int{o.Inventory, o.Warehouse} {
		for _, id := range sorted(store) {
			if price := g.S.Data.Price(id); price > 0 && store[id] > 0 {
				r := g.goodsRow(id)
				r.price, r.count = price/2, store[id]
				rows = append(rows, r)
			}
		}
	}
	return rows
}

// shopWindow is the shop of the walk's person g.shopFrom in two tabs, buying and selling: a table of the
// things, and below it the one picked in full with how many to trade and what the money comes to; 사기 or 팔기
// trades.
func (g *Game) shopWindow(dst *ebiten.Image, x, y, w, h int) {
	e := g.S.Engine
	if e == nil || !e.Walking() || e.ExploreFile() == nil {
		return
	}
	o := g.S.View()
	person := e.ExploreFile().Areas[o.Spot.Area].People[g.shopFrom]
	if person == nil {
		return
	}
	v := &g.shopView
	if v.of != g.shopFrom {
		*v = shopView{of: g.shopFrom, list: tableList{order: byPrice}}
	}
	shop := g.S.Data.Shops[person.Shop]
	left, right := x+28, x+w-28
	g.label(dst, shop.Name, float64(left+4), float64(y+34), 20, gold)
	g.moneyLabel(dst, float64(x+w-120), float64(y+36), 16) // left of the window's 닫기
	tabs := []string{"사기", "팔기 (반값)"}
	if shop.Smith {
		tabs = append(tabs, "장비 강화")
	} else if v.upgrade {
		v.upgrade = false
	}
	curTab := 0
	if v.sell {
		curTab = 1
	} else if v.upgrade {
		curTab = 2
	}
	for i, tab := range tabs {
		i := i
		g.choiceBtn(dst, image.Rect(left+i*146, y+74, left+i*146+140, y+106), tab, curTab == i, func() {
			*v = shopView{of: v.of, sell: i == 1, upgrade: i == 2, list: tableList{order: byPrice}}
		})
	}
	if v.upgrade {
		g.shopUpgradeBody(dst, o, v, left, right, y, h)
		return
	}

	rows := g.shopRows(o, person.Shop, v.sell)
	at := slices.IndexFunc(rows, func(r goodsRow) bool { return r.id == v.pick })
	var picked *goodsRow
	if at >= 0 {
		r := rows[at]
		picked = &r
	} else {
		v.pick = ""
	}
	cols := g.goodsColumns(goodsNumber("price", "가격", func(r *goodsRow) int { return r.price }), goodsNumber("count", "보유", func(r *goodsRow) int { return r.count }))
	empty := "파는 물건이 없습니다."
	if v.sell {
		cols = g.goodsColumns(goodsNumber("count", "보유", func(r *goodsRow) int { return r.count }), goodsNumber("price", "판매가", func(r *goodsRow) int { return r.price }))
		empty = "팔 물건이 없습니다."
	}
	gain := 0
	if !v.sell {
		gain = gainH
	}
	narrow, over := w < 700, 0 // the total under the count's buttons, not beside them: a line more for the thing picked
	if narrow {
		over = 28
	}
	drawTable(g, dst, &v.list, table[goodsRow]{
		cols: cols, rowH: 36, headH: 32, size: 15, center: true, empty: empty,
		dim:      func(r *goodsRow) bool { return !r.ok },
		selected: func(r *goodsRow) bool { return r.id == v.pick },
		pick: func(r *goodsRow) {
			if v.pick != r.id {
				v.pick, v.n = r.id, 1
			}
		},
	}, rows, image.Rect(left, y+118, right, y+h-272-gain-over))

	if !v.sell && picked != nil {
		g.shopGainStrip(dst, o, picked.id, image.Rect(left, y+h-268-gain-over, right, y+h-272-over))
	}

	// the thing picked, in full, with how many to trade
	box := image.Rect(left, y+h-264-over, right, y+h-72)
	rect(dst, float32(box.Min.X), float32(box.Min.Y), float32(box.Dx()), float32(box.Dy()), color.NRGBA{R: 255, G: 240, B: 210, A: 12})
	var trade func()
	if picked == nil {
		g.label(dst, "물건을 누르면 설명이 여기에 나옵니다.", float64(box.Min.X+16), float64(box.Min.Y+16), 14, muted)
	} else {
		bx, by := box.Min.X+16, box.Min.Y+14
		g.itemIconByID(dst, picked.id, float64(bx+3), float64(by+3), .75, false)
		g.label(dst, picked.name, float64(bx+40), float64(by+2), 20, gold)
		g.label(dst, picked.kind, float64(bx+48)+g.width(picked.name, 20), float64(by+8), 13, muted)
		each := fmt.Sprintf("개당 %d", picked.price)
		g.label(dst, each, float64(box.Max.X-16)-g.width(each, 14), float64(by+6), 14, ink)
		desc := g.itemDesc(picked.id)
		if eq, ok := g.S.Data.Equipment[picked.id]; ok {
			desc = "보정  " + bonusText(eq.Bonus, nil) + "\n" + desc
		}
		wrapped := wrapWidth(desc, g.face(14), float64(box.Dx()-32))
		g.label(dst, wrapped, float64(bx), float64(by+40), 14, ink)
		if eq, ok := g.S.Data.Equipment[picked.id]; ok {
			cx, cy := float64(bx), float64(by+44)+float64(strings.Count(wrapped, "\n")+1)*21
			for _, c := range itemChips(eq.Traits, eq.Learn, eq.Skills) {
				chip := c
				cx = g.chip(dst, c, cx, cy, func() { v.info = chip }) + 14
			}
			if cx == float64(bx) {
				g.label(dst, "특성 없음", cx, cy+2, 13, muted)
			} else {
				g.label(dst, "칩을 눌러 강화 확인", cx, cy+4, 11, muted)
			}
		} else if it, ok := g.S.Data.Items[picked.id]; ok && it.Effect == content.ItemLearnTrait && it.Trait != "" {
			cx, cy := float64(bx), float64(by+44)+float64(strings.Count(wrapped, "\n")+1)*21
			chip := equipChip{"manual", it.Trait}
			cx = g.chip(dst, chip, cx, cy, func() { v.info = chip }) + 14
			g.label(dst, "칩을 눌러 강화 확인", cx, cy+4, 11, muted)
		}

		most := picked.count
		if !v.sell {
			most = o.Money / max(1, picked.price)
		}
		g.countPicker(dst, bx, box.Max.Y-48, &v.n, most)
		sum, after := picked.price*v.n, o.Money-picked.price*v.n
		if v.sell {
			after = o.Money + sum
		}
		msg, c := fmt.Sprintf("%d개 × %d = %d   돈 %d → %d", v.n, picked.price, sum, o.Money, after), color.Color(ink)
		if most < 1 {
			msg, c = fmt.Sprintf("돈이 %d 모자랍니다", picked.price-o.Money), bad
		} else {
			kind, id, n := "buy", picked.id, v.n
			if v.sell {
				kind = "sell"
			}
			verb, name := "구매", g.itemName(id)
			if v.sell {
				verb = "판매"
			}
			question := fmt.Sprintf("%s을(를) %d개 %s하시겠습니까?\n소지금 %d원 → %d원", name, n, verb, o.Money, after)
			yes := "사기"
			if v.sell {
				yes = "팔기"
			}
			trade = func() {
				g.askWith(question, yes, "그만두기", func() {
					g.request(session.Request{Op: "command", Command: core.Command{Kind: kind, Target: g.shopFrom, Item: id, Count: n}})
					g.sfx("shop-" + kind)
					v.n = 1
				})
			}
		}
		if narrow {
			g.label(dst, msg, float64(bx), float64(box.Max.Y-78), 14, c)
		} else {
			g.label(dst, msg, float64(box.Max.X-16)-g.width(msg, 14), float64(box.Max.Y-41), 14, c)
		}
	}
	verb := "사기"
	if v.sell {
		verb = "팔기"
	}
	if picked != nil && trade != nil {
		verb = fmt.Sprintf("%d개 %s", v.n, verb)
	}
	shopRole := "item"
	if v.sell {
		shopRole = "wait"
	}
	g.overlayActs = append(g.overlayActs, action{label: verb, main: true, click: trade, role: shopRole})
}

// shopGainStrip shows, for equipment on the buy tab, the officers whose stats would rise by wearing it,
// or for a learn_trait manual, the officers who can learn its trait.
func (g *Game) shopGainStrip(dst *ebiten.Image, o core.Observation, item string, r image.Rectangle) {
	if it, ok := g.S.Data.Items[item]; ok && it.Effect == content.ItemLearnTrait {
		var eligible []core.Character
		for _, c := range g.roster(o) {
			if g.S.Engine.CanLearnTraitOfficer(item, c.ID) {
				eligible = append(eligible, c)
			}
		}
		if len(eligible) == 0 {
			g.label(dst, "사용 가능한 동료가 없습니다.", float64(r.Min.X+4), float64(r.Min.Y+gainH/2-10), 13, muted)
			return
		}
		g.label(dst, "사용 가능 동료", float64(r.Min.X+4), float64(r.Min.Y+2), 13, muted)
		const face, step = 40, 128
		x, y := r.Min.X+8, r.Min.Y+20
		for i, c := range eligible {
			if x+step > r.Max.X {
				g.label(dst, fmt.Sprintf("외 %d명", len(eligible)-i), float64(x), float64(y+12), 13, muted)
				return
			}
			g.portrait(dst, c.ID, "", float64(x), float64(y), face)
			recommendationRim(dst, image.Rect(x-3, y-3, x+face+3, y+face+3))
			g.label(dst, g.name(c.ID), float64(x+face+8), float64(y+4), 14, ink)
			g.label(dst, g.className(c.Class), float64(x+face+8), float64(y+24), 13, guideYellow[1])
			x += step
		}
		return
	}
	if _, ok := g.S.Data.Equipment[item]; !ok || g.S.Settings.NoGearGuide {
		return
	}
	ups := g.shopAdvice(o, item)
	if len(ups) == 0 {
		g.label(dst, "사면 능력이 오르는 동료가 없습니다.", float64(r.Min.X+4), float64(r.Min.Y+gainH/2-10), 13, muted)
		return
	}
	g.label(dst, "사면 오르는 동료", float64(r.Min.X+4), float64(r.Min.Y+2), 13, muted)
	const face, step = 40, 128
	x, y := r.Min.X+8, r.Min.Y+20
	for i, up := range ups {
		if x+step > r.Max.X {
			g.label(dst, fmt.Sprintf("외 %d명", len(ups)-i), float64(x), float64(y+12), 13, muted)
			return
		}
		g.portrait(dst, up.Actor, "", float64(x), float64(y), face)
		recommendationRim(dst, image.Rect(x-3, y-3, x+face+3, y+face+3))
		g.label(dst, g.name(up.Actor), float64(x+face+8), float64(y+4), 14, ink)
		g.label(dst, g.equipmentReason(up), float64(x+face+8), float64(y+24), 13, guideYellow[1])
		x += step
	}
}

// shopUpgradeBody draws the blacksmith's 장비 강화 tab: upgradeable worn/warehouse gear, trait diff preview, and confirm.
func (g *Game) shopUpgradeBody(dst *ebiten.Image, o core.Observation, v *shopView, left, right, y, h int) {
	rows := g.smithRows(o)
	at := slices.IndexFunc(rows, func(r smithRow) bool { return r.key == v.pick })
	var picked *smithRow
	if at >= 0 {
		r := rows[at]
		picked = &r
	} else if len(rows) > 0 {
		v.pick = rows[0].key
		r := rows[0]
		picked = &r
	} else {
		v.pick = ""
	}
	cols := []column[smithRow]{
		{key: "name", label: "장비", w: 240, text: true, left: true, pad: 34,
			get: func(r *smithRow) (string, float64) { return g.itemName(r.item), 0 },
			after: func(dst *ebiten.Image, r *smithRow, cell image.Rectangle) {
				g.itemIconByID(dst, r.item, float64(cell.Min.X+4), float64(cell.Min.Y+(cell.Dy()-24)/2), .68, false)
				if done, total := g.equipUpgradeProgress(r.item); total > 0 {
					nx := float64(cell.Min.X+34) + g.width(g.itemName(r.item), 15) + 6
					drawEquipPips(dst, nx, float64(cell.Min.Y+cell.Dy()/2), done, total)
				}
			}},
		{key: "holder", label: "소지", w: 130, text: true,
			get: func(r *smithRow) (string, float64) {
				if r.actor != "" {
					return g.name(r.actor) + " 착용", 0
				}
				return "창고", 0
			}},
		{key: "trait", label: "강화 특성", w: 210, text: true,
			get: func(r *smithRow) (string, float64) {
				nextEq := g.S.Data.Equipment[r.to]
				if len(nextEq.Traits) > 0 {
					tid := nextEq.Traits[0]
					st := g.S.Data.TraitStage(tid)
					if st > 0 {
						return fmt.Sprintf("%s %d단계", g.traitName(tid), st), 0
					}
					return g.traitName(tid), 0
				}
				return "—", 0
			}},
		{key: "price", label: "비용", w: 120,
			get: func(r *smithRow) (string, float64) { return fmt.Sprintf("%d원", r.cost), float64(r.cost) }},
	}
	drawTable(g, dst, &v.list, table[smithRow]{
		cols: cols, rowH: 36, headH: 32, size: 15, center: true,
		empty:    "강화할 수 있는 장비가 없습니다.",
		dim:      func(r *smithRow) bool { return !r.ok },
		selected: func(r *smithRow) bool { return r.key == v.pick },
		pick:     func(r *smithRow) { v.pick = r.key },
	}, rows, image.Rect(left, y+118, right, y+h-272))

	box := image.Rect(left, y+h-264, right, y+h-72)
	rect(dst, float32(box.Min.X), float32(box.Min.Y), float32(box.Dx()), float32(box.Dy()), color.NRGBA{R: 255, G: 240, B: 210, A: 12})
	var doUpgrade func()
	if picked == nil {
		g.label(dst, "강화 가능한 특성을 가진 장비를 가져오면 다음 단계로 강화할 수 있습니다.", float64(box.Min.X+16), float64(box.Min.Y+16), 14, muted)
	} else {
		bx, by := box.Min.X+16, box.Min.Y+14
		curEq := g.S.Data.Equipment[picked.item]
		nextEq := g.S.Data.Equipment[picked.to]
		g.itemIconByID(dst, picked.item, float64(bx+3), float64(by+3), .75, false)
		tx := float64(bx + 40)
		g.label(dst, curEq.Name, tx, float64(by+2), 19, ink)
		tx += g.width(curEq.Name, 19) + 6
		if done, total := g.equipUpgradeProgress(picked.item); total > 0 {
			drawEquipPips(dst, tx, float64(by+15), done, total)
			tx += equipPipsWidth(total) + 6
		}
		tx += 4
		drawRightArrow(dst, float32(tx), float32(by+15), 14, 10, gold)
		tx += 24
		g.label(dst, nextEq.Name, tx, float64(by+2), 19, gold)
		if done, total := g.equipUpgradeProgress(picked.to); total > 0 {
			drawEquipPips(dst, tx+g.width(nextEq.Name, 19)+6, float64(by+15), done, total)
		}
		costStr := fmt.Sprintf("강화비 %d원", picked.cost)
		g.label(dst, costStr, float64(box.Max.X-16)-g.width(costStr, 14), float64(by+6), 14, ink)

		desc := nextEq.Desc
		wrapped := wrapWidth(desc, g.face(14), float64(box.Dx()-32))
		g.label(dst, wrapped, float64(bx), float64(by+40), 14, ink)

		cx, cy := float64(bx), float64(by+44)+float64(strings.Count(wrapped, "\n")+1)*21
		for _, c := range itemChips(curEq.Traits, nil, nil) {
			chip := c
			cx = g.chip(dst, c, cx, cy, func() { v.info = chip }) + 10
		}
		if len(curEq.Traits) > 0 && len(nextEq.Traits) > 0 {
			drawRightArrow(dst, float32(cx), float32(cy+traitIconSize/2), 12, 9, gold)
			cx += 22
		}
		for _, c := range itemChips(nextEq.Traits, nil, nil) {
			chip := c
			cx = g.chip(dst, c, cx, cy, func() { v.info = chip }) + 10
		}

		after := o.Money - picked.cost
		msg, col := fmt.Sprintf("강화비 %d원   돈 %d → %d", picked.cost, o.Money, after), color.Color(ink)
		if !picked.ok {
			msg, col = fmt.Sprintf("돈이 %d원 모자랍니다", picked.cost-o.Money), bad
		} else {
			p := *picked
			question := fmt.Sprintf("%s을(를) %s(으)로 강화하시겠습니까?\n소지금 %d원 → %d원", curEq.Name, nextEq.Name, o.Money, after)
			doUpgrade = func() {
				g.askWith(question, "강화", "그만두기", func() {
					g.request(session.Request{
						Op:      "command",
						Command: core.Command{Kind: "upgrade_equip", Target: g.shopFrom, Actor: p.actor, Item: p.item, Slot: p.slot},
					})
					g.sfx("shop-buy")
					v.pick = ""
				})
			}
		}
		g.label(dst, msg, float64(box.Max.X-16)-g.width(msg, 14), float64(box.Max.Y-40), 14, col)
	}
	g.overlayActs = append(g.overlayActs, action{label: "강화하기", main: true, click: doUpgrade, role: "item"})
}

// itemDesc is what a thing does, equipment or item.
func (g *Game) itemDesc(id string) string {
	if eq, ok := g.S.Data.Equipment[id]; ok {
		return eq.Desc
	}
	return g.S.Data.Items[id].Desc
}

// updateShopList scrolls the shop's table by the wheel.
func (g *Game) updateShopList() bool {
	if g.overlay() != "shop" {
		return false
	}
	if _, wheel := ebiten.Wheel(); wheel != 0 {
		g.shopView.list.top -= int(wheel)
		return true
	}
	return false
}
