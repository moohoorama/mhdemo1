package gui

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"srpg/internal/content"
)

func TestEveryTraitHasABoardSlot(t *testing.T) {
	d, err := content.Load("../../assets/data")
	require.NoError(t, err)
	for id, tr := range d.Traits {
		ci := slices.IndexFunc(traitColumns, func(c struct {
			name string
			subs []string
		}) bool {
			return c.name == tr.Group
		})
		if !assert.GreaterOrEqual(t, ci, 0, "%s group %q", id, tr.Group) {
			continue
		}
		assert.Contains(t, traitColumns[ci].subs, tr.Sub, "%s", id)
	}
}
