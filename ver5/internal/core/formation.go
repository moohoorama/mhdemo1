package core

import (
	"slices"

	"srpg/internal/content"
)

func (e *Engine) playable(c *Character) bool { return c != nil && e.def(c).Playable }
func (e *Engine) isDeputy(id string) bool    { return e.deputyLeader(id) != nil }

func (e *Engine) deputyLeader(id string) *Character {
	if id == "" {
		return nil
	}
	for _, key := range keys(e.charIDs) {
		if officer := e.char(key); officer.Deputy == id {
			return officer
		}
	}
	return nil
}

// CanDeputize reports whether the character may name a deputy.
func (e *Engine) CanDeputize(id string) bool {
	o := e.char(id)
	return o != nil && e.fxOf(o, content.FxDeputyAppoint) != 0
}
func (e *Engine) assignDeputy(c Command) error {
	o := e.char(c.Actor)
	if !e.playable(o) || o.Dead || e.isDeputy(o.ID) {
		return fail("InvalidActor")
	}
	if c.Kind == "undeputy" {
		o.Deputy = ""
		return nil
	}
	if err := e.DeputyCheck(o.ID, c.Target); err != nil {
		return err
	}
	d := e.char(c.Target)
	if other := e.deputyLeader(d.ID); other != nil {
		other.Deputy, o.Deputy = o.Deputy, d.ID
		if other.Deputy != "" {
			e.emit("deputy", other.ID, other.Deputy, 0)
		}
		e.emit("deputy", o.ID, d.ID, 0)
		return nil
	}
	// Assignment retires the independent deployment and warehouses equipment.
	for _, item := range d.Equipment {
		e.state.Warehouse[item]++
	}
	d.Equipment = map[string]string{}
	o.Deputy = d.ID
	deploy := []string{}
	for _, id := range e.state.Deployment {
		if id != d.ID {
			deploy = append(deploy, id)
		}
	}
	e.state.Deployment = deploy
	e.emit("deputy", o.ID, d.ID, 0)
	return nil
}

// releaseRequired frees the officers a stage requires from serving as deputies, so they go into the battle.
func (e *Engine) releaseRequired(s content.Stage) {
	for _, id := range keys(e.charIDs) {
		if o := e.char(id); o.Deputy != "" && (contains(s.Required, o.Deputy) || contains(s.Reserve, o.Deputy) || contains(s.Excluded, o.Deputy)) {
			e.emit("undeputy", o.ID, o.Deputy, 0)
			o.Deputy = ""
		}
	}
}

// DeputyCheck reports whether target can become actor's deputy, including by exchange.
func (e *Engine) DeputyCheck(actor, target string) error {
	o, d := e.char(actor), e.char(target)
	if !e.playable(o) || o.Dead || e.isDeputy(actor) {
		return fail("InvalidActor")
	}
	if !e.CanDeputize(actor) {
		return fail("DeputyUnavailable")
	}
	if err := e.deputyCandidate(actor, d); err != nil {
		return err
	}
	if other := e.deputyLeader(target); other != nil {
		if other == o || !e.playable(other) || other.Dead {
			return fail("InvalidDeputy")
		}
		if o.Deputy != "" {
			if !e.CanDeputize(other.ID) {
				return fail("DeputyUnavailable")
			}
			return e.deputyCandidate(other.ID, e.char(o.Deputy))
		}
	}
	return nil
}

func (e *Engine) deputyCandidate(actor string, d *Character) error {
	if !e.playable(d) || d.ID == actor || d.Dead || d.Deputy != "" {
		return fail("InvalidDeputy")
	}
	if e.def(d).Lord {
		return fail("LordDeputy")
	}
	if e.state.Stage >= 0 && e.state.Stage < len(e.data.Stages) && (e.Deploying() || e.state.Phase == "scenario" && e.data.Node(e.state.Node).Kind == "battle") &&
		(e.Required(d.ID) || contains(e.data.Stages[e.state.Stage].Reserve, d.ID) || contains(e.data.Stages[e.state.Stage].Excluded, d.ID)) {
		return fail("RequiredDeputy")
	}
	return nil
}

