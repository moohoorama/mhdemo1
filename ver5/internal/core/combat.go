package core

import (
	"maps"
	"math"
	"slices"
	"strings"

	"srpg/internal/content"
)

func (e *Engine) ratio(a, b int) float64 { return float64(max(1, a)) / float64(max(1, b)) }

// curve interpolates linearly between points sorted by x and holds the end values outside them.
func curve(x float64, pts content.Curve) float64 {
	if x <= pts[0][0] {
		return pts[0][1]
	}
	for i := 1; i < len(pts); i++ {
		if p, q := pts[i-1], pts[i]; x <= q[0] {
			return p[1] + (x-p[0])*(q[1]-p[1])/(q[0]-p[0])
		}
	}
	return pts[len(pts)-1][1]
}
func chance(c content.Chance, r float64) float64 { return clamp(c.Base+c.Per*(r-1), 0, c.Max) }

// rangePowerCells is how many cells beyond two the distance can add to 원거리 위력.
const rangePowerCells = 4

// walked is the cells the unit walked in its own last turn, which count until its next turn begins.
func (e *Engine) walked(u *Unit) int { return u.Steps + u.LastSteps }

// ext is what a blow brings to its damage coefficient K besides the unit's traits: the rule coefficient it starts
// from (a counter's, an assist's, a guard's; zero is 1), shares added to and taken off it, whether it is critical
// and the attack's second strike, whether it answers the target's attack (a counter or a guard: 반격피해감소),
// whether it belongs to the attack its striker was ordered to make (요극 included: 보복), whether it is that
// attack's first blow on the target it was aimed at (재기, 격려). Besides K: whether it is a counter (반전 is spent on one), a certain critical (반전) and a blow of a basic
// attack (견제사격), and the turns a counter adds to the ailments it lays (the attacker loses one at its turn's end).
type ext struct {
	rule, plus, minus    float64
	crit, second, answer bool
	ordered, aim         bool
	counter, sure, basic bool
	ailmentBonus         int
}

func (x ext) base() float64 {
	if x.rule == 0 {
		return 1
	}
	return x.rule
}

// damage is the unrounded damage of the first blow of an attack u is ordered to make at v, no critical, before its
// share and armor-like reductions.
func (e *Engine) damage(u, v *Unit, s content.Skill) float64 {
	return e.damageAt(u, v, s, ext{ordered: true, aim: true})
}

// damageAt is damage of a blow that also carries x: base × K with K = rule (half of it on a second strike) + every
// share added − every share taken off, never below 0 (rules-traits.md 0.2~0.4), before the share of a blow beside
// the target, iron armour and the rounding.
func (e *Engine) damageAt(u, v *Unit, s content.Skill, x ext) float64 {
	R := e.data.Rules
	a, b := e.stats(u), e.stats(v)
	var base float64
	level := float64(e.char(u.Character).Level + R.StatLevelBase)
	if s.Kind == content.KindMagic {
		base = math.Max(1, float64(a.Mind-b.Mind)+level*R.MagicLevelScale)
	} else {
		af, tf := e.terrain(u, u.X, u.Y).Factor, e.terrain(v, v.X, v.Y).Factor
		if e.has(u, content.FxTerrainFloor) {
			af = math.Max(af, 1)
		}
		if e.has(v, content.FxTerrainFloor) {
			tf = math.Max(tf, 1)
		}
		if capV := e.fx(u, content.FxTerrainCap); capV > 0 {
			tf = math.Min(tf, capV)
		}
		defense := float64(b.Defense)
		if k := e.fx(v, content.FxRangedDefense); k > 0 && e.rangedAttack(u, v, s) {
			kd := e.coefficients(v, b.MaxHP, b.MaxMP)[1]
			defense = float64(max(1, floorDown(float64(e.baseStats(v)[1])*(kd+k)))) // 방패술 joins the defense coefficient against shots
		}
		pierce := e.fx(u, content.FxArmorPierce)
		if x.ordered && !e.sweeping {
			pierce += e.fx(u, content.FxChargePierce) * float64(u.Steps)
		}
		if pierce > 0 {
			defense *= 1 - math.Min(1, pierce)
		}
		base = math.Max(1, float64(a.Attack)*af-defense*tf+level*R.PhysicalLevelScale)
	}
	out := base * s.Coeff
	if s.MagicCoeff > 0 {
		out += math.Max(1, float64(a.Mind-b.Mind)+level*R.MagicLevelScale) * s.MagicCoeff
	}
	// Every share a blow gains or loses is added into one coefficient and applied once.
	rule, plus, minus := x.base(), x.plus, x.minus
	if s.Rule > 0 {
		rule *= s.Rule
	}
	if x.second {
		rule *= R.DoubleShare
		plus += e.fx(u, content.FxDoublePower) + e.fx(u, content.FxHeavy)
	}
	if x.crit {
		plus += R.CritMultiplier - 1 + e.fx(u, content.FxCritBoost)
	}
	if x.answer {
		minus += e.fx(v, content.FxCounterWard)
	}
	if x.ordered {
		plus += e.reprisalShare(u)
		if k := e.fx(u, content.FxMarkPower); k > 0 && !e.sweeping && e.onMark(v) {
			plus += k // 지리활용: the attack it was ordered to make, not 요극 (D-309)
		}
	}
	if x.aim {
		plus += e.aimShareOf(u)
	}
	plus += e.fx(u, content.FxMomentum)*float64(buffKinds(u, true)) + e.fx(u, content.FxWeakPoint)*float64(buffKinds(v, false))
	if k := e.fx(u, content.FxOpeningFlat); k > 0 {
		thr := e.fx(u, content.FxOpeningThreshold)
		if thr <= 0 {
			thr = .75
		}
		if float64(v.HP)+1e-9 >= thr*float64(b.MaxHP) {
			plus += k
		}
	}
	if s.Kind == content.KindMagic {
		plus += float64(e.data.ElementTerrain(e.Cell(v.X, v.Y), s.Element)) / 100
		plus += e.weatherSpellMod(s.Element)
		out *= R.MagicPower
		if R.MagicWardSpan > 0 {
			out *= 1 - clamp((e.attributes(e.char(v.Character))[2]-R.MagicWardFrom)/R.MagicWardSpan, 0, 1)
		}
		plus += e.fx(u, content.FxPower+s.Element)
		if mp := e.castingMP(u); mp > 50 && e.has(u, content.FxPatience) {
			plus += float64(mp-50) / 100
		}
		if k := e.fx(u, content.FxFinisher); k > 0 {
			plus += k * (1 - float64(v.HP)/float64(max(1, b.MaxHP)))
		}
		minus += e.fx(v, content.FxMagicWard) + e.fx(v, content.FxMagicWardPassive) + min(e.fx(v, content.FxWard+s.Element), 1) // 수영: water spells
	} else if s.Kind == content.KindPhysical {
		ranged := e.rangedAttack(u, v, s)
		plus += e.fx(u, content.FxPhysicalPower)
		if x.ordered && !e.sweeping {
			plus += e.fx(u, content.FxChargeDamage) * float64(u.Steps)
		}
		minus += min(e.fx(v, content.FxPhysicalWard), 1)
		if ranged {
			minus += min(e.fx(v, content.FxRangedWard), 1)
			plus += e.fx(u, content.FxRangePower)*float64(min(rangePowerCells, max(0, dist(u.X, u.Y, v.X, v.Y)-2))) +
				e.fx(u, content.FxDenseFire)*float64(e.around(u, true))
			if step := e.fx(u, content.FxRangePowerStep); step > 0 {
				plus += min(0.20, step*float64(dist(u.X, u.Y, v.X, v.Y)))
			}
			if hp := e.fx(u, content.FxHighlandPower); hp > 0 && e.CellProps(u.X, u.Y).Highland {
				plus += hp
			}
		} else {
			minus += e.fx(v, content.FxMeleeWard)
		}
		if e.CellProps(u.X, u.Y).Ambush {
			plus += e.fx(u, content.FxDmgAmbush) + e.fx(u, content.FxGuerrillaPower)
		}
		if k := e.fx(u, content.FxDmgScholar); k > 0 && contains(e.unitClass(v).Tags, content.TagCivil) {
			plus += k
		}
		if k := e.fx(u, content.FxDmgMounted); k > 0 && e.mounted(v) {
			plus += k
		}
		if k := e.fx(u, content.FxDmgWounded); k > 0 && e.wounded(v) {
			plus += k
		}
		if e.walked(u) > 0 {
			plus += e.fx(u, content.FxMobileAttack)
		}
		if e.walked(v) > 0 {
			minus += e.fx(v, content.FxMobileGuard)
		}
		if k := e.fx(v, content.FxScorn); k > 0 {
			um, vm := e.might(u), e.might(v)
			if gap := e.fx(v, content.FxScornGap); gap > 0 && um+gap < vm || gap <= 0 && um+10 <= vm {
				minus += k // 안하무인: a foe more than gap (legacy: ten or more) below it in 무력
			}
		}
	}
	if k := e.fx(u, content.FxOpening); k > 0 {
		thr := e.fx(u, content.FxOpeningThreshold)
		if thr <= 0 {
			thr = 0.5
		}
		plus += k * math.Max(0, float64(v.HP)/float64(max(1, b.MaxHP))-thr)
	}
	if k := e.fx(u, content.FxDesperate); k > 0 && e.wounded(u) {
		plus += k
	}
	if k := e.fx(v, content.FxGrit); k > 0 && e.wounded(v) {
		minus += k
	}
	out *= math.Max(0, rule+plus-minus)
	if d := e.difficulty(); u.Faction != v.Faction { // 쉬움: the player's side hits harder and is hit softer
		if p := d.DealtPct; p > 0 && u.Faction == "ally" {
			out *= float64(p) / 100
		}
		if p := d.TakenPct; p > 0 && v.Faction == "ally" {
			out *= float64(p) / 100
		}
	}
	if p := e.state.DamagePct; p > 0 && p != 100 {
		out = math.Max(1, out*float64(p)/100)
	}
	return out
}

// might is the unit's effective 무력: its officer's with the deputy's blended in, no level, gear or buff.
func (e *Engine) might(u *Unit) float64 { return e.attributes(e.char(u.Character))[1] }

// wits is the unit's effective 지력, the deputy's blended in.
func (e *Engine) wits(u *Unit) float64 { return e.attributes(e.char(u.Character))[2] }

// buffKinds counts the kinds of raise (up) or fall (!up) the unit carries among its five stats, movement and
// range, five at most (기세, 약점공략). Stances, wards, 진지고수 and ailments are no such kind.
func buffKinds(u *Unit, up bool) int {
	n := 0
	for _, id := range boostKinds {
		if st := u.Status[id]; st.Turns > 0 && st.Value != 0 && st.Value > 0 == up {
			n++
		}
	}
	return min(n, 5)
}

// boostKinds are the seven kinds a buff or debuff raises or lowers (rules-traits.md 0.10).
var boostKinds = [...]string{"attack", "defense", "mind", "agility", "morale", "speed", "range"}

// boosts are the kinds of buff the unit carries, in the order of boostKinds.
func boosts(u *Unit) []string {
	var out []string
	for _, id := range boostKinds {
		if st := u.Status[id]; st.Turns > 0 && st.Value > 0 {
			out = append(out, id)
		}
	}
	return out
}

// onMark tells whether the unit stands on an ember, puddle or rubble mark (지리활용).
func (e *Engine) onMark(v *Unit) bool { return e.markCellState(e.Cell(v.X, v.Y)) }

// reprisalShare is what 보복 adds to every blow of the attack u was ordered to make: its stacks as the action
// began, or as they stand when no action of u's is under way (a forecast).
func (e *Engine) reprisalShare(u *Unit) float64 {
	if u.ID == e.reprisalActor {
		return e.reprisalBonus
	}
	return float64(u.Status["reprisal"].Turns) * e.fx(u, content.FxReprisal)
}

// aimShareOf is what 재기 and 격려 add to the first blow of the attack u was ordered to make on its target: what
// was taken out as the action began, or what u holds when no action of u's is under way (a forecast).
func (e *Engine) aimShareOf(u *Unit) float64 {
	if u.ID == e.reprisalActor {
		return e.aimShare
	}
	return e.held(u)
}

// held is what u's next ordered attack takes out for the first blow on its target: the 재기 its recovered HP
// gathered (its share of max HP, 1 at most) and 격려.
func (e *Engine) held(u *Unit) float64 {
	k := 0.0
	if st := u.Status["encourage"]; st.Turns > 0 {
		k += float64(st.Value) / 100
	}
	if u.Comeback > 0 {
		k += math.Min(1, float64(u.Comeback)/float64(max(1, e.stats(u).MaxHP)))
	}
	return k
}

