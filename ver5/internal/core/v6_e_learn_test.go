
package core

// 영역 E: 학습 경로(병법서·병종) 특성 — 탈취·다재다능·보조칸 추가·독공·허실·고육·화시·사거리 확장과 장비
// 조율(병법입문·강, 금범령). 기대값 testdata/v6/expected-E.json.

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestV6E_Plunder(t *testing.T) {
	t.Run("E-plunder-1", func(t *testing.T) {
		x := v6Expect(t, "E-plunder-1")
		h := v6Arena(t)
		h.e.data.Stages[h.e.state.Stage].StrictVictory = false // 적을 모두 쓰러뜨리면 승리
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"plunder"}})
		h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.sure()
		money := h.e.state.Money
		v6eOne(t, h, h.attack("a", "d"), "a", "d")
		assert.Equal(t, x.Int("after_first"), h.e.state.BattlePlunder)
		assert.Equal(t, money, h.e.state.Money, "승리 전에는 쌓이기만")
		h.nextOwnTurn()
		h.setHP("d", 1)
		h.attack("a", "d")
		assert.Equal(t, x.Str("result"), h.e.state.Result)
		assert.Equal(t, money+x.Int("paid"), h.e.state.Money)
		assert.Equal(t, 0, h.e.state.BattlePlunder)
	})

	t.Run("E-plunder-2", func(t *testing.T) {
		x := v6Expect(t, "E-plunder-2")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"plunder", "plunder_2"}})
		h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: []string{"plunder"}})
		h.sure()
		money := h.e.state.Money
		r := h.attack("a", "d")
		require.NotEmpty(t, h.blows(r, "d", "a"), "준비: d의 반격도 명중")
		assert.Equal(t, x.Int("after_hit"), h.e.state.BattlePlunder, "2단계 100전, 적(NPC)의 탈취는 없음")
		h.endSide()
		h.setHP("a", 1)
		h.attack("d", "a")
		assert.Equal(t, x.Str("result"), h.e.state.Result)
		assert.Equal(t, money, h.e.state.Money, "패배하면 받지 못한다")
	})

	t.Run("E-plunder-3", func(t *testing.T) {
		x := v6Expect(t, "E-plunder-3")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"plunder"}})
		h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: []string{"fortune"}})
		h.sure()
		h.pin(rollDouble, 0)
		h.setHP("d", x.Int("d_hp_before"))
		r := h.attack("a", "d")
		assert.Len(t, h.blows(r, "a", "d"), 1, "피해 0인 둘째 타는 damage 사건이 없다")
		seconds := 0
		for _, ev := range h.events(r, "double") {
			if ev.Actor == "a" && ev.Target == "d" {
				seconds++
			}
		}
		assert.Equal(t, 1, seconds, "둘째 타도 나갔다")
		assert.Equal(t, x.Int("d_hp_after"), h.unit("d").HP, "호운: 병력 1로 버티고 무적")
		assert.Equal(t, x.Int("plunder"), h.e.state.BattlePlunder, "피해 0인 둘째 타는 탈취 없음")
	})

	t.Run("E-plunder-4", func(t *testing.T) {
		x := v6Expect(t, "E-plunder-4")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"plunder"}, Equip: []string{"brocade_bell"}})
		h.place("d1", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.place("d2", v6Unit{Side: "enemy", X: 4, Y: 6})
		h.sure()
		h.setMP("a", 0)
		h.setMP("d1", x.Int("d1_mp"))
		h.attack("a", "d1")
		assert.Equal(t, x.Int("steal_1"), h.unit("a").MP, "명중마다 최대 5 흡수")
		assert.Equal(t, x.Int("d1_mp")-x.Int("steal_1"), h.unit("d1").MP)
		h.nextOwnTurn()
		h.setMP("a", 0)
		h.setMP("d2", x.Int("d2_mp"))
		h.setHP("d2", 1)
		maxMP := h.stats("a").MaxMP
		r := h.attack("a", "d2")
		require.NotEmpty(t, h.events(r, "retreat"), "준비: d2 격퇴")
		assert.Equal(t, x.Int("plunder"), h.e.state.BattlePlunder)
		assert.Equal(t, min(maxMP, x.Int("d2_mp")+v6eFloorPct(maxMP, x.Float("crush_share"))), h.unit("a").MP, "흡수 3 + 격파 최대 병법치 20%")
	})
}

