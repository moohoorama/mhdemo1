package storage

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"srpg/internal/core"
)

// oldSave writes a slot the way saves were written before histories: plain JSON, format 1.
func oldSave(t *testing.T, dir, slot string, state core.State, sequence uint64) {
	b, err := json.Marshal(state)
	require.NoError(t, err)
	v, err := json.Marshal(map[string]any{"sequence": sequence, "format": 1, "checksum": fmt.Sprintf("%x", sha256.Sum256(b)), "state": json.RawMessage(b)})
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "slot-"+slot+".json"), v, 0o600))
}

func TestMigrate(t *testing.T) {
	t.Run("old saves are written again compressed and kept", func(t *testing.T) {
		s := Store{Dir: t.TempDir()}
		oldSave(t, s.Dir, "1", core.State{Revision: 7, Node: "a"}, 0)
		oldSave(t, s.Dir, "auto-battle2", core.State{Phase: "battle", Revision: 9}, 4)
		require.NoError(t, s.Migrate())
		for slot, rev := range map[string]uint64{"1": 7, "auto-battle2": 9} {
			assert.FileExists(t, filepath.Join(s.Dir, "save-"+slot+".json.gz"))
			assert.FileExists(t, filepath.Join(s.Dir, "slot-"+slot+".json"), "the old file stays for an older build")
			st, h, err := s.LoadGame(slot)
			require.NoError(t, err)
			assert.Equal(t, rev, st.Revision)
			assert.Nil(t, h, "an old save has no history")
		}
		v, err := s.envelope("auto-battle2")
		require.NoError(t, err)
		assert.Equal(t, uint64(4), v.Sequence, "the autosave rotation goes on where it was")
	})
	t.Run("a broken old save is left as it is and the others move", func(t *testing.T) {
		s := Store{Dir: t.TempDir()}
		oldSave(t, s.Dir, "1", core.State{Revision: 7}, 0)
		require.NoError(t, os.WriteFile(filepath.Join(s.Dir, "slot-2.json"), []byte("broken"), 0o600))
		assert.ErrorContains(t, s.Migrate(), "2:")
		assert.FileExists(t, filepath.Join(s.Dir, "save-1.json.gz"))
		assert.NoFileExists(t, filepath.Join(s.Dir, "save-2.json.gz"))
		assert.FileExists(t, filepath.Join(s.Dir, "slot-2.json"))
	})
	t.Run("a slot with a new save is not moved again", func(t *testing.T) {
		s := Store{Dir: t.TempDir()}
		oldSave(t, s.Dir, "1", core.State{Revision: 7}, 0)
		require.NoError(t, s.Save("1", core.State{Revision: 8}, &core.History{Seed: 3}, true))
		require.NoError(t, s.Migrate())
		st, h, err := s.LoadGame("1")
		require.NoError(t, err)
		assert.Equal(t, uint64(8), st.Revision)
		require.NotNil(t, h)
		assert.Equal(t, uint64(3), h.Seed)
	})
	t.Run("an old save not yet moved still loads", func(t *testing.T) {
		s := Store{Dir: t.TempDir()}
		oldSave(t, s.Dir, "1", core.State{Revision: 7}, 0)
		assert.True(t, s.Exists("1"))
		st, err := s.Load("1")
		require.NoError(t, err)
		assert.Equal(t, uint64(7), st.Revision)
	})
}