// ComebackPercent is the 재기 the unit holds for its next ordered attack's first blow, in whole percent (floored).
func (v UnitView) ComebackPercent() int {
	return min(100, v.Comeback*100/max(1, v.Stats.MaxHP))
}

// wounded tells whether the unit is down to half its HP or less.
func (e *Engine) wounded(u *Unit) bool { return u.HP*2 <= e.stats(u).MaxHP }

// castingMP is the spell points the unit had when it began the skill it is using now (what 인내 reads),
// or what it holds when it is not casting.
func (e *Engine) castingMP(u *Unit) int {
	if e.caster == u.ID {
		return e.castMP
	}
	return u.MP
}

// rangedAttack tells whether the blow is a shot, by the weapon that makes it: a bow, or a rider shooting
// with 기사 at a cell its melee weapon does not reach. Distance alone never makes a blow ranged.
func (e *Engine) rangedAttack(u, v *Unit, s content.Skill) bool {
	switch {
	case s.Mode == content.ModeRanged:
		return true
	case s.Mode == content.ModeMelee:
		return false
	case e.unitClass(u).Attack == content.AttackRanged:
		return true
	}
	_, ranged := e.weaponReach(u, s, content.Point{X: u.X, Y: u.Y}, v.X, v.Y)
	return ranged
}
func (e *Engine) hitChance(u, v *Unit, s content.Skill) float64 {
	return e.hitChanceFor(u, v, s, false)
}

// hitChanceFor is the chance in percent that a blow of u's lands on v; direct is a blow of u's own attack (not
// set off by another), which a forecast shows as its first.
func (e *Engine) hitChanceFor(u, v *Unit, s content.Skill, direct bool) float64 {
	return e.hitChanceAt(u, v, s, direct, direct)
}

// hitChanceAt is hitChanceFor of a blow that may belong to the attack u was ordered to make (ordered: 기습).
func (e *Engine) hitChanceAt(u, v *Unit, s content.Skill, direct, ordered bool) float64 {
	R := e.data.Rules
	h := float64(s.Hit)
	if confused(u) && (s.Kind == content.KindPhysical || s.Kind == content.KindMagic || s.Kind == content.KindStatus) {
		return 0
	}
	switch s.Kind {
	case content.KindPhysical:
		if e.physicalBlock(u, v, s) {
			return 0
		}
		ranged := e.rangedAttack(u, v, s)
		if confused(v) || e.has(u, content.FxRangedSure) && ranged {
			return 100
		}
		h += curve(e.ratio(e.stats(u).Agility, e.stats(v).Agility), R.HitCurve) - float64(R.BasicAttack.Hit) - e.fx(v, content.FxEvade) + e.fx(u, content.FxAccuracy)
		if ordered {
			h += e.fx(u, content.FxChargeAccuracy) * float64(u.Steps)
		}
		if direct && ranged && u.Steps >= 3 && e.mounted(u) && u.ActsIn(e.state.Turn, e.state.Army) {
			h += e.fx(u, content.FxMountedShot)
		}
		if ranged && e.weather() == "wind" {
			h -= 15
		}
		return clamp(h, R.HitFloor, R.HitCeil)
	case content.KindMagic, content.KindStatus, content.KindMixed:
		if v.Faction != u.Faction {
			if v.Status["ward_magic"].Turns > 0 {
				return 0
			}
			if e.has(v, content.FxDispel) {
				return 0
			}
			if (s.Kind == content.KindStatus || s.Kind == content.KindMixed) && e.statusImmune(v) {
				return 0
			}
		}
		if s.Kind == content.KindMixed {
			break
		}
		sureAttack := s.Kind == content.KindMagic && e.has(u, content.FxSpellSure)
		sureConfusion := s.Kind == content.KindStatus && s.Shape == content.ShapeSingle && s.Effect == "confusion" && e.has(u, content.FxConfusionSure)
		if confused(v) && s.Kind == content.KindMagic || s.Sure || sureAttack || sureConfusion || e.fx(u, content.FxSure+s.Element) > 0 || e.outwits(u, v) {
			return 100
		}
		if R.MagicHitByMorale {
			um, vm := float64(e.stats(u).Morale), float64(max(1, e.stats(v).Morale))
			h += clamp((um-vm)/vm*50, -30, 30)
		} else {
			h += float64(e.unitDef(u).Stats[4]-e.unitDef(v).Stats[4]) * .5
		}
		if v.Faction != u.Faction {
			h -= e.fx(v, content.FxSpellWard)
		}
		return clamp(h, R.SpellFloor, R.SpellCeil)
	}
	if s.Mode != content.ModeSelf && s.Hit < 100 {
		if R.MagicHitByMorale {
			return 100 // reform: support spells always land
		}
		h += float64(e.stats(u).Mind)/100 + float64(e.unitDef(u).Stats[4])*.05 + 1
	}
	return clamp(h, R.SpellFloor, R.SpellCeil)
}

// physicalBlock tells whether v stops u's physical blow before any roll (rules-traits.md 0.5): 방호, 경계 against a
// blow at close range, an immunity to shots, or u's own confusion. A blow so stopped is no miss 급소 takes a share of.
func (e *Engine) physicalBlock(u, v *Unit, s content.Skill) bool {
	if confused(u) || v.Status["ward_physical"].Turns > 0 {
		return true
	}
	ranged := e.rangedAttack(u, v, s)
	return !ranged && v.Status["guard"].Turns > 0 && !confused(v) || ranged && e.has(v, content.FxRangedImmune)
}

// outwits tells whether u's hostile spells always land on v and its attack spells always crit (심모): v is a foe
// of lower effective 지력.
func (e *Engine) outwits(u, v *Unit) bool {
	return u.Faction != v.Faction && e.has(u, content.FxSchemeVsDull) && e.wits(v) < e.wits(u)
}

// critForced tells whether the blow is a certain critical.
func (e *Engine) critForced(u, v *Unit, s content.Skill) bool {
	if e.has(u, content.FxCritWounded) && e.wounded(v) ||
		e.has(u, content.FxCritAiling) && ailing(v) {
		return true
	}
	if s.Kind == content.KindMagic {
		return e.has(u, content.FxSpellCrit) || e.fx(u, content.FxCritElement+s.Element) > 0 || e.outwits(u, v)
	}
	return e.has(u, content.FxCritAlways) || u.Status["sure_crit"].Turns > 0 ||
		e.has(u, content.FxCritWeaker) && e.might(v) < e.might(u) ||
		e.has(u, content.FxCritAmbush) && e.CellProps(u.X, u.Y).Ambush ||
		e.has(u, content.FxCritScholar) && contains(e.unitClass(v).Tags, content.TagCivil) ||
		e.has(u, content.FxCritMounted) && e.mounted(v)
}

// alone tells whether no ally of the unit stands in the eight cells around it (일기당천).
func (e *Engine) alone(u *Unit) bool { return e.around(u, true) == 0 }

// around counts the living allies (or foes) of the unit in the eight cells around it.
func (e *Engine) around(u *Unit, allies bool) int {
	n := 0
	for _, h := range e.unitIDs {
		q := e.units.Get(h)
		if q.HP <= 0 || (q.Faction == u.Faction) != allies {
			continue
		}
		dx, dy := q.X-u.X, q.Y-u.Y
		if (dx != 0 || dy != 0) && dx >= -1 && dx <= 1 && dy >= -1 && dy <= 1 {
			n++
		}
	}
	return n
}

// critChance is the chance in percent that a blow lands critically: the natural share by the morale of both
// sides (Rules.Crit, 0~70) plus every trait's points; 100 when forced. 100 or more never needs a roll.
func (e *Engine) critChance(u, v *Unit, s content.Skill) float64 {
	if e.critForced(u, v, s) {
		return 100
	}
	return chance(e.data.Rules.Crit, e.ratio(e.stats(u).Morale, e.stats(v).Morale)) + e.fx(u, content.FxCritChance)
}

// doubleChance is the chance in percent that a physical attack strikes twice: the natural share by the agility of
// both sides (Rules.Double, 0~70) plus every trait's points; 100 when forced. 100 or more never needs a roll.
func (e *Engine) doubleChance(u, v *Unit, s content.Skill) float64 {
	if e.has(u, content.FxDoubleAlways) || e.has(u, content.FxDoubleVsAiling) && ailing(v) {
		return 100
	}
	return chance(e.data.Rules.Double, e.ratio(e.stats(u).Agility, e.stats(v).Agility)) + e.fx(u, content.FxDoubleChance)
}

// extendHarmful adds u's FxDebuffTurns bonus to base turns for any ailment or debuff u applies.
func (e *Engine) extendHarmful(u *Unit, base int) int {
	return base + int(e.fx(u, content.FxDebuffTurns))
}

// debuffTurns is how long a stat debuff u puts on a foe lasts, lengthened by u's FxDebuffTurns or FxDebuffTurnsOnly.
func (e *Engine) debuffTurns(u *Unit) int {
	return e.extendHarmful(u, e.data.Rules.BuffTurns) + int(e.fx(u, content.FxDebuffTurnsOnly))
}

// statusImmune tells whether harmful statuses fail on the unit: its own 군율, or an adjacent ally's 엄명.
func (e *Engine) statusImmune(v *Unit) bool {
	if e.has(v, content.FxStatusImmune) {
		return true
	}
	for _, p := range ring {
		if q := e.occupied(v.X+p.X, v.Y+p.Y); q != nil && q.Faction == v.Faction && e.has(q, content.FxStatusWard) {
			return true
		}
	}
	return false
}

// applyStatus puts status id on v and reports whether that changed anything. A stat buff or debuff is always
// Rules.BuffPercent whatever its source; only the sign of value counts. A buff and a debuff of one stat cancel
// out, the later one ending the earlier, so a stat steps from down to even to up; one of the same side keeps the
// stronger value and the longer of the two durations.
// rangeBuff is the reach a range-buff skill gives (Rules.MaxRangeExtend when set), 0 for any other skill.
func (e *Engine) rangeBuff(s content.Skill) int {
	if s.Effect != "range" || s.Coeff <= 0 {
		return 0
	}
	if e.data.Rules.MaxRangeExtend > 0 {
		return e.data.Rules.MaxRangeExtend
	}
	return int(s.Coeff)
}

func (e *Engine) applyStatus(v *Unit, id string, turns, value int) bool {
	if content.IsHarmful(id, value) && e.statusImmune(v) {
		return false
	}
	if content.StatStatuses[id] {
		switch {
		case value > 0:
			value = e.data.Rules.BuffPercent
		case value < 0:
			value = -e.data.Rules.BuffPercent
		}
	}
	old := v.Status[id]
	if old.Turns > 0 && value != 0 && old.Value != 0 && (value > 0) != (old.Value > 0) {
		delete(v.Status, id)
		return true
	}
	if old.Turns > 0 && (value >= 0) == (old.Value >= 0) {
		if abs(old.Value) > abs(value) {
			value = old.Value
		}
		turns = max(turns, old.Turns)
	}
	v.Status[id] = Status{Turns: turns, Value: value, Source: old.Source}
	return old.Turns <= 0 || value != old.Value || turns > old.Turns
}
func (e *Engine) hurt(v *Unit, n int, u *Unit) int {
	if v.InvulnTurns > 0 {
		return 0
	}
	n = e.spare(v, min(v.HP, max(0, n)))
	if e.undying(v) {
		n = min(n, v.HP-1)
	}
	v.HP -= n
	e.emit("damage", u.ID, v.ID, n)
	if v.HP == 0 && n > 0 {
		e.emit("retreat", v.ID, "", 0)
	}
	return n
}

// spare is what a loss of n that would fell v leaves of it when v holds 호운 (or a last stand): one HP, once a
// battle; 호운 then keeps every loss off v until its next own turn begins (rules-traits.md 호운).
func (e *Engine) spare(v *Unit, n int) int {
	if n >= v.HP && n > 0 && !v.Spared && (e.has(v, content.FxLastStand) || e.has(v, content.FxLastStandInvuln)) {
		n = v.HP - 1
		v.Spared = true
		if e.has(v, content.FxLastStandInvuln) {
			v.InvulnTurns = 1
		}
	}
	return n
}

// blow is how one strike is made: its share of full damage, whether it was set off by another attack
// (a counter, assist, guard or reflection), which never sets off another, and whether it is an attack's second strike.
type blow struct {
	share   float64
	derived bool
	second  bool
	x       ext
}

// strike is one blow: hit, critical and damage, with a missed blow still landing a share of it for 급소-like traits.
// It reports the damage dealt, whether the blow hit and whether it was critical.
// effectiveHit applies the difficulty's hidden hit-chance blend ratio to raw (displayed) hit chance:
// ally attacks blend toward 100% (raw*(1-r) + 100*r) and enemy attacks blend toward 0% (raw*(1-r)).
// Chances at 0% or 100% are never altered. Only hostile pairs are biased in the player's favor.
func (e *Engine) effectiveHit(u, v *Unit, raw float64) float64 {
	if raw <= 0 || raw >= 100 || u.Faction == v.Faction {
		return raw
	}
	r := e.difficulty().HitBias
	if r <= 0 {
		return raw
	}
	if u.Faction == "ally" {
		return clamp(raw*(1-r)+100*r, 0, 100)
	}
	if v.Faction == "ally" {
		return clamp(raw*(1-r), 0, 100)
	}
	return raw
}

