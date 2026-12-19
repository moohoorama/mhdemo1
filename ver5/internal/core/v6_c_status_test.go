
package core

// 영역 C: 상태와 책략 방어(간파·호운·엄명·침착·교화·전가·변절·상태이상치료·혼란·논변·료래·반계).
// 기대값은 expected-C.json에서만 읽는다.

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// v6cStatusMap sets statuses as the case writes them: {"poison": [3, 0], "attack": [3, -20]}.
func v6cStatusMap(h *v6H, id string, set v6X) {
	h.t.Helper()
	for _, name := range set.Keys() {
		st := set.Ints(name)
		h.status(id, name, st[0], st[1])
	}
}

func TestV6C_Insight(t *testing.T) {
	t.Run("C-insight-1", func(t *testing.T) {
		x := v6Expect(t, "C-insight-1")
		h := v6Arena(t)
		v6cCaster(h, 2, 6, "fire")
		h.place("d", v6Unit{Side: "enemy", X: 5, Y: 6, Traits: []string{"insight"}})
		h.sure()
		assert.InDelta(t, x.Float("hit_chance"), h.hitChance("s", "d", "scorch"), 1e-9)
		hp := h.unit("d").HP
		bs := h.blows(h.skill("s", "scorch", "d"), "s", "d")
		require.Len(t, bs, 1)
		assert.Equal(t, x.Bool("missed"), bs[0].Miss)
		assert.Equal(t, x.Int("hp_lost"), hp-h.unit("d").HP)
	})

	t.Run("C-insight-2", func(t *testing.T) {
		x := v6Expect(t, "C-insight-2")
		h := v6cPair(t, nil, []string{"insight"})
		B := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("d", "insight") })
		v6cKs(t, v6cLanded(t, h.blows(h.attack("a", "d"), "a", "d")), B, []float64{x.Float("physical_k")}, []int{x.Int("physical_at100")})

		c := v6Arena(t)
		c.place("c", v6Unit{Class: "scholar", X: 3, Y: 6, Traits: []string{"status_cure"}})
		c.place("X", v6Unit{X: 5, Y: 6, Traits: []string{"insight"}})
		c.sure()
		c.setMP("c", 60)
		c.debuff("X", "agility")
		c.skill("c", "awaken", "X")
		v6cStatuses(t, c, "X", x.Sub("ally_cure"))
	})

	t.Run("C-insight-3", func(t *testing.T) {
		x := v6Expect(t, "C-insight-3")
		h := v6Arena(t)
		v6cCaster(h, 2, 6, "fire", "deep_scheme")
		h.place("s2", v6Unit{Class: "scholar", X: 3, Y: 7, Traits: []string{"stratagem", "confusion_debate"}})
		h.place("d", v6Unit{Side: "enemy", X: 5, Y: 6, Stats: [6]int{50, 50, 10, 50, 50, 50}, Traits: []string{"insight"}})
		h.sure()
		h.setMP("s2", 60)
		assert.InDelta(t, x.Float("scorch_hit"), h.hitChance("s", "d", "scorch"), 1e-9, "심모보다 간파")
		assert.InDelta(t, x.Float("confuse_hit"), h.hitChance("s2", "d", "confuse"), 1e-9, "논변보다 간파")
		hp := h.unit("d").HP
		bs := h.blows(h.skill("s", "scorch", "d"), "s", "d")
		require.Len(t, bs, 1)
		assert.Equal(t, x.Bool("scorch_crit"), bs[0].Crit)
		h.skill("s2", "confuse", "d")
		assert.Equal(t, x.Int("hp_lost"), hp-h.unit("d").HP)
		v6cStatuses(t, h, "d", x.Sub("d"))
	})
}

