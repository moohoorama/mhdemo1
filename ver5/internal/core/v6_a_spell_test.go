
package core

// 영역 A — 책략의 확정 치명·확정 성공과 책략 피해 감산: 화공·수공·지공·화신·심모·책략방어.
// 시전자는 서생(3,6), 대상은 거리 3(6,6). "명중 80%" 준비 = 시전자 사기 10 대 대상 Lv30 사기 120
// (책략 명중 110 + clamp((362 − 1120)/1120 × 50, −30, 30) = 80).

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// v6aScholar is a scholar casting from (3,6) with the attributes and traits given.
func v6aScholar(stats [6]int, traits ...string) v6Unit {
	if stats == ([6]int{}) {
		stats = [6]int{50, 50, 50, 50, 50, 50}
	}
	return v6Unit{Class: "scholar", X: 3, Y: 6, Stats: stats, Traits: traits}
}

// v6aWary is the target the 80% spell hit is set against: a level-30 foot soldier of morale 120 at (6,6).
func v6aWary(stats [6]int, traits ...string) v6Unit {
	if stats == ([6]int{}) {
		stats = [6]int{50, 50, 50, 50, 120, 50}
	}
	return v6Unit{Level: 30, X: 6, Y: 6, Stats: stats, Traits: traits}
}

var v6aLowMorale = [6]int{50, 50, 50, 50, 10, 50}

// v6aCertainSpell is the single case of 화공·수공·지공: the element's attack spell that lands is critical.
func v6aCertainSpell(t *testing.T, id, trait, element, skill string) {
	x := v6Expect(t, id)
	h := v6aDuel(t, v6aScholar([6]int{}, element, trait), v6Unit{X: 6, Y: 6})
	B := h.baseWithout("a", "d", skill, func(f *v6H) { f.forget("a", trait) })
	assert.InDelta(t, x.Float("crit_chance"), h.critChance("a", "d", skill), 1e-9)
	b := v6aOne(t, v6aLanded(t, h, v6aResult(t, h, "a", skill, "d"), "a", "d"))
	assert.Equal(t, x.Bool("crit"), b.Crit)
	v6aK(t, x, "spell", B, b.Damage)
}

// v6aSpellHitApart is the boundary case of 화공·수공·지공: the hit is rolled apart from the certain critical,
// at 80%: roll 79 lands critically, roll 80 misses with no damage and no critical.
func v6aSpellHitApart(t *testing.T, id, trait, element, skill string) {
	x := v6Expect(t, id)
	for _, roll := range []int{79, 80} {
		h := v6aDuel(t, v6aScholar(v6aLowMorale, element, trait), v6aWary([6]int{}))
		h.pin(rollHit, roll)
		assert.InDelta(t, x.Float("hit_chance"), h.hitChance("a", "d", skill), 1e-9)
		B := h.baseWithout("a", "d", skill, func(f *v6H) { f.forget("a", trait) })
		b := v6aOne(t, v6aCast(t, h, "a", skill, "d"))
		hit := x.Bool("hit_at_" + strconv.Itoa(roll))
		assert.Equal(t, hit, b.Hit, "명중 난수 %d", roll)
		if hit {
			assert.True(t, b.Crit, "a landed %s spell is critical", element)
			v6aK(t, x, "crit", B, b.Damage)
		} else {
			assert.True(t, b.Miss)
			assert.False(t, b.Crit, "no critical on a miss")
			assert.Equal(t, x.Int("miss_damage"), b.Damage)
		}
	}
}

