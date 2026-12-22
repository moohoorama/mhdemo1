package content

import (
	"hash/fnv"
	"maps"
	"math/rand/v2"
	"slices"
	"strings"
)

// RandomOptions configures deterministic trait randomization for a new campaign.
type RandomOptions struct {
	Seed    string `json:",omitempty"` // non-empty enables randomizer mode (equipment + playable officers)
	Enemies bool   `json:",omitempty"` // also randomize non-playable (enemy/NPC) officer traits
}

// Active reports whether trait randomization is enabled.
func (o RandomOptions) Active() bool { return strings.TrimSpace(o.Seed) != "" }

func (o RandomOptions) normalized() RandomOptions {
	return RandomOptions{Seed: strings.TrimSpace(o.Seed), Enemies: o.Enemies}
}

// RandomSeedGroup describes a selectable filter/layer/category tab for random seeds.
type RandomSeedGroup struct {
	ID     string
	Name   string
	Bounds *[4]float64 `json:",omitempty"` // optional [lon0, lon1, lat0, lat1] for region map framing
}

// RandomSeedPlace is one selectable location seed on the China ink-wash map.
type RandomSeedPlace struct {
	Name   string
	Layer  string     // "macro", "province", "city", "landmark"
	Region string     // macro region id matching PlaceRegions
	At     [2]float64 // [lon, lat] on the shared inkmap
}

// RandomSeedAdjective is one selectable adjective phrase seed.
type RandomSeedAdjective struct {
	Name     string
	Category string // category id matching AdjectiveCategories
}

// RandomSeedOfficer is one selectable officer seed.
type RandomSeedOfficer struct {
	Name    string
	Faction string // faction group id matching OfficerFactions
	Role    string // role id matching OfficerRoles ("martial", "civil")
}

// RandomSeedCatalog holds the categorized seed vocabulary loaded from assets/data/.
type RandomSeedCatalog struct {
	ExcludedUniques     []string // trait groups never drawn as an officer's own candidates (연전, rules-systems.md 9.2절)
	PlaceLayers         []RandomSeedGroup
	PlaceRegions        []RandomSeedGroup
	Places              []RandomSeedPlace
	AdjectiveCategories []RandomSeedGroup
	Adjectives          []RandomSeedAdjective
	OfficerFactions     []RandomSeedGroup
	OfficerRoles        []RandomSeedGroup
	Officers            []RandomSeedOfficer
}

// GenerateRandomSeedParts picks random place, adjective, and officer phrases from the loaded catalog.
func (d *Data) GenerateRandomSeedParts(r *rand.Rand) (place, adj, officer string) {
	c := d.RandomSeeds
	if len(c.Places) > 0 {
		place = c.Places[r.IntN(len(c.Places))].Name
	}
	if len(c.Adjectives) > 0 {
		adj = c.Adjectives[r.IntN(len(c.Adjectives))].Name
	}
	if len(c.Officers) > 0 {
		officer = c.Officers[r.IntN(len(c.Officers))].Name
	}
	return place, adj, officer
}

// GenerateRandomSeed builds a 3-word seed phrase ("<place> <adj> <officer>") from the loaded catalog.
func (d *Data) GenerateRandomSeed(r *rand.Rand) string {
	p, a, o := d.GenerateRandomSeedParts(r)
	return strings.TrimSpace(strings.Join([]string{p, a, o}, " "))
}

// HashSeed hashes any seed phrase deterministically into a uint64.
func HashSeed(phrase string) uint64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(strings.TrimSpace(phrase)))
	return h.Sum64()
}

// elementRoots are the spell roots every route of a random campaign must give a way to (rules-systems.md 9.6절).
var elementRoots = []string{"water", "earth"}

