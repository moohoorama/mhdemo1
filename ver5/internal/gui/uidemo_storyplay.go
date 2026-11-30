package gui

import (
	"fmt"

	"srpg/internal/core"
	"srpg/internal/session"
)

func init() { demos["storyplay"] = demoStoryPlay }

// demoStoryPlay puts a new game at the -node story node (any node, not only a waypoint) with the flags the story
// set before it, and lets the story play on by itself as a player who never clicks would see it: lines that wait for
// a click stay, narrations that fade by themselves (Bare) go on.
func demoStoryPlay(d *Demo) error {
	if d.node == "" {
		return fmt.Errorf("storyplay needs -node")
	}
	g := d.g
	g.request(session.Request{Op: "new", Seed: 1})
	if err := storySoFar(g, d.node); err != nil {
		return err
	}
	st := g.S.Engine.Snapshot()
	st.Node, st.Phase, st.Explore = d.node, "scenario", ""
	e, err := core.Restore(g.S.Data, st)
	if err != nil {
		return err
	}
	g.S.Engine, g.S.Screen = e, "playing"
	d.step = func(int) { g.turnPage() }
	return nil
}
