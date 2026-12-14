package autoplay

import (
	"fmt"
	"io"
	"maps"
	"slices"
	"sort"
	"strings"
	"sync"

	"srpg/internal/content"
	"srpg/internal/core"
	"srpg/internal/storage"
)

// CalibrateOptions configures per-stage difficulty calibration around each stage's reference level L(n).
type CalibrateOptions struct {
	Difficulty string
	Route      string // "romance" (default: 1막·2막·2막-연의), "virtual" (1막·2막·2막-가상·3막-가상), or "all"
	Stage      string // optional single or comma-separated stage ID filter (e.g. "B06" or "B01,B02")
	Stages     int    // optional limit on number of stages from the start of the route (0 = all)
	Trials     int    // seeds played per offset (default 10)
	Target     int    // target wins out of Trials (default 8)
	FirstSeed  uint64 // first seed (default 1)
	MinOffset  int    // lowest offset relative to stage level to test (default -10)
	MaxOffset  int    // highest offset relative to stage level to test (default 15)
	Par        int    // maximum battles run concurrently (default 8)
	Log        io.Writer
}

// OffsetProbe is the outcome of playing Trials seeds of a stage at BaseLevel+Offset.
type OffsetProbe struct {
	Offset    int            `json:"offset"`
	Level     int            `json:"level"`
	Wins      int            `json:"wins"`
	Trials    int            `json:"trials"`
	AvgRounds float64        `json:"avg_rounds"`
	Losses    map[string]int `json:"losses,omitempty"`
}

// StageCalibration is the calibrated level offset for one battle stage.
type StageCalibration struct {
	Stage        string        `json:"stage"`
	Name         string        `json:"name"`
	Act          string        `json:"act"`
	Node         string        `json:"node"`
	Order        int           `json:"order"`
	BaseLevel    int           `json:"base_level"`
	Reached      bool          `json:"reached"`
	AtFloor      bool          `json:"at_floor,omitempty"`
	TargetOffset int           `json:"target_offset"`
	TargetLevel  int           `json:"target_level"`
	TargetWins   int           `json:"target_wins"`
	TargetRounds float64       `json:"target_rounds"`
	BaseWins     int           `json:"base_wins"`
	BaseRounds   float64       `json:"base_rounds"`
	Probes       []OffsetProbe `json:"probes"`
}

// CalibrationReport aggregates calibration results across all selected stages.
type CalibrationReport struct {
	Player     string             `json:"player"`
	Difficulty string             `json:"difficulty"`
	Route      string             `json:"route"`
	Trials     int                `json:"trials"`
	Target     int                `json:"target"`
	MinOffset  int                `json:"min_offset"`
	MaxOffset  int                `json:"max_offset"`
	Stages     []StageCalibration `json:"stages"`
}

// RouteBattleNodes returns battle waypoints in story order for route ("romance", "virtual", or "all").
func RouteBattleNodes(d *content.Data, route string) ([]content.Waypoint, error) {
	if route == "" {
		route = "romance"
	}
	var out []content.Waypoint
	for _, w := range d.Waypoints() {
		if w.Stage == "" {
			continue
		}
		switch route {
		case "romance":
			if strings.HasSuffix(w.Act, "가상") {
				continue
			}
		case "virtual":
			if strings.HasSuffix(w.Act, "연의") {
				continue
			}
		case "all":
		default:
			return nil, fmt.Errorf("unknown route %q (want romance, virtual, or all)", route)
		}
		out = append(out, w)
	}
	return out, nil
}

