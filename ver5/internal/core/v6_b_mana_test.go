
package core

// 영역 B(강화·회복·병법치) 테스트 1/3: 병법치 비례 능력치(공격전술·방어전술·기동전술·지휘전술·책략전술), 군략, 격파, 투지,
// 강론, 지구전, 백출, 박학. 기대값은 testdata/v6/expected-B.json, 사례 표는 docs/ver6/tests-B.md.
// 영역 B의 도우미(v6b…)는 이 파일에 있다. 실행:
//   go test -tags v6b ./internal/core -run 'TestV6B_' -v

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- 영역 B 도우미 ---

// v6bSt is a unit's status as [turns, value]; [0, 0] when it has none.
func v6bSt(h *v6H, id, name string) []int {
	h.t.Helper()
	st := h.statusOf(id, name)
	return []int{st.Turns, st.Value}
}

// v6bLanded are a's blows at d in r, each of them landed (the hit roll is pinned to land).
func v6bLanded(t *testing.T, h *v6H, r Result, a, d string) []v6Blow {
	t.Helper()
	bs := h.blows(r, a, d)
	for _, b := range bs {
		require.True(t, b.Hit, "a pinned hit landed: %+v", b)
	}
	return bs
}

// v6bScaled is a battle stat of base b under coefficient k (rules-traits.md 0.8절): max(1, floor(b × k)).
func v6bScaled(b int, k float64) int { return max(1, v6Floor(float64(b), k)) }

// v6bControl is the unit's battle stats on a fork that strip changed: the control of tests-guide 6.1절.
func v6bControl(h *v6H, id string, strip func(f *v6H)) Stats {
	h.t.Helper()
	f := h.fork()
	if strip != nil {
		strip(f)
	}
	return f.stats(id)
}

// v6bNatural is the natural share of a critical or double chance from two battle stats (0.6절):
// clamp(base + per × (r − 1), 0, cap), curve = [base, per, cap] as the case gives it.
func v6bNatural(curve []float64, mine, theirs int) float64 {
	r := float64(max(1, mine)) / float64(max(1, theirs))
	return math.Max(0, math.Min(curve[2], curve[0]+curve[1]*(r-1)))
}

// v6bStock puts n of an item in the party's stock: a player unit uses the party's items.
func v6bStock(h *v6H, item string, n int) {
	if h.e.state.Inventory == nil {
		h.e.state.Inventory = map[string]int{}
	}
	h.e.state.Inventory[item] = n
}

// v6bItem has a use an item on v.
func v6bItem(h *v6H, a, v, item string) Result {
	h.t.Helper()
	return h.do(Command{Kind: "item", Actor: a, Target: v, Item: item})
}

// v6bDealt is the damage the blows of actor at target in r dealt in all.
func v6bDealt(h *v6H, r Result, actor, target string) int {
	n := 0
	for _, b := range h.blows(r, actor, target) {
		n += b.Damage
	}
	return n
}

// v6bGuard is a 친위대 of 통솔 120 (최대 병법치 184) at (5,6) holding traits.
func v6bGuard(traits ...string) v6Unit {
	return v6Unit{Class: "royal_guard", Stats: [6]int{120, 50, 50, 50, 50, 50}, X: 5, Y: 6, Traits: traits}
}

// v6bGuanYu is 관우 of 기획서 §5: a 친위대 of 100/98/79/65/85/92 (최대 병법치 104) at (5,6).
func v6bGuanYu(traits ...string) v6Unit {
	return v6Unit{Class: "royal_guard", Stats: [6]int{100, 98, 79, 65, 85, 92}, X: 5, Y: 6, Traits: traits}
}

// v6bFoe is a sturdy enemy 경보병 (매력 120) at (x, y).
func v6bFoe(x, y int, traits ...string) v6Unit {
	return v6Unit{Side: "enemy", Stats: [6]int{50, 50, 50, 50, 50, 120}, X: x, Y: y, Traits: traits}
}

// --- 병법치 비례 능력치 ---

