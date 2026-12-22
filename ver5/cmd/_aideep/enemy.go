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
	"strconv"
	"strings"
	"sync"
	"time"

	"srpg/internal/ai"
	"srpg/internal/autoplay"
	"srpg/internal/content"
	"srpg/internal/core"
	"srpg/internal/storage"
)

type enemyScenario struct {
	StageID   string
	Node      string
	Offset    int
	BaseLevel int
	Level     int
	Seed      uint64
	Snap      core.State
}

type enemyBattleOutcome struct {
	EnemyWon    bool
	Rounds      int
	MaxRounds   int
	StartAllies int
	AliveAllies int
	Reward      float64
	Offset      int
	StageID     string
	Buffs       int // enemy buffs cast
	IdleBuffs   int // of those, buffs on units no ally could strike
	CasterTurns int // enemy caster turns begun with an ally within 6 cells
	CasterDry   int // of those, turns with no spell points for any attack or status spell
	CasterCasts int // attack, status and heal spells cast by casters
}

type enemyEvalSummary struct {
	AvgReward    float64
	EnemyWins    int
	Total        int
	AvgSurvivors float64
	AvgWinRounds float64
	ByOffset     map[int]*offsetStats
	ByStage      map[string]*offsetStats
	Buffs        float64 // per battle
	IdleBuffs    float64 // per battle
	CasterTurns  int
	CasterDry    int
	CasterCasts  float64   // per battle
	Rewards      []float64 // by scenario, for paired comparison
}

type offsetStats struct {
	Wins       int
	Total      int
	RewardSum  float64
	SurvSum    float64
	WinTurnSum float64
}

func loadAllyDeepNet(path string) *ai.ContextWeightNet {
	raw, err := os.ReadFile(path)
	if err != nil {
		panic(fmt.Errorf("load ally deep weights %s: %w", path, err))
	}
	var net ai.ContextWeightNet
	if err := json.Unmarshal(raw, &net); err != nil {
		panic(fmt.Errorf("parse ally deep weights %s: %w", path, err))
	}
	return &net
}

func makeDeepAllyPlayer(d *content.Data, allyNet *ai.ContextWeightNet) *autoplay.RulePlayer {
	return &autoplay.RulePlayer{
		Label:     "deep",
		D:         d,
		G:         autoplay.DefaultGenome(),
		WeightNet: allyNet,
	}
}

