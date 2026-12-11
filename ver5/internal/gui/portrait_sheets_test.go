package gui

import (
	"image"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSheetSizeNarrow(t *testing.T) {
	oldW, oldH, oldSafe := uiW, uiH, safe
	defer func() { uiW, uiH, safe = oldW, oldH, oldSafe }()
	for _, c := range []struct {
		name         string
		uiW, uiH     int
		wantW, wantH int
	}{
		{"desktop", 1280, 850, 960, 720},
		{"phone landscape", 1454, 654, 960, 638},
		{"portrait", 654, 1454, 638, 1438},
		{"wide and tall keeps the cap", 1000, 1500, 960, 720},
		{"just narrow", 775, 1200, 759, 1184},
		{"just wide", 776, 1200, 760, 720},
	} {
		t.Run(c.name, func(t *testing.T) {
			uiW, uiH = c.uiW, c.uiH
			safe = image.Rect(0, 0, uiW, uiH)
			w, h := sheetSize()
			assert.Equal(t, c.wantW, w)
			assert.Equal(t, c.wantH, h)
			assert.Equal(t, c.wantW < sheetNarrowW, sheetNarrow(w))
		})
	}
}

// portraitSheetGame is the portrait-sheets demo's game on a 1080×2400 screen, drawn once more by draw.
func portraitSheetGame(t *testing.T) (*Game, func()) {
	t.Helper()
	setPointer(t)
	oldPx, oldWorldPx, oldDrawPx, oldW, oldH, oldWorldW, oldWorldH, oldPortrait, oldSafe, oldAt := uiPx, worldPx, drawPx, uiW, uiH, worldW, worldH, portrait, safe, fixedAt
	t.Cleanup(func() { // the layout is global: leave it as the next test found it
		uiPx, worldPx, drawPx, uiW, uiH, worldW, worldH, portrait, safe, fixedAt = oldPx, oldWorldPx, oldDrawPx, oldW, oldH, oldWorldW, oldWorldH, oldPortrait, oldSafe, oldAt
	})
	d, err := NewDemo("../..", DemoOptions{Name: "portrait-sheets", UIScale: 130})
	require.NoError(t, err)
	g := d.g
	g.fit(1080, 2400)
	cursorPos = func() (int, int) { return -1 << 20, -1 << 20 }
	dst := ebiten.NewImage(1080, 2400)
	t.Cleanup(dst.Deallocate)
	return g, func() {
		g.advance(1.0 / 60)
		g.Draw(dst)
	}
}

func hasButton(g *Game, label string) bool {
	for _, b := range g.buttons {
		if b.label == label {
			return true
		}
	}
	return false
}

func TestSheetSizeKeepsOutOfTheCutout(t *testing.T) {
	oldW, oldH, oldSafe := uiW, uiH, safe
	defer func() { uiW, uiH, safe = oldW, oldH, oldSafe }()
	uiW, uiH = 654, 1454
	safe = image.Rect(0, 51, 654, 1454)
	w, h := sheetSize()
	assert.Equal(t, 638, w)
	assert.Equal(t, 1403-16, h, "under the punch hole")
}

func TestNarrowPartyWindowIsAListThenOneOfficer(t *testing.T) {
	g, draw := portraitSheetGame(t)
	require.Less(t, uiW, sheetNarrowW+16)
	g.modals, g.learn = nil, nil
	g.party.detail = true
	require.True(t, g.openOverlay("party"))
	assert.False(t, g.party.detail, "a window opens on the list")
	draw()
	assert.False(t, hasButton(g, "‹ 목록"))
	assert.True(t, hasButton(g, "표"), "the list step has the views")

	g.party.detail = true
	draw()
	require.True(t, hasButton(g, "‹ 목록"))
	assert.False(t, hasButton(g, "표"), "the officer step has no view tabs")
	assert.True(t, hasButton(g, "특성"))
	pressButtonAt(g, buttonRect(t, g, "‹ 목록"))
	assert.False(t, g.party.detail)
}

func TestNarrowSheetRowsSpanTheWindow(t *testing.T) {
	g, draw := portraitSheetGame(t)
	g.modals, g.learn = nil, nil
	g.party.detail = true
	require.True(t, g.openOverlay("party"))
	g.party.detail = true
	g.party.tab = 1
	draw()
	w, _ := sheetSize()
	x := (uiW - w) / 2
	closeBtn := buttonRect(t, g, "닫기")
	assert.Equal(t, x+w-16, closeBtn.Max.X)
	row := image.Rectangle{}
	for _, b := range g.buttons {
		if b.rect.Min.Y == closeBtn.Min.Y {
			row = row.Union(b.rect)
		}
	}
	assert.Equal(t, x+16, row.Min.X, "the actions and 닫기 fill the row")
	assert.Equal(t, 0, g.rowSpan, "the span ends with the window")
}

func TestSheetWindowsStayInsideTheNarrowScreen(t *testing.T) {
	g, draw := portraitSheetGame(t)
	g.modals, g.learn = nil, nil
	g.selected = g.roster(g.S.View())[0].ID
	for _, name := range []string{"party", "equipment", "deputy"} {
		g.closeOverlays()
		require.True(t, g.openOverlay(name), name)
		draw()
		w, h := sheetSize()
		win := image.Rect((uiW-w)/2, (uiH-h)/2, (uiW+w)/2, (uiH+h)/2)
		assert.LessOrEqual(t, h, uiH-16, name)
		for _, b := range g.buttons {
			if b.rect.Empty() || b.rect == image.Rect(0, 0, uiW, uiH) {
				continue
			}
			assert.True(t, b.rect.In(win.Inset(-1)), "%s: button %q %v outside %v", name, b.label, b.rect, win)
		}
	}
}