// blowDamage computes the final rounded damage of a blow (before hit/miss), matching strike.
func (e *Engine) blowDamage(u, v *Unit, s content.Skill, b blow, crit bool) int {
	x := b.x
	x.crit, x.second = crit, x.second || b.second
	return floorDown(e.bulwark(v, e.damageAt(u, v, s, x)*b.share))
}

// effectiveCrit adjusts a non-0%/100% critical chance when a critical blow would be lethal:
// under LuckBias "both" or "defense", lethal enemy crits are halved (raw/2);
// under LuckBias "both", lethal ally crits are averaged with 100% ((raw+100)/2).
func (e *Engine) effectiveCrit(u, v *Unit, s content.Skill, b blow, rawCrit float64) float64 {
	lb := e.difficulty().LuckBias
	if lb == "" || rawCrit <= 0 || rawCrit >= 100 || u.Faction == v.Faction {
		return rawCrit
	}
	if e.blowDamage(u, v, s, b, true) < v.HP {
		return rawCrit
	}
	if v.Faction == "ally" && (lb == "both" || lb == "defense") {
		return rawCrit / 2
	}
	if u.Faction == "ally" && lb == "both" && !e.has(v, content.FxCritImmune) {
		return (rawCrit + 100) / 2
	}
	return rawCrit
}

// effectiveDouble adjusts a non-0%/100% double-attack chance when the second strike would be lethal:
// under LuckBias "both" or "defense", lethal enemy doubles are halved (raw/2);
// under LuckBias "both", lethal ally doubles are averaged with 100% ((raw+100)/2).
func (e *Engine) effectiveDouble(u *Unit, vs []*Unit, s content.Skill, share map[string]float64, x ext, derived bool, rawDouble float64) float64 {
	lb := e.difficulty().LuckBias
	if lb == "" || rawDouble <= 0 || rawDouble >= 100 {
		return rawDouble
	}
	for _, v := range vs {
		if v.HP <= 0 || u.Faction == v.Faction {
			continue
		}
		b := blow{share: share[v.ID], derived: derived, second: true, x: x}
		if e.blowDamage(u, v, s, b, false) < v.HP {
			continue
		}
		if v.Faction == "ally" && (lb == "both" || lb == "defense") {
			return rawDouble / 2
		}
		if u.Faction == "ally" && lb == "both" && !e.has(v, content.FxDoubleWard) {
			return (rawDouble + 100) / 2
		}
	}
	return rawDouble
}

func (e *Engine) strike(u, v *Unit, s content.Skill, b blow) (int, bool, bool) {
	if u.HP <= 0 || v.HP <= 0 {
		return 0, false, false
	}
	R := e.data.Rules
	phys := s.Kind == content.KindPhysical
	if phys && v.Status["ward_physical"].Turns > 0 {
		delete(v.Status, "ward_physical")
		e.defenseXP(v, u, false)
		e.events = append(e.events, Event{Kind: "miss", Actor: u.ID, Target: v.ID, Text: "ward_physical"})
		return 0, false, false
	}
	if s.Kind == content.KindMagic && e.has(v, content.FxImmune+s.Element) {
		e.hurt(v, 0, u) // 화덕성군: the fire does not touch it
		return 0, true, false
	}
	x := b.x
	x.second = x.second || b.second
	hit := float64(e.roll(rollHit, 100)) < e.effectiveHit(u, v, e.hitChanceAt(u, v, s, !b.derived, x.ordered && !e.sweeping))
	crit, blocked := false, phys && !hit && e.physicalBlock(u, v, s)
	if hit {
		crit = x.sure || e.critForced(u, v, s)
		if !crit {
			if rawCrit := e.critChance(u, v, s); rawCrit >= 100 {
				crit = true
			} else {
				crit = float64(e.roll(rollCrit, 100)) < e.effectiveCrit(u, v, s, b, rawCrit)
			}
		}
		// 금강 comes before any certain critical: the blow it stops is a miss that 급소 takes nothing from
		if crit && e.has(v, content.FxCritImmune) || x.second && e.has(v, content.FxDoubleWard) {
			hit, crit, blocked = false, false, true
		}
	}
	e.defenseXP(v, u, s.Kind == content.KindMagic)
	x.crit = crit
	d := e.damageAt(u, v, s, x) * b.share
	dodged := phys && !hit && !blocked // lost the hit roll: no 방호, 경계, 금강 or confusion stopped it
	if !hit {
		e.emit("miss", u.ID, v.ID, 0)
		half := e.fx(u, content.FxMissHalf)
		if !dodged || half == 0 {
			if dodged {
				e.dodge(u, v, x)
			}
			return 0, false, false
		}
		d *= half
	} else if crit {
		e.emit("critical", u.ID, v.ID, 0)
	}
	n := e.hurt(v, floorDown(e.bulwark(v, d)), u)
	if dodged {
		e.dodge(u, v, x) // 급소 still hurt it, yet the blow missed
		return n, false, false
	}
	if hit && crit && n > 0 && x.ordered && !e.sweeping {
		e.critLanded = true
	}
	if hit && n > 0 {
		if v.HP > 0 {
			e.stackReprisal(v)
		}
		if u.Faction != v.Faction {
			for _, p := range ring { // 보복 2단계: a blow on an ally beside it counts too
				if w := e.occupied(v.X+p.X, v.Y+p.Y); w != nil && w.Faction == v.Faction && e.has(w, content.FxReprisalAlly) {
					e.stackReprisal(w)
				}
			}
		}
	}
	if hit && n > 0 && (phys || s.Kind == content.KindMagic) && u.Faction != v.Faction {
		e.poisonOnHit(u, v, b.x.ailmentBonus)
	}
	if hit && n > 0 && phys {
		if k := e.fx(u, content.FxPlunder); k > 0 && !u.NPC() {
			if R.PlunderOnVictory {
				e.state.BattlePlunder += int(k)
			} else {
				e.state.Money += int(k)
			}
			e.emit("plunder", u.ID, v.ID, int(k))
		}
		if steal := int(e.fx(u, content.FxHitManaSteal)); steal > 0 && v.MP > 0 {
			taken := min(steal, v.MP)
			v.MP -= taken
			u.MP = max(u.MP, min(e.stats(u).MaxMP, u.MP+taken))
			e.emit("effect", u.ID, v.ID, taken)
		}
		for id := range content.StatStatuses {
			if e.has(u, content.FxHitDebuff+id) {
				e.applyStatus(v, id, e.debuffTurns(u), -R.BuffPercent)
			}
		}
		if crit && v.HP > 0 && e.has(u, content.FxCritConfusion) {
			e.applyStatus(v, "confusion", e.extendHarmful(u, 1+b.x.ailmentBonus), 0)
		}
		for id := range content.Harmful {
			if k := int(e.fx(u, content.FxHitStatus+id)); k > 0 {
				e.applyStatus(v, id, e.extendHarmful(u, k+b.x.ailmentBonus), 0)
			}
		}
	}
	return n, hit, crit
}

// dodge is what v's winning the hit roll against u's physical blow sets off (rules-traits.md 1.3): v's 반전 keeps
// its next counter's first blow as a certain critical, and u's 허점 lowers v's stat when the blow belongs to the
// attack u was ordered to make, once a target in the action.
func (e *Engine) dodge(u, v *Unit, x ext) {
	if u.Faction == v.Faction {
		return
	}
	if v.Status == nil {
		v.Status = map[string]Status{}
	}
	if e.has(v, content.FxEvadeCounterCrit) {
		v.Status[reversal] = Status{Turns: 1, Value: 1}
	}
	if !x.ordered || e.sweeping || e.exposed[v.ID] {
		return
	}
	for _, id := range statNames {
		if e.has(u, content.FxMissDebuff+id) {
			if e.exposed == nil {
				e.exposed = map[string]bool{}
			}
			e.exposed[v.ID] = true
			e.applyStatus(v, id, e.debuffTurns(u), -e.data.Rules.BuffPercent)
		}
	}
}

// erosion is the ailment 침식 leaves on a foe its attack spell hurt for erosionTurns: the marks on the ground (embers,
// puddles, rubble) hurt it Value times over.
const (
	erosion      = "erosion"
	erosionTurns = 3
)

// reversal is the status 반전 leaves on a unit that dodged a foe's blow: its next counter opens with a certain
// critical. It lasts until the unit's next own turn begins.
const reversal = "reversal"

// stackReprisal adds a stack of 보복 to a unit that has it, 99 at most.
func (e *Engine) stackReprisal(v *Unit) {
	if v.HP <= 0 || !e.has(v, content.FxReprisal) {
		return
	}
	if v.Status == nil {
		v.Status = map[string]Status{}
	}
	st := v.Status["reprisal"]
	st.Turns = min(st.Turns+1, 99)
	v.Status["reprisal"] = st
}

func (e *Engine) poisonOnHit(u, v *Unit, bonus int) {
	if e.has(u, content.FxPoison) && e.applyStatus(v, "poison", e.extendHarmful(u, 3+bonus), 0) {
		status := v.Status["poison"]
		status.Source = u.ID
		v.Status["poison"] = status
	}
}

// holdGround is the status 진지고수 leaves on a unit that ended its own turn without walking: its defense counts
// Value percent higher until its next turn starts.
const holdGround = "hold_ground"

// standFast gives u 진지고수's guard when it ends its turn where the turn began.
func (e *Engine) standFast(u *Unit) {
	if k := e.fx(u, content.FxHoldGround); k > 0 && u.Steps == 0 && u.HP > 0 {
		if u.Status == nil {
			u.Status = map[string]Status{}
		}
		u.Status[holdGround] = Status{Turns: 1, Value: int(math.Round(k * 100))}
	}
}

// bulwark is what a blow of d leaves after v's 철벽 or 철갑, which halve the part above a share of max HP;
// holding both, the lower share counts.
func (e *Engine) bulwark(v *Unit, d float64) float64 {
	k := 0.0
	for _, t := range e.activeTraits(e.char(v.Character)) {
		if s := e.data.Traits[t].Effects[content.FxBulwark]; s > 0 && (k == 0 || s < k) {
			k = s
		}
	}
	if k > 0 {
		if limit := float64(e.stats(v).MaxHP) * k; d > limit {
			return limit + (d-limit)/2
		}
	}
	return d
}

// leech is the HP a striker takes back from damage it dealt.
func (e *Engine) leech(u *Unit, dealt int) {
	if k := e.fx(u, content.FxLifeSteal); k > 0 && dealt > 0 {
		e.mend(u, u, int(float64(dealt)*k), "")
	}
}

// recoverHP is the screen event that shows what a unit recovered at its turn start (heal).
const recoverHP = "recover-hp"

// heal is the one way HP comes back (rules-traits.md 0.12): n is what u gives v, already raised by u's own traits;
// v's 회춘 multiplies it, v's full strength caps it and what v got back adds to its 재기. Each is a heal event from
// u to v of what v got back. shown names the event that already shows it on screen (recover-hp, item,
// pouch-heal); a heal with none is shown by its own event, even when v had nothing to recover.
func (e *Engine) heal(u, v *Unit, n int, shown string) int {
	if v.HP <= 0 {
		return 0
	}
	actual := e.healed(v, n)
	v.HP += actual
	if actual > 0 && e.has(v, content.FxComeback) {
		v.Comeback = min(e.stats(v).MaxHP, v.Comeback+actual)
	}
	if actual > 0 || shown == "" {
		e.events = append(e.events, Event{Kind: "heal", Actor: u.ID, Target: v.ID, Amount: actual, Text: shown})
	}
	return actual
}

// healed is what a heal of n gives v back: n grown by v's 회춘, no more than v has lost.
func (e *Engine) healed(v *Unit, n int) int {
	n = floorDown(float64(max(0, n)) * (1 + e.fx(v, content.FxHealTaken)))
	return min(max(0, e.stats(v).MaxHP-v.HP), n)
}

// mend is a heal that is not even an event when v has nothing to recover or n is nothing.
func (e *Engine) mend(u, v *Unit, n int, shown string) int {
	if n <= 0 || v.HP <= 0 || v.HP >= e.stats(v).MaxHP {
		return 0
	}
	return e.heal(u, v, n, shown)
}

