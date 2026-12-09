package gui

import (
	"image"
	"slices"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func difficultyScreen(t *testing.T, sc image.Point, debug bool) (*Game, func()) {
	t.Helper()
	setPointer(t)
	d, err := NewDemo("../..", DemoOptions{Name: "title"})
	require.NoError(t, err)
	g := d.g
	g.Debug = debug
	g.fit(float64(sc.X), float64(sc.Y))
	cursorPos = func() (int, int) { return -1 << 20, -1 << 20 }
	dst := ebiten.NewImage(sc.X, sc.Y)
	t.Cleanup(dst.Deallocate)
	draw := func() {
		g.advance(1.0 / 60)
		g.Draw(dst)
	}
	g.openOverlay("difficulty")
	draw()
	require.Equal(t, "difficulty", g.overlay())
	return g, draw
}

func TestDifficultyWindowFixedLayoutAndSeedPickers(t *testing.T) {
	for _, sc := range []image.Point{{1280, 850}, {2400, 1080}} {
		t.Run(sc.String(), func(t *testing.T) {
			g, draw := difficultyScreen(t, sc, false)
			require.False(t, g.randMode)

			// Enemy randomization toggle is debug-only and must not appear in normal play.
			for _, b := range g.buttons {
				assert.NotEqual(t, "적 장수도 랜덤", b.label)
			}

			beforeButtons := make([]image.Rectangle, len(g.buttons))
			for i, b := range g.buttons {
				beforeButtons[i] = b.rect
			}
			toggleRect := buttonRect(t, g, "특성 랜덤 모드")
			closeRect := buttonRect(t, g, "닫기")

			// Turning on random mode must NOT resize the window or move any button.
			pressButtonAt(g, toggleRect)
			draw()
			assert.True(t, g.randMode)
			assert.Equal(t, toggleRect, buttonRect(t, g, "특성 랜덤 모드"))
			assert.Equal(t, closeRect, buttonRect(t, g, "닫기"))
			for i := 0; i < len(g.difficulties()); i++ {
				assert.Equal(t, beforeButtons[i], g.buttons[i].rect, "difficulty button %d stayed put", i)
			}
			for _, b := range g.buttons {
				assert.NotEqual(t, "적 장수도 랜덤", b.label)
			}

			// Pick place via seed_place overlay (switch layer to landmark & region to jing).
			pressButtonAt(g, buttonRect(t, g, "위치"))
			draw()
			require.Equal(t, "seed_place", g.overlay())
			layers := g.S.Data.RandomSeeds.PlaceLayers
			regions := g.S.Data.RandomSeeds.PlaceRegions
			if g.seedPick.placeLayer != layers[3].ID {
				pressButtonAt(g, buttonRect(t, g, layers[3].Name))
				draw()
			}
			if g.seedPick.placeRegion != regions[5].ID {
				pressButtonAt(g, buttonRect(t, g, regions[5].Name))
				draw()
			}
			for range 30 {
				draw()
			}
			var targetPlace string
			for _, p := range g.S.Data.RandomSeeds.Places {
				if p.Layer == layers[3].ID && p.Region == regions[5].ID {
					targetPlace = p.Name
					break
				}
			}
			require.NotEmpty(t, targetPlace)
			pressButtonAt(g, buttonRect(t, g, targetPlace))
			draw()
			assert.Equal(t, "difficulty", g.overlay())
			assert.Equal(t, targetPlace, g.randPlace)

			// Pick adjective via seed_adj overlay.
			pressButtonAt(g, buttonRect(t, g, "형용사"))
			draw()
			require.Equal(t, "seed_adj", g.overlay())
			cats := g.S.Data.RandomSeeds.AdjectiveCategories
			if g.seedPick.adjCat != cats[1].ID {
				pressButtonAt(g, buttonRect(t, g, cats[1].Name))
				draw()
			}
			targetAdj := g.S.Data.RandomSeeds.Adjectives[16].Name
			pressButtonAt(g, buttonRect(t, g, targetAdj))
			draw()
			assert.Equal(t, "difficulty", g.overlay())
			assert.Equal(t, targetAdj, g.randAdj)

			// Pick officer via seed_officer overlay: verify ascending name order & name-only buttons.
			pressButtonAt(g, buttonRect(t, g, "장수"))
			draw()
			require.Equal(t, "seed_officer", g.overlay())
			facs := g.S.Data.RandomSeeds.OfficerFactions
			roles := g.S.Data.RandomSeeds.OfficerRoles
			if g.seedPick.officerFaction != facs[0].ID {
				pressButtonAt(g, buttonRect(t, g, facs[0].Name))
				draw()
			}
			if g.seedPick.officerRole != roles[2].ID {
				pressButtonAt(g, buttonRect(t, g, roles[2].Name))
				draw()
			}
			var want []string
			for _, o := range g.S.Data.RandomSeeds.Officers {
				if o.Faction == facs[0].ID && o.Role == roles[2].ID {
					want = append(want, o.Name)
				}
			}
			slices.SortFunc(want, func(a, b string) int { return seedNameCollator.CompareString(a, b) })
			require.NotEmpty(t, want)
			// Verify displayed officer buttons appear in ascending name order.
			var got []string
			for _, b := range g.buttons {
				if slices.Contains(want, b.label) {
					got = append(got, b.label)
				}
			}
			// Selected officer omits clickable button in choiceBtn, so verify relative ascending order of clickable buttons.
			for i := 1; i < len(got); i++ {
				assert.LessOrEqual(t, seedNameCollator.CompareString(got[i-1], got[i]), 0, "expected ascending order: %v", got)
			}
			pickOfficer := got[0]
			pressButtonAt(g, buttonRect(t, g, pickOfficer))
			draw()
			assert.Equal(t, "difficulty", g.overlay())
			assert.Equal(t, pickOfficer, g.randOfficer)

			// Start campaign and verify exact composed seed & Enemies=false in non-debug mode.
			pressButtonAt(g, g.buttons[2].rect) // 3rd difficulty ("normal")
			require.NotNil(t, g.S.Engine)
			snap := g.S.Engine.Snapshot()
			assert.Equal(t, "normal", snap.Difficulty)
			assert.Equal(t, targetPlace+" "+targetAdj+" "+pickOfficer, snap.Random.Seed)
			assert.False(t, snap.Random.Enemies)
		})
	}

	t.Run("debug mode exposes enemy randomizer toggle", func(t *testing.T) {
		g, draw := difficultyScreen(t, image.Pt(1280, 850), true)
		pressButtonAt(g, buttonRect(t, g, "특성 랜덤 모드"))
		draw()
		pressButtonAt(g, buttonRect(t, g, "적 장수도 랜덤"))
		draw()
		assert.True(t, g.randEnemies)
		assert.True(t, g.currentRandomOptions().Enemies)
	})
}