// DeputyStats are the officer's stats and six attributes were the target its deputy ("" for none),
// leaving the state as it is.
func (e *Engine) DeputyStats(actor, target string) (Stats, [6]int, error) {
	o := e.char(actor)
	if o == nil || target != "" && e.char(target) == nil {
		return Stats{}, [6]int{}, fail("InvalidCharacter")
	}
	old := o.Deputy
	o.Deputy = target
	defer func() { o.Deputy = old }()
	return e.stats(&Unit{ID: actor, Character: actor, Faction: "ally", Status: map[string]Status{}}), attributes(e.attributes(o)), nil
}

// DeputyTraits are the traits an officer brings to the one it serves as deputy: its innate, learned and free
// ones, not its equipment's.
func (e *Engine) DeputyTraits(id string) []string {
	d := e.char(id)
	if d == nil {
		return nil
	}
	out := append(slices.Clone(innate(d)), d.Learned...)
	if f := e.freeTrait(d.Class); f != "" {
		out = append(out, f)
	}
	return out
}

// DeputyBlend is how much of deputy's attributes actor takes in where deputy's are higher, the charm of actor
// and the deputy's charm it counts (용인술 included); zero when either is missing.
func (e *Engine) DeputyBlend(actor, deputy string) (r, charm, depCharm float64) {
	o, d := e.char(actor), e.char(deputy)
	if o == nil || d == nil {
		return 0, 0, 0
	}
	R := e.data.Rules
	charm = float64(e.def(o).Stats[5]) + e.fxOf(o, content.FxCharm)
	depCharm = float64(e.def(d).Stats[5]) + e.ownFx(o, content.FxDeputyPlus)
	return (charm*float64(R.DeputyWeight) + depCharm) / float64(R.DeputyDivisor), charm, depCharm
}

// attributes are the character's six attributes, 매력 raised by its charm traits, with the deputy's blended in where the deputy's are higher; 용인술
// counts every attribute of the deputy higher (deputy_plus), which can carry the blend past the deputy's own.
func (e *Engine) attributes(o *Character) [6]float64 {
	R := e.data.Rules
	a := e.def(o).Stats
	a[5] += int(e.fxOf(o, content.FxCharm))
	var out [6]float64
	for i, n := range a {
		out[i] = float64(n)
	}
	if d := e.char(o.Deputy); d != nil && !d.Dead {
		plus := e.ownFx(o, content.FxDeputyPlus)
		var b [6]float64
		for i, n := range e.def(d).Stats {
			b[i] = float64(n) + plus
		}
		r := (float64(a[5])*float64(R.DeputyWeight) + b[5]) / float64(R.DeputyDivisor)
		for i := range a {
			if b[i] > float64(a[i]) {
				out[i] = float64(a[i])*(1-r) + b[i]*r
			}
		}
	}
	return out
}

// promotion is the class an 인수 makes officer o by command c (its Option, or the only class there is), or why it
// cannot: the seal must be of the tier after o's class, o's level must reach that promotion and the party must
// carry one. It gives the level the promotion asks for too.
func (e *Engine) promotion(o *Character, c Command, it content.Item) (string, int, error) {
	cl := e.class(o)
	next := e.data.Promotes(o.Def, o.Class)
	class := c.Option
	if class == "" && len(next) == 1 {
		class = next[0]
	}
	if it.Effect != content.ItemPromote || it.Tier != cl.Tier+1 || !contains(next, class) {
		return "", 0, fail("InvalidPromotion")
	}
	required := e.data.Rules.PromoteLevels[cl.Tier]
	if o.Level < required {
		return "", 0, fail("InsufficientLevel")
	}
	if e.state.Inventory[c.Item] < 1 {
		return "", 0, fail("MissingItem")
	}
	return class, required, nil
}

