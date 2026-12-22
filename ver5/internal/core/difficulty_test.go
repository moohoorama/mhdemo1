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

	t.Run("all difficulties share hard enemy shift", func(t *testing.T) {
		lv := func(e *Engine) int { return e.char("yuanshao").Level }
		assert.Equal(t, lv(hard), lv(easy))
		assert.Equal(t, lv(hard), lv(normal))
	})
	t.Run("allied armies and joining officers share hard's fixed shift across all difficulties", func(t *testing.T) {
		assert.Equal(t, hard.char("gongsunzan").Level, easy.char("gongsunzan").Level)
		assert.Equal(t, hard.char("gongsunzan").Level, normal.char("gongsunzan").Level)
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

	t.Run("effectiveHit blends hostile rolls by ratio without altering 0% or 100%", func(t *testing.T) {
		e.state.Difficulty = "easy" // HitBias 1/3
		assert.InDelta(t, 80.0, e.effectiveHit(ally, enemy, 70), 1e-9)
		assert.InDelta(t, 40.0, e.effectiveHit(ally, enemy, 10), 1e-9)
		assert.InDelta(t, 60.0, e.effectiveHit(enemy, ally, 90), 1e-9)
		assert.InDelta(t, 20.0, e.effectiveHit(enemy, ally, 30), 1e-9)
		assert.Equal(t, 0.0, e.effectiveHit(ally, enemy, 0))
		assert.Equal(t, 100.0, e.effectiveHit(ally, enemy, 100))
		assert.Equal(t, 0.0, e.effectiveHit(enemy, ally, 0))
		assert.Equal(t, 100.0, e.effectiveHit(enemy, ally, 100))
		assert.Equal(t, 50.0, e.effectiveHit(ally, ally, 50), "same faction is untouched")

		e.state.Difficulty = "casual" // HitBias 2/3
		assert.InDelta(t, 90.0, e.effectiveHit(ally, enemy, 70), 1e-9)
		assert.InDelta(t, 30.0, e.effectiveHit(enemy, ally, 90), 1e-9)

		e.state.Difficulty = "normal" // HitBias 0
		assert.Equal(t, 85.0, e.effectiveHit(ally, enemy, 85))
		assert.Equal(t, 85.0, e.effectiveHit(enemy, ally, 85))
	})

	t.Run("effectiveCrit averages lethal rolls with 100%/0% by LuckBias mode", func(t *testing.T) {
		basic := e.data.Rules.BasicAttack
		b := blow{share: 1}
		// HP-dependent modifiers can change damage as soon as the target is wounded.
		allyHP, enemyHP := ally.HP, enemy.HP
		defer func() { ally.HP, enemy.HP = allyHP, enemyHP }()
		lethal := func(attacker, target *Unit) {
			ally.HP, enemy.HP = allyHP, enemyHP
			target.HP = 1
			require.GreaterOrEqual(t, e.blowDamage(attacker, target, basic, b, true), target.HP)
		}
		e.state.Difficulty = "easy"
		lethal(ally, enemy)
		assert.InDelta(t, 60.0, e.effectiveCrit(ally, enemy, basic, b, 20), 1e-9)
		assert.Equal(t, 0.0, e.effectiveCrit(ally, enemy, basic, b, 0), "0% never triggers")
		enemy.HP = enemyHP
		require.Less(t, e.blowDamage(ally, enemy, basic, b, true), enemy.HP)
		assert.Equal(t, 20.0, e.effectiveCrit(ally, enemy, basic, b, 20), "non-lethal untouched")

		lethal(enemy, ally)
		assert.InDelta(t, 25.0, e.effectiveCrit(enemy, ally, basic, b, 50), 1e-9)
		assert.Equal(t, 100.0, e.effectiveCrit(enemy, ally, basic, b, 100), "100% still triggers")
		ally.HP = allyHP
		require.Less(t, e.blowDamage(enemy, ally, basic, b, true), ally.HP)
		assert.Equal(t, 50.0, e.effectiveCrit(enemy, ally, basic, b, 50), "non-lethal untouched")

		// Normal has LuckBias "defense" -> only enemy lethal crit is halved; ally offense untouched
		e.state.Difficulty = "normal"
		lethal(ally, enemy)
		assert.Equal(t, 20.0, e.effectiveCrit(ally, enemy, basic, b, 20))
		lethal(enemy, ally)
		assert.InDelta(t, 25.0, e.effectiveCrit(enemy, ally, basic, b, 50), 1e-9)

		// Hard has LuckBias "" -> untouched
		e.state.Difficulty = "hard"
		lethal(ally, enemy)
		assert.Equal(t, 20.0, e.effectiveCrit(ally, enemy, basic, b, 20))
		lethal(enemy, ally)
		assert.Equal(t, 50.0, e.effectiveCrit(enemy, ally, basic, b, 50))
	})

	t.Run("effectiveDouble averages lethal rolls with 100%/0% by LuckBias mode", func(t *testing.T) {
		basic := e.data.Rules.BasicAttack
		share := map[string]float64{enemy.ID: 1, ally.ID: 1}
		allySecondDmg := e.blowDamage(ally, enemy, basic, blow{share: e.data.Rules.DoubleShare, second: true}, false)
		enemySecondDmg := e.blowDamage(enemy, ally, basic, blow{share: e.data.Rules.DoubleShare, second: true}, false)
		require.Greater(t, allySecondDmg, 0)
		require.Greater(t, enemySecondDmg, 0)

		e.state.Difficulty = "easy" // LuckBias "both"
		enemy.HP = allySecondDmg
		assert.InDelta(t, 55.0, e.effectiveDouble(ally, []*Unit{enemy}, basic, share, ext{}, false, 10), 1e-9)
		assert.Equal(t, 0.0, e.effectiveDouble(ally, []*Unit{enemy}, basic, share, ext{}, false, 0))

		ally.HP = enemySecondDmg
		assert.InDelta(t, 25.0, e.effectiveDouble(enemy, []*Unit{ally}, basic, share, ext{}, false, 50), 1e-9)
		assert.Equal(t, 100.0, e.effectiveDouble(enemy, []*Unit{ally}, basic, share, ext{}, false, 100))

		e.state.Difficulty = "normal" // LuckBias "defense"
		enemy.HP = allySecondDmg
		assert.Equal(t, 10.0, e.effectiveDouble(ally, []*Unit{enemy}, basic, share, ext{}, false, 10))
		ally.HP = enemySecondDmg
		assert.InDelta(t, 25.0, e.effectiveDouble(enemy, []*Unit{ally}, basic, share, ext{}, false, 50), 1e-9)

		e.state.Difficulty = "hard" // LuckBias ""
		enemy.HP = allySecondDmg
		assert.Equal(t, 10.0, e.effectiveDouble(ally, []*Unit{enemy}, basic, share, ext{}, false, 10))
		ally.HP = enemySecondDmg
		assert.Equal(t, 50.0, e.effectiveDouble(enemy, []*Unit{ally}, basic, share, ext{}, false, 50))
	})
}

func TestDifficultyProbabilityBiasFormulas(t *testing.T) {
	d := &content.Data{
		Rules: content.Rules{
			DoubleShare: 1.0,
			Difficulties: []content.Difficulty{
				{ID: "casual", Name: "쉬움", EnemyShift: 0.15, XPPct: 80, TakenPct: 40, HitBias: 2.0 / 3.0, LuckBias: "both"},
				{ID: "easy", Name: "일반", EnemyShift: 0.15, XPPct: 80, TakenPct: 60, HitBias: 1.0 / 3.0, LuckBias: "both"},
				{ID: "normal", Name: "어려움", EnemyShift: 0.15, XPPct: 80, TakenPct: 80, LuckBias: "defense"},
				{ID: "hard", Name: "매우 어려움", EnemyShift: 0.15, XPPct: 80},
				{ID: "extreme", Name: "극한", EnemyShift: 0.15, XPPct: 80, SmartAI: true},
			},
		},
	}
	e := fromState(d, State{Difficulty: "casual"})
	ally := &Unit{ID: "a", Faction: "ally", HP: 100}
	enemy := &Unit{ID: "e", Faction: "enemy", HP: 100}

	// HitBias 2/3 (casual)
	assert.InDelta(t, 90.0, e.effectiveHit(ally, enemy, 70), 1e-9)
	assert.InDelta(t, 80.0, e.effectiveHit(ally, enemy, 40), 1e-9)
	assert.InDelta(t, 30.0, e.effectiveHit(enemy, ally, 90), 1e-9)
	assert.Equal(t, 0.0, e.effectiveHit(ally, enemy, 0))
	assert.Equal(t, 100.0, e.effectiveHit(ally, enemy, 100))

	// HitBias 1/3 (easy)
	e.state.Difficulty = "easy"
	assert.InDelta(t, 80.0, e.effectiveHit(ally, enemy, 70), 1e-9)
	assert.InDelta(t, 60.0, e.effectiveHit(enemy, ally, 90), 1e-9)

	// HitBias 0 (normal/hard/extreme)
	e.state.Difficulty = "normal"
	assert.Equal(t, 70.0, e.effectiveHit(ally, enemy, 70))
	assert.Equal(t, 70.0, e.effectiveHit(enemy, ally, 70))
}
