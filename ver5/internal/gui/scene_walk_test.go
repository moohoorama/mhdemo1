package gui

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"testing"

	"srpg/internal/scenemap"
	"srpg/internal/scenes"
)

// TestSceneWalksStayOnOpenGround walks every scene's moves and patrols the way the scene screen does (scenePath:
// along u first, then v, through each Via) on the scene maps of format 2, and fails a walk that passes over a
// small tile the map's walking rules close (scenemap.Footing: through a fence, a wall, a tent, a table) or climbs
// from one height to another (up or off a cliff) by more than a stair's step (stepLift).
func TestSceneWalksStayOnOpenGround(t *testing.T) {
	book, err := scenes.Load("../../assets/scenes")
	if err != nil {
		t.Fatal(err)
	}
	d := sceneDemo(t)
	a := d.g.assets
	ids := make([]string, 0, len(book.Scenes))
	for id := range book.Scenes {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	n := 0
	for _, id := range ids {
		def := book.Scenes[id]
		art := a.Maps[def.Map]
		if art == nil || art.SceneMap == nil {
			continue
		}
		lift := func(step int) int { return a.SceneRules.Rules.Heights[strconv.Itoa(step)].Lift }
		for _, p := range sceneWalkProblems(def, art.SceneMap, scenemap.Footing(art.SceneMap, a.SceneRules), lift) {
			n++
			t.Errorf("%s %s", id, p)
		}
	}
	t.Logf("%d problems", n)
}

// sceneWalkProblems are the walks of the scene that cross closed small tiles of walk or change height on m by more
// than a step (lift gives a height level's pixels), one line each.
func sceneWalkProblems(def *scenes.Scene, m *scenemap.Map, walk *scenemap.Walk, lift func(int) int) []string {
	pos := map[string][2]float64{}
	for key, c := range def.Cast {
		if !c.Off && len(c.At) == 2 {
			pos[key] = [2]float64{c.At[0], c.At[1]}
		}
	}
	var out []string
	inside := func(t smallTile) bool {
		return t[0] >= walk.Origin[0] && t[1] >= walk.Origin[1] && t[0] < walk.Origin[0]+walk.W && t[1] < walk.Origin[1]+walk.H
	}
	// cross reports the first small tile on the way from p along path that is closed or of another height than the
	// one before it, leaving out the tiles it starts and ends on (where it stands is the placement check's) and those
	// off the picture (an entrance from beyond it).
	cross := func(p [2]float64, path [][2]float64) (smallTile, string) {
		if len(path) == 0 {
			return smallTile{}, ""
		}
		first, last := smallTileAt(p[0], p[1]), smallTileAt(path[len(path)-1][0], path[len(path)-1][1])
		prev := first
		for _, q := range path {
			steps := int(math.Ceil(math.Max(math.Abs(q[0]-p[0]), math.Abs(q[1]-p[1])) * 4))
			for i := 1; i <= steps; i++ {
				k := float64(i) / float64(steps)
				t := smallTileAt(p[0]+(q[0]-p[0])*k, p[1]+(q[1]-p[1])*k)
				if t == prev || !inside(t) {
					continue
				}
				if d := lift(m.Step(t[0], t[1])) - lift(m.Step(prev[0], prev[1])); inside(prev) && (d > stepLift || d < -stepLift) {
					return t, "climbs to another height"
				}
				prev = t
				if t != first && t != last && !walk.Open(t[0], t[1]) {
					return t, "walks over closed ground"
				}
			}
			p = q
		}
		return smallTile{}, ""
	}
	check := func(where, who string, from [2]float64, path [][2]float64) {
		if t, what := cross(from, path); what != "" {
			u, v := t.cell()
			out = append(out, fmt.Sprintf("%s: %s %s at (%g, %g)", where, who, what, u, v))
		}
	}
	play := func(where string, st scenes.Step) {
		if st.Actor == "" {
			return
		}
		if len(st.Enter) == 2 {
			pos[st.Actor] = [2]float64{st.Enter[0], st.Enter[1]}
		}
		p, ok := pos[st.Actor]
		if !ok {
			return
		}
		if len(st.Patrol) == 2 {
			check(where+" patrol", st.Actor, p, scenePath(p[0], p[1], st.Patrol[0], st.Patrol[1]))
			check(where+" patrol back", st.Actor, [2]float64{st.Patrol[0], st.Patrol[1]}, scenePath(st.Patrol[0], st.Patrol[1], p[0], p[1]))
		}
		if len(st.Move) == 2 {
			path, u, v := [][2]float64{}, p[0], p[1]
			if st.Ease != "" { // one straight stroke to the end, as the scene screen walks it (Via is not used)
				path, u, v = [][2]float64{{st.Move[0], st.Move[1]}}, st.Move[0], st.Move[1]
			}
			for _, c := range append(slices.Clone(st.Via), st.Move) {
				if st.Ease != "" {
					break
				}
				path = append(path, scenePath(u, v, c[0], c[1])...)
				u, v = c[0], c[1]
			}
			check(where, st.Actor, p, path)
			pos[st.Actor] = [2]float64{u, v}
		}
		if st.Exit {
			delete(pos, st.Actor)
		}
	}
	for _, st := range def.Ambient {
		play("ambient", st)
	}
	for _, node := range def.Nodes {
		for li, line := range def.Beats[node] {
			for _, group := range line {
				for _, st := range group {
					play(fmt.Sprintf("%s line %d", node, li), st)
				}
			}
		}
	}
	return out
}

// TestSceneWalksGoRoundPeople walks every scene's moves the way the scene screen does (roundPeople) and fails one that
// still leads through somebody who stands there: they stand in the only way, so the place of one or the other has to
// change. An event that opens on a walk's stage is walked among the people of the walk too, who stay on it.
func TestSceneWalksGoRoundPeople(t *testing.T) {
	book, err := scenes.Load("../../assets/scenes")
	if err != nil {
		t.Fatal(err)
	}
	g := sceneDemo(t).g
	total, round := 0, 0
	walk := func(where string, def *scenes.Scene, first int, pos map[string][2]float64) {
		if art := g.assets.Maps[def.Map]; art != nil {
			n, r, bad := movesThroughPeople(newExitGround(art, g.assets.SceneRules), def, first, pos)
			total, round = total+n, round+r
			for _, b := range bad {
				t.Errorf("%s %s", where, b)
			}
		}
	}
	for _, id := range slices.Sorted(maps.Keys(book.Scenes)) {
		def, pos := book.Scenes[id], map[string][2]float64{}
		for key, c := range def.Cast {
			if !c.Off && len(c.At) == 2 {
				pos[key] = [2]float64{c.At[0], c.At[1]}
			}
		}
		walk(id, def, 0, pos)
	}
	for _, e := range adoptedEdges(t) {
		if starts, plan := eventWalks(g, e); len(starts) > 0 {
			walks, pos := plan(starts[0])
			for _, w := range walks {
				pos[w.key] = w.to
			}
			walk(e.desc, e.def, e.at, pos)
		}
	}
	t.Logf("%d of %d walks go round somebody", round, total)
}

// movesThroughPeople plays the moves of the scene's nodes from first on, with the people standing at pos: how many
// there are, how many go round somebody, and those that lead through somebody all the same. A stroke (Ease) goes
// straight by intent, and those who move in the same beats are left out.
func movesThroughPeople(gr *exitGround, def *scenes.Scene, first int, pos map[string][2]float64) (total, round int, out []string) {
	for _, node := range def.Nodes[first:] {
		for li, line := range def.Beats[node] {
			for _, group := range line {
				moved := map[string]bool{}
				for _, st := range group {
					for _, p := range [][]float64{st.Enter, st.Place} {
						if len(p) == 2 {
							pos[st.Actor] = [2]float64{p[0], p[1]}
						}
					}
					if len(st.Move) == 2 || len(st.Patrol) == 2 {
						moved[st.Actor] = true
					}
				}
				still, at := map[string][2]float64{}, [][2]float64{}
				for k, p := range pos {
					if !moved[k] {
						still[k], at = p, append(at, p)
					}
				}
				for _, st := range group {
					from, on := pos[st.Actor]
					if len(st.Move) != 2 || !on {
						continue
					}
					pos[st.Actor] = [2]float64{st.Move[0], st.Move[1]}
					if st.Ease != "" {
						continue
					}
					w := &placeWalk{key: st.Actor, from: from, to: from}
					for _, c := range append(slices.Clone(st.Via), st.Move) {
						w.path = append(w.path, scenePath(w.to[0], w.to[1], c[0], c[1])...)
						w.to = [2]float64{c[0], c[1]}
					}
					total++
					if way := gr.roundPeople(from, w.path, at); way != nil {
						round, w.path = round+1, way
					}
					if b := brushes(w, nil, still); len(b) > 0 {
						out = append(out, fmt.Sprintf("%s line %d: %s, walking from %v to %v, walks through %v", node, li, st.Actor, from, w.to, b))
					}
				}
				for _, st := range group {
					if st.Exit {
						delete(pos, st.Actor)
					}
				}
			}
		}
	}
	return total, round, out
}
