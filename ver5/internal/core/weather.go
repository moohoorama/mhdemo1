package core

import "srpg/internal/content"

// DefaultFogVision is the ally vision radius in cells during fog when a stage does not specify FogVision.
const DefaultFogVision = 3

// NormalizeWindDir returns one of the four isometric wind directions ("E", "S", "W", "N"),
// defaulting to "E" (동풍: lower-right -> upper-left, downwind (-1, 0)).
func NormalizeWindDir(dir string) string {
	switch dir {
	case "S", "NE": // blowing from SW (lower-left) toward NE (upper-right) = 남풍
		return "S"
	case "W", "SE": // blowing from NW (upper-left) toward SE (lower-right) = 서풍
		return "W"
	case "N", "SW": // blowing from NE (upper-right) toward SW (lower-left) = 북풍
		return "N"
	default: // "E", "NW", "" -> blowing from SE (lower-right) toward NW (upper-left) = 동풍
		return "E"
	}
}

// WindDirName returns the Korean wind direction name ("동풍", "남풍", "서풍", "북풍").
func WindDirName(dir string) string {
	switch NormalizeWindDir(dir) {
	case "S":
		return "남풍"
	case "W":
		return "서풍"
	case "N":
		return "북풍"
	default:
		return "동풍"
	}
}

// WindDownwind returns the 1-cell grid step in the downwind direction:
//   - "E" (동풍, 우하→좌상): (-1, 0)
//   - "S" (남풍, 좌하→우상): (0, -1)
//   - "W" (서풍, 좌상→우하): (+1, 0)
//   - "N" (북풍, 우상→좌하): (0, +1)
func WindDownwind(dir string) content.Point {
	switch NormalizeWindDir(dir) {
	case "S":
		return content.Point{X: 0, Y: -1}
	case "W":
		return content.Point{X: 1, Y: 0}
	case "N":
		return content.Point{X: 0, Y: 1}
	default:
		return content.Point{X: -1, Y: 0}
	}
}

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

// WeatherDisplayName returns the Korean weather label including wind direction when weather is "wind".
func WeatherDisplayName(w, windDir string) string {
	if w == "wind" {
		return "강풍(" + WindDirName(windDir) + ")"
	}
	return WeatherName(w)
}

// WeatherSpellModPct returns the additive percentage modifier (e.g. +30, -30, +15, 0)
// that weather applies to magic spells of the given element ("fire", "water", "earth").
func WeatherSpellModPct(w, element string) int {
	switch w {
	case "rain":
		switch element {
		case "fire":
			return -30
		case "water":
			return 30
		}
	case "wind":
		if element == "fire" {
			return 30
		}
	case "snow":
		if element == "water" {
			return 15
		}
	}
	return 0
}

// WeatherDesc returns a concise Korean summary of the weather's battlefield effects for HUD / sortie / objective UI.
func WeatherDesc(w string) string {
	switch w {
	case "rain":
		return "화계 피해 −30% · 수계 피해 +30% · 바닥 불꽃 지속시간 절반"
	case "wind":
		return "화계 피해 +30% · 매 턴 50% 불씨 확산 · 원거리 명중 −15%"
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

// windDir returns the normalized active wind direction ("E", "S", "W", "N").
func (e *Engine) windDir() string {
	if e.state.WindDir != "" {
		return NormalizeWindDir(e.state.WindDir)
	}
	if e.state.Stage >= 0 && e.state.Stage < len(e.data.Stages) && e.data.Stages[e.state.Stage].WindDir != "" {
		return NormalizeWindDir(e.data.Stages[e.state.Stage].WindDir)
	}
	return "E"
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
	return float64(WeatherSpellModPct(e.weather(), element)) / 100.0
}

// weatherSpreadFire spreads each burning cell (ember "e" or flame "F") 1 tile downwind as an ember ("e")
// with a 50% chance per round during wind. Spreading always produces embers ("e") rather than blocking flames ("F")
// so wind cannot seal off corridors. Uses a snapshot of currently burning tiles so fire spreads at most one step per round.
func (e *Engine) weatherSpreadFire() {
	if e.weather() != "wind" || e.state.Stage < 0 || e.state.Stage >= len(e.data.Stages) {
		return
	}
	stage := e.data.Stages[e.state.Stage]
	type src struct {
		x, y  int
		turns int
	}
	// Collect burning cells from both TileStates and base map cells
	burning := map[content.Point]src{}
	for _, ts := range e.state.TileStates {
		if ts.State == "e" || ts.State == "F" {
			burning[content.Point{X: ts.X, Y: ts.Y}] = src{x: ts.X, y: ts.Y, turns: ts.Turns}
		}
	}
	for y := 0; y < stage.Height; y++ {
		for x := 0; x < stage.Width; x++ {
			st := string(e.Cell(x, y).State)
			if st == "e" || st == "F" {
				p := content.Point{X: x, Y: y}
				if _, ok := burning[p]; !ok {
					burning[p] = src{x: x, y: y, turns: 0}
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
	d := WindDownwind(e.windDir())
	emberGrounds := e.data.States["e"].Grounds
	for _, b := range list {
		if e.rand(2) != 0 { // 50% chance to spread
			continue
		}
		nx, ny := b.x+d.X, b.y+d.Y
		if nx < 0 || ny < 0 || nx >= stage.Width || ny >= stage.Height {
			continue
		}
		pick := content.Point{X: nx, Y: ny}
		if _, already := burning[pick]; already {
			continue
		}
		cell := e.Cell(nx, ny)
		if cell.State == 'e' || cell.State == 'F' || cell.State == 's' {
			continue
		}
		// Check whether the ground accepts ember state (skip water, wall, gate, cliff, bridge)
		if emberGrounds != "" && !containsByte(emberGrounds, cell.Ground) {
			continue
		}
		if cell.Ground == 'w' || cell.Ground == 'c' || cell.Ground == 'm' || cell.Ground == 'h' || cell.Structure == 'b' {
			continue
		}
		turns := b.turns
		if turns <= 0 {
			turns = 3
		}
		e.setState(stage, pick.X, pick.Y, "e", turns)
		e.emit("mark", "", "e", 0)
		if len(e.events) > 0 {
			e.events[len(e.events)-1].Path = []content.Point{pick}
		}
		burning[pick] = src{x: pick.X, y: pick.Y, turns: turns}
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
