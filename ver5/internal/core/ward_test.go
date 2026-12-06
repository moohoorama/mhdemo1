package core

import (
	"testing"

	"srpg/internal/content"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWardPhysicalAndMagic(t *testing.T) {
	addWardSkills := func(e *Engine) {
		e.data.Traits["ward_physical"] = content.Trait{Name: "방호", Kind: "strategy", Tone: "guard"}
		e.data.Traits["ward_magic"] = content.Trait{Name: "방책", Kind: "strategy", Tone: "guard"}
		e.data.Traits["lasting_buffs"] = content.Trait{Name: "강화 연장", Kind: "talent", Tone: "craft", Effects: map[string]float64{content.FxBuffExtend: 3}}
		e.data.Skills["ward_physical"] = content.Skill{
			Name: "방호", Kind: content.KindBuff, Mode: content.ModeAny, Shape: content.ShapeSingle,
			Effect: "ward_physical", Cost: 26, Hit: 100, Max: 3, Duration: 2, Requires: []string{"ward_physical"},
		}
		e.data.Skills["ward_magic"] = content.Skill{
			Name: "방책", Kind: content.KindBuff, Mode: content.ModeAny, Shape: content.ShapeSingle,
			Effect: "ward_magic", Cost: 30, Hit: 100, Max: 3, Duration: 2, Requires: []string{"ward_magic"},
		}
	}

	t.Run("stacking and lasting_buffs duration", func(t *testing.T) {
		e, a, _ := arena(t)
		addWardSkills(e)
		a.MP = 200
		with(e, a.Character, "ward_physical", "ward_magic")

		apply(t, e, Command{Kind: "skill", Actor: "hero", Target: "hero", Skill: "ward_physical"})
		a = e.unit("hero")
		a.Acted, a.Done = false, false
		apply(t, e, Command{Kind: "skill", Actor: "hero", Target: "hero", Skill: "ward_magic"})
		a = e.unit("hero")
		assert.Equal(t, 2, a.Status["ward_physical"].Turns, "default 1 enemy turn = Duration 2")
		assert.Equal(t, 2, a.Status["ward_magic"].Turns, "both wards stack independently")

		with(e, a.Character, "lasting_buffs")
		a.Acted, a.Done = false, false
		apply(t, e, Command{Kind: "skill", Actor: "hero", Target: "hero", Skill: "ward_physical"})
		a = e.unit("hero")
		assert.Equal(t, 5, a.Status["ward_physical"].Turns, "lasting_buffs extends to Duration 5 (4 enemy turns)")
	})

	t.Run("ward_physical blocks 1 physical hit and keeps ward_magic", func(t *testing.T) {
		e, a, b := arena(t)
		b.Status["ward_physical"] = Status{Turns: 2}
		b.Status["ward_magic"] = Status{Turns: 2}
		hp := b.HP

		require.Zero(t, e.hitChance(a, b, e.basic()))
		r := apply(t, e, Command{Kind: "attack", Actor: "hero", Target: "boss"})
		b = e.unit("boss")
		assert.Equal(t, hp, b.HP, "physical blow blocked")
		assert.Zero(t, b.Status["ward_physical"].Turns, "ward_physical consumed")
		assert.Equal(t, 2, b.Status["ward_magic"].Turns, "ward_magic untouched")
		assert.Contains(t, r.Events, Event{Kind: "miss", Actor: "hero", Target: "boss", Text: "ward_physical"})
	})

	t.Run("ward_physical blocks only 1st hit of 2-strike ranged skill", func(t *testing.T) {
		e, a, b := arena(t)
		e.data.Traits["rapid_art"] = content.Trait{Kind: "tactic"}
		e.data.Skills["rapid_fire"] = content.Skill{
			Name: "연발", Kind: content.KindPhysical, Mode: content.ModeRanged, Shape: content.ShapeSingle,
			Cost: 10, Hit: 100, Min: 1, Max: 3, Coeff: 1, Strikes: 2, Requires: []string{"rapid_art"},
		}
		cl := e.data.Classes[e.char("hero").Class]
		cl.Attack = "ranged"
		cl.Range = 3
		e.data.Classes[e.char("hero").Class] = cl
		with(e, a.Character, "rapid_art")
		a.MP = 100
		b.X = a.X + 2
		b.Status["ward_physical"] = Status{Turns: 2}
		hp := b.HP

		r := apply(t, e, Command{Kind: "skill", Actor: "hero", Target: "boss", Skill: "rapid_fire"})
		b = e.unit("boss")
		assert.Zero(t, b.Status["ward_physical"].Turns, "consumed on 1st strike")
		assert.Less(t, b.HP, hp, "2nd strike lands after ward_physical is consumed")
		assert.Contains(t, r.Events, Event{Kind: "miss", Actor: "hero", Target: "boss", Text: "ward_physical"})
	})

	t.Run("ward_magic blocks hostile damage, confusion, and mixed debuff but not friendly heal", func(t *testing.T) {
		e, a, b := arena(t)
		e.data.Traits["fire_t"] = content.Trait{Kind: "strategy"}
		e.data.Skills["test_fire"] = content.Skill{
			Name: "초열", Kind: content.KindMagic, Mode: content.ModeAny, Shape: content.ShapeSingle,
			Element: "fire", Cost: 10, Hit: 100, Min: 1, Max: 4, Coeff: 1, Sure: true, Requires: []string{"fire_t"},
		}
		e.data.Skills["test_confuse"] = content.Skill{
			Name: "혼란", Kind: content.KindStatus, Mode: content.ModeAny, Shape: content.ShapeSingle,
			Effect: "confusion", Cost: 10, Hit: 100, Min: 1, Max: 4, Duration: 1, Sure: true, Requires: []string{"fire_t"},
		}
		e.data.Skills["test_mixed"] = content.Skill{
			Name: "팔진도", Kind: content.KindMixed, Mode: content.ModeAny, Shape: content.ShapeSingle,
			Effect: "attack+defense", Cost: 10, Hit: 100, Min: 1, Max: 4, Duration: 2, Requires: []string{"fire_t"},
		}
		e.data.Skills["test_heal"] = content.Skill{
			Name: "소보급", Kind: content.KindHeal, Mode: content.ModeAny, Shape: content.ShapeSingle,
			Effect: "heal", Cost: 10, Hit: 100, Max: 4, Coeff: 1.5, Requires: []string{"fire_t"},
		}
		with(e, a.Character, "fire_t")
		a.MP = 200

		// Friendly heal does NOT consume ward_magic
		a.HP = 50
		a.Status["ward_magic"] = Status{Turns: 2}
		apply(t, e, Command{Kind: "skill", Actor: "hero", Target: "hero", Skill: "test_heal"})
		a = e.unit("hero")
		assert.Greater(t, a.HP, 50)
		assert.Equal(t, 2, a.Status["ward_magic"].Turns, "friendly heal keeps ward_magic")

		// Hostile magic damage blocked
		b = e.unit("boss")
		b.Status["ward_magic"] = Status{Turns: 2}
		b.Status["ward_physical"] = Status{Turns: 2}
		hp := b.HP
		a.Acted, a.Done = false, false
		r := apply(t, e, Command{Kind: "skill", Actor: "hero", Target: "boss", Skill: "test_fire"})
		b = e.unit("boss")
		assert.Equal(t, hp, b.HP)
		assert.Zero(t, b.Status["ward_magic"].Turns)
		assert.Equal(t, 2, b.Status["ward_physical"].Turns, "ward_physical untouched")
		assert.Contains(t, r.Events, Event{Kind: "miss", Actor: "hero", Target: "boss", Text: "ward_magic"})

		// Hostile confusion blocked
		b.Status["ward_magic"] = Status{Turns: 2}
		a = e.unit("hero")
		a.Acted, a.Done = false, false
		r = apply(t, e, Command{Kind: "skill", Actor: "hero", Target: "boss", Skill: "test_confuse"})
		b = e.unit("boss")
		assert.Zero(t, b.Status["confusion"].Turns, "confusion blocked")
		assert.Zero(t, b.Status["ward_magic"].Turns)
		assert.Contains(t, r.Events, Event{Kind: "miss", Actor: "hero", Target: "boss", Text: "ward_magic"})

		// Hostile mixed debuff blocked
		b.Status["ward_magic"] = Status{Turns: 2}
		a = e.unit("hero")
		a.Acted, a.Done = false, false
		r = apply(t, e, Command{Kind: "skill", Actor: "hero", Target: "boss", Skill: "test_mixed"})
		b = e.unit("boss")
		assert.Zero(t, b.Status["attack"].Turns, "mixed debuff blocked")
		assert.Zero(t, b.Status["ward_magic"].Turns)
		assert.Contains(t, r.Events, Event{Kind: "miss", Actor: "hero", Target: "boss", Text: "ward_magic"})
	})
}