func TestV6B_MPStats(t *testing.T) {
	stripAttack := func(f *v6H) { f.forget("a", "mp_attack") }

	t.Run("B-mp_attack-1", func(t *testing.T) {
		x := v6Expect(t, "B-mp_attack-1")
		h := v6Arena(t)
		h.place("a", v6bGuard("mp_attack"))
		h.place("d", v6bFoe(6, 6))
		h.sure()
		a0 := v6bControl(h, "a", stripAttack).Attack
		per := x.Float("per_mp")
		for i, mp := range x.Ints("mp") {
			k := 1 + per*float64(mp)
			assert.Equal(t, x.Ints("at100")[i], v6Floor(100, k), "표 병법치 %d", mp)
			assert.Equal(t, x.Ints("pct")[i], v6Floor(100, k)-100, "표 병법치 %d", mp)
			h.setMP("a", mp)
			assert.Equal(t, v6bScaled(a0, k), h.stats("a").Attack, "병법치 %d", mp)
		}
		mp := x.Int("attack_mp")
		h.setMP("a", mp)
		B := h.baseWithout("a", "d", "", stripAttack)
		a1 := v6bScaled(a0, 1+per*float64(mp))
		bs := v6bLanded(t, h, h.attack("a", "d"), "a", "d")
		require.Len(t, bs, x.Int("strikes"))
		assert.Equal(t, v6Floor(B+float64(a1-a0), 1), bs[0].Damage, "평지: 피해 = B + (A' − A0)")
	})

	t.Run("B-mp_attack-2", func(t *testing.T) {
		x := v6Expect(t, "B-mp_attack-2")
		per := x.Float("per_mp")
		h := v6Arena(t)
		h.place("a", v6bGuard("mp_attack"))
		a0 := v6bControl(h, "a", stripAttack).Attack
		for _, name := range []string{"zero", "over"} {
			v := x.Sub(name)
			require.Equal(t, v.Int("max_mp"), h.stats("a").MaxMP, name)
			k := 1 + per*float64(v.Int("p"))
			assert.InDelta(t, v.Float("k"), k, 1e-9, name)
			assert.Equal(t, v.Int("at100"), v6Floor(100, k), name)
			h.setMP("a", v.Int("mp"))
			assert.Equal(t, v6bScaled(a0, k), h.stats("a").Attack, "%s: 최대치 초과분은 무시", name)
		}
		v := x.Sub("cost_first")
		c := v6Arena(t)
		c.place("a", v6bGuard("mp_attack", "sweep_art"))
		c.place("d", v6bFoe(6, 6))
		c.sure()
		c.setMP("a", v.Int("mp"))
		B := c.baseWithout("a", "d", "sweep", stripAttack)
		ca0 := v6bControl(c, "a", stripAttack).Attack
		p := v.Int("mp") - v.Int("cost")
		require.Equal(t, v.Int("p"), p)
		k := 1 + per*float64(p)
		assert.InDelta(t, v.Float("k"), k, 1e-9)
		assert.Equal(t, v.Int("at100"), v6Floor(100, k))
		r := c.skill("a", "sweep", "d")
		assert.Equal(t, p, c.unit("a").MP, "무쌍 비용을 낸 뒤 병법치")
		bs := v6bLanded(t, c, r, "a", "d")
		require.NotEmpty(t, bs)
		assert.Equal(t, v6Floor(B+float64(v6bScaled(ca0, k)-ca0), 1), bs[0].Damage, "P = 병법치 − 비용으로 타격")
	})

	t.Run("B-mp_attack-3", func(t *testing.T) {
		x := v6Expect(t, "B-mp_attack-3")
		h := v6Arena(t)
		a := v6bGuard("mp_attack")
		a.Deputy = &v6Unit{Stats: [6]int{10, 10, 10, 10, 10, 10}, Traits: []string{"mp_attack", "mp_defense"}}
		h.place("a", a)
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: []string{"spell_lower_attack"}})
		h.sure()
		h.endSide()
		h.attack("E", "a")
		h.endSide()
		require.Equal(t, "ally", h.e.state.Turn)
		assert.Equal(t, x.Ints("attack_before"), v6bSt(h, "a", "attack"), "E의 공격력 저하")
		h.setMP("a", x.Int("mp"))
		base := v6bControl(h, "a", func(f *v6H) {
			f.clearStatus("a")
			f.forget("a", "mp_attack")
			f.forget("a_dep", "mp_attack", "mp_defense")
		})
		at100 := x.Sub("at100")
		assert.Equal(t, at100.Int("attack"), v6Floor(100, x.Float("attack_k")))
		assert.Equal(t, at100.Int("defense"), v6Floor(100, x.Float("defense_k")))
		st := h.stats("a")
		assert.Equal(t, v6bScaled(base.Attack, x.Float("attack_k")), st.Attack, "1 + 공격전술 한 번 − 약화, 합산")
		assert.Equal(t, v6bScaled(base.Defense, x.Float("defense_k")), st.Defense, "부관의 방어전술")
	})

	// scholar is a 서생 of 통솔 100 (최대 병법치 108) at (5,6).
	scholar := func(traits ...string) v6Unit {
		return v6Unit{Class: "scholar", Stats: [6]int{100, 50, 50, 50, 50, 50}, X: 5, Y: 6, Traits: traits}
	}

	t.Run("B-mp_defense-1", func(t *testing.T) {
		x := v6Expect(t, "B-mp_defense-1")
		h := v6Arena(t)
		h.place("a", scholar("mp_defense"))
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.sure()
		h.setMP("a", x.Int("mp"))
		strip := func(f *v6H) { f.forget("a", "mp_defense") }
		d0 := v6bControl(h, "a", strip).Defense
		k := x.Float("k")
		assert.Equal(t, x.Int("at100"), v6Floor(100, k))
		d1 := v6bScaled(d0, k)
		assert.Equal(t, d1, h.stats("a").Defense)
		h.endSide()
		B := h.baseWithout("E", "a", "", strip)
		require.Greater(t, B-float64(d1-d0), 1.0, "the shifted base stays above 1")
		bs := v6bLanded(t, h, h.attack("E", "a"), "E", "a")
		require.Len(t, bs, x.Int("strikes"))
		assert.Equal(t, v6Floor(B-float64(d1-d0), 1), bs[0].Damage, "평지: 피해 = B − (D' − D0)")
	})

	t.Run("B-mp_defense-2", func(t *testing.T) {
		x := v6Expect(t, "B-mp_defense-2")
		per := x.Float("per_mp")
		for _, name := range []string{"zero", "over", "kerchief"} {
			v := x.Sub(name)
			h := v6Arena(t)
			u := scholar("mp_defense")
			if name == "kerchief" {
				u.Equip = []string{"zhuge_kerchief"}
			}
			h.place("a", u)
			require.Equal(t, v.Int("max_mp"), h.stats("a").MaxMP, name)
			d0 := v6bControl(h, "a", func(f *v6H) { f.forget("a", "mp_defense") }).Defense
			k := 1 + per*float64(v.Int("p"))
			assert.InDelta(t, v.Float("k"), k, 1e-9, name)
			assert.Equal(t, v.Int("at100"), v6Floor(100, k), name)
			h.setMP("a", v.Int("mp"))
			assert.Equal(t, v6bScaled(d0, k), h.stats("a").Defense, name)
		}
	})

	t.Run("B-mp_defense-3", func(t *testing.T) {
		x := v6Expect(t, "B-mp_defense-3")
		h := v6Arena(t)
		h.place("H", v6Unit{Class: "scholar", Stats: [6]int{100, 50, 50, 50, 50, 50}, X: 5, Y: 6, Traits: []string{"mp_defense", "brace_prep"}})
		h.place("E", v6Unit{Side: "enemy", Class: "archer", Stats: [6]int{50, 50, 50, 100, 50, 50}, X: 7, Y: 6, Traits: []string{"spell_lower_defense", "status_double"}})
		h.sure()
		h.pin(rollDouble, 0)
		h.setMP("H", x.Int("mp"))
		h.skill("H", "brace", "H")
		require.Equal(t, x.Int("mp_after_brace"), h.unit("H").MP)
		h.endSide()
		require.Equal(t, "enemy", h.e.state.Turn)
		strip := func(f *v6H) { f.unstatus("H", "defense"); f.forget("H", "mp_defense") }
		d0 := v6bControl(h, "H", strip).Defense
		B := h.baseWithout("E", "H", "", strip)
		first := v6bScaled(d0, x.Float("first_def_k"))
		second := v6bScaled(d0, x.Float("second_def_k"))
		bs := v6bLanded(t, h, h.attack("E", "H"), "E", "H")
		require.Len(t, bs, 2)
		assert.Equal(t, v6Floor(B-float64(first-d0), x.Float("first_k")), bs[0].Damage, "강화·방어전술이 함께 든 첫 타")
		assert.Equal(t, v6Floor(B-float64(second-d0), x.Float("second_k")), bs[1].Damage, "강화가 상쇄된 뒤 방어전술만 남은 둘째 타")
		assert.Equal(t, x.Ints("defense_after"), v6bSt(h, "H", "defense"))
		assert.Equal(t, x.Ints("mind_after"), v6bSt(h, "H", "mind"))
		assert.Equal(t, v6bScaled(d0, x.Float("final_def_k")), h.stats("H").Defense)
	})

	stripAgility := func(f *v6H) { f.forget("a", "mp_agility") }

	t.Run("B-mp_agility-1", func(t *testing.T) {
		x := v6Expect(t, "B-mp_agility-1")
		h := v6Arena(t)
		h.place("a", v6bGuard("mp_agility"))
		d := v6bGuard()
		d.Side, d.X = "enemy", 6
		h.place("d", d)
		ag0 := v6bControl(h, "a", stripAgility).Agility
		agd := h.stats("d").Agility
		for i, mp := range x.Ints("mp") {
			k := x.Floats("k")[i]
			assert.InDelta(t, 1+x.Float("per_mp")*float64(mp), k, 1e-9)
			assert.Equal(t, x.Ints("at100")[i], v6Floor(100, k))
			h.setMP("a", mp)
			ag := v6bScaled(ag0, k)
			assert.Equal(t, ag, h.stats("a").Agility, "병법치 %d", mp)
			assert.InDelta(t, v6bNatural(x.Floats("curve"), ag, agd), h.doubleChance("a", "d", ""), 1e-9, "순발력이 오른 만큼 자연분")
		}
	})

	t.Run("B-mp_agility-2", func(t *testing.T) {
		x := v6Expect(t, "B-mp_agility-2")
		for _, name := range []string{"p120", "over"} {
			v := x.Sub(name)
			h := v6Arena(t)
			h.place("a", v6Unit{Class: "royal_guard", Level: 30, Stats: [6]int{120, 50, 50, 120, 50, 50}, X: 5, Y: 6, Traits: []string{"mp_agility"}})
			h.place("d", v6Unit{Side: "enemy", Stats: [6]int{50, 50, 50, 10, 50, 50}, X: 6, Y: 6})
			require.Equal(t, v.Int("max_mp"), h.stats("a").MaxMP)
			ag0 := v6bControl(h, "a", stripAgility).Agility
			nat := h.fork()
			nat.forget("a", "mp_agility")
			assert.InDelta(t, x.Float("natural"), nat.doubleChance("a", "d", ""), 1e-9, "자연분 상한")
			k := 1 + x.Float("per_mp")*float64(v.Int("p"))
			assert.InDelta(t, v.Float("k"), k, 1e-9)
			assert.Equal(t, v.Int("at100"), v6Floor(100, k))
			h.setMP("a", v.Int("mp"))
			assert.Equal(t, v6bScaled(ag0, k), h.stats("a").Agility, name)
			assert.InDelta(t, x.Float("chance"), h.doubleChance("a", "d", ""), 1e-9, "%s: 기동전술은 자연분 안에서, 70%% 상한", name)
		}
	})

	t.Run("B-mp_agility-3", func(t *testing.T) {
		x := v6Expect(t, "B-mp_agility-3")
		h := v6Arena(t)
		h.place("a", v6bGuard("mp_agility", "double_power"))
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: []string{"spell_lower_agility"}})
		h.sure()
		h.endSide()
		h.attack("E", "a")
		h.endSide()
		assert.Equal(t, x.Ints("agility_before"), v6bSt(h, "a", "agility"))
		h.setMP("a", x.Int("mp"))
		ag0 := v6bControl(h, "a", func(f *v6H) { f.clearStatus("a"); f.forget("a", "mp_agility", "double_power") }).Agility
		assert.Equal(t, x.Int("at100"), v6Floor(100, x.Float("k")))
		ag := v6bScaled(ag0, x.Float("k"))
		assert.Equal(t, ag, h.stats("a").Agility, "1 + 기동전술 − 약화, 합산")
		want := v6bNatural(x.Floats("curve"), ag, h.stats("E").Agility) + x.Float("bonus")
		assert.InDelta(t, want, h.doubleChance("a", "E", ""), 1e-9, "자연분 + 연속공격지원 20")
	})

	stripMorale := func(f *v6H) { f.forget("a", "mp_morale") }

	t.Run("B-mp_morale-1", func(t *testing.T) {
		x := v6Expect(t, "B-mp_morale-1")
		h := v6Arena(t)
		h.place("a", v6bGuard("mp_morale"))
		d := v6bGuard()
		d.Side, d.X = "enemy", 6
		h.place("d", d)
		mo0 := v6bControl(h, "a", stripMorale).Morale
		mod := h.stats("d").Morale
		for i, mp := range x.Ints("mp") {
			k := x.Floats("k")[i]
			assert.InDelta(t, 1+x.Float("per_mp")*float64(mp), k, 1e-9)
			assert.Equal(t, x.Ints("at100")[i], v6Floor(100, k))
			h.setMP("a", mp)
			mo := v6bScaled(mo0, k)
			assert.Equal(t, mo, h.stats("a").Morale, "병법치 %d", mp)
			assert.InDelta(t, v6bNatural(x.Floats("curve"), mo, mod), h.critChance("a", "d", ""), 1e-9, "사기가 오른 만큼 자연분")
		}
	})

	t.Run("B-mp_morale-2", func(t *testing.T) {
		x := v6Expect(t, "B-mp_morale-2")
		k := 1 + x.Float("per_mp")*float64(x.Int("mp")-x.Int("cost"))
		require.Equal(t, x.Int("p"), x.Int("mp")-x.Int("cost"))
		assert.InDelta(t, x.Float("k"), k, 1e-9)
		assert.Equal(t, x.Int("at100"), v6Floor(100, k))
		setup := func() *v6H {
			h := v6Arena(t)
			h.place("a", v6bGuard("mp_morale", "sweep_art"))
			h.place("d", v6bFoe(6, 6))
			h.sure()
			h.setMP("a", x.Int("mp"))
			return h
		}
		h := setup()
		mo0 := v6bControl(h, "a", stripMorale).Morale
		mod := h.stats("d").Morale
		after := v6bNatural(x.Floats("curve"), v6bScaled(mo0, k), mod)
		before := v6bNatural(x.Floats("curve"), v6bScaled(mo0, 1+x.Float("per_mp")*float64(x.Int("mp"))), mod)
		ceil := int(math.Ceil(after))
		require.Less(t, float64(ceil), before, "the pins tell the paid MP from the MP before paying")
		for pin, want := range map[int]bool{ceil: x.Bool("crit_at_ceil"), ceil - 1: x.Bool("crit_below")} {
			h := setup()
			h.pin(rollCrit, pin)
			bs := v6bLanded(t, h, h.skill("a", "sweep", "d"), "a", "d")
			require.NotEmpty(t, bs)
			assert.Equal(t, want, bs[0].Crit, "치명 난수 %d: 비용을 낸 뒤 병법치의 치명률 %.2f", pin, after)
		}
	})

	t.Run("B-mp_morale-3", func(t *testing.T) {
		x := v6Expect(t, "B-mp_morale-3")
		h := v6Arena(t)
		h.place("a", v6bGuard("mp_morale", "crit_boost"))
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: []string{"spell_lower_morale"}})
		h.sure()
		h.endSide()
		h.attack("E", "a")
		h.endSide()
		assert.Equal(t, x.Ints("morale_before"), v6bSt(h, "a", "morale"))
		h.setMP("a", x.Int("mp"))
		mo0 := v6bControl(h, "a", func(f *v6H) { f.clearStatus("a"); f.forget("a", "mp_morale", "crit_boost") }).Morale
		assert.Equal(t, x.Int("at100"), v6Floor(100, x.Float("k")))
		mo := v6bScaled(mo0, x.Float("k"))
		assert.Equal(t, mo, h.stats("a").Morale, "1 + 지휘전술 − 약화, 합산")
		want := v6bNatural(x.Floats("curve"), mo, h.stats("E").Morale) + x.Float("bonus")
		assert.InDelta(t, want, h.critChance("a", "E", ""), 1e-9, "자연분 + 치명타지원 20")
	})

	t.Run("B-mp_mind-1", func(t *testing.T) {
		x := v6Expect(t, "B-mp_mind-1")
		h := v6Arena(t)
		h.place("c", v6Unit{Class: "scholar", X: 5, Y: 6, Traits: []string{"mp_mind"}})
		mi0 := v6bControl(h, "c", func(f *v6H) { f.forget("c", "mp_mind") }).Mind
		for i, mp := range x.Ints("mp") {
			k := x.Floats("k")[i]
			assert.InDelta(t, 1+x.Float("per_mp")*float64(mp), k, 1e-9)
			assert.Equal(t, x.Ints("at100")[i], v6Floor(100, k))
			h.setMP("c", mp)
			assert.Equal(t, v6bScaled(mi0, k), h.stats("c").Mind, "병법치 %d", mp)
		}
	})

	t.Run("B-mp_mind-2", func(t *testing.T) {
		x := v6Expect(t, "B-mp_mind-2")
		h := v6Arena(t)
		h.place("c", v6Unit{Class: "scholar", X: 5, Y: 6, Traits: []string{"relief", "mp_mind"}})
		h.place("T", v6Unit{X: 6, Y: 6})
		h.sure()
		h.setHP("T", 200)
		h.setMP("c", x.Int("mp"))
		mi0 := v6bControl(h, "c", func(f *v6H) { f.forget("c", "mp_mind") }).Mind
		p := x.Int("mp") - x.Int("cost")
		require.Equal(t, x.Int("p"), p)
		k := 1 + x.Float("per_mp")*float64(p)
		assert.InDelta(t, x.Float("k"), k, 1e-9)
		assert.Equal(t, x.Int("at100"), v6Floor(100, k))
		hf := x.Sub("heal")
		heal := func(mind int) int {
			return int((hf.Float("level")*hf.Float("level_scale") + float64(mind)*hf.Float("mind_share")) * hf.Float("coeff"))
		}
		want := heal(v6bScaled(mi0, k))
		require.NotEqual(t, heal(v6bScaled(mi0, 1+x.Float("per_mp")*float64(x.Int("mp")))), want, "paying first must show")
		r := h.skill("c", "minor_supply", "T")
		assert.Equal(t, p, h.unit("c").MP)
		assert.Equal(t, []int{want}, h.heals(r, "T"), "소보급 = (레벨 × 9 + 정신력 × 0.5) × 1.5, 정신력은 비용을 낸 뒤 병법치로")
	})

	t.Run("B-mp_mind-3", func(t *testing.T) {
		x := v6Expect(t, "B-mp_mind-3")
		h := v6Arena(t)
		h.place("c", v6Unit{Class: "scholar", X: 5, Y: 6, Traits: []string{"mp_mind", "focus"}})
		h.place("E", v6Unit{Side: "enemy", Class: "archer", X: 7, Y: 6, Traits: []string{"spell_lower_mind"}})
		h.sure()
		h.setMP("c", x.Int("mp"))
		h.skill("c", "focus", "c")
		require.Equal(t, x.Int("mp")-x.Int("cost"), h.unit("c").MP)
		mi0 := v6bControl(h, "c", func(f *v6H) { f.clearStatus("c"); f.forget("c", "mp_mind") }).Mind
		at100 := x.Ints("at100")
		assert.Equal(t, at100[0], v6Floor(100, x.Float("buffed_k")))
		assert.Equal(t, at100[1], v6Floor(100, x.Float("after_k")))
		assert.Equal(t, v6bScaled(mi0, x.Float("buffed_k")), h.stats("c").Mind, "1 + 0.1 + 강화 0.2")
		h.endSide()
		v6bLanded(t, h, h.attack("E", "c"), "E", "c")
		assert.Equal(t, x.Ints("mind_after"), v6bSt(h, "c", "mind"), "정신력 강화와 약화가 상쇄")
		assert.Equal(t, x.Ints("morale_after"), v6bSt(h, "c", "morale"))
		assert.Equal(t, v6bScaled(mi0, x.Float("after_k")), h.stats("c").Mind, "책략전술은 상쇄되지 않는다")
	})
}

