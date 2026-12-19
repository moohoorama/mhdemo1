
package core

// 영역 C: 반격·파생 공격(반격술·반격피해감소·응징·호위·장풍·협동·반전). 기대값은 expected-C.json에서만 읽는다.

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// v6cPair places ally a at (5,6) and enemy d at (6,6), both 경보병 Lv20 with all attributes 50, and pins
// a clean exchange.
func v6cPair(t *testing.T, aTraits, dTraits []string) *v6H {
	t.Helper()
	h := v6Arena(t)
	h.place("a", v6Unit{X: 5, Y: 6, Traits: aTraits})
	h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: dTraits})
	h.sure()
	return h
}

func TestV6C_CounterArt(t *testing.T) {
	t.Run("C-counter_art-1", func(t *testing.T) {
		x := v6Expect(t, "C-counter_art-1")
		h := v6cPair(t, []string{"counter_art"}, nil)
		h.setMP("a", 30)
		h.skill("a", "counter", "a")
		assert.Equal(t, 30-x.Int("mp_cost"), h.unit("a").MP, "준비병법 비용")
		h.endSide()
		B := h.baseWithout("a", "d", "", func(f *v6H) { f.unstatus("a", "counter") })
		cs := v6cLanded(t, h.blows(h.attack("d", "a"), "a", "d"))
		require.Len(t, cs, x.Int("counter_strikes"))
		v6cKs(t, cs, B, []float64{x.Float("counter_k")}, []int{x.Int("at100")})
	})

	t.Run("C-counter_art-2", func(t *testing.T) {
		x := v6Expect(t, "C-counter_art-2")
		h := v6cPair(t, []string{"counter_art"}, nil)
		h.setMP("a", 30)
		h.skill("a", "counter", "a")
		h.endSide()
		assert.Equal(t, x.Bool("active_in_enemy_turn"), h.statusOf("a", "counter").Turns > 0)
		h.pin(rollDouble, 0)
		B := h.baseWithout("a", "d", "", func(f *v6H) { f.unstatus("a", "counter") })
		cs := v6cLanded(t, h.blows(h.attack("d", "a"), "a", "d"))
		v6cKs(t, cs, B, x.Floats("counter_k"), x.Ints("at100"))
		h.endSide()
		require.Equal(t, "ally", h.e.state.Turn)
		assert.Equal(t, x.Ints("counter_after_own_turn"), v6cSt(h, "a", "counter"))
	})

	t.Run("C-counter_art-3", func(t *testing.T) {
		x := v6Expect(t, "C-counter_art-3")
		h := v6cPair(t, []string{"counter_art", "counter_art_2"}, nil)
		assert.Equal(t, x.Bool("prep_listed"), slices.Contains(h.skillsOf("a"), "counter"))
		h.endSide()
		B := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("a", "counter_art", "counter_art_2") })
		cs := v6cLanded(t, h.blows(h.attack("d", "a"), "a", "d"))
		v6cKs(t, cs, B, []float64{x.Float("counter_k")}, []int{x.Int("at100")})
	})

	t.Run("C-counter_art-4", func(t *testing.T) {
		x := v6Expect(t, "C-counter_art-4")
		h := v6cPair(t, []string{"counter_art", "counter_art_2"}, []string{"counter_ward"})
		h.endSide()
		h.status("d", "physical_guard", 3, 1) // 인내
		h.pin(rollDouble, 0)
		B := h.baseWithout("a", "d", "", func(f *v6H) {
			f.forget("a", "counter_art", "counter_art_2")
			f.forget("d", "counter_ward")
			f.unstatus("d", "physical_guard")
		})
		cs := v6cLanded(t, h.blows(h.attack("d", "a"), "a", "d"))
		v6cKs(t, cs, B, x.Floats("counter_k"), x.Ints("at100"))
	})
}

