
package core

// 영역 B 테스트 3/3: 회춘, 재기, 격려, 응급치료, 심공, 물심양면, 보급, 구휼, 전의. 회복은 병력 변화로 본다
// (도구는 item 사건, 차례 시작 회복은 recover-hp 사건을 내므로; heal 사건은 보조로만).

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// v6bHealer is a 서생 at (x, y) holding traits.
func v6bHealer(x, y int, traits ...string) v6Unit {
	return v6Unit{Class: "scholar", X: x, Y: y, Traits: traits}
}

// v6bStout is a 적병 of 매력 100 (병력이 큰 대상) at (x, y) holding traits.
func v6bStout(x, y int, traits ...string) v6Unit {
	return v6Unit{Class: "bandit", Stats: [6]int{50, 50, 50, 50, 50, 100}, X: x, Y: y, Traits: traits}
}

// v6bHealOf is what 소보급 of the case's heal formula restores for a caster of that mind:
// (레벨 + 10) × 9 + 정신력 × 0.5, × 계수 × (1 + 의술).
func v6bHealOf(f v6X, mind int, bonus float64) int {
	return int((f.Float("level")*f.Float("level_scale") + float64(mind)*f.Float("mind_share")) * f.Float("coeff") * (1 + bonus))
}

// --- 회춘 ---

func TestV6B_Rejuvenate(t *testing.T) {
	t.Run("B-rejuvenate-1", func(t *testing.T) {
		x := v6Expect(t, "B-rejuvenate-1")
		h := v6Arena(t)
		h.place("T", v6Unit{X: 5, Y: 6, Traits: []string{"rejuvenate"}})
		h.place("S", v6Unit{X: 4, Y: 6})
		v6bStock(h, "bean", 1)
		h.setHP("T", h.maxHP("T")-x.Int("lost"))
		hp := h.unit("T").HP
		v6bItem(h, "S", "T", "bean")
		assert.Equal(t, x.Int("gain"), x.Int("amount")*x.Int("k"))
		assert.Equal(t, x.Int("gain"), h.unit("T").HP-hp, "콩 800 × 2")
	})

	t.Run("B-rejuvenate-2", func(t *testing.T) {
		x := v6Expect(t, "B-rejuvenate-2")
		v := x.Sub("cap")
		h := v6Arena(t)
		h.place("T", v6Unit{X: 5, Y: 6, Traits: []string{"rejuvenate"}})
		h.place("S", v6Unit{X: 4, Y: 6})
		v6bStock(h, "bean", 1)
		h.setHP("T", h.maxHP("T")-v.Int("lost"))
		hp := h.unit("T").HP
		v6bItem(h, "S", "T", "bean")
		assert.Equal(t, v.Int("gain"), h.unit("T").HP-hp, "최대 병력까지")

		w := x.Sub("pouch")
		for _, name := range []string{"below", "above"} {
			p := v6Arena(t)
			p.place("T", v6Unit{X: 5, Y: 6, Traits: []string{"rejuvenate"}, Equip: []string{"bean_pouch"}})
			p.place("E", v6Unit{Side: "enemy", X: 6, Y: 6})
			v6bStock(p, "bean", 1)
			p.sure()
			full := p.maxHP("T")
			if name == "above" {
				p.setHP("T", full-w.Int("pre_lost"))
			}
			hp0 := p.unit("T").HP
			p.endSide()
			r := p.attack("E", "T")
			dealt := v6bDealt(p, r, "E", "T")
			mid := hp0 - dealt
			if name == "below" {
				require.Less(t, full-mid, w.Int("threshold"), "lost stays under the threshold")
				assert.Equal(t, 1, p.e.state.Inventory["bean"], "문턱은 기본량 800 그대로: 쓰지 않는다")
				assert.Equal(t, mid, p.unit("T").HP)
				continue
			}
			require.GreaterOrEqual(t, full-mid, w.Int("threshold"))
			assert.Equal(t, 0, p.e.state.Inventory["bean"])
			assert.Equal(t, mid+min(full-mid, w.Int("threshold")*w.Int("k")), p.unit("T").HP, "콩주머니 800 × 회춘 2")
		}
	})

	t.Run("B-rejuvenate-3", func(t *testing.T) {
		x := v6Expect(t, "B-rejuvenate-3")
		h := v6Arena(t)
		h.place("c", v6Unit{X: 4, Y: 6, Traits: []string{"generosity", "supply"}})
		h.place("T", v6bStout(5, 6, "rejuvenate"))
		h.place("W", v6Unit{X: 5, Y: 5})
		v6bStock(h, "bean", 1)
		h.setHP("T", x.Int("t_hp"))
		h.setHP("W", x.Int("w_hp"))
		require.GreaterOrEqual(t, h.maxHP("T")-x.Int("t_hp"), x.Int("T_gain"))
		v6bItem(h, "c", "T", "bean")
		give := float64(x.Int("amount")) * x.Float("giver_k")
		assert.Equal(t, x.Int("T_gain"), int(give)*x.Int("k"))
		assert.Equal(t, x.Int("W_gain"), int(give))
		assert.Equal(t, x.Int("T_gain"), h.unit("T").HP-x.Int("t_hp"), "주는 쪽 1.5배 뒤 받는 쪽 회춘 2배")
		assert.Equal(t, x.Int("W_gain"), h.unit("W").HP-x.Int("w_hp"), "보급 추가 대상(회춘 없음)")
	})
}

