package content

import (
	"fmt"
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

// costBand returns the allowed cost range (±1 tier) for a trait of cost c.
// High-cost traits (1500, 2000, 3000) share the top tier band so they can randomize together.
func costBand(c int) (lo, hi int) {
	switch {
	case c <= 600:
		return 500, 700
	case c <= 700:
		return 500, 1000
	case c <= 1000:
		return 700, 1200
	case c <= 1200:
		return 1000, 3000
	default:
		return 1200, 3000
	}
}

// ForRandom returns a shallow copy of d whose equipment and officer traits are deterministically
// randomized according to opt. When opt is inactive or already applied to d, d is returned unchanged.
func (d *Data) ForRandom(opt RandomOptions) *Data {
	opt = opt.normalized()
	if !opt.Active() || d.random == opt {
		return d
	}
	h := HashSeed(opt.Seed)
	rng := rand.New(rand.NewPCG(h, h^0x9e3779b97f4a7c15))

	out := *d
	out.random = opt
	out.Equipment = maps.Clone(d.Equipment)
	out.Characters = maps.Clone(d.Characters)
	out.Items = maps.Clone(d.Items)

	allTraitIDs := make([]string, 0, len(d.Traits))
	for _, id := range slices.Sorted(maps.Keys(d.Traits)) {
		tr := d.Traits[id]
		if tr.Stage >= 2 || tr.Effects[FxExtraSubSlot] > 0 {
			continue
		}
		allTraitIDs = append(allTraitIDs, id)
	}

	// 1. Equipment randomization: no prerequisites allowed, no duplicates across items, tag + cost-band matched.
	usedEquip := map[string]bool{}
	for _, eid := range slices.Sorted(maps.Keys(out.Equipment)) {
		eq := out.Equipment[eid]
		if len(eq.Traits) == 0 {
			continue
		}
		newTraits := make([]string, 0, len(eq.Traits))
		for _, orig := range eq.Traits {
			origCost := d.Traits[orig].Cost
			lo, hi := costBand(origCost)
			// Priority 1: exact icon (Kind/Tone) + strict cost band
			pick := pickEquipTrait(d, rng, allTraitIDs, eq, orig, lo, hi, usedEquip, 0)
			// Priority 2: subkind/subtone fallback (e.g. move -> terrain/guard) + strict cost band
			if pick == "" {
				pick = pickEquipTrait(d, rng, allTraitIDs, eq, orig, lo, hi, usedEquip, 1)
			}
			// Priority 3: subkind/subtone fallback + widened cost band
			if pick == "" {
				pick = pickEquipTrait(d, rng, allTraitIDs, eq, orig, 1, 9999, usedEquip, 1)
			}
			// Priority 4: any tag-compatible trait + widened cost band
			if pick == "" {
				pick = pickEquipTrait(d, rng, allTraitIDs, eq, orig, 1, 9999, usedEquip, 2)
			}
			if pick == "" {
				pick = orig
			}
			usedEquip[pick] = true
			newTraits = append(newTraits, pick)
		}
		eq.Traits = newTraits
		out.Equipment[eid] = eq
	}

	// 2. Officer randomization: class-tag matched, no class-pool overlap, prerequisites bundled if slots remain.
	for _, chid := range slices.Sorted(maps.Keys(out.Characters)) {
		ch := out.Characters[chid]
		if ch.Template {
			continue
		}
		if ch.Playable {
			if len(ch.Learn) > 0 {
				ch.Learn = randomizeOfficerList(d, rng, allTraitIDs, chid, ch, ch.Learn)
				ch.Traits = slices.Clone(ch.Learn)
				out.Characters[chid] = ch
			}
		} else if opt.Enemies && len(ch.Traits) > 0 {
			ch.Traits = randomizeOfficerList(d, rng, allTraitIDs, chid, ch, ch.Traits)
			ch.Learn = slices.Clone(ch.Traits)
			out.Characters[chid] = ch
		}
	}

	// 3. Learn-trait consumable randomization (no Requires allowed, no duplicates across manuals).
	usedManual := map[string]bool{}
	ownerBound := map[string]bool{}
	// First bind owner-specific manuals to their owner's highest-cost non-Requires randomized trait.
	for _, iid := range slices.Sorted(maps.Keys(out.Items)) {
		pm := out.Items[iid]
		if pm.Effect != ItemLearnTrait || pm.Owner == "" {
			continue
		}
		pick := ""
		if pt, ok := out.Characters[pm.Owner]; ok {
			bestCost := -1
			for _, tid := range pt.Learn {
				tr := d.Traits[tid]
				if len(tr.Requires) > 0 {
					continue
				}
				if tr.Cost > bestCost {
					bestCost = tr.Cost
					pick = tid
				}
			}
		}
		if pick == "" {
			lo, hi := costBand(d.Traits[pm.Trait].Cost)
			pick = pickManualTrait(d, rng, allTraitIDs, lo, hi, usedManual)
		}
		if pick != "" {
			pm.Trait = pick
			tr := d.Traits[pick]
			ownerName := d.Characters[pm.Owner].Name
			if tr.Desc != "" {
				pm.Desc = fmt.Sprintf("%s이 남긴 병법서. 소모하면 장수 1명이 %s 특성을 영구 습득한다. %s", ownerName, tr.Name, tr.Desc)
			} else {
				pm.Desc = fmt.Sprintf("%s이 남긴 병법서. 소모하면 장수 1명이 %s 특성을 영구 습득한다.", ownerName, tr.Name)
			}
			usedManual[pick] = true
			ownerBound[iid] = true
			out.Items[iid] = pm
		}
	}
	for _, iid := range slices.Sorted(maps.Keys(out.Items)) {
		if ownerBound[iid] {
			continue
		}
		it := out.Items[iid]
		if it.Effect != ItemLearnTrait {
			continue
		}
		origCost := d.Traits[it.Trait].Cost
		lo, hi := costBand(origCost)
		pick := pickManualTrait(d, rng, allTraitIDs, lo, hi, usedManual)
		if pick == "" {
			pick = pickManualTrait(d, rng, allTraitIDs, 1, 9999, usedManual)
		}
		if pick != "" {
			it.Trait = pick
			usedManual[pick] = true
			fillLearnTraitItem(&out, &it, true)
			out.Items[iid] = it
		}
	}

	return &out
}

func pickManualTrait(d *Data, rng *rand.Rand, all []string, lo, hi int, used map[string]bool) string {
	var cands []string
	for _, tid := range all {
		if used[tid] {
			continue
		}
		tr := d.Traits[tid]
		if len(tr.Requires) > 0 || tr.Cost < lo || tr.Cost > hi {
			continue
		}
		cands = append(cands, tid)
	}
	if len(cands) == 0 {
		return ""
	}
	return cands[rng.IntN(len(cands))]
}

// isTerrainTrait reports whether tr has a terrain-related effect (used as subkind fallback for move).
func isTerrainTrait(tr Trait) bool {
	if tr.Tone == "move" {
		return true
	}
	for k := range tr.Effects {
		switch k {
		case FxTerrainCap, FxTerrainFloor, FxGrassFactor, FxTerrainFactor, FxWetFactor, FxSwimFactor,
			FxCastleFactor, FxAmbushFactor, FxCastleDefenseMind, FxCritAmbush, FxIgnoreMoveCost, FxHighlandReach:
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

func pickEquipTrait(d *Data, rng *rand.Rand, all []string, eq Equipment, orig string, lo, hi int, used map[string]bool, level int) string {
	origTr := d.Traits[orig]
	var cands []string
	for _, tid := range all {
		if used[tid] {
			continue
		}
		tr := d.Traits[tid]
		if len(tr.Requires) > 0 || tr.Cost < lo || tr.Cost > hi {
			continue
		}
		if !traitFitsEquipment(d, eq, origTr, tr) {
			continue
		}
		if !toneMatches(origTr, tr, level) {
			continue
		}
		cands = append(cands, tid)
	}
	if len(cands) == 0 {
		return ""
	}
	return cands[rng.IntN(len(cands))]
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

type officerCaps struct {
	melee, ranged, mounted, caster bool
	pool                           map[string]bool
}

func computeOfficerCaps(d *Data, chid string, ch Character) officerCaps {
	caps := officerCaps{pool: map[string]bool{}}
	if cl, ok := d.Classes[ch.Class]; ok {
		caps.melee = cl.Attack == AttackMelee
		caps.ranged = cl.Attack == AttackRanged
		caps.mounted = slices.Contains(cl.Tags, TagMounted)
		caps.caster = cl.Weapon == "fan" || cl.Prefer == "magic" || cl.Prefer == "heal" || cl.Prefer == "status"
	}
	visited := map[string]bool{}
	var walk func(cid string)
	walk = func(cid string) {
		if cid == "" || visited[cid] {
			return
		}
		cl, ok := d.Classes[cid]
		if !ok {
			return
		}
		visited[cid] = true
		for _, tid := range cl.AllPool() {
			caps.pool[tid] = true
		}
		for _, p := range cl.Plan {
			caps.pool[p.Trait] = true
		}
		for _, next := range d.Promotes(chid, cid) {
			walk(next)
		}
	}
	walk(ch.Class)
	return caps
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

// missingPrereqChain returns the ordered list of traits needed to add tid (prereqs first, tid last),
// omitting any trait already present in pool or picked.
func missingPrereqChain(d *Data, tid string, pool map[string]bool, picked []string) []string {
	var out []string
	var visit func(id string)
	visit = func(id string) {
		if pool[id] || slices.Contains(picked, id) || slices.Contains(out, id) {
			return
		}
		for _, req := range d.Traits[id].Requires {
			visit(req)
		}
		out = append(out, id)
	}
	visit(tid)
	return out
}

func randomizeOfficerList(d *Data, rng *rand.Rand, all []string, chid string, ch Character, orig []string) []string {
	caps := computeOfficerCaps(d, chid, ch)
	n := len(orig)
	picked := make([]string, 0, n)

	for len(picked) < n {
		rem := n - len(picked)
		origCost := d.Traits[orig[len(picked)]].Cost
		lo, hi := costBand(origCost)

		chain := pickOfficerChain(d, rng, all, caps, picked, rem, lo, hi)
		if len(chain) == 0 {
			chain = pickOfficerChain(d, rng, all, caps, picked, rem, 1, 9999)
		}
		if len(chain) == 0 {
			// Fallback: keep original if not already picked.
			if id := orig[len(picked)]; !slices.Contains(picked, id) {
				picked = append(picked, id)
				continue
			}
			break
		}
		picked = append(picked, chain...)
	}
	return picked
}

func pickOfficerChain(d *Data, rng *rand.Rand, all []string, caps officerCaps, picked []string, rem, lo, hi int) []string {
	var cands [][]string
	for _, tid := range all {
		if caps.pool[tid] || slices.Contains(picked, tid) {
			continue
		}
		tr := d.Traits[tid]
		if tr.Cost < lo || tr.Cost > hi {
			continue
		}
		if !traitFitsOfficer(d, caps, tr) {
			continue
		}
		chain := missingPrereqChain(d, tid, caps.pool, picked)
		if len(chain) == 0 || len(chain) > rem {
			continue
		}
		ok := true
		for _, id := range chain {
			if !traitFitsOfficer(d, caps, d.Traits[id]) {
				ok = false
				break
			}
		}
		if ok {
			cands = append(cands, chain)
		}
	}
	if len(cands) == 0 {
		return nil
	}
	return cands[rng.IntN(len(cands))]
}