func TestV6C_CounterWard(t *testing.T) {
	t.Run("C-counter_ward-1", func(t *testing.T) {
		x := v6Expect(t, "C-counter_ward-1")
		h := v6cPair(t, []string{"counter_ward"}, nil)
		B := h.baseWithout("d", "a", "", func(f *v6H) { f.forget("a", "counter_ward") })
		cs := v6cLanded(t, h.blows(h.attack("a", "d"), "d", "a"))
		v6cKs(t, cs, B, []float64{x.Float("counter_k")}, []int{x.Int("at100")})
	})

	t.Run("C-counter_ward-2", func(t *testing.T) {
		x := v6Expect(t, "C-counter_ward-2")
		h := v6cPair(t, []string{"counter_ward"}, nil)
		h.endSide()
		strip := func(f *v6H) { f.forget("a", "counter_ward") }
		Bd, Ba := h.baseWithout("d", "a", "", strip), h.baseWithout("a", "d", "", strip)
		r := h.attack("d", "a")
		v6cKs(t, v6cLanded(t, h.blows(r, "d", "a")), Bd, []float64{x.Float("first_k")}, []int{x.Int("first_at100")})
		v6cKs(t, v6cLanded(t, h.blows(r, "a", "d")), Ba, []float64{x.Float("counter_k")}, []int{x.Int("counter_at100")})
	})

	t.Run("C-counter_ward-3", func(t *testing.T) {
		x := v6Expect(t, "C-counter_ward-3")
		h := v6cPair(t, []string{"counter_ward"}, []string{"counter_art", "counter_art_2"})
		h.place("w", v6Unit{Side: "enemy", X: 5, Y: 7, Traits: []string{"bodyguard"}})
		strip := func(f *v6H) {
			f.forget("a", "counter_ward")
			f.forget("d", "counter_art", "counter_art_2")
		}
		Bd, Bw := h.baseWithout("d", "a", "", strip), h.baseWithout("w", "a", "", strip)
		r := h.attack("a", "d")
		v6cKs(t, v6cLanded(t, h.blows(r, "d", "a")), Bd, []float64{x.Float("counter_k")}, []int{x.Int("counter_at100")})
		v6cKs(t, v6cLanded(t, h.blows(r, "w", "a")), Bw, []float64{x.Float("guard_k")}, []int{x.Int("guard_at100")})
	})
}

func TestV6C_Retaliate(t *testing.T) {
	// an archer a at (4,6) shoots d two cells away.
	shot := func(t *testing.T, aTraits, dTraits []string) *v6H {
		t.Helper()
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "archer", X: 4, Y: 6, Traits: aTraits})
		h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: dTraits})
		h.sure()
		return h
	}

	t.Run("C-retaliate-1", func(t *testing.T) {
		x := v6Expect(t, "C-retaliate-1")
		h := shot(t, nil, []string{"retaliate"})
		B := h.baseWithout("d", "a", "", func(f *v6H) { f.forget("d", "retaliate") })
		cs := v6cLanded(t, h.blows(h.attack("a", "d"), "d", "a"))
		v6cKs(t, cs, B, []float64{x.Float("counter_k")}, []int{x.Int("at100")})
		c := shot(t, nil, nil)
		assert.Len(t, c.blows(c.attack("a", "d"), "d", "a"), x.Int("control_counter_strikes"), "응징 없이는 거리 2에 반격하지 못한다")
	})

	t.Run("C-retaliate-2", func(t *testing.T) {
		x := v6Expect(t, "C-retaliate-2")
		h := v6Arena(t)
		h.place("s", v6Unit{Class: "scholar", X: 3, Y: 6, Traits: []string{"fire"}})
		h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: []string{"retaliate"}})
		h.sure()
		h.setMP("s", 30)
		assert.Len(t, h.blows(h.skill("s", "scorch", "d"), "d", "s"), x.Int("spell_counter_strikes"), "책략에는 반응하지 않는다")

		c := shot(t, nil, []string{"retaliate"})
		c.status("d", "confusion", 2, 0)
		assert.Len(t, c.blows(c.attack("a", "d"), "d", "a"), x.Int("confused_counter_strikes"), "혼란이면 반격 없음")
	})

	t.Run("C-retaliate-3", func(t *testing.T) {
		x := v6Expect(t, "C-retaliate-3")
		h := shot(t, []string{"counter_ward"}, []string{"retaliate", "counter_art", "counter_art_2"})
		B := h.baseWithout("d", "a", "", func(f *v6H) {
			f.forget("a", "counter_ward")
			f.forget("d", "counter_art", "counter_art_2")
		})
		cs := v6cLanded(t, h.blows(h.attack("a", "d"), "d", "a"))
		v6cKs(t, cs, B, []float64{x.Float("counter_k")}, []int{x.Int("at100")})
	})
}

