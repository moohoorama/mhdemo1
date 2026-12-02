package core

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResortie(t *testing.T) {
	lose := func(t *testing.T) (*Engine, map[string]int) {
		e, a, _ := arena(t)
		before := map[string]int{}
		for _, c := range e.state.Checkpoint.Characters {
			before[c.ID] = c.Level
		}
		e.gainXP("hero", 3*XPPerLevel) // the lost try made the hero grow
		e.state.Learning = nil
		a.HP = 0
		apply(t, e, Command{Kind: "wait", Actor: "archer1"})
		require.Equal(t, "defeat", e.state.Result)
		return e, before
	}
	level := func(e *Engine, id string) (int, int) {
		c := e.char(id)
		return c.Level, c.Points
	}

	t.Run("a resortie keeps the levels the lost try gained and counts itself", func(t *testing.T) {
		e, before := lose(t)
		grown, _ := level(e, "hero")
		require.Greater(t, grown, before["hero"])
		_, points := e.char("hero").Level, e.state.Checkpoint.Characters[0].Points
		require.NoError(t, e.Resortie())
		assert.Equal(t, "scenario", e.state.Phase)
		lv, pts := level(e, "hero")
		assert.Equal(t, grown, lv)
		assert.GreaterOrEqual(t, pts, points)
		assert.Equal(t, 1, e.state.Resorties)
	})
	t.Run("a plain retry goes back to the levels before the battle and keeps the count", func(t *testing.T) {
		e, before := lose(t)
		e.state.Resorties = 2
		require.NoError(t, e.Retry())
		lv, _ := level(e, "hero")
		assert.Equal(t, before["hero"], lv)
		assert.Equal(t, 2, e.state.Resorties)
	})
	t.Run("the count survives a save", func(t *testing.T) {
		e, _ := lose(t)
		require.NoError(t, e.Resortie())
		r, err := Restore(e.data, e.Snapshot())
		require.NoError(t, err)
		assert.Equal(t, 1, r.state.Resorties)
	})
}
