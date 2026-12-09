package autoplay

import (
	"testing"

	"srpg/internal/ai"
	"srpg/internal/content"
	"srpg/internal/core"
)

func TestB39VFogConcealsEnemiesAtTurn1(t *testing.T) {
	d, err := content.Load("../../assets/data")
	if err != nil {
		t.Fatal(err)
	}
	e, err := core.NewAtWith(d, 1, "c39v-battle", "hard", core.Start{Level: 58, ExactLevel: true, StoryGear: true})
	if err != nil {
		t.Fatal(err)
	}
	for range 200 {
		obs := e.Observe()
		if len(obs.Learning) == 0 {
			break
		}
		if _, err := e.Apply(core.Command{Kind: "learn_close", Actor: obs.Learning[0]}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := e.Apply(core.Command{Kind: "start"}); err != nil {
		t.Fatal(err)
	}
	for range 50 {
		obs := e.Observe()
		if obs.Phase != "deployment" {
			break
		}
		cs, err := e.DeploymentPlan()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := e.Apply(cs[0]); err != nil {
			t.Fatal(err)
		}
	}
	o := e.Observe()
	if o.Phase != "battle" {
		t.Fatalf("expected phase battle, got %q", o.Phase)
	}
	vis := map[content.Point]bool{}
	for _, p := range e.FogVisionCells() {
		vis[p] = true
	}
	var visibleAtStart []string
	minX, maxX, minY, maxY := 999, -1, 999, -1
	for p := range vis {
		if p.X < minX {
			minX = p.X
		}
		if p.X > maxX {
			maxX = p.X
		}
		if p.Y < minY {
			minY = p.Y
		}
		if p.Y > maxY {
			maxY = p.Y
		}
	}
	for _, u := range o.Units {
		if u.Faction != "ally" && vis[content.Point{X: u.X, Y: u.Y}] {
			visibleAtStart = append(visibleAtStart, u.ID)
		}
	}
	t.Logf("B39V Turn 1 start (Phase=%s Round=%d Turn=%s Army=%s) FogVisionCells bbox: x=[%d..%d], y=[%d..%d], count=%d, visibleEnemies=%v",
		o.Phase, o.Round, o.Turn, o.Army, minX, maxX, minY, maxY, len(vis), visibleAtStart)
	if len(visibleAtStart) > 0 {
		t.Fatalf("enemies visible at Turn 1 start: %v", visibleAtStart)
	}

	// End player Turn 1 (player holds camp) and let Party + Enemy AI finish Round 1.
	if _, err := e.Apply(core.Command{Kind: "end"}); err != nil {
		t.Fatal(err)
	}
	for range 200 {
		obs := e.Observe()
		if obs.Phase != "battle" || obs.Round >= 2 {
			break
		}
		acted := false
		for _, u := range obs.UnitViews {
			if u.ActsIn(obs.Turn, obs.Army) && u.HP > 0 && !u.Done {
				c, err := ai.ChooseWithDuels(e, u.ID, true)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := e.Apply(c); err != nil {
					t.Fatal(err)
				}
				acted = true
				break
			}
		}
		if !acted {
			if _, err := e.Apply(core.Command{Kind: "end"}); err != nil {
				t.Fatal(err)
			}
		}
	}

	o2 := e.Observe()
	vis2 := map[content.Point]bool{}
	for _, p := range e.FogVisionCells() {
		vis2[p] = true
	}
	byGroup := map[string][]string{}
	byGroupPos := map[string][][2]int{}
	for _, u := range o2.Units {
		if u.Faction != "ally" && u.HP > 0 {
			byGroupPos[u.Group] = append(byGroupPos[u.Group], [2]int{u.X, u.Y})
			if vis2[content.Point{X: u.X, Y: u.Y}] {
				byGroup[u.Group] = append(byGroup[u.Group], u.ID)
			}
		}
	}
	t.Logf("B39V after Turn 1 march (Round %d Turn %s): visible west=%d (%v) north=%d (%v) east=%d (%v)",
		o2.Round, o2.Turn,
		len(byGroup["wu-west"]), byGroup["wu-west"],
		len(byGroup["wu-north"]), byGroup["wu-north"],
		len(byGroup["wu-east"]), byGroup["wu-east"])
	for _, g := range []string{"wu-west", "wu-north", "wu-east"} {
		if len(byGroup[g]) == 0 {
			t.Errorf("group %s did not enter FogVisionCells during Turn 1 enemy march; positions=%v", g, byGroupPos[g])
		}
	}
}
