// Temporary tool: plays the whole campaign with the autoplay AIs and scores them (internal/autoplay).
//
//	go run ./cmd/_autoplay run -player rule -seeds 1,2,3
//	go run ./cmd/_autoplay evo -gens 8 -pop 16 -out reports/autoplay/genome.json
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime/pprof"
	"strconv"
	"strings"
	"sync"
	"time"

	"srpg/internal/ai"
	"srpg/internal/autoplay"
	"srpg/internal/content"
	"srpg/internal/core"
)

var (
	dir         = flag.String("content", "assets/data", "content directory")
	difficulty  = flag.String("difficulty", "hard", "difficulty id")
	seedsFlag   = flag.String("seeds", "1", "campaign seeds, comma-separated")
	// 기본 플레이어: rule(일반 규칙) | growth(성장 중심) | sub(부목표 중심)
	// 특수용 플레이어: base(구 기준선) | evo(진화 유전자) | search(탐색 롤아웃) | value(가치망) | policy(정책망) | neural(공동 학습 신경망)
	playerFlag  = flag.String("player", "rule", "기본: rule | deep | rushdeep | campaigndeep | growth | sub / 특수용: base | rush | evo | search | value | policy | neural")
	weightNet   = flag.String("weight-net", "docs/tools-ai-deep-weights.json", "deep: ContextWeightNet JSON weights")
	rushNet     = flag.String("rush-net", "docs/tools-ai-rush-deep-weights.json", "rushdeep: RushWeightNet JSON weights")
	campaignNet = flag.String("campaign-net", "docs/tools-ai-campaign-deep-weights.json", "campaigndeep: CampaignWeightNet JSON weights")
	battleModel = flag.String("battle-model", "assets/autoplay/battle.json", "neural: battle policy and value networks")
	genomeFlag  = flag.String("genome", "reports/autoplay/genome.json", "the tuned genome (evo and the players built on it)")
	stages      = flag.Int("stages", 0, "battles to fight at most; 0 all")
	triesFlag   = flag.Int("tries", 5, "attempts per battle; 1 stops the campaign at the first defeat")
	resortie    = flag.Bool("resortie", false, "run: a lost battle is taken again keeping the levels it gained, as 재출진 does")
	requireSubs = flag.Bool("require-subs", false, "run: retry won battles (up to -tries) when any secondary objective is missed")
	anyHash     = flag.Bool("any-hash", false, "neural: play with a battle model trained on other game data")
	turnExtra   = flag.String("turn-extra", "", "run: more turns for some stages, as B21=5,B23=10 (measuring only; the data is not changed)")
	out         = flag.String("out", "", "file for the reports (JSON)")
	par         = flag.Int("par", 4, "campaigns played at once")
	kFlag       = flag.Int("k", 4, "search: candidates per decision")
	gens        = flag.Int("gens", 8, "evo: generations")
	models      = flag.String("models", "reports/autoplay", "where the learned models are kept")
	epochs      = flag.Int("epochs", 40, "train: passes over the rows")
	pop         = flag.Int("pop", 16, "evo: genomes per generation")
	elite       = flag.Int("elite", 4, "evo: genomes the next generation is drawn around")
	rFlag       = flag.Int("r", 2, "search: dice per candidate")
	depthFlag   = flag.Int("depth", 1, "search: rounds to look ahead")
	traceDir    = flag.String("trace", "", "directory for per-campaign battle traces (JSONL)")
	traceStage  = flag.String("trace-stage", "", "stage ID to trace; empty traces every stage")
	checkpoint  = flag.String("checkpoint", "", "replay: JSONL trace whose first prepared snapshot to play")
	shopFlag    = flag.Bool("shop", true, "run: visit shops for promotions and supplies")
	tapes       = flag.String("tapes", "", "run: zip the campaigns' tapes (every command, for replay) go into; default the -out file's name with .tapes.zip, \"-\" for none")
	strategy    = flag.String("strategy", "", "rule: strategy flags joined by +, as t-debuff+s-civil+d-trait (autoplay.StrategyFlags)")
	routeFlag   = flag.String("route", "romance", "calibrate: romance | virtual | all")
	stageFlag   = flag.String("stage", "", "calibrate: optional single stage ID filter")
	trialsFlag  = flag.Int("trials", 10, "calibrate: seeds per offset")
	targetFlag  = flag.Int("target", 8, "calibrate: target wins out of -trials")
	minOffFlag  = flag.Int("min-offset", -10, "calibrate: lowest offset relative to stage reference level")
	maxOffFlag  = flag.Int("max-offset", 15, "calibrate: highest offset relative to stage reference level")
	mdOut       = flag.String("md", "", "calibrate: optional path to write Markdown report")
	levelFlag   = flag.Int("level", 0, "trace: exact party level (0 uses stage reference level)")
	wantWinFlag = flag.Bool("want-win", false, "trace: try consecutive seeds starting from -seeds until a victory is recorded")
	cpuProf       = flag.String("cpuprofile", "", "write CPU profile to file")
	memProf       = flag.String("memprofile", "", "write heap profile to file")
	randomSeed    = flag.String("random-seed", "", "trait randomizer seed phrase (empty disables random mode)")
	randomEnemies = flag.Bool("random-enemies", false, "also randomize enemy/NPC officer traits when -random-seed is set")
	randomCount   = flag.Int("random-count", 10, "random-bench: number of random seeds to run per route")
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: _autoplay run|evo|train-value|train-policy|summary|replay|calibrate|trace [flags]")
		os.Exit(2)
	}
	cmd := os.Args[1]
	flag.CommandLine.Parse(os.Args[2:])
	if *cpuProf != "" {
		f, err := os.Create(*cpuProf)
		check(err)
		check(pprof.StartCPUProfile(f))
		defer func() { pprof.StopCPUProfile(); f.Close() }()
	}
	if *memProf != "" {
		defer func() {
			f, err := os.Create(*memProf)
			check(err)
			check(pprof.WriteHeapProfile(f))
			f.Close()
		}()
	}
	if *kFlag < 1 || *rFlag < 1 || *depthFlag < 1 || *par < 1 || *triesFlag < 1 {
		check(fmt.Errorf("k, r, depth and par must be positive"))
	}
	d, err := content.Load(*dir)
	if err == nil && *turnExtra != "" {
		for _, kv := range strings.Split(*turnExtra, ",") {
			id, n, _ := strings.Cut(kv, "=")
			extra, aerr := strconv.Atoi(n)
			check(aerr)
			for k, st := range d.Stages {
				if st.ID == id {
					st.TurnLimit += extra
					d.Stages[k] = st
				}
			}
		}
		d.Hash += "+turn-extra:" + *turnExtra // tapes of this run replay only with the same change
	}
	check(err)
	if *randomSeed != "" {
		d = d.ForRandom(content.RandomOptions{Seed: *randomSeed, Enemies: *randomEnemies})
	}
	switch cmd {
	case "run":
		run(d)
	case "random-bench":
		randomBench(d)
	case "evo":
		evo(d)
	case "summary":
		summary(d, flag.Args())
	case "train-value":
		trainValue(d)
	case "train-policy":
		trainPolicy(d)
	case "replay":
		replay(d)
	case "calibrate":
		calibrate(d)
	case "trace":
		traceStageCmd(d)
	case "subcheck":
		subcheckCmd(d)
	default:
		check(fmt.Errorf("unknown command %s", cmd))
	}
}