// encourage is what 격려 does when u's own heal gave v back some HP: v's next ordered attack hits its target
// harder with its first blow.
func (e *Engine) encourage(u, v *Unit, actual int) {
	if k := e.fx(u, content.FxEncourage); k > 0 && actual > 0 && v.HP > 0 {
		e.applyStatus(v, "encourage", 1, int(math.Round(k*100)))
	}
}

// attackOn is one physical attack on its victims. Whether it strikes twice is rolled once, against the
// target the attack was aimed at, and holds for every victim unless twice forces it; all take the first
// strike before any takes the second, so a splash lands with the first swing. With 돌파 and knock set (an
// attack of its own or a counter) a landed first blow on the aim pushes it a cell back, or deals more where
// it cannot be pushed. A marking skill leaves its element's mark under every victim it hit, after all
// its strikes, so its own second blow does not gain from it.
func (e *Engine) attackOn(u, aim *Unit, vs []*Unit, s content.Skill, share map[string]float64, x ext, derived, knocks, twice bool) map[string]int {
	x.ordered = !derived && u.ID == e.caster
	rawDouble := e.doubleChance(u, aim, s)
	forceSecond := twice || s.Strikes > 1 || rawDouble >= 100
	doubleRoll := 0.0
	if !forceSecond {
		doubleRoll = float64(e.roll(rollDouble, 100))
	}
	dealt := map[string]int{}
	var marked []*Unit
	// Each target of a full-range volley receives a direct shot. Adjacent
	// suppression areas must cancel a movement buff at most once.
	volley := s.Kind == content.KindPhysical && s.Mode == content.ModeRanged && s.Shape == content.ShapeAll
	var pending map[string]int
	if volley {
		x.basic = true
		pending = make(map[string]int)
	}
	for i := 0; i < 2; i++ {
		if i == 1 {
			if !forceSecond && doubleRoll >= e.effectiveDouble(u, vs, s, share, x, derived, rawDouble) {
				break
			}
		}
		for _, v := range vs {
			if u.HP <= 0 {
				e.spirit(u, dealt)
				return dealt
			}
			if v.HP <= 0 {
				continue
			}
			b := blow{share: share[v.ID], derived: derived, second: i == 1, x: x}
			b.x.aim = i == 0 && x.ordered && !e.sweeping && v.ID == e.aimAt
			if i == 0 && v == aim && x.counter && u.Status[reversal].Turns > 0 {
				delete(u.Status, reversal) // 반전 is spent on the counter's first blow, landed or not
				b.x.sure = true
			}
			if i == 1 {
				e.emit("double", u.ID, v.ID, 0)
			}
			push, canPush := content.Point{}, false
			direct := i == 0 && (v == aim || volley) && s.Kind == content.KindPhysical
			knock := direct && knocks && e.has(u, content.FxKnockback)
			if knock {
				if push, canPush = e.pushCell(u, v); !canPush {
					b.x.plus += e.fx(u, content.FxKnockback) // 돌파 that cannot push hits harder instead
				}
			}
			n, hit, _ := e.strike(u, v, s, b)
			if b.x.aim {
				e.aimAt = ""
			}
			dealt[v.ID] += n
			landed := direct && hit && n > 0
			if !derived && landed {
				if k := e.fx(u, content.FxManaDrain); k > 0 {
					lost := min(v.MP, int(float64(e.stats(v).MaxMP)*k))
					v.MP -= lost
					u.MP += min(max(0, e.stats(u).MaxMP-u.MP), lost/2)
				}
			}
			if hit && s.Mark && !slices.Contains(marked, v) {
				marked = append(marked, v)
			}
			if hit && s.Kind == content.KindPhysical && !s.Mark && e.has(u, content.FxStoneMark) && e.rangedAttack(u, aim, s) && !slices.Contains(marked, v) {
				marked = append(marked, v)
			}
			shot := landed && e.rangedAttack(u, v, s) // as it struck, before a push takes v further off
			pushed := knock && canPush && hit && n > 0 && v.HP > 0 && !v.MoveLocked
			if pushed {
				from := content.Point{X: v.X, Y: v.Y}
				v.X, v.Y = push.X, push.Y
				e.events = append(e.events, Event{Kind: "knockback", Actor: u.ID, Target: v.ID, Path: []content.Point{from, push}})
			}
			if landed {
				e.slow(u, v, x, derived, shot, pushed, pending)
			}
		}
		if i == 0 && len(pending) > 0 {
			turns := e.extendHarmful(u, 1) + int(e.fx(u, content.FxDebuffTurnsOnly))
			for _, id := range keys(pending) {
				if q := e.unit(id); q.HP > 0 && e.applyStatus(q, "speed", turns, -pending[id]) {
					e.emit("effect", u.ID, id, 0)
				}
			}
		}
	}
	for _, v := range marked {
		el := s.Element
		if el == "" && e.has(u, content.FxStoneMark) {
			el = "earth"
		}
		e.markCell(v.X, v.Y, el)
	}
	e.spirit(u, dealt)
	return dealt
}

// spirit is what 투지 does once an attack of u's is over: each foe of u it hurt gains spell points, once for the
// attack however many of its blows landed, up to its max.
func (e *Engine) spirit(u *Unit, dealt map[string]int) {
	for _, id := range keys(dealt) {
		v := e.unit(id)
		if k := int(e.fx(v, content.FxHurtMana)); k > 0 && dealt[id] > 0 && v.HP > 0 && v.Faction != u.Faction {
			if n := min(k, e.stats(v).MaxMP-v.MP); n > 0 {
				v.MP += n
				e.emit("recover-mp", v.ID, "", n)
			}
		}
	}
}

// slow combines the movement penalties of one direct hit. A volley collects overlapping hits in pending
// before applying them once per foe (D-302). v takes the stronger of u's own 이동속도 저하 (저지 added on a shot; none on a counter or guard)
// and the slowing of the foes around — 견제사격 when an ordered shot or volley hit v,
// 유인 when the blow pushed v, the stronger of the two.
func (e *Engine) slow(u, v *Unit, x ext, derived, shot, pushed bool, pending map[string]int) {
	own, near := 0.0, 0.0
	if !derived {
		own = e.fx(u, content.FxRangedSlow)
		if shot {
			own += e.fx(u, content.FxShotSlow)
		}
	}
	if shot && x.ordered && x.basic && !e.sweeping {
		near = e.fx(u, content.FxSuppressCross)
	}
	if pushed {
		near = math.Max(near, e.fx(u, content.FxPushSlow))
	}
	turns := e.extendHarmful(u, 1) + int(e.fx(u, content.FxDebuffTurnsOnly))
	apply := func(q *Unit, k int) bool {
		if pending != nil {
			pending[q.ID] = max(pending[q.ID], k)
			return false
		}
		return e.applyStatus(q, "speed", turns, -k)
	}
	if k := int(math.Max(own, near)); k > 0 && v.HP > 0 {
		apply(v, k)
	}
	if k := int(near); k > 0 {
		for _, p := range [...]content.Point{{Y: -1}, {X: -1}, {X: 1}, {Y: 1}} {
			if q := e.occupied(v.X+p.X, v.Y+p.Y); q != nil && q.Faction != u.Faction && apply(q, k) {
				e.emit("effect", u.ID, q.ID, 0)
			}
		}
	}
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

// pushCell is the cell behind v as u strikes it (away from u, along the longer axis, or diagonally on
// a diagonal blow) and whether v can be pushed there: a cell its class can enter, with nobody on it.
func (e *Engine) pushCell(u, v *Unit) (content.Point, bool) {
	dx, dy := v.X-u.X, v.Y-u.Y
	switch {
	case abs(dx) > abs(dy):
		dx, dy = sign(dx), 0
	case abs(dy) > abs(dx):
		dx, dy = 0, sign(dy)
	default:
		dx, dy = sign(dx), sign(dy)
	}
	p := content.Point{X: v.X + dx, Y: v.Y + dy}
	s := e.data.Stages[e.state.Stage]
	if p.X < 0 || p.Y < 0 || p.X >= s.Width || p.Y >= s.Height || e.terrain(v, p.X, p.Y).Cost == 0 || e.occupied(p.X, p.Y) != nil {
		return p, false
	}
	return p, true
}

// answer is the kind of basic attack another one sets off.
type answer int

const (
	answerGuard   answer = iota // 호위: a blow and nothing more
	answerCounter               // a counter: it also pushes like u's own attack (돌파)
	answerAssist                // 협동: u's own attack in all but setting off answers of its own
)

// strikeBack is a basic attack set off by another one at rule coefficient x of a normal blow, and what it
// dealt to each victim. It is aimed at the first of aims and also hits the rest, each widened by u's area
// traits, and strikes twice like any attack of u's. u heals by what it deals.
func (e *Engine) strikeBack(u *Unit, aims []*Unit, x ext, kind answer) map[string]int {
	if kind == answerCounter {
		x.ailmentBonus = 1 // The attacker loses one turn of ailments when its current turn ends.
	}
	var vs []*Unit
	var area []content.Point
	share := map[string]float64{}
	for _, aim := range aims {
		hit, sh, ar := e.victims(u, aim, e.basic())
		for _, q := range hit {
			if share[q.ID] == 0 {
				vs = append(vs, q)
			}
			share[q.ID] = math.Max(share[q.ID], sh[q.ID])
		}
		area = append(area, ar...)
	}
	e.emitArea(u, area)
	dealt := e.attackOn(u, aims[0], vs, e.basic(), share, x, kind != answerAssist, kind != answerGuard, false)
	for _, n := range dealt {
		e.leech(u, n)
	}
	return dealt
}

// counterArt is what 반격술 adds to every blow of v's counters: its stance (CounterShare over PlainCounterShare)
// or its second stage, the stronger of the two, as one trait counts once.
func (e *Engine) counterArt(v *Unit) float64 {
	k := e.fx(v, content.FxCounterBoost)
	if v.Status["counter"].Turns > 0 {
		k = math.Max(k, e.data.Rules.CounterShare-e.data.Rules.PlainCounterShare)
	}
	return k
}

// counterBack is the target's counter-attack after it took u's physical action: every unit strikes back
// at an attacker in its reach, and one with 응징 at an attacker anywhere.
func (e *Engine) counterBack(u, v *Unit) {
	if v.HP <= 0 || u.HP <= 0 || confused(v) || !e.has(v, content.FxRetaliate) && !e.inRange(v, u, e.basic()) {
		return
	}
	e.strikeBack(v, []*Unit{u}, e.counterBlow(u, v), answerCounter)
}

// counterBlow is what v's counter at u carries: PlainCounterShare (raised by 참격) as its rule coefficient and 반격술
// added to each of its blows; whoever of those it strikes holds 반격피해감소 takes that off the blow it receives.
func (e *Engine) counterBlow(u, v *Unit) ext {
	return ext{rule: e.data.Rules.PlainCounterShare + e.fx(v, content.FxHeavy), plus: e.counterArt(v), answer: true, counter: true}
}

// guard is what 호위 does after u's melee attack on the struck: each ally next to one of them that has
// 호위 and reaches u strikes back once at its share.
func (e *Engine) guard(u *Unit, struck []*Unit) {
	done := map[string]bool{}
	for _, q := range struck {
		for _, p := range ring {
			w := e.occupied(q.X+p.X, q.Y+p.Y)
			if w == nil || done[w.ID] || w.Faction != q.Faction || u.HP <= 0 || confused(w) {
				continue
			}
			if k := e.fx(w, content.FxGuardian); k > 0 && e.inRange(w, u, e.basic()) {
				done[w.ID] = true
				e.strikeBack(w, []*Unit{u}, ext{rule: k, answer: true}, answerGuard)
			}
		}
	}
}

// victims are the units a physical action strikes with the share of full damage each takes, and the area:
// every cell its blow reaches besides its target's (splash, flank, pierce), taken or not.
func (e *Engine) victims(u, v *Unit, s content.Skill) (out []*Unit, share map[string]float64, area []content.Point) {
	share = map[string]float64{}
	add := func(q *Unit, k float64) {
		if q != nil && q.HP > 0 && q.Faction != u.Faction && k > share[q.ID] {
			if share[q.ID] == 0 {
				out = append(out, q)
			}
			share[q.ID] = k
		}
	}
	side := func(x, y int, k float64) { // struck besides the target: never more than the rules' share, raised by 참격
		if p := (content.Point{X: x, Y: y}); !slices.Contains(area, p) {
			area = append(area, p)
		}
		if m := e.data.Rules.SideShareMax; m > 0 {
			k = math.Min(k, m)
		}
		add(e.occupied(x, y), k+e.fx(u, content.FxHeavy))
	}
	if s.SideCoeff > 0 {
		add(v, 1)
		side(v.X-1, v.Y, s.SideCoeff)
		side(v.X+1, v.Y, s.SideCoeff)
		side(v.X, v.Y-1, s.SideCoeff)
		side(v.X, v.Y+1, s.SideCoeff)
		return
	}
	if s.Shape != content.ShapeSingle {
		for _, aim := range e.targets(u, v, s) {
			hit, sh, ar := e.victims(u, aim, single(s))
			for _, q := range hit {
				add(q, sh[q.ID])
			}
			for _, p := range ar {
				if !slices.Contains(area, p) {
					area = append(area, p)
				}
			}
		}
		return
	}
	add(v, 1)
	cross, square := e.fx(u, content.FxSplashCross), e.fx(u, content.FxSplashSquare)
	if e.rangedAttack(u, v, s) {
		cross = math.Max(cross, e.fx(u, content.FxSplashCrossRanged))
		square = math.Max(square, e.fx(u, content.FxSplashSquareRanged))
	}
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if dx == 0 && dy == 0 {
				continue
			}
			k := square
			if dx == 0 || dy == 0 {
				k = math.Max(k, cross)
			}
			if k > 0 {
				side(v.X+dx, v.Y+dy, k)
			}
		}
	}
	dx, dy := blowDir(u, v)
	if k := e.fx(u, content.FxFlank); k > 0 {
		side(v.X-dy, v.Y+dx, k)
		side(v.X+dy, v.Y-dx, k)
	}
	if k := e.fx(u, content.FxSweep); k > 0 && !e.rangedAttack(u, v, s) {
		for _, p := range ring { // the striker's own ring, on the target's side, but for the cell straight ahead
			if p.X*dx+p.Y*dy >= 0 && (p.X != dx || p.Y != dy) {
				side(u.X+p.X, u.Y+p.Y, k)
			}
		}
	}
	if k := e.fx(u, content.FxTrample); k > 0 && !e.rangedAttack(u, v, s) {
		side(u.X-dy, u.Y+dx, k)
		side(u.X+dy, u.Y-dx, k)
	}
	if k := math.Max(e.fx(u, content.FxPierce), s.Pierce); k > 0 {
		side(v.X+dx, v.Y+dy, k)
	}
	return
}

