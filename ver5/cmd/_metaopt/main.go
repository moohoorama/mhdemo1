package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"srpg/internal/autoplay"
	"srpg/internal/content"
	"srpg/internal/core"
)

// Config defines a complete, reproducible campaign build for rule AI evaluation.
type Config struct {
	Name       string              `json:"name,omitempty"`
	PrioPromo  []string            `json:"prio_promo,omitempty"`  // officers promoted first when seals are available
	PromoClass map[string]string   `json:"promo_class,omitempty"` // optional preferred promotion class per officer
	Pairs      map[string]string   `json:"pairs,omitempty"`       // leader -> deputy
	TraitPlan  map[string][]string `json:"trait_plan,omitempty"`  // ordered traits per officer (respects e.Learnable)
	SavePlan   bool                `json:"save_plan,omitempty"`   // save points for next learnable planned trait
}

// Proposal is a single diff applied on top of Base Config.
type Proposal struct {
	ID         string              `json:"id"`
	Desc       string              `json:"desc"`
	PrioPromo  []string            `json:"prio_promo,omitempty"`  // replaces Base.PrioPromo if non-nil
	PromoClass map[string]string   `json:"promo_class,omitempty"` // merges into Base.PromoClass
	SetPairs   map[string]string   `json:"set_pairs,omitempty"`   // leader -> deputy ("" deletes pair)
	SwapPairs  [][2]string         `json:"swap_pairs,omitempty"`  // swap deputies between [leaderA, leaderB]
	SetTraits  map[string][]string `json:"set_traits,omitempty"`  // replaces TraitPlan[char] ([] deletes plan)
}

func cloneCfg(c Config) Config {
	tp := make(map[string][]string, len(c.TraitPlan))
	for k, v := range c.TraitPlan {
		tp[k] = slices.Clone(v)
	}
	pr := make(map[string]string, len(c.Pairs))
	for k, v := range c.Pairs {
		pr[k] = v
	}
	pc := make(map[string]string, len(c.PromoClass))
	for k, v := range c.PromoClass {
		pc[k] = v
	}
	return Config{
		Name:       c.Name,
		PrioPromo:  slices.Clone(c.PrioPromo),
		PromoClass: pc,
		Pairs:      pr,
		TraitPlan:  tp,
		SavePlan:   c.SavePlan,
	}
}

func applyProposal(base Config, p Proposal) Config {
	c := cloneCfg(base)
	if len(p.PrioPromo) > 0 {
		c.PrioPromo = slices.Clone(p.PrioPromo)
	}
	for k, v := range p.PromoClass {
		if v == "" {
			delete(c.PromoClass, k)
		} else {
			c.PromoClass[k] = v
		}
	}
	for _, sw := range p.SwapPairs {
		c.Pairs[sw[0]], c.Pairs[sw[1]] = c.Pairs[sw[1]], c.Pairs[sw[0]]
		if c.Pairs[sw[0]] == "" {
			delete(c.Pairs, sw[0])
		}
		if c.Pairs[sw[1]] == "" {
			delete(c.Pairs, sw[1])
		}
	}
	for l, dep := range p.SetPairs {
		if dep == "" {
			delete(c.Pairs, l)
			continue
		}
		for ol, od := range c.Pairs {
			if od == dep && ol != l {
				delete(c.Pairs, ol)
			}
		}
		c.Pairs[l] = dep
	}
	for cid, plan := range p.SetTraits {
		if len(plan) == 0 {
			delete(c.TraitPlan, cid)
		} else {
			c.TraitPlan[cid] = slices.Clone(plan)
		}
	}
	return c
}

func validateConfig(d *content.Data, label string, c Config) error {
	checkChar := func(id string) error {
		if _, ok := d.Characters[id]; !ok {
			return fmt.Errorf("%s: unknown character ID %q", label, id)
		}
		return nil
	}
	for _, cid := range c.PrioPromo {
		if err := checkChar(cid); err != nil {
			return err
		}
	}
	for cid, cl := range c.PromoClass {
		if err := checkChar(cid); err != nil {
			return err
		}
		if _, ok := d.Classes[cl]; !ok {
			return fmt.Errorf("%s: unknown class ID %q for %s", label, cl, cid)
		}
	}
	for l, dep := range c.Pairs {
		if err := checkChar(l); err != nil {
			return err
		}
		if dep != "" {
			if err := checkChar(dep); err != nil {
				return err
			}
			if d.Characters[dep].Lord {
				return fmt.Errorf("%s: lord %q cannot be a deputy", label, dep)
			}
		}
	}
	for cid, plan := range c.TraitPlan {
		if err := checkChar(cid); err != nil {
			return err
		}
		for _, tid := range plan {
			if _, ok := d.Traits[tid]; !ok {
				return fmt.Errorf("%s: unknown trait ID %q for %s", label, tid, cid)
			}
		}
	}
	return nil
}