func subcheckCmd(d *content.Data) {
	wps, err := autoplay.RouteBattleNodes(d, *routeFlag)
	check(err)
	if *stageFlag != "" {
		var f []content.Waypoint
		for _, w := range wps {
			if w.Stage == *stageFlag {
				f = append(f, w)
			}
		}
		wps = f
	}
	seed := seeds()[0]
	results := make([]autoplay.SubCheckResult, len(wps))
	sem := make(chan bool, *par)
	var wg sync.WaitGroup
	t := time.Now()
	for i, wp := range wps {
		wg.Add(1)
		go func(i int, wp content.Waypoint) {
			defer wg.Done()
			sem <- true
			defer func() { <-sem }()
			r, err := autoplay.EvalStageSubs(d, wp, *difficulty, seed, player(d, *playerFlag))
			check(err)
			results[i] = r
		}(i, wp)
	}
	wg.Wait()
	wins, subs, total := 0, 0, 0
	for _, r := range results {
		st := "win "
		if !r.Won {
			st = "LOSS(" + r.Loss + ")"
		} else {
			wins++
		}
		subs += r.Subs
		total += r.SubsTotal
		missed := ""
		if len(r.MissedSubs) > 0 {
			missed = fmt.Sprintf(" missed=%v", r.MissedSubs)
		}
		fmt.Printf("%-5s Lv%-2d %-12s r%-2d subs %d/%d%s\n", r.Stage, r.Level, st, r.Rounds, r.Subs, r.SubsTotal, missed)
	}
	fmt.Printf("\nsubcheck (%s, %s, %s, s%d): wins %d/%d  subs %d/%d  (%v)\n",
		*playerFlag, *difficulty, *routeFlag, seed, wins, len(results), subs, total, time.Since(t).Round(time.Second))
}