// --- 군략 ---

func TestV6B_Foresight(t *testing.T) {
	t.Run("B-foresight-1", func(t *testing.T) {
		x := v6Expect(t, "B-foresight-1")
		assert.Equal(t, x.Int("at49"), v6Floor(49, x.Float("ratio")))
		assert.Equal(t, x.Int("at104"), v6Floor(104, x.Float("ratio")))
		h := v6Arena(t)
		h.place("u", v6Unit{X: 5, Y: 6, Traits: []string{"foresight"}})
		assert.Equal(t, v6Floor(float64(v6bMaxMP(h, "u")), x.Float("ratio")), h.unit("u").MP, "최대 병법치의 50%로 시작")
	})

	t.Run("B-foresight-2", func(t *testing.T) {
		x := v6Expect(t, "B-foresight-2")
		for name, traits := range map[string][]string{"stage1": {"foresight"}, "stage2": {"foresight", "foresight_2"}} {
			v := x.Sub(name)
			h := v6Arena(t)
			h.place("u", v6bGuard(traits...))
			start := v6Floor(float64(v6bMaxMP(h, "u")), x.Float("ratio"))
			require.Equal(t, start, h.unit("u").MP, "%s: 시작 병법치", name)
			rec0 := v6bControl(h, "u", func(f *v6H) { f.forget("u", traits...) }).Recovery
			assert.Equal(t, rec0+v.Int("plus"), h.stats("u").Recovery, name)
			h.nextOwnTurn()
			assert.Equal(t, start+rec0+v.Int("plus"), h.unit("u").MP, "%s: 차례 시작 회복", name)
		}
	})

	t.Run("B-foresight-3", func(t *testing.T) {
		x := v6Expect(t, "B-foresight-3")
		h := v6Arena(t)
		g := v6bGuanYu("mp_attack")
		g.Deputy = &v6Unit{Stats: [6]int{10, 10, 100, 10, 10, 95}, Traits: []string{"foresight_2"}}
		h.place("g", g)
		require.Equal(t, x.Int("max_mp"), v6bMaxMP(h, "g"))
		alone := h.fork()
		alone.char("g").Deputy = ""
		assert.Equal(t, x.Int("recovery_alone"), alone.stats("g").Recovery, "관우 단독")
		assert.Equal(t, x.Int("recovery_deputy"), v6bControl(h, "g", func(f *v6H) { f.forget("g_dep", "foresight_2") }).Recovery, "제갈량 부관(지력 98.53)")
		assert.Equal(t, x.Int("recovery"), h.stats("g").Recovery, "부관의 군략 2단계 +10")
		a0 := v6bControl(h, "g", func(f *v6H) { f.forget("g", "mp_attack") }).Attack
		for i, mp := range x.Ints("mp") {
			if i > 0 {
				h.nextOwnTurn()
			}
			k := x.Floats("attack_k")[i]
			assert.Equal(t, x.Ints("at100")[i], v6Floor(100, k))
			assert.Equal(t, mp, h.unit("g").MP, "차례 %d의 병법치", i+1)
			assert.Equal(t, v6bScaled(a0, k), h.stats("g").Attack, "차례 %d의 공격전술", i+1)
		}
	})

	t.Run("B-foresight-4", func(t *testing.T) {
		x := v6Expect(t, "B-foresight-4")
		h := v6Arena(t)
		u := v6bGuard("foresight_2")
		u.Equip = []string{"mengde_book"}
		h.place("u", u)
		twice := v6bGuard("foresight_2")
		twice.X, twice.Y = 5, 9
		twice.Equip = []string{"mengde_book"}
		twice.Deputy = &v6Unit{Stats: [6]int{10, 10, 10, 10, 10, 10}, Traits: []string{"foresight_2"}}
		h.place("w", twice)
		z := v6bGuard()
		z.X, z.Y = 12, 9
		h.place("z", z)
		rec0 := h.stats("z").Recovery
		assert.Equal(t, rec0+x.Int("plus"), h.stats("u").Recovery, "군략 +10과 신서 +10은 서로 다른 특성: 합산")
		v := x.Sub("twice")
		assert.Equal(t, rec0+v.Int("plus"), h.stats("w").Recovery, "주장·부관의 군략은 같은 특성: 한 번")
		assert.Equal(t, v6Floor(float64(v6bMaxMP(h, "w")), v.Float("start_ratio")), h.unit("w").MP, "시작 병법치도 한 번")
	})
}

