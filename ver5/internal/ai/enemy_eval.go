package ai

import (
	"math"
	"strconv"
	"strings"
	"sync"

	"srpg/internal/content"
	"srpg/internal/core"
)

// chooseEnemyEval picks the best legal command for an enemy unit using tactical evaluation
// parameterized by EnemyWeights (from EnemyWeightNet), while strictly honoring stage policies
// (hold, react, flee, run, march, DuelFirst, UseItems).
func chooseEnemyEval(e *core.Engine, o core.Observation, me *core.UnitView, options []core.Command, duels bool, wt EnemyWeights) core.Command {
	// Strict react gate: never wake before an opponent enters reach.
	if me.Policy == "react" && !inReach(e, o, me) {
		return core.Command{Kind: "wait", Actor: me.ID}
	}

	ev := newEnemyEvaluator(e, o, me, wt)
	dry := spentCaster(e, me)
	prefer := e.Data().Classes[me.Class].Prefer
	spells := offense(e, me)
	scheme := prefer == content.KindStatus && schemes(e, o, me, options)
	reaches := sync.OnceValue(func() bool { return casts(e, o, me, options, spells) })

	var walk, goal, invadeWalk, prioWalk *walkGrid
	var stop content.Point
	onWay := false

	best := options[0]
	score := -1e9
	ties := 0

	here := content.Point{X: me.X, Y: me.Y}
	hereRisk := ev.tileRisk(here)
	hereTerrain := ev.terrainScore(here)

	for _, c := range options {
		s := -1e6
		switch c.Kind {
		case "attack", "skill":
			if content.Leaves(me.Policy) {
				continue // fleeing/running units never stop to fight
			}
			if duels && me.DuelFirst && e.DuelPending(me.ID, c.Target) {
				continue // duel partner is met in a duel, not struck from afar
			}
			p, err := e.Preview(c)
			if err != nil {
				continue
			}
			s = ev.scoreCombat(c, p, prefer, dry, scheme, reaches)
			if s > 0 && !me.Moved {
				// Mildly prefer staying on good terrain; only bosses heavily weigh staying risk before attacking.
				s += hereTerrain*0.3 - hereRisk*0.25
			}

		case "item":
			if !me.UseItems || me.Policy == "run" {
				continue
			}
			p, err := e.Preview(c)
			if err != nil {
				continue
			}
			s = ev.scoreItem(c, p)
			if s > 0 && !me.Moved {
				s += hereTerrain*0.3 - hereRisk*0.25
			}

		case "move":
			if !duels && e.DuelAt(me.ID, c.X, c.Y) != "" {
				continue
			}
			if duels && me.DuelFirst {
				duelHit := false
				for _, v := range ev.allies {
					if e.DuelPending(me.ID, v.ID) && distance(c.X, c.Y, v.X, v.Y) == 1 {
						s = 1500
						duelHit = true
						break
					}
				}
				if duelHit {
					break
				}
			}
			// Strict policy movement for flee/run and march.
			if content.Leaves(me.Policy) {
				if goal == nil {
					var way []content.Point
					goal, way = plan(e, o, me, o.Map.GoalCells(me.Goal, me.GoalArea))
					stop, onWay = farthest(way, options)
				}
				s = float64(far(goal, me.X, me.Y)-far(goal, c.X, c.Y))*3 - 0.1 - 0.01*float64(distance(me.X, me.Y, c.X, c.Y))
				if onWay && stop == (content.Point{X: c.X, Y: c.Y}) {
					s += 3
				}
				break
			}
			if me.Policy == "march" {
				if goal == nil {
					var way []content.Point
					goal, way = plan(e, o, me, o.Map.GoalCells(me.Goal, me.GoalArea))
					stop, onWay = farthest(way, options)
				}
				prog := float64(far(goal, me.X, me.Y)-far(goal, c.X, c.Y))*3.0 - 0.1 - 0.01*float64(distance(me.X, me.Y, c.X, c.Y))
				if onWay && stop == (content.Point{X: c.X, Y: c.Y}) {
					prog += 3.0
				}
				// While marching, still take tactical attack-positioning and light risk awareness into account.
				pt := content.Point{X: c.X, Y: c.Y}
				moveAtk := ev.bestStrikeFrom(pt, duels, spells)
				if moveAtk > 0 {
					s = moveAtk*wt.MoveAttackDiscount + prog*0.5 + ev.terrainScore(pt) - ev.tileRisk(pt)*0.5
				} else {
					s = prog + ev.terrainScore(pt)*0.5 - ev.tileRisk(pt)*0.25
				}
				break
			}
			if dry {
				// Dry caster steps away from danger instead of walking into melee.
				pt := content.Point{X: c.X, Y: c.Y}
				s = -1.0 + ev.terrainScore(pt) - ev.tileRisk(pt)
				break
			}
			if walk == nil {
				walk = walking(e, o, me)
			}
			if len(ev.invadeCells) > 0 && invadeWalk == nil {
				invadeWalk = walkingFrom(e, o, me, ev.invadeCells)
			}
			if len(ev.prioSeeds) > 0 && prioWalk == nil {
				prioWalk = walkingFrom(e, o, me, ev.prioSeeds)
			}
			s = ev.scoreMove(c, walk, invadeWalk, prioWalk, duels, spells)

		case "wait":
			s = -1.0 + hereTerrain - hereRisk
			if ev.isInvadeCell(here) {
				s += 60.0 * wt.GoalBlockWeight
			}
		}

		if s > score {
			score, best, ties = s, c, 1
		} else if s == score {
			ties++
			if tieBreak(o, me.ID, ties)%uint64(ties) == 0 {
				best = c
			}
		}
	}
	return best
}