// Calibrate measures, for every battle stage in the selected route, the lowest level offset relative to
// the stage's reference level L(n) at which the autoplay player wins at least opt.Target of opt.Trials seeds.
func Calibrate(d *content.Data, newPlayer func() Player, opt CalibrateOptions) (CalibrationReport, error) {
	if opt.Difficulty == "" {
		opt.Difficulty = "hard"
	}
	if opt.Route == "" {
		opt.Route = "romance"
	}
	if opt.Trials <= 0 {
		opt.Trials = 10
	}
	if opt.Target <= 0 {
		opt.Target = 8
	}
	if opt.Target > opt.Trials {
		return CalibrationReport{}, fmt.Errorf("target %d exceeds trials %d", opt.Target, opt.Trials)
	}
	if opt.FirstSeed == 0 {
		opt.FirstSeed = 1
	}
	if opt.MinOffset == 0 && opt.MaxOffset == 0 {
		opt.MinOffset, opt.MaxOffset = -10, 15
	}
	if opt.MinOffset > opt.MaxOffset {
		return CalibrationReport{}, fmt.Errorf("min-offset %d > max-offset %d", opt.MinOffset, opt.MaxOffset)
	}
	if opt.Par <= 0 {
		opt.Par = 8
	}

	wps, err := RouteBattleNodes(d, opt.Route)
	if err != nil {
		return CalibrationReport{}, err
	}
	if opt.Stage != "" {
		want := map[string]bool{}
		for _, s := range strings.Split(opt.Stage, ",") {
			if s = strings.TrimSpace(s); s != "" {
				want[s] = true
			}
		}
		var filtered []content.Waypoint
		for _, w := range wps {
			if want[w.Stage] {
				filtered = append(filtered, w)
			}
		}
		if len(filtered) == 0 {
			return CalibrationReport{}, fmt.Errorf("stage %q not found in route %q", opt.Stage, opt.Route)
		}
		wps = filtered
	}
	if opt.Stages > 0 && len(wps) > opt.Stages {
		wps = wps[:opt.Stages]
	}

	rep := CalibrationReport{
		Player:     newPlayer().Name(),
		Difficulty: opt.Difficulty,
		Route:      opt.Route,
		Trials:     opt.Trials,
		Target:     opt.Target,
		MinOffset:  opt.MinOffset,
		MaxOffset:  opt.MaxOffset,
		Stages:     make([]StageCalibration, len(wps)),
	}

	sem := make(chan struct{}, opt.Par)
	// Run up to 3 stages concurrently while sharing the global battle semaphore `sem`,
	// eliminating idle cores on the tail of each 10-trial probe without interleaving all 27 stages.
	stagePar := min(len(wps), max(1, min(3, opt.Par/2)))
	stageSem := make(chan struct{}, stagePar)
	var logMu, errMu sync.Mutex
	var firstErr error
	setErr := func(e error) {
		if e == nil {
			return
		}
		errMu.Lock()
		if firstErr == nil {
			firstErr = e
		}
		errMu.Unlock()
	}
	var wg sync.WaitGroup
	for i, wp := range wps {
		wg.Add(1)
		stageSem <- struct{}{}
		go func(idx int, w content.Waypoint) {
			defer wg.Done()
			defer func() { <-stageSem }()
			sc, err := calibrateStage(d, w, newPlayer, opt, sem)
			if err != nil {
				setErr(err)
				return
			}
			rep.Stages[idx] = sc
			if opt.Log != nil {
				logMu.Lock()
				fmt.Fprintln(opt.Log, formatStageCalibrationLine(sc, opt.Trials, opt.Target))
				logMu.Unlock()
			}
		}(i, wp)
	}
	wg.Wait()
	if firstErr != nil {
		return rep, firstErr
	}
	return rep, nil
}

