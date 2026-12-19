
package core

// 영역 C: 보복·횡격·돌파·경계·철갑·금강. 기대값은 expected-C.json에서만 읽는다.

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestV6C_Reprisal(t *testing.T) {
	t.Run("C-reprisal-1", func(t *testing.T) {
		x := v6Expect(t, "C-reprisal-1")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"reprisal"}})
		h.place("e1", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.place("e2", v6Unit{Side: "enemy", X: 5, Y: 5})
		h.place("d", v6Unit{Side: "enemy", X: 4, Y: 6})
		h.sure()
		h.endSide()
		h.pin(rollDouble, 0)
		h.attack("e1", "a") // two blows
		h.pin(rollDouble, 99)
		h.attack("e2", "a") // one blow
		h.endSide()
		require.Equal(t, "ally", h.e.state.Turn)
		assert.Equal(t, x.Int("stacks"), h.statusOf("a", "reprisal").Turns, "피해를 받은 타격마다 1중첩")
		h.setHP("a", h.maxHP("a"))
		h.pin(rollDouble, 0)
		B := h.baseWithout("a", "d", "", func(f *v6H) { f.unstatus("a", "reprisal") })
		bs := v6cLanded(t, h.blows(h.attack("a", "d"), "a", "d"))
		v6cKs(t, bs, B, x.Floats("ks"), x.Ints("at100"))
		assert.Equal(t, x.Ints("after_action"), v6cSt(h, "a", "reprisal"), "행동이 끝나면 0")
	})

	t.Run("C-reprisal-2", func(t *testing.T) {
		x := v6Expect(t, "C-reprisal-2")
		h := v6cPair(t, []string{"reprisal"}, nil)
		h.endSide()
		h.status("a", "reprisal", x.Int("stacks_before"), 0)
		B := h.baseWithout("a", "d", "", func(f *v6H) { f.unstatus("a", "reprisal") })
		r := h.attack("d", "a")
		v6cKs(t, v6cLanded(t, h.blows(r, "a", "d")), B, []float64{x.Float("counter_k")}, []int{x.Int("counter_at100")})
		assert.Equal(t, x.Int("stacks_after_hit"), h.statusOf("a", "reprisal").Turns, "반격은 쓰지도 소모하지도 않고, 맞은 타격 하나가 쌓인다")

		m := v6cPair(t, []string{"reprisal"}, nil)
		m.endSide()
		m.status("a", "reprisal", x.Int("stacks_before"), 0)
		m.pin(rollHit, 99)
		require.True(t, m.blows(m.attack("d", "a"), "d", "a")[0].Miss)
		assert.Equal(t, x.Int("stacks_after_miss"), m.statusOf("a", "reprisal").Turns, "빗나간 타격은 쌓이지 않는다")
		m.endSide()
		require.Equal(t, "ally", m.e.state.Turn)
		assert.Equal(t, x.Int("stacks_at_own_turn"), m.statusOf("a", "reprisal").Turns)
		m.endSide()
		assert.Equal(t, x.Int("stacks_after_own_end"), m.statusOf("a", "reprisal").Turns, "쓰지 않으면 자기 진영 차례가 끝날 때 0")
	})

	t.Run("C-reprisal-3", func(t *testing.T) {
		x := v6Expect(t, "C-reprisal-3")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"reprisal", "reprisal_2"}})
		h.place("X", v6Unit{X: 5, Y: 7})
		h.place("Y", v6Unit{X: 5, Y: 10})
		h.place("e", v6Unit{Side: "enemy", X: 6, Y: 7})
		h.place("e2", v6Unit{Side: "enemy", X: 6, Y: 10})
		h.place("e3", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.place("d", v6Unit{Side: "enemy", X: 4, Y: 6})
		h.sure()
		h.endSide()
		h.pin(rollDouble, 0)
		h.attack("e", "X") // two blows on the ally next to a
		h.pin(rollDouble, 99)
		h.attack("e2", "Y") // an ally out of the eight cells
		h.attack("e3", "a")
		h.endSide()
		assert.Equal(t, x.Int("stacks"), h.statusOf("a", "reprisal").Turns)
		h.setHP("a", h.maxHP("a"))
		B := h.baseWithout("a", "d", "", func(f *v6H) { f.unstatus("a", "reprisal") })
		v6cKs(t, v6cLanded(t, h.blows(h.attack("a", "d"), "a", "d")), B, []float64{x.Float("first_k")}, []int{x.Int("at100")})
	})

	t.Run("C-reprisal-4", func(t *testing.T) {
		x := v6Expect(t, "C-reprisal-4")
		h := v6Arena(t)
		v6cCaster(h, 2, 6, "fire", "spread", "reprisal")
		h.place("d", v6Unit{Side: "enemy", X: 5, Y: 6})
		h.place("d2", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.sure()
		h.status("d", "magic_guard", 3, 1) // 교변
		h.status("s", "reprisal", x.Int("stacks"), 0)
		strip := func(f *v6H) {
			f.unstatus("s", "reprisal")
			f.unstatus("d", "magic_guard")
		}
		B, B2 := h.baseWithout("s", "d", "fire_array", strip), h.baseWithout("s", "d2", "fire_array", strip)
		r := h.skill("s", "fire_array", "d")
		v6cKs(t, v6cLanded(t, h.blows(r, "s", "d")), B, []float64{x.Float("d_k")}, []int{x.Int("d_at100")})
		v6cKs(t, v6cLanded(t, h.blows(r, "s", "d2")), B2, []float64{x.Float("d2_k")}, []int{x.Int("d2_at100")})
		assert.Equal(t, x.Ints("after_action"), v6cSt(h, "s", "reprisal"))
	})

	t.Run("C-reprisal-5", func(t *testing.T) {
		x := v6Expect(t, "C-reprisal-5")
		h := v6Arena(t)
		h.place("p", v6cHalberd("reprisal"))
		v6cFoes(h, map[string][3]int{"d1": {6, 6, 1}, "d3": {5, 7, 1500}})
		h.sure()
		h.status("p", "reprisal", x.Int("stacks"), 0)
		B := h.baseWithout("p", "d3", "", func(f *v6H) { f.unstatus("p", "reprisal") })
		r := h.attack("p", "d1")
		v6cKs(t, v6cLanded(t, h.blows(r, "p", "d3")), B, []float64{x.Float("sweep_k")}, []int{x.Int("at100")})
		assert.Equal(t, x.Ints("after_action"), v6cSt(h, "p", "reprisal"))
	})
}

