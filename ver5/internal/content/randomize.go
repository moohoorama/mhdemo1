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

var seedPlaces = []string{
	// 초광역·시대 (16)
	"고금", "천하", "중원", "화북", "강남", "강동", "회남", "관중",
	"서촉", "하북", "하남", "산동", "농서", "요동", "남만", "서역",
	// 주 (16)
	"유주", "기주", "병주", "연주", "청주", "서주", "예주", "사주",
	"옹주", "양주", "형주", "익주", "교주", "사예", "형남", "형북",
	// 도성·군현·성 (64)
	"낙양", "허창", "장안", "업성", "성도", "건업", "양양", "강릉",
	"장사", "무릉", "영릉", "계양", "남양", "완성", "여남", "진류",
	"영천", "복양", "소패", "팽성", "하비", "광릉", "수춘", "합비",
	"시상", "오군", "회계", "북평", "계성", "평원", "북해", "동래",
	"거록", "남피", "진양", "홍농", "안정", "천수", "무위", "한중",
	"남정", "재동", "면죽", "강주", "영안", "백제성", "건녕", "신야",
	"강하", "번성", "상용", "신성", "양평", "하내", "임치", "태산",
	"낭야", "초현", "진군", "노국", "하구", "오림", "유수구", "건안",
	// 관문·전장 (32)
	"호로관", "사수관", "함곡관", "동관", "가맹관", "양평관", "검각", "면죽관",
	"산관", "관도", "적벽", "장판파", "이릉", "가정", "오장원", "기산",
	"계교", "백마", "연진", "오소", "박망파", "화용도", "정군산", "한수",
	"낙봉파", "효정", "석정", "유수", "당양", "진창", "사곡", "야곡",
}

var seedAdjectives = []string{
	"최강", "무쌍", "신출귀몰", "일기당천", "오합지졸", "백전백승", "파죽지세", "사면초가",
	"와신상담", "고군분투", "천의무봉", "호시탐탐", "풍림화산", "용호상박", "금상첨화", "유비무환",
	"배수진", "단기필마", "난공불락", "기사회생", "청출어람", "일망타진", "질풍노도", "천군만마",
	"임기응변", "다다익선", "권토중래", "막상막하", "화룡점정", "절체절명", "독야청청", "천방지축",
	"천하무적", "만부부당", "칠종칠금", "삼고초려", "도원결의", "수어지교", "읍참마속", "계륵",
	"괄목상대", "금의환향", "고육지책", "반간계", "연환계", "공성계", "미인계", "화공",
	"수공", "불세출", "천재일우", "기상천외", "호걸", "난세", "영웅", "효웅",
	"명장", "지장", "맹장", "용장", "천재", "풍운", "불패", "광풍",
}

var seedOfficers = []string{
	// 촉 (32)
	"유비", "관우", "장비", "조운", "제갈량", "방통", "황충", "마초",
	"위연", "강유", "서서", "법정", "관평", "주창", "간옹", "손건",
	"미축", "미방", "요화", "장익", "장억", "왕평", "마대", "마속",
	"장완", "비의", "동윤", "엄안", "오의", "관흥", "장포", "유선",
	// 위 (36)
	"조조", "하후돈", "하후연", "조인", "조홍", "조진", "조휴", "장료",
	"서황", "장합", "악진", "우금", "이전", "허저", "전위", "방덕",
	"곽가", "순욱", "순유", "정욱", "가후", "사마의", "등애", "종회",
	"만총", "문빙", "곽회", "학소", "조비", "조식", "조창", "양수",
	"유엽", "진군", "화흠", "사마사",
	// 오 (28)
	"손견", "손책", "손권", "주유", "노숙", "여몽", "육손", "황개",
	"정보", "한당", "태사자", "감녕", "주태", "능통", "서성", "정봉",
	"장소", "장굉", "제갈근", "보즐", "육항", "반장", "여범", "진무",
	"동습", "제갈각", "손상향", "대교",
	// 군웅·한실·기타 (32)
	"여포", "초선", "진궁", "고순", "장패", "동탁", "이유", "화웅",
	"원소", "안량", "문추", "전풍", "저수", "심배", "봉기", "원술",
	"기령", "공손찬", "도겸", "유표", "채모", "황조", "유장", "장로",
	"마등", "한수", "장각", "장보", "장량", "황보숭", "노식", "좌자",
}

// GenerateRandomSeed builds a memorable Three Kingdoms seed phrase ("지역 형용사 장수").
func GenerateRandomSeed(r *rand.Rand) string {
	p := seedPlaces[r.IntN(len(seedPlaces))]
	a := seedAdjectives[r.IntN(len(seedAdjectives))]
	o := seedOfficers[r.IntN(len(seedOfficers))]
	return p + " " + a + " " + o
}

// HashSeed hashes any seed phrase deterministically into a uint64.
func HashSeed(phrase string) uint64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(strings.TrimSpace(phrase)))
	return h.Sum64()
}

// costBand returns the allowed cost range (±1 tier) for a trait of cost c.
func costBand(c int) (lo, hi int) {
	switch {
	case c <= 600:
		return 500, 700
	case c <= 700:
		return 500, 1000
	case c <= 1000:
		return 700, 1200
	case c <= 1200:
		return 1000, 1500
	default:
		return 1200, 1500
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

	allTraitIDs := slices.Sorted(maps.Keys(d.Traits))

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
			out.Characters[chid] = ch
		}
	}

	// 3. Learn-trait consumable randomization (no Requires allowed, no duplicates across manuals).
	usedManual := map[string]bool{}
	// First bind Pang Tong's manual to randomized Pang Tong's highest-cost non-Requires trait.
	if pm, ok := out.Items["pangtong_manual"]; ok && pm.Effect == ItemLearnTrait {
		pick := ""
		if pt, ok := out.Characters["pangtong"]; ok {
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
			if tr.Desc != "" {
				pm.Desc = fmt.Sprintf("방통이 남긴 병법서. 소모하면 장수 1명이 %s 특성을 영구 습득한다. %s", tr.Name, tr.Desc)
			} else {
				pm.Desc = fmt.Sprintf("방통이 남긴 병법서. 소모하면 장수 1명이 %s 특성을 영구 습득한다.", tr.Name)
			}
			usedManual[pick] = true
			out.Items["pangtong_manual"] = pm
		}
	}
	for _, iid := range slices.Sorted(maps.Keys(out.Items)) {
		if iid == "pangtong_manual" {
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
		for _, tid := range cl.Pool {
			caps.pool[tid] = true
		}
		for _, next := range d.Promotes(chid, cid) {
			walk(next)
		}
	}
	walk(ch.Class)
	// Also include ancestor pools (e.g. a Tier 1/2 officer inherits lower-tier pools via AllPool).
	for _, cl := range d.Classes {
		if slices.Contains(cl.Promotes, ch.Class) {
			for _, tid := range cl.Pool {
				caps.pool[tid] = true
			}
		}
	}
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
