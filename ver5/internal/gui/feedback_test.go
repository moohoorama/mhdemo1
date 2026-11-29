package gui

import (
	"encoding/json"
	"image"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"srpg/internal/core"
	"srpg/internal/session"
)

// TestFeedbackRecordsAndSaves walks a little in the first town, clicks the map, presses a key and talks to someone,
// then keeps a comment: the bundle holds the comment, the stretch of play with the state it began in, the click with
// its map cell and small tile, the keys, the request, the state now and where the game stood.
func TestFeedbackRecordsAndSaves(t *testing.T) {
	d, err := NewDemo("../..", DemoOptions{Name: "mapfx"})
	require.NoError(t, err)
	g := d.g
	require.True(t, g.send(session.Request{Op: "jump", Seed: 1, Node: "c01-walk"}).OK)
	g.layOutExplore(g.S.View())
	g.fb = feedback{dir: t.TempDir()}

	g.fbRecord(fbInput{click: &image.Point{uiW / 2, uiH / 2}, keys: []ebiten.Key{ebiten.KeyR}})
	g.request(session.Request{Op: "command", Command: core.Command{Kind: "talk", Target: "백성"}})
	g.openFeedback()
	g.fb.entry = newTextEntry("장비가 주점에 안 가요", true)
	dir, err := g.writeFeedback(time.Date(2026, 11, 28, 18, 0, 0, 0, time.Local))
	require.NoError(t, err)

	for _, f := range []string{"comment.txt", "record.json", "now.json", "meta.json"} {
		assert.FileExists(t, filepath.Join(dir, f))
	}
	b, err := os.ReadFile(filepath.Join(dir, "comment.txt"))
	require.NoError(t, err)
	assert.Equal(t, "장비가 주점에 안 가요\n", string(b))

	var segs []fbSegment
	b, err = os.ReadFile(filepath.Join(dir, "record.json"))
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(b, &segs))
	require.NotEmpty(t, segs)
	last := segs[len(segs)-1]
	require.NotNil(t, last.State, "the stretch keeps the state it began in")
	assert.Contains(t, last.Place.Node, "c01-")
	kinds := map[string]fbEvent{}
	for _, e := range last.Events {
		kinds[e.Kind] = e
	}
	require.Contains(t, kinds, "click")
	assert.NotNil(t, kinds["click"].Cell, "a click on the map notes its cell")
	assert.NotNil(t, kinds["click"].Tile, "and its small tile")
	assert.Equal(t, []string{"R"}, kinds["keys"].Keys)
	require.Contains(t, kinds, "request")
	assert.Equal(t, "talk", kinds["request"].Request.Command.Kind)
}