func TestV6C_Bodyguard(t *testing.T) {
	// ally X (6,6) is struck by enemy E (7,6); ally G (7,7) stands next to X and reaches E.
	guarded := func(t *testing.T, gTraits, eTraits []string) *v6H {
		t.Helper()
		h := v6Arena(t)
		h.place("X", v6Unit{X: 6, Y: 6})
		h.place("G", v6Unit{X: 7, Y: 7, Traits: gTraits})
		h.place("E", v6Unit{Side: "enemy", X: 7, Y: 6, Traits: eTraits})
		h.sure()
		h.endSide()
		return h
	}

	t.Run("C-bodyguard-1", func(t *testing.T) {
		x := v6Expect(t, "C-bodyguard-1")
		h := guarded(t, []string{"bodyguard"}, nil)
		B := h.baseWithout("G", "E", "", func(f *v6H) { f.forget("G", "bodyguard") })
		r := h.attack("E", "X")
		v6cKs(t, v6cLanded(t, h.blows(r, "G", "E")), B, []float64{x.Float("guard_k")}, []int{x.Int("at100")})
		assert.Len(t, h.blows(r, "E", "G"), x.Int("answers_to_guard"), "호위 타격에는 반격하지 않는다")
	})

	t.Run("C-bodyguard-2", func(t *testing.T) {
		x := v6Expect(t, "C-bodyguard-2")
		// a shot: archer E (8,6) shoots X (6,6) over G (7,6), who reaches E.
		h := v6Arena(t)
		h.place("X", v6Unit{X: 6, Y: 6})
		h.place("G", v6Unit{X: 7, Y: 6, Traits: []string{"bodyguard"}})
		h.place("E", v6Unit{Side: "enemy", Class: "archer", X: 8, Y: 6})
		h.sure()
		h.endSide()
		assert.Len(t, h.blows(h.attack("E", "X"), "G", "E"), x.Int("ranged_guard_strikes"), "원거리 공격에는 호위 없음")

		// out of reach: E (6,5) strikes X, G (7,7) cannot reach (6,5).
		o := v6Arena(t)
		o.place("X", v6Unit{X: 6, Y: 6})
		o.place("G", v6Unit{X: 7, Y: 7, Traits: []string{"bodyguard"}})
		o.place("E", v6Unit{Side: "enemy", X: 6, Y: 5})
		o.sure()
		o.endSide()
		assert.Len(t, o.blows(o.attack("E", "X"), "G", "E"), x.Int("unreached_guard_strikes"), "닿지 않으면 호위 없음")
	})

	t.Run("C-bodyguard-3", func(t *testing.T) {
		x := v6Expect(t, "C-bodyguard-3")
		for name, eTraits := range map[string][]string{"plain": nil, "ward": {"counter_ward"}} {
			v := x.Sub(name)
			h := guarded(t, []string{"bodyguard", "reprisal"}, eTraits)
			h.status("G", "reprisal", x.Int("stacks"), 0)
			B := h.baseWithout("G", "E", "", func(f *v6H) {
				f.forget("E", "counter_ward")
				f.unstatus("G", "reprisal")
			})
			r := h.attack("E", "X")
			v6cKs(t, v6cLanded(t, h.blows(r, "G", "E")), B, []float64{v.Float("guard_k")}, []int{v.Int("at100")})
			assert.Equal(t, x.Int("stacks_after"), h.statusOf("G", "reprisal").Turns, "%s: 호위는 보복을 쓰지 않는다", name)
		}
	})
}

