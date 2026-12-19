
package core

// 영역 E: 병법서 책략(봉격·부동·봉책·방호·방책·치명타부여·타격범위 변경)과 회복 경로(도술·침술·의술·유계·
// 구휼지원)가 회춘·재기로 이어지는지. 기대값 testdata/v6/expected-E.json.

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestV6E_StatusSpells(t *testing.T) {
	// cast is a (light infantry, its traits and MP 50) laying a status spell on d two cells away.
	cast := func(t *testing.T, aTraits []string, d v6Unit) *v6H {
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: aTraits})
		d.Side, d.X, d.Y = "enemy", 7, 6
		h.place("d", d)
		h.setMP("a", 50)
		h.sure()
		return h
	}
	edge := func(t *testing.T, id string, mk func(t *testing.T) *v6H, skill, status string) {
		x := v6Expect(t, id)
		for _, roll := range []int{x.Int("hit_roll"), x.Int("miss_roll")} {
			h := mk(t)
			assert.InDelta(t, x.Float("chance"), h.hitChance("a", "d", skill), 1e-9)
			h.pin(rollSpellHit, roll)
			h.skill("a", skill, "d")
			want := []int{0, 0}
			if roll == x.Int("hit_roll") {
				want = x.Ints("status")
			}
			assert.Equal(t, want, v6eSt(h, "d", status), "난수 %d", roll)
		}
	}

	t.Run("E-spell_disarm-1", func(t *testing.T) {
		x := v6Expect(t, "E-spell_disarm-1")
		h := cast(t, []string{"spell_disarm"}, v6Unit{})
		h.skill("a", "disarm_spell", "d")
		assert.Equal(t, x.Ints("status"), v6eSt(h, "d", "disarm"))
		assert.Equal(t, x.Int("mp_after"), h.unit("a").MP)
		h.endSide()
		h.moveTo("d", 6, 6)
		_, err := h.try(Command{Kind: "attack", Actor: "d", Target: "a"})
		v6eRefused(t, err, x.Str("refusal"), "봉격된 d의 공격")
	})
	t.Run("E-spell_disarm-2", func(t *testing.T) {
		edge(t, "E-spell_disarm-2", func(t *testing.T) *v6H { return cast(t, []string{"spell_disarm"}, v6Unit{}) }, "disarm_spell", "disarm")
	})
	t.Run("E-spell_disarm-3", func(t *testing.T) {
		x := v6Expect(t, "E-spell_disarm-3").Sub("variants")
		for _, name := range x.Keys() {
			v := x.Sub(name)
			h := cast(t, []string{"spell_disarm"}, v6Unit{Traits: v.Strs("d_traits")})
			assert.InDelta(t, v.Float("chance"), h.hitChance("a", "d", "disarm_spell"), 1e-9, name)
			h.skill("a", "disarm_spell", "d")
			assert.Equal(t, v.Ints("status"), v6eSt(h, "d", "disarm"), name)
		}
	})

	t.Run("E-spell_root-1", func(t *testing.T) {
		x := v6Expect(t, "E-spell_root-1")
		h := cast(t, []string{"spell_root"}, v6Unit{})
		h.skill("a", "root_spell", "d")
		assert.Equal(t, x.Ints("status"), v6eSt(h, "d", "root"))
		h.endSide()
		_, err := h.try(Command{Kind: "move", Actor: "d", X: 8, Y: 7})
		v6eRefused(t, err, x.Str("refusal"), "부동된 d의 이동")
	})
	t.Run("E-spell_root-2", func(t *testing.T) {
		edge(t, "E-spell_root-2", func(t *testing.T) *v6H {
			h := v6Arena(t)
			h.place("a", v6Unit{Class: "scholar", X: 5, Y: 6, Equip: []string{"strategist_talisman"}})
			h.place("d", v6Unit{Side: "enemy", Class: "scholar", X: 7, Y: 6})
			h.setMP("a", 50)
			h.sure()
			require.Contains(t, h.skillsOf("a"), "root_spell", "정신부가 부동을 준다")
			return h
		}, "root_spell", "root")
	})
	t.Run("E-spell_root-3", func(t *testing.T) {
		edge(t, "E-spell_root-3", func(t *testing.T) *v6H {
			return cast(t, []string{"spell_root"}, v6Unit{Traits: []string{"magic_ward"}})
		}, "root_spell", "root")
	})

	t.Run("E-spell_seal-1", func(t *testing.T) {
		x := v6Expect(t, "E-spell_seal-1")
		h := cast(t, []string{"spell_seal"}, v6Unit{Traits: []string{"fire"}})
		h.skill("a", "seal_spell", "d")
		assert.Equal(t, x.Ints("status"), v6eSt(h, "d", "seal"))
		h.endSide()
		h.setMP("d", 50)
		_, err := h.try(Command{Kind: "skill", Actor: "d", Skill: "scorch", Target: "a"})
		v6eRefused(t, err, x.Str("refusal"), "봉책된 d의 책략")
	})
	t.Run("E-spell_seal-2", func(t *testing.T) {
		x := v6Expect(t, "E-spell_seal-2")
		one := cast(t, []string{"spell_seal"}, v6Unit{})
		assert.NotContains(t, one.skillsOf("a"), x.Str("cross_skill"), "1단계에는 대봉책 없음")
		h := cast(t, []string{"spell_seal", "spell_seal_2"}, v6Unit{})
		h.place("d2", v6Unit{Side: "enemy", X: 8, Y: 6})
		h.place("d3", v6Unit{Side: "enemy", X: 7, Y: 5})
		h.place("d4", v6Unit{Side: "enemy", X: 8, Y: 5})
		h.skill("a", x.Str("cross_skill"), "d")
		v6eStatuses(t, h, x.Sub("after"), "대봉책(십자)")
	})
	t.Run("E-spell_seal-3", func(t *testing.T) {
		x := v6Expect(t, "E-spell_seal-3")
		h := cast(t, []string{"spell_seal"}, v6Unit{Traits: []string{"spell_reflect", "spell_reflect_2"}})
		h.skill("a", "seal_spell", "d")
		v6eStatuses(t, h, x.Sub("after"), "반계 2단계: 봉책이 시전자에게")
	})
}