func TestV6C_Fortune(t *testing.T) {
	t.Run("C-fortune-1", func(t *testing.T) {
		x := v6Expect(t, "C-fortune-1")
		h := v6cPair(t, nil, []string{"fortune"})
		h.place("w", v6Unit{X: 6, Y: 5, Traits: []string{"spell_lower_attack"}})
		h.setHP("d", x.Int("hp_before"))
		bs := v6cLanded(t, h.blows(h.attack("a", "d"), "a", "d"))
		require.Len(t, bs, 1)
		assert.Equal(t, x.Int("first_damage"), bs[0].Damage)
		assert.Equal(t, x.Int("hp_after_first"), h.unit("d").HP)
		h.attack("w", "d") // 무적: the blow takes nothing (the engine may tell it with no damage event)
		assert.Equal(t, x.Int("hp_after_invulnerable_hit"), h.unit("d").HP, "다음 자기 차례 시작까지 피해 0")
		v6cStatuses(t, h, "d", x.Sub("d_after_invulnerable_hit"))
		h.endSide()
		h.attack("d", "a") // a strikes back after d's turn began: no second rescue
		assert.Equal(t, x.Int("hp_after_second_fall"), h.unit("d").HP)
	})

	t.Run("C-fortune-2", func(t *testing.T) {
		x := v6Expect(t, "C-fortune-2")
		h := v6cPair(t, nil, []string{"fortune"})
		h.ground(6, 6, "l-e")
		h.setHP("d", x.Int("hp_before"))
		h.endSide()
		require.Equal(t, "enemy", h.e.state.Turn)
		assert.Equal(t, x.Int("hp_after_ember"), h.unit("d").HP, "불씨 손실에도 호운")
		h.endSide()
		require.Equal(t, "ally", h.e.state.Turn)
		h.attack("a", "d")
		assert.Equal(t, x.Int("hp_after_ally_hit"), h.unit("d").HP, "무적이 다음 자기 차례 시작까지 이어진다")
		h.endSide()
		assert.Equal(t, x.Int("hp_after_second_ember"), h.unit("d").HP, "다음 자기 차례 시작의 손실까지 무적, 그 뒤 해제")
		h.endSide()
		h.attack("a", "d")
		assert.Equal(t, x.Int("hp_after_last_hit"), h.unit("d").HP, "두 번째 치명상은 버티지 못한다")
	})

	t.Run("C-fortune-3", func(t *testing.T) {
		x := v6Expect(t, "C-fortune-3")
		h := v6cPair(t, []string{"spell_lower_attack"}, []string{"fortune", "reprisal"})
		h.place("w", v6Unit{X: 6, Y: 5, Traits: []string{"breakthrough", "spell_lower_defense"}})
		h.setHP("d", x.Int("hp_before"))
		h.pin(rollDouble, 0)
		bs := v6cLanded(t, h.blows(h.attack("a", "d"), "a", "d"))
		require.NotEmpty(t, bs)
		assert.Equal(t, x.Int("a_first_damage"), bs[0].Damage, "호운으로 병력 1을 남긴 첫 타")
		require.Equal(t, x.Int("hp_after"), h.unit("d").HP)
		h.pin(rollDouble, 99)
		h.attack("w", "d")
		d := h.unit("d")
		assert.Equal(t, x.Int("hp_after"), d.HP)
		assert.Equal(t, x.Ints("d_cell"), []int{d.X, d.Y}, "피해 0: 밀지 않는다")
		v6cStatuses(t, h, "d", x.Sub("d"))
		assert.Equal(t, x.Int("reprisal_stacks"), h.statusOf("d", "reprisal").Turns, "피해 1 이상 타격만 쌓인다")
	})
}

func TestV6C_StrictOrder(t *testing.T) {
	t.Run("C-strict_order-1", func(t *testing.T) {
		x := v6Expect(t, "C-strict_order-1")
		h := v6cPair(t, []string{"spell_lower_attack"}, []string{"strict_order"})
		v6cLanded(t, h.blows(h.attack("a", "d"), "a", "d"))
		v6cStatuses(t, h, "d", x.Sub("d"))
		v6cCaster(h, 3, 6, "stratagem")
		assert.InDelta(t, x.Float("confuse_hit"), h.hitChance("s", "d", "confuse"), 1e-9)
	})

	t.Run("C-strict_order-2", func(t *testing.T) {
		x := v6Expect(t, "C-strict_order-2")
		for _, name := range []string{"immune", "control"} {
			var dTraits []string
			if name == "immune" {
				dTraits = []string{"strict_order"}
			}
			h := v6cPair(t, []string{"meteor_strike"}, dTraits)
			v6cLanded(t, h.blows(h.attack("a", "d"), "a", "d"))
			v6cStatuses(t, h, "d", x.Sub(name))
		}
		b := v6cPair(t, nil, []string{"strict_order", "brace_prep"})
		b.endSide()
		b.clearStatus("d")
		b.setMP("d", 30)
		b.skill("d", "brace", "d")
		v6cStatuses(t, b, "d", x.Sub("own_buff"))
	})

	t.Run("C-strict_order-3", func(t *testing.T) {
		x := v6Expect(t, "C-strict_order-3")
		h := v6cPair(t, []string{"liaolai", "spell_lower_morale"}, []string{"strict_order"})
		h.status("a", "sure_crit", 1, 0)
		B := h.rawDamage("a", "d", "")
		bs := v6cLanded(t, h.blows(h.attack("a", "d"), "a", "d"))
		require.Len(t, bs, 1)
		assert.True(t, bs[0].Crit)
		v6cKs(t, bs, B, []float64{x.Float("crit_k")}, []int{x.Int("at100")})
		v6cStatuses(t, h, "d", x.Sub("d"))
	})
}