func buildEnemyScenarios(d *content.Data, allyNet *ai.ContextWeightNet, route string, stageIDs []string, offsets []int, seeds []uint64) []enemyScenario {
	nodes, err := autoplay.RouteBattleNodes(d, route)
	if err != nil {
		panic(err)
	}
	want := map[string]bool{}
	for _, s := range stageIDs {
		if t := strings.TrimSpace(s); t != "" {
			want[t] = true
		}
	}
	var selected []content.Waypoint
	for _, wp := range nodes {
		if len(want) == 0 || want[wp.Stage] {
			selected = append(selected, wp)
		}
	}

	var tasks []enemyScenario
	for _, wp := range selected {
		idx := d.StageIndex(wp.Stage)
		if idx < 0 {
			continue
		}
		st := d.Stages[idx]
		baseLv := d.Rules.StageLevel(st.Order)
		for _, off := range offsets {
			lv := max(1, baseLv+off)
			// Build one prepared snapshot per (stage, offset), reused across seeds
			p := makeDeepAllyPlayer(d, allyNet)
			e, err := core.NewAtWith(d, 1, wp.Node, "hard", core.Start{
				Level:      lv,
				ExactLevel: true,
				StoryGear:  true,
			})
			if err != nil {
				panic(fmt.Errorf("prepare %s off=%d: %w", wp.Stage, off, err))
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
			snap := e.Snapshot()
			for _, seed := range seeds {
				tasks = append(tasks, enemyScenario{
					StageID:   wp.Stage,
					Node:      wp.Node,
					Offset:    off,
					BaseLevel: baseLv,
					Level:     lv,
					Seed:      seed,
					Snap:      snap,
				})
			}
		}
	}
	return tasks
}

// playEnemyBattle runs one battle where:
//   - Ally side is played by the trained deep AI (`RulePlayer` with `allyNet`).
//   - Enemy side is played by `enemyNet` (if non-nil, policy-safe EnemyEval + EnemyWeightNet)
//     or baseline greedy AI (if `enemyNet == nil`, since snap uses "hard" with SmartAI=false).
func playEnemyBattle(d *content.Data, sc enemyScenario, allyNet *ai.ContextWeightNet, enemyNet *ai.EnemyWeightNet) enemyBattleOutcome {
	s := sc.Snap
	s.Seed = sc.Seed
	s.RNG = sc.Seed
	e, err := core.Restore(d, s)
	if err != nil {
		panic(err)
	}
	e.SetDamagePct(storage.DefaultScalePct)
	e.SetXPPct(storage.DefaultScalePct)
	if _, err := e.Apply(core.Command{Kind: "start"}); err != nil {
		panic(fmt.Errorf("start %s: %w", sc.StageID, err))
	}
	p := makeDeepAllyPlayer(d, allyNet)

	// Handle deployment phase
	for range 200 {
		o := e.Observe()
		if o.Phase == "battle" || o.Phase == "victory" || o.Phase == "defeat" {
			break
		}
		if o.Phase == "deployment" {
			cmds, err := e.DeploymentPlan()
			if err != nil || len(cmds) == 0 {
				break
			}
			if _, err := e.Apply(cmds[0]); err != nil {
				break
			}
			continue
		}
		if len(o.Learning) > 0 {
			if _, err := e.Apply(p.Learn(e)); err != nil {
				break
			}
			continue
		}
		break
	}

	o0 := e.Observe()
	startAllies := 0
	for _, u := range o0.UnitViews {
		if u.Faction == "ally" && !u.AI && u.HP > 0 {
			startAllies++
		}
	}
	if startAllies == 0 {
		for _, u := range o0.UnitViews {
			if u.Faction == "ally" && u.HP > 0 {
				startAllies++
			}
		}
	}
	maxRounds := 25
	if o0.Map != nil && o0.Map.TurnLimit > 0 {
		maxRounds = o0.Map.TurnLimit
	}

	var use mpUse
	const maxSteps = 2500
	for range maxSteps {
		o := e.Observe()
		if o.Phase != "battle" {
			break
		}
		if len(o.Learning) > 0 {
			if _, err := e.Apply(p.Learn(e)); err != nil {
				break
			}
			continue
		}
		var cmd core.Command
		if o.Turn == "ally" && o.Army == "" {
			// Player-controlled ally turn -> deep AI
			var act *core.UnitView
			for i := range o.UnitViews {
				u := &o.UnitViews[i]
				if u.ActsIn(o.Turn, o.Army) && u.HP > 0 && !u.Done {
					act = u
					break
				}
			}
			if act == nil {
				cmd = core.Command{Kind: "end"}
			} else {
				cmd = p.Act(e, act.ID)
			}
		} else {
			// AI-controlled ally army OR enemy turn
			var act *core.UnitView
			for i := range o.UnitViews {
				u := &o.UnitViews[i]
				if u.ActsIn(o.Turn, o.Army) && u.HP > 0 && !u.Done {
					act = u
					break
				}
			}
			if act == nil {
				cmd = core.Command{Kind: "end"}
			} else if act.Faction == "enemy" {
				c, err := ai.ChooseWithEnemyNet(e, act.ID, true, enemyNet)
				if err != nil {
					cmd = core.Command{Kind: "end"}
				} else {
					cmd = c
				}
				use.note(e, o, act, cmd)
			} else {
				c, err := ai.ChooseWithDuels(e, act.ID, true)
				if err != nil {
					cmd = core.Command{Kind: "end"}
				} else {
					cmd = c
				}
			}
		}
		if _, err := e.Apply(cmd); err != nil {
			// Fallback to end turn on unexpected illegal action
			if _, err2 := e.Apply(core.Command{Kind: "end"}); err2 != nil {
				break
			}
		}
	}

	oEnd := e.Observe()
	aliveAllies := 0
	for _, u := range oEnd.UnitViews {
		if u.Faction == "ally" && !u.AI && u.HP > 0 {
			aliveAllies++
		}
	}
	enemyWon := oEnd.Result != "victory" // player defeat or turn-limit failure == enemy victory!
	rounds := max(1, oEnd.Round)

	// Reward function:
	// - Enemy loses (ally won): higher score for fewer surviving allies [0..45]
	// - Enemy wins (ally defeated): base 100 + turn efficiency [0..35] + ally-level-up bonus (45 * max(0, offset))
	var reward float64
	if !enemyWon {
		casualtyRate := 1.0 - float64(aliveAllies)/float64(max(1, startAllies))
		if casualtyRate < 0 {
			casualtyRate = 0
		}
		if casualtyRate > 1 {
			casualtyRate = 1
		}
		reward = 45.0 * casualtyRate
	} else {
		turnEff := 1.0 - float64(rounds)/float64(max(1, maxRounds))
		if turnEff < 0 {
			turnEff = 0
		}
		if turnEff > 1 {
			turnEff = 1
		}
		levelBonus := 0.0
		if sc.Offset > 0 {
			levelBonus = 45.0 * float64(sc.Offset)
		}
		reward = 100.0 + 35.0*turnEff + levelBonus
	}

	return enemyBattleOutcome{
		EnemyWon:    enemyWon,
		Rounds:      rounds,
		MaxRounds:   maxRounds,
		StartAllies: startAllies,
		AliveAllies: aliveAllies,
		Reward:      reward,
		Offset:      sc.Offset,
		StageID:     sc.StageID,
		Buffs:       use.buffs,
		IdleBuffs:   use.idle,
		CasterTurns: use.casterTurns,
		CasterDry:   use.casterDry,
		CasterCasts: use.casts,
	}
}

// mpUse counts how the enemy side spends its spell points over one battle.
type mpUse struct {
	buffs, idle, casterTurns, casterDry, casts int
	seen                                       map[string]int // unit -> last round counted
}

func (m *mpUse) note(e *core.Engine, o core.Observation, u *core.UnitView, c core.Command) {
	if m.seen == nil {
		m.seen = map[string]int{}
	}
	d := e.Data()
	if m.seen[u.ID] != o.Round && u.Stats.Mind > u.Stats.Attack {
		m.seen[u.ID] = o.Round
		has, dry, near := false, true, false
		for _, id := range u.Skills {
			if k := d.Skills[id].Kind; k == content.KindMagic || k == content.KindStatus {
				has = true
				dry = dry && e.SkillCost(u.ID, id) > u.MP
			}
		}
		for _, v := range o.UnitViews {
			if v.Faction != "enemy" && v.HP > 0 && max(u.X-v.X, v.X-u.X)+max(u.Y-v.Y, v.Y-u.Y) <= 6 {
				near = true
			}
		}
		if has && near {
			m.casterTurns++
			if dry {
				m.casterDry++
			}
		}
	}
	if c.Kind != "skill" {
		return
	}
	if d.Skills[c.Skill].Kind != content.KindBuff {
		if u.Stats.Mind > u.Stats.Attack {
			m.casts++
		}
		return
	}
	p, err := e.Preview(c)
	if err != nil {
		return
	}
	m.buffs++
	threat := map[content.Point]bool{}
	for _, v := range o.UnitViews {
		if v.Faction != "enemy" && v.HP > 0 {
			for _, pt := range e.Threat(v.ID) {
				threat[pt] = true
			}
		}
	}
	for _, v := range o.UnitViews {
		if slices.Contains(p.Targets, v.ID) && threat[content.Point{X: v.X, Y: v.Y}] {
			return
		}
	}
	m.idle++
}

func evalEnemyNetBatch(d *content.Data, allyNet *ai.ContextWeightNet, nets []*ai.EnemyWeightNet, scenarios []enemyScenario, par int) []enemyEvalSummary {
	type job struct {
		netIdx int
		scIdx  int
	}
	results := make([][]enemyBattleOutcome, len(nets))
	for i := range results {
		results[i] = make([]enemyBattleOutcome, len(scenarios))
	}
	jobs := make(chan job, len(nets)*len(scenarios))
	for ni := range nets {
		for si := range scenarios {
			jobs <- job{ni, si}
		}
	}
	close(jobs)

	var wg sync.WaitGroup
	for range par {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				results[j.netIdx][j.scIdx] = playEnemyBattle(d, scenarios[j.scIdx], allyNet, nets[j.netIdx])
			}
		}()
	}
	wg.Wait()

	summaries := make([]enemyEvalSummary, len(nets))
	for ni, outs := range results {
		sum := enemyEvalSummary{
			Total:    len(outs),
			ByOffset: map[int]*offsetStats{},
			ByStage:  map[string]*offsetStats{},
		}
		var rewSum, survSum, winTurnSum float64
		for _, o := range outs {
			rewSum += o.Reward
			sum.Rewards = append(sum.Rewards, o.Reward)
			sum.Buffs += float64(o.Buffs) / float64(len(outs))
			sum.IdleBuffs += float64(o.IdleBuffs) / float64(len(outs))
			sum.CasterTurns += o.CasterTurns
			sum.CasterDry += o.CasterDry
			sum.CasterCasts += float64(o.CasterCasts) / float64(len(outs))
			survSum += float64(o.AliveAllies)
			if o.EnemyWon {
				sum.EnemyWins++
				winTurnSum += float64(o.Rounds)
			}
			os := sum.ByOffset[o.Offset]
			if os == nil {
				os = &offsetStats{}
				sum.ByOffset[o.Offset] = os
			}
			os.Total++
			os.RewardSum += o.Reward
			os.SurvSum += float64(o.AliveAllies)
			if o.EnemyWon {
				os.Wins++
				os.WinTurnSum += float64(o.Rounds)
			}

			ss := sum.ByStage[o.StageID]
			if ss == nil {
				ss = &offsetStats{}
				sum.ByStage[o.StageID] = ss
			}
			ss.Total++
			ss.RewardSum += o.Reward
			ss.SurvSum += float64(o.AliveAllies)
			if o.EnemyWon {
				ss.Wins++
				ss.WinTurnSum += float64(o.Rounds)
			}
		}
		if sum.Total > 0 {
			sum.AvgReward = rewSum / float64(sum.Total)
			sum.AvgSurvivors = survSum / float64(sum.Total)
		}
		if sum.EnemyWins > 0 {
			sum.AvgWinRounds = winTurnSum / float64(sum.EnemyWins)
		}
		summaries[ni] = sum
	}
	return summaries
}

