package ai

import (
	"slices"

	"srpg/internal/content"
	"srpg/internal/core"
)

// tacticalMaps holds spatial influence maps built once per unit decision in rankEval:
// ally cohesion, focus-fire priority, lord screening, and terrain suitability.
type tacticalMaps struct {
	allies      []core.UnitView
	lordPos     []content.Point
	lordThreats []core.UnitView
	focusMult   map[string]float64 // enemy ID -> focus-fire multiplier (>= 1.0)
	meFamily    string
	canHeal     bool
}

func buildTacticalMaps(x *evaluator) *tacticalMaps {
	tm := &tacticalMaps{
		focusMult: map[string]float64{},
		meFamily:  x.e.Data().Classes[x.me.Class].Family,
		canHeal:   x.canHealAlly(x.me),
	}
	for _, u := range x.o.UnitViews {
		if u.HP <= 0 || u.Faction != x.me.Faction {
			continue
		}
		if u.ID != x.me.ID {
			tm.allies = append(tm.allies, u)
		}
		if lord(x.e, u) || slices.Contains(x.vital, u.ID) {
			tm.lordPos = append(tm.lordPos, content.Point{X: u.X, Y: u.Y})
		}
	}

	opps := x.opponents(x.me)
	// Identify enemies that can actually threaten the lord/vital units next turn.
	for _, v := range opps {
		reach := x.reachOf(v.ID)
		near := false
		for _, lp := range tm.lordPos {
			if reach.has(lp) || distance(v.X, v.Y, lp.X, lp.Y) <= 4 {
				near = true
				break
			}
		}
		if near {
			tm.lordThreats = append(tm.lordThreats, v)
		}

		// Focus-fire multiplier: wounded enemies, victory targets, lord-threats, and enemies engaged by allies.
		mult := 1.0
		hpRatio := float64(v.HP) / float64(max(1, v.Stats.MaxHP))
		if hpRatio < 0.85 {
			mult += 0.25 * (1.0 - hpRatio)
		}
		if slices.Contains(x.victory, v.ID) && !(x.FarmKills && x.canFarm() && !near) {
			mult += 0.30
		}
		if near {
			mult += 0.15
		}
		engagedAllies := 0
		for _, a := range tm.allies {
			if !a.AI && distance(a.X, a.Y, v.X, v.Y) <= 2 {
				engagedAllies++
			}
		}
		if engagedAllies > 0 {
			mult += min(0.25, 0.12*float64(engagedAllies))
		}
		tm.focusMult[v.ID] = mult
	}
	return tm
}