func TestV6C_Composure(t *testing.T) {
	// X (ally) carries what the case sets during the enemy turn; its own turn begins.
	turn := func(t *testing.T, traits, equip []string, set v6X) *v6H {
		t.Helper()
		h := v6Arena(t)
		h.place("X", v6Unit{X: 5, Y: 6, Traits: traits, Equip: equip})
		h.place("far", v6Unit{Side: "enemy", X: 15, Y: 11}) // an enemy side, so that the enemy turn comes
		h.sure()
		h.clearStatus("X")
		h.endSide()
		require.Equal(t, "enemy", h.e.state.Turn)
		v6cStatusMap(h, "X", set)
		return h
	}

	t.Run("C-composure-1", func(t *testing.T) {
		x := v6Expect(t, "C-composure-1")
		h := turn(t, []string{"composure"}, nil, x.Sub("set"))
		hp := h.unit("X").HP
		h.endSide()
		require.Equal(t, "ally", h.e.state.Turn)
		v6cStatuses(t, h, "X", x.Sub("after"))
		assert.Equal(t, x.Int("hp_lost"), hp-h.unit("X").HP, "독 피해 전에 풀린다")
	})

	t.Run("C-composure-2", func(t *testing.T) {
		x := v6Expect(t, "C-composure-2")
		h := turn(t, nil, []string{"golden_chain_armor"}, x.Sub("set"))
		h.endSide()
		v6cStatuses(t, h, "X", x.Sub("equip_after"))

		m := v6Arena(t)
		m.place("X", v6Unit{X: 5, Y: 6, Traits: []string{"composure"}})
		m.place("e", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: []string{"spell_lower_agility"}})
		m.sure()
		m.endSide()
		m.attack("e", "X")
		v6cStatuses(t, m, "X", x.Sub("mid_enemy_turn"))
	})

	t.Run("C-composure-3", func(t *testing.T) {
		x := v6Expect(t, "C-composure-3")
		h := v6Arena(t)
		h.place("X", v6Unit{X: 5, Y: 6, Traits: []string{"composure"}})
		h.place("e", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: []string{"spell_lower_agility", "status_double", "status_double_2"}})
		h.sure()
		h.endSide()
		h.attack("e", "X")
		v6cStatuses(t, h, "X", x.Sub("after_hit"))
		h.status("X", "burn", 3, 0)
		v6cSource(h, "X", "burn", "e")
		hp := h.unit("X").HP
		h.endSide()
		v6cStatuses(t, h, "X", x.Sub("own_turn_start"))
		assert.Equal(t, x.Int("hp_lost"), hp-h.unit("X").HP, "화상 피해 전에 풀린다")
	})
}

