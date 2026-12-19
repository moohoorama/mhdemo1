package core

// 보충 영역 X2(D-530): 최종 검증 뒤 남은 공백. 허점은 한 행동에서 대상마다 한 번(D-170·D-662, P-439), 보복은
// 명령한 공격의 타격에만(D-316 — 요극·반격·협동·호위 제외). 기대값은 testdata/v6/expected-X.json(X2 사례는 파일
// 끝에 덧붙임, D-530)에서만 읽고, 사례 표는 docs/ver6/tests-X2.md에 있다. 하네스 명령·래퍼만 쓴다.

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// v6x2St is a status as the cases write it: [turns left, value], [0, 0] when the unit has none.
func v6x2St(h *v6H, id, name string) []int {
	h.t.Helper()
	st := h.statusOf(id, name)
	return []int{st.Turns, st.Value}
}

// v6x2Stacks is the unit's 보복 stacks (the turns of its reprisal status).
func v6x2Stacks(h *v6H, id string) int {
	h.t.Helper()
	return h.statusOf(id, "reprisal").Turns
}

// v6x2At100 checks the table value a case writes next to a coefficient: floor(100 × k).
func v6x2At100(t *testing.T, k float64, at100 int) {
	t.Helper()
	assert.Equal(t, at100, v6Floor(100, k), "the table at base 100 for K %.2f", k)
}

// v6x2Ks checks landed blows against coefficients on base B (B×K, the floor last).
func v6x2Ks(t *testing.T, bs []v6Blow, B float64, ks []float64) {
	t.Helper()
	require.Len(t, bs, len(ks), "blows %+v", bs)
	for i, k := range ks {
		assert.True(t, bs[i].Hit, "blow %d landed: %+v", i+1, bs[i])
		assert.Equal(t, v6Floor(B, k), bs[i].Damage, "blow %d (K %.2f, B %.1f)", i+1, k, B)
	}
}

// v6x2Foe is a sturdy enemy 경보병 (매력 120) at (x, y): damage never runs into its HP.
func v6x2Foe(x, y int) v6Unit {
	return v6Unit{Side: "enemy", Stats: [6]int{50, 50, 50, 50, 50, 120}, X: x, Y: y}
}