func traceStageCmd(d *content.Data) {
	if *stageFlag == "" || *out == "" {
		check(fmt.Errorf("trace requires -stage and -out"))
	}
	idx := d.StageIndex(*stageFlag)
	if idx < 0 {
		check(fmt.Errorf("unknown stage %s", *stageFlag))
	}
	lv := *levelFlag
	if lv <= 0 {
		lv = d.ForDifficulty(*difficulty).Rules.StageLevel(d.Stages[idx].Order)
	}
	startSeed := seeds()[0]
	maxTries := 1
	if *wantWinFlag {
		maxTries = 20
	}
	check(os.MkdirAll(filepath.Dir(*out), 0o755))
	for i := range maxTries {
		seed := startSeed + uint64(i)
		var buf bytes.Buffer
		won, rounds, loss, err := autoplay.TraceStageAtLevel(d, *stageFlag, lv, *difficulty, seed, player(d, *playerFlag), &buf)
		check(err)
		if !*wantWinFlag || won {
			check(os.WriteFile(*out, buf.Bytes(), 0o644))
			res := "victory"
			if !won {
				res = "defeat(" + loss + ")"
			}
			fmt.Printf("%s Lv%d seed %d: %s round %d -> %s\n", *stageFlag, lv, seed, res, rounds, *out)
			return
		}
	}
	check(fmt.Errorf("%s Lv%d did not win in %d seeds from %d", *stageFlag, lv, maxTries, startSeed))
}

func calibrate(d *content.Data) {
	t := time.Now()
	rep, err := autoplay.Calibrate(d, func() autoplay.Player {
		return player(d, *playerFlag)
	}, autoplay.CalibrateOptions{
		Difficulty: *difficulty,
		Route:      *routeFlag,
		Stage:      *stageFlag,
		Stages:     *stages,
		Trials:     *trialsFlag,
		Target:     *targetFlag,
		MinOffset:  *minOffFlag,
		MaxOffset:  *maxOffFlag,
		Par:        *par,
		Log:        os.Stdout,
	})
	check(err)
	md := rep.Markdown()
	fmt.Println()
	fmt.Print(md)
	fmt.Printf("\ncalibrate (%s, %s, %s): %v\n", *playerFlag, *difficulty, *routeFlag, time.Since(t).Round(time.Second))
	if *out != "" {
		check(os.MkdirAll(filepath.Dir(*out), 0o755))
		b, err := json.MarshalIndent(rep, "", " ")
		check(err)
		check(os.WriteFile(*out, b, 0o644))
	}
	if *mdOut != "" {
		check(os.MkdirAll(filepath.Dir(*mdOut), 0o755))
		check(os.WriteFile(*mdOut, []byte(md), 0o644))
	}
}