// blowDir is the one-cell direction of u's blow at v: along the longer axis, diagonal when both are as long.
func blowDir(u, v *Unit) (int, int) {
	dx, dy := v.X-u.X, v.Y-u.Y
	switch {
	case abs(dx) > abs(dy):
		return sign(dx), 0
	case abs(dx) < abs(dy):
		return 0, sign(dy)
	}
	return sign(dx), sign(dy)
}

// emitArea tells the replay which cells u's coming blow reaches besides its target's, so that nobody is
// shown walking into them while it lands.
func (e *Engine) emitArea(u *Unit, area []content.Point) {
	if len(area) > 0 {
		e.events = append(e.events, Event{Kind: "area", Actor: u.ID, Path: area})
	}
}

// ring is the eight cells around a unit.
var ring = [8]content.Point{{X: -1, Y: -1}, {Y: -1}, {X: 1, Y: -1}, {X: 1}, {X: 1, Y: 1}, {Y: 1}, {X: -1, Y: 1}, {X: -1}}

// targets are the units a skill reaches, by its shape: those of the opposite side for harm, the caster's
// side for help, both for a mixed skill.
func (e *Engine) targets(u, v *Unit, s content.Skill) []*Unit {
	shape := s.Shape
	dx, dy := sign(v.X-u.X), 0
	if abs(v.Y-u.Y) > abs(v.X-u.X) {
		dx, dy = 0, sign(v.Y-u.Y)
	}
	out := []*Unit{}
	for _, id := range keys(e.unitIDs) {
		q := e.unit(id)
		if q.HP <= 0 {
			continue
		}
		if friendly(s) != (q.Faction == u.Faction) && s.Kind != content.KindMixed {
			continue
		}
		in := false
		switch shape {
		case content.ShapeAll:
			in = e.inRange(u, q, s)
		case content.ShapeCross:
			in = dist(q.X, q.Y, v.X, v.Y) <= 1
		case content.ShapeSquare:
			in = abs(q.X-v.X) <= 1 && abs(q.Y-v.Y) <= 1
		case content.ShapeLine:
			for i := 1; i <= s.Length; i++ {
				in = in || q.X == u.X+dx*i && q.Y == u.Y+dy*i
			}
		default:
			in = q.ID == v.ID
		}
		if in {
			out = append(out, q)
		}
	}
	return out
}

// friendly tells whether the skill helps those it reaches.
func friendly(s content.Skill) bool { return s.Kind == content.KindHeal || s.Kind == content.KindBuff }

func (e *Engine) useSkill(u *Unit, c Command) error {
	s, err := e.skillDef(c)
	if err != nil {
		return err
	}
	v, err := e.validateSkill(u, c, s)
	if err != nil {
		return err
	}
	e.caster, e.castMP = u.ID, u.MP
	defer func() { e.caster = "" }()
	if n := e.cost(u, s); n > 0 {
		hp, _ := e.payable(u, n)
		u.MP = max(0, u.MP-n)
		if hp > 0 {
			u.HP -= hp
			e.emit("damage", u.ID, u.ID, hp)
		}
		e.emit("cost", u.ID, "", n)
	}
	if hp := e.hpCost(u, s); hp > 0 {
		u.HP -= hp
		e.emit("damage", u.ID, u.ID, hp)
	}
	if c.Kind == "attack" {
		u.Attacked = true
	}
	start := len(e.events)
	if s.Kind == content.KindPhysical || s.Kind == content.KindMagic {
		// an ordered attack fixes its 보복 and takes out its 재기 and 격려, used or missed (rules-traits.md 0.9)
		e.reprisalActor = u.ID
		e.reprisalBonus = float64(u.Status["reprisal"].Turns) * e.fx(u, content.FxReprisal)
		e.aimAt, e.aimShare, e.critLanded = v.ID, e.held(u), false
		if q := e.occupied(v.X, v.Y); v.ID == "" && q != nil {
			e.aimAt = q.ID // a spell cast at a cell: the one standing on it
		}
		u.Comeback = 0
		delete(u.Status, "encourage")
		e.exposed = nil
		defer func() {
			e.reprisalActor, e.reprisalBonus, e.aimAt, e.aimShare, e.critLanded, e.exposed = "", 0, "", 0, false, nil
		}()
	}
	if s.Kind == content.KindPhysical {
		e.physical(u, v, s, c)
	} else {
		e.spell(u, v, s, c)
	}
	if k := e.fx(u, content.FxCritHeal); k > 0 && e.critLanded { // 전의: once the exchange is over, once an action
		e.mend(u, u, floorDown(float64(e.stats(u).MaxHP)*k), "")
	}
	e.afterFalls(start)
	return nil
}

// afterFalls is what each foe felled by the events from start on sets off once the exchange is over, fall by fall
// (afterFall), from the one whose blow felled it. A fall to poison, burn or the ground sets off nothing: it comes
// at a turn start, not here.
func (e *Engine) afterFalls(start int) {
	events := append([]Event(nil), e.events[start:]...)
	for i, event := range events {
		if event.Kind != "retreat" {
			continue
		}
		for j := i - 1; j >= 0; j-- {
			if hit := events[j]; hit.Kind == "damage" && hit.Target == event.Actor {
				e.afterFall(e.unit(hit.Actor), e.unit(event.Actor))
				break
			}
		}
	}
}

// afterFall is what u's felling v sets off, in a fight or a duel (rules-traits.md 0.9 5): u regains spell points
// (격파), shakes the foes around (위압, 위진화하) and heartens its allies around (승세), and then sweeps on with 요극
// unless a sweep is under way.
func (e *Engine) afterFall(u, v *Unit) {
	e.absorbMana(u, v)
	e.rout(u, v)
	e.crush(u, v)
	e.surge(u)
	if !e.sweeping {
		e.retreatSweep(u, v, false)
	}
}

// absorbMana is what 격파 does when u defeats v: u regains a share of its max spell points (up to the max), or
// takes the spell points v had left (absorb).
func (e *Engine) absorbMana(u, v *Unit) {
	if u == nil || v == nil || u.HP <= 0 {
		return
	}
	if k := e.fx(u, content.FxKillManaPct); k > 0 {
		full := e.stats(u).MaxMP
		if n := min(full-u.MP, floorDown(float64(full)*k)); n > 0 {
			u.MP += n
			e.emit("recover-mp", u.ID, "", n)
		}
	}
	if !e.has(u, content.FxAbsorbMana) {
		return
	}
	n := min(e.stats(u).MaxMP-u.MP, v.MP)
	if n <= 0 {
		return
	}
	u.MP += n
	v.MP -= n
	e.emit("effect", u.ID, u.ID, n)
}

// confused tells whether the unit is under 혼란: it neither moves nor acts, and answers no blow (counter, assist,
// guardian, reflection, 경계, 역계).
func confused(u *Unit) bool { return u.Status["confusion"].Turns > 0 }

// cure lifts every harmful status and stat/speed/range debuff off the unit.
func cure(v *Unit) {
	for k, st := range v.Status {
		if content.IsHarmful(k, st.Value) {
			delete(v.Status, k)
		}
	}
}

func ailing(v *Unit) bool {
	for k, st := range v.Status {
		if content.IsHarmful(k, st.Value) && (st.Turns > 0 || st.Value < 0) {
			return true
		}
	}
	return false
}

// rout is what 위압 and 위풍 do when u defeats v: the foes of u in the eight cells around v lose heart.
func (e *Engine) rout(u, v *Unit) {
	if u == nil || v == nil || u.HP <= 0 {
		return
	}
	R := e.data.Rules
	for id := range content.StatStatuses {
		if !e.has(u, content.FxRout+id) {
			continue
		}
		for _, p := range ring {
			if q := e.occupied(v.X+p.X, v.Y+p.Y); q != nil && q.Faction != u.Faction {
				e.applyStatus(q, id, e.debuffTurns(u), -R.BuffPercent)
				e.emit("effect", u.ID, q.ID, 0)
			}
		}
	}
}

// crush is what 위진화하 does when u fells v: every stat of the foes in the eight cells around v drops.
func (e *Engine) crush(u, v *Unit) {
	if u == nil || v == nil || u.HP <= 0 || !e.has(u, content.FxCrush) {
		return
	}
	R := e.data.Rules
	for _, p := range ring {
		if q := e.occupied(v.X+p.X, v.Y+p.Y); q != nil && q.Faction != u.Faction && q.HP > 0 {
			for _, id := range keys(content.StatStatuses) {
				e.applyStatus(q, id, R.BuffTurns, -R.BuffPercent)
			}
			e.emit("effect", u.ID, q.ID, 0)
		}
	}
}

// surge is what 승세 does when u fells a foe: every other ally of u in the eight cells around u that holds it
// gains its buff until its side's turn ends, no longer by 강화 연장.
func (e *Engine) surge(u *Unit) {
	if u == nil || u.HP <= 0 {
		return
	}
	for _, p := range ring {
		q := e.occupied(u.X+p.X, u.Y+p.Y)
		if q == nil || q.Faction != u.Faction {
			continue
		}
		for _, id := range statNames {
			if e.has(q, content.FxAllyRoutBuff+id) && e.applyStatus(q, id, 1, e.data.Rules.BuffPercent) {
				e.emit("effect", u.ID, q.ID, 0)
			}
		}
	}
}

// single is the attack an area skill makes on each of its targets, widened by the attacker's area traits
// like a basic attack.
func single(s content.Skill) content.Skill {
	s.Shape, s.Each = content.ShapeSingle, false
	return s
}

// physical resolves a physical action: one attack on all its victims, or, for a skill that strikes each
// target on its own, a blow with its own exchange on each of them in turn, the aimed one first.
func (e *Engine) physical(u, v *Unit, s content.Skill, c Command) {
	if !s.Each {
		hit, share, area := e.victims(u, v, s)
		e.emitArea(u, area)
		e.exchange(u, v, hit, share, s, c)
		return
	}
	aims := e.targets(u, v, s)
	slices.SortStableFunc(aims, func(a, b *Unit) int { return btoi(b == v) - btoi(a == v) })
	for i, q := range aims {
		if u.HP <= 0 {
			return
		}
		if q.HP <= 0 {
			continue
		}
		if i > 0 {
			e.emit("next-strike", u.ID, q.ID, 0)
		}
		hit, share, area := e.victims(u, q, single(s))
		e.emitArea(u, area)
		e.exchange(u, q, hit, share, s, c)
	}
}

// chargeShock is what 돌격 does when u's melee blow hurt the aim v after u walked far enough: v's defense drops.
func (e *Engine) chargeShock(u, v *Unit, dealt int, melee bool) {
	if k := int(e.fx(u, content.FxChargeShock)); k > 0 && u.Steps >= k && melee && dealt > 0 && v.HP > 0 {
		e.applyStatus(v, "defense", e.debuffTurns(u), -e.data.Rules.BuffPercent)
	}
}

