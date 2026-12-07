// Mixed-army 16x16 trait balance simulator.
// Pits two identical 10-class mixed armies (10v10 or 20v20) at Lv40 on a point-symmetric
// 16x16 map of grass/castle/hill/ford, giving one side's matching class the tested trait
// (and giving BOTH sides any prerequisite/trigger traits), with symmetric AI on both sides.
//
//	go run ./cmd/_traitsim_mixed -cost -1 -sizes 10,20 -seeds 5 -j 8 -json out.json
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"maps"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"srpg/internal/ai"
	"srpg/internal/autoplay"
	"srpg/internal/content"
	"srpg/internal/core"
)

var (
	frontClasses = []string{"guards", "chariot", "royal_guard", "outlaw", "fist_saint"}
	backClasses  = []string{"horse_crossbow", "repeating_crossbow", "catapult", "strategist", "mystic"}
)

var classTemplate = map[string]string{
	"guards":             "troop_footman",
	"chariot":            "troop_footman",
	"royal_guard":        "troop_cavalry",
	"horse_crossbow":     "troop_cavalry",
	"repeating_crossbow": "troop_archer",
	"catapult":           "troop_archer",
	"strategist":         "troop_scholar",
	"mystic":             "troop_scholar",
	"outlaw":             "troop_bandit",
	"fist_saint":         "troop_footman",
}

// classLineToRoster maps any class ID in classes.json to its corresponding Lv40 class in our 10-class roster.
var classLineToRoster = map[string]string{
	"light_infantry":     "guards",
	"heavy_infantry":     "guards",
	"guards":             "guards",
	"pikeman":            "chariot",
	"chariot":            "chariot",
	"light_cavalry":      "royal_guard",
	"heavy_cavalry":      "royal_guard",
	"royal_guard":        "royal_guard",
	"mounted_archer":     "horse_crossbow",
	"horse_crossbow":     "horse_crossbow",
	"archer":             "repeating_crossbow",
	"crossbowman":        "repeating_crossbow",
	"repeating_crossbow": "repeating_crossbow",
	"catapult":           "catapult",
	"scholar":            "strategist",
	"advisor":            "strategist",
	"strategist":         "strategist",
	"persuader":          "strategist",
	"diplomat":           "strategist",
	"dudu":               "strategist",
	"minister":           "strategist",
	"taoist":             "mystic",
	"mystic":             "mystic",
	"bandit":             "outlaw",
	"brigand":            "outlaw",
	"outlaw":             "outlaw",
	"turban":             "outlaw",
	"martial":            "fist_saint",
	"brawler":            "fist_saint",
	"fist_saint":         "fist_saint",
}

// traitTargetClass overrides for traits that appear in multiple pools or need a specific primary host.
var traitTargetClass = map[string]string{
	"accuracy_up":      "royal_guard",
	"aim_prep":         "repeating_crossbow",
	"blood_pay":        "strategist",
	"brace_prep":       "guards",
	"castle_footing":   "guards",
	"counter_art":      "outlaw",
	"counter_ward":     "royal_guard",
	"dash":             "royal_guard",
	"earth":            "strategist",
	"evade_up":         "repeating_crossbow",
	"exhort":           "mystic",
	"exhort_boost":     "mystic",
	"fire":             "strategist",
	"firecraft":        "strategist",
	"first_aid":        "outlaw",
	"focus":            "strategist",
	"foresight":        "strategist",
	"fortune":          "guards",
	"gale":             "royal_guard",
	"generosity":       "mystic",
	"grass_footing":    "royal_guard",
	"guard_prep":       "guards",
	"half_cost":        "strategist",
	"medicine":         "mystic",
	"mountain_footing": "outlaw",
	"noble_house":      "guards",
	"patience":         "guards",
	"plunder":          "outlaw",
	"red_hare":         "royal_guard",
	"relief":           "mystic",
	"relief_boost":     "mystic",
	"relief_spread":    "mystic",
	"reload_prep":      "repeating_crossbow",
	"self_ward":        "guards",
	"side_strike":      "royal_guard",
	"spell_disarm":     "strategist",
	"spirit_prep":      "fist_saint",
	"status_cure":      "mystic",
	"still_recovery":   "strategist",
	"sure_footing":     "royal_guard",
	"venom":            "outlaw",
	"water":            "strategist",
	"water_footing":    "fist_saint",
}

