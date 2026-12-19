
package core

// 영역 E: 부관 공유(부관임명·용인술)와 능력치 증가(순발력 증가). 기대값 testdata/v6/expected-E.json.

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestV6E_DeputyAppoint(t *testing.T) {
	t.Run("E-deputy_appoint-1", func(t *testing.T) {
		x := v6Expect(t, "E-deputy_appoint-1")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6})
		h.place("b", v6Unit{X: 9, Y: 9, Stats: v6eTen, Traits: []string{"diagonal", "relief"}})
		appoint := Command{Kind: "deputy", Actor: "a", Target: "b"}
		v6eRefused(t, v6ePrep(h, appoint)[0], x.Str("refusal"), "부관임명 없이")
		assert.Empty(t, h.char("a").Deputy)
		h.learn("a", "deputy_appoint")
		require.NoError(t, v6ePrep(h, appoint)[0])
		assert.Equal(t, x.Str("deputy"), h.char("a").Deputy)
		v6eSubset(t, h.traitsOf("a"), x.Strs("shared_traits"), "부관 특성 공유")
		v6eSubset(t, h.skillsOf("a"), x.Strs("shared_skills"), "부관 특성이 여는 기술")
	})

	t.Run("E-deputy_appoint-2", func(t *testing.T) {
		x := v6Expect(t, "E-deputy_appoint-2")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"deputy_appoint", "brace_prep"},
			Deputy: &v6Unit{Stats: v6eTen, Traits: []string{"brace_prep", "brace_prep_2", "diagonal", "venom", "plunder", "close_shot", "versatile", "taoism"}}})
		got := h.traitsOf("a")
		v6eSubset(t, got, x.Strs("has"), "서로 다른 특성은 전부")
		v6eHasNone(t, got, x.Strs("lacks"), "같은 무리는 최고 단계 하나")
	})

	t.Run("E-deputy_appoint-3", func(t *testing.T) {
		x := v6Expect(t, "E-deputy_appoint-3")
		mk := func(deputy bool) *v6H {
			h := v6Arena(t)
			a := v6Unit{X: 5, Y: 6, Traits: []string{"deputy_appoint"}}
			if deputy {
				a.Deputy = &v6Unit{Stats: v6eTen, Equip: []string{"xuanyuan_sword", "jehwang_armor", "mengde_book"}}
			}
			h.place("a", a)
			h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6})
			h.sure()
			return h
		}
		h, c := mk(true), mk(false)
		v6eHasNone(t, h.traitsOf("a"), x.Strs("lacks"), "부관 장비 특성")
		assert.Equal(t, c.maxHP("a"), h.maxHP("a"), "제황갑(부관) — 최대 병력 그대로")
		assert.Equal(t, c.stats("a").Recovery, h.stats("a").Recovery, "맹덕신서(부관) — 회복 그대로")
		assert.Equal(t, c.critChance("a", "d", ""), h.critChance("a", "d", ""), "헌원검(부관) — 치명 확정 없음")
		assert.Less(t, h.critChance("a", "d", ""), x.Float("forced_chance"))
		b := v6eOne(t, h, h.attack("a", "d"), "a", "d")
		assert.Equal(t, x.Bool("crit"), b.Crit)
	})

	t.Run("E-deputy_appoint-4", func(t *testing.T) {
		x := v6Expect(t, "E-deputy_appoint-4")
		run := func(onDeputy bool) *v6H {
			h := v6Arena(t)
			a := v6Unit{Class: "scholar", X: 5, Y: 6, Traits: []string{"deputy_appoint"}, Deputy: &v6Unit{Class: "scholar", Stats: v6eTen}}
			if onDeputy {
				a.Deputy.Equip = []string{"crane_robe_2"}
			} else {
				a.Equip = []string{"crane_robe_2"}
			}
			h.place("a", a)
			h.place("b", v6Unit{X: 6, Y: 6})
			h.place("c", v6Unit{X: 6, Y: 7})
			for _, id := range []string{"a", "b", "c"} {
				h.clearStatus(id)
			}
			h.nextOwnTurn()
			return h
		}
		v6eStatuses(t, run(true), x.Sub("deputy_worn"), "부관이 학창의·강")
		v6eStatuses(t, run(false), x.Sub("leader_worn"), "주장이 학창의·강")
	})

	t.Run("E-deputy_appoint-5", func(t *testing.T) {
		x := v6Expect(t, "E-deputy_appoint-5")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"deputy_appoint"},
			Deputy: &v6Unit{Class: "scholar", Stats: v6eTen, Traits: []string{"lone_warrior"}}})
		h.place("d", v6Unit{Side: "enemy", X: 12, Y: 6})
		base := func(g *v6H) float64 {
			f := g.fork()
			f.forget("a_dep", "lone_warrior")
			return float64(f.stats("a").Attack)
		}
		assert.Equal(t, v6Floor(base(h), x.Float("alone_k")), h.stats("a").Attack, "주장 주변 8칸에 아군 없음")
		h.place("b", v6Unit{X: 6, Y: 7})
		assert.Equal(t, v6Floor(base(h), x.Float("with_ally_k")), h.stats("a").Attack, "주장 옆에 아군")
		assert.Contains(t, h.skillsOf("a"), x.Str("free_skill"), "부관(서생 계통)의 무료 화계")
	})

	t.Run("E-deputy_appoint-6", func(t *testing.T) {
		x := v6Expect(t, "E-deputy_appoint-6")
		guan, zhuge := v6eSix(t, x.Ints("leader_stats")), v6eSix(t, x.Ints("deputy_stats"))
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "royal_guard", Stats: guan, X: 5, Y: 6, Traits: []string{"deputy_appoint"},
			Deputy: &v6Unit{Class: "strategist", Stats: zhuge}})
		c := v6Arena(t)
		c.place("a", v6Unit{Class: "royal_guard", Stats: guan, X: 5, Y: 6, Traits: []string{"deputy_appoint"}})
		assert.Equal(t, v6eSix(t, x.Ints("attrs")), v6eAttrs(h, "a"))
		assert.Equal(t, x.Int("max_mp"), h.stats("a").MaxMP)
		assert.Equal(t, x.Int("recovery"), h.stats("a").Recovery)
		assert.Equal(t, x.Int("control_recovery"), c.stats("a").Recovery)
		assert.Equal(t, x.Int("mind"), h.stats("a").Mind, "반영 지력 98.53(내림 전)으로 계산")
		assert.Equal(t, x.Int("control_mind"), c.stats("a").Mind)
	})

	t.Run("E-deputy_appoint-7", func(t *testing.T) {
		x := v6Expect(t, "E-deputy_appoint-7")
		all := x.Strs("exhort_skills")
		skills := func(item string, onDeputy bool) []string {
			h := v6Arena(t)
			a := v6Unit{X: 5, Y: 6, Traits: []string{"deputy_appoint"}, Deputy: &v6Unit{Stats: v6eTen}}
			if onDeputy {
				a.Deputy.Equip = []string{item}
			} else {
				a.Equip = []string{item}
			}
			h.place("a", a)
			return h.skillsOf("a")
		}
		v6eHasNone(t, skills("tactics_primer_3", true), all, "부관이 병법입문·극")
		worn := x.Sub("worn")
		for _, item := range []string{"tactics_primer_3", "tactics_primer_2", "tactics_primer"} {
			got, want := skills(item, false), worn.Strs(item)
			for _, s := range all {
				assert.Equal(t, contains(want, s), contains(got, s), "%s: %s", item, s)
			}
		}
	})
}

