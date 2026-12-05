package gui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"srpg/internal/content"
	"srpg/internal/core"
)

func TestEndPromptWaitsForLevelUpAndLearning(t *testing.T) {
	g := battleController(t)
	state := g.S.Engine.Snapshot()
	for i := range state.Units {
		if state.Units[i].Faction == "ally" {
			state.Units[i].Done, state.Units[i].Acted, state.Units[i].Moved = true, true, true
		}
	}
	for i := range state.Characters {
		if state.Characters[i].ID == "hero" {
			state.Characters[i].Points = 100
		}
	}
	state.Learning = []string{"hero"}
	var err error
	g.S.Engine, err = core.Restore(g.S.Data, state)
	require.NoError(t, err)
	require.NotEmpty(t, g.S.Engine.Observe().Learners)
	g.modals = []*modal{{kind: "levelup"}, {kind: "levelup"}}
	for i := 0; i < 2; i++ {
		g.offerEnd(g.S.Engine.Observe())
		assert.Empty(t, g.overlays)
		assert.Empty(t, g.endAsked)
		assert.False(t, g.openOverlay("menu"))
		g.closeModal()
	}
	// Check authoritative engine learning even before the cached UI list refreshes.
	g.offerEnd(g.S.Engine.Observe())
	assert.Empty(t, g.overlays)
	assert.Empty(t, g.endAsked)
	assert.False(t, g.askWith("blocked", "yes", "no", nil))
	before := g.S.Engine.Observe()
	g.endPhase()
	assert.Equal(t, before.Revision, g.S.Engine.Observe().Revision)
	_, err = g.S.Engine.Apply(core.Command{Kind: "learn_close", Actor: "hero"})
	require.NoError(t, err)
	g.offerEnd(g.S.Engine.Observe())
	require.Equal(t, "confirm", g.overlay())
	require.NotEmpty(t, g.endAsked)
	require.NotNil(t, g.answer)
	g.closeOverlay()
	g.answer()
	assert.Equal(t, "enemy", g.S.Engine.Observe().Turn)
}

func TestEndPromptDeclineIsOncePerTurn(t *testing.T) {
	g := battleController(t)
	o := g.S.Engine.Observe()
	for i := range o.UnitViews {
		if o.UnitViews[i].Faction == "ally" {
			o.UnitViews[i].Done = true
		}
	}
	g.offerEnd(o)
	require.Equal(t, "confirm", g.overlay())
	g.closeOverlay()
	g.offerEnd(o)
	assert.Empty(t, g.overlays)
}

func TestOverlayClosesBackToTheOneBeneath(t *testing.T) {
	g := battleController(t)
	require.True(t, g.openOverlay("party"))
	require.True(t, g.openOverlay("equipment"))
	assert.Equal(t, "equipment", g.overlay())

	t.Run("close returns to the window beneath", func(t *testing.T) {
		g.closeOverlay()
		assert.Equal(t, "party", g.overlay())
	})
	t.Run("escape and right click close one at a time", func(t *testing.T) {
		require.True(t, g.openOverlay("deputy"))
		g.rightClick()
		assert.Equal(t, "party", g.overlay())
		g.rightClick()
		assert.Empty(t, g.overlays)
	})
	t.Run("a confirmation answered returns to its window", func(t *testing.T) {
		require.True(t, g.openOverlay("menu"))
		require.True(t, g.askWith("?", "예", "아니오", func() {}))
		g.closeOverlay()
		assert.Equal(t, "menu", g.overlay())
		g.closeOverlays()
		assert.Empty(t, g.overlays)
	})
}

func TestDeputyTraitShelfAndConfirmOverlay(t *testing.T) {
	g := battleController(t)
	g.S.Data.Traits["dep_t"] = content.Trait{Name: "부관임명", Kind: "talent", Cost: 500, Effects: map[string]float64{content.FxDeputyAppoint: 1}}
	g.S.Data.Traits["dup_t"] = content.Trait{Name: "중복특기", Kind: "talent", Cost: 500, Effects: map[string]float64{content.FxAccuracy: 10}}
	g.S.Data.Traits["stack_t"] = content.Trait{Name: "공격증가", Kind: "talent", Cost: 500, Effects: map[string]float64{content.FxStatIncrease + "attack": .1}}
	s := g.S.Engine.Snapshot()
	var lead *core.Character
	for i := range s.Characters {
		if s.Characters[i].ID == "hero" {
			lead = &s.Characters[i]
		}
	}
	require.NotNil(t, lead)
	def := g.S.Data.Characters[lead.Def]
	def.Learn = append(def.Learn, "dup_t", "stack_t")
	g.S.Data.Characters[lead.Def] = def
	lead.Learned = append(lead.Learned, "dep_t")
	lead.Points = 1500
	lead.Deputy = "dep1"
	g.S.Data.Characters["dep1"] = g.S.Data.Characters["archer1"]
	s.Characters = append(s.Characters, core.Character{
		ID: "dep1", Def: "dep1", Class: g.S.Data.Characters["dep1"].Class, Level: 1,
		Equipment: map[string]string{}, Learned: []string{"dup_t", "stack_t"},
	})
	e, err := core.Restore(g.S.Data, s)
	require.NoError(t, err)
	g.S.Engine = e

	v := g.S.View()
	of := g.officer(v, lead.ID)
	require.NotNil(t, of)
	var dup, stk traitEntry
	for _, sh := range g.shelvesOf(of) {
		for _, te := range sh.traits {
			if te.id == "dup_t" {
				dup = te
			}
			if te.id == "stack_t" {
				stk = te
			}
		}
	}
	assert.True(t, dup.learnable && dup.affordable && dup.deputy && !dup.deputyStack)
	assert.True(t, stk.learnable && stk.affordable && stk.deputy && stk.deputyStack)

	require.True(t, g.openOverlay("party"))
	g.party.learning = true
	g.askLearnConfirm(lead.ID, "dep1", "dup_t", 500, lead.Points)
	assert.Equal(t, "learn_confirm", g.overlay())
	g.updateLearning()
	assert.True(t, g.party.learning, "confirm popup over party must not end level-up learning")
	g.closeOverlay()
	assert.Equal(t, "party", g.overlay())
}
