package gui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"srpg/internal/scenes"
)

// TestSceneMusicStep checks that a step changes the theme for the rest of its scene, "-" silences it, and the scene
// opened again plays its own.
func TestSceneMusicStep(t *testing.T) {
	d, err := NewDemo("../..", DemoOptions{Name: "scenenode", Stage: "c26-start"})
	require.NoError(t, err)
	g := d.g
	def, _ := g.scenes.For(g.demoNode)
	require.NotNil(t, def)
	g.openScene(def)
	own := g.musicFor()
	for _, c := range []struct{ step, want string }{{"sad-melody", "sad-melody"}, {"-", ""}, {"suno-last-stand", "suno-last-stand"}} {
		g.startStep(scenes.Step{Music: c.step})
		assert.Equal(t, c.want, g.musicFor())
	}
	g.openScene(def)
	assert.Equal(t, own, g.musicFor())
}