func TestV6C_PalmWind(t *testing.T) {
	// a 무도가 at (5,6) tries to strike an enemy at each offset.
	reach := func(t *testing.T, traits, equip []string, dx, dy int) (*v6H, error) {
		t.Helper()
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "brawler", X: 5, Y: 6, Traits: traits, Equip: equip})
		h.place("d", v6Unit{Side: "enemy", X: 5 + dx, Y: 6 + dy})
		h.sure()
		_, err := h.fork().try(Command{Kind: "attack", Actor: "a", Target: "d"})
		return h, err
	}

	t.Run("C-palm_wind-1", func(t *testing.T) {
		x := v6Expect(t, "C-palm_wind-1")
		cells := x.Ints("cells")
		want, control := x.Ints("reach"), x.Ints("control_reach")
		require.Len(t, cells, 2*len(want))
		for i := range want {
			dx, dy := cells[2*i], cells[2*i+1]
			_, err := reach(t, []string{"palm_wind"}, nil, dx, dy)
			assert.Equal(t, want[i] == 1, err == nil, "장풍 (%d,%d): %v", dx, dy, err)
			_, err = reach(t, nil, nil, dx, dy)
			assert.Equal(t, control[i] == 1, err == nil, "장풍 없이 (%d,%d): %v", dx, dy, err)
		}
		h, err := reach(t, []string{"palm_wind"}, nil, 2, 0)
		require.NoError(t, err)
		B := h.baseWithout("a", "d", "", func(f *v6H) { f.forget("a", "palm_wind") })
		v6cKs(t, v6cLanded(t, h.blows(h.attack("a", "d"), "a", "d")), B, []float64{x.Float("first_k")}, []int{x.Int("at100")})
	})

	t.Run("C-palm_wind-2", func(t *testing.T) {
		x := v6Expect(t, "C-palm_wind-2")
		h, err := reach(t, []string{"palm_wind"}, nil, 2, 0)
		require.NoError(t, err)
		h.status("d", "guard", 2, 0) // 경계 상태: 근접 물리 타격을 막는다
		assert.InDelta(t, x.Float("hit_chance"), h.hitChance("a", "d", ""), 1e-9, "거리 2 장풍 타격은 근접 판정")
		bs := h.blows(h.attack("a", "d"), "a", "d")
		require.Len(t, bs, 1)
		assert.Equal(t, x.Bool("missed"), bs[0].Miss)
	})

	t.Run("C-palm_wind-3", func(t *testing.T) {
		x := v6Expect(t, "C-palm_wind-3")
		arrow := []string{"featherless_arrow"}
		cells := x.Ints("cells")
		want := x.Ints("reach")
		require.Len(t, cells, 2*len(want))
		for i := range want {
			_, err := reach(t, nil, arrow, cells[2*i], cells[2*i+1])
			assert.Equal(t, want[i] == 1, err == nil, "몰우전 (%d,%d): %v", cells[2*i], cells[2*i+1], err)
		}
		// 경계 상태(guard)는 근접 물리 타격만 막는다: 거리 2 몰우전 타격은 원거리라 막히지 않는다.
		for name, traits := range map[string][]string{"arrow": nil, "learned_and_arrow": {"palm_wind"}} {
			v := x.Sub(name)
			h, err := reach(t, traits, arrow, 2, 0)
			require.NoError(t, err)
			h.status("d", "guard", 2, 0)
			assert.Equal(t, v.Bool("guard_blocks"), h.hitChance("a", "d", "") == 0, "%s: 거리 2는 원거리 판정", name)
			B := h.rawDamage("a", "d", "")
			bs := h.blows(h.attack("a", "d"), "a", "d")
			require.Len(t, bs, 1)
			assert.Equal(t, v.Bool("hit"), bs[0].Hit, name)
			v6cAt100(t, v.Float("k"), v.Int("at100"))
			assert.Equal(t, v6Floor(B, v.Float("k")), bs[0].Damage, name)
		}
		// 방호(ward_physical, 경계 준비병법)는 원거리 물리 타격도 막는다.
		w, err := reach(t, nil, arrow, 2, 0)
		require.NoError(t, err)
		w.status("d", "ward_physical", 2, 0)
		bs := w.blows(w.attack("a", "d"), "a", "d")
		require.Len(t, bs, 1)
		assert.Equal(t, x.Str("ward_text"), bs[0].Text, "방호가 원거리 타격을 막는다")
		assert.Equal(t, x.Ints("ward_after"), v6cSt(w, "d", "ward_physical"), "막고 사라진다")
	})

	t.Run("C-palm_wind-4", func(t *testing.T) {
		x := v6Expect(t, "C-palm_wind-4")
		for name, aTraits := range map[string][]string{"plain": nil, "ward": {"counter_ward"}} {
			v := x.Sub(name)
			h := v6Arena(t)
			h.place("a", v6Unit{Class: "archer", X: 4, Y: 6, Traits: aTraits})
			h.place("d", v6Unit{Side: "enemy", Class: "brawler", X: 6, Y: 6, Traits: []string{"palm_wind"}})
			h.sure()
			B := h.baseWithout("d", "a", "", func(f *v6H) { f.forget("a", "counter_ward") })
			cs := v6cLanded(t, h.blows(h.attack("a", "d"), "d", "a"))
			v6cKs(t, cs, B, []float64{v.Float("counter_k")}, []int{v.Int("at100")})
		}
	})
}

