
package core

// 영역 C: 약화·능력치 저하·약화 연장·파진·침식·허점. 기대값은 expected-C.json에서만 읽는다.

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// v6cCaster places an ally 서생 s at (x, y) with the traits and 60 spell points.
func v6cCaster(h *v6H, x, y int, traits ...string) {
	h.t.Helper()
	h.place("s", v6Unit{Class: "scholar", X: x, Y: y, Traits: traits})
	h.setMP("s", 60)
}

func TestV6C_Weaken(t *testing.T) {
	t.Run("C-weaken-1", func(t *testing.T) {
		x := v6Expect(t, "C-weaken-1")
		h := v6cPair(t, []string{"weaken"}, nil)
		v6cLanded(t, h.blows(h.attack("a", "d"), "a", "d"))
		v6cStatuses(t, h, "d", x.Sub("d"))
	})

	t.Run("C-weaken-2", func(t *testing.T) {
		x := v6Expect(t, "C-weaken-2")
		for name, traits := range map[string][]string{
			"stage2":  {"weaken", "weaken_2"},
			"stage3":  {"weaken", "weaken_2", "weaken_3"},
			"overlap": {"weaken", "spell_lower_agility"},
		} {
			h := v6cPair(t, traits, nil)
			v6cLanded(t, h.blows(h.attack("a", "d"), "a", "d"))
			v6cStatuses(t, h, "d", x.Sub(name))
		}
		z := v6cPair(t, []string{"weaken"}, []string{"counter_ward"})
		z.endSide()
		cs := v6cLanded(t, z.blows(z.attack("d", "a"), "a", "d"))
		require.Len(t, cs, 1)
		require.Equal(t, 0, cs[0].Damage, "반격피해감소로 a의 반격 피해 0")
		v6cStatuses(t, z, "d", x.Sub("zero_hit"))
	})

	t.Run("C-weaken-3", func(t *testing.T) {
		x := v6Expect(t, "C-weaken-3")
		for name, dTraits := range map[string][]string{"immune": {"strict_order"}, "plain": nil} {
			h := v6cPair(t, []string{"weaken", "status_double"}, dTraits)
			v6cLanded(t, h.blows(h.attack("a", "d"), "a", "d"))
			v6cStatuses(t, h, "d", x.Sub(name))
		}
	})

	t.Run("C-weaken-4", func(t *testing.T) {
		x := v6Expect(t, "C-weaken-4")
		h := v6Arena(t)
		v6cCaster(h, 3, 6, "fire", "weaken", "break_formation", "status_double")
		h.place("d", v6Unit{Side: "enemy", X: 5, Y: 6})
		h.sure()
		h.buff("d", "attack", "agility")
		v6cLanded(t, h.blows(h.skill("s", "scorch", "d"), "s", "d"))
		v6cStatuses(t, h, "d", x.Sub("d"))
	})
}

func TestV6C_StatusDouble(t *testing.T) {
	t.Run("C-status_double-1", func(t *testing.T) {
		x := v6Expect(t, "C-status_double-1")
		h := v6cPair(t, []string{"spell_lower_attack", "status_double"}, nil)
		v6cLanded(t, h.blows(h.attack("a", "d"), "a", "d"))
		v6cStatuses(t, h, "d", x.Sub("d"))
	})

	t.Run("C-status_double-2", func(t *testing.T) {
		x := v6Expect(t, "C-status_double-2")
		h := v6cPair(t, []string{"spell_lower_attack", "status_double", "status_double_2"}, nil)
		v6cLanded(t, h.blows(h.attack("a", "d"), "a", "d"))
		v6cStatuses(t, h, "d", x.Sub("stage2"))

		c := v6cPair(t, []string{"liaolai", "status_double", "status_double_2"}, nil)
		c.status("a", "sure_crit", 1, 0)
		bs := v6cLanded(t, c.blows(c.attack("a", "d"), "a", "d"))
		require.True(t, bs[0].Crit)
		v6cStatuses(t, c, "d", x.Sub("crit_confusion"))

		m := v6cPair(t, []string{"meteor_strike", "status_double", "status_double_2"}, nil)
		v6cLanded(t, m.blows(m.attack("a", "d"), "a", "d"))
		v6cStatuses(t, m, "d", x.Sub("certain_disarm"))
	})

	t.Run("C-status_double-3", func(t *testing.T) {
		x := v6Expect(t, "C-status_double-3")
		h := v6cPair(t, []string{"side_strike", "spell_lower_agility", "status_double", "status_double_2"}, nil)
		h.place("d2", v6Unit{Side: "enemy", X: 6, Y: 5, Traits: []string{"composure"}})
		h.place("d3", v6Unit{Side: "enemy", X: 6, Y: 7})
		h.attack("a", "d")
		for _, step := range []string{"after_hit", "enemy_turn_start", "after_enemy_end"} {
			if step != "after_hit" {
				h.endSide()
			}
			v := x.Sub(step)
			for _, id := range v.Keys() {
				v6cStatuses(t, h, id, v.Sub(id))
			}
		}
	})
}

