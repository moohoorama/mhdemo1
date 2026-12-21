package gui

import (
	"fmt"
	"image"
	"io"
	"math"
	"os"
	"slices"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"srpg/internal/core"
	"srpg/internal/session"
)

// TestSortieDeputy draws the sortie preparation of c20-battle with a benched officer as the first officer's deputy (the sortie-deputy demo) on
// the phone at 130% and 207% (914×411) and on the desktop, and checks the candidates' table and that no two buttons
// share area or leave the screen on any tab.
func TestSortieDeputy(t *testing.T) {
	d, err := NewDemo("../..", DemoOptions{Name: "sortie-deputy", Node: "c20-battle"})
	require.NoError(t, err)
	g := d.g
	d.step(1)
	draw := func(sc image.Point, scale int) {
		g.S.Settings.UIScale = scale
		g.fit(float64(sc.X), float64(sc.Y))
		g.advance(1.0 / 60)
		dst := ebiten.NewImage(sc.X, sc.Y)
		defer dst.Deallocate()
		g.Draw(dst)
	}
	draw(image.Pt(2400, 1080), 130)

	t.Run("the deputy now on top, the rest by weight, those who cannot serve last", func(t *testing.T) {
		o := g.S.View()
		lead := g.officer(o, g.selected)
		require.NotNil(t, lead)
		require.NotEmpty(t, lead.Deputy)
		assert.Equal(t, tableSort{"weight", 2}, g.party.deputies.order)
		rows := g.deputyRows(o)
		sortRows(rows, g.deputyColumns(), g.party.deputies.order, deputyRank)
		require.NotEmpty(t, rows)
		assert.True(t, rows[0].current)
		for i := 2; i < len(rows); i++ {
			if rows[i].reason == "" && rows[i-1].reason == "" {
				assert.GreaterOrEqual(t, rows[i-1].weight, rows[i].weight, "%s before %s", rows[i-1].name, rows[i].name)
			}
			if rows[i-1].reason != "" {
				assert.NotEmpty(t, rows[i].reason, "%s can serve but comes after one who cannot", rows[i].name)
			}
		}
		for _, r := range rows {
			if r.reason == "" {
				assert.Greater(t, r.weight, 0.0, r.name)
			}
		}
	})

	t.Run("a trait list longer than its lines ends in +n", func(t *testing.T) {
		ids := make([]string, 0, 12)
		for _, id := range sorted(g.S.Data.Traits) {
			if len(ids) < 12 {
				ids = append(ids, id)
			}
		}
		chips, used := g.layoutSmallChips(ids, 0, 300, 2, false, true)
		assert.LessOrEqual(t, used, 2)
		last := chips[len(chips)-1]
		assert.Equal(t, fmt.Sprintf("+%d", len(ids)-(len(chips)-1)), last.label)
		all, usedAll := g.layoutSmallChips(ids, 0, 300, 2, true, true)
		assert.Greater(t, usedAll, 2)
		assert.Equal(t, "접기", all[len(all)-1].label)
		assert.Len(t, all, len(ids)+1)
	})

	t.Run("a deputy cannot be added to the sortie", func(t *testing.T) {
		lead := g.selected
		d.step(120)
		d.step(124)
		require.NotEmpty(t, g.servedBy(g.S.View(), g.selected))
		draw(image.Pt(1280, 850), 100)
		var start bool
		for _, b := range g.buttons {
			assert.NotEqual(t, "◀", b.label)
			assert.NotEqual(t, "▶", b.label)
			start = start || b.label == "출진 ›"
		}
		assert.True(t, start)
		g.selected = lead
	})

	t.Run("clicking a card or deputy medal toggles deploy and plays ui-denied when locked or full", func(t *testing.T) {
		o := g.S.View()
		lead := g.selected
		var toggleable, lockedID string
		for _, id := range o.Deployment {
			if g.sortieLocked(id) {
				if lockedID == "" {
					lockedID = id
				}
			} else if toggleable == "" {
				toggleable = id
			}
		}
		require.NotEmpty(t, toggleable)
		require.NotEmpty(t, lockedID)

		g.snapSortiePage(0)
		draw(image.Pt(1280, 850), 100)

		// Clicking a non-locked deployed officer calls them back to waiting.
		g.togglePrep(toggleable)
		assert.NotContains(t, g.S.View().Deployment, toggleable)

		// Clicking again deploys them back.
		g.togglePrep(toggleable)
		assert.Contains(t, g.S.View().Deployment, toggleable)

		// Clicking a locked officer plays ui-denied and keeps them deployed.
		trace, err := os.CreateTemp(t.TempDir(), "sfx")
		require.NoError(t, err)
		oldTrace := sfxTrace
		sfxTrace = trace
		t.Cleanup(func() { sfxTrace = oldTrace; trace.Close() })
		g.togglePrep(lockedID)
		assert.Contains(t, g.S.View().Deployment, lockedID)
		_, _ = trace.Seek(0, 0)
		got, err := io.ReadAll(trace)
		require.NoError(t, err)
		assert.Contains(t, string(got), "ui-denied")
		g.selected = lead
	})

	t.Run("deputy traits are deduplicated and classified with action button above footer", func(t *testing.T) {
		g.snapSortiePage(1)
		g.party.sortieManageTab = 2
		g.deputyFresh()
		draw(image.Pt(1280, 850), 100)
		o := g.S.View()
		rows := g.deputyRows(o)
		require.NotEmpty(t, rows)
		for _, r := range rows {
			seenGrp := map[string]bool{}
			for i, it := range r.traitItems {
				grp := g.S.Data.TraitGroup(it.id)
				assert.False(t, seenGrp[grp], "%s has duplicate trait group %s", r.name, grp)
				seenGrp[grp] = true
				if i > 0 {
					assert.LessOrEqual(t, int(r.traitItems[i-1].status), int(it.status), "%s traits should be ordered effective-first", r.name)
				}
			}
			assert.Equal(t, r.newTraits+r.upgradeTraits, r.effectiveTraits)
			assert.Equal(t, len(r.traitItems), r.newTraits+r.upgradeTraits+r.dupTraits+r.idleTraits)
		}
		var depBtn, startBtn image.Rectangle
		for _, b := range g.buttons {
			if b.label == "부관 해임" || b.label == "부관 임명" {
				depBtn = b.rect
			}
			if b.label == "출진 ›" {
				startBtn = b.rect
			}
		}
		require.False(t, depBtn.Empty(), "expected deputy action button inside preview card")
		require.False(t, startBtn.Empty(), "expected launch button in footer")
		assert.Less(t, depBtn.Max.Y, startBtn.Min.Y, "deputy action button must sit strictly above the global footer")
	})

	t.Run("the wheel scrolls candidates beneath the pinned deputy", func(t *testing.T) {
		lead := g.selected
		deputy := g.officer(g.S.View(), lead).Deputy
		require.NotEmpty(t, deputy)
		g.party.sortieManageTab = 2
		g.snapSortiePage(1)
		g.deputyFresh()
		draw(image.Pt(2400, 1080), 207)
		area := slices.IndexFunc(g.wheelAreas, func(a wheelArea) bool { return a.l == &g.party.deputies })
		require.NotEqual(t, -1, area)
		bounds := g.wheelAreas[area].r
		g.wheelAreas[area].l.scroll(-20)
		draw(image.Pt(2400, 1080), 207)
		require.Positive(t, g.party.deputies.top)

		g.deputyPick = lead
		cursorPos = func() (int, int) { return bounds.Min.X + 15, bounds.Min.Y + 32 + touchH/2 }
		defer func() { cursorPos = func() (int, int) { return -1000, -1000 } }()
		g.leftClick()
		require.NotNil(t, g.tableDrag)
		pick := g.tableDrag.pick
		g.tableDrag = nil
		require.NotNil(t, pick)
		pick()
		assert.Equal(t, deputy, g.deputyPick)
	})

	screens := []struct {
		size  image.Point
		scale int
	}{{image.Pt(2400, 1080), 130}, {image.Pt(2400, 1080), 160}, {image.Pt(2400, 1080), 180}, {image.Pt(2400, 1080), 207}, {image.Pt(1280, 850), 100}, {image.Pt(1080, 2400), 160}}
	checkButtons := func(t *testing.T) {
		t.Helper()
		screen := image.Rect(0, 0, uiW, uiH)
		for i, a := range g.buttons {
			if a.rect.Empty() {
				continue
			}
			assert.True(t, a.rect.In(screen), "%q leaves the screen: %v", a.label, a.rect)
			for _, b := range g.buttons[i+1:] {
				if a.label == "" || b.label == "" { // a row's own press lies under what it holds
					continue
				}
				if in := a.rect.Intersect(b.rect); in.Dx() > 2 && in.Dy() > 2 {
					t.Errorf("%q %v overlaps %q %v", a.label, a.rect, b.label, b.rect)
				}
			}
		}
	}
	for _, sc := range screens {
		for view := range 3 {
			t.Run(fmt.Sprintf("buttons/page0/%dx%d@%d/v%d", sc.size.X, sc.size.Y, sc.scale, view), func(t *testing.T) {
				g.snapSortiePage(0)
				g.party.sortieView = view
				draw(sc.size, sc.scale)
				checkButtons(t)
			})
		}
		for tab := range sortieManageTabs {
			t.Run(fmt.Sprintf("buttons/page1/%dx%d@%d/%s", sc.size.X, sc.size.Y, sc.scale, sortieManageTabs[tab]), func(t *testing.T) {
				g.snapSortiePage(1)
				g.party.sortieManageTab = tab
				draw(sc.size, sc.scale)
				checkButtons(t)
			})
		}
	}
}

