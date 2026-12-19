package main

import (
	"encoding/json"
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
	"srpg/internal/storage"
)

type stageSnap struct {
	StageID   string
	Node      string
	BaseLevel int
	Level     int
	RuleLevel int
	TurnLimit int
	Snap      core.State
}

type stageBattleResult struct {
	Won    bool
	Rounds int
	Score  float64
}

type stageEvalSummary struct {
	Fit       float64
	WinRate   float64
	Wins      int
	Total     int
	AvgRounds float64
	ByStage   map[string]struct {
		Wins      int
		Total     int
		AvgRounds float64
	}
}

func loadOrCalibrateRuleLevels(d *content.Data, calPath, route, diff string, wps []content.Waypoint) map[string]int {
	levels := map[string]int{}
	if calPath != "" {
		raw, err := os.ReadFile(calPath)
		if err != nil {
			panic(fmt.Errorf("read cal %s: %w", calPath, err))
		}
		var rep autoplay.CalibrationReport
		if err := json.Unmarshal(raw, &rep); err != nil {
			panic(fmt.Errorf("parse cal %s: %w", calPath, err))
		}
		for _, sc := range rep.Stages {
			if sc.Reached && sc.TargetLevel > 0 {
				levels[sc.Stage] = sc.TargetLevel
			} else if sc.BaseLevel > 0 {
				levels[sc.Stage] = sc.BaseLevel
			}
		}
	}
	var missing []string
	for _, wp := range wps {
		if _, ok := levels[wp.Stage]; !ok {
			missing = append(missing, wp.Stage)
		}
	}
	if len(missing) > 0 {
		fmt.Printf("   Calibrating rule reference levels for %d stages...\n", len(missing))
		rep, err := autoplay.Calibrate(d, func() autoplay.Player {
			return &autoplay.RulePlayer{Label: "rule", D: d, G: autoplay.DefaultGenome()}
		}, autoplay.CalibrateOptions{
			Difficulty: diff,
			Route:      route,
			Stage:      strings.Join(missing, ","),
			Trials:     5,
			Target:     4,
			MinOffset:  -10,
			MaxOffset:  15,
			Par:        runtime.NumCPU(),
		})
		if err != nil {
			panic(err)
		}
		for _, sc := range rep.Stages {
			if sc.Reached && sc.TargetLevel > 0 {
				levels[sc.Stage] = sc.TargetLevel
			} else {
				levels[sc.Stage] = sc.BaseLevel
			}
		}
	}
	return levels
}

func buildStageSnaps(d *content.Data, wps []content.Waypoint, ruleLevels map[string]int, levelDelta int, diff string) []stageSnap {
	snaps := make([]stageSnap, len(wps))
	rules := d.ForDifficulty(diff).Rules
	var wg sync.WaitGroup
	sem := make(chan struct{}, runtime.NumCPU())
	for i, wp := range wps {
		wg.Add(1)
		go func(idx int, w content.Waypoint) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			st := d.Stages[d.StageIndex(w.Stage)]
			baseLv := rules.StageLevel(st.Order)
			rlv := ruleLevels[w.Stage]
			if rlv <= 0 {
				rlv = baseLv
			}
			lv := max(1, rlv+levelDelta)
			p := &autoplay.RulePlayer{Label: "rule", D: d, G: autoplay.DefaultGenome()}
			e, err := core.NewAtWith(d, 1, w.Node, diff, core.Start{
				Level:      lv,
				ExactLevel: true,
				StoryGear:  true,
			})
			if err != nil {
				panic(fmt.Errorf("prepare stage snap %s lv%d: %w", w.Stage, lv, err))
			}
			e.SetDamagePct(storage.DefaultScalePct)
			e.SetXPPct(storage.DefaultScalePct)
			for range 200 {
				if len(e.Observe().Learning) == 0 {
					break
				}
				if _, err := e.Apply(p.Learn(e)); err != nil {
					panic(err)
				}
			}
			p.Prepare(e, 1)
			snaps[idx] = stageSnap{
				StageID:   w.Stage,
				Node:      w.Node,
				BaseLevel: baseLv,
				Level:     lv,
				RuleLevel: rlv,
				TurnLimit: st.TurnLimit,
				Snap:      e.Snapshot(),
			}
		}(i, wp)
	}
	wg.Wait()
	return snaps
}

