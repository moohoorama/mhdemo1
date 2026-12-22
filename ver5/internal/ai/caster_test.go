package ai

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"srpg/internal/content"
	"srpg/internal/core"
)

// casterBattle puts the boss, a caster of the mage class with fire and mercy (which also open a cure, cleanse), at
// (x, y) beside a troop worn to hp percent of its strength, and opens the enemy turn.
func casterBattle(t *testing.T, prefer string, x, y, hp int, status string) *core.Engine {
	e := battleIn(t, func(d *content.Data) {
		boss := d.Characters["boss"]
		boss.Class = "mage"
		boss.Stats[1], boss.Stats[2] = 40, 95
		d.Characters["boss"] = boss
		mage := d.Classes["mage"]
		mage.Prefer = prefer
		d.Classes["mage"] = mage
		d.Skills["cleanse"] = content.Skill{Name: "Cleanse", Kind: content.KindHeal, Mode: "any", Shape: "single", Hit: 100,
			Effect: "cure", Cost: 20, Max: 3, Requires: []string{"mercy"}}
		s := &d.Stages[0]
		s.Enemies[0].X, s.Enemies[0].Y, s.Enemies[0].Policy = x, y, "assault"
		s.Enemies[0].Traits, s.Enemies[0].Equipment = &[]string{"fire", "mercy"}, &[]string{}
		s.Enemies[1].X, s.Enemies[1].Y = x+1, y
	})
	_, err := e.Apply(core.Command{Kind: "end"})
	require.NoError(t, err)
	snap := e.Snapshot()
	for i := range snap.Units {
		if u := &snap.Units[i]; u.ID == "boss" {
			u.MP = unit(e, "boss").Stats.MaxMP
		}
		if u := &snap.Units[i]; u.ID != "boss" && u.Faction == "enemy" && u.X == x+1 && u.Y == y {
			u.HP = unit(e, u.ID).Stats.MaxHP * hp / 100
			if status != "" {
				u.Status = map[string]core.Status{status: {Turns: 2}}
			}
		}
	}
	e, err = core.Restore(e.Data(), snap)
	require.NoError(t, err)
	return e
}

// turn lets the boss act until its turn is over and returns the skills it used.
func turn(t *testing.T, e *core.Engine) []string {
	var used []string
	for i := 0; i < 5 && !unit(e, "boss").Done; i++ {
		c, err := Choose(e, "boss")
		require.NoError(t, err)
		if c.Kind == "skill" {
			used = append(used, c.Skill)
		}
		_, err = e.Apply(c)
		require.NoError(t, err)
	}
	return used
}

func TestCasterClassPreferences(t *testing.T) {
	t.Run("a staff officer burns the hero in reach rather than heal a scratched troop", func(t *testing.T) {
		e := casterBattle(t, content.KindMagic, 4, 2, 60, "")
		assert.Equal(t, []string{"flame"}, turn(t, e))
	})

	t.Run("a staff officer walks to where its fire reaches rather than heal", func(t *testing.T) {
		e := casterBattle(t, content.KindMagic, 7, 2, 40, "")
		assert.Equal(t, []string{"flame"}, turn(t, e), "even a troop under half waits while a spell reaches someone")
	})

	t.Run("a healer mends an ally a quarter down", func(t *testing.T) {
		e := casterBattle(t, content.KindHeal, 9, 2, 60, "")
		assert.Equal(t, []string{"mend"}, turn(t, e))
	})

	t.Run("nobody heals an ally barely touched", func(t *testing.T) {
		e := casterBattle(t, content.KindHeal, 9, 2, 90, "")
		assert.NotContains(t, turn(t, e), "mend")
	})

	t.Run("a healer cures a confused ally", func(t *testing.T) {
		e := casterBattle(t, content.KindHeal, 9, 2, 100, "confusion")
		assert.Equal(t, []string{"cleanse"}, turn(t, e))
	})

	t.Run("no cure without an ailment", func(t *testing.T) {
		e := casterBattle(t, content.KindHeal, 9, 2, 100, "")
		assert.NotContains(t, turn(t, e), "cleanse")
	})
}

func TestSmartAIHoldUnitsDoNotWasteMPOnIdleBuffs(t *testing.T) {
	e := battleIn(t, func(d *content.Data) {
		d.Traits["brace_t"] = content.Trait{Name: "대비", Kind: "tactic", Tone: "guard"}
		d.Skills["brace"] = content.Skill{Name: "대비", Kind: content.KindBuff, Mode: content.ModeSelf, Shape: content.ShapeSingle, Cost: 10, Hit: 100, Effect: "defense+mind", Duration: 3, Prep: true, Requires: []string{"brace_t"}}
		d.Stages[0].Enemies[0].X, d.Stages[0].Enemies[0].Y = 11, 7
		d.Stages[0].Enemies[0].Policy = "hold"
		d.Stages[0].Enemies[0].Traits = &[]string{"brace_t"}
	})
	_, err := e.Apply(core.Command{Kind: "end"})
	require.NoError(t, err)
	c, err := ChooseWithEnemyNet(e, "boss", true, DefaultEnemyWeightNet())
	require.NoError(t, err)
	assert.Equal(t, "wait", c.Kind, "far-away hold unit must wait rather than spam brace/aim")
}

