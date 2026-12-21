package gui

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"srpg/internal/core"
	"srpg/internal/session"
)

// The deputy window (부관 임명): the officers who could serve the selected one, each with the weight it would get,
// the attributes and battle stats it would raise, and the deduplicated/classified traits it brings.

const deputyW, deputyH = 1040, 700

// deputyTraitStatus tells how a deputy candidate's trait benefits the lead officer's unit.
type deputyTraitStatus int

const (
	depTraitNew     deputyTraitStatus = iota // brand-new active trait added to the unit
	depTraitUpgrade                          // upgrades a lower stage the lead already holds
	depTraitDup                              // lead already holds this stage or higher (no extra effect)
	depTraitIdle                             // unit does not meet the trait's Needs (inactive)
)

// deputyTraitItem is one deduplicated trait a deputy brings, classified for the current lead.
type deputyTraitItem struct {
	id        string
	status    deputyTraitStatus
	leadStage int // lead's current stage in this group (0 if none, 1..3 if tiered)
	depStage  int // deputy's stage in this group (0 if single-tier, 1..3 if tiered)
}

// deputyRow is one candidate: what the officer would be with it as deputy, and why it cannot be.
type deputyRow struct {
	id, name, class string
	level           int
	traits          []string          // deduplicated & ordered trait IDs (effective first)
	traitItems      []deputyTraitItem // classified traits for the current lead
	newTraits       int
	upgradeTraits   int
	dupTraits       int
	idleTraits      int
	effectiveTraits int // newTraits + upgradeTraits
	stats           core.Stats
	aloneStats      core.Stats
	statGains       core.Stats // stats - aloneStats
	hasCurDep       bool
	curDepName      string
	vsCurStats      core.Stats // stats - current deputy's stats (when comparing another candidate)
	attrs           [6]int
	attrGains       [6]int // attrs - aloneAttrs
	reason          string // why it cannot be named, "" when it can
	note            string // what naming it does besides, as leaving the field
	current         bool
	otherLead       string
	where           string  // 대기, 출전 or whose deputy it is now
	charm           int     // the candidate's own charm
	weight          float64 // the share of the deputy in the unit, 0 when it cannot be named
	gain            string  // the attribute it raises most, as "지력 +13", and how many more it raises
	gainV           int
}

// deputyGridStats are the 8 battle stats shown in a 4×2 grid inside the deputy preview card.
var deputyGridStats = []struct {
	label string
	get   func(s core.Stats) int
}{
	{"병력", func(s core.Stats) int { return s.MaxHP }},
	{"병법치", func(s core.Stats) int { return s.MaxMP }},
	{"공격", func(s core.Stats) int { return s.Attack }},
	{"방어", func(s core.Stats) int { return s.Defense }},
	{"정신", func(s core.Stats) int { return s.Mind }},
	{"순발", func(s core.Stats) int { return s.Agility }},
	{"사기", func(s core.Stats) int { return s.Morale }},
	{"회복", func(s core.Stats) int { return s.Recovery }},
}

// deputyViews are the views: the stat each gain column measures, read from the row and the bare officer.
var deputyViews = []struct {
	title string
	stats []struct {
		key, label string
		get        func(s core.Stats, a [6]int) int
	}
}{
	{"기본", deputyStats([][2]string{{"hp", "병력"}, {"mp", "병법치"}})},
	{"전투력", deputyStats([][2]string{{"attack", "공격"}, {"defense", "방어"}, {"mind", "정신"}, {"agility", "순발"}, {"morale", "사기"}, {"recovery", "병법회복"}})},
	{"열전", deputyStats([][2]string{{"a0", "통솔"}, {"a1", "무력"}, {"a2", "지력"}, {"a3", "민첩"}, {"a4", "운"}, {"a5", "매력"}})},
}

func deputyStats(keys [][2]string) []struct {
	key, label string
	get        func(s core.Stats, a [6]int) int
} {
	get := map[string]func(s core.Stats, a [6]int) int{
		"hp": func(s core.Stats, a [6]int) int { return s.MaxHP }, "mp": func(s core.Stats, a [6]int) int { return s.MaxMP },
		"attack": func(s core.Stats, a [6]int) int { return s.Attack }, "defense": func(s core.Stats, a [6]int) int { return s.Defense },
		"mind": func(s core.Stats, a [6]int) int { return s.Mind }, "agility": func(s core.Stats, a [6]int) int { return s.Agility },
		"morale": func(s core.Stats, a [6]int) int { return s.Morale }, "recovery": func(s core.Stats, a [6]int) int { return s.Recovery },
	}
	for i := range 6 {
		get[fmt.Sprint("a", i)] = func(s core.Stats, a [6]int) int { return a[i] }
	}
	out := make([]struct {
		key, label string
		get        func(s core.Stats, a [6]int) int
	}, len(keys))
	for i, k := range keys {
		out[i].key, out[i].label, out[i].get = k[0], k[1], get[k[0]]
	}
	return out
}

func diffCoreStats(a, b core.Stats) core.Stats {
	return core.Stats{
		MaxHP:    a.MaxHP - b.MaxHP,
		MaxMP:    a.MaxMP - b.MaxMP,
		Attack:   a.Attack - b.Attack,
		Defense:  a.Defense - b.Defense,
		Mind:     a.Mind - b.Mind,
		Agility:  a.Agility - b.Agility,
		Morale:   a.Morale - b.Morale,
		Recovery: a.Recovery - b.Recovery,
	}
}