type metaPlayer struct {
	*autoplay.RulePlayer
	d           *content.Data
	cfg         Config
	seenOnMap   map[string]bool
	curRetreats int
	promoLog    []string
	depLog      []string
	learnLog    []string
	loggedPromo map[string]bool
	loggedDep   map[string]bool
}

func (p *metaPlayer) deputyOf(id string) string {
	for l, d := range p.cfg.Pairs {
		if d == id {
			return l
		}
	}
	return ""
}

func (p *metaPlayer) nextTraitFor(e *core.Engine, c core.Character) string {
	learnable := e.Learnable(c.ID)
	if len(learnable) == 0 {
		return ""
	}
	obs := e.Observe()
	leaderID := p.deputyOf(c.ID)
	depID := p.cfg.Pairs[c.ID]
	var partnerLearned []string
	if leaderID != "" {
		for _, ch := range obs.Characters {
			if ch.ID == leaderID {
				partnerLearned = ch.Learned
				break
			}
		}
	} else if depID != "" {
		for _, ch := range obs.Characters {
			if ch.ID == depID {
				partnerLearned = ch.Learned
				break
			}
		}
	}

	if depID != "" && !slices.Contains(c.Learned, "deputy_appoint") {
		if slices.Contains(learnable, "deputy_appoint") {
			if p.d.Traits["deputy_appoint"].Cost <= c.Points {
				return "deputy_appoint"
			}
			return ""
		}
	}

	if plan := p.cfg.TraitPlan[c.ID]; len(plan) > 0 {
		for _, want := range plan {
			if slices.Contains(c.Learned, want) {
				continue
			}
			if want != "deputy_appoint" && slices.Contains(partnerLearned, want) {
				continue
			}
			if slices.Contains(learnable, want) {
				if p.d.Traits[want].Cost <= c.Points {
					return want
				}
				if p.cfg.SavePlan {
					return ""
				}
			}
		}
	}

	g := autoplay.DefaultGenome()
	best, bestSc := "", 0.0
	tones := []string{"attack", "guard", "craft", "buff", "debuff", "heal", "move"}
	for _, t := range learnable {
		tr := p.d.Traits[t]
		if tr.Cost <= 0 || len(tr.Requires) > 0 {
			continue
		}
		if t == "deputy_appoint" && depID == "" {
			continue
		}
		if leaderID != "" {
			if t == "deputy_appoint" || slices.Contains(partnerLearned, t) {
				continue
			}
			wield := false
			for k := range tr.Effects {
				if strings.HasPrefix(k, "wield:") {
					wield = true
				}
			}
			if wield {
				continue
			}
		}
		if depID != "" && t != "deputy_appoint" && slices.Contains(partnerLearned, t) {
			continue
		}
		s := 0.0
		if idx := slices.Index(tones, tr.Tone); idx >= 0 {
			s += g[idx]
		}
		if plan := p.d.Characters[c.Def].Traits; slices.Contains(plan, t) {
			s += g[10] * (1 - 0.15*float64(slices.Index(plan, t)))
		}
		if plan := p.d.Classes[c.Class].Plan; len(plan) > 0 {
			if idx := slices.IndexFunc(plan, func(lt content.LevelTrait) bool { return lt.Trait == t }); idx >= 0 {
				w := g[28] * (1 - 0.5*float64(idx)/float64(len(plan)))
				if tr.Kind == "strategy" {
					w *= 1.5
				}
				s += w
			}
		}
		if s > bestSc {
			best, bestSc = t, s
		}
	}
	if best != "" && p.d.Traits[best].Cost <= c.Points {
		return best
	}
	return ""
}

