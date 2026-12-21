package core

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBarrageHitEffects(t *testing.T) {
	field := func(t *testing.T, traits ...string) *v6H {
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "horse_crossbow", X: 2, Y: 6, Traits: append([]string{"volley"}, traits...)})
		h.setMP("a", 60)
		h.place("first", v6Unit{Side: "enemy", X: 4, Y: 6})
		h.place("second", v6Unit{Side: "enemy", X: 4, Y: 5})
		h.place("outside", v6Unit{Side: "enemy", X: 5, Y: 5})
		h.sure()
		return h
	}
	t.Run("direct hits", func(t *testing.T) {
		h := field(t, "spell_slowness", "spell_lower_attack")
		r := h.skill("a", "barrage", "first")
		for _, id := range []string{"first", "second"} {
			require.Positive(t, v6dOne(t, h, r, "a", id).Damage)
			assert.Equal(t, []int{1, -2}, v6dStatus(h, id, "speed"), id)
			assert.Negative(t, h.statusOf(id, "attack").Value, id)
		}
		assert.Empty(t, h.blows(r, "a", "outside"))
		assert.Zero(t, h.statusOf("outside", "speed").Turns)
	})
	t.Run("overlapping suppression", func(t *testing.T) {
		h := field(t, "suppress_shot", "spell_slowness", "spell_slowness_2")
		h.unit("second").Status["speed"] = Status{Turns: 3, Value: 2}
		h.skill("a", "barrage", "first")
		assert.Equal(t, []int{1, -3}, v6dStatus(h, "first", "speed"))
		assert.Zero(t, h.statusOf("second", "speed").Turns)
		assert.Equal(t, []int{1, -2}, v6dStatus(h, "outside", "speed"))
	})
	t.Run("suppression alone", func(t *testing.T) {
		h := field(t, "suppress_shot")
		h.skill("a", "barrage", "first")
		for _, id := range []string{"first", "second", "outside"} {
			assert.Equal(t, []int{1, -2}, v6dStatus(h, id, "speed"), id)
		}
	})
	t.Run("immune target", func(t *testing.T) {
		h := field(t, "spell_slowness", "spell_lower_attack")
		h.place("immune", v6Unit{Side: "enemy", X: 2, Y: 8, Traits: []string{"strict_order"}})
		r := h.skill("a", "barrage", "first")
		require.Positive(t, v6dOne(t, h, r, "a", "immune").Damage)
		assert.Zero(t, h.statusOf("immune", "speed").Turns)
		assert.Zero(t, h.statusOf("immune", "attack").Turns)
	})
	t.Run("no damage", func(t *testing.T) {
		h := field(t, "spell_slowness", "spell_lower_attack", "suppress_shot")
		h.unit("first").InvulnTurns = 1
		h.unit("second").InvulnTurns = 1
		h.skill("a", "barrage", "first")
		for _, id := range []string{"first", "second", "outside"} {
			assert.Zero(t, h.statusOf(id, "speed").Turns)
			assert.Zero(t, h.statusOf(id, "attack").Turns)
		}
	})
}