func TestV6C_EthicalRenewal(t *testing.T) {
	// R (5,6) holds 교화; N (6,7) stands diagonally next to it, F (8,6) two cells off, enemy E (4,6) next to R.
	renew := func(t *testing.T, x v6X) *v6H {
		t.Helper()
		h := v6Arena(t)
		h.place("R", v6Unit{X: 5, Y: 6, Traits: []string{"ethical_renewal"}})
		h.place("N", v6Unit{X: 6, Y: 7})
		h.place("F", v6Unit{X: 8, Y: 6})
		h.place("E", v6Unit{Side: "enemy", X: 4, Y: 6})
		h.sure()
		for _, id := range []string{"R", "N", "F", "E"} {
			h.clearStatus(id)
		}
		h.endSide()
		set := x.Sub("set")
		for _, id := range set.Keys() {
			v6cStatusMap(h, id, set.Sub(id))
		}
		return h
	}

	t.Run("C-ethical_renewal-1", func(t *testing.T) {
		x := v6Expect(t, "C-ethical_renewal-1")
		h := renew(t, x)
		h.endSide()
		require.Equal(t, "ally", h.e.state.Turn)
		after := x.Sub("after")
		for _, id := range after.Keys() {
			v6cStatuses(t, h, id, after.Sub(id))
		}
	})

	t.Run("C-ethical_renewal-2", func(t *testing.T) {
		x := v6Expect(t, "C-ethical_renewal-2")
		h := renew(t, x)
		hp := h.unit("N").HP
		h.endSide()
		after := x.Sub("after")
		for _, id := range after.Keys() {
			v6cStatuses(t, h, id, after.Sub(id))
		}
		assert.Equal(t, v6Floor(float64(h.maxHP("N")), x.Float("n_poison_ratio")), hp-h.unit("N").HP, "오라 전에 독이 한 번 든다")
	})

	t.Run("C-ethical_renewal-3", func(t *testing.T) {
		x := v6Expect(t, "C-ethical_renewal-3")
		h := v6Arena(t)
		h.place("R", v6Unit{X: 5, Y: 6, Traits: []string{"ethical_renewal"}})
		h.place("N", v6Unit{X: 6, Y: 7})
		h.place("e", v6Unit{Side: "enemy", X: 7, Y: 7, Traits: []string{"spell_lower_attack", "status_double", "status_double_2"}})
		h.sure()
		h.clearStatus("N")
		h.endSide()
		h.attack("e", "N")
		h.status("N", "erosion", 3, 2)
		v6cStatuses(t, h, "N", x.Sub("before"))
		h.endSide()
		v6cStatuses(t, h, "N", x.Sub("after"))
	})
}

func TestV6C_ShiftBlame(t *testing.T) {
	// X (ally, 5,6) carries poison and an attack debuff into its own turn; enemies stand where the case says.
	pass := func(t *testing.T, traits []string, foes map[string][2]int, foeTraits map[string][]string) *v6H {
		t.Helper()
		h := v6Arena(t)
		h.place("X", v6Unit{X: 5, Y: 6, Traits: traits})
		for id, p := range foes {
			h.place(id, v6Unit{Side: "enemy", X: p[0], Y: p[1], Traits: foeTraits[id]})
		}
		h.sure()
		h.endSide()
		h.status("X", "poison", 3, 0)
		h.debuff("X", "attack")
		return h
	}

	t.Run("C-shift_blame-1", func(t *testing.T) {
		x := v6Expect(t, "C-shift_blame-1")
		h := pass(t, []string{"shift_blame"}, map[string][2]int{"e": {6, 6}}, nil)
		hp := h.unit("X").HP
		h.endSide()
		v6cStatuses(t, h, "X", x.Sub("X"))
		v6cStatuses(t, h, "e", x.Sub("e"))
		assert.Equal(t, x.Int("x_hp_lost"), hp-h.unit("X").HP)
	})

	t.Run("C-shift_blame-2", func(t *testing.T) {
		x := v6Expect(t, "C-shift_blame-2")
		h := pass(t, []string{"shift_blame"}, map[string][2]int{"e": {8, 6}}, nil)
		hp := h.unit("X").HP
		h.endSide()
		v6cStatuses(t, h, "X", x.Sub("alone_X"))
		assert.Equal(t, v6Floor(float64(h.maxHP("X")), x.Float("alone_poison_ratio")), hp-h.unit("X").HP, "넘길 적이 없으면 독이 든다")

		c := pass(t, []string{"composure", "shift_blame"}, map[string][2]int{"e": {6, 6}}, nil)
		c.endSide()
		v6cStatuses(t, c, "X", x.Sub("composure_X"))
		v6cStatuses(t, c, "e", x.Sub("composure_e"))
	})

	t.Run("C-shift_blame-3", func(t *testing.T) {
		x := v6Expect(t, "C-shift_blame-3")
		h := pass(t, []string{"shift_blame"}, map[string][2]int{"e1": {5, 5}, "e2": {6, 6}}, map[string][]string{"e1": {"strict_order"}})
		h.endSide()
		for _, id := range []string{"X", "e1", "e2"} {
			v6cStatuses(t, h, id, x.Sub(id))
		}
	})
}

