
package core

// 영역 E: 장비 전용 특성(풍채·윤건·신서·명상·천명·제황·회심·횡베기·봉격/봉책/부동 공격·백보천양·콩주머니·
// 회피율보조·원거리피해감소)과 명가. 장비 전용 특성은 실제 장비(equipment.json)를 입혀 시험하고, 대조는
// 같은 장비의 특성만 뺀 사본(v6eBare)으로 잰다. 기대값 testdata/v6/expected-E.json.

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestV6E_HPScale(t *testing.T) {
	t.Run("E-silk_grace-1", func(t *testing.T) {
		x := v6Expect(t, "E-silk_grace-1")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "scholar", X: 5, Y: 6, Equip: []string{"silk_robe"}})
		assert.Equal(t, x.Int("charm"), v6eAttrs(h, "a")[5])
		c := v6Arena(t)
		v6eBare(c, "silk_robe")
		c.place("a", v6Unit{Class: "scholar", Stats: [6]int{50, 50, 50, 50, 50, x.Int("charm")}, X: 5, Y: 6, Equip: []string{"silk_robe"}})
		assert.Equal(t, c.maxHP("a"), h.maxHP("a"), "매력 +10 = 매력 60인 같은 장수의 최대 병력")
		p := v6Arena(t)
		v6eBare(p, "silk_robe")
		p.place("a", v6Unit{Class: "scholar", X: 5, Y: 6, Equip: []string{"silk_robe"}})
		assert.Less(t, p.maxHP("a"), h.maxHP("a"), "특성 없는 비단 도포보다 크다")
	})

	t.Run("E-silk_grace-2", func(t *testing.T) {
		x := v6Expect(t, "E-silk_grace-2")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "scholar", X: 5, Y: 6, Traits: []string{"deputy_appoint"},
			Deputy: &v6Unit{Class: "scholar", Stats: v6eSix(t, x.Ints("deputy_stats")), Equip: []string{"silk_robe"}}})
		assert.Equal(t, v6eSix(t, x.Ints("attrs")), v6eAttrs(h, "a"), "부관 매력 55 그대로(풍채 미공유)")
		assert.NotContains(t, h.traitsOf("a"), "silk_grace")
	})

	t.Run("E-silk_grace-3", func(t *testing.T) {
		x := v6Expect(t, "E-silk_grace-3")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "scholar", X: 5, Y: 6, Traits: []string{"noble_house"}, Equip: []string{"silk_robe"}})
		c := v6Arena(t)
		v6eBare(c, "silk_robe")
		c.place("a", v6Unit{Class: "scholar", Stats: [6]int{50, 50, 50, 50, 50, x.Int("charm")}, X: 5, Y: 6, Equip: []string{"silk_robe"}})
		assert.Equal(t, v6Floor(float64(c.maxHP("a")), x.Float("hp_k")), h.maxHP("a"))
	})

	t.Run("E-noble_house-1", func(t *testing.T) {
		x := v6Expect(t, "E-noble_house-1")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"noble_house"}})
		f := h.fork()
		f.forget("a", "noble_house")
		assert.Equal(t, v6Floor(float64(f.maxHP("a")), x.Float("hp_k")), h.maxHP("a"))
		assert.Equal(t, x.Int("at2000"), v6Floor(2000, x.Float("hp_k")))
	})

	t.Run("E-noble_house-2", func(t *testing.T) {
		x := v6Expect(t, "E-noble_house-2")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"deputy_appoint"},
			Deputy: &v6Unit{Stats: v6eTen, Traits: []string{"noble_house"}, Equip: []string{"jehwang_armor"}}})
		c := v6Arena(t)
		c.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"deputy_appoint"}})
		assert.Equal(t, v6Floor(float64(c.maxHP("a")), x.Float("hp_k")), h.maxHP("a"), "부관이 배운 명가만, 부관의 제황갑은 빼고")
		v6eSubset(t, h.traitsOf("a"), []string{"noble_house"}, "명가 공유")
		assert.NotContains(t, h.traitsOf("a"), "imperial_hp")
	})

	t.Run("E-noble_house-3", func(t *testing.T) {
		x := v6Expect(t, "E-noble_house-3")
		h := v6Arena(t)
		h.place("a", v6Unit{Level: 30, X: 5, Y: 6})
		h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: []string{"noble_house", "iron_armor"}})
		h.sure()
		maxD := h.maxHP("d")
		B := h.rawDamage("a", "d", "")
		limit := float64(maxD) * x.Float("bulwark")
		require.Greater(t, B, limit, "준비: 한 타격이 명가로 커진 철갑 기준을 넘는다")
		f := h.fork()
		f.forget("d", "noble_house")
		assert.Equal(t, v6Floor(float64(f.maxHP("d")), x.Float("hp_k")), maxD)
		b := v6eOne(t, h, h.attack("a", "d"), "a", "d")
		assert.Equal(t, v6Floor(limit+(B-limit)/2, 1), b.Damage, "철갑: 최대 병력(명가 반영)×0.2 위를 반감")
	})

	t.Run("E-imperial_hp-1", func(t *testing.T) {
		x := v6Expect(t, "E-imperial_hp-1")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Equip: []string{"jehwang_armor"}})
		c := v6Arena(t)
		v6eBare(c, "jehwang_armor")
		c.place("a", v6Unit{X: 5, Y: 6, Equip: []string{"jehwang_armor"}})
		assert.Equal(t, v6Floor(float64(c.maxHP("a")), x.Float("hp_k")), h.maxHP("a"))
	})

	t.Run("E-imperial_hp-2", func(t *testing.T) {
		x := v6Expect(t, "E-imperial_hp-2")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"deputy_appoint"}, Deputy: &v6Unit{Stats: v6eTen, Equip: []string{"jehwang_armor"}}})
		c := v6Arena(t)
		c.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"deputy_appoint"}})
		assert.Equal(t, v6Floor(float64(c.maxHP("a")), x.Float("hp_k")), h.maxHP("a"))
	})

	t.Run("E-imperial_hp-3", func(t *testing.T) {
		x := v6Expect(t, "E-imperial_hp-3")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"noble_house"}, Equip: []string{"jehwang_armor"}})
		c := v6Arena(t)
		v6eBare(c, "jehwang_armor")
		c.place("a", v6Unit{X: 5, Y: 6, Equip: []string{"jehwang_armor"}})
		assert.Equal(t, v6Floor(float64(c.maxHP("a")), x.Float("hp_k")), h.maxHP("a"), "제황 1.0 + 명가 0.5 합산")
	})
}