func evalStageBatch(d *content.Data, nets []*ai.ContextWeightNet, snaps []stageSnap, seeds []uint64) []stageEvalSummary {
	nPop := len(nets)
	nSnap := len(snaps)
	nSeed := len(seeds)
	perPop := nSnap * nSeed
	total := nPop * perPop
	results := make([]stageBattleResult, total)

	jobs := make(chan int, total)
	for j := range total {
		jobs <- j
	}
	close(jobs)

	workers := runtime.NumCPU()
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				pi := j / perPop
				rem := j % perPop
				si := rem / nSeed
				seedIdx := rem % nSeed
				sn := snaps[si]
				s := sn.Snap
				seed := seeds[seedIdx]
				s.Seed = seed
				s.RNG = seed
				e, err := core.Restore(d, s)
				if err != nil {
					panic(err)
				}
				if _, err := e.Apply(core.Command{Kind: "start"}); err != nil {
					panic(err)
				}
				p := &autoplay.RulePlayer{
					Label:     "deep",
					D:         d,
					G:         autoplay.DefaultGenome(),
					WeightNet: nets[pi],
				}
				if err := autoplay.Battle(e, p, 20000); err != nil {
					panic(err)
				}
				o := e.Observe()
				rounds := max(1, o.Round)
				won := o.Result == "victory"
				sc := 0.0
				if won {
					limit := float64(max(20, sn.TurnLimit))
					sc = 100.0 + 3.0*max(0, 1.0-float64(rounds)/limit)
				}
				results[j] = stageBattleResult{Won: won, Rounds: rounds, Score: sc}
			}
		}()
	}
	wg.Wait()

	out := make([]stageEvalSummary, nPop)
	for pi := range nPop {
		slice := results[pi*perPop : (pi+1)*perPop]
		byStage := make(map[string]struct {
			Wins      int
			Total     int
			AvgRounds float64
		}, nSnap)
		sumScore := 0.0
		wins := 0
		roundSum := 0
		for si, sn := range snaps {
			base := si * nSeed
			sw, sr := 0, 0
			for k := range nSeed {
				r := slice[base+k]
				sumScore += r.Score
				sr += r.Rounds
				if r.Won {
					sw++
					wins++
				}
				roundSum += r.Rounds
			}
			byStage[sn.StageID] = struct {
				Wins      int
				Total     int
				AvgRounds float64
			}{Wins: sw, Total: nSeed, AvgRounds: float64(sr) / float64(max(1, nSeed))}
		}
		out[pi] = stageEvalSummary{
			Fit:       sumScore / float64(max(1, perPop)),
			WinRate:   float64(wins) / float64(max(1, perPop)),
			Wins:      wins,
			Total:     perPop,
			AvgRounds: float64(roundSum) / float64(max(1, perPop)),
			ByStage:   byStage,
		}
	}
	return out
}

