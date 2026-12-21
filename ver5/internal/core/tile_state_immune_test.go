package core

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"srpg/internal/content"
)

func TestIgnoreTileStateAndFireproofRobe(t *testing.T) {
	d, err := content.Load("../../assets/data")
	require.NoError(t, err)
	robe, ok := d.Equipment["fireproof_robe"]
	require.True(t, ok, "fireproof_robe must exist")
	assert.Equal(t, "armor", robe.Slot)
	assert.Equal(t, "any", robe.Type)
	assert.Contains(t, robe.Traits, "fire_star")

	// 1. Embers (e), puddles (w), rubble (r), and impassable flames (F) with rough_terrain (route_map)
	h := v6Arena(t)
	h.ground(2, 5, "l-e") // embers
	h.ground(3, 5, "l-w") // puddle
	h.ground(4, 5, "l-r") // rubble
	h.ground(5, 5, "l-F") // flame (impassable)

	h.place("scout", v6Unit{Class: "light_cavalry", X: 2, Y: 5, Equip: []string{"route_map"}})
	h.place("plain", v6Unit{Class: "light_cavalry", X: 2, Y: 6})
	h.ground(2, 6, "l-e")

	// Ember turn-start damage ignored by rough_terrain (ignore_tile_state) even with erosion
	h.status("scout", "erosion", 3, 2)
	assert.Equal(t, 0, h.e.GroundTollAt("scout", 2, 5), "rough_terrain ignores ember burn even under erosion")
	assert.Greater(t, h.e.GroundTollAt("plain", 2, 6), 0, "unit without rough_terrain takes ember burn")

	// Puddle (-0.1 shift, Cost 3) and rubble (Cost 2) ignored; flame (Cost 0) stays impassable
	assert.Equal(t, 1, v6dStepCost(h, "scout", 3, 5), "rough_terrain ignores puddle move cost")
	assert.InDelta(t, 1.0, v6dFactor(h, "scout", 3, 5), 1e-9, "rough_terrain ignores puddle -0.1 factor shift")
	assert.Equal(t, 3, v6dStepCost(h, "plain", 3, 5), "cavalry without rough_terrain pays puddle cost 3")
	assert.InDelta(t, 0.9, v6dFactor(h, "plain", 3, 5), 1e-9, "cavalry without rough_terrain takes puddle -0.1 factor shift")
	assert.Equal(t, 1, v6dStepCost(h, "scout", 4, 5), "rough_terrain ignores rubble move cost")
	assert.Equal(t, 0, v6dStepCost(h, "scout", 5, 5), "flames remain impassable even with rough_terrain")

	// 2. Real B40R stage: Lu Xun wears ExtraEquipment fireproof_robe while keeping weapon & accessory
	var b40rIdx = -1
	for i, st := range d.Stages {
		if st.ID == "B40R" {
			b40rIdx = i
			break
		}
	}
	require.GreaterOrEqual(t, b40rIdx, 0, "B40R stage must exist")
	real := New(d, 1)
	real.state.Stage = b40rIdx
	sp := content.Spawn{
		Character:      "luxun",
		X:              6,
		Y:              10,
		Rank:           "commander",
		Policy:         "assault",
		Facing:         "SE",
		Faction:        "wu",
		ExtraEquipment: []string{"fireproof_robe"},
	}
	u := real.spawn("luxun", sp.Character, "enemy", sp.X, sp.Y, sp)
	require.NotNil(t, u)
	c := real.char(u.Character)
	require.NotNil(t, c)
	assert.Equal(t, "fireproof_robe", c.Equipment["armor"], "ExtraEquipment sets armor slot to fireproof_robe")
	assert.NotEmpty(t, c.Equipment["weapon"], "ExtraEquipment preserves Lu Xun's default weapon")
	assert.NotEmpty(t, c.Equipment["accessory"], "ExtraEquipment preserves Lu Xun's default accessory")
	assert.True(t, real.has(u, content.FxEmberImmune), "Lu Xun wearing fireproof_robe has 화덕성군 ember immunity")
}
