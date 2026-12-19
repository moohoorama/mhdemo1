
package core

// 영역 D 지형: 지리활용·수영·전지형보조·험지이동·유격전·수성·진지고수.
// 지형 배율은 기본 피해 안(A × af − D × tf)에 있어 K가 아니다. 그래서 대조는 평지(배율 1.0)에 세운 같은 유닛의
// B이고, 기대 피해 = floor(B + (af − 1)·A − (tf − 1)·D)를 명세 배율로 손계산한다(rules-traits.md 0.2).

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestV6D_TerrainUse(t *testing.T) {
	t.Run("D-terrain_use-1", func(t *testing.T) {
		x := v6Expect(t, "D-terrain_use-1")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"terrain_use"}})
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.mark(6, 6, "earth", 3)
		h.sure()
		B := h.baseWithout("a", "E", "", func(f *v6H) { f.forget("a", "terrain_use") })
		assert.Equal(t, x.Int("at100"), v6Floor(100, x.Float("k")))
		b := v6dOne(t, h, h.attack("a", "E"), "a", "E")
		assert.Equal(t, v6Floor(B, x.Float("k")), b.Damage, "B %.1f", B)
	})

	t.Run("D-terrain_use-2", func(t *testing.T) {
		x := v6Expect(t, "D-terrain_use-2")
		h := v6Arena(t)
		h.place("a", v6Unit{Class: "archer", X: 2, Y: 6, Traits: []string{"terrain_use", "stone_mark"}})
		h.place("E", v6Unit{Side: "enemy", X: 5, Y: 6, Stats: [6]int{50, 50, 50, 50, 50, 100}})
		h.sure()
		h.pin(rollDouble, 0)
		strip := func(f *v6H) { f.forget("a", "terrain_use") }
		for _, round := range []string{"first_attack", "next_turn"} {
			B := h.baseWithout("a", "E", "", strip)
			bs := h.blows(h.attack("a", "E"), "a", "E")
			ks := x.Floats(round)
			require.Len(t, bs, len(ks), round)
			for i, k := range ks {
				assert.Equal(t, v6Floor(B, k), bs[i].Damage, "%s strike %d (B %.1f)", round, i+1, B)
			}
			assert.Equal(t, x.Str("cell_after"), h.cell(5, 6), "투석 흔적")
			if round == "first_attack" {
				h.nextOwnTurn()
			}
		}

		g := v6Arena(t)
		g.place("l", v6Unit{X: 5, Y: 6, Traits: []string{"terrain_use"}})
		g.place("E", v6Unit{Side: "enemy", X: 6, Y: 6})
		g.mark(6, 6, "earth", 3)
		g.sure()
		g.endSide()
		Bback := g.baseWithout("l", "E", "", func(f *v6H) { f.forget("l", "terrain_use") })
		back := g.blows(g.attack("E", "l"), "l", "E")
		require.Len(t, back, 1, "l strikes back")
		assert.Equal(t, v6Floor(Bback, x.Float("counter_k")), back[0].Damage, "반격은 지리활용 제외")
	})

	t.Run("D-terrain_use-3", func(t *testing.T) {
		x := v6Expect(t, "D-terrain_use-3")
		h := v6Arena(t)
		v6dCaster(h, "c", 3, 6, "earth", "terrain_use")
		v6dCaster(h, "f", 3, 9, "fire", "terrain_use")
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: []string{"adaptable"}})
		h.place("G", v6Unit{Side: "enemy", X: 6, Y: 9})
		h.mark(6, 6, "earth", 3)
		h.mark(6, 9, "earth", 3)
		h.sure()
		BE := h.baseWithout("c", "E", "rockfall", func(f *v6H) {
			f.forget("c", "terrain_use")
			f.forget("E", "adaptable")
			f.moveTo("E", 12, 2)
		})
		BG := h.baseWithout("f", "G", "scorch", func(f *v6H) {
			f.forget("f", "terrain_use")
			f.moveTo("G", 12, 4)
		})
		for _, k := range []string{"earth_k", "fire_k"} {
			assert.Equal(t, x.Sub("at100").Int(k), v6Floor(100, x.Float(k)), k)
		}
		assert.Equal(t, v6Floor(BE, x.Float("earth_k")), v6dOne(t, h, h.skill("c", "rockfall", "E"), "c", "E").Damage, "BE %.1f", BE)
		assert.Equal(t, v6Floor(BG, x.Float("fire_k")), v6dOne(t, h, h.skill("f", "scorch", "G"), "f", "G").Damage, "BG %.1f", BG)
	})
}

