package ai

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"srpg/internal/content"
	"srpg/internal/core"
)

func TestPositionBonusPenalizesFireTiles(t *testing.T) {
	d, err := content.Load("../../assets/data")
	require.NoError(t, err)
	e := core.New(d, 1)
	require.NotEmpty(t, d.Stages)
	st := d.Stages[0]
	// Find a grass cell inside stage 0 to test static vs burning state.
	var p content.Point
	found := false
	for y := 0; y < st.Height && !found; y++ {
		for x := 0; x < st.Width; x++ {
			c := st.Cell(x, y)
			if c.Ground == 'g' && c.Structure == content.NoLayer && c.State == content.NoLayer {
				p = content.Point{X: x, Y: y}
				found = true
				break
			}
		}
	}
	require.True(t, found)

	// Start stage 0 battle to get a live unit and observation.
	nodeID := ""
	for _, n := range d.Nodes {
		if n.Kind == "battle" && n.Stage == st.ID {
			nodeID = n.ID
			break
		}
	}
	require.NotEmpty(t, nodeID)
	e, err = core.NewAtWith(d, 1, nodeID, "normal", core.Start{Level: 3, ExactLevel: true})
	require.NoError(t, err)
	for len(e.Observe().Learning) > 0 {
		_, err = e.Apply(core.Command{Kind: "learn_close", Actor: e.Observe().Learning[0]})
		require.NoError(t, err)
	}
	_, err = e.Apply(core.Command{Kind: "start"})
	require.NoError(t, err)
	if e.Deploying() {
		plan, err := e.DeploymentPlan()
		require.NoError(t, err)
		for _, c := range plan {
			_, err = e.Apply(c)
			require.NoError(t, err)
		}
	}
	o := e.Observe()
	var me *core.UnitView
	for i := range o.UnitViews {
		if o.UnitViews[i].Faction == "ally" && o.UnitViews[i].HP > 0 {
			me = &o.UnitViews[i]
			break
		}
	}
	require.NotNil(t, me)

	ev := &evaluator{e: e, o: o, me: me, Eval: Player, tac: &tacticalMaps{meFamily: d.Classes[me.Class].Terrain}}
	baseScore := ev.positionBonus(p)

	snap := e.Snapshot()
	snap.TileStates = append(snap.TileStates, core.TileState{X: p.X, Y: p.Y, State: "e", Turns: 3})
	eFire, err := core.Restore(d, snap)
	require.NoError(t, err)
	evFire := &evaluator{e: eFire, o: eFire.Observe(), me: me, Eval: Player, tac: &tacticalMaps{meFamily: d.Classes[me.Class].Terrain}}
	fireScore := evFire.positionBonus(p)

	assert.Less(t, fireScore, baseScore, "burning ember tile should score strictly lower than safe grass")
}
