package content_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"srpg/internal/content"
)

func TestGobRoundTripAndSpeed(t *testing.T) {
	t0 := time.Now()
	base, err := content.Load("../../assets/data")
	require.NoError(t, err)
	jsonDur := time.Since(t0)

	var buf bytes.Buffer
	require.NoError(t, base.EncodeGob(&buf))

	t1 := time.Now()
	dec, err := content.DecodeGobBytes(buf.Bytes())
	require.NoError(t, err)
	gobDur := time.Since(t1)

	t.Logf("JSON Load: %v | Gob Decode (%d bytes): %v (%.1fx faster)", jsonDur, buf.Len(), gobDur, float64(jsonDur)/float64(max(1, gobDur)))
	assertGobFidelity(t, base, dec)

	// Also verify reform dataset round-trip.
	ref, err := base.ForRuleSet(content.RuleSetReform)
	require.NoError(t, err)
	var rbuf bytes.Buffer
	require.NoError(t, ref.EncodeGob(&rbuf))
	rdec, err := content.DecodeGobBytes(rbuf.Bytes())
	require.NoError(t, err)
	assertGobFidelity(t, ref, rdec)
}

func assertGobFidelity(t *testing.T, want, got *content.Data) {
	t.Helper()
	assert.Equal(t, want.Hash, got.Hash, "Hash")
	assert.Equal(t, want.RuleSet, got.RuleSet, "RuleSet")
	assert.Equal(t, want.Terrain, got.Terrain, "Terrain (including Cost == &0)")
	assert.Equal(t, want.Boats, got.Boats, "Boats")
	assert.Equal(t, want.Grounds, got.Grounds, "Grounds")
	assert.Equal(t, want.Structures, got.Structures, "Structures")
	assert.Equal(t, want.States, got.States, "States")
	assert.Equal(t, want.Traits, got.Traits, "Traits")
	assert.Equal(t, want.Skills, got.Skills, "Skills")
	assert.Equal(t, want.Items, got.Items, "Items")
	assert.Equal(t, want.Equipment, got.Equipment, "Equipment")
	assert.Equal(t, len(want.Classes), len(got.Classes), "Classes count")
	assert.Equal(t, len(want.Characters), len(got.Characters), "Characters count")
	assert.Equal(t, len(want.Stages), len(got.Stages), "Stages count")
	assert.Equal(t, len(want.Maps), len(got.Maps), "Maps count")
	assert.Equal(t, len(want.Explores), len(got.Explores), "Explores count")
	assert.Equal(t, len(want.Nodes), len(got.Nodes), "Nodes count")

	// Verify impassable terrain rules (Cost == &0) survive gob round-trip for every group.
	impassable := []struct {
		name string
		cell content.Cell
	}{
		{"burning fence (gzF)", content.Cell{Ground: 'g', Structure: 'z', State: 'F'}},
		{"fence (gz-)", content.Cell{Ground: 'g', Structure: 'z', State: content.NoLayer}},
		{"flame (g-F)", content.Cell{Ground: 'g', Structure: content.NoLayer, State: 'F'}},
		{"obstacle (gx-)", content.Cell{Ground: 'g', Structure: 'x', State: content.NoLayer}},
		{"beacon (gB-)", content.Cell{Ground: 'g', Structure: 'B', State: content.NoLayer}},
		{"broken bridge (wbx)", content.Cell{Ground: 'w', Structure: 'b', State: 'x'}},
	}
	for grp := range want.Terrain {
		for _, tc := range impassable {
			assert.Equal(t, want.Move(grp, tc.cell, false), got.Move(grp, tc.cell, false), "%s: %s", grp, tc.name)
			assert.Zero(t, got.Move(grp, tc.cell, false).Cost, "%s: %s must have Cost 0", grp, tc.name)
		}
	}
}