func TestV6E_Wards(t *testing.T) {
	// a (caster, MP 60) at (4,6), b the ward's target at (5,6), d the enemy at (6,6).
	setup := func(t *testing.T, aTraits []string, d v6Unit) *v6H {
		h := v6Arena(t)
		h.place("a", v6Unit{X: 4, Y: 6, Traits: aTraits})
		h.place("b", v6Unit{X: 5, Y: 6})
		if d.X == 0 {
			d.X, d.Y = 6, 6
		}
		d.Side = "enemy"
		h.place("d", d)
		h.setMP("a", 60)
		h.sure()
		return h
	}
	t.Run("E-ward_physical-1", func(t *testing.T) {
		x := v6Expect(t, "E-ward_physical-1")
		h := setup(t, []string{"ward_physical"}, v6Unit{})
		h.skill("a", "ward_physical", "b")
		assert.Equal(t, x.Ints("status"), v6eSt(h, "b", "ward_physical"))
		h.endSide()
		hp := h.unit("b").HP
		b := v6eOne(t, h, h.attack("d", "b"), "d", "b")
		assert.True(t, b.Miss)
		assert.Equal(t, x.Str("blocked_by"), b.Text)
		assert.Equal(t, hp, h.unit("b").HP)
		assert.Equal(t, x.Ints("after"), v6eSt(h, "b", "ward_physical"), "한 번 막고 사라짐")
	})
	t.Run("E-ward_physical-2", func(t *testing.T) {
		x := v6Expect(t, "E-ward_physical-2")
		h := setup(t, []string{"ward_physical"}, v6Unit{})
		h.skill("a", "ward_physical", "b")
		h.endSide()
		h.pin(rollDouble, 0)
		B := h.rawDamage("d", "b", "")
		bs := h.blows(h.attack("d", "b"), "d", "b")
		require.Len(t, bs, 2)
		assert.Equal(t, x.Str("blocked_by"), bs[0].Text, "첫 타 차단")
		assert.True(t, bs[1].Hit && bs[1].Second, "둘째 타는 맞는다")
		assert.Equal(t, v6Floor(B, x.Float("second_k")), bs[1].Damage)
	})
	t.Run("E-ward_physical-3", func(t *testing.T) {
		x := v6Expect(t, "E-ward_physical-3")
		h := setup(t, []string{"ward_physical"}, v6Unit{Class: "archer", X: 7, Y: 6, Traits: []string{"sure_shot"}})
		h.skill("a", "ward_physical", "b")
		h.endSide()
		assert.InDelta(t, x.Float("chance"), h.hitChance("d", "b", ""), 1e-9, "막기가 백발백중보다 먼저")
		b := v6eOne(t, h, h.attack("d", "b"), "d", "b")
		assert.Equal(t, x.Str("blocked_by"), b.Text)
	})
	t.Run("E-ward_physical-4", func(t *testing.T) {
		x := v6Expect(t, "E-ward_physical-4")
		one := setup(t, []string{"ward_physical"}, v6Unit{})
		assert.NotContains(t, one.skillsOf("a"), x.Str("spread_skill"))
		h := setup(t, []string{"ward_physical", "ward_physical_2"}, v6Unit{})
		h.place("c", v6Unit{X: 5, Y: 7})
		h.place("e", v6Unit{X: 6, Y: 7})
		h.skill("a", x.Str("spread_skill"), "b")
		v6eStatuses(t, h, x.Sub("after"), "방호 확산(십자)")
	})

	// 방책: d is an enemy strategist two cells from b.
	caster := v6Unit{Class: "scholar", X: 7, Y: 6, Traits: []string{"fire"}}
	t.Run("E-ward_magic-1", func(t *testing.T) {
		x := v6Expect(t, "E-ward_magic-1")
		h := setup(t, []string{"ward_magic"}, caster)
		h.skill("a", "ward_magic", "b")
		assert.Equal(t, x.Ints("status"), v6eSt(h, "b", "ward_magic"))
		h.endSide()
		h.setMP("d", 50)
		hp := h.unit("b").HP
		b := v6eOne(t, h, h.skill("d", "scorch", "b"), "d", "b")
		assert.Equal(t, x.Str("blocked_by"), b.Text)
		assert.Equal(t, hp, h.unit("b").HP)
		assert.Equal(t, x.Ints("after"), v6eSt(h, "b", "ward_magic"))
	})
	t.Run("E-ward_magic-2", func(t *testing.T) {
		x := v6Expect(t, "E-ward_magic-2")
		h := setup(t, []string{"ward_magic"}, caster)
		h.place("d2", v6Unit{Side: "enemy", Class: "scholar", X: 5, Y: 8, Traits: []string{"fire"}})
		h.skill("a", "ward_magic", "b")
		h.endSide()
		h.setMP("d", 50)
		h.setMP("d2", 50)
		v6eOne(t, h, h.skill("d", "scorch", "b"), "d", "b")
		hp := h.unit("b").HP
		b := v6eOne(t, h, h.skill("d2", "scorch", "b"), "d2", "b")
		assert.True(t, b.Hit, "둘째 책략은 맞는다")
		assert.Less(t, h.unit("b").HP, hp)
		assert.Equal(t, x.Ints("after"), v6eSt(h, "b", "ward_magic"))
	})
	t.Run("E-ward_magic-3", func(t *testing.T) {
		x := v6Expect(t, "E-ward_magic-3")
		h := setup(t, []string{"ward_magic"}, v6Unit{Class: "scholar", X: 7, Y: 6, Traits: []string{"fire", "feint"}})
		h.skill("a", "ward_magic", "b")
		h.endSide()
		h.setMP("d", 50)
		assert.InDelta(t, x.Float("chance"), h.hitChance("d", "b", "scorch"), 1e-9)
		b := v6eOne(t, h, h.skill("d", "scorch", "b"), "d", "b")
		assert.Equal(t, x.Str("blocked_by"), b.Text, "허실도 방책에 막힌다")
	})
	t.Run("E-ward_magic-4", func(t *testing.T) {
		x := v6Expect(t, "E-ward_magic-4")
		one := setup(t, []string{"ward_magic"}, caster)
		assert.NotContains(t, one.skillsOf("a"), x.Str("spread_skill"))
		h := setup(t, []string{"ward_magic", "ward_magic_2"}, caster)
		h.place("c", v6Unit{X: 5, Y: 7})
		h.place("e", v6Unit{X: 6, Y: 7})
		h.skill("a", x.Str("spread_skill"), "b")
		v6eStatuses(t, h, x.Sub("after"), "방책 확산(십자)")
	})
}