func (p *metaPlayer) buyTraits(e *core.Engine) {
	for range 8 {
		bought := false
		obs := e.Observe()
		for _, c := range obs.Characters {
			if !p.d.Characters[c.Def].Playable || c.Temp || c.Dead {
				continue
			}
			if t := p.nextTraitFor(e, c); t != "" {
				if _, err := e.Apply(core.Command{Kind: "learn", Actor: c.ID, Trait: t}); err == nil {
					bought = true
				}
			}
		}
		if !bought {
			break
		}
	}
}

func (p *metaPlayer) priorityPromote(e *core.Engine) {
	var seals []string
	for id, it := range p.d.Items {
		if it.Effect == content.ItemPromote {
			seals = append(seals, id)
		}
	}
	sort.Strings(seals)
	for _, cid := range p.cfg.PrioPromo {
		for _, seal := range seals {
			if e.Observe().Inventory[seal] < 1 {
				continue
			}
			classes, err := e.PromotionsAway(seal, cid)
			if err != nil || len(classes) == 0 {
				continue
			}
			best := classes[0]
			if want, ok := p.cfg.PromoClass[cid]; ok && slices.Contains(classes, want) {
				best = want
			} else {
				for _, cl := range classes {
					if slices.Contains(p.d.Classes[cl].AllPool(), "deputy_appoint") {
						best = cl
						break
					}
				}
			}
			if _, err := e.Apply(core.Command{Kind: "item", Target: cid, Item: seal, Option: best}); err == nil {
				if !p.loggedPromo[cid] {
					p.loggedPromo[cid] = true
					p.promoLog = append(p.promoLog, fmt.Sprintf("%s→%s(B%02d)", p.d.Characters[cid].Name, p.d.Classes[best].Name, e.Observe().Stage+1))
				}
			}
		}
	}
}

func (p *metaPlayer) Prepare(e *core.Engine, try int) {
	p.seenOnMap = map[string]bool{}
	p.curRetreats = 0
	p.priorityPromote(e)
	p.RulePlayer.Prepare(e, try)
	p.buyTraits(e)

	for leader, wantDep := range p.cfg.Pairs {
		if wantDep == "" {
			continue
		}
		obs := e.Observe()
		var lc core.Character
		found := false
		for _, c := range obs.Characters {
			if c.ID == leader {
				lc = c
				found = true
				break
			}
		}
		if !found {
			continue
		}
		if lc.Deputy != "" && lc.Deputy != wantDep {
			_, _ = e.Apply(core.Command{Kind: "undeputy", Actor: leader})
		}
		if !e.CanDeputize(leader) {
			continue
		}
		obs = e.Observe()
		for _, c := range obs.Characters {
			if c.ID != leader && c.Deputy == wantDep {
				_, _ = e.Apply(core.Command{Kind: "undeputy", Actor: c.ID})
			}
		}
		obs = e.Observe()
		if slices.Contains(obs.Deployment, wantDep) {
			st := p.d.Stages[obs.Stage]
			if !slices.Contains(st.Required, wantDep) {
				dep := slices.Clone(obs.Deployment)
				dep = slices.DeleteFunc(dep, func(id string) bool { return id == wantDep })
				best, bestLv := "", -1
				for _, c := range obs.Characters {
					if c.Temp || c.Dead || !p.d.Characters[c.Def].Playable {
						continue
					}
					if c.ID == wantDep || slices.Contains(dep, c.ID) || slices.Contains(st.Reserve, c.ID) {
						continue
					}
					if p.deputyOf(c.ID) != "" {
						continue
					}
					if c.Level > bestLv {
						best, bestLv = c.ID, c.Level
					}
				}
				if best != "" {
					dep = append(dep, best)
				}
				_, _ = e.Apply(core.Command{Kind: "deploy", Deployment: dep})
			}
		}
		if e.DeputyCheck(leader, wantDep) == nil {
			if _, err := e.Apply(core.Command{Kind: "deputy", Actor: leader, Target: wantDep}); err == nil {
				key := leader + "+" + wantDep
				if !p.loggedDep[key] {
					p.loggedDep[key] = true
					p.depLog = append(p.depLog, fmt.Sprintf("%s+%s(B%02d)", p.d.Characters[leader].Name, p.d.Characters[wantDep].Name, e.Observe().Stage+1))
				}
			}
		}
	}
}