// --- 재기 ---

func TestV6B_Comeback(t *testing.T) {
	// setup is T (적병 매력 100, 재기 …) at (5,6), an ally S at (4,6) with beans in stock, and a sturdy enemy d at (6,6).
	setup := func(t *testing.T, traits ...string) *v6H {
		h := v6Arena(t)
		h.place("T", v6bStout(5, 6, traits...))
		h.place("S", v6Unit{X: 4, Y: 6})
		h.place("d", v6bFoe(6, 6))
		h.sure()
		return h
	}

	t.Run("B-comeback-1", func(t *testing.T) {
		x := v6Expect(t, "B-comeback-1")
		assert.Equal(t, x.Int("at4000"), v6Floor(100, 1+float64(x.Int("amount"))/4000))
		h := setup(t, "comeback")
		v6bStock(h, "bean", 1)
		h.setHP("T", h.maxHP("T")-x.Int("lost"))
		B := h.rawDamage("T", "d", "")
		hp := h.unit("T").HP
		v6bItem(h, "S", "T", "bean")
		require.Equal(t, x.Int("amount"), h.unit("T").HP-hp)
		bs := v6bLanded(t, h, h.attack("T", "d"), "T", "d")
		require.Len(t, bs, 1)
		assert.Equal(t, v6Floor(B, 1+float64(x.Int("amount"))/float64(h.maxHP("T"))), bs[0].Damage, "실제 회복 ÷ 최대 병력")
	})

	t.Run("B-comeback-2", func(t *testing.T) {
		x := v6Expect(t, "B-comeback-2")
		assert.Equal(t, x.Int("at100"), v6Floor(100, x.Float("first_k")))
		assert.InDelta(t, x.Float("first_k"), 1+x.Float("cap"), 1e-9)
		h := setup(t, "comeback")
		h.place("S2", v6Unit{X: 5, Y: 5})
		v6bStock(h, "rice", 2)
		B := h.rawDamage("T", "d", "")
		full := h.maxHP("T")
		for _, s := range []string{"S", "S2"} {
			h.setHP("T", 1)
			v6bItem(h, s, "T", "rice")
			require.Equal(t, full, h.unit("T").HP, "쌀 4,000이 잃은 병력을 다 채운다")
		}
		bs := v6bLanded(t, h, h.attack("T", "d"), "T", "d")
		require.NotEmpty(t, bs)
		assert.Equal(t, v6Floor(B, x.Float("first_k")), bs[0].Damage, "누적 ≈ 2.0 → 상한 1.0")
	})

	t.Run("B-comeback-3", func(t *testing.T) {
		x := v6Expect(t, "B-comeback-3")
		stash := func(h *v6H) {
			v6bStock(h, "bean", 1)
			h.setHP("T", h.maxHP("T")-x.Int("lost"))
			v6bItem(h, "S", "T", "bean")
		}
		t.Run("miss", func(t *testing.T) {
			h := setup(t, "comeback")
			B := h.rawDamage("T", "d", "")
			stash(h)
			h.pin(rollHit, 99)
			bs := h.blows(h.attack("T", "d"), "T", "d")
			require.Len(t, bs, 1)
			require.True(t, bs[0].Miss, "빗나감")
			h.pin(rollHit, 0)
			h.nextOwnTurn()
			bs = v6bLanded(t, h, h.attack("T", "d"), "T", "d")
			require.NotEmpty(t, bs)
			assert.Equal(t, v6Floor(B, x.Sub("miss").Float("next_k")), bs[0].Damage, "빗나가도 소모")
		})
		t.Run("counter", func(t *testing.T) {
			h := setup(t, "comeback")
			B := h.rawDamage("T", "d", "")
			stash(h)
			h.endSide()
			cs := v6bLanded(t, h, h.attack("d", "T"), "T", "d")
			require.NotEmpty(t, cs, "T strikes back")
			assert.Equal(t, v6Floor(B, x.Sub("counter").Float("counter_k")), cs[0].Damage, "반격은 쓰지 않는다")
			h.endSide()
			bs := v6bLanded(t, h, h.attack("T", "d"), "T", "d")
			require.NotEmpty(t, bs)
			assert.Equal(t, v6Floor(B, 1+float64(x.Int("amount"))/float64(h.maxHP("T"))), bs[0].Damage, "반격 뒤에도 남아 있다")
		})
	})

	t.Run("B-comeback-4", func(t *testing.T) {
		x := v6Expect(t, "B-comeback-4")
		assert.Equal(t, x.Int("at4000"), v6Floor(100, 1+float64(x.Int("stash"))/4000-x.Float("ward")))
		assert.Equal(t, x.Int("stash"), x.Int("first_aid_heal")+x.Int("bean_heal"))
		h := v6Arena(t)
		h.place("T", v6bStout(5, 6, "rejuvenate", "comeback", "first_aid"))
		h.place("S", v6Unit{X: 4, Y: 6})
		h.place("d", v6bFoe(6, 6, "physical_ward"))
		h.sure()
		h.pin(rollDouble, 0)
		v6bStock(h, "bean", 1)
		h.setHP("T", h.maxHP("T")-x.Int("lost"))
		h.setMP("T", 20)
		B := h.baseWithout("T", "d", "", func(f *v6H) { f.forget("d", "physical_ward") })
		hp := h.unit("T").HP
		h.skill("T", "first_aid", "T")
		assert.Equal(t, x.Int("first_aid_heal"), h.unit("T").HP-hp, "floor(2,000 × 0.2) × 회춘 2")
		hp = h.unit("T").HP
		v6bItem(h, "S", "T", "bean")
		assert.Equal(t, x.Int("bean_heal"), h.unit("T").HP-hp, "콩 1,600 중 잃은 1,200만")
		bs := v6bLanded(t, h, h.attack("T", "d"), "T", "d")
		require.Len(t, bs, 2)
		k := 1 + float64(x.Int("stash"))/float64(h.maxHP("T")) - x.Float("ward")
		assert.Equal(t, v6Floor(B, k), bs[0].Damage, "주 대상 첫 타: 1 + 2,000/최대 − 0.1")
		assert.Equal(t, v6Floor(B, x.Float("second_k")), bs[1].Damage, "둘째 타에는 없다")
	})
}