// ForRandom returns a shallow copy of d whose equipment traits, officer traits and manuals are deterministically
// redrawn according to opt (rules-systems.md 9절): the equipment, then the officers, then the manuals, each in id
// order, every draw even among candidates sorted by trait id; at last each route is given a way to 수계 and 지계.
// When opt is inactive or already applied to d, d is returned unchanged.
func (d *Data) ForRandom(opt RandomOptions) *Data {
	opt = opt.normalized()
	if !opt.Active() || d.random == opt {
		return d
	}
	h := HashSeed(opt.Seed)
	out := *d
	out.random = opt
	out.Equipment = maps.Clone(d.Equipment)
	out.Characters = maps.Clone(d.Characters)
	out.Items = maps.Clone(d.Items)
	r := randomizer{d: d, out: &out, rng: rand.New(rand.NewPCG(h, h^0x9e3779b97f4a7c15)), roots: map[string]bool{}, opens: map[string][]Skill{}}
	for _, id := range slices.Sorted(maps.Keys(d.Skills)) {
		s := d.Skills[id]
		if len(s.Requires) == 1 {
			r.roots[s.Requires[0]] = true
		}
		for _, q := range s.Requires {
			r.opens[d.TraitGroup(q)] = append(r.opens[d.TraitGroup(q)], s)
		}
	}
	r.equipment()
	r.officers(opt.Enemies)
	r.manuals()
	for _, route := range []string{"연의", "가상"} {
		for _, e := range elementRoots {
			r.ensureElement(route, e)
		}
	}
	return &out
}

// randomizer draws one random campaign: d is the data it starts from, out the copy it changes.
type randomizer struct {
	d, out *Data
	rng    *rand.Rand
	roots  map[string]bool    // the spell roots: traits some skill requires alone (화계, 수계, 구휼, 혼란, 독려 …)
	opens  map[string][]Skill // the skills each trait group helps open
}

// pick is one of the candidates, drawn evenly; "" when there is none.
func (r *randomizer) pick(cands []string) string {
	if len(cands) == 0 {
		return ""
	}
	return cands[r.rng.IntN(len(cands))]
}

// buyable tells whether trait points buy the trait: a learnable stage costs Rules.LearnCost (without one, any
// trait with a cost).
func (d *Data) buyable(tr Trait) bool {
	if d.Rules.LearnCost > 0 {
		return tr.Cost == d.Rules.LearnCost
	}
	return tr.Cost > 0
}

// wields tells whether the trait lets its holder take up another kind of weapon (다재다능): an officer keeps it
// besides his drawn candidates.
func wields(tr Trait) bool {
	for k := range tr.Effects {
		if strings.HasPrefix(k, FxWield) {
			return true
		}
	}
	return false
}

// equipment gives every trait a piece carries another of the same tone that fits the piece (no stage above the
// first, no prerequisite, no extra slot or deputy effect, none another piece took), going down to a near tone and
// then to any that fits; with none left the piece keeps its own.
func (r *randomizer) equipment() {
	d := r.d
	var all []string
	for _, id := range slices.Sorted(maps.Keys(d.Traits)) {
		if tr := d.Traits[id]; !tr.Deprecated && tr.Stage <= 1 && len(tr.Requires) == 0 && tr.Effects[FxExtraSubSlot] == 0 {
			all = append(all, id)
		}
	}
	used := map[string]bool{}
	for _, eid := range slices.Sorted(maps.Keys(r.out.Equipment)) {
		eq := r.out.Equipment[eid]
		if len(eq.Traits) == 0 {
			continue
		}
		traits := make([]string, 0, len(eq.Traits))
		for _, orig := range eq.Traits {
			pick := ""
			for level := 0; level <= 2 && pick == ""; level++ {
				var cands []string
				for _, id := range all {
					if !used[id] && traitFitsEquipment(d, eq, d.Traits[orig], d.Traits[id]) && toneMatches(d.Traits[orig], d.Traits[id], level) {
						cands = append(cands, id)
					}
				}
				pick = r.pick(cands)
			}
			if pick == "" {
				pick = orig
			}
			used[pick] = true
			traits = append(traits, pick)
		}
		eq.Traits = traits
		r.out.Equipment[eid] = eq
	}
}

// officers draws the player officers' own candidates (Learn, and Traits as an NPC) and, with enemies, the other
// named officers' NPC traits (Learn = Traits); TraitAt and PlanSkip stay.
func (r *randomizer) officers(enemies bool) {
	for _, id := range slices.Sorted(maps.Keys(r.out.Characters)) {
		c := r.out.Characters[id]
		switch {
		case c.Template:
			continue
		case c.Playable && len(c.Learn) > 0:
			picked, keep := r.uniques(id, c, c.Learn)
			c.Learn, c.Traits = append(slices.Clone(picked), keep...), picked
		case !c.Playable && enemies && len(c.Traits) > 0:
			picked, keep := r.uniques(id, c, c.Traits)
			c.Traits = append(picked, keep...)
			c.Learn = slices.Clone(c.Traits)
		default:
			continue
		}
		r.out.Characters[id] = c
	}
}