// promoteAway spends an 인수 outside a battle, where officers may change their gear (the walk and a battle's
// preparation, CanLearn's places): Target is the officer promoted, Option the class picked. An officer already
// on the deployment's field gets the new class's full HP and MP. A piece the new class cannot carry (a sword on a
// 장창병, a spear on a 궁기병) goes back to the warehouse with an unequip event. The promotion event names the
// officer as Actor and Text and the new class as Target.
func (e *Engine) promoteAway(c Command) error {
	if it, ok := e.data.Items[c.Item]; ok && it.Effect == content.ItemLearnTrait {
		return e.learnTraitAway(c, it)
	}
	o, class, required, err := e.awayPromotion(c)
	if err != nil {
		return err
	}
	e.state.Inventory[c.Item]--
	o.Class = class
	if u := e.unit(o.ID); u != nil {
		st := e.stats(u)
		u.HP, u.MP = st.MaxHP, st.MaxMP
	}
	e.events = append(e.events, Event{Kind: "promotion", Actor: o.ID, Target: class, Text: o.ID, Amount: required})
	for _, slot := range keys(o.Equipment) {
		if id := o.Equipment[slot]; !e.keeps(o, id) {
			delete(o.Equipment, slot)
			e.state.Warehouse[id]++
			e.events = append(e.events, Event{Kind: "unequip", Actor: o.ID, Target: id})
		}
	}
	return nil
}

// learnTraitAway spends a learn_trait consumable (such as 병법서·연환) outside a battle to permanently teach its trait.
func (e *Engine) learnTraitAway(c Command, it content.Item) error {
	if !e.preparing() {
		return fail("WrongPhase")
	}
	o := e.char(c.Target)
	if !e.playable(o) || o.Dead || o.Temp {
		return fail("InvalidTarget")
	}
	if e.state.Inventory[c.Item] < 1 {
		return fail("MissingItem")
	}
	if !e.CanLearnTraitAway(c.Item, o.ID) {
		return fail("AlreadyLearned")
	}
	e.state.Inventory[c.Item]--
	o.Learned = append(o.Learned, it.Trait)
	if !slices.Contains(o.ManualLearned, it.Trait) {
		o.ManualLearned = append(o.ManualLearned, it.Trait)
	}
	e.events = append(e.events, Event{Kind: "learn", Actor: o.ID, Target: it.Trait, Text: c.Item})
	return nil
}

// CanLearnTraitOfficer reports whether officer id is eligible to learn item's trait (ignoring
// preparation phase and inventory count, so shops can also show who can use a manual). Anyone may learn any
// manual, its trait idle or not, unless the officer already holds that stage of its group or a higher one
// itself — learned, free or innate; what equipment or a deputy gives does not count.
func (e *Engine) CanLearnTraitOfficer(item, id string) bool {
	it, ok := e.data.Items[item]
	if !ok || it.Effect != content.ItemLearnTrait {
		return false
	}
	o := e.char(id)
	if !e.playable(o) || o.Dead || o.Temp {
		return false
	}
	own := append(slices.Clone(innate(o)), o.Learned...)
	if f := e.freeTrait(o.Class); f != "" {
		own = append(own, f)
	}
	return !e.data.HasTraitOrHigher(own, it.Trait)
}

// CanLearnTraitAway reports whether the officer can consume a learn_trait item outside a battle.
func (e *Engine) CanLearnTraitAway(item, id string) bool {
	if !e.preparing() || e.state.Inventory[item] < 1 {
		return false
	}
	return e.CanLearnTraitOfficer(item, id)
}

// awayPromotion is the officer promoteAway would promote, into which class at which level, or why it cannot.
func (e *Engine) awayPromotion(c Command) (*Character, string, int, error) {
	it, ok := e.data.Items[c.Item]
	if !ok || it.Effect != content.ItemPromote || !e.preparing() {
		return nil, "", 0, fail("WrongPhase") // off the field only a seal is used
	}
	o := e.char(c.Target)
	if !e.playable(o) || o.Dead || o.Temp {
		return nil, "", 0, fail("InvalidTarget")
	}
	class, required, err := e.promotion(o, c, it)
	return o, class, required, err
}

