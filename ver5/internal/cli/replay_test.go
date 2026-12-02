package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"srpg/internal/core"
	"srpg/internal/session"
)

func TestReplayASave(t *testing.T) {
	s := game(t)
	do := func(q session.Request) {
		r := s.Handle(q)
		require.True(t, r.OK, "%+v: %s", q, r.Error)
	}
	do(session.Request{Op: "new", Seed: 3})
	for _, c := range []core.Command{{Kind: "next"}, {Kind: "choose", Option: "go"}, {Kind: "start"}, {Kind: "place", Actor: "hero", X: 1, Y: 2}, {Kind: "place", Actor: "archer1", X: 1, Y: 3}, {Kind: "deployment_finish"}, {Kind: "wait", Actor: "hero"}} {
		rev := s.View().Revision
		do(session.Request{Op: "command", Command: c, Revision: &rev})
	}
	do(session.Request{Op: "save", Slot: "1"})
	path := filepath.Join(s.Store.Dir, "save-1.json.gz")
	var out bytes.Buffer
	require.NoError(t, ReplayTape(s.Data, path, "", ReplayOptions{Stage: "S1"}, &out))
	assert.Contains(t, out.String(), "== S1")
	assert.Contains(t, out.String(), "대기")

	b, err := json.Marshal(s.Engine.History())
	require.NoError(t, err)
	report := filepath.Join(t.TempDir(), "history.json")
	require.NoError(t, os.WriteFile(report, b, 0o644))
	out.Reset()
	require.NoError(t, ReplayTape(s.Data, report, "", ReplayOptions{Stage: "S1"}, &out), "a feedback report's history plays back too")
	assert.Contains(t, out.String(), "대기")
}
