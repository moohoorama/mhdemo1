package ai

import (
	"fmt"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"

	"srpg/internal/content"
	"srpg/internal/core"
)

// Eval scores the player side's choices by expected strength: every unit is worth its
// power (attack or mind) × (r^N + M)/(M+1) at HP ratio r, nothing once it falls, and a choice scores the
// change it makes to own strength minus the opponents'. Threat picks whose standing cell is weighed by
// the blows that can reach it: "lord" only the lord, "officers" every named officer, each opponent that
// reaches counting with Top its strongest few (0 all of them), the loss weighed by W. With a "-lethal"
// suffix only a cell where those blows could make the unit fall counts, at its whole worth.
//
// XP and Grow steer the experience: an action's expected experience is worth XP × Grow[officer] × the
// actor's own worth per level it brings, so the blows go to the officers the party means to raise.
type Eval struct {
	N, M   float64
	Threat string
	Top    int
	W      float64
	XP     float64
	Grow   map[string]float64
	// BuffXP counts a buff's experience from every ally it does something for, not only those about to fight.
	BuffXP bool
	// ConserveItems saves consumable items for genuine emergencies (preferring healing skills and natural MP regen).
	ConserveItems bool
	// FarmKills delays early victory finishes (boss kill / reach goal) while safe with turns to spare,
	// so the party defeats more enemies and earns more XP for later campaign stages.
	FarmKills bool
	// SubGoals actively pursues the stage's secondary (bonus) objectives: protecting alive/fled allies,
	// steering duelists to duel partners without allies stealing the kill, hunting sub-kill targets,
	// reaching sub-goal areas, defending threatened areas, and respecting turn-limit sub goals.
	SubGoals bool
	// Weights optionally overrides the default rule-AI evaluation weights.
	Weights *Weights
}

// Player scores the choices of the player's own units (auto battle, the balance tools; not the AI
// allies, who play by their policies like the enemy). nil plays them by the greedy policy too.
var Player = &Eval{N: .5, M: 1, Threat: "officers-lethal", W: 1}

// ParseEval reads "n,m,threat,top,w" (as 0.5,1,officers,2,1) for trying other weights; empty is nil.
func ParseEval(s string) (*Eval, error) {
	if s == "" {
		return nil, nil
	}
	var x Eval
	_, err := fmt.Sscanf(strings.ReplaceAll(s, ",", " "), "%g %g %s %d %g", &x.N, &x.M, &x.Threat, &x.Top, &x.W)
	return &x, err
}

const lordWeight = 5 // the lord's fall loses the battle

type evaluator struct {
	*Eval
	e       *core.Engine
	o       core.Observation
	me      *core.UnitView
	reaches    map[string]cellSet                // opponent → the cells it can strike next turn, as asked
	strikes    map[[2]string]float64             // damage for a unit pair during this evaluation only
	worsts     map[[2]string]float64             // worst-roll damage for a unit pair during this evaluation only
	allyUnits  []core.UnitView                   // living ally units (cached once per rankEval)
	enemyUnits []core.UnitView                   // living enemy units (cached once per rankEval)
	victory    []string
	vital   []string              // own units whose fall loses the battle besides the lord (a defeat goal's defeated:X)
	goal        *walkGrid // walking distance to the area a victory goal sends me to; nil without one
	escort      *walkGrid // walking distance to the stretch of way ahead of another unit a victory goal sends somewhere
	victoryWalk *walkGrid // walking distance to living victory targets (bosses) when VictoryWalkPull > 0
	clear   []string              // opponents near that stretch
	pending bool                  // that goal's story condition does not hold yet
	stop    content.Point         // the farthest cell this turn's move reaches along my whole walk to that goal
	onWay   bool                  // a move reaches that walk at all
	kept        map[content.Point]bool // goal cells another own unit has to reach: not to be stood on
	defendCells map[content.Point]bool // area cells enemies must not enter (Defeat at:enemy:<area>)
	tac         *tacticalMaps
	sub         *subPlan
}

func (x *evaluator) strike(actor, target string) float64 {
	key := [2]string{actor, target}
	if damage, ok := x.strikes[key]; ok {
		return damage
	}
	damage := x.e.Strike(actor, target)
	if x.strikes == nil {
		x.strikes = make(map[[2]string]float64)
	}
	x.strikes[key] = damage
	return damage
}

func (x *evaluator) opponents(u *core.UnitView) []core.UnitView {
	if u.Faction == "ally" {
		return x.enemyUnits
	}
	return x.allyUnits
}

func (x *evaluator) worth(u *core.UnitView, hp int) float64 {
	if hp <= 0 {
		return 0
	}
	r := min(1, float64(hp)/float64(max(1, u.Stats.MaxHP)))
	alive := x.M // the share a unit is worth just for standing, lost all at once when it falls
	if u.Faction == x.me.Faction && (lord(x.e, *u) || slices.Contains(x.vital, u.ID)) {
		alive *= x.weights().LordWeight // its fall loses the battle; its wounds weigh like anyone's
	}
	basePower := float64(max(u.Stats.Attack, u.Stats.Mind))
	if u.Faction != x.me.Faction && x.sub != nil && x.sub.kill[u.ID] > 0 {
		// Non-combat sub-kill targets (e.g. loot carts) may have 0 Attack/Mind; give them a real power floor.
		floor := float64(max(x.me.Stats.Attack, x.me.Stats.Mind))
		if basePower < floor {
			basePower = floor
		}
	}
	w := basePower * (math.Pow(r, x.N) + alive) / (x.M + 1)
	if u.Faction == x.me.Faction {
		return w
	}
	if x.sub != nil {
		if mult, ok := x.sub.kill[u.ID]; ok {
			w *= mult
		} else if x.sub.delayWin && slices.Contains(x.victory, u.ID) && !x.menaces(u) {
			w *= .25
		} else if slices.Contains(x.victory, u.ID) {
			if x.FarmKills && x.canFarm() && !x.sub.noFarm && !x.menaces(u) {
				w *= .6
			} else {
				w *= x.weights().VictoryTargetWeight
			}
		} else if slices.Contains(x.clear, u.ID) {
			w *= x.weights().ClearTargetWeight
		}
		if x.sub.nearDefendArea(u.X, u.Y, 4) {
			w *= x.weights().SubDefendNear
		}
	} else if slices.Contains(x.victory, u.ID) {
		if x.FarmKills && x.canFarm() && !x.menaces(u) {
			w *= .6
		} else {
			w *= x.weights().VictoryTargetWeight
		}
	} else if slices.Contains(x.clear, u.ID) {
		w *= x.weights().ClearTargetWeight
	}
	if x.nearDefendArea(u.X, u.Y, 4) {
		w *= 2.0
	}
	if x.menaces(u) {
		w *= 2
	}
	return w
}

