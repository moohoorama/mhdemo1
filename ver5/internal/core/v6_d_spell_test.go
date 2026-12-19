
package core

// 영역 D 책략: 속성 3종·확산·비책(책략 표), 팔진도·책략모방·연환·집요·귀모·책략회피·화덕성군.
// 기대값은 testdata/v6/expected-D.json. 시전자는 따로 말하지 않으면 경보병(무료 특성이 책략과 무관).

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// v6dCaster places a light infantry caster with the traits and 60 spell points.
func v6dCaster(h *v6H, id string, x, y int, traits ...string) {
	h.place(id, v6Unit{X: x, Y: y, Traits: traits})
	h.setMP(id, 60)
}

func TestV6D_Fire(t *testing.T) {
	t.Run("D-fire-1", func(t *testing.T) {
		x := v6Expect(t, "D-fire-1")
		h := v6Arena(t)
		v6dCaster(h, "c", 3, 6, "fire")
		h.place("E", v6Unit{Side: "enemy", X: 7, Y: 6})
		h.place("F", v6Unit{Side: "enemy", X: 8, Y: 6})
		h.sure()
		assert.ElementsMatch(t, x.Strs("spells"), v6dSkillsAmong(h, "c", v6dElementSpells))
		assert.Equal(t, x.Bool("reach_4"), v6dCanCast(h, "c", "scorch", "E"))
		assert.Equal(t, x.Bool("reach_5"), v6dCanCast(h, "c", "scorch", "F"))
		B := h.baseWithout("c", "E", "scorch", nil)
		b := v6dOne(t, h, h.skill("c", "scorch", "E"), "c", "E")
		assert.Equal(t, x.Bool("crit"), b.Crit)
		assert.Equal(t, v6Floor(B, x.Float("k")), b.Damage)
		assert.Equal(t, 60-x.Int("mp_cost"), h.unit("c").MP)
		assert.Equal(t, x.Str("cell_after"), h.cell(7, 6))
	})

	t.Run("D-fire-2", func(t *testing.T) {
		x := v6Expect(t, "D-fire-2")
		h := v6Arena(t)
		v6dCaster(h, "c", 3, 6, "spread", "spread_2", "scheme_support")
		h.place("m", v6Unit{X: 3, Y: 8, Equip: []string{"fire_manual"}})
		h.setMP("m", 60)
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.sure()
		assert.ElementsMatch(t, x.Strs("unlock_only_spells"), v6dSkillsAmong(h, "c", v6dElementSpells))
		_, err := h.try(Command{Kind: "skill", Actor: "c", Skill: "scorch", Target: "E"})
		assert.Equal(t, x.Bool("unlock_only_casts"), err == nil, "%v", err)
		assert.ElementsMatch(t, x.Strs("manual_spells"), v6dSkillsAmong(h, "m", v6dElementSpells))
	})

	t.Run("D-fire-3", func(t *testing.T) {
		x := v6Expect(t, "D-fire-3")
		h := v6Arena(t)
		v6dCaster(h, "c", 3, 6, "fire", "firecraft")
		h.ground(6, 6, "g--")
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: []string{"adaptable"}})
		h.sure()
		B := h.baseWithout("c", "E", "scorch", func(f *v6H) {
			f.forget("c", "firecraft")
			f.forget("E", "adaptable")
			f.moveTo("E", 6, 9)
		})
		assert.Equal(t, x.Int("at100"), v6Floor(100, x.Float("k")))
		b := v6dOne(t, h, h.skill("c", "scorch", "E"), "c", "E")
		assert.Equal(t, x.Bool("crit"), b.Crit)
		assert.Equal(t, v6Floor(B, x.Float("k")), b.Damage, "B %.1f", B)
		assert.Equal(t, x.Str("cell_after"), h.cell(6, 6))
	})
}

func TestV6D_Water(t *testing.T) {
	t.Run("D-water-1", func(t *testing.T) {
		x := v6Expect(t, "D-water-1")
		h := v6Arena(t)
		v6dCaster(h, "c", 3, 6, "water")
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.sure()
		assert.ElementsMatch(t, x.Strs("spells"), v6dSkillsAmong(h, "c", v6dElementSpells))
		B := h.baseWithout("c", "E", "torrent", nil)
		b := v6dOne(t, h, h.skill("c", "torrent", "E"), "c", "E")
		assert.Equal(t, v6Floor(B, x.Float("k")), b.Damage)
		assert.Equal(t, 60-x.Int("mp_cost"), h.unit("c").MP)
	})

	t.Run("D-water-2", func(t *testing.T) {
		x := v6Expect(t, "D-water-2")
		h := v6Arena(t)
		v6dCaster(h, "s", 3, 2, "swim", "flood")
		h.place("n", v6Unit{Class: "marine", X: 3, Y: 6})
		h.setMP("n", 60)
		v6dCaster(h, "w", 3, 10, "water")
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 2})
		h.sure()
		assert.ElementsMatch(t, x.Strs("swim_flood_spells"), v6dSkillsAmong(h, "s", v6dElementSpells))
		assert.ElementsMatch(t, x.Strs("marine_spells"), v6dSkillsAmong(h, "n", v6dElementSpells))
		assert.ElementsMatch(t, x.Strs("water_spells"), v6dSkillsAmong(h, "w", v6dElementSpells))
		_, err := h.try(Command{Kind: "skill", Actor: "s", Skill: "torrent", Target: "E"})
		assert.Equal(t, x.Bool("swim_flood_casts"), err == nil, "%v", err)
	})

	t.Run("D-water-3", func(t *testing.T) {
		x := v6Expect(t, "D-water-3")
		h := v6Arena(t)
		v6dCaster(h, "c", 3, 6, "water", "flood")
		h.place("S", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: []string{"swim"}})
		h.mark(6, 6, "water", 3)
		h.sure()
		B := h.baseWithout("c", "S", "torrent", func(f *v6H) {
			f.forget("c", "flood")
			f.forget("S", "swim")
			f.moveTo("S", 6, 9)
		})
		assert.Equal(t, x.Int("at100"), v6Floor(100, x.Float("k")))
		b := v6dOne(t, h, h.skill("c", "torrent", "S"), "c", "S")
		assert.Equal(t, x.Bool("crit"), b.Crit)
		assert.Equal(t, v6Floor(B, x.Float("k")), b.Damage, "B %.1f", B)
		assert.Equal(t, x.Str("cell_after"), h.cell(6, 6))
	})
}

