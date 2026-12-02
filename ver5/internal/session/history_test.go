package session

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"srpg/internal/core"
)

// replayed is the state a history plays back to.
func replayed(t *testing.T, s *Session, h *core.History) string {
	t.Helper()
	require.NotNil(t, h)
	e, err := core.NewFromHistory(s.Data, *h)
	require.NoError(t, err)
	for i, op := range h.Ops {
		_, err := e.Do(op)
		require.NoError(t, err, "op %d %+v", i, op)
	}
	b, _ := json.Marshal(e.Snapshot())
	return string(b)
}

func TestSavesKeepTheWholeGame(t *testing.T) {
	s := autosaveBattle(t)
	request(t, s, Request{Op: "command", Command: core.Command{Kind: "wait", Actor: "hero"}})
	request(t, s, Request{Op: "save", Slot: "1"})
	assert.Equal(t, snapshot(s), replayed(t, s, s.Engine.History()), "the history plays back to the game")

	again, err := New(s.Data, s.Store.Dir)
	require.NoError(t, err)
	request(t, again, Request{Op: "load", Slot: "1"})
	request(t, again, Request{Op: "command", Command: core.Command{Kind: "wait", Actor: "archer1"}})
	h := again.Engine.History()
	require.NotNil(t, h)
	assert.Equal(t, uint64(3), h.Seed, "a loaded game keeps the history from its new game")
	assert.Nil(t, h.Start)
	assert.Equal(t, snapshot(again), replayed(t, again, h), "and goes on adding to it")

	st, auto, err := again.Store.LoadGame("auto-battle1")
	require.NoError(t, err)
	want, _ := json.Marshal(st)
	assert.Equal(t, string(want), replayed(t, again, auto), "an autosave's history ends where its state is")
}