func (p *metaPlayer) Learn(e *core.Engine) core.Command {
	obs := e.Observe()
	id := obs.Learning[0]
	for _, c := range obs.Characters {
		if c.ID == id {
			if t := p.nextTraitFor(e, c); t != "" {
				st := e.Observe().Stage + 1
				name := p.d.Characters[id].Name
				tname := p.d.Traits[t].Name
				p.learnLog = append(p.learnLog, fmt.Sprintf("B%02d:%s:%s(%s)", st, name, tname, t))
				return core.Command{Kind: "learn", Actor: id, Trait: t}
			}
		}
	}
	return core.Command{Kind: "learn_close", Actor: id}
}

func (p *metaPlayer) Act(e *core.Engine, actor string) core.Command {
	alive := map[string]bool{}
	for _, u := range e.Observe().Units {
		if u.Faction == "player" {
			p.seenOnMap[u.Character] = true
			if u.HP > 0 {
				alive[u.Character] = true
			}
		}
	}
	ret := 0
	for cid := range p.seenOnMap {
		if !alive[cid] {
			ret++
		}
	}
	p.curRetreats = ret
	return p.RulePlayer.Act(e, actor)
}

func ctrlGenome() autoplay.Genome {
	g := autoplay.DefaultGenome()
	g[10] = 0
	g[28] = 0
	g[12] = 999
	g[21] = 999
	return g
}

type stageRes struct {
	sr       autoplay.StageReport
	retreats int
}

type seedTrace struct {
	snaps    []core.State
	stages   []stageRes
	promoLog []string
	depLog   []string
	learnLog []string
}

type seedMetric struct {
	score    float64
	ret      int
	midRet   int
	lastRet  int
	retreats int
	subs     int
	avgLv    float64
	cleared  bool
}

type evalResult struct {
	nSeeds     int
	cleared    int
	trimScore  float64
	trimRet    float64
	trimMid    float64
	trimLast   float64
	trimSubs   float64
	trimAvgLv  float64
	allRets    []int
	stageAvg   map[string]float64
}

func scoreSeed(sts []stageRes, wantStages int) seedMetric {
	var m seedMetric
	stuck := false
	for i, r := range sts {
		t := r.sr.Tries - 1
		if !r.sr.Won {
			stuck = true
			t += 20
		}
		m.ret += t
		m.retreats += r.retreats
		m.subs += r.sr.Subs
		if r.sr.Stage == "B15" || r.sr.Stage == "B16" {
			m.midRet += t
		}
		if i == len(sts)-1 {
			m.lastRet = t
		}
	}
	m.cleared = !stuck && (wantStages == 0 || len(sts) >= wantStages)
	if len(sts) > 0 {
		sum, cnt := 0, 0
		for _, lv := range sts[len(sts)-1].sr.Levels {
			sum += lv
			cnt++
		}
		if cnt > 0 {
			m.avgLv = float64(sum) / float64(cnt)
		}
	}
	base := 0.0
	if m.cleared {
		base = 1000.0
	}
	m.score = base - 20.0*float64(m.ret) + 5.0*float64(m.subs) + 2.0*m.avgLv - 8.0*float64(m.retreats)
	return m
}

func summarizeTrim(all [][]stageRes, wantStages int) evalResult {
	n := len(all)
	ms := make([]seedMetric, n)
	res := evalResult{nSeeds: n, allRets: make([]int, n), stageAvg: map[string]float64{}}
	for i, sts := range all {
		ms[i] = scoreSeed(sts, wantStages)
		res.allRets[i] = ms[i].ret
		if ms[i].cleared {
			res.cleared++
		}
		for _, r := range sts {
			t := r.sr.Tries - 1
			if !r.sr.Won {
				t += 20
			}
			res.stageAvg[r.sr.Stage] += float64(t) / float64(n)
		}
	}
	sorted := slices.Clone(ms)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].score < sorted[j].score })
	mid := sorted
	if len(sorted) >= 5 {
		mid = sorted[1 : len(sorted)-1] // drop lowest 1 and highest 1
	}
	for _, m := range mid {
		res.trimScore += m.score
		res.trimRet += float64(m.ret)
		res.trimMid += float64(m.midRet)
		res.trimLast += float64(m.lastRet)
		res.trimSubs += float64(m.subs)
		res.trimAvgLv += m.avgLv
	}
	k := float64(len(mid))
	res.trimScore /= k
	res.trimRet /= k
	res.trimMid /= k
	res.trimLast /= k
	res.trimSubs /= k
	res.trimAvgLv /= k
	return res
}

