package content

import (
	"fmt"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A deprecated trait stays in the data only so old saves keep working: nothing gives it, and random mode never
// draws it.
func TestDeprecatedTraitsAreOutOfUse(t *testing.T) {
	d, err := Load("../../assets/data")
	require.NoError(t, err)
	require.True(t, d.Traits["deadly"].Deprecated)
	has := func(ids []string) bool {
		return slices.ContainsFunc(ids, func(id string) bool { return d.Traits[id].Deprecated })
	}
	given := func(t *testing.T, d *Data) {
		for id, c := range d.Characters {
			assert.False(t, has(c.Traits) || has(c.Learn), "officer %s", id)
		}
		for id, e := range d.Equipment {
			assert.False(t, has(e.Traits), "equipment %s", id)
		}
	}
	t.Run("base data", func(t *testing.T) {
		given(t, d)
		for id, c := range d.Classes {
			assert.False(t, has(c.Pool) || has([]string{c.Free}), "class %s", id)
		}
		for id, s := range d.Shops {
			for _, item := range s.Items {
				assert.False(t, has([]string{d.Items[item].Trait}), "shop %s sells %s", id, item)
			}
		}
	})
	t.Run("random mode", func(t *testing.T) {
		for i := range 100 {
			rd := d.ForRandom(RandomOptions{Seed: fmt.Sprintf("deprecated-%d", i), Enemies: true})
			given(t, rd)
			for id, it := range rd.Items {
				assert.False(t, has([]string{it.Trait}), "seed %d manual %s", i, id)
			}
		}
	})
}
