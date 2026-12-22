package core

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"sort"
	"srpg/internal/content"
	"strings"
)

func (e *Engine) LegalActions(actor string) Options {
	out := Options{Commands: []Command{}}
	if len(e.state.Learning) > 0 {
		for _, id := range e.state.Learning {
			for _, t := range e.learnable(e.char(id)) {
				if e.char(id).Points >= e.data.Traits[t].Cost {
					out.Commands = append(out.Commands, Command{Kind: "learn", Actor: id, Trait: t})
				}
			}
			out.Commands = append(out.Commands, Command{Kind: "learn_close", Actor: id})
		}
		return out
	}
	if e.Deploying() {
		if actor == "" {
			if e.deploymentReady() {
				out.Commands = append(out.Commands, Command{Kind: "deployment_finish"})
			}
		} else if contains(e.state.Deployment, actor) {
			if e.unit(actor) != nil {
				out.Commands = append(out.Commands, Command{Kind: "unplace", Actor: actor})
				for _, p := range e.data.Stages[e.state.Stage].Allies {
					if e.canReposition(actor, p) {
						out.Commands = append(out.Commands, Command{Kind: "reposition", Actor: actor, X: p.X, Y: p.Y})
					}
				}
			} else {
				for _, p := range e.data.Stages[e.state.Stage].Allies {
					if e.deploymentCell(actor, p) {
						out.Commands = append(out.Commands, Command{Kind: "place", Actor: actor, X: p.X, Y: p.Y})
					}
				}
			}
		}
		return out
	}
	u := e.unit(actor)
	if !e.canOrder(u) {
		return out
	}
	out.Commands = append(out.Commands, Command{Kind: "wait", Actor: actor})
	for _, p := range e.moves(u) {
		out.Commands = append(out.Commands, Command{Kind: "move", Actor: actor, X: p.X, Y: p.Y})
	}
	kinds := []string{""}
	kinds = append(kinds, e.unitSkills(u)...)
	for _, sk := range kinds {
		k := "skill"
		if sk == "" {
			k = "attack"
		}
		s, _ := e.skillDef(Command{Kind: k, Skill: sk})
		if s.TerrainTurns > 0 {
			if e.validateSkillUse(u, Command{Kind: k, Actor: actor, Skill: sk}, s) == nil {
				st := e.data.Stages[e.state.Stage]
				for _, p := range e.ActionCells(Command{Kind: k, Actor: actor, Skill: sk}) {
					if p.X >= 0 && p.Y >= 0 && p.X < st.Width && p.Y < st.Height {
						out.Commands = append(out.Commands, Command{Kind: k, Actor: actor, Skill: sk, X: p.X, Y: p.Y})
					}
				}
			}
			continue
		}
		for _, id := range keys(e.unitIDs) {
			c := Command{Kind: k, Actor: actor, Target: id, Skill: sk}
			if s.Mode == content.ModeSelf && id != actor {
				continue
			}
			if _, err := e.validateSkill(u, c, s); err == nil {
				out.Commands = append(out.Commands, c)
			}
		}
	}
	if !u.Acted && !confused(u) {
		stock := e.stock(u)
		for _, item := range keys(stock) {
			if stock[item] < 1 || e.data.Items[item].Effect == content.ItemPromote || e.data.Items[item].Effect == content.ItemLearnTrait { // seals and manuals are used off the field
				continue
			}
			for _, id := range keys(e.unitIDs) {
				v := e.unit(id)
				if v.HP > 0 && v.Faction == u.Faction && dist(u.X, u.Y, v.X, v.Y) <= 1 {
					out.Commands = append(out.Commands, Command{Kind: "item", Actor: actor, Target: id, Item: item})
				}
			}
		}
	}
	return out
}

func (e *Engine) canOrder(u *Unit) bool {
	return e.state.Phase == "battle" && u != nil && u.HP > 0 && u.ActsIn(e.state.Turn, e.state.Army) && !u.Done
}

// MoveAttackOptions returns legal destinations and the cheapest origin for a basic attack on each target.
// Ties prefer staying put, then cells in map order.
func (e *Engine) MoveAttackOptions(actor string) ([]content.Point, map[string]content.Point) {
	u := e.unit(actor)
	if len(e.state.Learning) > 0 || !e.canOrder(u) {
		return nil, nil
	}
	start := content.Point{X: u.X, Y: u.Y}
	cost, _ := e.reach(u)
	moves := moveDestinations(start, cost)
	s := e.basic()
	if err := e.validateSkillUse(u, Command{Kind: "attack", Actor: actor}, s); err != nil {
		return moves, nil
	}
	if s.Mode == content.ModeSelf {
		return moves, map[string]content.Point{actor: start}
	}

	stage := e.data.Stages[e.state.Stage]
	targets := make(map[content.Point]string)
	leaving := make(map[content.Point]bool)
	for id := range e.unitIDs {
		v := e.unit(id)
		if v.HP <= 0 || v.Faction == u.Faction {
			continue
		}
		p := content.Point{X: v.X, Y: v.Y}
		targets[p] = id
		if content.Leaves(v.Policy) && slices.Contains(stage.GoalCells(v.Goal, v.GoalArea), p) {
			leaving[p] = true
		}
	}
	offsets := e.offsets(u, s)
	attackFrom := make(map[string]content.Point)
	record := func(id string, from content.Point) {
		if old, found := attackFrom[id]; !found || cost[from] < cost[old] {
			attackFrom[id] = from
		}
	}
	check := func(from content.Point) {
		for _, d := range offsets {
			p := content.Point{X: from.X + d.X, Y: from.Y + d.Y}
			if id, ok := targets[p]; ok && (from == start || !leaving[p]) {
				record(id, from)
			}
		}
	}
	check(start)
	if stage.TurnLimit > 0 && e.state.Round > stage.TurnLimit {
		return moves, attackFrom
	}
	var exits []content.Point
	if content.Leaves(u.Policy) {
		exits = stage.GoalCells(u.Goal, u.GoalArea)
	}
	for _, p := range moves {
		if !slices.Contains(exits, p) {
			check(p)
			continue
		}
		// An actor leaving the map can let battle events run before its next action.
		sb, err := Restore(e.data, e.Snapshot())
		if err != nil {
			continue
		}
		if _, err := sb.Apply(Command{Kind: "move", Actor: actor, X: p.X, Y: p.Y}); err != nil {
			continue
		}
		for _, c := range sb.LegalActions(actor).Commands {
			if c.Kind == "attack" {
				record(c.Target, p)
			}
		}
	}
	return moves, attackFrom
}