func TestV6C_Defect(t *testing.T) {
	// M (ally, 5,6) holds 변절; the enemies' buffs are set in their own turn and lose a turn when it ends.
	steal := func(t *testing.T, mTraits []string, foes map[string][2]int, set v6X) *v6H {
		t.Helper()
		h := v6Arena(t)
		h.place("M", v6Unit{X: 5, Y: 6, Traits: mTraits})
		for id, p := range foes {
			h.place(id, v6Unit{Side: "enemy", X: p[0], Y: p[1]})
		}
		h.sure()
		h.clearStatus("M")
		h.endSide()
		for _, id := range set.Keys() {
			h.clearStatus(id)
			v6cStatusMap(h, id, set.Sub(id))
		}
		h.endSide()
		require.Equal(t, "ally", h.e.state.Turn)
		return h
	}

	t.Run("C-defect-1", func(t *testing.T) {
		x := v6Expect(t, "C-defect-1")
		h := steal(t, []string{"defect"}, map[string][2]int{"e": {6, 6}}, x.Sub("set"))
		v6cStatuses(t, h, "M", x.Sub("M"))
		v6cStatuses(t, h, "e", x.Sub("e"))
	})

	t.Run("C-defect-2", func(t *testing.T) {
		x := v6Expect(t, "C-defect-2")
		for _, name := range []string{"most", "tie"} {
			v := x.Sub(name)
			h := steal(t, []string{"defect"}, map[string][2]int{"e1": {6, 6}, "e2": {4, 6}, "e3": {7, 6}}, v.Sub("set"))
			after := v.Sub("after")
			for _, id := range after.Keys() {
				v6cStatuses(t, h, id, after.Sub(id))
			}
		}
	})

	t.Run("C-defect-3", func(t *testing.T) {
		x := v6Expect(t, "C-defect-3")
		h := v6Arena(t)
		h.place("M", v6Unit{X: 5, Y: 6, Traits: []string{"defect", "composure", "strict_order"}})
		h.place("e", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: []string{"brace_prep", "brace_prep_2"}})
		h.sure()
		h.clearStatus("M")
		h.clearStatus("e")
		h.endSide()
		h.buff("e", "attack")
		// 엄명 keeps debuffs off M, so its attack debuff is set by hand as if it were carried in.
		h.debuff("M", "attack")
		h.endSide()
		require.Equal(t, "ally", h.e.state.Turn)
		v6cStatuses(t, h, "M", x.Sub("M"))
		v6cStatuses(t, h, "e", x.Sub("e"))
	})
}