func TestV6C_SideStrike(t *testing.T) {
	t.Run("C-side_strike-1", func(t *testing.T) {
		x := v6Expect(t, "C-side_strike-1")
		h := v6cPair(t, []string{"side_strike"}, nil)
		v6cFoes(h, map[string][3]int{"f1": {6, 5, 0}, "f2": {6, 7, 0}, "f3": {7, 6, 0}})
		B := map[string]float64{}
		for _, id := range []string{"d", "f1", "f2"} {
			B[id] = h.baseWithout("a", id, "", func(f *v6H) { f.forget("a", "side_strike") })
		}
		r := h.attack("a", "d")
		v6cKs(t, v6cLanded(t, h.blows(r, "a", "d")), B["d"], []float64{x.Float("target_k")}, []int{x.Int("target_at100")})
		for _, id := range []string{"f1", "f2"} {
			v6cKs(t, v6cLanded(t, h.blows(r, "a", id)), B[id], []float64{x.Float("side_share")}, []int{x.Int("side_at100")})
		}
		assert.Len(t, h.blows(r, "a", "f3"), x.Int("behind_strikes"), "뒤 칸은 맞지 않는다")
	})

	t.Run("C-side_strike-2", func(t *testing.T) {
		x := v6Expect(t, "C-side_strike-2")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "archer", X: 4, Y: 6, Traits: []string{"side_strike"}})
		h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.place("f1", v6Unit{Side: "enemy", X: 6, Y: 5})
		h.place("x", v6Unit{X: 6, Y: 7})
		h.sure()
		B := h.baseWithout("a", "f1", "", func(f *v6H) { f.forget("a", "side_strike") })
		r := h.attack("a", "d")
		v6cKs(t, v6cLanded(t, h.blows(r, "a", "f1")), B, []float64{x.Float("side_share")}, []int{x.Int("side_at100")})
		assert.Len(t, h.blows(r, "a", "x"), x.Int("ally_strikes"), "아군은 맞지 않는다")
	})

	t.Run("C-side_strike-3", func(t *testing.T) {
		x := v6Expect(t, "C-side_strike-3")
		h := v6cPair(t, []string{"counter_ward"}, []string{"side_strike"})
		h.place("X", v6Unit{X: 5, Y: 7})
		strip := func(f *v6H) {
			f.forget("a", "counter_ward")
			f.forget("d", "side_strike")
		}
		Ba, BX := h.baseWithout("d", "a", "", strip), h.baseWithout("d", "X", "", strip)
		r := h.attack("a", "d")
		v6cKs(t, v6cLanded(t, h.blows(r, "d", "a")), Ba, []float64{x.Float("a_counter_k")}, []int{x.Int("a_at100")})
		xs := v6cLanded(t, h.blows(r, "d", "X"))
		require.Len(t, xs, 1, "반격의 횡격이 X도 친다")
		k := x.Float("x_counter_k") * x.Float("x_share")
		v6cAt100(t, k, x.Int("x_at100"))
		assert.Equal(t, v6Floor(BX, k), xs[0].Damage, "X는 반격피해감소 보유자가 아니다")
	})
}