// uniques draws an officer's own candidates anew in place of list (9.2절): as many as list holds besides the
// traits that let him wield a weapon (kept as they are), each of a group no other holds, none of a group his class
// line teaches or the catalog excludes (연전), no deprecated one, and none his class cannot use; the first usable with his line's basics alone
// (standalone), the others each with the prerequisites it needs drawn just before it.
func (r *randomizer) uniques(id string, c Character, list []string) (picked, keep []string) {
	d := r.d
	taken := map[string]bool{}
	for _, t := range list {
		if wields(d.Traits[t]) {
			keep = append(keep, t)
			taken[d.TraitGroup(t)] = true
		}
	}
	caps := computeOfficerCaps(d, id, c)
	cand := map[string]bool{}
	var all, alone []string
	for _, t := range slices.Sorted(maps.Keys(d.Traits)) {
		tr := d.Traits[t]
		g := d.TraitGroup(t)
		if tr.Deprecated || !d.buyable(tr) || tr.Stage > 1 || slices.Contains(d.RandomSeeds.ExcludedUniques, g) || caps.line[g] || taken[g] || !traitFitsOfficer(d, caps, tr) {
			continue
		}
		cand[t] = true
		all = append(all, t)
		if r.standalone(caps, t) {
			alone = append(alone, t)
		}
	}
	for n := len(list) - len(keep); len(picked) < n; {
		var chains [][]string
		if len(picked) == 0 && len(alone) > 0 {
			for _, t := range alone {
				chains = append(chains, []string{t})
			}
		} else {
			for _, t := range all {
				if ch := r.chain(caps, cand, taken, t); ch != nil && len(ch) <= n-len(picked) {
					chains = append(chains, ch)
				}
			}
		}
		if len(chains) == 0 {
			break
		}
		for _, t := range chains[r.rng.IntN(len(chains))] {
			taken[d.TraitGroup(t)] = true
			picked = append(picked, t)
		}
	}
	return picked, keep
}

// chain is t after the prerequisites it needs (9.2절 필수 선행): those of another group that are no spell root
// and no group the line teaches or the officer already drew, each a candidate itself with its own before it; nil
// when t's group is taken or a prerequisite is no candidate.
func (r *randomizer) chain(caps officerCaps, cand, taken map[string]bool, t string) []string {
	d := r.d
	var out []string
	in := func(g string) bool {
		return taken[g] || caps.line[g] || slices.ContainsFunc(out, func(o string) bool { return d.TraitGroup(o) == g })
	}
	var visit func(id string) bool
	visit = func(id string) bool {
		g := d.TraitGroup(id)
		for _, q := range d.Traits[id].Requires {
			if qg := d.TraitGroup(q); qg == g || r.roots[q] || in(qg) {
				continue
			}
			if !cand[q] || !visit(q) {
				return false
			}
		}
		out = append(out, id)
		return true
	}
	if !cand[t] || taken[d.TraitGroup(t)] || !visit(t) {
		return nil
	}
	return out
}

// standalone tells whether trait t works for the officer with what his class line teaches alone (9.2절): its
// prerequisites of other groups are on the line, the spells its Needs ask for are opened by the line, and a skill
// it helps open, if any, needs nothing else off the line.
func (r *randomizer) standalone(caps officerCaps, t string) bool {
	d := r.d
	tr := d.Traits[t]
	g := d.TraitGroup(t)
	for _, q := range tr.Requires {
		if qg := d.TraitGroup(q); qg != g && !caps.line[qg] {
			return false
		}
	}
	for _, need := range tr.Needs {
		alts := strings.Split(need, "|")
		if slices.ContainsFunc(alts, spellToken) && !slices.ContainsFunc(alts, func(a string) bool { return caps.has[a] }) {
			return false
		}
	}
	skills := r.opens[g]
	return len(skills) == 0 || slices.ContainsFunc(skills, func(s Skill) bool { return caps.opened(d, s, g) })
}

