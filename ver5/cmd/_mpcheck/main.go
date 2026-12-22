// _mpcheck restores a save and plays the enemy's next turns with an EnemyWeightNet, listing every spell and buff cast:
// the check for bug #30 (buffs cast far from any fight). The allies stand still, or with -close step in front of the enemy.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"

	"srpg/internal/ai"
	"srpg/internal/content"
	"srpg/internal/core"
	"srpg/internal/storage"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	dir := flag.String("dir", "", "folder holding save-<slot>.json.gz")
	slot := flag.String("slot", "1", "slot")
	netPath := flag.String("net", "", "EnemyWeightNet JSON; empty for the embedded one")
	turns := flag.Int("turns", 2, "enemy turns to play")
	advance := flag.Bool("close", false, "allies played by the AI, so the fight is met")
	watch := flag.String("watch", "", "unit whose every command is listed")
	flag.Parse()
	d, err := content.Load("assets/data")
	check(err)
	st, err := storage.Store{Dir: *dir}.Load(*slot)
	check(err)
	e, err := core.RestoreChanged(d, st)
	check(err)
	net := ai.DefaultEnemyWeightNet()
	if *netPath != "" {
		raw, err := os.ReadFile(*netPath)
		check(err)
		net = &ai.EnemyWeightNet{}
		check(json.Unmarshal(raw, net))
	}
	fmt.Printf("stage %s round %d\n", d.Stages[st.Stage].ID, e.Observe().Round)
	idle, buffs, spells := 0, 0, 0
	for played := 0; played < *turns && e.Observe().Phase == "battle"; {
		o := e.Observe()
		if len(o.Learning) > 0 {
			c, _ := ai.Learning(e)
			_, err := e.Apply(c)
			check(err)
			continue
		}
		var u *core.UnitView
		for i := range o.UnitViews {
			if v := &o.UnitViews[i]; v.ActsIn(o.Turn, o.Army) && v.HP > 0 && !v.Done {
				u = v
				break
			}
		}
		if u == nil || (o.Turn == "ally" && !*advance) {
			if o.Turn == "enemy" {
				played++
			}
			_, err := e.Apply(core.Command{Kind: "end"})
			check(err)
			continue
		}
		c, err := ai.ChooseWithEnemyNet(e, u.ID, true, net)
		check(err)
		if u.ID == *watch {
			near := 99
			for _, v := range o.UnitViews {
				if v.Faction != "enemy" && v.HP > 0 {
					near = min(near, max(u.X-v.X, v.X-u.X)+max(u.Y-v.Y, v.Y-u.Y))
				}
			}
			fmt.Printf("  R%d %s %s %s%s at (%d,%d) mp %d hp %d nearest ally %d status %v\n", o.Round, u.ID, c.Kind, c.Skill, c.Target, u.X, u.Y, u.MP, u.HP, near, u.Status)
		}
		if u.Faction == "enemy" && c.Kind == "skill" {
			p, err := e.Preview(c)
			check(err)
			danger, near := false, 99
			for _, v := range o.UnitViews {
				if v.Faction == "enemy" || v.HP <= 0 {
					continue
				}
				near = min(near, max(u.X-v.X, v.X-u.X)+max(u.Y-v.Y, v.Y-u.Y))
				th := e.Threat(v.ID)
				for _, w := range o.UnitViews {
					danger = danger || slices.Contains(p.Targets, w.ID) && slices.Contains(th, content.Point{X: w.X, Y: w.Y})
				}
			}
			sk := d.Skills[c.Skill]
			if sk.Kind == content.KindBuff {
				buffs++
				if !danger {
					idle++
				}
			} else {
				spells++
			}
			fmt.Printf("  R%d %-22s %s(%s) mp %d/%d nearest ally %d in danger %v -> %s\n", o.Round, u.ID, sk.Name, sk.Kind, u.MP, u.Stats.MaxMP, near, danger, strings.Join(p.Targets, ","))
		}
		_, err = e.Apply(c)
		check(err)
	}
	o := e.Observe()
	fmt.Printf("ended round %d phase %s result %q\n", o.Round, o.Phase, o.Result)
	fmt.Printf("buffs %d (on units out of danger %d), other spells %d\n", buffs, idle, spells)
}