// leadOwnTraits returns the lead officer's own traits (innate, learned, class free, equipment — without deputy),
// deduplicated to the highest stage per group.
func (g *Game) leadOwnTraits(of *core.Character) []string {
	if of == nil {
		return nil
	}
	var raw []string
	if of.TraitsOverride != nil {
		raw = append(raw, *of.TraitsOverride...)
	}
	raw = append(raw, of.Learned...)
	if f := g.S.Data.FreeTrait(of.Class); f != "" {
		raw = append(raw, f)
	}
	for _, eq := range of.Equipment {
		raw = append(raw, g.S.Data.Equipment[eq].Traits...)
	}
	return g.S.Data.TraitHighest(raw)
}

// classifyDeputyTraits deduplicates depID's deputy traits via TraitHighest and classifies each trait's actual
// benefit for lead officer of: 신규 추가, 단계 강화, 중복(효과 없음), or 미발휘(조건 불충족).
func (g *Game) classifyDeputyTraits(of *core.Character, leadOwn []string, depID string) (items []deputyTraitItem, ids []string, nNew, nUp, nDup, nIdle int) {
	raw := g.S.Data.TraitHighest(g.S.Engine.DeputyTraits(depID))
	if len(raw) == 0 {
		return nil, nil, 0, 0, 0, 0
	}
	leadStageByGroup := make(map[string]int, len(leadOwn))
	for _, tid := range leadOwn {
		grp := g.S.Data.TraitGroup(tid)
		st := g.S.Data.TraitStage(tid)
		if st > leadStageByGroup[grp] {
			leadStageByGroup[grp] = st
		}
	}
	items = make([]deputyTraitItem, 0, len(raw))
	for _, tid := range raw {
		grp := g.S.Data.TraitGroup(tid)
		depSt := g.S.Data.TraitStage(tid)
		leadSt := leadStageByGroup[grp]
		var st deputyTraitStatus
		switch {
		case g.S.Data.HasTraitOrHigher(leadOwn, tid):
			st = depTraitDup
			nDup++
		case g.S.Engine != nil && of != nil && g.S.Engine.TraitIdle(of.ID, depID, tid):
			st = depTraitIdle
			nIdle++
		case leadSt > 0 && depSt > leadSt:
			st = depTraitUpgrade
			nUp++
		default:
			st = depTraitNew
			nNew++
		}
		items = append(items, deputyTraitItem{id: tid, status: st, leadStage: leadSt, depStage: depSt})
	}
	slices.SortStableFunc(items, func(a, b deputyTraitItem) int {
		return int(a.status) - int(b.status)
	})
	ids = make([]string, len(items))
	for i, it := range items {
		ids[i] = it.id
	}
	return items, ids, nNew, nUp, nDup, nIdle
}

// deputyRows are the officers who could serve the selected one, each with where it is, its charm, the weight
// it would get, the attributes and battle stats it would raise, and classified trait benefits.
func (g *Game) deputyRows(o core.Observation) []deputyRow {
	actor := g.selected
	aloneStats, alone, err := g.S.Engine.DeputyStats(actor, "")
	if err != nil {
		return nil
	}
	of := g.officer(o, actor)
	leadOwn := g.leadOwnTraits(of)
	var curDepStats core.Stats
	hasCurDep := of != nil && of.Deputy != ""
	curDepName := ""
	if hasCurDep {
		curDepStats, _, _ = g.S.Engine.DeputyStats(actor, of.Deputy)
		curDepName = g.name(of.Deputy)
	}
	rows := []deputyRow{}
	for _, c := range g.roster(o) {
		if c.ID == actor || c.Dead {
			continue
		}
		st, at, err := g.S.Engine.DeputyStats(actor, c.ID)
		if err != nil {
			continue
		}
		items, ids, nNew, nUp, nDup, nIdle := g.classifyDeputyTraits(of, leadOwn, c.ID)
		r := deputyRow{
			id: c.ID, name: g.name(c.ID), class: c.Class, level: c.Level,
			traits: ids, traitItems: items,
			newTraits: nNew, upgradeTraits: nUp, dupTraits: nDup, idleTraits: nIdle,
			effectiveTraits: nNew + nUp,
			stats: st, aloneStats: aloneStats, statGains: diffCoreStats(st, aloneStats),
			attrs: at,
		}
		r.current = of != nil && of.Deputy == c.ID
		if hasCurDep && !r.current {
			r.hasCurDep = true
			r.curDepName = curDepName
			r.vsCurStats = diffCoreStats(st, curDepStats)
		}
		lead := g.servedBy(o, c.ID)
		if !r.current {
			r.otherLead = lead
		}
		switch err := g.S.Engine.DeputyCheck(actor, c.ID); {
		case r.current:
		case err == nil:
			switch {
			case lead != "" && of != nil && of.Deputy != "":
				r.note = fmt.Sprintf("교체 후 %s의 부관은 %s입니다.", g.name(lead), g.name(of.Deputy))
			case lead != "":
				r.note = g.name(lead) + "의 부관 자리는 비게 됩니다."
			case slices.Contains(o.Deployment, c.ID):
				r.note = "임명하면 출전 명단에서 빠집니다."
			}
		case lead != "":
			r.reason = g.name(lead) + "의 부관과 교체할 수 없습니다."
		case c.Deputy != "":
			r.reason = "부관을 거느린 장수라 부관이 될 수 없습니다."
		case err.Error() == "LordDeputy":
			r.reason = "군주라 부관이 될 수 없습니다."
		case err.Error() == "RequiredDeputy":
			r.reason = "이번 전투 필수 출전·이벤트 출전 장수라 부관이 될 수 없습니다."
		default:
			r.reason = koreanError(err.Error())
		}
		switch {
		case lead != "":
			r.where = g.name(lead) + " 부관"
		case slices.Contains(o.Deployment, c.ID):
			r.where = "출전"
		default:
			r.where = "대기"
		}
		_, own, _ := g.S.Engine.DeputyStats(c.ID, "")
		r.charm = own[5]
		if r.reason == "" {
			r.weight, _, _ = g.S.Engine.DeputyBlend(actor, c.ID)
		}
		ups := 0
		for k, a := range attrNames {
			if d := at[k] - alone[k]; d > 0 {
				r.attrGains[k] = d
				ups++
				if d > r.gainV {
					r.gain, r.gainV = fmt.Sprintf("%s +%d", a, d), d
				}
			}
		}
		if ups > 1 {
			r.gain += fmt.Sprintf(" 외 %d", ups-1)
		}
		rows = append(rows, r)
	}
	return rows
}