func TestV6C_StatusCure(t *testing.T) {
	// c (서생, 상태이상치료) at (4,6) cures X (6,6); Y (7,6) next to X, Z (7,7) on its diagonal.
	cure := func(t *testing.T, traits []string, x v6X) *v6H {
		t.Helper()
		h := v6Arena(t)
		h.place("c", v6Unit{Class: "scholar", X: 4, Y: 6, Traits: traits})
		h.place("X", v6Unit{X: 6, Y: 6})
		h.place("Y", v6Unit{X: 7, Y: 6})
		h.place("Z", v6Unit{X: 7, Y: 7})
		h.sure()
		h.setMP("c", 80)
		set := x.Sub("set")
		for _, id := range set.Keys() {
			h.clearStatus(id)
			v6cStatusMap(h, id, set.Sub(id))
		}
		return h
	}

	t.Run("C-status_cure-1", func(t *testing.T) {
		x := v6Expect(t, "C-status_cure-1")
		h := cure(t, []string{"status_cure"}, x)
		assert.False(t, slices.Contains(h.skillsOf("c"), "great_awaken"), "1단계에는 대각성이 없다")
		h.skill("c", "awaken", "X")
		assert.Equal(t, 80-x.Int("mp_cost"), h.unit("c").MP)
		v6cStatuses(t, h, "X", x.Sub("X"))
	})

	t.Run("C-status_cure-2", func(t *testing.T) {
		x := v6Expect(t, "C-status_cure-2")
		h := cure(t, []string{"status_cure", "status_cure_2"}, x)
		h.skill("c", "great_awaken", "X")
		assert.Equal(t, 80-x.Int("mp_cost"), h.unit("c").MP)
		after := x.Sub("after")
		for _, id := range after.Keys() {
			v6cStatuses(t, h, id, after.Sub(id))
		}
	})

	t.Run("C-status_cure-3", func(t *testing.T) {
		x := v6Expect(t, "C-status_cure-3")
		h := v6Arena(t)
		h.place("c", v6Unit{Class: "scholar", X: 4, Y: 6, Traits: []string{"status_cure"}})
		h.place("X", v6Unit{X: 6, Y: 6})
		h.place("e", v6Unit{Side: "enemy", X: 7, Y: 6, Traits: []string{"spell_lower_agility", "status_double", "status_double_2"}})
		h.sure()
		h.clearStatus("X")
		h.endSide()
		h.attack("e", "X")
		h.status("X", "erosion", 3, 2)
		v6cStatuses(t, h, "X", x.Sub("before"))
		h.endSide()
		h.setMP("c", 80)
		h.skill("c", "awaken", "X")
		v6cStatuses(t, h, "X", x.Sub("after"))
	})
}

// v6cSchemers places two 서생 of equal attributes: ally s (3,6) with the traits and enemy d (5,6), so that
// the morale term of a status spell's hit chance is 0.
func v6cSchemers(t *testing.T, sTraits, dTraits []string) *v6H {
	t.Helper()
	h := v6Arena(t)
	h.place("s", v6Unit{Class: "scholar", X: 3, Y: 6, Traits: sTraits})
	h.place("d", v6Unit{Side: "enemy", Class: "scholar", X: 5, Y: 6, Traits: dTraits})
	h.sure()
	h.setMP("s", 60)
	return h
}

func TestV6C_Stratagem(t *testing.T) {
	t.Run("C-stratagem-1", func(t *testing.T) {
		x := v6Expect(t, "C-stratagem-1")
		h := v6cSchemers(t, []string{"stratagem"}, nil)
		assert.InDelta(t, x.Float("hit_chance"), h.hitChance("s", "d", "confuse"), 1e-9)
		h.skill("s", "confuse", "d")
		assert.Equal(t, 60-x.Int("mp_cost"), h.unit("s").MP)
		assert.Equal(t, x.Ints("confusion"), v6cSt(h, "d", "confusion"))
		h.endSide()
		_, err := h.try(Command{Kind: "attack", Actor: "d", Target: "s"})
		assert.Equal(t, x.Bool("d_can_act"), err == nil, "혼란: 행동 불가 %v", err)
		h.endSide()
		assert.Equal(t, x.Ints("confusion_after_enemy_end"), v6cSt(h, "d", "confusion"))
	})

	t.Run("C-stratagem-2", func(t *testing.T) {
		x := v6Expect(t, "C-stratagem-2")
		for _, roll := range []int{39, 40} {
			h := v6cSchemers(t, []string{"stratagem"}, nil)
			h.pin(rollSpellHit, roll)
			h.skill("s", "confuse", "d")
			assert.Equal(t, x.Ints("confusion_at_"+map[int]string{39: "39", 40: "40"}[roll]), v6cSt(h, "d", "confusion"), "난수 %d", roll)
		}
		g := v6cSchemers(t, []string{"stratagem", "stratagem_2"}, nil)
		g.place("d2", v6Unit{Side: "enemy", Class: "scholar", X: 6, Y: 6})
		assert.InDelta(t, x.Float("great_hit_chance"), g.hitChance("s", "d", "great_confusion"), 1e-9)
		g.skill("s", "great_confusion", "d")
		assert.Equal(t, 60-x.Int("great_mp_cost"), g.unit("s").MP)
		for _, id := range []string{"d", "d2"} {
			assert.Equal(t, x.Ints("confusion"), v6cSt(g, id, "confusion"), id)
		}
	})

	t.Run("C-stratagem-3", func(t *testing.T) {
		x := v6Expect(t, "C-stratagem-3")
		i := v6cSchemers(t, []string{"stratagem"}, []string{"strict_order"})
		assert.InDelta(t, x.Float("strict_hit_chance"), i.hitChance("s", "d", "confuse"), 1e-9)

		r := v6cSchemers(t, []string{"stratagem"}, []string{"spell_reflect", "spell_reflect_2"})
		r.skill("s", "confuse", "d")
		assert.Equal(t, x.Ints("reflect_d"), v6cSt(r, "d", "confusion"))
		assert.Equal(t, x.Ints("reflect_s"), v6cSt(r, "s", "confusion"), "반계 2단계: 시전자에게 되돌림")
	})
}