func runEnemyMode(d *content.Data, allyNetPath, outPath, targetsFlag string, popSize, eliteSize, gens int, route string) {
	t0 := time.Now()
	allyNet := loadAllyDeepNet(allyNetPath)

	stageIDs := strings.Split(targetsFlag, ",")
	trainOffsets := []int{0, 2}
	trainSeeds := []uint64{1, 2, 3}
	valSeeds := []uint64{101, 102, 103}
	oodOffsets := []int{0, 2, 4}
	oodSeeds := []uint64{201, 202, 203, 204}
	par := max(4, runtime.NumCPU())

	fmt.Printf("=== Enemy Deep AI CEM Training (Opponent: Ally DEEP AI) ===\n")
	fmt.Printf("Stages: %s | TrainOffsets=%v TrainSeeds=%v ValSeeds=%v | Par=%d\n",
		targetsFlag, trainOffsets, trainSeeds, valSeeds, par)

	trainSc := buildEnemyScenarios(d, allyNet, route, stageIDs, trainOffsets, trainSeeds)
	valSc := buildEnemyScenarios(d, allyNet, route, stageIDs, trainOffsets, valSeeds)
	fmt.Printf("Built %d train scenarios, %d val scenarios (%.1fs)\n", len(trainSc), len(valSc), time.Since(t0).Seconds())

	// Evaluate baseline greedy AI vs zero-init EnemyEval on Val
	baseSums := evalEnemyNetBatch(d, allyNet, []*ai.EnemyWeightNet{nil, ai.NewZeroEnemyWeightNet()}, valSc, par)
	greedyVal := baseSums[0]
	zeroVal := baseSums[1]
	fmt.Printf("Val Baseline [GREEDY hard]:      Score=%.2f | EnemyWin=%d/%d (%.1f%%) | AvgAllySurv=%.2f | AvgWinTurn=%.1f\n",
		greedyVal.AvgReward, greedyVal.EnemyWins, greedyVal.Total, 100*float64(greedyVal.EnemyWins)/float64(max(1, greedyVal.Total)),
		greedyVal.AvgSurvivors, greedyVal.AvgWinRounds)
	fmt.Printf("Val Baseline [EXTREME-BASE]:     Score=%.2f | EnemyWin=%d/%d (%.1f%%) | AvgAllySurv=%.2f | AvgWinTurn=%.1f\n",
		zeroVal.AvgReward, zeroVal.EnemyWins, zeroVal.Total, 100*float64(zeroVal.EnemyWins)/float64(max(1, zeroVal.Total)),
		zeroVal.AvgSurvivors, zeroVal.AvgWinRounds)

	dim := ai.EnemyParamCount
	b2Start := dim - ai.EnemyOutputDim
	mean := make([]float64, dim)
	sigma := make([]float64, dim)
	for i := range sigma {
		if i >= b2Start {
			sigma[i] = 0.14 // direct residual biases: explore freely
		} else {
			sigma[i] = 0.03 // context MLP weights: regularized to prevent overfitting
		}
	}

	rng := rand.New(rand.NewPCG(2026, 1214))
	bestValScore := zeroVal.AvgReward
	bestParams := slices.Clone(mean)

	fmt.Printf("\nRunning Disjoint CEM Evolution (Pop=%d, Elite=%d, Gens=%d, Params=%d)...\n", popSize, eliteSize, gens, dim)
	for gen := 0; gen < gens; gen++ {
		gt0 := time.Now()
		popParams := make([][]float64, popSize)
		nets := make([]*ai.EnemyWeightNet, popSize)
		popParams[0] = slices.Clone(mean)
		nets[0] = ai.EnemyWeightNetFromParams(popParams[0])
		for k := 1; k < popSize; k++ {
			p := make([]float64, dim)
			for i := range dim {
				p[i] = mean[i] + sigma[i]*rng.NormFloat64()
			}
			popParams[k] = p
			nets[k] = ai.EnemyWeightNetFromParams(p)
		}

		sums := evalEnemyNetBatch(d, allyNet, nets, trainSc, par)
		order := make([]int, popSize)
		for i := range order {
			order[i] = i
		}
		sort.Slice(order, func(i, j int) bool { return sums[order[i]].AvgReward > sums[order[j]].AvgReward })

		// Validate top-2 on disjoint Val scenarios
		valSums := evalEnemyNetBatch(d, allyNet, []*ai.EnemyWeightNet{nets[order[0]], nets[order[1]]}, valSc, par)
		topVal := valSums[0]
		topIdx := order[0]
		if valSums[1].AvgReward > topVal.AvgReward {
			topVal = valSums[1]
			topIdx = order[1]
		}
		mark := ""
		if topVal.AvgReward > bestValScore {
			bestValScore = topVal.AvgReward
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
			minSig := 0.008
			if i >= b2Start {
				minSig = 0.02
			}
			sigma[i] = max(minSig, 0.85*math.Sqrt(v))
		}
		mean = nextMean

		avgTrain := 0.0
		for _, s := range sums {
			avgTrain += s.AvgReward / float64(popSize)
		}
		fmt.Printf("  Gen %02d: TrainBest=%.2f (Win %d/%d) Mean=%.2f | Val=%.2f (Win %d/%d, BestVal=%.2f)%s (%.1fs)\n",
			gen+1, sums[order[0]].AvgReward, sums[order[0]].EnemyWins, sums[order[0]].Total, avgTrain,
			topVal.AvgReward, topVal.EnemyWins, topVal.Total, bestValScore, mark, time.Since(gt0).Seconds())
	}

	bestNet := ai.EnemyWeightNetFromParams(bestParams)
	if outPath != "" {
		b, _ := json.MarshalIndent(bestNet, "", "  ")
		if err := os.WriteFile(outPath, b, 0644); err != nil {
			panic(err)
		}
		fmt.Printf("\nSaved best EnemyWeightNet to %s (%d bytes)\n", outPath, len(b))
	}

	// OOD Benchmark across offsets 0, +2, +4
	fmt.Printf("\n=== OOD Benchmark (Seeds=%v, Offsets=%v) ===\n", oodSeeds, oodOffsets)
	oodSc := buildEnemyScenarios(d, allyNet, route, stageIDs, oodOffsets, oodSeeds)
	printEnemyComparison(d, allyNet, []string{"GREEDY (hard)", "EXTREME-BASE", "EXTREME-DEEP", "EXTREME-BIAS"},
		[]*ai.EnemyWeightNet{nil, ai.NewZeroEnemyWeightNet(), bestNet, biasOnly(bestNet)}, oodSc, stageIDs, oodOffsets, par)
	fmt.Printf("\n총 소요 시간: %.1fs\n", time.Since(t0).Seconds())
}