func TestV6E_Versatile(t *testing.T) {
	t.Run("E-versatile-1", func(t *testing.T) {
		x := v6Expect(t, "E-versatile-1")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "light_cavalry", X: 5, Y: 6})
		h.place("b", v6Unit{Class: "archer", X: 7, Y: 6})
		v6eStock(h, "qinggang_sword", "qinggang_sword", "fangtian_halberd")
		v6eRefused(t, v6ePrep(h, Command{Kind: "equip", Actor: "a", Item: "qinggang_sword"})[0], x.Str("refusal"), "창 병종에 검")
		h.learn("a", "versatile")
		h.learn("b", "versatile")
		for _, err := range v6ePrep(h,
			Command{Kind: "equip", Actor: "a", Item: "qinggang_sword"},
			Command{Kind: "equip", Actor: "b", Item: "fangtian_halberd"}) {
			assert.NoError(t, err)
		}
		assert.Equal(t, x.Str("a_weapon"), h.char("a").Equipment["weapon"])
		assert.Equal(t, x.Str("b_weapon"), h.char("b").Equipment["weapon"])
	})

	t.Run("E-versatile-2", func(t *testing.T) {
		x := v6Expect(t, "E-versatile-2")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"versatile"}})
		items := x.Strs("refused")
		v6eStock(h, items...)
		for i, err := range v6ePrep(h, func() []Command {
			var cs []Command
			for _, it := range items {
				cs = append(cs, Command{Kind: "equip", Actor: "a", Item: it})
			}
			return cs
		}()...) {
			v6eRefused(t, err, x.Str("refusal"), items[i])
		}
	})

	t.Run("E-versatile-3", func(t *testing.T) {
		x := v6Expect(t, "E-versatile-3")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "light_cavalry", X: 5, Y: 6, Traits: []string{"deputy_appoint"},
			Deputy: &v6Unit{Stats: v6eTen, Traits: []string{"versatile"}}})
		h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.place("s", v6Unit{Side: "enemy", X: 5, Y: 5, Traits: []string{"physical_ward"}})
		v6eStock(h, "qinggang_sword")
		require.NoError(t, v6ePrep(h, Command{Kind: "equip", Actor: "a", Item: "qinggang_sword"})[0], "부관의 다재다능으로 검")
		h.sure()
		B := h.baseWithout("a", "s", "", func(f *v6H) { f.forget("s", "physical_ward") })
		r := h.attack("a", "d")
		assert.Equal(t, v6Floor(B, x.Float("side_k")*x.Float("share")), v6eOne(t, h, r, "a", "s").Damage, "횡베기 30% × 물리피해감소")
		assert.Equal(t, x.Int("at100"), v6Floor(100, x.Float("side_k")*x.Float("share")))
	})
}