func TestV6D_Swim(t *testing.T) {
	t.Run("D-swim-1", func(t *testing.T) {
		x := v6Expect(t, "D-swim-1")
		h := v6Arena(t)
		v6dCaster(h, "c", 3, 6, "water")
		h.place("S", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: []string{"swim"}})
		h.ground(12, 2, "w--")
		h.sure()
		assert.InDelta(t, x.Float("water_factor"), v6dFactor(h, "S", 12, 2), 1e-9)
		B := h.baseWithout("c", "S", "torrent", func(f *v6H) { f.forget("S", "swim") })
		assert.Equal(t, v6Floor(B, x.Float("water_spell_k")), v6dOne(t, h, h.skill("c", "torrent", "S"), "c", "S").Damage)

		g := v6Arena(t)
		g.ground(8, 6, "w--")
		g.place("A", v6Unit{X: 7, Y: 6})
		g.place("S", v6Unit{Side: "enemy", X: 8, Y: 6, Traits: []string{"swim"}})
		g.sure()
		Bplain := g.baseWithout("A", "S", "", func(f *v6H) { f.moveTo("S", 8, 9) })
		D := float64(g.stats("S").Defense)
		b := v6dOne(t, g, g.attack("A", "S"), "A", "S")
		assert.Equal(t, v6Floor(Bplain-(x.Float("water_factor")-1)*D, 1), b.Damage, "물에 선 수영 보유자의 방어 배율")
	})

	t.Run("D-swim-2", func(t *testing.T) {
		x := v6Expect(t, "D-swim-2")
		h := v6Arena(t)
		h.weather("rain", "")
		h.place("S", v6Unit{X: 5, Y: 6, Traits: []string{"swim"}})
		h.place("N", v6Unit{X: 5, Y: 8})
		h.place("Z", v6Unit{Side: "enemy", X: 14, Y: 1})
		h.ground(12, 2, "s--")
		h.ground(13, 2, "wb-")
		for k, p := range map[string][2]int{"shallows_factor": {12, 2}, "bridge_factor": {13, 2}} {
			assert.InDelta(t, x.Float(k), v6dFactor(h, "S", p[0], p[1]), 1e-9, k)
		}
		h.clearStatus("S")
		h.clearStatus("N")
		h.nextOwnTurn()
		for _, s := range []string{"attack", "defense"} {
			assert.Equal(t, x.Ints("rain_buff"), v6dStatus(h, "S", s), "S %s in rain", s)
			assert.Equal(t, x.Ints("none"), v6dStatus(h, "N", s), "N %s", s)
		}
		h.nextOwnTurn()
		for _, s := range []string{"attack", "defense"} {
			assert.Equal(t, x.Ints("rain_buff"), v6dStatus(h, "S", s), "S %s renewed", s)
		}

		g := v6Arena(t)
		g.place("S", v6Unit{X: 5, Y: 6, Traits: []string{"swim"}})
		g.clearStatus("S")
		g.nextOwnTurn()
		for _, s := range []string{"attack", "defense"} {
			assert.Equal(t, x.Ints("none"), v6dStatus(g, "S", s), "S %s without rain", s)
		}
	})

	t.Run("D-swim-3", func(t *testing.T) {
		x := v6Expect(t, "D-swim-3")
		h := v6Arena(t)
		v6dCaster(h, "c", 3, 6, "water", "flood")
		h.place("S", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: []string{"swim"}})
		h.status("S", "magic_guard", 3, 1) // 교변
		h.sure()
		B := h.baseWithout("c", "S", "torrent", func(f *v6H) {
			f.forget("c", "flood")
			f.forget("S", "swim")
			f.unstatus("S", "magic_guard")
		})
		assert.Equal(t, x.Int("at100"), v6Floor(100, x.Float("k")))
		b := v6dOne(t, h, h.skill("c", "torrent", "S"), "c", "S")
		assert.Equal(t, x.Bool("crit"), b.Crit)
		assert.Equal(t, v6Floor(B, x.Float("k")), b.Damage, "B %.1f", B)
		assert.Equal(t, x.Str("cell_after"), h.cell(6, 6))
	})
}