// --- 격려 ---

func TestV6B_Encourage(t *testing.T) {
	// setup is a healer c (서생, 구휼·격려) at (4,6), T at (5,6) and a sturdy enemy d at (6,6).
	setup := func(t *testing.T) *v6H {
		h := v6Arena(t)
		h.place("c", v6bHealer(4, 6, "relief", "encourage"))
		h.place("T", v6Unit{X: 5, Y: 6})
		h.place("d", v6bFoe(6, 6))
		h.sure()
		h.setMP("c", 60)
		return h
	}

	t.Run("B-encourage-1", func(t *testing.T) {
		x := v6Expect(t, "B-encourage-1")
		assert.Equal(t, x.Int("at100"), v6Floor(100, x.Float("k")))
		h := setup(t)
		h.setHP("T", 500)
		B := h.rawDamage("T", "d", "")
		require.NotEmpty(t, h.heals(h.skill("c", "minor_supply", "T"), "T"))
		bs := v6bLanded(t, h, h.attack("T", "d"), "T", "d")
		require.Len(t, bs, 1)
		assert.Equal(t, v6Floor(B, x.Float("k")), bs[0].Damage, "직접 치료받은 아군의 다음 직접 공격 +0.2")
	})

	t.Run("B-encourage-2", func(t *testing.T) {
		x := v6Expect(t, "B-encourage-2")
		t.Run("full", func(t *testing.T) {
			h := setup(t)
			B := h.rawDamage("T", "d", "")
			r := h.skill("c", "minor_supply", "T")
			for _, n := range h.heals(r, "T") {
				require.Zero(t, n, "nothing to heal")
			}
			bs := v6bLanded(t, h, h.attack("T", "d"), "T", "d")
			require.NotEmpty(t, bs)
			assert.Equal(t, v6Floor(B, x.Sub("full").Float("k")), bs[0].Damage, "실제 회복 0이면 격려 없음")
		})
		t.Run("consumed", func(t *testing.T) {
			v := x.Sub("consumed")
			h := setup(t)
			h.setHP("T", 500)
			B := h.rawDamage("T", "d", "")
			h.skill("c", "minor_supply", "T")
			bs := v6bLanded(t, h, h.attack("T", "d"), "T", "d")
			require.NotEmpty(t, bs)
			assert.Equal(t, v6Floor(B, v.Float("first_k")), bs[0].Damage)
			h.nextOwnTurn()
			bs = v6bLanded(t, h, h.attack("T", "d"), "T", "d")
			require.NotEmpty(t, bs)
			assert.Equal(t, v6Floor(B, v.Float("next_k")), bs[0].Damage, "한 번 쓰면 끝")
		})
		t.Run("self", func(t *testing.T) {
			h := v6Arena(t)
			h.place("c", v6bHealer(5, 6, "relief", "encourage"))
			h.place("d", v6bFoe(6, 6))
			h.sure()
			h.setMP("c", 60)
			h.setHP("c", h.maxHP("c")/2)
			B := h.rawDamage("c", "d", "")
			require.NotEmpty(t, h.heals(h.skill("c", "minor_supply", "c"), "c"))
			h.nextOwnTurn()
			bs := v6bLanded(t, h, h.attack("c", "d"), "c", "d")
			require.NotEmpty(t, bs)
			assert.Equal(t, v6Floor(B, x.Sub("self").Float("k")), bs[0].Damage, "자신 포함, 다음 차례까지 남는다")
		})
		t.Run("counter", func(t *testing.T) {
			v := x.Sub("counter")
			h := setup(t)
			h.setHP("T", 500)
			B := h.rawDamage("T", "d", "")
			h.skill("c", "minor_supply", "T")
			h.endSide()
			cs := v6bLanded(t, h, h.attack("d", "T"), "T", "d")
			require.NotEmpty(t, cs)
			assert.Equal(t, v6Floor(B, v.Float("counter_k")), cs[0].Damage, "반격은 쓰지 않는다")
			h.endSide()
			bs := v6bLanded(t, h, h.attack("T", "d"), "T", "d")
			require.NotEmpty(t, bs)
			assert.Equal(t, v6Floor(B, v.Float("next_k")), bs[0].Damage, "반격 뒤에도 남아 있다")
		})
	})

	t.Run("B-encourage-3", func(t *testing.T) {
		x := v6Expect(t, "B-encourage-3")
		at := x.Ints("at100")
		assert.Equal(t, at[0], v6Floor(100, x.Float("T_k")))
		assert.Equal(t, at[1], v6Floor(100, x.Float("W_k")))
		h := v6Arena(t)
		h.place("c", v6Unit{X: 4, Y: 6, Traits: []string{"encourage", "supply", "generosity"}})
		h.place("T", v6Unit{X: 5, Y: 6})
		h.place("W", v6Unit{X: 5, Y: 5})
		h.place("d1", v6bFoe(6, 6, "physical_ward"))
		h.place("d2", v6bFoe(5, 4))
		h.sure()
		v6bStock(h, "bean", 1)
		h.setHP("T", 300)
		h.setHP("W", 200)
		BT := h.baseWithout("T", "d1", "", func(f *v6H) { f.forget("d1", "physical_ward") })
		BW := h.rawDamage("W", "d2", "")
		v6bItem(h, "c", "T", "bean")
		assert.Equal(t, x.Int("T_gain"), h.unit("T").HP-300, "콩 800 × 1.5")
		assert.Equal(t, x.Int("W_gain"), h.unit("W").HP-200, "보급 추가 대상")
		bs := v6bLanded(t, h, h.attack("T", "d1"), "T", "d1")
		require.NotEmpty(t, bs)
		assert.Equal(t, v6Floor(BT, x.Float("T_k")), bs[0].Damage, "격려 0.2 − 물리피해감소 0.1")
		bs = v6bLanded(t, h, h.attack("W", "d2"), "W", "d2")
		require.NotEmpty(t, bs)
		assert.Equal(t, v6Floor(BW, x.Float("W_k")), bs[0].Damage, "보급으로 회복한 아군도 격려")
	})
}

