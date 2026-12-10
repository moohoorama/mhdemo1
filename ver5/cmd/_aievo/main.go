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

type SavedWeights struct {
	N       float64    `json:"n"`
	M       float64    `json:"m"`
	W       float64    `json:"w"`
	XP      float64    `json:"xp"`
	Weights ai.Weights `json:"weights"`
}

type metaPlayer struct {
	*autoplay.RulePlayer
	d   *content.Data
	cfg Config
}

func (p *metaPlayer) canLearn(c core.Character, t string) bool {
	if slices.Contains(c.Learned, t) {
		return false
	}
	cl := p.d.Classes[c.Class]
	def := p.d.Characters[c.ID]
	if !slices.Contains(cl.Pool, t) && !slices.Contains(def.Learn, t) {
		return false
	}
	for _, req := range p.d.Traits[t].Requires {
		if !slices.Contains(c.Learned, req) {
			return false
		}
	}
	return true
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

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func decodeVec(vec []float64) (autoplay.Genome, ai.Weights) {
	g := baseGenome()
	if len(vec) >= 4 {
		g[22] = clamp(vec[0], 0.1, 2.0) // N
		g[23] = clamp(vec[1], 0.1, 4.0) // M
		g[24] = clamp(vec[2], 0.2, 3.0) // W
		g[25] = clamp(vec[3], 0.0, 2.0) // XP
	}
	w := ai.DefaultWeights()
	if len(vec) >= 24 {
		w = ai.WeightsFromSlice(vec[4:24])
	}
	return g, w
}

func encodeVec(g autoplay.Genome, w ai.Weights) []float64 {
	out := []float64{g[22], g[23], g[24], g[25]}
	return append(out, w.ToSlice()...)
}

type snapItem struct {
	stageID string
	seed    uint64
	snap    core.State
}

func trim8Score(scores []float64) float64 {
	if len(scores) == 0 {
		return 0
	}
	s := slices.Clone(scores)
	sort.Float64s(s)
	if len(s) >= 5 {
		s = s[1 : len(s)-1]
	}
	sum := 0.0
	for _, v := range s {
		sum += v
	}
	return sum / float64(len(s))
}

func evalFullCampaign(d *content.Data, cfg Config, g autoplay.Genome, w *ai.Weights, route, diff string, seeds int) (float64, float64, int, []int, map[string]float64) {
	scores := make([]float64, seeds)
	rets := make([]int, seeds)
	stageSum := map[string]float64{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, runtime.NumCPU())
	cleared := 0
	for si := 0; si < seeds; si++ {
		wg.Add(1)
		go func(si int) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			mp := &metaPlayer{
				RulePlayer: &autoplay.RulePlayer{Label: "aievo", D: d, G: g, Weights: w},
				d:          d,
				cfg:        cfg,
			}
			rep, err := autoplay.Run(d, mp, autoplay.Options{
				Difficulty: diff, Route: route, Seed: uint64(si + 1), Tries: 20, Resortie: true,
			})
			if err != nil {
				panic(err)
			}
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
				mu.Lock()
				stageSum[sr.Stage] += float64(t) / float64(seeds)
				mu.Unlock()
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
				mu.Lock()
				cleared++
				mu.Unlock()
			}
			sc += -20*float64(ret) + 5*float64(subs) + 2*avgLv
			scores[si] = sc
			rets[si] = ret
		}(si)
	}
	wg.Wait()
	sRets := slices.Clone(rets)
	sort.Ints(sRets)
	if len(sRets) >= 5 {
		sRets = sRets[1 : len(sRets)-1]
	}
	retAvg := 0.0
	for _, r := range sRets {
		retAvg += float64(r)
	}
	retAvg /= float64(len(sRets))
	return trim8Score(scores), retAvg, cleared, rets, stageSum
}

