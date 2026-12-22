package gui

import (
	"maps"
	"math"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"srpg/internal/scenemap"
	"srpg/internal/scenes"
)

// TestLeavingKeepsTheWalkingPace walks an actor out by a map exit at a run (Speed 2) and checks that the walk off
// the map, fading, keeps the pace of the walk before it instead of slowing down at the edge.
func TestLeavingKeepsTheWalkingPace(t *testing.T) {
	d := sceneDemo(t)
	g := d.g
	const mapID = "S_zhuo"
	art := g.assets.Maps[mapID]
	require.NotNil(t, art)
	require.NotEmpty(t, art.SceneMap.Exits)
	gr := newExitGround(art, g.assets.SceneRules)
	e := art.SceneMap.Exits[0]
	at := exitCell(e)
	st := scenemap.ExitStep[e.Dir]
	var from [2]float64
	found := false
	for k := 4.0; k < 12 && !found; k++ { // a start a few cells inside the exit with a way out through it
		from = [2]float64{at[0] - float64(st[0])*k, at[1] - float64(st[1])*k}
		path, _, ok := gr.throughExit(from, e.ID, "", nil)
		found = ok && len(path) >= 4
	}
	require.True(t, found, "a start inside exit %s", e.ID)

	g.openScene(&scenes.Scene{ID: "pace", Map: mapID, Cast: map[string]scenes.Actor{"유비": {At: from[:], Face: e.Dir}}})
	g.startStep(scenes.Step{Actor: "유비", Exit: true, Out: e.ID, Speed: 2})
	v := g.scene.actors["유비"]
	require.NotNil(t, v)
	const dt = 1.0 / 60
	var walkDist, walkTime, leaveDist, leaveTime float64
	last := [2]float64{v.u, v.v}
	for i := 0; i < 60*20 && !v.gone; i++ {
		leaving := v.leave != nil
		g.updateScene(dt)
		step := math.Hypot(v.u-last[0], v.v-last[1])
		last = [2]float64{v.u, v.v}
		if leaving {
			leaveDist, leaveTime = leaveDist+step, leaveTime+dt
		} else if step > 0 {
			walkDist, walkTime = walkDist+step, walkTime+dt
		}
	}
	require.True(t, v.gone, "the actor leaves")
	require.Positive(t, walkTime)
	require.Positive(t, leaveTime)
	walk, off := walkDist/walkTime, leaveDist/leaveTime
	t.Logf("walk %.2f cells/s, off the map %.2f cells/s", walk, off)
	assert.InEpsilon(t, walk, off, .15, "the walk off the map keeps the walking pace")
}

// TestDoorExitFadesWithinOneCell checks that walking into a building door (Door: true) finishes fading within
// doorLeaveCells (< 1 cell) at the walking pace, and entering from a door fades in just as briskly.
func TestDoorExitFadesWithinOneCell(t *testing.T) {
	d := sceneDemo(t)
	g := d.g
	const mapID = "S_zhuo"
	art := g.assets.Maps[mapID]
	require.NotNil(t, art)

	// Exit into tavern door ("주점 문" at [9, 21] -> cell (4, 10), dir NE).
	g.openScene(&scenes.Scene{ID: "door-exit", Map: mapID, Cast: map[string]scenes.Actor{"장비": {At: []float64{1, 6}, Face: "SE"}}})
	g.startStep(scenes.Step{Actor: "장비", Exit: true, Out: "주점 문"})
	v := g.scene.actors["장비"]
	require.NotNil(t, v)
	const dt = 1.0 / 60
	var leaveDist, leaveTime float64
	last := [2]float64{v.u, v.v}
	for i := 0; i < 60*20 && !v.gone; i++ {
		leaving := v.leave != nil
		g.updateScene(dt)
		step := math.Hypot(v.u-last[0], v.v-last[1])
		last = [2]float64{v.u, v.v}
		if leaving {
			leaveDist, leaveTime = leaveDist+step, leaveTime+dt
		}
	}
	require.True(t, v.gone, "actor enters the tavern door")
	assert.InDelta(t, doorLeaveCells, leaveDist, 0.1, "door fade distance stays within 1 cell")
	assert.Less(t, leaveDist, 1.0, "door fade finishes within 1 cell")
	assert.Less(t, leaveTime, 0.3, "door fade finishes promptly")

	// Enter from tavern door at (4, 11) ("주점 문" at [9, 23]).
	g.openScene(&scenes.Scene{ID: "door-enter", Map: mapID, Cast: map[string]scenes.Actor{"장비": {At: []float64{4, 11}, Face: "NW", Off: true}}})
	g.startStep(scenes.Step{Actor: "장비", Enter: []float64{4, 11}, Move: []float64{1, 6}})
	v = g.scene.actors["장비"]
	require.NotNil(t, v)
	assert.Less(t, v.arriving, 0.3, "door enter fades in promptly")
	assert.InDelta(t, 1.0, v.leaving(), 1e-6, "door enter starts fully transparent")
}