func TestV6D_Earth(t *testing.T) {
	t.Run("D-earth-1", func(t *testing.T) {
		x := v6Expect(t, "D-earth-1")
		h := v6Arena(t)
		v6dCaster(h, "c", 3, 6, "earth")
		h.place("E", v6Unit{Side: "enemy", X: 7, Y: 6})
		h.place("F", v6Unit{Side: "enemy", X: 8, Y: 6})
		h.sure()
		assert.ElementsMatch(t, x.Strs("spells"), v6dSkillsAmong(h, "c", v6dElementSpells))
		assert.Equal(t, x.Bool("reach_4"), v6dCanCast(h, "c", "rockfall", "E"))
		assert.Equal(t, x.Bool("reach_5"), v6dCanCast(h, "c", "rockfall", "F"))
		B := h.baseWithout("c", "E", "rockfall", nil)
		b := v6dOne(t, h, h.skill("c", "rockfall", "E"), "c", "E")
		assert.Equal(t, v6Floor(B, x.Float("k")), b.Damage)
		assert.Equal(t, 60-x.Int("mp_cost"), h.unit("c").MP)
	})

	t.Run("D-earth-2", func(t *testing.T) {
		x := v6Expect(t, "D-earth-2")
		ground := map[string]string{"hill": "u--", "waste": "d--", "grass": "g--"}
		row := map[string]int{"hill": 2, "waste": 6, "grass": 10}
		require.ElementsMatch(t, x.Sub("k").Keys(), keys(ground))
		h := v6Arena(t)
		for name, g := range ground {
			h.ground(6, row[name], g)
			v6dCaster(h, "c_"+name, 3, row[name], "earth")
			h.place("E_"+name, v6Unit{Side: "enemy", X: 6, Y: row[name]})
		}
		h.sure()
		B := h.baseWithout("c_hill", "E_hill", "rockfall", func(f *v6H) { f.moveTo("E_hill", 9, 2) })
		for _, name := range x.Sub("k").Keys() {
			k := x.Sub("k").Float(name)
			assert.Equal(t, x.Sub("at100").Int(name), v6Floor(100, k), name)
			b := v6dOne(t, h, h.skill("c_"+name, "rockfall", "E_"+name), "c_"+name, "E_"+name)
			assert.Equal(t, v6Floor(B, k), b.Damage, "%s (B %.1f)", name, B)
		}
	})

	t.Run("D-earth-3", func(t *testing.T) {
		x := v6Expect(t, "D-earth-3")
		h := v6Arena(t)
		v6dCaster(h, "c", 3, 6, "earth", "earthcraft")
		v6dCaster(h, "c2", 3, 9, "earth", "earthcraft")
		h.place("D", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: []string{"diamond", "diamond_2"}})
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 9})
		h.sure()
		bs := h.blows(h.skill("c", "rockfall", "D"), "c", "D")
		require.Len(t, bs, 1)
		assert.Equal(t, x.Bool("diamond_hit"), bs[0].Hit)
		assert.Equal(t, x.Int("diamond_damage"), bs[0].Damage)
		assert.Equal(t, x.Str("diamond_cell"), h.cell(6, 6))
		B := h.baseWithout("c2", "E", "rockfall", func(f *v6H) { f.forget("c2", "earthcraft") })
		b := v6dOne(t, h, h.skill("c2", "rockfall", "E"), "c2", "E")
		assert.Equal(t, x.Bool("plain_crit"), b.Crit)
		assert.Equal(t, v6Floor(B, x.Float("plain_k")), b.Damage)
		assert.Equal(t, x.Str("plain_cell"), h.cell(6, 9))
	})
}

