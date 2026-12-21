package core

import (
	"math"
	"sort"
	"srpg/internal/content"
)

func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }
func dist(x, y, a, b int) int         { return abs(x-a) + abs(y-b) }
func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
func sign(n int) int {
	if n < 0 {
		return -1
	}
	if n > 0 {
		return 1
	}
	return 0
}
func containsPoint(ps []content.Point, p content.Point) bool {
	for _, q := range ps {
		if q == p {
			return true
		}
	}
	return false
}

// percent scales n by a signed percentage.
func percent(n, p int) int { return n * (100 + p) / 100 }

// baseStats are the six battle stats (attack, defense, mind, agility, morale, HP) before the attack and defense
// coefficients and the temporary statuses.
func (e *Engine) baseStats(u *Unit) [6]int {
	o := e.char(u.Character)
	R := e.data.Rules
	a := e.attributes(o)
	c := e.class(o)
	b := c.Bonus
	for _, eq := range o.Equipment {
		for i, n := range e.data.Equipment[eq].Bonus {
			b[i] += n
		}
	}
	var v [6]int
	for i, at := range []float64{a[1], a[0], a[2], a[3], a[4], a[5]} {
		k := 1
		if i == 5 {
			k = c.HPFactor
		}
		v[i] = int(math.Floor(float64(k*(o.Level+R.StatLevelBase)) * (R.StatNumerator/(R.StatDenominator-at) + b[i])))
	}
	v[5] = int(float64(v[5]) * (1 + e.fx(u, content.FxHPScale)))
	attack, defense, mind := v[0], v[1], v[2]
	if e.has(u, content.FxBlendBonus) {
		v[0] += max(0, (mind-attack)/2)
		v[2] += max(0, (attack-mind)/2)
	}
	if e.has(u, content.FxDefenseMindBalance) {
		v[1] += max(0, (mind-defense)/2)
		v[2] = max(v[2], mind+(defense-mind)/2)
	}
	if e.has(u, content.FxCastleBalanceAvg) && e.state.Stage >= 0 && e.CellProps(u.X, u.Y).Castle {
		v[1] += max(0, (v[2]-v[1])/2)
		v[2] = max(v[2], v[2]+(v[1]-v[2])/2)
	}
	if e.has(u, content.FxCastleDefenseMind) && e.state.Stage >= 0 && e.CellProps(u.X, u.Y).Castle {
		hi := max(v[1], v[2])
		v[1], v[2] = hi, hi
	}
	return v
}

// statNames are the five battle stats a coefficient multiplies, in the order of Stats.
var statNames = [5]string{"attack", "defense", "mind", "agility", "morale"}

// floorDown is the last rounding down of a sum of coefficients: a hair of slack keeps a product binary fractions
// leave just under a whole number (660 × 0.7) on it.
func floorDown(x float64) int { return int(math.Floor(x + 1e-9)) }

// coefficients are what the five battle stats are multiplied by: 1 plus every raise and fall of that stat, added
// together (its increase traits, buffs and debuffs, the spell points held, and for attack and defense who stands
// around, the walk, low HP and 진지고수), so that none multiplies another.
func (e *Engine) coefficients(u *Unit, maxHP, maxMP int) (k [5]float64) {
	p := float64(min(max(u.MP, 0), maxMP)) // spell points past the max count as the max
	for i, stat := range statNames {
		k[i] = 1 + e.fx(u, content.FxStatIncrease+stat) + float64(u.Status[stat].Value)/100 + e.fx(u, content.FxMPStat+stat)*p
	}
	if u.HP > 0 { // standing on the field: who is around, how far it walked
		foes, allies := e.around(u, false), e.around(u, true)
		n := e.fx(u, content.FxOutnumbered)*float64(foes) + e.fx(u, content.FxCompanions)*float64(allies)
		if allies == 0 {
			n += e.fx(u, content.FxLone)
		}
		k[0] += n + e.fx(u, content.FxChargePower)*float64(e.walked(u))
		k[1] += n + e.fx(u, content.FxFormationDefense)*float64(allies) + e.fx(u, content.FxSurroundedDefense)*float64(foes)
	}
	if n := e.fx(u, content.FxLowHPStats); n > 0 && u.HP > 0 {
		r := float64(u.HP) / float64(max(1, maxHP))
		bonus := n * clamp((.5-r)/.49, 0, 1)
		k[0], k[1] = k[0]+bonus, k[1]+bonus
	}
	if u.HP > 0 {
		r := float64(u.HP) / float64(max(1, maxHP))
		if below := math.Max(0, .5-r); below > 0 {
			k[0] += e.fx(u, content.FxLowHPAttack) * below
			k[1] += e.fx(u, content.FxLowHPDefense) * below
		}
	}
	if s := u.Status[holdGround]; s.Turns > 0 {
		k[1] += float64(s.Value) / 100
	}
	for i := range k {
		k[i] = math.Max(0, k[i])
	}
	return k
}

