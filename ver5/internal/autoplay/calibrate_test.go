package autoplay

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"srpg/internal/content"
	"srpg/internal/core"
)

func TestRouteBattleNodesRomance(t *testing.T) {
	d, err := content.Load("../../assets/data")
	require.NoError(t, err)

	wps, err := RouteBattleNodes(d, "romance")
	require.NoError(t, err)
	require.NotEmpty(t, wps)
	for _, w := range wps {
		assert.NotEmpty(t, w.Stage)
		assert.False(t, strings.HasSuffix(w.Act, "가상"), "romance route should exclude %s (%s)", w.Stage, w.Act)
	}
	assert.Equal(t, "c01-battle", wps[0].Node)
	assert.Equal(t, "c27-redcliff-battle", wps[len(wps)-1].Node)
}

func TestNewAtWithExactLevelAndStoryGear(t *testing.T) {
	d, err := content.Load("../../assets/data")
	require.NoError(t, err)

	// At c19-battle on hard, officers who joined in chapter 18+ would normally have JoinShift > StageLevel.
	// ExactLevel must lower them to the requested level.
	e, err := core.NewAtWith(d, 1, "c19-battle", "hard", core.Start{
		Level:      10,
		ExactLevel: true,
		StoryGear:  true,
	})
	require.NoError(t, err)
	for _, c := range e.Observe().Characters {
		if !c.Temp && !c.Dead && d.Characters[c.Def].Playable {
			assert.Equal(t, 10, c.Level, "officer %s should be exact level 10", c.ID)
			assert.Equal(t, 9*d.Rules.PointsPerLevel, c.Points, "officer %s points should match level 10", c.ID)
		}
	}

	// At c01-battle with StoryGear, tier-3 gear must not be dumped into the warehouse.
	e1, err := core.NewAtWith(d, 1, "c01-battle", "hard", core.Start{
		Level:      1,
		ExactLevel: true,
		StoryGear:  true,
	})
	require.NoError(t, err)
	assert.Zero(t, e1.Observe().Warehouse["steel_sword"], "tier-3 gear should not be in B01 warehouse")
}

func TestCalibrateSingleStage(t *testing.T) {
	d, err := content.Load("../../assets/data")
	require.NoError(t, err)

	rep, err := Calibrate(d, func() Player {
		return &RulePlayer{Label: "rule", D: d, G: DefaultGenome()}
	}, CalibrateOptions{
		Difficulty: "hard",
		Route:      "romance",
		Stage:      "B01",
		Trials:     2,
		Target:     2,
		MinOffset:  -2,
		MaxOffset:  4,
		Par:        2,
	})
	require.NoError(t, err)
	require.Len(t, rep.Stages, 1)
	assert.Equal(t, "B01", rep.Stages[0].Stage)
	assert.Equal(t, 1, rep.Stages[0].BaseLevel)
	assert.NotEmpty(t, rep.Stages[0].Probes)
	md := rep.Markdown()
	assert.Contains(t, md, "| B01 |")
}
