package core

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"srpg/internal/content"
)

func TestWeatherSpellModifiers(t *testing.T) {
	e := battle(t)
	u, v := e.unit("hero"), e.unit("boss")
	require.NotNil(t, u)
	require.NotNil(t, v)
	e.data.Rules.ElementTerrain = nil

	fire := content.Skill{Kind: content.KindMagic, Coeff: 1, Element: "fire"}
	water := content.Skill{Kind: content.KindMagic, Coeff: 1, Element: "water"}

	e.state.Weather = ""
	baseFire := e.damage(u, v, fire)
	baseWater := e.damage(u, v, water)

	e.state.Weather = "rain"
	assert.InDelta(t, baseFire*0.70, e.damage(u, v, fire), 1e-6, "rain fire -30%")
	assert.InDelta(t, baseWater*1.30, e.damage(u, v, water), 1e-6, "rain water +30%")

	e.state.Weather = "wind"
	assert.InDelta(t, baseFire*1.30, e.damage(u, v, fire), 1e-6, "wind fire +30%")
	assert.InDelta(t, baseWater, e.damage(u, v, water), 1e-6, "wind water unchanged")

	e.state.Weather = "snow"
	assert.InDelta(t, baseFire, e.damage(u, v, fire), 1e-6, "snow fire unchanged")
	assert.InDelta(t, baseWater*1.15, e.damage(u, v, water), 1e-6, "snow water +15%")
}

func TestWeatherWindRangedHitPenalty(t *testing.T) {
	e := battle(t)
	u, v := e.unit("archer"), e.unit("boss")
	if u == nil {
		u = e.unit("hero")
	}
	require.NotNil(t, u)
	require.NotNil(t, v)
	v.X, v.Y = u.X+2, u.Y
	ranged := content.Skill{Kind: content.KindPhysical, Mode: content.ModeRanged, Min: 2, Max: 3, Hit: 85}
	melee := content.Skill{Kind: content.KindPhysical, Mode: content.ModeMelee, Min: 1, Max: 1, Hit: 85}

	e.state.Weather = ""
	baseRanged := e.hitChance(u, v, ranged)
	v.X, v.Y = u.X+1, u.Y
	baseMelee := e.hitChance(u, v, melee)

	e.state.Weather = "wind"
	v.X, v.Y = u.X+2, u.Y
	windRanged := e.hitChance(u, v, ranged)
	v.X, v.Y = u.X+1, u.Y
	windMelee := e.hitChance(u, v, melee)

	assert.InDelta(t, math.Max(e.data.Rules.HitFloor, baseRanged-15), windRanged, 1e-6, "wind ranged hit -15%")
	assert.InDelta(t, baseMelee, windMelee, 1e-6, "wind melee hit unchanged")
}

func TestWeatherSnowMovementPenalty(t *testing.T) {
	e := battle(t)
	u := e.unit("hero")
	require.NotNil(t, u)

	e.state.Weather = ""
	base := e.movement(u)
	require.Greater(t, base, 1)

	e.state.Weather = "snow"
	assert.Equal(t, base-1, e.movement(u), "snow reduces movement by 1 for all classes")
}

func TestWeatherRainHalvesFireDuration(t *testing.T) {
	e := battle(t)
	e.state.Weather = "rain"
	e.state.TileStates = []TileState{{X: 3, Y: 3, State: "e", Turns: 4}}

	e.ageTerrain()
	require.Len(t, e.state.TileStates, 1)
	assert.Equal(t, 2, e.state.TileStates[0].Turns, "rain ticks fire down by 2 per round")

	e.ageTerrain()
	assert.Equal(t, byte('s'), e.Cell(3, 3).State, "fire burns out to soot after 2 rounds instead of 4")
}

func TestWeatherWindSpreadsFireDownwind(t *testing.T) {
	cases := []struct {
		dir    string
		dx, dy int
	}{
		{"E", -1, 0},
		{"S", 0, -1},
		{"W", 1, 0},
		{"N", 0, 1},
	}
	for _, tc := range cases {
		t.Run("dir_"+tc.dir, func(t *testing.T) {
			e := battle(t)
			e.state.Weather = "wind"
			e.state.WindDir = tc.dir
			st := e.data.Stages[e.state.Stage]
			// Find a grass cell surrounded by grass on all 4 cardinal sides
			fx, fy := -1, -1
			for y := 2; y < st.Height-2 && fx < 0; y++ {
				for x := 2; x < st.Width-2; x++ {
					if e.Cell(x, y).Ground == 'g' &&
						e.Cell(x-1, y).Ground == 'g' && e.Cell(x+1, y).Ground == 'g' &&
						e.Cell(x, y-1).Ground == 'g' && e.Cell(x, y+1).Ground == 'g' {
						fx, fy = x, y
						break
					}
				}
			}
			require.GreaterOrEqual(t, fx, 0)
			// Source is a blocking flame ("F"); spread must produce ember ("e") only in the exact downwind cell
			e.state.TileStates = []TileState{{X: fx, Y: fy, State: "F", Turns: 12}}

			spread := false
			for i := 0; i < 12; i++ {
				e.ageTerrain()
				if e.Cell(fx+tc.dx, fy+tc.dy).State == 'e' {
					spread = true
					break
				}
			}
			assert.True(t, spread, "wind %s should spread ember ('e') to downwind cell (%+d,%+d)", tc.dir, tc.dx, tc.dy)
			// Verify flame never spread as blocking 'F' and never spread upwind/sideways
			for _, other := range cases {
				if other.dir == tc.dir {
					assert.NotEqual(t, byte('F'), e.Cell(fx+other.dx, fy+other.dy).State, "wind spread must produce ember 'e', never flame 'F'")
				} else {
					assert.Equal(t, byte(content.NoLayer), e.Cell(fx+other.dx, fy+other.dy).State, "wind %s must not spread to (%+d,%+d)", tc.dir, other.dx, other.dy)
				}
			}
		})
	}
}

func TestWeatherFogIsVisualOnly(t *testing.T) {
	e := battle(t)
	e.state.Weather = "fog"
	e.state.FogVision = 3
	hero := e.unit("hero")
	boss := e.unit("boss")
	require.NotNil(t, hero)
	require.NotNil(t, boss)
	hero.X, hero.Y = 2, 3
	boss.X, boss.Y = 6, 3

	assert.True(t, e.fogVisible(boss.X, boss.Y), "fog is visual-only; all cells stay visible")
	assert.False(t, e.unitHidden(boss), "fog is visual-only; enemies are never hidden")
}
