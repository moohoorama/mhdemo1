package gui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"srpg/internal/session"
)

// A shop's keeper and door always wear a shop's colour, whatever it sells and whichever guides are off: a tavern of
// beans and liquor once stayed grey beside a tool shop marked yellow for its horse.
func TestShopPlateIsNeverGrey(t *testing.T) {
	d, err := NewDemo("../..", DemoOptions{Name: "mapfx"})
	require.NoError(t, err)
	g := d.g
	require.True(t, g.send(session.Request{Op: "jump", Seed: 1, Node: "c20-walk"}).OK)
	require.NotNil(t, g.S.Engine.ExploreFile(), "the walk opens with a scene on its own map")
	o := g.S.View()

	t.Run("every shop in the data, with every guide on and off", func(t *testing.T) {
		for _, off := range []bool{false, true} {
			g.S.Settings.NoGearGuide, g.S.Settings.NoNewGuide, g.S.Settings.NoSealGuide = off, off, off
			for id := range g.S.Data.Shops {
				assert.NotEqual(t, plateDim, g.shopPlate(o, id), "shop %s, guides off %v", id, off)
			}
		}
		g.S.Settings.NoGearGuide, g.S.Settings.NoNewGuide, g.S.Settings.NoSealGuide = false, false, false
	})

	t.Run("the 망탕산 tavern keeper's plate", func(t *testing.T) {
		keeper := ""
		g.explore = &exploreWalk{}
		for area, a := range g.S.Engine.ExploreFile().Areas {
			for key, p := range a.People {
				if p.Shop == "mangdang" {
					g.explore.area, keeper = area, key
				}
			}
		}
		require.NotEmpty(t, keeper, "no tavern on the 20th chapter's walk")
		_, people := g.exploreGuide()
		assert.NotEqual(t, plateDim, people[keeper])
	})
}