func TestV6C_Assist(t *testing.T) {
	// a (5,6) strikes d (6,6); w (7,6) stands next to d.
	assisted := func(t *testing.T, wTraits, dTraits []string) *v6H {
		t.Helper()
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6})
		h.place("w", v6Unit{X: 7, Y: 6, Traits: wTraits})
		h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: dTraits})
		h.sure()
		return h
	}

	t.Run("C-assist-1", func(t *testing.T) {
		x := v6Expect(t, "C-assist-1")
		h := assisted(t, []string{"assist"}, nil)
		B := h.baseWithout("w", "d", "", func(f *v6H) { f.forget("w", "assist") })
		r := h.attack("a", "d")
		v6cKs(t, v6cLanded(t, h.blows(r, "w", "d")), B, []float64{x.Float("assist_k")}, []int{x.Int("at100")})
		assert.Len(t, h.blows(r, "d", "w"), x.Int("answers_to_assist"), "협동 타격은 반격을 부르지 않는다")
	})

	t.Run("C-assist-2", func(t *testing.T) {
		x := v6Expect(t, "C-assist-2")
		h := assisted(t, []string{"assist", "assist_2"}, nil)
		B := h.baseWithout("w", "d", "", func(f *v6H) { f.forget("w", "assist", "assist_2") })
		v6cKs(t, v6cLanded(t, h.blows(h.attack("a", "d"), "w", "d")), B, []float64{x.Float("stage2_k")}, []int{x.Int("stage2_at100")})

		e := assisted(t, []string{"assist", "assist_2"}, nil)
		e.endSide()
		assert.Len(t, e.blows(e.attack("d", "a"), "w", "d"), x.Int("enemy_turn_assist_strikes"), "자기 차례의 공격에만 가세")
	})

	t.Run("C-assist-3", func(t *testing.T) {
		x := v6Expect(t, "C-assist-3")
		h := assisted(t, []string{"assist", "assist_2"}, []string{"iron_armor"})
		strip := func(f *v6H) {
			f.forget("w", "assist", "assist_2")
			f.forget("d", "iron_armor")
		}
		Bw, Ba := h.baseWithout("w", "d", "", strip), h.baseWithout("a", "d", "", strip)
		full := h.maxHP("d")
		r := h.attack("a", "d")
		as := v6cLanded(t, h.blows(r, "a", "d"))
		require.Len(t, as, 1)
		assert.Equal(t, v6cBulwark(Ba, full, x.Float("bulwark")), as[0].Damage, "주 공격도 철갑")
		ws := v6cLanded(t, h.blows(r, "w", "d"))
		require.Len(t, ws, 1)
		assert.Equal(t, v6cBulwark(Bw*x.Float("assist_k"), full, x.Float("bulwark")), ws[0].Damage, "협동 0.7 뒤 철갑")
	})
}