func TestV6E_ManaGear(t *testing.T) {
	bare := func(h *v6H, id string) Stats {
		f := h.fork()
		f.char(id).Equipment = map[string]string{}
		return f.stats(id)
	}
	t.Run("E-silk_kerchief-1", func(t *testing.T) {
		x := v6Expect(t, "E-silk_kerchief-1")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Equip: []string{"zhuge_kerchief"}})
		assert.Equal(t, bare(h, "a").MaxMP+x.Int("max_mp_plus"), h.stats("a").MaxMP)
	})

	t.Run("E-silk_kerchief-2", func(t *testing.T) {
		x := v6Expect(t, "E-silk_kerchief-2")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"deputy_appoint"}, Deputy: &v6Unit{Stats: v6eTen, Equip: []string{"zhuge_kerchief"}}})
		c := v6Arena(t)
		c.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"deputy_appoint"}})
		assert.Equal(t, c.stats("a").MaxMP, h.stats("a").MaxMP, "부관의 제갈건")

		w := v6Arena(t)
		w.place("a", v6Unit{X: 5, Y: 6, Equip: []string{"zhuge_kerchief"}})
		old := bare(w, "a").MaxMP
		w.setMP("a", old+x.Int("start_over_old_max"))
		w.nextOwnTurn()
		assert.Equal(t, old+x.Int("max_mp_plus"), w.unit("a").MP, "회복은 새 상한(+30)까지")
	})

	t.Run("E-silk_kerchief-3", func(t *testing.T) {
		x := v6Expect(t, "E-silk_kerchief-3")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"mp_attack"}, Equip: []string{"zhuge_kerchief"}})
		top := h.stats("a").MaxMP
		assert.Equal(t, bare(h, "a").MaxMP+x.Int("max_mp_plus"), top)
		h.setMP("a", top)
		f := h.fork()
		f.forget("a", "mp_attack")
		A := float64(f.stats("a").Attack)
		assert.Equal(t, v6Floor(A, 1+x.Float("per_point")*float64(top)), h.stats("a").Attack, "공격 계수 1 + 0.0025×P, P = 최대 병법치(+30 포함)")
		assert.InDelta(t, x.Float("kerchief_share"), x.Float("per_point")*float64(x.Int("max_mp_plus")), 1e-12)
	})

	t.Run("E-mengde_notes-1", func(t *testing.T) {
		x := v6Expect(t, "E-mengde_notes-1")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Equip: []string{"mengde_book"}})
		ctrl := bare(h, "a").Recovery
		assert.Equal(t, ctrl+x.Int("recovery_plus"), h.stats("a").Recovery)
		h.setMP("a", 0)
		h.nextOwnTurn()
		assert.Equal(t, min(h.stats("a").MaxMP, ctrl+x.Int("recovery_plus")), h.unit("a").MP)
	})

	t.Run("E-mengde_notes-2", func(t *testing.T) {
		x := v6Expect(t, "E-mengde_notes-2")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"deputy_appoint"}, Deputy: &v6Unit{Stats: v6eTen, Equip: []string{"mengde_book"}}})
		c := v6Arena(t)
		c.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"deputy_appoint"}})
		assert.Equal(t, c.stats("a").Recovery+x.Int("recovery_plus"), h.stats("a").Recovery)
	})

	t.Run("E-mengde_notes-3", func(t *testing.T) {
		x := v6Expect(t, "E-mengde_notes-3")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"deputy_appoint"}, Equip: []string{"mengde_book"},
			Deputy: &v6Unit{Stats: v6eTen, Traits: []string{"foresight", "foresight_2"}}})
		f := h.fork()
		f.char("a").Equipment = map[string]string{}
		f.forget("a_dep", "foresight", "foresight_2")
		ctrl := f.stats("a").Recovery
		assert.Equal(t, ctrl+x.Int("recovery_plus"), h.stats("a").Recovery, "신서 +10 + 군략 2단계 +10")
		assert.Equal(t, v6Floor(float64(h.stats("a").MaxMP), x.Float("start_share")), h.unit("a").MP, "부관의 군략: 주장 병법치 절반으로 시작")
	})
}