// v6bMaxMP is the unit's maximum spell points now.
func v6bMaxMP(h *v6H, id string) int { h.t.Helper(); return h.stats(id).MaxMP }

// --- 격파 ---

func TestV6B_Crush(t *testing.T) {
	t.Run("B-crush-1", func(t *testing.T) {
		x := v6Expect(t, "B-crush-1")
		assert.Equal(t, x.Int("at49"), v6Floor(49, x.Float("ratio")))
		assert.Equal(t, x.Int("at104"), v6Floor(104, x.Float("ratio")))
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"crush"}})
		h.place("d", v6bFoe(6, 6))
		h.sure()
		h.setHP("d", 1)
		h.attack("a", "d")
		require.Equal(t, 0, h.unit("d").HP, "격퇴")
		assert.Equal(t, v6Floor(float64(v6bMaxMP(h, "a")), x.Float("ratio")), h.unit("a").MP)
	})

	t.Run("B-crush-2", func(t *testing.T) {
		x := v6Expect(t, "B-crush-2")
		t.Run("cap", func(t *testing.T) {
			h := v6Arena(t)
			h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"crush"}})
			h.place("d", v6bFoe(6, 6))
			h.sure()
			full := v6bMaxMP(h, "a")
			h.setMP("a", full-x.Sub("cap").Int("below"))
			h.setHP("d", 1)
			h.attack("a", "d")
			assert.Equal(t, full, h.unit("a").MP, "최대 병법치까지")
		})
		t.Run("counter", func(t *testing.T) {
			h := v6Arena(t)
			h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"crush"}})
			h.place("E", v6Unit{Side: "enemy", X: 6, Y: 6})
			h.sure()
			h.setHP("E", 1)
			h.endSide()
			h.attack("E", "a")
			require.Equal(t, 0, h.unit("E").HP, "a's counter fells E")
			assert.Equal(t, v6Floor(float64(v6bMaxMP(h, "a")), x.Sub("counter").Float("ratio")), h.unit("a").MP, "반격 격퇴도 격파")
		})
		t.Run("no_kill", func(t *testing.T) {
			h := v6Arena(t)
			h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"crush"}})
			h.place("d", v6bFoe(6, 6))
			h.sure()
			h.attack("a", "d")
			require.Positive(t, h.unit("d").HP)
			assert.Equal(t, x.Sub("no_kill").Int("gain"), h.unit("a").MP)
		})
	})

	t.Run("B-crush-3", func(t *testing.T) {
		x := v6Expect(t, "B-crush-3")
		for _, name := range []string{"two_hits", "low_mp", "kill"} {
			v := x.Sub(name)
			h := v6Arena(t)
			h.place("a", v6Unit{X: 5, Y: 6, Equip: []string{"brocade_bell"}})
			h.place("d", v6bFoe(6, 6))
			h.sure()
			h.setMP("d", v.Int("d_mp"))
			if name == "kill" {
				h.setHP("d", 1)
			} else {
				h.pin(rollDouble, 0)
			}
			r := h.attack("a", "d")
			if name == "kill" {
				require.Equal(t, 0, h.unit("d").HP)
				assert.Equal(t, v.Int("steal")+v6Floor(float64(v6bMaxMP(h, "a")), v.Float("ratio")), h.unit("a").MP, "흡수 5 뒤 격퇴 회복 20%")
				continue
			}
			require.Len(t, v6bLanded(t, h, r, "a", "d"), 2, name)
			assert.Equal(t, v.Int("gain"), h.unit("a").MP, "%s: 명중마다 최대 %d 흡수", name, x.Int("steal"))
			assert.Equal(t, v.Int("left"), h.unit("d").MP, name)
		}
	})

	t.Run("B-crush-4", func(t *testing.T) {
		x := v6Expect(t, "B-crush-4")
		h := v6Arena(t)
		h.place("g", v6bGuanYu("crush", "mp_attack", "halberd_sweep"))
		h.place("d1", v6bFoe(6, 6))
		h.place("d2", v6bFoe(5, 7, "physical_ward"))
		h.sure()
		require.Equal(t, x.Int("max_mp"), v6bMaxMP(h, "g"))
		h.setMP("g", x.Int("mp_start"))
		h.setHP("d1", 1)
		a0 := v6bControl(h, "g", func(f *v6H) { f.forget("g", "mp_attack") }).Attack
		B := h.baseWithout("g", "d2", "", func(f *v6H) { f.forget("g", "mp_attack"); f.forget("d2", "physical_ward") })
		assert.Equal(t, x.Int("gain"), v6Floor(float64(x.Int("max_mp")), x.Float("ratio")), "floor(104 × 0.2) = 20 (20.8 아님)")
		assert.Equal(t, x.Int("at100"), v6Floor(100, x.Float("attack_k")))
		r := h.attack("g", "d1")
		require.Equal(t, 0, h.unit("d1").HP)
		assert.Equal(t, x.Int("mp_after"), h.unit("g").MP, "72 + 20")
		bs := v6bLanded(t, h, r, "g", "d2")
		require.NotEmpty(t, bs, "요극이 d2를 친다")
		a1 := v6bScaled(a0, x.Float("attack_k"))
		assert.Equal(t, v6Floor(B+float64(a1-a0), x.Float("sweep_k")), bs[0].Damage, "격파 회복분(P 92)이 요극에 반영, 요극 0.5 − 물리피해감소 0.1")
	})
}