// deputyRank keeps the deputy now on top and those who cannot serve at the bottom, whatever the sort.
func deputyRank(r *deputyRow) int {
	switch {
	case r.current:
		return 0
	case r.reason != "":
		return 2
	}
	return 1
}

// deputyColumns are the candidates' table: face+name, current placement (current deputy on a blue plate),
// charm, weight bar, top attribute gain, and effective new/upgraded traits.
func (g *Game) deputyColumns() []column[deputyRow] {
	return []column[deputyRow]{
		{key: "name", label: "후보", w: 106, text: true, pad: 34,
			get: func(r *deputyRow) (string, float64) { return r.name, 0 },
			after: func(dst *ebiten.Image, r *deputyRow, cell image.Rectangle) {
				g.portrait(dst, r.id, r.class, float64(cell.Min.X+3), float64(cell.Min.Y+(cell.Dy()-30)/2), 30)
			}},
		{key: "where", label: "지금", w: 76, text: true,
			get: func(r *deputyRow) (string, float64) { return r.where, 0 },
			show: func(r *deputyRow, ink color.Color, w float64) (string, color.Color) {
				if r.current {
					return "", ink
				}
				return r.where, muted
			},
			after: func(dst *ebiten.Image, r *deputyRow, cell image.Rectangle) {
				if r.current {
					g.depPlate(dst, "현재 부관", float64(cell.Min.X+2), float64(cell.Min.Y+(cell.Dy()-20)/2))
				}
			}},
		{key: "charm", label: "매력", w: 42,
			get: func(r *deputyRow) (string, float64) { return fmt.Sprint(r.charm), float64(r.charm) }},
		{key: "weight", label: "가중치", w: 84, pad: 34,
			get: func(r *deputyRow) (string, float64) {
				if r.reason != "" {
					return "—", 0
				}
				return fmt.Sprintf("%.0f%%", r.weight*100), r.weight
			},
			show: func(r *deputyRow, ink color.Color, w float64) (string, color.Color) {
				if r.reason != "" {
					return "—", ink
				}
				return fmt.Sprintf("%.0f%%", r.weight*100), gold
			},
			after: func(dst *ebiten.Image, r *deputyRow, cell image.Rectangle) {
				if r.reason == "" {
					bar(dst, float32(cell.Min.X+3), float32(cell.Min.Y+cell.Dy()/2-3), 28, 6, r.weight, gold)
				}
			}},
		{key: "gain", label: "오르는 능력", text: false, pad: 10,
			get: func(r *deputyRow) (string, float64) { return r.gain, float64(r.gainV) },
			show: func(r *deputyRow, ink color.Color, w float64) (string, color.Color) {
				switch {
				case r.gain == "":
					return "—", faintInk
				case r.reason != "":
					return r.gain, ink
				}
				return r.gain, good
			}},
		{key: "traits", label: "효과 특성", w: 66,
			get: func(r *deputyRow) (string, float64) {
				score := float64(r.effectiveTraits)*100 + float64(len(r.traitItems))
				if len(r.traitItems) == 0 {
					return "—", 0
				}
				if r.effectiveTraits == len(r.traitItems) {
					return fmt.Sprintf("+%d", r.effectiveTraits), score
				}
				return fmt.Sprintf("+%d/%d", r.effectiveTraits, len(r.traitItems)), score
			},
			show: func(r *deputyRow, ink color.Color, w float64) (string, color.Color) {
				if len(r.traitItems) == 0 {
					return "—", faintInk
				}
				txt := fmt.Sprintf("+%d", r.effectiveTraits)
				if r.effectiveTraits < len(r.traitItems) {
					txt = fmt.Sprintf("+%d/%d", r.effectiveTraits, len(r.traitItems))
				}
				if r.reason != "" {
					return txt, ink
				}
				if r.effectiveTraits > 0 {
					return txt, good
				}
				return fmt.Sprintf("0/%d", len(r.traitItems)), faintInk
			}},
	}
}