type tally struct {
	Wins, Losses, Draws, Fights int
	FirstWins, FirstFights      int
	HPMargin                    float64
	UnitMargin                  float64
	MyUnits, OppUnits           float64
	Rounds                      float64
}

func (t *tally) add(o tally) {
	t.Wins += o.Wins
	t.FirstWins += o.FirstWins
	t.FirstFights += o.FirstFights
	t.Losses += o.Losses
	t.Draws += o.Draws
	t.Fights += o.Fights
	t.HPMargin += o.HPMargin
	t.UnitMargin += o.UnitMargin
	t.MyUnits += o.MyUnits
	t.OppUnits += o.OppUnits
	t.Rounds += o.Rounds
}

func (t tally) WinRate() float64       { return float64(t.Wins) / float64(max(1, t.Fights)) }
func (t tally) FirstRate() float64     { return float64(t.FirstWins) / float64(max(1, t.FirstFights)) }
func (t tally) SecondRate() float64    { return float64(t.Wins-t.FirstWins) / float64(max(1, t.Fights-t.FirstFights)) }
func (t tally) AvgHPMargin() float64   { return t.HPMargin / float64(max(1, t.Fights)) }
func (t tally) AvgUnitMargin() float64 { return t.UnitMargin / float64(max(1, t.Fights)) }
func (t tally) AvgMyUnits() float64    { return t.MyUnits / float64(max(1, t.Fights)) }
func (t tally) AvgOppUnits() float64   { return t.OppUnits / float64(max(1, t.Fights)) }
func (t tally) AvgRounds() float64     { return t.Rounds / float64(max(1, t.Fights)) }

// Score combines win-rate delta and HP margin on a balanced 1:3 weight (0 = baseline).
func (t tally) Score() float64 {
	return 0.5*(t.WinRate()*100-50) + 1.5*(t.AvgHPMargin()*100)
}

type Row struct {
	Trait      string   `json:"trait"`
	Name       string   `json:"name"`
	Cost       int      `json:"cost"`
	Kind       string   `json:"kind"`
	Class      string   `json:"class"`
	ClassName  string   `json:"class_name"`
	BaseTraits []string `json:"base_traits,omitempty"`
	Size       int      `json:"size"`
	Fights     int      `json:"fights"`
	WinRate    float64  `json:"win_rate"`
	FirstRate  float64  `json:"first_rate"`
	SecondRate float64  `json:"second_rate"`
	UnitMargin float64  `json:"unit_margin"`
	MyUnits    float64  `json:"my_units"`
	OppUnits   float64  `json:"opp_units"`
	HPMargin   float64  `json:"hp_margin"`
	Score      float64  `json:"score"`
	Rounds     float64  `json:"rounds"`
	Draws      int      `json:"draws"`
}

type job struct {
	trait      string
	class      string
	baseTraits []string
	size       int
}

type setup struct {
	d        *content.Data
	level    int
	seeds    int
	tiles    []string
	genome   autoplay.Genome
	aiMode   string
	ruleW    float64
	buffIdle bool
}

// makeMap16 builds a 100% point-symmetric 16x16 map of grass(g--), castle(i--), hill(u--), ford(s--).
func makeMap16() []string {
	blocks := [4][4]string{
		{"g--", "i--", "u--", "s--"},
		{"u--", "s--", "g--", "i--"},
		{"i--", "g--", "s--", "u--"},
		{"s--", "u--", "i--", "g--"},
	}
	tiles := make([]string, 16)
	for y := 0; y < 16; y++ {
		var sb strings.Builder
		for x := 0; x < 16; x++ {
			sb.WriteString(blocks[y/4][x/4])
		}
		tiles[y] = sb.String()
	}
	return tiles
}

type slot struct {
	class string
	x, y  int
}