func TestV6X_ExposedOnce(t *testing.T) {
	t.Run("X-exposed_gap-1", func(t *testing.T) {
		x := v6Expect(t, "X-exposed_gap-1")
		setup := func(double int, second bool) *v6H {
			h := v6Arena(t)
			h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"exposed_gap"}})
			if second {
				h.place("b", v6Unit{X: 7, Y: 6, Traits: []string{"exposed_gap"}})
			}
			h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6})
			h.buff("d", "agility")
			h.sure()
			h.pin(rollHit, 99)
			h.pin(rollDouble, double)
			return h
		}

		h := setup(0, false)
		require.Equal(t, x.Ints("buff"), v6x2St(h, "d", "agility"), "준비: d 순발력 강화")
		require.LessOrEqual(t, h.hitChance("a", "d", ""), 99.0, "준비: 명중 난수 99가 빗나가게 하는 명중률")
		require.Greater(t, h.doubleChance("a", "d", ""), 0.0, "준비: 연타 난수 0이 두 타가 되는 연타율")
		sa := x.Sub("same_action")
		bs := h.blows(h.attack("a", "d"), "a", "d")
		require.Len(t, bs, sa.Int("a_blows"), "%+v", bs)
		misses := 0
		for _, b := range bs {
			if b.Miss {
				misses++
			}
		}
		assert.Equal(t, sa.Int("a_misses"), misses, "두 타 모두 빗나감")
		assert.Equal(t, sa.Ints("agility"), v6x2St(h, "d", "agility"),
			"첫 빗나감의 약화가 강화를 상쇄하고, 둘째 빗나감은 같은 행동·같은 대상이라 다시 걸지 않는다")

		ta := x.Sub("two_actions")
		h = setup(99, true)
		bs = h.blows(h.attack("a", "d"), "a", "d")
		require.Len(t, bs, 1, "%+v", bs)
		require.True(t, bs[0].Miss)
		assert.Equal(t, ta.Ints("after_a"), v6x2St(h, "d", "agility"), "a의 빗나감: 강화 상쇄")
		require.LessOrEqual(t, h.hitChance("b", "d", ""), 99.0, "준비: b도 빗나가게")
		bs = h.blows(h.attack("b", "d"), "b", "d")
		require.Len(t, bs, 1, "%+v", bs)
		require.True(t, bs[0].Miss)
		assert.Equal(t, ta.Ints("after_b"), v6x2St(h, "d", "agility"), "다른 행동(b)은 다시 건다")
	})

	t.Run("X-exposed_gap-2", func(t *testing.T) {
		x := v6Expect(t, "X-exposed_gap-2")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "archer", X: 3, Y: 6, Traits: []string{"exposed_gap", "range_shot"}})
		h.place("d", v6Unit{Side: "enemy", X: 5, Y: 6})
		h.place("d2", v6Unit{Side: "enemy", X: 5, Y: 5})
		h.buff("d", "agility")
		h.buff("d2", "agility")
		h.setMP("a", 60)
		h.sure()
		h.skill("a", "cross_shot", "a")
		h.status("a", "prep_sure_double", 1, 0)
		h.pin(rollHit, 99)
		for _, v := range []string{"d", "d2"} {
			require.LessOrEqual(t, h.hitChance("a", v, ""), 99.0, "준비: %s를 치는 타격이 빗나가게", v)
		}
		r := h.attack("a", "d")
		bl, ag := x.Sub("blows"), x.Sub("agility")
		for _, v := range []string{"d", "d2"} {
			bs := h.blows(r, "a", v)
			require.Len(t, bs, bl.Int(v), "%s: %+v", v, bs)
			for i, b := range bs {
				assert.True(t, b.Miss, "%s %d번째 타 빗나감", v, i+1)
			}
			assert.Equal(t, ag.Ints(v), v6x2St(h, v, "agility"), "%s: 대상마다 한 번 — 첫 빗나감이 강화를 상쇄, 둘째는 없음", v)
		}
	})
}

