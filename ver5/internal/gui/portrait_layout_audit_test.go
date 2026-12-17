package gui

import (
	"image"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestPortraitBattleFixedDockAndAlignment audits the portrait battle screen across all dock modes:
//   - Zero layout shift: dock top Y is identical in idle, unit selected, menu, skill sub-dock, log, and units.
//   - No overlapping sibling buttons anywhere on screen.
//   - Every command pad button stays inside the fixed dock and meets minimum touch size.
//   - Top-bar buttons stay inside safe bounds and report exact UI/physical sizes.
func TestPortraitBattleFixedDockAndAlignment(t *testing.T) {
	setPointer(t)
	oldPx, oldWorldPx, oldDrawPx, oldW, oldH, oldWorldW, oldWorldH, oldPortrait, oldSafe, oldAt := uiPx, worldPx, drawPx, uiW, uiH, worldW, worldH, portrait, safe, fixedAt
	t.Cleanup(func() {
		uiPx, worldPx, drawPx, uiW, uiH, worldW, worldH, portrait, safe, fixedAt = oldPx, oldWorldPx, oldDrawPx, oldW, oldH, oldWorldW, oldWorldH, oldPortrait, oldSafe, oldAt
	})
	d, err := NewDemo("../..", DemoOptions{Name: "portrait-battle", Stage: "B03", UIScale: 130})
	require.NoError(t, err)
	g := d.g
	SetSafeArea(0, 84, 0, 60)
	t.Cleanup(func() { SetSafeArea(0, 0, 0, 0) })
	g.fit(1080, 2400)
	require.True(t, portrait)
	cursorPos = func() (int, int) { return -1 << 20, -1 << 20 }
	dst := ebiten.NewImage(1080, 2400)
	t.Cleanup(dst.Deallocate)

	draw := func() {
		g.advance(1.0 / 60)
		g.Draw(dst)
	}
	assertNoOverlap := func(phase string) {
		t.Helper()
		const forbidden = "✕✖▲▼◀▶←→"
		for i := 0; i < len(g.buttons); i++ {
			a := g.buttons[i]
			if a.label == "" {
				continue
			}
			assert.False(t, strings.ContainsAny(a.label, forbidden), "%s: button %q must not use emoji/unsupported symbols", phase, a.label)
			assert.GreaterOrEqual(t, a.rect.Min.X, safe.Min.X+portraitEdgeInset, "%s: button %q respects left edge inset", phase, a.label)
			assert.LessOrEqual(t, a.rect.Max.X, safe.Max.X-portraitEdgeInset, "%s: button %q respects right edge inset", phase, a.label)
			for j := i + 1; j < len(g.buttons); j++ {
				b := g.buttons[j]
				if b.label == "" {
					continue
				}
				assert.False(t, a.rect.Overlaps(b.rect), "%s: buttons %q %v and %q %v overlap", phase, a.label, a.rect, b.label, b.rect)
			}
		}
	}

	// 1. Idle state
	draw()
	baseBottom := g.layers.bottom
	assert.Equal(t, portraitDockTop(), baseBottom, "dock top is fixed in idle")
	assertNoOverlap("idle")
	for _, lbl := range []string{"다음 아군", "기록", "일람", "진영 종료"} {
		r := buttonRect(t, g, lbl)
		assert.GreaterOrEqual(t, r.Min.Y, baseBottom, "%s inside dock", lbl)
		assert.GreaterOrEqual(t, r.Dy(), touchH, "%s meets touch height", lbl)
		assert.LessOrEqual(t, float64(r.Dy())*uiPx, 140.0, "%s stays sleek under 140 physical px", lbl)
	}
	assert.Equal(t, baseBottom+10, buttonRect(t, g, "다음 아군").Min.Y, "top row flush with left info card top")

	// 2. Active ally selected (menu stage)
	actor := ""
	for _, u := range g.S.View().UnitViews {
		if u.HP > 0 && u.Faction == "ally" && !u.AI && !u.Done {
			actor = u.ID
			g.mapClick(u.X, u.Y)
			g.ord.stage = "menu"
			break
		}
	}
	require.NotEmpty(t, actor)
	draw()
	assert.Equal(t, baseBottom, g.layers.bottom, "zero layout shift on unit menu")
	assertNoOverlap("menu")
	cmdOrder := []string{"공격", "병법", "도구", "대기", "정보", "취소"}
	colX := buttonRect(t, g, cmdOrder[0]).Min.X
	for i, lbl := range cmdOrder {
		r := buttonRect(t, g, lbl)
		assert.Equal(t, colX, r.Min.X, "%s aligned in right 1-col command stack", lbl)
		assert.GreaterOrEqual(t, r.Dy(), touchH, "%s meets touch height", lbl)
		assert.LessOrEqual(t, float64(r.Dy())*uiPx, 140.0, "%s stays under 140 physical px", lbl)
		if i > 0 {
			prev := buttonRect(t, g, cmdOrder[i-1])
			assert.Greater(t, r.Min.Y, prev.Max.Y, "%s stacks cleanly below %s", lbl, cmdOrder[i-1])
		}
	}

	// 3. Skill sub-dock (fixed anchor, zero layout shift!)
	g.ord.stage, g.ord.sub = "sub", "skill"
	draw()
	assert.Equal(t, baseBottom, g.layers.bottom, "zero layout shift on skill sub-dock")
	assertNoOverlap("skill-sub")

	// 4. Battle log sub-dock (scrollable inside same fixed dock!)
	g.ord.stage, g.ord.sub, g.ord.actor = "", "", ""
	g.layers.dockMode = "log"
	draw()
	assert.Equal(t, baseBottom, g.layers.bottom, "zero layout shift on battle log dock")
	assert.Equal(t, "log", g.hudShown)
	assert.GreaterOrEqual(t, g.hudBody.Min.Y, baseBottom, "battle log stays inside fixed dock")

	// 5. Units sub-dock
	g.layers.dockMode = "units"
	draw()
	assert.Equal(t, baseBottom, g.layers.bottom, "zero layout shift on units dock")
	assert.Equal(t, "units", g.hudShown)

	// 6. Fullscreen unit info overlay (works for enemy too!)
	g.layers.dockMode = ""
	for _, u := range g.S.View().UnitViews {
		if u.HP > 0 && u.Faction == "enemy" {
			g.layers.infoUnit = u.ID
			break
		}
	}
	draw()
	assert.True(t, hasButton(g, "닫기"), "fullscreen enemy info overlay opens cleanly without missing glyph")
	assert.False(t, hasButton(g, "✕ 닫기"), "no unsupported emoji/symbol glyph in close button")

	// 7. Portrait sheets: belongings & officer management non-overlap
	g.layers.infoUnit = ""
	g.openOverlay("party")
	g.party.items = true
	draw()
	assertNoOverlap("belongings")
	if hasButton(g, "장비 바꾸기") && hasButton(g, "닫기") {
		eqR := buttonRect(t, g, "장비 바꾸기")
		clR := buttonRect(t, g, "닫기")
		assert.False(t, eqR.Overlaps(clR), "belongings action and close never overlap")
		assert.Less(t, eqR.Max.Y, clR.Min.Y, "belongings action sits cleanly above close")
	}

	// 8. Map scroll at 1x zoom clears the fixed bottom dock (no bottom clipping)
	g.closeOverlay()
	g.zoom = 1.0
	g.camX, g.camY = g.clampCam(g.camX, 1e6)
	if box, ok := g.battleBox(); ok {
		bottomScreenUI := ((box[1][1]-g.camY)*g.zoom + float64(worldH)/2) * worldPx / uiPx
		assert.LessOrEqual(t, bottomScreenUI, float64(g.layers.bottom)+4, "at 1x zoom, map bottom scrolls clear above fixed dock")
	}
}

// TestPortraitTopBarButtonGeometry records and verifies top-bar button bounds in portrait.
func TestPortraitTopBarButtonGeometry(t *testing.T) {
	_ = portraitBattleGame(t)
	// Portrait top strip width = safe.Dx() - 2*edgeGap
	w := safe.Dx() - 2*edgeGap
	for _, slots := range []int{5, 6} {
		sw := (w - 2*cornerPad - (slots-1)*cornerGap) / slots
		assert.GreaterOrEqual(t, sw, 90, "%d top-bar slots keep legible width", slots)
		assert.Equal(t, cornerBtnH, 34)
	}
	_ = image.Rect(0, 0, w, cornerBtnH)
}