// --- 투지 ---

func TestV6B_FightingSpirit(t *testing.T) {
	t.Run("B-fighting_spirit-1", func(t *testing.T) {
		x := v6Expect(t, "B-fighting_spirit-1")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"fighting_spirit"}})
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.sure()
		h.endSide()
		bs := v6bLanded(t, h, h.attack("E", "a"), "E", "a")
		require.Len(t, bs, 1)
		require.Positive(t, bs[0].Damage)
		assert.Equal(t, x.Int("gain"), h.unit("a").MP)
	})

	t.Run("B-fighting_spirit-2", func(t *testing.T) {
		x := v6Expect(t, "B-fighting_spirit-2")
		setup := func(t *testing.T, traits ...string) *v6H {
			h := v6Arena(t)
			h.place("a", v6Unit{X: 5, Y: 6, Traits: append([]string{"fighting_spirit"}, traits...)})
			h.place("E", v6Unit{Side: "enemy", X: 6, Y: 6})
			h.sure()
			return h
		}
		t.Run("double", func(t *testing.T) {
			v := x.Sub("double")
			h := setup(t)
			h.pin(rollDouble, 0)
			h.endSide()
			require.Len(t, v6bLanded(t, h, h.attack("E", "a"), "E", "a"), v.Int("strikes"))
			assert.Equal(t, v.Int("gain"), h.unit("a").MP, "연타 두 타는 한 번")
		})
		t.Run("miss", func(t *testing.T) {
			h := setup(t)
			h.pin(rollHit, 99)
			h.endSide()
			bs := h.blows(h.attack("E", "a"), "E", "a")
			require.Len(t, bs, 1)
			require.True(t, bs[0].Miss)
			assert.Equal(t, x.Sub("miss").Int("gain"), h.unit("a").MP)
		})
		t.Run("cap", func(t *testing.T) {
			h := setup(t)
			full := v6bMaxMP(h, "a")
			h.setMP("a", full-x.Sub("cap").Int("below"))
			h.endSide()
			h.attack("E", "a")
			assert.Equal(t, full, h.unit("a").MP)
		})
		t.Run("counter", func(t *testing.T) {
			h := setup(t)
			bs := v6bLanded(t, h, h.attack("a", "E"), "E", "a")
			require.NotEmpty(t, bs, "E strikes back")
			require.Positive(t, bs[0].Damage)
			assert.Equal(t, x.Sub("counter").Int("gain"), h.unit("a").MP, "반격도 적의 공격")
		})
		t.Run("zero_counter", func(t *testing.T) {
			v := x.Sub("zero_counter")
			h := setup(t, "physical_ward", "physical_ward_2")
			h.status("a", "physical_guard", 3, 1)
			bs := h.blows(h.attack("a", "E"), "E", "a")
			require.NotEmpty(t, bs)
			assert.Equal(t, v.Int("counter_damage"), bs[0].Damage, "반격 0.5 − 0.2 − 0.3 = 0")
			assert.Equal(t, v.Int("gain"), h.unit("a").MP, "피해 0 명중은 투지 없음")
		})
		t.Run("poison", func(t *testing.T) {
			h := setup(t)
			h.status("a", "poison", 3, 0)
			rec := h.stats("a").Recovery
			hp := h.unit("a").HP
			h.nextOwnTurn()
			require.Less(t, h.unit("a").HP, hp, "poison hurt")
			assert.Equal(t, rec+x.Sub("poison").Int("gain"), h.unit("a").MP, "독 손실은 세지 않는다")
		})
	})

	t.Run("B-fighting_spirit-3", func(t *testing.T) {
		x := v6Expect(t, "B-fighting_spirit-3")
		h := v6Arena(t)
		h.place("a", v6bGuard("fighting_spirit", "mp_attack"))
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: []string{"double_power"}})
		h.sure()
		h.pin(rollDouble, 0)
		h.setMP("a", x.Int("mp_start"))
		h.endSide()
		strip := func(f *v6H) { f.forget("a", "mp_attack", "fighting_spirit") }
		a0 := v6bControl(h, "a", strip).Attack
		Bc := h.baseWithout("a", "E", "", strip)
		require.Equal(t, x.Int("p"), x.Int("mp_start")+x.Int("gain"))
		assert.Equal(t, x.Int("at100"), v6Floor(100, x.Float("attack_k")))
		r := h.attack("E", "a")
		require.Len(t, v6bLanded(t, h, r, "E", "a"), x.Int("e_strikes"))
		assert.Equal(t, x.Int("p"), h.unit("a").MP, "두 타에 +10 한 번")
		cs := v6bLanded(t, h, r, "a", "E")
		require.NotEmpty(t, cs, "a strikes back")
		a1 := v6bScaled(a0, x.Float("attack_k"))
		assert.Equal(t, v6Floor(Bc+float64(a1-a0), x.Float("counter_k")), cs[0].Damage, "투지 회복(+10)이 반격 전에 들어와 P 50으로 반격")
	})
}

