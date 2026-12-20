package core

import (
	"testing"

	"srpg/internal/content"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnifiedStatusAndDebuffTraits(t *testing.T) {
	t.Run("cleanse lifts ailments and debuffs while keeping buffs", func(t *testing.T) {
		e, _, b := arena(t)
		e.data.Traits["cleanse_t"] = content.Trait{Effects: map[string]float64{content.FxCleanse: 1}}
		with(e, "boss", "cleanse_t")
		b.Status["confusion"] = Status{Turns: 2}
		b.Status["attack"] = Status{Turns: 2, Value: -20}
		b.Status["speed"] = Status{Turns: 1, Value: -2}
		b.Status["defense"] = Status{Turns: 2, Value: 20}

		e.state.Turn = "ally"
		e.endFaction()
		assert.NotContains(t, b.Status, "confusion")
		assert.NotContains(t, b.Status, "attack")
		assert.NotContains(t, b.Status, "speed")
		assert.Equal(t, 20, b.Status["defense"].Value, "buff stays")
	})

	t.Run("aura_clean_stats lifts stat and speed debuffs and ailments but keeps buffs", func(t *testing.T) {
		e, _, b := arena(t)
		e.data.Traits["clean_stats_t"] = content.Trait{Effects: map[string]float64{content.FxAuraCleanStats: 1}}
		with(e, "boss", "clean_stats_t")
		b.Status["attack"] = Status{Turns: 2, Value: -20}
		b.Status["speed"] = Status{Turns: 1, Value: -2}
		b.Status["poison"] = Status{Turns: 2}
		b.Status["defense"] = Status{Turns: 2, Value: 20}

		e.state.Turn = "ally"
		e.endFaction()
		assert.NotContains(t, b.Status, "attack")
		assert.NotContains(t, b.Status, "speed")
		assert.NotContains(t, b.Status, "poison", "교화 lifts ailments too (ver6 D-454)")
		assert.Equal(t, 20, b.Status["defense"].Value, "buff stays")
	})

	t.Run("pass_ailments transfers speed debuffs too", func(t *testing.T) {
		e, a, b := arena(t)
		e.data.Traits["pass_t"] = content.Trait{Effects: map[string]float64{content.FxPassAilments: 1}}
		with(e, "hero", "pass_t")
		a.Status["speed"] = Status{Turns: 2, Value: -2}
		a.Status["defense"] = Status{Turns: 2, Value: 20}

		e.passAilments(a)
		assert.NotContains(t, a.Status, "speed")
		assert.Equal(t, Status{Turns: 2, Value: -2}, b.Status["speed"])
		assert.Contains(t, a.Status, "defense", "buff stays")
	})

	t.Run("status_immune blocks ailments, stat debuffs, and mixed enemy debuffs", func(t *testing.T) {
		e, a, b := arena(t)
		e.data.Traits["immune_t"] = content.Trait{Effects: map[string]float64{content.FxStatusImmune: 1}}
		e.data.Traits["mixed_t"] = content.Trait{}
		e.data.Skills["mixed_s"] = content.Skill{
			Name: "팔진도", Kind: content.KindMixed, Mode: content.ModeAny, Shape: content.ShapeSquare,
			Hit: 100, Effect: "attack+defense", Cost: 10, Max: 3, Duration: 2, Requires: []string{"mixed_t"},
		}
		with(e, "boss", "immune_t")
		with(e, "hero", "mixed_t")

		assert.False(t, e.applyStatus(b, "attack", 2, -20), "blocks stat debuff")
		assert.False(t, e.applyStatus(b, "speed", 1, -2), "blocks speed debuff")
		assert.False(t, e.applyStatus(b, "confusion", 2, 0), "blocks ailment")
		assert.True(t, e.applyStatus(b, "attack", 2, 20), "allows buff")
		assert.Zero(t, e.hitChance(a, b, e.data.Skills["mixed_s"]), "blocks mixed enemy spell")
		assert.Equal(t, 100.0, e.hitChance(a, a, e.data.Skills["mixed_s"]), "allows mixed ally spell")
	})

	t.Run("dispel blocks and reflect_status turns back mixed enemy debuffs as debuffs", func(t *testing.T) {
		mixed := content.Skill{
			Name: "팔진도", Kind: content.KindMixed, Mode: content.ModeAny, Shape: content.ShapeSingle,
			Hit: 100, Effect: "attack+defense", Cost: 10, Max: 3, Duration: 2, Requires: []string{"mixed_t"},
		}

		e, a, b := arena(t)
		e.data.Traits["mixed_t"] = content.Trait{}
		e.data.Traits["dispel_t"] = content.Trait{Effects: map[string]float64{content.FxDispel: 1}}
		e.data.Skills["mixed_s"] = mixed
		with(e, "hero", "mixed_t")
		with(e, "boss", "dispel_t")
		assert.Zero(t, e.hitChance(a, b, mixed), "dispel blocks mixed enemy debuff")

		e2, a2, b2 := arena(t)
		e2.data.Traits["mixed_t"] = content.Trait{}
		e2.data.Traits["reflect_t"] = content.Trait{Effects: map[string]float64{content.FxReflectStatus: 1}}
		e2.data.Skills["mixed_s"] = mixed
		with(e2, "hero", "mixed_t")
		with(e2, "boss", "reflect_t")
		a2.MP = 40
		apply(t, e2, Command{Kind: "skill", Actor: "hero", Target: "boss", Skill: "mixed_s"})
		a2, b2 = e2.unit("hero"), e2.unit("boss")
		assert.Empty(t, b2.Status, "defender stays clean")
		assert.Equal(t, -e2.data.Rules.BuffPercent, a2.Status["attack"].Value, "reflected mixed spell debuffs caster, not buffs")
		assert.Equal(t, -e2.data.Rules.BuffPercent, a2.Status["defense"].Value)
	})

	t.Run("debuff_turns extends poison, crit confusion, hit status, and slow", func(t *testing.T) {
		e, a, b := arena(t)
		e.data.Traits["ext_t"] = content.Trait{Effects: map[string]float64{
			content.FxDebuffTurns:          2,
			content.FxPoison:               1,
			content.FxCritAlways:           1,
			content.FxCritConfusion:        1,
			content.FxHitStatus + "disarm": 2,
			content.FxRangedSlow:           2,
			content.FxSpellSlow:            2,
		}}
		with(e, "hero", "ext_t")
		b.HP = 10000
		a.MP = 40
		e.data.Rules.HitFloor = 100

		_, hit, crit := e.strike(a, b, e.basic(), blow{share: 1})
		require.True(t, hit && crit)
		assert.Equal(t, 5, b.Status["poison"].Turns, "poison 3+2")
		assert.Equal(t, 3, b.Status["confusion"].Turns, "crit confusion 1+2")
		assert.Equal(t, 4, b.Status["disarm"].Turns, "hit status 2+2")

		// spell slow
		fire := content.Skill{
			Name: "화계", Kind: content.KindMagic, Mode: content.ModeAny, Shape: content.ShapeSingle,
			Sure: true, Element: "fire", Coeff: 1, Max: 3,
		}
		e.spell(a, b, fire, Command{Kind: "skill"})
		assert.Equal(t, Status{Turns: 3, Value: -2}, b.Status["speed"], "spell slow 1+2")
	})

	t.Run("double_vs_ailing and crit_vs_ailing trigger on ailments and debuffs alike", func(t *testing.T) {
		e, a, b := arena(t)
		e.data.Traits["ailing_t"] = content.Trait{Effects: map[string]float64{
			content.FxDoubleVsAiling: 1,
			content.FxCritAiling:     1,
		}}
		with(e, "hero", "ailing_t")
		require.False(t, e.critForced(a, b, e.basic()))
		require.Less(t, e.doubleChance(a, b, e.basic()), 100.0)

		for _, tc := range []struct {
			name   string
			status map[string]Status
		}{
			{"ailment (confusion)", map[string]Status{"confusion": {Turns: 2}}},
			{"stat debuff", map[string]Status{"attack": {Turns: 2, Value: -20}}},
			{"speed debuff", map[string]Status{"speed": {Turns: 1, Value: -2}}},
			{"permanent debuff", map[string]Status{"defense": {Turns: 0, Value: -20}}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				b.Status = tc.status
				assert.True(t, e.critForced(a, b, e.basic()))
				assert.Equal(t, 100.0, e.doubleChance(a, b, e.basic()))
			})
		}

		b.Status = map[string]Status{"attack": {Turns: 2, Value: 20}}
		assert.False(t, e.critForced(a, b, e.basic()), "buff does not trigger")
		assert.Less(t, e.doubleChance(a, b, e.basic()), 100.0)
	})
}