func makeRoster(size int) []slot {
	var out []slot
	if size == 10 {
		ys := []int{3, 5, 7, 9, 11}
		for i, c := range frontClasses {
			out = append(out, slot{class: c, x: 2, y: ys[i]})
		}
		for i, c := range backClasses {
			out = append(out, slot{class: c, x: 1, y: ys[i]})
		}
		return out
	}
	for i := 0; i < 10; i++ {
		out = append(out, slot{class: frontClasses[i%5], x: 2, y: 3 + i})
	}
	for i := 0; i < 10; i++ {
		out = append(out, slot{class: backClasses[i%5], x: 1, y: 3 + i})
	}
	return out
}

func main() {
	dir := flag.String("content", "assets/data", "content directory")
	cost := flag.Int("cost", -1, "select traits with this cost (-1 for all traits) when -traits is empty")
	traitList := flag.String("traits", "", "comma-separated trait IDs to test (overrides -cost; 'none' for baseline only)")
	sizes := flag.String("sizes", "10,20", "army sizes per side (10 or 20)")
	seeds := flag.Int("seeds", 5, "seeds; each seed is fought twice (trait on ally/first and enemy/second)")
	level := flag.Int("level", 40, "unit level")
	workers := flag.Int("j", max(1, runtime.NumCPU()), "parallel workers")
	aiMode := flag.String("ai", "both-rule", "AI mode: both-rule, both-greedy, rule-vs-greedy")
	ruleW := flag.Float64("rule-w", 0.15, "threat weight W for RulePlayer in both-rule mode (lower avoids stalemate)")
	buffIdle := flag.Bool("buff", true, "cast unused self-buff when a unit would wait")
	show := flag.Bool("show", false, "run a single diagnostic fight and exit")
	dryRun := flag.Bool("dry", false, "print trait -> class & base traits mapping and exit")
	out := flag.String("json", "", "write JSON rows to this path")
	flag.Parse()

	t0 := time.Now()
	d, err := content.Load(*dir)
	check(err)

	// Build trait -> pool/learn class index before clearing Class.Plan/Promotes.
	poolClass := map[string]string{}
	for _, cid := range slices.Sorted(maps.Keys(d.Classes)) {
		rc, ok := classLineToRoster[cid]
		if !ok {
			continue
		}
		for _, tid := range d.Classes[cid].Pool {
			if _, exists := poolClass[tid]; !exists {
				poolClass[tid] = rc
			}
		}
	}
	charClass := map[string]string{}
	for _, chid := range slices.Sorted(maps.Keys(d.Characters)) {
		ch := d.Characters[chid]
		rc, ok := classLineToRoster[ch.Class]
		if !ok {
			continue
		}
		for _, tid := range ch.Learn {
			if _, exists := charClass[tid]; !exists {
				charClass[tid] = rc
			}
		}
		for _, tid := range ch.Traits {
			if _, exists := charClass[tid]; !exists {
				charClass[tid] = rc
			}
		}
	}

	d.Rules.StageLevelBase = 0
	d.Rules.EnemyStock, d.Rules.AllyStock = nil, nil
	d.Campaign.Inventory = nil
	d.Classes = maps.Clone(d.Classes)
	for id, c := range d.Classes {
		c.Promotes = nil
		c.Plan = nil
		d.Classes[id] = c
	}

	var traits []string
	if *traitList == "none" {
		traits = nil
	} else if *traitList != "" {
		traits = splitList(*traitList)
	} else {
		for _, id := range slices.Sorted(maps.Keys(d.Traits)) {
			if *cost < 0 || d.Traits[id].Cost == *cost {
				traits = append(traits, id)
			}
		}
	}

	if *aiMode == "both-greedy" {
		ai.Player = nil
	}
	su := setup{
		d:        d,
		level:    *level,
		seeds:    *seeds,
		tiles:    makeMap16(),
		genome:   autoplay.DefaultGenome(),
		aiMode:   *aiMode,
		ruleW:    *ruleW,
		buffIdle: *buffIdle,
	}

	var jobs []job
	for _, sz := range splitInts(*sizes) {
		jobs = append(jobs, job{trait: "", class: "", size: sz}) // symmetry baseline
		for _, tid := range traits {
			cls := resolveClass(d, tid, poolClass, charClass)
			base := resolveBaseTraits(d, tid)
			jobs = append(jobs, job{trait: tid, class: cls, baseTraits: base, size: sz})
		}
	}

	if *dryRun {
		seen := map[string]bool{}
		for _, j := range jobs {
			if j.trait == "" || seen[j.trait] {
				continue
			}
			seen[j.trait] = true
			tr := d.Traits[j.trait]
			fmt.Printf("%-24s %-12s cost=%4d class=%-18s base=%v needs=%v\n",
				j.trait, tr.Name, tr.Cost, j.class, j.baseTraits, tr.Needs)
		}
		return
	}

	if *show {
		j := jobs[min(1, len(jobs)-1)]
		fight(su, j, "ally", 1, true)
		return
	}

	results := make([]tally, len(jobs))
	next, done := make(chan int), make(chan int)
	for w := 0; w < *workers; w++ {
		go func() {
			for i := range next {
				results[i] = runJob(su, jobs[i])
				done <- i
			}
		}()
	}
	go func() {
		for i := range jobs {
			next <- i
		}
		close(next)
	}()

	for k := 1; k <= len(jobs); k++ {
		i := <-done
		j, t := jobs[i], results[i]
		if k <= 10 || k%25 == 0 || k == len(jobs) {
			fmt.Printf("[%3d/%3d] %2d:%-2d %-10s %-14s cost=%4d win %5.1f%%  유닛차 %+5.2f  HP차 %+6.1f%%p  Score %+6.2f\n",
				k, len(jobs), j.size, j.size, className(d, j.class), traitName(d, j.trait), d.Traits[j.trait].Cost,
				t.WinRate()*100, t.AvgUnitMargin(), t.AvgHPMargin()*100, t.Score())
		}
	}

	if *out != "" {
		rows := make([]Row, len(jobs))
		for i, j := range jobs {
			t := results[i]
			rows[i] = Row{
				Trait:      j.trait,
				Name:       traitName(d, j.trait),
				Cost:       d.Traits[j.trait].Cost,
				Kind:       d.Traits[j.trait].Kind,
				Class:      j.class,
				ClassName:  className(d, j.class),
				BaseTraits: j.baseTraits,
				Size:       j.size,
				Fights:     t.Fights,
				WinRate:    t.WinRate(),
				FirstRate:  t.FirstRate(),
				SecondRate: t.SecondRate(),
				UnitMargin: t.AvgUnitMargin(),
				MyUnits:    t.AvgMyUnits(),
				OppUnits:   t.AvgOppUnits(),
				HPMargin:   t.AvgHPMargin(),
				Score:      t.Score(),
				Rounds:     t.AvgRounds(),
				Draws:      t.Draws,
			}
		}
		b, err := json.MarshalIndent(rows, "", "  ")
		check(err)
		check(os.WriteFile(*out, b, 0o644))
	}
	fmt.Printf("Done %d jobs (%d fights/job) in %s\n", len(jobs), *seeds*2, time.Since(t0).Round(time.Millisecond))
}