// --- 응급치료 ---

func TestV6B_FirstAid(t *testing.T) {
	t.Run("B-first_aid-1", func(t *testing.T) {
		x := v6Expect(t, "B-first_aid-1")
		assert.Equal(t, x.Int("gain"), v6Floor(float64(x.Int("lost")), x.Float("ratio")))
		h := v6Arena(t)
		h.place("T", v6Unit{X: 5, Y: 6, Traits: []string{"first_aid"}})
		h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.sure()
		h.setHP("T", h.maxHP("T")-x.Int("lost"))
		h.setMP("T", 20)
		hp := h.unit("T").HP
		h.skill("T", "first_aid", "T")
		assert.Equal(t, x.Int("gain"), h.unit("T").HP-hp, "잃은 병력의 20%")
		assert.Equal(t, 20-x.Int("mp_cost"), h.unit("T").MP)
		_, err := h.try(Command{Kind: "attack", Actor: "T", Target: "d"})
		assert.Equal(t, x.Bool("attack_after"), err == nil, "준비병법: %v", err)
	})

	t.Run("B-first_aid-2", func(t *testing.T) {
		x := v6Expect(t, "B-first_aid-2")
		for name, traits := range map[string][]string{"stage1": {"first_aid"}, "stage2": {"first_aid", "first_aid_2"}} {
			v := x.Sub(name)
			h := v6Arena(t)
			h.place("T", v6Unit{X: 5, Y: 6, Traits: traits})
			h.setHP("T", h.maxHP("T")-x.Int("lost"))
			hp := h.unit("T").HP
			h.nextOwnTurn()
			assert.Equal(t, v.Int("gain"), h.unit("T").HP-hp, "%s: 차례 시작 자동 회복", name)
			if name == "stage2" {
				assert.Equal(t, v.Int("gain"), v6Floor(float64(x.Int("lost")), v.Float("ratio")))
				assert.Equal(t, v.Bool("listed"), slices.Contains(h.skillsOf("T"), "first_aid"), "준비병법을 남긴다")
			}
		}
	})

	t.Run("B-first_aid-3", func(t *testing.T) {
		x := v6Expect(t, "B-first_aid-3")
		h := v6Arena(t)
		h.place("T", v6Unit{X: 5, Y: 6, Traits: []string{"first_aid", "first_aid_2", "rejuvenate"}})
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: []string{"venom"}})
		h.sure()
		h.setHP("T", h.maxHP("T")-x.Int("lost"))
		h.endSide()
		v6bLanded(t, h, h.attack("E", "T"), "E", "T")
		require.Positive(t, h.statusOf("T", "poison").Turns, "E's 독공")
		mid := h.unit("T").HP
		r := h.endSide()
		require.Equal(t, "ally", h.e.state.Turn)
		poison := 0
		for _, ev := range h.events(r, "damage") {
			if ev.Target == "T" {
				poison += ev.Amount
			}
		}
		require.Positive(t, poison)
		full := h.maxHP("T")
		lost := full - (mid - poison)
		gain := min(lost, v6Floor(float64(lost), x.Float("ratio"))*x.Int("k"))
		assert.Equal(t, mid-poison+gain, h.unit("T").HP, "독 뒤 잃은 병력의 20% × 회춘 2")
	})
}

