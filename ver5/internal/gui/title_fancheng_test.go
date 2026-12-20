package gui

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTitleFancheng(t *testing.T) {
	d, err := NewDemo("../..", DemoOptions{Name: "title", Node: "c37r-battle"})
	require.NoError(t, err)
	g := d.g
	require.Equal(t, titleLongzhong, g.titleProgress())
	d.node = "c38v-moling"
	require.NoError(t, seedTitleProgress(d))
	require.Equal(t, titleLongzhong, g.titleProgress())
	d.node = "c38r-maicheng"
	require.NoError(t, seedTitleProgress(d))
	g.speed = 8
	g.advance(1.0 / 60)
	require.Equal(t, titleFlood, g.reel.mode)
	require.Equal(t, "NE", g.scene.actors["captain"].dir)
	require.NotNil(t, g.assets.Lib.Art("title_stern", nil))
	require.Equal(t, 1.0, g.speedRate())
	stage := g.scene
	g.advance(1.0 / 60)
	before := g.reel.t
	for range titleFloodFrames {
		g.advance(1.0 / 60)
	}
	require.InDelta(t, before, g.reel.t, 1e-6)
	require.Same(t, stage, g.scene)
	require.Equal(t, 8, g.speed)
}
