package gui

import (
	"srpg/internal/core"
)

func init() { demos["manuals"] = demoManuals }

// demoManuals captures the Xuzhou (하비) shop with trait manuals in full colour and a selected
// mounted-only manual (병법서·기사) showing eligible officers (frame 80), then opens the belongings
// officer picker for the same manual (frame 110).
func demoManuals(d *Demo) error {
	if d.stage == "" {
		d.stage = "start:c03-walk"
	}
	if err := demoExplore(d); err != nil {
		return err
	}
	g, walk, open := d.g, d.step, 0
	d.step = func(f int) {
		if open == 0 {
			if g.S.Engine.ExploreFile() == nil || f < 60 {
				walk(f)
				return
			}
			open = f
			d.edit(func(s *core.State) {
				s.Node, s.Spot.Area = s.Explore, "tools"
				s.Money = 30000
				s.Inventory["manual_horse_archery"] = 1
				s.Inventory["manual_foresight"] = 1
			})
			g.shopFrom = "상인"
			g.openOverlay("shop")
		}
		if f-open == 5 {
			g.shopView.pick = "manual_foresight"
			g.shopView.n = 1
		}
		if f-open == 30 {
			g.openOverlay("party")
			g.party.items = true
			g.party.item = "manual_horse_archery"
			g.openInsu("manual_horse_archery")
		}
	}
	return nil
}