// deputyTable sorts the candidates by l's sort (the weight, highest first, when the list opens) and draws them in
// r: the deputy now on top on blue with a blue band, the one picked rimmed in gold, those who cannot serve dimmed
// at the bottom. Pressing a row picks it. It gives the id picked: g.deputyPick, else the deputy now, else the top.
func (g *Game) deputyTable(dst *ebiten.Image, l *tableList, of *core.Character, rows []deputyRow, r image.Rectangle) string {
	cols := g.deputyColumns()
	keepSort(l, cols)
	sortRows(rows, cols, l.order, deputyRank)
	pick := g.deputyPick
	if pick == "" {
		pick = of.Deputy
	}
	if !slices.ContainsFunc(rows, func(r deputyRow) bool { return r.id == pick }) {
		pick = ""
		if len(rows) > 0 {
			pick = rows[0].id
		}
	}
	drawTable(g, dst, l, table[deputyRow]{
		cols: cols, rowH: touchH, headH: 32, size: 14,
		empty:    "부관이 될 장수가 없습니다.",
		rank:     deputyRank,
		pinFirst: len(rows) > 0 && rows[0].current,
		dim:      func(r *deputyRow) bool { return r.reason != "" },
		selected: func(r *deputyRow) bool { return r.id == pick },
		pick: func(r *deputyRow) {
			g.deputyPick, g.deputyInfo, g.party.depAll, g.party.depTraitPick = r.id, equipChip{}, false, ""
		},
		back: func(dst *ebiten.Image, r *deputyRow, rr image.Rectangle) {
			if r.current {
				depBand(dst, rr)
			}
		},
	}, rows, r)
	return pick
}

// deputyFresh starts the candidates' table of a lead: at the top, sorted by the weight, nothing previewed.
func (g *Game) deputyFresh() {
	g.deputyPick, g.deputyInfo, g.party.depAll, g.party.depTraitPick = "", equipChip{}, false, ""
	g.party.deputies = tableList{order: tableSort{"weight", 2}}
}

// deputyFocusedTrait resolves which trait item of d should be focused for inline explanation.
func (g *Game) deputyFocusedTrait(d *deputyRow) *deputyTraitItem {
	if d == nil || len(d.traitItems) == 0 {
		return nil
	}
	if g.party.depTraitPick != "" {
		for i := range d.traitItems {
			if d.traitItems[i].id == g.party.depTraitPick {
				return &d.traitItems[i]
			}
		}
	}
	return &d.traitItems[0]
}

// deputyTraitChipW measures the width of one classified deputy trait chip.
func (g *Game) deputyTraitChipW(it deputyTraitItem) int {
	name := g.traitName(it.id)
	w := 8 + 18 + 5 + g.width(name, 13) + 8
	if fam := g.S.Data.TraitFamily(it.id); len(fam) > 1 {
		w += 5 + stagePipsWidth(len(fam))
	}
	switch it.status {
	case depTraitNew:
		w += 4 + g.width("신규", 10) + 8
	case depTraitUpgrade:
		w += 4 + g.width("강화", 10) + 8
	case depTraitDup:
		w += 4 + g.width("중복", 10) + 8
	case depTraitIdle:
		w += 4 + g.width("미발휘", 10) + 8
	}
	return int(math.Ceil(w))
}

type deputyChipSpot struct {
	item  *deputyTraitItem
	label string
	r     image.Rectangle
}

func (g *Game) layoutDeputyChips(items []deputyTraitItem, x0, right, lines int, all, fold bool) ([]deputyChipSpot, int) {
	place := func(n int, tail string) ([]deputyChipSpot, int) {
		out := make([]deputyChipSpot, 0, n+1)
		x, line := x0, 0
		for i := range n {
			it := &items[i]
			w := g.deputyTraitChipW(*it)
			if x+w > right && x > x0 {
				x, line = x0, line+1
			}
			out = append(out, deputyChipSpot{item: it, label: g.traitName(it.id), r: image.Rect(x, line*smallChipPitch, x+w, line*smallChipPitch+smallChipH)})
			x += w + 6
		}
		if tail != "" {
			w := int(math.Ceil(g.width(tail, 13) + 18))
			if x+w > right && x > x0 {
				x, line = x0, line+1
			}
			out = append(out, deputyChipSpot{label: tail, r: image.Rect(x, line*smallChipPitch, x+w, line*smallChipPitch+smallChipH)})
		}
		return out, line + 1
	}
	out, used := place(len(items), "")
	if used <= lines {
		return out, used
	}
	if all {
		if fold {
			return place(len(items), "접기")
		}
		return out, used
	}
	for n := len(items) - 1; n >= 0; n-- {
		out, used = place(n, fmt.Sprintf("+%d", len(items)-n))
		if used <= lines {
			return out, used
		}
	}
	return out, used
}