func TestV6E_ExtraSubSlot(t *testing.T) {
	t.Run("E-extra_sub_slot-1", func(t *testing.T) {
		x := v6Expect(t, "E-extra_sub_slot-1")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"extra_sub_slot"}})
		base := h.stats("a")
		v6eStock(h, "mengde_book", "zhuge_kerchief")
		for _, err := range v6ePrep(h,
			Command{Kind: "equip", Actor: "a", Item: "mengde_book"},
			Command{Kind: "equip", Actor: "a", Item: "zhuge_kerchief"}) {
			require.NoError(t, err)
		}
		eq := h.char("a").Equipment
		assert.Equal(t, x.Strs("slots"), []string{eq["accessory"], eq["accessory2"]})
		assert.Equal(t, base.MaxMP+x.Int("max_mp_plus"), h.stats("a").MaxMP)
		assert.Equal(t, base.Recovery+x.Int("recovery_plus"), h.stats("a").Recovery)
	})

	t.Run("E-extra_sub_slot-2", func(t *testing.T) {
		x := v6Expect(t, "E-extra_sub_slot-2")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6})
		v6eStock(h, "mengde_book", "zhuge_kerchief")
		errs := v6ePrep(h,
			Command{Kind: "equip", Actor: "a", Item: "mengde_book"},
			Command{Kind: "equip", Actor: "a", Item: "zhuge_kerchief", Slot: "accessory2"})
		require.NoError(t, errs[0])
		v6eRefused(t, errs[1], x.Str("without"), "보조칸 추가 없이 둘째 장신구")
		g := v6Arena(t)
		g.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"extra_sub_slot"}})
		v6eStock(g, "mengde_book", "mengde_book")
		errs = v6ePrep(g,
			Command{Kind: "equip", Actor: "a", Item: "mengde_book"},
			Command{Kind: "equip", Actor: "a", Item: "mengde_book", Slot: "accessory2"})
		require.NoError(t, errs[0])
		v6eRefused(t, errs[1], x.Str("duplicate"), "같은 장신구 둘")
	})

	t.Run("E-extra_sub_slot-3", func(t *testing.T) {
		x := v6Expect(t, "E-extra_sub_slot-3")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"extra_sub_slot"}})
		v6eStock(h, "tactics_primer_2", "brocade_bell")
		for _, err := range v6ePrep(h,
			Command{Kind: "equip", Actor: "a", Item: "tactics_primer_2"},
			Command{Kind: "equip", Actor: "a", Item: "brocade_bell"}) {
			require.NoError(t, err)
		}
		v6eSubset(t, h.traitsOf("a"), x.Strs("traits"), "두 장신구 특성")
		got := h.skillsOf("a")
		v6eSubset(t, got, x.Strs("skills"), "병법입문·강")
		v6eHasNone(t, got, x.Strs("not_skills"), "병법입문·강")
	})

	t.Run("E-extra_sub_slot-4", func(t *testing.T) {
		x := v6Expect(t, "E-extra_sub_slot-4")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"deputy_appoint"}, Deputy: &v6Unit{Stats: v6eTen, Traits: []string{"extra_sub_slot"}}})
		v6eStock(h, "mengde_book", "zhuge_kerchief")
		for _, err := range v6ePrep(h,
			Command{Kind: "equip", Actor: "a", Item: "mengde_book"},
			Command{Kind: "equip", Actor: "a", Item: "zhuge_kerchief", Slot: "accessory2"}) {
			assert.NoError(t, err)
		}
		eq := h.char("a").Equipment
		assert.Equal(t, x.Strs("slots"), []string{eq["accessory"], eq["accessory2"]})
	})
}

func TestV6E_Venom(t *testing.T) {
	setup := func(t *testing.T, dTraits ...string) *v6H {
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"venom"}})
		h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: dTraits})
		h.sure()
		return h
	}
	tick := func(h *v6H, x v6X) int {
		return int(float64(h.maxHP("d")*x.Int("percent")/100) * x.Float("boost_k"))
	}
	t.Run("E-venom-1", func(t *testing.T) {
		x := v6Expect(t, "E-venom-1")
		h := setup(t)
		h.attack("a", "d")
		assert.Equal(t, x.Ints("poison"), v6eSt(h, "d", "poison"))
		hp := h.unit("d").HP
		h.endSide()
		assert.Equal(t, hp-tick(h, x), h.unit("d").HP, "자신이 건 독 2배")
	})

	t.Run("E-venom-2", func(t *testing.T) {
		x := v6Expect(t, "E-venom-2")
		h := setup(t)
		h.attack("a", "d")
		h.setHP("d", x.Int("d_hp"))
		h.endSide()
		assert.Equal(t, x.Int("d_hp_after"), h.unit("d").HP, "독으로 퇴각하지 않음")
		z := setup(t)
		z.unit("d").InvulnTurns = 1
		z.attack("a", "d")
		assert.Equal(t, x.Ints("on_zero"), v6eSt(z, "d", "poison"), "피해 0 명중")
	})

	t.Run("E-venom-3", func(t *testing.T) {
		x := v6Expect(t, "E-venom-3")
		h := setup(t, "composure")
		h.attack("a", "d")
		require.Equal(t, x.Ints("poison"), v6eSt(h, "d", "poison"))
		hp := h.unit("d").HP
		h.endSide()
		assert.Equal(t, hp, h.unit("d").HP, "침착이 독보다 먼저")
		assert.Equal(t, x.Ints("after"), v6eSt(h, "d", "poison"))
	})

	t.Run("E-venom-4", func(t *testing.T) {
		x := v6Expect(t, "E-venom-4")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"venom", "spell_seal"}})
		h.place("d", v6Unit{Side: "enemy", X: 7, Y: 6})
		h.sure()
		h.setMP("a", 40)
		h.skill("a", "seal_spell", "d")
		v6eStatuses(t, h, x.Sub("after"), "봉책 + 독")
	})
}