// v6cLowered checks that a's plain hit on d leaves exactly the statuses the case names, and the stat
// coefficient of the lowered stat when the case gives one.
func v6cLowered(t *testing.T, id, trait, stat string) {
	t.Helper()
	x := v6Expect(t, id)
	h := v6cPair(t, []string{trait}, nil)
	base := h.fork()
	v6cLanded(t, h.blows(h.attack("a", "d"), "a", "d"))
	v6cStatuses(t, h, "d", x.Sub("d"))
	if x.Has("coeff") {
		get := map[string]func(Stats) int{
			"attack": func(s Stats) int { return s.Attack }, "defense": func(s Stats) int { return s.Defense },
			"mind": func(s Stats) int { return s.Mind }, "agility": func(s Stats) int { return s.Agility },
			"morale": func(s Stats) int { return s.Morale },
		}[stat]
		assert.Equal(t, v6Floor(float64(get(base.stats("d"))), x.Float("coeff")), get(h.stats("d")), "%s 전투 수치", stat)
	}
}

func TestV6C_SpellLowerAttack(t *testing.T) {
	t.Run("C-spell_lower_attack-1", func(t *testing.T) {
		v6cLowered(t, "C-spell_lower_attack-1", "spell_lower_attack", "attack")
	})

	t.Run("C-spell_lower_attack-2", func(t *testing.T) {
		x := v6Expect(t, "C-spell_lower_attack-2")
		h := v6cPair(t, []string{"spell_lower_attack"}, []string{"fortune"})
		h.setHP("d", 1)
		bs := v6cLanded(t, h.blows(h.attack("a", "d"), "a", "d"))
		require.Len(t, bs, 1)
		assert.Equal(t, x.Int("fortune_damage"), bs[0].Damage, "호운: 병력 1로 버팀")
		v6cStatuses(t, h, "d", x.Sub("fortune"))
	})

	t.Run("C-spell_lower_attack-3", func(t *testing.T) {
		x := v6Expect(t, "C-spell_lower_attack-3")
		i := v6cPair(t, []string{"spell_lower_attack"}, []string{"strict_order"})
		v6cLanded(t, i.blows(i.attack("a", "d"), "a", "d"))
		v6cStatuses(t, i, "d", x.Sub("immune"))

		h := v6cPair(t, []string{"spell_lower_attack"}, nil)
		B := h.baseWithout("d", "a", "", func(f *v6H) { f.debuff("d", "attack") })
		r := h.attack("a", "d")
		v6cStatuses(t, h, "d", x.Sub("plain"))
		v6cKs(t, v6cLanded(t, h.blows(r, "d", "a")), B, []float64{x.Float("counter_k")}, []int{x.Int("counter_at100")})
	})
}

