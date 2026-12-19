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

type rushStageSnap struct {
	StageID   string
	Node      string
	BaseLevel int
	DeepLevel int
	DeepOff   int
	TurnLimit int
	Kind      string // "reach" | "boss" | "rout"
	Snap      core.State
}

type rushAttemptResult struct {
	Cleared     bool
	FirstTryWin bool
	Tries       int
	TotalTurns  int // sum of rounds across failed retries + winning try (+ penalty if uncleared)
	WinTurns    int // rounds of winning try (0 if uncleared)
}

type rushStageStats struct {
	StageID      string
	Attempts     int
	Cleared      int
	FirstTryWins int
	TotalTurns   float64 // average total turns per attempt including retries
	WinTurns     float64 // average turns on winning tries only
	AvgTries     float64
}

type rushEvalSummary struct {
	Fit          float64
	MeanTurns    float64 // mean across stages of TotalTurns (retry-inclusive)
	MeanWinTurns float64 // mean across stages of WinTurns
	FirstWinRate float64
	ClearRate    float64
	ByStage      map[string]rushStageStats
}

func stageObjectiveKind(st content.Stage) string {
	for _, g := range st.Victory {
		for _, cond := range g.If {
			if strings.HasPrefix(cond, "at:") {
				return "reach"
			}
		}
	}
	if len(st.VictoryTargets()) > 0 {
		return "boss"
	}
	return "rout"
}

