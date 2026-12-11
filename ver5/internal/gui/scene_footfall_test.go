package gui

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"srpg/internal/core"
	"srpg/internal/scenes"
	"srpg/internal/session"
)

// TestSceneFootfallNotSilencedByStaleExplore verifies that stale g.explore.people entries
// left behind after leaving explore mode do not silence footsteps or hoofbeats in a story scene.
func TestSceneFootfallNotSilencedByStaleExplore(t *testing.T) {
	trace, err := os.CreateTemp(t.TempDir(), "sfx")
	require.NoError(t, err)
	prev := sfxTrace
	sfxTrace = trace
	t.Cleanup(func() { sfxTrace = prev; trace.Close() })

	g := &Game{
		S: &session.Session{},
		scene: &scene{
			def:    &scenes.Scene{ID: "c13-farewell"},
			patrol: map[string]*patrol{},
			stride: map[string]float64{},
		},
		explore: &exploreWalk{
			people: map[string]string{"조운": "조운"},
		},
	}
	v := &unitVis{id: "조운", u: 9, v: 1, mounted: true}
	g.sceneFootfall("조운", v, [2]float64{10, 1})

	b, err := os.ReadFile(trace.Name())
	require.NoError(t, err)
	assert.Contains(t, string(b), "hoof", "hoofbeat must sound when not exploring even if g.explore still lists the actor")
}

// TestCh13FarewellHoofbeatsAfterExplore verifies that an actor who stood in a preceding explore area
// (like 조운 in explore13_farewell) still sounds hoofbeats when riding off in the story scene that follows.
func TestCh13FarewellHoofbeatsAfterExplore(t *testing.T) {
	d, err := NewDemo("../..", DemoOptions{Name: "explore", Stage: "start:c13-wait-zhaoyun"})
	require.NoError(t, err)
	g := d.g
	t.Cleanup(g.Close)
	g.ensureExplore(g.S.View())

	require.NotNil(t, g.explore)
	require.NotEmpty(t, g.explore.people["조운"], "조운 is an NPC in explore13_farewell")

	trace, err := os.CreateTemp(t.TempDir(), "sfx")
	require.NoError(t, err)
	prev := sfxTrace
	sfxTrace = trace
	t.Cleanup(func() { sfxTrace = prev; trace.Close() })

	s := g.S.Engine.Snapshot()
	s.Node = "c13-f01b"
	s.Explore = ""
	g.S.Engine, err = core.Restore(g.S.Data, s)
	require.NoError(t, err)

	require.True(t, g.enterScene(g.S.View()))
	assert.Nil(t, g.explore, "entering a story scene clears the previous explore state")

	lines := g.nodeLines(g.S.View().Dialogue)
	g.startLine(len(lines))
	for i := 0; i < 300 && !g.scene.actors["조운"].gone; i++ {
		g.ticks++
		g.updateScene(1.0 / 60)
	}
	require.True(t, g.scene.actors["조운"].gone, "조운 rides off stage during c13-f01b exit beats")

	b, err := os.ReadFile(trace.Name())
	require.NoError(t, err)
	hoofs := strings.Count(string(b), " hoof")
	assert.GreaterOrEqual(t, hoofs, 5, "expected hoofbeat cues as 조운 rides away, trace:\n%s", string(b))
}
