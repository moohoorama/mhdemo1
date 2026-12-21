package gui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/require"
	"srpg/internal/session"
)

func TestTitleXiangyangProgress(t *testing.T) {
	d, err := NewDemo("../..", DemoOptions{Name: "title", Node: "c27v-travel-walk"})
	require.NoError(t, err)
	g := d.g
	require.Equal(t, titleLongzhong, g.titleProgress())
	d.node = "c27v-battle"
	path := filepath.Join(g.S.Store.Dir, "chronicle", d.node+".json")
	require.NoError(t, os.WriteFile(path, []byte("{"), 0600))
	require.Equal(t, titleLongzhong, g.titleProgress())
	require.NoError(t, seedTitleProgress(d))
	require.Equal(t, titleXiangyang, g.titleProgress())
	g.reel.reel.Loop = ""
	require.Equal(t, titleDefault, g.titleProgress())
	g.reel.reel.Loop = "oath"
	g.speed = 8
	const dt = 1.0 / 60
	g.advance(dt)
	require.Equal(t, titleXiangyang, g.reel.mode)
	require.Same(t, g.scene, g.reel.scene)
	require.Equal(t, 1., g.speedRate())
	shot := g.reel.xiangyang
	require.NotNil(t, shot)
	dst := ebiten.NewImage(Width, Height)
	defer dst.Deallocate()
	clock, ui := g.clockMS, g.uiSeconds
	g.drawTitleReel(dst)
	require.Equal(t, clock, g.clockMS)
	require.Equal(t, ui, g.uiSeconds)
	for range xiangyangFrames {
		g.advance(dt)
	}
	require.InDelta(t, 0, g.reel.t, 1e-8)
	require.Same(t, shot, g.reel.xiangyang)
	g.request(session.Request{Op: "new", Seed: 1})
	g.advance(dt)
	require.Nil(t, g.reel.xiangyang)
	require.False(t, g.reelPlaying())
	require.Equal(t, 8., g.speedRate())
	g.request(session.Request{Op: "title", Discard: true})
	g.advance(dt)
	require.Equal(t, titleXiangyang, g.reel.mode)
	require.NotSame(t, shot, g.reel.xiangyang)
}