type enemyEvaluator struct {
	e  *core.Engine
	o  core.Observation
	me *core.UnitView
	wt EnemyWeights

	allies         []core.UnitView
	enemies        []core.UnitView
	allyByID       map[string]*core.UnitView
	enemyByID      map[string]*core.UnitView
	allyVital      map[string]bool
	allyHealer     map[string]bool
	allyRunner     map[string]bool
	enemyBoss      map[string]bool
	invadeCells    []content.Point
	invadeSet      map[content.Point]bool
	allyGoalCells  []content.Point
	prioSeeds      []content.Point
	allyThreatDmg  map[content.Point]float64
	allyThreatCnt  map[content.Point]int
	allyFocusReach map[string]int
	meIsBoss       bool
	meIsRanged     bool
	mePower        float64
	meFamily       string
}

func newEnemyEvaluator(e *core.Engine, o core.Observation, me *core.UnitView, wt EnemyWeights) *enemyEvaluator {
	ev := &enemyEvaluator{
		e:              e,
		o:              o,
		me:             me,
		wt:             wt,
		allyByID:       make(map[string]*core.UnitView, 16),
		enemyByID:      make(map[string]*core.UnitView, 24),
		allyVital:      map[string]bool{},
		allyHealer:     map[string]bool{},
		allyRunner:     map[string]bool{},
		enemyBoss:      map[string]bool{},
		invadeSet:      map[content.Point]bool{},
		allyThreatDmg:  map[content.Point]float64{},
		allyThreatCnt:  map[content.Point]int{},
		allyFocusReach: map[string]int{},
		mePower:        float64(max(1, max(me.Stats.Attack, me.Stats.Mind))),
		meFamily:       e.Data().Classes[me.Class].Family,
	}

	cls := e.Data().Classes[me.Class]
	if cls.Prefer == content.KindMagic || cls.Prefer == content.KindStatus || cls.Prefer == content.KindHeal || cls.Range > 1 {
		ev.meIsRanged = true
	}

	if o.Map != nil {
		for _, id := range o.Map.VictoryTargets() {
			ev.enemyBoss[id] = true
		}
		for _, id := range content.DefeatTargets(o.Map.Defeat) {
			ev.allyVital[id] = true
		}
		for _, g := range o.Map.Defeat {
			for _, cond := range g.If {
				if rest, ok := strings.CutPrefix(cond, "at:enemy:"); ok {
					if areaID, err := strconv.Atoi(rest); err == nil {
						for _, a := range o.Map.Areas {
							if a.ID == areaID {
								for yy := a.Rect.Y; yy < a.Rect.Y+a.Rect.H; yy++ {
									for xx := a.Rect.X; xx < a.Rect.X+a.Rect.W; xx++ {
										pt := content.Point{X: xx, Y: yy}
										if !ev.invadeSet[pt] {
											ev.invadeSet[pt] = true
											ev.invadeCells = append(ev.invadeCells, pt)
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
	ev.meIsBoss = ev.enemyBoss[me.ID]

	for _, m := range e.GoalMarks() {
		if m.Win {
			ev.allyGoalCells = append(ev.allyGoalCells, m.Cells...)
			if m.Unit != "" {
				ev.allyRunner[m.Unit] = true
			}
		}
	}

	for i := range o.UnitViews {
		u := o.UnitViews[i]
		if u.HP <= 0 {
			continue
		}
		if u.Faction == "enemy" {
			ev.enemies = append(ev.enemies, u)
		} else {
			ev.allies = append(ev.allies, u)
		}
	}
	for i := range ev.enemies {
		u := &ev.enemies[i]
		ev.enemyByID[u.ID] = u
	}
	for i := range ev.allies {
		u := &ev.allies[i]
		ev.allyByID[u.ID] = u
		if lord(e, *u) {
			ev.allyVital[u.ID] = true
		}
		for _, sk := range u.Skills {
			if sd, ok := e.Data().Skills[sk]; ok && sd.Kind == content.KindHeal {
				ev.allyHealer[u.ID] = true
				break
			}
		}
		if ev.allyVital[u.ID] || ev.allyRunner[u.ID] || ev.allyHealer[u.ID] || u.HP*2 < u.Stats.MaxHP {
			ev.prioSeeds = append(ev.prioSeeds, content.Point{X: u.X, Y: u.Y})
		}
	}
	if len(ev.allyGoalCells) > 0 {
		ev.prioSeeds = append(ev.prioSeeds, ev.allyGoalCells...)
	}

	// Precompute ally threat map against me (only for allies close enough to reach me's move envelope).
	meMove := e.Data().Classes[me.Class].Move
	for _, al := range ev.allies {
		alCls := e.Data().Classes[al.Class]
		maxReach := meMove + alCls.Move + max(2, alCls.Range) + 2
		if distance(me.X, me.Y, al.X, al.Y) > maxReach {
			continue
		}
		dmg := e.Strike(al.ID, me.ID)
		if dmg <= 0 {
			continue
		}
		for _, pt := range e.Threat(al.ID) {
			ev.allyThreatDmg[pt] += dmg
			ev.allyThreatCnt[pt]++
		}
	}

	// Precompute focus-fire reach: how many other unacted enemies are close enough to strike each ally.
	for _, en := range ev.enemies {
		if en.ID == me.ID || en.Done {
			continue
		}
		moveR := e.Data().Classes[en.Class].Move + 2
		if en.Policy == "hold" {
			moveR = 2
		}
		for _, al := range ev.allies {
			if distance(en.X, en.Y, al.X, al.Y) <= moveR {
				ev.allyFocusReach[al.ID]++
			}
		}
	}

	return ev
}

func (ev *enemyEvaluator) isInvadeCell(pt content.Point) bool {
	return ev.invadeSet[pt]
}

func (ev *enemyEvaluator) targetPriority(al *core.UnitView) float64 {
	if al == nil {
		return 1.0
	}
	p := 1.0
	if ev.allyVital[al.ID] {
		p *= ev.wt.LordHuntWeight
	}
	if ev.allyHealer[al.ID] {
		p *= ev.wt.HealerHuntWeight
	}
	if ev.allyRunner[al.ID] {
		p *= max(1.0, ev.wt.GoalBlockWeight)
	}
	return p
}

func (ev *enemyEvaluator) tileRisk(pt content.Point) float64 {
	dmg := ev.allyThreatDmg[pt]
	if dmg <= 0 {
		return 0
	}
	if r := ev.me.Rank; ev.me.Policy == "assault" && !ev.meIsBoss && (r == "" || r == "rabble" || r == "recruit" || r == "troop") {
		dmg *= 0.5 // assaulting rank and file press on instead of holding back from reach
	}
	riskMult := 1.0
	if ev.meIsBoss {
		riskMult = ev.wt.BossRiskMult
	}
	hp := float64(max(1, ev.me.HP))
	risk := dmg * ev.wt.SurvRiskWeight * riskMult
	if dmg >= hp*0.92 {
		// Lethal exposure penalty: scales with remaining HP and BossRiskMult.
		risk += hp * ev.wt.LethalRiskWeight * riskMult
	} else if dmg >= hp*0.60 {
		risk += (dmg - hp*0.60) * ev.wt.LethalRiskWeight * 0.45 * riskMult
	}
	return risk
}

func (ev *enemyEvaluator) terrainScore(pt content.Point) float64 {
	if ev.o.Map == nil || pt.X < 0 || pt.Y < 0 || pt.X >= ev.o.Map.Width || pt.Y >= ev.o.Map.Height {
		return 0
	}
	cell := ev.e.Cell(pt.X, pt.Y)
	tf := ev.e.Data().Move(ev.meFamily, cell, false).Factor
	score := (tf - 1.0) * 60.0 * ev.wt.TerrainDefWeight
	props := ev.e.CellProps(pt.X, pt.Y)
	if props.RestHP < 0 {
		if burnDmg := float64(ev.e.GroundTollAt(ev.me.ID, pt.X, pt.Y)); burnDmg > 0 {
			score -= burnDmg * (0.6 + ev.wt.TerrainDefWeight)
		}
	} else if props.RestHP > 0 && ev.me.HP < ev.me.Stats.MaxHP {
		heal := float64(min(ev.me.Stats.MaxHP-ev.me.HP, ev.me.Stats.MaxHP*props.RestHP/100))
		score += heal * 0.4 * ev.wt.TerrainDefWeight
	}
	return score
}

const enemyRejectScore = -1e6

// healCostShare is how much of MPCostPenalty a heal pays: 0.25 a point against the 0.30 of other spells.
const healCostShare = 0.25 / 0.30

func (ev *enemyEvaluator) scoreCombat(c core.Command, p core.Preview, prefer string, dry, scheme bool, reaches func() bool) float64 {
	wt := ev.wt
	me := ev.me

	if c.Kind == "skill" {
		skill := ev.e.Data().Skills[c.Skill]
		switch {
		case skill.Kind == content.KindStatus && me.Stats.Mind > me.Stats.Attack:
			raw := ev.scoreStatus(skill, p)
			if raw <= 0 {
				return enemyRejectScore
			}
			s := raw * wt.StatusWeight
			if prefer == content.KindStatus {
				s *= 1.8
			}
			return s

		case skill.Effect == "heal":
			s := ev.scoreHeal(p, prefer)
			if s <= 0 {
				return enemyRejectScore
			}
			if (prefer == content.KindMagic || prefer == content.KindStatus) && reaches() {
				// Offensive casters only heal when target is critically low or a boss.
				bossLow := false
				for _, tid := range p.Targets {
					if u := ev.enemyByID[tid]; u != nil && (ev.enemyBoss[tid] || u.HP*3 < u.Stats.MaxHP) {
						bossLow = true
						break
					}
				}
				if !bossLow {
					return enemyRejectScore
				}
			}
			return s

		case skill.Effect == "cure":
			raw := relieve(ev.e, ev.o, me, p, prefer)
			if raw <= 0 {
				return enemyRejectScore
			}
			return raw * wt.HealWeight

		case skill.Effect == "meditate":
			if dry && (me.HP-ev.e.HPCost(me.ID, c.Skill))*5 > me.Stats.MaxHP {
				return 35
			}
			return enemyRejectScore

		case skill.Effect == "counter":
			if me.Status["counter"].Turns == 0 {
				for _, al := range ev.allies {
					if distance(me.X, me.Y, al.X, al.Y) <= 2 {
						return 38
					}
				}
			}
			return enemyRejectScore

		case skill.Kind == content.KindBuff:
			return ev.scoreBuff(skill, p, prefer)
		}

		// Offensive magic while a schemer still has a live status spell
		if skill.Kind == content.KindMagic && scheme {
			return enemyRejectScore
		}
	}

	// Damage evaluation (physical attack or offensive magic/skill)
	totalVal := 0.0
	hits := 0
	for _, tid := range p.Targets {
		al := ev.allyByID[tid]
		if al == nil || al.HP <= 0 {
			continue
		}
		hits++
		baseDmg := float64(p.Damage[tid])
		if baseDmg <= 0 && len(p.Targets) == 1 {
			baseDmg = float64(p.MaxDamage) * 0.75
		}
		critDmg := float64(p.CritDamage[tid])
		if critDmg <= baseDmg {
			critDmg = baseDmg * 1.5
		}
		hitP := clampF(p.Hit/100.0, 0, 1)
		critP := clampF(p.Crit/100.0, 0, 1)
		dblP := clampF(p.Double/100.0, 0, 1)
		expHit := baseDmg*(1-critP) + critDmg*critP
		expDmg := expHit * hitP * (1 + dblP)
		effDmg := min(expDmg, float64(al.HP))

		prio := ev.targetPriority(al)
		val := effDmg * prio

		// Kill confirmation bonus
		if expDmg >= float64(al.HP)*0.95 {
			killMult := wt.KillBonus
			if ev.allyVital[al.ID] {
				killMult *= 2.2 // lethal blow on player's lord wins immediately!
			}
			val += float64(al.HP) * killMult * prio * hitP
		} else {
			// Focus-fire bonus: wounded targets or targets reachable by other unacted enemies
			hpR := float64(al.HP) / float64(max(1, al.Stats.MaxHP))
			focus := 0.0
			if hpR < 0.75 {
				focus += (1.0 - hpR) * wt.FocusFireBonus
			}
			if reachCnt := ev.allyFocusReach[al.ID]; reachCnt > 0 {
				focus += min(0.8, 0.25*float64(reachCnt)) * wt.FocusFireBonus
			}
			val *= (1.0 + focus)
		}
		totalVal += val
	}

	if hits == 0 {
		return enemyRejectScore
	}
	if hits > 1 {
		totalVal *= 1.0 + float64(hits-1)*wt.AOEBonus
	}
	totalVal -= float64(p.Cost) * wt.MPCostPenalty

	// Prefer magic slightly for magic-preferring classes
	if c.Kind == "skill" && ev.e.Data().Skills[c.Skill].Kind == content.KindMagic && prefer == content.KindMagic && totalVal > 0 {
		totalVal *= 1.25
	}

	// Expected counterattack penalty on plain attacks (when target is likely to survive and counter)
	if c.Kind == "attack" {
		if al := ev.allyByID[c.Target]; al != nil && al.HP > 0 {
			expDmg := float64(p.Damage[al.ID]) * clampF(p.Hit/100.0, 0, 1)
			if expDmg < float64(al.HP) && ev.e.CanStrikeFrom(al.ID, content.Point{X: al.X, Y: al.Y}, me.X, me.Y) {
				cntDmg := ev.e.Strike(al.ID, me.ID)
				survProb := clampF(1.0-expDmg/float64(max(1, al.HP)), 0.15, 1.0)
				totalVal -= cntDmg * survProb * wt.CounterWeight
			}
		}
	}

	return totalVal
}

func (ev *enemyEvaluator) scoreStatus(skill content.Skill, p core.Preview) float64 {
	sum := 0.0
	for _, tid := range p.Targets {
		al := ev.allyByID[tid]
		if al == nil || al.HP <= 0 || al.Status[skill.Effect].Turns > 0 {
			continue
		}
		b := burden(ev.e, ev.o, *al, skill.Effect, skill.Duration)
		sum += b * ev.targetPriority(al)
	}
	if sum <= 0 {
		return enemyRejectScore
	}
	return sum*clampF(p.Hit/100.0, 0, 1) - float64(p.Cost)*ev.wt.MPCostPenalty
}

func (ev *enemyEvaluator) scoreHeal(p core.Preview, prefer string) float64 {
	sum := 0.0
	for _, tid := range p.Targets {
		u := ev.enemyByID[tid]
		if u == nil || u.HP <= 0 {
			continue
		}
		worn := u.HP*4 < u.Stats.MaxHP*3
		if prefer == content.KindMagic || prefer == content.KindStatus {
			worn = u.HP*2 < u.Stats.MaxHP
		}
		if !worn {
			continue
		}
		h := float64(min(p.Healing/max(1, len(p.Targets)), u.Stats.MaxHP-u.HP))
		if ev.enemyBoss[u.ID] {
			h *= ev.wt.BossHealMult
		} else if u.HP*3 < u.Stats.MaxHP {
			h *= 1.35
		}
		sum += h
	}
	if sum <= 0 {
		return enemyRejectScore
	}
	s := sum*clampF(p.Hit/100.0, 0, 1)*ev.wt.HealWeight - float64(p.Cost)*ev.wt.MPCostPenalty*healCostShare
	if prefer == content.KindHeal {
		s += 45.0 // healers prioritize healing over moving
	}
	return s
}

func buffAlreadyActive(u *core.UnitView, skill content.Skill) bool {
	if skill.Effect == "refill" {
		return u.MP >= u.Stats.MaxMP
	}
	var keys []string
	if skill.Effect == "swift" {
		keys = []string{"attack", "speed"}
	} else {
		keys = strings.Split(skill.Effect, "+")
	}
	minTurns := 2
	if skill.Duration <= 1 || skill.PrepConsume {
		minTurns = 1
	}
	for _, k := range keys {
		if u.Status[k].Turns < minTurns {
			return false
		}
	}
	return len(keys) > 0
}

func (ev *enemyEvaluator) minPrimarySpellCost(prefer string) int {
	best := 0
	for _, sid := range ev.me.Skills {
		sk := ev.e.Data().Skills[sid]
		isPrimary := (prefer == content.KindMagic && sk.Kind == content.KindMagic) ||
			(prefer == content.KindStatus && (sk.Kind == content.KindStatus || sk.Kind == content.KindMagic)) ||
			(prefer == content.KindHeal && sk.Effect == "heal")
		if !isPrimary || sk.Mode == content.ModeSelf {
			continue
		}
		c := ev.e.SkillCost(ev.me.ID, sid)
		if c > 0 && (best == 0 || c < best) {
			best = c
		}
	}
	return best
}

func (ev *enemyEvaluator) canStrikeAnyAllyNow(extraRange int) bool {
	me := ev.me
	cls := ev.e.Data().Classes[me.Class]
	reach := max(1, cls.Range) + extraRange
	if !me.Moved && me.Policy != "hold" {
		reach += cls.Move
	}
	for _, al := range ev.allies {
		if al.HP > 0 && distance(me.X, me.Y, al.X, al.Y) <= reach {
			return true
		}
	}
	return false
}

func (ev *enemyEvaluator) scoreBuff(skill content.Skill, p core.Preview, prefer string) float64 {
	me := ev.me
	// 1-turn attack-prep skills (cross_shot, snipe, deadly, etc.) are wasted if nobody is in strike reach this turn.
	if skill.PrepConsume {
		extra := 0
		if skill.Effect == "range" {
			extra = int(skill.Coeff)
		}
		if !ev.canStrikeAnyAllyNow(extra) {
			return enemyRejectScore
		}
	}
	// Reserve MP for primary offense/status/heal spells when the caster is running low.
	remMP := me.MP - p.Cost
	mpRatio := clampF(float64(remMP)/float64(max(1, me.Stats.MaxMP)), 0, 1)
	primaryCost := ev.minPrimarySpellCost(prefer)

	sum := 0.0
	anyThreat := false
	for _, tid := range p.Targets {
		u := ev.enemyByID[tid]
		if u == nil || u.HP <= 0 || buffAlreadyActive(u, skill) {
			continue
		}
		pt := content.Point{X: u.X, Y: u.Y}
		inDanger := ev.allyThreatDmg[pt] > 0
		if inDanger {
			anyThreat = true
		}
		// Only valuable if the buffed enemy is under threat or within imminent combat reach.
		near := inDanger
		if !near {
			uCls := ev.e.Data().Classes[u.Class]
			limit := max(4, uCls.Range+2)
			if u.Policy != "hold" {
				limit = min(6, uCls.Move+max(2, uCls.Range)+1)
			}
			for _, al := range ev.allies {
				if distance(u.X, u.Y, al.X, al.Y) <= limit {
					near = true
					break
				}
			}
		}
		if !near {
			continue
		}
		val := float64(max(u.Stats.Attack, u.Stats.Mind)) * 0.35
		if skill.Effect == "refill" {
			// MP supply only makes sense when the recipient actually lacks MP.
			missing := u.Stats.MaxMP - u.MP
			if missing < 12 || u.MP*2 >= u.Stats.MaxMP {
				continue
			}
			val = float64(missing) * 1.2
		}
		if ev.enemyBoss[u.ID] {
			val *= 1.4
		}
		if inDanger {
			val *= ev.wt.BuffThreatBonus
		}
		sum += val
	}
	if sum <= 0 {
		return enemyRejectScore
	}
	// Do not starve a caster's primary combat/heal spells for a non-emergency buff.
	reserve := int(math.Round(float64(primaryCost) * ev.wt.BuffMPReserveMult))
	if primaryCost > 0 && remMP < reserve && !anyThreat {
		return enemyRejectScore
	}
	mpScale := ev.wt.BuffMPBase + ev.wt.BuffMPAbundance*mpRatio
	return sum*ev.wt.BuffWeight*mpScale - float64(p.Cost)*ev.wt.MPCostPenalty
}

func (ev *enemyEvaluator) scoreItem(c core.Command, p core.Preview) float64 {
	u := ev.enemyByID[c.Target]
	if u == nil || u.HP <= 0 {
		return enemyRejectScore
	}
	need := u.Stats.MaxHP - u.HP
	if need < 80 && u.HP*2 >= u.Stats.MaxHP {
		return enemyRejectScore
	}
	heal := float64(min(p.Healing, need))
	if heal <= 0 {
		return enemyRejectScore
	}
	s := heal * ev.wt.ItemHealWeight
	if ev.enemyBoss[u.ID] && u.HP*2 < u.Stats.MaxHP {
		s *= ev.wt.BossHealMult
	}
	return s
}

// bestStrikeFrom estimates the best attack/spell value me could land right after moving to pt.
func (ev *enemyEvaluator) bestStrikeFrom(pt content.Point, duels bool, spells []string) float64 {
	best := 0.0
	me := ev.me
	for i := range ev.allies {
		al := &ev.allies[i]
		canHit := ev.e.CanStrikeFrom(me.ID, pt, al.X, al.Y) && !(duels && me.DuelFirst && ev.e.DuelPending(me.ID, al.ID))
		if !canHit {
			for _, id := range spells {
				if ev.e.CanCastFrom(me.ID, id, pt, al.X, al.Y) {
					canHit = true
					break
				}
			}
		}
		if !canHit {
			continue
		}
		dmg := ev.e.Strike(me.ID, al.ID)
		if dmg <= 0 {
			dmg = ev.mePower * 0.5
		}
		eff := min(dmg, float64(al.HP))
		prio := ev.targetPriority(al)
		val := eff * prio
		if dmg >= float64(al.HP)*0.95 {
			killMult := ev.wt.KillBonus
			if ev.allyVital[al.ID] {
				killMult *= 2.2
			}
			val += float64(al.HP) * killMult * prio
		} else {
			hpR := float64(al.HP) / float64(max(1, al.Stats.MaxHP))
			if hpR < 0.75 {
				val *= 1.0 + (1.0-hpR)*ev.wt.FocusFireBonus
			}
		}
		if val > best {
			best = val
		}
	}
	return best
}

func (ev *enemyEvaluator) scoreMove(c core.Command, walk, invadeWalk, prioWalk *walkGrid, duels bool, spells []string) float64 {
	wt := ev.wt
	me := ev.me
	pt := content.Point{X: c.X, Y: c.Y}

	// 1. Invade-area win condition (e.g. enemy wins by reaching defense area)
	if ev.isInvadeCell(pt) {
		return 500.0*wt.GoalBlockWeight + ev.terrainScore(pt) - ev.tileRisk(pt)*0.3
	}

	// 2. Immediate follow-up strike potential from destination tile
	strikeVal := ev.bestStrikeFrom(pt, duels, spells)

	// 3. Approach progress toward nearest ally / priority targets / invade area
	approach := float64(far(walk, me.X, me.Y)-far(walk, c.X, c.Y)) * 10.0 * wt.ApproachWeight
	if prioWalk != nil {
		approach += float64(far(prioWalk, me.X, me.Y)-far(prioWalk, c.X, c.Y)) * 5.0 * wt.ApproachWeight
	}
	if invadeWalk != nil {
		approach += float64(far(invadeWalk, me.X, me.Y)-far(invadeWalk, c.X, c.Y)) * 14.0 * wt.GoalBlockWeight
	}

	// 4. Cohesion: mild bonus for staying within 1-3 tiles of fellow enemies (never overrides advancing)
	nearFriends := 0
	for _, en := range ev.enemies {
		if en.ID == me.ID {
			continue
		}
		if d := distance(c.X, c.Y, en.X, en.Y); d >= 1 && d <= 3 {
			nearFriends++
		}
	}
	cohesion := float64(min(3, nearFriends)) * 2.5 * wt.CohesionWeight

	// 5. Ranged/caster kiting: prefer staying at distance >= 2 from nearest ally when still able to strike
	rangeBonus := 0.0
	if ev.meIsRanged && strikeVal > 0 {
		minD := 999
		for _, al := range ev.allies {
			if d := distance(c.X, c.Y, al.X, al.Y); d < minD {
				minD = d
			}
		}
		if minD == 1 {
			rangeBonus = -18.0 * wt.RangeKeepWeight
		} else if minD >= 2 && minD <= 3 {
			rangeBonus = 10.0 * wt.RangeKeepWeight
		}
	}

	// 6. Combine strike vs approach + terrain + cohesion - risk (risk scaled gently so grunts press the attack)
	if strikeVal > 0 {
		return strikeVal*wt.MoveAttackDiscount + 0.15*math.Max(0, approach) + cohesion + rangeBonus + ev.terrainScore(pt)*0.4 - ev.tileRisk(pt)*0.4
	}
	return approach - 0.1 + cohesion + ev.terrainScore(pt)*0.3 - ev.tileRisk(pt)*0.35
}
