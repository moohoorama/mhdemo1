package core

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"srpg/internal/content"
)

func TestDifficultyLeadsEnemiesAndScalesExperience(t *testing.T) {
	d, err := content.Load("../../assets/data")
	require.NoError(t, err)
	dd := *d
	dd.Campaign.Start = "c10-battle"
	at := func(t *testing.T, difficulty string) *Engine {
		e, err := NewGame(&dd, 1, difficulty)
		require.NoError(t, err)
		applyOK(t, e, Command{Kind: "start"})
		return e
	}
	easy, normal, hard := at(t, "easy"), at(t, "normal"), at(t, "hard")

	t.Run("enemies lead by the difficulty's share", func(t *testing.T) {
		lv := func(e *Engine) int { return e.char("yuanshao").Level }
		assert.Less(t, lv(easy), lv(normal))
		assert.Less(t, lv(normal), lv(hard))
	})
	t.Run("an allied army follows the difficulty like the enemy while joining officers share hard's fixed shift", func(t *testing.T) {
		assert.Less(t, easy.char("gongsunzan").Level, normal.char("gongsunzan").Level)
		assert.Less(t, normal.char("gongsunzan").Level, hard.char("gongsunzan").Level)
		assert.Equal(t, hard.char("zhaoyun").Level, easy.char("zhaoyun").Level)
		assert.Equal(t, hard.char("zhaoyun").Level, normal.char("zhaoyun").Level)
	})
	t.Run("experience is unified at hard's rate across all difficulties", func(t *testing.T) {
		assert.Equal(t, hard.xpScale(), easy.xpScale())
		assert.Equal(t, hard.xpScale(), normal.xpScale())
		assert.InDelta(t, 0.8, hard.xpScale(), 1e-9)
	})
	t.Run("a save keeps its difficulty", func(t *testing.T) {
		e, err := Restore(&dd, hard.Snapshot())
		require.NoError(t, err)
		assert.Equal(t, "hard", e.state.Difficulty)
	})
	t.Run("an unknown difficulty is refused", func(t *testing.T) {
		_, err := NewGame(&dd, 1, "nightmare")
		assert.Error(t, err)
	})
}

func TestSetDifficultyDuringExploreAndReplay(t *testing.T) {
	d, err := content.Load("../../assets/data")
	require.NoError(t, err)
	// Start at an explore node
	exploreNode := ""
	for _, n := range d.Nodes {
		if n.Kind == "explore" {
			exploreNode = n.ID
			break
		}
	}
	require.NotEmpty(t, exploreNode)

	dd := *d
	dd.Campaign.Start = exploreNode
	e, err := NewGame(&dd, 1, "hard")
	require.NoError(t, err)
	h := &History{Seed: 1, Difficulty: "hard"}
	e.Record(h)

	require.True(t, e.CanChangeDifficulty())
	rev := e.state.Revision
	require.NoError(t, e.SetDifficulty("casual"))
	assert.Equal(t, "casual", e.state.Difficulty)
	assert.Equal(t, rev+1, e.state.Revision)
	assert.Error(t, e.SetDifficulty("nonexistent"))

	// Replay reproduces the difficulty change
	re, err := NewFromHistory(&dd, *h)
	require.NoError(t, err)
	for _, op := range h.Ops {
		_, err := re.Do(op)
		require.NoError(t, err)
	}
	assert.Equal(t, "casual", re.state.Difficulty)

	// Cannot change difficulty in battle
	bd := *d
	bd.Campaign.Start = "c10-battle"
	be, err := NewGame(&bd, 1, "normal")
	require.NoError(t, err)
	assert.False(t, be.CanChangeDifficulty())
	assert.Error(t, be.SetDifficulty("easy"))
	applyOK(t, be, Command{Kind: "start"})
	assert.False(t, be.CanChangeDifficulty())
	assert.Error(t, be.SetDifficulty("easy"))
}