func TestV6D_Spread(t *testing.T) {
	t.Run("D-spread-1", func(t *testing.T) {
		x := v6Expect(t, "D-spread-1")
		h := v6Arena(t)
		v6dCaster(h, "c", 3, 6, "fire", "spread")
		for id, p := range map[string][2]int{"E0": {7, 6}, "E1": {7, 5}, "E2": {8, 6}, "E3": {7, 7}, "E4": {8, 7}} {
			h.place(id, v6Unit{Side: "enemy", X: p[0], Y: p[1]})
		}
		h.place("A", v6Unit{X: 6, Y: 6})
		h.sure()
		assert.ElementsMatch(t, x.Strs("spells"), v6dSkillsAmong(h, "c", v6dElementSpells))
		B := map[string]float64{}
		for _, id := range x.Strs("hit") {
			B[id] = h.rawDamage("c", id, "fire_array")
		}
		r := h.skill("c", "fire_array", "E0")
		for _, id := range x.Strs("hit") {
			b := v6dOne(t, h, r, "c", id)
			assert.Equal(t, v6Floor(B[id], x.Float("k")), b.Damage, id)
		}
		for _, id := range x.Strs("spared") {
			assert.Empty(t, h.blows(r, "c", id), id)
		}
		assert.Equal(t, 60-x.Int("mp_cost"), h.unit("c").MP)
	})

	t.Run("D-spread-2", func(t *testing.T) {
		x := v6Expect(t, "D-spread-2")
		h := v6Arena(t)
		v6dCaster(h, "c", 3, 6, "fire", "spread", "spread_2")
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.sure()
		assert.ElementsMatch(t, x.Strs("spread_2_requires"), h.e.data.Traits["spread_2"].Requires, "D-142")
		assert.ElementsMatch(t, x.Strs("spells"), v6dSkillsAmong(h, "c", v6dElementSpells))
		B := h.rawDamage("c", "E", "terrain_fire")
		r := h.skillAt("c", "terrain_fire", 6, 6)
		b := v6dOne(t, h, r, "c", "E")
		assert.Equal(t, v6Floor(B, x.Float("k")), b.Damage)
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				assert.Equal(t, x.Str("mark_cell"), h.cell(6+dx, 6+dy), "(%d,%d)", 6+dx, 6+dy)
			}
		}
		assert.Equal(t, x.Str("outside_cell"), h.cell(8, 6))
		assert.Equal(t, 60-x.Int("mp_cost"), h.unit("c").MP)
	})

	t.Run("D-spread-3", func(t *testing.T) {
		x := v6Expect(t, "D-spread-3")
		h := v6Arena(t)
		v6dCaster(h, "c", 3, 6, "water", "spread")
		h.place("S0", v6Unit{Side: "enemy", X: 7, Y: 6, Traits: []string{"swim"}})
		h.place("E1", v6Unit{Side: "enemy", X: 7, Y: 5})
		h.place("E2", v6Unit{Side: "enemy", X: 8, Y: 6})
		h.mark(8, 6, "water", 3)
		h.sure()
		B := h.rawDamage("c", "E1", "water_array")
		r := h.skill("c", "water_array", "S0")
		for _, id := range []string{"S0", "E1", "E2"} {
			k := x.Sub("k").Float(id)
			assert.Equal(t, x.Sub("at100").Int(id), v6Floor(100, k), id)
			assert.Equal(t, v6Floor(B, k), v6dOne(t, h, r, "c", id).Damage, "%s (B %.1f)", id, B)
		}
	})

	t.Run("D-spread-4", func(t *testing.T) {
		x := v6Expect(t, "D-spread-4")
		configs := x.Sub("configs")
		want := x.Sub("spells")
		h := v6Arena(t)
		y := 0
		for _, name := range configs.Keys() {
			for i, el := range []string{"fire", "water", "earth"} {
				id := name + "_" + el
				h.place(id, v6Unit{X: 1 + 5*i, Y: y, Traits: append([]string{el}, configs.Strs(name)...)})
			}
			y++
		}
		for _, name := range configs.Keys() {
			for _, el := range []string{"fire", "water", "earth"} {
				id := name + "_" + el
				assert.ElementsMatch(t, want.Sub(name).Strs(el), v6dSkillsAmong(h, id, v6dElementSpells), id)
			}
		}
	})
}