func TestV6D_TerrainFooting(t *testing.T) {
	t.Run("D-terrain_footing-1", func(t *testing.T) {
		x := v6Expect(t, "D-terrain_footing-1")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"terrain_footing"}})
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.sure()
		assert.InDelta(t, x.Float("factor"), v6dFactor(h, "a", 5, 6), 1e-9)
		B := h.baseWithout("a", "E", "", func(f *v6H) { f.forget("a", "terrain_footing") })
		A := float64(h.stats("a").Attack)
		b := v6dOne(t, h, h.attack("a", "E"), "a", "E")
		assert.Equal(t, v6Floor(B+(x.Float("factor")-1)*A, 1), b.Damage, "B %.1f A %.0f", B, A)
	})

	t.Run("D-terrain_footing-2", func(t *testing.T) {
		x := v6Expect(t, "D-terrain_footing-2")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6})
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: []string{"terrain_footing"}})
		h.ground(2, 1, "lt-")
		h.place("c", v6Unit{Class: "light_cavalry", X: 1, Y: 1, Traits: []string{"terrain_footing"}})
		h.sure()
		assert.Equal(t, x.Int("forest_cost"), v6dStepCost(h, "c", 2, 1), "이동 비용 그대로")
		B := h.baseWithout("a", "E", "", func(f *v6H) { f.forget("E", "terrain_footing") })
		D := float64(h.stats("E").Defense)
		b := v6dOne(t, h, h.attack("a", "E"), "a", "E")
		assert.Equal(t, v6Floor(B-(x.Float("factor")-1)*D, 1), b.Damage, "B %.1f D %.0f", B, D)
	})

	t.Run("D-terrain_footing-3", func(t *testing.T) {
		x := v6Expect(t, "D-terrain_footing-3")
		h := v6Arena(t)
		h.place("a", v6Unit{X: 5, Y: 6, Traits: []string{"terrain_footing", "lone_warrior"}})
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: []string{"physical_ward"}})
		h.sure()
		B := h.baseWithout("a", "E", "", func(f *v6H) {
			f.forget("a", "terrain_footing", "lone_warrior")
			f.forget("E", "physical_ward")
		})
		plain := h.fork()
		plain.forget("a", "lone_warrior")
		A0, A1 := plain.stats("a").Attack, h.stats("a").Attack
		assert.Equal(t, v6Floor(float64(A0), x.Float("attack_coeff")), A1, "일기당천 공격 계수")
		b := v6dOne(t, h, h.attack("a", "E"), "a", "E")
		want := v6Floor(B-float64(A0)+x.Float("factor")*float64(A1), x.Float("k"))
		assert.Equal(t, want, b.Damage, "B %.1f A0 %d A1 %d", B, A0, A1)
	})
}