// spellToken tells whether a Need token asks for a spell (책략 계열).
func spellToken(n string) bool {
	return n == NeedSpell || n == NeedSingleSpell || n == NeedDebuff || strings.HasPrefix(n, NeedSpellOf)
}

// manuals redraws what each manual teaches (9.4절): one bound to its owner teaches the trait he still draws, else
// his first; the others each a learnable first stage no other manual teaches, prerequisites or not.
func (r *randomizer) manuals() {
	used := map[string]bool{}
	teach := func(id, trait string) {
		it := r.out.Items[id]
		it.Trait = trait
		fillLearnTraitItem(r.out, &it, true)
		r.out.Items[id] = it
		used[trait] = true
	}
	ids := slices.Sorted(maps.Keys(r.out.Items))
	for _, id := range ids {
		it := r.out.Items[id]
		if it.Effect != ItemLearnTrait || it.Owner == "" {
			continue
		}
		if o := r.out.Characters[it.Owner]; !slices.Contains(o.Learn, it.Trait) && len(o.Traits) > 0 {
			teach(id, o.Traits[0])
		} else {
			teach(id, it.Trait)
		}
	}
	var all []string
	for _, t := range slices.Sorted(maps.Keys(r.d.Traits)) {
		if tr := r.d.Traits[t]; !tr.Deprecated && r.d.buyable(tr) && tr.Stage <= 1 {
			all = append(all, t)
		}
	}
	for _, id := range ids {
		if it := r.out.Items[id]; it.Effect != ItemLearnTrait || it.Owner != "" {
			continue
		}
		var cands []string
		for _, t := range all {
			if !used[t] {
				cands = append(cands, t)
			}
		}
		if t := r.pick(cands); t != "" {
			teach(id, t)
		}
	}
}

// ensureElement gives a player of route a way to the element trait e (9.6절). When no officer who joins on the
// route learns it on his own or his line, and no equipment or manual the route gives teaches it, the first walk of
// the route whose shops sell a manual bound to no one has the first of those manuals (by id) that teaches neither
// element teach e.
func (r *randomizer) ensureElement(route, e string) {
	d := r.out
	if d.obtainable(route, e) {
		return
	}
	for _, c := range d.Chapters {
		if t := telling(c.Act); t != "" && t != route {
			continue
		}
		for _, nid := range c.Nodes {
			n := d.Node(nid)
			if n.Kind != "explore" {
				continue
			}
			var manuals []string
			for id := range d.soldIn(n.Explore) {
				if it, ok := d.Items[id]; ok && it.Effect == ItemLearnTrait && it.Owner == "" {
					manuals = append(manuals, id)
				}
			}
			slices.Sort(manuals)
			for _, id := range manuals {
				if it := d.Items[id]; !slices.Contains(elementRoots, it.Trait) {
					it.Trait = e
					fillLearnTraitItem(d, &it, true)
					d.Items[id] = it
					return
				}
			}
		}
	}
}

// obtainable tells whether a player of route can come by trait e (9.6절): an officer who joins on the route has
// its group among his own candidates or on his class line, or equipment or a manual the route's start, grants,
// shops or battle rewards give teaches it.
func (d *Data) obtainable(route, e string) bool {
	joiners := slices.Clone(d.Campaign.Roster)
	items := slices.Collect(maps.Keys(d.Campaign.Inventory))
	items = append(items, slices.Collect(maps.Keys(d.Campaign.Warehouse))...)
	for _, c := range d.Chapters {
		if t := telling(c.Act); t != "" && t != route {
			continue
		}
		for _, id := range append(slices.Clone(c.Nodes), c.Events...) {
			n := d.Node(id)
			switch n.Kind {
			case "join":
				joiners = append(joiners, n.Character)
			case "grant":
				items = append(items, n.Item)
			case "explore":
				items = append(items, slices.Collect(maps.Keys(d.soldIn(n.Explore)))...)
			case "battle":
				i := d.StageIndex(n.Stage)
				if i < 0 {
					continue
				}
				st := d.Stages[i]
				for _, ev := range st.Events {
					for _, a := range ev.Do {
						if a.Kind == "join" {
							for _, sp := range a.Spawns {
								joiners = append(joiners, sp.Character)
							}
						}
					}
				}
				joiners = append(joiners, st.Reserve...)
				items = append(items, slices.Collect(maps.Keys(st.Reward))...)
				for _, sub := range st.Sub {
					items = append(items, slices.Collect(maps.Keys(sub.Reward))...)
				}
			}
		}
	}
	g := d.TraitGroup(e)
	for _, j := range joiners {
		c, ok := d.Characters[j]
		if !ok || !c.Playable {
			continue
		}
		if slices.ContainsFunc(c.Learn, func(t string) bool { return d.TraitGroup(t) == g }) || d.lineGroups(j, c)[g] {
			return true
		}
	}
	for _, id := range items {
		if eq, ok := d.Equipment[id]; ok && slices.Contains(eq.Traits, e) {
			return true
		}
		if it, ok := d.Items[id]; ok && it.Effect == ItemLearnTrait && it.Trait == e {
			return true
		}
	}
	return false
}