// --- 강론 ---

func TestV6B_Lecture(t *testing.T) {
	t.Run("B-lecture-1", func(t *testing.T) {
		x := v6Expect(t, "B-lecture-1")
		assert.Equal(t, x.Int("at49"), v6Floor(49, x.Float("ratio")))
		h := v6Arena(t)
		h.place("L", v6Unit{X: 5, Y: 6, Traits: []string{"lecture"}})
		h.place("N", v6Unit{X: 6, Y: 7})
		h.place("F", v6Unit{X: 9, Y: 6})
		rec := map[string]int{}
		for _, id := range []string{"L", "N", "F"} {
			rec[id] = h.stats(id).Recovery
		}
		h.nextOwnTurn()
		assert.Equal(t, rec["N"]+v6Floor(float64(v6bMaxMP(h, "N")), x.Float("ratio")), h.unit("N").MP, "대각선 인접 아군")
		assert.Equal(t, rec["F"], h.unit("F").MP, "떨어진 아군")
		assert.Equal(t, rec["L"], h.unit("L").MP, "자신 제외")
	})

	t.Run("B-lecture-2", func(t *testing.T) {
		x := v6Expect(t, "B-lecture-2")
		ratio := x.Float("ratio")
		t.Run("twice_once", func(t *testing.T) {
			h := v6Arena(t)
			h.place("L1", v6Unit{X: 5, Y: 6, Traits: []string{"lecture"}})
			h.place("L2", v6Unit{X: 7, Y: 6, Traits: []string{"lecture"}})
			h.place("N", v6Unit{X: 6, Y: 6})
			rec := h.stats("N").Recovery
			h.nextOwnTurn()
			assert.Equal(t, rec+x.Sub("twice_once").Int("times")*v6Floor(float64(v6bMaxMP(h, "N")), ratio), h.unit("N").MP, "같은 오라는 한 번")
		})
		t.Run("cap", func(t *testing.T) {
			h := v6Arena(t)
			h.place("L", v6Unit{X: 5, Y: 6, Traits: []string{"lecture"}})
			h.place("N", v6Unit{X: 6, Y: 6})
			full := v6bMaxMP(h, "N")
			h.setMP("N", full-x.Sub("cap").Int("below"))
			h.nextOwnTurn()
			assert.Equal(t, full, h.unit("N").MP)
		})
	})

	t.Run("B-lecture-3", func(t *testing.T) {
		x := v6Expect(t, "B-lecture-3")
		h := v6Arena(t)
		h.place("L", v6Unit{X: 5, Y: 6, Traits: []string{"lecture"}})
		h.place("N", v6Unit{X: 6, Y: 6, Traits: []string{"mp_attack"}})
		h.place("E", v6Unit{Side: "enemy", X: 7, Y: 6, Equip: []string{"brocade_bell"}})
		h.sure()
		h.setMP("N", x.Int("mp_start"))
		h.endSide()
		v6bLanded(t, h, h.attack("E", "N"), "E", "N")
		require.Equal(t, x.Int("mp_start")-x.Int("steal"), h.unit("N").MP, "E의 격파 2단계 흡수")
		rec := h.stats("N").Recovery
		h.endSide()
		require.Equal(t, "ally", h.e.state.Turn)
		p := x.Int("mp_start") - x.Int("steal") + rec + v6Floor(float64(v6bMaxMP(h, "N")), x.Float("ratio"))
		assert.Equal(t, p, h.unit("N").MP, "자연 회복 + 강론 10%")
		a0 := v6bControl(h, "N", func(f *v6H) { f.forget("N", "mp_attack") }).Attack
		assert.Equal(t, v6bScaled(a0, 1+x.Float("per_mp")*float64(p)), h.stats("N").Attack, "채운 병법치로 공격전술")
	})
}