func TestV6C_Breakthrough(t *testing.T) {
	t.Run("C-breakthrough-1", func(t *testing.T) {
		x := v6Expect(t, "C-breakthrough-1")
		h := v6cPair(t, []string{"breakthrough"}, nil)
		B := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("a", "breakthrough") })
		r := h.attack("a", "d")
		v6cKs(t, v6cLanded(t, h.blows(r, "a", "d")), B, []float64{x.Float("first_k")}, []int{x.Int("at100")})
		d := h.unit("d")
		assert.Equal(t, x.Ints("d_cell"), []int{d.X, d.Y}, "한 칸 밀린다")
		assert.Len(t, h.events(r, "knockback"), x.Int("knockbacks"))
	})

	t.Run("C-breakthrough-2", func(t *testing.T) {
		x := v6Expect(t, "C-breakthrough-2")
		for _, name := range []string{"plain", "crit"} {
			v := x.Sub(name)
			h := v6cPair(t, []string{"breakthrough"}, nil)
			h.place("b", v6Unit{Side: "enemy", X: 7, Y: 6}) // the cell behind d is taken
			if name == "crit" {
				h.status("a", "sure_crit", 1, 0)
			}
			B := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("a", "breakthrough") })
			r := h.attack("a", "d")
			v6cKs(t, v6cLanded(t, h.blows(r, "a", "d")), B, []float64{v.Float("first_k")}, []int{v.Int("at100")})
			d := h.unit("d")
			assert.Equal(t, x.Ints("d_cell"), []int{d.X, d.Y}, name)
		}
	})

	t.Run("C-breakthrough-3", func(t *testing.T) {
		x := v6Expect(t, "C-breakthrough-3")
		for _, name := range []string{"free", "blocked"} {
			v := x.Sub(name)
			h := v6cPair(t, []string{"counter_ward"}, []string{"breakthrough"})
			if name == "blocked" {
				h.place("z", v6Unit{X: 4, Y: 6}) // the cell behind a is taken
			}
			B := h.baseWithout("d", "a", "", func(f *v6H) {
				f.forget("a", "counter_ward")
				f.forget("d", "breakthrough")
			})
			r := h.attack("a", "d")
			v6cKs(t, v6cLanded(t, h.blows(r, "d", "a")), B, []float64{v.Float("counter_k")}, []int{v.Int("at100")})
			a := h.unit("a")
			assert.Equal(t, v.Ints("a_cell"), []int{a.X, a.Y}, name)
		}
	})
}