func (e *Engine) Preview(c Command) (Preview, error) {
	u := e.unit(c.Actor)
	if e.state.Phase != "battle" || u == nil || u.HP <= 0 {
		return Preview{}, fail("InvalidActor")
	}
	if !u.ActsIn(e.state.Turn, e.state.Army) {
		return Preview{}, fail("NotYourTurn")
	}
	if u.Done {
		return Preview{}, fail("ActionSpent")
	}
	if c.Kind == "item" {
		it, ok := e.data.Items[c.Item]
		if !ok {
			return Preview{}, fail("InvalidItem")
		}
		if it.Effect == content.ItemPromote || it.Effect == content.ItemLearnTrait {
			return Preview{}, fail("PromoteAway")
		}
		if u.Acted {
			return Preview{}, fail("ActionSpent")
		}
		if confused(u) {
			return Preview{}, fail("Confused")
		}
		v := e.unit(c.Target)
		if v == nil || v.HP <= 0 || v.Faction != u.Faction || dist(u.X, u.Y, v.X, v.Y) > 1 {
			return Preview{}, fail("InvalidTarget")
		}
		if e.stock(u)[c.Item] < 1 {
			return Preview{}, fail("MissingItem")
		}
		users := []*Unit{v}
		if e.has(u, content.FxItemShare) {
			if w := e.weakestAround(v, u.Faction); w != nil {
				users = append(users, w)
			}
		}
		itemPower := 1 + e.fx(u, content.FxItemPower)
		n := int(float64(it.Amount) * itemPower)
		nMP := int(float64(it.MPAmount) * itemPower)
		p := Preview{Hit: 100, Targets: []string{v.ID}}
		o := e.char(u.Character)
		var rem int
		var hasDep bool
		if o != nil {
			rem = o.XPShareRemainder
			if d := e.char(o.Deputy); d != nil && !d.Dead {
				hasDep = true
			}
		}
		for i, w := range users {
			actual, actualMP, useful := 0, 0, false
			switch it.Effect {
			case content.ItemMP:
				actual = n
				if i == 0 {
					p.MPRecovery = actual
				}
			case content.ItemHPMP:
				actual = e.healed(w, n)
				actualMP = nMP
				if i == 0 {
					p.Healing = actual
					p.MPRecovery = actualMP
				}
			case content.ItemCure:
				useful = ailing(w)
			default:
				actual = e.healed(w, n)
				if i == 0 {
					p.Healing = actual
				}
			}
			if (actual > 0 || actualMP > 0 || useful) && u.Faction == "ally" && o != nil && !o.Dead && !u.AI {
				gained := e.supportXP(u, w)
				if gained > 0 {
					if hasDep {
						s := gained*e.data.Rules.DeputyLeadShare + rem
						rem = s % 100
						gained = s / 100
					}
					p.XP += gained
				}
			}
		}
		p.CritXP = p.XP
		return p, nil
	}
	s, err := e.skillDef(c)
	if err != nil {
		return Preview{}, err
	}
	v, err := e.validateSkill(u, c, s)
	if err != nil {
		return Preview{}, err
	}
	p := Preview{Cost: e.cost(u, s), Effect: s.Effect}
	if v.ID != "" {
		p.Hit = e.hitChanceFor(u, v, s, true)
	}
	phys := s.Kind == content.KindPhysical
	if v.ID != "" && (phys || s.Kind == content.KindMagic) {
		p.Crit = math.Min(100, e.critChance(u, v, s))
	}
	if phys {
		p.Double = math.Min(100, e.doubleChance(u, v, s))
	}
	var hit []*Unit
	share := map[string]float64{}
	if phys {
		hit, share, _ = e.victims(u, v, s)
	} else {
		hit = e.targets(u, v, e.widened(u, s))
	}
	var singles, critSingles []int // a spell's experience per unit it reaches, summed as one cast (areaXP)
	gain := func(normal, crit int) {
		if phys {
			p.XP += normal
			p.CritXP += crit
			return
		}
		singles, critSingles = append(singles, normal), append(critSingles, crit)
	}
	aim := v.ID // the one 재기 and 격려 go to, as useSkill picks it: a spell cast at a cell aims at whoever stands there
	if w := e.occupied(v.X, v.Y); aim == "" && w != nil {
		aim = w.ID
	}
	for _, q := range hit {
		if v.ID == "" {
			p.Hit += e.hitChanceFor(u, q, s, true) / float64(len(hit))
		}
		p.Targets = append(p.Targets, q.ID)
		heal := 0
		if s.Effect == "heal" {
			heal = e.healed(q, e.healAmount(u, s.Coeff))
			p.Healing += heal
		}
		if phys || s.Kind == content.KindMagic {
			k := 1.0
			if phys {
				k = share[q.ID]
			}
			x := ext{ordered: true, aim: q.ID == aim}
			normal := floorDown(e.bulwark(q, e.damageAt(u, q, s, x)*k))
			x.crit = true
			crit := floorDown(e.bulwark(q, e.damageAt(u, q, s, x)*k))
			p.MaxDamage += crit
			if p.Damage == nil {
				p.Damage, p.CritDamage = map[string]int{}, map[string]int{}
			}
			p.Damage[q.ID], p.CritDamage[q.ID] = normal, crit
			gain(e.actionXPAmount(u, q, c.Kind == "skill", normal >= q.HP), e.actionXPAmount(u, q, c.Kind == "skill", crit >= q.HP))
		} else if u.Faction == "ally" && !s.Prep && (s.Effect != "heal" || heal > 0) {
			gain(e.supportXP(u, q), e.supportXP(u, q))
		}
	}
	p.XP += areaXP(singles, e.data.Rules.ExpAreaShare)
	p.CritXP += areaXP(critSingles, e.data.Rules.ExpAreaShare)
	return p, nil
}

// SetDamagePct scales the damage of every blow to pct percent; the setting travels with snapshots,
// so previews and trial copies deal the same damage.
func (e *Engine) SetDamagePct(pct int) {
	if pct != e.state.DamagePct {
		e.state.DamagePct = pct
		e.note(Command{Kind: OpScale, Option: "damage", Count: pct})
	}
}

// SetImmortal keeps units standing: no blow brings them below 1 HP. who is a comma-separated list of characters,
// "ally" for every unit of the player's side. Only the simulators use it (cmd/_campaign -immortal), to follow a
// campaign past battles its AI player would lose; it is not saved.
func (e *Engine) SetImmortal(who string) { e.immortal = who }

// SimGrant gives the party n of an item, a piece of equipment or money, as a reward would. Only the simulators use it
// (cmd/_campaign -subs, the bonus objectives its AI player misses).
func (e *Engine) SimGrant(item string, n int) { e.gain(item, n) }

// SimLevel lifts every officer in the party to at least level (promoted and refitted), for balance runs.
func (e *Engine) SimLevel(level int) {
	for _, id := range keys(e.charIDs) {
		e.joinAt(e.char(id), level)
	}
}

func (e *Engine) undying(v *Unit) bool {
	if e.immortal == "" {
		return false
	}
	for _, w := range strings.Split(e.immortal, ",") {
		if w == v.Character || w == "ally" && v.Faction == "ally" {
			return true
		}
	}
	return false
}

// Guided reports whether the screen has shown guide kind's first showing in this game.
func (e *Engine) Guided(kind string) bool { return e.state.Guided[kind] }

// MarkGuided notes that guide kind's first showing has been seen; like the settings above it changes the state
// without a command, and a retry keeps it. The map is replaced, not changed: committed states share it.
func (e *Engine) MarkGuided(kind string) {
	if e.state.Guided[kind] {
		return
	}
	defer e.note(Command{Kind: OpGuided, Option: kind})
	m := maps.Clone(e.state.Guided)
	if m == nil {
		m = map[string]bool{}
	}
	m[kind] = true
	e.state.Guided = m
}

// SetXPPct scales the experience every battle action earns to pct percent.
func (e *Engine) SetXPPct(pct int) {
	if pct != e.state.XPPct {
		e.state.XPPct = pct
		e.note(Command{Kind: OpScale, Option: "xp", Count: pct})
	}
}

// Difficulty returns the campaign's current difficulty definition.
func (e *Engine) Difficulty() content.Difficulty { return e.difficulty() }

// CanChangeDifficulty tells whether the campaign's difficulty may be changed right now (during exploration).
func (e *Engine) CanChangeDifficulty() bool {
	return e.state.Phase == "scenario" && e.state.Explore != ""
}

// SetDifficulty changes the campaign's difficulty during exploration.
func (e *Engine) SetDifficulty(id string) error {
	if !e.CanChangeDifficulty() {
		return fail("WrongPhase")
	}
	if _, ok := e.data.Rules.DifficultyOf(id); !ok {
		return fail("UnknownDifficulty")
	}
	if id != e.state.Difficulty {
		e.state.Difficulty = id
		e.state.Revision++
		e.note(Command{Kind: OpDifficulty, Option: id})
	}
	return nil
}

// Restore rebuilds an engine from a state saved with this data; one saved before the data changed, or under
// the rules before the ver6 growth reform, fails with ChangedContent, which RestoreChanged takes anyway.
func Restore(d *content.Data, s State) (*Engine, error) {
	return reported(restore(d, cloneState(s), true))
}