func TestV6D_SchemeSupport(t *testing.T) {
	t.Run("D-scheme_support-1", func(t *testing.T) {
		x := v6Expect(t, "D-scheme_support-1")
		h := v6Arena(t)
		v6dCaster(h, "c", 3, 6, "fire", "scheme_support")
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.place("F", v6Unit{Side: "enemy", X: 7, Y: 6})
		h.sure()
		assert.ElementsMatch(t, x.Strs("spells"), v6dSkillsAmong(h, "c", v6dElementSpells))
		assert.Equal(t, x.Bool("reach_3"), v6dCanCast(h, "c", "blaze", "E"))
		assert.Equal(t, x.Bool("reach_4"), v6dCanCast(h, "c", "blaze", "F"))
		B := h.baseWithout("c", "E", "blaze", nil)
		b := v6dOne(t, h, h.skill("c", "blaze", "E"), "c", "E")
		assert.Equal(t, v6Floor(B, x.Float("k")), b.Damage)
		assert.Equal(t, 60-x.Int("mp_cost"), h.unit("c").MP)
	})

	t.Run("D-scheme_support-2", func(t *testing.T) {
		x := v6Expect(t, "D-scheme_support-2")
		top := []string{"inferno", "fire_dragon"}
		h := v6Arena(t)
		v6dCaster(h, "s1", 3, 2, "fire", "spread", "scheme_support")
		v6dCaster(h, "s2", 3, 6, "fire", "spread", "spread_2", "scheme_support")
		h.place("E0", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.place("E1", v6Unit{Side: "enemy", X: 6, Y: 5})
		h.place("E2", v6Unit{Side: "enemy", X: 6, Y: 2})
		h.sure()
		assert.ElementsMatch(t, x.Strs("top_spread1"), v6dSkillsAmong(h, "s1", top))
		assert.Equal(t, x.Bool("spread1_casts"), v6dCanCast(h, "s1", "fire_dragon", "E2"))
		assert.ElementsMatch(t, x.Strs("top_spread2"), v6dSkillsAmong(h, "s2", top))
		assert.Subset(t, v6dSkillsAmong(h, "s2", v6dElementSpells), x.Strs("kept_spread2"), "강화 뒤에도 남는 책략")
		B := map[string]float64{"E0": h.rawDamage("s2", "E0", "fire_dragon"), "E1": h.rawDamage("s2", "E1", "fire_dragon")}
		r := h.skill("s2", "fire_dragon", "E0")
		for _, id := range []string{"E0", "E1"} {
			assert.Equal(t, v6Floor(B[id], x.Float("k")), v6dOne(t, h, r, "s2", id).Damage, id)
		}
		assert.Equal(t, 60-x.Int("mp_cost"), h.unit("s2").MP)
	})

	t.Run("D-scheme_support-3", func(t *testing.T) {
		x := v6Expect(t, "D-scheme_support-3")
		h := v6Arena(t)
		h.place("c", v6Unit{X: 2, Y: 6, Traits: []string{"water", "cunning"},
			Deputy: &v6Unit{Stats: [6]int{10, 10, 10, 10, 10, 10}, Traits: []string{"scheme_support"}}})
		h.setMP("c", 60)
		h.place("S", v6Unit{Side: "enemy", X: 7, Y: 6, Traits: []string{"swim"}})
		h.place("T", v6Unit{Side: "enemy", X: 8, Y: 6})
		h.sure()
		assert.Subset(t, v6dSkillsAmong(h, "c", v6dElementSpells), x.Strs("spells_include"))
		assert.Equal(t, x.Bool("reach_5"), v6dCanCast(h, "c", "rapids", "S"))
		assert.Equal(t, x.Bool("reach_6"), v6dCanCast(h, "c", "rapids", "T"))
		B := h.baseWithout("c", "S", "rapids", func(f *v6H) { f.forget("S", "swim") })
		assert.Equal(t, x.Int("at100"), v6Floor(100, x.Float("k")))
		b := v6dOne(t, h, h.skill("c", "rapids", "S"), "c", "S")
		assert.Equal(t, v6Floor(B, x.Float("k")), b.Damage)
		assert.Equal(t, 60-x.Int("mp_cost"), h.unit("c").MP)
	})
}

func TestV6D_EightFormation(t *testing.T) {
	statuses := func(t *testing.T, h *v6H, x v6X, key string, ids ...string) {
		t.Helper()
		for _, id := range ids {
			for _, s := range []string{"attack", "defense"} {
				assert.Equal(t, x.Ints(key), v6dStatus(h, id, s), "%s %s", id, s)
			}
		}
	}

	t.Run("D-eight_formation-1", func(t *testing.T) {
		x := v6Expect(t, "D-eight_formation-1")
		h := v6Arena(t)
		h.place("P", v6Unit{X: 3, Y: 6, Traits: []string{"eight_formation"}})
		h.setMP("P", x.Int("mp_cost"))
		h.place("A", v6Unit{X: 6, Y: 6})
		h.place("B", v6Unit{X: 5, Y: 5})
		h.place("C", v6Unit{X: 4, Y: 6})
		h.place("E1", v6Unit{Side: "enemy", X: 7, Y: 7})
		h.place("E2", v6Unit{Side: "enemy", X: 6, Y: 5})
		h.place("E3", v6Unit{Side: "enemy", X: 8, Y: 6})
		h.sure()
		h.skill("P", "eightfold", "A")
		statuses(t, h, x, "ally", "A", "B")
		statuses(t, h, x, "enemy", "E1", "E2")
		statuses(t, h, x, "outside", "C", "E3", "P")
		assert.Equal(t, x.Int("mp_after"), h.unit("P").MP)
	})

	t.Run("D-eight_formation-2", func(t *testing.T) {
		x := v6Expect(t, "D-eight_formation-2")
		h := v6Arena(t)
		h.place("P", v6Unit{X: 3, Y: 6, Traits: []string{"eight_formation"}})
		h.place("A", v6Unit{X: 6, Y: 6})
		h.place("E", v6Unit{Side: "enemy", X: 7, Y: 7})
		h.sure()
		h.setMP("P", x.Int("mp_short"))
		_, err := h.try(Command{Kind: "skill", Actor: "P", Skill: "eightfold", Target: "A"})
		assert.Equal(t, x.Bool("short_casts"), err == nil, "%v", err)
		h.setMP("P", x.Int("mp_short")+1)
		h.skill("P", "eightfold", "A")
		steps := x.Sub("timeline")
		check := func(step string) {
			t.Helper()
			s := steps.Sub(step)
			assert.Equal(t, s.Ints("ally"), v6dStatus(h, "A", "attack"), "%s ally", step)
			assert.Equal(t, s.Ints("enemy"), v6dStatus(h, "E", "attack"), "%s enemy", step)
		}
		check("cast")
		h.endSide()
		check("r1_ally_end")
		h.endSide()
		check("r1_enemy_end")
		h.endSide()
		check("r2_ally_end")
		h.endSide()
		check("r2_enemy_end")
	})

	t.Run("D-eight_formation-3", func(t *testing.T) {
		x := v6Expect(t, "D-eight_formation-3")
		h := v6Arena(t)
		h.place("P", v6Unit{X: 3, Y: 6, Traits: []string{"eight_formation"}})
		h.setMP("P", 80)
		h.place("A", v6Unit{X: 6, Y: 6})
		h.place("I", v6Unit{Side: "enemy", X: 7, Y: 6, Traits: []string{"insight"}})
		h.place("N", v6Unit{Side: "enemy", X: 6, Y: 7})
		h.place("S", v6Unit{Side: "enemy", X: 5, Y: 5, Traits: []string{"strict_order"}})
		h.sure()
		h.skill("P", "eightfold", "A")
		statuses(t, h, x, "ally", "A")
		statuses(t, h, x, "insight", "I")
		statuses(t, h, x, "plain_enemy", "N")
		statuses(t, h, x, "strict_order", "S")
	})
}

func TestV6D_SpellMimic(t *testing.T) {
	t.Run("D-spell_mimic-1", func(t *testing.T) {
		x := v6Expect(t, "D-spell_mimic-1")
		h := v6Arena(t)
		v6dCaster(h, "M", 5, 6, "spell_mimic")
		h.place("S", v6Unit{X: 5, Y: 5, Traits: []string{"fire"}})
		h.place("E", v6Unit{Side: "enemy", X: 8, Y: 6})
		h.sure()
		assert.ElementsMatch(t, x.Strs("spells"), v6dSkillsAmong(h, "M", v6dElementSpells))
		B := h.baseWithout("M", "E", "scorch", nil)
		b := v6dOne(t, h, h.skill("M", "scorch", "E"), "M", "E")
		assert.Equal(t, v6Floor(B, x.Float("k")), b.Damage)
		assert.Equal(t, 60-x.Int("mp_cost"), h.unit("M").MP)
	})

	t.Run("D-spell_mimic-2", func(t *testing.T) {
		x := v6Expect(t, "D-spell_mimic-2")
		h := v6Arena(t)
		v6dCaster(h, "M", 5, 6, "spell_mimic")
		h.place("S1", v6Unit{X: 6, Y: 7, Traits: []string{"fire"}})
		h.place("S2", v6Unit{X: 5, Y: 8, Traits: []string{"earth"}})
		h.place("S3", v6Unit{Class: "archer", X: 4, Y: 6, Traits: []string{"volley"}})
		v6dCaster(h, "M2", 6, 6, "spell_mimic")
		h.place("S4", v6Unit{X: 7, Y: 6, Traits: []string{"water"}})
		among := append(slices.Clone(v6dElementSpells), "barrage")
		have := v6dSkillsAmong(h, "M", among)
		for _, s := range x.Strs("m_lacks") {
			assert.NotContains(t, have, s)
		}
		assert.Subset(t, v6dSkillsAmong(h, "M2", among), x.Strs("m2_has"))
	})

	t.Run("D-spell_mimic-3", func(t *testing.T) {
		x := v6Expect(t, "D-spell_mimic-3")
		h := v6Arena(t)
		v6dCaster(h, "M", 5, 6, "spell_mimic")
		h.place("W", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: []string{"water", "swim"}})
		h.sure()
		assert.Subset(t, v6dSkillsAmong(h, "M", v6dElementSpells), x.Strs("spells_include"))
		B := h.baseWithout("M", "W", "torrent", func(f *v6H) { f.forget("W", "swim") })
		assert.Equal(t, x.Int("at100"), v6Floor(100, x.Float("k")))
		b := v6dOne(t, h, h.skill("M", "torrent", "W"), "M", "W")
		assert.Equal(t, v6Floor(B, x.Float("k")), b.Damage)
	})
}

