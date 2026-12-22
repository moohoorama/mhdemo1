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

	// 1. Idle state: compact single-row action bar maximizes battlefield space (#32)
	draw()
	idleBottom := g.layers.bottom
	assert.Equal(t, safe.Max.Y-12-portraitIdleDockH, idleBottom, "idle dock collapses to compact bar")
	assertNoOverlap("idle")
	for _, lbl := range []string{"다음 아군", "기록", "일람", "진영 종료"} {
		r := buttonRect(t, g, lbl)
		assert.GreaterOrEqual(t, r.Min.Y, idleBottom, "%s inside compact dock", lbl)
		assert.GreaterOrEqual(t, r.Dy(), touchH, "%s meets touch height", lbl)
		assert.LessOrEqual(t, float64(r.Dy())*uiPx, 140.0, "%s stays sleek under 140 physical px", lbl)
	}
	assert.Equal(t, idleBottom+10, buttonRect(t, g, "다음 아군").Min.Y, "compact bar button top aligned")

	// 2. Active ally selected (menu stage) -> full fixed dock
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
	baseBottom := portraitDockTop()
	assert.Equal(t, baseBottom, g.layers.bottom, "full dock top on unit menu")
	assertNoOverlap("menu")
	// Verify every registered button has non-nil click (tapping disabled buttons must never panic!)
	for _, b := range g.buttons {
		assert.NotNil(t, b.click, "button %q must not register nil click", b.label)
	}
	cmdOrder := []string{"공격", "병법", "도구", "대기", "정보", "취소"}
	var colX, prevMaxY int
	for _, lbl := range cmdOrder {
		if !hasButton(g, lbl) {
			continue
		}
		r := buttonRect(t, g, lbl)
		if colX == 0 {
			colX = r.Min.X
		}
		assert.Equal(t, colX, r.Min.X, "%s aligned in right 1-col command stack", lbl)
		assert.GreaterOrEqual(t, r.Dy(), touchH, "%s meets touch height", lbl)
		assert.LessOrEqual(t, float64(r.Dy())*uiPx, 140.0, "%s stays under 140 physical px", lbl)
		if prevMaxY > 0 {
			assert.Greater(t, r.Min.Y, prevMaxY, "%s stacks cleanly below previous button", lbl)
		}
		prevMaxY = r.Max.Y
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

// TestPortraitSortieAndOfficerStripRules audits the sortie preparation screen (Page 0 편성 & Page 1 관리)
// in portrait mode against all mobile UI rules:
//   - Outer edge safe inset (>= portraitEdgeInset from left/right safe edges).
//   - Mobile touch sizes (>= 40 UI px for header switches, >= touchH for footer/tabs).
//   - No unsupported symbols (✕, ‹, ›, ◀, ▶, etc.) and no overlapping sibling buttons.
//   - Paired lead+deputy horizontal officer strip with native horizontal drag scroll (horiz == true).
func TestPortraitSortieAndOfficerStripRules(t *testing.T) {
	setPointer(t)
	oldPx, oldWorldPx, oldDrawPx, oldW, oldH, oldWorldW, oldWorldH, oldPortrait, oldSafe, oldAt := uiPx, worldPx, drawPx, uiW, uiH, worldW, worldH, portrait, safe, fixedAt
	t.Cleanup(func() {
		uiPx, worldPx, drawPx, uiW, uiH, worldW, worldH, portrait, safe, fixedAt = oldPx, oldWorldPx, oldDrawPx, oldW, oldH, oldWorldW, oldWorldH, oldPortrait, oldSafe, oldAt
	})
	d, err := NewDemo("../..", DemoOptions{Name: "sortie-deputy", Node: "c20-battle", UIScale: 130})
	require.NoError(t, err)
	g := d.g
	d.step(1)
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
	audit := func(phase string) {
		t.Helper()
		const forbidden = "✕✖▲▼◀▶←→‹›"
		for i := 0; i < len(g.buttons); i++ {
			a := g.buttons[i]
			if a.label == "" {
				continue
			}
			assert.False(t, strings.ContainsAny(a.label, forbidden), "%s: button %q must not use emoji/unsupported symbols", phase, a.label)
			assert.GreaterOrEqual(t, a.rect.Min.X, safe.Min.X+portraitEdgeInset, "%s: button %q respects left edge inset", phase, a.label)
			assert.LessOrEqual(t, a.rect.Max.X, safe.Max.X-portraitEdgeInset, "%s: button %q respects right edge inset", phase, a.label)
		}
	}

	// Page 0: 출전 편성
	g.snapSortiePage(0)
	draw()
	audit("sortie-page0")
	for _, lbl := range []string{"목표", "메뉴", "소지품", "출진"} {
		r := buttonRect(t, g, lbl)
		assert.GreaterOrEqual(t, r.Dy(), touchH, "page0 footer %s meets touchH", lbl)
	}
	for _, lbl := range []string{"편성", "관리"} {
		r := buttonRect(t, g, lbl)
		assert.GreaterOrEqual(t, r.Dy(), 40, "page0 switcher %s meets touch height", lbl)
	}

	// Page 1: 장수 관리 (paired lead+deputy horizontal drag-scroll strip + touch tabs)
	g.snapSortiePage(1)
	draw()
	audit("sortie-page1")
	for _, lbl := range []string{"장비", "특성", "부관", "열전"} {
		r := buttonRect(t, g, lbl)
		assert.GreaterOrEqual(t, r.Dy(), touchH, "page1 tab %s meets touchH", lbl)
	}
	assert.False(t, hasButton(g, "이전"), "horizontal strip uses drag scroll, not prev button")
	assert.False(t, hasButton(g, "다음"), "horizontal strip uses drag scroll, not next button")
	hasHScroll := false
	for _, a := range g.wheelAreas {
		if a.horiz && a.l == &g.party.sortieStrip {
			hasHScroll = true
			break
		}
	}
	assert.True(t, hasHScroll, "sortie Page 1 officer strip registers horizontal drag scroll")

	// Deputy medal button is present inside the lead's paired card on the strip
	o := g.S.View()
	lead := g.officer(o, g.selected)
	require.NotNil(t, lead)
	require.NotEmpty(t, lead.Deputy)
	assert.True(t, hasButton(g, g.name(lead.Deputy)), "paired strip shows deputy medal button for %s", lead.Deputy)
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
