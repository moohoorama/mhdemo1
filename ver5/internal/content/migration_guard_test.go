package content

import (
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

var updateRosterBaseline = flag.Bool("update-roster-baseline", false, "update testdata/roster_traits_baseline.json after recording dropped traits in migration.json")

type rosterTraitsBaseline struct {
	DataRev  int                 `json:"data_rev"`
	Officers map[string][]string `json:"officers"`
}

func currentRosterTraits(d *Data) map[string][]string {
	out := make(map[string][]string)
	for id, c := range d.Characters {
		if !c.Playable {
			continue
		}
		learn := slices.Clone(c.Learn)
		slices.Sort(learn)
		learn = slices.Compact(learn)
		out[id] = learn
	}
	return out
}

// TestRosterTraitChangesRecordedInMigration fails whenever a playable officer loses a trait from their
// Learn list without a newer Migration.Revisions entry in assets/data/migration.json (or global Removed).
// This prevents forgetting to register save-load refunds when editing officer traits.
func TestRosterTraitChangesRecordedInMigration(t *testing.T) {
	d, err := Load("../../assets/data")
	require.NoError(t, err)

	basePath := filepath.Join("testdata", "roster_traits_baseline.json")
	cur := currentRosterTraits(d)
	latestRev := d.Migration.LatestRev()

	raw, err := os.ReadFile(basePath)
	if os.IsNotExist(err) && *updateRosterBaseline {
		writeRosterBaseline(t, basePath, rosterTraitsBaseline{DataRev: latestRev, Officers: cur})
		return
	}
	require.NoError(t, err, "missing %s; generate with -update-roster-baseline", basePath)

	var base rosterTraitsBaseline
	require.NoError(t, json.Unmarshal(raw, &base))

	// Check every playable officer from the baseline for dropped traits.
	var missing []string
	var changed []string
	for id, oldLearn := range base.Officers {
		newLearn, exists := cur[id]
		if !exists {
			continue
		}
		if !slices.Equal(oldLearn, newLearn) {
			changed = append(changed, id)
		}
		for _, oldTrait := range oldLearn {
			if slices.Contains(newLearn, oldTrait) {
				continue
			}
			// Trait was removed from officer's Learn list: verify global Removed or a newer Revision covers it.
			if _, globallyRemoved := d.Migration.Removed[oldTrait]; globallyRemoved {
				continue
			}
			covered := false
			oldGroup := d.TraitGroup(oldTrait)
			for _, rev := range d.Migration.Revisions {
				if rev.Rev <= base.DataRev {
					continue
				}
				for _, rem := range rev.OfficerRemoved[id] {
					if rem == oldTrait || d.TraitGroup(rem) == oldGroup {
						covered = true
						break
					}
				}
				if covered {
					break
				}
			}
			if !covered {
				missing = append(missing, id+":"+oldTrait)
			}
		}
	}
	for id := range cur {
		if _, existed := base.Officers[id]; !existed {
			changed = append(changed, id)
		}
	}
	slices.Sort(missing)
	slices.Sort(changed)

	if len(missing) > 0 {
		t.Fatalf(
			"playable officer trait(s) dropped since DataRev %d without a newer Revision in assets/data/migration.json: %v\n"+
				"Add Rev %d with OfficerRemoved covering these traits, then run:\n"+
				"  go test ./internal/content -run TestRosterTraitChangesRecordedInMigration -update-roster-baseline",
			base.DataRev, missing, latestRev+1,
		)
	}

	if len(changed) > 0 || base.DataRev != latestRev {
		if *updateRosterBaseline {
			writeRosterBaseline(t, basePath, rosterTraitsBaseline{DataRev: latestRev, Officers: cur})
			return
		}
		t.Fatalf(
			"roster trait baseline is out of date (baseline DataRev=%d, migration LatestRev=%d, changed officers=%v).\n"+
				"All dropped traits are covered in migration.json; refresh the baseline with:\n"+
				"  go test ./internal/content -run TestRosterTraitChangesRecordedInMigration -update-roster-baseline",
			base.DataRev, latestRev, changed,
		)
	}
}

func writeRosterBaseline(t *testing.T, path string, b rosterTraitsBaseline) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	data, err := json.MarshalIndent(b, "", " ")
	require.NoError(t, err)
	data = append(data, '\n')
	require.NoError(t, os.WriteFile(path, data, 0o644))
}