func TestV6E_Feint(t *testing.T) {
	caster := func(t *testing.T, traits ...string) *v6H {
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "scholar", Stats: [6]int{50, 50, 50, 50, 10, 50}, X: 5, Y: 6, Traits: traits})
		h.setMP("a", 50)
		h.sure()
		return h
	}
	strong := v6Unit{Side: "enemy", Level: 30, Stats: [6]int{50, 50, 50, 50, 120, 50}, X: 7, Y: 6}
	t.Run("E-feint-1", func(t *testing.T) {
		x := v6Expect(t, "E-feint-1")
		for _, feint := range []bool{true, false} {
			traits := []string{"fire"}
			if feint {
				traits = append(traits, "feint")
			}
			h := caster(t, traits...)
			h.place("d", strong)
			want := x.Sub(map[bool]string{true: "feint", false: "control"}[feint])
			assert.InDelta(t, want.Float("chance"), h.hitChance("a", "d", "scorch"), 1e-9)
			h.pin(rollHit, x.Int("roll"))
			b := v6eOne(t, h, h.skill("a", "scorch", "d"), "a", "d")
			assert.Equal(t, want.Bool("hit"), b.Hit, "feint %v", feint)
		}
	})

	t.Run("E-feint-2", func(t *testing.T) {
		x := v6Expect(t, "E-feint-2")
		for _, roll := range []int{x.Int("hit_roll"), x.Int("miss_roll")} {
			h := caster(t, "feint", "spell_seal")
			h.place("d", strong)
			assert.InDelta(t, x.Float("chance"), h.hitChance("a", "d", "seal_spell"), 1e-9, "상태 책략은 허실 밖")
			h.pin(rollSpellHit, roll)
			h.skill("a", "seal_spell", "d")
			want := []int{0, 0}
			if roll == x.Int("hit_roll") {
				want = x.Ints("seal")
			}
			assert.Equal(t, want, v6eSt(h, "d", "seal"), "난수 %d", roll)
		}
	})

	t.Run("E-feint-3", func(t *testing.T) {
		x := v6Expect(t, "E-feint-3")
		h := caster(t, "fire", "feint")
		h.place("d1", v6Unit{Side: "enemy", X: 7, Y: 6, Traits: []string{"insight"}})
		h.place("d2", v6Unit{Side: "enemy", X: 5, Y: 8})
		h.status("d2", "ward_magic", 2, 0)
		assert.InDelta(t, x.Float("insight_chance"), h.hitChance("a", "d1", "scorch"), 1e-9, "간파")
		hp1 := h.unit("d1").HP
		b := v6eOne(t, h, h.skill("a", "scorch", "d1"), "a", "d1")
		assert.True(t, b.Miss)
		assert.Equal(t, hp1, h.unit("d1").HP)
		h.nextOwnTurn()
		h.setMP("a", 50)
		hp2 := h.unit("d2").HP
		b = v6eOne(t, h, h.skill("a", "scorch", "d2"), "a", "d2")
		assert.True(t, b.Miss)
		assert.Equal(t, x.Str("blocked_by"), b.Text, "방책")
		assert.Equal(t, hp2, h.unit("d2").HP)
		assert.Equal(t, x.Ints("ward_after"), v6eSt(h, "d2", "ward_magic"), "방책 소모")
	})
}