// biasOnly keeps the net's direct residuals and drops its context layers.
func biasOnly(n *ai.EnemyWeightNet) *ai.EnemyWeightNet {
	b := ai.NewZeroEnemyWeightNet()
	copy(b.B2, n.B2)
	return b
}

// runEnemyEvalMode compares saved nets (label=path, comma separated) with GREEDY and EXTREME-BASE on given seeds.
func runEnemyEvalMode(d *content.Data, allyNetPath, nets, targetsFlag, seedsFlag, route string) {
	allyNet := loadAllyDeepNet(allyNetPath)
	labels := []string{"GREEDY (hard)", "EXTREME-BASE"}
	list := []*ai.EnemyWeightNet{nil, ai.NewZeroEnemyWeightNet()}
	for _, item := range strings.Split(nets, ",") {
		label, path, ok := strings.Cut(strings.TrimSpace(item), "=")
		if !ok {
			continue
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			panic(err)
		}
		var n ai.EnemyWeightNet
		if err := json.Unmarshal(raw, &n); err != nil {
			panic(err)
		}
		if len(n.B2) != ai.EnemyOutputDim || len(n.W2) != ai.EnemyOutputDim*ai.EnemyHiddenDim {
			panic(fmt.Errorf("%s: not a %d-output net", path, ai.EnemyOutputDim))
		}
		labels, list = append(labels, label), append(list, &n)
	}
	var seeds []uint64
	for _, s := range strings.Split(seedsFlag, ",") {
		v, err := strconv.ParseUint(strings.TrimSpace(s), 10, 64)
		if err != nil {
			panic(err)
		}
		seeds = append(seeds, v)
	}
	stageIDs := strings.Split(targetsFlag, ",")
	offsets := []int{0, 2, 4}
	sc := buildEnemyScenarios(d, allyNet, route, stageIDs, offsets, seeds)
	fmt.Printf("=== Enemy eval: %s | Seeds=%v Offsets=%v | %d battles each ===\n", targetsFlag, seeds, offsets, len(sc))
	printEnemyComparison(d, allyNet, labels, list, sc, stageIDs, offsets, max(4, runtime.NumCPU()))
}

