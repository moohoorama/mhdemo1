package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"srpg/internal/ai"
	"srpg/internal/autoplay"
	"srpg/internal/content"
	"srpg/internal/core"
)

type Config struct {
	Name       string              `json:"name,omitempty"`
	PrioPromo  []string            `json:"prio_promo,omitempty"`
	PromoClass map[string]string   `json:"promo_class,omitempty"`
	Pairs      map[string]string   `json:"pairs,omitempty"`
	TraitPlan  map[string][]string `json:"trait_plan,omitempty"`
	SavePlan   bool                `json:"save_plan,omitempty"`
}

type metaPlayer struct {
	*autoplay.RulePlayer
	d   *content.Data
	cfg Config
}

func (p *metaPlayer) nextTraitFor(e *core.Engine, c core.Character) string {
	learnable := e.Learnable(c.ID)
	if len(learnable) == 0 {
		return ""
	}
	plan := p.cfg.TraitPlan[c.ID]
	if len(plan) > 0 {
		for _, want := range plan {
			if slices.Contains(c.Learned, want) {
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
	tones := []string{"attack", "guard", "craft", "buff", "debuff", "heal", "move"}
	g := p.G
	best, bestSc := "", -1.0
	for _, t := range learnable {
		tr := p.d.Traits[t]
		if tr.Cost <= 0 || len(tr.Requires) > 0 {
			continue
		}
		s := 0.0
		if idx := slices.Index(tones, tr.Tone); idx >= 0 {
			s += g[idx]
		}
		if defPlan := p.d.Characters[c.Def].Traits; slices.Contains(defPlan, t) {
			s += g[10] * (1 - 0.15*float64(slices.Index(defPlan, t)))
		}
		if clsPlan := p.d.Classes[c.Class].Plan; len(clsPlan) > 0 {
			if idx := slices.IndexFunc(clsPlan, func(lt content.LevelTrait) bool { return lt.Trait == t }); idx >= 0 {
				w := g[28] * (1 - 0.5*float64(idx)/float64(len(clsPlan)))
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

func (p *metaPlayer) Prepare(e *core.Engine, try int) {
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
			_, _ = e.Apply(core.Command{Kind: "item", Target: cid, Item: seal, Option: best})
		}
	}
	p.RulePlayer.Prepare(e, try)
	for range 8 {
		bought := false
		for _, c := range e.Observe().Characters {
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
		for _, c := range e.Observe().Characters {
			if c.ID != leader && c.Deputy == wantDep {
				_, _ = e.Apply(core.Command{Kind: "undeputy", Actor: c.ID})
			}
		}
		if e.DeputyCheck(leader, wantDep) == nil {
			_, _ = e.Apply(core.Command{Kind: "deputy", Actor: leader, Target: wantDep})
		}
	}
}

func (p *metaPlayer) Learn(e *core.Engine) core.Command {
	obs := e.Observe()
	id := obs.Learning[0]
	for _, c := range obs.Characters {
		if c.ID == id {
			if t := p.nextTraitFor(e, c); t != "" {
				return core.Command{Kind: "learn", Actor: id, Trait: t}
			}
		}
	}
	return core.Command{Kind: "learn_close", Actor: id}
}

func baseGenome() autoplay.Genome {
	g := autoplay.DefaultGenome()
	g[10] = 0
	g[28] = 0
	g[12] = 999
	g[21] = 999
	return g
}

type snapItem struct {
	stageID   string
	turnLimit int
	seed      uint64
	snap      core.State
}

func collectSnapshots(d *content.Data, cfg Config, targetSet map[string]bool, seeds []uint64, route, diff string) []snapItem {
	var snaps []snapItem
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, runtime.NumCPU())
	for _, seed := range seeds {
		wg.Add(1)
		go func(seed uint64) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			mp := &metaPlayer{
				RulePlayer: &autoplay.RulePlayer{Label: "snap", D: d, G: baseGenome()},
				d:          d,
				cfg:        cfg,
			}
			_, err := autoplay.Run(d, mp, autoplay.Options{
				Difficulty: diff, Route: route, Seed: seed, Tries: 20, Resortie: true,
				BeforeBattle: func(e *core.Engine) {
					obs := e.Observe()
					if obs.Stage < len(d.Stages) {
						st := d.Stages[obs.Stage]
						if targetSet[st.ID] {
							mu.Lock()
							snaps = append(snaps, snapItem{stageID: st.ID, turnLimit: st.TurnLimit, seed: seed, snap: e.Snapshot()})
							mu.Unlock()
						}
					}
				},
			})
			if err != nil {
				panic(err)
			}
		}(seed)
	}
	wg.Wait()
	return snaps
}

func evalFlatBatch(d *content.Data, cfg Config, nets []*ai.ContextWeightNet, snaps []snapItem, route, diff string, maxTries int) []float64 {
	nPop := len(nets)
	nSnap := len(snaps)
	total := nPop * nSnap
	scores := make([]float64, total)

	workers := runtime.NumCPU()
	jobs := make(chan int, total)
	for j := range total {
		jobs <- j
	}
	close(jobs)

	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				pi := j / nSnap
				si := j % nSnap
				sn := snaps[si]
				mp := &metaPlayer{
					RulePlayer: &autoplay.RulePlayer{Label: "deep", D: d, G: baseGenome(), WeightNet: nets[pi]},
					d:          d,
					cfg:        cfg,
				}
				sc := sn.snap
				rep, err := autoplay.Run(d, mp, autoplay.Options{
					Difficulty: diff, Route: route, Seed: sn.seed, Start: &sc, Stages: 1, Tries: maxTries, Resortie: true,
				})
				if err != nil || len(rep.Stages) == 0 {
					scores[j] = -250
					continue
				}
				sr := rep.Stages[0]
				if !sr.Won {
					scores[j] = -100 - 20*float64(sr.Tries)
					continue
				}
				limit := max(20, sn.turnLimit)
				turnBonus := 15.0 * max(0, 1.0-float64(sr.Rounds)/float64(limit))
				scores[j] = 100.0 + 8.0*float64(sr.Subs) + turnBonus - 20.0*float64(sr.Tries-1)
			}
		}()
	}
	wg.Wait()

	fits := make([]float64, nPop)
	for pi := range nPop {
		sum := 0.0
		base := pi * nSnap
		for si := range nSnap {
			sum += scores[base+si]
		}
		fits[pi] = sum / float64(max(1, nSnap))
	}
	return fits
}

func trim8Score(scores []float64) float64 {
	s := slices.Clone(scores)
	sort.Float64s(s)
	if len(s) >= 5 {
		s = s[1 : len(s)-1]
	}
	sum := 0.0
	for _, v := range s {
		sum += v
	}
	return sum / float64(max(1, len(s)))
}

type campaignSummary struct {
	trimScore  float64
	trimRet    float64
	cleared    int
	allRets    []int
	stageAvg   map[string]float64
	subsAvg    float64
}

func evalFullCampaign(d *content.Data, cfg Config, net *ai.ContextWeightNet, route, diff string, seeds []uint64) campaignSummary {
	n := len(seeds)
	scores := make([]float64, n)
	rets := make([]int, n)
	subsArr := make([]int, n)
	stagePerSeed := make([]map[string]int, n)
	cleared := make([]bool, n)

	var wg sync.WaitGroup
	sem := make(chan struct{}, runtime.NumCPU())
	for si, seed := range seeds {
		wg.Add(1)
		go func(si int, seed uint64) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			mp := &metaPlayer{
				RulePlayer: &autoplay.RulePlayer{Label: "eval", D: d, G: baseGenome(), WeightNet: net},
				d:          d,
				cfg:        cfg,
			}
			rep, err := autoplay.Run(d, mp, autoplay.Options{
				Difficulty: diff, Route: route, Seed: seed, Tries: 20, Resortie: true,
			})
			if err != nil {
				panic(err)
			}
			stMap := map[string]int{}
			ret, subs := 0, 0
			won := true
			for _, sr := range rep.Stages {
				t := sr.Tries - 1
				if !sr.Won {
					won = false
					t += 20
				}
				ret += t
				subs += sr.Subs
				stMap[sr.Stage] = t
			}
			avgLv := 0.0
			if len(rep.Stages) > 0 {
				last := rep.Stages[len(rep.Stages)-1]
				for _, lv := range last.Levels {
					avgLv += float64(lv)
				}
				if len(last.Levels) > 0 {
					avgLv /= float64(len(last.Levels))
				}
			}
			sc := 0.0
			if won {
				sc += 1000
				cleared[si] = true
			}
			sc += -20*float64(ret) + 5*float64(subs) + 2*avgLv
			scores[si] = sc
			rets[si] = ret
			subsArr[si] = subs
			stagePerSeed[si] = stMap
		}(si, seed)
	}
	wg.Wait()

	clrCnt := 0
	for _, c := range cleared {
		if c {
			clrCnt++
		}
	}
	sRets := slices.Clone(rets)
	sort.Ints(sRets)
	if len(sRets) >= 5 {
		sRets = sRets[1 : len(sRets)-1]
	}
	retAvg := 0.0
	for _, r := range sRets {
		retAvg += float64(r)
	}
	retAvg /= float64(max(1, len(sRets)))

	subsSum := 0.0
	for _, s := range subsArr {
		subsSum += float64(s)
	}
	stageAvg := map[string]float64{}
	for _, m := range stagePerSeed {
		for k, v := range m {
			stageAvg[k] += float64(v) / float64(n)
		}
	}
	return campaignSummary{
		trimScore: trim8Score(scores),
		trimRet:   retAvg,
		cleared:   clrCnt,
		allRets:   rets,
		stageAvg:  stageAvg,
		subsAvg:   subsSum / float64(n),
	}
}