// struck is what one attack dealt to each victim and which victims it felled.
type struck struct {
	by     *Unit
	dealt  map[string]int
	felled map[string]bool
	spell  bool
}

func (e *Engine) strikes(by *Unit, dealt map[string]int, spell bool) struck {
	felled := map[string]bool{}
	for id, n := range dealt {
		felled[id] = n > 0 && e.unit(id).HP == 0
	}
	return struck{by: by, dealt: dealt, felled: felled, spell: spell}
}

// exchange is one attack on its victims with what answers it: allies' assists and the victims' counters.
// An assist counts as its striker's own attack (experience, the fall it causes, the victim's pouch) but sets
// off no assist, counter or guard of its own.
func (e *Engine) exchange(u, v *Unit, hit []*Unit, share map[string]float64, s content.Skill, c Command) {
	hp := u.HP
	melee := map[string]bool{}
	for _, q := range hit {
		melee[q.ID] = !e.rangedAttack(u, q, s)
	}
	dealt, total := e.attackOn(u, v, hit, s, share, ext{basic: c.Kind == "attack"}, false, true, false), 0
	attacks := []struck{e.strikes(u, dealt, c.Kind == "skill")}
	delete(u.Status, "sure_crit")
	for _, q := range hit {
		total += dealt[q.ID]
		if melee[q.ID] {
			delete(q.Status, "guard")
		}
	}
	e.chargeShock(u, v, dealt[v.ID], melee[v.ID])
	for _, id := range keys(e.unitIDs) {
		w := e.unit(id)
		k := e.fx(w, content.FxAssist)
		if k == 0 || w.ID == u.ID || w.HP <= 0 || w.Faction != u.Faction || confused(w) || !u.ActsIn(e.state.Turn, e.state.Army) {
			continue
		}
		var reach []*Unit
		for _, q := range hit {
			if q.HP > 0 && e.inRange(w, q, e.basic()) {
				reach = append(reach, q)
			}
		}
		if len(reach) == 0 {
			continue
		}
		slices.SortStableFunc(reach, func(a, b *Unit) int { return btoi(b == v) - btoi(a == v) })
		d := e.strikeBack(w, reach, ext{rule: k}, answerAssist)
		e.chargeShock(w, reach[0], d[reach[0].ID], !e.rangedAttack(w, reach[0], e.basic()))
		attacks = append(attacks, e.strikes(w, d, false))
	}
	var closeIn []*Unit
	for _, q := range hit {
		if melee[q.ID] {
			closeIn = append(closeIn, q)
		}
	}
	for _, q := range hit {
		e.counterBack(u, q)
	}
	e.guard(u, closeIn)
	for _, a := range attacks {
		hitAny := false
		for _, id := range keys(a.dealt) {
			if n := a.dealt[id]; n > 0 {
				hitAny = true
				e.emit("attack-hit", a.by.ID, id, n)
				e.actionXP(a.by, e.unit(id), a.spell, a.felled[id])
			}
		}
		if !hitAny {
			for _, id := range keys(a.dealt) {
				e.missXP(a.by, e.unit(id), a.spell)
			}
		}
	}
	e.leech(u, total)
	for _, a := range attacks {
		for _, id := range keys(a.dealt) {
			if a.dealt[id] > 0 {
				e.pouchHeal(e.unit(id))
			}
		}
	}
	if u.HP < hp {
		e.pouchHeal(u) // hurt by a counter
	}
}

// pouchHeal is the bean a unit with a ration pouch eats once an attack has hurt it and left it standing:
// only when a whole bean's heal fits under its full strength, and only while a bean is left to eat. Like an
// item it uses, the bean heals more with 물심양면 and is shared with the weakest ally around with 보급.
func (e *Engine) pouchHeal(v *Unit) {
	n := int(e.fx(v, content.FxPouchHeal))
	if v.HP <= 0 || n <= 0 || e.stats(v).MaxHP-v.HP < n {
		return
	}
	st, item := e.stock(v), e.data.Rules.PouchItem
	if st[item] < 1 {
		return
	}
	st[item]--
	n = int(float64(n) * (1 + e.fx(v, content.FxItemPower) + e.fx(v, content.FxPouchBonus)))
	e.emit("pouch-heal", v.ID, "", e.heal(v, v, n, "pouch-heal"))
	if !e.has(v, content.FxItemShare) {
		return
	}
	if w := e.weakestAround(v, v.Faction); w != nil {
		e.emit("pouch-heal", w.ID, v.ID, e.heal(v, w, n, "pouch-heal")) // the target is the one whose pouch it was
	}
}

// spell resolves a magic, status, buff, heal or mixed skill on every unit it reaches.
func (e *Engine) spell(u, v *Unit, s content.Skill, c Command) {
	e.castSpell(u, v, s, c, false)
}

func (e *Engine) castSpell(u, v *Unit, s content.Skill, c Command, reflected bool) {
	R := e.data.Rules
	hp := u.HP
	dealt := map[string]int{}
	var struck []*Unit
	taught := map[string]int{} // what each unit the cast reached teaches alone: the more of its damage's and its help's
	teach := func(q *Unit, n int) { taught[q.ID] = max(taught[q.ID], n) }
	apply := func(q *Unit, derived bool) {
		ally := q.Faction == u.Faction // a mixed spell is a buff on the caster's side and a scheme on the other
		if !ally && (s.Kind == content.KindMagic || s.Kind == content.KindStatus || s.Kind == content.KindMixed) && q.Status["ward_magic"].Turns > 0 {
			delete(q.Status, "ward_magic")
			e.defenseXP(q, u, true)
			e.events = append(e.events, Event{Kind: "miss", Actor: u.ID, Target: q.ID, Text: "ward_magic"})
			return
		}
		if s.Kind == content.KindMagic {
			struck = append(struck, q)
			x := ext{ordered: !reflected && u.ID == e.caster}
			x.aim = x.ordered && q.ID == e.aimAt
			n, hit, crit := e.strike(u, q, s, blow{share: 1, derived: reflected, x: x})
			if x.aim {
				e.aimAt = ""
			}
			dealt[q.ID] += n
			if crit && s.TerrainTurns == 0 {
				e.markCell(q.X, q.Y, s.Element)
			}
			if hit && q.HP > 0 && !ally && e.has(u, content.FxSpellInvert) {
				invertBuffs(q)
			}
			if hit && q.HP > 0 && e.has(u, content.FxDispelBuffs) {
				stripBuffs(q)
			}
			if hit && n > 0 && q.HP > 0 {
				turns := e.debuffTurns(u)
				for stat := range content.StatStatuses {
					if e.has(u, content.FxSpellStat+stat) {
						e.applyStatus(q, stat, turns, -R.BuffPercent)
					}
				}
			}
			if slow := int(e.fx(u, content.FxSpellSlow)); hit && n > 0 && q.HP > 0 && slow > 0 {
				if e.applyStatus(q, "speed", e.extendHarmful(u, 1)+int(e.fx(u, content.FxDebuffTurnsOnly)), -slow) {
					e.emit("effect", u.ID, q.ID, 0)
				}
			}
			if k := int(e.fx(u, content.FxErosion)); hit && n > 0 && q.HP > 0 && k > 1 {
				if e.applyStatus(q, erosion, e.extendHarmful(u, erosionTurns), k) {
					e.emit("effect", u.ID, q.ID, 0)
				}
			}
			if root := int(e.fx(u, content.FxSpellRoot)); hit && n > 0 && q.HP > 0 && root > 0 {
				if e.applyStatus(q, "root", e.extendHarmful(u, root), 0) {
					e.emit("effect", u.ID, q.ID, 0)
				}
			}
			if !derived && e.has(q, content.FxReflect) && q.HP > 0 && u.HP > 0 && !confused(q) {
				e.events = append(e.events, Event{Kind: "counter-spell", Actor: q.ID, Target: u.ID, Text: c.Skill})
				e.castSpell(q, u, s, c, true)
			}
			return
		}
		if float64(e.roll(rollSpellHit, 100)) >= e.effectiveHit(u, q, e.hitChance(u, q, s)) {
			e.emit("miss", u.ID, q.ID, 0)
			return
		}
		if (s.Kind == content.KindStatus || s.Kind == content.KindMixed) && !derived && !ally && e.has(q, content.FxReflectStatus) && !confused(q) {
			e.emit("effect", q.ID, u.ID, 0)
			q = u // 역계: the status turns back on its caster
		}
		broke := false // 파진 takes the foe's buffs before the spell's own debuff lands (rules-traits.md 파진)
		if (s.Kind == content.KindStatus || s.Kind == content.KindMixed) && !ally && q != u {
			if e.has(u, content.FxSpellInvert) {
				broke = invertBuffs(q)
			}
			if e.has(u, content.FxDispelBuffs) {
				broke = stripBuffs(q) || broke
			}
		}
		useful := false
		recovered := 0
		turns := s.Duration
		if s.Kind == content.KindBuff || s.Kind == content.KindMixed && ally {
			if turns >= 2 {
				turns += int(e.fx(u, content.FxBuffExtend))
			}
			turns += int(e.fx(u, content.FxBuffExtendAll))
		}
		if s.Kind == content.KindStatus || s.Kind == content.KindMixed && !ally {
			turns += int(e.fx(u, content.FxDebuffTurns))
			if parts := strings.Split(s.Effect, "+"); content.StatStatuses[parts[0]] || s.Effect == "speed" || s.Effect == "range" {
				turns += int(e.fx(u, content.FxDebuffTurnsOnly))
			}
		}
		effect := s.Effect
		if effect == "attack" && s.AcademyBuff && e.unitClass(q).Weapon == "fan" {
			effect = "mind"
		}
		switch effect {
		case "heal":
			actual := e.heal(u, q, e.healAmount(u, s.Coeff), "")
			e.encourage(u, q, actual)
			useful = actual > 0
		case "heal_missing": // Coeff is the share of its lost HP it gets back
			actual := e.heal(u, q, floorDown(float64(e.stats(q).MaxHP-q.HP)*s.Coeff), "")
			e.encourage(u, q, actual)
			useful = actual > 0
		case "swift": // an attack buff for the skill's turns and Coeff more movement this turn
			useful = e.applyStatus(q, "attack", turns, R.BuffPercent)
			useful = e.applyStatus(q, "speed", 1, int(s.Coeff)) || useful
		case "cure":
			useful = ailing(q)
			cure(q)
		case "refill":
			recovered = max(0, min(e.stats(q).MaxMP-q.MP, int(s.Coeff)))
			q.MP += recovered
			useful = recovered > 0
		case "meditate": // Coeff is the share of its max spell points it gathers
			recovered = max(0, min(e.stats(q).MaxMP-q.MP, int(float64(e.stats(q).MaxMP)*s.Coeff)))
			q.MP += recovered
			useful = recovered > 0
		case "invert":
			useful = invertBuffs(q)
		case "speed", "range", "physical_guard", "magic_guard":
			val := int(s.Coeff)
			if effect == "range" && val > 0 {
				val = e.rangeBuff(s)
			}
			fresh := q.Status[effect].Turns <= 0
			useful = e.applyStatus(q, effect, turns, val)
			if st := q.Status[effect]; s.PrepConsume && q.ID == u.ID && fresh && st.Turns > 0 {
				st.Prep = true // 저격's reach is for this action only; one merged into a longer buff stays (P-360)
				q.Status[effect] = st
			}
		default:
			if parts := strings.Split(effect, "+"); content.StatStatuses[parts[0]] {
				p := R.BuffPercent
				if s.Kind == content.KindStatus || s.Kind == content.KindMixed && !ally {
					p = -p
				}
				for _, id := range parts {
					useful = e.applyStatus(q, id, turns, p) || useful
				}
			} else {
				useful = e.applyStatus(q, s.Effect, turns, 0)
			}
		}
		if (s.Kind == content.KindStatus || s.Kind == content.KindMixed) && !ally {
			if root := int(e.fx(u, content.FxSpellRoot)); useful && q.HP > 0 && root > 0 {
				if e.applyStatus(q, "root", e.extendHarmful(u, root), 0) {
					e.emit("effect", u.ID, q.ID, 0)
				}
			}
			e.poisonOnHit(u, q, 0)
		}
		useful = useful || broke
		if ally && s.Kind != content.KindStatus && e.has(u, content.FxSpellCure) {
			useful = ailing(q) || useful
			cure(q)
		}
		e.emit("effect", u.ID, q.ID, recovered)
		// Support spells provide training only when they did something: a heal on a full unit, a buff on one that
		// already has it as long, a debuff an enemy already carries teach nothing. Readying a stance teaches nothing.
		if u.Faction == "ally" && useful && !s.Prep {
			teach(q, e.supportXP(u, q))
		}
	}
	if s.Effect == "clear_marks" { // 지형정비: the embers, wet patches and rubble in the 3x3 round the target go
		cleared := e.clearMarks(v.X, v.Y)
		e.emit("effect", u.ID, v.ID, 0)
		if cleared && u.Faction == "ally" {
			e.xp(u.Character, e.supportXP(u, v))
		}
		return
	}
	s = e.widened(u, s)
	reached := e.targets(u, v, s)
	for _, q := range reached {
		apply(q, reflected)
	}
	if kinds := spreadKinds(s); len(kinds) > 0 {
		e.spread(u, v, s, reached, kinds, "", func(q *Unit) { apply(q, reflected) })
	}
	if s.TerrainTurns > 0 {
		st := e.data.Stages[e.state.Stage]
		for y := max(0, v.Y-1); y <= min(st.Height-1, v.Y+1); y++ {
			for x := max(0, v.X-1); x <= min(st.Width-1, v.X+1); x++ {
				e.placeMark(x, y, s.Element, s.TerrainTurns)
			}
		}
	}
	if s.Shape == content.ShapeSingle && s.Mode != content.ModeSelf && e.has(u, content.FxChain) {
		if q := e.weakestAround(v, v.Faction); q != nil {
			apply(q, reflected)
		}
	}
	for _, q := range struck {
		if n := dealt[q.ID]; n > 0 {
			e.emit("spell-hit", u.ID, q.ID, n)
			teach(q, e.actionXPAmount(u, q, true, q.HP == 0))
			e.pouchHeal(q)
		}
	}
	if len(taught) == 0 {
		for _, q := range struck {
			teach(q, e.missXPAmount(u, q, true))
		}
	}
	if n := areaXP(slices.Collect(maps.Values(taught)), R.ExpAreaShare); n > 0 {
		e.xp(u.Character, n)
	}
	e.spirit(u, dealt)
	if k := e.fx(u, content.FxSpellLeech); k > 0 && s.Kind == content.KindMagic {
		e.heal(u, u, int(float64(e.stats(u).MaxHP)*k), "")
	}
	if k := e.fx(u, content.FxSpellLeechDamage); k > 0 && s.Kind == content.KindMagic {
		total := 0
		for _, n := range dealt {
			total += n
		}
		e.mend(u, u, int(float64(total)*k), "")
	}
	if u.HP < hp {
		e.pouchHeal(u) // hurt by a reflected spell
	}
}

