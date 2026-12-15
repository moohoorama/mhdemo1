package gui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"srpg/internal/content"
	"srpg/internal/core"
	"srpg/internal/session"
)

// moveGame is a started battle with the first ally ordered to a cell several steps away.
func moveGame(t testing.TB) (*Game, core.UnitView, core.Command) {
	d, err := content.Load("../../assets/data")
	require.NoError(t, err)
	for _, n := range d.Nodes {
		if n.Kind == "battle" && n.Stage != "" {
			d.Campaign.Start = n.ID
			break
		}
	}
	s, err := session.New(d, t.TempDir())
	require.NoError(t, err)
	s.Engine, s.Screen = core.New(d, 17), "playing"
	_, err = s.Engine.Apply(core.Command{Kind: "start"})
	require.NoError(t, err)
	plan, err := s.Engine.DeploymentPlan()
	require.NoError(t, err)
	for _, c := range plan {
		_, err = s.Engine.Apply(c)
		require.NoError(t, err)
	}
	g, err := New(s, "../../assets/fonts/NotoSansKR.ttf", 17, "")
	require.NoError(t, err)
	t.Cleanup(g.Close)
	g.ensureField(s.Engine.Observe())
	g.modals, g.speed = nil, 1
	for range 600 {
		if !g.busy() {
			break
		}
		g.advance(1.0 / 60)
	}
	require.False(t, g.busy())
	for _, u := range s.Engine.Observe().UnitViews {
		if u.Faction != "ally" || u.AI || u.Moved || u.Done {
			continue
		}
		for _, c := range s.Engine.LegalActions(u.ID).Commands {
			if c.Kind == "move" && abs(c.X-u.X)+abs(c.Y-u.Y) >= 3 {
				return g, u, c
			}
		}
	}
	t.Fatal("no ally can walk three cells")
	return nil, core.UnitView{}, core.Command{}
}

func TestCancelledMoveStopsWalkingInPlace(t *testing.T) {
	for name, frames := range map[string]int{"mid-walk": 20, "after arriving": 600} {
		t.Run(name, func(t *testing.T) {
			g, u, move := moveGame(t)
			g.begin(u)
			g.tentative(move.X, move.Y)
			for range frames {
				g.advance(1.0 / 60)
			}
			require.Equal(t, "menu", g.ord.stage)
			if name == "mid-walk" {
				require.True(t, g.player.Busy(), "the walk is still playing")
				require.Equal(t, "walk", g.vis[u.ID].anim)
			}

			assert.True(t, g.cancel())
			for range 120 {
				g.advance(1.0 / 60)
			}

			v := g.vis[u.ID]
			assert.Equal(t, float64(u.X), v.u, "back on its own cell")
			assert.Equal(t, float64(u.Y), v.v)
			assert.Nil(t, v.walk)
			assert.NotEqual(t, "walk", v.anim, "no longer walking")
		})
	}
}

func TestTerrainMoveColorThresholds(t *testing.T) {
	assert.Equal(t, terrainMoveColor(79), terrainMoveColor(50))
	assert.NotEqual(t, terrainMoveColor(79), terrainMoveColor(80))
	assert.NotEqual(t, terrainMoveColor(89), terrainMoveColor(90))
	assert.NotEqual(t, terrainMoveColor(99), terrainMoveColor(100))
	assert.NotEqual(t, terrainMoveColor(109), terrainMoveColor(110))
	assert.NotEqual(t, terrainMoveColor(119), terrainMoveColor(120))
	assert.Equal(t, terrainMoveColor(120), terrainMoveColor(140))
}

func TestPrepSkillStepUndoAndSFX(t *testing.T) {
	g, u, move := moveGame(t)
	prepID := "test_prep_skill"
	g.S.Data.Skills[prepID] = content.Skill{
		Name:     "속공",
		Kind:     "buff",
		Mode:     content.ModeSelf,
		Cost:     10,
		Effect:   "move_up",
		Duration: 1,
		Prep:     true,
	}

	// Give the actor the prep skill and enough MP to cast it.
	cls := g.S.Data.Classes[u.Class]
	cls.Skills = append(append([]string(nil), cls.Skills...), prepID)
	g.S.Data.Classes[u.Class] = cls
	snap := g.S.Engine.Snapshot()
	for i := range snap.Units {
		if snap.Units[i].ID == u.ID {
			snap.Units[i].MP = 99
		}
	}
	eng, err := core.Restore(g.S.Data, snap)
	require.NoError(t, err)
	g.S.Engine = eng

	prepCmd := core.Command{Kind: "skill", Actor: u.ID, Skill: prepID, Target: u.ID}

	// Case 1: prep -> move -> step-by-step cancel (move -> prep -> deselect)
	g.begin(u)
	g.selected = u.ID
	g.confirm(prepCmd)
	assert.Equal(t, u.ID, g.ord.actor, "prep keeps actor selected")
	assert.Equal(t, "move", g.ord.stage, "prep before move stays in move stage")
	assert.Len(t, g.ord.pending, 1)
	assert.Equal(t, 99, g.unitView(g.S.View(), u.ID).MP, "real engine MP untouched before confirm")

	g.tentative(move.X, move.Y)
	assert.Equal(t, "menu", g.ord.stage)
	assert.Len(t, g.ord.pending, 2)

	beforeSFX := g.sfxCalls
	assert.True(t, g.cancel(), "1st cancel undoes move only")
	assert.Greater(t, g.sfxCalls, beforeSFX, "cancel plays ui-back sfx")
	assert.Equal(t, "move", g.ord.stage)
	assert.Len(t, g.ord.pending, 1, "prep remains active")

	assert.True(t, g.cancel(), "2nd cancel undoes prep")
	assert.Equal(t, "move", g.ord.stage)
	assert.Empty(t, g.ord.pending)
	assert.Nil(t, g.ord.sandbox)
	assert.Equal(t, 99, g.unitView(g.S.View(), u.ID).MP)

	assert.True(t, g.cancel(), "3rd cancel deselects")
	assert.Empty(t, g.ord.actor)
	assert.Empty(t, g.selected)

	// Case 2: move -> prep -> cancel prep -> cancel move
	g.begin(u)
	g.selected = u.ID
	g.tentative(move.X, move.Y)
	g.confirm(prepCmd)
	assert.Equal(t, "menu", g.ord.stage, "prep after move stays in menu stage")
	assert.Len(t, g.ord.pending, 2)

	assert.True(t, g.cancel(), "1st cancel undoes prep only")
	assert.Equal(t, "menu", g.ord.stage)
	assert.Len(t, g.ord.pending, 1)

	assert.True(t, g.cancel(), "2nd cancel undoes move")
	assert.Equal(t, "move", g.ord.stage)
	assert.Empty(t, g.ord.pending)

	// Case 3: prep -> move -> wait commits all to real engine
	g.confirm(prepCmd)
	g.tentative(move.X, move.Y)
	g.confirm(core.Command{Kind: "wait", Actor: u.ID})
	after := g.unitView(g.S.View(), u.ID)
	assert.True(t, after.Done)
	assert.Equal(t, move.X, after.X)
	assert.Equal(t, move.Y, after.Y)
	assert.Less(t, after.MP, 99, "prep skill MP spent on confirm")
}
