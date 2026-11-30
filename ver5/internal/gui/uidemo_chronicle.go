package gui

import (
	"fmt"
	"slices"
	"time"

	"srpg/internal/content"
	"srpg/internal/core"
	"srpg/internal/session"
	"srpg/internal/storage"
)

func init() { demos["chronicle"] = demoChronicle }

// demoChronicle fills the chronicle with the points of a game that has gone through the scenario's forks: the first
// arm of every fork but the last, a few waypoints into the last fork on its second arm, and a second game that took
// that fork's last arm. It shows the window opening on the newest point, then picks the first fork's first lane at
// 90, the last fork's last lane at 150, a point never reached at 210, the first recap between acts at 270, plays it
// again (다시 보기) from 300, turns on the debug setup (레벨과 전투 결과를 정해 시작) for a disc never reached at 2700,
// and from 2800 loads the point before the last fork. The states are waypoint starts (core.NewAt), not real play, so only the window can be
// judged from it.
func demoChronicle(d *Demo) error {
	g := d.g
	st, data := g.S.Store, g.S.Data
	ways := data.Waypoints()
	if len(data.Forks) == 0 {
		return fmt.Errorf("chronicle demo needs a scenario with forks")
	}
	first, lastFork := data.Forks[0], data.Forks[len(data.Forks)-1]
	at := func(node string) int {
		return slices.IndexFunc(ways, func(w content.Waypoint) bool { return w.Node == node })
	}
	split := at(lastFork.After)
	base := time.Now().Add(-9 * 24 * time.Hour)
	put := func(i int, route string, t time.Time) error {
		e, err := core.NewAt(data, 1, ways[i].Node, "")
		if err != nil {
			return err
		}
		return st.ChroniclePut(storage.ChronicleMeta{Node: ways[i].Node, Route: route, At: t, Level: 3 + i*2/3}, e.Snapshot())
	}
	routeOf := func(i int) string {
		switch f := data.ForkAt(ways[i].Node); {
		case f == nil:
			return ""
		case f.ID == lastFork.ID:
			return f.Arms[min(1, len(f.Arms)-1)].ID
		default:
			return f.Arms[0].ID
		}
	}
	for i := 0; i <= split+4 && i < len(ways); i++ {
		if err := put(i, routeOf(i), base.Add(time.Duration(i)*97*time.Minute)); err != nil {
			return err
		}
	}
	far := lastFork.Arms[len(lastFork.Arms)-1].ID
	for k := 1; k <= 3 && split+k < len(ways); k++ {
		if err := put(split+k, far, base.Add(30*time.Hour+time.Duration(k)*80*time.Minute)); err != nil {
			return err
		}
	}
	recap := max(0, slices.IndexFunc(ways, func(w content.Waypoint) bool { return w.Recap }))
	if recap+1 < len(ways) { // a game that went on past the recap, so it can be watched again
		if err := put(recap+1, routeOf(recap+1), base.Add(60*time.Hour)); err != nil {
			return err
		}
	}
	g.openOverlay("chronicle")
	pick := func(i int, route string) {
		for j, n := range g.chron.nodes {
			if n.w.Node == ways[i].Node && n.route == route {
				g.pickChronicle(j)
				g.chron.list.top = max(0, n.at.Y-chronicleGraphH/2)
			}
		}
	}
	d.step = func(f int) {
		if g.recap != nil { // the demo does not run the game's Update, which plays a recap
			g.updateRecap()
		}
		switch f {
		case 90:
			pick(at(first.After)+1, first.Arms[0].ID)
		case 150:
			pick(split+1, far)
		case 210:
			pick(at(first.After)+1, first.Arms[len(first.Arms)-1].ID)
		case 270:
			pick(recap, routeOf(recap))
		case 300:
			g.playRecap(ways[recap].Node)
		case 2700: // the debug build's setup: level and battle flags for any disc
			g.recap, g.Debug = nil, true
			g.chron.free = true
			g.openChronicle()
			pick(at(first.After)+1, first.Arms[len(first.Arms)-1].ID)
		case 2800:
			g.closeOverlays()
			g.request(session.Request{Op: "chronicle_load", Node: ways[split].Node, Discard: true})
		}
	}
	return nil
}
