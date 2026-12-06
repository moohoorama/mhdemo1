package gui

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"srpg/internal/autoplay"
	"srpg/internal/core"
	"srpg/internal/storage"
)

func init() { demos["battleplay"] = demoBattlePlay }

// demoBattlePlay starts the named stage at its real stage level (or stage:difficulty:level, e.g. B33V:hard:54)
// with StoryGear, promoted classes, and RulePlayer preparation, and lets the `rule` player fight at 2x speed.
func demoBattlePlay(d *Demo) error {
	g := d.g
	stageID, diff, overrideLvl := d.stage, "normal", 0
	if parts := strings.Split(d.stage, ":"); len(parts) >= 2 {
		stageID, diff = parts[0], parts[1]
		if len(parts) >= 3 {
			overrideLvl, _ = strconv.Atoi(parts[2])
		}
	}
	rulePlayer := &autoplay.RulePlayer{Label: "rule", D: g.S.Data, G: autoplay.DefaultGenome()}
	nodeID := ""
	for _, n := range g.S.Data.Nodes {
		if n.Kind == "battle" && n.Stage == stageID {
			nodeID = n.ID
			break
		}
	}
	if nodeID != "" {
		idx := g.S.Data.StageIndex(stageID)
		lvl := g.S.Data.ForDifficulty(diff).Rules.StageLevel(g.S.Data.Stages[idx].Order)
		if overrideLvl > 0 {
			lvl = overrideLvl
		}
		e, err := core.NewAtWith(g.S.Data, 1, nodeID, diff, core.Start{
			Level:      lvl,
			ExactLevel: true,
			StoryGear:  true,
		})
		if err != nil {
			return err
		}
		e.SetDamagePct(storage.DefaultScalePct)
		e.SetXPPct(storage.DefaultScalePct)
		for range 200 {
			if len(e.Observe().Learning) == 0 {
				break
			}
			if _, err := e.Apply(rulePlayer.Learn(e)); err != nil {
				return err
			}
		}
		rulePlayer.Prepare(e, 1)
		for range 200 {
			if len(e.Observe().Learning) == 0 {
				break
			}
			if _, err := e.Apply(rulePlayer.Learn(e)); err != nil {
				return err
			}
		}
		if _, err := e.Apply(core.Command{Kind: "start"}); err != nil {
			return err
		}
		if e.Deploying() {
			plan, err := e.DeploymentPlan()
			if err != nil {
				return err
			}
			for _, c := range plan {
				if _, err := e.Apply(c); err != nil {
					return err
				}
			}
		}
		g.S.Engine = e
		g.S.Screen = "playing"
		g.ensureField(e.Observe())
		g.sync(e.Observe())
		g.modals = nil
	} else if err := d.battle(d.stage); err != nil {
		return err
	}
	g.autoplay = false
	g.speed = 2
	g.S.Settings.Replay = "one"
	held, finished := 0, 0
	d.step = func(frame int) {
		if len(g.modals) > 0 && (!g.busy() || g.briefed()) {
			held++
			if held >= 45 {
				g.closeModal()
				held = 0
			}
			return
		}
		if g.busy() {
			return
		}
		e := g.S.Engine
		o := e.Observe()
		if o.Phase == "result" || o.Phase != "battle" {
			finished++
			if finished >= 120 {
				fmt.Fprintf(os.Stderr, "battleplay finished: %s %s round %d, %d frames\n", d.stage, o.Result, o.Round, frame)
				d.err = ebiten.Termination
			}
			return
		}
		if o.Turn == "ally" && o.Army == "" {
			var cmd core.Command
			if len(o.Learning) > 0 {
				cmd = rulePlayer.Learn(e)
			} else {
				actor := ""
				for _, u := range o.UnitViews {
					if u.ActsIn(o.Turn, o.Army) && u.Faction == "ally" && !u.AI && u.HP > 0 && !u.Done {
						actor = u.ID
						break
					}
				}
				if actor != "" {
					cmd = rulePlayer.Act(e, actor)
				} else {
					cmd = core.Command{Kind: "end"}
				}
			}
			r, err := e.Apply(cmd)
			if err != nil {
				d.err = err
				return
			}
			g.logCommand(cmd, r.Events)
			g.record(&o, r.Events)
			g.replayOne(o, cmd, r.Events)
			return
		}
		g.resolvePhase()
	}
	return nil
}