// --- 심공 ---

func TestV6B_Drain(t *testing.T) {
	// setup is a 궁병 a at (3,6) and a sturdy enemy d at (5,6): two cells, so d does not strike back.
	setup := func(t *testing.T, traits ...string) *v6H {
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "archer", X: 3, Y: 6, Traits: traits})
		h.place("d", v6bFoe(5, 6))
		h.sure()
		return h
	}

	t.Run("B-drain-1", func(t *testing.T) {
		x := v6Expect(t, "B-drain-1")
		h := setup(t, "drain")
		h.setHP("a", h.maxHP("a")-x.Int("lost"))
		hp := h.unit("a").HP
		r := h.attack("a", "d")
		bs := v6bLanded(t, h, r, "a", "d")
		require.Len(t, bs, 1)
		assert.Equal(t, v6Floor(float64(bs[0].Damage), x.Float("ratio")), h.unit("a").HP-hp, "준 피해의 10%")
	})

	t.Run("B-drain-2", func(t *testing.T) {
		x := v6Expect(t, "B-drain-2")
		t.Run("stage2", func(t *testing.T) {
			h := setup(t, "drain", "drain_2")
			h.setHP("a", h.maxHP("a")-x.Int("lost"))
			hp := h.unit("a").HP
			bs := v6bLanded(t, h, h.attack("a", "d"), "a", "d")
			require.NotEmpty(t, bs)
			assert.Equal(t, v6Floor(float64(bs[0].Damage), x.Sub("stage2").Float("ratio")), h.unit("a").HP-hp, "20%")
		})
		t.Run("double", func(t *testing.T) {
			v := x.Sub("double")
			h := setup(t, "drain")
			h.pin(rollDouble, 0)
			h.setHP("a", h.maxHP("a")-x.Int("lost"))
			hp := h.unit("a").HP
			r := h.attack("a", "d")
			bs := v6bLanded(t, h, r, "a", "d")
			require.Len(t, bs, v.Int("strikes"))
			assert.Equal(t, v6Floor(float64(bs[0].Damage+bs[1].Damage), v.Float("ratio")), h.unit("a").HP-hp, "두 타 합에 한 번")
		})
		t.Run("cap", func(t *testing.T) {
			v := x.Sub("cap")
			h := setup(t, "drain")
			h.setHP("a", h.maxHP("a")-v.Int("lost"))
			hp := h.unit("a").HP
			h.attack("a", "d")
			assert.Equal(t, v.Int("lost"), h.unit("a").HP-hp, "최대 병력까지")
		})
	})

	t.Run("B-drain-3", func(t *testing.T) {
		x := v6Expect(t, "B-drain-3")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "archer", X: 3, Y: 6, Traits: []string{"drain", "rejuvenate", "comeback"}})
		h.place("d", v6bFoe(5, 6, "physical_ward"))
		h.sure()
		h.setHP("a", h.maxHP("a")-x.Int("lost"))
		B := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("d", "physical_ward") })
		hp := h.unit("a").HP
		bs := v6bLanded(t, h, h.attack("a", "d"), "a", "d")
		require.Len(t, bs, 1)
		assert.Equal(t, v6Floor(B, x.Float("first_k")), bs[0].Damage, "이번 공격은 재기 없이 1 − 0.1")
		heal := v6Floor(float64(bs[0].Damage), x.Float("ratio")) * x.Int("k")
		require.Equal(t, heal, h.unit("a").HP-hp, "심공 10% × 회춘 2")
		h.nextOwnTurn()
		bs = v6bLanded(t, h, h.attack("a", "d"), "a", "d")
		require.NotEmpty(t, bs)
		assert.Equal(t, v6Floor(B, x.Float("first_k")+float64(heal)/float64(h.maxHP("a"))), bs[0].Damage, "심공 회복은 다음 공격 몫")
	})
}

// --- 물심양면 ---

