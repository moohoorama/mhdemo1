package gui

import (
	"image"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"srpg/internal/session"
)

func portraitBattleGame(t *testing.T) *Game {
	g := &Game{S: &session.Session{}}
	g.S.Settings.UIScale = 130
	oldPx, oldWorldPx, oldDrawPx, oldW, oldH, oldWorldW, oldWorldH, oldPortrait, oldSafe, oldAt := uiPx, worldPx, drawPx, uiW, uiH, worldW, worldH, portrait, safe, fixedAt
	t.Cleanup(func() {
		uiPx, worldPx, drawPx, uiW, uiH, worldW, worldH, portrait, safe, fixedAt = oldPx, oldWorldPx, oldDrawPx, oldW, oldH, oldWorldW, oldWorldH, oldPortrait, oldSafe, oldAt
	})
	t.Cleanup(func() { SetSafeArea(0, 0, 0, 0) })
	SetSafeArea(0, 84, 0, 60)
	g.fit(1080, 2400)
	require.True(t, portrait)
	g.leftBottom = hudTop() + cornerHeadH + cornerRowH
	return g
}

func TestCommandBarRects(t *testing.T) {
	portraitBattleGame(t)
	for _, n := range []int{4, 3} {
		rs := commandBarRects(n)
		require.Len(t, rs, n+1, "취소 and every command")
		for i, r := range rs {
			assert.GreaterOrEqual(t, r.Dy(), touchH, "a thumb's height")
			assert.GreaterOrEqual(t, r.Min.X, safe.Min.X+12)
			assert.LessOrEqual(t, r.Max.X, safe.Max.X-12)
			assert.GreaterOrEqual(t, r.Min.Y, commandBarTop())
			assert.LessOrEqual(t, r.Max.Y, safe.Max.Y-12, "clear of the gesture edge")
			if i > 0 {
				assert.False(t, r.Overlaps(rs[i-1]), "buttons %d and %d overlap", i-1, i)
				assert.Greater(t, r.Min.X, rs[i-1].Max.X)
			}
		}
		assert.Less(t, rs[0].Dx(), rs[1].Dx(), "the cancel is the narrowest")
	}
	assert.Equal(t, commandBarH(), safe.Max.Y-12-commandBarTop())
}

func TestSheetAndBarCoverTheScreenEdges(t *testing.T) {
	portraitBattleGame(t)
	bar := image.Rect(0, commandBarTop(), uiW, uiH)
	win := sheetWindow(bar)
	assert.LessOrEqual(t, win.Min.X, 0)
	assert.GreaterOrEqual(t, win.Max.X, uiW)
	assert.GreaterOrEqual(t, win.Max.Y, uiH, "the background runs to the screen's bottom edge")
	assert.Equal(t, bar.Min.Y, win.Min.Y)
	assert.Less(t, commandBarTop(), safe.Max.Y-touchH, "the buttons stay inside the safe area")
}

func TestSheetRoom(t *testing.T) {
	g := portraitBattleGame(t)
	room := g.sheetRoom()
	assert.LessOrEqual(t, room, int(float64(uiH)*.45))
	assert.Greater(t, room, hudGripH+hudTabsHeight()+detailH/2, "the unit detail's gauges fit")
	assert.Equal(t, touchH, hudTabsHeight(), "the tab row is a row of touch buttons")
	assert.Less(t, g.leftBottom, safe.Max.Y-12-room, "the sheet never meets the strip")
}

