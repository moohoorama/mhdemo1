package content

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// classPools is the classified trait draft (_newfeature.md section 2) as the data bundle teaches it.
var classPools = map[string][]string{
	"light_infantry":     {"diagonal", "fire", "brace_prep"},
	"heavy_infantry":     {"deputy_appoint", "iron_armor", "shield_art", "formation_guard", "castle_footing"},
	"guards":             {"castle_defense", "siegecraft", "composure", "castle_mind", "defense_increase", "hold_ground"},
	"pikeman":            {"deputy_appoint", "long_spear", "siegecraft", "assist", "suppressing_shot"},
	"chariot":            {"vital_strike", "impact", "mobile_attack", "mobile_guard", "charge", "trample", "defense_increase"},
	"light_cavalry":      {"dash", "accuracy_up", "grass_footing"},
	"heavy_cavalry":      {"deputy_appoint", "counter_ward", "magic_ward", "melee_ward", "charge_strike"},
	"royal_guard":        {"diagonal", "armor_pierce", "surrounded_defense", "impact", "vital_strike", "attack_increase"},
	"horse_archer":       {"deputy_appoint", "suppressing_shot", "aim_prep", "mounted_shot", "close_shot"},
	"horse_crossbow":     {"reload_prep", "fire_arrow_art", "rapid_art", "agility_increase", "armor_pierce"},
	"archer":             {"evade_up", "accuracy_up", "aim_prep", "snipe_prep"},
	"crossbow":           {"deputy_appoint", "water", "fire_arrow_art", "reload_prep", "highland_shot"},
	"repeating_crossbow": {"rapid_art", "penetrate_art", "range_power", "dense_fire", "double_power"},
	"catapult":           {"siegecraft", "cross_strike", "morale_increase", "stone_mark", "emplaced_reach"},
	"bandit":             {"counter_art", "earth", "plunder"},
	"ruffian":            {"deputy_appoint", "venom", "ambush_crit", "diagonal", "first_aid", "mountain_footing"},
	"pugilist":           {"deputy_appoint", "diagonal", "first_aid", "drain", "water_footing"},
	"turban":             {"counter_art", "earth"},
	"scholar":            {"fire", "relief", "foresight"},
}

func TestClassPoolsFollowTraitDesign(t *testing.T) {
	d, err := Load("../../assets/data")
	if err != nil {
		t.Fatal(err)
	}
	for class, want := range classPools {
		got := slices.Clone(d.Classes[class].Pool)
		slices.Sort(got)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("%s teaches %v, want %v", class, got, want)
		}
	}
	for _, class := range []string{"staff_officer", "orator", "clerk"} {
		if !slices.Contains(d.Classes[class].Pool, "deputy_appoint") {
			t.Errorf("%s cannot learn deputy_appoint", class)
		}
	}
}

func TestEveryLearnableSkillTraitOpensASkill(t *testing.T) {
	d, err := Load("../../assets/data")
	if err != nil {
		t.Fatal(err)
	}
	opens := map[string]bool{}
	for _, s := range d.Skills {
		for _, trait := range s.Requires {
			opens[trait] = true
		}
	}
	for _, class := range classPools {
		for _, trait := range class {
			if d.Traits[trait].Cost < 1 {
				t.Errorf("%s is not learnable", trait)
			}
		}
	}
	for _, trait := range []string{"guard_prep", "brace_prep", "first_aid", "focus", "spirit_prep", "inspire_prep", "extend_prep", "stance_prep",
		"ambition", "snipe_prep", "aim_prep", "fire_arrow_art", "reload_prep", "rapid_art", "penetrate_art"} {
		if !opens[trait] {
			t.Errorf("trait %s opens no skill", trait)
		}
	}
}

func TestFarSightIsHuangZhongsOwn(t *testing.T) {
	d, err := Load("../../assets/data")
	require.NoError(t, err)
	for id, c := range d.Classes {
		assert.NotContains(t, c.AllPool(), "far_sight", id)
	}
	for id, c := range d.Characters {
		if id != "huangzhong" {
			assert.NotContains(t, c.Traits, "far_sight", id)
			assert.NotContains(t, c.Learn, "far_sight", id)
		}
	}
	assert.Contains(t, d.Characters["huangzhong"].Traits, "far_sight")
	assert.Equal(t, "horse_crossbow", d.Characters["huangzhong"].Class)
}
