package core

// 보충 영역 X: 예측 화면 = 실제(D-630·D-626). 공격 예측(Preview)·반격 예측(CounterDamage·CounterOdds)은 엔진이
// 화면에 내보내는 공개 API로 읽고, 기대값은 명세 손계산(expected-X.json)이다. 예측과 실제 실행을 둘 다 그 값과 비교한다.

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// v6xPreview is the attack forecast of a on v (the screen before the order).
func v6xPreview(h *v6H, a, v string) Preview {
	h.t.Helper()
	p, err := h.e.Preview(Command{Kind: "attack", Actor: a, Target: v})
	if err != nil {
		h.t.Fatalf("preview %s → %s: %v", a, v, err)
	}
	return p
}

// v6xCounter is the counter forecast of a's attack on v: v's most damage back and its chances.
type v6xCounter struct {
	Damage            int
	Hit, Crit, Double float64
	OK                bool
}

func v6xCounterOf(h *v6H, a, v string) v6xCounter {
	h.t.Helper()
	c := Command{Kind: "attack", Actor: a, Target: v}
	hit, crit, dbl, ok := h.e.CounterOdds(c)
	return v6xCounter{Damage: h.e.CounterDamage(c), Hit: hit, Crit: crit, Double: dbl, OK: ok}
}

// v6xChances compares a forecast's hit, critical and double chances with the expect object.
func v6xChances(t *testing.T, want v6X, hit, crit, dbl float64, what string) {
	t.Helper()
	assert.Equal(t, want.Float("hit"), hit, "%s hit", what)
	assert.Equal(t, want.Float("crit"), crit, "%s crit", what)
	assert.Equal(t, want.Float("double"), dbl, "%s double", what)
}