func TestV6D_RoughTerrain(t *testing.T) {
	t.Run("D-rough_terrain-1", func(t *testing.T) {
		x := v6Expect(t, "D-rough_terrain-1")
		for _, with := range []bool{true, false} {
			h := v6Arena(t)
			v6dFill(h, 0, 3, 15, 9, "lt-")
			u := v6Unit{Class: "light_cavalry", X: 1, Y: 6}
			if with {
				u.Traits = []string{"rough_terrain"}
			}
			h.place("c", u)
			key := map[bool]string{true: "farthest", false: "control_farthest"}[with]
			assert.Equal(t, x.Int(key), v6dFarthest(h, "c", 1, 0), key)
			assert.InDelta(t, x.Float("forest_factor"), v6dFactor(h, "c", 2, 6), 1e-9, "배율 유지")
		}
	})

	t.Run("D-rough_terrain-2", func(t *testing.T) {
		x := v6Expect(t, "D-rough_terrain-2")
		h := v6Arena(t)
		h.ground(2, 6, "n--")
		h.place("c", v6Unit{Class: "light_cavalry", X: 1, Y: 6, Traits: []string{"rough_terrain"}})
		h.mark(1, 7, "earth", 3)
		assert.Equal(t, x.Int("mountain_cost"), v6dStepCost(h, "c", 2, 6))
		assert.Equal(t, x.Bool("mountain_move"), v6dCanMove(h, "c", 2, 6))
		assert.Equal(t, x.Int("rubble_cost"), v6dStepCost(h, "c", 1, 7))
		h.ground(3, 3, "lt-")
		assert.Equal(t, x.Int("forest_cost"), v6dStepCost(h, "c", 3, 3))
	})

	t.Run("D-rough_terrain-3", func(t *testing.T) {
		x := v6Expect(t, "D-rough_terrain-3")
		h := v6Arena(t)
		rows := map[string]int{"rough_eroded": 2, "eroded": 6, "plain": 10}
		require.ElementsMatch(t, x.Sub("rubble_cost").Keys(), keys(rows))
		for id, y := range rows {
			u := v6Unit{X: 2, Y: y}
			if id == "rough_eroded" {
				u.Traits = []string{"rough_terrain"}
			}
			h.place(id, u)
			if id != "plain" {
				h.status(id, "erosion", 3, x.Int("erosion_value"))
			}
			h.mark(3, y, "earth", 3)
		}
		for id, y := range rows {
			assert.Equal(t, x.Sub("rubble_cost").Int(id), v6dStepCost(h, id, 3, y), id)
		}
	})

	t.Run("D-rough_terrain-4", func(t *testing.T) {
		x := v6Expect(t, "D-rough_terrain-4")
		h := v6Arena(t)
		h.ground(5, 6, "lt-")
		h.place("c", v6Unit{Class: "light_cavalry", X: 5, Y: 6, Equip: []string{"dilu"}})
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.sure()
		require.Contains(t, h.traitsOf("c"), "rough_terrain_2")
		assert.Equal(t, x.Int("forest_cost"), v6dStepCost(h, "c", 5, 6))
		plain := func(f *v6H) { f.moveTo("c", 5, 9) }
		Batt := h.baseWithout("c", "E", "", plain)
		f := h.fork()
		plain(f)
		Bdef := f.rawDamage("E", "c", "")
		r := h.attack("c", "E")
		assert.Equal(t, v6Floor(Batt, x.Float("k")), v6dOne(t, h, r, "c", "E").Damage, "숲 0.8 → 하한 1.0(공격)")
		back := h.blows(r, "E", "c")
		require.Len(t, back, 1)
		assert.Equal(t, v6Floor(Bdef, x.Float("counter_k")), back[0].Damage, "숲 0.8 → 하한 1.0(방어)")
	})
}

func TestV6D_Guerrilla(t *testing.T) {
	t.Run("D-guerrilla-1", func(t *testing.T) {
		x := v6Expect(t, "D-guerrilla-1")
		h := v6Arena(t)
		h.ground(5, 6, "lt-")
		h.ground(9, 2, "lt-")
		h.place("g", v6Unit{X: 5, Y: 6, Traits: []string{"guerrilla"}})
		h.place("c", v6Unit{X: 9, Y: 2})
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.sure()
		B := h.baseWithout("g", "E", "", func(f *v6H) { f.forget("g", "guerrilla") })
		assert.Equal(t, x.Int("at100"), v6Floor(100, x.Float("k")))
		assert.Equal(t, v6Floor(B, x.Float("k")), v6dOne(t, h, h.attack("g", "E"), "g", "E").Damage, "B %.1f", B)
		h.setMP("g", 0)
		h.setMP("c", 0)
		h.nextOwnTurn()
		assert.Equal(t, x.Int("mp_bonus"), h.unit("g").MP-h.unit("c").MP)
	})

	t.Run("D-guerrilla-2", func(t *testing.T) {
		x := v6Expect(t, "D-guerrilla-2")
		h := v6Arena(t)
		h.ground(5, 6, "lt-")
		h.ground(4, 9, "lt-")
		h.place("in", v6Unit{X: 4, Y: 6, Traits: []string{"guerrilla"}})
		h.place("out", v6Unit{X: 4, Y: 9, Traits: []string{"guerrilla"}})
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 6})
		h.place("F", v6Unit{Side: "enemy", X: 6, Y: 9})
		h.sure()
		h.move("in", 5, 6)
		h.move("out", 5, 9)
		strip := func(id string) func(f *v6H) { return func(f *v6H) { f.forget(id, "guerrilla") } }
		Bin, Bout := h.baseWithout("in", "E", "", strip("in")), h.baseWithout("out", "F", "", strip("out"))
		assert.Equal(t, v6Floor(Bin, x.Float("into_forest_k")), v6dOne(t, h, h.attack("in", "E"), "in", "E").Damage, "숲으로 들어가 타격")
		assert.Equal(t, v6Floor(Bout, x.Float("out_of_forest_k")), v6dOne(t, h, h.attack("out", "F"), "out", "F").Damage, "숲에서 나와 타격")
		h.setMP("in", 0)
		h.setMP("out", 0)
		h.nextOwnTurn()
		assert.Equal(t, x.Int("mp_gap"), h.unit("in").MP-h.unit("out").MP, "회복은 차례 시작 위치")
	})

	t.Run("D-guerrilla-3", func(t *testing.T) {
		x := v6Expect(t, "D-guerrilla-3")
		h := v6Arena(t)
		h.ground(5, 6, "lt-")
		h.place("g", v6Unit{X: 5, Y: 6, Traits: []string{"guerrilla", "ambush_crit"}})
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: []string{"physical_ward"}})
		h.sure()
		B := h.baseWithout("g", "E", "", func(f *v6H) {
			f.forget("g", "guerrilla", "ambush_crit")
			f.forget("E", "physical_ward")
		})
		assert.Equal(t, x.Int("at100"), v6Floor(100, x.Float("k")))
		assert.Equal(t, v6Floor(B, x.Float("k")), v6dOne(t, h, h.attack("g", "E"), "g", "E").Damage, "B %.1f", B)
	})

	t.Run("D-guerrilla-4", func(t *testing.T) {
		x := v6Expect(t, "D-guerrilla-4")
		h := v6Arena(t)
		h.ground(5, 6, "lt-")
		h.ground(9, 2, "lt-")
		lv := []string{"guerrilla", "guerrilla_2"}
		h.place("g", v6Unit{X: 5, Y: 6, Traits: lv})
		h.place("p", v6Unit{X: 5, Y: 9, Traits: lv})
		h.place("q", v6Unit{X: 9, Y: 2, Traits: lv})
		full := h.maxHP("g")
		lost := map[string]int{"g": x.Int("lost_big"), "p": x.Int("lost_big"), "q": x.Int("lost_small")}
		for id, n := range lost {
			h.setHP(id, full-n)
		}
		h.nextOwnTurn()
		regen := v6Floor(float64(full), x.Float("regen_ratio"))
		assert.Equal(t, min(regen, lost["g"]), h.unit("g").HP-(full-lost["g"]), "숲, 잃은 병력 충분")
		assert.Equal(t, x.Int("plain_gain"), h.unit("p").HP-(full-lost["p"]), "평지")
		assert.Equal(t, min(regen, lost["q"]), h.unit("q").HP-(full-lost["q"]), "잃은 만큼만")
	})
}

