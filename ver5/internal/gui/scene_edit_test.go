package gui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func openEditDemo(t *testing.T) *Game {
	d, err := NewDemo("../..", DemoOptions{Name: "sceneedit"})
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
