package gui

import "srpg/internal/core"

func init() {
	demos["beacon-b39v"] = func(d *Demo) error { return demoBeacon(d, "B39V", 33, 8, "", 0) }
	demos["beacon-b37v"] = func(d *Demo) error { return demoBeacon(d, "B37V", 31, 9, "L", 0) }
	demos["beacon-opt1"] = func(d *Demo) error { return demoBeacon(d, "B39V", 33, 8, "", 1) }
	demos["beacon-opt2"] = func(d *Demo) error { return demoBeacon(d, "B39V", 33, 8, "", 2) }
	demos["beacon-opt3"] = func(d *Demo) error { return demoBeacon(d, "B39V", 33, 8, "", 3) }
	demos["redcliff-props"] = func(d *Demo) error {
		if err := d.battle("B27R"); err != nil {
			return err
		}
		d.g.setZoomImmediate(2)
		d.g.camX, d.g.camY = d.g.field.Center(21, 21.5)
		return nil
	}
}

func demoBeacon(d *Demo, stage string, bx, by int, state string, style int) error {
	if err := d.battle(stage); err != nil {
		return err
	}
	g := d.g
	if state != "" {
		snap := g.S.Engine.Snapshot()
		snap.TileStates = append(snap.TileStates, core.TileState{X: bx, Y: by, State: state})
		e, err := core.Restore(g.S.Engine.Data(), snap)
		if err != nil {
			return err
		}
		g.S.Engine = e
		g.ensureField(e.Observe())
		g.sync(e.Observe())
	}
	g.setZoomImmediate(4)
	g.field.beaconStyle = style
	g.camX, g.camY = g.field.Center(float64(bx), float64(by))
	g.camY -= 18
	return nil
}