func TestV6C_GuardPrep(t *testing.T) {
	t.Run("C-guard_prep-1", func(t *testing.T) {
		x := v6Expect(t, "C-guard_prep-1")
		h := v6cPair(t, []string{"guard_prep"}, nil)
		h.place("d2", v6Unit{Side: "enemy", X: 5, Y: 7})
		h.setMP("a", 30)
		h.skill("a", "guard", "a")
		assert.Equal(t, 30-x.Int("mp_cost"), h.unit("a").MP)
		assert.Equal(t, x.Int("ward_turns"), h.statusOf("a", "ward_physical").Turns)
		_, err := h.fork().try(Command{Kind: "attack", Actor: "a", Target: "d"})
		assert.Equal(t, x.Bool("attack_after"), err == nil, "준비병법 뒤에도 공격: %v", err)
		h.endSide()
		bs := h.blows(h.attack("d", "a"), "d", "a")
		require.Len(t, bs, 1)
		assert.Equal(t, x.Str("first_text"), bs[0].Text, "방호가 막는다")
		bs = h.blows(h.attack("d2", "a"), "d2", "a")
		require.Len(t, bs, 1)
		assert.Equal(t, x.Bool("second_hit"), bs[0].Hit, "한 번 막으면 사라진다")
	})

	t.Run("C-guard_prep-2", func(t *testing.T) {
		x := v6Expect(t, "C-guard_prep-2")
		h := v6cPair(t, []string{"guard_prep"}, nil)
		h.setMP("a", 30)
		h.skill("a", "guard", "a")
		h.endSide()
		assert.Equal(t, x.Int("turns_in_enemy_turn_1"), h.statusOf("a", "ward_physical").Turns)
		h.nextOwnTurn()
		h.endSide()
		require.Equal(t, "enemy", h.e.state.Turn)
		assert.Equal(t, x.Int("turns_in_enemy_turn_2"), h.statusOf("a", "ward_physical").Turns, "2턴 뒤 만료")
		bs := h.blows(h.attack("d", "a"), "d", "a")
		require.Len(t, bs, 1)
		assert.Equal(t, x.Bool("hit_in_enemy_turn_2"), bs[0].Hit)

		s := v6Arena(t)
		s.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"guard_prep"}})
		s.place("r", v6Unit{Side: "enemy", Class: "archer", X: 7, Y: 6})
		s.place("m", v6Unit{Side: "enemy", Class: "scholar", X: 5, Y: 3, Traits: []string{"fire"}})
		s.sure()
		s.setMP("a", 30)
		s.skill("a", "guard", "a")
		s.endSide()
		s.setMP("m", 30)
		ms := s.blows(s.skill("m", "scorch", "a"), "m", "a")
		require.Len(t, ms, 1)
		assert.Equal(t, x.Bool("spell_hit"), ms[0].Hit, "책략은 막지 않는다")
		rs := s.blows(s.attack("r", "a"), "r", "a")
		require.Len(t, rs, 1)
		assert.Equal(t, x.Str("ranged_text"), rs[0].Text, "원거리 물리도 막는다")
	})

	t.Run("C-guard_prep-3", func(t *testing.T) {
		x := v6Expect(t, "C-guard_prep-3")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"guard_prep"}})
		h.place("r", v6Unit{Side: "enemy", Class: "archer", X: 7, Y: 6, Traits: []string{"sure_shot"}})
		h.place("d", v6Unit{Side: "enemy", X: 5, Y: 7})
		h.sure()
		h.setMP("a", 30)
		h.skill("a", "guard", "a")
		h.endSide()
		h.pin(rollHit, 99)
		assert.InDelta(t, x.Float("sure_shot_hit"), h.hitChance("r", "a", ""), 1e-9, "막기가 확정 명중보다 먼저")
		bs := h.blows(h.attack("r", "a"), "r", "a")
		require.Len(t, bs, 1)
		assert.Equal(t, x.Str("sure_shot_text"), bs[0].Text)
		h.pin(rollHit, 0)
		bs = h.blows(h.attack("d", "a"), "d", "a")
		require.Len(t, bs, 1)
		assert.Equal(t, x.Bool("next_hit"), bs[0].Hit)
	})
}

