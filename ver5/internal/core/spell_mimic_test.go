package core

import (
	"testing"

	"srpg/internal/content"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSpellMimic(t *testing.T) {
	e, a, b := arena(t)
	e.data.Traits["spell_mimic"] = content.Trait{
		Name: "책략모방", Kind: "talent", Tone: "craft", Cost: 1200,
		Effects: map[string]float64{content.FxSpellMimic: 1},
	}
	e.data.Traits["enemy_fire_t"] = content.Trait{Kind: "strategy"}
	e.data.Traits["ally_heal_t"] = content.Trait{Kind: "strategy"}
	e.data.Traits["phys_t"] = content.Trait{Kind: "tactic"}
	e.data.Traits["martial_t"] = content.Trait{Kind: "tactic"}

	e.data.Skills["mimic_fire"] = content.Skill{
		Name: "초열", Kind: content.KindMagic, Mode: content.ModeAny, Shape: content.ShapeSingle,
		Element: "fire", Cost: 10, Hit: 100, Min: 1, Max: 4, Coeff: 1, Sure: true, Requires: []string{"enemy_fire_t"},
	}
	e.data.Skills["mimic_heal"] = content.Skill{
		Name: "소보급", Kind: content.KindHeal, Mode: content.ModeAny, Shape: content.ShapeSingle,
		Effect: "heal", Cost: 10, Hit: 100, Max: 3, Coeff: 1.5, Requires: []string{"ally_heal_t"},
	}
	e.data.Skills["mimic_phys"] = content.Skill{
		Name: "무쌍", Kind: content.KindPhysical, Mode: content.ModeMelee, Shape: content.ShapeSingle,
		Cost: 10, Hit: 100, Min: 1, Max: 1, Coeff: 1, Requires: []string{"phys_t"},
	}
	e.data.Skills["mimic_martial"] = content.Skill{
		Name: "장전", Tab: content.TabMartial, Kind: content.KindBuff, Mode: content.ModeSelf, Shape: content.ShapeSingle,
		Effect: "attack", Cost: 10, Hit: 100, Duration: 3, Requires: []string{"martial_t"},
	}

	// Give hero 책략모방, boss (orthogonal enemy) mimic_fire + mimic_phys + mimic_martial,
	// and another unit (ally) mimic_heal.
	a.MP = 200
	with(e, a.Character, "spell_mimic")
	with(e, b.Character, "enemy_fire_t", "phys_t", "martial_t")
	b.X, b.Y = a.X+1, a.Y // orthogonal distance 1

	ally2 := e.unit("troop#1")
	require.NotNil(t, ally2)
	ally2.Faction = "ally"
	ally2.HP = 100
	ally2.X, ally2.Y = a.X, a.Y+1 // orthogonal distance 1
	with(e, ally2.Character, "ally_heal_t")

	// Orthogonal enemy & ally stratagems are mimicked; physical & martial-tab skills are not
	skills := e.unitSkills(a)
	assert.Contains(t, skills, "mimic_fire", "copies adjacent enemy stratagem")
	assert.Contains(t, skills, "mimic_heal", "copies adjacent ally stratagem")
	assert.NotContains(t, skills, "mimic_phys", "does not copy physical skills")
	assert.NotContains(t, skills, "mimic_martial", "does not copy martial-tab skills")

	// Diagonal neighbor is NOT copied
	ally2.X, ally2.Y = a.X+1, a.Y+1 // Manhattan dist 2 (diagonal)
	assert.NotContains(t, e.unitSkills(a), "mimic_heal", "diagonal neighbor is not copied")

	// Actually cast the mimicked enemy fire spell on boss
	hpBefore := b.HP
	apply(t, e, Command{Kind: "skill", Actor: "hero", Target: "boss", Skill: "mimic_fire"})
	assert.Less(t, e.unit("boss").HP, hpBefore, "mimicked stratagem executes cleanly")
}
