package gui

import (
	"srpg/internal/content"
	"srpg/internal/core"
)

func init() { demos["victory"] = demoVictory }

// demoVictory plays the full end-of-battle sequence: a brief beat on the battlefield,
// the victory banner, and then the merit podium result window unfolding once the banner finishes.
func demoVictory(d *Demo) error {
	if err := d.battle(d.stage); err != nil {
		return err
	}
	d.step = func(f int) {
		if f == 30 {
			g := d.g
			snap := g.S.Engine.Snapshot()
			snap.Phase, snap.Result = "result", "victory"
			snap.Round = 5
			m := &core.Merit{
				XP:     map[string]int{},
				From:   map[string]int{},
				Spoils: map[string]int{content.Money: 500, content.Plunder: 200, "bean": 2},
			}
			xp := []int{8600, 12400, 5900, 3200, 1900}
			n := 0
			for _, u := range snap.Units {
				if u.Faction == "ally" && !u.AI {
					m.XP[u.Character] = xp[n%len(xp)]
					for _, c := range snap.Characters {
						if c.ID == u.Character {
							m.From[c.ID] = max(1, c.Level-xp[n%len(xp)]/10000)
						}
					}
					n++
				}
			}
			snap.Merit = m
			if e, err := core.Restore(g.S.Data, snap); err == nil {
				g.S.Engine = e
			}
			g.showVictory(d.stage)
		}
	}
	return nil
}
