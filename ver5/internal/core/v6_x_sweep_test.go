package core

// 보충 영역 X: 기습·지리활용은 명령한 직접 공격에만(요극·협동 제외, D-130·D-627·D-309), 급소는 막힌 타격에 피해가
// 없다(경계 상태, D-410·P-401). 기대값은 expected-X.json에서만 읽는다.

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestV6X_SweepLead(t *testing.T) {
	t.Run("X-halberd_sweep-1", func(t *testing.T) {
		x := v6Expect(t, "X-halberd_sweep-1")
		setup := func(roll int) *v6H {
			h := v6Arena(t)
			h.place("p", v6Unit{Class: "pikeman", X: 1, Y: 6, Equip: []string{"fangtian_halberd"}, Traits: []string{"charge_aim", "charge_aim_2"}})
			h.place("d1", v6Unit{Side: "enemy", Class: "pikeman", X: 6, Y: 6})
			h.setHP("d1", 1)
			h.place("d3", v6Unit{Side: "enemy", Class: "pikeman", X: 5, Y: 7})
			h.move("p", 5, 6)
			h.sure()
			h.pin(rollHit, roll)
			return h
		}
		h := setup(80)
		require.Equal(t, x.Int("steps"), h.unit("p").Steps)
		assert.Equal(t, x.Float("first_hit"), h.hitChance("p", "d1", ""), "명령한 공격 첫 타: 80 + 3×4")
		plain := h.fork()
		plain.forget("p", "charge_aim", "charge_aim_2")
		require.Equal(t, x.Float("sweep_hit"), plain.hitChance("p", "d3", ""), "준비: 기습 없는 자연 명중 80(순발비 1)")

		at80 := x.Sub("at_80")
		r := h.attack("p", "d1")
		d1 := h.blows(r, "p", "d1")
		require.NotEmpty(t, d1)
		assert.Equal(t, at80.Bool("d1_hit"), d1[0].Hit, "첫 타는 92%라 난수 80에서 명중")
		sw := h.blows(r, "p", "d3")
		require.Len(t, sw, 1, "요극 한 타: %+v", sw)
		assert.Equal(t, at80.Bool("sweep_hit"), sw[0].Hit, "요극 타격에는 기습 명중 가산이 없다")

		at79 := x.Sub("at_79")
		v6xAt100(t, at79.Float("sweep_k"), at79.Int("at100"))
		h = setup(79)
		B0 := h.baseWithout("p", "d3", "", func(f *v6H) { f.forget("p", "charge_aim", "charge_aim_2") })
		require.Greater(t, h.rawDamage("p", "d3", ""), B0, "준비: 기습 관통이 첫 타 B를 바꾼다(요극에 붙으면 드러남)")
		sw = h.blows(h.attack("p", "d1"), "p", "d3")
		require.Len(t, sw, 1, "요극 한 타: %+v", sw)
		assert.Equal(t, at79.Bool("sweep_hit"), sw[0].Hit)
		assert.Equal(t, v6Floor(B0, at79.Float("sweep_k")), sw[0].Damage, "요극 피해에 기습 관통 없음")
	})

	t.Run("X-terrain_use-1", func(t *testing.T) {
		x := v6Expect(t, "X-terrain_use-1")
		h := v6Arena(t)
		h.place("p", v6Unit{Class: "pikeman", X: 5, Y: 6, Equip: []string{"fangtian_halberd"}, Traits: []string{"terrain_use", "reprisal"}})
		h.place("d1", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.setHP("d1", 1)
		h.place("d3", v6Unit{Side: "enemy", X: 5, Y: 7})
		h.setHP("d3", 1500)
		h.mark(5, 7, "earth", 3)
		require.Equal(t, x.Str("mark_cell"), h.cell(5, 7), "준비: d3 칸에 돌무더기")
		h.sure()
		h.status("p", "reprisal", 2, 0)
		v6xAt100(t, x.Float("sweep_k"), x.Int("at100"))
		B := h.baseWithout("p", "d3", "", func(f *v6H) {
			f.forget("p", "terrain_use", "reprisal")
			f.unstatus("p", "reprisal")
		})
		sw := h.blows(h.attack("p", "d1"), "p", "d3")
		v6xKs(t, sw, B, []float64{x.Float("sweep_k")})
	})

	t.Run("X-charge_aim-2", func(t *testing.T) {
		x := v6Expect(t, "X-charge_aim-2")
		setup := func(roll int) *v6H {
			h := v6Arena(t)
			h.place("p", v6Unit{X: 1, Y: 6, Traits: []string{"charge_aim", "charge_aim_2", "assist"}})
			h.place("w", v6Unit{X: 6, Y: 5})
			h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6})
			h.move("p", 5, 6)
			h.sure()
			h.pin(rollHit, roll)
			return h
		}
		h := setup(80)
		require.Equal(t, x.Int("steps"), h.unit("p").Steps)
		plain := h.fork()
		plain.forget("p", "charge_aim", "charge_aim_2")
		require.Equal(t, x.Float("assist_hit"), plain.hitChance("p", "d", ""), "준비: 기습 없는 자연 명중 80")
		as := h.blows(h.attack("w", "d"), "p", "d")
		require.Len(t, as, 1, "협동 한 타: %+v", as)
		assert.Equal(t, x.Sub("at_80").Bool("assist_hit"), as[0].Hit, "협동 타격에는 기습 명중 가산이 없다")

		at79 := x.Sub("at_79")
		v6xAt100(t, at79.Float("assist_k"), at79.Int("at100"))
		h = setup(79)
		B0 := h.baseWithout("p", "d", "", func(f *v6H) { f.forget("p", "charge_aim", "charge_aim_2") })
		require.Greater(t, h.rawDamage("p", "d", ""), B0, "준비: 기습 관통이 첫 타 B를 바꾼다")
		as = h.blows(h.attack("w", "d"), "p", "d")
		require.Len(t, as, 1, "협동 한 타: %+v", as)
		assert.Equal(t, at79.Bool("assist_hit"), as[0].Hit)
		assert.Equal(t, v6Floor(B0, at79.Float("assist_k")), as[0].Damage, "협동 피해에 기습 관통 없음")
	})
}

