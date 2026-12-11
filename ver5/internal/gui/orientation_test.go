package gui

import (
	"image"
	"testing"

	"github.com/stretchr/testify/assert"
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
