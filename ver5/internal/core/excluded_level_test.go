package core

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"srpg/internal/content"
)

func TestExcludedOfficersGainOneLevelOnVictory(t *testing.T) {
	d, err := content.Load("../../assets/data")
	require.NoError(t, err)

	stageIdx := slices.IndexFunc(d.Stages, func(s content.Stage) bool { return s.ID == "B28V" })
	require.GreaterOrEqual(t, stageIdx, 0, "B28V stage not found")

	e := New(d, 1)
	gy := e.addCharacterAt("guanyu", "guanyu", 40)
	bench := e.addCharacterAt("jianyong", "jianyong", 40)
	zy := e.addCharacterAt("zhaoyun", "zhaoyun", 40)
	hz := e.addCharacterAt("huangzhong", "huangzhong", 40)
	require.True(t, slices.Contains(d.Stages[stageIdx].Excluded, "guanyu"))
	require.False(t, slices.Contains(d.Stages[stageIdx].Excluded, "jianyong"))

	e.state.Phase = "battle"
	e.state.Stage = stageIdx
	e.state.Round = 1
	e.unitIDs[zy.ID] = e.units.NewEntity(&Unit{ID: zy.ID, Character: zy.ID, Faction: "ally", X: 3, Y: 21, HP: 100})
	e.unitIDs[hz.ID] = e.units.NewEntity(&Unit{ID: hz.ID, Character: hz.ID, Faction: "ally", X: 4, Y: 21, HP: 100})
	e.unitIDs["foe"] = e.units.NewEntity(&Unit{ID: "foe", Character: "caohong", Faction: "enemy", X: 18, Y: 16, HP: 0})

	gyPtsBefore := gy.Points
	benchPtsBefore := bench.Points

	e.settle()
	require.Equal(t, "victory", e.state.Result)

	assert.Equal(t, 41, e.char("guanyu").Level, "excluded officer should gain +1 level on victory")
	assert.Equal(t, gyPtsBefore+d.Rules.PointsPerLevel, e.char("guanyu").Points, "excluded officer should gain trait points")
	assert.Equal(t, 40, e.char("jianyong").Level, "non-excluded benched officer should not gain free excluded level")
	assert.Equal(t, benchPtsBefore, e.char("jianyong").Points)
}