func TestV6E_BloodPay(t *testing.T) {
	setup := func(t *testing.T, traits ...string) *v6H {
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: traits})
		h.place("b", v6Unit{Class: "archer", X: 6, Y: 6})
		h.setMP("a", 10)
		h.sure()
		return h
	}
	t.Run("E-blood_pay-1", func(t *testing.T) {
		x := v6Expect(t, "E-blood_pay-1")
		h := setup(t, "blood_pay", "extend_prep")
		hp := h.unit("a").HP
		h.skill("a", "extend_range", "b")
		assert.Equal(t, x.Int("mp_after"), h.unit("a").MP)
		assert.Equal(t, hp-x.Int("hp_paid"), h.unit("a").HP)
		assert.Equal(t, x.Ints("range"), v6eSt(h, "b", "range"))
	})

	t.Run("E-blood_pay-2", func(t *testing.T) {
		x := v6Expect(t, "E-blood_pay-2")
		h := setup(t, "blood_pay", "extend_prep")
		h.setHP("a", x.Int("hp_paid"))
		_, err := h.try(Command{Kind: "skill", Actor: "a", Skill: "extend_range", Target: "b"})
		v6eRefused(t, err, x.Str("refusal"), "남은 병력 = 낼 병력")
		g := setup(t, "blood_pay", "extend_prep")
		g.setHP("a", x.Int("hp_paid")+1)
		g.skill("a", "extend_range", "b")
		assert.Equal(t, 1, g.unit("a").HP)
		assert.Equal(t, x.Ints("range"), v6eSt(g, "b", "range"))
	})

	t.Run("E-blood_pay-3", func(t *testing.T) {
		x := v6Expect(t, "E-blood_pay-3")
		h := setup(t, "blood_pay", "spell_seal")
		h.place("d", v6Unit{Side: "enemy", X: 7, Y: 6})
		h.status("d", "ward_magic", 2, 0)
		h.setMP("a", x.Int("mp_before"))
		hp := h.unit("a").HP
		r := h.skill("a", "seal_spell", "d")
		assert.Equal(t, hp-x.Int("hp_paid"), h.unit("a").HP, "막혀도 비용은 낸다")
		b := v6eOne(t, h, r, "a", "d")
		assert.Equal(t, x.Str("blocked_by"), b.Text)
		v6eStatuses(t, h, x.Sub("after"), "방책 소모, 봉책 없음")
	})

	t.Run("E-blood_pay-4", func(t *testing.T) {
		x := v6Expect(t, "E-blood_pay-4")
		h := setup(t, "blood_pay", "extend_prep", "reprisal")
		h.skill("a", "extend_range", "b")
		assert.Equal(t, x.Ints("reprisal"), v6eSt(h, "a", "reprisal"), "고육 병력은 보복 피격이 아니다")
		g := setup(t, "blood_pay", "extend_prep", "fighting_spirit")
		g.skill("a", "extend_range", "b")
		assert.Equal(t, x.Int("mp_after"), g.unit("a").MP, "투지 +10 없음")
	})
}

func TestV6E_FireArrow(t *testing.T) {
	setup := func(t *testing.T, dTraits ...string) *v6H {
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "archer", X: 3, Y: 6, Traits: []string{"fire_arrow_art"}})
		h.place("d", v6Unit{Side: "enemy", X: 5, Y: 6, Traits: dTraits})
		h.setMP("a", 30)
		h.sure()
		return h
	}
	raw := func(h *v6H, x v6X) float64 {
		R := h.e.data.Rules
		m := float64(h.stats("a").Mind-h.stats("d").Mind) + float64(h.char("a").Level+R.StatLevelBase)*x.Float("magic_level_scale")
		return x.Float("coeff")*h.rawDamage("a", "d", "") + x.Float("magic_coeff")*max(1, m)
	}
	t.Run("E-fire_arrow_art-1", func(t *testing.T) {
		x := v6Expect(t, "E-fire_arrow_art-1")
		h := setup(t)
		want := v6Floor(raw(h, x), 1)
		b := v6eOne(t, h, h.skill("a", "fire_arrow", "d"), "a", "d")
		assert.Equal(t, want, b.Damage, "물리 70% + 정신 기반 70%")
		assert.Equal(t, x.Str("cell"), h.cell(5, 6), "맞힌 칸에 불씨")
		assert.Equal(t, x.Int("mp_after"), h.unit("a").MP)
	})

	t.Run("E-fire_arrow_art-2", func(t *testing.T) {
		x := v6Expect(t, "E-fire_arrow_art-2")
		h := setup(t)
		h.pin(rollHit, 99)
		b := v6eOne(t, h, h.skill("a", "fire_arrow", "d"), "a", "d")
		require.True(t, b.Miss, "준비: 빗나감")
		assert.Equal(t, x.Str("cell"), h.cell(5, 6), "빗나가면 불씨 없음")
		g := setup(t)
		g.setMP("a", x.Int("mp_short"))
		_, err := g.try(Command{Kind: "skill", Actor: "a", Skill: "fire_arrow", Target: "d"})
		v6eRefused(t, err, x.Str("refusal"), "병법치 부족")
	})

	t.Run("E-fire_arrow_art-3", func(t *testing.T) {
		x := v6Expect(t, "E-fire_arrow_art-3")
		h := setup(t, "fire_star")
		want := v6Floor(raw(h, x), 1)
		b := v6eOne(t, h, h.skill("a", "fire_arrow", "d"), "a", "d")
		assert.Equal(t, want, b.Damage, "화시는 물리 병법: 화덕성군도 맞는다")
		assert.Equal(t, x.Str("cell"), h.cell(5, 6))
		hp := h.unit("d").HP
		h.endSide()
		assert.Equal(t, hp-x.Int("ember_loss"), h.unit("d").HP, "화덕성군: 불씨 차례 시작 손실 면제")
	})
}

