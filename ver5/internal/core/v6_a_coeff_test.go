
package core

// 영역 A — 피해 계수 K의 가산·감산 항목(rules-traits.md 0.4): 물리피해증가·물리피해감소·기세·약점공략과
// 조건부 가산(개전·추살·낙봉·대기병 전술·난전·원거리 위력·밀집사격·기동전술)·안하무인.
// 물리피해증가 1~3은 시범(v6_p_pilot_test.go)에서 옮긴 것이다(같은 사례·같은 기대값).

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// v6aFirst is a's first blow at d of one attack, every blow landed.
func v6aFirst(t *testing.T, h *v6H) v6Blow {
	t.Helper()
	bs := v6aLanded(t, h, h.attack("a", "d"), "a", "d")
	require.NotEmpty(t, bs)
	return bs[0]
}

func TestV6A_Power(t *testing.T) {
	t.Run("A-physical_power-1", func(t *testing.T) {
		x := v6Expect(t, "A-physical_power-1")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"physical_power"}})
		h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.sure()
		B := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("a", "physical_power") })
		assert.InDelta(t, B*x.Float("first_k"), h.rawDamage("a", "d", ""), 1e-6)
		bs := v6aLanded(t, h, h.attack("a", "d"), "a", "d")
		require.Len(t, bs, x.Int("strikes"))
		assert.Equal(t, v6Floor(B, x.Float("first_k")), bs[0].Damage)
	})

	t.Run("A-physical_power-2", func(t *testing.T) {
		x := v6Expect(t, "A-physical_power-2")
		h := v6Arena(t)
		h.place("a", v6Unit{Level: 30, Stats: [6]int{50, 50, 50, 120, 50, 50}, X: 5, Y: 6, Traits: []string{"physical_power", "physical_power_2", "fire"}})
		h.place("d", v6Unit{Side: "enemy", Stats: [6]int{50, 50, 50, 10, 50, 90}, X: 6, Y: 6}) // 매력 90: 두 타를 받고도 병력이 남는다
		h.sure()
		h.pin(rollDouble, 0)
		strip := func(f *v6H) { f.forget("a", "physical_power", "physical_power_2") }
		B := h.baseWithout("a", "d", "", strip)
		spell := h.baseWithout("a", "d", "scorch", strip)
		assert.InDelta(t, x.Float("spell_ratio"), h.rawDamage("a", "d", "scorch")/spell, 1e-9, "책략은 물리 타격이 아니다")
		bs := v6aLanded(t, h, h.attack("a", "d"), "a", "d")
		require.Len(t, bs, 2)
		assert.Equal(t, v6Floor(B, x.Float("first_k")), bs[0].Damage)
		assert.Equal(t, v6Floor(B, x.Float("second_k")), bs[1].Damage, "둘째 타 0.5 + 0.2")
	})

	t.Run("A-physical_power-3", func(t *testing.T) {
		x := v6Expect(t, "A-physical_power-3")
		setup := func() (*v6H, float64) {
			h := v6Arena(t)
			h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"physical_power", "physical_power_2"}})
			h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: []string{"physical_ward", "physical_ward_2"}})
			h.status("d", "physical_guard", 3, 1)
			h.sure()
			return h, h.baseWithout("a", "d", "", func(f *v6H) {
				f.forget("a", "physical_power", "physical_power_2")
				f.forget("d", "physical_ward", "physical_ward_2")
				f.unstatus("d", "physical_guard")
			})
		}
		h, B := setup()
		bs := v6aLanded(t, h, h.attack("a", "d"), "a", "d")
		require.Len(t, bs, 1)
		assert.Equal(t, v6Floor(B, x.Float("plain_k")), bs[0].Damage, "1 + 0.2 − 0.5")

		h, B = setup()
		h.status("a", "sure_crit", 1, 0) // 치명타부여
		bs = v6aLanded(t, h, h.attack("a", "d"), "a", "d")
		require.Len(t, bs, 1)
		assert.True(t, bs[0].Crit)
		assert.Equal(t, v6Floor(B, x.Float("crit_k")), bs[0].Damage, "1 + 0.5 + 0.2 − 0.5")

		h, B = setup()
		h.endSide()
		require.Equal(t, "enemy", h.e.state.Turn)
		bs = v6aLanded(t, h, h.attack("d", "a"), "a", "d")
		require.NotEmpty(t, bs, "a strikes back")
		assert.Equal(t, v6Floor(B, x.Float("counter_k")), bs[0].Damage, "반격 0.5 + 0.2 − 0.5")
	})

	t.Run("A-physical_ward-1", func(t *testing.T) {
		x := v6Expect(t, "A-physical_ward-1")
		h := v6aDuel(t, v6Unit{X: 5, Y: 6}, v6Unit{X: 6, Y: 6, Traits: []string{"physical_ward"}})
		B := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("d", "physical_ward") })
		v6aK(t, x, "first", B, v6aFirst(t, h).Damage)
	})

	// 같은 무리는 출처 무관 최고 단계 하나(주장 1단계 + 부관 2단계 = −0.2), 인내까지 −0.5면 반격 K = max(0, 0.5 − 0.5).
	t.Run("A-physical_ward-2", func(t *testing.T) {
		x := v6Expect(t, "A-physical_ward-2")
		ward := v6Unit{X: 6, Y: 6, Traits: []string{"physical_ward"}, Deputy: &v6Unit{Stats: [6]int{10, 10, 10, 10, 10, 10}, Traits: []string{"physical_ward_2"}}}
		strip := func(f *v6H) {
			f.forget("d", "physical_ward")
			f.forget("d_dep", "physical_ward_2")
			f.unstatus("d", "physical_guard")
		}
		v := x.Sub("deputy_highest")
		h := v6aDuel(t, v6Unit{X: 5, Y: 6}, ward)
		B := h.baseWithout("a", "d", "", strip)
		v6aK(t, v, "first", B, v6aFirst(t, h).Damage)

		v = x.Sub("zero_counter")
		h = v6aDuel(t, v6Unit{X: 5, Y: 6}, ward)
		h.status("d", "physical_guard", 3, 1) // 인내
		h.endSide()
		B = h.baseWithout("a", "d", "", strip)
		b := v6aOne(t, v6aLanded(t, h, h.attack("d", "a"), "a", "d"))
		v6aK(t, v, "counter", B, b.Damage)
	})

	t.Run("A-physical_ward-3", func(t *testing.T) {
		x := v6Expect(t, "A-physical_ward-3")
		h := v6aDuel(t, v6Unit{Class: "archer", X: 3, Y: 6, Traits: []string{"physical_power", "range_power", "crit_boost_2"}},
			v6Unit{X: 5, Y: 6, Traits: []string{"physical_ward_2"}})
		h.status("a", "sure_crit", 1, 0)
		B := h.baseWithout("a", "d", "", func(f *v6H) {
			f.forget("a", "physical_power", "range_power", "crit_boost_2")
			f.forget("d", "physical_ward_2")
		})
		b := v6aFirst(t, h)
		assert.True(t, b.Crit)
		v6aK(t, x, "first", B, b.Damage)
	})

	// 기세: 자신에게 걸린 강화 종류 하나당 +0.1(최대 5종). 공격력 강화는 B(공격 계수)에 이미 들어 있다.
	t.Run("A-momentum-1", func(t *testing.T) {
		x := v6Expect(t, "A-momentum-1")
		h := v6aDuel(t, v6Unit{X: 5, Y: 6, Traits: []string{"momentum"}}, v6Unit{X: 6, Y: 6})
		h.buff("a", "attack", "defense")
		B := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("a", "momentum") })
		v6aK(t, x, "first", B, v6aFirst(t, h).Damage)
	})

	t.Run("A-momentum-2", func(t *testing.T) {
		x := v6Expect(t, "A-momentum-2")
		v := x.Sub("seven")
		h := v6aDuel(t, v6Unit{X: 5, Y: 6, Traits: []string{"momentum"}}, v6Unit{X: 6, Y: 6})
		h.buff("a", "attack", "defense", "mind", "agility", "morale")
		h.status("a", "speed", 3, 1)
		h.status("a", "range", 3, 1)
		strip := func(f *v6H) { f.forget("a", "momentum") }
		B := h.baseWithout("a", "d", "", strip)
		assert.InDelta(t, v.Float("spell_ratio"), h.rawDamage("a", "d", "scorch")/h.baseWithout("a", "d", "scorch", strip), 1e-9, "기세 covers attack spells")
		v6aK(t, v, "first", B, v6aFirst(t, h).Damage)

		v = x.Sub("not_counted")
		h = v6aDuel(t, v6Unit{X: 5, Y: 6, Traits: []string{"momentum"}}, v6Unit{X: 6, Y: 6})
		h.buff("a", "attack", "defense")
		h.debuff("a", "mind")
		h.status("a", "physical_guard", 3, 1)
		h.status("a", "magic_guard", 3, 1)
		h.status("a", "hold_ground", 1, 20)
		B = h.baseWithout("a", "d", "", strip)
		v6aK(t, v, "first", B, v6aFirst(t, h).Damage)
	})

	// 적 E의 공격력 저하가 a의 공격력 강화를 상쇄하면 a의 반격에서 그 종류가 빠진다.
	t.Run("A-momentum-3", func(t *testing.T) {
		x := v6Expect(t, "A-momentum-3")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"momentum", "physical_power"}})
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: []string{"spell_lower_attack"}})
		h.sure()
		h.buff("a", "attack", "defense", "agility")
		h.endSide()
		B := h.baseWithout("a", "E", "", func(f *v6H) {
			f.forget("a", "momentum", "physical_power")
			f.unstatus("a", "attack")
		})
		r := h.attack("E", "a")
		st := h.statusOf("a", "attack")
		assert.Equal(t, x.Ints("attack_after"), []int{st.Turns, st.Value}, "E's hit cancelled the attack buff")
		b := v6aOne(t, v6aLanded(t, h, r, "a", "E"))
		v6aK(t, x, "counter", B, b.Damage)
	})

	// 약점공략: 대상에게 걸린 약화 종류 하나당 +0.1. 현행 확정 연타는 없어진다.
	t.Run("A-weak_point-1", func(t *testing.T) {
		x := v6Expect(t, "A-weak_point-1")
		h := v6aDuel(t, v6Unit{X: 5, Y: 6, Traits: []string{"weak_point"}}, v6Unit{X: 6, Y: 6})
		h.debuff("d", "mind", "agility")
		B := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("a", "weak_point") })
		bs := v6aLanded(t, h, h.attack("a", "d"), "a", "d")
		require.Len(t, bs, x.Int("strikes"))
		v6aK(t, x, "first", B, bs[0].Damage)
	})

	t.Run("A-weak_point-2", func(t *testing.T) {
		x := v6Expect(t, "A-weak_point-2")
		v := x.Sub("first_strike_debuff")
		h := v6aDuel(t, v6Unit{Class: "archer", Level: 30, Stats: [6]int{50, 50, 50, 120, 50, 50}, X: 3, Y: 6, Traits: []string{"weak_point", "spell_lower_mind"}},
			v6Unit{Stats: [6]int{50, 50, 50, 10, 50, 120}, X: 5, Y: 6})
		h.debuff("d", "agility")
		h.status("d", "poison", 3, 0) // 상태이상은 세지 않는다
		h.pin(rollDouble, 0)
		B := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("a", "weak_point", "spell_lower_mind") })
		bs := v6aLanded(t, h, h.attack("a", "d"), "a", "d")
		require.Len(t, bs, 2)
		v6aK(t, v, "first", B, bs[0].Damage)
		v6aK(t, v, "second", B, bs[1].Damage)
		st := h.statusOf("d", "mind")
		assert.Equal(t, v.Ints("mind_after"), []int{st.Turns, st.Value})

		v = x.Sub("seven")
		h = v6aDuel(t, v6Unit{Class: "archer", Level: 30, Stats: [6]int{50, 50, 50, 120, 50, 50}, X: 3, Y: 6, Traits: []string{"weak_point"}},
			v6Unit{Stats: [6]int{50, 50, 50, 10, 50, 120}, X: 5, Y: 6})
		h.debuff("d", "attack", "defense", "mind", "agility", "morale")
		h.status("d", "speed", 3, -1)
		h.status("d", "range", 3, -1)
		B = h.baseWithout("a", "d", "", func(f *v6H) { f.forget("a", "weak_point") })
		bs = v6aLanded(t, h, h.attack("a", "d"), "a", "d")
		require.Len(t, bs, 1)
		v6aK(t, v, "first", B, bs[0].Damage)
	})

	// 엄명이 첫 타의 정신력 저하를 막으면 둘째 타의 종류가 늘지 않는다.
	t.Run("A-weak_point-3", func(t *testing.T) {
		x := v6Expect(t, "A-weak_point-3")
		for _, name := range []string{"strict", "control"} {
			v := x.Sub(name)
			d := v6Unit{Stats: [6]int{50, 50, 50, 10, 50, 120}, X: 5, Y: 6}
			if name == "strict" {
				d.Traits = []string{"strict_order"}
			}
			h := v6aDuel(t, v6Unit{Class: "archer", Level: 30, Stats: [6]int{50, 50, 50, 120, 50, 50}, X: 3, Y: 6, Traits: []string{"weak_point", "spell_lower_mind", "physical_power"}}, d)
			h.debuff("d", "agility", "morale") // 엄명 전에 걸려 있던 약화
			h.pin(rollDouble, 0)
			B := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("a", "weak_point", "spell_lower_mind", "physical_power") })
			bs := v6aLanded(t, h, h.attack("a", "d"), "a", "d")
			require.Len(t, bs, 2, name)
			v6aK(t, v, "first", B, bs[0].Damage)
			v6aK(t, v, "second", B, bs[1].Damage)
			st := h.statusOf("d", "mind")
			assert.Equal(t, v.Ints("mind_after"), []int{st.Turns, st.Value}, name)
		}
	})
}

