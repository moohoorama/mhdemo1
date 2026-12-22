package gui

import (
	"image"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSheetSizeNarrow(t *testing.T) {
	oldW, oldH, oldSafe, oldPortrait := uiW, uiH, safe, portrait
	defer func() { uiW, uiH, safe, portrait = oldW, oldH, oldSafe, oldPortrait }()
	for _, c := range []struct {
		name         string
		uiW, uiH     int
		wantW, wantH int
	}{
		{"desktop", 1280, 850, 960, 720},
		{"phone landscape", 1454, 654, 960, 638},
		{"portrait", 654, 1454, 638, 1438},
		{"wide and tall keeps the width cap", 1000, 1500, 960, 1484},
		{"just narrow", 775, 1200, 759, 1184},
		{"unfolded foldable", 843, 1117, 827, 1101},
		{"narrow window on its side", 775, 700, 759, 684},
	} {
		t.Run(c.name, func(t *testing.T) {
			uiW, uiH = c.uiW, c.uiH
			safe, portrait = image.Rect(0, 0, uiW, uiH), uiH > uiW
			w, h := sheetSize()
			assert.Equal(t, c.wantW, w)
			assert.Equal(t, c.wantH, h)
			assert.Equal(t, portrait || c.wantW < sheetNarrowW, sheetNarrow(w))
		})
	}
}

// The sortie preparation takes the whole safe area on every screen, and never lies under a cutout.
func TestSortieFillsSafeArea(t *testing.T) {
	oldW, oldH, oldSafe := uiW, uiH, safe
	defer func() { uiW, uiH, safe = oldW, oldH, oldSafe }()
	uiW, uiH = 1171, 741
	safe = image.Rect(0, 27, 1171, 715)
	assert.Equal(t, image.Rect(8, 35, 1163, 707), sortieRect())
	safe = image.Rectangle{}
	assert.Equal(t, image.Rect(8, 8, 1163, 733), sortieRect())
}

func TestWrapWidthHoldsWhenDrawnLarger(t *testing.T) {
	g, _ := portraitSheetGame(t)
	const w = 420
	s := g.S.Data.Characters["zhaoyun"].Biography
	require.NotEmpty(t, s)
	for _, px := range []float64{1, 1.27, 1.65, 1.79, 2} {
		drawPx = px
		for _, line := range strings.Split(wrapWidth(s, g.face(15), w), "\n") {
			assert.LessOrEqual(t, g.width(line, 15), float64(w)+.01, "at %v: %s", px, line)
		}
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

func TestNarrowPartyWindowShowsTopStripAndDetailTogether(t *testing.T) {
	g, draw := portraitSheetGame(t)
	require.Less(t, uiW, sheetNarrowW+16)
	g.modals, g.learn = nil, nil
	require.True(t, g.openOverlay("party"))
	draw()
	assert.False(t, hasButton(g, "‹ 목록"), "no separate list/detail modal detour")
	assert.True(t, hasButton(g, "표"), "top view tabs stay visible")
	assert.True(t, hasButton(g, "소지품"), "belongings tab stays visible")
	assert.True(t, hasButton(g, "열전"), "officer detail tabs show at a glance")
	assert.True(t, hasButton(g, "특성"))
	assert.True(t, hasButton(g, "장비"))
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
	assert.Equal(t, x+w-portraitEdgeInset, closeBtn.Max.X)
	row := image.Rectangle{}
	for _, b := range g.buttons {
		if b.rect.Min.Y == closeBtn.Min.Y {
			row = row.Union(b.rect)
		}
	}
	assert.Equal(t, x+portraitEdgeInset, row.Min.X, "the actions and 닫기 fill the row")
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