func TestV6E_Meditate(t *testing.T) {
	setup := func(t *testing.T, traits ...string) *v6H {
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: traits, Equip: []string{"sanlue"}})
		h.setMP("a", 0)
		return h
	}
	t.Run("E-meditate_art-1", func(t *testing.T) {
		x := v6Expect(t, "E-meditate_art-1")
		h := setup(t)
		maxHP, maxMP := h.maxHP("a"), h.stats("a").MaxMP
		require.Contains(t, h.skillsOf("a"), x.Str("skill"))
		h.skill("a", x.Str("skill"), "a")
		assert.Equal(t, maxHP-v6eCeil(maxHP, x.Float("hp_share")), h.unit("a").HP)
		assert.Equal(t, v6eFloorPct(maxMP, x.Float("mp_share")), h.unit("a").MP)
	})

	t.Run("E-meditate_art-2", func(t *testing.T) {
		x := v6Expect(t, "E-meditate_art-2")
		h := setup(t)
		cost := v6eCeil(h.maxHP("a"), x.Float("hp_share"))
		h.setHP("a", cost)
		_, err := h.try(Command{Kind: "skill", Actor: "a", Skill: x.Str("skill"), Target: "a"})
		v6eRefused(t, err, x.Str("refusal"), "남은 병력 = 비용")
		g := setup(t)
		g.setHP("a", cost+1)
		g.skill("a", x.Str("skill"), "a")
		assert.Equal(t, x.Int("hp_left"), g.unit("a").HP)
		m := setup(t)
		top := m.stats("a").MaxMP
		m.setMP("a", top-x.Int("mp_room"))
		m.skill("a", x.Str("skill"), "a")
		assert.Equal(t, top, m.unit("a").MP, "최대 병법치까지만")
	})

	t.Run("E-meditate_art-3", func(t *testing.T) {
		x := v6Expect(t, "E-meditate_art-3")
		h := setup(t, "reprisal")
		h.skill("a", x.Str("skill"), "a")
		assert.Equal(t, x.Ints("reprisal"), v6eSt(h, "a", "reprisal"), "명상 병력 비용은 보복 피격이 아니다")
		g := setup(t, "fighting_spirit")
		maxMP := g.stats("a").MaxMP
		g.skill("a", x.Str("skill"), "a")
		assert.Equal(t, v6eFloorPct(maxMP, x.Float("mp_share")), g.unit("a").MP, "투지 +10 없음")
	})
}

func TestV6E_HeavenMandate(t *testing.T) {
	turn := func(h *v6H, ids ...string) {
		for _, id := range ids {
			h.clearStatus(id)
		}
		h.nextOwnTurn()
	}
	t.Run("E-heaven_mandate-1", func(t *testing.T) {
		x := v6Expect(t, "E-heaven_mandate-1")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Equip: []string{"imperial_seal"}})
		h.place("b", v6Unit{X: 6, Y: 7})
		h.place("c", v6Unit{X: 7, Y: 6})
		turn(h, "a", "b", "c")
		v6eStatuses(t, h, x.Sub("after"), "옥새")
	})

	t.Run("E-heaven_mandate-2", func(t *testing.T) {
		x := v6Expect(t, "E-heaven_mandate-2")
		h := v6Arena(t)
		h.place("a1", v6Unit{X: 5, Y: 6, Equip: []string{"imperial_seal"}})
		h.place("a2", v6Unit{X: 7, Y: 6, Equip: []string{"imperial_seal"}})
		h.place("b", v6Unit{X: 6, Y: 6})
		h.place("e", v6Unit{Side: "enemy", X: 5, Y: 5})
		turn(h, "a1", "a2", "b", "e")
		v6eStatuses(t, h, x.Sub("after"), "옥새 둘")
	})

	t.Run("E-heaven_mandate-3", func(t *testing.T) {
		x := v6Expect(t, "E-heaven_mandate-3")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Equip: []string{"imperial_seal", "tangni_armor_2"}})
		h.place("b", v6Unit{X: 6, Y: 6})
		h.place("c", v6Unit{X: 6, Y: 7})
		turn(h, "a", "b", "c")
		v6eStatuses(t, h, x.Sub("after"), "옥새 + 당예개갑·강")
	})

	t.Run("E-heaven_mandate-4", func(t *testing.T) {
		x := v6Expect(t, "E-heaven_mandate-4")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Equip: []string{"imperial_seal"}})
		h.place("b", v6Unit{X: 6, Y: 6})
		h.clearStatus("a")
		h.clearStatus("b")
		h.debuff("b", "attack")
		h.nextOwnTurn()
		v6eStatuses(t, h, x.Sub("after"), "공격력 약화와 상쇄")
	})

	t.Run("E-heaven_mandate-5", func(t *testing.T) {
		x := v6Expect(t, "E-heaven_mandate-5")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"virtue"}, Equip: []string{"imperial_seal"}})
		h.place("b", v6Unit{X: 6, Y: 6})
		h.place("c", v6Unit{X: 7, Y: 6})
		turn(h, "a", "b", "c")
		v6eStatuses(t, h, x.Sub("after"), "천명은 인덕으로 퍼지지 않는다")
	})
}