// PromotionsAway are the classes the 인수 would make the officer now outside a battle (promoteAway), or why it
// cannot be used on them.
func (e *Engine) PromotionsAway(item, id string) ([]string, error) {
	o := e.char(id)
	if o == nil {
		return nil, fail("InvalidTarget")
	}
	var out []string
	var last error = fail("InvalidPromotion")
	for _, class := range e.data.Promotes(o.Def, o.Class) {
		if _, _, _, err := e.awayPromotion(Command{Kind: "item", Target: id, Item: item, Option: class}); err != nil {
			last = err
			continue
		}
		out = append(out, class)
	}
	if len(out) == 0 {
		return nil, last
	}
	return out, nil
}

// pendingDuel is the stage duel still waiting between two living units of opposite sides, wherever they stand.
func (e *Engine) pendingDuel(u, v *Unit) (content.Duel, bool) {
	if u == nil || v == nil || u.HP <= 0 || v.HP <= 0 || u.Faction == v.Faction {
		return content.Duel{}, false
	}
	for _, d := range e.data.Stages[e.state.Stage].Duels {
		pair := e.duelistOn(d, u) != "" && d.Enemy == v.Character || d.Enemy == u.Character && e.duelistOn(d, v) != ""
		if a := e.duelAlly(d); pair && e.duelOpen(d) && a != nil {
			return d, true
		}
	}
	return content.Duel{}, false
}

// DuelPending reports whether a stage duel is still waiting between the two units, wherever they stand.
func (e *Engine) DuelPending(a, b string) bool {
	_, ok := e.pendingDuel(e.unit(a), e.unit(b))
	return ok
}

// DuelAt is the stage duel the unit would set off by standing at (x, y): a pending duel whose
// other officer is alive, on the other side and next to that cell. Empty when there is none.
func (e *Engine) DuelAt(id string, x, y int) string {
	u := e.unit(id)
	if u == nil || u.HP <= 0 || e.state.Phase != "battle" {
		return ""
	}
	for _, d := range e.data.Stages[e.state.Stage].Duels {
		others := []string{d.Enemy}
		if d.Enemy == u.Character {
			others = append([]string{d.Ally}, d.Supports...)
		} else if e.duelistOn(d, u) == "" {
			continue
		}
		for _, other := range others {
			if v := e.fieldUnit(other); v != nil && v.Faction != u.Faction && dist(x, y, v.X, v.Y) <= 1 && e.duelOpen(d) {
				if a := e.duelAlly(d); a != nil {
					return d.ID
				}
			}
		}
	}
	return ""
}

// duelOpen reports whether the stage duel is still to be fought and its conditions hold.
func (e *Engine) duelOpen(d content.Duel) bool {
	return !e.state.Executed["duel-"+d.ID] && e.holdsIn(d.If, true)
}

// duelist reports whether the character starts the duel on the ally side by meeting its enemy:
// the duel's ally or one of the supports who join it.
func duelist(d content.Duel, character string) bool {
	return d.Ally == character || slices.Contains(d.Supports, character)
}

// duelistOn is the character of unit u who starts the duel on the ally side by meeting its enemy (the duel's
// ally or one of its supports): the unit's own officer, or the deputy riding with it. Empty when neither is.
func (e *Engine) duelistOn(d content.Duel, u *Unit) string {
	if duelist(d, u.Character) {
		return u.Character
	}
	if c := e.char(u.Character); c != nil {
		if q := e.char(c.Deputy); q != nil && !q.Dead && duelist(d, q.ID) {
			return q.ID
		}
	}
	return ""
}

// fieldUnit is the living unit that carries the character onto the field: its own, or, for a deputy, the
// unit of the officer it rides with.
func (e *Engine) fieldUnit(char string) *Unit {
	if u := e.unit(char); u != nil && u.HP > 0 {
		return u
	}
	for _, id := range keys(e.unitIDs) {
		if u := e.unit(id); u.HP > 0 && !u.AI {
			if c := e.char(u.Character); c != nil && c.Deputy == char && !e.char(char).Dead {
				return u
			}
		}
	}
	return nil
}

