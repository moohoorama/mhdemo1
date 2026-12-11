package gui

import (
	"fmt"

	"srpg/internal/core"
	"srpg/internal/session"
)

func init() {
	demos["portrait-modals"] = demoPortraitModals
	demos["portrait-result"] = demoPortraitResult
	demos["portrait-duel"] = demoPortraitDuel
	demos["portrait-events"] = demoPortraitEvents
}

// demoPortraitEvents opens the -node battle waypoint as a player does (the placement, then 전투 시작) and lets the
// battle's opening events speak, the briefing closed: the lines show in the tall dialogue box.
func demoPortraitEvents(d *Demo) error {
	g := d.g
	g.request(session.Request{Op: "jump", Seed: 1, Node: d.node})
	e := g.S.Engine
	if e == nil {
		return fmt.Errorf("portrait-events needs a battle waypoint -node")
	}
	for l := e.Observe().Learners; len(l) > 0; l = e.Observe().Learners {
		if _, err := e.Apply(core.Command{Kind: "learn_close", Actor: l[0].ID}); err != nil {
			return err
		}
	}
	if e.Observe().Phase == "scenario" {
		if _, err := e.Apply(core.Command{Kind: "start"}); err != nil {
			return err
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
	g.S.Screen = "playing"
	if e.Observe().Phase == "deployment" {
		g.command(core.Command{Kind: "start"}) // through the game, so its events play out
	}
	cursorPos = func() (int, int) { return -1000, -1000 }
	d.step = func(f int) {
		if f > 20 && f%60 == 0 && len(g.modals) > 0 && g.modals[0].kind == "objective" {
			g.closeModal()
		}
	}
	return nil
}

// demoPortraitDuel plays the duel demo's transition, cut-in and duel with the battle's briefing out of the way (it
// holds the replay, so the plain duel demo stands still): the screen as it dims and narrows (frame 60 on), the cut-in
// (about 200), the duel with the officers' cards (300 on).
func demoPortraitDuel(d *Demo) error {
	cursorPos = func() (int, int) { return -1000, -1000 }
	d.step = func(f int) {
		if f == 0 {
			if err := d.g.PreviewDuelTransition(d.duel); err != nil {
				d.err = err
			}
		}
		d.g.modals = nil
	}
	return nil
}

// demoPortraitModals walks the windows laid out on the design on a phone held upright (-size 1080x2400 -uiscale 130):
// a promotion (frame 20), a trait (70), the campaign's end (120) and its closing on a fall (170), each over the
// -stage battle.
func demoPortraitModals(d *Demo) error {
	if err := d.battle(d.stage); err != nil {
		return err
	}
	g := d.g
	cursorPos = func() (int, int) { return -1000, -1000 }
	var promo promotionUp
	for _, c := range g.S.View().Characters {
		cl := g.S.Data.Classes[c.Class]
		if len(cl.Promotes) == 0 || g.S.Data.Characters[c.Def].Lord {
			continue
		}
		st, _ := g.S.Engine.CharacterStats(c.ID)
		after := st
		after.MaxHP, after.Attack, after.Defense = st.MaxHP+120, st.Attack+31, st.Defense+22
		promo = promotionUp{id: c.ID, from: c.Class, to: cl.Promotes[0], before: st, after: after}
		break
	}
	trait := ""
	for _, id := range sorted(g.S.Data.Traits) {
		trait = id
		break
	}
	d.step = func(f int) {
		switch f {
		case 20:
			g.modals = []*modal{{kind: "promotion", promo: promo}}
		case 70:
			g.modals = []*modal{{kind: "trait", trait: trait}}
		case 120, 170:
			g.modals = nil
			g.request(session.Request{Op: "new", Seed: 1})
			snap := g.S.Engine.Snapshot()
			snap.Phase, snap.Node, snap.Explore, snap.Ending = "complete", "", "", ""
			if f == 170 {
				for _, n := range g.S.Data.Nodes {
					if n.Kind == "end" {
						snap.Ending = n.ID
						break
					}
				}
			}
			if e, err := core.Restore(g.S.Data, snap); err == nil {
				g.S.Engine = e
			} else {
				d.err = err
			}
		}
	}
	return nil
}

// demoPortraitResult shows the result window on the -stage battle with every ally ranked: the victory (after the
// banner, frame 250) and the defeat (frame 330).
func demoPortraitResult(d *Demo) error {
	if err := d.battle(d.stage); err != nil {
		return err
	}
	g := d.g
	cursorPos = func() (int, int) { return -1000, -1000 }
	set := func(result string) {
		snap := g.S.Engine.Snapshot()
		snap.Phase, snap.Result, snap.Round = "result", result, 5
		m := &core.Merit{XP: map[string]int{}, From: map[string]int{}, Spoils: map[string]int{"money": 500, "bean": 2}}
		n := 0
		for _, u := range snap.Units {
			if u.Faction == "ally" && !u.AI {
				m.XP[u.Character] = 14000 - n*1500
				m.From[u.Character] = 1
				n++
			}
		}
		snap.Merit = m
		if e, err := core.Restore(g.S.Data, snap); err == nil {
			g.S.Engine = e
		} else {
			d.err = fmt.Errorf("result: %w", err)
		}
	}
	d.step = func(f int) {
		switch f {
		case 20:
			set("victory")
		case 280:
			set("defeat")
		}
	}
	return nil
}
