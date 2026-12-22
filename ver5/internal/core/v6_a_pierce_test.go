
package core

// 영역 A — 방어력 관통(관통·기습)과 빗나간 타격의 피해(급소).
// 관통 p는 K가 아니라 D에 걸린다(rules-traits.md 0.2: D = D0 × (1 − p)). 평지·지형 배율 1이면
// base = A − D0 × (1 − p) + (레벨 + 10) × 20 = B0 + p × D0 이므로 기대 피해 = floor((B0 + p × D0) × K).
// B0은 관통을 뺀 대조의 기본 피해, D0은 대상의 전투 방어력(h.stats)이다. 장비가 주는 관통은 대조에서
// 뺄 수 없어(장비를 빼면 능력치 보너스도 빠진다) Bw = B0 + pw × D0로 재고 B0 = Bw − pw × D0로 되돌린다.

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// v6aPierced checks a blow that pierces name_pierce of D0: floor((B0 + p × D0) × K), K = name_k with its
// table value name_at100.
func v6aPierced(t *testing.T, x v6X, name string, B0 float64, D0, got int) {
	t.Helper()
	p, k := x.Float(name+"_pierce"), x.Float(name+"_k")
	assert.Equal(t, x.Int(name+"_at100"), v6Floor(100, k), "%s.%s: the table at base 100", x.path, name)
	assert.Equal(t, v6Floor(B0+p*float64(D0), k), got, "%s.%s: floor((B0 %.2f + %v × D0 %d) × %v)", x.path, name, B0, p, D0, k)
}