func hasNeed(needs []string, sub string) bool {
	for _, n := range needs {
		if n == sub || strings.Contains(n, sub) {
			return true
		}
	}
	return false
}

func resolveClass(d *content.Data, tid string, poolClass, charClass map[string]string) string {
	if c, ok := traitTargetClass[tid]; ok {
		return c
	}
	tr := d.Traits[tid]
	needs := tr.Needs
	// Hard Needs constraints first so the trait is never idle.
	if hasNeed(needs, "mounted") && hasNeed(needs, "ranged") {
		return "horse_crossbow"
	}
	if hasNeed(needs, "mounted") {
		return "royal_guard"
	}
	if hasNeed(needs, "ranged") || hasNeed(needs, "no_melee") {
		if c, ok := poolClass[tid]; ok && (c == "catapult" || c == "horse_crossbow" || c == "repeating_crossbow") {
			return c
		}
		return "repeating_crossbow"
	}
	if hasNeed(needs, "spell:heal") || hasNeed(needs, "spell:buff") {
		return "mystic"
	}
	if hasNeed(needs, "spell") || hasNeed(needs, "debuff") {
		return "strategist"
	}
	if hasNeed(needs, "melee") {
		if c, ok := poolClass[tid]; ok && slices.Contains(frontClasses, c) {
			return c
		}
		if c, ok := charClass[tid]; ok && slices.Contains(frontClasses, c) {
			return c
		}
		return "royal_guard"
	}
	// Otherwise prefer class pool, then character learn/plan, then sensible kind/tone default.
	if c, ok := poolClass[tid]; ok {
		return c
	}
	if c, ok := charClass[tid]; ok {
		return c
	}
	if tr.Kind == "strategy" || tr.Tone == "craft" {
		return "strategist"
	}
	if tr.Tone == "heal" || tr.Tone == "buff" {
		return "mystic"
	}
	return "guards"
}