// printEnemyComparison plays every net over the same scenarios; each is paired with labels[0] (GREEDY) and labels[1] (BASE).
func printEnemyComparison(d *content.Data, allyNet *ai.ContextWeightNet, labels []string, nets []*ai.EnemyWeightNet, sc []enemyScenario, stageIDs []string, offsets []int, par int) {
	sums := evalEnemyNetBatch(d, allyNet, nets, sc, par)

	fmt.Printf("\n| 구분 | 종합점수 | BASE와의 차이 (짝비교 ±표준오차) | GREEDY와의 차이 | 적 승률 | 평균 생존 아군 | 적 승리 평균 턴 | 버프/전 | 비위협 버프/전 | 책사 책략/전 | 책사 MP 고갈률 |\n|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|\n")
	for i, s := range sums {
		diff, se := pairedDiff(s.Rewards, sums[1].Rewards)
		gdiff, gse := pairedDiff(s.Rewards, sums[0].Rewards)
		fmt.Printf("| **%s** | **%.2f** | %+.2f ± %.2f | %+.2f ± %.2f | %d/%d (%.1f%%) | %.2f | %.1f | %.2f | %.2f | %.2f | %d/%d (%.1f%%) |\n",
			labels[i], s.AvgReward, diff, se, gdiff, gse, s.EnemyWins, s.Total, 100*float64(s.EnemyWins)/float64(max(1, s.Total)),
			s.AvgSurvivors, s.AvgWinRounds, s.Buffs, s.IdleBuffs, s.CasterCasts,
			s.CasterDry, s.CasterTurns, 100*float64(s.CasterDry)/float64(max(1, s.CasterTurns)))
	}

	fmt.Printf("\n### 아군 레벨 오프셋별 상세\n")
	fmt.Printf("| 아군 레벨 | 구분 | 점수 | 적 승률 | 평균 생존 아군 | 승리 평균 턴 |\n|---|---|---:|---:|---:|---:|\n")
	for _, off := range offsets {
		for i, s := range sums {
			os := s.ByOffset[off]
			if os == nil || os.Total == 0 {
				continue
			}
			fmt.Printf("| %+d | %s | %.2f | %d/%d (%.1f%%) | %.2f | %.1f |\n",
				off, labels[i], os.RewardSum/float64(os.Total), os.Wins, os.Total,
				100*float64(os.Wins)/float64(os.Total), os.SurvSum/float64(os.Total), os.WinTurnSum/float64(max(1, os.Wins)))
		}
	}

	fmt.Printf("\n### 스테이지별 적 승수·점수 (전체 오프셋 합산)\n| Stage |")
	for _, l := range labels {
		fmt.Printf(" %s |", l)
	}
	fmt.Printf("\n|---|%s\n", strings.Repeat("---:|", len(labels)))
	for _, rawID := range stageIDs {
		sid := strings.TrimSpace(rawID)
		if sums[0].ByStage[sid] == nil {
			continue
		}
		fmt.Printf("| %s |", sid)
		for _, s := range sums {
			st := s.ByStage[sid]
			fmt.Printf(" %d/%d · %.1f |", st.Wins, st.Total, st.RewardSum/float64(st.Total))
		}
		fmt.Println()
	}
}

// pairedDiff is the mean of a-b over the same scenarios and its standard error.
func pairedDiff(a, b []float64) (mean, se float64) {
	n := float64(len(a))
	if n < 2 {
		return 0, 0
	}
	for i := range a {
		mean += (a[i] - b[i]) / n
	}
	v := 0.0
	for i := range a {
		d := a[i] - b[i] - mean
		v += d * d / (n - 1)
	}
	return mean, math.Sqrt(v / n)
}