// replay compares battle policies from an actual campaign's preparation without raising levels or restocking.
func replay(d *content.Data) {
	f, err := os.Open(*checkpoint)
	check(err)
	defer f.Close()
	var start struct {
		Stage    string
		Try      int
		Snapshot core.State
	}
	check(json.NewDecoder(f).Decode(&start))
	if start.Stage == "" || start.Snapshot.Phase != "scenario" {
		check(fmt.Errorf("checkpoint must start with a prepared campaign snapshot"))
	}
	e, err := core.Restore(d, start.Snapshot)
	check(err)
	p := player(d, *playerFlag)
	_, err = e.Apply(core.Command{Kind: "start"})
	check(err)
	t := time.Now()
	check(autoplay.Battle(e, p, 20000))
	o := e.Observe()
	fmt.Printf("%s %s seed %d try %d: %s round %d (%v)\n", p.Name(), start.Stage, o.Seed, start.Try, o.Result, o.Round, time.Since(t).Round(time.Second))
	for _, u := range o.UnitViews {
		if u.Faction == "ally" && !u.AI {
			fmt.Printf("  %-16s Lv%-2d HP %5d/%-5d (%d,%d)\n", u.ID, u.Level, u.HP, u.Stats.MaxHP, u.X, u.Y)
		}
	}
	if *out != "" {
		b, err := json.MarshalIndent(o, "", " ")
		check(err)
		check(os.WriteFile(*out, b, 0o644))
	}
}

func seeds() []uint64 {
	var out []uint64
	for _, s := range strings.Split(*seedsFlag, ",") {
		n, err := strconv.ParseUint(strings.TrimSpace(s), 10, 64)
		check(err)
		out = append(out, n)
	}
	return out
}

func run(d *content.Data) {
	ss := seeds()
	reps := make([]autoplay.Report, len(ss))
	sem := make(chan bool, *par)
	var wg sync.WaitGroup
	t := time.Now()
	var archive *autoplay.TapeArchive
	if path := *tapes; path != "-" {
		if path == "" && *out != "" {
			path = strings.TrimSuffix(*out, ".json") + ".tapes.zip"
		}
		if path != "" {
			var err error
			archive, err = autoplay.OpenTapeArchive(path)
			check(err)
		}
	}
	for i, s := range ss {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- true
			defer func() { <-sem }()
			p := player(d, *playerFlag)
			if !*shopFlag {
				p = struct{ autoplay.Player }{p}
			}
			opt := autoplay.Options{Difficulty: *difficulty, Route: *routeFlag, Seed: s, Stages: *stages, Tries: *triesFlag, Resortie: *resortie, RequireSubs: *requireSubs, Log: os.Stdout, TraceStage: *traceStage}
			if *traceDir != "" {
				check(os.MkdirAll(*traceDir, 0o755))
				f, err := os.Create(filepath.Join(*traceDir, fmt.Sprintf("%s-%d.jsonl", p.Name(), s)))
				check(err)
				defer f.Close()
				opt.Trace = f
			}
			var tape bytes.Buffer
			if archive != nil {
				opt.Tape = &tape
			}
			r, err := autoplay.Run(d, p, opt)
			check(err)
			reps[i] = r
			if archive != nil {
				check(archive.Add(fmt.Sprintf("%s-%s-s%d.jsonl", strings.ReplaceAll(p.Name(), "/", "_"), *difficulty, s), tape.Bytes()))
			}
		}()
	}
	wg.Wait()
	if archive != nil {
		check(archive.Close())
	}
	for _, r := range reps {
		fmt.Println(autoplay.Summary(r))
	}
	fmt.Printf("%s: %v\n", *playerFlag, time.Since(t).Round(time.Second))
	if *out != "" {
		check(os.MkdirAll(filepath.Dir(*out), 0o755))
		b, _ := json.MarshalIndent(reps, "", " ")
		check(os.WriteFile(*out, b, 0o644))
	}
}

