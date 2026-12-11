package gui

import (
	"image"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"srpg/internal/scenes"
	"srpg/internal/session"
)

func TestFitOrientation(t *testing.T) {
	g := &Game{S: &session.Session{}}
	g.S.Settings.UIScale = 130
	t.Cleanup(func() {
		SetSafeArea(0, 0, 0, 0)
		g.fit(Width, Height)
	})
	SetSafeArea(0, 0, 0, 0)

	g.fit(2400, 1080)
	landBase, landPx, landW, landH := worldPx, uiPx, uiW, uiH
	assert.False(t, portrait)
	assert.Equal(t, image.Rect(0, 0, uiW, uiH), safe)

	g.fit(1080, 2400)
	assert.True(t, portrait)
	assert.InDelta(t, landBase, worldPx, 1e-9, "the same phone has one base either way")
	assert.InDelta(t, landPx, uiPx, 1e-9)
	assert.Equal(t, landH, uiW)
	assert.Equal(t, landW, uiH)

	g.fit(1280, 850)
	assert.False(t, portrait)
	assert.InDelta(t, 1.0, worldPx, 1e-9, "the desktop base is unchanged")
}

func TestFitSafeArea(t *testing.T) {
	g := &Game{S: &session.Session{}}
	g.S.Settings.UIScale = 100
	t.Cleanup(func() {
		SetSafeArea(0, 0, 0, 0)
		g.fit(Width, Height)
	})

	SetSafeArea(0, 84, 0, 0) // uiPx is 1.27*1: 84 device px round up to 67 UI px
	g.fit(2400, 1080)
	assert.Equal(t, 67, safe.Min.Y)
	assert.Equal(t, uiH, safe.Max.Y)
	assert.Equal(t, safe.Min.Y+10, hudTop())
	assert.Equal(t, safe.Min.Y+48, uiBounds(8).Min.Y)

	SetSafeArea(-5, 0, 0, 0)
	g.fit(2400, 1080)
	assert.Equal(t, image.Rect(0, 0, uiW, uiH), safe, "negative insets count as none")
}

func TestTallDialogueBox(t *testing.T) {
	g := &Game{S: &session.Session{}}
	g.S.Settings.UIScale = 130
	t.Cleanup(func() {
		SetSafeArea(0, 0, 0, 0)
		g.fit(Width, Height)
	})

	SetSafeArea(0, 84, 0, 60)
	g.fit(2400, 1080)
	land := dialogueBox()
	assert.False(t, land.tall)

	g.fit(1080, 2400)
	b := dialogueBox()
	require.True(t, b.tall)
	assert.GreaterOrEqual(t, b.left, float64(safe.Min.X)+30)
	assert.LessOrEqual(t, b.right, float64(safe.Max.X)-30)
	assert.LessOrEqual(t, b.top+b.h, float64(safe.Max.Y)-30+.5, "the box stays above the gesture edge")
	assert.GreaterOrEqual(t, b.top-b.portrait*.6, float64(safe.Min.Y), "the portrait over its corner stays below the cutout")
	assert.Equal(t, boxFont, b.font)
	assert.Greater(t, b.textTop, b.portrait*.4, "the text starts below the portrait's corner")
}

func TestMapView(t *testing.T) {
	g := &Game{S: &session.Session{}, scene: &scene{def: &scenes.Scene{Nodes: []string{"n"}}}, zoom: 2}
	t.Cleanup(func() {
		SetSafeArea(0, 0, 0, 0)
		g.fit(Width, Height)
	})
	SetSafeArea(0, 84, 0, 0)

	g.fit(2400, 1080)
	assert.Equal(t, image.Rect(0, 0, uiW, uiH), g.mapView(), "a landscape screen is all map")
	assert.Zero(t, g.mapBias())

	g.fit(1080, 2400)
	v := g.mapView()
	assert.Equal(t, storyStripBottom(), v.Min.Y)
	assert.Equal(t, int(dialogueBox().top), v.Max.Y)
	assert.Equal(t, uiW, v.Dx())
	assert.Greater(t, g.mapBias(), 0.0, "the middle of the view is above the middle of the screen")

	g.scene = nil
	assert.Equal(t, image.Rect(0, 0, uiW, uiH), g.mapView(), "nothing over the map outside the story")
	assert.Less(t, exploreBarTop(), safe.Max.Y-touchH)
	assert.Equal(t, safe.Max.Y-12, exploreBarTop()+exploreBarH)
}