// nearDefendArea reports whether (px, py) is within radius Manhattan distance of any Defeat defend area cell.
func (x *evaluator) nearDefendArea(px, py, radius int) bool {
	for c := range x.defendCells {
		if distance(px, py, c.X, c.Y) <= radius {
			return true
		}
	}
	return false
}

// menaces reports whether opponent v can strike, next turn, an own unit whose fall loses the battle,
// or threatens an area whose occupation loses the battle.
func (x *evaluator) menaces(v *core.UnitView) bool {
	reach := x.reachOf(v.ID)
	for _, u := range x.o.UnitViews {
		if u.Faction == x.me.Faction && u.HP > 0 && (lord(x.e, u) || slices.Contains(x.vital, u.ID)) && reach.has(content.Point{X: u.X, Y: u.Y}) {
			return true
		}
	}
	for c := range x.defendCells {
		if reach.has(c) || distance(v.X, v.Y, c.X, c.Y) <= 4 {
			return true
		}
	}
	if x.sub != nil && x.sub.nearDefendArea(v.X, v.Y, 4) {
		return true
	}
	return false
}

type cellSet struct {
	w, h int
	bits []bool
}

func (s cellSet) has(p content.Point) bool {
	if p.X < 0 || p.Y < 0 || p.X >= s.w || p.Y >= s.h {
		return false
	}
	return s.bits[p.Y*s.w+p.X]
}

// reachOf is the cells opponent id can strike next turn.
func (x *evaluator) reachOf(id string) cellSet {
	if x.reaches == nil {
		x.reaches = make(map[string]cellSet, len(x.o.UnitViews))
	}
	set, ok := x.reaches[id]
	if !ok {
		w, h := x.o.Map.Width, x.o.Map.Height
		bits := make([]bool, w*h)
		for _, c := range x.e.Threat(id) {
			if c.X >= 0 && c.Y >= 0 && c.X < w && c.Y < h {
				bits[c.Y*w+c.X] = true
			}
		}
		set = cellSet{w: w, h: h, bits: bits}
		x.reaches[id] = set
	}
	return set
}

// incoming is the damage u may take standing at p before its side moves again.
func (x *evaluator) incoming(u *core.UnitView, p content.Point) int {
	vital := lord(x.e, *u) || slices.Contains(x.vital, u.ID)
	var blows, close []float64
	for _, v := range x.opponents(x.me) {
		if x.reachOf(v.ID).has(p) {
			dmg := x.strike(v.ID, u.ID)
			if !vital {
				// An opponent already engaged with a closer ally is less likely to divert all fire onto u.
				dToP := distance(v.X, v.Y, p.X, p.Y)
				for _, a := range x.allyUnits {
					if a.ID != u.ID && distance(v.X, v.Y, a.X, a.Y) <= 2 && distance(v.X, v.Y, a.X, a.Y) < dToP {
						dmg *= 0.55
						break
					}
				}
			}
			if _, hi := x.reach(&v); hi <= 1 {
				close = append(close, dmg)
			} else {
				blows = append(blows, dmg)
			}
		}
	}
	// a blow from beside needs a free cell beside p: only that many of them land
	sort.Sort(sort.Reverse(sort.Float64Slice(close)))
	blows = append(blows, close[:min(len(close), x.sides(u, p))]...)
	sort.Sort(sort.Reverse(sort.Float64Slice(blows)))
	if x.Top > 0 && len(blows) > x.Top {
		blows = blows[:x.Top]
	}
	// For non-vital frontline units fighting alongside nearby allies, enemy fire splits across the line
	// instead of every ranged/cavalry unit on the map focusing a single tile at 100%.
	supported := false
	if !vital {
		for _, a := range x.allyUnits {
			if a.ID != u.ID && distance(p.X, p.Y, a.X, a.Y) <= 3 {
				supported = true
				break
			}
		}
	}
	sum := 0.0
	for i, b := range blows {
		if supported && i >= 3 {
			sum += b * 0.4
		} else {
			sum += b
		}
	}
	return int(sum)
}

// sides is how many cells beside p an opponent could strike u from: on the map and not held by u's own side.
func (x *evaluator) sides(u *core.UnitView, p content.Point) int {
	n := 0
	for _, d := range []content.Point{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}} {
		q := content.Point{X: p.X + d.X, Y: p.Y + d.Y}
		if q.X < 0 || q.Y < 0 || q.X >= x.o.Map.Width || q.Y >= x.o.Map.Height {
			continue
		}
		held := false
		for _, v := range x.o.UnitViews {
			if v.HP > 0 && v.ID != u.ID && v.Faction == u.Faction && v.X == q.X && v.Y == q.Y {
				held = true
				break
			}
		}
		if !held {
			n++
		}
	}
	return n
}

func (x *evaluator) wary(u *core.UnitView) bool {
	return lord(x.e, *u) || strings.HasPrefix(x.Threat, "officers") && !x.e.Data().Characters[u.Def].Template
}

func (x *evaluator) strikeWorst(actor, target string) float64 {
	key := [2]string{actor, target}
	if damage, ok := x.worsts[key]; ok {
		return damage
	}
	damage := x.e.StrikeAtWorst(actor, target)
	if x.worsts == nil {
		x.worsts = make(map[[2]string]float64)
	}
	x.worsts[key] = damage
	return damage
}

// swing is how much more than its expected blow the worst-rolling opponent that can strike u at p deals: one
// bad roll among the blows a unit whose fall loses the battle has to live through.
func (x *evaluator) swing(u *core.UnitView, p content.Point) int {
	most := 0.0
	for _, v := range x.opponents(x.me) {
		if x.reachOf(v.ID).has(p) {
			most = max(most, x.strikeWorst(v.ID, u.ID)-x.strike(v.ID, u.ID))
		}
	}
	return int(most)
}

// coming is the damage u may take at p from the opponents that cannot strike it there next turn but can the turn
// after, at most as many as there are free cells beside p besides the blows already counted (incoming).
func (x *evaluator) coming(u *core.UnitView, p content.Point) int {
	var blows []float64
	for _, v := range x.opponents(x.me) {
		if x.reachOf(v.ID).has(p) {
			continue
		}
		_, hi := x.reach(&v)
		step := max(1, x.e.Data().Classes[v.Class].Move)
		if distance(p.X, p.Y, v.X, v.Y) <= 2*step+hi {
			blows = append(blows, x.strike(v.ID, u.ID))
		}
	}
	sort.Sort(sort.Reverse(sort.Float64Slice(blows)))
	sum := 0.0
	for _, b := range blows[:min(len(blows), x.sides(u, p))] {
		sum += b
	}
	return int(sum)
}