func TestSortieTransition(t *testing.T) {
	var transition sortieTransition
	check := func(now float64, active bool, want float64) {
		t.Helper()
		assert.InDelta(t, want, transition.update(now, active), 1e-9)
	}
	check(1, false, 0)
	check(2, true, 1) // lights up at once
	check(3, true, 1)
	check(4, false, 1)
	check(4.1, false, 0.5) // dims over sortieDimSeconds
	check(4.2, false, 0)
	check(5, true, 1)
	check(5.1, false, 1)
	check(5.15, false, 0.75)
	check(5.16, true, 1)
}

func TestSortieSlideNavigation(t *testing.T) {
	d, err := NewDemo("../..", DemoOptions{Name: "sortie-deputy", Node: "c20-battle"})
	require.NoError(t, err)
	g := d.g
	defer g.Close()
	d.step(1)
	g.snapSortiePage(0)
	draw := func(dt float64) {
		g.fit(1280, 850)
		g.advance(dt)
		dst := ebiten.NewImage(1280, 850)
		defer dst.Deallocate()
		g.Draw(dst)
	}
	draw(1.0 / 60)
	require.Equal(t, 0, g.party.sortiePage)
	assert.InDelta(t, 0.0, g.sortieSlidePos(), 1e-6)

	// No legacy ◀ / ▶ arrow buttons exist.
	for _, b := range g.buttons {
		assert.NotEqual(t, "◀", b.label)
		assert.NotEqual(t, "▶", b.label)
	}

	// Clicking right-edge peeking drawer triggers math.Sin(0..90°) morph toward Page 1.
	g.pressLabel("관리 화면")
	require.Equal(t, 1, g.party.sortiePage)
	draw(sortieSlideDur / 2)
	mid := g.sortieSlidePos()
	assert.InDelta(t, math.Sin(math.Pi/4), mid, 0.05)

	// Mid-morph frames render cleanly in both landscape and portrait.
	draw(sortieSlideDur / 4)

	// After morph finishes, Page 1 is settled and attached drawer lip returns to 편성.
	draw(sortieSlideDur)
	assert.InDelta(t, 1.0, g.sortieSlidePos(), 1e-6)
	require.True(t, slices.ContainsFunc(g.buttons, func(b button) bool { return b.label == "편성 화면" }))

	// Clicking drawer lip tucks the detail panel back to Page 0.
	g.pressLabel("편성 화면")
	require.Equal(t, 0, g.party.sortiePage)
	draw(sortieSlideDur + 0.05)
	assert.InDelta(t, 0.0, g.sortieSlidePos(), 1e-6)

	// Portrait peeking bottom drawer also toggles cleanly between Page 0 and Page 1.
	g.S.Settings.UIScale = 160
	g.fit(1080, 2400)
	dstP := ebiten.NewImage(1080, 2400)
	defer dstP.Deallocate()
	g.advance(1.0 / 60)
	g.Draw(dstP)
	require.True(t, slices.ContainsFunc(g.buttons, func(b button) bool { return b.label == "관리 화면" }))
	g.pressLabel("관리 화면")
	require.Equal(t, 1, g.party.sortiePage)
	g.advance(sortieSlideDur / 2)
	g.Draw(dstP)
	g.advance(sortieSlideDur)
	g.Draw(dstP)
	require.True(t, slices.ContainsFunc(g.buttons, func(b button) bool { return b.label == "편성 화면" }))
	g.pressLabel("편성 화면")
	require.Equal(t, 0, g.party.sortiePage)
}