func TestV6B_Generosity(t *testing.T) {
	t.Run("B-generosity-1", func(t *testing.T) {
		x := v6Expect(t, "B-generosity-1")
		assert.Equal(t, x.Int("gain"), int(float64(x.Int("amount"))*x.Float("k")))
		h := v6Arena(t)
		h.place("c", v6Unit{X: 4, Y: 6, Traits: []string{"generosity"}})
		h.place("T", v6Unit{X: 5, Y: 6})
		v6bStock(h, "bean", 1)
		h.setHP("T", h.maxHP("T")-x.Int("lost"))
		hp := h.unit("T").HP
		v6bItem(h, "c", "T", "bean")
		assert.Equal(t, x.Int("gain"), h.unit("T").HP-hp)
	})

	t.Run("B-generosity-2", func(t *testing.T) {
		x := v6Expect(t, "B-generosity-2")
		for name, roles := range map[string][2][]string{"cap": {{"generosity"}, nil}, "receiver": {nil, {"generosity"}}} {
			v := x.Sub(name)
			h := v6Arena(t)
			h.place("c", v6Unit{X: 4, Y: 6, Traits: roles[0]})
			h.place("T", v6Unit{X: 5, Y: 6, Traits: roles[1]})
			v6bStock(h, "bean", 1)
			h.setHP("T", h.maxHP("T")-v.Int("lost"))
			hp := h.unit("T").HP
			v6bItem(h, "c", "T", "bean")
			assert.Equal(t, v.Int("gain"), h.unit("T").HP-hp, name)
		}
	})

	t.Run("B-generosity-3", func(t *testing.T) {
		x := v6Expect(t, "B-generosity-3")
		assert.Equal(t, x.Int("heal"), int(float64(x.Int("amount"))*x.Float("giver_k"))*x.Int("k"))
		h := v6Arena(t)
		u := v6bStout(5, 6, "generosity", "rejuvenate")
		u.Equip = []string{"bean_pouch"}
		h.place("T", u)
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 6})
		v6bStock(h, "bean", 1)
		h.sure()
		full := h.maxHP("T")
		h.setHP("T", full-x.Int("lost"))
		hp0 := h.unit("T").HP
		h.endSide()
		r := h.attack("E", "T")
		mid := hp0 - v6bDealt(h, r, "E", "T")
		require.GreaterOrEqual(t, full-mid, x.Int("heal"))
		assert.Equal(t, 0, h.e.state.Inventory["bean"])
		assert.Equal(t, mid+x.Int("heal"), h.unit("T").HP, "콩주머니 800 × 물심양면 1.5 × 회춘 2")
	})
}

// --- 보급 ---

func TestV6B_Supply(t *testing.T) {
	t.Run("B-supply-1", func(t *testing.T) {
		x := v6Expect(t, "B-supply-1")
		h := v6Arena(t)
		h.place("c", v6Unit{X: 4, Y: 6, Traits: []string{"supply"}})
		h.place("T", v6Unit{X: 5, Y: 6})
		h.place("W", v6Unit{X: 6, Y: 6})
		v6bStock(h, "bean", 1)
		h.setHP("T", h.maxHP("T")-x.Int("t_lost"))
		h.setHP("W", h.maxHP("W")-x.Int("w_lost"))
		hp := map[string]int{"T": h.unit("T").HP, "W": h.unit("W").HP}
		v6bItem(h, "c", "T", "bean")
		for _, id := range []string{"T", "W"} {
			assert.Equal(t, x.Int(id), h.unit(id).HP-hp[id], id)
		}
	})

	t.Run("B-supply-2", func(t *testing.T) {
		x := v6Expect(t, "B-supply-2")
		h := v6Arena(t)
		h.place("c", v6Unit{X: 4, Y: 6, Traits: []string{"supply"}})
		h.place("T", v6Unit{X: 5, Y: 6})
		v6bStock(h, "bean", 1)
		h.setHP("T", h.maxHP("T")-x.Int("t_lost"))
		hps := x.Sub("hp")
		hp := map[string]int{}
		for id, p := range map[string][2]int{"W1": {6, 6}, "W2": {6, 7}, "F": {7, 6}} {
			h.place(id, v6Unit{X: p[0], Y: p[1]})
			h.setHP(id, hps.Int(id))
			hp[id] = hps.Int(id)
		}
		v6bItem(h, "c", "T", "bean")
		for _, id := range []string{"W1", "W2", "F"} {
			assert.Equal(t, x.Int(id), h.unit(id).HP-hp[id], "대상 주변 8칸의 병력이 가장 적은 한 명: %s", id)
		}
	})

	t.Run("B-supply-3", func(t *testing.T) {
		x := v6Expect(t, "B-supply-3")
		h := v6Arena(t)
		h.place("T", v6Unit{X: 5, Y: 6, Traits: []string{"supply"}, Equip: []string{"bean_pouch"}})
		h.place("W", v6Unit{X: 5, Y: 5, Traits: []string{"rejuvenate"}})
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 6})
		v6bStock(h, "bean", 1)
		h.sure()
		full := h.maxHP("T")
		h.setHP("T", full-x.Int("t_lost"))
		h.setHP("W", x.Int("w_hp"))
		hp0 := h.unit("T").HP
		h.endSide()
		r := h.attack("E", "T")
		mid := hp0 - v6bDealt(h, r, "E", "T")
		require.GreaterOrEqual(t, full-mid, x.Int("amount"))
		assert.Equal(t, mid+x.Int("T_gain"), h.unit("T").HP, "콩주머니 800")
		assert.Equal(t, x.Int("W_gain"), h.unit("W").HP-x.Int("w_hp"), "보급 추가 대상도 회춘 2")
		assert.Equal(t, x.Int("W_gain"), x.Int("amount")*x.Int("k"))
	})
}

