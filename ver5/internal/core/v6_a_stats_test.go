
package core

// 영역 A — 능력치 계수(rules-traits.md 0.8: 전투 수치 = floor(기본 × (1 + Σ가산)))와 명중(0.5).
// 능력치: 결사·일당백·일기당천·일신시담·밀집대형·방패술·사기 증가. 명중: 기습·공격명중률증가·보법·백발백중.
// 기본 수치는 시험하는 특성·상태를 뺀 대조(fork)의 전투 수치다. 같은 경보병끼리의 기본 명중은 80(HitCurve 비 1).

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// v6aAround places units of side around (5,6) at the offsets given, ids prefix+number.
func v6aAround(h *v6H, side, prefix string, offsets ...[2]int) {
	for i, o := range offsets {
		h.place(prefix+strconv.Itoa(i+1), v6Unit{Side: side, X: 5 + o[0], Y: 6 + o[1]})
	}
}

var v6aRing = [][2]int{{-1, -1}, {0, -1}, {1, -1}, {-1, 0}, {1, 0}, {-1, 1}, {0, 1}, {1, 1}}

// v6aCoeffs checks a's attack and defense against their bases with attack_coeff and defense_coeff.
func v6aCoeffs(t *testing.T, h *v6H, x v6X, id string, base Stats) {
	t.Helper()
	got := h.stats(id)
	v6aCoeff(t, x, "attack", base.Attack, got.Attack)
	v6aCoeff(t, x, "defense", base.Defense, got.Defense)
}

