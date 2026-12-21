package gui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/require"
	"srpg/internal/session"
)

func TestTitleRedCliffProgress(t *testing.T) {
	d, err := NewDemo("../..", DemoOptions{Name: "title", Node: "c27-redcliff-battle"})
	require.NoError(t, err)
	g := d.g
	require.Equal(t, titleLongzhong, g.titleProgress())
	d.node = "c38v-moling"
	require.NoError(t, seedTitleProgress(d))
	path := filepath.Join(g.S.Store.Dir, "chronicle", "c37r-battle.json")
	require.NoError(t, os.WriteFile(path, []byte("{"), 0600))
	require.Equal(t, titleXiangyang, g.titleProgress())

	d.node = "c27-summary"
	require.NoError(t, seedTitleProgress(d))
	const dt = 1.0 / 60
	g.speed = 8
	g.advance(dt)
	require.Equal(t, titleRedCliff, g.reel.mode)
	require.Same(t, g.reel.scene, g.scene)
	require.Equal(t, 1.0, g.speedRate())
	shot := g.reel.redCliff
	require.NotNil(t, shot)
	require.Len(t, shot.Ships, 16)
	count := 0
	for _, ship := range shot.Ships {
		if f := ship.Fallen; f != nil {
			require.NotNil(t, f.body.Image)
			require.Contains(t, []string{"prone_1", "prone_4"}, f.Sprite)
			require.Equal(t, "wei", f.Faction)
			count++
		}
	}
	require.Equal(t, 5, count)
	dst := ebiten.NewImage(Width, Height)
	defer dst.Deallocate()
	g.advance(dt)
	start, clock := g.reel.t, g.clockMS
	g.drawTitleReel(dst)
	require.Equal(t, clock, g.clockMS)
	require.NotEmpty(t, g.scene.effects)
	for range redCliffFrames {
		g.advance(dt)
	}
	require.InDelta(t, start, g.reel.t, 1e-6)
	require.Same(t, shot, g.reel.redCliff)
	g.request(session.Request{Op: "new", Seed: 1})
	g.advance(dt)
	require.Nil(t, g.reel.redCliff)
	require.False(t, g.reelPlaying())
	require.Equal(t, 8.0, g.speedRate())
	g.request(session.Request{Op: "title", Discard: true})
	g.advance(dt)
	require.Equal(t, titleRedCliff, g.reel.mode)
	require.NotSame(t, shot, g.reel.redCliff)
}