func TestV6E_CertainCrit(t *testing.T) {
	t.Run("E-resolve_strike-1", func(t *testing.T) {
		x := v6Expect(t, "E-resolve_strike-1")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Equip: []string{"xuanyuan_sword"}})
		h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.sure()
		B := h.rawDamage("a", "d", "")
		b := v6eOne(t, h, h.attack("a", "d"), "a", "d")
		assert.Equal(t, x.Bool("crit"), b.Crit)
		assert.Equal(t, v6Floor(B, x.Float("first_k")), b.Damage)
		assert.Equal(t, x.Int("at100"), v6Floor(100, x.Float("first_k")))
	})

	t.Run("E-resolve_strike-2", func(t *testing.T) {
		x := v6Expect(t, "E-resolve_strike-2")
		h := v6Arena(t)
		// a: 민첩 120(연타 자연분 > 0), 매력 100(d의 반격과 공격을 버틴다). d: Lv30 매력 100(두 타를 버틴다).
		h.place("a", v6Unit{Stats: [6]int{50, 50, 50, 120, 50, 100}, X: 5, Y: 6, Equip: []string{"xuanyuan_sword"}})
		h.place("d", v6Unit{Side: "enemy", Level: 30, Stats: [6]int{50, 50, 50, 50, 50, 100}, X: 6, Y: 6})
		h.sure()
		h.pin(rollDouble, 0)
		B := h.rawDamage("a", "d", "")
		bs := h.blows(h.attack("a", "d"), "a", "d")
		require.Len(t, bs, 2)
		assert.True(t, bs[0].Crit && bs[1].Crit, "두 타 모두 치명: %+v", bs)
		assert.Equal(t, v6Floor(B, x.Float("first_k")), bs[0].Damage)
		assert.Equal(t, v6Floor(B, x.Float("second_k")), bs[1].Damage, "둘째 타 치명 0.5 + 0.5")
		h.pin(rollDouble, 99)
		h.endSide()
		Bc := h.rawDamage("a", "d", "")
		cs := h.blows(h.attack("d", "a"), "a", "d")
		require.Positive(t, h.unit("a").HP, "준비: a가 살아 반격한다")
		require.Len(t, cs, 1, "a의 반격")
		assert.True(t, cs[0].Crit)
		assert.Equal(t, v6Floor(Bc, x.Float("counter_k")), cs[0].Damage, "반격 치명 0.5 + 0.5")
		assert.Equal(t, x.Ints("at100"), []int{v6Floor(100, x.Float("first_k")), v6Floor(100, x.Float("second_k")), v6Floor(100, x.Float("counter_k"))})
	})

	t.Run("E-resolve_strike-3", func(t *testing.T) {
		x := v6Expect(t, "E-resolve_strike-3")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Equip: []string{"xuanyuan_sword"}})
		h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: []string{"diamond", "diamond_2"}})
		h.sure()
		hp := h.unit("d").HP
		b := v6eOne(t, h, h.attack("a", "d"), "a", "d")
		assert.Equal(t, x.Bool("miss"), b.Miss, "금강 2단계: 확정 치명 타격은 빗나감")
		assert.Equal(t, x.Int("damage"), b.Damage)
		assert.Equal(t, hp, h.unit("d").HP)
	})

	t.Run("E-resolve_strike-4", func(t *testing.T) {
		x := v6Expect(t, "E-resolve_strike-4")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "scholar", X: 5, Y: 6, Traits: []string{"versatile", "fire"}, Equip: []string{"xuanyuan_sword"}})
		h.place("d1", v6Unit{Side: "enemy", X: 7, Y: 6})
		h.place("d2", v6Unit{Side: "enemy", X: 5, Y: 8, Traits: []string{"fire_star"}})
		h.sure()
		h.setMP("a", 99)
		Bs := h.rawDamage("a", "d1", "scorch")
		b := v6eOne(t, h, h.skill("a", "scorch", "d1"), "a", "d1")
		assert.True(t, b.Crit, "공격 책략도 확정 치명")
		assert.Equal(t, v6Floor(Bs, x.Float("spell_k")), b.Damage)
		h.nextOwnTurn()
		h.setMP("a", 99)
		hp := h.unit("d2").HP
		r := h.skill("a", "scorch", "d2")
		assert.Empty(t, h.events(r, "critical"), "화덕성군: 치명 없음")
		assert.Equal(t, hp, h.unit("d2").HP, "화덕성군: 피해 0")
		assert.Equal(t, x.Str("d2_cell"), h.cell(5, 8), "화덕성군: 흔적 없음")
	})
}

func TestV6E_QinggangEdge(t *testing.T) {
	t.Run("E-qinggang_edge-1", func(t *testing.T) {
		x := v6Expect(t, "E-qinggang_edge-1")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Equip: []string{"qinggang_sword"}})
		h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.place("s1", v6Unit{Side: "enemy", X: 5, Y: 5})
		h.place("s2", v6Unit{Side: "enemy", X: 6, Y: 7})
		h.sure()
		B := map[string]float64{}
		for _, id := range []string{"d", "s1", "s2"} {
			B[id] = h.rawDamage("a", id, "")
		}
		r := h.attack("a", "d")
		assert.Equal(t, v6Floor(B["d"], 1), v6eOne(t, h, r, "a", "d").Damage)
		for _, id := range []string{"s1", "s2"} {
			assert.Equal(t, v6Floor(B[id], x.Float("share")), v6eOne(t, h, r, "a", id).Damage, id)
		}
		assert.Equal(t, x.Int("at100"), v6Floor(100, x.Float("share")))
	})

	t.Run("E-qinggang_edge-2", func(t *testing.T) {
		x := v6Expect(t, "E-qinggang_edge-2")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Equip: []string{"qinggang_sword"}})
		h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.place("s3", v6Unit{Side: "enemy", X: 4, Y: 5})
		h.place("s4", v6Unit{Side: "enemy", X: 5, Y: 7})
		h.place("s5", v6Unit{Side: "enemy", X: 4, Y: 6})
		h.sure()
		B4 := h.rawDamage("a", "s4", "")
		r := h.attack("a", "d")
		for _, id := range x.Strs("untouched") {
			assert.Empty(t, h.blows(r, "a", id), "자기 뒤쪽 %s", id)
		}
		assert.Equal(t, v6Floor(B4, x.Float("share")), v6eOne(t, h, r, "a", "s4").Damage, "옆 칸(대상 쪽 90°)")
	})

	t.Run("E-qinggang_edge-3", func(t *testing.T) {
		x := v6Expect(t, "E-qinggang_edge-3")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Equip: []string{"qinggang_sword"}})
		h.place("c", v6Unit{X: 4, Y: 6, Traits: []string{"inspire_prep"}})
		h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.place("s1", v6Unit{Side: "enemy", X: 5, Y: 5, Traits: []string{"diamond", "diamond_2"}})
		h.place("s2", v6Unit{Side: "enemy", X: 6, Y: 7})
		h.sure()
		h.setMP("c", 40)
		h.skill("c", "inspire", "a")
		Bd, B2 := h.rawDamage("a", "d", ""), h.rawDamage("a", "s2", "")
		r := h.attack("a", "d")
		bd := v6eOne(t, h, r, "a", "d")
		assert.True(t, bd.Crit)
		assert.Equal(t, v6Floor(Bd, x.Float("crit_k")), bd.Damage)
		b2 := v6eOne(t, h, r, "a", "s2")
		assert.True(t, b2.Crit, "대상 밖 피격자도 치명 확정")
		assert.Equal(t, v6Floor(B2, x.Float("crit_k")*x.Float("share")), b2.Damage)
		b1 := v6eOne(t, h, r, "a", "s1")
		assert.True(t, b1.Miss, "금강 2단계: 치명 타격 빗나감")
		assert.Equal(t, 0, b1.Damage)
		assert.Equal(t, x.Int("side_at100"), v6Floor(100, x.Float("crit_k")*x.Float("share")))
	})
}

