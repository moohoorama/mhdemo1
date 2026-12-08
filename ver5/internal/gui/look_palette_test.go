package gui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"srpg/internal/content"
)

func TestCharacterPaletteOverridesOfficerPalette(t *testing.T) {
	g := battleController(t)
	f := g.S.Data.Factions["wei"]
	f.OfficerPalette = map[string]content.Colors{
		"themeA":    {"#2a2a30", "#18181c", "#0c0c10"},
		"horseSkin": {"#565462", "#383642", "#201f27"},
	}
	g.S.Data.Factions["wei"] = f
	look := content.Look{Palette: map[string]content.Colors{"themeA": {"#ffffff"}}}
	pal := g.palette("wei*", look)
	assert.Equal(t, colorsOf(look.Palette["themeA"]), pal["themeA"], "character's own palette takes priority over faction OfficerPalette")
	assert.Equal(t, colorsOf(f.OfficerPalette["horseSkin"]), pal["horseSkin"], "unset groups still inherit faction OfficerPalette")
	assert.Equal(t, colorsOf(look.Palette["themeA"]), g.palette("wei", look)["themeA"])
}