func branchIdxForProposal(tr seedTrace, p Proposal) int {
	minK := len(tr.snaps) - 1
	if minK < 0 {
		return 0
	}
	if len(p.PrioPromo) > 0 || len(p.PromoClass) > 0 || len(p.SetPairs) > 0 || len(p.SwapPairs) > 0 {
		for k, sn := range tr.snaps {
			for _, c := range sn.Characters {
				if c.Level >= 19 {
					if k > 0 {
						minK = min(minK, k-1)
					} else {
						minK = 0
					}
					break
				}
			}
		}
	}
	for cid := range p.SetTraits {
		found := false
		for k, sn := range tr.snaps {
			for _, c := range sn.Characters {
				if c.ID == cid {
					if k > 0 {
						minK = min(minK, k-1)
					} else {
						minK = 0
					}
					found = true
					break
				}
			}
			if found {
				break
			}
		}
	}
	return max(0, minK)
}

func bottlenecks(stageAvg map[string]float64, topN int) string {
	type kv struct {
		k string
		v float64
	}
	var list []kv
	for k, v := range stageAvg {
		if v >= 0.4 {
			list = append(list, kv{k, v})
		}
	}
	sort.Slice(list, func(i, j int) bool { return list[i].v > list[j].v })
	if len(list) > topN {
		list = list[:topN]
	}
	var out []string
	for _, x := range list {
		out = append(out, fmt.Sprintf("%s:%.1f", x.k, x.v))
	}
	return strings.Join(out, ", ")
}

