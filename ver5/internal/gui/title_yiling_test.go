package gui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/require"
	"srpg/internal/session"
)

func TestTitleYilingProgress(t *testing.T) {
	d, err := NewDemo("../..", DemoOptions{Name: "title", Node: "c38v-moling"})
	require.NoError(t, err)
	g := d.g
	require.Equal(t, titleXiangyang, g.titleProgress())
	d.node = "c40r-chengdu"
	require.NoError(t, seedTitleProgress(d))
	require.Equal(t, titleFlood, g.titleProgress())
	d.node = "c40r-battle"
	path := filepath.Join(g.S.Store.Dir, "chronicle", d.node+".json")
	require.NoError(t, os.WriteFile(path, []byte("{"), 0600))
	require.Equal(t, titleFlood, g.titleProgress())
	require.NoError(t, seedTitleProgress(d))
	require.Equal(t, titleYiling, g.titleProgress())
	g.speed = 8
	const dt = 1.0 / 60
	g.advance(dt)
	require.Equal(t, titleYiling, g.reel.mode)
	require.Same(t, g.scene, g.reel.scene)
	require.Equal(t, 1., g.speedRate())
	shot := g.reel.yiling
	require.NotNil(t, shot)
	dst := ebiten.NewImage(Width, Height)
	defer dst.Deallocate()
	clock, ui := g.clockMS, g.uiSeconds
	g.drawTitleReel(dst)
	require.Equal(t, clock, g.clockMS)
	require.Equal(t, ui, g.uiSeconds)
	g.reel.t = float64(yilingFrames-1) / 60
	g.advance(dt)
	require.InDelta(t, 0, g.reel.t, 1e-8)
	require.Same(t, shot, g.reel.yiling)
	g.request(session.Request{Op: "new", Seed: 1})
	g.advance(dt)
	require.Nil(t, g.reel.yiling)
	require.False(t, g.reelPlaying())
	require.Equal(t, 8., g.speedRate())
	g.request(session.Request{Op: "title", Discard: true})
	g.advance(dt)
	require.Equal(t, titleYiling, g.reel.mode)
	require.NotSame(t, shot, g.reel.yiling)
}