// widened is s as u casts it: 아군지원 widens a 독려 or 상태이상치료 spell (Skill.Support) one shape, a single
// target to a cross and a cross to a square.
func (e *Engine) widened(u *Unit, s content.Skill) content.Skill {
	if !s.Support || !e.has(u, content.FxWidenSupport) {
		return s
	}
	switch s.Shape {
	case content.ShapeSingle:
		s.Shape = content.ShapeCross
	case content.ShapeCross:
		s.Shape = content.ShapeSquare
	}
	return s
}

// spreadKinds are the kinds of buff among the seven (five stats, movement, range) a buff skill puts on its
// targets, none for any other skill: what 인덕 spreads.
func spreadKinds(s content.Skill) []string {
	if s.Kind != content.KindBuff {
		return nil
	}
	if s.Effect == "swift" {
		return []string{"attack", "speed"}
	}
	var out []string
	for _, id := range strings.Split(s.Effect, "+") {
		if content.StatStatuses[id] || id == "speed" || id == "range" {
			out = append(out, id)
		}
	}
	return out
}

// spread is what 인덕 does after u put a buff of kinds on first, the allies its range around v reached: put puts
// the same buff once more on the allies in the same range around the ally next to v (u too, never v) who gains the
// most from it: the most allies not in first, then the most kinds they do not hold yet, then the first id. With the
// second stage every ally in each range then recovers 5% of its max HP for each kind of buff it holds. A spread
// buff spreads no further. shown is what shows its heals (heal).
func (e *Engine) spread(u, v *Unit, s content.Skill, first []*Unit, kinds []string, shown string, put func(q *Unit)) {
	if !e.has(u, content.FxBuffSpread) {
		return
	}
	e.spreadHeal(u, first, shown)
	var best *Unit
	bestNew, bestKinds := -1, -1
	for _, p := range ring {
		c := e.occupied(v.X+p.X, v.Y+p.Y)
		if c == nil || c.Faction != u.Faction {
			continue
		}
		fresh, gain := 0, 0
		for _, q := range e.targets(u, c, s) {
			if !slices.ContainsFunc(first, func(f *Unit) bool { return f.ID == q.ID }) {
				fresh++
			}
			for _, k := range kinds {
				if q.Status[k].Turns <= 0 {
					gain++
				}
			}
		}
		if fresh > bestNew || fresh == bestNew && (gain > bestKinds || gain == bestKinds && c.ID < best.ID) {
			best, bestNew, bestKinds = c, fresh, gain
		}
	}
	if best == nil {
		return
	}
	second := e.targets(u, best, s)
	for _, q := range second {
		put(q)
	}
	e.spreadHeal(u, second, shown)
}

// spreadHeal is 인덕's second stage on the allies a buff of u's just reached: each recovers its share of max HP
// for every kind of buff it holds now (five at most).
func (e *Engine) spreadHeal(u *Unit, reached []*Unit, shown string) {
	if k := e.fx(u, content.FxSpreadHeal); k > 0 {
		for _, q := range reached {
			e.mend(u, q, floorDown(float64(e.stats(q).MaxHP)*k*float64(buffKinds(q, true))), shown)
		}
	}
}

// weakestAround is the living unit of the faction in the eight cells around v with the least HP (the first
// in id order on a tie), or nil: the one 연환 and 보급 also reach.
func (e *Engine) weakestAround(v *Unit, faction string) *Unit {
	var best *Unit
	for _, id := range keys(e.unitIDs) {
		w := e.unit(id)
		if w.ID == v.ID || w.HP <= 0 || w.Faction != faction || abs(w.X-v.X) > 1 || abs(w.Y-v.Y) > 1 {
			continue
		}
		if best == nil || w.HP < best.HP {
			best = w
		}
	}
	return best
}

// buffStatuses are the statuses that help their holder besides stat raises: 파진 strips them with those.
var buffStatuses = map[string]bool{"speed": true, "range": true, "counter": true, "guard": true, "sure_crit": true, holdGround: true,
	"stance_pierce": true, "stance_cross": true, "stance_cross_30": true, "stance_square": true, "physical_guard": true, "magic_guard": true,
	"ward_physical": true, "ward_magic": true}

// stripBuffs removes every buff the unit holds.
// stripBuffs ends q's buffs, reporting whether it had any.
func stripBuffs(q *Unit) bool {
	any := false
	for k, st := range q.Status {
		if (k == "speed" || k == "range") && st.Value <= 0 {
			continue
		}
		if buffStatuses[k] || content.StatStatuses[k] && st.Value > 0 {
			delete(q.Status, k)
			any = true
		}
	}
	return any
}

// invertBuffs flips every positive stat, speed or range buff on q into an equal debuff for the remaining turns.
func invertBuffs(q *Unit) bool {
	any := false
	for k, st := range q.Status {
		if (content.StatStatuses[k] || k == "speed" || k == "range") && st.Value > 0 {
			st.Value, st.Prep = -st.Value, false
			q.Status[k] = st
			any = true
		}
	}
	return any
}

// healAmount is what a heal spell of coefficient coeff restores: a share that grows with the caster's level plus
// half its mind (Rules.HealLevelScale, HealMindShare), so a low-mind healer still heals and a high-mind one does not
// outgrow the rest; the caster's medicine adds to it.
func (e *Engine) healAmount(u *Unit, coeff float64) int {
	R := e.data.Rules
	level := float64(e.char(u.Character).Level + R.StatLevelBase)
	base := level*R.HealLevelScale + float64(e.stats(u).Mind)*R.HealMindShare
	return int(base * coeff * (1 + e.fx(u, content.FxHealBonus)))
}
func (e *Engine) useItem(u *Unit, c Command) error {
	it, ok := e.data.Items[c.Item]
	if !ok {
		return fail("InvalidItem")
	}
	if it.Effect == content.ItemPromote || it.Effect == content.ItemLearnTrait {
		return fail("PromoteAway") // seals and manuals are used off the field (promoteAway)
	}
	if u.Acted {
		return fail("ActionSpent")
	}
	if confused(u) {
		return fail("Confused")
	}
	v := e.unit(c.Target)
	if v == nil || v.HP <= 0 || v.Faction != u.Faction || dist(u.X, u.Y, v.X, v.Y) > 1 {
		return fail("InvalidTarget")
	}
	stock := e.stock(u)
	if stock[c.Item] < 1 {
		return fail("MissingItem")
	}
	stock[c.Item]--
	users := []*Unit{v}
	if e.has(u, content.FxItemShare) {
		if w := e.weakestAround(v, u.Faction); w != nil {
			users = append(users, w)
		}
	}
	itemPower := 1 + e.fx(u, content.FxItemPower)
	n := int(float64(it.Amount) * itemPower)
	nMP := int(float64(it.MPAmount) * itemPower)
	for _, w := range users {
		actual, actualMP, useful := 0, 0, false
		switch it.Effect {
		case content.ItemMP: // a drink pours past the brim: what it holds is all added
			actual = n
			w.MP += actual
		case content.ItemHPMP:
			actual = e.heal(u, w, n, "item")
			e.encourage(u, w, actual)
			actualMP = nMP
			w.MP += actualMP
		case content.ItemCure:
			useful = ailing(w)
			cure(w)
		default:
			actual = e.heal(u, w, n, "item")
			e.encourage(u, w, actual)
		}
		e.events = append(e.events, Event{Kind: "item", Actor: u.ID, Target: w.ID, Amount: actual, MPAmount: actualMP})
		if (actual > 0 || actualMP > 0 || useful) && u.Faction == "ally" {
			e.xp(u.Character, e.supportXP(u, w)) // like a support spell; a full bar teaches nothing
		}
	}
	return nil
}

// armyOrder lists the armies (faction colors) of a turn's side in the order they move: the stage's
// Armies first, then any other color in the order its first unit appears. alive tells which still
// have a unit on the field.
func (e *Engine) armyOrder(turn string) (order []string, alive map[string]bool) {
	alive = map[string]bool{}
	seen := map[string]bool{}
	var found []string
	for _, id := range keys(e.unitIDs) {
		u := e.unit(id)
		if !u.ActsIn(turn, "") {
			continue
		}
		if !seen[u.Color] {
			seen[u.Color] = true
			found = append(found, u.Color)
		}
		if u.HP > 0 {
			alive[u.Color] = true
		}
	}
	for _, a := range e.data.Stages[e.state.Stage].Armies {
		if seen[a.Faction] {
			order = append(order, a.Faction)
			delete(seen, a.Faction)
		}
	}
	for _, c := range found {
		if seen[c] {
			order = append(order, c)
		}
	}
	return order, alive
}

// nextArmy is the first army of the side after the one given ("" for the first) that still has a unit.
func (e *Engine) nextArmy(turn, after string) (string, bool) {
	order, alive := e.armyOrder(turn)
	passed := after == ""
	for _, a := range order {
		if passed && alive[a] {
			return a, true
		}
		if a == after {
			passed = true
		}
	}
	return "", false
}