func loadOrCalibrateDeepLevels(d *content.Data, allyNet *ai.ContextWeightNet, deepCalPath, route, diff string, wps []content.Waypoint) map[string]int {
	levels := map[string]int{}
	if deepCalPath != "" {
		raw, err := os.ReadFile(deepCalPath)
		if err != nil {
			panic(fmt.Errorf("read deep-cal %s: %w", deepCalPath, err))
		}
		var rep autoplay.CalibrationReport
		if err := json.Unmarshal(raw, &rep); err != nil {
			panic(fmt.Errorf("parse deep-cal %s: %w", deepCalPath, err))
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
		fmt.Printf("   Calibrating deep reference levels for %d stages (%s)...\n", len(missing), strings.Join(missing, ","))
		rep, err := autoplay.Calibrate(d, func() autoplay.Player {
			return makeDeepAllyPlayer(d, allyNet)
		}, autoplay.CalibrateOptions{
			Difficulty: diff,
			Route:      route,
			Stage:      strings.Join(missing, ","),
			Trials:     5,
			Target:     4,
			MinOffset:  -8,
			MaxOffset:  12,
			Par:        runtime.NumCPU(),
		})
		if err != nil {
			panic(fmt.Errorf("calibrate deep levels: %w", err))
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

func buildRushStageSnaps(d *content.Data, allyNet *ai.ContextWeightNet, wps []content.Waypoint, deepLevels map[string]int, diff string) []rushStageSnap {
	snaps := make([]rushStageSnap, len(wps))
	rules := d.ForDifficulty(diff).Rules
	var wg sync.WaitGroup
	sem := make(chan struct{}, runtime.NumCPU())
	for i, wp := range wps {
		wg.Add(1)
		go func(idx int, w content.Waypoint) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			stIdx := d.StageIndex(w.Stage)
			st := d.Stages[stIdx]
			baseLv := rules.StageLevel(st.Order)
			lv := deepLevels[w.Stage]
			if lv <= 0 {
				lv = baseLv
			}
			p := makeDeepAllyPlayer(d, allyNet)
			e, err := core.NewAtWith(d, 1, w.Node, diff, core.Start{
				Level:      lv,
				ExactLevel: true,
				StoryGear:  true,
			})
			if err != nil {
				panic(fmt.Errorf("prepare rush snap %s lv%d: %w", w.Stage, lv, err))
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
			snaps[idx] = rushStageSnap{
				StageID:   w.Stage,
				Node:      w.Node,
				BaseLevel: baseLv,
				DeepLevel: lv,
				DeepOff:   lv - baseLv,
				TurnLimit: st.TurnLimit,
				Kind:      stageObjectiveKind(st),
				Snap:      e.Snapshot(),
			}
		}(i, wp)
	}
	wg.Wait()
	return snaps
}

func runRushAttempt(d *content.Data, sn rushStageSnap, baseSeed uint64, maxRetries int, makePlayer func() autoplay.Player) rushAttemptResult {
	totalTurns := 0
	for try := 0; try < maxRetries; try++ {
		s := sn.Snap
		seed := baseSeed + uint64(try)
		s.Seed = seed
		s.RNG = seed
		e, err := core.Restore(d, s)
		if err != nil {
			panic(err)
		}
		if _, err := e.Apply(core.Command{Kind: "start"}); err != nil {
			panic(err)
		}
		p := makePlayer()
		if err := autoplay.Battle(e, p, 20000); err != nil {
			panic(err)
		}
		o := e.Observe()
		rounds := max(1, o.Round)
		totalTurns += rounds
		if o.Result == "victory" {
			return rushAttemptResult{
				Cleared:     true,
				FirstTryWin: try == 0,
				Tries:       try + 1,
				TotalTurns:  totalTurns,
				WinTurns:    rounds,
			}
		}
	}
	penalty := max(20, sn.TurnLimit)
	return rushAttemptResult{
		Cleared:     false,
		FirstTryWin: false,
		Tries:       maxRetries,
		TotalTurns:  totalTurns + penalty,
		WinTurns:    0,
	}
}

func evalRushPlayer(d *content.Data, snaps []rushStageSnap, attemptSeeds []uint64, maxRetries int, baseTurns map[string]float64, makePlayer func() autoplay.Player) rushEvalSummary {
	nSnap := len(snaps)
	nAtt := len(attemptSeeds)
	total := nSnap * nAtt
	results := make([]rushAttemptResult, total)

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
				si := j / nAtt
				aiIdx := j % nAtt
				results[j] = runRushAttempt(d, snaps[si], attemptSeeds[aiIdx], maxRetries, makePlayer)
			}
		}()
	}
	wg.Wait()

	return aggregateRushResults(snaps, nAtt, results, baseTurns)
}

func evalRushBatch(d *content.Data, nets []*ai.RushWeightNet, snaps []rushStageSnap, attemptSeeds []uint64, maxRetries int, baseTurns map[string]float64) []rushEvalSummary {
	nPop := len(nets)
	nSnap := len(snaps)
	nAtt := len(attemptSeeds)
	perPop := nSnap * nAtt
	total := nPop * perPop
	results := make([]rushAttemptResult, total)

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
				si := rem / nAtt
				aiIdx := rem % nAtt
				net := nets[pi]
				results[j] = runRushAttempt(d, snaps[si], attemptSeeds[aiIdx], maxRetries, func() autoplay.Player {
					return &autoplay.RulePlayer{
						Label:   "rushdeep",
						D:       d,
						G:       autoplay.DefaultGenome(),
						RushNet: net,
					}
				})
			}
		}()
	}
	wg.Wait()

	out := make([]rushEvalSummary, nPop)
	for pi := range nPop {
		slice := results[pi*perPop : (pi+1)*perPop]
		out[pi] = aggregateRushResults(snaps, nAtt, slice, baseTurns)
	}
	return out
}

