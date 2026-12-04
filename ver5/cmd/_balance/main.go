// Temporary tool for stage level balance (docs/stage_lv_balance.md): starts each stage with every
// officer who has joined by its battle at the stage level (Rules.StageLevel), as many as the stage
// takes, plays it with a player AI over several seeds and reports the win rate, the rounds and the
// levels the officers gained.
//
//	go run ./cmd/_balance                       every stage, careless player (rush)
//	go run ./cmd/_balance -stage B02 -player ai -seeds 10
package main

import (
	"flag"
	"fmt"
	"maps"
	"os"
	"slices"
	"sort"
	"strings"

	"srpg/internal/ai"
	"srpg/internal/content"
	"srpg/internal/core"
	"srpg/internal/storage"
)

func main() {
	dir := flag.String("content", "assets/data", "content directory")
	only := flag.String("stage", "", "only this stage id")
	player := flag.String("player", "rush", "rush (nearest enemy only), ai (the game's own AI) idle (the player's officers only wait: how long the AI allies hold alone) or idle-late (the AI until 여포 appears, then idle)")
	flag.BoolVar(&listen, "listen", false, "print what is odd about whom each battle line said during the play is said to")
	seeds := flag.Int("seeds", 5, "seeds per stage")
	first := flag.Int("first", 1, "first seed")
	damage := flag.Int("damage", storage.DefaultScalePct, "damage scale in percent, as the settings set it")
	xp := flag.Int("xp", storage.DefaultScalePct, "experience scale in percent, as the settings set it")
	offset := flag.Int("offset", 0, "the player's officers this many levels off the stage level")
	show := flag.Bool("show", false, "print every unit's numbers when the battle starts (seed 1)")
	flag.StringVar(&acts, "acts", "", "print every action these units (comma-separated ids, \"all\" for everyone) take, with its skill and target")
	flag.StringVar(&difficulty, "difficulty", "normal", "the campaign's difficulty (easy, normal, hard)")
	eval := flag.String("eval", "", "other weights for the player's units as n,m,threat,top,w (ai.ParseEval)")
	flag.Parse()
	if *eval != "" {
		x, err := ai.ParseEval(*eval)
		check(err)
		ai.Player = x
	}
	d, err := content.Load(*dir)
	check(err)
	for i, st := range d.Stages {
		if *only != "" && st.ID != *only {
			continue
		}
		level := d.ForDifficulty(difficulty).Rules.StageLevel(st.Order) + *offset
		var wins, rounds int
		gain := map[string][]float64{}
		var lost []string
		for seed := *first; seed < *first+*seeds; seed++ {
			res, round, gained, retreats := play(d, i, level, uint64(seed), *player, *damage, *xp, *show && seed == *first)
			if res == "victory" {
				wins++
			}
			rounds += round
			for id, g := range gained {
				gain[id] = append(gain[id], g)
			}
			lost = append(lost, retreats...)
		}
		fmt.Printf("%s %-14s Lv%-2d %s: win %d/%d, rounds %.1f", st.ID, st.Name, level, *player, wins, *seeds, float64(rounds)/float64(*seeds))
		ids := make([]string, 0, len(gain))
		for id := range gain {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		var parts []string
		for _, id := range ids {
			sum := 0.0
			for _, g := range gain[id] {
				sum += g
			}
			parts = append(parts, fmt.Sprintf("%s +%.1f", id, sum/float64(len(gain[id]))))
		}
		fmt.Printf(", levels: %s", strings.Join(parts, " "))
		if len(lost) > 0 {
			fmt.Printf(", retreats: %s", strings.Join(count(lost), " "))
		}
		fmt.Println()
	}
}

// listen prints, for every battle line said during the play, what is odd about whom it is said to (-listen).
var listen bool

var opposite = map[string]string{"NE": "SW", "SW": "NE", "NW": "SE", "SE": "NW"}

// heardCheck prints a row (kind, stage, speaker, listener, where, line) when the listener of a line is not on the
// field, or the speaker has their back or side to them, or they stand more than eight cells apart.
func heardCheck(stage string, sp core.Unit, text, listener string, heard []core.Unit) {
	row := func(kind, to, where string) {
		fmt.Printf("LISTEN\t%s\t%s\t%s\t%s\t%s\t%s\n", kind, stage, sp.ID, to, where, text)
	}
	if len(content.Listeners(listener)) > 0 && len(heard) == 0 {
		row("listener-off", listener, "")
	}
	for _, l := range heard {
		dx, dy := l.X-sp.X, l.Y-sp.Y
		where := fmt.Sprintf("%s (%d,%d) %s → %s (%d,%d) %s", sp.ID, sp.X, sp.Y, sp.Facing, l.ID, l.X, l.Y, l.Facing)
		ways := []string{content.Toward(content.Point{X: sp.X, Y: sp.Y}, content.Point{X: l.X, Y: l.Y})}
		if max(dx, -dx) == max(dy, -dy) { // on a diagonal either axis looks at them
			ways = []string{map[bool]string{true: "SE", false: "NW"}[dx > 0], map[bool]string{true: "SW", false: "NE"}[dy > 0]}
		}
		switch {
		case slices.Contains(ways, sp.Facing):
		case slices.Contains(ways, opposite[sp.Facing]) && len(ways) == 1:
			row("speaker-back", l.ID, where)
		case !slices.Contains(ways, opposite[sp.Facing]) || len(ways) == 2:
			if len(ways) == 2 {
				row("speaker-back", l.ID, where)
			} else {
				row("speaker-side", l.ID, where)
			}
		}
		if max(dx, -dx)+max(dy, -dy) > 8 {
			row("far", l.ID, where)
		}
	}
}

func count(ids []string) []string {
	n := map[string]int{}
	for _, id := range ids {
		n[id]++
	}
	var out []string
	for id, k := range n {
		out = append(out, fmt.Sprintf("%s×%d", id, k))
	}
	sort.Strings(out)
	return out
}

// difficulty is the campaign difficulty every battle is fought at.
var difficulty string

// acts lists the units whose actions -acts prints.
var acts string

// play fights stage i with the sortie at level, and returns the result, the last round,
// the levels each of the player's officers gained (fractions from experience) and who retreated.
func play(d *content.Data, i, level int, seed uint64, player string, damage, xp int, show bool) (string, int, map[string]float64, []string) {
	dd := *d
	dd.Characters = maps.Clone(d.Characters)
	for id, c := range dd.Characters {
		if c.Playable {
			c.Level = level
			dd.Characters[id] = c
		}
	}
	for _, n := range d.Nodes {
		if n.Kind == "battle" && n.Stage == d.Stages[i].ID {
			dd.Campaign.Start = n.ID
		}
	}
	dd.Campaign.Roster, dd.Campaign.Warehouse = sortie(d, d.Stages[i])
	dd.Campaign.Deployment = dd.Campaign.Roster
	e, err := core.NewGame(&dd, seed, difficulty)
	check(err)
	e.SimLevel(level)
	e.SetDamagePct(damage)
	e.SetXPPct(xp)
	if listen {
		e.OnLine = func(sp core.Unit, text, listener string, heard []core.Unit) {
			heardCheck(d.Stages[i].ID, sp, text, listener, heard)
		}
	}
	for c, ok := e.OwnerPiece(); ok; c, ok = e.OwnerPiece() {
		_, err := e.Apply(c)
		check(err)
	}
	_, err = e.Apply(core.Command{Kind: "start"})
	check(err)
	var retreats []string
	start := map[string]float64{}
	shown := false
	for step := 0; step < 20000; step++ {
		o := e.Observe()
		if o.Phase != "battle" && o.Phase != "deployment" {
			break
		}
		if listed := show && o.Phase == "battle" && !shown; listed {
			shown = true
			for _, u := range o.UnitViews {
				fmt.Printf("  %-6s %-18s %-15s Lv%-2d HP%5d atk%4d def%4d mind%4d agi%4d mor%4d\n", u.Faction+map[bool]string{true: "+ai"}[u.AI], u.ID, u.Class, u.Level, u.Stats.MaxHP, u.Stats.Attack, u.Stats.Defense, u.Stats.Mind, u.Stats.Agility, u.Stats.Morale)
			}
		}
		if o.Phase == "battle" {
			st := d.Stages[i]
			for _, u := range o.UnitViews {
				if u.HP > 0 && (u.X < 0 || u.Y < 0 || u.X >= st.Width || u.Y >= st.Height) {
					fmt.Printf("OUT OF MAP %s seed %d round %d: %s at (%d,%d), map %dx%d\n", st.ID, seed, o.Round, u.ID, u.X, u.Y, st.Width, st.Height)
				}
			}
		}
		for _, u := range o.UnitViews {
			if u.Faction == "ally" && !u.AI {
				if _, ok := start[u.ID]; !ok {
					start[u.ID] = float64(u.Level) + u.XPProgress/100
				}
			}
		}
		next := ai.Next
		switch player {
		case "rush":
			next = ai.RushNext
		case "idle":
			next = idleNext
		case "idle-late": // fights as the AI until 여포 takes the field, then only waits: the enemy comes on
			next = ai.Next
			for _, u := range o.UnitViews {
				if u.ID == "lubu" {
					next = idleNext
				}
			}
		}
		c, err := next(e)
		check(err)
		if acts != "" && c.Kind != "end" && (acts == "all" || slices.Contains(strings.Split(acts, ","), c.Actor)) {
			fmt.Printf("    r%d %s %s %s %s (%d,%d)\n", o.Round, c.Actor, c.Kind, d.Skills[c.Skill].Name, c.Target, c.X, c.Y)
			if d.Skills[c.Skill].Kind == content.KindMagic {
				printSpellChoices(e, d, c)
			}
		}
		r, err := e.Apply(c)
		check(err)
		for _, ev := range r.Events {
			if show && (ev.Kind == "heal" || ev.Kind == "item" || ev.Kind == "recover-hp" || ev.Kind == "pouch-heal" || ev.Kind == "retreat" || ev.Kind == "death" || ev.Kind == "duel" || ev.Kind == "speech" || ev.Kind == "damage" || ev.Kind == "critical") {
				fmt.Printf("    r%d %s %s %s%s %d", e.Observe().Round, ev.Kind, ev.Actor, ev.Target, ev.DuelID, ev.Amount)
				if ev.Text == "flight" {
					for _, u := range e.Observe().UnitViews {
						if u.ID == ev.Actor {
							fmt.Printf(" flight at (%d,%d)", u.X, u.Y)
						}
					}
				}
				fmt.Println()
			}
			if ev.Kind == "retreat" || ev.Kind == "death" {
				for _, u := range e.Observe().UnitViews {
					if u.ID == ev.Actor && u.Faction == "ally" && !u.AI {
						retreats = append(retreats, u.ID)
					} else if u.ID == ev.Actor && u.Faction != "enemy" && ev.Text != "flight" { // an escort beaten, not one that got away
						retreats = append(retreats, "npc:"+u.ID)
					}
				}
			}
		}
	}
	o := e.Observe()
	gained := map[string]float64{}
	for _, u := range o.UnitViews {
		if s, ok := start[u.ID]; ok {
			gained[u.ID] = float64(u.Level) + u.XPProgress/100 - s
		}
	}
	return o.Result, o.Round, gained, retreats
}

// sortie is who goes out to stage st: the officers it requires, then the starting roster and everyone the
// story joins on its way to the battle (content.Leads), up to the stage's limit; and the warehouse: the starting one with every piece
// of equipment the story grants before the battle, its explore talks and bonus objectives included.
func sortie(d *content.Data, st content.Stage) ([]string, map[string]int) {
	joined := append([]string{}, d.Campaign.Roster...)
	warehouse := maps.Clone(d.Campaign.Warehouse)
	if warehouse == nil {
		warehouse = map[string]int{}
	}
	grant := func(n content.Node) {
		if _, ok := d.Equipment[n.Item]; ok && n.Kind == "grant" {
			warehouse[n.Item] += n.Count
		}
	}
	var leads map[string]bool // the route to the battle: 가상 B26V leaves out 연의 25~27장 (곽준 joins there)
	for _, n := range d.Nodes {
		if n.Kind == "battle" && n.Stage == st.ID {
			leads = d.Leads(n.ID)
		}
	}
chapters:
	for _, c := range d.Chapters {
		for _, id := range c.Nodes {
			n := d.Node(id)
			if n.Kind == "battle" && n.Stage == st.ID {
				break chapters
			}
			if !leads[id] {
				continue
			}
			grant(n)
			if n.Kind == "battle" { // officers who join in the middle of an earlier battle (조운 in B19, 관우 in B20)
				for _, s := range d.Stages {
					if s.ID != n.Stage {
						continue
					}
					for _, ev := range s.Events {
						for _, a := range ev.Do {
							for _, sp := range a.Spawns {
								if a.Kind == "join" && !slices.Contains(joined, sp.Character) {
									joined = append(joined, sp.Character)
								}
							}
						}
					}
				}
			}
			if n.Kind == "explore" {
				for _, ev := range c.Events {
					grant(d.Node(ev))
					if x := d.Node(ev); x.Kind == "join" && !slices.Contains(joined, x.Character) {
						joined = append(joined, x.Character)
					}
				}
			}
			if n.Kind == "join" {
				joined = append(joined, n.Character)
			}
			if n.Kind == "leave" {
				joined = slices.DeleteFunc(joined, func(id string) bool { return id == n.Character })
			}
		}
	}
	var ids []string
	for _, id := range append(append([]string{}, st.Required...), joined...) {
		if slices.Contains(joined, id) && !slices.Contains(ids, id) && !slices.Contains(st.Reserve, id) && !slices.Contains(st.Excluded, id) && len(ids) < st.Max {
			ids = append(ids, id)
		}
	}
	for _, id := range st.Reserve { // they sortie on top of the count
		if slices.Contains(joined, id) {
			ids = append(ids, id)
		}
	}
	return ids, warehouse
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// idleNext lets the player's officers stand where they were deployed; everyone else plays as ai.Next does.
func idleNext(e *core.Engine) (core.Command, error) {
	o := e.Observe()
	if o.Phase == "battle" && len(o.Learning) == 0 {
		for _, u := range o.UnitViews {
			if u.ActsIn(o.Turn, o.Army) && u.HP > 0 && !u.Done && u.Faction == "ally" && !u.AI {
				return core.Command{Kind: "wait", Actor: u.ID}, nil
			}
		}
	}
	return ai.Next(e)
}

// printSpellChoices lists, for a spell cast at a cell, every attack spell the caster could have cast at that cell
// instead: the damage it would deal (critical in brackets), its hit, and the ground, structure and state there.
func printSpellChoices(e *core.Engine, d *content.Data, c core.Command) {
	x, y := c.X, c.Y
	for _, v := range e.Observe().UnitViews {
		if c.Target != "" && v.ID == c.Target {
			x, y = v.X, v.Y
		}
	}
	cell := e.Cell(x, y)
	fmt.Printf("      at (%d,%d) cell %c%c%c:", x, y, cell.Ground, cell.Structure, cell.State)
	for _, alt := range e.LegalActions(c.Actor).Commands {
		if alt.Kind != "skill" || d.Skills[alt.Skill].Kind != content.KindMagic || alt.Target != c.Target || alt.X != c.X || alt.Y != c.Y {
			continue
		}
		p, err := e.Preview(alt)
		if err != nil {
			continue
		}
		sum := 0
		for _, v := range p.Damage {
			sum += v
		}
		fmt.Printf(" %s %d(%d) %.0f%%", d.Skills[alt.Skill].Name, sum, p.MaxDamage, p.Hit)
	}
	fmt.Println()
}