func main() {
	dataDir := flag.String("data", "assets/data", "data dir")
	cfgPath := flag.String("cfg", "", "path to best.json (fixed traits/pairs)")
	outPath := flag.String("out", "", "path to save best weights JSON")
	targetsFlag := flag.String("targets", "B06,B09,B10,B12,B15,B16,B19,B21,B22,B31R", "comma-separated target stages")
	evoSeeds := flag.Int("evo-seeds", 5, "seeds for snapshot evolution")
	popSize := flag.Int("pop", 16, "CEM population size")
	eliteSize := flag.Int("elite", 4, "CEM elite size")
	gens := flag.Int("gens", 10, "CEM generations")
	fullSeeds := flag.Int("full-seeds", 10, "seeds for full campaign regression check")
	route := flag.String("route", "romance", "route")
	diff := flag.String("diff", "hard", "difficulty")
	flag.Parse()

	if *cfgPath == "" {
		fmt.Fprintln(os.Stderr, "-cfg is required")
		os.Exit(1)
	}
	raw, err := os.ReadFile(*cfgPath)
	if err != nil {
		panic(err)
	}
	var cfg Config
	if err := json.Unmarshal(raw, &cfg); err != nil {
		panic(err)
	}
	d, err := content.Load(*dataDir)
	if err != nil {
		panic(err)
	}
	targetSet := map[string]bool{}
	for _, s := range strings.Split(*targetsFlag, ",") {
		if t := strings.TrimSpace(s); t != "" {
			targetSet[t] = true
		}
	}

	t0 := time.Now()
	fmt.Printf("1. Collecting snapshots for %d target stages across %d seeds...\n", len(targetSet), *evoSeeds)
	var snaps []snapItem
	var snapMu sync.Mutex
	var wg sync.WaitGroup
	for si := 0; si < *evoSeeds; si++ {
		wg.Add(1)
		go func(si int) {
			defer wg.Done()
			mp := &metaPlayer{
				RulePlayer: &autoplay.RulePlayer{Label: "snap", D: d, G: baseGenome()},
				d:          d,
				cfg:        cfg,
			}
			_, err := autoplay.Run(d, mp, autoplay.Options{
				Difficulty: *diff, Route: *route, Seed: uint64(si + 1), Tries: 20, Resortie: true,
				BeforeBattle: func(e *core.Engine) {
					obs := e.Observe()
					if obs.Stage < len(d.Stages) {
						sid := d.Stages[obs.Stage].ID
						if targetSet[sid] {
							snapMu.Lock()
							snaps = append(snaps, snapItem{stageID: sid, seed: uint64(si + 1), snap: e.Snapshot()})
							snapMu.Unlock()
						}
					}
				},
			})
			if err != nil {
				panic(err)
			}
		}(si)
	}
	wg.Wait()
	fmt.Printf("   Collected %d snapshots in %.1fs\n", len(snaps), time.Since(t0).Seconds())

	mean := encodeVec(baseGenome(), ai.DefaultWeights())
	dim := len(mean)
	sigma := make([]float64, dim)
	for i := range sigma {
		sigma[i] = 0.15 * max(0.1, math.Abs(mean[i]))
	}
	bestVec := slices.Clone(mean)
	bestFit := math.Inf(-1)

	rng := rand.New(rand.NewPCG(42, 99))
	sem := make(chan struct{}, runtime.NumCPU())

	evalCandidate := func(vec []float64) float64 {
		g, w := decodeVec(vec)
		scores := make([]float64, len(snaps))
		var cwg sync.WaitGroup
		for idx, sn := range snaps {
			cwg.Add(1)
			go func(idx int, sn snapItem) {
				defer cwg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()
				mp := &metaPlayer{
					RulePlayer: &autoplay.RulePlayer{Label: "evo", D: d, G: g, Weights: &w},
					d:          d,
					cfg:        cfg,
				}
				sc := sn.snap
				rep, err := autoplay.Run(d, mp, autoplay.Options{
					Difficulty: *diff, Route: *route, Seed: sn.seed, Start: &sc, Stages: 1, Tries: 10, Resortie: true,
				})
				if err != nil || len(rep.Stages) == 0 {
					scores[idx] = -500
					return
				}
				sr := rep.Stages[0]
				v := -20 * float64(sr.Tries-1) + 5*float64(sr.Subs)
				if sr.Won {
					v += 100
				} else {
					v -= 500
				}
				scores[idx] = v
			}(idx, sn)
		}
		cwg.Wait()
		sum := 0.0
		for _, s := range scores {
			sum += s
		}
		return sum / float64(len(scores))
	}

	fmt.Printf("\n2. Running CEM Evolution (Pop=%d, Elite=%d, Gens=%d, Dim=%d)...\n", *popSize, *eliteSize, *gens, dim)
	for gen := 0; gen < *gens; gen++ {
		gt0 := time.Now()
		pop := make([][]float64, *popSize)
		pop[0] = slices.Clone(mean)
		for k := 1; k < *popSize; k++ {
			cand := make([]float64, dim)
			for i := 0; i < dim; i++ {
				cand[i] = mean[i] + sigma[i]*rng.NormFloat64()
			}
			pop[k] = cand
		}
		fits := make([]float64, *popSize)
		for k := 0; k < *popSize; k++ {
			fits[k] = evalCandidate(pop[k])
		}
		order := make([]int, *popSize)
		for i := range order {
			order[i] = i
		}
		sort.Slice(order, func(i, j int) bool { return fits[order[i]] > fits[order[j]] })
		if fits[order[0]] > bestFit {
			bestFit = fits[order[0]]
			bestVec = slices.Clone(pop[order[0]])
		}
		avg := 0.0
		for _, f := range fits {
			avg += f / float64(*popSize)
		}
		nextMean := make([]float64, dim)
		for _, idx := range order[:*eliteSize] {
			for i := 0; i < dim; i++ {
				nextMean[i] += pop[idx][i] / float64(*eliteSize)
			}
		}
		for i := 0; i < dim; i++ {
			v := 0.0
			for _, idx := range order[:*eliteSize] {
				diff := pop[idx][i] - nextMean[i]
				v += diff * diff / float64(*eliteSize)
			}
			sigma[i] = max(0.02*max(0.1, math.Abs(mean[i])), 0.8*math.Sqrt(v))
		}
		mean = nextMean
		fmt.Printf("   Gen %02d: Best=%.2f (AllTime=%.2f) Mean=%.2f (%.1fs)\n", gen+1, fits[order[0]], bestFit, avg, time.Since(gt0).Seconds())
	}

	bestG, bestW := decodeVec(bestVec)
	if *outPath != "" {
		sw := SavedWeights{N: bestG[22], M: bestG[23], W: bestG[24], XP: bestG[25], Weights: bestW}
		b, _ := json.MarshalIndent(sw, "", "  ")
		_ = os.WriteFile(*outPath, b, 0644)
		fmt.Printf("\nSaved best weights to %s\n", *outPath)
	}

	fmt.Printf("\n3. Full Campaign Regression Check (%d seeds)...\n", *fullSeeds)
	baseSc, baseRet, baseClr, baseRets, baseStages := evalFullCampaign(d, cfg, baseGenome(), nil, *route, *diff, *fullSeeds)
	evoSc, evoRet, evoClr, evoRets, evoStages := evalFullCampaign(d, cfg, bestG, &bestW, *route, *diff, *fullSeeds)

	fmt.Printf("| 구분 | 완클 | Trim8Score | Trim8재도전 | 시드별 재도전 |\n|---|---:|---:|---:|---|\n")
	fmt.Printf("| **BASE** | %d/%d | **%.2f** | **%.2f** | `%v` |\n", baseClr, *fullSeeds, baseSc, baseRet, baseRets)
	fmt.Printf("| **EVO**  | %d/%d | **%.2f** (%+.2f) | **%.2f** (%+.2f) | `%v` |\n", evoClr, *fullSeeds, evoSc, evoSc-baseSc, evoRet, evoRet-baseRet, evoRets)

	fmt.Printf("\n### 타겟 병목 스테이지 평균 재도전 변화\n| Stage | BASE | EVO | 변화 |\n|---|---:|---:|---:|\n")
	for _, s := range strings.Split(*targetsFlag, ",") {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		fmt.Printf("| %s | %.2f | %.2f | %+.2f |\n", s, baseStages[s], evoStages[s], evoStages[s]-baseStages[s])
	}
	fmt.Printf("\n총 소요 시간: %.1fs\n", time.Since(t0).Seconds())
}
