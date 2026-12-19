
package core

// 영역 A — 치명·연타 확률: 연속공격지원·권법·연전(연타), 치명타지원·비장·필살(치명).
// 연속공격지원 1~3은 시범(v6_p_pilot_test.go)에서 옮긴 것이다(같은 사례·같은 기대값).

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestV6A_Double(t *testing.T) {
	t.Run("A-double_power-1", func(t *testing.T) {
		x := v6Expect(t, "A-double_power-1")
		run := func(withTrait bool) (*v6H, float64) {
			h := v6Arena(t)
			a := v6Unit{Class: "archer", Stats: [6]int{50, 50, 50, 10, 50, 50}, X: 3, Y: 6}
			if withTrait {
				a.Traits = []string{"double_power"}
			}
			h.place("a", a)
			h.place("d", v6Unit{Side: "enemy", Stats: [6]int{50, 50, 50, 120, 50, 50}, X: 5, Y: 6})
			h.sure()
			h.pin(rollDouble, 15)
			B := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("a", "double_power") })
			return h, B
		}
		h, B := run(true)
		assert.InDelta(t, x.Float("chance"), h.doubleChance("a", "d", ""), 1e-9, "자연분 0 + 20")
		bs := v6aLanded(t, h, h.attack("a", "d"), "a", "d")
		require.Len(t, bs, x.Int("strikes"))
		assert.Equal(t, v6Floor(B, x.Float("first_k")), bs[0].Damage)
		assert.True(t, bs[1].Second)
		assert.Equal(t, v6Floor(B, x.Float("second_k")), bs[1].Damage, "1단계 둘째 타 K 0.5")

		c, _ := run(false)
		assert.InDelta(t, x.Float("control_chance"), c.doubleChance("a", "d", ""), 1e-9)
		assert.Len(t, v6aLanded(t, c, c.attack("a", "d"), "a", "d"), x.Int("control_strikes"))
	})

	t.Run("A-double_power-2", func(t *testing.T) {
		x := v6Expect(t, "A-double_power-2")
		for _, roll := range []int{89, 90} {
			h := v6Arena(t)
			h.place("a", v6Unit{Class: "archer", Level: 30, Stats: [6]int{50, 50, 50, 120, 50, 50}, X: 3, Y: 6, Traits: []string{"double_power"}})
			h.place("d", v6Unit{Side: "enemy", Stats: [6]int{50, 50, 50, 10, 50, 50}, X: 5, Y: 6})
			h.sure()
			h.pin(rollDouble, roll)
			nat := h.fork()
			nat.forget("a", "double_power")
			assert.InDelta(t, x.Float("natural"), nat.doubleChance("a", "d", ""), 1e-9, "자연분 상한 70")
			assert.InDelta(t, x.Float("chance"), h.doubleChance("a", "d", ""), 1e-9, "70 + 20")
			bs := v6aLanded(t, h, h.attack("a", "d"), "a", "d")
			assert.Len(t, bs, x.Int("strikes_at_"+strconv.Itoa(roll)), "연타 난수 %d", roll)
		}
	})

	t.Run("A-double_power-3", func(t *testing.T) {
		x := v6Expect(t, "A-double_power-3").Sub("variants")
		setup := func() *v6H {
			h := v6Arena(t)
			h.place("a", v6Unit{Class: "archer", Level: 30, Stats: [6]int{50, 50, 50, 120, 50, 50}, X: 3, Y: 6, Traits: []string{"double_power"},
				Deputy: &v6Unit{Class: "brawler", Stats: [6]int{10, 10, 10, 10, 10, 10}, Traits: []string{"fist_art"}}})
			h.place("d", v6Unit{Side: "enemy", Stats: [6]int{50, 50, 50, 10, 50, 50}, X: 5, Y: 6, Traits: []string{"physical_ward", "physical_ward_2"}})
			h.status("d", "physical_guard", 3, 1) // 인내
			h.sure()
			h.pin(rollDouble, 95)
			return h
		}
		variants := map[string]func(h *v6H){
			"all":              func(h *v6H) {},
			"no_fist_art":      func(h *v6H) { h.forget("a_dep", "fist_art") },
			"no_double_power":  func(h *v6H) { h.forget("a", "double_power") },
			"no_endurance":     func(h *v6H) { h.unstatus("d", "physical_guard") },
			"no_physical_ward": func(h *v6H) { h.forget("d", "physical_ward", "physical_ward_2") },
			"double_power_2":   func(h *v6H) { h.learn("a", "double_power_2") },
		}
		require.ElementsMatch(t, x.Keys(), keys(variants))
		for _, name := range x.Keys() {
			v := x.Sub(name)
			h := setup()
			variants[name](h)
			B := h.baseWithout("a", "d", "", func(f *v6H) {
				f.forget("a", "double_power", "double_power_2")
				f.forget("a_dep", "fist_art")
				f.forget("d", "physical_ward", "physical_ward_2")
				f.unstatus("d", "physical_guard")
			})
			assert.InDelta(t, v.Float("chance"), h.doubleChance("a", "d", ""), 1e-9, name)
			want := []float64{v.Float("first_k")}
			if !v.IsNull("second_k") {
				want = append(want, v.Float("second_k"))
			}
			at100 := v.Ints("at100")
			require.Len(t, at100, len(want), "%s: at100 matches the coefficients", name)
			total := 0
			for i, k := range want {
				assert.Equal(t, at100[i], v6Floor(100, k), "%s: the table at base 100", name)
				total += at100[i]
			}
			assert.Equal(t, v.Int("total_at100"), total, name)
			bs := v6aLanded(t, h, h.attack("a", "d"), "a", "d")
			require.Len(t, bs, len(want), name)
			for i, k := range want {
				assert.Equal(t, v6Floor(B, k), bs[i].Damage, "%s strike %d (K %.2f, B %.0f)", name, i+1, k, B)
			}
		}
	})

	// 권법: 자연 연타 0(궁병 민첩 10 대 경보병 민첩 120)에 +20.
	t.Run("A-fist_art-1", func(t *testing.T) {
		x := v6Expect(t, "A-fist_art-1")
		run := func(with bool) (*v6H, float64) {
			h := v6Arena(t)
			a := v6Unit{Class: "archer", Stats: [6]int{50, 50, 50, 10, 50, 50}, X: 3, Y: 6}
			if with {
				a.Traits = []string{"fist_art"}
			}
			h.place("a", a)
			h.place("d", v6Unit{Side: "enemy", Stats: [6]int{50, 50, 50, 120, 50, 50}, X: 5, Y: 6})
			h.sure()
			h.pin(rollDouble, 15)
			return h, h.baseWithout("a", "d", "", func(f *v6H) { f.forget("a", "fist_art") })
		}
		h, B := run(true)
		assert.InDelta(t, x.Float("chance"), h.doubleChance("a", "d", ""), 1e-9)
		bs := v6aLanded(t, h, h.attack("a", "d"), "a", "d")
		require.Len(t, bs, x.Int("strikes"))
		v6aK(t, x, "first", B, bs[0].Damage)
		assert.True(t, bs[1].Second)
		v6aK(t, x, "second", B, bs[1].Damage)

		c, _ := run(false)
		assert.InDelta(t, x.Float("control_chance"), c.doubleChance("a", "d", ""), 1e-9)
		assert.Len(t, v6aLanded(t, c, c.attack("a", "d"), "a", "d"), x.Int("control_strikes"))
	})

	// 같은 무리는 최고 단계 하나: 주장 권법 1단계 + 부관 권법 2단계 = 40(60이 아님), 부관이 없으면 20.
	t.Run("A-fist_art-2", func(t *testing.T) {
		x := v6Expect(t, "A-fist_art-2")
		for _, name := range []string{"with_deputy", "no_deputy"} {
			v := x.Sub(name)
			for _, roll := range []int{39, 40} {
				h := v6Arena(t)
				a := v6Unit{Class: "archer", Stats: [6]int{50, 50, 50, 10, 50, 50}, X: 3, Y: 6, Traits: []string{"fist_art"}}
				if name == "with_deputy" {
					a.Deputy = &v6Unit{Class: "brawler", Stats: [6]int{10, 10, 10, 10, 10, 10}, Traits: []string{"fist_art_2"}}
				}
				h.place("a", a)
				h.place("d", v6Unit{Side: "enemy", Stats: [6]int{50, 50, 50, 120, 50, 50}, X: 5, Y: 6})
				h.sure()
				h.pin(rollDouble, roll)
				assert.InDelta(t, v.Float("chance"), h.doubleChance("a", "d", ""), 1e-9, name)
				bs := v6aLanded(t, h, h.attack("a", "d"), "a", "d")
				assert.Len(t, bs, v.Int("strikes_at_"+strconv.Itoa(roll)), "%s: 연타 난수 %d", name, roll)
			}
		}
	})

	// 합계 ≥ 100은 굴리지 않고 성공: 자연 70 + 권법 2단계 40 = 110, 난수 99에서도 두 타.
	t.Run("A-fist_art-3", func(t *testing.T) {
		x := v6Expect(t, "A-fist_art-3")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "archer", Level: 30, Stats: [6]int{50, 50, 50, 120, 50, 50}, X: 3, Y: 6, Traits: []string{"fist_art_2"}})
		h.place("d", v6Unit{Side: "enemy", Stats: [6]int{50, 50, 50, 10, 50, 50}, X: 5, Y: 6})
		h.sure() // 연타 99
		nat := h.fork()
		nat.forget("a", "fist_art_2")
		assert.InDelta(t, x.Float("natural"), nat.doubleChance("a", "d", ""), 1e-9)
		assert.InDelta(t, x.Float("chance"), h.doubleChance("a", "d", ""), 1e-9)
		B := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("a", "fist_art_2") })
		bs := v6aLanded(t, h, h.attack("a", "d"), "a", "d")
		require.Len(t, bs, x.Int("strikes"))
		v6aK(t, x, "first", B, bs[0].Damage)
		v6aK(t, x, "second", B, bs[1].Damage)
	})

	// 권법은 반격에도: 적 E가 a를 치고 a가 반격한다. 반격 연타율 = 자연 10 + 40.
	t.Run("A-fist_art-4", func(t *testing.T) {
		x := v6Expect(t, "A-fist_art-4")
		for _, name := range []string{"plain", "diamond"} {
			v := x.Sub(name)
			h := v6Arena(t)
			h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"fist_art_2"}})
			e := v6Unit{Side: "enemy", X: 6, Y: 6, Traits: []string{"physical_ward"}}
			if name == "diamond" {
				e.Traits = append(e.Traits, "diamond")
			}
			h.place("E", e)
			h.sure()
			h.pin(rollDouble, 49)
			h.endSide()
			require.Equal(t, "enemy", h.e.state.Turn)
			assert.InDelta(t, v.Float("chance"), h.doubleChance("a", "E", ""), 1e-9, "%s: counter double chance", name)
			B := h.baseWithout("a", "E", "", func(f *v6H) {
				f.forget("a", "fist_art_2")
				f.forget("E", "physical_ward", "diamond")
			})
			r := h.attack("E", "a")
			require.Len(t, h.blows(r, "E", "a"), x.Int("enemy_strikes"), "%s: E strikes once (its own chance 10 < 49)", name)
			bs := h.blows(r, "a", "E")
			require.Len(t, bs, v.Int("strikes"), name)
			require.True(t, bs[0].Hit)
			v6aK(t, v, "first", B, bs[0].Damage)
			require.True(t, bs[1].Second)
			if v.Bool("second_blocked") {
				assert.True(t, bs[1].Miss, "%s: 금강 blocks the counter's second strike", name)
				assert.Equal(t, 0, bs[1].Damage)
			} else {
				require.True(t, bs[1].Hit)
				v6aK(t, v, "second", B, bs[1].Damage)
			}
		}
	})

	// 연전: 준비병법으로 이번 차례 직접 물리 공격의 연타 확정.
	t.Run("A-relentless-1", func(t *testing.T) {
		x := v6Expect(t, "A-relentless-1")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "archer", Stats: [6]int{50, 50, 50, 10, 50, 50}, X: 3, Y: 6, Traits: []string{"relentless"}})
		h.place("d", v6Unit{Side: "enemy", Stats: [6]int{50, 50, 50, 120, 50, 50}, X: 5, Y: 6})
		h.sure()
		h.setMP("a", 60)
		B := h.baseWithout("a", "d", "", nil)
		h.skill("a", "relentless_prep", "a")
		assert.Equal(t, 60-x.Int("mp_cost"), h.unit("a").MP)
		bs := v6aLanded(t, h, h.attack("a", "d"), "a", "d")
		require.Len(t, bs, x.Int("strikes"))
		v6aK(t, x, "first", B, bs[0].Damage)
		v6aK(t, x, "second", B, bs[1].Damage)
		st := h.statusOf("a", "prep_sure_double")
		assert.Equal(t, x.Ints("status_after"), []int{st.Turns, st.Value})
	})

	t.Run("A-relentless-2", func(t *testing.T) {
		x := v6Expect(t, "A-relentless-2")
		setup := func() *v6H {
			h := v6Arena(t)
			h.place("a", v6Unit{Class: "archer", Stats: [6]int{50, 50, 50, 10, 50, 50}, X: 3, Y: 6, Traits: []string{"relentless"}})
			h.place("d", v6Unit{Side: "enemy", Stats: [6]int{50, 50, 50, 120, 50, 50}, X: 5, Y: 6})
			h.sure()
			h.setMP("a", 60)
			h.skill("a", "relentless_prep", "a")
			return h
		}
		v := x.Sub("consumed")
		h := setup()
		assert.Len(t, v6aLanded(t, h, h.attack("a", "d"), "a", "d"), v.Int("first_strikes"))
		st := h.statusOf("a", "prep_sure_double")
		assert.Equal(t, v.Ints("status_after"), []int{st.Turns, st.Value})
		h.nextOwnTurn()
		assert.Len(t, v6aLanded(t, h, h.attack("a", "d"), "a", "d"), v.Int("later_strikes"), "the next turn's attack rolls again")

		v = x.Sub("expired")
		h = setup()
		h.nextOwnTurn()
		st = h.statusOf("a", "prep_sure_double")
		assert.Equal(t, v.Ints("status_next_turn"), []int{st.Turns, st.Value})
		assert.Len(t, v6aLanded(t, h, h.attack("a", "d"), "a", "d"), v.Int("strikes"), "an unused 연전 ends with its turn")
	})

	t.Run("A-relentless-3", func(t *testing.T) {
		x := v6Expect(t, "A-relentless-3")
		for _, name := range []string{"plain", "diamond", "twin_swords"} {
			v := x.Sub(name)
			h := v6Arena(t)
			if name == "twin_swords" {
				h.place("a", v6Unit{Stats: [6]int{50, 50, 50, 10, 50, 50}, X: 5, Y: 6, Traits: []string{"double_power_2"}, Equip: []string{"twin_swords"}})
				h.place("d", v6Unit{Side: "enemy", Stats: [6]int{50, 50, 50, 120, 50, 50}, X: 6, Y: 6})
			} else {
				h.place("a", v6Unit{Class: "archer", Stats: [6]int{50, 50, 50, 10, 50, 50}, X: 3, Y: 6, Traits: []string{"relentless", "double_power_2"}})
				d := v6Unit{Side: "enemy", Stats: [6]int{50, 50, 50, 120, 50, 50}, X: 5, Y: 6, Traits: []string{"physical_ward"}}
				if name == "diamond" {
					d.Traits = append(d.Traits, "diamond")
				}
				h.place("d", d)
			}
			h.sure()
			h.setMP("a", 60)
			B := h.baseWithout("a", "d", "", func(f *v6H) {
				f.forget("a", "double_power_2")
				f.forget("d", "physical_ward", "diamond")
			})
			h.skill("a", "relentless_prep", "a")
			bs := h.blows(h.attack("a", "d"), "a", "d")
			require.Len(t, bs, v.Int("strikes"), name)
			require.True(t, bs[0].Hit)
			v6aK(t, v, "first", B, bs[0].Damage)
			require.True(t, bs[1].Second)
			if v.Bool("second_blocked") {
				assert.True(t, bs[1].Miss, "%s: 금강 blocks a certain second strike", name)
				assert.Equal(t, 0, bs[1].Damage)
			} else {
				require.True(t, bs[1].Hit)
				v6aK(t, v, "second", B, bs[1].Damage)
			}
		}
	})
}

