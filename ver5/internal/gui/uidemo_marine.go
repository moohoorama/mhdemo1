package gui

import (
	"srpg/internal/content"
	"srpg/internal/core"
	"srpg/internal/mapedit"
)

func init() { demos["marine"] = demoMarine }

// demoMarine stages a close-up riverbank & water clash between Wu marines (수군)
// and heavy_infantry (중보병) + guards (근위병) on a high-level stage so Tier 1/2
// classes keep their exact sprites and front-facing combat animations are clearly visible.
func demoMarine(d *Demo) error {
	// Ensure trial stage spawns at Lv40 so heavy_infantry (Tier 1) and guards (Tier 2) keep their real sprites.
	d.g.S.Data.Rules.StageLevelBase = 40

	err := d.battleWith("B35V", func(doc *mapedit.Document) {
		data := d.g.S.Data
		if err := doc.Resize(mapedit.Rect{X: 0, Y: 0, W: 18, H: 14}); err != nil {
			panic(err)
		}
		for y := 0; y < doc.Play.H; y++ {
			for x := 0; x < doc.Play.W; x++ {
				doc.Paint(data, x, y, content.LayerStructure, content.NoLayer)
				doc.Paint(data, x, y, content.LayerState, content.NoLayer)
				g := byte('g')
				switch {
				case x >= 5 && x <= 7:
					g = 'w'
				case x == 8 || x == 9:
					g = 's'
				}
				doc.Paint(data, x, y, content.LayerGround, g)
			}
		}
		d.g.editor.level = 35
		doc.Stage.Order = 25
		doc.Stage.Boats, doc.Stage.Events, doc.Stage.Duels, doc.Stage.Sub, doc.Stage.Required, doc.Stage.Forced = true, nil, nil, nil, nil, true
		doc.Stage.Recommend, doc.Stage.Groups, doc.Stage.Areas, doc.Stage.StandIns, doc.Stage.AutoSortie, doc.Stage.Excluded, doc.Stage.Reserve = nil, nil, nil, nil, nil, nil, nil
		doc.Stage.Weather = ""
		doc.Stage.Victory = []content.Goal{{Text: "전투 시연", If: []string{"defeated:chengyuanzhi"}}}
		doc.Stage.Defeat = nil
		doc.Stage.Allies = []content.Point{
			{X: 14, Y: 12}, {X: 15, Y: 12}, {X: 16, Y: 12}, {X: 17, Y: 12},
			{X: 14, Y: 13}, {X: 15, Y: 13}, {X: 16, Y: 13}, {X: 17, Y: 13},
		}
		// Wu side on the left/water facing SE (front-facing toward camera):
		// 3 marines + 1 heavy_infantry + 1 guards in the same Wu crimson for direct visual comparison!
		doc.Stage.Enemies = []content.Spawn{
			{Character: "troop_marine", Faction: "wu", X: 7, Y: 5, Facing: "SE", Policy: "assault", Rank: "officer"},
			{Character: "troop_marine", Faction: "wu", X: 7, Y: 6, Facing: "SE", Policy: "assault", Rank: "officer"},
			{Character: "troop_marine", Faction: "wu", X: 8, Y: 7, Facing: "SE", Policy: "assault", Rank: "officer"},
			{Character: "troop_footman", Class: "heavy_infantry", Faction: "wu", X: 8, Y: 4, Facing: "SE", Policy: "assault", Rank: "officer"},
			{Character: "troop_footman", Class: "guards", Faction: "wu", X: 7, Y: 8, Facing: "SE", Policy: "assault", Rank: "officer"},
			{Character: "chengyuanzhi", Faction: "wu", X: 0, Y: 0, Facing: "SE", Policy: "hold", Rank: "boss"},
		}
		// Shu allies on the right shore/shallows facing NW: 2 heavy_infantry + 2 guards
		doc.Stage.Party = []content.Spawn{
			{Character: "troop_footman", Class: "heavy_infantry", Faction: "shu", X: 9, Y: 5, Facing: "NW", AI: true, Policy: "assault", Rank: "officer"},
			{Character: "troop_footman", Class: "guards", Faction: "shu", X: 9, Y: 6, Facing: "NW", AI: true, Policy: "assault", Rank: "officer"},
			{Character: "troop_footman", Class: "guards", Faction: "shu", X: 9, Y: 7, Facing: "NW", AI: true, Policy: "assault", Rank: "officer"},
			{Character: "troop_footman", Class: "heavy_infantry", Faction: "shu", X: 10, Y: 8, Facing: "NW", AI: true, Policy: "assault", Rank: "officer"},
		}
	})
	if err != nil {
		return err
	}
	g := d.g
	d.step = func(f int) {
		switch f {
		case 1:
			g.zoom = 2.7
			g.camX, g.camY = g.field.Center(8.2, 6.2)
		case 45:
			g.command(core.Command{Kind: "end"})
		}
		if o := g.S.View(); f > 45 && o.Phase == "battle" && !g.busy() {
			if o.Turn == "ally" {
				g.command(core.Command{Kind: "end"})
			} else {
				g.resolvePhase()
			}
		}
	}
	return nil
}