func calibrateStage(d *content.Data, wp content.Waypoint, newPlayer func() Player, opt CalibrateOptions, sem chan struct{}) (StageCalibration, error) {
	st := d.Stages[d.StageIndex(wp.Stage)]
	rules := d.ForDifficulty(opt.Difficulty).Rules
	baseLevel := rules.StageLevel(st.Order)
	lo := max(opt.MinOffset, 1-baseLevel)
	hi := min(opt.MaxOffset, rules.MaxLevel-baseLevel)

	sc := StageCalibration{
		Stage:     st.ID,
		Name:      st.Name,
		Act:       wp.Act,
		Node:      wp.Node,
		Order:     st.Order,
		BaseLevel: baseLevel,
	}

	cache := map[int]OffsetProbe{}
	probe := func(offset int) (OffsetProbe, error) {
		if p, ok := cache[offset]; ok {
			return p, nil
		}
		level := baseLevel + offset
		// Keep offset 0 exact (full Trials) for accurate BaseWins; enable early stopping on other offsets.
		earlyStop := offset != 0
		p, err := runOffsetProbe(d, wp.Node, level, offset, opt.Difficulty, opt.FirstSeed, opt.Trials, opt.Target, earlyStop, newPlayer, sem)
		if err != nil {
			return OffsetProbe{}, err
		}
		cache[offset] = p
		return p, nil
	}

	// Always measure reference level (offset 0) when in range.
	p0, err := probe(0)
	if err != nil {
		return sc, err
	}
	sc.BaseWins = p0.Wins
	sc.BaseRounds = p0.AvgRounds

	if p0.Wins >= opt.Target {
		// Already passes at reference level; binary search [lo, 0] for the lowest passing offset.
		if lo < 0 {
			pLo, err := probe(lo)
			if err != nil {
				return sc, err
			}
			if pLo.Wins >= opt.Target {
				sc.Reached = true
				sc.AtFloor = baseLevel+lo <= 1
				sc.TargetOffset = lo
				sc.TargetLevel = pLo.Level
				sc.TargetWins = pLo.Wins
				sc.TargetRounds = pLo.AvgRounds
			} else {
				left, right := lo, 0 // left fails, right passes
				for left+1 < right {
					mid := left + (right-left)/2
					pm, err := probe(mid)
					if err != nil {
						return sc, err
					}
					if pm.Wins >= opt.Target {
						right = mid
					} else {
						left = mid
					}
				}
				pr := cache[right]
				sc.Reached = true
				sc.AtFloor = pr.Level <= 1
				sc.TargetOffset = right
				sc.TargetLevel = pr.Level
				sc.TargetWins = pr.Wins
				sc.TargetRounds = pr.AvgRounds
			}
		} else {
			sc.Reached = true
			sc.AtFloor = p0.Level <= 1
			sc.TargetOffset = 0
			sc.TargetLevel = p0.Level
			sc.TargetWins = p0.Wins
			sc.TargetRounds = p0.AvgRounds
		}
	} else {
		// Fails at reference level; binary search (0, hi].
		if hi > 0 {
			pHi, err := probe(hi)
			if err != nil {
				return sc, err
			}
			if pHi.Wins >= opt.Target {
				left, right := 0, hi // left fails, right passes
				for left+1 < right {
					mid := left + (right-left)/2
					pm, err := probe(mid)
					if err != nil {
						return sc, err
					}
					if pm.Wins >= opt.Target {
						right = mid
					} else {
						left = mid
					}
				}
				pr := cache[right]
				sc.Reached = true
				sc.TargetOffset = right
				sc.TargetLevel = pr.Level
				sc.TargetWins = pr.Wins
				sc.TargetRounds = pr.AvgRounds
			}
		}
	}

	offsets := slices.Sorted(maps.Keys(cache))
	for _, off := range offsets {
		sc.Probes = append(sc.Probes, cache[off])
	}
	return sc, nil
}

func runOffsetProbe(d *content.Data, node string, level, offset int, difficulty string, firstSeed uint64, trials, target int, earlyStop bool, newPlayer func() Player, sem chan struct{}) (OffsetProbe, error) {
	// Prepare the party once for this (node, level) and reuse its snapshot across all trial seeds.
	baseSnap, err := prepareStageSnapshot(d, node, level, difficulty, firstSeed, newPlayer())
	if err != nil {
		return OffsetProbe{}, err
	}

	out := OffsetProbe{Offset: offset, Level: level}
	losses := map[string]int{}
	maxLosses := trials - target

	var mu sync.Mutex
	var firstErr error
	var totalRounds, done, lossCount int
	stop := false

	// Launch trials dynamically so we stop spawning new ones as soon as target is reached or impossible.
	var wg sync.WaitGroup
	for t := 0; t < trials; t++ {
		mu.Lock()
		shouldStop := stop || firstErr != nil
		mu.Unlock()
		if shouldStop {
			break
		}
		sem <- struct{}{}
		mu.Lock()
		shouldStop = stop || firstErr != nil
		mu.Unlock()
		if shouldStop {
			<-sem
			break
		}
		wg.Add(1)
		go func(k int) {
			defer wg.Done()
			defer func() { <-sem }()
			won, rounds, loss, err := playStageFromSnapshot(d, baseSnap, firstSeed+uint64(k), newPlayer())
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				if firstErr == nil {
					firstErr = err
				}
				return
			}
			done++
			totalRounds += rounds
			if won {
				out.Wins++
			} else {
				lossCount++
				if loss != "" {
					losses[loss]++
				}
			}
			if earlyStop && (out.Wins >= target || lossCount > maxLosses) {
				stop = true
			}
		}(t)
	}
	wg.Wait()
	if firstErr != nil {
		return out, firstErr
	}
	out.Trials = done
	if done > 0 {
		out.AvgRounds = float64(totalRounds) / float64(done)
	}
	if len(losses) > 0 {
		out.Losses = losses
	}
	return out, nil
}