func (e *Engine) stats(u *Unit) Stats {
	R := e.data.Rules
	a := e.attributes(e.char(u.Character))
	c := e.class(e.char(u.Character))
	v := e.baseStats(u)
	maxMP := int(float64(c.MPBase)+R.ManaMaxFactor*R.StatNumerator/(R.StatDenominator-a[0])) + int(e.fx(u, content.FxManaMax))
	maxMP = int(float64(maxMP) * (1 + e.fx(u, content.FxMPScale)))
	k := e.coefficients(u, v[5], maxMP)
	for i := range k {
		v[i] = max(1, floorDown(float64(v[i])*k[i]))
	}
	return Stats{v[0], v[1], v[2], v[3], v[4], v[5], maxMP,
		int(float64(c.RecoveryBase)+R.ManaRecoveryFactor*R.StatNumerator/(R.StatDenominator-a[2])) + int(e.fx(u, content.FxManaPlus))}
}

// Cell is the cell at (x, y) with the state an event put on it; beyond the map's edge it is the edge cell.
func (e *Engine) Cell(x, y int) content.Cell {
	s := e.data.Stages[e.state.Stage]
	if x < 0 || y < 0 || x >= s.Width || y >= s.Height {
		c, _ := content.ParseCell(e.data.Rules.EdgeTile)
		return c
	}
	c := s.Cell(x, y)
	for _, o := range e.state.TileStates {
		if o.X == x && o.Y == y {
			c.State = o.State[0]
		}
	}
	return c
}

// openWater reports whether the cell is water nothing bridges: nobody stands there.
func (e *Engine) openWater(x, y int) bool {
	c := e.Cell(x, y)
	return c.Structure == content.NoLayer && e.data.Grounds[string(c.Ground)].Water
}

// Boats reports whether this stage crosses water in boats.
func (e *Engine) Boats() bool { return e.data.Stages[e.state.Stage].Boats }

// CellProps is what the cell at (x, y) does besides costing steps: recovery, water, ambush, castle.
func (e *Engine) CellProps(x, y int) content.CellProps { return e.data.Props(e.Cell(x, y)) }
// effectiveCell strips harmful passable tile state penalties (embers, puddles, rubble, damaged bridge) when u
// ignores tile state effects, while keeping impassable states (flame, broken bridge) and beneficial states intact.
func (e *Engine) effectiveCell(u *Unit, c content.Cell) content.Cell {
	if c.State == content.NoLayer || !e.has(u, content.FxIgnoreTileState) {
		return c
	}
	rule, hasRule := e.data.Terrain[e.unitClass(u).Terrain].State[string(c.State)]
	if hasRule && rule.Cost != nil && *rule.Cost == 0 {
		return c // impassable states (flame, broken bridge) remain impassable
	}
	harmful := false
	if st, ok := e.data.States[string(c.State)]; ok && st.RestHP != nil && *st.RestHP < 0 {
		harmful = true
	}
	if hasRule && ((rule.Cost != nil && *rule.Cost > 1) || rule.Shift < 0) {
		harmful = true
	}
	if harmful {
		c.State = content.NoLayer
	}
	return c
}

