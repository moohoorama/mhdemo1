package gui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/require"
	"srpg/internal/session"
)

func TestTitleJiamengProgress(t *testing.T) {
	d, err := NewDemo("../..", DemoOptions{Name: "title", Node: "c33r-start"})
	require.NoError(t, err)
	g := d.g
	require.Equal(t, titleRedCliff, g.titleProgress())
	path := filepath.Join(g.S.Store.Dir, "chronicle", "c37r-battle.json")
	require.NoError(t, os.WriteFile(path, []byte("{"), 0600))
	require.Equal(t, titleRedCliff, g.titleProgress())
	d.node = "c33r-battle"
	require.NoError(t, seedTitleProgress(d))
	require.Equal(t, titleJiameng, g.titleProgress())
	g.speed = 8
	const dt = 1.0 / 60
	g.advance(dt)
	require.Equal(t, titleJiameng, g.reel.mode)
	require.NotNil(t, g.reel.jiameng)
	require.Same(t, g.reel.scene, g.scene)
	require.Equal(t, 1.0, g.speedRate())
	shot := g.reel.jiameng
	dst := ebiten.NewImage(Width, Height)
	defer dst.Deallocate()
	start, clock := g.reel.t, g.clockMS
	g.drawTitleReel(dst)
	require.Equal(t, clock, g.clockMS)
	for range jiamengFrames {
		g.advance(dt)
	}
	require.InDelta(t, start, g.reel.t, 1e-6)
	require.Same(t, shot, g.reel.jiameng)
	g.request(session.Request{Op: "new", Seed: 1})
	g.advance(dt)
	require.Nil(t, g.reel.jiameng)
	require.False(t, g.reelPlaying())
	require.Equal(t, 8.0, g.speedRate())
	g.request(session.Request{Op: "title", Discard: true})
	g.advance(dt)
	require.Equal(t, titleJiameng, g.reel.mode)
	require.NotSame(t, shot, g.reel.jiameng)
}