func aggregateRushResults(snaps []rushStageSnap, nAtt int, results []rushAttemptResult, baseTurns map[string]float64) rushEvalSummary {
	byStage := make(map[string]rushStageStats, len(snaps))
	sumTurns := 0.0
	sumWinTurns := 0.0
	winStages := 0
	sumBase := 0.0
	totalCleared := 0
	totalFirst := 0
	totalAttempts := len(snaps) * nAtt

	for si, sn := range snaps {
		base := si * nAtt
		stTurns := 0
		stWinTurns := 0
		stCleared := 0
		stFirst := 0
		stTries := 0
		for aiIdx := range nAtt {
			r := results[base+aiIdx]
			stTurns += r.TotalTurns
			stTries += r.Tries
			if r.Cleared {
				stCleared++
				stWinTurns += r.WinTurns
			}
			if r.FirstTryWin {
				stFirst++
			}
		}
		avgT := float64(stTurns) / float64(max(1, nAtt))
		avgW := 0.0
		if stCleared > 0 {
			avgW = float64(stWinTurns) / float64(stCleared)
			sumWinTurns += avgW
			winStages++
		}
		byStage[sn.StageID] = rushStageStats{
			StageID:      sn.StageID,
			Attempts:     nAtt,
			Cleared:      stCleared,
			FirstTryWins: stFirst,
			TotalTurns:   avgT,
			WinTurns:     avgW,
			AvgTries:     float64(stTries) / float64(max(1, nAtt)),
		}
		sumTurns += avgT
		totalCleared += stCleared
		totalFirst += stFirst

		bt := avgT
		if baseTurns != nil && baseTurns[sn.StageID] > 0 {
			bt = baseTurns[sn.StageID]
		}
		sumBase += bt
	}

	nSt := float64(max(1, len(snaps)))
	meanTurns := sumTurns / nSt
	meanWinTurns := 0.0
	if winStages > 0 {
		meanWinTurns = sumWinTurns / float64(winStages)
	}
	// Fitness: directly maximize percentage reduction in retry-inclusive average clear turns vs deep baseline.
	rawRatio := 1.0
	if sumBase > 0 {
		rawRatio = sumTurns / sumBase
	}
	fit := 100.0 * (1.0 - rawRatio)

	return rushEvalSummary{
		Fit:          fit,
		MeanTurns:    meanTurns,
		MeanWinTurns: meanWinTurns,
		FirstWinRate: float64(totalFirst) / float64(max(1, totalAttempts)),
		ClearRate:    float64(totalCleared) / float64(max(1, totalAttempts)),
		ByStage:      byStage,
	}
}