func TestV6D_CastleMind(t *testing.T) {
	t.Run("D-castle_mind-1", func(t *testing.T) {
		x := v6Expect(t, "D-castle_mind-1")
		h := v6Arena(t)
		h.ground(5, 6, "i--")
		h.place("k", v6Unit{X: 5, Y: 6, Traits: []string{"castle_mind"}})
		f := h.fork()
		f.forget("k", "castle_mind")
		D0, M0 := f.stats("k").Defense, f.stats("k").Mind
		require.Equal(t, x.Str("higher"), map[bool]string{true: "defense", false: "mind"}[D0 > M0])
		hi := max(D0, M0)
		s := h.stats("k")
		assert.Equal(t, hi, s.Defense)
		assert.Equal(t, hi, s.Mind, "D0 %d M0 %d", D0, M0)
	})

	t.Run("D-castle_mind-2", func(t *testing.T) {
		x := v6Expect(t, "D-castle_mind-2")
		cells := map[string]string{"plain": "l--", "castle": "lo-", "open_gate": "m-O", "scholar_inner": "i--"}
		raised := x.Sub("raised")
		require.ElementsMatch(t, raised.Keys(), keys(cells))
		h := v6Arena(t)
		col := 1
		at := map[string]int{}
		for _, name := range raised.Keys() {
			h.ground(col, 6, cells[name])
			u := v6Unit{X: col, Y: 6, Traits: []string{"castle_mind"}}
			if name == "scholar_inner" {
				u.Class = "scholar"
			}
			h.place(name, u)
			at[name] = col
			col += 3
		}
		for _, name := range raised.Keys() {
			f := h.fork()
			f.forget(name, "castle_mind")
			D0, M0 := f.stats(name).Defense, f.stats(name).Mind
			s := h.stats(name)
			if raised.Bool(name) {
				assert.Equal(t, []int{max(D0, M0), max(D0, M0)}, []int{s.Defense, s.Mind}, name)
			} else {
				assert.Equal(t, []int{D0, M0}, []int{s.Defense, s.Mind}, name)
			}
		}
	})

	t.Run("D-castle_mind-3", func(t *testing.T) {
		x := v6Expect(t, "D-castle_mind-3")
		h := v6Arena(t)
		h.ground(5, 6, "i--")
		h.place("k", v6Unit{X: 5, Y: 6, Traits: []string{"castle_mind", "hold_ground"}})
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: []string{"spell_lower_defense"}})
		h.sure()
		f := h.fork()
		f.forget("k", "castle_mind", "hold_ground")
		hi := max(f.stats("k").Defense, f.stats("k").Mind)
		h.wait("k")
		h.endSide()
		s := h.stats("k")
		assert.Equal(t, v6Floor(float64(hi), x.Float("defense_coeff_held")), s.Defense, "진지고수 + 수성")
		assert.Equal(t, hi, s.Mind)
		h.attack("E", "k")
		require.Equal(t, x.Ints("defense_debuff"), v6dStatus(h, "k", "defense"))
		s = h.stats("k")
		assert.Equal(t, v6Floor(float64(hi), x.Float("defense_coeff_debuffed")), s.Defense, "1 + 0.2 − 0.2")
		assert.Equal(t, hi, s.Mind)
	})
}