func main() {
	mode := flag.String("mode", "stage", "training mode: stage | campaign | rush | enemy | enemy-eval | basic")
	dataDir := flag.String("data", "assets/data", "data dir")
	cfgPath := flag.String("cfg", "", "path to best.json (basic mode)")
	allyNetPath := flag.String("ally-net", "docs/tools-ai-deep-weights.json", "enemy/rush mode: ally ContextWeightNet JSON")
	deepCalPath := flag.String("deep-cal", "", "stage/rush mode: optional calibration report JSON")
	outPath := flag.String("out", "", "path to save best weight net JSON")
	targetsFlag := flag.String("targets", "B06,B09,B10,B12,B15,B16,B19,B21,B22,B31R", "target stages")
	popSize := flag.Int("pop", 12, "CEM population")
	eliteSize := flag.Int("elite", 4, "CEM elite")
	gens := flag.Int("gens", 8, "CEM generations")
	route := flag.String("route", "romance", "route")
	diff := flag.String("diff", "hard", "difficulty")
	netsFlag := flag.String("nets", "", "enemy-eval mode: label=path list of EnemyWeightNet JSON to compare")
	seedsFlag := flag.String("seeds", "301,302,303,304", "enemy-eval mode: battle seeds")
	flag.Parse()

	d, err := content.Load(*dataDir)
	if err != nil {
		panic(err)
	}
	if *mode == "stage" {
		runStageDeepMode(d, *deepCalPath, *outPath, *targetsFlag, *popSize, *eliteSize, *gens, *route, *diff)
		return
	}
	if *mode == "campaign" {
		runCampaignMode(d, *outPath, *targetsFlag, *popSize, *eliteSize, *gens, *route, *diff)
		return
	}
	if *mode == "enemy" {
		runEnemyMode(d, *allyNetPath, *outPath, *targetsFlag, *popSize, *eliteSize, *gens, *route)
		return
	}
	if *mode == "enemy-eval" {
		runEnemyEvalMode(d, *allyNetPath, *netsFlag, *targetsFlag, *seedsFlag, *route)
		return
	}
	if *mode == "rush" {
		runRushMode(d, *allyNetPath, *deepCalPath, *outPath, *targetsFlag, *popSize, *eliteSize, *gens, *route, *diff)
		return
	}

	raw, err := os.ReadFile(*cfgPath)
	if err != nil {
		panic(err)
	}
	var cfg Config
	if err := json.Unmarshal(raw, &cfg); err != nil {
		panic(err)
	}
	targetSet := map[string]bool{}
	for _, s := range strings.Split(*targetsFlag, ",") {
		if t := strings.TrimSpace(s); t != "" {
			targetSet[t] = true
		}
	}

	t0 := time.Now()
	trainSeeds := []uint64{1, 2, 3, 4}
	valSeeds := []uint64{101, 102, 103, 104}
	fmt.Printf("1. Collecting disjoint snapshots: Train=%v, Val=%v (%d stages)...\n", trainSeeds, valSeeds, len(targetSet))
	trainSnaps := collectSnapshots(d, cfg, targetSet, trainSeeds, *route, *diff)
	valSnaps := collectSnapshots(d, cfg, targetSet, valSeeds, *route, *diff)
	fmt.Printf("   Train=%d snaps, Val=%d snaps (%.1fs)\n", len(trainSnaps), len(valSnaps), time.Since(t0).Seconds())

	dim := ai.ContextParamCount
	mean := make([]float64, dim) // zero-init => DefaultWeights()
	sigma := make([]float64, dim)
	for i := range sigma {
		sigma[i] = 0.08
	}

	rng := rand.New(rand.NewPCG(2026, 1210))
	bestValFit := math.Inf(-1)
	bestParams := slices.Clone(mean)

	baseVal := evalFlatBatch(d, cfg, []*ai.ContextWeightNet{ai.NewZeroContextWeightNet()}, valSnaps, *route, *diff, 6)[0]
	bestValFit = baseVal
	fmt.Printf("   Baseline Val Fit = %.2f\n", baseVal)

	fmt.Printf("\n2. Running Disjoint CEM Evolution (Pop=%d, Elite=%d, Gens=%d, Params=%d)...\n", *popSize, *eliteSize, *gens, dim)
	for gen := 0; gen < *gens; gen++ {
		gt0 := time.Now()
		popParams := make([][]float64, *popSize)
		nets := make([]*ai.ContextWeightNet, *popSize)
		popParams[0] = slices.Clone(mean)
		nets[0] = ai.ContextWeightNetFromParams(popParams[0])
		for k := 1; k < *popSize; k++ {
			p := make([]float64, dim)
			for i := range dim {
				p[i] = mean[i] + sigma[i]*rng.NormFloat64()
			}
			popParams[k] = p
			nets[k] = ai.ContextWeightNetFromParams(p)
		}

		fits := evalFlatBatch(d, cfg, nets, trainSnaps, *route, *diff, 6)
		order := make([]int, *popSize)
		for i := range order {
			order[i] = i
		}
		sort.Slice(order, func(i, j int) bool { return fits[order[i]] > fits[order[j]] })

		// Validate top-2 on disjoint Val snapshots
		valFits := evalFlatBatch(d, cfg, []*ai.ContextWeightNet{nets[order[0]], nets[order[1]]}, valSnaps, *route, *diff, 6)
		topVal := valFits[0]
		topIdx := order[0]
		if valFits[1] > topVal {
			topVal = valFits[1]
			topIdx = order[1]
		}
		mark := ""
		if topVal > bestValFit {
			bestValFit = topVal
			bestParams = slices.Clone(popParams[topIdx])
			mark = " ★NEW_BEST_VAL"
		}

		nextMean := make([]float64, dim)
		for _, idx := range order[:*eliteSize] {
			for i := range dim {
				nextMean[i] += popParams[idx][i] / float64(*eliteSize)
			}
		}
		for i := range dim {
			v := 0.0
			for _, idx := range order[:*eliteSize] {
				diff := popParams[idx][i] - nextMean[i]
				v += diff * diff / float64(*eliteSize)
			}
			sigma[i] = max(0.015, 0.85*math.Sqrt(v))
		}
		mean = nextMean
		avg := 0.0
		for _, f := range fits {
			avg += f / float64(*popSize)
		}
		fmt.Printf("   Gen %02d: TrainBest=%.2f Mean=%.2f | Val=%.2f (BestVal=%.2f)%s (%.1fs)\n",
			gen+1, fits[order[0]], avg, topVal, bestValFit, mark, time.Since(gt0).Seconds())
	}

	bestNet := ai.ContextWeightNetFromParams(bestParams)
	if *outPath != "" {
		b, _ := json.MarshalIndent(bestNet, "", "  ")
		_ = os.WriteFile(*outPath, b, 0644)
		fmt.Printf("\nSaved best ContextWeightNet to %s\n", *outPath)
	}

	oodSeeds := []uint64{201, 202, 203, 204, 205, 206, 207, 208, 209, 210}
	fmt.Printf("\n3. Full 34-Stage OOD Regression Gate (Seeds=%v)...\n", oodSeeds)
	baseOOD := evalFullCampaign(d, cfg, nil, *route, *diff, oodSeeds)
	deepOOD := evalFullCampaign(d, cfg, bestNet, *route, *diff, oodSeeds)

	fmt.Printf("| 구분 | 완클 | Trim8Score | Trim8재도전 | 평균부가목표 | 시드별 재도전 |\n|---|---:|---:|---:|---:|---|\n")
	fmt.Printf("| **BASE** | %d/%d | **%.2f** | **%.2f** | %.2f | `%v` |\n",
		baseOOD.cleared, len(oodSeeds), baseOOD.trimScore, baseOOD.trimRet, baseOOD.subsAvg, baseOOD.allRets)
	fmt.Printf("| **DEEP** | %d/%d | **%.2f** (%+.2f) | **%.2f** (%+.2f) | %.2f | `%v` |\n",
		deepOOD.cleared, len(oodSeeds), deepOOD.trimScore, deepOOD.trimScore-baseOOD.trimScore,
		deepOOD.trimRet, deepOOD.trimRet-baseOOD.trimRet, deepOOD.subsAvg, deepOOD.allRets)

	fmt.Printf("\n### 타겟 10개 vs 비타겟 24개 스테이지 평균 재도전 변화 (OOD 10시드)\n")
	nonTargetWorst := 0.0
	nonTargetWorstID := ""
	for k, dv := range deepOOD.stageAvg {
		if !targetSet[k] {
			diffVal := dv - baseOOD.stageAvg[k]
			if diffVal > nonTargetWorst {
				nonTargetWorst = diffVal
				nonTargetWorstID = k
			}
		}
	}
	fmt.Printf("- 비타겟 최악 퇴행: `%s` (%+.2f)\n", nonTargetWorstID, nonTargetWorst)
	fmt.Printf("| Stage | BASE | DEEP | 변화 |\n|---|---:|---:|---:|\n")
	for _, s := range strings.Split(*targetsFlag, ",") {
		s = strings.TrimSpace(s)
		if s != "" {
			fmt.Printf("| %s | %.2f | %.2f | %+.2f |\n", s, baseOOD.stageAvg[s], deepOOD.stageAvg[s], deepOOD.stageAvg[s]-baseOOD.stageAvg[s])
		}
	}
	fmt.Printf("\n총 소요 시간: %.1fs\n", time.Since(t0).Seconds())
}