func (e *Engine) moveCost(u *Unit, x, y int, ignoreCost bool) int {
	if s := e.data.Stages[e.state.Stage]; x < 0 || y < 0 || x >= s.Width || y >= s.Height {
		return 0
	}
	c := e.effectiveCell(u, e.Cell(x, y))
	t := e.eroded(u, c, e.data.Move(e.unitClass(u).Terrain, c, e.Boats()))
	if ignoreCost && t.Cost > 0 {
		return 1
	}
	return t.Cost
}

// eroded is t, what u pays and gets on cell c, with the mark lying there hurting u as many times over as the 침식
// on u says (rules-traits.md 침식): rubble's step over the one any cell costs, and the strength a mark takes off
// (a puddle for riders). What a mark gives, the ground under it and the embers' toll (taken at the turn start)
// stay as they are.
func (e *Engine) eroded(u *Unit, c content.Cell, t content.Terrain) content.Terrain {
	k := u.Status[erosion]
	if k.Turns <= 0 || k.Value <= 1 || !e.markCellState(c) {
		return t
	}
	if string(c.State) == e.data.Rules.CritMarks["earth"] && t.Cost > 1 {
		t.Cost = 1 + (t.Cost-1)*k.Value
	}
	if shift := e.data.Terrain[e.unitClass(u).Terrain].State[string(c.State)].Shift; shift < 0 {
		t.Factor += shift * float64(k.Value-1)
	}
	return t
}

// markCellState tells whether the cell's state is a mark critical spells leave: embers, a puddle or rubble.
func (e *Engine) markCellState(c content.Cell) bool {
	for _, m := range e.data.Rules.CritMarks {
		if string(c.State) == m {
			return true
		}
	}
	return false
}

func (e *Engine) terrain(u *Unit, x, y int) content.Terrain {
	if s := e.data.Stages[e.state.Stage]; x < 0 || y < 0 || x >= s.Width || y >= s.Height {
		return content.Terrain{} // the edge cell is only scenery: nobody enters it, even by boat
	}
	c := e.effectiveCell(u, e.Cell(x, y))
	t := e.eroded(u, c, e.data.Move(e.unitClass(u).Terrain, c, e.Boats()))
	if e.has(u, content.FxIgnoreMoveCost) && t.Cost > 0 {
		t.Cost = 1
	}
	if c.Ground == content.GroundGrass && c.Structure == content.NoLayer {
		t.Factor += e.fx(u, content.FxGrassFactor)
	}
	if k := e.fx(u, content.FxWetFactor); k > 0 && e.data.Props(c).Wet {
		t.Factor += k
	}
	if k := e.fx(u, content.FxSwimFactor); k > 0 && e.data.Grounds[string(c.Ground)].Water && c.Structure == content.NoLayer {
		t.Factor += k
	}
	if k := e.fx(u, content.FxCastleFactor); k > 0 && e.data.Props(c).Castle {
		t.Factor += k
	}
	if k, props := e.fx(u, content.FxAmbushFactor), e.data.Props(c); k > 0 && (props.Ambush || props.Highland || (c.Ground == content.GroundWasteland && c.Structure == content.NoLayer)) {
		t.Factor += k
	}
	t.Factor += e.fx(u, content.FxTerrainFactor)
	return t
}
func (e *Engine) occupied(x, y int) *Unit {
	for _, h := range e.unitIDs {
		u := e.units.Get(h)
		if u.HP > 0 && u.X == x && u.Y == y {
			return u
		}
	}
	return nil
}
func (e *Engine) zoc(u *Unit, x, y int) bool {
	playerFog := e.weather() == "fog" && u.Faction == "ally" && !u.AI
	for _, h := range e.unitIDs {
		v := e.units.Get(h)
		if v.HP > 0 && v.Faction != u.Faction && dist(x, y, v.X, v.Y) == 1 {
			if playerFog && e.unitHidden(v) {
				continue
			}
			return true
		}
	}
	return false
}
func (e *Engine) moves(u *Unit) []content.Point {
	cost, _ := e.reach(u)
	return moveDestinations(content.Point{X: u.X, Y: u.Y}, cost)
}

