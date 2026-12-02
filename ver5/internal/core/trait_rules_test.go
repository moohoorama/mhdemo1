package core

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"srpg/internal/content"
)

// riderOf adds a mounted copy of a class of the test data, so a rule that needs a horse can be tried both ways.
func riderOf(e *Engine, class string) string {
	cl := e.data.Classes[class]
	cl.Tags = append([]string{content.TagMounted}, cl.Tags...)
	id := class + "_mounted"
	e.data.Classes[id] = cl
	return id
}

func TestTraitRules(t *testing.T) {
	data, err := content.Load("../../assets/data")
	require.NoError(t, err)
	learn := func(e *Engine, u *Unit, ids ...string) {
		for _, id := range ids {
			e.data.Traits[id] = data.Traits[id]
		}
		with(e, u.ID, ids...)
	}
	linger := func(e *Engine, u *Unit) { // two more turns on the debuffs u puts on
		e.data.Traits["linger_test"] = content.Trait{Effects: map[string]float64{content.FxDebuffTurns: 2}}
		with(e, u.ID, "linger_test")
	}

	t.Run("the cavalry move trait adds a move only to a mounted unit", func(t *testing.T) {
		e, u, _ := arena(t)
		foot := e.movement(u)
		learn(e, u, "dash")
		assert.Equal(t, foot, e.movement(u), "on foot")
		e.char(u.Character).Class = riderOf(e, "footman")
		assert.Equal(t, foot+1, e.movement(u), "mounted")
	})

	t.Run("the mounted shot aims better only when the shooter rides", func(t *testing.T) {
		e, u, v := arena(t)
		e.data.Rules.HitFloor, e.data.Rules.HitCeil = 0, 1000
		e.char(u.Character).Class = "archer"
		learn(e, u, "mounted_shot")
		u.Steps = 3
		foot := e.hitChanceFor(u, v, e.basic(), true)
		e.char(u.Character).Class = riderOf(e, "archer")
		assert.Equal(t, foot+15, e.hitChanceFor(u, v, e.basic(), true))
	})

	t.Run("the sweep hits the striker's four cells on the target's side", func(t *testing.T) {
		e, u, v := arena(t) // u (5,6), v (6,6)
		learn(e, u, "qinggang_edge")
		_, _, area := e.victims(u, v, e.basic())
		assert.ElementsMatch(t, []content.Point{{X: 5, Y: 5}, {X: 6, Y: 5}, {X: 6, Y: 7}, {X: 5, Y: 7}}, area, "straight")

		v.X, v.Y = 6, 7
		_, _, area = e.victims(u, v, e.basic())
		assert.ElementsMatch(t, []content.Point{{X: 6, Y: 6}, {X: 5, Y: 7}, {X: 6, Y: 5}, {X: 4, Y: 7}}, area, "diagonal")

		v.X, v.Y = 7, 6
		_, _, area = e.victims(u, v, e.basic())
		assert.ElementsMatch(t, []content.Point{{X: 5, Y: 5}, {X: 6, Y: 5}, {X: 6, Y: 7}, {X: 5, Y: 7}}, area, "two cells off: the cell between is not swept")

		foe := e.unit("troop#1")
		foe.X, foe.Y, foe.HP = 6, 5, 100
		_, share, _ := e.victims(u, v, e.basic())
		assert.Equal(t, 0.3, share[foe.ID])

		e.char(u.Character).Class = "archer"
		_, _, area = e.victims(u, v, e.basic())
		assert.Empty(t, area, "no sweep when shooting")
	})

	t.Run("the side strike hits beside the target, melee or ranged, along the longer axis", func(t *testing.T) {
		e, u, v := arena(t)
		learn(e, u, "side_strike")
		_, _, area := e.victims(u, v, e.basic())
		assert.ElementsMatch(t, []content.Point{{X: 6, Y: 5}, {X: 6, Y: 7}}, area, "melee")

		e.char(u.Character).Class = "archer"
		v.X, v.Y = 7, 7 // two across, one down: the blow runs along x
		foe := e.unit("troop#1")
		foe.X, foe.Y, foe.HP = 7, 6, 100
		_, share, area := e.victims(u, v, e.basic())
		assert.ElementsMatch(t, []content.Point{{X: 7, Y: 6}, {X: 7, Y: 8}}, area, "ranged knight's move")
		assert.Equal(t, 0.4, share[foe.ID])
	})

	t.Run("the onslaught makes the second strike certain on a weakened foe", func(t *testing.T) {
		e, u, v := arena(t)
		learn(e, u, "onslaught")
		v.Status = map[string]Status{}
		assert.Less(t, e.doubleChance(u, v, e.basic()), 100.0)
		e.applyStatus(v, "agility", 3, -20)
		assert.Equal(t, 100.0, e.doubleChance(u, v, e.basic()))
	})

	t.Run("longer debuffs reach the debuffs of physical hits too", func(t *testing.T) {
		e, u, v := arena(t)
		e.data.Rules.HitFloor, e.data.Rules.HitCeil = 100, 100
		learn(e, u, "blunt_strike")
		linger(e, u)
		v.HP = 100000
		apply(t, e, Command{Kind: "attack", Actor: u.ID, Target: v.ID})
		assert.Equal(t, Status{Value: -e.data.Rules.BuffPercent, Turns: e.data.Rules.BuffTurns + 2}, e.unit(v.ID).Status["agility"])
	})

	t.Run("the eight-gate array is a buff on allies and a scheme on foes", func(t *testing.T) {
		e, u, v := arena(t) // u stands inside the 3×3 around v
		learn(e, u, "lasting_buffs", "break_formation")
		linger(e, u)
		s := data.Skills["eightfold"]
		s.Hit = 100
		v.HP = 100000
		e.applyStatus(v, "mind", 3, 20)
		e.spell(u, v, s, Command{Kind: "skill"})
		assert.Equal(t, s.Duration+3, u.Status["attack"].Turns, "longer buffs on the ally side")
		assert.Equal(t, Status{Value: -e.data.Rules.BuffPercent, Turns: s.Duration + 2}, v.Status["attack"], "longer debuffs on the foe side")
		assert.NotContains(t, v.Status, "mind", "the buff strip reaches the foe")
	})

	t.Run("a held trait is idle while the unit lacks what it needs", func(t *testing.T) {
		e, u, _ := arena(t)
		learn(e, u, "dash", "close_shot", "deep_scheme")
		id := u.Character
		assert.True(t, e.TraitIdle(id, "", "dash"), "on foot")
		assert.True(t, e.TraitIdle(id, "", "close_shot"), "a melee class")
		assert.True(t, e.TraitIdle(id, "", "deep_scheme"), "no attack spell")
		assert.False(t, e.TraitIdle(id, "", "spirit_prep"), "no needs")

		e.char(id).Class = riderOf(e, "footman")
		assert.False(t, e.TraitIdle(id, "", "dash"), "mounted")
		e.char(id).Class = "archer"
		assert.False(t, e.TraitIdle(id, "", "close_shot"), "cannot strike in melee")

		e.data.Skills["scorch"] = data.Skills["scorch"]
		mate := e.unit("archer1").Character
		learn(e, e.unit("archer1"), "fire")
		assert.True(t, e.TraitIdle(id, "", "deep_scheme"))
		assert.False(t, e.TraitIdle(id, mate, "deep_scheme"), "a deputy's fire spell counts")
	})

	t.Run("data: 관평's three, the renamed sweep and move traits, stronger regeneration", func(t *testing.T) {
		assert.Equal(t, []string{"blunt_strike", "onslaught", "side_strike"}, data.Characters["guanping"].Learn)
		assert.Equal(t, 0.3, data.Traits["qinggang_edge"].Effects[content.FxSweep])
		assert.Equal(t, 1.0, data.Traits["dash"].Effects[content.FxMountMove])
		assert.Equal(t, 0.2, data.Traits["chivalry"].Effects[content.FxRegen])
		assert.Equal(t, 0.2, data.Traits["taoism"].Effects["aura_heal"])
		for _, id := range []string{"hinder", "stratagem_boost", "disrupt_prep", "press_prep", "slander_prep"} {
			assert.NotContains(t, data.Traits, id)
		}
	})
}