func TestV6D_Chain(t *testing.T) {
	t.Run("D-chain-1", func(t *testing.T) {
		x := v6Expect(t, "D-chain-1")
		h := v6Arena(t)
		v6dCaster(h, "c", 3, 6, "fire", "chain")
		h.place("E1", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.place("E2", v6Unit{Side: "enemy", X: 7, Y: 7})
		h.place("E3", v6Unit{Side: "enemy", X: 6, Y: 5})
		h.setHP("E2", x.Int("weak_hp"))
		h.sure()
		B := h.rawDamage("c", "E2", "scorch")
		r := h.skill("c", "scorch", "E1")
		for id, n := range map[string]int{"E1": x.Int("blows_e1"), "E2": x.Int("blows_e2"), "E3": x.Int("blows_e3")} {
			assert.Len(t, h.blows(r, "c", id), n, id)
		}
		assert.Equal(t, v6Floor(B, x.Float("k")), v6dOne(t, h, r, "c", "E2").Damage)
		assert.Equal(t, 60-x.Int("mp_cost"), h.unit("c").MP)
	})

	t.Run("D-chain-2", func(t *testing.T) {
		x := v6Expect(t, "D-chain-2")
		h := v6Arena(t)
		v6dCaster(h, "c", 3, 6, "fire", "chain")
		h.place("E1", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.place("E2", v6Unit{Side: "enemy", X: 6, Y: 8})
		h.place("A", v6Unit{X: 7, Y: 6})
		h.setHP("E2", 1000)
		h.setHP("A", 1000)
		h.sure()
		r := h.skill("c", "scorch", "E1")
		assert.Len(t, h.blows(r, "c", ""), x.Int("single_blows"), "E2 is two cells off, A is c's own side")

		g := v6Arena(t)
		v6dCaster(g, "c", 3, 6, "fire", "spread", "chain")
		g.place("E1", v6Unit{Side: "enemy", X: 6, Y: 6})
		g.place("E4", v6Unit{Side: "enemy", X: 7, Y: 7})
		g.setHP("E4", 1000)
		g.sure()
		r = g.skill("c", "fire_array", "E1")
		assert.Len(t, g.blows(r, "c", "E4"), x.Int("area_chain_blows"), "연환은 단일 책략만")
		assert.Len(t, g.blows(r, "c", "E1"), x.Int("aimed_blows"))
	})

	t.Run("D-chain-3", func(t *testing.T) {
		x := v6Expect(t, "D-chain-3")
		h := v6Arena(t)
		v6dCaster(h, "c", 3, 6, "fire", "chain", "tenacity")
		h.place("E1", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.place("E2", v6Unit{Side: "enemy", X: 7, Y: 7, Stats: [6]int{50, 50, 50, 50, 50, 40}, Traits: []string{"adaptable"}})
		require.Equal(t, x.Int("e2_max_hp"), h.maxHP("E2"))
		h.setHP("E2", x.Int("e2_hp"))
		h.sure()
		B1 := h.baseWithout("c", "E1", "scorch", func(f *v6H) { f.forget("c", "tenacity") })
		B2 := h.baseWithout("c", "E2", "scorch", func(f *v6H) {
			f.forget("c", "tenacity")
			f.forget("E2", "adaptable")
		})
		r := h.skill("c", "scorch", "E1")
		assert.Equal(t, v6Floor(B1, x.Float("k_e1")), v6dOne(t, h, r, "c", "E1").Damage)
		assert.Equal(t, x.Int("at100_e2"), v6Floor(100, x.Float("k_e2")))
		assert.Equal(t, v6Floor(B2, x.Float("k_e2")), v6dOne(t, h, r, "c", "E2").Damage, "B2 %.1f", B2)
	})
}

func TestV6D_Tenacity(t *testing.T) {
	half := [6]int{50, 50, 50, 50, 50, 40} // 매력 40: 최대 병력 1,980

	t.Run("D-tenacity-1", func(t *testing.T) {
		x := v6Expect(t, "D-tenacity-1")
		h := v6Arena(t)
		v6dCaster(h, "c", 3, 6, "fire", "tenacity")
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 6, Stats: half})
		require.Equal(t, x.Int("max_hp"), h.maxHP("E"))
		h.setHP("E", x.Int("hp"))
		h.sure()
		B := h.baseWithout("c", "E", "scorch", func(f *v6H) { f.forget("c", "tenacity") })
		assert.Equal(t, x.Int("at100"), v6Floor(100, x.Float("k")))
		b := v6dOne(t, h, h.skill("c", "scorch", "E"), "c", "E")
		assert.Equal(t, v6Floor(B, x.Float("k")), b.Damage, "B %.1f", B)
	})

	t.Run("D-tenacity-2", func(t *testing.T) {
		x := v6Expect(t, "D-tenacity-2")
		v := x.Sub("variants")
		sturdy := [6]int{50, 50, 50, 50, 50, 100} // 매력 100: 최대 병력 2,520, 25%(630)도 피해보다 크다
		for _, name := range v.Keys() {
			c := v.Sub(name)
			h := v6Arena(t)
			if c.Bool("physical") {
				h.place("c", v6Unit{Class: "archer", X: 3, Y: 6, Traits: []string{"tenacity"}})
			} else {
				v6dCaster(h, "c", 3, 6, "fire", "tenacity")
			}
			h.place("E", v6Unit{Side: "enemy", X: 5, Y: 6, Stats: sturdy})
			require.Equal(t, x.Int("max_hp"), h.maxHP("E"))
			h.setHP("E", c.Int("hp"))
			h.sure()
			skill := "scorch"
			if c.Bool("physical") {
				skill = ""
			}
			B := h.baseWithout("c", "E", skill, func(f *v6H) { f.forget("c", "tenacity") })
			var r Result
			if c.Bool("physical") {
				r = h.attack("c", "E")
			} else {
				r = h.skill("c", "scorch", "E")
			}
			assert.Equal(t, v6Floor(B, c.Float("k")), v6dOne(t, h, r, "c", "E").Damage, "%s (B %.1f)", name, B)
		}
	})

	t.Run("D-tenacity-3", func(t *testing.T) {
		x := v6Expect(t, "D-tenacity-3")
		h := v6Arena(t)
		v6dCaster(h, "c", 3, 6, "water", "tenacity")
		h.place("S", v6Unit{Side: "enemy", X: 6, Y: 6, Stats: half, Traits: []string{"swim"}})
		require.Equal(t, x.Int("max_hp"), h.maxHP("S"))
		h.setHP("S", x.Int("hp"))
		h.status("S", "magic_guard", 3, 1) // 교변
		h.sure()
		B := h.baseWithout("c", "S", "torrent", func(f *v6H) {
			f.forget("c", "tenacity")
			f.forget("S", "swim")
			f.unstatus("S", "magic_guard")
		})
		assert.Equal(t, x.Int("at100"), v6Floor(100, x.Float("k")))
		b := v6dOne(t, h, h.skill("c", "torrent", "S"), "c", "S")
		assert.Equal(t, v6Floor(B, x.Float("k")), b.Damage, "B %.1f", B)
	})
}

func TestV6D_Cunning(t *testing.T) {
	t.Run("D-cunning-1", func(t *testing.T) {
		x := v6Expect(t, "D-cunning-1")
		h := v6Arena(t)
		v6dCaster(h, "c", 2, 6, "fire", "cunning")
		h.place("E6", v6Unit{Side: "enemy", X: 8, Y: 6})
		h.place("E7", v6Unit{Side: "enemy", X: 9, Y: 6})
		h.sure()
		assert.Equal(t, x.Bool("reach_6"), v6dCanCast(h, "c", "scorch", "E6"))
		assert.Equal(t, x.Bool("reach_7"), v6dCanCast(h, "c", "scorch", "E7"))
		B := h.baseWithout("c", "E6", "scorch", nil)
		assert.Equal(t, v6Floor(B, x.Float("k")), v6dOne(t, h, h.skill("c", "scorch", "E6"), "c", "E6").Damage)
	})

	t.Run("D-cunning-2", func(t *testing.T) {
		x := v6Expect(t, "D-cunning-2")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "archer", X: 2, Y: 6, Traits: []string{"fire", "cunning"}})
		h.setMP("a", 60)
		h.place("E3", v6Unit{Side: "enemy", X: 5, Y: 6})
		h.place("E4", v6Unit{Side: "enemy", X: 2, Y: 10})
		h.place("E6", v6Unit{Side: "enemy", X: 8, Y: 6})
		h.sure()
		assert.Equal(t, x.Bool("shot_3"), v6dCanAttack(h, "a", "E3"))
		assert.Equal(t, x.Bool("shot_4"), v6dCanAttack(h, "a", "E4"))
		assert.Equal(t, x.Bool("spell_6"), v6dCanCast(h, "a", "scorch", "E6"))
	})

	t.Run("D-cunning-3", func(t *testing.T) {
		x := v6Expect(t, "D-cunning-3")
		setup := func() *v6H {
			h := v6Arena(t)
			v6dCaster(h, "c", 2, 6, "fire", "cunning")
			h.status("c", "range", 3, x.Int("range_buff"))
			h.place("W", v6Unit{Side: "enemy", X: 10, Y: 6, Traits: []string{"magic_ward", "magic_ward_2"}})
			h.place("V", v6Unit{Side: "enemy", X: 11, Y: 6})
			h.sure()
			return h
		}
		h := setup()
		assert.Equal(t, x.Bool("reach_8"), v6dCanCast(h, "c", "scorch", "W"))
		assert.Equal(t, x.Bool("reach_9"), v6dCanCast(h, "c", "scorch", "V"))
		assert.InDelta(t, x.Float("hit"), h.hitChance("c", "W", "scorch"), 1e-9)
		for name, roll := range map[string]int{"lands_at": x.Int("hit") - 1, "misses_at": x.Int("hit")} {
			g := setup()
			g.pin(rollHit, roll)
			bs := g.blows(g.skill("c", "scorch", "W"), "c", "W")
			require.Len(t, bs, 1, name)
			assert.Equal(t, name == "lands_at", bs[0].Hit, "%s %d", name, roll)
		}
	})
}