func TestV6E_Inspire(t *testing.T) {
	setup := func(t *testing.T, aTraits []string, dTraits ...string) *v6H {
		h := v6Arena(t)
		h.place("a", v6Unit{X: 4, Y: 6, Traits: aTraits})
		h.place("b", v6Unit{Stats: [6]int{50, 50, 50, 120, 50, 50}, X: 5, Y: 6}) // 민첩 120: Lv40 d에게도 연타 자연분 > 0
		h.place("d", v6Unit{Side: "enemy", Level: 40, Stats: [6]int{50, 50, 50, 50, 50, 100}, X: 6, Y: 6, Traits: dTraits})
		h.setMP("a", 80)
		h.sure()
		return h
	}
	t.Run("E-inspire_prep-1", func(t *testing.T) {
		x := v6Expect(t, "E-inspire_prep-1")
		h := setup(t, []string{"inspire_prep"})
		h.skill("a", "inspire", "b")
		assert.Equal(t, x.Ints("status"), v6eSt(h, "b", "sure_crit"))
		B := h.rawDamage("b", "d", "")
		bl := v6eOne(t, h, h.attack("b", "d"), "b", "d")
		assert.True(t, bl.Crit)
		assert.Equal(t, v6Floor(B, x.Float("first_k")), bl.Damage)
		assert.Equal(t, x.Ints("after"), v6eSt(h, "b", "sure_crit"), "공격 한 번에 소모")
	})
	t.Run("E-inspire_prep-2", func(t *testing.T) {
		x := v6Expect(t, "E-inspire_prep-2")
		h := setup(t, []string{"inspire_prep"})
		h.skill("a", "inspire", "b")
		h.pin(rollDouble, 0)
		B := h.rawDamage("b", "d", "")
		bs := h.blows(h.attack("b", "d"), "b", "d")
		require.Len(t, bs, 2)
		assert.Equal(t, x.Ints("after"), v6eSt(h, "b", "sure_crit"))
		h.pin(rollDouble, 99)
		h.nextOwnTurn()
		assert.Less(t, h.critChance("b", "d", ""), x.Float("forced_chance"), "다음 공격은 확정 아님")
		assert.True(t, bs[0].Crit && bs[1].Crit, "두 타 모두 치명: %+v", bs)
		assert.Equal(t, v6Floor(B, x.Float("first_k")), bs[0].Damage)
		assert.Equal(t, v6Floor(B, x.Float("second_k")), bs[1].Damage, "둘째 타 치명 0.5 + 0.5")
	})
	t.Run("E-inspire_prep-3", func(t *testing.T) {
		x := v6Expect(t, "E-inspire_prep-3")
		h := setup(t, []string{"inspire_prep"}, "diamond", "diamond_2")
		h.skill("a", "inspire", "b")
		hp := h.unit("d").HP
		bl := v6eOne(t, h, h.attack("b", "d"), "b", "d")
		assert.True(t, bl.Miss, "금강 2단계: 확정 치명 타격 빗나감")
		assert.Equal(t, x.Int("damage"), bl.Damage)
		assert.Equal(t, hp, h.unit("d").HP)
	})
	t.Run("E-inspire_prep-4", func(t *testing.T) {
		x := v6Expect(t, "E-inspire_prep-4")
		one := setup(t, []string{"inspire_prep"})
		assert.NotContains(t, one.skillsOf("a"), x.Str("cross_skill"))
		h := setup(t, []string{"inspire_prep", "inspire_prep_2"})
		h.place("c", v6Unit{X: 5, Y: 7})
		h.place("e", v6Unit{X: 6, Y: 7})
		h.skill("a", x.Str("cross_skill"), "b")
		v6eStatuses(t, h, x.Sub("after"), "치명타부여(사방)")
	})
}

