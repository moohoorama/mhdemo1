package gui

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"srpg/internal/scenes"
)

// TestSceneZoomGlide checks a story scene's camera drawing back and closing in: only a step with ZoomTime moves the
// zoom, it lands on the shot at a whole zoom when its time is up, and opening or skipping brings it there at once.
func TestSceneZoomGlide(t *testing.T) {
	d, err := NewDemo("../..", DemoOptions{Name: "mapfx"})
	require.NoError(t, err)
	g := d.g
	const dt = 1.0 / 60
	open := func(ambient ...scenes.Step) {
		g.openScene(&scenes.Scene{ID: "zoom", Map: "S_xiangyang_wall", Nodes: []string{"zoom"}, Ambient: ambient,
			Cast: map[string]scenes.Actor{"유비": {At: []float64{7, -12}, Face: "SW"}}})
		g.scene.fade = 0
	}
	atShot := func(t *testing.T) {
		x, y := g.sceneCam()
		assert.InDelta(t, x, g.camX, 1e-6)
		assert.InDelta(t, y, g.camY, 1e-6)
	}

	t.Run("a Zoom without a time is left alone", func(t *testing.T) {
		open()
		g.startStep(scenes.Step{Zoom: 1})
		assert.Nil(t, g.scene.glide)
		assert.EqualValues(t, sceneZoom, g.zoom)
	})
	t.Run("draws back over its time and stops at the shot", func(t *testing.T) {
		open(scenes.Step{CamAt: []float64{8, -7}})
		g.startStep(scenes.Step{CamAt: []float64{4, -15}, Zoom: 1, ZoomTime: 1})
		last := g.zoom
		for range 59 {
			g.updateScene(dt)
			assert.LessOrEqual(t, g.zoom, last)
			last = g.zoom
		}
		require.NotNil(t, g.scene.glide)
		for range 2 {
			g.updateScene(dt)
		}
		assert.Nil(t, g.scene.glide)
		assert.EqualValues(t, 1, g.zoom)
		atShot(t)
	})
	t.Run("a shot that moves on near the end does not throw the picture over", func(t *testing.T) {
		open(scenes.Step{CamAt: []float64{-4, -23}, Zoom: 1, ZoomTime: .1})
		g.startStep(scenes.Step{CamAt: []float64{1.5, -20}, Zoom: 2, ZoomTime: .9})
		px, py := g.field.Center(1, -20)
		x, y := g.toScreen(px, py)
		var dx, dy float64
		for i := range 90 {
			if i == 42 {
				g.startStep(scenes.Step{CamAt: []float64{0, -20}})
			}
			g.updateScene(dt)
			nx, ny := g.toScreen(px, py)
			if i > 0 {
				assert.Less(t, math.Hypot(nx-x-dx, ny-y-dy), 10.0, "frame %d", i)
			}
			x, y, dx, dy = nx, ny, nx-x, ny-y
		}
	})
	t.Run("a scene opens at its Ambient zoom", func(t *testing.T) {
		open(scenes.Step{CamAt: []float64{6, -11}, Zoom: 1, ZoomTime: .1})
		assert.EqualValues(t, 1, g.zoom)
		atShot(t)
	})
	t.Run("skipping lands at once", func(t *testing.T) {
		open()
		g.scene.groups, g.scene.gi, g.scene.begun = [][]scenes.Step{{{Zoom: 3, ZoomTime: 2}, {Wait: 2}}}, 0, false
		g.skipBeats()
		assert.Nil(t, g.scene.glide)
		assert.EqualValues(t, 3, g.zoom)
	})
	t.Run("the next scene is back at the usual zoom", func(t *testing.T) {
		open()
		assert.EqualValues(t, sceneZoom, g.zoom)
	})
}

// TestSceneBlowFlashesNearBy checks that a named officer's blow whitens and shakes the screen only when it lands in
// the shot at the usual zoom, not off the shot nor with the camera drawn back.
func TestSceneBlowFlashesNearBy(t *testing.T) {
	d, err := NewDemo("../..", DemoOptions{Name: "mapfx"})
	require.NoError(t, err)
	g := d.g
	for _, c := range []struct {
		name  string
		camAt []float64
		zoom  float64
		felt  bool
	}{
		{"in the shot", []float64{7, -14}, 2, true},
		{"off the shot", []float64{40, -14}, 2, false},
		{"from afar", []float64{7, -14}, 1, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			g.openScene(&scenes.Scene{ID: "blow", Map: "S_xiangyang_wall", Nodes: []string{"blow"},
				Ambient: []scenes.Step{{CamAt: c.camAt, Zoom: c.zoom, ZoomTime: .1}},
				Cast: map[string]scenes.Actor{"유비": {At: []float64{7, -14}, Face: "SW"},
					"병사#1": {At: []float64{7, -13}, Face: "NE", Sprite: "guards", Faction: "jing"}}})
			g.scene.fade = 0
			g.startStep(scenes.Step{Actor: "유비", Strike: "병사#1", React: "hit"})
			flashed, shaken := false, false
			for range 90 {
				g.updateScene(1.0 / 60)
				flashed, shaken = flashed || g.sceneFlash() > 0, shaken || g.scene.shake > 0
			}
			assert.Equal(t, c.felt, flashed)
			assert.Equal(t, c.felt, shaken)
		})
	}
}
