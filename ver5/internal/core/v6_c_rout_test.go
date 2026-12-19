
package core

// 영역 C: 격퇴 후속과 연쇄(요극·위압·승세·무쌍술). 기대값은 expected-C.json에서만 읽는다.

import (
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// v6cHalberd is a 장창병 holding 방천화극 (요극) at (5,6) with the traits given.
func v6cHalberd(traits ...string) v6Unit {
	return v6Unit{Class: "pikeman", X: 5, Y: 6, Equip: []string{"fangtian_halberd"}, Traits: traits}
}

// v6cFoes places enemies of light infantry at the cells, with the HP given (0 leaves it full).
func v6cFoes(h *v6H, foes map[string][3]int) {
	h.t.Helper()
	for _, id := range slices.Sorted(maps.Keys(foes)) {
		f := foes[id]
		h.place(id, v6Unit{Side: "enemy", X: f[0], Y: f[1]})
		if f[2] > 0 {
			h.setHP(id, f[2])
		}
	}
}

func TestV6C_HalberdSweep(t *testing.T) {
	t.Run("C-halberd_sweep-1", func(t *testing.T) {
		x := v6Expect(t, "C-halberd_sweep-1")
		h := v6Arena(t)
		h.place("p", v6cHalberd())
		v6cFoes(h, map[string][3]int{"d1": {6, 6, 1}, "d2": {5, 5, 0}, "d3": {5, 7, 1000}, "f": {8, 8, 0}})
		h.sure()
		B := h.rawDamage("p", "d3", "")
		r := h.attack("p", "d1")
		assert.Equal(t, x.Strs("struck_order"), v6cStruck(r, "p"))
		v6cKs(t, v6cLanded(t, h.blows(r, "p", "d3")), B, []float64{x.Float("sweep_k")}, []int{x.Int("at100")})
	})

	t.Run("C-halberd_sweep-2", func(t *testing.T) {
		x := v6Expect(t, "C-halberd_sweep-2")
		h := v6Arena(t)
		h.place("p", v6cHalberd())
		v6cFoes(h, map[string][3]int{"d1": {6, 6, 1}, "d3": {5, 7, 300}, "d2": {5, 5, 1500}, "d4": {4, 6, 1500}, "f": {7, 7, 10}})
		h.sure()
		B3, B2 := h.rawDamage("p", "d3", ""), h.rawDamage("p", "d2", "")
		require.Less(t, 300.0, B3*x.Float("sweep_k"), "준비: 요극 한 타가 d3을 쓰러뜨린다")
		r := h.attack("p", "d1")
		assert.Equal(t, x.Strs("struck_order"), v6cStruck(r, "p"))
		assert.Equal(t, 0, h.unit("d3").HP)
		v6cKs(t, v6cLanded(t, h.blows(r, "p", "d2")), B2, []float64{x.Float("sweep_k")}, []int{x.Int("at100")})
	})

	t.Run("C-halberd_sweep-3", func(t *testing.T) {
		x := v6Expect(t, "C-halberd_sweep-3")
		for _, name := range []string{"weak_point", "momentum"} {
			v := x.Sub(name)
			traits := []string{"intimidate", "intimidate_2", "weak_point"}
			if name == "momentum" {
				traits = append(traits, "momentum")
			}
			h := v6Arena(t)
			h.place("p", v6cHalberd(traits...))
			v6cFoes(h, map[string][3]int{"d1": {6, 6, 1}, "d3": {5, 7, 1500}, "d2": {5, 5, 0}})
			h.sure()
			if name == "momentum" {
				h.buff("p", "attack", "defense", "agility")
			}
			// B at the sweep: d3 carries 강화 위압's four debuffs, the coefficient traits are taken off.
			B := h.baseWithout("p", "d3", "", func(f *v6H) {
				f.forget("p", "weak_point", "momentum")
				f.debuff("d3", "attack", "morale", "defense", "agility")
			})
			r := h.attack("p", "d1")
			assert.Equal(t, x.Strs("struck_order"), v6cStruck(r, "p"), name)
			v6cKs(t, v6cLanded(t, h.blows(r, "p", "d3")), B, []float64{v.Float("sweep_k")}, []int{v.Int("at100")})
			v6cStatuses(t, h, "d3", x.Sub("d3_statuses"))
		}
	})

	t.Run("C-halberd_sweep-4", func(t *testing.T) {
		x := v6Expect(t, "C-halberd_sweep-4")
		h := v6Arena(t)
		h.place("p", v6cHalberd("intimidate"))
		v6cFoes(h, map[string][3]int{"d1": {6, 6, 1}, "d3": {5, 7, 300}, "d2": {4, 6, 1500}, "d5": {6, 8, 0}})
		h.sure()
		B2 := h.rawDamage("p", "d2", "")
		r := h.attack("p", "d1")
		assert.Equal(t, x.Strs("struck_order"), v6cStruck(r, "p"))
		v6cKs(t, v6cLanded(t, h.blows(r, "p", "d2")), B2, []float64{x.Float("sweep_k")}, []int{x.Int("at100")})
		v6cStatuses(t, h, "d5", x.Sub("d5_statuses"))
		v6cStatuses(t, h, "d2", x.Sub("d2_statuses"))
	})

	t.Run("C-halberd_sweep-5", func(t *testing.T) {
		x := v6Expect(t, "C-halberd_sweep-5")
		h := v6Arena(t)
		h.place("p", v6cHalberd())
		h.place("w", v6Unit{X: 4, Y: 7, Traits: []string{"assist", "intimidate"}})
		v6cFoes(h, map[string][3]int{"d1": {6, 6, 1}, "d3": {5, 7, 0}, "d2": {5, 5, 1500}, "d5": {6, 8, 0}})
		h.sure()
		B3 := h.rawDamage("p", "d3", "")
		h.setHP("d3", v6Floor(B3, x.Float("sweep_k"))+50) // p's sweep leaves 50, w's assist (≥ 0.35 B) fells it
		r := h.attack("p", "d1")
		assert.Equal(t, x.Strs("struck_order"), v6cStruck(r, "p"))
		v6cKs(t, v6cLanded(t, h.blows(r, "p", "d3")), B3, []float64{x.Float("sweep_k")}, []int{x.Int("at100")})
		assert.Equal(t, x.Str("d3_killer"), v6cKiller(r, "d3"), "협동한 장수가 마무리")
		v6cStatuses(t, h, "d5", x.Sub("d5_statuses"))
	})

	t.Run("C-halberd_sweep-6", func(t *testing.T) {
		x := v6Expect(t, "C-halberd_sweep-6")
		h := v6Arena(t)
		h.place("p", v6cHalberd())
		v6cFoes(h, map[string][3]int{"e": {6, 6, 1}, "d3": {5, 7, 1500}})
		h.sure()
		h.endSide()
		B := h.rawDamage("p", "d3", "")
		r := h.attack("e", "p")
		assert.Equal(t, x.Strs("struck_order"), v6cStruck(r, "p"), "반격 격퇴 → 요극")
		v6cKs(t, v6cLanded(t, h.blows(r, "p", "d3")), B, []float64{x.Float("sweep_k")}, []int{x.Int("at100")})
	})
}

func TestV6C_Intimidate(t *testing.T) {
	// a (5,6) fells d1 (6,6); e1 (7,6) stands next to d1, e2 (8,6) two cells away, ally x (6,7) next to d1.
	fell := func(t *testing.T, aTraits []string) *v6H {
		t.Helper()
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: aTraits})
		h.place("x", v6Unit{X: 6, Y: 7})
		v6cFoes(h, map[string][3]int{"d1": {6, 6, 1}, "e1": {7, 6, 0}, "e2": {8, 6, 0}})
		h.sure()
		return h
	}

	t.Run("C-intimidate-1", func(t *testing.T) {
		x := v6Expect(t, "C-intimidate-1")
		h := fell(t, []string{"intimidate"})
		h.attack("a", "d1")
		require.Equal(t, 0, h.unit("d1").HP)
		for _, id := range []string{"e1", "e2", "x"} {
			v6cStatuses(t, h, id, x.Sub(id))
		}
	})

	t.Run("C-intimidate-2", func(t *testing.T) {
		x := v6Expect(t, "C-intimidate-2")
		h := fell(t, []string{"intimidate", "intimidate_2", "status_double"})
		h.attack("a", "d1")
		v6cStatuses(t, h, "e1", x.Sub("stage2_e1"))

		b := fell(t, []string{"intimidate"})
		b.status("d1", "burn", 3, 0)
		v6cSource(b, "d1", "burn", "a")
		b.endSide()
		require.Equal(t, x.Int("burn_d1_hp"), b.unit("d1").HP, "화상으로 쓰러짐")
		v6cStatuses(t, b, "e1", x.Sub("burn_e1"))
	})

	t.Run("C-intimidate-3", func(t *testing.T) {
		x := v6Expect(t, "C-intimidate-3")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"intimidate"}})
		h.place("d1", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.place("e1", v6Unit{Side: "enemy", X: 7, Y: 6, Traits: []string{"strict_order"}})
		h.place("e2", v6Unit{Side: "enemy", X: 6, Y: 5})
		h.place("e3", v6Unit{Side: "enemy", X: 6, Y: 7, Traits: []string{"composure"}})
		h.setHP("d1", 1)
		h.sure()
		h.attack("a", "d1")
		after := x.Sub("after_rout")
		for _, id := range after.Keys() {
			v6cStatuses(t, h, id, after.Sub(id))
		}
		h.endSide()
		start := x.Sub("enemy_turn_start")
		for _, id := range start.Keys() {
			v6cStatuses(t, h, id, start.Sub(id))
		}
	})
}

