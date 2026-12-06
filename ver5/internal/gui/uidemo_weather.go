package gui

import (
	"math"

	"srpg/internal/core"
)

func init() { demos["weather"] = demoWeather }

// demoWeather previews the four battlefield weather overlays ("rain", "wind", "fog", "snow")
// selected via -stage <kind> (default "rain") on the first battle stage.
func demoWeather(d *Demo) error {
	kind := d.stage
	switch kind {
	case "rain", "wind", "fog", "snow":
	default:
		kind = "rain"
	}
	if err := d.battle(d.g.S.Data.Stages[0].ID); err != nil {
		return err
	}
	g := d.g
	ally := d.firstAlly()
	d.look(ally)

	// Place a small patch of embers & flames so we can see weather interacting with battlefield fire too
	snap := g.S.Engine.Snapshot()
	var ax, ay int
	for _, u := range snap.Units {
		if u.ID == ally {
			ax, ay = u.X, u.Y
		}
	}
	stage := g.S.Engine.Data().Stages[snap.Stage]
	light := func(x, y int, st string) {
		if x >= 0 && y >= 0 && x < stage.Width && y < stage.Height {
			snap.TileStates = append(snap.TileStates, core.TileState{X: x, Y: y, State: st})
		}
	}
	light(ax+2, ay, "e")
	light(ax+3, ay, "e")
	light(ax+4, ay-1, "F")
	light(ax+4, ay, "F")
	e, err := core.Restore(g.S.Engine.Data(), snap)
	if err != nil {
		return err
	}
	g.S.Engine = e
	obs := e.Observe()
	g.ensureField(obs)

	// For snow preview, enable snow scenery AND snowy grass palette (clear m.Grass so snowGrass applies)
	if kind == "snow" && g.field != nil && g.field.Map != nil {
		art := *g.field.Map
		art.Snow = 1
		art.Grass = &snowGrass
		g.field.dispose()
		g.field = NewField(g.assets, &art)
	}
	g.sync(obs)
	g.field.SetWeather(kind)
	g.zoom = 1.6

	// For fog preview, visually hide enemies beyond 3 Manhattan tiles of every ally
	if kind == "fog" {
		d.step = func(frame int) {
			var allies [][2]float64
			for _, u := range g.vis {
				if u.ally && !u.gone {
					allies = append(allies, [2]float64{u.u, u.v})
				}
			}
			for _, u := range g.vis {
				if u.ally || u.gone {
					continue
				}
				near := false
				for _, a := range allies {
					if math.Abs(u.u-a[0])+math.Abs(u.v-a[1]) <= 3.0 {
						near = true
						break
					}
				}
				u.gone = !near
			}
		}
	}
	return nil
}