func TestV6E_Stance(t *testing.T) {
	setup := func(t *testing.T, aTraits []string, d2Traits ...string) *v6H {
		h := v6Arena(t)
		h.place("a", v6Unit{X: 4, Y: 6, Traits: aTraits})
		h.place("b", v6Unit{X: 5, Y: 6})
		h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.place("d2", v6Unit{Side: "enemy", X: 7, Y: 6, Traits: d2Traits})
		h.setMP("a", 60)
		h.sure()
		return h
	}
	t.Run("E-stance_prep-1", func(t *testing.T) {
		x := v6Expect(t, "E-stance_prep-1")
		h := setup(t, []string{"stance_prep"})
		h.skill("a", "stance_pierce", "b")
		assert.Equal(t, x.Ints("status"), v6eSt(h, "b", "stance_pierce"))
		Bd, B2 := h.rawDamage("b", "d", ""), h.rawDamage("b", "d2", "")
		r := h.attack("b", "d")
		assert.Equal(t, v6Floor(Bd, 1), v6eOne(t, h, r, "b", "d").Damage)
		assert.Equal(t, v6Floor(B2, x.Float("share")), v6eOne(t, h, r, "b", "d2").Damage, "뒤 칸 50%")
	})
	t.Run("E-stance_prep-2", func(t *testing.T) {
		x := v6Expect(t, "E-stance_prep-2")
		one := setup(t, []string{"stance_prep"})
		assert.NotContains(t, one.skillsOf("a"), x.Str("cross_skill"))
		h := setup(t, []string{"stance_prep", "stance_prep_2"})
		h.place("d3", v6Unit{Side: "enemy", X: 6, Y: 5})
		h.place("d4", v6Unit{Side: "enemy", X: 6, Y: 7})
		h.place("d5", v6Unit{Side: "enemy", X: 7, Y: 7})
		h.skill("a", x.Str("cross_skill"), "b")
		B := map[string]float64{}
		for _, id := range []string{"d2", "d3", "d4"} {
			B[id] = h.rawDamage("b", id, "")
		}
		r := h.attack("b", "d")
		for _, id := range []string{"d2", "d3", "d4"} {
			assert.Equal(t, v6Floor(B[id], x.Float("share")), v6eOne(t, h, r, "b", id).Damage, id)
		}
		assert.Empty(t, h.blows(r, "b", "d5"), "대각선은 십자 밖")
	})
	t.Run("E-stance_prep-3", func(t *testing.T) {
		x := v6Expect(t, "E-stance_prep-3")
		h := setup(t, []string{"stance_prep"}, "physical_ward")
		h.skill("a", "stance_pierce", "b")
		B := h.baseWithout("b", "d2", "", func(f *v6H) { f.forget("d2", "physical_ward") })
		r := h.attack("b", "d")
		assert.Equal(t, v6Floor(B, x.Float("k")*x.Float("share")), v6eOne(t, h, r, "b", "d2").Damage, "물리피해감소 × 찔러 50%")
		assert.Equal(t, x.Int("at100"), v6Floor(100, x.Float("k")*x.Float("share")))
	})
}