func TestV6D_HoldGround(t *testing.T) {
	t.Run("D-hold_ground-1", func(t *testing.T) {
		x := v6Expect(t, "D-hold_ground-1")
		h := v6Arena(t)
		h.place("H", v6Unit{X: 5, Y: 6, Traits: []string{"hold_ground"}})
		h.place("E", v6Unit{Side: "enemy", X: 9, Y: 9})
		D0 := h.stats("H").Defense
		h.wait("H")
		assert.Equal(t, x.Ints("status"), v6dStatus(h, "H", "hold_ground"))
		h.endSide()
		assert.Equal(t, x.Ints("status"), v6dStatus(h, "H", "hold_ground"), "적 차례 내내")
		assert.Equal(t, v6Floor(float64(D0), x.Float("defense_coeff")), h.stats("H").Defense)
	})

	t.Run("D-hold_ground-2", func(t *testing.T) {
		x := v6Expect(t, "D-hold_ground-2")
		h := v6Arena(t)
		h.place("moved", v6Unit{X: 2, Y: 2, Traits: []string{"hold_ground"}})
		h.place("idle", v6Unit{X: 2, Y: 6, Traits: []string{"hold_ground"}})
		h.place("struck", v6Unit{X: 2, Y: 10, Traits: []string{"hold_ground"}})
		h.place("E", v6Unit{Side: "enemy", X: 3, Y: 10})
		h.sure()
		h.move("moved", 3, 2)
		h.wait("moved")
		h.attack("struck", "E")
		h.endSide()
		for _, id := range []string{"moved", "idle", "struck"} {
			assert.Equal(t, x.Sub("enemy_turn").Ints(id), v6dStatus(h, id, "hold_ground"), id)
		}
		h.endSide()
		require.Equal(t, "ally", h.e.state.Turn)
		assert.Equal(t, x.Ints("own_turn_start"), v6dStatus(h, "idle", "hold_ground"))
	})

	t.Run("D-hold_ground-3", func(t *testing.T) {
		x := v6Expect(t, "D-hold_ground-3")
		h := v6Arena(t)
		h.place("H", v6Unit{X: 5, Y: 6, Traits: []string{"hold_ground"}})
		h.place("E", v6Unit{Side: "enemy", X: 6, Y: 6, Traits: []string{"spell_lower_defense"}})
		h.sure()
		h.wait("H")
		h.endSide()
		h.pin(rollDouble, 0)
		Bplain := h.baseWithout("E", "H", "", func(f *v6H) { f.unstatus("H", "hold_ground") })
		f := h.fork()
		f.unstatus("H", "hold_ground")
		D0 := f.stats("H").Defense
		first := Bplain - float64(v6Floor(float64(D0), x.Float("held_coeff"))-D0)
		bs := h.blows(h.attack("E", "H"), "E", "H")
		ks := x.Floats("k")
		require.Len(t, bs, len(ks))
		assert.Equal(t, v6Floor(first, ks[0]), bs[0].Damage, "진지고수 방어 1.2")
		assert.Equal(t, v6Floor(Bplain, ks[1]), bs[1].Damage, "약화 뒤 1.2 − 0.2 = 1.0, 둘째 타 0.5")
		assert.Equal(t, x.Ints("hold_after"), v6dStatus(h, "H", "hold_ground"))
		assert.Equal(t, x.Ints("defense_after"), v6dStatus(h, "H", "defense"))
	})
}