// drawDeputyTraitChips draws classified deputy trait chips (신규/강화/중복/미발휘) inside r.
func (g *Game) drawDeputyTraitChips(dst *ebiten.Image, items []deputyTraitItem, r image.Rectangle, lines int, all bool, focusedID string, toggle func(), press func(id string)) int {
	spots, used := g.layoutDeputyChips(items, r.Min.X, r.Max.X, lines, all, toggle != nil)
	for i := range spots {
		cr := spots[i].r.Add(image.Pt(0, r.Min.Y))
		hit := image.Rect(cr.Min.X, cr.Min.Y-(smallChipPitch-smallChipH)/2, cr.Max.X, cr.Max.Y+(smallChipPitch-smallChipH)/2)
		ty := float64(cr.Min.Y) + (smallChipH-13*1.45)/2
		if spots[i].item == nil {
			rect(dst, float32(cr.Min.X), float32(cr.Min.Y), float32(cr.Dx()), smallChipH, uiTheme.WellBg)
			strokeRect(dst, float32(cr.Min.X)+.5, float32(cr.Min.Y)+.5, float32(cr.Dx()-1), smallChipH-1, 1, muted)
			g.label(dst, spots[i].label, float64(cr.Min.X+8), ty, 13, muted)
			if toggle != nil {
				g.addButton(hit, spots[i].label, toggle)
			}
			continue
		}
		it := *spots[i].item
		fam := g.S.Data.TraitFamily(it.id)
		st := g.S.Data.TraitStage(it.id)
		var tagTxt string
		var tagBg, tagRim, tagFg color.Color
		switch it.status {
		case depTraitNew:
			drawTierChipFrame(dst, cr, st, false)
			g.traitIconOf(dst, it.id, float64(cr.Min.X+8), float64(cr.Min.Y)+(smallChipH-18)/2, 18)
			g.label(dst, spots[i].label, float64(cr.Min.X+31), ty, 13, tierTextColor(st))
			tagTxt, tagBg, tagRim, tagFg = "신규", uiTheme.ItemBg, good, good
		case depTraitUpgrade:
			drawTierChipFrame(dst, cr, st, false)
			g.traitIconOf(dst, it.id, float64(cr.Min.X+8), float64(cr.Min.Y)+(smallChipH-18)/2, 18)
			g.label(dst, spots[i].label, float64(cr.Min.X+31), ty, 13, tierTextColor(st))
			tagTxt, tagBg, tagRim, tagFg = "강화", uiTheme.WaitBg, gold, gold
		case depTraitDup:
			rect(dst, float32(cr.Min.X), float32(cr.Min.Y), float32(cr.Dx()), smallChipH, uiTheme.WellBg)
			strokeRect(dst, float32(cr.Min.X)+.5, float32(cr.Min.Y)+.5, float32(cr.Dx()-1), smallChipH-1, 1, uiTheme.WellRim)
			g.drawDimmedTraitIcon(dst, it.id, float64(cr.Min.X+8), float64(cr.Min.Y)+(smallChipH-18)/2, 18)
			g.label(dst, spots[i].label, float64(cr.Min.X+31), ty, 13, faintInk)
			tagTxt, tagBg, tagRim, tagFg = "중복", color.NRGBA{R: 32, G: 28, B: 26, A: 255}, uiTheme.WellRim, faintInk
		case depTraitIdle:
			rect(dst, float32(cr.Min.X), float32(cr.Min.Y), float32(cr.Dx()), smallChipH, idleChip)
			strokeRect(dst, float32(cr.Min.X)+.5, float32(cr.Min.Y)+.5, float32(cr.Dx()-1), smallChipH-1, 1, muted)
			g.drawDimmedTraitIcon(dst, it.id, float64(cr.Min.X+8), float64(cr.Min.Y)+(smallChipH-18)/2, 18)
			g.label(dst, spots[i].label, float64(cr.Min.X+31), ty, 13, faintInk)
			tagTxt, tagBg, tagRim, tagFg = "미발휘", color.NRGBA{R: 34, G: 34, B: 34, A: 255}, muted, muted
		}
		after := float64(cr.Min.X+31) + g.width(spots[i].label, 13)
		if len(fam) > 1 {
			drawStagePips(dst, after+5, float64(cr.Min.Y)+smallChipH/2, st, len(fam))
			after += 5 + stagePipsWidth(len(fam))
		}
		if tagTxt != "" {
			tw := g.width(tagTxt, 10) + 8
			tx := float32(after + 4)
			tby := float32(cr.Min.Y + (smallChipH-16)/2)
			rect(dst, tx, tby, float32(tw), 16, tagBg)
			strokeRect(dst, tx+.5, tby+.5, float32(tw)-1, 15, 1, tagRim)
			g.label(dst, tagTxt, float64(tx)+4, float64(tby)+(16-10*1.45)/2, 10, tagFg)
		}
		if focusedID != "" && it.id == focusedID {
			strokeRect(dst, float32(cr.Min.X)-1.5, float32(cr.Min.Y)-1.5, float32(cr.Dx())+3, float32(smallChipH)+3, 1.5, color.NRGBA{R: 255, G: 248, B: 225, A: 235})
		}
		if press != nil {
			id := it.id
			g.addButton(hit, spots[i].label, func() { press(id) })
		}
	}
	return used*smallChipPitch - (smallChipPitch - smallChipH)
}

