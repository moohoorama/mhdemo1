package gui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"srpg/internal/scenes"
)

// A step's Map lays another map under the scene: the cast, the light and the weather stay, and the scene is not
// opened again for its next node.
func TestStepMapKeepsTheSceneGoing(t *testing.T) {
	d, err := NewDemo("../..", DemoOptions{Name: "mapfx"})
	require.NoError(t, err)
	g := d.g
	def, _ := g.scenes.For("c26-bridge")
	require.NotNil(t, def)
	g.openScene(def)
	who := g.scene.actors["장비"]
	require.NotNil(t, who)
	g.stageStep(scenes.Step{Map: "S_changban_broken"})
	assert.Equal(t, "S_changban_broken", g.field.Map.ID)
	assert.Equal(t, g.field.Map.ID, g.scene.mapID)
	assert.Same(t, who, g.scene.actors["장비"])
	assert.True(t, g.field.night.storm)
	assert.Equal(t, "rain", g.field.weather.kind)
}
