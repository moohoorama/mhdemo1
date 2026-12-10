package ai

import (
	"slices"

	"srpg/internal/content"
	"srpg/internal/core"
)

// RouteEnemyTurns is what one enemy by the way costs a walk to a goal, in rounds: about what the player's
// units lose fighting it off on the way (measured by a since-removed simulation: half a round to most of one each).
const RouteEnemyTurns = .5

// routeThreat is an opponent and how near a way has to pass to meet it: four cells, or one for a unit
// that holds its place, which a walk past it does not wake — unless a story event of the stage may still set
// it going (wakes), when the walk is planned as if it were out already.
type routeThreat struct {
	id    string
	p     content.Point
	reach int
}

func routeThreats(o core.Observation, me *core.UnitView) []routeThreat {
	var out []routeThreat
	for _, v := range o.UnitViews {
		if v.Faction != me.Faction && v.HP > 0 {
			reach := 4
			if v.Policy == "hold" && !wakes(o.Map, v) {
				reach = 1
			}
			out = append(out, routeThreat{v.ID, content.Point{X: v.X, Y: v.Y}, reach})
		}
	}
	return out
}

// wakes reports whether an "ai" action of the stage's events may give v a policy other than hold: one naming
// v, its group or its side.
func wakes(m *content.Stage, v core.UnitView) bool {
	if m == nil {
		return false
	}
	for _, ev := range m.Events {
		for _, a := range ev.Do {
			if a.Kind != "ai" || a.Policy == "hold" {
				continue
			}
			for _, t := range a.Targets {
				if base, _, ok := content.AreaTarget(t); ok {
					t = base
				}
				if t == "" || t == v.ID || t == v.Group || t == v.Faction {
					return true
				}
			}
		}
	}
	return false
}

func (t routeThreat) near(p content.Point) bool { return abs(p.X-t.p.X)+abs(p.Y-t.p.Y) <= t.reach }

// goalRoute is how far each cell is from the goal cells along the way that costs me the fewest rounds,
// and that way from my cell: the steps over my movement, and RouteEnemyTurns for every opponent near the
// way. The ways tried are the shortest walk and walks that keep further and further from the opponents.
func goalRoute(e *core.Engine, o core.Observation, me *core.UnitView, goal []content.Point) (*walkGrid, []content.Point) {
	threats := routeThreats(o, me)
	danger := func(p content.Point) int {
		n := 0
		for _, t := range threats {
			if t.near(p) {
				n++
			}
		}
		return n
	}
	step := float64(max(1, e.Data().Classes[me.Class].Move))
	costs := newSteps(e, o, me)
	var best *walkGrid
	var bestWay []content.Point
	bestTurns := 0.0
	for _, k := range []int{0, 1, 2, 4, 8} {
		var extra func(content.Point) int
		if k > 0 {
			extra = func(p content.Point) int { return k * danger(p) }
		}
		dist := walkingFromWith(costs, o, me, goal, extra)
		way := downhill(dist, costs, extra, content.Point{X: me.X, Y: me.Y})
		if way == nil {
			return dist, nil
		}
		met := map[string]bool{}
		walked := 0
		for _, p := range way {
			walked += max(1, costs.at(p.X, p.Y))
			for _, t := range threats {
				if t.near(p) {
					met[t.id] = true
				}
			}
		}
		turns := float64(walked)/step + RouteEnemyTurns*float64(len(met))
		if best == nil || turns < bestTurns {
			best, bestWay, bestTurns = dist, way, turns
		}
	}
	return best, bestWay
}

const (
	// PlanEnemyCost is the extra walk cost for stepping onto an opponent's cell.
	PlanEnemyCost = 6
	// PlanEnemyNearCost is the extra walk cost per opponent in the 8 surrounding cells.
	PlanEnemyNearCost = 4
)

// planCost is what a planned walk pays for entering p besides the ground: an opponent's cell costs
// PlanEnemyCost (6), and each opponent in the 8 surrounding cells adds PlanEnemyNearCost (4).
// A lone opponent blocking a bridge or gate adds only a modest penalty so marchers push through instead
// of detouring across the map, while a dense group of opponents stacks cost and encourages flanking.
// Own units are walked through, as the engine lets them be.
func planCost(e *core.Engine, o core.Observation, me *core.UnitView) func(content.Point) int {
	foes := map[content.Point]bool{}
	for _, v := range o.UnitViews {
		if v.Faction != me.Faction && v.HP > 0 {
			foes[content.Point{X: v.X, Y: v.Y}] = true
		}
	}
	return func(p content.Point) int {
		cost := 0
		if foes[p] {
			cost += PlanEnemyCost
		}
		for dx := -1; dx <= 1; dx++ {
			for dy := -1; dy <= 1; dy++ {
				if dx == 0 && dy == 0 {
					continue
				}
				if foes[content.Point{X: p.X + dx, Y: p.Y + dy}] {
					cost += PlanEnemyNearCost
				}
			}
		}
		return cost
	}
}