func moveDestinations(start content.Point, cost map[content.Point]int) []content.Point {
	out := make([]content.Point, 0, len(cost))
	for p := range cost {
		if p != start {
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Y == out[j].Y {
			return out[i].X < out[j].X
		}
		return out[i].Y < out[j].Y
	})
	return out
}

// movement is the unit's movement points this turn.
func (e *Engine) movement(u *Unit) int {
	if u.MoveLocked {
		return 0
	}
	cl := e.unitClass(u)
	move := cl.Move + u.Status["speed"].Value + int(e.fx(u, content.FxMove))
	if per := int(e.fx(u, content.FxMarch)); per > 0 { // 행군: the spell points it holds as it sets out, the max at most
		move += min(max(u.MP, 0), e.stats(u).MaxMP) / per
	}
	if e.mounted(u) {
		move += int(e.fx(u, content.FxMountMove))
	}
	if e.weather() == "snow" && move > 1 {
		move--
	}
	return move
}

// reach returns the movement cost of every cell the unit can stop on and the cell each was
// entered from. Allies can be walked through but not stopped on.
func (e *Engine) reach(u *Unit) (map[content.Point]int, map[content.Point]content.Point) {
	prev := map[content.Point]content.Point{}
	if u.MoveLocked || u.Policy == "hold" || u.Moved || u.Done || confused(u) || u.Status["root"].Turns > 0 {
		return map[content.Point]int{}, prev
	}
	st := e.data.Stages[e.state.Stage]
	w, h := st.Width, st.Height
	if u.X < 0 || u.Y < 0 || u.X >= w || u.Y >= h {
		return map[content.Point]int{}, prev
	}
	start := content.Point{X: u.X, Y: u.Y}
	budget := e.movement(u)
	ignoreZOC := e.has(u, content.FxIgnoreZOC)
	ignoreCost := e.has(u, content.FxIgnoreMoveCost)
	playerFog := e.weather() == "fog" && u.Faction == "ally" && !u.AI

	occ := make([]*Unit, w*h)
	for _, id := range e.unitIDs {
		v := e.units.Get(id)
		if v.HP > 0 && v.X >= 0 && v.Y >= 0 && v.X < w && v.Y < h {
			if playerFog && v.Faction != u.Faction && e.unitHidden(v) {
				continue
			}
			occ[v.Y*w+v.X] = v
		}
	}
	hasZOC := func(x, y int) bool {
		if y > 0 {
			if v := occ[(y-1)*w+x]; v != nil && v.Faction != u.Faction {
				return true
			}
		}
		if x > 0 {
			if v := occ[y*w+x-1]; v != nil && v.Faction != u.Faction {
				return true
			}
		}
		if x+1 < w {
			if v := occ[y*w+x+1]; v != nil && v.Faction != u.Faction {
				return true
			}
		}
		if y+1 < h {
			if v := occ[(y+1)*w+x]; v != nil && v.Faction != u.Faction {
				return true
			}
		}
		return false
	}

	grid := make([]int, w*h) // 0 = unvisited, else cost+1
	prevIdx := make([]int, w*h)
	startIdx := start.Y*w + start.X
	grid[startIdx] = 1
	capHint := min(w*h, (budget*2+1)*(budget*2+1))
	visited := make([]int, 1, capHint)
	visited[0] = startIdx
	todo := make([]int, 1, capHint)
	todo[0] = startIdx
	dirs := [4][2]int{{0, -1}, {-1, 0}, {1, 0}, {0, 1}}
	for head := 0; head < len(todo); head++ {
		pi := todo[head]
		px, py := pi%w, pi/w
		if pi != startIdx && !ignoreZOC && hasZOC(px, py) {
			continue
		}
		pc := grid[pi] - 1
		for _, d := range dirs {
			qx, qy := px+d[0], py+d[1]
			if qx < 0 || qy < 0 || qx >= w || qy >= h {
				continue
			}
			mc := e.moveCost(u, qx, qy, ignoreCost)
			if mc == 0 {
				continue
			}
			qi := qy*w + qx
			if o := occ[qi]; o != nil && o.Faction != u.Faction {
				continue
			}
			n := pc + mc
			if n > budget {
				continue
			}
			if old := grid[qi]; old != 0 && old-1 <= n {
				continue
			}
			if grid[qi] == 0 {
				visited = append(visited, qi)
			}
			grid[qi] = n + 1
			prevIdx[qi] = pi
			todo = append(todo, qi)
		}
	}
	cost := make(map[content.Point]int, len(visited))
	for _, idx := range visited {
		p := content.Point{X: idx % w, Y: idx / w}
		if idx != startIdx {
			pi := prevIdx[idx]
			prev[p] = content.Point{X: pi % w, Y: pi / w}
			if occ[idx] != nil {
				continue
			}
		}
		cost[p] = grid[idx] - 1
	}
	return cost, prev
}

