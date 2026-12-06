package core

import (
	"testing"

	"srpg/internal/content"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTier2NewTraits(t *testing.T) {
	t.Run("stone_mark leaves earth rubble marks on hit cells", func(t *testing.T) {
		e, a, b := arena(t)
		e.data.Traits["stone_mark"] = content.Trait{Effects: map[string]float64{content.FxStoneMark: 1}}
		e.data.Traits["cross_strike"] = content.Trait{Effects: map[string]float64{content.FxSplashCrossRanged: 0.3}}
		cl := e.data.Classes[e.char("hero").Class]
		cl.Attack = content.AttackRanged
		cl.Range = 3
		e.data.Classes[e.char("hero").Class] = cl
		with(e, a.Character, "stone_mark", "cross_strike")
		e.data.Rules.HitFloor, e.data.Rules.HitCeil = 100, 100

		b.X, b.Y = a.X+2, a.Y
		side := e.unit("troop#1")
		require.NotNil(t, side)
		side.Faction = "enemy"
		side.HP = 200
		side.X, side.Y = b.X, b.Y+1

		apply(t, e, Command{Kind: "attack", Actor: "hero", Target: "boss"})
		assert.Equal(t, byte('r'), e.Cell(b.X, b.Y).State, "primary target cell marked with rubble")
		assert.Equal(t, byte('r'), e.Cell(side.X, side.Y).State, "splash target cell also marked with rubble")
	})

	t.Run("emplaced_reach adds +2 ranged reach only when unmoved", func(t *testing.T) {
		e, a, _ := arena(t)
		e.data.Traits["emplaced_reach"] = content.Trait{Effects: map[string]float64{content.FxEmplacedReach: 2}}
		cl := e.data.Classes[e.char("hero").Class]
		cl.Attack = content.AttackRanged
		cl.Range = 3
		e.data.Classes[e.char("hero").Class] = cl
		with(e, a.Character, "emplaced_reach")

		_, hi := e.rangedBand(a, e.basic(), content.Point{X: a.X, Y: a.Y})
		assert.Equal(t, 5, hi, "unmoved catapult gets 3+2=5 reach")

		a.Moved = true
		_, hiMoved := e.rangedBand(a, e.basic(), content.Point{X: a.X, Y: a.Y})
		assert.Equal(t, 3, hiMoved, "moved catapult reverts to base 3 reach")
	})

	t.Run("trample strikes exact +/-90 degree cells at 40% share", func(t *testing.T) {
		e, a, b := arena(t)
		e.data.Traits["trample"] = content.Trait{Effects: map[string]float64{content.FxTrample: 0.4}}
		with(e, a.Character, "trample")

		// Attacking right (1,0) hits up (0,-1) and down (0,1) around attacker
		b.X, b.Y = a.X+1, a.Y
		up := e.unit("troop#1")
		down := e.unit("troop#2")
		require.NotNil(t, up)
		require.NotNil(t, down)
		up.Faction, down.Faction = "enemy", "enemy"
		up.HP, down.HP = 200, 200
		up.X, up.Y = a.X, a.Y-1
		down.X, down.Y = a.X, a.Y+1

		_, share, _ := e.victims(a, b, e.basic())
		assert.InDelta(t, 1.0, share[b.ID], 1e-6)
		assert.InDelta(t, 0.4, share[up.ID], 1e-6)
		assert.InDelta(t, 0.4, share[down.ID], 1e-6)

		// Attacking up-right (1,-1) hits up-left (-1,-1) and down-right (1,1) around attacker
		b.X, b.Y = a.X+1, a.Y-1
		up.X, up.Y = a.X-1, a.Y-1
		down.X, down.Y = a.X+1, a.Y+1
		_, shareDiag, _ := e.victims(a, b, e.basic())
		assert.InDelta(t, 0.4, shareDiag[up.ID], 1e-6, "up-left hit on up-right attack")
		assert.InDelta(t, 0.4, shareDiag[down.ID], 1e-6, "down-right hit on up-right attack")
	})

	t.Run("double_power boosts 2nd strike share by +50%p", func(t *testing.T) {
		run := func(withBoost bool) int {
			e, a, b := arena(t)
			e.data.Traits["double_always"] = content.Trait{Effects: map[string]float64{content.FxDoubleAlways: 1}}
			e.data.Traits["double_power"] = content.Trait{Effects: map[string]float64{content.FxDoublePower: 0.5}}
			e.data.Rules.HitFloor, e.data.Rules.HitCeil = 100, 100
			e.data.Rules.Crit.Base, e.data.Rules.Crit.Max = 0, 0
			with(e, a.Character, "double_always")
			if withBoost {
				with(e, a.Character, "double_power")
			}
			b.HP = 1000
			hp := b.HP
			apply(t, e, Command{Kind: "attack", Actor: "hero", Target: "boss"})
			return hp - e.unit("boss").HP
		}
		base := run(false)  // 1.0 + 0.5 = 1.5x
		boost := run(true)  // 1.0 + 1.0 = 2.0x
		require.Greater(t, base, 0)
		assert.InDelta(t, float64(base)*2.0/1.5, float64(boost), float64(boost)*0.08, "2nd strike rises from 50% to 100%")
	})

	t.Run("spell_invert flips enemy stat and speed buffs into debuffs on spell hit", func(t *testing.T) {
		e, a, b := arena(t)
		e.data.Traits["spell_invert"] = content.Trait{Effects: map[string]float64{content.FxSpellInvert: 1}}
		e.data.Traits["fire_t"] = content.Trait{Kind: "strategy"}
		e.data.Skills["test_fire"] = content.Skill{
			Name: "초열", Kind: content.KindMagic, Mode: content.ModeAny, Shape: content.ShapeSingle,
			Element: "fire", Cost: 10, Hit: 100, Min: 1, Max: 4, Coeff: 0.2, Sure: true, Requires: []string{"fire_t"},
		}
		a.MP = 100
		with(e, a.Character, "spell_invert", "fire_t")
		b.HP = 500
		b.Status["attack"] = Status{Value: 20, Turns: 3}
		b.Status["defense"] = Status{Value: 20, Turns: 4}
		b.Status["speed"] = Status{Value: 2, Turns: 2}

		apply(t, e, Command{Kind: "skill", Actor: "hero", Target: "boss", Skill: "test_fire"})
		b = e.unit("boss")
		assert.Equal(t, Status{Value: -20, Turns: 3}, b.Status["attack"])
		assert.Equal(t, Status{Value: -20, Turns: 4}, b.Status["defense"])
		assert.Equal(t, Status{Value: -2, Turns: 2}, b.Status["speed"])
	})

	t.Run("armor_pierce ignores 10% of target defense on attacks and counters", func(t *testing.T) {
		e, a, b := arena(t)
		e.data.Traits["armor_pierce"] = content.Trait{Effects: map[string]float64{content.FxArmorPierce: 0.1}}
		baseDmg := e.damage(a, b, e.basic())
		with(e, a.Character, "armor_pierce")
		pierceDmg := e.damage(a, b, e.basic())
		expectedDelta := float64(e.stats(b).Defense) * 0.1 * e.terrain(b, b.X, b.Y).Factor
		assert.InDelta(t, baseDmg+expectedDelta, pierceDmg, 1.5, "damage increases by 10% of effective defense")

		// Also applies on counterattacks (damageAt is used for counters as well)
		baseCounter := e.damage(b, a, e.basic())
		with(e, b.Character, "armor_pierce")
		pierceCounter := e.damage(b, a, e.basic())
		assert.Greater(t, pierceCounter, baseCounter, "counter damage also benefits from armor_pierce")
	})

	t.Run("surrounded_defense raises defense by 4% per adjacent enemy", func(t *testing.T) {
		e, a, b := arena(t)
		e.data.Traits["surrounded_defense"] = content.Trait{Effects: map[string]float64{content.FxSurroundedDefense: 0.04}}
		b.X, b.Y = a.X+1, a.Y
		foe2 := e.unit("troop#1")
		foe3 := e.unit("troop#2")
		require.NotNil(t, foe2)
		require.NotNil(t, foe3)
		foe2.Faction, foe3.Faction = "enemy", "enemy"
		foe2.HP, foe3.HP = 100, 100
		foe2.X, foe2.Y = a.X-1, a.Y
		foe3.X, foe3.Y = a.X+1, a.Y+1 // diagonal counts in 8 surrounding cells

		baseDef := e.stats(a).Defense
		with(e, a.Character, "surrounded_defense")
		// 3 foes around -> +12% defense
		assert.InDelta(t, float64(baseDef)*1.12, float64(e.stats(a).Defense), 2.0)
	})

	t.Run("castle_mind raises lower of defense and mind to the higher on castle tiles", func(t *testing.T) {
		real, err := content.Load("../../assets/data")
		require.NoError(t, err)
		e, a, _ := arena(t)
		e.data.Grounds, e.data.Structures, e.data.States, e.data.Terrain = real.Grounds, real.Structures, real.States, real.Terrain
		e.data.Traits["castle_mind"] = content.Trait{Effects: map[string]float64{content.FxCastleDefenseMind: 1}}
		setCell(e, a.X, a.Y, "io-")
		require.True(t, e.CellProps(a.X, a.Y).Castle)

		// Case 1: Defense > Mind -> Mind rises to Defense
		defDef := e.char("hero").Def
		cd := e.data.Characters[defDef]
		cd.Stats[1], cd.Stats[2] = 90, 40
		e.data.Characters[defDef] = cd
		with(e, a.Character, "castle_mind")
		st1 := e.stats(a)
		assert.Equal(t, st1.Defense, st1.Mind, "mind rises to match higher defense")

		// Case 2: Mind > Defense -> Defense rises to Mind
		cd.Stats[1], cd.Stats[2] = 40, 90
		e.data.Characters[defDef] = cd
		st2 := e.stats(a)
		assert.Equal(t, st2.Mind, st2.Defense, "defense rises to match higher mind")
	})
}