func TestV6E_HitStatus(t *testing.T) {
	// one is a struck target's status case: attacker class and its piece, the status the hit leaves.
	type gear struct{ class, item, status string }
	pieces := map[string]gear{
		"meteor_strike": {"brawler", "meteor_hammer", "disarm"},
		"hit_seal":      {"archer", "liguang_bow", "seal"},
		"hit_root":      {"archer", "crimson_bow", "root"},
	}
	arena := func(t *testing.T, trait string, d v6Unit) *v6H {
		g := pieces[trait]
		h := v6Arena(t)
		x0 := 5
		if g.class == "archer" {
			x0 = 4
		}
		h.place("a", v6Unit{Class: g.class, X: x0, Y: 6, Equip: []string{g.item}})
		d.Side, d.X, d.Y = "enemy", 6, 6
		h.place("d", d)
		h.sure()
		return h
	}
	single := func(t *testing.T, trait, id string, after func(h *v6H, x v6X)) {
		x := v6Expect(t, id)
		h := arena(t, trait, v6Unit{Traits: []string{"fire"}})
		h.attack("a", "d")
		assert.Equal(t, x.Ints("status"), v6eSt(h, "d", pieces[trait].status))
		h.endSide()
		after(h, x)
	}
	boundary := func(t *testing.T, trait, id string) {
		x := v6Expect(t, id)
		m := arena(t, trait, v6Unit{})
		m.pin(rollHit, 99)
		b := v6eOne(t, m, m.attack("a", "d"), "a", "d")
		require.True(t, b.Miss, "준비: 빗나감")
		assert.Equal(t, x.Ints("on_miss"), v6eSt(m, "d", pieces[trait].status))
		z := arena(t, trait, v6Unit{})
		z.unit("d").InvulnTurns = 1
		hp := z.unit("d").HP
		z.attack("a", "d")
		require.Equal(t, hp, z.unit("d").HP, "준비: 명중했지만 피해 0(호운 무적)")
		assert.Equal(t, x.Ints("on_zero"), v6eSt(z, "d", pieces[trait].status))
	}

	t.Run("E-meteor_strike-1", func(t *testing.T) {
		single(t, "meteor_strike", "E-meteor_strike-1", func(h *v6H, x v6X) {
			_, err := h.try(Command{Kind: "attack", Actor: "d", Target: "a"})
			v6eRefused(t, err, x.Str("refusal"), "봉격된 d의 공격")
		})
	})
	t.Run("E-meteor_strike-2", func(t *testing.T) { boundary(t, "meteor_strike", "E-meteor_strike-2") })
	t.Run("E-meteor_strike-3", func(t *testing.T) {
		x := v6Expect(t, "E-meteor_strike-3")
		h := arena(t, "meteor_strike", v6Unit{Traits: []string{"strict_order"}})
		r := h.attack("a", "d")
		assert.Equal(t, x.Ints("status"), v6eSt(h, "d", "disarm"), "엄명")
		assert.Len(t, h.blows(r, "d", "a"), x.Int("counters"), "봉격되지 않은 d가 반격")
	})

	t.Run("E-hit_seal-1", func(t *testing.T) {
		single(t, "hit_seal", "E-hit_seal-1", func(h *v6H, x v6X) {
			h.setMP("d", 50)
			_, err := h.try(Command{Kind: "skill", Actor: "d", Skill: "scorch", Target: "a"})
			v6eRefused(t, err, x.Str("refusal"), "봉책된 d의 책략")
		})
	})
	t.Run("E-hit_seal-2", func(t *testing.T) { boundary(t, "hit_seal", "E-hit_seal-2") })
	t.Run("E-hit_seal-3", func(t *testing.T) {
		x := v6Expect(t, "E-hit_seal-3")
		h := arena(t, "hit_seal", v6Unit{Traits: []string{"fire"}})
		h.place("d2", v6Unit{Side: "enemy", X: 7, Y: 6, Traits: []string{"status_cure"}})
		h.attack("a", "d")
		require.Equal(t, x.Ints("status"), v6eSt(h, "d", "seal"))
		h.endSide()
		h.setMP("d2", 50)
		h.skill("d2", "awaken", "d")
		assert.Equal(t, x.Ints("after_cure"), v6eSt(h, "d", "seal"), "각성")
		h.setMP("d", 50)
		_, err := h.try(Command{Kind: "skill", Actor: "d", Skill: "scorch", Target: "a"})
		assert.NoError(t, err, "봉책이 풀린 d의 책략")
	})

	t.Run("E-hit_root-1", func(t *testing.T) {
		single(t, "hit_root", "E-hit_root-1", func(h *v6H, x v6X) {
			_, err := h.try(Command{Kind: "move", Actor: "d", X: 7, Y: 7})
			v6eRefused(t, err, x.Str("refusal"), "부동된 d의 이동")
		})
	})
	t.Run("E-hit_root-2", func(t *testing.T) { boundary(t, "hit_root", "E-hit_root-2") })
	t.Run("E-hit_root-3", func(t *testing.T) {
		x := v6Expect(t, "E-hit_root-3")
		h := arena(t, "hit_root", v6Unit{Traits: []string{"composure"}})
		h.attack("a", "d")
		require.Equal(t, x.Ints("status"), v6eSt(h, "d", "root"))
		h.endSide()
		assert.Equal(t, x.Ints("at_turn_start"), v6eSt(h, "d", "root"), "침착: 자기 차례 시작에 해제")
		_, err := h.try(Command{Kind: "move", Actor: "d", X: 7, Y: 7})
		assert.NoError(t, err)
	})
}

