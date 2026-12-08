package gui

import (
	"math"
	"strconv"
	"strings"

	"srpg/internal/core"
)

func init() { demos["weather"] = demoWeather }

// demoWeather previews the four battlefield weather overlays ("rain", "wind", "fog", "snow")
// selected via -stage <kind>[:<1|2|3>] (default "rain:2") on the first battle stage,
// with a smooth camera pan so 3D weak-perspective parallax and ground-locked effects are visible.
func demoWeather(d *Demo) error {
	kind := d.stage
	style := 0
	if k, s, ok := strings.Cut(d.stage, ":"); ok {
		kind = k
		if v, err := strconv.Atoi(s); err == nil && v >= 1 && v <= 3 {
			style = v
		}
	}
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
	snap.Weather = kind
	if kind == "wind" {
		snap.WindDir = "E"
	}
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
	g.field.SetWeatherStyle(style)
	g.zoom = 1.55
	baseX, baseY := g.camX, g.camY

	d.step = func(frame int) {
		g.field.SetWeatherStyle(style)
		// Hold briefly (frames 0..29), then smoothly pan around the battlefield (frames 30..210),
		// then settle (frames 211+) so the viewer can compare static and scrolling 3D parallax.
		if frame >= 30 && frame <= 210 {
			u := float64(frame-30) / 180.0 // 0..1
			// Smoothstep envelope for ease-in / ease-out
			ang := u * math.Pi * 2.0
			env := math.Sin(u * math.Pi)
			g.camX = baseX + math.Sin(ang)*170.0*env
			g.camY = baseY + (1.0-math.Cos(ang))*55.0*env
		} else {
			g.camX, g.camY = baseX, baseY
		}

		// For fog preview, visually hide enemies beyond 3 Manhattan tiles of every ally
		if kind == "fog" {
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
