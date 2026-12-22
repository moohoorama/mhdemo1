package core

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"srpg/internal/content"
)

func TestDataRevOfficerRemovedRefundsOnceAndProtectsManuals(t *testing.T) {
	d, err := content.Load("../../assets/data")
	require.NoError(t, err)
	require.NotEmpty(t, d.Migration.Revisions)

	// Pick the first officer and dropped trait dynamically from Rev 1 so no bundle IDs are hardcoded.
	rev1 := d.Migration.Revisions[0]
	var officerID, droppedTrait string
	for id, traits := range rev1.OfficerRemoved {
		if len(traits) > 0 && d.Characters[id].Playable {
			officerID, droppedTrait = id, traits[0]
			break
		}
	}
	require.NotEmpty(t, officerID)
	require.NotEmpty(t, droppedTrait)

	e, err := NewGame(d, 1, "normal")
	require.NoError(t, err)
	require.Equal(t, d.Migration.LatestRev(), e.Snapshot().DataRev, "NewGame starts at latest DataRev")

	// Build a legacy (DataRev: 0) save where officerID learned the dropped trait + one current trait.
	s := e.Snapshot()
	s.DataRev = 0
	keptTrait := d.Characters[officerID].Learn[0]
	idx := slices.IndexFunc(s.Characters, func(c Character) bool { return c.ID == officerID })
	if idx < 0 {
		s.Characters = append(s.Characters, Character{
			ID:        officerID,
			Def:       officerID,
			Class:     d.Characters[officerID].Class,
			Level:     45,
			Points:    200,
			Learned:   []string{droppedTrait, keptTrait},
			Equipment: map[string]string{},
		})
	} else {
		s.Characters[idx].Points = 200
		s.Characters[idx].Learned = []string{droppedTrait, keptTrait}
	}
	// Plain Restore rejects outdated DataRev with ChangedContent.
	_, err = Restore(d, s)
	require.Error(t, err)
	assert.True(t, strings.HasPrefix(err.Error(), "ChangedContent"), "got %v", err)

	// RestoreChanged applies Rev 1 once: removes droppedTrait, refunds cost, keeps keptTrait, advances DataRev.
	migrated, err := RestoreChanged(d, s)
	require.NoError(t, err)
	snap := migrated.Snapshot()
	assert.Equal(t, d.Migration.LatestRev(), snap.DataRev)

	got := migrated.char(officerID)
	require.NotNil(t, got)
	assert.NotContains(t, got.Learned, droppedTrait)
	assert.Contains(t, got.Learned, keptTrait)
	wantRefund := d.Traits[droppedTrait].Cost
	if wantRefund <= 0 {
		wantRefund = d.Rules.LearnCost
	}
	assert.Equal(t, 200+wantRefund, got.Points)

	// Re-loading after the officer re-learns droppedTrait at LatestRev must NOT strip it or refund again.
	snap2 := migrated.Snapshot()
	i2 := slices.IndexFunc(snap2.Characters, func(c Character) bool { return c.ID == officerID })
	snap2.Characters[i2].Learned = append(snap2.Characters[i2].Learned, droppedTrait)
	reloaded, err := Restore(d, snap2)
	require.NoError(t, err)
	assert.Contains(t, reloaded.char(officerID).Learned, droppedTrait)
	assert.Equal(t, 200+wantRefund, reloaded.char(officerID).Points)

	// ManualLearned protects a trait even when a newer revision removes it from the officer's Learn list.
	sManual := copyOf(s)
	i3 := slices.IndexFunc(sManual.Characters, func(c Character) bool { return c.ID == officerID })
	sManual.Characters[i3].ManualLearned = []string{droppedTrait}
	prot, err := RestoreChanged(d, sManual)
	require.NoError(t, err)
	assert.Contains(t, prot.char(officerID).Learned, droppedTrait, "manual-learned trait must be preserved")
	assert.Equal(t, 200, prot.char(officerID).Points, "no refund when manual-learned trait is kept")
}
