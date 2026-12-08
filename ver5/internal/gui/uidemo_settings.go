package gui

import "srpg/internal/session"

func init() {
	demos["settings"] = demoSettings
	demos["settings_difficulty"] = demoSettingsDifficulty
}

// demoSettings opens the settings window over the start screen.
func demoSettings(d *Demo) error {
	d.g.openOverlay("settings")
	return nil
}

// demoSettingsDifficulty captures the settings window during exploration (difficulty changeable)
// and during battle (difficulty locked).
func demoSettingsDifficulty(d *Demo) error {
	g := d.g
	exploreNode := ""
	for _, n := range g.S.Data.Nodes {
		if n.Kind == "explore" {
			exploreNode = n.ID
			break
		}
	}
	d.step = func(f int) {
		switch f {
		case 1:
			g.request(session.Request{Op: "jump", Node: exploreNode, Seed: 1, Difficulty: "normal", Discard: true})
			g.openOverlay("settings")
		case 40:
			g.closeOverlays()
			if err := d.battle(d.stage); err != nil {
				d.err = err
			}
			g.openOverlay("settings")
		}
	}
	return nil
}