func TestV6D_MagicWard(t *testing.T) {
	t.Run("D-magic_ward-1", func(t *testing.T) {
		x := v6Expect(t, "D-magic_ward-1")
		setup := func() *v6H {
			h := v6Arena(t)
			v6dCaster(h, "c", 3, 6, "fire")
			h.place("W", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: []string{"magic_ward"}})
			h.place("N", v6Unit{Side: "enemy", X: 6, Y: 8})
			h.sure()
			return h
		}
		h := setup()
		assert.InDelta(t, x.Float("control_hit"), h.hitChance("c", "N", "scorch"), 1e-9)
		assert.InDelta(t, x.Float("hit"), h.hitChance("c", "W", "scorch"), 1e-9)
		land := setup()
		land.pin(rollHit, x.Int("hit")-1)
		B := land.baseWithout("c", "W", "scorch", nil)
		b := v6dOne(t, land, land.skill("c", "scorch", "W"), "c", "W")
		assert.True(t, b.Hit)
		assert.Equal(t, v6Floor(B, x.Float("k")), b.Damage)
		miss := setup()
		miss.pin(rollHit, x.Int("hit"))
		bs := miss.blows(miss.skill("c", "scorch", "W"), "c", "W")
		require.Len(t, bs, 1)
		assert.True(t, bs[0].Miss)
		assert.Equal(t, x.Int("miss_damage"), bs[0].Damage)
	})

	t.Run("D-magic_ward-2", func(t *testing.T) {
		x := v6Expect(t, "D-magic_ward-2")
		h := v6Arena(t)
		h.place("W", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: []string{"magic_ward", "magic_ward_2"}})
		v6dCaster(h, "c", 3, 6, "fire")
		v6dCaster(h, "s", 3, 8, "stratagem")
		h.place("a", v6Unit{Class: "archer", X: 6, Y: 3})
		h.place("P", v6Unit{X: 3, Y: 4, Traits: []string{"eight_formation"}})
		h.setMP("P", 80)
		h.sure()
		assert.InDelta(t, x.Float("scorch_hit"), h.hitChance("c", "W", "scorch"), 1e-9)
		assert.InDelta(t, x.Float("confuse_hit"), h.hitChance("s", "W", "confuse"), 1e-9)
		plain := h.fork()
		plain.forget("W", "magic_ward", "magic_ward_2")
		assert.InDelta(t, plain.hitChance("a", "W", ""), h.hitChance("a", "W", ""), 1e-9, "물리 사격 무관")
		assert.InDelta(t, x.Float("eightfold_hit"), h.hitChance("P", "W", "eightfold"), 1e-9, "D-470 복합 책략")
	})

	t.Run("D-magic_ward-3", func(t *testing.T) {
		x := v6Expect(t, "D-magic_ward-3")
		h := v6Arena(t)
		h.place("W", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: []string{"magic_ward", "magic_ward_2"}})
		v6dCaster(h, "g", 3, 6, "fire", "fire_god")
		h.place("hi", v6Unit{X: 3, Y: 4, Stats: [6]int{50, 50, 80, 50, 50, 50}, Traits: []string{"fire", "deep_scheme"}})
		h.place("lo", v6Unit{X: 3, Y: 8, Stats: [6]int{50, 50, 40, 50, 50, 50}, Traits: []string{"fire", "deep_scheme"}})
		h.sure()
		assert.InDelta(t, x.Float("fire_god_hit"), h.hitChance("g", "W", "scorch"), 1e-9)
		assert.InDelta(t, x.Float("deep_scheme_higher_int_hit"), h.hitChance("hi", "W", "scorch"), 1e-9)
		assert.InDelta(t, x.Float("deep_scheme_lower_int_hit"), h.hitChance("lo", "W", "scorch"), 1e-9)
	})
}