// drawDeputyTraitSummary draws the compact status summary right beside "특성 이익".
func (g *Game) drawDeputyTraitSummary(dst *ebiten.Image, d *deputyRow, x, y float64) {
	if len(d.traitItems) == 0 {
		g.label(dst, "없음", x, y, 12, faintInk)
		return
	}
	type seg struct {
		text string
		c    color.Color
	}
	var segs []seg
	if d.newTraits > 0 {
		segs = append(segs, seg{fmt.Sprintf("신규 +%d", d.newTraits), good})
	}
	if d.upgradeTraits > 0 {
		segs = append(segs, seg{fmt.Sprintf("강화 +%d", d.upgradeTraits), gold})
	}
	if d.dupTraits > 0 {
		segs = append(segs, seg{fmt.Sprintf("중복 %d", d.dupTraits), faintInk})
	}
	if d.idleTraits > 0 {
		segs = append(segs, seg{fmt.Sprintf("미발휘 %d", d.idleTraits), muted})
	}
	for i, s := range segs {
		if i > 0 {
			g.label(dst, " · ", x, y, 12, faintInk)
			x += g.width(" · ", 12)
		}
		g.label(dst, s.text, x, y, 12, s.c)
		x += g.width(s.text, 12)
	}
}

// drawDeputyTraitDetail draws the inline recessed explanation box for the focused deputy trait.
func (g *Game) drawDeputyTraitDetail(dst *ebiten.Image, item *deputyTraitItem, r image.Rectangle) {
	if item == nil || r.Dy() < 28 {
		return
	}
	rect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), uiTheme.WellBg)
	strokeRect(dst, float32(r.Min.X)+.5, float32(r.Min.Y)+.5, float32(r.Dx()-1), float32(r.Dy()-1), 1, uiTheme.WellRim)

	var pillTxt, reason string
	var pillBg, pillRim, pillFg color.Color
	descC := color.Color(ink)
	switch item.status {
	case depTraitNew:
		pillTxt, pillBg, pillRim, pillFg = "신규 추가", uiTheme.ItemBg, good, good
	case depTraitUpgrade:
		pillTxt = fmt.Sprintf("강화 %d→%d단", item.leadStage, item.depStage)
		pillBg, pillRim, pillFg = uiTheme.WaitBg, gold, gold
	case depTraitDup:
		pillTxt, pillBg, pillRim, pillFg = "중복 · 효과 없음", color.NRGBA{R: 32, G: 28, B: 26, A: 255}, uiTheme.WellRim, faintInk
		reason = "주장이 이미 보유 중"
		descC = muted
	case depTraitIdle:
		pillTxt, pillBg, pillRim, pillFg = "미발휘", idleChip, muted, muted
		if need := g.traitNeeds(item.id); need != "" {
			reason = need + " 발휘"
		} else {
			reason = "현재 병종에서 발휘 불가"
		}
		descC = muted
	}

	x, y := float64(r.Min.X+8), float64(r.Min.Y+5)
	pw := g.width(pillTxt, 11) + 12
	rect(dst, float32(x), float32(y), float32(pw), 18, pillBg)
	strokeRect(dst, float32(x)+.5, float32(y)+.5, float32(pw)-1, 17, 1, pillRim)
	g.label(dst, pillTxt, x+6, y+1, 11, pillFg)

	nx := x + pw + 8
	name := g.traitName(item.id)
	g.label(dst, name, nx, y, 12.5, gold)
	nx += g.width(name, 12.5) + 6

	if r.Dy() < 42 {
		// Compact 1-line mode: inline summary right after name
		tail := g.traitDesc(item.id)
		if reason != "" {
			tail = reason + " — " + tail
		}
		if room := r.Max.X - 8 - int(nx); room > 24 {
			g.label(dst, ellipsis(g, tail, 12, room), nx, y+1, 12, descC)
		}
		return
	}
	if reason != "" {
		if room := r.Max.X - 8 - int(nx); room > 24 {
			g.label(dst, ellipsis(g, "· "+reason, 11.5, room), nx, y+1, 11.5, muted)
		}
	}
	desc := g.traitDesc(item.id)
	dy := y + 20
	availH := float64(r.Max.Y-3) - dy
	maxLines := max(1, int((availH+4)/16.5))
	wrapped := clipLines(wrapWidth(desc, g.face(12), float64(r.Dx()-16)), maxLines)
	g.labelSpaced(dst, wrapped, x, dy, 12, 1.35, descC)
}

// deputyAttrGainText formats all positive attribute gains (e.g. "통솔 +12 · 지력 +28 · 민첩 +11").
func deputyAttrGainText(d *deputyRow) string {
	var parts []string
	for i, name := range attrNames {
		if d.attrGains[i] > 0 {
			parts = append(parts, fmt.Sprintf("%s +%d", name, d.attrGains[i]))
		}
	}
	return strings.Join(parts, " · ")
}

// deputyStatGainSummary formats all positive battle stat gains into one compact line.
func deputyStatGainSummary(d *deputyRow) string {
	var parts []string
	for _, s := range deputyGridStats {
		if v := s.get(d.statGains); v > 0 {
			parts = append(parts, fmt.Sprintf("%s +%d", s.label, v))
		}
	}
	return strings.Join(parts, " · ")
}