func slotMatches(equipSlot, slot string) bool {
	return equipSlot == slot || (equipSlot == "accessory" && slot == "accessory2")
}

// RestoreChanged restores a state saved before the data last changed (while the game is still being
// made, a save should outlive an edited line or map); the engine carries the data's hash from then on.
func RestoreChanged(d *content.Data, s State) (*Engine, error) {
	s = copyOf(s)
	s.ContentHash = d.Hash
	migrateRules(d, &s)
	adaptCharacters(d, &s)
	applyRevisions(d, &s)
	adaptStock(d, &s)
	if s.Checkpoint != nil {
		s.Checkpoint.ContentHash = d.Hash
		migrateRules(d, s.Checkpoint)
		adaptCharacters(d, s.Checkpoint)
		applyRevisions(d, s.Checkpoint)
		adaptStock(d, s.Checkpoint)
		if n := d.Node(s.Checkpoint.Node); n.Kind == "battle" {
			old := s.Checkpoint.Stage
			s.Checkpoint.Stage = d.StageIndex(n.Stage)
			if s.Stage == old {
				s.Stage = s.Checkpoint.Stage
			}
		}
	}
	if n := d.Node(s.Node); n.Kind == "battle" {
		s.Stage = d.StageIndex(n.Stage)
	}
	return reported(restore(d, s, true))
}

// migrateRules carries a state saved under the rules before the ver6 growth reform over to the current ones.
func migrateRules(d *content.Data, s *State) {
	if s.Rules == rulesV5 {
		migrateV6(d, s)
		s.Rules = RulesVersion
	}
}

// RestoreWarned, when set, hears the rule mismatches a release build lets a restore pass with (lenientRestore),
// with the state they were found in.
var RestoreWarned func(warnings []string, s State)

func reported(e *Engine, warnings []string, err error) (*Engine, error) {
	if err == nil && len(warnings) > 0 && RestoreWarned != nil {
		RestoreWarned(warnings, e.Snapshot())
	}
	return e, err
}

// applyRevisions replays every sequential Migration.Revisions entry newer than s.DataRev once.
// Traits removed from an officer's personal Learn list are forgotten (along with higher stages in
// the same trait group) and their learn cost is refunded to Points, while traits learned via
// manuals (ManualLearned) are always preserved.
func applyRevisions(d *content.Data, s *State) {
	latest := d.Migration.LatestRev()
	if s.DataRev >= latest {
		return
	}
	for _, rev := range d.Migration.Revisions {
		if rev.Rev <= s.DataRev {
			continue
		}
		if len(rev.OfficerRemoved) == 0 {
			continue
		}
		for _, o := range append(pointers(s.Characters), pointers(s.Away)...) {
			if o.Temp || o.Placement {
				continue
			}
			dropped := rev.OfficerRemoved[o.TraitDef()]
			if len(dropped) == 0 {
				continue
			}
			groups := map[string]bool{}
			for _, tid := range dropped {
				groups[d.TraitGroup(tid)] = true
			}
			kept := o.Learned[:0:0]
			for _, x := range o.Learned {
				if !slices.Contains(o.ManualLearned, x) && groups[d.TraitGroup(x)] {
					cost := d.Traits[x].Cost
					if cost <= 0 {
						cost = d.Rules.LearnCost
					}
					o.Points += cost
					continue
				}
				kept = append(kept, x)
			}
			o.Learned = kept
			// If a deputy-granting trait was refunded and the officer no longer has FxDeputyAppoint, clear deputy.
			if o.Deputy != "" {
				canDep := false
				for _, t := range append(append(slices.Clone(innate(o)), o.Learned...), d.FreeTrait(o.Class)) {
					if d.Traits[t].Effects[content.FxDeputyAppoint] > 0 {
						canDep = true
						break
					}
				}
				if !canDep {
					o.Deputy = ""
				}
			}
		}
	}
	s.DataRev = latest
}

// adaptStock drops the items and stored equipment the data no longer has.
func adaptStock(d *content.Data, s *State) {
	maps.DeleteFunc(s.Inventory, func(id string, _ int) bool { _, ok := d.Items[id]; return !ok })
	maps.DeleteFunc(s.Warehouse, func(id string, _ int) bool { _, ok := d.Equipment[id]; return !ok })
}

// adaptCharacters fits the party of a save to edited data: a learned trait the data dropped turns
// into the one it merged into or is forgotten, an
// officer whose class the data moved out of his old line takes the class his level reaches on the new one, and
// a piece of equipment the officer can no longer wear goes back to the warehouse.
func adaptCharacters(d *content.Data, s *State) {
	for _, o := range append(pointers(s.Characters), pointers(s.Away)...) {
		def, ok := d.Characters[o.Def]
		if !ok {
			continue
		}
		o.Learned = currentTraits(d, o.Learned)
		if o.TraitsOverride != nil {
			*o.TraitsOverride = currentTraits(d, *o.TraitsOverride)
		}
		if o.Temp || o.Placement {
			continue
		}
		if _, ok := d.Classes[o.Class]; !ok || !classReachable(d, d.ClassLine(def.Class)[0], o.Class) {
			o.Class = d.PromotedAt(o.Def, def.Class, o.Level)
		}
		held := append(append([]string{}, innate(o)...), o.Learned...)
		for _, slot := range slices.Sorted(maps.Keys(o.Equipment)) {
			eq := o.Equipment[slot]
			if v, ok := d.Equipment[eq]; ok && slotMatches(v.Slot, slot) && (d.Carries(d.Classes[o.Class], held, v) || slices.Contains(o.Gifts, eq)) {
				continue
			}
			delete(o.Equipment, slot)
			if _, ok := d.Equipment[eq]; ok {
				if s.Warehouse == nil {
					s.Warehouse = map[string]int{}
				}
				s.Warehouse[eq]++
			}
		}
	}
}