// risk is the strength u stands to lose at p: by the blows that can reach it next turn, or (for vital units)
// weighed by waveWeight, by those and the ones that can reach it the turn after.
func (x *evaluator) risk(u *core.UnitView, p content.Point, hp int) float64 {
	now := x.riskWith(u, p, hp, 0)
	vital := lord(x.e, *u) || slices.Contains(x.vital, u.ID)
	if !vital || !x.wary(u) || u.ID == x.me.ID && (x.goal != nil || x.escort != nil || (x.sub != nil && x.sub.goalArea != nil && x.sub.goalLeaves)) {
		return now // frontline fighters judge 1-turn threat; units on a goal/escape walk don't stall for the wave
	}
	w := x.weights()
	ww := w.WaveWeight
	if now == 0 && hp*10 >= u.Stats.MaxHP*7 {
		for _, a := range x.allyUnits {
			if a.ID != u.ID && distance(p.X, p.Y, a.X, a.Y) <= 3 {
				ww = w.ScreenRisk // behind an ally screen with no immediate threat: hold formation instead of fleeing to map edges
				break
			}
		}
	}
	return max(now, ww*x.riskWith(u, p, hp, x.coming(u, p)))
}

// waveWeight is how much the blows two turns off count against those of the next turn for vital units.
const waveWeight = .35

func (x *evaluator) riskWith(u *core.UnitView, p content.Point, hp, later int) float64 {
	if !x.wary(u) {
		return 0
	}
	left := hp - x.incoming(u, p) - later
	vital := lord(x.e, *u) || slices.Contains(x.vital, u.ID)
	if vital {
		left -= x.swing(u, p)
	} else {
		left -= int(.35 * float64(x.swing(u, p)))
	}
	if strings.HasSuffix(x.Threat, "-lethal") {
		wt := x.weights()
		if !vital {
			if left <= 0 {
				return x.W * x.worth(u, hp)
			}
			// Survivable damage: gently prefer safer tiles/better trades without fleeing to map corners.
			return wt.SurvivableRisk * x.W * (x.worth(u, hp) - x.worth(u, left))
		}
		// the battle is lost with it: more than any walk toward the goal gains, and a cell that leaves it
		// standing on its last few hit points is nearly as bad as one where it falls
		edge := wt.VitalMargin * float64(u.Stats.MaxHP)
		share := min(1, max(0, 1-float64(left)/edge))
		weight := wt.LordWeight
		if u.ID == x.me.ID && x.goal != nil && !x.pending {
			weight = wt.VitalGoalRisk // advance toward the goal while still respecting lethal traps
		}
		return share * weight * x.W * x.worth(u, max(hp, u.HP)) // what is at stake is the unit, however low hp is
	}
	return x.W * (x.worth(u, hp) - x.worth(u, left))
}

// standing is the HP an ally can count on at its own cell, after what may strike it there.
func (x *evaluator) standing(u *core.UnitView) int {
	if !x.wary(u) {
		return u.HP
	}
	return u.HP - x.incoming(u, content.Point{X: u.X, Y: u.Y})
}

func (x *evaluator) unit(id string) *core.UnitView {
	for i := range x.o.UnitViews {
		if x.o.UnitViews[i].ID == id {
			return &x.o.UnitViews[i]
		}
	}
	return nil
}

// reach is the nearest and farthest a unit strikes from, with its basic attack or a damaging skill.
func (x *evaluator) reach(u *core.UnitView) (lo, hi int) {
	lo, hi = x.e.AttackRange(u.ID)
	for _, name := range u.Skills {
		s := x.e.Data().Skills[name]
		if (s.Kind == content.KindPhysical || s.Kind == content.KindMagic) && s.Max > 0 {
			lo, hi = min(lo, max(1, s.Min)), max(hi, s.Max)
		}
	}
	return lo, hi
}

