package autoplay

import (
	"testing"

	"srpg/internal/ai"
	"srpg/internal/content"
	"srpg/internal/core"
)

// TestB02NorthSouthCampsHoldUntilRound4 verifies that in B02 (영천 · 장사의 밤),
// the north (eastcamp) and south (westcamp) Yellow Turban camps hold out at least
// until Round 4 so allied AI (Cao Cao, Sun Jian, Huangfu Song, Zhu Jun) does not
// wipe them out on Turn 2-3 and intercept Bo Cai before he marches east on Turn 3.
func TestB02NorthSouthCampsHoldUntilRound4(t *testing.T) {
	base, err := content.Load("../../assets/data")
	if err != nil {
		t.Fatal(err)
	}
	d, err := base.ForRuleSet(content.RuleSetReform)
	if err != nil {
		t.Fatal(err)
	}

	diffs := []string{"casual", "easy", "normal", "hard", "extreme1", "extreme2"}
	for _, diff := range diffs {
		t.Run(diff, func(t *testing.T) {
			e, err := core.NewAtWith(d, 1, "c02-battle", diff, core.Start{StoryGear: true})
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

			checkedR4 := false
			var lastActor, lastKind string
			var lastRound int
			for range 2000 {
				obs := e.Observe()
				if obs.Phase != "battle" {
					t.Fatalf("battle ended prematurely at round %d (phase=%s, lastActor=%s, lastKind=%s) before Round 4", obs.Round, obs.Phase, lastActor, lastKind)
				}
				if obs.Round != lastRound {
					lastRound = obs.Round
					var nA, sA int
					for _, u := range obs.UnitViews {
						if u.HP > 0 && u.Faction == "enemy" && u.ID != "bocai" {
							if u.Group == "eastcamp" {
								nA++
							} else if u.Group == "westcamp" {
								sA++
							}
						}
					}
					t.Logf("  R%d start: north=%d south=%d", lastRound, nA, sA)
				}
				if obs.Round >= 4 {
					var northAlive, southAlive int
					var bocaiAlive, huangfusongAlive bool
					var bocaiX int
					for _, u := range obs.UnitViews {
						if u.HP <= 0 {
							continue
						}
						if u.ID == "bocai" {
							bocaiAlive = true
							bocaiX = u.X
						}
						if u.ID == "huangfusong" {
							huangfusongAlive = true
						}
						if u.Faction == "enemy" && u.ID != "bocai" {
							switch u.Group {
							case "eastcamp":
								northAlive++
							case "westcamp":
								southAlive++
							}
						}
					}
					if !huangfusongAlive {
						t.Fatalf("huangfusong defeated before Round 4")
					}
					if !bocaiAlive {
						t.Fatalf("bocai defeated before Round 4 (allied AI intercepted too early)")
					}
					if northAlive == 0 {
						t.Fatalf("north camp (eastcamp) wiped out before Round 4")
					}
					if southAlive == 0 {
						t.Fatalf("south camp (westcamp) wiped out before Round 4")
					}
					t.Logf("R4 start (%s): northAlive=%d southAlive=%d bocai=(x=%d)", diff, northAlive, southAlive, bocaiX)
					checkedR4 = true
					break
				}

				acted := false
				for _, u := range obs.UnitViews {
					if u.ActsIn(obs.Turn, obs.Army) && u.HP > 0 && !u.Done {
						c, err := ai.ChooseWithDuels(e, u.ID, true)
						if err != nil {
							t.Fatal(err)
						}
						// Keep player units holding the east choke (x >= 19) so this test
						// isolates north/south camp holding vs allied AI without player AI
						// rushing Bo Cai on Turn 3.
						if u.Faction == "ally" && !u.AI && c.Kind == "move" && c.X < 19 {
							c = core.Command{Kind: "wait", Actor: u.ID}
						}
						if _, err := e.Apply(c); err != nil {
							t.Fatal(err)
						}
						lastActor, lastKind = u.ID, c.Kind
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
			if !checkedR4 {
				t.Fatalf("did not reach Round 4 within step budget")
			}
		})
	}
}
