package gui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"srpg/internal/content"
	"srpg/internal/core"
	"srpg/internal/scenes"
	"srpg/internal/session"
	"srpg/internal/sprite"
)

// storyAt is a game at a chapter's first node with the scene book, its scene laid out without a map.
func storyAt(t *testing.T, node string) *Game {
	t.Helper()
	d, err := content.Load("../../assets/data")
	require.NoError(t, err)
	book, err := scenes.Load("../../assets/scenes")
	require.NoError(t, err)
	s, err := session.New(d, t.TempDir())
	require.NoError(t, err)
	g := &Game{S: s, scenes: book}
	r := g.send(session.Request{Op: "jump", Seed: 1, Node: node})
	require.True(t, r.OK, r.Error)
	for l := g.S.View().Learners; len(l) > 0; l = g.S.View().Learners {
		r := g.send(session.Request{Op: "command", Command: core.Command{Kind: "learn_close", Actor: l[0].ID}})
		require.True(t, r.OK, r.Error)
	}
	g.stage(t)
	return g
}

// stage stands in for enterScene: the node's scene, empty, as the screen would have opened it.
func (g *Game) stage(t *testing.T) {
	o := g.S.View()
	def, _ := g.scenes.For(o.Node)
	require.NotNil(t, def, o.Node)
	if g.scene == nil || g.scene.def != def {
		g.scene = &scene{def: def, actors: map[string]*unitVis{}, paths: map[string][][2]float64{}, plays: map[string]string{}, emotes: map[string]*emote{}}
	}
	g.scene.node = o.Node
	g.startLine(0)
}

func TestSkipScene(t *testing.T) {
	t.Run("stops on the first line of the next scene", func(t *testing.T) {
		g := storyAt(t, "c03-start")
		g.advanceDialogue()
		g.skipping = g.scene.def
		g.turnPage()
		o := g.S.View()
		def, at := g.scenes.For(o.Node)
		require.NotNil(t, def)
		assert.Equal(t, "c03-road", def.ID)
		assert.Equal(t, 1, at, "the scene node itself passes on its own; the first line is the next")
		assert.Nil(t, g.skipping)
	})
	t.Run("a second press right away does nothing", func(t *testing.T) {
		g := storyAt(t, "c03-start")
		g.skipping = g.scene.def
		g.turnPage()
		g.stage(t)
		require.True(t, g.sceneBusy(), "the next scene's first beats are playing")
		g.advanceDialogue()
		assert.True(t, g.sceneBusy(), "a click right after the skip is held")
		assert.Nil(t, g.skipSlot().click, "skip button stays guarded until skipGuard passes")
		g.uiSeconds += skipGuard
		assert.NotNil(t, g.skipSlot().click, "skip button works again once the guard is over")
	})
	t.Run("stops before the battle", func(t *testing.T) {
		g := storyAt(t, "c04-start")
		g.skipping = g.scene.def
		g.turnPage()
		g.stage(t)
		g.uiSeconds += skipGuard
		g.skipping = g.scene.def
		g.turnPage()
		require.NotEmpty(t, g.modals, "간옹 joins on the way: his card holds the skip")
		assert.Equal(t, gain{id: "jianyong", n: 1, officer: true}, g.modals[0].gains[0])
		g.closeModal()
		g.turnPage()
		o := g.S.View()
		assert.Equal(t, "battle", o.Dialogue.Kind)
		assert.Equal(t, "c04-battle", o.Node)
	})
}

// storyNode is a game standing on any dialogue node of the story, its scene laid out without a map.
func storyNode(t *testing.T, node string) *Game {
	t.Helper()
	g := storyAt(t, "c03-start")
	st := g.S.Engine.Snapshot()
	st.Phase, st.Node, st.Explore = "scenario", node, ""
	e, err := core.Restore(g.S.Data, st)
	require.NoError(t, err)
	g.S.Engine, g.scene = e, nil
	g.stage(t)
	return g
}