func TestV6E_RangedGear(t *testing.T) {
	band := func(h *v6H, id string) []int { lo, hi := h.e.AttackRange(id); return []int{lo, hi} }

	t.Run("E-hundred_paces-1", func(t *testing.T) {
		x := v6Expect(t, "E-hundred_paces-1")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "archer", X: 2, Y: 6, Equip: []string{"yang_youji_bow"}})
		h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.sure()
		assert.Equal(t, x.Ints("band"), band(h, "a"))
		_, err := h.try(Command{Kind: "attack", Actor: "a", Target: "d"})
		assert.NoError(t, err, "거리 4")
		c := v6Arena(t)
		c.place("a", v6Unit{Class: "archer", X: 2, Y: 6})
		c.place("d", v6Unit{Side: "enemy", X: 6, Y: 6})
		assert.Equal(t, x.Ints("control_band"), band(c, "a"))
		_, err = c.try(Command{Kind: "attack", Actor: "a", Target: "d"})
		v6eRefused(t, err, x.Str("refusal"), "활 없이 거리 4")
	})

	t.Run("E-hundred_paces-2", func(t *testing.T) {
		x := v6Expect(t, "E-hundred_paces-2")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "archer", X: 1, Y: 6, Equip: []string{"yang_youji_bow"}})
		h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6})
		_, err := h.try(Command{Kind: "attack", Actor: "a", Target: "d"})
		v6eRefused(t, err, x.Str("refusal"), "거리 5")
		h.place("e", v6Unit{Side: "enemy", X: 2, Y: 6})
		_, err = h.try(Command{Kind: "attack", Actor: "a", Target: "e"})
		v6eRefused(t, err, x.Str("refusal"), "거리 1 (최소 사거리는 그대로)")
	})

	t.Run("E-hundred_paces-3", func(t *testing.T) {
		x := v6Expect(t, "E-hundred_paces-3")
		mk := func(bare bool) *v6H {
			h := v6Arena(t)
			if bare {
				v6eBare(h, "mirror_armor")
			}
			h.place("a", v6Unit{Class: "archer", X: 2, Y: 6, Equip: []string{"yang_youji_bow"}})
			h.place("b", v6Unit{Class: "scholar", X: 2, Y: 7, Traits: []string{"extend_prep"}})
			h.place("d", v6Unit{Side: "enemy", X: 8, Y: 6, Equip: []string{"mirror_armor"}})
			h.sure()
			h.setMP("b", 30)
			h.skill("b", "extend_range", "a")
			return h
		}
		h := mk(false)
		assert.Equal(t, x.Ints("band"), band(h, "a"))
		B := mk(true).rawDamage("a", "d", "")
		b := v6eOne(t, h, h.attack("a", "d"), "a", "d")
		assert.Equal(t, v6Floor(B, x.Float("k")), b.Damage, "거리 6 사격, 거울갑옷 −0.3")
	})

	t.Run("E-evade_up-1", func(t *testing.T) {
		x := v6Expect(t, "E-evade_up-1")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6})
		h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6, Equip: []string{"yitian_sword"}})
		f := h.fork()
		f.char("d").Equipment = map[string]string{}
		assert.InDelta(t, x.Float("natural"), f.hitChance("a", "d", ""), 1e-9)
		assert.InDelta(t, x.Float("chance"), h.hitChance("a", "d", ""), 1e-9)
	})

	t.Run("E-evade_up-2", func(t *testing.T) {
		x := v6Expect(t, "E-evade_up-2")
		for _, roll := range []int{x.Int("hit_roll"), x.Int("miss_roll")} {
			h := v6Arena(t)
			h.place("a", v6Unit{X: 5, Y: 6})
			h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6, Equip: []string{"yitian_sword"}})
			h.sure()
			h.pin(rollHit, roll)
			b := v6eOne(t, h, h.attack("a", "d"), "a", "d")
			assert.Equal(t, roll == x.Int("hit_roll"), b.Hit, "난수 %d", roll)
		}
		s := v6Arena(t)
		s.place("a", v6Unit{Class: "scholar", X: 5, Y: 6, Traits: []string{"spell_seal"}})
		s.place("d", v6Unit{Side: "enemy", X: 6, Y: 6, Equip: []string{"yitian_sword"}})
		f := s.fork()
		f.char("d").Equipment = map[string]string{}
		assert.InDelta(t, f.hitChance("a", "d", "seal_spell"), s.hitChance("a", "d", "seal_spell"), 1e-9, "책략 명중은 그대로")
	})

	t.Run("E-evade_up-3", func(t *testing.T) {
		x := v6Expect(t, "E-evade_up-3")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"accuracy_up"}})
		h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6, Equip: []string{"yitian_sword"}})
		assert.InDelta(t, x.Float("without_footwork"), h.hitChance("a", "d", ""), 1e-9, "80 + 5 − 15")
		h.learn("d", "footwork")
		assert.InDelta(t, x.Float("chance"), h.hitChance("a", "d", ""), 1e-9, "80 + 5 − 15 − 10")
	})

	t.Run("E-ranged_ward-1", func(t *testing.T) {
		x := v6Expect(t, "E-ranged_ward-1")
		mk := func(bare bool) *v6H {
			h := v6Arena(t)
			if bare {
				v6eBare(h, "mirror_armor")
			}
			h.place("a", v6Unit{Class: "archer", X: 3, Y: 6})
			h.place("d", v6Unit{Side: "enemy", X: 5, Y: 6, Equip: []string{"mirror_armor"}})
			h.sure()
			return h
		}
		h := mk(false)
		B := mk(true).rawDamage("a", "d", "")
		assert.Equal(t, v6Floor(B, x.Float("k")), v6eOne(t, h, h.attack("a", "d"), "a", "d").Damage)
		assert.Equal(t, x.Int("at100"), v6Floor(100, x.Float("k")))
	})

	t.Run("E-ranged_ward-2", func(t *testing.T) {
		x := v6Expect(t, "E-ranged_ward-2")
		mk := func(bare bool) *v6H {
			h := v6Arena(t)
			if bare {
				v6eBare(h, "mirror_armor")
			}
			h.place("a", v6Unit{X: 4, Y: 6})
			h.place("d", v6Unit{Side: "enemy", X: 5, Y: 6, Equip: []string{"mirror_armor"}})
			h.sure()
			return h
		}
		h := mk(false)
		B := mk(true).rawDamage("a", "d", "")
		assert.Equal(t, v6Floor(B, x.Float("k")), v6eOne(t, h, h.attack("a", "d"), "a", "d").Damage, "근접 타격은 줄지 않는다")
	})

	t.Run("E-ranged_ward-3", func(t *testing.T) {
		x := v6Expect(t, "E-ranged_ward-3").Sub("variants")
		type shot struct {
			x, y  int
			skill string // "" 일반 공격, fire_arrow 화시(원거리 병법)
		}
		shots := map[string]shot{"straight2": {3, 6, ""}, "diagonal": {4, 5, ""}, "straight1": {4, 6, ""}, "fire_arrow2": {3, 6, "fire_arrow"}}
		require.ElementsMatch(t, x.Keys(), keys(shots))
		for _, name := range x.Keys() {
			p := shots[name]
			mk := func(bare bool) *v6H {
				h := v6Arena(t)
				if bare {
					v6eBare(h, "mirror_armor")
				}
				h.place("a", v6Unit{Class: "brawler", X: p.x, Y: p.y, Traits: []string{"fire_arrow_art"}, Equip: []string{"featherless_arrow"}})
				h.place("d", v6Unit{Side: "enemy", X: 5, Y: 6, Equip: []string{"mirror_armor"}})
				h.setMP("a", 30)
				h.sure()
				return h
			}
			h := mk(false)
			B := mk(true).rawDamage("a", "d", p.skill)
			c := Command{Kind: "attack", Actor: "a", Target: "d"}
			if p.skill != "" {
				c = Command{Kind: "skill", Actor: "a", Skill: p.skill, Target: "d"}
			}
			r, err := h.try(c)
			if !assert.NoError(t, err, name) {
				continue
			}
			assert.Equal(t, v6Floor(B, x.Sub(name).Float("k")), v6eOne(t, h, r, "a", "d").Damage, name)
		}
	})

	t.Run("E-ranged_ward-4", func(t *testing.T) {
		x := v6Expect(t, "E-ranged_ward-4")
		mk := func(bare bool) *v6H {
			h := v6Arena(t)
			if bare {
				v6eBare(h, "mirror_armor")
			}
			h.place("a", v6Unit{Class: "archer", X: 3, Y: 6})
			h.place("d", v6Unit{Side: "enemy", X: 5, Y: 6, Traits: []string{"shield_art"}, Equip: []string{"mirror_armor"}})
			h.sure()
			return h
		}
		h := mk(false)
		B := mk(true).rawDamage("a", "d", "")
		assert.Equal(t, v6Floor(B, x.Float("k")), v6eOne(t, h, h.attack("a", "d"), "a", "d").Damage, "방패술 방어 + 거울갑옷 K")
	})

	t.Run("E-close_shot-1", func(t *testing.T) {
		x := v6Expect(t, "E-close_shot-1")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "archer", X: 5, Y: 6, Traits: []string{"close_shot"}})
		h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.sure()
		assert.Equal(t, x.Ints("band"), band(h, "a"))
		B := h.rawDamage("a", "d", "")
		assert.Equal(t, v6Floor(B, 1), v6eOne(t, h, h.attack("a", "d"), "a", "d").Damage)
		c := v6Arena(t)
		c.place("a", v6Unit{Class: "archer", X: 5, Y: 6})
		c.place("d", v6Unit{Side: "enemy", X: 6, Y: 6})
		_, err := c.try(Command{Kind: "attack", Actor: "a", Target: "d"})
		v6eRefused(t, err, x.Str("refusal"), "근접사격 없이 거리 1")
	})

	t.Run("E-close_shot-2", func(t *testing.T) {
		x := v6Expect(t, "E-close_shot-2")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "archer", X: 1, Y: 6, Traits: []string{"close_shot"}})
		h.place("m", v6Unit{X: 1, Y: 9, Traits: []string{"close_shot"}})
		h.place("d", v6Unit{Side: "enemy", X: 5, Y: 6})
		assert.Equal(t, x.Ints("melee_band"), band(h, "m"), "근접 병종은 그대로")
		_, err := h.try(Command{Kind: "attack", Actor: "a", Target: "d"})
		v6eRefused(t, err, x.Str("refusal"), "최대 사거리는 그대로")
	})

	t.Run("E-close_shot-3", func(t *testing.T) {
		x := v6Expect(t, "E-close_shot-3")
		mk := func(bare bool) *v6H {
			h := v6Arena(t)
			if bare {
				v6eBare(h, "mirror_armor")
			}
			h.place("a", v6Unit{Class: "archer", X: 5, Y: 6, Traits: []string{"close_shot"}})
			h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6, Equip: []string{"mirror_armor"}})
			h.sure()
			return h
		}
		h := mk(false)
		B := mk(true).rawDamage("a", "d", "")
		Bc := h.rawDamage("d", "a", "")
		r := h.attack("a", "d")
		assert.Equal(t, v6Floor(B, x.Float("k")), v6eOne(t, h, r, "a", "d").Damage, "거리 1 사격도 원거리 판정")
		assert.Equal(t, v6Floor(Bc, x.Float("counter_k")), v6eOne(t, h, r, "d", "a").Damage, "d의 근접 반격")
	})
}

