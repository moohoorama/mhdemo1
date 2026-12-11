package gui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"srpg/internal/core"
)

func TestGroupPairsPutsDeputyUnderLeader(t *testing.T) {
	type row struct{ id, boss string }
	pair := func(r *row) (string, string) { return r.id, r.boss }
	t.Run("sorted apart", func(t *testing.T) {
		rows := []row{{"d", "a"}, {"b", ""}, {"a", ""}, {"c", ""}}
		kinds := groupPairs(rows, pair)
		assert.Equal(t, []row{{"b", ""}, {"a", ""}, {"d", "a"}, {"c", ""}}, rows)
		assert.Equal(t, []pairKind{pairNone, pairLead, pairDeputy, pairNone}, kinds)
	})
	t.Run("leader not listed", func(t *testing.T) {
		rows := []row{{"d", "gone"}, {"a", ""}}
		kinds := groupPairs(rows, pair)
		assert.Equal(t, []row{{"d", "gone"}, {"a", ""}}, rows)
		assert.Equal(t, []pairKind{pairNone, pairNone}, kinds)
	})
}

func TestPairRoster(t *testing.T) {
	roster := []core.Character{{ID: "d"}, {ID: "a", Deputy: "d"}, {ID: "c"}}
	got := pairRoster(roster)
	assert.Equal(t, []string{"a", "d", "c"}, []string{got[0].ID, got[1].ID, got[2].ID})
	assert.Equal(t, pairLead, pairRowKind(got, got[0]))
	assert.Equal(t, pairDeputy, pairRowKind(got, got[1]))
	assert.Equal(t, pairNone, pairRowKind(got, got[2]))
}