func TestV6E_ExtendRange(t *testing.T) {
	band := func(h *v6H, id string) []int { lo, hi := h.e.AttackRange(id); return []int{lo, hi} }
	setup := func(t *testing.T, bEquip []string, aTraits ...string) *v6H {
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 7, Traits: aTraits})
		h.place("b", v6Unit{Class: "archer", X: 5, Y: 6, Equip: bEquip})
		h.setMP("a", 30)
		h.sure()
		return h
	}
	t.Run("E-extend_prep-1", func(t *testing.T) {
		x := v6Expect(t, "E-extend_prep-1")
		h := setup(t, nil, "extend_prep")
		h.skill("a", "extend_range", "b")
		assert.Equal(t, x.Ints("range"), v6eSt(h, "b", "range"))
		assert.Equal(t, x.Ints("band"), band(h, "b"))
		h.place("d", v6Unit{Side: "enemy", X: 10, Y: 6})
		_, err := h.try(Command{Kind: "attack", Actor: "b", Target: "d"})
		assert.NoError(t, err, "거리 5")
	})

	t.Run("E-extend_prep-2", func(t *testing.T) {
		x := v6Expect(t, "E-extend_prep-2")
		h := setup(t, nil, "extend_prep")
		h.skill("a", "extend_range", "b")
		h.place("d", v6Unit{Side: "enemy", X: 11, Y: 6})
		_, err := h.try(Command{Kind: "attack", Actor: "b", Target: "d"})
		v6eRefused(t, err, x.Str("refusal"), "거리 6")
		var turns []int
		for range 3 {
			h.nextOwnTurn()
			turns = append(turns, h.statusOf("b", "range").Turns)
		}
		assert.Equal(t, x.Ints("turns_after"), turns, "자기 진영 차례가 끝날 때마다 1")
		assert.Equal(t, x.Ints("band_after"), band(h, "b"))
	})

	t.Run("E-extend_prep-3", func(t *testing.T) {
		x := v6Expect(t, "E-extend_prep-3")
		h := setup(t, []string{"yang_youji_bow"}, "extend_prep")
		h.skill("a", "extend_range", "b")
		assert.Equal(t, x.Ints("band"), band(h, "b"), "3 + 백보천양 1 + 확장 2")
		h.place("d", v6Unit{Side: "enemy", X: 11, Y: 6})
		_, err := h.try(Command{Kind: "attack", Actor: "b", Target: "d"})
		assert.NoError(t, err, "거리 6")
	})

	t.Run("E-extend_prep-4", func(t *testing.T) {
		x := v6Expect(t, "E-extend_prep-4")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 3, Traits: []string{"extend_prep", "virtue"}})
		h.place("b", v6Unit{Class: "archer", X: 5, Y: 6})
		h.place("c", v6Unit{Class: "archer", X: 6, Y: 6})
		h.setMP("a", 30)
		h.skill("a", "extend_range", "b")
		v6eStatuses(t, h, x.Sub("after"), "인덕: 사거리 강화가 인접 아군 c에게도")
	})
}
