package gui

import (
	"fmt"
	"slices"

	"srpg/internal/content"
	"srpg/internal/core"
	"srpg/internal/session"
)

func init() {
	demos["portrait-sheets"] = demoPortraitSheets
	demos["portrait-unit"] = demoPortraitUnit
}

// sheetStock jumps to waypoint node and reads on to its first walk with a few things carried, a full warehouse of gear and the
// deputy talent for every officer, for the sheet windows.
func sheetStock(d *Demo, node string) {
	g := d.g
	if r := g.request(session.Request{Op: "jump", Node: node, Seed: 1, Difficulty: "normal", Discard: true}); !r.OK {
		d.err = fmt.Errorf("jump to %s: %s", node, r.Error)
	}
	if d.err != nil {
		return
	}
	for l := g.S.View().Learners; len(l) > 0; l = g.S.View().Learners {
		g.request(session.Request{Op: "command", Command: core.Command{Kind: "learn_close", Actor: l[0].ID}})
	}
	for i := 0; i < 400 && g.S.View().Dialogue.Kind != "explore" && g.S.View().Dialogue.Kind != "battle"; i++ {
		g.command(core.Command{Kind: "next"})
	}
	d.edit(func(s *core.State) {
		items := map[string]int{content.ItemHP: 6, content.ItemMP: 3, content.ItemPromote: 1}
		for _, id := range sorted(g.S.Data.Items) {
			if it := g.S.Data.Items[id]; items[it.Effect] > 0 && (it.Price > 0 || it.Effect == content.ItemPromote) {
				s.Inventory[id] += items[it.Effect]
				items[it.Effect] = 0
			}
		}
		for _, id := range sorted(g.S.Data.Equipment) {
			s.Warehouse[id]++
		}
		for i := range s.Characters {
			c := &s.Characters[i]
			if g.S.Data.Characters[c.Def].Playable && !slices.Contains(c.Learned, "deputy_appoint") {
				c.Learned = append(c.Learned, "deputy_appoint")
			}
			c.Points = max(900, g.S.Data.Rules.LearnCost) // enough for one trait, so 특성 shows its 배우기 button
		}
	})
}

// demoPortraitSheets walks the sheet windows on a phone held upright, on an explore node with the officers of the
// story so far (-node, default c12-start): the officers' list (frame 30), one officer on 열전 (60), 특성 (90), 장비 (120)
// and 부관 (150), back to the list (180), the table (210, 225, 237 and 243), the belongings (270) with a weapon picked (290), the seal's picker (305) with an officer picked (315),
// the equipment window (340) on the armor picker (370) with a piece picked (400) and a trait of it described (430),
// and the deputy window (460) with a candidate picked (490). Run it with -size 1080x2400 -uiscale 130.
func demoPortraitSheets(d *Demo) error {
	g := d.g
	node := d.node
	if node == "" {
		node = "c12-start"
	}
	if sheetStock(d, node); d.err != nil {
		return d.err
	}
	cursorPos = func() (int, int) { return -1000, -1000 }
	lord := ""
	for _, c := range g.roster(g.S.View()) {
		if g.S.Data.Characters[c.Def].Lord {
			lord = c.ID
		}
	}
	d.step = func(f int) {
		p := &g.party
		g.modals = nil
		switch f {
		case 20:
			g.selected = lord
			g.openOverlay("party")
		case 50:
			g.selected, p.detail, p.tab = lord, true, 0
		case 80:
			p.tab = 1
		case 110:
			p.tab = 2
		case 140:
			p.tab = 3
		case 170:
			p.detail = false
		case 200:
			p.table = true
		case 215:
			p.view = 1
		case 230:
			p.view = 2
		case 238:
			p.view = 3
		case 245:
			p.table, p.items = false, true
		case 260:
			p.filter = "무기"
		case 290:
			for _, b := range g.belongings(g.S.View()) {
				if g.belongingKind(b.id) == "무기" {
					p.item = b.id
				}
			}
		case 300:
			for _, id := range sorted(g.S.View().Inventory) {
				if g.S.Data.Items[id].Effect == content.ItemPromote {
					g.openInsu(id)
					break
				}
			}
		case 310:
			for _, c := range g.roster(g.S.View()) {
				if len(g.insuClasses(p.insu.item, c.ID)) > 0 {
					p.insu.pick = c.ID
					break
				}
			}
		case 320:
			p.insu = insuState{}
			g.closeOverlays()
			g.selected = lord
			g.openOverlay("equipment")
		case 350:
			g.openPicker("armor")
		case 380:
			for _, id := range sorted(g.S.View().Warehouse) {
				if eq := g.S.Data.Equipment[id]; eq.Slot == "armor" && len(eq.Traits) > 0 && g.itemEffect(lord, "armor", id).err == "" {
					g.equip.pick = id
					break
				}
			}
		case 410:
			g.equip.info = equipChip{"trait", g.S.Data.Equipment[g.equip.pick].Traits[0]}
		case 440:
			g.equip.info = equipChip{}
			g.closeOverlays()
			g.selected = lord
			g.openOverlay("deputy")
		case 480:
			g.deputyPick = g.deputyFirst()
		}
	}
	return nil
}