func TestV6X_ReprisalScope(t *testing.T) {
	strip := func(id string) func(f *v6H) {
		return func(f *v6H) {
			f.forget(id, "reprisal")
			f.unstatus(id, "reprisal")
		}
	}
	pike := func(x, y int) v6Unit {
		return v6Unit{Class: "pikeman", X: x, Y: y, Equip: []string{"fangtian_halberd"}, Traits: []string{"reprisal"}}
	}

	t.Run("X-reprisal-1", func(t *testing.T) {
		x := v6Expect(t, "X-reprisal-1")
		v6x2At100(t, x.Float("sweep_k"), x.Int("sweep_at100"))
		ks, at := x.Floats("double_ks"), x.Ints("double_at100")
		require.Len(t, at, len(ks))
		for i := range ks {
			v6x2At100(t, ks[i], at[i])
		}

		h := v6Arena(t)
		h.place("p", pike(5, 6))
		h.place("d1", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.setHP("d1", 1)
		h.place("d3", v6Unit{Side: "enemy", X: 5, Y: 7})
		h.setHP("d3", 1500)
		h.sure()
		h.status("p", "reprisal", x.Int("stacks"), 0)
		B := h.baseWithout("p", "d3", "", strip("p"))
		r := h.attack("p", "d1")
		require.NotEmpty(t, h.events(r, "retreat"), "준비: d1 격퇴")
		v6x2Ks(t, h.blows(r, "p", "d3"), B, []float64{x.Float("sweep_k")})
		assert.Equal(t, x.Int("after_action"), v6x2Stacks(h, "p"), "행동이 끝나면 0")

		w := v6Arena(t)
		w.place("p", pike(5, 6))
		w.place("d", v6x2Foe(6, 6))
		w.sure()
		w.status("p", "reprisal", x.Int("stacks"), 0)
		w.status("p", "prep_sure_double", 1, 0)
		Bw := w.baseWithout("p", "d", "", strip("p"))
		v6x2Ks(t, w.blows(w.attack("p", "d"), "p", "d"), Bw, ks)
	})

	t.Run("X-reprisal-2", func(t *testing.T) {
		x := v6Expect(t, "X-reprisal-2")
		v6x2At100(t, x.Float("counter_k"), x.Int("counter_at100"))
		v6x2At100(t, x.Float("sweep_k"), x.Int("sweep_at100"))
		h := v6Arena(t)
		h.place("p", pike(5, 6))
		h.place("e", v6x2Foe(4, 6))
		h.place("d1", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.setHP("d1", 1)
		h.place("d3", v6Unit{Side: "enemy", Class: "archer", X: 5, Y: 7}) // 궁병: 인접 요극에 반격하지 못한다
		h.setHP("d3", 1500)
		h.sure()
		h.endSide()
		h.status("p", "reprisal", x.Int("stacks_set"), 0)
		Be := h.baseWithout("p", "e", "", strip("p"))
		Bd := h.baseWithout("p", "d3", "", strip("p"))

		r := h.attack("e", "p")
		require.NotEmpty(t, h.blows(r, "e", "p"), "준비: e의 타격이 p에게 닿는다")
		v6x2Ks(t, h.blows(r, "p", "e"), Be, []float64{x.Float("counter_k")})
		r = h.attack("d1", "p")
		require.NotEmpty(t, h.events(r, "retreat"), "준비: p의 반격으로 d1 격퇴")
		v6x2Ks(t, h.blows(r, "p", "d3"), Bd, []float64{x.Float("sweep_k")})
		require.Empty(t, h.blows(r, "d3", "p"), "준비: 요극 대상은 반격하지 않는다")
		assert.Equal(t, x.Int("stacks_after"), v6x2Stacks(h, "p"), "피격 두 번 쌓이고 반격·요극은 쓰지도 소모하지도 않는다")
	})

	t.Run("X-reprisal-3", func(t *testing.T) {
		x := v6Expect(t, "X-reprisal-3")
		v6x2At100(t, x.Float("assist_k"), x.Int("assist_at100"))
		v6x2At100(t, x.Float("guard_k"), x.Int("guard_at100"))

		h := v6Arena(t)
		h.place("w", v6Unit{X: 5, Y: 6})
		h.place("g", v6Unit{X: 6, Y: 5, Traits: []string{"assist", "reprisal"}})
		h.place("d", v6x2Foe(6, 6))
		h.sure()
		h.status("g", "reprisal", x.Int("stacks"), 0)
		Bg := h.baseWithout("g", "d", "", strip("g"))
		r := h.attack("w", "d")
		v6x2Ks(t, h.blows(r, "g", "d"), Bg, []float64{x.Float("assist_k")})
		assert.Equal(t, x.Int("g_after"), v6x2Stacks(h, "g"), "협동은 보복을 쓰지도 소모하지도 않는다")

		q := v6Arena(t)
		q.place("y", v6Unit{X: 5, Y: 6})
		q.place("q", v6Unit{X: 6, Y: 5, Traits: []string{"bodyguard", "reprisal"}})
		q.place("e", v6x2Foe(6, 6))
		q.sure()
		q.endSide()
		q.status("q", "reprisal", x.Int("stacks"), 0)
		Bq := q.baseWithout("q", "e", "", strip("q"))
		r = q.attack("e", "y")
		v6x2Ks(t, q.blows(r, "q", "e"), Bq, []float64{x.Float("guard_k")})
		assert.Equal(t, x.Int("q_after"), v6x2Stacks(q, "q"), "호위는 보복을 쓰지도 소모하지도 않는다")
	})
}