func TestV6X_Preview(t *testing.T) {
	t.Run("X-physical_power-1", func(t *testing.T) {
		x := v6Expect(t, "X-physical_power-1")
		setup := func() *v6H {
			h := v6Arena(t)
			h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"physical_power"}})
			h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6})
			return h
		}
		pv, cp := x.Sub("preview"), x.Sub("counter_preview")
		v6xAt100(t, pv.Float("damage_k"), pv.Int("damage_at100"))
		v6xAt100(t, pv.Float("crit_k"), pv.Int("crit_at100"))
		v6xAt100(t, cp.Float("crit_k"), cp.Int("at100"))

		h := setup()
		B := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("a", "physical_power") })
		Bd := h.rawDamage("d", "a", "")
		p := v6xPreview(h, "a", "d")
		v6xChances(t, pv, p.Hit, p.Crit, p.Double, "preview")
		assert.Equal(t, v6Floor(B, pv.Float("damage_k")), p.Damage["d"], "예측 피해")
		assert.Equal(t, v6Floor(B, pv.Float("crit_k")), p.CritDamage["d"], "예측 치명 피해")
		c := v6xCounterOf(h, "a", "d")
		require.True(t, c.OK, "d는 a에게 반격할 수 있다")
		v6xChances(t, cp, c.Hit, c.Crit, c.Double, "counter")
		assert.Equal(t, v6Floor(Bd, cp.Float("crit_k")), c.Damage, "반격 예측")

		for _, name := range []string{"plain", "critical"} {
			w := x.Sub(name)
			h := setup()
			h.sure()
			if name == "critical" {
				h.pin(rollCrit, 0)
			}
			r := h.attack("a", "d")
			v6xKs(t, h.blows(r, "a", "d"), B, []float64{w.Float("first_k")})
			v6xKs(t, h.blows(r, "d", "a"), Bd, []float64{w.Float("counter_k")})
			if name == "plain" {
				assert.Equal(t, p.Damage["d"], h.blows(r, "a", "d")[0].Damage, "예측 피해 = 실제 첫 타")
			} else {
				assert.Equal(t, p.CritDamage["d"], h.blows(r, "a", "d")[0].Damage, "예측 치명 피해 = 실제 치명 첫 타")
				assert.Equal(t, c.Damage, h.blows(r, "d", "a")[0].Damage, "반격 예측 = 실제 치명 반격")
			}
		}
	})

	t.Run("X-counter_art-1", func(t *testing.T) {
		x := v6Expect(t, "X-counter_art-1")
		aTraits := []string{"physical_power", "physical_power_2", "crit_boost", "crit_boost_2", "counter_ward"}
		dTraits := []string{"counter_art", "counter_art_2", "physical_ward"}
		setup := func() *v6H {
			h := v6Arena(t)
			h.place("a", v6Unit{X: 5, Y: 6, Traits: aTraits})
			h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6, Stats: [6]int{50, 50, 50, 50, 50, 120}, Traits: dTraits})
			return h
		}
		pv, cp := x.Sub("preview"), x.Sub("counter_preview")
		at := pv.Ints("at100")
		v6xAt100(t, pv.Float("damage_k"), at[0])
		v6xAt100(t, pv.Float("crit_k"), at[1])
		v6xAt100(t, cp.Float("crit_k"), cp.Int("at100"))

		h := setup()
		B := h.baseWithout("a", "d", "", func(f *v6H) {
			f.forget("a", aTraits...)
			f.forget("d", dTraits...)
		})
		Bd := h.baseWithout("d", "a", "", func(f *v6H) {
			f.forget("a", aTraits...)
			f.forget("d", dTraits...)
		})
		p := v6xPreview(h, "a", "d")
		v6xChances(t, pv, p.Hit, p.Crit, p.Double, "preview")
		assert.Equal(t, v6Floor(B, pv.Float("damage_k")), p.Damage["d"], "예측 피해")
		assert.Equal(t, v6Floor(B, pv.Float("crit_k")), p.CritDamage["d"], "예측 치명 피해")
		c := v6xCounterOf(h, "a", "d")
		require.True(t, c.OK)
		v6xChances(t, cp, c.Hit, c.Crit, c.Double, "counter")
		assert.Equal(t, v6Floor(Bd, cp.Float("crit_k")), c.Damage, "반격 예측")

		for _, name := range []string{"critical", "plain"} {
			w := x.Sub(name)
			h := setup()
			h.sure()
			h.pin(rollDouble, 0)
			if name == "critical" {
				h.pin(rollCrit, 0)
			}
			require.Greater(t, float64(h.unit("d").HP), B*(w.Floats("a_k")[0]+w.Floats("a_k")[1]), "준비: d가 두 타를 버틴다")
			r := h.attack("a", "d")
			v6xKs(t, h.blows(r, "a", "d"), B, w.Floats("a_k"))
			v6xKs(t, h.blows(r, "d", "a"), Bd, w.Floats("d_k"))
			first, back := h.blows(r, "a", "d"), h.blows(r, "d", "a")
			if name == "plain" && len(first) > 0 {
				assert.Equal(t, p.Damage["d"], first[0].Damage, "예측 피해 = 실제 첫 타")
			}
			if name == "critical" && len(first) > 0 && len(back) > 0 {
				assert.Equal(t, p.CritDamage["d"], first[0].Damage, "예측 치명 피해 = 실제 치명 첫 타")
				assert.Equal(t, c.Damage, back[0].Damage, "반격 예측 = 실제 치명 반격 첫 타")
			}
		}
	})

	t.Run("X-crit_boost-1", func(t *testing.T) {
		x := v6Expect(t, "X-crit_boost-1")
		setup := func() *v6H {
			h := v6Arena(t)
			h.place("a", v6Unit{Level: 30, Stats: [6]int{50, 50, 50, 120, 120, 50}, X: 5, Y: 6,
				Traits: []string{"crit_boost", "fist_art", "fist_art_2", "double_power"}})
			h.place("d", v6Unit{Side: "enemy", Stats: [6]int{50, 50, 50, 10, 10, 120}, X: 6, Y: 6})
			return h
		}
		h := setup()
		assert.Equal(t, x.Float("crit_chance"), h.critChance("a", "d", ""))
		assert.Equal(t, x.Float("double_chance"), h.doubleChance("a", "d", ""))
		B := h.baseWithout("a", "d", "", nil)
		pv := x.Sub("preview")
		p := v6xPreview(h, "a", "d")
		assert.Equal(t, pv.Float("crit"), p.Crit, "예측 치명률")
		assert.Equal(t, pv.Float("double"), p.Double, "예측 연타율은 100에서 자른다")
		assert.Equal(t, v6Floor(B, pv.Float("damage_k")), p.Damage["d"])
		assert.Equal(t, v6Floor(B, pv.Float("crit_k")), p.CritDamage["d"])
		for _, roll := range []int{89, 90} {
			w := x.Sub(map[int]string{89: "at_89", 90: "at_90"}[roll])
			h := setup()
			h.sure()
			h.pin(rollCrit, roll)
			ks := w.Floats("k")
			require.Greater(t, float64(h.unit("d").HP), B*(ks[0]+ks[1]), "준비: d가 두 타를 버틴다")
			bs := h.blows(h.attack("a", "d"), "a", "d")
			v6xKs(t, bs, B, ks)
			crits := []bool{}
			for _, b := range bs {
				crits = append(crits, b.Crit)
			}
			assert.Equal(t, w.list("crit"), v6xAny(crits), "치명 난수 %d", roll)
			if len(bs) > 0 {
				if roll == 89 {
					assert.Equal(t, p.CritDamage["d"], bs[0].Damage, "예측 치명 피해 = 실제")
				} else {
					assert.Equal(t, p.Damage["d"], bs[0].Damage, "예측 피해 = 실제")
				}
			}
		}
	})

	t.Run("X-charge_aim-1", func(t *testing.T) {
		x := v6Expect(t, "X-charge_aim-1")
		setup := func() *v6H {
			h := v6Arena(t)
			h.place("a", v6Unit{X: 1, Y: 6, Traits: []string{"charge_aim", "charge_aim_2"}})
			h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6, Stats: [6]int{50, 50, 50, 50, 50, 100}}) // 매력 100: 치명 두 타를 버틸 병력
			h.move("a", 5, 6)
			return h
		}
		h := setup()
		require.Equal(t, x.Int("steps"), h.unit("a").Steps)
		B0 := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("a", "charge_aim", "charge_aim_2") })
		Bp := B0 + x.Float("pierce")*float64(h.stats("d").Defense) // 0.2절: D × (1 − 관통)
		pv := x.Sub("preview")
		p := v6xPreview(h, "a", "d")
		v6xChances(t, pv, p.Hit, p.Crit, p.Double, "preview")
		assert.Equal(t, v6Floor(Bp, pv.Float("damage_k")), p.Damage["d"], "예측 피해(기습 관통)")
		assert.Equal(t, v6Floor(Bp, pv.Float("crit_k")), p.CritDamage["d"], "예측 치명 피해")
		for _, name := range []string{"plain", "critical"} {
			w := x.Sub(name)
			h := setup()
			h.sure()
			h.pin(rollDouble, 0)
			if name == "critical" {
				h.pin(rollCrit, 0)
			}
			bs := h.blows(h.attack("a", "d"), "a", "d")
			require.Len(t, bs, 2, "%s: 두 타", name)
			assert.Equal(t, v6Floor(Bp, w.Float("first_k")), bs[0].Damage, "%s 첫 타", name)
			assert.Equal(t, v6Floor(Bp, w.Float("second_k")), bs[1].Damage, "%s 둘째 타", name)
			want := p.Damage["d"]
			if name == "critical" {
				want = p.CritDamage["d"]
			}
			assert.Equal(t, want, bs[0].Damage, "%s: 예측 = 실제 첫 타", name)
		}
	})

	t.Run("X-counter_art-2", func(t *testing.T) {
		x := v6Expect(t, "X-counter_art-2")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"counter_art"}})
		h.setMP("a", 30)
		h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: []string{"physical_power"}})
		h.skill("a", "counter", "a")
		assert.Equal(t, x.Int("mp_after_prep"), h.unit("a").MP)
		h.wait("a")
		h.endSide()
		require.Equal(t, "enemy", h.e.state.Turn, "적 차례")
		pv, cp := x.Sub("preview"), x.Sub("counter_preview")
		v6xAt100(t, cp.Float("crit_k"), cp.Int("at100"))
		Bd := h.baseWithout("d", "a", "", func(f *v6H) { f.forget("d", "physical_power") })
		Ba := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("d", "physical_power") })
		p := v6xPreview(h, "d", "a")
		v6xChances(t, pv, p.Hit, p.Crit, p.Double, "preview")
		assert.Equal(t, v6Floor(Bd, pv.Float("damage_k")), p.Damage["a"], "예측 피해")
		assert.Equal(t, v6Floor(Bd, pv.Float("crit_k")), p.CritDamage["a"], "예측 치명 피해")
		c := v6xCounterOf(h, "d", "a")
		require.True(t, c.OK)
		v6xChances(t, cp, c.Hit, c.Crit, c.Double, "counter")
		assert.Equal(t, v6Floor(Ba, cp.Float("crit_k")), c.Damage, "반격 예측(반격술 준비)")

		cr := x.Sub("critical")
		h.sure()
		h.pin(rollCrit, 0)
		r := h.attack("d", "a")
		v6xKs(t, h.blows(r, "d", "a"), Bd, []float64{cr.Float("d_k")})
		v6xKs(t, h.blows(r, "a", "d"), Ba, []float64{cr.Float("a_counter_k")})
		if bs := h.blows(r, "a", "d"); len(bs) > 0 {
			assert.Equal(t, c.Damage, bs[0].Damage, "반격 예측 = 실제")
		}
		if bs := h.blows(r, "d", "a"); len(bs) > 0 {
			assert.Equal(t, p.CritDamage["a"], bs[0].Damage, "예측 치명 피해 = 실제")
		}
	})
}

// v6xAny turns bools into the []any an expect list reads as.
func v6xAny(bs []bool) []any {
	out := []any{}
	for _, b := range bs {
		out = append(out, b)
	}
	return out
}