// currentTraits is ids without the traits the data no longer has, each turned into what it merged into (Migration)
// where that is not already held.
func currentTraits(d *content.Data, ids []string) []string {
	out := ids[:0:0]
	for _, id := range ids {
		if _, ok := d.Traits[id]; !ok {
			id = d.Migration.Removed[id]
		}
		if id != "" && !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out
}

func pointers[T any](s []T) []*T {
	p := make([]*T, len(s))
	for i := range s {
		p[i] = &s[i]
	}
	return p
}

// knownDifficulty tells whether a save's difficulty is one the rules still have.
func knownDifficulty(d *content.Data, id string) bool {
	_, ok := d.Rules.DifficultyOf(id)
	return ok || id == "normal"
}

// corrupt is a restore failure: the code the screens translate, then what in the state broke the check.
func corrupt(code, format string, a ...any) error {
	return fmt.Errorf("%s: %s", code, fmt.Sprintf(format, a...))
}

// restore checks a saved state and builds its engine. A broken shape (an unknown id, a unit off the map, two on
// one cell) always fails. A state that only breaks a rule (gear the class cannot carry, a status the list lacks)
// fails too, unless lenientRestore: then the engine runs it and the mismatch comes back as a warning.
func restore(d *content.Data, s State, checkpoint bool) (*Engine, []string, error) {
	R := d.Rules
	if s.AI != AIPolicyVersion || !knownDifficulty(d, s.Difficulty) || s.Format != 5 || s.Core != CoreVersion || s.Rules != RulesVersion && s.Rules != rulesV5 || s.Content != d.Version {
		return nil, nil, fail("IncompatibleSave")
	}
	if s.ContentHash != d.Hash || s.Rules == rulesV5 || s.DataRev < d.Migration.LatestRev() {
		return nil, nil, fail("ChangedContent")
	}
	var warnings []string
	bad := func(format string, a ...any) (*Engine, []string, error) {
		return nil, nil, corrupt("CorruptSave", format, a...)
	}
	// soft is a rule mismatch: nil when lenientRestore takes it as a warning, else the failure.
	soft := func(code, format string, a ...any) error {
		if lenientRestore {
			warnings = append(warnings, corrupt(code, format, a...).Error())
			return nil
		}
		return corrupt(code, format, a...)
	}
	for i, t := range s.TileStates {
		if s.Stage < 0 || s.Stage >= len(d.Stages) {
			break
		}
		st := d.Stages[s.Stage]
		if _, ok := d.States[t.State]; !ok && t.State != string(content.NoLayer) || t.X < 0 || t.Y < 0 || t.X >= st.Width || t.Y >= st.Height || t.Turns < 0 {
			return bad("tile state %q at (%d,%d) for %d turns", t.State, t.X, t.Y, t.Turns)
		}
		for _, o := range s.TileStates[:i] {
			if o.X == t.X && o.Y == t.Y {
				return bad("two tile states at (%d,%d)", t.X, t.Y)
			}
		}
	}
	if s.Stage < 0 || s.Stage >= len(d.Stages) {
		return bad("stage %d of %d", s.Stage, len(d.Stages))
	}
	if s.Inventory == nil || s.Warehouse == nil || s.Executed == nil || s.Flags == nil || s.Choices == nil {
		return bad("a nil map among inventory, warehouse, executed, flags and choices")
	}
	if !contains([]string{"scenario", "deployment", "battle", "result", "complete"}, s.Phase) {
		return bad("phase %q", s.Phase)
	}
	if s.Phase == "scenario" {
		n := d.Node(s.Node)
		if !content.Waiting(n.Kind) || n.Kind == "battle" && d.StageIndex(n.Stage) != s.Stage || n.Kind == "explore" && s.Explore != n.ID {
			return bad("scenario at node %q (%s) with stage %d and explore %q", s.Node, n.Kind, s.Stage, s.Explore)
		}
	}
	if s.Money < 0 {
		return bad("money %d", s.Money)
	}
	if s.Explore != "" && (s.Phase != "scenario" || d.Node(s.Explore).Kind != "explore" || d.Explores[d.Node(s.Explore).Explore].Areas[s.Spot.Area] == nil) {
		return bad("explore %q in phase %s at area %q", s.Explore, s.Phase, s.Spot.Area)
	}
	if s.Phase == "complete" && s.Node != "" || s.Ending != "" && (s.Phase != "complete" || d.Node(s.Ending).Kind != "end") {
		return bad("phase %s at node %q with ending %q", s.Phase, s.Node, s.Ending)
	}
	seen := map[string]bool{}
	for _, o := range s.Characters {
		def, ok := d.Characters[o.Def]
		switch _, cl := d.Classes[o.Class]; {
		case !ok:
			return bad("character %s: unknown def %q", o.ID, o.Def)
		case o.TraitSource != "" && (!d.Characters[o.TraitSource].Playable || d.Characters[o.TraitSource].Class != def.Class):
			return bad("character %s: invalid trait source %q", o.ID, o.TraitSource)
		case !cl:
			return bad("character %s: unknown class %q", o.ID, o.Class)
		case o.Temp != (def.Template || o.Placement):
			return bad("character %s: temp %v, template %v, placement %v", o.ID, o.Temp, def.Template, o.Placement)
		case !o.Temp && o.ID != o.Def:
			return bad("character %s: def %s differs", o.ID, o.Def)
		case seen[o.ID]:
			return bad("character %s twice", o.ID)
		case o.Level < 1 || o.Level > R.MaxLevel:
			return bad("character %s: level %d", o.ID, o.Level)
		case o.Equipment == nil:
			return bad("character %s: nil equipment", o.ID)
		}
		for slot, eq := range o.Equipment {
			if _, ok := d.Equipment[eq]; !ok {
				return bad("character %s: unknown equipment %q in %s", o.ID, eq, slot)
			}
		}
		var err error
		switch t := d.Classes[o.Class].Tier; {
		case !o.Placement && !classReachable(d, d.ClassLine(def.Class)[0], o.Class):
			err = soft("CorruptSave", "character %s: class %s is off the line of %s", o.ID, o.Class, def.Class)
		case o.Placement && !slices.ContainsFunc(d.ClassLine(def.Class), func(c string) bool { return d.ClassFamily(c) == d.ClassFamily(o.Class) }):
			err = soft("CorruptSave", "character %s: placed class %s is off the families of %s", o.ID, o.Class, def.Class)
		case o.XP < 0 || o.XP >= XPPerLevel || o.Points < 0 || o.XPShareRemainder < 0 || o.XPShareRemainder >= 100:
			err = soft("CorruptSave", "character %s: xp %d, points %d, share remainder %d", o.ID, o.XP, o.Points, o.XPShareRemainder)
		case !o.Placement && t > 0 && o.Level < R.PromoteLevels[t-1]:
			err = soft("CorruptSave", "character %s: class %s (tier %d) at level %d, below %d", o.ID, o.Class, t, o.Level, R.PromoteLevels[t-1])
		}
		if err != nil {
			return nil, nil, err
		}
		if o.TraitsOverride != nil {
			set := map[string]bool{}
			for _, id := range *o.TraitsOverride {
				if _, ok := d.Traits[id]; !ok || set[id] {
					if err := soft("CorruptSave", "character %s: innate trait %q unknown or repeated", o.ID, id); err != nil {
						return nil, nil, err
					}
				}
				set[id] = true
			}
		}
		seen[o.ID] = true
		learned := map[string]bool{}
		for _, t := range o.Learned {
			if _, ok := d.Traits[t]; !ok || learned[t] {
				if err := soft("CorruptSave", "character %s: learned trait %q unknown or repeated", o.ID, t); err != nil {
					return nil, nil, err
				}
			}
			learned[t] = true
		}
		held := append(append([]string{}, innate(&o)...), o.Learned...)
		for slot, eq := range o.Equipment {
			v := d.Equipment[eq]
			var err error
			if !slotMatches(v.Slot, slot) {
				err = soft("CorruptSave", "character %s: %s (a %s) in %s", o.ID, eq, v.Slot, slot)
			} else if !d.Carries(d.Classes[o.Class], held, v) && !slices.Contains(o.Gifts, eq) {
				err = soft("CorruptSave", "character %s: class %s cannot carry %s in %s", o.ID, o.Class, eq, slot)
			}
			if err != nil {
				return nil, nil, err
			}
		}
	}
	for _, id := range d.Campaign.Roster {
		if !seen[id] {
			return bad("roster officer %s missing", id)
		}
	}
	deploy := map[string]bool{}
	// A whole detachment can leave between battles. The next battle fills its required slots.
	if len(s.Deployment) < 1 && (s.Phase != "scenario" || d.Node(s.Node).Kind == "battle") {
		return bad("no one deployed")
	}
	reserve := d.Stages[s.Stage].Reserve // they sortie on top of Max and stand on no cell until a join event calls them in
	excluded := d.Stages[s.Stage].Excluded
	sortie := len(s.Deployment)
	for _, id := range s.Deployment {
		if contains(reserve, id) {
			sortie--
		}
	}
	if sortie > d.Stages[s.Stage].Max && s.Phase != "scenario" && s.Phase != "complete" { // the story may add officers after the last battle
		if err := soft("CorruptSave", "%d deployed, at most %d", len(s.Deployment), d.Stages[s.Stage].Max); err != nil {
			return nil, nil, err
		}
	}
	for _, id := range s.Deployment {
		if !seen[id] || deploy[id] || !d.Characters[id].Playable {
			return bad("deployed %s unknown, repeated or not playable", id)
		}
		if contains(excluded, id) && s.Phase != "scenario" && s.Phase != "complete" {
			return bad("deployed excluded officer %s", id)
		}
		deploy[id] = true
	}
	for id, c := range d.Characters {
		if c.Lord && seen[id] && !deploy[id] && !contains(excluded, id) && s.Phase != "scenario" {
			if err := soft("CorruptSave", "lord %s not deployed in phase %s", id, s.Phase); err != nil {
				return nil, nil, err
			}
		}
	}
	for id, n := range s.Inventory {
		if _, ok := d.Items[id]; !ok || n < 0 {
			return bad("inventory item %q ×%d", id, n)
		}
	}
	for id, n := range s.Warehouse {
		if _, ok := d.Equipment[id]; !ok || n < 0 {
			return bad("warehouse equipment %q ×%d", id, n)
		}
	}
	for _, o := range s.Away {
		def, ok := d.Characters[o.Def]
		if _, cl := d.Classes[o.Class]; !ok || !cl || def.Template || o.ID != o.Def || seen[o.ID] || o.Left < 1 || o.Level < 1 || o.Level > R.MaxLevel || o.Equipment == nil {
			return bad("away officer %s (def %s, class %s, level %d, left %d)", o.ID, o.Def, o.Class, o.Level, o.Left)
		}
		seen[o.ID] = true
	}
	if s.Checkpoint != nil {
		if !checkpoint || s.Checkpoint.Checkpoint != nil || s.Checkpoint.Phase != "scenario" || s.Checkpoint.Stage != s.Stage || d.Node(s.Checkpoint.Node).Kind != "battle" {
			return nil, nil, corrupt("CorruptCheckpoint", "checkpoint at node %q in phase %s, stage %d (state's %d)", s.Checkpoint.Node, s.Checkpoint.Phase, s.Checkpoint.Stage, s.Stage)
		}
		_, w, err := restore(d, *s.Checkpoint, false)
		if err != nil {
			return nil, nil, fmt.Errorf("%w (in the checkpoint)", err)
		}
		for _, x := range w {
			warnings = append(warnings, x+" (in the checkpoint)")
		}
	}
	e := fromState(d, s)
	deputies := map[string]bool{}
	for _, o := range s.Characters {
		if o.Deputy == "" {
			continue
		}
		q := e.char(o.Deputy)
		if q == nil || q.ID == o.ID || deputies[q.ID] {
			return nil, nil, corrupt("CorruptDeputy", "%s cannot have %s as deputy", o.ID, o.Deputy)
		}
		if o.Temp && q.Temp { // an NPC officer's deputy, set by its spawn
			deputies[q.ID] = true
			continue
		}
		if o.Dead || !e.playable(e.char(o.ID)) || e.fxOf(&o, content.FxDeputyAppoint) == 0 || !e.playable(q) || e.def(q).Lord || q.Dead || q.Deputy != "" || deploy[q.ID] || len(q.Equipment) > 0 {
			if err := soft("CorruptDeputy", "%s cannot have %s as deputy", o.ID, o.Deputy); err != nil {
				return nil, nil, err
			}
		}
		deputies[q.ID] = true
	}
	for _, id := range s.Deployment {
		if e.char(id).Dead && s.Phase != "battle" && s.Phase != "result" {
			if err := soft("CorruptDeployment", "%s deployed dead in phase %s", id, s.Phase); err != nil {
				return nil, nil, err
			}
		}
	}
	for _, id := range s.Learning {
		if !seen[id] || !d.Characters[e.char(id).Def].Playable {
			return bad("learning %s", id)
		}
	}
	ids := map[string]bool{}
	positions := map[content.Point]bool{}
	stage := d.Stages[s.Stage]
	fixed := map[string]string{}
	fixedUnits := map[string]Unit{}
	joined := map[string]bool{} // a join skips an officer already on the map or fallen, so its unit may be missing
	if s.Phase == "deployment" || s.Phase == "battle" || s.Phase == "result" {
		if s.Checkpoint == nil {
			return bad("phase %s without a checkpoint", s.Phase)
		}
		expected := fromState(d, copyOf(*s.Checkpoint))
		for _, side := range []struct {
			faction string
			spawns  []content.Spawn
		}{{"ally", stage.Party}, {"enemy", stage.Enemies}} {
			for _, sp := range side.spawns {
				faction := side.faction
				if sp.Side == "third" {
					faction = "third"
				}
				u := expected.spawn(sp.Character, sp.Character, faction, sp.X, sp.Y, sp)
				if deploy[u.ID] {
					return bad("stage unit %s also deployed", u.ID)
				}
				fixed[u.ID] = faction
				fixedUnits[u.ID] = copyOf(*u)
			}
		}
		if s.Phase != "deployment" {
			for _, event := range stage.Events {
				key := "battle-" + stage.ID + "-" + event.ID
				times := len(s.Fired[key]) // an event with Every brings its units each time it ran
				if times == 0 && s.Executed[key] {
					times = 1
				}
				for range times {
					for _, a := range event.Do {
						for _, sp := range a.Spawns {
							side := "ally"
							if sp.Side == "enemy" {
								side = "enemy"
							} else if sp.Side == "third" {
								side = "third"
							}
							u := expected.spawn(sp.Character, sp.Character, side, sp.X, sp.Y, sp)
							fixed[u.ID] = side
							fixedUnits[u.ID] = copyOf(*u)
							joined[u.ID] = joined[u.ID] || a.Kind == "join"
						}
					}
				}
			}
		}
	}

	// first is the first rule mismatch among checks, each a soft call or nil; a lenient restore makes them all nil.
	first := func(errs ...error) error {
		for _, err := range errs {
			if err != nil {
				return err
			}
		}
		return nil
	}
	for _, u := range s.Units {
		if !stage.ValidPolicy(u.Policy, u.Goal, u.GoalArea) {
			return bad("unit %s: policy %q, goal %v, area %d", u.ID, u.Policy, u.Goal, u.GoalArea) // an event may change a unit's policy, so only its shape is checked
		}
		switch {
		case ids[u.ID]:
			return bad("unit %s twice", u.ID)
		case u.ID != u.Character || !seen[u.Character]:
			return bad("unit %s: character %q", u.ID, u.Character)
		case u.Status == nil || u.Items == nil:
			return bad("unit %s: nil status or items", u.ID)
		case !contains([]string{"ally", "enemy", "third"}, u.Faction):
			return bad("unit %s: faction %q", u.ID, u.Faction)
		case u.X < 0 || u.Y < 0 || u.X >= stage.Width || u.Y >= stage.Height:
			return bad("unit %s at (%d,%d) off the %d×%d map", u.ID, u.X, u.Y, stage.Width, stage.Height)
		}
		for id, n := range u.Items {
			if _, ok := d.Items[id]; !ok || n < 0 {
				return bad("unit %s: item %q ×%d", u.ID, id, n)
			}
		}
		ids[u.ID] = true
		p := content.Point{X: u.X, Y: u.Y}
		if u.HP > 0 && positions[p] {
			return bad("unit %s shares (%d,%d)", u.ID, u.X, u.Y)
		}
		if u.HP > 0 {
			positions[p] = true
		}
		var errs []error
		if base, ok := fixedUnits[u.ID]; ok && (u.AI != base.AI || u.DuelFirst != base.DuelFirst) {
			errs = append(errs, soft("CorruptSave", "unit %s: ai %v, duel first %v; the stage gives %v, %v", u.ID, u.AI, u.DuelFirst, base.AI, base.DuelFirst))
		} else if !ok && (u.AI || u.DuelFirst) {
			errs = append(errs, soft("CorruptSave", "unit %s: ai %v, duel first %v off the stage's units", u.ID, u.AI, u.DuelFirst))
		}
		if u.Facing != "" && !contains([]string{"N", "NE", "E", "SE", "S", "SW", "W", "NW"}, u.Facing) {
			errs = append(errs, soft("CorruptSave", "unit %s: facing %q", u.ID, u.Facing))
		}
		if u.Faction == "ally" && !deploy[u.ID] && fixed[u.ID] != "ally" {
			errs = append(errs, soft("CorruptSave", "unit %s: an ally neither deployed nor the stage's", u.ID))
		}
		if !stage.Boats && e.openWater(u.X, u.Y) {
			errs = append(errs, soft("CorruptSave", "unit %s on open water at (%d,%d)", u.ID, u.X, u.Y))
		}
		st := e.stats(&u)
		if e.char(u.Character).Dead && u.HP != 0 {
			errs = append(errs, soft("CorruptSave", "unit %s: dead with %d HP", u.ID, u.HP))
		}
		if u.HP < 0 || u.HP > st.MaxHP {
			errs = append(errs, soft("CorruptSave", "unit %s: HP %d of %d", u.ID, u.HP, st.MaxHP))
		}
		if u.MP < 0 {
			errs = append(errs, soft("CorruptSave", "unit %s: MP %d", u.ID, u.MP))
		}
		if u.Comeback < 0 || u.Comeback > st.MaxHP {
			errs = append(errs, soft("CorruptSave", "unit %s: comeback %d of %d", u.ID, u.Comeback, st.MaxHP))
		}
		if u.Attacked && !u.Acted || u.Done && (!u.Acted || !u.Moved) {
			errs = append(errs, soft("CorruptSave", "unit %s: moved %v, acted %v, attacked %v, done %v", u.ID, u.Moved, u.Acted, u.Attacked, u.Done))
		}
		for id, v := range u.Status {
			if !content.Statuses[id] || v.Turns < 1 || v.Turns > 99 || abs(v.Value) > 100 || (v.Source != "" && !ids[v.Source] && e.unit(v.Source) == nil) {
				errs = append(errs, soft("CorruptSave", "unit %s: status %q %+v", u.ID, id, v))
			}
		}
		if err := first(errs...); err != nil {
			return nil, nil, err
		}
	}
	if s.Phase == "deployment" || s.Phase == "battle" || s.Phase == "result" {
		if s.Round < 1 || !contains([]string{"ally", "support", "enemy", "third"}, s.Turn) {
			return bad("round %d, turn %q", s.Round, s.Turn)
		}
		if s.Phase == "result" && !contains([]string{"victory", "defeat"}, s.Result) {
			return bad("result %q", s.Result)
		}
		for id := range fixed {
			if !ids[id] && !joined[id] {
				return bad("stage unit %s missing", id)
			}
		}
		var errs []error
		startOnField := d.Stages[s.Stage].StartOnField
		for id := range deploy {
			held := contains(reserve, id) || len(startOnField) > 0 && !contains(startOnField, id)
			if !ids[id] && s.Phase != "deployment" && !held {
				errs = append(errs, soft("CorruptSave", "deployed %s has no unit", id))
			}
		}
		for id, faction := range fixed {
			if u := e.unit(id); u != nil && u.Faction != faction && !deploy[id] {
				errs = append(errs, soft("CorruptSave", "stage unit %s on side %s, not %s", id, u.Faction, faction))
			}
		}
		for id := range ids {
			if fixed[id] == "" && !deploy[id] {
				errs = append(errs, soft("CorruptSave", "unit %s comes from neither the stage, its events nor the deployment", id))
			}
		}
		if s.Phase == "deployment" {
			if s.Round != 1 || s.Turn != "ally" || s.Result != "" || len(s.Learning) != 0 {
				errs = append(errs, soft("CorruptSave", "deployment at round %d, turn %q, result %q, %d learning", s.Round, s.Turn, s.Result, len(s.Learning)))
			}
			for _, u := range s.Units {
				if base, ok := fixedUnits[u.ID]; ok && (u.X != base.X || u.Y != base.Y || u.HP != base.HP || u.MP != base.MP) {
					errs = append(errs, soft("CorruptSave", "stage unit %s at (%d,%d) %d HP %d MP before the battle; the stage gives (%d,%d) %d %d", u.ID, u.X, u.Y, u.HP, u.MP, base.X, base.Y, base.HP, base.MP))
				}
				if u.Moved || u.Acted || u.Attacked || u.Done || u.HP <= 0 || !maps.Equal(u.Status, e.startStatus(&u)) {
					errs = append(errs, soft("CorruptSave", "unit %s acted, fell or changed status before the battle", u.ID))
				}
				if deploy[u.ID] { // MP may start above 0 (start_mana) or be full after a promotion on the field
					if st := e.stats(&u); !containsPoint(stage.Allies, content.Point{X: u.X, Y: u.Y}) || e.terrain(&u, u.X, u.Y).Cost <= 0 || u.HP != st.MaxHP || u.MP > st.MaxMP {
						errs = append(errs, soft("CorruptSave", "deployed %s at (%d,%d) with %d HP %d MP", u.ID, u.X, u.Y, u.HP, u.MP))
					}
				}
			}
		}
		if err := first(errs...); err != nil {
			return nil, nil, err
		}
	}
	return e, warnings, nil
}

// CharacterStats is a character's battle stats with their current class, equipment and deputy,
// for screens outside battle.
func (e *Engine) CharacterStats(id string) (Stats, error) {
	if e.char(id) == nil {
		return Stats{}, fail("InvalidCharacter")
	}
	return e.stats(&Unit{ID: id, Character: id, Faction: "ally", Status: map[string]Status{}}), nil
}

// CharacterView describes the officer's equipment, traits and skills outside battle, without temporary statuses.
func (e *Engine) CharacterView(id string) (UnitView, error) {
	c := e.char(id)
	if c == nil {
		return UnitView{}, fail("InvalidCharacter")
	}
	s, err := e.CharacterStats(id)
	if err != nil {
		return UnitView{}, err
	}
	return UnitView{Unit: Unit{ID: id, Character: id, Faction: "ally", HP: s.MaxHP, MP: s.MaxMP}, Name: e.name(c), Class: c.Class, Def: c.Def, Level: c.Level, XP: c.XP, Points: c.Points, Stats: s, Traits: e.traits(c), Skills: e.skills(c)}, nil
}

// CharacterStatsAs is the character's battle stats were it of the given class, for comparing a promotion.
func (e *Engine) CharacterStatsAs(id, class string) (Stats, error) {
	c := e.char(id)
	if c == nil {
		return Stats{}, fail("InvalidCharacter")
	}
	if _, ok := e.data.Classes[class]; !ok {
		return Stats{}, fail("InvalidClass")
	}
	old := c.Class
	c.Class = class
	defer func() { c.Class = old }()
	return e.CharacterStats(id)
}

// CounterDamage is the most damage the target can return to the actor after c lands,
// or 0 when c is not a physical action or the actor is out of the target's reach.
func (e *Engine) CounterDamage(c Command) int {
	u, v := e.counterUnits(c)
	if u == nil {
		return 0
	}
	x := e.counterBlow(u, v)
	x.crit = true
	return floorDown(e.damageAt(v, u, e.basic(), x))
}

// CounterOdds returns the target's chances when it can counter the action. The counter
// still requires the target to survive the attack.
func (e *Engine) CounterOdds(c Command) (hit, crit, double float64, ok bool) {
	u, v := e.counterUnits(c)
	if u == nil {
		return 0, 0, 0, false
	}
	s := e.basic()
	crit = math.Min(100, e.critChance(v, u, s))
	if v.Status[reversal].Turns > 0 {
		crit = 100 // 반전: its next counter opens with a certain critical
	}
	return e.hitChance(v, u, s), crit, math.Min(100, e.doubleChance(v, u, s)), true
}

func (e *Engine) counterUnits(c Command) (*Unit, *Unit) {
	u, v := e.unit(c.Actor), e.unit(c.Target)
	if u == nil || v == nil || v.HP <= 0 || v.Faction == u.Faction || confused(v) {
		return nil, nil
	}
	s, err := e.skillDef(c)
	if err != nil || s.Kind != content.KindPhysical || !e.has(v, content.FxRetaliate) && !e.inRange(v, u, e.basic()) {
		return nil, nil
	}
	return u, v
}

// Strike is the expected damage of a's best blow on b that a can pay for, its basic attack or a
// damaging skill with normal hits weighed by their chance, wherever the two stand. The AI weighs
// threats and the blows a move would open with it.
func (e *Engine) Strike(a, b string) float64 {
	return e.strikeEstimate(a, b, false)
}

// StrikeAfterConfusion estimates the threat restored by curing the attacker.
func (e *Engine) StrikeAfterConfusion(a, b string) float64 {
	return e.strikeEstimate(a, b, true)
}

func (e *Engine) strikeEstimate(a, b string, cureConfusion bool) float64 {
	u, v := e.unit(a), e.unit(b)
	if u == nil || v == nil || u.HP <= 0 || v.HP <= 0 {
		return 0
	}
	if cureConfusion && confused(u) {
		cured := *u
		cured.Status = maps.Clone(u.Status)
		delete(cured.Status, "confusion")
		u = &cured
	}
	best := e.damage(u, v, e.basic()) * e.hitChanceFor(u, v, e.basic(), true) / 100
	for _, name := range e.unitSkills(u) {
		s := e.data.Skills[name]
		if (s.Kind == content.KindPhysical || s.Kind == content.KindMagic) && e.cost(u, s) <= u.MP {
			best = max(best, e.damage(u, v, s)*e.hitChanceFor(u, v, s, true)/100)
		}
	}
	return best
}

// StrikeAtWorst is a's hardest blow on b as the dice can make it: the blow landing, critical when a critical can
// happen, and struck twice when a second strike can. With Strike it tells the AI how far one bad roll reaches.
func (e *Engine) StrikeAtWorst(a, b string) float64 {
	u, v := e.unit(a), e.unit(b)
	if u == nil || v == nil || u.HP <= 0 || v.HP <= 0 {
		return 0
	}
	worst := func(s content.Skill) float64 {
		x := ext{crit: e.critChance(u, v, s) > 0, ordered: true, aim: true}
		d := e.damageAt(u, v, s, x)
		if s.Kind == content.KindPhysical && (s.Strikes > 1 || e.doubleChance(u, v, s) > 0) {
			x.second, x.aim = true, false
			d += e.damageAt(u, v, s, x)
		}
		return d
	}
	best := worst(e.basic())
	for _, name := range e.unitSkills(u) {
		s := e.data.Skills[name]
		if (s.Kind == content.KindPhysical || s.Kind == content.KindMagic) && e.cost(u, s) <= u.MP {
			best = max(best, worst(s))
		}
	}
	return best
}

// MoveCosts gives the movement cost to each reachable cell this turn.
func (e *Engine) MoveCosts(id string) map[content.Point]int {
	u := e.unit(id)
	if u == nil {
		return nil
	}
	costs, _ := e.reach(u)
	return costs
}

// AttackRange is the distance band the unit's basic attack falls in; CanStrikeFrom tells the exact cells.
func (e *Engine) AttackRange(id string) (lo, hi int) {
	u := e.unit(id)
	if u == nil {
		return 0, 0
	}
	return e.rangeFor(u, e.basic())
}

// CanStrikeFrom tells whether the unit standing at from would reach (x, y) with its basic attack.
func (e *Engine) CanStrikeFrom(id string, from content.Point, x, y int) bool {
	u := e.unit(id)
	return u != nil && e.reachesFrom(u, e.basic(), from, x, y)
}

// CanCastFrom tells whether the unit's skill would reach (x, y) from `from`, as it would from where it stands.
func (e *Engine) CanCastFrom(id, skill string, from content.Point, x, y int) bool {
	u := e.unit(id)
	s, ok := e.data.Skills[skill]
	return u != nil && ok && e.reachesFrom(u, s, from, x, y)
}

// ShootsAt tells whether the unit's basic attack from `from` on (x, y) would be a shot rather than a
// melee blow (a rider with 기사 beyond its spear's reach).
func (e *Engine) ShootsAt(id string, from content.Point, x, y int) bool {
	u := e.unit(id)
	if u == nil {
		return false
	}
	_, ranged := e.weaponReach(u, e.basic(), from, x, y)
	return ranged
}

// ActionCells are the cells the action reaches from where its actor stands: its weapon's own pattern for
// an attack, a skill's band, the cells around for an item.
func (e *Engine) ActionCells(c Command) []content.Point {
	u := e.unit(c.Actor)
	if u == nil {
		return nil
	}
	from := content.Point{X: u.X, Y: u.Y}
	if c.Kind == "item" {
		out := []content.Point{from}
		for _, d := range []content.Point{{Y: -1}, {X: -1}, {X: 1}, {Y: 1}} {
			out = append(out, content.Point{X: u.X + d.X, Y: u.Y + d.Y})
		}
		return out
	}
	s, err := e.skillDef(c)
	if err != nil {
		return nil
	}
	set := map[content.Point]bool{}
	e.cellsFrom(e.offsets(u, s), from, set)
	return sortedCells(set)
}

// offsets are the cells, relative to the unit, that it reaches with the skill.
func (e *Engine) offsets(u *Unit, s content.Skill) []content.Point {
	_, hi := e.rangeFor(u, s)
	var out []content.Point
	for y := -hi; y <= hi; y++ {
		for x := -hi; x <= hi; x++ {
			if e.reachesFrom(u, s, content.Point{}, x, y) {
				out = append(out, content.Point{X: x, Y: y})
			}
		}
	}
	return out
}

// cellsFrom adds to set the map cells the offsets reach from a cell.
func (e *Engine) cellsFrom(offsets []content.Point, from content.Point, set map[content.Point]bool) {
	stage := e.data.Stages[e.state.Stage]
	for _, d := range offsets {
		if x, y := from.X+d.X, from.Y+d.Y; x >= 0 && y >= 0 && x < stage.Width && y < stage.Height {
			set[content.Point{X: x, Y: y}] = true
		}
	}
}

func sortedCells(set map[content.Point]bool) []content.Point {
	out := make([]content.Point, 0, len(set))
	for p := range set {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Y == out[j].Y {
			return out[i].X < out[j].X
		}
		return out[i].Y < out[j].Y
	})
	return out
}