func TestV6D_FireStar(t *testing.T) {
	t.Run("D-fire_star-1", func(t *testing.T) {
		x := v6Expect(t, "D-fire_star-1")
		h := v6Arena(t)
		v6dCaster(h, "c", 3, 6, "fire")
		h.place("F", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: []string{"fire_star"}})
		h.sure()
		full := h.unit("F").HP
		bs := h.blows(h.skill("c", "scorch", "F"), "c", "F")
		require.Len(t, bs, 1)
		assert.Equal(t, x.Bool("hit"), bs[0].Hit)
		assert.Equal(t, x.Bool("crit"), bs[0].Crit)
		assert.Equal(t, x.Int("damage"), bs[0].Damage)
		assert.Equal(t, full-x.Int("damage"), h.unit("F").HP)
		assert.Equal(t, x.Str("cell_after"), h.cell(6, 6))
	})

	t.Run("D-fire_star-2", func(t *testing.T) {
		x := v6Expect(t, "D-fire_star-2")
		h := v6Arena(t)
		h.place("F", v6Unit{X: 5, Y: 6, Traits: []string{"fire_star"}})
		h.place("U", v6Unit{X: 8, Y: 6})
		h.place("Z", v6Unit{Side: "enemy", X: 14, Y: 1})
		h.mark(5, 6, "fire", 3)
		h.mark(8, 6, "fire", 3)
		h.ground(5, 7, "l-F")
		assert.Equal(t, x.Int("flame_cost"), v6dStepCost(h, "F", 5, 7), "화염(F) 진입 불가는 그대로")
		fHP, uHP := h.unit("F").HP, h.unit("U").HP
		h.nextOwnTurn()
		require.Equal(t, "l-e", h.cell(5, 6), "the ember is still there at the turn start")
		assert.Equal(t, x.Int("fire_star_loss"), fHP-h.unit("F").HP)
		assert.Equal(t, v6Floor(float64(h.maxHP("U")), x.Float("ember_ratio")), uHP-h.unit("U").HP)

		g := v6Arena(t)
		g.place("a", v6Unit{Class: "archer", X: 2, Y: 6, Traits: []string{"fire_arrow_art"}})
		g.setMP("a", 30)
		g.place("F", v6Unit{Side: "enemy", X: 5, Y: 6, Traits: []string{"fire_star"}})
		g.sure()
		B := g.baseWithout("a", "F", "fire_arrow", func(f *v6H) { f.forget("F", "fire_star") })
		b := v6dOne(t, g, g.skill("a", "fire_arrow", "F"), "a", "F")
		assert.Equal(t, v6Floor(B, x.Float("fire_arrow_k")), b.Damage, "D-471 화시는 물리 병법")
	})

	t.Run("D-fire_star-3", func(t *testing.T) {
		x := v6Expect(t, "D-fire_star-3")
		h := v6Arena(t)
		h.place("c", v6Unit{X: 3, Y: 6, Stats: [6]int{50, 50, 80, 50, 50, 50},
			Traits: []string{"fire", "spread", "firecraft", "fire_god", "deep_scheme", "spell_slowness"}})
		h.setMP("c", 60)
		h.place("F", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: []string{"fire_star"}})
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 5})
		h.sure()
		B := h.baseWithout("c", "E", "fire_array", func(f *v6H) { f.forget("c", "fire_god") })
		r := h.skill("c", "fire_array", "F")
		f := h.blows(r, "c", "F")
		require.Len(t, f, 1)
		assert.Equal(t, x.Bool("star_crit"), f[0].Crit)
		assert.Equal(t, x.Int("star_damage"), f[0].Damage)
		assert.Equal(t, x.Str("star_cell"), h.cell(6, 6))
		assert.Equal(t, x.Ints("star_speed"), v6dStatus(h, "F", "speed"), "D-110 피해 0 명중은 저하 없음")
		e := v6dOne(t, h, r, "c", "E")
		assert.Equal(t, x.Bool("plain_crit"), e.Crit)
		assert.Equal(t, x.Int("at100"), v6Floor(100, x.Float("plain_k")))
		assert.Equal(t, v6Floor(B, x.Float("plain_k")), e.Damage, "B %.1f", B)
		assert.Equal(t, x.Str("plain_cell"), h.cell(6, 5))
		assert.Equal(t, x.Ints("plain_speed"), v6dStatus(h, "E", "speed"))
	})
}