func TestHiddenDifficultyCombatBiases(t *testing.T) {
	d, err := content.Load("../../assets/data")
	require.NoError(t, err)
	dd := *d
	dd.Campaign.Start = "c10-battle"
	e, err := NewGame(&dd, 1, "easy")
	require.NoError(t, err)
	applyOK(t, e, Command{Kind: "start"})
	st := e.data.Stages[e.state.Stage]
	for i, id := range e.state.Deployment {
		applyOK(t, e, Command{Kind: "place", Actor: id, X: st.Allies[i].X, Y: st.Allies[i].Y})
	}
	applyOK(t, e, Command{Kind: "deployment_finish"})

	ally := e.unit("liubei")
	enemy := e.unit("yuanshao")
	require.NotNil(t, ally)
	require.NotNil(t, enemy)
	e.char("liubei").Level = e.char("yuanshao").Level

	t.Run("effectiveHit biases hostile rolls without altering 0% or 100%", func(t *testing.T) {
		e.state.Difficulty = "easy" // HitBias 10
		assert.Equal(t, 95.0, e.effectiveHit(ally, enemy, 85))
		assert.Equal(t, 25.0, e.effectiveHit(ally, enemy, 15))
		assert.Equal(t, 75.0, e.effectiveHit(enemy, ally, 85))
		assert.Equal(t, 5.0, e.effectiveHit(enemy, ally, 15))
		assert.Equal(t, 0.0, e.effectiveHit(ally, enemy, 0))
		assert.Equal(t, 100.0, e.effectiveHit(ally, enemy, 100))
		assert.Equal(t, 0.0, e.effectiveHit(enemy, ally, 0))
		assert.Equal(t, 100.0, e.effectiveHit(enemy, ally, 100))
		assert.Equal(t, 50.0, e.effectiveHit(ally, ally, 50), "same faction is untouched")

		e.state.Difficulty = "casual" // HitBias 15
		assert.Equal(t, 100.0, e.effectiveHit(ally, enemy, 90))
		assert.Equal(t, 70.0, e.effectiveHit(enemy, ally, 85))

		e.state.Difficulty = "normal" // HitBias 0
		assert.Equal(t, 85.0, e.effectiveHit(ally, enemy, 85))
		assert.Equal(t, 85.0, e.effectiveHit(enemy, ally, 85))
	})

	t.Run("luckCrit prevents lethal enemy crit and guarantees lethal ally crit when LuckBias is on", func(t *testing.T) {
		basic := e.data.Rules.BasicAttack
		b := blow{share: 1}
		allyCritDmg := e.blowDamage(ally, enemy, basic, b, true)
		enemyCritDmg := e.blowDamage(enemy, ally, basic, b, true)
		require.Greater(t, allyCritDmg, 0)
		require.Greater(t, enemyCritDmg, 0)

		e.state.Difficulty = "normal" // LuckBias true
		// Lethal ally crit -> forced true (when 0 < rawCrit < 100)
		enemy.HP = allyCritDmg
		assert.True(t, e.luckCrit(ally, enemy, basic, b, 5, false))
		assert.False(t, e.luckCrit(ally, enemy, basic, b, 0, false), "0% never triggers")
		// Non-lethal ally crit -> untouched
		enemy.HP = allyCritDmg + 10
		assert.False(t, e.luckCrit(ally, enemy, basic, b, 5, false))

		// Lethal enemy crit -> forced false (when 0 < rawCrit < 100)
		ally.HP = enemyCritDmg
		assert.False(t, e.luckCrit(enemy, ally, basic, b, 50, true))
		assert.True(t, e.luckCrit(enemy, ally, basic, b, 100, true), "100% still triggers")
		// Non-lethal enemy crit -> untouched
		ally.HP = enemyCritDmg + 10
		assert.True(t, e.luckCrit(enemy, ally, basic, b, 50, true))

		// Hard has LuckBias false -> untouched
		e.state.Difficulty = "hard"
		enemy.HP = allyCritDmg
		assert.False(t, e.luckCrit(ally, enemy, basic, b, 5, false))
		ally.HP = enemyCritDmg
		assert.True(t, e.luckCrit(enemy, ally, basic, b, 50, true))
	})

	t.Run("luckDouble prevents lethal enemy double and guarantees lethal ally double when LuckBias is on", func(t *testing.T) {
		basic := e.data.Rules.BasicAttack
		share := map[string]float64{enemy.ID: 1, ally.ID: 1}
		allySecondDmg := e.blowDamage(ally, enemy, basic, blow{share: e.data.Rules.DoubleShare, second: true}, false)
		enemySecondDmg := e.blowDamage(enemy, ally, basic, blow{share: e.data.Rules.DoubleShare, second: true}, false)
		require.Greater(t, allySecondDmg, 0)
		require.Greater(t, enemySecondDmg, 0)

		e.state.Difficulty = "normal" // LuckBias true
		enemy.HP = allySecondDmg
		assert.True(t, e.luckDouble(ally, []*Unit{enemy}, basic, share, ext{}, false, 10, false))
		assert.False(t, e.luckDouble(ally, []*Unit{enemy}, basic, share, ext{}, false, 0, false), "0% never triggers")

		ally.HP = enemySecondDmg
		assert.False(t, e.luckDouble(enemy, []*Unit{ally}, basic, share, ext{}, false, 50, true))
		assert.True(t, e.luckDouble(enemy, []*Unit{ally}, basic, share, ext{}, false, 100, true), "100% still triggers")

		e.state.Difficulty = "hard" // LuckBias false
		enemy.HP = allySecondDmg
		assert.False(t, e.luckDouble(ally, []*Unit{enemy}, basic, share, ext{}, false, 10, false))
		ally.HP = enemySecondDmg
		assert.True(t, e.luckDouble(enemy, []*Unit{ally}, basic, share, ext{}, false, 50, true))
	})
}