// StepCost is what entering (x, y) costs the unit, 0 where it cannot enter.
func (e *Engine) StepCost(id string, x, y int) int {
	u := e.unit(id)
	if u == nil {
		return 0
	}
	return e.moveCost(u, x, y, e.has(u, content.FxIgnoreMoveCost))
}

// Terrain is what the cell at (x, y) is to the unit — its class's cost and factor with the unit's own traits.
func (e *Engine) Terrain(id string, x, y int) (content.Terrain, bool) {
	u := e.unit(id)
	if u == nil {
		return content.Terrain{}, false
	}
	return e.terrain(u, x, y), true
}

// Threat is every cell the unit could attack next time it acts: its movement reach from
// a fresh turn, widened by its basic attack and damaging skills.
func (e *Engine) Threat(id string) []content.Point {
	if e.readCache != nil {
		if cached, ok := e.readCache.threat[id]; ok {
			return cached
		}
	}
	v := e.unit(id)
	if v == nil || v.HP <= 0 || e.state.Phase != "battle" {
		return nil
	}
	u := *v
	u.Moved, u.Done = false, false
	stops, w, h := e.reachStopIndices(&u)
	if len(stops) == 0 {
		if u.X >= 0 && u.Y >= 0 && u.X < w && u.Y < h {
			stops = []int{u.Y*w + u.X}
		} else {
			return nil
		}
	}
	var offBuf [32]content.Point
	offs := offBuf[:0]
	addOff := func(ds []content.Point) {
		for _, d := range ds {
			if !slices.Contains(offs, d) {
				offs = append(offs, d)
			}
		}
	}
	addOff(e.offsets(&u, e.basic()))
	for _, name := range e.unitSkills(&u) {
		s := e.data.Skills[name]
		switch {
		case s.Mode == content.ModeSelf:
		case s.Kind == content.KindPhysical || s.Kind == content.KindMagic || s.Kind == content.KindStatus:
			addOff(e.offsets(&u, s))
		}
	}
	if len(offs) == 0 {
		return nil
	}
	mark := make([]bool, w*h)
	count := 0
	for _, si := range stops {
		px, py := si%w, si/w
		for _, d := range offs {
			x, y := px+d.X, py+d.Y
			if x >= 0 && y >= 0 && x < w && y < h {
				idx := y*w + x
				if !mark[idx] {
					mark[idx] = true
					count++
				}
			}
		}
	}
	out := make([]content.Point, 0, count)
	for y := 0; y < h; y++ {
		row := y * w
		for x := 0; x < w; x++ {
			if mark[row+x] {
				out = append(out, content.Point{X: x, Y: y})
			}
		}
	}
	if e.readCache != nil {
		e.readCache.threat[id] = out
	}
	return out
}