// TestRoomLeavesAtTheFloorEdge walks an actor into a room from beyond its floor and out again: nobody is seen farther
// out than floorFade past the floor, and whoever is on the floor walking about is seen whole.
func TestRoomLeavesAtTheFloorEdge(t *testing.T) {
	d := sceneDemo(t)
	g := d.g
	const mapID = "S_xuzhou_hall" // 9x8 cells
	const edge, dt = 7.5, 1.0 / 60
	g.openScene(&scenes.Scene{ID: "room-edge", Map: mapID, Cast: map[string]scenes.Actor{"장비": {At: []float64{4, 5}, Face: "NE", Off: true}}})
	require.True(t, g.scene.ground.room)
	seen := func(st scenes.Step, done func(v *unitVis) bool) {
		g.startStep(st)
		v := g.scene.actors["장비"]
		for i := 0; i < 60*20 && !done(v); i++ {
			if v.v >= edge+floorFade && !v.gone {
				assert.InDelta(t, 1, v.leaving(), 1e-6, "unseen at v %.2f", v.v)
			}
			if v.v < 7 && v.leave == nil {
				assert.Zero(t, v.leaving(), "seen whole at v %.2f", v.v)
			}
			g.updateScene(dt)
		}
		require.True(t, done(v))
	}
	seen(scenes.Step{Actor: "장비", Enter: []float64{4, 9}, Move: []float64{4, 5}}, func(v *unitVis) bool { return v.v == 5 && v.walk == nil })
	seen(scenes.Step{Actor: "장비", Move: []float64{4, 7}, Exit: true}, func(v *unitVis) bool { return v.gone })
	assert.LessOrEqual(t, g.scene.actors["장비"].v, edge+floorFade, "gone at the sill")
}

// maxWalkOn is how far an actor may walk on from the end of an exit's Move to be gone over the floor's edge: more is a
// walk across the room to an edge the scene did not mean.
const maxWalkOn = 3

// TestRoomExitsPlayOut plays every node with an exit in a room as the scene screen does and checks that whoever walks
// out goes straight on from the end of its Move over the floor's near edge. TestRoomWalksStayOnTheFloor reads the same steps without playing them, so it does
// not see what turns an actor on its way (a glance ending as it walked sent 괴월 back across the hall).
func TestRoomExitsPlayOut(t *testing.T) {
	book, err := scenes.Load("../../assets/scenes")
	require.NoError(t, err)
	d := sceneDemo(t)
	g := d.g
	played := 0
	for _, id := range slices.Sorted(maps.Keys(book.Scenes)) {
		def := book.Scenes[id]
		if art := g.assets.Maps[def.Map]; art == nil || !newExitGround(art, g.assets.SceneRules).room {
			continue
		}
		for ni, node := range def.Nodes {
			out := map[string][]float64{} // where the node's exits end their Move
			for _, line := range def.Beats[node] {
				for _, group := range line {
					for _, st := range group {
						if st.Exit && len(st.Move) == 2 && st.Out == "" && !innerRoom[def.ID+"/"+node+"/"+st.Actor] {
							out[st.Actor] = st.Move
						} else if len(st.Enter) == 2 || len(st.Move) == 2 {
							delete(out, st.Actor)
						}
					}
				}
			}
			if len(out) == 0 {
				continue
			}
			g.openScene(def)
			for _, n := range def.Nodes[:ni] {
				g.settleNode(n)
			}
			g.scene.node, g.scene.fade = node, 0
			gone := func() bool {
				for key := range out {
					if v := g.scene.actors[key]; v != nil && !v.gone {
						return false
					}
				}
				return true
			}
			for i := range def.Beats[node] {
				g.startLine(i)
				for f := 0; f < 60*60 && g.sceneBusy(); f++ {
					g.updateScene(1.0 / 60)
				}
				require.False(t, g.sceneBusy(), "%s/%s line %d never ends", id, node, i)
			}
			for f := 0; f < 60*20 && !gone(); f++ {
				g.updateScene(1.0 / 60)
			}
			for key, end := range out {
				v := g.scene.actors[key]
				if v == nil {
					continue
				}
				played++
				on := [2]float64{v.u - end[0], v.v - end[1]} // how it walked on from there: straight over a front edge
				straight := math.Abs(on[0]) < .01 && on[1] > 0 || math.Abs(on[1]) < .01 && on[0] > 0
				assert.True(t, v.gone && straight && on[0]+on[1] <= maxWalkOn,
					"%s/%s: %s walks out to %v, then on to (%.1f, %.1f), gone %v", id, node, key, end, v.u, v.v, v.gone)
			}
		}
	}
	require.Positive(t, played)
	t.Logf("%d exits played", played)
}