func TestV6C_IronArmor(t *testing.T) {
	t.Run("C-iron_armor-1", func(t *testing.T) {
		x := v6Expect(t, "C-iron_armor-1")
		h := v6cPair(t, nil, []string{"iron_armor"})
		B := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("d", "iron_armor") })
		full := h.maxHP("d")
		require.Greater(t, B, float64(full)*x.Float("limit"), "준비: 한 타격이 기준을 넘는다")
		bs := v6cLanded(t, h.blows(h.attack("a", "d"), "a", "d"))
		require.Len(t, bs, 1)
		assert.Equal(t, v6cBulwark(B, full, x.Float("limit")), bs[0].Damage)
		assert.Equal(t, x.Int("at4000_raw1000"), v6cBulwark(1000, 4000, x.Float("limit")))
	})

	t.Run("C-iron_armor-2", func(t *testing.T) {
		x := v6Expect(t, "C-iron_armor-2")
		for name, u := range map[string]v6Unit{
			"learned": {Side: "enemy", X: 6, Y: 6, Traits: []string{"iron_armor", "iron_armor_2"}},
			"equip":   {Side: "enemy", X: 6, Y: 6, Equip: []string{"black_iron_armor"}},
		} {
			h := v6Arena(t)
			h.place("a", v6Unit{X: 5, Y: 6})
			h.place("d", u)
			h.sure()
			B := h.rawDamage("a", "d", "") // 철갑은 rawDamage 밖(내림 직전)이고, 흑철갑의 능력치 보너스는 B에 남긴다
			bs := v6cLanded(t, h.blows(h.attack("a", "d"), "a", "d"))
			require.Len(t, bs, 1)
			assert.Equal(t, v6cBulwark(B, h.maxHP("d"), x.Float("limit")), bs[0].Damage, name)
		}

		w := v6Arena(t)
		w.place("a", v6Unit{X: 5, Y: 6, Stats: [6]int{50, 10, 50, 50, 50, 50}})
		w.place("d", v6Unit{Side: "enemy", X: 6, Y: 6, Stats: [6]int{50, 50, 50, 50, 50, 120}, Traits: []string{"iron_armor"}})
		w.sure()
		B := w.baseWithout("a", "d", "", func(f *v6H) { f.forget("d", "iron_armor") })
		require.LessOrEqual(t, B, float64(w.maxHP("d"))*0.2, "준비: 기준 이하의 타격")
		v6cKs(t, v6cLanded(t, w.blows(w.attack("a", "d"), "a", "d")), B, []float64{x.Float("below_k")}, []int{x.Int("below_at100")})
	})

	t.Run("C-iron_armor-3", func(t *testing.T) {
		x := v6Expect(t, "C-iron_armor-3")
		h := v6cPair(t, []string{"side_strike"}, nil)
		h.place("f", v6Unit{Side: "enemy", X: 6, Y: 5, Traits: []string{"iron_armor", "iron_armor_2"}})
		h.status("a", "sure_crit", 1, 0)
		B := h.baseWithout("a", "f", "", func(f *v6H) {
			f.forget("a", "side_strike")
			f.forget("f", "iron_armor", "iron_armor_2")
		})
		bs := v6cLanded(t, h.blows(h.attack("a", "d"), "a", "f"))
		require.Len(t, bs, 1)
		assert.True(t, bs[0].Crit)
		raw := B * x.Float("crit_k") * x.Float("side_share")
		require.Greater(t, raw, float64(h.maxHP("f"))*x.Float("limit"), "준비: 계수·몫 뒤에도 기준을 넘는다")
		assert.Equal(t, v6cBulwark(raw, h.maxHP("f"), x.Float("limit")), bs[0].Damage, "계수·몫 → 철갑 → 내림")
	})
}

func TestV6C_Diamond(t *testing.T) {
	t.Run("C-diamond-1", func(t *testing.T) {
		x := v6Expect(t, "C-diamond-1")
		h := v6cPair(t, nil, []string{"diamond"})
		h.pin(rollDouble, 0)
		B := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("d", "diamond") })
		bs := h.blows(h.attack("a", "d"), "a", "d")
		require.Len(t, bs, 2)
		v6cKs(t, v6cLanded(t, bs[:1]), B, []float64{x.Float("first_k")}, []int{x.Int("at100")})
		assert.Equal(t, x.Bool("second_missed"), bs[1].Miss, "둘째 타 차단")
		assert.Equal(t, x.Int("second_damage"), bs[1].Damage)
	})

	t.Run("C-diamond-2", func(t *testing.T) {
		x := v6Expect(t, "C-diamond-2")
		for name, u := range map[string]v6Unit{
			"stage1": {Side: "enemy", X: 6, Y: 6, Traits: []string{"diamond"}},
			"stage2": {Side: "enemy", X: 6, Y: 6, Traits: []string{"diamond", "diamond_2"}},
			"equip":  {Side: "enemy", X: 6, Y: 6, Equip: []string{"golden_breastplate"}},
		} {
			v := x.Sub(name)
			h := v6Arena(t)
			h.place("a", v6Unit{X: 5, Y: 6})
			h.place("d", u)
			h.sure()
			h.status("a", "sure_crit", 1, 0)
			B := h.rawDamage("a", "d", "")
			bs := h.blows(h.attack("a", "d"), "a", "d")
			require.Len(t, bs, 1)
			assert.Equal(t, v.Bool("missed"), bs[0].Miss, name)
			v6cAt100(t, v.Float("k"), v.Int("at100"))
			assert.Equal(t, v6Floor(B, v.Float("k")), bs[0].Damage, name)
		}
	})

	t.Run("C-diamond-3", func(t *testing.T) {
		x := v6Expect(t, "C-diamond-3")
		h := v6cPair(t, []string{"vital_strike"}, []string{"diamond"})
		h.status("a", "prep_sure_double", 1, 0) // 연전 준비
		B := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("d", "diamond") })
		bs := h.blows(h.attack("a", "d"), "a", "d")
		require.Len(t, bs, 2)
		v6cKs(t, v6cLanded(t, bs[:1]), B, []float64{x.Float("first_k")}, []int{x.Int("at100")})
		assert.True(t, bs[1].Miss, "금강이 둘째 타를 막는다")
		assert.Equal(t, x.Int("second_damage"), bs[1].Damage, "차단된 타격에는 급소 피해가 없다")
	})
}