func TestV6C_SpellLowerDefense(t *testing.T) {
	t.Run("C-spell_lower_defense-1", func(t *testing.T) {
		v6cLowered(t, "C-spell_lower_defense-1", "spell_lower_defense", "defense")
	})

	t.Run("C-spell_lower_defense-2", func(t *testing.T) {
		x := v6Expect(t, "C-spell_lower_defense-2")
		h := v6Arena(t)
		v6cCaster(h, 3, 6, "fire", "spell_lower_defense")
		h.place("d", v6Unit{Side: "enemy", X: 5, Y: 6})
		h.sure()
		v6cLanded(t, h.blows(h.skill("s", "scorch", "d"), "s", "d"))
		v6cStatuses(t, h, "d", x.Sub("spell"))

		e := v6Arena(t)
		e.place("a", v6Unit{Class: "pikeman", X: 5, Y: 6, Equip: []string{"great_axe"}})
		e.place("d", v6Unit{Side: "enemy", X: 6, Y: 6})
		e.sure()
		v6cLanded(t, e.blows(e.attack("a", "d"), "a", "d"))
		v6cStatuses(t, e, "d", x.Sub("equip"))
	})

	t.Run("C-spell_lower_defense-3", func(t *testing.T) {
		x := v6Expect(t, "C-spell_lower_defense-3")
		h := v6cPair(t, []string{"side_strike", "spell_lower_defense"}, nil)
		h.place("f1", v6Unit{Side: "enemy", X: 6, Y: 5, Traits: []string{"strict_order"}})
		h.place("f2", v6Unit{Side: "enemy", X: 6, Y: 7})
		r := h.attack("a", "d")
		for _, id := range []string{"d", "f1", "f2"} {
			v6cLanded(t, h.blows(r, "a", id))
			v6cStatuses(t, h, id, x.Sub(id))
		}
	})
}

func TestV6C_SpellLowerAgility(t *testing.T) {
	t.Run("C-spell_lower_agility-1", func(t *testing.T) {
		v6cLowered(t, "C-spell_lower_agility-1", "spell_lower_agility", "agility")
	})

	t.Run("C-spell_lower_agility-2", func(t *testing.T) {
		x := v6Expect(t, "C-spell_lower_agility-2")
		h := v6cPair(t, []string{"spell_lower_agility"}, nil)
		assert.InDelta(t, x.Float("hit_chance"), h.hitChance("a", "d", ""), 1e-9)
		h.pin(rollHit, 99)
		bs := h.blows(h.attack("a", "d"), "a", "d")
		require.Len(t, bs, 1)
		require.True(t, bs[0].Miss)
		v6cStatuses(t, h, "d", x.Sub("d"))
	})

	t.Run("C-spell_lower_agility-3", func(t *testing.T) {
		x := v6Expect(t, "C-spell_lower_agility-3")
		h := v6cPair(t, []string{"spell_lower_agility", "spell_lower_morale", "weak_point"}, nil)
		h.pin(rollDouble, 0)
		B := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("a", "weak_point") })
		bs := v6cLanded(t, h.blows(h.attack("a", "d"), "a", "d"))
		v6cKs(t, bs, B, x.Floats("ks"), x.Ints("at100"))
	})
}

func TestV6C_SpellLowerMorale(t *testing.T) {
	t.Run("C-spell_lower_morale-1", func(t *testing.T) {
		v6cLowered(t, "C-spell_lower_morale-1", "spell_lower_morale", "morale")
	})

	t.Run("C-spell_lower_morale-2", func(t *testing.T) {
		x := v6Expect(t, "C-spell_lower_morale-2")
		h := v6cPair(t, []string{"spell_lower_morale"}, nil)
		before := x.Ints("before")
		h.status("d", "morale", before[0], before[1])
		v6cLanded(t, h.blows(h.attack("a", "d"), "a", "d"))
		v6cStatuses(t, h, "d", x.Sub("d"))
	})

	t.Run("C-spell_lower_morale-3", func(t *testing.T) {
		x := v6Expect(t, "C-spell_lower_morale-3")
		for name, nx := range map[string]int{"renewal": 7, "control": 9} {
			h := v6cPair(t, []string{"spell_lower_morale"}, nil)
			h.place("n", v6Unit{Side: "enemy", X: nx, Y: 6, Traits: []string{"ethical_renewal"}})
			h.attack("a", "d")
			h.endSide()
			require.Equal(t, "enemy", h.e.state.Turn)
			v6cStatuses(t, h, "d", x.Sub(name))
		}
	})
}