func (x *evaluator) action(c core.Command, duels bool) (float64, bool) {
	me := x.me
	p, err := x.e.Preview(c)
	if err != nil {
		return 0, false
	}
	xp := float64(p.XP)
	skill := x.e.Data().Skills[c.Skill]
	gain := 0.0
	switch {
	case len(p.Damage) > 0:
		if duels && me.DuelFirst && x.e.DuelPending(me.ID, c.Target) {
			return 0, false
		}
		if x.sub != nil {
			if duels && x.sub.duelTarget != "" && x.sub.duelTarget == c.Target {
				return 0, false // walk adjacent to trigger the sub-goal duel instead of striking from afar
			}
			for id, d := range p.Damage {
				if x.sub.noHit[id] {
					return 0, false // prerequisite sub goal requires not damaging this unit yet
				}
				if x.sub.noKill[id] {
					if q := x.unit(id); q != nil && int(float64(d)*1.25) >= q.HP {
						return 0, false // do not steal the kill from a pending sub-goal duel
					}
				}
				// Avoid ending the battle by killing a victory boss (even via counterattack/crit) while an achievable sub goal remains.
				if x.sub.delayWin && slices.Contains(x.victory, id) && x.sub.kill[id] == 0 {
					if q := x.unit(id); q != nil && (int(float64(d)*1.5) >= q.HP || q.HP*10 <= q.Stats.MaxHP*5) {
						return 0, false
					}
				}
			}
		}
		for id, d := range p.Damage {
			q := x.unit(id)
			if q == nil {
				continue
			}
			lost := (x.worth(q, q.HP) - x.worth(q, q.HP-d)) * p.Hit / 100
			if q.Faction == me.Faction {
				lost = -lost
			} else {
				lost *= x.focusOf(id)
				// Avoid ending the battle via victory target kill while an achievable sub goal is still undone.
				if x.sub != nil && x.sub.delayWin && slices.Contains(x.victory, id) && x.sub.kill[id] == 0 && d >= q.HP {
					lost -= 3 * x.worth(me, me.HP)
				}
			}
			gain += lost
		}
		if lowers := x.spellStats(skill); len(lowers) > 0 {
			for id, d := range p.Damage {
				if q := x.unit(id); q != nil && q.Faction != me.Faction && q.HP > d {
					for stat, k := range lowers {
						if q.Status[stat].Turns <= 0 {
							gain += x.status(q, stat, float64(k)/float64(x.e.Data().Rules.BuffPercent)) * 2 * p.Hit / 100
						}
					}
				}
			}
		}
		if back := int(float64(x.e.CounterDamage(c)) / x.e.Data().Rules.CritMultiplier); back > 0 {
			gain -= x.worth(me, me.HP) - x.worth(me, me.HP-back)
		}
		if ag := x.weights().AggroScale; ag != 1.0 && gain > 0 {
			gain *= ag
		}
	case p.Healing > 0 || p.MPRecovery > 0:
		var mine []*core.UnitView
		for _, id := range p.Targets {
			if q := x.unit(id); q != nil && q.Faction == me.Faction {
				mine = append(mine, q)
			}
		}
		used, urgent := 0, false
		it, isItem := x.e.Data().Items[c.Item]
		for _, q := range mine {
			if c.Kind == "item" && q.AI && !slices.Contains(x.vital, q.ID) {
				continue // do not spend the party's limited items on disposable AI allies
			}
			h := x.standing(q)
			heal := min(p.Healing/max(1, len(mine)), q.Stats.MaxHP-q.HP)
			gain += x.worth(q, h+heal) - x.worth(q, h)
			// MP items: only when the unit has MP-costing skills, is near a fight, and actually lacks MP to cast
			mp := 0
			if p.MPRecovery > 0 && x.usesMP(q) && x.nearFight(q) {
				if minCost := x.minSkillCost(q); minCost > 0 && q.MP < minCost {
					mp = min(p.MPRecovery, q.Stats.MaxMP-q.MP)
				}
			}
			if mp > 0 {
				gain += .02 * float64(max(q.Stats.Attack, q.Stats.Mind)) * float64(mp) / float64(q.Stats.MaxMP)
			}
			used += max(0, heal) + max(0, mp)
			if q.HP*10 < q.Stats.MaxHP*4 {
				urgent = true
			} else if x.sub != nil && x.sub.protect[q.ID] && q.HP*10 < q.Stats.MaxHP*7 && x.nearFight(q) {
				urgent = true
			} else if h <= 0 && (!isItem || heal*2 >= it.Amount) {
				urgent = true
			}
		}
		if gain <= 0 {
			return 0, false // a draught or a meal that changes nothing is not worth an action and a piece
		}
		if c.Kind == "item" && isItem {
			if x.ConserveItems {
				if p.Healing == 0 && p.MPRecovery > 0 {
					return 0, false // conserve MP liquor for later stages; rely on natural regen
				}
				if !urgent {
					return 0, false // only spend HP items in genuine emergencies
				}
				gain -= .08 * float64(it.Price)
			} else {
				if used*2 < it.Amount && !urgent {
					return 0, false // a piece is spent when at least half of it counts, or to save someone in danger
				}
				if !urgent {
					gain -= .015 * float64(it.Price)
				}
			}
		}
	case skill.Effect == "cure":
		for _, id := range p.Targets {
			if q := x.unit(id); q != nil && q.Faction == me.Faction {
				gain += x.relief(q)
			}
		}
		if gain <= 0 {
			return 0, false
		}
		gain *= p.Hit / 100
	case skill.Kind == content.KindBuff || skill.Kind == content.KindStatus || skill.Kind == content.KindMixed:
		turns := float64(min(max(skill.Duration, 1), 2))
		allies, useful := 0, 0
		for _, id := range p.Targets {
			q := x.unit(id)
			if q == nil || q.HP <= 0 {
				continue
			}
			friend := q.Faction == me.Faction
			if friend && skill.Kind == content.KindBuff {
				allies++
				for _, eff := range strings.Split(skill.Effect, "+") {
					if q.Status[eff].Turns < skill.Duration {
						useful++
						break
					}
				}
			}
			if friend && (skill.Kind == content.KindStatus || q.Status["confusion"].Turns > 0 || !x.engaged(q)) ||
				!friend && (skill.Kind == content.KindBuff || !x.nearFight(q)) {
				continue
			}
			for _, eff := range strings.Split(skill.Effect, "+") {
				if q.Status[eff].Turns <= 0 {
					gain += x.status(q, eff, 1) * turns
				}
			}
		}
		if x.BuffXP && allies > 0 && (x.sub == nil || (x.sub.rushLimit == 0 && !x.sub.noFarm)) {
			// The experience of a support spell comes from every ally it does something for, fighting or not,
			// a buff renewed before it runs out included.
			xp = xp * float64(useful) / float64(allies)
			if gain <= 0 && xp > 0 && x.XP > 0 {
				break
			}
		}
		if gain <= 0 {
			return 0, false
		}
		gain *= p.Hit / 100
	default:
		return 0, false
	}
	gain -= .1 * float64(p.Cost)
	if x.XP > 0 {
		gain += x.XP * x.Grow[me.Character] * xp / core.XPPerLevel * p.Hit / 100 * x.worth(me, me.HP)
	}
	return gain, true
}

// usesMP reports whether u has any skill that spends MP.
func (x *evaluator) usesMP(u *core.UnitView) bool {
	for _, name := range u.Skills {
		if x.e.Data().Skills[name].Cost > 0 {
			return true
		}
	}
	return false
}

// spellStats is the stats a damaging spell of mine lowers on whom it hurts (방어력 저하 and the like), in percent:
// a debuff is always Rules.BuffPercent.
func (x *evaluator) spellStats(s content.Skill) map[string]int {
	if s.Kind != content.KindMagic {
		return nil
	}
	out := map[string]int{}
	for _, t := range x.me.Traits {
		for k, v := range x.e.Data().Traits[t].Effects {
			if stat, ok := strings.CutPrefix(k, content.FxSpellStat); ok && v > 0 {
				out[stat] = x.e.Data().Rules.BuffPercent
			}
		}
	}
	return out
}

// statusShares is what a status (a buff, or the same stat lowered) changes of a unit's own blows and of the
// blows it takes, as shares of one blow each turn; a caster's blows are its spells.
func statusShares(eff string, caster bool) (out, in float64) {
	switch eff {
	case "attack":
		return .2, 0
	case "defense":
		return 0, .2
	case "mind":
		if caster {
			return .2, .05
		}
		return 0, .1
	case "agility":
		return .1, .1
	case "morale":
		return .1, .05
	case "speed", "range":
		return .15, 0
	case "sure_crit":
		return .5, 0
	case "guard", "physical_guard":
		return 0, .3
	case "ward_physical":
		return 0, .35
	case "magic_guard":
		return 0, .15
	case "ward_magic":
		return 0, .25
	case "counter":
		return 0, .2
	case "stance_pierce", "stance_cross", "stance_square":
		return .2, 0
	case "seal":
		if caster {
			return 1, 0
		}
		return .1, 0
	case "disarm":
		if caster {
			return .1, 0
		}
		return 1, 0
	case "confusion":
		return 1, 0
	case "root":
		return .3, 0
	case "invert":
		return .1, .1
	}
	return 0, 0
}