func TestCounterAilmentDuration(t *testing.T) {
	for _, tc := range []struct {
		name  string
		kind  answer
		extra int
	}{
		{"counter", answerCounter, 1},
		{"guard", answerGuard, 0},
		{"assist", answerAssist, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e, a, b := arena(t)
			e.data.Traits["counter_test"] = content.Trait{Effects: map[string]float64{
				content.FxCritAlways: 1, content.FxCritConfusion: 1,
				content.FxPoison: 1, content.FxHitStatus + "seal": 2,
			}}
			with(e, "boss", "counter_test")
			e.data.Rules.HitFloor = 100
			e.state.Turn = "ally"
			a.HP = 10000
			if tc.kind == answerCounter {
				e.counterBack(a, b)
			} else {
				e.strikeBack(b, []*Unit{a}, ext{}, tc.kind)
			}
			assert.Equal(t, 1+tc.extra, a.Status["confusion"].Turns)
			assert.Equal(t, 2+tc.extra, a.Status["seal"].Turns)
			assert.Equal(t, 3+tc.extra, a.Status["poison"].Turns)
			e.endFaction()
			assert.Equal(t, tc.extra, a.Status["confusion"].Turns)
			assert.Equal(t, 1+tc.extra, a.Status["seal"].Turns)
			assert.Equal(t, 2+tc.extra, a.Status["poison"].Turns)
		})
	}
}