func TestV6C_SpellLowerMind(t *testing.T) {
	t.Run("C-spell_lower_mind-1", func(t *testing.T) {
		v6cLowered(t, "C-spell_lower_mind-1", "spell_lower_mind", "mind")
	})

	t.Run("C-spell_lower_mind-2", func(t *testing.T) {
		x := v6Expect(t, "C-spell_lower_mind-2")
		h := v6Arena(t)
		v6cCaster(h, 2, 6, "fire", "spread", "spell_lower_mind")
		h.place("d", v6Unit{Side: "enemy", X: 5, Y: 6})
		h.place("d2", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.place("d3", v6Unit{Side: "enemy", X: 6, Y: 7})
		h.sure()
		h.skill("s", "fire_array", "d")
		for _, id := range []string{"d", "d2", "d3"} {
			v6cStatuses(t, h, id, x.Sub(id))
		}
	})

	t.Run("C-spell_lower_mind-3", func(t *testing.T) {
		x := v6Expect(t, "C-spell_lower_mind-3")
		h := v6cPair(t, []string{"spell_lower_mind"}, []string{"adaptable"})
		v6cCaster(h, 3, 6, "fire")
		h.attack("a", "d")
		v6cStatuses(t, h, "d", x.Sub("d"))
		B := h.baseWithout("s", "d", "scorch", func(f *v6H) { f.forget("d", "adaptable") })
		bs := v6cLanded(t, h.blows(h.skill("s", "scorch", "d"), "s", "d"))
		v6cKs(t, bs, B, []float64{x.Float("spell_k")}, []int{x.Int("spell_at100")})
	})
}

func TestV6C_BreakFormation(t *testing.T) {
	t.Run("C-break_formation-1", func(t *testing.T) {
		x := v6Expect(t, "C-break_formation-1")
		h := v6Arena(t)
		v6cCaster(h, 3, 6, "fire", "break_formation")
		h.place("d", v6Unit{Side: "enemy", X: 5, Y: 6})
		h.sure()
		h.clearStatus("d")
		h.buff("d", "attack")
		h.status("d", "speed", 3, 1)
		h.status("d", "physical_guard", 3, 1)
		h.status("d", "counter", 2, 0)
		v6cLanded(t, h.blows(h.skill("s", "scorch", "d"), "s", "d"))
		v6cStatuses(t, h, "d", x.Sub("d"))
	})

	t.Run("C-break_formation-2", func(t *testing.T) {
		x := v6Expect(t, "C-break_formation-2")
		h := v6Arena(t)
		v6cCaster(h, 3, 6, "fire", "break_formation", "break_formation_2")
		h.place("d", v6Unit{Side: "enemy", X: 5, Y: 6})
		h.sure()
		h.clearStatus("d")
		h.status("d", "attack", 2, 20)
		h.status("d", "speed", 2, 1)
		h.status("d", "range", 2, 1)
		h.status("d", "physical_guard", 3, 1)
		v6cLanded(t, h.blows(h.skill("s", "scorch", "d"), "s", "d"))
		v6cStatuses(t, h, "d", x.Sub("stage2"))

		c := v6Arena(t)
		v6cCaster(c, 3, 6, "stratagem", "break_formation")
		c.place("d", v6Unit{Side: "enemy", X: 5, Y: 6})
		c.sure()
		c.clearStatus("d")
		c.buff("d", "attack")
		c.skill("s", "confuse", "d")
		v6cStatuses(t, c, "d", x.Sub("status_spell"))
	})

	t.Run("C-break_formation-3", func(t *testing.T) {
		x := v6Expect(t, "C-break_formation-3")
		for _, name := range []string{"strip", "control"} {
			v := x.Sub(name)
			h := v6Arena(t)
			h.place("a", v6Unit{X: 6, Y: 7})
			h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: []string{"momentum"}})
			v6cCaster(h, 3, 6, "fire", "break_formation")
			h.sure()
			h.clearStatus("d")
			h.buff("d", "attack", "defense", "agility")
			if name == "strip" {
				h.skill("s", "scorch", "d")
			}
			h.endSide()
			B := h.baseWithout("d", "a", "", func(f *v6H) { f.forget("d", "momentum") })
			bs := v6cLanded(t, h.blows(h.attack("d", "a"), "d", "a"))
			v6cKs(t, bs, B, []float64{v.Float("first_k")}, []int{v.Int("at100")})
		}
	})
}