func TestV6A_Pierce(t *testing.T) {
	t.Run("A-armor_pierce-1", func(t *testing.T) {
		x := v6Expect(t, "A-armor_pierce-1")
		h := v6aDuel(t, v6Unit{X: 5, Y: 6, Traits: []string{"armor_pierce"}}, v6Unit{X: 6, Y: 6})
		B0 := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("a", "armor_pierce") })
		v6aPierced(t, x, "first", B0, h.stats("d").Defense, v6aFirst(t, h).Damage)
	})

	// 장비 전용 2단계(청룡언월도·강, 20%). 같은 보너스의 청룡언월도(1단계 10%)로 B0를 되돌린다.
	// 배운 1단계 + 장비 2단계는 같은 무리라 높은 단계 하나(30%가 아님).
	t.Run("A-armor_pierce-2", func(t *testing.T) {
		x := v6Expect(t, "A-armor_pierce-2")
		blade := v6aDuel(t, v6Unit{Class: "pikeman", X: 5, Y: 6, Equip: []string{"qinglong_blade"}}, v6Unit{X: 6, Y: 6})
		D0 := blade.stats("d").Defense
		B0 := blade.rawDamage("a", "d", "") - x.Float("blade_pierce")*float64(D0)
		for _, name := range []string{"blade2", "learned_and_blade2"} {
			v := x.Sub(name)
			a := v6Unit{Class: "pikeman", X: 5, Y: 6, Equip: []string{"qinglong_blade_2"}}
			if name == "learned_and_blade2" {
				a.Traits = []string{"armor_pierce"}
			}
			h := v6aDuel(t, a, v6Unit{X: 6, Y: 6})
			require.Equal(t, blade.stats("a"), h.stats("a"), "the two blades give the same stats")
			v6aPierced(t, v, "first", B0, D0, v6aFirst(t, h).Damage)
		}
	})

	// 관통은 반격에도: E가 a를 치고 a가 반격한다(반격 0.5 + 물리피해증가 0.1 − 물리피해감소 2단계 0.2).
	t.Run("A-armor_pierce-3", func(t *testing.T) {
		x := v6Expect(t, "A-armor_pierce-3")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"armor_pierce", "physical_power"}})
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: []string{"physical_ward_2"}})
		h.sure()
		b, B0 := v6aCounter(t, h, func(f *v6H) {
			f.forget("a", "armor_pierce", "physical_power")
			f.forget("E", "physical_ward_2")
		})
		v6aPierced(t, x, "counter", B0, h.stats("E").Defense, b.Damage)
	})

	// 기습 1단계: 명령한 물리 공격에 이번 차례 걸은 칸당 피해 +3%p. 4칸, 관통 없음.
	t.Run("A-charge_aim-4", func(t *testing.T) {
		x := v6Expect(t, "A-charge_aim-4")
		h := v6aDuel(t, v6Unit{X: 1, Y: 6, Traits: []string{"charge_aim"}}, v6Unit{X: 6, Y: 6})
		h.move("a", 5, 6)
		require.Equal(t, x.Int("steps"), h.unit("a").Steps)
		B0 := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("a", "charge_aim") })
		v6aPierced(t, x, "first", B0, h.stats("d").Defense, v6aFirst(t, h).Damage)
	})

	// 2단계: 칸당 관통 6%를 더하고, 피해·명중·관통이 연속공격의 두 타 모두에 붙는다.
	// 같은 경보병끼리라 기본 명중 80, 4칸이면 92: 명중 난수 91은 둘 다 맞고, 92는 둘 다 빗나간다.
	t.Run("A-charge_aim-5", func(t *testing.T) {
		x := v6Expect(t, "A-charge_aim-5")
		setup := func(hit int) *v6H {
			h := v6aDuel(t, v6Unit{X: 1, Y: 6, Traits: []string{"charge_aim_2"}}, v6Unit{X: 6, Y: 6})
			h.pin(rollDouble, 0)
			h.pin(rollHit, hit)
			h.move("a", 5, 6)
			return h
		}
		h := setup(0)
		B0 := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("a", "charge_aim_2") })
		D0 := h.stats("d").Defense
		bs := v6aLanded(t, h, h.attack("a", "d"), "a", "d")
		require.Len(t, bs, 2)
		v6aPierced(t, x, "first", B0, D0, bs[0].Damage)
		v6aPierced(t, x, "second", B0, D0, bs[1].Damage)
		for _, roll := range []int{91, 92} {
			h := setup(roll)
			bs := h.blows(h.attack("a", "d"), "a", "d")
			require.Len(t, bs, 2, "명중 난수 %d", roll)
			want := x.Strs("hits_at_" + strconv.Itoa(roll))
			for i, b := range bs {
				assert.Equal(t, want[i] == "hit", b.Hit, "명중 난수 %d strike %d", roll, i+1)
			}
		}
	})

	// 검증설계 추가 사례: 6칸, 기습 2단계, 청룡언월도(관통 10%) — 두 타 모두 관통 0.06×6 + 0.1 = 0.46, 명중 +18%p,
	// 피해 +0.18. 대상은 물리피해감소 1단계(−0.1). 장창병끼리라 기본 명중 80 → 98.
	t.Run("A-charge_aim-6", func(t *testing.T) {
		x := v6Expect(t, "A-charge_aim-6")
		setup := func(hit int) *v6H {
			// 검증 역할(P-321): 청룡언월도의 순발 +1로 순발비가 1을 넘어 자연 명중이 80이 아니었다. 대상에게 같은
			// 순발 +1(군마, 특성 없음)을 주어 순발비 1·자연 명중 80으로 맞춘다. 예상값은 그대로.
			h := v6aDuel(t, v6Unit{Class: "pikeman", X: 1, Y: 6, Traits: []string{"charge_aim_2"}, Equip: []string{"qinglong_blade"}},
				v6Unit{Class: "pikeman", X: 8, Y: 6, Traits: []string{"physical_ward"}, Equip: []string{"war_horse"}})
			h.status("a", "speed", 3, 2)
			h.pin(rollDouble, 0)
			h.pin(rollHit, hit)
			h.move("a", 7, 6)
			return h
		}
		h := setup(0)
		require.Equal(t, x.Int("steps"), h.unit("a").Steps)
		D0 := h.stats("d").Defense
		Bw := h.baseWithout("a", "d", "", func(f *v6H) {
			f.forget("a", "charge_aim_2")
			f.forget("d", "physical_ward")
		})
		B0 := Bw - x.Float("blade_pierce")*float64(D0)
		bs := v6aLanded(t, h, h.attack("a", "d"), "a", "d")
		require.Len(t, bs, 2)
		v6aPierced(t, x, "first", B0, D0, bs[0].Damage)
		v6aPierced(t, x, "second", B0, D0, bs[1].Damage)
		for _, roll := range []int{97, 98} {
			h := setup(roll)
			bs := h.blows(h.attack("a", "d"), "a", "d")
			require.Len(t, bs, 2, "명중 난수 %d", roll)
			want := x.Strs("hits_at_" + strconv.Itoa(roll))
			for i, b := range bs {
				assert.Equal(t, want[i] == "hit", b.Hit, "명중 난수 %d strike %d", roll, i+1)
			}
		}
	})

	// 급소: 빗나간 물리 타격도 그 타격 피해의 70%(곱셈, K 뒤).
	t.Run("A-vital_strike-1", func(t *testing.T) {
		x := v6Expect(t, "A-vital_strike-1")
		h := v6aDuel(t, v6Unit{X: 5, Y: 6, Traits: []string{"vital_strike"}}, v6Unit{X: 6, Y: 6})
		h.pin(rollHit, 99)
		assert.InDelta(t, x.Float("hit_chance"), h.hitChance("a", "d", ""), 1e-9)
		B := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("a", "vital_strike") })
		b := v6aOne(t, h.blows(h.attack("a", "d"), "a", "d"))
		assert.True(t, b.Miss)
		v6aK(t, x, "miss", B, b.Damage)
	})

	t.Run("A-vital_strike-2", func(t *testing.T) {
		x := v6Expect(t, "A-vital_strike-2")
		v := x.Sub("no_followup")
		h := v6aDuel(t, v6Unit{X: 5, Y: 6, Traits: []string{"vital_strike", "spell_lower_mind"}}, v6Unit{X: 6, Y: 6})
		h.pin(rollHit, 99)
		B := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("a", "vital_strike", "spell_lower_mind") })
		b := v6aOne(t, h.blows(h.attack("a", "d"), "a", "d"))
		assert.True(t, b.Miss)
		v6aK(t, v, "miss", B, b.Damage)
		st := h.statusOf("d", "mind")
		assert.Equal(t, v.Ints("mind_after"), []int{st.Turns, st.Value}, "a missed blow sets off no hit effect")

		v = x.Sub("diamond_second")
		h = v6aDuel(t, v6Unit{Class: "archer", Level: 30, Stats: [6]int{50, 50, 50, 120, 50, 50}, X: 3, Y: 6, Traits: []string{"vital_strike"}},
			v6Unit{Stats: [6]int{120, 50, 50, 10, 50, 120}, X: 5, Y: 6, Traits: []string{"diamond"}})
		h.pin(rollDouble, 0)
		B = h.baseWithout("a", "d", "", func(f *v6H) { f.forget("a", "vital_strike") })
		bs := h.blows(h.attack("a", "d"), "a", "d")
		require.Len(t, bs, 2)
		require.True(t, bs[0].Hit)
		v6aK(t, v, "first", B, bs[0].Damage)
		assert.True(t, bs[1].Miss, "금강 blocks the second strike")
		assert.Equal(t, v.Int("second_damage"), bs[1].Damage, "no 급소 on a blocked blow")

		v = x.Sub("ward")
		h = v6aDuel(t, v6Unit{X: 5, Y: 6, Traits: []string{"vital_strike"}}, v6Unit{X: 6, Y: 6})
		h.status("d", "ward_physical", 1, 0) // 방호
		b = v6aOne(t, h.blows(h.attack("a", "d"), "a", "d"))
		assert.True(t, b.Miss)
		assert.Equal(t, v.Str("text"), b.Text)
		assert.Equal(t, v.Int("damage"), b.Damage)
	})

	// 보법 2단계 −20%p로 명중 60: 난수 60은 빗나감 → floor(B × (1 + 0.1 − 0.2) × 0.7), 59는 명중 → floor(B × 0.9).
	t.Run("A-vital_strike-3", func(t *testing.T) {
		x := v6Expect(t, "A-vital_strike-3")
		for _, roll := range []int{59, 60} {
			h := v6aDuel(t, v6Unit{X: 5, Y: 6, Traits: []string{"vital_strike", "physical_power"}},
				v6Unit{X: 6, Y: 6, Traits: []string{"footwork_2", "physical_ward_2"}})
			h.pin(rollHit, roll)
			assert.InDelta(t, x.Float("hit_chance"), h.hitChance("a", "d", ""), 1e-9)
			B := h.baseWithout("a", "d", "", func(f *v6H) {
				f.forget("a", "vital_strike", "physical_power")
				f.forget("d", "physical_ward_2")
			})
			b := v6aOne(t, h.blows(h.attack("a", "d"), "a", "d"))
			if x.Bool("hit_at_" + strconv.Itoa(roll)) {
				require.True(t, b.Hit, "명중 난수 %d", roll)
				v6aK(t, x, "hit", B, b.Damage)
			} else {
				require.True(t, b.Miss, "명중 난수 %d", roll)
				v6aK(t, x, "miss", B, b.Damage)
			}
		}
	})
}