// Ranges are what a unit can do next time it acts, from a fresh turn: the cells it can end its move on, those
// its basic attack and physical skills, or its stratagems, reach from anywhere its move gets to, and those its
// basic attack and physical skills reach from where it stands.
type Ranges struct {
	Move, Attack, Spell, Strike []content.Point
}

func (e *Engine) Ranges(id string) Ranges {
	v := e.unit(id)
	if v == nil || v.HP <= 0 || e.state.Phase != "battle" {
		return Ranges{}
	}
	u := *v
	u.Moved, u.Done = false, false
	stops, w, h := e.reachStopIndices(&u)
	if len(stops) == 0 {
		if u.X >= 0 && u.Y >= 0 && u.X < w && u.Y < h {
			stops = []int{u.Y*w + u.X}
		} else {
			return Ranges{}
		}
	}
	var atkBuf, splBuf [32]content.Point
	atkOff, splOff := atkBuf[:0], splBuf[:0]
	addUnique := func(dst []content.Point, ds []content.Point) []content.Point {
		for _, d := range ds {
			if !slices.Contains(dst, d) {
				dst = append(dst, d)
			}
		}
		return dst
	}
	atkOff = addUnique(atkOff, e.offsets(&u, e.basic()))
	for _, name := range e.unitSkills(&u) {
		s := e.data.Skills[name]
		switch {
		case s.Mode == content.ModeSelf:
		case s.Kind == content.KindPhysical:
			atkOff = addUnique(atkOff, e.offsets(&u, s))
		case s.Kind == content.KindMagic || s.Kind == content.KindStatus:
			splOff = addUnique(splOff, e.offsets(&u, s))
		}
	}
	const (
		bitMove uint8 = 1 << iota
		bitAttack
		bitSpell
		bitStrike
	)
	flags := make([]uint8, w*h)
	nMove, nAttack, nSpell, nStrike := 0, 0, 0, 0
	for _, si := range stops {
		px, py := si%w, si/w
		if o := e.occupied(px, py); o == nil || o.ID == u.ID {
			if flags[si]&bitMove == 0 {
				flags[si] |= bitMove
				nMove++
			}
		}
		for _, d := range atkOff {
			x, y := px+d.X, py+d.Y
			if x >= 0 && y >= 0 && x < w && y < h {
				idx := y*w + x
				if flags[idx]&bitAttack == 0 {
					flags[idx] |= bitAttack
					nAttack++
				}
			}
		}
		for _, d := range splOff {
			x, y := px+d.X, py+d.Y
			if x >= 0 && y >= 0 && x < w && y < h {
				idx := y*w + x
				if flags[idx]&bitSpell == 0 {
					flags[idx] |= bitSpell
					nSpell++
				}
			}
		}
	}
	for _, d := range atkOff {
		x, y := u.X+d.X, u.Y+d.Y
		if x >= 0 && y >= 0 && x < w && y < h {
			idx := y*w + x
			if flags[idx]&bitStrike == 0 {
				flags[idx] |= bitStrike
				nStrike++
			}
		}
	}
	var res Ranges
	if nMove > 0 {
		res.Move = make([]content.Point, 0, nMove)
	}
	if nAttack > 0 {
		res.Attack = make([]content.Point, 0, nAttack)
	}
	if nSpell > 0 {
		res.Spell = make([]content.Point, 0, nSpell)
	}
	if nStrike > 0 {
		res.Strike = make([]content.Point, 0, nStrike)
	}
	for y := 0; y < h; y++ {
		row := y * w
		for x := 0; x < w; x++ {
			f := flags[row+x]
			if f == 0 {
				continue
			}
			p := content.Point{X: x, Y: y}
			if f&bitMove != 0 {
				res.Move = append(res.Move, p)
			}
			if f&bitAttack != 0 {
				res.Attack = append(res.Attack, p)
			}
			if f&bitSpell != 0 {
				res.Spell = append(res.Spell, p)
			}
			if f&bitStrike != 0 {
				res.Strike = append(res.Strike, p)
			}
		}
	}
	return res
}