func main() {
	dataDir := flag.String("data", "assets/data", "path to game data directory")
	stages := flag.Int("stages", 21, "number of stages to simulate (0 = all)")
	route := flag.String("route", "romance", "campaign route (romance or virtual)")
	diff := flag.String("diff", "hard", "difficulty (normal or hard)")
	tries := flag.Int("tries", 20, "max tries per stage")
	seeds := flag.Int("seeds", 10, "total seeds for full evaluation (trimmed mean drops min/max when >=5)")
	screen := flag.Int("screen", 4, "early-stopping screening seed count (0 disables early cut)")
	cutMargin := flag.Float64("cut", 25.0, "score margin below baseline on screening seeds to early-cut")
	basePath := flag.String("base", "", "path to base Config JSON")
	batchPath := flag.String("batch", "", "path to Proposal[] JSON (optional; if omitted only evaluates base)")
	outPath := flag.String("out", "", "path to write updated best Config JSON")
	combine := flag.Bool("combine", true, "auto-test combining top 2 improved proposals")
	detailSeed := flag.Int("detail-seed", 0, "print per-stage report and learn log for 1-based seed index")
	traceOut := flag.String("trace-out", "", "write JSONL battle trace for seed 1 (base) to this path")
	traceStage := flag.String("trace-stage", "", "stage ID filter for -trace-out")
	flag.Parse()

	if *basePath == "" {
		fmt.Fprintln(os.Stderr, "error: -base is required")
		os.Exit(1)
	}
	t0 := time.Now()
	d0, err := content.Load(*dataDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "content.Load(%s): %v\n", *dataDir, err)
		os.Exit(1)
	}

	rawBase, err := os.ReadFile(*basePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read base: %v\n", err)
		os.Exit(1)
	}
	var baseCfg Config
	if err := json.Unmarshal(rawBase, &baseCfg); err != nil {
		fmt.Fprintf(os.Stderr, "parse base: %v\n", err)
		os.Exit(1)
	}
	if err := validateConfig(d0, "base", baseCfg); err != nil {
		fmt.Fprintf(os.Stderr, "validation error: %v\n", err)
		os.Exit(1)
	}

	var proposals []Proposal
	if *batchPath != "" {
		rawBatch, err := os.ReadFile(*batchPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "read batch: %v\n", err)
			os.Exit(1)
		}
		if err := json.Unmarshal(rawBatch, &proposals); err != nil {
			fmt.Fprintf(os.Stderr, "parse batch: %v\n", err)
			os.Exit(1)
		}
		for _, p := range proposals {
			cand := applyProposal(baseCfg, p)
			if err := validateConfig(d0, p.ID, cand); err != nil {
				fmt.Fprintf(os.Stderr, "validation error: %v\n", err)
				os.Exit(1)
			}
		}
	}

	sem := make(chan struct{}, runtime.NumCPU())
	runOne := func(cfg Config, seed uint64, startSnap *core.State, startIdx int) seedTrace {
		sem <- struct{}{}
		defer func() { <-sem }()
		d, err := content.Load(*dataDir)
		if err != nil {
			panic(err)
		}
		mp := &metaPlayer{
			RulePlayer:  &autoplay.RulePlayer{Label: "meta", D: d, G: ctrlGenome()},
			d:           d,
			cfg:         cfg,
			seenOnMap:   map[string]bool{},
			loggedPromo: map[string]bool{},
			loggedDep:   map[string]bool{},
		}
		var tr seedTrace
		var stageRetreats []int
		want := 0
		if *stages > 0 {
			want = *stages - startIdx
		}
		opt := autoplay.Options{
			Difficulty: *diff, Route: *route, Seed: seed, Tries: *tries, Resortie: true, Stages: want,
			BeforeBattle: func(e *core.Engine) {
				if len(tr.snaps) > 0 {
					stageRetreats = append(stageRetreats, mp.curRetreats)
				}
				tr.snaps = append(tr.snaps, e.Snapshot())
			},
		}
		if startSnap != nil {
			opt.Start = startSnap
		}
		if *traceOut != "" && seed == 1 && startSnap == nil {
			tf, err := os.Create(*traceOut)
			if err != nil {
				panic(err)
			}
			defer tf.Close()
			opt.Trace = tf
			opt.TraceStage = *traceStage
		}
		rep, err := autoplay.Run(d, mp, opt)
		if err != nil {
			panic(err)
		}
		stageRetreats = append(stageRetreats, mp.curRetreats)
		tr.stages = make([]stageRes, len(rep.Stages))
		for i, sr := range rep.Stages {
			ret := 0
			if i < len(stageRetreats) {
				ret = stageRetreats[i]
			}
			tr.stages[i] = stageRes{sr: sr, retreats: ret}
		}
		tr.promoLog = mp.promoLog
		tr.depLog = mp.depLog
		tr.learnLog = mp.learnLog
		return tr
	}

	// 1. Evaluate base across all seeds (saving snapshots for branching)
	baseTraces := make([]seedTrace, *seeds)
	var wg sync.WaitGroup
	for si := 0; si < *seeds; si++ {
		wg.Add(1)
		go func(si int) {
			defer wg.Done()
			baseTraces[si] = runOne(baseCfg, uint64(si+1), nil, 0)
		}(si)
	}
	wg.Wait()

	baseAll := make([][]stageRes, *seeds)
	for si := 0; si < *seeds; si++ {
		baseAll[si] = baseTraces[si].stages
	}
	baseRes := summarizeTrim(baseAll, *stages)
	baseScreenScore := baseRes.trimScore
	if *screen > 0 && *screen < *seeds {
		baseScreenScore = summarizeTrim(baseAll[:*screen], *stages).trimScore
	}

	fmt.Printf("# `_metaopt` 배치 평가 결과 (`stages=%d`, `seeds=%d`, `screen=%d`, `cut=%.0f`)\n\n", *stages, *seeds, *screen, *cutMargin)
	fmt.Printf("| ID | 설명 | 평가시드 | 완클 | TrimScore | Trim재도전 | B15~16 | 마지막전투 | 부가목표 | 평균Lv | 시드별 재도전 | 판정 |\n")
	fmt.Printf("|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---|---|\n")
	fmt.Printf("| **BASE** | %s | %d | %d/%d | **%.2f** | **%.2f** | %.2f | %.2f | %.2f | %.1f | `%v` | 기준선 |\n",
		baseCfg.Name, *seeds, baseRes.cleared, *seeds, baseRes.trimScore, baseRes.trimRet, baseRes.trimMid, baseRes.trimLast, baseRes.trimSubs, baseRes.trimAvgLv, baseRes.allRets)

	if len(proposals) == 0 {
		fmt.Printf("\n- 기준선 병목: %s\n", bottlenecks(baseRes.stageAvg, 8))
		fmt.Printf("- `s1` 전직: %s | 부관: %s\n", strings.Join(baseTraces[0].promoLog, ", "), strings.Join(baseTraces[0].depLog, ", "))
		fmt.Printf("- 소요 시간: %.1fs\n", time.Since(t0).Seconds())
		return
	}

	// 2. Phase A: Run screening seeds for ALL proposals in parallel across shared worker pool!
	useScreen := *screen > 0 && *screen < *seeds
	nFirst := *seeds
	if useScreen {
		nFirst = *screen
	}
	propStages := make([][][]stageRes, len(proposals))
	propLearns := make([][][]string, len(proposals))
	propCands := make([]Config, len(proposals))
	for pi, p := range proposals {
		propCands[pi] = applyProposal(baseCfg, p)
		propStages[pi] = make([][]stageRes, *seeds)
		propLearns[pi] = make([][]string, *seeds)
	}

	for pi, p := range proposals {
		for si := 0; si < nFirst; si++ {
			wg.Add(1)
			go func(pi, si int, p Proposal) {
				defer wg.Done()
				k := branchIdxForProposal(baseTraces[si], p)
				tr := runOne(propCands[pi], uint64(si+1), &baseTraces[si].snaps[k], k)
				merged := make([]stageRes, 0, len(baseTraces[si].stages))
				merged = append(merged, baseTraces[si].stages[:k]...)
				merged = append(merged, tr.stages...)
				propStages[pi][si] = merged
				propLearns[pi][si] = tr.learnLog
			}(pi, si, p)
		}
	}
	wg.Wait()

	// 3. Phase B: Early cut losers, run remaining seeds for survivors in parallel!
	survived := make([]bool, len(proposals))
	for pi := range proposals {
		if !useScreen {
			survived[pi] = true
			continue
		}
		sc := summarizeTrim(propStages[pi][:nFirst], *stages).trimScore
		if sc >= baseScreenScore-*cutMargin {
			survived[pi] = true
			for si := nFirst; si < *seeds; si++ {
				wg.Add(1)
				go func(pi, si int, p Proposal) {
					defer wg.Done()
					k := branchIdxForProposal(baseTraces[si], p)
					tr := runOne(propCands[pi], uint64(si+1), &baseTraces[si].snaps[k], k)
					merged := make([]stageRes, 0, len(baseTraces[si].stages))
					merged = append(merged, baseTraces[si].stages[:k]...)
					merged = append(merged, tr.stages...)
					propStages[pi][si] = merged
					propLearns[pi][si] = tr.learnLog
				}(pi, si, proposals[pi])
			}
		}
	}
	wg.Wait()

	// 4. Print results & find improved proposals
	type winItem struct {
		idx int
		res evalResult
	}
	var winners []winItem
	for pi, p := range proposals {
		if !survived[pi] {
			r := summarizeTrim(propStages[pi][:nFirst], *stages)
			fmt.Printf("| %s | %s | %d(컷) | %d/%d | %.2f | %.2f | %.2f | %.2f | %.2f | %.1f | `%v` | ✂️ 조기컷 |\n",
				p.ID, p.Desc, nFirst, r.cleared, nFirst, r.trimScore, r.trimRet, r.trimMid, r.trimLast, r.trimSubs, r.trimAvgLv, r.allRets)
			continue
		}
		r := summarizeTrim(propStages[pi], *stages)
		verdict := "❌ 기각"
		if r.trimScore > baseRes.trimScore+1e-6 {
			verdict = fmt.Sprintf("✅ 개선 (%+.2f)", r.trimScore-baseRes.trimScore)
			winners = append(winners, winItem{pi, r})
		}
		fmt.Printf("| %s | %s | %d | %d/%d | **%.2f** | **%.2f** | %.2f | %.2f | %.2f | %.1f | `%v` | %s |\n",
			p.ID, p.Desc, *seeds, r.cleared, *seeds, r.trimScore, r.trimRet, r.trimMid, r.trimLast, r.trimSubs, r.trimAvgLv, r.allRets, verdict)
	}

	bestCfg := baseCfg
	bestRes := baseRes
	bestLabel := "BASE (유지)"

	sort.Slice(winners, func(i, j int) bool { return winners[i].res.trimScore > winners[j].res.trimScore })
	if len(winners) > 0 {
		top := winners[0]
		bestCfg = propCands[top.idx]
		bestCfg.Name = proposals[top.idx].ID + ": " + proposals[top.idx].Desc
		bestRes = top.res
		bestLabel = proposals[top.idx].ID
	}

	// 5. Auto-combine top 2 winners if enabled!
	if *combine && len(winners) >= 2 {
		p1, p2 := proposals[winners[0].idx], proposals[winners[1].idx]
		combCfg := applyProposal(applyProposal(baseCfg, p1), p2)
		combCfg.Name = p1.ID + "+" + p2.ID
		combAll := make([][]stageRes, *seeds)
		for si := 0; si < *seeds; si++ {
			wg.Add(1)
			go func(si int) {
				defer wg.Done()
				k := min(branchIdxForProposal(baseTraces[si], p1), branchIdxForProposal(baseTraces[si], p2))
				tr := runOne(combCfg, uint64(si+1), &baseTraces[si].snaps[k], k)
				merged := make([]stageRes, 0, len(baseTraces[si].stages))
				merged = append(merged, baseTraces[si].stages[:k]...)
				merged = append(merged, tr.stages...)
				combAll[si] = merged
			}(si)
		}
		wg.Wait()
		combRes := summarizeTrim(combAll, *stages)
		verdict := "❌ 단독 우위"
		if combRes.trimScore > bestRes.trimScore+1e-6 {
			verdict = fmt.Sprintf("🏆 **결합 채택 (%+.2f)**", combRes.trimScore-baseRes.trimScore)
			bestCfg = combCfg
			bestRes = combRes
			bestLabel = combCfg.Name
		}
		fmt.Printf("| **COMB** | %s + %s | %d | %d/%d | **%.2f** | **%.2f** | %.2f | %.2f | %.2f | %.1f | `%v` | %s |\n",
			p1.ID, p2.ID, *seeds, combRes.cleared, *seeds, combRes.trimScore, combRes.trimRet, combRes.trimMid, combRes.trimLast, combRes.trimSubs, combRes.trimAvgLv, combRes.allRets, verdict)
	}

	fmt.Printf("\n### 라운드 결론\n")
	fmt.Printf("- **채택**: `%s` | TrimScore **`%.2f`** (기준선 대비 `%+.2f`) | Trim재도전 **`%.2f`** | 병목: %s\n",
		bestLabel, bestRes.trimScore, bestRes.trimScore-baseRes.trimScore, bestRes.trimRet, bottlenecks(bestRes.stageAvg, 8))
	if *outPath != "" {
		b, _ := json.MarshalIndent(bestCfg, "", "  ")
		if err := os.WriteFile(*outPath, b, 0644); err != nil {
			fmt.Fprintf(os.Stderr, "write out: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("- 저장됨: `%s`\n", *outPath)
	}
	fmt.Printf("- 소요 시간: **%.1f초**\n", time.Since(t0).Seconds())
	if *detailSeed >= 1 && *detailSeed <= *seeds {
		si := *detailSeed - 1
		printDetail := func(label string, sts []stageRes, learn []string) {
			fmt.Printf("\n### 상세 로그 (`%s`, seed=%d)\n", label, *detailSeed)
			fmt.Printf("| Stage | Tries | Won | Retreats | Subs | AvgLv |\n|---|---:|---:|---:|---:|---:|\n")
			for _, st := range sts {
				sum, cnt := 0, 0
				for _, lv := range st.sr.Levels {
					sum += lv
					cnt++
				}
				avg := 0.0
				if cnt > 0 {
					avg = float64(sum) / float64(cnt)
				}
				fmt.Printf("| %s | %d | %v | %d | %d | %.1f |\n",
					st.sr.Stage, st.sr.Tries, st.sr.Won, st.retreats, st.sr.Subs, avg)
			}
			if len(learn) > 0 {
				fmt.Printf("- 학습 로그: %s\n", strings.Join(learn, ", "))
			}
		}
		printDetail("BASE", baseTraces[si].stages, baseTraces[si].learnLog)
		for pi, p := range proposals {
			if survived[pi] {
				printDetail(p.ID, propStages[pi][si], propLearns[pi][si])
			}
		}
	}
}