// status is what status eff on q is worth to my side for one turn, scale times its usual strength: on one of
// mine, the share it adds to q's best blow and takes off the worst blow q may take; on an opponent, the share it
// takes off q's best blow on us and adds to our best blow on q. Poison and burns bleed q's strength instead.
func (x *evaluator) status(q *core.UnitView, eff string, scale float64) float64 {
	rules := x.e.Data().Rules
	if pct := map[string]int{"poison": rules.PoisonPercent, "burn": rules.BurnPercent}[eff]; pct > 0 {
		if q.Faction == x.me.Faction {
			return 0
		}
		return x.worth(q, q.HP) - x.worth(q, q.HP-q.Stats.MaxHP*pct/100)
	}
	outShare, inShare := statusShares(eff, q.Stats.Mind > q.Stats.Attack)
	out, in := 0.0, 0.0
	qPos := content.Point{X: q.X, Y: q.Y}
	qThreat := map[content.Point]bool{}
	if outShare > 0 {
		for _, p := range x.e.Threat(q.ID) {
			qThreat[p] = true
		}
	}
	for _, v := range x.opponents(q) {
		if outShare > 0 && qThreat[content.Point{X: v.X, Y: v.Y}] {
			hit := x.strike(q.ID, v.ID)
			out = max(out, x.worth(&v, v.HP)-x.worth(&v, v.HP-int(hit)))
		}
		if inShare > 0 && x.reachOf(v.ID).has(qPos) {
			back := x.strike(v.ID, q.ID)
			in = max(in, x.worth(q, q.HP)-x.worth(q, q.HP-int(back)))
		}
	}
	return scale * (outShare*out + inShare*in)
}

