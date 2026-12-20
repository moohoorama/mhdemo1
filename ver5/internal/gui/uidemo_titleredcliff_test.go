package gui

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/require"
)

func TestTitleRedCliffScene(t *testing.T) {
	d, err := NewDemo("../..", DemoOptions{Name: "titleredcliff"})
	require.NoError(t, err)
	g := d.g
	require.NotNil(t, g.field.Map.SceneMap)
	require.NotEmpty(t, g.scene.actors)
	for _, v := range g.scene.actors {
		require.Contains(t, []string{"prone_1", "prone_4"}, v.art.ID)
		require.False(t, v.gone)
	}
	var looks []string
	for _, look := range g.field.looks {
		looks = append(looks, look)
	}
	require.Contains(t, looks, "flame")
	require.Contains(t, looks, "ember")
	dst := ebiten.NewImage(Width, Height)
	defer dst.Deallocate()
	positions := func(frame int) [][2]float64 {
		d.frame = frame
		d.overlay(dst)
		var points [][2]float64
		for _, e := range g.scene.effects {
			points = append(points, [2]float64{e.u, e.v})
		}
		return points
	}
	first := positions(0)
	require.NotEmpty(t, first)
	require.NotEqual(t, first, positions(redCliffFrames/4))
	require.Equal(t, first, positions(redCliffFrames))
	for k, v := range g.scene.actors {
		require.Equal(t, g.scene.def.Cast[k].At, []float64{v.u, v.v})
	}
}