// deputyFirst is the first candidate of the deputy window that can serve the selected officer.
func (g *Game) deputyFirst() string {
	for _, r := range g.deputyRows(g.S.View()) {
		if r.reason == "" && !r.current {
			return r.id
		}
	}
	return ""
}

// demoPortraitUnit walks a unit's detail on a phone held upright, in a battle's deployment: its four tabs (frames
// 30, 60, 90, 120), with a deputy named (150, the 전투력 tab again), then the deputy window (210) and the equipment
// window (270). Run it with -stage B10 -size 1080x2400 -uiscale 130.
func demoPortraitUnit(d *Demo) error {
	g := d.g
	if err := demoDeploySetup(d); err != nil {
		return err
	}
	d.edit(func(s *core.State) {
		for i := range s.Characters {
			if g.S.Data.Characters[s.Characters[i].Def].Playable {
				s.Characters[i].Learned = append(s.Characters[i].Learned, "deputy_appoint")
				s.Characters[i].Points = 900
			}
		}
	})
	cursorPos = func() (int, int) { return -1000, -1000 }
	o := g.S.View()
	ids, cards := o.Deployment, g.sortieCards(o)
	d.step = func(f int) {
		if len(ids) < 2 || len(cards) <= len(ids) {
			return
		}
		g.updateDeploymentPanel()
		switch f {
		case 10:
			g.selected = ids[0]
			g.openUnit(false)
		case 40:
			g.unitWin.tab = 1
		case 70:
			g.unitWin.tab = 2
		case 100:
			g.unitWin.tab = 3
		case 120:
			g.request(session.Request{Op: "command", Command: core.Command{Kind: "deputy", Actor: ids[0], Target: cards[len(ids)]}})
			g.unitWin.tab = 0
		case 150:
			g.unitWin.tab = 1
		case 180:
			g.unitWin.tab = 2
		case 210:
			g.openOverlay("deputy")
		case 240:
			g.deputyPick = g.deputyFirst()
		case 270:
			g.closeOverlay()
			g.openOverlay("equipment")
		}
	}
	return nil
}

func init() { demos["portrait-windows"] = demoPortraitWindows }

// portraitWindows are the ordinary windows demoPortraitWindows opens, one every 40 frames from frame 10; a window
// is shown 30 frames after it opens.
var portraitWindows = []string{"settings", "menu", "save", "load", "difficulty", "chronicle", "waypoints", "roster", "confirm", "learn_confirm",
	"cloud_login", "bug_report", "seed_place", "seed_adj", "seed_officer"}