func TestEqualSpellsTakeTurns(t *testing.T) {
	// cast is the spell the boss opens with in a battle of the given seed, with a second fire spell as strong as the first
	cast := func(seed uint64) string {
		e := casterBattle(t, content.KindMagic, 4, 2, 60, "")
		d := e.Data()
		twin := d.Skills["flame"]
		twin.Name = "Twin"
		d.Skills["twin"] = twin
		snap := e.Snapshot()
		snap.Seed = seed
		e, err := core.Restore(d, snap)
		require.NoError(t, err)
		c, err := Choose(e, "boss")
		require.NoError(t, err)
		return c.Skill
	}

	t.Run("the same battle and round pick the same", func(t *testing.T) {
		for seed := uint64(1); seed <= 5; seed++ {
			assert.Equal(t, cast(seed), cast(seed))
		}
	})

	t.Run("other battles pick either", func(t *testing.T) {
		seen := map[string]bool{}
		for seed := uint64(1); seed <= 20; seed++ {
			seen[cast(seed)] = true
		}
		assert.Equal(t, map[string]bool{"flame": true, "twin": true}, seen)
	})
}

func TestBuffScoreFollowsMPWeights(t *testing.T) {
	brace := content.Skill{Name: "대비", Kind: content.KindBuff, Mode: content.ModeSelf, Shape: content.ShapeSingle, Cost: 10, Hit: 100,
		Effect: "defense+mind", Duration: 3}
	// score is the boss's score for brace with its spell points left at mp, beside the hero but out of every ally's reach
	// unless threatened.
	score := func(t *testing.T, mp func(primary, most int) int, threatened bool, tweak func(*EnemyWeights)) float64 {
		e := casterBattle(t, content.KindMagic, 4, 2, 100, "")
		wt := DefaultEnemyWeights()
		tweak(&wt)
		o := e.Observe()
		me := unit(e, "boss")
		ev := newEnemyEvaluator(e, o, me, wt)
		primary := ev.minPrimarySpellCost(content.KindMagic)
		require.Positive(t, primary)
		me.MP = mp(primary, me.Stats.MaxMP)
		ev.allyThreatDmg = map[content.Point]float64{}
		if threatened {
			ev.allyThreatDmg[content.Point{X: me.X, Y: me.Y}] = 10
		}
		return ev.scoreBuff(brace, core.Preview{Targets: []string{"boss"}, Cost: brace.Cost}, content.KindMagic)
	}
	oneSpellLeft := func(primary, _ int) int { return primary + brace.Cost }
	full := func(_, most int) int { return most }
	low := func(_, _ int) int { return brace.Cost }
	none := func(*EnemyWeights) {}

	t.Run("a larger reserve keeps the points for the next spell", func(t *testing.T) {
		assert.Positive(t, score(t, oneSpellLeft, false, none))
		assert.Equal(t, enemyRejectScore, score(t, oneSpellLeft, false, func(w *EnemyWeights) { w.BuffMPReserveMult = 2 }))
	})
	t.Run("a threatened caster may break the reserve", func(t *testing.T) {
		assert.Positive(t, score(t, oneSpellLeft, true, func(w *EnemyWeights) { w.BuffMPReserveMult = 2 }))
	})
	t.Run("abundance widens the gap between a full and a low caster", func(t *testing.T) {
		gap := func(v float64) float64 {
			set := func(w *EnemyWeights) { w.BuffMPAbundance = v }
			return score(t, full, true, set) - score(t, low, true, set)
		}
		assert.Greater(t, gap(2), gap(0.1))
	})
	t.Run("threat bonus and cost penalty", func(t *testing.T) {
		assert.Greater(t, score(t, full, true, func(w *EnemyWeights) { w.BuffThreatBonus = 2 }), score(t, full, true, none))
		assert.Less(t, score(t, full, false, func(w *EnemyWeights) { w.MPCostPenalty = 1 }), score(t, full, false, none))
	})
	t.Run("no weights buff a unit nobody is near", func(t *testing.T) {
		n := NewZeroEnemyWeightNet()
		for _, z := range []float64{-5, 5} {
			for i := range n.B2 {
				n.B2[i] = z
			}
			e := battleIn(t, func(d *content.Data) {
				d.Traits["brace_t"] = content.Trait{Name: "대비", Kind: "tactic", Tone: "guard"}
				s := brace
				s.Requires = []string{"brace_t"}
				d.Skills["brace"] = s
				d.Stages[0].Enemies[0].X, d.Stages[0].Enemies[0].Y = 11, 7
				d.Stages[0].Enemies[0].Policy = "hold"
				d.Stages[0].Enemies[0].Traits = &[]string{"brace_t"}
			})
			toEnemyTurn(t, e)
			c, err := ChooseWithEnemyNet(e, "boss", true, n)
			require.NoError(t, err)
			assert.Equal(t, "wait", c.Kind)
		}
	})
}

func TestSmartCasterSpendsMPOnceFightIsMet(t *testing.T) {
	first := func(t *testing.T, e *core.Engine) string {
		for range 3 {
			c, err := ChooseWithEnemyNet(e, "boss", true, DefaultEnemyWeightNet())
			require.NoError(t, err)
			if c.Kind == "skill" {
				return c.Skill
			}
			_, err = e.Apply(c)
			require.NoError(t, err)
			if unit(e, "boss").Done {
				break
			}
		}
		return ""
	}
	t.Run("fire on the hero in reach", func(t *testing.T) {
		assert.Equal(t, "flame", first(t, casterBattle(t, content.KindMagic, 4, 2, 60, "")))
	})
	t.Run("a healer mends a worn troop", func(t *testing.T) {
		assert.Equal(t, "mend", first(t, casterBattle(t, content.KindHeal, 9, 2, 40, "")))
	})
	t.Run("a healer cures a confused troop", func(t *testing.T) {
		assert.Equal(t, "cleanse", first(t, casterBattle(t, content.KindHeal, 9, 2, 100, "confusion")))
	})
}
