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
)

func collectSubSnapshots(d *content.Data, targetSet map[string]bool, seeds []uint64, route, diff string) []snapItem {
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
			sp := autoplay.NewSubPlayer(d)
			_, err := autoplay.Run(d, sp, autoplay.Options{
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

func evalCompleteBatch(d *content.Data, nets []*ai.CompleteWeightNet, snaps []snapItem, route, diff string, maxTries int) []float64 {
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
				sp := autoplay.NewSubPlayer(d)
				sp.Label = "completedeep"
				sp.CompleteNet = nets[pi]
				sc := sn.snap
				rep, err := autoplay.Run(d, sp, autoplay.Options{
					Difficulty: diff, Route: route, Seed: sn.seed, Start: &sc, Stages: 1, Tries: maxTries, Resortie: true,
				})
				if err != nil || len(rep.Stages) == 0 {
					scores[j] = -250
					continue
				}
				sr := rep.Stages[0]
				if !sr.Won {
					scores[j] = -120 - 20*float64(sr.Tries)
					continue
				}
				fit := 100.0 - 15.0*float64(sr.Tries-1)
				if sr.SubsTotal > 0 {
					ratio := float64(sr.Subs) / float64(sr.SubsTotal)
					fit += 60.0 * ratio
					if sr.Subs == sr.SubsTotal {
						fit += 30.0
					}
				}
				limit := max(20, sn.turnLimit)
				fit += 5.0 * max(0, 1.0-float64(sr.Rounds)/float64(limit))
				scores[j] = fit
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

type completeCampaignSummary struct {
	cleared     int
	trimRet     float64
	allRets     []int
	subsGot     int
	subsTotal   int
	stageSubGot map[string]int
	stageSubTot map[string]int
	stageRetAvg map[string]float64
}

func evalFullCompleteCampaign(d *content.Data, net *ai.CompleteWeightNet, route, diff string, seeds []uint64) completeCampaignSummary {
	n := len(seeds)
	rets := make([]int, n)
	cleared := make([]bool, n)
	subGotArr := make([]int, n)
	subTotArr := make([]int, n)
	perStageGot := make([]map[string]int, n)
	perStageTot := make([]map[string]int, n)
	perStageRet := make([]map[string]int, n)

	var wg sync.WaitGroup
	sem := make(chan struct{}, runtime.NumCPU())
	for si, seed := range seeds {
		wg.Add(1)
		go func(si int, seed uint64) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			sp := autoplay.NewSubPlayer(d)
			sp.Label = "completedeep"
			sp.CompleteNet = net
			rep, err := autoplay.Run(d, sp, autoplay.Options{
				Difficulty: diff, Route: route, Seed: seed, Tries: 20, Resortie: true,
			})
			if err != nil {
				panic(err)
			}
			gotMap := map[string]int{}
			totMap := map[string]int{}
			retMap := map[string]int{}
			ret, got, tot := 0, 0, 0
			won := true
			for _, sr := range rep.Stages {
				t := sr.Tries - 1
				if !sr.Won {
					won = false
					t += 20
				}
				ret += t
				got += sr.Subs
				tot += sr.SubsTotal
				gotMap[sr.Stage] = sr.Subs
				totMap[sr.Stage] = sr.SubsTotal
				retMap[sr.Stage] = t
			}
			cleared[si] = won
			rets[si] = ret
			subGotArr[si] = got
			subTotArr[si] = tot
			perStageGot[si] = gotMap
			perStageTot[si] = totMap
			perStageRet[si] = retMap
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

	totalGot, totalTot := 0, 0
	stGot := map[string]int{}
	stTot := map[string]int{}
	stRet := map[string]float64{}
	for si := range n {
		totalGot += subGotArr[si]
		totalTot += subTotArr[si]
		for k, v := range perStageGot[si] {
			stGot[k] += v
		}
		for k, v := range perStageTot[si] {
			stTot[k] += v
		}
		for k, v := range perStageRet[si] {
			stRet[k] += float64(v) / float64(n)
		}
	}
	return completeCampaignSummary{
		cleared:     clrCnt,
		trimRet:     retAvg,
		allRets:     rets,
		subsGot:     totalGot,
		subsTotal:   totalTot,
		stageSubGot: stGot,
		stageSubTot: stTot,
		stageRetAvg: stRet,
	}
}

func runCompleteMode(d *content.Data, outPath, targetsFlag string, popSize, eliteSize, gens int, route, diff string) {
	if targetsFlag == "B06,B09,B10,B12,B15,B16,B19,B21,B22,B31R" {
		targetsFlag = "B04,B05,B07,B09,B21,B28R,B32R,B34R"
	}
	targetSet := map[string]bool{}
	for _, s := range strings.Split(targetsFlag, ",") {
		if t := strings.TrimSpace(s); t != "" {
			targetSet[t] = true
		}
	}

	t0 := time.Now()
	trainSeeds := []uint64{1, 2, 3, 4}
	valSeeds := []uint64{101, 102, 103, 104}
	fmt.Printf("1. [COMPLETE] Collecting disjoint SubPlayer snapshots: Train=%v, Val=%v (%d stages)...\n", trainSeeds, valSeeds, len(targetSet))
	trainSnaps := collectSubSnapshots(d, targetSet, trainSeeds, route, diff)
	valSnaps := collectSubSnapshots(d, targetSet, valSeeds, route, diff)
	fmt.Printf("   Train=%d snaps, Val=%d snaps (%.1fs)\n", len(trainSnaps), len(valSnaps), time.Since(t0).Seconds())

	dim := ai.CompleteParamCount
	mean := make([]float64, dim)
	sigma := make([]float64, dim)
	for i := range sigma {
		sigma[i] = 0.14
	}

	rng := rand.New(rand.NewPCG(2026, 12102))
	bestParams := slices.Clone(mean)

	baseVal := evalCompleteBatch(d, []*ai.CompleteWeightNet{ai.NewZeroCompleteWeightNet()}, valSnaps, route, diff, 6)[0]
	bestValFit := baseVal
	fmt.Printf("   Baseline Val Fit = %.2f\n", baseVal)

	fmt.Printf("\n2. [COMPLETE] Running Disjoint CEM Evolution (Pop=%d, Elite=%d, Gens=%d, Params=%d)...\n", popSize, eliteSize, gens, dim)
	for gen := 0; gen < gens; gen++ {
		gt0 := time.Now()
		popParams := make([][]float64, popSize)
		nets := make([]*ai.CompleteWeightNet, popSize)
		popParams[0] = slices.Clone(mean)
		nets[0] = ai.CompleteWeightNetFromParams(popParams[0])
		for k := 1; k < popSize; k++ {
			p := make([]float64, dim)
			for i := range dim {
				p[i] = mean[i] + sigma[i]*rng.NormFloat64()
			}
			popParams[k] = p
			nets[k] = ai.CompleteWeightNetFromParams(p)
		}

		fits := evalCompleteBatch(d, nets, trainSnaps, route, diff, 6)
		order := make([]int, popSize)
		for i := range order {
			order[i] = i
		}
		sort.Slice(order, func(i, j int) bool { return fits[order[i]] > fits[order[j]] })

		valFits := evalCompleteBatch(d, []*ai.CompleteWeightNet{nets[order[0]], nets[order[1]]}, valSnaps, route, diff, 6)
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
			sigma[i] = max(0.015, 0.85*math.Sqrt(v))
		}
		mean = nextMean
		avg := 0.0
		for _, f := range fits {
			avg += f / float64(popSize)
		}
		fmt.Printf("   Gen %02d: TrainBest=%.2f Mean=%.2f | Val=%.2f (BestVal=%.2f)%s (%.1fs)\n",
			gen+1, fits[order[0]], avg, topVal, bestValFit, mark, time.Since(gt0).Seconds())
	}

	bestNet := ai.CompleteWeightNetFromParams(bestParams)
	if outPath != "" {
		b, _ := json.MarshalIndent(bestNet, "", "  ")
		_ = os.WriteFile(outPath, b, 0644)
		fmt.Printf("\nSaved best CompleteWeightNet to %s\n", outPath)
	}

	oodSeeds := []uint64{201, 202, 203, 204, 205, 206, 207, 208, 209, 210}
	fmt.Printf("\n3. [COMPLETE] Full 34-Stage OOD Regression Gate (Seeds=%v)...\n", oodSeeds)
	baseOOD := evalFullCompleteCampaign(d, nil, route, diff, oodSeeds)
	deepOOD := evalFullCompleteCampaign(d, bestNet, route, diff, oodSeeds)

	basePct := 100.0 * float64(baseOOD.subsGot) / float64(max(1, baseOOD.subsTotal))
	deepPct := 100.0 * float64(deepOOD.subsGot) / float64(max(1, deepOOD.subsTotal))
	fmt.Printf("| 구분 | 완클 | 보조목표 달성 | Trim8재도전 | 시드별 재도전 |\n|---|---:|---:|---:|---|\n")
	fmt.Printf("| **SUB (base)** | %d/%d | **%d/%d (%.1f%%)** | **%.2f** | `%v` |\n",
		baseOOD.cleared, len(oodSeeds), baseOOD.subsGot, baseOOD.subsTotal, basePct, baseOOD.trimRet, baseOOD.allRets)
	fmt.Printf("| **COMPLETEDEEP** | %d/%d | **%d/%d (%.1f%%, %+.1f%%p)** | **%.2f (%+.2f)** | `%v` |\n",
		deepOOD.cleared, len(oodSeeds), deepOOD.subsGot, deepOOD.subsTotal, deepPct, deepPct-basePct,
		deepOOD.trimRet, deepOOD.trimRet-baseOOD.trimRet, deepOOD.allRets)

	fmt.Printf("\n### 스테이지별 보조목표 달성 비교 (OOD 10시드)\n")
	fmt.Printf("| Stage | SUB | COMPLETEDEEP | 재도전(SUB→DEEP) |\n|---|---:|---:|---:|\n")
	var stages []string
	for k, tot := range baseOOD.stageSubTot {
		if tot > 0 {
			stages = append(stages, k)
		}
	}
	sort.Strings(stages)
	for _, st := range stages {
		bg, bt := baseOOD.stageSubGot[st], baseOOD.stageSubTot[st]
		dg, dt := deepOOD.stageSubGot[st], deepOOD.stageSubTot[st]
		fmt.Printf("| %s | %d/%d | %d/%d | %.1f → %.1f |\n", st, bg, bt, dg, dt, baseOOD.stageRetAvg[st], deepOOD.stageRetAvg[st])
	}
	fmt.Printf("\n총 소요 시간: %.1fs\n", time.Since(t0).Seconds())
}
