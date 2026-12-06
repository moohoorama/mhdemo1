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

func TestWeatherFogVisionAndAmbush(t *testing.T) {
	e := battle(t)
	e.state.Weather = "fog"
	e.state.FogVision = 3
	// Keep only hero (ally) and boss (enemy) on open grass
	hero := e.unit("hero")
	boss := e.unit("boss")
	require.NotNil(t, hero)
	require.NotNil(t, boss)
	for _, id := range keys(e.unitIDs) {
		if id != "hero" && id != "boss" {
			e.unit(id).HP = 0
		}
	}
	hero.X, hero.Y = 2, 3
	boss.X, boss.Y = 6, 3 // Manhattan distance 4 > 3 -> hidden

	assert.True(t, e.unitHidden(boss), "enemy at distance 4 should be hidden in 3-tile fog")

	// Move 1 step closer (to 3, 3): distance becomes 3, but BEFORE waiting vision stays at (2, 3)!
	apply(t, e, Command{Kind: "move", Actor: "hero", X: 3, Y: 3})
	assert.True(t, e.unitHidden(e.unit("boss")), "vision must not update before waiting")

	// Wait -> vision updates to (3, 3), revealing boss at (6, 3) (dist 3 <= 3)
	apply(t, e, Command{Kind: "wait", Actor: "hero"})
	assert.False(t, e.unitHidden(e.unit("boss")), "waiting updates vision and reveals enemy within 3 tiles")

	// Now test ambush collision: reset turn, place hidden enemy at (6, 3), hero at (2, 3) with enough move to reach (6, 3)
	hero = e.unit("hero")
	boss = e.unit("boss")
	hero.X, hero.Y = 2, 3
	hero.Moved, hero.Acted, hero.Done, hero.MovedFrom = false, false, false, nil
	hero.Status["speed"] = Status{Turns: 2, Value: 3}
	boss.X, boss.Y = 6, 3
	require.True(t, e.unitHidden(boss))

	// Move directly onto the hidden enemy's cell (6, 3) -> stops right before boss (dist 1), becomes confused, action ends
	apply(t, e, Command{Kind: "move", Actor: "hero", X: 6, Y: 3})
	hero = e.unit("hero")
	boss = e.unit("boss")
	assert.Equal(t, 1, dist(hero.X, hero.Y, boss.X, boss.Y), "must stop on the cell right before the hidden enemy")
	assert.True(t, hero.Done)
	assert.Greater(t, hero.Status["confusion"].Turns, 0, "bumping into hidden enemy in fog causes confusion")
	assert.False(t, e.unitHidden(boss), "ambushing enemy is now revealed next to the confused ally")
}
