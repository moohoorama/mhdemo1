package gui

import (
	"strings"
	"testing"

	"srpg/internal/content"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/require"
)

func TestTitleGuanduScene(t *testing.T) {
	d, err := NewDemo("../..", DemoOptions{Name: "titleguandu"})
	require.NoError(t, err)
	g := d.g
	require.NotNil(t, g.field.Map.SceneMap)
	require.NotEmpty(t, g.scene.actors)
	require.Len(t, g.assets.ensureProjectiles()["stone"].Frames, 4)
	reserves := map[string]int{}
	for name, a := range g.scene.def.Cast {
		if strings.HasPrefix(name, "reserve#") {
			require.Equal(t, "SW", a.Face)
			require.Equal(t, "yuan", a.Faction)
			reserves[a.Sprite]++
		}
	}
	for _, unit := range []string{"archer", "cavalry", "heavy_cavalry", "heavy_infantry"} {
		require.Positive(t, reserves[unit])
	}
	dst := ebiten.NewImage(Width, Height)
	defer dst.Deallocate()

	// Repeated draws must not accumulate lights or duplicate the fixed defenses.
	for _, v := range g.scene.actors {
		require.False(t, v.frozenRest())
	}
	var items int
	var fires []nightFire
	for _, tick := range []int{0, 18, 90, 112, guanduFrames - 1, guanduFrames} {
		d.frame = tick
		d.overlay(dst)
		if tick == 0 {
			items = len(g.field.nativeItems)
			fires = append(fires, g.field.night.fires...)
			require.NotZero(t, items)
			require.NotEmpty(t, fires)
		}
		require.Len(t, g.field.nativeItems, items)
		require.Equal(t, fires, g.field.night.fires)
		for name, actor := range g.scene.actors {
			require.Equal(t, g.scene.def.Cast[name].At, []float64{actor.u, actor.v})
		}
	}

	t.Run("individual releases", func(t *testing.T) {
		shot := guanduShot{archer: g.art("archer", "yuan", content.Look{}), Hills: [][2]int{{340, 163}, {608, 201}, {921, 313}}}
		shot.prepareMotion(g)
		shot.poses = make([]Sprite, len(shot.bows))
		periods := map[int]bool{}
		for name, idle := range shot.idles {
			require.Zero(t, guanduFrames%idle.period)
			periods[idle.period] = true
			a := g.scene.actors[name].art
			require.Equal(t, idle.seconds(0, a), idle.seconds(guanduFrames, a))
		}
		require.Greater(t, len(periods), 1)
		shots := 0
		last := -1
		maxGap := 0
		for tick := range guanduFrames {
			shot.archery(g, tick)
			launched := 0
			for _, arrow := range g.scene.arrows {
				require.True(t, arrow.fire && arrow.loosed)
				if arrow.t == 0 {
					launched++
				}
			}
			require.LessOrEqual(t, launched, 1)
			expected := 0
			for i, bow := range shot.bows {
				for _, release := range bow.releases {
					if tick == release.tick {
						expected++
						require.Equal(t, shot.archer.Frame("SW", "attack", 2).Bounds(), shot.poses[i].Image.Bounds())
					}
				}
			}
			require.Equal(t, expected, launched)
			if launched > 0 {
				shots++
				maxGap = max(maxGap, tick-last)
				last = tick
			}
		}
		require.GreaterOrEqual(t, shots, 45)
		t.Logf("%d shots, largest gap %d ticks, idle periods %v", shots, maxGap, periods)
	})
}

func TestGuanduFragments(t *testing.T) {
	var farthest, lowest float64
	var fading bool
	shapes := map[int]bool{}
	count := 0
	draw := func(x, y float64, shape, scale int, alpha float32) {
		count++
		shapes[shape] = true
		require.Contains(t, []int{1, 2}, scale)
		farthest = max(farthest, x)
		lowest = max(lowest, y)
		fading = fading || alpha < 1
	}
	gun := [4]int{305, 637, 0, 1}
	for tick := range 68 {
		guanduFragments(draw, gun, 608, 126, tick)
	}
	require.Greater(t, farthest, 650.)
	require.Greater(t, lowest, 180.)
	require.True(t, fading)
	require.Len(t, shapes, 4)
	count = 0
	guanduFragments(draw, gun, 608, 126, 68)
	require.Zero(t, count)
}