func TestV6C_ConfusionDebate(t *testing.T) {
	t.Run("C-confusion_debate-1", func(t *testing.T) {
		x := v6Expect(t, "C-confusion_debate-1")
		h := v6cSchemers(t, []string{"stratagem", "confusion_debate"}, nil)
		assert.InDelta(t, x.Float("hit_chance"), h.hitChance("s", "d", "confuse"), 1e-9)
		h.pin(rollSpellHit, 99)
		h.skill("s", "confuse", "d")
		assert.Equal(t, x.Ints("confusion"), v6cSt(h, "d", "confusion"))
	})

	t.Run("C-confusion_debate-2", func(t *testing.T) {
		x := v6Expect(t, "C-confusion_debate-2")
		h := v6cSchemers(t, []string{"stratagem", "stratagem_2", "confusion_debate"}, nil)
		assert.InDelta(t, x.Float("great_hit_chance"), h.hitChance("s", "d", "great_confusion"), 1e-9, "십자 대혼란은 확정이 아니다")
		h.pin(rollSpellHit, x.Int("roll"))
		h.skill("s", "great_confusion", "d")
		assert.Equal(t, x.Ints("confusion"), v6cSt(h, "d", "confusion"))
	})

	t.Run("C-confusion_debate-3", func(t *testing.T) {
		x := v6Expect(t, "C-confusion_debate-3")
		for name, dTraits := range map[string][]string{"insight": {"insight"}, "strict_order": {"strict_order"}, "ward_magic": nil} {
			v := x.Sub(name)
			h := v6cSchemers(t, []string{"stratagem", "confusion_debate"}, dTraits)
			if name == "ward_magic" {
				h.status("d", "ward_magic", 2, 0)
			}
			assert.InDelta(t, v.Float("hit_chance"), h.hitChance("s", "d", "confuse"), 1e-9, name)
			h.skill("s", "confuse", "d")
			assert.Equal(t, v.Ints("confusion"), v6cSt(h, "d", "confusion"), name)
			assert.Equal(t, v.Ints("ward_magic"), v6cSt(h, "d", "ward_magic"), name)
		}
	})
}

func TestV6C_Liaolai(t *testing.T) {
	t.Run("C-liaolai-1", func(t *testing.T) {
		x := v6Expect(t, "C-liaolai-1")
		h := v6cPair(t, []string{"liaolai"}, nil)
		h.status("a", "sure_crit", 1, 0)
		B := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("a", "liaolai") })
		bs := v6cLanded(t, h.blows(h.attack("a", "d"), "a", "d"))
		require.True(t, bs[0].Crit)
		v6cKs(t, bs, B, []float64{x.Float("crit_k")}, []int{x.Int("at100")})
		assert.Equal(t, x.Ints("confusion"), v6cSt(h, "d", "confusion"))
	})

	t.Run("C-liaolai-2", func(t *testing.T) {
		x := v6Expect(t, "C-liaolai-2")
		h := v6cPair(t, []string{"liaolai"}, nil)
		v6cLanded(t, h.blows(h.attack("a", "d"), "a", "d"))
		assert.Equal(t, x.Ints("plain_confusion"), v6cSt(h, "d", "confusion"), "치명이 아니면 없음")

		s := v6Arena(t)
		v6cCaster(s, 3, 6, "fire", "firecraft", "liaolai")
		s.place("d", v6Unit{Side: "enemy", X: 5, Y: 6})
		s.sure()
		bs := v6cLanded(t, s.blows(s.skill("s", "scorch", "d"), "s", "d"))
		require.True(t, bs[0].Crit, "화공: 화계 확정 치명")
		assert.Equal(t, x.Ints("spell_confusion"), v6cSt(s, "d", "confusion"), "책략 치명에는 없음")
	})

	t.Run("C-liaolai-3", func(t *testing.T) {
		x := v6Expect(t, "C-liaolai-3")
		for name, dTraits := range map[string][]string{"diamond": {"diamond", "diamond_2"}, "strict_order": {"strict_order"}} {
			v := x.Sub(name)
			h := v6cPair(t, []string{"liaolai"}, dTraits)
			h.status("a", "sure_crit", 1, 0)
			bs := h.blows(h.attack("a", "d"), "a", "d")
			require.Len(t, bs, 1)
			assert.Equal(t, v.Bool("missed"), bs[0].Miss, name)
			assert.Equal(t, v.Ints("confusion"), v6cSt(h, "d", "confusion"), name)
		}
	})
}

