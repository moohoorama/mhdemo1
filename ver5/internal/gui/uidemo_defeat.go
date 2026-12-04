package gui

import (
	"fmt"

	"srpg/internal/core"
	"srpg/internal/session"
)

func init() { demos["defeat"] = demoDefeat }

// demoDefeat starts the -node battle waypoint, places the party, opens the battle and puts it at a defeat, so the
// defeat window (재배치, 재출진, 불러오기, 시작 메뉴) shows; at frame 60 the hero has grown three levels in the lost
// try, and at frame 90 재출진 is taken.
func demoDefeat(d *Demo) error {
	g := d.g
	g.request(session.Request{Op: "jump", Seed: 1, Node: d.node})
	e := g.S.Engine
	if e == nil {
		return fmt.Errorf("defeat needs a battle waypoint -node")
	}
	for l := e.Observe().Learners; len(l) > 0; l = e.Observe().Learners {
		if _, err := e.Apply(core.Command{Kind: "learn_close", Actor: l[0].ID}); err != nil {
			return err
		}
	}
	if e.Observe().Phase == "scenario" {
		if _, err := e.Apply(core.Command{Kind: "start"}); err != nil {
			return fmt.Errorf("to deployment: %w", err)
		}
	}
	plan, err := e.DeploymentPlan()
	if err != nil {
		return err
	}
	for _, c := range plan {
		if _, err := e.Apply(c); err != nil {
			return err
		}
	}
	if e.Observe().Phase == "deployment" {
		if _, err := e.Apply(core.Command{Kind: "start"}); err != nil {
			return fmt.Errorf("to battle: %w (%s)", err, e.Observe().Phase)
		}
	}
	st := e.Snapshot()
	st.Phase, st.Result = "result", "defeat"
	for i := range st.Characters { // the lost try made every officer grow three levels
		st.Characters[i].Level += 3
	}
	r, err := core.Restore(g.S.Data, st)
	if err != nil {
		return err
	}
	g.S.Engine, g.S.Screen = r, "playing"
	d.step = func(f int) {
		if f == 90 {
			g.request(session.Request{Op: "resortie"})
		}
	}
	return nil
}
