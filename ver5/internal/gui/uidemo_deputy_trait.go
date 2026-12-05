package gui

import (
	"srpg/internal/core"
)

func init() { demos["deputy_trait"] = demoDeputyTrait }

// demoDeputyTrait shows the party trait tab when the officer's deputy already holds both a non-stacking trait
// (siegecraft) and a stacking stat-increase trait (attack_increase): frame 140 picks siegecraft (deputy-blue
// dashed chip + warning note), frame 180 opens the duplicate-trait confirmation popup over it.
func demoDeputyTrait(d *Demo) error {
	d.stage = "exit:주점"
	if err := demoExplore(d); err != nil {
		return err
	}
	g, walk := d.g, d.step
	d.step = func(f int) {
		if f < 100 {
			walk(f)
			return
		}
		switch f {
		case 100:
			d.edit(func(s *core.State) {
				s.Characters = append(s.Characters,
					core.Character{
						ID: "jianyong", Def: "jianyong", Class: "catapult", Level: 47, Points: 1000,
						Deputy: "gaoshun", Equipment: map[string]string{},
						Learned: []string{"relief", "water", "deputy_appoint", "fire_arrow_art"},
					},
					core.Character{
						ID: "gaoshun", Def: "gaoshun", Class: "heavy_infantry", Level: 47,
						Equipment: map[string]string{},
						Learned:   []string{"siegecraft", "attack_increase"},
					},
				)
			})
		case 120:
			g.selected = "jianyong"
			g.party.tab = 1
			g.party.trait = "siegecraft"
			g.openOverlay("party")
		case 160:
			g.askLearnConfirm("jianyong", "gaoshun", "siegecraft", g.S.Data.Traits["siegecraft"].Cost, 1000)
		}
	}
	return nil
}
