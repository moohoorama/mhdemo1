package ai

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"srpg/internal/content"
	"srpg/internal/core"
)

func TestEnemyWeightNetRoundTripAndZeroInit(t *testing.T) {
	z := NewZeroEnemyWeightNet()
	params := z.ToParams()
	require.Len(t, params, EnemyParamCount)

	restored := EnemyWeightNetFromParams(params)
	var feat [EnemyFeatureDim]float64
	feat[0] = 1
	feat[5] = 0.5
	wt := SafeEnemyWeightsFromResiduals(restored.Forward(feat))
	def := DefaultEnemyWeights()
	assert.InDelta(t, def.KillBonus, wt.KillBonus, 1e-9)
	assert.InDelta(t, def.LordHuntWeight, wt.LordHuntWeight, 1e-9)
	assert.InDelta(t, def.BossRiskMult, wt.BossRiskMult, 1e-9)
	assert.InDelta(t, def.CohesionWeight, wt.CohesionWeight, 1e-9)

	// Extreme OOD feature must stay within safe bounds.
	var ood [EnemyFeatureDim]float64
	ood[5] = 1000
	for i := range params {
		params[i] = 2.0
	}
	net := EnemyWeightNetFromParams(params)
	wtOOD := SafeEnemyWeightsFromResiduals(net.Forward(ood))
	assert.GreaterOrEqual(t, wtOOD.KillBonus, 0.80)
	assert.LessOrEqual(t, wtOOD.KillBonus, 5.00)
	assert.GreaterOrEqual(t, wtOOD.MoveAttackDiscount, 0.55)
	assert.LessOrEqual(t, wtOOD.MoveAttackDiscount, 1.00)
}

func toEnemyTurn(t *testing.T, e *core.Engine) {
	t.Helper()
	_, err := e.Apply(core.Command{Kind: "end"})
	require.NoError(t, err)
}

func TestEnemyEvalPreservesPolicies(t *testing.T) {
	net := NewZeroEnemyWeightNet()

	t.Run("hold never moves", func(t *testing.T) {
		e := battle(t, func(s *content.Stage) { s.Enemies[0].Policy = "hold" })
		toEnemyTurn(t, e)
		c, err := ChooseWithEnemyNet(e, "boss", true, net)
		require.NoError(t, err)
		assert.NotEqual(t, "move", c.Kind)
	})

	t.Run("react waits while no ally is in reach", func(t *testing.T) {
		e := battle(t, func(s *content.Stage) { s.Enemies[0].Policy = "react" })
		toEnemyTurn(t, e)
		c, err := ChooseWithEnemyNet(e, "boss", true, net)
		require.NoError(t, err)
		assert.Equal(t, "wait", c.Kind)
	})

	t.Run("flee moves toward goal and never attacks", func(t *testing.T) {
		goal := content.Point{X: 10, Y: 0}
		e := battle(t, func(s *content.Stage) {
			s.Enemies[0].X, s.Enemies[0].Y = 3, 2
			s.Enemies[0].Policy = "flee"
			s.Enemies[0].Goal = &goal
		})
		toEnemyTurn(t, e)
		c, err := ChooseWithEnemyNet(e, "boss", true, net)
		require.NoError(t, err)
		assert.Equal(t, "move", c.Kind)
		assert.Greater(t, c.X, 3)
	})

	t.Run("run never attacks or uses items", func(t *testing.T) {
		goal := content.Point{X: 10, Y: 0}
		e := battle(t, func(s *content.Stage) {
			s.Enemies[0].X, s.Enemies[0].Y = 3, 2
			s.Enemies[0].Policy = "run"
			s.Enemies[0].Goal = &goal
			s.Enemies[0].UseItems = true
		})
		toEnemyTurn(t, e)
		c, err := ChooseWithEnemyNet(e, "boss", true, net)
		require.NoError(t, err)
		assert.Equal(t, "move", c.Kind)
	})

	t.Run("assault moves toward ally when out of range", func(t *testing.T) {
		e := battle(t, func(s *content.Stage) { s.Enemies[0].Policy = "assault" })
		toEnemyTurn(t, e)
		c, err := ChooseWithEnemyNet(e, "boss", true, net)
		require.NoError(t, err)
		assert.Equal(t, "move", c.Kind)
	})
}

func TestExtremeDifficultyUsesSmartAI(t *testing.T) {
	d, err := content.Load("../../assets/data")
	require.NoError(t, err)

	diff, ok := d.Rules.DifficultyOf("extreme")
	require.True(t, ok)
	assert.Equal(t, "극한", diff.Name)
	assert.True(t, diff.SmartAI)
	assert.Equal(t, 0.15, diff.EnemyShift)
	assert.Equal(t, "", diff.LuckBias)

	e, err := core.NewGame(d, 1, "extreme")
	require.NoError(t, err)
	assert.True(t, e.Difficulty().SmartAI)
}