func TestV6C_SpellReflect(t *testing.T) {
	// s (서생, 화계) at (2,6) scorches d (5,6).
	reflect := func(t *testing.T, sTraits, dTraits []string) *v6H {
		t.Helper()
		h := v6Arena(t)
		v6cCaster(h, 2, 6, sTraits...)
		h.place("d", v6Unit{Side: "enemy", X: 5, Y: 6, Traits: dTraits})
		h.sure()
		return h
	}

	t.Run("C-spell_reflect-1", func(t *testing.T) {
		x := v6Expect(t, "C-spell_reflect-1")
		h := reflect(t, []string{"fire"}, []string{"spell_reflect"})
		strip := func(f *v6H) { f.forget("d", "spell_reflect") }
		Bs, Bd := h.baseWithout("s", "d", "scorch", strip), h.baseWithout("d", "s", "scorch", strip)
		r := h.skill("s", "scorch", "d")
		v6cKs(t, v6cLanded(t, h.blows(r, "s", "d")), Bs, []float64{x.Float("k")}, []int{x.Int("at100")})
		v6cKs(t, v6cLanded(t, h.blows(r, "d", "s")), Bd, []float64{x.Float("reflected_k")}, []int{x.Int("reflected_at100")})
	})

	t.Run("C-spell_reflect-2", func(t *testing.T) {
		x := v6Expect(t, "C-spell_reflect-2")
		c := reflect(t, []string{"fire"}, []string{"spell_reflect"})
		c.status("d", "confusion", 2, 0)
		assert.Len(t, c.blows(c.skill("s", "scorch", "d"), "d", "s"), x.Int("confused_reflections"), "혼란이면 반계 없음")

		p := reflect(t, []string{"fire", "spell_reflect"}, []string{"spell_reflect"})
		r := p.skill("s", "scorch", "d")
		assert.Len(t, p.blows(r, "d", "s"), x.Int("pingpong_d_to_s"), "되돌린 책략은 다시 반사되지 않는다")
		assert.Len(t, p.blows(r, "s", "d"), x.Int("pingpong_s_to_d"))

		m := v6cSchemers(t, []string{"stratagem"}, []string{"spell_reflect"})
		m.skill("s", "confuse", "d")
		assert.Equal(t, x.Ints("stage1_status_d"), v6cSt(m, "d", "confusion"), "1단계는 상태이상 책략을 되돌리지 않는다")
		assert.Equal(t, x.Ints("stage1_status_s"), v6cSt(m, "s", "confusion"))
	})

	t.Run("C-spell_reflect-3", func(t *testing.T) {
		x := v6Expect(t, "C-spell_reflect-3")
		h := reflect(t, []string{"fire", "insight"}, []string{"spell_reflect"})
		hp := h.unit("s").HP
		r := h.skill("s", "scorch", "d")
		bs := h.blows(r, "d", "s")
		require.Len(t, bs, x.Int("reflected_blows"))
		assert.Equal(t, x.Bool("reflected_missed"), bs[0].Miss, "되돌린 책략도 간파가 막는다")
		assert.Equal(t, x.Int("s_hp_lost"), hp-h.unit("s").HP)
	})
}