// duelAlly returns the unit receiving the scripted ally result.
// A support takes the designated ally's place if the ally has left the field.
func (e *Engine) duelAlly(d content.Duel) *Unit {
	for _, id := range append([]string{d.Ally}, d.Supports...) {
		if a := e.fieldUnit(id); a != nil {
			return a
		}
	}
	return nil
}

// autoDuels holds every pending stage duel whose enemy stands next to its ally or one of its
// supports. It runs at each settle() but waits while the unit that took the command is still in
// the middle of its turn: a move is not a meeting until the action that follows it (wait, attack,
// skill, item) has been carried out. Spawns and the start of the battle set duels off at once.
// One duel can change who stands where, so the stage's duels are looked at again after each.
func (e *Engine) autoDuels() {
	if e.midAction() {
		return
	}
	duels := e.data.Stages[e.state.Stage].Duels
	for again := true; again; {
		again = false
		for _, d := range duels {
			a := e.duelAlly(d)
			b := e.unit(d.Enemy)
			if a == nil || b == nil || b.HP <= 0 || a.Faction == b.Faction || !e.duelOpen(d) {
				continue
			}
			fighter := ""
			for _, id := range append([]string{d.Ally}, d.Supports...) {
				m := e.fieldUnit(id)
				if m == nil || m.Faction != a.Faction || dist(m.X, m.Y, b.X, b.Y) > 1 {
					continue
				}
				if fighter == "" {
					fighter = id
				}
				if m.ID == e.lastActor {
					fighter = e.duelistOn(d, m)
					break
				}
			}
			if fighter != "" {
				e.duel(a, fighter, b, d)
				again = true
				break
			}
		}
	}
}

// duel applies the scripted results to the given units. Fighter identifies the allied opener
// when it differs from the event's Actor, and First is the unit whose command brought them together.
func (e *Engine) duel(ally *Unit, fighter string, enemy *Unit, d content.Duel) {
	carrier := e.fieldUnit(fighter)
	first := ""
	if m := e.unit(e.lastActor); m != nil && (m == carrier || m == enemy) {
		first = m.ID
	}
	e.state.Executed["duel-"+d.ID] = true
	shownFighter := fighter
	if fighter == ally.Character {
		shownFighter = ""
	}
	e.events = append(e.events, Event{Kind: "duel", DuelID: d.ID, Outcome: d.Outcome, Actor: ally.ID, Target: enemy.ID, First: first, Fighter: shownFighter, Text: d.Text + " [" + d.Outcome + "]"})
	outcome := func(q *Unit, result string) {
		if result == "retreat" || result == "death" {
			q.HP = 0
			e.emit(result, q.ID, "", 0)
			if result == "death" {
				o := e.char(q.Character)
				o.Dead = true
				q.MP = 0
				// The surviving deputy returns to the roster.
				o.Deputy = ""
				if e.playable(o) {
					for _, item := range o.Equipment {
						e.state.Warehouse[item]++
					}
				}
				o.Equipment = map[string]string{}
			}
		}
	}
	outcome(ally, d.AllyResult)
	outcome(enemy, d.EnemyResult)
	if ally.HP == 0 && enemy.HP > 0 {
		e.afterFall(enemy, ally)
	}
	if enemy.HP == 0 && ally.HP > 0 {
		e.afterFall(ally, enemy)
	}
	if carrier != nil && carrier.HP > 0 && !carrier.AI {
		e.gainXP(fighter, XPPerLevel*e.data.Rules.DuelXPPct/100)
	}
}

func classReachable(d *content.Data, base, target string) bool {
	seen := map[string]bool{}
	var visit func(string) bool
	visit = func(c string) bool {
		if c == target {
			return true
		}
		if seen[c] {
			return false
		}
		seen[c] = true
		for _, next := range d.Classes[c].Promotes {
			if visit(next) {
				return true
			}
		}
		return false
	}
	return visit(base)
}