// lineGroups are the trait groups an officer meets on his own class line: every class reachable from its first
// class by his promotions, their pools and plans, and the line's free trait.
func (d *Data) lineGroups(id string, c Character) map[string]bool {
	out := map[string]bool{}
	if _, ok := d.Classes[c.Class]; !ok {
		return out
	}
	if f := d.FreeTrait(c.Class); f != "" {
		out[d.TraitGroup(f)] = true
	}
	seen := map[string]bool{}
	var walk func(cid string)
	walk = func(cid string) {
		cl, ok := d.Classes[cid]
		if !ok || seen[cid] {
			return
		}
		seen[cid] = true
		for _, t := range cl.AllPool() {
			out[d.TraitGroup(t)] = true
		}
		for _, p := range cl.Plan {
			out[d.TraitGroup(p.Trait)] = true
		}
		for _, next := range d.Promotes(id, cid) {
			walk(next)
		}
	}
	walk(d.ClassLine(c.Class)[0])
	return out
}

// isTerrainTrait reports whether tr has a terrain-related effect (used as subkind fallback for move).
func isTerrainTrait(tr Trait) bool {
	if tr.Tone == "move" {
		return true
	}
	for k := range tr.Effects {
		switch k {
		case FxTerrainCap, FxTerrainFloor, FxGrassFactor, FxTerrainFactor, FxWetFactor, FxSwimFactor,
			FxCastleFactor, FxAmbushFactor, FxCastleDefenseMind, FxCritAmbush, FxIgnoreMoveCost, FxIgnoreTileState, FxHighlandReach:
			return true
		}
	}
	return false
}

// subTones lists compatible secondary icon tones when the exact primary tone has no candidates left.
var subTones = map[string][]string{
	"attack": {"debuff"},
	"debuff": {"attack", "craft"},
	"guard":  {"heal", "buff"},
	"heal":   {"buff", "guard"},
	"buff":   {"guard", "heal", "craft"},
	"move":   {"guard", "buff"},
	"craft":  {"buff", "heal"},
}

// toneMatches checks whether candidate tr matches origTr at the given strictness level:
// level 0 = exact Kind/Tone match (tactic counts with physical attack),
// level 1 = subkind/subtone fallback (move also accepts terrain traits; strategy accepts craft/related strategy),
// level 2 = any equipment-compatible trait.
func toneMatches(origTr, tr Trait, level int) bool {
	if level >= 2 {
		return true
	}
	if level == 0 {
		if origTr.Kind == "strategy" {
			return tr.Kind == "strategy" && tr.Tone == origTr.Tone
		}
		if origTr.Kind == "tactic" || (origTr.Kind == "talent" && origTr.Tone == "attack") {
			return (tr.Kind == "talent" || tr.Kind == "tactic") && tr.Tone == "attack"
		}
		return tr.Kind == origTr.Kind && tr.Tone == origTr.Tone
	}
	// level 1: subkind / subtone fallback
	if origTr.Kind == "strategy" {
		return tr.Kind == "strategy" || tr.Tone == "craft" || slices.Contains(subTones[origTr.Tone], tr.Tone)
	}
	if origTr.Tone == "move" && isTerrainTrait(tr) {
		return true
	}
	if tr.Tone == origTr.Tone {
		return true
	}
	return slices.Contains(subTones[origTr.Tone], tr.Tone)
}