func TestSceneNoSkip(t *testing.T) {
	t.Run("a click does not teleport past beats; holding accelerates at 4x current speed capped at 16x", func(t *testing.T) {
		g := storyNode(t, "c19-yj11")
		require.True(t, g.sceneBusy())
		g.advanceDialogue()
		assert.True(t, g.sceneBusy(), "a tap does not teleport past beats")
		g.holdFast = true
		for _, tc := range []struct {
			speed int
			want  float64
		}{
			{0, 4},
			{1, 4},
			{2, 8},
			{4, 16},
			{8, 16},
		} {
			g.speed = tc.speed
			assert.Equal(t, tc.want, g.speedRate(), "holding at speed %d plays beats at %.0fx", tc.speed, tc.want)
		}
	})
	t.Run("tapping normal beats also keeps playing instead of teleporting", func(t *testing.T) {
		g := storyNode(t, "c19-yj05")
		require.True(t, g.sceneBusy())
		g.advanceDialogue()
		assert.True(t, g.sceneBusy(), "beats play through (or 4x on hold) rather than teleporting on click")
	})
}

func TestSceneKeepInView(t *testing.T) {
	newGame := func(zoom float64) *Game {
		// the screen size and scale are package globals other tests change (phone sizes): pin the reference screen
		sw, sh, sp, up, uw, uh := worldW, worldH, worldPx, uiPx, uiW, uiH
		worldW, worldH, worldPx, uiPx, uiW, uiH = Width, Height, 1, 1, Width, Height
		t.Cleanup(func() { worldW, worldH, worldPx, uiPx, uiW, uiH = sw, sh, sp, up, uw, uh })
		g := &Game{field: &Field{Map: &MapArt{}}, zoom: zoom}
		g.scene = &scene{def: &scenes.Scene{}, actors: map[string]*unitVis{"관우": {u: 6, v: 68, top: 40}}}
		return g
	}
	t.Run("an actor already on screen leaves the shot as framed", func(t *testing.T) {
		g := newGame(2)
		g.scene.focus = "관우"
		x, y := g.field.Center(6, 67)
		tx, ty := g.keepInView(x, y)
		assert.Equal(t, x, tx)
		assert.Equal(t, y, ty)
	})
	t.Run("an actor outside the still zone is brought to its centre", func(t *testing.T) {
		g := newGame(4)
		g.scene.focus = "관우"
		x, y := g.field.Center(5, 50)
		tx, ty := g.keepInView(x, y)
		ax, ay := g.field.Center(6, 68)
		assert.Equal(t, ax, tx)
		assert.InDelta(t, ay-20, ty, 1, "the middle of his body, when the scroll leaves room")
	})
	t.Run("a shot brought to the actor stays while they move inside the zone", func(t *testing.T) {
		g := newGame(4)
		g.scene.focus = "관우"
		x, y := g.field.Center(5, 50)
		held, _ := g.keepInView(x, y)
		g.scene.actors["관우"].u = 7
		tx, _ := g.keepInView(x, y)
		assert.Equal(t, held, tx, "the camera does not swing back to the authored shot")
	})
	t.Run("no focus keeps the shot", func(t *testing.T) {
		g := newGame(4)
		tx, ty := g.keepInView(10, 20)
		assert.Equal(t, 10.0, tx)
		assert.Equal(t, 20.0, ty)
	})
}

func TestSceneFocusIsOptIn(t *testing.T) {
	g := storyNode(t, "c19-yj10b")
	s := g.scene
	def := *s.def
	def.Focus = []string{"c19-yj11"}
	s.def = &def
	s.actors["관우"] = &unitVis{art: &sprite.Art{}}
	g.startStep(scenes.Step{Actor: "관우", Emote: "!"})
	assert.Empty(t, s.focus, "an ordinary node keeps its authored shot")

	s.node = "c19-yj11"
	g.startStep(scenes.Step{Actor: "관우", Emote: "!"})
	assert.Equal(t, "관우", s.focus, "an opted-in node follows its actors")
}
