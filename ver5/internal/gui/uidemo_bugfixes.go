package gui

import (
	"strings"

	"srpg/internal/content"
	"srpg/internal/core"
)

func init() {
	demos["shop-stages"] = demoShopStages
	demos["battle-deputy"] = demoBattleDeputy
}

// demoShopStages opens the tools shop with a multi-stage trait manual/equipment picked so #22 can be compared:
//   - frame 75: Option A (inline stage breakdown inside the shop detail box)
//   - frame 95: Option B (clean detail box + multi-stage chipWindow popup opened on tap)
func demoShopStages(d *Demo) error {
	if !strings.Contains(d.stage, ":") {
		d.stage = "start:c01-walk"
	}
	if err := demoExplore(d); err != nil {
		return err
	}
	g, walk, open := d.g, d.step, 0
	var stagedItem, stagedTrait string
	d.step = func(f int) {
		if open == 0 {
			if g.S.Engine.ExploreFile() == nil || f < 60 {
				walk(f)
				return
			}
			open = f
			// Pick the first learn_trait shop item whose trait has 2+ stages without naming any bundle ID.
			for _, id := range sorted(g.S.Data.Items) {
				it := g.S.Data.Items[id]
				if it.Effect == content.ItemLearnTrait && it.Trait != "" && len(g.S.Data.TraitFamily(it.Trait)) >= 2 {
					stagedItem, stagedTrait = id, it.Trait
					break
				}
			}
			// Find a shopkeeper in the explore file
			ex := g.S.Engine.ExploreFile()
			var areaKey, keeper string
			for ak, ar := range ex.Areas {
				for pk, pe := range ar.People {
					if pe.Shop != "" {
						areaKey, keeper = ak, pk
						break
					}
				}
				if keeper != "" {
					break
				}
			}
			d.edit(func(s *core.State) {
				s.Node, s.Spot.Area = s.Explore, areaKey
				s.Money = 20000
				if stagedItem != "" {
					s.Inventory[stagedItem] = 1
				}
			})
			if keeper != "" {
				g.shopFrom = keeper
				if shop := ex.Areas[areaKey].People[keeper].Shop; shop != "" && stagedItem != "" {
					sh := g.S.Data.Shops[shop]
					sh.Items = append([]string{stagedItem}, sh.Items...)
					g.S.Data.Shops[shop] = sh
				}
				g.openOverlay("shop")
			}
		}
		switch f - open {
		case 10:
			if stagedItem != "" {
				g.shopView.pick = stagedItem
				g.shopView.n = 1
				g.shopView.info = equipChip{}
			}
		case 25:
			if stagedItem != "" {
				g.shopView.pick = stagedItem
				g.shopView.n = 1
				g.shopView.info = equipChip{"manual", stagedTrait}
			}
		}
	}
	return nil
}

// demoBattleDeputy starts a battle with a deputy attached to the first eligible officer, then opens:
//   - frame 20: selected unit detail in the battle HUD (portrait compact 50% card / landscape right HUD)
//   - frame 45: fullscreen portrait unit detail overlay (showing the aligned deputy bar in full detail)
func demoBattleDeputy(d *Demo) error {
	if err := d.battle(d.stage); err != nil {
		return err
	}
	g := d.g
	snap := g.S.Engine.Snapshot()
	// Find an eligible lead & deputy pair that passes core.Restore validation (non-lord, different characters, lead has deputy_appoint).
	var leadID, depID string
	for _, u := range snap.Units {
		if u.Faction != "ally" || u.AI || u.HP <= 0 {
			continue
		}
		// Give the lead a Tier-1+ class if needed so deputy_appoint is valid, or pick one that already can deputize.
		leadID = u.ID
		break
	}
	// Try assigning the first non-lord, non-deployed character (or remove a non-lord unit from field).
	for i := len(snap.Units) - 1; i >= 0; i-- {
		u := snap.Units[i]
		if u.Faction == "ally" && !u.AI && u.ID != leadID && !g.S.Data.Characters[u.Character].Lord {
			depID = u.Character
			snap.Units = append(snap.Units[:i], snap.Units[i+1:]...)
			break
		}
	}
	if leadID != "" && depID != "" {
		// Remove depID from Deployment too so it's legally off-field as a deputy.
		out := snap.Deployment[:0]
		for _, id := range snap.Deployment {
			if id != depID {
				out = append(out, id)
			}
		}
		snap.Deployment = out
		for i := range snap.Characters {
			if snap.Characters[i].ID == leadID {
				if cl := g.S.Data.Classes[snap.Characters[i].Class]; cl.Tier < 1 && len(cl.Promotes) > 0 {
					snap.Characters[i].Class = cl.Promotes[0]
					if minLv := g.S.Data.Rules.PromoteLevels[0]; snap.Characters[i].Level < minLv {
						snap.Characters[i].Level = minLv
					}
				}
				snap.Characters[i].Learned = append(snap.Characters[i].Learned, "deputy_appoint")
				snap.Characters[i].Deputy = depID
			} else if snap.Characters[i].ID == depID {
				snap.Characters[i].Equipment = map[string]string{}
			}
		}
		var err error
		if g.S.Engine, err = core.Restore(g.S.Data, snap); err != nil {
			return err
		}
		g.sync(g.S.View())
	}
	d.step = func(f int) {
		switch f {
		case 10:
			if u := g.unitView(g.S.View(), leadID); u != nil {
				g.mapClick(u.X, u.Y)
				g.ord.stage = "menu"
			}
		case 35:
			if portrait {
				g.layers.infoUnit = leadID
			}
		}
	}
	return nil
}