func prepareStageSnapshot(d *content.Data, node string, level int, difficulty string, seed uint64, p Player) (core.State, error) {
	e, err := core.NewAtWith(d, seed, node, difficulty, core.Start{
		Level:      level,
		ExactLevel: true,
		StoryGear:  true,
	})
	if err != nil {
		return core.State{}, err
	}
	e.SetDamagePct(storage.DefaultScalePct)
	e.SetXPPct(storage.DefaultScalePct)
	for range 200 {
		if len(e.Observe().Learning) == 0 {
			break
		}
		if _, err := e.Apply(p.Learn(e)); err != nil {
			return core.State{}, fmt.Errorf("%s learn: %w", node, err)
		}
	}
	p.Prepare(e, 1)
	if checked, ok := p.(interface{ AutoplayError() error }); ok && checked.AutoplayError() != nil {
		return core.State{}, checked.AutoplayError()
	}
	for range 200 {
		if len(e.Observe().Learning) == 0 {
			break
		}
		if _, err := e.Apply(p.Learn(e)); err != nil {
			return core.State{}, fmt.Errorf("%s post-prepare learn: %w", node, err)
		}
	}
	return e.Snapshot(), nil
}

func playStageFromSnapshot(d *content.Data, baseSnap core.State, seed uint64, p Player) (won bool, rounds int, loss string, err error) {
	s := baseSnap
	s.Seed = seed
	s.RNG = seed
	e, err := core.Restore(d, s)
	if err != nil {
		return false, 0, "", err
	}
	if _, err := e.Apply(core.Command{Kind: "start"}); err != nil {
		return false, 0, "", fmt.Errorf("start: %w", err)
	}
	if err := Battle(e, p, 20000); err != nil {
		return false, 0, "", fmt.Errorf("battle: %w", err)
	}
	o := e.Observe()
	if o.Result == "victory" {
		return true, o.Round, "", nil
	}
	return false, o.Round, lossReason(d, e), nil
}

// TraceStageAtLevel prepares stage at exact level (with StoryGear) and records one battle trace to w
// in the format cmd/_uidemo-vm -ui autoplay expects.
// SubCheckResult is one stage's outcome and secondary-objective tally at reference level.
type SubCheckResult struct {
	Stage      string
	Level      int
	Won        bool
	Rounds     int
	Loss       string
	Subs       int
	SubsTotal  int
	MissedSubs []string
}

// EvalStageSubs runs one stage at its reference level and reports victory and secondary objectives.
func EvalStageSubs(d *content.Data, wp content.Waypoint, difficulty string, seed uint64, p Player) (SubCheckResult, error) {
	idx := d.StageIndex(wp.Stage)
	if idx < 0 {
		return SubCheckResult{}, fmt.Errorf("unknown stage %s", wp.Stage)
	}
	lv := d.ForDifficulty(difficulty).Rules.StageLevel(d.Stages[idx].Order)
	res := SubCheckResult{Stage: wp.Stage, Level: lv}
	e, err := core.NewAtWith(d, seed, wp.Node, difficulty, core.Start{
		Level:      lv,
		ExactLevel: true,
		StoryGear:  true,
	})
	if err != nil {
		return res, err
	}
	e.SetDamagePct(storage.DefaultScalePct)
	e.SetXPPct(storage.DefaultScalePct)
	for range 200 {
		if len(e.Observe().Learning) == 0 {
			break
		}
		if _, err := e.Apply(p.Learn(e)); err != nil {
			return res, err
		}
	}
	p.Prepare(e, 1)
	if _, err := e.Apply(core.Command{Kind: "start"}); err != nil {
		return res, err
	}
	if err := Battle(e, p, 20000); err != nil {
		return res, err
	}
	o := e.Observe()
	res.Won = o.Result == "victory"
	res.Rounds = o.Round
	if !res.Won {
		res.Loss = lossReason(d, e)
	}
	for i, ok := range e.SubDone() {
		res.SubsTotal++
		if ok {
			res.Subs++
		} else if i < len(o.Map.Sub) {
			res.MissedSubs = append(res.MissedSubs, o.Map.Sub[i].ID)
		}
	}
	return res, nil
}