func TestV6C_VictorySurge(t *testing.T) {
	// K (5,6) fells d (6,6); the holder H stands at (4,6) next to K.
	surge := func(t *testing.T, hx int, hTraits []string) *v6H {
		t.Helper()
		h := v6Arena(t)
		h.place("H", v6Unit{X: hx, Y: 6, Traits: hTraits})
		h.place("K", v6Unit{X: 5, Y: 6})
		h.place("d", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.setHP("d", 1)
		h.sure()
		return h
	}

	t.Run("C-victory_surge-1", func(t *testing.T) {
		x := v6Expect(t, "C-victory_surge-1")
		h := surge(t, 4, []string{"victory_surge"})
		h.clearStatus("H")
		base := h.fork()
		h.attack("K", "d")
		assert.Equal(t, x.Ints("surge"), v6cSt(h, "H", "attack"))
		assert.Equal(t, v6Floor(float64(base.stats("H").Attack), x.Float("attack_coeff")), h.stats("H").Attack)
	})

	t.Run("C-victory_surge-2", func(t *testing.T) {
		x := v6Expect(t, "C-victory_surge-2")
		far := surge(t, 3, []string{"victory_surge"})
		far.attack("K", "d")
		assert.Equal(t, x.Ints("far"), v6cSt(far, "H", "attack"), "격퇴자가 2칸 떨어짐")

		self := v6Arena(t)
		self.place("H", v6Unit{X: 5, Y: 6, Traits: []string{"victory_surge"}})
		self.place("d", v6Unit{Side: "enemy", X: 6, Y: 6})
		self.setHP("d", 1)
		self.sure()
		self.attack("H", "d")
		assert.Equal(t, x.Ints("self"), v6cSt(self, "H", "attack"), "자기 격퇴")

		burn := surge(t, 4, []string{"victory_surge"})
		burn.status("d", "burn", 3, 0)
		v6cSource(burn, "d", "burn", "K")
		burn.endSide()
		require.Equal(t, 0, burn.unit("d").HP)
		assert.Equal(t, x.Ints("burn"), v6cSt(burn, "H", "attack"), "화상 격퇴")
	})

	t.Run("C-victory_surge-3", func(t *testing.T) {
		x := v6Expect(t, "C-victory_surge-3")
		h := surge(t, 4, []string{"victory_surge"})
		h.place("s", v6Unit{Side: "enemy", Class: "scholar", X: 4, Y: 9, Traits: []string{"fire", "break_formation"}})
		h.clearStatus("H")
		h.endSide()
		h.attack("d", "K") // K strikes back and fells d
		require.Equal(t, 0, h.unit("d").HP)
		assert.Equal(t, x.Ints("in_enemy_turn"), v6cSt(h, "H", "attack"))

		c := h.fork()
		h.setMP("s", 30)
		h.skill("s", "scorch", "H")
		assert.Equal(t, x.Ints("after_strip"), v6cSt(h, "H", "attack"), "파진이 걷는다")

		c.endSide()
		require.Equal(t, "ally", c.e.state.Turn)
		assert.Equal(t, x.Ints("control_ally_turn"), v6cSt(c, "H", "attack"), "다음 보유자 진영 차례 끝까지")
		c.endSide()
		assert.Equal(t, x.Ints("control_after_ally_end"), v6cSt(c, "H", "attack"))
	})

	t.Run("C-victory_surge-4", func(t *testing.T) {
		x := v6Expect(t, "C-victory_surge-4")
		h := surge(t, 4, []string{"victory_surge", "momentum"})
		h.place("d2", v6Unit{Side: "enemy", X: 3, Y: 6})
		h.clearStatus("H")
		h.attack("K", "d")
		B := h.baseWithout("H", "d2", "", func(f *v6H) { f.forget("H", "momentum") })
		v6cKs(t, v6cLanded(t, h.blows(h.attack("H", "d2"), "H", "d2")), B, []float64{x.Float("first_k")}, []int{x.Int("at100")})
	})
}

func TestV6C_SweepArt(t *testing.T) {
	// a (5,6) with 무쌍술 among d1 (6,6), d2 (5,7), d3 (4,6).
	ring3 := func(t *testing.T, aTraits []string, foeTraits map[string][]string) *v6H {
		t.Helper()
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: aTraits})
		for id, p := range map[string][2]int{"d1": {6, 6}, "d2": {5, 7}, "d3": {4, 6}} {
			if _, skip := foeTraits["-"+id]; skip {
				continue
			}
			h.place(id, v6Unit{Side: "enemy", X: p[0], Y: p[1], Traits: foeTraits[id]})
		}
		h.sure()
		h.setMP("a", 50)
		return h
	}

	t.Run("C-sweep_art-1", func(t *testing.T) {
		x := v6Expect(t, "C-sweep_art-1")
		h := ring3(t, []string{"sweep_art"}, nil)
		B := map[string]float64{}
		for _, id := range []string{"d1", "d2", "d3"} {
			B[id] = h.rawDamage("a", id, "")
		}
		r := h.skill("a", "sweep", "d1")
		assert.Equal(t, 50-x.Int("mp_cost"), h.unit("a").MP)
		order := v6cStruck(r, "a")
		require.Len(t, order, 3)
		assert.Equal(t, x.Str("first"), order[0], "겨눈 대상부터")
		for _, id := range []string{"d1", "d2", "d3"} {
			v6cKs(t, v6cLanded(t, h.blows(r, "a", id)), B[id], []float64{x.Float("k")}, []int{x.Int("at100")})
			assert.Len(t, h.blows(r, id, "a"), x.Int("counters_each"), "대상마다 반격")
		}
	})

	t.Run("C-sweep_art-2", func(t *testing.T) {
		x := v6Expect(t, "C-sweep_art-2")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "archer", X: 5, Y: 6, Traits: []string{"sweep_art"}})
		h.place("d1", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.setMP("a", 50)
		_, err := h.try(Command{Kind: "skill", Actor: "a", Skill: "sweep", Target: "d1"})
		assert.Equal(t, x.Bool("archer_refused"), err != nil, "근접 병종만 발휘: %v", err)

		m := ring3(t, []string{"sweep_art"}, nil)
		m.setMP("a", 39)
		_, err = m.try(Command{Kind: "skill", Actor: "a", Skill: "sweep", Target: "d1"})
		assert.Equal(t, x.Bool("refused_at_39"), err != nil, "병법치 39")

		d := ring3(t, []string{"sweep_art"}, map[string][]string{"-d2": nil, "-d3": nil})
		d.place("d4", v6Unit{Side: "enemy", X: 6, Y: 7})
		r := d.skill("a", "sweep", "d1")
		assert.Len(t, d.blows(r, "a", "d4"), x.Int("diagonal_strikes"), "대각선은 공격 범위 밖")
	})

	t.Run("C-sweep_art-3", func(t *testing.T) {
		x := v6Expect(t, "C-sweep_art-3")
		h := ring3(t, []string{"sweep_art", "reprisal"}, map[string][]string{"d2": {"counter_art", "counter_art_2"}, "-d3": nil})
		h.status("a", "reprisal", x.Int("stacks"), 0)
		strip := func(f *v6H) {
			f.unstatus("a", "reprisal")
			f.forget("d2", "counter_art", "counter_art_2")
		}
		B1, B2, Bc := h.baseWithout("a", "d1", "", strip), h.baseWithout("a", "d2", "", strip), h.baseWithout("d2", "a", "", strip)
		r := h.skill("a", "sweep", "d1")
		v6cKs(t, v6cLanded(t, h.blows(r, "a", "d1")), B1, []float64{x.Float("k")}, []int{x.Int("at100")})
		v6cKs(t, v6cLanded(t, h.blows(r, "a", "d2")), B2, []float64{x.Float("k")}, []int{x.Int("at100")})
		v6cKs(t, v6cLanded(t, h.blows(r, "d2", "a")), Bc, []float64{x.Float("d2_counter_k")}, []int{x.Int("d2_counter_at100")})
		assert.Equal(t, x.Ints("reprisal_after"), v6cSt(h, "a", "reprisal"), "행동이 끝나면 0")
	})
}
