package gui

import (
	"slices"

	"srpg/internal/content"
	"srpg/internal/core"
)

func init() {
	demos["reform"] = demoReform
	demos["smith_reform"] = demoSmithReform
}

// demoReform captures the reform ruleset UI surfaces:
// - frame 15: difficulty overlay showing the 현행 / 강화안 toggle
// - frame 60: party officer trait sheet (1/2/3-stage chips with Tone icons, stage borders/dots, 1/2/3-stage card & upgrade action)
// - frame 90: equipment overlay showing 4 slots (extra_sub_slot -> 장신구2) & blacksmith 강화 button
// - frame 120: battle HUD detail traits tab (2-column chips, Tone colours + stage 2/3 borders/dots, no Prep label)
// - frame 150: battle HUD trait popup modal for a 3-stage trait
// - frame 180: battle HUD brief card hovering the tiered officer (Tone colours + stage 2/3 pill borders)
func demoReform(d *Demo) error {
	g := d.g
	rd, err := g.S.Data.ForRuleSet(content.RuleSetReform)
	if err != nil {
		return err
	}
	g.S.Data = rd
	g.Debug = true
	g.legacyMode = false
	if err := d.battle(d.stage); err != nil {
		return err
	}
	ally := d.firstAlly()
	d.look(ally)

	// Pick sample tiered traits, extra_sub_slot, and an upgradeable piece dynamically from Data.
	var fam3 []string
	var fam2 []string
	var fam1Only string
	var extraSub string
	for _, id := range sorted(rd.Traits) {
		t := rd.Traits[id]
		if t.Effects[content.FxExtraSubSlot] > 0 && extraSub == "" {
			extraSub = id
		}
		fam := rd.TraitFamily(id)
		if len(fam) == 3 && len(fam3) == 0 && len(t.ClassOnly) == 0 {
			fam3 = fam
		} else if len(fam) == 2 && len(fam2) == 0 && len(t.ClassOnly) == 0 {
			fam2 = fam
		} else if len(fam) == 1 && fam1Only == "" && t.Owner == "" && t.Tone == "attack" {
			fam1Only = id
		}
	}
	var accItems []string
	for _, id := range sorted(rd.Equipment) {
		eq := rd.Equipment[id]
		if eq.Slot == "accessory" && len(accItems) < 3 {
			accItems = append(accItems, id)
		}
	}
	// Promote first ally to a tier-2 class in their family and give them stage 1, 2, 3 traits + extra_sub_slot.
	d.edit(func(s *core.State) {
		s.RuleSet = content.RuleSetReform
		s.Money = 25000
		for _, a := range accItems {
			s.Warehouse[a]++
		}
		for i := range s.Characters {
			c := &s.Characters[i]
			if c.ID != ally {
				continue
			}
			c.Level = 40
			c.Points = 4000
			// Find a tier-2 class in this officer's promotion family
			cur := c.Class
			for range 3 {
				if next := rd.Classes[cur].Promotes; len(next) > 0 {
					cur = next[0]
				}
			}
			c.Class = cur
			// Pick an upgradeable weapon compatible with c.Class
			var upgItem string
			for _, id := range sorted(rd.Equipment) {
				eq := rd.Equipment[id]
				if eq.UpgradeTo != "" && eq.Slot == "weapon" && rd.Classes[c.Class].Weapon == eq.Type {
					upgItem = id
					break
				}
			}
			if upgItem != "" {
				s.Warehouse[upgItem]++
			}
			// Also pick one 3-stage trait from the class pool at stage 1 so it shows ▲ upgradeable
			var classStage1 string
			for _, pid := range rd.Classes[c.Class].AllPool() {
				if fam := rd.TraitFamily(pid); len(fam) >= 2 && (len(fam3) == 0 || fam[0] != fam3[0]) && (len(fam2) == 0 || fam[0] != fam2[0]) {
					classStage1 = fam[0]
					break
				}
			}
			addTrait := func(tid string) {
				if tid != "" && !slices.Contains(c.Learned, tid) {
					c.Learned = append(c.Learned, tid)
				}
			}
			for _, tid := range fam3 {
				addTrait(tid)
			}
			if len(fam2) >= 2 {
				addTrait(fam2[0])
				addTrait(fam2[1])
			}
			addTrait(classStage1)
			addTrait(fam1Only)
			addTrait(extraSub)
			if c.Equipment == nil {
				c.Equipment = map[string]string{}
			}
			if upgItem != "" {
				c.Equipment["weapon"] = upgItem
			}
			if len(accItems) >= 2 {
				c.Equipment["accessory"] = accItems[0]
				c.Equipment["accessory2"] = accItems[1]
			}
		}
	})

	var u core.UnitView
	for _, v := range g.S.View().UnitViews {
		if v.ID == ally {
			u = v
		}
	}
	at := func(cu, cv int) {
		g.hover = hoverCell{cu, cv, true}
		x, y := g.field.Center(float64(cu), float64(cv))
		sx, sy := worldToUI(g.toScreen(x, y))
		cursorPos = func() (int, int) { return int(sx), int(sy) }
	}
	d.step = func(f int) {
		switch f {
		case 10:
			g.openOverlay("difficulty")
		case 60:
			g.closeOverlays()
			g.selected = ally
			g.party.tab = 1
			g.party.table = false
			g.party.items = false
			if len(fam3) == 3 {
				g.party.trait = fam3[2]
			}
			g.openOverlay("party")
		case 95:
			g.party.tab = 2
		case 120:
			g.closeOverlays()
			g.selected = ally
			g.openOverlay("equipment")
			g.openPicker("weapon")
		case 180:
			g.closeOverlays()
			g.hudBase = "units"
			g.selected = ally
			g.detailTab = 1
			g.modals = nil
			cursorPos = func() (int, int) { return -100, -100 }
			g.hover = hoverCell{}
		case 240:
			if len(fam3) == 3 {
				g.modals = []*modal{{kind: "trait", trait: fam3[2]}}
			}
		case 275:
			// Hover the mouse over the 2단계 stage button inside traitBox to demonstrate hover preview
			r := traitBox()
			hx, hy := r.Min.X+36+92+8+46, r.Min.Y+114+19
			cursorPos = func() (int, int) { return hx, hy }
		case 310:
			g.modals = nil
			g.selected = ""
			at(u.X, u.Y)
		}
	}
	return nil
}