// move scores a cell by the best blow it opens, a little below the blow itself, halved for every
// further turn of walking it needs; a cell that starts a stage duel the officer comes out of standing
// is worth half of him (the duel teaches a whole level), and a victory goal's area pulls its unit the
// harder the fewer rounds are left for the walk. The turns of walking count the way around walls and rivers,
// as far as the walk to the nearest opponent tells it. Less what the mover risks standing there.
func (x *evaluator) move(c core.Command, walk *walkGrid, duels bool) float64 {
	me := x.me
	if duels && me.DuelFirst {
		for _, v := range x.o.UnitViews {
			if x.e.DuelPending(me.ID, v.ID) && distance(c.X, c.Y, v.X, v.Y) == 1 {
				return 1e6
			}
		}
	}
	if duels && x.sub != nil && x.sub.duelTarget != "" {
		if enemy := x.unit(x.sub.duelTarget); enemy != nil && enemy.HP > 0 && distance(c.X, c.Y, enemy.X, enemy.Y) == 1 {
			return 1e6
		}
	}
	lo, hi := x.reach(me)
	step := max(1, x.e.Data().Classes[me.Class].Move)
	best := 0.0
	killID := ""
	// a unit whose fall loses the battle does not go looking for a fight: only blows from c this turn draw it
	keepBack := lord(x.e, *me) || slices.Contains(x.vital, me.ID)
	for _, v := range x.opponents(me) {
		d := distance(c.X, c.Y, v.X, v.Y)
		if d < lo || duels && me.DuelFirst && x.e.DuelPending(me.ID, v.ID) {
			continue
		}
		if x.sub != nil {
			if x.sub.noHit[v.ID] || (duels && x.sub.duelTarget == v.ID) {
				continue
			}
			if x.sub.delayWin && slices.Contains(x.victory, v.ID) && x.sub.kill[v.ID] == 0 && !x.menaces(&v) {
				continue
			}
		}
		hit := int(x.strike(me.ID, v.ID))
		turns := 0
		if d > hi {
			// out of reach from c: the walk there is at least the walk to the nearest opponent, so a cell
			// near by line but behind a wall or a river does not pull the unit back and forth along it
			turns = (max(d, far(walk, c.X, c.Y)) - hi + step - 1) / step
		}
		wt := x.weights()
		val := wt.MoveAttackDiscount * wt.AggroScale * x.focusOf(v.ID) * (x.worth(&v, v.HP) - x.worth(&v, v.HP-hit)) * math.Pow(wt.MoveTurnDecay, float64(turns))
		if d > hi && keepBack {
			val *= wt.VitalKeepBackScale // stay near the front safely instead of fleeing to map corners when no target is in range
		}
		if d <= hi {
			// Account for counterattack if target survives and can strike back at distance d.
			if v.HP > hit {
				vLo, vHi := x.e.AttackRange(v.ID)
				if d >= vLo && d <= vHi {
					back := int(x.strike(v.ID, me.ID) * 0.5)
					val -= wt.CounterWeight * (x.worth(me, me.HP) - x.worth(me, me.HP-back))
				}
			} else if val > best {
				killID = v.ID
			}
		}
		if val > best {
			best = val
		}
	}
	best += .01 * float64(far(walk, me.X, me.Y)-far(walk, c.X, c.Y)) // walls: a step that walks nearer breaks ties
	if wt := x.weights(); x.victoryWalk != nil && wt.VictoryWalkPull > 0 {
		delta := float64(far(x.victoryWalk, me.X, me.Y) - far(x.victoryWalk, c.X, c.Y))
		pull := wt.VictoryWalkPull * x.worth(me, me.HP) / float64(step)
		if keepBack {
			pull *= 0.4
		}
		best += pull * delta
	} else if wt.RoutWalkPull > 0 && x.goal == nil && me.Faction == "ally" {
		delta := float64(far(walk, me.X, me.Y) - far(walk, c.X, c.Y))
		pull := wt.RoutWalkPull * x.worth(me, me.HP) / float64(step)
		if keepBack {
			pull *= 0.35
		}
		best += pull * delta
	}
	best += x.positionBonus(content.Point{X: c.X, Y: c.Y})
	if id := x.e.DuelAt(me.ID, c.X, c.Y); duels && id != "" {
		for _, d := range x.o.Map.Duels {
			if d.ID == id && d.AllyResult == "stay" {
				best += .5 * x.worth(me, me.HP)
			}
		}
	}
	if x.sub != nil {
		w := x.worth(me, me.HP)
		wt := x.weights()
		fStep := float64(step)
		if x.sub.avoidCells[content.Point{X: c.X, Y: c.Y}] {
			best -= wt.SubAvoidPen * w
		}
		if x.sub.duelWalk != nil {
			delta := float64(far(x.sub.duelWalk, me.X, me.Y) - far(x.sub.duelWalk, c.X, c.Y))
			best += min(wt.SubDuelPull*w, max(-wt.SubDuelPull*w, (wt.SubDuelPull*w/fStep)*delta))
		}
		if x.sub.goalArea != nil {
			delta := float64(far(x.sub.goalArea, me.X, me.Y) - far(x.sub.goalArea, c.X, c.Y))
			capVal := wt.SubGoalAreaCap * w
			if x.sub.rushLimit > 0 && !keepBack {
				capVal = max(1.25, wt.SubGoalAreaCap*1.15) * w
			} else if keepBack {
				capVal = wt.SubGoalVitalCap * w
			}
			if !keepBack && far(x.sub.goalArea, c.X, c.Y) > 0 && x.W > 0 {
				// Never suicide into lethal range while merely walking toward an objective area.
				capVal = min(capVal, 0.85*x.W*w)
			}
			best += min(capVal, max(-capVal, (capVal/fStep)*delta))
			if x.onWay && x.stop == (content.Point{X: c.X, Y: c.Y}) && (!keepBack || (me.HP*10 >= me.Stats.MaxHP*7 && (x.sub.goalLeaves || x.incoming(me, content.Point{X: c.X, Y: c.Y}) == 0))) {
				best += .8 * w // step along the planned route to the objective area
			}
			if far(x.sub.goalArea, c.X, c.Y) == 0 {
				if x.sub.goalLeaves {
					// Stepping onto an escape/ferry area immediately removes the unit safely from the battle.
					return best + 10*w
				}
				// Only award the full capture bonus on perimeter cells with a passable exit outside the area,
				// so terrain changes (e.g. fire on Vacant cells) never trap the capturing unit inside.
				hasExit := false
				for _, d := range []content.Point{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}} {
					if nd := far(x.sub.goalArea, c.X+d.X, c.Y+d.Y); nd > 0 && nd < 900 {
						hasExit = true
						break
					}
				}
				if hasExit {
					if keepBack {
						best += 1.8 * w // stay well below lord/vital lethal risk (-5*w) so vital units never suicide
					} else {
						best += 10 * w
					}
				} else {
					best += 1 * w
				}
			}
		}
		if x.sub.killWalk != nil && !keepBack {
			delta := float64(far(x.sub.killWalk, me.X, me.Y) - far(x.sub.killWalk, c.X, c.Y))
			if x.sub.killUrgent {
				best += (wt.SubKillPull / 0.35) * 1.8 * w * delta
			} else if x.escort == nil || far(x.sub.killWalk, me.X, me.Y) <= 9 {
				capK := (wt.SubKillPull / 0.35) * 0.80 * w
				best += min(capK, max(-capK, wt.SubKillPull*w*delta))
			}
		}
		if x.sub.protectWalk != nil && !keepBack {
			delta := float64(far(x.sub.protectWalk, me.X, me.Y) - far(x.sub.protectWalk, c.X, c.Y))
			scale := wt.SubProtectPull / 0.30
			capVal, slope := .65*scale*w, wt.SubProtectPull*w
			if x.sub.protectUrgent {
				capVal, slope = .85*scale*w, .45*scale*w
			}
			best += min(capVal, max(-capVal, slope*delta))
		}
	}
	if x.goal != nil && !x.pending {
		wt := x.weights()
		left := 8.0 // without a turn limit, as if eight rounds were left
		if limit := x.o.Map.TurnLimit; limit > 0 {
			left = float64(max(1, limit-x.o.Round+1))
		}
		if x.sub != nil && x.sub.rushLimit > 0 {
			left = min(left, float64(max(1, x.sub.rushLimit-x.o.Round+1)))
		}
		need := float64(far(x.goal, me.X, me.Y)) / float64(step)
		pull := wt.GoalPullMax * min(1, max(wt.GoalPullMinRatio, 2*need/left))
		if x.sub != nil && x.sub.noFarm && !x.sub.delayWin {
			// Finish promptly while protected allies / defended areas are still intact.
			pull = max(pull, .45)
		}
		w := x.worth(me, me.HP)
		delayForSub := x.sub != nil && x.sub.delayWin && left > need+3
		farmDelay := x.FarmKills && x.canFarm() && (x.sub == nil || !x.sub.noFarm) && left >= need+4
		if delayForSub {
			// Keep walking safely toward the exit, but hold just outside the exit tile until sub goals are done.
			// Keep the hold penalty (-2.5*w) below lord lethal risk (-5*w) so the lord exits rather than dying.
			if far(x.goal, c.X, c.Y) == 0 {
				best -= wt.GoalDelaySubPen * w
			} else if far(x.goal, me.X, me.Y) > 2 {
				best += pull * w * float64(far(x.goal, me.X, me.Y)-far(x.goal, c.X, c.Y))
			}
		} else if farmDelay {
			// Delay stepping onto the exit while the party is safely farming remaining enemies.
			if far(x.goal, c.X, c.Y) == 0 {
				best -= wt.GoalDelayFarmPen * w
			} else {
				best += wt.GoalFarmPull * w * float64(far(x.goal, me.X, me.Y)-far(x.goal, c.X, c.Y))
			}
		} else {
			best += pull * w * float64(far(x.goal, me.X, me.Y)-far(x.goal, c.X, c.Y))
			if far(x.goal, c.X, c.Y) == 0 {
				best += wt.GoalExitBonus * w
			}
			if x.onWay && x.stop == (content.Point{X: c.X, Y: c.Y}) {
				best += pull * w // as far along the whole planned walk as this turn goes
			}
		}
	}
	if x.escort != nil && (x.sub == nil || (x.sub.duelTarget == "" && x.sub.goalArea == nil && !x.sub.protectUrgent)) {
		best += x.weights().EscortPull * x.worth(me, me.HP) * float64(far(x.escort, me.X, me.Y)-far(x.escort, c.X, c.Y))
	}
	if x.kept[content.Point{X: c.X, Y: c.Y}] {
		best -= x.weights().KeptCell * x.worth(me, me.HP)
	}
	if x.goal != nil && !x.pending && far(x.goal, c.X, c.Y) == 0 {
		// Stepping onto the exit ends the battle before enemy phase, so no enemy risk applies on that tile.
		return best
	}
	p := content.Point{X: c.X, Y: c.Y}
	hp := me.HP
	if killID != "" && x.reachOf(killID).has(p) {
		// If we can kill killID from p, its blow won't land next turn.
		hp = min(me.Stats.MaxHP, hp+int(x.strike(killID, me.ID)))
	}
	return best - x.risk(me, p, hp)
}