func runStageDeepMode(d *content.Data, ruleCalPath, outPath, targetsFlag string, popSize, eliteSize, gens int, route, diff string) {
	t0 := time.Now()
	if targetsFlag == "B06,B09,B10,B12,B15,B16,B19,B21,B22,B31R" {
		targetsFlag = "B05,B06,B09,B11,B12,B13,B15,B17,B19,B21,B22,B23,B28R,B29R,B31R,B35R"
	}
	targetSet := map[string]bool{}
	for _, s := range strings.Split(targetsFlag, ",") {
		if t := strings.TrimSpace(s); t != "" {
			targetSet[t] = true
		}
	}
	valStageList := []string{"B08", "B10", "B14", "B18", "B20", "B30R", "B32R", "B34R"}
	valSet := map[string]bool{}
	for _, s := range valStageList {
		if !targetSet[s] {
			valSet[s] = true
		}
	}

	allWps, err := autoplay.RouteBattleNodes(d, route)
	if err != nil {
		panic(err)
	}
	fmt.Printf("1. [STAGE-DEEP] Loading/calibrating rule reference levels for %d stages...\n", len(allWps))
	ruleLevels := loadOrCalibrateRuleLevels(d, ruleCalPath, route, diff, allWps)

	// Train & Val at ruleTargetLevel - 1 (challenging boundary where rule drops ~30-50% of games).
	allSnapsM1 := buildStageSnaps(d, allWps, ruleLevels, -1, diff)
	allSnaps0 := buildStageSnaps(d, allWps, ruleLevels, 0, diff)
	var trainSnaps, valSnaps []stageSnap
	for _, sn := range allSnapsM1 {
		if targetSet[sn.StageID] {
			trainSnaps = append(trainSnaps, sn)
		} else if valSet[sn.StageID] {
			valSnaps = append(valSnaps, sn)
		}
	}
	fmt.Printf("   Prepared %d snaps (%d train, %d disjoint val, %d unseen OOD) in %.1fs\n",
		len(allSnapsM1), len(trainSnaps), len(valSnaps), len(allSnapsM1)-len(trainSnaps)-len(valSnaps), time.Since(t0).Seconds())

	trainSeeds := []uint64{101, 102, 103, 104}
	valSeeds := []uint64{201, 202, 203, 204, 205, 206}
	oodSeeds := []uint64{1001, 1002, 1003, 1004, 1005, 1006, 1007, 1008, 1009, 1010}

	baseTrain := evalStageBatch(d, []*ai.ContextWeightNet{nil}, trainSnaps, trainSeeds)[0]
	baseVal := evalStageBatch(d, []*ai.ContextWeightNet{nil}, valSnaps, valSeeds)[0]
	fmt.Printf("   RULE baseline (ruleLv-1): Train Win=%.1f%% (%d/%d) | Disjoint Val Win=%.1f%% (%d/%d, Fit=%.2f)\n",
		baseTrain.WinRate*100, baseTrain.Wins, baseTrain.Total, baseVal.WinRate*100, baseVal.Wins, baseVal.Total, baseVal.Fit)

	dim := ai.ContextParamCount
	mean := make([]float64, dim)
	sigma := make([]float64, dim)
	for i := range sigma {
		sigma[i] = 0.18
	}
	rng := rand.New(rand.NewPCG(2026, 12155))
	bestValFit := baseVal.Fit
	bestParams := slices.Clone(mean)

	fmt.Printf("\n2. [STAGE-DEEP] Running Disjoint CEM Evolution (Pop=%d, Elite=%d, Gens=%d, Params=%d)...\n",
		popSize, eliteSize, gens, dim)
	for gen := 0; gen < gens; gen++ {
		gt0 := time.Now()
		popParams := make([][]float64, popSize)
		nets := make([]*ai.ContextWeightNet, popSize)
		popParams[0] = slices.Clone(mean)
		nets[0] = ai.ContextWeightNetFromParams(popParams[0])
		for k := 1; k < popSize; k++ {
			p := make([]float64, dim)
			for i := range dim {
				p[i] = mean[i] + sigma[i]*rng.NormFloat64()
			}
			popParams[k] = p
			nets[k] = ai.ContextWeightNetFromParams(p)
		}

		sums := evalStageBatch(d, nets, trainSnaps, trainSeeds)
		order := make([]int, popSize)
		for i := range order {
			order[i] = i
		}
		sort.Slice(order, func(i, j int) bool { return sums[order[i]].Fit > sums[order[j]].Fit })

		valCands := []*ai.ContextWeightNet{nets[order[0]], nets[order[1]], nets[order[2]]}
		valIdxs := []int{order[0], order[1], order[2]}
		valSums := evalStageBatch(d, valCands, valSnaps, valSeeds)
		topVal := valSums[0]
		topIdx := valIdxs[0]
		for vi := 1; vi < len(valSums); vi++ {
			if valSums[vi].Fit > topVal.Fit {
				topVal = valSums[vi]
				topIdx = valIdxs[vi]
			}
		}
		mark := ""
		if topVal.Fit > bestValFit {
			bestValFit = topVal.Fit
			bestParams = slices.Clone(popParams[topIdx])
			mark = " ★NEW_BEST_VAL"
		}

		nextMean := make([]float64, dim)
		for _, idx := range order[:eliteSize] {
			for i := range dim {
				nextMean[i] += popParams[idx][i] / float64(eliteSize)
			}
		}
		for i := range dim {
			v := 0.0
			for _, idx := range order[:eliteSize] {
				diff := popParams[idx][i] - nextMean[i]
				v += diff * diff / float64(eliteSize)
			}
			sigma[i] = max(0.02, 0.85*math.Sqrt(v))
		}
		mean = nextMean

		avgWin := 0.0
		for _, s := range sums {
			avgWin += s.WinRate * 100 / float64(popSize)
		}
		fmt.Printf("   Gen %02d: TrainBest=%.1f%% (Mean=%.1f%%) | Val=%.1f%% (Fit=%.2f, Best=%.2f)%s (%.1fs)\n",
			gen+1, sums[order[0]].WinRate*100, avgWin, topVal.WinRate*100, topVal.Fit, bestValFit, mark, time.Since(gt0).Seconds())
	}

	bestNet := ai.ContextWeightNetFromParams(bestParams)
	if outPath != "" {
		b, _ := json.MarshalIndent(bestNet, "", "  ")
		_ = os.WriteFile(outPath, b, 0644)
		fmt.Printf("\nSaved best ContextWeightNet to %s (%d bytes)\n", outPath, len(b))
	}

	fmt.Printf("\n3. [STAGE-DEEP] Full %d-Stage OOD 10-Seed Benchmark (ruleLv-1 & ruleLv)...\n", len(allSnapsM1))
	oodM1 := evalStageBatch(d, []*ai.ContextWeightNet{nil, bestNet}, allSnapsM1, oodSeeds)
	ood0 := evalStageBatch(d, []*ai.ContextWeightNet{nil, bestNet}, allSnaps0, oodSeeds)

	fmt.Printf("| 조건 | 구분 | 승률 | 승/전체 | 평균 턴 |\n|---|---|---:|---:|---:|\n")
	fmt.Printf("| **ruleLv - 1** | **RULE** | %.1f%% | %d/%d | %.2f |\n", oodM1[0].WinRate*100, oodM1[0].Wins, oodM1[0].Total, oodM1[0].AvgRounds)
	fmt.Printf("| **ruleLv - 1** | **DEEP** | **%.1f%% (%+.1f%%p)** | %d/%d | %.2f |\n", oodM1[1].WinRate*100, (oodM1[1].WinRate-oodM1[0].WinRate)*100, oodM1[1].Wins, oodM1[1].Total, oodM1[1].AvgRounds)
	fmt.Printf("| **ruleLv (0)** | **RULE** | %.1f%% | %d/%d | %.2f |\n", ood0[0].WinRate*100, ood0[0].Wins, ood0[0].Total, ood0[0].AvgRounds)
	fmt.Printf("| **ruleLv (0)** | **DEEP** | **%.1f%% (%+.1f%%p)** | %d/%d | %.2f |\n", ood0[1].WinRate*100, (ood0[1].WinRate-ood0[0].WinRate)*100, ood0[1].Wins, ood0[1].Total, ood0[1].AvgRounds)

	printSplit := func(label string, snaps []stageSnap, res []stageEvalSummary) {
		var trR, trD, trT, valR, valD, valT, oR, oD, oT int
		for _, sn := range snaps {
			rs, ds := res[0].ByStage[sn.StageID], res[1].ByStage[sn.StageID]
			if targetSet[sn.StageID] {
				trR += rs.Wins
				trD += ds.Wins
				trT += rs.Total
			} else if valSet[sn.StageID] {
				valR += rs.Wins
				valD += ds.Wins
				valT += rs.Total
			} else {
				oR += rs.Wins
				oD += ds.Wins
				oT += rs.Total
			}
		}
		fmt.Printf("- [%s] Train: %.1f%%→%.1f%% (%+.1f%%p) | Val: %.1f%%→%.1f%% (%+.1f%%p) | Unseen OOD: %.1f%%→%.1f%% (%+.1f%%p)\n",
			label,
			100*float64(trR)/float64(max(1, trT)), 100*float64(trD)/float64(max(1, trT)), 100*float64(trD-trR)/float64(max(1, trT)),
			100*float64(valR)/float64(max(1, valT)), 100*float64(valD)/float64(max(1, valT)), 100*float64(valD-valR)/float64(max(1, valT)),
			100*float64(oR)/float64(max(1, oT)), 100*float64(oD)/float64(max(1, oT)), 100*float64(oD-oR)/float64(max(1, oT)))
	}
	printSplit("ruleLv-1", allSnapsM1, oodM1)
	printSplit("ruleLv", allSnaps0, ood0)
	fmt.Printf("\n총 소요 시간: %.1fs\n", time.Since(t0).Seconds())
}
