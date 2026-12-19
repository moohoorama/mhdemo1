package core

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"srpg/internal/content"
)

// 묶음 5·시스템 rules the frozen ver6 cases do not reach (D-312).
func TestBundle5Rules(t *testing.T) {
	won := content.Duel{ID: "b5", Ally: "a", Enemy: "E", Outcome: "victory", AllyResult: "stay", EnemyResult: "retreat", Text: "b5"}

	t.Run("a foe felled in a duel sets off 격파, 위압 and 승세 as a fall in a fight does (D-312)", func(t *testing.T) {
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"crush", "intimidate"}})
		h.place("H", v6Unit{X: 4, Y: 6, Traits: []string{"victory_surge"}})
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.place("N", v6Unit{Side: "enemy", X: 7, Y: 7})
		h.setMP("a", 0)
		h.clearStatus("H")
		h.e.duel(h.unit("a"), "a", h.unit("E"), won)
		require.Zero(t, h.unit("E").HP, "the duel fells E")
		assert.Equal(t, floorDown(float64(h.stats("a").MaxMP)*0.2), h.unit("a").MP, "격파: a fifth of max spell points")
		assert.Negative(t, h.statusOf("N", "attack").Value, "위압 shakes the foe beside E")
		assert.Equal(t, Status{Turns: 1, Value: 20}, h.statusOf("H", "attack"), "승세 for the ally beside a")
	})

	t.Run("a duel's winner sweeps on with 요극 while each foe it strikes falls", func(t *testing.T) {
		h := v6Arena(t)
		h.place("a", v6cHalberd())
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 6})
		v6cFoes(h, map[string][3]int{"d1": {5, 7, 1}, "d2": {4, 6, 1}})
		h.sure()
		h.e.duel(h.unit("a"), "a", h.unit("E"), won)
		require.Zero(t, h.unit("E").HP)
		assert.Zero(t, h.unit("d1").HP, "the sweep after the duel fells d1")
		assert.Zero(t, h.unit("d2").HP, "and goes on to d2 while each falls")
	})
}