func isManaOrSpellEffect(tr Trait) bool {
	if tr.Kind == "strategy" {
		return true
	}
	for _, n := range tr.Needs {
		if strings.Contains(n, "spell") {
			return true
		}
	}
	for k := range tr.Effects {
		switch {
		case strings.HasPrefix(k, "spell"), strings.HasPrefix(k, "mana"), strings.HasPrefix(k, "mp_"),
			strings.HasPrefix(k, "crit:"), strings.HasPrefix(k, "sure:"), strings.HasPrefix(k, "power:"),
			k == FxStartMana, k == FxAbsorbMana, k == FxBloodCost, k == FxCostHalf, k == FxStillRecovery,
			k == FxAuraMana, k == FxHealBonus, k == FxDispel, k == FxDispelBuffs, k == FxReflect, k == FxReflectStatus:
			return true
		}
	}
	return false
}

func hasNeedToken(needs []string, token string) bool {
	for _, n := range needs {
		if n == token || strings.Contains(n, token) {
			return true
		}
	}
	return false
}

// traitFitsEquipment checks whether trait tr makes sense on equipment eq given its original trait origTr.
func traitFitsEquipment(d *Data, eq Equipment, origTr, tr Trait) bool {
	// Deputy-only traits never make sense on equipment.
	for k := range tr.Effects {
		if k == FxDeputyAppoint || k == FxDeputyPlus {
			return false
		}
	}
	switch eq.Slot {
	case "weapon":
		switch eq.Type {
		case "sword", "spear", "fist":
			// Melee weapon: no ranged-only, no spell/MP strategy traits.
			if hasNeedToken(tr.Needs, NeedRanged) || hasNeedToken(tr.Needs, NeedNoMelee) {
				return false
			}
			if isManaOrSpellEffect(tr) {
				return false
			}
			return true
		case "bow":
			// Ranged weapon: no melee-only, no spell/MP strategy traits.
			if hasNeedToken(tr.Needs, NeedMelee) || hasNeedToken(tr.Needs, NeedMounted) {
				return false
			}
			if isManaOrSpellEffect(tr) {
				return false
			}
			return true
		case "fan":
			// Strategist weapon: no melee/ranged/mounted/tactic traits.
			if hasNeedToken(tr.Needs, NeedMelee) || hasNeedToken(tr.Needs, NeedRanged) ||
				hasNeedToken(tr.Needs, NeedMounted) || hasNeedToken(tr.Needs, NeedNoMelee) {
				return false
			}
			if tr.Kind == "tactic" {
				return false
			}
			return isManaOrSpellEffect(tr) || tr.Tone == "craft" || tr.Tone == "heal" || tr.Tone == "buff" || tr.Tone == "debuff"
		default:
			return !isManaOrSpellEffect(tr)
		}
	case "armor":
		if hasNeedToken(tr.Needs, NeedMelee) || hasNeedToken(tr.Needs, NeedRanged) || hasNeedToken(tr.Needs, NeedMounted) || hasNeedToken(tr.Needs, NeedNoMelee) {
			return false
		}
		if eq.Type == "robe" {
			return tr.Kind != "tactic" && (tr.Tone == "guard" || tr.Tone == "heal" || tr.Tone == "buff" || tr.Tone == "craft")
		}
		// Heavy/medium armor: defensive/survival/buff/move passive talents.
		return tr.Kind == "talent" && (tr.Tone == "guard" || tr.Tone == "heal" || tr.Tone == "buff" || tr.Tone == "move")
	case "accessory":
		if len(eq.Palette) > 0 {
			// Horses: movement, mounted, or general physical mobility/defense talents.
			if hasNeedToken(tr.Needs, NeedRanged) || hasNeedToken(tr.Needs, NeedNoMelee) || isManaOrSpellEffect(tr) {
				return false
			}
			return tr.Kind == "talent" && (tr.Tone == "move" || tr.Tone == "guard" || tr.Tone == "buff" || hasNeedToken(tr.Needs, NeedMounted))
		}
		// Books, seals, pouches, maps: match the original accessory's thematic category (data-driven via origTr).
		if hasNeedToken(tr.Needs, NeedMelee) || hasNeedToken(tr.Needs, NeedRanged) || hasNeedToken(tr.Needs, NeedMounted) || hasNeedToken(tr.Needs, NeedNoMelee) {
			return false
		}
		switch {
		case isManaOrSpellEffect(origTr):
			return isManaOrSpellEffect(tr) || tr.Tone == "craft" || tr.Tone == "heal" || tr.Tone == "buff"
		case origTr.Tone == "move":
			return tr.Kind == "talent" && (tr.Tone == "move" || tr.Tone == "guard" || tr.Tone == "buff")
		case origTr.Tone == "heal" || origTr.Tone == "guard" || origTr.Tone == "buff":
			return tr.Kind != "tactic" && (tr.Tone == "heal" || tr.Tone == "guard" || tr.Tone == "buff" || tr.Tone == "craft")
		default:
			return true
		}
	}
	return true
}