func (e *Engine) endFaction() {
	R := e.data.Rules
	ending, endingArmy := e.state.Turn, e.state.Army
	for _, id := range keys(e.unitIDs) {
		u := e.unit(id)
		if !u.ActsIn(ending, endingArmy) {
			continue
		}
		if !u.Done {
			e.standFast(u) // a unit left standing when its side ends the turn holds its ground too
		}
		u.WalkedLastTurn = u.Steps > 0
		u.LastSteps, u.Steps = u.Steps, 0 // 기동전 keeps the walk through the other side's turn; 기습 counts only the unit's own
		for _, k := range keys(u.Status) {
			if k == "reprisal" {
				delete(u.Status, k)
				continue
			}
			s := u.Status[k]
			if k == "counter" || k == holdGround || k == reversal || k == "encourage" {
				continue // counter, 진지고수 and 반전 end on their own, at the unit's next turn; 격려 when it is used
			}
			s.Turns--
			if s.Turns <= 0 {
				delete(u.Status, k)
			} else {
				u.Status[k] = s
			}
		}
	}
	// the player's army, then each allied AI army, then each enemy army, one at a time; an AI turn
	// without an army (a save from before armies) was the whole side
	next := func(turn, after string) bool {
		if turn == ending && after == "" {
			return false
		}
		if a, ok := e.nextArmy(turn, after); ok {
			e.state.Turn, e.state.Army = turn, a
			return true
		}
		return false
	}
	switch {
	case ending == "ally" && (next("support", "") || next("enemy", "") || next("third", "")):
	case ending == "support" && (next("support", endingArmy) || next("enemy", "") || next("third", "")):
	case ending == "enemy" && (next("enemy", endingArmy) || next("third", "")):
	case ending == "third" && next("third", endingArmy):
	default:
		e.state.Turn, e.state.Army = "ally", ""
		e.state.Round++
		e.ageTerrain()
	}
	starting := e.state.Turn
	e.turnStarted = ""
	if starting != ending {
		e.turnStarted = starting // turnstart conditions hold when a side begins, not for each of its armies
	}
	// damage over time first; what each unit holds after it, so the recovery below can be reported
	for _, id := range keys(e.unitIDs) {
		u := e.unit(id)
		if u.HP <= 0 || !u.ActsIn(starting, e.state.Army) {
			continue
		}
		if e.has(u, content.FxCleanse) {
			cure(u)
		}
		if e.has(u, content.FxPassAilments) {
			e.passAilments(u)
		}
		if e.has(u, content.FxStealBuffs) {
			e.stealBuffs(u)
		}
		delete(u.Status, "counter")
		delete(u.Status, holdGround)
		delete(u.Status, reversal)
		u.Steps, u.LastSteps = 0, 0
		st := e.stats(u)
		if u.Status["poison"].Turns > 0 {
			e.dot(u, "poison", st.MaxHP*R.PoisonPercent/100)
		}
		if u.Status["burn"].Turns > 0 {
			e.dot(u, "burn", st.MaxHP*R.BurnPercent/100)
		}
		if n := e.groundToll(u, st.MaxHP); n > 0 {
			e.dot(u, "terrain", n) // the ground itself hurts: standing in fire
		}
	}
	hp, mp := map[string]int{}, map[string]int{}
	for _, id := range keys(e.unitIDs) {
		if u := e.unit(id); u.HP > 0 {
			hp[id], mp[id] = u.HP, u.MP
		}
	}
	for _, id := range keys(e.unitIDs) {
		u := e.unit(id)
		if u.HP <= 0 || !u.ActsIn(starting, e.state.Army) {
			continue
		}
		st := e.stats(u)
		recovery := 1 + e.fx(u, content.FxManaRegen)
		if !u.WalkedLastTurn {
			recovery += e.fx(u, content.FxStillRecovery)
		}
		t := e.CellProps(u.X, u.Y)
		r := st.Recovery
		if t.Ambush {
			r += int(e.fx(u, content.FxGuerrillaMana))
		}
		r = int(float64(r) * recovery)
		if t.RestHP > 0 {
			e.heal(u, u, st.MaxHP*t.RestHP/100, recoverHP)
		}
		if t.RestMP > 0 {
			r *= t.RestMP
		}
		// the buffs its traits put on it every turn, and 인덕 spreading them (rules-traits.md 0.13)
		auto := e.turnBuffs(u)
		var kinds []string
		for _, id := range keys(auto) {
			e.applyStatus(u, id, R.BuffTurns, auto[id])
			if content.StatStatuses[id] || id == "speed" || id == "range" {
				kinds = append(kinds, id)
			}
		}
		if len(kinds) > 0 {
			e.spread(u, u, content.Skill{Kind: content.KindBuff, Shape: content.ShapeSingle}, []*Unit{u}, kinds, recoverHP, func(q *Unit) {
				for _, id := range kinds {
					e.applyStatus(q, id, R.BuffTurns, auto[id])
				}
			})
		}
		if k := e.fx(u, content.FxRegen); k > 0 {
			e.heal(u, u, int(float64(st.MaxHP)*k), recoverHP)
		}
		if k := e.fx(u, content.FxWoundRegen); k > 0 {
			e.heal(u, u, floorDown(float64(st.MaxHP-u.HP)*k), recoverHP)
		}
		if k := e.fx(u, content.FxGuerrillaRegen); k > 0 && t.Ambush {
			e.heal(u, u, floorDown(float64(st.MaxHP)*k), recoverHP)
		}
		u.MP = max(u.MP, min(st.MaxMP, u.MP+r)) // MP over the max from a drink stays
		if k := int(e.fx(u, content.FxHaste)); k > 0 {
			e.applyStatus(u, "speed", R.BuffTurns, k)
		}
		u.Moved = false
		u.MovedFrom = nil
		u.Acted = false
		u.Prepped = false
		u.Attacked = false
		u.Done = false
		if u.InvulnTurns > 0 {
			u.InvulnTurns--
		}
		// Self-buff stage 3 (4-orthogonal cross aura + self, 3 turns) & 8-way formations (1 turn + FxBuffExtendAll)
		extAll := int(e.fx(u, content.FxBuffExtendAll))
		if k := int(e.fx(u, content.FxCrossAuraHaste)); k > 0 {
			for _, p := range []content.Point{{}, {X: 1}, {X: -1}, {Y: 1}, {Y: -1}} {
				if q := e.occupied(u.X+p.X, u.Y+p.Y); q != nil && q.Faction == u.Faction {
					e.applyStatus(q, "speed", 3+extAll, k)
				}
			}
		}
		for sid := range content.StatStatuses {
			if e.has(u, content.FxCrossAuraBuff+sid) {
				for _, p := range []content.Point{{}, {X: 1}, {X: -1}, {Y: 1}, {Y: -1}} {
					if q := e.occupied(u.X+p.X, u.Y+p.Y); q != nil && q.Faction == u.Faction {
						e.applyStatus(q, sid, 3+extAll, R.BuffPercent)
					}
				}
			}
		}
		if k := int(e.fx(u, content.FxAuraHasteSelf)); k > 0 {
			for _, p := range append([]content.Point{{}}, ring[:]...) {
				if q := e.occupied(u.X+p.X, u.Y+p.Y); q != nil && q.Faction == u.Faction {
					e.applyStatus(q, "speed", 1+extAll, k)
				}
			}
		}
		for sid := range content.StatStatuses {
			if e.has(u, content.FxAuraBuffSelf+sid) {
				for _, p := range append([]content.Point{{}}, ring[:]...) {
					if q := e.occupied(u.X+p.X, u.Y+p.Y); q != nil && q.Faction == u.Faction {
						e.applyStatus(q, sid, 1+extAll, R.BuffPercent)
					}
				}
			}
		}
	}
	// Auras are deduplicated per recipient, independent of component iteration order: each kind
	// comes once, from the first neighbour that has it.
	for _, id := range keys(e.unitIDs) {
		v := e.unit(id)
		if !v.ActsIn(starting, e.state.Army) || v.HP <= 0 {
			continue
		}
		clearStats := e.has(v, content.FxAuraCleanStats)
		got := map[string]bool{}
		for _, aid := range keys(e.unitIDs) {
			u := e.unit(aid)
			if u.ID == v.ID || u.HP <= 0 || u.Faction != v.Faction || abs(u.X-v.X) > 1 || abs(u.Y-v.Y) > 1 {
				continue
			}
			once := func(key string) float64 {
				k := e.fx(u, key)
				if k <= 0 || got[key] {
					return 0
				}
				got[key] = true
				return k
			}
			clearStats = clearStats || e.has(u, content.FxAuraCleanStats)
			st := e.stats(v)
			if k := once(content.FxAura); k > 0 {
				e.heal(u, v, int(float64(st.MaxHP)*k), recoverHP)
			}
			if k := once(content.FxAuraWoundHeal); k > 0 {
				e.heal(u, v, int(float64(st.MaxHP-v.HP)*k), recoverHP)
			}
			if k := once(content.FxAuraMana); k > 0 {
				v.MP = max(v.MP, min(st.MaxMP, v.MP+int(float64(st.MaxMP)*k)))
			}
			if k := once(content.FxAuraHaste); k > 0 {
				e.applyStatus(v, "speed", R.BuffTurns, int(k))
			}
			for sid := range content.StatStatuses {
				if once(content.FxAuraBuff+sid) > 0 {
					e.applyStatus(v, sid, R.BuffTurns, R.BuffPercent)
				}
			}
		}
		if clearStats {
			cure(v) // 교화: its ailments and debuffs, as 각성 lifts them
		}
	}
	for _, id := range keys(hp) {
		u := e.unit(id)
		if n := u.HP - hp[id]; n > 0 {
			e.emit("recover-hp", id, "", n)
		}
		if n := u.MP - mp[id]; n > 0 {
			e.emit("recover-mp", id, "", n)
		}
	}
	e.emit("turn", "", starting, e.state.Round)
	e.events[len(e.events)-1].Text = e.state.Army
}

// stealBuffs is what 변절 does at u's turn start (rules-traits.md 변절): of the foes in the eight cells around it, the
// one with the most kinds of buff among the five stats, movement and range (the first by unit ID on a tie) loses
// them all to u, each as strong and with as many turns left as it had.
func (e *Engine) stealBuffs(u *Unit) {
	var from *Unit
	most := 0
	for _, p := range ring {
		q := e.occupied(u.X+p.X, u.Y+p.Y)
		if q == nil || q.Faction == u.Faction {
			continue
		}
		if n := len(boosts(q)); n > most || n == most && n > 0 && q.ID < from.ID {
			from, most = q, n
		}
	}
	if from == nil {
		return
	}
	for _, id := range boosts(from) {
		st := from.Status[id]
		delete(from.Status, id)
		e.applyStatus(u, id, st.Turns, st.Value)
	}
	e.emit("effect", u.ID, from.ID, 0)
}

// groundToll is the HP the cell u stands on takes from it at its turn start (rules-traits.md 0.13 ②): the share of
// its max a burning cell takes (embers: 10%), as many times over as its 침식 says when a mark takes it, and nothing
// from embers when it has 화덕성군 or ignore_tile_state.
func (e *Engine) groundToll(u *Unit, maxHP int) int {
	return e.groundTollAt(u, u.X, u.Y, maxHP)
}

func (e *Engine) groundTollAt(u *Unit, x, y, maxHP int) int {
	c := e.Cell(x, y)
	p := e.data.Props(c).RestHP
	if p >= 0 {
		return 0
	}
	stRest := e.data.States[string(c.State)].RestHP
	if stRest != nil && *stRest < 0 && e.has(u, content.FxIgnoreTileState) {
		return 0
	}
	times := 1
	if stRest != nil && e.markCellState(c) {
		if string(c.State) == e.data.Rules.CritMarks["fire"] && e.has(u, content.FxEmberImmune) {
			return 0
		}
		if k := u.Status[erosion]; k.Turns > 0 && k.Value > 1 {
			times = k.Value
		}
	}
	return maxHP * -p * times / 100
}

// GroundTollAt reports the turn-start HP loss id would take standing on (x, y).
func (e *Engine) GroundTollAt(id string, x, y int) int {
	u := e.unit(id)
	if u == nil {
		return 0
	}
	return e.groundTollAt(u, x, y, e.stats(u).MaxHP)
}

// passAilments transfers harmful statuses and stat debuffs to one adjacent enemy.
func (e *Engine) passAilments(u *Unit) {
	for _, p := range ring {
		w := e.occupied(u.X+p.X, u.Y+p.Y)
		if w == nil || w.Faction == u.Faction || w.HP <= 0 {
			continue
		}
		moved := false
		for _, k := range keys(u.Status) {
			st := u.Status[k]
			if content.IsHarmful(k, st.Value) && e.applyStatus(w, k, st.Turns, st.Value) {
				if content.IsAilment(k) {
					transferred := w.Status[k]
					transferred.Source = st.Source
					w.Status[k] = transferred
				}
				delete(u.Status, k)
				moved = true
			}
		}
		if moved {
			e.emit("effect", u.ID, w.ID, 0)
			return
		}
	}
}
func (e *Engine) dot(v *Unit, id string, n int) {
	if v.HP <= 0 || v.InvulnTurns > 0 {
		return
	}
	spared := v.Spared
	if source := e.unit(v.Status[id].Source); source != nil {
		if id == "poison" {
			n = int(float64(n) * (1 + e.fx(source, content.FxPoisonBoost)))
			if e.data.Rules.PoisonNonLethal {
				n = min(n, max(0, v.HP-1))
			}
		}
		actual := e.hurt(v, n, source)
		if actual > 0 && v.HP == 0 {
			e.actionXP(source, v, false, true)
		}
	} else {
		if id == "poison" && e.data.Rules.PoisonNonLethal {
			n = min(n, max(0, v.HP-1))
		}
		n = e.spare(v, min(v.HP, n))
		if e.undying(v) {
			n = min(n, v.HP-1)
		}
		v.HP -= n
		e.emit("damage", "", v.ID, n)
		if v.HP == 0 {
			e.emit("retreat", v.ID, "", 0)
		}
	}
	if !spared && v.InvulnTurns > 0 {
		v.InvulnTurns = 2 // 호운 at its own turn start: it holds through this turn and the losses of its next start
	}
}

// stock is the item pouch the unit draws from: its own for NPCs, the party's for player units.
func (e *Engine) stock(u *Unit) map[string]int {
	if u.NPC() {
		return u.Items
	}
	return e.state.Inventory
}