func TestV6C_Reversal(t *testing.T) {
	// a (Lv30, 민첩 120) is struck by e (Lv20, 민첩 10): e hits 30%, a hits 100%; with the hit roll at 50
	// e's blows miss and a's land.
	nimble := v6Unit{Level: 30, Stats: [6]int{50, 50, 50, 120, 50, 50}}
	clumsy := v6Unit{Side: "enemy", Stats: [6]int{50, 50, 50, 10, 50, 90}}
	at := func(u v6Unit, x, y int, traits ...string) v6Unit {
		u.X, u.Y, u.Traits = x, y, traits
		return u
	}

	t.Run("C-reversal-1", func(t *testing.T) {
		x := v6Expect(t, "C-reversal-1")
		h := v6Arena(t)
		h.place("a", at(nimble, 5, 6, "reversal"))
		h.place("e", at(clumsy, 6, 6))
		h.sure()
		h.pin(rollHit, 50)
		h.endSide()
		assert.InDelta(t, x.Float("e_hit"), h.hitChance("e", "a", ""), 1e-9)
		assert.InDelta(t, x.Float("a_hit"), h.hitChance("a", "e", ""), 1e-9)
		B := h.baseWithout("a", "e", "", func(f *v6H) { f.forget("a", "reversal") })
		r := h.attack("e", "a")
		eb := h.blows(r, "e", "a")
		require.Len(t, eb, 1)
		require.True(t, eb[0].Miss, "e의 타격이 명중 판정에서 빗나간다")
		cs := v6cLanded(t, h.blows(r, "a", "e"))
		require.NotEmpty(t, cs)
		assert.Equal(t, x.Bool("counter_crit"), cs[0].Crit)
		v6cKs(t, cs[:1], B, []float64{x.Float("counter_k")}, []int{x.Int("at100")})
		assert.Equal(t, x.Bool("reversal_after"), h.statusOf("a", "reversal").Turns > 0, "쓰면 소모")
	})

	t.Run("C-reversal-2", func(t *testing.T) {
		x := v6Expect(t, "C-reversal-2")
		w := x.Sub("warded")
		h := v6Arena(t)
		h.place("a", at(nimble, 5, 6, "reversal"))
		h.place("e", at(clumsy, 6, 6))
		h.sure()
		h.pin(rollHit, 50)
		h.endSide()
		h.status("a", "ward_physical", 2, 0) // 방호
		B := h.baseWithout("a", "e", "", func(f *v6H) { f.forget("a", "reversal") })
		r := h.attack("e", "a")
		eb := h.blows(r, "e", "a")
		require.Len(t, eb, 1)
		require.Equal(t, "ward_physical", eb[0].Text, "방호가 막았다")
		cs := v6cLanded(t, h.blows(r, "a", "e"))
		require.NotEmpty(t, cs)
		assert.Equal(t, w.Bool("counter_crit"), cs[0].Crit, "막힌 타격은 피함이 아니다")
		v6cKs(t, cs[:1], B, []float64{w.Float("counter_k")}, []int{w.Int("at100")})

		s := x.Sub("stored")
		g := v6Arena(t)
		g.place("a", at(nimble, 5, 6, "reversal"))
		archer := at(clumsy, 5, 4)
		archer.Class = "archer"
		g.place("e", archer)
		g.sure()
		g.pin(rollHit, 50)
		g.endSide()
		r = g.attack("e", "a")
		eb = g.blows(r, "e", "a")
		require.Len(t, eb, 1)
		require.True(t, eb[0].Miss)
		assert.Empty(t, g.blows(r, "a", "e"), "거리 2: 반격하지 못한다")
		assert.Equal(t, s.Bool("after_miss"), g.statusOf("a", "reversal").Turns > 0, "반전 하나를 저장")
		g.endSide()
		require.Equal(t, "ally", g.e.state.Turn)
		assert.Equal(t, s.Bool("after_own_turn_start"), g.statusOf("a", "reversal").Turns > 0, "자기 차례 시작에 사라진다")
	})

	t.Run("C-reversal-3", func(t *testing.T) {
		x := v6Expect(t, "C-reversal-3")
		b := x.Sub("boost")
		h := v6Arena(t)
		h.place("a", at(nimble, 5, 6, "reversal", "counter_art", "counter_art_2", "crit_boost", "crit_boost_2"))
		h.place("e", at(clumsy, 6, 6))
		h.sure()
		h.pin(rollHit, 50)
		h.endSide()
		B := h.baseWithout("a", "e", "", func(f *v6H) { f.forget("a", "reversal", "counter_art", "counter_art_2", "crit_boost", "crit_boost_2") })
		r := h.attack("e", "a")
		cs := v6cLanded(t, h.blows(r, "a", "e"))
		require.NotEmpty(t, cs)
		assert.True(t, cs[0].Crit)
		v6cKs(t, cs[:1], B, []float64{b.Float("counter_k")}, []int{b.Int("at100")})

		d := x.Sub("diamond")
		g := v6Arena(t)
		g.place("a", at(nimble, 5, 6, "reversal", "counter_art", "counter_art_2", "crit_boost", "crit_boost_2"))
		g.place("e", at(clumsy, 6, 6, "diamond", "diamond_2"))
		g.sure()
		g.pin(rollHit, 50)
		g.endSide()
		r = g.attack("e", "a")
		cs = g.blows(r, "a", "e")
		require.NotEmpty(t, cs)
		assert.Equal(t, d.Bool("counter_first_miss"), cs[0].Miss, "금강 2단계: 확정 치명 타격은 빗나감")
		assert.Equal(t, d.Int("counter_first_damage"), cs[0].Damage)
		assert.Equal(t, d.Bool("reversal_after"), g.statusOf("a", "reversal").Turns > 0, "빗나가도 소모")
	})

	t.Run("C-reversal-4", func(t *testing.T) {
		x := v6Expect(t, "C-reversal-4")
		h := v6Arena(t)
		h.place("G", at(nimble, 6, 6, "reversal", "bodyguard"))
		h.place("X", v6Unit{X: 5, Y: 7, Stats: [6]int{50, 50, 50, 10, 50, 50}})
		archer := at(clumsy, 6, 4)
		archer.Class = "archer"
		h.place("e1", archer)
		quick := v6Unit{Side: "enemy", Level: 30, Stats: [6]int{50, 50, 50, 120, 50, 90}}
		h.place("e2", at(quick, 6, 7))
		h.place("e3", at(quick, 7, 6))
		h.sure()
		h.pin(rollHit, 50)
		h.endSide()
		B := h.baseWithout("G", "e2", "", func(f *v6H) { f.forget("G", "reversal") })
		r := h.attack("e1", "G")
		require.True(t, h.blows(r, "e1", "G")[0].Miss)
		require.True(t, h.statusOf("G", "reversal").Turns > 0, "e1의 빗나간 화살로 반전 저장")

		r = h.attack("e2", "X")
		gs := v6cLanded(t, h.blows(r, "G", "e2"))
		require.Len(t, gs, 1, "호위 한 번")
		assert.Equal(t, x.Bool("guard_crit"), gs[0].Crit, "호위는 반전을 쓰지 않는다")
		v6cKs(t, gs, B, []float64{x.Float("guard_k")}, []int{x.Int("guard_at100")})
		assert.Equal(t, x.Bool("reversal_after_guard"), h.statusOf("G", "reversal").Turns > 0)

		r = h.attack("e3", "G")
		cs := v6cLanded(t, h.blows(r, "G", "e3"))
		require.NotEmpty(t, cs)
		assert.Equal(t, x.Bool("counter_crit"), cs[0].Crit)
		v6cKs(t, cs[:1], B, []float64{x.Float("counter_k")}, []int{x.Int("counter_at100")})
		assert.Equal(t, x.Bool("reversal_after_counter"), h.statusOf("G", "reversal").Turns > 0)
	})
}