// officerCaps is what a randomized officer can make use of: the way his data class fights, the trait groups his
// class line teaches and the spell Needs tokens the skills those groups open meet.
type officerCaps struct {
	melee, ranged, mounted, caster bool
	line                           map[string]bool
	has                            map[string]bool
}

func computeOfficerCaps(d *Data, chid string, ch Character) officerCaps {
	caps := officerCaps{line: d.lineGroups(chid, ch), has: map[string]bool{}}
	if cl, ok := d.Classes[ch.Class]; ok {
		caps.melee = cl.Attack == AttackMelee
		caps.ranged = cl.Attack == AttackRanged
		caps.mounted = slices.Contains(cl.Tags, TagMounted)
		caps.caster = cl.Weapon == "fan" || cl.Prefer == "magic" || cl.Prefer == "heal" || cl.Prefer == "status"
	}
	for _, id := range slices.Sorted(maps.Keys(d.Skills)) {
		s := d.Skills[id]
		if !caps.opened(d, s, "") {
			continue
		}
		for _, k := range s.Categories() {
			caps.has[NeedSpellOf+k] = true
		}
		if s.Support {
			caps.has[NeedSpellOf+SpellSupport] = true
		}
		if s.Kind != KindPhysical && s.Mode != ModeSelf {
			caps.has[NeedSpell] = true
			caps.has[NeedSingleSpell] = caps.has[NeedSingleSpell] || s.Shape == ShapeSingle
		}
	}
	caps.has[NeedDebuff] = caps.has[NeedSpellOf+SpellScheme]
	for _, id := range slices.Sorted(maps.Keys(d.Traits)) {
		if !caps.line[d.TraitGroup(id)] {
			continue
		}
		for k := range d.Traits[id].Effects {
			if strings.HasPrefix(k, FxHitDebuff) || strings.HasPrefix(k, FxRout) || k == FxChargeShock {
				caps.has[NeedDebuff] = true
			}
		}
	}
	return caps
}

// opened tells whether the officer's class line, with group also, opens skill s: it needs traits and every one is
// of a group the line teaches or of group.
func (c officerCaps) opened(d *Data, s Skill, group string) bool {
	if len(s.Requires) == 0 {
		return false
	}
	for _, q := range s.Requires {
		if g := d.TraitGroup(q); g != group && !c.line[g] {
			return false
		}
	}
	return true
}

func traitFitsOfficer(d *Data, caps officerCaps, tr Trait) bool {
	if hasNeedToken(tr.Needs, NeedMounted) && !caps.mounted {
		return false
	}
	if hasNeedToken(tr.Needs, NeedRanged) && !caps.ranged {
		return false
	}
	if hasNeedToken(tr.Needs, NeedNoMelee) && caps.melee && !caps.ranged {
		return false
	}
	if hasNeedToken(tr.Needs, NeedMelee) && !caps.melee {
		return false
	}
	if isManaOrSpellEffect(tr) && !caps.caster {
		return false
	}
	// Pure physical attack tactics/talents on non-melee/non-ranged pure casters are awkward,
	// though casters can still take defensive/support/buff/craft talents.
	if caps.caster && !caps.ranged && (tr.Kind == "tactic" || (tr.Tone == "attack" && !isManaOrSpellEffect(tr))) {
		return false
	}
	return true
}
