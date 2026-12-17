package gui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"srpg/internal/session"
)

func TestThemeSwitchingInLandscapeAndPortrait(t *testing.T) {
	oldPortrait, oldTheme := portrait, uiTheme
	t.Cleanup(func() {
		portrait, uiTheme = oldPortrait, oldTheme
	})

	g := &Game{S: &session.Session{}}

	// Default: landscape -> lacquer, portrait -> ink
	portrait = false
	g.syncTheme()
	assert.Equal(t, "lacquer", uiTheme.Name)
	assert.Equal(t, themeLacquer.WindowBg, uiTheme.WindowBg)

	portrait = true
	g.syncTheme()
	assert.Equal(t, "ink", uiTheme.Name)
	assert.Equal(t, themeInk.WindowBg, uiTheme.WindowBg)

	// Explicit "ink" works in landscape too
	g.S.Settings.Theme = "ink"
	portrait = false
	g.syncTheme()
	assert.Equal(t, "ink", uiTheme.Name)
	assert.Equal(t, themeInk.BtnBg, uiTheme.BtnBg)

	// Explicit "lacquer" works in portrait too
	g.S.Settings.Theme = "lacquer"
	portrait = true
	g.syncTheme()
	assert.Equal(t, "lacquer", uiTheme.Name)
	assert.Equal(t, themeLacquer.TileBg, uiTheme.TileBg)

	// Settings window exposes "UI 테마" with 수묵 / 갈색
	rows := g.settingsRows(g.settingsSetter())
	var themeRow *settingRow
	for i := range rows {
		if rows[i].title == "UI 테마" {
			themeRow = &rows[i]
			break
		}
	}
	require.NotNil(t, themeRow, "settings must expose UI 테마 row")
	require.Len(t, themeRow.opts, 2)
	assert.Equal(t, "수묵", themeRow.opts[0].label)
	assert.Equal(t, "갈색", themeRow.opts[1].label)
	assert.True(t, themeRow.opts[1].on, "갈색 is active when Theme == lacquer")
}
