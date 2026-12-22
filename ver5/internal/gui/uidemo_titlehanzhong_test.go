package gui

import (
	"image"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"srpg/internal/session"
)

func TestTitleHanzhong(t *testing.T) {
	d, err := NewDemo("../..", DemoOptions{Name: "titlehanzhong"})
	require.NoError(t, err)
	g := d.g
	require.NotNil(t, g.field.Map.SceneMap)
	src, _ := g.scenes.For("c34v-altar")
	require.NotNil(t, src)
	require.Len(t, g.scene.actors, len(src.Cast))

	t.Run("유비 already on the altar", func(t *testing.T) {
		king := g.scene.actors["유비"]
		require.NotNil(t, king)
		assert.Equal(t, [2]float64{16, 5}, [2]float64{king.u, king.v})
		assert.Equal(t, "SW", king.dir)
		for name, a := range src.Cast {
			if a.Pose == "" && name != "유비" {
				assert.Equal(t, a.At, []float64{g.scene.actors[name].u, g.scene.actors[name].v}, name)
			}
		}
	})

	t.Run("banners wave on this field only", func(t *testing.T) {
		for name := range hanzhongBanners {
			assert.Len(t, g.field.A.Anims[name].Frames, 16, name)
			_, shared := g.assets.Anims[name]
			assert.False(t, shared, name)
		}
		for name, strip := range g.field.A.Anims {
			if strip.MS > 0 {
				assert.Zero(t, hanzhongClockMS%(strip.MS*len(strip.Frames)), name)
			}
		}
	})

	dst := ebiten.NewImage(Width, Height)
	defer dst.Deallocate()
	type pose struct {
		anim, pose, dir string
		seconds, lift   float64
	}
	clock := g.clockMS
	sample := func(frame int) (map[string]pose, []int) {
		d.frame = frame
		dst.Clear()
		d.overlay(dst)
		require.Equal(t, clock, g.clockMS)
		out := map[string]pose{}
		for name, a := range g.scene.actors {
			out[name] = pose{a.anim, a.pose, a.dir, a.animT, a.lift}
		}
		var strips []int // the frame each looping strip on the map shows (flames, incense, banners, pines)
		for _, p := range g.field.scenePieces {
			if i, ok := g.field.animFrame(p.Name, p.Anchor); ok {
				strips = append(strips, i)
			}
		}
		return out, strips
	}
	start, first := sample(0)
	end, last := sample(hanzhongFrames)

	t.Run("the loop closes on its first frame", func(t *testing.T) {
		assert.Equal(t, start, end)
		require.NotEmpty(t, first)
		assert.Equal(t, first, last)
		_, before := sample(hanzhongFrames - 8)
		assert.NotEqual(t, first, before, "the strips stand still")
	})

	t.Run("the court rises, hails and bows again", func(t *testing.T) {
		def, err := hanzhongSceneDef(g.scenes, "c34v-altar")
		require.NoError(t, err)
		var court []string
		for name, a := range def.Cast {
			if a.Pose == "bow" {
				court = append(court, name)
			}
		}
		require.Greater(t, len(court), 100)
		bowed := func(frame int) (n int) {
			poses, _ := sample(frame)
			for _, name := range court {
				if poses[name].pose == "bow" {
					n++
				}
			}
			return n
		}
		assert.Equal(t, len(court), bowed(0))
		assert.Zero(t, bowed(hanzhongHail+hanzhongHailed/2))
		assert.Equal(t, len(court), bowed(hanzhongFrames-1))
		poses, _ := sample(hanzhongHail + 10)
		assert.Equal(t, "action", poses["장비"].anim)
		assert.Positive(t, poses["장비"].lift)
		assert.Equal(t, "action", poses["유비"].anim)
	})

	t.Run("the altar sits clear of the title menu", func(t *testing.T) {
		x, y := g.field.Center(16, 5)
		sx, sy := g.toScreen(x, y)
		assert.True(t, image.Pt(int(sx), int(sy)).In(image.Rect(400, 150, 860, 450)), "유비 at %.0f,%.0f", sx, sy)
	})
}

func TestTitleHanzhongProgress(t *testing.T) {
	d, err := NewDemo("../..", DemoOptions{Name: "title", Node: "c34v-battle"})
	require.NoError(t, err)
	g := d.g
	require.Equal(t, titleXiangyang, g.titleProgress(), "the enthronement after B34V is not seen yet")
	d.node = "c35v-wei"
	require.NoError(t, seedTitleProgress(d))
	require.Equal(t, titleHanzhong, g.titleProgress())

	g.speed = 8
	const dt = 1.0 / 60
	g.advance(dt)
	require.Equal(t, titleHanzhong, g.reel.mode)
	require.NotNil(t, g.reel.hanzhong)
	require.Same(t, g.scene, g.reel.scene)
	assert.Equal(t, 1., g.speedRate())
	dst := ebiten.NewImage(Width, Height)
	defer dst.Deallocate()
	clock := g.clockMS
	g.drawTitleReel(dst)
	assert.Equal(t, clock, g.clockMS)
	shot := g.reel.hanzhong
	for range hanzhongFrames {
		g.advance(dt)
	}
	assert.InDelta(t, 0, g.reel.t, 1e-8)
	assert.Same(t, shot, g.reel.hanzhong)

	g.request(session.Request{Op: "new", Seed: 1})
	g.advance(dt)
	assert.Nil(t, g.reel.hanzhong)
	assert.Equal(t, 8., g.speedRate())
}
