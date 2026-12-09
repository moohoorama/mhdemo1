package gui

func init() { demos["difficulty"] = demoDifficulty }

// demoDifficulty walks through the player-facing difficulty overlay (non-debug) and all three seed pickers:
// 10-35: difficulty (random OFF), 40-65: difficulty (random ON), 70-105: seed_place (map + layer/region),
// 110-135: seed_adj (category grid), 140-175: seed_officer (faction + role + descending name buttons).
func demoDifficulty(d *Demo) error {
	g := d.g
	g.Debug = false
	g.randMode = false
	g.randEnemies = false
	d.step = func(f int) {
		switch f {
		case 10:
			g.openOverlay("difficulty")
		case 40:
			g.randMode = true
			g.ensureRandomSeed()
		case 70:
			g.openSeedPlace()
			if len(g.S.Data.RandomSeeds.PlaceLayers) > 3 {
				g.seedPick.placeLayer = g.S.Data.RandomSeeds.PlaceLayers[3].ID
			}
			if len(g.S.Data.RandomSeeds.PlaceRegions) > 5 {
				g.seedPick.placeRegion = g.S.Data.RandomSeeds.PlaceRegions[5].ID
			}
		case 110:
			g.closeOverlays()
			g.openOverlay("difficulty")
			g.openSeedAdj()
		case 140:
			g.closeOverlays()
			g.openOverlay("difficulty")
			g.openSeedOfficer()
		}
	}
	return nil
}
