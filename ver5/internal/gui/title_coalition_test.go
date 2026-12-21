package gui

import (
	"testing"

	"github.com/stretchr/testify/require"
	"srpg/internal/session"
)

func TestTitleCoalition(t *testing.T) {
	d, err := NewDemo("../..", DemoOptions{Name: "title", Node: "c05-reunion"})
	require.NoError(t, err)
	g := d.g
	require.Equal(t, titleDefault, g.titleProgress())
	d.node = "c05-battle"
	require.NoError(t, seedTitleProgress(d))
	const dt = 1.0 / 60
	g.speed = 8
	g.advance(dt)
	require.Equal(t, titleCoalition, g.reel.mode)
	require.True(t, g.reelPlaying())
	require.Equal(t, 1.0, g.speedRate())
	live := g.reel.coalition
	require.NotNil(t, live)
	require.NotEmpty(t, live.back)
	require.NotEmpty(t, live.front)
	for range titleCoalitionFrames {
		g.advance(dt)
	}
	require.InDelta(t, 0, g.reel.t, 1e-6)
	require.Same(t, live, g.reel.coalition)
	g.request(session.Request{Op: "new", Seed: 1})
	g.advance(dt)
	require.Nil(t, g.reel.coalition)
	require.False(t, g.reelPlaying())
	require.Equal(t, 8.0, g.speedRate())
	g.request(session.Request{Op: "title", Discard: true})
	g.advance(dt)
	require.Equal(t, titleCoalition, g.reel.mode)
	require.True(t, g.reelPlaying())
	require.NotNil(t, g.reel.coalition)
}

func TestTitleXuzhou(t *testing.T) {
	d, err := NewDemo("../..", DemoOptions{Name: "title", Node: "c11-battle"})
	require.NoError(t, err)
	g := d.g
	require.Equal(t, titleCoalition, g.titleProgress())
	d.node = "c12-start"
	require.NoError(t, seedTitleProgress(d))
	g.speed = 8
	g.advance(1.0 / 60)
	require.Equal(t, titleXuzhou, g.reel.mode)
	require.NotNil(t, g.reel.xuzhou)
	require.NotNil(t, g.reel.xuzhou.field)
	require.Equal(t, 1.0, g.speedRate())
	for range titleXuzhouFrames {
		g.advance(1.0 / 60)
	}
	require.InDelta(t, 0, g.reel.t, 1e-6)
	d.node = "c27-start"
	require.NoError(t, seedTitleProgress(d))
	require.Equal(t, titleLongzhong, g.titleProgress())
}

func TestTitleBaimen(t *testing.T) {
	d, err := NewDemo("../..", DemoOptions{Name: "title", Node: "c15-battle"})
	require.NoError(t, err)
	g := d.g
	require.Equal(t, titleXuzhou, g.titleProgress())
	d.node = "c16-flood"
	require.NoError(t, seedTitleProgress(d))
	g.speed = 8
	const dt = 1.0 / 60
	g.advance(dt)
	require.Equal(t, titleBaimen, g.reel.mode)
	require.NotNil(t, g.reel.baimen)
	require.NotNil(t, g.reel.baimen.field)
	require.NotNil(t, g.reel.baimen.lubuStill.Image)
	require.Equal(t, 1.0, g.speedRate())
	for range titleBaimenFrames {
		g.advance(dt)
	}
	require.InDelta(t, 0, g.reel.t, 1e-6)
}

func TestTitleLongzhong(t *testing.T) {
	d, err := NewDemo("../..", DemoOptions{Name: "title", Node: "c23-battle"})
	require.NoError(t, err)
	g := d.g
	require.Equal(t, titleGuandu, g.titleProgress())
	d.node = "c24-start"
	require.NoError(t, seedTitleProgress(d))
	g.speed = 8
	const dt = 1.0 / 60
	g.advance(dt)
	require.Equal(t, titleLongzhong, g.reel.mode)
	require.NotNil(t, g.scene)
	require.NotNil(t, g.scene.actors["유비"])
	require.Equal(t, "NE", g.scene.actors["유비"].dir)
	require.Equal(t, 1.0, g.speedRate())
	for range titleLongzhongFrames {
		g.advance(dt)
	}
	require.InDelta(t, 0, g.reel.t, 1e-6)
	require.Equal(t, 8, g.speed)
	for _, node := range []string{"c25v-battle", "c26-battle"} {
		d.node = node
		require.NoError(t, seedTitleProgress(d))
		require.Equal(t, titleLongzhong, g.titleProgress())
	}
	d.node = "c26v-start"
	require.NoError(t, seedTitleProgress(d))
	require.Equal(t, titleLongzhong, g.titleProgress())
}