// --- 구휼 ---

func TestV6B_Relief(t *testing.T) {
	t.Run("B-relief-1", func(t *testing.T) {
		x := v6Expect(t, "B-relief-1")
		f := x.Sub("heal")
		h := v6Arena(t)
		h.place("c", v6bHealer(4, 6, "relief"))
		h.place("T", v6Unit{X: 5, Y: 6})
		h.sure()
		h.setMP("c", 60)
		h.setHP("T", 200)
		want := v6bHealOf(f, h.stats("c").Mind, 0)
		r := h.skill("c", "minor_supply", "T")
		assert.Equal(t, []int{want}, h.heals(r, "T"), "소보급")
		assert.Equal(t, 60-f.Int("mp_cost"), h.unit("c").MP)

		g := x.Sub("refill")
		p := v6Arena(t)
		p.place("c", v6bHealer(4, 6, "relief"))
		p.place("T", v6Unit{X: 5, Y: 6})
		p.sure()
		p.setMP("c", 60)
		p.skill("c", "petition", "T")
		assert.Equal(t, g.Int("amount"), p.unit("T").MP, "헌책")
		assert.Equal(t, 60-g.Int("mp_cost"), p.unit("c").MP)
	})

	t.Run("B-relief-2", func(t *testing.T) {
		x := v6Expect(t, "B-relief-2")
		h := v6Arena(t)
		h.place("c", v6bHealer(4, 6, "relief"))
		h.place("T", v6Unit{X: 5, Y: 6})
		h.sure()
		h.setMP("c", 60)
		lost := x.Sub("heal_cap").Int("lost")
		h.setHP("T", h.maxHP("T")-lost)
		h.skill("c", "minor_supply", "T")
		assert.Equal(t, h.maxHP("T"), h.unit("T").HP, "잃은 병력까지")

		p := v6Arena(t)
		p.place("c", v6bHealer(4, 6, "relief"))
		p.place("T", v6Unit{X: 5, Y: 6})
		p.sure()
		p.setMP("c", 60)
		full := v6bMaxMP(p, "T")
		p.setMP("T", full-x.Sub("refill_cap").Int("below"))
		p.skill("c", "petition", "T")
		assert.Equal(t, full, p.unit("T").MP, "최대 병법치까지")
	})

	t.Run("B-relief-3", func(t *testing.T) {
		x := v6Expect(t, "B-relief-3")
		h := v6Arena(t)
		h.place("c", v6bHealer(4, 6, "relief", "medicine"))
		h.place("T", v6bStout(5, 6, "rejuvenate"))
		h.sure()
		h.setMP("c", 60)
		h.setHP("T", x.Int("t_hp"))
		give := v6bHealOf(x.Sub("heal"), h.stats("c").Mind, x.Float("heal_bonus"))
		want := min(h.maxHP("T")-x.Int("t_hp"), give*x.Int("k"))
		require.Equal(t, give*x.Int("k"), want, "the loss is large enough")
		h.skill("c", "minor_supply", "T")
		assert.Equal(t, want, h.unit("T").HP-x.Int("t_hp"), "의술 1.5배 뒤 회춘 2배")
	})
}

// --- 전의 ---

