package gui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/require"
	"srpg/internal/session"
)

func TestTitleGuanduProgress(t *testing.T) {
	d, err := NewDemo("../..", DemoOptions{Name: "title", Node: "c18-battle"})
	require.NoError(t, err)
	g := d.g
	require.Equal(t, titleBaimen, g.titleProgress())
	path := filepath.Join(g.S.Store.Dir, "chronicle", "c23-battle.json")
	require.NoError(t, os.WriteFile(path, []byte("{"), 0600))
	require.Equal(t, titleBaimen, g.titleProgress())
	d.node = "c19-ye"
	require.NoError(t, seedTitleProgress(d))
	require.Equal(t, titleGuandu, g.titleProgress())
	g.speed = 8
	const dt = 1.0 / 60
	g.advance(dt)
	require.Equal(t, titleGuandu, g.reel.mode)
	require.NotNil(t, g.reel.guandu)
	require.Same(t, g.reel.scene, g.scene)
	require.Equal(t, 1.0, g.speedRate())
	shot := g.reel.guandu
	dst := ebiten.NewImage(Width, Height)
	defer dst.Deallocate()
	start, clock := g.reel.t, g.clockMS
	g.drawTitleReel(dst)
	require.Equal(t, clock, g.clockMS)
	for range guanduFrames {
		g.advance(dt)
	}
	require.InDelta(t, start, g.reel.t, 1e-6)
	require.Same(t, shot, g.reel.guandu)
	g.request(session.Request{Op: "new", Seed: 1})
	g.advance(dt)
	require.Nil(t, g.reel.guandu)
	require.False(t, g.reelPlaying())
	require.Equal(t, 8.0, g.speedRate())
	g.request(session.Request{Op: "title", Discard: true})
	g.advance(dt)
	require.Equal(t, titleGuandu, g.reel.mode)
	require.NotSame(t, shot, g.reel.guandu)
}