// resolveBaseTraits returns prerequisite & trigger traits given to BOTH sides' target class
// so that the tested trait is legally usable and actually activates in combat.
func resolveBaseTraits(d *content.Data, tid string) []string {
	if tid == "" {
		return nil
	}
	tr := d.Traits[tid]
	var base []string
	for _, req := range tr.Requires {
		base = withRequires(d, req, base)
	}
	// Ensure Needs-tagged traits have an active spell/action on both sides.
	for _, n := range tr.Needs {
		switch {
		case n == "spell:attack" || n == "spell:attack|spell:scheme" || n == "single_spell":
			base = addIfMissing(d, "fire", base)
		case n == "spell:scheme":
			base = addIfMissing(d, "stratagem", base)
		case n == "spell:heal" || n == "spell:heal|spell:buff":
			base = addIfMissing(d, "relief", base)
		case n == "spell:buff":
			base = addIfMissing(d, "exhort", base)
		case n == "spell":
			base = addIfMissing(d, "fire", base)
			base = addIfMissing(d, "relief", base)
		case n == "debuff":
			base = addIfMissing(d, "stratagem", base)
		}
	}
	// Ensure MP-economy / spell-modifier traits without explicit Needs have spells to cast.
	for k := range tr.Effects {
		switch k {
		case "start_mana", "mana_regen", "mana_plus", "mana_max", "mp_scale", "absorb_mana",
			"aura_mana", "blood_pay", "still_mp", "spell_crit", "spell_mimic", "spell_invert":
			base = addIfMissing(d, "fire", base)
			base = addIfMissing(d, "relief", base)
		}
	}
	if tid == "blood_pay" || tid == "still_recovery" || tid == "half_cost" {
		base = addIfMissing(d, "fire", base)
		base = addIfMissing(d, "relief", base)
	}
	// Never include the tested trait itself in the shared baseline.
	base = slices.DeleteFunc(base, func(x string) bool { return x == tid })
	return base
}

func addIfMissing(d *content.Data, id string, list []string) []string {
	if _, ok := d.Traits[id]; !ok {
		return list
	}
	return withRequires(d, id, list)
}

func traitName(d *content.Data, tid string) string {
	if tid == "" {
		return "(기준-없음)"
	}
	return d.Traits[tid].Name
}

func className(d *content.Data, cid string) string {
	if cid == "" {
		return "(전체)"
	}
	return d.Classes[cid].Name
}

func runJob(su setup, j job) tally {
	var t tally
	for seed := 1; seed <= su.seeds; seed++ {
		for _, side := range []string{"ally", "enemy"} {
			t.add(fight(su, j, side, uint64(seed), false))
		}
	}
	return t
}