// demoSmithReform opens an exploration blacksmith in reform mode directly on the 장비 강화 tab
// with upgradeable worn & warehouse items so the blacksmith upgrade UI can be visually captured.
func demoSmithReform(d *Demo) error {
	g := d.g
	rd, err := g.S.Data.ForRuleSet(content.RuleSetReform)
	if err != nil {
		return err
	}
	g.S.Data = rd
	// Jump straight to the first explore node in reform mode so the blacksmith opens immediately.
	var exploreNode string
	for _, n := range rd.Nodes {
		if n.Kind == "explore" {
			exploreNode = n.ID
			break
		}
	}
	e, err := core.NewAtWith(rd, 1, exploreNode, "normal", core.Start{RuleSet: content.RuleSetReform})
	if err != nil {
		return err
	}
	g.S.Engine = e
	g.sync(e.Observe())

	// Find a blacksmith area & person dynamically from the explore file
	var smithArea, smithPerson string
	if ef := g.S.Engine.ExploreFile(); ef != nil {
		for aid, area := range ef.Areas {
			for pid, p := range area.People {
				if p.Shop != "" && rd.Shops[p.Shop].Smith {
					smithArea, smithPerson = aid, pid
					break
				}
			}
			if smithPerson != "" {
				break
			}
		}
	}
	d.edit(func(s *core.State) {
		s.RuleSet = content.RuleSetReform
		s.Node = s.Explore
		if smithArea != "" {
			s.Spot.Area = smithArea
		}
		s.Money = 12000
		added := 0
		for _, id := range sorted(rd.Equipment) {
			eq := rd.Equipment[id]
			if eq.UpgradeTo != "" && added < 5 {
				if added == 0 && len(s.Characters) > 0 && rd.Classes[s.Characters[0].Class].Weapon == eq.Type {
					if s.Characters[0].Equipment == nil {
						s.Characters[0].Equipment = map[string]string{}
					}
					s.Characters[0].Equipment["weapon"] = id
				} else {
					s.Warehouse[id]++
				}
				added++
			}
		}
	})
	d.step = func(f int) {
		if f == 5 {
			g.shopFrom = smithPerson
			g.shopView = shopView{of: smithPerson, upgrade: true, list: tableList{order: byPrice}}
			g.openOverlay("shop")
		}
	}
	return nil
}
