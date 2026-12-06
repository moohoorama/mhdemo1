package core

import "srpg/internal/content"

// DefaultFogVision is the ally vision radius in cells during fog when a stage does not specify FogVision.
const DefaultFogVision = 3

// WeatherName returns the Korean display name for a weather code.
func WeatherName(w string) string {
	switch w {
	case "rain":
		return "비"
	case "wind":
		return "강풍"
	case "fog":
		return "안개"
	case "snow":
		return "눈"
	default:
		return ""
	}
}

// WeatherDesc returns a concise Korean summary of the weather's battlefield effects for HUD / sortie / objective UI.
func WeatherDesc(w string) string {
	switch w {
	case "rain":
		return "화계 피해 −30% · 수계 피해 +30% · 바닥 불꽃 지속시간 절반"
	case "wind":
		return "화계 피해 +30% · 매 턴 50% 불꽃 확산 · 원거리 명중 −15%"
	case "fog":
		return "아군 3칸 이내만 시야 확보 · 안개 속 적 조우 시 혼란"
	case "snow":
		return "전 병종 이동력 −1 · 수계 피해 +15%"
	default:
		return ""
	}
}

// weather returns the active battlefield weather, falling back to the stage's default Weather.
func (e *Engine) weather() string {
	if e.state.Weather != "" {
		return e.state.Weather
	}
	if e.state.Stage >= 0 && e.state.Stage < len(e.data.Stages) {
		return e.data.Stages[e.state.Stage].Weather
	}
	return ""
}

// fogVision returns the active ally vision radius in fog (defaults to DefaultFogVision = 3).
func (e *Engine) fogVision() int {
	if e.state.FogVision > 0 {
		return e.state.FogVision
	}
	if e.state.Stage >= 0 && e.state.Stage < len(e.data.Stages) && e.data.Stages[e.state.Stage].FogVision > 0 {
		return e.data.Stages[e.state.Stage].FogVision
	}
	return DefaultFogVision
}

// fogVisible reports whether cell (x, y) is within allied vision in fog.
// An ally that has moved but not yet finalized its action (wait/attack/skill/item) still projects
// vision from MovedFrom so uncommitted moves cannot scout the fog for free.
func (e *Engine) fogVisible(x, y int) bool {
	if e.weather() != "fog" {
		return true
	}
	r := e.fogVision()
	for _, h := range e.unitIDs {
		u := e.units.Get(h)
		if u.HP <= 0 || u.Faction != "ally" {
			continue
		}
		vx, vy := u.X, u.Y
		if u.Moved && !u.Done && u.MovedFrom != nil {
			vx, vy = u.MovedFrom.X, u.MovedFrom.Y
		}
		if dist(x, y, vx, vy) <= r {
			return true
		}
	}
	return false
}

// unitHidden reports whether u is an enemy currently hidden from the player by fog.
func (e *Engine) unitHidden(u *Unit) bool {
	if u == nil || u.HP <= 0 || u.Faction == "ally" {
		return false
	}
	return e.weather() == "fog" && !e.fogVisible(u.X, u.Y)
}

// weatherSpellMod returns the additive damage coefficient bonus/penalty for a magic spell's element.
func (e *Engine) weatherSpellMod(element string) float64 {
	switch e.weather() {
	case "rain":
		switch element {
		case "fire":
			return -0.30
		case "water":
			return 0.30
		}
	case "wind":
		if element == "fire" {
			return 0.30
		}
	case "snow":
		if element == "water" {
			return 0.15
		}
	}
	return 0
}

// weatherSpreadFire spreads each burning cell (ember "e" or flame "F") 1 tile downwind (SE -> NW)
// with a 50% chance per round during wind. Uses a snapshot of currently burning tiles so fire spreads
// at most one step per round.
func (e *Engine) weatherSpreadFire() {
	if e.weather() != "wind" || e.state.Stage < 0 || e.state.Stage >= len(e.data.Stages) {
		return
	}
	stage := e.data.Stages[e.state.Stage]
	type src struct {
		x, y  int
		state string
		turns int
	}
	// Collect burning cells from both TileStates and base map cells
	burning := map[content.Point]src{}
	for _, ts := range e.state.TileStates {
		if ts.State == "e" || ts.State == "F" {
			burning[content.Point{X: ts.X, Y: ts.Y}] = src{x: ts.X, y: ts.Y, state: ts.State, turns: ts.Turns}
		}
	}
	for y := 0; y < stage.Height; y++ {
		for x := 0; x < stage.Width; x++ {
			st := string(e.Cell(x, y).State)
			if st == "e" || st == "F" {
				p := content.Point{X: x, Y: y}
				if _, ok := burning[p]; !ok {
					burning[p] = src{x: x, y: y, state: st, turns: 0}
				}
			}
		}
	}
	if len(burning) == 0 {
		return
	}
	// Deterministic order (row-major) so RNG consumption is stable
	var list []src
	for y := 0; y < stage.Height; y++ {
		for x := 0; x < stage.Width; x++ {
			if s, ok := burning[content.Point{X: x, Y: y}]; ok {
				list = append(list, s)
			}
		}
	}
	// Downwind directions for SE -> NW wind: west (x-1, y) and north (x, y-1)
	dirs := [2]content.Point{{X: -1, Y: 0}, {X: 0, Y: -1}}
	for _, b := range list {
		if e.rand(2) != 0 { // 50% chance to spread
			continue
		}
		var cands []content.Point
		for _, d := range dirs {
			nx, ny := b.x+d.X, b.y+d.Y
			if nx < 0 || ny < 0 || nx >= stage.Width || ny >= stage.Height {
				continue
			}
			if _, already := burning[content.Point{X: nx, Y: ny}]; already {
				continue
			}
			cell := e.Cell(nx, ny)
			if cell.State == 'e' || cell.State == 'F' || cell.State == 's' {
				continue
			}
			// Check whether the ground accepts this fire state (skip water, wall, gate, cliff, bridge)
			sv := e.data.States[b.state]
			if sv.Grounds != "" && !containsByte(sv.Grounds, cell.Ground) {
				continue
			}
			if cell.Ground == 'w' || cell.Ground == 'c' || cell.Ground == 'm' || cell.Ground == 'h' || cell.Structure == 'b' {
				continue
			}
			cands = append(cands, content.Point{X: nx, Y: ny})
		}
		if len(cands) == 0 {
			continue
		}
		pick := cands[0]
		if len(cands) > 1 {
			pick = cands[e.rand(len(cands))]
		}
		turns := b.turns
		if turns <= 0 {
			turns = 3
		}
		e.setState(stage, pick.X, pick.Y, b.state, turns)
		e.emit("mark", "", b.state, 0)
		if len(e.events) > 0 {
			e.events[len(e.events)-1].Path = []content.Point{pick}
		}
		burning[pick] = src{x: pick.X, y: pick.Y, state: b.state, turns: turns}
	}
}

func containsByte(s string, b byte) bool {
	for i := 0; i < len(s); i++ {
		if s[i] == b {
			return true
		}
	}
	return false
}