// stayRisk is what acting with c where me stands adds to the risk of standing there: all of it for a unit that has
// not moved (acting first is staying), and for one that has, what the HP c changes changes. Its own HP is mended
// by c first, and a unit whose fall loses the battle takes the counter c draws at its hardest.
func (x *evaluator) stayRisk(c core.Command) float64 {
	me := x.me
	here := content.Point{X: me.X, Y: me.Y}
	hp := me.HP
	if p, err := x.e.Preview(c); err == nil && p.Healing > 0 && slices.Contains(p.Targets, me.ID) {
		hp = min(me.Stats.MaxHP, hp+p.Healing/max(1, len(p.Targets)))
	}
	if lord(x.e, *me) || slices.Contains(x.vital, me.ID) {
		hp -= x.e.CounterDamage(c)
	}
	r := x.risk(me, here, hp)
	if me.Moved {
		r -= x.risk(me, here, me.HP)
	}
	return r
}

// vitalMargin is the share of its full HP a unit whose fall loses the battle keeps in hand: a cell where the
// blows (one rolling its worst) leave it less is weighed as more and more of a fall.
const vitalMargin = .3

// keptCell is what standing on a goal cell another own unit has to reach costs, in shares of the unit's worth.
const keptCell = 2

// relief is what ending q's harmful statuses is worth, weighed as hinder weighs casting them and on the
// scale a buff is scored on here (a buff of BuffPercent over its two turns is worth that share of q): over
// the turns each status has left (two at most), all of q for confusion, q's own kind of fighting when
// disarmed or sealed, a share of it when rooted or its stats are lowered, or the HP poison and fire take.
// Away from any fight only the bleeding counts.
func (x *evaluator) relief(q *core.UnitView) float64 {
	rules := x.e.Data().Rules
	fighting := x.nearFight(q)
	physical := q.Stats.Attack >= q.Stats.Mind
	whole := x.worth(q, q.HP)
	sum := 0.0
	for k, st := range q.Status {
		if !content.IsHarmful(k, st.Value) || (st.Turns <= 0 && st.Value >= 0) {
			continue
		}
		turns := float64(min(max(st.Turns, 1), 2))
		share := float64(rules.BuffPercent) / 100
		switch k {
		case "poison", "burn":
			pct := map[string]int{"poison": rules.PoisonPercent, "burn": rules.BurnPercent}[k]
			sum += (whole - x.worth(q, q.HP-q.Stats.MaxHP*pct/100)) * turns
			continue
		case "confusion":
			share = 1
		case "disarm":
			share = map[bool]float64{true: 1, false: .1}[physical]
		case "seal":
			share = map[bool]float64{true: .1, false: 1}[physical]
		case "root":
			share = .3
		}
		if fighting {
			sum += share * whole * turns / 2
		}
	}
	return sum
}

// engaged reports whether u meets an opponent by the next turn: one can strike u where it stands, or u can
// strike one. A buff on a unit with nobody in reach either way (across a river, behind a wall) is wasted.
func (x *evaluator) engaged(u *core.UnitView) bool {
	mine := x.reachOf(u.ID)
	for _, v := range x.opponents(u) {
		if x.reachOf(v.ID).has(content.Point{X: u.X, Y: u.Y}) || mine.has(content.Point{X: v.X, Y: v.Y}) {
			return true
		}
	}
	return false
}

// nearFight reports whether an opponent stands within two turns' walk and reach of u.
func (x *evaluator) nearFight(u *core.UnitView) bool {
	_, hi := x.reach(u)
	far := 2*max(1, x.e.Data().Classes[u.Class].Move) + hi
	for _, v := range x.opponents(u) {
		if distance(u.X, u.Y, v.X, v.Y) <= far {
			return true
		}
	}
	return false
}

// escortPull is how much a step nearer the way ahead of a unit walking to a goal is worth, in shares of
// the walker's own worth: as strong as a goal pulls its own unit when time runs short.
const escortPull = .2

func chooseEval(e *core.Engine, o core.Observation, me *core.UnitView, options []core.Command, duels bool) core.Command {
	if r := rankEval(e, o, me, options, duels, Player); len(r) > 0 {
		return r[0].Command
	}
	return options[0]
}

// Scored is a command with the score the evaluator gave it.
type Scored struct {
	Command core.Command
	Score   float64
}

// Rank scores the legal commands of the actor's unit by the weights x, best first (ties keep the engine's
// order). Commands the evaluator rules out are left out; nil when the unit cannot act.
func Rank(e *core.Engine, actor string, x *Eval, duels bool) []Scored {
	defer e.BeginReadCache()()
	o := e.Observe()
	for i := range o.UnitViews {
		if o.UnitViews[i].ID == actor {
			return rankEval(e, o, &o.UnitViews[i], e.LegalActions(actor).Commands, duels, x)
		}
	}
	return nil
}

