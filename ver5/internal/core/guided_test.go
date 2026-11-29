package core

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGuidedStaysThroughSaveAndRetry(t *testing.T) {
	e := battle(t)
	before := e.Snapshot()
	e.MarkGuided("gear")
	assert.True(t, e.Guided("gear"))
	assert.False(t, e.Guided("promote"))
	assert.Empty(t, before.Guided, "a state taken before is not changed")

	t.Run("save", func(t *testing.T) {
		r, err := Restore(e.Data(), e.Snapshot())
		require.NoError(t, err)
		assert.True(t, r.Guided("gear"))
	})
	t.Run("retry", func(t *testing.T) {
		snap := e.Snapshot()
		for i := range snap.Units {
			if snap.Units[i].Faction == "ally" {
				snap.Units[i].HP = 0
			}
		}
		r, err := Restore(e.Data(), snap)
		require.NoError(t, err)
		applyOK(t, r, Command{Kind: "end"})
		require.NoError(t, r.Retry())
		assert.True(t, r.Guided("gear"))
	})
}