func runRushMode(d *content.Data, allyNetPath, deepCalPath, outPath, targetsFlag string, popSize, eliteSize, gens int, route, diff string) {
	t0 := time.Now()
	allyNet := loadAllyDeepNet(allyNetPath)

	// Default diverse training set (16 stages) and disjoint validation set (8 stages)
	// leaving 13 completely unseen OOD stages for true out-of-distribution testing.
	if targetsFlag == "B06,B09,B10,B12,B15,B16,B19,B21,B22,B31R" {
		targetsFlag = "B03,B05,B06,B09,B12,B13,B15,B17,B19,B21,B22,B23,B28R,B29R,B31R,B35R"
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
	var trainWps []content.Waypoint
	for _, wp := range allWps {
		if targetSet[wp.Stage] {
			trainWps = append(trainWps, wp)
		}
	}
	if len(trainWps) == 0 {
		panic(fmt.Errorf("no target stages matched in route %s", route))
	}

	fmt.Printf("1. [RUSH] Loading/calibrating deep reference levels for %d route stages (%d train, %d disjoint val)...\n",
		len(allWps), len(trainWps), len(valSet))
	deepLevels := loadOrCalibrateDeepLevels(d, allyNet, deepCalPath, route, diff, allWps)
	allSnaps := buildRushStageSnaps(d, allyNet, allWps, deepLevels, diff)
	var trainSnaps, valSnaps []rushStageSnap
	for _, sn := range allSnaps {
		if targetSet[sn.StageID] {
			trainSnaps = append(trainSnaps, sn)
		} else if valSet[sn.StageID] {
			valSnaps = append(valSnaps, sn)
		}
	}
	if len(valSnaps) == 0 {
		valSnaps = trainSnaps
	}
	fmt.Printf("   Prepared %d snaps (%d train, %d val, %d unseen OOD) in %.1fs\n",
		len(allSnaps), len(trainSnaps), len(valSnaps), len(allSnaps)-len(trainSnaps)-len(valSnaps), time.Since(t0).Seconds())

	// Disjoint attempt seed blocks (each attempt uses baseSeed + 0..maxRetries-1).
	trainSeeds := []uint64{101, 201, 301, 401}
	valSeeds := []uint64{501, 601, 701, 801, 901, 951}
	oodSeeds := []uint64{1001, 1101, 1201, 1301, 1401, 1501, 1601, 1701, 1801, 1901} // 10 attempts

	deepTrain := evalRushPlayer(d, trainSnaps, trainSeeds, 4, nil, func() autoplay.Player {
		return makeDeepAllyPlayer(d, allyNet)
	})
	baseTrainTurns := map[string]float64{}
	for k, v := range deepTrain.ByStage {
		baseTrainTurns[k] = v.TotalTurns
	}

	deepVal := evalRushPlayer(d, valSnaps, valSeeds, 4, nil, func() autoplay.Player {
		return makeDeepAllyPlayer(d, allyNet)
	})
	baseValTurns := map[string]float64{}
	for k, v := range deepVal.ByStage {
		baseValTurns[k] = v.TotalTurns
	}

	fmt.Printf("   DEEP baseline: Train avgTurns=%.2f (1stWin=%.1f%%) | Disjoint Val avgTurns=%.2f (1stWin=%.1f%%)\n",
		deepTrain.MeanTurns, deepTrain.FirstWinRate*100, deepVal.MeanTurns, deepVal.FirstWinRate*100)

	dim := ai.RushParamCount
	mean := make([]float64, dim)
	sigma := make([]float64, dim)
	for i := range sigma {
		sigma[i] = 0.22
	}

	rng := rand.New(rand.NewPCG(2026, 12153))
	zeroVal := evalRushBatch(d, []*ai.RushWeightNet{ai.NewZeroRushWeightNet()}, valSnaps, valSeeds, 4, baseValTurns)[0]
	bestValFit := zeroVal.Fit
	bestParams := slices.Clone(mean)
	fmt.Printf("   Zero-init RushNet Disjoint Val: Fit=%+.2f%% avgTurns=%.2f (1stWin=%.1f%%)\n",
		zeroVal.Fit, zeroVal.MeanTurns, zeroVal.FirstWinRate*100)

	fmt.Printf("\n2. [RUSH] Running Disjoint CEM Evolution (Pop=%d, Elite=%d, Gens=%d, Params=%d)...\n",
		popSize, eliteSize, gens, dim)
	for gen := 0; gen < gens; gen++ {
		gt0 := time.Now()
		popParams := make([][]float64, popSize)
		nets := make([]*ai.RushWeightNet, popSize)
		popParams[0] = slices.Clone(mean)
		nets[0] = ai.RushWeightNetFromParams(popParams[0])
		for k := 1; k < popSize; k++ {
			p := make([]float64, dim)
			for i := range dim {
				p[i] = mean[i] + sigma[i]*rng.NormFloat64()
			}
			popParams[k] = p
			nets[k] = ai.RushWeightNetFromParams(p)
		}

		sums := evalRushBatch(d, nets, trainSnaps, trainSeeds, 4, baseTrainTurns)
		order := make([]int, popSize)
		for i := range order {
			order[i] = i
		}
		sort.Slice(order, func(i, j int) bool { return sums[order[i]].Fit > sums[order[j]].Fit })

		// Validate top-3 non-zero candidates on disjoint Val stages & seeds
		valCands := []*ai.RushWeightNet{nets[order[0]], nets[order[1]], nets[order[2]]}
		valIdxs := []int{order[0], order[1], order[2]}
		valSums := evalRushBatch(d, valCands, valSnaps, valSeeds, 4, baseValTurns)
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

		avgFit := 0.0
		for _, s := range sums {
			avgFit += s.Fit / float64(popSize)
		}
		bestTr := sums[order[0]]
		fmt.Printf("   Gen %02d: TrainBest=%+.2f%% (turns=%.2f, 1st=%.1f%%) Mean=%+.2f%% | Val=%+.2f%% (turns=%.2f, 1st=%.1f%%, Best=%+.2f%%)%s (%.1fs)\n",
			gen+1, bestTr.Fit, bestTr.MeanTurns, bestTr.FirstWinRate*100, avgFit,
			topVal.Fit, topVal.MeanTurns, topVal.FirstWinRate*100, bestValFit, mark, time.Since(gt0).Seconds())
	}

	bestNet := ai.RushWeightNetFromParams(bestParams)
	if outPath != "" {
		b, _ := json.MarshalIndent(bestNet, "", "  ")
		_ = os.WriteFile(outPath, b, 0644)
		fmt.Printf("\nSaved best RushWeightNet to %s (%d bytes)\n", outPath, len(b))
	}

	fmt.Printf("\n3. [RUSH] Full %d-Stage OOD 10-Trial Retry-Inclusive Benchmark (Seeds=%v, maxRetries=5)...\n", len(allSnaps), oodSeeds)
	deepOOD := evalRushPlayer(d, allSnaps, oodSeeds, 5, nil, func() autoplay.Player {
		return makeDeepAllyPlayer(d, allyNet)
	})
	baseOODTurns := map[string]float64{}
	for k, v := range deepOOD.ByStage {
		baseOODTurns[k] = v.TotalTurns
	}
	zeroOOD := evalRushPlayer(d, allSnaps, oodSeeds, 5, baseOODTurns, func() autoplay.Player {
		return &autoplay.RulePlayer{
			Label:   "rule",
			D:       d,
			G:       autoplay.DefaultGenome(),
			RushNet: ai.NewZeroRushWeightNet(),
		}
	})
	rushOOD := evalRushPlayer(d, allSnaps, oodSeeds, 5, baseOODTurns, func() autoplay.Player {
		return &autoplay.RulePlayer{
			Label:   "rushdeep",
			D:       d,
			G:       autoplay.DefaultGenome(),
			RushNet: bestNet,
		}
	})

	fmt.Printf("\n### 전체 스테이지 요약 (OOD 10회 시도, 실패 시 재시도 포함)\n")
	fmt.Printf("| 구분 | 평균 턴(재시도포함) | 평균 승리턴 | 1트 승률 | 완클률 | DEEP 대비 단축 |\n|---|---:|---:|---:|---:|---:|\n")
	fmt.Printf("| **DEEP** | **%.2f** | %.2f | %.1f%% | %.1f%% | - |\n",
		deepOOD.MeanTurns, deepOOD.MeanWinTurns, deepOOD.FirstWinRate*100, deepOOD.ClearRate*100)
	fmt.Printf("| **RULE (0-init)** | **%.2f** (%+.2f) | %.2f (%+.2f) | %.1f%% (%+.1f%%p) | %.1f%% | **%+.2f%%** |\n",
		zeroOOD.MeanTurns, zeroOOD.MeanTurns-deepOOD.MeanTurns,
		zeroOOD.MeanWinTurns, zeroOOD.MeanWinTurns-deepOOD.MeanWinTurns,
		zeroOOD.FirstWinRate*100, (zeroOOD.FirstWinRate-deepOOD.FirstWinRate)*100,
		zeroOOD.ClearRate*100,
		100.0*(1.0-zeroOOD.MeanTurns/max(1.0, deepOOD.MeanTurns)))
	fmt.Printf("| **RUSHDEEP** | **%.2f** (%+.2f) | %.2f (%+.2f) | %.1f%% (%+.1f%%p) | %.1f%% | **%+.2f%%** |\n",
		rushOOD.MeanTurns, rushOOD.MeanTurns-deepOOD.MeanTurns,
		rushOOD.MeanWinTurns, rushOOD.MeanWinTurns-deepOOD.MeanWinTurns,
		rushOOD.FirstWinRate*100, (rushOOD.FirstWinRate-deepOOD.FirstWinRate)*100,
		rushOOD.ClearRate*100,
		100.0*(1.0-rushOOD.MeanTurns/max(1.0, deepOOD.MeanTurns)))

	// Split Train vs Disjoint Val vs Unseen OOD stages
	var trDeep, trRush, valDeep, valRush, oodDeep, oodRush float64
	var trN, valN, oodN int
	var trDeepW, trRushW, valDeepW, valRushW, oodDeepW, oodRushW int
	for _, sn := range allSnaps {
		ds := deepOOD.ByStage[sn.StageID]
		rs := rushOOD.ByStage[sn.StageID]
		if targetSet[sn.StageID] {
			trDeep += ds.TotalTurns
			trRush += rs.TotalTurns
			trDeepW += ds.FirstTryWins
			trRushW += rs.FirstTryWins
			trN++
		} else if valSet[sn.StageID] {
			valDeep += ds.TotalTurns
			valRush += rs.TotalTurns
			valDeepW += ds.FirstTryWins
			valRushW += rs.FirstTryWins
			valN++
		} else {
			oodDeep += ds.TotalTurns
			oodRush += rs.TotalTurns
			oodDeepW += ds.FirstTryWins
			oodRushW += rs.FirstTryWins
			oodN++
		}
	}
	if trN > 0 {
		fmt.Printf("- **Train %d스테이지**: DEEP %.2f턴 (1트 %.1f%%) → RUSHDEEP **%.2f턴 (%+.2f, %+.1f%%)** (1트 %.1f%%)\n",
			trN, trDeep/float64(trN), 100*float64(trDeepW)/float64(trN*len(oodSeeds)),
			trRush/float64(trN), (trRush-trDeep)/float64(trN), 100*(1-trRush/trDeep),
			100*float64(trRushW)/float64(trN*len(oodSeeds)))
	}
	if valN > 0 {
		fmt.Printf("- **Disjoint Val %d스테이지**: DEEP %.2f턴 (1트 %.1f%%) → RUSHDEEP **%.2f턴 (%+.2f, %+.1f%%)** (1트 %.1f%%)\n",
			valN, valDeep/float64(valN), 100*float64(valDeepW)/float64(valN*len(oodSeeds)),
			valRush/float64(valN), (valRush-valDeep)/float64(valN), 100*(1-valRush/valDeep),
			100*float64(valRushW)/float64(valN*len(oodSeeds)))
	}
	if oodN > 0 {
		fmt.Printf("- **Unseen OOD %d스테이지**: DEEP %.2f턴 (1트 %.1f%%) → RUSHDEEP **%.2f턴 (%+.2f, %+.1f%%)** (1트 %.1f%%)\n",
			oodN, oodDeep/float64(oodN), 100*float64(oodDeepW)/float64(oodN*len(oodSeeds)),
			oodRush/float64(oodN), (oodRush-oodDeep)/float64(oodN), 100*(1-oodRush/oodDeep),
			100*float64(oodRushW)/float64(oodN*len(oodSeeds)))
	}

	fmt.Printf("\n### 스테이지별 비교 (OOD 10회 시도, 재시도 포함 평균 턴)\n")
	fmt.Printf("| Stage | Split | 유형 | DeepLv (Off) | DEEP 턴 | RUSH 턴 | 변화 | DEEP 1트 | RUSH 1트 | DEEP 승리턴 | RUSH 승리턴 |\n")
	fmt.Printf("|---|---|---|---:|---:|---:|---:|---:|---:|---:|---:|\n")
	for _, sn := range allSnaps {
		ds := deepOOD.ByStage[sn.StageID]
		rs := rushOOD.ByStage[sn.StageID]
		split := "OOD"
		if targetSet[sn.StageID] {
			split = "Train"
		} else if valSet[sn.StageID] {
			split = "Val"
		}
		fmt.Printf("| %s | %s | %s | Lv%d (%+d) | %.2f | %.2f | %+.2f | %d/10 | %d/10 | %.2f | %.2f |\n",
			sn.StageID, split, sn.Kind, sn.DeepLevel, sn.DeepOff,
			ds.TotalTurns, rs.TotalTurns, rs.TotalTurns-ds.TotalTurns,
			ds.FirstTryWins, rs.FirstTryWins, ds.WinTurns, rs.WinTurns)
	}
	fmt.Printf("\n총 소요 시간: %.1fs\n", time.Since(t0).Seconds())
}