func TestV6A_Stats(t *testing.T) {
	// 결사: 병력이 50% 아래로 줄어든 비율만큼 공격 계수에 가산(20%면 +0.3).
	t.Run("A-do_or_die-1", func(t *testing.T) {
		x := v6Expect(t, "A-do_or_die-1")
		h := v6Arena(t)
		// 매력 60: 최대 병력 2,070, 5로 나누어떨어진다(매력 50이면 부동소수 오차로 2,019).
		h.place("a", v6Unit{Stats: [6]int{50, 50, 50, 50, 50, 60}, X: 5, Y: 6, Traits: []string{"do_or_die"}})
		base := h.stats("a") // 병력 최대: 결사 0
		h.setHP("a", h.maxHP("a")/5)
		v6aCoeffs(t, h, x, "a", base)
	})

	t.Run("A-do_or_die-2", func(t *testing.T) {
		x := v6Expect(t, "A-do_or_die-2")
		for name, c := range map[string]struct {
			trait string
			div   int
		}{"half": {"do_or_die", 2}, "stage2": {"do_or_die_2", 5}, "stage1_defense": {"do_or_die", 5}} {
			v := x.Sub(name)
			h := v6Arena(t)
			h.place("a", v6Unit{Stats: [6]int{50, 50, 50, 50, 50, 60}, X: 5, Y: 6, Traits: []string{c.trait}})
			base := h.stats("a")
			h.setHP("a", h.maxHP("a")/c.div)
			v6aCoeffs(t, h, v, "a", base)
		}
	})

	// 적 E(궁병, 공격력 저하)가 쏜 약화와 결사 2단계가 한 계수에 더해진다: 공 1 + 0.3 − 0.2, 방 1 + 0.3.
	// 이어서 a가 E(물리피해감소 2단계 + 인내)를 친다: K = 1 − 0.2 − 0.3.
	t.Run("A-do_or_die-3", func(t *testing.T) {
		x := v6Expect(t, "A-do_or_die-3")
		h := v6Arena(t)
		h.place("a", v6Unit{Stats: [6]int{50, 50, 50, 50, 50, 60}, X: 5, Y: 6, Traits: []string{"do_or_die_2"}})
		h.place("E", v6Unit{Side: "enemy", Class: "archer", X: 7, Y: 6, Traits: []string{"spell_lower_attack", "physical_ward_2"}})
		h.sure()
		base := h.stats("a")
		h.endSide()
		h.attack("E", "a")
		h.endSide()
		require.Equal(t, "ally", h.e.state.Turn)
		st := h.statusOf("a", "attack")
		assert.Equal(t, x.Ints("attack_status"), []int{st.Turns, st.Value}, "E's hit left the attack debuff")
		h.setHP("a", h.maxHP("a")/5)
		v6aCoeffs(t, h, x, "a", base)
		h.moveTo("a", 6, 6)
		h.status("E", "physical_guard", 3, 1)
		B := h.baseWithout("a", "E", "", func(f *v6H) {
			f.forget("E", "physical_ward_2")
			f.unstatus("E", "physical_guard")
		})
		v6aK(t, x, "first", B, v6aOne(t, v6aLanded(t, h, h.attack("a", "E"), "a", "E")).Damage)
	})

	// 일당백: 주변 8칸 적 1명당 방어 +0.04(2단계는 공·방 각각), 아군이 곁에 있어도.
	t.Run("A-hundred_foes-1", func(t *testing.T) {
		x := v6Expect(t, "A-hundred_foes-1")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"hundred_foes"}})
		v6aAround(h, "enemy", "E", [2]int{-1, 0}, [2]int{1, 0})
		v6aCoeffs(t, h, x, "a", v6aStats(h, "a", func(f *v6H) { f.forget("a", "hundred_foes") }))
	})

	t.Run("A-hundred_foes-2", func(t *testing.T) {
		x := v6Expect(t, "A-hundred_foes-2")
		v := x.Sub("stage2_three_foes_one_ally")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"hundred_foes_2"}})
		v6aAround(h, "enemy", "E", [2]int{-1, 0}, [2]int{1, 0}, [2]int{1, 1})
		v6aAround(h, "ally", "Z", [2]int{0, -1})
		v6aCoeffs(t, h, v, "a", v6aStats(h, "a", func(f *v6H) { f.forget("a", "hundred_foes_2") }))

		v = x.Sub("eight")
		h = v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"hundred_foes"}})
		v6aAround(h, "enemy", "E", v6aRing...)
		v6aCoeffs(t, h, v, "a", v6aStats(h, "a", func(f *v6H) { f.forget("a", "hundred_foes") }))

		v = x.Sub("none_adjacent")
		h = v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"hundred_foes"}})
		v6aAround(h, "enemy", "E", [2]int{2, 0})
		v6aCoeffs(t, h, v, "a", v6aStats(h, "a", func(f *v6H) { f.forget("a", "hundred_foes") }))
	})

	// 일당백 2단계·일기당천·일신시담은 한 계수에 더한다: 적 2명·아군 없음이면 1 + 0.08 + 0.1 + 0.1.
	t.Run("A-hundred_foes-3", func(t *testing.T) {
		x := v6Expect(t, "A-hundred_foes-3")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"hundred_foes_2", "lone_warrior", "daring"}})
		v6aAround(h, "enemy", "E", [2]int{-1, 0}, [2]int{1, 0})
		strip := func(f *v6H) { f.forget("a", "hundred_foes_2", "lone_warrior", "daring") }
		base := v6aStats(h, "a", strip)
		v6aCoeffs(t, h, x.Sub("alone"), "a", base)
		h.place("Z", v6Unit{X: 5, Y: 5})
		v6aCoeffs(t, h, x.Sub("ally_beside"), "a", v6aStats(h, "a", strip))
	})

	// 일기당천: 주변 8칸에 아군이 없으면 공·방 +0.1.
	t.Run("A-lone_warrior-1", func(t *testing.T) {
		x := v6Expect(t, "A-lone_warrior-1")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"lone_warrior"}})
		v6aCoeffs(t, h, x, "a", v6aStats(h, "a", func(f *v6H) { f.forget("a", "lone_warrior") }))
	})

	t.Run("A-lone_warrior-2", func(t *testing.T) {
		x := v6Expect(t, "A-lone_warrior-2")
		for name, c := range map[string]struct {
			side string
			at   [2]int
		}{"diagonal_ally": {"ally", [2]int{1, 1}}, "ally_two_away": {"ally", [2]int{2, 0}}, "enemy_adjacent": {"enemy", [2]int{1, 0}}} {
			v := x.Sub(name)
			h := v6Arena(t)
			h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"lone_warrior"}})
			v6aAround(h, c.side, "Q", c.at)
			v6aCoeffs(t, h, v, "a", v6aStats(h, "a", func(f *v6H) { f.forget("a", "lone_warrior") }))
		}
	})

	// a(일기당천·물리피해증가)가 E(일당백 1단계)를 친다: E에게 a는 주변 적 1명 → E 방어 +0.04.
	t.Run("A-lone_warrior-3", func(t *testing.T) {
		x := v6Expect(t, "A-lone_warrior-3")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"lone_warrior", "physical_power"}})
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: []string{"hundred_foes"}})
		h.sure()
		aBase := v6aStats(h, "a", func(f *v6H) { f.forget("a", "lone_warrior") })
		eBase := v6aStats(h, "E", func(f *v6H) { f.forget("E", "hundred_foes") })
		v6aCoeff(t, x, "attack", aBase.Attack, h.stats("a").Attack)
		v6aCoeff(t, x, "enemy_defense", eBase.Defense, h.stats("E").Defense)
		B := h.baseWithout("a", "E", "", func(f *v6H) { f.forget("a", "physical_power") })
		v6aK(t, x, "first", B, v6aOne(t, v6aLanded(t, h, h.attack("a", "E"), "a", "E")).Damage)
	})

	// 일신시담: 일기당천과 같은 조건·값, 선행 없이 혼자도 발휘, 둘이면 +0.2.
	t.Run("A-daring-1", func(t *testing.T) {
		x := v6Expect(t, "A-daring-1")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"daring"}})
		v6aCoeffs(t, h, x, "a", v6aStats(h, "a", func(f *v6H) { f.forget("a", "daring") }))
	})

	t.Run("A-daring-2", func(t *testing.T) {
		x := v6Expect(t, "A-daring-2")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"daring", "lone_warrior"}})
		strip := func(f *v6H) { f.forget("a", "daring", "lone_warrior") }
		v6aCoeffs(t, h, x.Sub("both_alone"), "a", v6aStats(h, "a", strip))
		h.place("Z", v6Unit{X: 4, Y: 7})
		v6aCoeffs(t, h, x.Sub("ally_beside"), "a", v6aStats(h, "a", strip))
	})

	// 전지형보조(지형 배율 +0.1)와 일신시담(+0.1)은 곱: 공격 항 = floor(A0 × 1.1) × 1.1, 받을 때 방어 항도 같다.
	// raw = A × af − D × tf + (레벨 + 10) × 20 이므로 대조 raw0에서 바뀐 항만 바꿔 기대값을 만든다.
	t.Run("A-daring-3", func(t *testing.T) {
		x := v6Expect(t, "A-daring-3")
		h := v6aDuel(t, v6Unit{X: 5, Y: 6, Traits: []string{"daring", "terrain_footing"}}, v6Unit{X: 6, Y: 6})
		strip := func(f *v6H) { f.forget("a", "daring", "terrain_footing") }
		lone, tf := x.Float("lone_coeff"), x.Float("terrain_factor")
		assert.Equal(t, x.Int("product_at100"), v6Floor(float64(v6Floor(100, lone)), tf), "floor(100 × 1.1) × 1.1")
		base := v6aStats(h, "a", strip)
		f := h.fork()
		strip(f)
		raw0, back0 := f.rawDamage("a", "d", ""), f.rawDamage("d", "a", "")
		A := v6Floor(float64(base.Attack), lone)
		D := v6Floor(float64(base.Defense), lone)
		assert.Equal(t, A, h.stats("a").Attack)
		assert.Equal(t, D, h.stats("a").Defense)
		assert.InDelta(t, raw0-float64(base.Attack)+float64(A)*tf, h.rawDamage("a", "d", ""), 1e-6, "attacking: A × 1.1")
		assert.InDelta(t, back0+float64(base.Defense)-float64(D)*tf, h.rawDamage("d", "a", ""), 1e-6, "defending: D × 1.1")
	})

	// 밀집대형: 주변 8칸 아군 1명당 방어 +0.03(2단계 공·방).
	t.Run("A-formation_guard-1", func(t *testing.T) {
		x := v6Expect(t, "A-formation_guard-1")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"formation_guard"}})
		v6aAround(h, "ally", "Z", [2]int{0, -1}, [2]int{0, 1})
		v6aCoeffs(t, h, x, "a", v6aStats(h, "a", func(f *v6H) { f.forget("a", "formation_guard") }))
	})

	t.Run("A-formation_guard-2", func(t *testing.T) {
		x := v6Expect(t, "A-formation_guard-2")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"formation_guard_2"}})
		v6aAround(h, "ally", "Z", [2]int{0, -1}, [2]int{-1, 1}, [2]int{1, 1}, [2]int{2, 0}) // 셋은 8칸 안, 하나는 2칸
		v6aAround(h, "enemy", "E", [2]int{1, 0})
		v6aCoeffs(t, h, x, "a", v6aStats(h, "a", func(f *v6H) { f.forget("a", "formation_guard_2") }))
	})

	// 적이 건 공격력 약화(−0.2)와 밀집대형 2단계(+0.09)는 한 계수에 더한다. 이어서 E(물리피해감소)를 친다.
	t.Run("A-formation_guard-3", func(t *testing.T) {
		x := v6Expect(t, "A-formation_guard-3")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"formation_guard_2"}})
		v6aAround(h, "ally", "Z", [2]int{0, -1}, [2]int{-1, 0}, [2]int{0, 1})
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: []string{"physical_ward"}})
		h.sure()
		h.debuff("a", "attack")
		v6aCoeffs(t, h, x, "a", v6aStats(h, "a", func(f *v6H) {
			f.forget("a", "formation_guard_2")
			f.unstatus("a", "attack")
		}))
		B := h.baseWithout("a", "E", "", func(f *v6H) { f.forget("E", "physical_ward") })
		v6aK(t, x, "first", B, v6aOne(t, v6aLanded(t, h, h.attack("a", "E"), "a", "E")).Damage)
	})

	// 방패술: 원거리 물리 타격을 받을 때 방어 계수 +0.1(2단계 +0.2). raw = B0 + D0 − floor(D0 × 계수).
	t.Run("A-shield_art-1", func(t *testing.T) {
		x := v6Expect(t, "A-shield_art-1")
		h := v6aDuel(t, v6Unit{Class: "archer", X: 3, Y: 6}, v6Unit{X: 5, Y: 6, Traits: []string{"shield_art"}})
		B0 := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("d", "shield_art") })
		D0 := h.stats("d").Defense
		want := B0 + float64(D0) - float64(v6Floor(float64(D0), x.Float("shot_defense_coeff")))
		assert.Equal(t, v6Floor(want, 1), v6aFirst(t, h).Damage)
	})

	t.Run("A-shield_art-2", func(t *testing.T) {
		x := v6Expect(t, "A-shield_art-2")
		v := x.Sub("stage2")
		h := v6aDuel(t, v6Unit{Class: "archer", X: 3, Y: 6}, v6Unit{X: 5, Y: 6, Traits: []string{"shield_art_2"}})
		B0 := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("d", "shield_art_2") })
		D0 := h.stats("d").Defense
		want := B0 + float64(D0) - float64(v6Floor(float64(D0), v.Float("shot_defense_coeff")))
		assert.Equal(t, v6Floor(want, 1), v6aFirst(t, h).Damage)

		v = x.Sub("melee")
		h = v6aDuel(t, v6Unit{X: 5, Y: 6}, v6Unit{X: 6, Y: 6, Traits: []string{"shield_art_2"}})
		B0 = h.baseWithout("a", "d", "", func(f *v6H) { f.forget("d", "shield_art_2") })
		v6aK(t, v, "first", B0, v6aFirst(t, h).Damage)
	})

	// 방패술 2단계 대상에게 궁병(방어력 저하·원거리 위력)이 두 번 쏜다. 첫 타: 방어 계수 1.2, K 1 + 0.1.
	// 첫 타가 건 방어력 약화 뒤 둘째 타: 방어 계수 1 − 0.2 + 0.2 = 1.0(D0 그대로), K 0.5 + 0.1.
	t.Run("A-shield_art-3", func(t *testing.T) {
		x := v6Expect(t, "A-shield_art-3")
		h := v6aDuel(t, v6Unit{Class: "archer", Level: 30, Stats: [6]int{50, 50, 50, 120, 50, 50}, X: 3, Y: 6, Traits: []string{"spell_lower_defense", "range_power"}},
			v6Unit{Stats: [6]int{50, 50, 50, 10, 50, 120}, X: 5, Y: 6, Traits: []string{"shield_art_2"}})
		h.pin(rollDouble, 0)
		B0 := h.baseWithout("a", "d", "", func(f *v6H) {
			f.forget("a", "range_power", "spell_lower_defense")
			f.forget("d", "shield_art_2")
		})
		D0 := h.stats("d").Defense
		bs := v6aLanded(t, h, h.attack("a", "d"), "a", "d")
		require.Len(t, bs, 2)
		first := B0 + float64(D0) - float64(v6Floor(float64(D0), x.Float("first_defense_coeff")))
		v6aK(t, x, "first", first, bs[0].Damage)
		second := B0 + float64(D0) - float64(v6Floor(float64(D0), x.Float("second_defense_coeff")))
		v6aK(t, x, "second", second, bs[1].Damage)
	})

	// 사기 증가: 사기 계수 +0.1(강화 +0.2와 합산, 현행 곱셈에서 바뀜). 주장·부관이 함께 가져도 한 번.
	t.Run("A-morale_increase-1", func(t *testing.T) {
		x := v6Expect(t, "A-morale_increase-1")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"morale_increase"}})
		base := v6aStats(h, "a", func(f *v6H) { f.forget("a", "morale_increase") })
		v6aCoeff(t, x, "morale", base.Morale, h.stats("a").Morale)
	})

	t.Run("A-morale_increase-2", func(t *testing.T) {
		x := v6Expect(t, "A-morale_increase-2")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"morale_increase"}, Deputy: &v6Unit{Stats: [6]int{10, 10, 10, 10, 10, 10}, Traits: []string{"morale_increase"}}})
		base := v6aStats(h, "a", func(f *v6H) {
			f.forget("a", "morale_increase")
			f.forget("a_dep", "morale_increase")
		})
		v6aCoeff(t, x, "morale", base.Morale, h.stats("a").Morale)
	})

	// 사기 증가 + 사기 강화 = 1.3. 적 E(사기 저하)의 공격이 강화를 상쇄하면 1.1.
	t.Run("A-morale_increase-3", func(t *testing.T) {
		x := v6Expect(t, "A-morale_increase-3")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"morale_increase"}})
		h.place("E", v6Unit{Side: "enemy", Class: "archer", X: 7, Y: 6, Traits: []string{"spell_lower_morale"}})
		h.sure()
		h.buff("a", "morale")
		base := v6aStats(h, "a", func(f *v6H) {
			f.forget("a", "morale_increase")
			f.unstatus("a", "morale")
		})
		v6aCoeff(t, x.Sub("buffed"), "morale", base.Morale, h.stats("a").Morale)
		h.endSide()
		h.attack("E", "a")
		st := h.statusOf("a", "morale")
		v := x.Sub("after_hit")
		assert.Equal(t, v.Ints("morale_status"), []int{st.Turns, st.Value})
		v6aCoeff(t, v, "morale", base.Morale, h.stats("a").Morale)
	})
}