// positionBonus scores the tactical quality of standing at p:
// terrain suitability, ally cohesion (avoiding scattering), lord screening (front-line body-blocking),
// and moving toward wounded allies when the actor can heal.
func (x *evaluator) positionBonus(p content.Point) float64 {
	if x.tac == nil {
		return 0
	}
	me := x.me
	w := x.worth(me, me.HP)
	bonus := 0.0

	// 1. Dynamic terrain factor & hazard penalty (uses live engine cell including fire/wet/rubble marks).
	if p.X >= 0 && p.Y >= 0 && p.X < x.o.Map.Width && p.Y < x.o.Map.Height {
		cell := x.e.Cell(p.X, p.Y)
		tf := x.e.Data().Move(x.tac.meFamily, cell, false).Factor
		if tf != 1.0 {
			bonus += 0.06 * w * (tf - 1.0)
		}
		props := x.e.CellProps(p.X, p.Y)
		if props.RestHP < 0 {
			if burnDmg := x.e.GroundTollAt(me.ID, p.X, p.Y); burnDmg > 0 {
				bonus -= x.worth(me, min(me.HP, burnDmg))
			}
		}
		if blaze := x.e.Data().States[string(cell.State)].Blaze; blaze > 0 {
			bonus -= 0.04 * w * blaze
		}
	}

	// 2. Ally cohesion: stay within mutual support distance (1..3) of allies to avoid scattering.
	nearAllies := 0
	for _, a := range x.tac.allies {
		d := distance(p.X, p.Y, a.X, a.Y)
		if d >= 1 && d <= 3 {
			nearAllies++
		}
	}
	if nearAllies > 0 {
		bonus += 0.025 * w * float64(min(nearAllies, 3))
	}

	// 3. Lord & defend-area screen / body-block map: non-vital units standing between vital targets/defend cells and threats.
	isVital := lord(x.e, *me) || slices.Contains(x.vital, me.ID)
	if !isVital && len(x.tac.lordPos) > 0 && len(x.tac.lordThreats) > 0 {
		screen := 0.0
		for _, lp := range x.tac.lordPos {
			dLord := distance(p.X, p.Y, lp.X, lp.Y)
			if dLord < 1 || dLord > 3 {
				continue
			}
			for _, v := range x.tac.lordThreats {
				dEnemyLord := distance(v.X, v.Y, lp.X, lp.Y)
				dEnemyMe := distance(v.X, v.Y, p.X, p.Y)
				if dEnemyMe < dEnemyLord {
					screen = max(screen, 0.04*w)
					if dEnemyMe == 1 {
						screen = max(screen, 0.07*w)
					}
				}
			}
		}
		bonus += screen
	}
	if len(x.defendCells) > 0 {
		screen := 0.0
		holdBonus := 0.0
		abandonPenalty := 0.0
		for dc := range x.defendCells {
			minEnemyDef := 999
			for _, v := range x.opponents(me) {
				if d := distance(v.X, v.Y, dc.X, dc.Y); d < minEnemyDef {
					minEnemyDef = d
				}
			}
			if minEnemyDef > 10 {
				continue
			}
			otherOnDC := false
			for _, a := range x.tac.allies {
				if a.ID != me.ID && a.X == dc.X && a.Y == dc.Y {
					otherOnDC = true
					break
				}
			}
			dDef := distance(p.X, p.Y, dc.X, dc.Y)
			dMeStart := distance(me.X, me.Y, dc.X, dc.Y)
			// Hold the defend cell itself when enemies are approaching and nobody else is holding it.
			if !otherOnDC && dDef == 0 && (!isVital || dMeStart <= 3) {
				b := 0.55 * w
				if minEnemyDef <= 6 {
					b = max(4.5, 5.0*w)
				}
				holdBonus = max(holdBonus, b)
			}
			// Never step off an actively threatened defend cell unless another ally is already holding it.
			if !otherOnDC && dMeStart == 0 && dDef > 0 && minEnemyDef <= 6 {
				abandonPenalty = min(abandonPenalty, -max(4.5, 5.0*w))
			} else if !otherOnDC && dMeStart <= 3 && dDef > 4 && minEnemyDef <= 8 {
				abandonPenalty = min(abandonPenalty, -0.35*w)
			}
			// Screen between approaching enemies and the defend cell.
			if !isVital && dDef <= 4 {
				for _, v := range x.opponents(me) {
					dEnemyDef := distance(v.X, v.Y, dc.X, dc.Y)
					if dEnemyDef > 8 {
						continue
					}
					dEnemyMe := distance(v.X, v.Y, p.X, p.Y)
					if dEnemyMe < dEnemyDef {
						screen = max(screen, 0.08*w)
						if dEnemyMe == 1 {
							screen = max(screen, 0.14*w)
						}
					}
				}
			}
		}
		bonus += holdBonus + screen + abandonPenalty
	}

	// 4. Ranged spacing: archers/crossbows avoid ending turn adjacent (d==1) to melee enemies.
	_, meHi := x.reach(me)
	if meHi >= 2 && me.Stats.Attack >= me.Stats.Mind {
		for _, v := range x.opponents(me) {
			if distance(p.X, p.Y, v.X, v.Y) == 1 {
				if vLo, vHi := x.e.AttackRange(v.ID); vLo <= 1 && vHi <= 1 {
					bonus -= 0.08 * w
					break
				}
			}
		}
	}

	// 5. Healer pull: if actor can heal and an ally is wounded (<60% HP), pull toward healing range.
	if x.tac.canHeal {
		bestPull := 0.0
		for _, a := range x.tac.allies {
			if a.HP*10 >= a.Stats.MaxHP*6 {
				continue
			}
			missing := 1.0 - float64(a.HP)/float64(max(1, a.Stats.MaxHP))
			dNow := distance(me.X, me.Y, a.X, a.Y)
			dNext := distance(p.X, p.Y, a.X, a.Y)
			if dNext < dNow {
				weight := 0.05
				if lord(x.e, a) || slices.Contains(x.vital, a.ID) {
					weight = x.weights().HealerVitalPull
				}
				bestPull = max(bestPull, weight*w*missing*float64(dNow-dNext)/float64(max(1, dNow)))
			}
		}
		bonus += bestPull
	}

	return bonus
}

// canHealAlly reports whether u has a healing skill (with enough MP) or an HP recovery item in inventory.
func (x *evaluator) canHealAlly(u *core.UnitView) bool {
	for _, name := range u.Skills {
		s := x.e.Data().Skills[name]
		if s.Kind == content.KindHeal && u.MP >= s.Cost {
			return true
		}
	}
	for id, n := range x.o.Inventory {
		if eff := x.e.Data().Items[id].Effect; n > 0 && (eff == content.ItemHP || eff == content.ItemHPMP) {
			return true
		}
	}
	return false
}

// minSkillCost returns the lowest positive MP cost among u's skills, or 0 if u has none.
func (x *evaluator) minSkillCost(u *core.UnitView) int {
	best := 0
	for _, name := range u.Skills {
		if c := x.e.Data().Skills[name].Cost; c > 0 && (best == 0 || c < best) {
			best = c
		}
	}
	return best
}

// focusOf returns the focus-fire multiplier for enemy id.
func (x *evaluator) focusOf(id string) float64 {
	if x.tac != nil {
		if m, ok := x.tac.focusMult[id]; ok {
			return m
		}
	}
	return 1.0
}

// canFarm reports whether it is safe to delay an early victory finish to defeat more enemies for XP:
// enough rounds remain before TurnLimit, non-victory enemies remain, and vital units are healthy.
func (x *evaluator) canFarm() bool {
	if limit := x.o.Map.TurnLimit; limit > 0 && limit-x.o.Round < 4 {
		return false
	}
	regulars := 0
	for _, v := range x.opponents(x.me) {
		if !slices.Contains(x.victory, v.ID) {
			regulars++
		}
	}
	if regulars == 0 {
		return false
	}
	for _, u := range x.o.UnitViews {
		if u.HP > 0 && u.Faction == x.me.Faction && (lord(x.e, u) || slices.Contains(x.vital, u.ID)) {
			if u.HP*10 < u.Stats.MaxHP*6 {
				return false
			}
		}
	}
	return true
}