func TraceStageAtLevel(d *content.Data, stageID string, level int, difficulty string, seed uint64, p Player, w io.Writer) (won bool, rounds int, loss string, err error) {
	var node string
	for _, wp := range d.Waypoints() {
		if wp.Stage == stageID {
			node = wp.Node
			break
		}
	}
	if node == "" {
		return false, 0, "", fmt.Errorf("stage %q not found in waypoints", stageID)
	}
	e, err := core.NewAtWith(d, seed, node, difficulty, core.Start{
		Level:      level,
		ExactLevel: true,
		StoryGear:  true,
	})
	if err != nil {
		return false, 0, "", err
	}
	e.SetDamagePct(storage.DefaultScalePct)
	e.SetXPPct(storage.DefaultScalePct)
	for range 200 {
		if len(e.Observe().Learning) == 0 {
			break
		}
		if _, err := e.Apply(p.Learn(e)); err != nil {
			return false, 0, "", fmt.Errorf("%s learn: %w", node, err)
		}
	}
	p.Prepare(e, 1)
	if checked, ok := p.(interface{ AutoplayError() error }); ok && checked.AutoplayError() != nil {
		return false, 0, "", checked.AutoplayError()
	}
	for range 200 {
		if len(e.Observe().Learning) == 0 {
			break
		}
		if _, err := e.Apply(p.Learn(e)); err != nil {
			return false, 0, "", fmt.Errorf("%s post-prepare learn: %w", node, err)
		}
	}
	if err := BattleTraced(e, p, 20000, stageID, w); err != nil {
		return false, 0, "", fmt.Errorf("%s trace: %w", node, err)
	}
	o := e.Observe()
	if o.Result == "victory" {
		return true, o.Round, "", nil
	}
	return false, o.Round, lossReason(d, e), nil
}

func formatOffset(off int) string {
	if off > 0 {
		return fmt.Sprintf("+%d", off)
	}
	return fmt.Sprintf("%d", off)
}

func formatStageCalibrationLine(sc StageCalibration, trials, target int) string {
	if sc.Reached {
		floor := ""
		if sc.AtFloor {
			floor = " (최소 Lv1)"
		}
		return fmt.Sprintf("%-5s %-16s %-8s L=%-2d  base %2d/%-2d  target(%d/%d): %3s (Lv%-2d, %2d/%-2d, %.1fr)%s",
			sc.Stage, sc.Name, sc.Act, sc.BaseLevel, sc.BaseWins, trials, target, trials,
			formatOffset(sc.TargetOffset), sc.TargetLevel, sc.TargetWins, trials, sc.TargetRounds, floor)
	}
	best := OffsetProbe{Wins: -1}
	for _, p := range sc.Probes {
		if p.Wins > best.Wins {
			best = p
		}
	}
	return fmt.Sprintf("%-5s %-16s %-8s L=%-2d  base %2d/%-2d  target(%d/%d): 미달 (최고 %s Lv%-2d %2d/%-2d)",
		sc.Stage, sc.Name, sc.Act, sc.BaseLevel, sc.BaseWins, trials, target, trials,
		formatOffset(best.Offset), best.Level, best.Wins, trials)
}