func TestV6C_Erosion(t *testing.T) {
	// s (2,6) scorches d (5,6) standing on embers; d's own turn begins with the ember loss.
	ember := func(t *testing.T, sTraits, dTraits []string) *v6H {
		t.Helper()
		h := v6Arena(t)
		v6cCaster(h, 2, 6, sTraits...)
		h.place("d", v6Unit{Side: "enemy", X: 5, Y: 6, Traits: dTraits})
		h.ground(5, 6, "l-e")
		h.sure()
		return h
	}
	loss := func(t *testing.T, h *v6H) int {
		t.Helper()
		before := h.unit("d").HP
		h.endSide()
		require.Equal(t, "enemy", h.e.state.Turn)
		return before - h.unit("d").HP
	}

	t.Run("C-erosion-1", func(t *testing.T) {
		x := v6Expect(t, "C-erosion-1")
		h := ember(t, []string{"fire", "erosion"}, nil)
		h.skill("s", "scorch", "d")
		assert.Equal(t, x.Ints("erosion"), v6cSt(h, "d", "erosion"))
		assert.Equal(t, x.Int("at4000"), v6Floor(4000, x.Float("loss_ratio")))
		assert.Equal(t, v6Floor(float64(h.maxHP("d")), x.Float("loss_ratio")), loss(t, h), "불씨 10% × 2")
	})

	t.Run("C-erosion-2", func(t *testing.T) {
		x := v6Expect(t, "C-erosion-2")
		// a 경기병 c on a wet patch: the puddle's −0.1 grows with the erosion multiplier; a forest does not.
		w := v6Arena(t)
		w.place("a", v6Unit{X: 5, Y: 6})
		w.place("c", v6Unit{Side: "enemy", Class: "light_cavalry", X: 6, Y: 6})
		w.ground(6, 6, "l-w")
		w.ground(6, 8, "lt-")
		wet := w.rawDamage("a", "c", "")
		dry := w.fork()
		dry.moveTo("c", 6, 5)
		plain := dry.rawDamage("a", "c", "")
		require.Greater(t, wet, plain, "준비: 물웅덩이는 기병 방어를 깎는다")
		for _, m := range []string{"x2", "x3"} {
			f := w.fork()
			f.status("c", "erosion", 3, map[string]int{"x2": 2, "x3": 3}[m])
			assert.InDelta(t, x.Float("wet_ratio_"+m), (f.rawDamage("a", "c", "")-plain)/(wet-plain), 1e-6, "물웅덩이 감점 %s", m)
		}
		forest := w.fork()
		forest.moveTo("c", 6, 8)
		forest.moveTo("a", 5, 8)
		plainForest := forest.rawDamage("a", "c", "")
		forest.status("c", "erosion", 3, 3)
		assert.InDelta(t, x.Float("forest_ratio"), forest.rawDamage("a", "c", "")/plainForest, 1e-9, "자연 지형은 침식 무관")

		h := ember(t, []string{"fire", "erosion", "erosion_2"}, nil)
		h.skill("s", "scorch", "d")
		assert.Equal(t, x.Ints("erosion"), v6cSt(h, "d", "erosion"))
		assert.Equal(t, v6Floor(float64(h.maxHP("d")), x.Float("loss_ratio")), loss(t, h), "불씨 10% × 3")
	})

	t.Run("C-erosion-3", func(t *testing.T) {
		x := v6Expect(t, "C-erosion-3")
		for _, name := range []string{"plain", "x2", "x3"} {
			v := x.Sub(name)
			for _, key := range v.Keys() {
				var tx int
				switch key {
				case "reach_x3":
					tx = 3
				case "reach_x4":
					tx = 4
				case "reach_x5":
					tx = 5
				default:
					t.Fatalf("key %s", key)
				}
				h := v6Arena(t)
				for y := range v6Height {
					h.ground(3, y, "l-r")
				}
				h.place("m", v6Unit{X: 2, Y: 6})
				if name != "plain" {
					h.status("m", "erosion", 3, map[string]int{"x2": 2, "x3": 3}[name])
				}
				_, err := h.try(Command{Kind: "move", Actor: "m", X: tx, Y: 6})
				assert.Equal(t, v.Bool(key), err == nil, "%s → (%d,6): %v", name, tx, err)
			}
		}
	})

	t.Run("C-erosion-4", func(t *testing.T) {
		x := v6Expect(t, "C-erosion-4")
		f := ember(t, []string{"fire"}, []string{"fire_star"})
		f.status("d", "erosion", 3, 2)
		assert.Equal(t, x.Int("fire_star_loss"), loss(t, f), "화덕성군은 불씨 손실 면제")

		c := ember(t, []string{"fire", "erosion"}, []string{"composure"})
		c.skill("s", "scorch", "d")
		require.Equal(t, x.Ints("composure_erosion"), v6cSt(c, "d", "erosion"), "침식은 걸린다")
		assert.Equal(t, v6Floor(float64(c.maxHP("d")), x.Float("composure_loss_ratio")), loss(t, c), "침착이 먼저 풀어 10%")

		i := ember(t, []string{"fire", "erosion"}, []string{"strict_order"})
		i.skill("s", "scorch", "d")
		assert.Equal(t, x.Ints("immune_erosion"), v6cSt(i, "d", "erosion"), "엄명은 침식을 막는다")
	})
}

