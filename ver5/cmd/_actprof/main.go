// Temporary tool: plays one battle node with the GUI's 자동실행 search player and prints how long each ally
// command took to decide and each engine command took to apply, by round, with an optional CPU profile.
//
//	go run ./cmd/_actprof -node c26-battle -rounds 3 -cpu /tmp/c26.pprof
package main

import (
	"flag"
	"fmt"
	"os"
	"runtime/pprof"
	"sort"
	"time"

	"srpg/internal/autoplay"
	"srpg/internal/content"
	"srpg/internal/core"
)

type timed struct {
	*autoplay.Searcher
	acts map[string]time.Duration
	n    map[string]int
	e    *core.Engine
}

func (t *timed) Act(e *core.Engine, actor string) core.Command {
	start := time.Now()
	c := t.Searcher.Act(e, actor)
	t.acts[actor] += time.Since(start)
	t.n[actor]++
	return c
}

func main() {
	node := flag.String("node", "c26-battle", "battle node")
	diff := flag.String("difficulty", "casual", "difficulty")
	rounds := flag.Int("rounds", 3, "rounds to play")
	cpu := flag.String("cpu", "", "CPU profile file")
	flag.Parse()
	d, err := content.Load("assets/data")
	check(err)
	p := autoplay.CampaignPlayer(d)
	e, err := autoplay.StartAt(d, *node, 1, *diff, p.G)
	check(err)
	p.G.Prepare(d, e)
	_, err = e.Apply(core.Command{Kind: "start"})
	check(err)
	o := e.Observe()
	count := map[string]int{}
	for _, u := range o.UnitViews {
		if u.HP > 0 {
			count[u.Faction]++
		}
	}
	fmt.Println(*node, "units", count)
	if *cpu != "" {
		f, err := os.Create(*cpu)
		check(err)
		check(pprof.StartCPUProfile(f))
		defer pprof.StopCPUProfile()
	}
	t := &timed{Searcher: p, acts: map[string]time.Duration{}, n: map[string]int{}}
	var enemy time.Duration
	start := time.Now()
	for o.Round <= *rounds && o.Phase != "result" {
		before := time.Now()
		turn := o.Turn
		round := o.Round
		_ = autoplay.Battle(e, t, 1)
		if turn != "ally" {
			enemy += time.Since(before)
		}
		o = e.Observe()
		if o.Round != round {
			fmt.Printf("round %d done %.1fs\n", round, time.Since(start).Seconds())
		}
	}
	for _, u := range e.Observe().UnitViews {
		fmt.Printf("  unit %s %d,%d %d\n", u.ID, u.X, u.Y, u.HP)
	}
	var ids []string
	var total time.Duration
	for id := range t.acts {
		ids = append(ids, id)
		total += t.acts[id]
	}
	sort.Slice(ids, func(i, j int) bool { return t.acts[ids[i]] > t.acts[ids[j]] })
	fmt.Printf("ally decisions %.1fs, other turns %.1fs, wall %.1fs\n", total.Seconds(), enemy.Seconds(), time.Since(start).Seconds())
	for _, id := range ids {
		fmt.Printf("  %-14s %2d acts %6.2fs  %.2fs/act\n", id, t.n[id], t.acts[id].Seconds(), t.acts[id].Seconds()/float64(t.n[id]))
	}
}

func check(err error) {
	if err != nil {
		panic(err)
	}
}