// v6aCounter is a's counter at E after E attacks a in E's turn; B is a's counter base taken before E strikes.
func v6aCounter(t *testing.T, h *v6H, strip func(f *v6H)) (v6Blow, float64) {
	t.Helper()
	if h.e.state.Turn != "enemy" {
		h.endSide()
	}
	require.Equal(t, "enemy", h.e.state.Turn)
	B := h.baseWithout("a", "E", "", strip)
	bs := v6aLanded(t, h, h.attack("E", "a"), "a", "E")
	require.NotEmpty(t, bs, "a strikes back")
	return bs[0], B
}

func TestV6A_Condition(t *testing.T) {
	// 개전: 타격 직전 대상 병력 ≥ 75%면 +0.3(현행 초과분 비례에서 바뀜).
	t.Run("A-opening-1", func(t *testing.T) {
		x := v6Expect(t, "A-opening-1")
		h := v6aDuel(t, v6Unit{X: 5, Y: 6, Traits: []string{"opening"}}, v6Unit{X: 6, Y: 6})
		B := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("a", "opening") })
		v6aK(t, x, "first", B, v6aFirst(t, h).Damage)
	})

	t.Run("A-opening-2", func(t *testing.T) {
		x := v6Expect(t, "A-opening-2")
		for _, name := range []string{"at_threshold", "below"} {
			v := x.Sub(name)
			h := v6aDuel(t, v6Unit{Class: "archer", Stats: [6]int{50, 50, 50, 120, 50, 50}, X: 3, Y: 6, Traits: []string{"opening"}},
				v6Unit{Stats: [6]int{50, 50, 50, 10, 50, 120}, X: 5, Y: 6})
			full := h.maxHP("d")
			hp := (3*full + 3) / 4 // 최대의 75% 이상인 가장 작은 병력
			if name == "below" {
				hp--
			} else {
				h.pin(rollDouble, 0)
			}
			h.setHP("d", hp)
			B := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("a", "opening") })
			bs := v6aLanded(t, h, h.attack("a", "d"), "a", "d")
			require.Len(t, bs, v.Int("strikes"), name)
			v6aK(t, v, "first", B, bs[0].Damage)
			if len(bs) > 1 {
				v6aK(t, v, "second", B, bs[1].Damage)
			}
		}
	})

	t.Run("A-opening-3", func(t *testing.T) {
		x := v6Expect(t, "A-opening-3")
		v := x.Sub("spell")
		h := v6aDuel(t, v6Unit{Class: "scholar", X: 3, Y: 6, Traits: []string{"fire", "opening"}}, v6Unit{X: 6, Y: 6, Traits: []string{"adaptable"}})
		h.status("d", "magic_guard", 3, 1)
		B := h.baseWithout("a", "d", "scorch", func(f *v6H) {
			f.forget("a", "opening")
			f.forget("d", "adaptable")
			f.unstatus("d", "magic_guard")
		})
		v6aK(t, v, "spell", B, v6aOne(t, v6aLanded(t, h, v6aResult(t, h, "a", "scorch", "d"), "a", "d")).Damage)

		v = x.Sub("counter")
		h = v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"opening"}})
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: []string{"physical_ward_2"}})
		h.sure()
		b, B := v6aCounter(t, h, func(f *v6H) {
			f.forget("a", "opening")
			f.forget("E", "physical_ward_2")
		})
		v6aK(t, v, "counter", B, b.Damage)
	})

	// 추살: 타격 직전 대상 병력×2 ≤ 최대면 물리 +0.3.
	t.Run("A-pursuit-1", func(t *testing.T) {
		x := v6Expect(t, "A-pursuit-1")
		h := v6aDuel(t, v6Unit{X: 5, Y: 6, Traits: []string{"pursuit"}}, v6Unit{Stats: [6]int{50, 50, 50, 50, 50, 120}, X: 6, Y: 6})
		// 검증 역할(P-320): 최대/4(855)는 기대 피해(B 660 × 1.3 = 858)보다 작아 피해가 남은 병력에서 잘린다.
		// 최대/3(1,140)도 병력×2 ≤ 최대라 추살 조건은 같다. 예상값은 그대로.
		h.setHP("d", h.maxHP("d")/3)
		B := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("a", "pursuit") })
		v6aK(t, x, "first", B, v6aFirst(t, h).Damage)
	})

	t.Run("A-pursuit-2", func(t *testing.T) {
		x := v6Expect(t, "A-pursuit-2")
		for _, name := range []string{"above_then_below", "at_half"} {
			v := x.Sub(name)
			h := v6aDuel(t, v6Unit{Class: "archer", Stats: [6]int{50, 50, 50, 120, 50, 50}, X: 3, Y: 6, Traits: []string{"pursuit"}},
				v6Unit{Stats: [6]int{50, 50, 50, 10, 50, 120}, X: 5, Y: 6})
			hp := h.maxHP("d") / 2 // 병력×2 ≤ 최대인 가장 큰 병력
			if name == "above_then_below" {
				hp++
				h.pin(rollDouble, 0)
			}
			h.setHP("d", hp)
			B := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("a", "pursuit") })
			bs := v6aLanded(t, h, h.attack("a", "d"), "a", "d")
			require.Len(t, bs, v.Int("strikes"), name)
			v6aK(t, v, "first", B, bs[0].Damage)
			if len(bs) > 1 {
				v6aK(t, v, "second", B, bs[1].Damage)
			}
		}
	})

	t.Run("A-pursuit-3", func(t *testing.T) {
		x := v6Expect(t, "A-pursuit-3")
		setup := func() *v6H {
			h := v6Arena(t)
			h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"pursuit", "anti_cavalry"}})
			h.place("E", v6Unit{Side: "enemy", Class: "light_cavalry", Stats: [6]int{50, 50, 50, 50, 50, 120}, X: 6, Y: 6, Traits: []string{"physical_ward"}})
			h.sure()
			h.setHP("E", h.maxHP("E")/2)
			return h
		}
		strip := func(f *v6H) {
			f.forget("a", "pursuit", "anti_cavalry")
			f.forget("E", "physical_ward")
		}
		v := x.Sub("direct")
		h := setup()
		B := h.baseWithout("a", "E", "", strip)
		v6aK(t, v, "first", B, v6aOne(t, v6aLanded(t, h, h.attack("a", "E"), "a", "E")).Damage)

		v = x.Sub("counter")
		b, B := v6aCounter(t, setup(), strip)
		v6aK(t, v, "counter", B, b.Damage)
	})

	// 낙봉: 문관 병종(civil) 대상 물리 +0.3.
	t.Run("A-fallen_phoenix-1", func(t *testing.T) {
		x := v6Expect(t, "A-fallen_phoenix-1")
		h := v6aDuel(t, v6Unit{X: 5, Y: 6, Traits: []string{"fallen_phoenix"}}, v6Unit{Class: "scholar", X: 6, Y: 6})
		B := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("a", "fallen_phoenix") })
		v6aK(t, x, "first", B, v6aFirst(t, h).Damage)
	})

	t.Run("A-fallen_phoenix-2", func(t *testing.T) {
		x := v6Expect(t, "A-fallen_phoenix-2")
		strip := func(f *v6H) { f.forget("a", "fallen_phoenix") }
		v := x.Sub("not_civil")
		h := v6aDuel(t, v6Unit{X: 5, Y: 6, Traits: []string{"fallen_phoenix"}}, v6Unit{X: 6, Y: 6})
		v6aK(t, v, "first", h.baseWithout("a", "d", "", strip), v6aFirst(t, h).Damage)

		v = x.Sub("spell")
		h = v6aDuel(t, v6Unit{X: 5, Y: 6, Traits: []string{"fallen_phoenix"}}, v6Unit{Class: "scholar", X: 6, Y: 6})
		assert.InDelta(t, v.Float("spell_ratio"), h.rawDamage("a", "d", "scorch")/h.baseWithout("a", "d", "scorch", strip), 1e-9, "낙봉 is physical only")
	})

	t.Run("A-fallen_phoenix-3", func(t *testing.T) {
		x := v6Expect(t, "A-fallen_phoenix-3")
		h := v6aDuel(t, v6Unit{X: 5, Y: 6, Traits: []string{"fallen_phoenix"}, Deputy: &v6Unit{Stats: [6]int{10, 10, 10, 10, 10, 10}, Traits: []string{"physical_power"}}},
			v6Unit{Class: "scholar", X: 6, Y: 6, Traits: []string{"physical_ward_2"}})
		h.status("d", "physical_guard", 3, 1)
		B := h.baseWithout("a", "d", "", func(f *v6H) {
			f.forget("a", "fallen_phoenix")
			f.forget("a_dep", "physical_power")
			f.forget("d", "physical_ward_2")
			f.unstatus("d", "physical_guard")
		})
		v6aK(t, x, "first", B, v6aFirst(t, h).Damage)
	})

	// 대기병 전술: 기병(mounted) 대상 물리 +0.3, 반격에도.
	t.Run("A-anti_cavalry-1", func(t *testing.T) {
		x := v6Expect(t, "A-anti_cavalry-1")
		h := v6aDuel(t, v6Unit{X: 5, Y: 6, Traits: []string{"anti_cavalry"}}, v6Unit{Class: "light_cavalry", X: 6, Y: 6})
		B := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("a", "anti_cavalry") })
		v6aK(t, x, "first", B, v6aFirst(t, h).Damage)
	})

	t.Run("A-anti_cavalry-2", func(t *testing.T) {
		x := v6Expect(t, "A-anti_cavalry-2")
		for name, class := range map[string]string{"counter_mounted": "light_cavalry", "counter_foot": "light_infantry"} {
			v := x.Sub(name)
			h := v6Arena(t)
			h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"anti_cavalry"}})
			h.place("E", v6Unit{Side: "enemy", Class: class, X: 6, Y: 6})
			h.sure()
			b, B := v6aCounter(t, h, func(f *v6H) { f.forget("a", "anti_cavalry") })
			v6aK(t, v, "counter", B, b.Damage)
		}
	})

	// 걸어 온 기병(기동전술 −0.1)과 물리피해감소 2단계 −0.2에 대기병 전술 +0.3·물리피해증가 +0.1.
	t.Run("A-anti_cavalry-3", func(t *testing.T) {
		x := v6Expect(t, "A-anti_cavalry-3")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 3, Y: 6, Traits: []string{"anti_cavalry", "physical_power"}})
		h.place("E", v6Unit{Side: "enemy", Class: "light_cavalry", X: 8, Y: 6, Traits: []string{"physical_ward_2", "mobile_tactics"}})
		h.sure()
		h.endSide()
		h.move("E", 4, 6)
		h.endSide()
		require.Equal(t, "ally", h.e.state.Turn)
		B := h.baseWithout("a", "E", "", func(f *v6H) {
			f.forget("a", "anti_cavalry", "physical_power")
			f.forget("E", "physical_ward_2", "mobile_tactics")
		})
		v6aK(t, x, "first", B, v6aOne(t, v6aLanded(t, h, h.attack("a", "E"), "a", "E")).Damage)
	})

	// 난전: 공격자가 매복 칸(산·숲)에 서면 물리 +0.3.
	t.Run("A-ambush_crit-1", func(t *testing.T) {
		x := v6Expect(t, "A-ambush_crit-1")
		h := v6Arena(t)
		h.ground(5, 6, "lt-")
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"ambush_crit"}})
		h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.sure()
		B := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("a", "ambush_crit") })
		v6aK(t, x, "first", B, v6aFirst(t, h).Damage)
	})

	t.Run("A-ambush_crit-2", func(t *testing.T) {
		x := v6Expect(t, "A-ambush_crit-2")
		strip := func(f *v6H) { f.forget("a", "ambush_crit") }
		cells := map[string][2]string{ // a's cell, d's cell
			"target_in_forest": {"l--", "lt-"},
			"mountain":         {"n--", "l--"},
			"spell":            {"lt-", "l--"},
		}
		require.ElementsMatch(t, x.Keys(), keys(cells))
		for _, name := range x.Keys() {
			v := x.Sub(name)
			h := v6Arena(t)
			h.ground(5, 6, cells[name][0])
			h.ground(6, 6, cells[name][1])
			h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"ambush_crit"}})
			h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6})
			h.sure()
			if name == "spell" {
				assert.InDelta(t, v.Float("spell_ratio"), h.rawDamage("a", "d", "scorch")/h.baseWithout("a", "d", "scorch", strip), 1e-9, "난전 is physical only")
				continue
			}
			v6aK(t, v, "first", h.baseWithout("a", "d", "", strip), v6aFirst(t, h).Damage)
		}
	})

	t.Run("A-ambush_crit-3", func(t *testing.T) {
		x := v6Expect(t, "A-ambush_crit-3")
		h := v6Arena(t)
		h.ground(4, 6, "lt-")
		h.place("a", v6Unit{Class: "archer", X: 4, Y: 6, Traits: []string{"ambush_crit", "range_power"}})
		h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: []string{"physical_ward_2", "shield_art"}})
		h.sure()
		B := h.baseWithout("a", "d", "", func(f *v6H) {
			f.forget("a", "ambush_crit", "range_power")
			f.forget("d", "physical_ward_2") // 방패술은 방어력(D)이라 B에 남긴다
		})
		v6aK(t, x, "first", B, v6aFirst(t, h).Damage)
	})

	// 원거리 위력: 맨해튼 거리 1칸당 +0.05, 최대 +0.2.
	t.Run("A-range_power-1", func(t *testing.T) {
		x := v6Expect(t, "A-range_power-1")
		h := v6aDuel(t, v6Unit{Class: "archer", X: 3, Y: 6, Traits: []string{"range_power"}}, v6Unit{X: 5, Y: 6})
		B := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("a", "range_power") })
		v6aK(t, x, "first", B, v6aFirst(t, h).Damage)
	})

	t.Run("A-range_power-2", func(t *testing.T) {
		x := v6Expect(t, "A-range_power-2")
		far := map[string][2]int{"dist3": {6, 0}, "dist4": {7, 1}, "dist5": {8, 2}} // d's x, a's range buff
		require.ElementsMatch(t, x.Keys(), keys(far))
		for _, name := range x.Keys() {
			v := x.Sub(name)
			h := v6aDuel(t, v6Unit{Class: "archer", X: 3, Y: 6, Traits: []string{"range_power"}}, v6Unit{X: far[name][0], Y: 6})
			if n := far[name][1]; n > 0 {
				h.status("a", "range", 3, n)
			}
			B := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("a", "range_power") })
			v6aK(t, v, "first", B, v6aFirst(t, h).Damage)
		}
	})

	t.Run("A-range_power-3", func(t *testing.T) {
		x := v6Expect(t, "A-range_power-3")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "archer", X: 3, Y: 6, Traits: []string{"range_power", "dense_fire"}})
		h.place("Z", v6Unit{X: 2, Y: 6})
		h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: []string{"shield_art_2", "physical_ward"}})
		h.sure()
		B := h.baseWithout("a", "d", "", func(f *v6H) {
			f.forget("a", "range_power", "dense_fire")
			f.forget("d", "physical_ward")
		})
		v6aK(t, x, "first", B, v6aFirst(t, h).Damage)
	})

	// 밀집사격: 주변 8칸 아군 1명당 원거리 물리 +0.05.
	t.Run("A-dense_fire-1", func(t *testing.T) {
		x := v6Expect(t, "A-dense_fire-1")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "archer", X: 4, Y: 6, Traits: []string{"dense_fire"}})
		h.place("Z1", v6Unit{X: 4, Y: 5})
		h.place("Z2", v6Unit{X: 4, Y: 7})
		h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.sure()
		B := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("a", "dense_fire") })
		v6aK(t, x, "first", B, v6aFirst(t, h).Damage)
	})

	t.Run("A-dense_fire-2", func(t *testing.T) {
		x := v6Expect(t, "A-dense_fire-2")
		strip := func(f *v6H) { f.forget("a", "dense_fire") }
		v := x.Sub("count")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "archer", X: 4, Y: 6, Traits: []string{"dense_fire"}})
		for id, p := range map[string][2]int{"Z1": {4, 5}, "Z2": {3, 7}, "Z3": {5, 5}, "far": {2, 6}} {
			h.place(id, v6Unit{X: p[0], Y: p[1]})
		}
		h.place("foe", v6Unit{Side: "enemy", X: 3, Y: 6})
		h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.sure()
		v6aK(t, v, "first", h.baseWithout("a", "d", "", strip), v6aFirst(t, h).Damage)

		v = x.Sub("eight")
		h = v6Arena(t)
		h.place("a", v6Unit{Class: "archer", X: 4, Y: 6, Traits: []string{"dense_fire"}})
		i := 0
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				if dx != 0 || dy != 0 {
					i++
					h.place("Z"+string(rune('0'+i)), v6Unit{X: 4 + dx, Y: 6 + dy})
				}
			}
		}
		h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.sure()
		v6aK(t, v, "first", h.baseWithout("a", "d", "", strip), v6aFirst(t, h).Damage)

		v = x.Sub("melee")
		h = v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"dense_fire"}})
		h.place("Z1", v6Unit{X: 5, Y: 5})
		h.place("Z2", v6Unit{X: 5, Y: 7})
		h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.sure()
		v6aK(t, v, "first", h.baseWithout("a", "d", "", strip), v6aFirst(t, h).Damage)
	})

	t.Run("A-dense_fire-3", func(t *testing.T) {
		x := v6Expect(t, "A-dense_fire-3")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "archer", X: 4, Y: 6, Traits: []string{"dense_fire"}})
		for id, p := range map[string][2]int{"Z1": {4, 5}, "Z2": {4, 7}, "Z3": {3, 6}} {
			h.place(id, v6Unit{X: p[0], Y: p[1]})
		}
		h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.sure()
		h.status("a", "sure_crit", 1, 0)
		h.status("d", "physical_guard", 3, 1)
		B := h.baseWithout("a", "d", "", func(f *v6H) {
			f.forget("a", "dense_fire")
			f.unstatus("d", "physical_guard")
		})
		b := v6aFirst(t, h)
		assert.True(t, b.Crit)
		v6aK(t, x, "first", B, b.Damage)
	})

	// 기동전술: 걸은 뒤 다음 자기 차례까지 받는 물리 −0.1, 2단계는 주는 물리 +0.1.
	t.Run("A-mobile_tactics-1", func(t *testing.T) {
		x := v6Expect(t, "A-mobile_tactics-1")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 3, Y: 6, Traits: []string{"mobile_tactics"}})
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.sure()
		h.move("a", 5, 6)
		h.endSide()
		B := h.baseWithout("E", "a", "", func(f *v6H) { f.forget("a", "mobile_tactics") })
		v6aK(t, x, "first", B, v6aOne(t, v6aLanded(t, h, h.attack("E", "a"), "E", "a")).Damage)
	})

	t.Run("A-mobile_tactics-2", func(t *testing.T) {
		x := v6Expect(t, "A-mobile_tactics-2")
		h := v6aDuel(t, v6Unit{X: 3, Y: 6, Traits: []string{"mobile_tactics_2"}}, v6Unit{X: 6, Y: 6})
		strip := func(f *v6H) { f.forget("a", "mobile_tactics_2") }
		h.move("a", 5, 6)
		v := x.Sub("walked")
		v6aK(t, v, "first", h.baseWithout("a", "d", "", strip), v6aFirst(t, h).Damage)
		h.nextOwnTurn()
		v = x.Sub("next_turn")
		v6aK(t, v, "first", h.baseWithout("a", "d", "", strip), v6aFirst(t, h).Damage)
	})

	t.Run("A-mobile_tactics-3", func(t *testing.T) {
		x := v6Expect(t, "A-mobile_tactics-3")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 3, Y: 6, Traits: []string{"mobile_tactics_2"}})
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: []string{"physical_power"}})
		h.sure()
		h.status("a", "physical_guard", 3, 1) // 인내
		h.move("a", 5, 6)
		h.endSide()
		strip := func(f *v6H) {
			f.forget("E", "physical_power")
			f.forget("a", "mobile_tactics_2")
			f.unstatus("a", "physical_guard")
		}
		BE := h.baseWithout("E", "a", "", strip)
		Ba := h.baseWithout("a", "E", "", strip)
		r := h.attack("E", "a")
		v6aK(t, x, "enemy", BE, v6aOne(t, v6aLanded(t, h, r, "E", "a")).Damage)
		v6aK(t, x, "counter", Ba, v6aOne(t, v6aLanded(t, h, r, "a", "E")).Damage)
	})

	// 안하무인: 상대 무력이 자신보다 20 넘게 낮으면 받는 물리 −0.25(2단계 −0.5). 무력은 부관 보정 뒤 유효값.
	t.Run("A-arrogance-1", func(t *testing.T) {
		x := v6Expect(t, "A-arrogance-1")
		h := v6aDuel(t, v6Unit{X: 5, Y: 6}, v6Unit{Stats: [6]int{50, 80, 50, 50, 50, 50}, X: 6, Y: 6, Traits: []string{"arrogance"}})
		B := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("d", "arrogance") })
		v6aK(t, x, "first", B, v6aFirst(t, h).Damage)
	})

	t.Run("A-arrogance-2", func(t *testing.T) {
		x := v6Expect(t, "A-arrogance-2")
		holders := map[string]v6Unit{
			"gap20":        {Stats: [6]int{50, 70, 50, 50, 50, 50}, Traits: []string{"arrogance"}},
			"gap21":        {Stats: [6]int{50, 71, 50, 50, 50, 50}, Traits: []string{"arrogance"}},
			"stage2_gap21": {Stats: [6]int{50, 71, 50, 50, 50, 50}, Traits: []string{"arrogance_2"}},
		}
		require.ElementsMatch(t, x.Keys(), keys(holders))
		for _, name := range x.Keys() {
			v := x.Sub(name)
			d := holders[name]
			d.X, d.Y = 6, 6
			h := v6aDuel(t, v6Unit{X: 5, Y: 6}, d)
			B := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("d", "arrogance", "arrogance_2") })
			v6aK(t, v, "first", B, v6aFirst(t, h).Damage)
		}
	})

	t.Run("A-arrogance-3", func(t *testing.T) {
		x := v6Expect(t, "A-arrogance-3")
		pairs := map[string][2]v6Unit{
			"attacker_deputy": {
				{Stats: [6]int{50, 50, 50, 50, 50, 50}, Deputy: &v6Unit{Stats: [6]int{10, 90, 10, 10, 10, 50}}},
				{Stats: [6]int{50, 80, 50, 50, 50, 50}},
			},
			"holder_deputy": {
				{Stats: [6]int{50, 50, 50, 50, 50, 50}},
				{Stats: [6]int{50, 60, 50, 50, 50, 50}, Deputy: &v6Unit{Stats: [6]int{10, 100, 10, 10, 10, 50}}},
			},
		}
		require.ElementsMatch(t, x.Keys(), keys(pairs))
		for _, name := range x.Keys() {
			v := x.Sub(name)
			a, d := pairs[name][0], pairs[name][1]
			a.X, a.Y, a.Traits = 5, 6, []string{"physical_power"}
			d.X, d.Y, d.Traits = 6, 6, []string{"arrogance_2"}
			h := v6aDuel(t, a, d)
			B := h.baseWithout("a", "d", "", func(f *v6H) {
				f.forget("a", "physical_power")
				f.forget("d", "arrogance_2")
			})
			v6aK(t, v, "first", B, v6aFirst(t, h).Damage)
		}
	})
}