// drawDeputyVsCurLine draws the comparison against the current deputy ("현재(번궁) 대비: 방어 +40 · 정신 +19 ...").
func (g *Game) drawDeputyVsCurLine(dst *ebiten.Image, d *deputyRow, x, y float64, maxX int) {
	head := fmt.Sprintf("현재(%s) 대비: ", d.curDepName)
	g.label(dst, head, x, y, 11.5, muted)
	cx := x + g.width(head, 11.5)
	shown := 0
	for _, s := range deputyGridStats {
		v := s.get(d.vsCurStats)
		if v == 0 {
			continue
		}
		sep := ""
		if shown > 0 {
			sep = " · "
		}
		seg := fmt.Sprintf("%s %+d", s.label, v)
		need := g.width(sep+seg, 11.5)
		if int(cx+need) > maxX {
			if int(cx+g.width(" …", 11.5)) <= maxX {
				g.label(dst, " …", cx, y, 11.5, muted)
			}
			return
		}
		if sep != "" {
			g.label(dst, sep, cx, y, 11.5, faintInk)
			cx += g.width(sep, 11.5)
		}
		col := color.Color(good)
		if v < 0 {
			col = bad
		}
		g.label(dst, seg, cx, y, 11.5, col)
		cx += g.width(seg, 11.5)
		shown++
	}
	if shown == 0 {
		g.label(dst, "전투 능력치 동일", cx, y, 11.5, faintInk)
	}
}

// deputyWindow is the standalone deputy appointment overlay (opened from unit_window): candidates' table on the left,
// picked candidate on the right with battle stats, attribute gains, vs-current comparison, and classified traits.
func (g *Game) deputyWindow(dst *ebiten.Image, x, y, w, h int) {
	o := g.S.View()
	of := g.officer(o, g.selected)
	if of == nil {
		return
	}
	alone, aloneAttrs, err := g.S.Engine.DeputyStats(of.ID, "")
	if err != nil {
		return
	}
	rows := g.deputyRows(o)
	listW := min(540, w*55/100)
	tableR := image.Rect(x+10, y+62, x+listW-8, y+h-68)
	rx, top := x+listW+16, y // the picked candidate beside the table, or under it on a narrow sheet
	narrow := sheetNarrow(w)
	if narrow {
		detailH := min(420, (h-140)*56/100)
		listW = w
		tableR = image.Rect(x+10, y+62, x+w-10, y+h-68-detailH-10)
		rx, top = x+16, tableR.Max.Y+10
		rect(dst, float32(x+8), float32(tableR.Max.Y+5), float32(w-16), 1, goldDim)
	} else {
		rect(dst, float32(x+listW), float32(y+8), 1, float32(h-78), goldDim)
	}
	g.label(dst, "부관 임명", float64(x+16), float64(y+12), 18, gold)
	sub := fmt.Sprintf("%s대 · %s 매력 %d", g.name(of.ID), g.name(of.ID), aloneAttrs[5])
	g.label(dst, sub, float64(x+28)+g.width("부관 임명", 18), float64(y+17), 13, muted)
	rect(dst, float32(x+8), float32(y+56), float32(listW-16), 1, goldDim)
	pick := g.deputyTable(dst, &g.party.deputies, of, rows, tableR)
	at := slices.IndexFunc(rows, func(r deputyRow) bool { return r.id == pick })

	right := x + w - 16
	var picked *deputyRow
	if at >= 0 {
		picked = &rows[at]
	}
	if picked != nil {
		c := g.officer(o, picked.id)
		if c != nil {
			g.portrait(dst, c.ID, c.Class, float64(rx), float64(top+8), 42)
		}
		g.label(dst, picked.name, float64(rx+52), float64(top+6), 17, gold)
		info := ""
		if picked.reason == "" {
			info = fmt.Sprintf("가중치 %.0f%%", picked.weight*100)
		}
		if picked.note != "" {
			info += " · " + picked.note
		}
		if picked.reason != "" {
			info = picked.reason
		}
		g.label(dst, ellipsis(g, info, 12, right-rx-56), float64(rx+52), float64(top+30), 12, muted)
		ty := float64(top + 56)
		if !g.party.depAll {
			if narrow {
				// Compact 4×2 battle stat grid on narrow screens so traits + detail fit cleanly
				boxH := 70
				if picked.hasCurDep && !picked.current {
					boxH = 88
				}
				g.drawDeputyStatBox(dst, picked, image.Rect(rx, int(ty), right, int(ty)+boxH))
				ty += float64(boxH) + 8
			} else {
				cols := []float64{float64(rx), float64(rx) + float64(right-rx)*0.42, float64(rx) + float64(right-rx)*0.68, float64(right)}
				for i, hd := range []string{"전투", "혼자", "보정", "부대"} {
					px := cols[i]
					if i > 0 {
						px -= g.width(hd, 12) + 8
					}
					g.label(dst, hd, px, ty, 12, muted)
				}
				rect(dst, float32(rx), float32(ty+19), float32(right-rx), 1, goldDim)
				ty += 24
				for _, s := range statRows {
					a, b := s.get(alone), s.get(picked.stats)
					bonus, bc := "—", faintInk
					if b != a {
						bonus, bc = fmt.Sprintf("%+d", b-a), good
					}
					for i, v := range []string{s.name, fmt.Sprint(a), bonus, fmt.Sprint(b)} {
						px, col := cols[i], color.Color(ink)
						if i > 0 {
							px -= g.width(v, 13.5) + 8
						}
						switch i {
						case 0:
							col = muted
						case 2:
							col = bc
						case 3:
							col = gold
						}
						g.label(dst, v, px, ty, 13.5, col)
					}
					ty += 22
				}
				if attrTxt := deputyAttrGainText(picked); attrTxt != "" {
					ty += 2
					g.label(dst, "기본 능력: ", float64(rx), ty, 11.5, muted)
					ax := float64(rx) + g.width("기본 능력: ", 11.5)
					g.label(dst, ellipsis(g, attrTxt, 11.5, right-int(ax)), ax, ty, 11.5, good)
					ty += 18
				}
				if picked.hasCurDep && !picked.current {
					g.drawDeputyVsCurLine(dst, picked, float64(rx), ty, right)
					ty += 18
				}
				ty += 6
			}
		}
		g.label(dst, "특성 이익", float64(rx), ty, 12, gold)
		g.drawDeputyTraitSummary(dst, picked, float64(rx)+g.width("특성 이익", 12)+8, ty)
		ty += 20
		if len(picked.traitItems) == 0 {
			g.label(dst, "더해지는 특성이 없습니다", float64(rx), ty, 12.5, faintInk)
		} else {
			focused := g.deputyFocusedTrait(picked)
			focusedID := ""
			if focused != nil {
				focusedID = focused.id
			}
			bottomLimit := y + h - 72
			detailH := 60
			if bottomLimit-int(ty) < 96 {
				detailH = 0
			}
			chipBottom := bottomLimit - detailH - 4
			if detailH == 0 {
				chipBottom = bottomLimit
			}
			lines := max(1, (chipBottom-int(ty)+smallChipPitch-smallChipH)/smallChipPitch)
			usedH := g.drawDeputyTraitChips(dst, picked.traitItems, image.Rect(rx, int(ty), right, chipBottom), lines, g.party.depAll, focusedID,
				func() { g.party.depAll = !g.party.depAll },
				func(id string) { g.party.depTraitPick = id })
			if detailH > 0 && focused != nil {
				dy := int(ty) + usedH + 6
				if dy+34 <= bottomLimit {
					g.drawDeputyTraitDetail(dst, focused, image.Rect(rx, dy, right, min(dy+62, bottomLimit)))
				}
			}
		}
	}

	rect(dst, float32(x+8), float32(y+h-66), float32(w-16), 1, goldDim)
	g.closeRow(dst, right, y+h-60, g.closeOverlay, g.deputyAction(of.ID, picked))
}