func TestV6E_Benevolence(t *testing.T) {
	blend := func(t *testing.T, id string) {
		x := v6Expect(t, id)
		leader := v6Unit{Class: x.Str("leader_class"), Stats: v6eSix(t, x.Ints("leader_stats")), X: 5, Y: 6,
			Traits: x.Strs("leader_traits"), Equip: x.Strs("leader_equip"),
			Deputy: &v6Unit{Stats: v6eSix(t, x.Ints("deputy_stats")), Traits: x.Strs("deputy_traits")}}
		h := v6Arena(t)
		h.place("a", leader)
		assert.Equal(t, v6eSix(t, x.Ints("attrs")), v6eAttrs(h, "a"))
		if x.Has("control_attrs") {
			c := v6Arena(t)
			v6eBare(c, x.Strs("leader_equip")...)
			c.place("a", leader)
			assert.Equal(t, v6eSix(t, x.Ints("control_attrs")), v6eAttrs(c, "a"), "대조: 장비 특성 없음")
		}
	}
	t.Run("E-benevolence-1", func(t *testing.T) { blend(t, "E-benevolence-1") })
	t.Run("E-benevolence-2", func(t *testing.T) { blend(t, "E-benevolence-2") })
	t.Run("E-benevolence-3", func(t *testing.T) { blend(t, "E-benevolence-3") })
	t.Run("E-benevolence-4", func(t *testing.T) { blend(t, "E-benevolence-4") })
}

func TestV6E_AgilityIncrease(t *testing.T) {
	agility := func(h *v6H, strip func(f *v6H)) float64 {
		f := h.fork()
		strip(f)
		return float64(f.stats("a").Agility)
	}
	t.Run("E-agility_increase-1", func(t *testing.T) {
		x := v6Expect(t, "E-agility_increase-1")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"agility_increase"}})
		B := agility(h, func(f *v6H) { f.forget("a", "agility_increase") })
		assert.Equal(t, v6Floor(B, x.Float("k")), h.stats("a").Agility)
		assert.Equal(t, x.Int("at343"), v6Floor(343, x.Float("k")))
	})

	t.Run("E-agility_increase-2", func(t *testing.T) {
		x := v6Expect(t, "E-agility_increase-2")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"deputy_appoint", "agility_increase"},
			Deputy: &v6Unit{Stats: v6eTen, Traits: []string{"agility_increase"}}})
		B := agility(h, func(f *v6H) { f.forget("a", "agility_increase"); f.forget("a_dep", "agility_increase") })
		assert.Equal(t, v6Floor(B, x.Float("k")), h.stats("a").Agility, "주장·부관 합산 폐지")
	})

	t.Run("E-agility_increase-3", func(t *testing.T) {
		x := v6Expect(t, "E-agility_increase-3").Sub("variants")
		for _, name := range x.Keys() {
			v := x.Sub(name)
			h := v6Arena(t)
			h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"agility_increase"}})
			h.status("a", "agility", 3, v.Int("status"))
			B := agility(h, func(f *v6H) { f.forget("a", "agility_increase"); f.unstatus("a", "agility") })
			assert.Equal(t, v6Floor(B, v.Float("k")), h.stats("a").Agility, name)
			assert.Equal(t, v.Int("at343"), v6Floor(343, v.Float("k")), name)
		}
	})
}