func TestV6B_BattleWill(t *testing.T) {
	// setup is a (경보병, 전의 …) at (5,6) with lost HP and a sturdy enemy d at (6,6); crit and double pinned.
	setup := func(t *testing.T, x v6X, crit, double int, traits ...string) *v6H {
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: append([]string{"battle_will"}, traits...)})
		h.place("d", v6bFoe(6, 6))
		h.sure()
		h.pin(rollCrit, crit)
		h.pin(rollDouble, double)
		h.setHP("a", h.maxHP("a")-x.Int("lost"))
		return h
	}

	t.Run("B-battle_will-1", func(t *testing.T) {
		x := v6Expect(t, "B-battle_will-1")
		assert.Equal(t, x.Int("at4000"), v6Floor(4000, x.Float("ratio")))
		h := setup(t, x, 0, 99)
		hp := h.unit("a").HP
		r := h.attack("a", "d")
		bs := v6bLanded(t, h, r, "a", "d")
		require.Len(t, bs, 1)
		require.True(t, bs[0].Crit)
		back := v6bDealt(h, r, "d", "a")
		assert.Equal(t, hp-back+v6Floor(float64(h.maxHP("a")), x.Float("ratio")), h.unit("a").HP, "치명 명중 → 최대 병력 10%")
	})

	t.Run("B-battle_will-2", func(t *testing.T) {
		x := v6Expect(t, "B-battle_will-2")
		ratio := x.Float("ratio")
		t.Run("no_crit", func(t *testing.T) {
			h := setup(t, x, 99, 99)
			hp := h.unit("a").HP
			r := h.attack("a", "d")
			bs := v6bLanded(t, h, r, "a", "d")
			require.NotEmpty(t, bs)
			require.False(t, bs[0].Crit)
			assert.Equal(t, hp-v6bDealt(h, r, "d", "a")+x.Sub("no_crit").Int("heals")*v6Floor(float64(h.maxHP("a")), ratio), h.unit("a").HP)
		})
		t.Run("double", func(t *testing.T) {
			v := x.Sub("double")
			// 검증 역할(P-340): 고정 난수(치명 0·연타 0)가 d의 반격에도 걸려 반격 두 타(치명)가 병력 1,019의 a를
			// 퇴각시켰다. a의 매력만 100으로 올려(잃은 1,000 그대로) 반격 뒤에도 살아 있게 한다. 예상값은 그대로.
			h := v6Arena(t)
			h.place("a", v6Unit{X: 5, Y: 6, Stats: [6]int{50, 50, 50, 50, 50, 100}, Traits: []string{"battle_will"}})
			h.place("d", v6bFoe(6, 6))
			h.sure()
			h.pin(rollCrit, 0)
			h.pin(rollDouble, 0)
			h.setHP("a", h.maxHP("a")-x.Int("lost"))
			hp := h.unit("a").HP
			r := h.attack("a", "d")
			bs := v6bLanded(t, h, r, "a", "d")
			require.Len(t, bs, v.Int("strikes"))
			require.True(t, bs[0].Crit && bs[1].Crit)
			assert.Equal(t, hp-v6bDealt(h, r, "d", "a")+v.Int("heals")*v6Floor(float64(h.maxHP("a")), ratio), h.unit("a").HP, "행동당 한 번")
		})
		t.Run("counter_only", func(t *testing.T) {
			h := setup(t, x, 0, 99)
			h.endSide()
			hp := h.unit("a").HP
			r := h.attack("d", "a")
			cs := v6bLanded(t, h, r, "a", "d")
			require.NotEmpty(t, cs)
			require.True(t, cs[0].Crit, "a's counter is critical")
			assert.Equal(t, hp-v6bDealt(h, r, "d", "a")+x.Sub("counter_only").Int("heals")*v6Floor(float64(h.maxHP("a")), ratio), h.unit("a").HP, "반격의 치명은 세지 않는다")
		})
	})

	t.Run("B-battle_will-3", func(t *testing.T) {
		x := v6Expect(t, "B-battle_will-3")
		t.Run("plain", func(t *testing.T) {
			v := x.Sub("plain")
			assert.Equal(t, v.Int("at4000"), v6Floor(4000, v.Float("ratio"))*v.Int("k"))
			h := setup(t, x, 0, 99, "rejuvenate", "comeback")
			B := h.rawDamage("a", "d", "")
			hp := h.unit("a").HP
			r := h.attack("a", "d")
			first := v6bLanded(t, h, r, "a", "d")
			require.NotEmpty(t, first)
			require.True(t, first[0].Crit)
			mid := hp - v6bDealt(h, r, "d", "a")
			full := h.maxHP("a")
			heal := min(full-mid, v6Floor(float64(full), v.Float("ratio"))*v.Int("k"))
			assert.Equal(t, mid+heal, h.unit("a").HP, "10% × 회춘 2")
			h.pin(rollCrit, 99)
			h.nextOwnTurn()
			bs := v6bLanded(t, h, h.attack("a", "d"), "a", "d")
			require.NotEmpty(t, bs)
			assert.Equal(t, v6Floor(B, 1+float64(heal)/float64(full)), bs[0].Damage, "재기 누적")
		})
		t.Run("diamond2", func(t *testing.T) {
			h := v6Arena(t)
			h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"battle_will", "rejuvenate", "comeback"}})
			d := v6bFoe(6, 6)
			d.Equip = []string{"golden_breastplate"}
			h.place("d", d)
			h.sure()
			h.pin(rollCrit, 0)
			h.setHP("a", h.maxHP("a")-x.Int("lost"))
			hp := h.unit("a").HP
			r := h.attack("a", "d")
			bs := h.blows(r, "a", "d")
			require.Len(t, bs, 1)
			assert.True(t, bs[0].Miss, "금강 2단계: 치명이 된 타격은 빗나감")
			per := v6Floor(float64(h.maxHP("a")), x.Sub("plain").Float("ratio")) * x.Sub("plain").Int("k")
			assert.Equal(t, hp-v6bDealt(h, r, "d", "a")+x.Sub("diamond2").Int("heals")*per, h.unit("a").HP, "명중한 치명이 없으면 전의 없음")
		})
	})
}