// reachStopIndices returns the flat (y*w+x) indices of every cell u can stop on, plus map (w, h).
// Matches the keys of e.reach(u) without allocating point or prev maps.
func (e *Engine) reachStopIndices(u *Unit) ([]int, int, int) {
	st := e.data.Stages[e.state.Stage]
	w, h := st.Width, st.Height
	if u.MoveLocked || u.Policy == "hold" || u.Moved || u.Done || confused(u) || u.Status["root"].Turns > 0 {
		return nil, w, h
	}
	if u.X < 0 || u.Y < 0 || u.X >= w || u.Y >= h {
		return nil, w, h
	}
	budget := e.movement(u)
	ignoreZOC := e.has(u, content.FxIgnoreZOC)
	ignoreCost := e.has(u, content.FxIgnoreMoveCost)
	playerFog := e.weather() == "fog" && u.Faction == "ally" && !u.AI

	occ := make([]*Unit, w*h)
	for _, id := range e.unitIDs {
		v := e.units.Get(id)
		if v.HP > 0 && v.X >= 0 && v.Y >= 0 && v.X < w && v.Y < h {
			if playerFog && v.Faction != u.Faction && e.unitHidden(v) {
				continue
			}
			occ[v.Y*w+v.X] = v
		}
	}
	hasZOC := func(x, y int) bool {
		if y > 0 {
			if v := occ[(y-1)*w+x]; v != nil && v.Faction != u.Faction {
				return true
			}
		}
		if x > 0 {
			if v := occ[y*w+x-1]; v != nil && v.Faction != u.Faction {
				return true
			}
		}
		if x+1 < w {
			if v := occ[y*w+x+1]; v != nil && v.Faction != u.Faction {
				return true
			}
		}
		if y+1 < h {
			if v := occ[(y+1)*w+x]; v != nil && v.Faction != u.Faction {
				return true
			}
		}
		return false
	}

	grid := make([]int, w*h)
	startIdx := u.Y*w + u.X
	grid[startIdx] = 1
	capHint := min(w*h, (budget*2+1)*(budget*2+1))
	visited := make([]int, 1, capHint)
	visited[0] = startIdx
	todo := make([]int, 1, capHint)
	todo[0] = startIdx
	dirs := [4][2]int{{0, -1}, {-1, 0}, {1, 0}, {0, 1}}
	for head := 0; head < len(todo); head++ {
		pi := todo[head]
		px, py := pi%w, pi/w
		if pi != startIdx && !ignoreZOC && hasZOC(px, py) {
			continue
		}
		pc := grid[pi] - 1
		for _, d := range dirs {
			qx, qy := px+d[0], py+d[1]
			if qx < 0 || qy < 0 || qx >= w || qy >= h {
				continue
			}
			mc := e.moveCost(u, qx, qy, ignoreCost)
			if mc == 0 {
				continue
			}
			qi := qy*w + qx
			if o := occ[qi]; o != nil && o.Faction != u.Faction {
				continue
			}
			n := pc + mc
			if n > budget {
				continue
			}
			if old := grid[qi]; old != 0 && old-1 <= n {
				continue
			}
			if grid[qi] == 0 {
				visited = append(visited, qi)
			}
			grid[qi] = n + 1
			todo = append(todo, qi)
		}
	}
	stops := visited[:0]
	for _, idx := range visited {
		if idx != startIdx && occ[idx] != nil {
			continue
		}
		stops = append(stops, idx)
	}
	return stops, w, h
}