func TestStoryManagementDeputy(t *testing.T) {
	d, err := NewDemo("../..", DemoOptions{Name: "story-farewell"})
	require.NoError(t, err)
	g := d.g
	defer g.Close()
	g.fit(1280, 850)
	dst := ebiten.NewImage(1280, 850)
	defer dst.Deallocate()

	result := g.request(session.Request{Op: "command", Command: core.Command{Kind: "next"}})
	require.True(t, result.OK, result.Error)
	require.Equal(t, "c13-wait-zhaoyun", g.S.View().Node)
	result = g.request(session.Request{Op: "command", Command: core.Command{Kind: "learn", Actor: "liubei", Trait: "deputy_appoint"}})
	require.True(t, result.OK, result.Error)
	g.selected = "liubei"
	g.Draw(dst)
	g.pressLabel("관리")
	require.Equal(t, "party", g.overlay())
	g.Draw(dst)
	g.pressLabel("부관")
	require.Equal(t, 3, g.party.tab)
	g.Draw(dst)
	g.deputyPick = "jianyong"
	g.Draw(dst)
	g.pressLabel("부관 임명")
	require.Equal(t, "jianyong", g.officer(g.S.View(), "liubei").Deputy)
	g.Draw(dst)
	g.pressLabel("부관 해임")
	assert.Empty(t, g.officer(g.S.View(), "liubei").Deputy)

	require.NotContains(t, g.S.View().Deployment, "jianyong")
	result = g.request(session.Request{Op: "command", Command: core.Command{Kind: "learn", Actor: "jianyong", Trait: "deputy_appoint"}})
	require.True(t, result.OK, result.Error)
	g.selected = "jianyong"
	g.Draw(dst)
	g.deputyPick = "guanyu"
	g.Draw(dst)
	g.pressLabel("부관 임명")
	assert.Equal(t, "guanyu", g.officer(g.S.View(), "jianyong").Deputy)
}