// --- 회복 경로 ---

// v6eHealer is a scholar of 지력 40 (정신력 480, 소보급 765·대보급 1,530 at level 20) holding traits, MP 100.
func v6eHealer(t *testing.T, h *v6H, x, y int, traits ...string) {
	h.place("a", v6Unit{Class: "scholar", Stats: [6]int{50, 50, 40, 50, 50, 50}, X: x, Y: y, Traits: traits})
	h.setMP("a", 100)
	require.Equal(t, 480, h.stats("a").Mind, "준비: 치유자 정신력")
}

// v6eStrong is an ally of max HP 4,200 (Lv40, 매력 100) for heals that need room.
func v6eStrong(x, y int, traits ...string) v6Unit {
	return v6Unit{Level: 40, Stats: [6]int{50, 50, 50, 50, 50, 100}, X: x, Y: y, Traits: traits}
}

func TestV6E_HealPaths(t *testing.T) {
	t.Run("E-taoism-1", func(t *testing.T) {
		x := v6Expect(t, "E-taoism-1")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"taoism"}})
		h.place("b", v6Unit{X: 6, Y: 6})
		for _, id := range []string{"a", "b"} {
			h.setHP(id, h.maxHP(id)-x.Int("lost"))
		}
		ha, hb := h.unit("a").HP, h.unit("b").HP
		h.nextOwnTurn()
		assert.Equal(t, hb+x.Int("b_heal"), h.unit("b").HP, "인접 아군 잃은 병력 20%")
		assert.Equal(t, ha+x.Int("a_heal"), h.unit("a").HP, "자신은 아님")
	})
	t.Run("E-taoism-2", func(t *testing.T) {
		x := v6Expect(t, "E-taoism-2")
		h := v6Arena(t)
		h.place("a1", v6Unit{X: 5, Y: 6, Traits: []string{"taoism"}})
		h.place("a2", v6Unit{X: 7, Y: 6, Traits: []string{"taoism"}})
		h.place("b", v6Unit{X: 6, Y: 6})
		h.place("c", v6Unit{X: 3, Y: 6})
		h.place("e", v6Unit{Side: "enemy", X: 5, Y: 5})
		lost := x.Int("lost")
		for _, id := range []string{"b", "c", "e"} {
			h.setHP(id, h.maxHP(id)-lost)
		}
		before := map[string]int{"b": h.unit("b").HP, "c": h.unit("c").HP, "e": h.unit("e").HP}
		h.nextOwnTurn()
		got := x.Sub("healed")
		for _, id := range got.Keys() {
			assert.Equal(t, before[id]+got.Int(id), h.unit(id).HP, id)
		}
	})
	t.Run("E-taoism-3", func(t *testing.T) {
		x := v6Expect(t, "E-taoism-3")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"taoism"}})
		h.place("b", v6Unit{X: 6, Y: 6})
		h.place("d", v6Unit{Side: "enemy", X: 7, Y: 6, Traits: []string{"venom"}})
		h.sure()
		h.endSide()
		h.attack("d", "b")
		require.Equal(t, x.Ints("poison"), v6eSt(h, "b", "poison"))
		mx, h0 := h.maxHP("b"), h.unit("b").HP
		h.endSide()
		h1 := h0 - int(float64(mx*x.Int("poison_percent")/100)*x.Float("poison_k"))
		assert.Equal(t, h1+v6eFloorPct(mx-h1, x.Float("heal_share")), h.unit("b").HP, "독 먼저, 그다음 도술")
	})
	t.Run("E-taoism-4", func(t *testing.T) {
		x := v6Expect(t, "E-taoism-4")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"taoism"}})
		h.place("b", v6Unit{X: 6, Y: 6, Traits: []string{"rejuvenate", "comeback"}})
		h.place("d", v6Unit{Side: "enemy", X: 7, Y: 6})
		h.sure()
		h.setHP("b", h.maxHP("b")-x.Int("lost"))
		hb, B := h.unit("b").HP, h.rawDamage("b", "d", "")
		h.nextOwnTurn()
		assert.Equal(t, hb+x.Int("b_heal"), h.unit("b").HP, "200 × 회춘 2")
		bl := v6eOne(t, h, h.attack("b", "d"), "b", "d")
		assert.Equal(t, v6Floor(B, 1+float64(x.Int("b_heal"))/float64(h.maxHP("b"))), bl.Damage, "재기")
	})

	t.Run("E-acupuncture-1", func(t *testing.T) {
		x := v6Expect(t, "E-acupuncture-1")
		h := v6Arena(t)
		v6eHealer(t, h, 5, 6, "relief", "acupuncture")
		h.place("b", v6Unit{X: 6, Y: 6})
		h.setHP("b", h.maxHP("b")-x.Int("lost"))
		h.status("b", "poison", 3, 0)
		h.debuff("b", "attack")
		h.buff("b", "defense")
		r := h.skill("a", "minor_supply", "b")
		assert.Equal(t, x.Int("heal"), v6eHealed(h, r, "b"))
		v6eStatuses(t, h, x.Sub("after"), "침술")
	})
	t.Run("E-acupuncture-2", func(t *testing.T) {
		x := v6Expect(t, "E-acupuncture-2")
		h := v6Arena(t)
		v6eHealer(t, h, 5, 6, "exhort", "acupuncture")
		h.place("b", v6Unit{X: 6, Y: 6})
		h.place("c", v6Unit{X: 6, Y: 7})
		for _, id := range []string{"b", "c"} {
			h.status(id, "poison", 3, 0)
			h.debuff(id, "agility")
		}
		h.buff("b", "morale")
		h.skill("a", "harden", "b")
		v6eStatuses(t, h, x.Sub("after"), "견고(강화 책략)도 침술, 대상만")
	})
	t.Run("E-acupuncture-3", func(t *testing.T) {
		x := v6Expect(t, "E-acupuncture-3")
		h := v6Arena(t)
		v6eHealer(t, h, 5, 6, "relief", "acupuncture")
		h.place("b", v6Unit{X: 6, Y: 6})
		h.place("d", v6Unit{Side: "enemy", X: 7, Y: 6, Traits: []string{"venom", "spell_lower_agility"}})
		h.sure()
		h.endSide()
		h.attack("d", "b")
		v6eStatuses(t, h, x.Sub("struck"), "적 d의 독공·순발력 저하")
		h.endSide()
		h.setMP("a", 100)
		h.skill("a", "minor_supply", "b")
		v6eStatuses(t, h, x.Sub("after"), "침술로 해제")
	})
	t.Run("E-acupuncture-4", func(t *testing.T) {
		x := v6Expect(t, "E-acupuncture-4")
		h := v6Arena(t)
		v6eHealer(t, h, 5, 6, "relief", "acupuncture")
		h.place("b", v6eStrong(6, 6, "rejuvenate"))
		h.setHP("b", h.maxHP("b")-x.Int("lost"))
		h.status("b", "poison", 3, 0)
		hp := h.unit("b").HP
		h.skill("a", "minor_supply", "b")
		assert.Equal(t, hp+x.Int("heal"), h.unit("b").HP, "765 × 회춘 2")
		v6eStatuses(t, h, x.Sub("after"), "침술")
	})

	t.Run("E-medicine-1", func(t *testing.T) {
		x := v6Expect(t, "E-medicine-1")
		for _, name := range []string{"with", "control"} {
			h := v6Arena(t)
			traits := []string{"relief"}
			if name == "with" {
				traits = append(traits, "medicine")
			}
			v6eHealer(t, h, 5, 6, traits...)
			h.place("b", v6eStrong(6, 6))
			h.setHP("b", h.maxHP("b")-x.Int("lost"))
			assert.Equal(t, x.Int(name), v6eHealed(h, h.skill("a", "minor_supply", "b"), "b"), name)
		}
	})
	t.Run("E-medicine-2", func(t *testing.T) {
		x := v6Expect(t, "E-medicine-2")
		h := v6Arena(t)
		v6eHealer(t, h, 5, 6, "relief")
		h.place("b", v6eStrong(6, 6, "medicine"))
		h.setHP("b", h.maxHP("b")-x.Int("lost"))
		assert.Equal(t, x.Int("heal"), v6eHealed(h, h.skill("a", "minor_supply", "b"), "b"), "받는 쪽의 의술은 세지 않는다")
		g := v6Arena(t)
		v6eHealer(t, g, 5, 6, "relief", "medicine")
		g.place("b", v6Unit{X: 6, Y: 6})
		g.setMP("b", 0)
		g.skill("a", "petition", "b")
		assert.Equal(t, x.Int("mp_refill"), g.unit("b").MP, "헌책(병법치)은 의술 밖")
	})
	t.Run("E-medicine-3", func(t *testing.T) {
		x := v6Expect(t, "E-medicine-3")
		h := v6Arena(t)
		v6eHealer(t, h, 5, 6, "relief", "medicine")
		h.place("b", v6eStrong(6, 6, "rejuvenate", "comeback"))
		// 검증 역할(P-381): 기본 d(최대 병력 2,019)는 재기 첫 타 2,147보다 병력이 적어 피해가 잘렸다. 매력만 120으로
		// (병력 3,420, 방어·정신 그대로라 B 불변). 예상값은 그대로.
		h.place("d", v6Unit{Side: "enemy", X: 7, Y: 6, Stats: [6]int{50, 50, 50, 50, 50, 120}})
		h.sure()
		h.setHP("b", h.maxHP("b")-x.Int("lost"))
		hp, B := h.unit("b").HP, h.rawDamage("b", "d", "")
		h.skill("a", "minor_supply", "b")
		assert.Equal(t, hp+x.Int("heal"), h.unit("b").HP, "1,147 × 회춘 2")
		bl := v6eOne(t, h, h.attack("b", "d"), "b", "d")
		assert.Equal(t, v6Floor(B, 1+float64(x.Int("heal"))/float64(h.maxHP("b"))), bl.Damage, "재기")
	})

	leech := func(t *testing.T, lost int, aTraits []string, d v6Unit) *v6H {
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "scholar", X: 5, Y: 6, Traits: aTraits})
		d.Side, d.X, d.Y = "enemy", 7, 6
		h.place("d", d)
		h.setMP("a", 50)
		h.setHP("a", h.maxHP("a")-lost)
		h.sure()
		return h
	}
	t.Run("E-spell_leech-1", func(t *testing.T) {
		x := v6Expect(t, "E-spell_leech-1")
		h := leech(t, x.Int("lost"), []string{"fire", "spell_leech"}, v6Unit{})
		hp := h.unit("a").HP
		r := h.skill("a", "scorch", "d")
		n := v6eOne(t, h, r, "a", "d").Damage
		assert.Equal(t, v6eFloorPct(n, x.Float("share")), v6eHealed(h, r, "a"))
		assert.Equal(t, hp+v6eFloorPct(n, x.Float("share")), h.unit("a").HP)
	})
	t.Run("E-spell_leech-2", func(t *testing.T) {
		x := v6Expect(t, "E-spell_leech-2")
		h := leech(t, x.Int("lost"), []string{"fire", "spell_leech"}, v6Unit{})
		h.skill("a", "scorch", "d")
		assert.Equal(t, h.maxHP("a"), h.unit("a").HP, "잃은 만큼만")
		g := leech(t, 1000, []string{"fire", "spell_leech"}, v6Unit{})
		g.moveTo("d", 6, 6)
		assert.Empty(t, g.heals(g.attack("a", "d"), "a"), "일반 공격은 유계 밖")
	})
	t.Run("E-spell_leech-3", func(t *testing.T) {
		x := v6Expect(t, "E-spell_leech-3")
		h := leech(t, 1000, []string{"fire", "spell_leech"}, v6Unit{Traits: []string{"adaptable"}})
		B := h.baseWithout("a", "d", "scorch", func(f *v6H) { f.forget("d", "adaptable") })
		r := h.skill("a", "scorch", "d")
		n := v6eOne(t, h, r, "a", "d").Damage
		assert.Equal(t, v6Floor(B, x.Float("k")), n, "책략방어 −0.3")
		assert.Equal(t, v6eFloorPct(n, x.Float("share")), v6eHealed(h, r, "a"))
		g := leech(t, 1000, []string{"fire", "spell_leech"}, v6Unit{Traits: []string{"fire_star"}})
		hp := g.unit("a").HP
		g.skill("a", "scorch", "d")
		assert.Equal(t, hp, g.unit("a").HP, "화덕성군: 피해 0이면 회복 0")
	})
	t.Run("E-spell_leech-4", func(t *testing.T) {
		x := v6Expect(t, "E-spell_leech-4")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "scholar", Level: 40, Stats: [6]int{50, 50, 50, 50, 50, 100}, X: 5, Y: 6, Traits: []string{"fire", "spell_leech", "rejuvenate", "comeback"}})
		h.place("d", v6Unit{Side: "enemy", X: 7, Y: 6})
		h.place("d2", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.setMP("a", 50)
		h.setHP("a", h.maxHP("a")-x.Int("lost"))
		h.sure()
		B := h.rawDamage("a", "d2", "")
		hp := h.unit("a").HP
		n := v6eOne(t, h, h.skill("a", "scorch", "d"), "a", "d").Damage
		heal := min(x.Int("lost"), int(float64(v6eFloorPct(n, x.Float("share")))*x.Float("rejuvenate_k")))
		assert.Equal(t, hp+heal, h.unit("a").HP, "유계 20% × 회춘 2")
		h.nextOwnTurn()
		bl := v6eOne(t, h, h.attack("a", "d2"), "a", "d2")
		assert.Equal(t, v6Floor(B, 1+float64(heal)/float64(h.maxHP("a"))), bl.Damage, "재기")
	})

	t.Run("E-relief_support-1", func(t *testing.T) {
		x := v6Expect(t, "E-relief_support-1")
		h := v6Arena(t)
		v6eHealer(t, h, 5, 6, "relief", "relief_support")
		h.place("b", v6eStrong(6, 6))
		h.setHP("b", h.maxHP("b")-x.Int("lost"))
		got := h.skillsOf("a")
		v6eSubset(t, got, x.Strs("skills"), "1단계 기술")
		v6eHasNone(t, got, x.Strs("not_skills"), "2단계 기술")
		assert.Equal(t, x.Int("heal"), v6eHealed(h, h.skill("a", "medium_supply", "b"), "b"))
	})
	t.Run("E-relief_support-2", func(t *testing.T) {
		x := v6Expect(t, "E-relief_support-2").Sub("variants")
		for _, name := range x.Keys() {
			v := x.Sub(name)
			h := v6Arena(t)
			v6eHealer(t, h, 4, 6, v.Strs("traits")...)
			h.place("b", v6eStrong(6, 6))
			h.place("c", v6eStrong(7, 6))
			h.place("e", v6eStrong(7, 7))
			for _, id := range []string{"b", "c", "e"} {
				h.setHP(id, h.maxHP(id)-x.Sub(name).Int("lost"))
			}
			r := h.skill("a", v.Str("skill"), "b")
			healed := v.Sub("healed")
			for _, id := range healed.Keys() {
				assert.Equal(t, healed.Int(id), v6eHealed(h, r, id), "%s: %s", name, id)
			}
		}
	})
	t.Run("E-relief_support-3", func(t *testing.T) {
		x := v6Expect(t, "E-relief_support-3")
		h := v6Arena(t)
		v6eHealer(t, h, 4, 6, "relief", "relief_support", "medicine")
		h.place("b", v6eStrong(6, 6, "rejuvenate"))
		h.place("c", v6eStrong(7, 6))
		for _, id := range []string{"b", "c"} {
			h.setHP(id, h.maxHP(id)-x.Int("lost"))
		}
		before := map[string]int{"b": h.unit("b").HP, "c": h.unit("c").HP}
		h.skill("a", "reinforce", "b")
		got := x.Sub("healed")
		for _, id := range got.Keys() {
			assert.Equal(t, before[id]+got.Int(id), h.unit(id).HP, id)
		}
	})
	t.Run("E-relief_support-4", func(t *testing.T) {
		x := v6Expect(t, "E-relief_support-4")
		one := v6Arena(t)
		v6eHealer(t, one, 4, 6, "relief", "relief_support")
		one.place("f", v6eStrong(14, 6))
		_, err := one.try(Command{Kind: "skill", Actor: "a", Skill: "transport", Target: "f"})
		v6eRefused(t, err, x.Str("refusal"), "1단계에는 수송 없음")
		h := v6Arena(t)
		v6eHealer(t, h, 4, 6, "relief", "relief_support", "relief_support_2")
		h.place("f", v6eStrong(14, 6))
		h.place("b", v6Unit{X: 5, Y: 6})
		h.setHP("f", h.maxHP("f")-x.Int("lost"))
		assert.Equal(t, x.Int("transport_heal"), v6eHealed(h, h.skill("a", "transport", "f"), "f"), "거리 10 수송")
		h.nextOwnTurn()
		h.setMP("a", 100)
		h.setMP("b", 0)
		h.skill("a", "counsel", "b")
		assert.Equal(t, x.Int("counsel_mp"), h.unit("b").MP, "간언")
	})
}