// route is the cheapest walk to a reachable cell, both ends included.
func (e *Engine) route(u *Unit, to content.Point) []content.Point {
	_, prev := e.reach(u)
	start := content.Point{X: u.X, Y: u.Y}
	out := []content.Point{to}
	for p := to; p != start; {
		p = prev[p]
		out = append(out, p)
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out
}
func (e *Engine) skillDef(c Command) (content.Skill, error) {
	if c.Kind == "attack" {
		return e.data.Rules.BasicAttack, nil
	}
	s, ok := e.data.Skills[c.Skill]
	if !ok {
		return s, fail("InvalidSkill")
	}
	return s, nil
}
func (e *Engine) basic() content.Skill { return e.data.Rules.BasicAttack }

// cost is what the skill spends from the unit's spell points, lowered by 백출.
func (e *Engine) cost(u *Unit, s content.Skill) int {
	n := s.Cost
	if n <= 0 {
		return n
	}
	if e.has(u, content.FxCostHalf) {
		return max(1, (n+1)/2)
	}
	if r := e.fx(u, content.FxCostReduce); r > 0 {
		return max(1, int(math.Round(float64(n)*(1-min(r, 0.9)))))
	}
	return n
}

// SkillCost is the spell points the actor pays for the skill now.
func (e *Engine) SkillCost(actor, skill string) int {
	u := e.unit(actor)
	if u == nil {
		return 0
	}
	return e.cost(u, e.data.Skills[skill])
}

// SkillShape is the shape the skill covers when the actor uses it (아군지원 widens some).
func (e *Engine) SkillShape(actor, skill string) string {
	s := e.data.Skills[skill]
	if u := e.unit(actor); u != nil {
		s = e.widened(u, s)
	}
	return s.Shape
}

// HPCost is the HP the skill takes from the actor (명상).
func (e *Engine) HPCost(actor, skill string) int {
	u := e.unit(actor)
	if u == nil {
		return 0
	}
	return e.hpCost(u, e.data.Skills[skill])
}

// hpCost is the HP the skill takes from its user (명상), at least 1 when it asks any.
func (e *Engine) hpCost(u *Unit, s content.Skill) int {
	if s.HPCost <= 0 {
		return 0
	}
	return max(1, int(math.Ceil(float64(e.stats(u).MaxHP)*s.HPCost)))
}

// payable reports whether the unit can pay n spell points, with HP when it has blood cost; the HP owed is returned.
func (e *Engine) payable(u *Unit, n int) (hp int, ok bool) {
	if u.MP >= n {
		return 0, true
	}
	k := int(e.fx(u, content.FxBloodCost))
	hp = (n - u.MP) * k
	return hp, k > 0 && u.HP > hp
}

// weaponType is the kind of weapon the unit has equipped.
func (e *Engine) weaponType(u *Unit) string {
	return e.data.Equipment[e.char(u.Character).Equipment["weapon"]].Type
}
func (e *Engine) mounted(u *Unit) bool { return contains(e.unitClass(u).Tags, content.TagMounted) }

// mount is the equipped accessory whose colours the unit's horse takes, or "" on foot or without one.
func (e *Engine) mount(u *Unit) string {
	c := e.char(u.Character)
	if c == nil || !e.mounted(u) {
		return ""
	}
	for _, slot := range []string{"accessory", "accessory2"} {
		if id := c.Equipment[slot]; len(e.data.Equipment[id].Palette) > 0 {
			return id
		}
	}
	return ""
}

// shootClass is the class whose look a mounted unit takes when its basic attack shoots from range (FxMountedRange), or "".
func (e *Engine) shootClass(u *Unit) string {
	if !e.mounted(u) || e.fx(u, content.FxMountedRange) <= 0 {
		return ""
	}
	return e.unitClass(u).Shoot
}

// canRange and canMelee tell which attack modes the unit's class and traits allow.
func (e *Engine) canRange(u *Unit) bool {
	return e.unitClass(u).Attack == content.AttackRanged || e.fx(u, content.FxPalmRange) > 0 || e.mounted(u) && e.fx(u, content.FxMountedRange) > 0
}
func (e *Engine) canMelee(u *Unit) bool { return e.unitClass(u).Attack == content.AttackMelee }

// meleeReach tells whether a melee blow reaches the cell (dx, dy) away: the four straight neighbours, the
// diagonals too with 대각공격, two cells along the straight lines with 장창·장풍, and the diamond of two with
// both. A range buff or a skill's reach lengthens the lines (and the diamond).
func (e *Engine) meleeReach(u *Unit, s content.Skill, dx, dy int) bool {
	extra := int(e.fx(u, content.FxLongReach))
	palm := e.has(u, content.FxPalmMelee)
	if palm && extra < 1 {
		extra = 1
	}
	r := e.unitClass(u).Range + u.Status["range"].Value + s.Reach + extra
	d := abs(dx) + abs(dy)
	if d == 0 || r < 1 {
		return false
	}
	diagonal := e.has(u, content.FxDiagonal) || palm
	switch {
	case diagonal && r >= 2:
		return d <= r
	case diagonal && abs(dx) <= 1 && abs(dy) <= 1:
		return true
	}
	return (dx == 0 || dy == 0) && d <= r
}

// rangedBand is the nearest and farthest a shot from `from` reaches: a bow or crossbow's class range, or the
// distance 기사 lets a rider shoot at, farther from high ground with FxHighlandReach; hi < lo when the unit cannot shoot.
func (e *Engine) rangedBand(u *Unit, s content.Skill, from content.Point) (lo, hi int) {
	cl := e.unitClass(u)
	more := u.Status["range"].Value + s.Reach + int(e.fx(u, content.FxRangedReach))
	if k := int(e.fx(u, content.FxHighlandReach)); k > 0 && e.data.Props(e.Cell(from.X, from.Y)).Highland {
		more += k
	}
	if k := int(e.fx(u, content.FxEmplacedReach)); k > 0 && u.Steps == 0 && !u.Moved && from.X == u.X && from.Y == u.Y {
		more += k
	}
	if cl.Attack == content.AttackRanged {
		lo := max(1, s.Min, cl.MinRange)
		if e.has(u, content.FxCloseShot) {
			lo = max(1, s.Min)
		}
		return lo, cl.Range + more
	}
	if k := int(e.fx(u, content.FxPalmRange)); k > 0 {
		hi := k
		if m := int(e.fx(u, content.FxMountedRange)); m > hi && e.mounted(u) {
			hi = m
		}
		return 2, hi + more
	}
	if k := int(e.fx(u, content.FxMountedRange)); k > 0 && e.mounted(u) {
		return 2, k + more
	}
	return 1, 0
}

// weaponReach tells whether a weapon blow from `from` reaches (x, y), and whether it would be a shot:
// a melee weapon's own reach comes first, a bow (or 기사) shoots wherever its band reaches.
func (e *Engine) weaponReach(u *Unit, s content.Skill, from content.Point, x, y int) (ok, ranged bool) {
	dx, dy := x-from.X, y-from.Y
	if s.Mode != content.ModeRanged && e.canMelee(u) && e.meleeReach(u, s, dx, dy) {
		return true, false
	}
	if s.Mode != content.ModeMelee {
		lo, hi := e.rangedBand(u, s, from)
		if d := abs(dx) + abs(dy); d >= lo && d <= hi {
			return true, true
		}
	}
	return false, false
}

// skillBand is the distance band of a skill with a reach of its own (spells and the like).
func (e *Engine) skillBand(u *Unit, s content.Skill) (int, int) {
	hi := s.Max + u.Status["range"].Value + s.Reach
	if s.Kind != content.KindPhysical {
		hi += int(e.fx(u, content.FxSpellRange))
	}
	return s.Min, hi
}

// reachesFrom tells whether the unit standing at from reaches (x, y) with the skill.
func (e *Engine) reachesFrom(u *Unit, s content.Skill, from content.Point, x, y int) bool {
	if s.Mode == content.ModeSelf {
		return x == from.X && y == from.Y
	}
	if s.Max == 0 {
		ok, _ := e.weaponReach(u, s, from, x, y)
		return ok
	}
	lo, hi := e.skillBand(u, s)
	d := dist(from.X, from.Y, x, y)
	return d >= lo && d <= hi
}
func (e *Engine) inRange(u, v *Unit, s content.Skill) bool {
	return e.reachesFrom(u, s, content.Point{X: u.X, Y: u.Y}, v.X, v.Y)
}

// rangeFor is the distance band the skill's reach falls in, for screens and AI estimates; the exact cells
// are reachesFrom's.
func (e *Engine) rangeFor(u *Unit, s content.Skill) (int, int) {
	if s.Mode == content.ModeSelf {
		return 0, 0
	}
	if s.Max > 0 {
		return e.skillBand(u, s)
	}
	lo, hi := 0, 0
	if s.Mode != content.ModeRanged && e.canMelee(u) {
		r := e.unitClass(u).Range + u.Status["range"].Value + s.Reach + int(e.fx(u, content.FxLongReach))
		if r > 0 {
			lo, hi = 1, r
			if e.has(u, content.FxDiagonal) && r == 1 {
				hi = 2
			}
		}
	}
	if s.Mode != content.ModeMelee {
		if l, h := e.rangedBand(u, s, content.Point{X: u.X, Y: u.Y}); h >= l {
			if hi == 0 {
				lo = l
			}
			hi = max(hi, h)
		}
	}
	return lo, hi
}

func (e *Engine) validateSkill(u *Unit, c Command, s content.Skill) (*Unit, error) {
	if err := e.validateSkillUse(u, c, s); err != nil {
		return nil, err
	}
	v := e.unit(c.Target)
	if s.Mode == content.ModeSelf {
		v = u
	}
	if s.TerrainTurns > 0 && c.Target == "" {
		st := e.data.Stages[e.state.Stage]
		if c.X < 0 || c.Y < 0 || c.X >= st.Width || c.Y >= st.Height {
			return nil, fail("InvalidTarget")
		}
		if !e.reachesFrom(u, s, content.Point{X: u.X, Y: u.Y}, c.X, c.Y) {
			return nil, fail("OutOfRange")
		}
		return &Unit{X: c.X, Y: c.Y}, nil
	}
	if v == nil || v.HP <= 0 {
		return nil, fail("InvalidTarget")
	}
	if u.Faction == "ally" && !u.AI && e.unitHidden(v) {
		return nil, fail("InvalidTarget")
	}
	if friendly(s) != (v.Faction == u.Faction) && s.Kind != content.KindMixed && s.Mode != content.ModeSelf {
		return nil, fail("InvalidTarget")
	}
	if !e.inRange(u, v, s) {
		return nil, fail("OutOfRange")
	}
	return v, nil
}

func (e *Engine) validateSkillUse(u *Unit, c Command, s content.Skill) error {
	if confused(u) {
		return fail("Confused")
	}
	if s.Kind == content.KindPhysical && u.Status["disarm"].Turns > 0 {
		return fail("Disarmed")
	}
	if c.Kind == "attack" {
		if u.Acted || u.Attacked {
			return fail("ActionSpent")
		}
	} else {
		if !contains(e.unitSkills(u), c.Skill) {
			return fail("UnavailableSkill")
		}
		if u.Status["seal"].Turns > 0 && s.Kind != content.KindPhysical {
			return fail("Sealed")
		}
		if u.Acted || u.Prepped {
			return fail("ActionSpent")
		}
	}
	if _, ok := e.payable(u, e.cost(u, s)); !ok {
		return fail("InsufficientMP")
	}
	if hp := e.hpCost(u, s); hp > 0 && u.HP <= hp {
		return fail("InsufficientHP")
	}
	if s.Mode == content.ModeMelee && !e.canMelee(u) || s.Mode == content.ModeRanged && !e.canRange(u) {
		return fail("WrongAttackMode")
	}
	if s.Weapon != "" && e.weaponType(u) != s.Weapon {
		return fail("WrongWeapon")
	}
	return nil
}