func TestV6A_Spell(t *testing.T) {
	t.Run("A-firecraft-1", func(t *testing.T) { v6aCertainSpell(t, "A-firecraft-1", "firecraft", "fire", "scorch") })
	t.Run("A-firecraft-2", func(t *testing.T) { v6aSpellHitApart(t, "A-firecraft-2", "firecraft", "fire", "scorch") })

	// 화공·치명타지원 2단계 vs 화덕성군(피해·치명·흔적 0)·책략방어.
	t.Run("A-firecraft-3", func(t *testing.T) {
		x := v6Expect(t, "A-firecraft-3")
		for _, name := range []string{"plain", "fire_star", "adaptable"} {
			v := x.Sub(name)
			d := v6Unit{X: 6, Y: 6}
			if name != "plain" {
				d.Traits = []string{name}
			}
			h := v6aDuel(t, v6aScholar([6]int{}, "fire", "firecraft", "crit_boost_2"), d)
			B := h.baseWithout("a", "d", "scorch", func(f *v6H) {
				f.forget("a", "crit_boost_2")
				f.forget("d", "fire_star", "adaptable")
			})
			b := v6aOne(t, v6aCast(t, h, "a", "scorch", "d"))
			assert.Equal(t, v.Bool("crit"), b.Crit, name)
			if v.Has("damage") {
				assert.Equal(t, v.Int("damage"), b.Damage, name)
				assert.Equal(t, v.Str("cell_after"), h.cell(6, 6), "%s: no mark under it", name)
				continue
			}
			v6aK(t, v, "spell", B, b.Damage)
		}
	})

	t.Run("A-flood-1", func(t *testing.T) { v6aCertainSpell(t, "A-flood-1", "flood", "water", "torrent") })
	t.Run("A-flood-2", func(t *testing.T) { v6aSpellHitApart(t, "A-flood-2", "flood", "water", "torrent") })

	// 수공(수계서) vs 수영·교변, 그리고 수공은 수계를 열지 않는다.
	t.Run("A-flood-3", func(t *testing.T) {
		x := v6Expect(t, "A-flood-3")
		v := x.Sub("guarded")
		a := v6aScholar([6]int{}, "water")
		a.Equip = []string{"water_manual"}
		h := v6aDuel(t, a, v6Unit{X: 6, Y: 6, Traits: []string{"swim"}})
		h.status("d", "magic_guard", 3, 1) // 교변
		B := h.baseWithout("a", "d", "torrent", func(f *v6H) {
			f.forget("d", "swim")
			f.unstatus("d", "magic_guard")
		})
		b := v6aOne(t, v6aLanded(t, h, v6aResult(t, h, "a", "torrent", "d"), "a", "d"))
		assert.Equal(t, v.Bool("crit"), b.Crit)
		v6aK(t, v, "spell", B, b.Damage)

		v = x.Sub("no_water")
		a = v6aScholar([6]int{})
		a.Equip = []string{"water_manual"}
		h = v6aDuel(t, a, v6Unit{X: 6, Y: 6})
		assert.Equal(t, v.Bool("flood_held"), contains(h.traitsOf("a"), "flood"))
		assert.Equal(t, v.Bool("torrent_listed"), contains(h.skillsOf("a"), "torrent"))
		h.setMP("a", 200)
		_, err := h.try(Command{Kind: "skill", Actor: "a", Skill: "torrent", Target: "d"})
		assert.Equal(t, v.Bool("cast_refused"), err != nil, "수공 alone opens no water spell: %v", err)
	})

	t.Run("A-earthcraft-1", func(t *testing.T) { v6aCertainSpell(t, "A-earthcraft-1", "earthcraft", "earth", "rockfall") })
	t.Run("A-earthcraft-2", func(t *testing.T) { v6aSpellHitApart(t, "A-earthcraft-2", "earthcraft", "earth", "rockfall") })

	// 지공(속성 확정 치명) vs 금강 2단계: 그 타격 전체가 빗나감. 책략방어면 2단계 치명 계수에서 0.3을 뺀다.
	t.Run("A-earthcraft-3", func(t *testing.T) {
		x := v6Expect(t, "A-earthcraft-3")
		for _, name := range []string{"diamond2", "adaptable"} {
			v := x.Sub(name)
			d := v6Unit{X: 6, Y: 6, Traits: []string{"adaptable"}}
			if name == "diamond2" {
				d.Traits = []string{"diamond", "diamond_2"}
			}
			h := v6aDuel(t, v6aScholar([6]int{}, "earth", "earthcraft", "crit_boost_2"), d)
			B := h.baseWithout("a", "d", "rockfall", func(f *v6H) {
				f.forget("a", "crit_boost_2")
				f.forget("d", "adaptable", "diamond", "diamond_2")
			})
			b := v6aOne(t, v6aCast(t, h, "a", "rockfall", "d"))
			if v.Bool("blocked") {
				assert.True(t, b.Miss, "금강 2단계 turns the certain critical into a miss")
				assert.False(t, b.Crit)
				assert.Equal(t, 0, b.Damage)
				continue
			}
			require.True(t, b.Hit && b.Crit, name)
			v6aK(t, v, "spell", B, b.Damage)
		}
	})

	// 화신: 화계 책략 반드시 성공·반드시 치명·위력 +0.2.
	t.Run("A-fire_god-1", func(t *testing.T) {
		x := v6Expect(t, "A-fire_god-1")
		h := v6aDuel(t, v6aScholar(v6aLowMorale, "fire", "fire_god"), v6aWary([6]int{}))
		h.pin(rollHit, 99)
		ctl := h.fork()
		ctl.forget("a", "fire_god")
		assert.InDelta(t, x.Float("control_hit_chance"), ctl.hitChance("a", "d", "scorch"), 1e-9)
		assert.InDelta(t, x.Float("hit_chance"), h.hitChance("a", "d", "scorch"), 1e-9)
		B := h.baseWithout("a", "d", "scorch", func(f *v6H) { f.forget("a", "fire_god") })
		b := v6aOne(t, v6aLanded(t, h, v6aResult(t, h, "a", "scorch", "d"), "a", "d"))
		assert.Equal(t, x.Bool("crit"), b.Crit)
		v6aK(t, x, "spell", B, b.Damage)
	})

	// 화계가 아닌 책략(탁류)에는 아무것도 붙지 않는다.
	t.Run("A-fire_god-2", func(t *testing.T) {
		x := v6Expect(t, "A-fire_god-2")
		for _, roll := range []int{99, 0} {
			v := x.Sub("roll_" + strconv.Itoa(roll))
			h := v6aDuel(t, v6aScholar(v6aLowMorale, "fire", "water", "fire_god"), v6aWary([6]int{}))
			h.pin(rollHit, roll)
			assert.InDelta(t, x.Float("hit_chance"), h.hitChance("a", "d", "torrent"), 1e-9)
			B := h.baseWithout("a", "d", "torrent", func(f *v6H) { f.forget("a", "fire_god") })
			b := v6aOne(t, v6aCast(t, h, "a", "torrent", "d"))
			assert.Equal(t, v.Bool("hit"), b.Hit, "명중 난수 %d", roll)
			assert.Equal(t, v.Bool("crit"), b.Crit)
			if v.Bool("hit") {
				v6aK(t, v, "spell", B, b.Damage)
			} else {
				assert.Equal(t, v.Int("damage"), b.Damage)
			}
		}
	})

	// 화신 vs 간파·방책(방어 우선), 책략방어 + 교변.
	t.Run("A-fire_god-3", func(t *testing.T) {
		x := v6Expect(t, "A-fire_god-3")
		for _, name := range []string{"insight", "ward_magic", "guarded"} {
			v := x.Sub(name)
			d := v6aWary([6]int{})
			switch name {
			case "insight":
				d.Traits = []string{"insight"}
			case "guarded":
				d.Traits = []string{"adaptable"}
			}
			h := v6aDuel(t, v6aScholar(v6aLowMorale, "fire", "fire_god"), d)
			switch name {
			case "ward_magic":
				h.status("d", "ward_magic", 3, 0) // 방책
			case "guarded":
				h.status("d", "magic_guard", 3, 1) // 교변
			}
			assert.InDelta(t, v.Float("hit_chance"), h.hitChance("a", "d", "scorch"), 1e-9, name)
			B := h.baseWithout("a", "d", "scorch", func(f *v6H) {
				f.forget("a", "fire_god")
				f.forget("d", "adaptable")
				f.unstatus("d", "magic_guard")
			})
			b := v6aOne(t, v6aCast(t, h, "a", "scorch", "d"))
			if !v.Bool("hit") {
				assert.True(t, b.Miss, name)
				assert.False(t, b.Crit, name)
				assert.Equal(t, v.Int("damage"), b.Damage, name)
				assert.Equal(t, v.Str("text"), b.Text, name)
				st := h.statusOf("d", "ward_magic")
				assert.Equal(t, v.Ints("ward_after"), []int{st.Turns, st.Value}, "%s: 방책 is spent", name)
				continue
			}
			require.True(t, b.Hit && b.Crit, name)
			v6aK(t, v, "spell", B, b.Damage)
		}
	})

	// 심모: 유효 지력이 낮은 적에게 적대 책략은 반드시 성공, 공격 책략은 반드시 치명.
	t.Run("A-deep_scheme-1", func(t *testing.T) {
		x := v6Expect(t, "A-deep_scheme-1")
		a := v6aScholar([6]int{50, 50, 80, 50, 10, 50}, "fire", "stratagem", "deep_scheme")
		h := v6aDuel(t, a, v6aWary([6]int{}))
		h.pin(rollHit, 99)
		ctl := h.fork()
		ctl.forget("a", "deep_scheme")
		assert.InDelta(t, x.Float("control_attack_chance"), ctl.hitChance("a", "d", "scorch"), 1e-9)
		assert.InDelta(t, x.Float("control_status_chance"), ctl.hitChance("a", "d", "confuse"), 1e-9)
		assert.InDelta(t, x.Float("attack_chance"), h.hitChance("a", "d", "scorch"), 1e-9)
		assert.InDelta(t, x.Float("status_chance"), h.hitChance("a", "d", "confuse"), 1e-9)
		B := h.baseWithout("a", "d", "scorch", func(f *v6H) { f.forget("a", "deep_scheme") })
		b := v6aOne(t, v6aLanded(t, h, v6aResult(t, h, "a", "scorch", "d"), "a", "d"))
		assert.Equal(t, x.Bool("crit"), b.Crit)
		v6aK(t, x, "spell", B, b.Damage)

		s := v6aDuel(t, a, v6aWary([6]int{}))
		s.pin(rollSpellHit, 99)
		v6aResult(t, s, "a", "confuse", "d")
		assert.Equal(t, x.Bool("confused_at_99"), s.statusOf("d", "confusion").Turns > 0, "a scheme on a duller foe lands")
	})

	// 동률은 일반 판정, 대상 지력은 부관 보정 뒤 유효값.
	t.Run("A-deep_scheme-2", func(t *testing.T) {
		x := v6Expect(t, "A-deep_scheme-2")
		targets := map[string]v6Unit{
			"equal":        v6aWary([6]int{50, 50, 80, 50, 120, 50}),
			"deputy_equal": v6aWary([6]int{50, 50, 60, 50, 120, 50}),
			"one_lower":    v6aWary([6]int{50, 50, 79, 50, 120, 50}),
		}
		dep := targets["deputy_equal"]
		dep.Deputy = &v6Unit{Stats: [6]int{10, 10, 100, 10, 10, 50}}
		targets["deputy_equal"] = dep
		require.ElementsMatch(t, x.Keys(), keys(targets))
		for _, name := range x.Keys() {
			v := x.Sub(name)
			h := v6aDuel(t, v6aScholar([6]int{50, 50, 80, 50, 10, 50}, "fire", "deep_scheme"), targets[name])
			assert.InDelta(t, v.Float("attack_chance"), h.hitChance("a", "d", "scorch"), 1e-9, name)
			B := h.baseWithout("a", "d", "scorch", func(f *v6H) { f.forget("a", "deep_scheme") })
			b := v6aOne(t, v6aLanded(t, h, v6aResult(t, h, "a", "scorch", "d"), "a", "d"))
			assert.Equal(t, v.Bool("crit"), b.Crit, name)
			v6aK(t, v, "spell", B, b.Damage)
		}
	})

	// 범위 책략(화진)은 대상마다: 저지력 L은 성공·치명, 간파 I는 막힘(간파 우선), 동률 E는 일반 판정.
	// 상태이상 책략은 엄명이 먼저 막는다.
	t.Run("A-deep_scheme-3", func(t *testing.T) {
		x := v6Expect(t, "A-deep_scheme-3")
		for _, roll := range []int{99, 0} {
			v := x.Sub("roll_" + strconv.Itoa(roll))
			h := v6Arena(t)
			h.place("a", v6Unit{Class: "scholar", X: 2, Y: 6, Stats: [6]int{50, 50, 80, 50, 10, 50}, Traits: []string{"fire", "spread", "deep_scheme"}})
			h.place("L", v6Unit{Side: "enemy", Level: 30, X: 6, Y: 6, Stats: [6]int{50, 50, 50, 50, 120, 50}})
			h.place("I", v6Unit{Side: "enemy", Level: 30, X: 6, Y: 5, Stats: [6]int{50, 50, 50, 50, 120, 50}, Traits: []string{"insight"}})
			h.place("E", v6Unit{Side: "enemy", Level: 30, X: 7, Y: 6, Stats: [6]int{50, 50, 80, 50, 120, 50}})
			h.sure()
			h.pin(rollHit, roll)
			B := map[string]float64{}
			for _, id := range []string{"L", "I", "E"} {
				w := v.Sub(id)
				assert.InDelta(t, w.Float("chance"), h.hitChance("a", id, "fire_array"), 1e-9, "%s chance", id)
				B[id] = h.baseWithout("a", id, "fire_array", func(f *v6H) { f.forget("a", "deep_scheme") })
			}
			r := v6aResult(t, h, "a", "fire_array", "L")
			for _, id := range []string{"L", "I", "E"} {
				w := v.Sub(id)
				b := v6aOne(t, h.blows(r, "a", id))
				assert.Equal(t, w.Bool("hit"), b.Hit, "%s at roll %d", id, roll)
				assert.Equal(t, w.Bool("crit"), b.Crit, "%s at roll %d", id, roll)
				if w.Bool("hit") {
					v6aK(t, w, "spell", B[id], b.Damage)
				} else {
					assert.Equal(t, w.Int("damage"), b.Damage, id)
				}
			}
		}

		v := x.Sub("strict_order")
		h := v6aDuel(t, v6aScholar([6]int{50, 50, 80, 50, 10, 50}, "stratagem", "deep_scheme"), v6aWary([6]int{}, "strict_order"))
		assert.InDelta(t, v.Float("chance"), h.hitChance("a", "d", "confuse"), 1e-9, "엄명 blocks before 심모 makes sure")
		v6aResult(t, h, "a", "confuse", "d")
		assert.Equal(t, v.Bool("confused"), h.statusOf("d", "confusion").Turns > 0)
	})

	// 책략방어: 받는 공격 책략 −0.3.
	t.Run("A-adaptable-1", func(t *testing.T) {
		x := v6Expect(t, "A-adaptable-1")
		h := v6aDuel(t, v6aScholar([6]int{}, "fire"), v6Unit{X: 6, Y: 6, Traits: []string{"adaptable"}})
		B := h.baseWithout("a", "d", "scorch", func(f *v6H) { f.forget("d", "adaptable") })
		b := v6aOne(t, v6aLanded(t, h, v6aResult(t, h, "a", "scorch", "d"), "a", "d"))
		assert.False(t, b.Crit)
		v6aK(t, x, "spell", B, b.Damage)
	})

	// 물리에는 무관, 장비(백은갑옷)로 받아도 같은 특성 한 번. 백은갑옷의 B는 같은 보너스의 거울갑옷(책략 무관)으로 잰다.
	t.Run("A-adaptable-2", func(t *testing.T) {
		x := v6Expect(t, "A-adaptable-2")
		v := x.Sub("physical")
		h := v6aDuel(t, v6Unit{X: 5, Y: 6}, v6Unit{X: 6, Y: 6, Traits: []string{"adaptable"}})
		B := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("d", "adaptable") })
		v6aK(t, v, "first", B, v6aOne(t, v6aLanded(t, h, h.attack("a", "d"), "a", "d")).Damage)

		v = x.Sub("armor")
		mirror := v6aDuel(t, v6aScholar([6]int{}, "fire"), v6Unit{X: 6, Y: 6, Equip: []string{"mirror_armor"}})
		h = v6aDuel(t, v6aScholar([6]int{}, "fire"), v6Unit{X: 6, Y: 6, Traits: []string{"adaptable"}, Equip: []string{"silver_armor"}})
		require.Equal(t, mirror.stats("d"), h.stats("d"), "the two armours give the same stats")
		B = mirror.rawDamage("a", "d", "scorch")
		b := v6aOne(t, v6aLanded(t, h, v6aResult(t, h, "a", "scorch", "d"), "a", "d"))
		v6aK(t, v, "spell", B, b.Damage)
	})

	// 책략방어 + 교변 vs 화공 치명: 1 + 0.5 − 0.3 − 0.3.
	t.Run("A-adaptable-3", func(t *testing.T) {
		x := v6Expect(t, "A-adaptable-3")
		h := v6aDuel(t, v6aScholar([6]int{}, "fire", "firecraft"), v6Unit{X: 6, Y: 6, Traits: []string{"adaptable"}})
		h.status("d", "magic_guard", 3, 1)
		B := h.baseWithout("a", "d", "scorch", func(f *v6H) {
			f.forget("d", "adaptable")
			f.unstatus("d", "magic_guard")
		})
		b := v6aOne(t, v6aLanded(t, h, v6aResult(t, h, "a", "scorch", "d"), "a", "d"))
		assert.True(t, b.Crit)
		v6aK(t, x, "spell", B, b.Damage)
	})
}