// demoPortraitWindows opens each ordinary window of portraitWindows on an explore node with the story's officers (-node,
// default c12-start): frame 40 shows the first, 80 the second, and so on; the objective (frame 70+40n), a trait modal (110+40n)
// and the roster (150+40n) follow in a battle. Run it with -size 1080x2400 -uiscale 130 and -at set to the frames wanted.
func demoPortraitWindows(d *Demo) error {
	g := d.g
	node := d.node
	if node == "" {
		node = "c12-start"
	}
	if sheetStock(d, node); d.err != nil {
		return d.err
	}
	cursorPos = func() (int, int) { return -1000, -1000 }
	n := len(portraitWindows)
	d.step = func(f int) {
		if f < 10+40*n+10 {
			g.modals, g.learn = nil, nil
		}
		switch {
		case f >= 10 && (f-10)%40 == 0 && (f-10)/40 < n:
			g.closeOverlays()
			name := portraitWindows[(f-10)/40]
			g.selected = g.roster(g.S.View())[0].ID
			switch name {
			case "confirm":
				g.ask("이 장수를 정말 해임하시겠습니까? 해임하면 장비는 창고로 돌아가고 부관 자리가 비게 됩니다.", func() {})
			case "learn_confirm":
				g.askLearnConfirm(g.selected, g.roster(g.S.View())[1].ID, "siegecraft", 500, 900)
			case "cloud_login":
				g.openCloudLogin()
			case "bug_report":
				g.openBugReport()
			case "seed_place":
				g.openSeedPlace()
			case "seed_adj":
				g.openSeedAdj()
			case "seed_officer":
				g.openSeedOfficer()
			default:
				g.openOverlay(name)
			}
		case f == 10+40*n:
			g.closeOverlays()
			if err := d.battle("B10"); err != nil {
				d.err = err
			}
		case f == 10+40*n+20:
			g.modals = []*modal{{kind: "objective"}}
		case f == 10+40*n+60:
			g.modals = nil
		case f == 10+40*n+80:
			g.modals = []*modal{{kind: "trait", trait: sorted(g.S.Data.Traits)[0]}}
		case f == 10+40*n+120:
			g.modals = nil
			g.openOverlay("roster")
		}
	}
	return nil
}

func init() { demos["portrait-shop"] = demoPortraitShop }

// demoPortraitShop opens a merchant's shop on a phone held upright (-node, default c03-start, read on to its first
// walk): the buy table (frame 40), a piece picked with five of it chosen (70), the sell tab (100) and a thing picked
// there (130). Run it with -size 1080x2400 -uiscale 130.
func demoPortraitShop(d *Demo) error {
	g := d.g
	node := d.node
	if node == "" {
		node = "c03-start"
	}
	if sheetStock(d, node); d.err != nil {
		return d.err
	}
	cursorPos = func() (int, int) { return -1000, -1000 }
	d.edit(func(s *core.State) {
		s.Node, s.Spot.Area = s.Explore, "tools"
		s.Money = 30000
		for _, id := range sorted(g.S.Data.Items) {
			if g.S.Data.Items[id].Price > 0 {
				s.Inventory[id] += 12
				break
			}
		}
	})
	d.step = func(f int) {
		g.modals, g.learn = nil, nil
		v := &g.shopView
		shop := func() string { return g.S.Engine.ExploreFile().Areas[g.S.View().Spot.Area].People[g.shopFrom].Shop }
		pick := func() {
			rows := g.shopRows(g.S.View(), shop(), v.sell)
			if len(rows) > 1 {
				v.pick, v.n = rows[1].id, 1
			}
		}
		switch f {
		case 10:
			g.shopFrom = "상인"
			g.openOverlay("shop")
		case 50:
			pick()
		case 60:
			v.n = 5
		case 80:
			*v = shopView{of: v.of, sell: true}
		case 110:
			pick()
		}
	}
	return nil
}
