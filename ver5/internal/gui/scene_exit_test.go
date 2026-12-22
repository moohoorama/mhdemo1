package gui

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
	"srpg/internal/scenemap"
	"srpg/internal/scenes"
)

// maxBackSteps is how many steps toward the back an exit route may take to get round an obstacle.
const maxBackSteps = 2

var loadSceneDemo = sync.OnceValues(func() (*Demo, error) { return NewDemo("../..", DemoOptions{Name: "mapfx"}) })

// sceneDemo is the game the walking and leaving tests play scenes in. Reading its assets takes most of such a test's
// time, so they share one; each test opens the scenes it needs.
func sceneDemo(t *testing.T) *Demo {
	t.Helper()
	d, err := loadSceneDemo()
	require.NoError(t, err)
	return d
}

// TestSceneExitsWalkToFrontEdge plays the exits of every scene the way the scene screen does and fails an actor that
// does not walk off over the front edge of its map (south-east or south-west, facing the camera): the route the
// engine adds to an Exit beat has to exist, be walked on open ground toward the camera and end at the edge facing
// out, so nobody melts away in the middle of the map or walks off with its back turned.
func TestSceneExitsWalkToFrontEdge(t *testing.T) {
	book, err := scenes.Load("../../assets/scenes")
	if err != nil {
		t.Fatal(err)
	}
	d := sceneDemo(t)
	ids := make([]string, 0, len(book.Scenes))
	for id := range book.Scenes {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	exits, fixed := 0, 0
	for _, id := range ids {
		def := book.Scenes[id]
		art := d.g.assets.Maps[def.Map]
		if art == nil {
			continue
		}
		n, f, problems := sceneExitProblems(def, newExitGround(art, d.g.assets.SceneRules))
		exits, fixed = exits+n, fixed+f
		for _, p := range problems {
			t.Errorf("%s %s", id, p)
		}
	}
	t.Logf("%d exits, %d walk on to the front edge first", exits, fixed)
}

// sceneExitProblems are the Exit beats of the scene whose walk off the map breaks the rule, one line each, with how
// many exits there are and how many of them the engine lets walk on to the edge first.
func sceneExitProblems(def *scenes.Scene, gr *exitGround) (exits, fixed int, out []string) {
	type stand struct {
		at  [2]float64
		dir string
	}
	at := map[string]*stand{}
	for key, c := range def.Cast {
		if !c.Off && len(c.At) == 2 {
			at[key] = &stand{[2]float64{c.At[0], c.At[1]}, c.Face}
		} else {
			at[key] = &stand{dir: c.Face}
		}
	}
	play := func(where string, st scenes.Step) {
		s := at[st.Actor]
		if st.Actor == "" || s == nil {
			return
		}
		if len(st.Enter) == 2 {
			s.at = [2]float64{st.Enter[0], st.Enter[1]}
		}
		if len(st.Place) == 2 {
			s.at = [2]float64{st.Place[0], st.Place[1]}
		}
		if st.Face != "" {
			s.dir = st.Face
		}
		if len(st.Move) == 2 {
			before, dir := s.at, s.dir
			if st.Ease != "" {
				s.at, s.dir = [2]float64{st.Move[0], st.Move[1]}, facing(st.Move[0]-before[0], st.Move[1]-before[1])
			} else {
				for _, c := range append(slices.Clone(st.Via), st.Move) {
					for _, p := range scenePath(s.at[0], s.at[1], c[0], c[1]) {
						s.dir, s.at = facing(p[0]-s.at[0], p[1]-s.at[1]), p
					}
				}
			}
			if s.at == before {
				s.dir = dir
			}
			if st.Back {
				s.dir = dir
			}
		}
		if !st.Exit {
			return
		}
		exits++
		if s.at == ([2]float64{}) {
			out = append(out, fmt.Sprintf("%s: %s leaves from nowhere", where, st.Actor))
			return
		}
		if len(st.Move) == 2 && st.Out == "" { // walked its own way: it goes on straight, never turning back
			if p := straightOutProblem(gr, s.at, s.dir); p != "" {
				out = append(out, fmt.Sprintf("%s: %s at (%g, %g) %s", where, st.Actor, s.at[0], s.at[1], p))
			}
			*s = stand{dir: s.dir}
			return
		}
		if len(gr.mapExits()) > 0 || st.Out != "" { // by a named exit of the map (docs/plan-scene-exits.md)
			if p := exitWalkProblem(gr, s.at, st.Out, s.dir); p != "" {
				out = append(out, fmt.Sprintf("%s: %s at (%g, %g) %s", where, st.Actor, s.at[0], s.at[1], p))
			}
			*s = stand{dir: s.dir}
			return
		}
		route, ok := gr.route(s.at, s.dir, nil)
		if !ok {
			out = append(out, fmt.Sprintf("%s: %s at (%g, %g) facing %s has no way to the front edge", where, st.Actor, s.at[0], s.at[1], s.dir))
			return
		}
		if len(route) > 0 {
			fixed++
		}
		end, dir := s.at, s.dir
		back := 0
		for _, p := range route {
			dir, end = facing(p[0]-end[0], p[1]-end[1]), p
			if dir == "NW" || dir == "NE" {
				back++
			}
		}
		if back > maxBackSteps {
			out = append(out, fmt.Sprintf("%s: %s at (%g, %g) walks to the edge with its back turned", where, st.Actor, s.at[0], s.at[1]))
		}
		if !gr.facesOut(end, dir) {
			out = append(out, fmt.Sprintf("%s: %s ends at (%g, %g) facing %s, not out over the front edge of %dx%d", where, st.Actor, end[0], end[1], dir, gr.w, gr.h))
		}
		*s = stand{dir: s.dir}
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
	return exits, fixed, out
}

// exitWalkProblem is what is wrong with the walk from at out by the map exit named out (the nearest when ""): no
// such exit, no way to it, a step over closed ground, or a last stretch not straight along the exit's way into its
// cell; "" when it is right.
func exitWalkProblem(gr *exitGround, at [2]float64, out, facing string) string {
	if out != "" && !slices.ContainsFunc(gr.mapExits(), func(e scenemap.Exit) bool { return e.ID == out }) {
		return fmt.Sprintf("leaves by %q, which the map has no exit of", out)
	}
	path, dir, ok := gr.throughExit(at, out, facing, nil)
	if !ok {
		return fmt.Sprintf("finds no way to exit %q", out)
	}
	home := smallTileAt(at[0], at[1])
	prev := at
	for _, p := range path {
		if !gr.stepOpen(prev, p, home) {
			return fmt.Sprintf("walks over closed ground at (%g, %g)", p[0], p[1])
		}
		prev = p
	}
	st := scenemap.ExitStep[dir]
	n := len(path)
	through, door := -1, false
	for i, p := range path {
		for _, e := range gr.mapExits() {
			if e.Dir == dir && exitCell(e) == p {
				through, door = i, e.Door
			}
		}
	}
	if through < 0 {
		return "does not pass through an exit's cell"
	}
	if door { // a building's door: walked up to and gone into there
		if through != n-1 {
			return "walks on past a door"
		}
		return ""
	}
	for k := max(0, through-exitApproach+1); k < n; k++ { // straight from two cells before the exit on to the edge
		from := at
		if k > 0 {
			from = path[k-1]
		}
		if d := [2]float64{path[k][0] - from[0], path[k][1] - from[1]}; d != [2]float64{float64(st[0]), float64(st[1])} {
			return fmt.Sprintf("turns at (%g, %g) in its last %d cells before the exit or past it", path[k][0], path[k][1], exitApproach)
		}
	}
	end := path[n-1]
	if t := smallTileAt(end[0]+float64(st[0]), end[1]+float64(st[1])); gr.m.Inside(t[0], t[1]) && !door {
		return fmt.Sprintf("stops at (%g, %g) inside the board and fades out there, not at its edge", end[0], end[1])
	}
	return ""
}

// straightOutProblem is what is wrong with an actor at at leaving straight on its way dir after the scene walked it
// there: a step that is not along dir (a turn), a step over closed ground, or a walk cut short inside the board by a
// cliff, which its fading last steps would go over; "" when it is right.
func straightOutProblem(gr *exitGround, at [2]float64, dir string) string {
	d := sceneStep[dir]
	prev := at
	home := smallTileAt(at[0], at[1])
	for _, p := range gr.straightOut(at, dir) {
		if [2]float64{p[0] - prev[0], p[1] - prev[1]} != d {
			return fmt.Sprintf("turns at (%g, %g) as it leaves", p[0], p[1])
		}
		if !gr.stepOpen(prev, p, home) {
			return fmt.Sprintf("walks over closed ground at (%g, %g)", p[0], p[1])
		}
		prev = p
	}
	if gr.cutShort(at, dir, gr.straightOut(at, dir)) {
		return fmt.Sprintf("stops at (%g, %g) at a cliff's rim, inside the board", prev[0], prev[1])
	}
	return ""
}

// innerRoom are the exits where an actor means to walk to an inner room rather than out the street door.
var innerRoom = map[string]bool{
	"c05-inn/c05-c18/조조": true, // "안쪽 방이오, 손님."
}

// maxEnterOff is how far off a room's floor an actor may be put to walk in: unseen until it steps onto the floor
// (exitGround.offFloor), so farther out it only keeps the scene waiting.
const maxEnterOff = 2

// TestRoomWalksStayOnTheFloor fails a scene in a room (scenemap.Indoor) whose actor walks, stands or patrols past the
// floor, where there is nothing to walk on: an Exit ends its Move on the floor, facing a front edge, and the scene
// screen lets it out over the sill from there.
func TestRoomWalksStayOnTheFloor(t *testing.T) {
	book, err := scenes.Load("../../assets/scenes")
	require.NoError(t, err)
	d := sceneDemo(t)
	rooms := 0
	for _, id := range slices.Sorted(maps.Keys(book.Scenes)) {
		def := book.Scenes[id]
		art := d.g.assets.Maps[def.Map]
		if art == nil {
			continue
		}
		gr := newExitGround(art, d.g.assets.SceneRules)
		if !gr.room {
			continue
		}
		rooms++
		for _, p := range roomWalkProblems(def, gr) {
			t.Errorf("%s (%s, %dx%d) %s", id, def.Map, gr.w, gr.h, p)
		}
	}
	require.Positive(t, rooms)
	t.Logf("%d scenes in rooms", rooms)
}

func roomWalkProblems(def *scenes.Scene, gr *exitGround) (out []string) {
	off := func(p []float64) float64 {
		return max(-p[0]-.5, -p[1]-.5, p[0]-float64(gr.w)+.5, p[1]-float64(gr.h)+.5)
	}
	at := map[string][2]float64{}
	for key, c := range def.Cast {
		if len(c.At) == 2 {
			at[key] = [2]float64{c.At[0], c.At[1]}
			if !c.Off && off(c.At) > 0 {
				out = append(out, fmt.Sprintf("cast: %s stands off the floor at %v", key, c.At))
			}
		}
	}
	play := func(node string, li int, st scenes.Step) {
		where := fmt.Sprintf("%s line %d", node, li)
		if len(st.Enter) == 2 {
			at[st.Actor] = [2]float64{st.Enter[0], st.Enter[1]}
			if off(st.Enter) > maxEnterOff {
				out = append(out, fmt.Sprintf("%s: %s enters %g cells off the floor at %v", where, st.Actor, off(st.Enter), st.Enter))
			}
		}
		for _, p := range append(slices.Clone(st.Via), st.Move, st.Place, st.Patrol) {
			if len(p) == 2 && off(p) > 0 {
				out = append(out, fmt.Sprintf("%s: %s goes off the floor to %v", where, st.Actor, p))
			}
		}
		if len(st.Place) == 2 {
			at[st.Actor] = [2]float64{st.Place[0], st.Place[1]}
		}
		if len(st.Move) != 2 {
			return
		}
		pos, dir := at[st.Actor], ""
		for _, c := range append(slices.Clone(st.Via), st.Move) {
			for _, p := range scenePath(pos[0], pos[1], c[0], c[1]) {
				dir, pos = facing(p[0]-pos[0], p[1]-pos[1]), p
			}
		}
		at[st.Actor] = pos
		if !st.Exit || st.Out != "" || st.Ease != "" || innerRoom[def.ID+"/"+node+"/"+st.Actor] {
			return
		}
		end := pos
		if r := gr.straightOut(pos, dir); len(r) > 0 {
			end = r[len(r)-1]
		}
		if d := sceneStep[dir]; dir != "SE" && dir != "SW" || off([]float64{end[0] + d[0], end[1] + d[1]}) <= 0 {
			out = append(out, fmt.Sprintf("%s: %s leaves at %v going %s, not over a front edge", where, st.Actor, end, dir))
		}
	}
	for _, st := range def.Ambient {
		play("ambient", 0, st)
	}
	for _, node := range def.Nodes {
		for li, line := range def.Beats[node] {
			for _, group := range line {
				for _, st := range group {
					play(node, li, st)
				}
			}
		}
	}
	return out
}

// TestRoomSceneEntersAndExitsUseDoors checks every scene adopted from an explore room (a map without its own named
// exits whose explore area carries a front-wall door with Face SW or SE): every Enter and Exit must go through one of
// the room's doors (within one cell of smallTileCenter(exit.At) and, on Exit, facing the door's Face), so moving a
// building's door in an explore file cannot silently leave a scene walking through the wrong wall.
func TestRoomSceneEntersAndExitsUseDoors(t *testing.T) {
	d := sceneDemo(t)
	type door struct {
		name string
		u, v float64
		face string
	}
	checked := 0
	seen := map[string]bool{}
	for _, e := range adoptedEdges(t) {
		art := d.g.assets.Maps[e.area.Map]
		if art == nil || art.SceneMap == nil || len(art.SceneMap.Exits) > 0 {
			continue
		}
		var doors []door
		for _, ex := range e.area.Exits {
			if ex.Face == "SW" || ex.Face == "SE" {
				u, v := smallTileCenter(ex.At)
				doors = append(doors, door{name: ex.Name, u: u, v: v, face: ex.Face})
			}
		}
		if len(doors) == 0 {
			continue
		}
		key := e.def.ID + "@" + e.area.Map + "@" + e.area.Name
		if seen[key] {
			continue
		}
		seen[key] = true
		nearDoor := func(u, v float64, needFace string) (bool, door, float64) {
			best, bestDist := doors[0], 1e9
			for _, dr := range doors {
				dist := math.Hypot(u-dr.u, v-dr.v)
				if dist < bestDist {
					best, bestDist = dr, dist
				}
			}
			ok := bestDist <= 1.0 && (needFace == "" || needFace == best.face)
			return ok, best, bestDist
		}
		type stand struct {
			at  [2]float64
			dir string
		}
		at := map[string]*stand{}
		for k, c := range e.def.Cast {
			if !c.Off && len(c.At) == 2 {
				at[k] = &stand{[2]float64{c.At[0], c.At[1]}, c.Face}
			} else {
				at[k] = &stand{dir: c.Face}
			}
		}
		play := func(node string, st scenes.Step) {
			s := at[st.Actor]
			if st.Actor == "" || s == nil {
				return
			}
			if len(st.Enter) == 2 {
				s.at = [2]float64{st.Enter[0], st.Enter[1]}
				checked++
				if ok, dr, dist := nearDoor(s.at[0], s.at[1], ""); !ok {
					t.Errorf("%s (%s): %s Enter (%g, %g) is %.2f cells from door %q (%g, %g %s)",
						e.def.ID, node, st.Actor, s.at[0], s.at[1], dist, dr.name, dr.u, dr.v, dr.face)
				}
			}
			if len(st.Place) == 2 {
				s.at = [2]float64{st.Place[0], st.Place[1]}
			}
			if st.Face != "" {
				s.dir = st.Face
			}
			if len(st.Move) == 2 {
				before, dir := s.at, s.dir
				if st.Ease != "" {
					s.at, s.dir = [2]float64{st.Move[0], st.Move[1]}, facing(st.Move[0]-before[0], st.Move[1]-before[1])
				} else {
					for _, c := range append(slices.Clone(st.Via), st.Move) {
						for _, p := range scenePath(s.at[0], s.at[1], c[0], c[1]) {
							s.dir, s.at = facing(p[0]-s.at[0], p[1]-s.at[1]), p
						}
					}
				}
				if s.at == before || st.Back {
					s.dir = dir
				}
			}
			if !st.Exit {
				return
			}
			if innerRoom[e.def.ID+"/"+node+"/"+st.Actor] {
				*s = stand{dir: s.dir}
				return
			}
			checked++
			if ok, dr, dist := nearDoor(s.at[0], s.at[1], s.dir); !ok {
				t.Errorf("%s (%s): %s Exit (%g, %g) facing %s does not match door %q (%g, %g %s, dist %.2f)",
					e.def.ID, node, st.Actor, s.at[0], s.at[1], s.dir, dr.name, dr.u, dr.v, dr.face, dist)
			}
			*s = stand{dir: s.dir}
		}
		for _, st := range e.def.Ambient {
			play("ambient", st)
		}
		for _, node := range e.def.Nodes {
			for _, line := range e.def.Beats[node] {
				for _, grp := range line {
					for _, st := range grp {
						play(node, st)
					}
				}
			}
		}
	}
	if checked == 0 {
		t.Fatal("checked 0 room enters/exits")
	}
	t.Logf("%d room enters/exits checked", checked)
}