// player는 이름에 맞는 자동 플레이어를 만든다.
// 기본: rule | growth | sub. 나머지(base, evo, search, value, policy, neural)는 비교·탐색·학습용 특수 플레이어다.
func player(d *content.Data, name string) autoplay.Player {
	switch name {
	case "base":
		return autoplay.Baseline(d)
	case "rush":
		return &autoplay.RushPlayer{Label: "rush", D: d, G: autoplay.DefaultGenome()}
	case "rule":
		g, err := autoplay.Strategy(autoplay.DefaultGenome(), *strategy)
		check(err)
		label := "rule"
		if *strategy != "" {
			label = *strategy
		}
		return &autoplay.RulePlayer{Label: label, D: d, G: g}
	case "deep":
		g, err := autoplay.Strategy(autoplay.DefaultGenome(), *strategy)
		check(err)
		raw, err := os.ReadFile(*weightNet)
		check(err)
		var net ai.ContextWeightNet
		check(json.Unmarshal(raw, &net))
		return &autoplay.RulePlayer{Label: "deep", D: d, G: g, WeightNet: &net}
	case "rushdeep":
		g, err := autoplay.Strategy(autoplay.DefaultGenome(), *strategy)
		check(err)
		raw, err := os.ReadFile(*rushNet)
		check(err)
		var net ai.RushWeightNet
		check(json.Unmarshal(raw, &net))
		return &autoplay.RulePlayer{Label: "rushdeep", D: d, G: g, RushNet: &net}
	case "growth":
		return autoplay.NewGrowthPlayer(d)
	case "sub":
		return autoplay.NewSubPlayer(d)
	case "campaigndeep", "campaign":
		raw, err := os.ReadFile(*campaignNet)
		check(err)
		var net ai.CampaignWeightNet
		check(json.Unmarshal(raw, &net))
		sp := autoplay.NewSubPlayer(d)
		sp.Label = "campaigndeep"
		sp.CampaignNet = &net
		return sp
	case "evo":
		return &autoplay.RulePlayer{Label: "evo", D: d, G: genome()}
	case "search":
		return searcher(d)
	case "neural":
		m, err := autoplay.LoadBattleModel(*battleModel)
		check(err)
		if m.ContentHash != d.Hash && !*anyHash {
			check(fmt.Errorf("battle model content hash differs; retrain against current game data"))
		}
		return &autoplay.NeuralPlayer{Searcher: autoplay.CampaignPlayer(d), Model: m}
	case "value":
		net, err := autoplay.LoadMLP(filepath.Join(*models, "value.json"))
		check(err)
		return &autoplay.ValuePlayer{Label: "value", D: d, G: genome(), Net: net, K: 6, P: 6}
	case "policy":
		act, err := autoplay.LoadMLP(filepath.Join(*models, "policy.json"))
		check(err)
		prep, err := autoplay.LoadMLP(filepath.Join(*models, "prep.json"))
		check(err)
		return &autoplay.PolicyPlayer{Label: "policy", D: d, G: genome(), ActNet: act, PrepNet: prep, K: *kFlag, P: 6}
	}
	check(fmt.Errorf("unknown player %s", name))
	return nil
}

func searcher(d *content.Data) *autoplay.Searcher {
	return &autoplay.Searcher{Label: "search", D: d, G: genome(), K: *kFlag, R: *rFlag, Depth: *depthFlag, P: 6, B: 3, Par: 8}
}

func trainValue(d *content.Data) {
	t := time.Now()
	states, starts := autoplay.CollectValue(d, autoplay.BattleNodes(d), seeds(), *difficulty, genome(), .25, 8)
	rows := append(states, starts...)
	fmt.Printf("value rows %d (%d battle starts) in %v\n", len(rows), len(starts), time.Since(t).Round(time.Second))
	net := autoplay.Train(rows, 32, *epochs, 1)
	fmt.Printf("value net: train loss %.3f, validation loss %.3f\n", net.TrainLoss, net.ValLoss)
	check(net.Save(filepath.Join(*models, "value.json")))
}