func TestV6C_ExposedGap(t *testing.T) {
	t.Run("C-exposed_gap-1", func(t *testing.T) {
		x := v6Expect(t, "C-exposed_gap-1")
		h := v6cPair(t, []string{"exposed_gap"}, nil)
		assert.InDelta(t, x.Float("hit_chance"), h.hitChance("a", "d", ""), 1e-9)
		h.pin(rollHit, 99)
		bs := h.blows(h.attack("a", "d"), "a", "d")
		require.Len(t, bs, 1)
		require.True(t, bs[0].Miss)
		v6cStatuses(t, h, "d", x.Sub("d"))
	})

	t.Run("C-exposed_gap-2", func(t *testing.T) {
		x := v6Expect(t, "C-exposed_gap-2")
		h := v6cPair(t, []string{"exposed_gap"}, nil)
		v6cLanded(t, h.blows(h.attack("a", "d"), "a", "d"))
		v6cStatuses(t, h, "d", x.Sub("hit"))

		w := v6cPair(t, []string{"exposed_gap"}, nil)
		w.status("d", "ward_physical", 2, 0)
		bs := w.blows(w.attack("a", "d"), "a", "d")
		require.Len(t, bs, 1)
		require.Equal(t, "ward_physical", bs[0].Text)
		v6cStatuses(t, w, "d", x.Sub("warded"))

		c := v6cPair(t, []string{"exposed_gap"}, nil)
		c.endSide()
		c.pin(rollHit, 99)
		r := c.attack("d", "a")
		cs := c.blows(r, "a", "d")
		require.NotEmpty(t, cs)
		require.True(t, cs[0].Miss, "a의 반격이 빗나간다")
		v6cStatuses(t, c, "d", x.Sub("counter_miss"))
	})

	t.Run("C-exposed_gap-3", func(t *testing.T) {
		x := v6Expect(t, "C-exposed_gap-3")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"exposed_gap", "vital_strike"},
			Deputy: &v6Unit{Stats: [6]int{10, 10, 10, 10, 10, 10}, Traits: []string{"weak_point"}}})
		h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.sure()
		h.pin(rollHit, x.Int("hit_roll"))
		h.pin(rollDouble, 0)
		assert.InDelta(t, x.Float("first_hit_chance"), h.hitChance("a", "d", ""), 1e-9)
		B := h.baseWithout("a", "d", "", func(f *v6H) {
			f.forget("a", "vital_strike")
			f.forget("a_dep", "weak_point")
		})
		bs := h.blows(h.attack("a", "d"), "a", "d")
		require.Len(t, bs, 2)
		assert.True(t, bs[0].Miss, "첫 타 빗나감")
		assert.True(t, bs[1].Hit, "약화된 순발력으로 둘째 타 명중")
		ks, at := x.Floats("ks"), x.Ints("at100")
		for i := range ks {
			v6cAt100(t, ks[i], at[i])
			assert.Equal(t, v6Floor(B, ks[i]), bs[i].Damage, "타격 %d", i+1)
		}
	})

	t.Run("C-exposed_gap-4", func(t *testing.T) {
		x := v6Expect(t, "C-exposed_gap-4")
		i := v6cPair(t, []string{"exposed_gap"}, []string{"strict_order"})
		i.pin(rollHit, x.Int("hit_roll"))
		i.pin(rollDouble, 0)
		bs := i.blows(i.attack("a", "d"), "a", "d")
		require.Len(t, bs, 2)
		assert.Equal(t, x.Bool("immune_second_miss"), bs[1].Miss, "약화가 없으니 둘째 타도 80%")
		v6cStatuses(t, i, "d", x.Sub("immune"))

		d := v6cPair(t, []string{"exposed_gap"}, []string{"diamond"})
		d.pin(rollDouble, 0)
		bs = d.blows(d.attack("a", "d"), "a", "d")
		require.Len(t, bs, 2)
		require.True(t, bs[1].Miss, "금강이 둘째 타를 막는다")
		v6cStatuses(t, d, "d", x.Sub("diamond"))
	})
}
