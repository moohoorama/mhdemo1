package gui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"srpg/internal/duelview"
	"srpg/internal/session"
)

func TestWatchScreenDropsOldPopupsOnTransition(t *testing.T) {
	g := &Game{
		S:           &session.Session{Screen: "title"},
		shownScreen: "title",
		windows: map[string]*windowAnim{
			"overlay:difficulty": {openedAt: 0},
		},
	}

	// Same screen: popups stay so normal closing animations can finish.
	g.watchScreen()
	assert.Len(t, g.windows, 1)

	// Passing screen (duel): screenKey is empty, so popups stay to close over the duel.
	g.player.Duel = &duelview.View{}
	g.watchScreen()
	assert.Len(t, g.windows, 1)
	g.player.Duel = nil

	// Screen change (e.g. title -> world): cached popups from the old screen are dropped so
	// they cannot start their closing roll-up on the new screen after fade-out.
	g.world = &worldWalk{}
	g.watchScreen()
	require.Equal(t, "world", g.shownScreen)
	assert.Empty(t, g.windows)
}