func TestForecastCardAndMinimapOverlay(t *testing.T) {
	g := portraitBattleGame(t)
	g.layers.top, g.layers.bottom = g.leftBottom, safe.Max.Y-12-400
	w := safe.Dx() - 24
	r := g.forecastCard(nil, w, 260)
	assert.Equal(t, safe.Min.X+12, r.Min.X)
	assert.Equal(t, safe.Max.X-12, r.Max.X)
	assert.Equal(t, 260, r.Dy())
	assert.LessOrEqual(t, r.Max.Y, g.layers.bottom, "the card stands over what is at the bottom")
	assert.GreaterOrEqual(t, r.Min.Y, g.layers.top)

	g.field = &Field{Map: &MapArt{W: 24, H: 20}}
	small := g.miniOverlay()
	assert.GreaterOrEqual(t, small.Min.Y, g.leftBottom, "under the strip")
	assert.LessOrEqual(t, small.Max.X, safe.Max.X)
	assert.Less(t, small.Dx(), uiW/3)
	g.layers.miniBig = true
	big := g.miniOverlay()
	assert.Greater(t, big.Dx(), small.Dx(), "a tap enlarges it")
	assert.GreaterOrEqual(t, big.Min.X, safe.Min.X)
	assert.LessOrEqual(t, big.Max.X, safe.Max.X)
}

// A demo battle in portrait: the map's view is what the layers leave, the camera stands below what it frames, command
// panels and the bar keep inside the view, and the bar blocks the map under it.
func TestBattleLayersOverTheMap(t *testing.T) {
	d, err := NewDemo("../..", DemoOptions{Name: "portrait-battle", Stage: "B03"})
	require.NoError(t, err)
	g := d.g
	g.S.Settings.UIScale = 130
	oldPx, oldWorldPx, oldDrawPx, oldW, oldH, oldWorldW, oldWorldH, oldPortrait, oldSafe, oldAt := uiPx, worldPx, drawPx, uiW, uiH, worldW, worldH, portrait, safe, fixedAt
	t.Cleanup(func() {
		uiPx, worldPx, drawPx, uiW, uiH, worldW, worldH, portrait, safe, fixedAt = oldPx, oldWorldPx, oldDrawPx, oldW, oldH, oldWorldW, oldWorldH, oldPortrait, oldSafe, oldAt
	})
	SetSafeArea(0, 84, 0, 60)
	t.Cleanup(func() { SetSafeArea(0, 0, 0, 0) })
	g.fit(1080, 2400)
	g.leftBottom = hudTop() + cornerHeadH + cornerRowH
	g.zoom = 2

	assert.False(t, g.battleLayered(), "before the layers are drawn the map has the screen")
	assert.Equal(t, image.Rect(0, 0, uiW, uiH), g.mapView())
	g.layers.top, g.layers.bottom = g.leftBottom, safe.Max.Y-12-300
	require.True(t, g.battleLayered())
	v := g.mapView()
	assert.Equal(t, image.Rect(0, g.layers.top, uiW, g.layers.bottom), v)
	assert.Greater(t, g.battleBias(), 0.0, "the camera stands below what it frames, as the sheet is taller than the strip")

	g.fit(2400, 1080)
	assert.False(t, g.battleLayered(), "a landscape screen is all map")
	assert.Zero(t, g.battleBias())
	g.fit(1080, 2400)

	g.layers.bottom = commandBarTop()
	b := g.panelBounds()
	assert.GreaterOrEqual(t, b.Min.X, safe.Min.X)
	assert.LessOrEqual(t, b.Max.X, safe.Max.X)
	assert.GreaterOrEqual(t, b.Min.Y, g.layers.top)
	assert.LessOrEqual(t, b.Max.Y, commandBarTop(), "a list opens above the command bar")

	actor := d.firstAlly()
	g.ord = order{actor: actor, stage: "menu"}
	assert.True(t, g.commandBarUp())
	g.ord.stage = "target"
	assert.False(t, g.commandBarUp(), "the sheet stays for aiming")
	g.ord.stage = "sub"
	assert.True(t, g.commandBarUp())
	g.fit(2400, 1080)
	assert.False(t, g.commandBarUp(), "a landscape screen keeps the panel by the unit")
	g.fit(1080, 2400)

	g.blocks = nil
	g.block(image.Rect(0, commandBarTop(), uiW, uiH))
	for _, r := range commandBarRects(4) {
		assert.True(t, g.overHUD(r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2), "a tap on %v stays off the map", r)
	}
	assert.False(t, g.overHUD(uiW/2, commandBarTop()-10))
}
