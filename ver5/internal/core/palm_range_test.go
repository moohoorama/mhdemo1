package core

import (
	"testing"

	"srpg/internal/content"

	"github.com/stretchr/testify/assert"
)

func TestPalmRange(t *testing.T) {
	t.Run("melee unit with palm_range strikes melee at 1 and ranged at 2", func(t *testing.T) {
		e, a, _ := arena(t)
		e.data.Traits["palm_wind_t"] = content.Trait{Effects: map[string]float64{content.FxPalmRange: 2}}
		with(e, a.Character, "palm_wind_t")

		from := content.Point{X: a.X, Y: a.Y}
		ok1, r1 := e.weaponReach(a, e.basic(), from, a.X+1, a.Y)
		assert.True(t, ok1)
		assert.False(t, r1, "distance 1 stays melee")

		ok2, r2 := e.weaponReach(a, e.basic(), from, a.X+2, a.Y)
		assert.True(t, ok2)
		assert.True(t, r2, "distance 2 straight is ranged")

		okDiag, rDiag := e.weaponReach(a, e.basic(), from, a.X+1, a.Y+1)
		assert.True(t, okDiag)
		assert.True(t, rDiag, "manhattan distance 2 diagonal is ranged")

		ok3, _ := e.weaponReach(a, e.basic(), from, a.X+3, a.Y)
		assert.False(t, ok3, "distance 3 out of range without extra reach")
	})

	t.Run("palm_range stacks with far_sight and activates ranged Needs", func(t *testing.T) {
		e, a, _ := arena(t)
		e.data.Traits["palm_wind_t"] = content.Trait{Effects: map[string]float64{content.FxPalmRange: 2}}
		e.data.Traits["far_sight_t"] = content.Trait{Needs: []string{content.NeedRanged}, Effects: map[string]float64{content.FxRangedReach: 2}}

		assert.True(t, e.TraitIdle(a.Character, "", "far_sight_t"), "melee unit without palm_range cannot use ranged traits")

		with(e, a.Character, "palm_wind_t", "far_sight_t")
		assert.False(t, e.TraitIdle(a.Character, "", "far_sight_t"), "palm_range satisfies NeedRanged")

		lo, hi := e.rangedBand(a, e.basic(), content.Point{X: a.X, Y: a.Y})
		assert.Equal(t, 2, lo)
		assert.Equal(t, 4, hi, "palm_range 2 + far_sight 2 = range 4")
	})

	t.Run("ranged_immune blocks distance-2 palm_range strike", func(t *testing.T) {
		e, a, b := arena(t)
		e.data.Traits["palm_wind_t"] = content.Trait{Effects: map[string]float64{content.FxPalmRange: 2}}
		e.data.Traits["ranged_immune_t"] = content.Trait{Effects: map[string]float64{content.FxRangedImmune: 1}}
		with(e, a.Character, "palm_wind_t")
		with(e, b.Character, "ranged_immune_t")
		e.data.Rules.HitFloor, e.data.Rules.HitCeil = 100, 100

		b.X, b.Y = a.X+2, a.Y
		hp := b.HP
		apply(t, e, Command{Kind: "attack", Actor: "hero", Target: "boss"})
		assert.Equal(t, hp, b.HP, "ranged_immune blocks ranged palm_wind attack at distance 2")
	})
}