// Markdown formats the calibration report as a Markdown document with a summary table and probe details.
func (r CalibrationReport) Markdown() string {
	var b strings.Builder
	fmt.Fprintf(&b, "# autoplay 스테이지별 난이도 측정 (%s · %s · %s)\n\n", r.Difficulty, r.Route, r.Player)
	fmt.Fprintf(&b, "- 조건: 난이도 `%s`, 루트 `%s`, 플레이어 `%s`, 오프셋당 `%d`회 시도, 목표 `%d/%d` 승 이상\n",
		r.Difficulty, r.Route, r.Player, r.Trials, r.Target, r.Trials)
	fmt.Fprintf(&b, "- 탐색 범위: 기준 레벨 `L(n) = 1 + round(1.5 × (n - 1))` 대비 `%s` ~ `%s` (최소 Lv1)\n\n",
		formatOffset(r.MinOffset), formatOffset(r.MaxOffset))

	fmt.Fprintf(&b, "| 스테이지 | 이름 | 막 | 기준 Lv | 기준 승률 (0) | %d/%d 달성 오프셋 | 달성 Lv | 달성 승률 | 평균 턴 | 탐색 기록 |\n", r.Target, r.Trials)
	b.WriteString("|---|---|---|---:|---:|---:|---:|---:|---:|---|\n")

	var reachedCount, atFloorCount int
	var sumOffset int
	var minOff, maxOff int
	var unreached []string

	for _, sc := range r.Stages {
		var targetOffStr, targetLvStr, targetWinStr, targetRoundStr string
		if sc.Reached {
			targetOffStr = formatOffset(sc.TargetOffset)
			if sc.AtFloor {
				targetOffStr += " (Lv1)"
				atFloorCount++
			}
			targetLvStr = fmt.Sprintf("Lv%d", sc.TargetLevel)
			targetWinStr = fmt.Sprintf("%d/%d", sc.TargetWins, r.Trials)
			targetRoundStr = fmt.Sprintf("%.1f", sc.TargetRounds)
			if reachedCount == 0 || sc.TargetOffset < minOff {
				minOff = sc.TargetOffset
			}
			if reachedCount == 0 || sc.TargetOffset > maxOff {
				maxOff = sc.TargetOffset
			}
			sumOffset += sc.TargetOffset
			reachedCount++
		} else {
			targetOffStr = fmt.Sprintf(">%s (미달)", formatOffset(r.MaxOffset))
			targetLvStr = "-"
			best := OffsetProbe{Wins: -1}
			for _, p := range sc.Probes {
				if p.Wins > best.Wins {
					best = p
				}
			}
			targetWinStr = fmt.Sprintf("최고 %d/%d (%s)", best.Wins, r.Trials, formatOffset(best.Offset))
			targetRoundStr = "-"
			unreached = append(unreached, sc.Stage)
		}

		var probeParts []string
		for _, p := range sc.Probes {
			probeParts = append(probeParts, fmt.Sprintf("%s:%d/%d", formatOffset(p.Offset), p.Wins, p.Trials))
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %d | %d/%d | %s | %s | %s | %s | %s |\n",
			sc.Stage, sc.Name, sc.Act, sc.BaseLevel, sc.BaseWins, r.Trials,
			targetOffStr, targetLvStr, targetWinStr, targetRoundStr, strings.Join(probeParts, ", "))
	}

	b.WriteString("\n## 요약\n\n")
	fmt.Fprintf(&b, "- 전체 스테이지: %d개 (달성 %d개, 미달 %d개)\n", len(r.Stages), reachedCount, len(unreached))
	if reachedCount > 0 {
		offsets := make([]int, 0, reachedCount)
		for _, sc := range r.Stages {
			if sc.Reached {
				offsets = append(offsets, sc.TargetOffset)
			}
		}
		sort.Ints(offsets)
		median := float64(offsets[len(offsets)/2])
		if len(offsets)%2 == 0 {
			median = float64(offsets[len(offsets)/2-1]+offsets[len(offsets)/2]) / 2
		}
		fmt.Fprintf(&b, "- 달성 스테이지 오프셋: 평균 **%+.2f**, 중앙값 **%+.1f**, 범위 **%s ~ %s**",
			float64(sumOffset)/float64(reachedCount), median, formatOffset(minOff), formatOffset(maxOff))
		if atFloorCount > 0 {
			fmt.Fprintf(&b, " (최소 레벨 Lv1 도달 %d개 포함)", atFloorCount)
		}
		b.WriteString("\n")
	}
	if len(unreached) > 0 {
		fmt.Fprintf(&b, "- %s 이내 미달 스테이지: %s\n", formatOffset(r.MaxOffset), strings.Join(unreached, ", "))
	}
	return b.String()
}
