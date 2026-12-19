package core

import (
	"fmt"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"srpg/internal/content"
)

func TestLearnTraitConsumableItem(t *testing.T) {
	d, err := content.Load("../../assets/data")
	require.NoError(t, err)
	it, ok := d.Items["pangtong_manual"]
	require.True(t, ok)
	assert.Equal(t, content.ItemLearnTrait, it.Effect)
	assert.Equal(t, "chain", it.Trait)

	e, err := NewAtWith(d, 1, "c30r-battle", "normal", Start{Level: 30})
	require.NoError(t, err)
	e.state.Learning = nil
	e.char("fazheng").Learned = append(e.char("fazheng").Learned, "fire")
	e.state.Inventory["pangtong_manual"] = 2

	// Officer with a single-target spell and without chain can learn it during preparation
	require.True(t, e.CanLearnTraitAway("pangtong_manual", "fazheng"))
	res, err := e.Apply(Command{Kind: "item", Actor: "fazheng", Target: "fazheng", Item: "pangtong_manual"})
	require.NoError(t, err)
	assert.Equal(t, 1, e.state.Inventory["pangtong_manual"])
	assert.True(t, slices.Contains(e.char("fazheng").Learned, "chain"))
	assert.True(t, slices.ContainsFunc(res.Events, func(ev Event) bool { return ev.Kind == "learn" && ev.Actor == "fazheng" && ev.Target == "chain" }))

	// Cannot learn twice
	assert.False(t, e.CanLearnTraitAway("pangtong_manual", "fazheng"))
	_, err = e.Apply(Command{Kind: "item", Actor: "fazheng", Target: "fazheng", Item: "pangtong_manual"})
	assert.Error(t, err)

	// Cannot use in battle
	_, err = e.Apply(Command{Kind: "start"})
	require.NoError(t, err)
	e.state.Phase = "battle"
	_, err = e.Apply(Command{Kind: "item", Actor: "liubei", Target: "liubei", Item: "pangtong_manual"})
	assert.Error(t, err)
}

func TestManualAutoMetaNeedsAndRandomizer(t *testing.T) {
	d, err := content.Load("../../assets/data")
	require.NoError(t, err)

	// Auto-generated name, desc and icon from trait ID
	m := d.Items["manual_foresight"]
	assert.Equal(t, "병법서·군략", m.Name) // ver6: 선견 → 군략
	assert.Equal(t, "primer", m.Icon)
	assert.Contains(t, m.Desc, "군략")

	// Anyone may learn a manual whatever its Needs (rules-systems.md 7.1): infantry liubei learns mounted-only
	// horse_archery, which stays idle for him, as mounted guanyu does.
	e, err := NewAtWith(d, 1, "c01-battle", "normal", Start{Level: 10})
	require.NoError(t, err)
	e.state.Inventory["manual_horse_archery"] = 1
	assert.True(t, e.CanLearnTraitOfficer("manual_horse_archery", "liubei"))
	assert.True(t, e.CanLearnTraitAway("manual_horse_archery", "liubei"))
	assert.True(t, e.TraitIdle("liubei", "", "horse_archery"))
	assert.True(t, e.CanLearnTraitOfficer("manual_horse_archery", "guanyu"))
	assert.True(t, e.CanLearnTraitAway("manual_horse_archery", "guanyu"))

	// Randomizer: manuals get randomized to learnable first stages, prerequisites or not, without duplicates but
	// for the 수계·지계 a route may be given (9.4·9.6절), named after what they teach; pangtong_manual teaches 연환
	// while 방통 still has it, else one of 방통's traits.
	kept, moved := false, false
	for i := range 40 {
		rd := d.ForRandom(content.RandomOptions{Seed: fmt.Sprintf("낙양 최강 방통 %d", i)})
		seen := map[string]bool{}
		for id, it := range rd.Items {
			if it.Effect != content.ItemLearnTrait {
				continue
			}
			tr, ok := rd.Traits[it.Trait]
			require.True(t, ok, "manual %s trait %s exists", id, it.Trait)
			assert.Equal(t, rd.Rules.LearnCost, tr.Cost, "manual %s teaches a learnable trait", id)
			assert.LessOrEqual(t, tr.Stage, 1, "manual %s teaches a first stage", id)
			assert.False(t, seen[it.Trait] && it.Trait != "water" && it.Trait != "earth", "manual %s duplicate trait %s", id, it.Trait)
			seen[it.Trait] = true
			assert.Equal(t, "병법서·"+tr.Name, it.Name, id)
			assert.Contains(t, it.Desc, tr.Name, id)
		}
		it, learn := rd.Items["pangtong_manual"], rd.Characters["pangtong"].Learn
		assert.Contains(t, learn, it.Trait)
		if slices.Contains(learn, "chain") {
			assert.Equal(t, "chain", it.Trait)
			kept = true
		} else {
			moved = true
		}
	}
	assert.True(t, kept && moved, "the seeds cover 방통 with and without 연환")
}