func TestV6X_VitalBlock(t *testing.T) {
	t.Run("X-vital_strike-1", func(t *testing.T) {
		x := v6Expect(t, "X-vital_strike-1")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"vital_strike"}})
		h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.status("d", "guard", 2, 0)
		h.sure()
		assert.Equal(t, x.Float("hit_chance"), h.hitChance("a", "d", ""), "경계 상태가 근접 타격을 막는다")
		bs := h.blows(h.attack("a", "d"), "a", "d")
		require.Len(t, bs, x.Int("blows"), "%+v", bs)
		assert.Equal(t, x.Bool("miss"), bs[0].Miss)
		assert.Equal(t, x.Int("damage"), bs[0].Damage, "막힌 타격에는 급소 피해가 없다(D-410)")
	})

	t.Run("X-vital_strike-2", func(t *testing.T) {
		x := v6Expect(t, "X-vital_strike-2")
		setup := func(roll int) *v6H {
			h := v6Arena(t)
			h.place("a", v6Unit{Class: "archer", X: 3, Y: 6, Traits: []string{"vital_strike"}})
			h.place("d", v6Unit{Side: "enemy", X: 5, Y: 6})
			h.status("d", "guard", 2, 0)
			h.sure()
			h.pin(rollHit, roll)
			return h
		}
		v6xAt100(t, x.Float("miss_k"), x.Int("miss_at100"))
		v6xAt100(t, x.Float("hit_k"), x.Int("hit_at100"))
		h := setup(99)
		hc := h.hitChance("a", "d", "")
		assert.Equal(t, x.Bool("blocked"), hc == 0, "경계 상태는 사격을 막지 않는다 (명중률 %.2f)", hc)
		require.LessOrEqual(t, hc, 99.0, "준비: 난수 99가 빗나가게 하는 명중률")
		B := h.rawDamage("a", "d", "")
		bs := h.blows(h.attack("a", "d"), "a", "d")
		require.Len(t, bs, 1, "%+v", bs)
		assert.True(t, bs[0].Miss, "명중 판정에서 빗나감")
		assert.Equal(t, v6Floor(B, x.Float("miss_k")), bs[0].Damage, "빗나간 사격의 급소")
		h = setup(0)
		v6xKs(t, h.blows(h.attack("a", "d"), "a", "d"), B, []float64{x.Float("hit_k")})
	})

	t.Run("X-vital_strike-3", func(t *testing.T) {
		x := v6Expect(t, "X-vital_strike-3")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"vital_strike", "physical_power", "relentless"}})
		h.setMP("a", 60)
		h.place("b", v6Unit{Class: "archer", X: 6, Y: 8, Traits: []string{"vital_strike", "physical_power"}})
		h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.status("d", "guard", 2, 0)
		h.sure()
		h.pin(rollHit, 99)
		require.LessOrEqual(t, h.hitChance("b", "d", ""), 99.0, "준비: 난수 99가 b의 사격을 빗나가게 한다")
		Bb := h.baseWithout("b", "d", "", func(f *v6H) { f.forget("b", "physical_power") })
		v6xAt100(t, x.Float("b_miss_k"), x.Int("b_at100"))
		h.skill("a", "relentless_prep", "a")
		bs := h.blows(h.attack("a", "d"), "a", "d")
		require.Len(t, bs, x.Int("a_blows"), "연전 준비: 두 타 %+v", bs)
		got := []int{}
		for _, b := range bs {
			got = append(got, b.Damage)
		}
		assert.Equal(t, x.Ints("a_damage"), got, "경계 상태가 막은 두 타에 급소 피해 없음")
		for i, b := range bs {
			assert.True(t, b.Miss, "a의 %d번째 타는 막혀 빗나감", i+1)
		}
		sh := h.blows(h.attack("b", "d"), "b", "d")
		require.Len(t, sh, 1, "%+v", sh)
		assert.True(t, sh[0].Miss)
		assert.Equal(t, v6Floor(Bb, x.Float("b_miss_k")), sh[0].Damage, "사격은 막기가 아님: 급소 B×1.1×0.7")
	})
}
