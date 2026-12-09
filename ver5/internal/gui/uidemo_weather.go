package gui

import (
	"math"
	"strconv"
	"strings"

	"srpg/internal/content"
	"srpg/internal/core"
)

func init() {
	demos["weather"] = demoWeather
	demos["fog_vision"] = demoFogVision
}

// demoFogVision demonstrates turn-start ally reach fog masking, smooth enemy alpha fade-in/out
// at the fog boundary, and diff-based fog shroud transitions when ally reach expands/shifts.
func demoFogVision(d *Demo) error {
	if err := d.battle(d.g.S.Data.Stages[0].ID); err != nil {
		return err
	}
	g := d.g
	allyID := d.firstAlly()
	d.look(allyID)

	snap := g.S.Engine.Snapshot()
	snap.Weather = "fog"
	e, err := core.Restore(g.S.Engine.Data(), snap)
	if err != nil {
		return err
	}
	g.S.Engine = e
	o := e.Observe()
	g.ensureField(o)
	g.sync(o)
	g.updateFogVision(o)
	g.unitsHeld = true
	g.field.SetWeather("fog")
	g.field.SetWeatherStyle(3)
	g.zoom = 1.65

	// Pick an enemy currently outside fog vision (or near the boundary) and move it across the boundary.
	var walkerID string
	var allyX int
	for _, u := range o.UnitViews {
		if u.ID == allyID {
			allyX = u.X
		} else if u.Faction != "ally" && u.HP > 0 && g.fogHiddenUnit(o, u) {
			walkerID = u.ID
		}
	}
	if walkerID == "" {
		for _, u := range o.UnitViews {
			if u.Faction != "ally" && u.HP > 0 {
				walkerID = u.ID
				break
			}
		}
	}

	var insidePt, outsidePt content.Point
	bestScore := -1 << 30
	for _, p := range g.fogVisionList {
		candOut := content.Point{X: min(o.Map.Width-1, p.X+3), Y: p.Y}
		if !g.fogHiddenCell(o, candOut.X, candOut.Y) {
			continue
		}
		// Prefer open upper-right boundary (low Y, high X) near the campfire/road so the fade is unmistakable
		score := p.X*2 - p.Y*3
		if score > bestScore {
			bestScore = score
			insidePt = p
			outsidePt = candOut
		}
	}
	if walkerID != "" {
		if v := g.vis[walkerID]; v != nil {
			v.u, v.v = float64(outsidePt.X), float64(outsidePt.Y)
			v.fogHidden = true
			v.fogFade = 1
			v.fogFadeInit = true
		}
	}

	baseCells := append([]content.Point(nil), g.fogVisionList...)
	var expandedCells []content.Point
	for _, p := range baseCells {
		if p.X >= allyX {
			expandedCells = append(expandedCells, p)
		}
	}
	for dx := 1; dx <= 3; dx++ {
		for dy := -2; dy <= 2; dy++ {
			nx, ny := insidePt.X+dx, insidePt.Y+dy
			if nx >= 0 && ny >= 0 && nx < o.Map.Width && ny < o.Map.Height {
				expandedCells = append(expandedCells, content.Point{X: nx, Y: ny})
			}
		}
	}

	d.step = func(frame int) {
		g.field.SetWeather("fog")
		g.field.SetWeatherStyle(3)
		// 1. Frames 40..95: enemy walks from fog into ally reach (smooth alpha fade-in)
		// 2. Frames 110..155: enemy retreats back into fog (smooth alpha fade-out)
		// 3. Frame 165+: turn advances / vision shifts right (smooth diff-based fog clearing & rolling back)
		if walkerID != "" {
			if v := g.vis[walkerID]; v != nil {
				switch {
				case frame >= 40 && frame <= 95:
					if frame == 40 {
						v.play("walk")
					}
					v.face(float64(insidePt.X), float64(insidePt.Y))
					k := float64(frame-40) / 55.0
					v.u = float64(outsidePt.X) + float64(insidePt.X-outsidePt.X)*k
					v.v = float64(outsidePt.Y) + float64(insidePt.Y-outsidePt.Y)*k
				case frame >= 110 && frame <= 155:
					if frame == 110 {
						v.play("walk")
					}
					v.face(float64(outsidePt.X), float64(outsidePt.Y))
					k := float64(frame-110) / 45.0
					v.u = float64(insidePt.X) + float64(outsidePt.X-insidePt.X)*k
					v.v = float64(insidePt.Y) + float64(outsidePt.Y-insidePt.Y)*k
				default:
					if v.anim == "walk" {
						v.play("idle")
					}
				}
			}
		}
		if frame == 165 {
			set := make(map[content.Point]bool, len(expandedCells))
			for _, p := range expandedCells {
				set[p] = true
			}
			g.fogVisionCells = set
			g.fogVisionList = expandedCells
		}
	}
	return nil
}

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