// --- 지구전 ---

func TestV6B_StillRecovery(t *testing.T) {
	t.Run("B-still_recovery-1", func(t *testing.T) {
		x := v6Expect(t, "B-still_recovery-1")
		h := v6Arena(t)
		h.place("u", v6Unit{X: 5, Y: 6, Traits: []string{"still_recovery"}})
		rec := h.stats("u").Recovery
		h.nextOwnTurn()
		assert.Equal(t, int(float64(rec)*x.Float("k")), h.unit("u").MP, "움직이지 않은 차례 뒤 2배")
	})

	t.Run("B-still_recovery-2", func(t *testing.T) {
		x := v6Expect(t, "B-still_recovery-2")
		h := v6Arena(t)
		h.place("u", v6Unit{X: 5, Y: 6, Traits: []string{"still_recovery"}})
		rec := h.stats("u").Recovery
		h.move("u", 6, 6)
		h.nextOwnTurn()
		moved := int(float64(rec) * x.Sub("moved").Float("k"))
		assert.Equal(t, moved, h.unit("u").MP, "직전 차례에 이동")
		h.nextOwnTurn()
		assert.Equal(t, moved+int(float64(rec)*x.Sub("rested").Float("k")), h.unit("u").MP, "그다음 차례는 쉬었다")
	})

	t.Run("B-still_recovery-3", func(t *testing.T) {
		x := v6Expect(t, "B-still_recovery-3")
		h := v6Arena(t)
		h.ground(5, 6, "lv-")
		u := v6bGuard("still_recovery", "foresight_2")
		u.Equip = []string{"mengde_book"}
		h.place("u", u)
		z := v6bGuard()
		z.X, z.Y = 12, 9
		h.place("z", z)
		rec0 := h.stats("z").Recovery
		h.setMP("u", 0)
		h.nextOwnTurn()
		assert.Equal(t, (rec0+x.Int("plus"))*x.Int("still")*x.Int("rest_mp"), h.unit("u").MP, "(회복 + 군략 10 + 신서 10) × 지구전 2 × 마을 2")
	})
}