func fight(su setup, j job, side string, seed uint64, show bool) tally {
	d := su.d
	dd := *d
	dd.Characters = maps.Clone(d.Characters)

	slots := makeRoster(j.size)
	allies := make([]content.Point, 0, len(slots))
	enemies := make([]content.Spawn, 0, len(slots))
	roster := make([]string, 0, len(slots))
	allyTraits := map[string][]string{}

	traitsFor := func(cls, f string) []string {
		if j.trait == "" || cls != j.class {
			return nil
		}
		list := slices.Clone(j.baseTraits)
		if f == side {
			list = withRequires(d, j.trait, list)
		}
		return list
	}

	for i, sl := range slots {
		tpl := classTemplate[sl.class]
		kit := gear(d, sl.class, tpl)
		c := d.Characters[tpl]
		c.Template, c.Playable, c.Lord = false, true, false
		c.Class, c.Level, c.Traits, c.Learn, c.Equipment = sl.class, su.level, nil, nil, kit

		aid := fmt.Sprintf("zz_a%02d_%s", i+1, sl.class)
		dd.Characters[aid] = c
		roster = append(roster, aid)
		allies = append(allies, content.Point{X: sl.x, Y: sl.y})
		allyTraits[aid] = traitsFor(sl.class, "ally")

		foe := c
		foe.Playable = false
		fid := fmt.Sprintf("zz_e%02d_%s", i+1, sl.class)
		dd.Characters[fid] = foe
		et := traitsFor(sl.class, "enemy")
		enemies = append(enemies, content.Spawn{
			Character: fid,
			Level:     su.level,
			X:         15 - sl.x,
			Y:         15 - sl.y,
			Facing:    "NW",
			Policy:    "assault",
			Traits:    &et,
		})
	}

	st := content.Stage{
		ID:        "zz-mixedsim",
		Name:      "mixedsim",
		Width:     16,
		Height:    16,
		Max:       len(slots),
		Tiles:     su.tiles,
		Allies:    allies,
		Enemies:   enemies,
		TurnLimit: 40,
		Forced:    true,
		Victory:   []content.Goal{{If: []string{"alldefeated:enemy"}, Text: "rout"}},
	}
	dd.Stages = []content.Stage{st}
	dd.Nodes = append(slices.Clone(d.Nodes), content.Node{ID: "zz-mixedsim", Kind: "battle", Stage: st.ID})
	dd.Campaign.Start = "zz-mixedsim"
	dd.Campaign.Roster, dd.Campaign.Deployment = roster, roster

	snap := core.New(&dd, seed).Snapshot()
	for i := range snap.Characters {
		if tr, ok := allyTraits[snap.Characters[i].ID]; ok {
			snap.Characters[i].Learned = tr
		}
	}
	e, err := core.Restore(&dd, snap)
	check(err)
	_, err = e.Apply(core.Command{Kind: "start"})
	check(err)

	rule := &autoplay.RulePlayer{Label: "rule", D: &dd, G: su.genome}
	ruleEval := su.genome.Eval(&dd, e)
	ruleEval.W = su.ruleW

	shown := false
	for step := 0; step < 30000; step++ {
		o := e.Observe()
		if o.Phase != "battle" && o.Phase != "deployment" {
			break
		}
		if o.Phase == "deployment" {
			cmds, err := e.DeploymentPlan()
			check(err)
			_, err = e.Apply(cmds[0])
			check(err)
			continue
		}
		if len(o.Learning) > 0 {
			_, err = e.Apply(core.Command{Kind: "learn_close", Actor: o.Learning[0]})
			check(err)
			continue
		}
		if show && !shown {
			shown = true
			for _, u := range o.UnitViews {
				fmt.Printf("%-5s %-22s %-18s (%2d,%2d) HP%5d MP%3d/%-3d traits=%v\n",
					u.Faction, u.ID, u.Class, u.X, u.Y, u.Stats.MaxHP, u.MP, u.Stats.MaxMP, u.Traits)
			}
		}
		var actor string
		for _, u := range o.UnitViews {
			if u.ActsIn(o.Turn, o.Army) && u.HP > 0 && !u.Done {
				actor = u.ID
				break
			}
		}
		if actor == "" {
			_, err = e.Apply(core.Command{Kind: "end"})
			check(err)
			continue
		}
		var cmd core.Command
		switch su.aiMode {
		case "both-rule":
			if r := ai.Rank(e, actor, ruleEval, false); len(r) > 0 {
				cmd = r[0].Command
			} else {
				cmd = core.Command{Kind: "wait", Actor: actor}
			}
		case "both-greedy":
			cmd, err = ai.ChooseWithDuels(e, actor, false)
			check(err)
		default:
			if o.Turn == "ally" {
				cmd = rule.Act(e, actor)
			} else {
				cmd, err = ai.ChooseWithDuels(e, actor, false)
				check(err)
			}
		}
		if cmd.Kind == "wait" && su.buffIdle {
			if b, ok := selfBuff(e, actor); ok {
				cmd = b
			}
		}
		_, err = e.Apply(cmd)
		check(err)
	}

	o := e.Observe()
	hp := map[string][2]int{}
	alive := map[string]int{}
	for _, u := range o.UnitViews {
		s := hp[u.Faction]
		s[0] += max(0, u.HP)
		s[1] += u.Stats.MaxHP
		hp[u.Faction] = s
		if u.HP > 0 {
			alive[u.Faction]++
		}
	}
	share := func(f string) float64 { return float64(hp[f][0]) / float64(max(1, hp[f][1])) }
	other := map[string]string{"ally": "enemy", "enemy": "ally"}[side]

	res := tally{
		Fights:     1,
		Rounds:     float64(o.Round),
		HPMargin:   share(side) - share(other),
		UnitMargin: float64(alive[side] - alive[other]),
		MyUnits:    float64(alive[side]),
		OppUnits:   float64(alive[other]),
	}
	if side == "ally" {
		res.FirstFights = 1
	}
	won := o.Result == "victory"
	switch {
	case o.Result != "victory" && o.Result != "defeat":
		res.Draws = 1
	case won == (side == "ally"):
		res.Wins = 1
		if side == "ally" {
			res.FirstWins = 1
		}
	default:
		res.Losses = 1
	}
	if show {
		fmt.Printf("result=%s round=%d alive(ally=%d, enemy=%d) hpMargin=%+.3f\n",
			o.Result, o.Round, alive["ally"], alive["enemy"], res.HPMargin)
	}
	return res
}