// FogVisionCells returns every cell that any living ally can reach or affect
// (current position, move, basic attack, and all non-self skills/stratagems) from a fresh turn. A self-cast
// range buff (저격 준비) counts as the basic attack it lengthens that turn.
func (e *Engine) FogVisionCells() []content.Point {
	if e.state.Phase != "battle" && e.state.Phase != "deployment" {
		return nil
	}
	set := map[content.Point]bool{}
	for _, h := range e.unitIDs {
		v := e.units.Get(h)
		if v == nil || v.HP <= 0 || v.Faction != "ally" {
			continue
		}
		u := *v
		u.Moved, u.Done = false, false
		cost, _ := e.reach(&u)
		if len(cost) == 0 {
			cost = map[content.Point]int{{X: u.X, Y: u.Y}: 0}
		}
		set[content.Point{X: u.X, Y: u.Y}] = true
		for p := range cost {
			set[p] = true
		}
		offsets := map[content.Point]bool{}
		for _, d := range e.offsets(&u, e.basic()) {
			offsets[d] = true
		}
		for _, name := range e.unitSkills(&u) {
			s := e.data.Skills[name]
			if s.Mode == content.ModeSelf {
				if n := e.rangeBuff(s); n > u.Status["range"].Value {
					w := u
					w.Status = maps.Clone(u.Status)
					if w.Status == nil {
						w.Status = map[string]Status{}
					}
					w.Status["range"] = Status{Turns: 1, Value: n}
					for _, d := range e.offsets(&w, e.basic()) {
						offsets[d] = true
					}
				}
				continue
			}
			for _, d := range e.offsets(&u, s) {
				offsets[d] = true
			}
		}
		if len(offsets) > 0 {
			ds := sortedCells(offsets)
			for p := range cost {
				e.cellsFrom(ds, p, set)
			}
		}
	}
	// Lit beacons clear fog within 3 Manhattan tiles so the signal fire remains visible.
	if e.state.Stage >= 0 && e.state.Stage < len(e.data.Stages) {
		st := e.data.Stages[e.state.Stage]
		const beaconVision = 3
		for y := 0; y < st.Height; y++ {
			for x := 0; x < st.Width; x++ {
				c := e.Cell(x, y)
				if c.Structure != 'B' || (c.State != 'F' && c.State != 'L') {
					continue
				}
				for dy := -beaconVision; dy <= beaconVision; dy++ {
					for dx := -beaconVision; dx <= beaconVision; dx++ {
						if abs(dx)+abs(dy) > beaconVision {
							continue
						}
						nx, ny := x+dx, y+dy
						if nx >= 0 && ny >= 0 && nx < st.Width && ny < st.Height {
							set[content.Point{X: nx, Y: ny}] = true
						}
					}
				}
			}
		}
	}
	return sortedCells(set)
}