// --- 백출 ---

func TestV6B_HalfCost(t *testing.T) {
	paid := func(v v6X) int {
		return max(1, int(math.Round(float64(v.Int("cost"))*(1-v.Float("reduce")))))
	}

	t.Run("B-half_cost-1", func(t *testing.T) {
		x := v6Expect(t, "B-half_cost-1")
		require.Equal(t, x.Int("paid"), paid(x), "round(18 × 0.75) = round(13.5)")
		h := v6Arena(t)
		h.place("H", v6Unit{X: 5, Y: 6, Traits: []string{"brace_prep", "half_cost"}})
		h.setMP("H", 30)
		r := h.skill("H", "brace", "H")
		assert.Equal(t, 30-x.Int("paid"), h.unit("H").MP)
		costs := h.events(r, "cost")
		require.Len(t, costs, 1)
		assert.Equal(t, x.Int("paid"), costs[0].Amount)
	})

	t.Run("B-half_cost-2", func(t *testing.T) {
		x := v6Expect(t, "B-half_cost-2")
		cases := map[string]struct {
			unit         v6Unit
			skill, aimAt string
		}{
			"fan1":  {v6Unit{Class: "scholar", X: 5, Y: 6, Traits: []string{"focus"}, Equip: []string{"white_feather_fan"}}, "focus", "u"},
			"fan2":  {v6Unit{Class: "scholar", X: 5, Y: 6, Traits: []string{"focus"}, Equip: []string{"white_feather_fan_2"}}, "focus", "u"},
			"round": {v6Unit{X: 5, Y: 6, Traits: []string{"first_aid", "half_cost"}}, "first_aid", "u"},
		}
		for _, name := range []string{"fan1", "fan2", "round"} {
			v := x.Sub(name)
			c := cases[name]
			require.Equal(t, v.Int("paid"), paid(v), name)
			h := v6Arena(t)
			h.place("u", c.unit)
			h.setHP("u", h.maxHP("u")/2)
			h.setMP("u", 30)
			h.skill("u", c.skill, c.aimAt)
			assert.Equal(t, 30-v.Int("paid"), h.unit("u").MP, name)
		}
	})

	t.Run("B-half_cost-3", func(t *testing.T) {
		x := v6Expect(t, "B-half_cost-3")
		require.Equal(t, x.Int("paid"), paid(x))
		h := v6Arena(t)
		h.place("g", v6bGuard("half_cost", "mp_attack", "sweep_art"))
		h.place("d", v6bFoe(6, 6, "physical_ward"))
		h.sure()
		h.setMP("g", x.Int("mp"))
		a0 := v6bControl(h, "g", func(f *v6H) { f.forget("g", "mp_attack") }).Attack
		B := h.baseWithout("g", "d", "sweep", func(f *v6H) { f.forget("g", "mp_attack"); f.forget("d", "physical_ward") })
		p := x.Int("mp") - x.Int("paid")
		require.Equal(t, x.Int("p"), p)
		k := 1 + x.Float("per_mp")*float64(p)
		assert.InDelta(t, x.Float("attack_k"), k, 1e-9)
		assert.Equal(t, x.Int("at100"), v6Floor(100, k))
		bs := v6bLanded(t, h, h.skill("g", "sweep", "d"), "g", "d")
		require.NotEmpty(t, bs)
		assert.Equal(t, p, h.unit("g").MP)
		a1 := v6bScaled(a0, k)
		assert.Equal(t, v6Floor(B+float64(a1-a0), x.Float("ward_k")), bs[0].Damage, "백출로 줄인 비용을 낸 뒤 P 70, 물리피해감소 −0.1")
	})
}

// --- 박학 ---

func TestV6B_Erudition(t *testing.T) {
	t.Run("B-erudition-1", func(t *testing.T) {
		x := v6Expect(t, "B-erudition-1")
		assert.Equal(t, x.Int("at49"), v6Floor(49, x.Float("k")))
		h := v6Arena(t)
		h.place("u", v6Unit{X: 5, Y: 6, Traits: []string{"erudition"}})
		h.place("z", v6Unit{X: 9, Y: 9})
		assert.Equal(t, v6Floor(float64(v6bMaxMP(h, "z")), x.Float("k")), v6bMaxMP(h, "u"))
	})

	t.Run("B-erudition-2", func(t *testing.T) {
		x := v6Expect(t, "B-erudition-2")
		assert.Equal(t, x.Int("at49"), v6Floor(float64(49+x.Int("plus")), x.Float("k")))
		assert.Equal(t, x.Int("kerchief_only_at49"), 49+x.Int("plus"))
		h := v6Arena(t)
		h.place("u", v6Unit{X: 5, Y: 6, Traits: []string{"erudition"}, Equip: []string{"zhuge_kerchief"}})
		h.place("k", v6Unit{X: 5, Y: 9, Equip: []string{"zhuge_kerchief"}})
		h.place("z", v6Unit{X: 9, Y: 9})
		m0 := v6bMaxMP(h, "z")
		assert.Equal(t, m0+x.Int("plus"), v6bMaxMP(h, "k"), "윤건만")
		assert.Equal(t, v6Floor(float64(m0+x.Int("plus")), x.Float("k")), v6bMaxMP(h, "u"), "윤건을 더한 뒤 1.5배")
	})

	t.Run("B-erudition-3", func(t *testing.T) {
		x := v6Expect(t, "B-erudition-3")
		h := v6Arena(t)
		h.place("g", v6bGuanYu("erudition", "foresight", "mp_attack"))
		assert.Equal(t, x.Int("max_mp"), v6bMaxMP(h, "g"), "104 × 1.5")
		assert.Equal(t, x.Int("start_mp"), h.unit("g").MP, "156 × 0.5")
		a0 := v6bControl(h, "g", func(f *v6H) { f.forget("g", "mp_attack") }).Attack
		assert.Equal(t, x.Int("at100"), v6Floor(100, x.Float("attack_k")))
		assert.Equal(t, v6bScaled(a0, x.Float("attack_k")), h.stats("g").Attack)
	})
}