// plan is how far each cell is from the goal cells along the walk me would plan there (the ground's costs,
// around opponents and their reach as planCost prices them), and that whole walk from me's cell.
func plan(e *core.Engine, o core.Observation, me *core.UnitView, goal []content.Point) (*walkGrid, []content.Point) {
	costs := newSteps(e, o, me)
	extra := planCost(e, o, me)
	dist := walkingFromWith(costs, o, me, goal, extra)
	return dist, downhill(dist, costs, extra, content.Point{X: me.X, Y: me.Y})
}

// farthest is the cell of way farthest along it that one of the move commands ends on: where me gets this
// turn following its whole planned walk. False when no move reaches the way.
func farthest(way []content.Point, options []core.Command) (content.Point, bool) {
	can := map[content.Point]bool{}
	for _, c := range options {
		if c.Kind == "move" {
			can[content.Point{X: c.X, Y: c.Y}] = true
		}
	}
	for i := len(way) - 1; i >= 0; i-- {
		if can[way[i]] {
			return way[i], true
		}
	}
	return content.Point{}, false
}

// downhill is the way down the field from p to a cell at 0, without p; nil when p is off the field.
// Each step picks the neighbor q minimizing enterCost(q) + dist(q), matching walkingFromWith's relaxation.
func downhill(dist *walkGrid, costs *steps, extra func(content.Point) int, p content.Point) []content.Point {
	cur, ok := dist.get(p.X, p.Y)
	if !ok {
		return nil
	}
	var way []content.Point
	for cur > 0 && len(way) < 999 {
		next, bestTotal, bestV := p, cur+1, cur
		for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			qx, qy := p.X+d[0], p.Y+d[1]
			v, ok := dist.get(qx, qy)
			if !ok {
				continue
			}
			c := costs.at(qx, qy)
			if v == 0 {
				c = 1
			}
			if c == 0 {
				continue
			}
			if extra != nil {
				c += extra(content.Point{X: qx, Y: qy})
			}
			if total := v + c; total < bestTotal || (total == bestTotal && v < bestV) {
				next, bestTotal, bestV = content.Point{X: qx, Y: qy}, total, v
			}
		}
		if next == p {
			break
		}
		p, cur = next, bestV
		way = append(way, p)
	}
	return way
}

// escort is what the others do while a unit of theirs walks to a goal: the cells of its way within two
// of its moves, to keep up with and get ahead to, and the opponents near that stretch, to clear first.
func escort(e *core.Engine, o core.Observation, leader *core.UnitView, way []content.Point) (ahead []content.Point, blockers []string) {
	n := min(len(way), 2*max(1, e.Data().Classes[leader.Class].Move))
	ahead = way[:n]
	for _, t := range routeThreats(o, leader) {
		for _, p := range ahead {
			if t.near(p) {
				blockers = append(blockers, t.id)
				break
			}
		}
	}
	return ahead, blockers
}

// beside are the cells next to the stretch a unit walks that are on the map and not kept free themselves: where
// the ones keeping up with it stand.
func beside(o core.Observation, stretch []content.Point, kept map[content.Point]bool) []content.Point {
	seen := map[content.Point]bool{}
	var out []content.Point
	for _, p := range stretch {
		for _, d := range []content.Point{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}} {
			q := content.Point{X: p.X + d.X, Y: p.Y + d.Y}
			if q.X < 0 || q.Y < 0 || q.X >= o.Map.Width || q.Y >= o.Map.Height || kept[q] || seen[q] {
				continue
			}
			seen[q] = true
			out = append(out, q)
		}
	}
	return out
}

// MovesFirst is the player's unit that should act before the others this turn, or "": one that stands, not yet
// done, on a goal cell or on the stretch ahead of another living unit of its side that has to reach one, so it
// clears the way before that unit walks.
func MovesFirst(e *core.Engine, o core.Observation) string {
	defer e.BeginReadCache()()
	if o.Phase != "battle" {
		return ""
	}
	var cells []content.Point
	var walkers []string
	for _, m := range e.GoalMarks() {
		if !m.Win || m.Pending {
			continue
		}
		cells = append(cells, m.Cells...)
		if m.Unit != "" {
			walkers = append(walkers, m.Unit)
		}
	}
	if len(cells) == 0 {
		return ""
	}
	kept := map[content.Point]bool{}
	for _, p := range cells {
		kept[p] = true
	}
	any := false
	for i := range o.UnitViews {
		w := &o.UnitViews[i]
		if !slices.Contains(walkers, w.ID) || w.Faction != "ally" || w.HP <= 0 {
			continue
		}
		any = true
		_, way := goalRoute(e, o, w, cells)
		ahead, _ := escort(e, o, w, way)
		for _, p := range ahead {
			kept[p] = true
		}
	}
	if !any {
		return ""
	}
	for _, u := range o.UnitViews {
		if slices.Contains(walkers, u.ID) || u.Faction != "ally" || u.AI || u.HP <= 0 || u.Done || !u.ActsIn(o.Turn, o.Army) {
			continue
		}
		if kept[content.Point{X: u.X, Y: u.Y}] {
			return u.ID
		}
	}
	return ""
}