func trainPolicy(d *content.Data) {
	t := time.Now()
	acts, preps := autoplay.CollectPolicy(d, autoplay.BattleNodes(d), seeds(), *difficulty, *searcher(d), 2, os.Stdout)
	fmt.Printf("policy rows %d, preparation rows %d in %v\n", len(acts), len(preps), time.Since(t).Round(time.Second))
	act := autoplay.Train(acts, 48, *epochs, 2)
	fmt.Printf("policy net: train loss %.3f, validation loss %.3f\n", act.TrainLoss, act.ValLoss)
	check(act.Save(filepath.Join(*models, "policy.json")))
	prep := autoplay.Train(preps, 24, *epochs*3, 3)
	fmt.Printf("prep net: train loss %.3f, validation loss %.3f\n", prep.TrainLoss, prep.ValLoss)
	check(prep.Save(filepath.Join(*models, "prep.json")))
}

// summary prints a markdown table of run files.
func summary(d *content.Data, files []string) {
	fmt.Println("| AI | 끝까지 깬 판 | 이긴 전투(판당) | 시도 승률 | 첫 시도 승률 | 부목표 달성 | 레벨 점수 |")
	fmt.Println("|---|---|---|---|---|---|---|")
	for _, f := range files {
		b, err := os.ReadFile(f)
		check(err)
		var reps []autoplay.Report
		check(json.Unmarshal(b, &reps))
		for i := range reps {
			if reps[i].ExpectedBattles == 0 {
				reps[i].ExpectedBattles = len(autoplay.BattleNodes(d))
			}
			reps[i].Cleared = reps[i].Cleared && len(reps[i].Stages) == reps[i].ExpectedBattles
		}
		fmt.Println(autoplay.Total(reps).Row())
	}
}

// tuned is what evo saves.
type tuned struct {
	Genome      autoplay.Genome
	Fitness     float64
	Generations []autoplay.Generation
}

func genome() autoplay.Genome {
	b, err := os.ReadFile(*genomeFlag)
	check(err)
	var t tuned
	check(json.Unmarshal(b, &t))
	return t.Genome
}