func TestV6E_BeanPouch(t *testing.T) {
	// a strong ally (Lv40, 매력 100: 최대 병력 4,200) wears the pouch; d strikes it in the enemy turn.
	setup := func(t *testing.T, pouch string, beans, lost int, traits ...string) *v6H {
		h := v6Arena(t)
		h.place("a", v6Unit{Level: 40, Stats: [6]int{50, 50, 50, 50, 50, 100}, X: 5, Y: 6, Traits: traits, Equip: []string{pouch}})
		h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.place("d2", v6Unit{Side: "enemy", X: 4, Y: 6})
		v6eBeans(h, beans)
		h.setHP("a", h.maxHP("a")-lost)
		h.sure()
		h.endSide()
		return h
	}
	hit := func(t *testing.T, h *v6H) (int, int) {
		hp := h.unit("a").HP
		b := v6eOne(t, h, h.attack("d", "a"), "d", "a")
		return hp - b.Damage, h.unit("a").HP
	}
	t.Run("E-bean_pouch-1", func(t *testing.T) {
		x := v6Expect(t, "E-bean_pouch-1")
		h := setup(t, "bean_pouch", 1, x.Int("lost_before"))
		mid, got := hit(t, h)
		require.GreaterOrEqual(t, h.maxHP("a")-mid, x.Int("threshold"))
		assert.Equal(t, mid+x.Int("heal"), got)
		assert.Equal(t, x.Int("beans_left"), h.e.state.Inventory[h.e.data.Rules.PouchItem])
	})

	t.Run("E-bean_pouch-2", func(t *testing.T) {
		x := v6Expect(t, "E-bean_pouch-2")
		h := setup(t, "bean_pouch", 1, 0)
		mid, got := hit(t, h)
		require.Less(t, h.maxHP("a")-mid, x.Int("threshold"), "준비: 맞은 뒤 잃은 병력 < 800")
		assert.Equal(t, mid, got, "문턱 미달")
		assert.Equal(t, 1, h.e.state.Inventory[h.e.data.Rules.PouchItem])
		e := setup(t, "bean_pouch", 0, x.Int("lost_before"))
		mid, got = hit(t, e)
		assert.Equal(t, mid, got, "콩이 없음")
	})

	t.Run("E-bean_pouch-3", func(t *testing.T) {
		x := v6Expect(t, "E-bean_pouch-3")
		h := setup(t, "bean_pouch", 1, x.Int("lost_before"), "rejuvenate", "comeback")
		B := h.rawDamage("a", "d2", "")
		mid, got := hit(t, h)
		lost := h.maxHP("a") - mid
		require.Less(t, lost, x.Int("heal"), "준비: 잃은 병력 < 1,600")
		assert.Equal(t, h.maxHP("a"), got, "800 × 회춘 2 = 1,600, 잃은 만큼만")
		h.nextOwnTurn()
		b := v6eOne(t, h, h.attack("a", "d2"), "a", "d2")
		assert.Equal(t, v6Floor(B, 1+float64(lost)/float64(h.maxHP("a"))), b.Damage, "재기: 실제 회복 ÷ 최대 병력")
	})

	t.Run("E-bean_pouch-4", func(t *testing.T) {
		x := v6Expect(t, "E-bean_pouch-4").Sub("variants")
		for _, name := range x.Keys() {
			v := x.Sub(name)
			h := setup(t, "bean_pouch_2", 1, v.Int("lost_before"), v.Strs("traits")...)
			mid, got := hit(t, h)
			require.GreaterOrEqual(t, h.maxHP("a")-mid, v.Int("heal"), "%s: 준비", name)
			assert.Equal(t, mid+v.Int("heal"), got, name)
		}
	})
}
