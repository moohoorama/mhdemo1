package gui

import (
	"image"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"srpg/internal/core"
)

func TestBug25_PortraitResultNextButtonNotEatenByBattleLog(t *testing.T) {
	d, err := NewDemo("../..", DemoOptions{Name: "portrait-battle", Stage: "B03", UIScale: 130})
	require.NoError(t, err)
	g := d.g
	defer g.Close()
	snap := g.S.Engine.Snapshot()
	snap.Phase = "result"
	snap.Result = "victory"
	snap.Turn = "enemy"
	g.S.Engine, err = core.Restore(g.S.Data, snap)
	require.NoError(t, err)
	g.hudShown = "log"
	g.hudBody = image.Rect(0, 600, 500, 1000)

	assert.False(t, g.battleLogVisible(), "battle log must not be visible/interactive over finished result window")
	assert.False(t, g.updateBattleLog(), "battle log must not swallow clicks on result Next button")
	assert.False(t, g.updateUnitList(), "unit list must not swallow clicks on result Next button")
}

func TestBug33a_BugReportAndMenuOpenDuringBusyEnemyTurn(t *testing.T) {
	d, err := NewDemo("../..", DemoOptions{Name: "portrait-battle", Stage: "B03", UIScale: 130})
	require.NoError(t, err)
	g := d.g
	defer g.Close()
	// Simulate busy enemy turn with a deferred level-up modal already queued in g.modals.
	g.turnBanner = &turnBanner{}
	g.modals = []*modal{{kind: "levelup"}}
	require.True(t, g.busy())

	assert.True(t, g.openOverlay("bug_report"), "bug report must open during busy enemy turn even with queued modals")
	g.closeOverlay()
	assert.True(t, g.openOverlay("menu"), "menu must open during busy enemy turn when queued modal is not yet shown")
	g.closeOverlay()
}

func TestBug26_HoldFastDoesNotAutoAdvanceWhenAutoTextOff(t *testing.T) {
	d, err := NewDemo("../..", DemoOptions{Name: "dialogue", UIScale: 100})
	require.NoError(t, err)
	g := d.g
	defer g.Close()
	g.S.Settings.AutoText = false
	beforeNode := g.S.View().Node
	beforeLine := g.lineIndex
	// Advance until line text is fully out
	for i := 0; i < 180; i++ {
		g.advance(1.0 / 60)
	}
	g.holdFast = true
	g.holdFastSec = 2.0
	g.autoPage()
	assert.Equal(t, beforeNode, g.S.View().Node, "holding screen must not auto-advance node when AutoText is off")
	assert.Equal(t, beforeLine, g.lineIndex, "holding screen must not auto-advance line when AutoText is off")
}

func TestBug18_TileBriefHiddenOnEnemyTurn(t *testing.T) {
	d, err := NewDemo("../..", DemoOptions{Name: "portrait-battle", Stage: "B03", UIScale: 100})
	require.NoError(t, err)
	g := d.g
	defer g.Close()
	oldPortrait := portrait
	portrait = false
	defer func() { portrait = oldPortrait }()
	snap := g.S.Engine.Snapshot()
	snap.Turn = "enemy"
	g.S.Engine, err = core.Restore(g.S.Data, snap)
	require.NoError(t, err)
	g.hover = hoverCell{x: 2, y: 2, ok: true}
	dst := ebiten.NewImage(64, 64)
	defer dst.Deallocate()
	// brief() should return early on enemy turn without touching blocks/buttons.
	beforeBlocks := len(g.blocks)
	g.brief(dst, g.S.View())
	assert.Equal(t, beforeBlocks, len(g.blocks))
}