func evo(d *content.Data) {
	t := time.Now()
	g, f, hist := autoplay.Evolve(d, autoplay.EvoOptions{Pop: *pop, Elite: *elite, Gens: *gens, Seeds: seeds(), Difficulty: *difficulty,
		Stages: *stages, Par: 8, Start: autoplay.DefaultGenome(), Log: os.Stdout})
	fmt.Printf("best %.1f %v (%v)\n", f, g, time.Since(t).Round(time.Second))
	b, _ := json.MarshalIndent(tuned{g, f, hist}, "", " ")
	check(os.MkdirAll(filepath.Dir(*genomeFlag), 0o755))
	check(os.WriteFile(*genomeFlag, b, 0o644))
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

type randomBenchRow struct {
	Route        string          `json:"route"`
	Label        string          `json:"label"`
	RandomSeed   string          `json:"random_seed"`
	Enemies      bool            `json:"enemies"`
	Completed    bool            `json:"completed"`
	StagesWon    int             `json:"stages_won"`
	TotalStages  int             `json:"total_stages"`
	TotalTries   int             `json:"total_tries"`
	TotalRetries int             `json:"total_retries"`
	FirstTryWins int             `json:"first_try_wins"`
	TotalRounds  int             `json:"total_rounds"`
	TotalLosses  int             `json:"total_losses"`
	StoppedAt    string          `json:"stopped_at,omitempty"`
	HardStages   map[string]int  `json:"hard_stages,omitempty"` // stage -> retries (>0)
	Summary      string          `json:"summary"`
	Report       autoplay.Report `json:"report"`
}

func randomBench(base *content.Data) {
	t0 := time.Now()
	routes := []string{"romance", "virtual"}
	if *routeFlag != "" && *routeFlag != "all" {
		routes = strings.Split(*routeFlag, ",")
	}
	phrases := []string{
		"천하 최강 제갈량",
		"팽성 오합지졸 태사자",
		"적벽 와신상담 관우",
		"관도 신출귀몰 조조",
		"장판파 일기당천 조운",
		"낙양 파죽지세 여포",
		"성도 백전백승 장비",
		"합비 질풍노도 장료",
		"이릉 화룡점정 육손",
		"오장원 천의무봉 사마의",
		"서주 배수진 유비",
		"한중 만부부당 황충",
		"형주 금상첨화 방통",
		"강동 풍림화산 주유",
		"업성 난공불락 원소",
		"양양 고군분투 조인",
		"장안 단기필마 마초",
		"건업 청출어람 여몽",
		"하비 절체절명 고순",
		"기산 권토중래 강유",
	}
	nSeeds := min(max(1, *randomCount), len(phrases))
	type spec struct {
		route   string
		label   string
		seed    string
		enemies bool
	}
	var specs []spec
	for _, rt := range routes {
		specs = append(specs, spec{route: rt, label: "기준(일반)", seed: "", enemies: false})
		for i := 0; i < nSeeds; i++ {
			ph := phrases[i]
			en := *randomEnemies
			tag := "아군+장비"
			if en {
				tag = "적포함"
			}
			specs = append(specs, spec{route: rt, label: fmt.Sprintf("랜덤%02d(%s)", i+1, tag), seed: ph, enemies: en})
		}
	}

	rows := make([]randomBenchRow, len(specs))
	sem := make(chan bool, *par)
	var wg sync.WaitGroup
	for i, sp := range specs {
		wg.Add(1)
		go func(idx int, s spec) {
			defer wg.Done()
			sem <- true
			defer func() { <-sem }()
			dd := base
			if s.seed != "" {
				dd = base.ForRandom(content.RandomOptions{Seed: s.seed, Enemies: s.enemies})
			}
			p := player(dd, *playerFlag)
			opt := autoplay.Options{
				Difficulty: *difficulty,
				Route:      s.route,
				Seed:       1,
				Stages:     *stages,
				Tries:      *triesFlag,
				Resortie:   *resortie,
			}
			r, err := autoplay.Run(dd, p, opt)
			check(err)
			tries, retries, first, rounds, losses, won := 0, 0, 0, 0, 0, 0
			hard := map[string]int{}
			stopped := ""
			for _, st := range r.Stages {
				tries += st.Tries
				if st.Won {
					won++
					if st.Tries == 1 {
						first++
					}
					if st.Tries > 1 {
						retries += st.Tries - 1
						hard[st.Stage] = st.Tries - 1
					}
				} else {
					retries += st.Tries
					hard[st.Stage] = st.Tries
					stopped = st.Stage
				}
				rounds += st.Rounds
				losses += len(st.Losses)
			}
			row := randomBenchRow{
				Route:        s.route,
				Label:        s.label,
				RandomSeed:   s.seed,
				Enemies:      s.enemies,
				Completed:    r.Cleared,
				StagesWon:    won,
				TotalStages:  len(r.Stages),
				TotalTries:   tries,
				TotalRetries: retries,
				FirstTryWins: first,
				TotalRounds:  rounds,
				TotalLosses:  losses,
				StoppedAt:    stopped,
				HardStages:   hard,
				Summary:      autoplay.Summary(r),
				Report:       r,
			}
			rows[idx] = row
			fmt.Printf("[%s] %-14s %-16s 완주=%-5v 클리어=%2d/%-2d 총재도전=%2d (1트=%2d) 턴=%3d 퇴각=%2d %s\n",
				s.route, s.label, s.seed, row.Completed, row.StagesWon, row.TotalStages,
				row.TotalRetries, row.FirstTryWins, row.TotalRounds, row.TotalLosses, row.StoppedAt)
		}(i, sp)
	}
	wg.Wait()
	if *out != "" {
		b, err := json.MarshalIndent(rows, "", "  ")
		check(err)
		check(os.WriteFile(*out, b, 0o644))
	}
	fmt.Printf("random-bench: %d campaigns done in %v\n", len(specs), time.Since(t0).Round(time.Second))
}