func TestV6A_Crit(t *testing.T) {
	// 치명타지원 1단계: 자연 치명 0(사기 10 대 120)에 +20.
	t.Run("A-crit_boost-1", func(t *testing.T) {
		x := v6Expect(t, "A-crit_boost-1")
		run := func(with bool) (*v6H, float64) {
			h := v6Arena(t)
			a := v6Unit{Class: "archer", Stats: [6]int{50, 50, 50, 50, 10, 50}, X: 3, Y: 6}
			if with {
				a.Traits = []string{"crit_boost"}
			}
			h.place("a", a)
			h.place("d", v6Unit{Side: "enemy", Stats: [6]int{50, 50, 50, 50, 120, 50}, X: 5, Y: 6})
			h.sure()
			h.pin(rollCrit, 15)
			return h, h.baseWithout("a", "d", "", func(f *v6H) { f.forget("a", "crit_boost") })
		}
		h, B := run(true)
		assert.InDelta(t, x.Float("chance"), h.critChance("a", "d", ""), 1e-9)
		b := v6aOne(t, v6aLanded(t, h, h.attack("a", "d"), "a", "d"))
		assert.Equal(t, x.Bool("crit"), b.Crit)
		v6aK(t, x, "first", B, b.Damage)

		c, _ := run(false)
		assert.InDelta(t, x.Float("control_chance"), c.critChance("a", "d", ""), 1e-9)
		assert.Equal(t, x.Bool("control_crit"), v6aOne(t, v6aLanded(t, c, c.attack("a", "d"), "a", "d")).Crit)
	})

	// 자연분 상한 70 뒤 +20 = 90: 난수 89 치명, 90 아님.
	t.Run("A-crit_boost-2", func(t *testing.T) {
		x := v6Expect(t, "A-crit_boost-2")
		for _, roll := range []int{89, 90} {
			h := v6Arena(t)
			h.place("a", v6Unit{Class: "archer", Level: 30, Stats: [6]int{50, 50, 50, 50, 120, 50}, X: 3, Y: 6, Traits: []string{"crit_boost"}})
			h.place("d", v6Unit{Side: "enemy", Stats: [6]int{50, 50, 50, 50, 10, 50}, X: 5, Y: 6})
			h.sure()
			h.pin(rollCrit, roll)
			nat := h.fork()
			nat.forget("a", "crit_boost")
			assert.InDelta(t, x.Float("natural"), nat.critChance("a", "d", ""), 1e-9)
			assert.InDelta(t, x.Float("chance"), h.critChance("a", "d", ""), 1e-9)
			B := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("a", "crit_boost") })
			b := v6aOne(t, v6aLanded(t, h, h.attack("a", "d"), "a", "d"))
			crit := x.Bool("crit_at_" + strconv.Itoa(roll))
			assert.Equal(t, crit, b.Crit, "치명 난수 %d", roll)
			if crit {
				v6aK(t, x, "crit", B, b.Damage)
			} else {
				v6aK(t, x, "plain", B, b.Damage)
			}
		}
	})

	// 2단계 +0.5는 치명이 난 모든 타격에: 첫 타 2.0, 둘째 타 1.5, 공격 책략 2.0.
	t.Run("A-crit_boost-3", func(t *testing.T) {
		x := v6Expect(t, "A-crit_boost-3")
		v := x.Sub("physical")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "archer", Level: 30, Stats: [6]int{50, 50, 50, 120, 50, 50}, X: 3, Y: 6, Traits: []string{"crit_boost_2"}})
		h.place("d", v6Unit{Side: "enemy", Stats: [6]int{120, 50, 50, 10, 50, 120}, X: 5, Y: 6}) // 통솔·매력 120: 두 치명을 받고도 병력이 남는다
		h.sure()
		h.pin(rollDouble, 0)
		h.status("a", "sure_crit", 1, 0) // 치명타부여
		B := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("a", "crit_boost_2") })
		bs := v6aLanded(t, h, h.attack("a", "d"), "a", "d")
		require.Len(t, bs, 2)
		assert.True(t, bs[0].Crit && bs[1].Crit, "치명타부여: both strikes critical")
		v6aK(t, v, "first", B, bs[0].Damage)
		v6aK(t, v, "second", B, bs[1].Damage)

		v = x.Sub("spell")
		h = v6Arena(t)
		h.place("a", v6Unit{Class: "scholar", X: 3, Y: 6, Traits: []string{"fire", "crit_boost_2"}})
		h.place("d", v6Unit{Side: "enemy", Class: "scholar", X: 6, Y: 6})
		h.sure()
		h.pin(rollCrit, 0)
		assert.InDelta(t, v.Float("chance"), h.critChance("a", "d", "scorch"), 1e-9, "자연 10 + 20")
		B = h.baseWithout("a", "d", "scorch", func(f *v6H) { f.forget("a", "crit_boost_2") })
		b := v6aOne(t, v6aLanded(t, h, v6aResult(t, h, "a", "scorch", "d"), "a", "d"))
		assert.True(t, b.Crit)
		v6aK(t, v, "spell", B, b.Damage)
	})

	// 같은 무리는 최고 단계 하나: 주장 1단계 + 부관 2단계 → 가산 20(40이 아님), 계수는 2단계.
	t.Run("A-crit_boost-4", func(t *testing.T) {
		x := v6Expect(t, "A-crit_boost-4")
		for _, roll := range []int{89, 95} {
			h := v6Arena(t)
			h.place("a", v6Unit{Class: "archer", Level: 30, Stats: [6]int{50, 50, 50, 50, 120, 50}, X: 3, Y: 6, Traits: []string{"crit_boost"},
				Deputy: &v6Unit{Class: "archer", Stats: [6]int{10, 10, 10, 10, 10, 10}, Traits: []string{"crit_boost_2"}}})
			h.place("d", v6Unit{Side: "enemy", Stats: [6]int{50, 50, 50, 50, 10, 120}, X: 5, Y: 6})
			h.sure()
			h.pin(rollCrit, roll)
			assert.InDelta(t, x.Float("chance"), h.critChance("a", "d", ""), 1e-9)
			B := h.baseWithout("a", "d", "", func(f *v6H) {
				f.forget("a", "crit_boost")
				f.forget("a_dep", "crit_boost_2")
			})
			b := v6aOne(t, v6aLanded(t, h, h.attack("a", "d"), "a", "d"))
			crit := x.Bool("crit_at_" + strconv.Itoa(roll))
			assert.Equal(t, crit, b.Crit, "치명 난수 %d", roll)
			if crit {
				v6aK(t, x, "crit", B, b.Damage)
			} else {
				v6aK(t, x, "plain", B, b.Damage)
			}
		}
	})

	t.Run("A-crit_boost-5", func(t *testing.T) {
		x := v6Expect(t, "A-crit_boost-5")
		for _, name := range []string{"plain", "diamond"} {
			v := x.Sub(name)
			h := v6Arena(t)
			h.place("a", v6Unit{Class: "archer", Level: 30, Stats: [6]int{50, 50, 50, 120, 50, 50}, X: 3, Y: 6, Traits: []string{"crit_boost_2", "physical_power"}})
			d := v6Unit{Side: "enemy", Stats: [6]int{120, 50, 50, 10, 50, 120}, X: 5, Y: 6, Traits: []string{"physical_ward_2"}}
			if name == "diamond" {
				d.Traits = append(d.Traits, "diamond")
			}
			h.place("d", d)
			h.sure()
			h.pin(rollDouble, 0)
			h.status("a", "sure_crit", 1, 0)
			B := h.baseWithout("a", "d", "", func(f *v6H) {
				f.forget("a", "crit_boost_2", "physical_power")
				f.forget("d", "physical_ward_2", "diamond")
			})
			bs := h.blows(h.attack("a", "d"), "a", "d")
			require.Len(t, bs, 2, name)
			require.True(t, bs[0].Hit && bs[0].Crit, name)
			v6aK(t, v, "first", B, bs[0].Damage)
			if v.Bool("second_blocked") {
				assert.True(t, bs[1].Miss, "%s: 금강 blocks the second strike", name)
				assert.Equal(t, 0, bs[1].Damage)
			} else {
				require.True(t, bs[1].Hit && bs[1].Crit, name)
				v6aK(t, v, "second", B, bs[1].Damage)
			}
		}
	})

	// 비장: 유효 무력이 낮은 적에게 명중한 물리 타격은 확정 치명. d도 궁병이라 사기·순발이 같다(자연 치명 10).
	t.Run("A-flying_general-1", func(t *testing.T) {
		x := v6Expect(t, "A-flying_general-1")
		h := v6aDuel(t, v6Unit{Class: "archer", Stats: [6]int{50, 60, 50, 50, 50, 50}, X: 3, Y: 6, Traits: []string{"flying_general"}},
			v6Unit{Class: "archer", X: 5, Y: 6})
		assert.InDelta(t, x.Float("chance"), h.critChance("a", "d", ""), 1e-9)
		B := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("a", "flying_general") })
		b := v6aOne(t, v6aLanded(t, h, h.attack("a", "d"), "a", "d"))
		assert.Equal(t, x.Bool("crit"), b.Crit)
		v6aK(t, x, "first", B, b.Damage)
	})

	t.Run("A-flying_general-2", func(t *testing.T) {
		x := v6Expect(t, "A-flying_general-2")
		dep := func(might int) *v6Unit {
			return &v6Unit{Class: "archer", Stats: [6]int{10, might, 10, 10, 10, 50}}
		}
		cases := map[string][2]v6Unit{
			"equal":         {{Stats: [6]int{50, 50, 50, 50, 50, 50}}, {Stats: [6]int{50, 50, 50, 50, 50, 50}}},
			"one_below":     {{Stats: [6]int{50, 51, 50, 50, 50, 50}}, {Stats: [6]int{50, 50, 50, 50, 50, 50}}},
			"deputy":        {{Stats: [6]int{50, 40, 50, 50, 50, 50}, Deputy: dep(80)}, {Stats: [6]int{50, 50, 50, 50, 50, 50}}},
			"target_deputy": {{Stats: [6]int{50, 55, 50, 50, 50, 50}}, {Stats: [6]int{50, 40, 50, 50, 50, 50}, Deputy: dep(80)}},
		}
		require.ElementsMatch(t, x.Keys(), keys(cases))
		for _, name := range x.Keys() {
			v := x.Sub(name)
			a, d := cases[name][0], cases[name][1]
			a.Class, a.X, a.Y, a.Traits = "archer", 3, 6, []string{"flying_general"}
			d.Class, d.X, d.Y = "archer", 5, 6
			h := v6aDuel(t, a, d)
			assert.InDelta(t, v.Float("chance"), h.critChance("a", "d", ""), 1e-9, name)
			B := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("a", "flying_general") })
			b := v6aOne(t, v6aLanded(t, h, h.attack("a", "d"), "a", "d"))
			assert.Equal(t, v.Bool("crit"), b.Crit, name)
			v6aK(t, v, "first", B, b.Damage)
		}
	})

	t.Run("A-flying_general-3", func(t *testing.T) {
		x := v6Expect(t, "A-flying_general-3")
		for _, name := range []string{"plain", "diamond2"} {
			v := x.Sub(name)
			d := v6Unit{Class: "archer", X: 5, Y: 6}
			if name == "diamond2" {
				d.Traits = []string{"diamond", "diamond_2"}
			}
			h := v6aDuel(t, v6Unit{Class: "archer", Stats: [6]int{50, 60, 50, 50, 50, 50}, X: 3, Y: 6, Traits: []string{"flying_general", "crit_boost_2"}}, d)
			B := h.baseWithout("a", "d", "", func(f *v6H) {
				f.forget("a", "flying_general", "crit_boost_2")
				f.forget("d", "diamond", "diamond_2")
			})
			b := v6aOne(t, h.blows(h.attack("a", "d"), "a", "d"))
			if v.Bool("blocked") {
				assert.True(t, b.Miss, "금강 2단계: a certain critical becomes a miss")
				assert.False(t, b.Crit)
				assert.Equal(t, 0, b.Damage)
				continue
			}
			require.True(t, b.Hit && b.Crit, name)
			v6aK(t, v, "first", B, b.Damage)
		}

		v := x.Sub("counter")
		h := v6Arena(t)
		h.place("a", v6Unit{Stats: [6]int{50, 60, 50, 50, 50, 50}, X: 5, Y: 6, Traits: []string{"flying_general", "crit_boost_2"}})
		h.place("E", v6Unit{Side: "enemy", Stats: [6]int{50, 40, 50, 50, 50, 50}, X: 6, Y: 6, Traits: []string{"physical_ward"}})
		h.sure()
		h.endSide()
		B := h.baseWithout("a", "E", "", func(f *v6H) {
			f.forget("a", "flying_general", "crit_boost_2")
			f.forget("E", "physical_ward")
		})
		r := h.attack("E", "a")
		b := v6aOne(t, v6aLanded(t, h, r, "a", "E"))
		assert.True(t, b.Crit, "비장 covers the counter")
		v6aK(t, v, "counter", B, b.Damage)
	})

	// 필살: 준비병법으로 이번 차례 직접 물리 공격의 모든 타격 치명.
	t.Run("A-deadly-1", func(t *testing.T) {
		x := v6Expect(t, "A-deadly-1")
		h := v6aDuel(t, v6Unit{Class: "archer", Stats: [6]int{50, 50, 50, 50, 10, 50}, X: 3, Y: 6, Traits: []string{"deadly"}},
			v6Unit{Stats: [6]int{50, 50, 50, 50, 120, 50}, X: 5, Y: 6})
		h.setMP("a", 60)
		B := h.baseWithout("a", "d", "", nil)
		h.skill("a", "deadly_prep", "a")
		assert.Equal(t, 60-x.Int("mp_cost"), h.unit("a").MP)
		b := v6aOne(t, v6aLanded(t, h, h.attack("a", "d"), "a", "d"))
		assert.Equal(t, x.Bool("crit"), b.Crit)
		v6aK(t, x, "first", B, b.Damage)
		st := h.statusOf("a", "prep_sure_crit")
		assert.Equal(t, x.Ints("status_after"), []int{st.Turns, st.Value})
	})

	t.Run("A-deadly-2", func(t *testing.T) {
		x := v6Expect(t, "A-deadly-2")
		setup := func() *v6H {
			h := v6aDuel(t, v6Unit{Class: "archer", Stats: [6]int{50, 50, 50, 50, 10, 50}, X: 3, Y: 6, Traits: []string{"deadly"}},
				v6Unit{Stats: [6]int{50, 50, 50, 50, 120, 50}, X: 5, Y: 6})
			h.setMP("a", 60)
			h.skill("a", "deadly_prep", "a")
			return h
		}
		v := x.Sub("consumed")
		h := setup()
		assert.Equal(t, v.Bool("first_crit"), v6aOne(t, v6aLanded(t, h, h.attack("a", "d"), "a", "d")).Crit)
		st := h.statusOf("a", "prep_sure_crit")
		assert.Equal(t, v.Ints("status_after"), []int{st.Turns, st.Value})
		h.nextOwnTurn()
		assert.Equal(t, v.Bool("later_crit"), v6aOne(t, v6aLanded(t, h, h.attack("a", "d"), "a", "d")).Crit)

		v = x.Sub("expired")
		h = setup()
		h.nextOwnTurn()
		st = h.statusOf("a", "prep_sure_crit")
		assert.Equal(t, v.Ints("status_next_turn"), []int{st.Turns, st.Value})
		assert.Equal(t, v.Bool("crit"), v6aOne(t, v6aLanded(t, h, h.attack("a", "d"), "a", "d")).Crit)
	})

	t.Run("A-deadly-3", func(t *testing.T) {
		x := v6Expect(t, "A-deadly-3")
		for _, name := range []string{"ward", "diamond2"} {
			v := x.Sub(name)
			d := v6Unit{Stats: [6]int{120, 50, 50, 10, 120, 120}, X: 5, Y: 6, Traits: []string{"physical_ward_2"}}
			if name == "diamond2" {
				d.Traits = []string{"diamond", "diamond_2"}
			}
			h := v6aDuel(t, v6Unit{Class: "archer", Level: 30, Stats: [6]int{50, 50, 50, 120, 10, 50}, X: 3, Y: 6, Traits: []string{"deadly", "vital_strike"}}, d)
			h.pin(rollDouble, 0)
			h.setMP("a", 60)
			B := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("d", "physical_ward_2", "diamond", "diamond_2") })
			h.skill("a", "deadly_prep", "a")
			bs := h.blows(h.attack("a", "d"), "a", "d")
			require.Len(t, bs, 2, name)
			if v.Bool("blocked") {
				for i, b := range bs {
					assert.True(t, b.Miss, "%s strike %d: 금강 2단계 turns the certain critical into a miss", name, i+1)
					assert.Equal(t, 0, b.Damage, "%s strike %d: no 급소 on a blocked blow", name, i+1)
				}
				continue
			}
			for _, b := range bs {
				require.True(t, b.Hit && b.Crit, name)
			}
			v6aK(t, v, "first", B, bs[0].Damage)
			v6aK(t, v, "second", B, bs[1].Damage)
		}
	})
}
