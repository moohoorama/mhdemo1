package core

import (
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
	e.state.Inventory["pangtong_manual"] = 2

	// Officer without chain can learn it during preparation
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