func gear(d *content.Data, class, tpl string) []string {
	cl := d.Classes[class]
	var out []string
	armed := false
	for _, id := range d.Characters[tpl].Equipment {
		if eq := d.Equipment[id]; d.Carries(cl, nil, eq) {
			out = append(out, id)
			armed = armed || eq.Slot == "weapon"
		}
	}
	if !armed {
		for _, id := range slices.Sorted(maps.Keys(d.Equipment)) {
			eq := d.Equipment[id]
			if eq.Slot == "weapon" && len(eq.Traits) == 0 && slices.Max(eq.Bonus[:]) <= 1 && d.Carries(cl, nil, eq) {
				return append(out, id)
			}
		}
	}
	return out
}

func withRequires(d *content.Data, id string, list []string) []string {
	if slices.Contains(list, id) {
		return list
	}
	for _, r := range d.Traits[id].Requires {
		list = withRequires(d, r, list)
	}
	return append(list, id)
}

func splitList(s string) []string {
	var out []string
	for _, x := range strings.Split(s, ",") {
		if x = strings.TrimSpace(x); x != "" {
			out = append(out, x)
		}
	}
	return out
}

func splitInts(s string) []int {
	var out []int
	for _, x := range splitList(s) {
		n, err := strconv.Atoi(x)
		check(err)
		out = append(out, n)
	}
	return out
}

func selfBuff(e *core.Engine, actor string) (core.Command, bool) {
	var me *core.UnitView
	o := e.Observe()
	for i := range o.UnitViews {
		if o.UnitViews[i].ID == actor {
			me = &o.UnitViews[i]
		}
	}
	if me == nil {
		return core.Command{}, false
	}
	for _, c := range e.LegalActions(actor).Commands {
		if c.Kind != "skill" {
			continue
		}
		sk := e.Data().Skills[c.Skill]
		if sk.Kind != "buff" || sk.Mode != "self" {
			continue
		}
		for _, st := range strings.Split(sk.Effect, "+") {
			if me.Status[st].Turns == 0 {
				return c, true
			}
		}
	}
	return core.Command{}, false
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
