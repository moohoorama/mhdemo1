package gui

import (
	"fmt"
	"slices"

	"srpg/internal/core"
	"srpg/internal/session"
)

func init() {
	demos["transition"] = demoTransition
	demos["popup-transition"] = demoPopupTransition
	demos["victory-transition"] = demoVictoryTransition
}

// demoVictoryTransition puts a campaign battle in its victory result window, clicks "다음 이야기"
// (continue), and plays through the fade-out and fade-in into the post-battle story screen.
func demoVictoryTransition(d *Demo) error {
	g := d.g
	if err := d.battle(d.stage); err != nil {
		return err
	}
	snap := g.S.Engine.Snapshot()
	snap.Phase, snap.Result = "result", "victory"
	snap.Round = 5
	if e, err := core.Restore(g.S.Data, snap); err == nil {
		g.S.Engine = e
	}
	g.resultSkip = true
	d.playGame = true
	d.step = func(f int) {
		if f == 40 {
			g.command(core.Command{Kind: "continue"})
		}
	}
	return nil
}

// demoPopupTransition opens the difficulty window on the title screen, picks the first
// difficulty so the screen fades out into a new game, and plays through the fade-in so
// any popup flash after the fade-out can be inspected frame by frame.
func demoPopupTransition(d *Demo) error {
	g := d.g
	d.playGame = true
	d.step = func(f int) {
		switch f {
		case 20:
			g.openOverlay("difficulty")
		case 60:
			id := ""
			if ds := g.difficulties(); len(ds) > 0 {
				id = ds[0].ID
			}
			g.closeOverlays()
			g.request(session.Request{Op: "new", Seed: 1, Difficulty: id})
		}
	}
	return nil
}

// demoTransition reads from its chapter's start to the -node story node and on from there, a line every 90 frames, into whatever screen comes
// next (the deployment after a battle node), so the change between the two screens can be watched.
func demoTransition(d *Demo) error {
	if d.node == "" {
		return fmt.Errorf("transition needs -node")
	}
	g := d.g
	var start string
	for _, c := range g.S.Data.Chapters {
		if slices.Contains(c.Nodes, d.node) {
			start = c.Nodes[0]
		}
	}
	g.request(session.Request{Op: "jump", Seed: 1, Node: start})
	if g.S.Engine == nil {
		return fmt.Errorf("cannot start at %s", start)
	}
	for l := g.S.View().Learners; len(l) > 0; l = g.S.View().Learners {
		g.request(session.Request{Op: "command", Command: core.Command{Kind: "learn_close", Actor: l[0].ID}})
	}
	for i := 0; i < 200 && g.S.View().Node != d.node; i++ {
		g.request(session.Request{Op: "command", Command: core.Command{Kind: "next"}})
	}
	if n := g.S.View().Node; n != d.node {
		return fmt.Errorf("stopped at %s on the way to %s", n, d.node)
	}
	g.S.Settings.InstantText = true
	shown := 0
	d.step = func(f int) {
		defer g.watchScreen()
		if g.holdForTransition() {
			return
		}
		g.turnPage()
		if o := g.S.View(); o.Phase == "scenario" && o.Dialogue.Kind != "battle" {
			if g.sceneBusy() {
				shown = f
			} else if f-shown >= 90 {
				shown = f
				g.advanceDialogue()
			}
		}
		if o := g.S.View(); o.Phase == "scenario" && o.Dialogue.Kind == "battle" {
			g.startSortie() // in the same update as the click that reached it, as Update does
		}
	}
	return nil
}
