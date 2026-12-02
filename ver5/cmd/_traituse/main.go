// Temporary tool: plays one battle node with the rule player at a level and strategy, and counts, for each
// officer, how often each skill could be used, how often the evaluator scored it at all, and how often it was
// chosen. Decisions where a skill was legal but another command won keep the top three scores.
//
//	go run ./cmd/_traituse -node c23-battle -level 38 -difficulty hard -seeds 4
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"slices"
	"sort"

	"srpg/internal/ai"
	"srpg/internal/autoplay"
	"srpg/internal/content"
	"srpg/internal/core"
	"srpg/internal/storage"
)

type use struct{ Legal, Scored, Chosen int }

type miss struct {
	Seed, Round  int
	Actor, Skill string
	Top          []string
}

type probe struct {
	*autoplay.RulePlayer
	seed   int
	counts map[string]map[string]*use // officer → skill ("attack" for the basic attack) → counts
	misses []miss
	trace  string
}

func (p *probe) Act(e *core.Engine, actor string) core.Command {
	r := ai.Rank(e, actor, p.G.Eval(p.D, e), true)
	legal := map[string]bool{}
	for _, c := range e.LegalActions(actor).Commands {
		if k := key(c); k != "" {
			legal[k] = true
		}
	}
	scored := map[string]bool{}
	for _, s := range r {
		if k := key(s.Command); k != "" {
			scored[k] = true
		}
	}
	if p.counts[actor] == nil {
		p.counts[actor] = map[string]*use{}
	}
	chosen := core.Command{Kind: "wait", Actor: actor}
	if len(r) > 0 {
		chosen = r[0].Command
	}
	if actor == p.trace {
		o := e.Observe()
		var me core.UnitView
		near := 0
		for _, u := range o.UnitViews {
			if u.ID == actor {
				me = u
			}
		}
		for _, u := range o.UnitViews {
			if u.Faction != me.Faction && u.HP > 0 && abs(u.X-me.X)+abs(u.Y-me.Y) <= 6 {
				near++
			}
			if u.ID != actor && u.HP > 0 && abs(u.X-me.X)+abs(u.Y-me.Y) == 1 {
				fmt.Printf("    beside %s %s (%d,%d) hp %d\n", u.Faction, u.ID, u.X, u.Y, u.HP)
			}
		}
		fmt.Printf("  r%d %s (%d,%d) hp %d/%d enemies<=6 %d → %s %s %s (%d,%d)\n", o.Round, actor, me.X, me.Y, me.HP, me.Stats.MaxHP, near, chosen.Kind, chosen.Skill, chosen.Target, chosen.X, chosen.Y)
		for _, s := range r[:min(40, len(r))] {
			fmt.Printf("      %.1f %s %s (%d,%d)\n", s.Score, s.Command.Kind, s.Command.Skill+s.Command.Target, s.Command.X, s.Command.Y)
		}
	}
	for k := range legal {
		u := p.counts[actor][k]
		if u == nil {
			u = &use{}
			p.counts[actor][k] = u
		}
		u.Legal++
		if scored[k] {
			u.Scored++
		}
		if key(chosen) == k {
			u.Chosen++
		} else if k != "attack" {
			var top []string
			for _, s := range r[:min(3, len(r))] {
				top = append(top, fmt.Sprintf("%s:%s→%s %.1f", s.Command.Kind, s.Command.Skill, s.Command.Target, s.Score))
			}
			for _, s := range r {
				if key(s.Command) == k {
					top = append(top, fmt.Sprintf("best %s %.1f", k, s.Score))
					break
				}
			}
			p.misses = append(p.misses, miss{p.seed, e.Observe().Round, actor, k, top})
		}
	}
	return chosen
}

func key(c core.Command) string {
	switch c.Kind {
	case "attack":
		return "attack"
	case "skill":
		return c.Skill
	case "item":
		return "item:" + c.Item
	}
	return ""
}

