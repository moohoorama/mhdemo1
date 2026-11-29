package gui

import (
	"testing"

	"srpg/internal/scenes"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func openEditDemo(t *testing.T) *Game {
	d, err := NewDemo("../..", DemoOptions{Name: "sceneedit", Node: "c03-road"})
	require.NoError(t, err)
	g := d.g
	require.NotNil(t, g.sceneEdit)
	require.NotNil(t, g.scene)
	return g
}

func TestSceneEditSeeksAndSteps(t *testing.T) {
	g := openEditDemo(t)
	e := g.sceneEdit
	def := e.def(g)
	assert.Equal(t, "c03-road", def.ID)

	segs := g.editSegments()
	require.Greater(t, len(segs), 3)
	g.editSeek(segs[3].ni, segs[3].li)
	assert.Equal(t, segs[3].ni, e.ni)
	assert.Equal(t, segs[3].li, g.lineIndex)
	assert.Equal(t, 3, g.editPos())
	assert.Equal(t, def.Nodes[e.ni], g.scene.node)
	assert.Zero(t, g.scene.fade, "a scene sought to is shown at once")

	before := g.editPos()
	g.editNext()
	g.drawSceneEditInner(newLayer(Width, Height)) // the story screen opens the next node as it draws it
	assert.Equal(t, before+1, g.editPos())

	g.editSeek(0, 0)
	assert.Equal(t, 0, g.editPos())
}

func TestSceneEditPicksThePersonClicked(t *testing.T) {
	g := openEditDemo(t)
	v := g.scene.actors["유비"]
	require.NotNil(t, v)
	x, y := g.editFoot(v.u, v.v)
	assert.Equal(t, "유비", g.editActorAt(x, y-10*g.zoom))
	assert.Equal(t, "", g.editActorAt(x+400, y+400))
	u, w := g.editCell(x, y)
	assert.Equal(t, [2]int{int(v.u), int(v.v)}, [2]int{u, w})
}

func TestSceneEditReloadsChangedFiles(t *testing.T) {
	g := openEditDemo(t)
	e := g.sceneEdit
	for p := range e.stamps {
		delete(e.stamps, p) // as though that file had just been written
		break
	}
	g.editSeek(1, 0)
	g.editReload()
	assert.Contains(t, e.message, "다시 읽음")
	assert.False(t, e.msgBad)
	assert.Equal(t, 1, e.ni, "the line shown stays")
}

func TestSceneEditChangesUndoably(t *testing.T) {
	g := openEditDemo(t)
	e := g.sceneEdit
	e.sel = "유비"
	g.editSeek(1, 0)
	node, li := e.node(g), g.lineIndex
	before := len(g.editSteps("유비"))

	g.editAdd("이동 넣음", scenes.Step{Actor: "유비"}, func(at editStepAt) {
		g.editPickCell("이동할 칸", func(u, v int) { g.editSetStep(at, "Move", []float64{float64(u), float64(v)}) })
	})
	require.NotNil(t, e.pick)
	e.pick.set(7, 3)
	steps := g.editSteps("유비")
	require.Len(t, steps, before+1)
	st := steps[len(steps)-1].step(e.def(g))
	assert.Equal(t, []float64{7, 3}, st.Move)
	assert.True(t, e.dirty)
	assert.Equal(t, li, g.lineIndex, "the line shown stays")
	assert.Equal(t, node, e.node(g))

	at := steps[len(steps)-1]
	g.editSetStep(at, "Speed", 1.5)
	g.editSetStep(at, "Hop", 2.0)
	st = at.step(e.def(g))
	assert.Equal(t, 1.5, st.Speed)
	assert.Equal(t, 2, st.Hop)

	g.editShift(at, -1)
	g.editDelete(g.editSteps("유비")[len(g.editSteps("유비"))-1])
	assert.Len(t, g.editSteps("유비"), before)

	for range 3 { // back past the delete, the shift and the hop
		g.editUndo()
	}
	require.Len(t, g.editSteps("유비"), before+1)
	last := g.editSteps("유비")[before].step(e.def(g))
	assert.Equal(t, 1.5, last.Speed)
	assert.Zero(t, last.Hop)
	g.editRedo()
	assert.Equal(t, 2, g.editSteps("유비")[before].step(e.def(g)).Hop)

	g.editSetCast("유비", "시작 방향 바꿈", func(a *scenes.Actor) { a.Face = "NE" })
	assert.Equal(t, "NE", e.def(g).Cast["유비"].Face)
	assert.Empty(t, g.checkScene(e.def(g)))
	g.editRevert()
	assert.False(t, e.dirty)
	assert.Len(t, g.editSteps("유비"), before)
}

func TestTidyDropsEmptyBeats(t *testing.T) {
	def := &scenes.Scene{Beats: map[string][][][]scenes.Step{
		"a": {{{}, {{Actor: "유비"}}}, {}, {}},
		"b": {{}, {{}}},
	}}
	tidy(def)
	assert.Equal(t, [][][]scenes.Step{{{{Actor: "유비"}}}}, def.Beats["a"])
	assert.NotContains(t, def.Beats, "b")
}