func TestV6A_Hit(t *testing.T) {
	// v6aHitRoll places the duel by setup, pins the hit roll and reports whether a's first blow at d landed.
	hitAt := func(t *testing.T, setup func() *v6H, roll int) bool {
		t.Helper()
		h := setup()
		h.pin(rollHit, roll)
		bs := h.blows(h.attack("a", "d"), "a", "d")
		require.NotEmpty(t, bs)
		return bs[0].Hit
	}
	// v6aHitCase checks the chance h gives and the two rolls around it: P−1 lands, P misses.
	hitCase := func(t *testing.T, x v6X, setup func() *v6H) {
		t.Helper()
		p := x.Int("hit_chance")
		assert.InDelta(t, x.Float("hit_chance"), setup().hitChance("a", "d", ""), 1e-9, "%s: hit chance", x.path)
		assert.Equal(t, x.Bool("hit_below"), hitAt(t, setup, p-1), "%s: roll %d", x.path, p-1)
		if p < 100 {
			assert.Equal(t, x.Bool("hit_at"), hitAt(t, setup, p), "%s: roll %d", x.path, p)
		}
	}

	// 기습: 이번 차례 걸은 칸당 물리 명중 +3%p. 3칸 → 89.
	t.Run("A-charge_aim-1", func(t *testing.T) {
		x := v6Expect(t, "A-charge_aim-1")
		setup := func() *v6H {
			h := v6aDuel(t, v6Unit{X: 2, Y: 6, Traits: []string{"charge_aim"}}, v6Unit{X: 6, Y: 6})
			h.move("a", 5, 6)
			return h
		}
		ctl := setup().fork()
		ctl.forget("a", "charge_aim")
		assert.InDelta(t, x.Float("control_hit_chance"), ctl.hitChance("a", "d", ""), 1e-9)
		hitCase(t, x, setup)
	})

	// 2단계 공격력 +0.04/칸은 다음 자기 차례 시작까지(적 차례의 반격 포함), 명중 가산은 이번 차례만.
	t.Run("A-charge_aim-2", func(t *testing.T) {
		x := v6Expect(t, "A-charge_aim-2")
		h := v6aDuel(t, v6Unit{X: 2, Y: 6, Traits: []string{"charge_aim_2"}}, v6Unit{X: 6, Y: 6})
		base := h.stats("a") // 걷기 전: 0칸
		h.move("a", 5, 6)
		for _, phase := range []string{"own_turn", "enemy_turn", "next_turn"} {
			switch phase {
			case "enemy_turn":
				h.endSide()
			case "next_turn":
				h.endSide()
				require.Equal(t, "ally", h.e.state.Turn)
			}
			v := x.Sub(phase)
			v6aCoeff(t, v, "attack", base.Attack, h.stats("a").Attack)
			assert.InDelta(t, v.Float("hit_chance"), h.hitChance("a", "d", ""), 1e-9, phase)
		}
	})

	// 기습 3칸 +9, 공격명중률증가 +5, 대상의 보법 −10: 80 + 9 + 5 − 10 = 84.
	t.Run("A-charge_aim-3", func(t *testing.T) {
		x := v6Expect(t, "A-charge_aim-3")
		hitCase(t, x, func() *v6H {
			h := v6aDuel(t, v6Unit{X: 2, Y: 6, Traits: []string{"charge_aim", "accuracy_up"}}, v6Unit{X: 6, Y: 6, Traits: []string{"footwork"}})
			h.move("a", 5, 6)
			return h
		})
	})

	t.Run("A-accuracy_up-1", func(t *testing.T) {
		x := v6Expect(t, "A-accuracy_up-1")
		hitCase(t, x, func() *v6H {
			return v6aDuel(t, v6Unit{X: 5, Y: 6, Traits: []string{"accuracy_up"}}, v6Unit{X: 6, Y: 6})
		})
	})

	// 2단계 +15, 배운 1단계 + 고정도(2단계)는 높은 단계 하나(+20이 아님), 상한 100.
	t.Run("A-accuracy_up-2", func(t *testing.T) {
		x := v6Expect(t, "A-accuracy_up-2")
		units := map[string]v6Unit{
			"stage2":            {Traits: []string{"accuracy_up_2"}},
			"learned_and_blade": {Traits: []string{"accuracy_up"}, Equip: []string{"gujeong_blade"}},
			"cap":               {Stats: [6]int{50, 50, 50, 120, 50, 50}, Traits: []string{"accuracy_up_2"}},
		}
		require.ElementsMatch(t, x.Keys(), keys(units))
		for _, name := range x.Keys() {
			a := units[name]
			a.X, a.Y = 5, 6
			hitCase(t, x.Sub(name), func() *v6H { return v6aDuel(t, a, v6Unit{X: 6, Y: 6}) })
		}
	})

	// 부관의 공격명중률증가 2단계(+15)를 공유하고 대상의 보법 2단계(−20): 80 + 15 − 20 = 75.
	t.Run("A-accuracy_up-3", func(t *testing.T) {
		x := v6Expect(t, "A-accuracy_up-3")
		hitCase(t, x, func() *v6H {
			return v6aDuel(t, v6Unit{X: 5, Y: 6, Traits: []string{"accuracy_up"}, Deputy: &v6Unit{Stats: [6]int{10, 10, 10, 10, 10, 10}, Traits: []string{"accuracy_up_2"}}},
				v6Unit{X: 6, Y: 6, Traits: []string{"footwork_2"}})
		})
	})

	t.Run("A-footwork-1", func(t *testing.T) {
		x := v6Expect(t, "A-footwork-1")
		hitCase(t, x, func() *v6H {
			return v6aDuel(t, v6Unit{X: 5, Y: 6}, v6Unit{X: 6, Y: 6, Traits: []string{"footwork"}})
		})
	})

	// 2단계 −20, 하한 30(민첩 10 대 120의 낮은 명중에서 −20 → 30으로 멈춤).
	t.Run("A-footwork-2", func(t *testing.T) {
		x := v6Expect(t, "A-footwork-2")
		hitCase(t, x.Sub("stage2"), func() *v6H {
			return v6aDuel(t, v6Unit{X: 5, Y: 6}, v6Unit{X: 6, Y: 6, Traits: []string{"footwork_2"}})
		})
		hitCase(t, x.Sub("floor"), func() *v6H {
			return v6aDuel(t, v6Unit{Stats: [6]int{50, 50, 50, 10, 50, 50}, X: 5, Y: 6}, v6Unit{Stats: [6]int{50, 50, 50, 120, 50, 50}, X: 6, Y: 6, Traits: []string{"footwork_2"}})
		})
	})

	// 보법 2단계 + 의천검(회피율보조, 장비 전용 −15)은 서로 다른 특성이라 합산. 백발백중(원거리 확정 명중)은 회피를 무시.
	t.Run("A-footwork-3", func(t *testing.T) {
		x := v6Expect(t, "A-footwork-3")
		target := v6Unit{X: 6, Y: 6, Traits: []string{"footwork_2"}, Equip: []string{"yitian_sword"}}
		hitCase(t, x.Sub("accurate"), func() *v6H {
			return v6aDuel(t, v6Unit{X: 5, Y: 6, Traits: []string{"accuracy_up_2"}}, target)
		})
		hitCase(t, x.Sub("sure_shot"), func() *v6H {
			return v6aDuel(t, v6Unit{Class: "archer", X: 4, Y: 6, Traits: []string{"sure_shot"}}, target)
		})
	})

	// 백발백중: 원거리 공격은 반드시 명중(민첩 10 대 120이라도).
	t.Run("A-sure_shot-1", func(t *testing.T) {
		x := v6Expect(t, "A-sure_shot-1")
		hitCase(t, x, func() *v6H {
			return v6aDuel(t, v6Unit{Class: "archer", Stats: [6]int{50, 50, 50, 10, 50, 50}, X: 3, Y: 6, Traits: []string{"sure_shot"}},
				v6Unit{Stats: [6]int{50, 50, 50, 120, 50, 50}, X: 5, Y: 6})
		})
	})

	// 방호(막기)가 확정 명중보다 먼저, 근접 병종이 가지면 발휘 조건(ranged)이 맞지 않아 일반 명중.
	t.Run("A-sure_shot-2", func(t *testing.T) {
		x := v6Expect(t, "A-sure_shot-2")
		v := x.Sub("ward")
		h := v6aDuel(t, v6Unit{Class: "archer", X: 3, Y: 6, Traits: []string{"sure_shot"}}, v6Unit{X: 5, Y: 6})
		h.status("d", "ward_physical", 1, 0)
		assert.InDelta(t, v.Float("hit_chance"), h.hitChance("a", "d", ""), 1e-9)
		b := v6aOne(t, h.blows(h.attack("a", "d"), "a", "d"))
		assert.Equal(t, v.Bool("hit"), b.Hit)
		assert.Equal(t, v.Str("text"), b.Text)
		hitCase(t, x.Sub("melee"), func() *v6H {
			return v6aDuel(t, v6Unit{X: 5, Y: 6, Traits: []string{"sure_shot"}}, v6Unit{X: 6, Y: 6})
		})
	})

	// 보법 2단계 + 의천검 + 물리피해감소 2단계 대상에게 백발백중·원거리 위력(거리 3) 궁병: 명중 100, K 1 + 0.15 − 0.2.
	t.Run("A-sure_shot-3", func(t *testing.T) {
		x := v6Expect(t, "A-sure_shot-3")
		setup := func() *v6H {
			return v6aDuel(t, v6Unit{Class: "archer", X: 3, Y: 6, Traits: []string{"sure_shot", "range_power"}},
				v6Unit{X: 6, Y: 6, Traits: []string{"footwork_2", "physical_ward_2"}, Equip: []string{"yitian_sword"}})
		}
		hitCase(t, x, setup)
		h := setup()
		h.pin(rollHit, 99)
		B := h.baseWithout("a", "d", "", func(f *v6H) {
			f.forget("a", "range_power")
			f.forget("d", "physical_ward_2")
		})
		v6aK(t, x, "first", B, v6aFirst(t, h).Damage)
	})
}