func main() {
	node := flag.String("node", "c23-battle", "battle node to start at")
	contentDir := flag.String("content", "assets/data", "content data directory")
	seeds := flag.Int("seeds", 4, "seeds, from 1")
	difficulty := flag.String("difficulty", "hard", "difficulty id")
	level := flag.Int("level", 0, "raise the player's officers to this level (0: the stage level)")
	strategy := flag.String("strategy", "", "strategy flags, as t-debuff+s-civil")
	trace := flag.String("trace", "", "print this officer's position, HP and choice at each of its turns")
	from := flag.String("from", "", "start from the prepared snapshot of this _autoplay JSONL trace instead of -node (played as is, no preparation)")
	out := flag.String("out", "", "write the counts and misses as JSON here")
	flag.Parse()
	d, err := content.Load(*contentDir)
	check(err)
	g, err := autoplay.Strategy(autoplay.DefaultGenome(), *strategy)
	check(err)
	p := &probe{RulePlayer: &autoplay.RulePlayer{Label: "rule", D: d, G: g}, counts: map[string]map[string]*use{}, trace: *trace}
	wins := 0
	traits := map[string][]string{}
	for seed := 1; seed <= *seeds; seed++ {
		p.seed = seed
		var e *core.Engine
		if *from != "" {
			f, err := os.Open(*from)
			check(err)
			var start struct{ Snapshot core.State }
			check(json.NewDecoder(f).Decode(&start))
			f.Close()
			start.Snapshot.RNG += uint64(seed-1) * 0x9e3779b97f4a7c15
			e, err = core.RestoreChanged(d, start.Snapshot)
			check(err)
		} else {
			e, err = core.NewAtWith(d, uint64(seed), *node, *difficulty, core.Start{Level: *level})
			check(err)
			e.SetDamagePct(storage.DefaultScalePct)
			e.SetXPPct(storage.DefaultScalePct)
		}
		for range 400 {
			if len(e.Observe().Learning) == 0 {
				break
			}
			_, err := e.Apply(g.Learn(d, e))
			check(err)
		}
		if *from == "" {
			p.Prepare(e, 1)
		}
		for _, c := range e.Observe().Characters {
			if slices.Contains(e.Observe().Deployment, c.ID) {
				traits[c.ID] = c.Learned
			}
		}
		if *trace != "" {
			hp := -1
			e.OnApply(func(c core.Command) {
				for _, u := range e.Observe().UnitViews {
					if u.ID == *trace {
						if hp >= 0 && u.HP != hp && c.Actor != *trace {
							fmt.Printf("    %s %s %s %s: %s hp %d→%d\n", c.Actor, c.Kind, c.Skill, c.Target, *trace, hp, u.HP)
						}
						hp = u.HP
					}
				}
			})
		}
		_, err = e.Apply(core.Command{Kind: "start"})
		check(err)
		check(autoplay.Battle(e, p, 20000))
		o := e.Observe()
		if o.Result == "victory" {
			wins++
		}
		fmt.Printf("seed %d: %s round %d\n", seed, o.Result, o.Round)
	}
	fmt.Printf("%s %s %s: win %d/%d\n", *node, *strategy, *difficulty, wins, *seeds)
	for _, id := range slices.Sorted(func(yield func(string) bool) {
		for k := range p.counts {
			if !yield(k) {
				return
			}
		}
	}) {
		fmt.Printf("%s %v\n", id, traits[id])
		ks := make([]string, 0)
		for k := range p.counts[id] {
			ks = append(ks, k)
		}
		sort.Strings(ks)
		for _, k := range ks {
			u := p.counts[id][k]
			fmt.Printf("   %-22s legal %4d scored %4d chosen %4d\n", k, u.Legal, u.Scored, u.Chosen)
		}
	}
	if *out != "" {
		b, _ := json.MarshalIndent(map[string]any{"wins": wins, "seeds": *seeds, "traits": traits, "counts": p.counts, "misses": p.misses}, "", " ")
		check(os.WriteFile(*out, b, 0o644))
	}
}

func abs(x int) int { return max(x, -x) }

func check(err error) {
	if err != nil {
		panic(err)
	}
}