// drawDeputyStatBox renders the recessed battle-stat 4×2 gain grid + attribute gains + vs-current comparison.
func (g *Game) drawDeputyStatBox(dst *ebiten.Image, d *deputyRow, r image.Rectangle) {
	rect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), uiTheme.WellBg)
	strokeRect(dst, float32(r.Min.X)+.5, float32(r.Min.Y)+.5, float32(r.Dx()-1), float32(r.Dy()-1), 1, uiTheme.WellRim)

	padX := 10
	colW := max(72, (r.Dx()-2*padX)/4)
	sz := 12.0
	if colW < 118 {
		sz = 11.0
	}
	y := float64(r.Min.Y + 6)
	for i, s := range deputyGridStats {
		col, row := i%4, i/4
		cx := float64(r.Min.X + padX + col*colW)
		cy := y + float64(row*19)
		val := s.get(d.stats)
		delta := s.get(d.statGains)
		g.label(dst, s.label, cx, cy, sz, muted)
		vx := cx + g.width(s.label, sz) + 5
		if delta > 0 {
			vs := fmt.Sprint(val)
			ds := fmt.Sprintf("+%d", delta)
			if int(g.width(vs+" "+ds, sz)) <= colW-int(vx-cx)-4 {
				g.label(dst, vs, vx, cy, sz, gold)
				g.label(dst, ds, vx+g.width(vs, sz)+4, cy, sz, good)
			} else {
				g.label(dst, ds, vx, cy, sz, good)
			}
		} else {
			g.label(dst, fmt.Sprint(val), vx, cy, sz, faintInk)
		}
	}
	ay := y + 40
	if attrTxt := deputyAttrGainText(d); attrTxt != "" {
		head := "기본 능력 보정: "
		g.label(dst, head, float64(r.Min.X+padX), ay, 11.5, muted)
		ax := float64(r.Min.X+padX) + g.width(head, 11.5)
		g.label(dst, ellipsis(g, attrTxt, 11.5, r.Max.X-padX-int(ax)), ax, ay, 11.5, good)
	} else {
		g.label(dst, "기본 능력 보정 없음 (특성 효과만 적용)", float64(r.Min.X+padX), ay, 11.5, faintInk)
	}
	if d.hasCurDep && !d.current && int(ay)+34 <= r.Max.Y {
		g.drawDeputyVsCurLine(dst, d, float64(r.Min.X+padX), ay+18, r.Max.X-padX)
	}
}

func (g *Game) deputyAction(lead string, picked *deputyRow) action {
	label, kind, role := "부관 임명", "deputy", "deputy"
	if picked == nil {
		return action{label: label, main: true, role: role}
	}
	switch {
	case picked.current:
		label, kind, role = "부관 해임", "undeputy", "atk"
	case picked.otherLead != "":
		label, role = "부관 교체", "wait"
	}
	var click func()
	if picked.reason == "" {
		target := picked.id
		click = func() {
			if g.request(session.Request{Op: "command", Command: core.Command{Kind: kind, Actor: lead, Target: target}}).OK {
				g.deputyPick, g.deputyInfo, g.party.depTraitPick = "", equipChip{}, ""
			}
		}
	}
	return action{label: label, main: true, click: click, role: role}
}