func rankEval(e *core.Engine, o core.Observation, me *core.UnitView, options []core.Command, duels bool, weights *Eval) []Scored {
	x := &evaluator{Eval: weights, e: e, o: o, me: me, victory: o.Map.VictoryTargets(), vital: content.DefeatTargets(o.Map.Defeat)}
	for _, v := range o.UnitViews {
		if v.HP <= 0 {
			continue
		}
		if v.Faction == "ally" {
			x.allyUnits = append(x.allyUnits, v)
		} else {
			x.enemyUnits = append(x.enemyUnits, v)
		}
	}
	if o.Map != nil {
		addDefendArea := func(areaID int) {
			for _, a := range o.Map.Areas {
				if a.ID == areaID {
					if x.defendCells == nil {
						x.defendCells = map[content.Point]bool{}
					}
					for yy := a.Rect.Y; yy < a.Rect.Y+a.Rect.H; yy++ {
						for xx := a.Rect.X; xx < a.Rect.X+a.Rect.W; xx++ {
							x.defendCells[content.Point{X: xx, Y: yy}] = true
						}
					}
				}
			}
		}
		for _, g := range o.Map.Defeat {
			for _, cond := range g.If {
				if rest, ok := strings.CutPrefix(cond, "at:enemy:"); ok {
					if areaID, err := strconv.Atoi(rest); err == nil {
						addDefendArea(areaID)
					}
				}
			}
		}
		if me.Faction == "ally" {
			for _, ev := range o.Map.Events {
				if o.Executed[ev.ID] || len(o.Fired[ev.ID]) > 0 {
					continue
				}
				harmful := false
				for _, act := range ev.Do {
					if act.Kind == "spawn" {
						for _, sp := range act.Spawns {
							if sp.Side == "" || sp.Side == "enemy" {
								harmful = true
								break
							}
						}
					}
					if harmful {
						break
					}
				}
				if !harmful {
					continue
				}
				for _, cond := range ev.If {
					if rest, ok := strings.CutPrefix(cond, "at:enemy:"); ok {
						if areaID, err := strconv.Atoi(rest); err == nil {
							addDefendArea(areaID)
						}
					}
				}
			}
		}
	}
	x.sub = buildSubPlan(x)
	x.tac = buildTacticalMaps(x)
	marks := e.GoalMarks()
	var cells []content.Point
	for _, n := range marks {
		if n.Win {
			cells = append(cells, n.Cells...)
		}
	}
	for _, m := range marks {
		if !m.Win || m.Unit == "" || len(cells) == 0 {
			continue
		}
		if m.Unit == me.ID {
			x.goal, _ = goalRoute(e, o, me, cells)
			x.pending, x.escort, x.clear, x.kept = m.Pending, nil, nil, nil
			if !x.pending && (x.sub == nil || !x.sub.delayWin) {
				_, way := plan(e, o, me, cells)
				x.stop, x.onWay = farthest(way, options)
			}
			break
		}
		// another unit walks to the goal: keep up with it and clear its way
		for i := range o.UnitViews {
			if v := &o.UnitViews[i]; v.ID == m.Unit && v.Faction == me.Faction && v.HP > 0 && !m.Pending {
				if x.kept == nil {
					x.kept = map[content.Point]bool{}
				}
				for _, p := range cells {
					x.kept[p] = true
				}
				_, way := goalRoute(e, o, v, cells)
				var ahead []content.Point
				ahead, x.clear = escort(e, o, v, way)
				for _, p := range ahead {
					x.kept[p] = true // the stretch it walks next is left free: a bridge or a pass is one cell wide
				}
				if side := beside(o, ahead, x.kept); len(side) > 0 {
					x.escort = walkingFrom(e, o, me, side)
				}
			}
		}
	}
	if x.sub != nil && x.sub.clearGoal {
		x.goal, x.escort, x.clear, x.onWay = nil, nil, nil, false
	}
	if x.weights().VictoryWalkPull > 0 && len(x.victory) > 0 && me.Faction == "ally" && x.goal == nil {
		var bossPts []content.Point
		for _, en := range x.enemyUnits {
			if slices.Contains(x.victory, en.ID) {
				bossPts = append(bossPts, content.Point{X: en.X, Y: en.Y})
			}
		}
		if len(bossPts) > 0 {
			x.victoryWalk = walkingFrom(e, o, me, bossPts)
		}
	}
	if x.sub != nil && (x.sub.rushLimit > 0 || x.sub.goalLeaves) && len(x.sub.goalCells) > 0 && far(x.sub.goalArea, me.X, me.Y) > 0 && !me.Moved {
		if (x.sub.goalLeaves && me.HP*10 >= me.Stats.MaxHP*5) || (!lord(x.e, *me) && !slices.Contains(x.vital, me.ID)) || (x.e.Data().Classes[me.Class].Move >= 6 && me.HP*10 >= me.Stats.MaxHP*7) {
			_, way := plan(e, o, me, x.sub.goalCells)
			if stop, ok := farthest(way, options); ok {
				x.stop, x.onWay = stop, true
			}
		}
	}
	var out []Scored
	var walk *walkGrid
	// If a vital unit / lord hasn't moved yet and stands in enemy threat, check whether a safer move exists.
	canRetreatFirst := false
	if x.SubGoals && !me.Moved && (lord(x.e, *me) || slices.Contains(x.vital, me.ID)) && me.HP*10 < me.Stats.MaxHP*7 {
		hereInc := x.incoming(me, content.Point{X: me.X, Y: me.Y})
		if hereInc > 0 {
			for _, c := range options {
				if c.Kind == "move" && x.incoming(me, content.Point{X: c.X, Y: c.Y}) < hereInc {
					canRetreatFirst = true
					break
				}
			}
		}
	}
	for _, c := range options {
		s, ok := 0.0, true
		switch c.Kind {
		case "attack", "skill", "item":
			if x.onWay {
				ok = false // a unit walking to its goal walks first and acts where it stops
				break
			}
			if canRetreatFirst && (c.Kind == "item" || c.Kind == "skill") && c.Target == me.ID {
				ok = false // step to safety first, then self-heal/self-buff
				break
			}
			s, ok = x.action(c, duels)
			if ok {
				s -= x.stayRisk(c)
				if !me.Moved {
					s += x.positionBonus(content.Point{X: me.X, Y: me.Y})
					if x.sub != nil && x.sub.goalArea != nil && far(x.sub.goalArea, me.X, me.Y) == 0 {
						holdBonus := 10 * x.worth(me, me.HP)
						if lord(x.e, *me) || slices.Contains(x.vital, me.ID) {
							holdBonus = 2.5 * x.worth(me, me.HP)
						}
						s += holdBonus // hold an uncaptured objective area while acting
					}
				}
			}
		case "move":
			if !duels && e.DuelAt(me.ID, c.X, c.Y) != "" {
				ok = false
				break
			}
			if walk == nil {
				walk = walking(e, o, me)
			}
			s = x.move(c, walk, duels)
		case "wait":
			here := content.Point{X: me.X, Y: me.Y}
			waitPen := -.5
			if !lord(x.e, *me) && !slices.Contains(x.vital, me.ID) && me.HP*10 >= me.Stats.MaxHP*6 {
				waitPen = -1.5
			}
			s = waitPen + x.positionBonus(here) - x.risk(me, here, me.HP)
			if x.sub != nil && x.sub.goalArea != nil && far(x.sub.goalArea, me.X, me.Y) == 0 {
				holdBonus := 10 * x.worth(me, me.HP)
				if lord(x.e, *me) || slices.Contains(x.vital, me.ID) {
					holdBonus = 2.5 * x.worth(me, me.HP)
				}
				s += holdBonus // hold an uncaptured objective area until its flag triggers
			}
		default:
			ok = false
		}
		if ok && c.Kind != "move" && !me.Moved && x.kept[content.Point{X: me.X, Y: me.Y}] {
			s -= x.weights().KeptCell * x.worth(me, me.HP) // staying on the cell another unit has to reach
		}
		if ok {
			out = append(out, Scored{c, s})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Score > out[j].Score })
	return out
}
